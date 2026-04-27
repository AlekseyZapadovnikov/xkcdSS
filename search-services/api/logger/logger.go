package logger

import (
	"log/slog"
	"os"
	"strings"
)

func Setup(level string) (*slog.Logger, error) {
	level = strings.ToUpper(strings.Trim(level, ` "'`))

	var parsedLevel slog.Level
	if err := parsedLevel.UnmarshalText([]byte(level)); err != nil {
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
