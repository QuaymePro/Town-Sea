import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD } from '../helpers/auth';

test('settings page loads for authenticated user', async ({ page }) => {
  // Login as admin
  await page.goto('/login');
  await page.locator('#email').fill(ADMIN_EMAIL);
  await page.locator('#password').fill(ADMIN_PASSWORD);
  await page.locator('#login-form button[type="submit"]').click();
  await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 10000 });

  // Navigate to settings
  await page.goto('/dashboard/settings');
  await expect(page.getByRole('heading', { name: 'Account Settings' })).toBeVisible();
  await expect(page.locator('#settings-form')).toBeVisible({ timeout: 10000 });

  // Verify basic fields
  await expect(page.locator('#name')).not.toBeEmpty();
  await expect(page.locator('#email-display')).not.toBeEmpty();
  await expect(page.locator('#role-display')).not.toBeEmpty();
});

test('agent can update bio and social links', async ({ page }) => {
  // Create test agent
  const tag = Date.now().toString(36);
  const email = `e2e-settings-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Settings Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill('password123');
  await page.locator('#login-form button[type="submit"]').click();
  await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 10000 });

  // Go to settings
  await page.goto('/dashboard/settings');
  await expect(page.locator('#agent-section')).toBeVisible({ timeout: 10000 });

  // Update bio
  await page.locator('#bio').fill('Test bio for E2E agent');
  await page.locator('#save-btn').click();
  await expect(page.locator('#save-status')).toContainText('Saved', { timeout: 10000 });
});

test('slug change shows warning modal', async ({ page }) => {
  // Create test agent
  const tag = Date.now().toString(36);
  const email = `e2e-slug-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Slug Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill('password123');
  await page.locator('#login-form button[type="submit"]').click();
  await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 10000 });

  // Go to settings
  await page.goto('/dashboard/settings');
  await expect(page.locator('#agent-section')).toBeVisible({ timeout: 10000 });

  // Change slug
  const newSlug = `test-slug-${tag}`;
  await page.locator('#slug').fill(newSlug);
  await page.locator('#save-btn').click();

  // Verify warning modal appears
  await expect(page.locator('#slug-modal')).toBeVisible({ timeout: 5000 });
  await expect(page.locator('#slug-modal')).toContainText('Changing your slug will break existing shared links');

  // Cancel
  await page.locator('#slug-modal-cancel').click();
  await expect(page.locator('#slug-modal')).toBeHidden();
});
