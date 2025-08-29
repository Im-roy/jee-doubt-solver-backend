package api

import (
	"encoding/json"
	"jee-doubt-solver-backend/internal/domain"
	"jee-doubt-solver-backend/pkg/logger"
	"net/http"
)

type ChapterHandler struct {
	svc    domain.ChapterService
	logger logger.Logger
}

func NewChapterHandler(svc domain.ChapterService, logger logger.Logger) *ChapterHandler {
	return &ChapterHandler{svc: svc, logger: logger}
}

func (h *ChapterHandler) GetChaptersBySubject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "Get chapters by subject request started",
		logger.String("endpoint", "/api/v1/chapters"),
	)
	
	class := r.URL.Query().Get("class")
	subject := r.URL.Query().Get("subject")

	if class == "" || subject == "" {
		h.logger.Error(ctx, "Missing required query parameters",
			logger.String("query_params", r.URL.RawQuery),
			logger.String("class", class),
			logger.String("subject", subject),
		)
		http.Error(w, "Missing query params", http.StatusBadRequest)
		return
	}

	h.logger.Info(ctx, "Processing get chapters request",
		logger.String("class", class),
		logger.String("subject", subject),
	)

	resp, err := h.svc.GetChaptersBySubject(ctx, class, subject)
	if err != nil {
		h.logger.Error(ctx, "Failed to fetch chapters",
			logger.String("error", err.Error()),
			logger.String("class", class),
			logger.String("subject", subject),
		)
		http.Error(w, "Failed to fetch chapters", http.StatusInternalServerError)
		return
	}

	h.logger.Info(ctx, "Successfully fetched chapters",
		logger.String("class", class),
		logger.String("subject", subject),
		logger.Int("chapters_count", len(resp.Chapters)),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *ChapterHandler) GetChapterContent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "Get chapter content request started",
		logger.String("endpoint", "/api/v1/chapters/content"),
	)
	
	// Extract chapter_id from URL path
	chapterID := r.URL.Query().Get("chapter_id")
	class := r.URL.Query().Get("class")

	if chapterID == "" || class == "" {
		h.logger.Error(ctx, "Missing required query parameters",
			logger.String("query_params", r.URL.RawQuery),
			logger.String("chapter_id", chapterID),
			logger.String("class", class),
		)
		http.Error(w, "Missing chapter_id or class parameter", http.StatusBadRequest)
		return
	}

	h.logger.Info(ctx, "Processing get chapter content request",
		logger.String("chapter_id", chapterID),
		logger.String("class", class),
	)

	content, err := h.svc.GetChapterContent(ctx, chapterID, class)
	if err != nil {
		h.logger.Error(ctx, "Failed to fetch chapter content",
			logger.String("error", err.Error()),
			logger.String("chapter_id", chapterID),
			logger.String("class", class),
		)
		
		// Return appropriate error status based on error type
		if err == domain.ErrInvalidInput {
			http.Error(w, "Invalid input parameters", http.StatusBadRequest)
		} else {
			http.Error(w, "Chapter content not found", http.StatusNotFound)
		}
		return
	}

	h.logger.Info(ctx, "Successfully fetched chapter content",
		logger.String("chapter_id", chapterID),
		logger.String("class", class),
		logger.String("chapter_name", content.Name),
		logger.String("subject", content.Subject),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}
