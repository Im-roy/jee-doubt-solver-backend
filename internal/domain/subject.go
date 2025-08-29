package domain

import "context"

type SubjectInfo struct {
	Name         string `json:"name"`
	ImageURL     string `json:"image_url"`
	ChapterCount int    `json:"chapter_count"`
}

type SubjectListResponse struct {
	Class    string        `json:"class"`
	Subjects []SubjectInfo `json:"subjects"`
}

// Repository Interface
type SubjectRepository interface {
	GetSubjectsByClass(ctx context.Context, class string) ([]SubjectInfo, error)
}

// Service Interface
type SubjectService interface {
	GetSubjectsByClass(ctx context.Context, class string) (*SubjectListResponse, error)
}
