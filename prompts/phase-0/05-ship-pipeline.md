# 05: CI, R2 publishing and scheduled ingest

Read `CLAUDE.md` first. **Do not create accounts, buckets or secrets yourself.** When
something needs my Cloudflare or GitHub account, stop and give me exact click-by-click
steps, then continue once I confirm.

## Goal

1. CI runs lint and tests on every push.
2. The ingest worker publishes to Cloudflare R2 every 15 minutes, with no server to run.
3. The extension's production build points at the public R2 URL.

## Tasks

1. **`publish/s3`**: a Publisher that uses the AWS SDK for Go v2 against R2's
   S3-compatible endpoint (endpoint, bucket, keys from env). It sets `Content-Type:
   application/json` and our Cache-Control. Integration-test it against an
   `httptest`-based fake or a MinIO container in CI; never against real R2 in tests.
   Choose the publisher by config (`PUBLISH_TARGET=fs|s3`).
2. **R2 setup steps for me**: create the bucket, enable public access (r2.dev URL for
   now, custom domain later), and add a CORS rule allowing `GET` from any origin. Give
   me the exact JSON for the CORS policy.
3. **`.github/workflows/ci.yml`**: on push and PR, run Go (lint + test) and the extension
   (lint + typecheck + test + build) in parallel, plus `make contracts`. Cache Go modules
   and the pnpm store.
4. **`.github/workflows/ingest.yml`**: on schedule every 15 minutes plus manual
   `workflow_dispatch`. Build and run `ingest --once` with `PUBLISH_TARGET=s3`, with
   secrets from GitHub Actions secrets. Use a concurrency group so runs never overlap.
   Fail loudly (non-zero exit) on bad data.
   - Add a comment in the workflow: GitHub's scheduled runs can be delayed, and they
     pause on repos with no recent activity. That's fine for 15-minute data; Phase 3a
     (live scores) moves `--loop` mode to an always-on host. The binary already
     supports both modes.
5. **Production build**: `make build` produces the store-ready zip with the R2 base URL
   baked in through the env var. Document it in the README.

## Definition of done

- CI is green on GitHub.
- A manual run of the ingest workflow updates the four files in R2. `curl -I` shows the
  correct Content-Type, Cache-Control and CORS headers.
- The production build, loaded unpacked, shows live data from R2.

Commit: `feat: R2 publisher, CI and scheduled ingest`
