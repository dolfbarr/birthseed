/* Deep Route Navigation, Person Dossier, World/Planner Modals & 47-Intent Router */

import {
  state,
  $,
  markAllNotificationsRead,
  setTheme,
} from '../state.js';
import { esc } from '../format.js';
import { btnClass } from '../tw_classes.js';
import { t } from '../i18n_ui.js';
import {
  openEducationEnrollModal,
  openRelocateCountryModal,
  openCityCompareModal,
  openTripModal,
  openLanguageCourseModal,
} from '../render_center.js';
import { openFIRECalculatorModal } from '../render_money.js';
import {
  renderDynamicSettingsOptions,
  renderShortcutsHelpModal,
  renderNotificationsDrawer,
} from '../render_panels.js';
import { renderPersonDossierModal, openFamilyPlanningModal } from '../render_profile.js';
import { renderCapitalPanel } from '../render_capital.js';
import { actionsBus } from './bus.js';
import { stopAutoPlay, toggleAutoPlay } from './visibility_playback.js';
import { safeRPC } from './hydration.js';
import {
  applyCommand,
  refreshEducationOptions,
  reopenInterrupt,
  advanceTicks,
  refreshWeeklyChallenge,
  savePrefs,
  switchCenterTab,
} from './commands.js';
import { openVitalsModal, openIdentityModal } from './modals_business.js';
import type { WorldCountryRowDTO } from '../types/app.js';
import type { CountryListInput, DomainViewStore } from '../types/actions.js';
import type { PanelRecord, PanelViewData } from '../types/panels.js';
import type { CapitalPanelData, FIREPlannerMeta, FIREPoint, GenericDomainView } from '../types/renderers.js';

const domainViews = (): DomainViewStore => state.domainViews as DomainViewStore;

function normalizeCountryList(
  raw: CountryListInput,
  fallback?: readonly WorldCountryRowDTO[] | null,
): readonly WorldCountryRowDTO[] {
  if (Array.isArray(raw)) return raw;
  if (raw && Array.isArray(raw.items)) return raw.items;
  return Array.isArray(fallback) ? fallback : [];
}

export function navigateRouteTab(routeStr: string): void {
  const raw = String(routeStr || '').trim();
  if (!raw) return;
  const parts = raw.split(/[:./]/).filter(Boolean);
  let tab = parts[0] || 'story';
  let sub = parts[1] || '';
  const tertiary = parts[2] || '';
  if (tab === 'people' && sub === 'items') {
    tab = 'money';
    sub = 'items';
  }
  if ((tab === 'money' || tab === 'world') && sub === 'planners' && tertiary) state.plannerSub = tertiary;
  if (tab === 'people' && sub === 'legacy' && tertiary) state.legacySub = tertiary;
  switchCenterTab(tab, sub);
}

// Person Dossier Modal (#dlg-person-detail, UP-39 / PT-43)
export async function openPersonDossier(personId: number | string): Promise<void> {
  const pid = Number(personId || 0);
  if (!pid) return;
  stopAutoPlay(false);
  state.activeDossierId = pid;
  const data = await safeRPC<Record<string, unknown>>('query.social_person_detail', { lang: state.lang, person_id: pid });
  state.activeDossierData = data;
  if (data) {
    renderPersonDossierModal(data, applyCommand, {
      onOpenFamilyPlanning: openFamilyPlanningFlow,
    });
  }
}

// PT-63 / PT-64 / PT-32 / PT-33: World Atlas 4 Focused Modals + FIRE Calculator + Partner Family Planning
export async function openWorldRelocateModal(
  country: WorldCountryRowDTO | PanelRecord | null | undefined,
): Promise<void> {
  if (!country) return;
  const iso3 = String(country.iso3 || '');
  if (!iso3) return;
  stopAutoPlay(false);
  state.mapSelectedIso = iso3;
  const mob = await safeRPC<PanelViewData>('query.mobility', { lang: state.lang, target_iso3: iso3 });
  if (mob) domainViews().mobility = mob;
  openRelocateCountryModal(country, (mob || domainViews().mobility) as PanelViewData | null | undefined, applyCommand);
}

export async function openWorldCityCompareModal(country: WorldCountryRowDTO | null | undefined): Promise<void> {
  if (!country) return;
  stopAutoPlay(false);
  state.mapSelectedIso = country.iso3;
  const tgtCityDef = (Array.isArray(country.cities) && country.cities[0] && country.cities[0].def_id) || '';
  const payload = tgtCityDef ? { lang: state.lang, cities: [tgtCityDef] } : { lang: state.lang };
  const cmp = await safeRPC<PanelViewData>('query.planner_city_compare', payload);
  if (cmp) domainViews().planner_city = cmp;
  openCityCompareModal(country, (cmp || domainViews().planner_city) as PanelViewData | null | undefined, () => openWorldRelocateModal(country));
}

export async function openWorldTripModal(
  country: WorldCountryRowDTO | null | undefined,
  isOwnCountry = false,
): Promise<void> {
  if (!country) return;
  stopAutoPlay(false);
  const tr = await safeRPC<PanelViewData>('query.travel', { lang: state.lang });
  if (tr) domainViews().travel = tr;
  openTripModal(country, (tr || domainViews().travel) as PanelViewData | null | undefined, isOwnCountry, applyCommand);
}

export async function openWorldLangCourseModal(country: WorldCountryRowDTO | null | undefined): Promise<void> {
  if (!country) return;
  stopAutoPlay(false);
  const mob = await safeRPC<PanelViewData>('query.mobility', { lang: state.lang, target_iso3: country.iso3 });
  if (mob) domainViews().mobility = mob;
  openLanguageCourseModal(country, (mob || domainViews().mobility) as PanelViewData | null | undefined, applyCommand);
}

// SA-62: Launch University Enrollment modal pre-targeted to a foreign country from World Atlas
export async function openWorldStudyAbroadModal(country: WorldCountryRowDTO | null | undefined): Promise<void> {
  if (!country || !country.iso3) return;
  stopAutoPlay(false);
  await refreshEducationOptions({ targetISO3: country.iso3, uniIdx: 0 });
  openEducationEnrollModal(domainViews().education as PanelViewData | null | undefined, applyCommand, refreshEducationOptions);
}

export async function openFireModal(): Promise<void> {
  stopAutoPlay(false);
  const fire = await safeRPC<GenericDomainView<FIREPlannerMeta, FIREPoint>>('query.planner_tax_fire', { lang: state.lang });
  if (fire) domainViews().planner_fire = fire as unknown as PanelViewData;
  await openFIRECalculatorModal(fire || (domainViews().planner_fire as GenericDomainView<FIREPlannerMeta, FIREPoint> | null | undefined));
}

export async function openFamilyPlanningFlow(partner: unknown = null): Promise<void> {
  stopAutoPlay(false);
  const fp = await safeRPC<PanelViewData>('query.family_plan', { lang: state.lang });
  if (fp) domainViews().family_plan = fp;
  openFamilyPlanningModal((fp || domainViews().family_plan) as PanelViewData | undefined, Boolean(partner), applyCommand, state.lang);
}

// Relocated Audit Ledger Modal (#dlg-audit-ledger, UP-29 — moved from Money subtab to Settings -> Tools)
export async function openAuditLedgerModal(): Promise<void> {
  stopAutoPlay(false);
  const dlg = $('dlg-audit-ledger') as HTMLDialogElement | null;
  const body = $('audit-ledger-modal-body');
  const foot = $('audit-ledger-modal-foot');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const titleEl = $('dlg-audit-ledger-title');
  if (titleEl) {
    titleEl.textContent = t('set.open_ledger');
  }
  const data = await safeRPC<CapitalPanelData>('query.sfc_ledger', { lang: state.lang });
  domainViews().ledger = data as unknown as PanelViewData | null;
  renderCapitalPanel(body, 'ledger', data, applyCommand);
  if (foot) {
    foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-audit-ledger" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const closeBtn = foot.querySelector('[data-close="dlg-audit-ledger"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// Complete 47-Intent Command Palette Router (UP-52): zero dead or disabled ActionKindIntent rows!
const INTENT_ROUTES: Record<string, string> = {
  open_job_search: 'life:career',
  open_education_modal: 'life:education',
  open_credentials_modal: 'life:education',
  open_lifestyle_modal: 'life:lifestyle',
  open_plans_modal: 'life:health',
  open_travel_modal: 'world:map',
  dating_profile: 'people:social',
  household_finance: 'money:cashflow',
  resolve_dispute: 'people:social',
  contraception: 'people:kinship',
  social_circles: 'people:social',
  family_planning: 'people:kinship',
  open_wedding_modal: 'people:social',
  parenting: 'people:kinship',
  elder_care: 'people:kinship',
  open_family_tree: 'people:kinship',
  estate_wills: 'people:legacy:estate',
  open_remittance: 'world:remit',
  open_family_office: 'money:fo',
  open_housing_modal: 'life:housing',
  open_credit_modal: 'money:balance',
  open_mortgage_modal: 'life:housing',
  open_items_shop: 'money:items',
  retirement: 'people:legacy:retirement',
  open_global_search: 'world:map',
  open_mobility_modal: 'world:map',
  open_crime_modal: 'people:crime',
  open_civil_modal: 'people:civic',
  open_civic_modal: 'people:civic',
  open_secrets_modal: 'people:secrets',
  open_journal_graph: 'story:chronicle',
  open_life_review: 'life:benchmarks',
  open_memoir_reader: 'story:book',
  open_hall_of_fame: 'people:legacy:hof',
};

export async function handleIntentAction(intentId: string): Promise<boolean> {
  const id = String(intentId || '').trim();
  if (!id) return false;
  const actDlg = $('dlg-actions') as HTMLDialogElement | null;
  if (actDlg && actDlg.open) actDlg.close();

  if (id === 'open_tax_fire_sim') {
    await openFireModal();
    return true;
  }
  if (id === 'open_visa_matrix') {
    state.atlasView = 'table';
    state.mapOverlay = 'visa';
    switchCenterTab('world', 'map');
    return true;
  }
  if (id === 'open_city_compare') {
    switchCenterTab('world', 'map');
    const list = normalizeCountryList(state.worldCountries, state.bundle && state.bundle.countries);
    const sel = list.find((c) => c.iso3 === state.mapSelectedIso) || list[0];
    if (sel) await openWorldCityCompareModal(sel);
    return true;
  }
  if (INTENT_ROUTES[id]) {
    navigateRouteTab(INTENT_ROUTES[id]);
    return true;
  }
  if (id === 'identity_beliefs' || id === 'change_name') {
    openIdentityModal();
    return true;
  }
  if (id === 'toggle_play') {
    toggleAutoPlay();
    return true;
  }
  if (id === 'step_month') {
    await advanceTicks(1);
    return true;
  }
  if (id === 'cycle_focus') {
    const order = ['grind_career', 'upskill', 'network', 'scout_deals', 'recover'];
    const cur = (state.bundle && state.bundle.overview && state.bundle.overview.focus) || 'grind_career';
    const next = order[(order.indexOf(cur) + 1) % order.length];
    await applyCommand('set_focus', { focus: next });
    return true;
  }
  if (id === 'toggle_inspector') {
    openVitalsModal('overview');
    return true;
  }
  if (id === 'open_settings' || id === 'open_autopilot_modal') {
    const targetTab = id === 'open_autopilot_modal' ? 'gameplay' : 'appearance';
    state.settingsTab = targetTab;
    renderDynamicSettingsOptions();
    document.querySelectorAll<HTMLElement>('[data-settings-tab]').forEach((b) => {
      const on = b.dataset.settingsTab === targetTab;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    ['appearance', 'money', 'gameplay', 'audio', 'tools'].forEach((k) => {
      const p = $(`set-pane-${k}`);
      if (p) p.classList.toggle('hidden', k !== targetTab);
    });
    const dlg = $('dlg-settings') as HTMLDialogElement | null;
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'open_help') {
    renderShortcutsHelpModal();
    const dlg = $('dlg-shortcuts') as HTMLDialogElement | null;
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'fork_timeline' || id === 'compare_timelines') {
    const dlg = $('dlg-timelines') as HTMLDialogElement | null;
    if (dlg && !dlg.open) dlg.showModal();
    refreshWeeklyChallenge();
    return true;
  }
  if (id === 'toggle_lang') {
    const nextLang = state.lang === 'ru' ? 'en' : 'ru';
    await savePrefs({ lang: nextLang });
    return true;
  }
  if (id === 'cycle_icon_mode') {
    const nextTheme = state.theme === 'light' ? 'obsidian' : 'light';
    setTheme(nextTheme);
    await savePrefs({ theme: nextTheme });
    return true;
  }
  return false;
}

export function openNotificationsDrawer(): void {
  const drawer = $('notif-drawer');
  const btn = $('btn-notifications');
  if (!drawer) return;
  const opening = drawer.classList.contains('hidden');
  const ipPop = $('in-progress-popover');
  const ipBtn = $('btn-in-progress');
  const pqPop = $('planned-queue-popover');
  const pqBtn = $('foot-btn-queue');
  if (ipPop) ipPop.classList.add('hidden');
  if (ipBtn) ipBtn.setAttribute('aria-expanded', 'false');
  if (pqPop) pqPop.classList.add('hidden');
  if (pqBtn) pqBtn.setAttribute('aria-expanded', 'false');
  drawer.classList.toggle('hidden', !opening);
  if (btn) btn.setAttribute('aria-expanded', opening ? 'true' : 'false');
  if (opening) {
    markAllNotificationsRead();
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: (act, oppId) => actionsBus.handleOpportunityAction(act, oppId),
      onReopenDecision: reopenInterrupt,
    });
  }
}
