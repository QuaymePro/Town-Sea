# REEDS — Architecture

## 1. Architectural Shape

REEDS is a **modular monolith first**.

```text
Clients
  |
  +--> Astro frontend
  |
  +--> REST / GraphQL API
          |
          v
     Application layer
          |
          v
       Domain layer
          |
     +----+----+
     |         |
 Infrastructure  Integration adapters
     |         |
     +----+----+
          |
      PostgreSQL / external providers
```

The system is designed so that individual modules can later be extracted if there is a concrete reason.

## 2. Dependency Direction

Dependencies point inward toward business/domain logic.

- Presentation may depend on application/API contracts.
- Application may depend on domain.
- Infrastructure implements interfaces required by application/domain.
- Domain must not depend on concrete PostgreSQL, Cloudflare, payment, map, email, or AI providers.

## 3. Source of Truth

PostgreSQL is authoritative for business state.

Derived systems include:

- search indexes
- caches
- analytics projections
- AI-derived metadata unless explicitly promoted to business data

Derived systems must be rebuildable from authoritative state where practical.

## 4. Backend

Go owns:

- HTTP/API boundaries
- authentication and authorization
- application workflows
- domain logic
- transactions
- background jobs
- integration orchestration

## 5. Frontend

Astro + TypeScript + Tailwind owns presentation and client interaction.

The frontend is one coherent application, not a collection of unrelated micro-frontends.

## 6. Database

PostgreSQL + sqlc.

SQL remains explicit and reviewable. Avoid introducing an ORM without a new architecture decision.

## 7. Integrations

External systems sit behind adapters/interfaces.

Examples:

- calendar providers
- media providers
- maps/geocoding
- AI providers
- email
- future payment/integration providers

## 8. Evolution Rules

Do not introduce microservices, Redis, Kubernetes, a second database, or a new framework solely because a single feature could use them.

Extract a service only when the modular boundary has a demonstrated operational reason to become independent.

## 9. AI/Vibe-Coding Rule

AI is an implementation assistant, not an architecture authority.

AI-generated code must conform to locked architecture decisions.
