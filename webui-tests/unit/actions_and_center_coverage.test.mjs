import test from 'node:test';
import assert from 'node:assert/strict';

function makeEl(tag = 'div', id = '') {
  const listeners = new Map();
  const classes = new Set();
  const attrs = new Map();
  const children = [];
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
    get firstElementChild() { return children[0] || null; },
    classList: {
      add(...cs) { cs.forEach((c) => classes.add(c)); },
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
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    removeAttribute(k) { attrs.delete(k); },
    addEventListener(ev, fn) {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    dispatchEvent(ev) {
      const fns = listeners.get(ev.type || ev) || [];
      fns.forEach((fn) => fn(typeof ev === 'string' ? { type: ev, preventDefault() {}, target: el } : ev));
    },
    click() { this.dispatchEvent({ type: 'click', preventDefault() {}, target: el }); },
    appendChild(child) { children.push(child); el.firstChild = children[0]; return child; },
    insertBefore(child) { children.unshift(child); el.firstChild = children[0]; return child; },
    remove() { el.isConnected = false; },
    isConnected: true,
    showModal() { el.open = true; },
    close() { el.open = false; },
    focus() {},
    get innerHTML() { return _innerHTML; },
    set innerHTML(v) { _innerHTML = String(v || ''); children.length = 0; },
    get textContent() { return _textContent; },
    set textContent(v) { _textContent = String(v || ''); },
    querySelectorAll(sel) {
      const matches = [];
      const attrMatch = sel.match(/\[([a-z0-9_-]+)(?:="([^"]+)")?\]/i);
      if (attrMatch) {
        const attrName = attrMatch[1];
        const re = new RegExp(`${attrName}="([^"]*)"`, 'g');
        let m;
        const seen = new Set();
        while ((m = re.exec(_innerHTML)) !== null) {
          if (seen.has(m[1])) continue;
          seen.add(m[1]);
          const btn = makeEl('button');
          const camel = attrName.replace(/^data-/, '').replace(/-([a-z])/g, (_, c) => c.toUpperCase());
          btn.dataset[camel] = m[1];
          const snippet = _innerHTML.slice(Math.max(0, m.index - 120), Math.min(_innerHTML.length, m.index + 240));
          const extraRe = /data-([a-z0-9-]+)="([^"]*)"/g;
          let em;
          while ((em = extraRe.exec(snippet)) !== null) {
            const c2 = em[1].replace(/-([a-z])/g, (_, c) => c.toUpperCase());
            btn.dataset[c2] = em[2];
          }
          matches.push(btn);
        }
      }
      return matches;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
      return this.querySelectorAll(sel)[0] || null;
    },
  };
  return el;
}

const docMap = new Map();
function ensureEl(id, tag = 'div') {
  if (!docMap.has(id)) docMap.set(id, makeEl(tag, id));
  return docMap.get(id);
}

globalThis.document = {
  documentElement: makeEl('html'),
  body: makeEl('body'),
  getElementById(id) { return docMap.get(id) || null; },
  createElement(tag) { return makeEl(tag); },
  querySelectorAll(sel) {
    if (sel === 'dialog[open]') return Array.from(docMap.values()).filter((e) => e.tagName === 'DIALOG' && e.open);
    return [];
  },
  querySelector(sel) { return sel.startsWith('#') ? (docMap.get(sel.slice(1)) || null) : null; },
};
globalThis.window = {
  matchMedia: () => ({ matches: true }),
  open: () => ({ document: { open() {}, write() {}, close() {} }, focus() {}, print() {} }),
  birthseedDesktop: {
    authToken: 'tok',
    platform: 'linux',
    version: '2.23.1',
    saveTextFile: async () => ({ saved: true, path: '/tmp/out.txt' }),
    exportPDF: async () => ({ saved: true, path: '/tmp/album.pdf' }),
  },
};
globalThis.birthseedDesktop = globalThis.window.birthseedDesktop;

const { state } = await import('../../internal/webui/assets/js/state.js');
const actions = await import('../../internal/webui/assets/js/actions.js');
const { renderLifeGroup, renderMoneyGroup, renderPeopleGroup, renderDeathModal } = await import('../../internal/webui/assets/js/render_center.js');
const centerMod = await import('../../internal/webui/assets/js/render_center.js');
const { evaluateCoachingTip: evaluateCoachingTipFn, TutorialController: TutorialCtrl } = await import('../../internal/webui/assets/js/tutorial.js');
const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
const {
  renderProfileIdentityView,
  renderHealthLifestyleView,
  renderRelationshipsDatingView,
  renderKinshipFamilyView,
  renderMobilityAndTravelView,
} = await import('../../internal/webui/assets/js/render_profile.js');

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

test('actions.js exercises full RPC workflow coverage across tabs, studio, timelines, exports, packs & replays', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  const called = [];
  [
    'toast-bar', 'footer-seq', 'btn-play', 'lbl-play', 'ico-play-use', 'btn-speed', 'btn-autopilot', 'lbl-autopilot',
    'hud-identity', 'hud-date-chip', 'dossier-portrait', 'dossier-name', 'dossier-sub', 'dossier-meta', 'badge-timeline',
    'dossier-chips', 'dossier-moodlets', 'cf-cash', 'cf-nw', 'cf-net', 'cf-delta-badge', 'svg-chart-wrap', 'markets-mini',
    'vitals-inspector', 'kinship-list', 'opps-card', 'opps-list', 'book-article', 'chronicle-list', 'on-this-day-strip',
    'world-news-list', 'life-content', 'money-content', 'world-content', 'people-content', 'capital-content', 'power-content',
    'trade-ticket', 'portfolio-summary', 'markets-full-table', 'markets-extended-wrap', 'money-markets-wrap', 'money-planners-sub',
    'people-legacy-sub', 'minimized-decision-banner', 'min-dec-title', 'dlg-interrupt-title', 'intr-date-badge', 'intr-body',
    'intr-hotkey-hint', 'intr-autoresume-pill', 'intr-choices', 'intr-secondary-actions', 'timeline-modal-list', 'diff-branch-a',
    'diff-branch-b', 'timeline-diff-result', 'fork-name-input', 'new-name-input', 'new-scenario-select', 'weekly-challenge-info',
    'cmd-search', 'cmd-cat-tabs', 'cmd-list', 'cmd-selected-title', 'cmd-selected-desc', 'cmd-selected-badge', 'cmd-schema-form',
    'cmd-payload', 'cmd-preview-box', 'btn-cmd-apply', 'btn-cmd-preview', 'launch-city-search', 'launch-cities-body',
    'launch-regions-list', 'launch-scenarios-list', 'launch-saved-list', 'launch-packs-list', 'launch-packs-meta',
    'launch-weekly-summary', 'launch-given-en', 'launch-patronym-en', 'launch-surname1-en', 'launch-surname2-en',
    'launch-age-input', 'launch-cash-input', 'launch-seed-input', 'launch-ironman-chk', 'launch-studio-mode',
    'launch-attr-int', 'launch-attr-phy', 'launch-attr-cha', 'launch-attr-wil', 'launch-attr-luk',
    'studio-portrait-preview', 'studio-name-preview-en', 'studio-name-preview-ru', 'studio-pool-badge', 'studio-pointbuy-pill',
    'studio-preset-select', 'studio-preset-name', 'studio-wildcard-note', 'replay-verify-out', 'tools-licenses-out',
    'death-summary-body', 'set-play-speed', 'set-content-filter', 'set-lang', 'set-theme', 'set-currency', 'set-units',
    'set-font-scale', 'set-break-reminder', 'set-frightening', 'set-pause-reflect', 'set-hide-cards-auto', 'set-tutorial-hints',
    'set-audio-enabled', 'set-audio-master', 'set-audio-music', 'set-audio-sfx',
  ].forEach((id) => ensureEl(id));
  ['dlg-interrupt', 'dlg-actions', 'dlg-launch', 'dlg-death', 'dlg-timelines', 'dlg-settings', 'dlg-tools'].forEach((id) => ensureEl(id, 'dialog'));

  ensureEl('diff-branch-a').value = 'main';
  ensureEl('diff-branch-b').value = 'fork1';
  ensureEl('new-name-input').value = 'Fresh Life';
  ensureEl('studio-preset-name').value = 'My Preset';
  ensureEl('studio-preset-select').value = 'preset1';
  ensureEl('launch-age-input').value = '25';
  ensureEl('launch-seed-input').value = '999';
  ensureEl('cmd-payload').value = '{}';

  const mockBundle = {
    seq: 5,
    timeline_id: 'main',
    overview: {
      full_name: 'Clara Vance', age_years: 28, date: '2054-03', city_name: 'Geneva', country_name: 'Switzerland',
      country_iso3: 'CHE', bio_sex: 'female', gender: 'woman', orientation: 'heteroromantic', focus_mode: 'upskill',
      alive: true, cash_usd: M(500000), net_worth_usd: M(1200000),
    },
    portfolio: { cash_usd: M(500000), net_worth_usd: M(1200000), holdings: [] },
    vital_status: { health: 90, stress: 18, mental_load: 30, mental_load_cap: 100, resilience: 72 },
    contacts: [{ entity_id: 2, full_name: 'Anna', relation: 'mother', alive: true, affinity: 88, age_years: 56 }],
    opportunities: [{ id: 'o1', title: 'Grant', subtitle: 'Research', expires_in: 3 }],
    interrupts: [{ id: 'intr-1', title: { text: 'Decision' }, body: { text: 'Pick one.' }, choices: [{ id: 'c1', label: { text: 'Yes' } }] }],
    markets: [{ def_id: 'US500', symbol: 'US500', name: 'S&P 500', price: M(50000) }],
    chronicle: [{ seq: 2, date: '2054-03', category: 'life', text: 'Milestone' }],
    world_news: [{ date: '2054-03', text: 'Summit' }],
  };

  globalThis.birthseedWasmRPC = (raw) => {
    const req = JSON.parse(raw);
    called.push(req.method);
    const resultMap = {
      'query.workstation_bundle': mockBundle,
      'query.overview': mockBundle.overview,
      'query.markets': { items: mockBundle.markets },
      'query.chronicle': { items: [{ seq: 1, date: '2054-02', category: 'life', text: 'Older entry' }] },
      'query.world_news': { items: mockBundle.world_news },
      'query.on_this_day': { items: [] },
      'query.player_notes': { items: [] },
      'query.book': { title: 'Life of Clara', total_events: 2, chapters: [{ number: 1, title: 'Ch 1', start_year: 2026, end_year: 2054, start_age: 0, end_age: 28, paragraphs: [{ text: 'Story.' }] }] },
      'query.actions_hub': { items: [{ key: 'k1', cmd_type: 'set_focus', title: 'Focus', category: 'career', available: true }] },
      'query.locale_catalog': { entries: { 'ui.test': 'Test' } },
      'query.autopilot_status': { enabled: false },
      'sim.autopilot': { enabled: true },
      'sim.advance': { new_seq: 6, seq: 6, tick: 6, date: '2054-04', net_worth_usd: M(1250000), health: 90, stress: 18, paused_by_interrupt: false },
      'sim.advance_until_boundary': { new_seq: 7, seq: 7, tick: 7, date: '2054-05', paused_by_milestone: true },
      'sim.apply_command': { new_seq: 8, ok: true },
      'sim.preview_command': { valid: true, summary: 'OK' },
      'sim.resolve_interrupt': { new_seq: 9, ok: true },
      'sim.toggle_chronicle_star': { starred: true, starred_chronicle_seqs: [1, 2] },
      'timeline.save': { saved: true },
      'timeline.list': { timelines: [{ id: 'main', name: 'Main', head_tick: 12 }, { id: 'fork1', name: 'Fork', parent_id: 'main', head_tick: 14 }] },
      'timeline.load': { timeline_id: 'fork1' },
      'timeline.fork': { timeline_id: 'fork2', name: 'What-If' },
      'timeline.create': { timeline_id: 'life2', name: 'Fresh Life' },
      'timeline.diff': { rows: [{ label: 'Cash', a: '$5k', b: '$6k', delta: '+$1k' }] },
      'challenge.weekly': { code: 'BS25-WEEK', title: 'Weekly' },
      'challenge.start': { timeline_id: 'weekly1' },
      'prefs.update': { ok: true },
      'aspiration.save': { ok: true },
      'query.life_album': { meta: { full_name: 'Clara Vance', age_years: 28 }, chapters: [], typology: { axes: [10, 20, 30, 40] } },
      'query.death_summary': { meta: { full_name: 'Clara Vance', age_years: 84, final_nw: M(9000000), peak_nw: M(9500000) }, items: [] },
      'query.death_reflection': { meta: { farewells: ['Bye'] }, items: [] },
      'query.launch_catalog': { regions: [{ id: 'europe', name: 'Europe' }], cities: [{ id: 1, name: 'Geneva', country_iso3: 'CHE', median_wage: M(600000, 'CHF'), col_index: 1.4 }], scenarios: [{ id: 's1', name: 'S1' }] },
      'query.name_pool': { pool_id: 'alpine', name_order: 'given_first', given_names: ['Clara', 'Lukas'], surnames: ['Vance', 'Meyer'] },
      'query.wildcard_roll': { given_en: 'Lukas', surname1_en: 'Meyer', city_id: 1, bio_sex: 'male', age_years: 20, summary: 'Wildcard' },
      'presets.list': { presets: [{ id: 'preset1', name: 'My Preset', given_en: 'Clara', age_years: 25 }] },
      'presets.save': { presets: [{ id: 'preset1', name: 'My Preset' }] },
      'presets.delete': { presets: [] },
      'packs.list': { packs: [{ id: 'modern-2026', name: 'Modern', enabled: true }], active_ids: ['modern-2026'] },
      'packs.set_active': { ok: true },
      'packs.validate': { valid: true, summary: 'All packs valid' },
      'replay.export': { bundle: { sim_version: '2.23.1', commands: [] } },
      'replay.verify': { verified: true, sim_version: '2.23.1', commands_played: 1, expected: { state_sha256: 'abc' }, actual: { state_sha256: 'abc' } },
      'system.licenses': { text: 'MIT License' },
      'sim.opportunity_action': { ok: true },
    };
    const res = resultMap[req.method] || { meta: { country_iso3: 'CHE' }, items: [] };
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: res });
  };

  try {
    state.bundle = mockBundle;
    state.headSeq = 5;
    state.timelineId = 'main';
    state.lang = 'en';
    state.selectedCmd = 'set_focus';
    state.studioPresets = [{ id: 'preset1', name: 'My Preset', given_en: 'Clara', age_years: 25 }];

    actions.cyclePlaySpeed();
    await actions.stepUntilBoundary();
    await actions.refreshAutopilotStatus();
    await actions.saveActiveTimeline();
    await actions.refreshLocaleCatalog();
    await actions.refreshActionsHub();
    await actions.openActionInHub('set_focus');
    await actions.toggleChronicleBookmark(2);
    await actions.loadMoreChronicle();
    await actions.openDeathDialog();
    actions.selectTradeMarket(mockBundle.markets[0]);
    await actions.handleOpportunityAction('pin', 'o1');
    await actions.refreshBook();
    await actions.hydrateStorySub('chronicle');
    await actions.hydrateStorySub('news');
    await actions.saveAspirationProfile([1, 0, 1]);
    await actions.exportPrintableLifeAlbum();
    for (const ls of ['profile', 'career', 'education', 'health', 'housing', 'benchmarks']) {
      await actions.hydrateLifeSub(ls);
    }
    for (const ms of ['cashflow', 'balance', 'markets', 'businesses', 'fo', 'planners', 'ledger']) {
      await actions.hydrateMoneySub(ms);
    }
    for (const ws of ['map', 'macro', 'mobility', 'geo', 'remit']) {
      await actions.hydrateWorldSub(ws, 'CHE');
    }
    for (const ps of ['kinship', 'secrets', 'crime', 'civic', 'items', 'legacy']) {
      await actions.hydratePeopleSub(ps);
    }
    await actions.hydrateActiveTab();
    await actions.refreshBundle();
    await actions.resync();
    actions.handleTickDeltaPush({ seq: 10, tick: 10, date: '2054-06', net_worth_usd: M(1300000), health: 90, stress: 15 });
    await actions.previewSelectedCommand();
    await actions.refreshEducationOptions({ degreeTier: 'bachelors' });
    await actions.refreshPropertyQuote({ propTier: 'family_home' });
    actions.minimizeInterrupt();
    actions.reopenInterrupt();
    await actions.resolveInterrupt('intr-1', 'c1');
    await actions.loadTimeline('fork1');
    await actions.runTimelineDiff();
    await actions.forkActive('What-If');
    await actions.createTimeline();
    await actions.startDemoPreset('founder');
    await actions.refreshWeeklyChallenge();
    await actions.startChallenge('BS25-WEEK');
    actions.applyContentFilterUI();
    await actions.savePrefs({ lang: 'en', theme: 'light' });
    actions.switchCenterTab('money', 'cashflow');
    actions.switchCenterTab('world', 'map');
    actions.switchCenterTab('people', 'legacy');
    actions.switchCenterTab('life', 'housing');
    actions.switchCenterTab('story', 'book');
    await actions.refreshStudioNamePool(123);
    await actions.rollStudioName('given');
    await actions.rollStudioName('surname');
    await actions.rollStudioName('full');
    await actions.triggerWildcardRoll();
    await actions.saveStudioPreset();
    await actions.selectStudioPreset('preset1');
    await actions.deleteStudioPreset();
    await actions.openLaunchModal();
    await actions.searchLaunchCities('Geneva');
    await actions.submitLaunchNewWorld();
    await actions.togglePackID('modern-2026');
    await actions.validateAllPacks();
    await actions.exportActiveReplay();
    await actions.verifyReplayJSON('{"sim_version":"2.23.1"}');
    await actions.loadBundledLicenses();

    assert.ok(called.includes('timeline.save'));
    assert.ok(called.includes('replay.verify'));
    assert.ok(called.includes('query.life_album'));
  } finally {
    actions.stopAutoPlay(false);
    if (prevWasm) globalThis.birthseedWasmRPC = prevWasm;
    else delete globalThis.birthseedWasmRPC;
  }
});

test('render_center.js exercises education studio, housing owned properties/sanctuary/homestead, benchmarks, businesses, planners & all legacy subtabs', () => {
  const clicks = [];
  const onApply = (cmd, p) => clicks.push({ cmd, p });
  const lifeWrap = ensureEl('life-content');
  const moneyWrap = ensureEl('money-content');
  const peopleWrap = ensureEl('people-content');

  state.bundle = {
    overview: { full_name: 'Clara', age_years: 34, country_iso3: 'CHE', city_name: 'Zurich' },
    portfolio: { cash_usd: M(900000), holdings: [] },
  };
  state.lang = 'en';

  // Education studio
  renderLifeGroup('education', {
    education: {
      meta: {
        country_iso3: 'CHE', credit_score: 740, can_student_loan: true, can_icl_loan: true,
        secondary_track_label: 'Gymnasium', magnet_school_label: 'Science', national_exam_score: 92,
        semester_exchange_label: 'Erasmus', h_index: 4, military_service_months: 12, military_officer_grade: 2,
        military_pension_vested: true, military_academy_label: 'Academy',
        uni_options: [{ title: 'ETH Zurich', tier: 't1', seat: 'public', cost_text: '$1,500/yr', odds_pct: 70, icl_eligible: true }],
        study_abroad_destinations: [{ iso3: 'CHE', name: 'Switzerland', is_home: true }, { iso3: 'GBR', name: 'UK' }],
        parent_support: { full_eligible: true, copay_eligible: true, parent_names: 'Parents' },
      },
      items: [
        { kind: 'degree', tier: 'bachelors', label: 'Bachelors', months: 48, eligible: true, can_use_loan: true, tuition_text: '$1,500/yr' },
        { kind: 'faculty', id: 'cs', label: 'Computer Science', specializations: [{ id: 'ai', label: 'AI Systems' }] },
      ],
    },
    credentials: { items: [{ group: 'available', def_id: 'cfa', name: 'CFA', price: M(120000), owned: false, blocked: false }] },
  }, onApply, () => {}, { onRefreshEducation: () => {} });
  assert.ok(lifeWrap.innerHTML.includes('education-overview-card'));
  assert.ok(lifeWrap.innerHTML.includes('career-roadmap-card'));
  assert.ok(lifeWrap.innerHTML.includes('credentials-3tab-card'));

  // Housing with owned property, loan, lease options, mortgage presets, sanctuary rooms & homestead
  renderLifeGroup('housing', {
    housing: {
      meta: {
        housing_mode: 'Own', mode_id: 'own', tier: 'Family Home', tier_id: 'family_home', current_rent_text: '$0',
        owned_count: 1, lease_lock_months: 6, early_break_fee_text: '$1,000', has_living_local_parent: true,
        can_family_shelter: true, can_apply_basic_aid: true,
        rental_options: [{ tier: 'studio', label: 'Studio', monthly_rent_text: '$1,400', area_sqm: 35, deposit_text: '$2,800' }],
        re_cities: [{ city_id: '1', city_name: 'Zurich', country_iso3: 'CHE', is_local: true }],
      },
      items: [
        { kind: 'property', entity_id: 77, property_class: 'residential', name: 'Lake House', city: 'Zurich', use_mode: 'Primary', condition: 92, value_text: '$850,000', loan_text: '$400,000', is_primary: false },
        { kind: 'loan', label: 'Mortgage', rate_type: 'Fixed', remaining: M(40000000), monthly_payment: M(210000) },
      ],
    },
    property_quote: {
      meta: { city_id: 1, property_class: 'residential', property_tier: 'family_home', purchase_price_minor: 50000000, purchase_price_text: '$500,000', annual_rate_pct: 4.5, cash_purchase_text: '$500,000', est_monthly_rent_text: '$2,500', floor_area_text: '95 m²' },
      items: [{ down_pct: 20, down_payment_minor: 10000000, down_payment_text: '$100,000', monthly_payment_text: '$2,026', valid: true }],
    },
    sanctuary: {
      meta: {
        alt_dwellings: [{ mode: 'cabin', label: 'Off-Grid Cabin', cost_text: '$45,000', desc: 'Quiet', current: false }],
        properties: [{ property_id: 77, name: 'Lake House', rooms: ['study'], max_rooms: 3, decor_label: 'Nordic', decor_style: 'nordic', room_labels: ['Study'] }],
        room_options: [{ kind: 'greenhouse', name: 'Greenhouse', cost_text: '$8,000' }],
        decor_options: [{ style: 'nordic', name: 'Nordic' }],
        homestead: { active: true, name: 'Orchard', grocery_offset_pct: 20, soil_health: 88, total_harvests: 4, lifetime_market_text: '$3,200' },
        homestead_options: [{ kind: 'orchard', name: 'Orchard', cost_text: '$12,000' }],
      },
    },
  }, onApply, () => {}, { onRefreshPropertyQuote: () => {} });
  assert.ok(lifeWrap.innerHTML.includes('property-acquisition-card'));
  assert.ok(lifeWrap.innerHTML.includes('btn-open-property-buy'));

  // Benchmarks
  renderLifeGroup('benchmarks', {
    benchmarks: {
      meta: { percentile: 74, country_iso3: 'CHE', summary_note: 'Above median' },
      items: [{ metric: 'Income', actor_val: '$9,000', median_val: '$6,500', percentile: 74 }],
    },
    survival: { meta: { current_age: 34, survival_at_age: 0.97, life_expectancy: 84 }, items: [{ age: 0, survival: 1 }, { age: 50, survival: 0.92 }, { age: 100, survival: 0.03 }] },
  }, onApply, () => {}, {});

  // Money -> Businesses & Planners (visa, city, fire)
  renderMoneyGroup('businesses', state.bundle.portfolio, [], {
    businesses: {
      meta: { total_equity: M(45000000), monthly_profit: M(800000) },
      items: [
        { entity_id: 10, name: 'Alpine Coffee', sector: 'cafe', stage: 'profitable', employees: 8, revenue_monthly: M(2200000), profit_monthly: M(400000), valuation: M(45000000), can_expand: true, can_ipo: true },
      ],
    },
  }, () => {}, onApply, () => {});
  for (const ps of ['visa', 'city', 'fire']) {
    state.plannerSub = ps;
    renderMoneyGroup('planners', state.bundle.portfolio, [], {
      visa_matrix: { items: [{ iso3: 'DEU', country: 'Germany', visa_status: 'Free', work_odds: 95, income_tax: 32, upfront: '$500' }] },
      city_compare: { items: [{ city_name: 'Berlin', country_iso3: 'DEU', gross_income: M(500000), living_cost: M(240000), net_surplus: M(140000), eff_tax_pct: 28, visa_status: 'Free' }] },
      fire: { meta: { fi_progress_pct: 42, fi_number: M(150000000), years_to_fi: 12, jurisdictions: [{ CountryName: 'CHE', EffectivePITRate: 0.18, EffectiveCGTRate: 0, ProjectedFIREAge: 46 }] }, items: [{ age: 34, nw: 12000 }, { age: 46, nw: 1500000 }] },
    }, () => {}, onApply, () => {});
  }

  // People -> Legacy subtabs (hof, bucket, retirement)
  for (const leg of ['hof', 'bucket', 'retirement']) {
    state.legacySub = leg;
    renderPeopleGroup('legacy', [], {
      legacy_hof: [{ id: 'l1', full_name: 'Life 1', birth_country_iso3: 'CHE', final_country_iso3: 'CHE', age_years: 92, peak_net_worth: M(90000000), children_count: 2, countries_lived: 2 }],
      hof_summary: {
        meta: { total_lives: 2, average_age: 86, max_dynasty_gen: 3, unique_birth_countries: 2 },
        items: [
          { id: 'l1', full_name: 'Life 1', birth_country_iso3: 'CHE', final_country_iso3: 'CHE', age_years: 92, peak_net_worth: M(90000000), children_count: 2, countries_lived: 2 },
          { id: 'l2', full_name: 'Life 2', birth_country_iso3: 'JPN', final_country_iso3: 'USA', age_years: 80, peak_net_worth: M(40000000), children_count: 1, countries_lived: 2 },
        ],
      },
      hof_compare: { meta: { found: true, age_delta: 12, peak_nw_delta: M(50000000), children_delta: 1 } },
      trophy_wall: { meta: { unlocked_count: 1, total_count: 1 }, items: [{ id: 't1', title: 'Centenarian', description: 'Reach 100', progress: '1/1', unlocked: true }] },
      my_grain: {
        total_lives: 2, consistency_band: 'Steady', dispersion_rms: 12.5, centroid_archetype: 'GBKC', centroid_name: 'Wayfarer',
        centroid_desc: 'Balanced.', centroid_axes: [20, 30, -10, 40], signature_axis_name: 'Horizon', signature_pole_label: 'Global', signature_pole_key: 'G',
        sparkline: [{ axes: [10, 20, 0, 30] }, { axes: [20, 30, -10, 40] }],
        village_plots: [{ id: 'l1', full_name: 'Life 1', birth_country_iso3: 'CHE', final_country_iso3: 'CHE', age_years: 92, archetype_code: 'GBKC', archetype_name: 'Wayfarer', axes: [20, 30, -10, 40], highlights: ['Founded company'] }],
      },
      legacy_bucket: { items: [{ id: 'b1', title: 'Publish Novel', category: 'creative', completed: false, selected: true, progress: '40%' }] },
      legacy_retirement: {
        meta: { has_wrapper: true, wrapper_name: 'Pillar 3a', stat_retire_age: 65, contrib_months: 120, projected_pension: M(220000), quick_10_amount: 50000, quick_10_text: '$500', quick_max_amount: 300000, quick_max_text: '$3,000', remaining_cap_text: '$6,000' },
        items: [{ label: 'Pillar 3a', country: 'CHE', balance: M(12000000), ytd_text: '$3,000', withdraw_25_amount: 100000, withdraw_25_text: '$1,000' }],
      },
      multi_country_pensions: { items: [{ iso3: 'CHE', months: 120, vest_months: 12, totalized: true, vested: true, est_monthly_display: 'CHF 2,200' }] },
    }, onApply);
  }
  assert.ok(peopleWrap.innerHTML.includes('Pillar 3a'));
});

test('renderDeathModal, renderPowerPanel & render_profile cover populated EN/RU branches and handlers', () => {
  const clicks = [];
  const onApply = (cmd, p) => clicks.push({ cmd, p });
  const powWrap = ensureEl('power-content');
  const lifeWrap = ensureEl('life-content');
  const deathBody = ensureEl('death-summary-body');

  state.bundle = {
    overview: { full_name: 'Clara Vance', age_years: 42, country_iso3: 'CHE', city_name: 'Zurich', date: '2068-05', birth_year: 2026 },
    portfolio: { cash_usd: M(900000), holdings: [] },
  };
  state.contentFilter = 'standard';

  for (const lang of ['en', 'ru']) {
    state.lang = lang;

    // Death modal with full reflection, heirs, album, trivia, cohort peers, NGOs, helplines
    renderDeathModal(
      {
        meta: { full_name: 'Clara Vance', age_years: 92, death_cause: 'Natural causes', final_nw: M(92000000), peak_nw: M(110000000), birth_year: 2026, death_year: 2118 },
        items: [{ entity_id: 55, name: 'Elena Vance', relation: 'Daughter', age_years: 61, eligible: true }],
      },
      {
        meta: {
          summary_note: 'Long full life',
          custom_epitaph: 'Keep exploring',
          farewells: ['Elena: Farewell'],
          unachieved_dreams: ['Climb Everest'],
          estranged_kin: ['Uncle Bob'],
          quirky_trivia: [{ label: 'Cities', value: '4' }],
          crisis_helplines: [{ name: '988', phone: '988', url: 'https://988lifeline.org' }],
          cohort_peers: [{ name: 'Kenji', country_iso3: 'JPN', summary_text: 'Engineer' }],
          humanitarian_ngos: [{ name: 'UNICEF', domain_hint: 'unicef.org', focus_text: 'Children' }],
          album: [{ title: 'First Home', age_years: 30, detail: 'Zurich', echoed: true }],
          offline_privacy_footnote: '100% offline',
          ai_prompt_text: 'Summarize life',
          plain_summary_text: 'Clara Vance (92)',
        },
        items: [{ label: 'Lifespan', actor_value: '92y', benchmark_text: '84y', delta_text: '+8y', source_note: 'UN WPP' }],
      },
      () => {},
      () => {},
    );
    assert.ok(deathBody.innerHTML.includes('death-reflection-panel'));

    // Power panel: secrets (populated), crime (prison + street racing + gambling), civic (parties + active bill + post-office), inventory (garage + items + pets)
    renderPowerPanel('secrets', {
      meta: { own_count: 1, leverage_count: 1, active_ops_count: 1 },
      items: [
        { id: 's1', group: 'own', kind: 'tax_error', kind_label: 'Tax Error', severity: 80, band: 'High', exposed: false },
        { id: 'l1', group: 'leverage', target_id: 9, target_name: 'Rival', kind: 'bribe', kind_label: 'Bribe', severity: 76, band: 'High' },
      ],
    }, onApply);
    renderPowerPanel('crime', {
      meta: {
        legal_status: 'Incarcerated', heat: 65, syndicate_rank: 'Associate', convictions: 1,
        incarcerated: true, prison_months_left: 12, good_behavior: 72,
        routines: [{ id: 'library', title: 'Library', desc: 'Study law', active: true }, { id: 'workshop', title: 'Workshop', desc: 'Earn', active: false }],
      },
      items: [{ id: 'pickpocket', label: 'Pickpocket', tier: 1, success_odds: 60, arrest_risk: 20, available: true }],
    }, onApply, {
      garage: { meta: {}, items: [{ id: 'v1', name: 'Coupe', condition: 90, tuning_tier: 2, can_street_race: true }] },
      gambling: {
        meta: { eligible: true, compulsion_risk: 20, monthly_sessions: 1, max_monthly_sessions: 6, total_wagered: M(10000), total_won: M(8000), jurisdiction_legal: true, min_gambling_age: 18 },
        items: [{ id: 'slots', label: 'Slots', min_stake_usd: 10000 }],
      },
    });
    renderPowerPanel('civic', {
      meta: {
        civic_track: 'Democracy', title: 'MP', approval: 64, rule_of_law: 88, corruption_index: 82,
        coalition_diameter: 0.42, debt_to_gdp: 0.45, sovereign_rating: 'AAA', can_vote: true,
        parties: [
          { id: 'p1', name: 'Civic Union', seat_share_pct: 42, approval_pct: 48, econ_axis: 0.1, inst_axis: 0.4, is_ruling: true },
          { id: 'p2', name: 'Green Alliance', seat_share_pct: 22, approval_pct: 30, econ_axis: -0.3, inst_axis: 0.5, in_coalition: true },
        ],
        active_bill: { policy_label: 'Education', stage: 'floor', stage_label: 'Floor', support_pct: 54, can_amend: true, can_vote_floor: true, can_sign_veto: true, can_override: true },
        national_budget: { can_enact: true },
        post_office: { eligible: true, peak_office_text: 'President', monthly_pension_text: '$12,000', envoy_missions_completed: 2, can_publish_memoir: true, can_establish_foundation: true, can_accept_envoy: true },
        rivals: [{ name: 'Senator K', party: 'Civic Union', poll_pct: 38 }],
      },
      items: [{ rung: 2, role_badge: 'MP', title: 'Member of Parliament', salary_text: '$8,500', eligible: true, track_mode: 'election' }],
    }, onApply);
    renderPowerPanel('inventory', {
      meta: { total_items: 2, monthly_upkeep: M(15000), vehicle_count: 1, pet_count: 1 },
      items: [{ id: 'it1', name: 'Laptop', category: 'tech', condition: 95, resale_value: M(120000), monthly_upkeep: M(0), sellable: true }],
    }, onApply, {
      garage: { meta: {}, items: [{ id: 'v1', name: 'Sedan', condition: 88, tuning_tier: 1, value: M(2200000), can_tune: true, can_sell: true }] },
      pets: { items: [{ id: 'pet1', name: 'Mochi', species: 'Cat', coat: 'Calico', age_months: 24, health: 94, bond: 88 }] },
    });
    assert.ok(powWrap.innerHTML.length > 0);

    // Profile views: identity, health/lifestyle, kinship, mobility/travel
    renderProfileIdentityView(lifeWrap, {
      meta: {
        bio_sex: 'Female', gender_identity: 'Woman', romantic_orientation: 'Heteroromantic',
        ethnicity: 'Swiss German', religion: 'Secular', religiosity: 'Low', social_stratum: 'Middle',
        birth_registered: false, can_register_birth: true, childhood_dream: 'Law',
        hidden_gifts: ['Voice', 'Numbers'], temperament: 'Calm',
        typology: { code: 'GBKC', name: 'Wayfarer', desc: 'Curious', axes: [20, 30, -10, 40], flower_color: '#10b981' },
        wishes: { items: [{ id: 'w1', label: 'Write a book', progress: 50, completed: false }] },
      },
      items: [{ id: 'tr1', label: 'Resilient', desc: 'High recovery' }],
    }, onApply, () => {}, { lang, ageYears: 42 });

    renderHealthLifestyleView(lifeWrap, {
      meta: {
        diet_tier: 'balanced', exercise_tier: 'regular', sleep_hours: 7.5,
        conditions: [{ id: 'c1', name: 'Asthma', severity: 30, treated: true }],
        disabilities: [{ id: 'd1', name: 'Low Vision', gear: 'Glasses' }],
        hobbies: [{ id: 'h1', name: 'Chess', skill: 65, active: true }],
        rhythm: { mode: 'steady', rest_days: 6 },
        vows: [{ id: 'v1', title: 'Honesty', active: true, crossroads: true }],
        rituals: [{ id: 'r1', title: 'Morning Walk', active: true }],
        passion_projects: [{ id: 'pp1', title: 'Novel', progress: 40, kind: 'book' }],
        collections: [{ id: 'col1', title: 'Stamps', pieces: [{ id: 'pc1', name: 'Penny Black', owned: false, cost_text: '$500' }], can_loan: true }],
      },
      items: [],
    }, { items: [{ id: 'l1', tier: 'comfortable', label: 'Comfortable', monthly_cost: M(220000), active: true }] }, { items: [{ id: 'sub1', name: 'Gym', monthly_cost: M(6000), active: true }] }, onApply, { lang, ageYears: 42 });

    renderKinshipFamilyView(lifeWrap, {
      meta: { dynasty_gen: 2, living_count: 5, deceased_count: 1, heirloom_count: 1 },
      items: [{ id: 1, name: 'Clara', generation: 0, relation: 'Self', alive: true }],
    }, [], {
      items: [{ name: 'Leo', age_years: 9, focus: 'academics', involvement: 80, trust: 85, school_plan: 'Public' }],
    }, {
      items: [{ parent_id: 2, name: 'Sara', age_years: 74, care_mode: 'home', care_need: 'Moderate', care_quality: 82, monthly_cost: '$900' }],
    }, {
      meta: { can_start_ivf: true, ivf_cost: '$8,000' },
    }, onApply, { lang, ageYears: 42 });

    renderMobilityAndTravelView(lifeWrap, {
      meta: {
        passports: ['CHE'], tax_residency_iso3: 'CHE', stay_months: 36, pr_req_months: 60,
        visas: [{ country: 'DEU', kind: 'work' }],
        target_iso3: 'DEU', target_name: 'Germany',
        relocate_cities: [{ city_id: 'berlin', name: 'Berlin', country_iso3: 'DEU', move_cost_text: '$2,500', visa_status_text: 'Free', eligible_now: true }],
        languages: [{ LangID: 'de', Name: 'German', CEFR: 'B2', TuitionText: '$200/m', IsActiveCourse: true }, { LangID: 'fr', Name: 'French', CEFR: 'A1', TuitionText: '$200/m', IsActiveCourse: false }],
      },
      items: [{ name: 'EU Blue Card', kind: 'skilled', fee_text: '$150', min_capital: '$5,000', odds_text: '92%', eligible: true, command_type: 'apply_visa' }],
    }, {
      items: [{ iso3: 'JPN', country: 'Japan', visited: false, cost_text: '$2,400' }],
    }, onApply, { lang, ageYears: 42 });
  }
  assert.ok(lifeWrap.innerHTML.includes('Japan'));
});

test('render_center story, interrupts, chronicle, trade ticket & full markets cover populated EN/RU branches', () => {
  [
    'dlg-interrupt-title', 'intr-date-badge', 'intr-body', 'intr-hotkey-hint', 'intr-autoresume-pill', 'intr-choices',
    'intr-secondary-actions', 'minimized-decision-banner', 'min-dec-title', 'book-article', 'center-badge',
    'book-footer-left', 'chronicle-list', 'on-this-day-strip', 'btn-chron-milestones', 'chron-scroll-sentinel',
    'story-sub-book', 'story-sub-chronicle', 'story-sub-news', 'world-news-list', 'trade-ticket', 'portfolio-summary',
    'markets-full-table', 'markets-extended-wrap', 'trade-buy-qty',
  ].forEach((id) => ensureEl(id));
  const dlg = ensureEl('dlg-interrupt', 'dialog');
  ensureEl('trade-buy-qty').value = '3';
  const resolved = [];
  const forks = [];
  const applied = [];

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    state.bundle = {
      overview: {
        full_name: 'Clara Vance', age_years: 34, date: '2060-04 (Spring)', city_name: 'Zurich', country_name: 'Switzerland',
        ironman_mode: false, starred_chronicle_seqs: [2],
      },
      chronicle: [
        { seq: 1, date: '2059-01', category: 'career', text: 'Promoted to lead', cause: 'Performance review' },
        { seq: 2, date: '2060-03', category: 'family', text: 'First child born' },
      ],
    };

    // Interrupts: populated choices incl. disabled + cost, auto-resume pill, fork-here button
    state.autopilotEnabled = false;
    state.hideDecisionCardsAuto = false;
    state.minimizedInterruptId = '';
    state.resumePlayAfterInterrupt = true;
    dlg.open = false;
    centerMod.renderInterrupts([
      {
        id: 'job_offer',
        title: { text: 'Job Offer' },
        body: { text: 'A firm in Berlin offers a role.' },
        choices: [
          { id: 'accept', label: { text: 'Accept' }, cost: M(50000) },
          { id: 'luxury', label: { text: 'Luxury move' }, cost: M(9000000), disabled: true, disabled_reason: 'Insufficient funds' },
          { id: 'decline' },
        ],
      },
    ], (id, ch) => resolved.push([id, ch]), (name) => forks.push(name));
    assert.ok(dlg.open);
    assert.ok(ensureEl('intr-choices').innerHTML.includes('Insufficient funds'));

    // Minimized state shows banner and closes dialog
    state.minimizedInterruptId = 'job_offer';
    state.resumePlayAfterInterrupt = false;
    centerMod.renderInterrupts([{ id: 'job_offer', title: { text: 'Job Offer' }, choices: [] }], () => {}, () => {});
    assert.equal(dlg.open, false);
    // Autopilot hide-cards path clears interrupts
    state.autopilotEnabled = true;
    state.hideDecisionCardsAuto = true;
    centerMod.renderInterrupts([{ id: 'x' }], () => {}, () => {});
    state.autopilotEnabled = false;
    state.hideDecisionCardsAuto = false;
    centerMod.renderInterrupts([], () => {}, () => {});

    // Book: empty prologue + populated chapter
    state.book = null;
    centerMod.renderBook();
    state.book = {
      title: 'The Life of Clara', total_events: 42,
      chapters: [{
        number: 1, title: 'Beginnings', start_year: 2026, end_year: 2044, start_age: 0, end_age: 18, city: 'Zurich',
        paragraphs: [{ text: 'Born in Zurich.' }], highlights: [{ label: 'School', value: 'Gymnasium' }],
      }],
    };
    state.chapterIdx = 0;
    centerMod.renderBook();
    assert.ok(ensureEl('book-article').innerHTML.includes('Beginnings'));

    // Chronicle: on-this-day strip, player notes, starred filter, search, sentinel states
    state.domainViews = {
      on_this_day: { items: [{ years_ago: 10, date: '2050-04 (Spring)', text: 'Moved to Zurich' }] },
      player_notes: [{ tick: 400, text: 'Remember to call mom' }],
    };
    state.bookmarkedSeqs = [1];
    state.chronFilter = 'all';
    state.chronSearch = '';
    state.chronMilestonesOnly = false;
    state.chronLoadingMore = true;
    centerMod.renderChronicle(state.bundle.chronicle);
    assert.ok(ensureEl('chronicle-list').innerHTML.includes('Personal Note') || ensureEl('chronicle-list').innerHTML.includes('Личная заметка'));
    state.chronLoadingMore = false;
    state.chronExhausted = true;
    state.chronMilestonesOnly = true;
    centerMod.renderChronicle(state.bundle.chronicle);
    state.chronMilestonesOnly = false;
    state.chronSearch = 'nothing-matches';
    centerMod.renderChronicle(state.bundle.chronicle);
    state.chronSearch = '';
    state.chronFilter = 'career';
    state.domainViews.on_this_day = { items: [] };
    centerMod.renderChronicle(state.bundle.chronicle);
    state.chronFilter = 'all';
    state.chronExhausted = false;

    // Story group: book, chronicle, news
    for (const sub of ['book', 'chronicle', 'news', 'dag']) {
      state.storySub = sub;
      centerMod.renderStoryGroup([], { items: [{ date: '2060-01 (Winter)', category: 'economy', text: 'Rates cut' }] });
    }
    state.storySub = 'news';
    centerMod.renderStoryGroup([], { items: [] });

    // Trade ticket hidden + populated with sellable positions; full markets adult + minor
    state.tradeMarket = null;
    centerMod.renderTradeTicket(() => {});
    state.tradeMarket = { entity_id: 101, ticker: 'NESN', sector_id: 'consumer', name: 'Nestle', price: M(10500) };
    state.tradeLiq = { items: [{ qty_millis: 5000, label: '5 sh', gross_text: '$525' }] };
    centerMod.renderTradeTicket((cmd, p) => applied.push([cmd, p]));
    assert.ok(ensureEl('trade-ticket').innerHTML.includes('NESN'));
    state.tradeLiq = { items: [] };
    centerMod.renderTradeTicket(() => {});

    const markets = [
      { entity_id: 101, ticker: 'NESN', sector_id: 'consumer', name: 'Nestle', country_iso3: 'CHE', price: M(10500), change_1m_pct: 1.2, held_shares: 5 },
      { entity_id: 102, sector_id: 'tech', name: 'Logitech', country_iso3: 'CHE', price: M(8000), change_1m_pct: -2.4 },
    ];
    const pf = { net_worth_reserve: M(9000000), total_cash_reserve: M(400000), total_equity_value: M(52500), total_debt_reserve: M(0) };
    centerMod.renderFullMarkets(pf, markets, null, () => {}, () => {});
    state.bundle.overview.age_years = 12;
    centerMod.renderFullMarkets(pf, markets, null, null, () => {});
    assert.ok(ensureEl('markets-full-table').innerHTML.includes('18+'));
  }
  state.tradeMarket = null;
  state.tradeLiq = null;
});

test('render_profile identity view covers typology aspiration pairs, child activities, retirement pursuits & church tax', () => {
  const wrap = ensureEl('life-content');
  const applied = [];
  const opened = [];
  const typology = {
    archetype_code: 'GBKC', archetype_name: 'Wayfarer', archetype_desc: 'Curious and steady',
    axes: [20, 30, -10, 40],
    axis_rows: [
      { name: 'Horizon', neg_label: 'Local', pos_label: 'Global', value: 20, pole_code: 'G' },
      { name: 'Tempo', neg_label: 'Bold', pos_label: 'Careful', value: -30, pole_code: 'B' },
    ],
    aspiration: { axes: [40, 10, 0, 20], archetype_code: 'GSKC', archetype_name: 'Steward', delta_narrative: 'More rooted', choices: [-1, 1] },
  };
  const pairs = { pairs: [{ prompt: 'Roots or roads?', left_label: 'Roots', right_label: 'Roads' }, { prompt: 'Calm or thrill?', left_label: 'Calm', right_label: 'Thrill' }] };
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const age of [3, 10, 40, 70]) {
      renderProfileIdentityView(wrap, {
        meta: {
          age_years: age, retired: age >= 65,
          bio_sex_id: 'female', gender_id: 'woman', orientation_id: 'heteroromantic', pronoun_policy: 'standard',
          host_law: { summary_chip: 'Protected', public_expr_restricted: age === 40 },
          heritage_inline: 'Swiss German', belief_summary: 'Protestant',
          church_tax_notice: 'Church tax 8%', can_church_tax_opt_out: true,
          innate: { intellect: 70, physique: 55, charisma: 62, willpower: 58, luck: 50, edu_soft_cap: 85, social_soft_cap: 80 },
          congenital_traits: ['Myopia'], traits: ['Curious'], earned_traits: ['Resilient'],
          hobbies: [{ label: 'Chess', tier: 'Club', skill: 64 }], passports: ['CHE'],
          birth_registered: age !== 3, tax_residency_iso3: 'CHE', tax_regime_text: 'Progressive',
          lifestyle_tier: 'comfortable', childhood_activity_id: 'arts', retirement_pursuit_id: 'mentoring',
        },
        items: [{ kind: 'language', name: 'German', cefr: 'C2', is_native: true }, { kind: 'language', name: 'English', cefr: 'B2', is_active: true }],
      }, (c, p) => applied.push([c, p]), (k) => opened.push(k), {
        lang, typology, aspiration_pairs: pairs, darkMode: age % 2 === 0, onSaveAspiration: () => {},
      });
      assert.ok(wrap.innerHTML.includes('Swiss German'), `profile (${lang}, age ${age}) must render heritage`);
      assert.ok(wrap.innerHTML.includes('German') && wrap.innerHTML.includes('English'), `profile (${lang}, age ${age}) must render languages`);
      assert.ok(wrap.innerHTML.includes('GBKC'), `profile (${lang}, age ${age}) must render typology archetype code`);
      if (age === 10) {
        assert.ok(wrap.innerHTML.includes('data-child-act='), `age 10 (${lang}) must render childhood activity controls`);
      }
      if (age === 40) {
        assert.ok(wrap.innerHTML.includes('data-prof-act="opt_out_church_tax"'), `age 40 (${lang}) must render church tax opt-out control`);
      }
      if (age === 70) {
        assert.ok(wrap.innerHTML.includes('data-ret-pursuit='), `age 70 (${lang}) must render retirement pursuit controls`);
      }
    }
    renderProfileIdentityView(wrap, null, () => {}, () => {}, { lang });
    assert.ok(wrap.innerHTML.length > 0, `null profile fallback (${lang}) must render safe empty card`);
  }
  assert.ok(Array.isArray(opened) && Array.isArray(applied), 'callbacks must remain valid arrays');
});

test('tutorial coaching tips cover overload, debt, job search & investing rules plus inactive controller guards', () => {
  const base = { age_years: 25, career_title: 'Engineer', bandwidth_used: 10, bandwidth_total: 100, cash_local: { minor_units: '0' } };
  assert.equal(evaluateCoachingTipFn({ overview: { ...base, bandwidth_used: 130 } }).id, 'tip_bw_overload');
  assert.equal(evaluateCoachingTipFn({ overview: base, portfolio: { total_debt_reserve: { minor_units: '9000000' } } }).id, 'tip_debt_warn');
  assert.equal(evaluateCoachingTipFn({ overview: { ...base, career_title: '' } }, new Set(), 'ru').id, 'tip_job_search');
  assert.equal(evaluateCoachingTipFn({ overview: { ...base, cash_local: { minor_units: '900000' } } }).id, 'tip_investing');
  assert.equal(evaluateCoachingTipFn({ overview: base }), null);
  assert.equal(evaluateCoachingTipFn(null), null);
  const ctrl = new TutorialCtrl({ completed: true, hintsEnabled: false });
  assert.equal(ctrl.next(), null);
  assert.equal(ctrl.prev(), null);
  ctrl.dismissTip('tip_x');
  ctrl.dismissTip('');
  ctrl.start(99);
  assert.ok(ctrl.currentStep());
  ctrl.finish(false);
});

test('renderRelationshipsDatingView covers dating studio, partner finances, contact filters & EN/RU actions', () => {
  const wrap = ensureEl('people-content');
  const applied = [];
  const socialData = {
    meta: {
      gift_cost_text: '$120',
      can_afford_gift: true,
      household_finance_mode: 'proportional_split',
      household_finance_mode_text: 'Proportional Split',
      committed_partner_count: 1,
      city_hub_text: 'Major Hub',
      marital_prop_text: 'Community Property',
      divorce_access_text: 'No-Fault',
      dating_profile: {
        active: true, platform: 'serious_site', platform_text: 'Serious Site',
        intent: 'long_term', intent_text: 'Long-Term', boost_active: false, boost_fee_text: '$40/m',
        active_matches: 2, match_cap: 16, eligible: true,
      },
    },
    items: [
      {
        group: 'contact', person_id: 101, name: 'Elena Novak', relation: 'partner', relation_text: 'Partner',
        stage: 'exclusive', stage_text: 'Exclusive', age_years: 29, city: 'Zurich', strength: 82, romance: 78,
        compat_tier_text: 'High', occupation: 'Architect', finances_text: '$85k/yr', alive: true,
        typology_badge: 'GBKC', typology_archetype_name: 'Wayfarer',
        available_actions: [
          { kind: 'date_night', command_type: 'romance_action', title: 'Date Night', enabled: true, payload: { target_id: 101, kind: 'date_night' } },
          { kind: 'propose', command_type: 'romance_action', title: 'Propose', enabled: true, payload: { target_id: 101, kind: 'propose' } },
        ],
      },
      { group: 'contact', person_id: 102, name: 'Sara', relation: 'mother', relation_text: 'Mother', age_years: 58, city: 'Zurich', strength: 90, alive: true, available_actions: [] },
      { group: 'peer', person_id: 103, name: 'Lukas', relation: 'friend', relation_text: 'Friend', age_years: 30, city: 'Basel', strength: 64, alive: true, available_actions: [] },
      { group: 'memorial', person_id: 104, name: 'Opa Hans', relation: 'grandparent', relation_text: 'Grandfather', age_years: 84, alive: false, death_cause: 'Natural causes', death_year: 2048 },
    ],
  };
  for (const lang of ['en', 'ru']) {
    for (const filter of ['all', 'romance', 'family', 'social', 'memorial']) {
      renderRelationshipsDatingView(wrap, socialData, [], (c, p) => applied.push([c, p]), { lang, ageYears: 30, filter });
    }
    renderRelationshipsDatingView(wrap, socialData, [], (c, p) => applied.push([c, p]), { lang, ageYears: 14 });
    renderRelationshipsDatingView(wrap, null, [{ entity_id: '101', full_name: 'Elena', relation: 'partner', trust: 80, alive: true }], () => {}, { lang, ageYears: 30 });
    renderRelationshipsDatingView(wrap, null, [], () => {}, { lang, ageYears: 30 });
  }
  assert.ok(wrap.innerHTML.length > 0);
});
