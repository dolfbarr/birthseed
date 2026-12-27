import { test, expect } from './helpers/coverage_fixture.mjs';
import path from 'node:path';
import {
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

const SHOTS_DIR = process.env.CAPTURE_V2231_SHOTS_DIR || '';

async function maybeShot(page, filename) {
  if (!SHOTS_DIR) return;
  await page.waitForTimeout(150);
  await page.screenshot({ path: path.join(SHOTS_DIR, filename), fullPage: false });
}

async function sweepAllTabs(page, lang, vpLabel) {
  const check = async (tag) => {
    const label = `${lang.toUpperCase()} ${vpLabel} ${tag}`;
    await assertNoRawErrorsOrCodes(page, label);
    await assertNoRawSnakeCase(page, label);
    await assertNoOverlapOrClip(page, label);
    await assertNoTextOverflowOrMidWordBreak(page, label);
    await assertNoDoubleScrollbars(page, label);
    await assertNoTofuGlyphs(page, label);
    if (lang === 'ru') {
      await assertNoEnglishLeaksInRU(page, label);
    }
  };

  // 1. Story: Life Book (+ Export dropdown), Chronicle, World News, Timelines DAG
  await page.locator('#tab-story').click();
  await page.locator('[data-story-sub="book"]').click();
  await expect(page.locator('#book-article')).toBeVisible({ timeout: 10_000 });
  await page.locator('#btn-export-menu').click();
  await expect(page.locator('#export-dropdown-menu')).toBeVisible();
  await check('Story/Book+Export');
  await page.locator('#btn-export-menu').click();

  await page.locator('[data-story-sub="chronicle"]').click();
  await expect(page.locator('#chronicle-list')).toBeVisible({ timeout: 10_000 });
  await check('Story/Chronicle');
  await expect(page.locator('[data-story-sub="news"]')).toHaveCount(0);

  // 2. Life: Profile, Career, Education, Health & Lifestyle (Load + Dynamic Goal Builder), Housing, Benchmarks
  await page.locator('#tab-life').click();
  await page.locator('[data-life-sub="profile"]').click();
  await expect(page.locator('#typology-compass-card')).toBeVisible({ timeout: 10_000 });
  await expect(page.locator('#typology-compass-card .typo-code-badge').first()).toHaveAttribute('title', /.+/);
  await check('Life/Profile');

  await page.locator('[data-life-sub="career"]').click();
  await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
  await check('Life/Career');

  await page.locator('[data-life-sub="education"]').click();
  await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
  await check('Life/Education');

  await page.locator('[data-life-sub="health"]').click();
  await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
  await check('Life/Health');

  await page.locator('[data-life-sub="lifestyle"]').click();
  await expect(page.locator('#lifestyle-tier-card')).toBeVisible({ timeout: 10_000 });
  await expect(page.locator('#life-rhythm-card')).toBeVisible({ timeout: 10_000 });
  await expect(page.locator('#life-rhythm-card')).toContainText(lang === 'ru' ? 'Нагрузка' : 'Load');
  await check('Life/Lifestyle');

  await page.locator('[data-life-sub="housing"]').click();
  await expect(page.locator('#sanctuary-housing-card')).toBeVisible({ timeout: 10_000 });
  await check('Life/Housing');

  await page.locator('[data-life-sub="benchmarks"]').click();
  await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });
  await check('Life/Benchmarks');

  // 3. Money: Cashflow (Sankey), Balance, Markets, Businesses, Family Office (progressive)
  await page.locator('#tab-money').click();
  for (const sub of ['cashflow', 'balance', 'markets', 'businesses']) {
    const btn = page.locator(`[data-money-sub="${sub}"]`);
    await expect(btn, `Money/${sub} must be visible for adult`).toBeVisible({ timeout: 10_000 });
    await btn.click();
    if (sub === 'markets') {
      await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    } else if (sub === 'cashflow') {
      await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
    } else {
      await expect(page.locator('#money-content')).not.toBeEmpty({ timeout: 10_000 });
    }
    await check(`Money/${sub}`);
  }
  const itemsBtn = page.locator('[data-money-sub="items"]');
  if (await itemsBtn.isVisible()) {
    await itemsBtn.click();
    await expect(page.locator('#money-content .card').first()).toBeVisible({ timeout: 10_000 });
    await check('Money/Items');
  }
  const foBtn = page.locator('[data-money-sub="fo"]');
  if (await foBtn.isVisible()) {
    await foBtn.click();
    await expect(page.locator('#money-content')).not.toBeEmpty({ timeout: 10_000 });
    await check('Money/fo');
  }

  // 4. World: Unified World Atlas (Natural Earth 186-Country Vector Map), Planners, World News & Affairs, Remittances
  await page.locator('#tab-world').click();
  await page.locator('[data-world-sub="map"]').click();
  await expect(page.locator('#world-content .viz-svg-map')).toBeVisible({ timeout: 10_000 });
  const countryPathCount = await page.locator('#world-content .viz-svg-map .map-country').count();
  expect(countryPathCount, 'World Map must render Natural Earth country polygons').toBeGreaterThanOrEqual(160);
  await check('World/Map');

  await expect(page.locator('[data-world-sub="planners"]')).toHaveCount(0);
  for (const sub of ['news']) {
    const btn = page.locator(`[data-world-sub="${sub}"]`);
    await expect(btn, `World/${sub} must be visible`).toBeVisible({ timeout: 10_000 });
    await btn.click();
    await expect(page.locator('#world-content')).not.toBeEmpty({ timeout: 10_000 });
    await check(`World/${sub}`);
  }
  const remitBtn = page.locator('[data-world-sub="remit"]');
  if (await remitBtn.isVisible()) {
    await remitBtn.click();
    await expect(page.locator('#world-content')).not.toBeEmpty({ timeout: 10_000 });
    await check('World/remit');
  }

  // 5. People & Power: Relationships & Dating, Family Tree SVG, Secrets (progressive), Underground, Civic Politics, Inventory, Legacy
  await page.locator('#tab-people').click();
  await page.locator('[data-people-sub="social"]').click();
  await expect(page.locator('#social-hub-panel')).toBeVisible({ timeout: 10_000 });
  await check('People/Social');

  await page.locator('[data-people-sub="kinship"]').click();
  await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
  await check('People/Kinship');

  if (await page.locator('[data-people-sub="secrets"]').isVisible()) {
    await page.locator('[data-people-sub="secrets"]').click();
    await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 10_000 });
    await check('People/Secrets');
  }

  await page.locator('[data-people-sub="crime"]').click();
  await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 10_000 });
  await check('People/Crime');

  await page.locator('[data-people-sub="civic"]').click();
  const polToggle = page.locator('#btn-toggle-politics-career');
  await expect(polToggle).toBeVisible({ timeout: 10_000 });
  if (!(await page.locator('#civic-parties-table').isVisible())) {
    await polToggle.click();
  }
  await expect(page.locator('#civic-parties-table')).toBeVisible({ timeout: 10_000 });
  await expect(page.locator('#civic-ladder-table')).toBeVisible({ timeout: 10_000 });
  await check('People/Civic');

  await page.locator('[data-people-sub="legacy"]').click();
  await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 10_000 });
  await check('People/Legacy');
}

test.describe('Full 5-Tab EN/RU Matrix, Dual Viewports & v2.23.1 Visual Verification Captures', () => {
  test('sweeps all 5 tabs and subtabs in EN & RU at 1280x800 and 1024x768 with zero leaks/errors and captures verification screenshots', async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=ru');
    await waitForWorkstationReady(page);
    await assertSingleVersionIndicator(page, 'RU Light 1280x800');

    // Create a rich adult life (age 28) in RU Light Editorial so every panel (Politics, Lifestyle, Family Tree, World Map) has real data.
    await page.locator('#btn-main-menu').click();
    await expect(page.locator('#main-menu-overlay')).toBeVisible();
    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible();
    await page.locator('[data-launch-tab="custom_birth"]').click();
    await page.locator('#launch-pane-custom_birth .studio-adv-details summary').first().click();
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#launch-seed-input').fill('22312026');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Advance 3 months so Chronicle & Trend have lively data.
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(350);
    await dismissInterruptIfOpen(page);

    // Capture 01_main_chronicle_ru.png
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await expect(page.locator('#btn-add-note')).toBeVisible();
    await maybeShot(page, '01_main_chronicle_ru.png');

    // Capture 02_world_map_natural_earth_ru.png
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await expect(page.locator('#world-content .viz-svg-map .map-country').first()).toBeVisible({ timeout: 10_000 });
    await maybeShot(page, '02_world_map_natural_earth_ru.png');

    // Capture 04_shortcuts_help_ru.png & verify RU L10n on #dlg-shortcuts
    await page.locator('#foot-btn-help').click();
    await expect(page.locator('#dlg-shortcuts')).toBeVisible();
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-shortcuts');
    await maybeShot(page, '04_shortcuts_help_ru.png');
    await page.locator('#dlg-shortcuts [data-close="dlg-shortcuts"]').first().click();

    // Gate 4 (UP-61): Verify #dlg-actions (Command Palette) & #dlg-save-load in RU
    await page.keyboard.press('/');
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-actions');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    await page.keyboard.press('F9');
    await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-save-load');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });

    // Capture 05_settings_5tab_ru.png & sweep all Settings tabs + #dlg-tools in RU with zero tab-jump (CLS <= 0.01)
    await page.locator('#btn-settings').click();
    await assertSettingsModalZeroTabJump(page, 'RU Settings 1280x800');
    for (const sTab of ['appearance', 'gameplay', 'money', 'tools']) {
      await page.locator(`[data-settings-tab="${sTab}"]`).click();
      await assertNoDoubleScrollbars(page, `Settings RU ${sTab}`);
      await assertNoTextOverflowOrMidWordBreak(page, `Settings RU ${sTab}`);
      await assertNoEnglishLeaksInRU(page, `RU #dlg-settings/${sTab}`);
      if (sTab === 'money') {
        await maybeShot(page, '05_settings_5tab_ru.png');
      }
    }
    await page.locator('#btn-settings-tools').click();
    await expect(page.locator('#dlg-tools')).toBeVisible({ timeout: 10_000 });
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-tools');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-tools')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    // Capture 06_life_profile_and_lifestyle_ru.png (Lifestyle showing Living Standard & Load)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="lifestyle"]').click();
    await expect(page.locator('#lifestyle-tier-card')).toBeVisible({ timeout: 10_000 });
    await maybeShot(page, '06_life_profile_and_lifestyle_ru.png');

    // Capture 07_politics_and_family_ru.png (Civic & Politics with live query.civic parties & office ladder)
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="civic"]').click();
    await expect(page.locator('#btn-toggle-politics-career')).toBeVisible({ timeout: 10_000 });
    if (!(await page.locator('#civic-parties-table').isVisible())) {
      await page.locator('#btn-toggle-politics-career').click();
    }
    await expect(page.locator('#civic-parties-table')).toBeVisible({ timeout: 10_000 });
    await maybeShot(page, '07_politics_and_family_ru.png');

    // Capture 08_random_birth_compact_ru.png & verify all 3 #dlg-launch tabs (including expanded Custom Sandbox) in RU
    await page.locator('#btn-main-menu').click();
    await expect(page.locator('#main-menu-overlay')).toBeVisible();
    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible();
    await page.locator('[data-launch-tab="random_birth"]').click();
    await expect(page.locator('#launch-pane-random_birth')).toBeVisible();
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-launch/random_birth');
    await maybeShot(page, '08_random_birth_compact_ru.png');
    await page.locator('[data-launch-tab="custom_birth"]').click();
    await expect(page.locator('#launch-pane-custom_birth')).toBeVisible();
    const advDet = page.locator('#launch-pane-custom_birth .studio-adv-details').first();
    if (!(await advDet.evaluate((el) => el.open))) {
      await advDet.locator('summary').click();
    }
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-launch/custom_birth');
    await page.locator('[data-launch-tab="scenario"]').click();
    await expect(page.locator('#launch-pane-scenario')).toBeVisible();
    await assertNoEnglishLeaksInRU(page, 'RU #dlg-launch/scenario');
    await page.locator('#dlg-launch [data-close="dlg-launch"]').first().click();

    // Full RU 1280x800 5-tab sweep
    await sweepAllTabs(page, 'ru', '1280x800');

    // Capture 03_decision_interrupt_modal_ru.png (step until a decision interrupt modal appears)
    if (SHOTS_DIR) {
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="chronicle"]').click();
      let gotInterrupt = false;
      for (let i = 0; i < 8; i++) {
        await page.locator('#btn-step-boundary').click();
        await page.waitForTimeout(350);
        if (await page.locator('#dlg-interrupt').isVisible()) {
          gotInterrupt = true;
          break;
        }
      }
      if (!gotInterrupt) {
        for (let i = 0; i < 12; i++) {
          await page.locator('#btn-step-3').click();
          await page.waitForTimeout(250);
          if (await page.locator('#dlg-interrupt').isVisible()) {
            gotInterrupt = true;
            break;
          }
        }
      }
      if (gotInterrupt) {
        await maybeShot(page, '03_decision_interrupt_modal_ru.png');
        await page.keyboard.press('1');
        await expect(page.locator('#dlg-interrupt')).toBeHidden({ timeout: 8_000 });
      }
    }

    // Compact laptop 1024x768 RU check
    await page.setViewportSize({ width: 1024, height: 768 });
    await page.locator('#tab-story').click();
    await assertNoOverlapOrClip(page, 'RU 1024x768 Story');
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await assertNoOverlapOrClip(page, 'RU 1024x768 World Map');

    // Switch to EN + Obsidian Dark for 09_main_obsidian_dark_en.png & full EN sweep
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=obsidian&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);
    await assertSingleVersionIndicator(page, 'EN Obsidian 1280x800');
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await maybeShot(page, '09_main_obsidian_dark_en.png');

    await sweepAllTabs(page, 'en', '1280x800');

    // Compact laptop 1024x768 EN check
    await page.setViewportSize({ width: 1024, height: 768 });
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await assertNoOverlapOrClip(page, 'EN 1024x768 Money');
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="civic"]').click();
    await assertNoOverlapOrClip(page, 'EN 1024x768 Civic');
  });
});
