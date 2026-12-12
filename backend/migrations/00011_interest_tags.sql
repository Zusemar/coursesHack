-- +goose Up
-- Dictionary that maps an interest from the onboarding list to catalog tags.
-- Weight 1 means the tag is the interest itself, lower weights mark related topics.
-- Tags are stored normalized: lower case and «ё» replaced by «е».
CREATE TABLE interest_tags (
    interest_id text NOT NULL REFERENCES interest_options (id) ON DELETE CASCADE,
    tag text NOT NULL CHECK (btrim(tag) = tag AND tag <> '' AND position('ё' IN tag) = 0),
    weight double precision NOT NULL CHECK (weight > 0 AND weight <= 1),
    PRIMARY KEY (interest_id, tag)
);

INSERT INTO interest_tags (interest_id, tag, weight) VALUES
    ('design', 'дизайн', 1), ('design', 'ui', 1), ('design', 'ux', 1),
    ('design', 'дизайн-система', 1), ('design', 'интерфейсы', 0.8), ('design', 'figma', 0.8),
    ('design', 'продуктовый дизайн', 1), ('design', 'графический дизайн', 1),
    ('figma', 'figma', 1), ('figma', 'дизайн-система', 0.8), ('figma', 'дизайн', 0.6),
    ('figma', 'интерфейсы', 0.6), ('figma', 'ui', 0.6),
    ('backend', 'backend', 1), ('backend', 'бэкенд', 1), ('backend', 'api', 1),
    ('backend', 'базы данных', 1), ('backend', 'sql', 0.8), ('backend', 'go', 0.8),
    ('backend', 'golang', 0.8), ('backend', 'docker', 0.8), ('backend', 'деплой', 0.8),
    ('backend', 'python', 0.5), ('backend', 'java', 0.6),
    ('go', 'go', 1), ('go', 'golang', 1), ('go', 'backend', 0.5), ('go', 'бэкенд', 0.5),
    ('ml', 'ml', 1), ('ml', 'машинное обучение', 1), ('ml', 'нейросети', 1), ('ml', 'ai', 1),
    ('ml', 'data science', 1), ('ml', 'python', 0.6), ('ml', 'данные', 0.6),
    ('ml', 'деревья', 0.6), ('ml', 'аналитика', 0.4),
    ('gamedev', 'геймдев', 1), ('gamedev', 'gamedev', 1), ('gamedev', 'игры', 1),
    ('gamedev', 'unity', 1), ('gamedev', 'unreal', 1), ('gamedev', 'геймдизайн', 1),
    ('frontend', 'фронтенд', 1), ('frontend', 'frontend', 1), ('frontend', 'javascript', 1),
    ('frontend', 'typescript', 1), ('frontend', 'react', 1), ('frontend', 'html', 1),
    ('frontend', 'css', 1), ('frontend', 'верстка', 1), ('frontend', 'формы', 0.5),
    ('frontend', 'интерфейсы', 0.5), ('frontend', 'telegram', 0.4),
    ('hackathons', 'хакатон', 1), ('hackathons', 'хакатоны', 1), ('hackathons', 'кейс-чемпионат', 1),
    ('hackathons', 'чемпионат', 0.8), ('hackathons', 'соревнования', 0.8), ('hackathons', 'команда', 0.4),
    ('career', 'карьера', 1), ('career', 'стажировки', 1), ('career', 'стажировка', 1),
    ('career', 'вакансии', 1), ('career', 'резюме', 1), ('career', 'работа', 0.8),
    ('analytics', 'аналитика', 1), ('analytics', 'данные', 0.8), ('analytics', 'sql', 0.8),
    ('analytics', 'продукт', 0.5), ('analytics', 'python', 0.4),
    ('algorithms', 'алгоритмы', 1), ('algorithms', 'олимпиады', 1),
    ('algorithms', 'спортивное программирование', 1), ('algorithms', 'c++', 0.6),
    ('algorithms', 'задачи', 0.5),
    ('security', 'безопасность', 1), ('security', 'кибербезопасность', 1), ('security', 'ctf', 1),
    ('security', 'информационная безопасность', 1), ('security', 'пентест', 1),
    ('robotics', 'робототехника', 1), ('robotics', 'роботы', 1), ('robotics', 'arduino', 1),
    ('robotics', 'электроника', 0.8), ('robotics', 'embedded', 0.8);

-- +goose Down
DROP TABLE interest_tags;
