package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var importLocation = func() *time.Location {
	location, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	}
	return location
}()

var importEyebrows = map[string]string{"hackathon": "Хакатон", "meetup": "Событие", "internship": "Стажировка"}

type ExternalImportRepository struct {
	pool *pgxpool.Pool
}

func NewExternalImportRepository(pool *pgxpool.Pool) *ExternalImportRepository {
	return &ExternalImportRepository{pool: pool}
}

// SaveExternalEvent creates or updates the card of one imported event under the import row lock.
func (r *ExternalImportRepository) SaveExternalEvent(ctx context.Context, e service.ExternalEvent, publish bool, now time.Time) (service.ImportOutcome, error) {
	var outcome service.ImportOutcome
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Serializes concurrent imports of the same event before the row exists.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", e.Source+"\n"+e.ExternalID); err != nil {
			return err
		}
		var activityID, hash, kind string
		err := tx.QueryRow(ctx, `
			SELECT x.activity_id,x.content_hash,a.kind FROM external_imports x JOIN activities a ON a.id=x.activity_id WHERE x.source=$1 AND x.external_id=$2
		`, e.Source, e.ExternalID).Scan(&activityID, &hash, &kind)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil && (kind == "internship") != (e.Kind == "internship") {
			outcome = service.ImportRejected
			return nil
		}
		if errors.Is(err, pgx.ErrNoRows) && e.Withdraw == "" {
			duplicate, dupErr := hasDuplicate(ctx, tx, e)
			if dupErr != nil || duplicate {
				outcome = service.ImportDuplicate
				return dupErr
			}
		}
		result, syncErr := syncInternship(ctx, tx, e, now)
		if syncErr != nil || result != "" {
			outcome = result
			return syncErr
		}
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			outcome = service.ImportCreated
			return createExternal(ctx, tx, e, publish, now)
		case hash == e.Hash:
			outcome = service.ImportUnchanged
			if publish {
				_, err := tx.Exec(ctx, "UPDATE activities SET published_at = $2 WHERE id = $1 AND published_at IS NULL", activityID, now)
				return err
			}
			return nil
		default:
			outcome = service.ImportUpdated
			e.ActivityID = activityID
			return updateExternal(ctx, tx, e, publish, now)
		}
	})
	if err != nil {
		return "", catalogError("save external event", err)
	}
	return outcome, nil
}

// CountPublishedAt includes existing drafts that became public without changing their content.
func (r *ExternalImportRepository) CountPublishedAt(ctx context.Context, source string, publishedAt time.Time) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM external_imports x JOIN activities a ON a.id=x.activity_id
		WHERE x.source=$1 AND a.published_at=$2
	`, source, publishedAt).Scan(&count)
	return count, err
}

// hasDuplicate finds another card with the same normalized title that starts on the same Moscow day,
// for example the same hackathon published by two sources.
func hasDuplicate(ctx context.Context, tx pgx.Tx, e service.ExternalEvent) (bool, error) {
	if e.StartsAt == nil {
		return false, nil
	}
	local := e.StartsAt.In(importLocation)
	dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, importLocation)
	rows, err := tx.Query(ctx, `
		SELECT DISTINCT a.title FROM activities a JOIN activity_sessions s ON s.activity_id = a.id
		WHERE s.starts_at >= $1 AND s.starts_at < $2
	`, dayStart, dayStart.AddDate(0, 0, 1))
	if err != nil {
		return false, err
	}
	titles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return false, err
	}
	key := service.DuplicateKey(e.Title, *e.StartsAt, importLocation)
	for _, title := range titles {
		if service.DuplicateKey(title, *e.StartsAt, importLocation) == key {
			return true, nil
		}
	}
	return false, nil
}

func createExternal(ctx context.Context, tx pgx.Tx, e service.ExternalEvent, publish bool, now time.Time) error {
	var published *time.Time
	if publish {
		published = &now
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO activities (id, kind, title, description, eyebrow, series, poster_number, art, color,
		                        organizer, topic, tags, external, external_url, source_name, deadline_at, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, '00', 'squares', 'lavender', $7, $8, $9, true, $10, $6, $11, $12)
	`, e.ActivityID, e.Kind, e.Title, e.Description, importEyebrows[e.Kind], e.Source,
		e.Organizer, e.Topic, e.Tags, e.URL, e.Deadline, published)
	if err != nil {
		return fmt.Errorf("insert activity: %w", err)
	}
	if err := saveExternalSession(ctx, tx, e); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO external_imports (source, external_id, activity_id, content_hash, imported_at, updated_at, starts_on, deadline_on, location)
		VALUES ($1, $2, $3, $4, $5, $5, NULLIF($6,'')::date, NULLIF($7,'')::date, $8)
	`, e.Source, e.ExternalID, e.ActivityID, e.Hash, now, e.StartsOn, e.DeadlineOn, e.Location)
	return err
}

// updateExternal refreshes source fields after lifecycle checks.
func updateExternal(ctx context.Context, tx pgx.Tx, e service.ExternalEvent, publish bool, now time.Time) error {
	_, err := tx.Exec(ctx, `
		UPDATE activities SET kind = $2, title = $3, description = $4, eyebrow = $5, organizer = $6,
		    topic = $7, tags = $8, external_url = $9, deadline_at = $10,
		    published_at = CASE WHEN $11 AND published_at IS NULL THEN $12 ELSE published_at END
		WHERE id = $1
	`, e.ActivityID, e.Kind, e.Title, e.Description, importEyebrows[e.Kind], e.Organizer,
		e.Topic, e.Tags, e.URL, e.Deadline, publish, now)
	if err != nil {
		return fmt.Errorf("update activity: %w", err)
	}
	if err := saveExternalSession(ctx, tx, e); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE external_imports SET content_hash = $3, updated_at = $4,
             starts_on=NULLIF($5,'')::date, deadline_on=NULLIF($6,'')::date, location=$7
        WHERE source = $1 AND external_id = $2
	`, e.Source, e.ExternalID, e.Hash, now, e.StartsOn, e.DeadlineOn, e.Location)
	return err
}

// One session per imported event. The location goes to building; the room is not invented.
func saveExternalSession(ctx context.Context, tx pgx.Tx, e service.ExternalEvent) error {
	id := e.ActivityID + "-1"
	if e.StartsAt == nil {
		_, err := tx.Exec(ctx, "DELETE FROM activity_sessions WHERE id = $1", id)
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO activity_sessions (id, activity_id, building, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET building = EXCLUDED.building, starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at
	`, id, e.ActivityID, e.Location, e.StartsAt, e.EndsAt)
	return err
}
