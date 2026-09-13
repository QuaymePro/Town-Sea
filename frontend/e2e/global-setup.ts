import { request } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD } from './helpers/auth';

/**
 * Delete leftover E2E entities before each run so the dev DB stays clean.
 * Runs once before the entire suite (Playwright globalSetup).
 */
export default async function globalSetup() {
  const ctx = await request.newContext();
  try {
    // Login as admin (the only account with delete privileges).
    const loginRes = await ctx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    if (loginRes.status() !== 200) {
      console.warn(`global-setup: admin login failed (${loginRes.status()}); skipping cleanup`);
      return;
    }

    // Admin can see ALL properties (not just their own).
    const list = await ctx.get(`${API_BASE}/api/v1/properties?limit=500`);
    if (list.status() !== 200) {
      console.warn(`global-setup: properties list failed (${list.status()}); skipping cleanup`);
      return;
    }
    const { properties } = await list.json();
    let deleted = 0;
    for (const p of properties ?? []) {
      if (p.title?.startsWith('E2E ')) {
        const del = await ctx.delete(`${API_BASE}/api/v1/properties/${p.id}`);
        if (del.status() === 200) deleted++;
      }
    }
    if (deleted > 0) {
      console.log(`global-setup: cleaned ${deleted} leftover E2E properties`);
    }
  } finally {
    await ctx.dispose();
  }
}
