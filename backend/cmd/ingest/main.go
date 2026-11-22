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
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/config"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/ingest"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider/footballdata"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/publish"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/teams"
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
	in, err := newIngester(cfg, footballdata.Options{BaseURL: cfg.FootballDataBaseURL}, time.Now)
	if err != nil {
		return err
	}

	logger.Info("ingest starting", "mode", cfg.Mode, "publish", cfg.PublishTarget, "interval", cfg.Interval.String())
	if cfg.Mode == config.ModeOnce {
		return cycle(ctx, logger, in)
	}

	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		if err := cycle(ctx, logger, in); err != nil && ctx.Err() == nil {
			// The last good data stays published; try again next tick.
			logger.Error("ingest cycle failed", "err", err)
		}
		select {
		case <-ctx.Done():
			logger.Info("ingest stopped")
			return nil
		case <-ticker.C:
		}
	}
}

// cycle runs one ingest. --once and --loop share it.
func cycle(ctx context.Context, logger *slog.Logger, in *ingest.Ingester) error {
	start := time.Now()
	if err := in.Run(ctx); err != nil {
		return err
	}
	logger.Info("ingest cycle published", "competition", in.Competition.ID, "took", time.Since(start).String())
	return nil
}

func newIngester(cfg config.Config, opts footballdata.Options, now func() time.Time) (*ingest.Ingester, error) {
	reg, err := teams.Load()
	if err != nil {
		return nil, fmt.Errorf("load teams: %w", err)
	}
	return &ingest.Ingester{
		Provider:    footballdata.New(cfg.FootballDataToken, reg.SlugsByProviderID("footballdata"), opts),
		Publisher:   newPublisher(cfg),
		Teams:       reg.Contract(),
		Competition: ingest.Competition{ID: provider.EPL, Name: "Premier League"},
		Now:         now,
	}, nil
}

func newPublisher(cfg config.Config) publish.Publisher {
	if cfg.PublishTarget == config.PublishS3 {
		return publish.NewS3(publish.S3Config(cfg.S3))
	}
	return publish.FS{Root: cfg.OutDir}
}
