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

function escapeAttr(s: string): string {
  return String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]!));
}
