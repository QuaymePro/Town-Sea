# Stage-07: Notification Sending

**Objective:** Process the pending-only `notification_outbox` via an in-process ticker goroutine sending real SMTP email, with bounded retries, clean shutdown, and panic isolation. No real SMTP creds expected — mock-backed verification, honest SKIPPED for live send.

**Exit condition:** A–E DONE in `.ai/stage-07-progress.md`, each committed, all Section 10 checks green/SKIPPED-with-reason, Actions checked or honestly uncheckable.

---

## A. Email Sender + SMTP Client

| Criterion | Done looks like |
|---|---|
| Interface | `internal/notify.Sender`: `Send(ctx, To []string, Subject, BodyText string) error`. Fake in-package (records calls, scriptable failures/panics, no network) |
| SMTP impl | stdlib `net/smtp` + `SendMail` with `smtp.PlainAuth` (STARTTLS via Dial+StartTLS? Decision: `net/smtp.SendMail` handles STARTTLS automatically when offered; documented. Chosen over a third-party lib: zero new deps for a ~30-line client — same minimalism as prior stages) |
| Config | `SMTP_HOST, SMTP_PORT (default 587), SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM_ADDRESS` + placeholders in `.env.example`; empty host → sender Disabled (processor logs + skips, never dials) |
| Recipient | Resolved at send time from `recipient_user_id` → users.email (user may have been deleted → CASCADE already removed the row; still, lookup-then-send) |

## B. Database Changes

| Criterion | Done looks like |
|---|---|
| Columns | `attempts INTEGER NOT NULL DEFAULT 0 CHECK (>=0)`, `last_attempted_at TIMESTAMPTZ NULL` on `notification_outbox` via `000010_outbox_attempts.up/down.sql`, reversible |
| Queries | `ListPendingOutbox(limit)` (`status='pending' ORDER BY created_at ASC`), `ClaimOutboxEntry` (see idempotency), `MarkOutboxSent`, `MarkOutboxAttempt` (attempts+1, last_attempted_at), `MarkOutboxFailed` (status failed) |

## C. Background Processor

| Criterion | Done looks like |
|---|---|
| Loop | `internal/notify.Processor`: ticker **45s** (documented middle of suggested 30-60), batch **50** rows; started in `server.NewWithDB` (or Start — decide: Start, so tests constructing servers don't spawn goroutines; document), stopped via the existing graceful-shutdown path |
| Retry model | **Across-invocation with attempt counter** (plus immediate same-pass retry? NO — keep one model only): each pass claims rows, attempts send once per row per pass, increments attempts; attempts >= **3** → `failed`. Documented: simple, no backoff curves (fixed 0 delay between passes; the 45s ticker IS the backoff) |
| Idempotency | **Claim-first**: `UPDATE … SET status='sending', attempts=attempts+1 … WHERE id=$1 AND status='pending'` (conditional — only the claimer proceeds). Crash between claim and confirm → row stays `sending`, never re-picked (leans under-send, never double-send; documented tradeoff). `sending` is a new allowed status value (CHECK extended) |
| Panic isolation | Per-row `recover()` in the processing loop; panic → logged, row marked failed? NO — panic row: attempts already incremented at claim; mark `failed` only if attempts>=max else leave `sending`?? Simpler: on panic, mark failed immediately? Decision: panic counts as a failed attempt — requeue as pending only if attempts remain? That risks a poison row panicking every 45s forever (bounded: 3 then failed). Implement: on panic, run the same failure path as send-error (increment already done at claim; if attempts>=3 → failed else reset to pending). Hmm — but claim already flipped to sending... Let me simplify: claim sets sending+attempts+1; on EITHER error or panic: if attempts>=3 → failed else → back to pending (requeue). Document |
| Shutdown | `Stop()` closes ticker via context/done channel; `server.Shutdown` calls it (reuse Stage-00 graceful pattern in main.go — check); in-flight send finishes or ctx-cancelled (SMTP respects ctx? net/smtp doesn't take ctx — best-effort: stop ticking, wait for current pass with timeout. Document) |

## D. Email Templates

| Criterion | Done looks like |
|---|---|
| Content | Plain-text per event_type (`new_inquiry` — the only type Stage-04 writes; unknown types → logged + marked failed? NO — unknown → leave pending? Decision: unknown event_type → mark failed immediately (no template exists; retrying is pointless). Document): lead name/email/phone?, property title/address, message excerpt, link to lead detail (`/leads/detail?id=`) and property (`/properties/detail?id=`) using a configured base URL? Frontend base URL env... reuse PUBLIC_API_URL concept: add `APP_BASE_URL`? Minimal: link via relative path note? Decision: include `/leads/detail?id={lead}` path + configurable `APP_BASE_URL` env (default http://localhost:4321). Document |
| Recipient data | Joined at send time: lead (name/email/phone), property (title/address), agent email |

## E. Verification Tooling

| Criterion | Done looks like |
|---|---|
| Trigger | Real inquiry submission → outbox row → invoke processor pass directly in test (deterministic, no 45s waits) + assert sent/failed transitions on real DB rows; fake sender records rendered content |
| Live observe | Same path against dev DB with fake sender swapped? The processor in tests uses fake; binary wiring uses SMTP-or-disabled. E2E observed via integration test with fake (deterministic). No frontend changes |

---

## Verification Commands

```
migrate ... up / down 1 / up   # 000010
sqlc generate (twice, identical)
go build/vet, gofmt -l . (empty)
go test ./internal/notify -v                    # fake sender, templates, retry exhaustion, panic isolation
go test -tags=integration ./internal/notify -v  # real-DB claim/send/failed-stays-failed
# shutdown: server Shutdown stops ticker (unit test with short interval)
# real SMTP: SKIPPED (no creds) — stated plainly
# push + check Actions
```
