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
| `STORAGE_PUBLIC_BASE_URL` | Base URL objects are **publicly** served from (no trailing slash). **Leave empty for a private bucket** — media URLs are then presigned | R2: `https://<bucket>.<account>.r2.dev` or a custom domain |
| `SIGNED_URL_TTL` | Presigned-URL lifetime for ordinary page URLs (private bucket only). Default `1h` | `30m` |
| `SIGNED_URL_TTL_OG` | Presigned-URL lifetime for crawler/OG fetches (`?og=1`). Default `168h` (7 days — the SigV4 maximum) | `72h` |

See `.env.example` for placeholders. Tests and CI run with no bucket
configured (fake in-memory storage) — no credentials needed.

## Public vs private bucket (Stage-15)

`STORAGE_PUBLIC_BASE_URL` decides how the backend turns a stored object **key**
into a URL the browser can fetch. Response shapes never change — only the URL
value does.

| Deployment | `STORAGE_PUBLIC_BASE_URL` | URLs returned |
|---|---|---|
| Public-read bucket | set (R2 r2.dev domain, custom domain, S3 website endpoint) | `{base}/{key}` — the Stage-06 behaviour, no signing, no expiry |
| Private bucket (default for B2) | **empty** | presigned GET URLs, valid for `SIGNED_URL_TTL` (`?og=1` for crawler fetches → `SIGNED_URL_TTL_OG`) |

Presigning happens **server-side, at read time**, for every media field
(`url`, `thumbnail_url`, `cover_thumbnail_url`, `avatar_url`). The frontend
needs no changes and never talks to the bucket directly: it renders whatever
URL the API returns, so rotating signatures are invisible to it. Signing is a
local SigV4 computation (no request to the provider); a signing failure logs a
WARN and falls back to the unsigned URL rather than failing the response.

`?og=1` is honoured by exactly two endpoints — `GET /api/v1/properties/:id?og=1`
and `GET /api/v1/agents/by-slug/:slug?og=1` — and exists because Astro's SSR
frontmatter fetches those two responses to render OpenGraph tags (`og:image`).
A signed URL in an OG tag must outlive the crawl, hence the long TTL.

### Backblaze B2 (private bucket) setup

1. `STORAGE_ENDPOINT=https://s3.<region>.backblazeb2.com` (e.g.
   `https://s3.eu-central-003.backblazeb2.com`), `STORAGE_REGION=<region>`
   (e.g. `eu-central-003`), `STORAGE_BUCKET=<bucket name>`.
2. `STORAGE_ACCESS_KEY` / `STORAGE_SECRET_KEY`: an application key with
   `readFiles`, `writeFiles`, `deleteFiles` on that bucket only.
3. **Leave `STORAGE_PUBLIC_BASE_URL` empty.** Do **not** point it at the
   `s3.<region>.backblazeb2.com` API endpoint — that endpoint requires signed
   requests, so every derived URL 403s.
4. Browser access to the bucket is **not** needed (no CORS setup): the backend
   presigns and the browser fetches the presigned URL from the same
   endpoint host.

## Required bucket setup

1. **Create the bucket** (any name; put it in `STORAGE_BUCKET`).
2. **Readability**: either keep the bucket private (recommended — presigned
   URLs handle delivery) or make objects publicly readable and set
   `STORAGE_PUBLIC_BASE_URL` (the code sends NO ACL header — R2 rejects ACLs,
   and S3 buckets with Object Ownership enforced do too).
   - Cloudflare R2: public access on the bucket (r2.dev subdomain or custom
     domain) — that domain goes in `STORAGE_PUBLIC_BASE_URL`.
   - AWS S3: attach a bucket policy granting `s3:GetObject` on
     `arn:aws:s3:::<bucket>/*` to `*`, and serve via the bucket's website
     endpoint or CloudFront (that URL goes in `STORAGE_PUBLIC_BASE_URL`).
3. **Write credentials**: an access key with `s3:PutObject`, `s3:GetObject`
   (presigning needs the same permissions the signed request would use) and
   `s3:DeleteObject` on `<bucket>/properties/*` and `<bucket>/avatars/*`
   (least privilege). The code never lists buckets and never touches
   versioning, lifecycle rules, or bucket CORS.
4. **No CORS configuration needed**: uploads go browser → backend → bucket,
   and reads go browser → presigned URL (a plain GET, no credentials)
   (backend-mediated). Browsers never talk to the bucket with credentials.

## Key layout

```
properties/{property_id}/{media_id}/original[.jpg|.png|.webp]
properties/{property_id}/{media_id}/thumb.jpg   (600px wide JPEG)
```

The database stores keys only; URLs are derived at read time — as
`{STORAGE_PUBLIC_BASE_URL}/{key}` on a public bucket, or as a presigned URL on a
private one (see above). Property media keys stay under `properties/…`; user
avatars use `avatars/{user_id}/avatar[.jpg|.png|.webp]`.

## Known limitation (updated, Stage-15)

Photos used to be public-read, so a draft/archived property's images stayed
fetchable by anyone holding the direct URL even though the property record and
its media metadata are correctly owner/admin-only via the API. On a **private
bucket this is fixed**: URLs are presigned and expire (`SIGNED_URL_TTL`,
default 1h), so a leaked draft image URL stops working shortly after it was
handed out. On a **public-read bucket** the object is still world-readable —
that is inherent to publishing objects publicly, and the fix there is to move
to a private bucket (leave `STORAGE_PUBLIC_BASE_URL` empty).

## Deployment checklist (private bucket)

- [ ] `STORAGE_BUCKET`, `STORAGE_ENDPOINT`, `STORAGE_REGION`, keys set.
- [ ] `STORAGE_PUBLIC_BASE_URL` **empty** (private).
- [ ] Backend startup log says `media served via presigned URLs (private bucket)`.
- [ ] `GET /api/v1/properties/:id` returns an `https://…X-Amz-Signature=…`
      `cover_thumbnail_url`, and fetching that URL returns 200.
- [ ] Frontend `.env` needs no change — URLs arrive inline.

