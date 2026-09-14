# Stage-12B: Agent Profile Polish, Settings Page, Avatar Upload, Slug Editing, Public Agent Directory

## Locked Decisions

### A. Migration

- `ALTER TABLE users ADD COLUMN avatar_url TEXT NULL`
- Create `slug_redirects` table:
  ```sql
  CREATE TABLE slug_redirects (
      old_slug TEXT PRIMARY KEY,
      user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
      created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
      expires_at TIMESTAMPTZ NOT NULL
  );
  CREATE INDEX idx_slug_redirects_expires ON slug_redirects(expires_at);
  ```
- Reversible migration
- Update sqlc queries + regenerate

### B. New Backend Endpoints

**Public:**
- `GET /api/v1/agents?limit=&offset=&q=` — directory listing (agents with ≥1 published listing only)

**Authenticated self:**
- `GET /api/v1/users/me` — full user record
- `PATCH /api/v1/users/me` — update name, bio, socials, slug
- `POST /api/v1/users/me/avatar` — multipart, reuses Stage-06 storage
- `DELETE /api/v1/users/me/avatar` — deletes object + clears column

All use `observe.RespondError`; log via `slog`.

### C. Slug Editing + Redirect

- Validate: lowercase, alphanumeric + hyphens, 3-64 chars, reserved word block, collision check
- On change: insert `slug_redirects(old_slug, user_id, expires_at = NOW() + INTERVAL 'SLUG_REDIRECT_DAYS days')` then update `users.slug`
- Env var: `SLUG_REDIRECT_DAYS` (default 30) — read at startup, add to `.env.example`
- Redirect lookup in agent profile handler:
  - If slug is live → serve
  - If in redirects and not expired → 301 to current
  - If expired → delete + 404
  - Else → 404
- Reserved list: admin, agents, api, dashboard, login, register, settings, profile, search, properties, about, contact, terms, privacy

### D. Avatar Upload

- Storage key: `avatars/<user_id>/avatar.<ext>`
- Uses Stage-06 storage layer
- Generates thumbnail (reuse Stage-06 image processing)
- On replace: delete old object
- On storage unconfigured: return 501
- Client validation: JPEG/PNG/WebP, max size (reuse Stage-06 limits)

### E. Agent Profile Polish (`/agents/detail?slug=X`)

- Hero: avatar (or placeholder), name, milestone badge (highest tier only: 5/10/15yr), bio, socials row, stats strip (only if milestone earned — published listings + years), share buttons
- Listings grid: nicer cards, hover states, empty state polish
- Responsive
- Keep SSR (`export const prerender = false`)
- JSON-LD RealEstateAgent — enrich with avatar + bio

### F. Settings Page (`/dashboard/settings`)

- All roles can access
- Everyone: name, avatar upload/remove, email display, role display
- Agents/admins additionally: bio, socials (WhatsApp/LinkedIn/X/Facebook/email), slug editing (with warning modal), "View public profile →" link
- Save: `PATCH /api/v1/users/me` + toast
- Slug change warning modal: "Changing your slug will break existing shared links. Old links will redirect for 30 days."

### G. Public Agent Directory (`/agents`)

- SSR page, card grid
- Only agents with ≥1 published listing
- Alphabetical by name
- Pagination >24
- Optional name search
- Card: avatar/placeholder, name, milestone badge (if earned), listing count, "View profile" link
- JSON-LD ItemList of RealEstateAgent
- OG tags: "Browse Agents — Town&Sea"
- Sitemap inclusion

### H. Playwright E2E

- `agent-settings.spec.ts` — profile edit, bio, socials, slug change (warning)
- `avatar-upload.spec.ts` — upload, preview, delete (uses small test fixture)
- `agent-profile-polish.spec.ts` — hero, badge, listings, socials
- `agent-directory.spec.ts` — index, only-agents-with-listings rule, search, pagination
- `slug-redirect.spec.ts` — slug change → old URL 301; expired → 404 (may need test env var override)
- Update `global-setup.ts` if needed to clean test avatars
