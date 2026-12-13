package service

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

var ErrCatalogUnavailable = errors.New("catalog database unavailable")

type CatalogListingData struct {
	Activities []ActivityRecord
	Clubs      []domain.Club
	Courses    []domain.Course
	FromMisis  bool
}

type catalogRepository interface {
	homeworkReader
	LoadHomework(context.Context, int64, string) (domain.Homework, error)
	SaveSubmission(context.Context, int64, string, string) (domain.Homework, error)
	LoadListing(ctx context.Context, now time.Time, viewerID int64, includeCourses bool) (CatalogListingData, error)
	LoadActivity(ctx context.Context, now time.Time, viewerID int64, id string) (record ActivityRecord, guestPass bool, err error)
	LoadClub(ctx context.Context, now time.Time, viewerID int64, id string) (domain.Club, []ActivityRecord, error)
	LoadSimilar(ctx context.Context, now time.Time, viewerID int64, id string) (ActivityRecord, []ActivityRecord, error)
	LoadCourse(ctx context.Context, now time.Time, viewerID int64, id string) (domain.Course, []ActivityRecord, error)
	LoadMyCourses(ctx context.Context, now time.Time, viewerID int64) ([]domain.Course, []ActivityRecord, error)
}

type Catalog struct {
	repository catalogRepository
}

func NewCatalog(repository catalogRepository) *Catalog {
	return &Catalog{repository: repository}
}

var categories = []Category{
	{"course", "Курсы", "Курсы"},
	{"hackathon", "Хакатоны", "Хакатоны"},
	{"internship", "Стажировки", "Стажировки"},
	{"meetup", "Митапы и встречи", "Митапы"},
	{"club", "Клубы", "Клубы"},
}

func ValidCategory(id string) bool {
	return id == "" || slices.ContainsFunc(categories, func(c Category) bool { return c.ID == id })
}

func (s *Catalog) List(ctx context.Context, viewerID int64, query, category, scope string) (Listing, error) {
	now := time.Now()
	data, err := s.repository.LoadListing(ctx, now, viewerID, scope != "external")
	if err != nil {
		return Listing{}, err
	}

	words := strings.Fields(NormalizeSearch(query))
	result := Listing{
		Categories: slices.Clone(categories),
		Counts:     make(map[string]int, len(categories)),
		Sections:   make([]Section, 0, len(categories)),
		FromMisis:  data.FromMisis,
	}
	courses := make([]CourseSummary, len(data.Courses))
	courseByID := make(map[string]*CourseSummary, len(courses))
	for i, course := range data.Courses {
		courses[i].Course = course
		courseByID[course.ID] = &courses[i]
	}
	lessonMatches := make(map[string]bool)
	categoryNames := make(map[string]string, len(categories))
	for _, c := range categories {
		categoryNames[c.ID] = c.Title + " " + c.Short
	}
	byKind := make(map[string][]Activity)
	for _, raw := range data.Activities {
		record := raw.Prepare(now)
		a := record.Activity
		if a.CourseID != nil {
			if course := courseByID[*a.CourseID]; course != nil {
				course.considerNextLesson(a, now)
			}
		}
		if !record.VisibleInList(now) || (scope != "" && scope != a.Origin.Scope) {
			continue
		}
		if !matches(words, a.Title, a.Description, value(a.Topic), value(a.Format), a.Organizer,
			a.Kind, categoryNames[a.Kind], value(a.Level), strings.Join(a.Tags, " ")) {
			continue
		}
		if a.Kind != "course" {
			byKind[a.Kind] = append(byKind[a.Kind], a)
		} else if a.CourseID != nil {
			lessonMatches[*a.CourseID] = true
		}
	}
	matchingCourses := make([]CourseSummary, 0, len(courses))
	for _, course := range courses {
		if lessonMatches[course.ID] || matches(words, course.Title, course.About, value(course.Topic),
			value(course.Level), value(course.Format), "course курс Курсы", strings.Join(course.Tags, " ")) {
			matchingCourses = append(matchingCourses, course)
		}
	}
	matchingClubs := make([]domain.Club, 0, len(data.Clubs))
	for _, club := range data.Clubs {
		if scope != "external" && matches(words, club.Title, club.Eyebrow, club.About, club.Summary, value(club.Topic),
			"club Клубы", strings.Join(club.Tags, " ")) {
			matchingClubs = append(matchingClubs, club)
		}
	}
	for _, c := range categories {
		section := Section{ID: c.ID, Title: c.Title}
		var count int
		switch c.ID {
		case "course":
			section.Courses = matchingCourses
			count = len(matchingCourses)
		case "club":
			section.Clubs = matchingClubs
			count = len(matchingClubs)
		default:
			section.Activities = byKind[c.ID]
			count = len(section.Activities)
		}
		result.Counts[c.ID] = count
		if count > 0 && (category == "" || category == c.ID) {
			slices.SortFunc(section.Activities, CompareActivities)
			result.Sections = append(result.Sections, section)
		}
	}
	return result, nil
}

func (s *Catalog) Activity(ctx context.Context, viewerID int64, id string) (ActivityDetail, error) {
	if id == "" {
		return ActivityDetail{}, domain.ErrResourceNotFound
	}
	now := time.Now()
	record, guestPass, err := s.repository.LoadActivity(ctx, now, viewerID, id)
	if err != nil {
		return ActivityDetail{}, err
	}
	detail := record.Prepare(now)
	detail.GuestPass = guestPass
	return detail, nil
}

func (s *Catalog) Club(ctx context.Context, viewerID int64, id string) (ClubDetail, error) {
	now := time.Now()
	club, records, err := s.repository.LoadClub(ctx, now, viewerID, id)
	if err != nil {
		return ClubDetail{}, err
	}
	result := ClubDetail{Club: club}
	for _, record := range records {
		a := record.Prepare(now).Activity
		if a.Kind == "meetup" && a.IsDemo == result.IsDemo && a.Session != nil && a.Session.EndsAt.After(now) &&
			(result.NextEvent == nil || CompareActivities(a, *result.NextEvent) < 0) {
			result.NextEvent = &a
		}
	}
	return result, nil
}

func (s *Catalog) Similar(ctx context.Context, viewerID int64, id string, limit int) ([]Activity, error) {
	now := time.Now()
	base, records, err := s.repository.LoadSimilar(ctx, now, viewerID, id)
	if err != nil {
		return nil, err
	}
	// Similarity uses tags and topic only, so the source card needs no preview.
	baseTags := ActivityTags(base.Activity)
	type candidate struct {
		activity Activity
		score    int
	}
	var candidates []candidate
	for _, raw := range records {
		record := raw.Prepare(now)
		a := record.Activity
		if a.ID == id || !record.VisibleInList(now) {
			continue
		}
		score := 0
		for tag := range ActivityTags(a.Activity) {
			if _, ok := baseTags[tag]; ok {
				score++
			}
		}
		if score > 0 {
			candidates = append(candidates, candidate{a, score})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		if a.score != b.score {
			return cmp.Compare(b.score, a.score)
		}
		return CompareActivities(a.activity, b.activity)
	})

	count := min(limit, len(candidates))
	result := make([]Activity, 0, count)
	for _, match := range candidates[:count] {
		result = append(result, match.activity)
	}
	return result, nil
}

func CompareActivities(a, b Activity) int {
	aDate, bDate := activityDate(a), activityDate(b)
	switch {
	case aDate == nil && bDate != nil:
		return 1
	case aDate != nil && bDate == nil:
		return -1
	case aDate != nil && bDate != nil && !aDate.Equal(*bDate):
		return aDate.Compare(*bDate)
	default:
		return cmp.Compare(a.ID, b.ID)
	}
}

func activityDate(a Activity) *time.Time {
	if a.Session != nil {
		return &a.Session.StartsAt
	}
	return a.Deadline
}

func ActivityTags(a domain.Activity) map[string]struct{} {
	tags := make(map[string]struct{}, len(a.Tags)+1)
	for _, raw := range append(slices.Clone(a.Tags), value(a.Topic)) {
		if tag := strings.TrimSpace(NormalizeSearch(raw)); tag != "" {
			tags[tag] = struct{}{}
		}
	}
	return tags
}

func NormalizeSearch(value string) string {
	return strings.ReplaceAll(strings.ToLower(value), "ё", "е")
}

func matches(words []string, fields ...string) bool {
	text := NormalizeSearch(strings.Join(fields, " "))
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
