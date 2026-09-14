import { test, expect } from '@playwright/test';

const BASE = process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:4321';

test('robots.txt responds with correct rules', async ({ request }) => {
  const res = await request.get(`${BASE}/robots.txt`);
  expect(res.status()).toBe(200);
  const body = await res.text();
  expect(body).toContain('User-agent: *');
  expect(body).toContain('Disallow: /dashboard/');
  expect(body).toContain('Disallow: /login');
  expect(body).toContain('Disallow: /admin/');
  expect(body).toContain('Sitemap:');
});

test('sitemap-index.xml responds (production build only)', async ({ request }) => {
  const res = await request.get(`${BASE}/sitemap-index.xml`);
  // Sitemap XML is only generated during `astro build`, not in dev mode.
  // In dev mode, the file won't exist → 404 is acceptable.
  if (res.status() === 404) {
    test.skip(true, 'sitemap not available in dev mode — verify in production build');
    return;
  }
  expect(res.status()).toBe(200);
  const body = await res.text();
  expect(body).toContain('sitemapindex');
  expect(body).toContain('sitemap-0.xml');
});

test('sitemap-0.xml includes public pages and excludes private ones', async ({ request }) => {
  const res = await request.get(`${BASE}/sitemap-0.xml`);
  if (res.status() === 404) {
    test.skip(true, 'sitemap not available in dev mode');
    return;
  }
  expect(res.status()).toBe(200);
  const body = await res.text();

  // Should include public pages
  expect(body).toContain('/');
  expect(body).toContain('/properties/');

  // Should NOT include private pages
  expect(body).not.toContain('/dashboard');
  expect(body).not.toContain('/login');
  expect(body).not.toContain('/register');
  expect(body).not.toContain('/admin');
  expect(body).not.toContain('/api');
  expect(body).not.toContain('/leads');
});
