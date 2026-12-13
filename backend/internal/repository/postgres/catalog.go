package postgres

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CatalogRepository struct {
	db *pgxpool.Pool
}

func NewCatalogRepository(db *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{db: db}
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

type activityFilter struct {
	id           string
	clubID       string
	courseID     string
	enrolledOnly bool
}

// Session JSON is a SQL projection. Its field names are independent of HTTP DTOs.
type sessionRow struct {
	ID           string     `json:"id"`
	Label        *string    `json:"label"`
	StartsAt     time.Time  `json:"startsAt"`
	EndsAt       time.Time  `json:"endsAt"`
	Building     *string    `json:"building"`
	Room         *string    `json:"room"`
	CheckedInAt  *time.Time `json:"checkedInAt"`
	PreviousRoom *string    `json:"previousRoom"`
}

// Schedule and viewer facts are loaded in the same statement as each published card.
func readActivities(ctx context.Context, db querier, now time.Time, viewerID int64, filter activityFilter) ([]service.ActivityRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT a.id, a.kind, a.title, a.description, a.level, a.topic, a.audience,
		       a.tags, a.eyebrow, a.series, a.poster_number, a.art, a.color, a.organizer,
		       a.external, a.external_url, a.source_name, a.club_id, a.deadline_at,
			   to_char(coalesce(l.deadline_on,x.deadline_on),'YYYY-MM-DD'), to_char(coalesce(l.starts_on,x.starts_on),'YYYY-MM-DD'),
		       a.team_size, CASE WHEN a.kind='hackathon' THEN coalesce(a.format,x.location) ELSE a.format END, a.start_label, a.is_demo, a.hidden_in_catalog,
		       a.cover_url, a.featured,
		       c.id, c.title, CASE WHEN c.id IS NOT NULL THEN a.lesson_number END,
		       COALESCE(schedule.sessions, '[]'::jsonb),
		       a.registration_enabled, a.course_id IS NOT NULL, a.capacity,
		       CASE WHEN a.course_id IS NULL THEN r.id ELSE e.id END::text,
		       CASE WHEN a.course_id IS NULL THEN r.created_at ELSE e.created_at END,
		       saved.user_id IS NOT NULL, COALESCE(seats.used, 0)
		FROM activities a
		LEFT JOIN external_imports x ON x.activity_id=a.id
		LEFT JOIN internship_lifecycle l ON l.source=x.source AND l.external_id=x.external_id
		LEFT JOIN courses c ON c.id = a.course_id AND c.published_at <= $1 AND c.is_demo = a.is_demo
		LEFT JOIN registrations r ON r.activity_id = a.id AND r.user_id = $5
		LEFT JOIN saved_activities saved ON saved.activity_id = a.id AND saved.user_id = $5
		LEFT JOIN course_enrollments e ON e.course_id = c.id AND e.user_id = $5
		LEFT JOIN LATERAL (
		    SELECT count(*) AS used FROM registrations WHERE activity_id = a.id AND a.capacity IS NOT NULL
		) seats ON true
		LEFT JOIN LATERAL (
		    SELECT jsonb_agg(jsonb_build_object(
		        'id', id, 'label', label, 'startsAt', starts_at, 'endsAt', ends_at,
		        'checkedInAt', (SELECT checked_in_at FROM attendances WHERE session_id=activity_sessions.id AND user_id=$5),
                'building', building, 'room', room, 'previousRoom', previous_room
		    ) ORDER BY starts_at, id) AS sessions
		    FROM activity_sessions WHERE activity_id = a.id
		) schedule ON true
		WHERE a.published_at <= $1 AND internship_visible(l,$1)
            AND (a.kind <> 'hackathon' OR x.activity_id IS NULL OR (
                (x.deadline_on IS NULL OR x.deadline_on >= ($1::timestamptz AT TIME ZONE 'Europe/Moscow')::date)
                AND (x.starts_on IS NULL OR x.starts_on >= ($1::timestamptz AT TIME ZONE 'Europe/Moscow')::date)
                AND (a.deadline_at IS NULL OR a.deadline_at > $1)
            ))
            AND ($2 = '' OR a.id = $2) AND ($3 = '' OR a.club_id = $3)
		    AND ($4 = '' OR c.id = $4) AND (NOT $6 OR e.user_id IS NOT NULL)
	`, now, filter.id, filter.clubID, filter.courseID, viewerID, filter.enrolledOnly)
	if err != nil {
		return nil, catalogError("query activities", err)
	}

	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (service.ActivityRecord, error) {
		var record service.ActivityRecord
		var courseTitle, registrationID *string
		var registeredAt *time.Time
		var sessions []sessionRow
		a := &record.Activity
		err := row.Scan(&a.ID, &a.Kind, &a.Title, &a.Description, &a.Level, &a.Topic, &a.Audience,
			&a.Tags, &a.Eyebrow, &a.Series, &a.Number, &a.Art, &a.Color, &a.Organizer,
			&a.External, &a.ExternalURL, &a.SourceName, &a.ClubID, &a.Deadline, &a.DeadlineOn, &a.StartsOn,
			&a.TeamSize, &a.Format, &a.StartLabel, &a.IsDemo, &record.Hidden,
			&a.Cover, &a.Featured,
			&a.CourseID, &courseTitle, &a.LessonNumber, &sessions,
			&record.Rules.Enabled, &record.Rules.CourseLesson, &record.Rules.Capacity,
			&registrationID, &registeredAt, &a.Viewer.Saved, &record.Occupied)
		if err != nil {
			return service.ActivityRecord{}, err
		}
		if a.CourseID != nil {
			a.Course = &domain.CourseRef{ID: *a.CourseID, Title: *courseTitle}
		}
		if registrationID != nil {
			registration := domain.ActivityRegistration{ID: *registrationID, ActivityID: a.ID, Status: domain.RegistrationConfirmed, CreatedAt: registeredAt.UTC()}
			if a.CourseID != nil {
				registration.Via, registration.CourseID = "course", *a.CourseID
			}
			a.Viewer.Registration = &registration
		}
		record.Rules.External, record.Rules.Deadline = a.External, a.Deadline
		if sessions != nil {
			record.Sessions = make([]domain.Session, len(sessions))
			for i, session := range sessions {
				record.Sessions[i] = domain.Session(session)
			}
		}
		return record, nil
	})
	if err != nil {
		return nil, catalogError("read activities", err)
	}
	return records, nil
}

func readClubs(ctx context.Context, db querier, now time.Time, id string) ([]domain.Club, error) {
	rows, err := db.Query(ctx, `
		SELECT id, title, eyebrow, summary, about, chat_label, chat_url, topic, art, color, tags, is_demo
		FROM clubs
		WHERE published_at <= $1 AND ($2 = '' OR id = $2)
		ORDER BY title, id
	`, now, id)
	if err != nil {
		return nil, catalogError("query clubs", err)
	}

	clubs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Club, error) {
		var club domain.Club
		err := row.Scan(&club.ID, &club.Title, &club.Eyebrow, &club.Summary, &club.About,
			&club.ChatLabel, &club.ChatURL, &club.Topic, &club.Art, &club.Color, &club.Tags, &club.IsDemo)
		return club, err
	})
	if err != nil {
		return nil, catalogError("read clubs", err)
	}
	return clubs, nil
}

func readCourses(ctx context.Context, db querier, now time.Time, viewerID int64, id string, enrolledOnly bool) ([]domain.Course, error) {
	rows, err := db.Query(ctx, `
		SELECT c.id, c.title, c.about, c.art, c.color, c.topic, c.level, c.format, c.semester,
		       c.platform_url, c.tags, c.is_demo, c.enrollment_open, e.user_id IS NOT NULL
		FROM courses c
		LEFT JOIN course_enrollments e ON e.course_id = c.id AND e.user_id = $3
		WHERE c.published_at <= $1 AND ($2 = '' OR c.id = $2) AND (NOT $4 OR e.user_id IS NOT NULL)
		ORDER BY c.title, c.id
	`, now, id, viewerID, enrolledOnly)
	if err != nil {
		return nil, catalogError("query courses", err)
	}
	courses, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Course, error) {
		var course domain.Course
		err := row.Scan(&course.ID, &course.Title, &course.About, &course.Art, &course.Color,
			&course.Topic, &course.Level, &course.Format, &course.Semester, &course.PlatformURL, &course.Tags, &course.IsDemo,
			&course.EnrollmentOpen, &course.Enrolled)
		return course, err
	})
	if err != nil {
		return nil, catalogError("read courses", err)
	}
	return courses, nil
}

func beginCatalogSnapshot(ctx context.Context, db *pgxpool.Pool) (pgx.Tx, error) {
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, catalogError("start catalog snapshot", err)
	}
	return tx, nil
}

func (r *CatalogRepository) LoadListing(ctx context.Context, now time.Time, viewerID int64, includeCourses bool) (service.CatalogListingData, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return service.CatalogListingData{}, err
	}
	defer tx.Rollback(ctx)

	activities, err := readActivities(ctx, tx, now, viewerID, activityFilter{})
	if err != nil {
		return service.CatalogListingData{}, err
	}
	clubs, err := readClubs(ctx, tx, now, "")
	if err != nil {
		return service.CatalogListingData{}, err
	}
	data := service.CatalogListingData{Activities: activities, Clubs: clubs, FromMisis: true}
	if viewerID != 0 {
		err = tx.QueryRow(ctx, `
			SELECT COALESCE((SELECT from_misis FROM users WHERE telegram_id = $1), true)
		`, viewerID).Scan(&data.FromMisis)
		if err != nil {
			return service.CatalogListingData{}, catalogError("read catalog viewer education", err)
		}
	}
	if includeCourses {
		data.Courses, err = readCourses(ctx, tx, now, viewerID, "", false)
		if err != nil {
			return service.CatalogListingData{}, err
		}
	}
	return data, nil
}

func (r *CatalogRepository) LoadActivity(ctx context.Context, now time.Time, viewerID int64, id string) (service.ActivityRecord, bool, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return service.ActivityRecord{}, false, err
	}
	defer tx.Rollback(ctx)

	records, err := readActivities(ctx, tx, now, viewerID, activityFilter{id: id})
	if err != nil {
		return service.ActivityRecord{}, false, err
	}
	if len(records) == 0 {
		return service.ActivityRecord{}, false, domain.ErrResourceNotFound
	}
	record := records[0]
	if viewerID == 0 || record.Activity.External {
		return record, false, nil
	}
	session, _ := domain.SelectSession(record.Sessions, now)
	if session == nil || !session.EndsAt.After(now) {
		return record, false, nil
	}
	var guestPass bool
	err = tx.QueryRow(ctx, `
			SELECT EXISTS (
			    SELECT 1 FROM users u
			    JOIN activity_sessions s ON s.id = $2
			    WHERE u.telegram_id = $1 AND NOT u.from_misis AND s.guest_pass_required
			)
		`, viewerID, session.ID).Scan(&guestPass)
	if err != nil {
		return service.ActivityRecord{}, false, catalogError("read guest pass requirement", err)
	}
	return record, guestPass, nil
}

func (r *CatalogRepository) LoadClub(ctx context.Context, now time.Time, viewerID int64, id string) (domain.Club, []service.ActivityRecord, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return domain.Club{}, nil, err
	}
	defer tx.Rollback(ctx)

	clubs, err := readClubs(ctx, tx, now, id)
	if err != nil {
		return domain.Club{}, nil, err
	}
	if len(clubs) == 0 {
		return domain.Club{}, nil, domain.ErrResourceNotFound
	}
	activities, err := readActivities(ctx, tx, now, viewerID, activityFilter{clubID: id})
	return clubs[0], activities, err
}

func (r *CatalogRepository) LoadSimilar(ctx context.Context, now time.Time, viewerID int64, id string) (service.ActivityRecord, []service.ActivityRecord, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return service.ActivityRecord{}, nil, err
	}
	defer tx.Rollback(ctx)

	base, err := readActivities(ctx, tx, now, viewerID, activityFilter{id: id})
	if err != nil {
		return service.ActivityRecord{}, nil, err
	}
	if len(base) == 0 {
		return service.ActivityRecord{}, nil, domain.ErrResourceNotFound
	}
	activities, err := readActivities(ctx, tx, now, viewerID, activityFilter{})
	return base[0], activities, err
}

func (r *CatalogRepository) LoadCourse(ctx context.Context, now time.Time, viewerID int64, id string) (domain.Course, []service.ActivityRecord, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return domain.Course{}, nil, err
	}
	defer tx.Rollback(ctx)

	courses, err := readCourses(ctx, tx, now, viewerID, id, false)
	if err != nil {
		return domain.Course{}, nil, err
	}
	if len(courses) == 0 {
		return domain.Course{}, nil, domain.ErrResourceNotFound
	}
	lessons, err := readActivities(ctx, tx, now, viewerID, activityFilter{courseID: id})
	return courses[0], lessons, err
}

func (r *CatalogRepository) LoadMyCourses(ctx context.Context, now time.Time, viewerID int64) ([]domain.Course, []service.ActivityRecord, error) {
	tx, err := beginCatalogSnapshot(ctx, r.db)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	courses, err := readCourses(ctx, tx, now, viewerID, "", true)
	if err != nil || len(courses) == 0 {
		return courses, nil, err
	}
	lessons, err := readActivities(ctx, tx, now, viewerID, activityFilter{enrolledOnly: true})
	return courses, lessons, err
}
