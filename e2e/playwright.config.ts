import { defineConfig, devices } from '@playwright/test';

const PORT = 18181;

export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: `http://127.0.0.1:${PORT}`,
    trace: 'retain-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
  ],
  webServer: {
    command: `../cairn --config /dev/null --mode personal --listen :${PORT} --data-dir ./.tmp-data`,
    url: `http://127.0.0.1:${PORT}/+health/ready`,
    reuseExistingServer: !process.env.CI,
    timeout: 30_000,
  },
});
