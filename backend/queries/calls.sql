-- name: ListEventCallGuests :many
-- Guests of the event (mine only) who have been invited, i.e. the people to phone.
SELECT i.id AS invitation_id, i.display_name, i.status, i.rsvp, c.full_name, c.phone_e164
FROM invitations i
JOIN contacts c ON c.id = i.contact_id
WHERE i.event_id = $1 AND i.owner_user_id = $2 AND i.status <> 'draft'
ORDER BY lower(c.full_name);

-- name: ListEventCallLogs :many
SELECT l.* FROM call_logs l
JOIN invitations i ON i.id = l.invitation_id
WHERE i.event_id = $1 AND i.owner_user_id = $2
ORDER BY l.called_at DESC;

-- name: InsertCallLog :one
INSERT INTO call_logs (invitation_id, owner_user_id, outcome, note)
SELECT i.id, i.owner_user_id, sqlc.arg('outcome'), sqlc.arg('note')
FROM invitations i
WHERE i.id = sqlc.arg('invitation_id') AND i.owner_user_id = sqlc.arg('owner_id')
RETURNING *;

-- name: ListInvitationCallLogs :many
SELECT l.* FROM call_logs l
JOIN invitations i ON i.id = l.invitation_id
WHERE l.invitation_id = $1 AND i.owner_user_id = $2
ORDER BY l.called_at DESC;

-- name: DeleteCallLog :execrows
DELETE FROM call_logs WHERE id = $1 AND owner_user_id = $2;
