# Stage-10 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Database schema + sqlc | DONE | f552e34 | migrate up no-change (v11), down/up reversible, sqlc hash-stable | 000011 applied |
| B | Backend API endpoints | DONE | 29cb27d | integration TestSavedSearchCRUD/RunAndMatches green; live save→run→matches→pause→resume→delete | + numeric-filter coercion |
| C | Background alert processor | DONE | 0fe4c0e | TestAlertProcessorDigest green (digest content, baseline advance, no-resend); SMTP-gated boot logged live | cap 10/search, fetch 100 |
| D | Email alert content | DONE | 0fe4c0e | digest assertions in processor test (subject, name, links, manage footer) | multipart via SendHTML, 5/search in mail |
| E | Frontend save modal + magic | DONE | edeea66 | astro check 0 errors, 12-page build | button gated on /auth/me |
| F | Saved searches dashboard | DONE | edeea66 | same frontend suite | cards, badges, relative time, empty state |
| G | View Results manual run | DONE | edeea66 | code review: /properties?filters&page=1 + existing URL boot | — |
| H | Paused searches | DONE | edeea66 | processor ListActive skips; live pause/resume kept baseline, no send | — |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| f552e34 | A | saved_searches schema, queries, sqlc model |
| 29cb27d | B | saved-search CRUD, run, matches API with shared search path |
| 0fe4c0e | C+D | alert processor, SendHTML digests, server wiring |
| edeea66 | E–H | save modal with magic names, saved-searches dashboard |
| ab316b2 | — | progress log, contract doc, dev seed script |

Pushed `b1da617..ab316b2` to `origin/main`. Actions: uncheckable from here (no `gh` CLI; web fetch 404) — CI (`ci.yml`) will run on push; local suites replicate its gates (build, vet, gofmt, unit + integration tests, astro check/lint/build).
|------|---------|-------------|

## Recheck (Section 1, real evidence)

- `go build/vet/gofmt` → all green (job sh_08678fae7001DjUYZuukMrbtOm)
- `go test ./...` + integration + astro → pending (background)
- `migrate up` → needs explicit verification with DATABASE_URL
- Fresh start, no `.ai/stage-10-progress.md` existed

## Decisions

- All logic in `internal/property` (prompt allows "or similar package"); `notify.Sender` imported (no cycle)- Real Stage-05 filter key names stored (not prompt shorthand)
- UUIDv7 in app, no DB default (project convention)
- Routes under `/api/v1` (existing convention)
- `GET /:id/matches` additive endpoint required by locked dashboard badge
- last_alert_sent_at=NOW() at creation (no instant old-stock spam)
- `SendHTML` as separate additive method (Stage-07 `Send` untouched)
- `ALERT_INTERVAL` duration string, default 15m
- Processor cap 10/search after 100-fetch (spec C); email renders 5/search (spec D)
- Invalid `ALERT_INTERVAL` warns + defaults (spec C)
- Creation coerces numeric/boolean filter values to strings (query params are strings)
- `scripts/seed.go`: dropped godotenv import (env from shell) so `go build ./...` needs no new module
- Reverted accidental go.mod/go.sum toolchain bump (1.25.4 stays); probe files (cookies/login/inquiry) deleted uncommitted
