import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './storybook_visual',
  snapshotPathTemplate: '{testDir}/__snapshots__/{testFilePath}/{arg}{ext}',
  timeout: 120_000,
  retries: 0,
  workers: 1,
  fullyParallel: false,
  reporter: [['list']],
  expect: {
    timeout: 15_000,
    toHaveScreenshot: {
      maxDiffPixelRatio: 0.02,
      animations: 'disabled',
    },
  },
  use: {
    baseURL: process.env.BIRTHSEED_STORYBOOK_URL || undefined,
    viewport: { width: 1280, height: 800 },
    deviceScaleFactor: 1,
    headless: true,
    actionTimeout: 15_000,
    reducedMotion: 'reduce',
    ...(process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH
      ? { launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH } }
      : {}),
  },
});
