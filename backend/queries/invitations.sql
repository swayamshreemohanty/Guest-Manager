-- name: ListEventInvitations :many
SELECT i.*, c.full_name, c.phone_e164
FROM invitations i
JOIN contacts c ON c.id = i.contact_id
WHERE i.event_id = $1 AND i.owner_user_id = $2
ORDER BY lower(c.full_name);

-- name: GetInvitation :one
SELECT i.*, c.full_name, c.phone_e164
FROM invitations i
JOIN contacts c ON c.id = i.contact_id
WHERE i.id = $1 AND i.owner_user_id = $2;

-- name: UpsertInvitation :execrows
INSERT INTO invitations (event_id, contact_id, owner_user_id, display_name)
SELECT sqlc.arg('event_id'), c.id, c.owner_user_id, sqlc.arg('display_name')
FROM contacts c
WHERE c.id = sqlc.arg('contact_id') AND c.owner_user_id = sqlc.arg('owner_id')
ON CONFLICT (event_id, contact_id) DO UPDATE SET display_name = EXCLUDED.display_name;

-- name: DeleteDraftInvitations :execrows
DELETE FROM invitations
WHERE event_id = $1 AND owner_user_id = $2
  AND contact_id = ANY(sqlc.arg('contact_ids')::uuid[]) AND status = 'draft';

-- name: UpdateInvitation :exec
UPDATE invitations SET
    display_name = COALESCE(sqlc.narg('display_name'), display_name),
    rsvp         = COALESCE(sqlc.narg('rsvp'), rsvp),
    party_size   = COALESCE(sqlc.narg('party_size'), party_size)
WHERE id = sqlc.arg('id') AND owner_user_id = sqlc.arg('owner_id');

-- name: DeleteInvitation :execrows
DELETE FROM invitations WHERE id = $1 AND owner_user_id = $2 AND status = 'draft';
