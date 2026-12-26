import { test, expect } from './helpers/coverage_fixture.mjs';
import AxeBuilder from '@axe-core/playwright';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  setLanguageViaSettings,
  assertNoOverlapOrClip,
  assertSingleVersionIndicator,
  assertNoRawErrorsOrCodes,
  assertNoTofuGlyphs,
  assertNoDoubleScrollbars,
} from './helpers/workstation_assertions.mjs';

test.describe('Birthseed Next-Gen Workstation WebUI (v2.24.0)', () => {
  test('hydrates 5-group IA, Profile Typology, Cashflow/Tax, Natural Earth World Map, Family Tree, Actions Hub, fluid viewports & 6-theme axe-core', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/?theme=obsidian&lang=en');

    await waitForWorkstationReady(page);
    // Start a deterministic Age 0 life so infant -> adult progressive disclosure checks never depend on prior spec state.
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('0');
    await page.locator('#launch-seed-input').fill('2231000');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await assertSingleVersionIndicator(page, 'Initial EN load');
    await assertNoRawErrorsOrCodes(page, 'Initial EN load');
    await assertNoTofuGlyphs(page, 'Initial EN load');

    // UP-20: simplistic SVG avatar hidden pending dedicated Avatar System update
    await expect(page.locator('#dossier-portrait')).toBeHidden();
    const kinshipText = (await page.locator('#kinship-list').textContent()) || '';
    expect(kinshipText).not.toContain('Grandparent');
    expect(kinshipText).not.toContain('Бабушка / Дедушка');

    // UP-15: Age 0 progressive disclosure hides adult tabs (#tab-money, career, housing, crime)
    await expect(page.locator('#tab-money')).toBeHidden();

    // Step 1 month and verify month indicator increments cleanly.
    const seqBefore = await page.locator('#footer-seq').textContent();
    await page.locator('#btn-step-1').click();
    await expect(page.locator('#footer-seq')).not.toHaveText(seqBefore, { timeout: 10_000 });
    const seqAfterStep = await page.locator('#footer-seq').textContent();

    // Command Palette (#btn-actions) & Keyboard Shortcuts Help Modal (?): clean layout, Space blocked while open.
    await expect(page.locator('#btn-actions')).toBeVisible();
    await page.locator('#foot-btn-help').click();
    await expect(page.locator('#dlg-shortcuts')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Shortcuts modal');
    await page.locator('#dlg-shortcuts-title').click();
    await page.keyboard.press('Space');
    await page.waitForTimeout(250);
    await expect(page.locator('#footer-seq')).toHaveText(seqAfterStep);
    await page.locator('#dlg-shortcuts [data-close="dlg-shortcuts"]').first().click();
    await expect(page.locator('#dlg-shortcuts')).toBeHidden();

    // Group 2: Life -> Profile & Identity + Typology Reflection (Age 0 hides Career & Housing subtabs)
    await page.locator('#tab-life').click();
    await expect(page.locator('#typology-compass-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#typology-compass-card svg[viewBox="0 0 120 120"]')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#bt-reflection-details')).toHaveCount(0);
    await expect(page.locator('[data-life-sub="career"]')).toBeHidden();
    await expect(page.locator('[data-life-sub="housing"]')).toBeHidden();

    // Group 1: Story -> Chronicle, Timeline DAG, Life Book Export Dropdown
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await expect(page.locator('#chronicle-list')).toBeVisible();
    await page.keyboard.press('F6');
    await expect(page.locator('#dlg-timelines')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-timelines')).toBeHidden({ timeout: 5_000 });
    await page.locator('[data-story-sub="book"]').click();
    await page.locator('#btn-export-menu').click();
    await expect(page.locator('#export-dropdown-menu')).toBeVisible();
    await expect(page.locator('#btn-export-pdf')).toBeVisible();
    await page.locator('#btn-export-menu').click();

    // Launch Modal -> Custom Birth Studio (age 28 adult unlock)
    await openLaunchStudio(page, 'custom_birth', true);
    await expect(page.locator('#studio-portrait-preview')).toBeHidden();
    await expect(page.locator('#launch-orientation')).toBeVisible();
    await expect(page.locator('#launch-birth-era option')).toHaveCount(4);
    await page.locator('#btn-roll-fullname').click();
    await expect(page.locator('#launch-given-en')).not.toHaveValue('', { timeout: 5_000 });
    await page.locator('#launch-city-search').fill('Zurich');
    await expect(page.locator('#launch-cities-body')).toContainText('Switzerland', { timeout: 10_000 });
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });

    // Adult Progressive Disclosure: all Life, Money, World & People tabs unlock at Age 28!
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await expect(page.locator('#life-content')).toContainText('Romantic & Sexual Orientation', { timeout: 10_000 });
    await page.locator('#btn-open-bt-reflection').click();
    await page.locator('input[name="bt_pair_0"][value="1"]').check();
    await page.locator('input[name="bt_pair_3"][value="1"]').check();
    await page.locator('#btn-bt-submit').click();
    await expect(page.locator('#typology-compass-card')).toContainText('The Life I Wish For', { timeout: 10_000 });
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#creative-studio-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#inventor-lab-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sports-career-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-open-creator-modal').click();
    await expect(page.locator('#dlg-career-modal')).toBeVisible({ timeout: 5_000 });
    await page.locator('#dlg-career-modal [data-creator-policy="casual"]').click();
    await expect(page.locator('#dlg-career-modal')).toBeHidden({ timeout: 5_000 });
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
    await page.locator('[data-life-sub="health"]').click();
    await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
    await page.locator('[data-life-sub="lifestyle"]').click();
    await expect(page.locator('#lifestyle-tier-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#sanctuary-housing-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="benchmarks"]').click();
    await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });

    // Group 3: Money -> Cashflow SVG Sankey + Tax Drawer, Balance Sheet, Markets, Businesses
    await page.locator('#tab-money').click();
    await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="balance"]').click();
    await expect(page.locator('#money-content .donut-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="markets"]').click();
    await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="businesses"]').click();
    await expect(page.locator('#money-content')).not.toBeEmpty({ timeout: 10_000 });

    // Group 4: World -> Unified World Atlas (186-Country Vector Map), World News (Planners retired per PT-64)
    await page.locator('#tab-world').click();
    await expect(page.locator('#world-content .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#world-content .viz-svg-map .map-country').first()).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('[data-world-sub="planners"]')).toHaveCount(0);
    await page.locator('[data-world-sub="news"]').click();
    await expect(page.locator('#world-content')).not.toBeEmpty({ timeout: 10_000 });

    // Group 5: People & Power -> Relationships & Dating, SVG Family Tree, Civic, Inventory, Legacy & Estate
    await page.locator('#tab-people').click();
    await expect(page.locator('#social-hub-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="kinship"]').click();
    await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="civic"]').click();
    await expect(page.locator('#btn-toggle-politics-career')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-toggle-politics-career').click();
    await expect(page.locator('#civic-parties-table')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#civic-ladder-table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="items"]').click();
    await expect(page.locator('#people-content .card').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="legacy"]').click();
    await expect(page.locator('#people-content')).toContainText('Heirship Regime', { timeout: 10_000 });
    await page.locator('[data-legacy-sub="hof"]').click();
    await expect(page.locator('#people-content .kpi-strip')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#village-diorama-card')).toHaveCount(0);

    // Settings Modal: Content Safety Classroom Filter hides Crime sub-tab + Price Basis radio cards
    await page.locator('#tab-people').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Settings modal');
    await page.locator('[data-settings-tab="gameplay"]').click();
    await page.locator('#set-content-filter').selectOption('classroom');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeHidden({ timeout: 5_000 });

    await page.locator('#btn-settings').click();
    await page.locator('[data-settings-tab="gameplay"]').click();
    await page.locator('#set-content-filter').selectOption('standard');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeVisible({ timeout: 5_000 });

    // Settings -> Tools & Branches -> Replays & Tutorial Spotlight
    await page.locator('#btn-settings').click();
    await page.locator('[data-settings-tab="tools"]').click();
    await page.locator('#btn-settings-tools').click();
    await expect(page.locator('#dlg-tools')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-tools-licenses').click();
    await expect(page.locator('#tools-licenses-out')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-tools-tutorial').click();
    await expect(page.locator('#tutorial-overlay')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-tut-next').click();
    await expect(page.locator('#tutorial-overlay .pill-accent')).toContainText('2 / 8');
    await page.keyboard.press('Escape');
    await expect(page.locator('#tutorial-overlay')).toBeHidden({ timeout: 5_000 });

    // Speed cycle & language switch EN -> RU -> EN via Settings
    await page.locator('#btn-speed').click();
    await page.locator('#tab-story').click();
    await setLanguageViaSettings(page, 'ru');
    await assertNoOverlapOrClip(page, 'RU 1440x900');
    await setLanguageViaSettings(page, 'en');

    // Fluid Zero-Overlap Geometric Gate across desktop, laptop, tablet, mobile viewports
    for (const vp of [
      { width: 1440, height: 900 },
      { width: 1280, height: 800 },
      { width: 1024, height: 768 },
      { width: 768, height: 1024 },
      { width: 390, height: 844 },
    ]) {
      await page.setViewportSize(vp);
      await page.waitForTimeout(100);
      await assertNoOverlapOrClip(page, `EN ${vp.width}x${vp.height}`);
    }
    await page.setViewportSize({ width: 1440, height: 900 });

    // Accessibility audit (zero critical/serious violations across ALL 6 WCAG AA/AAA themes).
    for (const theme of ['obsidian', 'light', 'okabe-ito', 'okabe-ito-light', 'high_contrast', 'high_contrast_light']) {
      await page.goto(`/?theme=${theme}`);
      await waitForWorkstationReady(page);
      const results = await new AxeBuilder({ page }).analyze();
      const blocking = results.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious');
      expect(blocking, `axe violations in ${theme}: ${JSON.stringify(blocking, null, 2)}`).toEqual([]);
    }
  });
});
