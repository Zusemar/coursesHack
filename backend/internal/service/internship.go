package service

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Observation is optional source evidence. Calendar days are not instants.
type Observation struct {
	LastSeenAt time.Time  `json:"lastSeenAt"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
	DeadlineOn string     `json:"deadlineOn,omitempty"`
	StartsOn   string     `json:"startsOn,omitempty"`
	Reason     string     `json:"reason,omitempty"`
}

const internshipWindow = 14 * 24 * time.Hour

func (e *ExternalEvent) applyObservation(raw RawEvent, now time.Time) error {
	if raw.Observation != nil {
		if raw.ObservationSource != e.Source || e.Kind != "internship" {
			return errors.New("источник или тип наблюдения не совпадает")
		}
		o := *raw.Observation
		if o.LastSeenAt.IsZero() || o.LastSeenAt.After(now) {
			return errors.New("некорректное время наблюдения")
		}
		e.SeenAt = o.LastSeenAt.UTC().Truncate(time.Microsecond)
		if o.Reason != "" {
			if !slices.Contains([]string{"closed", "removed", "archived", "preregistration", "past_deadline", "past_event", "ttl_expired"}, o.Reason) || raw.Title != "" || raw.URL != "" {
				return errors.New("некорректное снятие")
			}
			e.Withdraw = o.Reason
			return nil
		}
		for _, day := range []string{o.DeadlineOn, o.StartsOn} {
			if day != "" {
				if _, err := time.Parse(time.DateOnly, day); err != nil {
					return fmt.Errorf("некорректная календарная дата %q", day)
				}
			}
		}
		if (o.DeadlineOn != "" && e.Deadline != nil) || (o.StartsOn != "" && e.StartsAt != nil) {
			return errors.New("две точности одной даты")
		}
		e.DeadlineOn, e.StartsOn = o.DeadlineOn, o.StartsOn
		if o.ExpiresAt != nil {
			if e.Deadline != nil || e.StartsAt != nil || e.DeadlineOn != "" || e.StartsOn != "" || o.ExpiresAt.After(o.LastSeenAt.Add(internshipWindow)) {
				return errors.New("некорректный технический срок")
			}
			e.VisibleUntil = o.ExpiresAt
		}
	}
	if e.Kind != "internship" {
		return nil
	}
	switch {
	case e.Deadline != nil:
		e.VisibleUntil = e.Deadline
	case e.DeadlineOn != "":
	case e.StartsAt != nil:
		e.VisibleUntil = e.StartsAt
		if e.EndsAt != nil && e.EndsAt.After(*e.StartsAt) {
			e.VisibleUntil = e.EndsAt
		}
	case e.StartsOn != "":
	case e.VisibleUntil == nil:
		if raw.Observation != nil {
			return errors.New("нет срока наблюдения")
		}
		// Legacy file: first successful import starts a single non-renewable window.
		until := now.Add(internshipWindow)
		e.VisibleUntil = &until
	}
	if e.EndsAt != nil && e.StartsAt == nil && e.Deadline == nil && e.DeadlineOn == "" && (e.VisibleUntil == nil || e.EndsAt.Before(*e.VisibleUntil)) {
		e.VisibleUntil = e.EndsAt
	}
	if e.VisibleUntil != nil && !e.VisibleUntil.After(now) {
		return errors.New("срок стажировки истёк")
	}
	day := e.DeadlineOn
	if day == "" && e.Deadline == nil {
		day = e.StartsOn
	}
	if day != "" {
		zone, err := time.LoadLocation("Europe/Moscow")
		if err != nil {
			return err
		}
		if day < now.In(zone).Format(time.DateOnly) {
			return errors.New("календарный срок истёк")
		}
	}
	return nil
}
