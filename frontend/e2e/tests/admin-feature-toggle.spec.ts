import { expect, request as pwRequest, test, type APIRequestContext } from '@playwright/test';
import { ADMIN_EMAIL, ADMIN_PASSWORD, API_BASE, loginAsAdmin } from '../helpers/auth';

// Stage-12C: admin featured toggle on /dashboard/admin/properties.
// Toggling on → property appears on the landing grid with the ★ badge;
// toggling off → badge disappears from the landing grid.

let api: APIRequestContext;

test.beforeAll(async () => {
  api = await pwRequest.newContext();
  const login = await api.post(`${API_BASE}/api/v1/auth/login`, {
    data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
  });
  if (login.status() !== 200) throw new Error(`admin login failed: ${login.status()}`);
});

test.afterAll(async () => {
  await api.dispose();
});

async function pickPublishedProperty(): Promise<{ id: string; title: string }> {
  const list = await api.get(`${API_BASE}/api/v1/properties?limit=10`);
  const data = (await list.json()) as { properties?: { id: string; title: string }[] };
  const p = (data.properties || [])[0];
  if (!p) throw new Error('no published properties — run the seed');
  return p;
}

test('admin feature toggle drives the landing grid', async ({ page }) => {
  const target = await pickPublishedProperty();
  // Clean slate: ensure the property is NOT featured to start.
  await api.delete(`${API_BASE}/api/v1/admin/properties/${target.id}/feature`);

  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/properties');
  await expect(page.getByText('Property Oversight')).toBeVisible();

  const row = page.locator('tr', { hasText: target.title });
  const btn = row.locator('[data-feature]');
  // Exact match: toContainText('Feature') would also match '★ Featured'.
  await expect(btn).toHaveText('Feature');

  // Toggle ON.
  await btn.click();
  await expect(page.locator('#toast')).toContainText('featured on the landing page');
  await expect(btn).toHaveText('★ Featured');

  // Landing shows the property as featured (SSR).
  await page.goto('/');
  const card = page.locator(`a[href="/properties/detail?id=${target.id}"]`);
  await expect(card).toBeVisible();
  await expect(card.locator('text=★ Featured')).toBeVisible();

  // Toggle OFF from the admin table.
  await page.goto('/dashboard/admin/properties');
  const row2 = page.locator('tr', { hasText: target.title });
  await row2.locator('[data-feature]').click();
  await expect(page.locator('#toast')).toContainText('removed from featured');
  await expect(row2.locator('[data-feature]')).toHaveText('Feature');

  // Landing still renders the property via fallback, but WITHOUT the badge.
  await page.goto('/');
  const card2 = page.locator(`a[href="/properties/detail?id=${target.id}"]`);
  await expect(card2).toBeVisible();
  await expect(card2.locator('text=★ Featured')).toHaveCount(0);
});
