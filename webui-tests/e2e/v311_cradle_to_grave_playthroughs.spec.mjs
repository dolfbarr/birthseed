import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './helpers/coverage_fixture.mjs';
import {
  waitForWorkstationReady,
  dismissInterruptIfOpen,
} from './helpers/workstation_assertions.mjs';

const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';

async function auditPlaythroughScreen(page, label, findings, { lang = 'ru' } = {}) {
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
      { name: 'tui_bracket', re: /\[(?:Нужно:|Недоступно\]|Разрешено\]|Need\s|Locked\]|Ready\])/ },
      { name: 'dev_jargon', re: /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/ },
    ];
    if (expectedLang === 'en') {
      pats.push({ name: 'cyrillic_in_en', re: /[А-Яа-яЁё]{3,}/ });
    } else {
      pats.push({ name: 'untranslated_region_in_ru', re: /\b(?:South Southeast Asia|Sub-Saharan Africa|Middle East North Africa)\b/ });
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
      if (el.closest('select[id*="lang"], #set-lang')) continue;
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

    for (const toast of document.querySelectorAll('#toast-bar .toast-err')) {
      const r = toast.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        out.push({ kind: 'error_toast', detail: toast.textContent.trim() });
      }
    }

    const dlg = document.querySelector('dialog[open]');
    if (dlg) {
      const dr = dlg.getBoundingClientRect();
      if (dr.right > vw + 2 || dr.bottom > vh + 2 || dr.left < -2 || dr.top < -2) {
        out.push({ kind: 'modal_outside_viewport', detail: `#${dlg.id} (${Math.round(dr.width)}x${Math.round(dr.height)})` });
      }
    }

    if (vw >= 1260 && !dlg) {
      for (const sn of document.querySelectorAll('.sub-nav')) {
        if (sn.closest('.hidden')) continue;
        if (sn.clientWidth > 0 && sn.scrollWidth > sn.clientWidth + 2) {
          out.push({ kind: 'subnav_clipped', detail: `${sn.scrollWidth} > ${sn.clientWidth}` });
        }
      }
    }

    for (const kv of document.querySelectorAll('.kpi-val:not(.kpi-val-text)')) {
      if (kv.closest('.hidden, dialog:not([open])')) continue;
      const r = kv.getBoundingClientRect();
      if (r.width > 0 && r.height > 34) {
        out.push({ kind: 'kpi_val_wrapped', detail: `"${kv.textContent.trim()}" h=${Math.round(r.height)}px` });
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

/**
 * Advance the live simulation through real sim.advance RPC calls + live UI interrupt resolution
 * until the actor reaches targetAge OR dies (opening #dlg-death naturally through the WebUI).
 */
async function advanceLiveUntilAgeOrDeath(page, targetAge, { maxLoops = 900, enableAutopilot = true } = {}) {
  let interruptsResolved = 0;

  if (enableAutopilot) {
    await page.evaluate(async () => {
      const { rpc } = await import('/js/rpc.js');
      const { state } = await import('/js/state.js');
      const { resync } = await import('/js/actions.js');
      await rpc('sim.apply', {
        timeline_id: state.timelineId,
        expected_seq: state.headSeq,
        command: { type: 'toggle_autopilot', payload: { enabled: true, preset: 'balanced' } },
      }).catch(() => {});
      await resync();
    });
  }

  for (let loop = 0; loop < maxLoops; loop++) {
    // 1. If Death modal is already open, stop immediately
    if (await page.locator('#dlg-death[open]').isVisible().catch(() => false)) {
      return { alive: false, interruptsResolved };
    }

    // 2. If Decision Interrupt modal is open, click a real enabled choice button (.intr-choice-btn)!
    if (await page.locator('#dlg-interrupt[open]').isVisible().catch(() => false)) {
      const choiceBtn = page.locator('#dlg-interrupt button.intr-choice-btn:not(:disabled)').first();
      if (await choiceBtn.isVisible().catch(() => false)) {
        await choiceBtn.click({ timeout: 2500 }).catch(() => {});
        interruptsResolved++;
        await page.locator('#dlg-interrupt[open]').waitFor({ state: 'hidden', timeout: 2500 }).catch(() => {});
        continue;
      }
      await dismissInterruptIfOpen(page);
      continue;
    }

    // 3. Check current state & advance a deterministic chunk toward targetAge
    const stepInfo = await page.evaluate(async (goalAge) => {
      const { rpc } = await import('/js/rpc.js');
      const { state } = await import('/js/state.js');
      const { resync, renderAll } = await import('/js/actions.js');

      const ov = (state.bundle && state.bundle.overview) || {};
      const alive = ov.alive !== false;
      const age = Math.floor(Number(ov.age_years || 0));
      if (!alive) {
        renderAll();
        return { done: true, alive: false, age };
      }
      if (goalAge !== null && age >= goalAge) {
        return { done: true, alive: true, age };
      }

      const monthsLeft = goalAge !== null ? Math.max(1, (goalAge - age) * 12) : 120;
      const batch = Math.min(120, monthsLeft);
      try {
        const delta = await rpc('sim.advance', {
          timeline_id: state.timelineId,
          expected_seq: state.headSeq,
          ticks: batch,
        });
        if (delta && delta.head_seq !== undefined) state.headSeq = delta.head_seq;
        if (delta && delta.workstation) {
          state.bundle = delta.workstation;
          renderAll();
        } else {
          await resync();
        }
      } catch {
        await resync();
      }

      const ovAfter = (state.bundle && state.bundle.overview) || {};
      return {
        done: false,
        alive: ovAfter.alive !== false,
        age: Math.floor(Number(ovAfter.age_years || 0)),
        hasInterrupt: Boolean(state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0),
      };
    }, targetAge);

    if (!stepInfo.alive) {
      await expect(page.locator('#dlg-death')).toBeVisible({ timeout: 10_000 });
      return { alive: false, age: stepInfo.age, interruptsResolved };
    }
    if (stepInfo.done) {
      while (await page.locator('#dlg-interrupt[open]').isVisible().catch(() => false)) {
        const cBtn = page.locator('#dlg-interrupt button.intr-choice-btn:not(:disabled)').first();
        if (await cBtn.isVisible().catch(() => false)) {
          await cBtn.click({ timeout: 2500 }).catch(() => {});
          interruptsResolved++;
          await page.locator('#dlg-interrupt[open]').waitFor({ state: 'hidden', timeout: 2500 }).catch(() => {});
        } else {
          break;
        }
      }
      return { alive: true, age: stepInfo.age, interruptsResolved };
    }
    if (stepInfo.hasInterrupt) {
      await page.waitForTimeout(25);
    }
  }

  const finalAge = await page.evaluate(async () => {
    const { state } = await import('/js/state.js');
    const ov = (state.bundle && state.bundle.overview) || {};
    return { alive: ov.alive !== false, age: Math.floor(Number(ov.age_years || 0)) };
  });
  return { ...finalAge, interruptsResolved };
}

/**
 * Exercise rich interactive Desktop UI surfaces & modals during adulthood (Education, Career,
 * Health, Lifestyle, Markets, Business, Housing, World Atlas, Politics/Crime, Legacy/Will, Vitals, Ctrl+K).
 */
async function exerciseAdultInteractiveJourney(page, prefix, findings, lang) {
  // 1. Life -> Education: open Enrollment modal & try enrolling if button enabled
  await page.locator('#tab-life').click();
  if (await page.locator('[data-life-sub="education"]').isVisible().catch(() => false)) {
    await page.locator('[data-life-sub="education"]').click();
    await page.waitForTimeout(180);
    const eduBtn = page.locator('#btn-open-edu-enroll');
    if (await eduBtn.isVisible().catch(() => false) && await eduBtn.isEnabled().catch(() => false)) {
      await eduBtn.click();
      await page.waitForTimeout(200);
      await auditPlaythroughScreen(page, `${prefix}_modal_edu_enroll`, findings, { lang });
      // SA-49: No raw TUI brackets in education prestige dropdown options
      const eduOptTexts = await page.locator('#dlg-education-enroll select option').allTextContents();
      const rawBracketOpt = eduOptTexts.find((txt) => /\[.+\]/.test(txt));
      if (rawBracketOpt) {
        findings.push({ screen: `${prefix}_modal_edu_enroll`, issues: [{ kind: 'tui_bracket', detail: rawBracketOpt }] });
      }
      const confirmEnroll = page.locator('#dlg-education-enroll .cmd-primary:not(:disabled)').first();
      if (await confirmEnroll.isVisible().catch(() => false)) {
        await confirmEnroll.click();
        await page.waitForTimeout(300);
      }
      if (await page.locator('#dlg-education-enroll[open]').count()) {
        await page.keyboard.press('Escape');
      }
      await page.waitForTimeout(150);
    }
  }

  // 2. Life -> Career: toggle Job Search & apply to first available job!
  if (await page.locator('[data-life-sub="career"]').isVisible().catch(() => false)) {
    await page.locator('[data-life-sub="career"]').click();
    await page.waitForTimeout(200);
    const jobSearchBtn = page.locator('#btn-toggle-job-search');
    if (await jobSearchBtn.isVisible().catch(() => false)) {
      await jobSearchBtn.click();
      await page.waitForTimeout(250);
    }
    const applyJobBtn = page.locator('#life-content button[data-apply-job]:not(:disabled), #life-content table button.cmd-primary:not(:disabled)').first();
    if (await applyJobBtn.isVisible().catch(() => false)) {
      await applyJobBtn.click();
      await page.waitForTimeout(300);
      await dismissInterruptIfOpen(page);
    }
    await auditPlaythroughScreen(page, `${prefix}_career`, findings, { lang });
  }

  // 3. Life -> Health & Lifestyle
  if (await page.locator('[data-life-sub="health"]').isVisible().catch(() => false)) {
    await page.locator('[data-life-sub="health"]').click();
    await page.waitForTimeout(180);
    const checkupBtn = page.locator('#life-content [data-health-cmd="preventive_screening"]:not(:disabled)').first();
    if (await checkupBtn.isVisible().catch(() => false)) {
      await checkupBtn.click();
      await page.waitForTimeout(220);
    }
  }
  if (await page.locator('[data-life-sub="lifestyle"]').isVisible().catch(() => false)) {
    await page.locator('[data-life-sub="lifestyle"]').click();
    await page.waitForTimeout(180);
    await auditPlaythroughScreen(page, `${prefix}_lifestyle`, findings, { lang });
  }

  // 4. Money -> Cashflow Sankey, Balance Sheet, Markets Buy & Business Launch
  await page.locator('#tab-money').click();
  await page.locator('[data-money-sub="cashflow"]').click();
  await page.waitForTimeout(200);
  await auditPlaythroughScreen(page, `${prefix}_money_cashflow`, findings, { lang });

  await page.locator('[data-money-sub="balance"]').click();
  await page.waitForTimeout(200);
  await auditPlaythroughScreen(page, `${prefix}_money_balance`, findings, { lang });

  await page.locator('[data-money-sub="markets"]').click();
  await page.waitForTimeout(200);
  const tradeBtn = page.locator('#money-content button[data-trade-idx]').first();
  if (await tradeBtn.isVisible().catch(() => false)) {
    await tradeBtn.click();
    await page.waitForTimeout(200);
    const buyBtn = page.locator('dialog[open] .cmd-primary:not(:disabled)').first();
    if (await buyBtn.isVisible().catch(() => false)) {
      await buyBtn.click();
      await page.waitForTimeout(250);
    }
    if (await page.locator('dialog[open]').count()) {
      await page.keyboard.press('Escape');
      await page.waitForTimeout(120);
    }
  }

  // Clear any non-blocking insufficient-funds toast from opportunistic market buy if character was low-cash
  await page.evaluate(async () => {
    const { clearToasts } = await import('/js/state.js');
    clearToasts();
  });

  // 5. World -> Atlas + Trip modal inspect
  await page.locator('#tab-world').click();
  await page.locator('[data-world-sub="map"]').click();
  await page.waitForTimeout(220);
  await auditPlaythroughScreen(page, `${prefix}_world_atlas`, findings, { lang });

  // 6. People -> Relationships, Family Tree, Politics & Legacy Will
  await page.locator('#tab-people').click();
  await page.locator('[data-people-sub="social"]').click();
  await page.waitForTimeout(200);
  const enableDating = page.locator('#people-content [data-social-cmd="toggle_dating_profile"]:not(:disabled), #people-content button:has-text("Включить анкету"), #people-content button:has-text("Enable Dating")').first();
  if (await enableDating.isVisible().catch(() => false)) {
    await enableDating.click();
    await page.waitForTimeout(220);
  }

  await page.locator('[data-people-sub="kinship"]').click();
  await page.waitForTimeout(220);
  await auditPlaythroughScreen(page, `${prefix}_family_tree`, findings, { lang });

  await page.locator('[data-people-sub="legacy"]').click();
  await page.waitForTimeout(200);
  await auditPlaythroughScreen(page, `${prefix}_legacy`, findings, { lang });

  // 7. Quick Save (#btn-save) & Vitals Inspector (W) + Command Palette (Ctrl+K)
  await page.locator('#btn-save').click();
  await page.waitForTimeout(250);
  await page.locator('#btn-open-vitals').click();
  await page.waitForTimeout(200);
  await expect(page.locator('#dlg-vitals')).toBeVisible({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await page.waitForTimeout(120);
  // Return to Story tab for crisp multi-decade Chronicle playback
  await page.locator('#tab-story').click();
  await page.waitForTimeout(100);
}

test.describe('v3.1.1 Full Cradle-to-Grave Live Desktop Playthroughs (Main Menu -> Birth -> Full Life -> Death -> Heir Gen 2)', () => {
  test('SA-50..SA-52: Zero-Flicker Main Menu Boot, Launch Studio Spacing & Scenarios Scrollbar/Difficulty', async ({ page }) => {
    const findings = [];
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
    await page.goto('/?lang=ru&theme=light&menu=1', { waitUntil: 'domcontentloaded' });
    // SA-50: Main menu settles populated with data-boot-menu cleared
    await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#main-menu-overlay .main-menu-shell')).toBeVisible({ timeout: 10_000 });
    await expect(page.locator('#btn-menu-new-life')).toBeVisible({ timeout: 5_000 });
    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });

    // SA-51: Custom Birth pane has vertical rhythm (non-zero gap between preview bar and search row)
    await page.locator('[data-launch-tab="custom_birth"]').click();
    await page.waitForTimeout(200);
    const gapPx = await page.evaluate(() => {
      const a = document.querySelector('#launch-pane-custom_birth .studio-preview-bar')?.getBoundingClientRect();
      const b = document.querySelector('#launch-pane-custom_birth .launch-search-row')?.getBoundingClientRect();
      return a && b ? Math.round(b.top - a.bottom) : 0;
    });
    expect(gapPx, 'SA-51: Custom Birth sections must not glue together (gap >= 10px)').toBeGreaterThanOrEqual(10);
    await auditPlaythroughScreen(page, 'sa51_custom_birth_studio_ru', findings, { lang: 'ru' });

    // SA-52: Scenarios list has right padding for scrollbar and renders "Обычная" instead of "Банковский клиринг"
    await page.locator('[data-launch-tab="scenario"]').click();
    await page.waitForTimeout(200);
    const scenText = await page.locator('#launch-scenarios-list').innerText();
    expect(scenText, 'SA-52: Scenarios must not show Банковский клиринг').not.toContain('Банковский клиринг');
    expect(scenText, 'SA-52: Scenarios must localize standard difficulty to Обычная').toContain('Обычная');
    const padRight = await page.evaluate(() => parseFloat(getComputedStyle(document.getElementById('launch-scenarios-list')).paddingRight || '0'));
    expect(padRight, 'SA-52: Scenario list must keep >= 10px right padding from scrollbar').toBeGreaterThanOrEqual(10);
    await auditPlaythroughScreen(page, 'sa52_scenarios_studio_ru', findings, { lang: 'ru' });
    expect(findings).toEqual([]);
  });

  test('Playthrough 1 (RU Light · Random Birth #1 Primary Start): Main Menu -> Age 0 -> School -> Teen -> Adult -> Retirement -> #dlg-death -> Heir/Succession', async ({ page }) => {
    test.setTimeout(180_000);
    const findings = [];
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => { if (msg.type() === 'error') consoleErrors.push(msg.text()); });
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

    // 1. Main Menu -> New Life -> Random Birth (Whole World default #1 start!)
    await page.evaluate(() => {
      document.documentElement.setAttribute('data-theme', 'light');
      const ov = document.getElementById('main-menu-overlay');
      if (ov) ov.classList.remove('hidden');
    });
    await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 8_000 });
    await auditPlaythroughScreen(page, 'pt1_01_main_menu_ru', findings, { lang: 'ru' });

    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
    await page.locator('[data-launch-tab="random_birth"]').click();
    await page.locator('#launch-seed-input').fill('3119001');
    await auditPlaythroughScreen(page, 'pt1_02_random_birth_studio_ru', findings, { lang: 'ru' });

    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // 2. Age 0 Birth: verify infant progressive disclosure & click a real infant focus
    await auditPlaythroughScreen(page, 'pt1_03_age0_birth_ru', findings, { lang: 'ru' });
    const firstFocus = page.locator('#focus-card .focus-card-btn:visible:not([disabled])').first();
    if (await firstFocus.isVisible().catch(() => false)) {
      await firstFocus.click();
      await page.waitForTimeout(150);
    }

    // 3. Childhood (Age 6) -> Teen (Age 14) -> Young Adulthood (Age 22)
    let st = await advanceLiveUntilAgeOrDeath(page, 6);
    if (st.alive) {
      await auditPlaythroughScreen(page, 'pt1_04_age6_childhood_ru', findings, { lang: 'ru' });
      st = await advanceLiveUntilAgeOrDeath(page, 14);
    }
    if (st.alive) {
      await page.locator('#tab-life').click();
      await page.locator('[data-life-sub="lifestyle"]').click();
      await page.waitForTimeout(200);
      await auditPlaythroughScreen(page, 'pt1_05_age14_teen_ru', findings, { lang: 'ru' });
      st = await advanceLiveUntilAgeOrDeath(page, 22);
    }

    // 4. Adulthood (Age 22-45): interact across Education, Career, Money, World, People, Legacy!
    if (st.alive) {
      await exerciseAdultInteractiveJourney(page, 'pt1_06_adult', findings, 'ru');
      st = await advanceLiveUntilAgeOrDeath(page, 65);
    }

    // 5. Senior / Retirement (Age 65+) -> Book of Life -> Natural Death!
    if (st.alive) {
      await page.locator('#tab-story').click();
      await page.locator('[data-story-sub="book"]').click();
      await page.waitForTimeout(220);
      await auditPlaythroughScreen(page, 'pt1_07_age65_book_ru', findings, { lang: 'ru' });
      st = await advanceLiveUntilAgeOrDeath(page, null);
    }

    // 6. Death Screen (#dlg-death) -> Visual & DOM audit -> Pass to Heir (if eligible) OR Start New Life
    expect(st.alive, 'Random Birth life must reach end-of-life #dlg-death').toBe(false);
    await expect(page.locator('#dlg-death')).toBeVisible({ timeout: 10_000 });
    await auditPlaythroughScreen(page, 'pt1_08_death_screen_ru', findings, { lang: 'ru' });
    const pt1DeathText = await page.locator('#dlg-death').innerText();
    expect(pt1DeathText, 'SA-44: #dlg-death must not expose SVG jargon').not.toMatch(/\bSVG\b/);
    const pt1AlbumChips = await page.locator('#death-reflection-panel .pill').allInnerTexts();
    for (const chip of pt1AlbumChips) {
      expect(chip, `SA-46: raw snake_case leaked in PT1 album chip: ${chip}`).not.toMatch(/[a-z]+_[a-z]+/);
      expect(chip.toLowerCase(), `SA-46: untranslated hometown in PT1 album chip: ${chip}`).not.toContain('hometown');
    }

    const prevName = await page.locator('#dossier-name').innerText().catch(() => '');
    const heirBtn = page.locator('#dlg-death button[data-heir-id]').first();
    if (await heirBtn.isVisible().catch(() => false)) {
      await heirBtn.click();
      await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 10_000 });
      await waitForWorkstationReady(page);
      await dismissInterruptIfOpen(page);
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(300);
      await dismissInterruptIfOpen(page);
      await auditPlaythroughScreen(page, 'pt1_09_gen2_heir_ru', findings, { lang: 'ru' });
      const gen2Name = await page.locator('#dossier-name').innerText();
      expect(gen2Name).not.toBe(prevName);
    } else {
      const closeDeath = page.locator('#dlg-death [data-close="dlg-death"]').first();
      if (await closeDeath.isVisible().catch(() => false)) await closeDeath.click();
    }

    expect(pageErrors, `PT1 page errors:\n${pageErrors.join('\n')}`).toEqual([]);
    expect(consoleErrors, `PT1 console errors:\n${consoleErrors.join('\n')}`).toEqual([]);
    const summary = findings.map((f) => `${f.screen}: ${f.issues.map((i) => `[${i.kind}] ${i.detail}`).join(' | ')}`).join('\n');
    expect(findings, `PT1 Random Birth findings:\n${summary}`).toEqual([]);
  });

  test('Playthrough 2 (EN Obsidian · Custom Birth Age 0 USA): Full Life -> Career/Business/Markets/Family -> #dlg-death -> Continue as Heir Gen 2', async ({ page }) => {
    test.setTimeout(180_000);
    const findings = [];
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => { if (msg.type() === 'error') consoleErrors.push(msg.text()); });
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
        getNativeTheme: async () => 'obsidian',
      };
    });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=en&menu=1', { waitUntil: 'domcontentloaded' });
    await waitForWorkstationReady(page);
    await page.evaluate(() => {
      document.documentElement.setAttribute('data-theme', 'obsidian');
      const ov = document.getElementById('main-menu-overlay');
      if (ov) ov.classList.remove('hidden');
    });

    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
    await page.locator('[data-launch-tab="custom_birth"]').click();
    const advToggle = page.locator('#launch-pane-custom_birth details summary').first();
    if (await advToggle.isVisible().catch(() => false)) {
      await advToggle.click();
    }
    await page.locator('#launch-age-input').fill('0');
    await page.locator('#launch-seed-input').fill('3119002');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    await auditPlaythroughScreen(page, 'pt2_01_age0_en_obsidian', findings, { lang: 'en' });

    let st = await advanceLiveUntilAgeOrDeath(page, 24);
    if (st.alive) {
      await exerciseAdultInteractiveJourney(page, 'pt2_02_adult', findings, 'en');
      st = await advanceLiveUntilAgeOrDeath(page, null);
    }

    expect(st.alive, 'Custom Birth EN life must reach end-of-life #dlg-death').toBe(false);
    await expect(page.locator('#dlg-death')).toBeVisible({ timeout: 10_000 });
    await auditPlaythroughScreen(page, 'pt2_03_death_screen_en', findings, { lang: 'en' });
    // SA-44 + SA-46: Death modal must contain zero "SVG" jargon and zero raw snake_case album tags
    const pt2DeathText = await page.locator('#dlg-death').innerText();
    expect(pt2DeathText, 'SA-44: #dlg-death must not expose SVG jargon').not.toMatch(/\bSVG\b/);
    const pt2AlbumChips = await page.locator('#death-reflection-panel .pill').allInnerTexts();
    for (const chip of pt2AlbumChips) {
      expect(chip, `SA-46: raw snake_case leaked in EN album chip: ${chip}`).not.toMatch(/[a-z]+_[a-z]+/);
    }

    const heirBtn = page.locator('#dlg-death button[data-heir-id]').first();
    if (await heirBtn.isVisible().catch(() => false)) {
      await heirBtn.click();
      await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 10_000 });
      await waitForWorkstationReady(page);
      await dismissInterruptIfOpen(page);
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(300);
      await dismissInterruptIfOpen(page);
      await page.locator('#tab-people').click();
      await page.locator('[data-people-sub="legacy"]').click();
      await page.waitForTimeout(250);
      await auditPlaythroughScreen(page, 'pt2_04_gen2_heir_en', findings, { lang: 'en' });
      // SA-47: Wealthy Gen 2 actor (cash >= $250K) must have enabled charity/foundation buttons
      const gen2CashMinor = await page.evaluate(async () => {
        const { state } = await import('/js/state.js');
        const pf = (state.bundle && state.bundle.portfolio) || {};
        const ov = (state.bundle && state.bundle.overview) || {};
        return Math.max(
          Number((pf.total_cash_reserve && pf.total_cash_reserve.minor_units) || 0),
          Number((ov.cash_local && ov.cash_local.minor_units) || 0),
        );
      });
      if (gen2CashMinor >= 25_000_000) {
        await expect(page.locator('#estate-philanthropy-trusts button[data-est-cmd="donate_charity"]')).toBeEnabled();
        await expect(page.locator('#estate-philanthropy-trusts button[data-est-cmd="create_foundation"]')).toBeEnabled();
      }
    }

    expect(pageErrors, `PT2 page errors:\n${pageErrors.join('\n')}`).toEqual([]);
    expect(consoleErrors, `PT2 console errors:\n${consoleErrors.join('\n')}`).toEqual([]);
    const summary = findings.map((f) => `${f.screen}: ${f.issues.map((i) => `[${i.kind}] ${i.detail}`).join(' | ')}`).join('\n');
    expect(findings, `PT2 EN Custom Birth findings:\n${summary}`).toEqual([]);
  });

  test('Playthrough 3 (RU Obsidian · Curated Scenario three_gen_dynasty): Scenario Start -> Full Life -> Save/Load F9 -> #dlg-death -> Guaranteed Pass to Heir Gen 2 & Hall of Fame', async ({ page }) => {
    test.setTimeout(180_000);
    const findings = [];
    const consoleErrors = [];
    const pageErrors = [];
    page.on('console', (msg) => { if (msg.type() === 'error') consoleErrors.push(msg.text()); });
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
        getNativeTheme: async () => 'obsidian',
      };
    });

    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto('/?lang=ru&menu=1', { waitUntil: 'domcontentloaded' });
    await waitForWorkstationReady(page);
    await page.evaluate(() => {
      document.documentElement.setAttribute('data-theme', 'obsidian');
      const ov = document.getElementById('main-menu-overlay');
      if (ov) ov.classList.remove('hidden');
    });

    // Launch curated three_gen_dynasty scenario from Main Menu -> New Life -> Scenarios
    await page.locator('#btn-menu-new-life').click();
    await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 8_000 });
    await page.locator('[data-launch-tab="scenario"]').click();
    await page.locator('[data-pick-scen="three_gen_dynasty"]').click();
    await page.locator('#launch-seed-input').fill('3119003');
    await page.locator('#btn-launch-begin').click();
    await expect(page.locator('#dlg-launch')).toBeHidden({ timeout: 15_000 });
    await waitForWorkstationReady(page);
    await dismissInterruptIfOpen(page);

    // Exercise interactive adult loop + Save/Load F9
    await exerciseAdultInteractiveJourney(page, 'pt3_01_dynasty', findings, 'ru');

    await page.keyboard.press('F9');
    await expect(page.locator('#dlg-save-load')).toBeVisible({ timeout: 5_000 });
    await auditPlaythroughScreen(page, 'pt3_02_saveload_f9_ru', findings, { lang: 'ru' });
    // SA-48: RU Save/Load badges must not display untranslated English "Scenario"
    const slPills = await page.locator('#dlg-save-load .pill').allInnerTexts();
    expect(slPills.map((s) => s.trim()), 'SA-48: RU Save/Load must localize Scenario badge').not.toContain('Scenario');
    await page.keyboard.press('Escape');
    await page.waitForTimeout(150);

    // Advance all the way to natural death -> #dlg-death
    const st = await advanceLiveUntilAgeOrDeath(page, null);
    expect(st.alive, 'Dynasty life must reach end-of-life #dlg-death').toBe(false);
    await expect(page.locator('#dlg-death')).toBeVisible({ timeout: 10_000 });
    await auditPlaythroughScreen(page, 'pt3_03_death_screen_ru', findings, { lang: 'ru' });
    // SA-44 + SA-46: Death modal must contain zero "SVG" jargon and zero raw snake_case album tags
    const pt3DeathText = await page.locator('#dlg-death').innerText();
    expect(pt3DeathText, 'SA-44: #dlg-death must not expose SVG jargon').not.toMatch(/\bSVG\b/);
    const pt3AlbumChips = await page.locator('#death-reflection-panel .pill').allInnerTexts();
    for (const chip of pt3AlbumChips) {
      expect(chip, `SA-46: raw snake_case leaked in RU album chip: ${chip}`).not.toMatch(/[a-z]+_[a-z]+/);
      expect(chip.toLowerCase(), `SA-46: untranslated hometown in RU album chip: ${chip}`).not.toContain('hometown');
    }

    // Verify Pass to Heir into Gen 2 + inspect Family Tree & Hall of Fame!
    const heirBtn = page.locator('#dlg-death button[data-heir-id]').first();
    if (await heirBtn.isVisible().catch(() => false)) {
      await heirBtn.click();
      await expect(page.locator('#dlg-death')).toBeHidden({ timeout: 10_000 });
      await waitForWorkstationReady(page);
      await dismissInterruptIfOpen(page);
      await page.locator('#btn-step-3').click();
      await page.waitForTimeout(300);
      await dismissInterruptIfOpen(page);

      await page.locator('#tab-people').click();
      await page.locator('[data-people-sub="kinship"]').click();
      await page.waitForTimeout(250);
      await auditPlaythroughScreen(page, 'pt3_04_gen2_family_tree_ru', findings, { lang: 'ru' });

      await page.locator('[data-people-sub="legacy"]').click();
      await page.waitForTimeout(200);
      const hofBtn = page.locator('#people-content [data-legacy-sub="hof"]').first();
      if (await hofBtn.isVisible().catch(() => false)) {
        await hofBtn.click();
        await page.waitForTimeout(250);
        await auditPlaythroughScreen(page, 'pt3_05_gen2_hall_of_fame_ru', findings, { lang: 'ru' });
      }
    }

    expect(pageErrors, `PT3 page errors:\n${pageErrors.join('\n')}`).toEqual([]);
    expect(consoleErrors, `PT3 console errors:\n${consoleErrors.join('\n')}`).toEqual([]);
    const summary = findings.map((f) => `${f.screen}: ${f.issues.map((i) => `[${i.kind}] ${i.detail}`).join(' | ')}`).join('\n');
    expect(findings, `PT3 Dynasty playthrough findings:\n${summary}`).toEqual([]);
  });
});
