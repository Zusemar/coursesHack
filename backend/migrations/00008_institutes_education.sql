-- +goose Up
CREATE TABLE institutes (
    id text PRIMARY KEY,
    short text NOT NULL,
    title text NOT NULL,
    sort_order integer NOT NULL UNIQUE
);

INSERT INTO institutes (id, short, title, sort_order) VALUES
    ('ikn', 'ИКН', 'Институт компьютерных наук', 1),
    ('inm', 'ИНМ', 'Институт новых материалов', 2),
    ('it', 'ИТ', 'Институт технологий', 3),
    ('ieu', 'ИЭУ', 'Институт экономики и управления', 4),
    ('gi', 'ГИ', 'Горный институт', 5),
    ('ibo', 'ИБО', 'Институт базового образования', 6);

ALTER TABLE users
    ADD COLUMN institute_id text CONSTRAINT users_institute_fk REFERENCES institutes (id),
    ADD COLUMN academic_group text NOT NULL DEFAULT '',
    ADD CONSTRAINT users_misis_education CHECK (from_misis OR (institute_id IS NULL AND academic_group = ''));

-- +goose Down
ALTER TABLE users
    DROP CONSTRAINT users_misis_education,
    DROP COLUMN academic_group,
    DROP COLUMN institute_id;

DROP TABLE institutes;
