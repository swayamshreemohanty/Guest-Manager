CREATE TABLE contacts (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    full_name             text        NOT NULL,
    phone_e164            text        NOT NULL,
    phone_region          text        NOT NULL,
    email                 text,
    default_display_name  text,
    source                text        NOT NULL DEFAULT 'manual' CHECK (source IN ('vcf', 'csv', 'xlsx', 'google', 'manual')),
    notes                 text,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    UNIQUE (owner_user_id, phone_e164)
);
CREATE INDEX contacts_owner_name_idx ON contacts (owner_user_id, lower(full_name));
CREATE INDEX contacts_phone_idx ON contacts (phone_e164);
CREATE TRIGGER contacts_updated_at BEFORE UPDATE ON contacts FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE tags (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name           text        NOT NULL,
    colour         text        NOT NULL DEFAULT '#C9A227',
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (owner_user_id, name)
);
CREATE TRIGGER tags_updated_at BEFORE UPDATE ON tags FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE contact_tags (
    contact_id  uuid NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
    tag_id      uuid NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (contact_id, tag_id)
);
CREATE INDEX contact_tags_tag_idx ON contact_tags (tag_id);
