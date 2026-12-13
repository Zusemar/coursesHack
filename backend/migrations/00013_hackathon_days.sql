-- +goose Up
ALTER TABLE external_imports
    ADD COLUMN starts_on date,
    ADD COLUMN deadline_on date,
    ADD COLUMN location text;

-- +goose Down
ALTER TABLE external_imports
    DROP COLUMN location,
    DROP COLUMN deadline_on,
    DROP COLUMN starts_on;
