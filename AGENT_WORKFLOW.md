# Agent Workflow — Town&Sea

Standing rules for implementation agents. Stage contracts in
`.ai/stages/` define *what* to build; this file defines *how* to
verify and operate across stages.

## Frontend verification via Playwright (standing rule)

Any future stage that adds or modifies frontend code MUST include
Playwright end-to-end tests for the new or modified functionality.
This applies to:

- New pages (dashboard views, edit forms, detail pages)
- New interactive components (modals, drag-and-drop, status changes)
- Modified existing flows

Why: Stages 09, 11A, and 11B all shipped with "physical browser
testing NOT VERIFIED" because the agent's environment had no browser.
Playwright closes this gap permanently.

Where: `frontend/e2e/tests/` — one spec file per feature area.

How to run:

- `npm run e2e` — full suite, chromium
- `npm run e2e:headed` — watch it in a browser
- `npm run e2e:ui` — Playwright's interactive UI
- Servers (backend `:8080`, frontend `:4321`) must be running;
  seed must be applied (see `frontend/e2e/README.md`)

What to test (minimum per stage):

- Happy path: the primary new action works end-to-end in a real browser
- Authorization: cross-user access shows the expected 404/403 in the UI
- Error handling: at least one failure path shows a friendly message

Not everything — focus on the highest-value flows. Don't gold-plate.

Evidence requirement: every frontend stage's Final Report must
include the actual Playwright run output (pass/fail counts, and
screenshot/trace references for any failure). "NOT VERIFIED" for
browser UI is no longer acceptable.

Dev DB safety: E2E tests must clean up test data they create, or use
uniquely-named entities to avoid polluting the dev DB. Any E2E-only
backend changes must run against `TEST_DATABASE_URL`.

## Confirm push before reporting STAGE COMPLETE (standing rule)

Before reporting "stage complete", always run:

    git log origin/main..HEAD

If the output is non-empty, **push immediately** and re-run to
confirm empty. This has bitten us multiple times (commits landed
locally but never pushed, causing drift between local and remote).

## Hotfix additive endpoints (standing rule, codified Stage-12C)

An endpoint added outside a stage's locked endpoint list (precedent:
`DELETE /api/v1/admin/users/:id` in the Stage-12B hotfix 3) is
acceptable ONLY when BOTH conditions hold:

1. **Documented justification** — the hotfix report states what the
   endpoint is for, why it cannot wait for a future stage, and why the
   alternative (e.g. deactivate-only) was insufficient.
2. **No existing response shape changes** — the endpoint is purely
   additive; no existing endpoint's JSON shape, status codes, or
   semantics may be altered to accommodate it.

Anything beyond additive (schema changes, new middleware, shape
changes) still requires a proper stage contract. Precedent-by-vibes is
not authorization: if you cannot write the two-point justification,
stop and ask.
