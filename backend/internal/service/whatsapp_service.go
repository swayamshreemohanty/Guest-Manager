package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

// WhatsAppService manages the signed-in user's linked WhatsApp numbers.
type WhatsAppService struct {
	devices domain.DeviceRepository
	linker  domain.WhatsAppLinker // nil when WHATSAPP_MODE=link
	audit   domain.AuditLogger
}

func NewWhatsAppService(d domain.DeviceRepository, l domain.WhatsAppLinker, a domain.AuditLogger) *WhatsAppService {
	return &WhatsAppService{devices: d, linker: l, audit: a}
}

var errLinkMode = domain.Invalid("automatic WhatsApp sending is off on this server (WHATSAPP_MODE=link); use Open in WhatsApp instead")

func (s *WhatsAppService) Enabled() bool { return s.linker != nil }

func (s *WhatsAppService) withConn(d domain.WhatsAppDevice) domain.WhatsAppDevice {
	if s.linker != nil {
		d.Connected = s.linker.IsConnected(d.ID)
	}
	return d
}

func (s *WhatsAppService) List(ctx context.Context, actor domain.Actor) ([]domain.WhatsAppDevice, error) {
	ds, err := s.devices.ListUserDevices(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	for i := range ds {
		ds[i] = s.withConn(ds[i])
	}
	return ds, nil
}

func (s *WhatsAppService) Get(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.WhatsAppDevice, error) {
	d, err := s.devices.GetUserDevice(ctx, actor.UserID, id)
	if err != nil {
		return d, err
	}
	return s.withConn(d), nil
}

// Create adds a pending device; the QR stream links it.
func (s *WhatsAppService) Create(ctx context.Context, actor domain.Actor, label string) (domain.WhatsAppDevice, error) {
	if s.linker == nil {
		return domain.WhatsAppDevice{}, errLinkMode
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = "My WhatsApp"
	}
	if len(label) > 60 {
		return domain.WhatsAppDevice{}, domain.Invalid("label must be 60 characters or fewer")
	}
	d, err := s.devices.CreateDevice(ctx, actor.UserID, label)
	if err != nil {
		return d, err
	}
	s.audit.Record(ctx, actor, "whatsapp.device_created", "whatsapp_device", d.ID.String(), map[string]any{"label": label})
	return d, nil
}

// Pair streams QR codes for a pending or logged-out device.
func (s *WhatsAppService) Pair(ctx context.Context, actor domain.Actor, id uuid.UUID) (<-chan domain.PairEvent, error) {
	if s.linker == nil {
		return nil, errLinkMode
	}
	d, err := s.devices.GetUserDevice(ctx, actor.UserID, id)
	if err != nil {
		return nil, err
	}
	if d.Status == domain.DeviceLinked || d.Status == domain.DevicePaused {
		if s.linker.IsConnected(d.ID) {
			return nil, domain.Invalid("this number is already linked; unlink it first to link again")
		}
	}
	return s.linker.Pair(ctx, d.ID, d.JID)
}

func (s *WhatsAppService) SetPaused(ctx context.Context, actor domain.Actor, id uuid.UUID, paused bool) (domain.WhatsAppDevice, error) {
	d, err := s.devices.GetUserDevice(ctx, actor.UserID, id)
	if err != nil {
		return d, err
	}
	if d.Status != domain.DeviceLinked && d.Status != domain.DevicePaused {
		return d, domain.Invalid("only a linked number can be paused or resumed")
	}
	status, action := domain.DeviceLinked, "whatsapp.device_resumed"
	if paused {
		status, action = domain.DevicePaused, "whatsapp.device_paused"
	}
	if err := s.devices.SetDeviceStatus(ctx, id, status); err != nil {
		return d, err
	}
	s.audit.Record(ctx, actor, action, "whatsapp_device", id.String(), nil)
	return s.Get(ctx, actor, id)
}

func (s *WhatsAppService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, label *string, makeDefault bool) (domain.WhatsAppDevice, error) {
	if label != nil {
		l := strings.TrimSpace(*label)
		if l == "" || len(l) > 60 {
			return domain.WhatsAppDevice{}, domain.Invalid("label must be 1–60 characters")
		}
		label = &l
	}
	if err := s.devices.UpdateDevice(ctx, actor.UserID, id, label, makeDefault); err != nil {
		return domain.WhatsAppDevice{}, err
	}
	s.audit.Record(ctx, actor, "whatsapp.device_updated", "whatsapp_device", id.String(), map[string]any{"default": makeDefault})
	return s.Get(ctx, actor, id)
}

// Unlink logs the number out of WhatsApp and removes it.
func (s *WhatsAppService) Unlink(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	d, err := s.devices.GetUserDevice(ctx, actor.UserID, id)
	if err != nil {
		return err
	}
	if s.linker != nil {
		if err := s.linker.Unlink(ctx, d.ID, d.JID); err != nil {
			return err
		}
	}
	if err := s.devices.DeleteDevice(ctx, actor.UserID, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "whatsapp.device_unlinked", "whatsapp_device", id.String(), map[string]any{"phone": d.Phone})
	return nil
}
