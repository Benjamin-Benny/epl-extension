package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"time"
)

// Mode selects how the ingest worker runs.
type Mode string

const (
	// ModeOnce runs a single ingest and exits (for cron).
	ModeOnce Mode = "once"
	// ModeLoop runs ingests until the process is signalled to stop.
	ModeLoop Mode = "loop"
)

const (
	defaultInterval = 15 * time.Minute
	minInterval     = time.Minute
)

// Config is the validated runtime configuration of the ingest worker.
type Config struct {
	Mode     Mode
	OutDir   string
	Interval time.Duration // time between runs in loop mode
	// FootballDataBaseURL overrides the API base URL; empty means the provider default.
	FootballDataBaseURL string
	FootballDataToken   string
}

// Load parses command-line args (without the program name) and reads the
// environment through getenv.
func Load(args []string, getenv func(string) string) (Config, error) {
	fs := flag.NewFlagSet("ingest", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	once := fs.Bool("once", false, "run a single ingest and exit")
	loop := fs.Bool("loop", false, "run ingests until stopped")
	out := fs.String("out", "out", "directory to write JSON files to")
	if err := fs.Parse(args); err != nil {
		return Config{}, fmt.Errorf("parse flags: %w", err)
	}

	var mode Mode
	switch {
	case *once && *loop:
		return Config{}, errors.New("--once and --loop are mutually exclusive")
	case *once:
		mode = ModeOnce
	case *loop:
		mode = ModeLoop
	default:
		return Config{}, errors.New("one of --once or --loop is required")
	}
	if *out == "" {
		return Config{}, errors.New("--out must not be empty")
	}

	token := getenv("FOOTBALL_DATA_TOKEN")
	if token == "" {
		return Config{}, errors.New("FOOTBALL_DATA_TOKEN is not set (see .env.example)")
	}

	interval := defaultInterval
	if s := getenv("INGEST_INTERVAL"); s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return Config{}, fmt.Errorf("INGEST_INTERVAL: %w", err)
		}
		if d < minInterval {
			return Config{}, fmt.Errorf("INGEST_INTERVAL must be at least %s, got %s", minInterval, d)
		}
		interval = d
	}

	baseURL := getenv("FOOTBALL_DATA_BASE_URL")
	if baseURL != "" {
		if u, err := url.Parse(baseURL); err != nil || u.Scheme == "" || u.Host == "" {
			return Config{}, fmt.Errorf("FOOTBALL_DATA_BASE_URL %q is not an absolute URL", baseURL)
		}
	}

	return Config{
		Mode:                mode,
		OutDir:              *out,
		Interval:            interval,
		FootballDataBaseURL: baseURL,
		FootballDataToken:   token,
	}, nil
}
