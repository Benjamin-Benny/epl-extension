package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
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

// PublishTarget selects where published files go.
type PublishTarget string

const (
	// PublishFS writes files under OutDir (dev).
	PublishFS PublishTarget = "fs"
	// PublishS3 uploads files to an S3-compatible bucket such as Cloudflare R2 (prod).
	PublishS3 PublishTarget = "s3"
)

// S3 is the bucket configuration used when PublishTarget is PublishS3.
type S3 struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
}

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
	PublishTarget       PublishTarget
	S3                  S3 // set only when PublishTarget is PublishS3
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

	target, s3cfg, err := loadPublish(getenv)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Mode:                mode,
		OutDir:              *out,
		Interval:            interval,
		FootballDataBaseURL: baseURL,
		FootballDataToken:   token,
		PublishTarget:       target,
		S3:                  s3cfg,
	}, nil
}

func loadPublish(getenv func(string) string) (PublishTarget, S3, error) {
	switch target := PublishTarget(getenv("PUBLISH_TARGET")); target {
	case "", PublishFS:
		return PublishFS, S3{}, nil
	case PublishS3:
		cfg := S3{
			Endpoint:        getenv("S3_ENDPOINT"),
			Region:          getenv("S3_REGION"),
			Bucket:          getenv("S3_BUCKET"),
			AccessKeyID:     getenv("S3_ACCESS_KEY_ID"),
			SecretAccessKey: getenv("S3_SECRET_ACCESS_KEY"),
		}
		if cfg.Region == "" {
			cfg.Region = "auto"
		}
		var missing []string
		for name, v := range map[string]string{
			"S3_ENDPOINT": cfg.Endpoint, "S3_BUCKET": cfg.Bucket,
			"S3_ACCESS_KEY_ID": cfg.AccessKeyID, "S3_SECRET_ACCESS_KEY": cfg.SecretAccessKey,
		} {
			if v == "" {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			slices.Sort(missing)
			return "", S3{}, fmt.Errorf("PUBLISH_TARGET=s3 needs %s", strings.Join(missing, ", "))
		}
		if u, err := url.Parse(cfg.Endpoint); err != nil || u.Scheme != "https" || u.Host == "" {
			return "", S3{}, fmt.Errorf("S3_ENDPOINT %q must be an https URL", cfg.Endpoint)
		}
		return PublishS3, cfg, nil
	default:
		return "", S3{}, fmt.Errorf("PUBLISH_TARGET must be fs or s3, got %q", target)
	}
}
