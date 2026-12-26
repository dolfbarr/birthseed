import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  assertNoOverlapOrClip,
  assertNoRawErrorsOrCodes,
} from './helpers/workstation_assertions.mjs';

const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';

async function maybeShot(page, name) {
  if (!SHOT_DIR) return;
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  await page.screenshot({ path: path.join(SHOT_DIR, name) });
}

async function dismissInterruptIfVisible(page) {
  const intr = page.locator('#dlg-interrupt[open]');
  if (await intr.isVisible({ timeout: 300 }).catch(() => false)) {
    const btn = page.locator('#dlg-interrupt button.intr-choice-btn:not(:disabled), #dlg-interrupt .choice-btn').first();
    await btn.click().catch(() => {});
    await expect(intr).toBeHidden({ timeout: 5_000 }).catch(() => {});
    return true;
  }
  return false;
}

test.describe('v3.2.0 Live Playtest, Bug-Hunting & UI/UX Consistency E2E Suite', () => {
  test('1. Non-USD EUR Playtest: Credit preview, Trade Ticket, Business Launch & 4-Tab Levers, Lifestyle, World Study Abroad, Relationships & Politics (1280x800 + 1024x768)', async ({ page }) => {
    const pageErrors = [];
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=ru&menu=1');
    await waitForWorkstationReady(page);
    if (await page.locator('#dlg-death[open]').isVisible({ timeout: 300 }).catch(() => false)) {
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 5_000 }).catch(() => {});
    }

    // Deterministic employed adult in Berlin, Germany (DEU, EUR) with seed capital for Credit, Markets, Business & Relocation.
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-city-search').fill('Берлин');
    await expect(page.locator('#launch-cities-body')).toContainText(/Берлин|Berlin/, { timeout: 8_000 });
    await page.locator('#launch-cities-body tr', { hasText: /Берлин|Berlin/ }).first().locator('button').click();
    const qsSel = page.locator('#launch-quick-start');
    if (await qsSel.isVisible({ timeout: 500 }).catch(() => false)) {
      await qsSel.selectOption('age25_early_career');
    }
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#launch-seed-input').fill('3200101');
    const cashInput = page.locator('#launch-cash-input');
    if (await cashInput.isVisible({ timeout: 500 }).catch(() => false)) {
      await cashInput.fill('250000');
    }
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfVisible(page);

    // 1. V32-UI-02: Credit Borrow modal uses flat sim.preview payload (never sticks on "Расчёт...") & shows EUR currency.
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="balance"]').click();
    await expect(page.locator('[data-open-credit="borrow"]').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-open-credit="borrow"]').first().click();
    await expect(page.locator('#dlg-credit-action')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#credit-modal-preview')).toContainText(/Шанс одобрения|Approval Odds/, { timeout: 6_000 });
    await expect(page.locator('#credit-modal-preview')).not.toContainText('Расчёт…');
    const creditText = (await page.locator('#dlg-credit-action').textContent()) || '';
    expect(creditText).toMatch(/EUR|€/);
    await maybeShot(page, '01_credit_preview_eur.png');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-credit-action')).toBeHidden({ timeout: 5_000 });

    // 2. V32-UI-03: Markets Trade Ticket uses dedicated #dlg-trade-ticket (not #dlg-auto-invest) and clears cleanly on Esc.
    await page.locator('[data-money-sub="markets"]').click();
    const firstTradeBtn = page.locator('[data-trade-idx]').first();
    await expect(firstTradeBtn).toBeVisible({ timeout: 10_000 });
    await firstTradeBtn.click();
    await expect(page.locator('#dlg-trade-ticket')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#dlg-auto-invest')).toBeHidden();
    await expect(page.locator('#btn-trade-buy')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#trade-est-cost')).not.toHaveText('--');
    await maybeShot(page, '02_trade_ticket_dedicated.png');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-trade-ticket')).toBeHidden({ timeout: 5_000 });
    // Advance 1 month and verify Trade Ticket does NOT zombie-reopen!
    await page.locator('#btn-step-1').click();
    await page.waitForTimeout(400);
    await dismissInterruptIfVisible(page);
    await expect(page.locator('#dlg-trade-ticket')).toBeHidden();

    // Also exercise #dlg-auto-invest cleanly after Trade Ticket closed.
    await page.locator('#btn-open-auto-invest').click();
    await expect(page.locator('#dlg-auto-invest')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-auto-invest')).toBeHidden({ timeout: 5_000 });

    // 3. V32-UI-06 & V32-UI-20: Business Launch (no decoy #biz-launch-name, EUR currency + live preview) -> 2-button row -> 4-tab Manage modal.
    await page.locator('[data-money-sub="businesses"]').click();
    await expect(page.locator('[data-biz-start="1"]').first()).toBeVisible({ timeout: 10_000 });
    await page.locator('[data-biz-start="1"]').first().click();
    await expect(page.locator('#dlg-business-launch')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#biz-launch-name')).toHaveCount(0);
    await expect(page.locator('#biz-launch-preview')).not.toContainText('Расчёт', { timeout: 6_000 });
    await maybeShot(page, '03_business_launch_eur.png');
    await page.locator('#btn-biz-launch-submit').click();
    await expect(page.locator('#dlg-business-launch')).toBeHidden({ timeout: 8_000 });
    // If queued on pause or instant, step 1 month so business is active on table.
    if ((await page.locator('[data-biz-cmd="manage"]').count()) === 0) {
      await page.locator('#btn-step-1').click();
      await page.waitForTimeout(400);
      await dismissInterruptIfVisible(page);
      await page.locator('#tab-money').click();
      await page.locator('[data-money-sub="businesses"]').click();
    }
    await expect(page.locator('[data-biz-cmd="manage"]').first()).toBeVisible({ timeout: 10_000 });
    // V32-UI-20: Each business row has strictly 2 action buttons ([Manage] + [Exit]), not 11!
    const rowBtns = await page.locator('#money-content tbody tr').first().locator('button').count();
    expect(rowBtns).toBe(2);
    await maybeShot(page, '04_businesses_simplified.png');

    await page.locator('[data-biz-cmd="manage"]').first().click();
    await expect(page.locator('#dlg-business-levers')).toBeVisible({ timeout: 5_000 });
    for (const tabKey of ['ops', 'capital', 'growth', 'exit']) {
      await page.locator(`#dlg-business-levers [data-biz-tab="${tabKey}"]`).click();
      await expect(page.locator(`#dlg-business-levers [data-biz-tab="${tabKey}"]`)).toHaveAttribute('aria-selected', 'true');
    }
    await maybeShot(page, '05_business_levers_4tabs.png');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-business-levers')).toBeHidden({ timeout: 5_000 });

    // 4. V32-UI-24 & Job Hunt rotation: Life -> Career & Lifestyle simplified.
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="career"]').click();
    await expect(page.locator('#life-content')).not.toBeEmpty({ timeout: 8_000 });
    await maybeShot(page, '06_career_view.png');

    await page.locator('[data-life-sub="lifestyle"]').click();
    await expect(page.locator('[data-life-sub="lifestyle"]')).toHaveClass(/active/, { timeout: 5_000 });
    await expect(page.locator('#life-content')).toContainText(/Образ жизни|Повседневная жизнь|Lifestyle|Daily Living/, { timeout: 8_000 });
    await assertNoOverlapOrClip(page, '#life-content', 'life_lifestyle_1280');
    await maybeShot(page, '07_lifestyle_simplified.png');

    // 5. V32-UI-01 & V32-L10N-14: World Atlas -> Study Abroad Here (zero ReferenceError!) + Visa table (zero [...] brackets).
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    const targetIso = page.locator('#world-content .map-country[data-map-iso="POL"], #world-content .map-country[data-map-iso="ESP"]').first();
    await expect(targetIso).toBeVisible({ timeout: 10_000 });
    await targetIso.dispatchEvent('click');
    const studyAbroadBtn = page.locator('[data-atlas-study-abroad]').first();
    await expect(studyAbroadBtn).toBeVisible({ timeout: 5_000 });
    await studyAbroadBtn.click();
    await expect(page.locator('#dlg-education-enroll')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-education-enroll')).toBeHidden({ timeout: 5_000 });
    const relocBtn = page.locator('[data-atlas-relocate-modal]').first();
    if (await relocBtn.isVisible({ timeout: 3_000 }).catch(() => false)) {
      await relocBtn.click();
      await expect(page.locator('#dlg-relocate-country')).toBeVisible({ timeout: 5_000 });
      const relocText = (await page.locator('#dlg-relocate-country').textContent()) || '';
      expect(relocText).not.toMatch(/\[(Разрешено|Недоступно|Нужно|Allowed|Blocked|Need)/);
      // EU citizen (DEU) relocating to EU country (POL/ESP) must see Plan Relocation enabled, NOT Visa needed!
      await expect(page.locator('#dlg-relocate-country [data-rel-city-def]').first()).toBeVisible({ timeout: 5_000 });
      await maybeShot(page, '08_world_relocation_clean.png');
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-relocate-country')).toBeHidden({ timeout: 5_000 });
    }
    const worldText = (await page.locator('#world-content').textContent()) || '';
    expect(worldText).not.toMatch(/\[(Разрешено|Недоступно|Нужно|Allowed|Blocked|Need)/);
    await maybeShot(page, '08b_world_atlas_clean.png');

    // 6. V32-UI-25, V32-UI-12 & V32-L10N-14: People -> Relationships decluttered & Politics career drawer spaced + zero [...] brackets.
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="social"]').click();
    await expect(page.locator('#people-content')).not.toBeEmpty({ timeout: 8_000 });
    await maybeShot(page, '09_relationships_decluttered.png');

    await page.locator('[data-people-sub="civic"]').click();
    await expect(page.locator('#btn-toggle-politics-career')).toBeVisible({ timeout: 8_000 });
    await page.locator('#btn-toggle-politics-career').click();
    await expect(page.locator('#politics-career-drawer')).toHaveClass(/panel-body-stack/);
    const polText = (await page.locator('#people-content').textContent()) || '';
    expect(polText).not.toMatch(/\[(Баллотироваться|Назначение|Недоступно|Run|Appoint|Locked)\]/);
    await maybeShot(page, '10_politics_clean.png');

    // 7. V32-UI-08, V32-UI-10 & Unexercised Modals: Command Palette -> Settings/Help hydration, Identity, Audit Ledger, Will, Queue/Notifications mutual exclusion.
    await page.locator('#btn-actions').click();
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // Open Queue popover, then Notifications drawer -> Queue popover MUST close cleanly (V32-UI-10).
    const queueBtn = page.locator('#foot-btn-queue');
    if (await queueBtn.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await queueBtn.click();
      await page.locator('#btn-notifications').click();
      await expect(page.locator('#planned-queue-popover')).toHaveClass(/hidden/);
      await page.keyboard.press('Escape');
    }

    // Open Audit Ledger modal via footer/toolbar or Money button if visible, plus Identity & Will modals.
    const idBtn = page.locator('#btn-identity, [data-open-identity]').first();
    if (await idBtn.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await idBtn.click();
      await expect(page.locator('#dlg-identity')).toBeVisible({ timeout: 5_000 });
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-identity')).toBeHidden({ timeout: 5_000 });
    }
    await page.locator('[data-people-sub="legacy"]').click();
    await expect(page.locator('#btn-open-will-modal')).toBeVisible({ timeout: 8_000 });
    await page.locator('#btn-open-will-modal').click();
    await expect(page.locator('#dlg-will-modal')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-will-modal')).toBeHidden({ timeout: 5_000 });

    // Tighten ISO3 / raw error assertions at both 1280x800 and 1024x768!
    await assertNoRawErrorsOrCodes(page, 'v320_eur_ru_1280', { lang: 'ru' });
    await assertNoOverlapOrClip(page, '.pane-center', 'v320_eur_ru_1280_center');

    await page.setViewportSize({ width: 1024, height: 768 });
    await page.waitForTimeout(250);
    await assertNoOverlapOrClip(page, '.topbar', 'v320_eur_ru_1024_topbar');
    await assertNoOverlapOrClip(page, '.pane-left', 'v320_eur_ru_1024_left');
    await maybeShot(page, '11_compact_1024x768.png');

    expect(pageErrors).toEqual([]);
  });

  test('2. High-Speed 16x Aging -> Death Epilogue (Zero ISO3 / "ru" / ОПС Leaks) -> Heir Gen 2 Succession', async ({ page }) => {
    test.setTimeout(90_000);
    const pageErrors = [];
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=ru&menu=1');
    await waitForWorkstationReady(page);
    if (await page.locator('#dlg-death[open]').isVisible({ timeout: 300 }).catch(() => false)) {
      await page.keyboard.press('Escape');
      await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 5_000 }).catch(() => {});
    }

    // Launch curated 3-generation dynasty (older parent + ready heirs) so death -> heir succession is fast and deterministic.
    await openLaunchStudio(page, 'scenario', true);
    const dynCard = page.locator('[data-pick-scen="three_gen_dynasty"]').first();
    await expect(dynCard).toBeVisible({ timeout: 8_000 });
    await dynCard.click();
    await page.locator('#launch-seed-input').fill('3200202');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfVisible(page);

    // Enable Autopilot & 16x speed and advance until End-of-Life #dlg-death opens!
    const apBtn = page.locator('#btn-autopilot');
    if (await apBtn.isVisible({ timeout: 2_000 }).catch(() => false)) {
      const pressed = await apBtn.getAttribute('aria-pressed');
      if (pressed !== 'true') await apBtn.click();
    }
    const speedSel = page.locator('#speed-select');
    if (await speedSel.isVisible({ timeout: 2_000 }).catch(() => false)) {
      await speedSel.selectOption('16');
    }

    let sawDeath = false;
    let sawAutopilotReason = false;
    let lastDiag = null;
    for (let iter = 0; iter < 900; iter++) {
      if (await page.locator('#dlg-death[open]').isVisible({ timeout: 50 }).catch(() => false)) {
        sawDeath = true;
        break;
      }
      if (await page.locator('#dlg-interrupt[open]').isVisible({ timeout: 50 }).catch(() => false)) {
        const reasonBanner = page.locator('#intr-autopilot-reason');
        if (!sawAutopilotReason && (await reasonBanner.isVisible({ timeout: 50 }).catch(() => false))) {
          const reasonTxt = ((await reasonBanner.textContent()) || '').trim();
          if (reasonTxt.length > 5) {
            sawAutopilotReason = true;
            await maybeShot(page, '11b_autopilot_guardrail_reason.png');
          }
        }
        await page.locator('#dlg-interrupt button.intr-choice-btn:not(:disabled), #dlg-interrupt .choice-btn').first().click().catch(() => {});
        await page.locator('#dlg-interrupt[open]').waitFor({ state: 'hidden', timeout: 2500 }).catch(() => {});
        continue;
      }
      const stepRes = await page.evaluate(async () => {
        const { rpc } = await import('/js/rpc.js');
        const { state } = await import('/js/state.js');
        const { resync, renderAll, applyCommand } = await import('/js/actions.js');
        const ov = (state.bundle && state.bundle.overview) || {};
        if (ov.alive === false) {
          renderAll();
          return { alive: false };
        }
        let diag = {};
        try {
          const delta = await rpc('sim.advance', {
            timeline_id: state.timelineId,
            expected_seq: state.headSeq,
            ticks: 120,
          });
          diag = {
            tick: delta && delta.tick,
            ticksExecuted: delta && delta.ticks_executed,
            pausedByMilestone: Boolean(delta && delta.paused_by_milestone),
            pausedByInterrupt: Boolean(delta && delta.paused_by_interrupt),
            pausedReason: delta && delta.paused_reason,
            pendingInterrupts: delta && delta.pending_interrupts,
          };
          if (delta && delta.to_seq !== undefined) state.headSeq = delta.to_seq;
          await resync();
          const nextOv = (state.bundle && state.bundle.overview) || {};
          const hasIntr = Boolean(state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0);
          if (!hasIntr && (diag.pausedByMilestone || Number(diag.ticksExecuted || 0) === 0) && nextOv.alive !== false) {
            await applyCommand('toggle_autopilot', { resume_after_pause: true }, { silentToast: true });
          }
        } catch (err) {
          diag = { err: String(err && (err.message || err)) };
          await resync();
        }
        return { alive: ((state.bundle && state.bundle.overview) || {}).alive !== false, diag };
      });
      if (!stepRes.alive) {
        await expect(page.locator('#dlg-death[open]')).toBeVisible({ timeout: 5_000 });
        sawDeath = true;
        break;
      }
      if (iter === 899) {
        lastDiag = stepRes.diag;
      }
    }

    expect(sawDeath, `Did not reach death; lastDiag=${JSON.stringify(lastDiag)}`).toBe(true);
    const deathText = (await page.locator('#dlg-death').textContent()) || '';
    // V32-UI-11 / V32-L10N-15 / V32-L10N-17: No literal "· ru" peer country leak, no raw ISO3, no cryptic "ОПС" / "ОПЖ".
    expect(deathText).not.toMatch(/·\s*(ru|en)\s*—/);
    expect(deathText).not.toMatch(/\b(ETH|USA|DEU|UKR|JPN|BRA|IND|NGA)\b/);
    expect(deathText).not.toContain('ОПС');
    expect(deathText).not.toContain('ОПЖ');
    await maybeShot(page, '12_death_epilogue_v320.png');

    // Pass to Heir at 16x speed -> MUST succeed with zero false Ironman toast (SA-77)!
    const heirBtn = page.locator('#dlg-death button[data-heir-id]').first();
    await expect(heirBtn).toBeVisible({ timeout: 5_000 });
    await heirBtn.click();
    await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 10_000 });
    await waitForWorkstationReady(page);
    const errToasts = (await page.locator('#toast-bar .toast-err').allTextContents()).join(' ');
    expect(errToasts).not.toMatch(/железн|ironman/i);
    await maybeShot(page, '13_heir_gen2_succession.png');

    expect(pageErrors).toEqual([]);
  });
});
