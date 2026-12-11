-- +goose Up
CREATE TABLE registrations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    activity_id text NOT NULL REFERENCES activities (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, activity_id)
);

CREATE INDEX registrations_activity_idx ON registrations (activity_id);

CREATE TABLE saved_activities (
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    activity_id text NOT NULL REFERENCES activities (id) ON DELETE RESTRICT,
    saved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, activity_id)
);

CREATE INDEX saved_activities_activity_idx ON saved_activities (activity_id);

CREATE TABLE course_enrollments (
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    course_id text NOT NULL REFERENCES courses (id) ON DELETE RESTRICT,
    id uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, course_id)
);

CREATE INDEX course_enrollments_course_idx ON course_enrollments (course_id);

-- +goose Down
DROP TABLE course_enrollments;
DROP TABLE saved_activities;
DROP TABLE registrations;
