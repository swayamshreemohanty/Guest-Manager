-- A phone call a family member made to an invited guest, logged by one tap.
CREATE TABLE call_logs (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    invitation_id  uuid        NOT NULL REFERENCES invitations (id) ON DELETE CASCADE,
    owner_user_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    outcome        text        NOT NULL DEFAULT 'reached'
                   CHECK (outcome IN ('reached', 'no_answer', 'busy', 'wrong_number', 'call_back_later')),
    note           text        NOT NULL DEFAULT '',
    called_at      timestamptz NOT NULL DEFAULT now(),
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX call_logs_invitation_idx ON call_logs (invitation_id, called_at DESC);
CREATE INDEX call_logs_owner_idx ON call_logs (owner_user_id, called_at DESC);
