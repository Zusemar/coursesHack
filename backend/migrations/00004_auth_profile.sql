-- +goose Up
CREATE TABLE users (
    telegram_id bigint PRIMARY KEY CHECK (telegram_id BETWEEN 1 AND 4503599627370496),
    first_name text NOT NULL CHECK (btrim(first_name) <> ''),
    last_name text NOT NULL DEFAULT '',
    telegram_auth_date timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE interest_options (
    id text PRIMARY KEY,
    label text NOT NULL UNIQUE,
    sort_order integer NOT NULL CHECK (sort_order >= 0)
);

CREATE TABLE user_interests (
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    interest_id text NOT NULL REFERENCES interest_options (id) ON DELETE RESTRICT,
    PRIMARY KEY (user_id, interest_id)
);

INSERT INTO interest_options (id, label, sort_order) VALUES
    ('design', 'Дизайн', 1),
    ('figma', 'Figma', 2),
    ('backend', 'Backend', 3),
    ('go', 'Go', 4),
    ('ml', 'ML', 5),
    ('gamedev', 'Геймдев', 6),
    ('frontend', 'Фронтенд', 7),
    ('hackathons', 'Хакатоны', 8),
    ('career', 'Карьера', 9),
    ('analytics', 'Аналитика', 10);

-- +goose Down
DROP TABLE user_interests;
DROP TABLE interest_options;
DROP TABLE users;
