// Shared API client for Town&Sea pages. Vanilla fetch against the Go backend.
// Endpoint shapes mirror the Stage-02/03/05 handlers; no backend change needed.
//
// apiBase is CONTEXT-AWARE (Stage-14B):
// - Server side (Astro SSR frontmatter): the Astro Node server has no /api
//   routes and cannot proxy to itself, so fetches need the backend's
//   ABSOLUTE URL (SSR_API_URL, default http://localhost:8080). See lib/ssr.ts.
// - Browser: PUBLIC_API_URL if set, else '' (relative) — same-origin in
//   production, Vite dev proxy (/api → :8080) in development/tunnel.
// The SSR branch is dead code in the browser bundle (import.meta.env.SSR is
// statically false there), so SSR_API_URL never reaches the browser.
import { ssrApiUrl } from './ssr';

export const apiBase: string =
  import.meta.env.SSR
    ? ssrApiUrl()
    : (import.meta as { env?: { PUBLIC_API_URL?: string } }).env?.PUBLIC_API_URL || '';

export interface DisplayPrice {
  amount: number;
  currency: string;
}

export interface Property {
  id: string;
  agent_id: string;
  title: string;
  description: string;
  listing_type: string;
  status: string;
  property_type: string;
  price_amount: string;
  price_currency: string;
  display_price: DisplayPrice;
  bedrooms?: number | null;
  bathrooms?: number | null;
  area_value?: string | null;
  area_unit?: string | null;
  address_line: string;
  city: string;
  region: string;
  country: string;
  postal_code: string;
  latitude?: number | null;
  longitude?: number | null;
  distance_meters?: number | null;
  cover_thumbnail_url?: string | null;
  /** Stage-12C: admin-curated landing feature flag (additive backend field). */
  featured: boolean;
  features: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface SearchResponse {
  properties: Property[];
  limit: number;
  offset: number;
  sort: string;
}

export interface MediaItem {
  id: string;
  property_id: string;
  url: string;
  thumbnail_url: string;
  position: number;
  created_at: string;
}

// JSON bodies are parsed as `unknown` and asserted at the call site via
// jsonOrThrow<T>(res): T is the caller-declared contract shape (the exported
// interfaces in this file). The error path is the only runtime-validated part
// (string `error` field) because it is rendered to users.
async function jsonOrThrow<T>(res: Response): Promise<T> {
  const body: unknown = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg: unknown = (body as { error?: unknown }).error;
    const message = typeof msg === 'string' && msg ? msg : `Request failed (${res.status})`;
    const err = new Error(message) as Error & { status: number };
    err.status = res.status;
    throw err;
  }
  return body as T;
}

/** Error status for branch-on-status callers (e.g. edit page maps 403 → not-found UI). */
export function httpStatus(err: unknown): number | null {
  if (err instanceof Error) {
    const st: unknown = (err as { status?: unknown }).status;
    return typeof st === 'number' ? st : null;
  }
  return null;
}

function coded(status: number, message: string): Error {
  const err = new Error(message) as Error & { status: number };
  err.status = status;
  return err;
}

/** Public property search. Params map 1:1 to the backend query parser. */
export async function searchProperties(params: URLSearchParams): Promise<SearchResponse> {
  const res = await fetch(`${apiBase}/api/v1/properties/search?${params.toString()}`);
  const body = await jsonOrThrow<SearchResponse>(res);
  return {
    properties: body.properties || [],
    limit: body.limit ?? 50,
    offset: body.offset ?? 0,
    sort: body.sort || 'newest',
  };
}

/** Single property. Sends session cookie so owners can view drafts. */
export async function getProperty(id: string, currency = ''): Promise<Property> {
  const q = currency ? `?currency=${encodeURIComponent(currency)}` : '';
  const res = await fetch(`${apiBase}/api/v1/properties/${id}${q}`, { credentials: 'include' });
  if (res.status === 404) throw coded(404, 'Property not found.');
  if (res.status === 401) throw coded(401, 'This listing is not public — please sign in as its agent.');
  if (res.status === 403) throw coded(403, 'You do not have access to this listing.');
  return jsonOrThrow<Property>(res);
}

/** Agent's own properties, any status. 401 when signed out. */
export async function getMine(): Promise<Property[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/mine`, { credentials: 'include' });
  if (res.status === 401) throw coded(401, 'Please sign in as an agent to view your dashboard.');
  const body = await jsonOrThrow<{ properties?: Property[] }>(res);
  return body.properties || [];
}

/** Media list for a property (visibility enforced backend-side). */
export async function getMedia(propertyId: string): Promise<MediaItem[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/${propertyId}/media`, { credentials: 'include' });
  if (!res.ok) return [];
  const body = (await res.json().catch(() => ({}))) as { media?: MediaItem[] };
  return body.media || [];
}

export interface MeUser {
  id: string;
  email: string;
  name: string;
  role: string;
}

/** Current session user, or null when signed out. Never throws. */
export async function getMe(): Promise<MeUser | null> {
  try {
    const res = await fetch(`${apiBase}/api/v1/auth/me`, { credentials: 'include' });
    if (!res.ok) return null;
    const body = (await res.json()) as { user?: MeUser };
    return body.user || null;
  } catch {
    return null;
  }
}

export interface InquiryPayload {
  property_id: string;
  name: string;
  email: string;
  phone?: string;
  message: string;
}

/** Public inquiry submission (no login required). */
export async function submitInquiry(payload: InquiryPayload): Promise<void> {
  const res = await fetch(`${apiBase}/api/v1/inquiries`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
  await jsonOrThrow<unknown>(res);
}

// --- Stage-10: saved searches & alerts (session-authenticated) ---

export interface SavedSearch {
  id: string;
  user_id: string;
  name: string;
  filters: Record<string, string>;
  filter_summary: string;
  is_active: boolean;
  last_alert_sent_at: string | null;
  created_at: string;
  updated_at: string;
  new_matches: number;
}

export interface SavedMatches {
  matches: Property[];
  count: number;
}

function authHeaders(): Record<string, string> {
  return { 'Content-Type': 'application/json' };
}

/** Save the current search. 401 when signed out. */
export async function createSavedSearch(name: string, filters: Record<string, string>): Promise<SavedSearch> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches`, {
    method: 'POST',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify({ name, filters }),
  });
  if (res.status === 401) throw new Error('Please sign in to save searches.');
  return jsonOrThrow<SavedSearch>(res);
}

/** Own saved searches with live new-match counts. 401 when signed out. */
export async function listSavedSearches(): Promise<SavedSearch[]> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches`, { credentials: 'include' });
  if (res.status === 401) throw new Error('Please sign in to view your saved searches.');
  const body = await jsonOrThrow<{ saved_searches?: SavedSearch[] }>(res);
  return body.saved_searches || [];
}

/** Rename and/or pause/resume. Resume keeps the alert baseline (no instant send). */
export async function updateSavedSearch(
  id: string,
  patch: { name?: string; is_active?: boolean },
): Promise<SavedSearch> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches/${id}`, {
    method: 'PUT',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify(patch),
  });
  if (res.status === 401) throw new Error('Please sign in to manage saved searches.');
  if (res.status === 404) throw new Error('Saved search not found.');
  return jsonOrThrow<SavedSearch>(res);
}

/** Delete an own saved search. */
export async function deleteSavedSearch(id: string): Promise<void> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches/${id}`, {
    method: 'DELETE',
    credentials: 'include',
  });
  if (res.status === 401) throw new Error('Please sign in to manage saved searches.');
  if (res.status === 404) throw new Error('Saved search not found.');
  await jsonOrThrow<unknown>(res);
}

/** Matches listed since the last alert (dashboard badge source). */
export async function getSavedMatches(id: string, limit = 10): Promise<SavedMatches> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches/${id}/matches?limit=${limit}`, {
    credentials: 'include',
  });
  if (res.status === 401) throw new Error('Please sign in to view matches.');
  if (res.status === 404) throw new Error('Saved search not found.');
  const body = await jsonOrThrow<{ matches?: Property[]; count?: number }>(res);
  return { matches: body.matches || [], count: body.count ?? 0 };
}

// --- Stage-11B: lead management (agent/admin, ownership enforced backend-side) ---

export interface LeadInquiry {
  id: string;
  lead_id: string;
  property_id?: string | null;
  /** Backend names this key `property_title` (empty for general inquiries). */
  property_title?: string;
  message: string;
  created_at: string;
}

export interface Lead {
  id: string;
  name: string;
  email: string;
  phone?: string | null;
  status: string;
  agent_id?: string | null;
  source: string;
  created_at: string;
  updated_at: string;
}

export interface LeadDetail extends Lead {
  inquiries: LeadInquiry[];
}

export interface LeadList {
  leads: Lead[];
  limit: number;
  offset: number;
}

/** Own leads (agent) or all (admin). Backend supports limit/offset only — search/sort/filter are client-side. */
export async function listLeads(limit = 100, offset = 0): Promise<LeadList> {
  const res = await fetch(`${apiBase}/api/v1/leads?limit=${limit}&offset=${offset}`, {
    credentials: 'include',
  });
  if (res.status === 401) throw coded(401, 'Please sign in as an agent to view leads.');
  if (res.status === 403) throw coded(403, 'Your role cannot view leads.');
  const body = await jsonOrThrow<LeadList>(res);
  return { leads: body.leads || [], limit: body.limit ?? limit, offset: body.offset ?? offset };
}

/** Lead with chronological inquiry history. 403/404 both surface (page maps 403 → not-found UI). */
export async function getLead(id: string): Promise<LeadDetail> {
  const res = await fetch(`${apiBase}/api/v1/leads/${id}`, { credentials: 'include' });
  if (res.status === 401) throw coded(401, 'Please sign in as an agent to view this lead.');
  if (res.status === 404) throw coded(404, 'Lead not found.');
  const body = await jsonOrThrow<LeadDetail>(res);
  return { ...body, inquiries: body.inquiries || [] };
}

/** Status (owner/admin) and/or reassignment (admin only). */
export async function patchLead(id: string, patch: { status?: string; agent_id?: string }): Promise<Lead> {
  const res = await fetch(`${apiBase}/api/v1/leads/${id}`, {
    method: 'PATCH',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify(patch),
  });
  if (res.status === 401) throw coded(401, 'Please sign in to manage this lead.');
  return jsonOrThrow<Lead>(res);
}

// --- Stage-11A: agent property + photo management (session-authenticated) ---

export interface PropertyInput {
  title: string;
  description?: string;
  listing_type: string;
  property_type: string;
  status?: string;
  price_amount: number;
  price_currency: string;
  bedrooms?: number | null;
  bathrooms?: number | null;
  area_value?: number | null;
  area_unit?: string | null;
  address_line: string;
  city: string;
  region?: string;
  country: string;
  postal_code?: string;
  latitude?: number | null;
  longitude?: number | null;
  features?: Record<string, unknown>;
}

/** Create a listing (agent/admin). Owner comes from the session. */
export async function createProperty(input: PropertyInput): Promise<Property> {
  const res = await fetch(`${apiBase}/api/v1/properties`, {
    method: 'POST',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify(input),
  });
  if (res.status === 401) throw coded(401, 'Please sign in as an agent to create listings.');
  if (res.status === 403) throw coded(403, 'An agent or admin role is required to create listings.');
  return jsonOrThrow<Property>(res);
}

/** Full update of a listing (owner/admin). Backend replaces all mutable fields — always send the complete object. */
export async function updateProperty(id: string, input: PropertyInput): Promise<Property> {
  const res = await fetch(`${apiBase}/api/v1/properties/${id}`, {
    method: 'PUT',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify(input),
  });
  if (res.status === 401) throw coded(401, 'Please sign in as the listing agent to save changes.');
  return jsonOrThrow<Property>(res);
}

/** Upload one photo (multipart `photo` field). XHR powers per-file progress (fetch has no upload events). */
export function uploadMedia(
  propertyId: string,
  file: File,
  onProgress?: (loaded: number, total: number) => void,
): Promise<MediaItem> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open('POST', `${apiBase}/api/v1/properties/${propertyId}/media`);
    xhr.withCredentials = true;
    xhr.upload.addEventListener('progress', (e) => {
      if (e.lengthComputable) onProgress?.(e.loaded, e.total);
    });
    xhr.addEventListener('load', () => {
      let body: { error?: string } = {};
      try {
        body = JSON.parse(xhr.responseText) as { error?: string };
      } catch {
        /* non-JSON ignored, status decides */
      }
      if (xhr.status === 201) {
        resolve(body as MediaItem);
        return;
      }
      const err = new Error(body.error || `Upload failed (${xhr.status})`) as Error & { status: number };
      err.status = xhr.status;
      reject(err);
    });
    xhr.addEventListener('error', () => reject(new Error('Network error during upload.')));
    const form = new FormData();
    form.append('photo', file, file.name);
    xhr.send(form);
  });
}

/** Persist a new photo order (must contain exactly the current ids). Returns the reordered list. */
export async function reorderMedia(propertyId: string, order: string[]): Promise<MediaItem[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/${propertyId}/media/reorder`, {
    method: 'PATCH',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify({ order }),
  });
  const body = await jsonOrThrow<{ media?: MediaItem[] }>(res);
  return body.media || [];
}

/** Delete one photo (storage + row, backend-side). */
export async function deleteMedia(propertyId: string, mediaId: string): Promise<void> {
  const res = await fetch(`${apiBase}/api/v1/properties/${propertyId}/media/${mediaId}`, {
    method: 'DELETE',
    credentials: 'include',
  });
  await jsonOrThrow<unknown>(res);
}

// --- Stage-11C: admin API (admin-only, session-authenticated) ---

export interface AdminStats {
  admin_count: number;
  agent_count: number;
  client_count: number;
  deactivated_count: number;
  total_properties: number;
  published_properties: number;
  draft_properties: number;
  archived_properties: number;
  total_leads: number;
  new_leads: number;
  contacted_leads: number;
  qualified_leads: number;
  closed_leads: number;
  leads_24h: number;
  properties_24h: number;
  users_24h: number;
}

export interface AdminUser {
  id: string;
  email: string;
  name: string;
  role: string;
  deactivated: boolean;
  created_at: string;
  updated_at: string;
}

export interface AdminAgent {
  id: string;
  email: string;
  name: string;
  deactivated: boolean;
  active_count: number;
  published_count: number;
  joined_at: string;
}

/** Admin stats (KPI hub). 403 when not admin. */
export async function getAdminStats(): Promise<AdminStats> {
  const res = await fetch(`${apiBase}/api/v1/admin/stats`, { credentials: 'include' });
  if (res.status === 401) throw coded(401, 'Please sign in as an admin.');
  if (res.status === 403) throw coded(403, 'Admin access required.');
  return jsonOrThrow<AdminStats>(res);
}

/** List all users (admin). Client-side search/filter in the page. */
export async function listAdminUsers(limit = 200): Promise<AdminUser[]> {
  const res = await fetch(`${apiBase}/api/v1/admin/users?limit=${limit}`, { credentials: 'include' });
  if (res.status === 401) throw coded(401, 'Please sign in as an admin.');
  if (res.status === 403) throw coded(403, 'Admin access required.');
  const body = await jsonOrThrow<{ users?: AdminUser[] }>(res);
  return body.users || [];
}

/** List agents with property counts (admin). */
export async function listAdminAgents(limit = 200): Promise<AdminAgent[]> {
  const res = await fetch(`${apiBase}/api/v1/agents?limit=${limit}`, { credentials: 'include' });
  if (res.status === 401) throw coded(401, 'Please sign in as an admin.');
  if (res.status === 403) throw coded(403, 'Admin access required.');
  const body = await jsonOrThrow<{ agents?: AdminAgent[] }>(res);
  return body.agents || [];
}

// --- Stage-12C: featured-property curation (admin only) ---

export interface FeatureResult {
  id: string;
  featured: boolean;
}

/** Set the landing-page feature flag on a property (admin). 404 if missing. */
export async function featureProperty(id: string): Promise<FeatureResult> {
  const res = await fetch(`${apiBase}/api/v1/admin/properties/${id}/feature`, {
    method: 'POST',
    credentials: 'include',
  });
  if (res.status === 401) throw coded(401, 'Please sign in as an admin.');
  if (res.status === 403) throw coded(403, 'Admin access required.');
  return jsonOrThrow<FeatureResult>(res);
}

/** Clear the landing-page feature flag on a property (admin). 404 if missing. */
export async function unfeatureProperty(id: string): Promise<FeatureResult> {
  const res = await fetch(`${apiBase}/api/v1/admin/properties/${id}/feature`, {
    method: 'DELETE',
    credentials: 'include',
  });
  if (res.status === 401) throw coded(401, 'Please sign in as an admin.');
  if (res.status === 403) throw coded(403, 'Admin access required.');
  return jsonOrThrow<FeatureResult>(res);
}

/** Public featured-properties list (landing page; fallback-padded server-side). */
export async function getFeaturedProperties(limit = 6): Promise<Property[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/featured?limit=${limit}`);
  const body = await jsonOrThrow<{ properties?: Property[] }>(res);
  return body.properties || [];
}

/** Create a user (admin). */
export async function adminCreateUser(data: { email: string; password: string; name: string; role: string }): Promise<AdminUser> {
  const res = await fetch(`${apiBase}/api/v1/admin/users`, {
    method: 'POST',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify(data),
  });
  return jsonOrThrow<AdminUser>(res);
}

/** Change a user's role (admin). */
export async function adminChangeRole(userId: string, role: string): Promise<AdminUser> {
  const res = await fetch(`${apiBase}/api/v1/admin/users/${userId}/role`, {
    method: 'PATCH',
    credentials: 'include',
    headers: authHeaders(),
    body: JSON.stringify({ role }),
  });
  return jsonOrThrow<AdminUser>(res);
}

/** Deactivate a user (admin). */
export async function adminDeactivateUser(userId: string): Promise<AdminUser> {
  const res = await fetch(`${apiBase}/api/v1/admin/users/${userId}/deactivate`, {
    method: 'POST',
    credentials: 'include',
  });
  return jsonOrThrow<AdminUser>(res);
}

/** Reactivate a user (admin). */
export async function adminReactivateUser(userId: string): Promise<AdminUser> {
  const res = await fetch(`${apiBase}/api/v1/admin/users/${userId}/reactivate`, {
    method: 'POST',
    credentials: 'include',
  });
  return jsonOrThrow<AdminUser>(res);
}

// --- Stage-12A: public agent profiles (no auth required) ---

export interface AgentProfile {
  id: string;
  name: string;
  slug: string;
  bio: string;
  social_links: Record<string, string> | null;
  created_at: string;
  listing_count: number;
}

export interface AgentListing {
  id: string;
  title: string;
  description: string;
  listing_type: string;
  property_type: string;
  price_amount: string;
  price_currency: string;
  bedrooms?: number | null;
  bathrooms?: number | null;
  area_value?: string | null;
  area_unit?: string | null;
  address_line: string;
  city: string;
  region: string;
  country: string;
  cover_thumbnail_url?: string | null;
  created_at: string;
}

export interface AgentListingsResponse {
  properties: AgentListing[];
  total: number;
  limit: number;
  offset: number;
}

/** Public agent profile by slug. */
export async function getAgentProfile(slug: string): Promise<AgentProfile> {
  const res = await fetch(`${apiBase}/api/v1/agents/by-slug/${encodeURIComponent(slug)}`);
  if (res.status === 404) throw coded(404, 'Agent not found.');
  return jsonOrThrow<AgentProfile>(res);
}

/** Public published listings for an agent. */
export async function getAgentListings(agentId: string, limit = 20, offset = 0): Promise<AgentListingsResponse> {
  const res = await fetch(`${apiBase}/api/v1/agents/${agentId}/listings?limit=${limit}&offset=${offset}`);
  if (res.status === 404) throw coded(404, 'Agent not found.');
  return jsonOrThrow<AgentListingsResponse>(res);
}

/** Contact an agent (general contact with optional agent assignment). */
export async function contactAgent(agentId: string, data: { name: string; email: string; phone?: string; message: string }): Promise<void> {
  const res = await fetch(`${apiBase}/api/v1/contact`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...data, agent_id: agentId }),
  });
  await jsonOrThrow<unknown>(res);
}
