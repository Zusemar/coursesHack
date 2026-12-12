package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/sources"
)

type history map[string]observation

type observation struct {
	StartsAt   *time.Time `json:"startsAt,omitempty"`
	EndsAt     *time.Time `json:"endsAt,omitempty"`
	First      time.Time  `json:"firstSeenAt"`
	Last       time.Time  `json:"lastSeenAt"`
	Expires    *time.Time `json:"expiresAt,omitempty"`
	Deadline   *time.Time `json:"deadline,omitempty"`
	DeadlineOn string     `json:"deadlineOn,omitempty"`
	StartsOn   string     `json:"startsOn,omitempty"`
	Reason     string     `json:"reason,omitempty"`
}

func updateHistory(dir, name string, now time.Time, b sources.Batch) (history, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, name+".history.json")
	// Rename is atomic, but a read-modify-write cycle also needs exclusion.
	if err := os.Mkdir(path+".lock", 0700); err != nil {
		return nil, fmt.Errorf("lock history: %w", err)
	}
	defer os.Remove(path + ".lock")
	var state struct {
		Source  string  `json:"source"`
		Records history `json:"records"`
	}
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		state.Source = name
		state.Records = make(history)
	case err != nil:
		return nil, err
	default:
		if err = json.Unmarshal(data, &state); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if state.Source != name || state.Records == nil {
			return nil, fmt.Errorf("invalid history %s", path)
		}
	}
	records := state.Records
	for id, r := range records {
		if id == "" || r.First.IsZero() || r.Last.Before(r.First) || now.Before(r.Last) {
			return nil, fmt.Errorf("invalid history or clock rollback for %s", id)
		}
	}
	for _, job := range b.Internships {
		id := job.ExternalID
		if id == "" {
			continue
		}
		r := records[id]
		if r.First.IsZero() {
			r.First = now
		}
		r.Last = now
		e := job.WithoutZeroDates()
		// A stale listing alone cannot undo a closure. A published program
		// with a verified date can open another intake under the same ID.
		dated := e.Deadline != nil || job.DeadlineOn != ""
		switch r.Reason {
		case "closed", "removed", "archived", "preregistration":
			if job.Status != "published" || !dated {
				records[id] = r
				continue
			}
		case "past_deadline":
			if !dated {
				records[id] = r
				continue
			}
		}
		r.Reason = ""
		if dated {
			r.Deadline, r.DeadlineOn = e.Deadline, job.DeadlineOn
		}
		if e.StartsAt != nil || job.StartsOn != "" {
			r.StartsAt, r.StartsOn = e.StartsAt, job.StartsOn
		}
		if e.EndsAt != nil || e.StartsAt != nil {
			r.EndsAt = e.EndsAt
		}
		r.Expires = nil
		if r.Deadline == nil && r.DeadlineOn == "" && r.StartsAt == nil && r.StartsOn == "" {
			until := r.First.Add(14 * 24 * time.Hour)
			r.Expires = &until
		}
		records[id] = r
	}
	for id, reason := range b.Inactive {
		r := records[id]
		if r.First.IsZero() {
			r.First = now
		}
		r.Last = now
		r.Reason = reason
		records[id] = r
	}
	// Time can advance for unseen IDs. Missing pages never imply a closure.
	for id, r := range records {
		if r.Reason == "" {
			r.Reason = r.expired(now)
			records[id] = r
		}
	}
	return records, writeJSON(path, state)
}

func (r observation) expired(now time.Time) string {
	today := now.Format(time.DateOnly)
	switch {
	case r.Deadline != nil:
		if !r.Deadline.After(now) {
			return "past_deadline"
		}
	case r.DeadlineOn != "":
		if r.DeadlineOn < today {
			return "past_deadline"
		}
	case r.EndsAt != nil && !r.EndsAt.After(now):
		return "past_event"
	case r.StartsAt != nil && r.EndsAt == nil && !r.StartsAt.After(now):
		return "past_event"
	case r.StartsOn != "" && r.StartsOn < today:
		return "past_event"
	case r.Expires != nil && !now.Before(*r.Expires):
		return "ttl_expired"
	}
	return ""
}
