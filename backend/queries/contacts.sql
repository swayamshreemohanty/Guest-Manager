-- name: ListContacts :many
SELECT c.*,
       i.id           AS invitation_id,
       i.display_name AS invitation_display_name,
       i.status       AS invitation_status,
       i.created_at   AS invitation_created_at,
       count(*) OVER () AS total
FROM contacts c
LEFT JOIN invitations i
       ON i.contact_id = c.id AND i.event_id = sqlc.narg('event_id')::uuid
WHERE c.owner_user_id = sqlc.arg('owner_id')
  AND (sqlc.narg('q')::text IS NULL
       OR c.full_name ILIKE '%' || sqlc.narg('q')::text || '%'
       OR c.default_display_name ILIKE '%' || sqlc.narg('q')::text || '%'
       OR (sqlc.narg('q_digits')::text IS NOT NULL AND c.phone_e164 LIKE '%' || sqlc.narg('q_digits')::text || '%'))
  AND (sqlc.narg('tag_id')::uuid IS NULL
       OR EXISTS (SELECT 1 FROM contact_tags ct WHERE ct.contact_id = c.id AND ct.tag_id = sqlc.narg('tag_id')::uuid))
  AND (sqlc.narg('invited')::bool IS NULL OR (i.id IS NOT NULL) = sqlc.narg('invited')::bool)
ORDER BY lower(c.full_name), c.id
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: GetContact :one
SELECT * FROM contacts WHERE id = $1 AND owner_user_id = $2;

-- name: CreateContact :one
INSERT INTO contacts (owner_user_id, full_name, phone_e164, phone_region, email, default_display_name, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpsertImportedContact :exec
-- A new contact's display name starts as its name (unless that is just a phone number).
INSERT INTO contacts (owner_user_id, full_name, phone_e164, phone_region, email, source, default_display_name)
VALUES (sqlc.arg(owner_user_id), sqlc.arg(full_name)::text, sqlc.arg(phone_e164), sqlc.arg(phone_region), sqlc.arg(email), sqlc.arg(source),
        CASE WHEN sqlc.arg(full_name)::text = '' OR sqlc.arg(full_name)::text LIKE '+%' THEN NULL ELSE sqlc.arg(full_name)::text END)
ON CONFLICT (owner_user_id, phone_e164) DO UPDATE SET
    email     = COALESCE(contacts.email, EXCLUDED.email),
    full_name = CASE WHEN contacts.full_name = '' OR contacts.full_name LIKE '+%'
                     THEN EXCLUDED.full_name ELSE contacts.full_name END,
    default_display_name = COALESCE(NULLIF(contacts.default_display_name, ''), EXCLUDED.default_display_name);

-- name: UpdateContact :one
UPDATE contacts SET
    full_name            = COALESCE(sqlc.narg('full_name'), full_name),
    default_display_name = COALESCE(sqlc.narg('default_display_name'), default_display_name),
    email                = COALESCE(sqlc.narg('email'), email),
    notes                = COALESCE(sqlc.narg('notes'), notes),
    phone_e164           = COALESCE(sqlc.narg('phone_e164'), phone_e164),
    phone_region         = COALESCE(sqlc.narg('phone_region'), phone_region)
WHERE id = sqlc.arg('id') AND owner_user_id = sqlc.arg('owner_id')
RETURNING *;

-- name: SetContactDefaultDisplayName :exec
UPDATE contacts SET default_display_name = $3 WHERE id = $1 AND owner_user_id = $2;

-- name: DeleteContact :execrows
DELETE FROM contacts WHERE id = $1 AND owner_user_id = $2;

-- name: ContactIDsByPhones :many
SELECT id, phone_e164 FROM contacts
WHERE owner_user_id = $1 AND phone_e164 = ANY(sqlc.arg('phones')::text[]);

-- name: ListTagsForContacts :many
SELECT ct.contact_id, t.id, t.name, t.colour
FROM contact_tags ct
JOIN tags t ON t.id = ct.tag_id
WHERE ct.contact_id = ANY(sqlc.arg('contact_ids')::uuid[])
ORDER BY lower(t.name);

-- name: ListOtherInviters :many
SELECT DISTINCT c.phone_e164, u.name
FROM invitations i
JOIN contacts c ON c.id = i.contact_id
JOIN users u ON u.id = i.owner_user_id
WHERE i.event_id = $1 AND i.owner_user_id <> $2
  AND c.phone_e164 = ANY(sqlc.arg('phones')::text[])
ORDER BY u.name;
