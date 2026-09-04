# REEDS — Architecture-to-Build Roadmap

This is a build-oriented sequence, not a new architecture decision list.

## Phase 0 — Foundation

- repository structure
- Go module
- Astro app
- Tailwind
- local development
- configuration loading/validation
- CI skeleton
- PostgreSQL
- migrations
- sqlc generation

## Phase 1 — Identity & Core Data

- users
- agencies/tenants
- roles/permissions
- session/auth architecture
- UUIDv7 generation
- property model
- media metadata

## Phase 2 — Public Discovery

- property pages
- galleries
- search/filtering
- map
- clustering
- localization
- currency presentation
- lead capture
- favorites

## Phase 3 — Operations

- admin control plane
- property CRUD
- bulk media
- agent availability
- viewing workflow
- lead routing
- notifications
- calendar integration/manual `.ics`

## Phase 4 — CMS & AI

- rich editor
- guides
- AI draft generation
- translation
- AI sandbox
- human review/publish

## Phase 5 — Hardening

- observability
- security hardening
- performance
- accessibility
- integration tests
- E2E
- load/performance testing
- deployment automation
- backup/restore testing

## Phase 6 — Scale Evolution

Only if justified by real operational requirements:

- stronger search infrastructure
- regional media pipeline
- service extraction
- additional infrastructure

Do not pre-build Phase 6 complexity.
