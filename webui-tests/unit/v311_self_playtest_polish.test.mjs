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
  assert.match(css, /@media\s*\(max-width:\s*1120px\)\s*\{[\s\S]*?\.kpi-well-val\s*\{[^}]*font-size:\s*11\.5px;/, 'SA-25: compact <=1120px kpi-well-val font-size');
  assert.match(css, /#kinship-card\s+\.section-header-row\s*\{\s*flex-wrap:\s*nowrap;/s, 'SA-25: Close Bonds header stays single-line at 1024px');

  // SA-29, SA-33, SA-35, SA-36: Pass 2 responsive, currency & KPI nowrap contracts
  assert.match(css, /@media\s*\(max-width:\s*1120px\)\s*\{[\s\S]*?#lbl-actions\s*\{\s*display:\s*none;\s*\}/, 'SA-29: #lbl-actions hidden at <=1120px');
  assert.match(css, /@media\s*\(max-width:\s*1120px\)\s*\{[\s\S]*?\.sub-pill\s*\{[^}]*padding:\s*4px\s+7px;[^}]*font-size:\s*11\.5px;/, 'SA-29: compact .sub-pill at <=1120px');
  assert.match(css, /\.kpi-well-val\s*\{[^}]*font-size:\s*12px;[^}]*letter-spacing:\s*-0\.02em;/s, 'SA-33: compact .kpi-well-val for 3-char currency codes');
  assert.match(css, /\.kpi-val\s*\{[^}]*white-space:\s*nowrap;/s, 'SA-35: .kpi-val prevents minus sign wrap');
  assert.match(css, /\.kpi-val-text\s*\{[^}]*white-space:\s*normal;/s, 'SA-35: .kpi-val-text keeps wrapping');
  assert.match(css, /@media\s*\(max-width:\s*1120px\)\s*\{[\s\S]*?\.focus-card-btn\s*\{[^}]*padding:\s*4px\s+6px;/, 'SA-36: compact focus pills at <=1120px');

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
  assert.equal(t('money.fi_cov'), 'Пассивный доход:');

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

test('SA-27, SA-30, SA-31, SA-34, SA-35, SA-36: Pass 2 locked labels, credit gating, toast reset, EN scenario label & local currency modal', async () => {
  const doc = createFakeDOM();
  const { state, clearToasts } = await import('../../internal/webui/assets/js/state.js');
  const { t, localizeTimelineLabel } = await import('../../internal/webui/assets/js/i18n_ui.js');
  const { lockedAction, gatedActionButton } = await import('../../internal/webui/assets/js/ui_kit.js');
  const { renderBalanceAndLoansView } = await import('../../internal/webui/assets/js/render_money.js');
  const { openBusinessLaunchModal } = await import('../../internal/webui/assets/js/actions.js');

  // SA-27: lockedAction & gatedActionButton preserve action label alongside shortReason
  doc.documentElement.lang = 'ru';
  const lockedHtml = lockedAction({
    label: 'Пожертвовать',
    shortReason: 'Недостаточно средств',
    reason: 'Нужно $5,000',
  });
  assert.match(lockedHtml, /Пожертвовать · Недостаточно средств/, 'SA-27: locked button keeps action label');
  assert.match(lockedHtml, /title="Нужно \$5,000"/, 'SA-27: full reason preserved in title');
  const gatedCashHtml = gatedActionButton({
    cmd: 'donate_charity',
    label: 'Частный фонд',
    status: 'need_cash',
    reason: 'Нужно $250,000',
  });
  assert.match(gatedCashHtml, /Частный фонд · Недостаточно средств/, 'SA-27: gatedActionButton keeps action label');

  // SA-30: Borrow button gated when can_draw_credit=false and no SBLOC/HELOC; clearToasts empties #toast-bar
  state.lang = 'ru';
  state.bundle = {
    overview: { age_years: 29, credit_score: 710, currency: 'chf', cash_local: { currency: 'chf', symbol: 'CHF ', minor_units: '7040000' } },
    portfolio: { total_equity_value: { minor_units: '0' } },
    ui_visibility: {},
    scenarios: [{ id: 'medellin_underworld_kingpin', title: 'Shadow Syndicate Architect' }],
  };
  state.domainViews = { housing: { items: [] }, cashflow: { meta: { banking_tier: 'formal_bank' } } };
  const balWrap = doc._makeNode('div', 'money-content');
  renderBalanceAndLoansView(
    balWrap,
    {
      meta: {
        net_worth: { formatted: 'CHF 70,400.00', symbol: 'CHF ' },
        total_assets: { formatted: 'CHF 70,400.00', symbol: 'CHF ' },
        total_debt: { formatted: 'CHF 0.00', minor_units: '0', symbol: 'CHF ' },
        can_draw_credit: false,
        draw_credit_reason: 'Требуется: Подтверждённый доход.',
      },
      items: [{ id: 'cash', label: 'Ликвидные деньги', pct: 100, amount: { formatted: 'CHF 70,400.00', minor_units: '7040000', symbol: 'CHF ' } }],
    },
    { items: [] },
    null,
    null,
  );
  assert.doesNotMatch(balWrap.innerHTML, /data-open-credit="borrow"/, 'SA-30: Borrow button must not be enabled without qualifying income');
  assert.match(balWrap.innerHTML, /cmd-locked/, 'SA-30: Borrow button rendered as lockedAction');
  assert.match(balWrap.innerHTML, /Взять займ · Нужен доход/, 'SA-30+SA-27: locked Borrow button shows both action and reason');

  const toastBar = doc._makeNode('div', 'toast-bar');
  toastBar.innerHTML = '<div class="toast-chip toast-err">Old error</div>';
  clearToasts();
  assert.equal(toastBar.innerHTML, '', 'SA-30: clearToasts removes stale error toasts');

  // SA-31: localizeTimelineLabel re-renders RU scenario label in EN with zero Cyrillic
  state.lang = 'en';
  const enTl = localizeTimelineLabel('Сценарий: Архитектор теневого синдиката', 'en', 'medellin_underworld_kingpin');
  assert.equal(enTl, 'Scenario: Shadow Syndicate Architect');
  assert.doesNotMatch(enTl, /[А-Яа-яЁё]/, 'SA-31: EN scenario badge has zero Cyrillic');

  // SA-34: Business Launch modal labels Seed Capital with active local currency (CHF, not hardcoded USD)
  doc._makeNode('dialog', 'dlg-business-launch');
  const capLbl = doc._makeNode('span', 'lbl-biz-launch-capital');
  doc._makeNode('input', 'biz-launch-name');
  state.lang = 'ru';
  openBusinessLaunchModal();
  assert.equal(capLbl.textContent, 'Стартовый капитал (CHF)', 'SA-34: RU modal displays active local CHF currency');
  state.lang = 'en';
  openBusinessLaunchModal();
  assert.equal(capLbl.textContent, 'Seed Capital (CHF)', 'SA-34: EN modal displays active local CHF currency');

  // SA-35 & SA-36: Short EN Passive: and Close Kin labels
  assert.equal(t('money.fi_cov'), 'Passive:', 'SA-35: short EN Passive: prevents clipping');
  assert.equal(t('pane.kinship'), 'Close Kin', 'SA-36: short EN Close Kin prevents header collision');
});

test('SA-39, SA-40, SA-41, SA-42: resetTimelineCaches clears stale domainViews/notifications, RU World Atlas region localization, health plan wrapping & Civic text KPI', async () => {
  const doc = createFakeDOM();
  const { state, resetTimelineCaches } = await import('../../internal/webui/assets/js/state.js');
  const { renderWorldGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  // SA-42 / QA-54: resetTimelineCaches clears stale domainViews, notifications, mapSelectedIso, bookmarkedSeqs & historyPts
  state.domainViews = { mobility: { meta: { tax_residency_iso3: 'GTM' } } };
  state.notifications = [{ id: 'n-1', text: 'old' }];
  state.unreadNotifications = 7;
  state.mapSelectedIso = 'GTM';
  state.bookmarkedSeqs = new Set([101, 202]);
  state.historyPts = [{ tick: 1, nw: 100 }];
  resetTimelineCaches();
  assert.deepEqual(state.domainViews, {}, 'SA-42: domainViews cleared on timeline switch');
  assert.equal(state.notifications.length, 0, 'SA-42: notifications cleared on timeline switch');
  assert.equal(state.unreadNotifications, 0, 'SA-42: unread count cleared');
  assert.equal(state.mapSelectedIso, '', 'QA-54: mapSelectedIso cleared');
  assert.equal(state.bookmarkedSeqs.size, 0, 'QA-54: bookmarkedSeqs cleared');

  // SA-39: World Atlas localizes south_southeast_asia in RU (zero English leak)
  state.lang = 'ru';
  doc.documentElement.lang = 'ru';
  state.bundle = { overview: { country_iso3: 'PHL', age_years: 28, currency_symbol: '₱' } };
  const worldEl = doc._makeNode('div', 'world-content');
  renderWorldGroup('map', [
    { iso3: 'PHL', country_name: 'Филиппины', region: 'south_southeast_asia', cities_count: 6, is_home: true, gdp_per_capita_usd: 4100, visa_free_count: 78 },
  ], {}, null);
  assert.match(worldEl.innerHTML, /Южная и Юго-Восточная Азия/, 'SA-39: region localized to RU');
  assert.doesNotMatch(worldEl.innerHTML, /South Southeast Asia/, 'SA-39: zero untranslated English region in RU');

  // SA-41: Civic Next Election KPI uses .kpi-val-text for text values
  const powEl = doc._makeNode('div', 'power-content');
  renderPowerPanel('civic', { meta: { next_election_text: 'меньше месяца', parties: [] }, items: [] }, null);
  assert.match(powEl.innerHTML, /kpi-val kpi-val-text">меньше месяца</, 'SA-41: sans-serif kpi-val-text on Next Election');

  // SA-43: renderInterrupts suppresses top-layer #dlg-interrupt while Main Menu overlay is open
  const { renderInterrupts } = await import('../../internal/webui/assets/js/render_center.js');
  const mmEl = doc._makeNode('div', 'main-menu-overlay');
  const intrDlg = doc._makeNode('dialog', 'dlg-interrupt');
  doc._makeNode('strong', 'dlg-interrupt-title');
  doc._makeNode('div', 'intr-choices');
  state.mainMenuOpen = true;
  mmEl.classList.remove('hidden');
  renderInterrupts([{ id: 'intr_1', title: { text: 'Decision' }, body: { text: 'Body' }, choices: [{ id: 'c1', label: { text: 'OK' } }] }], () => {}, () => {});
  assert.equal(Boolean(intrDlg.open), false, 'SA-43: #dlg-interrupt must not open over Main Menu');
  state.mainMenuOpen = false;
  mmEl.classList.add('hidden');
});

test('SA-44, SA-45, SA-47, SA-48: Death modal removes SVG jargon, actionsHubData syncs gating, wealthy Gen 2 unlocks philanthropy, RU Save/Load localizes Scenario badge', async () => {
  const doc = createFakeDOM();
  const { state, resetTimelineCaches } = await import('../../internal/webui/assets/js/state.js');
  const { renderDeathModal, renderPeopleGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderSaveLoadModal } = await import('../../internal/webui/assets/js/render_panels.js');

  // SA-44: #dlg-death Download Life Card button contains zero "SVG" jargon in EN & RU
  const deathBody = doc._makeNode('div', 'death-summary-body');
  state.bundle = { overview: { age_years: 84, alive: false, currency_symbol: '$' } };
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    doc.documentElement.lang = lang;
    renderDeathModal({ meta: { full_name: 'Test Actor', age_years: 84, death_cause: 'Natural', final_nw: { formatted: '$500,000' }, peak_nw: { formatted: '$800,000' } }, items: [] }, { meta: {}, items: [] });
    assert.doesNotMatch(deathBody.innerHTML, /\bSVG\b/, `SA-44 (${lang}): user-facing death modal must not display raw SVG jargon`);
  }

  // SA-45 + SA-47: resetTimelineCaches clears actionsHubData; wealthy Gen 2 unlocks Donate Charity & Create Foundation
  state.actionsHubData = { items: [{ cmd_type: 'donate_charity', available: true, status: 'ready' }] };
  state.actionsHubSeq = 42;
  resetTimelineCaches();
  assert.equal(state.actionsHubData, null, 'SA-45: resetTimelineCaches clears stale actionsHubData');
  assert.equal(state.actionsHubSeq, -1, 'SA-45: resetTimelineCaches resets actionsHubSeq');

  state.lang = 'en';
  doc.documentElement.lang = 'en';
  state.legacySub = 'estate';
  // Stale Age-0 commands.catalog had need_cash, but fresh actionsHubData + Gen 2 €1.99M cash unlocks both
  state.commands = [
    { type: 'donate_charity', available: false, status: 'need_cash' },
    { type: 'create_foundation', available: false, status: 'need_cash' },
  ];
  state.actionsHubData = {
    items: [
      { cmd_type: 'donate_charity', available: true, status: 'ready' },
      { cmd_type: 'create_foundation', available: true, status: 'ready' },
    ],
  };
  state.bundle = {
    overview: { age_years: 60, cash_local: { minor_units: '199000000', formatted: '€1,990,000.00' } },
    portfolio: { total_cash_reserve: { minor_units: '215000000', formatted: '€1,990,000.00' } },
  };
  const peopleEl = doc._makeNode('div', 'people-content');
  renderPeopleGroup('legacy', [], {
    estate: {
      meta: { heirship_label: 'Civil Law', will_preset: 'intestate', probate_pct: 5, foundation_min_local: { minor_units: '23000000' } },
      items: [],
    },
  }, () => {});
  assert.match(peopleEl.innerHTML, /data-est-cmd="donate_charity"/, 'SA-47: Donate Charity rendered');
  assert.match(peopleEl.innerHTML, /data-est-cmd="create_foundation"/, 'SA-47: Create Foundation rendered');
  assert.doesNotMatch(peopleEl.innerHTML, /Insufficient funds/, 'SA-47: wealthy Gen 2 actor must not show Insufficient funds');

  // SA-48: RU Save/Load modal localizes save_kind "scenario" to "Сценарий"
  state.lang = 'ru';
  doc.documentElement.lang = 'ru';
  const slBody = doc._makeNode('div', 'save-load-body');
  renderSaveLoadModal([
    { id: 'tl_sc', character_name: 'Мартин Ромеро', save_kind: 'scenario', city: 'Мадрид', country: 'Испания', year: 2026, month: 1 },
  ], 'tl_other');
  assert.match(slBody.innerHTML, /Сценарий/, 'SA-48: RU Save/Load localizes Scenario badge');
  assert.doesNotMatch(slBody.innerHTML, />Scenario</, 'SA-48: zero untranslated English Scenario pill in RU Save/Load');

  // SA-50: Pre-paint boot script masks workstation & resolves dark theme before body renders; closeMainMenu clears boot-menu
  const bootSrc = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js/boot_prepaint.js'), 'utf8');
  const attrs = new Map();
  const fakeDoc = {
    documentElement: {
      setAttribute: (k, v) => attrs.set(k, v),
      removeAttribute: (k) => attrs.delete(k),
      getAttribute: (k) => attrs.get(k),
    },
  };
  const fn = new Function('document', 'window', 'location', 'localStorage', bootSrc);
  fn(
    fakeDoc,
    { birthseedDesktop: { isElectron: true }, matchMedia: () => ({ matches: true }) },
    { search: '' },
    { getItem: () => '' },
  );
  assert.equal(attrs.get('data-theme'), 'obsidian', 'SA-50: pre-paint resolves dark system theme immediately');
  assert.equal(attrs.get('data-boot-menu'), '1', 'SA-50: pre-paint masks workstation on Electron launch before Main Menu paints');

  const { closeMainMenu } = await import('../../internal/webui/assets/js/actions.js');
  const mmOverlay = doc._makeNode('div', 'main-menu-overlay');
  doc.documentElement.setAttribute('data-boot-menu', '1');
  closeMainMenu();
  assert.equal(mmOverlay.classList.contains('hidden'), true, 'SA-50: closeMainMenu hides overlay');
  assert.equal(doc.documentElement.getAttribute('data-boot-menu'), null, 'SA-50: closeMainMenu unmasks workstation');

  // SA-51 & SA-52: Launch Studio pane uses form-stack spacing, scenario scrollbar has right padding, and "standard" difficulty never renders as "Банковский клиринг"
  const htmlSrc = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/index.html'), 'utf8');
  const cssSrc = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/styles.css'), 'utf8');
  assert.match(htmlSrc, /id="launch-pane-custom_birth"\s+class="form-stack hidden"/, 'SA-51: Custom Birth pane has form-stack vertical rhythm');
  assert.match(cssSrc, /\.launch-scenario-list\s*\{[^}]*padding:\s*4px\s+12px/, 'SA-52: Scenario list adds right padding so scrollbar never glues onto cards');

  const { renderLaunchModal } = await import('../../internal/webui/assets/js/render_launch.js');
  state.lang = 'ru';
  doc.documentElement.lang = 'ru';
  const scenList = doc._makeNode('div', 'launch-scenarios-list');
  renderLaunchModal({ scenarios: [{ id: 'bucket_nomad', title: 'Кочевник списка желаний', difficulty: 'standard', summary: 'Тест' }] }, null, null, [], {});
  assert.match(scenList.innerHTML, /Обычная/, 'SA-52: RU standard difficulty renders as Обычная');
  assert.doesNotMatch(scenList.innerHTML, /Банковский клиринг/, 'SA-52: standard difficulty must never collide with payment rail copy');

  // SA-55..SA-62: Family Tree left rail + sibling bridges, Command Palette single CTA, Side Hustle cards only, School Track 5-card modal, Vitals max-load formula & World Atlas Study Abroad
  const { buildFamilyTreeHTML } = await import('../../internal/webui/assets/js/render_viz.js');
  const ftHtml = buildFamilyTreeHTML({
    items: [
      { entity_id: '1', name: 'Наталья Гончаренко', relation: 'grandparent', relation_text: 'Бабушка (по матери)', tier: -2, tier_label: 'Бабушки и дедушки', age_years: 74, alive: true },
      { entity_id: '2', name: 'Оксана Олейник', relation: 'parent', relation_text: 'Мать', tier: -1, tier_label: 'Родители, тёти и дяди', age_years: 47, alive: true, parent_ids: ['1'] },
      { entity_id: '3', name: 'Анна Гончаренко', relation: 'aunt_uncle', relation_text: 'Тётя (по матери)', tier: -1, tier_label: 'Родители, тёти и дяди', age_years: 38, alive: true, parent_ids: ['1'] },
      { entity_id: '4', name: 'Дмитрий Олейник', relation: 'parent', relation_text: 'Отец', tier: -1, tier_label: 'Родители, тёти и дяди', age_years: 49, alive: false },
      { entity_id: '5', name: 'Данила Олейник', relation: 'aunt_uncle', relation_text: 'Дядя (по отцу)', tier: -1, tier_label: 'Родители, тёти и дяди', age_years: 41, alive: true },
      { entity_id: '6', name: 'София Олейник', relation: 'self', relation_text: 'Персонаж', tier: 0, tier_label: 'Ваше поколение', age_years: 13, alive: true, is_active: true, parent_ids: ['2', '4'] },
    ],
    meta: {
      edges: [
        { from_id: '1', to_id: '2', kind: 'parent_child' },
        { from_id: '1', to_id: '3', kind: 'parent_child' },
        { from_id: '4', to_id: '5', kind: 'sibling' },
        { from_id: '2', to_id: '4', kind: 'spouse' },
      ],
    },
  });
  assert.match(ftHtml, /Бабушка \(по матери\)/, 'SA-55: Maternal side shown on grandmother');
  assert.match(ftHtml, /Дядя \(по отцу\)/, 'SA-55: Paternal side shown on uncle');
  assert.match(ftHtml, /stroke-dasharray="4 3"/, 'SA-55: Parentless sibling bridge rendered between Father and Paternal Uncle');

  const { renderCommandCatalog } = await import('../../internal/webui/assets/js/render_panels.js');
  const cmdList = doc._makeNode('div', 'cmd-list');
  doc._makeNode('div', 'cmd-cat-pills');
  doc._makeNode('span', 'cmd-footer-meta');
  doc._makeNode('strong', 'cmd-selected-title');
  doc._makeNode('div', 'cmd-selected-desc');
  doc._makeNode('div', 'cmd-preview-box');
  doc._makeNode('button', 'btn-cmd-apply');
  state.actionsHubData = { items: [{ id: 'act1', cmd_type: 'set_focus', title: 'Сменить жизненный фокус', subtitle: 'Текущий: Отдых', category: 'health', cat_title: 'Здоровье', available: true }] };
  renderCommandCatalog('', null, null);
  assert.doesNotMatch(cmdList.innerHTML, /data-quick-run/, 'SA-59: Left list removes duplicate per-row Execute button');

  const { openCareerToolsModal, renderPeopleGroup: renderPeopleSA64 } = await import('../../internal/webui/assets/js/render_center.js');
  doc._makeNode('dialog', 'dlg-career-modal');
  doc._makeNode('strong', 'dlg-career-modal-title');
  const carBody = doc._makeNode('div', 'career-modal-body');
  openCareerToolsModal('hustle', { activeHustle: 'academic_tutoring', age: 22 }, () => {});
  assert.doesNotMatch(carBody.innerHTML, /<select/, 'SA-60: Side Hustle modal removes redundant dropdown');
  assert.match(carBody.innerHTML, /data-pick-hustle="academic_tutoring"/, 'SA-60: Side Hustle modal renders canonical clickable cards');

  openCareerToolsModal('school_track', { currentTrack: 'stem' }, () => {});
  assert.match(carBody.innerHTML, /data-pick-track="stem"/, 'SA-61: School Track modal offers canonical stem track');
  assert.match(carBody.innerHTML, /data-pick-track="humanities"/, 'SA-61: School Track modal offers all 5 tracks');
  assert.doesNotMatch(carBody.innerHTML, /academic_stem/, 'SA-61: Broken academic_stem enum eliminated');

  // SA-63 & SA-66: Vertical rhythm for inline sub-navs and Markets stack containers
  assert.match(cssSrc, /\.center-panel\s*>\s*\.sub-nav-inline\s*\{[^}]*margin-bottom:\s*14px/, 'SA-63: Inline sub-nav inside center-panel maintains 14px bottom margin above KPI strip');
  assert.match(htmlSrc, /id="money-markets-wrap"\s+class="panel-body-stack hidden"/, 'SA-66: Markets wrapper uses panel-body-stack');
  assert.match(htmlSrc, /id="markets-full-table"\s+class="panel-body-stack"/, 'SA-66: Markets table container separates DCA card from Exchange Terminal card');
  assert.match(htmlSrc, /id="markets-extended-wrap"\s+class="panel-body-stack"/, 'SA-66: Extended markets container uses panel-body-stack');

  // SA-64: Hide empty Village Diorama card when no archived lives exist
  const peopleSA64El = doc._makeNode('div', 'people-content');
  state.legacySub = 'hof';
  renderPeopleSA64('legacy', { items: [] }, {
    hall_of_fame: { meta: { total_lives: 0 }, items: [] },
    my_grain: { total_lives: 0, village_plots: [] },
    trophy_wall: { meta: {}, items: [] },
  }, () => {});
  assert.doesNotMatch(peopleSA64El.innerHTML, /id="village-diorama-card"/, 'SA-64: Empty Village Diorama card hidden when 0 archived lives');

  // SA-65: Stress subline uses plain non-abbreviated copy (no Равн. / Пол / Eq.)
  const { renderVitals: renderVitalsSA65 } = await import('../../internal/webui/assets/js/render_hud.js');
  const vitalsSA65El = doc._makeNode('div', 'vitals-inspector');
  renderVitalsSA65({
    bars: [
      { id: 'health', label: { text: 'Здоровье' }, value: 97, max: 100 },
      { id: 'stress', label: { text: 'Стресс' }, value: 41, max: 100 },
      { id: 'bandwidth', label: { text: 'Нагрузка' }, value: 25, max: 100 },
    ],
    stress_equilibrium: 37,
    recovery_floor: 23,
  });
  assert.match(vitalsSA65El.innerHTML, /Цель 37 · Минимум 23/, 'SA-65: Stress subline renders clear RU copy without abbreviations');
  assert.doesNotMatch(vitalsSA65El.innerHTML, /Равн\.|Пол \d/, 'SA-65: Cryptic Равн. / Пол abbreviations removed');

  // v3.2.1: Active Opportunities moved out of top center banner & right sidebar into #notif-drawer
  const rightAsideSrc = htmlSrc.match(/<aside class="pane pane-right"[\s\S]*?<\/aside>/)?.[0] || '';
  const centerSecSrc = htmlSrc.match(/<section class="pane pane-center"[\s\S]*?<\/section>/)?.[0] || '';
  assert.ok(!rightAsideSrc.includes('id="opps-card"'), 'v3.2.1: #opps-card must NOT sit in right sidebar');
  assert.ok(!centerSecSrc.includes('id="opps-card"'), 'v3.2.1: #opps-card must NOT clutter top of center workspace');
  assert.match(htmlSrc, /data-notif-filter="opportunity"/, 'v3.2.1: #notif-drawer includes Opportunities filter pill');

  // SA-69: start_business never hardcodes bogus city_id fallback `|| 1`
  const readSubTree = (barrel, subDir) => {
    const d = path.join(assetsDir, 'js', subDir);
    return [
      fs.readFileSync(path.join(assetsDir, 'js', barrel), 'utf8'),
      ...(fs.existsSync(d) ? fs.readdirSync(d).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(d, f), 'utf8')) : []),
    ].join('\n');
  };
  const actionsSrc = readSubTree('actions.js', 'actions');
  const centerSrc = readSubTree('render_center.js', 'panels');
  assert.doesNotMatch(actionsSrc, /ov\.city_id\s*\|\|\s*1\b/, 'SA-69: actions.js must pass city_id: 0 (ResidenceCityID fallback), never hardcoded 1');
  assert.doesNotMatch(centerSrc, /overview\.city_id\)\s*\|\|\s*1\b/, 'SA-69: render_center.js must pass city_id: 0, never hardcoded 1');

  // SA-70: Decision interrupt modal explains why it appeared while Autopilot is enabled
  const { renderInterrupts: renderIntrSA70 } = await import('../../internal/webui/assets/js/render_center.js');
  const intrDlg = doc._makeNode('dialog', 'dlg-interrupt');
  intrDlg.showModal = () => { intrDlg.open = true; };
  intrDlg.close = () => { intrDlg.open = false; };
  doc._makeNode('strong', 'dlg-interrupt-title');
  doc._makeNode('span', 'intr-date-badge');
  doc._makeNode('p', 'intr-body');
  doc._makeNode('div', 'intr-choices');
  doc._makeNode('div', 'intr-secondary-actions');
  doc._makeNode('span', 'intr-hotkey-hint');
  doc._makeNode('div', 'intr-autoresume-pill');
  const apReasonNode = doc._makeNode('div', 'intr-autopilot-reason');
  state.autopilotEnabled = true;
  state.hideDecisionCardsAuto = false;
  renderIntrSA70([{
    id: 'i-sa70',
    title: { text: 'Увольнение' },
    body: { text: 'Компания проводит сокращение.' },
    autopilot_pause_reason: { key: 'modern.autopilot.pause.layoff', text: 'Увольнение или сокращение' },
    choices: [{ id: 'c1', label: { text: 'Принять' } }],
  }], () => {});
  assert.ok(!apReasonNode.classList.contains('hidden'), 'SA-70: Autopilot pause reason card must be visible when Autopilot is ON');
  assert.match(apReasonNode.innerHTML, /Автопилот на паузе/, 'SA-70: Shows Autopilot Paused heading');
  assert.match(apReasonNode.innerHTML, /Увольнение или сокращение/, 'SA-70: Shows exact milestone guardrail reason');
  state.autopilotEnabled = false;
  renderIntrSA70([{ id: 'i-sa70-off', title: { text: 'Выбор' }, body: { text: 'Текст' }, choices: [] }], () => {});
  assert.ok(apReasonNode.classList.contains('hidden'), 'SA-70: Autopilot pause reason card stays hidden when Autopilot is OFF');

  // SA-71: Borrow/Draw Credit modal shows active local currency + live approval odds preview
  const { openCreditActionModal } = await import('../../internal/webui/assets/js/render_money.js');
  const crDlg = doc._makeNode('dialog', 'dlg-credit-action');
  crDlg.showModal = () => { crDlg.open = true; };
  crDlg.close = () => { crDlg.open = false; };
  doc._makeNode('strong', 'dlg-credit-action-title');
  const crBody = doc._makeNode('div', 'credit-action-modal-body');
  state.lang = 'ru';
  state.bundle = { overview: { currency: 'UAH', cash_local: { currency: 'UAH', symbol: '₴' } } };
  openCreditActionModal('borrow', { canDrawCreditLine: true, age: 25 }, () => {});
  assert.match(crBody.innerHTML, /Сумма \(UAH\)/, 'SA-71: Credit modal amount label displays active local currency');
  assert.match(crBody.innerHTML, /Валюта кредита/, 'SA-71: Credit modal preview shows loan currency row');
  assert.match(crBody.innerHTML, /Шанс одобрения/, 'SA-71: Credit modal preview shows approval odds row');
  assert.match(crBody.innerHTML, /₴/, 'SA-71: Credit modal presets include active local currency symbol');

  // SA-72: Relocation modal does NOT mistake tourist visa-free ("Без виз") for permanent relocation eligibility and renders inline #relocate-modal-error
  const { openRelocateCountryModal } = await import('../../internal/webui/assets/js/render_center.js');
  const relDlg = doc._makeNode('dialog', 'dlg-relocate-country');
  relDlg.showModal = () => { relDlg.open = true; };
  relDlg.close = () => { relDlg.open = false; };
  doc._makeNode('strong', 'dlg-relocate-country-title');
  const relBody = doc._makeNode('div', 'relocate-country-modal-body');
  openRelocateCountryModal(
    {
      iso3: 'DEU',
      name: 'Германия',
      visa_status: 'Без виз',
      active_visas: [],
      cities: [{ def_id: 'world:city:deu_berlin', name: 'Берлин', col_index: 105 }],
    },
    { meta: { is_citizen: false, relocate_cities: [] }, items: [] },
    () => true,
  );
  assert.match(relBody.innerHTML, /id="relocate-modal-error"/, 'SA-72: Relocation modal includes inline error alert container');
  assert.match(relBody.innerHTML, /Нужна виза/, 'SA-72: Tourist visa-free ("Без виз") must NOT falsely unlock permanent relocation button');
  assert.doesNotMatch(relBody.innerHTML, /data-rel-city-id/, 'SA-72: Berlin must be locked with visa requirement until residence visa is held');

  // SA-74 & SA-75: Relationships display explicit Совместимость label & Death modal localizes peer ISO3 and avoids monospace on prose cells
  const { renderRelationshipsDatingView: renderRelSA74 } = await import('../../internal/webui/assets/js/render_profile.js');
  const relWrapSA74 = doc._makeNode('div', 'rel-sa74-wrap');
  state.lang = 'ru';
  renderRelSA74(
    relWrapSA74,
    { meta: { dating_profile: { active: false } }, items: [{ person_id: 99, name: 'Анна', relation: 'partner', relation_text: 'Партнёр', alive: true, age_years: 26, strength: 82, compatibility: 88 }] },
    [{ entity_id: '99', name: 'Анна', relation: 'partner', alive: true, age_years: 26, strength: 82, compatibility: 88 }],
    () => {},
    { lang: 'ru' },
  );
  assert.match(relWrapSA74.innerHTML, /Совместимость 88%/, 'SA-74: Compatibility label explicitly shown on spotlight and contact card');
  assert.doesNotMatch(relWrapSA74.innerHTML, /88% совм\./, 'SA-74: Cryptic совм. abbreviation removed');

  const { renderDeathModal: renderDeathSA75 } = await import('../../internal/webui/assets/js/render_center.js');
  const deathBodySA75 = doc._makeNode('div', 'death-summary-body');
  renderDeathSA75(
    { meta: { full_name: 'София', age_years: 83, death_cause: 'Естественные причины', final_nw: { formatted: '€2,429.74' }, peak_nw: { formatted: '€2,429.74' } }, items: [] },
    {
      meta: {
        summary_note: 'Рождение: Украина',
        farewells: ['Игорь Степанов (Муж): помнит вас.'],
        cohort_peers: [{ name: 'Селамавит Кебеде', country_iso3: 'ETH', summary_text: 'Стойкость.' }],
      },
      items: [{ label: 'Неравенство', actor_value: '0.27', benchmark_text: 'Низкое неравенство', delta_text: 'Украина', source_note: 'ВБ' }],
    },
    () => {},
  );
  assert.doesNotMatch(deathBodySA75.innerHTML, /<td class="num">Низкое неравенство/, 'SA-75: Text-only reflection benchmark cells must NOT get monospace .num class');
  assert.doesNotMatch(deathBodySA75.innerHTML, /· ETH —/, 'SA-75: Cohort peer ISO3 must be localized instead of raw ETH');

  // SA-77: Wire JSON-RPC codes -32005 (CodeInterruptPending) and -32003 (CodeIronmanForbidden) map accurately (never swapped!)
  const { formatRPCError } = await import('../../internal/webui/assets/js/format.js');
  assert.match(formatRPCError({ code: -32005, message: 'pending interrupt' }, 'ru'), /Сначала примите текущее решение/, 'SA-77: -32005 is CodeInterruptPending, NEVER Ironman');
  assert.doesNotMatch(formatRPCError({ code: -32005, message: 'pending interrupt' }, 'ru'), /Железная воля/, 'SA-77: -32005 must never report Ironman lock');
  assert.match(formatRPCError({ code: -32003, message: 'ironman' }, 'ru'), /Железная воля/, 'SA-77: -32003 is CodeIronmanForbidden');
});
