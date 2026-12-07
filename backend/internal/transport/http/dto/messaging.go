package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type DeviceList struct {
	Items []domain.WhatsAppDevice `json:"items"`
	// Enabled is false when the server runs with WHATSAPP_MODE=link.
	Enabled bool `json:"enabled"`
	// SendingPaused is the admin kill switch.
	SendingPaused bool `json:"sending_paused"`
}

type CreateDeviceRequest struct {
	Label string `json:"label" example:"My WhatsApp"`
}

type UpdateDeviceRequest struct {
	Label     *string `json:"label"`
	IsDefault bool    `json:"is_default"`
}

type KillSwitchRequest struct {
	Paused bool `json:"paused"`
}

type CreateCampaignRequest struct {
	EventID          uuid.UUID   `json:"event_id" binding:"required"`
	Kind             string      `json:"kind" binding:"required" enums:"invite,reminder"`
	InvitationIDs    []uuid.UUID `json:"invitation_ids" binding:"required"`
	MediaIDs         []uuid.UUID `json:"media_ids"`
	SenderDeviceID   *uuid.UUID  `json:"sender_device_id"`
	ScheduledAt      *time.Time  `json:"scheduled_at"` // omitted = send now
	IgnoreQuietHours bool        `json:"ignore_quiet_hours"`
	// AllowResend explicitly lets an invite go again to guests who already received it.
	AllowResend bool `json:"allow_resend"`
}

// RescheduleCampaignRequest moves a scheduled campaign. Omit scheduled_at (or send run_now) to run it now.
type RescheduleCampaignRequest struct {
	ScheduledAt      *time.Time `json:"scheduled_at"`
	RunNow           bool       `json:"run_now"`
	IgnoreQuietHours *bool      `json:"ignore_quiet_hours"`
}

type CampaignList struct {
	Items []domain.Campaign `json:"items"`
}

type MessageList struct {
	Items []domain.MessageLog `json:"items"`
}

type LinkResponse struct {
	URL string `json:"url"`
}
