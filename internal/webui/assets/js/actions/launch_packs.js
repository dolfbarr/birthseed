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
import { renderScenarioOptions } from '../render_panels.js';
import {
  renderLaunchModal,
  renderPackManagerCard,
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
} from '../render_launch.js';
import { renderReplayVerifyReport, renderLicensesModalText } from '../render_tools.js';
import { stopAutoPlay } from './visibility_playback.js';
import { renderAll, refreshActionsHub, refreshLocaleCatalog } from './hub_render.js';
import { resync, hydrateActiveTab } from './hydration.js';
import { loadTimeline, startDemoPreset, switchCenterTab } from './commands.js';
import { closeMainMenu } from './modals_business.js';

function isDesktopSaveConfirmed(res) {
  if (!res) return false;
  if (typeof res === 'string') return res.trim().length > 0;
  if (typeof res === 'object') {
    if (res.canceled === true || res.cancelled === true) return false;
    if (typeof res.saved === 'boolean') return res.saved;
    return Boolean(res.path);
  }
  return Boolean(res);
}

export function launchModalHandlers() {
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
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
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
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function selectStudioPreset(presetId) {
  if (!presetId) return;
  const found = (state.studioPresets || []).find((p) => p.id === presetId);
  if (!found || !found.launch) return;
  applyLaunchDTOToStudioForm(found.launch);
  await refreshStudioNamePool();
  renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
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
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function openLaunchModal() {
  stopAutoPlay(false);
  closeMainMenu();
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
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function searchLaunchCities(query) {
  try {
    const cat = await rpc('query.launch_catalog', { lang: state.lang, query, limit: 40 });
    state.launchCatalog = cat;
    renderLaunchModal(cat, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function submitLaunchNewWorld() {
  const btn = $('btn-launch-begin');
  setButtonLoading(btn, true);
  try {
    stopAutoPlay(false);
    const mode = state.launchMode || 'random_birth';
    const seed = (($('launch-seed-input') && $('launch-seed-input').value) || '').trim();
    const launch = collectStudioLaunchPayload();
    let name = state.lang === 'ru' ? 'Новая жизнь' : 'New Life';
    if (mode === 'random_birth') {
      const regObj = state.launchCatalog && Array.isArray(state.launchCatalog.regions)
        ? state.launchCatalog.regions.find((r) => r.key === launch.birth_region)
        : null;
      const regLabel = (regObj && regObj.label) || humanizeEnum(launch.birth_region || 'whole_world');
      name = state.lang === 'ru' ? `Случайное рождение · ${regLabel}` : `Random · ${regLabel}`;
    } else if (mode === 'custom_birth') {
      const countryLabel = launch.country_iso3 ? localizeCountryISO(launch.country_iso3, '', state.lang) : '';
      name = launch.custom_given_en
        ? `${launch.custom_given_en}${launch.custom_surname1_en ? ` ${launch.custom_surname1_en}` : ''}`
        : (countryLabel ? `${state.lang === 'ru' ? 'Конструктор' : 'Studio'} · ${countryLabel}` : (state.lang === 'ru' ? 'Конструктор жизни' : 'Custom Birth Studio'));
    } else if (mode === 'scenario') {
      const scObj = state.launchCatalog && Array.isArray(state.launchCatalog.scenarios)
        ? state.launchCatalog.scenarios.find((s) => s.id === launch.scenario_id)
        : null;
      const scTitle = (scObj && scObj.title) || humanizeEnum(launch.scenario_id || '');
      name = `${state.lang === 'ru' ? 'Сценарий' : 'Scenario'}: ${scTitle}`;
    }
    const res = await rpc('timeline.create', { name, seed, launch });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    const dlg = $('dlg-launch');
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  } finally {
    setButtonLoading(btn, false);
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
    showToast(`${state.lang === 'ru' ? 'Конфигурация пакетов обновлена' : 'Updated pack configuration'} · ${packId}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function validateAllPacks() {
  try {
    const rep = await rpc('packs.validate', {});
    if (rep.ok) showToast(`${state.lang === 'ru' ? 'Пакеты проверены' : 'Pack validation OK'} · ${(rep.order || []).join(', ')}`);
    else showToast(`${state.lang === 'ru' ? 'Найдено проблем в пакетах' : 'Pack validation issues'}: ${(rep.diagnostics || []).length}`, true);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function exportActiveReplay() {
  try {
    const res = await rpc('replay.export', { timeline_id: state.timelineId });
    const raw = JSON.stringify(res.bundle || {}, null, 2);
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
      const saveRes = await globalThis.birthseedDesktop.saveTextFile(`birthseed_replay_${state.timelineId}.json`, raw);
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
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function verifyReplayJSON(rawText) {
  try {
    const parsed = JSON.parse(rawText);
    const rep = await rpc('replay.verify', { bundle: parsed });
    renderReplayVerifyReport(rep);
    showToast(
      rep.verified
        ? (state.lang === 'ru' ? 'Повтор проверен побитово' : 'Replay verified bit-exact')
        : `${state.lang === 'ru' ? 'Расхождение повтора' : 'Replay mismatch'}: ${rep.error || 'failed'}`,
      !rep.verified,
    );
  } catch (e) {
    showToast(`${state.lang === 'ru' ? 'Некорректный JSON повтора' : 'Invalid replay JSON'}: ${e.message}`, true);
  }
}

export async function loadBundledLicenses() {
  try {
    const res = await rpc('meta.licenses', {});
    renderLicensesModalText(res);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

