package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"jee-doubt-solver-backend/internal/domain"
	"os"
	"strings"
)

type ChapterRepo struct {
	chaptersData map[string]interface{}
	contentData  map[string]interface{}
}

func NewChapterRepo() *ChapterRepo {
	repo := &ChapterRepo{}
	repo.loadChaptersData()
	repo.loadContentData()
	return repo
}

func (r *ChapterRepo) loadChaptersData() {
	data, err := os.ReadFile("data/chapters.json")
	if err != nil {
		fmt.Printf("Error reading chapters.json: %v\n", err)
		return
	}

	err = json.Unmarshal(data, &r.chaptersData)
	if err != nil {
		fmt.Printf("Error unmarshaling chapters.json: %v\n", err)
		return
	}
}

func (r *ChapterRepo) loadContentData() {
	data, err := os.ReadFile("data/chapter_content.json")
	if err != nil {
		fmt.Printf("Error reading chapter_content.json: %v\n", err)
		return
	}

	err = json.Unmarshal(data, &r.contentData)
	if err != nil {
		fmt.Printf("Error unmarshaling chapter_content.json: %v\n", err)
		return
	}
}

func (r *ChapterRepo) GetChaptersBySubject(ctx context.Context, class, subject string) ([]domain.Chapter, error) {
	classData, ok := r.chaptersData[class].(map[string]interface{})
	if !ok {
		return nil, errors.New("class not found")
	}

	subjectData, ok := classData[strings.ToLower(subject)].([]interface{})
	if !ok {
		return nil, errors.New("subject not found")
	}

	var chapters []domain.Chapter
	for _, ch := range subjectData {
		chapterMap, ok := ch.(map[string]interface{})
		if !ok {
			continue
		}

		chapter := domain.Chapter{
			ID:               getString(chapterMap, "id"),
			Name:             getString(chapterMap, "name"),
			ShortDescription: getString(chapterMap, "short_description"),
		}
		chapters = append(chapters, chapter)
	}

	return chapters, nil
}

func (r *ChapterRepo) GetChapterContent(ctx context.Context, chapterID, class string) (*domain.ChapterContentResponse, error) {
	classData, ok := r.contentData[class].(map[string]interface{})
	if !ok {
		return nil, errors.New("class not found")
	}

	// Search through all subjects in the class
	for subject, subjectData := range classData {
		subjectMap, ok := subjectData.(map[string]interface{})
		if !ok {
			continue
		}

		chapterData, ok := subjectMap[chapterID].(map[string]interface{})
		if ok {
			return r.parseChapterContent(chapterData, chapterID, class, subject)
		}
	}

	return nil, errors.New("chapter not found")
}

func (r *ChapterRepo) parseChapterContent(chapterData map[string]interface{}, chapterID, class, subject string) (*domain.ChapterContentResponse, error) {
	// Parse content section
	contentMap, ok := chapterData["content"].(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid content format")
	}

	// Parse formulas
	var formulas []domain.Formula
	if formulasData, ok := contentMap["formulas"].([]interface{}); ok {
		for _, f := range formulasData {
			if formulaMap, ok := f.(map[string]interface{}); ok {
				formula := domain.Formula{
					Name:        getString(formulaMap, "name"),
					Formula:     getString(formulaMap, "formula"),
					Description: getString(formulaMap, "description"),
				}
				formulas = append(formulas, formula)
			}
		}
	}

	// Parse examples
	var examples []domain.Example
	if examplesData, ok := contentMap["examples"].([]interface{}); ok {
		for _, e := range examplesData {
			if exampleMap, ok := e.(map[string]interface{}); ok {
				example := domain.Example{
					Question:    getString(exampleMap, "question"),
					Solution:    getString(exampleMap, "solution"),
					Explanation: getString(exampleMap, "explanation"),
				}
				examples = append(examples, example)
			}
		}
	}

	// Parse practice questions
	var practiceQuestions []domain.PracticeQuestion
	if questionsData, ok := contentMap["practice_questions"].([]interface{}); ok {
		for _, q := range questionsData {
			if questionMap, ok := q.(map[string]interface{}); ok {
				options := getStringSlice(questionMap, "options")
				question := domain.PracticeQuestion{
					ID:            getString(questionMap, "id"),
					Question:      getString(questionMap, "question"),
					Options:       options,
					CorrectAnswer: getString(questionMap, "correct_answer"),
					Explanation:   getString(questionMap, "explanation"),
				}
				practiceQuestions = append(practiceQuestions, question)
			}
		}
	}

	// Parse key concepts
	keyConcepts := getStringSlice(contentMap, "key_concepts")

	// Parse metadata
	metadataMap, ok := chapterData["metadata"].(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid metadata format")
	}

	prerequisites := getStringSlice(metadataMap, "prerequisites")
	relatedChapters := getStringSlice(metadataMap, "related_chapters")

	content := domain.ChapterContent{
		Overview:          getString(contentMap, "overview"),
		KeyConcepts:       keyConcepts,
		Formulas:          formulas,
		Examples:          examples,
		PracticeQuestions: practiceQuestions,
		Summary:           getString(contentMap, "summary"),
	}

	metadata := domain.ChapterMetadata{
		DifficultyLevel: getString(metadataMap, "difficulty_level"),
		EstimatedTime:   getString(metadataMap, "estimated_time"),
		Prerequisites:   prerequisites,
		RelatedChapters: relatedChapters,
	}

	return &domain.ChapterContentResponse{
		ChapterID: chapterID,
		Class:     class,
		Subject:   subject,
		Name:      getString(chapterData, "name"),
		Content:   content,
		Metadata:  metadata,
	}, nil
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

func getStringSlice(data map[string]interface{}, key string) []string {
	if val, ok := data[key].([]interface{}); ok {
		var result []string
		for _, item := range val {
			if str, ok := item.(string); ok {
				result = append(result, str)
			}
		}
		return result
	}
	return []string{}
}
