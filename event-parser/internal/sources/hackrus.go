package sources

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
)

const (
	hackrusHost = "https://www.xn--80aa3anexr8c.xn--p1acf"
	// The upcoming calendar on the public homepage identifies this feed.
	hackrusMap      = "/sitemap-feed-617755803461"
	hackrusMaxCards = 120
)

var (
	hackrusPost = regexp.MustCompile(`^/tpost/([a-z0-9]{10})(?:-[^/]+)?/?$`)
	hackrusPart = regexp.MustCompile(`^/sitemap-feed-617755803461-part[0-9]+\.xml$`)
)

type Hackrus struct {
	CacheDir string
	endpoint string
	http     sourceHTTP
	moscow   *time.Location
}

func NewHackrus(moscow *time.Location) *Hackrus {
	return &Hackrus{
		endpoint: hackrusHost + hackrusMap + ".xml",
		moscow:   moscow,
		http: sourceHTTP{
			client: &http.Client{
				Timeout:       12 * time.Second,
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			},
			interval: time.Second,
			accept:   "application/xml, text/xml, text/html",
		},
	}
}

func (*Hackrus) Name() string { return "hackrus" }

type hackrusLink struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod"`
}

type hackrusSitemap struct {
	XMLName xml.Name
	Parts   []hackrusLink `xml:"sitemap"`
	URLs    []hackrusLink `xml:"url"`
}

func (s *Hackrus) sitemap(ctx context.Context, address string) (hackrusSitemap, error) {
	body, err := s.http.get(ctx, address)
	if err != nil {
		return hackrusSitemap{}, err
	}
	var result hackrusSitemap
	if err := xml.Unmarshal(body, &result); err != nil {
		return result, fmt.Errorf("decode public sitemap: %w", err)
	}
	switch result.XMLName.Local {
	case "sitemapindex", "urlset":
		return result, nil
	default:
		return result, errors.New("unexpected public sitemap root")
	}
}

func newestHackrusFirst(links []hackrusLink) {
	slices.SortStableFunc(links, func(a, b hackrusLink) int {
		at, _ := time.Parse(time.RFC3339, a.Modified)
		bt, _ := time.Parse(time.RFC3339, b.Modified)
		return bt.Compare(at)
	})
}

func (s *Hackrus) Fetch(ctx context.Context, from, to time.Time) (Batch, error) {
	if !to.After(from) {
		return Batch{}, errors.New("invalid event window")
	}
	base, err := url.Parse(s.endpoint)
	if err != nil {
		return Batch{}, err
	}
	index, err := s.sitemap(ctx, base.String())
	if err != nil {
		return Batch{}, fmt.Errorf("calendar sitemap: %w", err)
	}
	batch := Batch{Events: []domain.Event{}, Skipped: make(map[string]int)}
	if index.XMLName.Local == "sitemapindex" {
		newestHackrusFirst(index.Parts)
		var latest *url.URL
		for _, part := range index.Parts {
			link, parseErr := base.Parse(part.Location)
			if parseErr == nil && sameOrigin(link, base) && hackrusPart.MatchString(link.Path) {
				latest = link
				break
			}
		}
		if latest == nil {
			return Batch{}, errors.New("calendar sitemap has no recognized public part")
		}
		batch.Limited = len(index.Parts) > 1
		index, err = s.sitemap(ctx, latest.String())
		if err != nil {
			return Batch{}, fmt.Errorf("current calendar sitemap: %w", err)
		}
		if index.XMLName.Local != "urlset" {
			return Batch{}, errors.New("calendar sitemap part must contain a URL list")
		}
	}

	newestHackrusFirst(index.URLs)
	seenIDs := make(map[string]bool)
	duplicates := make(map[string]bool)
	for _, entry := range index.URLs {
		link, parseErr := base.Parse(entry.Location)
		if parseErr != nil || !sameOrigin(link, base) {
			continue
		}
		match := hackrusPost.FindStringSubmatch(link.Path)
		if match == nil {
			continue
		}
		id := match[1]
		if seenIDs[id] {
			batch.Skipped["duplicate_id"]++
			continue
		}
		if len(seenIDs) == hackrusMaxCards {
			batch.Limited = true
			break
		}
		seenIDs[id] = true
		link.RawQuery, link.Fragment = "", ""
		body, err := s.card(ctx, id, entry.Modified, link.String())
		if err != nil {
			var status httpStatusError
			if errors.As(err, &status) && (status == http.StatusNotFound || status == http.StatusGone) {
				batch.Skipped["removed"]++
				continue
			}
			return Batch{}, fmt.Errorf("calendar card %s: %w", id, err)
		}
		event, reason := s.candidate(body, id, link.String(), from, to)
		if reason != "" {
			batch.Skipped[reason]++
			continue
		}
		stamp, _ := hackrusStamp(event, s.moscow)
		titleKey := "title:" + domain.DuplicateKey(event.Title, stamp, s.moscow)
		linkKey := "url:" + domain.ExternalURLKey(event.URL)
		if duplicates[titleKey] || duplicates[linkKey] {
			batch.Skipped["duplicate_event"]++
			continue
		}
		duplicates[titleKey], duplicates[linkKey] = true, true
		batch.Events = append(batch.Events, event)
	}
	if len(index.URLs) > 0 && len(seenIDs) == 0 {
		return Batch{}, errors.New("calendar sitemap contains no recognized post URLs")
	}
	return batch, nil
}

// Cache source HTML, never eligibility decisions. Recheck dates on every run.
func (s *Hackrus) card(ctx context.Context, id, modified, address string) ([]byte, error) {
	if _, err := time.Parse(time.RFC3339, modified); err != nil || s.CacheDir == "" {
		return s.http.get(ctx, address)
	}
	path := filepath.Join(s.CacheDir, id+".html")
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 24*time.Hour {
		if raw, err := os.ReadFile(path); err == nil {
			version, body, ok := bytes.Cut(raw, []byte("\n"))
			if ok && string(version) == modified && len(body) > 0 {
				return body, nil
			}
		}
	}
	body, err := s.http.get(ctx, address)
	if err != nil {
		return nil, err
	}
	if os.MkdirAll(s.CacheDir, 0700) == nil {
		tmp, err := os.CreateTemp(s.CacheDir, ".card-")
		if err == nil {
			defer os.Remove(tmp.Name())
			_, err = tmp.Write(append([]byte(modified+"\n"), body...))
			if tmp.Close() == nil && err == nil {
				_ = os.Rename(tmp.Name(), path)
			}
		}
	}
	return body, nil
}
