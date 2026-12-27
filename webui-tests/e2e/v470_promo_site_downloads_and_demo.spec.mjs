import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

const PROMO_URL = process.env.BIRTHSEED_PROMO_URL || '';

function makeReleasePayload(tag, { includeRpm = true } = {}) {
  const names = [
    `birthseed_${tag}_linux_x86_64.AppImage`,
    `birthseed_${tag}_linux_amd64.deb`,
    ...(includeRpm ? [`birthseed_${tag}_linux_x86_64.rpm`] : []),
    `birthseed_${tag}_macos_arm64.dmg`,
    `birthseed_${tag}_macos_arm64.zip`,
    `birthseed_${tag}_windows_x64_setup.exe`,
    `birthseed_${tag}_windows_x64.zip`,
    `birthseed_${tag}_linux_amd64.tar.gz`,
    `birthseed_${tag}_linux_arm64.tar.gz`,
    `birthseed_${tag}_darwin_arm64.tar.gz`,
    `birthseed_${tag}_darwin_amd64.tar.gz`,
    `birthseed_${tag}_windows_amd64.zip`,
    `birthseed_${tag}_windows_arm64.zip`,
    `birthseed_${tag}_sdk.tar.gz`,
    `birthseed_${tag}.cdx.json`,
    'SHA256SUMS.txt',
    'SHA256SUMS.txt.sigstore.json',
  ];
  return {
    tag_name: tag,
    draft: false,
    assets: names.map((name, i) => ({
      name,
      size: 1024 * 1024 * (i + 3),
      browser_download_url: `https://github.com/dolfbarr/birthseed/releases/download/${tag}/${name}`,
    })),
  };
}

async function collectVisibleDownloadHrefs(page) {
  return page.evaluate(() => {
    const out = [];
    for (const a of document.querySelectorAll('a[href*="/releases/download/"]')) {
      const st = getComputedStyle(a);
      const r = a.getBoundingClientRect();
      if (st.display !== 'none' && st.visibility !== 'hidden' && r.width > 0 && r.height > 0) {
        out.push(a.getAttribute('href') || '');
      }
    }
    return out;
  });
}

test.describe('Birthseed Promo Site Downloads & Secondary Pages WCAG AA (v4.7.0)', () => {
  test.skip(!PROMO_URL, 'BIRTHSEED_PROMO_URL not configured');

  test('resolves mocked v2.23.0 (< DEFAULT_TAG) with hidden .rpm and 100% real asset URLs', async ({ browser }) => {
    const payload = makeReleasePayload('v2.23.0', { includeRpm: false });
    const validUrls = new Set(payload.assets.map((a) => a.browser_download_url));

    const ctx = await browser.newContext({ colorScheme: 'light', viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    await page.route('**/repos/dolfbarr/birthseed/releases/latest', (route) => {
      route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(payload) });
    });

    await page.goto(PROMO_URL);
    await expect(page.locator('#release-tag')).toHaveText('v2.23.0');
    await expect(page.locator('[data-desktop-tertiary="linux"]')).toBeHidden();
    await expect(page.locator('#hero-download-btn')).toHaveAttribute('href', /\/releases\/download\/v2\.23\.0\/birthseed_v2\.23\.0_/);

    await page.locator('#verify-accordion summary').click();
    await expect(page.locator('#cosign-cmd')).toContainText('@refs/tags/v2.23.0"');

    for (const cliOs of ['linux', 'darwin', 'windows']) {
      await page.locator(`[data-cli-os="${cliOs}"]`).click();
      const visibleHrefs = await collectVisibleDownloadHrefs(page);
      expect(visibleHrefs.length).toBeGreaterThanOrEqual(8);
      for (const href of visibleHrefs) {
        expect(validUrls.has(href), `Unexpected or 404 href on ${cliOs} tab: ${href}`).toBe(true);
      }
    }

    await ctx.close();
  });

  test('resolves mocked v4.7.0 with visible .rpm, all 3 CLI OS tabs, and synced verification commands', async ({ browser }) => {
    const payload = makeReleasePayload('v4.7.0', { includeRpm: true });
    const validUrls = new Set(payload.assets.map((a) => a.browser_download_url));

    const ctx = await browser.newContext({ colorScheme: 'dark', viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    await page.route('**/repos/dolfbarr/birthseed/releases/latest', (route) => {
      route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(payload) });
    });

    await page.goto(PROMO_URL);
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await expect(page.locator('#release-tag')).toHaveText('v4.7.0');
    await expect(page.locator('[data-desktop-tertiary="linux"]')).toBeVisible();
    await expect(page.locator('[data-desktop-tertiary="linux"]')).toHaveAttribute(
      'href',
      'https://github.com/dolfbarr/birthseed/releases/download/v4.7.0/birthseed_v4.7.0_linux_x86_64.rpm',
    );

    await page.locator('#verify-accordion summary').click();
    await expect(page.locator('#cosign-cmd')).toContainText('@refs/tags/v4.7.0"');

    for (const cliOs of ['linux', 'darwin', 'windows']) {
      await page.locator(`[data-cli-os="${cliOs}"]`).click();
      const visibleHrefs = await collectVisibleDownloadHrefs(page);
      expect(visibleHrefs.length).toBeGreaterThanOrEqual(9);
      for (const href of visibleHrefs) {
        expect(validUrls.has(href), `Unexpected href on ${cliOs} tab: ${href}`).toBe(true);
      }
    }
    await expect(page.locator('#sha-cmd')).toContainText('birthseed_v4.7.0_windows_x64_setup.exe');

    await ctx.close();
  });

  test('privacy.html and 404.html pass axe-core WCAG 2.1 AA in both Light and Dark themes', async ({ browser }) => {
    const base = PROMO_URL.replace(/\/$/, '');
    for (const pagePath of ['/privacy.html', '/404.html']) {
      for (const scheme of ['light', 'dark']) {
        const ctx = await browser.newContext({ colorScheme: scheme, viewport: { width: 1440, height: 900 } });
        const page = await ctx.newPage();
        await page.goto(`${base}${pagePath}`);
        await expect(page.locator('html')).toHaveAttribute('data-theme', scheme);

        const overflowX = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
        expect(overflowX, `${pagePath} (${scheme}) overflowX`).toBeLessThanOrEqual(2);

        const axe = await new AxeBuilder({ page }).analyze();
        const serious = axe.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious');
        expect(serious, `${pagePath} (${scheme}) axe violations`).toEqual([]);

        await ctx.close();
      }
    }
  });

  test('live WASM browser demo boots cleanly with Tailwind v4 UI and theme handoff', async ({ browser }) => {
    const base = PROMO_URL.replace(/\/$/, '');
    const wasmProbe = await fetch(`${base}/demo/birthseed.wasm`, { method: 'HEAD' }).catch(() => null);
    test.skip(!wasmProbe || !wasmProbe.ok, 'birthseed.wasm not staged alongside static site');

    const ctx = await browser.newContext({ colorScheme: 'dark', viewport: { width: 1280, height: 800 } });
    const page = await ctx.newPage();
    const pageErrors = [];
    page.on('pageerror', (e) => pageErrors.push(e.message));

    if (process.env.CAPTURE_PROMO_VERIFY_DIR) {
      await page.goto(base);
      await page.waitForLoadState('networkidle');
      await page.screenshot({ path: `${process.env.CAPTURE_PROMO_VERIFY_DIR}/site_dark.png`, fullPage: false });
      await page.locator('#theme-toggle').click();
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
      await page.waitForTimeout(250);
      await page.screenshot({ path: `${process.env.CAPTURE_PROMO_VERIFY_DIR}/site_light.png`, fullPage: false });
      await page.locator('#theme-toggle').click();
      await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    }

    await page.goto(`${base}/demo/`);
    await expect(page.locator('#wasm-loading')).toBeHidden({ timeout: 30_000 });
    await expect(page.locator('#hud-identity')).not.toHaveText(/^(Loading…)?$/, { timeout: 15_000 });
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'obsidian');
    expect(pageErrors).toEqual([]);

    if (process.env.CAPTURE_PROMO_VERIFY_DIR) {
      await page.screenshot({ path: `${process.env.CAPTURE_PROMO_VERIFY_DIR}/demo_obsidian.png`, fullPage: false });
    }

    const beforeName = await page.locator('#hud-identity').textContent();
    await page.locator('#demo-preset-select').selectOption('age18');
    await expect(page.locator('#hud-identity')).not.toHaveText(beforeName || '', { timeout: 15_000 });
    expect(pageErrors).toEqual([]);
    await ctx.close();
  });
});
