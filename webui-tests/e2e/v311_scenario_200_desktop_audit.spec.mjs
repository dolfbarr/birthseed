import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { test, expect } from './helpers/coverage_fixture.mjs';
import { waitForWorkstationReady, dismissInterruptIfOpen } from './helpers/workstation_assertions.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const FIXTURE_PATH = path.join(__dirname, 'fixtures', 'scenario_200_desktop_specs.json');
const SHOT_DIR = process.env.PLAYTEST_SHOT_DIR || '';
const REPORT_OUT = process.env.DESKTOP_200_REPORT_OUT || '';

// Representative visual gallery spanning all 16 PAT-* patterns, FAM-* families, ages, eras & currencies.
const GALLERY_IDS = new Set([
  'SC-001', 'SC-002', 'SC-008', 'SC-021', 'SC-027', 'SC-038', 'SC-046',
  'SC-053', 'SC-067', 'SC-076', 'SC-079', 'SC-094', 'SC-106', 'SC-118',
  'SC-135', 'SC-140', 'SC-154', 'SC-157', 'SC-170', 'SC-188', 'SC-196',
  'SC-203', 'CAR-01', 'CAR-17', 'CAR-29', 'CAR-37', 'CAR-50', 'CAR-61',
]);

// Pick the most relevant Desktop tab/subtab for each scenario's pattern/family (while covering all 5 tabs).
function pickTargetTab(spec, idx) {
  const g = spec.group || '';
  if (spec.starting_age < 5) {
    return idx % 2 === 0
      ? { tab: 'story', subAttr: 'data-story-sub', sub: 'chronicle' }
      : { tab: 'life', subAttr: 'data-life-sub', sub: 'profile' };
  }
  if (g === 'PAT-01' || g === 'PAT-06' || g === 'FAM-10' || g === 'FAM-16') {
    const cycle = [
      { tab: 'money', subAttr: 'data-money-sub', sub: 'balance' },
      { tab: 'money', subAttr: 'data-money-sub', sub: 'cashflow' },
      { tab: 'money', subAttr: 'data-money-sub', sub: 'markets' },
      { tab: 'money', subAttr: 'data-money-sub', sub: 'businesses' },
    ];
    return cycle[idx % cycle.length];
  }
  if (g === 'PAT-04' || g === 'PAT-05' || g === 'PAT-08') {
    return idx % 3 === 0
      ? { tab: 'world', subAttr: 'data-world-sub', sub: 'news' }
      : { tab: 'world', subAttr: 'data-world-sub', sub: 'map' };
  }
  if (g === 'PAT-09' || g === 'FAM-08' || g === 'FAM-09') {
    return { tab: 'people', subAttr: 'data-people-sub', sub: 'crime' };
  }
  if (g === 'PAT-13' || g === 'FAM-05') {
    return { tab: 'people', subAttr: 'data-people-sub', sub: 'civic' };
  }
  if (g === 'PAT-10' || g === 'PAT-12') {
    return idx % 2 === 0
      ? { tab: 'people', subAttr: 'data-people-sub', sub: 'social' }
      : { tab: 'people', subAttr: 'data-people-sub', sub: 'kinship' };
  }
  if (g === 'PAT-11') {
    return { tab: 'life', subAttr: 'data-life-sub', sub: 'health' };
  }
  if (g === 'PAT-07' || g === 'FAM-06' || g === 'FAM-12') {
    return idx % 2 === 0
      ? { tab: 'life', subAttr: 'data-life-sub', sub: 'education' }
      : { tab: 'life', subAttr: 'data-life-sub', sub: 'career' };
  }
  if (g === 'PAT-14' || g === 'PAT-16') {
    const cycle = [
      { tab: 'life', subAttr: 'data-life-sub', sub: 'lifestyle' },
      { tab: 'people', subAttr: 'data-people-sub', sub: 'legacy' },
      { tab: 'story', subAttr: 'data-story-sub', sub: 'book' },
    ];
    return cycle[idx % cycle.length];
  }
  if (g.startsWith('FAM-')) {
    const cycle = [
      { tab: 'life', subAttr: 'data-life-sub', sub: 'career' },
      { tab: 'money', subAttr: 'data-money-sub', sub: 'balance' },
      { tab: 'life', subAttr: 'data-life-sub', sub: 'housing' },
      { tab: 'people', subAttr: 'data-people-sub', sub: 'items' },
    ];
    return cycle[idx % cycle.length];
  }
  const fallback = [
    { tab: 'life', subAttr: 'data-life-sub', sub: 'profile' },
    { tab: 'money', subAttr: 'data-money-sub', sub: 'cashflow' },
    { tab: 'money', subAttr: 'data-money-sub', sub: 'balance' },
    { tab: 'life', subAttr: 'data-life-sub', sub: 'housing' },
    { tab: 'world', subAttr: 'data-world-sub', sub: 'map' },
  ];
  return fallback[idx % fallback.length];
}

async function auditLiveDesktopDOM(page, expectedLang) {
  return page.evaluate((lang) => {
    const issues = [];
    const vw = window.innerWidth;

    if (document.documentElement.scrollWidth > vw + 2) {
      issues.push({ kind: 'page_h_overflow', detail: `scrollWidth=${document.documentElement.scrollWidth} > ${vw}` });
    }

    const topbar = document.querySelector('header.topbar');
    if (topbar && topbar.offsetParent !== null && topbar.scrollWidth > topbar.clientWidth + 2) {
      issues.push({ kind: 'topbar_overflow', detail: `${topbar.scrollWidth} > ${topbar.clientWidth}` });
    }

    const pats = [
      { name: 'object_object', re: /\[object\s+Object\]/ },
      { name: 'undefined_nan', re: /\b(?:undefined|NaN)\b/ },
      { name: 'raw_macro', re: /\{\{|\}\}/ },
      { name: 'missing_key', re: /\[missing:/ },
      { name: 'tui_bracket', re: /\[(?:Нужно:|Недоступно\]|Разрешено\]|Need\s|Locked\]|Ready\])/ },
      { name: 'dev_jargon', re: /\b(?:SVG|ISO3|DTO|JSON|SFC|RPC|SimLOD)\b/ },
      { name: 'dingbat', re: /[★✎✓🔒⚖]|💎/u },
    ];
    if (lang === 'en') {
      pats.push({ name: 'cyrillic_in_en', re: /[А-Яа-яЁё]{3,}/ });
    } else {
      pats.push({ name: 'untranslated_region_in_ru', re: /\b(?:South Southeast Asia|Sub-Saharan Africa|Latin America|Middle East North Africa|East Asia Pacific)\b/ });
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
            issues.push({ kind: `text_${p.name}`, detail: `"${txt.slice(0, 80)}" in <${el.tagName.toLowerCase()}>` });
          }
        }
      }
    }

    // Visible error toasts
    for (const toast of document.querySelectorAll('#toast-bar .toast-err')) {
      const r = toast.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) {
        issues.push({ kind: 'error_toast', detail: toast.textContent.trim() });
      }
    }

    // Bare empty data tables
    for (const tbl of document.querySelectorAll('table.data-table')) {
      if (tbl.closest('.hidden, dialog:not([open])')) continue;
      const r = tbl.getBoundingClientRect();
      if (r.width > 0 && r.height > 0 && tbl.querySelectorAll('tbody tr').length === 0) {
        issues.push({ kind: 'bare_empty_table', detail: `empty table in ${tbl.closest('[id]')?.id || 'panel'}` });
      }
    }

    // Open inline mutation controls inside .center-panel (outside <dialog>)
    for (const panel of document.querySelectorAll('.center-panel:not(.hidden)')) {
      for (const inp of panel.querySelectorAll('input, select, textarea')) {
        if (inp.closest('dialog, .hidden')) continue;
        if (inp.dataset.filterControl === 'true' || inp.type === 'hidden') continue;
        const r = inp.getBoundingClientRect();
        if (r.width > 0 && r.height > 0) {
          issues.push({ kind: 'open_inline_form', detail: `<${inp.tagName.toLowerCase()} id="${inp.id}">` });
        }
      }
    }

    // SA-01: #cf-net vs #btn-view-trajectory overlap & wrap
    const cfNet = document.getElementById('cf-net');
    const trajBtn = document.getElementById('btn-view-trajectory');
    if (cfNet && cfNet.offsetParent !== null) {
      if (cfNet.getBoundingClientRect().height > 26) {
        issues.push({ kind: 'cf_net_wrapped', detail: `"${cfNet.textContent.trim()}"` });
      }
      if (trajBtn && trajBtn.offsetParent !== null) {
        const nr = cfNet.getBoundingClientRect();
        const tr = trajBtn.getBoundingClientRect();
        const ovX = Math.min(nr.right, tr.right) - Math.max(nr.left, tr.left);
        const ovY = Math.min(nr.bottom, tr.bottom) - Math.max(nr.top, tr.top);
        if (ovX > 1 && ovY > 1) {
          issues.push({ kind: 'cf_net_overlap', detail: `${Math.round(ovX)}x${Math.round(ovY)}px` });
        }
      }
    }

    // SA-06/SA-16: sub-nav clipping at 1280px+
    if (vw >= 1260) {
      for (const sn of document.querySelectorAll('.sub-nav')) {
        if (sn.closest('.hidden')) continue;
        if (sn.clientWidth > 0 && sn.scrollWidth > sn.clientWidth + 2) {
          issues.push({ kind: 'subnav_clipped', detail: `${sn.scrollWidth} > ${sn.clientWidth}` });
        }
      }
    }

    // SA-35: split minus sign in numeric .kpi-val
    for (const kv of document.querySelectorAll('.kpi-val:not(.kpi-val-text)')) {
      if (kv.closest('.hidden, dialog:not([open])')) continue;
      const r = kv.getBoundingClientRect();
      if (r.width > 0 && r.height > 34) {
        issues.push({ kind: 'kpi_val_wrapped', detail: `"${kv.textContent.trim()}" h=${Math.round(r.height)}px` });
      }
    }

    // SA-11: donut legend labels visible
    for (const drow of document.querySelectorAll('.donut-leg-row')) {
      if (drow.closest('.hidden')) continue;
      const lbl = drow.querySelector('.donut-leg-lbl');
      if (!lbl || !lbl.textContent.trim() || lbl.getBoundingClientRect().width < 12) {
        issues.push({ kind: 'donut_label_missing', detail: `w=${lbl ? Math.round(lbl.getBoundingClientRect().width) : 0}` });
      }
    }

    // SA-32: Balance sheet Total Assets == 0 while Net Worth > 0
    const balancePanel = document.querySelector('#money-content');
    if (balancePanel && balancePanel.offsetParent !== null) {
      const kpis = Array.from(balancePanel.querySelectorAll('.kpi-card')).map((c) => ({
        lbl: (c.querySelector('.kpi-lbl')?.textContent || '').trim(),
        val: (c.querySelector('.kpi-val')?.textContent || '').trim(),
      }));
      const nw = kpis.find((k) => /Капитал|Net Worth/i.test(k.lbl));
      const ta = kpis.find((k) => /Всего активов|Total Assets/i.test(k.lbl));
      if (nw && ta) {
        const nwZero = /^[^\d]*0(?:\.00)?$/.test(nw.val) || nw.val.startsWith('-');
        const taZero = /^[^\d]*0(?:\.00)?$/.test(ta.val);
        if (!nwZero && taZero) {
          issues.push({ kind: 'simlod_zero_assets', detail: `NW="${nw.val}" vs TotalAssets="${ta.val}"` });
        }
      }
    }

    // SA-02: unisex slash
    const bodyText = document.body ? (document.body.innerText || '') : '';
    if (/Свободен\s*\/\s*Свободна/.test(bodyText)) {
      issues.push({ kind: 'unisex_slash', detail: 'Свободен / Свободна' });
    }

    // Button overflow inside visible cards
    for (const card of document.querySelectorAll('.card, .side-card, .sub-card')) {
      if (card.closest('.hidden')) continue;
      const cr = card.getBoundingClientRect();
      if (cr.width < 1 || cr.height < 1) continue;
      for (const btn of card.querySelectorAll('button')) {
        if (btn.closest('.sub-nav, .data-table-wrap, .hidden')) continue;
        const br = btn.getBoundingClientRect();
        if (br.width > 0 && br.right > cr.right + 3) {
          issues.push({ kind: 'btn_overflow_card', detail: `"${btn.textContent.trim().slice(0, 32)}"` });
        }
      }
    }

    // SA-36: #kinship-card header sibling collision
    const kh = document.querySelector('#kinship-card .section-header-row');
    if (kh && kh.offsetParent !== null) {
      const kids = Array.from(kh.children).filter((el) => el.getBoundingClientRect().width > 0);
      if (kids.length >= 2) {
        const r0 = kids[0].getBoundingClientRect();
        const r1 = kids[1].getBoundingClientRect();
        if (r0.right > r1.left - 1 && Math.abs(r0.top - r1.top) < 12) {
          issues.push({ kind: 'kinship_header_collision', detail: `r0.right=${Math.round(r0.right)} > r1.left=${Math.round(r1.left)}` });
        }
      }
    }

    // Broken SVG sprite href
    for (const useEl of document.querySelectorAll('button svg use')) {
      const btn = useEl.closest('button');
      if (!btn || btn.closest('.hidden, dialog:not([open])')) continue;
      const br = btn.getBoundingClientRect();
      if (br.width < 1 || br.height < 1) continue;
      const href = useEl.getAttribute('href') || '';
      if (!href.includes('#i-')) {
        issues.push({ kind: 'broken_svg_use', detail: `href="${href}"` });
      }
    }

    const dossierName = (document.getElementById('dossier-name')?.textContent || '').trim();
    const badgeTimeline = (document.getElementById('badge-timeline')?.textContent || '').trim();
    const netWorth = (document.getElementById('cf-nw')?.textContent || '').trim();
    return { issues, dossierName, badgeTimeline, netWorth };
  }, expectedLang);
}

test.describe('v3.1.1 Desktop WebUI & Visual Audit Across All 200 Full + Partial Scenarios', () => {
  test('Launch and visually/DOM-audit all 200 Full + Partial scenarios in live Desktop WebUI (RU + EN)', async ({ page }) => {
    test.setTimeout(360_000);
    const specs = JSON.parse(fs.readFileSync(FIXTURE_PATH, 'utf8'));
    expect(specs.length, 'Fixture must contain all 200 Full + Partial scenarios').toBe(200);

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

    const results = [];
    const findings = [];
    let currentLang = 'ru';

    for (let i = 0; i < specs.length; i++) {
      const sc = specs[i];
      // Audit first 180 in RU (Obsidian + Light alternating every 60), final 20 in EN Light!
      const targetLang = i >= 180 ? 'en' : 'ru';
      const targetTheme = i < 90 ? 'obsidian' : 'light';

      if (targetLang !== currentLang) {
        currentLang = targetLang;
        await page.goto(`/?lang=${targetLang}`, { waitUntil: 'domcontentloaded' });
        await waitForWorkstationReady(page);
      }

      const targetTab = pickTargetTab(sc, i);
      const t0 = Date.now();

      // Launch scenario live via exact Desktop WebUI pipeline (timeline.create + resetTimelineCaches + hydrateActiveTab + renderAll)
      const launchRes = await page.evaluate(async ({ spec, theme, tabCfg }) => {
        const { rpc } = await import('/js/rpc.js');
        const { state, resetTimelineCaches, markTabsDirty } = await import('/js/state.js');
        const { renderAll, hydrateActiveTab, closeMainMenu } = await import('/js/actions.js');

        document.documentElement.setAttribute('data-theme', theme);
        resetTimelineCaches();

        const name = spec.launch.mode === 'scenario'
          ? `Scenario: ${spec.id}`
          : `Studio · ${spec.country_iso3}`;
        const res = await rpc('timeline.create', {
          name,
          seed: spec.seed,
          launch: spec.launch,
        });
        state.headSeq = res.head_seq || 0;
        state.timelineId = res.timeline_id;
        state.bundle = res.workstation;
        markTabsDirty();
        closeMainMenu();
        // Close any open dialog from previous scenario
        document.querySelectorAll('dialog[open]').forEach((d) => d.close());
        state.activeTab = tabCfg.tab;
        if (tabCfg.subAttr === 'data-story-sub') state.storySub = tabCfg.sub;
        if (tabCfg.subAttr === 'data-life-sub') state.lifeSub = tabCfg.sub;
        if (tabCfg.subAttr === 'data-money-sub') state.moneySub = tabCfg.sub;
        if (tabCfg.subAttr === 'data-world-sub') state.worldSub = tabCfg.sub;
        if (tabCfg.subAttr === 'data-people-sub') state.peopleSub = tabCfg.sub;
        await hydrateActiveTab();
        renderAll({ forceCenter: true });
        return { ok: true, timelineId: res.timeline_id };
      }, { spec: sc, theme: targetTheme, tabCfg: targetTab });

      expect(launchRes.ok).toBe(true);
      await dismissInterruptIfOpen(page);

      // Click the target tab/subtab via real DOM if visible so active tab classes & lazy renders match real clicks
      const tabBtn = page.locator(`#tab-${targetTab.tab}`);
      if (await tabBtn.isVisible().catch(() => false)) {
        await tabBtn.click();
        const subBtn = page.locator(`[${targetTab.subAttr}="${targetTab.sub}"]`);
        if (await subBtn.isVisible().catch(() => false)) {
          await subBtn.click();
        }
      }
      await page.waitForTimeout(80);

      // Step +1m on every 5th scenario (40 scenarios) to verify live tick advancement in Desktop UI
      if (i % 5 === 0) {
        const step1 = page.locator('#btn-step-1');
        if (await step1.isVisible().catch(() => false)) {
          await step1.click();
          await page.waitForTimeout(120);
          await dismissInterruptIfOpen(page);
        }
      }

      const audit = await auditLiveDesktopDOM(page, targetLang);
      const elapsedMs = Date.now() - t0;

      const rec = {
        id: sc.id,
        group: sc.group,
        verdict: sc.verdict,
        country: sc.country_iso3,
        age: sc.starting_age,
        lang: targetLang,
        theme: targetTheme,
        tab: `${targetTab.tab}/${targetTab.sub}`,
        actor: audit.dossierName,
        netWorth: audit.netWorth,
        issues: audit.issues,
        ms: elapsedMs,
      };
      results.push(rec);

      if (audit.issues.length > 0) {
        findings.push(rec);
        if (SHOT_DIR) {
          fs.mkdirSync(SHOT_DIR, { recursive: true });
          await page.screenshot({ path: path.join(SHOT_DIR, `fail_${sc.id}_${targetTab.tab}_${targetTab.sub}.png`), fullPage: false });
        }
      } else if (SHOT_DIR && GALLERY_IDS.has(sc.id)) {
        fs.mkdirSync(SHOT_DIR, { recursive: true });
        await page.screenshot({ path: path.join(SHOT_DIR, `ok_${sc.id}_${targetLang}_${targetTab.tab}_${targetTab.sub}.png`), fullPage: false });
      }
    }

    const reportObj = {
      total: results.length,
      clean: results.length - findings.length,
      withFindings: findings.length,
      consoleErrors,
      pageErrors,
      findings,
      results,
    };

    if (REPORT_OUT) {
      fs.mkdirSync(path.dirname(REPORT_OUT), { recursive: true });
      fs.writeFileSync(REPORT_OUT, JSON.stringify(reportObj, null, 2), 'utf8');
    } else if (SHOT_DIR) {
      fs.mkdirSync(SHOT_DIR, { recursive: true });
      fs.writeFileSync(path.join(SHOT_DIR, 'desktop_200_audit_report.json'), JSON.stringify(reportObj, null, 2), 'utf8');
    }

    expect(pageErrors, `Uncaught page errors:\n${pageErrors.join('\n')}`).toEqual([]);
    expect(consoleErrors, `Console errors:\n${consoleErrors.join('\n')}`).toEqual([]);

    const summary = findings
      .map((f) => `${f.id} (${f.country}, ${f.tab}, ${f.lang}): ${f.issues.map((x) => `[${x.kind}] ${x.detail}`).join(' | ')}`)
      .join('\n');
    expect(findings, `Desktop 200-scenario UI findings (${findings.length}/200):\n${summary}`).toEqual([]);
  });
});
