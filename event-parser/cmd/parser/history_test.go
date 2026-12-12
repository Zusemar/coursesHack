package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"github.com/Zusemar/coursesHack/event-parser/internal/sources"
)

func TestPersistentHistory(t *testing.T) {
	start := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	state := t.TempDir()
	job := domain.Internship{Event: domain.Event{ExternalID: "a", Title: "Go", URL: "https://example.com/go", Kind: "internship"}}
	full := sources.Batch{Internships: []domain.Internship{job}}
	fetch := func(at time.Time, b sources.Batch, want int) observation {
		t.Helper()
		dir := t.TempDir()
		if err := collect(context.Background(), []sources.Source{stubSource{name: "jobs", batch: b}}, at, at.Add(time.Hour), dir, state, "all", io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		var r report
		readOutput(t, dir, "jobs.native.json", &r)
		var f feed
		readOutput(t, dir, "jobs.json", &f)
		if len(f.Events) != want || !r.History["a"].First.Equal(start) {
			t.Fatalf("unexpected output %+v %+v", f, r)
		}
		return r.History["a"]
	}
	first := fetch(start, full, 1)
	limit := start.Add(14 * 24 * time.Hour)
	if first.Expires == nil || !first.Expires.Equal(limit) {
		t.Fatal(first)
	}
	missing := fetch(start.Add(time.Hour), sources.Batch{Limited: true, Internships: []domain.Internship{}}, 0)
	if !missing.Last.Equal(start) || missing.Reason != "" {
		t.Fatal(missing)
	}
	fetch(limit.Add(-time.Second), full, 1)
	expired := fetch(limit, full, 0)
	if expired.Reason != "ttl_expired" || !expired.Last.Equal(limit) {
		t.Fatal(expired)
	}
	deadline := limit.Add(48 * time.Hour)
	full.Internships[0].Deadline = &deadline
	if r := fetch(limit, full, 1); r.Expires != nil {
		t.Fatal(r)
	}
	future := deadline.Add(24 * time.Hour)
	full.Internships[0].StartsAt = &future
	if r := fetch(deadline, full, 0); r.Reason != "past_deadline" {
		t.Fatal(r)
	}
	full.Internships[0] = job
	fetch(deadline, full, 0)
	fetch(deadline, sources.Batch{Inactive: map[string]string{"a": "closed"}}, 0)
	if r := fetch(future, full, 0); r.Reason != "closed" {
		t.Fatal(r)
	}
}

func TestCalendarDeadlineAndFailures(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	b := sources.Batch{Internships: []domain.Internship{{Event: domain.Event{ExternalID: "p"}, DeadlineOn: "2026-12-31"}}}
	for _, day := range []int{0, 30, 31} {
		r, err := updateHistory(dir, "program", now.AddDate(0, 0, day), b)
		if err != nil || (r["p"].Reason == "past_deadline") != (day == 31) || r["p"].Expires != nil {
			t.Fatal(r, err)
		}
	}
	path := filepath.Join(dir, "program.history.json")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	err = collect(context.Background(), []sources.Source{stubSource{name: "program", batch: b, err: errors.New("offline")}}, now.AddDate(0, 0, 32), now, "", dir, "import", io.Discard, io.Discard)
	after, readErr := os.ReadFile(path)
	if err == nil || readErr != nil || !bytes.Equal(original, after) {
		t.Fatal("failed fetch modified history")
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updateHistory(dir, "program", now, b); err == nil {
		t.Fatal("corrupt history reset")
	}
}

func TestExplicitStatusAndUnseenExpiry(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	job := domain.Internship{Event: domain.Event{ExternalID: "id"}}
	check := func(days int, b sources.Batch, want string) {
		t.Helper()
		r, err := updateHistory(dir, "jobs", now.AddDate(0, 0, days), b)
		if err != nil || r["id"].Reason != want {
			t.Fatal(r, err)
		}
	}
	check(0, sources.Batch{Internships: []domain.Internship{job}}, "")
	check(14, sources.Batch{Limited: true}, "ttl_expired")
	check(15, sources.Batch{Inactive: map[string]string{"id": "preregistration"}}, "preregistration")
	job.Status = "published"
	job.DeadlineOn = "2027-01-31"
	check(16, sources.Batch{Internships: []domain.Internship{job}}, "")
	check(17, sources.Batch{Inactive: map[string]string{"id": "removed"}}, "removed")
	job.Status = "listed_unverified"
	check(18, sources.Batch{Internships: []domain.Internship{job}}, "removed")
}

func TestLifecycleFeed(t *testing.T) {
	now := time.Now()
	records := history{"closed": {Last: now, Reason: "closed"}, "unseen": {Last: now}, "waiting": {Last: now, Reason: "preregistration"}}
	_, f := partition("jobs", now, sources.Batch{Limited: true}, records)
	if f.Lifecycle == nil || len(f.Lifecycle.Observations) != 1 || f.Lifecycle.Observations["closed"].Reason != "closed" || len(f.Events) != 0 {
		t.Fatal(f)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "jobs.history.json.lock"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := updateHistory(dir, "jobs", now, sources.Batch{}); err == nil {
		t.Fatal("concurrent update accepted")
	}
}
