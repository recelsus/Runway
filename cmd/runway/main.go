package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"runway/internal/config"
	"runway/internal/logging"
	"runway/internal/sample"
	"runway/internal/watcher"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "runway: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(version, os.Args[1:])
	if err != nil {
		return err
	}

	logger := logging.New(cfg.LogLevel)
	if cfg.Command == config.CommandInitSample {
		result, err := sample.Create(cfg.DataDir)
		if err != nil {
			return err
		}
		if result.Created {
			logger.Info("sample template created", slog.String("path", result.Path))
		} else {
			logger.Info("sample template already exists", slog.String("path", result.Path))
		}
		return nil
	}

	logger.Info("starting runway", slog.String("version", cfg.Version), slog.String("data_dir", cfg.DataDir))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := watcher.New(cfg, logger)
	if cfg.Once {
		return app.ScanOnce(ctx)
	}

	if err := app.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	logger.Info("stopped runway")
	return nil
}
