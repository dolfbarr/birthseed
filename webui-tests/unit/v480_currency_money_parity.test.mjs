import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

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
      if (k === 'open') { if (!el.open) return false; continue; }
      if (!el.hasAttribute(k)) return false;
      if (expected !== undefined && el.getAttribute(k) !== expected) return false;
    }
    return true;
  }

  function matchesSelector(el, sel) {
    return String(sel || '').split(',').some((part) => matchesSingle(el, part));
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
      checked: false,
      disabled: false,
      open: false,
      dataset: {},
      style: { setProperty() {} },
      children,
      firstChild: null,
      parentNode: null,
      isConnected: true,
      get firstElementChild() { return children[0] || parsedNodes[0] || null; },
      classList: {
        add(...cs) { cs.forEach((c) => { if (c) classes.add(c); }); },
        remove(...cs) { cs.forEach((c) => classes.delete(c)); },
        toggle(c, force) {
          const on = force === undefined ? !classes.has(c) : Boolean(force);
          if (on) classes.add(c); else classes.delete(c);
          return on;
        },
        contains(c) { return classes.has(c); },
      },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((c) => classes.add(c));
        attrs.set('class', String(v || ''));
      },
      get className() { return Array.from(classes).join(' '); },
      setAttribute(k, v) {
        const lk = String(k).toLowerCase();
        attrs.set(lk, String(v));
        if (lk === 'id') {
          this.id = String(v);
          docMap.set(this.id, this);
        }
        if (lk === 'class') this.className = String(v);
        if (lk === 'value') this.value = String(v);
        if (lk === 'checked') this.checked = true;
        if (lk.startsWith('data-')) {
          const camel = lk.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
          this.dataset[camel] = String(v);
        }
      },
      getAttribute(k) {
        const lk = String(k).toLowerCase();
        if (lk === 'id') return this.id || null;
        return attrs.has(lk) ? attrs.get(lk) : null;
      },
      hasAttribute(k) {
        const lk = String(k).toLowerCase();
        if (lk === 'id') return Boolean(this.id);
        return attrs.has(lk);
      },
      removeAttribute(k) { attrs.delete(String(k).toLowerCase()); },
      appendChild(child) {
        if (!child) return child;
        child.parentNode = this;
        children.push(child);
        if (!this.firstChild) this.firstChild = child;
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      prepend(child) {
        if (!child) return;
        child.parentNode = this;
        children.unshift(child);
        this.firstChild = child;
        if (child.id) docMap.set(child.id, child);
      },
      remove() {
        if (this.parentNode && Array.isArray(this.parentNode.children)) {
          const idx = this.parentNode.children.indexOf(this);
          if (idx >= 0) this.parentNode.children.splice(idx, 1);
        }
      },
      showModal() { this.open = true; },
      close() {
        this.open = false;
        this.dispatchEvent('close');
      },
      getBoundingClientRect() { return { left: 0, top: 0, right: 400, bottom: 300, width: 400, height: 300 }; },
      addEventListener(ev, fn) {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      removeEventListener(ev, fn) {
        const list = listeners.get(ev);
        if (!list) return;
        const i = list.indexOf(fn);
        if (i >= 0) list.splice(i, 1);
      },
      dispatchEvent(evObj) {
        const type = typeof evObj === 'string' ? evObj : evObj.type;
        const evt = typeof evObj === 'string'
          ? { type, target: this, currentTarget: this, preventDefault() {}, stopPropagation() {} }
          : evObj;
        for (const fn of (listeners.get(type) || []).slice()) fn(evt);
      },
      click() { this.dispatchEvent('click'); },
      set textContent(v) { _textContent = String(v ?? ''); },
      get textContent() { return _textContent; },
      set innerHTML(html) {
        _innerHTML = String(html ?? '');
        children.length = 0;
        parsedNodes.length = 0;
        this.firstChild = null;
        const tagRe = /<(button|input|select|textarea|div|span|strong|dialog|label|tr|td|th)\b([^>]*)>/gi;
        let tm;
        while ((tm = tagRe.exec(_innerHTML)) !== null) {
          const tName = tm[1].toLowerCase();
          const { attrs: aMap, dataset: ds } = parseAttrs(tm[2]);
          const node = makeEl(tName, aMap.get('id') || '');
          for (const [k, v] of aMap.entries()) node.setAttribute(k, v);
          Object.assign(node.dataset, ds);
          if (tName === 'select') {
            const closeIdx = _innerHTML.indexOf('</select>', tm.index);
            const slice = closeIdx > tm.index ? _innerHTML.slice(tm.index, closeIdx) : '';
            const selOpt = slice.match(/<option[^>]*value="([^"]*)"[^>]*\bselected\b/i)
              || slice.match(/<option[^>]*\bselected\b[^>]*value="([^"]*)"/i)
              || slice.match(/<option[^>]*value="([^"]*)"/i);
            if (selOpt) node.value = selOpt[1];
          }
          node.parentNode = this;
          parsedNodes.push(node);
          if (node.id) docMap.set(node.id, node);
        }
      },
      get innerHTML() { return _innerHTML; },
      querySelectorAll(sel) {
        const out = [];
        const walk = (arr) => {
          for (const n of arr) {
            if (matchesSelector(n, sel)) out.push(n);
            walk(n.children);
            if (n._parsedNodes) walk(n._parsedNodes);
          }
        };
        walk(children);
        walk(parsedNodes);
        return out;
      },
      querySelector(sel) { return this.querySelectorAll(sel)[0] || null; },
      _parsedNodes: parsedNodes,
    };
    if (id) docMap.set(id, el);
    return el;
  }

  function ensureEl(id, tag = 'div') {
    if (!docMap.has(id)) docMap.set(id, makeEl(tag, id));
    return docMap.get(id);
  }

  const documentObj = {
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
    querySelectorAll(sel) {
      const out = [];
      const seen = new Set();
      for (const root of docMap.values()) {
        if (!seen.has(root) && matchesSelector(root, sel)) { seen.add(root); out.push(root); }
        for (const h of root.querySelectorAll(sel)) {
          if (!seen.has(h)) { seen.add(h); out.push(h); }
        }
      }
      return out;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return this.getElementById(sel.slice(1));
      return this.querySelectorAll(sel)[0] || null;
    },
    addEventListener() {},
  };

  return { docMap, makeEl, ensureEl, documentObj };
}

const dom = createMockDom();
globalThis.document = dom.documentObj;
globalThis.window = { innerWidth: 1280, innerHeight: 800, matchMedia: () => ({ matches: true }) };
globalThis.HTMLDialogElement = class HTMLDialogElement { showModal() {} };

const origSetTimeout = globalThis.setTimeout;
const flush = () => new Promise((r) => origSetTimeout(r, 0));

const { state } = await import('../../internal/webui/assets/js/state.js');
const {
  resolveActiveDisplayCurrency,
  displayMajorToNativeMinor,
  nativeMinorToDisplayMajor,
  formatDisplayAmountMajor,
} = await import('../../internal/webui/assets/js/format.js');
const { openAmountPickerModal } = await import('../../internal/webui/assets/js/ui_kit.js');
const {
  renderBalanceAndLoansView,
  renderCashflowAndTaxView,
  openCreditActionModal,
  openBondsCDModal,
  renderExtendedMarketsSection,
  bindExtendedMarketsEvents,
} = await import('../../internal/webui/assets/js/render_money.js');
const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
const { renderTradeTicket } = await import('../../internal/webui/assets/js/panels/markets_modals.js');

const M = (minor, sym = '€', ccy = 'EUR', localMinor = minor * 100, localSym = '₽', localCcy = 'RUB') => ({
  minor_units: String(localMinor),
  symbol: localSym,
  currency: localCcy,
  formatted: `${localSym}${Math.round(localMinor / 100).toLocaleString('en-US')}`,
  display: {
    minor_units: String(minor),
    symbol: sym,
    currency: ccy,
    formatted: `${sym}${Math.round(minor / 100).toLocaleString('en-US')}`,
  },
});

const eurOverview = () => ({
  age_years: 68,
  currency: 'RUB',
  display_currency_code: 'EUR',
  display_currency_symbol: '€',
  display_per_local_fx: 0.01,
  display_per_reserve_fx: 0.9,
  cash_local: M(1000000, '€', 'EUR', 100000000, '₽', 'RUB'),
  net_worth_reserve: M(9000000, '€', 'EUR', 10000000, '$', 'USD'),
});

test('v480 format helpers: resolveActiveDisplayCurrency & FX conversion round-trip', () => {
  const spec = resolveActiveDisplayCurrency(eurOverview(), 'eur');
  assert.equal(spec.code, 'EUR');
  assert.equal(spec.symbol, '€');
  assert.equal(spec.localCode, 'RUB');
  assert.equal(spec.displayPerLocalFx, 0.01);
  assert.equal(spec.displayPerReserveFx, 0.9);
  assert.equal(spec.isConvertedFromLocal, true);
  assert.equal(spec.isConvertedFromReserve, true);

  // 100 EUR at 0.01 EUR/RUB => 10,000 RUB => 1,000,000 minor RUB
  assert.equal(displayMajorToNativeMinor(100, 0.01), 1000000);
  assert.equal(nativeMinorToDisplayMajor(1000000, 0.01), 100);
  assert.equal(formatDisplayAmountMajor(2500, spec, 'en-US'), '€2,500');
});

test('v480 openAmountPickerModal: display currency badge, settlement hint & native minor conversion', async () => {
  state.lang = 'en';
  state.displayCurrency = 'eur';
  state.bundle = { overview: eurOverview() };
  const submitted = [];

  // Converted mode (EUR display -> RUB settlement at 0.01 EUR/RUB)
  const dlg = openAmountPickerModal({
    id: 'dlg-v480-amt',
    title: 'Transfer',
    currency: 'EUR',
    settlementCurrency: 'RUB',
    fxDisplayPerSettlement: 0.01,
    defaultMajor: 500,
    presets: [100, 500, 1000],
    buildPayload: (maj, minor) => ({ major: maj, amount_local: minor }),
    onSubmit: (payload) => submitted.push(payload),
    lang: 'en',
  });
  assert.ok(dlg);
  const body = dom.documentObj.getElementById('dlg-v480-amt-body');
  assert.match(body.innerHTML, /data-currency="1">EUR</);
  const hintEl = body.querySelector('#dlg-v480-amt-settlement-hint');
  assert.ok(hintEl);
  assert.match(hintEl.textContent, /50,000 RUB settlement/);
  dom.documentObj.getElementById('dlg-v480-amt-foot').querySelector('#dlg-v480-amt-submit').click();
  await flush();
  assert.deepEqual(submitted.at(-1), { major: 500, amount_local: 5000000 });

  // Backward-compatible default (no settlementCurrency / fx)
  openAmountPickerModal({
    id: 'dlg-v480-amt-compat',
    title: 'Legacy',
    currency: 'USD',
    defaultMajor: 250,
    buildPayload: (maj, minor) => ({ major: maj, amount: minor }),
    onSubmit: (payload) => submitted.push(payload),
    lang: 'en',
  });
  const compatBody = dom.documentObj.getElementById('dlg-v480-amt-compat-body');
  assert.equal(compatBody.querySelector('#dlg-v480-amt-compat-settlement-hint'), null);
  dom.documentObj.getElementById('dlg-v480-amt-compat-foot').querySelector('#dlg-v480-amt-compat-submit').click();
  await flush();
  assert.deepEqual(submitted.at(-1), { major: 250, amount: 25000 });
});

test('v480 render_money: display currency monthlyDebtService, SBLOC LTV, bankruptcy banner, refi modal, credit/reverse mortgage, banking, bonds TIPS, CDs, angel/LP & TLH', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  const previews = [];
  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    if (req.method === 'sim.preview') previews.push(req.params);
    return JSON.stringify({
      result: {
        valid: true,
        odds: { final_odds: 0.85, deterministic: false },
        guaranteed_deltas: [{ label: 'Cash', delta_text: '-€500' }],
      },
    });
  };

  const wrap = dom.ensureEl('v480-money-wrap', 'div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      state.displayCurrency = 'eur';
      dom.documentObj.documentElement.lang = lang;
      state.bundle = {
        overview: eurOverview(),
        ui_visibility: { show_total_debt: true },
        markets: [
          { entity_id: 11, ticker: 'TECH', name: 'Global Tech', held_shares: 10, change_1m_pct: -8.5 },
          { entity_id: 12, ticker: 'HLTH', name: 'Healthcare', held_shares: 0, change_1m_pct: 2.1 },
        ],
      };
      state.fullMarkets = state.bundle.markets;
      state.domainViews.cashflow = { meta: { banking_tier: 'unbanked' }, items: [] };
      calls.length = 0;

      // 1. Balance & Loans: monthlyDebtService display currency + SBLOC telemetry + bankruptcy countdown
      renderBalanceAndLoansView(
        wrap,
        {
          meta: {
            net_worth: M(9000000),
            total_assets: M(12000000),
            total_debt: M(3000000),
            credit_score: 750,
            can_draw_credit: true,
            can_sbloc: true,
            heloc_property_id: 77,
          },
          items: [{ label: 'Cash', amount: M(1000000), pct: 10 }],
        },
        {
          meta: {
            sbloc_used: M(500000),
            sbloc_limit: M(2000000),
            sbloc_collateral: M(4000000),
            sbloc_ltv_pct: 52.5,
            bankrupt_months_left: 14,
          },
          items: [
            {
              loan_id: 55,
              label: 'Mortgage',
              remaining: M(3000000),
              annual_rate_pct: 5.5,
              monthly_payment: M(120000),
              remaining_months: 180,
              can_refinance: true,
            },
          ],
        },
        onApply,
      );

      assert.match(wrap.innerHTML, /€1,200/, 'monthlyDebtService must format display currency without falling back to --');
      assert.doesNotMatch(wrap.innerHTML, /Monthly Service<\/div><div[^>]*>--</);
      assert.match(wrap.innerHTML, /data-testid="sbloc-telemetry"/);
      assert.match(wrap.innerHTML, /52\.5%/);
      assert.match(wrap.innerHTML, /data-testid="bankruptcy-countdown"/);
      assert.match(wrap.innerHTML, /14/);

      // 2. Refinance modal (rate_type + term_months + live preview)
      wrap.querySelector('[data-loan-refi="55"]').click();
      await flush();
      const refiBody = dom.documentObj.getElementById('dlg-refinance-loan-body');
      refiBody.querySelector('#refi-rate-type').value = 'variable';
      refiBody.querySelector('#refi-term-months').value = '360';
      dom.documentObj.getElementById('dlg-refinance-loan-foot').querySelector('#btn-refi-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'refinance_loan',
        payload: { loan_id: 55, rate_type: 'variable', term_months: 360 },
      });

      // 3. Retail banking moneylender with term_months + EUR->RUB conversion
      wrap.querySelector('[data-bank-cmd="borrow_moneylender"]').click();
      await flush();
      const bankBody = dom.documentObj.getElementById('dlg-bank-amount-body');
      bankBody.querySelector('#ml-modal-term').value = '12';
      bankBody.querySelector('#dlg-bank-amount-input').value = '200';
      dom.documentObj.getElementById('dlg-bank-amount-foot').querySelector('#dlg-bank-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'borrow_moneylender',
        payload: { amount_local: 2000000, term_months: 12 },
      });

      // 4. Credit action modal: display currency + reverse_mortgage monthly_draw_local
      const credDlg = dom.ensureEl('dlg-credit-action', 'dialog');
      const credBody = dom.ensureEl('credit-action-modal-body', 'div');
      const credFoot = dom.ensureEl('credit-action-modal-foot', 'div');
      credDlg.appendChild(credBody);
      credDlg.appendChild(credFoot);
      openCreditActionModal('borrow', { age: 68, canDrawCreditLine: true, helocPropId: 77, defaultFacility: 'reverse_mortgage' }, onApply);
      await flush();
      credBody.querySelector('#credit-modal-rev-draw').value = '300';
      credFoot.querySelector('#btn-credit-modal-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'open_reverse_mortgage',
        payload: { property_id: 77, monthly_draw_local: 3000000 },
      });

      // 5. Extended markets: offshore chip, accrued CD column, buy_bond TIPS, open_cd country_id, angel & LP amount picker
      const extWrap = dom.ensureEl('v480-ext-wrap', 'div');
      extWrap.innerHTML = renderExtendedMarketsSection({
        meta: {
          angel_accredited: true,
          lp_qualified: true,
          offshore_balance: M(4500000),
          offshore_rate_pct: 4.8,
          cd_quotes: [
            { TenorMonths: 12, AnnualRate: 0.045, EarlyPenaltyPct: 2.0 },
          ],
        },
        items: [
          { group: 'bond', country_id: 3, country_name: 'Germany', iso3: 'DEU', yield_1y: 3.1, yield_5y: 3.3, yield_10y: 3.5, owned_value: M(0) },
          { group: 'deposit', deposit_id: 91, country_name: 'Germany', iso3: 'DEU', principal: M(500000), accrued: M(12500), annual_rate: 4.5, tenor_months: 12 },
          { group: 'angel_offer', slot: 2, deal_name: 'BioLab', sector: 'Tech', min_ticket: '€25k', min_ticket_usd: 2500000, max_ticket_usd: 10000000, maturity_mo: 60 },
          { group: 'lp_offer', slot: 4, fund_name: 'Horizon PE', strategy: 'Buyout', sector: 'Finance', min_commit: '€250k', min_commit_usd: 25000000, max_commit_usd: 100000000, lockup_mo: 120 },
        ],
      }, onApply);
      assert.match(extWrap.innerHTML, /data-testid="offshore-summary-chip"/);
      assert.match(extWrap.innerHTML, /€45,000/);
      assert.match(extWrap.innerHTML, /€125/);
      bindExtendedMarketsEvents(extWrap, onApply);

      // Buy bond with TIPS checkbox checked (EUR -> RUB conversion)
      extWrap.querySelector('[data-buy-bond="3"]').click();
      await flush();
      const bondBody = dom.documentObj.getElementById('dlg-bonds-cd-body');
      bondBody.querySelector('#bond-modal-tips').checked = true;
      bondBody.querySelector('#bond-modal-principal').value = '1000';
      dom.documentObj.getElementById('dlg-bonds-cd-foot').querySelector('#btn-bond-modal-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'buy_bond',
        payload: { country_id: 3, tenor_months: 60, principal: 10000000, inflation_linked: true },
      });

      // Open CD with country_id selected
      extWrap.querySelector('#btn-open-cd').click();
      await flush();
      const cdBody = dom.documentObj.getElementById('dlg-bonds-cd-body');
      cdBody.querySelector('#cd-modal-country').value = '3';
      cdBody.querySelector('#cd-modal-principal').value = '500';
      dom.documentObj.getElementById('dlg-bonds-cd-foot').querySelector('#btn-cd-modal-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'open_cd',
        payload: { principal: 5000000, tenor_months: 12, country_id: 3 },
      });

      // Angel invest via amount picker (EUR display -> USD minor via displayPerReserveFx=0.9)
      extWrap.querySelector('[data-invest-angel="2"]').click();
      await flush();
      const altBody = dom.documentObj.getElementById('dlg-alt-invest-body');
      altBody.querySelector('#dlg-alt-invest-input').value = '45000';
      dom.documentObj.getElementById('dlg-alt-invest-foot').querySelector('#dlg-alt-invest-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'invest_angel',
        payload: { offer_slot: 2, ticket_usd: 5000000 },
      });

      // LP commit via amount picker
      extWrap.querySelector('[data-commit-lp="4"]').click();
      await flush();
      const lpBody = dom.documentObj.getElementById('dlg-alt-invest-body');
      lpBody.querySelector('#dlg-alt-invest-input').value = '270000';
      dom.documentObj.getElementById('dlg-alt-invest-foot').querySelector('#dlg-alt-invest-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'commit_lp_fund',
        payload: { offer_slot: 4, commitment_usd: 30000000 },
      });

      // 6. Cashflow Tax-Loss Harvesting modal with wash-sale swap target
      state.taxDrawerOpen = true;
      renderCashflowAndTaxView(
        wrap,
        { meta: { total_income: M(500000), total_expenses: M(300000), net_monthly: M(200000) }, items: [] },
        { meta: { effective_pit_pct: 24, cap_gains_rate_pct: 20, ytd_realized_pnl: M(100000), loss_carryforward: M(0) }, items: [] },
        onApply,
      );
      wrap.querySelector('[data-money-act="harvest_tax_loss"]').click();
      await flush();
      const tlhBody = dom.documentObj.getElementById('dlg-tax-harvest-body');
      tlhBody.querySelector('#tlh-market-sel').value = '11';
      tlhBody.querySelector('#tlh-swap-sel').value = '12';
      dom.documentObj.getElementById('dlg-tax-harvest-foot').querySelector('#btn-tlh-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'modern:cmd:harvest_tax_loss',
        payload: { market_id: 11, swap_target_market_id: 12 },
      });
    }
    assert.ok(previews.length >= 6, 'live sim.preview must fire for modals');
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v480 render_capital: FO parity (liquid_cash, gp_equity, establish_fo, raise_lp, fo_allocate, foundation_grant), sanctions license & blocked-corridor sponsor visa', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = () => JSON.stringify({
    result: {
      valid: true,
      odds: { final_odds: 0.72, deterministic: false },
      guaranteed_deltas: [{ label: 'Fee', delta_text: '-€1,500' }],
    },
  });

  const wrap = dom.ensureEl('v480-cap-wrap', 'div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      state.displayCurrency = 'eur';
      dom.documentObj.documentElement.lang = lang;
      state.bundle = { overview: eurOverview() };
      calls.length = 0;

      // 1. FO inactive -> establish_fo opens strategy + gp_seed_amount modal + foundation_grant button
      renderCapitalPanel(wrap, 'fo', { meta: { active: false, eligible_for_sfo: true }, items: [] }, onApply);
      wrap.querySelector('[data-cap-act="establish_fo"]').click();
      await flush();
      const estBody = dom.documentObj.getElementById('dlg-fo-amount-body');
      estBody.querySelector('#fo-est-strategy').value = 'growth_equity';
      estBody.querySelector('#dlg-fo-amount-input').value = '2000000';
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'modern:cmd:establish_family_office',
        payload: { gp_seed_amount: 20000000000, strategy: 'growth_equity' },
      });

      // 2. FO active -> liquid_cash & gp_equity KPIs, raise_lp (strategy + fo_id), fo_allocate (buy & sell), foundation_grant
      renderCapitalPanel(wrap, 'fo', {
        meta: {
          active: true,
          fo_id: '88',
          tier_label: 'SFO',
          strategy: 'multi_asset',
          can_upgrade_mfo: true,
          aum: M(500000000),
          liquid_cash: M(120000000),
          gp_capital: M(400000000),
          gp_equity: M(380000000),
          lp_capital: M(100000000),
          hwm: M(500000000),
          accrued_carry: M(5000000),
          monthly_opex: M(200000),
          markets: [{ entity_id: 21, ticker: 'SPX', name: 'US 500' }],
        },
        items: [],
      }, onApply);
      assert.match(wrap.innerHTML, /€1,200,000/);
      assert.match(wrap.innerHTML, /€3,800,000/);

      wrap.querySelector('[data-cap-act="raise_lp"]').click();
      await flush();
      const lpBody = dom.documentObj.getElementById('dlg-fo-amount-body');
      lpBody.querySelector('#fo-lp-strategy').value = 'income_yield';
      lpBody.querySelector('#dlg-fo-amount-input').value = '1000000';
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'modern:cmd:raise_fo_lp_capital',
        payload: { fo_id: 88, target_lp_amount: 10000000000, strategy: 'income_yield' },
      });

      // fo_allocate buy
      wrap.querySelector('[data-cap-act="fo_allocate"]').click();
      await flush();
      const allocBody = dom.documentObj.getElementById('dlg-fo-amount-body');
      allocBody.querySelector('#fo-alloc-market').value = '21';
      allocBody.querySelector('#fo-alloc-dir').value = 'buy';
      allocBody.querySelector('#dlg-fo-amount-input').value = '50000';
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'modern:cmd:fo_allocate',
        payload: { fo_id: 88, market_id: 21, buy_amount: 500000000 },
      });

      // fo_allocate sell
      wrap.querySelector('[data-cap-act="fo_allocate"]').click();
      await flush();
      const allocSellBody = dom.documentObj.getElementById('dlg-fo-amount-body');
      allocSellBody.querySelector('#fo-alloc-market').value = '21';
      allocSellBody.querySelector('#fo-alloc-dir').value = 'sell';
      allocSellBody.querySelector('#dlg-fo-amount-input').value = '12.5';
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'modern:cmd:fo_allocate',
        payload: { fo_id: 88, market_id: 21, sell_millis: 12500 },
      });

      // foundation_grant
      wrap.querySelector('[data-cap-act="foundation_grant"]').click();
      await flush();
      const fgBody = dom.documentObj.getElementById('dlg-fo-amount-body');
      fgBody.querySelector('#fg-kind').value = 'clinic';
      fgBody.querySelector('#dlg-fo-amount-input').value = '10000';
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: 'direct_foundation_grant',
        payload: { kind: 'clinic', amount_local: 100000000 },
      });

      // 3. Geopolitics -> Apply Sanctions License CTA when has_frozen_assets
      renderCapitalPanel(wrap, 'geo', {
        meta: { has_frozen_assets: true, edges_count: 1, frozen_offshore: M(1000000), escrow_total: M(500000) },
        items: [{ kind: 'frozen_escrow', currency: 'USD', amount: M(500000) }],
      }, onApply);
      wrap.querySelector('[data-cap-act="apply_sanctions_license"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:apply_sanctions_license', payload: {} });

      // 4. Remittances -> Sponsor Visa shown even when blocked=true (hidden when sponsorship='queued')
      renderCapitalPanel(wrap, 'remit', {
        meta: { abroad_count: 2 },
        items: [
          { entity_id: 70, name: 'Elena', relation: 'spouse', country_iso3: 'DEU', blocked: true, sponsorship: 'open' },
          { entity_id: 71, name: 'Ivan', relation: 'sibling', country_iso3: 'DEU', blocked: true, sponsorship: 'queued' },
        ],
      }, onApply);
      assert.equal(wrap.querySelector('[data-remit-send="70"]'), null, 'wire buttons remain hidden when blocked');
      const sponsorBlockedBtn = wrap.querySelector('[data-remit-sponsor="70"]');
      assert.ok(sponsorBlockedBtn, 'Sponsor Visa button must render even when remittance wire corridor is blocked');
      assert.equal(wrap.querySelector('[data-remit-sponsor="71"]'), null, 'Sponsor Visa button hidden when already queued');
      sponsorBlockedBtn.click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:sponsor_relative_visa', payload: { relative_id: 70 } });
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v480 markets_modals: fractional share buy (0.25 -> millis: 250) & active display currency badge', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = () => JSON.stringify({ result: { valid: true } });
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    state.lang = 'en';
    state.displayCurrency = 'eur';
    state.bundle = { overview: eurOverview(), portfolio: { total_cash_reserve: M(500000) } };
    const dlg = dom.ensureEl('dlg-trade-ticket', 'dialog');
    const body = dom.ensureEl('trade-ticket-modal-body', 'div');
    const foot = dom.ensureEl('trade-ticket-modal-foot', 'div');
    dlg.appendChild(body);
    dlg.appendChild(foot);
    state.tradeMarket = { entity_id: 15, ticker: 'VWCE', sector_id: 'etf_world', name: 'World ETF', price: M(10000), held_shares: 2 };
    state.tradeLiq = { items: [] };
    renderTradeTicket(onApply);
    assert.match(body.innerHTML, /data-currency="1">EUR</);
    const qtyInp = body.querySelector('#trade-buy-qty');
    assert.equal(qtyInp.getAttribute('step'), '0.25');
    assert.equal(qtyInp.getAttribute('min'), '0.01');
    qtyInp.value = '0.25';
    qtyInp.dispatchEvent('input');
    await flush();
    foot.querySelector('#btn-trade-buy').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'buy_asset', payload: { market_id: 15, millis: 250 } });
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v480 unified botanical sprout icon & promo site roadmap sync', () => {
  const electronIcon = fs.readFileSync(path.join(repoRoot, 'desktop/electron/build/icon.svg'));
  const webuiFavicon = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/favicon.svg'));
  const siteFavicon = fs.readFileSync(path.join(repoRoot, 'site/assets/favicon.svg'));
  assert.ok(electronIcon.equals(webuiFavicon), 'internal/webui/assets/favicon.svg must be byte-identical to desktop/electron/build/icon.svg');
  assert.ok(electronIcon.equals(siteFavicon), 'site/assets/favicon.svg must be byte-identical to desktop/electron/build/icon.svg');

  for (const rel of ['site/index.html', 'site/privacy.html', 'site/404.html']) {
    const html = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    assert.doesNotMatch(html, /class="brand-mark"/, `${rel} must replace legacy text B brand-mark`);
    assert.match(html, /class="brand-mark-img w-7 h-7 rounded-sm shrink-0"[^>]*src="\.\/assets\/favicon\.svg"/, `${rel} must render unified botanical sprout img`);
  }

  const siteApp = fs.readFileSync(path.join(repoRoot, 'site/app.js'), 'utf8');
  assert.match(siteApp, /WB WBL & OECD SIGI/);
  assert.match(siteApp, /UNHCR\/WFP\/MSF/);
  assert.match(siteApp, /Living-Town Sandbox/);
  assert.match(siteApp, /песочница живого города/);
});
