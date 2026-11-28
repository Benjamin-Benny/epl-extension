# 05: States, performance and store assets

Read `CLAUDE.md` and `prompts/phase-1/README.md`. Everything is built; this prompt makes
the edges as good as the middle.

## States

- **First-ever load (no cache):** the skeleton matches the real layout block for block,
  so nothing jumps when data arrives.
- **Error, no cache:** a friendly message in the design, with retry.
- **Stale:** the quiet "Updated X ago" line, designed in. Decide where it lives.
- **Partly missing data:** if `teams.json` fails but fixtures and standings load, show
  them with slugs or codes, not next to an error alert. (Phase 0 review, finding #13.)
- **Offline:** cached data with the stale line, no error.

## Performance

- The first paint uses cached data with no layout shift. Measure in the browser pane (a
  `PerformanceObserver` for `layout-shift` and the paint timing) on a warm cache and
  report the numbers.
- Report the built JS, CSS and font sizes compared with the end of 01. Explain anything
  that grew by more than 20%.
- `useCompetitionData` stops re-reading storage on every 5-minute tick when nothing
  changed (review finding #13).

## Tests

- A test for `useCompetitionData` (review finding #10): it renders cached data before
  any fetch resolves, and it clears its interval on unmount. Use `fakeBrowser` and a
  fetch that never resolves.

## Time zones

Check the whole page, not just the helpers, by running the built new tab in the browser
pane under several emulated zones: Europe/London, Asia/Kolkata, America/Los_Angeles,
Australia/Sydney and Pacific/Auckland. Do it for a kickoff near local midnight and
across the UK clock change. Dates, "today/tomorrow" wording and grouping by day must
follow the user's zone, not the UK's. Report what you checked.

## Store assets (files only, nothing published)

- Icons at 16, 32, 48, 96 and 128 in the new design. Original artwork: no ball or crest
  that imitates the Premier League's or a club's.
- 1280×800 screenshots of the real new tab: normal, live match and offline. Put them in
  `store/`.
- A short and a long store description in `store/listing.md`, plus the permission
  justifications for `storage` and `search`. No claims of affiliation with the Premier
  League.

## Constraints

- Do not change the data contract or the backend.
- Do not publish anything to the Chrome Web Store; that needs the user's account.
- Keep `WXT_DATA_BASE_URL` on the `r2.dev` URL; moving to a custom domain is a separate
  decision by the user.

## Definition of done

- Screenshots of every state above.
- `make test` and `make lint` pass, and `make build` produces the zip.

Commit: `feat(extension): polished states, performance and store assets`
