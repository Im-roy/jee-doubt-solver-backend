package domain

import "context"

type Chapter struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
}

type ChapterListResponse struct {
	Class    string    `json:"class"`
	Subject  string    `json:"subject"`
	Chapters []Chapter `json:"chapters"`
}

// New models for chapter content
type Formula struct {
	Name        string `json:"name"`
	Formula     string `json:"formula"`
	Description string `json:"description"`
}

type Example struct {
	Question    string `json:"question"`
	Solution    string `json:"solution"`
	Explanation string `json:"explanation"`
}

type PracticeQuestion struct {
	ID              string   `json:"id"`
	Question        string   `json:"question"`
	Options         []string `json:"options"`
	CorrectAnswer   string   `json:"correct_answer"`
	Explanation     string   `json:"explanation"`
}

type ChapterContent struct {
	Overview         string            `json:"overview"`
	KeyConcepts      []string          `json:"key_concepts"`
	Formulas         []Formula         `json:"formulas"`
	Examples         []Example         `json:"examples"`
	PracticeQuestions []PracticeQuestion `json:"practice_questions"`
	Summary          string            `json:"summary"`
}

type ChapterMetadata struct {
	DifficultyLevel  string   `json:"difficulty_level"`
	EstimatedTime    string   `json:"estimated_time"`
	Prerequisites    []string `json:"prerequisites"`
	RelatedChapters  []string `json:"related_chapters"`
}

type ChapterContentResponse struct {
	ChapterID string           `json:"chapter_id"`
	Class     string           `json:"class"`
	Subject   string           `json:"subject"`
	Name      string           `json:"name"`
	Content   ChapterContent   `json:"content"`
	Metadata  ChapterMetadata  `json:"metadata"`
}

type ChapterRepository interface {
	GetChaptersBySubject(ctx context.Context, class, subject string) ([]Chapter, error)
	GetChapterContent(ctx context.Context, chapterID, class string) (*ChapterContentResponse, error)
}

type ChapterService interface {
	GetChaptersBySubject(ctx context.Context, class, subject string) (*ChapterListResponse, error)
	GetChapterContent(ctx context.Context, chapterID, class string) (*ChapterContentResponse, error)
}
