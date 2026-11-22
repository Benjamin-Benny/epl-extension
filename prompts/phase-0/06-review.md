# 06: Independent review of Phase 0

Run this in a **fresh Claude Code session** (Opus 5.5) that has not seen the build
sessions. You are a reviewer, not the author: do not fix anything yet.

Read `CLAUDE.md`, then review the whole repo against it. Report findings ranked by
severity, each with file:line, what is wrong, and a concrete failure scenario.

Check specifically:

1. **Architecture**: does the extension ever call a provider directly? Do provider IDs
   leak into output? Is provider-specific code confined to `provider/footballdata`?
2. **Correctness**: rate limiting is shared across all calls; retries honour
   `Retry-After`; validation failure really publishes nothing; `meta.json` is written
   last; writes are atomic.
3. **Extension**: first paint never waits on the network; the cache is never overwritten
   by an error; the countdown interval is cleaned up; timezones are correct (try a user
   in IST and one in America/Los_Angeles around a UK clock change); permissions are
   exactly `["storage"]`.
4. **Security**: no secrets in the repo, logs or bundle; zod validation at every network
   boundary; no remote code.
5. **Standards**: lint clean, no `any`, errors wrapped, contexts passed, tests that
   would actually catch regressions (not just happy paths).
6. **Scalability**: can we add `/v1/laliga/` by adding config and a mapping file only?
   If not, what blocks it?

End with a short verdict: ready for Phase 1, or the list of must-fix items.
