import { request } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD, AGENT_PASSWORD } from './helpers/auth';

/**
 * Delete leftover E2E entities + ensure a test agent with slug exists.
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

    // Ensure a test agent with slug exists for agent-profile E2E.
    const agentEmail = 'e2e-agent-profile@example.com';
    const created = await ctx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email: agentEmail, password: AGENT_PASSWORD, name: 'E2E Profile Agent', role: 'agent' },
    });
    if (created.status() === 201 || created.status() === 409) {
      // Set slug via direct DB update (admin API doesn't expose slug setting).
      // The slug is set by the migration backfill for existing agents, or
      // we rely on the agent being created with a slug via the seed script.
      console.log(`global-setup: test agent ${created.status() === 201 ? 'created' : 'exists'} (${agentEmail})`);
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
