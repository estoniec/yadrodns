package main

import (
	"log/slog"
	"os"
	"strings"

	"dnsmanager/dnsctl/internal/app"
)

func main() {
	var level slog.LevelVar
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: &level})).
		With("component", "dnsctl")
	slog.SetDefault(logger)
	if value := strings.TrimSpace(os.Getenv("LOG_LEVEL")); value != "" {
		if err := level.UnmarshalText([]byte(value)); err != nil {
			slog.Warn("invalid LOG_LEVEL, using INFO", "value", value, "error", err)
		}
	}

	if err := app.Run(); err != nil {
		slog.Error("command failed", "error", err)
		os.Exit(1)
	}
}
