package logger

import (
	"log/slog"
	"os"
)

func New(cfg Config) (*slog.Logger, error) {
	level := new(slog.LevelVar)

	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, err
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})

	log := slog.New(handler)
	slog.SetDefault(log)

	return log, nil
}
