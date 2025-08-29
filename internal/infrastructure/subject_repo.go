package infrastructure

import (
	"context"
	"jee-doubt-solver-backend/internal/domain"
)

type subjectRepo struct{}

func NewSubjectRepo() domain.SubjectRepository {
	return &subjectRepo{}
}

func (r *subjectRepo) GetSubjectsByClass(ctx context.Context, class string) ([]domain.SubjectInfo, error) {
	subjectIcons := map[string]string{
		"Physics":   "https://cdn.yoursite.com/icons/physics.png",
		"Chemistry": "https://cdn.yoursite.com/icons/chemistry.png",
		"Math":      "https://cdn.yoursite.com/icons/math.png",
	}

	mockData := []domain.SubjectInfo{
		{
			Name:         "Physics",
			ImageURL:     subjectIcons["Physics"],
			ChapterCount: 15,
		},
		{
			Name:         "Chemistry",
			ImageURL:     subjectIcons["Chemistry"],
			ChapterCount: 14,
		},
		{
			Name:         "Math",
			ImageURL:     subjectIcons["Math"],
			ChapterCount: 16,
		},
	}

	return mockData, nil
}
