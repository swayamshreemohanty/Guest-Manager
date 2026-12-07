package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/media"
	"github.com/swayam/guest-manager/internal/service"
)

type CommitImportRequest struct {
	Overrides []service.ImportOverride `json:"overrides"`
	TagNames  []string                 `json:"tag_names"`
}

type ContactList struct {
	Items []domain.Contact `json:"items"`
	Total int64            `json:"total"`
}

type ContactRequest struct {
	FullName           *string `json:"full_name"`
	Phone              *string `json:"phone"`
	Region             *string `json:"region"`
	Email              *string `json:"email"`
	DefaultDisplayName *string `json:"default_display_name"`
	Notes              *string `json:"notes"`
}

func (r ContactRequest) ToInput() service.ContactInput {
	return service.ContactInput{
		FullName: r.FullName, Phone: r.Phone, Region: r.Region, Email: r.Email,
		DefaultDisplayName: r.DefaultDisplayName, Notes: r.Notes,
	}
}

type TagList struct {
	Items []domain.Tag `json:"items"`
}

type TagRequest struct {
	Name   string `json:"name" binding:"required"`
	Colour string `json:"colour"`
}

type TagContactsRequest struct {
	ContactIDs []uuid.UUID `json:"contact_ids" binding:"required"`
	TagID      uuid.UUID   `json:"tag_id" binding:"required"`
	Action     string      `json:"action" binding:"required,oneof=add remove"`
}

type Affected struct {
	Affected int64 `json:"affected"`
}

type EventList struct {
	Items []domain.Event `json:"items"`
}

type EventRequest struct {
	Slug         *string    `json:"slug"`
	Name         *string    `json:"name"`
	Type         *string    `json:"type" binding:"omitempty,oneof=engagement marriage reception other"`
	StartsAt     *time.Time `json:"starts_at"`
	EndsAt       *time.Time `json:"ends_at"`
	Timezone     *string    `json:"timezone"`
	VenueName    *string    `json:"venue_name"`
	VenueAddress *string    `json:"venue_address"`
	MapURL       *string    `json:"map_url"`
	DressCode    *string    `json:"dress_code"`
	Description  *string    `json:"description"`
}

func (r EventRequest) ToInput() domain.EventInput {
	in := domain.EventInput{
		Slug: r.Slug, Name: r.Name, StartsAt: r.StartsAt, EndsAt: r.EndsAt, Timezone: r.Timezone,
		VenueName: r.VenueName, VenueAddress: r.VenueAddress, MapURL: r.MapURL, DressCode: r.DressCode,
		Description: r.Description,
	}
	if r.Type != nil {
		t := domain.EventType(*r.Type)
		in.Type = &t
	}
	return in
}

type InvitationList struct {
	Items []domain.Invitation `json:"items"`
}

type GuestItem struct {
	ContactID   uuid.UUID `json:"contact_id" binding:"required"`
	DisplayName string    `json:"display_name"`
}

type SaveGuestsRequest struct {
	Guests           []GuestItem `json:"guests" binding:"dive"`
	RemoveContactIDs []uuid.UUID `json:"remove_contact_ids"`
}

type InvitationPatchRequest struct {
	DisplayName *string `json:"display_name"`
	Rsvp        *string `json:"rsvp"`
	PartySize   *int32  `json:"party_size"`
}

type TemplateRequest struct {
	Body            string `json:"body" binding:"required"`
	IncludeImage    bool   `json:"include_image"`
	IncludeCalendar bool   `json:"include_calendar"`
}

type MediaList struct {
	Items []media.Asset `json:"items"`
}

type EventStatsList struct {
	Items []domain.EventStats `json:"items"`
}
