package application

import (
	"context"
	"jee-doubt-solver-backend/internal/domain"
)

type ChapterService struct {
	repo domain.ChapterRepository
}

func NewChapterService(repo domain.ChapterRepository) *ChapterService {
	return &ChapterService{repo: repo}
}

func (s *ChapterService) GetChaptersBySubject(ctx context.Context, class, subject string) (*domain.ChapterListResponse, error) {
	chapters, err := s.repo.GetChaptersBySubject(ctx, class, subject)
	if err != nil {
		return nil, err
	}

	return &domain.ChapterListResponse{
		Class:    class,
		Subject:  subject,
		Chapters: chapters,
	}, nil
}

func (s *ChapterService) GetChapterContent(ctx context.Context, chapterID, class string) (*domain.ChapterContentResponse, error) {
	// Validate inputs
	if chapterID == "" {
		return nil, domain.ErrInvalidInput
	}
	if class == "" {
		return nil, domain.ErrInvalidInput
	}

	// Get chapter content from repository
	content, err := s.repo.GetChapterContent(ctx, chapterID, class)
	if err != nil {
		return nil, err
	}

	return content, nil
}
