// Package logx installs nayuta's unified logging: slog JSON lines.
package logx

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// New returns the app's logger shape: JSON on w at the given level.
func New(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

// Init sets the slog default logger. JSON goes to stderr; when dir is
// non-empty it also appends to nayuta.log there. The level comes from
// $NAYUTA_LOG (debug|info|warn|error), info by default.
func Init(dir string) {
	w := io.Writer(os.Stderr)
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err == nil {
			if f, err := os.OpenFile(filepath.Join(dir, "nayuta.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
				w = io.MultiWriter(os.Stderr, f)
			}
		}
	}
	slog.SetDefault(New(w, levelFromEnv()))
}

func levelFromEnv() slog.Level {
	switch strings.ToLower(os.Getenv("NAYUTA_LOG")) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
