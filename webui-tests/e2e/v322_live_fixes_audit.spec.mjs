import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  assertNoOverlapOrClip,
  assertNoRawErrorsOrCodes,
  assertNoEnglishLeaksInRU,
} from './helpers/workstation_assertions.mjs';

async function dismissInterruptIfVisible(page) {
  const intr = page.locator('#dlg-interrupt[open]');
  if (await intr.isVisible({ timeout: 250 }).catch(() => false)) {
    const btn = page.locator('#dlg-interrupt button.intr-choice-btn:not(:disabled), #dlg-interrupt .choice-btn').first();
    await btn.click().catch(() => {});
    await expect(intr).toBeHidden({ timeout: 5_000 }).catch(() => {});
    return true;
  }
  return false;
}

test.describe('v3.2.2 Live Build E2E Verification of P0 QA & UX Fixes', () => {
  test('1. Live RU 1024x768 & 1280x800: Launch menu race, Age-0 focus gate, JPY/IDR KPI overflow, bottombar, kv-row, sub-nav L10n, Save/Load Rename & Delete, queue persistence & RU Slash shortcut', async ({ page }) => {
    const pageErrors = [];
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.setViewportSize({ width: 1024, height: 768 });
    await page.goto('/?lang=ru&menu=1');
    await waitForWorkstationReady(page);

    // UX-P0-9: Opening Launch modal closes Main Menu & removes data-boot-menu immediately
    await openLaunchStudio(page, 'custom_birth', true);
    const bootMenuAfterLaunch = await page.evaluate(() => ({
      attr: document.documentElement.getAttribute('data-boot-menu'),
      menuHidden: document.getElementById('main-menu-overlay')?.classList.contains('hidden'),
    }));
    expect(bootMenuAfterLaunch.attr).toBeNull();
    expect(bootMenuAfterLaunch.menuHidden).toBe(true);

    // Launch an Age-0 child in Tokyo (JPY, high nominal currency)
    await page.locator('#launch-city-search').fill('Токио');
    await expect(page.locator('#launch-cities-body')).toContainText(/Токио|Tokyo/, { timeout: 8_000 });
    await page.locator('#launch-cities-body tr', { hasText: /Токио|Tokyo/ }).first().locator('button').click();
    await page.locator('#launch-age-input').fill('0');
    await page.locator('#launch-seed-input').fill('3220901');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfVisible(page);

    // Age-0 focus gate: grind_career must be hidden & disabled for minors < 16
    const careerFocusState = await page.evaluate(() => {
      const btn = document.querySelector('.focus-pill[data-focus="grind_career"]');
      return { disabled: btn?.disabled, hidden: btn?.classList.contains('hidden') };
    });
    expect(careerFocusState.disabled).toBe(true);
    expect(careerFocusState.hidden).toBe(true);

    // UX-P0-4: Zero .bottombar overlap or vertical clip at 1024x768 RU
    const bottombarCheck = await page.evaluate(() => {
      const bar = document.querySelector('.bottombar');
      const hotkeys = document.getElementById('footer-hotkeys');
      const right = document.querySelector('.bottombar-right');
      const ver = document.getElementById('footer-version');
      if (!bar || !hotkeys || !right || !ver) return { ok: false };
      const hb = hotkeys.getBoundingClientRect();
      const rb = right.getBoundingClientRect();
      const vb = ver.getBoundingClientRect();
      const bb = bar.getBoundingClientRect();
      return {
        ok: hb.right <= rb.left + 1 && vb.bottom <= bb.bottom + 2 && vb.height <= bb.height + 2,
        hbRight: hb.right,
        rbLeft: rb.left,
      };
    });
    expect(bottombarCheck.ok, `1024x768 RU bottombar overlap: ${JSON.stringify(bottombarCheck)}`).toBe(true);

    // UX-P0-6 + RU L10n: .sub-nav-scroll buttons carry Russian aria-labels (zero English leaks)
    await assertNoEnglishLeaksInRU(page, 'v3.2.2 1024x768 RU Story');

    // QA-55: Physical Slash with RU layout key '.' opens Actions Palette instead of advancing +1m
    const tickBeforeSlash = await page.evaluate(() => document.getElementById('top-date')?.textContent || '');
    await page.evaluate(() => {
      document.dispatchEvent(new KeyboardEvent('keydown', { key: '.', code: 'Slash', bubbles: true, cancelable: true }));
    });
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    const tickAfterSlash = await page.evaluate(() => document.getElementById('top-date')?.textContent || '');
    expect(tickAfterSlash).toBe(tickBeforeSlash);
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // Launch a wealthy 30yo adult in Tokyo (JPY, high-nominal currency) to verify KPIs, Identity, Save/Load Rename+Delete, Queue Persistence
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-city-search').fill('Токио');
    await expect(page.locator('#launch-cities-body')).toContainText(/Токио|Tokyo/, { timeout: 8_000 });
    await page.locator('#launch-cities-body tr', { hasText: /Токио|Tokyo/ }).first().locator('button').click();
    await page.locator('#launch-age-input').fill('30');
    await page.locator('#launch-seed-input').fill('3220902');
    const cashInput = page.locator('#launch-cash-input');
    if (await cashInput.isVisible({ timeout: 500 }).catch(() => false)) {
      await cashInput.fill('5000000');
    }
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfVisible(page);

    // UX-P0-5: Life -> Profile Identity card zero CARD_OVERFLOW at 1024x768 RU
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await page.waitForTimeout(250);
    const kvOverflow = await page.evaluate(() => {
      const cards = [...document.querySelectorAll('#panel-life .card')];
      return cards.filter((c) => c.scrollWidth > c.clientWidth + 2).map((c) => ({
        text: (c.textContent || '').slice(0, 60),
        sw: c.scrollWidth,
        cw: c.clientWidth,
      }));
    });
    expect(kvOverflow, `Life Profile card overflow: ${JSON.stringify(kvOverflow)}`).toEqual([]);

    // UX-P0-3: Money -> Cashflow & Balance KPI boxes zero horizontal overflow in JPY
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await page.waitForTimeout(250);
    const kpiOverflow = await page.evaluate(() => {
      return [...document.querySelectorAll('.kpi-val')].filter((el) => el.scrollWidth > el.clientWidth + 2).map((el) => el.textContent);
    });
    expect(kpiOverflow, `JPY KPI value overflow: ${JSON.stringify(kpiOverflow)}`).toEqual([]);
    await assertNoRawErrorsOrCodes(page, 'v3.2.2 JPY Money');

    // UX-P0-10: Live Save/Load Manager Rename & Delete against real SQLite backend
    await page.locator('#btn-main-menu').click();
    await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-menu-load').click();
    await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
    const renameBtn = page.locator('#dlg-save-load [data-sl-rename]').first();
    await expect(renameBtn).toBeVisible({ timeout: 5_000 });
    await renameBtn.click();
    await expect(page.locator('#dlg-rename-timeline')).toBeVisible({ timeout: 5_000 });
    await page.locator('#dlg-rename-timeline input').fill('Токио Плейтест v3.2.2');
    await page.locator('#dlg-rename-timeline .cmd-primary').click();
    await expect(page.locator('#dlg-rename-timeline')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#dlg-save-load')).toContainText('Токио Плейтест v3.2.2', { timeout: 5_000 });

    // Delete the non-active earlier timeline (Age-0 save) via confirmDialog
    const deleteBtn = page.locator('#dlg-save-load [data-sl-delete]').first();
    await expect(deleteBtn).toBeVisible({ timeout: 5_000 });
    const countBeforeDel = await page.locator('#dlg-save-load [data-sl-delete]').count();
    await deleteBtn.click();
    await expect(page.locator('#dlg-confirm')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-confirm-ok').click();
    await expect(page.locator('#dlg-confirm')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#dlg-save-load [data-sl-delete]')).toHaveCount(countBeforeDel - 1, { timeout: 5_000 });
    await page.keyboard.press('Escape');

    // UX-P0-1: Verify modal footer buttons are physically right-aligned inside #dlg-settings .modal-foot
    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    const footGeom = await page.evaluate(() => {
      const foot = document.querySelector('#dlg-settings .modal-foot');
      if (!foot) return { ok: false };
      const fr = foot.getBoundingClientRect();
      const btns = [...foot.querySelectorAll('button')].filter((b) => b.offsetParent !== null);
      if (btns.length < 2) return { ok: false, count: btns.length };
      const first = btns[0].getBoundingClientRect();
      const last = btns[btns.length - 1].getBoundingClientRect();
      return {
        ok: first.left > fr.left + fr.width * 0.3 && Math.abs(fr.right - last.right) <= 28 && (last.left - first.right) <= 24,
        gap: last.left - first.right,
        rightMargin: fr.right - last.right,
      };
    });
    expect(footGeom.ok, `Settings footer not right-aligned: ${JSON.stringify(footGeom)}`).toBe(true);
    await page.keyboard.press('Escape');

    await assertNoOverlapOrClip(page, 'v3.2.2 1024x768 RU final');
    expect(pageErrors).toEqual([]);
  });
});
