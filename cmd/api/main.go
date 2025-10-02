package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/mvial/dvhpro-backend/config"
	"github.com/mvial/dvhpro-backend/internal/adapters/database/supabase"
	httpAdapter "github.com/mvial/dvhpro-backend/internal/adapters/http"
)

func main() {
	// Configurar logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Msg("Starting DVH Backend API...")

	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Configurar nivel de log
	level, err := zerolog.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Crear contexto para inicialización
	ctx := context.Background()

	// Conectar a base de datos
	log.Info().Msg("Connecting to database...")
	db, err := supabase.NewConnection(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	log.Info().Msg("Database connected successfully")

	// Crear servidor HTTP
	server := httpAdapter.NewServer(cfg, db)

	// Crear HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      server.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Canal para errores del servidor
	serverErrors := make(chan error, 1)

	// Iniciar servidor en goroutine
	go func() {
		log.Info().Str("addr", httpServer.Addr).Msg("Starting HTTP server")
		serverErrors <- httpServer.ListenAndServe()
	}()

	// Canal para señales de interrupción
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Bloquear hasta recibir señal o error
	select {
	case err := <-serverErrors:
		log.Fatal().Err(err).Msg("Server error")

	case sig := <-shutdown:
		log.Info().Str("signal", sig.String()).Msg("Starting shutdown")

		// Contexto con timeout para shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Shutdown graceful
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("Error during shutdown")
			if err := httpServer.Close(); err != nil {
				log.Fatal().Err(err).Msg("Could not stop server gracefully")
			}
		}
	}

	log.Info().Msg("Server stopped")
}
