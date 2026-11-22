package footballdata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/teams"
)

const token = "test-token"

var (
	from = time.Date(2026, 11, 16, 20, 47, 0, 0, time.UTC)
	to   = time.Date(2026, 12, 23, 20, 47, 0, 0, time.UTC)
)

// response is one canned reply from the fake API.
type response struct {
	status     int
	retryAfter string
	file       string // testdata file served as the body when status is 200
}

// fakeAPI serves responses in order (the last one repeats) and counts requests.
func fakeAPI(t *testing.T, wantPath string, responses ...response) (*Client, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(calls.Add(1))
		if got := r.Header.Get("X-Auth-Token"); got != token {
			t.Errorf("X-Auth-Token = %q, want %q", got, token)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %q, want %q", r.URL.Path, wantPath)
		}
		resp := responses[min(n, len(responses))-1]
		if resp.retryAfter != "" {
			w.Header().Set("Retry-After", resp.retryAfter)
		}
		if resp.status != http.StatusOK {
			w.WriteHeader(resp.status)
			return
		}
		body, err := os.ReadFile("testdata/" + resp.file)
		if err != nil {
			t.Errorf("read testdata: %v", err)
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)

	reg, err := teams.Load()
	if err != nil {
		t.Fatalf("load teams: %v", err)
	}
	c := New(token, reg.SlugsByProviderID("footballdata"), Options{
		BaseURL:     srv.URL + "/v4",
		MinInterval: time.Millisecond,
		BaseBackoff: time.Millisecond,
	})
	return c, &calls
}

func readGolden[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile("../../../../contracts/examples/" + name)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode golden: %v", err)
	}
	return v
}

// matches.json and standings.json are real responses recorded on 2026-11-22. The
// golden_*.json files are our golden examples rewritten in football-data.org's shape;
// they cover statuses and fields (live, form, venue) the free tier rarely returns.

func TestFixturesRecorded(t *testing.T) {
	c, _ := fakeAPI(t, "/v4/competitions/PL/matches", response{status: 200, file: "matches.json"})

	got, err := c.Fixtures(context.Background(), provider.EPL, from, to)
	if err != nil {
		t.Fatalf("Fixtures() error: %v", err)
	}
	if len(got) != 60 {
		t.Fatalf("got %d matches, want 60", len(got))
	}
	first := got[0]
	if first.Status != contract.StatusFinished || first.Score == nil || first.Matchday == nil || *first.Matchday != 11 {
		t.Errorf("first match = %+v, want finished matchday 11 with a score", first)
	}
	if !strings.HasPrefix(first.ID, "epl-2026-27-") {
		t.Errorf("first match id = %q, want epl-2026-27- prefix", first.ID)
	}
	if last := got[len(got)-1]; last.Status != contract.StatusScheduled || last.Score != nil {
		t.Errorf("last match = %+v, want scheduled without a score", last)
	}
}

func TestStandingsRecorded(t *testing.T) {
	c, _ := fakeAPI(t, "/v4/competitions/PL/standings", response{status: 200, file: "standings.json"})

	got, err := c.Standings(context.Background(), provider.EPL)
	if err != nil {
		t.Fatalf("Standings() error: %v", err)
	}
	if got.Season != "2026-27" || len(got.Rows) != 20 {
		t.Fatalf("got season %q with %d rows, want 2026-27 with 20", got.Season, len(got.Rows))
	}
	want := contract.StandingsRow{
		Position: 1, Team: "arsenal", Played: 11, Won: 9, Drawn: 1, Lost: 1,
		GoalsFor: 17, GoalsAgainst: 7, GoalDifference: 10, Points: 28, Form: nil,
	}
	if !reflect.DeepEqual(got.Rows[0], want) {
		t.Errorf("Rows[0] = %+v, want %+v", got.Rows[0], want)
	}
}

func TestFixtures(t *testing.T) {
	c, _ := fakeAPI(t, "/v4/competitions/PL/matches", response{status: 200, file: "golden_matches.json"})

	got, err := c.Fixtures(context.Background(), provider.EPL, from, to)
	if err != nil {
		t.Fatalf("Fixtures() error: %v", err)
	}
	// The testdata is the golden fixtures in football-data.org's shape, so normalizing
	// it must give back exactly the golden file.
	want := readGolden[contract.Fixtures](t, "fixtures.json").Matches
	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("Fixtures() mismatch, got:\n%s", gotJSON)
	}
}

func TestFixturesQuery(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"matches":[]}`))
	}))
	defer srv.Close()
	c := New(token, nil, Options{BaseURL: srv.URL, MinInterval: time.Millisecond})

	if _, err := c.Fixtures(context.Background(), provider.EPL, from, to); err != nil {
		t.Fatalf("Fixtures() error: %v", err)
	}
	if want := "dateFrom=2026-11-16&dateTo=2026-12-23"; query != want {
		t.Errorf("query = %q, want %q", query, want)
	}
}

func TestStandings(t *testing.T) {
	c, _ := fakeAPI(t, "/v4/competitions/PL/standings", response{status: 200, file: "golden_standings.json"})

	got, err := c.Standings(context.Background(), provider.EPL)
	if err != nil {
		t.Fatalf("Standings() error: %v", err)
	}
	if got.Season != "2026-27" {
		t.Errorf("Season = %q, want 2026-27", got.Season)
	}
	want := readGolden[contract.Standings](t, "standings.json").Rows
	if !reflect.DeepEqual(got.Rows, want) {
		t.Errorf("Standings().Rows mismatch:\n got %+v\nwant %+v", got.Rows[0], want[0])
	}
}

func TestRetries(t *testing.T) {
	tests := []struct {
		name      string
		responses []response
		wantCalls int32
		wantErr   string
	}{
		{
			name:      "429 then success",
			responses: []response{{status: 429, retryAfter: "0"}, {status: 200, file: "standings.json"}},
			wantCalls: 2,
		},
		{
			name:      "500 exhausts retries",
			responses: []response{{status: 500}},
			wantCalls: maxAttempts,
			wantErr:   "unexpected status 500",
		},
		{
			name:      "404 is not retried",
			responses: []response{{status: 404}},
			wantCalls: 1,
			wantErr:   "unexpected status 404",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, calls := fakeAPI(t, "/v4/competitions/PL/standings", tt.responses...)
			_, err := c.Standings(context.Background(), provider.EPL)
			if got := calls.Load(); got != tt.wantCalls {
				t.Errorf("calls = %d, want %d", got, tt.wantCalls)
			}
			if tt.wantErr == "" && err != nil {
				t.Fatalf("Standings() error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("Standings() error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestUnknownTeam(t *testing.T) {
	c, _ := fakeAPI(t, "/v4/competitions/PL/matches", response{status: 200, file: "matches_unknown_team.json"})

	_, err := c.Fixtures(context.Background(), provider.EPL, from, to)
	if !errors.Is(err, ErrUnknownTeam) {
		t.Fatalf("Fixtures() error = %v, want ErrUnknownTeam", err)
	}
	if !strings.Contains(err.Error(), "id 563") {
		t.Errorf("error %q does not name the team id", err)
	}
}

func TestUnsupportedCompetition(t *testing.T) {
	c := New(token, nil, Options{})
	if _, err := c.Standings(context.Background(), "laliga"); err == nil {
		t.Fatal("Standings(laliga) succeeded, want error")
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		header string
		want   time.Duration
	}{
		{"", 0},
		{"5", 5 * time.Second},
		{"-3", 0},
		{"9999", maxRetryAfter},
		{"Mon, 23 Nov 2026 12:00:30 GMT", 30 * time.Second},
		{"soon", 0},
	}
	for _, tt := range tests {
		if got := parseRetryAfter(tt.header, now); got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.header, got, tt.want)
		}
	}
}

func TestParseForm(t *testing.T) {
	str := func(s string) *string { return &s }
	tests := []struct {
		in      *string
		want    []contract.FormResult
		wantErr bool
	}{
		{in: nil, want: nil},
		{in: str(""), want: nil},
		{in: str("W,D,L"), want: []contract.FormResult{"L", "D", "W"}},
		{in: str("W,W,W,D,L,L"), want: []contract.FormResult{"L", "D", "W", "W", "W"}},
		{in: str("W,X"), wantErr: true},
	}
	for _, tt := range tests {
		got, err := parseForm(tt.in)
		if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseForm(%v) = %v, %v; want %v, err %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestSeasonName(t *testing.T) {
	tests := []struct {
		start, end, want string
	}{
		{"2026-08-22", "2027-05-30", "2026-27"},
		{"2099-08-01", "2100-05-30", "2099-00"},
		{"2026-03-01", "2026-11-30", "2026"},
	}
	for _, tt := range tests {
		got, err := seasonName(apiSeason{StartDate: tt.start, EndDate: tt.end})
		if err != nil || got != tt.want {
			t.Errorf("seasonName(%s, %s) = %q, %v; want %q", tt.start, tt.end, got, err, tt.want)
		}
	}
	if _, err := seasonName(apiSeason{StartDate: "nope", EndDate: "2027-05-30"}); err == nil {
		t.Error("seasonName with bad date succeeded, want error")
	}
}

func TestMatchStatus(t *testing.T) {
	tests := map[string]contract.MatchStatus{
		"SCHEDULED": contract.StatusScheduled, "TIMED": contract.StatusScheduled,
		"IN_PLAY": contract.StatusLive, "PAUSED": contract.StatusPaused,
		"SUSPENDED": contract.StatusPaused, "FINISHED": contract.StatusFinished,
		"AWARDED": contract.StatusFinished, "POSTPONED": contract.StatusPostponed,
		"CANCELLED": contract.StatusCancelled,
	}
	for in, want := range tests {
		if got, err := matchStatus(in); err != nil || got != want {
			t.Errorf("matchStatus(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := matchStatus("EXTRA_TIME"); err == nil {
		t.Error("matchStatus(EXTRA_TIME) succeeded, want error")
	}
}
