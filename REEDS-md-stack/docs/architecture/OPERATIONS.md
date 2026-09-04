# REEDS — Operations & Control Plane

## Admin application

The admin interface is a dedicated control plane.

It does not bypass domain rules or directly manipulate PostgreSQL as a routine workflow.

## Roles

Use least-privilege internal roles, such as:

- Support
- Moderation
- Operations
- Finance
- Security
- Super Admin

Exact roles may evolve.

## Auditing

Important administrative actions should record, as appropriate:

- actor
- tenant
- action
- resource
- timestamp
- reason
- relevant before/after state
- request/trace context

Sensitive values must be redacted appropriately.

## Moderation

Property/content moderation should use explicit state transitions rather than arbitrary status strings.

## Support

Support tooling should provide operational visibility without granting unnecessary access.

If impersonation is ever implemented, it must be explicit, temporary, visible, permission-restricted, and audited.

## Job operations

Operators should be able to inspect failed/retrying/dead-lettered work and use controlled retry/requeue actions.

## Feature flags

Operational flag controls must be permissioned, validated, and auditable.

## Development/review utilities

The PRD requires:

- mock property seeding
- clear mock data
- lead simulation
- mobile UX override
- scheduling inspection harness
- AI content sandbox

Production gating must follow the PRD.

## Bulk operations

Bulk changes should be:

- previewable where practical
- validated
- asynchronous for heavy work
- audited
- recoverable where possible
