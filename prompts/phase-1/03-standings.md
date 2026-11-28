# 03: League table

Read `CLAUDE.md`, `prompts/phase-1/README.md` and `src/styles/tokens.css`. Use the base
components in `src/ui/`.

## Table

The table is a translucent dark card at the top right, as in the mockup. By default it
shows the top 6 rows, with a "Full table" toggle that expands to all 20 within the card,
which then scrolls. The toggle state is kept in `storage.local`.

- Each row: position, team (`TeamChip` with short name), P, W, D, L, GD, Pts. GD
  shows a sign (+5, 0, −3, with a real minus sign). Points are bold.
- Form: up to 5 small W/D/L markers, oldest on the left, with a text label for screen
  readers. The free tier returns `null` form: then hide the column entirely, do not show
  empty dots.
- Subtle zone markers on the left edge: top 4 (Champions League) and bottom 3
  (relegation), with a small legend. Keep the zone sizes in one constant with a comment;
  they change with UEFA coefficients and are not in our data.
- Fits the column at 1280 wide with no sideways scroll. If space is tight, hide W/D/L
  before anything else.
- A sticky header row when the expanded table scrolls inside the card.

## Accessibility

- A real `<table>` with `<caption>` (visually hidden is fine), `<th scope="col">` and a
  row header per team.
- Abbreviated headers have full names (`<abbr title="Goal difference">GD</abbr>` or
  similar).

## Tests (Vitest)

- GD formatting and the zone helper (position → `ucl | relegation | null`).
- Rendering with `form: null` hides the form column; with form it shows oldest first.

## Definition of done

- Screenshots of the table at 1280×800 and 1920×1080.
- `make test` and `make lint` pass.

Commit: `feat(extension): league table`
