import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD, AGENT_PASSWORD, agentEmail as makeAgentEmail } from '../helpers/auth';
import { loginAs } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('agent profile loads with listings and contact form', async ({ page }) => {
  const adminCtx = await newRequest.newContext();
  try {
    // Create test agent via admin API
    const agentAddr = `e2e-profile-${stamp}@example.com`;
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    const created = await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email: agentAddr, password: AGENT_PASSWORD, name: `Profile Agent ${stamp}`, role: 'agent' },
    });
    expect([201, 409]).toContain(created.status());

    // Get the agent's ID from the user list
    const users = await adminCtx.get(`${API_BASE}/api/v1/admin/users?limit=200`);
    const { users: userList } = await users.json();
    const agent = userList.find((u: any) => u.email === agentAddr);
    expect(agent).toBeTruthy();

    // Log in as the test agent to create a property under their ID
    const agentCtx = await newRequest.newContext();
    try {
      await agentCtx.post(`${API_BASE}/api/v1/auth/login`, {
        data: { email: agentAddr, password: AGENT_PASSWORD },
      });
      const propCreated = await agentCtx.post(`${API_BASE}/api/v1/properties`, {
        data: {
          title: `E2E Agent Listing ${stamp}`,
          description: 'Property for agent profile test',
          listing_type: 'sale',
          property_type: 'villa',
          status: 'published',
          price_amount: 2000000,
          price_currency: 'EUR',
          address_line: '789 Agent Blvd',
          city: 'Monaco',
          region: 'Monaco',
          country: 'Monaco',
        },
      });
      expect(propCreated.status()).toBe(201);
      const prop = await propCreated.json();

      // Visit agent profile — slug is auto-generated from name: "profile-agent-{stamp}"
      const slug = `profile-agent-${stamp}`;
      await page.goto(`/agents/detail?slug=${slug}`, { waitUntil: 'domcontentloaded' });

      // Profile header should appear
      await expect(page.locator('#agent-name')).toBeVisible({ timeout: 15000 });
      await expect(page.locator('#agent-name')).toContainText(`Profile Agent ${stamp}`);
      await expect(page.locator('#agent-slug')).toContainText(`@${slug}`);

      // Contact form visible
      await expect(page.locator('#contact-card')).toBeVisible();

      // Listing card should appear in the grid
      await expect(page.locator('#listings-grid a').first()).toBeVisible({ timeout: 15000 });
      await expect(page.locator('#listings-grid')).toContainText(`E2E Agent Listing ${stamp}`);

      // Fill and submit contact form
      await page.locator('#c-name').fill('E2E Contact Person');
      await page.locator('#c-email').fill(`e2e-contact-${stamp}@example.com`);
      await page.locator('#c-phone').fill('+1234567890');
      await page.locator('#c-message').fill('I am interested in your properties.');
      await page.locator('#contact-submit').click();
      await expect(page.locator('#contact-status')).toContainText('sent', { timeout: 15000 });

      // Share buttons visible
      await expect(page.locator('#share-buttons')).toBeVisible();

      // Cleanup
      await agentCtx.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
    } finally {
      await agentCtx.dispose();
    }
  } finally {
    await adminCtx.dispose();
  }
});

test('agent profile 404 for nonexistent slug', async ({ page }) => {
  await page.goto('/agents/detail?slug=nonexistent-agent-xyz', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('#error')).toBeVisible({ timeout: 15000 });
  await expect(page.locator('#error')).toContainText('not found');
});
