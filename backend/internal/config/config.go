package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// Mode selects how the ingest worker runs.
type Mode string

const (
	// ModeOnce runs a single ingest and exits (for cron).
	ModeOnce Mode = "once"
	// ModeLoop runs ingests until the process is signalled to stop.
	ModeLoop Mode = "loop"
)

// Config is the validated runtime configuration of the ingest worker.
type Config struct {
	Mode              Mode
	OutDir            string
	FootballDataToken string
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

	return Config{
		Mode:              mode,
		OutDir:            *out,
		FootballDataToken: getenv("FOOTBALL_DATA_TOKEN"),
	}, nil
}
