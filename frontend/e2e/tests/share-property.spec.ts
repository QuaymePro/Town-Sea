import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE } from '../helpers/auth';

const stamp = Date.now() % 100000;

test('share buttons render on property detail and copy-link works', async ({ page }) => {
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: 'admin@townsea.com', password: 'townandseaAD' },
    });
    const created = await adminCtx.post(`${API_BASE}/api/v1/properties`, {
      data: {
        title: `E2E Share Property ${stamp}`,
        description: 'A test property for share buttons',
        listing_type: 'sale',
        property_type: 'villa',
        status: 'published',
        price_amount: 1000000,
        price_currency: 'EUR',
        address_line: '123 Share St',
        city: 'Monaco',
        region: 'Monaco',
        country: 'Monaco',
      },
    });
    const prop = await created.json();

    await page.goto(`/properties/detail?id=${prop.id}`);
    await expect(page.locator('#share-buttons')).toBeVisible({ timeout: 15000 });

    // Verify share buttons exist (WhatsApp, X, LinkedIn, Facebook)
    const shareLinks = page.locator('#share-buttons a[target="_blank"]');
    await expect(shareLinks).toHaveCount(4);

    // Verify WhatsApp link
    const waLink = page.locator('#share-buttons a[title="WhatsApp"]');
    const waHref = await waLink.getAttribute('href');
    expect(waHref).toContain('wa.me');

    // Verify copy-link button
    const copyBtn = page.locator('#share-buttons button[title="Copy link"]');
    await expect(copyBtn).toBeVisible();

    // Cleanup
    await adminCtx.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  } finally {
    await adminCtx.dispose();
  }
});

test('OG meta tags present in property detail HTML', async ({ page }) => {
  const adminCtx = await newRequest.newContext();
  try {
    await adminCtx.post(`${API_BASE}/api/v1/auth/login`, {
      data: { email: 'admin@townsea.com', password: 'townandseaAD' },
    });
    const created = await adminCtx.post(`${API_BASE}/api/v1/properties`, {
      data: {
        title: `E2E OG Property ${stamp}`,
        description: 'Testing OG tags',
        listing_type: 'sale',
        property_type: 'apartment',
        status: 'published',
        price_amount: 500000,
        price_currency: 'EUR',
        address_line: '456 OG Ave',
        city: 'Nice',
        region: 'PACA',
        country: 'France',
      },
    });
    const prop = await created.json();

    await page.goto(`/properties/detail?id=${prop.id}`);
    await page.waitForFunction(() => {
      const og = document.querySelector('meta[property="og:title"]');
      return og && og.getAttribute('content')?.includes('E2E OG Property');
    }, {}, { timeout: 15000 });

    const ogTitle = await page.getAttribute('meta[property="og:title"]', 'content');
    expect(ogTitle).toContain('E2E OG Property');

    const ogType = await page.getAttribute('meta[property="og:type"]', 'content');
    expect(ogType).toBe('website');

    const twitterCard = await page.getAttribute('meta[name="twitter:card"]', 'content');
    expect(twitterCard).toBe('summary_large_image');

    const canonical = await page.getAttribute('link[rel="canonical"]', 'href');
    expect(canonical).toContain('properties/detail');

    // Cleanup
    await adminCtx.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  } finally {
    await adminCtx.dispose();
  }
});
