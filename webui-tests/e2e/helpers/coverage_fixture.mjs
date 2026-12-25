import { test as base, expect } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

let seq = 0;

export const test = base.extend({
  page: async ({ page }, use, testInfo) => {
    const pageErrors = [];
    const consoleErrors = [];
    page.on('pageerror', (err) => {
      pageErrors.push(err instanceof Error ? `${err.name}: ${err.message}` : String(err));
    });
    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text());
      }
    });

    const covDir = process.env.JS_COVERAGE_DIR;
    let started = false;
    if (covDir && page.coverage) {
      fs.mkdirSync(covDir, { recursive: true });
      await page.coverage.startJSCoverage({ resetOnNavigation: false });
      started = true;
    }
    try {
      await use(page);
    } finally {
      if (started) {
        try {
          const entries = await page.coverage.stopJSCoverage();
          const safeTitle = testInfo.title.replace(/[^a-zA-Z0-9_-]+/g, '_').slice(0, 48);
          const outPath = path.join(covDir, `pw_${++seq}_${safeTitle}.json`);
          fs.writeFileSync(outPath, JSON.stringify(entries), 'utf8');
        } catch {
          // Ignore if page closed early
        }
      }
    }

    // Fail-fast on any uncaught pageerror or console.error during the test (AUD-20)
    expect(pageErrors, `Uncaught pageerror(s) in "${testInfo.title}"`).toEqual([]);
    expect(consoleErrors, `console.error(s) in "${testInfo.title}"`).toEqual([]);
  },
});

export { expect };
