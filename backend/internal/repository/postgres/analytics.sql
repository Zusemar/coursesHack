WITH items AS (
    SELECT 'activity' AS entity,a.id,a.kind,a.title,a.topic,a.organizer,a.external,
           a.capacity,a.published_at,
           (SELECT count(*) FROM registrations WHERE activity_id=a.id) AS occupied
    FROM activities a WHERE NOT a.is_demo AND a.course_id IS NULL
    UNION ALL
    SELECT 'course',c.id,'course',c.title,c.topic,'ITAM Education',false,NULL,c.published_at,
           (SELECT count(*) FROM course_enrollments WHERE course_id=c.id)
    FROM courses c WHERE NOT c.is_demo
), period_events AS (
    -- A saved lesson and an enrollment refer to the same course.
    SELECT CASE WHEN a.course_id IS NOT NULL THEN 'course' ELSE e.entity END AS entity,
           coalesce(a.course_id,e.item_id) AS item_id,e.user_id,e.action,e.occurred_at
    FROM analytics_events e
    LEFT JOIN activities a ON e.entity='activity' AND a.id=e.item_id
    WHERE e.occurred_at >= $1 AND e.occurred_at < $2 AND NOT coalesce(a.is_demo,false)
    UNION ALL
    SELECT CASE WHEN a.course_id IS NULL THEN 'activity' ELSE 'course' END,
           coalesce(a.course_id,a.id),v.user_id,'visit',v.checked_in_at
    FROM attendances v JOIN activity_sessions s ON s.id=v.session_id
    JOIN activities a ON a.id=s.activity_id
    WHERE v.checked_in_at >= $1 AND v.checked_in_at < $2 AND NOT a.is_demo
), people AS (
    -- Compare saves and registrations within the same person × item × window.
    SELECT e.entity,e.item_id,e.user_id,
           bool_or(action='view') AS viewed, bool_or(action='outbound') AS clicked,
           min(occurred_at) FILTER(WHERE action='save') AS saved,
           max(occurred_at) FILTER(WHERE action='register') AS registered,
           count(*) FILTER(WHERE action='visit') AS visits,
           count(*) FILTER(WHERE action='cancel') AS cancellations
    FROM period_events e
    GROUP BY e.entity,e.item_id,e.user_id
), facts AS (
    SELECT i.*,p.user_id,p.viewed,p.clicked,p.saved,p.registered,p.cancellations,p.visits,
           u.created_at >= $1 AND u.created_at < $2 AS newcomer,
           (p.saved IS NOT NULL OR p.registered IS NOT NULL OR p.clicked) AS engaged
    FROM items i LEFT JOIN people p ON (p.entity,p.item_id)=(i.entity,i.id)
    LEFT JOIN users u ON u.telegram_id=p.user_id
    WHERE i.published_at <= now() OR p.user_id IS NOT NULL
)
SELECT CASE WHEN grouping(kind)=1 THEN 'Всего' WHEN grouping(id)=1 THEN 'Категория' ELSE 'Карточка' END,
       kind,id,title,topic,organizer,
       CASE WHEN external THEN 'Внешняя' WHEN NOT external THEN 'Внутренняя' END,
       CASE WHEN grouping(kind)=1 THEN
          (SELECT count(*) FROM users WHERE created_at >= $1 AND created_at < $2)::text END,
       (count(DISTINCT user_id) FILTER(WHERE newcomer AND engaged))::text,
       (count(DISTINCT user_id) FILTER(WHERE engaged))::text,
       (count(DISTINCT user_id) FILTER(WHERE viewed))::text,
       (count(DISTINCT user_id) FILTER(WHERE saved IS NOT NULL))::text,
       (count(DISTINCT user_id) FILTER(WHERE registered IS NOT NULL))::text,
       (count(DISTINCT user_id) FILTER(WHERE registered > saved AND NOT external))::text,
       coalesce(sum(cancellations),0)::text,
       (count(DISTINCT user_id) FILTER(WHERE clicked))::text,
       CASE WHEN NOT external THEN occupied::text END,capacity::text,
       (capacity-occupied)::text,
       CASE WHEN grouping(kind)=1 THEN round(
           100.0 * count(DISTINCT user_id) FILTER(WHERE newcomer AND engaged)
           / nullif((SELECT count(*) FROM users WHERE created_at >= $1 AND created_at < $2),0),1)::text END,
       round(100.0 * count(DISTINCT user_id) FILTER(WHERE registered > saved AND NOT external)
           / nullif(count(DISTINCT user_id) FILTER(WHERE saved IS NOT NULL AND NOT external),0),1)::text,
       round(100.0 * occupied / nullif(capacity,0),1)::text,
       (count(DISTINCT user_id) FILTER(WHERE saved IS NOT NULL AND NOT external))::text,
       coalesce(sum(visits),0)::text
FROM facts
GROUP BY GROUPING SETS ((),(kind),(kind,entity,id,title,topic,organizer,external,occupied,capacity))
ORDER BY grouping(kind) DESC,grouping(id) DESC,kind,title,id
