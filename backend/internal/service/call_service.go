package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

// CallService records the phone calls a family member makes to invited guests.
type CallService struct {
	calls domain.CallRepository
	audit domain.AuditLogger
}

func NewCallService(c domain.CallRepository, a domain.AuditLogger) *CallService {
	return &CallService{calls: c, audit: a}
}

func (s *CallService) ListGuests(ctx context.Context, a domain.Actor, eventID uuid.UUID) ([]domain.CallGuest, error) {
	return s.calls.ListCallGuests(ctx, eventID, a.UserID)
}

// Log records one call. An empty outcome means the call connected.
func (s *CallService) Log(ctx context.Context, a domain.Actor, invitationID uuid.UUID, outcome, note string) (domain.CallLog, error) {
	if outcome == "" {
		outcome = domain.CallReached
	}
	if !domain.ValidCallOutcome(outcome) {
		return domain.CallLog{}, domain.Invalid("unknown call outcome")
	}
	note = strings.TrimSpace(note)
	if len(note) > 500 {
		return domain.CallLog{}, domain.Invalid("note must be at most 500 characters")
	}
	l, err := s.calls.InsertCall(ctx, a.UserID, invitationID, outcome, note)
	if err != nil {
		return domain.CallLog{}, err
	}
	s.audit.Record(ctx, a, "call.log", "invitation", invitationID.String(), map[string]any{"outcome": outcome})
	return l, nil
}

func (s *CallService) History(ctx context.Context, a domain.Actor, invitationID uuid.UUID) ([]domain.CallLog, error) {
	return s.calls.ListInvitationCalls(ctx, a.UserID, invitationID)
}

func (s *CallService) Undo(ctx context.Context, a domain.Actor, id uuid.UUID) error {
	if err := s.calls.DeleteCall(ctx, a.UserID, id); err != nil {
		return err
	}
	s.audit.Record(ctx, a, "call.delete", "call_log", id.String(), nil)
	return nil
}
