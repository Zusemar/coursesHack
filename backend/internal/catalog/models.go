package catalog

import (
	"encoding/json"
	"time"
)

type Session struct {
	ID           string    `json:"id"`
	Label        *string   `json:"label"`
	StartsAt     time.Time `json:"startsAt"`
	EndsAt       time.Time `json:"endsAt"`
	Building     *string   `json:"building"`
	Room         *string   `json:"room"`
	PreviousRoom *string   `json:"previousRoom"`
}

type Registration struct {
	ID         string    `json:"id"`
	ActivityID string    `json:"activityId"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
	Via        string    `json:"via,omitempty"`
	CourseID   string    `json:"courseId,omitempty"`
}

type SavedActivity struct {
	ActivityID string    `json:"activityId"`
	SavedAt    time.Time `json:"savedAt"`
}

type Viewer struct {
	Registration *Registration `json:"registration"`
	Saved        bool          `json:"saved"`
}

// MarshalJSON exposes planned as a compatibility alias of saved.
func (v Viewer) MarshalJSON() ([]byte, error) {
	type viewerFields Viewer
	return json.Marshal(struct {
		viewerFields
		Planned bool `json:"planned"`
	}{viewerFields: viewerFields(v), Planned: v.Saved})
}

type Origin struct {
	Scope string `json:"scope"`
	Name  string `json:"name"`
}

type CourseRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Activity struct {
	ID                string     `json:"id"`
	Type              string     `json:"type"`
	Kind              string     `json:"kind"`
	Title             string     `json:"title"`
	Description       string     `json:"description"`
	Level             *string    `json:"level"`
	Topic             *string    `json:"topic"`
	Audience          *string    `json:"audience"`
	Tags              []string   `json:"tags"`
	Eyebrow           string     `json:"eyebrow"`
	Series            string     `json:"series"`
	Number            string     `json:"number"`
	Art               string     `json:"art"`
	Color             string     `json:"color"`
	Organizer         string     `json:"organizer"`
	Origin            Origin     `json:"origin"`
	External          bool       `json:"external"`
	ExternalURL       *string    `json:"externalUrl"`
	SourceName        *string    `json:"sourceName"`
	ClubID            *string    `json:"clubId"`
	CourseID          *string    `json:"courseId"`
	LessonNumber      *int       `json:"lessonNumber"`
	Course            *CourseRef `json:"course"`
	Deadline          *time.Time `json:"deadline"`
	TeamSize          *string    `json:"teamSize"`
	Format            *string    `json:"format"`
	StartLabel        *string    `json:"startLabel"`
	SeatsLeft         *int       `json:"seatsLeft"`
	RegistrationState string     `json:"registrationState"`
	Session           *Session   `json:"session"`
	Viewer            Viewer     `json:"viewer"`
	IsDemo            bool       `json:"isDemo"`
}

type TeamFinder struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

type ActivityDetail struct {
	Activity
	Sessions   []Session   `json:"sessions"`
	TeamFinder *TeamFinder `json:"teamFinder"`
	GuestPass  bool        `json:"guestPass"`
}

type Club struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Eyebrow   string   `json:"eyebrow"`
	Summary   string   `json:"summary"`
	About     string   `json:"about"`
	ChatLabel *string  `json:"chatLabel"`
	ChatURL   *string  `json:"chatUrl"`
	Topic     *string  `json:"topic"`
	Art       string   `json:"art"`
	Color     string   `json:"color"`
	Tags      []string `json:"tags"`
	IsDemo    bool     `json:"isDemo"`
}

type ClubDetail struct {
	Club
	NextEvent *Activity `json:"nextEvent"`
}

type CourseSummary struct {
	CourseRef
	Art            string    `json:"art"`
	Color          string    `json:"color"`
	Topic          *string   `json:"topic"`
	Level          *string   `json:"level"`
	IsDemo         bool      `json:"isDemo"`
	EnrollmentOpen bool      `json:"enrollmentOpen"`
	Enrolled       bool      `json:"enrolled"`
	NextLesson     *Activity `json:"nextLesson"`
}

type CourseDetail struct {
	CourseSummary
	About       string         `json:"about"`
	Format      *string        `json:"format"`
	Semester    *string        `json:"semester"`
	PlatformURL *string        `json:"platformUrl"`
	Tags        []string       `json:"tags"`
	Progress    CourseProgress `json:"progress"`
	Lessons     []Activity     `json:"lessons"`
	PastLessons []PastLesson   `json:"pastLessons"`
	Homeworks   []struct{}     `json:"homeworks"`
}

type MyCourse struct {
	CourseSummary
	Progress     CourseProgress `json:"progress"`
	OpenHomework int            `json:"openHomework"`
}

type CourseProgress struct {
	Done     int  `json:"done"`
	Total    int  `json:"total"`
	Attended *int `json:"attended"`
}

type PastLesson struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Past     bool      `json:"past"`
	Attended *bool     `json:"attended"`
}

type Wins struct {
	SourceURL    string      `json:"sourceUrl"`
	PrizeResults int         `json:"prizeResults"`
	Since        int         `json:"since"`
	Latest       []WinResult `json:"latest"`
}

type WinResult struct {
	Event string `json:"event"`
	Track string `json:"track"`
	Team  string `json:"team"`
	Place int    `json:"place"`
}

type Category struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Short string `json:"short"`
}

type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Items any    `json:"items"` // []CourseSummary, []Activity or []Club
}

type Listing struct {
	Categories []Category     `json:"categories"`
	Counts     map[string]int `json:"counts"`
	Sections   []Section      `json:"sections"`
	TeamFinder *TeamFinder    `json:"teamFinder"`
	Wins       *Wins          `json:"wins"`
	FromMisis  bool           `json:"fromMisis"`
}
