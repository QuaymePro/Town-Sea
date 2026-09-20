import { defineConfig, devices } from '@playwright/test';

// E2E for Town&Sea frontend (Stage-11 setup; maintained through Stage-12C).
//
// Servers are NOT auto-started: start the backend (:8080) and the
// frontend (:4321, `npm run dev` or `npm run preview`) yourself, and
// apply the seed (`go run ./scripts/seed.go`) before running. Start the
// backend with RATE_LIMIT_LOGIN_PER_MIN=0 for speed — the login helpers
// retry 429s, so the default 10/min limit no longer fails the suite, it
// just makes bursts wait 20s per retry. CI runs the same flow in the
// `e2e` job of .github/workflows/ci.yml (see e2e/README.md).
//
//   npm run e2e          # full suite, chromium only (53 tests)
//   npm run e2e:headed   # watch it in a real browser window
//   npm run e2e:ui       # interactive Playwright UI
export default defineConfig({
  testDir: './tests',
  timeout: 120_000,             // argon2 + provisioning + slow CI machines
  expect: { timeout: 10_000 },
  // Serial: the backend rate-limits /auth/login per IP (Stage-04), so
  // parallel workers would 429 each other during login storms.
  workers: 1,
  fullyParallel: false,
  retries: process.env.CI ? 1 : 0,
  // Paths resolve relative to this config file (e2e/), hence the ../ —
  // artifacts land in frontend/test-results/ and frontend/playwright-report/.
  outputDir: '../test-results',
  reporter: [['html', { outputFolder: '../playwright-report' }]],
  globalSetup: './global-setup.ts',
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:4321',
    viewport: { width: 1280, height: 800 },
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
    // mobile-chrome DISABLED by default — tests assume desktop viewport.
    // To re-enable: uncomment below and run `npm run e2e -- --project=mobile-chrome`.
    // {
    //   name: 'mobile-chrome',
    //   use: { ...devices['Pixel 7'] },
    // },
  ],
});
