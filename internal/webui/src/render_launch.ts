/* Launch Screen, Custom Birth Studio & Mod Pack Manager Modal (100% EN/RU, Zero [Bracket] Buttons, Zero Parentheses) */

import { $, state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton } from './format.js';
import { humanizeEnum, localizeTimelineLabel } from './i18n_ui.js';
import { TW, cx, btnClass, pillClass } from './tw_classes.js';
import { buildAgingPortraitSVG } from './render_viz.js';
import type { CharacterPresetDTO, NamePoolResponseDTO } from './types/app.js';
import type {
  LaunchCatalogView,
  LaunchModalHandlers,
  LaunchSelectOption,
  PacksInfoView,
  TimelineRow,
  WeeklyChallengeInfo,
} from './types/renderers.js';

void buildAgingPortraitSVG;

export function renderStudioPreview(poolInfo: NamePoolResponseDTO | null | undefined): void {
  const portraitEl = $('studio-portrait-preview');
  const enEl = $('studio-name-preview-en');
  const ruEl = $('studio-name-preview-ru');
  const badgeEl = $('studio-pool-badge');
  const dlGiven = $('dl-studio-given');
  const dlSur = $('dl-studio-surname');
  const ru = state.lang === 'ru';

  const givenEnInput = $('launch-given-en') as HTMLInputElement | null;
  const fullNameEN = (poolInfo && poolInfo.preview_full_name_en)
    || ((givenEnInput && givenEnInput.value) || '')
    || (ru ? 'Гражданин Birthseed' : 'Birthseed Citizen');
  const fullNameRU = (poolInfo && poolInfo.preview_full_name_ru) || '';

  if (enEl) enEl.textContent = ru && fullNameRU ? fullNameRU : fullNameEN;
  if (ruEl) ruEl.textContent = ru ? (fullNameEN !== fullNameRU ? fullNameEN : '') : (fullNameRU ? `RU · ${fullNameRU}` : '');
  if (badgeEl && poolInfo) {
    const orderMap: Record<string, string> = {
      given_first: ru ? 'Имя Фамилия' : 'Given · Family',
      family_first: ru ? 'Фамилия Имя' : 'Family · Given',
      patronymic: ru ? 'Имя Отчество Фамилия' : 'Given · Patronymic · Family',
      dual_surname: ru ? 'Двойная фамилия' : 'Dual Surname',
    };
    const declMap: Record<string, string> = {
      slavic: ru ? 'славянское склонение' : 'Slavic inflection',
      baltic: ru ? 'балтийское склонение' : 'Baltic inflection',
      icelandic: ru ? 'отчество-патроним' : 'Patronymic',
    };
    const poolLabels: Record<string, string> = {
      anglo: ru ? 'англосаксонская' : 'Anglo',
      slavic: ru ? 'славянская' : 'Slavic',
      east_slavic: ru ? 'восточнославянская' : 'East Slavic',
      west_slavic: ru ? 'западнославянская' : 'West Slavic',
      south_slavic: ru ? 'южнославянская' : 'South Slavic',
      germanic: ru ? 'германская' : 'Germanic',
      nordic: ru ? 'скандинавская' : 'Nordic',
      french: ru ? 'французская' : 'French',
      iberian: ru ? 'иберийская' : 'Iberian',
      hispanic: ru ? 'испаноязычная' : 'Hispanic',
      lusophone: ru ? 'португалоязычная' : 'Lusophone',
      italian: ru ? 'итальянская' : 'Italian',
      greek: ru ? 'греческая' : 'Greek',
      arabic: ru ? 'арабская' : 'Arabic',
      turkic: ru ? 'тюркская' : 'Turkic',
      persian: ru ? 'персидская' : 'Persian',
      south_asian: ru ? 'южноазиатская' : 'South Asian',
      east_asian: ru ? 'восточноазиатская' : 'East Asian',
      chinese: ru ? 'китайская' : 'Chinese',
      japanese: ru ? 'японская' : 'Japanese',
      korean: ru ? 'корейская' : 'Korean',
      southeast_asian: ru ? 'юго-восточноазиатская' : 'SE Asian',
      sub_saharan: ru ? 'африканская' : 'Sub-Saharan',
    };
    const rawPool = String(poolInfo.pool_id || 'anglo');
    const rawOrder = String(poolInfo.display_order || 'given_first');
    const parts = [
      poolLabels[rawPool] || humanizeEnum(rawPool),
      orderMap[rawOrder] || humanizeEnum(rawOrder),
    ];
    if (poolInfo.declension_class && poolInfo.declension_class !== 'invariant') {
      parts.push(declMap[poolInfo.declension_class] || humanizeEnum(poolInfo.declension_class));
    }
    if (poolInfo.dual_surname) parts.push(ru ? 'двойная фамилия' : 'Dual surname');
    if (poolInfo.wife_retains) parts.push(ru ? 'своя фамилия в браке' : 'Retains birth surname');
    badgeEl.textContent = parts.join(' · ');
  }

  if (dlGiven && poolInfo && Array.isArray(poolInfo.given_names)) {
    dlGiven.innerHTML = poolInfo.given_names.map((g) => `<option value="${esc(g.en)}">${esc(g.ru ? `${g.en} / ${g.ru}` : g.en)}</option>`).join('');
  }
  if (dlSur && poolInfo && Array.isArray(poolInfo.surnames)) {
    dlSur.innerHTML = poolInfo.surnames.map((s) => `<option value="${esc(s.en)}">${esc(s.ru ? `${s.en} / ${s.ru}` : s.en)}</option>`).join('');
  }

  if (poolInfo && Array.isArray(poolInfo.ethnicities) && poolInfo.ethnicities.length) {
    const opts: LaunchSelectOption[] = [{ id: '', label: ru ? 'Случайный' : 'Random' }].concat(
      poolInfo.ethnicities.map((e) => ({ id: e.id || e.en, label: ru && e.ru ? e.ru : e.en })),
    );
    fillSelectOptions('launch-ethnicity', opts);
    fillSelectOptions('launch-secondary-ethnicity', [{ id: '', label: ru ? 'Как основной' : 'Same / None' }].concat(opts.slice(1)));
  }

  // UP-20: Simplistic SVG avatar hidden pending dedicated Avatar System update.
  if (portraitEl) {
    portraitEl.innerHTML = '';
    portraitEl.classList.add('hidden');
    portraitEl.setAttribute('aria-hidden', 'true');
  }
}

export function renderStudioAttributeSummary(): void {
  const ru = state.lang === 'ru';
  const modeSel = $('launch-studio-mode') as HTMLSelectElement | null;
  const mode = (modeSel && modeSel.value) || '';
  const isCustom = mode === 'custom';
  const ids = ['int', 'phy', 'cha', 'wil', 'luk'];
  let sum = 0;
  ids.forEach((k) => {
    const inp = $(`launch-attr-${k}`) as HTMLInputElement | null;
    const out = $(`val-attr-${k}`);
    if (!inp) return;
    inp.min = isCustom ? '5' : '1';
    inp.max = isCustom ? '16' : '20';
    let v = Number(inp.value || 10);
    if (isCustom) {
      v = Math.max(5, Math.min(16, v));
      inp.value = String(v);
    }
    sum += v;
    if (out) out.textContent = String(v);
  });
  const pill = $('studio-pointbuy-pill');
  if (pill) {
    if (!mode) {
      pill.textContent = ru ? 'Авто-бросок' : 'Auto Sampled';
      pill.className = pillClass();
    } else if (isCustom) {
      pill.textContent = ru ? `${sum} / 55 очков` : `${sum} / 55 pts`;
      pill.className = pillClass({ tone: sum <= 55 ? 'pos' : 'neg' });
    } else {
      pill.textContent = ru ? `Песочница · ${sum} / 100` : `Sandbox · ${sum} / 100`;
      pill.className = pillClass({ tone: 'accent' });
    }
  }
}

export function renderStudioPresetsSelect(presets: readonly CharacterPresetDTO[] | null | undefined): void {
  const sel = $('studio-preset-select') as HTMLSelectElement | null;
  if (!sel) return;
  const prev = sel.value;
  const list = Array.isArray(presets) ? presets : [];
  sel.innerHTML = `<option value="">${esc(state.lang === 'ru' ? 'Пресеты персонажа…' : 'Saved Presets…')}</option>`
    + list.map((p) => `<option value="${esc(p.id)}">${esc(p.name)}</option>`).join('');
  if (list.some((p) => p.id === prev)) sel.value = prev;
}

function fillSelectOptions(id: string, opts: readonly LaunchSelectOption[] | undefined): void {
  const sel = $(id) as HTMLSelectElement | null;
  if (!sel || !Array.isArray(opts) || opts.length === 0) return;
  const prev = sel.value;
  sel.innerHTML = opts.map((o) => `<option value="${esc(o.id)}">${esc(o.label)}</option>`).join('');
  if (opts.some((o) => o.id === prev)) sel.value = prev;
}

export function renderLaunchModal(
  catalog: LaunchCatalogView | null | undefined,
  packsInfo: PacksInfoView | null | undefined,
  weekly: WeeklyChallengeInfo | null | undefined,
  timelines: readonly TimelineRow[] | null | undefined,
  handlers?: LaunchModalHandlers | null,
): void {
  const ru = state.lang === 'ru';
  const mode = state.launchMode || 'random_birth';
  document.querySelectorAll<HTMLElement>('[data-launch-tab]').forEach((b) => {
    const active = b.dataset.launchTab === mode;
    b.classList.toggle('active', active);
    b.setAttribute('aria-selected', active ? 'true' : 'false');
    if (b.dataset.launchTab === 'random_birth') b.textContent = ru ? 'Случайное рождение' : 'Random Birth';
    else if (b.dataset.launchTab === 'custom_birth') b.textContent = ru ? 'Конструктор жизни' : 'Custom Sandbox';
    else if (b.dataset.launchTab === 'scenario') b.textContent = ru ? '10 сценариев' : '10 Scenarios';
  });

  ['random_birth', 'custom_birth', 'scenario'].forEach((m) => {
    const el = $(`launch-pane-${m}`);
    if (el) el.classList.toggle('hidden', m !== mode);
  });

  // 1. Random Birth Regions (UP-76 / PT-02: exclude legacy core_6 / "Базовые 6 стран" region completely)
  const regWrap = $('launch-regions-list');
  if (regWrap && catalog && Array.isArray(catalog.regions)) {
    const cleanRegions = catalog.regions.filter((r) => {
      if (!r || r.key === 'core_6') return false;
      const lbl = String(r.label || '');
      if (/core\s*6|базовые\s*6/i.test(lbl)) return false;
      return true;
    });
    regWrap.innerHTML = cleanRegions.map((r) => `
      <button type="button" class="${cx(TW.launchRegionCard, state.launchRegion === r.key && 'selected')}" data-region-key="${esc(r.key)}">
        <div class="${TW.bold}">${esc(r.label)}</div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(String(r.country_count))} ${esc(ru ? 'стран' : 'countries')} · ${esc(String(r.city_count))} ${esc(ru ? 'городов' : 'cities')}</div>
      </button>`).join('');
    regWrap.querySelectorAll<HTMLElement>('[data-region-key]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchRegion = btn.dataset.regionKey || '';
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
      });
    });
  }

  // 2. Custom Birth Studio 186-Country / 1,116-City Explorer
  const countEl = $('launch-city-count');
  if (countEl && catalog) {
    countEl.textContent = ru
      ? `${catalog.total_countries || 186} стран · ${catalog.total_cities || 1116} городов`
      : `${catalog.total_countries || 186} countries · ${catalog.total_cities || 1116} cities`;
  }
  const cityBody = $('launch-cities-body');
  if (cityBody && catalog && Array.isArray(catalog.cities)) {
    cityBody.innerHTML = catalog.cities.map((c) => {
      const sel = state.launchCityId === c.city_id;
      const pickBtnCls = btnClass({ variant: sel ? 'primary' : 'secondary', card: true });
      return `
        <tr class="${sel ? 'selected-row bg-selected-bg text-selected-fg' : ''}">
          <td><span class="${TW.bold}">${esc(c.city_name)}</span><span class="${TW.metaInline}">${esc(c.country_name)}</span></td>
          <td class="${TW.num}">${esc(formatMoney(c.median_formal_wage))}</td>
          <td class="${TW.num}">${Number(c.col_mult || 1).toFixed(2)}x</td>
          <td><button type="button" class="${pickBtnCls}" data-pick-city="${esc(c.city_id)}" data-pick-iso="${esc(c.country_iso3)}">${esc(sel ? (ru ? 'Выбран' : 'Selected') : (ru ? 'Выбрать' : 'Select'))}</button></td>
        </tr>`;
    }).join('') || `<tr><td colspan="4" class="${TW.muted}">${esc(ru ? 'Подходящие города не найдены.' : 'No matching cities found.')}</td></tr>`;
    cityBody.querySelectorAll<HTMLElement>('[data-pick-city]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchCityId = btn.dataset.pickCity || '';
        state.launchCountryIso3 = btn.dataset.pickIso || '';
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
        if (handlers && handlers.onStudioContextChange) handlers.onStudioContextChange();
      });
    });
  }

  if (catalog) {
    fillSelectOptions('launch-family-class', catalog.family_classes);
    fillSelectOptions('launch-bio-sex', catalog.biological_sexes);
    fillSelectOptions('launch-gender', catalog.genders);
    fillSelectOptions('launch-orientation', catalog.romantic_orientations);
    fillSelectOptions('launch-quick-start', catalog.quick_starts);
    fillSelectOptions('launch-birth-era', catalog.birth_eras);
    fillSelectOptions('launch-birth-month', catalog.birth_months);
    fillSelectOptions('launch-family-structure', catalog.family_structures);
    fillSelectOptions('launch-multiple-birth', catalog.multiple_birth_modes);
    fillSelectOptions('launch-birth-reg', catalog.birth_registration_modes);
    fillSelectOptions('launch-religion', catalog.religions);
    fillSelectOptions('launch-religiosity', catalog.religiosities);
    fillSelectOptions('launch-social-stratum', catalog.social_strata);
    fillSelectOptions('launch-livelihood', catalog.traditional_livelihoods);
    if (catalog.disabilities && catalog.disabilities.length) {
      fillSelectOptions('launch-disability', catalog.disabilities);
    }
    const ethSel = $('launch-ethnicity') as HTMLSelectElement | null;
    if (catalog.ethnicities && catalog.ethnicities.length && !(ethSel && ethSel.options.length > 1)) {
      fillSelectOptions('launch-ethnicity', catalog.ethnicities);
      fillSelectOptions('launch-secondary-ethnicity', [{ id: '', label: ru ? 'Как основной' : 'Same / None' }].concat(catalog.ethnicities.slice(1)));
    }
  }
  renderStudioPreview(state.studioNamePool);
  renderStudioAttributeSummary();
  renderStudioPresetsSelect(state.studioPresets);

  // 3. Curated Scenarios (10 Scenarios)
  const scenWrap = $('launch-scenarios-list');
  const diffLabels: Record<string, string> = ru
    ? { easy: 'Лёгкая', standard: 'Обычная', medium: 'Средняя', hard: 'Сложная', extreme: 'Экстремальная' }
    : { easy: 'Easy', standard: 'Standard', medium: 'Medium', hard: 'Hard', extreme: 'Extreme' };
  if (scenWrap && catalog && Array.isArray(catalog.scenarios)) {
    scenWrap.innerHTML = catalog.scenarios.map((s) => {
      const sel = state.launchScenarioId === s.id;
      const dKey = String(s.difficulty || 'standard').toLowerCase();
      const dLbl = diffLabels[dKey] || humanizeEnum(dKey);
      return `
        <button type="button" class="${cx(TW.launchScenarioCard, sel && 'selected')}" data-pick-scen="${esc(s.id)}">
          <div class="${TW.sectionHeaderRow}">
            <strong>${esc(s.title)}</strong>
            <span class="${pillClass({ tone: sel ? 'pos' : '' })}">${esc(dLbl)}</span>
          </div>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(s.summary || '')}</div>
        </button>`;
    }).join('');
    scenWrap.querySelectorAll<HTMLElement>('[data-pick-scen]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.launchScenarioId = btn.dataset.pickScen || '';
        renderLaunchModal(catalog, packsInfo, weekly, timelines, handlers);
      });
    });
  }

  // 4. Right Column: Weekly Challenge Card (clean short summary + Copy Code button instead of 160-char raw dump)
  const wkSum = $('launch-weekly-summary');
  if (wkSum && weekly) {
    const wkTag = weekly.week_id ? `<code>${esc(weekly.week_id)}</code> · ` : '';
    const shortCode = weekly.code && weekly.code.length > 22 ? `${weekly.code.slice(0, 18)}…` : (weekly.code || '');
    const rawTitle = String(weekly.title || '');
    const cleanTitle = /^[a-z0-9_]+$/.test(rawTitle)
      ? (ru ? 'Испытание недели' : rawTitle.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase()))
      : (rawTitle || (ru ? 'Испытание недели' : 'Weekly Challenge'));
    const formattedTitle = esc(cleanTitle).replace(/\b(\d{4}W\d{2})\b/g, '<code>$1</code>');
    wkSum.innerHTML = `${wkTag}${formattedTitle}${shortCode ? ` · <code>${esc(shortCode)}</code>` : ''}${weekly.ironman ? (ru ? ' · Железная воля' : ' · Ironman') : ''}`;
    wkSum.title = ru ? 'Код испытания недели' : (weekly.code || '');
  }

  const locTlName = (name: string | undefined): string => localizeTimelineLabel(
    String(name || '')
      .replace(/^Random\s*·\s*Whole World$/i, ru ? 'Случайная · Весь мир' : 'Random · Whole World')
      .replace(/^Random\s*·\s*/i, ru ? 'Случайная · ' : 'Random · '),
    state.lang,
  );

  // 5. Right Column: Continue Saved Life
  const tlWrap = $('launch-saved-list');
  if (tlWrap) {
    const list = Array.isArray(timelines) ? timelines : [];
    tlWrap.innerHTML = list.slice(0, 6).map((tl) => `
      <div class="${TW.kvRow}">
        <div>
          <div class="${TW.bold}">${esc(locTlName(tl.name || tl.id))}</div>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(formatMonths(tl.head_tick || 0, state.lang))} · ${ru ? 'сид' : 'seed'} ${esc(String(tl.seed || ''))}${tl.is_ironman ? (ru ? ' · Железная воля' : ' · Ironman') : ''}</div>
        </div>
        <button type="button" class="${btnClass({ card: true })}" data-resume-tl="${esc(tl.id)}">${esc(ru ? 'Продолжить' : 'Resume')}</button>
      </div>`).join('') || `<p class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Сохранённых жизней пока нет.' : 'No saved lives yet.')}</p>`;
    tlWrap.querySelectorAll<HTMLElement>('[data-resume-tl]').forEach((btn) => {
      btn.addEventListener('click', () => handlers && handlers.onResume && handlers.onResume(btn.dataset.resumeTl || ''));
    });
  }

  // 6. Right Column: Mod & Locale Pack Manager
  renderPackManagerCard(packsInfo, handlers);
}

export function renderPackManagerCard(
  packsInfo: PacksInfoView | null | undefined,
  handlers?: LaunchModalHandlers | null,
): void {
  const wrap = $('launch-packs-list');
  const metaEl = $('launch-packs-meta');
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!packsInfo) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const activeSet = new Set(packsInfo.active_order || []);
  const packs = Array.isArray(packsInfo.packs) ? packsInfo.packs : [];
  if (metaEl) {
    const hashShort = (packsInfo.sim_pack_hash || '').slice(0, 8);
    metaEl.innerHTML = ru
      ? `${activeSet.size} акт.${hashShort ? ` · <code>${esc(hashShort)}</code>` : ''}`
      : `${activeSet.size} active${hashShort ? ` · <code>${esc(hashShort)}</code>` : ''}`;
  }
  const locKind = (k: string | undefined): string => {
    const low = String(k || 'pack').toLowerCase();
    if (!ru) return low;
    if (low === 'scenario') return 'сценарий';
    if (low === 'mod') return 'мод';
    if (low === 'locale') return 'язык';
    return 'пакет';
  };
  wrap.innerHTML = packs.map((p) => {
    const isActive = activeSet.has(p.id);
    const isCore = Boolean(p.built_in ?? p.builtin);
    return `
      <div class="${cx('kv-row', TW.packRow)}">
        <div>
          <span class="${TW.bold}">${esc(p.id)}</span>
          <span class="${TW.metaInline}">${esc(locKind(p.kind))} v${esc(p.version || '1.0')}</span>
        </div>
        <div class="${TW.footerBtnGroup}">
          <span class="${pillClass({ tone: isActive ? 'pos' : '' })}">${esc(isCore ? (ru ? 'Базовый' : 'Core') : (isActive ? (ru ? 'Вкл.' : 'Enabled') : (ru ? 'Выкл.' : 'Disabled')))}</span>
          ${!isCore && !packsInfo.stateless ? `<button type="button" class="${btnClass({ card: true })}" data-toggle-pack="${esc(p.id)}">${esc(isActive ? (ru ? 'Откл.' : 'Disable') : (ru ? 'Вкл.' : 'Enable'))}</button>` : ''}
        </div>
      </div>`;
  }).join('') || `<p class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Активны встроенные пакеты.' : 'Embedded core packs active.')}</p>`;

  wrap.querySelectorAll<HTMLElement>('[data-toggle-pack]').forEach((btn) => {
    btn.addEventListener('click', () => handlers && handlers.onTogglePack && handlers.onTogglePack(btn.dataset.togglePack || ''));
  });
}
