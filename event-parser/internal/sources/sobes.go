package sources

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const sobesURL = "https://sobes.tech/vacancies"

type Sobes struct {
	endpoint string
	http     sourceHTTP
	maxPages int
	junior   bool
	progress io.Writer
}

func NewSobes(maxPages int, junior bool, progress io.Writer) *Sobes {
	if progress == nil {
		progress = io.Discard
	}
	return &Sobes{
		endpoint: sobesURL,
		maxPages: maxPages,
		junior:   junior,
		progress: progress,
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

func (*Sobes) Name() string { return "sobestech" }

type sobesCard struct {
	id, title, grade, published string
	url                         *url.URL
}

var vacancyPath = regexp.MustCompile(`^/(?:ru/|en/)?vacancies/([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})(?:-[^/]+)?/?$`)

func (s *Sobes) Fetch(ctx context.Context, from, _ time.Time) (Batch, error) {
	base, err := url.Parse(s.endpoint)
	if err != nil {
		return Batch{}, err
	}
	batch := Batch{Inactive: make(map[string]string), Internships: []domain.Internship{}, Skipped: make(map[string]int)}
	seenIDs := make(map[string]bool)
	seenLinks := make(map[string]bool)
	grades := []string{"intern"}
	if s.junior {
		grades = append(grades, "junior")
	}
	for _, grade := range grades {
		if err := s.fetchGrade(ctx, base, grade, from, seenIDs, seenLinks, &batch); err != nil {
			return Batch{}, fmt.Errorf("grade %s: %w", grade, err)
		}
	}
	return batch, nil
}

func (s *Sobes) fetchGrade(ctx context.Context, base *url.URL, grade string, now time.Time, seenIDs, seenLinks map[string]bool, batch *Batch) error {
	first := *base
	query := first.Query()
	query.Set("grades", grade)
	first.RawQuery = query.Encode()
	page := &first
	seenPages := make(map[string]bool)
	for pageNo := 0; page != nil && pageNo < s.maxPages; pageNo++ {
		if seenPages[page.String()] {
			return errors.New("pagination repeated a page")
		}
		seenPages[page.String()] = true
		fmt.Fprintf(s.progress, "sobestech: %s, загружаю страницу %d (лимит %d)\n", grade, pageNo+1, s.maxPages)
		doc, err := s.document(ctx, page)
		if err != nil {
			return fmt.Errorf("list page %d: %w", pageNo+1, err)
		}
		cards, next, err := sobesList(doc, page, grade)
		if err != nil {
			return err
		}
		fmt.Fprintf(s.progress, "sobestech: %s, страница %d: карточек в списке — %d\n", grade, pageNo+1, len(cards))
		for i, card := range cards {
			if i > 0 && i%10 == 0 {
				fmt.Fprintf(s.progress, "sobestech: %s, страница %d: обработано %d/%d, отобрано всего %d\n",
					grade, pageNo+1, i, len(cards), len(batch.Internships))
			}
			if seenIDs[card.id] {
				batch.Skipped["duplicate_id"]++
				continue
			}
			seenIDs[card.id] = true
			if reason := s.gradeRejection(card.grade, card.title); reason != "" {
				batch.Skipped[reason]++
				continue
			}
			job, reason, err := s.details(ctx, card, now)
			if err != nil {
				return fmt.Errorf("vacancy %s: %w", card.id, err)
			}
			if reason != "" {
				if reason == "closed" || reason == "removed" || reason == "past_deadline" {
					batch.Inactive[card.id] = reason
				}
				batch.Skipped[reason]++
				continue
			}
			key := domain.ExternalURLKey(job.URL)
			if key != "" && seenLinks[key] {
				batch.Skipped["duplicate_original_url"]++
				continue
			}
			if key != "" {
				seenLinks[key] = true
			}
			batch.Internships = append(batch.Internships, job)
		}
		page = next
	}
	batch.Limited = batch.Limited || page != nil
	return nil
}

func (s *Sobes) document(ctx context.Context, address *url.URL) (*html.Node, error) {
	body, err := s.http.get(ctx, address.String())
	if err != nil {
		return nil, err
	}
	return html.Parse(strings.NewReader(string(body)))
}

func sobesList(doc *html.Node, page *url.URL, grade string) ([]sobesCard, *url.URL, error) {
	main := vacancyScope(doc, func(n *html.Node) bool {
		return n.DataAtom == atom.A && n.Parent.DataAtom == atom.H2 && vacancyPath.MatchString(strings.SplitN(attr(n, "href"), "?", 2)[0])
	})
	if main == nil {
		return nil, nil, errors.New("vacancy catalog missing")
	}
	var cards []sobesCard
	var next *url.URL
	for link := range main.Descendants() {
		if link.DataAtom != atom.A || attr(link, "href") == "" {
			continue
		}
		target, err := page.Parse(attr(link, "href"))
		if err != nil || !sameOrigin(target, page) {
			continue
		}
		if (nodeText(link) == "Вперёд" || nodeText(link) == "Next") && target.Path == page.Path && target.Query().Get("grades") == grade {
			next = target
		}
		match := vacancyPath.FindStringSubmatch(target.Path)
		if len(match) == 0 || link.Parent.DataAtom != atom.H2 {
			continue
		}
		heading := link.Parent
		meta := heading.NextSibling
		for meta != nil && meta.Type != html.ElementNode {
			meta = meta.NextSibling
		}
		var gradeText string
		if meta != nil && strings.Contains(attr(meta, "class"), "var(--row-sub") {
			for _, segment := range strings.Split(nodeText(meta), "·") {
				if parts := gradeParts(segment); len(parts) != 0 {
					gradeText = strings.TrimSpace(segment)
				}
			}
		}
		row := heading
		for row != nil && !strings.Contains(attr(row, "class"), "--row-meta:") {
			row = row.Parent
		}
		var published string
		if stamp := findNode(row, func(n *html.Node) bool { return n.DataAtom == atom.Time }); stamp != nil {
			published = attr(stamp, "datetime")
		}
		cards = append(cards, sobesCard{match[1], nodeText(link), gradeText, published, target})
	}
	if len(cards) == 0 {
		copy := domain.NormalizeSearch(nodeText(main))
		if !hasPhrase(copy, "ничего не найдено", "вакансии не найдены", "нет вакансий", "no vacancies", "no jobs") {
			return nil, nil, errors.New("catalog contained neither vacancy rows nor an empty state")
		}
	}
	return cards, next, nil
}

func sameOrigin(u, base *url.URL) bool {
	return u.Scheme == base.Scheme && u.Host == base.Host && u.User == nil
}

func gradeParts(label string) []string {
	var parts []string
	for part := range strings.SplitSeq(domain.NormalizeSearch(label), "/") {
		part = strings.TrimSpace(part)
		switch part {
		case "стажер", "intern", "junior", "middle", "senior", "lead", "director", "директор", "c-level":
			parts = append(parts, part)
		}
	}
	return parts
}

func (s *Sobes) gradeRejection(label, title string) string {
	parts := gradeParts(label)
	words := strings.FieldsFunc(domain.NormalizeSearch(title), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, word := range []string{"middle", "senior", "lead", "staff", "principal"} {
		if slices.Contains(parts, word) || slices.Contains(words, word) {
			return "experienced_grade"
		}
	}
	for _, word := range []string{"director", "директор", "c-level"} {
		if slices.Contains(parts, word) {
			return "experienced_grade"
		}
	}
	if !slices.Contains(parts, "intern") && !slices.Contains(parts, "стажер") &&
		!(s.junior && slices.Contains(parts, "junior")) {
		return "no_eligible_grade"
	}
	return ""
}
