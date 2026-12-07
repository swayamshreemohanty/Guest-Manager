CREATE TABLE message_templates (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id          uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    kind              text        NOT NULL CHECK (kind IN ('invite', 'reminder')),
    channel           text        NOT NULL DEFAULT 'whatsapp',
    body              text        NOT NULL,
    include_image     boolean     NOT NULL DEFAULT true,
    include_calendar  boolean     NOT NULL DEFAULT true,
    updated_by        uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, kind, channel)
);
CREATE TRIGGER message_templates_updated_at BEFORE UPDATE ON message_templates FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE invitations (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id       uuid        NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    contact_id     uuid        NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    owner_user_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    display_name   text        NOT NULL,
    status         text        NOT NULL DEFAULT 'draft'
                   CHECK (status IN ('draft', 'queued', 'sent', 'delivered', 'read', 'failed', 'skipped')),
    rsvp           text        NOT NULL DEFAULT 'pending' CHECK (rsvp IN ('pending', 'attending', 'declined')),
    party_size     integer     NOT NULL DEFAULT 1 CHECK (party_size > 0),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, contact_id)
);
CREATE INDEX invitations_event_owner_idx ON invitations (event_id, owner_user_id);
CREATE TRIGGER invitations_updated_at BEFORE UPDATE ON invitations FOR EACH ROW EXECUTE FUNCTION set_updated_at();
