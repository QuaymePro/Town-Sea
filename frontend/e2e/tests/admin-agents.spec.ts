import { test, expect } from '@playwright/test';
import { loginAsAgent, loginAsAdmin, API_BASE } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('agent directory shows cards with counts', async ({ page, request }) => {
  // Create an agent with a published listing so they appear in the directory
  const { email } = await loginAsAgent(page, request, `agents-${stamp}`);

  // Create a published property — directory only shows agents with ≥1 listing
  const propRes = await request.post(`${API_BASE}/api/v1/properties`, {
    data: {
      title: `E2E Agent Property ${stamp}`,
      listing_type: 'sale',
      property_type: 'villa',
      price_amount: 100000,
      price_currency: 'USD',
      status: 'published',
      address_line: '1 E2E Agent Ave',
      city: 'E2E City',
      country: 'E2E Land',
    },
  });
  expect(propRes.status()).toBe(201);
  const prop = await propRes.json();

  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/agents');
  await expect(page.getByRole('heading', { name: 'Agent Directory' })).toBeVisible();
  // At least one agent card rendered
  await expect(page.locator('#grid').locator('.rounded-2xl').first()).toBeVisible({ timeout: 15000 });
  // Card shows the agent name
  await expect(page.locator('#grid')).toContainText(`E2E Agent agents-${stamp}`);

  // Cleanup: delete the property
  await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
});

test('agent directory search filters', async ({ page, request }) => {
  const tag = `search-${Date.now() % 100000}`;
  // Create an agent with a listing for search testing
  const { email } = await loginAsAgent(page, request, tag);

  const propRes = await request.post(`${API_BASE}/api/v1/properties`, {
    data: {
      title: `E2E Search Property ${tag}`,
      listing_type: 'sale',
      property_type: 'apartment',
      price_amount: 200000,
      price_currency: 'USD',
      status: 'published',
      address_line: '2 E2E Search Blvd',
      city: 'E2E City',
      country: 'E2E Land',
    },
  });
  expect(propRes.status()).toBe(201);
  const prop = await propRes.json();

  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/agents');
  await expect(page.locator('#grid')).toBeVisible({ timeout: 15000 });
  // Search filters — search for the agent name
  await page.locator('#d-q').fill(`E2E Agent ${tag}`);
  await page.waitForTimeout(500);
  const count = await page.locator('#grid .rounded-2xl').count();
  expect(count).toBeGreaterThanOrEqual(1);
  // Clear search
  await page.locator('#d-q').fill('');
  await page.waitForTimeout(500);

  // Cleanup
  await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
});
