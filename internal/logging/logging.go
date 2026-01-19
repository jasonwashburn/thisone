// Package logging provides structured logging helpers for the service.
package logging

import (
	"log/slog"
	"os"
)

// NewLogger returns a structured logger configured for the service.
func NewLogger() *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{})
	return slog.New(handler)
}
