package sources

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var (
	hackrusDay        = regexp.MustCompile(`([0-9]{1,2})\s+(января|февраля|марта|апреля|мая|июня|июля|августа|сентября|октября|ноября|декабря)(?:\s+(20[0-9]{2})(?:\s+года?)?)?`)
	hackrusRange      = regexp.MustCompile("^([0-9]{1,2})\\s*[–—-]\\s*([0-9]{1,2})( +)")
	hackrusClock      = regexp.MustCompile(`^[\s,:()–—-]*(?:в\s+)?([0-9]{1,2}):([0-9]{2})`)
	hackrusClockEnd   = regexp.MustCompile(`^\s*[–—-]\s*([0-9]{1,2}):([0-9]{2})`)
	hackrusStart      = regexp.MustCompile(`(?:^|[\s,;])(?:старт(?:\s+(?:хакатона|соревнования|турнира))?|начало(?:\s+(?:хакатона|соревнования|турнира|мероприятия))?|когда|дат[аы](?:\s+проведения)?)\s*[:—-]?\s*(?:с\s+)?`)
	hackrusDeadline   = regexp.MustCompile(`(?:регистрация|прием\s+(?:заявок|работ)|подать\s+заявку|заявки|дедлайн(?:\s+регистрации)?)\s*[:—-]?\s*(?:открыт[а]?\s+)?(?:до|по)?\s*`)
	hackrusMoscowZone = regexp.MustCompile(`(?:^|[\s(])(?:мск(?:[\s.,;:!?)–—-]|$)|по московскому времени)`)
	hackrusSchoolAge  = regexp.MustCompile(`(?:от\s+[0-9]{1,2}\s+)?(?:до\s+1[4567]\s+лет|[0-9]{1,2}\s*[–—-]\s*17\s+лет)`)
)

func (s *Hackrus) candidate(body []byte, id, cardURL string, from, to time.Time) (domain.Event, string) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return domain.Event{}, "invalid_card"
	}
	article := findNode(doc, func(n *html.Node) bool { return attr(n, "itemprop") == "articleBody" })
	if article == nil {
		return domain.Event{}, "missing_article"
	}
	title := hackrusMeta(doc, "property", "og:title")
	description := hackrusMeta(doc, "property", "og:description")
	copy, _, _ := strings.Cut(readableText(article), "Хочешь узнавать")
	normalized := domain.NormalizeSearch(copy)
	if !hasPhrase(domain.NormalizeSearch(title+" "+copy), "хакатон", "hackathon", "ctf", "game jam",
		"геймджем", "геймтон", "it-соревнован", "олимпиад", "челлендж", "конкурс", "чемпионат", "турнир", "креатон", "соревнован", "гейм джем", "gamejam") {
		return domain.Event{}, "outside_topics"
	}
	if hasPhrase(normalized, "мероприятие отменено", "хакатон отменен", "регистрация закрыта",
		"прием заявок завершен", "регистрация завершена", "прием заявок закрыт", "набор закрыт", "регистрация окончена", "участие из россии недоступно") {
		return domain.Event{}, "closed_or_ineligible"
	}
	location, localClock, eligible := hackrusLocation(copy)
	if !eligible {
		return domain.Event{}, "restricted_audience"
	}

	// The calendar's technical timestamp is a year anchor only. Its hours
	// are not used in the export, including when it matches the deadline day.
	anchor, _ := time.Parse(time.RFC3339Nano, hackrusMeta(doc, "itemprop", "datePublished"))
	start, end, startsOn := s.hackrusLabeledTime(normalized, hackrusStart, anchor, localClock)
	deadline, _, deadlineOn := s.hackrusLabeledTime(normalized, hackrusDeadline, anchor, localClock)
	today := from.In(s.moscow).Format(time.DateOnly)
	if deadline != nil && !deadline.After(from) || deadlineOn != "" && deadlineOn < today {
		return domain.Event{}, "past_deadline"
	}
	if start != nil && start.Before(from) && (end == nil || !end.After(from)) || startsOn != "" && startsOn < today {
		return domain.Event{}, "past_event"
	}
	event := domain.Event{StartsAt: start, EndsAt: end, StartsOn: startsOn, Deadline: deadline, DeadlineOn: deadlineOn}
	stamp, ok := hackrusStamp(event, s.moscow)
	if !ok {
		return domain.Event{}, "missing_start_and_deadline"
	}
	if !stamp.Before(to) {
		return domain.Event{}, "outside_window"
	}

	registration := findNode(article, func(n *html.Node) bool {
		if n.DataAtom != atom.A || !domain.ValidHTTPS(attr(n, "href")) {
			return false
		}
		label := domain.NormalizeSearch(nodeText(n))
		return label == "зарегистрироваться" || label == "подать заявку" || label == "регистрация"
	})
	link := strings.TrimSpace(attr(registration, "href"))
	if link == "" {
		link = cardURL
	}
	event.ExternalID, event.Title, event.URL = id, title, link
	event.Kind, event.Description, event.Location = "hackathon", description, location
	return event, domain.ImportRejection(event, from)
}

func hackrusMeta(doc *html.Node, key, value string) string {
	n := findNode(doc, func(n *html.Node) bool {
		return n.DataAtom == atom.Meta && strings.EqualFold(attr(n, key), value)
	})
	return strings.TrimSpace(attr(n, "content"))
}

func hackrusLocation(original string) (location string, localClock, eligible bool) {
	text := domain.NormalizeSearch(original)
	if hasPhrase(text, "школьник", "учащихся") && strings.Contains(text, "класс") && !hasPhrase(text, "студент", "и взрослые", "все желающие") {
		return "", false, false
	}
	first := text
	if lines := strings.SplitN(text, "\n", 4); len(lines) > 3 {
		first = strings.Join(lines[:3], " ")
	}
	if hasPhrase(text, "жителей калининградской области", "только для жителей", "только для школьников",
		"учащихся 8—11", "учитесь в 8—11", "для учащихся 8–11") ||
		hackrusSchoolAge.MatchString(first) && !strings.Contains(first, "студент") {
		return "", false, false
	}
	var format string
	var display string
	for line := range strings.SplitSeq(original, "\n") {
		if after, ok := strings.CutPrefix(domain.NormalizeSearch(line), "формат:"); ok {
			format = strings.TrimSpace(after)
			_, display, _ = strings.Cut(line, ":")
			display = strings.TrimSpace(display)
			break
		}
	}
	moscow := strings.Contains(format, "москв") ||
		hasPhrase(text, "кампусе сколтеха в москве", "очный финал в москве", "очная защита в москве")
	online := hasPhrase(format, "онлайн", "гибрид", "дистанцион") ||
		format == "" && hasPhrase(first, "онлайн-хакатон", "онлайн и бесплатно", "онлайн-соревнование")
	switch {
	case moscow && online:
		return "Москва / Онлайн", true, true
	case moscow:
		return "Москва", true, true
	case online && hasPhrase(format, "офлайн", "очно", "гибрид"):
		return "Онлайн / Офлайн", false, true
	case online || hasPhrase(first, "онлайн-соревнования", "в онлайн-формате"):
		return "Онлайн", false, true
	case hasPhrase(format, "офлайн", "очно"):
		if len(display) > 0 && len([]rune(display)) <= 200 {
			return display, false, true
		}
		return "Офлайн", false, true
	}
	return "Место уточняется", false, true
}

func hackrusStamp(e domain.Event, zone *time.Location) (time.Time, bool) {
	if e.StartsAt != nil {
		return *e.StartsAt, true
	}
	day := e.StartsOn
	if day == "" {
		if e.Deadline != nil {
			return *e.Deadline, true
		}
		day = e.DeadlineOn
	}
	stamp, err := time.ParseInLocation(time.DateOnly, day, zone)
	return stamp, err == nil
}

func (s *Hackrus) hackrusLabeledTime(text string, label *regexp.Regexp, anchor time.Time, localClock bool) (start, end *time.Time, on string) {
	for line := range strings.SplitSeq(text, "\n") {
		for _, match := range label.FindAllStringIndex(line, -1) {
			tail := strings.TrimSpace(line[match[1]:])
			if m := hackrusRange.FindStringSubmatch(tail); m != nil {
				first, _ := strconv.Atoi(m[1])
				last, _ := strconv.Atoi(m[2])
				if label != hackrusStart || first >= last || last > 31 {
					continue
				}
				tail = m[1] + " " + tail[len(m[0]):]
			}
			day := hackrusDay.FindStringSubmatchIndex(tail)
			if day == nil || day[0] != 0 {
				continue
			}
			date := tail[:day[1]]
			d := s.hackrusDate(date, "", day, nil, anchor)
			if d == nil {
				continue
			}
			key := d.Format(time.DateOnly)
			if on != "" && on != key || start != nil && start.Format(time.DateOnly) != key {
				return nil, nil, ""
			}
			if start == nil {
				on = key
			}
			clock := hackrusClock.FindStringSubmatchIndex(tail[day[1]:])
			if clock == nil || !(localClock || hackrusMoscowZone.MatchString(tail)) ||
				hasPhrase(tail, "по калининграду", "по местному времени", "utc", "gmt") {
				continue
			}

			hourMinute := tail[day[1]:]
			timeAt := s.hackrusDate(date, hourMinute, day, clock, anchor)
			if timeAt == nil {
				continue
			}
			if start != nil && !start.Equal(*timeAt) {
				return nil, nil, ""
			}
			start = timeAt
			on = ""
			if second := hackrusClockEnd.FindStringSubmatchIndex(hourMinute[clock[1]:]); second != nil {
				finish := s.hackrusDate(date, hourMinute[clock[1]:], day, second, anchor)
				if finish != nil && finish.After(*start) {
					end = finish
				}
			}
		}
	}
	return start, end, on
}

func (s *Hackrus) hackrusDate(date, clock string, d, hm []int, anchor time.Time) *time.Time {
	day, _ := strconv.Atoi(date[d[2]:d[3]])
	month := time.Month(russianMonthIndex(date[d[4]:d[5]]) + 1)
	var hour, minute int
	if hm != nil {
		hour, _ = strconv.Atoi(clock[hm[2]:hm[3]])
		minute, _ = strconv.Atoi(clock[hm[4]:hm[5]])
	}
	var year int
	if d[6] >= 0 {
		year, _ = strconv.Atoi(date[d[6]:d[7]])
	} else if !anchor.IsZero() {
		local := anchor.In(s.moscow)
		year = local.Year()
		if local.Month() == time.December && month == time.January {
			year++
		}
		if local.Month() == time.January && month == time.December {
			year--
		}
	}
	if year == 0 || day < 1 || hour > 23 || minute > 59 {
		return nil
	}
	stamp := time.Date(year, month, day, hour, minute, 0, 0, s.moscow)
	if stamp.Day() != day || stamp.Month() != month {
		return nil
	}
	if d[6] < 0 && (stamp.Before(anchor.AddDate(0, 0, -31)) || stamp.After(anchor.AddDate(0, 0, 31))) {
		return nil
	}
	return &stamp
}

func russianMonthIndex(name string) int {
	for i, month := range [...]string{"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря"} {
		if month == name {
			return i
		}
	}
	return -1
}
