package service

import (
	"reflect"
	"testing"
	"time"
)

func TestStatsRange(t *testing.T) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	date := func(s string) time.Time {
		value, err := time.ParseInLocation(time.DateOnly, s, moscow)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	// 21:30 UTC on 31 January is already 1 February in Moscow.
	lateJanuary := time.Date(2027, time.January, 31, 21, 30, 0, 0, time.UTC)
	since := time.Date(2026, time.October, 5, 22, 0, 0, 0, time.UTC) // 6 October in Moscow
	for _, tc := range []struct {
		period   string
		now      time.Time
		since    *time.Time
		from, to string
	}{
		{"month", time.Date(2026, time.December, 12, 10, 0, 0, 0, moscow), nil, "2026-12-01", "2026-12-12"},
		{"semester", time.Date(2026, time.December, 12, 10, 0, 0, 0, moscow), nil, "2026-09-01", "2026-12-12"},
		{"semester", time.Date(2027, time.January, 20, 10, 0, 0, 0, moscow), nil, "2026-09-01", "2027-01-20"},
		{"semester", lateJanuary, nil, "2027-02-01", "2027-02-01"},
		{"semester", time.Date(2027, time.May, 3, 10, 0, 0, 0, moscow), nil, "2027-02-01", "2027-05-03"},
		{"all", time.Date(2026, time.December, 12, 10, 0, 0, 0, moscow), &since, "2026-10-06", "2026-12-12"},
		{"all", time.Date(2026, time.December, 12, 10, 0, 0, 0, moscow), nil, "2026-12-12", "2026-12-12"},
	} {
		from, to := StatsRange(tc.period, tc.now, moscow, tc.since)
		if !from.Equal(date(tc.from)) || !to.Equal(date(tc.to)) {
			t.Errorf("%s at %s: got %s..%s, want %s..%s", tc.period, tc.now, from.Format(time.DateOnly), to.Format(time.DateOnly), tc.from, tc.to)
		}
	}
}

func TestBuildStats(t *testing.T) {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 12, 15, 0, 0, 0, moscow) // Saturday
	at := func(day int, hour int) time.Time { return time.Date(2026, time.December, day, hour, 0, 0, 0, moscow) }
	design, go_ := "Дизайн", "Go"
	data := StatsData{
		Interests: []string{"Дизайн"},
		Actions: []StatsAction{
			{Type: StatsActionSave, At: at(2, 10), ItemID: "figma-meetup", Kind: "meetup", Topic: &design, IsDemo: true},
			{Type: StatsActionRegistration, At: at(2, 11), ItemID: "figma-meetup", Kind: "meetup", Topic: &design, IsDemo: true},
			{Type: StatsActionEnrollment, At: at(5, 9), ItemID: "ui", Kind: "course", Topic: &design},
			{Type: StatsActionRegistration, At: at(7, 9), ItemID: "go-hack", Kind: "hackathon", Topic: &go_},
			{Type: StatsActionSave, At: at(7, 20), ItemID: "no-topic", Kind: "internship"},
			// Previous month: outside "month", inside the heatmap.
			{Type: StatsActionSave, At: time.Date(2026, time.November, 30, 12, 0, 0, 0, moscow), ItemID: "old", Kind: "meetup", Topic: &go_},
			// Tomorrow by Moscow time is outside every range.
			{Type: StatsActionSave, At: time.Date(2026, time.December, 12, 21, 30, 0, 0, time.UTC), ItemID: "future", Kind: "meetup"},
		},
	}

	got := BuildStats(data, "month", now, moscow)
	if got.Registrations != 2 || got.Courses != 1 || got.Saves != 2 || got.ActiveDays != 3 {
		t.Fatalf("counters: %+v", got)
	}
	wantTopics := []StatsCount{{ID: "Дизайн", Title: "Дизайн", Count: 2}, {ID: "Go", Title: "Go", Count: 1}}
	if !reflect.DeepEqual(got.ByTopic, wantTopics) || got.TopTopic == nil || *got.TopTopic != "Дизайн" {
		t.Fatalf("topics: %+v, top %v", got.ByTopic, got.TopTopic)
	}
	wantKinds := []StatsCount{
		{ID: "course", Title: "Курсы", Count: 1}, {ID: "hackathon", Title: "Хакатоны", Count: 1},
		{ID: "internship", Title: "Стажировки", Count: 1}, {ID: "meetup", Title: "Митапы", Count: 1},
	}
	if !reflect.DeepEqual(got.ByKind, wantKinds) {
		t.Fatalf("kinds: %+v", got.ByKind)
	}
	if !got.DemoContent {
		t.Fatal("demo cards must be flagged")
	}
	if got.Heatmap.From.Format(time.DateOnly) != "2026-08-31" || got.Heatmap.Weeks != StatsHeatmapWeeks {
		t.Fatalf("heatmap start %s", got.Heatmap.From.Format(time.DateOnly))
	}
	wantDays := map[string]int{"2026-11-30": 1, "2026-12-02": 2, "2026-12-05": 1, "2026-12-07": 2}
	if !reflect.DeepEqual(got.Heatmap.Days, wantDays) {
		t.Fatalf("heatmap days %v", got.Heatmap.Days)
	}

	empty := BuildStats(StatsData{}, "all", now, moscow)
	if empty.Registrations != 0 || empty.TopTopic != nil || empty.ByTopic == nil || empty.ByKind == nil ||
		empty.Interests == nil || empty.Heatmap.Days == nil || empty.DemoContent {
		t.Fatalf("empty stats must have zero values and empty lists: %+v", empty)
	}
}
