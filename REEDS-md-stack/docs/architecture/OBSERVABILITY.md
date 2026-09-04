# REEDS — Observability Architecture

## Pillars

- Structured logs
- Metrics
- Distributed traces
- Audit events

Use OpenTelemetry-oriented instrumentation where appropriate.

## Every important workflow should make it possible to answer

- What happened?
- Which operation?
- Which version?
- How long did it take?
- Which dependency failed?
- Which request/trace was involved?

## Correlation

Propagate request/trace identifiers across internal operations and integrations where appropriate.

## Logs

Logs should be structured and searchable.

Never log secrets. Avoid unnecessary personal data.

## Metrics

Track meaningful system and product signals such as:

- request latency
- error rate
- job failure/retry rate
- database health
- integration failures
- search latency
- media processing failures

## Traces

Trace important request paths through:

```text
API -> application -> database
API -> application -> external provider
API -> application -> background job
```

## Audit

Audit events are distinct from ordinary diagnostic logs. They record important business/security/admin actions.
