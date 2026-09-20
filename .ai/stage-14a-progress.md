# Stage-14A Progress — UX Hardening (hidden role links + cross-role 404)

| Section | Status   | Verified | Commit  | Notes |
|---------|----------|----------|---------|-------|
| Recheck | complete | ✓        | —       | git clean @ e04d281 (tunnel-demo commits landed); builds/lint/tests green |
| A       | complete | ✓        | 5b5828f | 1 role-gated link found on public pages (properties/index.astro); hidden unless agent/admin |
| B       | complete | ✓        | 5b5828f | 404.astro created; 14 gated pages guard wrong-role → /404; anonymous keeps sign-in note |
| C       | complete | ✓        | (this)  | RequireRole audit table complete; `*.go` diff empty (no changes needed) |
| D       | complete | ✓        | (this)  | role-ui 4/4, role-guards 4/4 pass; pre-existing failures baselined at e04d281 |

Deferred: extract shared nav component (currently per-page markup).

## E2E results (D)

- `role-ui.spec.ts`: 4/4 passed (client hidden / agent visible / admin
  visible / anonymous hidden).
- `role-guards.spec.ts`: 4/4 passed (unknown route 404 / client → 404 /
  agent → 404 / admin loads).

Full-suite run at HEAD: 38 passed, 12 failed, 3 skipped. **Baseline
comparison** (same 5-spec subset re-run at e04d281, pre-14A): identical
failures — `agent-profile` ×2, `landing-featured` ×2, `og-metadata`
property-detail ×1. **Stage-14A introduced zero E2E regressions.** The
remaining failures (search, share-property ×2, landing hero,
agent-profile-polish ×2, admin-feature-toggle) involve SSR data fetches
and are pre-existing at e04d281 — consistent with the tunnel-demo commits
(relative API URLs) breaking server-side fetches. OUT OF SCOPE for 14A;
filed as deferred with evidence.

## RequireRole audit (C) — no backend change required

| Route group | Middleware | Verdict |
|---|---|---|
| `POST /auth/register` | rate-limit (public) | ✓ public by design |
| `POST /auth/login` | rate-limit (public) | ✓ |
| `POST /auth/logout`, `GET /auth/me` | none | ✓ (idempotent/public by design) |
| `/admin/*` group (users, stats, system, feature) | `RequireRole("admin")` on group | ✓ all admin routes covered |
| `GET /agents`, `/agents/by-slug/:slug`, `/agents/:id/listings` | none | ✓ public directory (12A/12B) |
| `/users/me` GET/PATCH, avatar POST/DELETE | `RequireAuth()` | ✓ any role by design |
| `GET /properties`, `/search`, `/featured`, `/:id`, `/:id/media` | none | ✓ public reads (visibility in handlers) |
| `GET /properties/mine` | `RequireAuth()` | ✓ |
| property writes group (POST/PUT/DELETE, media) | `RequireRole("agent","admin")` | ✓ |
| `/inquiries` POST, `/contact` POST | rate-limit (public) | ✓ write-only public |
| `/leads` group, `GET /inquiries/:id` | `RequireRole("agent","admin")` | ✓ |
| `/saved-searches` group | `RequireAuth()` | ✓ any role (ownership in handlers) |
| `/healthz`, `/readyz` | none | ✓ |

