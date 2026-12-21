/* Simulation orchestration, coalesced refresh, lazy tab loading, and RPC actions */

import { state, UI_COPY, $, showToast, setTheme, markTabsDirty, recordTrajectoryPoint } from './state.js';
import { safeBigInt, uuidKey, classifyTickDeltaPush } from './format.js';
import { rpc } from './rpc.js';
import { renderHUDAndDossier, renderTrajectorySVG, renderMiniMarkets, renderVitals } from './render_hud.js';
import {
  renderInterrupts,
  renderBook,
  renderChronicle,
  renderFullMarkets,
  renderWorld,
  renderLifePanel,
  renderPlannersPanel,
  renderLegacyPanel,
  renderDeathModal,
} from './render_center.js';
import {
  renderKinship,
  renderTimelines,
  renderTimelineDiff,
  renderOpportunities,
  renderScenarioOptions,
  renderDynamicSettingsOptions,
  renderCommandCatalog,
} from './render_panels.js';
import { renderCapitalPanel } from './render_capital.js';
import { renderPowerPanel } from './render_power.js';
import { renderLaunchModal, renderPackManagerCard } from './render_launch.js';
import { renderReplayVerifyReport, renderLicensesModalText } from './render_tools.js';

export function stopAutoPlay() {
  state.playing = false;
  if (state.playTimer) {
    clearInterval(state.playTimer);
    state.playTimer = null;
  }
  const btn = $('btn-play');
  if (btn) btn.textContent = '[Play]';
}

export function toggleAutoPlay() {
  if (state.playing) {
    stopAutoPlay();
    return;
  }
  state.playing = true;
  const btn = $('btn-play');
  if (btn) btn.textContent = '[Pause]';
  state.playTimer = setInterval(async () => {
    if (!state.playing || state.advanceInFlight || document.querySelector('dialog[open]')) return;
    await advanceTicks(1);
  }, 900);
}

export async function refreshAutopilotStatus() {
  try {
    const res = await rpc('query.autopilot', { lang: state.lang });
    const meta = (res && res.meta) || {};
    state.autopilotEnabled = Boolean(meta.enabled);
    state.autopilotPreset = meta.preset || 'balanced';
    const btn = $('btn-autopilot');
    if (btn) {
      btn.textContent = state.autopilotEnabled ? `[Auto: ${state.autopilotPreset}]` : '[Auto: OFF]';
      btn.classList.toggle('cmd-primary', state.autopilotEnabled);
    }
  } catch {
    // ignore if unsupported
  }
}

export async function toggleAutopilot() {
  await applyCommand('toggle_autopilot', { enabled: !state.autopilotEnabled, preset: state.autopilotPreset || 'balanced' });
  await refreshAutopilotStatus();
}

export async function refreshLocaleCatalog() {
  try {
    const cat = await rpc('locale.catalog', { lang: state.lang });
    state.localeCatalog = (cat && (cat.strings || cat.messages)) || {};
  } catch {
    state.localeCatalog = {};
  }
}

export function renderAll() {
  if (!state.bundle) return;
  const b = state.bundle;
  const ov = b.overview || {};
  const pf = b.portfolio || {};
  const copy = UI_COPY[state.lang] || UI_COPY.en;

  $('lbl-dossier').textContent = copy.dossier;
  $('lbl-cashflow').textContent = copy.cashflow;
  $('lbl-trajectory').textContent = copy.trajectory;
  $('lbl-markets').textContent = copy.markets;
  $('lbl-vitals').textContent = copy.vitals;
  $('lbl-kinship').textContent = copy.kinship;
  $('lbl-branches').textContent = copy.branches;
  $('lbl-opps').textContent = copy.opps;
  $('tab-book').textContent = copy.tabBook;
  $('tab-chronicle').textContent = copy.tabChron;
  $('tab-markets').textContent = copy.tabMkts;
  $('tab-world').textContent = copy.tabWorld;
  if ($('tab-life')) $('tab-life').textContent = copy.tabLife || 'Life';
  if ($('tab-capital')) $('tab-capital').textContent = copy.tabCapital || 'Capital';
  if ($('tab-power')) $('tab-power').textContent = copy.tabPower || 'Power';
  if ($('tab-planners')) $('tab-planners').textContent = copy.tabPlanners || 'Planners';
  if ($('tab-legacy')) $('tab-legacy').textContent = copy.tabLegacy || 'Legacy';
  $('lbl-cf-cash').textContent = copy.cfCash;
  $('lbl-cf-in').textContent = copy.cfIn;
  $('lbl-cf-out').textContent = copy.cfOut;
  $('lbl-cf-net').textContent = copy.cfNet;
  $('lbl-cf-eq').textContent = copy.cfEq;
  $('lbl-cf-debt').textContent = copy.cfDebt;
  $('footer-hotkeys').textContent = copy.hotkeys;
  $('btn-lang').textContent = state.lang.toUpperCase();
  renderDynamicSettingsOptions();
  $('set-units').value = state.units;
  $('footer-seq').textContent = `seq ${state.headSeq}`;
  $('badge-timeline').textContent = state.timelineId;

  renderHUDAndDossier(ov, pf);
  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt);
  renderBook();
  renderChronicle(b.chronicle || []);
  renderFullMarkets(pf, state.fullMarkets || b.markets || [], selectTradeMarket, applyCommand);
  renderWorld(state.worldCountries || b.countries || []);
  renderVitals(b.vital_status || {});
  renderKinship(b.contacts || [], copy);
  renderTimelines(b.timelines || [], loadTimeline);
  renderOpportunities(b.opportunities || [], copy, handleOpportunityAction);
  renderScenarioOptions(b.scenarios || []);

  if (state.activeTab === 'life') {
    renderLifePanel(state.lifeSub, state.domainViews[`life:${state.lifeSub}`], applyCommand);
  } else if (state.activeTab === 'capital') {
    renderCapitalPanel(state.capitalSub, state.domainViews[`capital:${state.capitalSub}`], applyCommand);
  } else if (state.activeTab === 'power') {
    renderPowerPanel(state.powerSub, state.domainViews[`power:${state.powerSub}`], applyCommand);
  } else if (state.activeTab === 'planners') {
    renderPlannersPanel(state.plannerSub, state.domainViews[`planner:${state.plannerSub}`]);
  } else if (state.activeTab === 'legacy') {
    renderLegacyPanel(state.legacySub, state.domainViews[`legacy:${state.legacySub}`]);
  }

  if (ov.alive === false && state.deathShownTick !== ov.tick) {
    state.deathShownTick = ov.tick;
    stopAutoPlay();
    openDeathDialog();
  }
}

export async function openDeathDialog() {
  try {
    const summary = await rpc('query.life_summary', { lang: state.lang });
    renderDeathModal(
      summary,
      async (heirId) => {
        $('dlg-death').close();
        await applyCommand('pass_to_heir', { heir_id: heirId });
      },
      () => {
        $('dlg-death').close();
        $('dlg-timelines').showModal();
      },
    );
    const dlg = $('dlg-death');
    if (dlg && !dlg.open) dlg.showModal();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function selectTradeMarket(m) {
  state.tradeMarket = m;
  state.tradeLiq = null;
  try {
    state.tradeLiq = await rpc('query.asset_liquidation', { lang: state.lang, market_id: String(m.entity_id || '') });
  } catch {
    state.tradeLiq = null;
  }
  renderAll();
}

export async function handleOpportunityAction(act, oppId) {
  if (act === 'accept') {
    await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'full' });
  } else if (act === 'pin') {
    await applyCommand('pin_opportunity', { opportunity_id: oppId });
  } else if (act === 'dismiss') {
    await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'pass' });
  }
}

export async function refreshBook() {
  try {
    const res = await rpc('export.biography', {
      lang: state.lang,
      format: 'json',
      scope: state.memoirScope || 'actor',
      voice: state.memoirVoice || 'auto',
    });
    state.book = res.book || null;
    state.dirty.book = false;
    if (state.book && state.book.chapters && state.book.chapters.length > 0) {
      if (state.chapterIdx >= state.book.chapters.length) {
        state.chapterIdx = state.book.chapters.length - 1;
      }
    } else {
      state.chapterIdx = 0;
    }
  } catch {
    state.book = null;
  }
}

export async function refreshFullMarkets() {
  try {
    state.fullMarkets = await rpc('query.markets', { lang: state.lang, offset: 0, limit: 60 });
    state.dirty.markets = false;
  } catch {
    state.fullMarkets = null;
  }
}

export async function refreshWorld() {
  try {
    state.worldCountries = await rpc('query.world_map', { lang: state.lang });
    state.dirty.world = false;
  } catch {
    state.worldCountries = null;
  }
}

export async function refreshLifeSub(sub = state.lifeSub) {
  state.lifeSub = sub;
  const methodMap = {
    career: 'query.character',
    education: 'query.education',
    businesses: 'query.businesses',
    housing: 'query.housing',
    benchmarks: 'query.benchmarks',
  };
  try {
    state.domainViews[`life:${sub}`] = await rpc(methodMap[sub] || 'query.character', { lang: state.lang });
    state.dirty.life = false;
  } catch {
    state.domainViews[`life:${sub}`] = null;
  }
}

export async function refreshPlannerSub(sub = state.plannerSub) {
  state.plannerSub = sub;
  const methodMap = {
    visa: 'query.planner_visa',
    city: 'query.planner_city_compare',
    fire: 'query.planner_tax_fire',
  };
  try {
    state.domainViews[`planner:${sub}`] = await rpc(methodMap[sub] || 'query.planner_visa', { lang: state.lang });
    state.dirty.planners = false;
  } catch {
    state.domainViews[`planner:${sub}`] = null;
  }
}

export async function refreshLegacySub(sub = state.legacySub) {
  state.legacySub = sub;
  const methodMap = {
    hof: 'query.hall_of_fame',
    bucket: 'query.bucket_list',
    retirement: 'query.retirement',
  };
  try {
    state.domainViews[`legacy:${sub}`] = await rpc(methodMap[sub] || 'query.hall_of_fame', { lang: state.lang });
    state.dirty.legacy = false;
  } catch {
    state.domainViews[`legacy:${sub}`] = null;
  }
}

export async function refreshCapitalSub(sub = state.capitalSub) {
  state.capitalSub = sub;
  const methodMap = {
    fo: 'query.family_office',
    geo: 'query.geopolitics',
    remit: 'query.remittances',
    ledger: 'query.sfc_ledger',
  };
  try {
    state.domainViews[`capital:${sub}`] = await rpc(methodMap[sub] || 'query.family_office', { lang: state.lang });
    state.dirty.capital = false;
  } catch {
    state.domainViews[`capital:${sub}`] = null;
  }
}

export async function refreshPowerSub(sub = state.powerSub) {
  state.powerSub = sub;
  const methodMap = {
    secrets: 'query.secrets',
    crime: 'query.crime_legal',
    civic: 'query.civic',
    items: 'query.items',
  };
  try {
    state.domainViews[`power:${sub}`] = await rpc(methodMap[sub] || 'query.secrets', { lang: state.lang });
    state.dirty.power = false;
  } catch {
    state.domainViews[`power:${sub}`] = null;
  }
}

export async function hydrateActiveTab() {
  if (state.activeTab === 'book' && state.dirty.book) {
    await refreshBook();
  } else if (state.activeTab === 'markets' && state.dirty.markets) {
    await refreshFullMarkets();
  } else if (state.activeTab === 'world' && state.dirty.world) {
    await refreshWorld();
  } else if (state.activeTab === 'life' && state.dirty.life) {
    await refreshLifeSub(state.lifeSub);
  } else if (state.activeTab === 'capital' && state.dirty.capital) {
    await refreshCapitalSub(state.capitalSub);
  } else if (state.activeTab === 'power' && state.dirty.power) {
    await refreshPowerSub(state.powerSub);
  } else if (state.activeTab === 'planners' && state.dirty.planners) {
    await refreshPlannerSub(state.plannerSub);
  } else if (state.activeTab === 'legacy' && state.dirty.legacy) {
    await refreshLegacySub(state.legacySub);
  }
}

export async function resync() {
  const res = await rpc('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || 'main';
  state.bundle = res.workstation;
  state.fullMarkets = (res.workstation && res.workstation.markets) || null;
  state.worldCountries = (res.workstation && res.workstation.countries) || null;
  markTabsDirty();
  state.dirty.markets = !state.fullMarkets;
  state.dirty.world = !state.worldCountries;
  if (state.bundle && state.bundle.overview) {
    const ov = state.bundle.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
  await refreshAutopilotStatus();
  await hydrateActiveTab();
  renderAll();
}

export async function refreshBundle() {
  if (state.refreshPromise) {
    return state.refreshPromise;
  }
  state.refreshPromise = (async () => {
    try {
      state.bundle = await rpc('query.workstation_bundle', {
        lang: state.lang,
        include_countries: false,
        markets_limit: 5,
      });
      markTabsDirty();
      if (state.bundle && state.bundle.overview) {
        const ov = state.bundle.overview;
        recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
      }
      await hydrateActiveTab();
      renderAll();
    } finally {
      state.refreshPromise = null;
    }
  })();
  return state.refreshPromise;
}

export async function handleTickDeltaPush(delta) {
  const action = classifyTickDeltaPush(delta, state.headSeq, state.advanceInFlight);
  if (action === 'skip') return;
  if (action === 'resync') {
    await resync();
    return;
  }
  state.headSeq = delta.to_seq;
  recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
  if (delta.paused_by_interrupt || delta.paused_by_milestone || delta.alive === false) {
    stopAutoPlay();
  }
  await refreshBundle();
}

export async function previewSelectedCommand() {
  if (!state.selectedCmd) return;
  let payload = {};
  try {
    payload = JSON.parse($('cmd-payload').value || '{}');
  } catch (e) {
    $('cmd-preview-out').textContent = `Invalid JSON payload: ${e.message}`;
    return;
  }
  try {
    const prev = await rpc('sim.preview', { lang: state.lang, type: state.selectedCmd, payload });
    $('cmd-preview-out').textContent = JSON.stringify(prev, null, 2);
  } catch (e) {
    $('cmd-preview-out').textContent = `Preview error: ${e.message}`;
  }
}

export async function applyCommand(type, payload) {
  try {
    const rec = await rpc('sim.apply', {
      timeline_id: state.timelineId,
      idempotency_key: uuidKey(),
      expected_seq: state.headSeq,
      type,
      payload,
    });
    state.headSeq = rec.new_seq;
    if (rec.notice && rec.notice.text) {
      showToast(rec.notice.text);
    } else {
      showToast(`Executed ${type} (seq ${rec.new_seq})`);
    }
    await refreshBundle();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function advanceTicks(ticks) {
  state.advanceInFlight = true;
  try {
    const delta = await rpc('sim.advance', {
      timeline_id: state.timelineId,
      idempotency_key: uuidKey(),
      expected_seq: state.headSeq,
      ticks,
    });
    state.headSeq = delta.to_seq;
    recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
    if (delta.paused_by_interrupt || delta.paused_by_milestone || delta.alive === false) {
      stopAutoPlay();
      if (delta.paused_by_interrupt) showToast('Paused: decision interrupt requires input.');
      else if (delta.paused_by_milestone) showToast(`Milestone: ${delta.paused_reason || 'reached'}`);
    }
    await refreshBundle();
  } catch (e) {
    stopAutoPlay();
    if (e && (e.code === -32090 || (e.data && e.data.code === 'demo_cap_reached'))) {
      showToast('10-year browser demo cap reached. Download the full offline binary at dolfbarr.github.io/birthseed/#downloads', true);
    } else {
      showToast(e.message, true);
    }
  } finally {
    state.advanceInFlight = false;
  }
}

export async function resolveInterrupt(intrId, choiceId) {
  await applyCommand('resolve_interrupt', { interrupt_id: intrId, choice_id: choiceId });
}

export async function forkActive(name) {
  try {
    const meta = await rpc('timeline.fork', { name: name || `Fork @t${state.bundle.overview.tick}` });
    state.timelineId = meta.id;
    showToast(`Forked branch: ${meta.name}`);
    await resync();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function runTimelineDiff() {
  const a = $('diff-branch-a') && $('diff-branch-a').value;
  const b = $('diff-branch-b') && $('diff-branch-b').value;
  if (!a || !b) return;
  try {
    const diff = await rpc('timeline.diff', { branch_a_id: a, branch_b_id: b, latest_heads: true, lang: state.lang });
    renderTimelineDiff(diff);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function loadTimeline(id) {
  try {
    stopAutoPlay();
    state.historyPts = [];
    const res = await rpc('timeline.load', { timeline_id: id });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    state.dirty.markets = !state.fullMarkets;
    state.dirty.world = !state.worldCountries;
    showToast(`Loaded branch: ${id}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function createTimeline() {
  try {
    stopAutoPlay();
    const seed = $('new-seed-input').value.trim();
    const scenario = $('new-scenario-select').value;
    state.historyPts = [];
    state.deathShownTick = -1;
    const res = await rpc('timeline.create', {
      name: scenario ? `Scenario: ${scenario}` : 'New Worldline',
      seed,
      launch: scenario ? { scenario_id: scenario } : {},
    });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    state.dirty.markets = !state.fullMarkets;
    state.dirty.world = !state.worldCountries;
    $('dlg-timelines').close();
    showToast(`Created timeline ${res.timeline_id}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function refreshWeeklyChallenge() {
  const el = $('weekly-challenge-summary');
  if (!el) return;
  try {
    const sum = await rpc('challenge.weekly', {});
    const parts = [sum.title || 'Weekly Challenge', sum.code || '', `Seed #${sum.seed}`];
    if (sum.ironman) parts.push('IRONMAN');
    el.textContent = parts.filter(Boolean).join(' · ');
  } catch (e) {
    el.textContent = `Weekly challenge unavailable: ${e.message}`;
  }
}

export async function startChallenge(code = '') {
  try {
    stopAutoPlay();
    state.historyPts = [];
    state.deathShownTick = -1;
    const res = await rpc('challenge.start', code ? { code } : {});
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    state.dirty.markets = !state.fullMarkets;
    state.dirty.world = !state.worldCountries;
    $('dlg-timelines').close();
    showToast(code ? `Started challenge ${code}` : 'Started weekly shared-seed challenge');
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function savePrefs(next) {
  try {
    const prevLang = state.lang;
    const prefs = await rpc('session.set_prefs', next);
    state.lang = prefs.lang || state.lang;
    state.displayCurrency = prefs.display_currency || state.displayCurrency;
    state.units = prefs.units || state.units;
    setTheme(prefs.theme || state.theme);
    if (state.lang !== prevLang) {
      await refreshLocaleCatalog();
      const cat = await rpc('commands.catalog', { lang: state.lang });
      state.commands = (cat && cat.commands) || state.commands;
      renderCommandCatalog($('cmd-search').value || '', previewSelectedCommand);
    }
    await resync();
  } catch (e) {
    showToast(e.message, true);
  }
}

export function switchCenterTab(tab) {
  state.activeTab = tab;
  document.querySelectorAll('.center-tab').forEach((b) => {
    const on = b.dataset.tab === tab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['book', 'chronicle', 'markets', 'world', 'life', 'capital', 'power', 'planners', 'legacy'].forEach((t) => {
    const p = $(`panel-${t}`);
    if (p) p.classList.toggle('hidden', t !== tab);
  });
  hydrateActiveTab().then(() => renderAll());
}

function launchModalHandlers() {
  return {
    onResume: async (tlId) => {
      const dlg = $('dlg-launch');
      if (dlg && dlg.open) dlg.close();
      await loadTimeline(tlId);
    },
    onTogglePack: async (packId) => {
      await togglePackID(packId);
    },
  };
}

export async function openLaunchModal() {
  const dlg = $('dlg-launch');
  if (dlg && !dlg.open) dlg.showModal();
  const q = ($('launch-city-search') && $('launch-city-search').value) || '';
  try {
    const [cat, packs, wk] = await Promise.all([
      rpc('query.launch_catalog', { lang: state.lang, query: q, limit: 40 }),
      rpc('packs.list', {}),
      rpc('challenge.weekly', {}),
    ]);
    state.launchCatalog = cat;
    state.packsInfo = packs;
    state.weeklySummary = wk;
    if (!state.launchCityId && cat && cat.cities && cat.cities.length) {
      state.launchCityId = cat.cities[0].city_id;
      state.launchCountryIso3 = cat.cities[0].country_iso3;
    }
    if (!state.launchScenarioId && cat && cat.scenarios && cat.scenarios.length) {
      state.launchScenarioId = cat.scenarios[0].id;
    }
    renderLaunchModal(cat, packs, wk, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function searchLaunchCities(query) {
  try {
    const cat = await rpc('query.launch_catalog', { lang: state.lang, query, limit: 40 });
    state.launchCatalog = cat;
    renderLaunchModal(cat, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function submitLaunchNewWorld() {
  try {
    stopAutoPlay();
    state.historyPts = [];
    state.deathShownTick = -1;
    const mode = state.launchMode || 'custom_birth';
    const seed = (($('launch-seed-input') && $('launch-seed-input').value) || '').trim();
    const ironman = Boolean($('launch-ironman-chk') && $('launch-ironman-chk').checked);
    const launch = { mode, ironman };
    let name = 'New Worldline';
    if (mode === 'random_birth') {
      launch.birth_region = state.launchRegion || 'world';
      name = `Random (${launch.birth_region})`;
    } else if (mode === 'custom_birth') {
      launch.city_def_id = state.launchCityId || '';
      launch.country_iso3 = state.launchCountryIso3 || '';
      launch.family_wealth_class = ($('launch-family-class') && $('launch-family-class').value) || '';
      launch.gender_identity = ($('launch-gender') && $('launch-gender').value) || '';
      launch.quick_start_preset = ($('launch-quick-start') && $('launch-quick-start').value) || '';
      const ageVal = Number(($('launch-age-input') && $('launch-age-input').value) || 0);
      if (ageVal > 0) launch.starting_age = ageVal;
      const cashMajor = Number(($('launch-cash-input') && $('launch-cash-input').value) || 0);
      if (cashMajor > 0) launch.starting_cash_minor = String(Math.round(cashMajor * 100));
      name = launch.country_iso3 ? `Sandbox (${launch.country_iso3})` : 'Custom Sandbox';
    } else if (mode === 'scenario') {
      launch.scenario_id = state.launchScenarioId || '';
      name = `Scenario: ${launch.scenario_id}`;
    }
    const res = await rpc('timeline.create', { name, seed, launch });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    state.dirty.markets = !state.fullMarkets;
    state.dirty.world = !state.worldCountries;
    const dlg = $('dlg-launch');
    if (dlg && dlg.open) dlg.close();
    showToast(`Started ${name}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function togglePackID(packId) {
  if (!state.packsInfo) return;
  const active = new Set(state.packsInfo.enabled_ids || []);
  if (active.has(packId)) active.delete(packId);
  else active.add(packId);
  try {
    const res = await rpc('packs.apply', { pack_ids: Array.from(active) });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || 'main';
    state.bundle = res.workstation;
    state.packsInfo = await rpc('packs.list', {});
    renderPackManagerCard(state.packsInfo, launchModalHandlers());
    markTabsDirty();
    showToast(`Updated pack configuration (${packId})`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function validateAllPacks() {
  try {
    const rep = await rpc('packs.validate', {});
    if (rep.ok) {
      showToast(`Pack validation OK (${(rep.order || []).join(', ')})`);
    } else {
      const cnt = (rep.diagnostics || []).length;
      showToast(`Pack validation found ${cnt} issue(s)`, true);
    }
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function exportActiveReplay() {
  try {
    const res = await rpc('replay.export', { timeline_id: state.timelineId });
    const raw = JSON.stringify(res.bundle || {}, null, 2);
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
      await globalThis.birthseedDesktop.saveTextFile(`birthseed_replay_${state.timelineId}.json`, raw);
    } else {
      const blob = new Blob([raw], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_replay_${state.timelineId}.json`;
      a.click();
      URL.revokeObjectURL(url);
    }
    showToast(`Exported deterministic replay for ${state.timelineId}`);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function verifyReplayJSON(rawText) {
  try {
    const parsed = JSON.parse(rawText);
    const rep = await rpc('replay.verify', { bundle: parsed });
    renderReplayVerifyReport(rep);
    showToast(rep.verified ? 'Replay VERIFIED OK (bit-exact StateSHA256)' : `Replay mismatch: ${rep.error || 'failed'}`, !rep.verified);
  } catch (e) {
    showToast(`Invalid replay JSON: ${e.message}`, true);
  }
}

export async function loadBundledLicenses() {
  try {
    const res = await rpc('meta.licenses', {});
    renderLicensesModalText(res);
  } catch (e) {
    showToast(e.message, true);
  }
}
