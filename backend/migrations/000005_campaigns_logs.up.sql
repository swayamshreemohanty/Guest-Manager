CREATE TABLE user_whatsapp_devices (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    jid         text UNIQUE,
    label       text        NOT NULL DEFAULT 'My WhatsApp',
    is_default  boolean     NOT NULL DEFAULT false,
    status      text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'linked', 'paused', 'logged_out')),
    linked_at   timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX user_whatsapp_devices_one_default ON user_whatsapp_devices (user_id) WHERE is_default;
CREATE TRIGGER user_whatsapp_devices_updated_at BEFORE UPDATE ON user_whatsapp_devices FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE campaigns (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id          uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    template_id       uuid        NOT NULL REFERENCES message_templates (id) ON DELETE RESTRICT,
    owner_user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    sender_device_id  uuid REFERENCES user_whatsapp_devices (id) ON DELETE SET NULL,
    media_ids         uuid[]      NOT NULL DEFAULT '{}',
    kind              text        NOT NULL CHECK (kind IN ('invite', 'reminder')),
    scheduled_at      timestamptz NOT NULL DEFAULT now(),
    state             text        NOT NULL DEFAULT 'scheduled' CHECK (state IN ('scheduled', 'running', 'done', 'cancelled', 'failed')),
    river_job_id      bigint,
    ignore_quiet_hours boolean    NOT NULL DEFAULT false,
    created_by        uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX campaigns_event_owner_idx ON campaigns (event_id, owner_user_id);
CREATE TRIGGER campaigns_updated_at BEFORE UPDATE ON campaigns FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE campaign_recipients (
    campaign_id    uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    invitation_id  uuid NOT NULL REFERENCES invitations (id) ON DELETE CASCADE,
    PRIMARY KEY (campaign_id, invitation_id)
);

CREATE TABLE message_logs (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    invitation_id    uuid        NOT NULL REFERENCES invitations (id) ON DELETE CASCADE,
    campaign_id      uuid REFERENCES campaigns (id) ON DELETE SET NULL,
    channel          text        NOT NULL,
    provider_msg_id  text,
    status           text        NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'delivered', 'read', 'failed', 'cancelled')),
    error            text,
    attempt          integer     NOT NULL DEFAULT 0,
    sent_at          timestamptz,
    delivered_at     timestamptz,
    read_at          timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX message_logs_invitation_idx ON message_logs (invitation_id);
CREATE INDEX message_logs_campaign_idx ON message_logs (campaign_id);
CREATE INDEX message_logs_provider_idx ON message_logs (provider_msg_id);
CREATE TRIGGER message_logs_updated_at BEFORE UPDATE ON message_logs FOR EACH ROW EXECUTE FUNCTION set_updated_at();
