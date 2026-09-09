// Shared API client for Town&Sea pages. Vanilla fetch against the Go backend.
// Endpoint shapes mirror the Stage-02/03/05 handlers; no backend change needed.

export const apiBase: string =
  (import.meta as any).env?.PUBLIC_API_URL || 'http://localhost:8080';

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

async function jsonOrThrow(res: Response): Promise<any> {
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error || `Request failed (${res.status})`);
  return body;
}

/** Public property search. Params map 1:1 to the backend query parser. */
export async function searchProperties(params: URLSearchParams): Promise<SearchResponse> {
  const res = await fetch(`${apiBase}/api/v1/properties/search?${params.toString()}`);
  const body = await jsonOrThrow(res);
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
  if (res.status === 404) throw new Error('Property not found.');
  if (res.status === 401) throw new Error('This listing is not public — please sign in as its agent.');
  if (res.status === 403) throw new Error('You do not have access to this listing.');
  return jsonOrThrow(res);
}

/** Agent's own properties, any status. 401 when signed out. */
export async function getMine(): Promise<Property[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/mine`, { credentials: 'include' });
  if (res.status === 401) throw new Error('Please sign in as an agent to view your dashboard.');
  const body = await jsonOrThrow(res);
  return body.properties || [];
}

/** Media list for a property (visibility enforced backend-side). */
export async function getMedia(propertyId: string): Promise<MediaItem[]> {
  const res = await fetch(`${apiBase}/api/v1/properties/${propertyId}/media`, { credentials: 'include' });
  if (!res.ok) return [];
  const body = await res.json().catch(() => ({}));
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
    const body = await res.json();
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
  await jsonOrThrow(res);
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
  return jsonOrThrow(res);
}

/** Own saved searches with live new-match counts. 401 when signed out. */
export async function listSavedSearches(): Promise<SavedSearch[]> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches`, { credentials: 'include' });
  if (res.status === 401) throw new Error('Please sign in to view your saved searches.');
  const body = await jsonOrThrow(res);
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
  return jsonOrThrow(res);
}

/** Delete an own saved search. */
export async function deleteSavedSearch(id: string): Promise<void> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches/${id}`, {
    method: 'DELETE',
    credentials: 'include',
  });
  if (res.status === 401) throw new Error('Please sign in to manage saved searches.');
  if (res.status === 404) throw new Error('Saved search not found.');
  await jsonOrThrow(res);
}

/** Matches listed since the last alert (dashboard badge source). */
export async function getSavedMatches(id: string, limit = 10): Promise<SavedMatches> {
  const res = await fetch(`${apiBase}/api/v1/saved-searches/${id}/matches?limit=${limit}`, {
    credentials: 'include',
  });
  if (res.status === 401) throw new Error('Please sign in to view matches.');
  if (res.status === 404) throw new Error('Saved search not found.');
  const body = await jsonOrThrow(res);
  return { matches: body.matches || [], count: body.count ?? 0 };
}
