package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type CallRepo struct{ s *Store }

func NewCallRepo(s *Store) *CallRepo { return &CallRepo{s: s} }

func toCallLog(l db.CallLog) domain.CallLog {
	return domain.CallLog{ID: l.ID, InvitationID: l.InvitationID, Outcome: l.Outcome, Note: l.Note, CalledAt: l.CalledAt.UTC()}
}

func (r *CallRepo) ListCallGuests(ctx context.Context, eventID, owner uuid.UUID) ([]domain.CallGuest, error) {
	rows, err := r.s.q.ListEventCallGuests(ctx, db.ListEventCallGuestsParams{EventID: eventID, OwnerUserID: owner})
	if err != nil {
		return nil, mapErr(err)
	}
	logs, err := r.s.q.ListEventCallLogs(ctx, db.ListEventCallLogsParams{EventID: eventID, OwnerUserID: owner})
	if err != nil {
		return nil, mapErr(err)
	}
	// Logs arrive newest first: the first one seen per guest is the latest.
	type sum struct {
		n    int64
		last *domain.CallLog
	}
	by := map[uuid.UUID]*sum{}
	for _, l := range logs {
		x := by[l.InvitationID]
		if x == nil {
			cl := toCallLog(l)
			x = &sum{last: &cl}
			by[l.InvitationID] = x
		}
		x.n++
	}
	out := make([]domain.CallGuest, len(rows))
	for i, g := range rows {
		cg := domain.CallGuest{
			InvitationID: g.InvitationID, FullName: g.FullName, DisplayName: g.DisplayName, PhoneE164: g.PhoneE164,
			International: international(g.PhoneE164, ""), Status: g.Status, Rsvp: g.Rsvp,
		}
		if x := by[g.InvitationID]; x != nil {
			cg.CallCount = x.n
			t := x.last.CalledAt
			cg.LastCalledAt = &t
			cg.LastOutcome = x.last.Outcome
		}
		cg.NeedsCall = domain.NeedsCall(cg.CallCount, cg.LastOutcome)
		out[i] = cg
	}
	return out, nil
}

func (r *CallRepo) InsertCall(ctx context.Context, owner, invitationID uuid.UUID, outcome, note string) (domain.CallLog, error) {
	l, err := r.s.q.InsertCallLog(ctx, db.InsertCallLogParams{Outcome: outcome, Note: note, InvitationID: invitationID, OwnerID: owner})
	if err != nil {
		return domain.CallLog{}, mapErr(err)
	}
	return toCallLog(l), nil
}

func (r *CallRepo) ListInvitationCalls(ctx context.Context, owner, invitationID uuid.UUID) ([]domain.CallLog, error) {
	rows, err := r.s.q.ListInvitationCallLogs(ctx, db.ListInvitationCallLogsParams{InvitationID: invitationID, OwnerUserID: owner})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.CallLog, len(rows))
	for i, l := range rows {
		out[i] = toCallLog(l)
	}
	return out, nil
}

func (r *CallRepo) DeleteCall(ctx context.Context, owner, id uuid.UUID) error {
	n, err := r.s.q.DeleteCallLog(ctx, db.DeleteCallLogParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
