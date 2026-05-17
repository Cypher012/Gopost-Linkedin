package logger

import (
	"linkedin-bot/config"
	"log/slog"
	"os"
)

func NewLogger(env *config.Env) (*slog.Logger, error) {
	level := slog.LevelDebug
	if env.AppEnv != "development" {
		level = slog.LevelInfo
	}

	handlerOpts := &slog.HandlerOptions{
		Level: level,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, handlerOpts)).With(
		slog.String("service", "avyo-power-bot"),
		slog.String("environment", env.AppEnv),
	)

	return logger, nil
}
