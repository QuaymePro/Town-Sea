import { test, expect } from '@playwright/test';
import { loginAs, loginAsAgent, loginAsAdmin } from '../helpers/auth';
import { provisionRole } from '../helpers/provision';

// Stage-14A: cross-role route guards. A signed-in user hitting a
// role-gated URL they can't use gets the 404 experience (redirect to
// /404) — consistent with unknown routes. Anonymous users keep the
// sign-in prompt (pre-existing behavior, deliberately unchanged here).

const ADMIN_URL = '/dashboard/admin/users';

test.describe('cross-role 404 guards', () => {
  test('unknown routes render the branded 404', async ({ page }) => {
    // Unknown routes serve the 404 page content AT the original URL
    // (Astro does not redirect) with a 404 status.
    const resp = await page.goto('/definitely-not-a-real-route');
    expect(resp?.status()).toBe(404);
    await expect(page.getByText(/page isn.t available/)).toBeVisible();
  });

  test('client hitting /dashboard/admin/users gets 404', async ({ page }) => {
    const { email, password } = await provisionRole(`guard-${Date.now() % 100000}`, 'client');
    await loginAs(page, email, password);
    await page.goto(ADMIN_URL);
    await expect(page).toHaveURL(/\/404/);
    await expect(page.getByText(/page isn.t available/)).toBeVisible();
  });

  test('agent hitting /dashboard/admin/users gets 404', async ({ page, request }) => {
    await loginAsAgent(page, request, `guard-${Date.now() % 100000}`);
    await page.goto(ADMIN_URL);
    await expect(page).toHaveURL(/\/404/);
    await expect(page.getByText(/page isn.t available/)).toBeVisible();
  });

  test('admin loads /dashboard/admin/users (no redirect)', async ({ page }) => {
    await loginAsAdmin(page);
    await page.goto(ADMIN_URL);
    await expect(page).toHaveURL(/\/dashboard\/admin\/users/);
    await expect(page.locator('#dash')).toBeVisible({ timeout: 15000 });
    await expect(page.getByText(/page isn.t available/)).toHaveCount(0);
  });
});
