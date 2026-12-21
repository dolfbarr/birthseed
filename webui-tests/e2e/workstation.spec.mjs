import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';

test.describe('Birthseed Desktop Companion WebUI', () => {
  test('connects over WS, advances tick, switches lazy tabs, blocks Space behind dialog, and passes axe-core across themes', async ({ page }) => {
    await page.goto('/');

    // Wait for WS connection and hydrated overview.
    await expect(page.locator('#ws-status')).toHaveText('WS: LIVE', { timeout: 10_000 });
    await expect(page.locator('#dossier-name')).not.toHaveText('--');
    const seqBefore = await page.locator('#footer-seq').textContent();

    // Advance 1 month and verify seq increments cleanly without double-refresh race.
    await page.locator('#btn-step-1').click();
    await expect(page.locator('#footer-seq')).not.toHaveText(seqBefore, { timeout: 10_000 });
    const seqAfterStep = await page.locator('#footer-seq').textContent();

    // Opening Actions Hub dialog focuses #cmd-search, renders typed schema forms, and blocks Space from advancing.
    await page.locator('#btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible();
    await page.locator('#cmd-search').fill('set_focus');
    await page.locator('#cmd-list .cmd-item').first().click();
    await expect(page.locator('#cmd-schema-form [data-sf-name]')).toHaveCount(1, { timeout: 5_000 });
    await page.locator('#dlg-actions-title').click();
    await page.keyboard.press('Space');
    await page.waitForTimeout(300);
    await expect(page.locator('#dlg-actions')).toBeVisible();
    await expect(page.locator('#footer-seq')).toHaveText(seqAfterStep);
    await page.locator('#dlg-actions [data-close="dlg-actions"]').click();
    await expect(page.locator('#dlg-actions')).toBeHidden();

    // Switch lazy tabs (Markets, World, Life, Planners, Legacy, Chronicle, Book) and verify hydration.
    await page.locator('#tab-markets').click();
    await expect(page.locator('#markets-full-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('#tab-world').click();
    await expect(page.locator('#world-table table tbody tr').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('#tab-life').click();
    await expect(page.locator('#life-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('#tab-planners').click();
    await expect(page.locator('#planners-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('#tab-legacy').click();
    await expect(page.locator('#legacy-content table')).toBeVisible({ timeout: 10_000 });
    await page.locator('#tab-chronicle').click();
    await expect(page.locator('#chronicle-list')).toBeVisible();
    await page.locator('#tab-book').click();

    // Language toggle EN -> RU -> EN.
    await page.locator('#btn-lang').click();
    await expect(page.locator('#lbl-dossier')).toHaveText('ДОСЬЕ ПЕРСОНАЖА', { timeout: 10_000 });
    await page.locator('#btn-lang').click();
    await expect(page.locator('#lbl-dossier')).toHaveText('CHARACTER DOSSIER', { timeout: 10_000 });

    // Accessibility audit (zero critical/serious violations across Obsidian, Light, Okabe-Ito, High Contrast).
    for (const theme of ['obsidian', 'light', 'okabe-ito', 'high_contrast']) {
      await page.goto(`/?theme=${theme}`);
      await expect(page.locator('#ws-status')).toHaveText('WS: LIVE', { timeout: 10_000 });
      const results = await new AxeBuilder({ page }).analyze();
      const blocking = results.violations.filter((v) => v.impact === 'critical' || v.impact === 'serious');
      expect(blocking, `axe violations in ${theme}: ${JSON.stringify(blocking, null, 2)}`).toEqual([]);
    }
  });
});
