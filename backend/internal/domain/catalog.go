package domain

import "time"

type Session struct {
	ID           string
	Label        *string
	StartsAt     time.Time
	EndsAt       time.Time
	Building     *string
	Room         *string
	CheckedInAt  *time.Time
	PreviousRoom *string
}

type CourseRef struct {
	ID    string
	Title string
}

type Club struct {
	ID        string
	Title     string
	Eyebrow   string
	Summary   string
	About     string
	ChatLabel *string
	ChatURL   *string
	Topic     *string
	Art       string
	Color     string
	Tags      []string
	IsDemo    bool
}

type ActivityRegistration struct {
	ID         string
	ActivityID string
	Status     string
	CreatedAt  time.Time
	Via        string
	CourseID   string
}

type ActivityViewer struct {
	Registration *ActivityRegistration
	Saved        bool
}

type Activity struct {
	ID           string
	Kind         string
	Title        string
	Description  string
	Level        *string
	Topic        *string
	Audience     *string
	Tags         []string
	Eyebrow      string
	Series       string
	Number       string
	Art          string
	Color        string
	Organizer    string
	External     bool
	ExternalURL  *string
	SourceName   *string
	ClubID       *string
	CourseID     *string
	LessonNumber *int
	Course       *CourseRef
	Deadline     *time.Time
	DeadlineOn   *string
	StartsOn     *string
	TeamSize     *string
	Format       *string
	StartLabel   *string
	Cover        *string
	Featured     bool
	Viewer       ActivityViewer
	IsDemo       bool
}

type Course struct {
	CourseRef
	Art            string
	Color          string
	Topic          *string
	Level          *string
	IsDemo         bool
	EnrollmentOpen bool
	Enrolled       bool
	About          string
	Format         *string
	Semester       *string
	PlatformURL    *string
	Tags           []string
}

// SelectSession returns the first unfinished session in schedule order, or the
// latest start if every session has finished, and whether any start is future.
func SelectSession(sessions []Session, now time.Time) (*Session, bool) {
	var nearest, latest *Session
	futureSession := false
	for i := range sessions {
		session := &sessions[i]
		futureSession = futureSession || session.StartsAt.After(now)
		if nearest == nil && session.EndsAt.After(now) {
			nearest = session
		}
		if latest == nil || session.StartsAt.After(latest.StartsAt) {
			latest = session
		}
	}
	if nearest != nil {
		return nearest, futureSession
	}
	return latest, futureSession
}
