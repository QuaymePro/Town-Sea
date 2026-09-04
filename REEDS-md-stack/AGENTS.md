# REEDS — AI / Agent Engineering Contract

## Purpose

This repository implements REEDS, a greenfield luxury real-estate discovery and operations platform.

This file is the highest-level operating contract for AI coding agents and automated contributors.

## Non-Negotiable Architecture

- Backend: Go.
- Frontend: Astro + TypeScript.
- Styling: Tailwind CSS.
- Database: PostgreSQL.
- SQL access: sqlc.
- Identifiers: UUIDv7 where identifiers are appropriate.
- API: REST and GraphQL where each is justified.
- Authentication: the approved non-JWT session architecture; do not introduce JWT without an explicit architecture decision.
- Media: Cloudflare R2 + Cloudflare Images initially.
- Search: derived and replaceable; PostgreSQL remains the source of truth.
- Background work: asynchronous jobs for work that does not belong on the request path.
- Architecture: modular monolith first. Do not introduce microservices merely for fashion.
- Observability: logs, metrics, traces, and audit events are first-class.
- Testing: layered and risk-focused.
- Deployment: reproducible, automated, observable, and reversible.
- Admin: a dedicated control plane; never treat the admin UI as a direct database backdoor.

## AI Coding Rules

1. Read the relevant PRD and architecture documents before changing a subsystem.
2. Preserve existing architectural boundaries.
3. Do not introduce a new database, queue, cache, ORM, auth mechanism, framework, or service because it is convenient for one feature.
4. Prefer the smallest change that satisfies the requirement.
5. Do not silently change product behavior or scope.
6. Do not hardcode business data that belongs in the database or configuration.
7. Do not hardcode design output when a reusable component or data-driven implementation is appropriate.
8. Do not bypass domain/application services from UI or admin code.
9. Do not put secrets in source control.
10. Add or update tests for meaningful behavior changes.
11. Add observability for important new workflows and failure paths.
12. For schema changes, create a migration and update sqlc-generated code through the repository's established workflow.
13. Preserve tenant isolation and server-side authorization.
14. Keep external providers behind replaceable adapters/interfaces.
15. If a requested change conflicts with a locked architecture decision, stop and surface the conflict instead of silently overriding it.

## Product Boundaries

- Phase 1 property ingestion is manual, but the data model should accommodate future MLS/CRM feeds.
- WhatsApp integration uses context-aware deep links, not a managed chatbot.
- The platform is a discovery and lead-generation engine; financial transactions, contract negotiations, and physical viewings remain offline per the PRD.
- Calendar syncing supports an admin-configurable automatic/manual mode.
- AI-generated CMS content requires human review before publication.

## Required Verification

Before considering a meaningful change complete, run the narrowest relevant checks, then the broader project checks when appropriate:

- formatting
- lint/static analysis
- type checking
- unit tests
- integration tests
- build
- relevant E2E tests

Document anything that could not be verified.
