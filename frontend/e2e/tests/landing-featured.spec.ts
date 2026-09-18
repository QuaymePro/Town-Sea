import { expect, request as pwRequest, test, type APIRequestContext } from '@playwright/test';
import { ADMIN_EMAIL, ADMIN_PASSWORD, API_BASE } from '../helpers/auth';

// Stage-12C: featured-properties section on the landing page.
// Self-provisioning: the spec features the first published property via the
// admin API, verifies the SSR grid, then restores the original featured set.

let adminCtx: APIRequestContext;

async function featureProperty(id: string): Promise<void> {
  const res = await adminCtx.post(`${API_BASE}/api/v1/admin/properties/${id}/feature`);
  if (![200, 409].includes(res.status())) {
    throw new Error(`feature failed: ${res.status()} ${await res.text()}`);
  }
}

async function unfeatureProperty(id: string): Promise<void> {
  await adminCtx.delete(`${API_BASE}/api/v1/admin/properties/${id}/feature`);
}

async function featuredIds(): Promise<string[]> {
  const res = await adminCtx.get(`${API_BASE}/api/v1/properties/featured?limit=50`);
  const data = (await res.json()) as { properties?: { id: string; featured: boolean }[] };
  return (data.properties || []).filter((p) => p.featured).map((p) => p.id);
}

test.beforeAll(async () => {
  adminCtx = await pwRequest.newContext();
  const login = await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
    data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
  });
  if (login.status() !== 200) throw new Error(`admin login failed: ${login.status()}`);
});

test.afterAll(async () => {
  await adminCtx.dispose();
});

test.describe('landing featured section', () => {
  test('featured property renders server-side with badge', async ({ page }) => {
    // Feature the first published property (the seed always has one).
    const list = await adminCtx.get(`${API_BASE}/api/v1/properties?limit=10`);
    const data = (await list.json()) as { properties?: { id: string; title: string }[] };
    const target = (data.properties || [])[0];
    if (!target) throw new Error('no published properties in DB — run the seed');
    await featureProperty(target.id);

    try {
      const res = await page.goto('/');
      expect(res?.status()).toBe(200);
      await expect(page.getByRole('heading', { name: 'Featured Properties' })).toBeVisible();
      // Server-rendered card linking to the featured property's detail page.
      const card = page.locator(`a[href="/properties/detail?id=${target.id}"]`);
      await expect(card).toBeVisible();
      // Featured badge present (the grid shows real-featured rows with ★).
      await expect(card.locator('text=★ Featured')).toBeVisible();
    } finally {
      await unfeatureProperty(target.id);
    }
  });

  test('grid falls back to recent published when nothing is featured', async ({ page }) => {
    // Unfeature everything, then verify the grid still fills (fallback).
    const before = await featuredIds();
    for (const id of before) await unfeatureProperty(id);

    try {
      await page.goto('/');
      await expect(page.getByRole('heading', { name: 'Featured Properties' })).toBeVisible();
      // Fallback rows render WITHOUT the ★ badge.
      const cards = page.locator('section a[href^="/properties/detail?id="]');
      const count = await cards.count();
      expect(count).toBeGreaterThan(0);
      await expect(page.locator('text=★ Featured')).toHaveCount(0);
    } finally {
      for (const id of before) await featureProperty(id);
    }
  });
});
