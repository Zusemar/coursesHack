package service

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

func (s *Catalog) Course(ctx context.Context, viewerID int64, id string) (CourseDetail, error) {
	if id == "" {
		return CourseDetail{}, domain.ErrResourceNotFound
	}
	now := time.Now()
	current, records, err := s.repository.LoadCourse(ctx, now, viewerID, id)
	if err != nil {
		return CourseDetail{}, err
	}
	course := CourseDetail{CourseSummary: CourseSummary{Course: current}}
	course.Lessons = make([]Activity, 0, len(records))
	course.PastLessons = make([]PastLesson, 0, len(records))
	course.Homeworks, err = s.repository.CourseHomework(ctx, viewerID, id)
	if err != nil {
		return CourseDetail{}, err
	}
	for _, record := range records {
		lesson := record.Prepare(now).Activity
		attended := course.Progress.countVisit(record.Sessions)
		course.Lessons = append(course.Lessons, lesson)
		course.considerNextLesson(lesson, now)
		if lessonFinished(lesson, now) {
			course.PastLessons = append(course.PastLessons, PastLesson{
				Title: lesson.Title, StartsAt: lesson.Session.StartsAt, Past: true, Attended: attended,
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
	course.Progress.Done, course.Progress.Total = len(course.PastLessons), len(course.Lessons)
	return course, nil
}

func (c *CourseSummary) considerNextLesson(lesson Activity, now time.Time) {
	if lesson.Session != nil && lesson.Session.EndsAt.After(now) &&
		(c.NextLesson == nil || CompareActivities(lesson, *c.NextLesson) < 0) {
		c.NextLesson = &lesson
	}
}

func (s *Catalog) MyCourses(ctx context.Context, viewerID int64) ([]MyCourse, error) {
	now := time.Now()
	courses, lessons, err := s.repository.LoadMyCourses(ctx, now, viewerID)
	if err != nil {
		return nil, err
	}
	result := make([]MyCourse, len(courses))
	byID := make(map[string]*MyCourse, len(courses))
	for i, course := range courses {
		result[i].Course = course
		byID[course.ID] = &result[i]
	}
	open, err := s.repository.OpenHomework(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	for _, h := range open {
		if course := byID[h.Course.ID]; course != nil {
			course.OpenHomework++
		}
	}
	for _, record := range lessons {
		lesson := record.Prepare(now).Activity
		course := byID[*lesson.CourseID]
		course.considerNextLesson(lesson, now)
		course.Progress.countVisit(record.Sessions)
		course.Progress.Total++
		if lessonFinished(lesson, now) {
			course.Progress.Done++
		}
	}
	return result, nil
}

// Count lessons once even when several sessions were attended.
func (p *CourseProgress) countVisit(sessions []domain.Session) *bool {
	for _, s := range sessions {
		if s.CheckedInAt != nil {
			if p.Attended == nil {
				p.Attended = new(int)
			}
			(*p.Attended)++
			attended := true
			return &attended
		}
	}
	return nil
}

func lessonFinished(lesson Activity, now time.Time) bool {
	return lesson.Session != nil && !lesson.Session.EndsAt.After(now)
}
