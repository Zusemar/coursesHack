package service

import (
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type Origin struct {
	Scope string
	Name  string
}

type TeamFinder struct {
	Title       string
	Description string
	URL         string
}

type CourseProgress struct {
	Done     int
	Total    int
	Attended *int
}

type PastLesson struct {
	Title    string
	StartsAt time.Time
	Past     bool
	Attended *bool
}

type Wins struct {
	SourceURL    string
	PrizeResults int
	Since        int
	Latest       []WinResult
}

type WinResult struct {
	Event string
	Track string
	Team  string
	Place int
}

type Category struct {
	ID    string
	Title string
	Short string
}

type Listing struct {
	Categories []Category
	Counts     map[string]int
	Sections   []Section
	TeamFinder *TeamFinder
	Wins       *Wins
	FromMisis  bool
}

type MyCourse struct {
	CourseSummary
	Progress     CourseProgress
	OpenHomework int
}

type Activity struct {
	domain.Activity
	Type              string
	Origin            Origin
	SeatsLeft         *int
	RegistrationState string
	Session           *domain.Session
}

type ActivityDetail struct {
	Activity
	Sessions   []domain.Session
	TeamFinder *TeamFinder
	GuestPass  bool
	hidden     bool
}

type ClubDetail struct {
	domain.Club
	NextEvent *Activity
}

type CourseSummary struct {
	domain.Course
	NextLesson *Activity
}

type CourseDetail struct {
	CourseSummary
	Progress    CourseProgress
	Lessons     []Activity
	PastLessons []PastLesson
	Homeworks   []domain.Homework
}

type Section struct {
	ID         string
	Title      string
	Activities []Activity
	Courses    []CourseSummary
	Clubs      []domain.Club
}

// ActivityRecord is the shared result of reading an activity and its sessions.
type ActivityRecord struct {
	Activity domain.Activity
	Sessions []domain.Session
	Hidden   bool
	Rules    domain.DirectRegistrationRules
	Occupied int
}

func (r ActivityRecord) Prepare(now time.Time) ActivityDetail {
	a := Activity{Activity: r.Activity, Type: "event", Origin: Origin{Scope: "misis", Name: r.Activity.Organizer}}
	if a.Kind == "course" {
		a.Type = "course"
	}
	if a.External {
		a.Origin.Scope = "external"
	}
	if a.Deadline != nil {
		deadline := a.Deadline.UTC()
		a.Deadline = &deadline
	}
	for i := range r.Sessions {
		r.Sessions[i].StartsAt = r.Sessions[i].StartsAt.UTC()
		r.Sessions[i].EndsAt = r.Sessions[i].EndsAt.UTC()
	}
	session, futureSession := domain.SelectSession(r.Sessions, now)
	a.Session = session
	a.SeatsLeft = r.Rules.SeatsLeft(r.Occupied)
	a.RegistrationState = r.Rules.State(now, futureSession, a.SeatsLeft)
	return ActivityDetail{Activity: a, Sessions: r.Sessions, hidden: r.Hidden}
}

func (r ActivityDetail) VisibleInList(now time.Time) bool {
	if r.hidden {
		return false
	}
	if r.Session != nil {
		return r.Session.EndsAt.After(now)
	}
	return r.Deadline == nil || r.Deadline.After(now)
}
