-- +goose Up
-- A withdrawal may arrive before the first approved card. Keep its key even
-- without an activity so that replaying an older file cannot publish it.
CREATE TABLE internship_lifecycle (
    source text NOT NULL,
    external_id text NOT NULL,
    seen_at timestamptz,
    visible_until timestamptz,
    deadline_on date,
    starts_on date,
    reason text,
    technical boolean NOT NULL,
    PRIMARY KEY (source, external_id),
    CHECK (reason IS NOT NULL OR visible_until IS NOT NULL OR deadline_on IS NOT NULL OR starts_on IS NOT NULL)
);

-- Calendar days are compared in the catalog's civil calendar. No instant is
-- attached to an employer's day. A missing row denotes a legacy activity.
-- +goose StatementBegin
CREATE FUNCTION internship_visible(l internship_lifecycle, at_time timestamptz)
RETURNS boolean LANGUAGE SQL STABLE AS $$
    SELECT l.reason IS NULL
       AND (l.visible_until IS NULL OR l.visible_until > at_time)
       AND coalesce(l.deadline_on, CASE WHEN l.visible_until IS NULL THEN l.starts_on END,
                    'infinity'::date) >= (at_time AT TIME ZONE 'Europe/Moscow')::date;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION internship_visible(internship_lifecycle, timestamptz);
DROP TABLE internship_lifecycle;
