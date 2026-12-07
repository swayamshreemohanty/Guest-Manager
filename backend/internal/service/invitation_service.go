package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	tpl "github.com/swayam/guest-manager/internal/template"
)

// ThrottledError is returned by a rate-limited channel when the sender must
// wait; the job is snoozed instead of blocking a worker.
type ThrottledError interface {
	error
	RetryAfterDuration() time.Duration
}

// SendOutcome tells the job runner what to do next.
type SendOutcome struct {
	Snooze    time.Duration // > 0: try again later without using an attempt
	Err       error         // non-nil: the attempt failed
	Permanent bool          // Err must not be retried
}

// InvitationService runs campaigns: fan-out and one send per guest.
type InvitationService struct {
	campaigns domain.CampaignRepository
	events    domain.EventRepository
	media     MediaOpener
	settings  SettingsReader
	channel   domain.Channel // decorated whatsapp channel
	scheduler domain.JobScheduler
	renderer  tpl.Renderer
	now       func() time.Time
}

func NewInvitationService(c domain.CampaignRepository, e domain.EventRepository, m MediaOpener, s SettingsReader,
	ch domain.Channel, sch domain.JobScheduler, r tpl.Renderer) *InvitationService {
	return &InvitationService{campaigns: c, events: e, media: m, settings: s, channel: ch, scheduler: sch, renderer: r, now: time.Now}
}

// SetScheduler breaks the construction cycle with the job runner.
func (s *InvitationService) SetScheduler(sch domain.JobScheduler) { s.scheduler = sch }

// FanOut creates a message log per eligible recipient and enqueues one send
// job each, staggered.
func (s *InvitationService) FanOut(ctx context.Context, campaignID uuid.UUID) error {
	c, err := s.campaigns.GetCampaign(ctx, campaignID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if c.State == "cancelled" || c.State == "done" {
		return nil
	}
	// A job left over from before the campaign was moved later: the new job will run it.
	if c.State == "scheduled" && c.ScheduledAt.After(s.now().Add(time.Minute)) {
		slog.InfoContext(ctx, "campaign job skipped: rescheduled later", "campaign", campaignID, "scheduled_at", c.ScheduledAt)
		return nil
	}
	ids, err := s.campaigns.FanOut(ctx, campaignID, c.Kind, "whatsapp")
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		if c.State != "scheduled" {
			return nil // a second job for a campaign that already started (moved earlier)
		}
		return s.campaigns.SetCampaignState(ctx, campaignID, "done")
	}
	start := s.now()
	plan := StaggerPlan(len(ids))
	sends := make([]domain.ScheduledSend, len(ids))
	for i, id := range ids {
		sends[i] = domain.ScheduledSend{LogID: id, At: start.Add(plan[i])}
	}
	slog.InfoContext(ctx, "campaign fanned out", "campaign", campaignID, "messages", len(ids), "eta", plan[len(plan)-1].Round(time.Second))
	return s.scheduler.EnqueueSends(ctx, sends)
}

// Send delivers one message log. attempt is 1-based; final means no
// retries are left after this attempt.
func (s *InvitationService) Send(ctx context.Context, logID uuid.UUID, attempt int, final bool) SendOutcome {
	sc, err := s.campaigns.GetSendContext(ctx, logID)
	if errors.Is(err, domain.ErrNotFound) {
		return SendOutcome{}
	}
	if err != nil {
		return SendOutcome{Err: err}
	}
	if sc.LogStatus != "queued" {
		return SendOutcome{} // already sent, failed or cancelled
	}
	if sc.CampaignState == "cancelled" {
		_ = s.campaigns.MarkCancelled(ctx, sc)
		return SendOutcome{}
	}
	fail := func(msg string, permanent bool) SendOutcome {
		isFinal := final || permanent
		if err := s.campaigns.MarkFailed(ctx, sc, msg, attempt, isFinal); err != nil {
			slog.ErrorContext(ctx, "mark failed", "log", logID, "err", err)
		}
		return SendOutcome{Err: errors.New(msg), Permanent: permanent}
	}
	if sc.SenderDeviceID == uuid.Nil {
		return fail("the sender number was unlinked", true)
	}

	st, err := s.settings.Get(ctx)
	if err != nil {
		return SendOutcome{Err: err}
	}
	if st.SendingPaused {
		return SendOutcome{Snooze: 30 * time.Second}
	}
	if !sc.IgnoreQuietHours {
		if w := QuietWait(s.now(), st.QuietHoursStart, st.QuietHoursEnd, st.Timezone, true); w > 0 {
			return SendOutcome{Snooze: w}
		}
	}

	e, err := s.events.GetEvent(ctx, sc.OwnerUserID, sc.EventID)
	if err != nil {
		return SendOutcome{Err: err}
	}
	msg := domain.RenderedMessage{
		Text:           s.renderer.Render(sc.TemplateBody, EventInfo(e), sc.DisplayName),
		SenderDeviceID: sc.SenderDeviceID,
	}
	for _, id := range sc.MediaIDs {
		path, mime, kind, err := s.media.Open(ctx, sc.OwnerUserID, id, true)
		if err != nil {
			var ve domain.ValidationError
			if errors.As(err, &ve) {
				return fail(ve.Msg, true)
			}
			if errors.Is(err, domain.ErrNotFound) {
				return fail("a media file of this campaign was removed", true)
			}
			return SendOutcome{Err: err}
		}
		// Open(verify=true) checked the file still matches its recorded hash,
		// so the asset ID is a safe upload-cache key.
		msg.Media = append(msg.Media, domain.MediaRef{Kind: kind, Path: path, MimeType: mime, CacheKey: id.String()})
	}

	res, err := s.channel.Send(ctx, domain.Recipient{PhoneE164: sc.PhoneE164, DisplayName: sc.DisplayName}, msg)
	var thr ThrottledError
	switch {
	case err == nil:
		if err := s.campaigns.MarkSent(ctx, sc, res.ProviderMessageID, attempt); err != nil {
			slog.ErrorContext(ctx, "mark sent", "log", logID, "err", err)
		}
		return SendOutcome{}
	case errors.As(err, &thr):
		return SendOutcome{Snooze: thr.RetryAfterDuration()}
	case errors.Is(err, domain.ErrChannelPaused):
		return SendOutcome{Snooze: 30 * time.Second}
	case errors.Is(err, domain.ErrChannelNotConnected):
		return SendOutcome{Snooze: time.Minute}
	case errors.Is(err, domain.ErrRecipientNotOnChannel):
		return fail("this number is not on WhatsApp", true)
	case errors.Is(err, domain.ErrChannelNotLinked):
		return fail("the sender number is not linked any more; link it again in Settings", true)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return SendOutcome{Err: err}
	default:
		return fail(err.Error(), false)
	}
}
