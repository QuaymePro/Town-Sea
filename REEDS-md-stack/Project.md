# REEDS — Product Specification

> Source: approved product requirements. Keep product requirements separate from implementation decisions.

## Product Intent & Boundaries

REEDS is a greenfield rebuild of the Town & Sea luxury real-estate platform for a premium, high-performance public experience targeting ultra-high-net-worth international clients looking to buy or rent in Monaco, combined with a modern custom administrative backend.

### Product boundaries

- Agent scheduling supports an admin-configurable Automatic vs Manual calendar synchronization mode.
- WhatsApp integration uses context-aware `wa.me` deep links rather than a managed chatbot API.
- Phase 1 property ingestion is manual; the data architecture must accommodate future MLS/CRM feeds.
- The platform is a discovery and lead-generation engine. Financial transactions, contract negotiations, and physical viewings occur offline.

## Actors

- Public Guests
- Authenticated Clients
- Agents
- Platform Admins / Content Managers
- Development & Delivery Team

## Core Capabilities

### Public frontend

- Premium desktop parallax and scroll-triggered animation.
- Automatic mobile degradation that disables heavy effects.
- Persistent EN/FR/IT language settings.
- Currency display such as EUR/USD/GBP with dynamic conversion.
- High-resolution optimized property galleries.
- Interactive clustered maps.
- Monaco-specific luxury filters.
- WhatsApp deep links, inquiry forms, and newsletter signup.
- Favorites and viewing-schedule tracking for authenticated clients.

### Admin operations

- Property CRUD.
- Bulk high-resolution gallery upload and ordering.
- Standard and luxury attribute tagging.
- Future CRM/MLS-compatible data model.
- Agent working hours and viewing slots.
- Lead aggregation and routing.
- Viewing request approval/rejection.
- Automatic external calendar sync or manual `.ics` export depending on configuration.

### AI-assisted CMS

- Rich text editor.
- AI drafting and metadata suggestions.
- EN/FR/IT translation assistance.
- Human review before publication.
- AI sandbox with explicit Apply/Discard behavior.

### Development/review tooling

- Mock property seeding and clearing.
- Lead simulation.
- Mobile UX override.
- Scheduling inspection harness.
- AI content inspection sandbox.

## Success Measures

- 50+ dense property pins without browser lag.
- Correct compound luxury filtering.
- Smooth desktop animation.
- Improved mobile performance through degradation.
- Reliable high-resolution gallery bulk upload.
- Correct `.ics` timezone and property details.
- Safe multilingual AI-assisted content publishing.

## Non-Functional Requirements

- Target TTFB: under 600ms through caching, optimized queries, and backend architecture.
- Automatic sitemap and robots.txt generation.
- WebP/AVIF, responsive `srcset`, and lazy loading for imagery.
- Remove legacy polyfills/dead code.
- Security headers: HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy, Permissions-Policy.
- Session cookies: Secure, HttpOnly, SameSite.
- WCAG 2.1 AA target.
- Preserve mobile pinch-to-zoom.
- Meaningful image alt text, with AI suggestions where useful.
- GDPR/ePrivacy-compliant consent gating for analytics/tracking/third-party SDKs.
- Strict localization consistency.

## Explicit Open Product Question

- Currency conversion rate source is still marked TODO in the PRD: static vs dynamic API. Do not invent a final decision in implementation.
