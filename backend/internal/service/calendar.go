package service

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type Calendar struct {
	Items     []CalendarItem
	Deadlines []CalendarDeadline
	Next      *Activity
}

type CalendarItem struct {
	ID           string
	ActivityID   string
	Title        string
	Kind         string
	Color        string
	StartsAt     time.Time
	EndsAt       time.Time
	Building     *string
	Room         *string
	PreviousRoom *string
	Mine         bool
	Saved        bool
	External     bool
	Status       *string
}

type CalendarDeadline struct {
	HomeworkID string
	ID         string
	ActivityID string
	Title      string
	Kind       string
	Date       time.Time
	Mine       bool
}

func (s *StudentFeed) Calendar(ctx context.Context, viewerID int64, start, end time.Time) (Calendar, error) {
	now := time.Now()
	records, err := s.loadActivities(ctx, now, viewerID)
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
		visible := mine || (!activity.External && record.VisibleInList(now))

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
			itemStatus := status
			if session.CheckedInAt != nil {
				attended := "attended"
				itemStatus = &attended
			} else if !visible {
				continue
			}
			if session.StartsAt.Before(end) && session.EndsAt.After(start) {
				result.Items = append(result.Items, CalendarItem{
					ID: session.ID, ActivityID: activity.ID, Title: activity.Title, Kind: activity.Kind,
					Color: activity.Color, StartsAt: session.StartsAt, EndsAt: session.EndsAt,
					Building: session.Building, Room: session.Room, PreviousRoom: session.PreviousRoom,
					Mine: mine || session.CheckedInAt != nil, Saved: saved, External: activity.External, Status: itemStatus,
				})
			}
		}
		if date := activity.Deadline; visible && date != nil && !date.Before(start) && date.Before(end) {
			result.Deadlines = append(result.Deadlines, CalendarDeadline{
				ID: activity.ID + "-deadline", ActivityID: activity.ID,
				Title: activity.Title, Kind: activity.Kind, Date: *date, Mine: mine,
			})
		}
	}
	open, err := s.repository.OpenHomework(ctx, viewerID)
	if err != nil {
		return Calendar{}, err
	}
	for _, h := range open {
		if d := h.Deadline; d != nil && !d.Before(start) && d.Before(end) {
			result.Deadlines = append(result.Deadlines, CalendarDeadline{ID: "homework-" + h.ID + "-deadline", HomeworkID: h.ID, Title: h.Title, Kind: "homework", Date: *d, Mine: true})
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

func nextRegisteredActivity(records []ActivityDetail, now time.Time) *Activity {
	var next *Activity
	for _, record := range records {
		a := record.Activity
		if a.Kind == "internship" || a.Viewer.Registration == nil {
			continue
		}
		// A later session of the same activity may still be pending.
		i := slices.IndexFunc(record.Sessions, func(session domain.Session) bool {
			return session.CheckedInAt == nil && session.EndsAt.After(now)
		})
		if i < 0 {
			continue
		}
		a.Session = &record.Sessions[i]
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
