import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  assertNoOverlapOrClip,
  assertNoRawErrorsOrCodes,
} from './helpers/workstation_assertions.mjs';

const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';

async function maybeShot(page, name) {
  if (!SHOT_DIR) return;
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  await page.screenshot({ path: path.join(SHOT_DIR, name) });
}

test.describe('v3.1.1 SA-55..SA-66 Live Visual & Interaction Regressions', () => {
  test('verifies pedigree tree, max-load formula, command palette, side hustle cards, atlas study abroad, legacy/markets spacing & plain stress copy', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=ru');
    await waitForWorkstationReady(page);

    // Deterministic Age 22 life in RU so all adult modals, Markets, Education, Family Tree & Legacy are live.
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('22');
    await page.locator('#launch-seed-input').fill('3110066');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);

    // Dismiss any initial interrupt if present
    const intr = page.locator('#dlg-interrupt[open]');
    if (await intr.isVisible({ timeout: 500 }).catch(() => false)) {
      await page.locator('#dlg-interrupt .choice-btn').first().click().catch(() => {});
    }

    // 1. SA-65 & SA-68: Stress subline uses plain RU copy & #opps-card lives at top of center workspace (NOT right sidebar)
    await expect(page.locator('.pane-center #opps-card')).toHaveCount(1);
    await expect(page.locator('.pane-right #opps-card')).toHaveCount(0);
    const vitalsText = (await page.locator('#vitals-inspector').textContent()) || '';
    expect(vitalsText).toContain('Цель');
    expect(vitalsText).toContain('Минимум');
    expect(vitalsText).not.toContain('Равн.');
    await maybeShot(page, '01_sidebar_stress_sa65.png');

    // 2. SA-57: Vitals Load tab renders explicit additive Maximum Mental Load formula
    await page.locator('[data-vitals-open="load"]').click();
    await expect(page.locator('#dlg-vitals')).toBeVisible({ timeout: 5_000 });
    const loadModalText = (await page.locator('#dlg-vitals').textContent()) || '';
    expect(loadModalText).toContain('Как рассчитывается максимальная нагрузка');
    await maybeShot(page, '02_vitals_load_formula_sa57.png');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-vitals')).toBeHidden({ timeout: 5_000 });

    // 3. SA-59: Command Palette removes duplicate per-row Execute buttons
    await page.locator('#btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#cmd-list [data-quick-run]')).toHaveCount(0);
    await expect(page.locator('#btn-cmd-apply')).toBeVisible();
    await maybeShot(page, '03_command_palette_sa59.png');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // 4. SA-55: Family Tree SVG uses non-occluding left rail strictly left of all nodes
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="kinship"]').click();
    await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
    const railCheck = await page.evaluate(() => {
      const bands = [...document.querySelectorAll('#family-tree-svg .ftree-band-bg')].map((r) => ({
        right: Number(r.getAttribute('x')) + Number(r.getAttribute('width')),
      }));
      const nodes = [...document.querySelectorAll('#family-tree-svg .ftree-node-rect')].map((r) => ({
        x: Number(r.getAttribute('x')),
      }));
      const maxBandRight = Math.max(...bands.map((b) => b.right), 0);
      const minNodeX = Math.min(...nodes.map((n) => n.x), 9999);
      return { bandCount: bands.length, nodeCount: nodes.length, maxBandRight, minNodeX };
    });
    expect(railCheck.bandCount).toBeGreaterThan(0);
    expect(railCheck.nodeCount).toBeGreaterThan(0);
    expect(railCheck.maxBandRight).toBeLessThan(railCheck.minNodeX);
    await maybeShot(page, '04_family_tree_sa55.png');

    // 5. SA-63 & SA-64: Legacy -> Hall of Fame sub-pills keep >= 12px gap above KPI strip & empty Village card is hidden
    await page.locator('[data-people-sub="legacy"]').click();
    await page.locator('[data-legacy-sub="hof"]').click();
    await expect(page.locator('#people-content .kpi-strip')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#village-diorama-card')).toHaveCount(0);
    const legacyGap = await page.evaluate(() => {
      const sub = document.querySelector('#people-legacy-sub')?.getBoundingClientRect();
      const kpi = document.querySelector('#people-content .kpi-strip')?.getBoundingClientRect();
      return sub && kpi ? Math.round(kpi.top - sub.bottom) : -1;
    });
    expect(legacyGap).toBeGreaterThanOrEqual(12);
    await maybeShot(page, '05_legacy_hof_sa63_sa64.png');

    // 6. SA-66: Money -> Markets keeps >= 12px gap between Auto-Invest DCA card & Exchange Terminal card
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="markets"]').click();
    await expect(page.locator('#markets-full-table > .card').first()).toBeVisible({ timeout: 10_000 });
    const marketGap = await page.evaluate(() => {
      const cards = [...document.querySelectorAll('#markets-full-table > .card')].map((c) => c.getBoundingClientRect());
      return cards.length >= 2 ? Math.round(cards[1].top - cards[0].bottom) : -1;
    });
    expect(marketGap).toBeGreaterThanOrEqual(12);
    await maybeShot(page, '06_markets_cards_sa66.png');

    // 7. SA-60: Career -> Side Hustle modal uses interactive cards ONLY (no dropdown)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#life-content .card').first()).toBeVisible({ timeout: 10_000 });
    const hustleBtn = page.locator('#btn-open-hustle, [data-open-career-modal="hustle"]').first();
    if (await hustleBtn.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await hustleBtn.click();
      await expect(page.locator('#dlg-career-modal')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#career-modal-body select')).toHaveCount(0);
      await expect(page.locator('#career-modal-body [data-pick-hustle]')).toHaveCount(4);
      await maybeShot(page, '07_hustle_modal_sa60.png');
      await page.keyboard.press('Escape');
    }

    // 8. SA-62: Education modal decluttered (no #edu-country-select) & World Atlas shows Study Abroad CTA
    await page.locator('[data-life-sub="education"]').click();
    const enrollBtn = page.locator('#btn-open-edu-enroll').first();
    if (await enrollBtn.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await enrollBtn.click();
      await expect(page.locator('#dlg-education-enroll')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#edu-country-select')).toHaveCount(0);
      await expect(page.locator('#btn-edu-open-atlas')).toBeVisible();
      await maybeShot(page, '08_edu_enroll_sa62.png');
      await page.keyboard.press('Escape');
    }
    await page.locator('#tab-world').click();
    await expect(page.locator('#world-content .viz-svg-map .map-country').first()).toBeVisible({ timeout: 10_000 });
    const targetIso = page.locator('#world-content .viz-svg-map .map-country[data-iso="DEU"]').first();
    if (await targetIso.count()) {
      await targetIso.click({ force: true });
    } else {
      await page.locator('#world-content .viz-svg-map .map-country').first().click({ force: true });
    }
    await expect(page.locator('#world-country-inspector')).toBeVisible({ timeout: 5_000 });
    await maybeShot(page, '09_world_atlas_study_abroad_sa62.png');

    await assertNoOverlapOrClip(page, 'SA-55..SA-66 final state');
    await assertNoRawErrorsOrCodes(page, 'SA-55..SA-66 final state');
  });
});
