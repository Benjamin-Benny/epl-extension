# Phase 1: The real new tab

**Goal:** a shippable Premier League new tab, worth keeping. It is a purple "matchday night" stadium
scene with football players, a big countdown to the next match, the next 3 fixtures, the
league table and a search bar that respects the user's default search engine.

**Out of scope for now:** favourite club, La Liga, Champions League, player stats and a
custom data domain. The data stays on the `r2.dev` URL until traffic needs a custom domain.

**Done when:** a new tab paints the designed page instantly from the cache, in any time
zone. It looks right
at 1280×800 and 1920×1080 and is usable at 1024 wide. Searching uses the browser's
default engine. Permissions are exactly `["storage", "search"]`. `make test` and
`make lint` pass, and a fresh-session review (06) finds no must-fix items.

## How to run these prompts

Same as Phase 0: one prompt per session, in order, plan mode first, review the diff,
`make test`, commit. Prompts 02 to 04 build on the design system from 01, so do not
reorder them.

| # | Prompt | Model | Why this model |
|---|---|---|---|
| 01 | `01-design-system.md` | Opus 5.5 | Visual direction and tokens every later screen depends on |
| 02 | `02-countdown-fixtures.md` | Sonnet 5.5 | Clear spec on top of the design system |
| 03 | `03-standings.md` | Sonnet 5.5 | Clear spec; mostly layout and accessibility |
| 04 | `04-search.md` | Sonnet 5.5 | Small, but adds a permission: read the constraints |
| 05 | `05-states-polish.md` | Opus 5.5 | Edge cases, performance and store assets need judgment |
| 06 | `06-review.md` | Opus 5.5, **fresh session** | An independent review, not Claude grading its own work |

**Visual checks:** from 01 on, every prompt ends with screenshots of the built new tab.
Serve `extension/.output/chrome-mv3` and the data with `make serve-data`, open it in
the browser pane, and include the screenshots in the summary. Do not just say it looks
right.

## Design direction (decided)

The reference is the user's mockup, `prompts/phase-1/reference/mockup.png` (kept locally and git-ignored, because it shows real players).
- **Night stadium scene:** a deep purple to violet sky, floodlights, the pitch and
  crowd along the bottom, and football players on the left.
- **Search** sits in the centre as a large white pill.
- **League table** is a translucent dark card at the top right.
- **Our additions:** a countdown hero and the next fixtures, in the open space below
  the search.

**What we must not copy from the mockup.** It is AI-generated and shows real,
recognisable players in real club kits with club crests, plus Premier League and Google
logos. A store listing with real people's likenesses or club and league trademarks
risks rejection and takedowns. So:
- No Premier League, club, Google or sponsor logos or crests. Teams show as a
  colour chip and a name.
- Players are **original, non-identifiable figures**: stylised silhouettes or
  illustrations with generic kits in neutral colours, no real faces, names or numbers.
  The figures come from an SVG we draw ourselves, or a photo the user supplies and
  has a licence for, dropped into `src/assets/hero/`. Nothing is generated from or
  traced over real people.
- The page doesn't name a search engine and doesn't show the mockup's shortcut row
  (Chrome's own shortcuts need the `topSites` permission; out of scope).
- Every colour goes through CSS custom properties, so a later theme is a small change.
