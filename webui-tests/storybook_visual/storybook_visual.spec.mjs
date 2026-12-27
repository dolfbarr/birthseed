import { test, expect } from '@playwright/test';
import {
  ensureStorybookServer,
  buildStoryUrl,
  gotoStoryAndWait,
} from './storybook_helpers.mjs';

/**
 * Representative visual regression matrix (>= 12 key Storybook stories) spanning:
 *   - Foundations (Design Tokens, Icon Sprite)
 *   - Core ui_kit primitives (Buttons, Badges, KPIs, Empty States, Locked Actions, Toasts/Skeletons)
 *   - render_viz charts (Trajectory, Cashflow Sankey, World Atlas Map, Family Tree, Typology Emblem)
 *   - Shell Chrome / HUD (Left & Right Sidebars)
 *   - Domain Panels (Story, Life, Money, World / People & Power)
 *
 * Captured across Light Editorial (theme:light) and Obsidian Dark (theme:obsidian),
 * with EN + RU locale coverage on bilingual stories.
 */
const VISUAL_STORIES = [
  // Foundations
  { id: 'foundations-design-tokens--color-palette', slug: 'foundations-design-tokens', bilingual: false },
  { id: 'foundations-icon-sprite--all-icons', slug: 'foundations-icon-sprite', bilingual: false },

  // Core ui_kit primitives & feedback
  { id: 'ui-kit-button--all-variants', slug: 'uikit-buttons', bilingual: true },
  { id: 'ui-kit-badge--all-tones-and-modes', slug: 'uikit-badges', bilingual: false },
  { id: 'ui-kit-kpi--four-column-strip-and-text-variant', slug: 'uikit-kpi', bilingual: true },
  { id: 'ui-kit-card-empty-state--empty-states', slug: 'uikit-empty-states', bilingual: false },
  { id: 'ui-kit-locked-action--common-gating-states', slug: 'uikit-locked-actions', bilingual: true },
  { id: 'shell-patterns-navigation-bars-feedback--bottombar-toasts-and-skeletons', slug: 'shell-toasts-skeletons', bilingual: false },

  // render_viz charts
  { id: 'data-visualizations-sparkline-trajectory--full-trajectory-chart', slug: 'viz-trajectory', bilingual: false },
  { id: 'data-visualizations-cashflow-waterfall-sankey--cashflow-sankey', slug: 'viz-cashflow-sankey', bilingual: true },
  { id: 'data-visualizations-world-atlas-map--interactive-atlas-with-migration-arcs', slug: 'viz-world-atlas', bilingual: false },
  { id: 'data-visualizations-family-tree-timeline-dag--nuclear-couple-family-tree', slug: 'viz-family-tree', bilingual: false },
  { id: 'data-visualizations-typology-diorama-life-cards--typology-emblem-and-my-grain', slug: 'viz-typology-emblem', bilingual: false },

  // Shell Chrome / HUD
  { id: 'shell-patterns-hud-dossier-vitals-regime-banner--left-and-right-sidebars', slug: 'shell-hud-sidebars', bilingual: true },

  // Domain Panels (Story, Life, Money, World, People & Power)
  { id: 'domain-panels-story-chronicle-interrupts-death-modal--life-book-and-chronicle', slug: 'panel-story', bilingual: true },
  { id: 'domain-panels-life-profile-health-lifestyle-modals--life-workspace-tabs', slug: 'panel-life', bilingual: true },
  { id: 'domain-panels-money-markets-credit-planners--money-workspace-and-planners', slug: 'panel-money', bilingual: true },
  { id: 'domain-panels-world-capital-people-power--world-capital-and-power-workspace', slug: 'panel-world-power', bilingual: true },
];

const THEMES = ['light', 'obsidian'];

test.describe('Storybook visual regression matrix', () => {
  let sbServer;

  test.beforeAll(async () => {
    sbServer = await ensureStorybookServer();
  });

  test.afterAll(async () => {
    if (sbServer) await sbServer.close();
  });

  for (const story of VISUAL_STORIES) {
    const locales = story.bilingual ? ['en', 'ru'] : ['en'];
    for (const theme of THEMES) {
      for (const locale of locales) {
        const snapshotName = `${story.slug}--${theme}-${locale}.png`;

        test(`${story.slug} [${theme} / ${locale}]`, async ({ page }) => {
          const errors = [];
          page.on('pageerror', (err) => errors.push(`pageerror: ${err.message}`));
          page.on('console', (msg) => {
            if (msg.type() === 'error') {
              errors.push(`console.error: ${msg.text()}`);
            }
          });

          const storyUrl = buildStoryUrl(sbServer.url, story.id, theme, locale);
          const status = await gotoStoryAndWait(page, storyUrl);

          expect(status.errVisible, `Storybook error overlay on ${story.id}: ${status.errText}`).toBe(false);
          expect(status.htmlLen, `Empty #storybook-root on ${story.id}`).toBeGreaterThan(20);
          expect(errors, `Runtime errors on ${story.id} (${theme}/${locale})`).toEqual([]);

          await expect(page).toHaveScreenshot(snapshotName, {
            animations: 'disabled',
            maxDiffPixelRatio: 0.02,
          });
        });
      }
    }
  }
});
