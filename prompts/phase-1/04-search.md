# 04: Search bar

Read `CLAUDE.md` (the Search rule under "Extension rules") and
`prompts/phase-1/README.md`.

## Goal

A search box at the top of the new tab. It searches with **the user's default search
engine** through the `chrome.search` API (`browser.search.query` in WXT). The wc26
prototype hard-coded Google; do not copy that.

## Behaviour

- Enter runs `browser.search.query({ text, disposition: 'CURRENT_TAB' })`. Empty or
  whitespace-only input does nothing.
- No suggestions, no history, nothing stored, nothing sent anywhere else.
- A placeholder that does not name an engine ("Search the web").
- Chrome keeps focus in the address bar on a new tab, and extensions cannot take it. Do
  not fight that with focus hacks; `/` focuses the box (unless typing in another field).

## Permissions

- Add `"search"` to the manifest. Permissions become exactly `["storage", "search"]`.
- Update `CLAUDE.md` ("Phase 0 needs `storage` only") to say what Phase 1 needs and why.
- Chrome may show the user a new permission warning for `search`. Note in the summary
  what the warning says.

## Tests (Vitest)

With `fakeBrowser`: Enter calls `search.query` with the trimmed text and `CURRENT_TAB`;
empty input does not call it; `/` focuses the input but not while typing in it.

## Definition of done

- A screenshot with the search bar in place.
- In real Chrome (the user checks this; give them the steps): a search opens results in
  the user's default engine in the same tab.
- `make test` and `make lint` pass.

Commit: `feat(extension): search bar using the default search engine`
