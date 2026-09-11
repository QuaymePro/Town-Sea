# Stage-11A Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Property edit UI | DONE | 255bbf2 | check 0 err; live PUT title/features/status | stay+toast, dirty guard, inline errors, 403→not-found UI |
| B | Create new listing UI | DONE | 255bbf2 | check 0 err; live POST 201 draft → edit flow | draft default, → edit?id= on save |
| C | Photo upload + management | DONE | 255bbf2 | live vs real B2: 3×201, list 3, reverse OK, del→2 + cover | XHR progress, sequential, SortableJS+rollback, confirm delete, Primary |
| D | Features JSONB editor | DONE | 255bbf2 | live round-trip (year_built 2021→2022 bool/num preserved) | datalist + free-form, auto-detect types |
| E | Map picker lat/lng | DONE | 255bbf2 | live: picker coords → radius search hit | click+drag+manual+clear, pair validation |
| F | Dashboard card actions + status modal | DONE | 6e38ed2 | live status cycle pub→arch→draft via same PUT shape | Edit/View/Status×3, full-object PUT |
| G | Backend unchanged verification | DONE | — | `git diff --name-only -- '*.go'` empty for app code; unit+integration green | seed.go INSERT fix is dev-script only (flagged) |

## Commits

| Hash | Section | Description |
|------|---------|-------------|

## Recheck (Section 1, real evidence)

- `go build ./...` → 0 (BASE_BUILD:0, job sh_08c882b0)
- `go vet ./...` → 0 (BASE_VET:0)
- `gofmt -l .` → empty (BASE_FMT_DONE; only pre-existing stat-noise in status, no content diff)
- `migrate version` → 11 (all tables through Stage-10 present)
- `go test ./...` → all ok (UNIT11A:0)
- Integration `-p 1` → pending rerun at the end (backend untouched; will confirm parity)
- `.env` auto-load → verified in Stage-10 hotfix; will re-verify at the end per Section 1.5
- NOTE 2026-09-11: `internal/property/alerts.go` debug-log change seen 09-09 is gone from the tree (owner committed/reverted overnight); box very slow for node jobs (Defender-like crawl), jobs need long windows

## Decisions

- Static `edit?id=` route (no SSR dynamic routes — Stage-09 convention)
- Backend 403 mapped to not-found UI (backend returns 403 cross-agent; UI shows 404 screen, no backend change)
- SortableJS for drag reorder (vanilla-TS architecture; @dnd-kit is React-only)
- Features value auto-detect on save (no type dropdown)
- Shared `src/lib/property-form.ts` for new + edit (no duplication)
- Legacy `/properties/new` preserved untouched
