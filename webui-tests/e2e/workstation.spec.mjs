import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

async function assertFluidNoOverlap(page, label) {
  const report = await page.evaluate(() => {
    const overflowX = document.documentElement.scrollWidth - window.innerWidth;
    const checkPairs = (selector) => {
      const els = Array.from(document.querySelectorAll(selector)).filter((el) => {
        const st = getComputedStyle(el);
        const r = el.getBoundingClientRect();
        return st.display !== 'none' && st.visibility !== 'hidden' && r.width > 1 && r.height > 1;
      });
      const overlaps = [];
      for (let i = 0; i < els.length; i++) {
        const a = els[i].getBoundingClientRect();
        for (let j = i + 1; j < els.length; j++) {
          const b = els[j].getBoundingClientRect();
          const ix = Math.min(a.right, b.right) - Math.max(a.left, b.left);
          const iy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
          if (ix > 2 && iy > 2) {
            overlaps.push(`${els[i].id || els[i].textContent?.trim().slice(0, 16)} <> ${els[j].id || els[j].textContent?.trim().slice(0, 16)} (${Math.round(ix)}x${Math.round(iy)})`);
          }
        }
      }
      return overlaps;
    };
    const spark = document.getElementById('svg-chart-wrap');
    const sparkH = spark ? spark.getBoundingClientRect().height : 0;
    return {
      overflowX,
      topbarOverlaps: checkPairs('.topbar button, .topbar .hud-chip'),
      tabOverlaps: checkPairs('#primary-tablist .center-tab'),
      sparkH,
    };
  });
  expect(report.overflowX, `${label}: horizontal overflow ${report.overflowX}px`).toBeLessThanOrEqual(2);
  expect(report.topbarOverlaps, `${label}: topbar overlaps`).toEqual([]);
  expect(report.tabOverlaps, `${label}: tab overlaps`).toEqual([]);
  expect(report.sparkH, `${label}: left-rail sparkline should stay compact`).toBeLessThanOrEqual(150);
}

test.describe('Birthseed Next-Gen Workstation WebUI (v2.7.0)', () => {
  test('hydrates 5-group IA, Profile Orientation, Cashflow/Tax, World Map, Family Tree, Actions preview, fluid viewports & 6-theme axe-core', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/');

    await expect(page.locator('#ws-status')).toHaveText('WS: LIVE', { timeout: 10_000 });
    await expect(page.locator('#dossier-name')).not.toHaveText('--');
    await expect(page.locator('#dossier-portrait svg')).toBeVisible({ timeout: 5_000 });
    const kinshipText = (await page.locator('#kinship-list').textContent()) || '';
    expect(kinshipText).not.toContain('Grandparent');
    expect(kinshipText).not.toContain('Бабушка / Дедушка');
    const seqBefore = await page.locator('#footer-seq').textContent();

    // Advance 1 month and verify month indicator increments cleanly.
    await page.locator('#btn-step-1').click();
    await expect(page.locator('#footer-seq')).not.toHaveText(seqBefore, { timeout: 10_000 });
    const seqAfterStep = await page.locator('#footer-seq').textContent();

    // Actions Command Center: typed schema form, structured preview card (zero raw JSON), Space blocked while open.
    await page.locator('#btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible();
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

    // Group 2: Life -> Profile & Identity (Orientation + Biological Sex + Gender) & sub-tabs
    await page.locator('#tab-life').click();
    await expect(page.locator('#life-content')).toContainText('Romantic & Sexual Orientation', { timeout: 10_000 });
    await expect(page.locator('#typology-compass-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#typology-compass-card svg[viewBox="0 0 120 120"]')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#btn-export-life-album')).toBeVisible({ timeout: 5_000 });
    await page.locator('#bt-reflection-details summary').click();
    await page.locator('input[name="bt_pair_0"][value="1"]').check();
    await page.locator('input[name="bt_pair_3"][value="1"]').check();
    await page.locator('#btn-bt-submit').click();
    await expect(page.locator('#typology-compass-card')).toContainText('The Life I Wish For', { timeout: 10_000 });
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#life-content table').first()).toBeVisible({ timeout: 10_000 });
    // Progressive disclosure: Creative & Media Studio unlocks at age 16+.
    await expect(page.locator('#creative-studio-panel')).toHaveCount(0);
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#life-content table').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="health"]').click();
    await expect(page.locator('#life-content')).toContainText('Lifestyle Tier', { timeout: 10_000 });
    await expect(page.locator('#life-rhythm-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#agency-wishes-vows-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#personal-rituals-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#passion-collections-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sanctuary-housing-card')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sanctuary-homestead-card')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-life-sub="benchmarks"]').click();
    await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });

    // Group 3: Money -> Cashflow Waterfall + Progressive Tax, Balance Sheet Donut + Loans, Markets + Bonds, FO, Planners, SFC Ledger
    await page.locator('#tab-money').click();
    await expect(page.locator('#money-content .waterfall-list')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#money-content')).toContainText('Progressive Income Tax', { timeout: 10_000 });
    await page.locator('[data-money-sub="balance"]').click();
    await expect(page.locator('#money-content .donut-svg')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="markets"]').click();
    await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="fo"]').click();
    await expect(page.locator('#money-content')).toContainText('FAMILY OFFICE', { timeout: 10_000 });
    await page.locator('[data-money-sub="planners"]').click();
    await expect(page.locator('#money-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-money-sub="ledger"]').click();
    await expect(page.locator('#money-content')).toContainText('VERIFIED OK', { timeout: 10_000 });

    // Group 4: World -> Interactive 186-Country Vector Map, Macro Table, Mobility, Geopolitics, Remittances
    await page.locator('#tab-world').click();
    await expect(page.locator('#world-content .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="macro"]').click();
    await expect(page.locator('#world-content table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="mobility"]').click();
    await expect(page.locator('#world-content')).toContainText('Passports', { timeout: 10_000 });
    await page.locator('[data-world-sub="geo"]').click();
    await expect(page.locator('#world-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-world-sub="remit"]').click();
    await expect(page.locator('#world-content table')).toBeVisible({ timeout: 10_000 });

    // Group 5: People & Power -> 5-Tier Family Tree, Secrets, Crime, Civic, Items, Legacy & Estate
    await page.locator('#tab-people').click();
    await expect(page.locator('#people-content')).toContainText('5-Generation Family Tree', { timeout: 10_000 });
    await page.locator('[data-people-sub="secrets"]').click();
    await expect(page.locator('#people-content')).toContainText('OWN VULNERABILITIES', { timeout: 10_000 });
    await page.locator('[data-people-sub="crime"]').click();
    await expect(page.locator('#people-content')).toContainText('Illicit Heat', { timeout: 10_000 });
    await expect(page.locator('#regulated-gambling-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="civic"]').click();
    await expect(page.locator('#people-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-people-sub="items"]').click();
    await expect(page.locator('#people-content')).toContainText('ACQUISITION CATALOG', { timeout: 10_000 });
    await expect(page.locator('#garage-motorsport-panel')).toBeVisible({ timeout: 10_000 });
    if (process.env.CAPTURE_V2130_SHOT) {
      await page.screenshot({ path: process.env.CAPTURE_V2130_SHOT, fullPage: false });
    }
    await page.locator('[data-people-sub="legacy"]').click();
    await expect(page.locator('#people-content')).toContainText('Heirship Regime', { timeout: 10_000 });
    await page.locator('[data-legacy-sub="hof"]').click();
    await expect(page.locator('#village-diorama-card')).toBeVisible({ timeout: 10_000 });

    // Group 1: Story -> Chronicle, World News, Timeline DAG, Life Book
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await expect(page.locator('#chronicle-list')).toBeVisible();
    await page.locator('[data-story-sub="dag"]').click();
    await expect(page.locator('#story-dag-wrap .viz-svg-dag')).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-story-sub="book"]').click();

    // Launch Modal -> v2.16.0 Custom Birth Studio (Portrait preview, Name dice, Wildcard Roll, 186-Country Explorer, 4 Birth Eras)
    await page.locator('#btn-launch').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#studio-portrait-preview svg')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#launch-orientation')).toBeVisible();
    await expect(page.locator('#launch-birth-era option')).toHaveCount(4);
    await expect(page.locator('#launch-multiple-birth')).toBeVisible();
    await expect(page.locator('#launch-family-structure')).toBeVisible();
    await page.locator('#btn-roll-fullname').click();
    await expect(page.locator('#launch-given-en')).not.toHaveValue('', { timeout: 5_000 });
    if (process.env.CAPTURE_V2160_STUDIO_SHOT) {
      await page.screenshot({ path: process.env.CAPTURE_V2160_STUDIO_SHOT, fullPage: false });
    }
    await page.locator('#launch-city-search').fill('Zurich');
    await expect(page.locator('#launch-cities-body')).toContainText('CHE', { timeout: 10_000 });
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });

    // Adult Progressive Disclosure: Creative Studio, Inventor's Lab & Pro/Combat Sports unlock inside Life -> Career
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#creative-studio-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#inventor-lab-panel')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#sports-career-panel')).toBeVisible({ timeout: 10_000 });
    await page.locator('#creative-studio-panel [data-creator-policy="casual"]').click();
    await expect(page.locator('#creative-studio-panel [data-creator-policy="casual"]')).toHaveClass(/cmd-primary/, { timeout: 10_000 });
    if (process.env.CAPTURE_V2100_SHOT) {
      await page.screenshot({ path: process.env.CAPTURE_V2100_SHOT, fullPage: false });
    }
    if (process.env.CAPTURE_V2120_SHOT) {
      await page.locator('#inventor-lab-panel').scrollIntoViewIfNeeded();
      await page.screenshot({ path: process.env.CAPTURE_V2120_SHOT, fullPage: false });
    }

    // Settings Modal: Content Safety Classroom Filter hides Crime sub-tab
    await page.locator('#tab-people').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible();
    await page.locator('#set-content-filter').selectOption('classroom');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeHidden({ timeout: 5_000 });
    await page.locator('#btn-settings').click();
    await page.locator('#set-content-filter').selectOption('standard');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('[data-people-sub="crime"]')).toBeVisible({ timeout: 5_000 });
    await page.locator('#tab-story').click();

    // Replays & Offline Tools Modal (Open-Data Licenses + v2.14.0 Interactive Spotlight Tutorial)
    await page.locator('#btn-tools').click();
    await expect(page.locator('#dlg-tools')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-tools-licenses').click();
    await expect(page.locator('#tools-licenses-out')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-tools-tutorial').click();
    await expect(page.locator('#tutorial-overlay')).toBeVisible({ timeout: 10_000 });
    if (process.env.CAPTURE_V2140_TUTORIAL_SHOT) {
      await page.screenshot({ path: process.env.CAPTURE_V2140_TUTORIAL_SHOT, fullPage: false });
    }
    await page.locator('#btn-tut-next').click();
    await expect(page.locator('#tutorial-overlay .pill-accent')).toContainText('2 / 8');
    await page.keyboard.press('Escape');
    await expect(page.locator('#tutorial-overlay')).toBeHidden({ timeout: 5_000 });

    // v2.14.0 Price Basis Toggle (Nominal <-> Real 2026), 1x-16x Speed Cycle & Procedural Audio Mute
    await page.locator('#btn-price-basis').click();
    await expect(page.locator('#btn-price-basis')).toContainText('2026', { timeout: 5_000 });
    await page.locator('#btn-speed').click();
    await page.locator('#btn-audio-mute').click();
    if (process.env.CAPTURE_V2140_CHARTS_SHOT) {
      await page.locator('#tab-money').click();
      await page.waitForTimeout(150);
      await page.screenshot({ path: process.env.CAPTURE_V2140_CHARTS_SHOT, fullPage: false });
      await page.locator('#tab-story').click();
    }
    await page.locator('#btn-price-basis').click();

    // Language toggle EN -> RU -> EN (zero Russian calques)
    await page.locator('#btn-lang').click();
    await expect(page.locator('#lbl-dossier')).toHaveText('Персонаж', { timeout: 10_000 });
    await expect(page.locator('#lbl-tab-money')).toHaveText('Деньги', { timeout: 10_000 });
    await assertFluidNoOverlap(page, 'RU 1440x900');
    await page.locator('#btn-lang').click();
    await expect(page.locator('#lbl-dossier')).toHaveText('Character', { timeout: 10_000 });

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
      await assertFluidNoOverlap(page, `EN ${vp.width}x${vp.height}`);
    }
    await page.setViewportSize({ width: 1440, height: 900 });

    // Accessibility audit (zero critical/serious violations across ALL 6 WCAG AA/AAA themes).
    for (const theme of ['obsidian', 'light', 'okabe-ito', 'okabe-ito-light', 'high_contrast', 'high_contrast_light']) {
      await page.goto(`/?theme=${theme}`);
      await expect(page.locator('#ws-status')).toHaveText('WS: LIVE', { timeout: 10_000 });
      const results = await new AxeBuilder({ page }).analyze();
      const blocking = results.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious');
      expect(blocking, `axe violations in ${theme}: ${JSON.stringify(blocking, null, 2)}`).toEqual([]);
    }
  });
});
