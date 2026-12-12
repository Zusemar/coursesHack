package httpapi

import (
	"encoding/json"
	"mime"
	"net/http"
	"time"
)

const requestTimeout = 3 * time.Second

func strictJSONDecoder(w http.ResponseWriter, r *http.Request, limit int64) (*json.Decoder, bool) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeAPIError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Отправьте данные как application/json")
		return nil, false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	return decoder, true
}

type interestsRequest struct {
	Interests []string `json:"interests"`
}

type onboardingStepRequest struct {
	Step string `json:"step"`
	interestsRequest
}

type onboardingRequest struct {
	Skip bool `json:"skip"`
	educationRequest
	interestsRequest
}

type recommendationFeedbackRequest struct {
	Action string `json:"action"`
}
