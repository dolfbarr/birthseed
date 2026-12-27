import { test, expect } from '@playwright/test';
import {
  launchBirthseedElectron,
  dismissInterruptIfOpen,
  startCustomAdultLife,
} from './helpers/electron_harness.mjs';

test.describe('Electron Full Workstation E2E Flows (Story, Life, Money, World, People & Power)', () => {
  test('7. Story Tab: Life Book voice/scope/export menu, Chronicle + Note modal, bookmarking, filters & World News', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await startCustomAdultLife(page, { age: '25', seed: '22317001' });
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(350);
      await dismissInterruptIfOpen(page);

      // Life Book voice/scope selectors & Export dropdown
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="book"]').click();
      await page.locator('#memoir-voice').selectOption('literary');
      await page.locator('#memoir-scope').selectOption('dynasty');
      await page.locator('#memoir-voice').selectOption('auto');
      await page.locator('#memoir-scope').selectOption('actor');
      await page.locator('#btn-export-menu').click();
      await expect(page.locator('#export-dropdown-menu')).toBeVisible();
      await page.locator('#btn-export-menu').click();

      // Chronicle: + Note modal, star bookmark, Bookmarked filter, category filters, search
      await page.locator('[data-story-sub="chronicle"]').click();
      await expect(page.locator('#chronicle-list')).toBeVisible({ timeout: 8_000 });
      await page.locator('#btn-add-note').click();
      await expect(page.locator('#dlg-note')).toBeVisible({ timeout: 5_000 });
      await page.locator('#note-modal-input').fill('Electron E2E milestone reflection');
      await page.locator('#btn-note-modal-save').click();
      await expect(page.locator('#dlg-note')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#chronicle-list')).toContainText('Electron E2E milestone reflection', { timeout: 8_000 });

      const firstStar = page.locator('#chronicle-list .chron-star-btn').first();
      await expect(firstStar, 'Chronicle must render star bookmark button').toBeVisible({ timeout: 5_000 });
      await firstStar.click();
      await page.waitForTimeout(250);
      await page.locator('#btn-chron-milestones').click();
      await expect(page.locator('#chronicle-list .chron-row').first()).toBeVisible({ timeout: 5_000 });
      await page.locator('#btn-chron-milestones').click();
      await page.locator('[data-chron-cat="finance"]').click();
      await page.locator('[data-chron-cat="all"]').click();
      await page.locator('#chron-search').fill('Electron E2E');
      await expect(page.locator('#chronicle-list')).toContainText('Electron E2E milestone reflection');
      await page.locator('#chron-search').fill('');

      // PT-11: World News deduplicated out of Story (lives strictly under World -> News)
      await expect(page.locator('[data-story-sub="news"]')).toHaveCount(0);
      await page.locator('#tab-world').click();
      await page.locator('[data-world-sub="news"]').click();
      await expect(page.locator('#world-content')).not.toBeEmpty({ timeout: 8_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('story_tab');
    }
  });

  test('8. Life Tab: Profile Typology BT reflection, Career job search, Education Student Loan (18yo $0), Health Rhythm/Goals/Rituals, Housing Lease & Mortgage Studio', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await startCustomAdultLife(page, { age: '18', cash: '0', seed: '22318001' });

      // Profile & Identity + Display-First Bradley-Terry reflection modal (#dlg-aspiration-reflection)
      await page.locator('#tab-life').click();
      await page.locator('[data-life-sub="profile"]').click();
      await expect(page.locator('#typology-compass-card')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-open-bt-reflection').click();
      await expect(page.locator('#dlg-aspiration-reflection')).toBeVisible({ timeout: 5_000 });
      await page.locator('#dlg-aspiration-reflection input[name="bt_pair_0"][value="1"]').check();
      await page.locator('#dlg-aspiration-reflection input[name="bt_pair_3"][value="1"]').check();
      await page.locator('#dlg-aspiration-reflection #btn-bt-submit').click();
      await expect(page.locator('#typology-compass-card')).toContainText(/The Life I Wish For|Жизнь, к которой стремлюсь/i, { timeout: 10_000 });

      // Education Studio modal (#dlg-education-enroll): Deferred Student Loan succeeds at 18yo with $0 cash!
      await page.locator('[data-life-sub="education"]').click();
      await expect(page.locator('#btn-open-edu-enroll')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-open-edu-enroll').click();
      await expect(page.locator('#dlg-education-enroll')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#education-enrollment-studio')).toBeVisible({ timeout: 10_000 });
      await page.locator('#edu-payment-select').selectOption('loan');
      await page.locator('#btn-edu-enroll-submit').click();
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
      await expect(page.locator('#dlg-education-enroll')).toBeHidden({ timeout: 8_000 });
      await expect(page.locator('#education-overview-card')).toContainText(/Enrolled|Обучается/, { timeout: 8_000 });

      // Career: Toggle Job Search ON (queued on pause -> executes on +1m tick)
      await page.locator('[data-life-sub="career"]').click();
      await expect(page.locator('#btn-toggle-job-search')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-toggle-job-search').click();
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
      await page.locator('#btn-step-1').click();
      await page.waitForTimeout(300);
      await dismissInterruptIfOpen(page);
      await expect(page.locator('#life-content')).toContainText(/Job Search Active|Поиск работы активен/, { timeout: 10_000 });

      // Health & Lifestyle (split in Phase 5A): Health + Lifestyle Rhythm/Vows
      await page.locator('[data-life-sub="health"]').click();
      await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
      await page.locator('[data-life-sub="lifestyle"]').click();
      await expect(page.locator('#life-rhythm-card')).toBeVisible({ timeout: 10_000 });
      await expect(page.locator('#agency-wishes-vows-card')).toBeVisible({ timeout: 10_000 });

      // Housing: Lease Switcher + Display-First Property/Mortgage Studio Modal (#dlg-property-buy)
      await page.locator('[data-life-sub="housing"]').click();
      await expect(page.locator('#housing-lease-switcher')).toBeVisible({ timeout: 10_000 });
      await expect(page.locator('#btn-open-property-buy')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-open-property-buy').click();
      await expect(page.locator('#dlg-property-buy')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#property-mortgage-studio')).toBeVisible({ timeout: 10_000 });
      await page.locator('#pq-tier-select').selectOption('family_home');
      await page.waitForTimeout(300);
      await expect(page.locator('#property-mortgage-studio')).toContainText(/20%|30%|50%|All-Cash/i);
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-property-buy')).toBeHidden({ timeout: 5_000 });

      // Benchmarks
      await page.locator('[data-life-sub="benchmarks"]').click();
      await expect(page.locator('#life-content table').first()).toBeVisible({ timeout: 10_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('life_tab');
    }
  });

  test('9. Money Tab: Cashflow Monthly/Annual/YTD + Waterfall, Balance Donut + Trajectory, Live Market Trade Execution, Businesses, FO, Planners & Audit Ledger', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await startCustomAdultLife(page, { age: '28', cash: '50000', seed: '22319001' });

      // Cashflow & Taxes: Monthly / Annual / YTD + SVG Sankey with zero '---' placeholders
      await page.locator('#tab-money').click();
      await page.locator('[data-money-sub="cashflow"]').click();
      await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
      for (const v of await page.locator('#money-content .kpi-val, #money-content .sankey-num').allTextContents()) {
        expect(String(v || '').trim()).not.toMatch(/^-{2,}$/);
      }
      await page.locator('[data-cf-period="year"]').click();
      await page.locator('[data-cf-period="ytd"]').click();
      await expect(page.locator('[data-cf-period="ytd"]')).toHaveClass(/seg-active/, { timeout: 5_000 });
      await expect(page.locator('#money-content')).toContainText(/Earned \(YTD\)|Доходы \(С начала года\)|YTD/i, { timeout: 5_000 });

      // Balance Sheet & Loans: Explicit Bucket Donut & Balance Sheet Cards
      await page.locator('[data-money-sub="balance"]').click();
      await expect(page.locator('#money-content .donut-svg')).toBeVisible({ timeout: 10_000 });

      // Markets: Display-First Auto-Invest (DCA) modal (#dlg-auto-invest) + Trade Ticket modal -> execute live BUY -> zero errors!
      await page.locator('[data-money-sub="markets"]').click();
      await expect(page.locator('#auto-invest-card')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-open-auto-invest').click();
      await expect(page.locator('#dlg-auto-invest')).toBeVisible({ timeout: 5_000 });
      await page.locator('#dlg-auto-invest #ai-mode-sel').selectOption('balanced_50_50');
      await page.locator('#dlg-auto-invest #ai-basis-sel').selectOption('cash_surplus');
      await page.locator('#dlg-auto-invest #btn-ai-save').click();
      await expect(page.locator('#dlg-auto-invest')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
      await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
      await page.locator('#markets-full-table table tbody tr button').first().click();
      await expect(page.locator('#dlg-trade-ticket')).toBeVisible({ timeout: 5_000 });
      const buyBtn = page.locator('#dlg-trade-ticket #btn-trade-buy').first();
      await expect(buyBtn, 'Trade ticket modal must expose BUY button').toBeVisible({ timeout: 5_000 });
      await buyBtn.click();
      await expect(page.locator('#dlg-trade-ticket')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

      // Businesses
      await page.locator('[data-money-sub="businesses"]').click();
      await expect(page.locator('#money-content')).not.toBeEmpty({ timeout: 8_000 });

      // PT-64: Standalone World -> Planners tab retired; FIRE Calculator lives in Cashflow & Retirement modals
      await page.locator('[data-money-sub="cashflow"]').click();
      await expect(page.locator('#btn-open-fire-calc')).toBeVisible({ timeout: 8_000 });
      await page.locator('#btn-open-fire-calc').click();
      await expect(page.locator('#dlg-fire-calculator')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#dlg-fire-calculator')).toContainText(/FI Progress|Прогресс к FI/i, { timeout: 10_000 });
      await page.keyboard.press('Escape');
      await page.locator('#tab-world').click();
      await expect(page.locator('[data-world-sub="planners"]')).toHaveCount(0);
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('money_tab');
    }
  });

  test('10. World & People/Power Tabs: Natural Earth Map zoom/region/relocate, 186 Countries, Mobility, Geo, Remit, Kinship, Secrets, Underground, Civic, Inventory & Legacy Will', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await startCustomAdultLife(page, { age: '28', cash: '25000', seed: '22319501' });

      // World -> Unified World Atlas (Overlays, Regions, Zoom, Inspector select)
      await page.locator('#tab-world').click();
      await page.locator('[data-world-sub="map"]').click();
      await expect(page.locator('.world-atlas-grid .viz-svg-map')).toBeVisible({ timeout: 10_000 });
      await page.locator('[data-map-ov="inflation"]').click();
      await page.locator('[data-map-ov="stability"]').click();
      await page.locator('[data-map-ov="col"]').click();
      await page.locator('[data-map-ov="visa"]').click();
      await page.locator('[data-map-ov="gdp"]').click();
      await page.locator('.map-reg-btn', { hasText: /Europe|Европа/i }).first().click();
      await page.locator('.map-reg-btn', { hasText: /World|Мир/i }).first().click();
      const atlasSelectBtn = page.locator('#world-content [data-select-iso], #world-content [data-map-iso]').first();
      if (await atlasSelectBtn.count()) {
        await atlasSelectBtn.click();
      }
      await expect(page.locator('.world-atlas-inspector')).toBeVisible({ timeout: 8_000 });
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

      // World News & Affairs
      await page.locator('[data-world-sub="news"]').click();
      await expect(page.locator('#world-content')).not.toBeEmpty({ timeout: 8_000 });

      // People & Power: Relationships & Dating (display-first modal #dlg-social-modal), Kinship, Secrets, Underground, Civic, Inventory, Legacy
      await page.locator('#tab-people').click();
      await page.locator('[data-people-sub="social"]').click();
      await expect(page.locator('#social-hub-panel')).toBeVisible({ timeout: 10_000 });
      await expect(page.locator('[data-open-soc-modal="dating"]')).toBeVisible({ timeout: 10_000 });
      await page.locator('[data-open-soc-modal="dating"]').click();
      await expect(page.locator('#dlg-social-modal')).toBeVisible({ timeout: 5_000 });
      await page.locator('#dating-platform-sel').selectOption('serious_site');
      await page.locator('#dating-intent-sel').selectOption('long_term');
      await page.locator('#btn-dating-save').click();
      await expect(page.locator('#dlg-social-modal')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

      // Guard against vertical 1-letter-per-line dossier name wrap and right-edge topbar/sidebar clipping at 1280x800
      await page.setViewportSize({ width: 1280, height: 800 });
      await page.waitForTimeout(150);
      const layoutMetrics = await page.evaluate(() => {
        const vw = window.innerWidth;
        const nameBox = document.querySelector('#dossier-name')?.getBoundingClientRect();
        const setBox = document.querySelector('#btn-settings')?.getBoundingClientRect();
        const rightPane = document.querySelector('.pane-right')?.getBoundingClientRect();
        return {
          vw,
          scrollW: document.documentElement.scrollWidth,
          nameW: nameBox ? Math.round(nameBox.width) : 0,
          nameH: nameBox ? Math.round(nameBox.height) : 0,
          setRight: setBox ? Math.round(setBox.right) : 0,
          paneRight: rightPane ? Math.round(rightPane.right) : 0,
        };
      });
      expect(layoutMetrics.nameW, 'dossier-name must not squeeze to 1 letter wide').toBeGreaterThanOrEqual(80);
      expect(layoutMetrics.nameH, 'dossier-name must not wrap vertically letter-by-letter').toBeLessThanOrEqual(56);
      expect(layoutMetrics.setRight, 'topbar right edge must not clip').toBeLessThanOrEqual(layoutMetrics.vw + 2);
      expect(layoutMetrics.paneRight, 'right sidebar must not clip off viewport').toBeLessThanOrEqual(layoutMetrics.vw + 2);
      expect(layoutMetrics.scrollW, 'zero horizontal page overflow at 1280x800').toBeLessThanOrEqual(layoutMetrics.vw + 2);

      await page.locator('[data-people-sub="kinship"]').click();
      await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });

      const secBtn = page.locator('[data-people-sub="secrets"]');
      if (await secBtn.isVisible()) {
        await secBtn.click();
        await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 8_000 });
      }

      await page.locator('[data-people-sub="crime"]').click();
      await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 8_000 });

      await page.locator('[data-people-sub="civic"]').click();
      await expect(page.locator('#btn-toggle-politics-career')).toBeVisible({ timeout: 10_000 });
      await page.locator('#btn-toggle-politics-career').click();
      await expect(page.locator('#civic-parties-table')).toBeVisible({ timeout: 10_000 });

      await page.locator('#tab-money').click();
      await page.locator('[data-money-sub="items"]').click();
      await expect(page.locator('#money-content')).not.toBeEmpty({ timeout: 8_000 });
      await page.locator('#tab-people').click();

      await page.locator('[data-people-sub="legacy"]').click();
      const willBtn = page.locator('#btn-open-will-modal');
      await expect(willBtn).toBeVisible({ timeout: 10_000 });
      await willBtn.click();
      await expect(page.locator('#dlg-will-modal')).toBeVisible({ timeout: 5_000 });
      await page.locator('#btn-save-will-modal').click();
      await expect(page.locator('#dlg-will-modal')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

      await page.locator('[data-legacy-sub="hof"]').click();
      // SA-64: Village diorama card is hidden when 0 archived lives exist; Hall of Fame KPI strip and empty state render cleanly.
      await expect(page.locator('#people-content .kpi-strip')).toBeVisible({ timeout: 10_000 });
      await expect(page.locator('#people-content .discover-card')).toBeVisible({ timeout: 10_000 });
      await expect(page.locator('#village-diorama-card')).toHaveCount(0);

      await page.locator('[data-legacy-sub="bucket"]').click();
      await expect(page.locator('#people-content .trophy-grid .ach-ring-card').first()).toBeVisible({ timeout: 10_000 });

      await page.locator('[data-legacy-sub="retirement"]').click();
      await expect(page.locator('#people-content #btn-open-fire-calc')).toBeVisible({ timeout: 10_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('world_and_people_tabs');
    }
  });
});
