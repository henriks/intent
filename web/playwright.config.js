import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './tests',
  workers: 1,
  fullyParallel: false,
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:7332', viewport: { width: 1440, height: 1000 }, colorScheme: 'light', screenshot: 'only-on-failure', trace: 'retain-on-failure' },
  webServer: { command: 'node tests/server.mjs', url: 'http://127.0.0.1:7332', reuseExistingServer: false, timeout: 120_000 },
});
