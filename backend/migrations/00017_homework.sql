-- +goose Up
CREATE TABLE homeworks (
    id text PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 100 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    course_id text NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text NOT NULL,
    deadline_at timestamptz
);
CREATE INDEX homeworks_course_idx ON homeworks(course_id, deadline_at);

CREATE TABLE homework_submissions (
    homework_id text NOT NULL REFERENCES homeworks(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    answer text NOT NULL CHECK (length(btrim(answer)) BETWEEN 1 AND 4000),
    submitted_at timestamptz NOT NULL DEFAULT now(),
    grade text,
    feedback text,
    PRIMARY KEY (homework_id, user_id)
);

-- +goose Down
DROP TABLE homework_submissions;
DROP TABLE homeworks;
