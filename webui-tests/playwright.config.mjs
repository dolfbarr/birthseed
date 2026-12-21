import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  timeout: 45_000,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: process.env.BIRTHSEED_WEB_URL || 'http://127.0.0.1:17777',
    viewport: { width: 1440, height: 900 },
    headless: true,
    actionTimeout: 10_000,
  },
});
