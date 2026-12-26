import { test, expect } from '@playwright/test';
import { join } from 'node:path';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import {
  desktopDir,
  launchBirthseedElectron,
  dismissInterruptIfOpen,
} from './helpers/electron_harness.mjs';

const pkg = JSON.parse(readFileSync(join(desktopDir, 'package.json'), 'utf8'));

test.describe('Electron Desktop Shell, Security, IPC & Cold-Restart Persistence', () => {
  test('1. Frameless chrome, single version badge, OS theme sync, window IPC, outbound network block & bearer auth 401', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, app, pageErrors } = ctx;
    try {
      // Unified 48px Topbar native window controls (UP-03 / UP-04 / PT-37 — folder button relocated into #dlg-save-load)
      await expect(page.locator('#topbar-win-controls')).toBeVisible();
      await expect(page.locator('#desktop-folder-btn')).toBeHidden();
      await page.keyboard.press('F9');
      await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#btn-sl-open-folder')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#ws-status')).toHaveCount(0);
      await expect(page.locator('#btn-hud-hp')).toHaveCount(0);
      await expect(page.locator('#btn-hud-st')).toHaveCount(0);
      await expect(page.locator('#btn-hud-bw')).toHaveCount(0);
      await expect(page.locator('#hud-nw-val')).toHaveCount(0);

      // Single version indicator strictly in #footer-version
      await expect(page.locator('#footer-version')).toHaveText(`Birthseed v${pkg.version}`, { timeout: 10_000 });
      expect((await page.locator('header.topbar').textContent()) || '').not.toMatch(/v\d+\.\d+\.\d+/);
      expect((await page.locator('aside.pane-left').textContent()) || '').not.toMatch(/v\d+\.\d+\.\d+/);

      // OS nativeTheme sync & desktop bridge contract
      const bridgeMeta = await page.evaluate(async () => ({
        platform: window.birthseedDesktop.platform,
        version: window.birthseedDesktop.version,
        hasToken: typeof window.birthseedDesktop.authToken === 'string' && window.birthseedDesktop.authToken.length >= 32,
        nativeTheme: await window.birthseedDesktop.getNativeTheme(),
      }));
      expect(bridgeMeta.hasToken).toBe(true);
      expect(['dark', 'light']).toContain(bridgeMeta.nativeTheme);
      const expectedTheme = bridgeMeta.nativeTheme === 'light' ? 'light' : 'obsidian';
      await expect(page.locator('html')).toHaveAttribute('data-theme', expectedTheme);

      // Window toggle maximize IPC works cleanly without crashing
      await page.evaluate(async () => {
        await window.birthseedDesktop.windowToggleMaximize();
        await window.birthseedDesktop.windowToggleMaximize();
      });

      // Security: loopback-only onBeforeRequest blocks external URLs (zero outbound telemetry)
      const extBlocked = await page.evaluate(async () => {
        try {
          await fetch('https://example.com/');
          return false;
        } catch {
          return true;
        }
      });
      expect(extBlocked, 'External non-loopback fetch must be canceled by Electron session filter').toBe(true);

      // Security: unauthenticated POST /rpc to sidecar MUST return 401
      const unauthStatus = await page.evaluate(async () => {
        const res = await fetch('/rpc', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ jsonrpc: '2.0', id: 999, method: 'session.hello' }),
        });
        return res.status;
      });
      expect(unauthStatus).toBe(401);

      // Main process window security verification
      const isVisible = await app.evaluate(({ BrowserWindow }) => {
        const w = BrowserWindow.getAllWindows()[0];
        return Boolean(w && !w.isDestroyed());
      });
      expect(isVisible).toBe(true);
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('shell_security_ipc');
    }
  });

  test('2. Save (timeline.save) & SQLite state survive full Electron cold restart', async () => {
    const sharedDir = mkdtempSync(join(tmpdir(), 'birthseed-electron-persist-'));
    try {
      // Session 1: Advance ticks, record character name & date, click Save, close Electron completely
      const s1 = await launchBirthseedElectron({ dataDir: sharedDir });
      let savedName = '';
      let savedDate = '';
      try {
        await dismissInterruptIfOpen(s1.page);
        await s1.page.locator('#btn-step-3').click();
        await s1.page.waitForTimeout(350);
        await dismissInterruptIfOpen(s1.page);
        await s1.page.locator('#btn-save').click();
        await expect(s1.page.locator('#lbl-save')).toHaveText(/Saved|Сохранено/, { timeout: 10_000 });
        savedName = ((await s1.page.locator('#dossier-name').textContent()) || '').trim();
        savedDate = ((await s1.page.locator('#hud-date-chip').textContent()) || '').trim();
        expect(savedName.length).toBeGreaterThan(2);
        expect(s1.pageErrors).toEqual([]);
      } finally {
        await s1.close('persist_session1');
      }

      // Session 2: Relaunch Electron against the exact same BIRTHSEED_DATA_DIR and verify saved state loaded
      const s2 = await launchBirthseedElectron({ dataDir: sharedDir });
      try {
        await dismissInterruptIfOpen(s2.page);
        await expect(s2.page.locator('#dossier-name')).toHaveText(savedName, { timeout: 15_000 });
        await expect(s2.page.locator('#hud-date-chip')).toHaveText(savedDate, { timeout: 10_000 });
        expect(s2.pageErrors).toEqual([]);
      } finally {
        await s2.close('persist_session2');
      }
    } finally {
      rmSync(sharedDir, { recursive: true, force: true });
    }
  });

  test('3. Play, Space (post-button-focus & pause), F2 Settings <select> RU/EN switch, /, B, F5, F6 inside Electron', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);

      // Focus a sidebar button, press '.' -> advances +1m cleanly without triggering focused button!
      await page.locator('#btn-view-cashflow').focus();
      const seq0 = (await page.locator('#footer-seq').textContent()) || '';
      await page.keyboard.press('Period');
      await expect(page.locator('#footer-seq')).not.toHaveText(seq0, { timeout: 10_000 });
      await expect(page.locator('#tab-story')).toHaveAttribute('aria-selected', 'true');
      await dismissInterruptIfOpen(page);

      // Space toggles Auto-Play ON, advances ticks, Space pauses Play cleanly (UP-08)
      const seqBeforePlay = (await page.locator('#footer-seq').textContent()) || '';
      await page.keyboard.press('Space');
      await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });
      await expect(page.locator('#footer-seq')).not.toHaveText(seqBeforePlay, { timeout: 12_000 });
      await page.keyboard.press('Space');
      await expect(page.locator('#lbl-play')).toHaveText(/Play|Старт/, { timeout: 5_000 });
      await dismissInterruptIfOpen(page);

      // Start Play again -> press F2 -> Settings opens AND Auto-Play pauses immediately; <select> click stays open!
      await page.click('#btn-play');
      await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
      await expect(page.locator('#lbl-play')).toHaveText(/Play|Старт/, { timeout: 5_000 });

      await page.locator('#set-lang').click();
      await page.locator('#set-lang').selectOption('ru');
      await expect(page.locator('#dlg-settings')).toBeVisible();
      await page.locator('#btn-save-settings').click();
      await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });

      // Global hotkeys in Russian locale: Ctrl+K, ?, B, F5 (Quick Save), F9 (Save/Load), F6 (Timelines)
      await expect(page.locator('#btn-actions')).toBeVisible();
      await page.keyboard.press('Control+KeyK');
      await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

      await page.keyboard.press('Shift+Slash');
      await expect(page.locator('#dlg-shortcuts')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-shortcuts')).toBeHidden({ timeout: 5_000 });

      await page.keyboard.press('KeyB');
      await expect(page.locator('#story-sub-chronicle')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('KeyB');
      await expect(page.locator('#story-sub-book')).toBeVisible({ timeout: 5_000 });

      await page.keyboard.press('F5');
      await expect(page.locator('#lbl-save')).toHaveText(/Saved|Сохранено/, { timeout: 5_000 });

      await page.keyboard.press('F9');
      await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });

      await page.keyboard.press('F6');
      await expect(page.locator('#dlg-timelines')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-timelines')).toBeHidden({ timeout: 5_000 });

      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('hotkeys_and_settings');
    }
  });

  test('4. UP-60: User settings (language, theme, currency, gameplay prefs) persist across full Electron cold restart on new sidecar port', async () => {
    const sharedDir = mkdtempSync(join(tmpdir(), 'birthseed-electron-prefs-persist-'));
    try {
      // Session 1: Change language (ru), theme (obsidian), currency (eur), cadence (12m), storyteller (intense), play speed (4x)
      const s1 = await launchBirthseedElectron({ dataDir: sharedDir });
      let port1 = '';
      try {
        await dismissInterruptIfOpen(s1.page);
        port1 = new URL(s1.page.url()).port;

        await s1.page.keyboard.press('F2');
        await expect(s1.page.locator('#dlg-settings')).toBeVisible({ timeout: 8_000 });
        await s1.page.locator('[data-settings-tab="appearance"]').click();
        await s1.page.locator('#set-lang').selectOption('ru');
        await s1.page.locator('#set-theme').selectOption('obsidian');
        await s1.page.locator('#set-font-scale').selectOption('115');

        await s1.page.locator('[data-settings-tab="money"]').click();
        await s1.page.locator('#set-currency').selectOption('eur');
        await s1.page.locator('#set-units').selectOption('imperial');

        await s1.page.locator('[data-settings-tab="gameplay"]').click();
        await s1.page.locator('#set-play-speed').selectOption('4');
        await s1.page.locator('#set-default-cadence').selectOption('12m');
        await s1.page.locator('#set-storyteller-preset').selectOption('intense');
        await s1.page.locator('#set-pronoun-policy').selectOption('historical');

        await s1.page.locator('#btn-save-settings').click();
        await expect(s1.page.locator('#dlg-settings')).toBeHidden({ timeout: 8_000 });
        await expect(s1.page.locator('html')).toHaveAttribute('data-theme', 'obsidian');
        await expect(s1.page.locator('html')).toHaveAttribute('lang', 'ru');
        await expect(s1.page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });
        expect(s1.pageErrors).toEqual([]);
      } finally {
        await s1.close('prefs_persist_session1');
      }

      // Session 2: Completely restart Electron (fresh Go sidecar process & new random localhost port)
      const s2 = await launchBirthseedElectron({ dataDir: sharedDir });
      try {
        await dismissInterruptIfOpen(s2.page);
        const port2 = new URL(s2.page.url()).port;
        expect(port2).toBeTruthy();
        expect(port2).not.toEqual(port1);

        // Assert language & theme persisted BEFORE opening settings (zero reset on boot)
        await expect(s2.page.locator('html')).toHaveAttribute('data-theme', 'obsidian', { timeout: 10_000 });
        await expect(s2.page.locator('html')).toHaveAttribute('lang', 'ru', { timeout: 10_000 });
        await expect(s2.page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });
        await expect(s2.page.locator('#btn-speed')).toHaveText('4x', { timeout: 10_000 });

        // Open Settings and verify every single persisted control value matches Session 1
        await s2.page.keyboard.press('F2');
        await expect(s2.page.locator('#dlg-settings')).toBeVisible({ timeout: 8_000 });
        await s2.page.locator('[data-settings-tab="appearance"]').click();
        await expect(s2.page.locator('#set-lang')).toHaveValue('ru');
        await expect(s2.page.locator('#set-theme')).toHaveValue('obsidian');
        await expect(s2.page.locator('#set-font-scale')).toHaveValue('115');

        await s2.page.locator('[data-settings-tab="money"]').click();
        await expect(s2.page.locator('#set-currency')).toHaveValue('eur');
        await expect(s2.page.locator('#set-units')).toHaveValue('imperial');

        await s2.page.locator('[data-settings-tab="gameplay"]').click();
        await expect(s2.page.locator('#set-play-speed')).toHaveValue('4');
        await expect(s2.page.locator('#set-default-cadence')).toHaveValue('12m');
        await expect(s2.page.locator('#set-storyteller-preset')).toHaveValue('intense');
        await expect(s2.page.locator('#set-pronoun-policy')).toHaveValue('historical');

        expect(s2.pageErrors).toEqual([]);
      } finally {
        await s2.close('prefs_persist_session2');
      }
    } finally {
      rmSync(sharedDir, { recursive: true, force: true });
    }
  });
});
