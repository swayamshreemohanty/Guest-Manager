package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type TemplateRepo struct{ s *Store }

func NewTemplateRepo(s *Store) *TemplateRepo { return &TemplateRepo{s: s} }

func toTemplate(t db.MessageTemplate) domain.MessageTemplate {
	u := t.UpdatedAt
	return domain.MessageTemplate{
		ID: t.ID, EventID: t.EventID, Kind: t.Kind, Channel: t.Channel, Body: t.Body,
		IncludeImage: t.IncludeImage, IncludeCalendar: t.IncludeCalendar, UpdatedAt: &u,
	}
}

func (r *TemplateRepo) GetTemplate(ctx context.Context, eventID uuid.UUID, kind, channel string) (domain.MessageTemplate, error) {
	t, err := r.s.q.GetTemplate(ctx, db.GetTemplateParams{EventID: eventID, Kind: kind, Channel: channel})
	if err != nil {
		return domain.MessageTemplate{}, mapErr(err)
	}
	return toTemplate(t), nil
}

func (r *TemplateRepo) SaveTemplate(ctx context.Context, t domain.MessageTemplate, by uuid.UUID) (domain.MessageTemplate, error) {
	row, err := r.s.q.UpsertTemplate(ctx, db.UpsertTemplateParams{
		EventID: t.EventID, Kind: t.Kind, Channel: t.Channel, Body: t.Body,
		IncludeImage: t.IncludeImage, IncludeCalendar: t.IncludeCalendar,
		UpdatedBy: uuid.NullUUID{UUID: by, Valid: by != uuid.Nil},
	})
	if err != nil {
		return domain.MessageTemplate{}, mapErr(err)
	}
	return toTemplate(row), nil
}

func (r *TemplateRepo) GetEventBySlug(ctx context.Context, slug string) (domain.Event, error) {
	e, err := r.s.q.GetEventBySlug(ctx, slug)
	if err != nil {
		return domain.Event{}, mapErr(err)
	}
	return domain.Event{
		ID: e.ID, Slug: e.Slug, Name: e.Name, Type: domain.EventType(e.Type), StartsAt: e.StartsAt.UTC(),
		EndsAt: e.EndsAt.UTC(), Timezone: e.Timezone, VenueName: e.VenueName, VenueAddress: e.VenueAddress,
		MapURL: e.MapUrl, DressCode: e.DressCode, Description: e.Description,
	}, nil
}
