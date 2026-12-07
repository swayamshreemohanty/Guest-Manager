package postgres

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type AuditRepo struct{ q db.Querier }

func NewAuditRepo(q db.Querier) *AuditRepo { return &AuditRepo{q: q} }

// Record never fails the caller's use case; a failed audit write is logged.
func (r *AuditRepo) Record(ctx context.Context, a domain.Actor, action, entityType, entityID string, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}
	b, _ := json.Marshal(details)
	p := db.InsertAuditLogParams{
		UserID:     uuid.NullUUID{UUID: a.UserID, Valid: a.UserID != uuid.Nil},
		Action:     action,
		EntityType: entityType,
		Details:    b,
	}
	if entityID != "" {
		p.EntityID = &entityID
	}
	if a.IP != "" {
		p.Ip = &a.IP
	}
	if err := r.q.InsertAuditLog(ctx, p); err != nil {
		slog.ErrorContext(ctx, "audit log write failed", "action", action, "err", err)
	}
}

func (r *AuditRepo) ListAudit(ctx context.Context, limit, offset int32) ([]domain.AuditEntry, error) {
	rows, err := r.q.ListAuditLogs(ctx, db.ListAuditLogsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.AuditEntry, len(rows))
	for i, row := range rows {
		e := domain.AuditEntry{
			ID: row.ID, UserName: row.UserName, Action: row.Action, EntityType: row.EntityType,
			EntityID: row.EntityID, IP: row.Ip, CreatedAt: row.CreatedAt,
		}
		if row.UserID.Valid {
			id := row.UserID.UUID
			e.UserID = &id
		}
		_ = json.Unmarshal(row.Details, &e.Details)
		out[i] = e
	}
	return out, nil
}
