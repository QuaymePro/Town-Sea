# REEDS — Security & Privacy Architecture

## Principles

- Least privilege.
- Server-side authorization.
- Structural tenant isolation.
- Secure session handling.
- Explicit validation.
- Audit sensitive operations.
- Never commit secrets.
- Minimize sensitive logging.

## Session cookies

The PRD requires:

- Secure
- HttpOnly
- SameSite

Use the approved session architecture. Do not replace it with JWT without an explicit decision.

## Security headers

The product requirements call for:

- HSTS
- CSP
- X-Frame-Options
- X-Content-Type-Options
- Referrer-Policy
- Permissions-Policy

Underlying server technology should not be unnecessarily exposed in responses.

## Authorization

Authentication answers who the user is.

Authorization answers what the user may do.

Both are enforced server-side.

## Tenant isolation

Every tenant-sensitive workflow must preserve tenant context and prevent IDOR/cross-tenant access.

## Admin security

Admin operations use least-privilege roles and auditable actions.

Sensitive/destructive operations may require a reason and, where appropriate, multi-person approval.

## AI safety

AI-generated CMS content is treated as untrusted draft material.

The AI sandbox must show output before persistence and require explicit Apply or Discard.

## Privacy / consent

Analytics, tracking, and third-party SDKs must remain blocked until required consent is granted.

Do not log unnecessary personal data.

## Secrets

Secrets belong in an appropriate secret-management mechanism, not Git or hardcoded source.
