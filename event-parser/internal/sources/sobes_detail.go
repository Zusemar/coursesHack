package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type jobPosting struct {
	Type               string `json:"@type"`
	Description        string
	DatePosted         string
	DateModified       string
	ValidThrough       string
	JobStartDate       string
	Skills             string
	HiringOrganization struct{ Name string }
	JobLocation        []struct {
		Address struct {
			AddressCountry  string
			AddressLocality string
		}
	}
	ApplicantLocationRequirements json.RawMessage
}

func (s *Sobes) details(ctx context.Context, card sobesCard, now time.Time) (domain.Internship, string, error) {
	doc, err := s.document(ctx, card.url)
	if err != nil {
		var status httpStatusError
		if errors.As(err, &status) && status == http.StatusNotFound {
			// A broken link alone is not a confirmed withdrawal.
			return domain.Internship{}, "not_found", nil
		}
		if status == http.StatusGone {
			return domain.Internship{}, "removed", nil
		}
		return domain.Internship{}, "", err
	}
	heading := func(n *html.Node) bool { return n.DataAtom == atom.H1 && n.Parent.DataAtom == atom.Header }
	main := vacancyScope(doc, heading)
	title := findNode(main, heading)
	if title == nil {
		if main != nil && closedVacancy(domain.NormalizeSearch(nodeText(main))) {
			return domain.Internship{}, "closed", nil
		}
		return domain.Internship{}, "", errors.New("vacancy detail missing")
	}
	post := readJobPosting(doc)
	fields := make(map[string]string)
	for node := range main.Descendants() {
		if node.DataAtom != atom.Dt {
			continue
		}
		dd := node.NextSibling
		for dd != nil && dd.Type != html.ElementNode {
			dd = dd.NextSibling
		}
		if dd != nil && dd.DataAtom == atom.Dd {
			fields[domain.NormalizeSearch(nodeText(node))] = nodeText(dd)
		}
	}
	value := func(labels ...string) string {
		for _, label := range labels {
			if fields[label] != "" {
				return fields[label]
			}
		}
		return ""
	}
	status := domain.NormalizeSearch(value("статус", "status"))
	availability := domain.NormalizeSearch(nodeText(main))
	if hasPhrase(status, "архив", "закрыт", "expired", "closed", "inactive") ||
		closedVacancy(availability) {
		return domain.Internship{}, "closed", nil
	}
	deadline := jobTime(post.ValidThrough)
	deadlineOn := calendarDate(post.ValidThrough)
	if (deadline != nil && !deadline.After(now)) || (deadlineOn != "" && deadlineOn < now.Format(time.DateOnly)) {
		return domain.Internship{}, "past_deadline", nil
	}
	grade := value("грейд", "grade")
	if reason := s.gradeRejection(grade, nodeText(title)); reason != "" {
		return domain.Internship{}, reason, nil
	}
	location := value("город", "локация", "location")
	format := value("формат", "format")
	if !inRussia(post, location) {
		return domain.Internship{}, "outside_or_unconfirmed_geography", nil
	}

	var tags []string
	for tag := range strings.SplitSeq(post.Skills, ",") {
		if tag = strings.TrimSpace(tag); tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	// Some public cards have no JobPosting block. Read their structured skill chips.
	if len(tags) == 0 {
		for section := range main.Descendants() {
			if section.DataAtom != atom.H2 || !slices.Contains([]string{"навыки", "ключевые навыки", "skills"}, domain.NormalizeSearch(nodeText(section))) {
				continue
			}
			for chip := range section.Parent.Descendants() {
				if tag := nodeText(chip); attr(chip, "data-slot") == "meta-chip" && tag != "" && !slices.Contains(tags, tag) {
					tags = append(tags, tag)
				}
			}
			break
		}
	}
	direction := itDirection(nodeText(title), tags)
	if direction == "" {
		return domain.Internship{}, "outside_it_directions", nil
	}

	body := findNode(main, func(n *html.Node) bool { return attr(n, "id") == "vacancy-description-panel-editorial" })
	description := readableText(body)
	if description == "" && post.Description != "" {
		fragment, err := html.Parse(strings.NewReader(post.Description))
		if err == nil {
			description = readableText(fragment)
		}
	}
	original := findNode(main, func(n *html.Node) bool {
		if n.DataAtom != atom.A {
			return false
		}
		label := domain.NormalizeSearch(nodeText(n))
		return label == "открыть объявление работодателя" || label == "open employer's job posting"
	})
	var originalURL, employerURL string
	if link := attr(original, "href"); domain.ValidHTTPS(link) {
		parsed, _ := url.Parse(link)
		if !sameOrigin(parsed, card.url) {
			originalURL = link
			if parsed.Hostname() != "t.me" && parsed.Hostname() != "telegram.me" {
				employerURL = originalURL
			}
		}
	}
	salary := value("зарплата", "salary")
	if salary == "" {
		if adjacent := nextElement(title); adjacent != nil && adjacent.DataAtom == atom.P &&
			strings.Contains(attr(adjacent, "class"), "tabular-nums") {
			salary = nodeText(adjacent)
		}
	}
	company := strings.TrimSpace(post.HiringOrganization.Name)
	if company == "" {
		company = nodeText(findNode(title.Parent, func(n *html.Node) bool {
			return n.DataAtom == atom.Span && attr(n, "class") == "font-medium text-foreground"
		}))
	}
	published := jobTime(post.DatePosted)
	if published == nil {
		published = jobTime(card.published)
	}
	return domain.Internship{
		Event: domain.Event{
			ExternalID: card.id, Title: nodeText(title), URL: originalURL, Kind: "internship",
			Description: description, Organizer: company,
			Location: location, Topic: direction, Tags: tags, StartsAt: jobTime(post.JobStartDate), Deadline: deadline,
		},
		Source: s.Name(), Aggregator: card.url.String(), EmployerURL: employerURL, Grade: grade, WorkFormat: format,
		Salary: salary, PublishedAt: published, UpdatedAt: jobTime(post.DateModified),
		StartsOn: calendarDate(post.JobStartDate), DeadlineOn: deadlineOn, Status: "listed_unverified",
	}, "", nil
}

// Next.js may stream the finished page in a hidden server-rendered segment
// outside <main>. Read the HTML segment without executing its swap script.
func vacancyScope(doc *html.Node, content func(*html.Node) bool) *html.Node {
	main := findNode(doc, func(n *html.Node) bool { return n.DataAtom == atom.Main && attr(n, "id") == "main" })
	if findNode(main, content) != nil {
		return main
	}
	if segment := findNode(doc, func(n *html.Node) bool {
		return n.DataAtom == atom.Div && strings.HasPrefix(attr(n, "id"), "S:") && findNode(n, content) != nil
	}); segment != nil {
		return segment
	}
	return main
}

func closedVacancy(text string) bool {
	return hasPhrase(text, "вакансия в архиве", "вакансия закрыта", "вакансия больше не актуальна",
		"вакансия больше не доступна", "this vacancy is closed", "this vacancy has expired",
		"this vacancy is no longer available", "this job posting is no longer accepting applications")
}

func readJobPosting(doc *html.Node) jobPosting {
	for node := range doc.Descendants() {
		if node.DataAtom != atom.Script || attr(node, "type") != "application/ld+json" || node.FirstChild == nil {
			continue
		}
		var post jobPosting
		if json.Unmarshal([]byte(node.FirstChild.Data), &post) == nil && post.Type == "JobPosting" {
			return post
		}
	}
	return jobPosting{}
}

func jobTime(value string) *time.Time {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07"} {
		if stamp, err := time.Parse(layout, value); err == nil {
			return &stamp
		}
	}
	// Calendar dates without a timezone or time cannot be represented as exact instants.
	return nil
}

func calendarDate(value string) string {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		return ""
	}
	return value
}

func inRussia(post jobPosting, location string) bool {
	for _, place := range post.JobLocation {
		if slices.Contains([]string{"ru", "rus", "russia", "россия"}, domain.NormalizeSearch(place.Address.AddressCountry)) {
			return true
		}
	}
	var requirements []struct{ Name string }
	if json.Unmarshal(post.ApplicantLocationRequirements, &requirements) != nil {
		var one struct{ Name string }
		if json.Unmarshal(post.ApplicantLocationRequirements, &one) == nil {
			requirements = append(requirements, one)
		}
	}
	for _, region := range requirements {
		if slices.Contains([]string{"ru", "rus", "russia", "россия"}, domain.NormalizeSearch(region.Name)) {
			return true
		}
	}
	return hasPhrase(domain.NormalizeSearch(location), "москва", "moscow", "россия", "russia", "санкт-петербург", "petersburg",
		"екатеринбург", "казань", "новосибирск", "нижний новгород", "самара", "омск", "пермь", "уфа", "томск",
		"ростов", "краснодар", "владивосток", "челябинск", "воронеж", "ижевск", "иннополис", "тюмень", "калининград")
}

var directions = []struct {
	name string
	role *regexp.Regexp
}{
	{"QA", regexp.MustCompile(`\bqa\b|\btester\b|тестиров|sdet`)},
	{"Security", regexp.MustCompile(`\bsecurity\b|кибербезопас|информационн[а-я]+ безопасност|\bappsec\b|б[- ]?безопасност|стажер.*\bиб\b`)},
	{"DevOps / SRE", regexp.MustCompile(`\bdevops\b|\bsre\b|\bmlops\b|site reliability`)},
	{"Data / ML", regexp.MustCompile(`\bml\b|\bai\b|data scien|data analy|data engineer|machine learning|машинно[а-я]* обучен|анализ данных|данн[а-я]+ инженер|дата-сайен`)},
	{"System analysis", regexp.MustCompile(`системн[а-я]+ аналитик|systems? analy|business analy|бизнес-аналитик`)},
	{"Mobile", regexp.MustCompile(`\bios\b|\bandroid\b|\bflutter\b|mobile dev|мобильн[а-я]+ разработ`)},
	{"Fullstack", regexp.MustCompile(`full[- ]?stack|фулстек|фуллстек`)},
	{"Frontend", regexp.MustCompile(`front[- ]?end|фронтенд|\breact\b|\bvue\b|\bangular\b`)},
	{"Backend", regexp.MustCompile(`back[- ]?end|бэкенд|бекенд|\bgolang\b|\bpython\b|\bjava\b|\bc\+\+|\bc#|\bkotlin\b|\brust\b|\bphp\b|\bnode\.js\b|\bgo[- ](?:developer|разработ)`)},
	{"IT engineering", regexp.MustCompile(`разработчик|программист|инженер-программист|инженер по моделированию|software engineer|\bdeveloper\b|support engineer|инженер.*(?:по|ит|систем|автоматизац)|робототех|\bembedded\b`)},
}

func itDirection(title string, tags []string) string {
	title = domain.NormalizeSearch(title)
	if hasPhrase(title, "контент", "маркетинг", "marketing", "recruit", "бухгалтер", "дизайнер", "designer", "копирайтер") {
		return ""
	}
	for _, role := range directions {
		if role.role.MatchString(title) {
			return role.name
		}
	}
	if hasPhrase(title, "инженер", "engineer", "аналитик", "analyst", "автоматизац") {
		skills := domain.NormalizeSearch(strings.Join(tags, " "))
		for _, role := range directions {
			if role.role.MatchString(skills) {
				return role.name
			}
		}
	}
	return ""
}

func attr(node *html.Node, key string) string {
	if node != nil {
		for _, field := range node.Attr {
			if field.Key == key {
				return field.Val
			}
		}
	}
	return ""
}

func nextElement(node *html.Node) *html.Node {
	for child := node.NextSibling; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode {
			return child
		}
	}
	return nil
}

func findNode(root *html.Node, predicate func(*html.Node) bool) *html.Node {
	if root != nil {
		for node := range root.Descendants() {
			if predicate(node) {
				return node
			}
		}
	}
	return nil
}

func nodeText(root *html.Node) string {
	return strings.Join(strings.Fields(readableText(root)), " ")
}

func readableText(root *html.Node) string {
	if root == nil {
		return ""
	}
	var text strings.Builder
	for node := range root.Descendants() {
		switch {
		case node.Type == html.TextNode:
			text.WriteString(node.Data)
		case slices.Contains([]atom.Atom{atom.P, atom.Br, atom.Li, atom.Div, atom.Dt, atom.Dd, atom.H2, atom.H3}, node.DataAtom):
			text.WriteByte('\n')
		}
	}
	var lines []string
	for line := range strings.SplitSeq(text.String(), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
