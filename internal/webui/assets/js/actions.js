/* Simulation actions, 5-group data hydration, Launch/Packs, Replays & Demo Preset switching (v2.7.0) */

import { state, UI_COPY, $, showToast, setTheme, markTabsDirty, recordTrajectoryPoint, applyFontScale } from './state.js';
import { safeBigInt, uuidKey, mergeChronicleUnique, classifyTickDeltaPush, playSpeedDelayMs } from './format.js';
import { audioEngine } from './audio_engine.js';
import { evaluateCoachingTip } from './tutorial.js';
import { rpc } from './rpc.js';
import { t } from './i18n_ui.js';
import { buildPrintableLifeAlbumHTML } from './render_viz.js';
import { renderHUDAndDossier, renderTrajectorySVG, renderMiniMarkets, renderVitals } from './render_hud.js';
import {
  renderInterrupts,
  renderStoryGroup,
  renderLifeGroup,
  renderMoneyGroup,
  renderWorldGroup,
  renderPeopleGroup,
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
  renderStructuredPreview,
} from './render_panels.js';
import {
  renderLaunchModal,
  renderPackManagerCard,
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
} from './render_launch.js';
import { renderReplayVerifyReport, renderLicensesModalText } from './render_tools.js';

export function stopAutoPlay() {
  state.playing = false;
  if (state.playTimer) {
    clearTimeout(state.playTimer);
    state.playTimer = null;
  }
  const btn = $('btn-play');
  const lbl = $('lbl-play');
  if (lbl) lbl.textContent = t('top.play');
  if (btn) btn.classList.remove('cmd-primary');
}

export function toggleAutoPlay() {
  if (state.playing) {
    stopAutoPlay();
    return;
  }
  state.playing = true;
  const btn = $('btn-play');
  const lbl = $('lbl-play');
  if (lbl) lbl.textContent = t('top.pause');
  if (btn) btn.classList.add('cmd-primary');
  const stepLoop = async () => {
    if (!state.playing) return;
    if (state.bundle && ((state.bundle.interrupts && state.bundle.interrupts.length > 0) || (state.bundle.overview && !state.bundle.overview.alive))) {
      stopAutoPlay();
      return;
    }
    await advanceTicks(1);
    if (state.playing) state.playTimer = setTimeout(stepLoop, playSpeedDelayMs(state.playSpeed));
  };
  state.playTimer = setTimeout(stepLoop, 120);
}

export function cyclePlaySpeed() {
  const opts = [1, 2, 4, 8, 16];
  const idx = opts.indexOf(Number(state.playSpeed || 1));
  state.playSpeed = opts[(idx + 1) % opts.length];
  audioEngine.setConfig({ playSpeed: state.playSpeed });
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed}x`;
  if ($('set-play-speed')) $('set-play-speed').value = String(state.playSpeed);
  savePrefs({ default_play_speed: state.playSpeed });
}

export async function stepUntilBoundary() {
  if (state.advanceInFlight) return;
  state.advanceInFlight = true;
  try {
    const delta = await rpc('sim.step_until_boundary', { max_ticks: 24 });
    state.headSeq = delta.to_seq || state.headSeq;
    recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
    audioEngine.playSFX(delta.paused_by_milestone ? 'milestone' : 'tick', { speed: state.playSpeed });
    markTabsDirty();
    await refreshBundle();
    if (delta.paused_by_milestone && delta.paused_reason) {
      showToast(`Milestone reached: ${delta.paused_reason}`, false, 'milestone');
    } else if (delta.paused_by_interrupt) {
      showToast(t('intr.required'));
    }
  } catch (e) {
    stopAutoPlay();
    showToast(e.message, true);
  } finally {
    state.advanceInFlight = false;
  }
}

export async function refreshAutopilotStatus() {
  try {
    const ap = await rpc('query.autopilot', { lang: state.lang });
    const meta = (ap && ap.meta) || {};
    state.autopilotEnabled = Boolean(meta.enabled);
    state.autopilotPreset = meta.preset || 'balanced';
    const btn = $('btn-autopilot');
    const lbl = $('lbl-autopilot');
    if (lbl) lbl.textContent = state.autopilotEnabled ? `${t('top.auto_on')}: ${state.autopilotPreset}` : t('top.auto_off');
    if (btn) btn.classList.toggle('cmd-primary', state.autopilotEnabled);
  } catch { /* ignore */ }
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

export function openActionInHub(cmdType) {
  const dlg = $('dlg-actions');
  if (dlg && !dlg.open) dlg.showModal();
  if (cmdType) {
    state.selectedCmd = cmdType;
    const search = $('cmd-search');
    if (search) search.value = '';
    renderCommandCatalog('', previewSelectedCommand);
    const hit = document.querySelector(`.cmd-item[data-cmd="${cmdType}"]`);
    if (hit) hit.click();
  }
}

function applyLocalizedChromeLabels() {
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const setText = (id, txt) => { const el = $(id); if (el) el.textContent = txt; };
  setText('lbl-top-hp', t('top.health'));
  setText('lbl-top-st', t('top.stress'));
  setText('lbl-top-bw', t('top.bandwidth'));
  setText('lbl-top-nw', t('top.networth'));
  setText('lbl-play', state.playing ? t('top.pause') : t('top.play'));
  setText('lbl-actions', t('top.actions'));
  setText('lbl-launch', t('top.launch'));
  setText('lbl-timelines', t('top.timelines'));
  setText('lbl-tools', t('top.tools'));
  setText('lbl-tab-story', t('nav.story'));
  setText('lbl-tab-life', t('nav.life'));
  setText('lbl-tab-money', t('nav.money'));
  setText('lbl-tab-world', t('nav.world'));
  setText('lbl-tab-people', t('nav.people'));
  setText('lbl-dossier', copy.dossier);
  setText('lbl-cashflow', copy.cashflow);
  setText('lbl-trajectory', copy.trajectory);
  setText('lbl-markets', copy.markets);
  setText('lbl-vitals', copy.vitals);
  setText('lbl-kinship', copy.kinship);
  setText('lbl-branches', copy.branches);
  setText('lbl-opps', copy.opps);
  setText('lbl-cf-cash', copy.cfCash);
  setText('lbl-cf-in', copy.cfIn);
  setText('lbl-cf-out', copy.cfOut);
  setText('lbl-cf-net', copy.cfNet);
  setText('lbl-cf-eq', copy.cfEq);
  setText('lbl-cf-debt', copy.cfDebt);
  setText('lbl-intr-badge', t('intr.required'));
  setText('footer-hotkeys', copy.hotkeys);
  setText('btn-lang-lbl', state.lang.toUpperCase());
  setText('badge-timeline', state.timelineId);
  setText('footer-seq', state.lang === 'ru' ? `Месяц ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}` : `Month ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}`);

  const subLabels = {
    '[data-story-sub="book"]': 'sub.book',
    '[data-story-sub="chronicle"]': 'sub.chronicle',
    '[data-story-sub="news"]': 'sub.news',
    '[data-story-sub="dag"]': 'sub.dag',
    '[data-life-sub="profile"]': 'sub.profile',
    '[data-life-sub="career"]': 'sub.career',
    '[data-life-sub="education"]': 'sub.education',
    '[data-life-sub="health"]': 'sub.health',
    '[data-life-sub="housing"]': 'sub.housing',
    '[data-life-sub="benchmarks"]': 'sub.benchmarks',
    '[data-money-sub="cashflow"]': 'sub.cashflow',
    '[data-money-sub="balance"]': 'sub.balance',
    '[data-money-sub="markets"]': 'sub.markets',
    '[data-money-sub="businesses"]': 'sub.businesses',
    '[data-money-sub="fo"]': 'sub.fo',
    '[data-money-sub="planners"]': 'sub.planners',
    '[data-money-sub="ledger"]': 'sub.ledger',
    '[data-world-sub="map"]': 'sub.map',
    '[data-world-sub="macro"]': 'sub.macro',
    '[data-world-sub="mobility"]': 'sub.mobility',
    '[data-world-sub="geo"]': 'sub.geo',
    '[data-world-sub="remit"]': 'sub.remit',
    '[data-people-sub="kinship"]': 'sub.kinship',
    '[data-people-sub="secrets"]': 'sub.secrets',
    '[data-people-sub="crime"]': 'sub.crime',
    '[data-people-sub="civic"]': 'sub.civic',
    '[data-people-sub="items"]': 'sub.items',
    '[data-people-sub="legacy"]': 'sub.legacy',
  };
  Object.entries(subLabels).forEach(([sel, key]) => {
    const el = document.querySelector(sel);
    if (el) el.textContent = t(key);
  });
}

export function renderAll() {
  if (!state.bundle) return;
  const b = state.bundle;
  const ov = b.overview || {};
  const pf = b.portfolio || {};
  const copy = UI_COPY[state.lang] || UI_COPY.en;

  applyLocalizedChromeLabels();
  renderDynamicSettingsOptions();
  if ($('set-units')) $('set-units').value = state.units;

  renderHUDAndDossier(ov, pf);
  audioEngine.updateSimState({ ageYears: ov.age_years, alive: ov.alive, stress: ov.stress, iso3: ov.country_iso3 });
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed || 1}x`;
  if ($('btn-price-basis')) {
    const basis = ov.display_price_basis || state.displayPriceBasis || 'nominal';
    $('btn-price-basis').textContent = basis === 'ppp_2026' ? 'Int$' : (basis === 'real_2026' ? '2026' : 'Nom');
    $('btn-price-basis').classList.toggle('cmd-primary', basis !== 'nominal');
  }
  if ($('btn-audio-mute')) {
    $('btn-audio-mute').classList.toggle('cmd-primary', Boolean(audioEngine.enabled && !audioEngine.muted));
  }
  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt, (name) => forkActive(name));
  renderVitals(b.vital_status || {}, applyCommand);
  renderKinship(b.contacts || [], copy);
  renderTimelines(b.timelines || [], loadTimeline);
  renderOpportunities(b.opportunities || [], copy, handleOpportunityAction);
  renderScenarioOptions(b.scenarios || []);

  // Just-in-time dismissible coaching tip
  const tipBar = $('coaching-tip-bar');
  if (tipBar && state.tutorialHintsEnabled && !window.__birthseedCoachDismissedAll) {
    const tip = evaluateCoachingTip(b, window.__birthseedDismissedTips || (window.__birthseedDismissedTips = new Set()), state.lang);
    if (tip) {
      tipBar.dataset.tipId = tip.id;
      if ($('coaching-tip-text')) $('coaching-tip-text').textContent = tip.text;
      tipBar.classList.remove('hidden');
    } else {
      tipBar.classList.add('hidden');
    }
  } else if (tipBar) {
    tipBar.classList.add('hidden');
  }

  if (state.activeTab === 'story') {
    renderStoryGroup(b.timelines || [], state.domainViews.world_news);
    if (state.storySub === 'chronicle') {
      renderChronicle((b.chronicle) || [], (seq) => applyCommand('toggle_star_chronicle', { seq }));
    }
  } else if (state.activeTab === 'life') {
    renderLifeGroup(state.lifeSub, {
      identity: state.domainViews.identity,
      typology: state.domainViews.typology,
      aspiration_pairs: state.domainViews.aspiration_pairs,
      career: state.domainViews.career,
      creative_studio: state.domainViews.creative_studio,
      inventor_lab: state.domainViews.inventor_lab,
      sports_career: state.domainViews.sports_career,
      education: state.domainViews.education,
      credentials: state.domainViews.credentials,
      lifestyle: state.domainViews.lifestyle,
      subscriptions: state.domainViews.subscriptions,
      agency_rhythm: state.domainViews.agency_rhythm,
      sanctuary: state.domainViews.sanctuary,
      housing: state.domainViews.housing,
      benchmarks: state.domainViews.benchmarks,
    }, applyCommand, openActionInHub, {
      onSaveAspiration: saveAspirationProfile,
      onExportAlbum: exportPrintableLifeAlbum,
    });
  } else if (state.activeTab === 'money') {
    renderMoneyGroup(state.moneySub, pf, state.fullMarkets || b.markets || [], {
      cashflow: state.domainViews.cashflow,
      tax: state.domainViews.tax,
      balance: state.domainViews.balance,
      loans: state.domainViews.loans,
      markets_ext: state.domainViews.markets_ext,
      businesses: state.domainViews.businesses,
      fo: state.domainViews.fo,
      ledger: state.domainViews.ledger,
      planner_visa: state.domainViews.planner_visa,
      planner_city: state.domainViews.planner_city,
      planner_fire: state.domainViews.planner_fire,
    }, selectTradeMarket, applyCommand, openActionInHub);
  } else if (state.activeTab === 'world') {
    renderWorldGroup(state.worldSub, state.worldCountries || b.countries || [], {
      migration_arcs: state.domainViews.migration_arcs,
      mobility: state.domainViews.mobility,
      travel: state.domainViews.travel,
      geo: state.domainViews.geo,
      remit: state.domainViews.remit,
    }, applyCommand, async (iso) => {
      state.mapSelectedIso = iso;
      state.worldSub = 'mobility';
      await hydrateWorldSub('mobility', iso);
      renderAll();
    });
  } else if (state.activeTab === 'people') {
    renderPeopleGroup(state.peopleSub, b.contacts || [], {
      family_tree: state.domainViews.family_tree,
      parenting: state.domainViews.parenting,
      elder_care: state.domainViews.elder_care,
      family_plan: state.domainViews.family_plan,
      secrets: state.domainViews.secrets,
      crime: state.domainViews.crime,
      civic: state.domainViews.civic,
      items: state.domainViews.items,
      garage: state.domainViews.garage,
      gambling: state.domainViews.gambling,
      estate: state.domainViews.estate,
      legacy_hof: state.domainViews.legacy_hof,
      hof_summary: state.domainViews.hof_summary,
      hof_compare: state.domainViews.hof_compare,
      my_grain: state.domainViews.my_grain,
      trophy_wall: state.domainViews.trophy_wall,
      legacy_bucket: state.domainViews.legacy_bucket,
      legacy_retirement: state.domainViews.legacy_retirement,
      multi_country_pensions: state.domainViews.multi_country_pensions,
    }, applyCommand);
    const vPrev = $('btn-village-prev');
    if (vPrev) {
      vPrev.addEventListener('click', async () => {
        state.villagePage = Math.max(0, Number(state.villagePage || 0) - 1);
        await hydratePeopleSub('legacy');
        renderAll();
      });
    }
    const vNext = $('btn-village-next');
    if (vNext) {
      vNext.addEventListener('click', async () => {
        state.villagePage = Number(state.villagePage || 0) + 1;
        await hydratePeopleSub('legacy');
        renderAll();
      });
    }
    const cmpBtn = $('btn-hof-compare');
    if (cmpBtn) {
      cmpBtn.addEventListener('click', async () => {
        const a = $('hof-cmp-a') && $('hof-cmp-a').value;
        const bId = $('hof-cmp-b') && $('hof-cmp-b').value;
        if (!a || !bId) return;
        state.domainViews.hof_compare = await safeRPC('query.compare_lives', { id_a: a, id_b: bId });
        renderAll();
      });
    }
  }

  if (ov.alive === false && state.deathShownTick !== ov.tick) {
    state.deathShownTick = ov.tick;
    stopAutoPlay();
    openDeathDialog();
  }
}

export async function openDeathDialog() {
  try {
    const [summary, reflection] = await Promise.all([
      rpc('query.life_summary', { lang: state.lang }),
      safeRPC('query.life_reflection', { lang: state.lang }),
    ]);
    renderDeathModal(
      summary,
      reflection,
      async (heirId) => {
        $('dlg-death').close();
        await applyCommand('pass_to_heir', { heir_id: heirId });
      },
      () => {
        $('dlg-death').close();
        openLaunchModal();
      },
    );
    const dlg = $('dlg-death');
    const pdfBtn = $('btn-death-pdf-album');
    if (pdfBtn) pdfBtn.addEventListener('click', () => exportPrintableLifeAlbum());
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
  if (act === 'accept') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'full' });
  else if (act === 'pin') await applyCommand('pin_opportunity', { opportunity_id: oppId });
  else if (act === 'dismiss') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'pass' });
}

async function safeRPC(method, params) {
  try { return await rpc(method, params); } catch { return null; }
}

export async function refreshBook() {
  const res = await safeRPC('export.biography', {
    lang: state.lang,
    format: 'json',
    scope: state.memoirScope || 'actor',
    voice: state.memoirVoice || 'auto',
  });
  state.book = (res && res.book) || null;
  state.dirty.book = false;
  if (state.book && state.book.chapters && state.book.chapters.length > 0) {
    if (state.chapterIdx >= state.book.chapters.length) state.chapterIdx = state.book.chapters.length - 1;
  } else {
    state.chapterIdx = 0;
  }
}

export async function hydrateStorySub(sub = state.storySub) {
  state.storySub = sub;
  if (sub === 'book') await refreshBook();
  else if (sub === 'chronicle') state.domainViews.on_this_day = await safeRPC('query.on_this_day', { lang: state.lang });
  else if (sub === 'news') state.domainViews.world_news = await safeRPC('query.world_news', { lang: state.lang });
}

export async function saveAspirationProfile(choices) {
  try {
    const res = await rpc('sim.save_aspiration_profile', { lang: state.lang, choices });
    if (state.domainViews.typology) {
      state.domainViews.typology.aspiration = res;
    } else {
      state.domainViews.typology = await safeRPC('query.typology', { lang: state.lang });
    }
    showToast(state.lang === 'ru' ? 'Цветок желаний сохранён' : 'Aspired flower saved');
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function exportPrintableLifeAlbum() {
  try {
    const album = await rpc('query.life_album', { lang: state.lang });
    const html = buildPrintableLifeAlbumHTML(album, state.lang);
    const fn = `birthseed_life_album_${state.timelineId || 'life'}.pdf`;
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.exportPDF === 'function') {
      const res = await globalThis.birthseedDesktop.exportPDF(fn, html);
      if (res && res.saved) showToast(state.lang === 'ru' ? 'PDF-альбом сохранён' : 'PDF Life Album saved');
      return;
    }
    const iframe = document.createElement('iframe');
    iframe.style.position = 'fixed';
    iframe.style.right = '0';
    iframe.style.bottom = '0';
    iframe.style.width = '0';
    iframe.style.height = '0';
    iframe.style.border = '0';
    document.body.appendChild(iframe);
    const doc = iframe.contentWindow && iframe.contentWindow.document;
    if (doc) {
      doc.open();
      doc.write(html);
      doc.close();
      iframe.contentWindow.focus();
      iframe.contentWindow.print();
    }
    setTimeout(() => iframe.remove(), 1500);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function hydrateLifeSub(sub = state.lifeSub) {
  state.lifeSub = sub;
  const p = { lang: state.lang };
  if (sub === 'profile') {
    const [id, typ, pairs] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.typology', p),
      safeRPC('query.aspiration_pairs', p),
    ]);
    state.domainViews.identity = id;
    state.domainViews.typology = typ;
    state.domainViews.aspiration_pairs = pairs;
  } else if (sub === 'career') {
    const [car, cs, inv, sp] = await Promise.all([
      safeRPC('query.character', p),
      safeRPC('query.creative_studio', p),
      safeRPC('query.inventor_lab', p),
      safeRPC('query.sports_career', p),
    ]);
    state.domainViews.career = car;
    state.domainViews.creative_studio = cs;
    state.domainViews.inventor_lab = inv;
    state.domainViews.sports_career = sp;
  } else if (sub === 'education') {
    const [edu, cred] = await Promise.all([safeRPC('query.education', p), safeRPC('query.credentials', p)]);
    state.domainViews.education = edu;
    state.domainViews.credentials = cred;
  } else if (sub === 'health') {
    const [id, life, subs, ar, sanc] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.lifestyle', p),
      safeRPC('query.subscriptions', p),
      safeRPC('query.agency_rhythm', p),
      safeRPC('query.sanctuary', p),
    ]);
    state.domainViews.identity = id;
    state.domainViews.lifestyle = life;
    state.domainViews.subscriptions = subs;
    state.domainViews.agency_rhythm = ar;
    state.domainViews.sanctuary = sanc;
  } else if (sub === 'housing') {
    const [hs, sanc] = await Promise.all([safeRPC('query.housing', p), safeRPC('query.sanctuary', p)]);
    state.domainViews.housing = hs;
    state.domainViews.sanctuary = sanc;
  } else if (sub === 'benchmarks') {
    const [bm, sc] = await Promise.all([safeRPC('query.benchmarks', p), safeRPC('query.survival_curve', p)]);
    state.domainViews.benchmarks = bm;
    state.domainViews.survival_curve = sc;
  }
  state.dirty.life = false;
}

export async function hydrateMoneySub(sub = state.moneySub) {
  state.moneySub = sub;
  const p = { lang: state.lang };
  if (sub === 'cashflow') {
    const [cf, tx] = await Promise.all([safeRPC('query.cashflow', p), safeRPC('query.tax_breakdown', p)]);
    state.domainViews.cashflow = cf;
    state.domainViews.tax = tx;
  } else if (sub === 'balance') {
    const [bal, ln, traj] = await Promise.all([
      safeRPC('query.balance_sheet', p),
      safeRPC('query.loans', p),
      safeRPC('query.journal_trajectory', p),
    ]);
    state.domainViews.balance = bal;
    state.domainViews.loans = ln;
    if (traj && Array.isArray(traj.items) && traj.items.length) {
      state.historyPts = traj.items.slice(-240).map((pt) => ({
        tick: pt.tick,
        date: pt.date || '',
        nw: Number(pt.net_worth_usd || 0),
        hp: Number(pt.health || 0),
        st: Number(pt.stress || 0),
        income: Number(pt.income_usd || 0),
        expenses: Number(pt.expenses_usd || 0),
        passive: Number(pt.passive_income_usd || 0),
        debt: Number(pt.debt_usd || 0),
      }));
    }
  } else if (sub === 'markets') {
    const [mk, ext] = await Promise.all([safeRPC('query.markets', { lang: state.lang, offset: 0, limit: 60 }), safeRPC('query.markets_extended', p)]);
    state.fullMarkets = mk;
    state.domainViews.markets_ext = ext;
    state.dirty.markets = false;
  } else if (sub === 'businesses') state.domainViews.businesses = await safeRPC('query.businesses', p);
  else if (sub === 'fo') state.domainViews.fo = await safeRPC('query.family_office', p);
  else if (sub === 'ledger') state.domainViews.ledger = await safeRPC('query.sfc_ledger', p);
  else if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    const map = { visa: 'query.planner_visa', city: 'query.planner_city_compare', fire: 'query.planner_tax_fire' };
    state.domainViews[`planner_${pSub}`] = await safeRPC(map[pSub] || map.visa, p);
  }
  state.dirty.money = false;
}

export async function hydrateWorldSub(sub = state.worldSub, isoOverride = '') {
  state.worldSub = sub;
  const p = { lang: state.lang };
  if (sub === 'map' || sub === 'macro') {
    if (!state.worldCountries || state.dirty.world) {
      const [wm, ma] = await Promise.all([safeRPC('query.world_map', p), safeRPC('query.migration_arcs', p)]);
      state.worldCountries = wm;
      state.domainViews.migration_arcs = ma;
      state.dirty.world = false;
    } else if (sub === 'map' && !state.domainViews.migration_arcs) {
      state.domainViews.migration_arcs = await safeRPC('query.migration_arcs', p);
    }
  } else if (sub === 'mobility') {
    const target = isoOverride || state.mapSelectedIso || '';
    const [mob, tr] = await Promise.all([safeRPC('query.mobility', { lang: state.lang, target_iso3: target }), safeRPC('query.travel', p)]);
    state.domainViews.mobility = mob;
    state.domainViews.travel = tr;
  } else if (sub === 'geo') state.domainViews.geo = await safeRPC('query.geopolitics', p);
  else if (sub === 'remit') state.domainViews.remit = await safeRPC('query.remittances', p);
}

export async function hydratePeopleSub(sub = state.peopleSub) {
  state.peopleSub = sub;
  const p = { lang: state.lang };
  if (sub === 'kinship') {
    const [ft, par, eld, fp] = await Promise.all([
      safeRPC('query.family_tree', p),
      safeRPC('query.parenting', p),
      safeRPC('query.elder_care', p),
      safeRPC('query.family_plan', p),
    ]);
    state.domainViews.family_tree = ft;
    state.domainViews.parenting = par;
    state.domainViews.elder_care = eld;
    state.domainViews.family_plan = fp;
  } else if (sub === 'secrets') state.domainViews.secrets = await safeRPC('query.secrets', p);
  else if (sub === 'crime') {
    const [cr, gar, gam] = await Promise.all([
      safeRPC('query.crime_legal', p),
      safeRPC('query.garage', p),
      safeRPC('query.gambling', p),
    ]);
    state.domainViews.crime = cr;
    state.domainViews.garage = gar;
    state.domainViews.gambling = gam;
  } else if (sub === 'civic') state.domainViews.civic = await safeRPC('query.civic_office', p);
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    state.domainViews.items = it;
    state.domainViews.garage = gar;
  } else if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    if (lSub === 'estate') state.domainViews.estate = await safeRPC('query.estate', p);
    else if (lSub === 'hof') {
      const vOff = Number(state.villagePage || 0) * 36;
      const [hof, hofSum, grain, tw] = await Promise.all([
        safeRPC('query.hall_of_fame', { limit: 30 }),
        safeRPC('query.hall_of_fame_summary', { limit: 50 }),
        safeRPC('query.my_grain', { lang: state.lang, offset: vOff, limit: 36 }),
        safeRPC('query.trophy_wall', p),
      ]);
      state.domainViews.legacy_hof = hof;
      state.domainViews.hof_summary = hofSum;
      state.domainViews.my_grain = grain;
      state.domainViews.trophy_wall = tw;
    } else if (lSub === 'bucket') state.domainViews.legacy_bucket = await safeRPC('query.bucket_list', p);
    else {
      const [ret, mp] = await Promise.all([safeRPC('query.retirement', p), safeRPC('query.multi_country_pensions', p)]);
      state.domainViews.legacy_retirement = ret;
      state.domainViews.multi_country_pensions = mp;
    }
  }
  state.dirty.people = false;
}

export async function hydrateActiveTab() {
  if (state.activeTab === 'story') await hydrateStorySub(state.storySub);
  else if (state.activeTab === 'life') await hydrateLifeSub(state.lifeSub);
  else if (state.activeTab === 'money') await hydrateMoneySub(state.moneySub);
  else if (state.activeTab === 'world') await hydrateWorldSub(state.worldSub);
  else if (state.activeTab === 'people') await hydratePeopleSub(state.peopleSub);
}

export async function refreshBundle() {
  if (state.refreshPromise) return state.refreshPromise;
  state.refreshPromise = (async () => {
    const needCountries = state.activeTab === 'world';
    const b = await rpc('query.workstation_bundle', {
      lang: state.lang,
      include_countries: needCountries,
      markets_limit: state.activeTab === 'money' && state.moneySub === 'markets' ? 60 : 5,
    });
    state.bundle = b;
    if (needCountries && Array.isArray(b.countries)) {
      state.worldCountries = b.countries;
      state.dirty.world = false;
    }
    if (b && b.overview) {
      const ov = b.overview;
      recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
    }
    await hydrateActiveTab();
    renderAll();
  })();
  try { await state.refreshPromise; } finally { state.refreshPromise = null; }
}

export async function resync() {
  const res = await rpc('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || state.timelineId;
  state.bundle = res.workstation;
  if (res.workstation && Array.isArray(res.workstation.markets)) state.fullMarkets = res.workstation.markets;
  if (res.workstation && Array.isArray(res.workstation.countries)) state.worldCountries = res.workstation.countries;
  markTabsDirty();
  if (res.workstation && res.workstation.overview) {
    const ov = res.workstation.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
  await Promise.all([hydrateActiveTab(), refreshAutopilotStatus()]);
  renderAll();
}

export function handleTickDeltaPush(delta) {
  const action = classifyTickDeltaPush(delta, state.headSeq, state.advanceInFlight);
  if (action === 'skip') return;
  if (action === 'resync') { resync().catch(() => {}); return; }
  state.headSeq = delta.to_seq || state.headSeq;
  recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
  markTabsDirty();
  refreshBundle().catch(() => {});
}

export async function previewSelectedCommand() {
  if (!state.selectedCmd) return;
  let payload = {};
  try {
    payload = JSON.parse($('cmd-payload').value || '{}');
  } catch (e) {
    renderStructuredPreview({ valid: false, error: `Invalid JSON: ${e.message}` });
    return;
  }
  try {
    const prev = await rpc('sim.preview', { lang: state.lang, type: state.selectedCmd, payload });
    renderStructuredPreview(prev);
  } catch (e) {
    renderStructuredPreview({ valid: false, error: e.message });
  }
}

export async function applyCommand(type, payload) {
  try {
    const res = await rpc('sim.apply', {
      timeline_id: state.timelineId,
      expected_seq: state.headSeq,
      idempotency_key: uuidKey(),
      type,
      payload,
    });
    state.headSeq = res.head_seq || state.headSeq;
    markTabsDirty();
    await refreshBundle();
    showToast(`${state.lang === 'ru' ? 'Выполнено' : 'Applied'}: ${type.replace(/^modern:cmd:/, '').replace(/_/g, ' ')}`);
  } catch (e) {
    if (e.code === -32004) await resync();
    showToast(e.message, true);
  }
}

export async function resolveInterrupt(intrId, choiceId) {
  await applyCommand('resolve_interrupt', { interrupt_id: intrId, choice_id: choiceId });
}

export async function advanceTicks(ticks) {
  if (state.advanceInFlight) return;
  state.advanceInFlight = true;
  try {
    const delta = await rpc('sim.advance', {
      timeline_id: state.timelineId,
      expected_seq: state.headSeq,
      idempotency_key: uuidKey(),
      ticks,
    });
    state.headSeq = delta.to_seq || state.headSeq;
    recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
    markTabsDirty();
    await refreshBundle();
    if (delta.stopped_by_interrupt) showToast(t('intr.required'));
  } catch (e) {
    stopAutoPlay();
    if (e.code === -32004) await resync();
    showToast(e.message, true);
  } finally {
    state.advanceInFlight = false;
  }
}

export async function loadTimeline(id) {
  try {
    stopAutoPlay();
    state.historyPts = [];
    state.deathShownTick = -1;
    const res = await rpc('timeline.load', { timeline_id: id });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    const dlg = $('dlg-timelines');
    if (dlg && dlg.open) dlg.close();
    showToast(`Switched to branch: ${id}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function runTimelineDiff() {
  const a = $('diff-branch-a') && $('diff-branch-a').value;
  const b = $('diff-branch-b') && $('diff-branch-b').value;
  if (!a || !b) return;
  try {
    const diff = await rpc('timeline.diff', { branch_a: a, branch_b: b, lang: state.lang });
    renderTimelineDiff(diff);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function forkActive(name) {
  try {
    const res = await rpc('timeline.fork', { name: name || '' });
    showToast(`Forked branch: ${res.name} (${res.id})`);
    await refreshBundle();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function createTimeline() {
  const name = $('new-name-input').value.trim();
  const sc = $('new-scenario-select').value;
  const launch = sc ? { mode: 'scenario', scenario_id: sc } : { mode: 'random_birth' };
  try {
    stopAutoPlay();
    state.historyPts = [];
    state.deathShownTick = -1;
    const res = await rpc('timeline.create', { name, launch });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    $('dlg-timelines').close();
    showToast(`Created life: ${res.timeline_id}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function startDemoPreset(presetSlug) {
  const map = {
    age35: { mode: 'custom_birth', quick_start_preset: 'age35_mid_family', label: 'Age 35 · Mid-Career & Family' },
    age25: { mode: 'custom_birth', quick_start_preset: 'age25_early_career', label: 'Age 25 · Early Career' },
    age18: { mode: 'custom_birth', quick_start_preset: 'age18_uni_trade', label: 'Age 18 · University' },
    birth: { mode: 'random_birth', quick_start_preset: '', label: 'Age 0 · Classic Birth' },
  };
  const cfg = map[presetSlug] || map.age35;
  try {
    stopAutoPlay();
    state.historyPts = [];
    state.deathShownTick = -1;
    const res = await rpc('timeline.create', {
      name: cfg.label,
      launch: { mode: cfg.mode, quick_start_preset: cfg.quick_start_preset },
    });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    showToast(`Started ${cfg.label}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function refreshWeeklyChallenge() {
  try {
    const wk = await rpc('challenge.weekly', {});
    const info = $('weekly-challenge-info');
    if (info && wk) info.textContent = `${wk.week_id} · ${wk.title} · Code: ${wk.code}`;
  } catch { /* ignore */ }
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
    markTabsDirty();
    const dlg = $('dlg-timelines');
    if (dlg && dlg.open) dlg.close();
    showToast(code ? `Started challenge ${code}` : 'Started weekly challenge');
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(e.message, true);
  }
}

export function applyContentFilterUI() {
  const isClassroom = state.contentFilter === 'classroom';
  const crimeBtn = document.querySelector('[data-people-sub="crime"]');
  if (crimeBtn) crimeBtn.classList.toggle('hidden', isClassroom);
  if (isClassroom && state.activeTab === 'people' && state.peopleSub === 'crime') {
    state.peopleSub = 'kinship';
  }
}

export async function savePrefs(next) {
  try {
    const prevLang = state.lang;
    const prefs = await rpc('session.set_prefs', next);
    state.lang = prefs.lang || state.lang;
    state.displayCurrency = prefs.display_currency || state.displayCurrency;
    state.displayPriceBasis = prefs.display_price_basis || state.displayPriceBasis || 'nominal';
    state.units = prefs.units || state.units;
    state.contentFilter = prefs.content_filter || state.contentFilter || 'standard';
    if (typeof prefs.leave_out_frightening_scenes === 'boolean') state.leaveOutFrightening = prefs.leave_out_frightening_scenes;
    if (typeof prefs.pause_and_reflect === 'boolean') state.pauseAndReflect = prefs.pause_and_reflect;
    if (typeof prefs.hide_decision_cards_auto === 'boolean') state.hideDecisionCardsAuto = prefs.hide_decision_cards_auto;
    if (prefs.default_play_speed) state.playSpeed = prefs.default_play_speed;
    if (prefs.font_scale) applyFontScale(prefs.font_scale);
    if (typeof prefs.tutorial_completed === 'boolean') state.tutorialCompleted = prefs.tutorial_completed;
    if (typeof prefs.tutorial_hints_enabled === 'boolean') state.tutorialHintsEnabled = prefs.tutorial_hints_enabled;
    if (typeof prefs.audio_enabled === 'boolean') state.audioEnabled = prefs.audio_enabled;
    if (typeof prefs.master_volume === 'number') state.masterVolume = prefs.master_volume;
    if (typeof prefs.music_volume === 'number') state.musicVolume = prefs.music_volume;
    if (typeof prefs.sfx_volume === 'number') state.sfxVolume = prefs.sfx_volume;
    audioEngine.setConfig({
      enabled: state.audioEnabled,
      masterVolume: state.masterVolume,
      musicVolume: state.musicVolume,
      sfxVolume: state.sfxVolume,
      playSpeed: state.playSpeed,
    });
    applyContentFilterUI();
    setTheme(prefs.theme || state.theme);
    if (state.lang !== prevLang) {
      await refreshLocaleCatalog();
      const cat = await rpc('commands.catalog', { lang: state.lang });
      state.commands = (cat && cat.commands) || state.commands;
      renderCommandCatalog(($('cmd-search') && $('cmd-search').value) || '', previewSelectedCommand);
    }
    await resync();
  } catch (e) {
    showToast(e.message, true);
  }
}

const LEGACY_TAB_MAP = {
  book: ['story', 'book'],
  chronicle: ['story', 'chronicle'],
  markets: ['money', 'markets'],
  world: ['world', 'map'],
  life: ['life', 'profile'],
  capital: ['money', 'fo'],
  power: ['people', 'secrets'],
  planners: ['money', 'planners'],
  legacy: ['people', 'legacy'],
};

export function switchCenterTab(tab, subOverride = '') {
  let targetTab = tab;
  let sub = subOverride;
  if (LEGACY_TAB_MAP[tab]) {
    [targetTab, sub] = LEGACY_TAB_MAP[tab];
    if (subOverride) sub = subOverride;
  }
  if (!['story', 'life', 'money', 'world', 'people'].includes(targetTab)) targetTab = 'story';
  state.activeTab = targetTab;
  if (sub) {
    if (targetTab === 'story') state.storySub = sub;
    else if (targetTab === 'life') state.lifeSub = sub;
    else if (targetTab === 'money') state.moneySub = sub;
    else if (targetTab === 'world') state.worldSub = sub;
    else if (targetTab === 'people') state.peopleSub = sub;
  }
  document.querySelectorAll('#primary-tablist .center-tab').forEach((b) => {
    const on = b.dataset.tab === targetTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
    b.setAttribute('tabindex', on ? '0' : '-1');
  });
  ['story', 'life', 'money', 'world', 'people'].forEach((k) => {
    const p = $(`panel-${k}`);
    if (p) p.classList.toggle('hidden', k !== targetTab);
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
    onTogglePack: async (packId) => togglePackID(packId),
    onStudioContextChange: async () => refreshStudioNamePool(),
  };
}

function collectStudioLaunchPayload() {
  const mode = state.launchMode || 'custom_birth';
  const ironman = Boolean($('launch-ironman-chk') && $('launch-ironman-chk').checked);
  const launch = { mode, ironman };
  const birthEra = (($('launch-birth-era') && $('launch-birth-era').value) || '').trim();
  if (birthEra) launch.birth_era = birthEra;
  if (mode === 'random_birth') {
    launch.birth_region = state.launchRegion || 'whole_world';
  } else if (mode === 'custom_birth') {
    launch.city_def_id = state.launchCityId || '';
    launch.country_iso3 = state.launchCountryIso3 || '';
    launch.family_wealth_class = ($('launch-family-class') && $('launch-family-class').value) || '';
    launch.biological_sex = ($('launch-bio-sex') && $('launch-bio-sex').value) || '';
    launch.gender_identity = ($('launch-gender') && $('launch-gender').value) || '';
    launch.romantic_orientation = ($('launch-orientation') && $('launch-orientation').value) || '';
    launch.quick_start_preset = ($('launch-quick-start') && $('launch-quick-start').value) || '';
    launch.ethnicity_override = ($('launch-ethnicity') && $('launch-ethnicity').value) || '';
    launch.secondary_ethnicity_override = ($('launch-secondary-ethnicity') && $('launch-secondary-ethnicity').value) || '';
    launch.religion_override = ($('launch-religion') && $('launch-religion').value) || '';
    launch.religiosity_override = ($('launch-religiosity') && $('launch-religiosity').value) || '';
    launch.family_structure = ($('launch-family-structure') && $('launch-family-structure').value) || '';
    launch.multiple_birth_mode = ($('launch-multiple-birth') && $('launch-multiple-birth').value) || '';
    launch.social_stratum_override = ($('launch-social-stratum') && $('launch-social-stratum').value) || '';
    launch.traditional_livelihood_override = ($('launch-livelihood') && $('launch-livelihood').value) || '';
    launch.birth_registered_override = ($('launch-birth-reg') && $('launch-birth-reg').value) || '';
    launch.banking_tier_override = ($('launch-banking-tier') && $('launch-banking-tier').value) || '';
    launch.disability_override = ($('launch-disability') && $('launch-disability').value) || '';
    const bmVal = Number(($('launch-birth-month') && $('launch-birth-month').value) || 0);
    if (bmVal >= 1 && bmVal <= 12) launch.birth_month = bmVal;
    const givenEN = (($('launch-given-en') && $('launch-given-en').value) || '').trim();
    const patEN = (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim();
    const sur1EN = (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim();
    const sur2EN = (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim();
    if (givenEN) launch.custom_given_en = givenEN;
    if (state.studioGivenRU && givenEN === state.studioGivenEN) launch.custom_given_ru = state.studioGivenRU;
    if (patEN) launch.custom_patronymic_en = patEN;
    if (state.studioPatronymRU && patEN === state.studioPatronymEN) launch.custom_patronymic_ru = state.studioPatronymRU;
    if (sur1EN) launch.custom_surname1_en = sur1EN;
    if (state.studioSurname1RU && sur1EN === state.studioSurname1EN) launch.custom_surname1_ru = state.studioSurname1RU;
    if (sur2EN) launch.custom_surname2_en = sur2EN;
    if (state.studioSurname2RU && sur2EN === state.studioSurname2EN) launch.custom_surname2_ru = state.studioSurname2RU;
    const studioMode = ($('launch-studio-mode') && $('launch-studio-mode').value) || '';
    if (studioMode) {
      launch.studio_mode = studioMode;
      launch.innate_intellect = Number(($('launch-attr-int') && $('launch-attr-int').value) || 10);
      launch.innate_physique = Number(($('launch-attr-phy') && $('launch-attr-phy').value) || 10);
      launch.innate_charisma = Number(($('launch-attr-cha') && $('launch-attr-cha').value) || 10);
      launch.innate_willpower = Number(($('launch-attr-wil') && $('launch-attr-wil').value) || 10);
      launch.innate_luck = Number(($('launch-attr-luk') && $('launch-attr-luk').value) || 10);
    }
    const ageVal = Number(($('launch-age-input') && $('launch-age-input').value) || 0);
    if (ageVal > 0) launch.starting_age = ageVal;
    const cashMajor = Number(($('launch-cash-input') && $('launch-cash-input').value) || 0);
    if (cashMajor > 0) launch.starting_cash_minor = String(Math.round(cashMajor * 100));
  } else if (mode === 'scenario') {
    launch.scenario_id = state.launchScenarioId || '';
  }
  return launch;
}

function applyLaunchDTOToStudioForm(dto) {
  if (!dto) return;
  const setVal = (id, val) => {
    const el = $(id);
    if (el && val !== undefined && val !== null) el.value = String(val);
  };
  if (dto.country_iso3) state.launchCountryIso3 = dto.country_iso3;
  if (dto.city_def_id) state.launchCityId = dto.city_def_id;
  setVal('launch-family-class', dto.family_wealth_class || '');
  setVal('launch-bio-sex', dto.biological_sex || '');
  setVal('launch-gender', dto.gender_identity || '');
  setVal('launch-orientation', dto.romantic_orientation || '');
  setVal('launch-quick-start', dto.quick_start_preset || '');
  setVal('launch-birth-era', dto.birth_era || '2026');
  setVal('launch-birth-month', dto.birth_month ? String(dto.birth_month) : '');
  setVal('launch-ethnicity', dto.ethnicity_override || '');
  setVal('launch-secondary-ethnicity', dto.secondary_ethnicity_override || '');
  setVal('launch-religion', dto.religion_override || '');
  setVal('launch-religiosity', dto.religiosity_override || '');
  setVal('launch-family-structure', dto.family_structure || 'two_parents');
  setVal('launch-multiple-birth', dto.multiple_birth_mode || '');
  setVal('launch-social-stratum', dto.social_stratum_override || '');
  setVal('launch-livelihood', dto.traditional_livelihood_override || '');
  setVal('launch-birth-reg', dto.birth_registered_override || '');
  setVal('launch-banking-tier', dto.banking_tier_override || '');
  setVal('launch-disability', dto.disability_override || '');
  setVal('launch-given-en', dto.custom_given_en || '');
  setVal('launch-patronym-en', dto.custom_patronymic_en || '');
  setVal('launch-surname1-en', dto.custom_surname1_en || '');
  setVal('launch-surname2-en', dto.custom_surname2_en || '');
  setVal('launch-age-input', dto.starting_age || 0);
  if (dto.starting_cash_minor) {
    setVal('launch-cash-input', Math.round(Number(dto.starting_cash_minor) / 100));
  }
  setVal('launch-studio-mode', dto.studio_mode || '');
  setVal('launch-attr-int', dto.innate_intellect || 10);
  setVal('launch-attr-phy', dto.innate_physique || 10);
  setVal('launch-attr-cha', dto.innate_charisma || 10);
  setVal('launch-attr-wil', dto.innate_willpower || 10);
  setVal('launch-attr-luk', dto.innate_luck || 10);
  if ($('launch-ironman-chk')) $('launch-ironman-chk').checked = Boolean(dto.ironman);
  renderStudioAttributeSummary();
}

export async function refreshStudioNamePool(customSeed) {
  try {
    const req = {
      lang: state.lang,
      iso3: state.launchCountryIso3 || 'USA',
      city_def_id: state.launchCityId || '',
      ethnicity_id: ($('launch-ethnicity') && $('launch-ethnicity').value) || '',
      religion_id: ($('launch-religion') && $('launch-religion').value) || '',
      biological_sex: ($('launch-bio-sex') && $('launch-bio-sex').value) || 'female',
      birth_era: ($('launch-birth-era') && $('launch-birth-era').value) || '2026',
      limit: 50,
      seed: customSeed || (216000 + state.studioRollSeq),
      preview_given_en: (($('launch-given-en') && $('launch-given-en').value) || '').trim(),
      preview_given_ru: (state.studioGivenRU && (($('launch-given-en') && $('launch-given-en').value) || '').trim() === state.studioGivenEN) ? state.studioGivenRU : '',
      preview_patronym_en: (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim(),
      preview_patronym_ru: (state.studioPatronymRU && (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim() === state.studioPatronymEN) ? state.studioPatronymRU : '',
      preview_surname1_en: (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim(),
      preview_surname1_ru: (state.studioSurname1RU && (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim() === state.studioSurname1EN) ? state.studioSurname1RU : '',
      preview_surname2_en: (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim(),
      preview_surname2_ru: (state.studioSurname2RU && (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim() === state.studioSurname2EN) ? state.studioSurname2RU : '',
    };
    const res = await rpc('query.name_pool', req);
    state.studioNamePool = res;
    renderStudioPreview(res);
    return res;
  } catch {
    return null;
  }
}

export async function rollStudioName(part = 'full') {
  state.studioRollSeq = (state.studioRollSeq || 1) + 1;
  const rollSeed = (Date.now() & 0xfffffff) + state.studioRollSeq * 97;
  const res = await refreshStudioNamePool(rollSeed);
  if (!res) return;
  if (part === 'given' || part === 'full') {
    if ($('launch-given-en')) $('launch-given-en').value = res.rolled_given_en || '';
    state.studioGivenEN = res.rolled_given_en || '';
    state.studioGivenRU = res.rolled_given_ru || '';
  }
  if (part === 'surname' || part === 'full') {
    if ($('launch-surname1-en')) $('launch-surname1-en').value = res.rolled_surname1_en || '';
    if ($('launch-surname2-en')) $('launch-surname2-en').value = res.rolled_surname2_en || '';
    state.studioSurname1EN = res.rolled_surname1_en || '';
    state.studioSurname1RU = res.rolled_surname1_ru || '';
    state.studioSurname2EN = res.rolled_surname2_en || '';
    state.studioSurname2RU = res.rolled_surname2_ru || '';
  }
  if (part === 'full' && $('launch-patronym-en')) {
    $('launch-patronym-en').value = res.rolled_patronym_en || '';
    state.studioPatronymEN = res.rolled_patronym_en || '';
    state.studioPatronymRU = res.rolled_patronym_ru || '';
  }
  await refreshStudioNamePool(rollSeed);
}

export async function triggerWildcardRoll() {
  try {
    state.studioRollSeq = (state.studioRollSeq || 1) + 1;
    const res = await rpc('query.wildcard_roll', {
      lang: state.lang,
      seed: (Date.now() & 0xfffffff) + state.studioRollSeq * 131,
    });
    if (!res || !res.launch) return;
    state.launchMode = 'custom_birth';
    applyLaunchDTOToStudioForm(res.launch);
    const noteEl = $('studio-wildcard-note');
    if (noteEl) {
      noteEl.textContent = state.lang === 'ru' ? (res.premise_ru || res.premise_en || '') : (res.premise_en || '');
    }
    await refreshStudioNamePool(res.seed);
    renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
    showToast(state.lang === 'ru' ? `Случайный сюжет: ${res.full_name_ru || res.full_name_en}` : `Wildcard: ${res.full_name_en}`);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function saveStudioPreset() {
  const nameInp = $('studio-preset-name');
  const name = ((nameInp && nameInp.value) || '').trim();
  if (!name) {
    showToast(state.lang === 'ru' ? 'Введите название пресета.' : 'Enter a preset name first.', true);
    return;
  }
  try {
    const launch = collectStudioLaunchPayload();
    launch.mode = 'custom_birth';
    const res = await rpc('presets.save', { name, launch });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
    if (nameInp) nameInp.value = '';
    showToast(state.lang === 'ru' ? `Пресет сохранён: ${name}` : `Saved preset: ${name}`);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function selectStudioPreset(presetId) {
  if (!presetId) return;
  const found = (state.studioPresets || []).find((p) => p.id === presetId);
  if (!found || !found.launch) return;
  applyLaunchDTOToStudioForm(found.launch);
  await refreshStudioNamePool();
  renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  showToast(state.lang === 'ru' ? `Загружен пресет: ${found.name}` : `Loaded preset: ${found.name}`);
}

export async function deleteStudioPreset() {
  const sel = $('studio-preset-select');
  const id = (sel && sel.value) || '';
  if (!id) {
    showToast(state.lang === 'ru' ? 'Выберите пресет для удаления.' : 'Select a preset to delete.', true);
    return;
  }
  try {
    const res = await rpc('presets.delete', { id });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
    showToast(state.lang === 'ru' ? 'Пресет удалён.' : 'Preset deleted.');
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function openLaunchModal() {
  const dlg = $('dlg-launch');
  if (dlg && !dlg.open) dlg.showModal();
  const q = ($('launch-city-search') && $('launch-city-search').value) || '';
  try {
    const [cat, packs, wk, presetsRes] = await Promise.all([
      rpc('query.launch_catalog', { lang: state.lang, query: q, limit: 40 }),
      rpc('packs.list', {}),
      rpc('challenge.weekly', {}),
      rpc('presets.list', {}).catch(() => ({ presets: [] })),
    ]);
    state.launchCatalog = cat;
    state.packsInfo = packs;
    state.weeklySummary = wk;
    state.studioPresets = (presetsRes && presetsRes.presets) || [];
    if (!state.launchCityId && cat && cat.cities && cat.cities.length) {
      state.launchCityId = cat.cities[0].city_id;
      state.launchCountryIso3 = cat.cities[0].country_iso3;
    }
    if (!state.launchScenarioId && cat && cat.scenarios && cat.scenarios.length) {
      state.launchScenarioId = cat.scenarios[0].id;
    }
    renderLaunchModal(cat, packs, wk, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
    await refreshStudioNamePool();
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
    const launch = collectStudioLaunchPayload();
    let name = 'New Life';
    if (mode === 'random_birth') {
      name = `Random (${launch.birth_region})`;
    } else if (mode === 'custom_birth') {
      name = launch.custom_given_en
        ? `${launch.custom_given_en}${launch.custom_surname1_en ? ` ${launch.custom_surname1_en}` : ''}`
        : (launch.country_iso3 ? `Studio (${launch.country_iso3})` : 'Custom Birth Studio');
    } else if (mode === 'scenario') {
      name = `Scenario: ${launch.scenario_id}`;
    }
    const res = await rpc('timeline.create', { name, seed, launch });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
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
    if (rep.ok) showToast(`Pack validation OK (${(rep.order || []).join(', ')})`);
    else showToast(`Pack validation found ${(rep.diagnostics || []).length} issue(s)`, true);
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
    showToast(`Exported deterministic replay (${state.timelineId})`);
  } catch (e) {
    showToast(e.message, true);
  }
}

export async function verifyReplayJSON(rawText) {
  try {
    const parsed = JSON.parse(rawText);
    const rep = await rpc('replay.verify', { bundle: parsed });
    renderReplayVerifyReport(rep);
    showToast(rep.verified ? 'Replay verified bit-exact' : `Replay mismatch: ${rep.error || 'failed'}`, !rep.verified);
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
