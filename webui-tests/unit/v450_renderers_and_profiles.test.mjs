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
      },
      get className() { return Array.from(classes).join(' '); },
      setAttribute(k, v) {
        const key = String(k).toLowerCase();
        attrs.set(key, String(v));
        if (key === 'id') el.id = String(v);
        if (key === 'class') el.className = String(v);
        if (key === 'disabled') el.disabled = true;
        if (key === 'value') el.value = String(v);
        if (key.startsWith('data-')) {
          const camel = key.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
          el.dataset[camel] = String(v);
        }
      },
      getAttribute(k) { return attrs.has(String(k).toLowerCase()) ? attrs.get(String(k).toLowerCase()) : null; },
      hasAttribute(k) { return attrs.has(String(k).toLowerCase()); },
      removeAttribute(k) {
        const key = String(k).toLowerCase();
        attrs.delete(key);
        if (key === 'disabled') el.disabled = false;
      },
      addEventListener(ev, fn) {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      removeEventListener(ev, fn) {
        const list = listeners.get(ev);
        if (!list) return;
        const idx = list.indexOf(fn);
        if (idx !== -1) list.splice(idx, 1);
      },
      dispatchEvent(ev) {
        const type = typeof ev === 'string' ? ev : ev.type;
        const evt = typeof ev === 'string'
          ? { type, target: el, currentTarget: el, preventDefault() {}, stopPropagation() {}, stopImmediatePropagation() {} }
          : ev;
        [...(listeners.get(type) || [])].forEach((fn) => fn(evt));
      },
      click() {
        if (el.disabled) return;
        this.dispatchEvent({ type: 'click', target: el, currentTarget: el, preventDefault() {}, stopPropagation() {} });
      },
      appendChild(child) {
        children.push(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      prepend(child) {
        children.unshift(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      insertBefore(child) {
        children.unshift(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      remove() {
        el.isConnected = false;
        if (el.parentNode && Array.isArray(el.parentNode.children)) {
          const idx = el.parentNode.children.indexOf(el);
          if (idx !== -1) el.parentNode.children.splice(idx, 1);
          el.parentNode.firstChild = el.parentNode.children[0] || null;
        }
      },
      contains(target) { return target === el || children.includes(target) || parsedNodes.includes(target); },
      closest(sel) { return matchesSelector(el, sel) ? el : null; },
      getBoundingClientRect() { return { left: 10, top: 10, right: 210, bottom: 110, width: 200, height: 100 }; },
      showModal() { el.open = true; },
      close() { el.open = false; this.dispatchEvent('close'); },
      focus() {},
      scrollIntoView() {},
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v || '');
        children.length = 0;
        parsedNodes.length = 0;
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|tr|form|details|summary)\b([^>]*)>/gi;
        let m;
        while ((m = tagRe.exec(_innerHTML)) !== null) {
          const tagName = m[1].toLowerCase();
          const { attrs: aMap, dataset: ds } = parseAttrs(m[2] || '');
          const node = makeEl(tagName, aMap.get('id') || '');
          for (const [k, val] of aMap.entries()) node.setAttribute(k, val);
          Object.assign(node.dataset, ds);
          if (aMap.has('checked')) node.checked = true;
          if (tagName === 'select') {
            const closeIdx = _innerHTML.indexOf('</select>', m.index);
            const inner = closeIdx !== -1 ? _innerHTML.slice(m.index + m[0].length, closeIdx) : '';
            const optRe = /<option\b([^>]*)>/gi;
            let om;
            let firstVal = null;
            let selVal = null;
            while ((om = optRe.exec(inner)) !== null) {
              const oa = parseAttrs(om[1] || '').attrs;
              const ov = oa.get('value') ?? '';
              if (firstVal === null) firstVal = ov;
              if (oa.has('selected')) selVal = ov;
            }
            node.value = selVal !== null ? selVal : (firstVal ?? '');
          }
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
            if (matchesSelector(n, sel)) out.push(n);
            if (n._parsedNodes && n._parsedNodes.length) visit(n._parsedNodes);
            if (n.children && n.children.length) visit(n.children);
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
globalThis.HTMLDialogElement = class HTMLDialogElement {};

const origSetTimeout = globalThis.setTimeout;
globalThis.setTimeout = (fn, ms, ...args) => {
  const t = origSetTimeout(fn, ms, ...args);
  if (ms >= 500 && t && typeof t.unref === 'function') t.unref();
  return t;
};
const flush = () => new Promise((r) => origSetTimeout(r, 0));

const { state } = await import('../../internal/webui/assets/js/state.js');
const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
const { renderBalanceAndLoansView, renderCashflowAndTaxView, openFIRECalculatorModal } = await import('../../internal/webui/assets/js/render_money.js');
const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
const { renderVitals, renderVitalsModal } = await import('../../internal/webui/assets/js/render_hud.js');

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

test('v450 render_capital: remittance modals, family office modals, and SFC ledger audit states', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = () => JSON.stringify({ result: { valid: true } });
  const wrap = dom.ensureEl('capital-wrap', 'div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      state.bundle = { overview: { age_years: 40, currency: 'USD', cash_local: M(90000000) } };
      calls.length = 0;

      // 1. Remittance: send one-off, set monthly, cancel monthly, sponsor visa
      renderCapitalPanel(wrap, 'remit', {
        meta: { active_corridors: 1, monthly_total: M(50000) },
        items: [{
          entity_id: 101,
          name: 'Maria',
          relation: 'Mother',
          country_iso3: 'MEX',
          active_monthly: M(50000),
          fee_bps: 250,
          blocked: false,
        }],
      }, onApply);

      wrap.querySelector('[data-remit-send="101"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-remit-amount-foot').querySelector('#dlg-remit-amount-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'modern:cmd:send_remittance_one_off');
      assert.equal(calls.at(-1).payload.recipient_id, 101);

      wrap.querySelector('[data-remit-monthly="101"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-remit-amount-foot').querySelector('#dlg-remit-amount-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'modern:cmd:set_remittance');

      wrap.querySelector('[data-remit-cancel="101"]').click();
      await flush();
      assert.equal(calls.at(-1).payload.cancel, true);

      wrap.querySelector('[data-remit-sponsor="101"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:sponsor_relative_visa', payload: { relative_id: 101 } });

      // 2. Family Office: establish -> active (fund, withdraw, raise_lp)
      renderCapitalPanel(wrap, 'fo', { meta: { active: false, can_establish: true, threshold_text: '$10M' }, items: [] }, onApply);
      wrap.querySelector('[data-cap-act="establish_fo"]').click();
      assert.equal(calls.at(-1).cmd, 'modern:cmd:establish_family_office');

      renderCapitalPanel(wrap, 'fo', {
        meta: { active: true, aum: M(2500000000), gp_capital: M(1500000000), lp_capital: M(1000000000), tier_label: 'Multi-Strategy', can_upgrade_mfo: true },
        items: [{ label: 'Private Equity', allocation_pct: 40, value: M(1000000000) }],
      }, onApply);
      wrap.querySelector('[data-cap-act="fund_fo"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'modern:cmd:fund_family_office');
      assert.equal(calls.at(-1).payload.withdraw, undefined);

      wrap.querySelector('[data-cap-act="withdraw_fo"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.equal(calls.at(-1).payload.withdraw, true);

      wrap.querySelector('[data-cap-act="raise_lp"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-fo-amount-foot').querySelector('#dlg-fo-amount-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'modern:cmd:raise_fo_lp_capital');

      // 3. SFC Ledger conserved & error states
      renderCapitalPanel(wrap, 'ledger', { meta: { conserved: true, resource_count: 3 }, items: [{ label: 'Household', balance: M(500000) }] }, onApply);
      renderCapitalPanel(wrap, 'ledger', { meta: { conserved: false, conservation_error: 'Drift 1c', resource_count: 1 }, items: [] }, onApply);
      assert.match(wrap.innerHTML, /Drift 1c/);
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v450 render_money: banking modals, credit/borrow/repay modals, bankruptcy confirm, FIRE calculator & cashflow tax drawer', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    if (req.method === 'query.planner_tax_fire') return JSON.stringify({ result: { meta: { fi_progress_pct: 42, fi_number: M(200000000), years_to_fi: 12 }, items: [{ country_iso3: 'PRT', country_name: 'Portugal', eff_tax_pct: 20, annual_savings: M(5000000) }] } });
    return JSON.stringify({ result: { valid: true, guaranteed_deltas: [{ label: 'Cash', delta: '-$1,000' }] } });
  };

  const wrap = dom.ensureEl('money-wrap', 'div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      state.bundle = {
        overview: { age_years: 68, currency: 'USD', cash_local: M(5000000) },
        ui_visibility: { show_total_debt: true },
        action_availability: { items: [] },
      };
      calls.length = 0;

      state.domainViews.cashflow = { meta: { banking_tier: 'unbanked' }, items: [] };
      const balData = {
        meta: {
          net_worth: M(12000000),
          total_assets: M(18000000),
          total_debt: M(6000000),
          credit_score: 740,
          can_draw_credit: true,
          can_sbloc: true,
          heloc_property_id: 42,
          can_file_bankruptcy: true,
        },
        items: [{ label: 'Cash', amount: M(5000000), pct: 30 }],
      };
      const loansData = {
        meta: { monthly_debt_service_minor: 150000, monthly_debt_service_text: '$1,500' },
        items: [{
          loan_id: 55,
          label: 'Home Mortgage',
          collateral_name: 'Oak House',
          remaining: M(6000000),
          annual_rate_pct: 5.2,
          monthly_payment: M(150000),
          remaining_months: 180,
          can_refinance: true,
        }],
      };

      renderBalanceAndLoansView(wrap, balData, loansData, onApply);
      wrap.querySelector('[data-traj-horizon="1y"]').click();
      wrap.querySelector('[data-loan-refi="55"]').click();
      assert.equal(calls.at(-1).cmd, 'refinance_loan');

      // Banking commands (mobile wallet, bank account, deposit, withdraw, swap FX, moneylender)
      wrap.querySelector('[data-bank-cmd="open_mobile_wallet"]').click();
      assert.equal(calls.at(-1).cmd, 'open_mobile_wallet');
      wrap.querySelector('[data-bank-cmd="open_bank_account"]').click();
      assert.equal(calls.at(-1).cmd, 'open_bank_account');

      for (const bankCmd of ['deposit_savings', 'withdraw_savings', 'swap_retail_fx', 'borrow_moneylender']) {
        wrap.querySelector(`[data-bank-cmd="${bankCmd}"]`).click();
        await flush();
        dom.documentObj.getElementById('dlg-bank-amount-foot').querySelector('#dlg-bank-amount-submit').click();
        await flush();
        assert.equal(calls.at(-1).cmd, bankCmd);
      }

      // Bankruptcy confirm
      wrap.querySelector('[data-credit-act="file_bankruptcy"]').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'file_bankruptcy');

      // Credit action modals: borrow & repay
      const borrowBtn = wrap.querySelector('[data-open-credit="borrow"]');
      if (borrowBtn) {
        borrowBtn.click();
        await flush();
        const cFoot = dom.documentObj.getElementById('dlg-credit-action-foot');
        const cSub = cFoot && cFoot.querySelector('#btn-credit-submit');
        if (cSub) { cSub.click(); await flush(); }
      }
      const repayBtn = wrap.querySelector('[data-open-credit="repay"]');
      if (repayBtn) {
        repayBtn.click();
        await flush();
        const cFoot = dom.documentObj.getElementById('dlg-credit-action-foot');
        const cSub = cFoot && cFoot.querySelector('#btn-credit-submit');
        if (cSub) { cSub.click(); await flush(); }
      }

      // Cashflow & Tax drawer + harvest tax loss + FIRE calculator modal
      renderCashflowAndTaxView(wrap, {
        meta: { income: M(800000), expenses: M(450000), net_cashflow: M(350000), savings_rate_pct: 44 },
        items: [],
      }, {
        meta: { effective_tax_pct: 24, marginal_tax_pct: 32, harvest_market_id: 19, harvest_loss_text: '$3,500' },
        items: [],
      }, onApply);
      const drawerBtn = wrap.querySelector('#btn-tax-drawer-toggle');
      if (drawerBtn) drawerBtn.click();
      const harvBtn = wrap.querySelector('[data-money-act="harvest_tax_loss"]');
      if (harvBtn) {
        harvBtn.click();
        assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:harvest_tax_loss', payload: { market_id: 19 } });
      }
      await openFIRECalculatorModal(null);
      const fireDlg = dom.documentObj.getElementById('dlg-fire-calculator');
      assert.equal(fireDlg.open, true);
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v450 render_power & render_hud: picker/amount modals in secrets/crime/civic/items and vitals inspector', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = () => JSON.stringify({ result: { valid: true } });

  const wrap = dom.ensureEl('power-wrap', 'div');
  const vitalsEl = dom.ensureEl('vitals-inspector', 'div');
  const vitalsModalBody = dom.ensureEl('vitals-modal-body', 'div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      state.bundle = {
        overview: { age_years: 38, currency: 'USD', cash_local: M(8000000), focus: 'grind_career', health: 72, stress: 68, bandwidth_used: 115, bandwidth_total: 100 },
        contacts: [{ entity_id: 61, full_name: 'Rival A', alive: true }],
        markets: [{ entity_id: 201, name: 'Alpha Inc', ticker: 'ALPH' }, { entity_id: 202, name: 'Beta Co', ticker: 'BETA' }],
        action_availability: { items: [] },
      };
      calls.length = 0;

      // 1. Secrets: hire_pi picker modal & corporate_espionage picker modal
      renderPowerPanel(wrap, 'secrets', {
        meta: { can_hire_pi: true, can_espionage: true },
        items: [{ id: 'sec_1', title: 'Offshore Leak', severity_label: 'High', held_by_actor: true, is_own: true, can_nda: true, can_confess: true, can_leak: true, can_blackmail: true }],
      }, onApply);
      const piBtn = wrap.querySelector('[data-pow-cmd="hire_pi"]');
      if (piBtn) {
        piBtn.click();
        await flush();
        dom.documentObj.getElementById('dlg-power-picker-foot').querySelector('#btn-pow-pi-go').click();
        await flush();
        assert.equal(calls.at(-1).cmd, 'hire_pi');
      }
      const espBtn = wrap.querySelector('[data-pow-cmd="corporate_espionage"]');
      if (espBtn) {
        espBtn.click();
        await flush();
        dom.documentObj.getElementById('dlg-power-picker-foot').querySelector('#btn-pow-esp-go').click();
        await flush();
        assert.equal(calls.at(-1).cmd, 'corporate_espionage');
      }

      // 2. Crime: launder_proceeds modal + commit_offense confirm
      renderPowerPanel(wrap, 'crime', {
        meta: { in_prison: false, illicit_cash: M(5000000), can_launder: true, syndicate_active: true, syndicate_rank: 'capo', can_promote: true },
        items: [{ id: 'tax_fraud', name: 'Tax Fraud', risk_label: 'High', available: true }],
      }, onApply);
      const launBtn = wrap.querySelector('[data-pow-cmd="launder_proceeds"]');
      if (launBtn) {
        launBtn.click();
        await flush();
        dom.documentObj.getElementById('dlg-power-amount-foot').querySelector('#dlg-power-amount-submit').click();
        await flush();
        assert.equal(calls.at(-1).cmd, 'launder_proceeds');
      }

      // 3. Civic: lobby_policy modal + cast_election_vote ballot modal
      renderPowerPanel(wrap, 'civic', {
        meta: {
          election_open: true,
          can_vote: true,
          can_lobby: true,
          parties: [{ id: 'p1', name: 'Reform Party', stance: 'Center' }, { id: 'p2', name: 'Green Party', stance: 'Eco' }],
          office_rung: 5,
          is_executive: true,
          can_set_budget: true,
          pending_bill: { id: 'b1', title: 'Education Act', can_negotiate: true, can_veto: true },
        },
        items: [],
      }, onApply);
      const lobBtn = wrap.querySelector('[data-pow-cmd="lobby_policy"]');
      if (lobBtn) {
        lobBtn.click();
        await flush();
        dom.documentObj.getElementById('dlg-power-amount-foot').querySelector('#dlg-power-amount-submit').click();
        await flush();
        assert.equal(calls.at(-1).cmd, 'lobby_policy');
      }
      const voteBtn = wrap.querySelector('[data-pow-cmd="cast_election_vote"]');
      if (voteBtn) {
        voteBtn.click();
        await flush();
        const ballotBtn = dom.documentObj.querySelector('[data-vote-party]');
        if (ballotBtn) ballotBtn.click();
        await flush();
      }

      // 4. Items + Garage: enter_street_race modal + gamble_session confirm
      renderPowerPanel(wrap, 'items', {
        meta: {},
        items: [{ entity_id: 901, def_id: 'watch_lux', name: 'Chronograph', owned: true, can_heirloom: true, price: M(500000) }],
      }, onApply, {
        garage: {
          meta: { unlocked: true },
          items: [{ id: 'veh_1', name: 'GT Coupe', condition: 85, can_street_race: true, can_circuit_race: true, can_tune: true, can_maintain: true }],
        },
        gambling: {
          meta: { unlocked: true },
          items: [{ profile: 'poker', name: 'Poker', stake_usd: 10000 }],
        },
      });
      const raceBtn = wrap.querySelector('[data-pow-cmd="enter_street_race"]');
      if (raceBtn) {
        raceBtn.click();
        await flush();
        dom.documentObj.getElementById('dlg-power-amount-foot').querySelector('#dlg-power-amount-submit').click();
        await flush();
        assert.equal(calls.at(-1).cmd, 'enter_street_race');
      }

      // 5. Vitals & Vitals Modal (overloaded bandwidth fallback + urgent remediation + keyboard open + all modal tabs)
      let openedTab = '';
      const vs = {
        bio_age: 43.2,
        bio_age_delta: 5.2,
        chronic_burnout: true,
        stress_equilibrium: 64,
        recovery_floor: 22,
        bandwidth_used: 115,
        bandwidth_total: 100,
        bandwidth_cap_drivers: [{ label: { key: 'bw_cap_base', text: 'Base' }, delta: 100 }, { label: 'Sleep', delta: -10 }],
        bars: [
          { id: 'health', label: 'Health', value: 42, max: 100, status: 'critical', contributors: [{ label: 'Exercise', delta: 2.5, direction: 'positive' }] },
          { id: 'stress', label: 'Stress', value: 78, max: 100, status: 'caution', contributors: [] },
        ],
        remediations: [
          { action_id: 'therapy', command_type: 'seek_therapy', payload_json: '{"mode":"cbt"}', label: 'Therapy', subtitle: 'Reduce stress', urgent: true, available: true },
        ],
      };
      renderVitals(vs, onApply, (tab) => { openedTab = tab; });
      const vRow = vitalsEl.querySelector('[data-vitals-open="health"]');
      vRow.click();
      assert.equal(openedTab, 'health');
      vRow.dispatchEvent({ type: 'keydown', key: 'Enter', preventDefault() {} });
      vitalsEl.querySelector('[data-rem-idx="0"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'seek_therapy', payload: { mode: 'cbt' } });

      // Workload relief fallback when overloaded without high stress/low health
      renderVitals({
        ...vs,
        chronic_burnout: false,
        bars: [
          { id: 'health', label: 'Health', value: 90, max: 100, status: 'healthy', contributors: [] },
          { id: 'stress', label: 'Stress', value: 30, max: 100, status: 'healthy', contributors: [] },
        ],
        remediations: [{ action_id: 'therapy', command_type: 'seek_therapy', urgent: true, available: true }],
      }, onApply);
      vitalsEl.querySelector('[data-rem-idx="0"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'set_focus', payload: { focus: 'recover' } });

      for (const tab of ['overview', 'health', 'stress', 'load', 'mental']) {
        state.vitalsTab = tab;
        renderVitalsModal(vs, state.bundle.overview, onApply);
        assert.ok(vitalsModalBody.innerHTML.length > 0);
      }
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});
