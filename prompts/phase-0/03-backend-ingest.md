# 03: Backend ingest worker (Go)

Read `CLAUDE.md` and `contracts/README.md` first. The contract types already exist in
`backend/internal/contract`.

## Goal

`go run ./cmd/ingest --once --out ../out` (from `backend/`) fetches Premier League fixtures
and standings from football-data.org, normalizes them to our contract, and writes
`out/v1/epl/{meta,fixtures,standings,teams}.json` under the repo-root `out/`.

## Design

```go
// provider: everything provider-specific lives behind this.
type Provider interface {
    Fixtures(ctx context.Context, comp CompetitionID, from, to time.Time) ([]contract.Match, error)
    Standings(ctx context.Context, comp CompetitionID) ([]contract.StandingRow, error)
}

// publish: where JSON ends up.
type Publisher interface {
    Put(ctx context.Context, path string, body []byte, cacheControl string) error
}
```

- `provider/footballdata`: an HTTP client with a base URL (injectable for tests), the token
  sent in a header, a timeout, and a **rate limiter shared by all calls** that stays under
  10 requests per minute (use `golang.org/x/time/rate` or a simple ticker; justify the
  choice). Retry with exponential backoff and jitter on 429/5xx, at most 3 attempts,
  honouring `Retry-After`. Map provider team IDs to our slugs through `internal/teams`;
  an unknown team ID is an error that is logged with the ID, and never silently dropped.
- `teams`: the single place that holds our 20 teams (slug, names, code, colours) and the
  football-data.org ID for each. It also produces `teams.json`. Embed the data with
  `//go:embed` from a JSON file, not hard-coded Go literals.
- `ingest`: orchestration only: fetch → validate (non-empty, 20 standings rows, sane
  dates) → marshal → publish. **If validation fails, do not publish** (keep yesterday's
  good data rather than serving broken data). Publish `meta.json` last.
- `publish/fs`: writes atomically (temp file + rename). `publish/s3` comes in prompt 05;
  only leave the interface ready.
- Cache-Control: `public, max-age=300, stale-while-revalidate=3600` for data files.
- `--once` runs one cycle and exits non-zero on failure (for cron). `--loop` runs on an
  interval (default 15 minutes, from config) until cancelled. Same code path for both.
- Config from env with validation at startup: a missing token is a clear error, not a
  panic. Config is passed as a struct; no globals.

## Tests (no real network)

- `footballdata`: an `httptest.Server` serving recorded responses from `testdata/`
  (record one real response by hand with my token, and strip anything personal). Cover
  the happy path, 429 then success, 500 exhausting retries, and an unknown team ID.
- `ingest`: a fake Provider and an in-memory Publisher. Cover success writing all files,
  and validation failure writing nothing.
- The output of a full `--once` run validates against `contracts/schema` (reuse
  `make contracts`).

## Out of scope

The S3/R2 publisher, deployment, live-score polling and adaptive schedules (later
prompts and phases).

## Definition of done

- With `.env` set, `make ingest-once` writes the four files to the repo-root `out/v1/epl/` with real data.
- `make test` and `make lint` pass. Show me a sample of `fixtures.json` from a real run.

Commit: `feat(backend): ingest worker with football-data.org provider`
