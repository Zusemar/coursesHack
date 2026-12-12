package service

import (
	"cmp"
	"context"
	"slices"
	"time"
)

// Wrapped counts only what the server knows: registrations, course enrollments and plans.
// None of them confirms attendance, so the summary has no visits or hours.

const (
	StatsActionRegistration = "registration"
	StatsActionEnrollment   = "enrollment"
	StatsActionSave         = "save"

	StatsHeatmapWeeks = 15
)

var StatsPeriods = []string{"month", "semester", "all"}

// StatsAction is one current personal action. Cancelled registrations and removed plans are not stored.
type StatsAction struct {
	Type   string
	At     time.Time
	ItemID string // activity or course ID
	Kind   string // activity kind; course enrollments use "course"
	Topic  *string
	IsDemo bool
}

type StatsData struct {
	UserSince *time.Time // nil when the profile was never stored
	Actions   []StatsAction
	Interests []string
}

type StatsCount struct {
	ID    string
	Title string
	Count int
}

type StatsHeatmap struct {
	From  time.Time // Monday, Moscow date
	Weeks int
	Days  map[string]int // YYYY-MM-DD in Moscow → actions
}

type Stats struct {
	Period        string
	From, To      time.Time // Moscow dates, inclusive
	Registrations int
	Courses       int
	Saves         int
	ActiveDays    int
	TopTopic      *string
	ByTopic       []StatsCount
	ByKind        []StatsCount
	Interests     []string
	Heatmap       StatsHeatmap
	DemoContent   bool // some counted actions point to demo cards
}

type statsRepository interface {
	LoadStats(ctx context.Context, userID int64) (StatsData, error)
}

type Wrapped struct {
	repository statsRepository
	location   *time.Location
	now        func() time.Time
}

func NewWrapped(repository statsRepository, location *time.Location) *Wrapped {
	return &Wrapped{repository: repository, location: location, now: time.Now}
}

func (w *Wrapped) Stats(ctx context.Context, userID int64, period string) (Stats, error) {
	data, err := w.repository.LoadStats(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	return BuildStats(data, period, w.now(), w.location), nil
}

// StatsRange returns inclusive Moscow dates. The semester boundaries are an assumption until
// the academic calendar is confirmed: autumn from 1 September, spring from 1 February.
func StatsRange(period string, now time.Time, location *time.Location, userSince *time.Time) (time.Time, time.Time) {
	local := now.In(location)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	switch period {
	case "month":
		return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, location), today
	case "all":
		if userSince == nil {
			return today, today
		}
		since := userSince.In(location)
		from := time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, location)
		if from.After(today) {
			from = today
		}
		return from, today
	default:
		year := local.Year()
		switch {
		case local.Month() >= time.September:
			return time.Date(year, time.September, 1, 0, 0, 0, 0, location), today
		case local.Month() == time.January:
			return time.Date(year-1, time.September, 1, 0, 0, 0, 0, location), today
		default:
			return time.Date(year, time.February, 1, 0, 0, 0, 0, location), today
		}
	}
}

var statsKindTitles = map[string]string{
	"course": "Курсы", "hackathon": "Хакатоны", "internship": "Стажировки", "meetup": "Митапы",
}

func BuildStats(data StatsData, period string, now time.Time, location *time.Location) Stats {
	from, to := StatsRange(period, now, location, data.UserSince)
	end := to.AddDate(0, 0, 1)
	local := now.In(location)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	weekday := (int(today.Weekday()) + 6) % 7 // Monday = 0
	heatFrom := today.AddDate(0, 0, -weekday-7*(StatsHeatmapWeeks-1))

	result := Stats{
		Period: period, From: from, To: to,
		ByTopic: []StatsCount{}, ByKind: []StatsCount{}, Interests: data.Interests,
		Heatmap: StatsHeatmap{From: heatFrom, Weeks: StatsHeatmapWeeks, Days: map[string]int{}},
	}
	if result.Interests == nil {
		result.Interests = []string{}
	}

	topics := map[string]map[string]bool{}
	kinds := map[string]map[string]bool{}
	days := map[string]bool{}
	for _, action := range data.Actions {
		at := action.At.In(location)
		day := at.Format(time.DateOnly)
		if !at.Before(heatFrom) && at.Before(end) {
			result.Heatmap.Days[day]++
		}
		if at.Before(from) || !at.Before(end) {
			continue
		}
		switch action.Type {
		case StatsActionRegistration:
			result.Registrations++
		case StatsActionEnrollment:
			result.Courses++
		case StatsActionSave:
			result.Saves++
		}
		days[day] = true
		result.DemoContent = result.DemoContent || action.IsDemo
		// One card counts once per topic and format even with a plan and a registration.
		item := action.Kind + "/" + action.ItemID
		if action.Type == StatsActionEnrollment {
			item = "course/" + action.ItemID
		}
		if action.Topic != nil && *action.Topic != "" {
			if topics[*action.Topic] == nil {
				topics[*action.Topic] = map[string]bool{}
			}
			topics[*action.Topic][item] = true
		}
		if kinds[action.Kind] == nil {
			kinds[action.Kind] = map[string]bool{}
		}
		kinds[action.Kind][item] = true
	}
	result.ActiveDays = len(days)
	result.ByTopic = sortedCounts(topics, func(id string) string { return id })
	result.ByKind = sortedCounts(kinds, func(id string) string {
		if title, ok := statsKindTitles[id]; ok {
			return title
		}
		return id
	})
	if len(result.ByTopic) > 0 {
		top := result.ByTopic[0].ID
		result.TopTopic = &top
	}
	return result
}

func sortedCounts(groups map[string]map[string]bool, title func(string) string) []StatsCount {
	counts := make([]StatsCount, 0, len(groups))
	for id, items := range groups {
		counts = append(counts, StatsCount{ID: id, Title: title(id), Count: len(items)})
	}
	slices.SortFunc(counts, func(a, b StatsCount) int {
		if order := cmp.Compare(b.Count, a.Count); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return counts
}
