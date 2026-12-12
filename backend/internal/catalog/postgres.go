package catalog

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound    = domain.ErrResourceNotFound
	ErrUnavailable = errors.New("catalog database unavailable")
)

type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

type activityRecord struct {
	ActivityDetail
	hidden bool
	rules  domain.DirectRegistrationRules
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// SQL scopes reads to published cards and retrieves each schedule in the same
// statement. The projection preserves sessions without location information.
func readActivities(ctx context.Context, db querier, now time.Time, id, clubID, courseID string, enrolledOnly bool) ([]activityRecord, error) {
	rows, err := db.Query(ctx, `
		SELECT a.id, a.kind, a.title, a.description, a.level, a.topic, a.audience,
		       a.tags, a.eyebrow, a.series, a.poster_number, a.art, a.color, a.organizer,
		       a.external, a.external_url, a.source_name, a.club_id, a.deadline_at,
		       a.team_size, a.format, a.start_label, a.is_demo, a.hidden_in_catalog,
		       c.id, c.title, CASE WHEN c.id IS NOT NULL THEN a.lesson_number END,
		       COALESCE(schedule.sessions, '[]'::jsonb),
		       a.registration_enabled, a.course_id IS NOT NULL, a.capacity,
		       CASE WHEN a.course_id IS NULL THEN r.id ELSE e.id END::text,
		       CASE WHEN a.course_id IS NULL THEN r.created_at ELSE e.created_at END,
		       saved.user_id IS NOT NULL, COALESCE(seats.used, 0)
		FROM activities a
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
		        'building', building, 'room', room, 'previousRoom', previous_room
		    ) ORDER BY starts_at, id) AS sessions
		    FROM activity_sessions WHERE activity_id = a.id
		) schedule ON true
		WHERE a.published_at <= $1 AND ($2 = '' OR a.id = $2) AND ($3 = '' OR a.club_id = $3)
		    AND ($4 = '' OR c.id = $4) AND (NOT $6 OR e.user_id IS NOT NULL)
	`, now, id, clubID, courseID, auth.FromContext(ctx).ID, enrolledOnly)
	if err != nil {
		return nil, databaseError("query activities", err)
	}

	records, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (activityRecord, error) {
		var record activityRecord
		var courseTitle, registrationID *string
		var registeredAt *time.Time
		var occupied int
		a := &record.Activity
		err := row.Scan(&a.ID, &a.Kind, &a.Title, &a.Description, &a.Level, &a.Topic, &a.Audience,
			&a.Tags, &a.Eyebrow, &a.Series, &a.Number, &a.Art, &a.Color, &a.Organizer,
			&a.External, &a.ExternalURL, &a.SourceName, &a.ClubID, &a.Deadline,
			&a.TeamSize, &a.Format, &a.StartLabel, &a.IsDemo, &record.hidden,
			&a.CourseID, &courseTitle, &a.LessonNumber, &record.Sessions,
			&record.rules.Enabled, &record.rules.CourseLesson, &record.rules.Capacity,
			&registrationID, &registeredAt, &a.Viewer.Saved, &occupied)
		if err != nil {
			return activityRecord{}, err
		}
		if a.CourseID != nil {
			a.Course = &CourseRef{ID: *a.CourseID, Title: *courseTitle}
		}
		if registrationID != nil {
			registration := Registration{ID: *registrationID, ActivityID: a.ID, Status: domain.RegistrationConfirmed, CreatedAt: registeredAt.UTC()}
			if a.CourseID != nil {
				registration.Via, registration.CourseID = "course", *a.CourseID
			}
			a.Viewer.Registration = &registration
		}
		record.rules.External, record.rules.Deadline = a.External, a.Deadline
		a.SeatsLeft = record.rules.SeatsLeft(occupied)
		record.prepare(now)
		return record, nil
	})
	if err != nil {
		return nil, databaseError("read activities", err)
	}
	return records, nil
}

func readClubs(ctx context.Context, db querier, now time.Time, id string) ([]Club, error) {
	rows, err := db.Query(ctx, `
		SELECT id, title, eyebrow, summary, about, chat_label, chat_url, topic, art, color, tags, is_demo
		FROM clubs
		WHERE published_at <= $1 AND ($2 = '' OR id = $2)
		ORDER BY title, id
	`, now, id)
	if err != nil {
		return nil, databaseError("query clubs", err)
	}

	clubs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Club, error) {
		var club Club
		err := row.Scan(&club.ID, &club.Title, &club.Eyebrow, &club.Summary, &club.About,
			&club.ChatLabel, &club.ChatURL, &club.Topic, &club.Art, &club.Color, &club.Tags, &club.IsDemo)
		return club, err
	})
	if err != nil {
		return nil, databaseError("read clubs", err)
	}
	return clubs, nil
}

func (s *Store) snapshot(ctx context.Context) (pgx.Tx, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, databaseError("start catalog snapshot", err)
	}
	return tx, nil
}

func databaseError(operation string, err error) error {
	var pgErr *pgconn.PgError
	var netErr net.Error
	var connectErr *pgconn.ConnectError
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) ||
		errors.As(err, &connectErr) || pgconn.SafeToRetry(err) ||
		(errors.As(err, &pgErr) && (strings.HasPrefix(pgErr.Code, "08") ||
			pgErr.Code == "57P01" || pgErr.Code == "57P02" || pgErr.Code == "57P03" || pgErr.Code == "53300")) {
		err = errors.Join(ErrUnavailable, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
