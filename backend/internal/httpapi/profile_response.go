package httpapi

import (
	"strconv"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type instituteResponse struct {
	ID    string `json:"id"`
	Short string `json:"short"`
	Title string `json:"title"`
}

func newInstituteResponse(institute domain.Institute) instituteResponse {
	return instituteResponse{ID: institute.ID, Short: institute.Short, Title: institute.Title}
}

type profileResponse struct {
	ID             string             `json:"id"`
	FirstName      string             `json:"firstName"`
	LastName       string             `json:"lastName"`
	Role           string             `json:"role"`
	Interests      []string           `json:"interests"`
	Onboarded      bool               `json:"onboarded"`
	OnboardingStep string             `json:"onboardingStep"`
	FromMisis      bool               `json:"fromMisis"`
	University     string             `json:"university"`
	Institute      *instituteResponse `json:"institute"`
	Group          string             `json:"group"`
}

func newProfileResponse(profile service.ProfileView) profileResponse {
	var institute *instituteResponse
	if profile.Education.Institute != nil {
		response := newInstituteResponse(*profile.Education.Institute)
		institute = &response
	}
	return profileResponse{
		ID:             strconv.FormatInt(profile.ID, 10),
		FirstName:      profile.FirstName,
		LastName:       profile.LastName,
		Role:           profile.Role,
		Interests:      profile.Interests,
		Onboarded:      profile.Onboarded(),
		OnboardingStep: string(profile.OnboardingStep),
		FromMisis:      profile.Education.FromMisis,
		University:     profile.Education.University,
		Institute:      institute,
		Group:          profile.Education.Group,
	}
}
