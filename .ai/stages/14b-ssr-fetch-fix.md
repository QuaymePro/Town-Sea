# Stage-14B — SSR Fetch Regression Fix (SSR_API_URL)

**Status:** in-progress
**Predecessor:** 14A (the 12 pre-existing E2E failures baselined there are
this stage's target).

## Root cause
Tunnel-demo commits (d3c4f42, e4e8b9a, e04d281) changed the frontend API
base to '' (relative). Correct for the **browser** (same-origin + Vite dev
proxy / same-origin production), fatal for **server-side** fetches: the
Astro Node server has no /api routes and cannot proxy to itself, so
SSR pages (`prerender = false`) render without data — landing featured
grid, agent profiles, property-detail OG tags.

## Locked fix
Two env vars, two contexts:
- **Browser** fetches: keep `apiBase = PUBLIC_API_URL || ''` (relative).
  Vite dev proxy (`/api` → :8080) keeps the tunnel working. UNCHANGED.
- **Server** (Astro frontmatter) fetches: `SSR_API_URL` (default
  `http://localhost:8080`), absolute — the Go backend directly.

## A. Helper
`frontend/src/lib/ssr.ts`: `ssrApiUrl(): string` — reads
`process.env.SSR_API_URL || 'http://localhost:8080'`. Server-side only;
never imported by client scripts. Additionally, `lib/api.ts` makes its
`apiBase` context-aware (`import.meta.env.SSR ? ssrApiUrl() : relative`)
so every lib fetch works in both contexts with zero call-site changes.
Client behavior is byte-identical (SSR branch is dead code in the browser
bundle — verified by grep of dist/client).

## B. SSR page updates
`prerender = false` audit: exactly 4 pages.
- `index.astro` — lib-based (`getFeaturedProperties`) → fixed by api.ts (no page change).
- `agents/index.astro` — frontmatter raw fetch → `ssrApiUrl()`.
- `agents/detail.astro` — frontmatter raw fetch → `ssrApiUrl()`; the
  `define:vars` client script keeps the **relative** apiBase (leak guard).
- `properties/detail.astro` — frontmatter raw fetch → `ssrApiUrl()`;
  `define:vars` client script keeps relative apiBase (leak guard).

## C. CI
E2E job: frontend dev-server step gets `PUBLIC_API_URL: ""` +
`SSR_API_URL: http://127.0.0.1:8080`; new "Verify backend reachable"
curl step before E2E.

## D. Docs
Root `.env.example` + `ENVIRONMENT_SETUP.md`: two-URL pattern.

## E. Verification
- Baseline: 14A full-suite run at this exact code state — 38 passed /
  12 failed / 3 skipped (recorded in stage-14a-progress.md).
- Post-fix: full E2E green (only the 3 config-skipped mobile tests
  remain skipped); curl checks per Section 9; client bundle grep proves
  no SSR_API_URL leak; `*.go` diff empty.

## Progress
`.ai/stage-14b-progress.md`.
