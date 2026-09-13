import { test, expect } from '@playwright/test';
import { loginAsAgent, API_BASE } from '../helpers/auth';

// Stage-09 search flow. Self-sufficient: creates its own published
// listing with a unique city, so it never depends on seed data
// (only the admin account must exist for agent provisioning).
const CITY = `E2E City ${Date.now() % 100000}`;

// Playwright 1.63 removed the `beforeEach(inner, { timeout })` overload:
// hook timeouts are now set with test.setTimeout() inside the hook (the
// timeout is shared with the test timeout, which covers provisioning).
test.beforeEach(async ({ page, request }) => {
  const { email } = await loginAsAgent(page, request, `search-${Date.now() % 100000}`);
  void email;
});

test('search loads, filters update results + URL, detail opens', async ({ page, request }) => {
  // Create + publish a uniquely-findable listing via API (setup only).
  const created = await request.post(`${API_BASE}/api/v1/properties`, {
    data: {
      title: `E2E Search Villa ${CITY}`,
      listing_type: 'sale',
      property_type: 'villa',
      price_amount: 750000,
      price_currency: 'USD',
      status: 'draft',
      address_line: '1 E2E Way',
      city: CITY,
      country: 'E2E Land',
    },
  });
  expect(created.status()).toBe(201);
  const prop = await created.json();
  const published = await request.put(`${API_BASE}/api/v1/properties/${prop.id}`, {
    data: {
      title: `E2E Search Villa ${CITY}`,
      listing_type: 'sale',
      property_type: 'villa',
      price_amount: 750000,
      price_currency: 'USD',
      status: 'published',
      address_line: '1 E2E Way',
      city: CITY,
      country: 'E2E Land',
    },
  });
  expect(published.status()).toBe(200);

  // Load search; results render.
  await page.goto('/properties');
  await expect(page.getByRole('heading', { name: 'Find your property' })).toBeVisible();
  await expect(page.locator('#list a[href^="/properties/detail"]').first()).toBeVisible({ timeout: 15000 });

  // Filter by the unique city: URL changes, our listing shows.
  // (URLSearchParams encodes spaces as +, not %20.)
  await page.locator('#f-city').fill(CITY);
  await page.getByRole('button', { name: 'Search', exact: true }).click();
  const cityPattern = new RegExp(`city=${encodeURIComponent(CITY).replace(/%20/g, '(\\+|%20)')}`);
  await expect(page).toHaveURL(cityPattern);
  await expect(page.locator('#list')).toContainText(`E2E Search Villa ${CITY}`);

  // Open detail.
  await page.locator('#list a[href^="/properties/detail"]').first().click();
  await expect(page).toHaveURL(/\/properties\/detail\?id=/);
  await expect(page.locator('#detail h1')).toContainText(`E2E Search Villa ${CITY}`);

  // Cleanup (property delete cascades test inquiries).
  const del = await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  expect(del.status()).toBe(200);
});
