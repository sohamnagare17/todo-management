-- Auth tables (M1-01; DBD-6, DBD-7). Storage rules: DBD-2.
-- IDs are UUIDv7 as 16-byte BLOBs; times are INTEGER milliseconds since 1970 (UTC).

-- +goose Up
CREATE TABLE users (
    id                  BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    username            TEXT    NOT NULL CHECK (length(username) BETWEEN 3 AND 30
                                               AND username NOT GLOB '*[^A-Za-z0-9_-]*'),
    username_norm       TEXT    NOT NULL UNIQUE CHECK (username_norm = lower(username)),
    display_name        TEXT    NOT NULL CHECK (length(display_name) BETWEEN 1 AND 50),
    time_zone           TEXT    NOT NULL DEFAULT 'UTC' CHECK (length(time_zone) BETWEEN 1 AND 64),
    password_hash       TEXT    NOT NULL CHECK (password_hash LIKE '$argon2id$%'),
    password_changed_at INTEGER NOT NULL,
    version             INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    created_at          INTEGER NOT NULL,
    updated_at          INTEGER NOT NULL
) STRICT;

CREATE TABLE recovery_codes (
    id         BLOB    NOT NULL PRIMARY KEY CHECK (length(id) = 16),
    user_id    BLOB    NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    set_id     BLOB    NOT NULL CHECK (length(set_id) = 16),
    code_hash  TEXT    NOT NULL CHECK (code_hash LIKE '$argon2id$%'),
    used_at    INTEGER,
    created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX recovery_codes_user ON recovery_codes (user_id);

CREATE TABLE outbox (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id     BLOB    NOT NULL UNIQUE CHECK (length(event_id) = 16),
    type         TEXT    NOT NULL CHECK (type IN ('user.created', 'user.profile_updated', 'user.deleted')),
    user_id      BLOB    NOT NULL CHECK (length(user_id) = 16), -- not a foreign key: survives user deletion
    payload      TEXT    NOT NULL CHECK (json_valid(payload)),
    created_at   INTEGER NOT NULL,
    published_at INTEGER
) STRICT;

CREATE INDEX outbox_unpublished ON outbox (id) WHERE published_at IS NULL;
CREATE INDEX outbox_published ON outbox (published_at) WHERE published_at IS NOT NULL;

-- +goose Down
DROP TABLE outbox;
DROP TABLE recovery_codes;
DROP TABLE users;
