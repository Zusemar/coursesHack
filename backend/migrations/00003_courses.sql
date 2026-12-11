-- +goose Up
CREATE TABLE courses (
    id text PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 100 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title text NOT NULL CHECK (btrim(title) <> ''),
    about text NOT NULL,
    art text NOT NULL CHECK (art IN ('arc', 'rosette', 'squares')),
    color text NOT NULL CHECK (color IN ('orange', 'lavender', 'mint', 'beige')),
    topic text,
    level text,
    format text,
    semester text,
    platform_url text,
    tags text[] NOT NULL DEFAULT '{}' CHECK (array_position(tags, NULL) IS NULL),
    published_at timestamptz,
    is_demo boolean NOT NULL DEFAULT false,
    enrollment_open boolean NOT NULL DEFAULT false
);

ALTER TABLE activities
    ADD COLUMN course_id text REFERENCES courses (id) ON DELETE RESTRICT,
    ADD COLUMN lesson_number integer,
    ADD CONSTRAINT activities_course_lesson_check CHECK (
        (course_id IS NULL AND lesson_number IS NULL)
        OR (course_id IS NOT NULL AND kind = 'course' AND NOT external
            AND lesson_number IS NOT NULL AND lesson_number > 0)
    ),
    ADD CONSTRAINT activities_course_lesson_unique UNIQUE (course_id, lesson_number);

-- +goose Down
ALTER TABLE activities DROP COLUMN lesson_number, DROP COLUMN course_id;
DROP TABLE courses;
