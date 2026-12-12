package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Zusemar/coursesHack/event-parser/internal/sources"
)

func TestReplaySaved(t *testing.T) {
	dir := os.Getenv("PARSER_REPLAY")
	if dir == "" {
		t.Skip("set PARSER_REPLAY to a directory of native snapshots")
	}
	out := t.TempDir()
	for _, name := range []string{"sobestech", "futuretoday", "hackrus"} {
		var r report
		readOutput(t, dir, name+".native.json", &r)
		_, f := partition(name, r.CollectedAt, sources.Batch{Events: r.Events, Internships: r.Internships}, r.History)
		if r.Source != name || len(f.Events) != r.ImportCount {
			t.Fatal(name)
		}
		if err := writeJSON(filepath.Join(out, name+".json"), f); err != nil {
			t.Fatal(err)
		}
		var actual feed
		readOutput(t, out, name+".json", &actual)
		var original feed
		readOutput(t, dir, name+".json", &original)
		if !reflect.DeepEqual(actual.Events, original.Events) {
			t.Fatalf("event payload changed for %s", name)
		}
		if name == "hackrus" && actual.Lifecycle != nil {
			t.Fatal("unexpected lifecycle")
		}
		if name != "hackrus" && (actual.Lifecycle == nil || len(actual.Lifecycle.Observations) < len(actual.Events)) {
			t.Fatal("missing observations")
		}
	}
}
