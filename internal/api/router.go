package api

import (
	"github.com/elephantatech/archive-search/internal/api/handlers"
	"github.com/elephantatech/archive-search/internal/auth"
	"github.com/elephantatech/archive-search/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(cfg *config.Config, authService *auth.Service) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(LoggerMiddleware)
	r.Use(CORSMiddleware)

	authHandler := handlers.NewAuthHandler(authService)

	// Public routes
	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(cfg.JWTSecret))
		r.Get("/api/auth/me", authHandler.Me)

		// Document, search, and chat routes will be added in later phases
	})

	return r
}
