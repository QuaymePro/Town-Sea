# REEDS — API Architecture

## Boundary

The API is the border between REEDS business logic and external clients.

```text
Client
  -> API boundary
  -> authentication
  -> authorization
  -> validation
  -> application workflow
  -> domain
```

## Protocols

### REST

Use for explicit resource and action operations.

### GraphQL

Use where flexible read composition is genuinely useful.

Do not force every operation into GraphQL.

## API rules

- Validate all external input.
- Authorize on the server.
- Never rely on hidden frontend controls for security.
- Use explicit response contracts/DTOs.
- Use stable machine-readable error codes where appropriate.
- Prefer cursor/keyset pagination for large or changing collections.
- Whitelist sortable/filterable fields.
- Use idempotency for critical retryable mutations.
- Apply context-aware rate limits.
- Use explicit timeouts for external calls.
- Preserve tenant context.
- Keep admin APIs separate in authorization and routing concerns.
- Keep external provider adapters behind interfaces.

## Webhooks

Webhook handling must be:

- authenticated/verified
- validated
- idempotent
- observable
- retry-aware

Prefer acknowledging a valid event quickly and processing heavy work asynchronously.

## API evolution

Prefer:

```text
add -> migrate consumers -> deprecate -> remove
```

over breaking clients unnecessarily.

Major semantic breaks may require versioning.

## Documentation

Use machine-readable contracts for REST and the GraphQL schema as the contract for GraphQL. Typed client generation may be added where it improves consistency.
