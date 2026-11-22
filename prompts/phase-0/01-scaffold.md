# 01: Scaffold the monorepo

Read `CLAUDE.md` first; it is the source of truth for architecture and standards.

## Goal

Create the empty but working skeleton of this repo so that `make lint`, `make test` and
`make dev` all run successfully, before any real feature code exists.

## Tasks

1. **Root**
   - `.gitignore` (macOS, editors, node_modules, `.env`, `out/`, build artifacts, `*.zip`,
     `*.pem`). Reuse the good parts of `~/wc26-extension/.gitignore`.
   - `.env.example` with `FOOTBALL_DATA_TOKEN=`, `DATA_BASE_URL=http://localhost:8787/v1`.
   - `Makefile` with `dev`, `test`, `lint`, `build`, `fmt` targets that delegate to the
     backend and extension. Each target must work from a clean clone.
   - `.editorconfig`.
   - `README.md`: what this is, prerequisites, how to run, link to `CLAUDE.md`.

2. **Backend** (`backend/`)
   - `go mod init` (module path: ask me if unsure; default `github.com/<me>/epl-extension/backend`).
   - Directory layout exactly as in `CLAUDE.md`, each package with a `doc.go` stating
     its single responsibility in one sentence.
   - `cmd/ingest/main.go` that parses flags (`--once`, `--loop`, `--out`), loads config,
     sets up `slog`, handles SIGINT/SIGTERM via `signal.NotifyContext`, and exits cleanly.
     No ingest logic yet.
   - `.golangci.yml` with a sensible, not noisy, linter set (errcheck, govet, staticcheck,
     revive, gofmt, goimports, ineffassign, unused, errorlint, contextcheck).
   - One trivial test so `go test ./...` runs.

3. **Extension** (`extension/`)
   - Scaffold with WXT + React + TypeScript (use the current WXT CLI; check its docs
     rather than guessing flags). pnpm.
   - Manifest: name "Matchday", MV3, new tab override only, permissions `["storage"]`.
   - `tsconfig` strict. ESLint (typescript-eslint, react-hooks) + Prettier.
   - Vitest configured with one trivial test.
   - Folder layout from `CLAUDE.md` (`entrypoints/newtab`, `features/`, `data/`, `lib/`).
   - The new tab renders a placeholder "Matchday" heading.

4. **Contracts** (`contracts/`): empty `schema/` and `examples/` folders with a README
   explaining they are the source of truth (prompt 02 fills them).

## Constraints

- Latest stable versions of everything; check docs instead of relying on memory.
- No extra libraries beyond what's listed. Ask before adding anything.
- Don't write feature code; this is the skeleton only.

## Definition of done

- From a clean clone: `make lint` and `make test` pass.
- `make dev` loads the extension in a dev browser showing the placeholder new tab.
- Show me the final tree (excluding node_modules) and the Makefile.

Commit: `chore: scaffold monorepo (backend, extension, contracts)`
