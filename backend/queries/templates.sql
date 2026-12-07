-- name: GetTemplate :one
SELECT * FROM message_templates WHERE event_id = $1 AND kind = $2 AND channel = $3;

-- name: UpsertTemplate :one
INSERT INTO message_templates (event_id, kind, channel, body, include_image, include_calendar, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (event_id, kind, channel) DO UPDATE SET
    body = EXCLUDED.body,
    include_image = EXCLUDED.include_image,
    include_calendar = EXCLUDED.include_calendar,
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: GetEventBySlug :one
SELECT * FROM events WHERE slug = $1;

-- name: GetTemplateID :one
SELECT id FROM message_templates WHERE event_id = $1 AND kind = $2 AND channel = $3;
