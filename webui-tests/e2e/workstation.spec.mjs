import { test, expect } from './helpers/coverage_fixture.mjs';
import AxeBuilder from '@axe-core/playwright';
import {
  waitForWorkstationReady,
  setLanguageViaSettings,
  assertNoOverlapOrClip,
  assertSingleVersionIndicator,
  assertNoRawErrorsOrCodes,
  assertNoTofuGlyphs,
  assertNoDoubleScrollbars,
} from './helpers/workstation_assertions.mjs';

test.describe('Birthseed Next-Gen Workstation WebUI (v2.23.1)', () => {
  test('hydrates 5-group IA, Profile Typology, Cashflow/Tax, Natural Earth World Map, Family Tree, Actions Hub, fluid viewports & 6-theme axe-core', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/?theme=obsidian&lang=en');

    await waitForWorkstationReady(page);
    // Start a deterministic Age 0 life so infant -> adult progressive disclosure checks never depend on prior spec state.
    await page.locator('#btn-launch').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 10_000 });
    await page.locator('#launch-age-input').fill('0');
    await page.locator('#launch-seed-input').fill('2231000');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await assertSingleVersionIndicator(page, 'Initial EN load');
    await assertNoRawErrorsOrCodes(page, 'Initial EN load');
    await assertNoTofuGlyphs(page, 'Initial EN load');

    await expect(page.locator('#dossier-portrait svg')).toBeVisible({ timeout: 5_000 });
    const kinshipText = (await page.locator('#kinship-list').textContent()) || '';
    expect(kinshipText).not.toContain('Grandparent');
    expect(kinshipText).not.toContain('Бабушка / Дедушка');

    // Step 1 month and verify month indicator increments cleanly.
    const seqBefore = await page.locator('#footer-seq').textContent();
    await page.locator('#btn-step-1').click();
    await expect(page.locator('#footer-seq')).not.toHaveText(seqBefore, { timeout: 10_000 });
    const seqAfterStep = await page.locator('#footer-seq').textContent();

    // Actions Command Center: structured preview card (zero raw JSON), Space blocked while open.
    await page.locator('#btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Actions modal');
    await page.locator('#cmd-search').fill('set_focus');
    await page.locator('#cmd-list .cmd-item').first().click();
    await expect(page.locator('#cmd-schema-form [data-sf-name]')).toHaveCount(1, { timeout: 5_000 });
    await expect(page.locator('#cmd-preview-box .preview-card')).toBeVisible({ timeout: 5_000 });
    await page.locator('#dlg-actions-title').click();
    await page.keyboard.press('Space');
    await page.waitForTimeout(250);
    await expect(page.locator('#footer-seq')).toHaveText(seqAfterStep);
    await page.locator('#dlg-actions [data-close="dlg-actions"]').click();
    await expect(page.locator('#dlg-actions')).toBeHidden();

    // Group 2: Life -> Profile & Identity + Typology Reflection + sub-tabs
    await page.locator('#tab-life').click();
    await expect(page.locator('#typology-compass-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#typology-compass-card svg[viewBox="0 0 120 120"]')).toBeVisible({ timeout: 5_000 });
    await page.locator('#bt-reflection-details summary').click();
    await page.locator('input[name="bt_pair_0"][value="1"]').check();
    await page.locator('input[name="bt_pair_3"][value="1"]').check();
    await page.locator('#btn-bt-submit').click();
    await expect(page.locator('#typology-compass-card')).toContainText('The Life I Wish For', { timeout: 10_000 });
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 10_000 });
    // Progressive disclosure: Creative & Media Studio unlocks at age 16+.
    await expect(page.locator('#creative-studio-panel')).toHaveCount(0);
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#life-content table').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="health"]').click();
    await expect(page.locator('#lifestyle-tier-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#life-rhythm-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#agency-wishes-vows-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#personal-rituals-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#passion-collections-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#sanctuary-housing-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sanctuary-homestead-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="benchmarks"]').click();
    await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });

    // Group 3: Money -> Cashflow Waterfall + Tax, Balance Sheet, Markets, FO, Planners, SFC Ledger
    await page.locator('#tab-money').click();
    await expect(page.locator('#money-content .waterfall-list')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#money-content')).toContainText('Progressive Income Tax', { timeout: 10_000 });
    await page.locator('[data-money-sub="balance"]').click();
    await expect(page.locator('#money-content .donut-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="markets"]').click();
    await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="fo"]').click();
    await expect(page.locator('#money-content')).toContainText(/Family Office/i, { timeout: 10_000 });
    await page.locator('[data-money-sub="planners"]').click();
    await expect(page.locator('#money-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="ledger"]').click();
    await expect(page.locator('#money-content')).toContainText(/VERIFIED OK|Сбалансировано/i, { timeout: 10_000 });

    // Group 4: World -> Natural Earth 186-Country Vector Map, Macro Table, Mobility, Geopolitics, Remittances
    await page.locator('#tab-world').click();
    await expect(page.locator('#world-content .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#world-content .viz-svg-map .map-country').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="macro"]').click();
    await expect(page.locator('#world-content table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="mobility"]').click();
    await expect(page.locator('#world-content')).toContainText('Passports', { timeout: 10_000 });
    await page.locator('[data-world-sub="geo"]').click();
    await expect(page.locator('#world-content table').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="remit"]').click();
    await expect(page.locator('#world-content table').first()).toBeVisible({ timeout: 10_000 });

    // Group 5: People & Power -> Relationships & Dating (default), Family Tree, Secrets, Underground, Civic, Inventory, Legacy & Estate
    await page.locator('#tab-people').click();
    await expect(page.locator('#social-hub-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="kinship"]').click();
    await expect(page.locator('#people-content')).toContainText(/Family Tree/i, { timeout: 10_000 });
    await page.locator('[data-people-sub="secrets"]').click();
    await expect(page.locator('#people-content')).toContainText(/Secrets|Vulnerabilities/i, { timeout: 10_000 });
    await page.locator('[data-people-sub="civic"]').click();
    await expect(page.locator('#civic-parties-table')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#civic-ladder-table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="items"]').click();
    await expect(page.locator('#garage-motorsport-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="legacy"]').click();
    await expect(page.locator('#people-content')).toContainText('Heirship Regime', { timeout: 10_000 });
    await page.locator('[data-legacy-sub="hof"]').click();
    await expect(page.locator('#village-diorama-card')).toBeVisible({ timeout: 10_000 });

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
    await page.locator('#btn-launch').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#studio-portrait-preview svg')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#launch-orientation')).toBeVisible();
    await expect(page.locator('#launch-birth-era option')).toHaveCount(4);
    await page.locator('#btn-roll-fullname').click();
    await expect(page.locator('#launch-given-en')).not.toHaveValue('', { timeout: 5_000 });
    await page.locator('#launch-city-search').fill('Zurich');
    await expect(page.locator('#launch-cities-body')).toContainText('CHE', { timeout: 10_000 });
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });

    // Adult Progressive Disclosure: Orientation visible + Creative Studio, Inventor's Lab & Pro Sports unlock
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await expect(page.locator('#life-content')).toContainText('Romantic & Sexual Orientation', { timeout: 10_000 });
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#creative-studio-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#inventor-lab-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sports-career-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('#creative-studio-panel [data-creator-policy="casual"]').click();
    await expect(page.locator('#creative-studio-panel [data-creator-policy="casual"]')).toHaveClass(/cmd-primary/, { timeout: 10_000 });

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
