package api

import (
	"encoding/json"
	"jee-doubt-solver-backend/internal/domain"
	"jee-doubt-solver-backend/pkg/logger"
	"net/http"
)

type SubjectHandler struct {
	svc    domain.SubjectService
	logger logger.Logger
}

func NewSubjectHandler(svc domain.SubjectService, logger logger.Logger) *SubjectHandler {
	return &SubjectHandler{svc: svc, logger: logger}
}

func (h *SubjectHandler) GetSubjectsByClass(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.logger.Info(ctx, "Get subjects by class request started",
		logger.String("endpoint", "/api/v1/subjects"),
	)
	
	class := r.URL.Query().Get("class")
	if class == "" {
		h.logger.Error(ctx, "Missing class query parameter",
			logger.String("query_params", r.URL.RawQuery),
		)
		http.Error(w, "Missing 'class' query param", http.StatusBadRequest)
		return
	}

	h.logger.Info(ctx, "Processing get subjects request",
		logger.String("class", class),
	)

	resp, err := h.svc.GetSubjectsByClass(ctx, class)
	if err != nil {
		h.logger.Error(ctx, "Failed to fetch subjects",
			logger.String("error", err.Error()),
			logger.String("class", class),
		)
		http.Error(w, "Failed to fetch subjects", http.StatusInternalServerError)
		return
	}

	h.logger.Info(ctx, "Successfully fetched subjects",
		logger.String("class", class),
		logger.Int("subjects_count", len(resp.Subjects)),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
