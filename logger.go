package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
)

func logger() *slog.Logger {
	w := os.Stderr

	// Create a new logger
	logger := slog.New(tint.NewHandler(w, nil))

	// Set global logger with custom options
	slog.SetDefault(slog.New(
		tint.NewHandler(w, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.Kitchen,
		}),
	))

	return logger
}
