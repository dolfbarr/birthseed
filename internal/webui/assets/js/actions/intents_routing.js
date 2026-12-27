/* Deep Route Navigation, Person Dossier, World/Planner Modals & 47-Intent Router */

import {
  state,
  $,
  showToast,
  markAllNotificationsRead,
  setTheme,
} from '../state.js';
import { formatRPCError, esc } from '../format.js';
import { rpc } from '../rpc.js';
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
import { ensureModalDialog } from '../ui_kit.js';
import { applyLocalizedChromeLabels } from './chrome_l10n.js';
import { stopAutoPlay, toggleAutoPlay } from './visibility_playback.js';
import { openActionInHub, handleOpportunityAction } from './hub_render.js';
import { safeRPC, hydrateActiveTab, hydrateLifeSub, hydrateMoneySub, hydratePeopleSub, hydrateWorldSub } from './hydration.js';
import {
  applyCommand,
  refreshEducationOptions,
  reopenInterrupt,
  advanceTicks,
  refreshWeeklyChallenge,
  savePrefs,
  switchCenterTab,
} from './commands.js';
import { openLaunchModal } from './launch_packs.js';
import { openBusinessLaunchModal, openVitalsModal, openIdentityModal } from './modals_business.js';

export function navigateRouteTab(routeStr) {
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
export async function openPersonDossier(personId) {
  const pid = Number(personId || 0);
  if (!pid) return;
  stopAutoPlay(false);
  state.activeDossierId = pid;
  const data = await safeRPC('query.social_person_detail', { lang: state.lang, person_id: pid });
  state.activeDossierData = data;
  if (data) {
    renderPersonDossierModal(data, applyCommand, {
      onOpenFamilyPlanning: openFamilyPlanningFlow,
    });
  }
}

// PT-63 / PT-64 / PT-32 / PT-33: World Atlas 4 Focused Modals + FIRE Calculator + Partner Family Planning
export async function openWorldRelocateModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  state.mapSelectedIso = country.iso3;
  const mob = await safeRPC('query.mobility', { lang: state.lang, target_iso3: country.iso3 });
  if (mob) state.domainViews.mobility = mob;
  openRelocateCountryModal(country, mob || state.domainViews.mobility, applyCommand);
}

export async function openWorldCityCompareModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  state.mapSelectedIso = country.iso3;
  const tgtCityDef = (Array.isArray(country.cities) && country.cities[0] && country.cities[0].def_id) || '';
  const payload = tgtCityDef ? { lang: state.lang, cities: [tgtCityDef] } : { lang: state.lang };
  const cmp = await safeRPC('query.planner_city_compare', payload);
  if (cmp) state.domainViews.planner_city = cmp;
  openCityCompareModal(country, cmp || state.domainViews.planner_city, () => openWorldRelocateModal(country));
}

export async function openWorldTripModal(country, isOwnCountry = false) {
  if (!country) return;
  stopAutoPlay(false);
  const tr = await safeRPC('query.travel', { lang: state.lang });
  if (tr) state.domainViews.travel = tr;
  openTripModal(country, tr || state.domainViews.travel, isOwnCountry, applyCommand);
}

export async function openWorldLangCourseModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  const mob = await safeRPC('query.mobility', { lang: state.lang, target_iso3: country.iso3 });
  if (mob) state.domainViews.mobility = mob;
  openLanguageCourseModal(country, mob || state.domainViews.mobility, applyCommand);
}

// SA-62: Launch University Enrollment modal pre-targeted to a foreign country from World Atlas
export async function openWorldStudyAbroadModal(country) {
  if (!country || !country.iso3) return;
  stopAutoPlay(false);
  await refreshEducationOptions({ targetISO3: country.iso3, uniIdx: 0 });
  openEducationEnrollModal(state.domainViews.education, applyCommand, refreshEducationOptions);
}

export async function openFireModal() {
  stopAutoPlay(false);
  const fire = await safeRPC('query.planner_tax_fire', { lang: state.lang });
  if (fire) state.domainViews.planner_fire = fire;
  await openFIRECalculatorModal(fire || state.domainViews.planner_fire);
}

export async function openFamilyPlanningFlow(partner = null) {
  stopAutoPlay(false);
  const fp = await safeRPC('query.family_plan', { lang: state.lang });
  if (fp) state.domainViews.family_plan = fp;
  openFamilyPlanningModal(fp || state.domainViews.family_plan, Boolean(partner), applyCommand, state.lang);
}

// Relocated Audit Ledger Modal (#dlg-audit-ledger, UP-29 — moved from Money subtab to Settings -> Tools)
export async function openAuditLedgerModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-audit-ledger');
  const body = $('audit-ledger-modal-body');
  const foot = $('audit-ledger-modal-foot');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if ($('dlg-audit-ledger-title')) {
    $('dlg-audit-ledger-title').textContent = t('set.open_ledger');
  }
  const data = await safeRPC('query.sfc_ledger', { lang: state.lang });
  state.domainViews.ledger = data;
  renderCapitalPanel(body, 'ledger', data, applyCommand);
  if (foot) {
    foot.innerHTML = `<button class="cmd-btn" data-close="dlg-audit-ledger" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const closeBtn = foot.querySelector('[data-close="dlg-audit-ledger"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// Complete 47-Intent Command Palette Router (UP-52): zero dead or disabled ActionKindIntent rows!
const INTENT_ROUTES = {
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

export async function handleIntentAction(intentId) {
  const id = String(intentId || '').trim();
  if (!id) return false;
  const actDlg = $('dlg-actions');
  if (actDlg && actDlg.open) actDlg.close();

  if (id === 'open_tax_fire_sim') {
    await openFireModal();
    return true;
  }
  if (id === 'open_visa_matrix') {
    state.atlasView = 'table';
    state.mapOverlay = 'visa';
    await switchCenterTab('world', 'map');
    return true;
  }
  if (id === 'open_city_compare') {
    await switchCenterTab('world', 'map');
    const list = state.worldCountries || (state.bundle && state.bundle.countries) || [];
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
    document.querySelectorAll('[data-settings-tab]').forEach((b) => {
      const on = b.dataset.settingsTab === targetTab;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    ['appearance', 'money', 'gameplay', 'audio', 'tools'].forEach((k) => {
      const p = $(`set-pane-${k}`);
      if (p) p.classList.toggle('hidden', k !== targetTab);
    });
    const dlg = $('dlg-settings');
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'open_help') {
    renderShortcutsHelpModal();
    const dlg = $('dlg-shortcuts');
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'fork_timeline' || id === 'compare_timelines') {
    const dlg = $('dlg-timelines');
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

export function openNotificationsDrawer() {
  const drawer = $('notif-drawer');
  const btn = $('btn-notifications');
  if (!drawer) return;
  const opening = drawer.classList.contains('hidden');
  if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
  if ($('btn-in-progress')) $('btn-in-progress').setAttribute('aria-expanded', 'false');
  if ($('planned-queue-popover')) $('planned-queue-popover').classList.add('hidden');
  if ($('foot-btn-queue')) $('foot-btn-queue').setAttribute('aria-expanded', 'false');
  drawer.classList.toggle('hidden', !opening);
  if (btn) btn.setAttribute('aria-expanded', opening ? 'true' : 'false');
  if (opening) {
    markAllNotificationsRead();
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
}
