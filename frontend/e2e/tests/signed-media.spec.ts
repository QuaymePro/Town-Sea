import { test, expect, request as newRequest } from '@playwright/test';
import { API_BASE, apiLoginAsAdmin, loginAsAgent } from '../helpers/auth';

// Stage-15: private-bucket media via presigned URLs.
// Same gate as property-edit's photo test: real object storage required.
test.skip(
  !process.env.STORAGE_BUCKET,
  'Requires STORAGE_BUCKET — media storage not configured (see frontend/e2e/README.md)',
);

// 1x1 PNG fixture (valid magic bytes; backend upscales the 600px thumbnail).
const PIXEL_PNG_BASE64 =
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==';

const basePayload = {
  listing_type: 'sale',
  property_type: 'villa',
  price_amount: 750000,
  price_currency: 'USD',
  status: 'published',
  address_line: '7 E2E Signed Way',
  city: 'E2E Signed City',
  country: 'E2E Land',
};

test('property photo URL is signed and fetchable (private bucket)', async ({ page, request }) => {
  await loginAsAgent(page, request, `signed-${Date.now() % 100000}`);

  // Create a published listing.
  const created = await request.post(`${API_BASE}/api/v1/properties`, {
    data: { ...basePayload, title: 'E2E Signed Media' },
  });
  expect(created.status()).toBe(201);
  const prop = await created.json();

  try {
    // Upload a photo through the server-mediated flow.
    const uploaded = await request.post(`${API_BASE}/api/v1/properties/${prop.id}/media`, {
      multipart: {
        photo: {
          name: 'pixel.png',
          mimeType: 'image/png',
          buffer: Buffer.from(PIXEL_PNG_BASE64, 'base64'),
        },
      },
    });
    expect(uploaded.status()).toBe(201);
    const media = await uploaded.json();
    expect(media.thumbnail_url, 'upload thumbnail URL').toBeTruthy();

    // Property detail carries the cover — the URL the landing/list/detail
    // pages render. On a private bucket (STORAGE_PUBLIC_BASE_URL unset) it
    // must be a PRESIGNED URL, not a bare key or an unsigned endpoint URL.
    const detail = await request.get(`${API_BASE}/api/v1/properties/${prop.id}`);
    expect(detail.status()).toBe(200);
    const got = (await detail.json()).cover_thumbnail_url as string;
    expect(got, 'cover thumbnail URL').toBeTruthy();
    expect(got, 'URL must carry a SigV4 signature').toContain('X-Amz-Signature=');
    expect(got, 'URL must carry an expiry').toContain('X-Amz-Expires=');

    // The signed URL must actually fetch the object → 200 (proves presigning
    // works against the real bucket — a 403 here is exactly the bug this
    // stage fixes).
    const img = await request.get(got);
    expect(img.status()).toBe(200);
    expect((await img.body()).length, 'image bytes non-empty').toBeGreaterThan(0);

    // ?og=1: same cover under the LONGER crawler TTL.
    const ogDetail = await request.get(`${API_BASE}/api/v1/properties/${prop.id}?og=1`);
    expect(ogDetail.status()).toBe(200);
    const ogCover = (await ogDetail.json()).cover_thumbnail_url as string;
    expect(ogCover, 'og cover URL').toBeTruthy();
    expect(ogCover, 'og URL must carry a SigV4 signature').toContain('X-Amz-Signature=');
    const ttlOf = (u: string) => Number(new URL(u).searchParams.get('X-Amz-Expires'));
    expect(ttlOf(ogCover), 'og expiry longer than standard').toBeGreaterThan(ttlOf(got));
    const ogImg = await request.get(ogCover);
    expect(ogImg.status()).toBe(200);
  } finally {
    // Cleanup (property DELETE cascades media rows; storage objects removed).
    await request.delete(`${API_BASE}/api/v1/properties/${prop.id}`);
  }
});

test('agent avatar URL is signed and fetchable (private bucket)', async ({ page, request }) => {
  const { email } = await loginAsAgent(page, request, `signedav-${Date.now() % 100000}`);

  // Upload an avatar through the server-mediated flow.
  const uploaded = await request.post(`${API_BASE}/api/v1/users/me/avatar`, {
    multipart: {
      avatar: {
        name: 'pixel.png',
        mimeType: 'image/png',
        buffer: Buffer.from(PIXEL_PNG_BASE64, 'base64'),
      },
    },
  });
  expect(uploaded.status()).toBe(200);
  const avatarUrl = (await uploaded.json()).avatar_url as string;
  expect(avatarUrl, 'upload avatar URL').toBeTruthy();
  expect(avatarUrl, 'avatar URL must carry a SigV4 signature').toContain('X-Amz-Signature=');

  // /users/me exposes the same signed avatar (settings page renders this).
  const me = await request.get(`${API_BASE}/api/v1/users/me`);
  expect(me.status()).toBe(200);
  expect((await me.json()).avatar_url, '/users/me avatar URL').toBe(avatarUrl);

  // The signed avatar URL must fetch → 200.
  const img = await request.get(avatarUrl);
  expect(img.status()).toBe(200);

  // Cleanup: delete avatar (removes storage objects), then delete the user.
  await request.delete(`${API_BASE}/api/v1/users/me/avatar`);
  const adminCtx = await newRequest.newContext();
  try {
    await apiLoginAsAdmin(adminCtx);
    const found = await adminCtx.get(`${API_BASE}/api/v1/admin/users?limit=1000`);
    if (found.status() === 200) {
      const { users } = await found.json();
      const mine = (users ?? []).find((u: { email: string }) => u.email === email);
      if (mine) await adminCtx.delete(`${API_BASE}/api/v1/admin/users/${mine.id}`);
    }
  } finally {
    await adminCtx.dispose();
  }
});
