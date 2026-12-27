import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import {
  ensureStorybookServer,
  loadBuiltStories,
  buildStoryUrl,
  gotoStoryAndWait,
} from './storybook_helpers.mjs';

const AUDIT_THEMES = ['light', 'obsidian'];
const WCAG_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'];

test.describe('Storybook full @axe-core/playwright WCAG 2.1 AA audit', () => {
  let sbServer;
  let stories = [];

  test.beforeAll(async () => {
    stories = loadBuiltStories();
    expect(stories.length, 'Expected >= 55 built Storybook stories in index.json').toBeGreaterThanOrEqual(55);
    sbServer = await ensureStorybookServer();
  });

  test.afterAll(async () => {
    if (sbServer) await sbServer.close();
  });

  for (const theme of AUDIT_THEMES) {
    test(`zero critical/serious WCAG 2.1 AA violations across all built stories (${theme})`, async ({ page }) => {
      test.setTimeout(180_000);

      const failures = [];
      let currentErrors = [];

      page.on('pageerror', (err) => currentErrors.push(`pageerror: ${err.message}`));
      page.on('console', (msg) => {
        if (msg.type() === 'error') {
          currentErrors.push(`console.error: ${msg.text()}`);
        }
      });

      for (const story of stories) {
        currentErrors = [];
        const storyUrl = buildStoryUrl(sbServer.url, story.id, theme, 'en');
        const status = await gotoStoryAndWait(page, storyUrl);

        if (status.errVisible) {
          failures.push(`story=${story.id} | storybook-error-overlay | ${status.errText}`);
          continue;
        }
        if (status.htmlLen <= 20) {
          failures.push(`story=${story.id} | empty-render | #storybook-root innerHTML length=${status.htmlLen}`);
          continue;
        }
        if (currentErrors.length > 0) {
          failures.push(`story=${story.id} | runtime-error | ${currentErrors.join(' ; ')}`);
        }

        const results = await new AxeBuilder({ page })
          .include('#storybook-root')
          .withTags(WCAG_TAGS)
          .analyze();

        const blocking = results.violations.filter(
          (v) => v.impact === 'critical' || v.impact === 'serious',
        );

        for (const v of blocking) {
          const selectors = (v.nodes || [])
            .slice(0, 5)
            .map((n) => `${(n.target || []).join(' ')}${n.failureSummary ? ` (${n.failureSummary.replace(/\s+/g, ' ').trim()})` : ''}`)
            .join(' | ');
          failures.push(
            `story=${story.id} | rule=${v.id} (${v.impact}) | ${v.help} | selectors: ${selectors}`,
          );
        }
      }

      expect(
        failures,
        `WCAG 2.1 AA audit failures in theme=${theme} (${failures.length} findings across ${stories.length} stories):\n${failures.join('\n')}`,
      ).toEqual([]);
    });
  }
});
