package logger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func Setup(level string) (*slog.Logger, error) {
	parsedLevel, err := parseLevel(level)
	if err != nil {
		return nil, err
	}

	log := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: parsedLevel,
		}),
	)

	slog.SetDefault(log)

	return log, nil
}

func parseLevel(level string) (slog.Level, error) {
	normalizedLevel := strings.TrimSpace(strings.ToUpper(level))
	if normalizedLevel == "" {
		normalizedLevel = "INFO"
	}

	var parsedLevel slog.Level
	if err := parsedLevel.UnmarshalText([]byte(normalizedLevel)); err != nil {
		return 0, fmt.Errorf("parse log level %q: %w", level, err)
	}

	return parsedLevel, nil
}
