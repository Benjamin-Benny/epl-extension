# CLAUDE.md

Context and rules for Claude Code in this repo. Read this before every task.

## What this is

**Matchday** (working name): a browser new-tab extension for football fans. Phase 1 covers the
English Premier League: a countdown to the next match, the next 3 fixtures, the league
table and a search bar. Later phases add a favourite club (theme, players, highlighted
row), matchday states, more competitions (La Liga, Champions League) and player stats.

It is the successor to `~/wc26-extension` (the World Cup 26 prototype: vanilla JS, no
build step, no permissions). This project keeps its spirit (fast, few permissions) but
adds a build, real data and a backend.

## Architecture (do not deviate without asking)

```
football API ──(Go ingest worker, on a schedule)──► static JSON on a CDN ──► extension
                                                     /v1/{competition}/*.json
```

- **The extension never calls a football API.** API keys never ship in the bundle, and
  user count never touches the provider's rate limit. The extension only reads static
  JSON from the CDN.
- **The backend is a stateless ingest worker, not a request-serving API.** It fetches
  from the provider, normalizes to our contract, and publishes JSON files. No database.
  Traffic scales with the CDN, not with our code.
- **Provider-agnostic.** All provider-specific code sits behind a `Provider` interface in
  one package. Swapping football-data.org for API-Football must touch only that package.
- **Our own stable IDs.** Teams are identified by our slug (`arsenal`, `man-city`), never
  a provider ID. Users store our slug; provider IDs are mapped in the backend.
- **Versioned, competition-keyed paths.** `/v1/epl/fixtures.json`. Adding La Liga is
  `/v1/laliga/...` with zero contract change. Breaking changes go to `/v2/`.
- **Times are UTC ISO 8601 in data.** The client formats them in the user's local zone.

## Repo layout

```
epl-extension/
├── CLAUDE.md
├── Makefile                 ← one entry point: make dev | test | lint | build
├── contracts/               ← the data contract (source of truth)
│   ├── schema/*.schema.json
│   └── examples/*.json      ← golden files, validated by BOTH sides' tests
├── backend/                 ← Go module
│   ├── cmd/ingest/          ← main: --once (cron) or --loop (long-running)
│   └── internal/
│       ├── contract/        ← Go types mirroring contracts/schema
│       ├── provider/        ← Provider interface + footballdata/ adapter
│       ├── teams/           ← slug ↔ provider-id mapping, names, codes, colours
│       ├── ingest/          ← orchestration: fetch → normalize → publish
│       ├── publish/         ← Publisher interface: fs (dev) and s3 (R2, prod)
│       └── config/          ← env parsing + validation
├── extension/               ← WXT + React + TypeScript
│   └── src/
│       ├── entrypoints/newtab/
│       ├── features/        ← fixtures/, standings/ (UI + hooks per feature)
│       ├── data/            ← api client, cache, zod schemas, types
│       └── lib/             ← small shared helpers (time formatting, etc.)
├── prompts/                 ← Claude Code task prompts, by phase
└── .github/workflows/       ← CI (lint + test) and the scheduled ingest job
```

## Coding standards

General
- Clean and simple beats clever. Small functions, clear names, no speculative abstraction.
  Add an interface only where a second implementation exists or is planned (Provider,
  Publisher).
- One task = one focused change = one commit (Conventional Commits: `feat:`, `fix:`,
  `chore:`, `test:`, `docs:`).
- No dead code, no commented-out code, no TODOs without a linked reason.
- Secrets only via env vars. `.env` is git-ignored; keep `.env.example` current.

Go (backend)
- Latest stable Go, standard library first (`net/http`, `log/slog`, `encoding/json`, `context`).
  Add a dependency only when the stdlib is clearly worse (e.g. AWS SDK for S3/R2).
- `gofmt`, `go vet` and `golangci-lint` clean.
- Pass `context.Context` as the first argument to anything that does I/O. Respect
  cancellation. Graceful shutdown on SIGINT/SIGTERM.
- Wrap errors with `%w` and context (`fmt.Errorf("fetch standings: %w", err)`). Never
  swallow errors; never `panic` outside `main`.
- Define interfaces where they are consumed, keep them small.
- Table-driven tests. Provider tests use recorded JSON fixtures in `testdata/` and an
  `httptest.Server`. No test hits the real network.
- Structured logs (`slog`, JSON in prod). Log once at the boundary, not at every layer.

TypeScript (extension)
- `strict: true`, no `any`, no non-null assertions to silence the compiler.
- ESLint + Prettier clean. Functional React components and hooks only.
- Validate all network data with zod at the boundary (`data/`); UI code only sees typed,
  validated data.
- Feature folders: a feature owns its components, hooks and tests.
- Vitest for unit tests (data layer, time formatting, cache logic).

Extension rules (Chrome Web Store)
- Minimum permissions. Phase 0 needs `storage` only. Data is fetched from our CDN, which
  must send `Access-Control-Allow-Origin: *`, so no `host_permissions` are needed.
- The new tab must paint instantly: render cached data first, refresh in the background
  (stale-while-revalidate). Never block first paint on the network.
- Search (Phase 1) must use the `chrome.search` API so it respects the user's default
  search engine. Never hard-code a search provider (the wc26 prototype did; don't copy
  that).
- No remote code. No analytics in Phase 0.

## Data source

- Phase 0–3b: football-data.org free tier (10 requests/min, includes the Premier League,
  La Liga and the Champions League). Token in `FOOTBALL_DATA_TOKEN`.
- Phase 3c: a paid provider for player stats, added as a second `Provider` adapter.

## Commands (keep these working)

- `make dev`: run ingest once into `./out` and start the extension dev server pointed at it
- `make test`: Go tests + extension tests + contract validation
- `make lint`: golangci-lint + eslint + prettier check
- `make build`: production extension zip + ingest binary
