package httpapi

import (
	"encoding/json"
	"testing"
)

func TestMentorDirectory(t *testing.T) {
	router := NewRouter(nil, nil, nil, nil, nil, nil)
	get := func(path string, dst any) {
		t.Helper()
		r := profileRequest(router, "GET", "/api/mentors"+path, "", "")
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), dst) != nil {
			t.Fatalf("%s: %d %s", path, r.Code, r.Body.String())
		}
	}
	var program struct {
		IsDemo     bool
		Directions []string
	}
	get("/program", &program)
	if !program.IsDemo || len(program.Directions) == 0 {
		t.Fatal("missing demo flag or directions")
	}
	var cards []mentorCard
	get("", &cards)
	if len(cards) != 5 {
		t.Fatal(len(cards))
	}
	for _, c := range cards {
		var detail mentorCard
		get("/"+c.ID, &detail)
		if !detail.IsDemo || detail.Name != c.Name || len(detail.Topics) == 0 {
			t.Fatal(detail)
		}
	}
	get("?direction=Backend&q=go", &cards)
	if len(cards) != 1 || cards[0].ID != "ilya" {
		t.Fatal(cards)
	}
	get("?direction=unknown", &cards)
	if cards == nil || len(cards) > 0 {
		t.Fatal(cards)
	}
	requireAPIError(t, profileRequest(router, "GET", "/api/mentors/unknown", "", ""), 404, "NOT_FOUND")
}
