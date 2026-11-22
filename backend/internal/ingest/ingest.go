// Package ingest orchestrates one ingest run: fetch from a provider, validate, and
// publish. If anything fails, nothing is published, so the CDN keeps the last good data.
package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/publish"
)

// CacheControl is sent with every data file.
const CacheControl = "public, max-age=300, stale-while-revalidate=3600"

// Fixture window around now, per the contract.
const (
	fixturesPast   = 7 * 24 * time.Hour
	fixturesFuture = 30 * 24 * time.Hour
)

// Competition is a competition we publish.
type Competition struct {
	ID   provider.CompetitionID
	Name string
}

// Ingester runs ingest cycles for one competition.
type Ingester struct {
	Provider    provider.Provider
	Publisher   publish.Publisher
	Teams       contract.Teams
	Competition Competition
	Now         func() time.Time
}

type file struct {
	name string
	body []byte
}

// Run fetches, validates and publishes every file for the competition. meta.json is
// published last, so it never points at files that failed to publish.
func (in *Ingester) Run(ctx context.Context) error {
	now := in.Now().UTC().Truncate(time.Second)
	from, to := now.Add(-fixturesPast), now.Add(fixturesFuture)

	matches, err := in.Provider.Fixtures(ctx, in.Competition.ID, from, to)
	if err != nil {
		return fmt.Errorf("fetch fixtures: %w", err)
	}
	standings, err := in.Provider.Standings(ctx, in.Competition.ID)
	if err != nil {
		return fmt.Errorf("fetch standings: %w", err)
	}

	fixtures := contract.Fixtures{Matches: matches}
	table := contract.Standings{Rows: standings.Rows}
	if err := validate(fixtures, table, in.Teams, from, to); err != nil {
		return fmt.Errorf("validate: %w", err)
	}

	updated := contract.FileInfo{UpdatedAt: now}
	meta := contract.Meta{
		SchemaVersion: contract.SchemaVersion,
		Competition: contract.Competition{
			ID:     string(in.Competition.ID),
			Name:   in.Competition.Name,
			Season: standings.Season,
		},
		GeneratedAt: now,
		Source:      in.Provider.Name(),
		Files:       contract.Files{Fixtures: updated, Standings: updated, Teams: updated},
	}

	var files []file
	for _, f := range []struct {
		name string
		v    any
	}{
		{"fixtures.json", fixtures},
		{"standings.json", table},
		{"teams.json", in.Teams},
		{"meta.json", meta}, // last
	} {
		body, err := marshal(f.v)
		if err != nil {
			return fmt.Errorf("marshal %s: %w", f.name, err)
		}
		files = append(files, file{name: f.name, body: body})
	}

	prefix := fmt.Sprintf("v%d/%s/", contract.SchemaVersion, in.Competition.ID)
	for _, f := range files {
		if err := in.Publisher.Put(ctx, prefix+f.name, f.body, CacheControl); err != nil {
			return fmt.Errorf("publish %s: %w", f.name, err)
		}
	}
	return nil
}

// marshal encodes compact JSON without HTML escaping ("&" stays "&").
func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
