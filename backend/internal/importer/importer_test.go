package importer

import (
	"strings"
	"testing"
	"time"
)

const sampleICS = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Test//EN\r\n" +
	"BEGIN:VEVENT\r\nUID:evt-1@example.org\r\nSUMMARY:Тестовый хакатон\\, онлайн\r\n" +
	"DESCRIPTION:Строка 1\\nСтрока 2 с длинным\r\n  продолжением\r\n" +
	"URL:https://example.org/events/1\r\nLOCATION:Москва\\; корпус Б\r\n" +
	"ORGANIZER;CN=\"Example: Org\":mailto:team@example.org\r\nCATEGORIES:ML,Хакатоны\r\n" +
	"DTSTART;TZID=Europe/Moscow:20261220T180000\r\nDTEND:20261220T170000Z\r\n" +
	"BEGIN:VALARM\r\nACTION:DISPLAY\r\nDESCRIPTION:не должно попасть\r\nEND:VALARM\r\n" +
	"END:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:evt-2\r\nSUMMARY:Целый день\r\nDTSTART;VALUE=DATE:20261225\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:evt-3\r\nSUMMARY:Отменено\r\nSTATUS:CANCELLED\r\nDTSTART:20261221T100000Z\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestParseICS(t *testing.T) {
	moscow, _ := time.LoadLocation("Europe/Moscow")
	events, err := ParseICS(strings.NewReader(sampleICS), moscow)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("cancelled event must be skipped: %d events", len(events))
	}
	e := events[0]
	if e.ExternalID != "evt-1@example.org" || e.Title != "Тестовый хакатон, онлайн" || e.URL != "https://example.org/events/1" ||
		e.Description != "Строка 1\nСтрока 2 с длинным продолжением" || e.Location != "Москва; корпус Б" ||
		e.Organizer != "Example: Org" || strings.Join(e.Tags, "|") != "ML|Хакатоны" {
		t.Fatalf("event: %+v", e)
	}
	if !e.StartsAt.Equal(time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)) || !e.EndsAt.Equal(time.Date(2026, 12, 20, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("times: %v %v", e.StartsAt, e.EndsAt)
	}
	if day := events[1]; !day.StartsAt.Equal(time.Date(2026, 12, 25, 0, 0, 0, 0, moscow)) || day.EndsAt != nil {
		t.Fatalf("all-day event: %+v", day)
	}

	if _, err := ParseICS(strings.NewReader("hello"), moscow); err == nil {
		t.Fatal("non-calendar input must fail")
	}
	bad := strings.Replace(sampleICS, "DTEND:20261220T170000Z", "DTEND:tomorrow", 1)
	if _, err := ParseICS(strings.NewReader(bad), moscow); err == nil {
		t.Fatal("malformed time must fail")
	}
}

func TestParseJSON(t *testing.T) {
	events, err := ParseJSON(strings.NewReader(`{"events":[{"id":"a","title":"Митап","url":"https://example.org/a",
		"kind":"meetup","tags":["go"],"startsAt":"2026-12-20T18:00:00+03:00","deadline":"2026-12-18T23:59:00+03:00"}]}`))
	if err != nil || len(events) != 1 {
		t.Fatal(err, events)
	}
	if e := events[0]; e.ExternalID != "a" || e.Kind != "meetup" || !e.StartsAt.Equal(time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)) ||
		e.Deadline == nil || e.EndsAt != nil {
		t.Fatalf("event: %+v", e)
	}
	if _, err := ParseJSON(strings.NewReader(`{"events":[{"startsAt":"soon"}]}`)); err == nil {
		t.Fatal("bad time must fail")
	}
}

func TestLifecycleEnvelope(t *testing.T) {
	for _, raw := range []string{
		`{"events":[],"lifecycle":{"source":"a","observations":{"job":{}}}}`,
		`{"events":[{"id":"job","kind":"internship"}],"lifecycle":{"source":"a","observations":{"job":{"reason":"closed"}}}}`,
		`{"events":[{"id":"job","kind":"internship"}],"lifecycle":{"source":"a","observations":{}}}`,
		`{"events":[]} trailing`,
		`{"events":null}`, `{"lifecycle":{"source":"a","observations":{"job":{"reason":"closed"}}}}`,
	} {
		if _, err := ParseJSON(strings.NewReader(raw)); err == nil {
			t.Fatal(raw)
		}
	}
}
