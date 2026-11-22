# Matchday

A browser new-tab extension for football fans. Phase 1 covers the English Premier League:
a countdown to the next match, the next 3 fixtures, the league table and a search bar.

A Go ingest worker fetches data from a football API on a schedule and publishes static JSON
to a CDN. The extension reads only that JSON and never calls the football API itself. See
[CLAUDE.md](CLAUDE.md) for the architecture, repo layout and coding standards.

## Prerequisites

- Go 1.27+
- Node LTS (see `.nvmrc`) and pnpm (`corepack enable pnpm`)
- golangci-lint v2 (built with Go 1.27+)
- Chrome (for `make dev`)

## Getting started

```bash
cp .env.example .env   # then paste your football-data.org token
make dev               # ingest once into ./out, then start the extension dev server
```

`make dev` opens a dev Chrome with the extension loaded. Open a new tab to see it.

## Commands

| Command            | What it does                                         |
| ------------------ | ---------------------------------------------------- |
| `make dev`         | Ingest once, serve `./out` and start the dev server  |
| `make ingest-once` | Fetch real data into `./out/v1/epl` and validate it  |
| `make serve-data`  | Serve `./out` on :8787 with CORS for the extension   |
| `make test`        | Go tests + extension tests + contract validation     |
| `make contracts`   | Validate golden files and a fake-provider ingest run |
| `make lint`        | golangci-lint + eslint + prettier check + type check |
| `make fmt`         | Format Go and extension code                         |
| `make build`       | `backend/bin/ingest` + production extension zip      |

## Layout

- `backend/`: Go ingest worker
- `extension/`: WXT + React + TypeScript new-tab extension
- `contracts/`: JSON schemas and golden examples (the data contract)
- `prompts/`: Claude Code task prompts, by phase
