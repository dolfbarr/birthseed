import test from 'node:test';
import assert from 'node:assert/strict';

function createMockDom() {
  const docMap = new Map();

  function parseAttrs(raw) {
    const attrs = new Map();
    const dataset = {};
    const attrRe = /([a-zA-Z_:][a-zA-Z0-9_.:-]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;
    let m;
    while ((m = attrRe.exec(raw)) !== null) {
      const name = m[1].toLowerCase();
      const val = m[2] !== undefined ? m[2] : m[3] !== undefined ? m[3] : m[4] !== undefined ? m[4] : '';
      attrs.set(name, val);
      if (name.startsWith('data-')) {
        const camel = name.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
        dataset[camel] = val;
      }
    }
    return { attrs, dataset };
  }

  function matchesSingle(el, sel) {
    const s = sel.trim();
    if (!s) return false;
    if (s.startsWith('#')) return el.id === s.slice(1);
    let rest = s;
    const tagMatch = rest.match(/^([a-zA-Z][a-zA-Z0-9_-]*)/);
    if (tagMatch) {
      if (el.tagName !== tagMatch[1].toUpperCase()) return false;
      rest = rest.slice(tagMatch[0].length);
    }
    const idMatch = rest.match(/#([a-zA-Z0-9_-]+)/);
    if (idMatch) {
      if (el.id !== idMatch[1]) return false;
      rest = rest.replace(idMatch[0], '');
    }
    for (const cm of rest.matchAll(/\.([a-zA-Z0-9_-]+)/g)) {
      if (!el.classList.contains(cm[1])) return false;
      rest = rest.replace(cm[0], '');
    }
    for (const am of rest.matchAll(/\[([a-zA-Z0-9_-]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g)) {
      const k = am[1].toLowerCase();
      const expected = am[2] !== undefined ? am[2] : am[3] !== undefined ? am[3] : am[4];
      if (!el.hasAttribute(k)) return false;
      if (expected !== undefined && el.getAttribute(k) !== expected) return false;
    }
    return true;
  }

  function makeEl(tag = 'div', id = '') {
    const listeners = new Map();
    const classes = new Set();
    const attrs = new Map();
    const children = [];
    const parsedNodes = [];
    let _innerHTML = '';
    let _textContent = '';

    const el = {
      tagName: tag.toUpperCase(),
      id,
      value: '',
      disabled: false,
      open: false,
      dataset: {},
      children,
      classList: {
        add(...cs) { cs.forEach((c) => { if (c) classes.add(c); }); },
        remove(...cs) { cs.forEach((c) => classes.delete(c)); },
        contains(c) { return classes.has(c); },
      },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((c) => classes.add(c));
      },
      get className() { return Array.from(classes).join(' '); },
      setAttribute(k, v) {
        const key = String(k).toLowerCase();
        attrs.set(key, String(v));
        if (key === 'id') el.id = String(v);
        if (key === 'class') el.className = String(v);
        if (key === 'value') el.value = String(v);
        if (key.startsWith('data-')) {
          const camel = key.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
          el.dataset[camel] = String(v);
        }
      },
      getAttribute(k) { return attrs.has(String(k).toLowerCase()) ? attrs.get(String(k).toLowerCase()) : null; },
      hasAttribute(k) { return attrs.has(String(k).toLowerCase()); },
      addEventListener(ev, fn) {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      dispatchEvent(ev) {
        const type = typeof ev === 'string' ? ev : ev.type;
        const evt = typeof ev === 'string'
          ? { type, target: el, currentTarget: el, preventDefault() {}, stopPropagation() {} }
          : ev;
        [...(listeners.get(type) || [])].forEach((fn) => fn(evt));
      },
      click() {
        if (el.disabled) return;
        this.dispatchEvent('click');
      },
      appendChild(child) {
        children.push(child);
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      showModal() { el.open = true; },
      close() { el.open = false; this.dispatchEvent('close'); },
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v || '');
        children.length = 0;
        parsedNodes.length = 0;
        const tagRe = /<(button|select|input|div|span|strong|dialog)\b([^>]*)>/gi;
        let m;
        while ((m = tagRe.exec(_innerHTML)) !== null) {
          const tagName = m[1].toLowerCase();
          const { attrs: aMap, dataset: ds } = parseAttrs(m[2] || '');
          const node = makeEl(tagName, aMap.get('id') || '');
          for (const [k, val] of aMap.entries()) node.setAttribute(k, val);
          Object.assign(node.dataset, ds);
          parsedNodes.push(node);
        }
      },
      get textContent() { return _textContent; },
      set textContent(v) { _textContent = String(v || ''); },
      querySelectorAll(sel) {
        const out = [];
        const seen = new Set();
        const visit = (list) => {
          for (const n of list) {
            if (seen.has(n)) continue;
            seen.add(n);
            if (matchesSingle(n, sel)) out.push(n);
            if (n._parsedNodes?.length) visit(n._parsedNodes);
            if (n.children?.length) visit(n.children);
          }
        };
        visit(parsedNodes);
        visit(children);
        return out;
      },
      querySelector(sel) {
        const found = this.querySelectorAll(sel)[0] || null;
        if (found) return found;
        if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
        return null;
      },
      _parsedNodes: parsedNodes,
    };
    return el;
  }

  function ensureEl(id, tag = 'div') {
    if (!docMap.has(id)) docMap.set(id, makeEl(tag, id));
    return docMap.get(id);
  }

  return {
    ensureEl,
    document: {
      documentElement: makeEl('html'),
      body: makeEl('body'),
      getElementById(id) {
        if (docMap.has(id)) return docMap.get(id);
        for (const root of docMap.values()) {
          const hit = root.querySelector(`#${id}`);
          if (hit && hit.id === id) return hit;
        }
        return null;
      },
      createElement(tag) { return makeEl(tag); },
    },
  };
}

const dom = createMockDom();
globalThis.document = dom.document;
globalThis.window = {
  addEventListener() {},
  removeEventListener() {},
  matchMedia: () => ({ matches: false, addEventListener() {} }),
};
globalThis.localStorage = { getItem: () => null, setItem() {}, removeItem() {} };

const { state } = await import('../../internal/webui/assets/js/state.js');
const {
  renderFullMarkets,
  renderTradeTicket,
  openAutoInvestModal,
} = await import('../../internal/webui/assets/js/panels/markets_modals.js');

const M = (minor, sym = '€', ccy = 'EUR') => ({
  minor_units: String(minor),
  resource: ccy,
  symbol: sym,
  formatted: `${sym}${(minor / 100).toFixed(2)}`,
  display: {
    minor_units: String(minor),
    resource: ccy,
    symbol: sym,
    formatted: `${sym}${(minor / 100).toFixed(2)}`,
  },
});

test('v5.0.0 partial % equity sell modal submits exact percent & sector_id payloads in active display currency', async () => {
  state.lang = 'en';
  state.displayCurrency = 'eur';
  state.marketsSectorFilter = 'all';
  state.marketsSortBy = 'ticker';
  state.autoInvestMode = 'balanced_50_50';
  state.autoInvestPct = 20;
  state.autoInvestReserveMonths = 6;
  state.bundle = {
    overview: { age_years: 30, currency: 'EUR', display_currency: 'EUR', display_symbol: '€', cash_local: M(500000) },
    portfolio: { net_worth_reserve: M(2000000), total_cash_reserve: M(500000), total_equity_value: M(1500000) },
    ui_visibility: {},
  };

  dom.ensureEl('portfolio-summary');
  dom.ensureEl('trade-ticket');
  const tbl = dom.ensureEl('markets-full-table');
  dom.ensureEl('markets-extended-wrap');
  const dlg = dom.ensureEl('dlg-trade-ticket', 'dialog');
  const body = dom.ensureEl('trade-ticket-modal-body');
  const foot = dom.ensureEl('trade-ticket-modal-foot');
  dom.ensureEl('dlg-trade-ticket-title');
  dlg.appendChild(body);
  dlg.appendChild(foot);

  const markets = [
    { entity_id: '11', ticker: 'TECH', sector_id: 'tech', name: 'Tech ETF', country_iso3: 'USA', price: M(10000), change_1m_pct: 2.1, held_shares: '10' },
    { entity_id: '12', ticker: 'WRLD', sector_id: 'etf_world', name: 'World ETF', country_iso3: 'GLB', price: M(20000), change_1m_pct: 1.4, held_shares: '5' },
  ];
  const applied = [];
  const onApply = async (cmd, payload) => {
    applied.push({ cmd, payload });
    return true;
  };

  renderFullMarkets(state.bundle.portfolio, markets, { items: [] }, null, onApply);

  // Auto-Invest banner displays robo-advisor fee + reverse-liquidation policy.
  assert.match(tbl.innerHTML, /0\.75%/);
  assert.match(tbl.innerHTML, /75%/);

  // Partial sell % button appears right alongside Sell All Assets.
  const sellPctBtn = tbl.querySelector('#btn-sell-pct-assets');
  assert.ok(sellPctBtn, 'expected #btn-sell-pct-assets button when equities are held');

  for (const preset of [10, 25, 50, 75]) {
    sellPctBtn.click();
    assert.equal(dlg.open, true);
    assert.match(body.innerHTML, /data-currency="1">EUR</);
    const pBtn = body.querySelector(`[data-sell-pct-preset="${preset}"]`);
    assert.ok(pBtn, `expected preset ${preset}% button`);
    pBtn.click();
    const estEl = body.querySelector('#sell-pct-est-proceeds');
    assert.ok(estEl.textContent.includes('€'), `expected EUR symbol in estimate, got ${estEl.textContent}`);
    foot.querySelector('#btn-sell-pct-confirm').click();
    await new Promise((r) => setTimeout(r, 0));
    const last = applied.at(-1);
    assert.deepEqual(last, { cmd: 'modern:sell_all_assets', payload: { percent: preset } });
  }

  // Custom % + active sector filter sends { percent, sector_id }.
  state.marketsSectorFilter = 'tech';
  renderFullMarkets(state.bundle.portfolio, markets, { items: [] }, null, onApply);
  tbl.querySelector('#btn-sell-pct-assets').click();
  const input = body.querySelector('#sell-pct-input');
  input.value = '33';
  input.dispatchEvent('input');
  foot.querySelector('#btn-sell-pct-confirm').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(applied.at(-1), { cmd: 'modern:sell_all_assets', payload: { percent: 33, sector_id: 'tech' } });
});

test('v5.0.0 single-stock trade ticket offers 10/25/50/100% quick-sell buttons, custom share sell & Auto-Invest fee disclosure', async () => {
  state.lang = 'ru';
  state.displayCurrency = 'usd';
  state.bundle = {
    overview: { age_years: 28, currency: 'USD', display_currency: 'USD', display_symbol: '$', cash_local: M(100000, '$', 'USD') },
    portfolio: { total_cash_reserve: M(100000, '$', 'USD') },
  };
  const dlg = dom.ensureEl('dlg-trade-ticket', 'dialog');
  const body = dom.ensureEl('trade-ticket-modal-body');
  const foot = dom.ensureEl('trade-ticket-modal-foot');
  dom.ensureEl('dlg-trade-ticket-title');
  dlg.appendChild(body);
  dlg.appendChild(foot);

  const applied = [];
  const onApply = async (cmd, payload) => {
    applied.push({ cmd, payload });
    return true;
  };

  state.tradeMarket = { entity_id: '42', ticker: 'ACME', sector_id: 'tech', name: 'Acme Corp', price: M(10000, '$', 'USD'), held_shares: '20' };
  state.tradeLiq = { meta: { held_millis: 20000, sellable_millis: 20000 }, items: [] };
  renderTradeTicket(onApply);

  for (const [pct, expectedMillis] of [[10, 2000], [25, 5000], [50, 10000], [100, 20000]]) {
    const btn = body.querySelector(`[data-sell-pct="${pct}"]`);
    assert.ok(btn, `expected quick-sell ${pct}% button`);
    assert.equal(Number(btn.dataset.sellMillis), expectedMillis);
  }
  body.querySelector('[data-sell-pct="25"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(applied.at(-1), { cmd: 'sell_asset', payload: { market_id: 42, millis: 5000 } });

  // Custom share sell input.
  state.tradeMarket = { entity_id: '42', ticker: 'ACME', sector_id: 'tech', name: 'Acme Corp', price: M(10000, '$', 'USD'), held_shares: '20' };
  state.tradeLiq = { meta: { held_millis: 20000, sellable_millis: 20000 }, items: [] };
  renderTradeTicket(onApply);
  const customQty = body.querySelector('#trade-sell-qty');
  customQty.value = '3.5';
  body.querySelector('#btn-trade-sell-custom').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(applied.at(-1), { cmd: 'sell_asset', payload: { market_id: 42, millis: 3500 } });

  // Auto-Invest modal explains 0.75% fee & reverse equity liquidation in RU.
  const aiDlg = dom.ensureEl('dlg-auto-invest', 'dialog');
  const aiBody = dom.ensureEl('auto-invest-modal-body');
  const aiFoot = dom.ensureEl('auto-invest-modal-foot');
  dom.ensureEl('dlg-auto-invest-title');
  aiDlg.appendChild(aiBody);
  aiDlg.appendChild(aiFoot);
  openAutoInvestModal(onApply);
  assert.match(aiBody.innerHTML, /0\.75%/);
  assert.match(aiBody.innerHTML, /75%/);
});
