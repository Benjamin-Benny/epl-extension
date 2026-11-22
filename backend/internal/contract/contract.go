// Package contract defines the Go types that mirror the JSON schemas in contracts/schema.
//
// Nullable fields are pointers (or nil slices) so they encode as an explicit null,
// never a missing key: no field uses omitempty.
package contract

import "time"

// SchemaVersion is the major contract version, published under /v1/.
const SchemaVersion = 1

// Meta is meta.json.
type Meta struct {
	SchemaVersion int         `json:"schemaVersion"`
	Competition   Competition `json:"competition"`
	GeneratedAt   time.Time   `json:"generatedAt"`
	Source        string      `json:"source"`
	Files         Files       `json:"files"`
}

// Competition identifies the competition and season the files describe.
type Competition struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Season string `json:"season"`
}

// Files records when each published file last changed.
type Files struct {
	Fixtures  FileInfo `json:"fixtures"`
	Standings FileInfo `json:"standings"`
	Teams     FileInfo `json:"teams"`
}

// FileInfo describes one published file.
type FileInfo struct {
	UpdatedAt time.Time `json:"updatedAt"`
}

// Fixtures is fixtures.json.
type Fixtures struct {
	Matches []Match `json:"matches"`
}

// MatchStatus is the state of a match.
type MatchStatus string

// Match statuses. Paused means half-time or another stoppage in a started match.
const (
	StatusScheduled MatchStatus = "scheduled"
	StatusLive      MatchStatus = "live"
	StatusPaused    MatchStatus = "paused"
	StatusFinished  MatchStatus = "finished"
	StatusPostponed MatchStatus = "postponed"
	StatusCancelled MatchStatus = "cancelled"
)

// Started reports whether a match in this status has (or had) a score.
func (s MatchStatus) Started() bool {
	return s == StatusLive || s == StatusPaused || s == StatusFinished
}

// Match is one fixture. Home and Away are team slugs.
type Match struct {
	ID         string      `json:"id"`
	UTCKickoff time.Time   `json:"utcKickoff"`
	Status     MatchStatus `json:"status"`
	Matchday   *int        `json:"matchday"`
	Home       string      `json:"home"`
	Away       string      `json:"away"`
	Venue      *string     `json:"venue"`
	Score      *Score      `json:"score"`
}

// Score is a current or final score.
type Score struct {
	Home int `json:"home"`
	Away int `json:"away"`
}

// Standings is standings.json.
type Standings struct {
	Rows []StandingsRow `json:"rows"`
}

// FormResult is one entry in a team's recent form.
type FormResult string

// Form results.
const (
	FormWin  FormResult = "W"
	FormDraw FormResult = "D"
	FormLoss FormResult = "L"
)

// StandingsRow is one row of the league table. Form holds up to the last 5 results,
// oldest first; nil (encoded as null) when the provider has no form data.
type StandingsRow struct {
	Position       int          `json:"position"`
	Team           string       `json:"team"`
	Played         int          `json:"played"`
	Won            int          `json:"won"`
	Drawn          int          `json:"drawn"`
	Lost           int          `json:"lost"`
	GoalsFor       int          `json:"goalsFor"`
	GoalsAgainst   int          `json:"goalsAgainst"`
	GoalDifference int          `json:"goalDifference"`
	Points         int          `json:"points"`
	Form           []FormResult `json:"form"`
}

// Teams is teams.json.
type Teams struct {
	Teams []Team `json:"teams"`
}

// Team is our own data for one team, keyed by our stable slug.
type Team struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	Code      string `json:"code"`
	Colors    Colors `json:"colors"`
}

// Colors are uppercase #RRGGBB hex values. Text is readable on Primary.
type Colors struct {
	Primary   string `json:"primary"`
	Secondary string `json:"secondary"`
	Text      string `json:"text"`
}
