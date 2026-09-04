# REEDS

REEDS is a greenfield rebuild of a premium luxury real-estate discovery and operational platform for the Monaco market.

## Documentation Map

- `Project.md` — product specification / PRD.
- `ARCHITECTURE.md` — system architecture and dependency rules.
- `docs/architecture/DECISIONS.md` — locked architecture decisions 001–035.
- `docs/architecture/DOMAIN.md` — domain model and bounded responsibilities.
- `docs/architecture/API.md` — API boundary and integration rules.
- `docs/architecture/DATA.md` — PostgreSQL, sqlc, migrations, identifiers, and data rules.
- `docs/architecture/SECURITY.md` — security and privacy rules.
- `docs/architecture/TESTING.md` — testing strategy.
- `docs/architecture/DEPLOYMENT.md` — release and deployment rules.
- `docs/architecture/OPERATIONS.md` — admin/control-plane rules.
- `docs/architecture/FRONTEND.md` — Astro/TypeScript/Tailwind rules.
- `docs/architecture/MEDIA.md` — media architecture.
- `docs/architecture/SEARCH.md` — search architecture.
- `docs/architecture/OBSERVABILITY.md` — logs, metrics, traces, and audit.
- `docs/architecture/adr/` — individual ADR records as the architecture evolves.
- `CONTRIBUTING.md` — contribution workflow and definition of done.

## Architecture North Star

> Boring core. Replaceable edges. Strong boundaries. No accidental complexity.

REEDS starts as a modular monolith. Components may be extracted into independent services only when a concrete scaling, ownership, deployment, reliability, or isolation requirement justifies the extraction.
