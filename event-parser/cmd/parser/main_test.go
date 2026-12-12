package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"github.com/Zusemar/coursesHack/event-parser/internal/sources"
)

type stubSource struct {
	name  string
	batch sources.Batch
	err   error
}

func (s stubSource) Name() string { return s.name }

func (s stubSource) Fetch(context.Context, time.Time, time.Time) (sources.Batch, error) {
	return s.batch, s.err
}

func TestCollectExportsAfterFailureAndPreservesUndatedInternship(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	deadline := now.Add(48 * time.Hour)
	past := now.Add(-time.Hour)
	job := domain.Internship{
		Event: domain.Event{
			ExternalID: "undated", Title: "Go Intern", URL: "https://example.com/1", Kind: "internship",
			Description: "Описание стажировки", Organizer: "Example", Location: "Россия",
			Topic: "Backend", Tags: []string{"Go"},
		},
		Source: "sobestech", Aggregator: "https://sobes.tech/vacancies/id", EmployerURL: "https://example.com/1",
		Grade: "Intern", WorkFormat: "Удалёнка", Salary: "30 000 ₽", PublishedAt: &now,
		StartsOn: "2027-01-20", DeadlineOn: "2027-01-19", Status: "listed_unverified",
	}
	eligible := job
	eligible.ExternalID = "eligible"
	eligible.Deadline = &deadline
	expired := job
	expired.ExternalID = "expired"
	expired.Deadline = &past
	jobs := []domain.Internship{job, eligible, expired}
	list := []sources.Source{
		stubSource{name: "confcal", err: errors.New("unavailable")},
		stubSource{name: "sobestech", batch: sources.Batch{Internships: jobs}},
	}
	var out, logs bytes.Buffer
	if err := collect(context.Background(), list, now, deadline, dir, t.TempDir(), "all", &out, &logs); err == nil {
		t.Fatal("source failure was lost")
	}
	var native report
	readOutput(t, dir, "sobestech.native.json", &native)
	if !reflect.DeepEqual(native.Excluded, map[string][]string{"past_deadline": {"expired"}}) || native.ImportCount != 2 {
		t.Fatalf("native = %#v", native)
	}
	expectedNative, err := json.Marshal(jobs)
	if err != nil {
		t.Fatal(err)
	}
	actualNative, err := json.Marshal(native.Internships)
	if err != nil || !bytes.Equal(actualNative, expectedNative) {
		t.Fatalf("native internships changed: %s (%v)", actualNative, err)
	}

	var compatible feed
	readOutput(t, dir, "sobestech.json", &compatible)
	if !reflect.DeepEqual(compatible.Events, []domain.Event{job.Event, eligible.Event}) {
		t.Fatalf("compatible = %#v", compatible)
	}
	var root struct{ Events []map[string]json.RawMessage }
	readOutput(t, dir, "sobestech.json", &root)
	if compatible.Lifecycle == nil || compatible.Lifecycle.Source != "sobestech" || len(root.Events) != 2 {
		t.Fatalf("unexpected root shape: %#v", root)
	}
	undated := root.Events[0]
	if len(undated) != 9 {
		t.Fatalf("unexpected event fields: %#v", undated)
	}
	for _, key := range []string{"startsAt", "endsAt", "deadline"} {
		if _, exists := undated[key]; exists {
			t.Errorf("%s present, want omitted", key)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "confcal.json")); !os.IsNotExist(err) {
		t.Fatalf("failed source unexpectedly exported: %v", err)
	}
}

func readOutput(t *testing.T, dir, name string, value any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		t.Fatal(err)
	}
}

func TestExportOmitsZeroEventDates(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	zero := time.Time{}
	start := now.Add(time.Hour)
	job := domain.Internship{Event: domain.Event{
		ExternalID: "undated", Title: "Intern", URL: "https://example.org/internship", Kind: "internship",
		StartsAt: &zero, EndsAt: &zero, Deadline: &zero,
	}}
	hack := domain.Event{ExternalID: "dated", Title: "Hackathon", URL: "https://example.org/hackathon",
		Kind: "hackathon", StartsAt: &start, EndsAt: &zero, Deadline: &zero}
	native, feed := partition("local", now, sources.Batch{Internships: []domain.Internship{job}, Events: []domain.Event{hack}}, nil)
	for _, payload := range []any{native, feed} {
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Count(data, []byte(`"startsAt"`)) != 1 || bytes.Contains(data, []byte(`"endsAt"`)) ||
			bytes.Contains(data, []byte(`"deadline"`)) || bytes.Contains(data, []byte("0001-01-01")) {
			t.Fatalf("unexpected dates in %s", data)
		}
	}
}
