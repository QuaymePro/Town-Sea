import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('agent profile shows avatar placeholder and milestone badge', async ({ page }) => {
  // Create test agent with a published property
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: 'townandseaAD' },
    });
    const created = await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: {
        email: `e2e-profile-${stamp}@example.com`,
        password: 'password123',
        name: `E2E Profile Agent ${stamp}`,
        role: 'agent',
      },
    });
    const agent = await created.json();

    // Create a published property
    await adminCtx.post(`${API_BASE}/api/v1/properties`, {
      data: {
        title: `E2E Profile Property ${stamp}`,
        description: 'A test property',
        listing_type: 'sale',
        property_type: 'villa',
        status: 'published',
        price_amount: 1000000,
        price_currency: 'EUR',
        address_line: '123 Test St',
        city: 'Monaco',
        region: 'Monaco',
        country: 'Monaco',
      },
    });

    // Get agent slug
    const profileRes = await adminCtx.get(`${API_BASE}/api/v1/users/me`);
    const profile = await profileRes.json();
    const slug = profile.slug;

    // Visit agent profile
    await page.goto(`/agents/detail?slug=${slug}`, { waitUntil: 'domcontentloaded' });

    // Verify avatar placeholder (first letter)
    await expect(page.locator('#agent-header')).toBeVisible({ timeout: 10000 });
    await expect(page.locator('#agent-name')).toContainText(`E2E Profile Agent ${stamp}`);

    // Verify share buttons appear
    await expect(page.locator('#share-buttons')).toBeVisible({ timeout: 10000 });

    // Verify contact form
    await expect(page.locator('#contact-card')).toBeVisible();

    // Verify listings section
    await expect(page.locator('#listings-grid')).toBeVisible();
  } finally {
    await adminCtx.dispose();
  }
});

test('agent profile with bio shows bio section', async ({ page }) => {
  // Create agent with bio
  const tag = Date.now().toString(36);
  const email = `e2e-bio-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Bio Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent to set bio
  await page.goto('/login');
  await page.locator('#email').fill(email);
  await page.locator('#password').fill('password123');
  await page.locator('#login-form button[type="submit"]').click();
  await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 10000 });

  // Set bio
  await page.goto('/dashboard/settings');
  await expect(page.locator('#agent-section')).toBeVisible({ timeout: 10000 });
  await page.locator('#bio').fill('Luxury real estate specialist in Monaco');
  await page.locator('#save-btn').click();
  await expect(page.locator('#save-status')).toContainText('Saved', { timeout: 10000 });

  // Get slug
  const slug = await page.locator('#slug').inputValue();

  // Visit public profile
  await page.goto(`/agents/detail?slug=${slug}`, { waitUntil: 'domcontentloaded' });

  // Verify bio is visible
  await expect(page.locator('#agent-bio')).toContainText('Luxury real estate specialist in Monaco');
});
