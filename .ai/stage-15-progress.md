# Stage-15 Progress — S3 Presigned URLs for Private Media

Contract: `.ai/stages/15-signed-urls.md`. Commit per lettered section.

## Baseline (Step 1 recheck, 2026-09-20)

| Check | Result |
|---|---|
| `git log --oneline -5` | `127a292` stage-14b: E — E2E login rate-limit resilience (HEAD → main, origin/main) |
| `git status` | clean except pre-existing untracked scratch files (`Things.txt`, `home.html`, `props.json`, `smoke_check.py`, `frontend/e2e-*.txt`) |
| `go build ./...` | exit 0 |
| `go vet ./...` | exit 0 |
| `gofmt -l .` | empty |
| `go test ./...` | all packages ok |
| `npm run lint` | exit 0 (0 errors) |
| `npx astro check` | 0 errors, 0 warnings, 6 hints |
| Full E2E | **50 passed / 3 skipped / 53** in 3.0m (matches the Stage-14B baseline) |
| Stage-15 prior work | none (no `.ai/stage-15-progress.md`, no `15-signed-urls.md` before this stage) |

## Sections

| Section | Status | Verified | Commit | Notes |
|---------|--------|----------|--------|-------|
| A — Storage interface + S3 presign client | pending | — | — | |
| B — resolveURL helper (`storage.URLResolver`) | pending | — | — | |
| C — Config (`SIGNED_URL_TTL`, `SIGNED_URL_TTL_OG`) | pending | — | — | |
| D — Apply resolveURL at all media call sites | pending | — | — | |
| E — `?og=1` long-TTL path + 2 SSR frontmatter lines | pending | — | — | |
| F — Tests (unit, integration, E2E) | pending | — | — | |

## Decisions / notes

- Baseline E2E run: pre-existing 3 skips = 2 sitemap (production-build-only) + 1 photo upload (requires exported `STORAGE_BUCKET`).
- `.env` (gitignored) points at a **real private B2 bucket** (`s3.eu-central-003.backblazeb2.com`), so the live presign check is runnable in this environment.
