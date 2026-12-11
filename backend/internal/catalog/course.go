package catalog

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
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

	courses, err := readCourses(ctx, tx, now, id, false)
	if err != nil {
		return CourseDetail{}, err
	}
	if len(courses) == 0 {
		return CourseDetail{}, ErrNotFound
	}

	records, err := readActivities(ctx, tx, now, "", "", id, false)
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
		if lessonFinished(lesson, now) {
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

func readCourses(ctx context.Context, db querier, now time.Time, id string, enrolledOnly bool) ([]CourseDetail, error) {
	rows, err := db.Query(ctx, `
		SELECT c.id, c.title, c.about, c.art, c.color, c.topic, c.level, c.format, c.semester,
		       c.platform_url, c.tags, c.is_demo, c.enrollment_open, e.user_id IS NOT NULL
		FROM courses c
		LEFT JOIN course_enrollments e ON e.course_id = c.id AND e.user_id = $3
		WHERE c.published_at <= $1 AND ($2 = '' OR c.id = $2) AND (NOT $4 OR e.user_id IS NOT NULL)
		ORDER BY c.title, c.id
	`, now, id, auth.FromContext(ctx).ID, enrolledOnly)
	if err != nil {
		return nil, databaseError("query courses", err)
	}
	courses, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (CourseDetail, error) {
		var course CourseDetail
		err := row.Scan(&course.ID, &course.Title, &course.About, &course.Art, &course.Color,
			&course.Topic, &course.Level, &course.Format, &course.Semester, &course.PlatformURL, &course.Tags, &course.IsDemo,
			&course.EnrollmentOpen, &course.Enrolled)
		return course, err
	})
	if err != nil {
		return nil, databaseError("read courses", err)
	}
	return courses, nil
}

func (s *Store) MyCourses(ctx context.Context) ([]MyCourse, error) {
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	courses, err := readCourses(ctx, tx, now, "", true)
	if err != nil {
		return nil, err
	}
	result := make([]MyCourse, len(courses))
	if len(courses) == 0 {
		return result, nil
	}
	byID := make(map[string]*MyCourse, len(courses))
	for i, course := range courses {
		result[i].CourseSummary = course.CourseSummary
		byID[course.ID] = &result[i]
	}
	lessons, err := readActivities(ctx, tx, now, "", "", "", true)
	if err != nil {
		return nil, err
	}
	for _, record := range lessons {
		lesson := record.Activity
		course := byID[*lesson.CourseID]
		course.considerNextLesson(lesson, now)
		course.Progress.Total++
		if lessonFinished(lesson, now) {
			course.Progress.Done++
		}
	}
	return result, nil
}

func lessonFinished(lesson Activity, now time.Time) bool {
	return lesson.Session != nil && !lesson.Session.EndsAt.After(now)
}
