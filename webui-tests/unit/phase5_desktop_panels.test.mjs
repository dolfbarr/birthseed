import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

function makeEl(tag = 'div', id = '', byId = null) {
  const listeners = new Map();
  const classes = new Set();
  const attrs = new Map();
  let _html = '';
  let _text = '';
  const el = {
    tagName: tag.toUpperCase(),
    id,
    value: '',
    checked: false,
    disabled: false,
    open: false,
    dataset: {},
    style: { setProperty() {} },
    classList: {
      add(...cs) { cs.forEach((c) => classes.add(c)); },
      remove(...cs) { cs.forEach((c) => classes.delete(c)); },
      toggle(c, f) {
        const on = f === undefined ? !classes.has(c) : Boolean(f);
        if (on) classes.add(c); else classes.delete(c);
        return on;
      },
      contains(c) { return classes.has(c); },
    },
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    removeAttribute(k) { attrs.delete(k); },
    addEventListener(ev, fn) {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    click() {
      (listeners.get('click') || []).forEach((fn) => fn({ target: el, currentTarget: el, preventDefault() {} }));
    },
    showModal() { el.open = true; },
    close() { el.open = false; },
    focus() {},
    get innerHTML() { return _html; },
    set innerHTML(v) {
      _html = String(v || '');
      el._parsed = [];
      const re = /<(button|select|input|a|g|div)\b([^>]*)>/gi;
      let m;
      while ((m = re.exec(_html)) !== null) {
        const node = makeEl(m[1], '', byId);
        node._rawAttrs = new Map();
        for (const am of m[2].matchAll(/([a-z0-9-]+)="([^"]*)"/gi)) {
          node._rawAttrs.set(am[1], am[2]);
          if (am[1] === 'id') {
            node.id = am[2];
            if (byId) byId.set(am[2], node);
          }
          if (am[1].startsWith('data-')) {
            const camel = am[1].slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
            node.dataset[camel] = am[2];
          }
        }
        el._parsed.push(node);
      }
    },
    get textContent() { return _text; },
    set textContent(v) { _text = String(v || ''); },
    querySelectorAll(sel) {
      const parsed = el._parsed || [];
      if (sel.startsWith('#')) {
        const tid = sel.slice(1);
        const hit = parsed.find((n) => n.id === tid) || (byId && byId.get(tid));
        return hit ? [hit] : [];
      }
      const attrMatch = sel.match(/^\[([a-z0-9-]+)(?:="([^"]*)")?\]$/i);
      if (attrMatch) {
        return parsed.filter((n) => n._rawAttrs && n._rawAttrs.has(attrMatch[1]) && (attrMatch[2] === undefined || n._rawAttrs.get(attrMatch[1]) === attrMatch[2]));
      }
      return [];
    },
    querySelector(sel) { return el.querySelectorAll(sel)[0] || null; },
  };
  if (id && byId) byId.set(id, el);
  return el;
}

function setupDOM() {
  const byId = new Map();
  globalThis.document = {
    documentElement: makeEl('html', '', byId),
    body: makeEl('body', '', byId),
    getElementById(id) { return byId.get(id) || null; },
    createElement(tag) { return makeEl(tag, '', byId); },
    querySelectorAll() { return []; },
    querySelector(sel) { return sel.startsWith('#') ? (byId.get(sel.slice(1)) || null) : null; },
  };
  return { byId, ensure: (id, tag = 'div') => byId.get(id) || makeEl(tag, id, byId) };
}

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

test('Phase 5A: Book of Life deduplicates Age/City, renders stat_delta strip & tone prose; Graded Chronicle applies 12-cell matrix & 9 domains', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderBook, renderChronicle } = await import('../../internal/webui/assets/js/render_center.js');

  state.lang = 'en';
  state.bundle = { overview: { full_name: 'Elena Voss', age_years: 29, date: '2055-06', city_name: 'Zurich' } };
  state.book = {
    title: 'Life of Elena Voss',
    total_events: 42,
    chapters: [{
      number: 2,
      title: 'Early Adulthood',
      start_year: 2044,
      end_year: 2055,
      start_age: 18,
      end_age: 29,
      city: 'Zurich',
      highlights: [
        { label: 'Age', value: '29', kind: 'stat_delta' },
        { label: 'City', value: 'Zurich', kind: 'stat_delta' },
        { label: 'Net Worth Δ', value: '+$120k', kind: 'stat_delta' },
        { label: 'Graduation', value: 'ETH Zurich MSc', kind: 'milestone', starred: true },
      ],
      paragraphs: [
        { text: 'Bridge transition.', is_bridge: true },
        { text: 'Major triumph.', tone: 'good' },
        { text: 'Painful setback.', tone: 'bad' },
      ],
    }],
  };
  state.chapterIdx = 0;

  const art = ensure('book-article');
  renderBook();
  assert.ok(art.innerHTML.includes('book-stats-strip'));
  assert.ok(art.innerHTML.includes('Net Worth'));
  assert.ok(!art.innerHTML.includes('book-stat-lbl">Age<'), 'Age must be deduplicated from stat strip');
  assert.ok(!art.innerHTML.includes('book-stat-lbl">City<'), 'City must be deduplicated from stat strip');
  assert.ok(art.innerHTML.includes('book-milestone'));
  assert.ok(art.innerHTML.includes('book-prose-bridge'));
  assert.ok(art.innerHTML.includes('book-prose-good'));
  assert.ok(art.innerHTML.includes('book-prose-bad'));

  const chron = ensure('chronicle-list');
  const sent = ensure('chron-scroll-sentinel');
  state.chronFilter = 'all';
  state.chronSearch = '';
  state.chronMilestonesOnly = false;
  state.chronLoadingMore = false;
  renderChronicle([
    { seq: 1, date: '2054-01', domain: 'education', sentiment: 'positive', importance: 'milestone', text: 'Graduated MSc' },
    { seq: 2, date: '2054-05', domain: 'finance', sentiment: 'warning', importance: 'notable', text: 'Market dip' },
    { seq: 3, date: '2055-02', domain: 'legal', sentiment: 'negative', importance: 'routine', text: 'Parking fine' },
  ]);
  assert.ok(chron.innerHTML.includes('chron-sent-positive chron-imp-milestone'));
  assert.ok(chron.innerHTML.includes('chron-sent-warning chron-imp-notable'));
  assert.ok(chron.innerHTML.includes('chron-sent-negative chron-imp-routine'));
  assert.ok(chron.innerHTML.includes('chron-year-ms-badge'));
  assert.equal(sent.textContent, '', 'Must never show Reached start of chronicle sentinel');

  state.chronFilter = 'education';
  renderChronicle([
    { seq: 1, date: '2054-01', domain: 'education', sentiment: 'positive', importance: 'milestone', text: 'Graduated MSc' },
    { seq: 2, date: '2054-05', domain: 'finance', sentiment: 'warning', importance: 'notable', text: 'Market dip' },
  ]);
  assert.ok(chron.innerHTML.includes('Graduated MSc'));
  assert.ok(!chron.innerHTML.includes('Market dip'));
});

test('Phase 5A: Split Health/Lifestyle, Education Modal + 3-Tab Credentials Gating, Housing Modal + Homestead Gating', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifeGroup } = await import('../../internal/webui/assets/js/render_center.js');

  const lifeWrap = ensure('life-content');
  ensure('dlg-education-enroll', 'dialog');
  const eduBody = ensure('edu-enroll-modal-body');
  ensure('dlg-property-buy', 'dialog');
  const propBody = ensure('property-buy-modal-body');
  ensure('dlg-custom-goal', 'dialog');
  const goalBody = ensure('custom-goal-modal-body');

  const applied = [];
  const onApply = (cmd, p) => applied.push({ cmd, p });

  // Youth (<16): credentials hidden when 0 owned, Youth Pocket Money Policy shown in Lifestyle
  state.lang = 'en';
  state.bundle = { overview: { age_years: 12, country_iso3: 'USA' }, ui_visibility: { show_homestead: false, show_university: false } };
  renderLifeGroup('education', {
    education: { meta: { country_iso3: 'USA' }, items: [] },
    credentials: { items: [{ def_id: 'cfa', name: 'CFA', owned: false }] },
  }, onApply);
  assert.ok(!lifeWrap.innerHTML.includes('credentials-3tab-card'), 'Credentials must be hidden <16 with 0 owned');

  renderLifeGroup('lifestyle', {
    identity: { meta: { youth_allowance_policy: 'balanced' }, items: [] },
    lifestyle: { items: [] },
    subscriptions: { items: [] },
    agency_rhythm: { meta: { slots: { study: 10 }, cap: 40 } },
  }, onApply);
  assert.ok(lifeWrap.innerHTML.includes('youth-allowance-policy-card'));
  assert.ok(lifeWrap.innerHTML.includes('hobbies-clubs-card'));
  assert.ok(lifeWrap.innerHTML.includes('pets-companions-card'));

  // Open Display-First Custom Goal Modal
  const openGoalBtn = lifeWrap.querySelector('#btn-open-custom-goal');
  assert.ok(openGoalBtn);
  openGoalBtn.click();
  assert.ok(goalBody.innerHTML.includes('modal-goal-title'));

  // Adult Health subtab is distinct from Lifestyle (QA-48: eligible screening matches actor age & bio sex)
  state.bundle = { overview: { age_years: 32, biological_sex: 'female', country_iso3: 'USA' }, ui_visibility: { show_homestead: false, show_university: true } };
  renderLifeGroup('health', {
    identity: { meta: { health: 88, bio_age_years: 30, bio_sex_id: 'female', mental_health: 80, insurance_plan: 'ppo' }, items: [] },
    subscriptions: { items: [] },
  }, onApply);
  assert.ok(lifeWrap.innerHTML.includes('data-clinic-workup'));
  assert.ok(lifeWrap.innerHTML.includes('data-cancer-screen'));
  lifeWrap.querySelector('[data-clinic-workup]').click();
  lifeWrap.querySelector('[data-cancer-screen]').click();
  assert.ok(applied.some((a) => a.cmd === 'visit_clinic_workup'));
  assert.ok(applied.some((a) => a.cmd === 'cancer_screening'));
  assert.ok(!lifeWrap.innerHTML.includes('hobbies-clubs-card'), 'Hobbies belong in Lifestyle, not Health');

  // Adult Education opens #dlg-education-enroll modal
  renderLifeGroup('education', {
    education: {
      meta: { country_iso3: 'USA', credit_score: 740 },
      items: [
        { kind: 'degree', tier: 'bachelors', label: 'Bachelors', months: 48, eligible: true },
        { kind: 'faculty', id: 'cs', label: 'Computer Science', specializations: [] },
      ],
    },
    credentials: { items: [{ group: 'license', def_id: 'bar', name: 'Bar Exam', price: M(50000), eligible_now: true }] },
  }, onApply);
  assert.ok(lifeWrap.innerHTML.includes('credentials-3tab-card'));
  assert.ok(lifeWrap.innerHTML.includes('career-roadmap-card'));
  lifeWrap.querySelector('#btn-open-edu-enroll').click();
  assert.ok(eduBody.innerHTML.includes('education-enrollment-studio'));

  // Housing hides homestead when show_homestead === false & opens #dlg-property-buy modal
  renderLifeGroup('housing', {
    housing: { meta: { housing_mode: 'Rent', re_cities: [{ city_id: '1', city_name: 'Boston', country_iso3: 'USA', is_local: true }] }, items: [] },
    property_quote: { meta: { purchase_price_text: '$450k', annual_rate_pct: 5.5, cash_purchase_text: '$450k' }, items: [] },
    sanctuary: { meta: { homestead: { active: false }, properties: [] } },
  }, onApply);
  assert.ok(!lifeWrap.innerHTML.includes('sanctuary-homestead-card'), 'Homestead must be hidden when show_homestead is false');
  lifeWrap.querySelector('#btn-open-property-buy').click();
  assert.ok(propBody.innerHTML.includes('property-mortgage-studio'));
});

test('Phase 5B: Token-only Cashflow SVG Sankey, Living & Housing separation, has_debt hiding, Explicit Bucket Donut & IA relocation', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildCashflowSankeySVG, buildBalanceSheetDonutSVG, buildFullTrajectorySVG } = await import('../../internal/webui/assets/js/render_viz.js');
  const { renderCashflowAndTaxView } = await import('../../internal/webui/assets/js/render_money.js');

  state.lang = 'en';
  const sankey = buildCashflowSankeySVG({
    total_income: M(800000),
    total_tax_due: M(180000),
    total_housing: M(220000),
    total_living: M(140000),
    total_debt_service: M(0),
    net_monthly: M(260000),
    has_debt: false,
  }, [
    { group: 'income', label: 'Salary', amount: M(800000) },
  ], 'month');
  assert.ok(sankey.includes('sankey-svg'));
  assert.ok(!/#[0-9a-fA-F]{3,6}\b/.test(sankey), 'Sankey SVG must contain zero hardcoded hex literals');
  assert.ok(!sankey.includes('Debt Service'), 'Debt Service must be omitted when has_debt is false');

  const wrap = ensure('money-content');
  state.cashflowHorizon = 'birth';
  renderCashflowAndTaxView(wrap, {
    meta: {
      is_heir: true,
      has_debt: false,
      housing_and_living_label: 'Living & Housing',
      horizons: {
        month: { total_income: M(800000), total_expenses: M(540000), net_surplus: M(260000) },
        ytd: { total_income: M(4800000), total_expenses: M(3240000), net_surplus: M(1560000) },
        year: { total_income: M(9600000), total_expenses: M(6480000), net_surplus: M(3120000) },
        '5y': { total_income: M(48000000), total_expenses: M(32400000), net_surplus: M(15600000) },
        birth: { total_income: M(90000000), total_expenses: M(60000000), net_surplus: M(30000000) },
        inheritance: { total_income: M(40000000), total_expenses: M(25000000), net_surplus: M(15000000) },
      },
    },
    items: [],
  }, { meta: { effective_pit_pct: 22.5, country_iso3: 'USA' }, items: [] }, () => {});
  assert.ok(wrap.innerHTML.includes('data-cf-period="inheritance"'), 'Heir must see Since Inheritance horizon');
  assert.ok(wrap.innerHTML.includes('Living &amp; Housing'));
  assert.ok(wrap.innerHTML.includes('btn-tax-drawer-toggle'), 'Tax brackets must live behind secondary Tax Details drawer');

  const donut = buildBalanceSheetDonutSVG([
    { bucket: 'cash', label: 'Cash', value: M(300000), pct: 30 },
    { bucket: 'equities', label: 'Equities', value: M(700000), pct: 70 },
    { bucket: 'real_estate', label: 'Real Estate', value: M(0), pct: 0 },
  ], M(1000000));
  assert.ok(donut.includes('var(--chart-1)'), 'Equities must map to --chart-1');
  assert.ok(donut.includes('var(--chart-5)'), 'Cash must map to --chart-5 by explicit bucket key, not array index');
  assert.ok(donut.includes('donut-zero-footnote'), 'Zero buckets collapse cleanly to footnote');

  const traj = buildFullTrajectorySVG(
    [{ tick: 10, date: '2026', nw: 1000n }, { tick: 100, date: '2034', nw: 5000n }, { tick: 200, date: '2042', nw: 12000n }],
    'inheritance',
    { birth_tick: 0, inherited_tick: 95, is_heir: true },
  );
  assert.ok(traj.includes('<svg'));

  // IA relocation & v3.1.0 simplification verified in index.html (PT-11 / PT-64)
  const html = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/index.html'), 'utf8');
  assert.ok(!html.includes('data-money-sub="planners"'), 'Planners must be removed from Money subtabs');
  assert.ok(!html.includes('data-money-sub="ledger"'), 'Audit Ledger must be removed from Money subtabs');
  assert.ok(!html.includes('data-world-sub="planners"'), 'Standalone Planners subtab retired under World (PT-64)');
  assert.ok(!html.includes('data-story-sub="news"'), 'World News deduplicated out of Story (PT-11)');
  assert.ok(!html.includes('id="btn-step-12"'), '+12m jump button removed from topbar (PT-46)');
  assert.ok(html.includes('id="foot-btn-queue"'), 'Planned Action Queue footer slot present (PT-29)');
  assert.ok(html.includes('id="btn-settings-ledger"'), 'Audit Ledger must be relocated under Settings -> Tools');
});

test('Phase 5C: Unified World Atlas, SVG Family Tree + Person Dossier, Citizen Politics & Card-Based Acquisitions', async () => {
  const { ensure } = setupDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildFamilyTreeHTML } = await import('../../internal/webui/assets/js/render_viz.js');
  const { renderPersonDossierModal } = await import('../../internal/webui/assets/js/render_profile.js');
  const { renderWorldGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.lang = 'en';
  state.bundle = { overview: { age_years: 30, country_iso3: 'USA' } };

  // Unified World Atlas
  const wEl = ensure('world-content');
  ensure('world-planners-sub');
  renderWorldGroup('map', [
    { iso3: 'USA', name: 'United States', currency: 'USD', gdp_growth: 0.025, inflation: 0.02, policy_rate: 0.04, unemployment: 0.04, stability: 85, active: true },
    { iso3: 'JPN', name: 'Japan', currency: 'JPY', gdp_growth: 0.012, inflation: 0.015, policy_rate: 0.005, unemployment: 0.026, stability: 92, active: true },
  ], { geo: { meta: { active_corridors: 1, escrow_total: M(0) } }, mobility: { meta: { citizenships: ['USA'] } } }, () => {});
  assert.ok(wEl.innerHTML.includes('atlas-unified-search'));
  assert.ok(wEl.innerHTML.includes('data-map-ov="geo"'));
  assert.ok(!wEl.innerHTML.includes('Frozen Assets'), 'Zero frozen assets must be hidden');
  assert.ok(wEl.innerHTML.includes('already hold citizenship'), 'Must hide PR/Relocate for own citizenship');

  // World News with Affects You badge
  renderWorldGroup('news', [], {
    world_news: { items: [{ date: '2055-06', domain: 'world', sentiment: 'warning', importance: 'milestone', affects_actor: true, text: 'Tariff shock' }] },
  }, () => {});
  assert.ok(wEl.innerHTML.includes('Affects You'));

  // Multi-Generation SVG Family Tree
  const treeHTML = buildFamilyTreeHTML({
    meta: {
      edges: [
        { from_id: 1, to_id: 2, kind: 'spouse' },
        { from_id: 1, to_id: 3, kind: 'ex_partner' },
        { from_id: 1, to_id: 4, kind: 'parent' },
      ],
    },
    items: [
      { person_id: 1, name: 'Elena Voss', tier: 0, is_active: true, alive: true, relation: 'self', age_years: 30 },
      { person_id: 2, name: 'Lukas Meier', tier: 0, alive: true, relation: 'spouse', age_years: 31 },
      { person_id: 3, name: 'Marc Klein', tier: 0, alive: true, relation: 'ex_partner', age_years: 32 },
      { person_id: 4, name: 'Mia Voss', tier: -1, alive: true, relation: 'child', age_years: 4, parent_ids: [1, 2] },
    ],
  });
  assert.ok(treeHTML.includes('id="family-tree-svg"'));
  assert.ok(treeHTML.includes('stroke-dasharray="4 3"'), 'Ex-partner edge must be dashed');
  assert.ok(treeHTML.includes('data-person-id="2"'));

  // Person Dossier Modal (#dlg-person-detail)
  const dlg = ensure('dlg-person-detail', 'dialog');
  const dBody = ensure('person-detail-modal-body');
  ensure('dlg-person-detail-title');
  renderPersonDossierModal({
    meta: {
      person_id: 2,
      full_name: 'Lukas Meier',
      relation_label: 'Spouse',
      age_years: 31,
      alive: true,
      city_name: 'Zurich',
      occupation: 'Architect',
      compatibility: 86,
      compatibility_factors: [{ label: 'Values', score: 92 }],
      shared_history: [{ date: '2051-04', text: 'Married in Zurich' }],
      available_actions: [{ command_type: 'social_action', kind: 'deepen_bond', label: 'Date Night' }],
    },
  }, () => {});
  assert.equal(dlg.open, true);
  assert.ok(dBody.innerHTML.includes('Architect'));
  assert.ok(dBody.innerHTML.includes('86%'));
  assert.ok(dBody.innerHTML.includes('Married in Zurich'));

  // Politics Citizen View + Civil Court
  const powWrap = ensure('power-content');
  state.politicsCareerOpen = false;
  renderPowerPanel('civic', {
    meta: {
      civic_track: 'Parliamentary Republic',
      title: 'Private Citizen',
      approval: 62,
      rule_of_law: 88,
      debt_to_gdp: 0.42,
      can_vote: true,
      parties: [{ id: 'p1', name: 'Greens', seat_share_pct: 38, approval_pct: 45, is_ruling: true }],
    },
    items: [],
  }, () => {}, { civil_legal: { meta: { active_cases: [] } } });
  assert.ok(powWrap.innerHTML.includes('civic-citizen-view'));
  assert.ok(powWrap.innerHTML.includes('coalition-bar'));
  assert.ok(powWrap.innerHTML.includes('civil-court-panel'));
  assert.ok(powWrap.innerHTML.includes('id="politics-career-drawer" class="panel-body-stack hidden"'));

  // Card-Based Acquisitions (zero vanity counters, hides empty garage)
  renderPowerPanel('items', {
    meta: { owned_count: 1, catalog_count: 1 },
    items: [
      { group: 'owned', entity_id: 99, name: 'Grandfather Watch', category: 'luxury', resale: M(250000), is_heirloom: false },
      { group: 'catalog', def_id: 'laptop_pro', name: 'Workstation Laptop', category: 'tech', price: M(240000), upkeep: M(1000), available: true },
    ],
  }, () => {}, { garage: { meta: { vehicle_count: 0 }, items: [] } });
  assert.ok(powWrap.innerHTML.includes('acq-card-grid'));
  assert.ok(powWrap.innerHTML.includes('designate_heirloom'));
  assert.ok(!powWrap.innerHTML.includes('Owned Assets'), 'Vanity KPI counters must be removed');
  assert.ok(!powWrap.innerHTML.includes('garage-motorsport-panel'), 'Empty garage must be hidden');
});
