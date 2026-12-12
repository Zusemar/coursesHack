-- +goose Up
-- Origin of an imported card. (source, external_id) is the deduplication key across imports.
CREATE TABLE external_imports (
    source text NOT NULL CHECK (btrim(source) <> '' AND length(source) <= 120),
    external_id text NOT NULL CHECK (btrim(external_id) <> '' AND length(external_id) <= 500),
    activity_id text NOT NULL UNIQUE REFERENCES activities (id) ON DELETE CASCADE,
    content_hash text NOT NULL,
    imported_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (source, external_id)
);

-- +goose Down
DROP TABLE external_imports;
