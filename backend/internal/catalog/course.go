package catalog

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) Course(ctx context.Context, id string) (CourseDetail, error) {
	if id == "" {
		return CourseDetail{}, ErrNotFound
	}
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return CourseDetail{}, err
	}
	defer tx.Rollback(ctx)

	courses, err := readCourses(ctx, tx, now, id)
	if err != nil {
		return CourseDetail{}, err
	}
	if len(courses) == 0 {
		return CourseDetail{}, ErrNotFound
	}

	records, err := readActivities(ctx, tx, now, "", "", id)
	if err != nil {
		return CourseDetail{}, err
	}
	course := courses[0]
	course.Lessons = make([]Activity, 0, len(records))
	course.PastLessons = make([]PastLesson, 0, len(records))
	course.Homeworks = []struct{}{}
	for _, record := range records {
		lesson := record.Activity
		course.Lessons = append(course.Lessons, lesson)
		course.considerNextLesson(lesson, now)
		if lesson.Session != nil && !lesson.Session.EndsAt.After(now) {
			course.PastLessons = append(course.PastLessons, PastLesson{
				Title: lesson.Title, StartsAt: lesson.Session.StartsAt, Past: true,
			})
		}
	}
	slices.SortFunc(course.Lessons, func(a, b Activity) int {
		return cmp.Compare(*a.LessonNumber, *b.LessonNumber)
	})
	slices.SortFunc(course.PastLessons, func(a, b PastLesson) int {
		if order := a.StartsAt.Compare(b.StartsAt); order != 0 {
			return order
		}
		return cmp.Compare(a.Title, b.Title)
	})
	course.Progress = CourseProgress{Done: len(course.PastLessons), Total: len(course.Lessons)}
	return course, nil
}

func (c *CourseSummary) considerNextLesson(lesson Activity, now time.Time) {
	if lesson.Session != nil && lesson.Session.EndsAt.After(now) &&
		(c.NextLesson == nil || compareActivities(lesson, *c.NextLesson) < 0) {
		c.NextLesson = &lesson
	}
}

func readCourses(ctx context.Context, db querier, now time.Time, id string) ([]CourseDetail, error) {
	rows, err := db.Query(ctx, `
		SELECT id, title, about, art, color, topic, level, format, semester, platform_url, tags, is_demo
		FROM courses
		WHERE published_at <= $1 AND ($2 = '' OR id = $2)
		ORDER BY title, id
	`, now, id)
	if err != nil {
		return nil, databaseError("query courses", err)
	}
	courses, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CourseDetail, error) {
		var course CourseDetail
		err := row.Scan(&course.ID, &course.Title, &course.About, &course.Art, &course.Color,
			&course.Topic, &course.Level, &course.Format, &course.Semester, &course.PlatformURL, &course.Tags, &course.IsDemo)
		return course, err
	})
	if err != nil {
		return nil, databaseError("read courses", err)
	}
	return courses, nil
}
