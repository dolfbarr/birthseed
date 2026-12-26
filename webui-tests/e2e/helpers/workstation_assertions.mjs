import { expect } from '@playwright/test';

const FORBIDDEN_ERROR_PATTERNS = [
  /expected_seq/i,
  /-3200[1-5]\b/,
  /\[missing:/i,
  /Loading operations telemetry/i,
];

const FORBIDDEN_TOFU_CHARS = [
  '\u060b', // ؋ Afghan Afghani
  '\u09f3', // ৳ Bangladeshi Taka
  '\ufdfc', // ﷼ Iranian/Yemeni Rial
  '\u17db', // ៛ Cambodian Riel
  '\u058f', // ֏ Armenian Dram
  '\ufffd', // Replacement character
];

const ENGLISH_LEAK_PHRASES_IN_RU = [
  'Living Standard',
  'Monthly Focus',
  'Action Command Center',
  'Progressive Income Tax',
  'Family Office',
  'Available Now',
  'Show Locked',
  'Decision Required',
  'Save Note',
  'Other Saved Lives',
  'Current Life Branches',
  'Loading operations telemetry',
  'Heirship Regime',
  'Own Vulnerabilities',
  'Illicit Heat',
  'World Map',
  'Life Book',
  'New Life',
];

export async function openLaunchStudio(page, tab = 'custom_birth', expandAdvanced = false) {
  const overlay = page.locator('#main-menu-overlay');
  // Guard against bootstrap auto-opening #main-menu-overlay right after isVisible() returns false
  if (!(await overlay.isVisible())) {
    try {
      await page.locator('#btn-main-menu').click({ timeout: 2_500 });
    } catch {
      if (!(await overlay.isVisible())) {
        await page.locator('#btn-main-menu').click({ timeout: 5_000 });
      }
    }
    await expect(overlay).toBeVisible({ timeout: 5_000 });
  }
  await page.locator('#btn-menu-new-life').click();
  await expect(page.locator('#dlg-launch')).toBeVisible({ timeout: 10_000 });
  if (tab) {
    await page.locator(`[data-launch-tab="${tab}"]`).click();
    await expect(page.locator(`#launch-pane-${tab}`)).toBeVisible({ timeout: 5_000 });
  }
  if (tab === 'custom_birth' && expandAdvanced) {
    const adv = page.locator('#launch-pane-custom_birth .studio-adv-details').first();
    if (!(await adv.evaluate((el) => el.open))) {
      await adv.locator('summary').click();
    }
  }
}

export async function waitForWorkstationReady(page) {
  await expect(page.locator('#dossier-name')).not.toHaveText('--', { timeout: 15_000 });
  await expect(page.locator('#footer-version')).toContainText(/Birthseed v\d+\.\d+\.\d+/, { timeout: 15_000 });
  await expect(page.locator('#hud-identity')).not.toHaveText('Loading…', { timeout: 15_000 });
}

export async function dismissInterruptIfOpen(page) {
  for (let i = 0; i < 6; i++) {
    const dlg = page.locator('#dlg-interrupt');
    if (await dlg.isVisible()) {
      const enabledBtn = dlg.locator('.intr-choice-btn:not([disabled])').first();
      if (await enabledBtn.count()) {
        await enabledBtn.click();
      } else {
        await page.keyboard.press('1');
      }
      await page.waitForTimeout(300);
    } else {
      break;
    }
  }
}

export async function setLanguageViaSettings(page, lang) {
  await page.locator('#btn-settings').click();
  await expect(page.locator('#dlg-settings')).toBeVisible({ timeout: 5_000 });
  await page.locator('[data-settings-tab="appearance"]').click();
  await page.locator('#set-lang').selectOption(lang);
  await page.locator('#btn-save-settings').click();
  await expect(page.locator('#dlg-settings')).toBeHidden({ timeout: 5_000 });
  if (lang === 'ru') {
    await expect(page.locator('#lbl-focus')).toHaveText('Фокус месяца', { timeout: 10_000 });
  } else {
    await expect(page.locator('#lbl-focus')).toHaveText('Monthly Focus', { timeout: 10_000 });
  }
}

export async function assertNoDoubleScrollbars(page, label) {
  const report = await page.evaluate(() => {
    const issues = [];
    const openDialogs = Array.from(document.querySelectorAll('dialog[open]'));
    for (const dlg of openDialogs) {
      const st = getComputedStyle(dlg);
      if (st.overflowY !== 'hidden') {
        issues.push(`${dlg.id}: overflow-y is ${st.overflowY} (expected hidden)`);
      }
      if (dlg.scrollHeight > dlg.clientHeight + 2) {
        issues.push(`${dlg.id}: dialog itself overflows vertically (${dlg.scrollHeight} > ${dlg.clientHeight})`);
      }
      const frame = dlg.querySelector('.modal-frame');
      if (frame) {
        const fst = getComputedStyle(frame);
        if ((fst.overflowY === 'auto' || fst.overflowY === 'scroll') && frame.scrollHeight > frame.clientHeight + 2) {
          issues.push(`${dlg.id} .modal-frame: outer frame scrolls alongside .modal-body`);
        }
      }
    }
    return issues;
  });
  expect(report, `${label}: double scrollbar violations`).toEqual([]);
}

export async function assertNoRawErrorsOrCodes(page, label) {
  const text = await page.evaluate(() => {
    const toast = document.getElementById('toast-bar')?.innerText || '';
    const main = document.querySelector('main')?.innerText || '';
    const openDlgs = Array.from(document.querySelectorAll('dialog[open]')).map((d) => d.innerText || '').join('\n');
    return `${toast}\n${main}\n${openDlgs}`;
  });
  for (const pat of FORBIDDEN_ERROR_PATTERNS) {
    expect(text, `${label}: matched forbidden error pattern ${pat}`).not.toMatch(pat);
  }
}

export async function assertNoEnglishLeaksInRU(page, label) {
  const report = await page.evaluate((phrases) => {
    const htmlLang = document.documentElement.getAttribute('lang') || '';
    const parts = [];
    const containers = [
      document.getElementById('desktop-titlebar'),
      document.querySelector('header.topbar'),
      document.querySelector('main.workstation'),
      document.querySelector('footer.bottombar'),
      ...Array.from(document.querySelectorAll('dialog[open]')),
    ].filter(Boolean);

    for (const c of containers) {
      parts.push(c.innerText || '');
    }
    const visible = parts.join('\n');
    const phraseLeaks = phrases.filter((phrase) => visible.includes(phrase));

    // UP-61 Gate 4: General TreeWalker + attribute (aria-label/title/placeholder) + SVG <text> Latin-token detector.
    const ALLOWED_TOKENS = new Set([
      'birthseed', 'en', 'ru', 'ok', 'esc', 'enter', 'tab', 'space', 'ctrl', 'alt', 'shift',
      'pgup', 'pgdn', 'home', 'end', 'f1', 'f2', 'f3', 'f4', 'f5', 'f6', 'f7', 'f8', 'f9', 'f10', 'f11', 'f12',
      'pdf', 'json', 'svg', 'png', 'csv', 'txt', 'md', 'markdown', 'utf', 'ascii', 'yaml', 'sql',
      'okabe', 'ito', 'webaudio', 'fire', 'it', 'ai', 'saas', 'etf', 'ipo', 'reit', 'vc', 'pe',
      'ceo', 'cto', 'cfo', 'vp', 'gm', 'mba', 'phd', 'md', 'jd', 'mbbs', 'ba', 'bs', 'ma', 'ms',
      'cpa', 'cfa', 'atpl', 'cefr', 'stem', 'ects', 'kyc', 'aml', 'esg', 'ngo', 'vip', 'fx',
      'cpi', 'gdp', 'ppp', 'ebitda', 'roi', 'kpi', 'rsu', 'ux', 'hr', 'pr', 'ip', 'eu', 'un',
      'us', 'uk', 'ie', 'oecd', 'wpp', 'who', 'imf', 'iso', 'iso3', 'mnc', 'ict', 'whv', 'dnv',
      'lgr', 'nda', 'llp', 'llc', 'ag', 'gmbh', 'plc', 'inc', 'iq', 'sim', 'nd', 'bl',
      'usd', 'eur', 'gbp', 'jpy', 'rub', 'chf', 'cad', 'aud', 'cny', 'rmb', 'inr', 'pln', 'krw',
      'brl', 'mxn', 'try', 'ngn', 'sgd', 'hkd', 'nzd', 'sek', 'nok', 'aed', 'zar', 'kzt', 'ron',
      'bgn', 'huf', 'clp', 'myr', 'afn', 'bdt', 'irr', 'khr', 'amd', 'cn', 'rp', 'wrld',
      'aaa', 'aa', 'bbb', 'bb', 'ccc', 'a1', 'a2', 'b1', 'b2', 'c1', 'c2', 'q1', 'q2', 'q3', 'q4',
      'l1', 'l2', 'l3', 'l4', 'l5', 't1', 't2', 't3', 't4', 'core', 'modern', 'main', 'fork',
      'rskm', 'rskc', 'rsam', 'rsac', 'rbkm', 'rbkc', 'rbam', 'rbac',
      'gskm', 'gskc', 'gsam', 'gsac', 'gbkm', 'gbkc', 'gbam', 'gbac',
    ]);
    const urlRe = /(?:https?:\/\/\S+|[a-zA-Z0-9.-]+\.(?:org|com|de|gov|net|io|uk|eu|ru)\b\S*|--[a-z0-9-]+)/g;
    const tokenRe = /[A-Za-z][A-Za-z0-9]*/g;

    const isAllowedToken = (tok) => {
      if (tok.length < 2) return true;
      const low = tok.toLowerCase();
      if (ALLOWED_TOKENS.has(low)) return true;
      // Alphanumeric index/bond market tickers (e.g. US500, US10Y, DE10Y) — NOT raw 3-letter ISO3 country codes (V32-L10N-20)
      if (/^[A-Z]{2,8}[0-9]{1,3}[A-Z]?$/.test(tok)) return true;
      // Version strings (v3, v2232) or multiplier/tick codes (x1, x2, t12, P50, BS25)
      if (/^(?:v\d+|x\d+|t\d+|P\d+|BS\d+|Rp\d+)$/.test(tok)) return true;
      return false;
    };

    const collectLeaks = (raw, source) => {
      let cleaned = String(raw || '').replace(urlRe, ' ');
      // Allow official exchange index ticker suffixes inside Cyrillic instrument names, e.g. "(BIST)", "(FTSE)", "(MOEX)"
      if (/[А-Яа-яЁё]/.test(cleaned)) {
        cleaned = cleaned.replace(/\([A-Z]{2,8}[0-9]{0,4}\)/g, ' ');
      }
      const found = [];
      for (const tok of cleaned.match(tokenRe) || []) {
        if (!isAllowedToken(tok)) {
          found.push(tok);
        }
      }
      if (found.length > 0) {
        const uniq = Array.from(new Set(found)).slice(0, 5);
        return `${source}: [${uniq.join(', ')}] in "${String(raw || '').trim().slice(0, 64)}"`;
      }
      return null;
    };

    const tokenLeaks = [];
    for (const root of containers) {
      // 1. Visible text nodes via TreeWalker
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
      let node;
      while ((node = walker.nextNode())) {
        const parent = node.parentElement;
        if (!parent) continue;
        if (parent.closest('script, style, code, pre, datalist, .mkt-ticker, [data-ticker="1"], [data-currency="1"], #set-lang, #studio-name-preview-ru, .hidden, dialog:not([open]), [aria-hidden="true"]')) continue;
        const st = getComputedStyle(parent);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        const txt = (node.nodeValue || '').trim();
        if (!txt) continue;
        const hit = collectLeaks(txt, `text(${parent.id || parent.tagName.toLowerCase()})`);
        if (hit) tokenLeaks.push(hit);
      }

      // 2. SVG <text> & <tspan> nodes
      for (const svgTxt of root.querySelectorAll('svg text, svg tspan')) {
        if (svgTxt.closest('.hidden, dialog:not([open])')) continue;
        const st = getComputedStyle(svgTxt);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        const txt = (svgTxt.textContent || '').trim();
        if (!txt) continue;
        const hit = collectLeaks(txt, `svg(${svgTxt.closest('svg')?.id || svgTxt.closest('svg')?.className?.baseVal || 'svg'})`);
        if (hit) tokenLeaks.push(hit);
      }

      // 3. aria-label, title, placeholder attributes on visible elements
      for (const el of root.querySelectorAll('[aria-label], [title], [placeholder]')) {
        if (el.closest('.hidden, dialog:not([open])')) continue;
        const st = getComputedStyle(el);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        for (const attr of ['aria-label', 'title', 'placeholder']) {
          const val = el.getAttribute(attr);
          if (!val) continue;
          const hit = collectLeaks(val, `${attr}(${el.id || el.tagName.toLowerCase()})`);
          if (hit) tokenLeaks.push(hit);
        }
      }
    }

    return {
      htmlLang,
      phraseLeaks,
      tokenLeaks: Array.from(new Set(tokenLeaks)).slice(0, 20),
    };
  }, ENGLISH_LEAK_PHRASES_IN_RU);

  expect(report.htmlLang, `${label}: <html lang> must be "ru" in RU mode`).toBe('ru');
  expect(report.phraseLeaks, `${label}: English phrases detected in RU view`).toEqual([]);
  expect(report.tokenLeaks, `${label}: non-allowlisted Latin tokens detected in RU DOM/SVG/attributes`).toEqual([]);
}

export async function assertNoRawSnakeCase(page, label) {
  const hits = await page.evaluate(() => {
    const bad = [];
    const snakeRe = /\b(?:modern:[a-z]+:[a-z0-9_]+|[a-z]{2,}_[a-z]{2,}(?:_[a-z0-9]+)*)\b/g;
    const allow = new Set(['given_first', 'family_first', 'retain_own', 'okabe_ito', 'high_contrast']);
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    let node;
    while ((node = walker.nextNode())) {
      const parent = node.parentElement;
      if (!parent) continue;
      if (parent.closest('script, style, textarea, code, pre, datalist, option, .hidden, #studio-pool-badge, dialog:not([open])')) {
        continue;
      }
      const st = getComputedStyle(parent);
      if (st.display === 'none' || st.visibility === 'hidden') continue;
      const txt = (node.nodeValue || '').trim();
      if (!txt) continue;
      const matches = txt.match(snakeRe);
      if (matches) {
        for (const m of matches) {
          if (!allow.has(m)) bad.push(`${m} (in "${txt.slice(0, 48)}")`);
        }
      }
    }
    return bad.slice(0, 10);
  });
  expect(hits, `${label}: raw snake_case identifiers in visible UI`).toEqual([]);
}

export async function assertNoOverlapOrClip(page, label) {
  const report = await page.evaluate(() => {
    const overflowX = document.documentElement.scrollWidth - window.innerWidth;
    const checkPairs = (selector) => {
      const els = Array.from(document.querySelectorAll(selector)).filter((el) => {
        const st = getComputedStyle(el);
        const r = el.getBoundingClientRect();
        return st.display !== 'none' && st.visibility !== 'hidden' && r.width > 1 && r.height > 1;
      });
      const overlaps = [];
      for (let i = 0; i < els.length; i++) {
        const a = els[i].getBoundingClientRect();
        for (let j = i + 1; j < els.length; j++) {
          const b = els[j].getBoundingClientRect();
          const ix = Math.min(a.right, b.right) - Math.max(a.left, b.left);
          const iy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
          if (ix > 2 && iy > 2) {
            overlaps.push(`${els[i].id || els[i].textContent?.trim().slice(0, 16)} <> ${els[j].id || els[j].textContent?.trim().slice(0, 16)} (${Math.round(ix)}x${Math.round(iy)})`);
          }
        }
      }
      return overlaps;
    };
    const spark = document.getElementById('svg-chart-wrap');
    const sparkH = spark ? spark.getBoundingClientRect().height : 0;
    return {
      overflowX,
      topbarOverlaps: checkPairs('.topbar button'),
      tabOverlaps: checkPairs('#primary-tablist .center-tab'),
      sparkH,
    };
  });
  expect(report.overflowX, `${label}: horizontal overflow ${report.overflowX}px`).toBeLessThanOrEqual(2);
  expect(report.topbarOverlaps, `${label}: topbar overlaps`).toEqual([]);
  expect(report.tabOverlaps, `${label}: tab overlaps`).toEqual([]);
  expect(report.sparkH, `${label}: left-rail sparkline should stay compact`).toBeLessThanOrEqual(185);
}

export async function assertSingleVersionIndicator(page, label) {
  const report = await page.evaluate(() => {
    const verRe = /\bv\d+\.\d+\.\d+\b/g;
    const footerVer = (document.getElementById('footer-version')?.textContent || '').trim();
    const titlebar = (document.getElementById('desktop-titlebar')?.innerText || '').match(verRe) || [];
    const topbar = (document.querySelector('header.topbar')?.innerText || '').match(verRe) || [];
    const leftPane = (document.querySelector('aside.pane-left')?.innerText || '').match(verRe) || [];
    return { footerVer, titlebar, topbar, leftPane };
  });
  expect(report.footerVer, `${label}: #footer-version must show Birthseed vX.Y.Z`).toMatch(/^Birthseed v\d+\.\d+\.\d+$/);
  expect(report.titlebar, `${label}: desktop titlebar must have zero version badge`).toEqual([]);
  expect(report.topbar, `${label}: topbar must have zero version badge`).toEqual([]);
  expect(report.leftPane, `${label}: left sidebar must have zero version badge`).toEqual([]);
}

export async function assertNoTofuGlyphs(page, label) {
  const bodyText = await page.evaluate(() => document.body.innerText || '');
  const found = FORBIDDEN_TOFU_CHARS.filter((ch) => bodyText.includes(ch));
  expect(found, `${label}: Linux zero-coverage currency glyph or tofu found`).toEqual([]);
}

/**
 * UP-21 / AUD-20: Detects clipped horizontal text overflow and accidental mid-word/letter-by-letter
 * vertical wrapping on buttons, pills, tabs, badges, and modal headings (critical in Russian locale).
 */
export async function assertNoTextOverflowOrMidWordBreak(page, label) {
  const issues = await page.evaluate(() => {
    const bad = [];
    const selectors = [
      'header.topbar button',
      '#primary-tablist .center-tab',
      '.sub-nav .sub-pill',
      '.sub-nav-inline .filter-pill',
      '.focus-pill',
      'aside .pill',
      'dialog[open] .modal-head strong',
      'dialog[open] .settings-tab',
      'dialog[open] .cmd-btn',
    ];
    const seen = new Set();
    for (const sel of selectors) {
      for (const el of document.querySelectorAll(sel)) {
        if (seen.has(el)) continue;
        seen.add(el);
        if (el.closest('.hidden, dialog:not([open])')) continue;
        const st = getComputedStyle(el);
        if (st.display === 'none' || st.visibility === 'hidden') continue;
        const rect = el.getBoundingClientRect();
        if (rect.width < 1 || rect.height < 1) continue;
        const txt = (el.innerText || '').trim();
        if (!txt) continue;

        // 1. Mid-word break-all check
        if (st.wordBreak === 'break-all') {
          bad.push(`word-break:break-all on ${el.id || sel} ("${txt.slice(0, 32)}")`);
        }
        // 2. Horizontal text clip on non-ellipsized, non-scrollable controls
        const allowsClip = st.textOverflow === 'ellipsis' || st.overflowX === 'auto' || st.overflowX === 'scroll';
        if (!allowsClip && el.scrollWidth > el.clientWidth + 3) {
          bad.push(`overflowX(${el.scrollWidth}>${el.clientWidth}) on ${el.id || sel} ("${txt.slice(0, 32)}")`);
        }
        // 3. Letter-by-letter vertical squeeze (narrow box < 38px with tall multi-line text > 48px)
        if (rect.width < 38 && rect.height > 48 && txt.length >= 4) {
          bad.push(`vertical-squeeze(${Math.round(rect.width)}x${Math.round(rect.height)}) on ${el.id || sel} ("${txt.slice(0, 24)}")`);
        }
      }
    }
    return bad.slice(0, 15);
  });
  expect(issues, `${label}: text overflow or mid-word break violations`).toEqual([]);
}

/**
 * UP-10 / UP-70: Verifies #dlg-settings maintains fixed 780x620 geometry (clamped to viewport)
 * with zero layout shift (bounding-box delta <= 1px, CLS <= 0.01) across every visible settings tab.
 */
export async function assertSettingsModalZeroTabJump(page, label) {
  const dlg = page.locator('#dlg-settings');
  await expect(dlg).toBeVisible({ timeout: 5_000 });
  const visibleTabs = [];
  for (const tab of ['appearance', 'money', 'gameplay', 'tools']) {
    const btn = page.locator(`[data-settings-tab="${tab}"]`);
    if (await btn.isVisible()) visibleTabs.push(tab);
  }
  expect(visibleTabs.length, `${label}: expected >= 4 visible Settings tabs`).toBeGreaterThanOrEqual(4);

  const boxes = [];
  for (const tab of visibleTabs) {
    await page.locator(`[data-settings-tab="${tab}"]`).click();
    await page.waitForTimeout(50);
    await assertNoDoubleScrollbars(page, `${label} Settings/${tab}`);
    const box = await dlg.boundingBox();
    expect(box, `${label}: #dlg-settings must have boundingBox on tab ${tab}`).not.toBeNull();
    boxes.push({ tab, ...box });
  }

  const vp = page.viewportSize() || { width: 1280, height: 800 };
  const expectedW = Math.min(780, vp.width * 0.94);
  const expectedH = Math.min(620, vp.height * 0.84);
  const base = boxes[0];
  expect(Math.abs(base.width - expectedW), `${label}: Settings width ${base.width} vs expected ${expectedW}`).toBeLessThanOrEqual(4);
  expect(Math.abs(base.height - expectedH), `${label}: Settings height ${base.height} vs expected ${expectedH}`).toBeLessThanOrEqual(4);

  let maxShiftFraction = 0;
  for (const b of boxes.slice(1)) {
    const dx = Math.abs(b.x - base.x);
    const dy = Math.abs(b.y - base.y);
    const dw = Math.abs(b.width - base.width);
    const dh = Math.abs(b.height - base.height);
    expect(dw, `${label}: Settings width jumped on tab ${b.tab} (${b.width} vs ${base.width})`).toBeLessThanOrEqual(1);
    expect(dh, `${label}: Settings height jumped on tab ${b.tab} (${b.height} vs ${base.height})`).toBeLessThanOrEqual(1);
    expect(dx, `${label}: Settings X jumped on tab ${b.tab}`).toBeLessThanOrEqual(1);
    expect(dy, `${label}: Settings Y jumped on tab ${b.tab}`).toBeLessThanOrEqual(1);
    const dist = Math.max(dx, dy, dw, dh);
    const cls = (b.width * b.height) / (vp.width * vp.height) * (dist / Math.max(vp.width, vp.height));
    if (cls > maxShiftFraction) maxShiftFraction = cls;
  }
  expect(maxShiftFraction, `${label}: Settings tab-switch CLS must be <= 0.01`).toBeLessThanOrEqual(0.01);
}
