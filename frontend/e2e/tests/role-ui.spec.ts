import { test, expect } from '@playwright/test';
import { loginAs, loginAsAgent, loginAsAdmin } from '../helpers/auth';
import { provisionRole } from '../helpers/provision';

// Stage-14A: role-gated UI. "List a property" (on /properties) must be
// visible only to agent/admin; clients and anonymous users never see it.

test.describe('role-gated UI visibility', () => {
  test('client does NOT see "List a property"', async ({ page }) => {
    const { email, password } = await provisionRole(`ui-${Date.now() % 100000}`, 'client');
    await loginAs(page, email, password);
    await page.goto('/properties');
    await expect(page.getByRole('heading', { name: 'Find your property' })).toBeVisible();
    await expect(page.locator('#list-a-property')).toBeHidden();
  });

  test('agent sees "List a property"', async ({ page, request }) => {
    await loginAsAgent(page, request, `ui-${Date.now() % 100000}`);
    await page.goto('/properties');
    await expect(page.getByRole('heading', { name: 'Find your property' })).toBeVisible();
    await expect(page.locator('#list-a-property')).toBeVisible();
  });

  test('admin sees "List a property"', async ({ page }) => {
    await loginAsAdmin(page);
    await page.goto('/properties');
    await expect(page.getByRole('heading', { name: 'Find your property' })).toBeVisible();
    await expect(page.locator('#list-a-property')).toBeVisible();
  });

  test('anonymous user does NOT see "List a property"', async ({ page }) => {
    await page.goto('/properties');
    await expect(page.getByRole('heading', { name: 'Find your property' })).toBeVisible();
    await expect(page.locator('#list-a-property')).toBeHidden();
  });
});
