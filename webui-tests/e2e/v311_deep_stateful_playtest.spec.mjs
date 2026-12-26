import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
} from './helpers/workstation_assertions.mjs';

const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';

async function auditDeepSurface(page, label, findings, { lang = 'ru' } = {}) {
  const issues = await page.evaluate((expectedLang) => {
    const out = [];
    const vw = window.innerWidth;
    const vh = window.innerHeight;

    if (document.documentElement.scrollWidth > vw + 2) {
      out.push({ kind: 'page_h_overflow', detail: `${document.documentElement.scrollWidth} > ${vw}` });
    }

    const topbar = document.querySelector('header.topbar');
    if (topbar && topbar.offsetParent !== null && topbar.scrollWidth > topbar.clientWidth + 2) {
      out.push({ kind: 'topbar_overflow', detail: `${topbar.scrollWidth} > ${topbar.clientWidth}` });
    }

    const pats = [
      { name: 'object_object', re: /\[object\s+Object\]/ },
      { name: 'undefined_nan', re: /\b(?:undefined|NaN)\b/ },
      { name: 'raw_macro', re: /\{\{|\}\}/ },
      { name: 'missing_key', re: /\[missing:/ },
      { name: 'dev_jargon', re: /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/ },
    ];
    if (expectedLang === 'en') {
      pats.push({ name: 'cyrillic_in_en', re: /[А-Яа-яЁё]{3,}/ });
    }
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    const seen = new Set();
    let n;
    while ((n = walker.nextNode())) {
      const txt = (n.nodeValue || '').trim();
      if (!txt) continue;
      const el = n.parentElement;
      if (!el || el.tagName === 'SCRIPT' || el.tagName === 'STYLE' || el.tagName === 'TITLE') continue;
      if (el.closest('dialog:not([open]), .hidden')) continue;
      // Exclude language selector option names like "Русский" when checking EN purity
      if (el.closest('select[id*="lang"], #set-lang, #mm-lang-select')) continue;
      const st = getComputedStyle(el);
      if (st.display === 'none' || st.visibility === 'hidden' || st.opacity === '0') continue;
      const r = el.getBoundingClientRect();
      if (r.width < 1 && r.height < 1) continue;
      for (const p of pats) {
        if (p.re.test(txt)) {
          const key = `${p.name}:${txt.slice(0, 60)}`;
          if (!seen.has(key)) {
            seen.add(key);
            out.push({ kind: `text_${p.name}`, detail: `"${txt.slice(0, 80)}" in <${el.tagName.toLowerCase()}>` });
          }
        }
      }
    }

    // Open inline mutation inputs outside <dialog>
    for (const panel of document.querySelectorAll('.center-panel:not(.hidden)')) {
      for (const inp of panel.querySelectorAll('input, select, textarea')) {
        if (inp.closest('dialog, .hidden')) continue;
        if (inp.dataset.filterControl === 'true' || inp.type === 'hidden') continue;
        const r = inp.getBoundingClientRect();
        if (r.width < 1 || r.height < 1) continue;
        out.push({ kind: 'open_inline_form', detail: `<${inp.tagName.toLowerCase()} id="${inp.id}">` });
      }
    }

    // Open dialog fits viewport
    const dlg = document.querySelector('dialog[open]');
    if (dlg) {
      const dr = dlg.getBoundingClientRect();
      if (dr.right > vw + 2 || dr.bottom > vh + 2 || dr.left < -2 || dr.top < -2) {
        out.push({ kind: 'modal_outside_viewport', detail: `#${dlg.id} (${Math.round(dr.width)}x${Math.round(dr.height)})` });
      }
    }

    // Visible error toasts
    for (const toast of document.querySelectorAll('#toast-bar .toast-err, dialog[open] .toast-err')) {
      const r = toast.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        out.push({ kind: 'error_toast', detail: toast.textContent.trim() });
      }
    }

    // Button overflow inside visible cards/modals
    for (const card of document.querySelectorAll('.card, .side-card, .sub-card, dialog[open] .modal-frame')) {
      if (card.closest('.hidden')) continue;
      const cr = card.getBoundingClientRect();
      if (cr.width < 1 || cr.height < 1) continue;
      for (const btn of card.querySelectorAll('button')) {
        if (btn.closest('.sub-nav, .data-table-wrap, .hidden')) continue;
        const br = btn.getBoundingClientRect();
        if (br.width < 1 || br.height < 1) continue;
        if (br.right > cr.right + 3) {
          out.push({ kind: 'btn_overflow_card', detail: `btn "${btn.textContent.trim().slice(0, 36)}" right=${Math.round(br.right)} > ${Math.round(cr.right)}` });
        }
      }
    }

    return out;
  }, lang);

  if (issues.length) {
    findings.push({ screen: label, issues });
  }
  if (SHOT_DIR) {
    fs.mkdirSync(SHOT_DIR, { recursive: true });
    await page.screenshot({ path: path.join(SHOT_DIR, `${label}.png`), fullPage: false });
  }
  return issues;
}

async function launchScenario(page, scenarioId, seed = 311777) {
  await openLaunchStudio(page, 'scenario', true);
  const card = page.locator(`[data-pick-scen="${scenarioId}"]`);
  await expect(card).toBeVisible({ timeout: 10_000 });
  await card.click();
  const seedInput = page.locator('#launch-seed-input');
  if (await seedInput.isVisible().catch(() => false)) {
    await seedInput.fill(String(seed));
  }
  await page.locator('#btn-launch-begin').click();
  await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
  await waitForWorkstationReady(page);
  await dismissInterruptIfOpen(page);
}

test.describe('v3.1.1 Pass 2 Deep Stateful Interactive Playtest (Family, Business, Credit, Trade, Queue, Politics, Crime, EN & A11y Themes)', () => {
  test('Deep stateful flows across curated scenarios, live mutations, queues, EN locale & a11y themes', async ({ page }) => {
    test.setTimeout(240_000);
    const findings = [];
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') consoleErrors.push(msg.text());
    });
    page.on('pageerror', (err) => pageErrors.push(String(err)));

    await page.addInitScript(() => {
      window.birthseedDesktop = {
        platform: 'linux',
        isElectron: true,
        windowAction: async () => {},
        windowMinimize: async () => {},
        windowToggleMaximize: async () => {},
        windowClose: async () => {},
        openSaveFolder: async () => {},
        setLang: async () => {},
        getNativeTheme: async () => 'light',
      };
    });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=ru', { waitUntil: 'domcontentloaded' });
    await waitForWorkstationReady(page);

    // =========================================================================
    // SLICE 1: Partnered / Married + Children + Family Planning + Parenting + Elder Care
    // =========================================================================
    await launchScenario(page, 'three_gen_dynasty', 311101);
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'obsidian'));
    await page.waitForTimeout(250);

    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="social"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_01_dynasty_social_partner_ru', findings);

    // Open Family Planning modal from Partner Spotlight
    if (await page.locator('#btn-spotlight-family-plan').isVisible().catch(() => false)) {
      await page.locator('#btn-spotlight-family-plan').click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_02_modal_family_planning_ru', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(180);
    }

    // Open Joint Household Budget modal
    if (await page.locator('[data-open-soc-modal="budget"]').isVisible().catch(() => false)) {
      await page.locator('[data-open-soc-modal="budget"]').click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_03_modal_joint_budget_ru', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(180);
    }

    // Open Family Tree with multi-gen dynasty
    await page.locator('[data-people-sub="kinship"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_04_dynasty_family_tree_ru', findings);

    // Check Career employed view + Job Search / Career modals
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="career"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_05_dynasty_career_employed_ru', findings);

    // Check Housing owned/rented view
    await page.locator('[data-life-sub="housing"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_06_dynasty_housing_ru', findings);

    // =========================================================================
    // SLICE 2: Active Business + Credit Borrow/Repay + Live Market Trade + Planned Queue
    // =========================================================================
    await launchScenario(page, 'zurich_property_baron', 311202);
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'obsidian'));
    await page.waitForTimeout(250);

    // Money -> Balance & Credit: verify SA-32 (CHF Total Assets > 0) and SA-30 (Borrow gated when income=0, zero error toast)
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="balance"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_07_baron_balance_credit_ru', findings);

    // SA-32: Zurich CHF Total Assets must NOT be CHF 0.00 and cash donut bucket must be > 0%
    const baronBalanceCheck = await page.evaluate(() => {
      const kpis = Array.from(document.querySelectorAll('#money-content .kpi-box')).map((b) => ({
        lbl: (b.querySelector('.kpi-lbl')?.textContent || '').trim(),
        val: (b.querySelector('.kpi-val')?.textContent || '').trim(),
      }));
      const totalAssetsKpi = kpis.find((k) => /Всего активов|Total Assets/i.test(k.lbl));
      const cashLegend = Array.from(document.querySelectorAll('#money-content .donut-leg-row'))
        .find((r) => /Ликвидные деньги|Liquid Cash/i.test(r.textContent || ''))?.textContent || '';
      return { totalAssetsVal: totalAssetsKpi?.val || '', cashLegend };
    });
    expect(baronBalanceCheck.totalAssetsVal, 'SA-32: Zurich Total Assets must be non-zero CHF').not.toMatch(/^[^\d]*0\.00$/);
    expect(baronBalanceCheck.cashLegend, 'SA-32: Liquid Cash donut bucket must not be 0.0%').not.toMatch(/\b0\.0%\b/);

    if (await page.locator('[data-open-credit="borrow"]').first().isVisible().catch(() => false)) {
      await page.locator('[data-open-credit="borrow"]').first().click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_08_modal_credit_borrow_ru', findings);
      const submitBorrow = page.locator('#btn-credit-modal-submit');
      if (await submitBorrow.isVisible().catch(() => false)) {
        await submitBorrow.click();
        await page.waitForTimeout(450);
      } else {
        await page.keyboard.press('Escape');
      }
      await auditDeepSurface(page, 'p2_09_baron_balance_after_borrow_ru', findings);

      // Open Repay modal now that debt exists
      if (await page.locator('[data-open-credit="repay"]').first().isVisible().catch(() => false)) {
        await page.locator('[data-open-credit="repay"]').first().click();
        await page.waitForTimeout(250);
        await auditDeepSurface(page, 'p2_10_modal_credit_repay_ru', findings);
        await page.keyboard.press('Escape');
        await page.waitForTimeout(180);
      }
    } else {
      // SA-30: When unemployed with $0 qualifying income, Borrow must be cleanly disabled (cmd-locked) with zero error toast
      const lockedBorrow = page.locator('#credit-borrowing-card button.cmd-locked');
      await expect(lockedBorrow).toBeVisible();
      await expect(page.locator('#toast-bar .toast-err')).toHaveCount(0);
    }

    // Money -> Markets: open Trade modal & execute a live buy!
    await page.locator('[data-money-sub="markets"]').click();
    await page.waitForTimeout(300);
    const tradeBtn = page.locator('#money-content button[data-trade-idx]').first();
    if (await tradeBtn.isVisible().catch(() => false)) {
      await tradeBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_11_modal_market_trade_ru', findings);
      const buyBtn = page.locator('dialog[open] button[data-trade-side="buy"], dialog[open] #btn-mkt-buy, dialog[open] .cmd-primary').first();
      if (await buyBtn.isVisible().catch(() => false)) {
        await buyBtn.click();
        await page.waitForTimeout(400);
      }
      if (await page.locator('dialog[open]').count()) {
        await page.keyboard.press('Escape');
        await page.waitForTimeout(180);
      }
      await auditDeepSurface(page, 'p2_12_markets_after_buy_ru', findings);
    }

    // Money -> Business: Found a Business & open Business Levers modal!
    await page.locator('[data-money-sub="businesses"]').click();
    await page.waitForTimeout(300);
    const foundBtn = page.locator('#money-content button[id*="biz-launch"], #money-content [data-open-biz-launch], #money-content button.cmd-primary').first();
    if (await foundBtn.isVisible().catch(() => false)) {
      await foundBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_13_modal_business_launch_ru', findings);
      const launchSubmit = page.locator('#dlg-business-launch button[type="submit"], #dlg-business-launch .cmd-primary').first();
      if (await launchSubmit.isVisible().catch(() => false)) {
        await launchSubmit.click();
        await page.waitForTimeout(500);
      }
      if (await page.locator('dialog[open]').count()) {
        await page.keyboard.press('Escape');
        await page.waitForTimeout(180);
      }
      await auditDeepSurface(page, 'p2_14_business_active_card_ru', findings);

      const leversBtn = page.locator('#money-content [data-open-biz-levers], #money-content [data-biz-levers]').first();
      if (await leversBtn.isVisible().catch(() => false)) {
        await leversBtn.click();
        await page.waitForTimeout(250);
        await auditDeepSurface(page, 'p2_15_modal_business_levers_ru', findings);
        await page.keyboard.press('Escape');
        await page.waitForTimeout(180);
      }
    }

    // World -> Atlas -> Open Trip, Language Course, and Relocation modals (and queue a paused action!)
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await page.waitForTimeout(300);

    // Click a foreign country on Atlas (e.g., DEU via table or direct click)
    const tableToggle = page.locator('#world-content [data-atlas-view="table"]');
    if (await tableToggle.isVisible().catch(() => false)) {
      await tableToggle.click();
      await page.waitForTimeout(250);
      const deuRow = page.locator('#world-content [data-atlas-select="DEU"], #world-content tr[data-iso="DEU"]').first();
      if (await deuRow.isVisible().catch(() => false)) {
        await deuRow.click();
        await page.waitForTimeout(250);
      }
      const mapToggle = page.locator('#world-content [data-atlas-view="map"]');
      if (await mapToggle.isVisible().catch(() => false)) {
        await mapToggle.click();
        await page.waitForTimeout(250);
      }
    }

    const tripBtn = page.locator('#world-content [data-atlas-trip]').first();
    if (await tripBtn.isVisible().catch(() => false)) {
      await tripBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_16_modal_trip_ru', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(180);
    }

    const langBtn = page.locator('#world-content [data-atlas-lang]').first();
    if (await langBtn.isVisible().catch(() => false)) {
      await langBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_17_modal_lang_course_ru', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(180);
    }

    const relocBtn = page.locator('#world-content [data-atlas-relocate-modal]').first();
    if (await relocBtn.isVisible().catch(() => false)) {
      await relocBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_18_modal_relocate_country_ru', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(180);
    }

    // Queue an action while paused (Buy Property / Mortgage OR Planned Action Queue check)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="housing"]').click();
    await page.waitForTimeout(250);
    const buyPropBtn = page.locator('#life-content [data-open-property-buy]').first();
    if (await buyPropBtn.isVisible().catch(() => false)) {
      await buyPropBtn.click();
      await page.waitForTimeout(250);
      const queuePropSubmit = page.locator('#dlg-property-buy .cmd-primary').first();
      if (await queuePropSubmit.isVisible().catch(() => false)) {
        await queuePropSubmit.click();
        await page.waitForTimeout(450);
      } else {
        await page.keyboard.press('Escape');
      }
    }
    const queueBtn = page.locator('#btn-planned-queue');
    if (await queueBtn.isVisible().catch(() => false)) {
      await queueBtn.click();
      await page.waitForTimeout(250);
      await auditDeepSurface(page, 'p2_19_popover_planned_queue_ru', findings);
      await queueBtn.click();
      await page.waitForTimeout(180);
    }

    // =========================================================================
    // SLICE 3: Politics / Campaign & Underworld / Syndicate + Decision Interrupt Minimize
    // =========================================================================
    await launchScenario(page, 'clean_hands_politician', 311303);
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="civic"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_20_politician_civic_ru', findings);

    await launchScenario(page, 'medellin_underworld_kingpin', 311304);
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="crime"]').click();
    await page.waitForTimeout(300);
    await auditDeepSurface(page, 'p2_21_underworld_crime_syndicate_ru', findings);

    // Step until a decision interrupt appears, capture + test Minimize -> Reopen!
    for (let step = 0; step < 8; step++) {
      if (await page.locator('#dlg-interrupt[open]').isVisible().catch(() => false)) break;
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(450);
    }
    if (await page.locator('#dlg-interrupt[open]').isVisible().catch(() => false)) {
      await auditDeepSurface(page, 'p2_22_modal_interrupt_open_ru', findings);
      const minBtn = page.locator('#btn-interrupt-minimize');
      if (await minBtn.isVisible().catch(() => false)) {
        await minBtn.click();
        await page.waitForTimeout(250);
        await auditDeepSurface(page, 'p2_23_interrupt_minimized_dock_ru', findings);
        const reopenBtn = page.locator('#opp-list button, .opp-card button').first();
        if (await reopenBtn.isVisible().catch(() => false)) {
          await reopenBtn.click();
          await page.waitForTimeout(220);
        }
      }
      await dismissInterruptIfOpen(page);
    }

    // =========================================================================
    // SLICE 4: English Locale (lang=en) + High Contrast & Okabe-Ito A11y Themes
    // =========================================================================
    await page.goto('/?lang=en', { waitUntil: 'domcontentloaded' });
    await waitForWorkstationReady(page);
    await page.waitForTimeout(300);
    const mmCont = page.locator('#btn-menu-continue');
    if (await mmCont.isVisible().catch(() => false)) {
      await mmCont.click();
      await expect(page.locator('#main-menu-overlay')).toBeHidden({ timeout: 5_000 });
    }
    await dismissInterruptIfOpen(page);

    // Switch to light theme in EN and inspect Story, Life, Money, World, People
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));
    await page.waitForTimeout(250);
    // SA-31: Zero Cyrillic leak in #badge-timeline when switching from RU scenario to EN
    const enTimelineText = (await page.locator('#badge-timeline').textContent()) || '';
    expect(enTimelineText, `SA-31: #badge-timeline leaked Cyrillic in EN: ${enTimelineText}`).not.toMatch(/[А-Яа-яЁё]/);
    await auditDeepSurface(page, 'p2_24_en_light_story_1280', findings, { lang: 'en' });

    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await page.waitForTimeout(250);
    await auditDeepSurface(page, 'p2_25_en_light_life_profile_1280', findings, { lang: 'en' });

    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await page.waitForTimeout(250);
    // SA-35: Zero wrapped minus sign in .kpi-val (single-line numeric KPIs)
    const wrappedKpis = await page.evaluate(() => {
      const bad = [];
      for (const el of document.querySelectorAll('#money-content .kpi-val')) {
        const txt = (el.textContent || '').trim();
        if (!txt || el.classList.contains('kpi-val-text')) continue;
        const st = getComputedStyle(el);
        const lh = parseFloat(st.lineHeight) || parseFloat(st.fontSize) * 1.3;
        const h = el.getBoundingClientRect().height;
        if (h > lh * 1.65) bad.push(`${txt} (h=${Math.round(h)} > lh=${Math.round(lh)})`);
      }
      return bad;
    });
    expect(wrappedKpis, `SA-35: wrapped numeric .kpi-val detected: ${wrappedKpis.join(', ')}`).toEqual([]);
    await auditDeepSurface(page, 'p2_26_en_light_money_cashflow_1280', findings, { lang: 'en' });

    await page.locator('#tab-world').click();
    await page.waitForTimeout(250);
    await auditDeepSurface(page, 'p2_27_en_light_world_atlas_1280', findings, { lang: 'en' });

    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="social"]').click();
    await page.waitForTimeout(250);
    await auditDeepSurface(page, 'p2_28_en_light_people_social_1280', findings, { lang: 'en' });

    // High Contrast Dark theme (canonical token data-theme="high_contrast")
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'high_contrast'));
    await page.waitForTimeout(220);
    await auditDeepSurface(page, 'p2_29_en_high_contrast_people_1280', findings, { lang: 'en' });

    // Okabe-Ito Colorblind-Safe theme on Money Cashflow + 1024x768 compact
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'okabe-ito'));
    await page.waitForTimeout(220);
    await auditDeepSurface(page, 'p2_30_en_okabe_ito_money_1280', findings, { lang: 'en' });

    await page.setViewportSize({ width: 1024, height: 768 });
    await page.waitForTimeout(220);
    // SA-36: Verify zero overlap in #kinship-card header and zero Side Hustle clipping at 1024x768
    const compact1024Audit = await page.evaluate(() => {
      const title = document.querySelector('#kinship-card .side-card-title');
      const btn = document.querySelector('#btn-view-kinship');
      const focusLbl = document.querySelector('.focus-card-btn[data-focus="scout_deals"] .focus-lbl');
      const tr = title ? title.getBoundingClientRect() : null;
      const br = btn ? btn.getBoundingClientRect() : null;
      return {
        kinshipOverlap: Boolean(tr && br && tr.right > br.left + 1),
        sideHustleClipped: Boolean(focusLbl && focusLbl.scrollWidth > focusLbl.clientWidth + 2),
      };
    });
    expect(compact1024Audit.kinshipOverlap, 'SA-36: #kinship-card title overlapped #btn-view-kinship at 1024x768').toBe(false);
    expect(compact1024Audit.sideHustleClipped, 'SA-36: Side Hustle focus label clipped at 1024x768').toBe(false);
    await auditDeepSurface(page, 'p2_31_en_okabe_ito_money_1024', findings, { lang: 'en' });

    if (SHOT_DIR) {
      fs.writeFileSync(
        path.join(SHOT_DIR, 'pass2_audit_report.json'),
        JSON.stringify({ findings, consoleErrors, pageErrors }, null, 2),
        'utf8',
      );
    }

    expect(pageErrors, `Uncaught page errors:\n${pageErrors.join('\n')}`).toEqual([]);
    expect(consoleErrors, `Console errors:\n${consoleErrors.join('\n')}`).toEqual([]);

    const summary = findings
      .map((f) => `${f.screen}: ${f.issues.map((i) => `[${i.kind}] ${i.detail}`).join(' | ')}`)
      .join('\n');
    expect(findings, `Pass 2 deep stateful audit findings:\n${summary}`).toEqual([]);
  });
});
