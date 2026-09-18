# Stage-12C Progress

| Section | Status | Verified | Commit | Notes |
|---------|--------|----------|--------|-------|
| A | complete | ✓ | 53ad3eb | 000015 up/down/up on dev+test DB; sqlc regen; LESSONS #4 column-order honored (incl. agent_profile.ListPublishedByAgent fix) |
| B | complete | ✓ | 53ad3eb | 3 endpoints; integration: admin gating (401/403/404/400), fallback padding, featured flag in responses; full suite exit 0 |
| C | complete | ✓ | (pending commit) | Admin Feature/Unfeature toggle + toast on /dashboard/admin/properties |
| D | complete | ✓ | (pending commit) | SSR landing: hero, featured grid, how-it-works, for-agents, footer; OG from top featured cover |
| E | complete | ✓ | (pending commit) | 4 stale docs corrected + hotfix-endpoint rule codified in AGENT_WORKFLOW.md |
| F | complete | ✓ | (pending commit) | jsonOrThrow<T> generic; no any; all 23 call sites typed |
| G | complete | ✓ | (this commit) | 3 E2E specs (8 tests): landing, landing-featured, admin-feature-toggle; full suite 42 passed / 0 failed / 3 skipped |

