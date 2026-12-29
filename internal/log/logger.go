// Package log constructs structured loggers for GitWatch services.
package log

import (
	"log/slog"
	"os"
	"strings"

	"github.com/debangshu919/gitwatch/internal/config"
)

// New returns a slog logger configured from shared environment settings.
func New(cfg config.EnvVars, service string) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if strings.EqualFold(cfg.LogFormat, "json") {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler).With("service", service, "env", cfg.Env)
}
