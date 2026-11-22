# Data contract (v1)

This folder is the **source of truth** for the JSON the ingest worker publishes and the
extension reads, served at `/v1/{competition}/*.json` (`epl` for now).

- `schema/`: JSON Schema (2020-12) files, one per published file.
- `examples/`: golden example files. Three checks run on them in `make test`:
  - `make contracts` validates them against the schemas (ajv, via
    `extension/scripts/validate-contracts.ts`).
  - The Go backend decodes them strictly (`backend/internal/contract`).
  - The extension parses them with zod (`extension/src/data/schemas.ts`).

  If a change breaks a golden file, it is a contract change.

The golden standings and results are made up but internally consistent. Teams, codes and
venues are the real 2026-27 Premier League.

## Rules for every file

- Field names are camelCase. Times are UTC ISO 8601 with a `Z` suffix
  (`2026-11-21T15:00:00Z`); the client formats them in the user's zone.
- Teams are referenced by our slug (`man-city`). No provider IDs anywhere.
- Nullable fields are always present with an explicit `null`, never a missing key.
- The client must ignore fields it does not know (zod objects strip them).

## Versioning

- Within `v1`, changes are **additive only**: new files and new fields. Old extensions
  must keep working.
- Removing or renaming a field, changing a type, making a field nullable, adding an enum
  value (old clients reject unknown values) or changing what a field means is breaking. It
  goes to `/v2/`, and `/v1/` keeps being published until old extensions have updated.
- `meta.json` carries `schemaVersion` (the major version, `1` here).

## `meta.json`

Which competition and season the files describe, and how fresh they are. `generatedAt` is
when the ingest run happened; `files.{fixtures,standings,teams}.updatedAt` is when each
file was last published. The worker is stateless and publishes every file on each
successful run, so today these all equal `generatedAt`; the per-file field leaves room to
publish files on different schedules later. `source` names the upstream provider for
debugging only; clients must not branch on it.

## `fixtures.json`

`matches[]`: matches from the last 7 days and the next 30 days, sorted by `utcKickoff`.

- `id`: our stable match ID, opaque to clients and unique within a competition season.
- `status`: `scheduled | live | paused | finished | postponed | cancelled`. `paused` is
  half-time or another stoppage in a match that has started.
- `matchday`: league round, `null` where there is none (cup knockouts).
- `home` / `away`: team slugs. `venue`: stadium name or `null`.
- `score`: `{ home, away }` once the match has started (`live`, `paused`, `finished`),
  otherwise `null`.

## `standings.json`

`rows[]`: the league table in position order. Each row has `position`, `team` (slug),
`played`, `won`, `drawn`, `lost`, `goalsFor`, `goalsAgainst`, `goalDifference`, `points`
and `form`. `form` is up to the last 5 results (`W`, `D`, `L`), **oldest first**, or `null`
if the provider has no form data.

## `teams.json`

`teams[]`: our own data per team, maintained in the backend (`internal/teams`), not copied
from the provider. `slug` (never changes once published), `name` ("Manchester City"),
`shortName` ("Man City"), `code` ("MCI") and `colors` (`primary`, `secondary`, and `text`
readable on `primary`; uppercase `#RRGGBB`). No crest URLs.
