package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type EventRepo struct{ s *Store }

func NewEventRepo(s *Store) *EventRepo { return &EventRepo{s: s} }

func (r *EventRepo) ListEvents(ctx context.Context, viewer uuid.UUID) ([]domain.Event, error) {
	rows, err := r.s.q.ListEvents(ctx, viewer)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Event, len(rows))
	for i, e := range rows {
		out[i] = domain.Event{
			ID: e.ID, Slug: e.Slug, Name: e.Name, Type: domain.EventType(e.Type), StartsAt: e.StartsAt.UTC(),
			EndsAt: e.EndsAt.UTC(), Timezone: e.Timezone, VenueName: e.VenueName, VenueAddress: e.VenueAddress,
			MapURL: e.MapUrl, DressCode: e.DressCode, Description: e.Description, MyGuestCount: e.MyGuestCount,
		}
	}
	return out, nil
}

func (r *EventRepo) GetEvent(ctx context.Context, viewer, id uuid.UUID) (domain.Event, error) {
	e, err := r.s.q.GetEvent(ctx, db.GetEventParams{OwnerID: viewer, ID: id})
	if err != nil {
		return domain.Event{}, mapErr(err)
	}
	return domain.Event{
		ID: e.ID, Slug: e.Slug, Name: e.Name, Type: domain.EventType(e.Type), StartsAt: e.StartsAt.UTC(),
		EndsAt: e.EndsAt.UTC(), Timezone: e.Timezone, VenueName: e.VenueName, VenueAddress: e.VenueAddress,
		MapURL: e.MapUrl, DressCode: e.DressCode, Description: e.Description, MyGuestCount: e.MyGuestCount,
	}, nil
}

func (r *EventRepo) CreateEvent(ctx context.Context, e domain.Event, by uuid.UUID) (uuid.UUID, error) {
	id, err := r.s.q.CreateEvent(ctx, db.CreateEventParams{
		Slug: e.Slug, Name: e.Name, Type: string(e.Type), StartsAt: e.StartsAt, EndsAt: e.EndsAt,
		Timezone: e.Timezone, VenueName: e.VenueName, VenueAddress: e.VenueAddress, MapUrl: e.MapURL,
		DressCode: e.DressCode, Description: e.Description, CreatedBy: uuid.NullUUID{UUID: by, Valid: true},
	})
	return id, mapErr(err)
}

func (r *EventRepo) UpdateEvent(ctx context.Context, id uuid.UUID, in domain.EventInput) error {
	p := db.UpdateEventParams{
		ID: id, Slug: in.Slug, Name: in.Name, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Timezone: in.Timezone,
		VenueName: in.VenueName, VenueAddress: in.VenueAddress, MapUrl: in.MapURL, DressCode: in.DressCode,
		Description: in.Description,
	}
	if in.Type != nil {
		t := string(*in.Type)
		p.Type = &t
	}
	return mapErr(r.s.q.UpdateEvent(ctx, p))
}

type GuestRepo struct{ s *Store }

func NewGuestRepo(s *Store) *GuestRepo { return &GuestRepo{s: s} }

func (r *GuestRepo) ListInvitations(ctx context.Context, eventID, owner uuid.UUID) ([]domain.Invitation, error) {
	rows, err := r.s.q.ListEventInvitations(ctx, db.ListEventInvitationsParams{EventID: eventID, OwnerUserID: owner})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Invitation, len(rows))
	phones := make([]string, len(rows))
	for i, x := range rows {
		out[i] = domain.Invitation{
			ID: x.ID, EventID: x.EventID, ContactID: x.ContactID, FullName: x.FullName, PhoneE164: x.PhoneE164,
			International: international(x.PhoneE164, ""), DisplayName: x.DisplayName, Status: x.Status,
			Rsvp: x.Rsvp, PartySize: x.PartySize, AlsoInvitedBy: []string{}, CreatedAt: x.CreatedAt.UTC(),
		}
		phones[i] = x.PhoneE164
	}
	if len(out) == 0 {
		return out, nil
	}
	others, err := r.s.q.ListOtherInviters(ctx, db.ListOtherInvitersParams{EventID: eventID, OwnerUserID: owner, Phones: phones})
	if err != nil {
		return nil, mapErr(err)
	}
	byPhone := map[string][]string{}
	for _, o := range others {
		byPhone[o.PhoneE164] = append(byPhone[o.PhoneE164], o.Name)
	}
	for i := range out {
		if n, ok := byPhone[out[i].PhoneE164]; ok {
			out[i].AlsoInvitedBy = n
		}
	}
	return out, nil
}

func (r *GuestRepo) GetInvitation(ctx context.Context, owner, id uuid.UUID) (domain.Invitation, error) {
	x, err := r.s.q.GetInvitation(ctx, db.GetInvitationParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return domain.Invitation{}, mapErr(err)
	}
	return domain.Invitation{
		ID: x.ID, EventID: x.EventID, ContactID: x.ContactID, FullName: x.FullName, PhoneE164: x.PhoneE164,
		International: international(x.PhoneE164, ""), DisplayName: x.DisplayName, Status: x.Status,
		Rsvp: x.Rsvp, PartySize: x.PartySize, AlsoInvitedBy: []string{}, CreatedAt: x.CreatedAt.UTC(),
	}, nil
}

func (r *GuestRepo) SaveGuestList(ctx context.Context, eventID, owner uuid.UUID, guests []domain.GuestInput, removeIDs []uuid.UUID) (domain.GuestListResult, error) {
	var res domain.GuestListResult
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		existing, err := q.ListEventInvitations(ctx, db.ListEventInvitationsParams{EventID: eventID, OwnerUserID: owner})
		if err != nil {
			return err
		}
		had := make(map[uuid.UUID]bool, len(existing))
		for _, x := range existing {
			had[x.ContactID] = true
		}
		for _, g := range guests {
			n, err := q.UpsertInvitation(ctx, db.UpsertInvitationParams{
				EventID: eventID, DisplayName: g.DisplayName, ContactID: g.ContactID, OwnerID: owner,
			})
			if err != nil {
				return err
			}
			if n == 0 {
				return domain.Invalid("contact " + g.ContactID.String() + " is not in your contacts")
			}
			name := g.DisplayName
			if err := q.SetContactDefaultDisplayName(ctx, db.SetContactDefaultDisplayNameParams{
				ID: g.ContactID, OwnerUserID: owner, DefaultDisplayName: &name,
			}); err != nil {
				return err
			}
			if had[g.ContactID] {
				res.Updated++
			} else {
				res.Added++
			}
		}
		if len(removeIDs) > 0 {
			n, err := q.DeleteDraftInvitations(ctx, db.DeleteDraftInvitationsParams{EventID: eventID, OwnerUserID: owner, ContactIds: removeIDs})
			if err != nil {
				return err
			}
			res.Removed = int(n)
			present := 0
			for _, id := range removeIDs {
				if had[id] {
					present++
				}
			}
			res.KeptNotDraft = present - int(n)
		}
		return nil
	})
	return res, mapErr(err)
}

func (r *GuestRepo) UpdateInvitation(ctx context.Context, owner, id uuid.UUID, p domain.InvitationPatch) error {
	return mapErr(r.s.q.UpdateInvitation(ctx, db.UpdateInvitationParams{
		ID: id, OwnerID: owner, DisplayName: p.DisplayName, Rsvp: p.Rsvp, PartySize: p.PartySize,
	}))
}

func (r *GuestRepo) DeleteDraftInvitation(ctx context.Context, owner, id uuid.UUID) error {
	n, err := r.s.q.DeleteInvitation(ctx, db.DeleteInvitationParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.Invalid("only invitations that have not been sent can be removed")
	}
	return nil
}

func (r *EventRepo) EventStats(ctx context.Context, viewer uuid.UUID, allUsers bool) ([]domain.EventStats, error) {
	rows, err := r.s.q.EventDeliveryStats(ctx, db.EventDeliveryStatsParams{AllUsers: allUsers, OwnerID: viewer})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.EventStats, len(rows))
	for i, x := range rows {
		out[i] = domain.EventStats{EventID: x.EventID, Guests: x.Guests, Queued: x.Queued, Sent: x.Sent,
			Delivered: x.Delivered, Read: x.Read, Failed: x.Failed}
	}
	return out, nil
}
