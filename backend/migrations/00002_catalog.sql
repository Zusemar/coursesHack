-- +goose Up
CREATE TABLE clubs (
    id text PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 100 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title text NOT NULL CHECK (btrim(title) <> ''),
    eyebrow text NOT NULL,
    summary text NOT NULL,
    about text NOT NULL,
    art text NOT NULL CHECK (art IN ('arc', 'rosette', 'squares')),
    color text NOT NULL CHECK (color IN ('orange', 'lavender', 'mint', 'beige')),
    topic text,
    chat_label text,
    chat_url text,
    tags text[] NOT NULL DEFAULT '{}' CHECK (array_position(tags, NULL) IS NULL),
    published_at timestamptz,
    is_demo boolean NOT NULL DEFAULT false
);

CREATE TABLE activities (
    id text PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 100 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    club_id text REFERENCES clubs (id),
    kind text NOT NULL CHECK (kind IN ('course', 'hackathon', 'internship', 'meetup')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text NOT NULL,
    eyebrow text NOT NULL,
    series text NOT NULL,
    poster_number text NOT NULL,
    art text NOT NULL CHECK (art IN ('arc', 'rosette', 'squares')),
    color text NOT NULL CHECK (color IN ('orange', 'lavender', 'mint', 'beige')),
    organizer text NOT NULL CHECK (btrim(organizer) <> ''),
    level text,
    topic text,
    audience text,
    team_size text,
    format text,
    start_label text,
    source_name text,
    external_url text,
    tags text[] NOT NULL DEFAULT '{}' CHECK (array_position(tags, NULL) IS NULL),
    deadline_at timestamptz,
    published_at timestamptz,
    external boolean NOT NULL DEFAULT false,
    hidden_in_catalog boolean NOT NULL DEFAULT false,
    registration_enabled boolean NOT NULL DEFAULT false,
    is_demo boolean NOT NULL DEFAULT false,
    capacity integer CHECK (capacity > 0),
    CHECK (NOT external OR NOT registration_enabled),
    CHECK (kind <> 'internship' OR external),
    CHECK (NOT external OR published_at IS NULL OR COALESCE(btrim(source_name), '') <> '')
);

CREATE TABLE activity_sessions (
    id text PRIMARY KEY CHECK (length(id) BETWEEN 1 AND 100 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    activity_id text NOT NULL REFERENCES activities (id),
    label text,
    building text,
    room text,
    previous_room text,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL CHECK (ends_at > starts_at)
);

CREATE INDEX activities_club_idx ON activities (club_id, id) WHERE club_id IS NOT NULL;
CREATE INDEX activity_sessions_activity_idx ON activity_sessions (activity_id, starts_at, id);

-- +goose Down
DROP TABLE activity_sessions;
DROP TABLE activities;
DROP TABLE clubs;
