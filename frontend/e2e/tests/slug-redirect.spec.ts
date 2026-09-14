import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, ADMIN_EMAIL, ADMIN_PASSWORD } from '../helpers/auth';

test('slug change creates redirect from old URL', async ({ page }) => {
  // Create test agent via admin
  const tag = Date.now().toString(36);
  const email = `e2e-redirect-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Redirect Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent in a fresh context
  const agentCtx = await newRequest.newContext();
  try {
    const loginRes = await agentCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email, password: 'password123' },
    });
    expect(loginRes.status()).toBe(200);

    const meRes = await agentCtx.get(`${API_BASE}/api/v1/users/me`);
    const me = await meRes.json();
    const oldSlug = me.slug;

    // Change slug
    const newSlug = `redirect-test-${tag}`;
    const patchRes = await agentCtx.patch(`${API_BASE}/api/v1/users/me`, {
      data: { slug: newSlug },
    });
    expect(patchRes.status()).toBe(200);

    // Verify old slug returns 301 redirect
    const oldRes = await agentCtx.get(`${API_BASE}/api/v1/agents/by-slug/${oldSlug}`, {
      maxRedirects: 0,
    });
    expect(oldRes.status()).toBe(301);
    expect(oldRes.headers()['location']).toContain(`slug=${newSlug}`);

    // Verify new slug works
    const newRes = await agentCtx.get(`${API_BASE}/api/v1/agents/by-slug/${newSlug}`);
    expect(newRes.status()).toBe(200);
    const agent = await newRes.json();
    expect(agent.slug).toBe(newSlug);
  } finally {
    await agentCtx.dispose();
  }
});

test('reserved slugs are rejected', async ({ page }) => {
  // Create test agent via admin
  const tag = Date.now().toString(36);
  const email = `e2e-reserved-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Reserved Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent in a fresh context
  const agentCtx = await newRequest.newContext();
  try {
    const loginRes = await agentCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email, password: 'password123' },
    });
    expect(loginRes.status()).toBe(200);

    // Try to set reserved slug
    const res = await agentCtx.patch(`${API_BASE}/api/v1/users/me`, {
      data: { slug: 'admin' },
    });
    expect(res.status()).toBe(400);
    const body = await res.json();
    expect(body.error).toContain('reserved');
  } finally {
    await agentCtx.dispose();
  }
});

test('slug validation rejects invalid formats', async ({ page }) => {
  // Create test agent via admin
  const tag = Date.now().toString(36);
  const email = `e2e-validation-${tag}@example.com`;
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: ADMIN_EMAIL, password: ADMIN_PASSWORD },
    });
    await adminCtx.post(`${API_BASE}/api/v1/admin/users`, {
      data: { email, password: 'password123', name: `E2E Validation Agent ${tag}`, role: 'agent' },
    });
  } finally {
    await adminCtx.dispose();
  }

  // Login as agent in a fresh context
  const agentCtx = await newRequest.newContext();
  try {
    const loginRes = await agentCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email, password: 'password123' },
    });
    expect(loginRes.status()).toBe(200);

    // Try a few invalid slugs (avoid rate limits by testing fewer)
    const invalidSlugs = ['ab', 'Admin', 'agent one'];
    for (const slug of invalidSlugs) {
      const res = await agentCtx.patch(`${API_BASE}/api/v1/users/me`, {
        data: { slug },
      });
      expect(res.status()).toBe(400);
    }
  } finally {
    await agentCtx.dispose();
  }
});
