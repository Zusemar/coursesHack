package service

import (
	"slices"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

var recNow = time.Unix(1797000000, 0).UTC()

// recCard is an upcoming card that starts in startsIn and has no deadline.
func recCard(id, topic string, startsIn time.Duration, tags ...string) ActivityDetail {
	var topicPtr *string
	if topic != "" {
		topicPtr = &topic
	}
	start := recNow.Add(startsIn)
	return ActivityDetail{Activity: Activity{
		Activity: domain.Activity{ID: id, Title: id, Topic: topicPtr, Tags: tags},
		Session:  &domain.Session{StartsAt: start, EndsAt: start.Add(time.Hour)},
	}}
}

func requireRecs(t *testing.T, got []Recommendation, want ...string) {
	t.Helper()
	ids := make([]string, len(got))
	for i, rec := range got {
		ids[i] = rec.Activity.ID
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("recommendations = %v, want %v", ids, want)
	}
}

func TestRecommendationsScoreAndTieBreak(t *testing.T) {
	deadline := recNow.Add(2 * time.Hour)
	makeActivity := func(id string, startsIn time.Duration) ActivityDetail {
		card := recCard(id, "", startsIn, "Go", "go")
		card.Activity.Deadline = &deadline
		return card
	}
	registered := makeActivity("registered", time.Hour)
	registered.Viewer.Registration = &domain.ActivityRegistration{ID: "registration"}
	records := []ActivityDetail{
		makeActivity("b", time.Hour), makeActivity("a", time.Hour), makeActivity("hidden", time.Hour),
		makeActivity("past", -2*time.Hour), registered,
	}
	data := RecommendationData{Interests: []Interest{{Label: "Go"}}, Hidden: []string{"hidden"}}
	got := recommend(records, data, recNow, 10)
	requireRecs(t, got, "a", "b")
	for _, recommendation := range got {
		types := recommendation.Reasons
		if recommendation.Score != 4.8 || len(types) != 3 ||
			types[0].Type != "interest" || types[1].Type != "deadline" || types[2].Type != "soon" {
			t.Fatalf("unexpected score or reasons: %+v", recommendation)
		}
	}
}

func TestRecommendationsInterestDictionary(t *testing.T) {
	ml := Interest{Label: "ML", Tags: []InterestTag{{"ml", 1}, {"python", 0.6}}}
	backend := Interest{Label: "Backend", Tags: []InterestTag{{"backend", 1}, {"go", 0.8}}}
	goInterest := Interest{Label: "Go", Tags: []InterestTag{{"golang", 1}}}
	records := []ActivityDetail{
		recCard("python", "", 10*24*time.Hour, "Python"),
		recCard("ml", "", 10*24*time.Hour, "ML"),
		recCard("go-backend", "", 10*24*time.Hour, "golang", "backend"),
		recCard("go-only", "", 10*24*time.Hour, "go"),
	}
	data := RecommendationData{Interests: []Interest{ml, backend, goInterest}}
	got := recommend(records, data, recNow, 10)
	requireRecs(t, got, "go-backend", "go-only", "ml", "python")

	want := map[string]struct {
		score float64
		text  string
	}{
		// Two interests: the first counts in full, the second at half weight.
		"go-backend": {4.5, "Вы выбрали интерес «Backend»"},
		// The label matches itself, the dictionary adds a related interest.
		"go-only": {4.2, "Вы выбрали интерес «Go»"},
		"ml":      {3, "Вы выбрали интерес «ML»"},
		"python":  {1.8, "Близко к интересу «ML»"},
	}
	for _, rec := range got {
		w := want[rec.Activity.ID]
		if rec.Score != w.score || rec.Reasons[0].Type != "interest" || rec.Reasons[0].Text != w.text {
			t.Fatalf("%s: score %v, reasons %+v, want %v %q", rec.Activity.ID, rec.Score, rec.Reasons, w.score, w.text)
		}
	}
}

func TestRecommendationsHistory(t *testing.T) {
	topic := "Backend"
	history := []HistoryItem{
		{Type: "registration", ID: "go-past", At: recNow.Add(-time.Hour), Title: "Go-митап", Tags: []string{"go"}},
		{Type: "save", ID: "saved", At: recNow.Add(-HistoryHalfLife), Title: "Сохранённое", Topic: &topic},
		{Type: "enrollment", ID: "no-tags", At: recNow, Title: "Без тегов"},
	}
	records := []ActivityDetail{
		recCard("go-next", "", 10*24*time.Hour, "go"),
		recCard("saved", "Backend", 10*24*time.Hour),
		recCard("backend", "backend", 10*24*time.Hour),
		recCard("design", "", 10*24*time.Hour, "дизайн"),
	}
	got := recommend(records, RecommendationData{History: history}, recNow, 10)
	// A saved card is not recommended because of itself, so it gets only the explore reason.
	requireRecs(t, got, "go-next", "backend", "design", "saved")
	if r := got[0].Reasons[0]; r.Type != "history" || r.Weight != 1.5 || r.Text != "Вы записывались на «Go-митап»" {
		t.Fatalf("registration reason: %+v", got[0].Reasons)
	}
	// A save made one half-life ago weighs half of 0.75.
	if r := got[1].Reasons[0]; r.Type != "history" || r.Weight != 0.38 || r.Text != "Похоже на сохранённое «Сохранённое»" {
		t.Fatalf("decayed save reason: %+v", got[1].Reasons)
	}
	if r := got[2].Reasons[0]; r.Type != "explore" || r.Text != "Новое направление для вас" {
		t.Fatalf("explore reason: %+v", got[2].Reasons)
	}

	many := make([]HistoryItem, 5)
	for i := range many {
		many[i] = HistoryItem{Type: "registration", ID: string(rune('a' + i)), At: recNow, Title: "Go", Tags: []string{"go"}}
	}
	got = recommend(records[:1], RecommendationData{History: many}, recNow, 10)
	if got[0].Score != HistoryCap {
		t.Fatalf("history boost is not capped: %+v", got[0])
	}
}

func TestRecommendationsHiddenTopicAndPopularity(t *testing.T) {
	records := []ActivityDetail{
		recCard("design-a", "Дизайн", 10*24*time.Hour, "дизайн"),
		recCard("design-hidden", "Дизайн", 10*24*time.Hour, "дизайн"),
		recCard("crowd", "", 10*24*time.Hour),
		recCard("quiet", "", 10*24*time.Hour),
	}
	data := RecommendationData{
		Interests:    []Interest{{Label: "Дизайн"}},
		Hidden:       []string{"design-hidden"},
		HiddenTopics: []string{"Дизайн"},
		Popularity:   map[string]int{"crowd": 6, "quiet": 3},
	}
	got := recommend(records, data, recNow, 10)
	requireRecs(t, got, "design-a", "crowd", "quiet")
	if got[0].Score != 1.5 {
		t.Fatalf("hidden topic penalty: %+v", got[0])
	}
	if r := got[1].Reasons[0]; got[1].Score != 0.5 || r.Type != "popular" || r.Text != "Популярно у участников ITAM" {
		t.Fatalf("popular card: %+v", got[1])
	}
	// Below the threshold popularity only lifts the score: 0.5 * 3/6 plus the explore reason.
	if got[2].Score != 0.35 || got[2].Reasons[0].Type != "explore" {
		t.Fatalf("quiet card: %+v", got[2])
	}
}

func TestRecommendationsDiversityFallbackAndExplore(t *testing.T) {
	data := RecommendationData{Interests: []Interest{{Label: "Go"}}}
	records := []ActivityDetail{
		recCard("go-1", "Go", 1*24*time.Hour, "go"),
		recCard("go-2", "Go", 2*24*time.Hour, "go"),
		recCard("go-3", "Go", 3*24*time.Hour, "go"),
		recCard("go-later", "", 9*24*time.Hour, "go"),
		recCard("other", "", 2*24*time.Hour, "дизайн"),
	}
	// A third card of one topic waits behind the other relevant cards; the rest fill the selection.
	requireRecs(t, recommend(records, data, recNow, 10), "go-1", "go-2", "go-later", "go-3", "other")
	// When relevant cards fill the selection, the last slot shows a new direction.
	requireRecs(t, recommend(records, data, recNow, 4), "go-1", "go-2", "go-later", "other")
	// Small selections keep only the best matches.
	requireRecs(t, recommend(records, data, recNow, 3), "go-1", "go-2", "go-later")

	noMatch := RecommendationData{Interests: []Interest{{Label: "ML"}}}
	got := recommend(records, noMatch, recNow, 2)
	requireRecs(t, got, "go-1", "go-2")
	if got[0].Reasons[0].Type != "soon" {
		t.Fatalf("fallback reason: %+v", got[0].Reasons)
	}
	if got := recommend(nil, noMatch, recNow, 6); got == nil || len(got) != 0 {
		t.Fatalf("empty catalog: %#v", got)
	}
}
