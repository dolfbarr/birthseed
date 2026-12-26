import test from 'node:test';
import assert from 'node:assert/strict';

function setupDOM() {
  const elements = new Map();

  class FakeClassList {
    constructor(el) {
      this._el = el;
      this._set = new Set();
    }
    _syncFromAttr(str) {
      this._set = new Set(String(str || '').split(/\s+/).filter(Boolean));
    }
    _syncToAttr() {
      this._el._className = Array.from(this._set).join(' ');
    }
    add(...cls) { cls.forEach((c) => { if (c) this._set.add(c); }); this._syncToAttr(); }
    remove(...cls) { cls.forEach((c) => this._set.delete(c)); this._syncToAttr(); }
    toggle(c, force) {
      const on = force !== undefined ? Boolean(force) : !this._set.has(c);
      if (on) this._set.add(c);
      else this._set.delete(c);
      this._syncToAttr();
      return on;
    }
    contains(c) { return this._set.has(c); }
  }

  class FakeEl {
    constructor(tag = 'div', id = '') {
      this.tagName = tag.toUpperCase();
      this.id = id;
      this._className = '';
      this.classList = new FakeClassList(this);
      this.dataset = {};
      this.attrs = {};
      this._innerHTML = '';
      this.textContent = '';
      this.value = '';
      this.checked = false;
      this.disabled = false;
      this.open = false;
      this.style = {};
      this.listeners = new Map();
      this.children = [];
    }
    get className() { return this._className; }
    set className(v) { this._className = String(v || ''); this.classList._syncFromAttr(v); }
    get innerHTML() { return this._innerHTML; }
    set innerHTML(v) {
      this._innerHTML = String(v || '');
      this._rebuildVirtualChildren();
    }
    _rebuildVirtualChildren() {
      this.children = [];
      const tagRe = /<(button|input|select|option|tr|g|path|line|circle|rect|a)\b([^>]*)>/gi;
      let m;
      while ((m = tagRe.exec(this._innerHTML))) {
        const tag = m[1].toLowerCase();
        const attrStr = m[2] || '';
        const child = new FakeEl(tag, '');
        const attrRe = /([a-zA-Z0-9_-]+)(?:="([^"]*)")?/g;
        let am;
        while ((am = attrRe.exec(attrStr))) {
          const k = am[1];
          const val = am[2] !== undefined ? am[2] : '';
          child.attrs[k] = val;
          if (k === 'id') {
            child.id = val;
            elements.set(val, child);
          } else if (k === 'class') {
            child.className = val;
          } else if (k === 'value') {
            child.value = val;
          } else if (k === 'checked') {
            child.checked = true;
          } else if (k === 'disabled') {
            child.disabled = true;
          } else if (k.startsWith('data-')) {
            const camel = k.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
            child.dataset[camel] = val;
          }
        }
        this.children.push(child);
      }
    }
    setAttribute(k, v) { this.attrs[k] = String(v); }
    getAttribute(k) { return this.attrs[k] ?? null; }
    removeAttribute(k) { delete this.attrs[k]; }
    addEventListener(ev, fn) {
      if (!this.listeners.has(ev)) this.listeners.set(ev, []);
      this.listeners.get(ev).push(fn);
    }
    removeEventListener(ev, fn) {
      const list = this.listeners.get(ev) || [];
      this.listeners.set(ev, list.filter((f) => f !== fn));
    }
    dispatchEvent(evObj) {
      const type = typeof evObj === 'string' ? evObj : evObj.type;
      const list = this.listeners.get(type) || [];
      for (const fn of list) fn(typeof evObj === 'string' ? { type, target: this } : evObj);
    }
    click() {
      if (this.disabled) return;
      this.dispatchEvent({ type: 'click', target: this, stopPropagation() {}, preventDefault() {} });
    }
    showModal() { this.open = true; }
    close() { this.open = false; }
    focus() {}
    setSelectionRange() {}
    _matches(sel) {
      const s = sel.trim();
      if (s.startsWith('#')) return this.id === s.slice(1);
      if (s.startsWith('.')) return this.classList.contains(s.slice(1));
      const checkedRadio = s.match(/^input\[name="([^"]+)"\]:checked$/);
      if (checkedRadio) {
        return this.tagName === 'INPUT' && this.attrs.name === checkedRadio[1] && this.checked;
      }
      const attrEq = s.match(/^\[([a-zA-Z0-9_-]+)="([^"]*)"\]$/);
      if (attrEq) return this.attrs[attrEq[1]] === attrEq[2];
      const attrOnly = s.match(/^\[([a-zA-Z0-9_-]+)\]$/);
      if (attrOnly) return Object.prototype.hasOwnProperty.call(this.attrs, attrOnly[1]);
      return this.tagName.toLowerCase() === s.toLowerCase();
    }
    querySelectorAll(sel) {
      const parts = sel.split(',').map((p) => p.trim()).filter(Boolean);
      return this.children.filter((ch) => parts.some((p) => ch._matches(p)));
    }
    querySelector(sel) {
      return this.querySelectorAll(sel)[0] || null;
    }
  }

  const ensure = (id, tag = 'div') => {
    if (!elements.has(id)) elements.set(id, new FakeEl(tag, id));
    return elements.get(id);
  };

  globalThis.document = {
    documentElement: { lang: 'ru', dataset: {}, style: { setProperty() {} } },
    body: new FakeEl('body', 'body'),
    getElementById: (id) => elements.get(id) || null,
    querySelector: (sel) => {
      for (const el of elements.values()) {
        if (el._matches(sel)) return el;
      }
      return null;
    },
    querySelectorAll: (sel) => {
      const out = [];
      for (const el of elements.values()) {
        if (el._matches(sel)) out.push(el);
      }
      return out;
    },
    createElement: (tag) => new FakeEl(tag),
    addEventListener() {},
  };
  globalThis.window = {
    innerWidth: 1280,
    innerHeight: 800,
    addEventListener() {},
  };
  globalThis.localStorage = { getItem: () => null, setItem() {} };

  return { ensure, elements };
}

const M = (minor, symbol = '€', formatted = '') => ({
  minor_units: String(minor),
  symbol,
  formatted: formatted || `${symbol}${(minor / 100).toLocaleString('en-US')}`,
  display: {
    minor_units: String(minor),
    symbol,
    formatted: formatted || `${symbol}${(minor / 100).toLocaleString('en-US')}`,
  },
});

test('PT-45: Nuclear-Couple SVG Family Tree keeps couples adjacent, uses distinct midY lanes per family & top generation band headers', async () => {
  setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildFamilyTreeHTML } = await import('../../internal/webui/assets/js/render_viz.js');
  state.lang = 'ru';

  // Deliberately interleave ages so naive age-sorting would insert Aunt Elena (59) between Father Daniel (63) and Mother Victoria (54)!
  const treeHTML = buildFamilyTreeHTML({
    meta: {
      edges: [
        { from_id: 10, to_id: 11, kind: 'spouse' },
        { from_id: 12, to_id: 13, kind: 'spouse' },
        { from_id: 20, to_id: 21, kind: 'spouse' },
        { from_id: 22, to_id: 23, kind: 'spouse' },
        { from_id: 10, to_id: 20, kind: 'parent_child' },
        { from_id: 11, to_id: 20, kind: 'parent_child' },
        { from_id: 10, to_id: 22, kind: 'parent_child' },
        { from_id: 12, to_id: 21, kind: 'parent_child' },
        { from_id: 20, to_id: 30, kind: 'parent_child' },
        { from_id: 21, to_id: 30, kind: 'parent_child' },
        { from_id: 20, to_id: 31, kind: 'parent_child' },
        { from_id: 22, to_id: 32, kind: 'parent_child' },
        { from_id: 23, to_id: 32, kind: 'parent_child' },
      ],
    },
    items: [
      { person_id: 10, name: 'Дедушка Пётр', tier: 2, alive: true, age_years: 84, relation: 'paternal_grandfather', tier_label: 'Бабушки и дедушки' },
      { person_id: 11, name: 'Бабушка Мария', tier: 2, alive: true, age_years: 81, relation: 'paternal_grandmother', tier_label: 'Бабушки и дедушки' },
      { person_id: 12, name: 'Дедушка Иван', tier: 2, alive: true, age_years: 82, relation: 'maternal_grandfather', tier_label: 'Бабушки и дедушки' },
      { person_id: 13, name: 'Бабушка Анна', tier: 2, alive: true, age_years: 79, relation: 'maternal_grandmother', tier_label: 'Бабушки и дедушки' },
      { person_id: 20, name: 'Даниел (Отец)', tier: 1, alive: true, age_years: 63, relation: 'father', parent_ids: [10, 11], tier_label: 'Родители, дяди и тёти' },
      { person_id: 22, name: 'Елена (Тётя)', tier: 1, alive: true, age_years: 59, relation: 'aunt', parent_ids: [10, 11], tier_label: 'Родители, дяди и тёти' },
      { person_id: 21, name: 'Виктория (Мать)', tier: 1, alive: true, age_years: 54, relation: 'mother', parent_ids: [12, 13], tier_label: 'Родители, дяди и тёти' },
      { person_id: 23, name: 'Георгий (Дядя)', tier: 1, alive: true, age_years: 60, relation: 'uncle', tier_label: 'Родители, дяди и тёти' },
      { person_id: 30, name: 'Десислава', tier: 0, is_active: true, alive: true, age_years: 24, relation: 'self', parent_ids: [20, 21], tier_label: 'Ваше поколение: супруги, братья, сёстры и кузены' },
      { person_id: 31, name: 'Габриела', tier: 0, alive: true, age_years: 26, relation: 'sister', parent_ids: [20, 21], tier_label: 'Ваше поколение: супруги, братья, сёстры и кузены' },
      { person_id: 32, name: 'Николай (Кузен)', tier: 0, alive: true, age_years: 28, relation: 'cousin', parent_ids: [22, 23], tier_label: 'Ваше поколение: супруги, братья, сёстры и кузены' },
    ],
  });

  // 1. Clean horizontal marriage bars for all 4 couples
  const marriageLines = [...treeHTML.matchAll(/class="ftree-marriage-line"[^>]*x1="([\d.]+)"[^>]*x2="([\d.]+)"/g)];
  assert.equal(marriageLines.length, 4, 'Expected 4 inline marriage bars for the 4 nuclear couples');
  for (const ml of marriageLines) {
    const gap = Number(ml[2]) - Number(ml[1]);
    assert.ok(gap > 0 && gap <= 30, `Married spouses must be strictly adjacent (gap=${gap}px, no unrelated node between them!)`);
  }

  // 2. Distinct midY lanes for unrelated nuclear families dropping from Parents tier (20+21 vs 22+23)
  const branchLanes = [...treeHTML.matchAll(/class="ftree-branch-line"\s+data-family-unit="([^"]+)"\s+data-mid-y="([\d.]+)"/g)];
  const parentTierBranches = branchLanes.filter((m) => m[1].startsWith('u-1-'));
  assert.equal(parentTierBranches.length, 2, 'Expected 2 distinct parent-tier nuclear family branches');
  assert.notEqual(parentTierBranches[0][2], parentTierBranches[1][2], 'Unrelated nuclear families must NEVER share the same horizontal bus midY!');

  // 3. Non-occluding left generation rail strictly left of all nodes (ZERO text-vs-node or line overlap, SA-55!)
  const bandRects = [...treeHTML.matchAll(/class="ftree-band-hdr" data-tier="(-?\d+)"[\s\S]*?<rect class="ftree-band-bg"[^>]*x="([\d.]+)"[^>]*y="([\d.]+)"[^>]*width="([\d.]+)"[^>]*height="([\d.]+)"/g)];
  const nodeRects = [...treeHTML.matchAll(/data-tier="(-?\d+)"[\s\S]*?<rect class="ftree-node-rect"[^>]*x="([\d.]+)"[^>]*y="([\d.]+)"/g)];
  assert.equal(bandRects.length, 3, 'Expected 3 generation band headers');
  for (const b of bandRects) {
    const tier = b[1];
    const bandRight = Number(b[2]) + Number(b[4]);
    const tierNodes = nodeRects.filter((n) => n[1] === tier);
    assert.ok(tierNodes.length > 0);
    for (const n of tierNodes) {
      assert.ok(bandRight < Number(n[2]), `Left-rail band right (${bandRight}) must sit strictly left of node x (${n[2]}) for tier ${tier}`);
    }
  }
});

test('SYS-05 & PT-48: Wide charts use active display currency (never hardcoded $) and Sankey shows balanced deficit flow with minNodeH >= 28', async () => {
  setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildFullTrajectorySVG, buildFIRECurveSVG, buildCashflowSankeySVG } = await import('../../internal/webui/assets/js/render_viz.js');
  state.lang = 'ru';
  state.displayCurrency = 'eur';
  state.bundle = { overview: { cash_reserve: M(420000, '€') }, portfolio: { net_worth_reserve: M(1200000, '€') } };

  const traj = buildFullTrajectorySVG(
    [{ tick: 1, date: '2026-01', nw: 100000n }, { tick: 13, date: '2027-01', nw: 250000n }],
    '1y',
  );
  assert.ok(traj.includes('€'), 'Trajectory Y-axis must use active € currency symbol');
  assert.ok(!traj.includes('$'), 'Trajectory Y-axis must NOT hardcode $ when display currency is €');

  const fire = buildFIRECurveSVG(
    [{ age: 30, net_worth_usd: 50000 }, { age: 50, net_worth_usd: 900000 }],
    M(100000000, '€'),
  );
  assert.ok(fire.includes('€'), 'FIRE curve axis must use € display currency');
  assert.ok(!fire.includes('$'), 'FIRE curve axis must NOT hardcode $');

  // Deficit Sankey: income €1,272, expenses €1,546 -> deficit €274
  const sankey = buildCashflowSankeySVG({
    total_income: M(127200, '€'),
    total_tax: M(38700, '€'),
    total_housing: M(22400, '€'),
    total_living: M(93500, '€'),
    total_debt_service: M(0, '€'),
    has_debt: false,
  }, [
    { group: 'active_income', amount: M(127200, '€') },
  ], 'month');
  assert.ok(sankey.includes('Поток'), 'Sankey center bar must display balanced flow title');
  assert.ok(sankey.includes('Из сбер.'), 'Sankey center bar must explain savings draw when deficit > 0');
  const heights = [...sankey.matchAll(/<rect x="(?:164|576)"[^>]*height="([\d.]+)"/g)].map((m) => Number(m[1]));
  assert.ok(heights.length >= 4);
  for (const h of heights) {
    assert.ok(h >= 28, `Every Sankey node height must be >= 28px to avoid 2-line label overlap (got ${h})`);
  }
});

test('PT-32, PT-33, PT-63, PT-64: Stitch World Atlas + 4 Clean Modals emit schema-valid payloads with zero TUI brackets or orphaned pages', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const {
    renderWorldGroup,
    openRelocateCountryModal,
    openCityCompareModal,
    openTripModal,
    openLanguageCourseModal,
  } = await import('../../internal/webui/assets/js/render_center.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 28, country_iso3: 'BGR', city_name: 'София' } };
  const worldEl = ensure('world-content');
  ensure('world-planners-sub');
  ensure('dlg-relocate-country', 'dialog');
  const relBody = ensure('relocate-country-modal-body');
  ensure('dlg-relocate-country-title');
  ensure('dlg-city-compare', 'dialog');
  const cmpBody = ensure('city-compare-modal-body');
  ensure('dlg-city-compare-title');
  ensure('dlg-trip', 'dialog');
  const tripBody = ensure('trip-modal-body');
  ensure('dlg-trip-title');
  ensure('dlg-lang-course', 'dialog');
  const langBody = ensure('lang-course-modal-body');
  ensure('dlg-lang-course-title');

  const countries = [
    {
      iso3: 'BGR', name: 'Болгария', country_name: 'Болгария', region: 'Европа', currency: 'BGN', active: true,
      gdp_growth: 0.024, gdp_per_capita_usd: 15800, col_index: 52, effective_tax_pct: 10.0, healthcare_score: 74, safety_score: 78, stability: 76,
      visa_status: 'Гражданство', visa_free_count: 178, passports: ['BGR'], active_visas: [],
    },
    {
      iso3: 'JPN', name: 'Япония', country_name: 'Япония', region: 'Азия', currency: 'JPY', active: true,
      gdp_growth: 0.011, gdp_per_capita_usd: 41800, col_index: 98, effective_tax_pct: 31.5, healthcare_score: 93, safety_score: 94, stability: 90,
      visa_status: 'Без виз · 90 дн.', visa_free_count: 178, passports: ['BGR'], active_visas: ['Рабочая виза'],
      cities: [{ def_id: 'jpn_tokyo', name: 'Токио', col_index: 102, median_wage_text: '€3,400', move_months: 2 }],
    },
    {
      iso3: 'RUS', name: 'Россия', country_name: 'Россия', region: 'Европа', currency: 'RUB', active: false,
      gdp_growth: 0.015, gdp_per_capita_usd: 14500, col_index: 46, effective_tax_pct: 13.0, healthcare_score: 70, safety_score: 62, stability: 55,
      visa_status: 'Нужна виза', visa_free_count: 178, passports: ['BGR'], active_visas: [],
    },
  ];
  state.worldCountries = countries;
  state.mapSelectedIso = 'JPN';
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. Stitch Atlas: Passport strip + KPIs + zero Relocated Planners bottom card
  renderWorldGroup('map', countries, {
    geo: { meta: { active_corridors: 0, escrow_total: M(0) } },
    mobility: { meta: { passports: ['BGR'], tax_residency_iso3: 'BGR', tax_regime_text: 'ЕС' } },
  }, onApply);
  assert.ok(worldEl.innerHTML.includes('world-passport-strip'), 'Must render Passports/Visas/Residency strip');
  assert.ok(worldEl.innerHTML.includes('178'), 'Must display visa-free count');
  assert.ok(worldEl.innerHTML.includes('93/100') && worldEl.innerHTML.includes('94/100'), 'Must display Stitch Healthcare & Safety KPIs');
  assert.ok(!worldEl.innerHTML.includes('Планировщики переезда, виз и FIRE'), 'Legacy bottom Relocated Planners link card must be deleted');
  assert.ok(!worldEl.innerHTML.includes('Каталог 186'), 'Must not expose SimLOD dev jargon');

  // 2. Relocate Modal (#dlg-relocate-country): Wave 1 cities + zero raw TUI brackets
  openRelocateCountryModal(countries[1], {
    meta: { relocate_cities: [] },
    items: [
      { command_type: 'apply_visa', kind: 'skilled_work', name: 'Рабочая виза', fee_text: '€450', odds_text: '[Разрешено] 82%', eligible: true, already_held: false },
      { command_type: 'apply_visa', kind: 'spouse_family', name: 'Семейная виза', fee_text: '€200', odds_text: '[Недоступно]', eligible: false, blocked: '[Нужно: Брак с гр./ПМЖ]' },
    ],
  }, onApply);
  assert.ok(relBody.innerHTML.includes('Токио'));
  assert.ok(relBody.innerHTML.includes('Переезд ~2 мес.'));
  assert.ok(!relBody.innerHTML.includes('[Разрешено]'), 'Raw TUI [Разрешено] bracket must be stripped');
  assert.ok(!relBody.innerHTML.includes('[Нужно:'), 'Raw TUI [Нужно: bracket must be stripped');
  assert.ok(!relBody.innerHTML.includes('[Недоступно]'), 'Raw TUI [Недоступно] bracket must be stripped');
  assert.ok(relBody.innerHTML.includes('<details'), 'Ineligible visa pathways must be collapsed in <details>');
  relBody.querySelector('[data-rel-city-def="jpn_tokyo"]').click();
  assert.deepEqual(applied.at(-1), { cmd: 'promote_and_relocate', payload: { global_city_id: 'jpn_tokyo' } });

  // 3. City Compare Modal (#dlg-city-compare)
  openCityCompareModal(countries[1], {
    items: [
      { city_name: 'София', country_iso3: 'BGR', gross_income: M(160000), living_cost: M(95000), net_surplus: M(45000), eff_tax_pct: 10 },
      { city_name: 'Токио', country_iso3: 'JPN', gross_income: M(390000), living_cost: M(210000), net_surplus: M(110000), eff_tax_pct: 28.5, visa_status: 'Рабочая виза' },
    ],
  }, null);
  assert.ok(cmpBody.innerHTML.includes('София') && cmpBody.innerHTML.includes('Токио'));

  // 4. Trip Modal (#dlg-trip): omits target_iso3 for inactive SimLOD country RUS (PT-32!)
  openTripModal(countries[2], { items: [] }, false, onApply);
  tripBody.querySelector('#btn-submit-trip').click();
  assert.equal(applied.at(-1).cmd, 'take_vacation');
  assert.equal(applied.at(-1).payload.mode, 'abroad');
  assert.equal(applied.at(-1).payload.target_iso3, undefined, 'Inactive SimLOD country must NOT pass unknown target_iso3');

  // 5. Language Course Modal (#dlg-lang-course): canonical 'russian' instead of raw 'RUS' (PT-33!)
  openLanguageCourseModal(countries[2], { meta: { languages: [] } }, onApply);
  langBody.querySelector('[data-pick-lang-id="russian"]').click();
  assert.deepEqual(applied.at(-1), { cmd: 'take_language_course', payload: { language_id: 'russian' } });
});

test('PT-04, PT-26..PT-28, PT-39, PT-43, PT-44, PT-64, SYS-02: Zero inline mutation forms, Education gating, 2x2 Mortgage, Bucket List math & Family Planning', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const {
    renderLifeGroup,
    renderPeopleGroup,
    renderFullMarkets,
    openEducationEnrollModal,
    openPropertyBuyModal,
    openFamilyPlanningModal,
  } = await import('../../internal/webui/assets/js/render_center.js');

  state.lang = 'ru';
  const lifeEl = ensure('life-content');
  const peopleEl = ensure('people-content');
  ensure('portfolio-summary');
  const mktsEl = ensure('markets-full-table');
  ensure('trade-ticket');
  ensure('markets-extended-wrap');
  ensure('dlg-education-enroll', 'dialog');
  const eduBody = ensure('edu-enroll-modal-body');
  ensure('dlg-property-buy', 'dialog');
  const propBody = ensure('property-buy-modal-body');
  ensure('dlg-family-planning', 'dialog');
  const fpBody = ensure('family-planning-modal-body');
  ensure('dlg-fire-calculator', 'dialog');
  const fireBody = ensure('fire-calculator-modal-body');
  ensure('dlg-auto-invest', 'dialog');
  ensure('auto-invest-modal-body');

  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. Toddler (<6) Education hidden behind friendly emptyState
  state.bundle = { overview: { age_years: 2, country_iso3: 'BGR' }, ui_visibility: { show_university: false } };
  renderLifeGroup('education', { education: { meta: {}, items: [] }, credentials: { items: [] } }, onApply);
  assert.ok(!lifeEl.innerHTML.includes('Поступить в университет'));
  assert.ok(!lifeEl.innerHTML.includes('career-roadmap-card'));

  // 2. Age 18 Education enrollment filters out ineligible PhD and syncs study_abroad
  state.bundle = { overview: { age_years: 18, country_iso3: 'BGR' }, ui_visibility: { show_university: true } };
  openEducationEnrollModal({
    meta: {
      country_iso3: 'BGR',
      study_abroad: [{ iso3: 'DEU', name: 'Германия', is_home: false }],
    },
    items: [
      { kind: 'degree', tier: 'bachelors', label: 'Бакалавриат', months: 48, eligible: true },
      { kind: 'degree', tier: 'phd', label: 'Доктор наук (PhD)', months: 48, eligible: false, prereq_text: 'Требуется магистратура' },
      { kind: 'faculty', id: 'cs_ict', label: 'Информатика', specializations: [] },
    ],
  }, onApply);
  const degSelectHtml = eduBody.innerHTML.split('id="edu-deg-select"')[1].split('</select>')[0];
  assert.ok(degSelectHtml.includes('value="bachelors"'), 'Eligible Bachelors must be selectable');
  assert.ok(!degSelectHtml.includes('value="phd"'), 'Ineligible PhD must be filtered out of selectable options at age 18');
  assert.ok(eduBody.innerHTML.includes('id="btn-edu-open-atlas"'), 'SA-62: Study abroad country picker relocated to World Atlas');
  assert.ok(!eduBody.innerHTML.includes('id="edu-country-select"'), 'SA-62: Cluttered inline country dropdown removed from enrollment modal');

  // 3. Property Buy Modal: 2x2 grid + compact lockedAction + localized country
  state.worldCountries = [{ iso3: 'BGR', country_name: 'Болгария', name: 'Болгария' }];
  openPropertyBuyModal(
    { re_cities: [{ city_id: '1', city_name: 'София', country_iso3: 'BGR', is_local: true }] },
    {
      meta: { purchase_price_text: '€69,342', annual_rate_pct: 4.5, cash_purchase_text: '€69,342', can_cash_purchase: false },
      items: [
        { down_pct: 21, down_payment_text: '€14,562', monthly_payment_text: '€310', valid: false, error_text: 'Недостаточно средств для первоначального взноса по ипотеке (нужно €14,562)' },
        { down_pct: 31, down_payment_text: '€21,496', monthly_payment_text: '€270', valid: false, error_text: 'Недостаточно средств' },
        { down_pct: 50, down_payment_text: '€34,671', monthly_payment_text: '€195', valid: false, error_text: 'Недостаточно средств' },
        { down_pct: 100, down_payment_text: '€69,342', monthly_payment_text: '€0', valid: false, error_text: 'Недостаточно средств' },
      ],
    },
    onApply,
  );
  assert.ok(propBody.innerHTML.includes('card-grid-2'), 'Mortgage down-payment tiers must use 2x2 grid');
  assert.ok(propBody.innerHTML.includes('cmd-locked'), 'Unaffordable tiers must use compact lockedAction');
  assert.ok(propBody.innerHTML.includes('Болгария') && !propBody.innerHTML.includes('София · BGR'), 'Country name must be localized');

  // 4. Zero inline mutation selects in Career, Markets, and Estate
  state.bundle = { overview: { age_years: 28, country_iso3: 'BGR' }, ui_visibility: {} };
  renderLifeGroup('career', { career: { meta: { employed: true }, items: [] } }, onApply);
  assert.ok(!lifeEl.innerHTML.includes('<select'), 'Career view must contain ZERO bare inline <select> mutation forms');
  assert.ok(!lifeEl.innerHTML.includes('<table'), 'Empty Career jobs table must render emptyState() instead of bare <table>');

  renderFullMarkets(
    { net_worth_reserve: M(100000), total_cash_reserve: M(50000), total_equity_value: M(0) },
    [{ entity_id: 1, ticker: 'EQ', name: 'Global ETF', country_iso3: 'GLB', price: M(10000), change_1m_pct: 1.5, held_shares: 0 }],
    null, null, onApply,
  );
  assert.ok(!mktsEl.innerHTML.includes('ai-mode-sel'), 'Auto-Invest must not render inline 4-select form');
  assert.ok(!mktsEl.innerHTML.includes('btn-sell-all-assets'), 'Sell All Assets must be hidden when 0 shares held');

  // 5. Bucket List uses real Wave 1 progress_pct (never fake 35%) + Retirement has FIRE Calculator button
  state.legacySub = 'bucket';
  renderPeopleGroup('legacy', [], {
    legacy_bucket: {
      items: [
        { id: 'home', title: 'Собственное жильё', category: 'wealth', selected: true, completed: false, current: 0, target: 1, progress_pct: 0, progress: '0/1' },
        { id: 'lang', title: 'Второй язык', category: 'education', selected: false, completed: false, current: 1, target: 2, progress_pct: 50, progress: '1/2' },
      ],
    },
  }, onApply);
  assert.ok(!peopleEl.innerHTML.includes('>35%<'), 'Selected 0/1 Bucket List goal must NEVER render fake 35%');
  assert.ok(peopleEl.innerHTML.includes('>0%<') && peopleEl.innerHTML.includes('>50%<'));

  state.legacySub = 'retirement';
  renderPeopleGroup('legacy', [], {
    legacy_retirement: { meta: { stat_retire_age: 65, contrib_months: 48, projected_pension: M(120000) }, items: [] },
    multi_country_pensions: { items: [] },
    planner_fire: { meta: { fi_progress_pct: 25, fi_number: M(100000000, '€'), years_to_fi: 18 }, items: [] },
  }, onApply);
  const fireBtn = peopleEl.querySelector('#btn-open-fire-calc');
  assert.ok(fireBtn, 'Retirement tab must expose FIRE Calculator button (PT-64)');
  fireBtn.click();
  assert.ok(fireBody.innerHTML.includes('25%'));

  // 6. Family Planning Modal (#dlg-family-planning) consumes Wave 1 fields & emits canonical commands
  openFamilyPlanningModal(
    { meta: { on_parental_leave: true, parental_leave_months_left: 4, contraception_stance: 'barrier_pill', contraception_text: 'Барьерная' } },
    { person_id: 77, full_name: 'Анна Петрова' },
    onApply,
  );
  assert.ok(fpBody.innerHTML.includes('modern:end_parental_leave_early'));
  fpBody.querySelector('[data-fp-cmd="modern:end_parental_leave_early"]').click();
  assert.deepEqual(applied.at(-1), { cmd: 'modern:end_parental_leave_early', payload: {} });
});

test('PT-16, PT-17, PT-51: render_power uses canonical syndicate enums, hides citizen Approval 0%, and opens Election Ballot modal', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 25, country_iso3: 'BGR' } };
  state.actionsHub = null;
  state.commands = [];
  const powEl = ensure('power-content');
  ensure('dlg-election-ballot', 'dialog');
  const ballotBody = ensure('election-ballot-modal-body');
  ensure('dlg-election-ballot-title');

  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. Syndicate canonical enums (NEVER smuggling / cyber_fraud / protection / latest)
  renderPowerPanel('crime', {
    meta: { legal_status: 'Чист', heat: 0, syndicate_rank: 'none', convictions: 1, latest_conviction_id: 'conv_42' },
    items: [],
  }, onApply);
  powEl.querySelector('[data-pow-cmd="join_syndicate"]').click();
  powEl.querySelector('[data-pow-cmd="found_syndicate_crew"]').click();
  powEl.querySelector('[data-pow-cmd="expunge_record"]').click();
  assert.equal(applied[0].payload.archetype, 'mafia_camorra');
  assert.equal(applied[1].payload.archetype, 'cyber_syndicate');
  assert.deepEqual(applied[2], { cmd: 'expunge_record', payload: { conviction_id: 'conv_42' } });

  renderPowerPanel('crime', {
    meta: { legal_status: 'Чист', heat: 20, syndicate_rank: 'Soldier', convictions: 0 },
    items: [],
  }, onApply);
  powEl.querySelector('[data-pow-cmd="manage_syndicate_racket"]').click();
  assert.equal(applied.at(-1).payload.racket_id, 'protection_extortion');

  // 2. Politics: hide Approval 0% when !in_office, gate vote to in_election_window & open explicit party ballot modal
  renderPowerPanel('civic', {
    meta: {
      in_office: false,
      title: 'Гражданин',
      approval: 0,
      in_election_window: false,
      can_vote: true,
      next_election_months: 14,
      parties: [
        { id: 'p_alpha', name: 'Партия Альфа', seat_share_pct: 45, approval_pct: 50 },
        { id: 'p_beta', name: 'Партия Бета', seat_share_pct: 35, approval_pct: 42 },
      ],
    },
    items: [],
  }, onApply);
  assert.ok(!powEl.innerHTML.includes('Одобрение'), 'Must hide officeholder Approval 0% for private citizen');
  assert.ok(!powEl.innerHTML.includes('btn-open-election-ballot'), 'Must hide vote CTA outside election window');

  renderPowerPanel('civic', {
    meta: {
      in_office: false,
      title: 'Гражданин',
      in_election_window: true,
      can_vote: true,
      parties: [
        { id: 'p_alpha', name: 'Партия Альфа', seat_share_pct: 45, approval_pct: 50 },
        { id: 'p_beta', name: 'Партия Бета', seat_share_pct: 35, approval_pct: 42 },
      ],
    },
    items: [],
  }, onApply);
  powEl.querySelector('#btn-open-election-ballot').click();
  assert.ok(ballotBody.innerHTML.includes('Партия Бета'), 'Election Ballot modal must list all eligible parties');
  // Select the second party explicitly!
  const radios = ballotBody.querySelectorAll('input');
  radios[0].checked = false;
  radios[1].checked = true;
  ballotBody.querySelector('#btn-submit-ballot').click();
  assert.deepEqual(applied.at(-1), { cmd: 'cast_election_vote', payload: { party_id: 'p_beta' } });
});

test('PT-29: Planned Action Queue footer UI shows queued count, cancels cleanly & hides when empty', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderPlannedQueue } = await import('../../internal/webui/assets/js/actions.js');

  state.lang = 'ru';
  const btn = ensure('foot-btn-queue', 'button');
  const cnt = ensure('foot-queue-count', 'span');
  const pop = ensure('planned-queue-popover', 'div');
  const listEl = ensure('planned-queue-list', 'div');

  // Empty queue hides pill & popover
  renderPlannedQueue([], {});
  assert.equal(btn.classList.contains('hidden'), true);
  assert.equal(cnt.textContent, '0');

  // Populated queue shows pill, ETA & wires 1-click Cancel
  const cancelled = [];
  renderPlannedQueue([
    { id: 'pa_1', command_type: 'relocate', title: 'Переезд в Токио', eta_date: '2055-06', cancellable: true },
  ], {
    onCancel: (id) => cancelled.push(id),
  });
  assert.equal(btn.classList.contains('hidden'), false);
  assert.equal(cnt.textContent, '1');
  assert.ok(listEl.innerHTML.includes('Переезд в Токио'));
  assert.ok(listEl.innerHTML.includes('2055-06'));
  listEl.querySelector('[data-cancel-queued="pa_1"]').click();
  assert.deepEqual(cancelled, ['pa_1']);
  // After emptying queue again, popover must auto-close
  pop.classList.remove('hidden');
  renderPlannedQueue([], {});
  assert.equal(pop.classList.contains('hidden'), true);
  assert.equal(btn.classList.contains('hidden'), true);
});
