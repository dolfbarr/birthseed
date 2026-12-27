import test from 'node:test';
import assert from 'node:assert/strict';

function createMockDom() {
  const docMap = new Map();
  const docListeners = new Map();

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
    const clsMatches = [...rest.matchAll(/\.([a-zA-Z0-9_-]+)/g)];
    for (const cm of clsMatches) {
      if (!el.classList.contains(cm[1])) return false;
      rest = rest.replace(cm[0], '');
    }
    const attrMatches = [...rest.matchAll(/\[([a-zA-Z0-9_-]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g)];
    for (const am of attrMatches) {
      const k = am[1].toLowerCase();
      const expected = am[2] !== undefined ? am[2] : am[3] !== undefined ? am[3] : am[4];
      if (k === 'open') {
        if (!el.open) return false;
        continue;
      }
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
        const fns = [...(listeners.get(type) || [])];
        fns.forEach((fn) => fn(evt));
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
      remove() { el.isConnected = false; },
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
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|form|details|summary|canvas|svg|option)\b([^>]*)>/gi;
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
        for (const hit of root.querySelectorAll(sel)) {
          if (!seen.has(hit)) { seen.add(hit); out.push(hit); }
        }
      }
      return out;
    },
    querySelector(sel) { return this.querySelectorAll(sel)[0] || null; },
    addEventListener(ev, fn) {
      if (!docListeners.has(ev)) docListeners.set(ev, []);
      docListeners.get(ev).push(fn);
    },
  };
  documentObj.body.appendChild = (child) => {
    documentObj.body.children.push(child);
    if (child.id) docMap.set(child.id, child);
    return child;
  };
  return { documentObj, ensureEl, makeEl };
}

const dom = createMockDom();
globalThis.document = dom.documentObj;
globalThis.window = { innerWidth: 1440, innerHeight: 900, addEventListener() {} };
globalThis.HTMLDialogElement = class HTMLDialogElement {};
globalThis.localStorage = { _m: new Map(), getItem(k) { return this._m.get(k) ?? null; }, setItem(k, v) { this._m.set(k, String(v)); } };

const { state } = await import('../../internal/webui/assets/js/state.js');
const { localizePropertyClass, propertyTiersForClass, propertyUseModesForClass } = await import('../../internal/webui/assets/js/panels/center_shared.js');
const { openEducationEnrollModal, openPropertyBuyModal } = await import('../../internal/webui/assets/js/panels/life_edu_property_modals.js');
const { renderLifeGroup } = await import('../../internal/webui/assets/js/panels/life_group.js');
const { openCareerToolsModal } = await import('../../internal/webui/assets/js/panels/life_career_modals.js');
const { openCustomGoalModal, renderHealthView } = await import('../../internal/webui/assets/js/panels/profile_health.js');
const { renderLifestyleView } = await import('../../internal/webui/assets/js/panels/profile_lifestyle.js');
const { openPetsModal } = await import('../../internal/webui/assets/js/panels/profile_lifestyle_modals.js');
const { renderProfileIdentityView } = await import('../../internal/webui/assets/js/panels/profile_identity.js');
const { renderKinshipFamilyView, openFamilyPlanningModal } = await import('../../internal/webui/assets/js/panels/profile_kinship.js');
const { renderRelationshipsDatingView } = await import('../../internal/webui/assets/js/panels/profile_social.js');
const { openSocialActionModal, renderPersonDossierModal } = await import('../../internal/webui/assets/js/panels/profile_social_modals.js');
const { renderPeopleGroup } = await import('../../internal/webui/assets/js/panels/people_group.js');
const { renderChronicle } = await import('../../internal/webui/assets/js/panels/story.js');
const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

const M = (minor, sym = '$') => ({ minor_units: String(minor), formatted: `${sym}${(minor / 100).toLocaleString('en-US')}`, symbol: sym, currency: 'USD' });
const flush = () => new Promise((r) => setTimeout(r, 0));

function resetOverview(extra = {}) {
  state.lang = 'en';
  state.displayCurrency = 'EUR';
  state.propQuoteDraft = { cityId: '', cityDefId: '', propClass: 'residential', propTier: 'apartment_1br', rateType: 'fixed', termMonths: 360, useMode: 'primary', jointSpouse: false, distressed: false };
  state.bundle = {
    overview: {
      age_years: 34,
      country_iso3: 'USA',
      currency: 'USD',
      display_currency_code: 'EUR',
      display_currency_symbol: '€',
      display_per_local_fx: 0.5,
      display_per_reserve_fx: 0.5,
      cash_local: { minor_units: '5000000', currency: 'USD', symbol: '$' },
      ironman_mode: false,
      ...extra,
    },
    portfolio: { total_cash_reserve: { minor_units: '50000000', currency: 'USD', symbol: '$' } },
    ui_visibility: {},
    contacts: [
      { entity_id: 21, full_name: 'Elena Spouse', relation: 'spouse', alive: true },
      { entity_id: 22, full_name: 'Alex Child', relation: 'child', alive: true },
    ],
    markets: [{ entity_id: 301, name: 'Acme Corp', ticker: 'ACME' }],
  };
  state.domainViews = {};
  state.actionsHubData = null;
}

test('v4.8.0: localizePropertyClass covers all 14 engine property classes in EN & RU', () => {
  const expectedEn = {
    residential: 'Residential',
    residential_multifamily: 'Multifamily',
    multifamily: 'Multifamily',
    land_agri_timber: 'Land & Timber',
    land: 'Land & Timber',
    commercial_retail: 'Commercial Retail',
    retail: 'Commercial Retail',
    commercial_office: 'Commercial Office',
    office: 'Commercial Office',
    commercial_warehouse: 'Warehouse',
    warehouse: 'Warehouse',
    commercial: 'Commercial',
    industrial: 'Industrial',
  };
  for (const [cls, label] of Object.entries(expectedEn)) {
    assert.equal(localizePropertyClass(cls, false), label);
    assert.ok(localizePropertyClass(cls, true).length > 2);
  }
  assert.equal(propertyTiersForClass('residential', false).length, 7);
  assert.deepEqual(propertyTiersForClass('commercial_retail', false).map((x) => x[0]), ['small', 'mid', 'prime']);
  assert.deepEqual(propertyTiersForClass('residential_multifamily', false).map((x) => x[0]), ['4plex', '12unit', '40unit']);
  assert.deepEqual(propertyTiersForClass('land_agri_timber', false).map((x) => x[0]), ['small_plot', 'cropland', 'timberland']);
  assert.equal(propertyUseModesForClass('commercial_office', false).defaultMode, 'commercial_rental');
  assert.equal(propertyUseModesForClass('commercial_office', false).locked, true);
  assert.equal(propertyUseModesForClass('land_agri_timber', false).defaultMode, 'rental');
});

test('v4.8.0: 6-class #dlg-property-buy dynamically populates tiers/use modes and forwards joint/distressed/stamp duty/golden visa', async () => {
  resetOverview();
  const dlg = dom.ensureEl('dlg-property-buy', 'dialog');
  const body = dom.ensureEl('property-buy-modal-body');
  const foot = dom.ensureEl('property-buy-modal-foot');
  dom.ensureEl('dlg-property-buy-title');
  const calls = [];
  const refreshed = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };
  const onRefresh = async (patch) => { refreshed.push(patch); };

  const housingMeta = { re_cities: [{ city_id: '10', city_name: 'Lisbon', country_iso3: 'PRT', is_local: false }] };
  const pqData = {
    meta: {
      city_id: '10',
      property_class: 'commercial_retail',
      property_tier: 'prime',
      use_mode: 'commercial_rental',
      purchase_price_minor: 50000000,
      purchase_price_text: '€500,000',
      annual_rate_pct: 5.2,
      stamp_duty_text: '€25,000',
      is_foreign: true,
      golden_visa_eligible: true,
      spouse_eligible: true,
      distressed_allowed: true,
    },
    items: [{ down_pct: 25, down_payment_minor: 12500000, down_payment_text: '€125,000', monthly_payment_text: '€2,100', valid: true }],
  };

  state.propQuoteDraft.propClass = 'commercial_retail';
  state.propQuoteDraft.propTier = 'prime';
  openPropertyBuyModal(housingMeta, pqData, onApply, onRefresh);

  assert.equal(dlg.open, true);
  assert.match(body.innerHTML, /pq-class-select/);
  assert.match(body.innerHTML, /commercial_retail/);
  assert.match(body.innerHTML, /land_agri_timber/);
  assert.match(body.innerHTML, /pq-use-select/);
  assert.match(body.innerHTML, /pq-joint-chk/);
  assert.match(body.innerHTML, /pq-distressed-chk/);
  assert.match(body.innerHTML, /€25,000/);
  assert.match(body.innerHTML, /Foreign Buyer/);
  assert.match(body.innerHTML, /Golden Visa Eligible/);

  const jointChk = body.querySelector('#pq-joint-chk');
  const distChk = body.querySelector('#pq-distressed-chk');
  jointChk.checked = true;
  distChk.checked = true;
  body.querySelector('[data-mort-down]').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'take_mortgage');
  assert.equal(calls.at(-1).payload.property_class, 'commercial_retail');
  assert.equal(calls.at(-1).payload.property_tier, 'prime');
  assert.equal(calls.at(-1).payload.use_mode, 'commercial_rental');
  assert.equal(calls.at(-1).payload.is_primary, false);
  assert.equal(calls.at(-1).payload.joint_with_spouse, true);
  assert.equal(calls.at(-1).payload.distressed, true);

  // Changing class to land_agri_timber resets tier to small_plot & useMode to rental
  const classSel = body.querySelector('#pq-class-select');
  classSel.value = 'land_agri_timber';
  classSel.dispatchEvent('change');
  await flush();
  assert.equal(refreshed.at(-1).propClass, 'land_agri_timber');
  assert.equal(refreshed.at(-1).propTier, 'small_plot');
  assert.equal(refreshed.at(-1).useMode, 'rental');
  assert.ok(foot.innerHTML.includes('Close'));
});

test('v4.8.0: Housing owned properties suppress Set Primary on income-only, expose Land Dev, Assign Business, Co-Own, Move Owned, Overcrowded & Shelter choices', async () => {
  resetOverview();
  const el = dom.ensureEl('life-content');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  renderLifeGroup('housing', {
    housing: {
      meta: {
        mode_id: 'emergency',
        housing_mode: 'Emergency',
        has_owned_local_home: true,
        overcrowded_slots: 2,
        self_build_active: true,
        co_owner_candidates: [{ entity_id: '21', name: 'Elena Spouse', relation: 'Spouse' }],
      },
      items: [
        { kind: 'property', entity_id: 501, property_class: 'commercial_office', is_income_only: true, name: 'Tower Suite', city: 'NYC', use_mode: 'commercial_rental', condition: 95, value_text: '$1M', loan_text: '$0' },
        { kind: 'property', entity_id: 502, property_class: 'land_agri_timber', is_income_only: true, name: 'Timber Parcel', city: 'NYC', use_mode: 'rental', condition: 100, value_text: '$400k', loan_text: '$0' },
      ],
    },
    businesses: { items: [{ entity_id: 801, name: 'Alpha Tech' }] },
    sanctuary: {
      meta: {
        alt_dwellings: [{ mode: 'camper_van', label: 'Camper Van', cost_text: '$400/m', desc: 'Nomad', current: false }],
        properties: [{ property_id: 501, name: 'Tower Suite' }, { property_id: 502, name: 'Timber Parcel' }],
        homestead: { active: false },
        homestead_options: [{ kind: 'orchard', name: 'Orchard', cost_text: '$5k' }],
      },
    },
  }, onApply);

  assert.doesNotMatch(el.innerHTML, /Set Primary/, 'Income-only properties must NOT render Set Primary');
  assert.match(el.innerHTML, /housing-overcrowded-pill/);
  assert.match(el.innerHTML, /btn-move-owned-home/);
  assert.match(el.innerHTML, /data-housing-cmd="enter_shelter_transitional"/);

  el.querySelector('#btn-move-owned-home').click();
  assert.deepEqual(calls.at(-1), { cmd: 'change_housing', payload: { mode: 'owned' } });

  el.querySelector('[data-housing-cmd="enter_shelter_transitional"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'enter_shelter', payload: { target_stage: 'transitional_housing' } });

  // Rent multiplier 0.85x & Agency toggle
  el.querySelectorAll('[data-prop-act="set_property_rent"]').find((b) => b.dataset.rentMult === '0.85').click();
  assert.deepEqual(calls.at(-1), { cmd: 'set_property_rent', payload: { property_id: 501, rent_ask_mult: 0.85 } });

  el.querySelector('[data-prop-agency-toggle="501"]').click();
  assert.equal(calls.at(-1).cmd, 'toggle_property_rental');
  assert.equal(calls.at(-1).payload.managed_by_agency, true);

  // Assign Business Premises modal
  el.querySelector('[data-prop-assign-biz="501"]').click();
  dom.documentObj.getElementById('dlg-prop-assign-biz-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'assign_business_premises', payload: { business_id: 801, property_id: 501 } });

  // Land Development modal
  el.querySelector('[data-prop-land-dev="502"]').click();
  const ldLoan = dom.documentObj.getElementById('land-dev-loan');
  ldLoan.checked = true;
  dom.documentObj.getElementById('dlg-land-dev-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'modern:cmd:start_land_development');
  assert.equal(calls.at(-1).payload.property_id, 502);
  assert.equal(calls.at(-1).payload.use_construction_loan, true);

  // Co-Own modal
  el.querySelector('[data-prop-co-own="501"]').click();
  dom.documentObj.getElementById('dlg-co-own-prop-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'co_own_property', payload: { property_id: 501, co_owner_id: 21, share_bps: 5000 } });

  // Direct switch alternative dwelling + optional custom name via Display-First modal
  el.querySelector('[data-alt-dwelling="camper_van"]').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'switch_alternative_dwelling', payload: { mode: 'camper_van' } });

  el.querySelector('[data-alt-dwelling-custom="camper_van"]').click();
  dom.documentObj.getElementById('alt-dwelling-name-input').value = 'Wanderer';
  dom.documentObj.getElementById('dlg-alt-dwelling-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'switch_alternative_dwelling', payload: { mode: 'camper_van', name: 'Wanderer' } });
});

test('v4.8.0: Education enrollment extras, school options (age 5-18), 3-state job search, incorporate channel, and commute zone', async () => {
  resetOverview({ age_years: 10 });
  const el = dom.ensureEl('life-content');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  // School options for age 10
  renderLifeGroup('education', { education: { meta: {}, items: [] } }, onApply);
  assert.match(el.innerHTML, /school-options-bar/);
  el.querySelector('[data-school-opt="apply_magnet"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'set_school_option', payload: { action: 'apply_magnet' } });

  // Education enrollment modal: minor + accompany_family + thesis_topic
  resetOverview({ age_years: 22 });
  dom.ensureEl('dlg-education-enroll', 'dialog');
  const eduBody = dom.ensureEl('edu-enroll-modal-body');
  const eduFoot = dom.ensureEl('edu-enroll-modal-foot');
  dom.ensureEl('dlg-edu-enroll-title');
  state.eduDraft = { degreeTier: 'bachelors', majorId: 'cs', specId: '', uniTier: '', seatTrack: '', paymentMode: 'cash', studyMode: 'full_time', targetISO3: 'DEU' };
  openEducationEnrollModal({
    meta: { country_iso3: 'USA' },
    items: [
      { kind: 'degree', tier: 'bachelors', label: 'BSc', eligible: true, months: 48 },
      { kind: 'degree', tier: 'masters', label: 'MSc', eligible: true, months: 24 },
      { kind: 'faculty', id: 'cs', label: 'CS', specializations: [] },
      { kind: 'faculty', id: 'econ', label: 'Economics', specializations: [] },
    ],
  }, onApply);
  assert.match(eduBody.innerHTML, /edu-minor-select/);
  assert.match(eduBody.innerHTML, /edu-accompany-chk/);
  eduBody.querySelector('#edu-minor-select').value = 'econ';
  eduBody.querySelector('#edu-accompany-chk').checked = true;
  eduFoot.querySelector('#btn-edu-enroll-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'enroll_education');
  assert.equal(calls.at(-1).payload.minor_major_id, 'econ');
  assert.equal(calls.at(-1).payload.accompany_family, true);

  // Career: 3-state job search + incorporate channel + commute zone
  renderLifeGroup('career', {
    career: { meta: { job_search_active: false, side_hustle_id: 'freelance_consulting' }, items: [] },
    creative_studio: { meta: { unlocked: true, channel: { niche: 'tech', subscribers: 50000 } }, items: [] },
  }, onApply);
  el.querySelector('[data-job-search-mode="not_looking"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'toggle_job_search', payload: { active: false, not_seeking_job: true } });

  el.querySelector('#btn-incorp-channel').click();
  dom.documentObj.getElementById('incorp-ch-gm').checked = true;
  dom.documentObj.getElementById('dlg-incorp-channel-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'incorporate_creator_channel', payload: { hire_manager: true } });

  // Commute modal with suburb zone
  dom.ensureEl('dlg-career-modal', 'dialog');
  const carBody = dom.ensureEl('career-modal-body');
  const carFoot = dom.ensureEl('career-modal-foot');
  dom.ensureEl('dlg-career-modal-title');
  openCareerToolsModal('commute', { commuteMode: 'car', commuteZone: 'suburb' }, onApply);
  carBody.querySelector('#commute-zone-select').value = 'suburb';
  carFoot.querySelector('#btn-set-commute').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'set_commute_mode', payload: { mode: 'car', zone: 'suburb' } });
});

test('v4.8.0: Health sabbatical/med-leave/blood/pickers, Custom Goal deadline & display currency, Pets train pet_id, Identity register_birth', async () => {
  resetOverview({ age_years: 70 });
  const wrap = dom.makeEl('div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  renderHealthView(wrap, {
    meta: { age_years: 70, has_disability: true, habits: [{ kind: 'smoking', label: 'Smoking', stage_text: 'Regular' }] },
    items: [],
  }, { meta: {}, items: [] }, onApply, { lang: 'en' });

  wrap.querySelector('[data-health-cmd="donate_blood"]').click();
  assert.equal(calls.at(-1).cmd, 'donate_blood');

  wrap.querySelector('[data-health-cmd="start_sabbatical"]').click();
  dom.documentObj.getElementById('sab-abroad-chk').checked = true;
  dom.documentObj.getElementById('dlg-health-sabbatical-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'start_sabbatical');
  assert.equal(calls.at(-1).payload.abroad, true);

  wrap.querySelector('[data-health-cmd="take_medical_leave"]').click();
  dom.documentObj.getElementById('dlg-health-medleave-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'take_medical_leave');

  wrap.querySelector('[data-quit-habit="smoking"][data-quit-mode="cold_turkey"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'quit_habit', payload: { kind: 'smoking', mode: 'cold_turkey' } });

  // Custom goal modal uses active Display Currency (EUR) + deadline_months
  dom.ensureEl('dlg-custom-goal', 'dialog');
  const gBody = dom.ensureEl('custom-goal-modal-body');
  const gFoot = dom.ensureEl('custom-goal-modal-foot');
  dom.ensureEl('dlg-custom-goal-title');
  openCustomGoalModal(onApply, 'en');
  assert.match(gBody.innerHTML, /EUR/);
  gBody.querySelector('#modal-goal-deadline').value = '36';
  gFoot.querySelector('#btn-modal-goal-save').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'add_custom_goal');
  assert.equal(calls.at(-1).payload.deadline_months, 36);

  // Pets manage modal forwards pet_id on train_pet
  openPetsModal('manage', { pets: [{ id: 'pet_42', name: 'Rex', species: 'dog' }] }, onApply, 'en');
  const petBody = dom.documentObj.getElementById('dlg-pets-body');
  petBody.querySelector('[data-train-pet="obedience"]').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'train_pet', payload: { mode: 'obedience', pet_id: 'pet_42' } });

  // Identity register_birth modal
  const idWrap = dom.makeEl('div');
  renderProfileIdentityView(idWrap, { meta: { age_years: 20, birth_registered: false, can_register_birth: true }, items: [] }, onApply, null, { lang: 'en' });
  idWrap.querySelector('[data-prof-open="register_birth"]').click();
  dom.documentObj.getElementById('reg-birth-legal-aid').checked = true;
  dom.documentObj.getElementById('dlg-register-birth-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'register_birth', payload: { use_legal_aid: true } });

  // Passion project modal with title & co_builder_id
  const lifeWrap = dom.makeEl('div');
  renderLifestyleView(lifeWrap, { meta: { age_years: 30 } }, { items: [] }, { items: [] }, onApply, {
    sanctuary: { meta: { passion_projects: [], passion_options: [{ kind: 'novel', name: 'Novel', cost_text: '$500' }] } },
    lang: 'en',
  });
  lifeWrap.querySelector('[data-start-passion="novel"]').click();
  dom.documentObj.getElementById('passion-title-inp').value = 'Chronicle of Dust';
  dom.documentObj.getElementById('passion-cobuilder-sel').value = '21';
  dom.documentObj.getElementById('dlg-start-passion-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'start_passion_project', payload: { kind: 'novel', title: 'Chronicle of Dust', co_builder_id: 21 } });
});

test('v4.8.0: Person Dossier shows ALL actions without slice(0,6), highlights sponsor_relative_visa & move_in as primary CTA, and Social has 5 circles x 4 levels', async () => {
  resetOverview();
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  // 9 actions — sponsor_relative_visa and move_in at indices 7 & 8 (would have been truncated by old slice(0,6)!)
  const manyActs = [
    { kind: 'chat', title: 'Chat', command_type: 'social_action', payload: { target_id: 21, kind: 'chat' } },
    { kind: 'gift', title: 'Gift', command_type: 'social_action', payload: { target_id: 21, kind: 'gift' } },
    { kind: 'call', title: 'Call', command_type: 'social_action', payload: { target_id: 21, kind: 'call' } },
    { kind: 'trip', title: 'Trip', command_type: 'romance_action', payload: { target_id: 21, kind: 'shared_trip' } },
    { kind: 'date', title: 'Date', command_type: 'romance_action', payload: { target_id: 21, kind: 'date_night' } },
    { kind: 'counsel', title: 'Counsel', command_type: 'romance_action', payload: { target_id: 21, kind: 'counseling' } },
    { kind: 'divorce', title: 'Divorce', command_type: 'divorce', payload: { spouse_id: 21 } },
    { kind: 'sponsor_relative_visa', title: 'Sponsor Spouse Visa', command_type: 'modern:cmd:sponsor_relative_visa', payload: { relative_id: 21 } },
    { kind: 'move_in', title: 'Move In Together', command_type: 'romance_action', payload: { target_id: 21, kind: 'move_in' } },
  ];
  dom.ensureEl('dlg-person-detail', 'dialog');
  dom.ensureEl('person-detail-modal-body');
  const foot = dom.ensureEl('person-detail-modal-foot');
  dom.ensureEl('dlg-person-detail-title');

  renderPersonDossierModal({
    meta: { person_id: 21, full_name: 'Elena Spouse', relation: 'spouse', age_years: 32, alive: true, available_actions: manyActs },
  }, onApply);

  const sponsorBtn = foot.querySelector('[data-dossier-kind="sponsor_relative_visa"]');
  const moveInBtn = foot.querySelector('[data-dossier-kind="move_in"]');
  assert.ok(sponsorBtn, 'sponsor_relative_visa must NOT be truncated past index 6');
  assert.ok(moveInBtn, 'move_in must NOT be truncated past index 6');
  assert.ok(sponsorBtn.classList.contains('cmd-primary'), 'sponsor_relative_visa must have primary CTA styling');
  assert.ok(moveInBtn.classList.contains('cmd-primary'), 'move_in must have primary CTA styling');

  // Social 5 circles (including partner) & 4 levels (off/low/norm/high) + contact pin
  const socWrap = dom.makeEl('div');
  renderRelationshipsDatingView(socWrap, {
    meta: { circle_priorities: { partner: 'high', family: 'norm' } },
    items: [{ person_id: 21, name: 'Elena Spouse', relation: 'spouse', age_years: 32, alive: true, strength: 88, available_actions: [] }],
  }, [], onApply, { lang: 'en', ageYears: 34 });
  assert.ok(socWrap.querySelector('[data-circle-level-key="partner"][data-circle-level-val="low"]'));
  socWrap.querySelector('[data-circle-level-key="partner"][data-circle-level-val="low"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'set_social_priority', payload: { circle: 'partner', priority: 'low' } });

  socWrap.querySelector('[data-contact-pin-id="21"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'set_contact_pin', payload: { target_id: 21, pin: 'pin_high' } });

  // Wedding modal includes honeymoon, surname_choice, and active Display Currency (EUR)
  dom.ensureEl('dlg-social-modal', 'dialog');
  const wedBody = dom.ensureEl('social-modal-body');
  const wedFoot = dom.ensureEl('social-modal-foot');
  dom.ensureEl('dlg-social-modal-title');
  openSocialActionModal('wedding', {}, { person_id: 21, name: 'Elena' }, onApply);
  assert.match(wedBody.innerHTML, /EUR/);
  wedBody.querySelector('#wedding-honeymoon-chk').checked = true;
  wedBody.querySelector('#wedding-surname-sel').value = 'both_hyphenate';
  wedFoot.querySelector('#btn-wedding-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'marry');
  assert.equal(calls.at(-1).payload.honeymoon, true);
  assert.equal(calls.at(-1).payload.surname_choice, 'both_hyphenate');
});

test('v4.8.0: Kinship parenting extras unenroll, childcare, heritage, milestones, special needs, reciprocal care, family plan & switch_actor', async () => {
  resetOverview();
  const wrap = dom.makeEl('div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  renderKinshipFamilyView(
    wrap,
    { meta: { dynasty_gen: 2, living_count: 3, ancestors: [] }, items: [] },
    [{ entity_id: 22, full_name: 'Alex Child', relation: 'child', alive: true }],
    {
      meta: { childcare_tier: 'daycare', childcare_tier_text: 'Daycare' },
      items: [{
        child_id: 22,
        name: 'Alex Child',
        age_years: 16,
        school_plan_id: 'private',
        focus: 'stem_craft',
        extracurriculars: ['robotics_coding'],
        heritage_plan: 'weekend_school',
        pending_milestones: ['secondary_track'],
        has_special_needs: true,
        aptitudes: ['STEM Prodigy'],
        mentor_cd: 3,
      }],
    },
    {
      meta: {
        reciprocal_offers: [{ child_id: 22, child_name: 'Alex Adult', offer_text: 'In-Home Aide (50%)', accepted: false }],
      },
      items: [],
    },
    { meta: { can_start_ivf: true } },
    onApply,
    { lang: 'en', ageYears: 42 },
  );

  assert.match(wrap.innerHTML, /STEM Prodigy/);
  assert.match(wrap.innerHTML, /Mentor CD 3m/);
  // Enrolled robotics_coding button toggles to enroll=false!
  wrap.querySelectorAll('[data-child-extra-cid="22"]').find((b) => b.dataset.childExtraId === 'robotics_coding').click();
  assert.deepEqual(calls.at(-1), { cmd: 'toggle_child_extra', payload: { child_id: 22, extra_id: 'robotics_coding', enroll: false } });

  // Reciprocal care accept
  wrap.querySelectorAll('[data-recip-child="22"]').find((b) => b.dataset.recipAccept === '1').click();
  assert.deepEqual(calls.at(-1), { cmd: 'respond_reciprocal_care', payload: { child_id: 22, accept: true } });

  // Child milestone resolve
  wrap.querySelector('[data-child-milestone="secondary_track"]').click();
  dom.documentObj.getElementById('dlg-child-milestone-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'resolve_child_milestone');
  assert.equal(calls.at(-1).payload.child_id, 22);

  // Special needs care
  wrap.querySelector('[data-child-special-needs="22"]').click();
  dom.documentObj.getElementById('dlg-child-special-needs-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'manage_special_needs_care');

  // Switch actor
  wrap.querySelector('#btn-switch-actor').click();
  dom.documentObj.getElementById('dlg-switch-actor-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'switch_actor', payload: { target_person_id: 22 } });

  // Family planning modal: prenatal prep, adoption bracket + international
  openFamilyPlanningModal({ meta: { can_start_ivf: true, kinship_candidates: [{ entity_id: 99, name: 'Niece' }] } }, true, onApply, 'en');
  const fpBody = dom.documentObj.getElementById('dlg-family-planning-body');
  fpBody.querySelector('#fp-adopt-bracket-sel').value = 'older';
  fpBody.querySelector('#fp-adopt-intl-chk').checked = true;
  fpBody.querySelector('[data-fp-act="start_adoption"]').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'modern:family_plan');
  assert.equal(calls.at(-1).payload.kind, 'start_adoption');
  assert.equal(calls.at(-1).payload.adopt_bracket, 'older');
  assert.equal(calls.at(-1).payload.international, true);
});

test('v4.8.0: Syndicate/Politics/Secrets/Items, Estate & Chronicle pin_memory_anchor with Display Currency FX conversion', async () => {
  resetOverview();
  const wrap = dom.makeEl('div');
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  // 1. Syndicate & Gambling
  renderPowerPanel(wrap, 'crime', {
    meta: {
      legal_status: 'Clean',
      heat: 25,
      underworld_rep: 64,
      dirty_proceeds_text: '$120,000',
      syndicate_rank: 'Capo',
      has_syndicate: true,
      can_witness_protection: true,
      convictions_count: 1,
      convictions: [{ id: 'c_1', offense: 'Tax Evasion', expungeable: true }],
      syndicate_crew: [{ id: 'cr_1', name: 'Vito', role: 'enforcer', role_text: 'Enforcer', loyalty: 80 }],
      syndicate_bribes: [{ role: 'police_chief', role_text: 'Police Chief', active: true, monthly_fee_text: '$5k' }],
      syndicate_rackets: [{ racket_id: 'protection_extortion', title: 'Protection', active: true }],
    },
    items: [],
  }, onApply, {
    gambling: { meta: { eligible: true, jurisdiction_legal: true }, items: [{ id: 'table_low_edge', label: 'Blackjack', min_stake_usd: 10000 }] },
  });
  assert.match(wrap.innerHTML, /Underworld Rep/);
  assert.match(wrap.innerHTML, /\$120,000/);
  assert.match(wrap.innerHTML, /syndicate-crew-list/);
  assert.match(wrap.innerHTML, /syndicate-bribes-list/);
  assert.match(wrap.innerHTML, /crime-convictions-list/);

  wrap.querySelector('[data-pow-cmd="syndicate_buyout_clean"]').click();
  assert.equal(calls.at(-1).cmd, 'syndicate_buyout_clean');

  wrap.querySelector('[data-pow-cmd="accept_witness_protection"]').click();
  dom.documentObj.getElementById('dlg-pow-witsec-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'accept_witness_protection', payload: { include_family: true } });

  // Gambling custom stake converts EUR (fx=0.5) -> USD minor (500 EUR / 0.5 = 1000 USD = 100000 minor)
  wrap.querySelector('[data-pow-cmd="gamble_session_custom"]').click();
  dom.documentObj.getElementById('dlg-power-amount-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'gamble_session');
  assert.equal(calls.at(-1).payload.stake_usd, 100000);

  // 2. Secrets active_ops cancel
  renderPowerPanel(wrap, 'secrets', {
    meta: { counter_intel_months_left: 4, active_ops: [{ id: 'op_7', kind: 'pi_basic', kind_label: 'PI Background', months_left: 2 }] },
    items: [],
  }, onApply);
  assert.match(wrap.innerHTML, /Protected 4m/);
  wrap.querySelector('[data-pow-cmd="cancel_covert_op"]').click();
  assert.deepEqual(calls.at(-1), { cmd: 'cancel_covert_op', payload: { op_id: 'op_7' } });

  // 3. Politics: corruption_index, fiscal_balance_pct, campaign_action, enact_civic_policy, set_party_platform
  state.politicsCareerOpen = true;
  renderPowerPanel(wrap, 'civic', {
    meta: {
      in_office: true,
      campaign_active: true,
      is_party_leader: true,
      party_id: 'p_1',
      corruption_index: 38,
      national_budget: { can_enact: true, fiscal_balance_pct: -2.4 },
      parties: [{ id: 'p_1', name: 'Civic Party', seat_share_pct: 52, approval_pct: 55 }],
    },
    items: [],
  }, onApply);
  assert.match(wrap.innerHTML, /Corruption 38\/100/);
  assert.match(wrap.innerHTML, /Fiscal Balance -2\.4%/);
  wrap.querySelector('[data-pow-cmd="campaign_action"]').click();
  dom.documentObj.getElementById('dlg-pow-campaign-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'campaign_action');

  // 4. Items: Vehicle Auto-Loan financing
  renderPowerPanel(wrap, 'items', {
    meta: {},
    items: [{ group: 'catalog', def_id: 'ev_crossover', name: 'EV Crossover', category: 'vehicles', price: M(4000000), upkeep: M(30000), available: true }],
  }, onApply);
  wrap.querySelector('[data-pow-cmd="buy_item_financed"]').click();
  dom.documentObj.getElementById('dlg-pow-autoloan-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'buy_item');
  assert.equal(calls.at(-1).payload.finance_auto_loan, true);

  // 5. Estate: guardian_name, est_probate_fee, inheritance_tax_pct, write_heir_letter, assign_business_heir, child trust FX + stipulation
  const pEl = dom.ensureEl('people-content');
  state.legacySub = 'estate';
  renderPeopleGroup('legacy', [], {
    estate: {
      meta: {
        heirship_label: 'Freedom',
        will_preset: 'equal_family',
        probate_pct: 3,
        est_probate_fee: M(300000),
        inheritance_tax_pct: 12.5,
        est_estate_tax: M(1250000),
        guardian_name: 'Aunt Maria',
        can_enroll_term_life: true,
        businesses: [{ entity_id: 801, name: 'Alpha Tech', heir_name: '' }],
      },
      items: [{ entity_id: 22, name: 'Alex Child', relation: 'Child', is_child: true, age_years: 16 }],
    },
  }, onApply);
  assert.match(pEl.innerHTML, /Aunt Maria/);
  assert.match(pEl.innerHTML, /12\.5%/);
  pEl.querySelector('#btn-write-heir-letter').click();
  dom.documentObj.getElementById('heir-letter-txt').value = 'Stay kind.';
  dom.documentObj.getElementById('dlg-heir-letter-submit').click();
  await flush();
  assert.equal(calls.at(-1).cmd, 'write_heir_letter');
  assert.equal(calls.at(-1).payload.heir_letter, 'Stay kind.');

  pEl.querySelector('[data-assign-biz-heir="801"]').click();
  dom.documentObj.getElementById('dlg-assign-biz-heir-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'assign_business_heir', payload: { business_id: 801, heir_id: 22 } });

  // 6. Chronicle: Pin Memory Anchor button alongside Star toggle
  const chronEl = dom.ensureEl('chronicle-list');
  renderChronicle([{ seq: 105, date: 'May 2032', domain: 'life', sentiment: 'positive', importance: 'milestone', text: 'Graduated with honors.' }], onApply);
  assert.ok(chronEl.querySelector('[data-pin-seq="105"]'));
  assert.ok(chronEl.querySelector('[data-star-seq="105"]'));
  chronEl.querySelector('[data-pin-seq="105"]').click();
  dom.documentObj.getElementById('pin-anchor-caption').value = 'Best day ever';
  dom.documentObj.getElementById('dlg-pin-memory-anchor-submit').click();
  await flush();
  assert.deepEqual(calls.at(-1), { cmd: 'pin_memory_anchor', payload: { chronicle_seq: 105, caption: 'Best day ever' } });
});
