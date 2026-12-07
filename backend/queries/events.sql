-- name: ListEvents :many
SELECT e.*,
       (SELECT count(*) FROM invitations i WHERE i.event_id = e.id AND i.owner_user_id = sqlc.arg('owner_id'))::bigint AS my_guest_count
FROM events e
ORDER BY e.starts_at;

-- name: GetEvent :one
SELECT e.*,
       (SELECT count(*) FROM invitations i WHERE i.event_id = e.id AND i.owner_user_id = sqlc.arg('owner_id'))::bigint AS my_guest_count
FROM events e
WHERE e.id = sqlc.arg('id');

-- name: CreateEvent :one
INSERT INTO events (slug, name, type, starts_at, ends_at, timezone, venue_name, venue_address, map_url, dress_code, description, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id;

-- name: UpdateEvent :exec
UPDATE events SET
    slug          = COALESCE(sqlc.narg('slug'), slug),
    name          = COALESCE(sqlc.narg('name'), name),
    type          = COALESCE(sqlc.narg('type'), type),
    starts_at     = COALESCE(sqlc.narg('starts_at'), starts_at),
    ends_at       = COALESCE(sqlc.narg('ends_at'), ends_at),
    timezone      = COALESCE(sqlc.narg('timezone'), timezone),
    venue_name    = COALESCE(sqlc.narg('venue_name'), venue_name),
    venue_address = COALESCE(sqlc.narg('venue_address'), venue_address),
    map_url       = COALESCE(sqlc.narg('map_url'), map_url),
    dress_code    = COALESCE(sqlc.narg('dress_code'), dress_code),
    description   = COALESCE(sqlc.narg('description'), description)
WHERE id = sqlc.arg('id');

-- name: EventDeliveryStats :many
-- Per-event invitation counts. all_users=false limits to the viewer's own guests.
-- sent/delivered/read are cumulative (a read message was also delivered and sent).
SELECT e.id AS event_id,
       count(i.id)::bigint AS guests,
       (count(*) FILTER (WHERE i.status IN ('sent', 'delivered', 'read')))::bigint AS sent,
       (count(*) FILTER (WHERE i.status IN ('delivered', 'read')))::bigint AS delivered,
       (count(*) FILTER (WHERE i.status = 'read'))::bigint AS read,
       (count(*) FILTER (WHERE i.status = 'failed'))::bigint AS failed,
       (count(*) FILTER (WHERE i.status = 'queued'))::bigint AS queued
FROM events e
LEFT JOIN invitations i ON i.event_id = e.id
     AND (sqlc.arg('all_users')::bool OR i.owner_user_id = sqlc.arg('owner_id'))
GROUP BY e.id;
