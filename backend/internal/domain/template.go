package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type MessageTemplate struct {
	ID              uuid.UUID  `json:"id"` // uuid.Nil until saved
	EventID         uuid.UUID  `json:"event_id"`
	Kind            string     `json:"kind"` // invite | reminder
	Channel         string     `json:"channel"`
	Body            string     `json:"body"`
	IncludeImage    bool       `json:"include_image"`
	IncludeCalendar bool       `json:"include_calendar"`
	IsDefault       bool       `json:"is_default"` // true when nothing is saved yet
	UpdatedAt       *time.Time `json:"updated_at"`
}

type TemplateRepository interface {
	GetTemplate(ctx context.Context, eventID uuid.UUID, kind, channel string) (MessageTemplate, error)
	SaveTemplate(ctx context.Context, t MessageTemplate, by uuid.UUID) (MessageTemplate, error)
	GetEventBySlug(ctx context.Context, slug string) (Event, error)
}
