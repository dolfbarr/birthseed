import { test, expect, _electron as electron } from '@playwright/test';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const desktopDir = join(__dirname, '..');

test('Electron desktop shell launches pure-Go sidecar, connects WS, and exits cleanly', async () => {
  const dataDir = mkdtempSync(join(tmpdir(), 'birthseed-electron-e2e-'));
  try {
    const app = await electron.launch({
      args: [join(desktopDir, 'dist', 'main.js')],
      env: {
        ...process.env,
        BIRTHSEED_DATA_DIR: dataDir,
      },
    });
    const page = await app.firstWindow();
    await page.waitForSelector('#hud-identity', { timeout: 20_000 });
    await expect(page.locator('#ws-status')).toContainText('WS: LIVE', { timeout: 15_000 });
    await expect(page.locator('#desktop-titlebar')).toBeVisible();
    await expect(page.locator('#dossier-name')).not.toHaveText('--');

    // Step 1 month through authenticated loopback RPC
    await page.click('#btn-step-1');
    await expect(page.locator('#footer-seq')).toContainText(/Month 1|Месяц 1/, { timeout: 10_000 });

    await app.close();
  } finally {
    rmSync(dataDir, { recursive: true, force: true });
  }
});
