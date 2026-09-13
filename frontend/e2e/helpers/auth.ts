import { expect, request as newRequest, type APIRequestContext, type Page } from '@playwright/test';

// Auth helpers for Town&Sea E2E.
//
// Sessions are ALWAYS established through the real /login UI (cookie
// handling, redirects, and error display are part of what's tested).
// Test users are provisioned through the backend admin API instead of
// the UI because /register only creates client accounts — there is no
// UI path to an agent role. Provisioning is setup, not the subject.

const API = process.env.PLAYWRIGHT_API_URL || 'http://localhost:8080';

/** Base URL of the backend API (same default as the helper). */
export const API_BASE = API;

export const ADMIN_EMAIL = 'admin@townsea.com';
export const ADMIN_PASSWORD = 'townandseaAD';
export const AGENT_PASSWORD = 'password123';

export function agentEmail(tag: string): string {
  return `e2e-agent-${tag}@example.com`;
}

/** Log in through the /login UI. Resolves once we leave /login. Retries on rate-limit storms. */
export async function loginAs(page: Page, email: string, password: string): Promise<void> {
  let lastErr = '';
  for (let attempt = 1; attempt <= 3; attempt++) {
    await page.goto('/login');
    await page.locator('#email').fill(email);
    await page.locator('#password').fill(password);
    await page.locator('#login-form button[type="submit"]').click();
    try {
      await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 10000 });
      return;
    } catch {
      if (page.isClosed()) {
        lastErr = 'page closed during login';
        break;
      }
      const err = page.locator('#error');
      lastErr = (await err.count()) > 0
        ? (await err.textContent()) || 'still on /login'
        : 'still on /login';
      if (!/rate limit/i.test(lastErr)) break;
      await page.waitForTimeout(20000);
    }
  }
  throw new Error(`UI login failed for ${email}: ${lastErr}`);
}

/** Convenience: seed admin (requires `go run ./scripts/seed.go` first). */
export async function loginAsAdmin(page: Page): Promise<void> {
  await loginAs(page, ADMIN_EMAIL, ADMIN_PASSWORD);
}

/**
 * Ensure an agent exists (idempotent: 409-exists is fine), then log in
 * through the UI. `request` is Playwright's API fixture; it needs an
 * admin session cookie, established with a raw login call first.
 */
export async function loginAsAgent(
  page: Page,
  request: APIRequestContext,
  tag: string,
): Promise<{ email: string }> {
  const email = agentEmail(tag);
  // Provisioning uses a dedicated admin API context (the shared `request`
  // fixture may already hold another user's session — never assume).
  // Logins retry on 429: the backend rate-limits /auth/login per IP and
  // a suite hammers it (argon2 makes each attempt slow, bursts cluster).
  const adminCtx = await newRequest.newContext();
  try {
    await apiLoginWithRetry(adminCtx, ADMIN_EMAIL, ADMIN_PASSWORD, 'admin');
    const created = await adminCtx.post(`${API}/api/v1/admin/users`, {
      data: { email, password: AGENT_PASSWORD, name: `E2E Agent ${tag}`, role: 'agent' },
    });
    if (![201, 409].includes(created.status())) {
      throw new Error(`agent provisioning failed: ${created.status()} ${await created.text()}`);
    }
  } finally {
    await adminCtx.dispose();
  }
  // Leave the shared API context authenticated as the AGENT so specs can
  // do API setup/teardown as the same user driving the browser.
  await apiLoginWithRetry(request, email, AGENT_PASSWORD, 'agent');
  await loginAs(page, email, AGENT_PASSWORD);
  return { email };
}

async function apiLoginWithRetry(
  ctx: APIRequestContext,
  email: string,
  password: string,
  who: string,
): Promise<void> {
  let last = '';
  for (let attempt = 1; attempt <= 4; attempt++) {
    const res = await ctx.post(`${API}/api/v1/auth/login`, { data: { email, password } });
    if (res.status() === 200) return;
    last = `${res.status()} ${await res.text()}`;
    if (res.status() !== 429) {
      throw new Error(`${who} API login failed: ${last}`);
    }
    await new Promise((r) => setTimeout(r, 20000));
  }
  throw new Error(`${who} API login failed after retries: ${last}`);
}

/** Log out by clearing the BROWSER session cookie (there is no logout UI yet), then verify. */
export async function logout(page: Page): Promise<void> {
  await page.context().clearCookies();
  await page.goto('/dashboard/leads');
  await expect(page.getByText(/sign in/i).first()).toBeVisible({ timeout: 10000 });
}
