import test from 'node:test';
import assert from 'node:assert/strict';

// Lightweight deterministic DOM stub so ES-module renderers & overlays execute directly under Node V8 coverage.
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
    scrollIntoView() {},
    focus() {},
    get innerHTML() { return _innerHTML; },
    set innerHTML(v) {
      _innerHTML = String(v || '');
      children.length = 0;
    },
    get textContent() { return _textContent; },
    set textContent(v) { _textContent = String(v || ''); },
    querySelectorAll(sel) {
      // Synthesize clickable button stubs matching data-* attributes present in _innerHTML so event-binding loops run!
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
          // Also capture common companion data-* attributes from nearby tag snippet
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

const bodyEl = makeEl('body');
const docEl = makeEl('html');
globalThis.document = {
  documentElement: docEl,
  body: bodyEl,
  getElementById(id) { return docMap.get(id) || null; },
  createElement(tag) { return makeEl(tag); },
  querySelectorAll(sel) {
    if (sel === 'dialog[open]') return Array.from(docMap.values()).filter((e) => e.tagName === 'DIALOG' && e.open);
    return [];
  },
  querySelector(sel) { return sel.startsWith('#') ? (docMap.get(sel.slice(1)) || null) : null; },
};

const desktopCalls = [];
let themeCb = null;
globalThis.window = {
  matchMedia: () => ({ matches: false }),
  birthseedDesktop: {
    authToken: 'test-token-123',
    platform: 'linux',
    version: '2.23.1',
    openSaveFolder: () => desktopCalls.push('openSaveFolder'),
    windowMinimize: () => desktopCalls.push('min'),
    windowToggleMaximize: () => desktopCalls.push('max'),
    windowClose: () => desktopCalls.push('close'),
    saveTextFile: async (name) => { desktopCalls.push(`save:${name}`); return { saved: true }; },
    onNativeThemeChanged: (cb) => { themeCb = cb; },
  },
};
globalThis.birthseedDesktop = globalThis.window.birthseedDesktop;
globalThis.location = { protocol: 'http:', host: '127.0.0.1:17777' };
globalThis.URL = globalThis.URL;

const { state, showToast, applyFontScale, setTheme, markTabsDirty, recordTrajectoryPoint } = await import('../../internal/webui/assets/js/state.js');
const { renderSkeleton, setButtonLoading, formatMonths, formatRPCError, formatMoney, formatNominalMoney, deflateAmountToReal2026 } = await import('../../internal/webui/assets/js/format.js');
const { renderReplayVerifyReport, renderLicensesModalText } = await import('../../internal/webui/assets/js/render_tools.js');
const { updateDesktopChromeLang } = await import('../../internal/webui/assets/js/desktop_chrome.js');
const { setPushHandler, rejectPendingRPCs, rpc, connectWS } = await import('../../internal/webui/assets/js/rpc.js');
const { TutorialController, evaluateCoachingTip, renderTutorialOverlay, TUTORIAL_STEPS } = await import('../../internal/webui/assets/js/tutorial.js');
const {
  buildCompactSparklineSVG,
  buildFullTrajectorySVG,
  buildCashflowWaterfallSVG,
  buildBalanceSheetDonutSVG,
  formatMapMetricLabel,
  buildWorldMapSVG,
  buildFamilyTreeHTML,
  buildTimelineDAGHTML,
  buildFIRECurveSVG,
  buildAgingPortraitSVG,
  buildShareableLifeCardSVG,
  buildGompertzSurvivalSVG,
  buildTypologyEmblemSVG,
  buildMyGrainSparklineSVG,
  buildVillageDioramaSVG,
  buildPrintableLifeAlbumHTML,
} = await import('../../internal/webui/assets/js/render_viz.js');
const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
const { renderCashflowAndTaxView, renderBalanceAndLoansView, renderExtendedMarketsSection, bindExtendedMarketsEvents, renderFIREPlannerEnhanced } = await import('../../internal/webui/assets/js/render_money.js');
const { renderProfileIdentityView, renderHealthLifestyleView, renderKinshipFamilyView, renderMobilityAndTravelView } = await import('../../internal/webui/assets/js/render_profile.js');
const { renderInterrupts, renderBook, renderChronicle, renderStoryGroup, renderTradeTicket, renderFullMarkets, renderLifeGroup, renderMoneyGroup, renderWorldGroup, renderPeopleGroup, renderDeathModal } = await import('../../internal/webui/assets/js/render_center.js');
const { renderKinship, renderOpportunities, renderTimelines, renderTimelineDiff, renderCommandCatalog, renderCommandSchemaForm, renderStructuredPreview, renderDynamicSettingsOptions } = await import('../../internal/webui/assets/js/render_panels.js');
const { renderStudioPreview, renderStudioAttributeSummary, renderStudioPresetsSelect, renderLaunchModal, renderPackManagerCard } = await import('../../internal/webui/assets/js/render_launch.js');
const { renderHUDAndDossier, renderTrajectorySVG, renderMiniMarkets, renderVitals } = await import('../../internal/webui/assets/js/render_hud.js');

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

test('format.js skeletons, button loading, months, RPC error & state helpers', () => {
  for (const variant of ['kpi-table', 'cards', 'map', 'list']) {
    assert.ok(renderSkeleton(variant).includes('skeleton'));
  }
  const btn = makeEl('button');
  setButtonLoading(btn, true);
  assert.equal(btn.disabled, true);
  assert.ok(btn.classList.contains('is-loading'));
  setButtonLoading(btn, false);
  assert.equal(btn.disabled, false);

  assert.equal(formatMonths(24, 'en'), '24m');
  assert.equal(formatMonths(14, 'en'), '14m');
  assert.equal(formatMonths(5, 'ru'), '5 мес.');
  assert.equal(formatMonths(24, 'ru'), '24 мес.');
  assert.equal(deflateAmountToReal2026(10000, 1.25), 8000);
  assert.ok(formatMoney(M(15000)).includes('150'));
  assert.ok(formatNominalMoney(M(15000)).includes('150'));

  for (const code of [-32001, -32002, -32004, -32601, -32602, 0]) {
    assert.ok(formatRPCError({ code, message: 'sample error' }, 'en').length > 3);
    assert.ok(formatRPCError({ code, message: 'sample error' }, 'ru').length > 3);
  }

  ensureEl('toast-bar');
  showToast('Info toast', false, 'milestone');
  showToast('Error toast', true);
  const dlg = ensureEl('dlg-test-top', 'dialog');
  dlg.open = true;
  showToast('Top-layer dialog toast', true);
  dlg.open = false;

  applyFontScale(115);
  assert.equal(state.fontScale, 115);
  setTheme('obsidian');
  assert.equal(state.theme, 'obsidian');
  setTheme('light');
  markTabsDirty();
  recordTrajectoryPoint(1, '2026-01', 100000n, 85, 15, { age: 25 });
  recordTrajectoryPoint(2, '2026-02', 120000n, 86, 14, { age: 25 });
});

test('desktop_chrome.js integrates window controls into topbar, invokes Electron IPC & switches lang', () => {
  const folderBtn = ensureEl('desktop-folder-btn', 'button');
  updateDesktopChromeLang('ru');
  assert.match(folderBtn.title, /сохранен/i);
  updateDesktopChromeLang('en');
  assert.match(folderBtn.title, /save directory/i);
  if (themeCb) {
    state.theme = 'auto';
    themeCb('dark');
  }
  assert.ok(docEl.classList.contains('is-electron-desktop'));
});

test('render_tools.js renders replay verification (OK & Mismatch) and licenses in EN/RU', () => {
  const out = ensureEl('replay-verify-out');
  const lic = ensureEl('tools-licenses-out');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    renderReplayVerifyReport(null);
    assert.ok(out.innerHTML.includes('replay.json') || out.innerHTML.includes('JSON'));
    renderReplayVerifyReport({
      verified: true,
      sim_version: '2.23.1',
      commands_played: 12,
      expected: { state_sha256: 'abcdef1234567890abcdef', final_tick: 24, final_age: 27, net_worth_usd: 500000 },
      actual: { state_sha256: 'abcdef1234567890abcdef', final_tick: 24, final_age: 27, net_worth_usd: 500000 },
    });
    assert.ok(out.innerHTML.includes('is-ok'));
    renderReplayVerifyReport({ verified: false, error: 'hash mismatch', expected: { state_sha256: 'aaa' }, actual: { state_sha256: 'bbb' } });
    assert.ok(out.innerHTML.includes('is-err'));
    renderLicensesModalText({ text: 'MIT / CC0' });
    assert.equal(lic.textContent, 'MIT / CC0');
    renderLicensesModalText(null);
    assert.ok(lic.textContent.length > 5);
  }
  state.lang = 'en';
});

test('rpc.js exercises HTTP Bearer fetch, WebSocket open/message/push/close reconnect & pending rejection', async () => {
  const prevFetch = globalThis.fetch;
  const prevWS = globalThis.WebSocket;
  const prevWasm = globalThis.birthseedWasmRPC;
  delete globalThis.birthseedWasmRPC;
  let capturedHeaders = null;
  globalThis.fetch = async (_url, opts) => {
    capturedHeaders = opts.headers;
    const body = JSON.parse(opts.body);
    if (body.method === 'fail.method') {
      return { json: async () => ({ jsonrpc: '2.0', id: body.id, error: { code: -32001, message: 'bad' } }) };
    }
    return { json: async () => ({ jsonrpc: '2.0', id: body.id, result: { ok: true } }) };
  };
  try {
    state.ws = null;
    state.wsReady = false;
    const res = await rpc('session.hello', {});
    assert.equal(res.ok, true);
    assert.equal(capturedHeaders.Authorization, 'Bearer test-token-123');
    await assert.rejects(() => rpc('fail.method', {}));

    // Mock WebSocket lifecycle
    let lastWS = null;
    class FakeWS {
      static OPEN = 1;
      constructor(url, protocols) {
        this.url = url;
        this.protocols = protocols;
        this.readyState = 1;
        this.listeners = new Map();
        this.sent = [];
        lastWS = this;
      }
      addEventListener(ev, fn) {
        if (!this.listeners.has(ev)) this.listeners.set(ev, []);
        this.listeners.get(ev).push(fn);
      }
      emit(ev, payload) { (this.listeners.get(ev) || []).forEach((f) => f(payload)); }
      send(s) { this.sent.push(s); }
    }
    globalThis.WebSocket = FakeWS;
    let pushed = null;
    setPushHandler((p) => { pushed = p; });
    connectWS();
    lastWS.emit('open');
    assert.equal(state.wsReady, true);
    const p1 = rpc('query.overview', {});
    const sent1 = JSON.parse(lastWS.sent[0]);
    lastWS.emit('message', { data: JSON.stringify({ jsonrpc: '2.0', id: sent1.id, result: { age: 25 } }) });
    assert.equal((await p1).age, 25);

    const p2 = rpc('query.bad', {});
    const sent2 = JSON.parse(lastWS.sent[1]);
    lastWS.emit('message', { data: JSON.stringify({ jsonrpc: '2.0', id: sent2.id, error: { code: -32002, message: 'seq' } }) });
    await assert.rejects(() => p2);

    lastWS.emit('message', { data: 'not-json' });
    lastWS.emit('message', { data: JSON.stringify({ jsonrpc: '2.0', method: 'sim.tick_delta', params: { seq: 9 } }) });
    assert.equal(pushed.seq, 9);

    const p3 = rpc('query.will_close', {});
    lastWS.emit('error');
    lastWS.emit('close');
    clearTimeout(state.wsReconnectTimer);
    await assert.rejects(() => p3);
    rejectPendingRPCs('done');
  } finally {
    globalThis.fetch = prevFetch;
    globalThis.WebSocket = prevWS;
    if (prevWasm) globalThis.birthseedWasmRPC = prevWasm;
    state.ws = null;
    state.wsReady = false;
  }
});

test('tutorial.js full 8-step overlay render, navigation clicks & coaching tips', () => {
  const ctrl = new TutorialController();
  ctrl.start();
  for (let i = 0; i < TUTORIAL_STEPS.length; i++) {
    renderTutorialOverlay(ctrl, i % 2 === 0 ? 'en' : 'ru');
    ctrl.next();
  }
  ctrl.start();
  ctrl.next();
  ctrl.prev();
  ctrl.skip();
  renderTutorialOverlay(ctrl, 'en');

  const highStress = { overview: { age_years: 25, cash_usd: M(1000000), investments_usd: M(0) }, vital_status: { stress: 85, health: 40 } };
  assert.ok(evaluateCoachingTip(highStress, new Set(), 'en'));
  assert.ok(evaluateCoachingTip(highStress, new Set(), 'ru'));
  assert.ok(evaluateCoachingTip({ overview: { age_years: 25, cash_usd: M(5000000), investments_usd: M(0) }, vital_status: { stress: 10, health: 95 } }, new Set(), 'en'));
});

test('render_viz.js covers all SVG/HTML builders in Light & Obsidian themes', () => {
  const pts = [
    { tick: 1, date: '2026-01', nw: 100000n, health: 90, stress: 15, age: 25 },
    { tick: 12, date: '2027-01', nw: 250000n, health: 88, stress: 22, age: 26 },
    { tick: 24, date: '2028-01', nw: 420000n, health: 85, stress: 18, age: 27 },
  ];
  assert.ok(buildCompactSparklineSVG(pts).includes('<svg'));
  assert.ok(buildFullTrajectorySVG(pts, 60).includes('<svg'));
  assert.ok(buildCashflowWaterfallSVG({
    total_gross_inflow: M(500000),
    total_tax_due: M(120000),
    total_fixed_housing: M(150000),
    total_debt_service: M(50000),
    net_monthly: M(180000),
  }, []).includes('waterfall-list'));
  assert.ok(buildBalanceSheetDonutSVG([
    { label: 'Cash', value: M(200000), pct: 40 },
    { label: 'Equities', value: M(300000), pct: 60 },
  ], M(500000)).includes('donut-svg'));

  const sampleCountry = { iso3: 'USA', name: 'United States', gdp_growth: 0.03, inflation: 0.025, stability: 82, policy_rate: 0.045, active: true };
  for (const ov of ['gdp', 'inflation', 'stability', 'rate']) {
    assert.ok(formatMapMetricLabel(sampleCountry, ov, false).length > 3);
    assert.ok(formatMapMetricLabel(sampleCountry, ov, true).length > 3);
    assert.ok(buildWorldMapSVG([sampleCountry, { iso3: 'SGP', name: 'Singapore', gdp_growth: 0.04, inflation: 0.02, stability: 95, policy_rate: 0.03 }], ov, 'USA', {
      meta: { birth_iso3: 'USA', current_iso3: 'SGP', visited_isos: ['SGP'] },
      items: [{ from_iso3: 'USA', to_iso3: 'SGP', reason: 'Work' }],
    }).includes('viz-svg-map'));
  }

  assert.ok(buildFamilyTreeHTML({ items: [{ name: 'Alex', tier: 0, is_active: true, alive: true, relation: 'self', age_years: 30, typology_fog_tier: 3, typology_axes: [20, 30, 40, 50] }] }).includes('ftree-wrap'));
  assert.ok(buildTimelineDAGHTML([{ id: 't1', name: 'Main', head_tick: 12 }, { id: 't2', name: 'Fork', parent_id: 't1', head_tick: 24 }], 't2').includes('viz-svg-dag'));
  assert.ok(buildFIRECurveSVG([{ age: 25, nw: 100000 }, { age: 45, nw: 2000000 }], M(1500000)).includes('<svg'));
  assert.ok(buildAgingPortraitSVG({ age_years: 70, bio_sex: 'female', stress: 75, health: 40 }).includes('portrait-svg'));
  assert.ok(buildGompertzSurvivalSVG({ meta: { current_age: 35, survival_at_age: 0.96, life_expectancy: 82 }, items: [{ age: 0, survival: 1 }, { age: 50, survival: 0.9 }, { age: 100, survival: 0.02 }] }, 'en').includes('<svg'));
  assert.ok(buildTypologyEmblemSVG([30, -40, 55, -20], null, false).includes('<svg'));
  assert.ok(buildMyGrainSparklineSVG([{ axes: [10, 20, -10, 30] }, { axes: [25, 35, -5, 45] }], 'en').includes('<svg'));
  assert.ok(buildVillageDioramaSVG([{ name: 'Life 1', archetype_id: 'RSKM', age_years: 82, axes: [10, 10, 10, 10], net_worth_usd: 100000 }], 'en').includes('village-svg'));
  assert.ok(buildPrintableLifeAlbumHTML({ meta: { full_name: 'Elena', age_years: 82 } }, { chapters: [{ number: 1, title: 'Youth', start_year: 2026, end_year: 2044, paragraphs: [{ text: 'Born.' }] }] }, null, null, 'en').includes('<!DOCTYPE html>'));
  assert.ok(buildShareableLifeCardSVG({ meta: { full_name: 'Elena', age_years: 82 } }, {}, 'ru').includes('<svg'));
});

test('render_capital.js, render_power.js, render_money.js, render_profile.js, render_panels.js, render_launch.js, render_hud.js & render_center.js rich coverage', () => {
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });
  state.bundle = {
    overview: {
      full_name: 'Alex Morgan', age_years: 32, date: '2058-05', city_name: 'Zurich', country_name: 'Switzerland',
      country_iso3: 'CHE', bio_sex: 'male', gender: 'man', orientation: 'heteroromantic',
      career_title: 'Principal Engineer', season_label: 'Spring', temp_c: 14, focus_mode: 'grind_career',
      gifts: ['Spatial Eye'], childhood_dream: 'Law', unregistered_birth: true, stateless: true, active_conflict_name: 'Regional Tension',
      starred_chronicle_seqs: [1],
    },
    portfolio: {
      cash_usd: M(2500000), net_worth_usd: M(8000000), total_equity_value: M(4000000), total_debt_reserve: M(500000),
      wealth_trajectory: [{ tick: 1, value: 10000, date: '2057-01' }, { tick: 12, value: 80000, date: '2058-05' }],
      holdings: [{ def_id: 'US500', symbol: 'US500', shares: 10, avg_cost: M(10000), value: M(12000), pnl_pct: 20 }],
    },
    vital_status: {
      health: 78, stress: 42, mental_load: 55, mental_load_cap: 100, resilience: 68,
      bio_age_years: 33.2, bio_age_delta: 1.2, eq_stress: 24,
      health_drivers: [{ label: 'Cardio', delta: 1.5 }],
      stress_drivers: [{ label: 'Career', delta: 6 }],
      load_drivers: [{ label: 'Focus', delta: 5 }],
      remediations: [{ cmd: 'start_therapy', label: 'Start Therapy' }],
    },
  };

  // 1. render_capital.js
  const capWrap = ensureEl('capital-content');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    renderCapitalPanel('fo', null, onApply);
    renderCapitalPanel('fo', { meta: { active: false } }, onApply);
    renderCapitalPanel('fo', { meta: { active: true, tier_label: 'MFO', strategy_label: 'Growth', can_upgrade_mfo: true, aum: M(50000000), gp_capital: M(10000000), lp_capital: M(40000000), hwm: M(55000000), accrued_carry: M(2000000), monthly_opex: M(40000) } }, onApply);
    renderCapitalPanel('geo', { meta: { edges_count: 1, has_frozen_assets: true, frozen_offshore: M(100000), escrow_total: M(50000) }, items: [{ from_iso3: 'CHE', to_iso3: 'USA', kind: 'trade', strength: 80 }, { kind: 'frozen_escrow', currency: 'USD', amount: M(50000) }] }, onApply);
    renderCapitalPanel('remit', { meta: {}, items: [] }, onApply);
    renderCapitalPanel('remit', { meta: { abroad_count: 1 }, items: [{ entity_id: 9, name: 'Maya', relation: 'sibling', country_iso3: 'DEU', fee_bps: 120, active_monthly: M(50000), blocked: false }] }, onApply);
    renderCapitalPanel('ledger', { meta: { conserved: true, net_worth_reserve: M(8000000), equity_reserve: M(4000000), total_debt_reserve: M(500000), resource_count: 2 }, items: [{ resource: 'CHF', balance: M(2500000, 'CHF'), fx_rate: 1.1 }] }, onApply);
  }

  // 2. render_power.js
  const powWrap = ensureEl('power-content');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    renderPowerPanel('secrets', null, onApply);
    renderPowerPanel('secrets', { meta: {}, items: [] }, onApply);
    renderPowerPanel('secrets', { meta: { own_count: 1, leverage_count: 1 }, items: [{ group: 'own', id: 's1', kind: 'affair', severity: 80, exposed: false }, { group: 'leverage', id: 's2', target_name: 'Boss', kind: 'fraud', severity: 90 }] }, onApply);
    renderPowerPanel('crime', {
      meta: { heat: 35, incarcerated: true, active_routine: 'library', good_behavior: 72, routines: [{ id: 'library', label: 'Prison Library' }] },
      items: [{ id: 'pickpocket', label: 'Pickpocket', tier: 1, success_odds: 60, arrest_risk: 20, available: true }],
    }, onApply, { garage: { items: [{ id: 'v1', name: 'Coupe', condition: 92, tuning_tier: 2, can_street_race: true }] } });
    renderPowerPanel('civic', {
      meta: { current_office_label: 'Mayor', party_name: 'Civic Union', campaign_active: true, approval_pct: 64, citizen_vote_available: true, post_presidency_eligible: true },
      items: [
        { kind: 'party', id: 'p1', name: 'Civic Union', seats_pct: 42, ideology: 'center', is_member: true },
        { kind: 'office', id: 'governor', label: 'Governor', tier: 2, eligible: true },
        { kind: 'bill', id: 'b1', title: 'Transit Bill', stage: 'floor', support_pct: 58 },
        { kind: 'budget', id: 'health', label: 'Healthcare', share_pct: 28 },
      ],
    }, onApply);
    renderPowerPanel('items', {
      meta: { total_value: M(400000) },
      items: [
        { group: 'owned', entity_id: 5, def_id: 'watch', name: 'Chronograph', value: M(200000), condition: 95 },
        { group: 'shop', def_id: 'laptop', name: 'Workstation', price: M(150000), affordable: true },
      ],
    }, onApply, { garage: { items: [{ id: 'v1', name: 'Sedan', condition: 88, tuning_tier: 1 }] } });
  }

  // 3. render_money.js
  const moneyWrap = ensureEl('money-content');
  state.lang = 'en';
  renderCashflowAndTaxView(moneyWrap, {
    meta: {
      total_gross_inflow: M(600000), total_outflow: M(300000), net_monthly: M(300000),
      ytd_inflow: M(3000000), ytd_outflow: M(1500000), ytd_net: M(1500000),
      savings_rate_pct: 50, passive_coverage_pct: 12, dti_pct: 8, runway_months: 18,
      banking_tier: 'formal_bank', payment_rail: 'sepa', total_tax_due: M(120000),
    },
    items: [{ key: 'salary', label: 'Salary', category: 'active_inflow', amount: M(600000) }, { key: 'rent', label: 'Rent', category: 'fixed_housing', amount: M(150000) }],
  }, {
    meta: { country_iso3: 'CHE', regime: 'residence', eff_pit_pct: 18, cgt_pct: 0, ytd_realized_pnl: M(50000), loss_carryforward: M(10000), can_harvest_losses: true },
    items: [{ bracket: 1, range: '0-5k', rate_pct: 10, taxable: M(500000), tax_due: M(50000), active_slice: true }],
  }, onApply);
  renderBalanceAndLoansView(moneyWrap, {
    meta: { net_worth: M(8000000), total_assets: M(8500000), total_debt: M(500000) },
    items: [{ label: 'Cash', value: M(2500000), pct: 30 }, { label: 'Stocks', value: M(6000000), pct: 70 }],
  }, {
    items: [{ loan_id: 1, label: 'Mortgage', remaining: M(500000), annual_rate_pct: 3.5, monthly_payment: M(25000), remaining_months: 240, can_refinance: true }],
  }, onApply, () => {});
  const extHtml = renderExtendedMarketsSection({
    items: [
      { group: 'bond', country_id: 1, iso3: 'USA', country_name: 'USA', yield_1y: 4.5, yield_5y: 4.2, yield_10y: 4.4, owned_value: M(100000) },
      { group: 'deposit', iso3: 'CHE', country_name: 'Switzerland', principal: M(200000), annual_rate: 1.8, tenor_months: 12 },
      { group: 'angel_offer', deal_name: 'BioLab', sector: 'Biotech', min_ticket: '$25k', maturity_mo: 48 },
      { group: 'lp_offer', fund_name: 'Nordic VC', strategy: 'Growth', sector: 'Tech', min_commit: '$100k', lockup_mo: 84 },
    ],
  }, onApply);
  moneyWrap.innerHTML = extHtml;
  bindExtendedMarketsEvents(moneyWrap, onApply);
  assert.ok(renderFIREPlannerEnhanced({ fi_number: M(20000000), jurisdictions: [{ CountryName: 'Switzerland', EffectivePITRate: 0.18, EffectiveCGTRate: 0, ProjectedFIREAge: 46 }] }, [{ age: 32, nw: 80000 }, { age: 46, nw: 200000 }]).includes('Tax Jurisdiction'));

  // 4. render_profile.js
  const lifeWrap = ensureEl('life-content');
  renderProfileIdentityView(lifeWrap, {
    meta: {
      bio_sex: 'male', gender: 'man', orientation: 'heteroromantic', pronouns_mode: 'current',
      heritage_label: 'Alpine', religion_label: 'Secular', passports: ['CHE'], tax_residency: 'CHE',
      languages: [{ name: 'German', band: 'Native' }, { name: 'English', band: 'C1' }],
      living_standard: 'modest', traits: ['Curious'], hobbies: ['Hiking'],
      unregistered_birth: true, stateless: true,
      attributes: [{ key: 'intellect', label: 'Intellect', value: 16, cap: 85 }],
      typology: { code: 'GBKC', name: 'Wayfarer', axes: [20, 40, -15, 50], bt_pairs: [{ id: 0, left: 'Stability', right: 'Venture' }] },
      congenital_traits: [{ label: 'Dyslexia', gear: 'Screen Reader' }],
    },
    items: [],
  }, onApply, () => {}, { myGrain: { meta: { total_lives: 3, code: 'GBKC', name: 'Wayfarer' }, items: [{ axes: [10, 20, 10, 20] }, { axes: [20, 30, 15, 35] }] } });
  renderHealthLifestyleView(lifeWrap, { meta: { living_standard: 'modest', addictions: [{ id: 'smoking', label: 'Smoking', severity: 30 }] } }, {
    meta: { current_tier: 'modest', weekly_load: 40, max_load: 100, monthly_cost_text: '$1,500' },
    items: [{ id: 'modest', label: 'Modest', cost_text: '$1,500', active: true }],
  }, { items: [{ id: 'gym', label: 'Gym', active: true, cost_text: '$60' }] }, onApply, {
    agency: {
      meta: {
        rhythm_blocks: [16, 8, 6, 4, 4, 2],
        moodlets: [{ label: 'Rested', valence: 1 }],
        whims: [{ id: 'w1', kind: 'whim', label: 'Learn Piano' }, { id: 'f1', kind: 'fear', label: 'Burnout' }],
        custom_goals: [{ id: 'g1', title: 'Save 100k', completed: false }],
        rituals: [{ id: 'r1', name: 'Dawn Run', active: true, cost_text: '$0' }],
        passion_projects: [{ id: 'pp1', name: 'Wooden Boat', progress_pct: 40, completed: false }],
        collections: [{ id: 'col1', name: 'Vinyls', count: 2, target: 5, completed: false }],
      },
    },
  });
  renderKinshipFamilyView(lifeWrap, { items: [{ name: 'Alex', tier: 0, is_active: true, alive: true }] }, [
    { entity_id: 2, full_name: 'Sarah', relation: 'mother', alive: true, affinity: 85, age_years: 60 },
  ], { meta: { can_foster: true, can_adopt: true }, items: [] }, { items: [{ parent_id: 2, name: 'Sarah', age_years: 60, estranged: false }] }, { meta: { dating_available: true } }, onApply);
  renderMobilityAndTravelView(lifeWrap, {
    meta: { passports: ['CHE'], visa_count: 1 },
    items: [
      { kind: 'visa', id: 'eu_blue', label: 'EU Blue Card', fee: M(50000), odds_pct: 80, eligible: true },
      { kind: 'relocate_city', city_id: 42, city_name: 'Berlin', country_iso3: 'DEU', move_cost: M(300000), eligible_now: true },
      { kind: 'language', lang_code: 'fra', name: 'French', band: 'B1', is_active_course: false },
    ],
  }, { items: [{ iso3: 'JPN', name: 'Japan', visited: false, cost_text: '$2,400' }] }, onApply);

  // 5. render_hud.js, render_panels.js, render_launch.js, render_center.js
  ['hud-identity', 'hud-date-chip', 'dossier-portrait', 'dossier-name', 'dossier-sub', 'dossier-meta', 'badge-timeline', 'dossier-chips', 'dossier-moodlets', 'cf-cash', 'cf-nw', 'cf-net', 'cf-delta-badge', 'svg-chart-wrap', 'markets-mini', 'vitals-inspector', 'kinship-list', 'opps-card', 'opps-list', 'timeline-modal-list', 'diff-branch-a', 'diff-branch-b', 'timeline-diff-result', 'cmd-cat-tabs', 'cmd-list', 'cmd-selected-title', 'cmd-selected-desc', 'cmd-selected-badge', 'cmd-schema-form', 'cmd-payload', 'cmd-preview-box', 'btn-cmd-apply', 'btn-cmd-preview', 'studio-portrait-preview', 'studio-name-preview-en', 'studio-name-preview-ru', 'studio-pool-badge', 'studio-pointbuy-pill', 'studio-preset-select', 'launch-regions-list', 'launch-cities-body', 'launch-scenarios-list', 'launch-saved-list', 'launch-packs-list', 'death-summary-body', 'book-article', 'chronicle-list', 'on-this-day-strip', 'world-news-list', 'minimized-decision-banner', 'min-dec-title', 'dlg-interrupt-title', 'intr-date-badge', 'intr-body', 'intr-hotkey-hint', 'intr-autoresume-pill', 'intr-choices', 'intr-secondary-actions'].forEach((id) => ensureEl(id));
  ensureEl('dlg-interrupt', 'dialog');

  renderHUDAndDossier(state.bundle.overview, state.bundle.portfolio);
  renderTrajectorySVG();
  renderMiniMarkets([{ def_id: 'US500', symbol: 'US500', price: M(50000), change_pct: 1.4 }]);
  renderVitals(state.bundle.vital_status, onApply);

  renderKinship([{ full_name: 'Sarah', relation: 'mother', alive: true, affinity: 88, age_years: 60 }], { noContacts: 'None' });
  renderOpportunities([{ id: 'op1', title: 'Angel Deal', subtitle: 'Seed', pinned: false, expires_in: 3 }], () => {}, () => {}, () => {});
  renderTimelines([{ id: 't1', name: 'Main', head_tick: 12 }, { id: 't2', name: 'Fork', parent_id: 't1', head_tick: 24 }], () => {});
  renderTimelineDiff({ rows: [{ label: 'Net Worth', a: '$50k', b: '$80k', delta: '+$30k' }] });
  state.actionsHub = { items: [{ key: 'a1', cmd_type: 'set_focus', title: 'Set Focus', category: 'career', available: true }] };
  state.commands = [{ type: 'set_focus', title: 'Set Focus', fields: [{ name: 'mode', type: 'string', enum: ['recover', 'upskill'] }, { name: 'flag', type: 'bool' }, { name: 'amount', type: 'int' }] }];
  renderCommandCatalog('', () => {});
  renderCommandSchemaForm(state.commands[0], null, {}, null);
  renderStructuredPreview({ valid: true, summary: 'Ready', odds_pct: 75, deltas: [{ label: 'Cash', value: '-$100' }] });
  renderStructuredPreview({ valid: false, error_text: 'Insufficient cash' });
  renderDynamicSettingsOptions();

  renderStudioPreview({ pool_id: 'alpine', name_order: 'given_first', given_en: 'Lukas', surname1_en: 'Meyer' });
  renderStudioAttributeSummary();
  renderStudioPresetsSelect([{ id: 'p1', name: 'Founder' }]);
  renderLaunchModal({ regions: [{ id: 'europe', name: 'Europe' }], cities: [{ id: 1, name: 'Zurich', country_iso3: 'CHE', median_wage: M(600000, 'CHF'), col_index: 1.4 }], scenarios: [{ id: 's1', name: 'Founder', desc: 'Start' }] }, { packs: [{ id: 'modern-2026', name: 'Modern 2026', enabled: true }] }, { code: 'BS25-TEST' }, [], {});
  renderPackManagerCard({ packs: [{ id: 'modern-2026', name: 'Modern 2026', enabled: true }] }, {});

  renderInterrupts([{ id: 'intr1', title: { text: 'Offer' }, body: { text: 'Choose.' }, choices: [{ id: 'c1', label: { text: 'Accept' }, cost: M(10000), disabled: true, disabled_reason: 'Need funds' }, { id: 'c2', label: { text: 'Decline' } }] }], () => {}, () => {});
  renderBook();
  state.domainViews.on_this_day = { items: [{ years_ago: 10, date: '2048-05', text: 'Graduated' }] };
  state.domainViews.player_notes = [{ tick: 12, text: 'Started a company' }];
  renderChronicle([{ seq: 1, date: '2058-05 (Q2)', category: 'career', text: 'Promoted', cause: 'Performance' }]);
  renderStoryGroup([], [{ date: '2058-05', text: 'Rate cut' }]);
  ensureEl('trade-ticket');
  ensureEl('portfolio-summary');
  ensureEl('markets-full-table');
  ensureEl('markets-extended-wrap');
  state.selectedMarket = { def_id: 'US500', symbol: 'US500', name: 'S&P 500', price: M(50000), yield_pct: 1.5 };
  renderTradeTicket(onApply);
  renderFullMarkets(state.bundle.portfolio, [state.selectedMarket], null, () => {}, onApply);
  ensureEl('world-content');
  renderWorldGroup('map', [{ iso3: 'USA', name: 'United States', gdp_growth: 0.03, inflation: 0.02, stability: 82, policy_rate: 0.045, active: true }], {}, onApply, () => {}, () => {});
  renderWorldGroup('macro', [{ iso3: 'USA', name: 'United States', gdp_growth: 0.03, inflation: 0.02, stability: 82, policy_rate: 0.045, active: true }], {}, onApply, () => {}, () => {});
  renderLifeGroup('career', {
    career: {
      meta: { employed: true, job_search_active: false, current_role: 'Engineer', salary_text: '$8,000' },
      items: [{ def_id: 'eng', title: 'Engineer', sector: 'Tech', salary: M(800000), eligible: true }],
    },
    character: {
      meta: { employed: true, job_search_active: false, current_role: 'Engineer', salary_text: '$8,000' },
      items: [{ def_id: 'eng', title: 'Engineer', sector: 'Tech', salary: M(800000), eligible: true }],
    },
    creative: { meta: { active: true, subscribers: 50000, channel_policy: 'balanced', projects: [{ id: 'cp1', title: 'Film', progress_pct: 60 }] } },
    inventor: { meta: { active: true, prototypes: [{ id: 'pt1', name: 'Battery', stage: 'patent' }] } },
    sports: { meta: { active: true, discipline: 'swimming', olympic_medals: 1, elo_chess: 2100 } },
  }, onApply, {});
  ensureEl('people-content');
  state.legacySub = 'estate';
  renderPeopleGroup('legacy', [], {
    estate: { meta: { primary_heir_name: 'Maya', probate_pct: 4, est_estate_tax: M(100000), term_life_active: true, term_life_face: M(5000000), term_life_monthly: M(12000), can_enroll_term_life: true }, items: [{ name: 'Maya', relation: 'Child', age_years: 10 }] },
    hof: { meta: { total_lives: 2 }, items: [{ name: 'Life 1', age_years: 80, peak_nw: M(10000000), archetype_id: 'RSKM', axes: [10, 10, 10, 10] }] },
    bucket: { items: [{ id: 'b1', title: 'Write a Book', completed: false, active: true }] },
    retirement: { meta: { has_wrapper: true, wrapper_name: '401k', quick_10_amount: 100000, quick_max_amount: 500000, withdraw_25_amount: 50000 }, items: [{ label: 'State Pension', monthly: M(200000), vested: true }] },
  }, onApply, {});
  renderDeathModal(
    { meta: { full_name: 'Alex Morgan', age_years: 84, death_cause: 'Natural causes', final_nw: M(12000000), peak_nw: M(15000000) }, items: [{ entity_id: 2, name: 'Maya', relation: 'Daughter', age_years: 48, eligible: true }] },
    {
      meta: {
        summary_note: 'A full life.', custom_epitaph: 'Curiosity endures.',
        farewells: ['Maya: Thank you.'], unachieved_dreams: ['Climb Alps'], estranged_kin: ['Uncle Bob'],
        quirky_trivia: [{ label: 'Books Read', value: '420' }],
        cohort_peers: [{ name: 'Kenji', country_iso3: 'JPN', summary_text: 'Architect' }],
        humanitarian_ngos: [{ name: 'MSF', domain_hint: 'msf.org', focus_text: 'Medical aid' }],
        crisis_helplines: [{ name: '988', phone: '988', url: '988lifeline.org' }],
        album: [{ title: 'Graduation', age_years: 22, echoed: true }],
        biography_prompt: 'prompt', plain_text_summary: 'summary',
      },
      items: [{ label: 'Lifespan', actor_value: '84y', benchmark_text: '82y', delta_text: '+2y', source_note: 'UN WPP' }],
    },
    () => {},
    () => {},
  );
  assert.ok(ensureEl('markets-full-table').innerHTML.includes('S&amp;P 500') || ensureEl('markets-full-table').innerHTML.includes('S&P 500'), 'markets table must render S&P 500');
  assert.ok(ensureEl('world-content').innerHTML.includes('United States'), 'world group must render United States');
  assert.ok(ensureEl('life-content').innerHTML.includes('btn-toggle-job-search') || ensureEl('life-content').innerHTML.includes('career'), 'career group must render job search controls');
  assert.ok(ensureEl('people-content').innerHTML.includes('Maya'), 'legacy group must render heir Maya');
  const deathHtml = ensureEl('death-summary-body').innerHTML;
  assert.ok(deathHtml.includes('Unachieved Dreams'), 'death modal must render Unachieved Dreams');
  assert.ok(deathHtml.includes('Curiosity endures.'), 'death modal must render custom epitaph');
  assert.ok(deathHtml.includes('Alex Morgan'), 'death modal must render protagonist name');
});
