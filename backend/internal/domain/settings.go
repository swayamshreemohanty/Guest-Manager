package domain

import (
	"context"

	"github.com/google/uuid"
)

// Settings are app-wide values stored in app_settings and editable by Admins.
type Settings struct {
	DefaultRegion   string `json:"default_region"`
	Timezone        string `json:"timezone"`
	SendRatePerHour int    `json:"send_rate_per_hour"`
	QuietHoursStart string `json:"quiet_hours_start"`
	QuietHoursEnd   string `json:"quiet_hours_end"`
	SendingPaused   bool   `json:"sending_paused"`
}

type SettingsStore interface {
	LoadSettings(ctx context.Context) (map[string][]byte, error)
	SaveSetting(ctx context.Context, key string, value []byte, by uuid.UUID) error
	SeedSetting(ctx context.Context, key string, value []byte) error
}
