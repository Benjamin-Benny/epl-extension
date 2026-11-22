// Package provider defines the Provider interface that every football data source
// implements. Provider-specific code lives in subpackages (footballdata).
package provider

import (
	"context"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
)

// CompetitionID is our competition key, as used in published paths (/v1/epl/).
type CompetitionID string

// EPL is the English Premier League.
const EPL CompetitionID = "epl"

// Provider fetches data for a competition and returns it in contract form, with teams
// already mapped to our slugs.
type Provider interface {
	// Name identifies the provider in meta.json (for debugging only).
	Name() string
	// Fixtures returns matches kicking off between from and to, sorted by kickoff.
	Fixtures(ctx context.Context, comp CompetitionID, from, to time.Time) ([]contract.Match, error)
	// Standings returns the current league table.
	Standings(ctx context.Context, comp CompetitionID) (Standings, error)
}

// Standings is a league table plus the season it belongs to.
type Standings struct {
	Season string // e.g. "2026-27"
	Rows   []contract.StandingsRow
}
