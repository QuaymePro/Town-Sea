# Stage-05 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | PostGIS + schema | DONE | 8235d96 | ✅ PASS | 3.6 installed (elevated copy + dep fix), 000008 down/up round-trip, trigger+GIST verified |
| B | sqlc search queries | DONE | 8235d96 | ✅ PASS | 4 static variants; column-order matching rule found+fixed; reproducible |
| C | Search endpoint | DONE | b7b40e5 | ✅ PASS | new route, validation matrix tested, distance-fallback documented |
| D | Currency-aware results | DONE | b7b40e5 | ✅ PASS | shared toResp path; EUR conversion asserted |
| E | Frontend search UI | DONE | 1ebe9ca | ✅ PASS | filter panel + Monaco shortcut + sort + count; build 10 pages, check/lint clean |
| F | Verification surface | DONE | 1ebe9ca | ✅ PASS | count + km distances shown; backend matrix green; GIST proven via EXPLAIN |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| 8235d96 | A-B | PostGIS location column + trigger + GIST + search queries |
| b7b40e5 | C-D | search endpoint with filters/keyword/radius/sort, reused currency path |

## Recheck (Section 1, real evidence)

- `go build` → 0; `go vet` initially failed on STALE Row types (pre-regen job), then real errors fixed; re-verified clean
- `gofmt -l .` → explicitly run, empty (after gofmt -w on new files)
- Frontend `npx astro build` → 10 pages, Complete (pre-change baseline)
- `migrate up` → no change; all 8 tables present
- PostGIS was NOT installed → genuine setup task, resolved (see Decisions)

## Decisions

- PostGIS 3.6.2 bundle (OSGeo, pg18 x64) + elevated copy; runtime DLLs to PG bin/ (in-use PG DLLs kept)
- Trigger (not app code) maintains location; lon-first ST_MakePoint; down leaves extension enabled
- sqlc: static variants per sort; narg nullable params; distance cast to float8
- sqlc matches table model ONLY when selected columns are in table order (location last) — found empirically
- No generics for row mapping (methods can't have type params; field access on type params illegal) → explicit converter
- Price filters compare nominal canonical amounts (no FX normalization) — documented in UI text
- City match = city column only; keyword = ILIKE title/description; sort=distance w/o center → newest fallback
- New /properties/search route; Stage-02 list untouched

## Defects

- Dirty migration v8 from failed CREATE EXTENSION → force 7 + up (nothing had applied)
- sqlc Row-type staleness after adding column (fixed by table-order columns)
- Test fixture mk() arg-order scramble → rewrote as mkProp with documented order
- Test expectation: land inside 20km radius (my arithmetic, not code) → fixed to 4
- Mojibake arrows from a PowerShell encoding round-trip → replaced with ASCII
