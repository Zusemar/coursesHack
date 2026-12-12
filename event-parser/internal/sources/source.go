// Package sources collects candidates from external aggregators.
package sources

import (
	"context"
	"time"

	"github.com/Zusemar/coursesHack/event-parser/internal/domain"
)

const DefaultKind = "meetup"

type Batch struct {
	Events      []domain.Event
	Internships []domain.Internship
	Inactive    map[string]string // Explicit rejections by internship ID, never inferred from absence.
	Limited     bool
	Skipped     map[string]int
}

type Source interface {
	Name() string
	// Fetch returns a complete batch or an error. The window is [from, to).
	Fetch(ctx context.Context, from, to time.Time) (Batch, error)
}
