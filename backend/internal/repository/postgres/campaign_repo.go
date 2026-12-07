package postgres

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

// CampaignRepo stores campaigns, recipients and message logs.
type CampaignRepo struct{ s *Store }

func NewCampaignRepo(s *Store) *CampaignRepo { return &CampaignRepo{s: s} }

func someUUID(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil} }

func ptrUUID(n uuid.NullUUID) *uuid.UUID {
	if !n.Valid {
		return nil
	}
	u := n.UUID
	return &u
}

func toCampaign(c db.Campaign) domain.Campaign {
	return domain.Campaign{
		ID: c.ID, EventID: c.EventID, TemplateID: c.TemplateID, OwnerUserID: c.OwnerUserID,
		SenderDeviceID: ptrUUID(c.SenderDeviceID), MediaIDs: c.MediaIds, Kind: c.Kind,
		ScheduledAt: c.ScheduledAt, State: c.State, IgnoreQuietHours: c.IgnoreQuietHours, CreatedAt: c.CreatedAt,
		RiverJobID: ptrInt8(c.RiverJobID),
	}
}

func ptrInt8(n pgtype.Int8) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func (r *CampaignRepo) CreateCampaign(ctx context.Context, in domain.NewCampaign) (domain.Campaign, error) {
	var out domain.Campaign
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		media := in.MediaIDs
		if media == nil {
			media = []uuid.UUID{}
		}
		c, err := q.CreateCampaign(ctx, db.CreateCampaignParams{
			EventID: in.EventID, TemplateID: in.TemplateID, OwnerUserID: in.OwnerUserID,
			SenderDeviceID: someUUID(in.SenderDeviceID), MediaIds: media, Kind: in.Kind,
			ScheduledAt: in.ScheduledAt, IgnoreQuietHours: in.IgnoreQuietHours, CreatedBy: someUUID(in.CreatedBy),
		})
		if err != nil {
			return mapErr(err)
		}
		if err := q.AddCampaignRecipients(ctx, db.AddCampaignRecipientsParams{CampaignID: c.ID, InvitationIds: in.InvitationIDs}); err != nil {
			return mapErr(err)
		}
		if in.Kind == "invite" {
			// Reserve the guests so a second campaign cannot invite them twice.
			if err := q.QueueInvitations(ctx, in.InvitationIDs); err != nil {
				return mapErr(err)
			}
		}
		out = toCampaign(c)
		out.Counts.Recipients = int64(len(in.InvitationIDs))
		return nil
	})
	return out, err
}

func (r *CampaignRepo) SetCampaignJob(ctx context.Context, id uuid.UUID, jobID int64) error {
	return mapErr(r.s.q.SetCampaignJob(ctx, db.SetCampaignJobParams{ID: id, RiverJobID: pgtype.Int8{Int64: jobID, Valid: true}}))
}

func (r *CampaignRepo) SetCampaignState(ctx context.Context, id uuid.UUID, state string) error {
	return mapErr(r.s.q.SetCampaignState(ctx, db.SetCampaignStateParams{ID: id, State: state}))
}

func (r *CampaignRepo) GetCampaign(ctx context.Context, id uuid.UUID) (domain.Campaign, error) {
	c, err := r.s.q.GetCampaign(ctx, id)
	if err != nil {
		return domain.Campaign{}, mapErr(err)
	}
	return toCampaign(c), nil
}

func (r *CampaignRepo) ListCampaigns(ctx context.Context, owner uuid.UUID, eventID *uuid.UUID) ([]domain.Campaign, error) {
	rows, err := r.s.q.ListCampaigns(ctx, db.ListCampaignsParams{OwnerUserID: owner, EventID: nullUUID(eventID)})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Campaign, 0, len(rows))
	for _, c := range rows {
		out = append(out, domain.Campaign{
			ID: c.ID, EventID: c.EventID, TemplateID: c.TemplateID, OwnerUserID: c.OwnerUserID,
			SenderDeviceID: ptrUUID(c.SenderDeviceID), MediaIDs: c.MediaIds, Kind: c.Kind,
			ScheduledAt: c.ScheduledAt, State: c.State, IgnoreQuietHours: c.IgnoreQuietHours, CreatedAt: c.CreatedAt,
			Counts: domain.CampaignCounts{
				Recipients: c.Recipients, Queued: c.Queued, Sent: c.Sent, Delivered: c.Delivered,
				Read: c.Read, Failed: c.Failed, Cancelled: c.Cancelled,
			},
		})
	}
	return out, nil
}

func (r *CampaignRepo) InvitationStatuses(ctx context.Context, eventID, owner uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := r.s.q.GetInvitationsForCampaign(ctx, db.GetInvitationsForCampaignParams{EventID: eventID, OwnerUserID: owner, Ids: ids})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[uuid.UUID]string, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Status
	}
	return out, nil
}

// eligibleAtFanOut: invite guests were set to queued when the campaign was
// created; reminders go only to guests whose invite went out.
func eligibleAtFanOut(kind, invitationStatus string) bool {
	if kind == "reminder" {
		return invitationStatus == "sent" || invitationStatus == "delivered" || invitationStatus == "read"
	}
	return invitationStatus == "queued"
}

func (r *CampaignRepo) FanOut(ctx context.Context, campaignID uuid.UUID, kind, channel string) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.PendingCampaignRecipients(ctx, campaignID)
		if err != nil {
			return mapErr(err)
		}
		for _, rec := range rows {
			if !eligibleAtFanOut(kind, rec.Status) {
				continue
			}
			id, err := q.CreateMessageLog(ctx, db.CreateMessageLogParams{
				InvitationID: rec.InvitationID, CampaignID: someUUID(campaignID), Channel: channel, Status: "queued",
			})
			if err != nil {
				return mapErr(err)
			}
			ids = append(ids, id)
		}
		return mapErr(q.SetCampaignState(ctx, db.SetCampaignStateParams{ID: campaignID, State: "running"}))
	})
	return ids, err
}

func (r *CampaignRepo) CancelCampaign(ctx context.Context, id uuid.UUID, kind string) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		if err := q.SetCampaignState(ctx, db.SetCampaignStateParams{ID: id, State: "cancelled"}); err != nil {
			return mapErr(err)
		}
		if _, err := q.CancelCampaignLogs(ctx, someUUID(id)); err != nil {
			return mapErr(err)
		}
		if kind == "invite" {
			return mapErr(q.ResetCampaignInvitations(ctx, id))
		}
		return nil
	})
}

func (r *CampaignRepo) RescheduleCampaign(ctx context.Context, id uuid.UUID, at time.Time, ignoreQuietHours bool) (bool, error) {
	n, err := r.s.q.RescheduleCampaign(ctx, db.RescheduleCampaignParams{ID: id, ScheduledAt: at, IgnoreQuietHours: ignoreQuietHours})
	return n > 0, mapErr(err)
}

func (r *CampaignRepo) GetSendContext(ctx context.Context, logID uuid.UUID) (domain.SendContext, error) {
	row, err := r.s.q.GetSendContext(ctx, logID)
	if err != nil {
		return domain.SendContext{}, mapErr(err)
	}
	return domain.SendContext{
		LogID: row.LogID, LogStatus: row.LogStatus, Attempt: row.Attempt, CampaignID: row.CampaignID,
		CampaignState: row.CampaignState, Kind: row.Kind, OwnerUserID: row.OwnerUserID, EventID: row.EventID,
		SenderDeviceID: row.SenderDeviceID.UUID, MediaIDs: row.MediaIds, IgnoreQuietHours: row.IgnoreQuietHours,
		TemplateBody: row.TemplateBody, InvitationID: row.InvitationID, DisplayName: row.DisplayName,
		PhoneE164: row.PhoneE164,
	}, nil
}

func (r *CampaignRepo) finish(ctx context.Context, q *db.Queries, campaignID uuid.UUID) error {
	return mapErr(q.FinishCampaignIfDone(ctx, campaignID))
}

func (r *CampaignRepo) MarkSent(ctx context.Context, sc domain.SendContext, providerID string, attempt int) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		if err := q.MarkLogSent(ctx, db.MarkLogSentParams{ID: sc.LogID, ProviderMsgID: &providerID, Attempt: int32(attempt)}); err != nil {
			return mapErr(err)
		}
		if sc.Kind == "invite" {
			if err := q.SetInvitationStatus(ctx, db.SetInvitationStatusParams{ID: sc.InvitationID, Status: "sent"}); err != nil {
				return mapErr(err)
			}
		}
		return r.finish(ctx, q, sc.CampaignID)
	})
}

func (r *CampaignRepo) MarkFailed(ctx context.Context, sc domain.SendContext, errMsg string, attempt int, final bool) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		if !final {
			return mapErr(q.MarkLogAttempt(ctx, db.MarkLogAttemptParams{ID: sc.LogID, Error: &errMsg, Attempt: int32(attempt)}))
		}
		if err := q.MarkLogFailed(ctx, db.MarkLogFailedParams{ID: sc.LogID, Error: &errMsg, Attempt: int32(attempt)}); err != nil {
			return mapErr(err)
		}
		if sc.Kind == "invite" {
			if err := q.SetInvitationStatus(ctx, db.SetInvitationStatusParams{ID: sc.InvitationID, Status: "failed"}); err != nil {
				return mapErr(err)
			}
		}
		return r.finish(ctx, q, sc.CampaignID)
	})
}

func (r *CampaignRepo) MarkCancelled(ctx context.Context, sc domain.SendContext) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		if err := q.MarkLogCancelled(ctx, sc.LogID); err != nil {
			return mapErr(err)
		}
		if sc.Kind == "invite" {
			if err := q.ResetQueuedInvitations(ctx, []uuid.UUID{sc.InvitationID}); err != nil {
				return mapErr(err)
			}
		}
		return r.finish(ctx, q, sc.CampaignID)
	})
}

func (r *CampaignRepo) RecentDeviceSends(ctx context.Context, deviceID uuid.UUID) ([]time.Time, error) {
	ts, err := r.s.q.RecentDeviceSends(ctx, someUUID(deviceID))
	return ts, mapErr(err)
}

func (r *CampaignRepo) ListMessageLogs(ctx context.Context, owner uuid.UUID, eventID, campaignID, invitationID *uuid.UUID) ([]domain.MessageLog, error) {
	rows, err := r.s.q.ListMessageLogs(ctx, db.ListMessageLogsParams{OwnerUserID: owner, EventID: nullUUID(eventID), CampaignID: nullUUID(campaignID), InvitationID: nullUUID(invitationID)})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.MessageLog, 0, len(rows))
	for _, l := range rows {
		m := domain.MessageLog{
			ID: l.ID, InvitationID: l.InvitationID, CampaignID: l.CampaignID.UUID, EventID: l.EventID, Kind: l.Kind,
			Channel: l.Channel, DisplayName: l.DisplayName, FullName: l.FullName, PhoneE164: l.PhoneE164,
			International: international(l.PhoneE164, l.PhoneRegion), Status: l.Status, Attempt: l.Attempt,
			SentAt: l.SentAt, DeliveredAt: l.DeliveredAt, ReadAt: l.ReadAt, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt,
		}
		if l.Error != nil {
			m.Error = *l.Error
		}
		out = append(out, m)
	}
	return out, nil
}

func (r *CampaignRepo) RequeueLog(ctx context.Context, owner, logID uuid.UUID) (uuid.UUID, error) {
	var campaignID uuid.UUID
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		o, err := q.GetMessageLogOwner(ctx, logID)
		if err != nil {
			return mapErr(err)
		}
		if o.OwnerUserID != owner {
			return domain.ErrNotFound
		}
		if o.Status != "failed" && o.Status != "cancelled" {
			return domain.Invalid("only failed or cancelled messages can be retried")
		}
		n, err := q.RequeueLog(ctx, logID)
		if err != nil {
			return mapErr(err)
		}
		if n == 0 {
			return domain.Invalid("message is not retryable")
		}
		campaignID = o.CampaignID.UUID
		// Re-open the campaign so FinishCampaignIfDone can close it again.
		return mapErr(q.SetCampaignState(ctx, db.SetCampaignStateParams{ID: campaignID, State: "running"}))
	})
	return campaignID, err
}

// OnReceipt implements domain.ReceiptSink.
func (r *CampaignRepo) OnReceipt(ctx context.Context, providerIDs []string, status string, at time.Time) {
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		rows, err := q.ApplyReceipt(ctx, db.ApplyReceiptParams{Status: status, At: at, Ids: providerIDs})
		if err != nil {
			return err
		}
		for _, row := range rows {
			c, err := q.GetCampaign(ctx, row.CampaignID.UUID)
			if err != nil || c.Kind != "invite" {
				continue
			}
			if err := q.ApplyInvitationReceipt(ctx, db.ApplyInvitationReceiptParams{ID: row.InvitationID, Status: row.Status}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		slog.ErrorContext(ctx, "apply receipt", "err", err, "ids", providerIDs)
	}
}
