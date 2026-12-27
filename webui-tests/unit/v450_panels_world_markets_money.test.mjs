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
      getContext() { return { drawImage() {} }; },
      toDataURL() { return 'data:image/png;base64,AAAA'; },
      showModal() { el.open = true; },
      close() { el.open = false; this.dispatchEvent('close'); },
      focus() {},
      setSelectionRange() {},
      scrollIntoView() {},
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v || '');
        children.length = 0;
        parsedNodes.length = 0;
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|tr|g|path|form|details|summary|canvas|svg)\b([^>]*)>/gi;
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
      for (const root of docMap.values()) {
        if (matchesSelector(root, sel)) out.push(root);
        out.push(...root.querySelectorAll(sel));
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

const { state } = await import('../../internal/webui/assets/js/state.js');
const {
  openHospitalityModal,
  openRelocateCountryModal,
  openCityCompareModal,
  openTripModal,
  openLanguageCourseModal,
  openWillModal,
} = await import('../../internal/webui/assets/js/panels/world_modals.js');
const { renderWorldGroup } = await import('../../internal/webui/assets/js/panels/world_group.js');
const { renderTradeTicket, openAutoInvestModal, renderFullMarkets } = await import('../../internal/webui/assets/js/panels/markets_modals.js');
const { renderMoneyGroup } = await import('../../internal/webui/assets/js/panels/money_group.js');
const { renderPeopleGroup } = await import('../../internal/webui/assets/js/panels/people_group.js');
const { renderDeathModal } = await import('../../internal/webui/assets/js/panels/death_modal.js');

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});
const flush = () => new Promise((r) => setTimeout(r, 0));

test('v450 world_modals: hospitality, relocate, city compare, trip, language course, and will modals execute all handlers', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  let previewShouldFail = false;
  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    if (req.method === 'sim.preview') {
      if (previewShouldFail) return JSON.stringify({ error: { code: -32000, message: 'preview error' } });
      return JSON.stringify({ result: { valid: true, guaranteed_deltas: [{ label: 'Stress', delta: '-15', tone: 'pos' }] } });
    }
    return JSON.stringify({ result: {} });
  };

  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      calls.length = 0;

      // 1. Hospitality modal
      const hDlg = dom.ensureEl('dlg-hospitality-modal', 'dialog');
      const hBody = dom.ensureEl('hospitality-modal-body', 'div');
      dom.ensureEl('dlg-hospitality-modal-title', 'strong');
      openHospitalityModal({ entity_id: 99, name: 'Sakura Bistro', origin_cuisine_iso3: 'JPN', menu_tier: 'bistro', hygiene_budget_tier: 'standard' }, onApply);
      assert.equal(hDlg.open, true);
      const cuiSel = hBody.querySelector('#hosp-cuisine-modal');
      cuiSel.value = 'FRA';
      hBody.querySelector('[data-hosp-menu="fine_dining"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'set_restaurant_ops', payload: { business_id: 99, menu_tier: 'fine_dining', origin_cuisine_iso3: 'FRA' } });

      openHospitalityModal({ entity_id: 99, name: 'Sakura Bistro' }, onApply);
      hBody.querySelector('[data-hosp-hyg="strict"]').click();
      await flush();
      assert.equal(calls.at(-1).payload.hygiene_budget_tier, 'strict');
      openHospitalityModal({ entity_id: 99, name: 'Sakura Bistro' }, onApply);
      hBody.querySelector('[data-close="dlg-hospitality-modal"]').click();
      assert.equal(hDlg.open, false);

      // 2. Relocate country modal (active city + catalog promote city + invalid empty city + visa + naturalization + locked)
      const rDlg = dom.ensureEl('dlg-relocate-country', 'dialog');
      const rBody = dom.ensureEl('relocate-country-modal-body', 'div');
      const rFoot = dom.ensureEl('relocate-country-modal-foot', 'div');
      dom.ensureEl('dlg-relocate-country-title', 'strong');
      const targetCountry = {
        iso3: 'DEU',
        country_name: 'Germany',
        visa_status: 'Permit held',
        active_visas: ['EU Blue Card'],
        col_index: 72,
        cities: [
          { def_id: 'berlin', name: 'Berlin', col_index: 75, median_wage_text: '€4,200', move_months: 2 },
          { def_id: 'munich', name: 'Munich', col_index: 84, median_wage_text: '€4,800', move_months: 3 },
          { def_id: '', name: 'Unknown Town', col_index: 50 },
        ],
      };
      const mobData = {
        meta: {
          relocate_cities: [
            { country_iso3: 'DEU', city_id: 42, def_id: 'berlin', name: 'Berlin', move_cost_text: '$3,200', eligible_now: true, is_current: false },
          ],
        },
        items: [
          { kind: 'blue_card', name: 'Blue Card', already_held: true, fee_text: '€100', odds_text: '100%' },
          { kind: 'work_visa', name: 'Work Visa', eligible: true, command_type: 'apply_visa', fee_text: '€75', odds_text: '80%' },
          { kind: 'naturalization', name: 'Citizenship', eligible: true, command_type: 'apply_naturalization', fee_text: '€255', odds_text: '95%' },
          { kind: 'golden_visa', name: 'Investor Visa', eligible: false, blocked: 'Need €500k' },
        ],
      };
      openRelocateCountryModal(targetCountry, mobData, onApply);
      assert.equal(rDlg.open, true);
      assert.match(rBody.innerHTML, /Need €500k/);

      const cityBtns = rBody.querySelectorAll('[data-rel-city-id]');
      assert.equal(cityBtns.length, 3);
      cityBtns[0].click(); // relocate with city_id 42
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'relocate', payload: { target_city_id: 42 } });

      openRelocateCountryModal(targetCountry, mobData, onApply);
      rBody.querySelectorAll('[data-rel-city-id]')[1].click(); // promote_and_relocate with def_id munich
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'promote_and_relocate', payload: { global_city_id: 'munich' } });

      openRelocateCountryModal(targetCountry, mobData, onApply);
      rBody.querySelectorAll('[data-rel-city-id]')[2].click(); // empty id & def -> inline error
      await flush();
      assert.ok(rBody.querySelector('#relocate-modal-error').textContent.length > 0);

      rBody.querySelector('[data-rel-visa-cmd="apply_visa"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'apply_visa', payload: { target_iso3: 'DEU', kind: 'work_visa' } });

      openRelocateCountryModal(targetCountry, mobData, onApply);
      rBody.querySelector('[data-rel-visa-cmd="apply_naturalization"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'apply_naturalization', payload: { target_iso3: 'DEU' } });

      // No cities + no visa access branch
      openRelocateCountryModal({ iso3: 'JPN', country_name: 'Japan', visa_status: 'Visa Required', cities: [] }, { meta: {}, items: [] }, onApply);
      rFoot.querySelector('[data-close="dlg-relocate-country"]').click();
      assert.equal(rDlg.open, false);

      // 3. City compare modal
      const cDlg = dom.ensureEl('dlg-city-compare', 'dialog');
      const cBody = dom.ensureEl('city-compare-modal-body', 'div');
      const cFoot = dom.ensureEl('city-compare-modal-foot', 'div');
      dom.ensureEl('dlg-city-compare-title', 'strong');
      state.bundle = { overview: { country_iso3: 'USA', city_name: 'Austin' } };
      state.worldCountries = [{ iso3: 'USA', effective_tax_pct: 24.5 }];
      let relOpened = 0;
      openCityCompareModal(targetCountry, {
        items: [
          { country_iso3: 'USA', gross_income: M(800000), living_cost: M(420000), net_surplus: M(220000), eff_tax_pct: 24 },
          { country_iso3: 'DEU', city_name: 'Berlin', gross_income: M(720000), living_cost: M(350000), net_surplus: M(240000), eff_tax_pct: 32 },
        ],
      }, () => { relOpened++; });
      assert.equal(cDlg.open, true);
      assert.match(cBody.innerHTML, /32\.0%/);
      cFoot.querySelector('#btn-cmp-open-relocate').click();
      assert.equal(relOpened, 1);
      assert.equal(cDlg.open, false);
      openCityCompareModal({ iso3: 'JPN', country_name: 'Japan', income_tax: 0.30, col_index: 80 }, { items: [] }, null);
      cFoot.querySelector('[data-close="dlg-city-compare"]').click();
      assert.equal(cDlg.open, false);

      // 4. Trip modal (abroad + domestic + preview success & error)
      const tDlg = dom.ensureEl('dlg-trip', 'dialog');
      const tBody = dom.ensureEl('trip-modal-body', 'div');
      const tFoot = dom.ensureEl('trip-modal-foot', 'div');
      dom.ensureEl('dlg-trip-title', 'strong');
      previewShouldFail = false;
      openTripModal({ iso3: 'JPN', country_name: 'Japan', active: true }, { items: [{ iso3: 'JPN', visa_required: true, cost_text: '$2,400' }] }, false, onApply);
      await flush();
      assert.match(tBody.querySelector('#trip-preview-box').innerHTML, /Stress/);
      const stSel = tBody.querySelector('#trip-style-select');
      const cpSel = tBody.querySelector('#trip-companions-select');
      stSel.value = 'luxury';
      stSel.dispatchEvent('change');
      cpSel.value = 'partner';
      cpSel.dispatchEvent('change');
      await flush();
      tFoot.querySelector('#btn-submit-trip').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'take_vacation', payload: { mode: 'abroad', trip_style: 'luxury', companions: 'partner', target_iso3: 'JPN' } });

      previewShouldFail = true;
      openTripModal({ iso3: 'USA', country_name: 'USA' }, { items: [] }, true, onApply);
      await flush();
      tFoot.querySelector('[data-close="dlg-trip"]').click();
      assert.equal(tDlg.open, false);

      // 5. Language course modal (fluent C2 locked + non-fluent levels)
      const lDlg = dom.ensureEl('dlg-lang-course', 'dialog');
      const lBody = dom.ensureEl('lang-course-modal-body', 'div');
      const lFoot = dom.ensureEl('lang-course-modal-foot', 'div');
      dom.ensureEl('dlg-lang-course-title', 'strong');
      openLanguageCourseModal(
        { iso3: 'CHE', country_name: 'Switzerland' },
        { meta: { languages: [{ id: 'german', fluency: 92 }, { id: 'french', fluency: 45 }, { id: 'italian', fluency: 10 }] } },
        onApply,
      );
      assert.equal(lDlg.open, true);
      assert.match(lBody.innerHTML, /C2/);
      const pickLangBtn = lBody.querySelector('[data-pick-lang-id]');
      assert.ok(pickLangBtn);
      pickLangBtn.click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'take_language_course');
      openLanguageCourseModal({ iso3: 'CHE', country_name: 'Switzerland' }, { meta: { languages: [] } }, onApply);
      lFoot.querySelector('[data-close="dlg-lang-course"]').click();
      assert.equal(lDlg.open, false);

      // 6. Will modal
      const wDlg = dom.ensureEl('dlg-will-modal', 'dialog');
      const wBody = dom.ensureEl('will-modal-body', 'div');
      dom.ensureEl('dlg-will-modal-title', 'strong');
      openWillModal({
        meta: { will_preset: 'primary_heir' },
        items: [{ entity_id: 501, name: 'Elena', relation: 'Daughter' }],
      }, onApply);
      assert.equal(wDlg.open, true);
      wBody.querySelector('#est-will-preset').value = 'charity_legacy';
      wBody.querySelector('#est-primary-heir').value = '501';
      wBody.querySelector('#btn-save-will-modal').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'set_will', payload: { preset: 'charity_legacy', primary_heir_id: 501 } });
      openWillModal({ meta: {}, items: [] }, onApply);
      wBody.querySelector('[data-close="dlg-will-modal"]').click();
      assert.equal(wDlg.open, false);
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v450 world_group: map/table views, filters, overlays, search, inspector modals, and world news', () => {
  const el = dom.ensureEl('world-content', 'div');
  dom.ensureEl('world-planners-sub', 'div');
  dom.ensureEl('dlg-relocate-country', 'dialog');
  dom.ensureEl('relocate-country-modal-body', 'div');
  dom.ensureEl('relocate-country-modal-foot', 'div');
  dom.ensureEl('dlg-city-compare', 'dialog');
  dom.ensureEl('city-compare-modal-body', 'div');
  dom.ensureEl('city-compare-modal-foot', 'div');
  dom.ensureEl('dlg-trip', 'dialog');
  dom.ensureEl('trip-modal-body', 'div');
  dom.ensureEl('trip-modal-foot', 'div');
  dom.ensureEl('dlg-lang-course', 'dialog');
  dom.ensureEl('lang-course-modal-body', 'div');
  dom.ensureEl('lang-course-modal-foot', 'div');

  const countries = [
    { iso3: 'USA', country_name: 'United States', region: 'north_america', visa_status: 'Citizen', passports: ['USA'], visa_free_count: 185, gdp_per_capita_usd: 76000, col_index: 100, effective_tax_pct: 24, healthcare_score: 78, safety_score: 72, cities_count: 10, active: true },
    { iso3: 'DEU', country_name: 'Germany', region: 'western_europe', visa_status: 'Visa-Free', active_visas: ['Work'], gdp_per_capita_usd: 54000, col_index: 74, effective_tax_pct: 34, healthcare_score: 88, safety_score: 84, cities_count: 1, active: true },
    { iso3: 'JPN', country_name: 'Japan', region: 'east_asia', visa_status: 'Closed', gdp_growth: 0.014, col_index: 70, income_tax: 0.30, healthcare_score: 92, safety_score: 94, cities_count: 5, active: false },
  ];

  // Empty countries -> skeleton
  renderWorldGroup('map', [], {}, null);
  assert.match(el.innerHTML, /skel/);

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    dom.documentObj.documentElement.lang = lang;
    state.bundle = { overview: { age_years: 28, country_iso3: 'USA' } };
    state.mapSelectedIso = 'DEU';
    state.atlasView = 'table';
    state.atlasSearch = 'ger';
    state.globalCityResults = [{ city_name: 'Munich', country_iso3: 'DEU', city_def_id: 'munich' }];
    let searched = '';
    let studyAbroadISO = '';
    const views = {
      geo: { meta: { active_corridors: 3, escrow_total: M(0) }, items: [] },
      mobility: { meta: { passports: ['USA'], tax_residency_iso3: 'USA', tax_regime_text: 'Worldwide', languages: [] }, items: [] },
      migration_arcs: { meta: { current_iso3: 'USA', birth_iso3: 'USA' }, items: [] },
      world_news: { items: [{ date: '2026-05 (M5)', domain: 'economy', sentiment: 'positive', importance: 'major', affects_actor: true, text: 'Global trade boom' }] },
      onSearchGlobalCities: (q) => { searched = q; },
      onOpenStudyAbroadModal: (t) => { studyAbroadISO = t.iso3; },
    };

    renderWorldGroup('map', countries, views, async () => true);
    assert.match(el.innerHTML, /Munich/);

    // Exercise search, visa filters, overlays, view switcher, inspector actions
    const searchInp = el.querySelector('#atlas-unified-search');
    searchInp.value = 'de';
    searchInp.dispatchEvent('input');
    assert.equal(searched, 'de');

    el.querySelector('[data-atlas-visa-filter="visa_free"]').click();
    el.querySelector('[data-atlas-visa-filter="visa_req"]').click();
    el.querySelector('[data-atlas-visa-filter="active"]').click();
    el.querySelector('[data-atlas-visa-filter="all"]').click();
    el.querySelector('[data-map-ov="col"]').click();
    el.querySelector('[data-map-ov="visa"]').click();
    el.querySelector('[data-map-ov="geo"]').click();
    el.querySelector('[data-atlas-view="map"]').click();
    assert.equal(state.atlasView, 'map');

    // Inspector actions (lang, study abroad, trip, compare, relocate, passport strip active visa button)
    state.atlasSearch = '';
    renderWorldGroup('map', countries, views, async () => true);
    el.querySelector('[data-atlas-lang="DEU"]').click();
    el.querySelector('[data-atlas-study-abroad="DEU"]').click();
    assert.equal(studyAbroadISO, 'DEU');
    el.querySelector('[data-atlas-trip="DEU"]').click();
    el.querySelector('[data-atlas-compare="DEU"]').click();
    el.querySelector('[data-atlas-relocate-modal="DEU"]').click();
    el.querySelector('[data-open-relocate-iso="DEU"]').click();

    // City search hit relocate button
    state.atlasSearch = 'mu';
    renderWorldGroup('map', countries, views, async () => true);
    el.querySelector('[data-atlas-relocate-city="munich"]').click();

    // News subtab (populated + empty) + geo/remit subtabs
    renderWorldGroup('news', countries, views, async () => true);
    assert.match(el.innerHTML, /Global trade boom/);
    renderWorldGroup('news', countries, { world_news: { items: [] } }, async () => true);
    renderWorldGroup('geo', countries, views, async () => true);
    renderWorldGroup('macro', countries, views, async () => true);
    assert.equal(state.atlasView, 'table');
  }
  state.atlasSearch = '';
  state.globalCityResults = [];
});

test('v450 markets_modals & money_group: trade ticket, auto-invest, full markets, and business/offshore flows', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    if (req.method === 'sim.preview') {
      return JSON.stringify({ result: { valid: true, guaranteed_deltas: [{ label: 'Cash', delta: '-$150', tone: 'neg' }] } });
    }
    return JSON.stringify({ result: {} });
  };

  dom.ensureEl('trade-ticket', 'div');
  const ttDlg = dom.ensureEl('dlg-trade-ticket', 'dialog');
  const ttBody = dom.ensureEl('trade-ticket-modal-body', 'div');
  const ttFoot = dom.ensureEl('trade-ticket-modal-foot', 'div');
  dom.ensureEl('dlg-trade-ticket-title', 'strong');
  const aiDlg = dom.ensureEl('dlg-auto-invest', 'dialog');
  const aiBody = dom.ensureEl('auto-invest-modal-body', 'div');
  const aiFoot = dom.ensureEl('auto-invest-modal-foot', 'div');
  dom.ensureEl('dlg-auto-invest-title', 'strong');
  dom.ensureEl('portfolio-summary', 'div');
  const mktTbl = dom.ensureEl('markets-full-table', 'div');
  dom.ensureEl('markets-extended-wrap', 'div');
  dom.ensureEl('money-markets-wrap', 'div');
  dom.ensureEl('money-planners-sub', 'div');
  const moneyEl = dom.ensureEl('money-content', 'div');
  dom.ensureEl('dlg-hospitality-modal', 'dialog');
  dom.ensureEl('hospitality-modal-body', 'div');

  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      state.bundle = {
        overview: { age_years: 30, city_id: 7, cash_local: M(5000000), currency: 'USD' },
        portfolio: { total_cash_reserve: M(5000000), total_equity_value: M(2000000), net_worth_reserve: M(7000000), total_debt_reserve: M(500000) },
        ui_visibility: { show_total_debt: true },
        action_availability: { items: [{ cmd_type: 'spinout_deep_tech', available: true }] },
      };
      calls.length = 0;

      // 1. Trade ticket modal: input qty -> buy -> sell -> close -> null market
      const market = { entity_id: 11, ticker: 'TECH', sector_id: 'tech', name: 'Global Tech ETF', price: M(15000), held_shares: 10, change_1m_pct: 4.5, country_iso3: 'USA' };
      state.tradeMarket = market;
      state.tradeLiq = { items: [{ label: '50%', qty_millis: 5000, gross_text: '$750' }] };
      renderTradeTicket(onApply);
      assert.equal(ttDlg.open, true);
      const qtyInp = ttBody.querySelector('#trade-buy-qty');
      qtyInp.value = '3';
      qtyInp.dispatchEvent('input');
      await flush();
      assert.match(ttBody.querySelector('#trade-est-cost').textContent, /450/);
      ttFoot.querySelector('#btn-trade-buy').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'buy_asset', payload: { market_id: 11, millis: 3000 } });

      state.tradeMarket = market;
      state.tradeLiq = { items: [{ label: '50%', qty_millis: 5000, gross_text: '$750' }] };
      renderTradeTicket(onApply);
      ttBody.querySelector('[data-sell-millis="5000"]').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'sell_asset', payload: { market_id: 11, millis: 5000 } });

      state.tradeMarket = market;
      renderTradeTicket(onApply);
      ttFoot.querySelector('#btn-close-ticket').click();
      assert.equal(state.tradeMarket, null);

      // 2. Auto-invest modal
      state.autoInvestMode = 'index';
      openAutoInvestModal(onApply);
      assert.equal(aiDlg.open, true);
      aiBody.querySelector('#ai-mode-sel').value = 'balanced_50_50';
      aiBody.querySelector('#ai-basis-sel').value = 'cash_surplus';
      aiBody.querySelector('#ai-pct-sel').value = '25';
      aiBody.querySelector('#ai-res-sel').value = '12';
      aiFoot.querySelector('#btn-ai-save').click();
      await flush();
      assert.deepEqual(calls.at(-1), {
        cmd: '__save_prefs__',
        payload: { auto_invest_mode: 'balanced_50_50', auto_invest_basis: 'cash_surplus', auto_invest_pct: 25, auto_invest_reserve_months: 12 },
      });

      // 3. Full markets + filter + sort + sell all + select trade
      const mkts = [
        market,
        { entity_id: 12, ticker: 'ENRG', sector_id: 'energy', name: 'Energy Index', price: M(8000), held_shares: 0, change_1m_pct: -2.1, country_iso3: 'GBR' },
      ];
      let picked = null;
      state.marketsSectorFilter = 'all';
      state.marketsSortBy = 'ticker';
      renderFullMarkets(state.bundle.portfolio, mkts, null, (m) => { picked = m; }, onApply);
      mktTbl.querySelector('#btn-open-auto-invest').click();
      mktTbl.querySelector('[data-trade-idx="0"]').click();
      assert.equal(picked.ticker, 'TECH');

      const sortSel = mktTbl.querySelector('#markets-sort-sel');
      sortSel.value = 'change_desc';
      sortSel.dispatchEvent('change');
      const sortSel2 = mktTbl.querySelector('#markets-sort-sel');
      sortSel2.value = 'held_desc';
      sortSel2.dispatchEvent('change');
      const secSel = mktTbl.querySelector('#markets-sector-filter');
      secSel.value = 'tech';
      secSel.dispatchEvent('change');
      mktTbl.querySelector('#btn-sell-all-assets').click();
      await flush();
      assert.deepEqual(calls.at(-1), { cmd: 'modern:sell_all_assets', payload: { sector_id: 'tech' } });

      // 4. Money group: businesses empty + populated + offshore modal + levers + exit + hospitality + expand
      renderMoneyGroup('businesses', state.bundle.portfolio, mkts, { businesses: { meta: { granted_patents_count: 1 }, items: [] } }, null, onApply);
      moneyEl.querySelector('[data-biz-start="1"]').click();
      assert.equal(calls.at(-1).cmd, 'start_business');
      moneyEl.querySelector('[data-biz-global="spinout_deep_tech"]').click();
      assert.equal(calls.at(-1).cmd, 'spinout_deep_tech');

      const popBiz = {
        businesses: {
          meta: { granted_patents_count: 2, tax_retainer_active: true },
          items: [
            { entity_id: 301, name: 'Bistro One', archetype: 'restaurant', is_hospitality: true, origin_cuisine_iso3: 'ITA', menu_tier: 'bistro', reputation_score: 82, hygiene_score: 90, venue_count: 2, star_rating: 4, can_expand_venue: true, headcount: 12, revenue: M(4000000), trailing_ebitda: M(900000), owner_equity: M(12000000) },
            { entity_id: 302, name: 'Lucky Star', archetype: 'casino', is_casino: true, casino_compliance: 65, casino_suspended: true, headcount: 20, venue_count: 1, revenue: M(8000000), trailing_ebitda: M(2000000), owner_equity: M(25000000) },
          ],
        },
      };
      renderMoneyGroup('businesses', state.bundle.portfolio, mkts, popBiz, null, onApply);
      moneyEl.querySelector('[data-biz-global="set_tax_retainer"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'set_tax_retainer', payload: { enable: false } });
      moneyEl.querySelector('[data-biz-global="offshore_transfer"]').click();
      await flush();
      const offFoot = dom.documentObj.getElementById('dlg-offshore-transfer-foot');
      assert.ok(offFoot);
      offFoot.querySelector('#dlg-offshore-transfer-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'offshore_transfer');
      assert.equal(calls.at(-1).payload.jurisdiction, 'CHE');

      moneyEl.querySelector('[data-biz-cmd="manage"]').click();
      assert.equal(calls.at(-1).cmd, 'set_business_levers');
      moneyEl.querySelector('[data-biz-cmd="exit_business"]').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'exit_business');
      moneyEl.querySelector('[data-open-hosp-modal="301"]').click();
      moneyEl.querySelector('[data-expand-venue="301"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'expand_venue_location', payload: { business_id: 301 } });

      // Subtab routing (markets, cashflow, balance, items, fo, planners)
      renderMoneyGroup('markets', state.bundle.portfolio, mkts, {}, null, onApply);
      renderMoneyGroup('items', state.bundle.portfolio, mkts, { items: { meta: {}, items: [] } }, null, onApply);
      renderMoneyGroup('fo', state.bundle.portfolio, mkts, { fo: { meta: {}, items: [] } }, null, onApply);
      renderMoneyGroup('planners', state.bundle.portfolio, mkts, { cashflow: { meta: {}, items: [] }, tax: { meta: {}, items: [] } }, null, onApply);
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
    state.marketsSectorFilter = 'all';
    state.marketsSortBy = 'ticker';
  }
});

test('v450 people_group & death_modal: estate trusts/charity/foundation, HoF village, bucket, retirement, and death exports', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    if (req.method === 'sim.preview') return JSON.stringify({ result: { valid: true } });
    return JSON.stringify({ result: {} });
  };

  const pEl = dom.ensureEl('people-content', 'div');
  dom.ensureEl('people-legacy-sub', 'div');
  dom.ensureEl('dlg-will-modal', 'dialog');
  dom.ensureEl('will-modal-body', 'div');
  dom.ensureEl('dlg-fire-calc', 'dialog');
  dom.ensureEl('fire-calc-modal-body', 'div');
  dom.ensureEl('fire-calc-modal-foot', 'div');
  const dBody = dom.ensureEl('death-summary-body', 'div');
  const dFoot = dom.ensureEl('death-modal-foot', 'div');
  dom.ensureEl('toast-bar', 'div');

  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return true; };

  try {
    for (const lang of ['en', 'ru']) {
      state.lang = lang;
      dom.documentObj.documentElement.lang = lang;
      state.bundle = {
        overview: { age_years: 62, country_iso3: 'USA', cash_local: M(90000000), currency: 'USD', name: 'Alex' },
        portfolio: { total_cash_reserve: M(90000000) },
        action_availability: { items: [] },
      };
      calls.length = 0;

      // 1. Estate: skeleton -> populated with child trust, donate, foundation, term life, will
      state.legacySub = 'estate';
      renderPeopleGroup('legacy', [], {}, onApply);
      assert.match(pEl.innerHTML, /skel/);

      const estViews = {
        estate: {
          meta: {
            heirship_label: 'Common Law',
            will_preset: 'charity_legacy',
            will_preset_label: 'Charity Legacy',
            probate_pct: 4,
            est_estate_tax: M(1200000),
            term_life_active: true,
            term_life_face: M(50000000),
            term_life_monthly: M(18000),
            can_enroll_term_life: true,
            foundation_min_local: M(25000000),
          },
          items: [{ entity_id: 701, name: 'Maya', relation: 'Daughter', is_child: true, age_years: 14 }],
        },
      };
      renderPeopleGroup('legacy', [], estViews, onApply);
      pEl.querySelector('#btn-open-will-modal').click();
      pEl.querySelector('[data-est-cmd="manage_term_life"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'manage_term_life', payload: { action: 'enroll', tier: '5x' } });
      pEl.querySelector('[data-est-cmd="cancel_term_life"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'manage_term_life', payload: { action: 'cancel' } });

      // Child trust modal
      pEl.querySelector('[data-est-cmd="create_child_trust"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-child-trust-foot').querySelector('#dlg-child-trust-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'create_child_trust');
      assert.equal(calls.at(-1).payload.child_id, 701);

      // Donate charity modal
      pEl.querySelector('[data-est-cmd="donate_charity"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-donate-charity-foot').querySelector('#dlg-donate-charity-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'donate_charity');

      // Foundation modal
      pEl.querySelector('[data-est-cmd="create_foundation"]').click();
      await flush();
      dom.documentObj.getElementById('dlg-create-foundation-foot').querySelector('#dlg-create-foundation-submit').click();
      await flush();
      assert.equal(calls.at(-1).cmd, 'create_foundation');

      // 2. HoF + trophy wall + my_grain + village diorama inspector + compare
      state.legacySub = 'hof';
      state.achFilter = 'all';
      const hofViews = {
        legacy_hof: [{ id: 'l1', full_name: 'Alex I', birth_country_iso3: 'USA', final_country_iso3: 'DEU', age_years: 84, peak_net_worth: M(50000000), children_count: 2, countries_lived: 3 }],
        hof_summary: {
          meta: { total_lives: 2, average_age: 82, max_dynasty_gen: 3, unique_birth_countries: 2 },
          items: [
            { id: 'l1', full_name: 'Alex I', birth_country_iso3: 'USA', final_country_iso3: 'DEU', age_years: 84, peak_net_worth: M(50000000), children_count: 2, countries_lived: 3 },
            { id: 'l2', full_name: 'Maya II', birth_country_iso3: 'DEU', final_country_iso3: 'JPN', age_years: 80, peak_net_worth: M(80000000), children_count: 1, countries_lived: 2 },
          ],
        },
        hof_compare: { meta: { found: true, age_delta: 4, peak_nw_delta: M(-30000000), children_delta: 1 } },
        trophy_wall: {
          meta: { unlocked_count: 1 },
          items: [
            { title: 'Centenarian', description: 'Live to 100', unlocked: true, progress: '100/100' },
            { title: 'Globetrotter', description: 'Visit 10 countries', unlocked: false, current: 4, target: 10, progress: '4/10' },
          ],
        },
        my_grain: {
          total_lives: 2,
          consistency_band: 'Balanced',
          dispersion_rms: 14.2,
          centroid_axes: [62, 48, 70, 55],
          centroid_archetype: 'L-C-R-M',
          centroid_name: 'Builder',
          centroid_desc: 'Long-term builder',
          signature_axis_name: 'Horizon',
          signature_pole_label: 'Legacy',
          signature_pole_key: 'L',
          sparkline: [{ gen: 1, axes: [60, 50, 70, 55] }],
          village_plots: [{ id: 'l1', full_name: 'Alex I', archetype_code: 'L-C-R-M', archetype_name: 'Builder', birth_country_iso3: 'USA', final_country_iso3: 'DEU', birth_year: 1990, end_year: 2074, age_years: 84, peak_net_worth: M(50000000), axes: [62, 48, 70, 55], highlights: ['Founded startup'] }],
        },
      };
      renderPeopleGroup('legacy', [], hofViews, onApply);
      pEl.querySelector('[data-ach-filter="unlocked"]').click();
      pEl.querySelector('[data-ach-filter="in_progress"]').click();
      pEl.querySelector('[data-ach-filter="all"]').click();
      const vNode = pEl.querySelector('[data-village-id="l1"]');
      if (vNode) {
        vNode.click();
        vNode.dispatchEvent({ type: 'keydown', key: 'Enter', preventDefault() {} });
        assert.match(pEl.querySelector('#village-plot-inspector').innerHTML, /Founded startup/);
      }

      // 3. Bucket list
      state.legacySub = 'bucket';
      renderPeopleGroup('legacy', [], {
        legacy_bucket: {
          items: [
            { id: 'b1', title: 'Write a Novel', category: 'culture', current: 1, target: 2, selected: false, completed: false },
            { id: 'b2', title: 'Retire Rich', category: 'wealth', completed: true },
          ],
        },
      }, onApply);
      pEl.querySelector('[data-toggle-bucket="b1"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'toggle_bucket_goal', payload: { goal_id: 'b1' } });

      // 4. Retirement + FIRE calculator + contribute + withdraw
      state.legacySub = 'retirement';
      renderPeopleGroup('legacy', [], {
        legacy_retirement: {
          meta: { stat_retire_age: 65, contrib_months: 300, projected_pension: M(280000), has_wrapper: true, wrapper_name: '401k', quick_10_amount: 50000, quick_10_text: '$500', quick_max_amount: 200000, quick_max_text: '$2,000', remaining_cap_text: '$15k' },
          items: [{ label: '401k', country: 'USA', balance: M(45000000), ytd_text: '$12k', withdraw_25_amount: 11250000, withdraw_25_text: '$112.5k' }],
        },
        multi_country_pensions: { items: [{ iso3: 'USA', months: 240, vest_months: 120, totalized: true, vested: true, est_monthly_display: '$2,100' }] },
      }, onApply);
      pEl.querySelector('#btn-open-fire-calc').click();
      pEl.querySelector('[data-ret-contrib="50000"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'contribute_retirement', payload: { amount: 50000 } });
      pEl.querySelector('[data-ret-wd-iso="USA"]').click();
      assert.deepEqual(calls.at(-1), { cmd: 'withdraw_retirement', payload: { country_iso3: 'USA', amount: 11250000 } });

      // 5. Death modal: 4-arg legacy signature + 5-arg full reflection + desktop save / browser blob / PNG / clipboard
      let heirPicked = null;
      let newLifeCount = 0;
      let evolvedCount = 0;
      const summary = {
        items: [{ entity_id: 801, name: 'Maya', relation: 'Daughter', age_years: 34, eligible: true }],
      };
      const reflection = {
        meta: {
          summary_note: 'A full life.',
          custom_epitaph: 'Always curious',
          farewells: ['Rest well'],
          unachieved_dreams: ['Climb Everest'],
          estranged_kin: ['Uncle Bob'],
          quirky_trivia: [{ label: 'Coffees', value: '14,200' }],
          cohort_peers: [{ name: 'Kenji', country_iso3: 'JPN', summary_text: 'Architect in Osaka' }],
          humanitarian_ngos: [{ name: 'MSF', domain_hint: 'msf.org', focus_text: 'Medical aid' }],
          crisis_helplines: [{ name: '988', phone: '988', url: '988lifeline.org' }],
          album: [{ title: 'Graduation', age_years: 22, detail: 'Honors', echoed: true }],
          biography_prompt: 'Write bio...',
          plain_text_summary: 'Plain bio...',
        },
        items: [{ label: 'Lifespan', actor_value: '84', benchmark_text: '79', delta_text: '+5', source_note: 'WHO' }],
      };

      const copied = [];
      const prevClip = globalThis.navigator?.clipboard;
      Object.defineProperty(globalThis, 'navigator', {
        value: { clipboard: { writeText: async (s) => { copied.push(s); } } },
        configurable: true,
      });

      const prevDesktop = globalThis.birthseedDesktop;
      const prevImage = globalThis.Image;
      const prevCreateURL = URL.createObjectURL;
      const prevRevokeURL = URL.revokeObjectURL;
      URL.createObjectURL = () => 'blob:mock';
      URL.revokeObjectURL = () => {};
      globalThis.Image = class MockImage {
        set src(_v) { if (this.onload) this.onload(); }
      };

      // 4-arg legacy signature
      renderDeathModal(summary, (id, pet) => { heirPicked = { id, pet }; }, () => { newLifeCount++; }, () => { evolvedCount++; });
      dFoot.querySelector('[data-heir-id="801"]').click();
      assert.equal(heirPicked.id, 801);
      dFoot.querySelector('#btn-death-newlife').click();
      dFoot.querySelector('#btn-death-evolved-world').click();
      assert.equal(newLifeCount, 1);
      assert.equal(evolvedCount, 1);

      // 5-arg full reflection + desktop saveTextFile (saved, canceled, error, string) + browser fallback + PNG + clipboard
      renderDeathModal(summary, reflection, (id, pet) => { heirPicked = { id, pet }; }, () => { newLifeCount++; }, () => { evolvedCount++; });
      assert.match(dBody.innerHTML, /Always curious/);

      globalThis.birthseedDesktop = { saveTextFile: async () => ({ saved: true, path: '/tmp/c.svg' }) };
      dBody.querySelector('#btn-lifecard-svg').click();
      await flush();
      globalThis.birthseedDesktop = { saveTextFile: async () => ({ canceled: true }) };
      dBody.querySelector('#btn-lifecard-svg').click();
      await flush();
      globalThis.birthseedDesktop = { saveTextFile: async () => ({ saved: false, error: 'Disk full' }) };
      dBody.querySelector('#btn-lifecard-svg').click();
      await flush();
      globalThis.birthseedDesktop = { saveTextFile: async () => '/tmp/saved.svg' };
      dBody.querySelector('#btn-lifecard-svg').click();
      await flush();
      globalThis.birthseedDesktop = undefined;
      dBody.querySelector('#btn-lifecard-svg').click();
      await flush();

      dBody.querySelector('#btn-lifecard-png').click();
      dBody.querySelector('#btn-copy-ai-prompt').click();
      dBody.querySelector('#btn-copy-plain-summary').click();
      assert.equal(copied.length, 2);

      globalThis.birthseedDesktop = prevDesktop;
      globalThis.Image = prevImage;
      URL.createObjectURL = prevCreateURL;
      URL.revokeObjectURL = prevRevokeURL;
      if (prevClip) Object.defineProperty(globalThis, 'navigator', { value: { clipboard: prevClip }, configurable: true });
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});
