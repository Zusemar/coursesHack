-- +goose Up
ALTER TABLE analytics_events
 DROP CONSTRAINT analytics_events_entity_check,
 DROP CONSTRAINT analytics_events_action_check,
 ADD CONSTRAINT analytics_event_type CHECK (
  (entity IN ('course','activity') AND action IN ('view','outbound','save','register','cancel','impression'))
  OR (entity='app' AND action='open' AND item_id IN ('launch','home','catalog','my','profile','mentors','stats','credits'))
 );
CREATE UNIQUE INDEX analytics_daily_reach ON analytics_events
 (user_id,entity,item_id,action,((occurred_at AT TIME ZONE 'Europe/Moscow')::date))
 WHERE action IN ('open','impression');

-- +goose Down
DROP INDEX analytics_daily_reach;
DELETE FROM analytics_events WHERE action IN ('open','impression');
ALTER TABLE analytics_events DROP CONSTRAINT analytics_event_type,
 ADD CONSTRAINT analytics_events_entity_check CHECK (entity IN ('activity','course')),
 ADD CONSTRAINT analytics_events_action_check CHECK (action IN ('view','outbound','save','register','cancel'));
