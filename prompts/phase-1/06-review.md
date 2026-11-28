# 06: Independent review of Phase 1

Run this in a **fresh Claude Code session** (Opus 5.5) that has not seen the build
sessions. You are a reviewer, not the author: do not fix anything yet.

Read `CLAUDE.md` and `prompts/phase-1/README.md`, then review the extension against
them. Report findings ranked by severity, each with file:line, what is wrong, and a
concrete failure scenario.

Check specifically:

1. **Instant paint**: does anything block the first paint on the network or on fonts?
   Is there layout shift between the skeleton, cached data and fresh data?
2. **Search**: is it only `chrome.search` with no engine named anywhere? Are permissions
   exactly `["storage", "search"]`, and does `CLAUDE.md` match?
3. **Time**: are countdown and kickoff correct for users in IST and America/Los_Angeles,
   across the UK clock change, and at midnight boundaries? Does "kick-off" show instead of
   a negative countdown?
4. **States**: live, half-time, postponed, empty window, offline, error, partly missing
   data. Try each by serving hand-edited JSON.
5. **Accessibility**: contrast (measure, do not guess), keyboard use, table semantics,
   no `aria-live` ticking every second, reduced motion.
6. **Likeness and branding**: no recognisable real players, club crests, kits with
   sponsors, or Premier League or Google logos anywhere in the page or assets. List
   any hard-coded colours that bypass the tokens.
7. **Standards**: lint clean, no `any`, no non-null assertions, tests that would catch
   regressions, bundle size sensible.
8. **Store readiness**: no Premier League or club branding in the icons, screenshots or
   listing, and the permission justifications are accurate.

Take screenshots in the browser pane to support visual findings.

End with a short verdict: ready to submit to the Chrome Web Store, or the list of must-fix items.
