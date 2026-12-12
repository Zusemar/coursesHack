package service

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
)

// Recommendation weights. The selection is a transparent rule, not a trained model:
// every point of the score comes with a reason the student can read.
const (
	// InterestWeight is given for the best match of one onboarding interest.
	InterestWeight = 3.0
	// ExtraInterestFactor scales the second and further matched interests.
	ExtraInterestFactor = 0.5
	// HistoryCap limits the boost from past registrations, enrollments and saves.
	HistoryCap = 2.0
	// HistoryHalfLife halves the weight of a past action.
	HistoryHalfLife = 60 * 24 * time.Hour
	// HiddenTopicPenalty is subtracted per hidden card with the same topic.
	HiddenTopicPenalty = 1.5
	// PopularityWeight is the bonus of the most registered card.
	PopularityWeight = 0.5
	// PopularThreshold is the number of registrations that earns the «popular» reason.
	PopularThreshold = 5
	// MaxPerTopic limits cards of one topic before the others had their turn.
	MaxPerTopic = 2
	// ExploreMinLimit is the smallest selection that reserves a slot for a new direction.
	ExploreMinLimit = 4

	deadlineWeight = 1.2
	soonWeight     = 0.6
	genericWeight  = 0.1
	upcomingWindow = 7 * 24 * time.Hour
)

var historyWeights = map[string]float64{"registration": 1.5, "enrollment": 1.5, "save": 0.75}

type Recommendation struct {
	Activity Activity
	Score    float64
	Reasons  []RecommendationReason
}

type RecommendationReason struct {
	Type   string
	Weight float64
	Text   string
}

func (s *StudentFeed) Recommendations(ctx context.Context, viewerID int64, limit int) ([]Recommendation, error) {
	now := time.Now()
	data, err := s.repository.LoadRecommendationData(ctx, now, viewerID)
	if err != nil {
		return nil, err
	}
	return recommend(prepareFeedActivities(data.Activities, now), data, now, limit), nil
}

type interestMatch struct {
	label  string
	weight float64
}

type weightedHistory struct {
	item   HistoryItem
	weight float64
	tags   map[string]struct{}
}

// recommend ranks the cards available to the student.
//
// Relevant cards match an onboarding interest through the interest dictionary or
// resemble a past action. They come first, with at most MaxPerTopic cards per topic
// ahead of the rest. The remaining cards fill the selection by urgency and
// popularity, so it is empty only when the catalog has nothing to offer. When the
// relevant cards fill the whole selection, its last slot goes to the best other card.
func recommend(records []ActivityDetail, data RecommendationData, now time.Time, limit int) []Recommendation {
	hidden := make(map[string]bool, len(data.Hidden))
	for _, id := range data.Hidden {
		hidden[id] = true
	}
	penalties := map[string]float64{}
	for _, topic := range data.HiddenTopics {
		penalties[normalizeTag(topic)] += HiddenTopicPenalty
	}
	history := weighHistory(data.History, now)
	personal := len(data.Interests) > 0 || len(history) > 0
	maxPopularity := 0
	for _, count := range data.Popularity {
		maxPopularity = max(maxPopularity, count)
	}

	var relevant, others []Recommendation
	soon := now.Add(upcomingWindow)
	for _, record := range records {
		a := record.Activity
		if !record.VisibleInList(now) || hidden[a.ID] || a.Viewer.Registration != nil ||
			(a.Deadline != nil && !a.Deadline.After(now)) || (a.Session == nil && a.Deadline == nil) {
			continue
		}

		rec := Recommendation{Activity: a}
		tags := ActivityTags(a.Activity)
		for i, match := range matchInterests(data.Interests, tags) {
			weight := InterestWeight * match.weight
			text := fmt.Sprintf("Вы выбрали интерес «%s»", match.label)
			if i > 0 {
				weight *= ExtraInterestFactor
			}
			if match.weight < 1 {
				text = fmt.Sprintf("Близко к интересу «%s»", match.label)
			}
			rec.Reasons = append(rec.Reasons, RecommendationReason{"interest", round(weight), text})
		}
		if weight, source := matchHistory(history, a.ID, tags); weight > 0 {
			rec.Reasons = append(rec.Reasons, RecommendationReason{"history", round(weight), historyText(source)})
		}
		isRelevant := len(rec.Reasons) > 0

		if a.Deadline != nil && !a.Deadline.After(soon) {
			rec.Reasons = append(rec.Reasons, RecommendationReason{"deadline", deadlineWeight, "Скоро закончится приём заявок"})
		}
		if a.Session != nil && !a.Session.StartsAt.Before(now) && !a.Session.StartsAt.After(soon) {
			rec.Reasons = append(rec.Reasons, RecommendationReason{"soon", soonWeight, "Начнётся в ближайшие семь дней"})
		}
		popularity := 0.0
		if count := data.Popularity[a.ID]; count > 0 {
			popularity = round(PopularityWeight * float64(count) / float64(maxPopularity))
			if count >= PopularThreshold {
				rec.Reasons = append(rec.Reasons, RecommendationReason{"popular", popularity, "Популярно у участников ITAM"})
				popularity = 0
			}
		}
		if len(rec.Reasons) == 0 {
			rec.Reasons = append(rec.Reasons, genericReason(a, now, personal))
		}

		score := popularity - penalties[normalizeTag(value(a.Topic))]
		for _, reason := range rec.Reasons {
			score += reason.Weight
		}
		rec.Score = round(score)
		if rec.Score <= 0 {
			continue
		}
		slices.SortStableFunc(rec.Reasons, func(x, y RecommendationReason) int { return cmp.Compare(y.Weight, x.Weight) })
		if isRelevant {
			relevant = append(relevant, rec)
		} else {
			others = append(others, rec)
		}
	}
	byScore := func(x, y Recommendation) int {
		if order := cmp.Compare(y.Score, x.Score); order != 0 {
			return order
		}
		return CompareActivities(x.Activity, y.Activity)
	}
	slices.SortFunc(relevant, byScore)
	slices.SortFunc(others, byScore)

	result := append(diversify(relevant), others...)
	if personal && limit >= ExploreMinLimit && len(relevant) >= limit && len(others) > 0 {
		result[limit-1] = others[0]
	}
	return result[:min(limit, len(result))]
}

// matchInterests returns the best dictionary match of every interest found in the
// card's tags, strongest first. The interest's own label always counts as a tag.
func matchInterests(interests []Interest, tags map[string]struct{}) []interestMatch {
	var matches []interestMatch
	for _, interest := range interests {
		best := 0.0
		if _, ok := tags[normalizeTag(interest.Label)]; ok {
			best = 1
		}
		for _, tag := range interest.Tags {
			if _, ok := tags[normalizeTag(tag.Tag)]; ok {
				best = max(best, tag.Weight)
			}
		}
		if best > 0 {
			matches = append(matches, interestMatch{interest.Label, best})
		}
	}
	slices.SortStableFunc(matches, func(x, y interestMatch) int { return cmp.Compare(y.weight, x.weight) })
	return matches
}

// weighHistory gives each past action a weight that halves every HistoryHalfLife.
func weighHistory(items []HistoryItem, now time.Time) []weightedHistory {
	result := make([]weightedHistory, 0, len(items))
	for _, item := range items {
		base := historyWeights[item.Type]
		if base == 0 {
			continue
		}
		tags := map[string]struct{}{}
		for _, raw := range append(slices.Clone(item.Tags), value(item.Topic)) {
			if tag := normalizeTag(raw); tag != "" {
				tags[tag] = struct{}{}
			}
		}
		if len(tags) == 0 {
			continue
		}
		age := max(now.Sub(item.At), 0)
		weight := base * math.Pow(0.5, float64(age)/float64(HistoryHalfLife))
		result = append(result, weightedHistory{item, weight, tags})
	}
	return result
}

// matchHistory sums the weights of past actions that share a tag with the card,
// except actions about the card itself, and names the strongest of them.
func matchHistory(history []weightedHistory, id string, tags map[string]struct{}) (float64, HistoryItem) {
	var total, best float64
	var source HistoryItem
	for _, past := range history {
		if past.item.ID == id || !sharesTag(past.tags, tags) {
			continue
		}
		total += past.weight
		if past.weight > best {
			best, source = past.weight, past.item
		}
	}
	return min(total, HistoryCap), source
}

func sharesTag(a, b map[string]struct{}) bool {
	for _, tag := range slices.Sorted(maps.Keys(a)) {
		if _, ok := b[tag]; ok {
			return true
		}
	}
	return false
}

func historyText(item HistoryItem) string {
	switch item.Type {
	case "enrollment":
		return fmt.Sprintf("Вы записаны на курс «%s»", item.Title)
	case "save":
		return fmt.Sprintf("Похоже на сохранённое «%s»", item.Title)
	default:
		return fmt.Sprintf("Вы записывались на «%s»", item.Title)
	}
}

func genericReason(a Activity, now time.Time, personal bool) RecommendationReason {
	switch {
	case personal:
		return RecommendationReason{"explore", genericWeight, "Новое направление для вас"}
	case a.Session == nil:
		return RecommendationReason{"deadline", genericWeight, "Открыт приём заявок"}
	case a.Session.StartsAt.Before(now):
		return RecommendationReason{"soon", genericWeight, "Занятие уже идёт"}
	default:
		return RecommendationReason{"soon", genericWeight, "Предстоящее занятие"}
	}
}

// diversify keeps the order but moves a card behind the others once its topic
// already has MaxPerTopic cards ahead of it. Cards without a topic are never moved.
func diversify(recs []Recommendation) []Recommendation {
	counts := map[string]int{}
	result := make([]Recommendation, 0, len(recs))
	var deferred []Recommendation
	for _, rec := range recs {
		topic := normalizeTag(value(rec.Activity.Topic))
		if topic != "" && counts[topic] >= MaxPerTopic {
			deferred = append(deferred, rec)
			continue
		}
		counts[topic]++
		result = append(result, rec)
	}
	return append(result, deferred...)
}

func normalizeTag(raw string) string {
	return strings.TrimSpace(NormalizeSearch(raw))
}

func round(x float64) float64 {
	return math.Round(x*100) / 100
}
