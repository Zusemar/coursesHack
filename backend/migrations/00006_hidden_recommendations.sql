-- +goose Up
CREATE TABLE hidden_recommendations (
    user_id bigint NOT NULL REFERENCES users (telegram_id) ON DELETE CASCADE,
    activity_id text NOT NULL REFERENCES activities (id) ON DELETE RESTRICT,
    PRIMARY KEY (user_id, activity_id)
);

CREATE INDEX hidden_recommendations_activity_idx ON hidden_recommendations (activity_id);

-- +goose Down
DROP TABLE hidden_recommendations;
