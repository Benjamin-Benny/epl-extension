package contract

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

const examplesDir = "../../../contracts/examples"

// decodeGolden strictly decodes a golden file and checks it re-encodes to the same JSON,
// so a field missing from the Go type, or a null encoded as a missing key, fails here.
func decodeGolden[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(examplesDir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var v T
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	if dec.More() {
		t.Fatalf("decode %s: trailing data", name)
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
	var want, got any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("unmarshal %s: %v", name, err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("unmarshal re-encoded %s: %v", name, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s does not round-trip through the Go types", name)
	}
	return v
}

func teamSlugs(t *testing.T) map[string]bool {
	t.Helper()
	teams := decodeGolden[Teams](t, "teams.json")
	slugs := make(map[string]bool, len(teams.Teams))
	for _, team := range teams.Teams {
		slugs[team.Slug] = true
	}
	return slugs
}

func TestMeta(t *testing.T) {
	m := decodeGolden[Meta](t, "meta.json")
	if m.SchemaVersion != SchemaVersion {
		t.Errorf("schemaVersion = %d, want %d", m.SchemaVersion, SchemaVersion)
	}
	if m.Competition.ID != "epl" {
		t.Errorf("competition.id = %q, want epl", m.Competition.ID)
	}
	if m.GeneratedAt.Location().String() != "UTC" {
		t.Errorf("generatedAt not UTC: %v", m.GeneratedAt)
	}
	for name, f := range map[string]FileInfo{
		"fixtures": m.Files.Fixtures, "standings": m.Files.Standings, "teams": m.Files.Teams,
	} {
		if f.UpdatedAt.After(m.GeneratedAt) {
			t.Errorf("files.%s.updatedAt %v is after generatedAt %v", name, f.UpdatedAt, m.GeneratedAt)
		}
	}
}

func TestTeams(t *testing.T) {
	teams := decodeGolden[Teams](t, "teams.json")
	if len(teams.Teams) != 20 {
		t.Errorf("got %d teams, want 20", len(teams.Teams))
	}
	slugs, codes := map[string]bool{}, map[string]bool{}
	for _, team := range teams.Teams {
		if slugs[team.Slug] || codes[team.Code] {
			t.Errorf("duplicate team %q / %q", team.Slug, team.Code)
		}
		slugs[team.Slug], codes[team.Code] = true, true
	}
}

func TestFixtures(t *testing.T) {
	fixtures := decodeGolden[Fixtures](t, "fixtures.json")
	slugs := teamSlugs(t)
	ids := map[string]bool{}

	if !sort.SliceIsSorted(fixtures.Matches, func(i, j int) bool {
		return fixtures.Matches[i].UTCKickoff.Before(fixtures.Matches[j].UTCKickoff)
	}) {
		t.Error("matches not sorted by kickoff")
	}
	for _, m := range fixtures.Matches {
		if ids[m.ID] {
			t.Errorf("duplicate match id %q", m.ID)
		}
		ids[m.ID] = true
		if !slugs[m.Home] || !slugs[m.Away] || m.Home == m.Away {
			t.Errorf("%s: bad teams %q v %q", m.ID, m.Home, m.Away)
		}
		if m.UTCKickoff.Location().String() != "UTC" {
			t.Errorf("%s: kickoff not UTC: %v", m.ID, m.UTCKickoff)
		}
		if m.Status.Started() != (m.Score != nil) {
			t.Errorf("%s: status %q with score %v", m.ID, m.Status, m.Score)
		}
	}
}

func TestStandings(t *testing.T) {
	standings := decodeGolden[Standings](t, "standings.json")
	slugs := teamSlugs(t)
	seen := map[string]bool{}

	if len(standings.Rows) != len(slugs) {
		t.Errorf("got %d rows, want %d", len(standings.Rows), len(slugs))
	}
	for i, r := range standings.Rows {
		if r.Position != i+1 {
			t.Errorf("row %d: position %d", i, r.Position)
		}
		if !slugs[r.Team] || seen[r.Team] {
			t.Errorf("row %d: unknown or duplicate team %q", i, r.Team)
		}
		seen[r.Team] = true
		if r.Played != r.Won+r.Drawn+r.Lost {
			t.Errorf("%s: played %d != W+D+L", r.Team, r.Played)
		}
		if r.Points != 3*r.Won+r.Drawn {
			t.Errorf("%s: points %d != 3W+D", r.Team, r.Points)
		}
		if r.GoalDifference != r.GoalsFor-r.GoalsAgainst {
			t.Errorf("%s: goalDifference %d != GF-GA", r.Team, r.GoalDifference)
		}
		if len(r.Form) > 5 {
			t.Errorf("%s: form has %d entries", r.Team, len(r.Form))
		}
		if i > 0 && r.Points > standings.Rows[i-1].Points {
			t.Errorf("%s: more points than the row above", r.Team)
		}
	}
}
