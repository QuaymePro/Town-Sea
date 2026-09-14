import { test, expect } from '@playwright/test';

test('homepage has OG/Twitter tags and Organization JSON-LD', async ({ page }) => {
  await page.goto('/');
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
  await page.goto('/properties');
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute('content', /Properties/);
  await expect(page.locator('meta[property="og:description"]')).toHaveAttribute('content', /.+/);
  const canonical = await page.locator('link[rel="canonical"]').getAttribute('href');
  expect(canonical).toContain('/properties');
});
