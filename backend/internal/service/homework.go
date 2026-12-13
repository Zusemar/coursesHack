package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Zusemar/coursesHack/backend/internal/domain"
)

type homeworkReader interface {
	CourseHomework(context.Context, int64, string) ([]domain.Homework, error)
	OpenHomework(context.Context, int64) ([]domain.Homework, error)
}

func (s *Catalog) Homework(ctx context.Context, viewerID int64, id string) (domain.Homework, error) {
	return s.repository.LoadHomework(ctx, viewerID, id)
}

func (s *Catalog) SubmitHomework(ctx context.Context, viewerID int64, id, answer string) (domain.Homework, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" || strings.ContainsRune(answer, 0) || utf8.RuneCountInString(answer) > 4000 {
		return domain.Homework{}, domain.ErrInvalidAnswer
	}
	return s.repository.SaveSubmission(ctx, viewerID, id, answer)
}
