// Leaflet map helpers. Leaflet is an npm dependency bundled by Vite; tiles
// come from OpenStreetMap at runtime (network required for tiles only).
// Pins use circleMarker (no image assets → no bundler icon-URL issues).
import L from 'leaflet';
import 'leaflet/dist/leaflet.css';

export interface Pin {
  id: string;
  lat: number;
  lng: number;
  title: string;
  price: string;
  href: string;
}

const TILE_URL = 'https://tile.openstreetmap.org/{z}/{x}/{y}.png';
const TILE_ATTR = '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors';

export interface SearchMap {
  map: L.Map;
  setPins(pins: Pin[], radius?: { lat: number; lng: number; km: number } | null): void;
  destroy(): void;
}

/** Create a map in el. Returns controller; safe to call once per element. */
export function createMap(el: HTMLElement): SearchMap {
  const map = L.map(el, { scrollWheelZoom: false }).setView([43.739, 7.427], 12);
  map.on('focus', () => map.scrollWheelZoom.enable());
  map.on('blur', () => map.scrollWheelZoom.disable());
  L.tileLayer(TILE_URL, { attribution: TILE_ATTR, maxZoom: 19 }).addTo(map);

  const layer = L.layerGroup().addTo(map);

  function setPins(pins: Pin[], radius: { lat: number; lng: number; km: number } | null = null) {
    layer.clearLayers();
    // Radius circle first (under pins).
    if (radius && radius.km > 0) {
      L.circle([radius.lat, radius.lng], {
        radius: radius.km * 1000,
        color: '#92400e',
        weight: 1,
        fillOpacity: 0.05,
      }).addTo(layer);
    }
    const pts: Array<[number, number]> = [];
    for (const p of pins) {
      if (!Number.isFinite(p.lat) || !Number.isFinite(p.lng)) continue;
      pts.push([p.lat, p.lng]);
      L.circleMarker([p.lat, p.lng], {
        radius: 8,
        color: '#fff',
        weight: 2,
        fillColor: '#b45309',
        fillOpacity: 1,
      })
        .addTo(layer)
        .bindPopup(`<strong>${escapeAttr(p.title)}</strong><br/>${escapeAttr(p.price)}<br/><a href="${escapeAttr(p.href)}">View →</a>`);
    }
    if (radius && Number.isFinite(radius.lat) && Number.isFinite(radius.lng)) {
      map.setView([radius.lat, radius.lng], zoomForRadius(radius.km));
    } else if (pts.length) {
      map.fitBounds(L.latLngBounds(pts).pad(0.2));
    }
  }

  return { map, setPins, destroy: () => map.remove() };
}

/** Single-pin map for the detail page. */
export function createDetailMap(el: HTMLElement, lat: number, lng: number, title: string): void {
  const map = L.map(el, { scrollWheelZoom: false }).setView([lat, lng], 14);
  map.on('focus', () => map.scrollWheelZoom.enable());
  map.on('blur', () => map.scrollWheelZoom.disable());
  L.tileLayer(TILE_URL, { attribution: TILE_ATTR, maxZoom: 19 }).addTo(map);
  L.circleMarker([lat, lng], {
    radius: 9,
    color: '#fff',
    weight: 2,
    fillColor: '#b45309',
    fillOpacity: 1,
  })
    .addTo(map)
    .bindPopup(`<strong>${escapeAttr(title)}</strong>`)
    .openPopup();
}

function zoomForRadius(km: number): number {
  if (km <= 1) return 14;
  if (km <= 5) return 12;
  if (km <= 20) return 10;
  if (km <= 100) return 8;
  return 6;
}

/** Click/drag pin state for the picker (module-level so setPoint and handlers share it). */
export interface PickerMap {
  /** Move the pin (or clear it with nulls). Pans to the point when set. */
  setPoint(lat: number | null, lng: number | null): void;
  destroy(): void;
}

/**
 * Coordinate picker map (Stage-11A). Click sets the pin; the pin drags;
 * both fire onChange. Uses a divIcon dot — no image assets, so the
 * Stage-09 bundler icon problem does not apply. Tap-to-set works on
 * mobile via Leaflet's tap handling.
 */
export function createPickerMap(
  el: HTMLElement,
  opts: { lat: number | null; lng: number | null; onChange: (lat: number, lng: number) => void },
): PickerMap {
  const hasPoint = opts.lat !== null && opts.lng !== null;
  const map = L.map(el).setView(hasPoint ? [opts.lat!, opts.lng!] : [43.739, 7.427], hasPoint ? 14 : 12);
  L.tileLayer(TILE_URL, { attribution: TILE_ATTR, maxZoom: 19 }).addTo(map);

  const dot = L.divIcon({ className: 'picker-dot-wrap', html: '<div class="picker-dot"></div>', iconSize: [20, 20], iconAnchor: [10, 10] });
  let marker: L.Marker | null = null;

  function place(lat: number, lng: number, pan: boolean) {
    if (!marker) {
      marker = L.marker([lat, lng], { draggable: true, icon: dot }).addTo(map);
      marker.on('dragend', () => {
        const p = marker!.getLatLng();
        opts.onChange(round6(p.lat), round6(p.lng));
      });
    } else {
      marker.setLatLng([lat, lng]);
    }
    if (pan) map.setView([lat, lng], Math.max(map.getZoom(), 13));
  }

  if (hasPoint) place(opts.lat!, opts.lng!, false);

  map.on('click', (e: L.LeafletMouseEvent) => {
    const lat = round6(e.latlng.lat);
    const lng = round6(e.latlng.lng);
    place(lat, lng, false);
    opts.onChange(lat, lng);
  });

  return {
    setPoint(lat: number | null, lng: number | null) {
      if (lat === null || lng === null) {
        if (marker) {
          map.removeLayer(marker);
          marker = null;
        }
        return;
      }
      place(lat, lng, true);
    },
    destroy: () => map.remove(),
  };
}

function round6(n: number): number {
  return Math.round(n * 1e6) / 1e6;
}

function escapeAttr(s: string): string {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));
}
