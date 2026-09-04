# REEDS — Media Architecture

## Initial stack

- Cloudflare R2 for object storage.
- Cloudflare Images for image delivery/optimization.

## Application boundary

The application should interact with a media abstraction rather than scattering provider-specific calls throughout domain code.

## Required behavior

- High-resolution galleries.
- Modern formats such as WebP/AVIF.
- Responsive delivery.
- Lazy loading.
- Stable dimensions to reduce layout shift.
- Bulk upload.
- Explicit image ordering.
- Meaningful alt text.
- AI-assisted alt-text suggestions where appropriate.

## Upload lifecycle

Prefer:

```text
request upload intent
 -> client uploads
 -> validate/record asset
 -> associate asset with domain entity
 -> process/derive variants
```

Heavy processing belongs in background jobs.

## Future migration

The initial Cloudflare-based implementation should leave room for a future self-built/regional media pipeline if scale and geography justify it.

The domain should not depend on Cloudflare-specific semantics.
