# 04: Extension data layer + raw new tab

Read `CLAUDE.md` and `contracts/README.md` first. zod schemas exist in
`extension/src/data/schemas.ts`.

## Goal

The new tab shows the next 3 fixtures (with a live countdown to the first) and the full
table, using data from `DATA_BASE_URL`. Plain, unstyled HTML is fine; Phase 1 does the
real design. The point is that the data flow is solid.

## Data layer (`src/data/`)

- `config.ts`: reads the data base URL from a WXT/Vite env var at build time. Dev points
  at a local static server serving the repo-root `out/` (add `make serve-data` using a
  one-line static server that sets the CORS header).
- `client.ts`: `fetchJson(path, schema)` with an `AbortController` timeout (5s), checks
  the status, parses with zod, and returns a typed `Result` (`{ ok: true, data } | { ok:
  false, error }`), never throwing into UI code.
- `cache.ts`: stale-while-revalidate over `chrome.storage.local`:
  - On new tab open: return cached data immediately if present (with its `fetchedAt`).
  - Refresh in the background if older than 5 minutes; write back on success.
  - On network failure, keep serving the cache. Never wipe good data with an error.
  - Key by contract path so new competitions just work.
- `useCompetitionData(competition)` hook: returns `{ fixtures, standings, teams, status:
  'loading' | 'ready' | 'stale' | 'error', updatedAt }`. One hook, used by the features.

## Features

- `features/fixtures/`: `selectUpcoming(fixtures, now, 3)` as a pure function (unit
  tested: skips finished matches, handles live ones, handles an empty week such as an
  international break). `Countdown` component: ticks every second with one interval,
  cleans it up on unmount, shows "LIVE" at kickoff. Times shown in the user's local zone
  via `Intl.DateTimeFormat` (no date library).
- `features/standings/`: renders all 20 rows using `teams.json` for names and codes.
- States: first-ever load with no cache shows a skeleton; error with no cache shows a
  friendly message and a retry button; stale data shows a quiet "updated X min ago".

## Tests (Vitest)

- `cache.ts` with a mocked `chrome.storage` and `fetch`: fresh cache, stale cache plus
  refresh, network failure keeping the cache, and invalid JSON rejected by zod.
- `selectUpcoming` and the time formatting helpers.

## Constraints

- Permissions stay `["storage"]`. If you think something needs more, stop and ask.
- No state library, no data-fetching library, no date library; React state and hooks
  are enough at this size.
- Bundle-size check: report the built new tab JS size; keep it small.

## Definition of done

- `make ingest-once && make dev`: a new tab shows real fixtures, a ticking countdown and
  the table. Reloading offline still shows cached data.
- `make test` and `make lint` pass.

Commit: `feat(extension): data layer with SWR cache and raw new tab`
