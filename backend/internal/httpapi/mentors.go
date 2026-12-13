package httpapi

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
)

//go:embed mentors.demo.json
var mentorData []byte

type mentorCard struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	Badge      string   `json:"badge"`
	Experience string   `json:"experience"`
	Directions []string `json:"directions"`
	Topics     []string `json:"topics"`
	Format     string   `json:"format"`
	Color      string   `json:"color"`
	IsDemo     bool     `json:"isDemo"`
}

func mountMentors(public chi.Router) {
	var directory struct {
		Program json.RawMessage `json:"program"`
		Mentors []mentorCard    `json:"mentors"`
	}
	if err := json.Unmarshal(mentorData, &directory); err != nil {
		panic(err)
	}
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
			text := strings.ToLower(strings.Join([]string{m.Name, m.Role, m.Experience, strings.Join(m.Directions, " "), strings.Join(m.Topics, " ")}, " "))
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
