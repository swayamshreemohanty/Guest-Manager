-- name: ListUserDevices :many
SELECT * FROM user_whatsapp_devices WHERE user_id = $1 ORDER BY created_at;

-- name: ListActiveDevices :many
SELECT * FROM user_whatsapp_devices WHERE jid IS NOT NULL AND status IN ('linked', 'paused');

-- name: GetUserDevice :one
SELECT * FROM user_whatsapp_devices WHERE id = $1 AND user_id = $2;

-- name: GetDeviceByID :one
SELECT * FROM user_whatsapp_devices WHERE id = $1;

-- name: CreateDevice :one
INSERT INTO user_whatsapp_devices (user_id, label) VALUES ($1, $2) RETURNING *;

-- name: MarkDeviceLinked :exec
UPDATE user_whatsapp_devices SET jid = $2, status = 'linked', linked_at = now() WHERE id = $1;

-- name: SetDefaultIfNone :exec
UPDATE user_whatsapp_devices d SET is_default = true
WHERE d.id = $1
  AND NOT EXISTS (SELECT 1 FROM user_whatsapp_devices o WHERE o.user_id = d.user_id AND o.is_default);

-- name: ClearDeviceJID :exec
UPDATE user_whatsapp_devices SET jid = NULL WHERE jid = $1;

-- name: SetDeviceStatus :exec
UPDATE user_whatsapp_devices SET status = $2 WHERE id = $1;

-- name: SetDeviceStatusByJID :exec
UPDATE user_whatsapp_devices SET status = $2 WHERE jid = $1;

-- name: RenameDevice :exec
UPDATE user_whatsapp_devices SET label = $3 WHERE id = $1 AND user_id = $2;

-- name: ClearDefaultDevice :exec
UPDATE user_whatsapp_devices SET is_default = false WHERE user_id = $1 AND is_default;

-- name: SetDefaultDevice :exec
UPDATE user_whatsapp_devices SET is_default = true WHERE id = $1 AND user_id = $2;

-- name: DeleteDevice :execrows
DELETE FROM user_whatsapp_devices WHERE id = $1 AND user_id = $2;
