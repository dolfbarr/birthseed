import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  openLaunchStudio,
  waitForWorkstationReady,
  dismissInterruptIfOpen,
} from './helpers/workstation_assertions.mjs';

const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';

async function auditSurface(page, label, findings) {
  const issues = await page.evaluate(() => {
    const out = [];
    const vw = window.innerWidth;
    const vh = window.innerHeight;

    // 1. Horizontal page overflow
    if (document.documentElement.scrollWidth > vw + 2) {
      out.push({ kind: 'page_h_overflow', detail: `scrollWidth=${document.documentElement.scrollWidth} > vw=${vw}` });
    }

    // 2. Topbar overflow & clip
    const topbar = document.querySelector('header.topbar');
    if (topbar && topbar.offsetParent !== null) {
      if (topbar.scrollWidth > topbar.clientWidth + 2) {
        out.push({ kind: 'topbar_overflow', detail: `${topbar.scrollWidth} > ${topbar.clientWidth}` });
      }
      for (const btn of topbar.querySelectorAll('button')) {
        const r = btn.getBoundingClientRect();
        if (r.width < 1 || r.height < 1) continue;
        if (r.right > vw + 1) {
          out.push({ kind: 'topbar_btn_clip', detail: `${btn.id || btn.textContent.trim()} right=${Math.round(r.right)} > ${vw}` });
        }
      }
    }

    // 3. Text purity across visible DOM
    const pats = [
      { name: 'object_object', re: /\[object\s+Object\]/ },
      { name: 'undefined_nan', re: /\b(?:undefined|NaN)\b/ },
      { name: 'raw_macro', re: /\{\{|\}\}/ },
      { name: 'tui_bracket', re: /\[(?:Нужно:|Недоступно\]|Разрешено\]|Need\s|Locked\]|Ready\])/ },
      { name: 'dev_jargon', re: /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/ },
      { name: 'dingbat', re: /[★✎✓🔒⚖]|💎/u },
    ];
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    const seen = new Set();
    let n;
    while ((n = walker.nextNode())) {
      const txt = (n.nodeValue || '').trim();
      if (!txt) continue;
      const el = n.parentElement;
      if (!el || el.tagName === 'SCRIPT' || el.tagName === 'STYLE' || el.tagName === 'TITLE') continue;
      if (el.closest('dialog:not([open]), .hidden')) continue;
      const st = getComputedStyle(el);
      if (st.display === 'none' || st.visibility === 'hidden' || st.opacity === '0') continue;
      const r = el.getBoundingClientRect();
      if (r.width < 1 && r.height < 1) continue;
      for (const p of pats) {
        if (p.re.test(txt)) {
          const key = `${p.name}:${txt.slice(0, 60)}`;
          if (!seen.has(key)) {
            seen.add(key);
            out.push({ kind: `text_${p.name}`, detail: `"${txt.slice(0, 80)}" in <${el.tagName.toLowerCase()} class="${el.className}">` });
          }
        }
      }
    }

    // 4. Bare empty tables
    for (const tbl of document.querySelectorAll('table.data-table')) {
      if (tbl.closest('.hidden, dialog:not([open])')) continue;
      const r = tbl.getBoundingClientRect();
      if (r.width < 1 || r.height < 1) continue;
      if (tbl.querySelectorAll('tbody tr').length === 0) {
        out.push({ kind: 'bare_empty_table', detail: `Empty table in ${tbl.closest('[id]')?.id || 'panel'}` });
      }
    }

    // 5. Open inline mutation controls inside .center-panel (outside <dialog>)
    for (const panel of document.querySelectorAll('.center-panel:not(.hidden)')) {
      for (const inp of panel.querySelectorAll('input, select, textarea')) {
        if (inp.closest('dialog, .hidden')) continue;
        if (inp.dataset.filterControl === 'true' || inp.type === 'hidden') continue;
        const r = inp.getBoundingClientRect();
        if (r.width < 1 || r.height < 1) continue;
        out.push({ kind: 'open_inline_form', detail: `<${inp.tagName.toLowerCase()} id="${inp.id}" type="${inp.type || ''}">` });
      }
    }

    // 6. Button / card containment overflow & clipping
    for (const card of document.querySelectorAll('.card, .side-card, .sub-card, dialog[open] .modal-frame')) {
      if (card.closest('.hidden')) continue;
      const cr = card.getBoundingClientRect();
      if (cr.width < 1 || cr.height < 1) continue;
      for (const btn of card.querySelectorAll('button')) {
        if (btn.closest('.sub-nav, .data-table-wrap, .hidden')) continue;
        const br = btn.getBoundingClientRect();
        if (br.width < 1 || br.height < 1) continue;
        if (br.right > cr.right + 3) {
          out.push({ kind: 'btn_overflow_card', detail: `btn "${btn.textContent.trim().slice(0, 40)}" right=${Math.round(br.right)} > card.right=${Math.round(cr.right)}` });
        }
      }
    }

    // 7. Visible red error toasts
    for (const toast of document.querySelectorAll('#toast-bar .toast-err, dialog[open] .toast-err')) {
      const r = toast.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        out.push({ kind: 'error_toast', detail: toast.textContent.trim() });
      }
    }

    // 8. Family Tree SVG label-vs-node overlap check
    const ftree = document.getElementById('family-tree-svg');
    if (ftree && ftree.getBoundingClientRect().width > 0) {
      const rects = Array.from(ftree.querySelectorAll('.ftree-node-rect')).map((el) => el.getBoundingClientRect());
      const hdrs = Array.from(ftree.querySelectorAll('.ftree-band-hdr, .ftree-gen-lbl')).map((el) => ({ t: el.textContent.trim(), r: el.getBoundingClientRect() }));
      for (const h of hdrs) {
        for (const nr of rects) {
          const ovX = Math.min(h.r.right, nr.right) - Math.max(h.r.left, nr.left);
          const ovY = Math.min(h.r.bottom, nr.bottom) - Math.max(h.r.top, nr.top);
          if (ovX > 2 && ovY > 2) {
            out.push({ kind: 'ftree_label_overlap', detail: `"${h.t}" overlaps node by ${Math.round(ovX)}x${Math.round(ovY)}px` });
          }
        }
      }
    }

    // 9. Sub-nav 2-row wrapping check
    for (const sn of document.querySelectorAll('.sub-nav')) {
      if (sn.closest('.hidden')) continue;
      const sr = sn.getBoundingClientRect();
      if (sr.width < 1 || sr.height < 1) continue;
      if (sr.height > 54) {
        out.push({ kind: 'subnav_wrapped', detail: `.sub-nav height=${Math.round(sr.height)}px` });
      }
    }

    // 10. Open dialog fits cleanly inside viewport
    const dlg = document.querySelector('dialog[open]');
    if (dlg) {
      const dr = dlg.getBoundingClientRect();
      if (dr.right > vw + 2 || dr.bottom > vh + 2 || dr.left < -2 || dr.top < -2) {
        out.push({ kind: 'modal_outside_viewport', detail: `#${dlg.id} (${Math.round(dr.left)},${Math.round(dr.top)},${Math.round(dr.width)}x${Math.round(dr.height)}) vs ${vw}x${vh}` });
      }
    }

    // 11. Detect clipped/truncated visible labels inside left/right sidebars (e.g. broken minus signs like "-\n€274")
    const cfNet = document.getElementById('cf-net');
    if (cfNet && cfNet.getBoundingClientRect().height > 26) {
      out.push({ kind: 'cf_net_wrapped', detail: `#cf-net height=${Math.round(cfNet.getBoundingClientRect().height)}px text="${cfNet.textContent.trim()}"` });
    }
    // SA-01: Zero bbox overlap between #cf-net and #btn-view-trajectory
    const trajBtn = document.getElementById('btn-view-trajectory');
    if (cfNet && trajBtn && cfNet.offsetParent !== null && trajBtn.offsetParent !== null) {
      const nr = cfNet.getBoundingClientRect();
      const tr = trajBtn.getBoundingClientRect();
      const ovX = Math.min(nr.right, tr.right) - Math.max(nr.left, tr.left);
      const ovY = Math.min(nr.bottom, tr.bottom) - Math.max(nr.top, tr.top);
      if (ovX > 1 && ovY > 1) {
        out.push({ kind: 'sa01_cf_net_overlap', detail: `#cf-net overlaps #btn-view-trajectory by ${Math.round(ovX)}x${Math.round(ovY)}px` });
      }
    }

    // SA-02 / SA-07 / SA-21: Zero unisex slash in visible DOM
    const bodyText = document.body ? (document.body.innerText || '') : '';
    if (/Свободен\s*\/\s*Свободна/.test(bodyText)) {
      out.push({ kind: 'sa02_unisex_slash', detail: 'Found unisex "Свободен / Свободна" in visible DOM' });
    }

    // SA-06 / SA-16: At 1280px+, visible .sub-nav must not clip tabs horizontally
    if (vw >= 1260) {
      for (const sn of document.querySelectorAll('.sub-nav')) {
        if (sn.closest('.hidden')) continue;
        if (sn.clientWidth > 0 && sn.scrollWidth > sn.clientWidth + 2) {
          out.push({ kind: 'sa06_subnav_clipped', detail: `.sub-nav scrollWidth=${sn.scrollWidth} > clientWidth=${sn.clientWidth}` });
        }
      }
    }

    // SA-11: Every visible .donut-leg-row must contain a non-empty bucket label with positive width
    for (const drow of document.querySelectorAll('.donut-leg-row')) {
      if (drow.closest('.hidden')) continue;
      const lbl = drow.querySelector('.donut-leg-lbl');
      if (!lbl || !lbl.textContent.trim() || lbl.getBoundingClientRect().width < 12) {
        out.push({ kind: 'sa11_donut_label_missing', detail: `donut-leg-lbl width=${lbl ? Math.round(lbl.getBoundingClientRect().width) : 0} text="${lbl ? lbl.textContent.trim() : ''}"` });
      }
    }

    // SA-14: Zero dangling .world-passport-sep pipes
    if (document.querySelector('.world-passport-sep')) {
      out.push({ kind: 'sa14_dangling_pipe', detail: 'Found .world-passport-sep pipe separator' });
    }

    // SA-22: Inside open #dlg-actions, every visible .cmd-item must have height >= 36px
    const actDlg = document.getElementById('dlg-actions');
    if (actDlg && actDlg.open) {
      const items = Array.from(actDlg.querySelectorAll('.cmd-item')).slice(0, 12);
      for (const it of items) {
        const ir = it.getBoundingClientRect();
        if (ir.width > 0 && ir.height < 36) {
          out.push({ kind: 'sa22_cmd_item_squashed', detail: `.cmd-item height=${Math.round(ir.height)}px < 36px` });
          break;
        }
      }
    }

    // SA-24: Inside open #dlg-save-load, vertical gap between #sl-search and #sl-filter-pills must be <= 32px
    const slDlg = document.getElementById('dlg-save-load');
    if (slDlg && slDlg.open) {
      const inp = document.getElementById('sl-search');
      const pills = document.getElementById('sl-filter-pills');
      if (inp && pills) {
        const gap = Math.round(pills.getBoundingClientRect().top - inp.getBoundingClientRect().bottom);
        if (gap > 32) {
          out.push({ kind: 'sa24_saveload_gap', detail: `Save/Load search-to-pills gap=${gap}px > 32px` });
        }
      }
    }

    // SA-25: At 1024px, #kinship-card header stays on 1 line
    if (vw <= 1120) {
      const kh = document.querySelector('#kinship-card .section-header-row');
      if (kh && kh.getBoundingClientRect().height > 32) {
        out.push({ kind: 'sa25_kinship_header_wrapped', detail: `#kinship-card header height=${Math.round(kh.getBoundingClientRect().height)}px` });
      }
    }

    // 12. Check for unrendered icon placeholders or broken zero-size SVG icons inside visible buttons
    for (const useEl of document.querySelectorAll('button svg use')) {
      const btn = useEl.closest('button');
      if (!btn || btn.closest('.hidden, dialog:not([open])')) continue;
      const br = btn.getBoundingClientRect();
      if (br.width < 1 || br.height < 1) continue;
      const href = useEl.getAttribute('href') || '';
      if (!href.includes('#i-')) {
        out.push({ kind: 'broken_svg_use', detail: `href="${href}" in btn "${btn.textContent.trim()}"` });
      }
    }

    // 13. Check visible .vital-row (i) info button stays on same line as its label
    for (const row of document.querySelectorAll('.vital-row')) {
      const lbl = row.querySelector('.vital-lbl, .vital-name, span');
      const infoBtn = row.querySelector('.info-btn');
      if (lbl && infoBtn) {
        const lr = lbl.getBoundingClientRect();
        const ir = infoBtn.getBoundingClientRect();
        if (lr.width > 0 && ir.width > 0 && Math.abs(lr.top - ir.top) > 10) {
          out.push({ kind: 'vital_info_wrapped', detail: `vital "${lbl.textContent.trim()}" top=${Math.round(lr.top)} vs (i) top=${Math.round(ir.top)}` });
        }
      }
    }

    return out;
  });

  if (issues.length) {
    findings.push({ screen: label, issues });
  }
  if (SHOT_DIR) {
    fs.mkdirSync(SHOT_DIR, { recursive: true });
    await page.screenshot({ path: path.join(SHOT_DIR, `${label}.png`), fullPage: false });
  }
  return issues;
}

async function launchLife(page, { age, cash = 40000, seed, country = 'BGR' }) {
  await openLaunchStudio(page, 'custom_birth', true);
  const countrySel = page.locator('#launch-country-select');
  if (await countrySel.count()) {
    await countrySel.selectOption(country).catch(() => {});
  }
  await page.locator('#launch-age-input').fill(String(age));
  await page.locator('#launch-cash-input').fill(String(cash));
  await page.locator('#launch-seed-input').fill(String(seed));
  await page.locator('#btn-launch-begin').click();
  await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
  await waitForWorkstationReady(page);
  await dismissInterruptIfOpen(page);
}

test.describe('v3.1.1 Autonomous Live Interactive Playtest & Visual Audit (Wave 5)', () => {
  test('Full interactive click-through across Main Menu, Toddler Age 2, Adult Age 28 & 38+, All Tabs, All Modals, Themes & Viewports', async ({ page }) => {
    test.setTimeout(180_000);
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
    await page.goto('/?lang=ru&menu=1', { waitUntil: 'domcontentloaded' });
    await waitForWorkstationReady(page);

    // 1. Main Menu Light & Obsidian
    await page.evaluate(() => {
      document.documentElement.setAttribute('data-theme', 'light');
      const ov = document.getElementById('main-menu-overlay');
      if (ov) ov.classList.remove('hidden');
    });
    await page.waitForTimeout(250);
    await auditSurface(page, '01_main_menu_ru_light_1280', findings);

    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'obsidian'));
    await page.waitForTimeout(200);
    await auditSurface(page, '02_main_menu_ru_obsidian_1280', findings);
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));

    // 2. Launch Studio (SA-04: no redundant ISO column)
    await openLaunchStudio(page, 'custom_birth', true);
    await page.waitForTimeout(250);
    await expect(page.locator('#th-launch-iso')).toHaveCount(0);
    await auditSurface(page, '03_launch_studio_ru_light_1280', findings);
    await page.keyboard.press('Escape');
    await page.waitForTimeout(200);

    // 3. Age 2 Toddler Playtest (Progressive Disclosure)
    await launchLife(page, { age: 2, cash: 0, seed: 311002, country: 'BGR' });
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));
    await page.waitForTimeout(250);
    await auditSurface(page, '04_toddler_age2_story_ru_light', findings);

    await page.locator('#tab-life').click();
    await page.waitForTimeout(250);
    await auditSurface(page, '05_toddler_age2_life_profile_ru_light', findings);

    if (await page.locator('[data-life-sub="health"]').isVisible()) {
      await page.locator('[data-life-sub="health"]').click();
      await page.waitForTimeout(250);
      await auditSurface(page, '06_toddler_age2_life_health_ru_light', findings);
    }

    // 4. Adult Age 28 (USA male, $45,000) -> Advance 6 months to populate cashflow, chronicle, opportunities, trajectory
    await openLaunchStudio(page, 'custom_birth', true);
    const bioSel = page.locator('#launch-bio-sex');
    if (await bioSel.count()) await bioSel.selectOption('male').catch(() => {});
    const genSel = page.locator('#launch-gender');
    if (await genSel.count()) await genSel.selectOption('man').catch(() => {});
    const oriSel = page.locator('#launch-orientation');
    if (await oriSel.count()) await oriSel.selectOption('heteroromantic').catch(() => {});
    await page.locator('#launch-age-input').fill('28');
    await page.locator('#launch-cash-input').fill('45000');
    await page.locator('#launch-seed-input').fill('311028');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);
    for (let i = 0; i < 2; i++) {
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(550);
      await dismissInterruptIfOpen(page);
    }
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'obsidian'));
    await page.waitForTimeout(250);

    // SA-04: Timeline badge localized (no raw USA)
    await expect(page.locator('#badge-timeline')).not.toContainText(/\bUSA\b/);

    // Story: Chronicle + Book of Life (SA-05: clean chapter header)
    await page.locator('#tab-story').click();
    await page.locator('[data-story-sub="chronicle"]').click();
    await page.waitForTimeout(250);
    await auditSurface(page, '07_adult_story_chronicle_ru_obsidian', findings);

    await page.locator('[data-story-sub="book"]').click();
    await page.waitForTimeout(250);
    await expect(page.locator('#book-footer-left')).not.toContainText(/\/\s*\d+\s*·\s*0/);
    await auditSurface(page, '08_adult_story_book_ru_obsidian', findings);

    // Life: All 6 subtabs + SA-02/SA-07/SA-07b/SA-08 checks
    await page.locator('#tab-life').click();
    for (const [sub, shotName] of [
      ['profile', '09_adult_life_profile_ru_obsidian'],
      ['health', '10_adult_life_health_ru_obsidian'],
      ['lifestyle', '11_adult_life_lifestyle_ru_obsidian'],
      ['education', '12_adult_life_education_ru_obsidian'],
      ['career', '13_adult_life_career_ru_obsidian'],
      ['housing', '14_adult_life_housing_ru_obsidian'],
    ]) {
      const btn = page.locator(`[data-life-sub="${sub}"]`);
      if (await btn.isVisible()) {
        await btn.click();
        await page.waitForTimeout(280);
        if (sub === 'profile') {
          const profTxt = await page.locator('#life-content').innerText();
          expect(profTxt, 'SA-02/SA-07: zero feminine orientation/religiosity on male actor').not.toMatch(/Гетероромантичная|Соблюдающая/);
          expect(profTxt, 'SA-07b: zero raw USA ISO3 in Profile').not.toMatch(/\bUSA\b/);
        }
        if (sub === 'health') {
          await expect(page.locator('#life-content [data-health-cmd="toggle_hrt"]'), 'SA-08: HRT hidden on cis male').toHaveCount(0);
        }
        await auditSurface(page, shotName, findings);
      }
    }

    // Open interactive modals in Life: Belief, Routine Habits, Rhythm, Education Enroll, Career Guide, Mortgage
    await page.locator('[data-life-sub="profile"]').click();
    await page.waitForTimeout(200);
    if (await page.locator('[data-open-belief]').first().isVisible()) {
      await page.locator('[data-open-belief]').first().click();
      await page.waitForTimeout(220);
      await auditSurface(page, '15_modal_belief_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    await page.locator('[data-life-sub="health"]').click();
    await page.waitForTimeout(200);
    const routineBtn = page.locator('#btn-open-routine-habits, [data-open-routine-habits]').first();
    if (await routineBtn.isVisible()) {
      await routineBtn.click();
      await page.waitForTimeout(220);
      await auditSurface(page, '16_modal_sleep_diet_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    await page.locator('[data-life-sub="lifestyle"]').click();
    await page.waitForTimeout(200);
    const rhythmBtn = page.locator('#btn-open-life-rhythm, [data-open-rhythm-modal]').first();
    if (await rhythmBtn.isVisible()) {
      await rhythmBtn.click();
      await page.waitForTimeout(220);
      await auditSurface(page, '17_modal_rhythm_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    await page.locator('[data-life-sub="housing"]').click();
    await page.waitForTimeout(200);
    if (await page.locator('#btn-open-property-buy').isVisible()) {
      await page.locator('#btn-open-property-buy').click();
      await page.waitForTimeout(300);
      await auditSurface(page, '18_modal_mortgage_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    // Money: Cashflow (+ FIRE modal), Balance (+ Credit/Bonds), Markets (+ SA-12 Trade visible), Business (+ SA-13 Spinout gated)
    await page.locator('#tab-money').click();
    for (const [sub, shotName] of [
      ['cashflow', '19_adult_money_cashflow_ru_obsidian'],
      ['balance', '20_adult_money_balance_ru_obsidian'],
      ['markets', '21_adult_money_markets_ru_obsidian'],
      ['businesses', '22_adult_money_business_ru_obsidian'],
    ]) {
      const btn = page.locator(`[data-money-sub="${sub}"]`);
      if (await btn.isVisible()) {
        await btn.click();
        await page.waitForTimeout(280);
        if (sub === 'markets') {
          const tradeVis = await page.evaluate(() => {
            const wrap = document.querySelector('#markets-full-table .data-table-wrap');
            const tradeBtn = document.querySelector('#markets-full-table [data-trade-idx]');
            if (!wrap || !tradeBtn) return { ok: true };
            const wr = wrap.getBoundingClientRect();
            const br = tradeBtn.getBoundingClientRect();
            return { ok: br.right <= wr.right + 4, brRight: Math.round(br.right), wrRight: Math.round(wr.right) };
          });
          expect(tradeVis.ok, `SA-12: Markets Trade button clipped (${JSON.stringify(tradeVis)})`).toBe(true);
        }
        if (sub === 'businesses') {
          await expect(page.locator('#money-content [data-biz-global="spinout_deep_tech"]'), 'SA-13: Spinout hidden with 0 patents').toHaveCount(0);
        }
        await auditSurface(page, shotName, findings);
      }
    }

    await page.locator('[data-money-sub="cashflow"]').click();
    await page.waitForTimeout(200);
    if (await page.locator('#btn-open-fire-calc').isVisible()) {
      await page.locator('#btn-open-fire-calc').click();
      await page.waitForTimeout(300);
      await auditSurface(page, '23_modal_fire_calc_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    // World: Stitch Atlas Map + Table + Relocate Modal + City Compare Modal + World News
    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await page.waitForTimeout(350);
    await auditSurface(page, '24_adult_world_atlas_ru_obsidian', findings);

    if (await page.locator('[data-atlas-view="table"]').isVisible()) {
      await page.locator('[data-atlas-view="table"]').click();
      await page.waitForTimeout(280);
      await auditSurface(page, '25_adult_world_table_ru_obsidian', findings);
      await page.locator('[data-atlas-view="map"]').click();
      await page.waitForTimeout(250);
    }

    // Pick a foreign country (e.g. Germany / Japan / Turkey) on map to test Relocate & Compare modals
    const foreignPath = page.locator('.world-atlas-grid [data-map-iso="DEU"], .world-atlas-grid [data-map-iso="TUR"], .world-atlas-grid [data-map-iso="JPN"]').first();
    if (await foreignPath.count()) {
      await foreignPath.click({ force: true });
      await page.waitForTimeout(250);
    }
    if (await page.locator('[data-relocate-iso]').first().isVisible()) {
      await page.locator('[data-relocate-iso]').first().click();
      await page.waitForTimeout(350);
      await auditSurface(page, '26_modal_relocate_visas_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }
    if (await page.locator('[data-atlas-compare]').first().isVisible()) {
      await page.locator('[data-atlas-compare]').first().click();
      await page.waitForTimeout(350);
      const cmpTxt = await page.locator('#city-compare-modal-body').innerText();
      expect(cmpTxt, 'SA-19: City Compare must show real non-zero effective tax for Germany').not.toMatch(/Эффективный налог\s*0\.0%/);
      await auditSurface(page, '27_modal_city_compare_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    await page.locator('[data-world-sub="news"]').click();
    await page.waitForTimeout(250);
    const newsTxt = await page.locator('#world-content').innerText();
    expect(newsTxt, 'SA-20: World News corridors must localize ISO3 codes').not.toMatch(/\b(?:DEU|USA|JPN|SGP|TUR)\s*↔\s*(?:DEU|USA|JPN|SGP|TUR)\b/);
    await auditSurface(page, '28_adult_world_news_ru_obsidian', findings);

    // People & Power: Social, Family Tree (+ Person Dossier), Crime, Politics (SA-17), Items (SA-18), Legacy (SA-23)
    await page.locator('#tab-people').click();
    for (const [sub, shotName] of [
      ['social', '29_adult_people_social_ru_obsidian'],
      ['kinship', '30_adult_people_family_tree_ru_obsidian'],
      ['crime', '31_adult_people_crime_ru_obsidian'],
      ['civic', '32_adult_people_politics_ru_obsidian'],
      ['items', '33_adult_people_items_ru_obsidian'],
      ['legacy', '34_adult_people_legacy_estate_ru_obsidian'],
    ]) {
      const btn = page.locator(`[data-people-sub="${sub}"]`);
      if (await btn.isVisible()) {
        await btn.click();
        await page.waitForTimeout(300);
        if (sub === 'civic') {
          await expect(page.locator('#civic-parliament-legend'), 'SA-17: Parliament legend rendered below bar').toBeVisible();
        }
        if (sub === 'legacy') {
          await expect(page.locator('#people-content [data-est-cmd="create_child_trust"]'), 'SA-23: Child trust hidden with 0 children').toHaveCount(0);
          const fndBtn = page.locator('#people-content [data-est-cmd="create_foundation"]');
          if (await fndBtn.count()) {
            await expect(fndBtn.first(), 'SA-23: $250K Foundation disabled with $45K cash').toBeDisabled();
          }
        }
        await auditSurface(page, shotName, findings);
      }
    }

    for (const lsub of ['hof', 'bucket', 'retirement']) {
      const lb = page.locator(`[data-legacy-sub="${lsub}"]`);
      if (await lb.isVisible()) {
        await lb.click();
        await page.waitForTimeout(250);
        await auditSurface(page, `35_adult_legacy_${lsub}_ru_obsidian`, findings);
      }
    }

    // Click a node in Family Tree to inspect Person Dossier modal
    await page.locator('[data-people-sub="kinship"]').click();
    await page.waitForTimeout(250);
    const fNode = page.locator('#family-tree-svg .ftree-svg-node[data-person-id]').nth(1);
    if (await fNode.isVisible()) {
      await fNode.click();
      await page.waitForTimeout(300);
      await auditSurface(page, '36_modal_person_dossier_ru_obsidian', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    // Core Chrome Modals: Vitals Inspector (all 5 tabs, shot Stress & Resilience in Light), Command Palette, Save/Load, Settings (all 5 tabs), Notifications
    await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));
    await page.locator('#btn-open-vitals').click();
    await page.waitForTimeout(250);
    for (const vt of ['overview', 'health', 'stress', 'load', 'resilience']) {
      await page.locator(`[data-vitals-tab="${vt}"]`).click();
      await page.waitForTimeout(180);
      await auditSurface(page, `37_modal_vitals_${vt}_ru_light`, findings);
    }
    await page.keyboard.press('Escape');
    await page.waitForTimeout(150);

    await page.locator('#btn-actions').click();
    await page.waitForTimeout(280);
    await auditSurface(page, '38_modal_command_palette_ru_light', findings);
    await page.keyboard.press('Escape');
    await page.waitForTimeout(150);

    await page.keyboard.press('F9');
    await page.waitForTimeout(280);
    await auditSurface(page, '39_modal_saveload_ru_light', findings);
    await page.keyboard.press('Escape');
    await page.waitForTimeout(150);

    await page.locator('#btn-settings').click();
    await page.waitForTimeout(220);
    const settingsHeights = [];
    for (const stab of await page.locator('#dlg-settings [data-settings-tab]').all()) {
      if (await stab.isVisible()) {
        await stab.click();
        await page.waitForTimeout(120);
        settingsHeights.push(await page.locator('#dlg-settings').evaluate((el) => Math.round(el.getBoundingClientRect().height)));
      }
    }
    await auditSurface(page, '40_modal_settings_ru_light', findings);
    if (settingsHeights.length >= 2 && Math.max(...settingsHeights) - Math.min(...settingsHeights) > 4) {
      findings.push({ screen: 'modal_settings', issues: [{ kind: 'settings_height_jump', detail: settingsHeights.join(',') }] });
    }
    await page.keyboard.press('Escape');
    await page.waitForTimeout(150);

    // Notifications drawer
    const bell = page.locator('#btn-notifications').first();
    if (await bell.isVisible()) {
      await bell.click();
      await page.waitForTimeout(200);
      await auditSurface(page, '41_popover_notifications_ru_light', findings);
      await page.keyboard.press('Escape');
      await page.waitForTimeout(150);
    }

    // 1024x768 Compact Light Desktop Check (Money Cashflow + Family Tree + World Atlas)
    await page.setViewportSize({ width: 1024, height: 768 });
    await page.locator('#tab-money').click();
    await page.locator('[data-money-sub="cashflow"]').click();
    await page.waitForTimeout(250);
    await auditSurface(page, '42_compact_1024_money_ru_light', findings);

    await page.locator('#tab-world').click();
    await page.locator('[data-world-sub="map"]').click();
    await page.waitForTimeout(250);
    await auditSurface(page, '43_compact_1024_world_ru_light', findings);

    await page.locator('#tab-people').click();
    await page.locator('[data-people-sub="kinship"]').click();
    await page.waitForTimeout(250);
    await auditSurface(page, '44_compact_1024_family_ru_light', findings);

    if (SHOT_DIR) {
      fs.writeFileSync(path.join(SHOT_DIR, 'audit_report.json'), JSON.stringify({
        consoleErrors,
        pageErrors,
        findingsCount: findings.length,
        findings,
      }, null, 2));
    }

    expect(consoleErrors, 'Zero console errors during full interactive playtest').toEqual([]);
    expect(pageErrors, 'Zero uncaught page errors during full interactive playtest').toEqual([]);
    expect(findings, `Playtest audit findings: ${JSON.stringify(findings, null, 2)}`).toEqual([]);
  });
});
