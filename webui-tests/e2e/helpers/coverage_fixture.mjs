import { test as base, expect } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

let seq = 0;

export const test = base.extend({
  page: async ({ page }, use, testInfo) => {
    const covDir = process.env.JS_COVERAGE_DIR;
    let started = false;
    if (covDir && page.coverage) {
      fs.mkdirSync(covDir, { recursive: true });
      await page.coverage.startJSCoverage({ resetOnNavigation: false });
      started = true;
    }
    await use(page);
    if (started) {
      const entries = await page.coverage.stopJSCoverage();
      const safeTitle = testInfo.title.replace(/[^a-zA-Z0-9_-]+/g, '_').slice(0, 48);
      const outPath = path.join(covDir, `pw_${++seq}_${safeTitle}.json`);
      fs.writeFileSync(outPath, JSON.stringify(entries), 'utf8');
    }
  },
});

export { expect };
