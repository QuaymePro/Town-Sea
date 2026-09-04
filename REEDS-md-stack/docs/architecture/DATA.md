# REEDS — Data Architecture

## Primary data store

PostgreSQL is the source of truth.

## SQL access

Use sqlc.

```text
SQL
  -> sqlc
  -> typed Go access
  -> application/domain
```

Keep SQL explicit and reviewable.

## IDs

Prefer UUIDv7 for distributed, sortable identifiers where appropriate.

Do not introduce unrelated identifier schemes without a reason.

## Migrations

Every schema change is versioned.

Use expand -> migrate -> contract for changes that must remain compatible with overlapping application versions.

Test migration application in CI.

## Transactions

Use explicit transaction boundaries for operations that must be atomic, especially:

- ownership/state transitions
- availability/booking decisions
- important business state changes
- financial records if/when the product later introduces them

## Tenant isolation

Tenant scoping is structural.

```text
identity -> tenant context -> authorization -> data access
```

Tests must verify cross-tenant access is denied.

## Derived data

Search indexes, caches, analytics projections, and other derived representations must not become the authoritative business state.

## Future ingestion

Phase 1 is manual property entry. Keep the canonical model independent from a specific MLS/CRM feed so future ingestion can map into it.
