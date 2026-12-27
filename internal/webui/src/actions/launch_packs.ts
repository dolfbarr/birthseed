/* Character Creation Studio, Mod/Locale Packs, Replay Export/Verify & Licenses */

import {
  state,
  $,
  showToast,
  resetTimelineCaches,
  markTabsDirty,
} from '../state.js';
import { formatRPCError, setButtonLoading } from '../format.js';
import { rpc } from '../rpc.js';
import { humanizeEnum, localizeCountryISO } from '../i18n_ui.js';
import {
  renderLaunchModal,
  renderPackManagerCard,
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
} from '../render_launch.js';
import { renderReplayVerifyReport, renderLicensesModalText } from '../render_tools.js';
import { actionsBus, closeMainMenu } from './bus.js';
import { stopAutoPlay } from './visibility_playback.js';
import { hydrateActiveTab } from './hydration.js';
import { loadTimeline } from './commands.js';
import type { NamePoolResponseDTO } from '../types/app.js';
import type { LicensesResponse } from '../types/renderers.js';
import type {
  ActionsStateExt,
  DesktopSaveResult,
  ErrorLikeInput,
  LaunchCatalogExt,
  LaunchModalHandlers,
  LaunchOptionsDTO,
  PacksInfoData,
  PacksValidateResponse,
  PresetsMutationResponse,
  ReplayExportResponse,
  ReplayVerifyResponse,
  TimelineMutationResponse,
  WeeklySummaryData,
  WildcardRollResponse,
} from '../types/actions.js';

const extState = (): ActionsStateExt => state as ActionsStateExt;

function inputVal(id: string): string {
  const el = $(id) as HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement | null;
  return (el && el.value) || '';
}

function checkboxChecked(id: string): boolean {
  const el = $(id) as HTMLInputElement | null;
  return Boolean(el && el.checked);
}

function isDesktopSaveConfirmed(res: DesktopSaveResult): boolean {
  if (!res) return false;
  if (typeof res === 'string') return res.trim().length > 0;
  if (typeof res === 'object') {
    if (res.canceled === true || res.cancelled === true) return false;
    if (typeof res.saved === 'boolean') return res.saved;
    return Boolean(res.path);
  }
  return Boolean(res);
}

export function launchModalHandlers(): LaunchModalHandlers {
  return {
    onResume: async (tlId: string): Promise<void> => {
      const dlg = $('dlg-launch') as HTMLDialogElement | null;
      if (dlg && dlg.open) dlg.close();
      await loadTimeline(tlId);
    },
    onTogglePack: async (packId: string): Promise<void> => togglePackID(packId),
    onStudioContextChange: async (): Promise<NamePoolResponseDTO | null> => refreshStudioNamePool(),
  };
}

function collectStudioLaunchPayload(): LaunchOptionsDTO {
  const s = extState();
  const mode = state.launchMode || 'custom_birth';
  const ironman = checkboxChecked('launch-ironman-chk');
  const launch: LaunchOptionsDTO = { mode, ironman };
  const birthEra = inputVal('launch-birth-era').trim();
  if (birthEra) launch.birth_era = birthEra;
  if (mode === 'random_birth') {
    launch.birth_region = state.launchRegion || 'whole_world';
  } else if (mode === 'custom_birth') {
    launch.city_def_id = state.launchCityId || '';
    launch.country_iso3 = state.launchCountryIso3 || '';
    launch.family_wealth_class = inputVal('launch-family-class');
    launch.biological_sex = inputVal('launch-bio-sex');
    launch.gender_identity = inputVal('launch-gender');
    launch.romantic_orientation = inputVal('launch-orientation');
    launch.quick_start_preset = inputVal('launch-quick-start');
    launch.ethnicity_override = inputVal('launch-ethnicity');
    launch.secondary_ethnicity_override = inputVal('launch-secondary-ethnicity');
    launch.religion_override = inputVal('launch-religion');
    launch.religiosity_override = inputVal('launch-religiosity');
    launch.family_structure = inputVal('launch-family-structure');
    launch.multiple_birth_mode = inputVal('launch-multiple-birth');
    launch.social_stratum_override = inputVal('launch-social-stratum');
    launch.traditional_livelihood_override = inputVal('launch-livelihood');
    launch.birth_registered_override = inputVal('launch-birth-reg');
    launch.banking_tier_override = inputVal('launch-banking-tier');
    launch.disability_override = inputVal('launch-disability');
    const bmVal = Number(inputVal('launch-birth-month') || 0);
    if (bmVal >= 1 && bmVal <= 12) launch.birth_month = bmVal;
    const givenEN = inputVal('launch-given-en').trim();
    const patEN = inputVal('launch-patronym-en').trim();
    const sur1EN = inputVal('launch-surname1-en').trim();
    const sur2EN = inputVal('launch-surname2-en').trim();
    if (givenEN) launch.custom_given_en = givenEN;
    if (s.studioGivenRU && givenEN === s.studioGivenEN) launch.custom_given_ru = s.studioGivenRU;
    if (patEN) launch.custom_patronymic_en = patEN;
    if (s.studioPatronymRU && patEN === s.studioPatronymEN) launch.custom_patronymic_ru = s.studioPatronymRU;
    if (sur1EN) launch.custom_surname1_en = sur1EN;
    if (s.studioSurname1RU && sur1EN === s.studioSurname1EN) launch.custom_surname1_ru = s.studioSurname1RU;
    if (sur2EN) launch.custom_surname2_en = sur2EN;
    if (s.studioSurname2RU && sur2EN === s.studioSurname2EN) launch.custom_surname2_ru = s.studioSurname2RU;
    const studioMode = inputVal('launch-studio-mode');
    if (studioMode) {
      launch.studio_mode = studioMode;
      launch.innate_intellect = Number(inputVal('launch-attr-int') || 10);
      launch.innate_physique = Number(inputVal('launch-attr-phy') || 10);
      launch.innate_charisma = Number(inputVal('launch-attr-cha') || 10);
      launch.innate_willpower = Number(inputVal('launch-attr-wil') || 10);
      launch.innate_luck = Number(inputVal('launch-attr-luk') || 10);
    }
    const ageVal = Number(inputVal('launch-age-input') || 0);
    if (ageVal > 0) launch.starting_age = ageVal;
    const cashMajor = Number(inputVal('launch-cash-input') || 0);
    if (cashMajor > 0) launch.starting_cash_minor = String(Math.round(cashMajor * 100));
  } else if (mode === 'scenario') {
    launch.scenario_id = state.launchScenarioId || '';
  }
  return launch;
}

function applyLaunchDTOToStudioForm(dto: LaunchOptionsDTO | null | undefined): void {
  if (!dto) return;
  const setVal = (id: string, val: string | number | null | undefined): void => {
    const el = $(id) as HTMLInputElement | HTMLSelectElement | null;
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
  const ironChk = $('launch-ironman-chk') as HTMLInputElement | null;
  if (ironChk) ironChk.checked = Boolean(dto.ironman);
  renderStudioAttributeSummary();
}

export async function refreshStudioNamePool(customSeed?: number | string): Promise<NamePoolResponseDTO | null> {
  try {
    const s = extState();
    const givenEN = inputVal('launch-given-en').trim();
    const patEN = inputVal('launch-patronym-en').trim();
    const sur1EN = inputVal('launch-surname1-en').trim();
    const sur2EN = inputVal('launch-surname2-en').trim();
    const req = {
      lang: state.lang,
      iso3: state.launchCountryIso3 || 'USA',
      city_def_id: state.launchCityId || '',
      ethnicity_id: inputVal('launch-ethnicity'),
      religion_id: inputVal('launch-religion'),
      biological_sex: inputVal('launch-bio-sex') || 'female',
      birth_era: inputVal('launch-birth-era') || '2026',
      limit: 50,
      seed: customSeed || (216000 + state.studioRollSeq),
      preview_given_en: givenEN,
      preview_given_ru: (s.studioGivenRU && givenEN === s.studioGivenEN) ? s.studioGivenRU : '',
      preview_patronym_en: patEN,
      preview_patronym_ru: (s.studioPatronymRU && patEN === s.studioPatronymEN) ? s.studioPatronymRU : '',
      preview_surname1_en: sur1EN,
      preview_surname1_ru: (s.studioSurname1RU && sur1EN === s.studioSurname1EN) ? s.studioSurname1RU : '',
      preview_surname2_en: sur2EN,
      preview_surname2_ru: (s.studioSurname2RU && sur2EN === s.studioSurname2EN) ? s.studioSurname2RU : '',
    };
    const res = await rpc<NamePoolResponseDTO>('query.name_pool', req);
    state.studioNamePool = res;
    renderStudioPreview(res);
    return res;
  } catch {
    return null;
  }
}

export async function rollStudioName(part: string = 'full'): Promise<void> {
  const s = extState();
  state.studioRollSeq = (state.studioRollSeq || 1) + 1;
  const rollSeed = (Date.now() & 0xfffffff) + state.studioRollSeq * 97;
  const res = await refreshStudioNamePool(rollSeed);
  if (!res) return;
  if (part === 'given' || part === 'full') {
    const el = $('launch-given-en') as HTMLInputElement | null;
    if (el) el.value = res.rolled_given_en || '';
    s.studioGivenEN = res.rolled_given_en || '';
    s.studioGivenRU = res.rolled_given_ru || '';
  }
  if (part === 'surname' || part === 'full') {
    const s1 = $('launch-surname1-en') as HTMLInputElement | null;
    const s2 = $('launch-surname2-en') as HTMLInputElement | null;
    if (s1) s1.value = res.rolled_surname1_en || '';
    if (s2) s2.value = res.rolled_surname2_en || '';
    s.studioSurname1EN = res.rolled_surname1_en || '';
    s.studioSurname1RU = res.rolled_surname1_ru || '';
    s.studioSurname2EN = res.rolled_surname2_en || '';
    s.studioSurname2RU = res.rolled_surname2_ru || '';
  }
  const patEl = $('launch-patronym-en') as HTMLInputElement | null;
  if (part === 'full' && patEl) {
    patEl.value = res.rolled_patronym_en || '';
    s.studioPatronymEN = res.rolled_patronym_en || '';
    s.studioPatronymRU = res.rolled_patronym_ru || '';
  }
  await refreshStudioNamePool(rollSeed);
}

export async function triggerWildcardRoll(): Promise<void> {
  try {
    state.studioRollSeq = (state.studioRollSeq || 1) + 1;
    const res = await rpc<WildcardRollResponse>('query.wildcard_roll', {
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
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function saveStudioPreset(): Promise<void> {
  const nameInp = $('studio-preset-name') as HTMLInputElement | null;
  const name = ((nameInp && nameInp.value) || '').trim();
  if (!name) {
    showToast(state.lang === 'ru' ? 'Введите название пресета.' : 'Enter a preset name first.', true);
    return;
  }
  try {
    const launch = collectStudioLaunchPayload();
    launch.mode = 'custom_birth';
    const res = await rpc<PresetsMutationResponse>('presets.save', { name, launch });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
    if (nameInp) nameInp.value = '';
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function selectStudioPreset(presetId: string): Promise<void> {
  if (!presetId) return;
  const found = (state.studioPresets || []).find((p) => p.id === presetId);
  if (!found || !found.launch) return;
  applyLaunchDTOToStudioForm(found.launch);
  await refreshStudioNamePool();
  renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
}

export async function deleteStudioPreset(): Promise<void> {
  const sel = $('studio-preset-select') as HTMLSelectElement | null;
  const id = (sel && sel.value) || '';
  if (!id) {
    showToast(state.lang === 'ru' ? 'Выберите пресет для удаления.' : 'Select a preset to delete.', true);
    return;
  }
  try {
    const res = await rpc<PresetsMutationResponse>('presets.delete', { id });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function openLaunchModal(): Promise<void> {
  stopAutoPlay(false);
  closeMainMenu();
  const intDlg = $('dlg-interrupt') as HTMLDialogElement | null;
  if (intDlg && intDlg.open) intDlg.close();
  const dlg = $('dlg-launch') as HTMLDialogElement | null;
  if (dlg && !dlg.open) dlg.showModal();
  const q = inputVal('launch-city-search');
  try {
    const [cat, packs, wk, presetsRes] = await Promise.all([
      rpc<LaunchCatalogExt>('query.launch_catalog', { lang: state.lang, query: q, limit: 40 }),
      rpc<PacksInfoData>('packs.list', {}),
      rpc<WeeklySummaryData>('challenge.weekly', {}),
      rpc<PresetsMutationResponse>('presets.list', {}).catch((): PresetsMutationResponse => ({ presets: [] })),
    ]);
    state.launchCatalog = cat;
    state.packsInfo = packs;
    state.weeklySummary = wk;
    state.studioPresets = (presetsRes && presetsRes.presets) || [];
    if (!state.launchCityId && cat && cat.cities && cat.cities.length) {
      state.launchCityId = cat.cities[0].city_id || '';
      state.launchCountryIso3 = cat.cities[0].country_iso3 || '';
    }
    if (!state.launchScenarioId && cat && cat.scenarios && cat.scenarios.length) {
      state.launchScenarioId = cat.scenarios[0].id;
    }
    renderLaunchModal(cat, packs, wk, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
    await refreshStudioNamePool();
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function searchLaunchCities(query: string): Promise<void> {
  try {
    const cat = await rpc<LaunchCatalogExt>('query.launch_catalog', { lang: state.lang, query, limit: 40 });
    state.launchCatalog = cat;
    renderLaunchModal(cat, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function submitLaunchNewWorld(): Promise<void> {
  const btn = $('btn-launch-begin') as HTMLButtonElement | null;
  setButtonLoading(btn, true);
  try {
    stopAutoPlay(false);
    const mode = state.launchMode || 'random_birth';
    const seed = inputVal('launch-seed-input').trim();
    const launch = collectStudioLaunchPayload();
    const cat = state.launchCatalog as LaunchCatalogExt | null;
    let name = state.lang === 'ru' ? 'Новая жизнь' : 'New Life';
    if (mode === 'random_birth') {
      const regObj = cat && Array.isArray(cat.regions)
        ? cat.regions.find((r) => r.key === launch.birth_region)
        : null;
      const regLabel = (regObj && regObj.label) || humanizeEnum(launch.birth_region || 'whole_world');
      name = state.lang === 'ru' ? `Случайное рождение · ${regLabel}` : `Random · ${regLabel}`;
    } else if (mode === 'custom_birth') {
      const countryLabel = launch.country_iso3 ? localizeCountryISO(launch.country_iso3, '', state.lang) : '';
      name = launch.custom_given_en
        ? `${launch.custom_given_en}${launch.custom_surname1_en ? ` ${launch.custom_surname1_en}` : ''}`
        : (countryLabel ? `${state.lang === 'ru' ? 'Конструктор' : 'Studio'} · ${countryLabel}` : (state.lang === 'ru' ? 'Конструктор жизни' : 'Custom Birth Studio'));
    } else if (mode === 'scenario') {
      const scObj = cat && Array.isArray(cat.scenarios)
        ? cat.scenarios.find((s) => s.id === launch.scenario_id)
        : null;
      const scTitle = (scObj && scObj.title) || humanizeEnum(launch.scenario_id || '');
      name = `${state.lang === 'ru' ? 'Сценарий' : 'Scenario'}: ${scTitle}`;
    }
    const res = await rpc<TimelineMutationResponse>('timeline.create', { name, seed, launch });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || state.timelineId;
    state.bundle = res.workstation ?? null;
    markTabsDirty();
    const dlg = $('dlg-launch') as HTMLDialogElement | null;
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  } finally {
    setButtonLoading(btn, false);
  }
}

export async function togglePackID(packId: string): Promise<void> {
  const info = state.packsInfo as PacksInfoData | null;
  if (!info) return;
  const active = new Set<string>(info.enabled_ids || []);
  if (active.has(packId)) active.delete(packId);
  else active.add(packId);
  try {
    const res = await rpc<TimelineMutationResponse>('packs.apply', { pack_ids: Array.from(active) });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || 'main';
    state.bundle = res.workstation ?? null;
    state.packsInfo = await rpc<PacksInfoData>('packs.list', {});
    renderPackManagerCard(state.packsInfo, launchModalHandlers());
    markTabsDirty();
    showToast(`${state.lang === 'ru' ? 'Конфигурация пакетов обновлена' : 'Updated pack configuration'} · ${packId}`);
    await hydrateActiveTab();
    actionsBus.renderAll();
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function validateAllPacks(): Promise<void> {
  try {
    const rep = await rpc<PacksValidateResponse>('packs.validate', {});
    if (rep.ok) showToast(`${state.lang === 'ru' ? 'Пакеты проверены' : 'Pack validation OK'} · ${(rep.order || []).join(', ')}`);
    else showToast(`${state.lang === 'ru' ? 'Найдено проблем в пакетах' : 'Pack validation issues'}: ${(rep.diagnostics || []).length}`, true);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function exportActiveReplay(): Promise<boolean | void> {
  try {
    const res = await rpc<ReplayExportResponse>('replay.export', { timeline_id: state.timelineId });
    const raw = JSON.stringify(res.bundle || {}, null, 2);
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
      const saveRes = await globalThis.birthseedDesktop.saveTextFile(`birthseed_replay_${state.timelineId}.json`, raw) as DesktopSaveResult;
      if (!isDesktopSaveConfirmed(saveRes)) {
        if (saveRes && typeof saveRes === 'object' && saveRes.error) {
          showToast(formatRPCError(saveRes.error, state.lang), true);
        }
        return false;
      }
    } else {
      const blob = new Blob([raw], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_replay_${state.timelineId}.json`;
      a.click();
      URL.revokeObjectURL(url);
    }
    showToast(`${state.lang === 'ru' ? 'Экспортирован повтор' : 'Exported deterministic replay'} · ${state.timelineId}`);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function verifyReplayJSON(rawText: string): Promise<void> {
  try {
    const parsed: unknown = JSON.parse(rawText);
    const rep = await rpc<ReplayVerifyResponse>('replay.verify', { bundle: parsed });
    renderReplayVerifyReport(rep);
    showToast(
      rep.verified
        ? (state.lang === 'ru' ? 'Повтор проверен побитово' : 'Replay verified bit-exact')
        : `${state.lang === 'ru' ? 'Расхождение повтора' : 'Replay mismatch'}: ${rep.error || 'failed'}`,
      !rep.verified,
    );
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : String(e ?? '');
    showToast(`${state.lang === 'ru' ? 'Некорректный JSON повтора' : 'Invalid replay JSON'}: ${msg}`, true);
  }
}

export async function loadBundledLicenses(): Promise<void> {
  try {
    const res = await rpc<LicensesResponse>('meta.licenses', {});
    renderLicensesModalText(res);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}
