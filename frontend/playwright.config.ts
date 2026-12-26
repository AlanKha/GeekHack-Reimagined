import { defineConfig, devices } from '@playwright/test';

/*
 * `npx playwright test` builds and starts its own stack on ports 8090 and 3090.
 * Set E2E_BASE_URL to test one that is already running. That stack needs TRUSTED_PROXY_HOPS=1,
 * because every test poses as its own visitor through X-Forwarded-For.
 */
const running = process.env.E2E_BASE_URL;
const baseURL = running ?? 'http://localhost:3090';
const ci = Boolean(process.env.CI);

export default defineConfig({
  testDir: './e2e',
  testMatch: '**/*.e2e.ts',
  fullyParallel: true,
  forbidOnly: ci,
  // A retried test is reported as flaky, and flaky fails CI: retries only buy a trace.
  retries: ci ? 1 : 0,
  failOnFlakyTests: ci,
  workers: ci ? 2 : undefined,
  reporter: ci ? [['github'], ['html', { open: 'never' }]] : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'desktop', use: devices['Desktop Chrome'] },
    { name: 'mobile', use: devices['Pixel 7'] },
  ],
  webServer: running
    ? undefined
    : {
        command: './e2e/stack.sh',
        url: `${baseURL}/login`,
        timeout: 300_000,
        reuseExistingServer: !ci,
        gracefulShutdown: { signal: 'SIGTERM', timeout: 15_000 },
      },
});
