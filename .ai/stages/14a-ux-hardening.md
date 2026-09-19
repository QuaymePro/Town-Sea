# Stage-14A — UX Hardening: Hidden Role Links + Cross-Role 404

**Status:** in-progress
**Goal:** Hide role-gated UI from users without the role, and show a clean
branded 404 when a user reaches a role-gated URL they can't use.

## Locked decisions

- Use `/api/v1/auth/me` for the current role; conditionally render.
- Cross-role access renders the **404 experience** (redirect to `/404`),
  consistent with the backend's route-existence posture. NOT 403.
- **Anonymous users keep the existing sign-in prompt** (auth-note) on
  gated pages — that is pre-existing behavior, not a regression target.
  Only *authenticated wrong-role* users get the 404 redirect.
- 404 page is branded (Town&Sea styling), suggests next steps (home /
  properties links).
- Do NOT modify `RequireRole` itself; audit its application only.
- No shared nav exists (`Layout.astro` is head/boilerplate only); the fix
  is applied per-page. Extracting a shared nav is **deferred**.

## A. Nav/link audit (public pages)

| Page | Role-gated links found | Action |
|---|---|---|
| `index.astro` (landing) | none (hero: /properties, /agents; footer: About/Contact/Terms/Privacy; "Create an agent account" → /register — all public) | none |
| `properties/index.astro` | **`/properties/new` "List a property (agent)"** | hide unless agent/admin |
| `properties/detail.astro` | none (← All properties only) | none |
| `contact.astro`, `login.astro`, `register.astro` | none | none |
| `agents/index.astro`, `agents/detail.astro` | none (← All agents) | none |
| `properties/new.astro` (itself gated) | form page, guarded in C/B | role guard |
| Dashboard pages | only link to each other (already behind guards) | guards in B |
| `leads/*`, `admin/users.astro` (legacy top-level) | none on other pages | guards in B |

Public pages keep: Home, Properties, Contact, Login, Register, Logout,
Settings, Saved Searches — nothing hidden there.

## B. Cross-role 404

- New `frontend/src/pages/404.astro` (serves Astro's unmatched routes and
  is the redirect target for role mismatch).
- Guard pattern on every role-gated page (14 pages):
  ```ts
  const me = await getMe();
  if (!me) { auth-note (existing); return; }        // anonymous: sign-in prompt
  if (!allowed(me.role)) { location.replace('/404'); return; }  // wrong role: 404
  ```

### Gated page inventory

| Page | Allowed roles |
|---|---|
| `properties/new.astro` | agent, admin |
| `dashboard/properties.astro` | agent, admin |
| `dashboard/properties/new.astro` | agent, admin |
| `dashboard/properties/edit.astro` | agent, admin (owner check stays in page) |
| `dashboard/leads/index.astro` | agent, admin |
| `dashboard/leads/detail.astro` | agent, admin |
| `dashboard/admin/index.astro` | admin |
| `dashboard/admin/users.astro` | admin |
| `dashboard/admin/agents.astro` | admin |
| `dashboard/admin/properties.astro` | admin |
| `dashboard/admin/system.astro` | admin |
| `leads/index.astro` (legacy) | agent, admin |
| `leads/detail.astro` (legacy) | agent, admin |
| `admin/users.astro` (legacy) | admin |

Explicitly NOT gated (all authenticated roles): `dashboard/saved-searches`,
`dashboard/settings`.

## C. Backend RequireRole audit

No backend change required (see final report for the full table). The
`/admin` route group carries `RequireRole("admin")`; property writes and
leads/inquiries groups carry `RequireRole("agent","admin")`;
saved-searches and `/users/me` carry `RequireAuth()` (any role — by
design, ownership enforced in handlers). Expected `*.go` diff: empty.

## D. Playwright E2E

- `frontend/e2e/tests/role-ui.spec.ts` — client sees no "List a property"
  link; agent and admin see it.
- `frontend/e2e/tests/role-guards.spec.ts` — client + agent hitting
  `/dashboard/admin/users` land on the 404 experience; admin loads the
  users dashboard.

## Prohibited (unchanged from master prompt)

No features, no redesign, no nav refactor, no auth-model changes, no API
shape changes, no rate-limit changes, no RequireRole edits, no
migration/sqlc changes.

## Progress

See `.ai/stage-14a-progress.md`.
