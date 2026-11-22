package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/config"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider/footballdata"
)

const testdata = "../../internal/provider/footballdata/testdata/"

// TestOnceOutput runs a full ingest cycle against a fake football-data.org API and
// checks the published files. Set INGEST_E2E_OUT to keep the output, so `make contracts`
// can validate it against contracts/schema.
func TestOnceOutput(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file := map[string]string{
			"/v4/competitions/PL/matches":   "golden_matches.json",
			"/v4/competitions/PL/standings": "golden_standings.json",
		}[r.URL.Path]
		if file == "" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, testdata+file)
	}))
	defer srv.Close()

	out := os.Getenv("INGEST_E2E_OUT")
	if out == "" {
		out = t.TempDir()
	}
	cfg := config.Config{Mode: config.ModeOnce, OutDir: out, FootballDataToken: "test"}
	opts := footballdata.Options{BaseURL: srv.URL + "/v4", MinInterval: time.Millisecond}
	now := func() time.Time { return time.Date(2026, 11, 23, 20, 47, 0, 0, time.UTC) }

	in, err := newIngester(cfg, opts, now)
	if err != nil {
		t.Fatalf("newIngester() error: %v", err)
	}
	if err := in.Run(context.Background()); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	// fixtures and standings must match the golden files the testdata was built from.
	for _, name := range []string{"fixtures.json", "standings.json", "teams.json"} {
		got := readJSON(t, filepath.Join(out, "v1", "epl", name))
		want := readJSON(t, filepath.Join("../../../contracts/examples", name))
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the golden file", name)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "v1", "epl", "meta.json")); err != nil {
		t.Errorf("meta.json not written: %v", err)
	}
}

// readJSON returns the file's JSON in a canonical form for comparison.
func readJSON(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	canon, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
	return canon
}
