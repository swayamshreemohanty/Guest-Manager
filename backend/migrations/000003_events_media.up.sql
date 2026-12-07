CREATE TABLE events (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug           text        NOT NULL UNIQUE,
    name           text        NOT NULL,
    type           text        NOT NULL CHECK (type IN ('engagement', 'marriage', 'reception', 'other')),
    starts_at      timestamptz NOT NULL,
    ends_at        timestamptz NOT NULL,
    timezone       text        NOT NULL DEFAULT 'Asia/Kolkata',
    venue_name     text        NOT NULL DEFAULT '',
    venue_address  text        NOT NULL DEFAULT '',
    map_url        text        NOT NULL DEFAULT '',
    dress_code     text        NOT NULL DEFAULT '',
    description    text        NOT NULL DEFAULT '',
    created_by     uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);
CREATE TRIGGER events_updated_at BEFORE UPDATE ON events FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE media_assets (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id  uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind           text        NOT NULL CHECK (kind IN ('image', 'video')),
    file_path      text        NOT NULL,
    mime_type      text        NOT NULL,
    sha256         text        NOT NULL,
    size_bytes     bigint      NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (owner_user_id, file_path)
);
CREATE TRIGGER media_assets_updated_at BEFORE UPDATE ON media_assets FOR EACH ROW EXECUTE FUNCTION set_updated_at();
