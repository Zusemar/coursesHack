-- +goose Up
-- Mentors live in the embedded directory (internal/httpapi/mentors.demo.json), so the
-- request keeps the mentor id and the name it had when the request was sent.
CREATE TABLE mentor_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    mentor_id text CHECK (mentor_id <> ''),
    mentor_name text CHECK (mentor_name <> ''),
    goal text NOT NULL CHECK (goal <> ''),
    details text NOT NULL CHECK (char_length(details) BETWEEN 10 AND 2000),
    status text NOT NULL DEFAULT 'review' CHECK (status IN ('review', 'matched', 'declined')),
    created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    CHECK ((mentor_id IS NULL) = (mentor_name IS NULL))
);
CREATE INDEX mentor_requests_user ON mentor_requests(user_id, created_at DESC);

CREATE TABLE feedback (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    type text NOT NULL CHECK (type IN ('idea', 'bug', 'appeal')),
    subject text CHECK (char_length(subject) BETWEEN 1 AND 300),
    text text NOT NULL CHECK (char_length(text) BETWEEN 5 AND 2000),
    created_at timestamptz NOT NULL DEFAULT statement_timestamp()
);
CREATE INDEX feedback_time ON feedback(created_at);

-- +goose Down
DROP TABLE feedback;
DROP TABLE mentor_requests;
