package http

import (
	"github.com/go-chi/chi/v5"

	"github.com/mvial/dvhpro-backend/config"
	"github.com/mvial/dvhpro-backend/internal/adapters/database/supabase"
	"github.com/mvial/dvhpro-backend/internal/adapters/http/handlers"
	"github.com/mvial/dvhpro-backend/internal/adapters/http/middleware"
)

type Server struct {
	config *config.Config
	db     *supabase.Connection
	router *chi.Mux
}

func NewServer(cfg *config.Config, db *supabase.Connection) *Server {
	s := &Server{
		config: cfg,
		db:     db,
		router: chi.NewRouter(),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(middleware.CORS())
	s.router.Use(middleware.Logger())
	s.router.Use(middleware.Recoverer())
}

func (s *Server) setupRoutes() {
	// Health check
	healthHandler := handlers.NewHealthHandler(s.db)
	s.router.Get("/health", healthHandler.Check)

	// API v1 routes (implementar en Fase 2)
	s.router.Route("/api/v1", func(r chi.Router) {
		// Aquí irán las rutas de la API
	})
}

func (s *Server) Router() *chi.Mux {
	return s.router
}
