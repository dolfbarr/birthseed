/**
 * Zero-dependency behavioral mutation-killing unit suite for pure-logic WebUI modules:
 *   - internal/webui/assets/js/format.js (lines 1-175, 974-1077)
 *   - internal/webui/assets/js/ui_kit.js (lines 1-437)
 *   - internal/webui/assets/js/i18n_ui.js (lines 924-1047)
 */
import test from 'node:test';
import assert from 'node:assert/strict';

import {
  sanitizeCurrencyDisplay,
  uuidKey,
  safeBigInt,
  safeDisplayBigInt,
  formatBigIntMinor,
  formatMoneyDiff,
  convertReserveDeltaToDisplay,
  formatReserveDeltaMinor,
  formatMoney,
  formatNominalMoney,
  deflateAmountToReal2026,
  playSpeedDelayMs,
  meter4,
  esc,
  formatAge,
  formatMonths,
  formatRuPlural,
  formatBlocks,
  formatYearsLabel,
  stripTUIBrackets,
  formatRPCError,
  mergeChronicleUnique,
  classifyTickDeltaPush,
  nextReconnectDelay,
  shouldIgnoreGlobalShortcut,
  renderSkeleton,
  setButtonLoading,
} from '../../internal/webui/assets/js/format.js';

import {
  resolveText,
  svgIcon,
  badge,
  button,
  dangerButton,
  lockedAction,
  gatedActionButton,
  segmentedControl,
  horizonBar,
  infoPopover,
  card,
  kpi,
  emptyState,
  modalShell,
  meterSegments,
  ensureModalDialog,
  setModalError,
  ensureModalErrorBanner,
  submitModalCommand,
  renderPreviewSummaryHTML,
} from '../../internal/webui/assets/js/ui_kit.js';

import {
  t,
  icon,
  humanizeEnum,
  formatCompactMoney,
  infoTip,
  explainTypologyCode,
  localizeCountryISO,
  localizeTimelineLabel,
} from '../../internal/webui/assets/js/i18n_ui.js';

import { state } from '../../internal/webui/assets/js/state.js';

function makeFakeElement(tag = 'div') {
  const attrs = new Map();
  const classes = new Set();
  const listeners = new Map();
  const el = {
    tagName: tag.toUpperCase(),
    id: '',
    className: '',
    innerHTML: '',
    textContent: '',
    disabled: false,
    open: true,
    dataset: {},
    children: [],
    firstChild: null,
    classList: {
      add(c) { classes.add(c); },
      remove(c) { classes.delete(c); },
      contains(c) { return classes.has(c); },
    },
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    removeAttribute(k) { attrs.delete(k); },
    addEventListener(ev, fn) {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    removeEventListener(ev, fn) {
      if (!listeners.has(ev)) return;
      listeners.set(ev, listeners.get(ev).filter((f) => f !== fn));
    },
    dispatch(ev, payload = {}) {
      for (const fn of listeners.get(ev) || []) fn(payload);
    },
    appendChild(child) {
      this.children.push(child);
      this.firstChild = this.children[0] || null;
      return child;
    },
    prepend(child) {
      this.children.unshift(child);
      this.firstChild = this.children[0] || null;
      return child;
    },
    insertBefore(child, ref) {
      const idx = this.children.indexOf(ref);
      if (idx >= 0) this.children.splice(idx, 0, child);
      else this.children.unshift(child);
      this.firstChild = this.children[0] || null;
      return child;
    },
    querySelector(sel) {
      if (sel === '.modal-inline-error') return this.children.find((c) => c.className && c.className.includes('modal-inline-error')) || null;
      if (sel === '.modal-body') return this._bodyEl || null;
      if (sel === '.modal-title-text') return this._titleEl || null;
      if (sel.startsWith('[data-close=')) return this._closeBtn || null;
      return null;
    },
    close() {
      this.open = false;
      this.dispatch('close', {});
    },
    getBoundingClientRect() {
      return this._rect || { left: 100, right: 500, top: 100, bottom: 400, width: 400, height: 300 };
    },
  };
  return el;
}

function withFakeDoc(lang, fn) {
  const prevDoc = globalThis.document;
  const byId = new Map();
  const body = makeFakeElement('body');
  globalThis.document = {
    documentElement: { lang },
    body,
    getElementById(id) { return byId.get(id) || null; },
    createElement(tag) {
      const el = makeFakeElement(tag);
      const origAppend = body.appendChild.bind(body);
      body.appendChild = (c) => {
        if (c && c.id) byId.set(c.id, c);
        return origAppend(c);
      };
      return el;
    },
    _register(id, el) { byId.set(id, el); },
  };
  try {
    return fn(globalThis.document);
  } finally {
    if (prevDoc === undefined) delete globalThis.document;
    else globalThis.document = prevDoc;
  }
}

test('format.js exact currency, bigint, reserve delta, deflator, speeds, meters & plurals', () => {
  // sanitizeCurrencyDisplay: all 5 script-locked currency glyphs + nullish + multiple occurrences
  assert.equal(sanitizeCurrencyDisplay('؋100 ৳200 ﷼300 ៛400 ֏500'), 'AFN 100 BDT 200 IRR 300 KHR 400 AMD 500');
  assert.equal(sanitizeCurrencyDisplay('؋1 ؋2'), 'AFN 1 AFN 2');
  assert.equal(sanitizeCurrencyDisplay(null), '');
  assert.equal(sanitizeCurrencyDisplay(undefined), '');
  assert.equal(sanitizeCurrencyDisplay('$1,250'), '$1,250');

  // uuidKey
  const k1 = uuidKey();
  assert.equal(typeof k1, 'string');
  assert.ok(k1.length >= 16);

  // safeBigInt & safeDisplayBigInt
  assert.equal(safeBigInt(null), 0n);
  assert.equal(safeBigInt({ minor_units: '' }), 0n);
  assert.equal(safeBigInt({ minor_units: 123 }), 0n);
  assert.equal(safeBigInt({ minor_units: 'not-a-num' }), 0n);
  assert.equal(safeBigInt({ minor_units: '900719925474099300' }), 900719925474099300n);
  assert.equal(safeDisplayBigInt(null), 0n);
  assert.equal(safeDisplayBigInt({ minor_units: '500', display: { minor_units: '1250' } }), 1250n);
  assert.equal(safeDisplayBigInt({ minor_units: '500', display: { minor_units: '' } }), 500n);
  assert.equal(safeDisplayBigInt({ minor_units: '' }), 0n);
  assert.equal(safeDisplayBigInt({ display: { minor_units: 'bad' } }), 0n);

  // formatBigIntMinor
  assert.equal(formatBigIntMinor(123456700n, { symbol: '$', display: { symbol: '€' } }, true), '+€1,234,567');
  assert.equal(formatBigIntMinor(-250000n, { symbol: '؋', display: { symbol: '€' } }, false), '-AFN 2,500');
  assert.equal(formatBigIntMinor(0n, { display: { symbol: '£' } }, false), '+£0');
  assert.equal(formatBigIntMinor(500n, null, true), '+$5');
  assert.equal(formatBigIntMinor(-500n, null, false), '-$5');

  // formatMoneyDiff
  const diffDisp = formatMoneyDiff(
    { minor_units: '10000', symbol: '$', display: { minor_units: '9000', symbol: '€' } },
    { minor_units: '4000', symbol: '$', display: { minor_units: '3500', symbol: '€' } },
  );
  assert.equal(diffDisp.minor, 5500n);
  assert.equal(diffDisp.text, '+€55');
  const diffRaw = formatMoneyDiff(
    { minor_units: '2000', symbol: '£' },
    { minor_units: '5000', symbol: '£' },
    { symbol: '¥' },
  );
  assert.equal(diffRaw.minor, -3000n);
  assert.equal(diffRaw.text, '-£30');
  const diffFallback = formatMoneyDiff(null, null, { symbol: '₽' });
  assert.equal(diffFallback.minor, 0n);
  assert.equal(diffFallback.text, '+₽0');

  // convertReserveDeltaToDisplay & formatReserveDeltaMinor
  assert.deepEqual(convertReserveDeltaToDisplay(Number.NaN, { minor_units: '1000' }), { minor: 0, symbol: '$', useDisplay: false });
  assert.deepEqual(convertReserveDeltaToDisplay(Number.POSITIVE_INFINITY, { minor_units: '1000' }), { minor: 0, symbol: '$', useDisplay: false });
  assert.deepEqual(
    convertReserveDeltaToDisplay(10000, { minor_units: '100', display: { minor_units: '250', symbol: '؋' } }),
    { minor: 25000, symbol: 'AFN ', useDisplay: true },
  );
  // Boundary: |rawBase| === 99 must NOT use display ratio
  assert.deepEqual(
    convertReserveDeltaToDisplay(10000, { minor_units: '99', display: { minor_units: '250', symbol: '€' } }),
    { minor: 10000, symbol: '$', useDisplay: false },
  );
  assert.deepEqual(
    convertReserveDeltaToDisplay(-10000, { minor_units: '-100', display: { minor_units: '-200', symbol: '€' } }),
    { minor: -20000, symbol: '€', useDisplay: true },
  );
  assert.deepEqual(
    convertReserveDeltaToDisplay(500, { minor_units: '1000', display: { minor_units: '0', symbol: '€' } }),
    { minor: 500, symbol: '$', useDisplay: false },
  );
  assert.equal(formatReserveDeltaMinor(10000, { minor_units: '1000', display: { minor_units: '2000', symbol: '€' } }), '+€200');
  assert.equal(formatReserveDeltaMinor(-5000, null), '-$50');

  // formatMoney & formatNominalMoney
  assert.equal(formatMoney(null), '--');
  assert.equal(formatMoney({ formatted: '؋10', display: { formatted: '৳20' } }), 'BDT 20');
  assert.equal(formatMoney({ formatted: '؋10' }), 'AFN 10');
  assert.equal(formatMoney({}), '--');
  assert.equal(formatNominalMoney(null), '--');
  assert.equal(formatNominalMoney({ formatted: '﷼99', display: { formatted: '$1' } }), 'IRR 99');
  assert.equal(formatNominalMoney({}), '--');

  // deflateAmountToReal2026
  assert.equal(deflateAmountToReal2026(1000, 2), 500);
  assert.equal(deflateAmountToReal2026(1000, 0), 1000);
  assert.equal(deflateAmountToReal2026(1000, -2), 1000);
  assert.equal(deflateAmountToReal2026(1000, Number.NaN), 1000);
  assert.equal(deflateAmountToReal2026(0, 2), 0);

  // playSpeedDelayMs
  assert.equal(playSpeedDelayMs(1), 650);
  assert.equal(playSpeedDelayMs(2), 325);
  assert.equal(playSpeedDelayMs(4), 160);
  assert.equal(playSpeedDelayMs(8), 80);
  assert.equal(playSpeedDelayMs(16), 40);
  assert.equal(playSpeedDelayMs('8'), 80);
  assert.equal(playSpeedDelayMs(99), 650);

  // meter4
  assert.equal(
    meter4(50),
    '<span class="meter-4" data-filled="2" role="img" aria-label="2/4"><i class="meter-seg on"></i><i class="meter-seg on"></i><i class="meter-seg "></i><i class="meter-seg "></i></span>',
  );
  assert.ok(meter4(-10).includes('data-filled="0"'));
  assert.ok(meter4(150).includes('data-filled="4"'));

  // esc
  assert.equal(esc(`<a href="x" title='y'>&</a>`), '&lt;a href=&quot;x&quot; title=&#39;y&#39;&gt;&amp;&lt;/a&gt;');
  assert.equal(esc(null), '');

  // formatAge, formatMonths, formatRuPlural, formatBlocks, formatYearsLabel, stripTUIBrackets
  assert.equal(formatAge(0, 'en'), '0y');
  assert.equal(formatAge(-5, 'en'), '0y');
  assert.equal(formatAge(1, 'ru'), '1 год');
  assert.equal(formatAge(2, 'ru'), '2 года');
  assert.equal(formatAge(4, 'ru'), '4 года');
  assert.equal(formatAge(5, 'ru'), '5 лет');
  assert.equal(formatAge(11, 'ru'), '11 лет');
  assert.equal(formatAge(12, 'ru'), '12 лет');
  assert.equal(formatAge(14, 'ru'), '14 лет');
  assert.equal(formatAge(21, 'ru'), '21 год');
  assert.equal(formatAge(22, 'ru'), '22 года');
  assert.equal(formatAge(25, 'ru'), '25 лет');

  assert.equal(formatMonths(3, 'en'), '3m');
  assert.equal(formatMonths(3, 'ru'), '3 мес.');
  assert.equal(formatMonths(-2, 'en'), '0m');

  assert.equal(formatRuPlural(-21, 'один', 'два', 'пять'), 'один');
  assert.equal(formatRuPlural(11, 'один', 'два', 'пять'), 'пять');
  assert.equal(formatRuPlural(14, 'один', 'два', 'пять'), 'пять');
  assert.equal(formatRuPlural(2, 'один', 'два', 'пять'), 'два');
  assert.equal(formatRuPlural(4, 'один', 'два', 'пять'), 'два');
  assert.equal(formatRuPlural(5, 'один', 'два', 'пять'), 'пять');

  assert.equal(formatBlocks(1, 'en'), '1 block');
  assert.equal(formatBlocks(2, 'en'), '2 blocks');
  assert.equal(formatBlocks(0, 'en'), '0 blocks');
  assert.equal(formatBlocks(1, 'ru'), '1 блок');
  assert.equal(formatBlocks(2, 'ru'), '2 блока');
  assert.equal(formatBlocks(5, 'ru'), '5 блоков');

  assert.equal(formatYearsLabel(Number.POSITIVE_INFINITY, 'en'), '0y');
  assert.equal(formatYearsLabel(Number.POSITIVE_INFINITY, 'ru'), '0 лет');
  assert.equal(formatYearsLabel(Number.NaN, 'en'), '0.0y');
  assert.equal(formatYearsLabel(2.5, 'en', 1), '2.5y');
  assert.equal(formatYearsLabel(2.5, 'ru', 1), '2.5 лет');
  assert.equal(formatYearsLabel(2, 'ru', 1), '2.0 года');
  assert.equal(formatYearsLabel(1, 'ru', 0), '1 год');
  assert.equal(formatYearsLabel(5, 'ru', 0), '5 лет');
  assert.equal(formatYearsLabel(3, 'en', 0), '3y');

  assert.equal(stripTUIBrackets('  [Hello]  '), 'Hello');
  assert.equal(stripTUIBrackets('[]'), '');
  assert.equal(stripTUIBrackets('[onlyLeft'), '[onlyLeft');
  assert.equal(stripTUIBrackets('onlyRight]'), 'onlyRight]');
  assert.equal(stripTUIBrackets(null), '');
});

test('format.js RPC errors, chronicle merge, push classify, reconnect, shortcuts, skeletons & button loading', () => {
  // formatRPCError EN & RU for all codes, patterns, dev leaks & clean strings
  assert.equal(formatRPCError(null, 'en'), 'Action could not be completed.');
  assert.equal(formatRPCError(null, 'ru'), 'Не удалось выполнить действие.');
  assert.equal(formatRPCError({ code: -32002 }, 'en'), 'Session state synchronized. Please try again.');
  assert.equal(formatRPCError({ code: -32002 }, 'ru'), 'Состояние синхронизировано с сервером. Повторите действие.');
  assert.equal(formatRPCError('expected_seq 3 != head_seq 4', 'en'), 'Session state synchronized. Please try again.');
  assert.equal(formatRPCError({ code: -32004 }, 'en'), 'Simulation pack version mismatch. Check active packs and reload.');
  assert.equal(formatRPCError({ code: -32004 }, 'ru'), 'Версия пакетов данных не совпадает с активной симуляцией.');
  assert.equal(formatRPCError('pack_hash drift', 'en'), 'Simulation pack version mismatch. Check active packs and reload.');
  assert.equal(formatRPCError({ code: -32005 }, 'en'), 'Resolve the pending decision first.');
  assert.equal(formatRPCError({ code: -32005 }, 'ru'), 'Сначала примите текущее решение.');
  assert.equal(formatRPCError('Interrupt pending!', 'en'), 'Resolve the pending decision first.');
  assert.equal(formatRPCError({ code: -32003 }, 'en'), 'Not available in Ironman mode.');
  assert.equal(formatRPCError({ code: -32003 }, 'ru'), 'Недоступно в режиме «Железная воля».');
  assert.equal(formatRPCError('blocked by ironman', 'en'), 'Not available in Ironman mode.');
  assert.equal(formatRPCError({ code: -32098 }, 'en'), 'Server request timed out. Please try again.');
  assert.equal(formatRPCError({ code: -32098 }, 'ru'), 'Превышено время ожидания ответа сервера. Повторите попытку.');
  assert.equal(formatRPCError('RPC timeout', 'en'), 'Server request timed out. Please try again.');
  assert.equal(formatRPCError({ code: -32099 }, 'en'), 'Connection to the local simulation server was interrupted.');
  assert.equal(formatRPCError({ code: -32099 }, 'ru'), 'Соединение с локальным сервером временно прервано.');
  assert.equal(formatRPCError('Failed to fetch', 'en'), 'Connection to the local simulation server was interrupted.');
  assert.equal(formatRPCError('sim: bad state', 'en'), 'This action is currently unavailable.');
  assert.equal(formatRPCError('civic_party_not_found', 'ru'), 'Это действие сейчас недоступно для персонажа.');
  assert.equal(formatRPCError('unknown thing', 'en'), 'This action is currently unavailable.');
  assert.equal(formatRPCError('[missing:modern.x]', 'en'), 'This action is currently unavailable.');
  assert.equal(formatRPCError({ message: 'Need ؋500 (-32001)' }, 'en'), 'Need AFN 500');
  assert.equal(formatRPCError({ rawMessage: 'Need $100 (-32001)', message: 'other' }, 'en'), 'Need $100');
  assert.equal(formatRPCError({ message: '' }, 'en'), 'This action is currently unavailable.');

  // mergeChronicleUnique
  assert.deepEqual(
    mergeChronicleUnique([{ seq: 1 }, null, { seq: 2 }], [{ seq: 2 }, { seq: 3 }]),
    [{ seq: 1 }, { seq: 2 }, { seq: 3 }],
  );
  assert.deepEqual(mergeChronicleUnique(null, [{ seq: 9 }]), [{ seq: 9 }]);
  assert.deepEqual(mergeChronicleUnique([{ seq: 7 }], null), [{ seq: 7 }]);

  // classifyTickDeltaPush
  assert.equal(classifyTickDeltaPush(null, 5, false), 'skip');
  assert.equal(classifyTickDeltaPush({ from_seq: 5, to_seq: 6 }, 5, true), 'skip');
  assert.equal(classifyTickDeltaPush({ from_seq: 4, to_seq: 5 }, 5, false), 'skip');
  assert.equal(classifyTickDeltaPush({ from_seq: 4, to_seq: 6 }, 5, false), 'resync');
  assert.equal(classifyTickDeltaPush({ from_seq: 5, to_seq: 6 }, 5, false), 'apply');

  // nextReconnectDelay
  assert.equal(nextReconnectDelay(100), 500);
  assert.equal(nextReconnectDelay(0), 2000);
  assert.equal(nextReconnectDelay(20000, 30000), 30000);
  assert.equal(nextReconnectDelay(1000, 5000), 2000);

  // shouldIgnoreGlobalShortcut
  assert.equal(shouldIgnoreGlobalShortcut('div', true), true);
  assert.equal(shouldIgnoreGlobalShortcut('input', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('TEXTAREA', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('select', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('button', false), false);
  assert.equal(shouldIgnoreGlobalShortcut('', false), false);

  // renderSkeleton
  assert.ok(renderSkeleton('profile', 'en').includes('aria-label="Loading"') && renderSkeleton('profile', 'en').includes('sk-w-80'));
  assert.ok(renderSkeleton('map', 'ru').includes('aria-label="Загрузка"') && renderSkeleton('map', 'ru').includes('skeleton-map-box'));
  assert.ok(renderSkeleton('cards', 'en').includes('sk-w-60'));
  assert.ok(renderSkeleton('kpi-table', 'en').includes('sk-w-100'));

  // setButtonLoading
  setButtonLoading(null, true);
  const btn = makeFakeElement('button');
  btn.textContent = '  Save  ';
  setButtonLoading(btn, true);
  assert.equal(btn.disabled, true);
  assert.equal(btn.dataset.bsLoading, '1');
  assert.equal(btn.getAttribute('aria-busy'), 'true');
  assert.equal(btn.getAttribute('aria-label'), 'Save');
  assert.equal(btn.dataset.bsAutoAriaLabel, '1');
  assert.equal(btn.classList.contains('is-loading'), true);
  // Idempotent second loading=true call
  btn.textContent = 'Changed';
  setButtonLoading(btn, true);
  assert.equal(btn.getAttribute('aria-label'), 'Save');
  // Unload restores auto aria-label
  setButtonLoading(btn, false);
  assert.equal(btn.disabled, false);
  assert.equal(btn.dataset.bsLoading, undefined);
  assert.equal(btn.getAttribute('aria-busy'), null);
  assert.equal(btn.getAttribute('aria-label'), null);
  assert.equal(btn.dataset.bsAutoAriaLabel, undefined);
  assert.equal(btn.classList.contains('is-loading'), false);
  // Explicit aria-label must NOT be overwritten or removed
  btn.setAttribute('aria-label', 'Explicit');
  setButtonLoading(btn, true);
  assert.equal(btn.getAttribute('aria-label'), 'Explicit');
  assert.equal(btn.dataset.bsAutoAriaLabel, undefined);
  setButtonLoading(btn, false);
  assert.equal(btn.getAttribute('aria-label'), 'Explicit');
});

test('ui_kit.js exact primitives, availability gates, modals & preview summaries', async () => {
  // resolveText
  assert.equal(resolveText(null, 'fb'), 'fb');
  assert.equal(resolveText(undefined, 'fb'), 'fb');
  assert.equal(resolveText('  hi  ', 'fb'), 'hi');
  assert.equal(resolveText('   ', 'fb'), 'fb');
  assert.equal(resolveText(42, 'fb'), '42');
  assert.equal(resolveText(false, 'fb'), 'false');
  assert.equal(resolveText([{ text: 'A' }, '', { name: 'B' }], 'fb'), 'A, B');
  assert.equal(resolveText([], 'fb'), 'fb');
  assert.equal(resolveText({ text: ' T ' }, 'fb'), 'T');
  assert.equal(resolveText({ label: { text: 'L' } }, 'fb'), 'L');
  assert.equal(resolveText({ title: 'Ti' }, 'fb'), 'Ti');
  assert.equal(resolveText({ name: ' N ' }, 'fb'), 'N');
  assert.equal(resolveText({ value_text: ' V ' }, 'fb'), 'V');
  const selfRef = {};
  selfRef.label = selfRef;
  selfRef.title = selfRef;
  assert.equal(resolveText(selfRef, 'fb'), 'fb');
  assert.equal(resolveText(() => {}, 'fb'), 'fb');

  // svgIcon
  assert.equal(svgIcon('i-home'), '<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-home"></use></svg>');
  assert.equal(svgIcon('home', 'ico'), '<svg class="ico" aria-hidden="true"><use href="icons.svg#i-home"></use></svg>');

  // badge
  for (const [tone, cls] of [['pos', 'pos'], ['neg', 'neg'], ['warn', 'warn'], ['accent', 'pill-accent'], ['crit', 'pill-crit'], ['subtle', 'pill-subtle']]) {
    const html = badge({ label: 'X', tone });
    assert.equal(html, `<span class="pill ${cls}">X</span>`);
  }
  assert.equal(
    badge({ label: 'Long', iconId: 'star', trunc: true, wrap: true, title: 'Tip', className: 'extra' }),
    '<span class="pill pill-trunc pill-wrap extra" title="Tip"><svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-star"></use></svg> <span class="pill-trunc-text">Long</span></span>',
  );
  assert.equal(badge({ label: 'AutoTip', trunc: true }), '<span class="pill pill-trunc" title="AutoTip"><span class="pill-trunc-text">AutoTip</span></span>');

  // button & dangerButton
  assert.equal(
    button({ label: 'Go', variant: 'primary', iconId: 'play', id: 'btn-go', attrs: 'data-x="1"', disabled: true, title: 'Run', className: 'is-loading', type: 'submit' }),
    '<button type="submit" class="cmd-btn cmd-primary is-loading" id="btn-go" disabled title="Run" aria-label="Go" aria-busy="true" data-x="1"><svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-play"></use></svg><span class="cmd-btn-label">Go</span></button>',
  );
  assert.equal(
    button({ variant: 'icon', iconId: 'i-x', title: 'Close' }),
    '<button type="button" class="cmd-btn icon-only" title="Close" aria-label="Close"><svg class="ico" aria-hidden="true"><use href="icons.svg#i-x"></use></svg></button>',
  );
  assert.ok(button({ label: 'G', variant: 'ghost' }).includes('cmd-ghost'));
  assert.ok(dangerButton({ label: 'Del' }).includes('cmd-danger'));
  // Explicit aria-label and aria-busy respected
  const customBtn = button({ label: 'X', className: 'is-loading', attrs: 'aria-label="Custom" aria-busy="false"' });
  assert.ok(customBtn.includes('aria-label="Custom"') && !customBtn.includes('aria-label="X"') && !customBtn.includes('aria-busy="true"'));

  // lockedAction EN & RU
  withFakeDoc('en', () => {
    const la = lockedAction({ label: 'Buy', reason: 'Need $500', shortReason: '$500' });
    assert.ok(la.includes('Buy · $500') && la.includes('title="Need $500"') && la.includes('disabled') && la.includes('cmd-locked'));
    assert.ok(lockedAction({ label: 'Same', shortReason: 'Same' }).includes('>Same<'));
    assert.ok(lockedAction({}).includes('>Unavailable<'));
  });
  withFakeDoc('ru', () => {
    assert.ok(lockedAction({}).includes('>Недоступно<'));
  });

  // gatedActionButton: Map, Array, {items}, Object, booleans, strings, status & regexes
  withFakeDoc('en', () => {
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', status: 'age_locked' }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', status: 'prereq' }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', status: 'blocked' }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', status: 'hidden' }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', status: 'inapplicable' }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', availabilityMap: { c1: 'blocked' } }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', availabilityMap: { c1: { visibility: 'hidden' } } }), '');
    assert.equal(gatedActionButton({ cmd: 'c1', label: 'A', availabilityMap: { c1: { available: false, reason: 'Other' } } }), '');
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Act', availabilityMap: new Map([['c1', { available: false, gate_reason: 'need_cash', lock_reason: 'Need $50' }]]), compact: true }).includes('Insufficient funds') );
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Act', availabilityMap: [{ cmd_type: 'c1', available: false, reason: 'On cooldown 2m' }] }).includes('On cooldown'));
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Act', availabilityMap: { items: [{ id: 'c1', available: false, reason: 'Insufficient funds' }] } }).includes('Insufficient funds'));
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Act', availabilityMap: { c1: 'locked' } }).includes('cmd-locked'));
    const okBtn = gatedActionButton({ cmd: 'c1', label: 'Act', availabilityMap: { c1: { available: true } }, primary: true, compact: true });
    assert.ok(okBtn.includes('data-cmd="c1"') && okBtn.includes('cmd-primary') && okBtn.includes('cmd-compact'));
    const withExistingCmd = gatedActionButton({ cmd: 'c1', label: 'Act', attrs: 'data-cmd="custom"' });
    assert.ok(withExistingCmd.includes('data-cmd="custom"') && !withExistingCmd.includes('data-cmd="c1"'));
  });
  withFakeDoc('ru', () => {
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Действие', availabilityMap: { c1: { available: false, reason: 'Подождите 3 месяца' } } }).includes('На перезарядке'));
    assert.ok(gatedActionButton({ cmd: 'c1', label: 'Действие', availabilityMap: { c1: { available: false, reason: 'Недостаточно средств' } } }).includes('Недостаточно средств'));
  });

  // segmentedControl & horizonBar
  const seg = segmentedControl([{ key: 'a', label: 'Alpha', title: 'Alpha Tip', attrs: 'data-z="1"' }, { id: 'b', label: 'Beta' }], 'a', 'data-k', { className: 'extra', ariaLabel: 'Tabs' });
  assert.ok(seg.includes('class="btn-seg extra"') && seg.includes('aria-label="Tabs"') && seg.includes('seg-active') && seg.includes('aria-pressed="true"') && seg.includes('aria-pressed="false"') && seg.includes('title="Alpha Tip"') && seg.includes('data-z="1"'));
  withFakeDoc('en', () => {
    const hb = horizonBar('5y', null, { includeInheritance: true, className: 'my-h' });
    assert.ok(hb.includes('horizon-bar my-h') && hb.includes('Since Inheritance') && hb.includes('data-horizon="5y"') && hb.includes('aria-label="Time horizon"'));
    const hbStr = horizonBar('1m', null, 'data-custom');
    assert.ok(hbStr.includes('data-custom="1m"'));
  });
  withFakeDoc('ru', () => {
    const hbRu = horizonBar('life', null, { includeInheritance: true });
    assert.ok(hbRu.includes('С рождения') && hbRu.includes('С наследства') && hbRu.includes('Период отображения'));
  });

  // infoPopover, card, kpi, emptyState, modalShell, meterSegments
  withFakeDoc('en', () => {
    const pop = infoPopover({ title: 'T', what: 'W', formula: 'F', why: 'I' });
    assert.ok(pop.includes('title="W — F — I"') && pop.includes('data-tip-title="T"') && pop.includes('data-tip-improve="I"') && pop.includes('aria-label="T"'));
    assert.ok(infoPopover({}).includes('aria-label="More info"'));
  });
  withFakeDoc('ru', () => {
    assert.ok(infoPopover({}).includes('aria-label="Подробнее"'));
  });
  assert.equal(card({ id: 'c1', title: 'Ti', badgeHtml: '<b/>', actionsHtml: '<a/>', bodyHtml: '<p/>', className: 'x' }), '<div class="card x" id="c1"><div class="section-header-row"><strong class="card-title">Ti</strong><b/><a/></div><p/></div>');
  assert.equal(card({ bodyHtml: '<p/>' }), '<div class="card"><p/></div>');
  assert.equal(
    kpi({ label: 'NW', value: '$123,456,789', sub: 'Peak', subTipHtml: '<i/>', tone: 'pos', isText: true }),
    '<div class="kpi-box"><div class="kpi-lbl">NW</div><div class="kpi-val-text pos" title="$123,456,789">$123,456,789</div><div class="kpi-sub"><span class="kpi-sub-text" title="Peak">Peak</span><i/></div></div>',
  );
  assert.equal(kpi({ label: 'Age', value: '25' }), '<div class="kpi-box"><div class="kpi-lbl">Age</div><div class="kpi-val">25</div></div>');
  assert.ok(emptyState({ iconId: 'i-box', title: 'Empty', description: 'None', badgeHtml: '<b/>', actionHtml: '<a/>' }).includes('None'));
  assert.ok(!emptyState({ title: 'Empty' }).includes('small-note'));
  withFakeDoc('ru', () => {
    const ms = modalShell({ id: 'm1', title: 'Заг', bodyHtml: '<b/>', footerHtml: '<f/>', sizeClass: 'modal-lg' });
    assert.ok(ms.includes('class="modal-dialog modal-lg"') && ms.includes('aria-label="Закрыть"') && ms.includes('<div class="modal-foot"><f/></div>'));
    assert.ok(!modalShell({ id: 'm2', title: 'X', bodyHtml: '' }).includes('modal-foot'));
  });
  assert.equal(meterSegments(75, 4), '<span class="meter-4" role="img" aria-label="3/4"><i class="meter-seg on"></i><i class="meter-seg on"></i><i class="meter-seg on"></i><i class="meter-seg "></i></span>');

  // ensureModalDialog, setModalError, ensureModalErrorBanner, submitModalCommand
  await withFakeDoc('en', async () => {
    let closedCount = 0;
    const dlg = ensureModalDialog('dlg-v450-test', 'Title 1', { sizeClass: 'modal-sm', onClose: () => { closedCount += 1; } });
    assert.ok(dlg);
    assert.equal(dlg.id, 'dlg-v450-test');
    assert.equal(dlg.className, 'modal-dialog modal-sm');
    assert.equal(dlg.getAttribute('aria-labelledby'), 'dlg-v450-test-title');
    // Backdrop click outside rect closes dialog; inside rect does NOT
    dlg.open = true;
    dlg.dispatch('mousedown', { target: dlg, clientX: 200, clientY: 200 });
    assert.equal(dlg.open, true);
    dlg.dispatch('mousedown', { target: dlg, clientX: 10, clientY: 10 });
    assert.equal(dlg.open, false);
    assert.equal(closedCount, 1);

    // Zero rect does NOT close
    dlg.open = true;
    dlg._rect = { left: 0, right: 0, top: 0, bottom: 0, width: 0, height: 0 };
    dlg.dispatch('mousedown', { target: dlg, clientX: 10, clientY: 10 });
    assert.equal(dlg.open, true);

    // setModalError & ensureModalErrorBanner
    const errEl = ensureModalErrorBanner(dlg);
    assert.ok(errEl);
    assert.equal(errEl.getAttribute('role'), 'alert');
    setModalError(errEl, 'Bad input');
    assert.equal(errEl.textContent, 'Bad input');
    assert.equal(errEl.classList.contains('hidden'), false);
    setModalError(errEl, '  ');
    assert.equal(errEl.textContent, '');
    assert.equal(errEl.classList.contains('hidden'), true);

    // submitModalCommand: failure, throw, reject, async success + onSuccess
    state.lastCommandError = '';
    assert.equal(await submitModalCommand(dlg, null, 'cmd'), false);
    state.lastCommandError = 'Server says no';
    dlg.open = true;
    const okFail = await submitModalCommand(dlg, () => false, 'cmd', { a: 1 }, { errorEl: errEl });
    assert.equal(okFail, false);
    assert.equal(errEl.textContent, 'Server says no');
    assert.equal(dlg.open, true);

    state.lastCommandError = '';
    const okThrow = await submitModalCommand(dlg, () => { throw new Error('Boom'); }, 'cmd', {}, { errorEl: errEl });
    assert.equal(okThrow, false);
    assert.equal(errEl.textContent, 'Boom');

    state.lastCommandError = '';
    const okRej = await submitModalCommand(dlg, () => Promise.reject(new Error('AsyncBoom')), 'cmd', {}, { errorEl: errEl });
    assert.equal(okRej, false);
    assert.equal(errEl.textContent, 'AsyncBoom');

    let onSuccCalled = false;
    state.lastCommandError = '';
    const okSucc = await submitModalCommand(
      dlg,
      async (_c, _p, opts) => { assert.equal(opts.silentToast, true); return true; },
      'cmd',
      {},
      { errorEl: errEl, closeOnSuccess: true, onSuccess: async () => { onSuccCalled = true; } },
    );
    assert.equal(okSucc, true);
    assert.equal(onSuccCalled, true);
    assert.equal(dlg.open, false);
  });

  // renderPreviewSummaryHTML
  assert.equal(renderPreviewSummaryHTML(null, 'en'), '<span class="muted">Preview unavailable.</span>');
  assert.equal(renderPreviewSummaryHTML(null, 'ru'), '<span class="muted">Предпросмотр недоступен.</span>');
  assert.equal(renderPreviewSummaryHTML({}, 'en'), '<span class="pos">Action ready to execute.</span>');
  assert.equal(renderPreviewSummaryHTML({}, 'ru'), '<span class="pos">Действие готово к выполнению.</span>');
  const fullPrev = renderPreviewSummaryHTML({
    valid: false,
    error_text: 'Blocked',
    guaranteed_deltas: [
      'RawDelta',
      { label: 'Cash', delta_text: '-$100', tone: 'neg' },
      { label: 'Mood', delta: '+5', positive: true },
    ],
    odds: { final_odds: 0.75 },
    projected_rate: '5.5%',
    warnings: ['Careful'],
  }, 'en');
  assert.ok(fullPrev.includes('<div class="neg bold">Blocked</div>'));
  assert.ok(fullPrev.includes('<span class="pill">RawDelta</span>'));
  assert.ok(fullPrev.includes('<span class="pill neg">Cash: -$100</span>'));
  assert.ok(fullPrev.includes('<span class="pill pos">Mood: +5</span>'));
  assert.ok(fullPrev.includes('Odds: 75%'));
  assert.ok(fullPrev.includes('Rate: 5.5%'));
  assert.ok(fullPrev.includes('<div class="warn small-note">Careful</div>'));
  assert.ok(renderPreviewSummaryHTML({ odds: { deterministic: true } }, 'ru').includes('Шанс: 100%'));
  assert.ok(renderPreviewSummaryHTML({ success_prob: 0.42 }, 'en').includes('Odds: 42%'));
  assert.ok(renderPreviewSummaryHTML({ odds_text: 'High' }, 'en').includes('Odds: High'));
});

test('i18n_ui.js exact t, icon, humanizeEnum, formatCompactMoney, infoTip, typology, country & timeline labels', () => {
  const prevLang = state.lang;
  const prevCat = state.localeCatalog;
  const prevCountries = state.worldCountries;
  const prevBundle = state.bundle;
  const prevLaunch = state.launchCatalog;
  try {
    state.lang = 'en';
    state.localeCatalog = { 'modern.stage.child': 'Childhood', direct_key: 'Direct Val' };
    assert.equal(t('nonexistent_key_xyz', 'FallbackVal'), 'FallbackVal');
    assert.equal(t('nonexistent_key_xyz'), 'nonexistent_key_xyz');
    assert.equal(t('direct_key'), 'Direct Val');
    assert.equal(icon('star', 'ico-sm'), '<svg class="ico-sm" aria-hidden="true" focusable="false"><use href="icons.svg#i-star"></use></svg>');

    // humanizeEnum
    assert.equal(humanizeEnum(''), '—');
    assert.equal(humanizeEnum('child'), 'Childhood');
    assert.equal(humanizeEnum('direct_key'), 'Direct Val');
    assert.equal(humanizeEnum('modern:job:software_engineer'), 'Software Engineer');
    assert.equal(humanizeEnum('toString'), 'ToString');
    assert.equal(humanizeEnum('constructor'), 'Constructor');

    // formatCompactMoney EN & RU across all tiers
    assert.equal(formatCompactMoney(null), '--');
    assert.equal(formatCompactMoney({ formatted: '؋5' }), 'AFN 5');
    assert.equal(formatCompactMoney({ minor_units: 'bad', formatted: '$9' }), '$9');
    assert.equal(formatCompactMoney({ minor_units: '250000000000', symbol: '$' }, 'en'), '$2.50B');
    assert.equal(formatCompactMoney({ minor_units: '-250000000000', symbol: '₽' }, 'ru'), '-₽2.50 млрд');
    assert.equal(formatCompactMoney({ minor_units: '150000000', symbol: '$' }, 'en'), '$1.50M');
    assert.equal(formatCompactMoney({ minor_units: '150000000', symbol: '₽' }, 'ru'), '₽1.50 млн');
    assert.equal(formatCompactMoney({ minor_units: '2500000', symbol: '$' }, 'en'), '$25.0k');
    assert.equal(formatCompactMoney({ minor_units: '2500000', symbol: '₽' }, 'ru'), '₽25.0 тыс.');
    assert.equal(formatCompactMoney({ minor_units: '50000', symbol: '$', formatted: '$500.00' }, 'en'), '$500.00');
    assert.equal(formatCompactMoney({ minor_units: '15000', symbol: '$' }, 'en'), '$150');
    assert.equal(formatCompactMoney({ minor_units: '550', symbol: '$' }, 'en'), '$5.50');

    // infoTip EN & RU
    state.lang = 'en';
    assert.ok(infoTip('tip.bw').includes('data-tip-title="Monthly Load"'));
    assert.ok(infoTip('tip.fi').includes('data-tip-title="Passive FI Coverage"'));
    assert.ok(infoTip('tip.dti').includes('data-tip-title="Debt-to-Income (DTI)"'));
    assert.ok(infoTip('tip.sfc').includes('data-tip-title="Stock-Flow Ledger"'));
    state.lang = 'ru';
    assert.ok(infoTip('tip.bw').includes('data-tip-title="Месячная нагрузка"'));
    assert.ok(infoTip('tip.fi').includes('data-tip-title="Пассивное покрытие"'));
    assert.ok(infoTip('tip.dti').includes('data-tip-title="Долговая нагрузка"'));
    assert.ok(infoTip('tip.sfc').includes('data-tip-title="Двойная запись баланса"'));

    // explainTypologyCode
    assert.equal(explainTypologyCode('ABC'), '');
    assert.equal(explainTypologyCode('RSKM', 'en'), 'R · Rooted · S · Steady · K · Kinship · M · Mastery');
    assert.equal(explainTypologyCode('GBAC', 'en'), 'G · Global · B · Bold Venture · A · Ambition · C · Cause & Meaning');
    assert.equal(explainTypologyCode('RSKM', 'ru'), 'R · Укоренённость · S · Стабильность · K · Семья и близкие · M · Мастерство');
    assert.equal(explainTypologyCode('GBAC', 'ru'), 'G · Глобальный горизонт · B · Смелый риск · A · Масштаб и амбиции · C · Служение и созидание');

    // localizeCountryISO
    state.worldCountries = [{ iso3: 'TST', country_name: 'Testland' }];
    state.launchCatalog = { cities: [{ country_iso3: 'CTY', country_name: 'Cityland' }], scenarios: [{ id: 'sc1', title: 'Hero Path' }] };
    state.bundle = null;
    assert.equal(localizeCountryISO('', 'FB', 'en'), 'FB');
    assert.equal(localizeCountryISO('GLB', '', 'en'), 'Global');
    assert.equal(localizeCountryISO('GLOBAL', '', 'ru'), 'Глобальный');
    assert.equal(localizeCountryISO('TST', '', 'en'), 'Testland');
    assert.equal(localizeCountryISO('CTY', '', 'en'), 'Cityland');
    assert.equal(localizeCountryISO('USA', '', 'en'), 'United States');
    assert.equal(localizeCountryISO('USA', '', 'ru'), 'США');
    assert.equal(localizeCountryISO('ZZZ', 'FallbackZ', 'en'), 'FallbackZ');
    assert.equal(localizeCountryISO('ZZZ', '', 'en'), 'ZZZ');

    // localizeTimelineLabel
    assert.equal(localizeTimelineLabel('', 'en'), 'Main');
    assert.equal(localizeTimelineLabel('', 'ru'), 'Основная');
    assert.equal(localizeTimelineLabel('Scenario: raw', 'en', 'sc1'), 'Scenario: Hero Path');
    assert.equal(localizeTimelineLabel('Сценарий: raw', 'ru', 'sc1'), 'Сценарий: Hero Path');
    assert.equal(localizeTimelineLabel('Br3', 'ru'), 'Ветка 3');
    assert.equal(localizeTimelineLabel('Main', 'ru'), 'Основная');
    assert.equal(localizeTimelineLabel('Основная', 'en'), 'Main');
    assert.equal(localizeTimelineLabel('Custom Birth Studio', 'ru'), 'Конструктор жизни');
    assert.equal(localizeTimelineLabel('Конструктор жизни', 'en'), 'Custom Birth Studio');
    assert.equal(localizeTimelineLabel('Studio · USA', 'ru'), 'Конструктор · США');
    assert.equal(localizeTimelineLabel('Конструктор · США', 'en'), 'Studio · United States');
    assert.equal(localizeTimelineLabel('Studio · CustomName', 'en'), 'Studio · CustomName');
  } finally {
    state.lang = prevLang;
    state.localeCatalog = prevCat;
    state.worldCountries = prevCountries;
    state.bundle = prevBundle;
    state.launchCatalog = prevLaunch;
  }
});
