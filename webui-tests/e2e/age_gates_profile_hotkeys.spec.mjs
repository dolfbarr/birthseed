import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  assertNoDoubleScrollbars,
  assertNoRawErrorsOrCodes,
  assertNoTofuGlyphs,
  assertSettingsModalZeroTabJump,
} from './helpers/workstation_assertions.mjs';

test.describe('Age Gates, Actions Hub Live Refresh, Launch Isolation & 5-Tab Settings', () => {
  test('Age 0-2 infant enforces language cap, hides <13 orientation, locks <18 controls, and exposes working Monthly Focus', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);

    // Explicitly create an Age 0 infant to verify strict infant age gates.
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('0');
    await page.locator('#launch-seed-input').fill('2231001');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 1. Working Monthly Focus (#focus-card) with youth labels
    await expect(page.locator('#focus-card')).toBeVisible();
    await page.locator('#focus-card [data-focus="recover"]').click();
    await expect(page.locator('#focus-card [data-focus="recover"]')).toHaveClass(/active/, { timeout: 8_000 });
    await expect(page.locator('#focus-effect-hint')).not.toBeEmpty();

    // 2. Profile & Identity: hides adult orientation (<13) and shows ONLY native/acquired language(s) (NOT 27 A1 languages!)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await expect(page.locator('#life-content')).toContainText('Biological Sex', { timeout: 10_000 });
    await expect(page.locator('#life-content')).not.toContainText('Romantic & Sexual Orientation');
    await expect(page.locator('#dossier-meta')).not.toContainText(/Heterosexual|Homosexual|Bisexual|Asexual/i);

    const langPillCount = await page.evaluate(() => {
      const cards = Array.from(document.querySelectorAll('#life-content .card'));
      const langCard = cards.find((c) => /Passports, Tax & Languages/i.test(c.textContent || ''));
      if (!langCard) return -1;
      return langCard.querySelectorAll('.chip-row .pill').length;
    });
    expect(langPillCount, 'Infant should have only 1-4 native/acquired language pills, not 27 A1 languages').toBeGreaterThanOrEqual(1);
    expect(langPillCount, 'Infant must NEVER display 27 A1 languages').toBeLessThanOrEqual(4);

    // 3. Lifestyle (split from Health in Phase 5A; PT-08 hides adult 40-block rhythm for <14): Age 0 hides adult Living Standard, Life Rhythm & Life Vows
    await page.locator('[data-life-sub="lifestyle"]').click();
    await page.waitForTimeout(200);
    await expect(page.locator('#life-rhythm-card')).toHaveCount(0);
    await expect(page.locator('#lifestyle-tier-card')).toHaveCount(0);
    await expect(page.locator('#agency-wishes-vows-card [data-take-vow]')).toHaveCount(0);

    // 4. Underground (<18) is hidden via UIVisibilityDTO progressive disclosure (UP-15)
    await page.locator('#tab-people').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeHidden();

    await assertNoRawErrorsOrCodes(page, 'Infant age gates');
    await assertNoTofuGlyphs(page, 'Infant age gates');
  });

  test('Actions Command Center, Random Birth compact layout, Other Saved Lives isolation & 5-Tab Settings (zero double scrollbars + Font Scale)', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 1. Primary chrome exposes #btn-actions / #foot-btn-actions; '?' opens Keyboard Shortcuts modal
    await expect(page.locator('#btn-actions')).toBeVisible();
    await expect(page.locator('#foot-btn-actions')).toBeVisible();
    await page.locator('#foot-btn-help').click();
    await expect(page.locator('#dlg-shortcuts')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Shortcuts Help');
    await page.locator('#dlg-shortcuts [data-close="dlg-shortcuts"]').first().click();
    await expect(page.locator('#dlg-shortcuts')).toBeHidden();

    // 2. Stitch Launch Studio (#dlg-launch) opens on Random Birth with fixed non-jumping height across tabs (UP-04 / PT-02)
    await openLaunchStudio(page, 'random_birth', false);
    await expect(page.locator('#launch-pane-random_birth')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Launch Random Birth');

    const dlgBoxRand = await page.locator('#dlg-launch').boundingBox();
    await page.locator('[data-launch-tab="custom_birth"]').click();
    const dlgBoxCustom = await page.locator('#dlg-launch').boundingBox();
    expect(Math.abs((dlgBoxCustom?.height || 0) - (dlgBoxRand?.height || 0)), 'Stitch Launch modal must keep consistent height across tabs').toBeLessThanOrEqual(4);
    await page.locator('[data-launch-tab="random_birth"]').click();

    // 3. Create a brand-new life via #dlg-launch and verify it appears under Other Saved Lives (NOT Current Life Branches)
    await page.locator('#launch-seed-input').fill('2231777');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible();
    await page.locator('[data-settings-tab="tools"]').click();
    await page.locator('#btn-settings-timelines').click();
    await expect(page.locator('#dlg-timelines')).toBeVisible();
    await expect(page.locator('#timeline-modal-list')).toContainText('Current Life Branches');
    await expect(page.locator('#timeline-modal-list')).toContainText('Other Saved Lives');
    const branchSplit = await page.evaluate(() => {
      const wrap = document.getElementById('timeline-modal-list');
      if (!wrap) return { currentCount: 0, otherCount: 0 };
      const lists = wrap.querySelectorAll('.compact-list');
      return {
        currentCount: lists[0] ? lists[0].querySelectorAll('.branch-row').length : 0,
        otherCount: lists[1] ? lists[1].querySelectorAll('.branch-row').length : 0,
      };
    });
    expect(branchSplit.currentCount, 'Brand new life should have 1 branch under Current Life Branches').toBe(1);
    expect(branchSplit.otherCount, 'Previous life must appear under Other Saved Lives').toBeGreaterThanOrEqual(1);
    await page.locator('#dlg-timelines [data-close="dlg-timelines"]').first().click();

    // 4. Fixed 780x620 #dlg-settings: ZERO tab-jump (CLS <= 0.01), ZERO double scrollbars, 3 Price Basis radio cards, working Font Scale
    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible();
    await expect(page.locator('[data-settings-tab="audio"]')).toBeHidden();
    await assertSettingsModalZeroTabJump(page, 'Age gates Settings');

    // Price Basis radio cards in Money tab
    await page.locator('[data-settings-tab="money"]').click();
    await expect(page.locator('#set-pane-money input[name="set_price_basis"]')).toHaveCount(3);
    await page.locator('#set-pane-money input[name="set_price_basis"][value="real_2026"]').check();

    // Font Scale in Appearance tab (100% -> 130% -> 100%)
    await page.locator('[data-settings-tab="appearance"]').click();
    const baseFontPx = await page.evaluate(() => parseFloat(getComputedStyle(document.documentElement).fontSize));
    await page.locator('#set-font-scale').selectOption('130');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    const scaledFontPx = await page.evaluate(() => parseFloat(getComputedStyle(document.documentElement).fontSize));
    expect(scaledFontPx, 'Font Scale 130% must increase root fontSize').toBeGreaterThan(baseFontPx + 2);

    // Restore 100% font scale and nominal price basis cleanly
    await page.locator('#btn-settings').click();
    await page.locator('[data-settings-tab="appearance"]').click();
    await page.locator('#set-font-scale').selectOption('100');
    await page.locator('[data-settings-tab="money"]').click();
    await page.locator('#set-pane-money input[name="set_price_basis"][value="nominal"]').check();
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    await assertNoRawErrorsOrCodes(page, 'End of age gates & settings test');
  });
});
