# REEDS — Deployment & Release Architecture

## Environments

```text
Local -> Development -> Staging -> Production
```

Production is not a development playground.

## Release pipeline

```text
commit
 -> CI
 -> verification
 -> build artifact
 -> staging
 -> validation
 -> production
 -> observe
```

## CI

Run appropriate:

- formatting
- lint/static analysis
- type checking
- unit tests
- integration tests
- security checks
- build
- E2E checks at appropriate stages

## Artifacts

Build deterministic, identifiable artifacts. Avoid production builds that depend on uncontrolled server state.

## Database

Migrations are versioned and tested. Use backward-compatible deployment patterns when old and new application versions can overlap.

## Deployment

Production deployment should be zero-downtime capable and health-aware.

Feature flags separate deployment from user-visible release.

Canary releases are available for risky changes.

## Recovery

Support both:

- rollback
- roll-forward

A database rollback is not automatically the same as an application rollback.

## Configuration

Environment-specific configuration is validated at startup.

Secrets are not stored in Git.

## Backups

Backups need:

- defined frequency
- retention
- encryption
- verification
- restore testing

## Disaster recovery

Define RPO and RTO according to actual business requirements rather than arbitrary enterprise numbers.

## Infrastructure

Infrastructure should be reproducible as code.

Do not rely on undocumented manual production configuration.
