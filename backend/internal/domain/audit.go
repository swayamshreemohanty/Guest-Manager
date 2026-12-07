package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AuditEntry struct {
	ID         uuid.UUID      `json:"id"`
	UserID     *uuid.UUID     `json:"user_id"`
	UserName   *string        `json:"user_name"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   *string        `json:"entity_id"`
	Details    map[string]any `json:"details"`
	IP         *string        `json:"ip"`
	CreatedAt  time.Time      `json:"created_at"`
}

type AuditLogger interface {
	Record(ctx context.Context, actor Actor, action, entityType, entityID string, details map[string]any)
}

type AuditReader interface {
	ListAudit(ctx context.Context, limit, offset int32) ([]AuditEntry, error)
}
