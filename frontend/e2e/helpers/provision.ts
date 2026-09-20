import { request as newRequest, type APIRequestContext } from '@playwright/test';
import { ADMIN_EMAIL, ADMIN_PASSWORD, API_BASE } from './auth';

/**
 * Provision a client/agent user through the admin API (idempotent:
 * 409-exists is fine) and return their credentials. Same provisioning
 * pattern as auth.ts's loginAsAgent — /register UI is setup noise.
 */
export async function provisionRole(
  tag: string,
  role: 'client' | 'agent',
): Promise<{ email: string; password: string }> {
  const email = `e2e-${role}-${tag}@example.com`;
  const password = 'password123';
  const adminCtx: APIRequestContext = await newRequest.newContext();
  try {
    let last = '';
    for (let attempt = 1; attempt <= 4; attempt++) {
      const res = await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
        data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
      });
      if (res.status() === 200) break;
      last = `${res.status()}`;
      if (res.status() !== 429) throw new Error(`admin API login failed: ${last}`);
      await new Promise((r) => setTimeout(r, 20000));
    }
    const created = await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password, name: `E2E ${role} ${tag}`, role },
    });
    if (![201, 409].includes(created.status())) {
      throw new Error(`${role} provisioning failed: ${created.status()} ${await created.text()}`);
    }
  } finally {
    await adminCtx.dispose();
  }
  return { email, password };
}
