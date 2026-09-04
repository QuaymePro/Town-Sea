# REEDS — Testing Architecture

## Strategy

Testing is layered and risk-focused.

```text
Static analysis / types / lint
          |
        Unit
          |
     Integration
          |
      Contract
          |
Critical-path E2E
```

## Unit tests

Protect domain/business rules.

Focus on behavior, not implementation trivia.

## Integration tests

Use real PostgreSQL for database behavior that depends on actual PostgreSQL semantics.

Test:

- constraints
- transactions
- migrations
- locking/concurrency where relevant
- sqlc queries

## Contract tests

Protect REST and GraphQL contracts and prevent frontend/backend drift.

## E2E

Cover critical workflows such as:

- authentication
- property publishing
- discovery/search
- inquiry
- viewing workflow
- agency onboarding
- important CMS workflows

## Security tests

Explicitly test:

- tenant isolation
- authorization
- IDOR
- rate limiting
- input validation

## Concurrency

Test race-prone workflows such as two users attempting to reserve or modify the same resource.

## Time

Use controllable clocks for expiration, scheduling, rate limits, and other time-dependent behavior.

## External providers

Use adapters and controlled test doubles/contracts. Do not make ordinary tests depend on live external providers.

## Visual/accessibility

Critical UI should have visual regression coverage where practical. Accessibility targets WCAG 2.1 AA.

## Coverage

Coverage is a signal, not a vanity target. Prioritize high-risk business behavior and failure paths.
