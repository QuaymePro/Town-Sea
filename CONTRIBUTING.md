# Contributing to Town&Sea (REEDS)

## Before coding

1. Read `AGENTS.md` in `REEDS-md-stack/`.
2. Read `Project.md` in `REEDS-md-stack/`.
3. Read `ARCHITECTURE.md` in `REEDS-md-stack/`.
4. Read the relevant subsystem architecture doc under `REEDS-md-stack/docs/architecture/`.
5. Check `.ai/AGENT_CONTRACT.md` for agent scope and constraints.

## Setup

```bash
make setup
cp .env.example .env
# Edit .env for your local PostgreSQL setup
createdb townandsea
make db-migrate
make sqlc-generate
```

## Development

```bash
make dev-backend   # Terminal 1
make dev-frontend  # Terminal 2
```

## Before committing

```bash
make check         # Full verification suite
```

## Commit discipline

- Keep commits focused and understandable.
- Do not commit known-broken states.
- Do not mix unrelated refactors with feature work.
- Each Stage-00 commit should correspond to a completed section (A–J).

## Architecture changes

If implementation requires changing a locked decision:

1. Stop.
2. Explain the conflict.
3. Propose the alternative.
4. Record a new ADR.
5. Update affected documentation.
6. Only then implement.
