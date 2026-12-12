package httpapi

import (
	"time"

	"github.com/Zusemar/coursesHack/backend/internal/catalog"
)

type registrationResponse struct {
	ID         string    `json:"id"`
	ActivityID string    `json:"activityId"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

type savedActivityResponse struct {
	ActivityID string    `json:"activityId"`
	SavedAt    time.Time `json:"savedAt"`
}

type enrollmentResponse struct {
	CourseID string `json:"courseId"`
	Enrolled bool   `json:"enrolled"`
}

type removedLinkResponse struct {
	OK bool `json:"ok"`
}

type myCourseResponse struct {
	catalog.CourseSummary
	Progress     catalog.CourseProgress `json:"progress"`
	OpenHomework int                    `json:"openHomework"`
}

func myCourseResponses(courses []catalog.MyCourse) []myCourseResponse {
	responses := make([]myCourseResponse, len(courses))
	for i, course := range courses {
		responses[i] = myCourseResponse{
			CourseSummary: course.CourseSummary,
			Progress:      course.Progress,
			OpenHomework:  course.OpenHomework,
		}
	}
	return responses
}
