# 02: Define the data contract

Read `CLAUDE.md` first. This contract is the API between backend and extension for every
future phase, so design it carefully and keep it minimal.

## Goal

JSON Schemas, golden example files, Go types and TypeScript (zod) types for the static
files the CDN serves under `/v1/{competition}/`.

## Files to define (competition `epl` for now)

1. **`meta.json`**: `schemaVersion`, `competition` (`id`, `name`, `season`, e.g. `"2026-27"`),
   `generatedAt` (UTC ISO 8601), `source` (provider name, for debugging only), and
   `files` (each file's `updatedAt`), so the client can tell how fresh the data is.
2. **`fixtures.json`**: upcoming and recent matches. Per match:
   `id` (our stable string), `utcKickoff`, `status` (`scheduled | live | paused | finished
   | postponed | cancelled`), `matchday`, `home` / `away` (team slug), `venue` (nullable),
   `score` (nullable `{ home, away }`). Window: last 7 days + next 30 days, sorted by
   kickoff.
3. **`standings.json`**: `rows[]` with `position`, `team` (slug), `played`, `won`, `drawn`,
   `lost`, `goalsFor`, `goalsAgainst`, `goalDifference`, `points`, and `form` (last 5,
   e.g. `["W","D","L","W","W"]`, nullable if the provider lacks it).
4. **`teams.json`**: per team: `slug`, `name` ("Manchester City"), `shortName`
   ("Man City"), `code` ("MCI"), `colors` (`{ primary, secondary, text }` hex). This is
   OUR data, maintained in the backend, not copied from the provider. No crest URLs.

## Design rules

- Field names camelCase; all times UTC ISO 8601; no provider IDs anywhere in the output.
- Nullable is explicit (`null`), never a missing key.
- Additive changes only within `v1`; anything breaking means `/v2/`.
- Keep payloads small (the new tab reads them often); no nesting the client doesn't need.

## Tasks

1. `contracts/schema/*.schema.json` (JSON Schema 2020-12).
2. `contracts/examples/*.json`: realistic golden files for all four (a full 20-team
   table, ~15 fixtures across statuses, all 20 current Premier League teams in
   `teams.json` with correct short names and codes; colours are approximate kit colours).
3. `backend/internal/contract/`: Go structs matching the schemas, plus a test that
   decodes every golden file strictly (`DisallowUnknownFields`) and checks key invariants.
4. `extension/src/data/schemas.ts`: zod schemas plus inferred types, plus a Vitest test
   that parses every golden file.
5. A `make contracts` target (called by `make test`) that validates the golden files
   against the JSON Schemas (pick a small, well-maintained validator; tell me which and why).
6. `contracts/README.md`: one short section per file, and the versioning rules above.

## Definition of done

- Golden files validate against the schemas, and Go and TS both parse them in tests.
- Show me the four schemas and explain any field you added or dropped versus this spec.

Commit: `feat(contracts): define v1 data contract with golden examples`
