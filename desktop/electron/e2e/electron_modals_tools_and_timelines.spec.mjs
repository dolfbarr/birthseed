import { test, expect } from '@playwright/test';
import {
  launchBirthseedElectron,
  dismissInterruptIfOpen,
  assertCleanDialogScrollbars,
} from './helpers/electron_harness.mjs';

test.describe('Electron Action Command Center, Timelines Fork/Diff, Offline Replay Tools & 8-Step Tutorial', () => {
  test('11. Action Command Center [/] search/filter/execute + Timelines [F6] Fork, Compare Diff & Weekly Challenge', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);

      // Action Command Center: search, Show Locked toggle, select command, Check Impact, Execute Action
      await page.keyboard.press('Slash');
      await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 8_000 });
      await assertCleanDialogScrollbars(page, 'Actions Command Center');
      await page.locator('#btn-cmd-toggle-locked').click();
      await page.locator('#btn-cmd-toggle-locked').click();
      await page.locator('#cmd-search').fill('set_focus');
      await page.locator('#cmd-list .cmd-item').first().click();
      await expect(page.locator('#cmd-preview-box .preview-card')).toBeVisible({ timeout: 8_000 });
      await page.locator('#btn-cmd-preview').click();
      await page.locator('#btn-cmd-apply').click();
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

      // Timelines [F6]: Fork Current Branch, re-open F6, Compare Branches diff table, launch Weekly Challenge
      await page.keyboard.press('F6');
      await expect(page.locator('#dlg-timelines')).toBeVisible({ timeout: 8_000 });
      await assertCleanDialogScrollbars(page, 'Timelines modal');
      await page.locator('#fork-name-input').fill('Electron What-If');
      await page.locator('#btn-fork-submit').click();
      await page.waitForTimeout(450);
      if (!(await page.locator('#dlg-timelines').isVisible())) {
        await page.keyboard.press('F6');
        await expect(page.locator('#dlg-timelines')).toBeVisible({ timeout: 8_000 });
      }
      await expect(page.locator('#timeline-modal-list')).toContainText('Electron What-If', { timeout: 10_000 });

      await page.locator('#btn-diff-run').click();
      await expect(page.locator('#timeline-diff-result table')).toBeVisible({ timeout: 8_000 });

      await page.locator('#btn-start-weekly').click();
      await expect(page.locator('#dlg-timelines')).toBeHidden({ timeout: 15_000 });
      await expect(page.locator('#dossier-name')).not.toHaveText('--', { timeout: 15_000 });
      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('actions_and_timelines');
    }
  });

  test('12. Offline Tools (Licenses + Replay Verify), Full 8-Step Tutorial Tour & 1024x768 Compact Window Layout', async () => {
    const ctx = await launchBirthseedElectron();
    const { page, pageErrors } = ctx;
    try {
      await dismissInterruptIfOpen(page);

      // Open Tools modal via Settings -> Tools & Branches -> Replays & Offline Verification
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
      await page.locator('[data-settings-tab="tools"]').click();
      await page.locator('#btn-settings-tools').click();
      await expect(page.locator('#dlg-tools')).toBeVisible({ timeout: 8_000 });
      await assertCleanDialogScrollbars(page, 'Tools modal');

      // Open-Data Licenses
      await page.locator('#btn-tools-licenses').click();
      await expect(page.locator('#tools-licenses-out')).toBeVisible({ timeout: 8_000 });
      await expect(page.locator('#tools-licenses-out')).toContainText(/License|MIT|Apache|Natural Earth/i);

      // Export & Verify Deterministic Replay bundle via live RPC
      const replayBundle = await page.evaluate(async () => {
        const mod = await import('/js/rpc.js');
        const res = await mod.rpc('replay.export', {});
        return JSON.stringify(res.bundle || res);
      });
      expect(replayBundle).toContain('"expected_digest"');
      await page.locator('#replay-json-input').fill(replayBundle);
      await page.locator('#btn-replay-verify').scrollIntoViewIfNeeded();
      await page.locator('#btn-replay-verify').click();
      await expect(page.locator('#replay-verify-out')).toContainText(/VERIFIED OK|ПРОВЕРКА ПРОЙДЕНА/i, { timeout: 15_000 });

      // Replay Tutorial Tour: step through all 8 steps cleanly!
      await page.locator('#btn-tools-tutorial').click();
      await expect(page.locator('#dlg-tools')).toBeHidden({ timeout: 5_000 });
      await expect(page.locator('#tutorial-overlay')).toBeVisible({ timeout: 5_000 });
      for (let step = 0; step < 8; step++) {
        const nextBtn = page.locator('#btn-tut-next, #btn-tut-finish').first();
        if (await nextBtn.isVisible()) {
          await nextBtn.click();
          await page.waitForTimeout(100);
        }
      }
      await expect(page.locator('#tutorial-overlay')).toBeHidden({ timeout: 5_000 });

      // Compact 1024x768 window check inside Electron (zero horizontal overflow)
      await page.setViewportSize({ width: 1024, height: 768 });
      for (const tabId of ['#tab-story', '#tab-life', '#tab-money', '#tab-world', '#tab-people']) {
        await page.locator(tabId).click();
        await page.waitForTimeout(150);
        const overflowX = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
        expect(overflowX, `Electron 1024x768 ${tabId} horizontal overflow`).toBeLessThanOrEqual(2);
      }

      expect(pageErrors).toEqual([]);
    } finally {
      await ctx.close('tools_tutorial_and_compact');
    }
  });
});
