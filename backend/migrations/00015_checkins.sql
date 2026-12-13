-- +goose Up
CREATE TABLE checkin_codes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id text NOT NULL REFERENCES activity_sessions(id),
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    valid_from timestamptz NOT NULL DEFAULT statement_timestamp(),
    expires_at timestamptz NOT NULL CHECK (expires_at > valid_from),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    UNIQUE (session_id, code_hash),
    UNIQUE (session_id, id)
);
CREATE UNIQUE INDEX checkin_current ON checkin_codes(session_id) WHERE revoked_at IS NULL;

CREATE TABLE attendances (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    session_id text NOT NULL REFERENCES activity_sessions(id),
    checkin_code_id uuid NOT NULL,
    checked_in_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    FOREIGN KEY (session_id, checkin_code_id) REFERENCES checkin_codes(session_id, id),
    UNIQUE (user_id, session_id)
);
CREATE INDEX attendances_time ON attendances(checked_in_at);

-- +goose Down
DROP TABLE attendances;
DROP TABLE checkin_codes;
