# Stage-15: S3 Presigned URLs for Private Media (B2 private bucket support)

**Objective:** Media must render from a **private** B2 bucket. Today every media
URL is derived as `{STORAGE_PUBLIC_BASE_URL}/{key}`; on a private bucket that
variable is unset and the derived value is a bare key (or, when it is set to the
S3 API endpoint, every fetch 403s). Stage-15 adds **presigned GET URLs**
(`s3.PresignClient.PresignGetObject`) resolved at read time, with a
backwards-compatible fallback to public URLs whenever
`STORAGE_PUBLIC_BASE_URL` is set.

**Scope:** backend storage package + the handlers that build media URLs +
config + 2 Astro SSR frontmatter lines + tests. **No frontend component
changes** — URLs arrive inline in existing fields (`url`, `thumbnail_url`,
`cover_thumbnail_url`, `avatar_url`), so response shape is unchanged.

**Exit condition:** A–F complete, each committed, all Section 9 verification
checks green / SKIPPED-with-reason.

---

## A. Storage interface + S3 client

| Criterion | Done looks like |
|---|---|
| Interface | `storage.Storage` gains `SignedURL(ctx, key string, ttl time.Duration) (string, error)` |
| S3 | `internal/storage/s3.go` builds an `*s3.PresignClient` from the same client (custom endpoint + path-style preserved); `PresignGetObject` with `Expires = ttl`; errors wrapped `storage sign <key>: …` |
| Fake | `Fake.SignedURL` returns `mock-signed://<key>?ttl=<ttl>` (deterministic, no network) |
| Disabled | `Disabled.SignedURL` returns `ErrDisabled` |
| No AWS-only extras | No multipart/presign-PUT/versioning/ACL — GET presigning only |

## B. resolveURL helper

| Criterion | Done looks like |
|---|---|
| Helper | `storage.URLResolver` (`internal/storage/resolve.go`): `NewURLResolver(st, publicBase, ttl, ttlOG)`, `Resolve(ctx, key)`, `ResolveOG(ctx, key)`, `ResolveStored(ctx, stored)` |
| Public branch | `publicBase != ""` → `publicBase + "/" + key` (exact Stage-06 behaviour — no signing call) |
| Signed branch | `publicBase == ""` → `st.SignedURL(ctx, key, ttl)` |
| Failure policy | Signing error → WARN log + fall back to `st.URL(key)` (one bad key never fails a whole listing) |
| TTL defaults | Non-positive TTL → `DefaultSignedURLTTL` (1h) / `DefaultSignedURLTTLOG` (168h) |
| Stored values | `storage.KeyFromStoredValue` normalises a stored reference (bare key *or* legacy public URL, query string stripped) back to a key — avatars are stored as whatever `Put` returned |

## C. Config

| Criterion | Done looks like |
|---|---|
| Vars | `SIGNED_URL_TTL` (default 1h), `SIGNED_URL_TTL_OG` (default 168h) → `Config.SignedURLTTL`, `Config.SignedURLTTLOG` |
| Invalid values | WARN + default (existing `getEnvDuration`; also covers empty/non-positive) |
| Wiring | `(*config.Config).URLResolver(st)` builds the resolver from config (nil-safe) |
| Docs | `.env.example` gains both vars **with comments**; `docs/storage.md` updated (its "no presigning" claim is now false) |

## D. Apply resolveURL at every media call site

| # | Site | Field(s) |
|---|---|---|
| 1 | `property` upload response (`UploadMedia`) | `url`, `thumbnail_url` |
| 2 | `property` media list (`ListMedia`) | `url`, `thumbnail_url` |
| 3 | `property` reorder response (`ReorderMedia`) | `url`, `thumbnail_url` |
| 4 | `property` `attachCovers` → detail / list / mine / search / featured / saved-search alerts | `cover_thumbnail_url` |
| 5 | `agent` listings covers (`GetAgentListings`) | `cover_thumbnail_url` |
| 6 | `agent` profile + directory (`GetAgentProfile`, `ListAgentsDirectory`) | `avatar_url` |
| 7 | `user` `/users/me` (`GetMe`, `PatchMe`) + `UploadAvatar` response | `avatar_url` |
| 8 | `user` avatar delete/replace key extraction | (storage key, not a URL) |

**Admin user list:** the admin user response has no avatar field (verified by
grep: no `avatar_url` in `internal/admin/handler.go`). Nothing to resolve —
recorded as N/A rather than inventing a field (response shapes are frozen).

## E. OG-length TTL via `?og=1`

| Criterion | Done looks like |
|---|---|
| Property detail | `GET /api/v1/properties/:id?og=1` → `cover_thumbnail_url` signed with `SIGNED_URL_TTL_OG` |
| Agent profile | `GET /api/v1/agents/by-slug/:slug?og=1` → `avatar_url` signed with `SIGNED_URL_TTL_OG` |
| Everywhere else | standard TTL (media list, search, directory, listings) — no other endpoint changes |
| Astro SSR | `frontend/src/pages/properties/detail.astro` and `agents/detail.astro` add `?og=1` to the SSR fetch only |

## F. Tests

| Level | Proof |
|---|---|
| Unit (`internal/storage`) | public-base branch; signed branch format; OG TTL; default TTLs; sign-failure fallback; `KeyFromStoredValue` matrix; real `S3.SignedURL` offline assertion (`X-Amz-Signature`, `X-Amz-Expires=3600`, path-style endpoint) |
| Unit (`internal/config`) | defaults, overrides, invalid → default |
| Integration (`internal/property`, fake storage) | media endpoints return signed URLs; `?og=1` returns the longer TTL; public base set → plain public URLs (backwards compatibility) |
| E2E (`frontend/e2e/tests/signed-media.spec.ts`) | create property → upload photo → GET detail → URL is signed → GET the URL → 200 (gated on `STORAGE_BUCKET`, same convention as `property-edit.spec.ts`) |

---

## Explicitly prohibited (this stage)

No frontend fetches of signed URLs (URLs come inline); no upload-flow change
(still server-mediated); no CDN config; no URL rewriting; no response-shape
changes; no bucket/endpoint/credential changes; no sitemap changes; no
client-side retry for expired URLs; no auth/role changes; no new media
endpoints; no caching layers.

## Verification commands

```
go build ./... && go vet ./... && gofmt -l .        # clean
go test ./...                                       # unit (storage, config)
go test -tags=integration -p 1 ./...                # integration
npx astro build ; npm run lint ; npx astro check    # frontend
grep 'og=1' frontend/src/pages/properties/detail.astro frontend/src/pages/agents/detail.astro
npm run e2e                                         # existing specs + signed-media.spec.ts
# live (real B2 credentials): STORAGE_PUBLIC_BASE_URL unset → presigned URL → GET → 200
```

## Design notes (decisions taken here)

1. **Resolution stays server-side and inline.** The frontend already renders
   whatever string arrives in `url` / `thumbnail_url` / `cover_thumbnail_url` /
   `avatar_url`. Signing at read time therefore needs **zero** frontend work and
   keeps URL rotation (a signature TTL) invisible to the client.
2. **Public base wins.** `STORAGE_PUBLIC_BASE_URL` set → plain URLs, exactly as
   Stage-06 produced them. That makes the change deploy-agnostic and reversible
   by configuration alone.
3. **Presigned TTL is bounded by the S3 limit (7 days).** `SIGNED_URL_TTL_OG`
   defaults to 168h, the maximum SigV4 presign window, so crawler-fetched OG
   images stay valid as long as the protocol allows. Shorter standard TTL (1h)
   limits exposure of ordinary page URLs.
4. **`?og=1` is opt-in, additive, and media-only.** It changes no response
   shape — the same field carries a longer-lived URL.
5. **Avatar rows keep storing `Put`'s return value** (a bare key on a private
   bucket, a public URL on a public one). `KeyFromStoredValue` normalises both,
   so pre-Stage-15 rows keep working and no data migration is needed.
