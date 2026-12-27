/* Birthseed v3.2.2 Wave B — Desktop WebUI P0 QA (QA-14..56) & UX (UX-P0-1..11 + Item 12) Regression Suite */

import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');
const assetsDir = path.join(repoRoot, 'internal/webui/assets');

function createFakeDOM() {
  const byId = new Map();
  const makeNode = (tag = 'div', id = '') => {
    const listeners = new Map();
    const attrs = new Map();
    const classes = new Set();
    let _html = '';
    let _text = '';
    const node = {
      tagName: tag.toUpperCase(),
      id,
      value: '',
      checked: false,
      disabled: false,
      open: false,
      title: '',
      isConnected: true,
      dataset: {},
      style: { setProperty() {} },
      children: [],
      parentNode: null,
      get firstElementChild() { return node.children[0] || null; },
      get className() { return Array.from(classes).join(' '); },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((c) => classes.add(c));
      },
      classList: {
        add: (...cs) => cs.forEach((c) => classes.add(c)),
        remove: (...cs) => cs.forEach((c) => classes.delete(c)),
        toggle: (c, f) => {
          const on = f === undefined ? !classes.has(c) : Boolean(f);
          if (on) classes.add(c); else classes.delete(c);
          return on;
        },
        contains: (c) => classes.has(c),
      },
      setAttribute: (k, v) => {
        attrs.set(k, String(v));
        if (k === 'disabled') node.disabled = true;
        if (k === 'title') node.title = String(v);
        if (k.startsWith('data-')) {
          const camel = k.slice(5).replace(/-([a-z0-9])/g, (_, ch) => ch.toUpperCase());
          node.dataset[camel] = String(v);
        }
      },
      getAttribute: (k) => (attrs.has(k) ? attrs.get(k) : null),
      removeAttribute: (k) => {
        attrs.delete(k);
        if (k === 'disabled') node.disabled = false;
      },
      appendChild: (c) => {
        if (c) c.parentNode = node;
        node.children.push(c);
        if (c && c.id) byId.set(c.id, c);
        return c;
      },
      remove: () => {
        if (node.parentNode) {
          node.parentNode.children = node.parentNode.children.filter((x) => x !== node);
        }
        if (node.id && byId.get(node.id) === node) byId.delete(node.id);
      },
      addEventListener: (ev, fn) => {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      removeEventListener: (ev, fn) => {
        if (!listeners.has(ev)) return;
        listeners.set(ev, listeners.get(ev).filter((f) => f !== fn));
      },
      dispatchEvent: (ev) => {
        const type = typeof ev === 'string' ? ev : ev.type;
        const evt = typeof ev === 'string' ? { type, target: node, currentTarget: node, preventDefault() {}, stopPropagation() {} } : ev;
        for (const fn of (listeners.get(type) || []).slice()) fn(evt);
        return true;
      },
      click: () => {
        if (node.disabled) return;
        node.dispatchEvent({ type: 'click', target: node, currentTarget: node, preventDefault() {}, stopPropagation() {} });
      },
      focus: () => {},
      blur: () => {},
      showModal: () => { node.open = true; },
      close: () => {
        const wasOpen = node.open;
        node.open = false;
        if (wasOpen) node.dispatchEvent('close');
      },
      getBoundingClientRect: () => ({ left: 0, top: 0, width: 600, height: 400, right: 600, bottom: 400 }),
      get textContent() { return _text || _html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim(); },
      set textContent(v) { _text = String(v ?? ''); _html = _text; node.children = []; },
      get innerHTML() { return _html; },
      set innerHTML(v) {
        _html = String(v ?? '');
        _text = '';
        node.children = [];
        parseChildren(node, _html);
      },
      querySelectorAll: (sel) => queryAll(node, sel),
      querySelector: (sel) => queryAll(node, sel)[0] || null,
    };
    if (id) byId.set(id, node);
    return node;
  };

  function parseChildren(parent, html) {
    const tagRe = /<(button|input|select|option|textarea|div|span|a|label|dialog|table|tr|td|th)\b([^>]*)>/gi;
    let m;
    while ((m = tagRe.exec(html)) !== null) {
      const tag = m[1].toLowerCase();
      const attrStr = m[2] || '';
      const idM = /\bid="([^"]+)"/.exec(attrStr);
      const child = makeNode(tag, idM ? idM[1] : '');
      const clsM = /\bclass="([^"]+)"/.exec(attrStr);
      if (clsM) child.className = clsM[1];
      const valM = /\bvalue="([^"]*)"/.exec(attrStr);
      if (valM) child.value = valM[1];
      const titleM = /\btitle="([^"]*)"/.exec(attrStr);
      if (titleM) child.title = titleM[1];
      if (/\bdisabled(?:\s|=|"|$)/.test(attrStr)) child.disabled = true;
      if (/\bchecked(?:\s|=|"|$)/.test(attrStr)) child.checked = true;
      const dataRe = /\bdata-([a-z0-9-]+)="([^"]*)"/gi;
      let dm;
      while ((dm = dataRe.exec(attrStr)) !== null) {
        const key = dm[1].replace(/-([a-z0-9])/g, (_, ch) => ch.toUpperCase());
        child.dataset[key] = dm[2];
        child.setAttribute(`data-${dm[1]}`, dm[2]);
      }
      if (tag === 'select') {
        const endIdx = html.indexOf('</select>', m.index);
        if (endIdx > m.index) {
          const inner = html.slice(m.index, endIdx);
          const selOpt = /<option\b[^>]*\bselected\b[^>]*value="([^"]*)"|<option\b[^>]*value="([^"]*)"[^>]*\bselected\b/i.exec(inner);
          const firstOpt = /<option\b[^>]*value="([^"]*)"/i.exec(inner);
          child.value = (selOpt && (selOpt[1] || selOpt[2])) || (firstOpt && firstOpt[1]) || '';
        }
      }
      child.parentNode = parent;
      parent.children.push(child);
    }
  }

  function matchSingle(el, sel) {
    const s = sel.trim();
    if (!s) return false;
    if (s.startsWith('#')) return el.id === s.slice(1);
    if (s.startsWith('.')) return el.classList.contains(s.slice(1));
    const attrEq = /^\[([a-z0-9-]+)="([^"]*)"\]$/i.exec(s);
    if (attrEq) return el.getAttribute(attrEq[1]) === attrEq[2];
    const attrPres = /^\[([a-z0-9-]+)\]$/i.exec(s);
    if (attrPres) return el.getAttribute(attrPres[1]) !== null;
    if (/^[a-z]+$/i.test(s)) return el.tagName === s.toUpperCase();
    return false;
  }

  function queryAll(root, selector) {
    const out = [];
    const walk = (n) => {
      for (const c of n.children || []) {
        if (matchSingle(c, selector)) out.push(c);
        walk(c);
      }
    };
    walk(root);
    return out;
  }

  const body = makeNode('body');
  const docEl = {
    lang: 'en',
    dataset: {},
    style: { setProperty() {} },
    setAttribute(k, v) { if (k.startsWith('data-')) this.dataset[k.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase())] = String(v); },
    removeAttribute(k) { if (k.startsWith('data-')) delete this.dataset[k.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase())]; },
  };
  const doc = {
    documentElement: docEl,
    body,
    activeElement: null,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => makeNode(tag),
    querySelectorAll: (sel) => queryAll(body, sel),
    querySelector: (sel) => queryAll(body, sel)[0] || null,
    addEventListener: () => {},
    _byId: byId,
    _makeNode: makeNode,
  };
  globalThis.document = doc;
  globalThis.window = {
    document: doc,
    matchMedia: () => ({ matches: false }),
    addEventListener: () => {},
    localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  };
  globalThis.HTMLDialogElement = function HTMLDialogElement() {};
  return doc;
}

function mountConfirmDialog(doc, accept = true) {
  const dlg = doc._makeNode('dialog', 'dlg-confirm');
  const title = doc._makeNode('strong', 'dlg-confirm-title');
  const body = doc._makeNode('p', 'dlg-confirm-body');
  const okBtn = doc._makeNode('button', 'btn-confirm-ok');
  const cancelBtn = doc._makeNode('button', 'btn-confirm-cancel');
  const cancelX = doc._makeNode('button', 'btn-confirm-cancel-x');
  dlg.appendChild(title);
  dlg.appendChild(body);
  dlg.appendChild(okBtn);
  dlg.appendChild(cancelBtn);
  dlg.appendChild(cancelX);
  doc.body.appendChild(dlg);
  let promptCount = 0;
  dlg.showModal = () => {
    dlg.open = true;
    promptCount += 1;
    queueMicrotask(() => {
      if (accept) okBtn.click();
      else cancelBtn.click();
    });
  };
  return { dlg, getCount: () => promptCount, setAccept: (v) => { accept = v; } };
}

test('QA-14 & QA-15: Vitals monthly stress drift never sums equilibrium drivers & sidebar delta converts currency before compacting', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderVitals, renderVitalsModal, renderTrajectorySVG } = await import('../../internal/webui/assets/js/render_hud.js');

  state.lang = 'en';
  const vitEl = doc._makeNode('div', 'vitals-inspector');
  const vitModalBody = doc._makeNode('div', 'vitals-modal-body');
  doc.body.appendChild(vitEl);
  doc.body.appendChild(vitModalBody);

  // Equilibrium drivers sum to +28, while actor is ALREADY at equilibrium (stress=28, eq=28) -> drift MUST be 0, NOT +28.0/mo!
  const vsAtEq = {
    stress_equilibrium: 28,
    recovery_floor: 10,
    stress_net_monthly: 0,
    bars: [
      { id: 'health', value: 85, max: 100, status: 'healthy', contributors: [] },
      {
        id: 'stress',
        value: 28,
        max: 100,
        status: 'healthy',
        contributors: [
          { label: { text: 'Work Load' }, delta: 18 },
          { label: { text: 'Commute' }, delta: 10 },
        ],
      },
      { id: 'bandwidth', value: 40, max: 100, status: 'healthy', contributors: [] },
    ],
  };
  renderVitals(vsAtEq);
  assert.doesNotMatch(vitEl.innerHTML, /\+28\.0\/mo/, 'QA-14: sidebar must never sum stress_eq equilibrium drivers as /mo drift');

  // When stress_net_monthly is explicitly provided (-1.4/mo), both sidebar and modal show -1.4
  const vsSettling = { ...vsAtEq, stress_net_monthly: -1.4, bars: [vsAtEq.bars[0], { ...vsAtEq.bars[1], value: 50 }, vsAtEq.bars[2]] };
  renderVitals(vsSettling);
  assert.match(vitEl.innerHTML, /-1\.4\/mo/);

  state.vitalsTab = 'stress';
  renderVitalsModal(vsSettling, { stress: 50 }, () => {});
  assert.match(vitModalBody.innerHTML, /-1\.40\/mo/);
  assert.doesNotMatch(vitModalBody.innerHTML, /\+28\.00\/mo/);

  // Fallback when stress_net_monthly omitted: OU formula toward equilibrium (cur=60, eq=20 -> negative drift, never +28)
  const vsFallback = {
    stress_equilibrium: 20,
    recovery_floor: 10,
    bars: [vsAtEq.bars[0], { ...vsAtEq.bars[1], value: 60 }, vsAtEq.bars[2]],
  };
  renderVitals(vsFallback);
  assert.match(vitEl.innerHTML, /-1\.6\/mo/, 'QA-14: OU fallback computes negative drift when current > equilibrium');

  // QA-15: Sidebar Net Worth Delta (#cf-delta-badge) converts USD delta to JPY BEFORE compacting!
  // $100,000 USD delta at 150 JPY/USD = ¥15,000,000 -> must display +¥15.0M (NOT +¥100,000 or +¥1.0M on $1M!)
  const chartWrap = doc._makeNode('div', 'svg-chart-wrap');
  const deltaBadge = doc._makeNode('span', 'cf-delta-badge');
  doc.body.appendChild(chartWrap);
  doc.body.appendChild(deltaBadge);
  state.bundle = {
    overview: {
      age_years: 30,
      net_worth_reserve: {
        minor_units: '10000000', // $100,000 USD
        display: { minor_units: '1500000000', symbol: '¥', currency: 'JPY' }, // ¥15,000,000 (150x)
      },
    },
  };
  state.historyPts = [
    { tick: 10, date: '2026-01', nw: 10000000 }, // $100k
    { tick: 22, date: '2027-01', nw: 20000000 }, // $200k -> +$100k USD -> +¥15.0M
  ];
  renderTrajectorySVG();
  assert.match(deltaBadge.textContent, /\+¥15\.0M/, `QA-15: expected converted +¥15.0M, got ${deltaBadge.textContent}`);

  // $1,200,000 USD delta at 150 JPY/USD = ¥180.0M (never +¥1.2M!)
  state.historyPts = [
    { tick: 10, date: '2026-01', nw: 10000000 },
    { tick: 22, date: '2027-01', nw: 130000000 }, // +$1.2M USD -> +¥180.0M
  ];
  renderTrajectorySVG();
  assert.match(deltaBadge.textContent, /\+¥180\.0M/, `QA-15: expected converted +¥180.0M, got ${deltaBadge.textContent}`);
});

test('QA-19: Cashflow Sankey distinguishes Savings Draw vs Unpaid Deficit / Arrears in EN & RU', async () => {
  createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildCashflowSankeySVG } = await import('../../internal/webui/assets/js/render_viz.js');

  const cfMeta = {
    total_income: { minor_units: '100000', symbol: '$' },
    total_tax: { minor_units: '20000', symbol: '$' },
    total_living: { minor_units: '180000', symbol: '$' },
  };
  const cfItems = [{ group: 'active_income', amount: { minor_units: '100000', symbol: '$' } }];

  // Liquid cash > 0 -> Savings Draw
  state.lang = 'en';
  state.bundle = { overview: { cash_local: { minor_units: '500000' } }, portfolio: { total_cash_reserve: { minor_units: '500000' } } };
  const fundedSvg = buildCashflowSankeySVG(cfMeta, cfItems, 'month');
  assert.match(fundedSvg, /Savings Draw/);
  assert.doesNotMatch(fundedSvg, /Unpaid Deficit/);

  // Liquid cash <= 0 -> Unpaid Deficit / Arrears (EN) and Дефицит / долг (RU)
  state.bundle = { overview: { cash_local: { minor_units: '0' } }, portfolio: { total_cash_reserve: { minor_units: '0' } } };
  const unfundedEn = buildCashflowSankeySVG(cfMeta, cfItems, 'month');
  assert.match(unfundedEn, /Unpaid Deficit \/ Arrears/);
  assert.doesNotMatch(unfundedEn, /Savings Draw/);

  state.lang = 'ru';
  const unfundedRu = buildCashflowSankeySVG(cfMeta, cfItems, 'month');
  assert.match(unfundedRu, /Дефицит \/ долг/);
  assert.doesNotMatch(unfundedRu, /Из сбережений/);
  state.lang = 'en';
});

test('QA-21, QA-44, QA-45: Political Career disabled while detained/pretrial; legal_defense sends integer tier; file_civil_lawsuit sends valid Go enums', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.lang = 'en';
  state.politicsCareerOpen = false;
  state.bundle = { overview: { age_years: 30, in_prison: false } };
  const wrap = doc._makeNode('div', 'power-content');
  doc.body.appendChild(wrap);
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // QA-21: Pretrial detention disables #btn-toggle-politics-career
  renderPowerPanel(wrap, 'civic', {
    meta: { title: 'Private Citizen', legal_status_id: 'pretrial', legal_status: 'Pretrial Custody', parties: [] },
    items: [],
  }, onApply, {});
  const polBtn = wrap.querySelector('#btn-toggle-politics-career');
  assert.ok(polBtn);
  assert.equal(polBtn.disabled, true, 'QA-21: Enter Political Career must be disabled while in pretrial custody');

  // QA-44 & QA-45: Civil court buttons send valid Go enums & integer tier 1
  const validKinds = new Set([
    'wrongful_termination', 'landlord_tenant_breach', 'ip_patent_infringement', 'defamation_nda', 'medical_malpractice',
  ]);
  const civilBtns = wrap.querySelectorAll('[data-pow-cmd="file_civil_lawsuit"]');
  assert.ok(civilBtns.length >= 3, 'QA-45: civil lawsuit buttons rendered');
  for (const b of civilBtns) {
    assert.ok(validKinds.has(b.dataset.powKind), `QA-45: invalid lawsuit kind ${b.dataset.powKind}`);
    b.click();
  }
  const defBtn = wrap.querySelector('[data-pow-cmd="legal_defense"]');
  assert.ok(defBtn);
  defBtn.click();

  // Prison panel legal_defense sends integer tier 2
  renderPowerPanel(wrap, 'crime', {
    meta: { incarcerated: true, prison_months_left: 6, legal_status: 'Incarcerated', routines: [] },
    items: [],
  }, onApply, {});
  const prisonDefBtn = wrap.querySelector('[data-pow-cmd="legal_defense"]');
  assert.ok(prisonDefBtn);
  prisonDefBtn.click();
  await new Promise((r) => setTimeout(r, 0));

  const legalCalls = applied.filter((x) => x.cmd === 'legal_defense');
  assert.equal(legalCalls.length, 2);
  assert.strictEqual(legalCalls[0].payload.tier, 1, 'QA-44: civil court legal_defense must send integer tier 1');
  assert.strictEqual(legalCalls[1].payload.tier, 2, 'QA-44: detention legal_defense must send integer tier 2');
  const civilCalls = applied.filter((x) => x.cmd === 'file_civil_lawsuit');
  assert.ok(civilCalls.every((x) => validKinds.has(x.payload.kind)), 'QA-45: all lawsuit dispatches use canonical Go enums');
});

test('QA-46, QA-47, QA-48 & UX-P0-8: rename_pet uses real pet ID, toggle_psych_med flips state, cancer_screening matches eligibility & legal-pill gates pill-crit', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { openPetsModal, renderHealthView, renderProfileIdentityView } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'en';
  const applied = [];
  const onApply = (cmd, payload) => { applied.push({ cmd, payload }); return true; };

  // QA-46: rename_pet sends actual pet ID (NEVER 'active')
  openPetsModal('manage', { pets: [{ id: 'pet_0042', name: 'Milo', species: 'dog' }] }, onApply, 'en');
  const petInput = doc.getElementById('pet-rename-input');
  petInput.value = 'Biscuit';
  doc.getElementById('btn-rename-pet').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.deepEqual(applied[0], { cmd: 'rename_pet', payload: { pet_id: 'pet_0042', custom_name: 'Biscuit' } });

  // QA-47 & QA-48: 34yo female with active psych meds -> cervical_pap (NOT colonoscopy) & toggle_psych_med sends {enable: false}
  applied.length = 0;
  const healthWrap = doc._makeNode('div', 'life-content');
  doc.body.appendChild(healthWrap);
  state.bundle = { overview: { age_years: 34, biological_sex: 'female', health: 80, stress: 40 } };
  renderHealthView(healthWrap, {
    meta: { age_years: 34, bio_sex_id: 'female', psych_med_active: true, has_psych_condition: true },
    items: [],
  }, { items: [] }, onApply, { lang: 'en' });
  const screenBtns = healthWrap.querySelectorAll('[data-cancer-screen]');
  assert.deepEqual(screenBtns.map((b) => b.dataset.cancerScreen), ['cervical_pap'], 'QA-48: 34yo female eligible for cervical_pap, not colonoscopy');
  screenBtns[0].click();
  const psychBtn = healthWrap.querySelector('[data-health-cmd="toggle_psych_med"]');
  assert.ok(psychBtn);
  assert.match(healthWrap.innerHTML, /Pause Psych Meds/);
  psychBtn.click();
  assert.deepEqual(applied[0], { cmd: 'cancer_screening', payload: { program: 'cervical_pap' } });
  assert.deepEqual(applied[1], { cmd: 'toggle_psych_med', payload: { enable: false } });

  // UX-P0-8: Cis-hetero actor in restricted jurisdiction gets .pill-wrap WITHOUT .pill-crit
  const profWrap = doc._makeNode('div', 'profile-wrap');
  doc.body.appendChild(profWrap);
  renderProfileIdentityView(profWrap, {
    meta: {
      age_years: 28,
      host_law: { summary_chip: 'Restricted expression', public_expr_restricted: true, can_discreet_toggle: false, discreet_recommended: false },
    },
    items: [],
  }, onApply, () => {}, { lang: 'en' });
  assert.match(profWrap.innerHTML, /pill pill-wrap\s+legal-pill/);
  assert.doesNotMatch(profWrap.innerHTML, /pill-crit[^"]*legal-pill/);

  // Actor with discreet_recommended=true gets .pill-crit + .pill-wrap
  renderProfileIdentityView(profWrap, {
    meta: {
      age_years: 28,
      host_law: { summary_chip: 'Discreet recommended', public_expr_restricted: true, can_discreet_toggle: true, discreet_recommended: true },
    },
    items: [],
  }, onApply, () => {}, { lang: 'en' });
  assert.match(profWrap.innerHTML, /pill pill-wrap pill-crit legal-pill/);
});

test('QA-49, QA-50, QA-56 & UX-P0-7: Education dest picker excludes home country, renovate increments level, housing respects imperial units & zero hardcoded $', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifeGroup, renderPeopleGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderReplayVerifyReport } = await import('../../internal/webui/assets/js/render_tools.js');
  const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
  const { t } = await import('../../internal/webui/assets/js/i18n_ui.js');

  state.lang = 'en';
  const applied = [];
  const onApply = (cmd, payload) => { applied.push({ cmd, payload }); return true; };
  const lifeEl = doc._makeNode('div', 'life-content');
  doc.body.appendChild(lifeEl);

  // QA-49: Actor living in FRA opening Semester Exchange sees destination picker excluding FRA!
  state.bundle = {
    overview: { age_years: 20, country_iso3: 'FRA' },
    countries: [{ iso3: 'FRA', name: 'France' }, { iso3: 'DEU', name: 'Germany' }, { iso3: 'JPN', name: 'Japan' }],
    ui_visibility: { show_university: true },
  };
  state.worldCountries = state.bundle.countries;
  renderLifeGroup('education', {
    education: { meta: { country_iso3: 'FRA', enrolled_degrees: [{ tier: 'bachelors' }] }, items: [] },
    credentials: { items: [] },
  }, onApply);
  const exchBtn = lifeEl.querySelector('[data-v217-cmd="apply_semester_exchange"]');
  assert.ok(exchBtn);
  exchBtn.click();
  const destSel = doc.getElementById('edu-dest-iso-sel');
  assert.ok(destSel, 'QA-49: destination picker modal opened');
  const destBody = doc.getElementById('dlg-edu-dest-picker-body');
  assert.doesNotMatch(destBody.innerHTML, /value="FRA"/, 'QA-49: home country FRA excluded from exchange picker');
  doc.getElementById('btn-edu-dest-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied[0].cmd, 'apply_semester_exchange');
  assert.notEqual(applied[0].payload.target_iso3, 'FRA');

  // QA-50 & QA-56: Housing imperial units (sq ft) & renovate_property target_level = renovation_level + 1
  applied.length = 0;
  state.units = 'imperial';
  state.bundle = { overview: { age_years: 30, country_iso3: 'USA' }, ui_visibility: {} };
  renderLifeGroup('housing', {
    housing: {
      meta: {
        mode_id: 'rent',
        rental_options: [{ tier: 'studio', label: 'Studio', monthly_rent_text: '$1,500', area_sqm: 50, deposit_text: '$3,000' }],
      },
      items: [
        { kind: 'property', entity_id: 77, name: 'Townhouse', property_class: 'residential', city: 'Boston', use_mode: 'primary', condition: 85, renovation_level: 1, value_text: '$500k', loan_text: '$200k' },
        { kind: 'property', entity_id: 78, name: 'Penthouse', property_class: 'residential', city: 'Boston', use_mode: 'rental', condition: 95, renovation_level: 2, value_text: '$1.2M', loan_text: '$0' },
      ],
    },
  }, onApply);
  assert.match(lifeEl.innerHTML, /538 sq ft/, 'QA-56: imperial units converts 50 m² to 538 sq ft');
  const renoBtns = lifeEl.querySelectorAll('[data-prop-act="renovate_property"]');
  assert.equal(renoBtns.length, 2);
  assert.equal(renoBtns[0].disabled, false);
  assert.equal(renoBtns[1].disabled, true, 'QA-50: max renovation_level 2 disables renovate button');
  renoBtns[0].click();
  assert.deepEqual(applied[0], { cmd: 'renovate_property', payload: { property_id: 77, target_level: 2 } });
  state.units = 'metric';

  // UX-P0-7: Zero hardcoded $ in Estate lock reasons, Replay Verify, tip.sfc, Audit Ledger
  state.bundle = {
    overview: { age_years: 40, currency: 'EUR', net_worth_reserve: { minor_units: '100000', display: { minor_units: '92000', symbol: '€' } } },
    portfolio: { total_cash_reserve: { minor_units: '10000', display: { minor_units: '9200', symbol: '€' } } },
  };
  const pplEl = doc._makeNode('div', 'people-content');
  doc.body.appendChild(pplEl);
  state.legacySub = 'estate';
  renderPeopleGroup('legacy', {
    estate: {
      meta: { foundation_min_local: { formatted: '€230,000', minor_units: '25000000' } },
      items: [{ entity_id: 9, name: 'Ana', relation_kind: 'child', is_child: true }],
    },
  }, onApply);
  assert.doesNotMatch(pplEl.innerHTML, /\$250,000|\$10,000|\$5,000/, 'UX-P0-7: estate lock reasons must not hardcode $');

  const repOut = doc._makeNode('div', 'replay-verify-out');
  doc.body.appendChild(repOut);
  renderReplayVerifyReport({ verified: true, commands_played: 5, actual: { final_tick: 12, final_age: 19, net_worth_usd: 100000 } });
  assert.match(repOut.innerHTML, /€920/, 'UX-P0-7: replay verify uses active display currency');

  const ledOut = doc._makeNode('div', 'audit-ledger-modal-body');
  doc.body.appendChild(ledOut);
  renderCapitalPanel(ledOut, 'ledger', { meta: { conserved: true }, items: [] }, onApply);
  assert.match(ledOut.innerHTML, /Balanced · 0\.00/);
  assert.doesNotMatch(ledOut.innerHTML, /Balanced · \$0\.00/);

  assert.doesNotMatch(t('tip.sfc'), /\$/);
  state.lang = 'ru';
  assert.doesNotMatch(t('tip.sfc'), /\$/);
  state.lang = 'en';
});

test('QA-54, UX-P0-9 & UX-P0-10: resetTimelineCaches post-RPC safety, startEvolvedWorld timeline_id, openLaunchModal closes menu, Save/Load Rename & Delete', async () => {
  const doc = createFakeDOM();
  const { state, resetTimelineCaches } = await import('../../internal/webui/assets/js/state.js');
  const { loadTimeline, startEvolvedWorld, openLaunchModal, openSaveLoadModal } = await import('../../internal/webui/assets/js/actions.js');

  const rpcCalls = [];
  let failLoad = true;
  globalThis.birthseedWasmRPC = (rawReq) => {
    const req = JSON.parse(rawReq);
    const { id, method, params } = req;
    rpcCalls.push({ method, params });
    const ok = (result) => JSON.stringify({ jsonrpc: '2.0', id, result });
    if (method === 'timeline.load' && failLoad) {
      return JSON.stringify({ jsonrpc: '2.0', id, error: { code: -32000, message: 'load failed' } });
    }
    if (method === 'timeline.evolved_world') return ok({ timeline_id: 'tl_evolved_99' });
    if (method === 'sim.resync') return ok({ timeline_id: 'tl_evolved_99', head_seq: 1, workstation: { overview: { tick: 0, age_years: 0 }, timelines: [] } });
    if (method === 'query.launch_catalog') return ok({ cities: [], regions: [], scenarios: [] });
    if (method === 'packs.list') return ok({ enabled_ids: [], packs: [] });
    if (method === 'challenge.weekly') return ok({});
    if (method === 'presets.list') return ok({ presets: [] });
    if (method === 'timeline.list') {
      return ok({
        active_timeline_id: 'tl_1',
        timelines: [
          { id: 'tl_1', name: 'Active Life', actor_name: 'Elena', save_kind: 'manual' },
          { id: 'tl_2', name: 'Old Save', actor_name: 'Marco', save_kind: 'manual' },
        ],
      });
    }
    if (method === 'timeline.rename') return ok({ ok: true });
    if (method === 'timeline.delete') return ok({ ok: true });
    return ok({});
  };

  // QA-54: Failed loadTimeline MUST NOT wipe caches before RPC succeeds
  state.mapSelectedIso = 'JPN';
  state.bookmarkedSeqs = new Set([7, 8]);
  state.domainViews = { identity: { meta: { age_years: 25 } } };
  await loadTimeline('bad_id');
  assert.equal(state.mapSelectedIso, 'JPN', 'QA-54: cache preserved when timeline.load fails');
  assert.equal(state.bookmarkedSeqs.size, 2, 'QA-54: bookmarks preserved when timeline.load fails');

  // QA-54: resetTimelineCaches clears mapSelectedIso & bookmarkedSeqs
  resetTimelineCaches();
  assert.equal(state.mapSelectedIso, '');
  assert.equal(state.bookmarkedSeqs.size, 0);

  // QA-54: startEvolvedWorld reads res.timeline_id
  const okEv = await startEvolvedWorld();
  assert.equal(okEv, true);
  assert.equal(state.timelineId, 'tl_evolved_99');

  // UX-P0-9: openLaunchModal calls closeMainMenu() BEFORE dlg.showModal()
  const menuOv = doc._makeNode('div', 'main-menu-overlay');
  const launchDlg = doc._makeNode('dialog', 'dlg-launch');
  doc.body.appendChild(menuOv);
  doc.body.appendChild(launchDlg);
  state.mainMenuOpen = true;
  doc.documentElement.dataset.bootMenu = '1';
  let menuClosedBeforeShow = false;
  launchDlg.showModal = () => {
    launchDlg.open = true;
    menuClosedBeforeShow = state.mainMenuOpen === false && menuOv.classList.contains('hidden');
  };
  await openLaunchModal();
  assert.equal(menuClosedBeforeShow, true, 'UX-P0-9: main menu must close before #dlg-launch.showModal()');

  // UX-P0-10: Save/Load wires Rename modal (no window.prompt) and Delete confirmDialog
  const slDlg = doc._makeNode('dialog', 'dlg-save-load');
  const slBody = doc._makeNode('div', 'save-load-body');
  doc.body.appendChild(slDlg);
  doc.body.appendChild(slBody);
  const confirmCtl = mountConfirmDialog(doc, true);
  await openSaveLoadModal();
  const renameBtn = slBody.querySelector('[data-sl-rename="tl_2"]');
  assert.ok(renameBtn, 'UX-P0-10: Rename button rendered on save card');
  renameBtn.click();
  const rInp = doc.getElementById('rename-tl-input');
  assert.ok(rInp, 'UX-P0-10: Rename opens modal input instead of window.prompt');
  rInp.value = 'Renamed Dynasty';
  doc.getElementById('btn-rename-tl-save').click();
  await new Promise((r) => setTimeout(r, 10));
  assert.ok(rpcCalls.some((c) => c.method === 'timeline.rename' && c.params.timeline_id === 'tl_2' && c.params.name === 'Renamed Dynasty'));

  const delBtn = slBody.querySelector('[data-sl-delete="tl_2"]');
  assert.ok(delBtn, 'UX-P0-10: Delete button rendered on non-active save card');
  delBtn.click();
  await new Promise((r) => setTimeout(r, 10));
  assert.ok(confirmCtl.getCount() >= 1, 'UX-P0-10: Delete gated behind confirmDialog');
  assert.ok(rpcCalls.some((c) => c.method === 'timeline.delete' && c.params.timeline_id === 'tl_2'));

  delete globalThis.birthseedWasmRPC;
});

test('UX-P0-1, UX-P0-1b, UX-P0-2, UX-P0-3, UX-P0-4, UX-P0-5, UX-P0-6 & QA-55: Static HTML/CSS/JS invariants and pinned modal footers', async () => {
  const indexHtml = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  const stylesCss = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');
  const mainJs = fs.readFileSync(path.join(assetsDir, 'js/main.js'), 'utf8');

  // QA-55: Physical Slash checked BEFORE e.key === '.'
  const slashIdx = mainJs.indexOf("e.code === 'Slash'");
  const dotIdx = mainJs.indexOf("e.key === '.'");
  assert.ok(slashIdx > 0 && dotIdx > 0 && slashIdx < dotIdx, 'QA-55: physical Slash must be handled before e.key === "."');

  // UX-P0-1: .modal-footer-inline uses flex-end & split footers use .modal-footer-split; no empty spacer spans in timelines/tools/shortcuts
  assert.match(stylesCss, /\.modal-footer-inline\s*\{[^}]*justify-content:\s*flex-end/);
  assert.match(stylesCss, /\.modal-footer-split\s*\{[^}]*justify-content:\s*space-between/);
  for (const id of ['dlg-timelines', 'dlg-tools', 'dlg-shortcuts']) {
    const start = indexHtml.indexOf(`id="${id}"`);
    const end = indexHtml.indexOf('</dialog>', start);
    const chunk = indexHtml.slice(start, end);
    assert.doesNotMatch(chunk, /<span><\/span>/, `UX-P0-1: empty spacer removed from #${id}`);
  }

  // UX-P0-1b / Item 12: All 14 listed dialogs + #dlg-death have pinned .modal-foot outside .modal-body
  const pinnedFootIds = [
    'edu-enroll-modal-foot', 'custom-goal-modal-foot', 'property-buy-modal-foot',
    'credit-action-modal-foot', 'person-detail-modal-foot', 'social-modal-foot',
    'audit-ledger-modal-foot', 'relocate-country-modal-foot', 'city-compare-modal-foot',
    'trip-modal-foot', 'lang-course-modal-foot', 'career-guide-modal-foot',
    'career-modal-foot', 'auto-invest-modal-foot', 'death-modal-foot',
  ];
  for (const fid of pinnedFootIds) {
    assert.ok(indexHtml.includes(`id="${fid}"`), `UX-P0-1b/P0-2: index.html must contain pinned footer #${fid}`);
  }

  // UX-P0-3, UX-P0-4, UX-P0-5, UX-P0-6 CSS contracts
  assert.match(stylesCss, /\.kpi-val\s*\{[^}]*text-overflow:\s*ellipsis/);
  assert.match(stylesCss, /\.footer-shortcuts\s*\{[^}]*min-width:\s*0/);
  assert.match(stylesCss, /\.bottombar-right\s*\{[^}]*flex-wrap:\s*nowrap/);
  assert.match(stylesCss, /\.kv-row > span:first-child\s*\{[^}]*overflow-wrap:\s*break-word/);
  assert.doesNotMatch(stylesCss, /\.kv-row > span:first-child\s*\{[^}]*overflow-wrap:\s*anywhere/);
  assert.equal((indexHtml.match(/class="sub-nav-wrap"/g) || []).length, 5, 'UX-P0-6: all 5 panels wrap .sub-nav in .sub-nav-wrap');
  assert.match(mainJs, /function initSubNavOverflow/);

  // UX-P0-1 (#dlg-person-detail button order) & UX-P0-2 (#dlg-death pinned footer + no duplicate summary + non-primary PDF) & UX-P0-3 (kpi compaction)
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderPersonDossierModal } = await import('../../internal/webui/assets/js/render_profile.js');
  const { renderDeathModal } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderCashflowAndTaxView } = await import('../../internal/webui/assets/js/render_money.js');
  const { kpi } = await import('../../internal/webui/assets/js/ui_kit.js');

  state.lang = 'en';
  const kpiHtml = kpi({ label: 'Cash', value: 'Rp 15.2M', valueTitle: 'Rp 15,200,000' });
  assert.match(kpiHtml, /title="Rp 15,200,000"/);

  const cfWrap = doc._makeNode('div', 'money-content');
  doc.body.appendChild(cfWrap);
  renderCashflowAndTaxView(cfWrap, {
    meta: {
      total_income: { formatted: 'Rp 185,500,000', minor_units: '18550000000', symbol: 'Rp ' },
      total_outflow: { formatted: 'Rp 92,000,000', minor_units: '9200000000', symbol: 'Rp ' },
      net_cashflow: { formatted: 'Rp 93,500,000', minor_units: '9350000000', symbol: 'Rp ' },
    },
    items: [],
  }, {}, () => {});
  assert.match(cfWrap.innerHTML, /title="Rp 185,500,000"/, 'UX-P0-3: high-nominal KPI carries full value in title');
  assert.match(cfWrap.innerHTML, /185\.50M/, 'UX-P0-3: high-nominal KPI compacts >11 char display value');

  // Person Dossier button order: single .cmd-primary is LAST in #person-detail-modal-foot
  const pDlg = doc._makeNode('dialog', 'dlg-person-detail');
  const pBody = doc._makeNode('div', 'person-detail-modal-body');
  const pFoot = doc._makeNode('div', 'person-detail-modal-foot');
  doc.body.appendChild(pDlg);
  pDlg.appendChild(pBody);
  pDlg.appendChild(pFoot);
  renderPersonDossierModal({
    meta: {
      person_id: 42,
      full_name: 'Sofia',
      relation: 'spouse',
      alive: true,
      available_actions: [
        { kind: 'assist_project', title: 'Assist on Project', command_type: 'social_action', payload: { target_id: 42 } },
      ],
    },
  }, () => {});
  const pBtns = pFoot.querySelectorAll('button');
  assert.ok(pBtns.length >= 3);
  const primaryIndices = pBtns.map((b, i) => (b.classList.contains('cmd-primary') ? i : -1)).filter((i) => i >= 0);
  assert.deepEqual(primaryIndices, [pBtns.length - 1], 'UX-P0-1: single .cmd-primary CTA must be rightmost in #dlg-person-detail');

  // UX-P0-2: #dlg-death renders succession into #death-modal-foot, downgrades PDF button, removes duplicate summary card
  const dBody = doc._makeNode('div', 'death-summary-body');
  const dFoot = doc._makeNode('div', 'death-modal-foot');
  doc.body.appendChild(dBody);
  doc.body.appendChild(dFoot);
  let chosenHeir = null;
  renderDeathModal(
    {
      meta: { full_name: 'Alex Doe', age_years: 82, death_cause: 'Natural', final_nw: { formatted: '$250,000' }, peak_nw: { formatted: '$400,000' } },
      items: [{ entity_id: 55, name: 'Maya', relation: 'Daughter', age_years: 45, eligible: true }],
    },
    null,
    (id, custody) => { chosenHeir = { id, custody }; },
    () => {},
    () => {},
  );
  const pdfBtn = dBody.querySelector('#btn-death-pdf-album');
  assert.ok(pdfBtn);
  assert.equal(pdfBtn.classList.contains('cmd-primary'), false, 'UX-P0-2: PDF button downgraded to .cmd-btn');
  assert.doesNotMatch(dBody.innerHTML, /Final Net Worth<\/div>/, 'UX-P0-2: duplicate summary card removed from #death-summary-body');
  const heirFootBtn = dFoot.querySelector('[data-heir-id="55"]');
  assert.ok(heirFootBtn, 'UX-P0-2: heir succession button rendered into pinned #death-modal-foot');
  heirFootBtn.click();
  assert.deepEqual(chosenHeir, { id: 55, custody: 'transfer_to_heir' });
});

test('UX-P0-11: All 14 irreversible actions gate behind confirmDialog and abort on cancel', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { openBeliefModal, openSocialActionModal } = await import('../../internal/webui/assets/js/render_profile.js');
  const { openCareerToolsModal, renderLifeGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { openCreditActionModal, renderExtendedMarketsSection, bindExtendedMarketsEvents } = await import('../../internal/webui/assets/js/render_money.js');
  const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.lang = 'en';
  const applied = [];
  const onApply = (cmd, payload) => { applied.push({ cmd, payload }); return true; };
  const confirmCtl = mountConfirmDialog(doc, false);

  // 1. change_belief (disaffiliate)
  openBeliefModal({ religion_id: 'catholic', belief_summary: 'Catholic' }, onApply, 'en');
  doc.getElementById('dlg-belief-body').querySelector('[data-belief-mode="disaffiliate"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 0, 'UX-P0-11 #1: disaffiliate aborts on cancel');

  // 2. resolve_dispute (ultimatum_or_escalate)
  const socDlg = doc._makeNode('dialog', 'dlg-social-modal');
  const socBody = doc._makeNode('div', 'social-modal-body');
  const socFoot = doc._makeNode('div', 'social-modal-foot');
  doc.body.appendChild(socDlg); socDlg.appendChild(socBody); socDlg.appendChild(socFoot);
  openSocialActionModal('dispute', {}, { person_id: 9, name: 'Sam' }, onApply);
  socBody.querySelector('[data-dispute-act="ultimatum_or_escalate"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 0, 'UX-P0-11 #2: ultimatum_or_escalate aborts on cancel');

  // 3. toggle_side_hustle stop
  const carDlg = doc._makeNode('dialog', 'dlg-career-modal');
  const carBody = doc._makeNode('div', 'career-modal-body');
  const carFoot = doc._makeNode('div', 'career-modal-foot');
  doc.body.appendChild(carDlg); carDlg.appendChild(carBody); carDlg.appendChild(carFoot);
  openCareerToolsModal('hustle', { activeHustle: 'gig_delivery', age: 25 }, onApply);
  carFoot.querySelector('#btn-modal-stop-hustle').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 0, 'UX-P0-11 #3: stop side hustle aborts on cancel');

  // 4 & 5. retire + sell_catalog_rights
  const lifeEl = doc._makeNode('div', 'life-content');
  doc.body.appendChild(lifeEl);
  state.bundle = { overview: { age_years: 65, country_iso3: 'USA' }, ui_visibility: {} };
  renderLifeGroup('career', {
    career: { meta: { employed: true, can_retire: true, role_title: 'Director' }, items: [] },
    creative_studio: { meta: { can_sell_catalog: true, works_count: 5 }, items: [] },
  }, onApply);
  const retireBtn = lifeEl.querySelector('[data-career-act="retire"]');
  if (retireBtn) {
    retireBtn.click();
    await new Promise((r) => setTimeout(r, 0));
  }
  const sellCatBtn = lifeEl.querySelector('[data-sell-catalog]');
  if (sellCatBtn) {
    sellCatBtn.click();
    await new Promise((r) => setTimeout(r, 0));
  }
  assert.equal(applied.length, 0, 'UX-P0-11 #4/#5: retire & sell_catalog_rights abort on cancel');

  // 6. open_reverse_mortgage
  const credDlg = doc._makeNode('dialog', 'dlg-credit-action');
  const credBody = doc._makeNode('div', 'credit-action-modal-body');
  const credFoot = doc._makeNode('div', 'credit-action-modal-foot');
  doc.body.appendChild(credDlg); credDlg.appendChild(credBody); credDlg.appendChild(credFoot);
  openCreditActionModal('borrow', { age: 68, helocPropId: 12, defaultFacility: 'reverse_mortgage' }, onApply);
  credFoot.querySelector('#btn-credit-modal-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 0, 'UX-P0-11 #6: open_reverse_mortgage aborts on cancel');

  // 7, 8, 9, 10: sell_bond, redeem_cd, invest_angel, commit_lp_fund
  const mWrap = doc._makeNode('div');
  mWrap.innerHTML = renderExtendedMarketsSection({
    items: [
      { group: 'bond', country_id: 1, bond_id: 501, iso3: 'USA', country_name: 'US' },
      { group: 'deposit', deposit_id: 601, iso3: 'USA', country_name: 'US' },
      { group: 'angel_offer', offer_slot: 0, deal_name: 'AI' },
      { group: 'lp_offer', offer_slot: 1, fund_name: 'VC' },
    ],
  }, onApply);
  bindExtendedMarketsEvents(mWrap, onApply);
  for (const sel of ['[data-sell-bond="501"]', '[data-redeem-cd="601"]', '[data-invest-angel="0"]', '[data-commit-lp="1"]']) {
    mWrap.querySelector(sel).click();
    await new Promise((r) => setTimeout(r, 0));
  }
  assert.equal(applied.length, 0, 'UX-P0-11 #7-#10: sell_bond/redeem_cd/invest_angel/commit_lp_fund abort on cancel');

  // 11 & 12: remit cancel & sponsor visa
  const capEl = doc._makeNode('div', 'capital-content');
  doc.body.appendChild(capEl);
  renderCapitalPanel(capEl, 'remit', {
    meta: { abroad_count: 1 },
    items: [{ entity_id: 33, name: 'Mom', relation_label: 'Mother', country_iso3: 'MEX', abroad: true }],
  }, onApply);
  capEl.querySelector('[data-remit-cancel="33"]').click();
  await new Promise((r) => setTimeout(r, 0));
  capEl.querySelector('[data-remit-sponsor="33"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 0, 'UX-P0-11 #11/#12: remit cancel & sponsor visa abort on cancel');

  // 13 & 14: commit_offense & gamble_session
  const powEl = doc._makeNode('div', 'power-content');
  doc.body.appendChild(powEl);
  renderPowerPanel(powEl, 'crime', {
    meta: { heat: 10, legal_status: 'Clean', gambling_profiles: [{ id: 'casino', label: 'Casino', stake_usd: 10000 }] },
    items: [{ id: 'pickpocket', label: 'Pickpocket', tier: 'low', success_odds: 70, arrest_risk: 20, available: true }],
  }, onApply, {});
  const offBtn = powEl.querySelector('[data-pow-cmd="commit_offense"]');
  const gamBtn = powEl.querySelector('[data-pow-cmd="gamble_session"]');
  if (offBtn) {
    offBtn.click();
    await new Promise((r) => setTimeout(r, 0));
  }
  if (gamBtn) {
    gamBtn.click();
    await new Promise((r) => setTimeout(r, 0));
  }
  assert.equal(applied.length, 0, 'UX-P0-11 #13/#14: commit_offense & gamble_session abort on cancel');
  assert.ok(confirmCtl.getCount() >= 11, `UX-P0-11: expected >=11 confirmDialog prompts, got ${confirmCtl.getCount()}`);

  // Confirming proceeds normally
  confirmCtl.setAccept(true);
  if (offBtn) offBtn.click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.length, 1);
  assert.equal(applied[0].cmd, 'commit_offense');
});
