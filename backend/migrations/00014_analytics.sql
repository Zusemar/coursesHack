-- +goose Up
-- Journal entries are written in the transaction changing membership.
CREATE TABLE analytics_events (
    seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    entity text NOT NULL CHECK (entity IN ('activity','course')),
    item_id text NOT NULL,
    action text NOT NULL CHECK (action IN ('view','outbound','save','register','cancel')),
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX analytics_period ON analytics_events(occurred_at);
CREATE INDEX analytics_user ON analytics_events(user_id);
CREATE UNIQUE INDEX analytics_daily_signal ON analytics_events
    (user_id,entity,item_id,action,((occurred_at AT TIME ZONE 'Europe/Moscow')::date))
    WHERE action IN ('view','outbound');

-- Pre-migration data only tells us which actions are still active.
INSERT INTO analytics_events(user_id, entity, item_id, action, occurred_at)
SELECT s.user_id,'activity',s.activity_id,'save',s.saved_at FROM saved_activities s
UNION ALL SELECT user_id,'activity',activity_id,'register',created_at FROM registrations
UNION ALL SELECT user_id,'course',course_id,'register',created_at FROM course_enrollments;

-- +goose StatementBegin
CREATE FUNCTION log_participation() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    uid bigint;
    item text;
    verb text;
    stamp timestamptz;
BEGIN
    IF TG_OP='DELETE' THEN
        uid := OLD.user_id;
        IF NOT EXISTS (SELECT 1 FROM users WHERE telegram_id=uid) THEN RETURN NULL; END IF;
        verb := 'cancel';
        stamp := clock_timestamp();
        IF TG_ARGV[0]='course' THEN item:=OLD.course_id; ELSE item:=OLD.activity_id; END IF;
    ELSE
        uid := NEW.user_id;
        verb := TG_ARGV[1];
        IF TG_ARGV[0]='course' THEN item:=NEW.course_id; ELSE item:=NEW.activity_id; END IF;
        IF verb='save' THEN stamp:=NEW.saved_at; ELSE stamp:=NEW.created_at; END IF;
    END IF;
    INSERT INTO analytics_events(user_id,entity,item_id,action,occurred_at)
    VALUES(uid,TG_ARGV[0],item,verb,stamp);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER log_saves AFTER INSERT ON saved_activities
    FOR EACH ROW EXECUTE FUNCTION log_participation('activity','save');
CREATE TRIGGER log_registrations AFTER INSERT OR DELETE ON registrations
    FOR EACH ROW EXECUTE FUNCTION log_participation('activity','register');
CREATE TRIGGER log_enrollments AFTER INSERT OR DELETE ON course_enrollments
    FOR EACH ROW EXECUTE FUNCTION log_participation('course','register');

-- +goose Down
DROP TRIGGER log_enrollments ON course_enrollments;
DROP TRIGGER log_registrations ON registrations;
DROP TRIGGER log_saves ON saved_activities;
DROP FUNCTION log_participation();
DROP TABLE analytics_events;
