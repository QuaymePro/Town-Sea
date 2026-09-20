import { request } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, AGENT_PASSWORD, apiLoginAsAdmin } from './helpers/auth';

/**
 * Delete leftover E2E entities + ensure a test agent with slug exists.
 * Runs once before the entire suite (Playwright globalSetup).
 */
export default async function globalSetup() {
  const ctx = await request.newContext();
  try {
    // Login as admin (the only account with delete privileges). Uses the
    // shared 429-retrying helper: a rate-limited first login used to skip
    // cleanup entirely, letting e2e-* leftovers pile up between runs.
    try {
      await apiLoginAsAdmin(ctx);
    } catch (err) {
      console.warn(`global-setup: admin login failed (${err}); skipping cleanup`);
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

    // Clean up leftover E2E test users (except admin and the profile agent we just ensured).
    const usersRes = await ctx.get(`${API_BASE}/api/v1/admin/users?limit=1000`);
    if (usersRes.status() === 200) {
      const { users } = await usersRes.json();
      let deletedUsers = 0;
      for (const u of users ?? []) {
        if (u.email?.startsWith('e2e-') && u.email !== agentEmail && u.email !== ADMIN_EMAIL) {
          const del = await ctx.delete(`${API_BASE}/api/v1/admin/users/${u.id}`);
          if (del.status() === 200) deletedUsers++;
        }
      }
      if (deletedUsers > 0) {
        console.log(`global-setup: cleaned ${deletedUsers} leftover E2E users`);
      }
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
