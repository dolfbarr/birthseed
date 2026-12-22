import { test, expect } from '@playwright/test';
import {
  launchBirthseedElectron,
  dismissInterruptIfOpen,
  assertCleanDialogScrollbars,
} from './helpers/electron_harness.mjs';

test.describe('Electron Custom Birth Studio, 5-Tab Settings Matrix & Interrupts/Autopilot', () => {
  test('4. Custom Birth Studio [F5]: city search, name rolls, wildcard, point-buy sliders, preset save/load/delete & launch', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);
      await page.keyboard.press('F5');
      await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
      await assertCleanDialogScrollbars(page, 'Launch Studio');

      // Check Random Birth and Scenarios tabs too
      await page.locator('[data-launch-tab="random_birth"]').click();
      await expect(page.locator('#launch-regions-list .launch-region-card').first()).toBeVisible({ timeout: 8_000 });
      await page.locator('#launch-regions-list .launch-region-card').first().click();

      await page.locator('[data-launch-tab="scenario"]').click();
      await expect(page.locator('#launch-scenarios-list .launch-scenario-card').first()).toBeVisible({ timeout: 8_000 });
      await page.locator('#launch-scenarios-list .launch-scenario-card').first().click();

      // Custom Sandbox Studio
      await page.locator('[data-launch-tab="custom_birth"]').click();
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

      // Preset save, reload & delete
      await page.locator('#studio-preset-name').fill('ElectronTestPreset');
      await page.locator('#btn-studio-preset-save').click();
      await page.waitForTimeout(300);
      const presetOpt = page.locator('#studio-preset-select option', { hasText: 'ElectronTestPreset' });
      const presetVal = await presetOpt.first().getAttribute('value');
      if (presetVal) {
        await page.locator('#studio-preset-select').selectOption(presetVal);
        await page.locator('#btn-studio-preset-delete').click();
        await page.waitForTimeout(250);
      }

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

      // Tab 4: Audio
      await page.locator('[data-settings-tab="audio"]').click();
      await page.locator('#set-audio-enabled').check();
      await page.locator('#set-audio-master').fill('70');
      await page.locator('#set-audio-music').fill('40');
      await page.locator('#set-audio-sfx').fill('50');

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

      // Step until a decision interrupt opens -> verify Minimize -> Inspect Money tab -> Reopen -> Resolve!
      await page.locator('#btn-step-boundary').click();
      let opened = false;
      for (let i = 0; i < 6; i++) {
        await page.waitForTimeout(450);
        if (await page.locator('#dlg-interrupt').isVisible()) {
          opened = true;
          break;
        }
        await page.locator('#btn-step-12').click();
      }
      if (opened) {
        const choices = await page.locator('#intr-choices .intr-choice-btn').allInnerTexts();
        for (const c of choices) {
          expect(c).not.toMatch(/[+-]\d+\s*(stress|стресс|health|здоров)/i);
        }
        await page.locator('#btn-intr-minimize').click();
        await expect(page.locator('#dlg-interrupt')).toBeHidden({ timeout: 5_000 });
        await expect(page.locator('#minimized-decision-banner')).toBeVisible({ timeout: 5_000 });
        await page.locator('#tab-money').click();
        await expect(page.locator('#panel-money')).toBeVisible();
        await page.locator('#btn-reopen-interrupt').click();
        await expect(page.locator('#dlg-interrupt')).toBeVisible({ timeout: 5_000 });
        await dismissInterruptIfOpen(page);
      }

      // Autopilot auto-starts Play & advances ticks through interrupts cleanly, then stops Play BEFORE turning Autopilot off
      for (let i = 0; i < 6; i++) {
        if (((await page.locator('#btn-speed').textContent()) || '').trim() === '16x') break;
        await page.locator('#btn-speed').click();
      }
      const seqBefore = Number((((await page.locator('#footer-seq').textContent()) || '').match(/(\d+)/) || [0, 0])[1]);
      await page.locator('#btn-autopilot').click();
      await expect(page.locator('#btn-autopilot')).toHaveClass(/cmd-primary/, { timeout: 5_000 });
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
      await expect(page.locator('#btn-autopilot')).not.toHaveClass(/cmd-primary/, { timeout: 5_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('interrupts_and_autopilot');
    }
  });
});
