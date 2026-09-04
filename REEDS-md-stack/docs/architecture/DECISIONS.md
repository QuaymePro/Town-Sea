# REEDS — Locked Architecture Decisions

Status: **LOCKED**

This document is the consolidated record of the 35 architecture decisions agreed during the architecture phase.

## Final architectural constitution

1. REEDS is a modular monolith first.
2. Backend is Go.
3. Frontend is Astro + TypeScript.
4. Styling is Tailwind CSS.
5. PostgreSQL is the primary database and source of truth.
6. SQL access uses sqlc.
7. UUIDv7 is the preferred identifier strategy where appropriate.
8. Authentication uses the approved non-JWT session architecture.
9. REST and GraphQL are both retained where each is appropriate.
10. Search is a derived, replaceable subsystem.
11. Media initially uses Cloudflare R2 + Cloudflare Images.
12. Media providers remain behind replaceable boundaries.
13. Background jobs handle asynchronous work.
14. Rate limiting is explicit and context-aware.
15. Security and tenant isolation are structural.
16. Transactions have explicit atomic boundaries.
17. Configuration is environment-specific and validated.
18. Secrets are managed outside source code.
19. Observability is first-class.
20. Testing is layered and risk-focused.
21. CI gates important releases.
22. Deployments are reproducible and artifact-based.
23. Production deployments are zero-downtime capable.
24. Feature flags separate deployment from release.
25. Rollback and roll-forward are both supported.
26. Database migrations are versioned and compatibility-aware.
27. Internationalization/localization is a first-class concern.
28. Admin functionality is a dedicated control plane.
29. Admin actions are permissioned and audited.
30. External integrations use adapters and explicit contracts.
31. API boundaries are typed, validated, observable, and idempotent where required.
32. Backups and disaster recovery are operational requirements.
33. Infrastructure should be reproducible as code rather than manually configured.
34. AI-generated implementation must obey the architecture.
35. Core philosophy: **boring core, replaceable edges, strong boundaries, no accidental complexity.**

## Architecture that is intentionally NOT locked

Product/implementation details that remain open must be resolved through a new decision rather than silently guessed.

Examples include:

- exact currency-rate provider
- exact cloud/hosting topology
- exact IaC implementation
- exact queue implementation
- exact search engine
- exact map provider and plan
- exact observability backend
- exact CI provider

When one of these is selected, add an ADR.
