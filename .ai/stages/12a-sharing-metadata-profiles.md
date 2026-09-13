# Stage-12A: Sharing, Metadata, SEO & Basic Agent Profiles

**Objective:** Make every public URL shareable with rich previews — critical for WhatsApp-driven Nigeria real estate. Backend: migration + slug utility + two new endpoints. Frontend: metadata infrastructure, share buttons, basic agent profile, sitemap/robots.

**Exit condition:** A–K DONE in `.ai/stage-12a-progress.md`, each committed, all Section 10 checks green.

---

## A. Migration — user profile fields
- Add `slug TEXT UNIQUE NULL`, `bio TEXT NULL`, `social_links JSONB NULL` to users
- Backfill slugs for existing agents/admins
- Slug rules: lowercase, hyphens, collisions get -2, -3 (or short UUID suffix), reserved words blocked
- Update db/queries/users.sql + regenerate sqlc

## B. Slug utility (Go)
- New `internal/users/slug.go`
- Generation, collision resolution, reserved-word list
- Unit tests
- Slug never regenerated on name change

## C. Basic agent profile page (/agents/[slug])
- Public, no auth
- Content: name, bio, avatar placeholder, published listings grid, contact form, 5yr milestone badge, social links
- Route: /agents/detail?slug=X (query-param fallback — consistent with property detail pattern)
- Reuses Stage-03 inquiry backend for contact form

## D. OG + Twitter Cards
- Every public page: homepage, /properties, property detail, agent profile
- Complete tag set (og:title/description/image/url/type/site_name, twitter:card/title/description/image)
- Absolute URLs for images
- OG image fallback: property → first thumbnail; agent → avatar; else branded static asset

## E. Share buttons
- WhatsApp, Twitter/X, LinkedIn, Facebook, Copy Link, Web Share API (mobile)
- Inline SVG icons, Tailwind-styled
- Placement: property detail (below price/title), agent profile (below name)

## F. Structured data (JSON-LD)
- Property detail: RealEstateListing
- Agent profile: RealEstateAgent
- Homepage: Organization
- Emit as `<script type="application/ld+json">`

## G. Milestone badge (5yr tenure)
- Compute at render (no schema change)
- Renders if users.created_at is >5 years ago
- Only 5yr tier for now

## H. Sitemap + robots.txt
- @astrojs/sitemap package
- Auto-includes: homepage, /properties, published property details, agent profiles
- Excludes: dashboard, login, register, admin, API
- robots.txt static file with Sitemap reference
- Production domain via env var with placeholder default

## I. Canonical URLs + meta descriptions
- Every public page: `<link rel="canonical">`
- Meta description per page (~155-160 chars)

## J. New backend endpoints
- GET /api/v1/agents/by-slug/:slug — public, returns public profile
- GET /api/v1/agents/:id/listings — public, paginated, published listings
- Both use observe.RespondError for errors

## K. Playwright E2E
- share-property.spec.ts — share buttons render, copy-link works
- agent-profile.spec.ts — profile loads, listings render, contact form creates Lead
- og-metadata.spec.ts — crawl HTML, assert OG/Twitter/canonical presence
- sitemap.spec.ts — sitemap responds with expected URLs

## Explicitly Prohibited
- Rebuild landing page (12B)
- Polish agent profile design (12B)
- Agent settings UI (12B)
- Ratings, reviews, response-time stats
- Custom agent themes
- UI libraries — plain Tailwind only
- Slug editing UI
- 10yr/15yr milestone tiers
- Change existing API response shapes
- Endpoints beyond the two specified
