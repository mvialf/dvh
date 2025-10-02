package logger

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// InitLogger inicializa el logger global
func InitLogger(level string) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// Pretty logging en desarrollo
	env := os.Getenv("ENV")
	if env == "development" || env == "" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Configurar nivel de log
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)
}

// Info retorna un event de nivel info
func Info() *zerolog.Event {
	return log.Info()
}

// Error retorna un event de nivel error
func Error() *zerolog.Event {
	return log.Error()
}

// Debug retorna un event de nivel debug
func Debug() *zerolog.Event {
	return log.Debug()
}

// Warn retorna un event de nivel warning
func Warn() *zerolog.Event {
	return log.Warn()
}

// Fatal retorna un event de nivel fatal (termina la aplicación)
func Fatal() *zerolog.Event {
	return log.Fatal()
}
