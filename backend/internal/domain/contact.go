package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Tag struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Colour string    `json:"colour"`
}

// InvitationRef is the slice of an invitation shown next to a contact.
type InvitationRef struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"display_name"`
	Status      string    `json:"status"`
	// CreatedAt is when the guest was added to the event's list (newest-added guests are shown first).
	CreatedAt time.Time `json:"created_at"`
}

// Contact is a read model; it is owned by one user.
type Contact struct {
	ID                 uuid.UUID      `json:"id"`
	OwnerUserID        uuid.UUID      `json:"-"`
	FullName           string         `json:"full_name"`
	PhoneE164          string         `json:"phone_e164"`
	PhoneRegion        string         `json:"phone_region"`
	International      string         `json:"international"`
	Email              *string        `json:"email"`
	DefaultDisplayName *string        `json:"default_display_name"`
	Source             string         `json:"source"`
	Notes              *string        `json:"notes"`
	Tags               []Tag          `json:"tags"`
	CreatedAt          time.Time      `json:"created_at"`
	Invitation         *InvitationRef `json:"invitation,omitempty"`
	AlsoInvitedBy      []string       `json:"also_invited_by,omitempty"`
}

type ContactFilter struct {
	OwnerID uuid.UUID
	Q       string
	TagID   *uuid.UUID
	EventID *uuid.UUID
	Invited *bool
	Limit   int32
	Offset  int32
}

type NewContact struct {
	FullName           string
	PhoneE164          string
	PhoneRegion        string
	Email              *string
	DefaultDisplayName *string
	Source             string
}

type ContactPatch struct {
	FullName           *string
	DefaultDisplayName *string
	Email              *string
	Notes              *string
	PhoneE164          *string
	PhoneRegion        *string
}

type ImportResult struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	Invalid int `json:"invalid"`
}

type ContactRepository interface {
	ListContacts(ctx context.Context, f ContactFilter) ([]Contact, int64, error)
	GetContact(ctx context.Context, owner, id uuid.UUID) (Contact, error)
	CreateContact(ctx context.Context, owner uuid.UUID, c NewContact) (Contact, error)
	UpdateContact(ctx context.Context, owner, id uuid.UUID, p ContactPatch) (Contact, error)
	DeleteContact(ctx context.Context, owner, id uuid.UUID) error
	ExistingPhones(ctx context.Context, owner uuid.UUID, phones []string) (map[string]uuid.UUID, error)
	// ImportContacts upserts contacts and tags them in one transaction.
	// It returns how many were newly created.
	ImportContacts(ctx context.Context, owner uuid.UUID, cs []NewContact, tagNames []string) (created int, err error)
}

type TagRepository interface {
	ListTags(ctx context.Context, owner uuid.UUID) ([]Tag, error)
	CreateTag(ctx context.Context, owner uuid.UUID, name, colour string) (Tag, error)
	DeleteTag(ctx context.Context, owner, id uuid.UUID) error
	TagContacts(ctx context.Context, owner, tagID uuid.UUID, contactIDs []uuid.UUID, add bool) (int64, error)
}
