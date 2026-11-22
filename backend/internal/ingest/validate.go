package ingest

import (
	"errors"
	"fmt"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
)

// validate rejects data we would rather not publish than publish wrong. Fixtures must
// fall inside [from, to] (dates are whole days at the provider, so allow a day of slack).
func validate(fixtures contract.Fixtures, standings contract.Standings, teams contract.Teams, from, to time.Time) error {
	known := make(map[string]bool, len(teams.Teams))
	for _, t := range teams.Teams {
		known[t.Slug] = true
	}

	if len(fixtures.Matches) == 0 {
		return errors.New("no fixtures")
	}
	earliest, latest := from.Add(-24*time.Hour), to.Add(24*time.Hour)
	for i, m := range fixtures.Matches {
		if m.UTCKickoff.Before(earliest) || m.UTCKickoff.After(latest) {
			return fmt.Errorf("match %s: kickoff %s outside %s..%s", m.ID, m.UTCKickoff.Format(time.RFC3339), from.Format(time.DateOnly), to.Format(time.DateOnly))
		}
		if i > 0 && m.UTCKickoff.Before(fixtures.Matches[i-1].UTCKickoff) {
			return fmt.Errorf("match %s: fixtures not sorted by kickoff", m.ID)
		}
		if !known[m.Home] || !known[m.Away] || m.Home == m.Away {
			return fmt.Errorf("match %s: bad teams %q v %q", m.ID, m.Home, m.Away)
		}
		if m.Status.Started() != (m.Score != nil) {
			return fmt.Errorf("match %s: status %s does not match score", m.ID, m.Status)
		}
	}

	if len(standings.Rows) != len(teams.Teams) {
		return fmt.Errorf("standings have %d rows, want %d", len(standings.Rows), len(teams.Teams))
	}
	seen := make(map[string]bool, len(standings.Rows))
	for i, r := range standings.Rows {
		if r.Position != i+1 {
			return fmt.Errorf("standings row %d has position %d", i+1, r.Position)
		}
		if !known[r.Team] || seen[r.Team] {
			return fmt.Errorf("standings: unknown or duplicate team %q", r.Team)
		}
		seen[r.Team] = true
		if r.Played != r.Won+r.Drawn+r.Lost {
			return fmt.Errorf("standings: %s played %d != won+drawn+lost", r.Team, r.Played)
		}
	}
	return nil
}
