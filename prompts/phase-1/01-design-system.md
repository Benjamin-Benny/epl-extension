# 01: Design system and page layout

Read `CLAUDE.md` and `prompts/phase-1/README.md` (the design direction is decided there).
The data layer and an unstyled new tab exist from Phase 0. Do not change the data layer.

## Goal

The new tab looks like the reference mockup (`prompts/phase-1/reference/mockup.png`),
within the "must not copy" rules in the README. This prompt covers the tokens, type,
background scene, page grid and the base components that 02 to 05 build on. The
existing unstyled sections move into the new layout as they are; 02 and 03 redesign
their contents.

## Background scene (`src/assets/hero/`)

- Full-bleed and fixed behind the content, drawn in layers:
  - a purple-to-violet sky gradient with a pink glow on the horizon;
  - floodlights and a stadium stand along the bottom right, and the pitch at the bottom;
  - a group of 3 to 5 original football player figures on the left.
- Draw it as one optimised SVG (or SVG plus CSS gradients). If the user supplies a
  licensed photo instead, use it as a WebP of at most 300 kB, with the same layers as
  the fallback.
- The figures must not be recognisable people: silhouettes or flat illustration, generic
  kits, no crests, numbers or names.
- Content stays readable over the scene: a scrim or gradient behind the text areas,
  and AA contrast measured against the busiest part of the background behind them.
- Make the scene behave like a cover image: fill the window from 1024 to 2560 wide,
  keep the players visible on the left, and never let them sit under the search or the
  table.

## Design tokens (`src/styles/tokens.css`)

- Colour as CSS custom properties, taken from the mockup's palette (deep purple, violet,
  floodlight white, a pink accent): background layers (page, surface, raised), text
  (primary, secondary, muted), one accent, state colours (live, error, stale), borders.
- Every pair used for text must meet WCAG AA contrast. List the ratios in the summary.
- Spacing scale, radii, a type scale and motion durations. `prefers-reduced-motion`
  turns motion off.

## Type

- One condensed display face for the countdown and headings, and one text face with
  tabular numbers for times and the table.
- **Bundle the fonts** (e.g. `@fontsource-variable/*` packages). No requests to font
  CDNs: the new tab must work offline and paint instantly.
- Use `font-display: block` only if it causes no visible delay; otherwise use `swap`
  with metric-matched fallbacks so nothing shifts.

## Layout

- Desktop first, following the mockup:
  - Search (04) sits in the centre column, about a third of the way down.
  - The countdown hero and next fixtures (02) go below the search, in the centre column.
  - The table (03) is a translucent card at the top right. It shows the top 5 to 6 rows
    and expands to all 20 within the card.
- Works from 1024 to 2560 wide. Nothing scrolls sideways.
- Plain CSS (CSS modules or a single stylesheet per feature). No UI framework or CSS-in-JS
  runtime.

## Base components (`src/ui/`)

Only what 02 to 05 will use: `Card` (surface + heading slot), `TeamChip` (club colour
bar + short name or code, from `teams.json` colours, with text colour from
`colors.text`), `Skeleton` (block shimmer that respects reduced motion).

## Constraints

- No new permissions, no network requests other than the data layer's.
- Report the built new-tab JS and CSS size, plus the font files' size. Fonts should stay
  under about 150 kB in total (use subsets: Latin is enough).

## Definition of done

- Screenshots of the built new tab at 1280×800 and 1920×1080 with real data.
- `make test` and `make lint` pass.

Commit: `feat(extension): design system and page layout`
