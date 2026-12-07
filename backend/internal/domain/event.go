package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventEngagement EventType = "engagement"
	EventMarriage   EventType = "marriage"
	EventReception  EventType = "reception"
	EventOther      EventType = "other"
)

func (t EventType) Valid() bool {
	switch t {
	case EventEngagement, EventMarriage, EventReception, EventOther:
		return true
	}
	return false
}

// Event is shared by all users.
type Event struct {
	ID           uuid.UUID `json:"id"`
	Slug         string    `json:"slug"`
	Name         string    `json:"name"`
	Type         EventType `json:"type"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	Timezone     string    `json:"timezone"`
	VenueName    string    `json:"venue_name"`
	VenueAddress string    `json:"venue_address"`
	MapURL       string    `json:"map_url"`
	DressCode    string    `json:"dress_code"`
	Description  string    `json:"description"`
	MyGuestCount int64     `json:"my_guest_count"`
}

// EventInput is used for create (all set) and patch (nil = unchanged).
type EventInput struct {
	Slug         *string
	Name         *string
	Type         *EventType
	StartsAt     *time.Time
	EndsAt       *time.Time
	Timezone     *string
	VenueName    *string
	VenueAddress *string
	MapURL       *string
	DressCode    *string
	Description  *string
}

// EventStats is the delivery funnel for one event. Sent/Delivered/Read are
// cumulative: a read message also counts as delivered and sent.
type EventStats struct {
	EventID   uuid.UUID `json:"event_id"`
	Guests    int64     `json:"guests"`
	Queued    int64     `json:"queued"`
	Sent      int64     `json:"sent"`
	Delivered int64     `json:"delivered"`
	Read      int64     `json:"read"`
	Failed    int64     `json:"failed"`
}

type EventRepository interface {
	EventStats(ctx context.Context, viewer uuid.UUID, allUsers bool) ([]EventStats, error)
	ListEvents(ctx context.Context, viewer uuid.UUID) ([]Event, error)
	GetEvent(ctx context.Context, viewer, id uuid.UUID) (Event, error)
	CreateEvent(ctx context.Context, in Event, createdBy uuid.UUID) (uuid.UUID, error)
	UpdateEvent(ctx context.Context, id uuid.UUID, in EventInput) error
}

type InvitationStatus string

const (
	InvitationDraft InvitationStatus = "draft"
)

type Invitation struct {
	ID            uuid.UUID `json:"id"`
	EventID       uuid.UUID `json:"event_id"`
	ContactID     uuid.UUID `json:"contact_id"`
	FullName      string    `json:"full_name"`
	PhoneE164     string    `json:"phone_e164"`
	International string    `json:"international"`
	DisplayName   string    `json:"display_name"`
	Status        string    `json:"status"`
	Rsvp          string    `json:"rsvp"`
	PartySize     int32     `json:"party_size"`
	AlsoInvitedBy []string  `json:"also_invited_by"`
	CreatedAt     time.Time `json:"created_at"` // when the guest was added to this event
}

type GuestInput struct {
	ContactID   uuid.UUID
	DisplayName string
}

type GuestListResult struct {
	Added        int `json:"added"`
	Updated      int `json:"updated"`
	Removed      int `json:"removed"`
	KeptNotDraft int `json:"kept_not_draft"`
}

type InvitationPatch struct {
	DisplayName *string
	Rsvp        *string
	PartySize   *int32
}

type GuestRepository interface {
	ListInvitations(ctx context.Context, eventID, owner uuid.UUID) ([]Invitation, error)
	GetInvitation(ctx context.Context, owner, id uuid.UUID) (Invitation, error)
	// SaveGuestList upserts guests (and their default display names) and
	// removes draft invitations for removeIDs, in one transaction.
	SaveGuestList(ctx context.Context, eventID, owner uuid.UUID, guests []GuestInput, removeIDs []uuid.UUID) (GuestListResult, error)
	UpdateInvitation(ctx context.Context, owner, id uuid.UUID, p InvitationPatch) error
	DeleteDraftInvitation(ctx context.Context, owner, id uuid.UUID) error
}
