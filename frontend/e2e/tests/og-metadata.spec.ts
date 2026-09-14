import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('homepage has OG/Twitter tags and Organization JSON-LD', async ({ page }) => {
  await page.goto('/', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', /Town&Sea/);
  await expect(page.locator('meta[property="og:description"]')).toHaveAttribute('content', /.+/);
  await expect(page.locator('meta[property="og:type"]')).toHaveAttribute('content', 'website');
  await expect(page.locator('meta[property="og:site_name"]')).toHaveAttribute('content', 'Town&Sea');
  await expect(page.locator('meta[name="twitter:card"]')).toHaveAttribute('content', 'summary_large_image');
  await expect(page.locator('link[rel="canonical"]')).toHaveAttribute('href', /.+/);

  // JSON-LD Organization
  const ldScript = page.locator('script[type="application/ld+json"]');
  await expect(ldScript).toHaveCount(1);
  const jsonLd = JSON.parse(await ldScript.textContent() || '{}');
  expect(jsonLd['@type']).toBe('Organization');
  expect(jsonLd.name).toBe('Town&Sea');
});

test('properties page has OG tags and canonical', async ({ page }) => {
  await page.goto('/properties', { waitUntil: 'domcontentloaded' });
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', /Properties/);
  await expect(page.locator('meta[property="og:description"]')).toHaveAttribute('content', /.+/);
  const canonical = await page.locator('link[rel="canonical"]').getAttribute('href');
  expect(canonical).toContain('/properties');
});

test('property detail SSR renders per-property OG tags', async ({ page }) => {
  // Create a test property via API
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: 'admin@townsea.com', password: 'townandseaAD' },
    });
    const created = await adminCtx.post(`${API_BASE}/api/v1/properties`, {
      data: {
        title: `E2E SSR OG Property ${stamp}`,
        description: 'A villa with SSR OG tags',
        listing_type: 'sale',
        property_type: 'villa',
        status: 'published',
        price_amount: 3000000,
        price_currency: 'EUR',
        address_line: '10 SSR Blvd',
        city: 'Monaco',
        region: 'Monaco',
        country: 'Monaco',
      },
    });
    const prop = await created.json();

    // SSR: the HTML should contain per-property OG tags without waiting for JS
    await page.goto(`/properties/detail?id=${prop.id}`, { waitUntil: 'domcontentloaded' });

    // SSR-rendered OG tags should already be in the HTML
    await expect(page.locator('meta[property="og:title"]')).toHaveAttribute(
      'content',
      new RegExp(`E2E SSR OG Property ${stamp}`),
      { timeout: 10000 },
    );

    // og:url must include the ?id= query param
    const ogUrl = await page.locator('meta[property="og:url"]').getAttribute('content');
    expect(ogUrl).toContain(`id=${prop.id}`);

    // JSON-LD RealEstateListing with real data
    const ldScript = page.locator('script[type="application/ld+json"]');
    await expect(ldScript).toHaveCount(1);
    const jsonLd = JSON.parse(await ldScript.textContent() || '{}');
    expect(jsonLd['@type']).toBe('RealEstateListing');
    expect(jsonLd.name).toContain(`E2E SSR OG Property ${stamp}`);
    expect(jsonLd.address.streetAddress).toBe('10 SSR Blvd');
    expect(jsonLd.address.addressLocality).toBe('Monaco');
    expect(String(jsonLd.offers.price)).toMatch(/3000000/);

    // Cleanup
    await adminCtx.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  } finally {
    await adminCtx.dispose();
  }
});
