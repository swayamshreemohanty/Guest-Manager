package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Device statuses (user_whatsapp_devices.status).
const (
	DevicePending   = "pending"
	DeviceLinked    = "linked"
	DevicePaused    = "paused"
	DeviceLoggedOut = "logged_out"
)

// WhatsAppDevice is one WhatsApp number a user linked as a sender.
type WhatsAppDevice struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	JID       string     `json:"jid,omitempty"`
	Phone     string     `json:"phone,omitempty"` // +<digits> derived from the JID
	Label     string     `json:"label"`
	IsDefault bool       `json:"is_default"`
	Status    string     `json:"status"`
	Connected bool       `json:"connected"`
	LinkedAt  *time.Time `json:"linked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type DeviceRepository interface {
	ListUserDevices(ctx context.Context, userID uuid.UUID) ([]WhatsAppDevice, error)
	ListActiveDevices(ctx context.Context) ([]WhatsAppDevice, error)
	GetUserDevice(ctx context.Context, userID, id uuid.UUID) (WhatsAppDevice, error)
	GetDeviceByID(ctx context.Context, id uuid.UUID) (WhatsAppDevice, error)
	CreateDevice(ctx context.Context, userID uuid.UUID, label string) (WhatsAppDevice, error)
	SetDeviceStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateDevice(ctx context.Context, userID, id uuid.UUID, label *string, makeDefault bool) error
	DeleteDevice(ctx context.Context, userID, id uuid.UUID) error
}

// DeviceStateSink receives link-state changes from the WhatsApp adapter.
type DeviceStateSink interface {
	MarkDeviceLinked(ctx context.Context, id uuid.UUID, jid string) error
	MarkDeviceLoggedOut(ctx context.Context, jid string) error
}

// PairEvent is one step of the QR pairing stream.
type PairEvent struct {
	Type    string `json:"type"` // code | success | timeout | error
	Code    string `json:"code,omitempty"`
	Timeout int    `json:"timeout_seconds,omitempty"`
	JID     string `json:"jid,omitempty"`
	Error   string `json:"error,omitempty"`
}

// WhatsAppLinker pairs and unlinks devices (implemented by the whatsmeow adapter).
type WhatsAppLinker interface {
	Pair(ctx context.Context, deviceID uuid.UUID, previousJID string) (<-chan PairEvent, error)
	Unlink(ctx context.Context, deviceID uuid.UUID, jid string) error
	IsConnected(deviceID uuid.UUID) bool
}

// ReceiptSink receives delivery/read receipts for sent messages.
type ReceiptSink interface {
	OnReceipt(ctx context.Context, providerIDs []string, status string, at time.Time)
}

// Campaign is one batch send (now or scheduled) of an invite or reminder.
type Campaign struct {
	ID               uuid.UUID      `json:"id"`
	EventID          uuid.UUID      `json:"event_id"`
	TemplateID       uuid.UUID      `json:"template_id"`
	OwnerUserID      uuid.UUID      `json:"owner_user_id"`
	SenderDeviceID   *uuid.UUID     `json:"sender_device_id"`
	MediaIDs         []uuid.UUID    `json:"media_ids"`
	Kind             string         `json:"kind"`
	ScheduledAt      time.Time      `json:"scheduled_at"`
	State            string         `json:"state"`
	IgnoreQuietHours bool           `json:"ignore_quiet_hours"`
	CreatedAt        time.Time      `json:"created_at"`
	Counts           CampaignCounts `json:"counts"`
	RiverJobID       *int64         `json:"-"`
}

type CampaignCounts struct {
	Recipients int64 `json:"recipients"`
	Queued     int64 `json:"queued"`
	Sent       int64 `json:"sent"`
	Delivered  int64 `json:"delivered"`
	Read       int64 `json:"read"`
	Failed     int64 `json:"failed"`
	Cancelled  int64 `json:"cancelled"`
}

type NewCampaign struct {
	EventID          uuid.UUID
	TemplateID       uuid.UUID
	OwnerUserID      uuid.UUID
	SenderDeviceID   uuid.UUID
	MediaIDs         []uuid.UUID
	Kind             string
	ScheduledAt      time.Time
	IgnoreQuietHours bool
	InvitationIDs    []uuid.UUID
	CreatedBy        uuid.UUID
}

// SendContext is everything a send job needs for one message log.
type SendContext struct {
	LogID            uuid.UUID
	LogStatus        string
	Attempt          int32
	CampaignID       uuid.UUID
	CampaignState    string
	Kind             string
	OwnerUserID      uuid.UUID
	EventID          uuid.UUID
	SenderDeviceID   uuid.UUID
	MediaIDs         []uuid.UUID
	IgnoreQuietHours bool
	TemplateBody     string
	InvitationID     uuid.UUID
	DisplayName      string
	PhoneE164        string
}

type MessageLog struct {
	ID            uuid.UUID  `json:"id"`
	InvitationID  uuid.UUID  `json:"invitation_id"`
	CampaignID    uuid.UUID  `json:"campaign_id"`
	EventID       uuid.UUID  `json:"event_id"`
	Kind          string     `json:"kind"`
	Channel       string     `json:"channel"`
	DisplayName   string     `json:"display_name"`
	FullName      string     `json:"full_name"`
	PhoneE164     string     `json:"phone_e164"`
	International string     `json:"international"`
	Status        string     `json:"status"`
	Error         string     `json:"error,omitempty"`
	Attempt       int32      `json:"attempt"`
	SentAt        *time.Time `json:"sent_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	ReadAt        *time.Time `json:"read_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type CampaignRepository interface {
	CreateCampaign(ctx context.Context, c NewCampaign) (Campaign, error)
	SetCampaignJob(ctx context.Context, id uuid.UUID, jobID int64) error
	SetCampaignState(ctx context.Context, id uuid.UUID, state string) error
	GetCampaign(ctx context.Context, id uuid.UUID) (Campaign, error)
	ListCampaigns(ctx context.Context, owner uuid.UUID, eventID *uuid.UUID) ([]Campaign, error)
	// InvitationStatuses returns id → status for the owner's invitations of an event.
	InvitationStatuses(ctx context.Context, eventID, owner uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error)
	// FanOut creates one queued message log per recipient that has none yet
	// and returns the new log IDs in send order.
	FanOut(ctx context.Context, campaignID uuid.UUID, kind, channel string) ([]uuid.UUID, error)
	CancelCampaign(ctx context.Context, id uuid.UUID, kind string) error
	// RescheduleCampaign moves a campaign that has not started; false when it already started or ended.
	RescheduleCampaign(ctx context.Context, id uuid.UUID, at time.Time, ignoreQuietHours bool) (bool, error)
	GetSendContext(ctx context.Context, logID uuid.UUID) (SendContext, error)
	MarkSent(ctx context.Context, sc SendContext, providerID string, attempt int) error
	MarkFailed(ctx context.Context, sc SendContext, errMsg string, attempt int, final bool) error
	MarkCancelled(ctx context.Context, sc SendContext) error
	RecentDeviceSends(ctx context.Context, deviceID uuid.UUID) ([]time.Time, error)
	ListMessageLogs(ctx context.Context, owner uuid.UUID, eventID, campaignID, invitationID *uuid.UUID) ([]MessageLog, error)
	// RequeueLog moves a failed/cancelled log back to queued; returns its campaign.
	RequeueLog(ctx context.Context, owner, logID uuid.UUID) (uuid.UUID, error)
}

// JobScheduler enqueues background jobs (implemented with River).
type JobScheduler interface {
	EnqueueCampaign(ctx context.Context, campaignID uuid.UUID, at time.Time) (int64, error)
	EnqueueSend(ctx context.Context, logID uuid.UUID, at time.Time) error
	EnqueueSends(ctx context.Context, sends []ScheduledSend) error
	// CancelJob cancels a job that has not run yet (best effort: a job already running finishes).
	CancelJob(ctx context.Context, jobID int64) error
}

type ScheduledSend struct {
	LogID uuid.UUID
	At    time.Time
}
