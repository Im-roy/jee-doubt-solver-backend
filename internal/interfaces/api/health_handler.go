package api

import (
	"encoding/json"
	"net/http"

	"jee-doubt-solver-backend/pkg/logger"
)

func healthCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	// Get logger from context if available
	if log, ok := ctx.Value("logger").(logger.Logger); ok {
		log.Info(ctx, "Health check request",
			logger.String("endpoint", "/health"),
			logger.String("method", r.Method),
		)
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
