import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  assertNoDoubleScrollbars,
  assertNoRawErrorsOrCodes,
  assertNoTofuGlyphs,
  assertNoOverlapOrClip,
} from './helpers/workstation_assertions.mjs';

const BRAIN_SHOT_DIR = '/home/dolf/.gemini/antigravity-cli/brain/18ac4136-bb30-43e9-bf89-7ee7090b449a';

test.describe('Birthseed v4.8.0 Live Desktop Parity E2E', () => {
  test('Display Currency EUR, 6-Class Non-Residential Real Estate & Stitch Business Command Center', async ({ page }) => {
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') consoleErrors.push(msg.text());
    });
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/?theme=obsidian&lang=en');
    await waitForWorkstationReady(page);

    // 1. Start a deterministic wealthy adult life in New York (USA, USD native) so EUR display currency exercises real FX conversion
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-city-search').fill('New York');
    await expect(page.locator('#launch-cities-body')).toContainText('United States', { timeout: 10_000 });
    const nycRow = page.locator('#launch-cities-body tr').first();
    await nycRow.click();
    await page.locator('#launch-age-input').fill('30');
    await page.locator('#launch-seed-input').fill('4802026');
    await page.locator('#launch-cash-input').fill('500000');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);

    // 2. Switch Display Currency to EUR in Settings -> verify Business Launch, Bank/Credit modals & Balance monthlyDebtService
    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.locator('[data-settings-tab="money"]').click();
    await page.locator('#set-currency').selectOption('eur');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    // Check Balance & Loans: monthlyDebtService uses EUR/€ (not '--') + Bank modal uses EUR/€
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="balance"]').click();
    await expect(page.locator('#money-content')).toContainText('€0 / mo', { timeout: 10_000 });
    await expect(page.locator('#money-content')).not.toContainText('Monthly Service--');

    // Open Banking deposit savings modal -> verify EUR display currency badge & USD settlement FX hint
    const depBtn = page.locator('[data-bank-cmd="deposit_savings"]').first();
    await expect(depBtn).toBeVisible({ timeout: 10_000 });
    await depBtn.click();
    await expect(page.locator('#dlg-bank-amount')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#dlg-bank-amount-body')).toContainText('EUR');
    await expect(page.locator('#dlg-bank-amount-body')).toContainText('€');
    await expect(page.locator('#dlg-bank-amount-body')).toContainText('USD');
    await assertNoDoubleScrollbars(page, 'v4.8.0 Bank deposit modal EUR');
    await page.locator('#dlg-bank-amount [data-close="dlg-bank-amount"]').first().click();
    await expect(page.locator('#dlg-bank-amount')).toBeHidden({ timeout: 5_000 });

    // Open Markets -> Fixed CD modal -> verify EUR display currency & presets
    await page.locator('[data-money-sub="markets"]').click();
    const openCdBtn = page.locator('#btn-open-cd');
    await expect(openCdBtn).toBeVisible({ timeout: 10_000 });
    await openCdBtn.click();
    await expect(page.locator('#dlg-bonds-cd')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#dlg-bonds-cd-body')).toContainText('EUR');
    await expect(page.locator('#dlg-bonds-cd-body')).toContainText('€');
    await page.locator('#dlg-bonds-cd [data-close="dlg-bonds-cd"]').first().click();
    await expect(page.locator('#dlg-bonds-cd')).toBeHidden({ timeout: 5_000 });

    // 3. Life -> Housing -> #dlg-property-buy: verify all 6 property classes, dynamic tier/grade swap & live quote
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#btn-open-property-buy')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-open-property-buy').click();
    await expect(page.locator('#dlg-property-buy')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#pq-class-select')).toBeVisible({ timeout: 10_000 });

    const classValues = await page.locator('#pq-class-select option').evaluateAll((opts) => opts.map((o) => o.value));
    expect(classValues).toEqual([
      'residential',
      'commercial_retail',
      'commercial_office',
      'commercial_warehouse',
      'residential_multifamily',
      'land_agri_timber',
    ]);

    // Switch to commercial_office -> tiers dynamically swap to ['small', 'mid', 'prime'] and quote updates
    await page.locator('#pq-class-select').selectOption('commercial_office');
    await expect(page.locator('#pq-tier-select option').first()).toHaveAttribute('value', 'small');
    const officeTiers = await page.locator('#pq-tier-select option').evaluateAll((opts) => opts.map((o) => o.value));
    expect(officeTiers).toEqual(['small', 'mid', 'prime']);
    await expect(page.locator('#property-mortgage-studio')).toContainText('APR', { timeout: 10_000 });
    await expect(page.locator('#property-mortgage-studio')).toContainText('€', { timeout: 10_000 });
    await assertNoDoubleScrollbars(page, 'v4.8.0 Property Buy Commercial Office');
    await assertNoRawErrorsOrCodes(page, 'v4.8.0 Property Buy Commercial Office');
    await assertNoTofuGlyphs(page, 'v4.8.0 Property Buy Commercial Office');

    // Capture live Obsidian Dark commercial property screenshot
    await page.waitForTimeout(200);
    await page.screenshot({ path: `${BRAIN_SHOT_DIR}/v480_live_property_commercial.png`, fullPage: false });

    // Switch to residential_multifamily & land_agri_timber -> verify tiers dynamically swap again
    await page.locator('#pq-class-select').selectOption('residential_multifamily');
    await expect(page.locator('#pq-tier-select option').first()).toHaveAttribute('value', '4plex');
    await page.locator('#pq-class-select').selectOption('land_agri_timber');
    await expect(page.locator('#pq-tier-select option').first()).toHaveAttribute('value', 'small_plot');
    const landTiers = await page.locator('#pq-tier-select option').evaluateAll((opts) => opts.map((o) => o.value));
    expect(landTiers).toEqual(['small_plot', 'cropland', 'timberland']);
    await page.locator('#dlg-property-buy [data-close="dlg-property-buy"]').first().click();
    await expect(page.locator('#dlg-property-buy')).toBeHidden({ timeout: 5_000 });

    // 4. Money -> Businesses -> Found New Business (Stitch 11-Archetype Card Grid) -> Found Business -> 5-Tab Venture Cockpit
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="businesses"]').click();
    const startBizBtn = page.locator('[data-biz-start]').first();
    await expect(startBizBtn).toBeVisible({ timeout: 10_000 });
    await startBizBtn.click();

    await expect(page.locator('#dlg-business-launch')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#lbl-biz-launch-capital')).toContainText('EUR');
    const archetypeBtns = page.locator('#biz-launch-archetypes [data-biz-archetype]');
    await expect(archetypeBtns).toHaveCount(11, { timeout: 5_000 });
    await expect(page.locator('#biz-launch-presets')).toContainText('€');

    // Select SaaS / Digital archetype and launch business (incorporation lead-time executes via Planned queue on advance)
    await page.locator('#biz-launch-archetypes [data-biz-archetype="saas_digital"]').click();
    await expect(page.locator('#biz-launch-preview')).not.toBeEmpty({ timeout: 5_000 });
    await page.locator('#btn-biz-launch-submit').click();
    await expect(page.locator('#dlg-business-launch')).toBeHidden({ timeout: 10_000 });

    const cockpit = page.locator('#business-venture-cockpit');
    for (let step = 0; step < 6; step++) {
      if (await cockpit.isVisible()) break;
      await dismissInterruptIfOpen(page);
      await page.locator('#btn-step-1').click();
      await page.waitForTimeout(350);
      await dismissInterruptIfOpen(page);
      await page.locator('#tab-money').click();
      await page.locator('[data-money-sub="businesses"]').click();
    }

    // Verify Stitch Business Command Center & 5-Tab Venture Cockpit (#business-venture-cockpit)
    await expect(cockpit).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#biz-venture-selector')).toBeVisible({ timeout: 5_000 });

    // Verify all 5 tabs switch cleanly with 0 horizontal overflow
    for (const tabKey of ['ops', 'capital', 'rd', 'growth', 'exit']) {
      await cockpit.locator(`[data-biz-cockpit-tab="${tabKey}"]`).click();
      await expect(cockpit.locator(`[data-biz-cockpit-tab="${tabKey}"]`)).toHaveAttribute('aria-selected', 'true');
    }
    await cockpit.locator('[data-biz-cockpit-tab="ops"]').click();

    const horizOverflow = await page.evaluate(() => document.documentElement.scrollWidth > document.documentElement.clientWidth + 1);
    expect(horizOverflow, 'Expected 0 horizontal overflow on Business Command Center').toBe(false);
    await assertNoRawErrorsOrCodes(page, 'v4.8.0 Business Command Center');
    await assertNoTofuGlyphs(page, 'v4.8.0 Business Command Center');
    await assertNoOverlapOrClip(page, 'v4.8.0 Business Command Center');

    // Capture live Obsidian Dark Business Command Center screenshot
    await page.waitForTimeout(200);
    await page.screenshot({ path: `${BRAIN_SHOT_DIR}/v480_live_business_cockpit.png`, fullPage: false });

    expect(consoleErrors, `Unexpected console errors: ${consoleErrors.join('; ')}`).toEqual([]);
    expect(pageErrors, `Unexpected page errors: ${pageErrors.join('; ')}`).toEqual([]);
  });
});
