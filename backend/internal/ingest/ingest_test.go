package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider"
)

var now = time.Date(2026, 11, 23, 20, 47, 0, 0, time.UTC)

type fakeProvider struct {
	matches      []contract.Match
	standings    provider.Standings
	fixturesErr  error
	standingsErr error
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Fixtures(context.Context, provider.CompetitionID, time.Time, time.Time) ([]contract.Match, error) {
	return f.matches, f.fixturesErr
}

func (f *fakeProvider) Standings(context.Context, provider.CompetitionID) (provider.Standings, error) {
	return f.standings, f.standingsErr
}

type put struct {
	path, cacheControl string
	body               []byte
}

// memPublisher records puts and can fail on the nth one (1-based).
type memPublisher struct {
	puts   []put
	failOn int
}

func (m *memPublisher) Put(_ context.Context, path string, body []byte, cacheControl string) error {
	if len(m.puts)+1 == m.failOn {
		return errors.New("disk full")
	}
	m.puts = append(m.puts, put{path, cacheControl, body})
	return nil
}

func golden[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile("../../../contracts/examples/" + name)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode golden: %v", err)
	}
	return v
}

func newIngester(t *testing.T, p provider.Provider, pub *memPublisher) *Ingester {
	t.Helper()
	return &Ingester{
		Provider:    p,
		Publisher:   pub,
		Teams:       golden[contract.Teams](t, "teams.json"),
		Competition: Competition{ID: provider.EPL, Name: "Premier League"},
		Now:         func() time.Time { return now },
	}
}

func goodProvider(t *testing.T) *fakeProvider {
	t.Helper()
	return &fakeProvider{
		matches:   golden[contract.Fixtures](t, "fixtures.json").Matches,
		standings: provider.Standings{Season: "2026-27", Rows: golden[contract.Standings](t, "standings.json").Rows},
	}
}

func TestRunPublishesAllFiles(t *testing.T) {
	pub := &memPublisher{}
	if err := newIngester(t, goodProvider(t), pub).Run(context.Background()); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	var paths []string
	for _, p := range pub.puts {
		paths = append(paths, p.path)
		if p.cacheControl != CacheControl {
			t.Errorf("%s: Cache-Control = %q", p.path, p.cacheControl)
		}
	}
	want := []string{"v1/epl/fixtures.json", "v1/epl/standings.json", "v1/epl/teams.json", "v1/epl/meta.json"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("published %v, want %v (meta last)", paths, want)
	}

	var meta contract.Meta
	if err := json.Unmarshal(pub.puts[3].body, &meta); err != nil {
		t.Fatalf("decode meta: %v", err)
	}
	wantMeta := contract.Meta{
		SchemaVersion: 1,
		Competition:   contract.Competition{ID: "epl", Name: "Premier League", Season: "2026-27"},
		GeneratedAt:   now,
		Source:        "fake",
		Files: contract.Files{
			Fixtures:  contract.FileInfo{UpdatedAt: now},
			Standings: contract.FileInfo{UpdatedAt: now},
			Teams:     contract.FileInfo{UpdatedAt: now},
		},
	}
	if !reflect.DeepEqual(meta, wantMeta) {
		t.Errorf("meta = %+v, want %+v", meta, wantMeta)
	}
	if !strings.Contains(string(pub.puts[2].body), "Brighton & Hove Albion") {
		t.Error("teams.json escapes HTML characters")
	}
}

func TestRunPublishesNothingOnFailure(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*fakeProvider)
		wantErr string
	}{
		{"fixtures error", func(p *fakeProvider) { p.fixturesErr = errors.New("boom") }, "fetch fixtures"},
		{"standings error", func(p *fakeProvider) { p.standingsErr = errors.New("boom") }, "fetch standings"},
		{"no fixtures", func(p *fakeProvider) { p.matches = nil }, "no fixtures"},
		{"19 standings rows", func(p *fakeProvider) { p.standings.Rows = p.standings.Rows[:19] }, "19 rows"},
		{"kickoff outside window", func(p *fakeProvider) {
			p.matches[len(p.matches)-1].UTCKickoff = now.AddDate(1, 0, 0)
		}, "outside"},
		{"unsorted fixtures", func(p *fakeProvider) {
			p.matches[0], p.matches[1] = p.matches[1], p.matches[0]
		}, "not sorted"},
		{"unknown team", func(p *fakeProvider) { p.matches[0].Home = "west-ham" }, "bad teams"},
		{"score on scheduled match", func(p *fakeProvider) {
			p.matches[len(p.matches)-1].Score = &contract.Score{}
		}, "does not match score"},
		{"bad position", func(p *fakeProvider) { p.standings.Rows[3].Position = 7 }, "position"},
		{"inconsistent row", func(p *fakeProvider) { p.standings.Rows[0].Played++ }, "won+drawn+lost"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := goodProvider(t)
			tt.mutate(p)
			pub := &memPublisher{}
			err := newIngester(t, p, pub).Run(context.Background())
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Run() error = %v, want containing %q", err, tt.wantErr)
			}
			if len(pub.puts) != 0 {
				t.Errorf("published %d files, want none", len(pub.puts))
			}
		})
	}
}

func TestRunSkipsMetaWhenPublishFails(t *testing.T) {
	pub := &memPublisher{failOn: 2}
	err := newIngester(t, goodProvider(t), pub).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "publish standings.json") {
		t.Fatalf("Run() error = %v, want publish standings.json failure", err)
	}
	for _, p := range pub.puts {
		if strings.HasSuffix(p.path, "meta.json") {
			t.Error("meta.json published after a failed put")
		}
	}
}
