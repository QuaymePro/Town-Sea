# Stage-02 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Database schema | DONE | 9421adc | ✅ PASS | 000003+000004 down/up round-trip verified, 6 tables restored |
| B | sqlc queries | DONE | 9421adc | ✅ PASS | generate twice identical hashes, no new deps (NUMERIC→string) |
| C | Property creation | DONE | a375a6f | ✅ PASS | agent/admin 201, client 403, unauth 401, agent_id from session, spoof ignored |
| D | Property read | DONE | a375a6f | ✅ PASS | published public; draft 401/403/200-owner/200-admin; list published-only |
| E | Property update/delete | DONE | a375a6f | ✅ PASS | cross-agent PUT/DELETE 403, admin any, owner ok, hard delete + 404 |
| F | Frontend property UI | IN PROGRESS | — | — | /properties, /properties/detail?id=, /properties/new written; build running |
| G | Multi-currency surface | DONE (backend) | a375a6f | ✅ PASS | ?currency= math verified (EUR 920000, NGN, GBP); frontend selector pending build |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| 9421adc | A-B | properties and exchange_rates schema + sqlc queries — migrations verified, generate reproducible |
| a375a6f | C-E | property CRUD handlers, ownership authz, read-time currency conversion — integration tests PASS |

## Recheck (Section 1, real evidence)

- `go build ./...` → exit 0 (background shell sh_07307dfa7001Xom2nbTUyVEiY4)
- `go vet ./...` → exit 0 (sh_073178bec001QTZrmxsDDyEnjY)
- Frontend `npm ci && npx astro build` → full completion, 4 pages, exit 0 (sh_07307dfaa00143fN1P0l1bSbaa)
- `migrate up` → no change; users/sessions tables present
- `sqlc generate` twice + `git diff --exit-code internal/db` → no diff
- Stage-01 auth integration tests → all 4 PASS (sh_07317e948001jEAwHwDEWRAjQ2)

## Decisions

- Single `properties` table incl. location columns (no 1:1 satellite); no PostGIS
- property_type set: apartment/house/villa/penthouse/land/commercial (REEDS-md-stack defines no precise list)
- Read authz: one query + Go check (check-then-act), not query variants
- Hard DELETE; draft/archived status is the soft mechanism
- Two migrations: 000003 schema, 000004 seed (independently reversible)
- NUMERIC → sqlc string; conversion via float64 rounded 2dp, display only
- Detail page is `/properties/detail?id=` (static output, no SSR adapter) instead of `/properties/[id]`
- Registration auto-login / Secure-dev-exception etc. carried over from Stage-01
