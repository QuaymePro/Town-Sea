import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD } from '../helpers/auth';

test('agent directory page loads and shows agents', async ({ page }) => {
  await page.goto('/agents', { waitUntil: 'domcontentloaded' });

  // Verify page loads
  await expect(page.getByRole('heading', { name: 'Our Agents' })).toBeVisible();

  // Verify search form exists
  await expect(page.locator('input[name="q"]')).toBeVisible();
  await expect(page.locator('button[type="submit"]')).toContainText('Search');
});

test('agent directory only shows agents with published listings', async ({ page }) => {
  // Create agent without listings
  const tag = Date.now().toString(36);
  const email = `e2e-nolisting-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E No Listing Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Visit directory
  await page.goto('/agents', { waitUntil: 'domcontentloaded' });

  // The agent without listings should NOT appear in the directory
  // (directory only shows agents with >= 1 published listing)
  await expect(page.locator('text=E2E No Listing Agent')).toBeHidden();
});

test('agent directory search works', async ({ page }) => {
  await page.goto('/agents?q=test', { waitUntil: 'domcontentloaded' });

  // Verify search query is preserved
  await expect(page.locator('input[name="q"]')).toHaveValue('test');
});

test('agent directory pagination works', async ({ page }) => {
  await page.goto('/agents?page=1', { waitUntil: 'domcontentloaded' });

  // Verify page loads
  await expect(page.getByRole('heading', { name: 'Our Agents' })).toBeVisible();
});
