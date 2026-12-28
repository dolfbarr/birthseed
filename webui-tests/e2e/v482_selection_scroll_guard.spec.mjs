import { test, expect } from './helpers/coverage_fixture.mjs';
import { waitForWorkstationReady } from './helpers/workstation_assertions.mjs';

test.describe('Electron/WebUI text-selection layout integrity', () => {
  test('drag-selecting across panes, chrome, and prose never scrolls hidden containers or shifts layout', async ({ page }) => {
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') consoleErrors.push(msg.text());
    });
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/?theme=obsidian&lang=ru');
    await waitForWorkstationReady(page);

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

    // 1. Drag-select from left sidebar across center pane to right sidebar and down past bottom edge
    await page.mouse.move(100, 120);
    await page.mouse.down();
    await page.mouse.move(700, 450, { steps: 15 });
    await page.mouse.move(1430, 895, { steps: 15 });
    await page.mouse.move(1435, 10, { steps: 15 });
    await page.mouse.up();
    await page.waitForTimeout(150);

    // 2. Drag-select inside center pane across header & tabs
    await page.mouse.move(400, 200);
    await page.mouse.down();
    await page.mouse.move(1200, 880, { steps: 15 });
    await page.mouse.up();
    await page.waitForTimeout(150);

    // 3. Drag-select inside left pane horizontally past overflow edge
    await page.mouse.move(40, 200);
    await page.mouse.down();
    await page.mouse.move(320, 880, { steps: 15 });
    await page.mouse.up();
    await page.waitForTimeout(150);

    const after = await captureLayout();
    const selLen = await page.evaluate(() => String(window.getSelection() || '').length);

    // Non-scrollable shell containers must NEVER drift scrollLeft/scrollTop or shift geometry!
    for (let i = 0; i < before.length; i++) {
      expect(after[i].scrollLeft, `${after[i].name} scrollLeft shifted (selLen=${selLen})`).toBe(0);
      expect(after[i].scrollTop, `${after[i].name} scrollTop shifted (selLen=${selLen})`).toBe(0);
      expect(after[i].top, `${after[i].name} top rect shifted`).toBe(before[i].top);
      expect(after[i].left, `${after[i].name} left rect shifted`).toBe(before[i].left);
    }

    // 4. Verify Family Tree zoom scales SVG width/height with zero CSS transform clipping
    const openTreeBtn = page.locator('#btn-open-family-tree');
    if (await openTreeBtn.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await openTreeBtn.click();
      const svg = page.locator('#family-tree-svg');
      await expect(svg).toBeVisible({ timeout: 5_000 });
      const w0 = Number(await svg.getAttribute('width'));
      const tf0 = await svg.evaluate((el) => getComputedStyle(el).transform);
      expect(w0).toBeGreaterThan(100);
      expect(tf0).toBe('none');
      await page.locator('[data-ftree-zoom="in"]').click();
      const wIn = Number(await svg.getAttribute('width'));
      expect(wIn).toBeGreaterThan(w0);
      expect(await page.locator('#ftree-zoom-pct').textContent()).toBe('120%');
      await page.locator('[data-ftree-zoom="out"]').click();
      expect(Number(await svg.getAttribute('width'))).toBe(w0);
      await page.locator('[data-ftree-zoom="reset"]').click();
      const clipCheck = await page.evaluate(() => {
        const vp = document.querySelector('.ftree-viewport');
        const el = document.querySelector('#family-tree-svg');
        if (!vp || !el) return { ok: false };
        const vr = vp.getBoundingClientRect();
        const sr = el.getBoundingClientRect();
        return { ok: sr.left >= vr.left - 2, srLeft: sr.left, vrLeft: vr.left };
      });
      expect(clipCheck.ok, `Family tree SVG clipped past viewport left edge: ${JSON.stringify(clipCheck)}`).toBe(true);
    }

    expect(consoleErrors).toEqual([]);
    expect(pageErrors).toEqual([]);
  });
});
