package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Init initializes the global logger settings
func Init(env string) {
	// Set time format
	zerolog.TimeFieldFormat = time.RFC3339

	// Log level based on environment
	switch env {
	case "production":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
		log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
	default:
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		// Beautiful console logger for development
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: "2006-01-02 15:04:05",
		})
	}
}

// Info logs info message
func Info(format string, v ...interface{}) {
	log.Info().Msgf(format, v...)
}

// Debug logs debug message
func Debug(format string, v ...interface{}) {
	log.Debug().Msgf(format, v...)
}

// Warn logs warn message
func Warn(format string, v ...interface{}) {
	log.Warn().Msgf(format, v...)
}

// Error logs error message with error interface
func Error(err error, format string, v ...interface{}) {
	log.Error().Err(err).Msgf(format, v...)
}

// Fatal logs fatal message and exits
func Fatal(err error, format string, v ...interface{}) {
	log.Fatal().Err(err).Msgf(format, v...)
}
