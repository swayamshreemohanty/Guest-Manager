package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Call outcomes a family member can pick after phoning a guest.
const (
	CallReached     = "reached"
	CallInPerson    = "in_person"
	CallNoAnswer    = "no_answer"
	CallBusy        = "busy"
	CallWrongNumber = "wrong_number"
	CallBackLater   = "call_back_later"
)

func ValidCallOutcome(o string) bool {
	switch o {
	case CallReached, CallInPerson, CallNoAnswer, CallBusy, CallWrongNumber, CallBackLater:
		return true
	}
	return false
}

// NeedsCall reports whether a guest still has to be phoned: never called, or the last call did not get through.
func NeedsCall(callCount int64, lastOutcome string) bool {
	if callCount == 0 {
		return true
	}
	switch lastOutcome {
	case CallNoAnswer, CallBusy, CallBackLater:
		return true
	}
	return false
}

type CallLog struct {
	ID           uuid.UUID `json:"id"`
	InvitationID uuid.UUID `json:"invitation_id"`
	Outcome      string    `json:"outcome"`
	Note         string    `json:"note"`
	CalledAt     time.Time `json:"called_at"`
}

// CallGuest is one invited guest with the summary of calls made to them.
type CallGuest struct {
	InvitationID  uuid.UUID  `json:"invitation_id"`
	FullName      string     `json:"full_name"`
	DisplayName   string     `json:"display_name"`
	PhoneE164     string     `json:"phone_e164"`
	International string     `json:"international"`
	Status        string     `json:"status"`
	Rsvp          string     `json:"rsvp"`
	CallCount     int64      `json:"call_count"`
	LastCalledAt  *time.Time `json:"last_called_at"`
	LastOutcome   string     `json:"last_outcome"`
	NeedsCall     bool       `json:"needs_call"`
}

type CallRepository interface {
	ListCallGuests(ctx context.Context, eventID, owner uuid.UUID) ([]CallGuest, error)
	InsertCall(ctx context.Context, owner, invitationID uuid.UUID, outcome, note string) (CallLog, error)
	ListInvitationCalls(ctx context.Context, owner, invitationID uuid.UUID) ([]CallLog, error)
	DeleteCall(ctx context.Context, owner, id uuid.UUID) error
}
