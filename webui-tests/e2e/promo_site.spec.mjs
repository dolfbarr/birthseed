import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

const PROMO_URL = process.env.BIRTHSEED_PROMO_URL || '';

async function assertPromoFluidNoOverlap(page, label) {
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
            overlaps.push(`${els[i].textContent?.trim().slice(0, 18)} <> ${els[j].textContent?.trim().slice(0, 18)}`);
          }
        }
      }
      return overlaps;
    };
    return {
      overflowX,
      navOverlaps: checkPairs('.chrome-bar a, .chrome-bar button'),
      ctaOverlaps: checkPairs('.cta-row a'),
      cardOverlaps: checkPairs('#desktop-cards .os-card'),
    };
  });
  expect(report.overflowX, `${label}: horizontal overflow ${report.overflowX}px`).toBeLessThanOrEqual(2);
  expect(report.navOverlaps, `${label}: nav overlaps`).toEqual([]);
  expect(report.ctaOverlaps, `${label}: CTA overlaps`).toEqual([]);
  expect(report.cardOverlaps, `${label}: desktop card overlaps`).toEqual([]);
}

test.describe('Birthseed Promo Site (v2.23.1)', () => {
  test.skip(!PROMO_URL, 'BIRTHSEED_PROMO_URL not configured');

  test('auto-syncs OS theme & screenshots, leads with Desktop App CTA, switches CLI OS tabs, fluid zero-overlap & axe-core', async ({ browser }) => {
    // 1. OS Dark prefers-color-scheme -> loads Dark screenshots automatically
    const darkCtx = await browser.newContext({ colorScheme: 'dark', viewport: { width: 1440, height: 900 } });
    const page = await darkCtx.newPage();
    await page.goto(PROMO_URL);

    await expect(page.locator('#hero-download-btn')).toHaveAttribute('href', /\.(AppImage|dmg|exe)$/);
    await expect(page.locator('#hero-preview-img')).toHaveAttribute('src', /_dark\.png$/);
    await expect(page.locator('#tui-preview-img')).toHaveAttribute('src', /_dark\.png$/);

    // Manual toggle -> Dark switches to Light AND swaps BOTH Hero and Showcase screenshots immediately
    await page.locator('#theme-toggle').click();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    await expect(page.locator('#hero-preview-img')).toHaveAttribute('src', /_light\.png$/);
    await expect(page.locator('#tui-preview-img')).toHaveAttribute('src', /_light\.png$/);

    // Switch Showcase tabs in Light mode -> Money Light capture loads
    await page.locator('.tui-tab[data-shot="money"]').click();
    await expect(page.locator('#tui-preview-img')).toHaveAttribute('src', /desktop_money_light\.png$/);

    // Track 2 CLI OS selector tabs switch rows cleanly!
    await page.locator('[data-cli-os="linux"]').click();
    await expect(page.locator('#release-matrix tr:not(.is-hidden)')).toHaveCount(2);
    await expect(page.locator('#release-matrix tr:not(.is-hidden)').first()).toContainText('linux_amd64');
    await page.locator('[data-cli-os="darwin"]').click();
    await expect(page.locator('#release-matrix tr:not(.is-hidden)')).toHaveCount(2);
    await expect(page.locator('#release-matrix tr:not(.is-hidden)').first()).toContainText('darwin_arm64');
    await page.locator('[data-cli-os="windows"]').click();
    await expect(page.locator('#release-matrix tr:not(.is-hidden)')).toHaveCount(2);
    await expect(page.locator('#release-matrix tr:not(.is-hidden)').first()).toContainText('windows_amd64');

    // Fluid zero-overlap across viewports
    for (const [w, h] of [[1440, 900], [1024, 768], [768, 1024], [390, 844]]) {
      await page.setViewportSize({ width: w, height: h });
      await page.waitForTimeout(100);
      await assertPromoFluidNoOverlap(page, `Promo Light ${w}x${h}`);
    }

    // axe-core WCAG AA check in Light & Dark
    await page.setViewportSize({ width: 1440, height: 900 });
    const lightAxe = await new AxeBuilder({ page }).analyze();
    expect(lightAxe.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([]);

    await page.locator('#theme-toggle').click();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await expect(page.locator('#tui-preview-img')).toHaveAttribute('src', /desktop_money_dark\.png$/);
    await page.waitForTimeout(250);
    const darkAxe = await new AxeBuilder({ page }).analyze();
    expect(darkAxe.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious')).toEqual([]);

    await darkCtx.close();

    // 2. Fresh OS Light context -> defaults to Light screenshots automatically without clicking toggle
    const lightCtx = await browser.newContext({ colorScheme: 'light', viewport: { width: 1440, height: 900 } });
    const lightPage = await lightCtx.newPage();
    await lightPage.goto(PROMO_URL);
    await expect(lightPage.locator('#hero-preview-img')).toHaveAttribute('src', /_light\.png$/);
    await expect(lightPage.locator('#tui-preview-img')).toHaveAttribute('src', /_light\.png$/);
    await lightCtx.close();
  });
});
