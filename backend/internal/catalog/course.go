package catalog

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) Course(ctx context.Context, id string) (CourseDetail, error) {
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return CourseDetail{}, err
	}
	defer tx.Rollback(ctx)

	var course CourseDetail
	err = tx.QueryRow(ctx, `
		SELECT id, title, about, art, color, topic, level, format, semester, platform_url, tags, is_demo
		FROM courses WHERE id = $1 AND published_at <= $2
	`, id, now).Scan(&course.ID, &course.Title, &course.About, &course.Art, &course.Color,
		&course.Topic, &course.Level, &course.Format, &course.Semester, &course.PlatformURL, &course.Tags, &course.IsDemo)
	if errors.Is(err, pgx.ErrNoRows) {
		return CourseDetail{}, ErrNotFound
	}
	if err != nil {
		return CourseDetail{}, databaseError("read course", err)
	}

	records, err := readActivities(ctx, tx, now, "", "", id)
	if err != nil {
		return CourseDetail{}, err
	}
	course.Lessons = make([]Activity, 0, len(records))
	for _, record := range records {
		lesson := record.Activity
		course.Lessons = append(course.Lessons, lesson)
		if lesson.Session != nil && lesson.Session.EndsAt.After(now) &&
			(course.NextLesson == nil || compareActivities(lesson, *course.NextLesson) < 0) {
			course.NextLesson = &lesson
		}
	}
	slices.SortFunc(course.Lessons, func(a, b Activity) int {
		return cmp.Compare(*a.LessonNumber, *b.LessonNumber)
	})
	return course, nil
}
