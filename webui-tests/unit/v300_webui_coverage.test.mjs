import test from 'node:test';
import assert from 'node:assert/strict';

const docMap = new Map();
const extraSelectorMap = new Map();

function makeEl(tag = 'div', id = '') {
  const listeners = new Map();
  const classes = new Set();
  const attrs = new Map();
  let _innerHTML = '';
  let _textContent = '';
  const el = {
    tagName: tag.toUpperCase(),
    id,
    value: '',
    checked: false,
    disabled: false,
    open: false,
    title: '',
    min: '',
    max: '',
    options: [],
    dataset: {},
    style: { setProperty() {} },
    classList: {
      add(...cs) { cs.forEach((c) => classes.add(c)); },
      remove(...cs) { cs.delete ? cs.forEach((c) => classes.delete(c)) : cs.forEach((c) => classes.delete(c)); },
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
    addEventListener(ev, fn) {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    dispatchEvent(ev) {
      const fns = listeners.get(ev.type || ev) || [];
      fns.forEach((fn) => fn(typeof ev === 'string' ? { type: ev, preventDefault() {}, stopPropagation() {}, target: el } : ev));
    },
    click() { this.dispatchEvent({ type: 'click', preventDefault() {}, stopPropagation() {}, target: el }); },
    showModal() { el.open = true; },
    close() { el.open = false; },
    get innerHTML() { return _innerHTML; },
    set innerHTML(v) {
      _innerHTML = String(v || '');
      if (el.tagName === 'SELECT') {
        const opts = [];
        const re = /<option[^>]*value="([^"]*)"/g;
        let m;
        while ((m = re.exec(_innerHTML)) !== null) opts.push({ value: m[1] });
        el.options = opts;
      }
    },
    get textContent() { return _textContent; },
    set textContent(v) { _textContent = String(v || ''); },
    querySelectorAll(sel) {
      if (sel.startsWith('#')) {
        const hit = docMap.get(sel.slice(1));
        return hit ? [hit] : [];
      }
      const matches = [];
      const attrMatch = sel.match(/\[([a-z0-9_-]+)(?:="([^"]+)")?\]/i);
      if (attrMatch) {
        const attrName = attrMatch[1];
        const re = new RegExp(`${attrName}="([^"]*)"`, 'g');
        let m;
        let idx = 0;
        while ((m = re.exec(_innerHTML)) !== null) {
          const btn = makeEl('button');
          const camel = attrName.replace(/^data-/, '').replace(/-([a-z])/g, (_, c) => c.toUpperCase());
          btn.dataset[camel] = m[1];
          const tagStart = Math.max(0, _innerHTML.lastIndexOf('<', m.index));
          const tagEnd = _innerHTML.indexOf('>', m.index);
          const snippet = _innerHTML.slice(tagStart, tagEnd >= 0 ? tagEnd + 1 : m.index + 120);
          const extraRe = /data-([a-z0-9-]+)="([^"]*)"/g;
          let em;
          while ((em = extraRe.exec(snippet)) !== null) {
            const c2 = em[1].replace(/-([a-z])/g, (_, c) => c.toUpperCase());
            btn.dataset[c2] = em[2];
          }
          matches.push(btn);
          idx++;
          if (idx > 60) break;
        }
      }
      return matches;
    },
    querySelector(sel) {
      if (sel === '#btn-toggle-politics-career' && _innerHTML.includes('btn-toggle-politics-career')) {
        const btn = makeEl('button', 'btn-toggle-politics-career');
        docMap.set('btn-toggle-politics-career', btn);
        return btn;
      }
      if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
      return this.querySelectorAll(sel)[0] || null;
    },
  };
  if (id) docMap.set(id, el);
  return el;
}

const elIds = [
  'studio-portrait-preview', 'studio-name-preview-en', 'studio-name-preview-ru', 'studio-pool-badge',
  'dl-studio-given', 'dl-studio-surname', 'launch-given-en', 'launch-ethnicity', 'launch-secondary-ethnicity',
  'launch-studio-mode', 'studio-pointbuy-pill', 'studio-preset-select', 'launch-pane-random_birth',
  'launch-pane-custom_birth', 'launch-pane-scenario', 'launch-regions-list', 'launch-city-count',
  'launch-cities-body', 'launch-scenarios-list', 'launch-weekly-summary', 'launch-saved-list',
  'launch-packs-list', 'launch-packs-meta', 'power-content', 'people-content',
  'launch-family-class', 'launch-bio-sex', 'launch-gender', 'launch-orientation', 'launch-quick-start',
  'launch-birth-era', 'launch-birth-month', 'launch-family-structure', 'launch-multiple-birth',
  'launch-birth-reg', 'launch-religion', 'launch-religiosity', 'launch-social-stratum',
  'launch-livelihood', 'launch-disability',
];
elIds.forEach((id) => makeEl(id.includes('select') || id.startsWith('launch-') && !id.includes('list') && !id.includes('pane') && !id.includes('body') && !id.includes('count') && !id.includes('summary') ? 'select' : 'div', id));
['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => {
  const inp = makeEl('input', `launch-attr-${k}`);
  inp.value = '12';
  makeEl('span', `val-attr-${k}`);
});

const launchTabBtns = ['random_birth', 'custom_birth', 'scenario'].map((tab) => {
  const b = makeEl('button');
  b.dataset.launchTab = tab;
  return b;
});
const powerSubBtns = ['secrets', 'crime', 'civic', 'items'].map((sub) => {
  const b = makeEl('button');
  b.dataset.powerSub = sub;
  return b;
});
extraSelectorMap.set('[data-launch-tab]', launchTabBtns);
extraSelectorMap.set('[data-power-sub]', powerSubBtns);

globalThis.document = {
  documentElement: { lang: 'en', setAttribute() {}, style: { setProperty() {} } },
  getElementById(id) { return docMap.get(id) || null; },
  querySelectorAll(sel) { return extraSelectorMap.get(sel) || []; },
  querySelector(sel) {
    if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
    const list = extraSelectorMap.get(sel);
    return list ? list[0] : null;
  },
  createElement(tag) { return makeEl(tag); },
};
globalThis.window = { matchMedia: () => ({ matches: false }) };

const { state } = await import('../../internal/webui/assets/js/state.js');
const {
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
  renderLaunchModal,
  renderPackManagerCard,
} = await import('../../internal/webui/assets/js/render_launch.js');
const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
const {
  renderHUDAndDossier,
  renderTrajectorySVG,
  renderMiniMarkets,
  renderRegimeBanner,
  renderVitals,
  renderVitalsModal,
} = await import('../../internal/webui/assets/js/render_hud.js');
const {
  renderKinship,
  renderTimelines,
  renderTimelineDiff,
  renderOpportunities,
  renderScenarioOptions,
  renderDynamicSettingsOptions,
  renderShortcutsHelpModal,
  renderActiveProcesses,
  renderCommandCatalog,
  renderStructuredPreview,
  renderMainMenu,
  renderSaveLoadModal,
  renderNotificationsDrawer,
} = await import('../../internal/webui/assets/js/render_panels.js');

test('render_launch.js covers EN/RU studio preview, point-buy/sandbox attributes, presets, regions, cities, scenarios, weekly & packs', () => {
  // 1. Studio preview EN & RU across pool orders, declension, dual_surname, wife_retains, ethnicities
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    renderStudioPreview({
      pool_id: 'east_slavic',
      display_order: 'patronymic',
      declension_class: 'slavic',
      dual_surname: true,
      wife_retains: true,
      preview_full_name_en: 'Ivan Petrovich Smirnov',
      preview_full_name_ru: 'Иван Петрович Смирнов',
      given_names: [{ en: 'Ivan', ru: 'Иван' }, { en: 'Alex', ru: '' }],
      surnames: [{ en: 'Smirnov', ru: 'Смирнов' }],
      ethnicities: [{ id: 'russian', en: 'Russian', ru: 'Русские' }],
    });
    assert.ok(docMap.get('studio-pool-badge').textContent.length > 0);
    assert.ok(docMap.get('dl-studio-given').innerHTML.includes('Ivan'));
  }

  // 2. Attribute summary across Auto, Custom (clamping <=55 and >55), and Sandbox modes
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    docMap.get('launch-studio-mode').value = '';
    renderStudioAttributeSummary();
    assert.ok(docMap.get('studio-pointbuy-pill').textContent.length > 0);

    docMap.get('launch-studio-mode').value = 'custom';
    ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => { docMap.get(`launch-attr-${k}`).value = '18'; });
    renderStudioAttributeSummary();
    assert.equal(docMap.get('launch-attr-int').value, '16');
    assert.ok(docMap.get('studio-pointbuy-pill').className.includes('neg'));

    ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => { docMap.get(`launch-attr-${k}`).value = '3'; });
    renderStudioAttributeSummary();
    assert.equal(docMap.get('launch-attr-int').value, '5');
    assert.ok(docMap.get('studio-pointbuy-pill').className.includes('pos'));

    docMap.get('launch-studio-mode').value = 'sandbox';
    renderStudioAttributeSummary();
    assert.ok(docMap.get('studio-pointbuy-pill').className.includes('pill-accent'));
  }

  // 3. Studio presets select preserves active selection
  docMap.get('studio-preset-select').value = 'p2';
  renderStudioPresetsSelect([{ id: 'p1', name: 'A' }, { id: 'p2', name: 'B' }]);
  assert.equal(docMap.get('studio-preset-select').value, 'p2');

  // 4. Launch modal full flows across EN & RU, region/city/scenario picks, weekly formatting, saved lives & packs
  const catalog = {
    total_countries: 186,
    total_cities: 1116,
    regions: [
      { key: 'core_6', label: 'Legacy', country_count: 6, city_count: 12 },
      { key: 'europe', label: 'Europe', country_count: 42, city_count: 250 },
      { key: 'asia', label: 'Asia', country_count: 45, city_count: 300 },
    ],
    cities: [
      { city_id: 'c_ber', city_name: 'Berlin', country_name: 'Germany', country_iso3: 'DEU', median_formal_wage: { formatted: '$4,500' }, col_mult: 1.05 },
      { city_id: 'c_nyc', city_name: 'New York', country_name: 'USA', country_iso3: 'USA', median_formal_wage: { formatted: '$6,500' }, col_mult: 1.35 },
    ],
    scenarios: [
      { id: 'refugee', title: 'Refugee to Founder', difficulty: 'hard', summary: 'Start from zero' },
      { id: 'heir', title: 'Dynasty Heir', difficulty: 'standard', summary: 'Manage legacy' },
    ],
    family_classes: [{ id: 'middle', label: 'Middle' }],
    biological_sexes: [{ id: 'female', label: 'Female' }],
    genders: [{ id: 'woman', label: 'Woman' }],
    romantic_orientations: [{ id: 'bi', label: 'Bi' }],
    quick_starts: [{ id: 'none', label: 'Birth' }],
    birth_eras: [{ id: '2026', label: '2026' }],
    birth_months: [{ id: '1', label: 'Jan' }],
    family_structures: [{ id: 'nuclear', label: 'Nuclear' }],
    multiple_birth_modes: [{ id: 'single', label: 'Single' }],
    birth_registration_modes: [{ id: 'yes', label: 'Registered' }],
    religions: [{ id: 'secular', label: 'Secular' }],
    religiosities: [{ id: 'low', label: 'Low' }],
    social_strata: [{ id: 'prof', label: 'Professional' }],
    traditional_livelihoods: [{ id: 'none', label: 'None' }],
    disabilities: [{ id: 'none', label: 'None' }],
    ethnicities: [{ id: 'anglo', label: 'Anglo' }, { id: 'slavic', label: 'Slavic' }],
  };
  const weekly = {
    week_id: '2026W52',
    title: 'weekly_founder_sprint_2026W52',
    code: 'BS25-VERYLONGCHALLENGECODE1234567890',
    ironman: true,
  };
  const timelines = [
    { id: 'tl1', name: 'Studio · Berlin', head_tick: 24, seed: 123, is_ironman: true },
    { id: 'tl2', name: 'Random · Whole World', head_tick: 12, seed: 456, is_ironman: false },
    { id: 'tl3', name: 'Main', head_tick: 0, seed: 789, is_ironman: false },
  ];
  const packsInfo = {
    active_order: ['core', 'mod-a'],
    sim_pack_hash: 'abcdef1234567890',
    stateless: false,
    packs: [
      { id: 'core', kind: 'pack', version: '3.0', builtin: true },
      { id: 'mod-a', kind: 'mod', version: '1.2', builtin: false },
      { id: 'sc-b', kind: 'scenario', version: '1.0', builtin: false },
      { id: 'loc-c', kind: 'locale', version: '1.0', builtin: false },
    ],
  };

  let studioChanged = 0;
  let resumedId = '';
  let toggledPack = '';
  const handlers = {
    onStudioContextChange: () => { studioChanged++; },
    onResume: (id) => { resumedId = id; },
    onTogglePack: (id) => { toggledPack = id; },
  };

  // Null packsInfo renders skeleton
  renderPackManagerCard(null, handlers);
  assert.ok(docMap.get('launch-packs-list').innerHTML.length > 0);

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const mode of ['random_birth', 'custom_birth', 'scenario']) {
      state.launchMode = mode;
      renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
    }
    // Click region, city, scenario, resume, and pack toggle buttons
    const regBtns = docMap.get('launch-regions-list').querySelectorAll('[data-region-key]');
    assert.equal(regBtns.length, 2); // core_6 filtered out
    const cityBtns = docMap.get('launch-cities-body').querySelectorAll('[data-pick-city]');
    assert.equal(cityBtns.length, 2);
    const scenBtns = docMap.get('launch-scenarios-list').querySelectorAll('[data-pick-scen]');
    assert.equal(scenBtns.length, 2);
    assert.ok(docMap.get('launch-weekly-summary').innerHTML.includes('2026W52'));
  }

  // Trigger actual click handlers bound during renderLaunchModal by using a live-capturing wrapper
  const liveWrap = docMap.get('launch-packs-list');
  const origQSA = liveWrap.querySelectorAll.bind(liveWrap);
  let capturedPackBtns = [];
  liveWrap.querySelectorAll = (sel) => {
    const res = origQSA(sel);
    if (sel === '[data-toggle-pack]') capturedPackBtns = res;
    return res;
  };
  renderPackManagerCard(packsInfo, handlers);
  assert.ok(capturedPackBtns.length >= 2);
  capturedPackBtns[0].click();
  assert.equal(toggledPack, 'mod-a');

  const savedWrap = docMap.get('launch-saved-list');
  const origSavedQSA = savedWrap.querySelectorAll.bind(savedWrap);
  let capturedResumeBtns = [];
  savedWrap.querySelectorAll = (sel) => {
    const res = origSavedQSA(sel);
    if (sel === '[data-resume-tl]') capturedResumeBtns = res;
    return res;
  };
  renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
  capturedResumeBtns[0].click();
  assert.equal(resumedId, 'tl1');
  assert.equal(studioChanged, 0);
});

test('render_power.js covers every command handler across secrets, crime, detention, syndicate, gambling, civic, court, garage & acquisitions in EN/RU', async () => {
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  state.bundle = {
    overview: { age_years: 35 },
    contacts: [{ entity_id: 77, alive: true }],
    markets: [{ entity_id: 88, ticker: 'US500' }],
  };
  state.contentFilter = 'standard';

  // Patch power-content querySelectorAll so we can click EVERY single [data-pow-cmd] button bound by renderPowerPanel!
  const pWrap = docMap.get('power-content');
  const baseQSA = pWrap.querySelectorAll.bind(pWrap);
  let lastCmdBtns = [];
  let lastFilterBtns = [];
  pWrap.querySelectorAll = (sel) => {
    const res = baseQSA(sel);
    if (sel === '[data-pow-cmd]') lastCmdBtns = res;
    if (sel === '[data-acq-filter]') lastFilterBtns = res;
    return res;
  };

  // 0. Null data skeleton + minor age<18 crime lock
  renderPowerPanel('secrets', null, onApply);
  state.bundle.overview.age_years = 14;
  renderPowerPanel('crime', { meta: {}, items: [] }, onApply);
  assert.ok(pWrap.innerHTML.includes('18+'));
  state.bundle.overview.age_years = 35;

  for (const lang of ['en', 'ru']) {
    state.lang = lang;

    // 1. Secrets: empty + populated (own + leverage + covert ops)
    renderPowerPanel('secrets', { meta: { counter_intel_months_left: 6 }, items: [] }, onApply);
    renderPowerPanel('secrets', {
      meta: { own_count: 1, leverage_count: 1, active_ops_count: 2 },
      items: [
        { id: 'sec1', group: 'own', kind: 'affair', severity: 80, band: 'high', exposed: false },
        { id: 'sec2', group: 'leverage', target_name: 'Rival', kind: 'tax_evasion', severity: 75, band: 'high' },
      ],
    }, onApply);
    lastCmdBtns.forEach((b) => b.click());

    // 2. Crime: incarcerated + syndicate + street racing + regulated gambling (both non-syndicate & in-syndicate)
    for (const inSyn of [false, true]) {
      renderPowerPanel('crime', {
        meta: {
          legal_status: inSyn ? 'incarcerated' : 'clean',
          heat: 65,
          syndicate_rank: inSyn ? 'Lieutenant' : 'none',
          convictions: 2,
          incarcerated: true,
          prison_months_left: 14,
          good_behavior: 72,
          routines: [
            { id: 'study', title: 'Library', desc: 'Read', active: true },
            { id: 'gym', title: 'Yard', desc: 'Lift', active: false },
          ],
        },
        items: [{ id: 'off1', label: 'Fraud', tier: 2, success_odds: 65, arrest_risk: 20, available: true }],
      }, onApply, {
        garage: {
          meta: {},
          items: [{ id: 'v1', name: 'Coupe', condition: 90, tuning_tier: 2, can_street_race: true }],
        },
        gambling: {
          meta: { eligible: true, jurisdiction_legal: true, min_gambling_age: 21, compulsion_risk: 25, monthly_sessions: 1, max_monthly_sessions: 6, total_wagered: { formatted: '$500' }, total_won: { formatted: '$400' } },
          items: [{ id: 'poker', label: 'Poker', min_stake_usd: 10000 }],
        },
      });
      lastCmdBtns.forEach((b) => b.click());
    }

    // 3. Civic: citizen view + career drawer + bill stages + budget + post-office + civil court
    state.politicsCareerOpen = true;
    renderPowerPanel('civic', {
      meta: {
        title: 'Senator',
        approval: 64,
        rule_of_law: 82,
        debt_to_gdp: 0.95,
        sovereign_rating: 'AA',
        can_vote: true,
        can_found_party: true,
        is_party_leader: true,
        rung: 3,
        rivals: [{ name: 'Opponent' }],
        parties: [
          { id: 'p1', name: 'Civic Party', seat_share_pct: 55, approval_pct: 60, econ_axis: 0.2, inst_axis: 0.7, is_ruling: true },
          { id: 'p2', name: 'Green Party', seat_share_pct: 25, approval_pct: 45, econ_axis: -0.3, inst_axis: 0.5, in_coalition: true },
          { id: 'p3', name: 'Banned', seat_share_pct: 5, approval_pct: 10, banned: true },
        ],
        active_bill: { policy_label: 'Education', stage: 'floor', stage_label: 'Floor', support_pct: 52, can_amend: true, can_vote_floor: true, can_sign_veto: true, can_override: true },
        national_budget: { can_enact: true },
        post_office: { eligible: true, peak_office_text: 'President', monthly_pension_text: '$15,000', envoy_missions_completed: 2, can_publish_memoir: true, can_establish_foundation: true, can_accept_envoy: true },
      },
      items: [
        { rung: 2, role: 'mayor', title: 'Mayor', salary_text: '$8,000', eligible: true, track_mode: 'election' },
        { rung: 3, role: 'minister', portfolio: 'finance', title: 'Finance Minister', salary_text: '$12,000', eligible: true, track_mode: 'appointment' },
      ],
    }, onApply, {
      civil_legal: { meta: { active_cases: [{ id: 'case1', kind: 'contract_dispute', stage_label: 'Discovery' }] } },
    });
    lastCmdBtns.forEach((b) => b.click());
    // Toggle political career drawer button
    const tog = docMap.get('btn-toggle-politics-career');
    if (tog) tog.click();

    // 4. Items: garage + owned heirlooms + full category catalog + filter clicks
    state.acqFilter = 'all';
    renderPowerPanel('items', {
      meta: {},
      items: [
        { group: 'owned', entity_id: 101, name: 'Watch', category: 'luxury', resale: { formatted: '$5,000' }, is_heirloom: false },
        { group: 'owned', entity_id: 102, name: 'Ring', category: 'jewelry', resale: { formatted: '$2,000' }, is_heirloom: true },
        { group: 'catalog', def_id: 'car1', name: 'Sedan', category: 'vehicles', price: { formatted: '$25,000' }, upkeep: { formatted: '$300' }, available: true },
        { group: 'catalog', def_id: 'pc1', name: 'Workstation', category: 'tech', price: { formatted: '$3,000' }, upkeep: { formatted: '$20' }, owned: true },
        { group: 'catalog', def_id: 'sofa1', name: 'Sofa', category: 'home', price: { formatted: '$1,200' }, upkeep: { formatted: '$0' }, available: false, min_age: 40 },
        { group: 'catalog', def_id: 'bike1', name: 'Bike', category: 'youth', price: { formatted: '$400' }, upkeep: { formatted: '$5' }, available: true },
      ],
    }, onApply, {
      garage: {
        meta: { country_iso3: 'USA', vehicle_count: 1, max_vehicles: 24 },
        items: [{ id: 'v1', item_id: 'commuter_car', name: 'Commuter', kind: 'sedan', condition: 85, tuning_tier: 1, trade_in_credit: { formatted: '$12,000' }, wins: 2, races_entered: 5, can_maintain: true, can_tune: true, can_circuit_race: true }],
      },
    });
    lastCmdBtns.forEach((b) => b.click());
    if (lastFilterBtns.length > 1) lastFilterBtns[1].click();
  }
  await new Promise((r) => setTimeout(r, 0));

  const cmds = new Set(applied.map((a) => a.cmd));
  for (const must of [
    'negotiate_nda', 'counter_intel', 'preemptive_confess', 'hire_pi', 'corporate_espionage',
    'demand_blackmail', 'leak_to_press', 'commit_offense', 'set_prison_routine', 'legal_defense',
    'appeal_wrongful_conviction', 'join_syndicate', 'found_syndicate_crew', 'promote_syndicate_rank',
    'manage_syndicate_racket', 'launder_proceeds', 'expunge_record', 'enter_street_race',
    'gamble_session', 'toggle_gambling_self_exclusion', 'file_civil_lawsuit', 'settle_civil_lawsuit',
    'cast_election_vote', 'contest_primary', 'found_political_party', 'recruit_party_candidate',
    'declare_candidacy', 'apply_civic_appointment', 'negotiate_amendment', 'veto_legislation',
    'set_national_budget', 'lobby_policy', 'publish_political_memoir', 'establish_presidential_foundation',
    'accept_envoy_mission', 'designate_heirloom', 'sell_item', 'buy_item',
    'maintain_vehicle', 'tune_vehicle', 'enter_circuit_race', 'trade_in_vehicle',
  ]) {
    assert.ok(cmds.has(must), `expected render_power.js to dispatch ${must}`);
  }
});

test('render_hud.js and render_panels.js cover dossier, trajectory, regime banner, 5-tab vitals, command palette schema & modals', () => {
  for (const id of [
    'hud-identity', 'hud-date-chip', 'dossier-portrait', 'dossier-name', 'dossier-sub', 'dossier-meta',
    'dossier-chips', 'dossier-moodlets', 'focus-effect-hint', 'cf-nw', 'cf-cash', 'cf-in', 'cf-out',
    'cf-net', 'cf-equity', 'cf-debt', 'badge-timeline', 'svg-chart-wrap', 'cf-delta-badge',
    'markets-mini', 'regime-banner', 'vitals-inspector', 'vitals-modal-body', 'cmd-cat-tabs',
    'btn-cmd-toggle-locked', 'cmd-list', 'cmd-selected-title', 'cmd-selected-desc', 'cmd-selected-badge',
    'cmd-schema-form', 'btn-cmd-apply', 'cmd-preview-box', 'main-menu-resume-preview', 'save-load-list',
    'notif-list', 'notif-badge',
  ]) {
    if (!docMap.has(id)) makeEl('div', id);
  }
  const focusBtns = ['grind_career', 'upskill', 'recover'].map((f) => {
    const b = makeEl('button');
    b.dataset.focus = f;
    return b;
  });
  extraSelectorMap.set('.focus-pill', focusBtns);

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    state.timelineId = 'main';
    state.bundle = {
      timelines: [{ id: 'main', name: lang === 'ru' ? 'Studio · Berlin' : 'Конструктор · Берлин', head_tick: 36, seed: 42 }],
      overview: {
        full_name: 'Ada Test', custom_nickname: 'Ace', age_years: 28, date: 'Mar 2026 (Age 28)',
        city_name: 'Berlin', country_name: 'Germany', country_iso3: 'DEU', life_stage: 'adult',
        career_title: 'Engineer', seasonal_weather_label: 'Crisp Spring', gender_identity: 'woman',
        romantic_orientation: 'bi', social_stratum: 'professional', traditional_livelihood_id: 'craft',
        discovered_gifts: ['analytical'], childhood_dream_track: 'science', childhood_dream_fulfilled: true,
        birth_registered: false, stateless_cohort_id: 'unrecognized', active_war_kind: 'regional',
        moodlets: [{ kind: 'inspired', valence: 1, months_left: 3, label: 'Inspired' }, { kind: 'stressed', valence: -1, months_left: 2 }],
        focus: 'upskill', display_price_basis: 'real_2026', health: 78, stress: 32,
        net_worth_reserve: { formatted: '$85,000', minor: 8500000 },
        cash_local: { formatted: '$12,000', minor: 1200000 },
        monthly_income: { formatted: '$5,000', minor: 500000 },
        monthly_expenses: { formatted: '$3,200', minor: 320000 },
      },
      active_processes: [],
    };
    renderHUDAndDossier(state.bundle.overview, {
      total_equity_value: { formatted: '$50,000' },
      total_debt_reserve: { formatted: '$5,000' },
      wealth_trajectory: [
        { tick: 1, label: 'Jan 2026', value: 10000, health: 80, stress: 20 },
        { tick: 2, label: 'Feb 2026', value: 15000, health: 78, stress: 25 },
      ],
    });
    renderTrajectorySVG();
    state.historyPts = [{ tick: 1, date: 'Jan 2026', nw: 10000, hp: 80, st: 20 }];
    renderTrajectorySVG();
    renderMiniMarkets([]);
    renderMiniMarkets([{ ticker: 'US500', price: { formatted: '$500' }, change_1m_pct: 2.3 }, { sector_id: 'tech', price: { formatted: '$120' }, change_1m_pct: -1.4 }]);

    let jumped = '';
    renderRegimeBanner({ overview: {}, active_processes: [] }, (r) => { jumped = r; });
    renderRegimeBanner({ overview: { in_prison: true }, active_processes: [{ kind: 'prison', title: 'Detention', months_remaining: 6, eta_date: 'Sep 2026', route_tab: 'people:crime' }] }, (r) => { jumped = r; });
    renderRegimeBanner({ overview: { in_conscription: true }, active_processes: [{ kind: 'conscription', months_remaining: 12 }] }, (r) => { jumped = r; });
    assert.equal(jumped, '');

    const vs = {
      bars: [
        { id: 'health', label: { text: 'Health' }, value: 45, max: 100, status: 'caution', contributors: [{ label: { text: 'Sleep' }, delta: 5 }] },
        { id: 'stress', label: { text: 'Stress' }, value: 72, max: 100, status: 'critical', equilibrium: 30, contributors: [{ label: { text: 'Work' }, delta: 15 }] },
        { id: 'bandwidth', label: { text: 'Load' }, value: 85, max: 100, status: 'caution', contributors: [{ label: { text: 'Job' }, delta: 45 }] },
      ],
      actions: [{ cmd: 'see_doctor', label: 'Doctor', urgent: true }],
    };
    renderVitals(vs, () => {}, () => {});
    for (const vt of ['overview', 'health', 'stress', 'load', 'resilience']) {
      state.vitalsTab = vt;
      renderVitalsModal(vs, state.bundle.overview, () => {});
    }

    // Command palette with hub items, categories, schema form (bool/enum/text) & preview
    state.commands = [
      {
        type: 'donate_charity', title: 'Donate', category: 'finance', category_label: 'Finance', available: true,
        fields: [
          { name: 'anonymous', type: 'boolean', default: 'true', required: false },
          { name: 'cause', type: 'string', enum: ['education', 'health'], default: 'education', required: true },
          { name: 'note', type: 'string', default: 'Gift', required: false },
        ],
      },
    ];
    state.actionsHubData = {
      meta: { categories: [{ id: 'finance', title: 'Finance', ready_count: 2, locked_count: 1 }] },
      items: [
        { id: 'a1', cmd_type: 'donate_charity', title: 'Donate', subtitle: 'Give back', category: 'finance', cat_title: 'Finance', available: true, cost_text: '$500' },
        { id: 'a2', intent_id: 'open_job_search', title: 'Job Board', subtitle: 'Browse roles', category: 'finance', cat_title: 'Finance', available: true },
        { id: 'a3', cmd_type: 'buy_yacht', title: 'Buy Yacht', category: 'finance', cat_title: 'Finance', available: false, lock_reason: 'Need $5M' },
      ],
    };
    state.actionsHubShowLocked = true;
    state.actionsHubCategory = 'all';
    state.selectedHubItem = null;
    state.selectedCmd = '';
    renderCommandCatalog('', () => {});
    renderCommandCatalog('donate', () => {});
    renderStructuredPreview({ valid: true, summary: 'Ready', odds: { final_odds: 0.78 }, guaranteed_deltas: [{ label: { text: 'Stress' }, delta: '-5' }, { label: { text: 'Rep' }, delta: '+3' }] });
    renderStructuredPreview({ valid: false, error_text: 'Insufficient cash' });

    renderMainMenu(state.bundle.timelines, state.bundle);
    renderSaveLoadModal(state.bundle.timelines, 'main', { onLoad() {}, onFork() {} });
    renderNotificationsDrawer([{ id: 'n1', kind: 'milestone', title: 'Graduated', text: 'BS CS', read: false, tick: 12 }], 'all');

    // Kinship, timelines, diff, opportunities, scenarios, settings, shortcuts & in-progress popover
    for (const id of [
      'kinship-list', 'timeline-modal-list', 'diff-branch-a', 'diff-branch-b', 'timeline-diff-result',
      'opps-list', 'opps-card', 'new-scenario-select', 'set-theme', 'set-lang', 'set-currency',
      'set-units', 'set-play-speed', 'set-font-scale', 'set-content-filter', 'set-break-reminder',
      'shortcuts-body', 'in-progress-list', 'in-progress-count', 'btn-in-progress',
    ]) {
      if (!docMap.has(id)) makeEl(id.startsWith('set-') || id.startsWith('diff-') || id.endsWith('select') ? 'select' : 'div', id);
    }
    renderKinship([], { noContacts: 'None' }, () => {});
    renderKinship([
      { entity_id: 10, full_name: 'Elena', relation: 'spouse', age_years: 29, affinity: 88, alive: true, typology_fog_tier: 2, typology_axes: [1, -1, 1, 1], typology_archetype_name: 'Builder' },
      { entity_id: 11, full_name: 'Grandpa', relation: 'grandparent', age_years: 84, affinity: 70, alive: false },
    ], { noContacts: 'None' }, () => {});
    const tls = [
      { id: 'main', name: 'Main', head_tick: 36, seed: 42 },
      { id: 'fork1', name: 'Startup Branch', parent_id: 'main', head_tick: 48, seed: 42, is_ironman: true },
      { id: 'life2', name: 'Second Life', head_tick: 12, seed: 99 },
    ];
    renderTimelines(tls, () => {});
    renderTimelineDiff(null);
    renderTimelineDiff({ lca_branch: 'main', lca_tick: 36, metrics: [{ metric: 'net_worth', value_a: 50000, value_b: 85000, delta_ba: 35000 }, { metric: 'stress', value_a: 40, value_b: 25, delta_ba: -15 }] });
    renderOpportunities([], {}, () => {});
    renderOpportunities([{ id: 'o1', kind: 'job_offer', title: { text: 'Lead Eng' }, summary: { text: 'Great role' }, expires_tick: 42, pinned: false }], {}, () => {});
    renderScenarioOptions([{ id: 's1', title: 'Founder', difficulty: 'hard' }, { id: 's2', title: 'Heir', difficulty: 'easy' }]);
    state.languages = ['en', 'ru'];
    state.displayCurrencies = ['local', 'usd', 'eur'];
    renderDynamicSettingsOptions();
    renderShortcutsHelpModal();
    renderActiveProcesses([
      { id: 'p1', kind: 'degree', title: 'BS CS', subtitle: 'USA', months_elapsed: 12, months_total: 48, months_remaining: 36, eta_date: 'Jan 2029', route_tab: 'life:education', cancellable: true, cancel_cmd: 'drop_degree', cancel_payload: {} },
    ], { onNavigate() {}, onCancel() {} });
  }

  assert.ok(docMap.get('cmd-preview-box').innerHTML.includes('Insufficient cash'));
});
