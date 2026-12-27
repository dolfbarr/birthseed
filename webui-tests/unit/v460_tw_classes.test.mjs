import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  cx,
  TW,
  btnClass,
  pillClass,
  chronRowClass,
  barFillClass,
  toastChipClass,
  notifItemClass,
  calloutClass,
  modalSizeClass,
} from '../../internal/webui/assets/js/tw_classes.js';
import * as uiKit from '../../internal/webui/assets/js/ui_kit.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');
const themeCssPath = path.join(repoRoot, 'design/tailwind.theme.css');

const ARBITRARY_BRACKET_RE = /\[[^\]]+\]/;

test('v460 tw_classes: cx composes truthy class tokens deterministically', () => {
  assert.equal(cx(), '');
  assert.equal(cx(false, null, undefined, '', '   '), '');
  assert.equal(cx('card', ' bg-surface ', false, null, undefined, 'p-4'), 'card bg-surface p-4');
  assert.equal(cx('a', 'b', 'c'), 'a b c');
});

test('v460 tw_classes: ui_kit re-exports tw_classes leaf primitives', () => {
  assert.equal(uiKit.cx, cx);
  assert.equal(uiKit.TW, TW);
  assert.equal(uiKit.btnClass, btnClass);
  assert.equal(uiKit.pillClass, pillClass);
  assert.equal(uiKit.chronRowClass, chronRowClass);
  assert.equal(uiKit.barFillClass, barFillClass);
  assert.equal(uiKit.toastChipClass, toastChipClass);
  assert.equal(uiKit.notifItemClass, notifItemClass);
  assert.equal(uiKit.calloutClass, calloutClass);
  assert.equal(uiKit.modalSizeClass, modalSizeClass);
});

test('v460 tw_classes: TW map has comprehensive entries, semantic markers first, and zero arbitrary brackets', () => {
  const keys = Object.keys(TW);
  assert.ok(keys.length >= 200, `expected >= 200 TW entries, got ${keys.length}`);

  const expectedLeadingMarkers = [
    ['topbar', 'topbar'],
    ['workstation', 'workstation'],
    ['pane', 'pane'],
    ['card', 'card'],
    ['sideCard', 'side-card'],
    ['subCard', 'sub-card'],
    ['kpiBox', 'kpi-box'],
    ['kpiVal', 'kpi-val'],
    ['kpiValText', 'kpi-val-text'],
    ['kvRow', 'kv-row'],
    ['btnSeg', 'btn-seg'],
    ['segBtn', 'seg-btn'],
    ['subPill', 'sub-pill'],
    ['filterPill', 'filter-pill'],
    ['bottombar', 'bottombar'],
    ['modalDialog', 'modal-dialog'],
    ['modalHead', 'modal-head'],
    ['modalBody', 'modal-body'],
    ['modalFoot', 'modal-foot'],
    ['bookArticle', 'book-article'],
    ['worldAtlasGrid', 'world-atlas-grid'],
    ['vizSvgMap', 'viz-svg-map'],
    ['ftreeWrap', 'ftree-wrap'],
    ['launchScenarioList', 'launch-scenario-list'],
    ['tutorialOverlay', 'tutorial-overlay'],
    ['trophyGrid', 'trophy-grid'],
    ['typologyLayout', 'typology-layout'],
    ['rhythm40Strip', 'rhythm-40-strip'],
    ['mainMenuOverlay', 'main-menu-overlay'],
    ['saveCard', 'save-card'],
    ['notifDrawer', 'notif-drawer'],
  ];

  for (const [key, marker] of expectedLeadingMarkers) {
    assert.equal(typeof TW[key], 'string', `TW.${key} must be a string`);
    assert.equal(TW[key].split(/\s+/)[0], marker, `TW.${key} must begin with marker "${marker}"`);
  }

  for (const [key, val] of Object.entries(TW)) {
    assert.equal(typeof val, 'string');
    assert.ok(val.trim().length > 0, `TW.${key} must be non-empty`);
    assert.ok(!ARBITRARY_BRACKET_RE.test(val), `TW.${key} must not contain arbitrary brackets: ${val}`);
  }
});

test('v460 tw_classes: btnClass covers all variants and modifier flags with zero brackets', () => {
  const def = btnClass();
  assert.match(def, /^cmd-btn\b/);
  assert.match(def, /\bbg-surface\b/);
  assert.ok(!ARBITRARY_BRACKET_RE.test(def));

  const variants = [
    ['secondary', 'bg-surface'],
    ['primary', 'cmd-primary'],
    ['ghost', 'cmd-ghost'],
    ['danger', 'cmd-danger'],
    ['icon', 'icon-only'],
    ['save-cta', 'cmd-save-cta'],
  ];
  for (const [variant, expectedToken] of variants) {
    const out = btnClass({ variant });
    assert.match(out, /^cmd-btn\b/);
    assert.ok(out.includes(expectedToken), `btnClass({ variant: '${variant}' }) missing ${expectedToken}`);
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }

  const full = btnClass({
    variant: 'primary',
    compact: true,
    card: true,
    locked: true,
    activeToggle: true,
    loading: true,
    extra: 'custom-hook',
  });
  for (const tok of ['cmd-btn', 'cmd-primary', 'cmd-compact', 'cmd-locked', 'active-toggle', 'is-loading', 'custom-hook']) {
    assert.ok(full.includes(tok), `full btnClass missing ${tok}`);
  }
  assert.ok(!ARBITRARY_BRACKET_RE.test(full));
});

test('v460 tw_classes: pillClass covers all tones, kind, trunc, wrap, and extra', () => {
  const def = pillClass();
  assert.match(def, /^pill\b/);
  assert.match(def, /\bbg-surface-2\b/);

  const tones = [
    ['', 'bg-surface-2'],
    ['neutral', 'bg-surface-2'],
    ['pos', 'bg-positive-bg'],
    ['neg', 'bg-negative-bg'],
    ['warn', 'bg-warning-bg'],
    ['accent', 'pill-accent'],
    ['crit', 'pill-crit'],
    ['subtle', 'pill-subtle'],
  ];
  for (const [tone, expectedToken] of tones) {
    const out = pillClass({ tone });
    assert.ok(out.includes(expectedToken), `pillClass({ tone: '${tone}' }) missing ${expectedToken}`);
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }

  const badgeOut = pillClass({ kind: 'badge', tone: 'pos', trunc: true, wrap: true, extra: 'legal-pill' });
  assert.match(badgeOut, /^badge\b/);
  for (const tok of ['pos', 'pill-trunc', 'pill-wrap', 'legal-pill']) {
    assert.ok(badgeOut.includes(tok), `badge pillClass missing ${tok}`);
  }
  assert.ok(!ARBITRARY_BRACKET_RE.test(badgeOut));
});

test('v460 tw_classes: chronRowClass covers all 12 Sentiment x Importance cells + note flag', () => {
  const def = chronRowClass();
  assert.match(def, /^chron-row\b/);
  assert.ok(def.includes('chron-sent-neutral'));
  assert.ok(def.includes('chron-imp-routine'));

  const sentiments = ['positive', 'negative', 'warning', 'neutral'];
  const importances = ['routine', 'notable', 'milestone'];
  const expectedRailWidth = { routine: 'border-l-2', notable: 'border-l-3', milestone: 'border-l-4' };
  const expectedMilestoneBg = {
    positive: 'bg-positive-bg',
    negative: 'bg-negative-bg',
    warning: 'bg-warning-bg',
    neutral: 'bg-selected-bg',
  };
  const expectedMilestoneBorder = {
    positive: 'border-positive-border',
    negative: 'border-negative-border',
    warning: 'border-warning-border',
    neutral: 'border-accent',
  };

  let cellCount = 0;
  for (const sent of sentiments) {
    for (const imp of importances) {
      cellCount += 1;
      const out = chronRowClass(sent, imp);
      assert.match(out, /^chron-row\b/);
      assert.ok(out.includes(`chron-sent-${sent}`), `missing chron-sent-${sent}`);
      assert.ok(out.includes(`chron-imp-${imp}`), `missing chron-imp-${imp}`);
      assert.ok(out.includes(expectedRailWidth[imp]), `missing ${expectedRailWidth[imp]} for ${sent}.${imp}`);
      if (imp === 'milestone') {
        assert.ok(out.includes(expectedMilestoneBg[sent]), `missing ${expectedMilestoneBg[sent]} for ${sent}.milestone`);
        assert.ok(out.includes(expectedMilestoneBorder[sent]), `missing ${expectedMilestoneBorder[sent]} for ${sent}.milestone`);
      } else {
        assert.ok(out.includes('bg-surface'), `non-milestone ${sent}.${imp} must use bg-surface`);
      }
      assert.ok(!ARBITRARY_BRACKET_RE.test(out), `arbitrary bracket found in ${sent}.${imp}: ${out}`);
    }
  }
  assert.equal(cellCount, 12);

  const noteOut = chronRowClass('neutral', 'notable', { isNote: true, extra: 'extra-chron' });
  assert.ok(noteOut.includes('chron-row-note'));
  assert.ok(noteOut.includes('extra-chron'));
});

test('v460 tw_classes: barFillClass, toastChipClass, notifItemClass, calloutClass, modalSizeClass cover all variants', () => {
  // barFillClass
  assert.ok(barFillClass().includes('bg-accent'));
  for (const [tone, bg] of [
    ['healthy', 'bg-positive'],
    ['secondary', 'bg-stress-calm'],
    ['caution', 'bg-stress-warn'],
    ['critical', 'bg-stress-crit'],
    ['accent', 'bg-accent'],
  ]) {
    const out = barFillClass(tone, 'w-full');
    assert.match(out, /^bar-fill\b/);
    assert.ok(out.includes(tone));
    assert.ok(out.includes(bg));
    assert.ok(out.includes('w-full'));
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }

  // toastChipClass
  assert.ok(toastChipClass().includes('border-l-accent'));
  assert.ok(toastChipClass('error', 'x-toast').includes('toast-err'));
  assert.ok(toastChipClass('error').includes('border-l-negative'));
  assert.ok(toastChipClass('milestone').includes('toast-milestone'));
  assert.ok(toastChipClass('milestone').includes('border-l-positive'));

  // notifItemClass
  assert.ok(notifItemClass().includes('notif-item'));
  for (const [sev, expected] of [
    ['info', 'bg-surface-2'],
    ['error', 'sev-error'],
    ['warning', 'sev-warning'],
    ['milestone', 'sev-milestone'],
    ['opportunity', 'sev-opportunity'],
  ]) {
    const out = notifItemClass({ severity: sev, unread: true, extra: 'n-extra' });
    assert.match(out, /^notif-item\b/);
    assert.ok(out.includes(expected), `notifItemClass(${sev}) missing ${expected}`);
    assert.ok(out.includes('unread'));
    assert.ok(out.includes('border-accent-border-unread'));
    assert.ok(out.includes('n-extra'));
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }

  // calloutClass
  assert.ok(calloutClass().includes('bg-surface-2'));
  for (const [tone, expected] of [
    ['neutral', 'bg-surface-2'],
    ['positive', 'bg-positive-bg'],
    ['negative', 'bg-negative-bg'],
    ['warning', 'bg-warning-bg'],
    ['accent', 'bg-selected-bg'],
  ]) {
    const out = calloutClass(tone, 'c-extra');
    assert.ok(out.includes(expected));
    assert.ok(out.includes('c-extra'));
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }

  // modalSizeClass
  assert.ok(modalSizeClass().includes('w-(--modal-w-standard)'));
  for (const [preset, expected] of [
    ['standard', 'w-(--modal-w-standard)'],
    ['narrow', 'modal-narrow'],
    ['settings', 'settings-dialog'],
    ['vitals', 'vitals-dialog'],
    ['actions', 'actions-dialog'],
    ['saveload', 'saveload-dialog'],
    ['launch', 'launch-dialog'],
    ['death', 'death-dialog'],
    ['interrupt', 'interrupt-dialog'],
  ]) {
    const out = modalSizeClass(preset, 'm-extra');
    assert.match(out, /^modal-dialog\b/);
    assert.ok(out.includes(expected), `modalSizeClass(${preset}) missing ${expected}`);
    assert.ok(out.includes('m-extra'));
    assert.ok(!ARBITRARY_BRACKET_RE.test(out));
  }
});

test('v460 tw_classes: every (--token) referenced across TW and builders is declared in design/tailwind.theme.css', () => {
  const themeCss = fs.readFileSync(themeCssPath, 'utf8');
  const declared = new Set();
  for (const m of themeCss.matchAll(/(--[a-zA-Z0-9_-]+)\s*:/g)) {
    declared.add(m[1]);
  }

  const allSamples = [
    ...Object.values(TW),
    btnClass({ variant: 'secondary', compact: true, card: true, locked: true, activeToggle: true, loading: true }),
    btnClass({ variant: 'primary' }),
    btnClass({ variant: 'ghost' }),
    btnClass({ variant: 'danger' }),
    btnClass({ variant: 'icon' }),
    btnClass({ variant: 'save-cta' }),
    ...(['standard', 'narrow', 'settings', 'vitals', 'actions', 'saveload', 'launch', 'death', 'interrupt'].map((p) => modalSizeClass(p))),
  ];

  const missing = [];
  for (const sample of allSamples) {
    for (const m of sample.matchAll(/\((?:[a-z]+:)?(--[a-zA-Z0-9_-]+)\)/g)) {
      if (!declared.has(m[1])) {
        missing.push(`${m[1]} in "${sample}"`);
      }
    }
  }
  assert.deepEqual(missing, [], `Unregistered CSS variable tokens referenced in tw_classes.ts:\n${missing.join('\n')}`);
});
