package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"sms-parser/internal/infrastructure"
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			switch attr.Key {
			case slog.TimeKey, slog.LevelKey, slog.MessageKey:
				return slog.Attr{}
			default:
				return attr
			}
		},
	}))
	config, err := infrastructure.LoadConfig()
	if err != nil {
		logger.Error("invalid_configuration", "outcome", err.Error())
		return 1
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := infrastructure.Run(ctx, config, logger); err != nil {
		logger.Error("server_failed", "outcome", err.Error())
		return 1
	}
	return 0
}
