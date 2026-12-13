package httpapi

import (
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type sessionResponse struct {
	ID           string     `json:"id"`
	Label        *string    `json:"label"`
	StartsAt     time.Time  `json:"startsAt"`
	EndsAt       time.Time  `json:"endsAt"`
	Building     *string    `json:"building"`
	Room         *string    `json:"room"`
	CheckedInAt  *time.Time `json:"checkedInAt,omitempty"`
	PreviousRoom *string    `json:"previousRoom"`
}

type viewerRegistrationResponse struct {
	ID         string    `json:"id"`
	ActivityID string    `json:"activityId"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
	Via        string    `json:"via,omitempty"`
	CourseID   string    `json:"courseId,omitempty"`
}

type viewerResponse struct {
	Attendance   *viewerVisit                `json:"attendance,omitempty"`
	Registration *viewerRegistrationResponse `json:"registration"`
	Saved        bool                        `json:"saved"`
	Planned      bool                        `json:"planned"`
}

type originResponse struct {
	Scope string `json:"scope"`
	Name  string `json:"name"`
}

type courseRefResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type activityResponse struct {
	ID                string             `json:"id"`
	Type              string             `json:"type"`
	Kind              string             `json:"kind"`
	Title             string             `json:"title"`
	Description       string             `json:"description"`
	Level             *string            `json:"level"`
	Topic             *string            `json:"topic"`
	Audience          *string            `json:"audience"`
	Tags              []string           `json:"tags"`
	Eyebrow           string             `json:"eyebrow"`
	Series            string             `json:"series"`
	Number            string             `json:"number"`
	Art               string             `json:"art"`
	Color             string             `json:"color"`
	Organizer         string             `json:"organizer"`
	Origin            originResponse     `json:"origin"`
	External          bool               `json:"external"`
	ExternalURL       *string            `json:"externalUrl"`
	SourceName        *string            `json:"sourceName"`
	ClubID            *string            `json:"clubId"`
	CourseID          *string            `json:"courseId"`
	LessonNumber      *int               `json:"lessonNumber"`
	Course            *courseRefResponse `json:"course"`
	DeadlineOn        *string            `json:"deadlineOn,omitempty"`
	StartsOn          *string            `json:"startsOn,omitempty"`
	Deadline          *time.Time         `json:"deadline"`
	TeamSize          *string            `json:"teamSize"`
	Format            *string            `json:"format"`
	StartLabel        *string            `json:"startLabel"`
	Cover             *string            `json:"cover"`
	Featured          bool               `json:"featured"`
	SeatsLeft         *int               `json:"seatsLeft"`
	RegistrationState string             `json:"registrationState"`
	Session           *sessionResponse   `json:"session"`
	Viewer            viewerResponse     `json:"viewer"`
	IsDemo            bool               `json:"isDemo"`
}

type teamFinderResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

type activityDetailResponse struct {
	activityResponse
	Sessions   []sessionResponse   `json:"sessions"`
	TeamFinder *teamFinderResponse `json:"teamFinder"`
	GuestPass  bool                `json:"guestPass"`
}

type clubResponse struct {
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

type clubDetailResponse struct {
	clubResponse
	NextEvent *activityResponse `json:"nextEvent"`
}

type courseSummaryResponse struct {
	courseRefResponse
	Art            string            `json:"art"`
	Color          string            `json:"color"`
	Topic          *string           `json:"topic"`
	Level          *string           `json:"level"`
	IsDemo         bool              `json:"isDemo"`
	EnrollmentOpen bool              `json:"enrollmentOpen"`
	Enrolled       bool              `json:"enrolled"`
	NextLesson     *activityResponse `json:"nextLesson"`
}

type courseDetailResponse struct {
	courseSummaryResponse
	About       string                 `json:"about"`
	Format      *string                `json:"format"`
	Semester    *string                `json:"semester"`
	PlatformURL *string                `json:"platformUrl"`
	Tags        []string               `json:"tags"`
	Progress    courseProgressResponse `json:"progress"`
	Lessons     []activityResponse     `json:"lessons"`
	PastLessons []pastLessonResponse   `json:"pastLessons"`
	Homeworks   []homeworkResponse     `json:"homeworks"`
}

type courseProgressResponse struct {
	Done     int  `json:"done"`
	Total    int  `json:"total"`
	Attended *int `json:"attended"`
}

type pastLessonResponse struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Past     bool      `json:"past"`
	Attended *bool     `json:"attended"`
}

type winsResponse struct {
	SourceURL    string              `json:"sourceUrl"`
	PrizeResults int                 `json:"prizeResults"`
	Since        int                 `json:"since"`
	Latest       []winResultResponse `json:"latest"`
}

type winResultResponse struct {
	Event string `json:"event"`
	Track string `json:"track"`
	Team  string `json:"team"`
	Place int    `json:"place"`
}

type categoryResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Short string `json:"short"`
}

type sectionResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Items any    `json:"items"`
}

type listingResponse struct {
	Categories []categoryResponse  `json:"categories"`
	Counts     map[string]int      `json:"counts"`
	Sections   []sectionResponse   `json:"sections"`
	TeamFinder *teamFinderResponse `json:"teamFinder"`
	Wins       *winsResponse       `json:"wins"`
	FromMisis  bool                `json:"fromMisis"`
}

type viewerVisit struct {
	SessionID   string    `json:"sessionId"`
	CheckedInAt time.Time `json:"checkedInAt"`
}

func viewerAttendance(a service.Activity) *viewerVisit {
	if a.Session == nil || a.Session.CheckedInAt == nil {
		return nil
	}
	return &viewerVisit{a.Session.ID, *a.Session.CheckedInAt}
}

func toActivityResponse(activity service.Activity) activityResponse {
	return activityResponse{
		ID:                activity.ID,
		Type:              activity.Type,
		Kind:              activity.Kind,
		Title:             activity.Title,
		Description:       activity.Description,
		Level:             activity.Level,
		Topic:             activity.Topic,
		Audience:          activity.Audience,
		Tags:              activity.Tags,
		Eyebrow:           activity.Eyebrow,
		Series:            activity.Series,
		Number:            activity.Number,
		Art:               activity.Art,
		Color:             activity.Color,
		Organizer:         activity.Organizer,
		Origin:            originResponse(activity.Origin),
		External:          activity.External,
		ExternalURL:       activity.ExternalURL,
		SourceName:        activity.SourceName,
		ClubID:            activity.ClubID,
		CourseID:          activity.CourseID,
		LessonNumber:      activity.LessonNumber,
		Course:            (*courseRefResponse)(activity.Course),
		Deadline:          activity.Deadline,
		DeadlineOn:        activity.DeadlineOn,
		StartsOn:          activity.StartsOn,
		TeamSize:          activity.TeamSize,
		Format:            activity.Format,
		StartLabel:        activity.StartLabel,
		Cover:             activity.Cover,
		Featured:          activity.Featured,
		SeatsLeft:         activity.SeatsLeft,
		RegistrationState: activity.RegistrationState,
		Session:           (*sessionResponse)(activity.Session),
		Viewer:            viewerResponse{Attendance: viewerAttendance(activity), Registration: (*viewerRegistrationResponse)(activity.Viewer.Registration), Saved: activity.Viewer.Saved, Planned: activity.Viewer.Saved},
		IsDemo:            activity.IsDemo,
	}
}

func toActivityDetailResponse(detail service.ActivityDetail) activityDetailResponse {
	return activityDetailResponse{
		activityResponse: toActivityResponse(detail.Activity),
		Sessions:         mapResponses(detail.Sessions, func(s domain.Session) sessionResponse { return sessionResponse(s) }),
		TeamFinder:       (*teamFinderResponse)(detail.TeamFinder),
		GuestPass:        detail.GuestPass,
	}
}

func toClubDetailResponse(detail service.ClubDetail) clubDetailResponse {
	return clubDetailResponse{
		clubResponse: clubResponse(detail.Club),
		NextEvent:    optionalResponse(detail.NextEvent, toActivityResponse),
	}
}

func toCourseSummaryResponse(course service.CourseSummary) courseSummaryResponse {
	return courseSummaryResponse{
		courseRefResponse: courseRefResponse(course.CourseRef),
		Art:               course.Art,
		Color:             course.Color,
		Topic:             course.Topic,
		Level:             course.Level,
		IsDemo:            course.IsDemo,
		EnrollmentOpen:    course.EnrollmentOpen,
		Enrolled:          course.Enrolled,
		NextLesson:        optionalResponse(course.NextLesson, toActivityResponse),
	}
}

func toCourseDetailResponse(course service.CourseDetail) courseDetailResponse {
	return courseDetailResponse{
		courseSummaryResponse: toCourseSummaryResponse(course.CourseSummary),
		About:                 course.About,
		Format:                course.Format,
		Semester:              course.Semester,
		PlatformURL:           course.PlatformURL,
		Tags:                  course.Tags,
		Progress:              courseProgressResponse(course.Progress),
		Lessons:               mapResponses(course.Lessons, toActivityResponse),
		PastLessons:           mapResponses(course.PastLessons, func(s service.PastLesson) pastLessonResponse { return pastLessonResponse(s) }),
		Homeworks:             mapResponses(course.Homeworks, toHomeworkResponse),
	}
}

func toListingResponse(listing service.Listing) listingResponse {
	return listingResponse{
		Categories: mapResponses(listing.Categories, func(c service.Category) categoryResponse { return categoryResponse(c) }),
		Counts:     listing.Counts,
		Sections:   mapResponses(listing.Sections, toSectionResponse),
		TeamFinder: (*teamFinderResponse)(listing.TeamFinder),
		Wins: optionalResponse(listing.Wins, func(w service.Wins) winsResponse {
			return winsResponse{
				SourceURL: w.SourceURL, PrizeResults: w.PrizeResults, Since: w.Since,
				Latest: mapResponses(w.Latest, func(r service.WinResult) winResultResponse { return winResultResponse(r) }),
			}
		}),
		FromMisis: listing.FromMisis,
	}
}

func toSectionResponse(s service.Section) sectionResponse {
	result := sectionResponse{ID: s.ID, Title: s.Title}
	switch s.ID {
	case "course":
		result.Items = mapResponses(s.Courses, toCourseSummaryResponse)
	case "club":
		result.Items = mapResponses(s.Clubs, func(c domain.Club) clubResponse { return clubResponse(c) })
	default:
		result.Items = mapResponses(s.Activities, toActivityResponse)
	}
	return result
}

func mapResponses[T, U any](items []T, mapItem func(T) U) []U {
	if items == nil {
		return nil
	}
	result := make([]U, len(items))
	for i, item := range items {
		result[i] = mapItem(item)
	}
	return result
}

func optionalResponse[T, U any](item *T, mapItem func(T) U) *U {
	if item == nil {
		return nil
	}
	result := mapItem(*item)
	return &result
}
