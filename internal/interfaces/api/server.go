package api

import (
	"jee-doubt-solver-backend/internal/application"
	"jee-doubt-solver-backend/internal/infrastructure"
	"jee-doubt-solver-backend/pkg/logger"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func withCORS(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		h(w, r)
	}
}

func NewRouter() *chi.Mux {
	// Initialize logger
	log := logger.NewFromEnv()

	userRepo := infrastructure.NewInMemoryUserRepository()
	otpRepo := infrastructure.NewOTPRepository()
	sessionRepo := infrastructure.NewInMemorySessionRepo()

	authService := application.NewAuthService(userRepo, otpRepo, sessionRepo)
	authHandler := NewAuthHandler(authService, log)

	subHandler := initSubjectHandler(log)
	chapHandler := initChapterHandler(log)

	r := chi.NewRouter()
	
	// Add logging middleware first
	r.Use(LoggingMiddleware(log))
	
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // Flutter Web dev origin
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", healthCheck)

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/signup-initiate", authHandler.signupInitiate)
		r.Post("/login", authHandler.login)
		r.Post("/verify-otp", authHandler.verifyOTP)
	})

	r.Get("/api/v1/subjects", subHandler.GetSubjectsByClass)
	r.Get("/api/v1/chapters", chapHandler.GetChaptersBySubject)
	r.Get("/api/v1/chapters/content", chapHandler.GetChapterContent)
	return r
}

func initSubjectHandler(log logger.Logger) *SubjectHandler {
	subjectRepo := infrastructure.NewSubjectRepo()
	subjectService := application.NewSubjectService(subjectRepo)
	subjectHandler := NewSubjectHandler(subjectService, log)

	return subjectHandler
}

func initChapterHandler(log logger.Logger) *ChapterHandler {
	chapterRepo := infrastructure.NewChapterRepo()
	chapterService := application.NewChapterService(chapterRepo)
	chapterHandler := NewChapterHandler(chapterService, log)

	return chapterHandler
}
