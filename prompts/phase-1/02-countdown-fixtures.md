# 02: Countdown hero and next fixtures

Read `CLAUDE.md`, `prompts/phase-1/README.md` and `src/styles/tokens.css`. Use the base
components in `src/ui/`. `selectUpcoming`, `Countdown` and the time helpers exist from
Phase 0: extend them, do not rewrite them.

## Countdown hero

- The next match from `selectUpcoming`: both teams (full names, with club colour
  accents) and a big countdown in days / hours / minutes / seconds. Hide days when it is
  0. Seconds tick and the rest doesn't move: use tabular numbers and fixed-width cells.
- Below it: the kickoff in the user's local time and zone ("Sat 29 Nov, 20:00 GMT+5:30"
  style, via `Intl`), matchday number and venue (if present; the free tier gives null).
- **Live:** when the match is `live` or `paused`, replace the countdown with the score
  and a pulsing "LIVE" (or "HT" for `paused`; no pulse with reduced motion). The data
  refreshes every 5 minutes, so do not show a match clock.
- **Kicked off but data not updated yet:** a `scheduled` match past its kickoff shows
  "Kick-off" rather than a negative or zero countdown.
- No upcoming match in the window: a calm empty state ("No Premier League matches in
  the next 30 days").

## Next fixtures

- The following matches (up to 3, after the hero match), each as a compact row: day and
  local time, both `TeamChip`s, and the status if not plain scheduled (postponed shows
  "Postponed", not a time).
- Group by day if two are on the same day.

## Accessibility

- The countdown has an accessible label that updates once a minute, not every second (an
  `aria-live` region ticking every second is unusable with a screen reader).
- Team names are text, not only colour.

## Tests (Vitest)

- A pure `countdownParts(msLeft)` (days / hours / minutes / seconds, hiding days, never
  negative).
- The hero's state choice as a pure function: countdown / live / half-time / kick-off /
  empty.
- Kickoff formatting for a user in `Asia/Kolkata` and in `America/Los_Angeles` around
  the UK clock change (last Sunday of October), which Phase 0 did not test.

## Definition of done

- Screenshots: the normal countdown, a live match and the empty state. For the last
  two, temporarily point `make serve-data` at a hand-edited copy of `out/` and do not
  commit it.
- `make test` and `make lint` pass.

Commit: `feat(extension): countdown hero and next fixtures`
