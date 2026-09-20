/**
 * Server-side (Astro SSR frontmatter) API base URL.
 *
 * The Astro Node server has no /api routes of its own and cannot proxy
 * to itself, so server-side fetches need the backend's ABSOLUTE URL.
 * Browser fetches must stay relative (same-origin in production, Vite
 * dev proxy in development) — NEVER import this from client-side code.
 *
 * Set SSR_API_URL in the environment hosting the Astro server (defaults
 * to the local backend).
 */
export function ssrApiUrl(): string {
  return process.env.SSR_API_URL || 'http://localhost:8080';
}
