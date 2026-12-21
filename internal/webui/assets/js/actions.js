/* Simulation orchestration, coalesced refresh, lazy tab loading, and RPC actions */

import { state, UI_COPY, $, showToast, setTheme, markTabsDirty, recordTrajectoryPoint } from './state.js';
import { safeBigInt, uuidKey, classifyTickDeltaPush } from './format.js';
import { rpc } from './rpc.js';
import { renderHUDAndDossier, renderTrajectorySVG, renderMiniMarkets, renderVitals } from './render_hud.js';
import { renderInterrupts, renderBook, renderChronicle, renderFullMarkets, renderWorld } from './render_center.js';
import { renderKinship, renderTimelines, renderOpportunities, renderScenarioOptions } from './render_panels.js';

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
  $('lbl-cf-cash').textContent = copy.cfCash;
  $('lbl-cf-in').textContent = copy.cfIn;
  $('lbl-cf-out').textContent = copy.cfOut;
  $('lbl-cf-net').textContent = copy.cfNet;
  $('lbl-cf-eq').textContent = copy.cfEq;
  $('lbl-cf-debt').textContent = copy.cfDebt;
  $('footer-hotkeys').textContent = copy.hotkeys;
  $('btn-lang').textContent = state.lang.toUpperCase();
  $('set-lang').value = state.lang;
  $('set-currency').value = state.displayCurrency;
  $('set-units').value = state.units;
  $('footer-seq').textContent = `seq ${state.headSeq}`;
  $('badge-timeline').textContent = state.timelineId;

  renderHUDAndDossier(ov, pf);
  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt);
  renderBook();
  renderChronicle(b.chronicle || []);
  renderFullMarkets(pf, state.fullMarkets || b.markets || []);
  renderWorld(state.worldCountries || b.countries || []);
  renderVitals(b.vital_status || {});
  renderKinship(b.contacts || [], copy);
  renderTimelines(b.timelines || [], loadTimeline);
  renderOpportunities(b.opportunities || [], copy);
  renderScenarioOptions(b.scenarios || []);
}

export async function refreshBook() {
  try {
    const res = await rpc('export.biography', { lang: state.lang, format: 'json', scope: 'actor', voice: 'auto' });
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

export async function hydrateActiveTab() {
  if (state.activeTab === 'book' && state.dirty.book) {
    await refreshBook();
  } else if (state.activeTab === 'markets' && state.dirty.markets) {
    await refreshFullMarkets();
  } else if (state.activeTab === 'world' && state.dirty.world) {
    await refreshWorld();
  }
}

export async function resync() {
  const res = await rpc('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || 'main';
  state.bundle = res.workstation;
  state.fullMarkets = (res.workstation && res.workstation.markets) || null;
  state.worldCountries = (res.workstation && res.workstation.countries) || null;
  state.dirty.book = true;
  state.dirty.markets = !state.fullMarkets;
  state.dirty.world = !state.worldCountries;
  if (state.bundle && state.bundle.overview) {
    const ov = state.bundle.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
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
    if (delta.paused_by_interrupt) {
      showToast('Paused: decision interrupt requires input.');
    }
    await refreshBundle();
  } catch (e) {
    showToast(e.message, true);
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

export async function loadTimeline(id) {
  try {
    state.historyPts = [];
    const res = await rpc('timeline.load', { timeline_id: id });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    state.dirty.book = true;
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
    const seed = $('new-seed-input').value.trim();
    const scenario = $('new-scenario-select').value;
    state.historyPts = [];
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
    state.dirty.book = true;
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

export async function savePrefs(next) {
  try {
    const prefs = await rpc('session.set_prefs', next);
    state.lang = prefs.lang || state.lang;
    state.displayCurrency = prefs.display_currency || state.displayCurrency;
    state.units = prefs.units || state.units;
    setTheme(prefs.theme || state.theme);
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
  ['book', 'chronicle', 'markets', 'world'].forEach((t) => {
    $(`panel-${t}`).classList.toggle('hidden', t !== tab);
  });
  if (state.bundle) {
    hydrateActiveTab().then(() => renderAll()).catch(() => {});
  }
}
