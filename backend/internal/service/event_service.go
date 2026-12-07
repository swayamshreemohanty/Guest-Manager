package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type EventService struct {
	events domain.EventRepository
	guests domain.GuestRepository
	audit  domain.AuditLogger
}

func NewEventService(e domain.EventRepository, g domain.GuestRepository, a domain.AuditLogger) *EventService {
	return &EventService{events: e, guests: g, audit: a}
}

func (s *EventService) List(ctx context.Context, actor domain.Actor) ([]domain.Event, error) {
	return s.events.ListEvents(ctx, actor.UserID)
}

func (s *EventService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.Event, error) {
	return s.events.GetEvent(ctx, actor.UserID, id)
}

// Stats returns per-event delivery counts. allUsers is honoured for admins only.
func (s *EventService) Stats(ctx context.Context, actor domain.Actor, allUsers bool) ([]domain.EventStats, error) {
	return s.events.EventStats(ctx, actor.UserID, allUsers && actor.IsAdmin())
}

// Slugify turns "Annual Meetup — Rina & Sam" into "annual-meetup-rina-sam".
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func (s *EventService) Create(ctx context.Context, actor domain.Actor, in domain.EventInput) (domain.Event, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.Event{}, err
	}
	if in.Name == nil || strings.TrimSpace(*in.Name) == "" || in.Type == nil || in.StartsAt == nil || in.EndsAt == nil {
		return domain.Event{}, domain.Invalid("name, type, starts_at and ends_at are required")
	}
	e := domain.Event{
		Name: strings.TrimSpace(*in.Name), Type: *in.Type, StartsAt: in.StartsAt.UTC(), EndsAt: in.EndsAt.UTC(),
		Timezone: "Asia/Kolkata", VenueName: deref(in.VenueName), VenueAddress: deref(in.VenueAddress),
		MapURL: deref(in.MapURL), DressCode: deref(in.DressCode), Description: deref(in.Description),
	}
	if in.Timezone != nil && *in.Timezone != "" {
		e.Timezone = *in.Timezone
	}
	e.Slug = Slugify(e.Name)
	if in.Slug != nil && *in.Slug != "" {
		e.Slug = *in.Slug
	}
	if err := validateEvent(e); err != nil {
		return domain.Event{}, err
	}
	id, err := s.events.CreateEvent(ctx, e, actor.UserID)
	if err != nil {
		return domain.Event{}, err
	}
	s.audit.Record(ctx, actor, "event.created", "event", id.String(), map[string]any{"name": e.Name})
	return s.events.GetEvent(ctx, actor.UserID, id)
}

func (s *EventService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in domain.EventInput) (domain.Event, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.Event{}, err
	}
	cur, err := s.events.GetEvent(ctx, actor.UserID, id)
	if err != nil {
		return domain.Event{}, err
	}
	// Validate the merged result before writing.
	merged := cur
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = strings.TrimSpace(*v)
		}
	}
	set(&merged.Slug, in.Slug)
	set(&merged.Name, in.Name)
	set(&merged.Timezone, in.Timezone)
	if in.Type != nil {
		merged.Type = *in.Type
	}
	if in.StartsAt != nil {
		t := in.StartsAt.UTC()
		merged.StartsAt, in.StartsAt = t, &t
	}
	if in.EndsAt != nil {
		t := in.EndsAt.UTC()
		merged.EndsAt, in.EndsAt = t, &t
	}
	if err := validateEvent(merged); err != nil {
		return domain.Event{}, err
	}
	if err := s.events.UpdateEvent(ctx, id, in); err != nil {
		return domain.Event{}, err
	}
	s.audit.Record(ctx, actor, "event.updated", "event", id.String(), nil)
	return s.events.GetEvent(ctx, actor.UserID, id)
}

func validateEvent(e domain.Event) error {
	switch {
	case e.Name == "":
		return domain.Invalid("name is required")
	case !e.Type.Valid():
		return domain.Invalid("type must be engagement, marriage, reception or other")
	case !slugRe.MatchString(e.Slug):
		return domain.Invalid("slug may contain only lowercase letters, digits and dashes")
	case !e.EndsAt.After(e.StartsAt):
		return domain.Invalid("ends_at must be after starts_at")
	}
	if _, err := time.LoadLocation(e.Timezone); err != nil {
		return domain.Invalid("timezone must be an IANA name like Asia/Kolkata")
	}
	return nil
}

// --- Guest list ---

func (s *EventService) ListInvitations(ctx context.Context, actor domain.Actor, eventID uuid.UUID) ([]domain.Invitation, error) {
	if _, err := s.events.GetEvent(ctx, actor.UserID, eventID); err != nil {
		return nil, err
	}
	return s.guests.ListInvitations(ctx, eventID, actor.UserID)
}

func (s *EventService) SaveGuestList(ctx context.Context, actor domain.Actor, eventID uuid.UUID, guests []domain.GuestInput, remove []uuid.UUID) (domain.GuestListResult, error) {
	if _, err := s.events.GetEvent(ctx, actor.UserID, eventID); err != nil {
		return domain.GuestListResult{}, err
	}
	seen := map[uuid.UUID]bool{}
	clean := make([]domain.GuestInput, 0, len(guests))
	for _, g := range guests {
		g.DisplayName = strings.TrimSpace(g.DisplayName)
		if g.DisplayName == "" {
			return domain.GuestListResult{}, domain.Invalid("every guest needs a display name")
		}
		if len(g.DisplayName) > 80 {
			return domain.GuestListResult{}, domain.Invalid("display names must be 80 characters or fewer")
		}
		if !seen[g.ContactID] {
			seen[g.ContactID] = true
			clean = append(clean, g)
		}
	}
	var rm []uuid.UUID
	for _, id := range remove {
		if !seen[id] {
			rm = append(rm, id)
		}
	}
	res, err := s.guests.SaveGuestList(ctx, eventID, actor.UserID, clean, rm)
	if err != nil {
		return res, err
	}
	s.audit.Record(ctx, actor, "guests.saved", "event", eventID.String(), map[string]any{
		"added": res.Added, "updated": res.Updated, "removed": res.Removed,
	})
	return res, nil
}

func (s *EventService) UpdateInvitation(ctx context.Context, actor domain.Actor, id uuid.UUID, p domain.InvitationPatch) (domain.Invitation, error) {
	if p.DisplayName != nil {
		t := strings.TrimSpace(*p.DisplayName)
		if t == "" {
			return domain.Invitation{}, domain.Invalid("display_name cannot be empty")
		}
		p.DisplayName = &t
	}
	if p.Rsvp != nil && *p.Rsvp != "pending" && *p.Rsvp != "attending" && *p.Rsvp != "declined" {
		return domain.Invitation{}, domain.Invalid("rsvp must be pending, attending or declined")
	}
	if p.PartySize != nil && (*p.PartySize < 1 || *p.PartySize > 50) {
		return domain.Invitation{}, domain.Invalid("party_size must be between 1 and 50")
	}
	if _, err := s.guests.GetInvitation(ctx, actor.UserID, id); err != nil {
		return domain.Invitation{}, err
	}
	if err := s.guests.UpdateInvitation(ctx, actor.UserID, id, p); err != nil {
		return domain.Invitation{}, err
	}
	return s.guests.GetInvitation(ctx, actor.UserID, id)
}

func (s *EventService) DeleteInvitation(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if _, err := s.guests.GetInvitation(ctx, actor.UserID, id); err != nil {
		return err
	}
	return s.guests.DeleteDraftInvitation(ctx, actor.UserID, id)
}
