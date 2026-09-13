# Stage-11C: Admin Dashboard

**Objective:** Close the admin workspace gap — hub with KPIs, user management, agent directory, property oversight, system config view. Backend: two new endpoints + migration + session deactivation check. Frontend: five admin pages + Playwright specs.

**Exit condition:** A–G DONE in `.ai/stage-11c-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## A. Admin Hub (`/dashboard/admin`)

| Criterion | Done looks like |
|---|---|
| Access | Admin only (non-admin → 404, unauth → sign-in prompt) |
| KPI strip | Cards: Users (by role), Properties (by status), Leads (by status), 24h activity |
| Data source | `GET /api/v1/admin/stats` — single call, returns all counts |
| Navigation | Cards link to sub-pages: users, agents, properties, leads, system |

## B. User Management (`/dashboard/admin/users`)

| Criterion | Done looks like |
|---|---|
| List | All users, columns: email, name, role, status (active/deactivated), created_at |
| Filters | Search (email/name), role filter, status filter |
| Pagination | URL state (page, q, role, status) |
| Create | Modal: email, name, password, role (admin/agent/client) |
| Change Role | Modal: select new role, confirm |
| Deactivate | Soft-delete via `deactivated_at`; row shows "(deactivated)" |
| Reactivate | Clear `deactivated_at` |
| Guardrail | Admin cannot demote or deactivate themselves |

## C. Agent Directory (`/dashboard/admin/agents`)

| Criterion | Done looks like |
|---|---|
| Layout | Card grid (not a table) |
| Card info | Name, email, avatar placeholder, active + published property counts, joined date, status |
| Actions | View (link to admin properties filtered by agent), Email (mailto:), Deactivate/Reactivate, Change Role |
| Search + filter | Client-side over fetched results |
| Pagination | URL state |
| Data source | `GET /api/v1/agents` — admin-only, returns agents with counts |

## D. Property Oversight (`/dashboard/admin/properties`)

| Criterion | Done looks like |
|---|---|
| Scope | ALL properties (drafts/archived included) |
| Columns | Title, owner (agent name), status, price, city, created_at |
| Filters | Status, agent (from agents endpoint), search |
| Actions | View Public, Edit, Archive only (no delete) |
| Data source | `GET /api/v1/properties` with admin session (backend already supports this) |

## E. System Config View (`/dashboard/admin/system`)

| Criterion | Done looks like |
|---|---|
| Read-only | No edit capabilities |
| SMTP | Configured? (host masked), last email sent |
| Storage | Configured? (bucket masked), object count |
| Sentry | DSN set? |
| Alert processor | Interval + last run |
| Notification processor | Interval + last run |
| DB | Migration version |
| Env | ENVIRONMENT, Go version, build info |
| Data source | `GET /api/v1/admin/stats` for processor info + env details from server |

## F. New Backend Endpoints + Migration

| Criterion | Done looks like |
|---|---|
| Migration | `000012_user_deactivation.up.sql` adds `users.deactivated_at TIMESTAMPTZ NULL` |
| `GET /api/v1/agents` | Admin-only: returns agents with property counts (active, published) |
| `GET /api/v1/admin/stats` | Admin-only: returns user counts by role, property counts by status, lead counts by status, 24h activity |
| Login check | Reject users with `deactivated_at IS NOT NULL` |
| Session middleware | Reject sessions for deactivated users |
| Both endpoints | Use `observe.RespondError`, log via `slog` |
| Tests | Unit tests for both endpoints |

## G. Playwright E2E (mandatory)

| Spec | Coverage |
|---|---|
| `admin-hub.spec.ts` | KPIs render, cards link correctly |
| `admin-users.spec.ts` | List, create, role change, self-demote guard |
| `admin-agents.spec.ts` | Card grid, deactivate |
| `admin-properties.spec.ts` | All agents visible, filter, archive |
| `admin-system.spec.ts` | Config statuses render |

---

## Explicitly Prohibited (do NOT build)

- Edit system config (read-only)
- Hard-delete users or properties
- Audit log / action history
- Bulk user actions
- User impersonation
- Moderation queue
- Email campaigns
- Billing
- Analytics charts
- Agent public profiles (Stage-12)
- Metadata/OG/share (Stage-12)
- Password reset UI
- Any backend endpoint beyond the two specified
- Any change to existing API response shapes
- UI libraries (Aceternity etc.) — plain Tailwind only

## Verification Commands

```
go build ./... && go vet ./... && gofmt -l .   # clean
go test ./... && go test -tags=integration -p 1 ./internal/...
npm run build && npx astro check               # 0 errors
npm run e2e                                     # all passing
# live: admin hub KPIs, user CRUD, agent cards, property filter, system statuses
# cross-role: client/agent → /dashboard/admin/* = 404
# regression: Stage-09/10/11A/11B all still work
```
