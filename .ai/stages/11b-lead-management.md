# Stage-11B: Lead Management UI

**Objective:** Close the CRM loop in the UI — agent lead list, lead detail with inquiry history, status modal, admin single + bulk reassign, notification email deep link. Frontend + email templates only.

**Exit condition:** A–G DONE in `.ai/stage-11b-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## Reconciled decisions (read before implementing)

| Prompt/locked text | Reality / decision |
|---|---|
| Endpoints `/api/leads` (unversioned) | Real routes are versioned: `/api/v1/leads`, `/api/v1/leads/:id`, `PATCH /:id`, `GET /api/v1/inquiries/:id` |
| Detail 404 "matches Stage-02" | Backend returns **403** cross-agent (Stage-03 doc + code). Detail page maps 403 → identical not-found screen + client-side ownership check for edge cases. UI behaves 404; backend untouched (same reconciliation as 11A) |
| List search/sort params | **Backend has none** (`limit`/`offset` only). Name/email search, status multi-filter, and all sorting are **client-side** over the bounded page (default 50, "show more" raises limit to 100 cap). Documented, no backend change |
| Email deep link "add" | Templates **already link** `/leads/detail?id=` (Stage-03 route). The change is `/leads/detail` → `/dashboard/leads/detail` in both `new_inquiry` + `new_lead` templates. Old `/leads/detail` pages preserved untouched |
| Agent dropdown for reassign | **No user-list endpoint exists** (only `POST /admin/users`; no `ListUsers` query). Dropdown is built from distinct `agent_id`s in the loaded leads + manual UUID fallback (admin-only). A real agent directory needs a backend list endpoint — deferred to 11C |
| No batch reassign endpoint | Confirmed: only `PATCH /:id`. Bulk = sequential per-lead PUT loop with progress + per-lead success/fail summary |
| Thumbnails per inquiry | Inquiry responses carry **no thumbnail** (title only). Detail page fetches each linked property (`GET /properties/:id`, best-effort parallel, failures → no thumbnail). No backend change |
| History direction | Backend returns ASC (oldest→newest). Displayed as-is (conversation reading order). Grouped-by-property toggle deferred to future agent settings |
| Phone | Displayed with `tel:` link, **never searchable** (no phone input in search UI; client-side filter matches name+email only) |
| Inquiry counts / last-inquiry date on rows | Backend list rows carry **no inquiries**. Counts/dates come from per-lead detail fetches (bounded: only for the visible page, parallel, cached per session; failures → row shows without meta, never blocks the list) |

## A. Agent Lead List (`/dashboard/leads`)

| Criterion | Done looks like |
|---|---|
| Access | Agent → own (`GET /mine`-equivalent: backend scopes by session); admin → all + agent column (short id). Unauth → sign-in prompt; client → role note (backend 403) |
| Filters | Status multi-select (checkbox pills); search box matches name+email (case-insensitive); no phone field anywhere |
| Sort | Newest (default), oldest, status; client-side |
| Pagination | Stage-09 pattern: fixed page size, Prev/Next + numbers, `page` in URL; `limit` grows via "show more" up to backend cap 100. URL holds `status,q,sort,page` |
| Rows | Name, email, phone (display only), status badge (new=blue, contacted=yellow, qualified=green, closed=gray), property (most recent inquiry title or "General inquiry"), last inquiry date, inquiry count, View Details link, (admin) checkbox |
| Bulk (admin) | Checkbox select → "Reassign N selected" bar → modal → sequential PUTs with progress → success/fail summary → refresh |
| Empty state | "No leads yet. When someone inquires about one of your properties, they'll appear here." |

## B. Lead Detail (`/dashboard/leads/detail?id=X`)

| Criterion | Done looks like |
|---|---|
| Load | `GET /api/v1/leads/:id` (inquiries embedded, ASC) |
| Gates | Unauth → sign-in; 403/404 → identical not-found; admin bypass; agent owns (`agent_id` == me) else not-found |
| Contact | Name, mailto: email, tel: phone (if present), copy-email button, source, dates |
| Status | Badge + modal (11A pattern), any→any, toast |
| History | ASC list; each: property thumbnail (best-effort fetch) + title link (or "General inquiry"), message, date |
| Admin | Reassign button → modal (dropdown from known agents + UUID fallback) → PUT → toast |

## C. Status change modal — 11A pattern (radio list + Apply), full-feedback errors, toast.

## D. Single + bulk reassign — per table above; partial failures listed by lead name, successes applied.

## E. Email deep link — `internal/notify/template.go`: both templates link `/dashboard/leads/detail?id=`. Tests updated (justified): assert dashboard path.

## F. Inquiry history — ASC as returned; direction documented here; toggle deferred.

## G. Backend verification — `git diff --name-only -- '*.go'` shows ONLY `internal/notify/template.go` + `internal/notify/notify_test.go`. No migrations, no endpoints, no shapes.

---

## Verification Commands

```
go build ./... && go vet ./... && gofmt -l .   # backend frozen except notify
go test ./... && go test -tags=integration -p 1 ./internal/...
npm run check && npm run lint && npm run build   # 16 pages (14 + 2)
# live: agent-own-only, admin-all, detail+history, 404 mapping, status×4,
# name/email search, no-phone-field, filters/sort/page/URL, single+balk reassign,
# inquiry→email with working deep link, regression 09/10/11A
# push + check Actions
```
