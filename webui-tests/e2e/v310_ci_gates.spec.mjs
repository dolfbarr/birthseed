import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
  assertNoDoubleScrollbars,
  assertNoRawErrorsOrCodes,
  assertNoEnglishLeaksInRU,
  assertNoRawSnakeCase,
  assertNoOverlapOrClip,
  assertSingleVersionIndicator,
  assertNoTofuGlyphs,
  assertNoTextOverflowOrMidWordBreak,
  assertSettingsModalZeroTabJump,
} from './helpers/workstation_assertions.mjs';

const DEV_JARGON_RE = /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/;
const DINGBAT_RE = /[★✎✓🔒⚖]|💎/u;
const TUI_BRACKET_RE = /\[(?:Нужно:|Недоступно\]|Разрешено\])/;
const RAW_TEMPLATE_RE = /\{\{|\}\}/;
const JS_COERCE_RE = /\[object Object\]|\bundefined\b|\bNaN\b/;

async function launchCustomLife(page, { age, cash = 35000, seed, country = 'BGR' }) {
  await openLaunchStudio(page, 'custom_birth', true);
  if (country) {
    const countrySel = page.locator('#launch-country-select');
    if (await countrySel.count()) {
      await countrySel.selectOption(country).catch(() => {});
    }
  }
  await page.locator('#launch-age-input').fill(String(age));
  await page.locator('#launch-cash-input').fill(String(cash));
  await page.locator('#launch-seed-input').fill(String(seed));
  await page.locator('#btn-launch-begin').click();
  await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
  await waitForWorkstationReady(page);
  await dismissInterruptIfOpen(page);
}

/**
 * CI Gate 2: Display-First Form Ban — 0 non-filter <select>/<input>/<textarea>/<range>
 * visibly rendered inside .center-panel outside <dialog>.
 */
async function assertGate2DisplayFirst(page, label) {
  const leaks = await page.evaluate(() => {
    const bad = [];
    for (const panel of document.querySelectorAll('.center-panel')) {
      if (panel.classList.contains('hidden')) continue;
      const pst = getComputedStyle(panel);
      if (pst.display === 'none' || pst.visibility === 'hidden') continue;
      for (const el of panel.querySelectorAll('input, select, textarea')) {
        if (el.closest('dialog')) continue;
        if (el.getAttribute('type') === 'hidden') continue;
        if (el.getAttribute('data-filter-control') === 'true') continue;
        if (el.closest('.hidden')) continue;
        const st = getComputedStyle(el);
        const r = el.getBoundingClientRect();
        if (st.display === 'none' || st.visibility === 'hidden' || r.width < 1 || r.height < 1) continue;
        bad.push(`<${el.tagName.toLowerCase()} id="${el.id || ''}" name="${el.getAttribute('name') || ''}" class="${el.className || ''}">`);
      }
    }
    return bad;
  });
  expect(leaks, `CI Gate 2 (${label}): bare inline mutation controls inside .center-panel`).toEqual([]);
}

/**
 * CI Gate 3: Zero Raw Macros / [object Object] / undefined / NaN / Dev Jargon / Dingbats / Raw TUI Brackets.
 */
async function assertGate3ZeroLeaks(page, label, { allowJsonFormat = false } = {}) {
  const issues = await page.evaluate(({ allowJson }) => {
    const devRe = allowJson
      ? /\b(?:SVG|ISO3|DTO|SFC|RPC|SimLOD)\b/
      : /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/;
    const dingbatRe = /[★✎✓🔒⚖]|💎/u;
    const tuiRe = /\[(?:Нужно:|Недоступно\]|Разрешено\])/;
    const macroRe = /\{\{|\}\}/;
    const coerceRe = /\[object Object\]|\bundefined\b|\bNaN\b/;

    const roots = [
      document.querySelector('header.topbar'),
      document.querySelector('main.workstation'),
      document.querySelector('footer.bottombar'),
      ...Array.from(document.querySelectorAll('dialog[open]')),
    ].filter(Boolean);

    const bad = [];
    for (const root of roots) {
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
      let node;
      while ((node = walker.nextNode())) {
        const parent = node.parentElement;
        if (!parent) continue;
        if (parent.closest('script, style, code, pre, .hidden, dialog:not([open]), [aria-hidden="true"]')) continue;
        const st = getComputedStyle(parent);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        const txt = (node.nodeValue || '').trim();
        if (!txt) continue;
        if (macroRe.test(txt)) bad.push(`macro: "${txt.slice(0, 80)}"`);
        if (coerceRe.test(txt)) bad.push(`coercion: "${txt.slice(0, 80)}"`);
        if (devRe.test(txt)) bad.push(`dev-jargon: "${txt.slice(0, 80)}"`);
        if (dingbatRe.test(txt)) bad.push(`dingbat: "${txt.slice(0, 80)}"`);
        if (tuiRe.test(txt)) bad.push(`tui-bracket: "${txt.slice(0, 80)}"`);
      }
    }
    return Array.from(new Set(bad)).slice(0, 20);
  }, { allowJson: allowJsonFormat });
  expect(issues, `CI Gate 3 (${label}): raw macros/coercion/dev jargon/dingbats/TUI brackets`).toEqual([]);
}

/**
 * CI Gate 4: Zero bare empty table.data-table (0 tbody tr rows without .empty-state).
 */
async function assertGate4ZeroBareEmptyTables(page, label) {
  const bareTables = await page.evaluate(() => {
    const bad = [];
    for (const tbl of document.querySelectorAll('table.data-table')) {
      if (tbl.closest('.hidden, dialog:not([open])')) continue;
      const st = getComputedStyle(tbl);
      const r = tbl.getBoundingClientRect();
      if (st.display === 'none' || st.visibility === 'hidden' || r.width < 1 || r.height < 1) continue;
      const rows = tbl.querySelectorAll('tbody tr');
      if (rows.length === 0) {
        const card = tbl.closest('.card, .sub-card, .data-table-wrap');
        const hasEmpty = Boolean(card && card.querySelector('.empty-state'));
        if (!hasEmpty) {
          bad.push(`empty table id="${tbl.id || ''}" headers="${Array.from(tbl.querySelectorAll('th')).map((th) => th.textContent?.trim()).join('|').slice(0, 60)}"`);
        }
      }
    }
    return bad;
  });
  expect(bareTables, `CI Gate 4 (${label}): bare empty data-tables without emptyState()`).toEqual([]);
}

/**
 * CI Gate 6: Card button containment, vertical scroller zero horizontal overflow,
 * vertical-card alignment via Range.getBoundingClientRect(), and <input>/<select> measureText clip check.
 */
async function assertGate6GeometryAndClipping(page, label) {
  const report = await page.evaluate(() => {
    const buttonOverflows = [];
    const scrollOverflows = [];
    const verticalMisalign = [];
    const inputClips = [];

    // 1. Card button containment (button.right <= card.right + 1; exclude intentionally scrollable .data-table-wrap cells)
    for (const btn of document.querySelectorAll('.card .cmd-btn, .sub-card .cmd-btn, .acq-card .cmd-btn, .studio-tile .cmd-btn')) {
      if (btn.closest('.hidden, dialog:not([open]), .data-table-wrap')) continue;
      const st = getComputedStyle(btn);
      if (st.display === 'none' || st.visibility === 'hidden') continue;
      const br = btn.getBoundingClientRect();
      if (br.width < 1 || br.height < 1) continue;
      const card = btn.closest('.acq-card, .studio-tile, .sub-card, .card');
      if (!card) continue;
      const cr = card.getBoundingClientRect();
      if (cr.width < 1) continue;
      if (br.right > cr.right + 2 || br.left < cr.left - 2) {
        buttonOverflows.push(`"${(btn.textContent || '').trim().slice(0, 32)}" (${Math.round(br.right)} > card ${Math.round(cr.right)})`);
      }
    }

    // 2. Vertical scroll containers zero horizontal overflow (PT-35)
    for (const sel of ['.cmd-list', '.pane-scroll', '.center-scroll', 'dialog[open] .modal-body', '.notif-list']) {
      for (const el of document.querySelectorAll(sel)) {
        if (el.closest('.hidden, dialog:not([open])')) continue;
        const st = getComputedStyle(el);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        const r = el.getBoundingClientRect();
        if (r.width < 10 || r.height < 10) continue;
        if (el.scrollWidth > el.clientWidth + 2) {
          scrollOverflows.push(`${sel}#${el.id || ''} (${el.scrollWidth} > ${el.clientWidth})`);
        }
      }
    }

    // 3. Range.getBoundingClientRect() vertical-card alignment (PT-03 / AUD-UI-02: values left-aligned under labels)
    const checkVerticalPair = (lblEl, valEl, name) => {
      if (!lblEl || !valEl) return;
      if (lblEl.closest('.hidden') || valEl.closest('.hidden')) return;
      const lr = lblEl.getBoundingClientRect();
      const vr = valEl.getBoundingClientRect();
      if (lr.width < 1 || vr.width < 1) return;
      const range = document.createRange();
      range.selectNodeContents(valEl);
      const tr = range.getBoundingClientRect();
      if (tr.width < 1) return;
      // If label and value are stacked vertically (val below label), value text left edge should be close to label left edge (not right-flushed!)
      if (vr.top >= lr.bottom - 2 && Math.abs(tr.left - lr.left) > 24) {
        verticalMisalign.push(`${name}: labelLeft=${Math.round(lr.left)} vs textLeft=${Math.round(tr.left)} (val="${(valEl.textContent || '').trim()}")`);
      }
    };
    for (const chip of document.querySelectorAll('.book-stat-chip')) {
      checkVerticalPair(chip.querySelector('.book-stat-lbl'), chip.querySelector('.book-stat-val'), 'book-stat-chip');
    }
    const cfCash = document.getElementById('cf-cash');
    if (cfCash && cfCash.parentElement) {
      checkVerticalPair(cfCash.parentElement.querySelector('.kpi-lbl, .side-kpi-lbl, .muted'), cfCash, '#cf-cash');
    }
    const cfNw = document.getElementById('cf-nw');
    if (cfNw && cfNw.parentElement) {
      checkVerticalPair(cfNw.parentElement.querySelector('.kpi-lbl, .side-kpi-lbl, .muted'), cfNw, '#cf-nw');
    }

    // 4. <input>/<select> measureText clipping check on visible controls
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    if (ctx) {
      for (const el of document.querySelectorAll('dialog[open] select, dialog[open] input[type="text"], dialog[open] input[type="search"]')) {
        if (el.closest('.hidden')) continue;
        const st = getComputedStyle(el);
        const r = el.getBoundingClientRect();
        if (st.display === 'none' || st.visibility === 'hidden' || r.width < 30 || r.height < 10) continue;
        let txt = '';
        if (el.tagName === 'SELECT') {
          const opt = el.options && el.options[el.selectedIndex];
          txt = opt ? (opt.textContent || '').trim() : '';
        } else {
          txt = (el.value || el.getAttribute('placeholder') || '').trim();
        }
        if (!txt || txt.length > 48) continue;
        ctx.font = `${st.fontWeight || '400'} ${st.fontSize || '13px'} ${st.fontFamily || 'sans-serif'}`;
        const padL = parseFloat(st.paddingLeft) || 0;
        const padR = parseFloat(st.paddingRight) || 0;
        const avail = r.width - padL - padR;
        const measured = ctx.measureText(txt).width;
        if (avail > 20 && measured > avail + 12) {
          inputClips.push(`${el.tagName.toLowerCase()}#${el.id || ''}: text="${txt.slice(0, 30)}" (${Math.round(measured)}px > avail ${Math.round(avail)}px)`);
        }
      }
    }

    return { buttonOverflows, scrollOverflows, verticalMisalign, inputClips };
  });

  expect(report.buttonOverflows, `CI Gate 6 (${label}): card button overflow`).toEqual([]);
  expect(report.scrollOverflows, `CI Gate 6 (${label}): vertical scroller horizontal overflow`).toEqual([]);
  expect(report.verticalMisalign, `CI Gate 6 (${label}): vertical-card alignment leak`).toEqual([]);
  expect(report.inputClips, `CI Gate 6 (${label}): input/select text clipping`).toEqual([]);
}

/**
 * CI Gate 10: Enumerate ALL visible enabled command buttons carrying explicit static command attributes
 * and probe sim.preview so ZERO enabled buttons throw precondition validation errors.
 */
async function assertGate10ZeroErrorEnabledButtons(page, label) {
  const failures = await page.evaluate(async () => {
    const { rpc } = await import('/js/rpc.js');
    const { state } = await import('/js/state.js');
    const lang = state.lang || 'ru';
    const probes = [];
    const seen = new Set();

    for (const btn of document.querySelectorAll('main.workstation button:not([disabled])')) {
      if (btn.closest('.hidden, dialog:not([open])')) continue;
      const st = getComputedStyle(btn);
      const r = btn.getBoundingClientRect();
      if (st.display === 'none' || st.visibility === 'hidden' || r.width < 1 || r.height < 1) continue;

      let cmd = btn.getAttribute('data-cmd') || btn.getAttribute('data-bank-cmd') || btn.getAttribute('data-soc-cmd') || btn.getAttribute('data-pow-cmd') || '';
      if (!cmd) continue;
      // Skip commands that open modals or require dynamic user input not encoded on the trigger
      if (cmd.startsWith('__') || btn.hasAttribute('data-open-modal')) continue;

      let payload = {};
      const rawPay = btn.getAttribute('data-soc-payload') || btn.getAttribute('data-dossier-payload') || btn.getAttribute('data-payload') || '';
      if (rawPay) {
        try { payload = JSON.parse(rawPay); } catch { payload = {}; }
      } else if (cmd === 'deposit_savings' || cmd === 'withdraw_savings') {
        payload = { amount_local: 100000 };
      } else if (cmd === 'borrow_moneylender') {
        payload = { amount_local: 100000, term_months: 6 };
      } else if (cmd === 'swap_retail_fx') {
        payload = { target_currency: 'USD', direction: 'buy', amount_local: 50000 };
      } else if (btn.hasAttribute('data-pow-offense')) {
        payload = { offense_id: btn.getAttribute('data-pow-offense') };
      } else if (btn.hasAttribute('data-pow-arch')) {
        payload = { archetype: btn.getAttribute('data-pow-arch') };
      } else if (btn.hasAttribute('data-pow-racket')) {
        payload = { racket_id: btn.getAttribute('data-pow-racket') };
      } else if (btn.hasAttribute('data-pow-cid')) {
        payload = { conviction_id: btn.getAttribute('data-pow-cid') };
      } else if (btn.hasAttribute('data-pow-item')) {
        payload = { item_def_id: btn.getAttribute('data-pow-item') };
      } else if (btn.hasAttribute('data-pow-aid')) {
        payload = { asset_id: Number(btn.getAttribute('data-pow-aid')) };
      } else if (btn.hasAttribute('data-pow-mid')) {
        payload = { market_id: Number(btn.getAttribute('data-pow-mid')) };
      } else if (btn.hasAttribute('data-pow-party')) {
        payload = { party_id: btn.getAttribute('data-pow-party') };
      } else if (btn.hasAttribute('data-med-kind')) {
        payload = { kind: btn.getAttribute('data-med-kind') };
      } else if (btn.hasAttribute('data-therapy-cmd')) {
        payload = {};
      } else if (cmd === 'toggle_job_search' || cmd === 'open_bank_account' || cmd === 'open_mobile_wallet' || cmd === 'file_bankruptcy' || cmd === 'retire' || cmd === 'apply_state_pension' || cmd === 'modern:end_parental_leave_early' || cmd === 'end_sabbatical' || cmd === 'take_sabbatical' || cmd === 'register_birth') {
        payload = {};
      } else {
        // Commands whose click handler computes dynamic payload in JS (e.g. data-pow-cmd="start_election_campaign" or modal triggers)
        continue;
      }

      const key = `${cmd}:${JSON.stringify(payload)}`;
      if (seen.has(key)) continue;
      seen.add(key);
      probes.push({ cmd, payload, label: (btn.textContent || '').trim().slice(0, 48) });
    }

    const failed = [];
    for (const p of probes) {
      try {
        const res = await rpc('sim.preview', { type: p.cmd, payload: p.payload, lang });
        if (res && res.valid === false) {
          failed.push(`"${p.label}" (${p.cmd} ${JSON.stringify(p.payload)}) -> invalid: ${res.error || 'precondition failed'}`);
        }
      } catch (err) {
        failed.push(`"${p.label}" (${p.cmd}) -> RPC error: ${err.message || err}`);
      }
    }
    return failed;
  });
  expect(failures, `CI Gate 10 (${label}): enabled action button failed sim.preview`).toEqual([]);
}

/**
 * Sweep all visible tabs & subtabs running Gates 2, 3, 4, 6, and 10.
 */
async function sweepVisibleDomains(page, tag, { runGate10 = true, runGate6 = true } = {}) {
  const tabs = [
    { id: '#tab-story', subAttr: 'data-story-sub' },
    { id: '#tab-life', subAttr: 'data-life-sub' },
    { id: '#tab-money', subAttr: 'data-money-sub' },
    { id: '#tab-world', subAttr: 'data-world-sub' },
    { id: '#tab-people', subAttr: 'data-people-sub' },
  ];

  for (const tab of tabs) {
    const tabBtn = page.locator(tab.id);
    if (!(await tabBtn.isVisible())) continue;
    await tabBtn.click();
    await page.waitForTimeout(160);
    const subBtns = page.locator(`[${tab.subAttr}]`);
    const count = await subBtns.count();
    for (let i = 0; i < count; i++) {
      const sb = subBtns.nth(i);
      if (!(await sb.isVisible())) continue;
      const subName = (await sb.getAttribute(tab.subAttr)) || String(i);
      await sb.click();
      await page.waitForTimeout(180);
      const lbl = `${tag}/${tab.id.slice(5)}/${subName}`;
      await assertGate2DisplayFirst(page, lbl);
      await assertGate3ZeroLeaks(page, lbl);
      await assertGate4ZeroBareEmptyTables(page, lbl);
      if (runGate6) await assertGate6GeometryAndClipping(page, lbl);
      if (runGate10) await assertGate10ZeroErrorEnabledButtons(page, lbl);
    }
  }
}

test.describe('v3.1.0 Permanent CI/CD Gates (CI Gates 2, 3, 4, 5, 6, 10)', () => {
  test('CI Gate 5 + Gate 2/3/4/10: Multi-Age Progressive Disclosure Matrix (Ages 2, 10, 16, 22) in RU', async ({ page }) => {
    test.setTimeout(180_000);
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=ru');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // --- AGE 2 (Toddler) ---
    await launchCustomLife(page, { age: 2, cash: 500, seed: 310002, country: 'BGR' });
    // Duplicate World News removed from Story (PT-11); standalone Planners removed from World (PT-64)
    await expect(page.locator('[data-story-sub="news"]')).toHaveCount(0);
    await expect(page.locator('[data-world-sub="planners"]')).toHaveCount(0);

    await page.locator('#tab-life').click();
    // PT-04: Education subtab hidden for age < 6
    await expect(page.locator('[data-life-sub="education"]')).toBeHidden();
    // PT-06 / PT-07: Adult clinical & health insurance purchase buttons hidden at age 2 (read-only family care notice only)
    await page.locator('[data-life-sub="health"]').click();
    await page.waitForTimeout(150);
    await expect(page.locator('#life-content')).not.toContainText('Оформить');
    await expect(page.locator('#life-content')).not.toContainText('Адаптация на работе');
    // PT-08 / PT-09: Adult 40-block rhythm, Pets, and all-locked Rituals hidden at age 2
    await page.locator('[data-life-sub="lifestyle"]').click();
    await page.waitForTimeout(150);
    await expect(page.locator('#life-rhythm-card')).toHaveCount(0);
    await expect(page.locator('#life-content')).not.toContainText('Личные ритуалы');

    await sweepVisibleDomains(page, 'Age2-RU', { runGate10: true, runGate6: false });

    // --- AGE 10 (Schoolchild) ---
    await launchCustomLife(page, { age: 10, cash: 500, seed: 310010, country: 'BGR' });
    await page.locator('#tab-life').click();
    await expect(page.locator('[data-life-sub="education"]')).toBeVisible();
    await page.locator('[data-life-sub="education"]').click();
    await page.waitForTimeout(150);
    // School-only at age 10: no University enrollment CTA
    await expect(page.locator('#btn-open-edu-enroll')).toHaveCount(0);
    await page.locator('[data-life-sub="lifestyle"]').click();
    await page.waitForTimeout(150);
    await expect(page.locator('#life-rhythm-card')).toHaveCount(0);

    // --- AGE 16 (Teen) ---
    await launchCustomLife(page, { age: 16, cash: 2000, seed: 310016, country: 'BGR' });
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="health"]').click();
    await page.waitForTimeout(150);
    // Health Insurance purchase controls stay hidden for minors (<18)
    await expect(page.locator('#life-content')).not.toContainText('Оформить');
    await sweepVisibleDomains(page, 'Age16-RU', { runGate10: true, runGate6: false });

    // --- AGE 22 (Adult) ---
    await launchCustomLife(page, { age: 22, cash: 45000, seed: 310022, country: 'BGR' });
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(450);
    await dismissInterruptIfOpen(page);

    // PT-07: Health Insurance card shows ONLY medical plans (no renter's insurance, transit pass, gym, or tax lawyer)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="health"]').click();
    await page.waitForTimeout(200);
    const insCardText = await page.evaluate(() => {
      const cards = Array.from(document.querySelectorAll('#life-content .card'));
      const ins = cards.find((c) => /Медицинская страховка|Health Insurance/i.test(c.innerText || ''));
      return ins ? ins.innerText : '';
    });
    expect(insCardText, 'PT-07: Health Insurance card must render for adult').toMatch(/Медицинская страховка|Health Insurance/i);
    expect(insCardText, 'PT-07: Health Insurance must exclude non-medical renter/transit/gym subscriptions').not.toMatch(/проездной|жилья и вещей|налогового юриста|фитнес|спа-клуб/i);

    // PT-19: Balance sheet hides Repay & Bankruptcy when 0 debt & ineligible
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="balance"]').click();
    await page.waitForTimeout(200);
    await expect(page.locator('#money-content [data-credit-act="file_bankruptcy"]')).toHaveCount(0);

    // PT-18 / PT-43: Family planning / parental leave exit hidden when single with 0 children
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="kinship"]').click();
    await page.waitForTimeout(200);
    await expect(page.locator('#people-content')).not.toContainText('Завершить декрет раньше');

    // PT-47: Empty Notifications drawer hides Clear button & filter row
    await page.locator('#btn-notifications').click();
    await expect(page.locator('#notif-drawer')).toBeVisible({ timeout: 5_000 });
    const clearBtn = page.locator('#btn-notif-clear');
    if (await clearBtn.isVisible()) {
      await clearBtn.click();
      await page.waitForTimeout(100);
    }
    const notifCount = await page.locator('#notif-list .notif-item').count();
    if (notifCount === 0) {
      await expect(clearBtn).toBeHidden();
      await expect(page.locator('#notif-filter-row')).toBeHidden();
    }
    await page.locator('#btn-close-notif').click();

    await sweepVisibleDomains(page, 'Age22-RU', { runGate10: true, runGate6: true });
  });

  test('CI Gate 6 + Gate 3: RU + Electron Geometry, Clipping, Alignment, SVGs (Family Tree / Net Worth / Achievements), Modals & Live Boundary Run @ 1280x800 & 1024x768', async ({ page }) => {
    test.setTimeout(180_000);

    // Mock Electron desktop bridge BEFORE page load so integrated window controls mount in topbar (AUD-UI-06 / PT-37)
    await page.addInitScript(() => {
      window.birthseedDesktop = {
        platform: 'linux',
        isPackaged: true,
        minimize: () => {},
        maximizeToggle: () => {},
        close: () => {},
        openDataDir: () => {},
        setLang: () => {},
      };
    });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=ru');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    await launchCustomLife(page, { age: 25, cash: 55000, seed: 310025, country: 'BGR' });
    // Advance 3 ticks live so Net Worth history, Book of Life & Chronicle have points
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(500);
    await dismissInterruptIfOpen(page);

    // 1. Topbar checks at 1280x800 & 1024x768 with mocked Electron chrome
    for (const vp of [{ width: 1280, height: 800 }, { width: 1024, height: 768 }]) {
      await page.setViewportSize(vp);
      await page.waitForTimeout(120);
      const topbarCheck = await page.evaluate(() => {
        const tb = document.querySelector('header.topbar');
        const step12 = document.getElementById('btn-step-12');
        const folderBtn = document.querySelector('header.topbar #desktop-folder-btn');
        const folderVis = folderBtn ? getComputedStyle(folderBtn).display !== 'none' : false;
        return {
          scrollW: tb ? tb.scrollWidth : 0,
          clientW: tb ? tb.clientWidth : 0,
          hasStep12: Boolean(step12),
          folderVis,
        };
      });
      expect(topbarCheck.hasStep12, `PT-46 (${vp.width}x${vp.height}): #btn-step-12 must not exist`).toBe(false);
      expect(topbarCheck.folderVis, `PT-37 (${vp.width}x${vp.height}): folder button must not appear in topbar`).toBe(false);
      expect(topbarCheck.scrollW, `CI Gate 6 (${vp.width}x${vp.height}): topbar horizontal overflow`).toBeLessThanOrEqual(topbarCheck.clientW + 2);
      await assertNoOverlapOrClip(page, `RU-Electron-${vp.width}x${vp.height}`);
      await assertNoTextOverflowOrMidWordBreak(page, `RU-Electron-${vp.width}x${vp.height}`);
    }

    // Restore 1280x800 for deep SVG & modal checks
    await page.setViewportSize({ width: 1280, height: 800 });

    // 2. Book of Life vertical-card alignment check (PT-03 / AUD-UI-02)
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="book"]').click();
    await page.waitForTimeout(180);
    await assertGate6GeometryAndClipping(page, 'BookOfLife-RU');

    // 3. Net Worth Trajectory SVG >= 85% card width (SYS-05 / PT-21)
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="balance"]').click();
    await page.waitForTimeout(250);
    const nwCheck = await page.evaluate(() => {
      const svg = document.querySelector('#money-content svg.viz-svg-full');
      if (!svg) return { found: false, ratio: 0 };
      const card = svg.closest('.card, .sub-card');
      const sr = svg.getBoundingClientRect();
      const cr = card ? card.getBoundingClientRect() : { width: sr.width };
      const padL = card ? (parseFloat(getComputedStyle(card).paddingLeft) || 0) : 0;
      const padR = card ? (parseFloat(getComputedStyle(card).paddingRight) || 0) : 0;
      const innerW = Math.max(1, cr.width - padL - padR);
      return { found: true, svgW: Math.round(sr.width), innerW: Math.round(innerW), ratio: sr.width / innerW };
    });
    expect(nwCheck.found, 'CI Gate 6: Net Worth wide SVG must render on Balance sheet').toBe(true);
    expect(nwCheck.ratio, `CI Gate 6 (SYS-05): Net Worth SVG width ratio ${nwCheck.ratio.toFixed(2)} must be >= 0.85`).toBeGreaterThanOrEqual(0.85);

    // 4. Family Tree SVG: zero label-vs-node bbox overlap + adjacent couples + distinct midY lanes (PT-45)
    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="kinship"]').click();
    await expect(page.locator('#family-tree-svg')).toBeVisible({ timeout: 10_000 });
    const ftreeReport = await page.evaluate(() => {
      const svg = document.getElementById('family-tree-svg');
      if (!svg) return { ok: false, reason: 'missing #family-tree-svg' };
      const nodes = Array.from(svg.querySelectorAll('.ftree-svg-node')).map((g) => {
        const rect = g.querySelector('rect');
        return {
          id: g.getAttribute('data-open-dossier') || '',
          box: rect ? rect.getBoundingClientRect() : g.getBoundingClientRect(),
        };
      });
      const labels = Array.from(svg.querySelectorAll('.ftree-gen-lbl')).map((el) => ({
        text: (el.textContent || '').trim(),
        box: el.getBoundingClientRect(),
      }));
      const overlaps = [];
      for (const lbl of labels) {
        for (const n of nodes) {
          const ix = Math.min(lbl.box.right, n.box.right) - Math.max(lbl.box.left, n.box.left);
          const iy = Math.min(lbl.box.bottom, n.box.bottom) - Math.max(lbl.box.top, n.box.top);
          if (ix > 2 && iy > 2) {
            overlaps.push(`label "${lbl.text}" overlaps node #${n.id} (${Math.round(ix)}x${Math.round(iy)})`);
          }
        }
      }
      // Verify every marriage connector joins two strictly adjacent nodes (no unrelated node between them!)
      const splitCouples = [];
      for (const ml of svg.querySelectorAll('.ftree-marriage-line')) {
        const x1 = Number(ml.getAttribute('x1') || 0);
        const x2 = Number(ml.getAttribute('x2') || 0);
        const y = Number(ml.getAttribute('y1') || 0);
        const minX = Math.min(x1, x2);
        const maxX = Math.max(x1, x2);
        const span = maxX - minX;
        // Marriage bar between adjacent cards should be compact gap (~16-36px), never spanning across an intervening card (>120px)
        if (span > 120) {
          splitCouples.push(`marriage line at y=${y} spans ${Math.round(span)}px (split couple)`);
        }
      }
      return { ok: true, nodeCount: nodes.length, overlaps, splitCouples };
    });
    expect(ftreeReport.ok).toBe(true);
    expect(ftreeReport.nodeCount, 'Family Tree must render nodes').toBeGreaterThanOrEqual(2);
    expect(ftreeReport.overlaps, 'CI Gate 6 (PT-45): Family Tree label-vs-node overlap').toEqual([]);
    expect(ftreeReport.splitCouples, 'CI Gate 6 (PT-45): Family Tree couples must be strictly adjacent').toEqual([]);

    // 5. Person Dossier Modal (#dlg-person-detail): zero raw {{g:...}} macros / dev jargon / dingbats (PT-22 / Gate 3)
    const dossierBtn = page.locator('#family-tree-svg .ftree-svg-node[data-person-id]:not(.is-self), [data-open-dossier]').first();
    await dossierBtn.click();
    await expect(page.locator('#dlg-person-detail')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'Person Dossier RU');
    await assertGate3ZeroLeaks(page, 'Person Dossier RU');
    await assertGate6GeometryAndClipping(page, 'Person Dossier RU');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-person-detail')).toBeHidden({ timeout: 5_000 });

    // 6. Bucket List & Hall of Achievements ring % math check (PT-13 / PT-44)
    await page.locator('[data-people-sub="legacy"]').click();
    await page.waitForTimeout(200);
    for (const sub of ['hof', 'bucket']) {
      const btn = page.locator(`[data-legacy-sub="${sub}"]`);
      if (await btn.isVisible()) {
        await btn.click();
        await page.waitForTimeout(220);
        await assertGate3ZeroLeaks(page, `Legacy/${sub}`);
        const ringIssues = await page.evaluate(() => {
          const bad = [];
          for (const card of document.querySelectorAll('.ach-ring-card')) {
            const pctTxt = (card.querySelector('.ach-ring-svg text')?.textContent || '').trim();
            const pctM = /^(\d+)%$/.exec(pctTxt);
            if (!pctM) continue;
            const pct = Number(pctM[1]);
            const copy = card.innerText || '';
            // Catch fake non-zero % on 0/N (e.g. old 35% on 0/1) or 0% on N/M where N > 0
            const fracM = /\b(\d+)\s*\/\s*(\d+)\b/.exec(copy);
            if (fracM) {
              const cur = Number(fracM[1]);
              const tgt = Number(fracM[2]);
              if (tgt > 0 && cur === 0 && pct > 0) {
                bad.push(`fake ${pct}% on ${cur}/${tgt}: "${copy.slice(0, 60)}"`);
              }
              if (tgt > 0 && cur > 0 && cur <= tgt) {
                const expected = Math.min(100, Math.round((cur / tgt) * 100));
                if (expected >= 5 && pct === 0) {
                  bad.push(`broken 0% on ${cur}/${tgt} (expected ~${expected}%): "${copy.slice(0, 60)}"`);
                }
              }
            }
          }
          return bad;
        });
        expect(ringIssues, `CI Gate 6 (PT-44) ring % math on Legacy/${sub}`).toEqual([]);
      }
    }

    // 7. Vitals Inspector (#dlg-vitals): check ALL 5 tabs for Gate 3 ([object Object], NaN, etc.), zero focus_recover (PT-61) & double scrollbars
    await page.keyboard.press('KeyW');
    await expect(page.locator('#dlg-vitals')).toBeVisible({ timeout: 5_000 });
    const vTabs = page.locator('#dlg-vitals [data-vitals-tab]');
    const vCount = await vTabs.count();
    expect(vCount).toBeGreaterThanOrEqual(5);
    for (let i = 0; i < vCount; i++) {
      await vTabs.nth(i).click();
      await page.waitForTimeout(100);
      await assertNoDoubleScrollbars(page, `Vitals RU tab ${i}`);
      await assertGate3ZeroLeaks(page, `Vitals RU tab ${i}`);
      await assertGate6GeometryAndClipping(page, `Vitals RU tab ${i}`);
      await expect(page.locator('#dlg-vitals [data-rem-cmd="focus_recover"], #dlg-vitals [data-vital-rem="focus_recover"]')).toHaveCount(0);
    }
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-vitals')).toBeHidden({ timeout: 5_000 });

    // 8. Command Palette (#dlg-actions): zero horizontal overflow in .cmd-list (PT-35), zero Gate 3 leaks (PT-34)
    await page.keyboard.press('Control+KeyK');
    await expect(page.locator('#dlg-actions')).toBeVisible({ timeout: 5_000 });
    await page.waitForTimeout(150);
    await assertNoDoubleScrollbars(page, 'Command Palette RU');
    await assertGate3ZeroLeaks(page, 'Command Palette RU');
    await assertGate6GeometryAndClipping(page, 'Command Palette RU');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-actions')).toBeHidden({ timeout: 5_000 });

    // 9. Settings Modal (#dlg-settings): zero height jump across tabs + Gate 3 & Gate 6
    await page.keyboard.press('F2');
    await assertSettingsModalZeroTabJump(page, 'CI Gate 6 RU Settings');
    await assertGate3ZeroLeaks(page, 'CI Gate 6 RU Settings', { allowJsonFormat: true });
    await assertGate6GeometryAndClipping(page, 'CI Gate 6 RU Settings');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });

    // 10. PT-46: Live tick-by-tick `До события` (#btn-step-boundary) progression + Space cancel
    const monthStart = await page.evaluate(() => {
      const m = (document.getElementById('footer-seq')?.textContent || '').match(/(\d+)/);
      return m ? Number(m[1]) : 0;
    });
    await page.locator('#btn-step-boundary').click();
    await expect.poll(async () => {
      const m = (await page.locator('#footer-seq').textContent() || '').match(/(\d+)/);
      return m ? Number(m[1]) : 0;
    }, { timeout: 12_000 }).toBeGreaterThan(monthStart);
    // Cancel mid-run cleanly via Space or dismiss interrupt if it already stopped on a real interrupt
    if (await page.locator('#btn-step-boundary').evaluate((el) => el.classList.contains('is-boundary-running'))) {
      await page.keyboard.press('Space');
      await expect(page.locator('#btn-step-boundary')).not.toHaveClass(/is-boundary-running/, { timeout: 5_000 });
    }
    await dismissInterruptIfOpen(page);

    await assertNoEnglishLeaksInRU(page, 'CI Gate 6 Final RU Sweep');
    await assertSingleVersionIndicator(page, 'CI Gate 6 Final RU Sweep');
    await assertNoRawErrorsOrCodes(page, 'CI Gate 6 Final RU Sweep');
    await assertNoRawSnakeCase(page, 'CI Gate 6 Final RU Sweep');
    await assertNoTofuGlyphs(page, 'CI Gate 6 Final RU Sweep');
  });

  test('Interactive E2E Playtest Verification: PT-29 Planned Queue, PT-36 Belief Modal, PT-48 Finances Card, PT-62 Opportunities, PT-63/PT-64 World Atlas & 4 Modals + FIRE', async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?theme=light&lang=ru');
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    await launchCustomLife(page, { age: 26, cash: 65000, seed: 310026, country: 'BGR' });
    await page.locator('#btn-step-3').click();
    await page.waitForTimeout(450);
    await dismissInterruptIfOpen(page);

    // 1. PT-48: Left Sidebar Finances card title ("ФИНАНСЫ", never "ФИНАНСЫ В МЕСЯЦ"), #cf-net nowrap, vertical alignment
    const finCheck = await page.evaluate(() => {
      const card = document.querySelector('#cf-net')?.closest('.side-card');
      const title = (card?.querySelector('.side-card-title')?.textContent || '').trim();
      const netSt = document.getElementById('cf-net') ? getComputedStyle(document.getElementById('cf-net')) : null;
      return {
        title,
        whiteSpace: netSt ? netSt.whiteSpace : '',
      };
    });
    expect(finCheck.title.toUpperCase(), 'PT-48: Finances card title must be ФИНАНСЫ (not ФИНАНСЫ В МЕСЯЦ)').toBe('ФИНАНСЫ');
    expect(finCheck.whiteSpace, 'PT-48: #cf-net must enforce white-space: nowrap').toBe('nowrap');

    // 2. v3.2.1: Opportunities live inside #notif-drawer with compact single-row action buttons
    const oppWrapCheck = await page.evaluate(() => {
      const cards = Array.from(document.querySelectorAll('#notif-drawer .notif-item[data-notif-kind="opportunity"]'));
      const issues = [];
      for (const c of cards) {
        const btns = Array.from(c.querySelectorAll('.notif-opp-actions button')).filter((b) => getComputedStyle(b).display !== 'none');
        if (btns.length >= 2) {
          const top0 = btns[0].getBoundingClientRect().top;
          for (const b of btns.slice(1)) {
            if (Math.abs(b.getBoundingClientRect().top - top0) > 8) {
              issues.push('opportunity action buttons wrapped onto 2 rows');
            }
          }
        }
      }
      return issues;
    });
    expect(oppWrapCheck, 'v3.2.1: Opportunities action row inside #notif-drawer must stay compact').toEqual([]);

    // 3. PT-36: Profile Identity -> Belief/Religion modal (change_belief)
    await page.locator('#tab-life').click();
    await page.locator('[data-life-sub="profile"]').click();
    await page.waitForTimeout(200);
    const beliefBtn = page.locator('#btn-open-belief-modal');
    await expect(beliefBtn, 'PT-36: Profile must expose Change Belief/Religion modal trigger').toBeVisible({ timeout: 5_000 });
    await beliefBtn.click();
    await expect(page.locator('#dlg-belief')).toBeVisible({ timeout: 5_000 });
    await assertGate3ZeroLeaks(page, 'PT-36 Belief Modal');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-belief')).toBeHidden({ timeout: 5_000 });

    // 4. PT-64: Money -> Cashflow -> on-demand FIRE Calculator modal (#dlg-fire-calculator)
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await page.waitForTimeout(200);
    await expect(page.locator('#btn-open-fire-calc')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-open-fire-calc').click();
    await expect(page.locator('#dlg-fire-calculator')).toBeVisible({ timeout: 5_000 });
    await assertNoDoubleScrollbars(page, 'PT-64 FIRE Calculator Modal');
    await assertGate3ZeroLeaks(page, 'PT-64 FIRE Calculator Modal');
    await page.keyboard.press('Escape');
    await expect(page.locator('#dlg-fire-calculator')).toBeHidden({ timeout: 5_000 });

    // 5. PT-63 / PT-64: Stitch World Atlas Passport Strip + 4 interactive modals (Relocate/Visas, City Compare, Trip, Language Course)
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await expect(page.locator('.world-passport-strip')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('[data-world-sub="planners"]')).toHaveCount(0);

    // Select a foreign country on the map (DEU) so all 4 Atlas action modals are enabled
    const deuPoly = page.locator('#world-content .map-country[data-map-iso="DEU"]').first();
    await expect(deuPoly).toBeVisible({ timeout: 5_000 });
    await deuPoly.click();
    await page.waitForTimeout(300);

    const atlasModals = [
      { trigger: '[data-atlas-relocate-modal]', dlg: '#dlg-relocate-country', name: 'PT-63 Relocate & Visas Modal' },
      { trigger: '[data-atlas-compare]', dlg: '#dlg-city-compare', name: 'PT-64 City Compare Modal' },
      { trigger: '[data-atlas-trip]', dlg: '#dlg-trip', name: 'PT-33 Trip Planner Modal' },
      { trigger: '[data-atlas-lang]', dlg: '#dlg-lang-course', name: 'PT-33 Language Course Modal' },
    ];
    for (const m of atlasModals) {
      const btn = page.locator(m.trigger).first();
      await expect(btn, `${m.name}: trigger must be visible in World Atlas inspector`).toBeVisible({ timeout: 5_000 });
      await btn.click();
      await expect(page.locator(m.dlg), `${m.name}: dialog must open`).toBeVisible({ timeout: 5_000 });
      await assertNoDoubleScrollbars(page, m.name);
      await assertGate3ZeroLeaks(page, m.name);
      await page.keyboard.press('Escape');
      await expect(page.locator(m.dlg)).toBeHidden({ timeout: 5_000 });
    }

    // 6. PT-29: Planned Action Queue on Pause -> queue housing move, verify footer pill + popover, cancel cleanly
    await page.evaluate(async () => {
      const { rpc } = await import('/js/rpc.js');
      const { refreshBundle } = await import('/js/actions.js');
      try {
        await rpc('sim.queue_action', { type: 'change_housing', payload: { mode: 'rent', tier: '1br' }, lang: 'ru' });
      } catch {
        await rpc('sim.queue_action', { type: 'change_housing', payload: { mode: 'roommates' }, lang: 'ru' });
      }
      await refreshBundle();
    });
    await expect(page.locator('#foot-btn-queue')).toBeVisible({ timeout: 5_000 });
    await expect(page.locator('#foot-queue-count')).toHaveText(/[1-9]/);
    await page.locator('#foot-btn-queue').click();
    await expect(page.locator('#planned-queue-popover')).toBeVisible({ timeout: 5_000 });
    await assertGate3ZeroLeaks(page, 'PT-29 Planned Queue Popover');
    const cancelBtn = page.locator('#planned-queue-list [data-cancel-queued]').first();
    await expect(cancelBtn).toBeVisible({ timeout: 5_000 });
    await cancelBtn.click();
    await expect(page.locator('#foot-btn-queue')).toBeHidden({ timeout: 8_000 });
  });
});
