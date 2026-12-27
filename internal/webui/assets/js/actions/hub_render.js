/* Actions Hub, Chronicle Bookmarks, Main Render Orchestration & Death Dialog */

import {
  state,
  UI_COPY,
  $,
  showToast,
  resetTimelineCaches,
  updateNotificationBadge,
  persistLocalBookmarks,
} from '../state.js';
import {
  mergeChronicleUnique,
  formatRPCError,
} from '../format.js';
import { rpc } from '../rpc.js';
import { audioEngine } from '../audio_engine.js';
import { evaluateCoachingTip } from '../tutorial.js';
import { t } from '../i18n_ui.js';
import { submitModalCommand } from '../ui_kit.js';
import { registerActions } from './bus.js';
import {
  renderHUDAndDossier,
  renderTrajectorySVG,
  renderMiniMarkets,
  renderVitals,
  renderVitalsModal,
  renderRegimeBanner,
} from '../render_hud.js';
import {
  renderInterrupts,
  renderChronicle,
  renderStoryGroup,
  renderLifeGroup,
  renderMoneyGroup,
  renderWorldGroup,
  renderPeopleGroup,
  renderDeathModal,
} from '../render_center.js';
import {
  renderKinship,
  renderTimelines,
  renderOpportunities,
  renderScenarioOptions,
  renderCommandCatalog,
  renderStructuredPreview,
  renderDynamicSettingsOptions,
  renderActiveProcesses,
  renderNotificationsDrawer,
  setNotificationHandlers,
} from '../render_panels.js';
import { applyUIVisibility, trackCompletedActiveProcesses, stopAutoPlay } from './visibility_playback.js';
import { applyLocalizedChromeLabels, renderPlannedQueue } from './chrome_l10n.js';
import {
  safeRPC,
  hydrateActiveTab,
  hydrateLifeSub,
  hydratePeopleSub,
  hydrateWorldSub,
  refreshBundle,
  resync,
  saveAspirationProfile,
  exportPrintableLifeAlbum,
} from './hydration.js';
import {
  previewSelectedCommand,
  applyCommand,
  cancelQueuedAction,
  refreshEducationOptions,
  refreshPropertyQuote,
  reopenInterrupt,
  resolveInterrupt,
  loadTimeline,
  forkActive,
  switchCenterTab,
} from './commands.js';
import { openLaunchModal } from './launch_packs.js';
import {
  openBusinessLaunchModal,
  openBusinessLeversModal,
  openVitalsModal,
  openIdentityModal,
} from './modals_business.js';
import {
  navigateRouteTab,
  openPersonDossier,
  openWorldRelocateModal,
  openWorldCityCompareModal,
  openWorldTripModal,
  openWorldLangCourseModal,
  openWorldStudyAbroadModal,
  openFireModal,
  openFamilyPlanningFlow,
} from './intents_routing.js';

export async function refreshLocaleCatalog() {
  try {
    const cat = await rpc('locale.catalog', { lang: state.lang });
    state.localeCatalog = (cat && (cat.strings || cat.messages)) || {};
  } catch {
    state.localeCatalog = {};
  }
}

export async function refreshActionsHub() {
  try {
    const [hub, cat] = await Promise.all([
      safeRPC('query.actions_hub', { lang: state.lang }),
      safeRPC('commands.catalog', { lang: state.lang }),
    ]);
    if (hub) {
      state.actionsHubData = hub;
      state.actionsHubSeq = state.headSeq;
      state.actionsHubLang = state.lang;
    }
    if (cat && Array.isArray(cat.commands)) state.commands = cat.commands;
  } catch { /* ignore */ }
}

let actionsHubInFlight = null;

export async function refreshActionsHubIfStale(force = false) {
  if (!force && state.actionsHubData && state.actionsHubSeq === state.headSeq && state.actionsHubLang === state.lang) {
    return;
  }
  if (actionsHubInFlight) return actionsHubInFlight;
  actionsHubInFlight = (async () => {
    try {
      const hub = await safeRPC('query.actions_hub', { lang: state.lang });
      if (hub) {
        state.actionsHubData = hub;
        state.actionsHubSeq = state.headSeq;
        state.actionsHubLang = state.lang;
      }
    } catch { /* ignore */ }
  })();
  try { await actionsHubInFlight; } finally { actionsHubInFlight = null; }
}

export async function openActionInHub(cmdType = '') {
  stopAutoPlay(false);
  const dlg = $('dlg-actions');
  if (dlg && !dlg.open) dlg.showModal();
  await refreshActionsHub();
  const search = $('cmd-search');
  if (cmdType) {
    state.selectedCmd = cmdType;
    state.actionsHubCategory = 'all';
    if (search) search.value = '';
    // If target command is locked, show locked so user sees why
    const hubItem = state.actionsHubData && Array.isArray(state.actionsHubData.items)
      ? state.actionsHubData.items.find((i) => i.cmd_type === cmdType)
      : null;
    if (hubItem && !hubItem.available) state.actionsHubShowLocked = true;
  }
  renderCommandCatalog((search && search.value) || '', previewSelectedCommand);
  if (cmdType) {
    const hit = document.querySelector(`.cmd-item[data-cmd="${cmdType}"]`);
    if (hit) hit.click();
    else {
      const cmdObj = (state.commands || []).find((c) => c.type === cmdType);
      if (cmdObj) {
        if ($('cmd-selected-title')) $('cmd-selected-title').textContent = cmdObj.title || cmdType;
        previewSelectedCommand();
      }
    }
  } else if (search) {
    search.focus();
  }
}

export async function toggleChronicleBookmark(seq) {
  const numSeq = Number(seq || 0);
  if (!numSeq) return;
  if (state.bookmarkedSeqs.has(numSeq)) state.bookmarkedSeqs.delete(numSeq);
  else state.bookmarkedSeqs.add(numSeq);
  persistLocalBookmarks(state.bookmarkedSeqs);
  if (state.bundle && state.bundle.overview) {
    const cur = new Set(Array.isArray(state.bundle.overview.starred_chronicle_seqs) ? state.bundle.overview.starred_chronicle_seqs : []);
    if (state.bookmarkedSeqs.has(numSeq)) cur.add(numSeq);
    else cur.delete(numSeq);
    state.bundle.overview.starred_chronicle_seqs = Array.from(cur);
  }
  renderChronicle((state.bundle && state.bundle.chronicle) || []);
  // Sync with backend silently
  await applyCommand('toggle_star_chronicle', { seq: numSeq }, { silentToast: true, skipRefresh: true });
}

export async function loadMoreChronicle() {
  if (state.chronLoadingMore || state.chronExhausted || !state.bundle) return;
  if (!state.chronicleBefore || state.chronicleBefore <= 1) {
    state.chronExhausted = true;
    renderChronicle(state.bundle.chronicle || []);
    return;
  }
  state.chronLoadingMore = true;
  renderChronicle(state.bundle.chronicle || []);
  try {
    const page = await rpc('query.chronicle', { lang: state.lang, before_seq: state.chronicleBefore, limit: 40 });
    if (page && Array.isArray(page.entries) && page.entries.length > 0) {
      const prevLen = (state.bundle.chronicle || []).length;
      state.bundle.chronicle = mergeChronicleUnique(page.entries, state.bundle.chronicle || []);
      if (state.bundle.chronicle.length === prevLen) state.chronExhausted = true;
    } else {
      state.chronExhausted = true;
    }
  } catch {
    state.chronExhausted = true;
  } finally {
    state.chronLoadingMore = false;
    renderChronicle((state.bundle && state.bundle.chronicle) || []);
  }
}
let lastCenterRenderAt = 0;

export function renderAll(opts = {}) {
  if (!state.bundle) return;
  const b = state.bundle;
  const ov = b.overview || {};
  const pf = b.portfolio || {};
  const copy = UI_COPY[state.lang] || UI_COPY.en;

  // Sync backend starred seqs into local Set
  if (Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => state.bookmarkedSeqs.add(Number(s)));
  }

  applyLocalizedChromeLabels();
  applyUIVisibility(b.ui_visibility);
  trackCompletedActiveProcesses(b);
  updateNotificationBadge();

  const settingsDlg = $('dlg-settings');
  if (!settingsDlg || !settingsDlg.open) {
    renderDynamicSettingsOptions();
  }

  renderHUDAndDossier(ov, pf);
  renderRegimeBanner(b, navigateRouteTab);
  renderActiveProcesses(b.active_processes || [], {
    onJump: (route) => {
      if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
      navigateRouteTab(route);
    },
    onCancel: async (proc) => {
      if (proc && proc.cancel_cmd) {
        await applyCommand(proc.cancel_cmd, proc.cancel_payload || {}, { immediate: true });
      }
    },
  });
  renderPlannedQueue(b.planned_actions || [], {
    onCancel: (id) => cancelQueuedAction(id),
  });
  setNotificationHandlers({ onOppAction: handleOpportunityAction, onReopenDecision: reopenInterrupt });
  if ($('notif-drawer') && !$('notif-drawer').classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
  audioEngine.updateSimState({ ageYears: ov.age_years, alive: ov.alive, stress: ov.stress, iso3: ov.country_iso3 });
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed || 1}x`;

  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt, (name) => forkActive(name));
  renderVitals(b.vital_status || {}, applyCommand, (tab) => openVitalsModal(tab));
  if ($('dlg-vitals') && $('dlg-vitals').open) {
    renderVitalsModal(b.vital_status || {}, ov, applyCommand);
  }
  renderKinship(b.contacts || [], copy, openPersonDossier);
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

  // AUD-18 #4: Throttle heavy center-pane DOM rebuilds at 8x/16x autoplay while preserving scroll position & open inputs!
  const now = Date.now();
  const isFastAutoplay = Boolean(state.playing && Number(state.playSpeed || 1) >= 8 && !opts.forceCenter);
  const centerEl = document.querySelector('.center-scroll');
  const activeInputInCenter = Boolean(
    centerEl && document.activeElement && centerEl.contains(document.activeElement)
    && ['INPUT', 'SELECT', 'TEXTAREA'].includes(document.activeElement.tagName),
  );
  if (isFastAutoplay && (activeInputInCenter || now - lastCenterRenderAt < 140)) {
    if (ov.alive === false && state.deathShownTick !== ov.tick) {
      state.deathShownTick = ov.tick;
      stopAutoPlay(false);
      openDeathDialog();
    }
    return;
  }
  lastCenterRenderAt = now;
  const savedScrollTop = centerEl ? centerEl.scrollTop : 0;

  if (state.activeTab === 'story') {
    renderStoryGroup(b.timelines || [], state.domainViews.world_news);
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
      property_quote: state.propQuoteData,
      benchmarks: state.domainViews.benchmarks,
      survival_curve: state.domainViews.survival_curve,
    }, applyCommand, openActionInHub, {
      onSaveAspiration: saveAspirationProfile,
      onExportAlbum: exportPrintableLifeAlbum,
      onRefreshEducation: refreshEducationOptions,
      onRefreshPropertyQuote: refreshPropertyQuote,
      onOpenIdentity: openIdentityModal,
      onOpenLifestyle: () => switchCenterTab('life', 'lifestyle'),
    });
  } else if (state.activeTab === 'money') {
    renderMoneyGroup(state.moneySub, pf, state.fullMarkets || b.markets || [], {
      cashflow: state.domainViews.cashflow,
      tax: state.domainViews.tax,
      balance: state.domainViews.balance,
      loans: state.domainViews.loans,
      markets_ext: state.domainViews.markets_ext,
      businesses: state.domainViews.businesses,
      items: state.domainViews.items,
      garage: state.domainViews.garage,
      fo: state.domainViews.fo,
      ledger: state.domainViews.ledger,
      planner_visa: state.domainViews.planner_visa,
      planner_city: state.domainViews.planner_city,
      planner_fire: state.domainViews.planner_fire,
    }, selectTradeMarket, applyCommand, openActionInHub, {
      onOpenBusinessLaunch: openBusinessLaunchModal,
      onOpenBusinessLevers: openBusinessLeversModal,
      onOpenFireModal: openFireModal,
    });
  } else if (state.activeTab === 'world') {
    renderWorldGroup(state.worldSub, state.worldCountries || b.countries || [], {
      migration_arcs: state.domainViews.migration_arcs,
      mobility: state.domainViews.mobility,
      travel: state.domainViews.travel,
      geo: state.domainViews.geo,
      remit: state.domainViews.remit,
      world_news: state.domainViews.world_news,
      planner_city: state.domainViews.planner_city,
      onSearchGlobalCities: searchGlobalCities,
      onOpenRelocateModal: openWorldRelocateModal,
      onOpenCityCompareModal: openWorldCityCompareModal,
      onOpenTripModal: openWorldTripModal,
      onOpenLangCourseModal: openWorldLangCourseModal,
      onOpenStudyAbroadModal: openWorldStudyAbroadModal,
    }, applyCommand, async (iso) => {
      state.mapSelectedIso = iso;
      const list = state.worldCountries || b.countries || [];
      const target = list.find((c) => c.iso3 === iso);
      if (target) await openWorldRelocateModal(target);
    }, openActionInHub);
  } else if (state.activeTab === 'people') {
    renderPeopleGroup(state.peopleSub, b.contacts || [], {
      social_hub: state.domainViews.social_hub,
      family_tree: state.domainViews.family_tree,
      parenting: state.domainViews.parenting,
      elder_care: state.domainViews.elder_care,
      family_plan: state.domainViews.family_plan,
      secrets: state.domainViews.secrets,
      crime: state.domainViews.crime,
      civic: state.domainViews.civic,
      civil_legal: state.domainViews.civil_legal,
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
      planner_fire: state.domainViews.planner_fire,
    }, applyCommand, {
      onOpenPersonDossier: openPersonDossier,
      onOpenFireModal: openFireModal,
      onOpenFamilyPlanning: openFamilyPlanningFlow,
    });
    const vPrev = $('btn-village-prev');
    if (vPrev) {
      vPrev.addEventListener('click', async () => {
        state.villagePage = Math.max(0, Number(state.villagePage || 0) - 1);
        await hydratePeopleSub('legacy');
        renderAll({ forceCenter: true });
      });
    }
    const vNext = $('btn-village-next');
    if (vNext) {
      vNext.addEventListener('click', async () => {
        state.villagePage = Number(state.villagePage || 0) + 1;
        await hydratePeopleSub('legacy');
        renderAll({ forceCenter: true });
      });
    }
    const cmpBtn = $('btn-hof-compare');
    if (cmpBtn) {
      cmpBtn.addEventListener('click', async () => {
        const a = $('hof-cmp-a') && $('hof-cmp-a').value;
        const bId = $('hof-cmp-b') && $('hof-cmp-b').value;
        if (!a || !bId) return;
        state.domainViews.hof_compare = await safeRPC('query.compare_lives', { id_a: a, id_b: bId });
        renderAll({ forceCenter: true });
      });
    }
  }

  if (centerEl && savedScrollTop > 0 && state.playing) {
    centerEl.scrollTop = savedScrollTop;
  }

  if (ov.alive === false && state.deathShownTick !== ov.tick) {
    state.deathShownTick = ov.tick;
    stopAutoPlay(false);
    openDeathDialog();
  }
}

export async function searchGlobalCities(query) {
  state.globalCityQuery = String(query || '').trim();
  try {
    const res = await rpc('query.global_cities', { query: state.globalCityQuery, limit: 20, lang: state.lang });
    state.globalCityResults = Array.isArray(res) ? res : ((res && (res.cities || res.items)) || []);
  } catch (e) {
    state.globalCityResults = [];
    showToast(formatRPCError(e, state.lang), true);
  }
  renderAll();
}

export async function startEvolvedWorld() {
  try {
    const res = await rpc('timeline.evolved_world', {});
    resetTimelineCaches();
    const nextId = (res && (res.timeline_id || res.id)) || '';
    if (nextId) state.timelineId = nextId;
    state.book = null;
    const dlg = $('dlg-death');
    if (dlg && dlg.open) dlg.close();
    await resync();
    return true;
  } catch (e) {
    const msg = formatRPCError(e, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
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
      async (heirId, petCustody) => {
        stopAutoPlay(false);
        state.minimizedInterruptId = '';
        const payload = { heir_id: heirId };
        if (petCustody) payload.pet_custody_override = petCustody;
        const ok = await submitModalCommand(
          $('dlg-death'),
          (_c, p) => applyCommand('pass_to_heir', p, { immediate: true }),
          'pass_to_heir',
          payload,
          { closeOnSuccess: true },
        );
        return ok;
      },
      () => {
        $('dlg-death').close();
        openLaunchModal();
      },
      () => startEvolvedWorld(),
    );
    const dlg = $('dlg-death');
    const mmEl = $('main-menu-overlay');
    const mainMenuVisible = Boolean(state.mainMenuOpen || (mmEl && !mmEl.classList.contains('hidden')));
    const pdfBtn = $('btn-death-pdf-album');
    if (pdfBtn) pdfBtn.addEventListener('click', () => exportPrintableLifeAlbum());
    if (dlg && !dlg.open && !mainMenuVisible) dlg.showModal();
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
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
  else if (act === 'pin') await applyCommand('pin_opportunity', { opportunity_id: oppId }, { immediate: true });
  else if (act === 'dismiss') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'pass' }, { immediate: true });
}

registerActions({
  renderAll,
  refreshActionsHub,
  refreshActionsHubIfStale,
  refreshLocaleCatalog,
  handleOpportunityAction,
});
