package httpapi

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
)

//go:embed mentors.json
var mentorData []byte

type mentorLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type mentorCard struct {
	Photo      string       `json:"photo"`
	About      string       `json:"about"`
	Audience   string       `json:"audience"`
	Links      []mentorLink `json:"links"`
	Accepting  bool         `json:"accepting"`
	Source     string       `json:"source"`
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Role       string       `json:"role"`
	Badge      string       `json:"badge"`
	Experience string       `json:"experience"`
	Directions []string     `json:"directions"`
	Topics     []string     `json:"topics"`
	Format     string       `json:"format,omitempty"`
	Color      string       `json:"color,omitempty"`
	IsDemo     bool         `json:"isDemo"`
}

// MentorDirectory is the embedded mentor program: directions, request goals and mentor cards.
type MentorDirectory struct {
	Program json.RawMessage `json:"program"`
	Mentors []mentorCard    `json:"mentors"`
	goals   []string
}

// Mentors parses the embedded directory; it panics if the embedded JSON is broken.
func Mentors() *MentorDirectory {
	var directory MentorDirectory
	var program struct {
		Goals []string `json:"goals"`
	}
	if err := json.Unmarshal(mentorData, &directory); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(directory.Program, &program); err != nil {
		panic(err)
	}
	directory.goals = program.Goals
	return &directory
}

// MentorName returns the name of a mentor from the directory.
func (d *MentorDirectory) MentorName(id string) (string, bool) {
	for _, m := range d.Mentors {
		if m.ID == id {
			return m.Name, true
		}
	}
	return "", false
}

func (d *MentorDirectory) Accepting(id string) bool {
	return slices.ContainsFunc(d.Mentors, func(m mentorCard) bool { return m.ID == id && m.Accepting })
}

// Goals lists what a student can ask a mentor for.
func (d *MentorDirectory) Goals() []string { return d.goals }

func mountMentors(public chi.Router) {
	directory := Mentors()
	public.Get("/api/mentors/program", func(w http.ResponseWriter, r *http.Request) {
		writeAPIJSON(w, http.StatusOK, directory.Program)
	})
	public.Get("/api/mentors", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		direction := strings.TrimSpace(q.Get("direction"))
		words := strings.Fields(strings.ToLower(q.Get("q")))
		result := []mentorCard{}
		for _, m := range directory.Mentors {
			if direction != "" && !slices.Contains(m.Directions, direction) {
				continue
			}
			text := strings.ToLower(strings.Join([]string{m.Name, m.Role, m.About, m.Audience, m.Experience, strings.Join(m.Directions, " "), strings.Join(m.Topics, " ")}, " "))
			if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) }) {
				result = append(result, m)
			}
		}
		writeAPIJSON(w, http.StatusOK, result)
	})
	public.Get("/api/mentors/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, m := range directory.Mentors {
			if m.ID == chi.URLParam(r, "id") {
				writeAPIJSON(w, http.StatusOK, m)
				return
			}
		}
		writeAPIError(w, http.StatusNotFound, "NOT_FOUND", "Ментор не найден")
	})
}
