import { test, expect } from '@playwright/test';
import { loginAsAdmin } from '../helpers/auth';

test('system config page renders all status sections', async ({ page }) => {
  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/system');
  await expect(page.getByRole('heading', { name: 'System Config' })).toBeVisible();
  // All config cards render
  await expect(page.getByRole('heading', { name: 'SMTP (Email)' })).toBeVisible({ timeout: 15000 });
  await expect(page.getByRole('heading', { name: 'Object Storage' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Sentry (Error Tracking)' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Processors' })).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Environment' })).toBeVisible();
  // Migration version is shown (not "unknown" since migrations ran)
  await expect(page.getByText('Migration version')).toBeVisible();
});
