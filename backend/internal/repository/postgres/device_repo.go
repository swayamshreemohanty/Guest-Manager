package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

// DeviceRepo stores user_whatsapp_devices.
type DeviceRepo struct{ s *Store }

func NewDeviceRepo(s *Store) *DeviceRepo { return &DeviceRepo{s: s} }

func toDevice(d db.UserWhatsappDevice) domain.WhatsAppDevice {
	out := domain.WhatsAppDevice{
		ID: d.ID, UserID: d.UserID, Label: d.Label, IsDefault: d.IsDefault,
		Status: d.Status, LinkedAt: d.LinkedAt, CreatedAt: d.CreatedAt,
	}
	if d.Jid != nil {
		out.JID = *d.Jid
		out.Phone = PhoneFromJID(*d.Jid)
	}
	return out
}

// PhoneFromJID turns "919876543210:12@s.whatsapp.net" into "+919876543210".
func PhoneFromJID(jid string) string {
	user, _, _ := strings.Cut(jid, "@")
	user, _, _ = strings.Cut(user, ":")
	user, _, _ = strings.Cut(user, ".")
	if user == "" {
		return ""
	}
	return "+" + user
}

func toDevices(rows []db.UserWhatsappDevice) []domain.WhatsAppDevice {
	out := make([]domain.WhatsAppDevice, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDevice(r))
	}
	return out
}

func (r *DeviceRepo) ListUserDevices(ctx context.Context, userID uuid.UUID) ([]domain.WhatsAppDevice, error) {
	rows, err := r.s.q.ListUserDevices(ctx, userID)
	return toDevices(rows), mapErr(err)
}

func (r *DeviceRepo) ListActiveDevices(ctx context.Context) ([]domain.WhatsAppDevice, error) {
	rows, err := r.s.q.ListActiveDevices(ctx)
	return toDevices(rows), mapErr(err)
}

func (r *DeviceRepo) GetUserDevice(ctx context.Context, userID, id uuid.UUID) (domain.WhatsAppDevice, error) {
	d, err := r.s.q.GetUserDevice(ctx, db.GetUserDeviceParams{ID: id, UserID: userID})
	if err != nil {
		return domain.WhatsAppDevice{}, mapErr(err)
	}
	return toDevice(d), nil
}

func (r *DeviceRepo) GetDeviceByID(ctx context.Context, id uuid.UUID) (domain.WhatsAppDevice, error) {
	d, err := r.s.q.GetDeviceByID(ctx, id)
	if err != nil {
		return domain.WhatsAppDevice{}, mapErr(err)
	}
	return toDevice(d), nil
}

func (r *DeviceRepo) CreateDevice(ctx context.Context, userID uuid.UUID, label string) (domain.WhatsAppDevice, error) {
	d, err := r.s.q.CreateDevice(ctx, db.CreateDeviceParams{UserID: userID, Label: label})
	if err != nil {
		return domain.WhatsAppDevice{}, mapErr(err)
	}
	return toDevice(d), nil
}

func (r *DeviceRepo) SetDeviceStatus(ctx context.Context, id uuid.UUID, status string) error {
	return mapErr(r.s.q.SetDeviceStatus(ctx, db.SetDeviceStatusParams{ID: id, Status: status}))
}

func (r *DeviceRepo) UpdateDevice(ctx context.Context, userID, id uuid.UUID, label *string, makeDefault bool) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.GetUserDevice(ctx, db.GetUserDeviceParams{ID: id, UserID: userID}); err != nil {
			return mapErr(err)
		}
		if label != nil {
			if err := q.RenameDevice(ctx, db.RenameDeviceParams{ID: id, UserID: userID, Label: *label}); err != nil {
				return mapErr(err)
			}
		}
		if makeDefault {
			if err := q.ClearDefaultDevice(ctx, userID); err != nil {
				return mapErr(err)
			}
			if err := q.SetDefaultDevice(ctx, db.SetDefaultDeviceParams{ID: id, UserID: userID}); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}

func (r *DeviceRepo) DeleteDevice(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.s.q.DeleteDevice(ctx, db.DeleteDeviceParams{ID: id, UserID: userID})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// MarkDeviceLinked implements domain.DeviceStateSink.
func (r *DeviceRepo) MarkDeviceLinked(ctx context.Context, id uuid.UUID, jid string) error {
	return r.s.inTx(ctx, func(q *db.Queries) error {
		// A JID can only belong to one row (re-linking the same companion).
		if err := q.ClearDeviceJID(ctx, &jid); err != nil {
			return mapErr(err)
		}
		if err := q.MarkDeviceLinked(ctx, db.MarkDeviceLinkedParams{ID: id, Jid: &jid}); err != nil {
			return mapErr(err)
		}
		return mapErr(q.SetDefaultIfNone(ctx, id))
	})
}

// MarkDeviceLoggedOut implements domain.DeviceStateSink.
func (r *DeviceRepo) MarkDeviceLoggedOut(ctx context.Context, jid string) error {
	return mapErr(r.s.q.SetDeviceStatusByJID(ctx, db.SetDeviceStatusByJIDParams{Jid: &jid, Status: domain.DeviceLoggedOut}))
}
