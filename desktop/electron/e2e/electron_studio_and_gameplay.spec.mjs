import { test, expect } from '@playwright/test';
import {
  launchBirthseedElectron,
  openElectronLaunchStudio,
  dismissInterruptIfOpen,
  assertCleanDialogScrollbars,
} from './helpers/electron_harness.mjs';

test.describe('Electron Custom Birth Studio, 5-Tab Settings Matrix & Interrupts/Autopilot', () => {
  test('4. Custom Birth Studio [F5]: city search, name rolls, wildcard, point-buy sliders, preset save/load/delete & launch', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await openElectronLaunchStudio(page, 'random_birth', false);
      await assertCleanDialogScrollbars(page, 'Launch Studio');

      // Check Random Birth and Scenarios tabs too
      await expect(page.locator('#launch-regions-list .launch-region-card').first()).toBeVisible({ timeout: 8_000 });
      await page.locator('#launch-regions-list .launch-region-card').first().click();

      await page.locator('[data-launch-tab="scenario"]').click();
      await expect(page.locator('#launch-scenarios-list .launch-scenario-card').first()).toBeVisible({ timeout: 8_000 });
      await page.locator('#launch-scenarios-list .launch-scenario-card').first().click();

      // Custom Sandbox Studio — expand all advanced accordions
      await page.locator('[data-launch-tab="custom_birth"]').click();
      const advList = page.locator('#launch-pane-custom_birth .studio-adv-details');
      const advCount = await advList.count();
      for (let i = 0; i < advCount; i++) {
        const det = advList.nth(i);
        if (!(await det.evaluate((el) => el.open))) {
          await det.locator('summary').click();
        }
      }
      await page.locator('#launch-city-search').fill('Zurich');
      await page.waitForTimeout(250);
      await page.locator('#launch-cities-body button').first().click();

      await page.locator('#btn-roll-given').click();
      await page.locator('#btn-roll-surname').click();
      await page.locator('#btn-roll-fullname').click();
      await page.locator('#btn-studio-wildcard').click();
      await page.waitForTimeout(250);

      // Attribute point-buy mode + sliders + reset
      await page.locator('#launch-studio-mode').selectOption('custom');
      await page.locator('#launch-attr-int').fill('14');
      await page.locator('#launch-attr-int').dispatchEvent('input');
      await expect(page.locator('#studio-pointbuy-pill')).toContainText('/');
      await page.locator('#btn-studio-attrs-reset').click();

      // Preset save, reload & delete (no silent skip)
      await page.locator('#studio-preset-name').fill('ElectronTestPreset');
      await page.locator('#btn-studio-preset-save').click();
      const presetOpt = page.locator('#studio-preset-select option', { hasText: 'ElectronTestPreset' });
      await expect(presetOpt.first()).toBeAttached({ timeout: 5_000 });
      const presetVal = await presetOpt.first().getAttribute('value');
      expect(presetVal, 'Saved studio preset must produce an option value').toBeTruthy();
      await page.locator('#studio-preset-select').selectOption(presetVal);
      await page.locator('#btn-studio-preset-delete').click();
      await page.waitForTimeout(250);

      // Reroll seed & launch adult Age 25
      await page.locator('#btn-launch-reroll').click();
      await page.locator('#launch-age-input').fill('25');
      await page.locator('#btn-launch-begin').click();
      await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
      await expect(page.locator('#hud-identity')).toContainText('25', { timeout: 10_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('studio_and_launch');
    }
  });

  test('5. 5-Tab Settings Matrix: themes, font scale, currency, price basis, units, content filter & audio', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 8_000 });
      await assertCleanDialogScrollbars(page, 'Settings 5-tab');

      // Tab 1: Appearance & Language
      await page.locator('[data-settings-tab="appearance"]').click();
      await page.locator('#set-theme').selectOption('light');
      await page.locator('#set-font-scale').selectOption('115');

      // Tab 2: Money & Units
      await page.locator('[data-settings-tab="money"]').click();
      await page.locator('#set-currency').selectOption('eur');
      await page.locator('#set-units').selectOption('imperial');
      await page.locator('input[name="set_price_basis"][value="real_2026"]').check();

      // Tab 3: Gameplay & Pacing
      await page.locator('[data-settings-tab="gameplay"]').click();
      await page.locator('#set-play-speed').selectOption('4');
      await page.locator('#set-content-filter').selectOption('classroom');
      await page.locator('#set-break-reminder').selectOption('60');
      await page.locator('#set-frightening').check();

      // Tab 4: Audio is hidden pending dedicated standalone Soundscape update (UP-02)
      await expect(page.locator('[data-settings-tab="audio"]')).toBeHidden();

      // Tab 5: Tools & Branches (verify buttons present)
      await page.locator('[data-settings-tab="tools"]').click();
      await expect(page.locator('#btn-settings-timelines')).toBeVisible();
      await expect(page.locator('#btn-settings-tools')).toBeVisible();

      await page.locator('#btn-save-settings').click();
      await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 8_000 });
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
      await expect(page.locator('#btn-speed')).toHaveText('4x');

      // Switch to obsidian + standard mode + local currency + nominal cleanly
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
      await page.locator('[data-settings-tab="appearance"]').click();
      await page.locator('#set-theme').selectOption('obsidian');
      await page.locator('#set-font-scale').selectOption('100');
      await page.locator('[data-settings-tab="money"]').click();
      await page.locator('#set-currency').selectOption('local');
      await page.locator('#set-units').selectOption('metric');
      await page.locator('input[name="set_price_basis"][value="nominal"]').check();
      await page.locator('[data-settings-tab="gameplay"]').click();
      await page.locator('#set-content-filter').selectOption('standard');
      await page.locator('#btn-save-settings').click();
      await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'obsidian');
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('settings_matrix');
    }
  });

  test('6. Interrupt Minimize/Reopen banner, Top-Layer Modal Toast Host & Autopilot pass-through', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);

      // Top-Layer Modal Toast Host renders inside dialog[open]
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
      await page.evaluate(async () => {
        const mod = await import('/js/state.js');
        mod.showToast('Electron Top-Layer toast test', true);
      });
      await expect(page.locator('#dlg-settings > .modal-toast-host .toast-err')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

      // Step until a decision interrupt opens -> verify Minimize -> Inspect tabs -> Reopen -> Resolve (no silent skip!)
      // PT-46: #btn-step-12 removed; #btn-step-boundary runs live tick-by-tick simulation until interrupt/milestone
      await expect(page.locator('#btn-step-12')).toHaveCount(0);
      let opened = false;
      for (let i = 0; i < 6; i++) {
        if (!(await page.locator('#btn-step-boundary').evaluate((el) => el.classList.contains('seg-active')))) {
          await page.locator('#btn-step-boundary').click();
        }
        try {
          await page.locator('#dlg-interrupt').waitFor({ state: 'visible', timeout: 4_000 });
          opened = true;
          break;
        } catch {
          if (await page.locator('#btn-step-boundary').evaluate((el) => el.classList.contains('seg-active'))) {
            await page.locator('#btn-step-boundary').click();
          }
          await page.locator('#btn-step-3').click();
          await page.waitForTimeout(400);
          if (await page.locator('#dlg-interrupt').isVisible()) {
            opened = true;
            break;
          }
        }
      }
      expect(opened, 'Electron stepping must trigger a Decision Interrupt modal (no silent skip)').toBe(true);
      const choices = await page.locator('#intr-choices .intr-choice-btn').allInnerTexts();
      expect(choices.length).toBeGreaterThanOrEqual(1);
      for (const c of choices) {
        expect(c).not.toMatch(/[+-]\d+\s*(stress|стресс|health|здоров)/i);
      }
      await page.locator('#btn-intr-minimize').click();
      await expect(page.locator('#dlg-interrupt')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#minimized-decision-banner')).toBeVisible({ timeout: 5_000 });
      if (await page.locator('#tab-money').isVisible()) {
        await page.locator('#tab-money').click();
        await expect(page.locator('#panel-money')).toBeVisible();
      } else {
        await page.locator('#tab-life').click();
        await expect(page.locator('#panel-life')).toBeVisible();
      }
      await page.locator('#btn-reopen-interrupt').click();
      await expect(page.locator('#dlg-interrupt')).toBeVisible({ timeout: 5_000 });
      await dismissInterruptIfOpen(page);

      // Autopilot auto-starts Play & advances ticks through interrupts cleanly, then stops Play BEFORE turning Autopilot off
      for (let i = 0; i < 6; i++) {
        if (((await page.locator('#btn-speed').textContent()) || '').trim() === '16x') break;
        await page.locator('#btn-speed').click();
      }
      const seqBefore = Number((((await page.locator('#footer-seq').textContent()) || '').match(/(\d+)/) || [0, 0])[1]);
      await page.locator('#btn-autopilot').click();
      await expect(page.locator('#btn-autopilot')).toHaveClass(/is-autopilot-active/, { timeout: 5_000 });
      await expect.poll(async () => {
        const t = (await page.locator('#footer-seq').textContent()) || '';
        const m = t.match(/(\d+)/);
        return m ? Number(m[1]) : 0;
      }, { timeout: 15_000 }).toBeGreaterThanOrEqual(seqBefore + 3);

      if ((await page.locator('#lbl-play').textContent()) !== 'Play') {
        await page.locator('#btn-play').click();
        await expect(page.locator('#lbl-play')).toHaveText(/Play|Старт/, { timeout: 5_000 });
      }
      await dismissInterruptIfOpen(page);
      await page.locator('#btn-autopilot').click();
      await expect(page.locator('#btn-autopilot')).not.toHaveClass(/is-autopilot-active/, { timeout: 5_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('interrupts_and_autopilot');
    }
  });
});
