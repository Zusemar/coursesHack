-- Read-only simulation. All relations used by analytics.sql are local to this query.
-- The same student and calendar day always get the same behaviour.
WITH clock AS (
    SELECT date_trunc('day',now(),'Europe/Moscow') AS today
), users AS (
    SELECT i AS telegram_id, today - ((i*37)%60)*interval '1 day' AS created_at
    FROM clock, generate_series(1,600) i
), cards(n,id,kind,title,topic,organizer,external,capacity,interest) AS (
    VALUES
    (1,'product-design','course','Продуктовый дизайн','Дизайн','ITAM Education',false,NULL,43),
    (2,'backend-golang','course','Бэкенд на Golang','Backend','ITAM Education',false,NULL,65),
    (3,'frontend','course','Frontend','Фронтенд','ITAM Education',false,NULL,58),
    (4,'classic-ml','course','Classic ML','ML','ITAM Education',false,NULL,50),
    (5,'gamedesign','course','Геймдизайн','Геймдев','ITAM Education',false,NULL,37),
    (6,'3d-game-art','course','3D Game Art','Геймдев','ITAM Education',false,NULL,29),
    (7,'advanced-golang','course','Advanced Golang','Backend','ITAM Education',false,NULL,53),
    (8,'ctf','course','CTF Crash Course','Безопасность','ITAM Education',false,NULL,39),
    (9,'flutter','course','Flutter','Мобильная разработка','ITAM Education',false,NULL,41),
    (10,'touchdesigner','course','TouchDesigner','Дизайн','ITAM Education',false,NULL,33),
    (11,'analytics','course','Аналитика','Аналитика','ITAM Education',false,NULL,55),
    (12,'graphic-design','course','Графический дизайн','Дизайн','ITAM Education',false,NULL,32),
    (13,'demo-meet','meetup','Как пройти первое собеседование','Карьера','ITAM',false,120,52),
    (14,'demo-talk','meetup','Вечер открытого кода','Backend','ITAM',false,70,29),
    (15,'demo-hack','hackathon','Кампус будущего','Продукт','ITAM',false,120,49),
    (16,'demo-ai','hackathon','AI Weekend','ML','Data Club',true,NULL,44),
    (17,'demo-intern','internship','Летняя стажировка Go','Backend','Cloud Lab',true,NULL,62),
    (18,'demo-ux','internship','Стажировка UX','Дизайн','Studio',true,NULL,39),
    (19,'demo-data','internship','Стажировка аналитика','Аналитика','Data Lab',true,NULL,51)
), activities AS (
    SELECT c.*,NULL::text AS course_id,false AS is_demo,today-interval '60 days' AS published_at
    FROM cards c,clock WHERE kind<>'course'
), courses AS (
    SELECT c.*,false AS is_demo,today-interval '60 days' AS published_at FROM cards c,clock WHERE kind='course'
), visits AS (
    SELECT telegram_id AS uid, created_at + d*interval '1 day' AS ts,
           hashtextextended(telegram_id||':'||d,10) & 2147483647 AS seed
    FROM users, clock, generate_series(0,59) d
    WHERE created_at + d*interval '1 day' <= today
      AND (d=0 OR (hashtextextended(telegram_id||':'||d,11) & 2147483647)%100 <
          CASE d WHEN 1 THEN 46 WHEN 7 THEN 29 ELSE 12 END)
), exposure AS (
    SELECT uid,ts,c.*,CASE WHEN kind='course' THEN 'course' ELSE 'activity' END AS entity,
           (hashtextextended(seed||':'||n,12) & 2147483647) AS score
    FROM visits JOIN cards c ON n-1 IN (seed%19,(seed+5)%19,(seed+11)%19)
    WHERE seed%100<86
), decisions AS (
    SELECT *,score%100<interest AS viewed,
           score%100<interest AND score/100%100<37 AS saved,
           score%100<interest AND NOT external AND score/10000%100<32 AS enrolled
    FROM exposure
), signups AS (
    SELECT DISTINCT ON(uid,id) * FROM decisions WHERE enrolled ORDER BY uid,id,ts
), registrations AS (
    SELECT id AS activity_id FROM signups WHERE entity='activity' AND score/1000000%10<>0
), course_enrollments AS (
    SELECT id AS course_id FROM signups WHERE entity='course' AND score/1000000%10<>0
), analytics_events(user_id,entity,item_id,action,occurred_at) AS (
    SELECT uid,'app',section,'open',ts FROM visits
    CROSS JOIN LATERAL (VALUES ('home',true),('catalog',seed%100<86),('profile',seed/100%100<38),
      ('my',seed/10000%100<31),('mentors',seed/1000000%100<19)) s(section,opened) WHERE opened
    UNION ALL
    SELECT uid,entity,id,action,ts+delay*interval '1 second' FROM decisions
    CROSS JOIN LATERAL (VALUES ('impression',true,1),('view',viewed,2),('save',saved,3),
       ('outbound',external AND viewed AND score/10000%100<46,4)) s(action,done,delay) WHERE done
    UNION ALL SELECT uid,entity,id,'register',ts+interval '5 seconds' FROM signups
    UNION ALL SELECT uid,entity,id,'cancel',ts+interval '6 seconds' FROM signups WHERE score/1000000%10=0
    UNION ALL SELECT uid,entity,id,'visit',ts+interval '7 seconds' FROM signups WHERE score/1000000%10 BETWEEN 1 AND 7
    -- Returning students attend additional weekly sessions on the same course.
    UNION ALL SELECT uid,entity,id,'visit',ts + week*interval '7 days' + interval '7 seconds'
    FROM signups CROSS JOIN clock CROSS JOIN generate_series(1,4) week
    WHERE entity='course' AND score/1000000%10 BETWEEN 1 AND 7
      AND week<=score%5 AND ts + week*interval '7 days' <= today
), attendances(user_id,session_id,checked_in_at) AS (
    SELECT NULL::int,NULL::text,NULL::timestamptz WHERE false
), activity_sessions(id,activity_id) AS (
    SELECT NULL::text,NULL::text WHERE false
),
