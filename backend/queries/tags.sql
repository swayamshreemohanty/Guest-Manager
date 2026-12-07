-- name: ListTags :many
SELECT * FROM tags WHERE owner_user_id = $1 ORDER BY lower(name);

-- name: CreateTag :one
INSERT INTO tags (owner_user_id, name, colour) VALUES ($1, $2, $3) RETURNING *;

-- name: UpsertTagByName :one
INSERT INTO tags (owner_user_id, name) VALUES ($1, $2)
ON CONFLICT (owner_user_id, name) DO UPDATE SET name = EXCLUDED.name
RETURNING *;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = $1 AND owner_user_id = $2;

-- name: AddContactTags :execrows
INSERT INTO contact_tags (contact_id, tag_id)
SELECT c.id, t.id
FROM contacts c, tags t
WHERE c.id = ANY(sqlc.arg('contact_ids')::uuid[]) AND c.owner_user_id = sqlc.arg('owner_id')
  AND t.id = sqlc.arg('tag_id') AND t.owner_user_id = sqlc.arg('owner_id')
ON CONFLICT DO NOTHING;

-- name: RemoveContactTags :execrows
DELETE FROM contact_tags ct
USING contacts c
WHERE ct.contact_id = c.id AND c.owner_user_id = sqlc.arg('owner_id')
  AND ct.contact_id = ANY(sqlc.arg('contact_ids')::uuid[]) AND ct.tag_id = sqlc.arg('tag_id');
