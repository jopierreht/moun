package common

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func InitLogger() {
	// Pretty console output for development
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}

	Log = zerolog.New(output).
		With().
		Timestamp().
		Caller().
		Logger()

	// Set global log level
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if os.Getenv("DEBUG") == "true" {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}
}

// Helper functions for common logging patterns
func LogInfo(format string, args ...interface{}) {
	Log.Info().Msgf(format, args...)
}

func LogError(err interface{}, format string, args ...interface{}) {
	if e, ok := err.(error); ok {
		Log.Error().Err(e).Msgf(format, args...)
	} else {
		Log.Error().Msgf(format, args...)
	}
}

func LogDebug(format string, args ...interface{}) {
	Log.Debug().Msgf(format, args...)
}

func LogWarn(format string, args ...interface{}) {
	Log.Warn().Msgf(format, args...)
}

