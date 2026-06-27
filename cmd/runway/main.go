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
