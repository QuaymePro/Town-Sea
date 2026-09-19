# Stage-14A Progress — UX Hardening (hidden role links + cross-role 404)

| Section | Status   | Verified | Commit | Notes |
|---------|----------|----------|--------|-------|
| Recheck | complete | ✓        | —      | git clean @ e04d281 (tunnel-demo commits landed); builds/lint/tests green |
| A       | complete | ✓        | (this) | 1 role-gated link found on public pages (properties/index.astro); hidden unless agent/admin |
| B       | complete | ✓        | (this) | 404.astro created; 14 gated pages guard wrong-role → /404; anonymous keeps sign-in note |
| C       | complete | ✓        | (this) | RequireRole audit table complete; *.go diff empty (no changes needed) |
| D       | complete | ✓        | (this) | role-ui.spec.ts + role-guards.spec.ts pass; existing suite green |

Deferred: extract shared nav component (currently per-page markup).
