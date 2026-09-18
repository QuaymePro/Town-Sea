import { expect, test } from '@playwright/test';

// Stage-12C: landing page (SSR). Hero, CTAs, how-it-works, footer.
// No featured data required — the page must render fully regardless.

test.describe('landing page', () => {
  test('hero renders with CTAs', async ({ page }) => {
    await page.goto('/');
    await expect(page.locator('h1')).toContainText('French Riviera');
    const search = page.getByRole('link', { name: 'Search properties' });
    const agents = page.getByRole('link', { name: 'Browse agents' });
    await expect(search).toBeVisible();
    await expect(agents).toBeVisible();
    await search.click();
    await expect(page).toHaveURL(/\/properties/);
    await page.goto('/');
    await agents.click();
    await expect(page).toHaveURL(/\/agents/);
  });

  test('how it works section shows three steps', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('heading', { name: 'How it works' })).toBeVisible();
    await expect(page.getByText('1. Find your property')).toBeVisible();
    await expect(page.getByText('2. Connect with an agent')).toBeVisible();
    await expect(page.getByText('3. Close the deal')).toBeVisible();
  });

  test('for-agents section links to register', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('heading', { name: /Are you an agent/ })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Create an agent account' })).toBeVisible();
  });

  test('footer has required links and social icons', async ({ page }) => {
    await page.goto('/');
    const footer = page.locator('footer');
    await expect(footer.getByText('About')).toBeVisible();
    await expect(footer.getByText('Privacy')).toBeVisible();
    await expect(footer.locator('[aria-label="Social media"] a')).toHaveCount(4);
  });

  test('SSR serves Organization JSON-LD server-side', async ({ page }) => {
    const res = await page.goto('/');
    expect(res?.status()).toBe(200);
    const ld = page.locator('script[type="application/ld+json"]');
    await expect(ld).toHaveCount(1);
    const content = (await ld.textContent()) || '';
    expect(content).toContain('"Organization"');
  });
});
