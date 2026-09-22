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
| A — Storage interface + S3 presign client | done | go test (offline SigV4 assertions) + live GET 200 | `6934e22` | `SignedURL` on interface; S3 `PresignGetObject`; fake `mock-signed://<key>?ttl=<ttl>`; `Disabled` panics (never configured on private path) |
| B — resolveURL helper (`storage.URLResolver`) | done | 8 unit tests + integration fallback test | `3bbdb86` | Public base wins byte-for-byte; else presign; `KeyFromStoredValue` normalisation (key / public URL / legacy) |
| C — Config (`SIGNED_URL_TTL`, `SIGNED_URL_TTL_OG`) | done | go test ./internal/config | `403100a` | defaults 1h/168h; invalid → WARN + default; `Config.URLResolver(st)`; startup media-policy log; `.env.example` + `docs/storage.md` |
| D — Apply resolveURL at all media call sites | done | integration (media, avatar, fallback) | `0da0cfb` | property media list/detail/search/featured/saved, agent avatar/covers/directory, `/users/me`; response shapes unchanged |
| E — `?og=1` long-TTL path + 2 SSR frontmatter lines | done | integration og tests + live check (3600 vs 604800) | `9494c89` | `properties/:id?og=1`, `agents/by-slug/:slug?og=1`; both SSR detail pages fetch with `?og=1` |
| F — Tests (unit, integration, E2E) | done | see Verification below | `c2091d1` | integration: signed media list/detail, og TTL (cover + avatar), public-base fallback; E2E `signed-media.spec.ts` |

## Verification (2026-09-22)

- `go build ./...` exit 0; `go vet ./...` exit 0; `gofmt -l .` empty.
- `go test ./...` all ok; `go test -tags=integration -p 1 ./...` all ok (incl. new Stage-15 tests, forced with `-count=1`).
- Frontend: `npm ci` ok, `astro build` complete, `astro check` 0 errors / 0 warnings / 6 hints, `npm run lint` 0 errors.
- SSR `?og=1` grep confirmed on both detail pages (line 22 of each).
- E2E full suite: **52 passed / 1 failed / 2 skipped in 5.3m** — the 2 skips are the pre-existing production-build-only sitemap specs; all 3 storage-gated specs (property photo upload + both `signed-media.spec.ts` presign checks) ran against the real B2 bucket and **passed**. The 1 failure (`leads.spec.ts > admin bulk reassign moves leads`, `#d-q` hydration timing) is **pre-existing flake, unrelated to Stage-15** (no leads code touched; passes 3/3 in isolation immediately after).
- **Live B2 presign check: PASS** — real private bucket (`TownAndSea` @ `s3.eu-central-003.backblazeb2.com`, `STORAGE_PUBLIC_BASE_URL` unset): upload → `GET /api/v1/properties/:id` → `cover_thumbnail_url` carries `X-Amz-Algorithm=AWS4-HMAC-SHA256 … X-Amz-Expires=3600 … X-Amz-Signature=…`; **GET on the signed URL → 200** (image bytes returned); `GET …?og=1` → `X-Amz-Expires=604800` (7 days) and also **200**. Test property + user cleaned up afterwards.
- `.env` restored to its pre-stage state (`STORAGE_PUBLIC_BASE_URL` back in place) after the live check; scratch artifacts removed.
- GitHub Actions: **cannot verify from this environment** (no `gh` CLI, and `origin/main` is at stage-14b — pushes happen outside agent runs). The full local CI-equivalent battery above is green.

## Decisions / notes

- Baseline E2E run: pre-existing 3 skips = 2 sitemap (production-build-only) + 1 photo upload (requires exported `STORAGE_BUCKET`).
- `.env` (gitignored) points at a **real private B2 bucket** (`s3.eu-central-003.backblazeb2.com`), so the live presign check is runnable in this environment.
