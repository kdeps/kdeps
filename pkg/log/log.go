// Package log provides structured JSON-capable logging for kdeps.
// It wraps log/slog with a package-level logger that supports:
//   - Log levels: DEBUG, INFO, WARN, ERROR
//   - Output formats: pretty (terminal) or JSON (production)
//   - Level control via CLI flags (--debug, --verbose) and env vars
package log

import (
	"log/slog"
	"os"

	"github.com/kdeps/kdeps/v3/pkg/infra/logging"
)

//nolint:gochecknoglobals // package-level logger
var logger *slog.Logger

// detailed is whether --verbose or --debug asked for more than the default.
//
//nolint:gochecknoglobals // set one time at startup, with the logger
var detailed bool

// Detailed reports whether --verbose or --debug is set: the log then has the
// lines of each step of a run, not only the line at its end.
func Detailed() bool { return detailed }

// Init initializes the package-level logger. Call once at startup.
// debug sets level to DEBUG. verbose sets level to INFO.
// Neither set defaults to WARN (only warnings and errors shown).
func Init(debug, verbose bool) {
	detailed = debug || verbose
	level := resolveLogLevel(debug, verbose)
	logger = newLogger(level, debug)
	// The engine, model servers and permission notices log through
	// slog.Default: give it kdeps's format (pretty, or JSON with
	// KDEPS_LOG_FORMAT=json) in place of Go's "2026/01/02 15:04:05 WARN"
	// lines, at info level so their progress lines still show.
	defaultLevel := slog.LevelInfo
	if debug {
		defaultLevel = slog.LevelDebug
	}
	slog.SetDefault(newLogger(defaultLevel, debug))
}

// newLogger is a logger at level in the format KDEPS_LOG_FORMAT names.
func newLogger(level slog.Level, debug bool) *slog.Logger {
	if logging.JSONFormat() {
		return newJSONLogger(level)
	}
	return newPrettyPackageLogger(level, debug)
}

func resolveLogLevel(debug, verbose bool) slog.Level {
	if debug {
		return slog.LevelDebug
	}
	if verbose {
		return slog.LevelInfo
	}
	return slog.LevelWarn
}

func newJSONLogger(level slog.Level) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level}
	return slog.New(slog.NewJSONHandler(os.Stderr, opts))
}

func newPrettyPackageLogger(level slog.Level, debug bool) *slog.Logger {
	opts := &logging.PrettyHandlerOptions{
		Level:      level,
		AddSource:  debug,
		TimeFormat: "15:04:05.000",
		Indent:     "  ",
	}
	handler := logging.NewPrettyHandler(os.Stderr, opts)
	return slog.New(handler)
}

func ensure() *slog.Logger {
	if logger == nil {
		Init(false, false)
	}
	return logger
}

// Info logs an info message.
func Info(msg string, args ...any) { ensure().Info(msg, args...) }

// Warn logs a warning message.
func Warn(msg string, args ...any) { ensure().Warn(msg, args...) }

// Error logs an error message.
func Error(msg string, args ...any) { ensure().Error(msg, args...) }
