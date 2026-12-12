package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"github.com/Zusemar/coursesHack/event-parser/internal/sources"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, logs io.Writer) error {
	flags := flag.NewFlagSet("parser", flag.ContinueOnError)
	flags.SetOutput(logs)
	name := flags.String("source", "all", "confcal, sobestech, hackrus or all")
	dir := flags.String("output", "", "output directory (required for all; otherwise stdout if omitted)")
	days := flags.Int("days", 90, "event window for ConfCal and Hackrus, in days (1–365)")
	pages := flags.Int("sobes-pages", 2, "Sobes.tech maximum listing pages per grade (1–10)")
	junior := flags.Bool("include-junior", false, "also list pure Junior vacancies on Sobes.tech")
	format := flags.String("format", "all", "all (files), native or import")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *days < 1 || *days > 365 || *pages < 1 || *pages > 10 {
		return errors.New("invalid arguments: see -help")
	}
	if *format != "all" && *format != "native" && *format != "import" {
		return errors.New("format must be all, native or import")
	}
	if *name == "all" && *dir == "" {
		return errors.New("-source all requires -output so source files stay separate")
	}
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return err
	}
	var selected []sources.Source
	switch *name {
	case "all":
		selected = []sources.Source{sources.NewConfCal(moscow), sources.NewSobes(*pages, *junior, logs), sources.NewHackrus(moscow)}
	case "confcal":
		selected = []sources.Source{sources.NewConfCal(moscow)}
	case "sobestech":
		selected = []sources.Source{sources.NewSobes(*pages, *junior, logs)}
	case "hackrus":
		selected = []sources.Source{sources.NewHackrus(moscow)}
	default:
		return fmt.Errorf("unknown source %q", *name)
	}
	if *dir != "" {
		if err := os.MkdirAll(*dir, 0755); err != nil {
			return err
		}
	}
	now := time.Now().In(moscow)
	return collect(ctx, selected, now, now.AddDate(0, 0, *days), *dir, *format, out, logs)
}

type feed struct {
	Events []domain.Event `json:"events"`
}

type report struct {
	Source      string              `json:"source"`
	CollectedAt time.Time           `json:"collectedAt"`
	Limited     bool                `json:"limited"`
	Events      []domain.Event      `json:"events,omitempty"`
	Internships []domain.Internship `json:"internships,omitempty"`
	Skipped     map[string]int      `json:"skipped"`
	Excluded    map[string][]string `json:"excludedFromImport"`
	ImportCount int                 `json:"importCount"`
}

func partition(name string, now time.Time, batch sources.Batch) (report, feed) {
	native := report{
		Source: name, CollectedAt: now, Limited: batch.Limited, Events: slices.Clone(batch.Events),
		Internships: slices.Clone(batch.Internships), Skipped: batch.Skipped, Excluded: make(map[string][]string),
	}
	compatible := feed{Events: make([]domain.Event, 0, len(batch.Events)+len(batch.Internships))}
	add := func(event domain.Event) {
		if reason := domain.ImportRejection(event, now); reason != "" {
			native.Excluded[reason] = append(native.Excluded[reason], event.ExternalID)
			return
		}
		compatible.Events = append(compatible.Events, event)
	}
	for i := range native.Events {
		native.Events[i] = native.Events[i].WithoutZeroDates()
		add(native.Events[i])
	}
	for i := range native.Internships {
		job := &native.Internships[i]
		job.Event = job.Event.WithoutZeroDates()
		add(job.Event)
	}
	native.ImportCount = len(compatible.Events)
	return native, compatible
}

func collect(ctx context.Context, selected []sources.Source, now, until time.Time, dir, format string, out, logs io.Writer) error {
	var failures []error
	for _, source := range selected {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failures, err)...)
		}
		name := source.Name()
		sourceCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		batch, err := source.Fetch(sourceCtx, now, until)
		cancel()
		if err == nil {
			native, compatible := partition(name, now, batch)
			fmt.Fprintf(logs, "%s: events=%d internships=%d import=%d limited=%t skipped=%v\n",
				name, len(batch.Events), len(batch.Internships), native.ImportCount, batch.Limited, batch.Skipped)
			err = export(dir, name, format, native, compatible, out)
		}
		if err != nil {
			failure := fmt.Errorf("%s: %w", name, err)
			fmt.Fprintln(logs, failure)
			failures = append(failures, failure)
		}
	}
	return errors.Join(failures...)
}

func export(dir, name, format string, native report, compatible feed, out io.Writer) error {
	if dir == "" {
		if format == "import" {
			return encode(out, compatible)
		}
		return encode(out, native)
	}
	if format != "native" {
		if err := writeJSON(filepath.Join(dir, name+".json"), compatible); err != nil {
			return err
		}
	}
	if format != "import" {
		return writeJSON(filepath.Join(dir, name+".native.json"), native)
	}
	return nil
}

func writeJSON(path string, value any) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".parser-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := errors.Join(encode(file, value), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func encode(dst io.Writer, value any) error {
	encoder := json.NewEncoder(dst)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}
