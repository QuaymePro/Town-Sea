import { test, expect } from '@playwright/test';
import { loginAsAdmin, API_BASE, AGENT_PASSWORD } from '../helpers/auth';

const stamp = Date.now() % 100000;
const testEmail = `e2e-admin-user-${stamp}@example.com`;

test('user list loads, create user, change role, self-demote guard', async ({ page }) => {
  await loginAsAdmin(page);

  // List loads
  await page.goto('/dashboard/admin/users');
  await expect(page.getByRole('heading', { name: 'User Management' })).toBeVisible();
  await expect(page.locator('#list')).toBeVisible({ timeout: 15000 });

  // Create a test user via modal
  await page.locator('#btn-create').click();
  await expect(page.locator('#create-modal')).toBeVisible();
  await page.locator('#c-email').fill(testEmail);
  await page.locator('#c-name').fill(`E2E Admin User ${stamp}`);
  await page.locator('#c-password').fill(AGENT_PASSWORD);
  await page.locator('#c-role').selectOption('client');
  await page.locator('#create-confirm').click();
  // Modal closes, user appears in list
  await expect(page.locator('#create-modal')).toBeHidden({ timeout: 15000 });
  await expect(page.locator('#list')).toContainText(testEmail);

  // Change role via modal
  const row = page.locator(`#list tr`, { hasText: testEmail });
  await row.locator('button[data-role-for]').click();
  await expect(page.locator('#role-modal')).toBeVisible();
  await page.locator('input[name="role"][value="agent"]').check();
  await page.locator('#role-confirm').click();
  await expect(page.locator('#role-modal')).toBeHidden({ timeout: 10000 });
  // Role badge updated
  await expect(row).toContainText('agent');

  // Self-demote guard: try to change own role
  const meRow = page.locator('#list tr', { hasText: 'admin@townsea.com' });
  // The own row should NOT have a role-change button
  const roleBtn = meRow.locator('button[data-role-for]');
  await expect(roleBtn).toHaveCount(0);

  // Deactivate the test user — register dialog handler BEFORE click
  page.on('dialog', (d) => d.accept());
  const testRow = page.locator(`#list tr`, { hasText: testEmail });
  await testRow.locator('button[data-deact-for]').click();
  await page.waitForTimeout(1500);
  // User shows as deactivated
  await expect(testRow).toContainText('deactivated');

  // Cleanup: reactivate the test user via page context (has cookies)
  const cleanupResult = await page.evaluate(async ({ api, email }) => {
    const res = await fetch(`${api}/api/v1/admin/users?limit=200`, { credentials: 'include' });
    const data = await res.json();
    const u = (data.users || []).find((x: { email: string }) => x.email === email);
    if (u) {
      await fetch(`${api}/api/v1/admin/users/${u.id}/reactivate`, { method: 'POST', credentials: 'include' });
      return 'reactivated';
    }
    return 'not-found';
  }, { api: API_BASE, email: testEmail });
  expect(cleanupResult).toBe('reactivated');
});
