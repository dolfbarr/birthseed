import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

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
    for (const am of rest.matchAll(/\[([a-zA-Z0-9_-]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g)) {
      const k = am[1].toLowerCase();
      const expected = am[2] !== undefined ? am[2] : am[3] !== undefined ? am[3] : am[4];
      rest = rest.replace(am[0], '');
      if (k === 'open') { if (!el.open) return false; continue; }
      if (!el.hasAttribute(k)) return false;
      if (expected !== undefined && el.getAttribute(k) !== expected) return false;
    }
    for (const cm of rest.matchAll(/\.([a-zA-Z0-9_-]+)/g)) {
      if (!el.classList.contains(cm[1])) return false;
      rest = rest.replace(cm[0], '');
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
      min: '',
      checked: false,
      disabled: false,
      open: false,
      dataset: {},
      style: { setProperty() {} },
      children,
      firstChild: null,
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
      remove() { el.isConnected = false; },
      contains(target) { return target === el || children.includes(target) || parsedNodes.includes(target); },
      closest(sel) { return matchesSelector(el, sel) ? el : null; },
      getBoundingClientRect() { return { left: 10, top: 10, right: 210, bottom: 110, width: 200, height: 100 }; },
      showModal() { el.open = true; },
      close() { el.open = false; this.dispatchEvent('close'); },
      focus() {},
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v || '');
        children.length = 0;
        parsedNodes.length = 0;
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|tr|details|summary|section|h2|h3)\b((?:"[^"]*"|'[^']*'|[^>"'])*)>/gi;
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
      const bodyHit = this.body.querySelector(`#${id}`);
      if (bodyHit && bodyHit.id === id) return bodyHit;
      for (const root of docMap.values()) {
        const hit = root.querySelector(`#${id}`);
        if (hit && hit.id === id) return hit;
      }
      return null;
    },
    createElement(tag) { return makeEl(tag); },
    querySelectorAll(sel) {
      const out = [];
      for (const root of docMap.values()) {
        if (matchesSelector(root, sel)) out.push(root);
        out.push(...root.querySelectorAll(sel));
      }
      return out;
    },
    querySelector(sel) { return this.querySelectorAll(sel)[0] || null; },
  };
  documentObj.documentElement.lang = 'en';

  return { documentObj, ensureEl, reset() { docMap.clear(); } };
}

const dom = createMockDom();
globalThis.document = dom.documentObj;
globalThis.window = { document: dom.documentObj };
globalThis.location = { protocol: 'http:', host: '127.0.0.1:8080', search: '' };
globalThis.HTMLDialogElement = class HTMLDialogElement {};
const flush = () => new Promise((r) => setTimeout(r, 0));

const M = (minor, symbol = '€', ccy = 'EUR') => ({
  minor_units: String(minor),
  symbol,
  currency: ccy,
  formatted: `${symbol}${(minor / 100).toLocaleString('en-US')}`,
  display: {
    minor_units: String(minor),
    symbol,
    currency: ccy,
    formatted: `${symbol}${(minor / 100).toLocaleString('en-US')}`,
  },
});

const { state } = await import('../../internal/webui/assets/js/state.js');
const { renderMoneyGroup } = await import('../../internal/webui/assets/js/panels/money_group.js');
const {
  openBusinessLaunchModal,
  submitBusinessLaunchForm,
  rerenderSaveLoadModal,
  openSaveLoadModal,
  openIdentityModal,
} = await import('../../internal/webui/assets/js/actions/modals_business.js');
const {
  openHospitalityModal,
  openRelocateCountryModal,
  openWillModal,
} = await import('../../internal/webui/assets/js/panels/world_modals.js');
const {
  refreshAutopilotStatus,
  toggleAutopilot,
  setAutopilotDomains,
  getAutopilotDomains,
  stopAutoPlay,
} = await import('../../internal/webui/assets/js/actions/visibility_playback.js');
const { registerActions } = await import('../../internal/webui/assets/js/actions/bus.js');

test('v480 Business Command Center: 4-KPI strip, venture selector, all 5 cockpit tabs & Display Currency', async () => {
  dom.reset();
  const prevWasm = globalThis.birthseedWasmRPC;
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  globalThis.birthseedWasmRPC = (req) => {
    const parsed = JSON.parse(req);
    if (parsed.method === 'sim.preview') {
      return JSON.stringify({ result: { valid: true, guaranteed_deltas: [{ label: 'EBITDA', delta: '+€2,100' }] } });
    }
    return JSON.stringify({ result: { ok: true } });
  };

  try {
    state.lang = 'en';
    state.displayCurrency = 'eur';
    state.selectedBusinessId = 0;
    state.bizCockpitTab = 'overview';
    state.bundle = {
      overview: {
        age_years: 34,
        city_id: 11,
        currency: 'GBP',
        display_currency_code: 'EUR',
        display_currency_symbol: '€',
        display_per_local_fx: 1.25,
        display_per_reserve_fx: 0.8,
      },
      contacts: [{ entity_id: 901, name: 'Marco Bellini', alive: true, age_years: 32 }],
      markets: [{ entity_id: 701, name: 'EuroCloud Corp', ticker: 'ECLD' }],
      opportunities: [],
      interrupts: [],
    };
    const moneyEl = dom.ensureEl('money-content', 'div');
    dom.ensureEl('money-markets-wrap', 'div');
    dom.ensureEl('money-planners-sub', 'div');
    const lifeTab = dom.ensureEl('tab-life', 'button');
    let navigatedLife = 0;
    lifeTab.addEventListener('click', () => { navigatedLife += 1; });

    // Confirm dialog auto-accept hook
    const cDlg = dom.ensureEl('dlg-confirm', 'dialog');
    dom.ensureEl('dlg-confirm-title', 'strong');
    dom.ensureEl('dlg-confirm-body', 'p');
    const cOk = dom.ensureEl('btn-confirm-ok', 'button');
    dom.ensureEl('btn-confirm-cancel', 'button');
    dom.ensureEl('btn-confirm-cancel-x', 'button');
    cDlg.showModal = () => { cDlg.open = true; setTimeout(() => cOk.click(), 0); };

    const views = {
      businesses: {
        meta: {
          tax_retainer_active: true,
          granted_patents_count: 1,
          granted_patents: [{ id: 'pat-1', title: 'Quantum Battery', sector_id: 'energy' }],
          owned_commercial_properties: [{ entity_id: 801, name: 'Manchester Office Suite', city_name: 'Manchester' }],
          heir_candidates: [{ entity_id: 601, name: 'Sofia Moretti', relation: 'Daughter' }],
          investor_contacts: [{ entity_id: 501, name: 'Elena Venture Partner' }],
        },
        items: [
          {
            entity_id: 101,
            name: 'Apex Cloud Systems',
            archetype: 'saas_digital',
            archetype_text: 'SaaS / Digital',
            sector: 'tech',
            city: 'Manchester',
            funding_stage: 'Series A',
            founder_equity_bps: 7600,
            headcount: 18,
            max_headcount: 30,
            pricing_lever: 0,
            pricing_locked: false,
            marketing_lever: 0.15,
            reinvest_lever: 0.35,
            rd_alloc_bps: 1000,
            dividend_payout_bps: 2000,
            executive_role: 'founder_ceo',
            has_gm: false,
            is_public: true,
            ticker: 'APXC',
            can_proxy_fight: true,
            can_lbo: true,
            cash: M(28400000),
            payroll: M(3840000),
            owner_equity: M(100000000),
            revenue: M(9240000),
            trailing_ebitda: M(3000000),
            debt: M(21000000),
            debt_tranches_count: 1,
            debt_tranches: [{ tranche_id: 'tr-1', remaining: M(21000000), annual_rate_pct: 4.8, remaining_months: 36 }],
            rd_programs: [{ kind: 'rd_efficiency', kind_label: 'Process Efficiency', progress_months: 4, total_months: 12, completed: false }],
          },
          {
            entity_id: 102,
            name: 'Bistro Lumiere',
            archetype: 'hospitality_venue',
            archetype_text: 'Hospitality',
            sector: 'consumer',
            city: 'Milan',
            headcount: 10,
            max_headcount: 30,
            is_hospitality: true,
            can_expand_venue: true,
            venue_count: 2,
            star_rating: '4.6',
            hygiene_score: 91,
            reputation_score: 84,
            expand_venue_cost: M(8000000),
            owner_equity: M(42050000),
            revenue: M(2600000),
            trailing_ebitda: M(480000),
            debt: M(0),
          },
        ],
      },
    };

    renderMoneyGroup('businesses', {}, state.bundle.markets, views, null, onApply);
    assert.match(moneyEl.innerHTML, /Business Portfolio/);
    assert.match(moneyEl.innerHTML, /Owner Equity/);
    assert.match(moneyEl.innerHTML, /Monthly Revenue/);
    assert.match(moneyEl.innerHTML, /Trailing EBITDA/);
    assert.match(moneyEl.innerHTML, /Corporate Debt/);
    assert.match(moneyEl.innerHTML, /Tax Advisor: On/);
    assert.equal(state.selectedBusinessId, 101);
    assert.equal(state.bizCockpitTab, 'ops');

    // Offshore transfer converts Display EUR (fx 0.8 EUR/USD) -> USD minor units
    moneyEl.querySelector('[data-biz-global="offshore_transfer"]').click();
    await flush();
    const offFoot = dom.documentObj.getElementById('dlg-offshore-transfer-foot');
    offFoot.querySelector('#dlg-offshore-transfer-submit').click();
    await flush();
    const offCall = calls.find((c) => c.cmd === 'offshore_transfer');
    assert.ok(offCall);
    assert.equal(offCall.payload.amount_usd, 3125000, '25,000 EUR / 0.8 = 31,250 USD = 3125000 minor');

    // Spinout Deep-Tech opens patent picker when granted_patents present
    moneyEl.querySelector('[data-biz-global="spinout_deep_tech"]').click();
    await flush();
    const spFoot = dom.documentObj.getElementById('dlg-spinout-deeptech-foot');
    assert.ok(spFoot);
    spFoot.querySelector('#btn-spinout-submit').click();
    await flush();
    const spCall = calls.find((c) => c.cmd === 'spinout_deep_tech');
    assert.equal(spCall.payload.patent_id, 'pat-1');
    assert.equal(spCall.payload.seed_capital, 4000000, '50,000 EUR / 1.25 = 40,000 GBP = 4000000 minor');

    // Tab 1 (Operations): stepper, pricing, role, R&D/dividends, premises, buy CRE
    moneyEl.querySelector('[data-biz-hc-delta="1"]').click();
    moneyEl.querySelector('[data-biz-pricing="0.1"]').click();
    moneyEl.querySelector('[data-biz-role="exec_chair"]').click();
    moneyEl.querySelector('#biz-op-rd').value = '15';
    moneyEl.querySelector('#biz-op-rd').dispatchEvent('input');
    moneyEl.querySelector('#btn-biz-op-apply').click();
    await flush();
    assert.ok(calls.some((c) => c.cmd === 'set_business_levers' && c.payload.headcount === 19 && c.payload.pricing_lever === 0.1));
    assert.ok(calls.some((c) => c.cmd === 'modern:cmd:set_corporate_governance' && c.payload.executive_role === 'exec_chair' && c.payload.rd_alloc_bps === 1500));

    moneyEl.querySelector('#btn-biz-assign-premises').click();
    assert.deepEqual(calls.at(-1), { cmd: 'assign_business_premises', payload: { business_id: 101, property_id: 801 } });
    moneyEl.querySelector('#btn-biz-buy-cre').click();
    assert.equal(navigatedLife, 1);

    // Tab 2 (Capital & Debt): inject, debt, repay, refinance, round, pitch, buyback, SPO
    moneyEl.querySelector('[data-biz-cockpit-tab="capital"]').click();
    assert.equal(state.bizCockpitTab, 'capital');
    moneyEl.querySelector('#btn-biz-cap-inject').click();
    assert.deepEqual(calls.at(-1), { cmd: 'inject_business_capital', payload: { business_id: 101, amount: 2000000 } });
    moneyEl.querySelector('#btn-biz-cap-debt').click();
    assert.deepEqual(calls.at(-1), { cmd: 'take_business_debt', payload: { business_id: 101, amount: 4000000 } });
    moneyEl.querySelector('[data-biz-refi-tranche="tr-1"]').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:refinance_business_debt', payload: { business_id: 101, tranche_id: 'tr-1', new_term_months: 36 } });
    moneyEl.querySelector('[data-biz-repay-tranche="tr-1"]').click();
    await flush();
    dom.documentObj.getElementById('dlg-repay-biz-debt-foot').querySelector('#dlg-repay-biz-debt-submit').click();
    await flush();
    assert.equal(calls.at(-1).cmd, 'modern:cmd:repay_business_debt');
    assert.equal(calls.at(-1).payload.source, 'business_cash');
    moneyEl.querySelector('#btn-biz-cap-round').click();
    assert.equal(calls.at(-1).cmd, 'raise_funding_round');
    moneyEl.querySelector('#btn-biz-cap-pitch').click();
    assert.deepEqual(calls.at(-1), { cmd: 'pitch_investor', payload: { investor_id: 501, sector_id: 'tech' } });
    moneyEl.querySelector('#btn-biz-cap-buyback').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:corporate_buyback', payload: { business_id: 101, amount: 4000000 } });
    moneyEl.querySelector('#btn-biz-cap-offering').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:secondary_offering', payload: { business_id: 101, issuance_bps: 1000 } });

    // Tab 3 (R&D & Venues)
    moneyEl.querySelector('[data-biz-cockpit-tab="rd"]').click();
    moneyEl.querySelector('[data-biz-launch-rd="rd_breakthrough_ip"]').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:launch_rd_program', payload: { business_id: 101, kind: 'rd_breakthrough_ip' } });

    // Tab 4 (Growth & M&A)
    moneyEl.querySelector('[data-biz-cockpit-tab="growth"]').click();
    moneyEl.querySelector('#btn-biz-gr-sub').click();
    assert.equal(calls.at(-1).cmd, 'open_foreign_subsidiary');
    moneyEl.querySelector('#btn-biz-gr-franchise').click();
    assert.equal(calls.at(-1).cmd, 'launch_franchise_network');
    moneyEl.querySelector('#btn-biz-gr-cofounder').click();
    assert.deepEqual(calls.at(-1), { cmd: 'recruit_cofounder', payload: { business_id: 101, person_id: 901, equity_bps: 1500 } });
    moneyEl.querySelector('#btn-biz-gr-acquire').click();
    assert.equal(calls.at(-1).cmd, 'acquire_firm');
    moneyEl.querySelector('#btn-biz-gr-proxy').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:launch_proxy_fight', payload: { business_id: 101 } });
    moneyEl.querySelector('#btn-biz-gr-lbo').click();
    assert.deepEqual(calls.at(-1), { cmd: 'modern:cmd:take_private_lbo', payload: { business_id: 101, leverage_pct: 50 } });

    // Tab 5 (IPO & Exit)
    moneyEl.querySelector('[data-biz-cockpit-tab="exit"]').click();
    moneyEl.querySelector('#btn-biz-ex-ipo').click();
    assert.deepEqual(calls.at(-1), { cmd: 'take_company_public', payload: { business_id: 101, secondary_sell_pct: 10 } });
    moneyEl.querySelector('#btn-biz-ex-assign-heir').click();
    assert.deepEqual(calls.at(-1), { cmd: 'assign_business_heir', payload: { business_id: 101, heir_id: 601 } });
    moneyEl.querySelector('#btn-biz-ex-handover').click();
    assert.deepEqual(calls.at(-1), { cmd: 'handover_business', payload: { business_id: 101 } });
    moneyEl.querySelector('#btn-biz-ex-exit').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'exit_business', payload: { business_id: 101 } });

    // Switching Venture Selector card immediately switches active cockpit to Bistro Lumiere (102)
    moneyEl.querySelector('[data-biz-select="102"]').click();
    assert.equal(state.selectedBusinessId, 102);
    assert.ok(moneyEl.querySelector('#hospitality-ops-panel'));
    assert.ok(moneyEl.querySelector('[data-open-hosp-modal="102"]'));
    moneyEl.querySelector('[data-expand-venue="102"]').click();
    assert.deepEqual(calls.at(-1), { cmd: 'expand_venue_location', payload: { business_id: 102 } });
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v480 Found New Business Modal: archetype picker, Display Currency FX conversion & #dlg-save-load data-currency', async () => {
  dom.reset();
  const prevWasm = globalThis.birthseedWasmRPC;
  const rpcLog = [];
  const mockBundle = {
    overview: {
      city_id: 7,
      currency: 'GBP',
      display_currency_code: 'EUR',
      display_currency_symbol: '€',
      display_per_local_fx: 1.25,
      custom_nickname: 'Ace',
      custom_epitaph: 'Built to last.',
      full_name: 'Elena Moretti',
    },
    timelines: [],
  };
  globalThis.birthseedWasmRPC = (req) => {
    const parsed = JSON.parse(req);
    rpcLog.push(parsed);
    if (parsed.method === 'query.workstation_bundle' || parsed.method === 'workstation.bundle') {
      return JSON.stringify({ result: mockBundle });
    }
    if (parsed.method === 'timeline.list') {
      return JSON.stringify({
        result: {
          active_timeline_id: 'tl1',
          timelines: [{ id: 'tl1', name: 'Main', character_name: 'Abebe', city: 'Addis Ababa', country: 'Ethiopia', net_worth_display: 'Br0', year: 2030, month: 4 }],
        },
      });
    }
    return JSON.stringify({ result: { ok: true, valid: true } });
  };

  try {
    state.lang = 'en';
    state.displayCurrency = 'eur';
    state.bundle = mockBundle;
    state.domainViews = {
      businesses: {
        meta: {
          available_archetypes: [
            { id: 'saas_digital', name: 'SaaS / Digital', description: 'High margin', sectors: ['tech', 'finance'], default_sector: 'tech', min_seed_minor: 1000000, init_headcount: 3, eligible: true },
            { id: 'private_practice', name: 'Private Practice', description: 'Licensed', sectors: ['legal', 'healthcare'], default_sector: 'legal', min_seed_minor: 1500000, init_headcount: 1, license_tag: 'bar_admitted', eligible: true },
          ],
        },
      },
    };

    for (const id of [
      'dlg-business-launch', 'biz-launch-archetypes', 'biz-launch-sector', 'biz-launch-capital',
      'biz-launch-presets', 'biz-launch-fx-note', 'biz-launch-gm', 'biz-launch-preview',
      'biz-launch-error', 'lbl-biz-launch-capital', 'btn-biz-launch-submit',
      'dlg-save-load', 'save-load-body', 'dlg-identity', 'id-nickname-input', 'id-epitaph-input', 'id-fullname-en', 'id-fullname-ru', 'id-modal-error',
    ]) {
      dom.ensureEl(id, id.startsWith('dlg-') ? 'dialog' : (id.includes('sector') ? 'select' : 'div'));
    }

    openBusinessLaunchModal();
    await flush();
    const archGrid = dom.documentObj.getElementById('biz-launch-archetypes');
    assert.equal(archGrid.querySelectorAll('[data-biz-archetype]').length, 2);
    archGrid.querySelector('[data-biz-archetype="private_practice"]').click();
    await flush();
    const presetBtn = dom.documentObj.getElementById('biz-launch-presets').querySelector('[data-biz-launch-preset]');
    assert.ok(presetBtn, 'Launch modal renders quick seed presets');
    presetBtn.click();
    await flush();
    const capEl = dom.documentObj.getElementById('biz-launch-capital');
    capEl.value = '25000';
    await submitBusinessLaunchForm();
    const qCall = rpcLog.find((r) => r.method === 'sim.queue_action' && r.params.type === 'start_business');
    assert.ok(qCall);
    assert.equal(qCall.params.payload.archetype, 'private_practice');
    assert.equal(qCall.params.payload.license_tag, 'bar_admitted');
    assert.equal(qCall.params.payload.seed_capital, 2000000, '25,000 EUR / 1.25 = 20,000 GBP = 2000000 local minor');

    // Fallback 11-archetype grid when meta.available_archetypes is not yet hydrated
    state.domainViews = {};
    openBusinessLaunchModal();
    await flush();
    assert.equal(archGrid.querySelectorAll('[data-biz-archetype]').length, 11);

    // #dlg-save-load annotates net worth span with data-currency="1"
    await openSaveLoadModal();
    rerenderSaveLoadModal();
    const slBody = dom.documentObj.getElementById('save-load-body');
    const ccySpans = slBody.querySelectorAll('[data-currency="1"]');
    assert.ok(ccySpans.length >= 1, 'Save/Load net worth span must carry data-currency="1"');

    // #dlg-identity pre-populates nickname, epitaph, and legal name
    openIdentityModal();
    assert.equal(dom.documentObj.getElementById('id-nickname-input').value, 'Ace');
    assert.equal(dom.documentObj.getElementById('id-epitaph-input').value, 'Built to last.');
    assert.equal(dom.documentObj.getElementById('id-fullname-en').value, 'Elena Moretti');
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v480 world_modals (kitchen_foh_ratio, accompany_family/partner_plan/naturalization/ICT/crisis, will) & Autopilot domains', async () => {
  dom.reset();
  const prevWasm = globalThis.birthseedWasmRPC;
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  globalThis.birthseedWasmRPC = (req) => {
    const parsed = JSON.parse(req);
    if (parsed.method === 'query.autopilot') {
      return JSON.stringify({
        result: {
          meta: {
            enabled: true,
            preset: 'ambitious',
            domain_career: true,
            domain_finance: false,
            domain_romance: true,
            domain_social: false,
            domain_health: true,
          },
        },
      });
    }
    return JSON.stringify({ result: { ok: true } });
  };

  try {
    state.lang = 'en';
    state.actionsHubData = {
      items: [
        { cmd_type: 'request_ict', available: true },
        { cmd_type: 'appeal_deportation', available: true },
        { cmd_type: 'attempt_defection', available: true },
      ],
    };

    // 1. Hospitality modal kitchen_foh_ratio slider
    const hDlg = dom.ensureEl('dlg-hospitality-modal', 'dialog');
    const hBody = dom.ensureEl('hospitality-modal-body', 'div');
    dom.ensureEl('dlg-hospitality-modal-title', 'strong');
    openHospitalityModal({ entity_id: 99, name: 'Bistro', kitchen_foh_ratio: 0.4, origin_cuisine_iso3: 'ITA' }, onApply);
    const ratioInp = hBody.querySelector('#hosp-foh-ratio');
    ratioInp.value = '0.65';
    ratioInp.dispatchEvent('input');
    hBody.querySelector('#btn-hosp-apply-ratio').click();
    await flush();
    assert.equal(calls.at(-1).cmd, 'set_restaurant_ops');
    assert.equal(calls.at(-1).payload.kitchen_foh_ratio, 0.65);

    // 2. Relocate modal: accompany_family, partner_plan, adopt_local_given_name, ICT, Crisis
    const rDlg = dom.ensureEl('dlg-relocate-country', 'dialog');
    const rBody = dom.ensureEl('relocate-country-modal-body', 'div');
    const rFoot = dom.ensureEl('relocate-country-modal-foot', 'div');
    dom.ensureEl('dlg-relocate-country-title', 'strong');
    openRelocateCountryModal(
      { iso3: 'DEU', country_name: 'Germany', visa_status: 'Permit held', cities: [{ def_id: 'berlin', name: 'Berlin' }] },
      {
        meta: { relocate_cities: [{ country_iso3: 'DEU', city_id: 42, def_id: 'berlin', name: 'Berlin', eligible_now: true }] },
        items: [
          { kind: 'work_visa', name: 'Work Visa', eligible: true, command_type: 'apply_visa' },
          { kind: 'naturalization', name: 'Citizenship', eligible: true, command_type: 'apply_naturalization' },
        ],
      },
      onApply,
    );
    assert.equal(rDlg.open, true);
    rBody.querySelector('#rel-accompany-family').checked = true;
    rBody.querySelector('#rel-partner-plan').value = 'long_distance';
    rBody.querySelector('[data-rel-city-id="42"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), {
      cmd: 'relocate',
      payload: { target_city_id: 42, accompany_family: true, partner_plan: 'long_distance' },
    });

    rBody.querySelector('[data-rel-visa-cmd="apply_visa"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), {
      cmd: 'apply_visa',
      payload: { target_iso3: 'DEU', kind: 'work_visa', accompany_family: true },
    });

    rBody.querySelector('#rel-adopt-local-name').checked = true;
    rBody.querySelector('#rel-adopted-given-en').value = 'Lukas';
    rBody.querySelector('[data-rel-visa-cmd="apply_naturalization"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), {
      cmd: 'apply_naturalization',
      payload: { target_iso3: 'DEU', adopt_local_given_name: true, adopted_given_en: 'Lukas' },
    });

    rBody.querySelector('#btn-rel-request-ict').click();
    await flush();
    assert.deepEqual(calls.at(-1), {
      cmd: 'request_ict',
      payload: { target_city_id: 42, accompany_family: true },
    });

    rBody.querySelector('[data-rel-crisis="appeal_deportation"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'appeal_deportation', payload: {} });

    // 3. Will modal: guardian_id, civil_will_opt_out, charity_share_bps
    const wDlg = dom.ensureEl('dlg-will-modal', 'dialog');
    const wBody = dom.ensureEl('will-modal-body', 'div');
    dom.ensureEl('dlg-will-modal-title', 'strong');
    openWillModal({
      meta: {
        will_preset: 'equal_family',
        civil_will_opt_out: false,
        charity_share_bps: 0,
        guardian_candidates: [{ entity_id: 777, name: 'Marco', relation: 'Brother' }],
      },
      items: [{ entity_id: 501, name: 'Elena', relation: 'Daughter' }],
    }, onApply);
    assert.equal(wDlg.open, true);
    wBody.querySelector('#est-guardian-id').value = '777';
    wBody.querySelector('#est-civil-will-opt-out').checked = true;
    wBody.querySelector('#est-charity-share').value = '25';
    wBody.querySelector('#btn-save-will-modal').click();
    await flush();
    assert.deepEqual(calls.at(-1), {
      cmd: 'set_will',
      payload: { preset: 'equal_family', guardian_id: 777, civil_will_opt_out: true, charity_share_bps: 2500 },
    });

    // 4. Per-domain Autopilot switches sync + toggleAutopilot payload
    for (const id of ['set-ap-dom-career', 'set-ap-dom-finance', 'set-ap-dom-romance', 'set-ap-dom-social', 'set-ap-dom-health']) {
      dom.ensureEl(id, 'input');
    }
    await refreshAutopilotStatus();
    assert.equal(dom.documentObj.getElementById('set-ap-dom-finance').checked, false);
    assert.equal(dom.documentObj.getElementById('set-ap-dom-social').checked, false);
    assert.equal(getAutopilotDomains().domain_career, true);

    setAutopilotDomains({ domain_health: false });
    const busCalls = [];
    registerActions({
      applyCommand: async (cmd, payload) => { busCalls.push({ cmd, payload }); return true; },
      renderAll: () => {},
    });
    await toggleAutopilot();
    assert.equal(busCalls.at(-1).cmd, 'toggle_autopilot');
    assert.equal(busCalls.at(-1).payload.domain_finance, false);
    assert.equal(busCalls.at(-1).payload.domain_health, false);
  } finally {
    stopAutoPlay(false);
    globalThis.birthseedWasmRPC = prevWasm;
    state.actionsHubData = null;
  }
});

test('v480 index.html & stitch_manifest.json contracts for Identity, Autopilot domains & Stitch refs', () => {
  const root = path.resolve(import.meta.dirname, '../..');
  const html = fs.readFileSync(path.join(root, 'internal/webui/assets/index.html'), 'utf8');
  for (const id of [
    'biz-launch-archetypes',
    'biz-launch-presets',
    'biz-launch-fx-note',
    'id-fullname-en',
    'id-fullname-ru',
    'btn-id-name-save',
    'id-epitaph-input',
    'btn-id-epitaph-save',
    'set-ap-dom-career',
    'set-ap-dom-finance',
    'set-ap-dom-romance',
    'set-ap-dom-social',
    'set-ap-dom-health',
  ]) {
    assert.ok(html.includes(`id="${id}"`), `index.html missing #${id}`);
  }
  const manifest = JSON.parse(fs.readFileSync(path.join(root, 'design/stitch_manifest.json'), 'utf8'));
  assert.ok(manifest.v2240CanonicalScreens.money_business_cockpit_obsidian);
  assert.equal(manifest.v2240CanonicalScreens.money_business_launch_modal_obsidian.screenId, '6a7b6a9991d34e22bdbb661a68cfd0d6');
  assert.ok(fs.existsSync(path.join(root, 'design/stitch_refs/money_business_cockpit_obsidian.html')));
  assert.ok(fs.existsSync(path.join(root, 'design/stitch_refs/money_business_launch_modal_obsidian.html')));
});
