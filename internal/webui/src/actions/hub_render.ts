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
  renderDynamicSettingsOptions,
  renderActiveProcesses,
  renderNotificationsDrawer,
  setNotificationHandlers,
} from '../render_panels.js';
import { applyUIVisibility, trackCompletedActiveProcesses, stopAutoPlay } from './visibility_playback.js';
import { applyLocalizedChromeLabels, renderPlannedQueue } from './chrome_l10n.js';
import {
  safeRPC,
  hydratePeopleSub,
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
import type { MarketRowDTO, WorldCountryRowDTO } from '../types/app.js';
import type { PanelViewData } from '../types/panels.js';
import type {
  ActionsHubData,
  BirthseedWindow,
  ChroniclePageResponse,
  CommandCatalogResponse,
  CountryListInput,
  DomainViewStore,
  ErrorLikeInput,
  GlobalCitiesResponse,
  LocaleCatalogResponse,
  RenderAllOptions,
  TimelineMutationResponse,
} from '../types/actions.js';

const domainViews = (): DomainViewStore => state.domainViews as DomainViewStore;

function normalizeCountryList(
  raw: CountryListInput,
  fallback?: readonly WorldCountryRowDTO[],
): readonly WorldCountryRowDTO[] {
  if (Array.isArray(raw)) return raw;
  if (raw && Array.isArray(raw.items)) return raw.items;
  return Array.isArray(fallback) ? fallback : [];
}

export async function refreshLocaleCatalog(): Promise<void> {
  try {
    const cat = await rpc<LocaleCatalogResponse>('locale.catalog', { lang: state.lang });
    state.localeCatalog = (cat && (cat.strings || cat.messages)) || {};
  } catch {
    state.localeCatalog = {};
  }
}

export async function refreshActionsHub(): Promise<void> {
  try {
    const [hub, cat] = await Promise.all([
      safeRPC<ActionsHubData>('query.actions_hub', { lang: state.lang }),
      safeRPC<CommandCatalogResponse>('commands.catalog', { lang: state.lang }),
    ]);
    if (hub) {
      state.actionsHubData = hub;
      state.actionsHubSeq = state.headSeq;
      state.actionsHubLang = state.lang;
    }
    if (cat && Array.isArray(cat.commands)) state.commands = cat.commands;
  } catch { /* ignore */ }
}

let actionsHubInFlight: Promise<void> | null = null;

export async function refreshActionsHubIfStale(force = false): Promise<void> {
  if (!force && state.actionsHubData && state.actionsHubSeq === state.headSeq && state.actionsHubLang === state.lang) {
    return;
  }
  if (actionsHubInFlight) return actionsHubInFlight;
  actionsHubInFlight = (async () => {
    try {
      const hub = await safeRPC<ActionsHubData>('query.actions_hub', { lang: state.lang });
      if (hub) {
        state.actionsHubData = hub;
        state.actionsHubSeq = state.headSeq;
        state.actionsHubLang = state.lang;
      }
    } catch { /* ignore */ }
  })();
  try { await actionsHubInFlight; } finally { actionsHubInFlight = null; }
}

export async function openActionInHub(cmdType = ''): Promise<void> {
  stopAutoPlay(false);
  const dlg = $('dlg-actions') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  await refreshActionsHub();
  const search = $('cmd-search') as HTMLInputElement | null;
  if (cmdType) {
    state.selectedCmd = cmdType;
    state.actionsHubCategory = 'all';
    if (search) search.value = '';
    // If target command is locked, show locked so user sees why
    const hub = state.actionsHubData as ActionsHubData | null;
    const hubItem = hub && Array.isArray(hub.items)
      ? hub.items.find((i) => i.cmd_type === cmdType)
      : null;
    if (hubItem && !hubItem.available) state.actionsHubShowLocked = true;
  }
  renderCommandCatalog((search && search.value) || '', previewSelectedCommand);
  if (cmdType) {
    const hit = document.querySelector<HTMLElement>(`.cmd-item[data-cmd="${cmdType}"]`);
    if (hit) hit.click();
    else {
      const cmdObj = (state.commands || []).find((c) => c.type === cmdType);
      if (cmdObj) {
        const titleEl = $('cmd-selected-title');
        if (titleEl) titleEl.textContent = cmdObj.title || cmdType;
        previewSelectedCommand();
      }
    }
  } else if (search) {
    search.focus();
  }
}

export async function toggleChronicleBookmark(seq: number | string): Promise<void> {
  const numSeq = Number(seq || 0);
  if (!numSeq) return;
  if (state.bookmarkedSeqs.has(numSeq)) state.bookmarkedSeqs.delete(numSeq);
  else state.bookmarkedSeqs.add(numSeq);
  persistLocalBookmarks(state.bookmarkedSeqs);
  if (state.bundle && state.bundle.overview) {
    const cur = new Set<number>(Array.isArray(state.bundle.overview.starred_chronicle_seqs) ? state.bundle.overview.starred_chronicle_seqs : []);
    if (state.bookmarkedSeqs.has(numSeq)) cur.add(numSeq);
    else cur.delete(numSeq);
    state.bundle.overview.starred_chronicle_seqs = Array.from(cur);
  }
  renderChronicle((state.bundle && state.bundle.chronicle) || []);
  // Sync with backend silently
  await applyCommand('toggle_star_chronicle', { seq: numSeq }, { silentToast: true, skipRefresh: true });
}

export async function loadMoreChronicle(): Promise<void> {
  if (state.chronLoadingMore || state.chronExhausted || !state.bundle) return;
  if (!state.chronicleBefore || state.chronicleBefore <= 1) {
    state.chronExhausted = true;
    renderChronicle(state.bundle.chronicle || []);
    return;
  }
  state.chronLoadingMore = true;
  renderChronicle(state.bundle.chronicle || []);
  try {
    const page = await rpc<ChroniclePageResponse>('query.chronicle', { lang: state.lang, before_seq: state.chronicleBefore, limit: 40 });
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

export function renderAll(opts: RenderAllOptions = {}): void {
  if (!state.bundle) return;
  const b = state.bundle;
  const ov = b.overview;
  const pf = b.portfolio;
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const views = domainViews();

  // Sync backend starred seqs into local Set
  if (ov && Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => state.bookmarkedSeqs.add(Number(s)));
  }

  applyLocalizedChromeLabels();
  applyUIVisibility(b.ui_visibility);
  trackCompletedActiveProcesses(b);
  updateNotificationBadge();

  const settingsDlg = $('dlg-settings') as HTMLDialogElement | null;
  if (!settingsDlg || !settingsDlg.open) {
    renderDynamicSettingsOptions();
  }

  renderHUDAndDossier(ov || {}, pf || {});
  renderRegimeBanner(b, navigateRouteTab);
  renderActiveProcesses(b.active_processes || [], {
    onJump: (route) => {
      const pop = $('in-progress-popover');
      if (pop) pop.classList.add('hidden');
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
  const notifDrawer = $('notif-drawer');
  if (notifDrawer && !notifDrawer.classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
  audioEngine.updateSimState({
    ageYears: ov && ov.age_years,
    alive: ov && ov.alive,
    stress: ov && ov.stress,
    iso3: ov && ov.country_iso3,
  });
  const speedBtn = $('btn-speed');
  if (speedBtn) speedBtn.textContent = `${state.playSpeed || 1}x`;

  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt, (name) => forkActive(name));
  renderVitals(b.vital_status || {}, applyCommand, (tab) => openVitalsModal(tab));
  const vitalsDlg = $('dlg-vitals') as HTMLDialogElement | null;
  if (vitalsDlg && vitalsDlg.open) {
    renderVitalsModal(b.vital_status || {}, ov || {}, applyCommand);
  }
  renderKinship(b.contacts || [], copy, openPersonDossier);
  renderTimelines(b.timelines || [], loadTimeline);
  renderOpportunities(b.opportunities || [], copy, handleOpportunityAction);
  renderScenarioOptions(b.scenarios || []);

  // Just-in-time dismissible coaching tip
  const tipBar = $('coaching-tip-bar');
  const win = (typeof window !== 'undefined' ? window : null) as BirthseedWindow | null;
  if (tipBar && state.tutorialHintsEnabled && !(win && win.__birthseedCoachDismissedAll)) {
    const dismissed = win
      ? (win.__birthseedDismissedTips || (win.__birthseedDismissedTips = new Set<string>()))
      : new Set<string>();
    const tip = evaluateCoachingTip(b, dismissed, state.lang);
    if (tip) {
      tipBar.dataset.tipId = tip.id;
      const tipText = $('coaching-tip-text');
      if (tipText) tipText.textContent = tip.text;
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
    if (ov && ov.alive === false && state.deathShownTick !== ov.tick) {
      state.deathShownTick = ov.tick;
      stopAutoPlay(false);
      openDeathDialog();
    }
    return;
  }
  lastCenterRenderAt = now;
  const savedScrollTop = centerEl ? centerEl.scrollTop : 0;

  if (state.activeTab === 'story') {
    renderStoryGroup(b.timelines || [], views.world_news as PanelViewData | null | undefined);
  } else if (state.activeTab === 'life') {
    renderLifeGroup(state.lifeSub, {
      identity: views.identity,
      typology: views.typology,
      aspiration_pairs: views.aspiration_pairs,
      career: views.career,
      creative_studio: views.creative_studio,
      inventor_lab: views.inventor_lab,
      sports_career: views.sports_career,
      education: views.education,
      credentials: views.credentials,
      lifestyle: views.lifestyle,
      subscriptions: views.subscriptions,
      agency_rhythm: views.agency_rhythm,
      sanctuary: views.sanctuary,
      housing: views.housing,
      property_quote: state.propQuoteData,
      benchmarks: views.benchmarks,
      survival_curve: views.survival_curve,
    }, applyCommand, openActionInHub, {
      onSaveAspiration: saveAspirationProfile,
      onExportAlbum: exportPrintableLifeAlbum,
      onRefreshEducation: refreshEducationOptions,
      onRefreshPropertyQuote: refreshPropertyQuote,
      onOpenIdentity: openIdentityModal,
      onOpenLifestyle: () => switchCenterTab('life', 'lifestyle'),
    });
  } else if (state.activeTab === 'money') {
    renderMoneyGroup(state.moneySub, pf || {}, state.fullMarkets || b.markets || [], {
      cashflow: views.cashflow,
      tax: views.tax,
      balance: views.balance,
      loans: views.loans,
      markets_ext: views.markets_ext,
      businesses: views.businesses,
      items: views.items,
      garage: views.garage,
      fo: views.fo,
      ledger: views.ledger,
      planner_visa: views.planner_visa,
      planner_city: views.planner_city,
      planner_fire: views.planner_fire,
    }, selectTradeMarket, applyCommand, openActionInHub, {
      onOpenBusinessLaunch: openBusinessLaunchModal,
      onOpenBusinessLevers: openBusinessLeversModal,
      onOpenFireModal: openFireModal,
    });
  } else if (state.activeTab === 'world') {
    const worldList = normalizeCountryList(state.worldCountries, b.countries);
    renderWorldGroup(state.worldSub, worldList, {
      migration_arcs: views.migration_arcs,
      mobility: views.mobility,
      travel: views.travel,
      geo: views.geo,
      remit: views.remit,
      world_news: views.world_news,
      planner_city: views.planner_city,
      onSearchGlobalCities: searchGlobalCities,
      onOpenRelocateModal: openWorldRelocateModal,
      onOpenCityCompareModal: openWorldCityCompareModal,
      onOpenTripModal: openWorldTripModal,
      onOpenLangCourseModal: openWorldLangCourseModal,
      onOpenStudyAbroadModal: openWorldStudyAbroadModal,
    }, applyCommand, async (iso) => {
      state.mapSelectedIso = iso;
      const list = normalizeCountryList(state.worldCountries, b.countries);
      const target = list.find((c) => c.iso3 === iso);
      if (target) await openWorldRelocateModal(target);
    }, openActionInHub);
  } else if (state.activeTab === 'people') {
    renderPeopleGroup(state.peopleSub, b.contacts || [], {
      social_hub: views.social_hub,
      family_tree: views.family_tree,
      parenting: views.parenting,
      elder_care: views.elder_care,
      family_plan: views.family_plan,
      secrets: views.secrets,
      crime: views.crime,
      civic: views.civic,
      civil_legal: views.civil_legal,
      items: views.items,
      garage: views.garage,
      gambling: views.gambling,
      estate: views.estate,
      legacy_hof: views.legacy_hof,
      hof_summary: views.hof_summary,
      hof_compare: views.hof_compare,
      my_grain: views.my_grain,
      trophy_wall: views.trophy_wall,
      legacy_bucket: views.legacy_bucket,
      legacy_retirement: views.legacy_retirement,
      multi_country_pensions: views.multi_country_pensions,
      planner_fire: views.planner_fire,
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
        const aEl = $('hof-cmp-a') as HTMLSelectElement | null;
        const bEl = $('hof-cmp-b') as HTMLSelectElement | null;
        const a = aEl && aEl.value;
        const bId = bEl && bEl.value;
        if (!a || !bId) return;
        views.hof_compare = await safeRPC('query.compare_lives', { id_a: a, id_b: bId });
        renderAll({ forceCenter: true });
      });
    }
  }

  if (centerEl && savedScrollTop > 0 && state.playing) {
    centerEl.scrollTop = savedScrollTop;
  }

  if (ov && ov.alive === false && state.deathShownTick !== ov.tick) {
    state.deathShownTick = ov.tick;
    stopAutoPlay(false);
    openDeathDialog();
  }
}

export async function searchGlobalCities(query: string): Promise<void> {
  state.globalCityQuery = String(query || '').trim();
  try {
    const res = await rpc<GlobalCitiesResponse>('query.global_cities', { query: state.globalCityQuery, limit: 20, lang: state.lang });
    state.globalCityResults = Array.isArray(res) ? res : ((res && (res.cities || res.items)) || []);
  } catch (e: unknown) {
    state.globalCityResults = [];
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
  renderAll();
}

export async function startEvolvedWorld(): Promise<boolean> {
  try {
    const res = await rpc<TimelineMutationResponse>('timeline.evolved_world', {});
    resetTimelineCaches();
    const nextId = (res && (res.timeline_id || res.id)) || '';
    if (nextId) state.timelineId = nextId;
    state.book = null;
    const dlg = $('dlg-death') as HTMLDialogElement | null;
    if (dlg && dlg.open) dlg.close();
    await resync();
    return true;
  } catch (e: unknown) {
    const msg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export async function openDeathDialog(): Promise<void> {
  try {
    const [summary, reflection] = await Promise.all([
      rpc<PanelViewData>('query.life_summary', { lang: state.lang }),
      safeRPC<PanelViewData>('query.life_reflection', { lang: state.lang }),
    ]);
    renderDeathModal(
      summary,
      reflection,
      async (heirId: string | number, petCustody?: string): Promise<boolean> => {
        stopAutoPlay(false);
        state.minimizedInterruptId = '';
        const payload: Record<string, unknown> = { heir_id: heirId };
        if (petCustody) payload.pet_custody_override = petCustody;
        const ok = await submitModalCommand(
          $('dlg-death') as HTMLDialogElement | null,
          (_c, p) => applyCommand('pass_to_heir', p, { immediate: true }),
          'pass_to_heir',
          payload,
          { closeOnSuccess: true },
        );
        return ok;
      },
      () => {
        const dlg = $('dlg-death') as HTMLDialogElement | null;
        if (dlg) dlg.close();
        openLaunchModal();
      },
      () => startEvolvedWorld(),
    );
    const dlg = $('dlg-death') as HTMLDialogElement | null;
    const mmEl = $('main-menu-overlay');
    const mainMenuVisible = Boolean(state.mainMenuOpen || (mmEl && !mmEl.classList.contains('hidden')));
    const pdfBtn = $('btn-death-pdf-album');
    if (pdfBtn) pdfBtn.addEventListener('click', () => exportPrintableLifeAlbum());
    if (dlg && !dlg.open && !mainMenuVisible) dlg.showModal();
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function selectTradeMarket(m: MarketRowDTO): Promise<void> {
  state.tradeMarket = m;
  state.tradeLiq = null;
  try {
    state.tradeLiq = await rpc<Record<string, unknown>>('query.asset_liquidation', { lang: state.lang, market_id: String(m.entity_id || '') });
  } catch {
    state.tradeLiq = null;
  }
  renderAll();
}

export async function handleOpportunityAction(act: string, oppId: string): Promise<void> {
  if (act === 'accept') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'full' });
  else if (act === 'pin') await applyCommand('pin_opportunity', { opportunity_id: oppId }, { immediate: true });
  else if (act === 'dismiss') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'pass' }, { immediate: true });
}

registerActions({
  renderAll: (opts) => renderAll(opts as RenderAllOptions | undefined),
  refreshActionsHub: () => refreshActionsHub(),
  refreshActionsHubIfStale: (force) => refreshActionsHubIfStale(Boolean(force)),
  refreshLocaleCatalog: () => refreshLocaleCatalog(),
  handleOpportunityAction: (act, oppId) => handleOpportunityAction(act as string, oppId as string),
});
