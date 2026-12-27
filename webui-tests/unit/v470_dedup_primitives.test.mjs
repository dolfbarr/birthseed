/**
 * Zero-dependency unit tests for Wave 4.7-C WebUI canonical primitives and deduplicated helpers:
 *   - ui_kit.ts: kpiStrip, kvRow, dataTable, modalFooter, kpi(labelTipHtml), lookupAvailability
 *   - format.ts: inputVal, checkboxChecked, dialogEl
 *   - actions/hydration.ts: buildPropertyQuoteParams, normalizeCountryList
 *   - actions/commands.ts: applySessionPrefsToState
 *   - render_viz.ts: resolveTimelineRoot
 */
import test from 'node:test';
import assert from 'node:assert/strict';

import {
  kpi,
  kpiStrip,
  kvRow,
  dataTable,
  modalFooter,
  lookupAvailability,
} from '../../internal/webui/assets/js/ui_kit.js';
import {
  inputVal,
  checkboxChecked,
  dialogEl,
} from '../../internal/webui/assets/js/format.js';
import {
  buildPropertyQuoteParams,
  normalizeCountryList,
} from '../../internal/webui/assets/js/actions/hydration.js';
import {
  applySessionPrefsToState,
} from '../../internal/webui/assets/js/actions/commands.js';
import {
  resolveTimelineRoot,
} from '../../internal/webui/assets/js/render_viz.js';
import { state } from '../../internal/webui/assets/js/state.js';

test('ui_kit: kpiStrip renders 3-col default, 4-col variant, optional id/className, and filters empties', () => {
  const html3 = kpiStrip([kpi({ label: 'A', value: '1' }), '', kpi({ label: 'B', value: '2' })]);
  assert.match(html3, /^<div class="kpi-strip\b/);
  assert.ok(!html3.includes('kpi-strip-4'));
  assert.ok(html3.includes('kpi-box'));

  const html4 = kpiStrip(['<div class="kpi-box">x</div>'], { cols: 4, className: 'extra-cls', id: 'strip-1' });
  assert.match(html4, /class="[^"]*kpi-strip-4[^"]*extra-cls"/);
  assert.ok(html4.includes('id="strip-1"'));

  const empty = kpiStrip(null);
  assert.match(empty, /^<div class="kpi-strip\b[^>]*><\/div>$/);
});

test('ui_kit: kpi labelTipHtml appends tip inside .kpi-lbl and preserves exact output when omitted', () => {
  const plain = kpi({ label: 'Cash', value: '$100' });
  assert.ok(plain.includes('<div class="kpi-lbl">Cash</div>'));

  const tipped = kpi({ label: 'Cash', labelTipHtml: '<span class="tip">?</span>', value: '$100' });
  assert.ok(tipped.includes('<div class="kpi-lbl">Cash <span class="tip">?</span></div>'));
});

test('ui_kit: kvRow handles tones, num, bold, labelMuted, labelHtml, valueHtml, className, and escaping', () => {
  const basic = kvRow({ label: 'Tax <Rate>', value: '24%', num: true, bold: true, tone: 'pos' });
  assert.ok(basic.includes('Tax &lt;Rate&gt;'));
  assert.ok(basic.includes('class="num'));
  assert.ok(basic.includes('bold'));
  assert.ok(basic.includes('pos'));

  const mutedNeg = kvRow({ label: 'Debt', value: '-$500', labelMuted: true, tone: 'neg' });
  assert.ok(mutedNeg.includes('<span class="muted'));
  assert.ok(mutedNeg.includes('neg'));

  const warnRow = kvRow({ label: 'Risk', value: 'High', tone: 'warn', className: 'divider-top' });
  assert.ok(warnRow.includes('warn'));
  assert.ok(warnRow.includes('divider-top'));

  const mutedVal = kvRow({ label: 'Note', value: 'None', tone: 'muted' });
  assert.ok(mutedVal.includes('class="muted'));

  const customHtml = kvRow({
    labelHtml: '<strong>Total</strong>',
    valueHtml: '<span class="pill">OK</span>',
  });
  assert.ok(customHtml.includes('<strong>Total</strong><span class="pill">OK</span>'));
});

test('ui_kit: dataTable renders headers, rows, empty fallback, tableClass variants, wrapClass, and id', () => {
  const tbl = dataTable({
    columns: [
      { label: 'Asset' },
      { label: 'Value', num: true, className: 'w-col' },
    ],
    rowsHtml: '<tr><td>Cash</td><td class="num">$10</td></tr>',
    tableClass: 'mkt-table',
    wrapClass: 'extra-wrap',
    id: 'tbl-assets',
  });
  assert.ok(tbl.includes('data-table-wrap'));
  assert.ok(tbl.includes('extra-wrap'));
  assert.ok(tbl.includes('data-table'));
  assert.ok(tbl.includes('mkt-table'));
  assert.ok(tbl.includes('id="tbl-assets"'));
  assert.ok(tbl.includes('<th>Asset</th>'));
  assert.match(tbl, /<th class="[^"]*num[^"]*w-col">Value<\/th>/);

  const customTbl = dataTable({
    columns: [{ label: 'Col' }],
    rowsHtml: '<tr><td>1</td></tr>',
    tableClass: 'data-table custom-only',
  });
  assert.ok(customTbl.includes('class="data-table custom-only"'));

  const empty = dataTable({
    columns: [{ label: 'Col' }],
    rowsHtml: '',
    emptyHtml: '<div class="empty">None</div>',
  });
  assert.equal(empty, '<div class="empty">None</div>');

  const noCols = dataTable({ columns: null, rowsHtml: '<tr></tr>' });
  assert.ok(noCols.includes('<thead><tr></tr></thead>'));
});

test('ui_kit: modalFooter supports inline, split, divider=false, modal-foot, and className', () => {
  const def = modalFooter('<button>A</button>', '<button>B</button>');
  assert.ok(def.includes('modal-footer-inline'));
  assert.ok(def.includes('divider-top'));
  assert.ok(def.includes('<button>A</button><button>B</button>'));

  const split = modalFooter('<span>L</span>', '<span>R</span>', { split: true, divider: false, className: 'extra' });
  assert.ok(split.includes('modal-footer-split'));
  assert.ok(!split.includes('divider-top'));
  assert.ok(split.includes('extra'));

  const foot = modalFooter('<button>Close</button>', '', { inline: false });
  assert.ok(foot.includes('modal-foot'));
  assert.ok(!foot.includes('modal-footer-inline'));
});

test('ui_kit: lookupAvailability resolves Map, Array, {items}, Record, and guards null/empty inputs', () => {
  const map = new Map([['buy_house', { allowed: true, reason: '' }]]);
  assert.deepEqual(lookupAvailability('buy_house', map), { allowed: true, reason: '' });
  assert.equal(lookupAvailability('missing', map), null);
  assert.equal(lookupAvailability('buy_house', null), null);
  assert.equal(lookupAvailability('', map), null);
  assert.deepEqual(lookupAvailability('rent', [{ cmd_type: 'rent', allowed: true }]), { cmd_type: 'rent', allowed: true });
  assert.deepEqual(lookupAvailability('work', { items: [{ id: 'work', allowed: false }] }), { id: 'work', allowed: false });
  assert.deepEqual(lookupAvailability('study', { study: { allowed: true } }), { allowed: true });
});

test('format.ts: inputVal, checkboxChecked, and dialogEl read DOM elements safely', () => {
  const prevDoc = globalThis.document;
  const elems = new Map([
    ['inp-a', { value: 'hello' }],
    ['chk-on', { checked: true }],
    ['chk-off', { checked: false }],
    ['dlg-1', { tagName: 'DIALOG', open: false }],
  ]);
  globalThis.document = {
    getElementById: (id) => elems.get(id) || null,
  };
  try {
    assert.equal(inputVal('inp-a'), 'hello');
    assert.equal(inputVal('missing-inp'), '');
    assert.equal(checkboxChecked('chk-on'), true);
    assert.equal(checkboxChecked('chk-off'), false);
    assert.equal(checkboxChecked('missing-chk'), false);
    assert.equal(checkboxChecked('missing-chk', true), true);
    assert.equal(dialogEl('dlg-1')?.tagName, 'DIALOG');
    assert.equal(dialogEl('missing-dlg'), null);
  } finally {
    globalThis.document = prevDoc;
  }
});

test('actions/hydration.ts: buildPropertyQuoteParams and normalizeCountryList produce canonical outputs', () => {
  const params = buildPropertyQuoteParams({
    cityId: '42',
    cityDefId: 'de_berlin',
    propClass: 'commercial',
    propTier: 'office_small',
    rateType: 'variable',
    termMonths: 240,
    useMode: 'rental',
    jointSpouse: true,
    distressed: true,
  }, 'ru');
  assert.deepEqual(params, {
    lang: 'ru',
    city_id: '42',
    city_def_id: 'de_berlin',
    property_class: 'commercial',
    property_tier: 'office_small',
    rate_type: 'variable',
    term_months: 240,
    use_mode: 'rental',
    joint_with_spouse: true,
    distressed: true,
  });

  const defaults = buildPropertyQuoteParams(null, 'en');
  assert.equal(defaults.lang, 'en');
  assert.equal(defaults.property_class, 'residential');
  assert.equal(defaults.property_tier, 'apartment_1br');
  assert.equal(defaults.rate_type, 'fixed');
  assert.equal(defaults.term_months, 360);
  assert.equal(defaults.use_mode, 'primary');
  assert.equal(defaults.joint_with_spouse, false);
  assert.equal(defaults.distressed, false);

  assert.deepEqual(normalizeCountryList([{ iso3: 'USA' }], []), [{ iso3: 'USA' }]);
  assert.deepEqual(normalizeCountryList({ items: [{ iso3: 'JPN' }] }, []), [{ iso3: 'JPN' }]);
  assert.deepEqual(normalizeCountryList(null, [{ iso3: 'GBR' }]), [{ iso3: 'GBR' }]);
  assert.deepEqual(normalizeCountryList(null, null), []);
});

test('actions/commands.ts: applySessionPrefsToState updates language, price basis, and Electron setLang IPC', () => {
  const prevWin = globalThis.window;
  const prevDoc = globalThis.document;
  const snapLang = state.lang;
  const snapBasis = state.displayPriceBasis;
  const snapCcy = state.displayCurrency;
  const snapSpeed = state.playSpeed;
  const setLangCalls = [];
  globalThis.window = {
    birthseedDesktop: {
      setLang: (l) => setLangCalls.push(l),
    },
  };
  globalThis.document = {
    documentElement: { lang: '', style: { setProperty() {} } },
    getElementById: () => null,
  };
  try {
    applySessionPrefsToState({
      lang: 'ru',
      display_currency: 'USD',
      display_price_basis: 'ppp_2026',
      units: 'imperial',
      content_filter: 'classroom',
      leave_out_frightening_scenes: true,
      pause_and_reflect: true,
      hide_decision_cards_auto: false,
      break_reminder_minutes: 30,
      tutorial_completed: true,
      tutorial_hints_enabled: true,
      auto_invest_mode: 'pct',
      auto_invest_basis: 'surplus',
      auto_invest_pct: 15,
      auto_invest_reserve_months: 6,
      default_cadence: 'monthly',
      storyteller_preset: 'balanced',
      pronoun_policy: 'they',
      autopilot_preset: 'cautious',
      autopilot_milestones: { marriage_or_proposal: false },
      default_play_speed: 3,
      font_scale: 110,
    }, { isBootstrap: true });
    assert.equal(state.lang, 'ru');
    assert.equal(state.displayCurrency, 'USD');
    assert.equal(state.displayPriceBasis, 'ppp_2026');
    assert.equal(state.playSpeed, 3);
    assert.deepEqual(setLangCalls, ['ru']);

    // Invalid price basis on bootstrap falls back to 'nominal'
    applySessionPrefsToState({ display_price_basis: 'invalid_basis' }, { isBootstrap: true });
    assert.equal(state.displayPriceBasis, 'nominal');
  } finally {
    state.lang = snapLang;
    state.displayPriceBasis = snapBasis;
    state.displayCurrency = snapCcy;
    state.playSpeed = snapSpeed;
    globalThis.window = prevWin;
    globalThis.document = prevDoc;
  }
});

test('render_viz.ts: resolveTimelineRoot walks parent_id chains, guards cycles, and handles null inputs', () => {
  const byId = new Map([
    ['tl-root', { id: 'tl-root', parent_id: '' }],
    ['tl-mid', { id: 'tl-mid', parent_id: 'tl-root' }],
    ['tl-leaf', { id: 'tl-leaf', parent_id: 'tl-mid' }],
    ['cyc-a', { id: 'cyc-a', parent_id: 'cyc-b' }],
    ['cyc-b', { id: 'cyc-b', parent_id: 'cyc-a' }],
  ]);
  assert.equal(resolveTimelineRoot(null, byId), '');
  assert.equal(resolveTimelineRoot(byId.get('tl-leaf'), byId), 'tl-root');
  assert.equal(resolveTimelineRoot(byId.get('tl-root'), byId), 'tl-root');
  assert.equal(resolveTimelineRoot({ id: 'orphan', parent_id: 'missing' }, byId), 'orphan');
  assert.ok(['cyc-a', 'cyc-b'].includes(resolveTimelineRoot(byId.get('cyc-a'), byId)));
});
