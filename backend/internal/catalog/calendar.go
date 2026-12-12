package catalog

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type Calendar struct {
	Items     []CalendarItem
	Deadlines []CalendarDeadline
	Next      *service.Activity
}

type CalendarItem struct {
	ID           string    `json:"id"`
	ActivityID   string    `json:"activityId"`
	Title        string    `json:"title"`
	Kind         string    `json:"kind"`
	Color        string    `json:"color"`
	StartsAt     time.Time `json:"startsAt"`
	EndsAt       time.Time `json:"endsAt"`
	Building     *string   `json:"building"`
	Room         *string   `json:"room"`
	PreviousRoom *string   `json:"previousRoom"`
	Mine         bool      `json:"mine"`
	Saved        bool      `json:"saved"`
	External     bool      `json:"external"`
	Status       *string   `json:"status"`
}

type CalendarDeadline struct {
	ID         string    `json:"id"`
	ActivityID string    `json:"activityId"`
	Href       string    `json:"href"`
	Title      string    `json:"title"`
	Kind       string    `json:"kind"`
	Date       time.Time `json:"date"`
	Mine       bool      `json:"mine"`
}

func (s *Store) Calendar(ctx context.Context, start, end time.Time) (Calendar, error) {
	now := time.Now()
	records, err := readActivities(ctx, s.db, now)
	if err != nil {
		return Calendar{}, err
	}

	result := Calendar{Items: []CalendarItem{}, Deadlines: []CalendarDeadline{}, Next: nextRegisteredActivity(records, now)}
	for _, record := range records {
		activity := record.Activity
		if activity.Kind == "internship" {
			continue
		}

		registered := activity.Viewer.Registration != nil
		saved := activity.Viewer.Saved
		mine := registered || saved
		if !mine && (activity.External || !record.VisibleInList(now)) {
			continue
		}

		var status *string
		switch {
		case registered:
			value := "registered"
			status = &value
		case saved:
			value := "planned"
			status = &value
		}

		for _, session := range record.Sessions {
			if session.StartsAt.Before(end) && session.EndsAt.After(start) {
				result.Items = append(result.Items, CalendarItem{
					ID: session.ID, ActivityID: activity.ID, Title: activity.Title, Kind: activity.Kind,
					Color: activity.Color, StartsAt: session.StartsAt, EndsAt: session.EndsAt,
					Building: session.Building, Room: session.Room, PreviousRoom: session.PreviousRoom,
					Mine: mine, Saved: saved, External: activity.External, Status: status,
				})
			}
		}
		if date := activity.Deadline; date != nil && !date.Before(start) && date.Before(end) {
			result.Deadlines = append(result.Deadlines, CalendarDeadline{
				ID: activity.ID + "-deadline", ActivityID: activity.ID, Href: "#/activity/" + activity.ID,
				Title: activity.Title, Kind: activity.Kind, Date: *date, Mine: mine,
			})
		}
	}
	slices.SortFunc(result.Items, func(a, b CalendarItem) int {
		return compareCalendarTimes(a.StartsAt, a.ID, b.StartsAt, b.ID)
	})
	slices.SortFunc(result.Deadlines, func(a, b CalendarDeadline) int {
		return compareCalendarTimes(a.Date, a.ID, b.Date, b.ID)
	})
	return result, nil
}

func nextRegisteredActivity(records []service.ActivityDetail, now time.Time) *service.Activity {
	var next *service.Activity
	for _, record := range records {
		a := record.Activity
		if a.Kind == "internship" || a.Viewer.Registration == nil || a.Session == nil || !a.Session.EndsAt.After(now) {
			continue
		}
		if next == nil || compareCalendarTimes(a.Session.StartsAt, a.Session.ID, next.Session.StartsAt, next.Session.ID) < 0 {
			next = &a
		}
	}
	return next
}

func compareCalendarTimes(a time.Time, aID string, b time.Time, bID string) int {
	if order := a.Compare(b); order != 0 {
		return order
	}
	return cmp.Compare(aID, bID)
}
