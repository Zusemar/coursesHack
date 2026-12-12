-- +goose Up
ALTER TABLE users
    ADD COLUMN onboarding_step text NOT NULL DEFAULT 'done'
        CHECK (onboarding_step IN ('welcome', 'interests', 'done')),
    ADD COLUMN from_misis boolean NOT NULL DEFAULT true,
    ADD COLUMN university text NOT NULL DEFAULT ''
        CHECK (char_length(university) <= 120 AND (NOT from_misis OR university = ''));

ALTER TABLE users ALTER COLUMN onboarding_step SET DEFAULT 'welcome';

INSERT INTO interest_options (id, label, sort_order) VALUES
    ('algorithms', 'Алгоритмы', 11),
    ('security', 'Безопасность', 12),
    ('robotics', 'Робототехника', 13);

UPDATE interest_options AS o
SET sort_order = v.position
FROM (VALUES ('frontend', 3), ('backend', 4), ('go', 5), ('ml', 6),
    ('analytics', 7), ('gamedev', 8), ('hackathons', 9), ('career', 10)) AS v(id, position)
WHERE o.id = v.id;

ALTER TABLE activity_sessions ADD COLUMN guest_pass_required boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE activity_sessions DROP COLUMN guest_pass_required;

DELETE FROM user_interests WHERE interest_id IN ('algorithms', 'security', 'robotics');
DELETE FROM interest_options WHERE id IN ('algorithms', 'security', 'robotics');

UPDATE interest_options AS o
SET sort_order = v.position
FROM (VALUES ('backend', 3), ('go', 4), ('ml', 5), ('gamedev', 6),
    ('frontend', 7), ('hackathons', 8), ('career', 9), ('analytics', 10)) AS v(id, position)
WHERE o.id = v.id;

ALTER TABLE users DROP COLUMN onboarding_step, DROP COLUMN from_misis, DROP COLUMN university;
