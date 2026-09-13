import { test, expect } from '@playwright/test';
import { loginAsAdmin } from '../helpers/auth';

test('admin hub loads with KPIs and navigation cards', async ({ page }) => {
  await loginAsAdmin(page);
  await page.goto('/dashboard/admin');
  await expect(page.getByRole('heading', { name: 'Admin Dashboard' })).toBeVisible();
  // KPI strip renders (at least one KPI card)
  await expect(page.locator('#kpis')).toBeVisible({ timeout: 15000 });
  await expect(page.locator('#kpis').locator('div')).toHaveCount(4, { timeout: 10000 });
  // Navigation cards render
  await expect(page.getByRole('link', { name: 'Users' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Agents' }).first()).toBeVisible();
  await expect(page.getByRole('link', { name: 'Properties' }).first()).toBeVisible();
  await expect(page.getByRole('link', { name: 'Leads' })).toBeVisible();
  await expect(page.getByRole('link', { name: 'System' })).toBeVisible();
});

test('non-admin sees auth note on admin hub', async ({ page }) => {
  // Navigate without login
  await page.goto('/dashboard/admin');
  await expect(page.getByText(/sign in/i).first()).toBeVisible({ timeout: 10000 });
});
