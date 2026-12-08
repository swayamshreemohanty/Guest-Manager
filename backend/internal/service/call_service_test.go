package service

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type fakeCalls struct{ got domain.CallLog }

func (f *fakeCalls) ListCallGuests(context.Context, uuid.UUID, uuid.UUID) ([]domain.CallGuest, error) {
	return nil, nil
}
func (f *fakeCalls) InsertCall(_ context.Context, _ uuid.UUID, inv uuid.UUID, outcome, note string) (domain.CallLog, error) {
	f.got = domain.CallLog{InvitationID: inv, Outcome: outcome, Note: note}
	return f.got, nil
}
func (f *fakeCalls) ListInvitationCalls(context.Context, uuid.UUID, uuid.UUID) ([]domain.CallLog, error) {
	return nil, nil
}
func (f *fakeCalls) DeleteCall(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type noAudit struct{}

func (noAudit) Record(context.Context, domain.Actor, string, string, string, map[string]any) {}

func TestCallLogDefaultsAndValidation(t *testing.T) {
	f := &fakeCalls{}
	s := NewCallService(f, noAudit{})
	a := domain.Actor{UserID: uuid.New()}

	l, err := s.Log(context.Background(), a, uuid.New(), "", "  hi ")
	if err != nil || l.Outcome != domain.CallReached || l.Note != "hi" {
		t.Fatalf("default outcome/trim failed: %+v %v", l, err)
	}
	if _, err := s.Log(context.Background(), a, uuid.New(), "bogus", ""); err == nil {
		t.Fatal("unknown outcome accepted")
	}
	if _, err := s.Log(context.Background(), a, uuid.New(), "busy", strings.Repeat("x", 501)); err == nil {
		t.Fatal("long note accepted")
	}
}
