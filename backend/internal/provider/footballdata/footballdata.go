// Package footballdata implements provider.Provider for the football-data.org v4 API.
package footballdata

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Benjamin-Benny/epl-extension/backend/internal/contract"
	"github.com/Benjamin-Benny/epl-extension/backend/internal/provider"
)

// Name is this provider's key in teams.json providerIds and in meta.json.
const Name = "football-data.org"

// ErrUnknownTeam means the provider returned a team ID missing from internal/teams.
var ErrUnknownTeam = errors.New("unknown team")

// competitionCodes maps our competition IDs to football-data.org codes.
var competitionCodes = map[provider.CompetitionID]string{
	provider.EPL: "PL",
}

// Options tunes a Client. Zero values mean the production defaults.
type Options struct {
	BaseURL     string
	MinInterval time.Duration // minimum time between requests
	BaseBackoff time.Duration // first retry delay, doubled per attempt
	HTTPClient  *http.Client
}

// Client is a football-data.org API client. It is safe for concurrent use; all calls
// share one rate limiter.
type Client struct {
	token       string
	slugs       map[int]string
	baseURL     string
	baseBackoff time.Duration
	http        *http.Client
	limiter     *limiter
}

var _ provider.Provider = (*Client)(nil)

// New returns a Client. slugs maps football-data.org team IDs to our team slugs.
func New(token string, slugs map[int]string, opts Options) *Client {
	c := &Client{
		token:       token,
		slugs:       slugs,
		baseURL:     strings.TrimSuffix(opts.BaseURL, "/"),
		baseBackoff: opts.BaseBackoff,
		http:        opts.HTTPClient,
		limiter:     &limiter{interval: opts.MinInterval},
	}
	if c.baseURL == "" {
		c.baseURL = defaultBaseURL
	}
	if opts.MinInterval == 0 {
		c.limiter.interval = defaultMinInterval
	}
	if c.baseBackoff == 0 {
		c.baseBackoff = defaultBaseBackoff
	}
	if c.http == nil {
		c.http = &http.Client{Timeout: defaultTimeout}
	}
	return c
}

// Name implements provider.Provider.
func (c *Client) Name() string { return Name }

// API response shapes (only the fields we use).

type apiTeam struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type apiSeason struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type apiMatch struct {
	ID       int       `json:"id"`
	UTCDate  time.Time `json:"utcDate"`
	Status   string    `json:"status"`
	Matchday *int      `json:"matchday"`
	Season   apiSeason `json:"season"`
	HomeTeam apiTeam   `json:"homeTeam"`
	AwayTeam apiTeam   `json:"awayTeam"`
	Venue    *string   `json:"venue"`
	Score    struct {
		FullTime struct {
			Home *int `json:"home"`
			Away *int `json:"away"`
		} `json:"fullTime"`
	} `json:"score"`
}

type apiStanding struct {
	Type  string        `json:"type"`
	Table []apiTableRow `json:"table"`
}

type apiTableRow struct {
	Position       int     `json:"position"`
	Team           apiTeam `json:"team"`
	PlayedGames    int     `json:"playedGames"`
	Form           *string `json:"form"`
	Won            int     `json:"won"`
	Draw           int     `json:"draw"`
	Lost           int     `json:"lost"`
	Points         int     `json:"points"`
	GoalsFor       int     `json:"goalsFor"`
	GoalsAgainst   int     `json:"goalsAgainst"`
	GoalDifference int     `json:"goalDifference"`
}

// Fixtures implements provider.Provider.
func (c *Client) Fixtures(ctx context.Context, comp provider.CompetitionID, from, to time.Time) ([]contract.Match, error) {
	code, err := competitionCode(comp)
	if err != nil {
		return nil, err
	}
	query := url.Values{
		"dateFrom": {from.UTC().Format(time.DateOnly)},
		"dateTo":   {to.UTC().Format(time.DateOnly)},
	}
	var resp struct {
		Matches []apiMatch `json:"matches"`
	}
	if err := c.getJSON(ctx, "/competitions/"+code+"/matches", query, &resp); err != nil {
		return nil, fmt.Errorf("fetch fixtures: %w", err)
	}

	matches := make([]contract.Match, 0, len(resp.Matches))
	for _, m := range resp.Matches {
		match, err := c.match(comp, m)
		if err != nil {
			return nil, fmt.Errorf("match %d: %w", m.ID, err)
		}
		matches = append(matches, match)
	}
	slices.SortStableFunc(matches, func(a, b contract.Match) int {
		return a.UTCKickoff.Compare(b.UTCKickoff)
	})
	return matches, nil
}

func (c *Client) match(comp provider.CompetitionID, m apiMatch) (contract.Match, error) {
	home, err := c.slug(m.HomeTeam)
	if err != nil {
		return contract.Match{}, err
	}
	away, err := c.slug(m.AwayTeam)
	if err != nil {
		return contract.Match{}, err
	}
	season, err := seasonName(m.Season)
	if err != nil {
		return contract.Match{}, err
	}
	status, err := matchStatus(m.Status)
	if err != nil {
		return contract.Match{}, err
	}

	var score *contract.Score
	if status.Started() {
		ft := m.Score.FullTime
		switch {
		case ft.Home != nil && ft.Away != nil:
			score = &contract.Score{Home: *ft.Home, Away: *ft.Away}
		case status == contract.StatusFinished:
			return contract.Match{}, errors.New("finished match without a score")
		default: // just kicked off, provider has no score yet
			score = &contract.Score{}
		}
	}

	var venue *string
	if m.Venue != nil && *m.Venue != "" {
		venue = m.Venue
	}

	return contract.Match{
		ID:         fmt.Sprintf("%s-%s-%s-%s", comp, season, home, away),
		UTCKickoff: m.UTCDate.UTC(),
		Status:     status,
		Matchday:   m.Matchday,
		Home:       home,
		Away:       away,
		Venue:      venue,
		Score:      score,
	}, nil
}

// Standings implements provider.Provider.
func (c *Client) Standings(ctx context.Context, comp provider.CompetitionID) (provider.Standings, error) {
	code, err := competitionCode(comp)
	if err != nil {
		return provider.Standings{}, err
	}
	var resp struct {
		Season    apiSeason     `json:"season"`
		Standings []apiStanding `json:"standings"`
	}
	if err := c.getJSON(ctx, "/competitions/"+code+"/standings", nil, &resp); err != nil {
		return provider.Standings{}, fmt.Errorf("fetch standings: %w", err)
	}

	season, err := seasonName(resp.Season)
	if err != nil {
		return provider.Standings{}, fmt.Errorf("standings: %w", err)
	}
	i := slices.IndexFunc(resp.Standings, func(s apiStanding) bool { return s.Type == "TOTAL" })
	if i < 0 {
		return provider.Standings{}, errors.New("standings: no TOTAL table")
	}

	table := resp.Standings[i].Table
	rows := make([]contract.StandingsRow, 0, len(table))
	for _, r := range table {
		slug, err := c.slug(r.Team)
		if err != nil {
			return provider.Standings{}, fmt.Errorf("standings: %w", err)
		}
		form, err := parseForm(r.Form)
		if err != nil {
			return provider.Standings{}, fmt.Errorf("standings: %s: %w", slug, err)
		}
		rows = append(rows, contract.StandingsRow{
			Position:       r.Position,
			Team:           slug,
			Played:         r.PlayedGames,
			Won:            r.Won,
			Drawn:          r.Draw,
			Lost:           r.Lost,
			GoalsFor:       r.GoalsFor,
			GoalsAgainst:   r.GoalsAgainst,
			GoalDifference: r.GoalDifference,
			Points:         r.Points,
			Form:           form,
		})
	}
	return provider.Standings{Season: season, Rows: rows}, nil
}

func (c *Client) slug(t apiTeam) (string, error) {
	slug, ok := c.slugs[t.ID]
	if !ok {
		return "", fmt.Errorf("%w: football-data.org id %d (%q)", ErrUnknownTeam, t.ID, t.Name)
	}
	return slug, nil
}

func competitionCode(comp provider.CompetitionID) (string, error) {
	code, ok := competitionCodes[comp]
	if !ok {
		return "", fmt.Errorf("competition %q not supported by %s", comp, Name)
	}
	return code, nil
}

func matchStatus(s string) (contract.MatchStatus, error) {
	switch s {
	case "SCHEDULED", "TIMED":
		return contract.StatusScheduled, nil
	case "IN_PLAY", "LIVE", "EXTRA_TIME", "PENALTY_SHOOTOUT":
		return contract.StatusLive, nil
	case "PAUSED", "SUSPENDED":
		return contract.StatusPaused, nil
	case "FINISHED", "AWARDED":
		return contract.StatusFinished, nil
	case "POSTPONED":
		return contract.StatusPostponed, nil
	case "CANCELLED":
		return contract.StatusCancelled, nil
	default:
		return "", fmt.Errorf("unknown match status %q", s)
	}
}

// seasonName turns season dates into our season name, "2026-27". Contract v1 only
// has cross-year seasons, so a season inside one calendar year is an error rather
// than a name every client would reject.
func seasonName(s apiSeason) (string, error) {
	start, err := time.Parse(time.DateOnly, s.StartDate)
	if err != nil {
		return "", fmt.Errorf("season start date: %w", err)
	}
	end, err := time.Parse(time.DateOnly, s.EndDate)
	if err != nil {
		return "", fmt.Errorf("season end date: %w", err)
	}
	if start.Year() == end.Year() {
		return "", fmt.Errorf("single-year season %d is not supported by contract v1", start.Year())
	}
	return fmt.Sprintf("%d-%02d", start.Year(), end.Year()%100), nil
}

// parseForm converts "W,D,L" into our order: oldest first, at most 5. It assumes the
// provider lists the most recent result first; unverified, because the free tier
// returns null form (checked 2026-11-22).
func parseForm(s *string) ([]contract.FormResult, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	parts := strings.Split(*s, ",")
	form := make([]contract.FormResult, 0, len(parts))
	for _, p := range parts {
		switch r := contract.FormResult(strings.TrimSpace(p)); r {
		case contract.FormWin, contract.FormDraw, contract.FormLoss:
			form = append(form, r)
		default:
			return nil, fmt.Errorf("bad form %q", *s)
		}
	}
	form = form[:min(len(form), 5)]
	slices.Reverse(form)
	return form, nil
}
