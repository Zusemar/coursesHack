-- +goose Up
-- Справочники перезачёта: виды достижений, известные соревнования и правила.
CREATE TABLE credit_types (
    id text PRIMARY KEY CHECK (id ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    title text NOT NULL CHECK (btrim(title) <> ''),
    hint text NOT NULL DEFAULT '',
    position integer NOT NULL UNIQUE
);

CREATE TABLE credit_competitions (
    title text PRIMARY KEY CHECK (btrim(title) <> ''),
    position integer NOT NULL UNIQUE
);

CREATE TABLE credit_rules (
    position integer PRIMARY KEY,
    text text NOT NULL CHECK (btrim(text) <> '')
);

INSERT INTO credit_types (id, title, hint, position) VALUES
    ('prize', 'Победа или призовое место', 'Хакатоны, олимпиады, кейс-чемпионаты', 1),
    ('sport-programming', 'Участие в спортивном программировании', 'ICPC и отборочные этапы', 2);

INSERT INTO credit_competitions (title, position) VALUES
    ('ICPC, отборочный этап', 1),
    ('Цифровой прорыв', 2),
    ('Кейс-чемпионат по продуктовой аналитике', 3),
    ('Хакатон ML-сервисов', 4);

INSERT INTO credit_rules (position, text) VALUES
    (1, 'Подайте заявку в течение семестра, в котором прошло соревнование.'),
    (2, 'Нужны подтверждения: диплом, ссылка на результаты или письмо организатора.'),
    (3, 'Комиссия рассматривает заявки до конца сессии и отвечает здесь и в боте.'),
    (4, 'Одна заявка — одно достижение.');

-- Заявки студентов. Черновик может быть неполным; полноту проверяет сервис при отправке.
-- Статусы review → approved / rejected / changes выставляет комиссия.
CREATE TABLE credit_applications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    type text REFERENCES credit_types(id),
    competition text NOT NULL DEFAULT '' CHECK (char_length(competition) <= 200),
    result text NOT NULL DEFAULT '' CHECK (char_length(result) <= 200),
    contribution text NOT NULL DEFAULT '' CHECK (char_length(contribution) <= 2000),
    -- Подтверждения: имена файлов или ссылки.
    proofs text[] NOT NULL DEFAULT '{}' CHECK (cardinality(proofs) <= 10),
    semester text NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'review', 'changes', 'approved', 'rejected')),
    comment text NOT NULL DEFAULT '' CHECK (char_length(comment) <= 2000),
    created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    submitted_at timestamptz,
    CHECK (status = 'draft' OR submitted_at IS NOT NULL),
    CHECK (status <> 'review' OR (type IS NOT NULL AND competition <> '' AND result <> '' AND cardinality(proofs) > 0))
);
CREATE INDEX credit_applications_user ON credit_applications(user_id, updated_at DESC);
CREATE INDEX credit_applications_review ON credit_applications(submitted_at) WHERE status = 'review';

-- +goose Down
DROP TABLE credit_applications;
DROP TABLE credit_rules;
DROP TABLE credit_competitions;
DROP TABLE credit_types;
