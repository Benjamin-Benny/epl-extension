// Command ingest fetches football data from a provider and publishes it as
// static JSON. Run with --once (cron) or --loop (long-running).
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger, os.Args[1:]); err != nil {
		logger.Error("ingest failed", "err", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger, args []string) error {
	cfg, err := config.Load(args, os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger.Info("ingest starting", "mode", cfg.Mode, "out", cfg.OutDir)

	if cfg.Mode == config.ModeLoop {
		<-ctx.Done()
	}

	logger.Info("ingest stopped")
	return nil
}
