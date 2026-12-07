package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

// MediaRepo implements media.Store.
type MediaRepo struct{ s *Store }

func NewMediaRepo(s *Store) *MediaRepo { return &MediaRepo{s: s} }

func (r *MediaRepo) UpsertAsset(ctx context.Context, owner uuid.UUID, kind, rel, mime, sha string, size int64) (uuid.UUID, error) {
	a, err := r.s.q.UpsertMediaAsset(ctx, db.UpsertMediaAssetParams{
		OwnerUserID: owner, Kind: kind, FilePath: rel, MimeType: mime, Sha256: sha, SizeBytes: size,
	})
	return a.ID, mapErr(err)
}

func (r *MediaRepo) GetAsset(ctx context.Context, owner, id uuid.UUID) (string, string, string, string, error) {
	a, err := r.s.q.GetMediaAsset(ctx, db.GetMediaAssetParams{ID: id, OwnerUserID: owner})
	return a.FilePath, a.Sha256, a.Kind, a.MimeType, mapErr(err)
}

func (r *MediaRepo) PruneMissing(ctx context.Context, owner uuid.UUID, present []string) error {
	if present == nil {
		present = []string{}
	}
	return mapErr(r.s.q.DeleteMissingMedia(ctx, db.DeleteMissingMediaParams{OwnerUserID: owner, Present: present}))
}
