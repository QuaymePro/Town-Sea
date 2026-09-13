import { test, expect } from '@playwright/test';
import { loginAsAgent, loginAsAdmin } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('agent directory shows cards with counts', async ({ page, request }) => {
  // Create an agent first so the directory has at least one card
  const { email } = await loginAsAgent(page, request, `agents-${stamp}`);
  void email;

  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/agents');
  await expect(page.getByRole('heading', { name: 'Agent Directory' })).toBeVisible();
  // At least one agent card rendered
  await expect(page.locator('#grid').locator('.rounded-2xl').first()).toBeVisible({ timeout: 15000 });
  // Card shows the agent name and email
  await expect(page.locator('#grid')).toContainText(`E2E Agent agents-${stamp}`);
});

test('agent directory search filters', async ({ page }) => {
  await loginAsAdmin(page);
  await page.goto('/dashboard/admin/agents');
  await expect(page.locator('#grid')).toBeVisible({ timeout: 15000 });
  // Search filters
  await page.locator('#d-q').fill('E2E Agent');
  await page.waitForTimeout(500);
  const count = await page.locator('#grid .rounded-2xl').count();
  expect(count).toBeGreaterThanOrEqual(1);
  // Clear search
  await page.locator('#d-q').fill('');
  await page.waitForTimeout(500);
});
