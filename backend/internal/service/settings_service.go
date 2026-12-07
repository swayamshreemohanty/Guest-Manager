package service

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"

	"github.com/swayam/guest-manager/internal/domain"
)

const (
	keyDefaultRegion   = "default_region"
	keyTimezone        = "timezone"
	keySendRate        = "send_rate_per_hour"
	keyQuietHoursStart = "quiet_hours_start"
	keyQuietHoursEnd   = "quiet_hours_end"
	keySendingPaused   = "sending_paused"
)

var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

type SettingsService struct {
	store    domain.SettingsStore
	audit    domain.AuditLogger
	defaults domain.Settings
}

func NewSettingsService(store domain.SettingsStore, audit domain.AuditLogger, defaults domain.Settings) *SettingsService {
	return &SettingsService{store: store, audit: audit, defaults: defaults}
}

// Seed writes defaults for any missing key (first run).
func (s *SettingsService) Seed(ctx context.Context) error {
	for k, v := range s.asMap(s.defaults) {
		b, _ := json.Marshal(v)
		if err := s.store.SeedSetting(ctx, k, b); err != nil {
			return err
		}
	}
	return nil
}

func (s *SettingsService) Get(ctx context.Context) (domain.Settings, error) {
	raw, err := s.store.LoadSettings(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	out := s.defaults
	dec := func(k string, dst any) {
		if b, ok := raw[k]; ok {
			_ = json.Unmarshal(b, dst)
		}
	}
	dec(keyDefaultRegion, &out.DefaultRegion)
	dec(keyTimezone, &out.Timezone)
	dec(keySendRate, &out.SendRatePerHour)
	dec(keyQuietHoursStart, &out.QuietHoursStart)
	dec(keyQuietHoursEnd, &out.QuietHoursEnd)
	dec(keySendingPaused, &out.SendingPaused)
	return out, nil
}

func (s *SettingsService) Update(ctx context.Context, actor domain.Actor, in domain.Settings) (domain.Settings, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.Settings{}, err
	}
	in.DefaultRegion = strings.ToUpper(strings.TrimSpace(in.DefaultRegion))
	if phonenumbers.GetCountryCodeForRegion(in.DefaultRegion) == 0 {
		return domain.Settings{}, domain.Invalid("default_region must be an ISO country code like IN, NL or US")
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil || in.Timezone == "" {
		return domain.Settings{}, domain.Invalid("timezone must be an IANA name like Asia/Kolkata")
	}
	if in.SendRatePerHour < 1 || in.SendRatePerHour > 150 {
		return domain.Settings{}, domain.Invalid("send_rate_per_hour must be between 1 and 150")
	}
	if !hhmm.MatchString(in.QuietHoursStart) || !hhmm.MatchString(in.QuietHoursEnd) {
		return domain.Settings{}, domain.Invalid("quiet hours must be HH:MM")
	}
	cur, err := s.Get(ctx)
	if err != nil {
		return domain.Settings{}, err
	}
	in.SendingPaused = cur.SendingPaused // only the kill switch changes this
	for k, v := range s.asMap(in) {
		b, _ := json.Marshal(v)
		if err := s.store.SaveSetting(ctx, k, b, actor.UserID); err != nil {
			return domain.Settings{}, err
		}
	}
	s.audit.Record(ctx, actor, "settings.updated", "settings", "", map[string]any{"settings": in})
	return in, nil
}

func (s *SettingsService) asMap(x domain.Settings) map[string]any {
	return map[string]any{
		keyDefaultRegion:   x.DefaultRegion,
		keyTimezone:        x.Timezone,
		keySendRate:        x.SendRatePerHour,
		keyQuietHoursStart: x.QuietHoursStart,
		keyQuietHoursEnd:   x.QuietHoursEnd,
		keySendingPaused:   x.SendingPaused,
	}
}

// SetSendingPaused is the admin kill switch: every queued send checks it
// right before going out.
func (s *SettingsService) SetSendingPaused(ctx context.Context, actor domain.Actor, paused bool) (domain.Settings, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.Settings{}, err
	}
	b, _ := json.Marshal(paused)
	if err := s.store.SaveSetting(ctx, keySendingPaused, b, actor.UserID); err != nil {
		return domain.Settings{}, err
	}
	action := "sending.resumed"
	if paused {
		action = "sending.paused"
	}
	s.audit.Record(ctx, actor, action, "settings", keySendingPaused, nil)
	return s.Get(ctx)
}
