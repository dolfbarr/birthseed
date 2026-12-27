/* Main Menu, Save/Load, Packs, Vitals, Identity & Business Launch/Levers Modals */

import {
  state,
  $,
  showToast,
} from '../state.js';
import {
  formatRPCError,
  setButtonLoading,
  esc,
  inputVal,
  checkboxChecked,
  resolveActiveDisplayCurrency,
  displayMajorToNativeMinor,
  nativeMinorToDisplayMajor,
  formatDisplayAmountMajor,
} from '../format.js';
import { rpc } from '../rpc.js';
import { icon, localizeCountryISO } from '../i18n_ui.js';
import { renderVitalsModal } from '../render_hud.js';
import { renderMainMenu, renderSaveLoadModal } from '../render_panels.js';
import { renderPackManagerCard } from '../render_launch.js';
import { ensureModalDialog, modalFooter, submitModalCommand, setModalError, renderPreviewSummaryHTML, confirmDialog } from '../ui_kit.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import { closeMainMenu } from './bus.js';
import { stopAutoPlay } from './visibility_playback.js';
import { safeRPC, refreshBundle, normalizeCountryList } from './hydration.js';
import { applyCommand, loadTimeline, forkActive, startChallenge } from './commands.js';
import { launchModalHandlers } from './launch_packs.js';
import type { ActionPreviewLike } from '../types/app.js';
import type { MainMenuHofRow, MainMenuOptions, WeeklyChallengeInfo } from '../types/renderers.js';
import type {
  BusinessItem,
  DomainViewStore,
  ErrorLikeInput,
  MarketsDomainView,
  OverviewExt,
  PacksInfoData,
  SocialContactExt,
  TimelineListResponse,
  TimelineMetaExt,
  WeeklySummaryData,
} from '../types/actions.js';

export { closeMainMenu };

// Editorial Main Menu Overlay (UP-05 / PT-01 / SA-50 zero-flicker reveal)
export async function openMainMenu(): Promise<void> {
  stopAutoPlay(false);
  const el = $('main-menu-overlay');
  if (!el) return;
  state.mainMenuOpen = true;
  // SA-43: Never allow top-layer <dialog> interrupts or death modals to trap clicks over Main Menu
  const intrDlg = $('dlg-interrupt') as HTMLDialogElement | null;
  if (intrDlg && intrDlg.open) intrDlg.close();
  const deathDlg = $('dlg-death') as HTMLDialogElement | null;
  if (deathDlg && deathDlg.open) deathDlg.close();
  const menuOpts = (wk: Record<string, unknown> | null, hof: unknown): MainMenuOptions => {
    const hofObj = (hof && typeof hof === 'object') ? (hof as { items?: MainMenuHofRow[]; lives?: MainMenuHofRow[] }) : null;
    return {
      weekly: wk as WeeklyChallengeInfo | null,
      hof: Array.isArray(hof) ? (hof as MainMenuHofRow[]) : ((hofObj && (hofObj.items || hofObj.lives)) || []),
      onStartWeekly: async (): Promise<void> => {
        closeMainMenu();
        await startChallenge('');
      },
      onLoadTimeline: async (id: string): Promise<void> => {
        closeMainMenu();
        await loadTimeline(id);
      },
    };
  };
  try {
    const [res, wk, hof] = await Promise.all([
      safeRPC<TimelineListResponse>('timeline.list', {}),
      safeRPC<WeeklySummaryData>('challenge.weekly', {}),
      safeRPC('query.hall_of_fame', { limit: 3 }),
    ]);
    if (wk) state.weeklySummary = wk;
    const tls = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
    renderMainMenu(tls, state.bundle, menuOpts(wk, hof));
  } catch {
    renderMainMenu((state.bundle && state.bundle.timelines) || [], state.bundle, menuOpts(state.weeklySummary, []));
  }
  if (state.mainMenuOpen) {
    el.classList.remove('hidden');
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.removeAttribute('data-boot-menu');
    }
  }
}

// Dedicated Mod & Locale Pack Manager Modal (relocated out of #dlg-launch per PT-02)
export async function openPacksModal(): Promise<void> {
  stopAutoPlay(false);
  const dlg = $('dlg-packs') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  try {
    const packs = await rpc<PacksInfoData>('packs.list', {});
    state.packsInfo = packs;
    renderPackManagerCard(packs, launchModalHandlers());
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

let cachedSaveLoadTimelines: TimelineMetaExt[] = [];
let cachedSaveLoadActiveId = '';

async function refreshSaveLoadList(fallbackFilterId = ''): Promise<void> {
  const listRes = await safeRPC<TimelineListResponse>('timeline.list', {});
  if (listRes && Array.isArray(listRes.timelines)) {
    cachedSaveLoadTimelines = listRes.timelines;
    cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
  } else if (fallbackFilterId) {
    cachedSaveLoadTimelines = cachedSaveLoadTimelines.filter((x) => x && x.id !== fallbackFilterId);
  }
  rerenderSaveLoadModal();
}

export function rerenderSaveLoadModal(): void {
  const dlg = $('dlg-save-load') as HTMLDialogElement | null;
  const ru = state.lang === 'ru';
  renderSaveLoadModal(cachedSaveLoadTimelines, cachedSaveLoadActiveId || state.timelineId, {
    onLoad: async (id: string): Promise<void> => { if (dlg && dlg.open) dlg.close(); await loadTimeline(id); },
    onFork: async (): Promise<void> => { if (dlg && dlg.open) dlg.close(); await forkActive(''); },
    onRename: async (id: string): Promise<void> => {
      const target: Partial<TimelineMetaExt> = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const curName = String(target.name || target.actor_name || '').trim();
      const rDlg = ensureModalDialog('dlg-rename-timeline', ru ? 'Переименовать сохранение' : 'Rename Timeline', { sizeClass: 'modal-narrow' });
      const rBody = $('dlg-rename-timeline-body');
      const rFoot = $('dlg-rename-timeline-foot');
      if (!rDlg || !rBody) return;
      rBody.innerHTML = `<div id="rename-tl-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div><label class="${TW.fieldLabel}" for="rename-tl-input"><span>${esc(ru ? 'Новое название' : 'New Timeline Name')}</span><input id="rename-tl-input" class="${TW.textInput}" type="text" maxlength="64" value="${esc(curName)}" placeholder="${esc(ru ? 'Введите название…' : 'Enter timeline name…')}"></label>`;
      const footHTML = `<button class="${btnClass()}" data-close="dlg-rename-timeline" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button><button id="btn-rename-tl-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить' : 'Rename')}</button>`;
      if (rFoot) { rFoot.classList.remove('hidden'); rFoot.innerHTML = footHTML; } else { rBody.innerHTML += modalFooter(footHTML, ''); }
      const fScope = rFoot || rBody;
      fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => { if (rDlg.open) rDlg.close(); }));
      const saveBtn = fScope.querySelector('#btn-rename-tl-save') as HTMLButtonElement | null;
      const errEl = rBody.querySelector('#rename-tl-error') as HTMLElement | null;
      saveBtn?.addEventListener('click', async () => {
        const nextName = String(rBody.querySelector<HTMLInputElement>('#rename-tl-input')?.value || '').trim();
        if (!nextName) { setModalError(errEl, ru ? 'Введите непустое название.' : 'Please enter a non-empty name.'); return; }
        setButtonLoading(saveBtn, true);
        try {
          await rpc('timeline.rename', { timeline_id: id, name: nextName });
          if (rDlg.open) rDlg.close();
          await refreshSaveLoadList();
          if (id === state.timelineId) await refreshBundle();
        } catch (e: unknown) { setModalError(errEl, formatRPCError(e as ErrorLikeInput, state.lang)); }
        finally { setButtonLoading(saveBtn, false); }
      });
      if (!rDlg.open && typeof rDlg.showModal === 'function') rDlg.showModal();
    },
    onDelete: async (id: string): Promise<void> => {
      const target: Partial<TimelineMetaExt> = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const label = String(target.actor_name || target.name || id).trim();
      const ok = await confirmDialog({
        title: ru ? 'Удалить сохранение?' : 'Delete Saved Timeline?',
        message: ru ? `Сохранение «${label}» будет безвозвратно удалено из локальной базы.` : `Saved timeline "${label}" will be permanently deleted from local storage.`,
        confirmLabel: ru ? 'Удалить' : 'Delete Save', cancelLabel: ru ? 'Отмена' : 'Cancel', danger: true,
      });
      if (!ok) return;
      try { await rpc('timeline.delete', { timeline_id: id }); await refreshSaveLoadList(id); }
      catch (e: unknown) { showToast(formatRPCError(e as ErrorLikeInput, state.lang), true); }
    },
  });
  $('save-load-body')?.querySelectorAll?.('span').forEach((sp) => {
    if (sp.classList?.contains('num') && sp.classList.contains('pos')) sp.setAttribute('data-currency', '1');
  });
}

// Save / Load Manager Modal [F9] (UP-59 / UP-60 / PT-37)
export async function openSaveLoadModal(): Promise<void> {
  stopAutoPlay(false);
  const dlg = $('dlg-save-load') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  const res = await safeRPC<TimelineListResponse>('timeline.list', {});
  cachedSaveLoadTimelines = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
  cachedSaveLoadActiveId = (res && res.active_timeline_id) || state.timelineId;
  rerenderSaveLoadModal();
}

// 5-Tab Vitals & Wellbeing Inspector Modal [W] (UP-06 / UP-31)
export function openVitalsModal(tabKey = 'overview'): void {
  state.vitalsTab = tabKey || 'overview';
  const b = state.bundle;
  renderVitalsModal((b && b.vital_status) || {}, (b && b.overview) || {}, applyCommand);
  const dlg = $('dlg-vitals') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
}

// Dedicated Identity & Transition Modal (UP-71)
export function openIdentityModal(): void {
  stopAutoPlay(false);
  const ov = ((state.bundle && state.bundle.overview) || null) as (OverviewExt & Record<string, unknown>) | null;
  const nickInp = $('id-nickname-input') as HTMLInputElement | null;
  if (nickInp) nickInp.value = String((ov && ov.custom_nickname) || '');
  const epiInp = $('id-epitaph-input') as HTMLInputElement | null;
  if (epiInp) epiInp.value = String((ov && ov.custom_epitaph) || '');
  const fnEn = $('id-fullname-en') as HTMLInputElement | null;
  if (fnEn) fnEn.value = String((ov && (ov.full_name_en || ov.full_name)) || '');
  const fnRu = $('id-fullname-ru') as HTMLInputElement | null;
  if (fnRu) fnRu.value = String((ov && ov.full_name_ru) || '');
  setModalError($('id-modal-error'), '');
  const dlg = $('dlg-identity') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
}

interface LaunchArchetypeSpec {
  id: string;
  name: string;
  description: string;
  sectors: string[];
  default_sector: string;
  min_seed_minor: number;
  init_headcount: number;
  license_tag: string;
  eligible: boolean;
  lock_reason: string;
}

const ARCHETYPE_ICONS: Record<string, string> = {
  saas_digital: 'laptop', standard: 'building', agency_consultancy: 'briefcase', private_practice: 'stethoscope',
  hospitality_venue: 'flame', specialty_cafe_chain: 'coins', small_retail_shop: 'home', convenience_mini_mart: 'layers',
  trades_contractor: 'wrench', franchise_unit: 'globe', casino_venue: 'gem',
};
const SECTOR_LABELS: Record<string, readonly [string, string]> = {
  tech: ['Technology', 'Технологии'], consumer: ['Consumer & Retail', 'Потребительский сектор'],
  finance: ['Finance', 'Финансы'], healthcare: ['Healthcare', 'Здравоохранение'],
  real_estate: ['Real Estate', 'Недвижимость'], energy: ['Energy', 'Энергетика'],
  legal: ['Legal & Advisory', 'Право и консалтинг'], defense: ['Defense & Aerospace', 'Оборона и аэрокосмос'],
};

function getFallbackLaunchArchetypes(ru: boolean): LaunchArchetypeSpec[] {
  const rows: readonly [string, string, string, string, string, string, string, number, number][] = [
    ['saas_digital', 'SaaS / Digital', 'SaaS / Цифровой', 'High scalability · Tech', 'Высокий масштаб · Tech', 'tech,finance,consumer,healthcare,legal', 'tech', 1200000, 3],
    ['standard', 'Standard Firm', 'Классическая фирма', 'All sectors · Classic', 'Все отрасли · Базовая', 'tech,consumer,finance,healthcare,real_estate,energy,legal,defense', 'tech', 1800000, 4],
    ['agency_consultancy', 'Agency / Consultancy', 'Агентство / Консалтинг', 'Low seed · Service', 'Низкий старт · Услуги', 'tech,finance,legal,consumer,real_estate,healthcare', 'tech', 800000, 3],
    ['private_practice', 'Private Practice', 'Частная практика', 'Licensed Med / Law', 'Лицензия: право / мед.', 'healthcare,legal,finance,real_estate,consumer', 'legal', 1500000, 1],
    ['hospitality_venue', 'Hospitality Venue', 'Ресторан / Бистро', 'Restaurant / Bistro', 'Заведение · Кухня', 'consumer,real_estate', 'consumer', 2400000, 6],
    ['specialty_cafe_chain', 'Specialty Cafe Chain', 'Сеть кофеен', 'Multi-unit franchise', 'Сеть точек · Франшиза', 'consumer,real_estate', 'consumer', 2200000, 5],
    ['small_retail_shop', 'Small Retail Shop', 'Малый магазин', 'Local storefront', 'Локальная розница', 'consumer,real_estate', 'consumer', 1400000, 3],
    ['convenience_mini_mart', 'Convenience Mini-Mart', 'Минимаркет', 'Turnkey retail franchise', 'Розничная франшиза', 'consumer,real_estate', 'consumer', 1800000, 5],
    ['trades_contractor', 'Trades & Contracting', 'Подряд и стройка', 'Construction / Ops', 'Строительство / Работы', 'real_estate,consumer,energy,defense', 'real_estate', 1600000, 4],
    ['franchise_unit', 'Franchise Unit', 'Франшиза', 'Lower hazard · Royalty', 'Ниже риск · Роялти', 'consumer,healthcare,real_estate,tech', 'consumer', 2200000, 6],
    ['casino_venue', 'Casino Venue', 'Казино', 'High capex · Licensed', 'Высокий порог · Лицензия', 'consumer,real_estate', 'consumer', 25000000, 14],
  ];
  return rows.map(([id, en, rn, ed, rd, sectorsCsv, defSec, minSeed, initHC]) => ({
    id, name: ru ? rn : en, description: ru ? rd : ed, sectors: sectorsCsv.split(','), default_sector: defSec,
    min_seed_minor: minSeed, init_headcount: initHC, license_tag: '', eligible: true, lock_reason: '',
  }));
}

let selectedLaunchArchetype = 'standard';
let selectedLaunchLicenseTag = '';
let activeLaunchArchetypes: LaunchArchetypeSpec[] = [];

const currentDisplayCcy = (): ReturnType<typeof resolveActiveDisplayCurrency> =>
  resolveActiveDisplayCurrency(((state.bundle && state.bundle.overview) || {}) as Record<string, unknown>, state.displayCurrency);

function resolveLaunchArchetypes(ru: boolean): LaunchArchetypeSpec[] {
  const bizView = (state.domainViews as DomainViewStore).businesses as { meta?: Record<string, unknown> } | undefined;
  const raw = bizView && bizView.meta && Array.isArray(bizView.meta.available_archetypes) ? (bizView.meta.available_archetypes as Record<string, unknown>[]) : [];
  if (!raw.length) return getFallbackLaunchArchetypes(ru);
  return raw.map((a) => ({
    id: String(a.id || 'standard'), name: String(a.name || a.id || 'Standard'), description: String(a.description || ''),
    sectors: Array.isArray(a.sectors) && a.sectors.length ? a.sectors.map(String) : ['tech', 'consumer'],
    default_sector: String(a.default_sector || (Array.isArray(a.sectors) && a.sectors[0]) || 'tech'),
    min_seed_minor: Number(a.min_seed_minor || 1000000), init_headcount: Number(a.init_headcount || 4),
    license_tag: String(a.license_tag || ''), eligible: a.eligible !== false, lock_reason: String(a.lock_reason || ''),
  }));
}

const roundPresetAmount = (v: number): number => (
  v <= 0 ? 1000 : v < 1000 ? Math.ceil(v / 100) * 100 : v < 10000 ? Math.ceil(v / 500) * 500 : v < 100000 ? Math.ceil(v / 1000) * 1000 : Math.ceil(v / 5000) * 5000
);

function updateLaunchFxNote(): void {
  const fxNote = $('biz-launch-fx-note');
  if (!fxNote) return;
  const ccy = currentDisplayCcy();
  if (!ccy.isConvertedFromLocal) { fxNote.textContent = ''; fxNote.classList.add('hidden'); return; }
  const localMajor = Math.round(displayMajorToNativeMinor(Math.max(100, Number(inputVal('biz-launch-capital') || 25000)), ccy.displayPerLocalFx) / 100);
  const localStr = formatDisplayAmountMajor(localMajor, { code: ccy.localCode, symbol: ccy.localSymbol });
  fxNote.textContent = state.lang === 'ru' ? `≈ ${localStr} в местной валюте` : `≈ ${localStr} local settlement`;
  fxNote.classList.remove('hidden');
}

function renderLaunchPresets(minSeedDisplay: number): void {
  const wrap = $('biz-launch-presets');
  if (!wrap) return;
  const ccy = currentDisplayCcy();
  const base = Math.max(1000, roundPresetAmount(minSeedDisplay));
  const curVal = Number(inputVal('biz-launch-capital') || 0);
  wrap.innerHTML = [1, 2, 5, 10].map((m) => {
    const val = roundPresetAmount(base * m);
    return `<button class="${btnClass({ compact: true, activeToggle: Math.abs(curVal - val) < 1, extra: TW.num })}" type="button" data-biz-launch-preset="${val}">${esc(formatDisplayAmountMajor(val, ccy))}</button>`;
  }).join('');
  wrap.querySelectorAll<HTMLElement>('[data-biz-launch-preset]').forEach((btn) => btn.addEventListener('click', () => {
    const capInp = $('biz-launch-capital') as HTMLInputElement | null;
    if (capInp) capInp.value = String(btn.dataset.bizLaunchPreset || base);
    renderLaunchPresets(minSeedDisplay);
    updateLaunchFxNote();
    void refreshBusinessLaunchPreview();
  }));
}

function applySelectedLaunchArchetype(arch: LaunchArchetypeSpec, forceResetCapital: boolean): void {
  const ru = state.lang === 'ru';
  const ccy = currentDisplayCcy();
  selectedLaunchArchetype = arch.id;
  selectedLaunchLicenseTag = arch.license_tag || '';
  const secSel = $('biz-launch-sector') as HTMLSelectElement | null;
  if (secSel && typeof secSel.innerHTML === 'string') {
    const allowed = arch.sectors.length ? arch.sectors : Object.keys(SECTOR_LABELS);
    const prevSec = secSel.value;
    secSel.innerHTML = allowed.map((s) => `<option value="${esc(s)}">${esc(SECTOR_LABELS[s] ? (ru ? SECTOR_LABELS[s][1] : SECTOR_LABELS[s][0]) : s)}</option>`).join('');
    secSel.value = allowed.includes(arch.default_sector) ? arch.default_sector : (allowed.includes(prevSec) ? prevSec : allowed[0]);
  }
  const minSeedDisplay = Math.max(100, Math.ceil(nativeMinorToDisplayMajor(arch.min_seed_minor, ccy.displayPerLocalFx)));
  const capInp = $('biz-launch-capital') as HTMLInputElement | null;
  if (capInp) {
    capInp.min = String(minSeedDisplay);
    const curVal = Number(capInp.value || 0);
    if (forceResetCapital || !Number.isFinite(curVal) || curVal < minSeedDisplay) capInp.value = String(roundPresetAmount(minSeedDisplay));
  }
  renderLaunchPresets(minSeedDisplay);
  updateLaunchFxNote();
}

function renderLaunchArchetypeGrid(): void {
  const grid = $('biz-launch-archetypes');
  if (!grid) return;
  const ru = state.lang === 'ru';
  const ccy = currentDisplayCcy();
  grid.innerHTML = activeLaunchArchetypes.map((arch) => {
    const active = arch.id === selectedLaunchArchetype;
    const minTxt = formatDisplayAmountMajor(Math.max(100, Math.ceil(nativeMinorToDisplayMajor(arch.min_seed_minor, ccy.displayPerLocalFx))), ccy);
    return `<button class="${cx(TW.prioritySelectCard, active && 'active', !arch.eligible && 'is-locked opacity-65')}" type="button" role="radio" aria-checked="${active ? 'true' : 'false'}" data-biz-archetype="${esc(arch.id)}"${arch.lock_reason && !arch.eligible ? ` title="${esc(arch.lock_reason)}"` : ''}><div class="${TW.kvRow}"><span class="${cx(TW.bold, TW.smallNote)}">${icon(ARCHETYPE_ICONS[arch.id] || 'briefcase', TW.icoXs)} ${esc(arch.name)}</span>${!arch.eligible ? icon('lock', TW.icoXs) : ''}</div><span class="${cx(TW.muted, TW.smallNote)}">${esc(arch.description)}</span><span class="${pillClass({ tone: active ? 'accent' : 'subtle', extra: TW.num })}">${esc(ru ? 'Мин.' : 'Min')} ${esc(minTxt)}</span></button>`;
  }).join('');
  grid.querySelectorAll<HTMLElement>('[data-biz-archetype]').forEach((btn) => btn.addEventListener('click', () => {
    const picked = activeLaunchArchetypes.find((a) => a.id === btn.dataset.bizArchetype);
    if (!picked) return;
    applySelectedLaunchArchetype(picked, true);
    renderLaunchArchetypeGrid();
    void refreshBusinessLaunchPreview();
  }));
}

function buildBusinessLaunchPayload(): Record<string, unknown> {
  const ov: OverviewExt = (state.bundle && state.bundle.overview) || {};
  const ccy = currentDisplayCcy();
  const payload: Record<string, unknown> = {
    city_id: Number(ov.city_id || 0), sector_id: inputVal('biz-launch-sector') || 'tech',
    archetype: selectedLaunchArchetype || 'standard',
    seed_capital: displayMajorToNativeMinor(Math.max(100, Number(inputVal('biz-launch-capital') || 25000)), ccy.displayPerLocalFx),
    hire_manager: checkboxChecked('biz-launch-gm'),
  };
  if (selectedLaunchLicenseTag) payload.license_tag = selectedLaunchLicenseTag;
  return payload;
}

async function renderRpcPreviewInto(el: HTMLElement | null, type: string, payload: Record<string, unknown>, loadingEn = 'Calculating preview…', loadingRu = 'Расчёт эффекта…'): Promise<void> {
  if (!el) return;
  const ru = state.lang === 'ru';
  el.innerHTML = `<span class="${TW.muted}">${esc(ru ? loadingRu : loadingEn)}</span>`;
  try { el.innerHTML = renderPreviewSummaryHTML(await rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type, payload }), state.lang); }
  catch { el.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`; }
}

// Business Launch Modal (P0-1 / SA-34 / V32-UI-06 / v4.8.0 Stitch Archetype Modal)
export async function refreshBusinessLaunchPreview(): Promise<void> {
  updateLaunchFxNote();
  await renderRpcPreviewInto($('biz-launch-preview'), 'start_business', buildBusinessLaunchPayload(), 'Calculating preview & odds…', 'Расчёт эффекта и шансов…');
}

export function openBusinessLaunchModal(): void {
  stopAutoPlay(false);
  const ru = state.lang === 'ru';
  const ccy = currentDisplayCcy();
  const capLbl = $('lbl-biz-launch-capital');
  if (capLbl) capLbl.textContent = ru ? `Стартовый капитал (${ccy.code})` : `Seed Capital (${ccy.code})`;
  activeLaunchArchetypes = resolveLaunchArchetypes(ru);
  const defaultArch = activeLaunchArchetypes.find((a) => a.id === selectedLaunchArchetype && a.eligible)
    || activeLaunchArchetypes.find((a) => a.eligible) || activeLaunchArchetypes[0];
  if (defaultArch) {
    selectedLaunchArchetype = defaultArch.id;
    selectedLaunchLicenseTag = defaultArch.license_tag || '';
    if ($('biz-launch-archetypes')) {
      applySelectedLaunchArchetype(defaultArch, false);
      renderLaunchArchetypeGrid();
    } else {
      renderLaunchPresets(Math.max(100, Math.ceil(nativeMinorToDisplayMajor(defaultArch.min_seed_minor, ccy.displayPerLocalFx))));
      updateLaunchFxNote();
    }
  }
  setModalError($('biz-launch-error'), '');
  const dlg = $('dlg-business-launch') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  void refreshBusinessLaunchPreview();
}

export async function submitBusinessLaunchForm(): Promise<void> {
  const b = buildBusinessLaunchPayload();
  await submitModalCommand($('dlg-business-launch') as HTMLDialogElement | null, () => applyCommand('start_business', { city_id: b.city_id, sector_id: b.sector_id, archetype: b.archetype, seed_capital: b.seed_capital, hire_manager: b.hire_manager, ...(b.license_tag ? { license_tag: b.license_tag } : {}) }), 'start_business', {}, { errorEl: $('biz-launch-error'), submitBtn: $('btn-biz-launch-submit') as HTMLButtonElement | null, closeOnSuccess: true });
}

// Unified Tabbed Business Management Modal (P0-2 / V32-UI-20)
let activeLeversBusiness: BusinessItem | null = null;
let activeLeversTab = 'ops';

export function switchBusinessLeversTab(tabKey = 'ops'): void {
  activeLeversTab = ['ops', 'capital', 'growth', 'exit'].includes(tabKey) ? tabKey : 'ops';
  document.querySelectorAll<HTMLElement>('[data-biz-tab]').forEach((b) => {
    const on = b.dataset.bizTab === activeLeversTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['ops', 'capital', 'growth', 'exit'].forEach((k) => { $(`biz-pane-${k}`)?.classList.toggle('hidden', k !== activeLeversTab); });
  $('btn-biz-levers-apply')?.classList.toggle('hidden', activeLeversTab !== 'ops');
  if (activeLeversTab === 'ops') void refreshBusinessOpsPreview();
  if (activeLeversTab === 'capital') void refreshBusinessCapitalPreview();
}

function readBusinessLeversPayload(biz: BusinessItem): Record<string, unknown> {
  const n = (id: string, fb: unknown): number => Number(($(`${id}`) as HTMLInputElement | null)?.value ?? fb);
  return {
    business_id: Number(biz.entity_id),
    headcount: Math.max(0, Number(($('biz-lev-hc') as HTMLInputElement | null)?.value || biz.headcount || 0)),
    pricing_lever: n('biz-lev-pricing', biz.pricing_lever ?? 0),
    marketing_lever: n('biz-lev-marketing', biz.marketing_lever ?? 0.1),
    reinvest_lever: n('biz-lev-reinvest', biz.reinvest_lever ?? 0.2),
    has_gm: checkboxChecked('biz-lev-gm'),
  };
}

export async function refreshBusinessOpsPreview(): Promise<void> {
  if (!activeLeversBusiness) return;
  await renderRpcPreviewInto($('biz-ops-preview'), 'set_business_levers', readBusinessLeversPayload(activeLeversBusiness));
}

export async function refreshBusinessCapitalPreview(): Promise<void> {
  if (!activeLeversBusiness) return;
  const amtMajor = Math.max(100, Number(inputVal('biz-inject-amount') || 10000));
  await renderRpcPreviewInto($('biz-capital-preview'), 'inject_business_capital', {
    business_id: Number(activeLeversBusiness.entity_id),
    amount: displayMajorToNativeMinor(amtMajor, currentDisplayCcy().displayPerLocalFx),
  });
}

function renderBusinessLeversSubTabs(biz: BusinessItem, bizCcy: string): void {
  const ru = state.lang === 'ru';
  const ov: OverviewExt = (state.bundle && state.bundle.overview) || {};
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const bid = Number(biz.entity_id);
  const dlg = $('dlg-business-levers') as HTMLDialogElement | null;
  const errEl = $('biz-levers-error');
  const subCls = 'sub-card form-stack bg-surface-2 border border-border rounded-md-plus py-2-5 px-3 flex flex-col gap-2-5 min-w-0';
  const runCmd = (cmd: string, payload: Record<string, unknown>, btn: HTMLButtonElement | null): void => {
    void submitModalCommand(dlg, () => applyCommand(cmd, payload), cmd, {}, { errorEl: errEl, submitBtn: btn });
  };

  const presetsWrap = $('biz-inject-presets');
  if (presetsWrap) {
    presetsWrap.innerHTML = [5000, 25000, 100000, 500000].map((v) =>
      `<button class="${btnClass({ card: true })}" type="button" data-biz-inj-preset="${v}">${esc(v.toLocaleString('en-US'))} ${esc(bizCcy)}</button>`
    ).join('');
    presetsWrap.querySelectorAll<HTMLElement>('[data-biz-inj-preset]').forEach((b) => b.addEventListener('click', () => {
      const injEl = $('biz-inject-amount') as HTMLInputElement | null;
      if (injEl) injEl.value = String(b.dataset.bizInjPreset || '');
      void refreshBusinessCapitalPreview();
    }));
  }

  const debtSec = $('biz-debt-section');
  if (debtSec) {
    debtSec.innerHTML = `<div class="${TW.sectionTitle}">${esc(ru ? 'Корпоративный долг и раунд финансирования' : 'Corporate Debt & Equity Round')}</div>
      <label class="${TW.fieldLabel}" for="biz-debt-amount"><span>${esc(ru ? `Сумма кредита (${bizCcy})` : `Debt Facility Amount (${bizCcy})`)}</span><input id="biz-debt-amount" class="${cx(TW.textInput, TW.num)}" type="number" min="1000" step="5000" value="50000"></label>
      <div id="biz-debt-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Укажите сумму для расчёта условий.' : 'Enter an amount to preview terms.')}</div>
      <div class="${TW.actionRow}"><button id="btn-biz-take-debt" class="${btnClass({ card: true })}" type="button">${esc(ru ? `Взять кредит (${bizCcy})` : `Take Debt (${bizCcy})`)}</button><button id="btn-biz-raise-round" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Привлечь раунд инвестиций' : 'Raise Equity Round')}</button></div>`;
    const debtInp = debtSec.querySelector<HTMLInputElement>('#biz-debt-amount');
    const debtPrev = debtSec.querySelector('#biz-debt-preview');
    debtInp?.addEventListener('input', () => {
      void renderRpcPreviewInto(debtPrev as HTMLElement | null, 'take_business_debt', { business_id: bid, amount: displayMajorToNativeMinor(Math.max(1000, Number(debtInp.value || 50000)), ccy.displayPerLocalFx) });
    });
    const takeBtn = debtSec.querySelector<HTMLButtonElement>('#btn-biz-take-debt');
    takeBtn?.addEventListener('click', () => runCmd('take_business_debt', { business_id: bid, amount: displayMajorToNativeMinor(Math.max(1000, Number((debtInp && debtInp.value) || 50000)), ccy.displayPerLocalFx) }, takeBtn));
    const roundBtn = debtSec.querySelector<HTMLButtonElement>('#btn-biz-raise-round');
    roundBtn?.addEventListener('click', () => runCmd('raise_funding_round', { business_id: bid, secondary_pct: 0 }, roundBtn));
  }

  const growthSec = $('biz-growth-section');
  if (growthSec) {
    const countries = normalizeCountryList(state.worldCountries, state.bundle && state.bundle.countries);
    const subTargets = countries.length
      ? countries.slice(0, 60).map((c) => ({ iso3: c.iso3, name: c.country_name || localizeCountryISO(c.iso3, c.iso3, state.lang) }))
      : ['SGP', 'GBR', 'DEU', 'CHE', 'USA', 'ARE', 'NLD', 'IRL', 'JPN'].map((iso) => ({ iso3: iso, name: localizeCountryISO(iso, iso, state.lang) }));
    const adultContacts = (((state.bundle && state.bundle.contacts) || []) as SocialContactExt[]).filter((c) => c && c.alive !== false && Number(c.age_years ?? 18) >= 18);
    const mktView = (state.domainViews as DomainViewStore).markets as MarketsDomainView | undefined;
    const mkts = (mktView && Array.isArray(mktView.items) ? mktView.items : null) || (state.bundle && state.bundle.markets) || [];
    growthSec.innerHTML = `
      <div class="${subCls}"><div class="${TW.sectionTitle}">${esc(ru ? 'Международная экспансия и франшиза' : 'Foreign Subsidiary & Franchising')}</div><div class="${TW.formRow}"><select id="biz-sub-country" class="${TW.textInput}">${subTargets.map((c) => `<option value="${esc(c.iso3)}">${esc(c.name)}</option>`).join('')}</select><button id="btn-biz-foreign-sub" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Открыть филиал' : 'Open Foreign Sub')}</button><button id="btn-biz-franchise" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Франшиза' : 'Franchise')}</button></div></div>
      <div class="${subCls}"><div class="${TW.sectionTitle}">${esc(ru ? 'Пригласить сооснователя' : 'Recruit Co-Founder')}</div>${adultContacts.length ? `<div class="${TW.formRow}"><select id="biz-cofounder-select" class="${TW.textInput}">${adultContacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name || c.full_name || `#${c.entity_id}`)}</option>`).join('')}</select><input id="biz-cofounder-bps" class="${cx(TW.textInput, TW.uMw96, TW.num)}" type="number" min="100" max="4900" step="100" value="1500"><button id="btn-biz-cofounder" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Пригласить' : 'Recruit')}</button></div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет подходящих совершеннолетних контактов.' : 'No eligible adult contacts available.')}</div>`}</div>
      <div class="${subCls}"><div class="${TW.sectionTitle}">${esc(ru ? 'Поглощение компании (M&A)' : 'Acquire Firm (M&A)')}</div>${mkts.length ? `<div class="${TW.formRow}"><select id="biz-acquire-select" class="${TW.textInput}">${mkts.map((m) => `<option value="${esc(m.entity_id)}">${esc(m.name || m.ticker || `#${m.entity_id}`)}</option>`).join('')}</select><button id="btn-biz-acquire" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Поглотить' : 'Acquire Firm')}</button></div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Откройте раздел «Рынки», чтобы выбрать целевую компанию.' : 'Open Markets first to load acquisition targets.')}</div>`}</div>`;
    const subBtn = growthSec.querySelector<HTMLButtonElement>('#btn-biz-foreign-sub');
    subBtn?.addEventListener('click', () => runCmd('open_foreign_subsidiary', { business_id: bid, target_iso3: growthSec.querySelector<HTMLSelectElement>('#biz-sub-country')?.value || 'SGP' }, subBtn));
    const franBtn = growthSec.querySelector<HTMLButtonElement>('#btn-biz-franchise');
    franBtn?.addEventListener('click', () => runCmd('launch_franchise_network', { business_id: bid }, franBtn));
    const cfBtn = growthSec.querySelector<HTMLButtonElement>('#btn-biz-cofounder');
    cfBtn?.addEventListener('click', () => {
      const cid = Number(growthSec.querySelector<HTMLSelectElement>('#biz-cofounder-select')?.value || 0);
      const bps = Math.max(100, Math.min(4900, Number(growthSec.querySelector<HTMLInputElement>('#biz-cofounder-bps')?.value || 1500)));
      if (cid > 0) runCmd('recruit_cofounder', { business_id: bid, person_id: cid, equity_bps: bps }, cfBtn);
    });
    const acqBtn = growthSec.querySelector<HTMLButtonElement>('#btn-biz-acquire');
    acqBtn?.addEventListener('click', () => {
      const tid = Number(growthSec.querySelector<HTMLSelectElement>('#biz-acquire-select')?.value || 0);
      if (tid > 0) runCmd('acquire_firm', { buyer_business_id: bid, target_firm_id: tid, funding_mix: 'cash' }, acqBtn);
    });
  }

  const exitSec = $('biz-exit-section');
  if (exitSec) {
    exitSec.innerHTML = `
      <div class="${subCls}"><div class="${TW.sectionTitle}">${esc(ru ? 'Выход на биржу и передача наследнику' : 'IPO & Family Succession')}</div><div class="${TW.actionRow}"><button id="btn-biz-ipo" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Провести IPO' : 'Launch IPO')}</button><button id="btn-biz-handover" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Передать наследнику' : 'Handover to Heir')}</button></div></div>
      <div class="${subCls}"><div class="${TW.sectionTitle}">${esc(ru ? 'Продажа или закрытие компании' : 'Sell or Exit Business')}</div><div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Полный выход ликвидирует вашу долю и переводит выручку на личный счёт.' : 'Exiting sells your ownership stake and credits proceeds to your personal account.')}</div><div class="${TW.actionRow}"><button id="btn-biz-exit-now" class="${btnClass({ variant: 'danger', card: true })}" type="button">${esc(ru ? 'Выйти из бизнеса' : 'Exit Business')}</button></div></div>`;
    const ipoBtn = exitSec.querySelector<HTMLButtonElement>('#btn-biz-ipo');
    ipoBtn?.addEventListener('click', () => runCmd('take_company_public', { business_id: bid, secondary_sell_pct: 10 }, ipoBtn));
    const handBtn = exitSec.querySelector<HTMLButtonElement>('#btn-biz-handover');
    handBtn?.addEventListener('click', () => runCmd('handover_business', { business_id: bid }, handBtn));
    const exitBtn = exitSec.querySelector<HTMLButtonElement>('#btn-biz-exit-now');
    exitBtn?.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Подтвердить выход из бизнеса' : 'Confirm Business Exit',
        message: ru ? `Вы уверены, что хотите продать или закрыть «${biz.name}»?` : `Are you sure you want to sell or exit "${biz.name}"?`,
        confirmLabel: ru ? 'Выйти из бизнеса' : 'Exit Business', cancelLabel: ru ? 'Отмена' : 'Cancel', danger: true,
      });
      if (ok) runCmd('exit_business', { business_id: bid }, exitBtn);
    });
  }
}

export function openBusinessLeversModal(biz: BusinessItem | null | undefined, initialTabOrFocusCapital: boolean | string = false): void {
  if (!biz) return;
  stopAutoPlay(false);
  activeLeversBusiness = biz;
  const ru = state.lang === 'ru';
  const bizCcy = currentDisplayCcy().code;
  const setTxt = (id: string, txt: string): void => { const el = $(id); if (el) el.textContent = txt; };
  setTxt('lbl-biz-inject-amount', ru ? `Сумма вложения (${bizCcy})` : `Injection Amount (${bizCcy})`);
  setTxt('btn-biz-inject-submit', ru ? `Внести капитал (${bizCcy})` : `Inject Capital (${bizCcy})`);
  setTxt('biz-levers-summary', `${biz.name} · ${ru ? 'Штат' : 'Staff'}: ${biz.headcount || 0}${biz.max_headcount ? `/${biz.max_headcount}` : ''}`);
  const vals: readonly [string, string][] = [
    ['biz-lev-hc', String(Number(biz.headcount || 1))], ['biz-lev-pricing', String(Number(biz.pricing_lever ?? 0))],
    ['biz-lev-marketing', String(Number(biz.marketing_lever ?? 0.1))], ['biz-lev-reinvest', String(Number(biz.reinvest_lever ?? 0.2))],
  ];
  vals.forEach(([id, v]) => { const inp = $(id) as HTMLInputElement | null; if (inp) inp.value = v; });
  const gmEl = $('biz-lev-gm') as HTMLInputElement | null;
  if (gmEl) gmEl.checked = Boolean(biz.has_gm);
  setModalError($('biz-levers-error'), '');
  renderBusinessLeversSubTabs(biz, bizCcy);
  const startTab = typeof initialTabOrFocusCapital === 'string' ? initialTabOrFocusCapital : (initialTabOrFocusCapital ? 'capital' : 'ops');
  switchBusinessLeversTab(startTab);
  const dlg = $('dlg-business-levers') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  if (startTab === 'capital') ($('biz-inject-amount') as HTMLInputElement | null)?.focus();
}

export async function submitBusinessLeversForm(): Promise<void> {
  if (!activeLeversBusiness) return;
  const payload = readBusinessLeversPayload(activeLeversBusiness);
  await submitModalCommand($('dlg-business-levers') as HTMLDialogElement | null, () => applyCommand('set_business_levers', payload), 'set_business_levers', payload, { errorEl: $('biz-levers-error'), submitBtn: $('btn-biz-levers-apply') as HTMLButtonElement | null, closeOnSuccess: true });
}

export async function submitBusinessCapitalForm(): Promise<void> {
  const biz = activeLeversBusiness;
  if (!biz) return;
  const major = Math.max(1000, Number(inputVal('biz-inject-amount') || 10000));
  await submitModalCommand($('dlg-business-levers') as HTMLDialogElement | null, () => applyCommand('inject_business_capital', { business_id: Number(biz.entity_id), amount: displayMajorToNativeMinor(major, currentDisplayCcy().displayPerLocalFx) }), 'inject_business_capital', {}, { errorEl: $('biz-levers-error'), submitBtn: $('btn-biz-inject-submit') as HTMLButtonElement | null, closeOnSuccess: true });
}
