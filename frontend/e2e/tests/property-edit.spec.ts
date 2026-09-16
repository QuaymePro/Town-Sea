import { test, expect } from '@playwright/test';
import * as fs from 'node:fs';
import * as os from 'node:os';
import * as path from 'node:path';
import { loginAsAgent, API_BASE } from '../helpers/auth';

// Stage-11A flows. Creates its own listing; deletes it at the end.
// 1x1 PNG fixture is generated at runtime (valid PNG magic bytes, decodes
// cleanly, backend upscales the 600px thumbnail from it).
const PIXEL_PNG_BASE64 =
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==';

const basePayload = {
  listing_type: 'sale',
  property_type: 'villa',
  price_amount: 500000,
  price_currency: 'USD',
  status: 'draft',
  address_line: '1 E2E Edit Way',
  city: 'E2E Edit City',
  country: 'E2E Land',
};

test('edit title persists and status modal works', async ({ page, request }) => {
  await loginAsAgent(page, request, `edit-${Date.now() % 100000}`);

  const created = await request.post(`${API_BASE}/api/v1/properties`, {
    data: { ...basePayload, title: 'E2E Edit Me' },
  });
  expect(created.status()).toBe(201);
  const prop = await created.json();

  // Dashboard → Edit.
  await page.goto('/dashboard/properties');
  await expect(page.getByRole('heading', { name: 'My properties' })).toBeVisible();
  await page.locator(`a[href="/dashboard/properties/edit?id=${prop.id}"]`).click();
  await expect(page).toHaveURL(/\/dashboard\/properties\/edit\?id=/);
  await expect(page.locator('#pf-title')).toHaveValue('E2E Edit Me');

  // Change title → save → toast → reload persists.
  const newTitle = `E2E Edited ${Date.now() % 100000}`;
  await page.locator('#pf-title').fill(newTitle);
  await page.locator('#save').click();
  await expect(page.locator('#toast')).toContainText('Changes saved.');
  await page.reload();
  await expect(page.locator('#pf-title')).toHaveValue(newTitle);

  // Status modal on the dashboard.
  await page.goto('/dashboard/properties');
  await page.locator(`button[data-status-for="${prop.id}"]`).click();
  await expect(page.locator('#st-modal')).toBeVisible();
  await page.locator('input[name="st"][value="published"]').check();
  await page.locator('#st-confirm').click();
  await expect(page.locator(`button[data-status-for="${prop.id}"]`)).toContainText('published');

  // Cleanup.
  const del = await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  expect(del.status()).toBe(200);
});

test('photo upload appears when storage is configured', async ({ page, request }) => {
  test.skip(!process.env.STORAGE_BUCKET, 'Requires STORAGE_BUCKET — media storage not configured');

  await loginAsAgent(page, request, `photo-${Date.now() % 100000}`);

  const created = await request.post(`${API_BASE}/api/v1/properties`, {
    data: { ...basePayload, title: 'E2E Photo Test', status: 'published' },
  });
  expect(created.status()).toBe(201);
  const prop = await created.json();

  // Navigate to edit page
  await page.goto(`/dashboard/properties/edit?id=${prop.id}`);

  // Photo upload via the file picker
  const pngPath = path.join(os.tmpdir(), `e2e-pixel-${Date.now()}.png`);
  fs.writeFileSync(pngPath, Buffer.from(PIXEL_PNG_BASE64, 'base64'));
  await page.locator('#media-files').setInputFiles(pngPath);
  await page.waitForFunction(
    () => document.querySelectorAll('#media-grid [data-mid]').length > 0,
    { timeout: 60000 },
  );
  await expect(page.locator('#media-grid [data-mid]')).toHaveCount(1);
  fs.unlinkSync(pngPath);

  // Cleanup
  await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
});
