package application

import (
	"context"
	"jee-doubt-solver-backend/internal/domain"
)

type subjectService struct {
	repo domain.SubjectRepository
}

func NewSubjectService(repo domain.SubjectRepository) domain.SubjectService {
	return &subjectService{repo: repo}
}

func (s *subjectService) GetSubjectsByClass(ctx context.Context, class string) (*domain.SubjectListResponse, error) {
	subjects, err := s.repo.GetSubjectsByClass(ctx, class)
	if err != nil {
		return nil, err
	}

	return &domain.SubjectListResponse{
		Class:    class,
		Subjects: subjects,
	}, nil
}
