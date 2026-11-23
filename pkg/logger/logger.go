// Package logger is a thin wrapper over log/slog with the call style used across the project:
//
//	logger.Base().Info("message", logger.SetString("key", "v"), logger.SetError(err))
//	l := logger.From(ctx) // request-scoped logger with requestId, method, path
package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/OshanDAS/collina-api/pkg/config"
)

// Field is a single structured log attribute.
type Field = slog.Attr

// Logger wraps slog.Logger with Fatal and field helpers.
type Logger struct {
	*slog.Logger
}

type ctxKey struct{}

var base = &Logger{Logger: slog.Default()}

// Setup builds the base logger. JSON output by default; "text" is easier to read locally.
func Setup(serviceName, version string, conf config.LogConfiguration) {
	opts := &slog.HandlerOptions{Level: parseLevel(conf.Level)}
	var h slog.Handler
	if strings.EqualFold(conf.Format, "text") {
		h = slog.NewTextHandler(os.Stdout, opts)
	} else {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	base = &Logger{Logger: slog.New(h).With(slog.String("service", serviceName), slog.String("version", version))}
	slog.SetDefault(base.Logger)
}

// Base returns the process-wide logger.
func Base() *Logger { return base }

// With stores a logger in the context.
func With(ctx context.Context, l *Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// From returns the request-scoped logger, or the base logger when none is set.
func From(ctx context.Context) *Logger {
	if ctx != nil {
		if l, ok := ctx.Value(ctxKey{}).(*Logger); ok {
			return l
		}
	}
	return base
}

// With returns a child logger with extra fields.
func (l *Logger) With(fields ...Field) *Logger {
	args := make([]any, len(fields))
	for i, f := range fields {
		args[i] = f
	}
	return &Logger{Logger: l.Logger.With(args...)}
}

func (l *Logger) Debug(msg string, fields ...Field) { l.log(slog.LevelDebug, msg, fields) }
func (l *Logger) Info(msg string, fields ...Field)  { l.log(slog.LevelInfo, msg, fields) }
func (l *Logger) Warn(msg string, fields ...Field)  { l.log(slog.LevelWarn, msg, fields) }
func (l *Logger) Error(msg string, fields ...Field) { l.log(slog.LevelError, msg, fields) }

// Fatal logs at error level and exits the process.
func (l *Logger) Fatal(msg string, fields ...Field) {
	l.log(slog.LevelError, msg, fields)
	os.Exit(1)
}

func (l *Logger) log(level slog.Level, msg string, fields []Field) {
	l.Logger.LogAttrs(context.Background(), level, msg, fields...)
}

func SetString(key, value string) Field      { return slog.String(key, value) }
func SetInt(key string, value int) Field     { return slog.Int(key, value) }
func SetInt64(key string, value int64) Field { return slog.Int64(key, value) }
func SetBool(key string, value bool) Field   { return slog.Bool(key, value) }
func SetData(key string, value any) Field    { return slog.Any(key, value) }

// SetError adds the error under "error"; nil errors are logged as empty.
func SetError(err error) Field {
	if err == nil {
		return slog.String("error", "")
	}
	return slog.String("error", err.Error())
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
