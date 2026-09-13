import { test, expect } from '@playwright/test';
import { loginAsAgent, loginAsAdmin, API_BASE } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('admin properties page lists all properties with agent filter', async ({ page, request }) => {
  const { email } = await loginAsAgent(page, request, `admin-prop-${stamp}`);
  void email;

  // Create a property as the agent
  const created = await request.post(`${API_BASE}/api/v1/properties`, {
    data: {
      title: `E2E Admin Prop ${stamp}`,
      listing_type: 'sale',
      property_type: 'villa',
      price_amount: 600000,
      price_currency: 'USD',
      status: 'published',
      address_line: '1 Admin Test Rd',
      city: 'Monaco',
      country: 'Monaco',
    },
  });
  expect(created.status()).toBe(201);
  const prop = await created.json();

  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/properties');
  await expect(page.getByRole('heading', { name: 'Property Oversight' })).toBeVisible();
  await expect(page.locator('#list')).toContainText(`E2E Admin Prop ${stamp}`, { timeout: 15000 });

  // Filter by status
  await page.locator('#d-status').selectOption('published');
  await page.waitForTimeout(500);
  await expect(page.locator('#list')).toContainText(`E2E Admin Prop ${stamp}`);

  // Cleanup
  await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
});
