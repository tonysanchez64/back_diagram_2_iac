package logger

import (
	"log/slog"
	"os"
)

// New initializes and returns a structured *slog.Logger instance.
// If env is "prod", it uses JSON format. Otherwise, it uses a human-readable Text format.
func New(env string) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	if env == "prod" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}
