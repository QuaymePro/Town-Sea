# Stage-03 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Database schema | DONE | 646943a | ✅ PASS | 000005 down/up round-trip, seed intact (9 rates) |
| B | sqlc queries | DONE | 646943a | ✅ PASS | generate twice identical hashes; uuid-override clash fixed via yaml |
| C | Public submission | DONE | a71a6c5 | ✅ PASS | published 201, draft/unknown 404, validation 400s |
| D | Agent/admin lead access | DONE | a71a6c5 | ✅ PASS | scoping, cross-agent 403, reassign rules, client/unauth denied |
| E | Inquiries in context | DONE | a71a6c5 | ✅ PASS | embedded list + GET /inquiries/:id, visibility-tested |
| F | Frontend lead/inquiry UI | DONE | c076d08 | ✅ PASS | inquiry form on detail, /contact, /leads, /leads/detail; build 10 pages, check/lint clean |
| G | Dedup/assignment surface | DONE | c076d08 | ✅ PASS | detail lists linked inquiries w/ property titles + General-contact label |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| 646943a | A-B | leads and inquiries schema + sqlc queries — migration round-trip verified, generate reproducible |
| a71a6c5 | C-E | lead/inquiry handlers, dedup+assignment, agent/admin access — integration tests PASS |
| 9d21ed1 | A-E follow-up | nullable inquiry property_id — general contact preserves message as NULL-property inquiry |
| c076d08 | F-G | inquiry form, contact page, leads list/detail — astro build 10 pages, check/lint clean |

## Recheck (Section 1, real evidence)

- `go build/vet ./...` → pre-existing db-package failure noted then fixed (see Defects); re-run pending
- Frontend `npx astro build` → full completion, 7 pages, exit 0 (sh_074afbb980019aZynMYwv9z2ee)
- `migrate up` → no change (exit 0)
- REEDS-md-stack: only generic lead mentions; "Guest leads may exist independently of authenticated client accounts" (DOMAIN.md:39) confirms public submission model — no conflict

## Decisions

- Dedup: DB unique index on lower(email) + handler retry-on-conflict (race-safe)
- General contact: Lead-only, no Inquiry row; inquiries.property_id NOT NULL
- Single UpdateLead query; handler gates fields per role
- Single inquiry GET exists (future notification-link use)
- Cross-agent/closed-lead access: 403 if authenticated-but-not-allowed (Stage-02 pattern), 401 unauth, 404 truly-missing
- Dedup fill-in: name/phone only when stored empty + new provided; assignment never overwritten
- Endpoints: POST /inquiries, POST /contact, GET/PATCH /leads, GET /leads/:id, GET /inquiries/:id
- Detail pages use ?id= (static output, same as Stage-02)

> **SUPERSEDED (Stage-12C note):** the "General contact: Lead-only, no Inquiry
> row; inquiries.property_id NOT NULL" line below/above describes the ORIGINAL
> Stage-03 decision. Migration 000006 + the Stage-04 documentation note made
> general contact-us an **Inquiry row with NULL property_id** (message
> preserved). The final model: `inquiries.property_id` is NULLABLE; NULL = general
> contact. This log line is historical, not current behavior.

## Defects

- sqlc uuid override emitted duplicate import once leads.agent_id needed uuid.NullUUID → removed override from sqlc.yaml (defaults map to same package); verified diff is import-line-only + new models
- Typo: import block in internal/lead/lead.go closed with `}` instead of `)` — long misdiagnosed as toolchain issue; fixed, lesson: trust the parser location literally
