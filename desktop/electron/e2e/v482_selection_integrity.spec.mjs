import { test, expect } from '@playwright/test';
import { launchBirthseedElectron } from './helpers/electron_harness.mjs';

test('Electron drag-selection across panes, cards, and topbar never scrolls hidden containers or breaks layout', async ({}, testInfo) => {
  const { page, close } = await launchBirthseedElectron();
  try {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.waitForTimeout(200);

    const captureLayout = () =>
      page.evaluate(() => {
        const els = [
          ['html', document.documentElement],
          ['body', document.body],
          ['topbar', document.querySelector('.topbar')],
          ['workstation', document.querySelector('.workstation')],
          ['pane-left', document.querySelector('.pane-left')],
          ['pane-center', document.querySelector('.pane-center')],
          ['pane-right', document.querySelector('.pane-right')],
          ['bottombar', document.querySelector('.bottombar')],
        ];
        return els.map(([name, el]) => {
          if (!el) return { name, missing: true };
          const r = el.getBoundingClientRect();
          return {
            name,
            scrollLeft: el.scrollLeft,
            scrollTop: el.scrollTop,
            top: Math.round(r.top),
            left: Math.round(r.left),
            width: Math.round(r.width),
            height: Math.round(r.height),
          };
        });
      });

    const before = await captureLayout();

    // 1. Drag across center pane text down past bottom and right edge
    await page.mouse.move(460, 260);
    await page.mouse.down();
    await page.mouse.move(1050, 700, { steps: 15 });
    await page.mouse.move(1435, 895, { steps: 15 });
    await page.mouse.up();
    await page.waitForTimeout(150);

    // 2. Drag from left sidebar across center pane to top-right
    await page.mouse.move(80, 140);
    await page.mouse.down();
    await page.mouse.move(1350, 15, { steps: 15 });
    await page.mouse.up();
    await page.waitForTimeout(150);

    const after = await captureLayout();
    const selText = await page.evaluate(() => String(window.getSelection() || ''));
    const shotPath = testInfo.outputPath('electron_after_drag_select.png');
    await page.screenshot({ path: shotPath });

    console.log('BEFORE:', JSON.stringify(before));
    console.log('AFTER:', JSON.stringify(after));
    console.log('SEL_LEN:', selText.length, 'SHOT:', shotPath);

    for (let i = 0; i < before.length; i++) {
      expect(after[i].scrollLeft, `${after[i].name} scrollLeft shifted (selLen=${selText.length})`).toBe(0);
      expect(after[i].scrollTop, `${after[i].name} scrollTop shifted (selLen=${selText.length})`).toBe(0);
      expect(after[i].top, `${after[i].name} top rect shifted`).toBe(before[i].top);
      expect(after[i].left, `${after[i].name} left rect shifted`).toBe(before[i].left);
    }

    // Verify topbar controls & tabs are still clickable after drag-selection
    await page.locator('#tab-life').click();
    await expect(page.locator('#panel-life')).toBeVisible({ timeout: 5_000 });

    // Verify Family Tree layout-accurate SVG zoom (no CSS transform clipping)
    const ftreeLink = page.locator('#btn-open-family-tree, [data-sub="kinship"]').first();
    if (await ftreeLink.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await ftreeLink.click();
      await page.waitForTimeout(200);
      const svg = page.locator('#family-tree-svg');
      if (await svg.isVisible({ timeout: 3_000 }).catch(() => false)) {
        const w0 = Number(await svg.getAttribute('width'));
        const transform0 = await svg.evaluate((el) => getComputedStyle(el).transform);
        expect(w0).toBeGreaterThan(100);
        expect(transform0).toBe('none');
        await page.locator('[data-ftree-zoom="in"]').click();
        const wIn = Number(await svg.getAttribute('width'));
        expect(wIn).toBeGreaterThan(w0);
        await page.locator('[data-ftree-zoom="out"]').click();
        const wOut = Number(await svg.getAttribute('width'));
        expect(wOut).toBeLessThan(wIn);
        await page.locator('[data-ftree-zoom="reset"]').click();
        const leftCheck = await page.evaluate(() => {
          const vp = document.querySelector('.ftree-viewport');
          const el = document.querySelector('#family-tree-svg');
          if (!vp || !el) return { ok: true };
          const vr = vp.getBoundingClientRect();
          const sr = el.getBoundingClientRect();
          return { ok: sr.left >= vr.left - 2, srLeft: sr.left, vrLeft: vr.left };
        });
        expect(leftCheck.ok, `Family tree SVG clipped past left viewport edge: ${JSON.stringify(leftCheck)}`).toBe(true);
      }
    }
  } finally {
    await close('v482_selection_integrity');
  }
});
