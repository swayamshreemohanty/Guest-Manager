-- name: UpsertMediaAsset :one
INSERT INTO media_assets (owner_user_id, kind, file_path, mime_type, sha256, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (owner_user_id, file_path) DO UPDATE SET
    kind = EXCLUDED.kind, mime_type = EXCLUDED.mime_type,
    sha256 = EXCLUDED.sha256, size_bytes = EXCLUDED.size_bytes
RETURNING *;

-- name: GetMediaAsset :one
SELECT * FROM media_assets WHERE id = $1 AND owner_user_id = $2;

-- name: DeleteMissingMedia :exec
DELETE FROM media_assets
WHERE owner_user_id = $1 AND NOT (file_path = ANY(sqlc.arg('present')::text[]));
