// Package logger はロギング機能を提供します。
package logger

import (
	"log/slog"
	"os"
)

// NewLogger は新しいロガーを作成します。
func NewLogger(level string) *slog.Logger {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
}

// NewDefaultLogger はデフォルトのロガーを作成します。
func NewDefaultLogger() *slog.Logger {
	return NewLogger("info")
}
