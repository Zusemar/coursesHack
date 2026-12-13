package postgres_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/repository/postgres"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/Zusemar/coursesHack/backend/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresCatalog(t *testing.T) {
	dsn := os.Getenv("CATALOG_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set CATALOG_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid CATALOG_TEST_DATABASE_URL")
	}
	admin, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(context.Background())

	schema := pgx.Identifier{"catalog_test_" + strconv.FormatInt(time.Now().UnixNano(), 10)}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	}()

	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["timezone"] = "Europe/Moscow"
	if err := migrations.Up(ctx, cfg.ConnConfig); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	store := service.NewCatalog(postgres.NewCatalogRepository(pool))

	empty, err := store.List(ctx, 0, "", "", "")
	if err != nil || len(empty.Counts) != 5 || empty.Sections == nil || len(empty.Sections) != 0 {
		t.Fatalf("empty listing: %+v, %v", empty, err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO clubs (id, title, eyebrow, summary, about, art, color, published_at)
		VALUES ('test-club', 'Клуб', '', '', 'О вёрстке', 'arc', 'mint', now()),
		       ('test-empty-club', 'Клуб без встреч', '', '', '', 'arc', 'mint', now());

		INSERT INTO activities (id, kind, club_id, title, description, eyebrow, series, poster_number,
		                        art, color, organizer, topic, tags, format, published_at, deadline_at, hidden_in_catalog)
		SELECT id, kind, club_id, title, '', '', '', '01', 'arc', 'mint', 'ITAM', topic, tags, format,
		       now() + published::interval, now() + deadline::interval, hidden
		FROM (VALUES
		    ('test-main', 'course', NULL, 'Курс по вёрстке', 'Дизайн', ARRAY['СЁТКА','figma'], NULL, '0 sec', '-1 day', false),
		    ('test-match', 'meetup', NULL, 'Сетка в деле', 'ДИЗАЙН', ARRAY['сетка','сётка','FIGMA'], 'Очно', '0 sec', NULL, false),
		    ('test-other', 'course', NULL, 'Фронтенд', NULL, ARRAY['сетка'], NULL, '0 sec', NULL, false),
		    ('test-weak', 'course', NULL, 'Новая сетка', NULL, ARRAY['figma'], NULL, '0 sec', '1 day', false),
		    ('test-hidden', 'meetup', 'test-club', 'Вёрстка в клубе', 'Дизайн', ARRAY['фигма','figma'], NULL, '0 sec', NULL, true),
		    ('test-expired', 'course', NULL, 'Старый курс вёрстки', 'Дизайн', ARRAY['figma'], NULL, '0 sec', NULL, false),
		    ('test-expired-deadline', 'course', NULL, 'Завершённый отбор', NULL, ARRAY['сетка'], NULL, '0 sec', '-1 day', false),
		    ('test-future', 'course', NULL, 'Будущий курс вёрстки', 'Дизайн', ARRAY['figma'], NULL, '1 day', NULL, false),
		    ('test-isolated', 'course', NULL, 'Самостоятельный курс', NULL, ARRAY[]::text[], NULL, '0 sec', NULL, false)
		) AS fixture(id, kind, club_id, title, topic, tags, format, published, deadline, hidden);

		INSERT INTO activity_sessions (id, activity_id, starts_at, ends_at)
		SELECT id, activity_id, now() + starts::interval, now() + ends::interval
		FROM (VALUES
		    ('test-main-z', 'test-main', '-1 hour', '1 hour'),
		    ('test-main-a', 'test-main', '-1 hour', '1 hour'),
		    ('test-main-old', 'test-main', '-2 days', '-1 day'),
		    ('test-main-next', 'test-main', '1 day', '2 days'),
		    ('test-hidden-1', 'test-hidden', '2 hours', '3 hours'),
		    ('test-expired-1', 'test-expired', '-2 days', '-1 day'),
		    ('test-expired-2', 'test-expired', '-1 day', '-2 hours')
		) AS schedule(id, activity_id, starts, ends);

		INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number,
		                        art, color, organizer, external, source_name, published_at, tags)
		VALUES ('test-external', 'meetup', 'Сетка у партнёра', '', '', '', '01', 'arc', 'mint',
		        'Партнёр', true, 'Демо-источник', now(), ARRAY['сетка']);

		INSERT INTO courses (id, title, about, art, color, published_at)
		VALUES ('test-catalog-course', 'Основы дизайна', '', 'arc', 'mint', now());
		UPDATE activities SET course_id = 'test-catalog-course', lesson_number = 1 WHERE id = 'test-main';
	`)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("search and filters", func(t *testing.T) {
		got, err := store.List(ctx, 0, "ВЕРСТК", "course", "")
		if err != nil || got.Counts["course"] != 1 || got.Counts["club"] != 1 ||
			got.Counts["meetup"] != 0 || len(got.Sections) != 1 || got.Sections[0].ID != "course" {
			t.Fatalf("filtered listing: %+v, %v", got, err)
		}
		card := got.Sections[0].Courses[0]
		if card.ID != "test-catalog-course" || card.NextLesson == nil || card.NextLesson.ID != "test-main" {
			t.Fatalf("search should return the parent course with its next lesson: %+v", card)
		}
		detail, err := store.Course(ctx, 0, card.ID)
		if err != nil || detail.ID != card.ID {
			t.Fatalf("catalog course link: %+v, %v", detail, err)
		}
		got, err = store.List(ctx, 0, "оЧнО FIGMA", "", "")
		if err != nil || got.Counts["meetup"] != 1 || len(got.Sections) != 1 {
			t.Fatalf("format and tag search: %+v, %v", got, err)
		}
		got, err = store.List(ctx, 0, "нет-совпадений", "", "")
		if err != nil || got.Sections == nil || len(got.Sections) != 0 || got.Counts["course"] != 0 {
			t.Fatalf("unmatched search: %+v, %v", got, err)
		}
		got, err = store.List(ctx, 0, "", "", "")
		if err != nil || got.Counts["course"] != 1 || got.Counts["meetup"] != 2 || got.Counts["club"] != 2 {
			t.Fatalf("visible counts: %+v, %v", got, err)
		}
	})

	t.Run("scope filters counts before category", func(t *testing.T) {
		got, err := store.List(ctx, 0, "сетка", "club", "external")
		if err != nil || got.Counts["meetup"] != 1 || got.Counts["course"] != 0 ||
			got.Counts["club"] != 0 || got.Sections == nil || len(got.Sections) != 0 {
			t.Fatalf("external counts: %+v, %v", got, err)
		}
		got, err = store.List(ctx, 0, "", "club", "misis")
		if err != nil || got.Counts["meetup"] != 1 || got.Counts["club"] != 2 ||
			len(got.Sections) != 1 || got.Sections[0].ID != "club" {
			t.Fatalf("internal counts: %+v, %v", got, err)
		}
		external, err := store.Activity(ctx, 0, "test-external")
		if err != nil || external.Origin != (service.Origin{Scope: "external", Name: "Партнёр"}) {
			t.Fatalf("external origin: %+v, %v", external.Origin, err)
		}
	})

	t.Run("activity detail and sessions", func(t *testing.T) {
		got, err := store.Activity(ctx, 0, "test-main")
		if err != nil || got.Session == nil || got.Session.ID != "test-main-a" ||
			got.Session.StartsAt.Location() != time.UTC || got.Session.Room != nil ||
			got.Number != "01" || got.Type != "course" {
			t.Fatalf("activity preview: %+v, %v", got, err)
		}
		var ids []string
		for _, session := range got.Sessions {
			ids = append(ids, session.ID)
		}
		if !slices.Equal(ids, []string{"test-main-old", "test-main-a", "test-main-z", "test-main-next"}) {
			t.Fatalf("session order: %v", ids)
		}

		got, err = store.Activity(ctx, 0, "test-expired")
		if err != nil || got.Session == nil || got.Session.ID != "test-expired-2" {
			t.Fatalf("past session fallback: %+v, %v", got, err)
		}
		got, err = store.Activity(ctx, 0, "test-isolated")
		if err != nil || got.Session != nil || got.Sessions == nil || len(got.Sessions) != 0 || got.Tags == nil {
			t.Fatalf("activity without sessions: %+v, %v", got, err)
		}
		for _, id := range []string{"test-future", "missing"} {
			if _, err := store.Activity(ctx, 0, id); !errors.Is(err, domain.ErrResourceNotFound) {
				t.Fatalf("activity %s: %v", id, err)
			}
		}
	})

	t.Run("club and similar", func(t *testing.T) {
		got, err := store.Club(ctx, 0, "test-club")
		if err != nil || got.NextEvent == nil || got.NextEvent.ID != "test-hidden" ||
			got.NextEvent.Origin != (service.Origin{Scope: "misis", Name: "ITAM"}) {
			t.Fatalf("club event: %+v, %v", got, err)
		}
		got, err = store.Club(ctx, 0, "test-empty-club")
		if err != nil || got.NextEvent != nil {
			t.Fatalf("club without events: %+v, %v", got, err)
		}
		if _, err := store.Club(ctx, 0, "missing"); !errors.Is(err, domain.ErrResourceNotFound) {
			t.Fatalf("missing club: %v", err)
		}
		matches, err := store.Similar(ctx, 0, "test-main", 2)
		if err != nil || len(matches) != 2 || matches[0].ID != "test-match" || matches[1].ID != "test-weak" ||
			matches[0].Origin.Scope != "misis" {
			t.Fatalf("similar ranking: %+v, %v", matches, err)
		}
		matches, err = store.Similar(ctx, 0, "test-isolated", 3)
		if err != nil || matches == nil || len(matches) != 0 {
			t.Fatalf("empty similar: %+v, %v", matches, err)
		}
		if _, err := store.Similar(ctx, 0, "missing", 3); !errors.Is(err, domain.ErrResourceNotFound) {
			t.Fatalf("missing similar: %v", err)
		}
	})

	t.Run("idempotent demo seed", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Release()
		if err := postgres.SeedDemo(ctx, conn.Conn()); err != nil {
			t.Fatal(err)
		}
		if err := postgres.SeedDemo(ctx, conn.Conn()); err != nil {
			t.Fatal(err)
		}
		var courses, clubs, activities, sessions, homework int
		err = conn.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM courses WHERE is_demo),
			       (SELECT count(*) FROM clubs WHERE is_demo),
			       (SELECT count(*) FROM activities WHERE is_demo),
			       (SELECT count(*) FROM activity_sessions s JOIN activities a ON s.activity_id = a.id WHERE a.is_demo),
 (SELECT count(*) FROM homeworks h JOIN courses c ON h.course_id=c.id WHERE c.is_demo)
		`).Scan(&courses, &clubs, &activities, &sessions, &homework)
		if err != nil || courses != 5 || clubs != 7 || activities != 21 || sessions != 19 || homework != 5 {
			t.Fatalf("demo counts: courses=%d, clubs=%d, activities=%d, sessions=%d, homework=%d, err=%v", courses, clubs, activities, sessions, homework, err)
		}
		demo, err := store.Activity(ctx, 0, "intern-backend")
		if err != nil || !demo.IsDemo || demo.ExternalURL != nil || demo.SourceName == nil ||
			demo.Session != nil || demo.Course != nil || demo.CourseID != nil || demo.LessonNumber != nil || demo.RegistrationState != "external" || demo.SeatsLeft != nil {
			t.Fatalf("external demo activity: %+v, %v", demo, err)
		}
		practice, err := store.Activity(ctx, 0, "design-practice")
		if err != nil || practice.Session == nil || practice.Session.Room == nil || *practice.Session.Room != "412" ||
			practice.Session.PreviousRoom == nil || *practice.Session.PreviousRoom != "308" || practice.RegistrationState != "disabled" ||
			practice.Course == nil || practice.Course.ID != "product-design" || *practice.LessonNumber != 5 {
			t.Fatalf("demo activity with a room change: %+v, %v", practice, err)
		}
	})

	t.Run("course visibility and ordering", func(t *testing.T) {
		_, err := pool.Exec(ctx, `
			INSERT INTO courses (id, title, about, art, color, published_at, is_demo)
			VALUES ('test-course', 'Курс', '', 'arc', 'mint', now(), false),
			       ('test-empty-course', 'Курс без расписания', '', 'arc', 'mint', now(), false),
			       ('test-future-course', 'Будущий курс', '', 'arc', 'mint', now() + interval '1 day', false),
			       ('test-demo-course', 'Демо-курс', '', 'arc', 'mint', now(), true);
			UPDATE activities SET course_id = 'test-course', lesson_number = 4 WHERE id = 'test-main';
			UPDATE activities SET course_id = 'test-course', lesson_number = 1 WHERE id = 'test-expired';
			UPDATE activities SET course_id = 'test-course', lesson_number = 2 WHERE id = 'test-future';
			UPDATE activities SET course_id = 'test-future-course', lesson_number = 1 WHERE id = 'test-other';
			INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number, art, color, organizer, published_at)
			VALUES ('test-other-no-date', 'course', 'Занятие без даты', '', '', '', '01', 'arc', 'mint', 'ITAM', now());
			UPDATE activities SET course_id = 'test-demo-course', lesson_number = 2 WHERE id = 'test-isolated';
			UPDATE activities SET course_id = 'test-course', lesson_number = 5 WHERE id = 'test-other-no-date';

		`)
		if err != nil {
			t.Fatal(err)
		}
		got, err := store.Course(ctx, 0, "test-course")
		if err != nil || len(got.Lessons) != 3 || got.Lessons[0].ID != "test-expired" ||
			got.Lessons[1].ID != "test-main" || got.Lessons[2].Session != nil || got.NextLesson == nil || got.NextLesson.ID != "test-main" {
			t.Fatalf("course lessons: %+v, %v", got, err)
		}
		if len(got.PastLessons) != 1 || !got.PastLessons[0].Past || got.PastLessons[0].Attended != nil ||
			got.PastLessons[0].Title != got.Lessons[0].Title ||
			!got.PastLessons[0].StartsAt.Equal(got.Lessons[0].Session.StartsAt) ||
			got.Progress != (service.CourseProgress{Done: 1, Total: 3}) || got.Homeworks == nil || len(got.Homeworks) != 0 {
			t.Fatalf("course history and progress: %+v", got)
		}
		catalog, err := store.List(ctx, 0, "без расписания", "course", "misis")
		if err != nil || catalog.Counts["course"] != 1 || len(catalog.Sections) != 1 {
			t.Fatalf("matching course without a schedule: %+v, %v", catalog, err)
		}
		if card := catalog.Sections[0].Courses[0]; card.ID != "test-empty-course" || card.NextLesson != nil {
			t.Fatalf("empty course catalog card: %+v", card)
		}
		catalog, err = store.List(ctx, 0, "Будущий курс", "course", "")
		if err != nil || catalog.Counts["course"] != 0 {
			t.Fatalf("unpublished course visible: %+v, %v", catalog, err)
		}
		for _, id := range []string{"test-empty-course", "test-demo-course"} {
			empty, err := store.Course(ctx, 0, id)
			if err != nil || empty.Lessons == nil || len(empty.Lessons) != 0 || empty.NextLesson != nil || empty.PastLessons == nil ||
				len(empty.PastLessons) != 0 || empty.Homeworks == nil || empty.Progress.Total != 0 {
				t.Fatalf("course without visible lessons: %+v, %v", empty, err)
			}
		}
		for _, id := range []string{"test-future-course", "missing", ""} {
			if _, err := store.Course(ctx, 0, id); !errors.Is(err, domain.ErrResourceNotFound) {
				t.Fatalf("course %s: %v", id, err)
			}
		}
		for _, id := range []string{"test-other", "test-isolated"} {
			lesson, err := store.Activity(ctx, 0, id)
			if err != nil || lesson.Course != nil || lesson.CourseID != nil || lesson.LessonNumber != nil {
				t.Fatalf("lesson with unavailable course: %+v, %v", lesson, err)
			}
		}
	})
}
