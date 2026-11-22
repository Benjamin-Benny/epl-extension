# Phase 0: Foundations

**Goal:** a new tab that shows real Premier League fixtures and the table, fed by our own
backend through a CDN. Unstyled is fine; the design comes in Phase 1.

**Done when:** opening a new tab shows the next fixtures and the table from live data,
`make test` and `make lint` pass, and CI runs on every push.

## How to run these prompts

1. `cd ~/epl-extension && git init && claude`
2. Run the prompts **in order**, one per session (`/clear` between them).
3. Paste a prompt in, then switch to **plan mode** (Shift+Tab) so Claude proposes a plan
   before writing code. Read the plan, correct it, then let it build.
4. After each prompt: review the diff, run `make test`, commit.

| # | Prompt | Model | Why this model |
|---|---|---|---|
| 01 | `01-scaffold.md` | Sonnet 5.5 | Well-defined setup work; fast and cheap |
| 02 | `02-data-contract.md` | Opus 5.5 | Design decisions that every later phase depends on |
| 03 | `03-backend-ingest.md` | Opus 5.5 | Interfaces, error handling, rate limits: worth the stronger model |
| 04 | `04-extension-data-layer.md` | Sonnet 5.5 | Clear spec once the contract exists |
| 05 | `05-ship-pipeline.md` | Sonnet 5.5 | CI and infrastructure config; needs your accounts |
| 06 | `06-review.md` | Opus 5.5, **fresh session** | An independent review, not Claude grading its own work |

Switch models inside Claude Code with `/model`.

**Agents:** use the main Claude Code agent for all build prompts. Let it use the built-in
**Explore** subagent when it needs to read `~/wc26-extension` or large docs (that keeps
the main context clean). For 06, start a brand-new session so the reviewer hasn't seen
the work being written.

## Before you start (one-time, by you)

- Get a free football-data.org API token, then `cp .env.example .env` and paste it in
  (after prompt 01 creates the file).
- Install: Go (latest), Node LTS, pnpm, golangci-lint.
- For prompt 05: a Cloudflare account (for R2 storage) and a GitHub repo.
  Claude will give you the exact steps; it must not create accounts for you.
