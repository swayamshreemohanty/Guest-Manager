-- name: CreateCampaign :one
INSERT INTO campaigns (event_id, template_id, owner_user_id, sender_device_id, media_ids, kind, scheduled_at, ignore_quiet_hours, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: AddCampaignRecipients :exec
INSERT INTO campaign_recipients (campaign_id, invitation_id)
SELECT sqlc.arg('campaign_id'), unnest(sqlc.arg('invitation_ids')::uuid[])
ON CONFLICT DO NOTHING;

-- name: SetCampaignJob :exec
UPDATE campaigns SET river_job_id = $2 WHERE id = $1;

-- name: SetCampaignState :exec
UPDATE campaigns SET state = $2 WHERE id = $1;

-- name: GetCampaign :one
SELECT * FROM campaigns WHERE id = $1;

-- name: ListCampaigns :many
SELECT c.*,
    count(l.id) FILTER (WHERE l.status = 'queued')    AS queued,
    count(l.id) FILTER (WHERE l.status = 'sent')      AS sent,
    count(l.id) FILTER (WHERE l.status = 'delivered') AS delivered,
    count(l.id) FILTER (WHERE l.status = 'read')      AS read,
    count(l.id) FILTER (WHERE l.status = 'failed')    AS failed,
    count(l.id) FILTER (WHERE l.status = 'cancelled') AS cancelled,
    (SELECT count(*) FROM campaign_recipients r WHERE r.campaign_id = c.id) AS recipients
FROM campaigns c
LEFT JOIN message_logs l ON l.campaign_id = c.id
WHERE c.owner_user_id = $1 AND (sqlc.narg('event_id')::uuid IS NULL OR c.event_id = sqlc.narg('event_id'))
GROUP BY c.id
ORDER BY c.created_at DESC
LIMIT 100;

-- name: PendingCampaignRecipients :many
-- Recipients of a campaign that have no message log yet (idempotent fan-out).
SELECT i.id AS invitation_id, i.status
FROM campaign_recipients r
JOIN invitations i ON i.id = r.invitation_id
JOIN contacts c ON c.id = i.contact_id
WHERE r.campaign_id = $1
  AND NOT EXISTS (SELECT 1 FROM message_logs l WHERE l.campaign_id = r.campaign_id AND l.invitation_id = r.invitation_id)
ORDER BY lower(c.full_name);

-- name: CreateMessageLog :one
INSERT INTO message_logs (invitation_id, campaign_id, channel, status)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: GetSendContext :one
SELECT l.id AS log_id, l.status AS log_status, l.attempt,
       cp.id AS campaign_id, cp.state AS campaign_state, cp.kind, cp.owner_user_id, cp.event_id,
       cp.sender_device_id, cp.media_ids, cp.ignore_quiet_hours,
       t.body AS template_body,
       i.id AS invitation_id, i.display_name, i.status AS invitation_status,
       c.phone_e164, c.email
FROM message_logs l
JOIN campaigns cp ON cp.id = l.campaign_id
JOIN message_templates t ON t.id = cp.template_id
JOIN invitations i ON i.id = l.invitation_id
JOIN contacts c ON c.id = i.contact_id
WHERE l.id = $1;

-- name: MarkLogSent :exec
UPDATE message_logs SET status = 'sent', provider_msg_id = $2, attempt = $3, sent_at = now(), error = NULL
WHERE id = $1;

-- name: MarkLogFailed :exec
UPDATE message_logs SET status = 'failed', error = $2, attempt = $3 WHERE id = $1;

-- name: MarkLogAttempt :exec
UPDATE message_logs SET error = $2, attempt = $3 WHERE id = $1;

-- name: MarkLogCancelled :exec
UPDATE message_logs SET status = 'cancelled' WHERE id = $1 AND status = 'queued';

-- name: RequeueLog :execrows
UPDATE message_logs SET status = 'queued', error = NULL WHERE id = $1 AND status IN ('failed', 'cancelled');

-- name: SetInvitationStatus :exec
UPDATE invitations SET status = $2 WHERE id = $1;

-- name: CancelCampaignLogs :many
UPDATE message_logs SET status = 'cancelled'
WHERE campaign_id = $1 AND status = 'queued'
RETURNING invitation_id;

-- name: ResetQueuedInvitations :exec
UPDATE invitations SET status = 'draft' WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND status = 'queued';

-- name: FinishCampaignIfDone :exec
UPDATE campaigns SET state = 'done'
WHERE campaigns.id = $1 AND state = 'running'
  AND NOT EXISTS (SELECT 1 FROM message_logs l WHERE l.campaign_id = $1 AND l.status = 'queued');

-- name: ApplyReceipt :many
-- Only moves forward: sent -> delivered -> read.
UPDATE message_logs SET
    status = CASE WHEN sqlc.arg('status')::text = 'read' OR status = 'read' THEN 'read' ELSE 'delivered' END,
    delivered_at = COALESCE(delivered_at, sqlc.arg('at')::timestamptz),
    read_at = CASE WHEN sqlc.arg('status')::text = 'read' THEN COALESCE(read_at, sqlc.arg('at')::timestamptz) ELSE read_at END
WHERE provider_msg_id = ANY(sqlc.arg('ids')::text[]) AND status IN ('sent', 'delivered', 'read')
RETURNING id, invitation_id, campaign_id, status;

-- name: ApplyInvitationReceipt :exec
-- Invitation status follows its invite messages only (not reminders).
UPDATE invitations i SET status = sqlc.arg('status')
WHERE i.id = sqlc.arg('id')
  AND (i.status = 'sent' OR (i.status = 'delivered' AND sqlc.arg('status')::text = 'read'));

-- name: RecentDeviceSends :many
SELECT l.sent_at::timestamptz AS sent_at
FROM message_logs l JOIN campaigns c ON c.id = l.campaign_id
WHERE c.sender_device_id = $1 AND l.sent_at > now() - interval '1 hour'
ORDER BY l.sent_at;

-- name: ListMessageLogs :many
SELECT l.id, l.invitation_id, l.campaign_id, l.channel, l.provider_msg_id, l.status, l.error, l.attempt,
       l.sent_at, l.delivered_at, l.read_at, l.created_at, l.updated_at,
       cp.kind, cp.event_id, i.display_name, c.full_name, c.phone_e164, c.phone_region
FROM message_logs l
JOIN campaigns cp ON cp.id = l.campaign_id
JOIN invitations i ON i.id = l.invitation_id
JOIN contacts c ON c.id = i.contact_id
WHERE cp.owner_user_id = $1
  AND (sqlc.narg('event_id')::uuid IS NULL OR cp.event_id = sqlc.narg('event_id'))
  AND (sqlc.narg('campaign_id')::uuid IS NULL OR l.campaign_id = sqlc.narg('campaign_id'))
  AND (sqlc.narg('invitation_id')::uuid IS NULL OR l.invitation_id = sqlc.narg('invitation_id'))
ORDER BY l.created_at DESC
LIMIT 1000;

-- name: GetMessageLogOwner :one
SELECT cp.owner_user_id, l.campaign_id, l.status, cp.state AS campaign_state
FROM message_logs l JOIN campaigns cp ON cp.id = l.campaign_id
WHERE l.id = $1;

-- name: GetInvitationsForCampaign :many
SELECT i.id, i.status FROM invitations i
WHERE i.event_id = $1 AND i.owner_user_id = $2 AND i.id = ANY(sqlc.arg('ids')::uuid[]);

-- name: QueueInvitations :exec
UPDATE invitations SET status = 'queued' WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ResetCampaignInvitations :exec
-- Puts guests of a cancelled invite campaign back to where they were: 'sent' when an earlier send
-- (a resend was cancelled) already went out, otherwise 'draft'.
UPDATE invitations SET status = CASE
    WHEN EXISTS (SELECT 1 FROM message_logs l JOIN campaigns cp ON cp.id = l.campaign_id
                 WHERE l.invitation_id = invitations.id AND cp.kind = 'invite' AND l.sent_at IS NOT NULL) THEN 'sent'
    ELSE 'draft' END
WHERE status = 'queued'
  AND id IN (SELECT r.invitation_id FROM campaign_recipients r WHERE r.campaign_id = $1);

-- name: RescheduleCampaign :execrows
-- Only a campaign that has not started yet can move.
UPDATE campaigns SET scheduled_at = $2, ignore_quiet_hours = $3
WHERE id = $1 AND state = 'scheduled';
