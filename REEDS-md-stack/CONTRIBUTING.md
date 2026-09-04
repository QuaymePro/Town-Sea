# Contributing to REEDS

## Before coding

1. Read `AGENTS.md`.
2. Read `Project.md`.
3. Read `ARCHITECTURE.md`.
4. Read the subsystem-specific architecture document.
5. Check `docs/architecture/DECISIONS.md` for locked decisions.

## During coding

- Preserve module boundaries.
- Prefer explicit business behavior.
- Keep provider-specific code behind adapters.
- Do not introduce infrastructure without an architectural reason.
- Keep security and tenant isolation server-side.
- Add tests for meaningful behavior.
- Add migrations for schema changes.
- Add observability for important workflows.

## Definition of done

A feature is complete when the relevant combination of:

- implementation
- tests
- security
- observability
- API contract
- accessibility
- documentation
- migration
- deployment readiness

has been addressed.

## Architecture changes

If implementation requires changing a locked decision:

1. Stop.
2. Explain the conflict.
3. Propose the alternative.
4. Record a new ADR/change decision.
5. Update affected documentation.
6. Only then implement.

## Commit discipline

Keep commits understandable and focused. Avoid mixing unrelated refactors with feature work.
