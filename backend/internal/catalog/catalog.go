package catalog

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/auth"
)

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

func (s *Store) List(ctx context.Context, query, category, scope string) (Listing, error) {
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return Listing{}, err
	}
	defer tx.Rollback(ctx)

	activities, err := readActivities(ctx, tx, now, "", "", "", false)
	if err != nil {
		return Listing{}, err
	}
	clubs, err := readClubs(ctx, tx, now, "")
	if err != nil {
		return Listing{}, err
	}

	words := strings.Fields(normalize(query))
	result := Listing{
		Categories: slices.Clone(categories),
		Counts:     make(map[string]int, len(categories)),
		Sections:   make([]Section, 0, len(categories)),
		FromMisis:  true,
	}
	if userID := auth.FromContext(ctx).ID; userID != 0 {
		err := tx.QueryRow(ctx, `
			SELECT COALESCE((SELECT from_misis FROM users WHERE telegram_id = $1), true)
		`, userID).Scan(&result.FromMisis)
		if err != nil {
			return Listing{}, databaseError("read catalog viewer education", err)
		}
	}
	var courses []CourseDetail
	if scope != "external" {
		courses, err = readCourses(ctx, tx, now, "", false)
		if err != nil {
			return Listing{}, err
		}
	}
	courseByID := make(map[string]*CourseDetail, len(courses))
	for i := range courses {
		courseByID[courses[i].ID] = &courses[i]
	}
	lessonMatches := make(map[string]bool)
	categoryNames := make(map[string]string, len(categories))
	for _, c := range categories {
		categoryNames[c.ID] = c.Title + " " + c.Short
	}
	byKind := make(map[string][]Activity)
	for _, record := range activities {
		a := record.Activity
		if a.CourseID != nil {
			if course := courseByID[*a.CourseID]; course != nil {
				course.considerNextLesson(a, now)
			}
		}
		if !record.visibleInList(now) || (scope != "" && scope != a.Origin.Scope) {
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
			matchingCourses = append(matchingCourses, course.CourseSummary)
		}
	}
	matchingClubs := make([]Club, 0, len(clubs))
	for _, club := range clubs {
		if scope != "external" && matches(words, club.Title, club.Eyebrow, club.About, club.Summary, value(club.Topic),
			"club Клубы", strings.Join(club.Tags, " ")) {
			matchingClubs = append(matchingClubs, club)
		}
	}
	for _, c := range categories {
		group := byKind[c.ID]
		count := len(group)
		var items any = group
		switch c.ID {
		case "course":
			count = len(matchingCourses)
			items = matchingCourses
		case "club":
			count = len(matchingClubs)
			items = matchingClubs
		}
		result.Counts[c.ID] = count
		if count > 0 && (category == "" || category == c.ID) {
			slices.SortFunc(group, compareActivities)
			result.Sections = append(result.Sections, Section{ID: c.ID, Title: c.Title, Items: items})
		}
	}
	return result, nil
}

func (s *Store) Activity(ctx context.Context, id string) (ActivityDetail, error) {
	if id == "" {
		return ActivityDetail{}, ErrNotFound
	}
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return ActivityDetail{}, err
	}
	defer tx.Rollback(ctx)

	records, err := readActivities(ctx, tx, now, id, "", "", false)
	if err != nil {
		return ActivityDetail{}, err
	}
	if len(records) == 0 {
		return ActivityDetail{}, ErrNotFound
	}
	detail := records[0].ActivityDetail
	userID := auth.FromContext(ctx).ID
	if userID != 0 && !detail.External && detail.Session != nil && detail.Session.EndsAt.After(now) {
		err := tx.QueryRow(ctx, `
			SELECT EXISTS (
			    SELECT 1 FROM users u
			    JOIN activity_sessions s ON s.id = $2
			    WHERE u.telegram_id = $1 AND NOT u.from_misis AND s.guest_pass_required
			)
		`, userID, detail.Session.ID).Scan(&detail.GuestPass)
		if err != nil {
			return ActivityDetail{}, databaseError("read guest pass requirement", err)
		}
	}
	return detail, nil
}

func (s *Store) Club(ctx context.Context, id string) (ClubDetail, error) {
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return ClubDetail{}, err
	}
	defer tx.Rollback(ctx)

	clubs, err := readClubs(ctx, tx, now, id)
	if err != nil {
		return ClubDetail{}, err
	}
	if len(clubs) == 0 {
		return ClubDetail{}, ErrNotFound
	}

	records, err := readActivities(ctx, tx, now, "", id, "", false)
	if err != nil {
		return ClubDetail{}, err
	}
	result := ClubDetail{Club: clubs[0]}
	for _, record := range records {
		a := record.Activity
		if a.Kind == "meetup" && a.IsDemo == result.IsDemo && a.Session != nil && a.Session.EndsAt.After(now) &&
			(result.NextEvent == nil || compareActivities(a, *result.NextEvent) < 0) {
			result.NextEvent = &a
		}
	}
	return result, nil
}

func (s *Store) Similar(ctx context.Context, id string, limit int) ([]Activity, error) {
	now := time.Now()
	tx, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	base, err := readActivities(ctx, tx, now, id, "", "", false)
	if err != nil {
		return nil, err
	}
	if len(base) == 0 {
		return nil, ErrNotFound
	}
	records, err := readActivities(ctx, tx, now, "", "", "", false)
	if err != nil {
		return nil, err
	}

	baseTags := activityTags(base[0].Activity)
	type candidate struct {
		activity Activity
		score    int
	}
	var candidates []candidate
	for _, record := range records {
		a := record.Activity
		if a.ID == id || !record.visibleInList(now) {
			continue
		}
		score := 0
		for tag := range activityTags(a) {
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
		return compareActivities(a.activity, b.activity)
	})

	count := min(limit, len(candidates))
	result := make([]Activity, 0, count)
	for _, match := range candidates[:count] {
		result = append(result, match.activity)
	}
	return result, nil
}

func (r *activityRecord) prepare(now time.Time) {
	r.Type = "event"
	if r.Kind == "course" {
		r.Type = "course"
	}
	r.Origin = Origin{Scope: "misis", Name: r.Organizer}
	if r.External {
		r.Origin.Scope = "external"
	}
	if r.Deadline != nil {
		deadline := r.Deadline.UTC()
		r.Deadline = &deadline
	}
	var nearest, latest *Session
	futureSession := false
	for i := range r.Sessions {
		session := &r.Sessions[i]
		futureSession = futureSession || session.StartsAt.After(now)
		session.StartsAt = session.StartsAt.UTC()
		session.EndsAt = session.EndsAt.UTC()
		if session.EndsAt.After(now) && nearest == nil {
			nearest = session
		}
		if latest == nil || session.StartsAt.After(latest.StartsAt) {
			latest = session
		}
	}
	r.RegistrationState = r.rules.State(now, futureSession, r.SeatsLeft)
	r.Session = nearest
	if r.Session == nil {
		r.Session = latest
	}
}

func (r activityRecord) visibleInList(now time.Time) bool {
	if r.hidden {
		return false
	}
	if r.Session != nil {
		return r.Session.EndsAt.After(now)
	}
	return r.Deadline == nil || r.Deadline.After(now)
}

func compareActivities(a, b Activity) int {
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

func activityTags(a Activity) map[string]struct{} {
	tags := make(map[string]struct{}, len(a.Tags)+1)
	for _, raw := range append(slices.Clone(a.Tags), value(a.Topic)) {
		if tag := strings.TrimSpace(normalize(raw)); tag != "" {
			tags[tag] = struct{}{}
		}
	}
	return tags
}

func normalize(value string) string {
	return strings.ReplaceAll(strings.ToLower(value), "ё", "е")
}

func matches(words []string, fields ...string) bool {
	text := normalize(strings.Join(fields, " "))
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
