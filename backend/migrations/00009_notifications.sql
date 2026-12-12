-- +goose Up
ALTER TABLE users
    ADD COLUMN notifications_enabled boolean NOT NULL DEFAULT false,
    ADD COLUMN notifications_enabled_at timestamptz,
    ADD CONSTRAINT users_notifications_enabled_at CHECK (NOT notifications_enabled OR notifications_enabled_at IS NOT NULL);

-- Last schedule of a session the user was told about. A difference means a change notice.
CREATE TABLE notification_session_snapshots (
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    session_id text NOT NULL REFERENCES activity_sessions (id) ON DELETE CASCADE,
    starts_at timestamptz NOT NULL,
    building text,
    room text,
    PRIMARY KEY (user_id, session_id)
);

-- One row per message. The unique key makes planning idempotent.
CREATE TABLE notification_deliveries (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('reminder', 'change', 'deadline', 'new_activity')),
    dedupe_key text NOT NULL CHECK (btrim(dedupe_key) <> ''),
    activity_id text REFERENCES activities (id) ON DELETE CASCADE,
    body text NOT NULL CHECK (btrim(body) <> ''),
    button_url text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'skipped')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    sent_at timestamptz,
    UNIQUE (user_id, dedupe_key)
);

CREATE INDEX notification_deliveries_due_idx ON notification_deliveries (next_attempt_at, id) WHERE status = 'pending';
CREATE INDEX notification_deliveries_user_idx ON notification_deliveries (user_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE notification_deliveries;
DROP TABLE notification_session_snapshots;
ALTER TABLE users
    DROP CONSTRAINT users_notifications_enabled_at,
    DROP COLUMN notifications_enabled_at,
    DROP COLUMN notifications_enabled;
