# Data contract

This folder is the **source of truth** for the JSON the ingest worker publishes and the
extension reads, served at `/v1/{competition}/*.json`.

- `schema/`: JSON Schema files, one per published file.
- `examples/`: golden example files. **Both** sides validate them in their tests: the Go
  backend (`backend/internal/contract`) and the extension (zod schemas in
  `extension/src/data`). If a change breaks a golden file, it is a contract change.

Rules: times are UTC ISO 8601, teams use our stable slugs (never provider IDs), and
breaking changes go to `/v2/`. See `../CLAUDE.md`.

Prompt `prompts/phase-0/02-data-contract.md` fills these folders.
