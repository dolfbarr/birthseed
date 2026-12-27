import { test, expect } from './helpers/coverage_fixture.mjs';
import fs from 'node:fs';
import path from 'node:path';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  setLanguageViaSettings,
  assertNoDoubleScrollbars,
  assertNoRawErrorsOrCodes,
  assertNoEnglishLeaksInRU,
  assertNoRawSnakeCase,
  assertNoOverlapOrClip,
  assertSingleVersionIndicator,
  assertNoTofuGlyphs,
  assertNoTextOverflowOrMidWordBreak,
  assertSettingsModalZeroTabJump,
} from './helpers/workstation_assertions.mjs';

test.describe('v3.0.0 Full-Lifecycle E2E, Stitch Panels, CLS & RU Overflow Gate (AUD-20 / UP-10 / UP-21)', () => {
  test('Main Menu -> Random Birth -> Save/Load -> Edu/Career -> Sankey -> World Atlas -> Person Dossier & Family Tree -> Ctrl+K -> Vitals [W] -> Fixed Settings', async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en&menu=1');
    await waitForWorkstationReady(page);

    // 1. Editorial Main Menu Overlay -> Random Birth launch
    await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 8_000 });
    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
    await page.locator('[data-launch-tab="random_birth"]').click();
    await expect(page.locator('#launch-pane-random_birth')).toBeVisible();
    await page.locator('#launch-seed-input').fill('30001001');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Quick Save (#btn-save) & Save/Load Manager (F9 -> #dlg-save-load)
    await page.locator('#btn-save').click();
    await expect(page.locator('#lbl-save')).toHaveText(/Saved|Сохранено/, { timeout: 8_000 });
    await page.keyboard.press('F9');
    await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Save/Load Manager');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });

    // Start an Age 24 adult life to exercise all unlocked adult panels deterministically
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('24');
    await page.locator('#launch-cash-input').fill('30000');
    await page.locator('#launch-seed-input').fill('30002400');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Step 3 months so Chronicle & Cashflow have rich live entries
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(300);
    await dismissInterruptIfOpen(page);

    // 2. Education Modal & Career
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#btn-open-edu-enroll')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-open-edu-enroll').click();
    await expect(page.locator('#dlg-education-enroll')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Education Enrollment Modal');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-education-enroll')).toBeHidden({ timeout: 5_000 });

    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#btn-toggle-job-search')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-toggle-job-search').click();
    await page.locator('#btn-step-1').click();
    await page.waitForTimeout(300);
    await dismissInterruptIfOpen(page);
    await expect(page.locator('#life-content')).toContainText(/Job Search Active|Поиск работы активен/, { timeout: 10_000 });

    // 3. Money -> Cashflow SVG Sankey
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
    await assertNoOverlapOrClip(page, 'v3.0.0 Money/Cashflow Sankey');
    await assertNoTextOverflowOrMidWordBreak(page, 'v3.0.0 Money/Cashflow Sankey');

    // 4. Unified World Atlas (Natural Earth 186-Country Vector Map + Inspector)
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await expect(page.locator('.world-atlas-grid .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('.world-atlas-inspector')).toBeVisible({ timeout: 10_000 });
    const polyCount = await page.locator('.world-atlas-grid .viz-svg-map .map-country').count();
    expect(polyCount, 'Unified World Atlas must render >=160 country polygons').toBeGreaterThanOrEqual(160);
    await page.locator('[data-map-ov="inflation"]').click();
    await page.locator('[data-map-ov="gdp"]').click();
    await assertNoOverlapOrClip(page, 'v3.0.0 World Atlas');

    // 5. People & Power -> Relationships, Person Dossier Modal & Interactive SVG Family Tree
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="social"]').click();
    await expect(page.locator('#social-hub-panel')).toBeVisible({ timeout: 10_000 });

    await page.locator('[data-people-sub="kinship"]').click();
    await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-ftree-zoom="in"]').click();
    await page.locator('[data-ftree-zoom="reset"]').click();

    // Open Person Dossier (#dlg-person-detail) from a live relative node or close-bond row
    const dossierTrigger = page.locator('[data-open-dossier]').first();
    await expect(dossierTrigger, 'Must have at least one clickable Person Dossier trigger').toBeVisible({ timeout: 8_000 });
    await dossierTrigger.click();
    await expect(page.locator('#dlg-person-detail')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Person Dossier Modal');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-person-detail')).toBeHidden({ timeout: 5_000 });

    // 6. Command Palette via Ctrl+K (#dlg-actions)
    await page.keyboard.press('Control+KeyK');
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Command Palette Ctrl+K');
    await page.keyboard.press('Control+KeyK');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // 7. Vitals & Wellbeing Inspector via [W] (#dlg-vitals)
    await page.keyboard.press('KeyW');
    await expect(page.locator('#dlg-vitals')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Vitals Inspector [W]');
    const vitalTabs = page.locator('#dlg-vitals [data-vitals-tab]');
    const vitalTabCount = await vitalTabs.count();
    expect(vitalTabCount, 'Vitals Inspector must expose multi-tab navigation').toBeGreaterThanOrEqual(4);
    for (let i = 0; i < vitalTabCount; i++) {
      await vitalTabs.nth(i).click();
      await assertNoDoubleScrollbars(page, `Vitals Inspector tab ${i}`);
    }
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-vitals')).toBeHidden({ timeout: 5_000 });

    // 8. Fixed 780x620 Settings Modal — zero tab-jump CLS <= 0.01 (EN & RU)
    await page.keyboard.press('F2');
    await assertSettingsModalZeroTabJump(page, 'v3.0.0 EN Settings');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    // Switch to RU and verify zero English leaks, zero RU text overflow/mid-word-break, and zero Settings tab-jump
    await setLanguageViaSettings(page, 'ru');
    await page.keyboard.press('F2');
    await assertSettingsModalZeroTabJump(page, 'v3.0.0 RU Settings');
    await assertNoEnglishLeaksInRU(page, 'v3.0.0 RU Settings');
    await assertNoTextOverflowOrMidWordBreak(page, 'v3.0.0 RU Settings');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await assertNoEnglishLeaksInRU(page, 'v3.0.0 RU Chronicle');
    await assertNoTextOverflowOrMidWordBreak(page, 'v3.0.0 RU Chronicle');
    await assertSingleVersionIndicator(page, 'v3.0.0 RU Chronicle');
    await assertNoRawErrorsOrCodes(page, 'v3.0.0 RU Chronicle');
    await assertNoRawSnakeCase(page, 'v3.0.0 RU Chronicle');
    await assertNoTofuGlyphs(page, 'v3.0.0 RU Chronicle');

    // Restore EN cleanly for downstream specs
    await setLanguageViaSettings(page, 'en');
  });

  test('Captures v3.0.0 Visual Verification Gate screenshots across 1280x800 & 1024x768, Light + Obsidian Dark, EN + RU (when CAPTURE_V300_SHOTS_DIR is set)', async ({ page }) => {
    const outDir = process.env.CAPTURE_V300_SHOTS_DIR || '';
    if (!outDir) return;
    test.setTimeout(180_000);
    fs.mkdirSync(outDir, { recursive: true });

    const snap = async (name) => {
      await page.waitForTimeout(200);
      await page.screenshot({ path: path.join(outDir, name), fullPage: false });
    };

    const runMatrix = async (theme, lang, vp) => {
      const tag = `${theme}_${lang}_${vp.width}x${vp.height}`;
      await page.setViewportSize(vp);
      await page.goto(`/?theme=${theme}&lang=${lang}`);
      await waitForWorkstationReady(page);
      await dismissInterruptIfOpen(page);

      if (vp.width === 1280) {
        // Fresh adult life once per theme+lang so all panels have live rich data
        await openLaunchStudio(page, 'custom_birth', true);
        await page.locator('#launch-age-input').fill('26');
        await page.locator('#launch-cash-input').fill('40000');
        await page.locator('#launch-seed-input').fill('30002600');
        await page.locator('#btn-launch-begin').click();
        await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
        await waitForWorkstationReady(page);
        await dismissInterruptIfOpen(page);
        await page.locator('#btn-step-3').click();
        await page.waitForTimeout(300);
        await dismissInterruptIfOpen(page);

        // 1. Main Menu Overlay
        await page.locator('#btn-main-menu').click();
        await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 5_000 });
        await snap(`01_main_menu_${tag}.png`);
        await page.locator('#btn-menu-continue').click();
        await expect(page.locator('#main-menu-overlay')).toBeHidden({ timeout: 5_000 });
      }

      // 2. Core Shell + Graded Chronicle
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="chronicle"]').click();
      await expect(page.locator('#chronicle-list')).toBeVisible({ timeout: 10_000 });
      await assertNoOverlapOrClip(page, `Shot Chronicle ${tag}`);
      await assertNoTextOverflowOrMidWordBreak(page, `Shot Chronicle ${tag}`);
      if (lang === 'ru') await assertNoEnglishLeaksInRU(page, `Shot Chronicle ${tag}`);
      await snap(`02_chronicle_${tag}.png`);

      // 3. Cashflow Sankey
      await page.locator('#tab-money').click();
      await page.locator('[data-money-sub="cashflow"]').click();
      await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
      await assertNoOverlapOrClip(page, `Shot Sankey ${tag}`);
      if (lang === 'ru') await assertNoEnglishLeaksInRU(page, `Shot Sankey ${tag}`);
      await snap(`03_cashflow_sankey_${tag}.png`);

      // 4. Unified World Atlas
      await page.locator('#tab-world').click();
      await page.locator('[data-world-sub="map"]').click();
      await expect(page.locator('.world-atlas-grid .viz-svg-map')).toBeVisible({ timeout: 10_000 });
      await assertNoOverlapOrClip(page, `Shot Atlas ${tag}`);
      if (lang === 'ru') await assertNoEnglishLeaksInRU(page, `Shot Atlas ${tag}`);
      await snap(`04_world_atlas_${tag}.png`);

      // 5. Relationships + Interactive SVG Family Tree
      await page.locator('#tab-people').click();
      await page.locator('[data-people-sub="kinship"]').click();
      await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
      await assertNoOverlapOrClip(page, `Shot FamilyTree ${tag}`);
      if (lang === 'ru') await assertNoEnglishLeaksInRU(page, `Shot FamilyTree ${tag}`);
      await snap(`05_family_tree_${tag}.png`);

      // 6. Fixed Settings Modal
      if (vp.width === 1280) {
        await page.keyboard.press('F2');
        await assertSettingsModalZeroTabJump(page, `Shot Settings ${tag}`);
        if (lang === 'ru') await assertNoEnglishLeaksInRU(page, `Shot Settings ${tag}`);
        await snap(`06_settings_${tag}.png`);
        await page.keyboard.press('Escape');
        await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
      }
    };

    for (const theme of ['light', 'obsidian']) {
      for (const lang of ['en', 'ru']) {
        await runMatrix(theme, lang, { width: 1280, height: 800 });
        await runMatrix(theme, lang, { width: 1024, height: 768 });
      }
    }
  });
});
