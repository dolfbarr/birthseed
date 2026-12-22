import { test, expect, _electron as electron } from '@playwright/test';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const desktopDir = join(__dirname, '..');
const pkg = JSON.parse(readFileSync(join(desktopDir, 'package.json'), 'utf8'));

test('Electron desktop shell launches pure-Go sidecar, enforces single version badge & frameless chrome, supports Save/Play & OS theme sync, and exits cleanly', async () => {
  const dataDir = mkdtempSync(join(tmpdir(), 'birthseed-electron-e2e-'));
  try {
    const app = await electron.launch({
      ...(process.env.BIRTHSEED_ELECTRON_EXECUTABLE_PATH
        ? { executablePath: process.env.BIRTHSEED_ELECTRON_EXECUTABLE_PATH }
        : {}),
      args: [join(desktopDir, 'dist', 'main.js')],
      env: {
        ...process.env,
        BIRTHSEED_DATA_DIR: dataDir,
      },
    });
    const page = await app.firstWindow();
    await page.waitForSelector('#hud-identity', { timeout: 20_000 });
    await expect(page.locator('#dossier-name')).not.toHaveText('--', { timeout: 15_000 });

    // 1. Frameless desktop chrome tokens & zero legacy clutter
    await expect(page.locator('#desktop-titlebar')).toBeVisible();
    await expect(page.locator('#desktop-folder-btn')).toBeVisible();
    await expect(page.locator('#ws-status')).toHaveCount(0);
    await expect(page.locator('#btn-hud-hp')).toHaveCount(0);
    await expect(page.locator('#btn-hud-st')).toHaveCount(0);
    await expect(page.locator('#btn-hud-bw')).toHaveCount(0);
    await expect(page.locator('#hud-nw-val')).toHaveCount(0);

    // 2. Single version badge strictly in #footer-version (zero version in Electron titlebar or Left Sidebar)
    await expect(page.locator('#footer-version')).toHaveText(`Birthseed v${pkg.version}`, { timeout: 10_000 });
    const titlebarText = (await page.locator('#desktop-titlebar').textContent()) || '';
    expect(titlebarText).not.toMatch(/v\d+\.\d+\.\d+/);
    const leftText = (await page.locator('aside.pane-left').textContent()) || '';
    expect(leftText).not.toMatch(/v\d+\.\d+\.\d+/);

    // 3. OS nativeTheme sync with WebUI data-theme
    const nativeMode = await page.evaluate(async () => {
      return window.birthseedDesktop.getNativeTheme();
    });
    expect(['dark', 'light']).toContain(nativeMode);
    const expectedTheme = nativeMode === 'light' ? 'light' : 'obsidian';
    await expect(page.locator('html')).toHaveAttribute('data-theme', expectedTheme);

    // 4. Working Save (#btn-save) through authenticated loopback RPC
    await page.click('#btn-save');
    await expect(page.locator('#toast-bar .toast-ok').last()).toContainText(/Saved|Сохранено/, { timeout: 10_000 });

    // 5. Working Play (#btn-play) advances simulation cleanly and pauses cleanly
    const seqBefore = (await page.locator('#footer-seq').textContent()) || '';
    await page.click('#btn-play');
    await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });
    await expect(page.locator('#footer-seq')).not.toHaveText(seqBefore, { timeout: 12_000 });

    // 6. Global Hotkeys inside Electron BrowserWindow (Space pauses Play, F2 opens Settings & <select> stays open, / opens Actions, F5 opens New Life)
    await page.keyboard.press('Space');
    await expect(page.locator('#lbl-play')).toHaveText(/Play|Старт/, { timeout: 5_000 });

    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.locator('#set-lang').click();
    await page.locator('#set-lang').selectOption('ru');
    await expect(page.locator('#dlg-settings')).toBeVisible();
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });

    await page.keyboard.press('Slash');
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    await page.keyboard.press('F5');
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 5_000 });

    await app.close();
  } finally {
    rmSync(dataDir, { recursive: true, force: true });
  }
});
