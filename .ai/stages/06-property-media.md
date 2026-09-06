# Stage-06: Property Media

**Objective:** Backend-mediated photo upload with thumbnail generation to S3-compatible storage, ordered media lists, owner/admin authorization, and storage cleanup on both single- and property-delete. No real credentials expected — mock-backed verification, honest SKIPPED for live cloud.

**Exit condition:** A–G DONE in `.ai/stage-06-progress.md`, each committed, all Section 10 checks green/SKIPPED-with-reason, Actions checked or honestly uncheckable.

---

## A. Storage Interface + Client

| Criterion | Done looks like |
|---|---|
| Interface | `internal/storage.Storage`: `Put(ctx, key, body, contentType) (url string, err)`, `Delete(ctx, key)`, `URL(key) string`. Fake in `internal/storage/fake.go` (map-backed, records calls, no network) |
| S3 client | AWS SDK Go v2 S3 (`github.com/aws/aws-sdk-go-v2/service/s3` + `aws-sdk-go-v2/...credentials`) with **custom endpoint** (works against R2/MinIO/AWS interchangeably); `PutObject` with `public-read` ACL... (see decision: bucket-policy vs ACL — R2 rejects ACLs! Use NO ACL header, document bucket-level public access instead. Provider-agnostic = no ACL param) |
| No AWS-only features | No presigning, no versioning tricks, no S3-specific headers beyond ContentType |
| Config | `STORAGE_ENDPOINT, STORAGE_REGION, STORAGE_BUCKET, STORAGE_ACCESS_KEY, STORAGE_SECRET_KEY, STORAGE_PUBLIC_BASE_URL` (+ placeholders in `.env.example`); empty endpoint/bucket → server wires the fake? NO — server requires config only when media routes hit storage? Decision: storage client constructed at startup; if bucket unconfigured, media upload endpoints return 501 Not Implemented (explicit, not silent). Document |
| Key scheme | `properties/{property_id}/{media_id}/original[.ext]` + `.../thumb.jpg`; keys stored in DB, URLs derived as `{PUBLIC_BASE_URL}/{key}` |
| Images | `github.com/disintegration/imaging` (maintained, pure Go, simple API — chosen over gift/drawx for minimal API surface); thumbnail **600px wide, aspect-kept, JPEG quality 80**; accept JPEG/PNG/WebP by **magic-byte sniffing** (`net/http.DetectContentType` on first 512 bytes — stdlib, no new dep for detection); **max 15MB** per upload; **max 20 photos** per property |

## B. Database Schema

| Criterion | Done looks like |
|---|---|
| Table | `property_media`: `id UUIDv7 PK`, `property_id UUID NOT NULL → properties(id) CASCADE`, `storage_key TEXT NOT NULL` (original), `thumbnail_key TEXT NOT NULL`, `position INT NOT NULL DEFAULT 0 CHECK (>=0)`, `created_at`. Unique `(property_id, position)`? NO — reordering with unique constraint needs deferred juggling; instead plain index + app-level max(position)+1 assignment. Documented |
| Indexes | `(property_id)`, `(property_id, position)` |
| Migration | `000009_property_media.up/down.sql`, reversible |

## C. sqlc Queries

| Criterion | Done looks like |
|---|---|
| Queries | `CreateMedia`, `ListMediaForProperty` (`ORDER BY position ASC, created_at ASC`), `GetMediaByID`, `UpdateMediaPosition` (by id), `MaxMediaPosition` (next-position assignment), `CountMediaForProperty` (cap check), `DeleteMedia`, `ListMediaForPropertyBulk`? NO — reuse ListMediaForProperty for cleanup (fetch then delete each). `DeleteAllMediaForProperty` NOT added (cleanup must delete storage objects one-by-one anyway; a blind SQL delete would bypass that) |
| Visibility | Handler-level, reusing Stage-02 property visibility (fetch property first) |

## D. Upload Endpoint

| Criterion | Done looks like |
|---|---|
| Route | `POST /api/v1/properties/:id/media`, multipart `photo` field, `RequireRole(agent,admin)` + ownership check (exact Stage-02 pattern) |
| Flow | parse (15MB cap via `MaxBytesReader` + size check) → sniff type (JPEG/PNG/WebP only, else 400/415) → decode → thumbnail 600px → UUIDv7 media id → keys → Put original + thumb → CreateMedia at max+1 (cap 20 → 400) → 201 with row JSON (public URLs included) |
| Unconfigured storage | 501 with clear error (not 500 mystery) |

## E. Read/Reorder/Delete + Property-Delete Cleanup

| Criterion | Done looks like |
|---|---|
| `GET /properties/:id/media` | public; property visibility enforced first (draft → 401/403 like property GET) |
| `PATCH /properties/:id/media/reorder` | body `{order: [media_id...]}` — must contain exactly the property's current media ids (else 400); owner/admin only; updates positions transactionally-ish (sequential updates; small N) |
| `DELETE /properties/:id/media/:media_id` | owner/admin; deletes storage original+thumb THEN db row (storage-first so a storage failure doesn't orphan silently... actually DB-first vs storage-first: if storage delete fails after DB delete → orphan objects; if DB delete fails after storage delete → broken URLs. Either order can leak on partial failure. Decision: storage-first, then DB; log storage failures but still delete DB row? NO — fail the request on storage error (retryable by client, no silent leak). Document) |
| Property hard-delete | Stage-02 `DELETE /properties/:id` lists media first, deletes all storage objects, then deletes property (FK cascade clears rows). Logged cleanup failures fail the request (no silent orphan). Called out as Stage-02 code change |
| Cap | 20 photos; reorder validates full-set match |

## F. Frontend Media UI

| Criterion | Done looks like |
|---|---|
| Create/edit | File input (multiple) on `/properties/new` (+ simple edit capability on detail for owner: upload form shown when owner views own property) |
| Display | Thumbnails on detail page + cover (position 0) on list cards |
| Reorder/delete | Up/down buttons + delete button on detail (owner only, session-checked via /me + agent match... owner check needs agent_id: detail API returns property incl. agent_id — compare with /me id client-side) |

## G. Verification Surface

| Criterion | Done looks like |
|---|---|
| Proof | Property detail shows multiple photos; list cards show cover; reorder changes cover; all against mock-backed test server in integration tests + real build |

---

## Verification Commands

```
migrate ... up / down 1 / up   # 000009
sqlc generate (twice, identical)
go build/vet, gofmt -l . (empty)
go test ./internal/storage ./internal/property -v   # mock-backed, no creds
# real-cloud (SKIP if no creds): upload lands (HeadObject), delete removes (HeadObject 404)
go test -tags=integration ./internal/property -v    # media authz matrix + cleanup proofs
# magic-byte: text-as-.jpg rejected; real thumb dims asserted (width 600)
# cap: 21st upload rejected; cross-agent upload/delete/reorder 403
# property DELETE removes rows + (mock-recorded) storage deletes
npx astro build   # full completion
# push + check Actions
```
