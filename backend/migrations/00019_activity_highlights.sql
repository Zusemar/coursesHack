-- +goose Up
-- Обложка карточки события и флаг «крупное событие» для блока «Скоро» на главной.
ALTER TABLE activities
    ADD COLUMN cover_url text CHECK (cover_url IS NULL OR btrim(cover_url) <> ''),
    ADD COLUMN featured boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE activities DROP COLUMN featured, DROP COLUMN cover_url;
