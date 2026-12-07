package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type SettingsRepo struct{ q db.Querier }

func NewSettingsRepo(q db.Querier) *SettingsRepo { return &SettingsRepo{q: q} }

func (r *SettingsRepo) LoadSettings(ctx context.Context) (map[string][]byte, error) {
	rows, err := r.q.ListSettings(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[string][]byte, len(rows))
	for _, s := range rows {
		out[s.Key] = s.Value
	}
	return out, nil
}

func (r *SettingsRepo) SaveSetting(ctx context.Context, key string, value []byte, by uuid.UUID) error {
	return mapErr(r.q.UpsertSetting(ctx, db.UpsertSettingParams{Key: key, Value: value, UpdatedBy: uuid.NullUUID{UUID: by, Valid: by != uuid.Nil}}))
}

func (r *SettingsRepo) SeedSetting(ctx context.Context, key string, value []byte) error {
	return mapErr(r.q.InsertSettingIfMissing(ctx, db.InsertSettingIfMissingParams{Key: key, Value: value}))
}
