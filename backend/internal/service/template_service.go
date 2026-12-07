package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	tpl "github.com/swayam/guest-manager/internal/template"
)

type TemplateService struct {
	templates domain.TemplateRepository
	events    domain.EventRepository
	guests    domain.GuestRepository
	renderer  tpl.Renderer
	audit     domain.AuditLogger
}

func NewTemplateService(t domain.TemplateRepository, e domain.EventRepository, g domain.GuestRepository, r tpl.Renderer, a domain.AuditLogger) *TemplateService {
	return &TemplateService{templates: t, events: e, guests: g, renderer: r, audit: a}
}

func validKind(kind string) error {
	if kind != "invite" && kind != "reminder" {
		return domain.Invalid("template kind must be invite or reminder")
	}
	return nil
}

func EventInfo(e domain.Event) tpl.EventInfo {
	return tpl.EventInfo{
		Name: e.Name, Slug: e.Slug, StartsAt: e.StartsAt, EndsAt: e.EndsAt, Timezone: e.Timezone,
		VenueName: e.VenueName, VenueAddress: e.VenueAddress, MapURL: e.MapURL, Description: e.Description,
	}
}

// Get returns the saved template or the built-in default for the kind.
func (s *TemplateService) Get(ctx context.Context, actor domain.Actor, eventID uuid.UUID, kind string) (domain.MessageTemplate, error) {
	if err := validKind(kind); err != nil {
		return domain.MessageTemplate{}, err
	}
	if _, err := s.events.GetEvent(ctx, actor.UserID, eventID); err != nil {
		return domain.MessageTemplate{}, err
	}
	t, err := s.templates.GetTemplate(ctx, eventID, kind, "whatsapp")
	if errors.Is(err, domain.ErrNotFound) {
		body := tpl.DefaultInvite
		if kind == "reminder" {
			body = tpl.DefaultReminder
		}
		return domain.MessageTemplate{
			EventID: eventID, Kind: kind, Channel: "whatsapp", Body: body,
			IncludeImage: kind == "invite", IncludeCalendar: true, IsDefault: true,
		}, nil
	}
	return t, err
}

func (s *TemplateService) Save(ctx context.Context, actor domain.Actor, t domain.MessageTemplate) (domain.MessageTemplate, error) {
	if err := validKind(t.Kind); err != nil {
		return t, err
	}
	t.Body = strings.TrimSpace(t.Body)
	if t.Body == "" {
		return t, domain.Invalid("template body cannot be empty")
	}
	if len(t.Body) > 1024 {
		return t, domain.Invalid("template is too long for a WhatsApp image caption (1024 characters max)")
	}
	if u := tpl.Unknown(t.Body); len(u) > 0 {
		return t, domain.Invalid("unknown placeholder: {{" + strings.Join(u, "}}, {{") + "}}")
	}
	if _, err := s.events.GetEvent(ctx, actor.UserID, t.EventID); err != nil {
		return t, err
	}
	t.Channel = "whatsapp"
	saved, err := s.templates.SaveTemplate(ctx, t, actor.UserID)
	if err != nil {
		return saved, err
	}
	s.audit.Record(ctx, actor, "template.saved", "event", t.EventID.String(), map[string]any{"kind": t.Kind})
	return saved, nil
}

type PreviewRequest struct {
	Kind         string     `json:"kind"`
	Body         *string    `json:"body"`          // unsaved draft; defaults to the saved template
	InvitationID *uuid.UUID `json:"invitation_id"` // render for this guest
	DisplayName  *string    `json:"display_name"`  // or with this name
}

type PreviewResult struct {
	Text      string `json:"text"`
	Length    int    `json:"length"`
	TooLong   bool   `json:"too_long"`
	Recipient string `json:"recipient,omitempty"`
}

func (s *TemplateService) Preview(ctx context.Context, actor domain.Actor, eventID uuid.UUID, req PreviewRequest) (PreviewResult, error) {
	if req.Kind == "" {
		req.Kind = "invite"
	}
	t, err := s.Get(ctx, actor, eventID, req.Kind)
	if err != nil {
		return PreviewResult{}, err
	}
	body := t.Body
	if req.Body != nil {
		body = *req.Body
	}
	e, err := s.events.GetEvent(ctx, actor.UserID, eventID)
	if err != nil {
		return PreviewResult{}, err
	}
	name, recipient := "Mausi", ""
	if req.DisplayName != nil && strings.TrimSpace(*req.DisplayName) != "" {
		name = *req.DisplayName
	}
	if req.InvitationID != nil {
		inv, err := s.guests.GetInvitation(ctx, actor.UserID, *req.InvitationID)
		if err != nil {
			return PreviewResult{}, err
		}
		name, recipient = inv.DisplayName, inv.International
	}
	text := s.renderer.Render(body, EventInfo(e), name)
	n := len([]rune(text))
	return PreviewResult{Text: text, Length: n, TooLong: n > 1024, Recipient: recipient}, nil
}

// PublicEvent resolves /c/{slug} without authentication.
func (s *TemplateService) PublicEvent(ctx context.Context, slug string) (domain.Event, error) {
	return s.templates.GetEventBySlug(ctx, slug)
}
