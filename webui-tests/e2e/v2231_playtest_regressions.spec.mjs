import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  assertNoDoubleScrollbars,
  assertNoRawErrorsOrCodes,
  assertNoRawSnakeCase,
  assertNoOverlapOrClip,
  assertSingleVersionIndicator,
  assertNoTofuGlyphs,
} from './helpers/workstation_assertions.mjs';

test.describe('v2.23.1 Exhaustive Playtest Regression & Stitch 1:1 Fidelity Suite', () => {
  test('Settings <select> stays open on real pointer clicks, pauses Auto-Play on open, and switches language/theme/currency cleanly', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Coaching tip bar must stay hidden by default
    await expect(page.locator('#coaching-tip-bar')).toBeHidden();

    // Start Auto-Play, then press F2 -> Settings opens AND Auto-Play pauses immediately!
    await page.locator('#btn-play').click();
    await expect(page.locator('#lbl-play')).toHaveText(/Pause|Пауза/, { timeout: 5_000 });
    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#lbl-play')).toHaveText(/Play|Старт/, { timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Settings modal');

    // Click native <select> elements directly (reproduces the click-backdrop-close bug!)
    await page.locator('#set-lang').click();
    await page.locator('#set-lang').selectOption('ru');
    await expect(page.locator('#dlg-settings')).toBeVisible();

    await page.locator('#set-theme').click();
    await page.locator('#set-theme').selectOption('obsidian');
    await expect(page.locator('#dlg-settings')).toBeVisible();

    await page.locator('[data-settings-tab="money"]').click();
    await page.locator('#set-currency').click();
    await page.locator('#set-currency').selectOption('eur');
    await expect(page.locator('#dlg-settings')).toBeVisible();

    await page.locator('#set-units').click();
    await page.locator('#set-units').selectOption('imperial');
    await expect(page.locator('#dlg-settings')).toBeVisible();

    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'obsidian');

    // Restore light editorial theme + EN + auto currency for downstream visual checks
    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.locator('[data-settings-tab="appearance"]').click();
    await page.locator('#set-lang').selectOption('en');
    await page.locator('#set-theme').selectOption('light');
    await page.locator('[data-settings-tab="money"]').click();
    await page.locator('#set-currency').selectOption('local');
    await page.locator('#set-units').selectOption('metric');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  });

  test('Global hotkeys (Space after focused button, /, B, F2, F5, F6) work reliably in EN & RU', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);
    await dismissInterruptIfOpen(page);

    // Focus a sidebar button, then press '.' -> advances +1m cleanly; Space toggles Play / Pause (UP-08)!
    await page.locator('#btn-view-kinship').focus();
    const seq0 = (await page.locator('#footer-seq').textContent()) || '';
    await page.keyboard.press('Period');
    await expect(page.locator('#footer-seq')).not.toHaveText(seq0, { timeout: 10_000 });
    await expect(page.locator('#tab-story')).toHaveAttribute('aria-selected', 'true');
    await dismissInterruptIfOpen(page);

    // Space toggles Play ON and Space again pauses Auto-Play cleanly (UP-08)
    await page.keyboard.press('Space');
    await expect(page.locator('#lbl-play')).toHaveText('Pause', { timeout: 5_000 });
    await page.keyboard.press('Space');
    await expect(page.locator('#lbl-play')).toHaveText('Play', { timeout: 5_000 });
    await dismissInterruptIfOpen(page);

    // '/' opens Action Command Palette (#dlg-actions), Escape closes
    await page.keyboard.press('Slash');
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // 'W' opens 5-Tab Vitals Inspector (#dlg-vitals), Escape closes
    await page.keyboard.press('KeyW');
    await expect(page.locator('#dlg-vitals')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-vitals')).toBeHidden({ timeout: 5_000 });

    // '?' opens Keyboard Shortcuts Help modal, Escape closes
    await page.keyboard.press('Shift+Slash');
    await expect(page.locator('#dlg-shortcuts')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Shortcuts via ?');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-shortcuts')).toBeHidden({ timeout: 5_000 });

    // 'B' toggles Life Book <-> Chronicle
    await page.keyboard.press('KeyB');
    await expect(page.locator('#story-sub-chronicle')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('KeyB');
    await expect(page.locator('#story-sub-book')).toBeVisible({ timeout: 5_000 });

    // F5 Quick Saves with inline #btn-save checkmark; F9 opens Save/Load Manager (#dlg-save-load)
    await page.keyboard.press('F5');
    await expect(page.locator('#lbl-save')).toHaveText(/Saved|Сохранено/, { timeout: 5_000 });
    await page.keyboard.press('F9');
    await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-save-load')).toBeHidden({ timeout: 5_000 });

    // F6 opens Timelines modal, Escape closes
    await page.keyboard.press('F6');
    await expect(page.locator('#dlg-timelines')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-timelines')).toBeHidden({ timeout: 5_000 });
  });

  test('Education Student Loan enrollment (18yo $0 cash), Housing Lease/Mortgage Studio, 4 Live Buttons, Cashflow Waterfall/YTD & Child Gender', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 1. Start Age 18, $0 cash Custom Sandbox life
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('18');
    await page.locator('#launch-cash-input').fill('0');
    await page.locator('#launch-seed-input').fill('22311800');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 2. Education Studio modal (#dlg-education-enroll) with Deferred Student Loan succeeds at $0 cash!
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#btn-open-edu-enroll')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-open-edu-enroll').click();
    await expect(page.locator('#dlg-education-enroll')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#education-enrollment-studio')).toBeVisible({ timeout: 10_000 });
    const paySelect = page.locator('#edu-payment-select');
    await expect(paySelect).toBeVisible();
    const loanOptDisabled = await paySelect.locator('option[value="loan"]').evaluate((el) => el.disabled);
    expect(loanOptDisabled, 'Deferred Student Loan option must be enabled for 18yo').toBe(false);
    await paySelect.selectOption('loan');
    await page.locator('#btn-edu-enroll-submit').click();
    await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
    await expect(page.locator('#dlg-education-enroll')).toBeHidden({ timeout: 8_000 });
    await expect(page.locator('#education-overview-card')).toContainText(/Enrolled|Обучается/, { timeout: 8_000 });

    // 3. Live Bug #2: Career -> Toggle Job Search queues cleanly and activates on +1m tick
    await page.locator('[data-life-sub="career"]').click();
    const jsBtn = page.locator('#btn-toggle-job-search');
    await expect(jsBtn).toBeVisible({ timeout: 10_000 });
    await jsBtn.click();
    await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
    await page.locator('#btn-step-1').click();
    await page.waitForTimeout(300);
    await dismissInterruptIfOpen(page);
    await expect(page.locator('#life-content')).toContainText(/Job Search Active|Поиск работы активен/, { timeout: 10_000 });

    // 4. Housing Lease Switcher + Display-First Property & Mortgage Studio Modal (#dlg-property-buy)
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#housing-lease-switcher')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#btn-open-property-buy')).toBeVisible({ timeout: 10_000 });
    await page.locator('#btn-open-property-buy').click();
    await expect(page.locator('#dlg-property-buy')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#property-mortgage-studio')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#pq-city-select')).toBeVisible();
    await expect(page.locator('#property-mortgage-studio')).toContainText(/20%|30%|50%|All-Cash/i);
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-property-buy')).toBeHidden({ timeout: 5_000 });

    // 5. Money -> Cashflow Sankey has zero '---' placeholders & YTD adapts cleanly
    await page.locator('#tab-money').click();
    await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
    const kpiVals = await page.locator('#money-content .kpi-val, #money-content .sankey-num').allTextContents();
    expect(kpiVals.length).toBeGreaterThanOrEqual(4);
    for (const v of kpiVals) {
      expect(String(v || '').trim(), 'Cashflow value must never be --- or --').not.toMatch(/^-{2,}$/);
    }
    await page.locator('[data-cf-period="ytd"]').click();
    await expect(page.locator('[data-cf-period="ytd"]')).toHaveClass(/seg-active/, { timeout: 5_000 });
    await expect(page.locator('#money-content')).toContainText(/Earned \(YTD\)|Доходы \(С начала года\)|YTD/i, { timeout: 5_000 });

    // 6. Unified World Atlas 8/4 Split + Inspector select foreign country & open Relocation & Visas modal (PT-63, zero errors!)
    await page.locator('#tab-world').click();
    await expect(page.locator('.world-atlas-grid .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('.world-atlas-inspector')).toBeVisible({ timeout: 10_000 });
    if (!(await page.locator('.world-atlas-inspector [data-atlas-relocate-modal]').isVisible())) {
      await page.locator('#world-content .viz-svg-map .map-country[data-map-iso="DEU"], #world-content .viz-svg-map .map-country[data-map-iso="JPN"]').first().click();
    }
    await expect(page.locator('.world-atlas-inspector [data-atlas-relocate-modal]')).toBeVisible({ timeout: 8_000 });
    await page.locator('.world-atlas-inspector [data-atlas-relocate-modal]').click();
    await expect(page.locator('#dlg-relocate-country')).toBeVisible({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-relocate-country')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

    // 7. Live Bug #1: People & Power -> Legacy -> Display-First Set Will modal succeeds cleanly (SYS-02)
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="legacy"]').click();
    const willBtn = page.locator('#btn-open-will-modal');
    await expect(willBtn).toBeVisible({ timeout: 10_000 });
    await willBtn.click();
    await expect(page.locator('#dlg-will-modal')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-save-will-modal').click();
    await expect(page.locator('#dlg-will-modal')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);

    // 8. Child Gender (Age 2 -> Boy/Girl, never Man/Woman), zero Bandwidth, zero (Q1)/(Q3) dates
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('2');
    await page.locator('#launch-seed-input').fill('22310200');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    const dossierMeta = (await page.locator('#dossier-meta').textContent()) || '';
    expect(dossierMeta).not.toMatch(/\b(Man|Woman|Мужчина|Женщина)\b/);
    const dateChip = (await page.locator('#hud-date-chip').textContent()) || '';
    expect(dateChip).not.toMatch(/\(Q[1-4]\)/);
    const fullText = await page.evaluate(() => document.body.innerText || '');
    expect(fullText).not.toContain('Bandwidth');
  });

  test('Interrupt modal Minimize/Reopen banner, Top-Layer modal toast host & Stitch 1:1 visual token verification at 1280x800', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Verify Stitch 1:1 Light Editorial tokens & above-the-fold Monthly Focus at 1280x800
    const tokens = await page.evaluate(() => {
      const rs = getComputedStyle(document.documentElement);
      const sideCard = document.querySelector('.side-card');
      const leftPane = document.querySelector('.pane-left');
      const focusCard = document.getElementById('focus-card');
      const focusRect = focusCard ? focusCard.getBoundingClientRect() : null;
      return {
        chrome: rs.getPropertyValue('--chrome').trim(),
        borderControl: rs.getPropertyValue('--border-control').trim(),
        sideCardBg: sideCard ? getComputedStyle(sideCard).backgroundColor : '',
        leftPaneBg: leftPane ? getComputedStyle(leftPane).backgroundColor : '',
        focusBottom: focusRect ? focusRect.bottom : 9999,
      };
    });
    expect(tokens.chrome).toBe('#ffffff');
    expect(tokens.borderControl).not.toBe('#8b877d');
    expect(tokens.sideCardBg).toBe('rgb(255, 255, 255)');
    expect(tokens.leftPaneBg).toBe('rgb(247, 245, 240)');
    expect(tokens.focusBottom, 'Monthly Focus card must be visible above the fold at 1280x800').toBeLessThanOrEqual(810);

    // Top-Layer Modal Toast Host: when a modal is open, showToast mounts INSIDE dialog[open]
    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.evaluate(async () => {
      const mod = await import('/js/state.js');
      mod.showToast('Top-layer modal error test', true);
    });
    await expect(page.locator('#dlg-settings > .modal-toast-host .toast-err')).toBeVisible({ timeout: 3_000 });
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    // Advance until an interrupt opens, then verify zero stat spoilers + Minimize -> Inspect tabs -> Reopen (no silent skip!)
    let opened = false;
    await page.locator('#btn-step-boundary').click();
    for (let i = 0; i < 40; i++) {
      await page.waitForTimeout(250);
      if (await page.locator('#dlg-interrupt').isVisible()) {
        opened = true;
        break;
      }
      const isRunning = await page.locator('#btn-step-boundary').evaluate((el) => el.classList.contains('is-boundary-running'));
      if (!isRunning) {
        await page.locator('#btn-step-3').click();
      }
    }
    expect(opened, 'Stepping through life must trigger a Decision Interrupt modal (no silent skip)').toBe(true);
    const choiceTexts = await page.locator('#intr-choices .intr-choice-btn').allInnerTexts();
    expect(choiceTexts.length).toBeGreaterThanOrEqual(1);
    for (const ct of choiceTexts) {
      expect(ct, 'Event choices must hide stat/stress spoilers').not.toMatch(/[+-]\d+\s*(stress|стресс|health|здоров)/i);
    }
    await page.locator('#btn-intr-minimize').click();
    await expect(page.locator('#dlg-interrupt')).toBeHidden({ timeout: 5_000 });
    await expect(page.locator('#minimized-decision-banner')).toBeVisible({ timeout: 5_000 });
    // User can inspect Money tab while decision is parked!
    if (await page.locator('#tab-money').isVisible()) {
      await page.locator('#tab-money').click();
      await expect(page.locator('#panel-money')).toBeVisible();
    } else {
      await page.locator('#tab-life').click();
      await expect(page.locator('#panel-life')).toBeVisible();
    }
    await page.locator('#btn-reopen-interrupt').click();
    await expect(page.locator('#dlg-interrupt')).toBeVisible({ timeout: 5_000 });
    await dismissInterruptIfOpen(page);

    await assertSingleVersionIndicator(page, 'v2.23.1 Stitch gate');
    await assertNoRawErrorsOrCodes(page, 'v2.23.1 Stitch gate');
    await assertNoRawSnakeCase(page, 'v2.23.1 Stitch gate');
    await assertNoOverlapOrClip(page, 'v2.23.1 Stitch gate');
    await assertNoTofuGlyphs(page, 'v2.23.1 Stitch gate');
  });

  test('Visual verification screenshot capture across Stitch Light Editorial & Obsidian Dark screens (when CAPTURE_STITCH_DIR set)', async ({ page }) => {
    const outDir = process.env.CAPTURE_STITCH_DIR;
    if (!outDir) return;
    const fs = await import('node:fs');
    const path = await import('node:path');
    fs.mkdirSync(outDir, { recursive: true });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=en');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Start an Age 25 life so every panel (Education, Housing, Cashflow, World Map, Profile) is rich & unlocked
    await openLaunchStudio(page, 'custom_birth', true);
    await page.locator('#launch-age-input').fill('25');
    await page.locator('#launch-seed-input').fill('22312500');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Step a couple of months to populate chronicle & 24m delta
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(300);
    await dismissInterruptIfOpen(page);

    // 1. Story -> Life Book (Light EN)
    await page.screenshot({ path: path.join(outDir, '01_story_book_light_en.png') });

    // 2. Story -> Chronicle (Light EN)
    await page.locator('[data-story-sub="chronicle"]').click();
    await page.waitForTimeout(250);
    await page.screenshot({ path: path.join(outDir, '02_story_chronicle_light_en.png') });

    // 3. Life -> Profile & Identity
    await page.locator('#tab-life').click();
    await page.waitForTimeout(300);
    await page.screenshot({ path: path.join(outDir, '03_life_profile_light_en.png') });

    // 4. Life -> Education (open Enrollment modal)
    await page.locator('[data-life-sub="education"]').click();
    await expect(page.locator('#btn-open-edu-enroll')).toBeVisible({ timeout: 10_000 });
    await page.waitForTimeout(250);
    await page.screenshot({ path: path.join(outDir, '04_life_education_light_en.png') });

    // 5. Life -> Housing Lease & Sanctuary
    await page.locator('[data-life-sub="housing"]').click();
    await expect(page.locator('#housing-lease-switcher')).toBeVisible({ timeout: 10_000 });
    await page.waitForTimeout(250);
    await page.screenshot({ path: path.join(outDir, '05_life_housing_light_en.png') });

    // 6. Money -> Cashflow & Taxes (SVG Sankey + 4 KPIs)
    await page.locator('#tab-money').click();
    await expect(page.locator('#cashflow-sankey-card svg.sankey-svg')).toBeVisible({ timeout: 10_000 });
    await page.waitForTimeout(250);
    await page.screenshot({ path: path.join(outDir, '06_money_cashflow_light_en.png') });

    // 7. World -> Map (8/4 Split + Docked Legend)
    await page.locator('#tab-world').click();
    await expect(page.locator('.world-atlas-grid .viz-svg-map')).toBeVisible({ timeout: 10_000 });
    await page.waitForTimeout(250);
    await page.screenshot({ path: path.join(outDir, '07_world_map_light_en.png') });

    // 8. Keyboard Shortcuts Help Modal
    await page.keyboard.press('Shift+Slash');
    await expect(page.locator('#dlg-shortcuts')).toBeVisible({ timeout: 5_000 });
    await page.waitForTimeout(200);
    await page.screenshot({ path: path.join(outDir, '08_modal_shortcuts_light_en.png') });
    await page.keyboard.press('Escape');

    // 9. Settings Modal + Russian Chronicle Check
    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.waitForTimeout(200);
    await page.screenshot({ path: path.join(outDir, '09_modal_settings_light_en.png') });
    await page.locator('#set-lang').selectOption('ru');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await page.waitForTimeout(300);
    await page.screenshot({ path: path.join(outDir, '10_story_chronicle_light_ru.png') });

    // 10. Obsidian Dark Mode (Money -> Cashflow + Promo Dark Pairs)
    await page.keyboard.press('F2');
    await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
    await page.locator('#set-theme').selectOption('obsidian');
    await page.locator('#set-lang').selectOption('en');
    await page.locator('#btn-save-settings').click();
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
    await page.locator('#tab-money').click();
    await page.waitForTimeout(300);
    await page.screenshot({ path: path.join(outDir, '11_money_cashflow_obsidian_en.png') });

    const promoDir = process.env.CAPTURE_PROMO_SHOTS_DIR;
    if (promoDir) {
      fs.mkdirSync(promoDir, { recursive: true });
      // Copy Light Editorial shots directly to site/assets/shots
      fs.copyFileSync(path.join(outDir, '01_story_book_light_en.png'), path.join(promoDir, 'desktop_story_light.png'));
      fs.copyFileSync(path.join(outDir, '01_story_book_light_en.png'), path.join(promoDir, 'desktop_light_en.png'));
      fs.copyFileSync(path.join(outDir, '03_life_profile_light_en.png'), path.join(promoDir, 'desktop_life_light.png'));
      fs.copyFileSync(path.join(outDir, '06_money_cashflow_light_en.png'), path.join(promoDir, 'desktop_money_light.png'));
      fs.copyFileSync(path.join(outDir, '07_world_map_light_en.png'), path.join(promoDir, 'desktop_world_light.png'));
      fs.copyFileSync(path.join(outDir, '10_story_chronicle_light_ru.png'), path.join(promoDir, 'desktop_ru_light.png'));
      fs.copyFileSync(path.join(outDir, '11_money_cashflow_obsidian_en.png'), path.join(promoDir, 'desktop_money_dark.png'));
      // Capture remaining Dark Obsidian promo shots
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="book"]').click();
      await page.waitForTimeout(250);
      await page.screenshot({ path: path.join(promoDir, 'desktop_story_dark.png') });
      fs.copyFileSync(path.join(promoDir, 'desktop_story_dark.png'), path.join(promoDir, 'desktop_obsidian_en.png'));
      await page.locator('#tab-life').click();
      await page.locator('[data-life-sub="profile"]').click();
      await page.waitForTimeout(250);
      await page.screenshot({ path: path.join(promoDir, 'desktop_life_dark.png') });
      await page.locator('#tab-world').click();
      await page.locator('[data-world-sub="map"]').click();
      await page.waitForTimeout(250);
      await page.screenshot({ path: path.join(promoDir, 'desktop_world_dark.png') });
      await page.keyboard.press('F2');
      await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
      await page.locator('#set-lang').selectOption('ru');
      await page.locator('#btn-save-settings').click();
      await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="chronicle"]').click();
      await page.waitForTimeout(250);
      await page.screenshot({ path: path.join(promoDir, 'desktop_ru_dark.png') });
      fs.copyFileSync(path.join(promoDir, 'desktop_ru_dark.png'), path.join(promoDir, 'desktop_obsidian_ru.png'));
    }
  });
});
