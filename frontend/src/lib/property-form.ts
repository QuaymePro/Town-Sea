// Shared property form logic (Stage-11A). Used by both
// /dashboard/properties/new and /dashboard/properties/edit so the two pages
// can never drift apart. Element IDs below MUST match both pages.
import type { Property, PropertyInput } from './api';

export const LISTING_TYPES = ['sale', 'rent'] as const;
export const PROPERTY_TYPES = ['apartment', 'house', 'villa', 'penthouse', 'land', 'commercial'] as const;
export const STATUSES = ['draft', 'published', 'archived'] as const;
export const CURRENCIES = ['USD', 'EUR', 'GBP', 'NGN'] as const;
export const AREA_UNITS = ['sqm', 'sqft'] as const;

/** Datalist suggestions for the features editor (free-form keys still allowed). */
export const KNOWN_FEATURE_KEYS = [
  'has_pool',
  'has_garden',
  'has_garage',
  'has_balcony',
  'furnished',
  'sea_view',
  'parking_spots',
  'floor',
  'year_built',
  'heating',
] as const;

export interface FormError {
  field: string;
  message: string;
}

const $ = (id: string): HTMLInputElement =>
  document.getElementById(id) as HTMLInputElement;
const sel = (id: string): HTMLSelectElement =>
  document.getElementById(id) as unknown as HTMLSelectElement;
const areaEl = (id: string): HTMLTextAreaElement =>
  document.getElementById(id) as HTMLTextAreaElement;

const text = (id: string): string => $(id).value.trim();
const numOrNull = (id: string): number | null => {
  const v = $(id).value.trim();
  if (!v) return null;
  const n = Number(v);
  return Number.isFinite(n) ? n : NaN;
};

/** Fill every field from a loaded property (edit page). */
export function fillForm(p: Property): void {
  $('pf-title').value = p.title ?? '';
  areaEl('pf-description').value = p.description ?? '';
  sel('pf-listing').value = p.listing_type ?? 'sale';
  sel('pf-ptype').value = p.property_type ?? 'apartment';
  sel('pf-status').value = p.status ?? 'draft';
  $('pf-price').value = p.price_amount ?? '';
  sel('pf-currency').value = p.price_currency ?? 'USD';
  $('pf-bedrooms').value = p.bedrooms != null ? String(p.bedrooms) : '';
  $('pf-bathrooms').value = p.bathrooms != null ? String(p.bathrooms) : '';
  $('pf-area').value = p.area_value ?? '';
  sel('pf-area-unit').value = p.area_unit ?? '';
  $('pf-address').value = p.address_line ?? '';
  $('pf-city').value = p.city ?? '';
  $('pf-region').value = p.region ?? '';
  $('pf-country').value = p.country ?? '';
  $('pf-postal').value = p.postal_code ?? '';
  $('pf-lat').value = p.latitude != null ? String(p.latitude) : '';
  $('pf-lng').value = p.longitude != null ? String(p.longitude) : '';
}

/** Read + validate the form. Mirrors backend validateCreate messages so inline errors match the API. */
export function readForm(): { input: PropertyInput; errors: FormError[] } {
  const errors: FormError[] = [];
  const listing = sel('pf-listing').value;
  const ptype = sel('pf-ptype').value;
  const status = sel('pf-status').value;
  const currency = sel('pf-currency').value.trim().toUpperCase();
  const price = numOrNull('pf-price');
  const bedrooms = numOrNull('pf-bedrooms');
  const bathrooms = numOrNull('pf-bathrooms');
  const area = numOrNull('pf-area');
  const areaUnit = sel('pf-area-unit').value;
  const lat = numOrNull('pf-lat');
  const lng = numOrNull('pf-lng');

  const title = text('pf-title');
  if (!title) errors.push({ field: 'pf-title', message: 'title is required' });
  if (!(LISTING_TYPES as readonly string[]).includes(listing)) {
    errors.push({ field: 'pf-listing', message: 'listing_type must be one of: sale, rent' });
  }
  if (!(PROPERTY_TYPES as readonly string[]).includes(ptype)) {
    errors.push({
      field: 'pf-ptype',
      message: 'property_type must be one of: apartment, house, villa, penthouse, land, commercial',
    });
  }
  if (price === null || Number.isNaN(price) || price <= 0) {
    errors.push({ field: 'pf-price', message: 'price_amount must be greater than 0' });
  }
  if (currency.length !== 3) {
    errors.push({ field: 'pf-currency', message: 'price_currency must be a 3-letter ISO 4217 code' });
  }
  if (!(STATUSES as readonly string[]).includes(status)) {
    errors.push({ field: 'pf-status', message: 'status must be one of: draft, published, archived' });
  }
  if (bedrooms !== null && (Number.isNaN(bedrooms) || !Number.isInteger(bedrooms) || bedrooms < 0)) {
    errors.push({ field: 'pf-bedrooms', message: 'bedrooms must be an integer >= 0' });
  }
  if (bathrooms !== null && (Number.isNaN(bathrooms) || !Number.isInteger(bathrooms) || bathrooms < 0)) {
    errors.push({ field: 'pf-bathrooms', message: 'bathrooms must be an integer >= 0' });
  }
  if (area !== null && (Number.isNaN(area) || area <= 0)) {
    errors.push({ field: 'pf-area', message: 'area_value must be greater than 0' });
  }
  if (areaUnit && !(AREA_UNITS as readonly string[]).includes(areaUnit)) {
    errors.push({ field: 'pf-area-unit', message: 'area_unit must be one of: sqm, sqft' });
  }
  const address = text('pf-address');
  if (!address) errors.push({ field: 'pf-address', message: 'address_line is required' });
  const city = text('pf-city');
  if (!city) errors.push({ field: 'pf-city', message: 'city is required' });
  const country = text('pf-country');
  if (!country) errors.push({ field: 'pf-country', message: 'country is required' });
  if (lat !== null || lng !== null) {
    // Both-or-neither: radius search needs the pair; a lone coordinate is a typo, not data.
    if (lat === null || lng === null) {
      errors.push({ field: 'pf-lat', message: 'latitude and longitude must be set together (or both cleared)' });
    } else {
      if (Number.isNaN(lat) || lat < -90 || lat > 90) {
        errors.push({ field: 'pf-lat', message: 'latitude must be between -90 and 90' });
      }
      if (Number.isNaN(lng) || lng < -180 || lng > 180) {
        errors.push({ field: 'pf-lng', message: 'longitude must be between -180 and 180' });
      }
    }
  }

  const input: PropertyInput = {
    title,
    description: areaEl('pf-description').value.trim(),
    listing_type: listing,
    property_type: ptype,
    status,
    price_amount: price ?? 0,
    price_currency: currency,
    bedrooms,
    bathrooms,
    area_value: area,
    area_unit: areaUnit || null,
    address_line: address,
    city,
    region: text('pf-region'),
    country,
    postal_code: text('pf-postal'),
    latitude: lat,
    longitude: lng,
  };
  return { input, errors };
}

export interface FeatureRow {
  key: string;
  value: string;
}

/** DB JSONB → editor rows (booleans/numbers stringified for the text inputs). */
export function featuresToRows(features: Record<string, unknown>): FeatureRow[] {
  return Object.entries(features || {}).map(([key, v]) => ({
    key,
    value: v === null || v === undefined ? '' : String(v),
  }));
}

/** Auto-detect value types on save: booleans, then numbers, else strings. Documented choice: no type dropdown — less UI, round-trips cleanly. */
export function detectValue(raw: string): unknown {
  const v = raw.trim();
  if (/^(true|false)$/i.test(v)) return v.toLowerCase() === 'true';
  if (/^-?\d+(\.\d+)?$/.test(v)) return Number(v);
  return raw;
}

/** Editor rows → JSONB object. Blank keys dropped; duplicate keys last-wins. */
export function rowsToFeatures(rows: FeatureRow[]): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const r of rows) {
    const k = r.key.trim();
    if (!k) continue;
    out[k] = detectValue(r.value);
  }
  return out;
}

/** Build one feature-editor row element (shared by new + edit pages). */
export function createFeatureRow(row: FeatureRow, onRemove: (el: HTMLElement) => void): HTMLElement {
  const el = document.createElement('div');
  el.className = 'flex gap-2';
  el.innerHTML = `
    <input list="pf-feature-keys" maxlength="60" placeholder="key (e.g. has_pool)" value=""
      class="f-key min-w-0 flex-1 rounded-lg border border-neutral-300 px-3 py-2 text-sm" />
    <input maxlength="200" placeholder="value" value=""
      class="f-val min-w-0 flex-1 rounded-lg border border-neutral-300 px-3 py-2 text-sm" />
    <button type="button" class="f-del shrink-0 rounded-lg border border-neutral-300 px-3 py-2 text-sm text-neutral-500 hover:bg-neutral-50" title="Remove feature">✕</button>`;
  (el.querySelector('.f-key') as HTMLInputElement).value = row.key;
  (el.querySelector('.f-val') as HTMLInputElement).value = row.value;
  (el.querySelector('.f-del') as HTMLButtonElement).addEventListener('click', () => onRemove(el));
  return el;
}

/** Read current feature rows from a container. */
export function readFeatureRows(container: HTMLElement): FeatureRow[] {
  const rows: FeatureRow[] = [];
  container.querySelectorAll(':scope > div').forEach((d) => {
    rows.push({
      key: (d.querySelector('.f-key') as HTMLInputElement)?.value ?? '',
      value: (d.querySelector('.f-val') as HTMLInputElement)?.value ?? '',
    });
  });
  return rows;
}

/** Mark shared dirty state on any user edit. Pages reset `state.dirty = false` after save/load. */
export function watchDirty(form: HTMLFormElement, state: { dirty: boolean }, onDirty: () => void): void {
  const mark = () => {
    if (!state.dirty) {
      state.dirty = true;
      onDirty();
    }
  };
  form.addEventListener('input', mark);
  form.addEventListener('change', mark);
}
