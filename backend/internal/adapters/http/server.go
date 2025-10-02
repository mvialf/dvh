package http

import (
	"github.com/go-chi/chi/v5"

	"github.com/mvial/dvhpro-backend/config"
	"github.com/mvial/dvhpro-backend/internal/adapters/database/supabase"
	"github.com/mvial/dvhpro-backend/internal/adapters/http/handlers"
	"github.com/mvial/dvhpro-backend/internal/adapters/http/middleware"
	"github.com/mvial/dvhpro-backend/internal/application/services"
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

	// Inicializar repositories
	precioRepo := supabase.NewSupabasePrecioRepository(s.db.Pool)
	clienteRepo := supabase.NewSupabaseClienteRepository(s.db.Pool)
	cotizacionRepo := supabase.NewSupabaseCotizacionRepository(s.db.Pool)

	// Inicializar services
	precioService := services.NewPrecioService(precioRepo)
	clienteService := services.NewClienteService(clienteRepo)
	cotizacionService := services.NewCotizacionService(cotizacionRepo, precioRepo, clienteRepo)

	// Inicializar handlers
	precioHandler := handlers.NewPrecioHandler(precioService)
	clienteHandler := handlers.NewClienteHandler(clienteService)
	cotizacionHandler := handlers.NewCotizacionHandler(cotizacionService)

	// API v1 routes
	s.router.Route("/api/v1", func(r chi.Router) {
		// Rutas de precios
		r.Get("/precios/vidrios", precioHandler.GetVidrios)
		r.Get("/precios/separadores", precioHandler.GetSeparadores)
		r.Get("/precios/pulidos", precioHandler.GetPulidos)
		r.Get("/precios/sellos", precioHandler.GetSellos)

		// Rutas de clientes
		r.Post("/clientes", clienteHandler.Create)
		r.Get("/clientes", clienteHandler.List)
		r.Get("/clientes/{id}", clienteHandler.GetByID)
		r.Put("/clientes/{id}", clienteHandler.Update)

		// Rutas de cotizaciones
		r.Post("/cotizaciones", cotizacionHandler.Create)
		r.Get("/cotizaciones", cotizacionHandler.List)
		r.Get("/cotizaciones/{id}", cotizacionHandler.GetByID)
	})
}

func (s *Server) Router() *chi.Mux {
	return s.router
}
