import { expect, _electron as electron } from '@playwright/test';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
export const desktopDir = join(__dirname, '..', '..');

let covSeq = 0;

export async function launchBirthseedElectron({ dataDir, extraEnv = {} } = {}) {
  const ownsDir = !dataDir;
  const dir = dataDir || mkdtempSync(join(tmpdir(), 'birthseed-electron-e2e-'));
  const mainCovDir = process.env.ELECTRON_MAIN_COV_DIR;
  if (mainCovDir) {
    mkdirSync(mainCovDir, { recursive: true });
  }
  const app = await electron.launch({
    ...(process.env.BIRTHSEED_ELECTRON_EXECUTABLE_PATH
      ? { executablePath: process.env.BIRTHSEED_ELECTRON_EXECUTABLE_PATH }
      : {}),
    args: [join(desktopDir, 'dist', 'main.js')],
    env: {
      ...process.env,
      BIRTHSEED_DATA_DIR: dir,
      ...(mainCovDir ? { NODE_V8_COVERAGE: mainCovDir } : {}),
      ...extraEnv,
    },
  });
  const page = await app.firstWindow();
  const pageErrors = [];
  page.on('pageerror', (err) => pageErrors.push(String(err)));

  const covDir = process.env.JS_COVERAGE_DIR;
  let covStarted = false;
  if (covDir && page.coverage) {
    mkdirSync(covDir, { recursive: true });
    await page.coverage.startJSCoverage({ resetOnNavigation: false });
    covStarted = true;
  }

  await page.waitForSelector('#hud-identity', { timeout: 25_000 });
  await expect(page.locator('#dossier-name')).not.toHaveText('--', { timeout: 20_000 });
  await expect(page.locator('#hud-identity')).not.toHaveText('Loading…', { timeout: 20_000 });

  async function close(label = 'electron') {
    if (covStarted) {
      try {
        const entries = await page.coverage.stopJSCoverage();
        const safe = String(label).replace(/[^a-zA-Z0-9_-]+/g, '_').slice(0, 48);
        writeFileSync(join(covDir, `elec_${++covSeq}_${safe}.json`), JSON.stringify(entries), 'utf8');
      } catch {
        // Ignore if window already closed by test
      }
      covStarted = false;
    }
    await app.close();
    if (ownsDir) {
      rmSync(dir, { recursive: true, force: true });
    }
  }

  return { app, page, dataDir: dir, pageErrors, close };
}

export async function dismissInterruptIfOpen(page) {
  for (let i = 0; i < 6; i++) {
    const dlg = page.locator('#dlg-interrupt');
    if (await dlg.isVisible()) {
      const enabledBtn = dlg.locator('.intr-choice-btn:not([disabled])').first();
      if (await enabledBtn.count()) {
        await enabledBtn.click();
      } else {
        await page.keyboard.press('1');
      }
      await page.waitForTimeout(300);
    } else {
      break;
    }
  }
}

export async function startCustomAdultLife(page, { age = '25', cash = '', seed = '22312500' } = {}) {
  await dismissInterruptIfOpen(page);
  await page.keyboard.press('F5');
  await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
  await page.locator('[data-launch-tab="custom_birth"]').click();
  await expect(page.locator('#launch-cities-body tr').first()).toBeVisible({ timeout: 12_000 });
  await page.locator('#launch-age-input').fill(String(age));
  if (cash !== '') {
    await page.locator('#launch-cash-input').fill(String(cash));
  }
  await page.locator('#launch-seed-input').fill(String(seed));
  await page.locator('#btn-launch-begin').click();
  await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 20_000 });
  await expect(page.locator('#dossier-name')).not.toHaveText('--', { timeout: 15_000 });
  await dismissInterruptIfOpen(page);
}

export async function assertCleanDialogScrollbars(page, label) {
  const issues = await page.evaluate(() => {
    const bad = [];
    for (const dlg of document.querySelectorAll('dialog[open]')) {
      const st = getComputedStyle(dlg);
      if (st.overflowY !== 'hidden') bad.push(`${dlg.id}: overflowY=${st.overflowY}`);
      if (dlg.scrollHeight > dlg.clientHeight + 2) bad.push(`${dlg.id}: scrollHeight ${dlg.scrollHeight} > ${dlg.clientHeight}`);
    }
    return bad;
  });
  expect(issues, `${label}: double scrollbar violation`).toEqual([]);
}
