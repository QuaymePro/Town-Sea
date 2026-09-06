# Object Storage Setup (Stage-06)

Property photos are stored in an S3-compatible bucket (AWS S3, Cloudflare R2,
MinIO, ...). The bucket itself is provisioned **manually** — this codebase only
consumes it via environment variables. No code in this repo creates buckets.

## Environment variables

| Variable | Meaning | Example |
|---|---|---|
| `STORAGE_ENDPOINT` | S3 API endpoint. Empty = real AWS S3 | `https://<account-id>.r2.cloudflarestorage.com` (R2) |
| `STORAGE_REGION` | Region (R2 accepts `auto`) | `auto` |
| `STORAGE_BUCKET` | Bucket name. **Empty disables uploads** (endpoints return 501) | `townandsea-media` |
| `STORAGE_ACCESS_KEY` | Access key ID | (from provider dashboard) |
| `STORAGE_SECRET_KEY` | Secret access key | (from provider dashboard) |
| `STORAGE_PUBLIC_BASE_URL` | Base URL objects are publicly served from (no trailing slash) | R2: `https://<bucket>.<account>.r2.dev` or a custom domain |

See `.env.example` for placeholders. Tests and CI run with no bucket
configured (fake in-memory storage) — no credentials needed.

## Required bucket setup

1. **Create the bucket** (any name; put it in `STORAGE_BUCKET`).
2. **Public read**: objects must be publicly fetchable (the code sends NO
   ACL header — R2 rejects ACLs, and S3 buckets with Object Ownership
   enforced do too).
   - Cloudflare R2: enable public access on the bucket (r2.dev subdomain
     or custom domain) — that domain goes in `STORAGE_PUBLIC_BASE_URL`.
   - AWS S3: attach a bucket policy granting `s3:GetObject` on
     `arn:aws:s3:::<bucket>/*` to `*`, and serve via the bucket's website
     endpoint or CloudFront (that URL goes in `STORAGE_PUBLIC_BASE_URL`).
3. **Write credentials**: an access key with `s3:PutObject` and
   `s3:DeleteObject` on `<bucket>/properties/*` (least privilege).
   No other permissions are needed — the code never lists buckets,
   never presigns, never touches versioning or CORS.
4. **No CORS configuration needed**: uploads go browser → backend →
   bucket (backend-mediated). Browsers never talk to the bucket directly.

## Key layout

```
properties/{property_id}/{media_id}/original[.jpg|.png|.webp]
properties/{property_id}/{media_id}/thumb.jpg   (600px wide JPEG)
```

The database stores keys only; public URLs are derived at read time as
`{STORAGE_PUBLIC_BASE_URL}/{key}`.

## Known limitation (accepted, Stage-06)

Photos are public-read, so a draft/archived property's images remain
fetchable by anyone holding the direct URL even though the property
record and its media metadata are correctly owner/admin-only via the
API. Signed/expiring URLs are the deferred fix if this ever matters.
