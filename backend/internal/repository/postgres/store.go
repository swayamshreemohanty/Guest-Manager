package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/swayam/guest-manager/internal/phone"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

// Store gives repositories access to queries and transactions.
type Store struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool, q: db.New(pool)} }

func (s *Store) Queries() *db.Queries { return s.q }

func (s *Store) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(s.q.WithTx(tx))
	})
}

func international(e164, region string) string {
	if p := phone.Parse(e164, region); p.International != "" {
		return p.International
	}
	return e164
}
