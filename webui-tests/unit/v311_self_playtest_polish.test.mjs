/* Wave 5 v3.1.1 Self-Playtest Regression Unit Suite (SA-01 .. SA-25) */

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
      dataset: {},
      style: { setProperty() {} },
      children: [],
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
      setAttribute: (k, v) => attrs.set(k, String(v)),
      getAttribute: (k) => (attrs.has(k) ? attrs.get(k) : null),
      removeAttribute: (k) => attrs.delete(k),
      appendChild: (c) => {
        node.children.push(c);
        if (c && c.id) byId.set(c.id, c);
        return c;
      },
      showModal: () => { node.open = true; },
      close: () => { node.open = false; },
      focus: () => {},
      addEventListener: (ev, fn) => {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      querySelector: () => null,
      querySelectorAll: () => [],
      get innerHTML() { return _html; },
      set innerHTML(v) { _html = String(v || ''); },
      get textContent() { return _text; },
      set textContent(v) { _text = String(v || ''); },
    };
    if (id) byId.set(id, node);
    return node;
  };
  const body = makeNode('body');
  const documentElement = makeNode('html');
  const doc = {
    body,
    documentElement,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => makeNode(tag),
    querySelector: () => null,
    querySelectorAll: () => [],
    _makeNode: makeNode,
  };
  globalThis.document = doc;
  globalThis.window = { innerWidth: 1280, innerHeight: 800, addEventListener() {} };
  globalThis.HTMLDialogElement = function HTMLDialogElement() {};
  return doc;
}

test('SA-01, SA-04, SA-22, SA-24, SA-25: HTML & CSS P0 layout, modal flex & compact 1024 contracts', () => {
  const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  const css = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');

  // SA-01: #cf-net on full-width .kv-row.finance-mini-row, #btn-view-trajectory inside .finance-spark-head
  assert.match(html, /class="kv-row finance-mini-row"[\s\S]*?id="cf-net"/, 'SA-01: #cf-net must sit in its own .kv-row');
  assert.match(html, /class="finance-spark-head"[\s\S]*?id="btn-view-trajectory"/, 'SA-01: #btn-view-trajectory must sit in .finance-spark-head');
  assert.doesNotMatch(css, /\.finance-spark-head:has\(>\s*\.hidden\)/, 'SA-01: .finance-spark-head must not hide when badge is hidden');

  // SA-04: Launch Studio removes redundant th-launch-iso column
  assert.doesNotMatch(html, /id="th-launch-iso"/, 'SA-04: redundant ISO column header removed from Launch Studio');

  // SA-22: Command Palette .cmd-item enforces flex-shrink: 0 and min-height: 44px
  assert.match(css, /\.cmd-item\s*\{[^}]*flex-shrink:\s*0;[^}]*min-height:\s*44px;/s, 'SA-22: .cmd-item must not squash in flex column');

  // SA-24: Save/Load .saveload-controls .search-field-wrap prevents flex-basis: 220px vertical void
  assert.match(css, /\.saveload-controls\s+\.search-field-wrap\s*\{[^}]*flex:\s*0\s+0\s+auto;/s, 'SA-24: Save/Load search wrap must use flex: 0 0 auto');

  // SA-25: Compact <= 1120px sidebar polish
  assert.match(css, /@media\s*\(max-width:\s*1120px\)\s*\{[\s\S]*?\.kpi-well-val\s*\{\s*font-size:\s*11\.5px;\s*\}/, 'SA-25: compact <=1120px kpi-well-val font-size');
  assert.match(css, /#kinship-card\s+\.section-header-row\s*\{\s*flex-wrap:\s*nowrap;/s, 'SA-25: Close Bonds header stays single-line at 1024px');

  // SA-11: Donut legend grid reserves minmax(90px, 1fr) for bucket label
  assert.match(css, /\.donut-leg-row\s*\{[^}]*grid-template-columns:\s*minmax\(90px,\s*1fr\)\s+auto\s+auto;/s, 'SA-11: donut legend reserves label column');

  // SA-14: No dangling world-passport-sep pipes
  assert.doesNotMatch(css, /\.world-passport-sep\b/, 'SA-14: remove .world-passport-sep pipe dividers');
});

test('SA-03, SA-04, SA-06, SA-15, SA-16: RU sub-nav/chronicle labels, ISO3 localization & mergeHistoryPts sync', async () => {
  const { state, mergeHistoryPts } = await import('../../internal/webui/assets/js/state.js');
  const { t, localizeCountryISO, localizeTimelineLabel } = await import('../../internal/webui/assets/js/i18n_ui.js');

  state.lang = 'ru';
  assert.equal(t('sub.profile'), 'Профиль');
  assert.equal(t('sub.education'), 'Учёба');
  assert.equal(t('sub.social'), 'Отношения');
  assert.equal(t('sub.kinship'), 'Древо семьи');
  assert.equal(t('sub.legacy'), 'Наследие');
  assert.equal(t('story.filter_social'), 'Семья');
  assert.equal(t('story.filter_education'), 'Учёба');
  assert.equal(t('money.fi_cov'), 'Пассив.:');

  // SA-04 / SA-07b / SA-20: ISO3 country & timeline localization
  assert.equal(localizeCountryISO('USA', '', 'ru'), 'США');
  assert.equal(localizeCountryISO('DEU', '', 'ru'), 'Германия');
  assert.equal(localizeCountryISO('JPN', '', 'ru'), 'Япония');
  assert.equal(localizeCountryISO('SGP', '', 'ru'), 'Сингапур');
  assert.equal(localizeTimelineLabel('Studio · USA', 'ru'), 'Конструктор · США');
  assert.equal(localizeTimelineLabel('Конструктор · DEU', 'ru'), 'Конструктор · Германия');

  // SA-15: mergeHistoryPts preserves newer ticks (2026-05, 2026-06) when older wealth_trajectory arrives
  state.historyPts = [
    { tick: 0, date: '2026-01', nw: 4500000, hp: 90, st: 15 },
    { tick: 3, date: '2026-04', nw: 4100000, hp: 89, st: 18 },
    { tick: 5, date: '2026-06', nw: 3540000, hp: 88, st: 20 },
  ];
  mergeHistoryPts([
    { tick: 0, date: '2026-01', nw: 4500000, hp: 90, st: 15 },
    { tick: 1, date: '2026-02', nw: 4350000, hp: 90, st: 16 },
    { tick: 2, date: '2026-03', nw: 4200000, hp: 89, st: 17 },
    { tick: 3, date: '2026-04', nw: 4100000, hp: 89, st: 18 },
  ]);
  assert.equal(state.historyPts.length, 5);
  assert.equal(state.historyPts[state.historyPts.length - 1].tick, 5);
  assert.equal(state.historyPts[state.historyPts.length - 1].date, '2026-06');
});

test('SA-02, SA-05, SA-07b, SA-08, SA-10, SA-11, SA-12, SA-13, SA-17, SA-18, SA-19, SA-20, SA-21, SA-23: Renderers polish & gating', async () => {
  const doc = createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildBalanceSheetDonutSVG } = await import('../../internal/webui/assets/js/render_viz.js');
  const { openBeliefModal, renderProfileIdentityView, renderHealthView, renderRelationshipsDatingView } = await import('../../internal/webui/assets/js/render_profile.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
  const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
  const { renderBook, renderFullMarkets, renderMoneyGroup, renderPeopleGroup, openCityCompareModal } = await import('../../internal/webui/assets/js/render_center.js');

  state.lang = 'ru';
  state.bundle = {
    overview: { age_years: 28, gender_id: 'man', bio_sex_id: 'male', country_iso3: 'USA', city_name: 'Нью-Йорк' },
    portfolio: { total_cash_reserve: { minor_units: '3540000', formatted: '$35,400' } },
    contacts: [],
    countries: [
      { iso3: 'USA', country_name: 'США', effective_tax_pct: 28 },
      { iso3: 'DEU', country_name: 'Германия', effective_tax_pct: 36, income_tax: 0.36 },
    ],
  };
  state.domainViews = { identity: { meta: { gender_id: 'man', bio_sex_id: 'male', transition_id: 'none', religion_id: 'catholic' } } };
  state.actionsHub = { items: [] };

  // SA-05: Book of Life clean footer ("Глава 1 из 1", no "/ 1 · 0")
  doc._makeNode('article', 'book-article');
  const bf = doc._makeNode('span', 'book-footer-left');
  state.chapterIdx = 0;
  state.book = { title: 'Книга', total_events: 0, chapters: [{ number: 1, title: 'Начало', start_year: 2026, end_year: 2026, start_age: 28, end_age: 28, paragraphs: [] }] };
  renderBook();
  assert.equal(bf.textContent, 'Глава 1 из 1');

  // SA-07b: Profile passports & tax residency localized (never raw USA)
  const profEl = doc._makeNode('div', 'life-content');
  renderProfileIdentityView(profEl, { meta: { passports: ['USA'], tax_residency_iso3: 'USA', bio_sex_id: 'male', gender_id: 'man' } }, null, null, {});
  assert.match(profEl.innerHTML, /США/);
  assert.doesNotMatch(profEl.innerHTML, />\s*USA\s*</);

  // SA-21: #dlg-belief filters out current religion ('catholic')
  const beliefDlg = doc._makeNode('dialog', 'dlg-belief');
  const beliefBody = doc._makeNode('div', 'dlg-belief-body');
  beliefDlg.appendChild(beliefBody);
  openBeliefModal({ religion_id: 'catholic', belief_summary: 'Католицизм · Соблюдающий' }, null, 'ru');
  assert.ok(beliefDlg.open, 'dlg-belief opened');
  assert.doesNotMatch(beliefBody.innerHTML, /value="catholic"/, 'SA-21: current religion excluded from conversion select');
  assert.match(beliefBody.innerHTML, /value="protestant"/, 'SA-21: other religions remain selectable');

  // SA-08: Cisgender male with transition_id="none" must NOT see toggle_hrt
  const healthEl = doc._makeNode('div', 'health-wrap');
  renderHealthView(healthEl, { meta: { bio_sex_id: 'male', gender_id: 'man', transition_id: 'none' } }, null, null, { ageYears: 28, lang: 'ru' });
  assert.doesNotMatch(healthEl.innerHTML, /toggle_hrt|Гормональная терапия/, 'SA-08: HRT hidden on cisgender male');

  // SA-02: Dating renders gendered "Свободен" (no unisex slash)
  const socEl = doc._makeNode('div', 'social-wrap');
  renderRelationshipsDatingView(socEl, { meta: { dating_profile: { active: false } }, items: [] }, [], null, { ageYears: 28, lang: 'ru' });
  assert.match(socEl.innerHTML, /Свободен/);
  assert.doesNotMatch(socEl.innerHTML, /Свободен\s*\/\s*Свободна/);

  // SA-11: Balance Sheet Donut Legend displays category label
  const donutHTML = buildBalanceSheetDonutSVG([{ id: 'cash', label: 'Ликвидные деньги', pct: 100, amount: { minor_units: '3540000', symbol: '$' } }], { minor_units: '3540000', symbol: '$' });
  assert.match(donutHTML, /donut-leg-lbl">Ликвидные деньги</);

  // SA-12: Markets table combines Ticker + Instrument into compact .mkt-inst-cell
  const mktTbl = doc._makeNode('div', 'markets-full-table');
  renderFullMarkets({}, [{ ticker: 'US500', name: 'Индекс США 500', country_iso3: 'USA', price: { formatted: '$512' }, change_1m_pct: 1.5, held_shares: 0 }], null, null, null);
  assert.match(mktTbl.innerHTML, /class="data-table mkt-table"/);
  assert.match(mktTbl.innerHTML, /class="mkt-inst-cell"/);
  assert.match(mktTbl.innerHTML, /Торговать/);

  // SA-13: Business hides spinout_deep_tech when 0 patents
  const moneyEl = doc._makeNode('div', 'money-content');
  renderMoneyGroup('businesses', {}, [], { businesses: { meta: { granted_patents_count: 0 }, items: [] } }, null);
  assert.doesNotMatch(moneyEl.innerHTML, /spinout_deep_tech|Техно-спин-офф/, 'SA-13: spinout hidden with 0 patents');

  // SA-17: Politics parliament bar uses % only inside segments + legend below
  const powEl = doc._makeNode('div', 'power-content');
  renderPowerPanel('civic', {
    meta: {
      parties: [
        { id: 'p1', name: 'Демократическая партия', seat_share_pct: 45, approval_pct: 48, is_ruling: true },
        { id: 'p2', name: 'Национально-консервативная', seat_share_pct: 44, approval_pct: 42 },
      ],
    },
    items: [],
  }, null);
  assert.match(powEl.innerHTML, /id="civic-parliament-legend"/);
  assert.match(powEl.innerHTML, /coalition-seg[^>]*><span>45%<\/span>/);
  assert.doesNotMatch(powEl.innerHTML, /Демократичес 45%/);

  // SA-18: Acquisitions uses category-appropriate icons (laptop/car/home) instead of universal gem
  renderPowerPanel('items', {
    meta: {},
    items: [
      { group: 'catalog', def_id: 'home_pc', name: 'Домашний ПК', category: 'Снаряжение', category_id: 'gear', store_aisle: 'tech_office', price: { formatted: '$950' }, upkeep: { formatted: '$5' }, available: true },
      { group: 'catalog', def_id: 'commuter_car', name: 'Седан', category: 'Транспорт', category_id: 'transport', store_aisle: 'mobility', price: { formatted: '$15,000' }, upkeep: { formatted: '$180' }, available: true },
    ],
  }, null);
  assert.match(powEl.innerHTML, /icons\.svg#i-laptop/);
  assert.match(powEl.innerHTML, /icons\.svg#i-car/);

  // SA-19: City Compare shows real non-zero effective tax for Germany
  const cmpDlg = doc._makeNode('dialog', 'dlg-city-compare');
  const cmpBody = doc._makeNode('div', 'city-compare-modal-body');
  doc._makeNode('strong', 'dlg-city-compare-title');
  openCityCompareModal({ iso3: 'DEU', country_name: 'Германия', effective_tax_pct: 36, income_tax: 0.36, cities: [{ name: 'Берлин', col_index: 105 }] }, { items: [{ country_iso3: 'DEU', city_name: 'Берлин', eff_tax_pct: 0 }] }, null);
  assert.ok(cmpDlg.open);
  assert.match(cmpBody.innerHTML, /36\.0%/);
  assert.doesNotMatch(cmpBody.innerHTML, /0\.0%/);

  // SA-20: World News Corridors localize ISO3 names (Германия ↔ США)
  const capEl = doc._makeNode('div', 'capital-content');
  renderCapitalPanel('geo', { meta: { edges_count: 1 }, items: [{ from_iso3: 'DEU', to_iso3: 'USA', kind: 'trade_pact', kind_label: 'Торговый пакт', strength: 0.6 }] }, null);
  assert.match(capEl.innerHTML, /Германия ↔ США/);
  assert.doesNotMatch(capEl.innerHTML, /DEU ↔ USA/);

  // SA-23 & SA-23b: Estate hides Child Trust when heirs have 0 RelChild, locks $250K foundation with $35K cash, uses .kpi-val-text
  const peopleEl = doc._makeNode('div', 'people-content');
  doc._makeNode('div', 'people-legacy-sub');
  state.legacySub = 'estate';
  renderPeopleGroup('legacy', [], {
    estate: {
      meta: { will_preset: 'equal_family', heirship_label: 'Свободное завещание', will_preset_label: 'Без завещания', has_living_child: false },
      items: [{ entity_id: 99, name: 'Друг', relation: 'Друг', is_child: false, age_years: 27 }],
    },
  }, null);
  assert.doesNotMatch(peopleEl.innerHTML, /create_child_trust/, 'SA-23: Child Trust hidden when 0 actual children');
  assert.match(peopleEl.innerHTML, /cmd-locked[^>]*data-est-cmd="create_foundation"/, 'SA-23: $250K Foundation locked with $35K cash');
  assert.match(peopleEl.innerHTML, /class="kpi-val-text">Свободное завещание</, 'SA-23b: sans-serif kpi-val-text for text KPI');
});
