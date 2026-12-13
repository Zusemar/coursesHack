// Package importer reads external events from iCalendar and JSON files. It only parses; validation
// and storage belong to service.ExternalImporter.
package importer

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/service"
)

const maxInput = 10 << 20

// ParseJSON reads {"events":[{"id","title","url","kind","description","organizer","location",
// "topic","tags","startsAt","endsAt","deadline"}]} with RFC 3339 times.
// Optional lifecycle observations bind to one source. An explicit withdrawal
// without an event becomes a command, never an empty activity.
func ParseJSON(r io.Reader) ([]service.RawEvent, error) {
	var feed struct {
		Lifecycle *struct {
			Source       string
			Observations map[string]service.Observation
		}

		Events []struct {
			ID          string     `json:"id"`
			Title       string     `json:"title"`
			URL         string     `json:"url"`
			Kind        string     `json:"kind"`
			Description string     `json:"description"`
			Organizer   string     `json:"organizer"`
			Location    string     `json:"location"`
			Topic       string     `json:"topic"`
			Tags        []string   `json:"tags"`
			StartsOn    string     `json:"startsOn"`
			DeadlineOn  string     `json:"deadlineOn"`
			StartsAt    *time.Time `json:"startsAt"`
			EndsAt      *time.Time `json:"endsAt"`
			Deadline    *time.Time `json:"deadline"`
		} `json:"events"`
	}
	data, err := io.ReadAll(io.LimitReader(r, maxInput+1))
	if err != nil || len(data) > maxInput {
		return nil, errors.New("invalid or oversized JSON feed")
	}
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("read JSON feed: %w", err)
	}
	if feed.Events == nil {
		return nil, errors.New("JSON feed requires an events array")
	}
	events := make([]service.RawEvent, len(feed.Events))
	for i, e := range feed.Events {
		events[i] = service.RawEvent{
			ExternalID: e.ID, Title: e.Title, URL: e.URL, Kind: e.Kind, Description: e.Description,
			Organizer: e.Organizer, Location: e.Location, Topic: e.Topic, Tags: e.Tags,
			StartsOn: e.StartsOn, DeadlineOn: e.DeadlineOn, StartsAt: e.StartsAt, EndsAt: e.EndsAt, Deadline: e.Deadline,
		}
	}
	if l := feed.Lifecycle; l != nil {
		if l.Source == "" || l.Observations == nil {
			return nil, errors.New("invalid lifecycle")
		}
		for i := range events {
			id := strings.TrimSpace(events[i].ExternalID)
			o, ok := l.Observations[id]
			if !ok && events[i].Kind != "" && events[i].Kind != "internship" {
				continue
			}
			if !ok || o.Reason != "" {
				return nil, fmt.Errorf("missing or conflicting observation for %q", id)
			}
			events[i].Observation, events[i].ObservationSource = &o, l.Source
			delete(l.Observations, id)
		}
		var ids []string
		for id, o := range l.Observations {
			if o.Reason == "" || id != strings.TrimSpace(id) || id == "" {
				return nil, fmt.Errorf("orphan observation %q", id)
			}
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			o := l.Observations[id]
			events = append(events, service.RawEvent{ExternalID: id, Kind: "internship", Observation: &o, ObservationSource: l.Source})
		}
	}
	return events, nil
}

// ParseICS reads VEVENT components of an iCalendar file (RFC 5545). Times without a zone are read
// in defaultZone. Cancelled events are skipped. Recurrence rules are not expanded.
func ParseICS(r io.Reader, defaultZone *time.Location) ([]service.RawEvent, error) {
	scanner := bufio.NewScanner(io.LimitReader(r, maxInput))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && len(lines) > 0 {
			lines[len(lines)-1] += line[1:]
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read iCalendar: %w", err)
	}
	if len(lines) == 0 || !strings.EqualFold(strings.TrimSpace(lines[0]), "BEGIN:VCALENDAR") {
		return nil, errors.New("read iCalendar: not a VCALENDAR file")
	}

	var events []service.RawEvent
	var current *service.RawEvent
	depth, cancelled := 0, false
	for _, line := range lines {
		name, params, value, ok := splitProperty(line)
		if !ok {
			continue
		}
		switch {
		case name == "BEGIN" && strings.EqualFold(value, "VEVENT"):
			current, depth, cancelled = &service.RawEvent{}, 0, false
			continue
		case name == "END" && strings.EqualFold(value, "VEVENT") && current != nil:
			if !cancelled {
				events = append(events, *current)
			}
			current = nil
			continue
		case current == nil:
			continue
		case name == "BEGIN": // nested VALARM and similar
			depth++
			continue
		case name == "END":
			depth--
			continue
		case depth > 0:
			continue
		}
		switch name {
		case "UID":
			current.ExternalID = value
		case "SUMMARY":
			current.Title = unescapeText(value)
		case "DESCRIPTION":
			current.Description = unescapeText(value)
		case "URL":
			current.URL = value
		case "LOCATION":
			current.Location = unescapeText(value)
		case "ORGANIZER":
			current.Organizer = unescapeText(params["CN"])
		case "CATEGORIES":
			for _, tag := range strings.Split(value, ",") {
				current.Tags = append(current.Tags, unescapeText(tag))
			}
		case "STATUS":
			cancelled = strings.EqualFold(value, "CANCELLED")
		case "DTSTART", "DTEND":
			at, err := parseICSTime(value, params, defaultZone)
			if err != nil {
				return nil, fmt.Errorf("read iCalendar event %q: %s: %w", current.ExternalID, name, err)
			}
			if name == "DTSTART" {
				current.StartsAt = &at
			} else {
				current.EndsAt = &at
			}
		}
	}
	return events, nil
}

// splitProperty parses NAME;PARAM=VALUE;PARAM="QUOTED":VALUE.
func splitProperty(line string) (string, map[string]string, string, bool) {
	inQuotes := false
	for i, r := range line {
		switch {
		case r == '"':
			inQuotes = !inQuotes
		case r == ':' && !inQuotes:
			head := strings.Split(line[:i], ";")
			params := map[string]string{}
			for _, p := range head[1:] {
				if key, val, ok := strings.Cut(p, "="); ok {
					params[strings.ToUpper(key)] = strings.Trim(val, `"`)
				}
			}
			return strings.ToUpper(head[0]), params, line[i+1:], true
		}
	}
	return "", nil, "", false
}

func parseICSTime(value string, params map[string]string, defaultZone *time.Location) (time.Time, error) {
	zone := defaultZone
	if tzid := params["TZID"]; tzid != "" {
		if loaded, err := time.LoadLocation(tzid); err == nil {
			zone = loaded
		}
	}
	switch {
	case strings.EqualFold(params["VALUE"], "DATE") || len(value) == 8:
		return time.ParseInLocation("20060102", value, zone)
	case strings.HasSuffix(value, "Z"):
		return time.Parse("20060102T150405Z", value)
	default:
		return time.ParseInLocation("20060102T150405", value, zone)
	}
}

func unescapeText(s string) string {
	return strings.NewReplacer(`\n`, "\n", `\N`, "\n", `\,`, ",", `\;`, ";", `\\`, `\`).Replace(s)
}
