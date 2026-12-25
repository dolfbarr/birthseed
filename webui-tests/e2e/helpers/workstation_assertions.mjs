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
  await page.locator('#btn-main-menu').click();
  await expect(page.locator('#main-menu-overlay')).toBeVisible({ timeout: 5_000 });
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
  const visible = await page.evaluate(() => {
    const parts = [];
    const header = document.querySelector('header.topbar');
    const main = document.querySelector('main.workstation');
    const footer = document.querySelector('footer.bottombar');
    if (header) parts.push(header.innerText);
    if (main) parts.push(main.innerText);
    if (footer) parts.push(footer.innerText);
    document.querySelectorAll('dialog[open]').forEach((d) => parts.push(d.innerText));
    return parts.join('\n');
  });
  const leaks = ENGLISH_LEAK_PHRASES_IN_RU.filter((phrase) => visible.includes(phrase));
  expect(leaks, `${label}: English leaks detected in RU view`).toEqual([]);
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
    const verRe = /\bv2\.\d+\.\d+\b/g;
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
