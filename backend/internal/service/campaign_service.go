package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	tpl "github.com/swayam/guest-manager/internal/template"
)

// MediaOpener resolves a media asset to a verified file on disk.
type MediaOpener interface {
	Open(ctx context.Context, owner, id uuid.UUID, verify bool) (path, mime, kind string, err error)
}

// SettingsReader is the part of SettingsService the senders need.
type SettingsReader interface {
	Get(ctx context.Context) (domain.Settings, error)
}

// CampaignService creates, lists and cancels campaigns and their message log.
type CampaignService struct {
	campaigns domain.CampaignRepository
	devices   domain.DeviceRepository
	templates *TemplateService
	guests    domain.GuestRepository
	media     MediaOpener
	scheduler domain.JobScheduler
	registry  domain.ChannelRegistry
	events    domain.EventRepository
	renderer  tpl.Renderer
	audit     domain.AuditLogger
	enabled   bool // automatic sending available (WHATSAPP_MODE=whatsmeow)
}

type CampaignDeps struct {
	Campaigns domain.CampaignRepository
	Devices   domain.DeviceRepository
	Templates *TemplateService
	Guests    domain.GuestRepository
	Events    domain.EventRepository
	Media     MediaOpener
	Scheduler domain.JobScheduler
	Registry  domain.ChannelRegistry
	Renderer  tpl.Renderer
	Audit     domain.AuditLogger
	Enabled   bool
}

func NewCampaignService(d CampaignDeps) *CampaignService {
	return &CampaignService{
		campaigns: d.Campaigns, devices: d.Devices, templates: d.Templates, guests: d.Guests, events: d.Events,
		media: d.Media, scheduler: d.Scheduler, registry: d.Registry, renderer: d.Renderer, audit: d.Audit, enabled: d.Enabled,
	}
}

type CreateCampaignInput struct {
	EventID          uuid.UUID
	Kind             string
	InvitationIDs    []uuid.UUID
	MediaIDs         []uuid.UUID
	SenderDeviceID   *uuid.UUID
	ScheduledAt      *time.Time
	IgnoreQuietHours bool
	// AllowResend lets an invite go again to guests who were already messaged (sent, delivered or read).
	AllowResend bool
}

type CreateCampaignResult struct {
	Campaign domain.Campaign `json:"campaign"`
	Skipped  int             `json:"skipped"` // already invited, not invited yet (reminders) or not on the list
}

func (s *CampaignService) Create(ctx context.Context, actor domain.Actor, in CreateCampaignInput) (CreateCampaignResult, error) {
	if !s.enabled {
		return CreateCampaignResult{}, errLinkMode
	}
	if in.Kind != "invite" && in.Kind != "reminder" {
		return CreateCampaignResult{}, domain.Invalid("kind must be invite or reminder")
	}
	if len(in.InvitationIDs) == 0 {
		return CreateCampaignResult{}, domain.Invalid("pick at least one guest")
	}
	if len(in.InvitationIDs) > 1000 {
		return CreateCampaignResult{}, domain.Invalid("at most 1000 guests per campaign")
	}

	// Sender: the chosen device, or the user's default.
	var dev domain.WhatsAppDevice
	var err error
	if in.SenderDeviceID != nil {
		dev, err = s.devices.GetUserDevice(ctx, actor.UserID, *in.SenderDeviceID)
		if errors.Is(err, domain.ErrNotFound) {
			return CreateCampaignResult{}, domain.Invalid("sender number not found")
		}
	} else {
		ds, lerr := s.devices.ListUserDevices(ctx, actor.UserID)
		err = lerr
		for _, d := range ds {
			if d.IsDefault && d.JID != "" {
				dev = d
			}
		}
		if err == nil && dev.ID == uuid.Nil {
			return CreateCampaignResult{}, domain.Invalid("link your WhatsApp in Settings before sending")
		}
	}
	if err != nil {
		return CreateCampaignResult{}, err
	}
	if dev.JID == "" || (dev.Status != domain.DeviceLinked && dev.Status != domain.DevicePaused) {
		return CreateCampaignResult{}, domain.Invalid("the sender number is not linked; link it again in Settings")
	}

	// Media: at most one image and one video, verified on disk now.
	var images, videos int
	for _, id := range in.MediaIDs {
		_, _, kind, err := s.media.Open(ctx, actor.UserID, id, true)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return CreateCampaignResult{}, domain.Invalid("media file not found in your media folder")
			}
			return CreateCampaignResult{}, err
		}
		if kind == "image" {
			images++
		} else {
			videos++
		}
	}
	if images > 1 || videos > 1 {
		return CreateCampaignResult{}, domain.Invalid("choose at most one image and one video")
	}

	// Template: saved one, or save the default so the campaign can reference it.
	t, err := s.templates.Get(ctx, actor, in.EventID, in.Kind)
	if err != nil {
		return CreateCampaignResult{}, err
	}
	if t.ID == uuid.Nil {
		if t, err = s.templates.Save(ctx, actor, t); err != nil {
			return CreateCampaignResult{}, err
		}
	}

	statuses, err := s.campaigns.InvitationStatuses(ctx, in.EventID, actor.UserID, dedupe(in.InvitationIDs))
	if err != nil {
		return CreateCampaignResult{}, err
	}
	var ids []uuid.UUID
	resent := 0 // guests who already received this message and are being messaged again
	for id, st := range statuses {
		if eligibleAtCreate(in.Kind, st, in.AllowResend) {
			ids = append(ids, id)
			if st == "sent" || st == "delivered" || st == "read" {
				resent++
			}
		}
	}
	skipped := len(dedupe(in.InvitationIDs)) - len(ids)
	if len(ids) == 0 {
		if in.Kind == "reminder" {
			return CreateCampaignResult{}, domain.Invalid("none of these guests has been sent the invite yet")
		}
		return CreateCampaignResult{}, domain.Invalid("all of these guests are already invited or queued (tick \"resend\" to message them again)")
	}

	at := time.Now().UTC()
	if in.ScheduledAt != nil && in.ScheduledAt.After(at) {
		at = in.ScheduledAt.UTC()
	}
	c, err := s.campaigns.CreateCampaign(ctx, domain.NewCampaign{
		EventID: in.EventID, TemplateID: t.ID, OwnerUserID: actor.UserID, SenderDeviceID: dev.ID,
		MediaIDs: in.MediaIDs, Kind: in.Kind, ScheduledAt: at, IgnoreQuietHours: in.IgnoreQuietHours,
		InvitationIDs: ids, CreatedBy: actor.UserID,
	})
	if err != nil {
		return CreateCampaignResult{}, err
	}
	jobID, err := s.scheduler.EnqueueCampaign(ctx, c.ID, at)
	if err != nil {
		_ = s.campaigns.CancelCampaign(ctx, c.ID, c.Kind)
		return CreateCampaignResult{}, fmt.Errorf("enqueue campaign: %w", err)
	}
	_ = s.campaigns.SetCampaignJob(ctx, c.ID, jobID)
	s.audit.Record(ctx, actor, "campaign.created", "campaign", c.ID.String(), map[string]any{
		"event_id": in.EventID, "kind": in.Kind, "recipients": len(ids), "scheduled_at": at,
		"sender_device_id": dev.ID, "media_ids": in.MediaIDs, "ignore_quiet_hours": in.IgnoreQuietHours,
		"resend": in.AllowResend, "resent_guests": resent,
	})
	return CreateCampaignResult{Campaign: c, Skipped: skipped}, nil
}

// eligibleAtCreate decides who a new campaign may message. Guests already in flight (queued) are never
// included; guests already messaged are included only for an explicit resend.
func eligibleAtCreate(kind, status string, allowResend bool) bool {
	if kind == "reminder" {
		return status == "sent" || status == "delivered" || status == "read"
	}
	if allowResend {
		return status != "queued"
	}
	return status == "draft" || status == "failed"
}

func dedupe(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (s *CampaignService) List(ctx context.Context, actor domain.Actor, eventID *uuid.UUID) ([]domain.Campaign, error) {
	return s.campaigns.ListCampaigns(ctx, actor.UserID, eventID)
}

func (s *CampaignService) owned(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Campaign, error) {
	c, err := s.campaigns.GetCampaign(ctx, id)
	if err != nil {
		return c, err
	}
	if c.OwnerUserID != actor.UserID {
		return domain.Campaign{}, domain.ErrNotFound
	}
	return c, nil
}

func (s *CampaignService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Campaign, error) {
	c, err := s.owned(ctx, actor, id)
	if err != nil {
		return c, err
	}
	all, err := s.campaigns.ListCampaigns(ctx, actor.UserID, &c.EventID)
	if err != nil {
		return c, err
	}
	for _, x := range all {
		if x.ID == id {
			return x, nil
		}
	}
	return c, nil
}

// Cancel stops a campaign: messages not yet sent are cancelled.
func (s *CampaignService) Cancel(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	c, err := s.owned(ctx, actor, id)
	if err != nil {
		return err
	}
	if c.State == "done" || c.State == "cancelled" {
		return domain.Invalid("campaign already " + c.State)
	}
	if err := s.campaigns.CancelCampaign(ctx, id, c.Kind); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "campaign.cancelled", "campaign", id.String(), nil)
	return nil
}

// RescheduleInput moves a campaign that has not started. A nil At means run it now.
type RescheduleInput struct {
	At               *time.Time
	IgnoreQuietHours *bool // nil keeps the current setting
}

// Reschedule changes when a scheduled campaign runs, or runs it now.
func (s *CampaignService) Reschedule(ctx context.Context, actor domain.Actor, id uuid.UUID, in RescheduleInput) (domain.Campaign, error) {
	if !s.enabled {
		return domain.Campaign{}, errLinkMode
	}
	c, err := s.owned(ctx, actor, id)
	if err != nil {
		return c, err
	}
	if c.State != "scheduled" {
		return domain.Campaign{}, domain.Invalid("only a campaign that has not started can be rescheduled (this one is " + c.State + ")")
	}
	now := time.Now().UTC()
	at, runNow := now, in.At == nil
	if !runNow {
		if in.At.Before(now.Add(-time.Minute)) {
			return domain.Campaign{}, domain.Invalid("pick a time in the future, or use Run now")
		}
		if in.At.After(now) {
			at = in.At.UTC()
		}
	}
	quiet := c.IgnoreQuietHours
	if in.IgnoreQuietHours != nil {
		quiet = *in.IgnoreQuietHours
	}
	ok, err := s.campaigns.RescheduleCampaign(ctx, id, at, quiet)
	if err != nil {
		return domain.Campaign{}, err
	}
	if !ok {
		return domain.Campaign{}, domain.Invalid("the campaign has just started; it can no longer be rescheduled")
	}
	if c.RiverJobID != nil {
		// Best effort: a stale job that still runs sees the new time and skips itself.
		if err := s.scheduler.CancelJob(ctx, *c.RiverJobID); err != nil {
			slog.WarnContext(ctx, "cancel old campaign job", "campaign", id, "job", *c.RiverJobID, "err", err)
		}
	}
	jobID, err := s.scheduler.EnqueueCampaign(ctx, id, at)
	if err != nil {
		return domain.Campaign{}, fmt.Errorf("enqueue campaign: %w", err)
	}
	_ = s.campaigns.SetCampaignJob(ctx, id, jobID)
	action := "campaign.rescheduled"
	if runNow {
		action = "campaign.run_now"
	}
	s.audit.Record(ctx, actor, action, "campaign", id.String(), map[string]any{
		"from": c.ScheduledAt, "to": at, "ignore_quiet_hours": quiet,
	})
	return s.Get(ctx, actor, id)
}

func (s *CampaignService) Messages(ctx context.Context, actor domain.Actor, eventID, campaignID, invitationID *uuid.UUID) ([]domain.MessageLog, error) {
	return s.campaigns.ListMessageLogs(ctx, actor.UserID, eventID, campaignID, invitationID)
}

// Retry re-queues a failed or cancelled message now.
func (s *CampaignService) Retry(ctx context.Context, actor domain.Actor, logID uuid.UUID) error {
	if !s.enabled {
		return errLinkMode
	}
	if _, err := s.campaigns.RequeueLog(ctx, actor.UserID, logID); err != nil {
		return err
	}
	if err := s.scheduler.EnqueueSend(ctx, logID, time.Now()); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "message.retried", "message_log", logID.String(), nil)
	return nil
}

// WhatsAppLink renders the message for one guest and returns a wa.me link
// (the manual fallback: a person taps Send).
func (s *CampaignService) WhatsAppLink(ctx context.Context, actor domain.Actor, invitationID uuid.UUID, kind string) (string, error) {
	if kind == "" {
		kind = "invite"
	}
	inv, err := s.guests.GetInvitation(ctx, actor.UserID, invitationID)
	if err != nil {
		return "", err
	}
	t, err := s.templates.Get(ctx, actor, inv.EventID, kind)
	if err != nil {
		return "", err
	}
	e, err := s.events.GetEvent(ctx, actor.UserID, inv.EventID)
	if err != nil {
		return "", err
	}
	ch, ok := s.registry.Get("whatsapp_link")
	if !ok {
		return "", errors.New("whatsapp_link channel not registered")
	}
	res, err := ch.Send(ctx, domain.Recipient{PhoneE164: inv.PhoneE164, DisplayName: inv.DisplayName},
		domain.RenderedMessage{Text: s.renderer.Render(t.Body, EventInfo(e), inv.DisplayName)})
	if err != nil {
		return "", err
	}
	return res.ManualURL, nil
}
