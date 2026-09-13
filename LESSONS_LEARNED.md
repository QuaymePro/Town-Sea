# Lessons Learned — Town&Sea (read at session start)

Running log of mistakes that cost real debugging time. Read this file at the
start of every session, alongside the stage contract and progress log.

## Frontend / UI

1. **Leaflet containers have high z-index; overlay UI must sit above them.**
   Leaflet panes/controls use z-index up to 1000 inside the root stacking
   context. Any drawer, modal, bottom-sheet, or backdrop placed over a map
   needs an explicitly higher stacking context (e.g. Tailwind arbitrary
   `z-[1100]` backdrop / `z-[1200]` drawer). Never assume `z-40`/`z-50`
   beats a map. (Stage-09 hotfix.)
2. **Never round-trip UTF-8 files through PowerShell 5.1 cmdlets**
   (`Get-Content`/`Set-Content`/`WriteAllText` without `-Encoding utf8`).
   PS 5.1 defaults to ANSI and silently mojibakes non-ASCII characters
   (`·` → `Â·`). Use the `edit` tool for file modifications, or Python
   with explicit `encoding='utf-8'`. Verify with a byte-level scan after
   any bulk edit. (Stage-09.)
3. **Match the REAL backend query-param names, not prompt shorthand.**
   Prompt examples (`min_price`, `radius`) may differ from the actual API
   (`price_min`, `radius_km`). Always re-read the backend parser before
   wiring frontend params — mismatches fail silently (unknown params are
   ignored). (Stage-09: filters would have silently no-op'd.)

## Backend / Go

4. **sqlc matches the table model ONLY when selected columns are in table
   order.** A new column appended via migration must go last in every
   SELECT/RETURNING list, or sqlc emits `XxxRow` structs and the build
   breaks. (Stage-05.)
5. **Go methods may not introduce type parameters; field access on type
   parameters is illegal.** Use explicit converter functions, not generics,
   for mapping sqlc Row structs. (Stage-05.)
6. **Import cycles: `observe`-style shared packages must not import the
   packages they serve.** Use a minimal interface + method on the other
   side (e.g. `GetAuthID`) and pin shared string constants with a test.
   (Stage-08.)

## Verification / Process

7. **Run integration suites serially (`-p 1`).** Parallel packages sharing
   one dev DB interfere (table wipes) — a pre-existing test-isolation
   flaw, not a code regression. (All stages.)
8. **Always re-verify `gofmt -l .` empty + full suite AFTER the last edit.**
   Stale background-job results predate later edits; only the final state
   counts. (Standing rule.)
9. **Commit per section, verify generated-code diffs explicitly.**
   `sqlc generate` after a schema change silently modifies EXISTING
   generated files — `git status -- internal/db/` after every generate,
   or CI's sqlc-verify fails. (Stage-07.)
10. **Windows specifics:** `npm ci` ENOTEMPTY lock (kill node, clean
    node_modules, retry); Defender quarantines fresh Go exes (use
    `go run` for live checks); PowerShell has no `grep`/`sed`/`tail`.
11. **Honest reporting:** SKIPPED-with-reason and NOT-VERIFIED beat
    assumed-green. Never claim a check without its actual output.

## Email / External services

12. **Resend free tier restricts recipients (Stage-10 live verification).**
    Symptom: sends fail with `550 You can only send testing emails to
    your own email address`. Root cause: without a verified sending
    domain, Resend's free tier delivers only to the account owner's
    address; anything else is rejected with SMTP 550. Dev workaround:
    use the account owner's email as the recipient (Stage-10 moved
    saved searches to the Resend-verified user's account to prove the
    pipeline end-to-end). Proper fix: verify a domain at
    resend.com/domains, add Resend's DNS records, then set
    `SMTP_FROM_ADDRESS` to an address on that domain. NOT a code bug:
    the alert processor leaves `last_alert_sent_at` untouched on failed
    sends, so the next tick re-attempts (intended "under-send, never
    double-send" tradeoff).

13. **CORS allowed-methods must stay in sync with registered route
    methods (Stage-11B hotfix).** Symptom: browser `fetch` fails with
    `net::ERR_FAILED` / "Failed to fetch" for a specific HTTP method
    on an endpoint that works fine via curl and passes integration
    tests. Root cause: Echo's `CORSWithConfig` uses an explicit
    `AllowMethods` list; a route registered with a method outside that
    list dies at the browser preflight stage, which curl and Go tests
    bypass entirely. Prevention: (a) keep `corsAllowMethods` in
    `internal/server/server.go` covering every registered method;
    (b) `checkCORSMethodCoverage` logs a WARN at startup naming any
    drift; (c) when adding a route with a new method, check the CORS
    config in the same change. Green integration tests do NOT imply
    CORS correctness — only a real browser triggers preflight.

14. **Browser-only bugs slip past integration tests — Playwright is
    now the standard for frontend verification (Stage-11 setup).**
    CORS preflight, UI state, and real-network behavior are invisible
    to Go tests and curl. Stages 09/11A/11B shipped "NOT VERIFIED"
    for physical browsers; their flows are now retroactively covered
    by `frontend/e2e/tests/` (search, property-edit, leads), and the
    standing rule in `AGENT_WORKFLOW.md` requires E2E for every
    future frontend stage.

15. **TypeScript infers tuple element types loosely in Astro `<script>`
    tags — use `|| ''` fallback.** When destructuring `([k, v])` from
    an inline array literal like `[['Host', value]]`, TypeScript may
    infer `v` as `string | undefined` rather than `string`. This
    surfaces as `ts(2345): Argument of type 'string | undefined' is
    not assignable to parameter of type 'string'` in `astro check`.
    Fix: use `v || ''` or annotate the array with `as [string,
    string][]`. (`system.astro`, Stage-11C hotfix.)

16. **Unused test parameters: remove them, don't underscore-prefix.**
    ESLint is configured with `argsIgnorePattern: '^_'` (underscore
    convention), but `astro check` uses TypeScript's own `ts(6133)`
    diagnostic which has no ignore-pattern — it flags any unused
    parameter regardless of naming. The project convention is to simply
    remove unused destructured params from test fixtures rather than
    prefixing with `_`. If a param was previously used and refactored
    away (e.g. `request` replaced by `page.evaluate`), remove it in
    the same change. (Stage-11C CI hotfix.)
