package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const futureOrigin = "https://it.fut.ru"

type FutureToday struct {
	endpoint string
	http     sourceHTTP
}

func NewFutureToday() *FutureToday {
	return &FutureToday{
		endpoint: futureOrigin + "/internship",
		http: sourceHTTP{
			client: &http.Client{
				Timeout:       12 * time.Second,
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			},
			interval: time.Second,
			accept:   "text/html",
		},
	}
}

func (*FutureToday) Name() string { return "futuretoday" }

type publication struct {
	UUID, Title, GeneratedLink string
	Type                       struct{ Alias string } `json:"publication_type"`
	Company                    struct{ Alias, Caption string }
	Status                     string `json:"event_status"`
}

func (s *FutureToday) Fetch(ctx context.Context, from, _ time.Time) (Batch, error) {
	body, err := s.http.get(ctx, s.endpoint)
	if err != nil {
		return Batch{}, err
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return Batch{}, err
	}
	script := findNode(doc, func(n *html.Node) bool {
		return n.DataAtom == atom.Script && attr(n, "id") == "__NEXT_DATA__" && attr(n, "type") == "application/json"
	})
	if script == nil || script.FirstChild == nil {
		return Batch{}, errors.New("FutureToday catalog data missing")
	}
	var page struct {
		Props struct {
			PageProps struct {
				Data struct{ Publications [][]publication }
			}
		}
	}
	if err := json.Unmarshal([]byte(script.FirstChild.Data), &page); err != nil {
		return Batch{}, fmt.Errorf("FutureToday catalog: %w", err)
	}
	dates := make(map[string]string)
	for a := range doc.Descendants() {
		if a.DataAtom != atom.A || attr(a, "type") != "internship" {
			continue
		}
		path, _, _ := strings.Cut(attr(a, "href"), "?")
		stamp := findNode(a, func(n *html.Node) bool { return n.DataAtom == atom.Time })
		if date := applicationDay(stamp); date != "" {
			dates[path] = date
		}
	}
	batch := Batch{Limited: true, Internships: []domain.Internship{}, Skipped: make(map[string]int), Inactive: make(map[string]string)}
	seen := make(map[string]bool)
	recognized := 0
	for _, group := range page.Props.PageProps.Data.Publications {
		for _, p := range group {
			if p.Type.Alias != "internship" {
				continue
			}
			recognized++
			if !slices.Contains([]string{"t-bank", "kaspersky", "yandex", "ozon", "vk", "avito", "sber", "mts"}, p.Company.Alias) {
				batch.Skipped["outside_companies"]++
				continue
			}
			path, _, _ := strings.Cut(p.GeneratedLink, "?")
			prefix := "/internship/" + p.Company.Alias + "/"
			slug, ok := strings.CutPrefix(path, prefix)
			if !ok || slug == "" || strings.ContainsAny(slug, "/#%") || strings.TrimSpace(p.Company.Caption) == "" || strings.TrimSpace(p.UUID) == "" {
				return Batch{}, errors.New("invalid FutureToday publication")
			}
			if p.Status != "published" {
				batch.Skipped["not_open"]++
				if p.Status == "closed" || p.Status == "archived" || p.Status == "preregistration" {
					batch.Inactive[p.UUID] = p.Status
				}
				continue
			}
			day := dates[path]
			if day == "" {
				return Batch{}, fmt.Errorf("unconfirmed application date for %s", path)
			}
			if day < from.Format(time.DateOnly) {
				batch.Skipped["past_deadline"]++
				batch.Inactive[p.UUID] = "past_deadline"
				continue
			}
			link := futureOrigin + path
			event := domain.Event{ExternalID: p.UUID, Title: p.Title, URL: link, Kind: "internship", Organizer: p.Company.Caption,
				Description: "По данным FutureToday, приём заявок до " + day + ". Уточните сроки по выбранному направлению у организатора."}
			if reason := domain.ImportRejection(event, from); reason != "" {
				batch.Skipped[reason]++
				continue
			}
			key := domain.ExternalURLKey(link)
			if seen[p.UUID] || seen[key] {
				batch.Skipped["duplicate"]++
				continue
			}
			seen[p.UUID], seen[key] = true, true
			batch.Internships = append(batch.Internships, domain.Internship{Event: event, Source: s.Name(), Aggregator: link, DeadlineOn: day, Status: p.Status})
		}
	}
	if recognized == 0 {
		return Batch{}, errors.New("FutureToday internship list missing")
	}
	// The catalog rotates its cards between requests.
	slices.SortFunc(batch.Internships, func(a, b domain.Internship) int {
		if a.DeadlineOn != b.DeadlineOn {
			return strings.Compare(a.DeadlineOn, b.DeadlineOn)
		}
		return strings.Compare(a.ExternalID, b.ExternalID)
	})
	return batch, nil
}

// The card encodes exclusive midnight without a zone. Accept a calendar
// day only when the preceding day matches the visible application label.
func applicationDay(stamp *html.Node) string {
	end, err := time.Parse("2006-01-02 00:00:00", attr(stamp, "datetime"))
	if err != nil {
		return ""
	}
	day := end.AddDate(0, 0, -1)
	label, ok := strings.CutPrefix(domain.NormalizeSearch(nodeText(stamp)), "прием заявок до: ")
	parts := strings.Fields(label)
	if !ok || len(parts) != 2 || parts[0] != day.Format("2") || russianMonthIndex(parts[1])+1 != int(day.Month()) {
		return ""
	}
	return day.Format(time.DateOnly)
}
