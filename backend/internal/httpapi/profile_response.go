package httpapi

import (
	"strconv"

	"github.com/Zusemar/coursesHack/backend/internal/service"
)

type profileResponse struct {
	ID             string   `json:"id"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
	Role           string   `json:"role"`
	Interests      []string `json:"interests"`
	Onboarded      bool     `json:"onboarded"`
	OnboardingStep string   `json:"onboardingStep"`
	FromMisis      bool     `json:"fromMisis"`
	University     string   `json:"university"`
}

func newProfileResponse(profile service.ProfileView) profileResponse {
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
	}
}
