# Stage-06 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Storage interface + client | IN PROGRESS | — | — | written; unit tests written; awaiting vet+test |
| B | Database schema | DONE | — | ✅ PASS | 000009 applied (11s) |
| C | sqlc queries | DONE | — | ✅ PASS | generate clean |
| D | Upload endpoint | IN PROGRESS | — | — | written; awaiting vet+test |
| E | Read/reorder/delete + cleanup | IN PROGRESS | — | — | written; awaiting vet+test |
| F | Frontend media UI | DONE | 75aec76 | ✅ PASS | gallery+upload+reorder/delete on detail, covers on list; build/check/lint clean |
| G | Verification surface | DONE | 75aec76 | ✅ PASS | cover badge, counts, distances; mock-backed proofs green |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| dec9f24 | A-C | S3-compatible storage interface+client, property_media schema+queries |
| 4555f6a | D-E | media upload/list/reorder/delete + property-delete storage cleanup |
| 75aec76 | F-G | photo gallery, owner upload/reorder/delete, list covers |

## Recheck (Section 1)

- go build/vet/gofmt + astro build: background jobs (pending at write time)
- `migrate up` → no change; `sqlc generate` → clean
- No `.ai/stage-06-progress.md` existed → fresh start
- **Credentials: ABSENT** — no `.env`, no STORAGE_* env vars → real-cloud verification will be SKIPPED (expected per prompt)

## Decisions

- AWS SDK Go v2 S3 + custom endpoint + forced path-style; NO ACL header (R2 rejects ACLs; bucket-level public access instead)
- `imaging` (disintegration) for thumbnails; 600px wide, JPEG q80; magic-byte sniffing via http.DetectContentType
- Limits: 15MB/upload, 20 photos/property; accept JPEG/PNG/WebP (x/image for webp decode)
- Keys: properties/{pid}/{mid}/original{ext} + thumb.jpg; keys in DB, URLs derived at read
- Unconfigured bucket → Disabled storage → 501 (never silent, never real network)
- Storage-first delete order; outbox-style compensation on partial upload failure
- Reorder requires exact full-set match; no unique(position) constraint (documented)
- Outbox hook recipient stays listing agent; general contact writes no row (unchanged)
