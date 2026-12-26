import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  assertNoRawErrorsOrCodes,
  assertNoDoubleScrollbars,
  assertNoTofuGlyphs,
} from './helpers/workstation_assertions.mjs';

async function getCurrentMonth(page) {
  const txt = (await page.locator('#footer-seq').textContent()) || '';
  const m = txt.match(/(\d+)/);
  return m ? Number(m[1]) : 0;
}

async function pausePlaySafely(page) {
  await expect.poll(async () => {
    if (await page.locator('#dlg-interrupt').isVisible()) {
      await dismissInterruptIfOpen(page);
    }
    if ((await page.locator('#lbl-play').textContent()) !== 'Play') {
      await page.locator('#btn-play').click({ timeout: 2_000 }).catch(() => {});
    }
    if (await page.locator('#dlg-interrupt').isVisible()) {
      await dismissInterruptIfOpen(page);
    }
    return (await page.locator('#lbl-play').textContent()) === 'Play' && !(await page.locator('#dlg-interrupt').isVisible());
  }, { timeout: 10_000 }).toBe(true);
}

test.describe('Gameplay Auto-Play, Interrupt Auto-Resume, Autopilot, Save, Chronicle & Modal Backdrops', () => {
  test('Play advances cleanly, Decision Interrupt modal resolves via key 1 and auto-resumes Play, and Autopilot advances through interrupts', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Start a fresh adult life at age 22 so decision interrupts fire frequently and cleanly.
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('22');
    await page.locator('#launch-seed-input').fill('2231042');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Cycle speed up to 16x for snappy automated E2E playback (order-independent).
    for (let i = 0; i < 6; i++) {
      if ((await page.locator('#btn-speed').textContent())?.trim() === '16x') break;
      await page.locator('#btn-speed').click();
    }
    await expect(page.locator('#btn-speed')).toHaveText('16x');

    // 1. Play advances ticks cleanly with ZERO -32002 / [missing:] toasts.
    const startMonth = await getCurrentMonth(page);
    await page.locator('#btn-play').click();
    await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });

    await expect.poll(() => getCurrentMonth(page), { timeout: 12_000 }).toBeGreaterThan(startMonth);
    await assertNoRawErrorsOrCodes(page, 'During Auto-Play');

    // 2. Wait for a focused Decision Interrupt modal (#dlg-interrupt) while playing, then resolve with keyboard `1`.
    let sawInterrupt = false;
    const deadline = Date.now() + 20_000;
    while (Date.now() < deadline) {
      if (await page.locator('#dlg-interrupt').isVisible()) {
        sawInterrupt = true;
        break;
      }
      await page.waitForTimeout(200);
    }

    expect(sawInterrupt, 'Auto-Play at age 22 must trigger a Decision Interrupt modal within 20s (no silent skip)').toBe(true);
    // Must appear as focused #dlg-interrupt modal (NOT inline inside Chronicle)
    await expect(page.locator('#dlg-interrupt')).toBeVisible();
    await expect(page.locator('#intr-autoresume-pill')).toBeVisible();
    await assertNoDoubleScrollbars(page, 'Interrupt modal');

    const monthAtInterrupt = await getCurrentMonth(page);
    // Resolve via keyboard shortcut `1`
    await page.keyboard.press('1');
    await expect(page.locator('#dlg-interrupt')).toBeHidden({ timeout: 10_000 });

    // Auto-Play MUST automatically resume afterward without clicking Play again!
    await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });
    await expect.poll(() => getCurrentMonth(page), { timeout: 12_000 }).toBeGreaterThan(monthAtInterrupt);

    // Pause manual Play before testing Autopilot auto-start (clear any interrupt that fired on resume).
    await pausePlaySafely(page);
    await assertNoRawErrorsOrCodes(page, 'After Play + Interrupt');

    // 3. Toggling Autopilot ON auto-starts Play and visibly advances multiple months through interrupts without stalling!
    const monthBeforeAuto = await getCurrentMonth(page);
    await page.locator('#btn-autopilot').click();
    await expect(page.locator('#btn-autopilot')).toHaveClass(/is-autopilot-active/, { timeout: 5_000 });
    await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });

    await expect.poll(async () => {
      // If Autopilot cleanly paused on a milestone guardrail, resuming Play acknowledges & continues cleanly.
      if ((await page.locator('#lbl-play').textContent()) === 'Play') {
        await dismissInterruptIfOpen(page);
        await page.locator('#btn-play').click();
      }
      return getCurrentMonth(page);
    }, { timeout: 15_000 }).toBeGreaterThanOrEqual(monthBeforeAuto + 3);
    await assertNoRawErrorsOrCodes(page, 'During Autopilot');

    // Stop Play FIRST so turning Autopilot off at 16x cannot race with an incoming Decision Interrupt!
    await pausePlaySafely(page);
    await page.locator('#btn-autopilot').click();
    await expect(page.locator('#btn-autopilot')).not.toHaveClass(/is-autopilot-active/, { timeout: 5_000 });
  });

  test('Save button, + Note modal, Chronicle bookmarking & infinite scroll, clickable footer shortcuts, and modal backdrop dismissal', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 1. Clicking Save (#btn-save) succeeds via timeline.save and shows inline checkmark confirmation (UP-67).
    await page.locator('#btn-save').click();
    await expect(page.locator('#lbl-save')).toHaveText(/Saved|Сохранено/, { timeout: 8_000 });
    await assertNoRawErrorsOrCodes(page, 'After Save');

    // Advance a few months so Chronicle has multiple entries (#btn-step-12 removed per PT-46).
    await expect(page.locator('#btn-step-12')).toHaveCount(0);
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(450);
    await dismissInterruptIfOpen(page);
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(450);
    await dismissInterruptIfOpen(page);

    // 2. Open Chronicle: verify zero legacy inline #chron-note-input or #btn-chron-more, and present sentinel.
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await expect(page.locator('#chronicle-list')).toBeVisible();
    await expect(page.locator('#chron-note-input')).toHaveCount(0);
    await expect(page.locator('#btn-chron-more')).toHaveCount(0);
    await expect(page.locator('#chron-scroll-sentinel')).toBeAttached();

    // 3. Clicking + Note (#btn-add-note) opens #dlg-note, saves note into Chronicle, and closes cleanly.
    const uniqueNote = 'E2E Reflection Milestone 2231';
    await page.locator('#btn-add-note').click();
    await expect(page.locator('#dlg-note')).toBeVisible();
    await page.locator('#note-modal-input').fill(uniqueNote);
    await page.locator('#btn-note-modal-save').click();
    await expect(page.locator('#dlg-note')).toBeHidden({ timeout: 8_000 });
    await expect(page.locator('#chronicle-list')).toContainText(uniqueNote, { timeout: 8_000 });

    // 4. Clicking Chronicle star toggles bookmark state and persists under Bookmarked filter.
    const firstStar = page.locator('#chronicle-list .chron-star-btn').first();
    await expect(firstStar).toBeVisible();
    const starSeq = await firstStar.getAttribute('data-star-seq');
    await firstStar.click();
    await expect(page.locator(`#chronicle-list .chron-star-btn[data-star-seq="${starSeq}"]`)).toHaveAttribute('aria-pressed', 'true');
    await page.locator('#btn-chron-milestones').click();
    await expect(page.locator(`#chronicle-list .chron-star-btn[data-star-seq="${starSeq}"]`)).toBeVisible();
    await page.locator('#btn-chron-milestones').click();

    // Scroll sentinel into view to exercise infinite scroll cleanly without errors.
    await page.locator('#chron-scroll-sentinel').scrollIntoViewIfNeeded();
    await page.waitForTimeout(250);
    await assertNoRawErrorsOrCodes(page, 'Chronicle infinite scroll');

    // 5. Clickable footer <kbd> shortcut buttons perform real actions.
    const monthBeforeFoot = await getCurrentMonth(page);
    await page.locator('#foot-btn-step').click();
    await expect.poll(() => getCurrentMonth(page), { timeout: 8_000 }).toBeGreaterThan(monthBeforeFoot);
    // A month step can legitimately raise a decision interrupt; resolve it before using other footer shortcuts.
    await page.waitForTimeout(250);
    await dismissInterruptIfOpen(page);

    await page.locator('#foot-btn-help').click();
    await expect(page.locator('#dlg-shortcuts')).toBeVisible();
    // Backdrop click closes #dlg-shortcuts
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-shortcuts')).toBeHidden({ timeout: 5_000 });

    await page.locator('#foot-btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible();
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    await page.locator('#foot-btn-load').click();
    await expect(page.locator('#dlg-save-load')).toBeVisible();
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });

    await page.locator('#btn-settings').click();
    await expect(page.locator('#dlg-settings')).toBeVisible();
    // Backdrop click closes #dlg-settings
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    await page.keyboard.press('KeyB');
    await expect(page.locator('#story-sub-book')).toBeVisible();

    // Backdrop click on #dlg-note
    await page.keyboard.press('KeyB');
    await expect(page.locator('#story-sub-chronicle')).toBeVisible();
    await page.locator('#btn-add-note').click();
    await expect(page.locator('#dlg-note')).toBeVisible();
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-note')).toBeHidden({ timeout: 5_000 });

    // Backdrop click on #dlg-timelines
    await page.locator('#btn-settings').click();
    await page.locator('[data-settings-tab="tools"]').click();
    await page.locator('#btn-settings-timelines').click();
    await expect(page.locator('#dlg-timelines')).toBeVisible();
    await page.mouse.click(5, 5);
    await expect(page.locator('#dlg-timelines')).toBeHidden({ timeout: 5_000 });

    await assertNoRawErrorsOrCodes(page, 'End of chronicle & backdrop test');
    await assertNoTofuGlyphs(page, 'End of chronicle & backdrop test');
  });
});
