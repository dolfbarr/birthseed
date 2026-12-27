/* Lifestyle Modals: Weekly Rhythm, Living Standard, Hobbies & Pets */

import { state } from '../state.js';
import { esc, formatMoney, formatBlocks, formatMonths } from '../format.js';
import { t, icon, humanizeEnum } from '../i18n_ui.js';
import { emptyState, gatedActionButton, kpi, kpiStrip, lockedAction, modalFooter, resolveText, submitModalCommand } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  POPULAR_HOBBIES,
  RHYTHM_SLOT_COLORS,
  ensureDialogHost,
  getAvailabilityMap,
} from './profile_shared.js';
import { openLabeledFieldsModal } from './center_shared.js';
import type { LocalizedValue, MoneyLike } from '../types/app.js';
import type { HobbyItemLike, PanelApplyFn, PanelRecord, PanelViewData, SocialContactDTO } from '../types/panels.js';

export function buildVisualRhythmBlocks(
  arr: readonly number[],
  slotLabels: readonly LocalizedValue[],
): string {
  const out: string[] = [];
  arr.forEach((cnt, idx) => {
    for (let k = 0; k < Math.max(0, Math.min(40, cnt)); k++) {
      if (out.length < 40) {
        out.push(`<div class="${TW.rhythmCell}" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}" title="${esc(resolveText(slotLabels[idx], ''))}"></div>`);
      }
    }
  });
  while (out.length < 40) out.push(`<div class="${TW.rhythmCellEmpty}"></div>`);
  return out.join('');
}

// Display-First Weekly Life Rhythm Modal (PT-38 / SYS-02)
export function openLifeRhythmModal(
  ar: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-life-rhythm',
    ru ? 'Настройка недельного ритма · 40 блоков' : 'Configure Weekly Life Rhythm · 40 Blocks',
    '',
  );
  if (!host) return;
  const { dlg, body } = host;
  const meta = ar || {};
  const blocks = Array.isArray(meta.routine_blocks) && meta.routine_blocks.length === 6 ? meta.routine_blocks.map(Number) : [10, 10, 6, 5, 5, 4];
  const slotLabels: LocalizedValue[] = Array.isArray(meta.rhythm_slot_labels) && meta.rhythm_slot_labels.length === 6
    ? (meta.rhythm_slot_labels as LocalizedValue[])
    : (ru
      ? ['Работа / Учёба', 'Отдых / Сон', 'Семья / Общение', 'Хобби / Ремесло', 'Спорт / Природа', 'Проекты']
      : ['Work / Study', 'Rest / Sleep', 'Family / Social', 'Hobbies / Craft', 'Fitness / Outdoors', 'Side Ventures']);
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const curSum = blocks.reduce((a, b) => a + b, 0);

  body.innerHTML = `
    <div class="${TW.sectionHeaderRow}">
      <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Распределите ровно 40 блоков (1 блок ≈ 2 часа в неделю).' : 'Allocate exactly 40 blocks (1 block ≈ 2 hours/week).')}</span>
      <span class="${pillClass({ tone: 'accent' })}" id="rhythm-modal-total-pill">${curSum}/40 · ${esc(loadWord)} ${esc(meta.rhythm_bw || 14)}</span>
    </div>
    <div class="${TW.rhythm40Strip}" id="rhythm-modal-40-strip" aria-hidden="true">${buildVisualRhythmBlocks(blocks, slotLabels)}</div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.kpiLbl}">${esc(ru ? 'Готовые пресеты' : 'Quick Presets')}</div>
      <div class="${TW.actionRow}">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="${btnClass({ card: true })}" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${meta.custom_rhythm_active ? `<button class="${btnClass({ card: true })}" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Default Focus')}</button>` : ''}
      </div>
    </div>
    <div class="${TW.rhythmGrid}">
      ${blocks.map((val, idx) => `
        <label class="${TW.rhythmRow}">
          <span class="${TW.smallNote}"><i class="${cx(TW.legDot, TW.uDotMr)}" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}"></i>${esc(resolveText(slotLabels[idx], ''))}</span>
          <input class="w-full" type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
          <span class="${cx(TW.num, TW.bold)}" data-rhythm-val="${idx}">${val}</span>
        </label>`).join('')}
    </div>
    <div id="rhythm-modal-budget-hint" class="${cx(TW.muted, TW.smallNote)}"></div>
    ${modalFooter(
      `<button class="${btnClass()}" data-close="dlg-life-rhythm" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
      `<button id="btn-apply-rhythm" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить ритм' : 'Apply Weekly Rhythm')}</button>`,
    )}`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const syncRhythmSum = (): number[] => {
    const vals: number[] = [];
    let sum = 0;
    for (let i = 0; i < 6; i++) {
      const inp = body.querySelector<HTMLInputElement>(`[data-rhythm-slot="${i}"]`);
      const v = inp ? Number(inp.value || 0) : 0;
      vals.push(v);
      sum += v;
      const lbl = body.querySelector(`[data-rhythm-val="${i}"]`);
      if (lbl) lbl.textContent = String(v);
    }
    const strip = body.querySelector('#rhythm-modal-40-strip');
    if (strip) strip.innerHTML = buildVisualRhythmBlocks(vals, slotLabels);
    const estBW = Math.round(vals[0] * 0.5 + vals[5] * 0.4 + vals[2] * 0.25 + vals[3] * 0.2 + vals[4] * 0.2);
    const pill = body.querySelector('#rhythm-modal-total-pill');
    if (pill) pill.textContent = `${sum}/40 · ${loadWord} ${estBW}`;
    const hint = body.querySelector('#rhythm-modal-budget-hint');
    if (hint) {
      const diff = 40 - sum;
      hint.textContent = diff === 0
        ? (ru ? 'Бюджет сбалансирован: 40 из 40 блоков.' : 'Budget balanced: 40 of 40 blocks.')
        : diff > 0
          ? (ru ? `Осталось распределить: ${formatBlocks(diff, 'ru')} (~${diff * 2} ч)` : `Remaining to allocate: ${formatBlocks(diff, 'en')} (~${diff * 2}h)`)
          : (ru ? `Превышение бюджета на ${formatBlocks(Math.abs(diff), 'ru')} — уменьшите один из слотов.` : `Over budget by ${formatBlocks(Math.abs(diff), 'en')} — reduce a slot.`);
    }
    const btn = body.querySelector<HTMLButtonElement>('#btn-apply-rhythm');
    if (btn) btn.disabled = sum !== 40;
    return vals;
  };
  body.querySelectorAll('[data-rhythm-slot]').forEach((inp) => inp.addEventListener('input', syncRhythmSum));
  syncRhythmSum();

  const applyBtn = body.querySelector<HTMLButtonElement>('#btn-apply-rhythm');
  if (applyBtn) {
    applyBtn.addEventListener('click', () => {
      const vals = syncRhythmSum();
      if (vals.reduce((a, b) => a + b, 0) === 40 && onApply) {
        void submitModalCommand(dlg, onApply, 'set_life_rhythm', { blocks: vals }, { submitBtn: applyBtn });
      }
    });
  }
  body.querySelectorAll<HTMLButtonElement>('[data-rhythm-preset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'set_life_rhythm', { preset_focus: btn.dataset.rhythmPreset }, { submitBtn: btn });
      }
    });
  });
  body.querySelectorAll<HTMLButtonElement>('[data-rhythm-reset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'set_life_rhythm', { reset_legacy: true }, { submitBtn: btn });
      }
    });
  });
  if (!dlg.open) dlg.showModal();
}

// Display-First Living Standard Modal (PT-08 / SYS-02)
export function openLivingStandardModal(
  _idMeta: PanelRecord | null | undefined,
  opts: readonly PanelRecord[] | null | undefined,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-living-standard',
    ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Tier',
    '',
  );
  if (!host) return;
  const { dlg, body } = host;
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const list = Array.isArray(opts) ? opts : [];

  body.innerHTML = `
    <div id="living-std-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${TW.cardGrid3}">
      ${list.map((o) => {
        const tierId = String(o.tier || o.id || '');
        const isCurrent = Boolean(o.current || o.active);
        const unaffordable = Boolean(o.unaffordable) && tierId !== 'frugal';
        const cleanCue = `${o.health_cue || ''} ${o.rep_cue || ''}`.replace(/^0\s+/g, '').trim();
        const costStr = typeof o.monthly_cost === 'object' && o.monthly_cost !== null
          ? formatMoney(o.monthly_cost as MoneyLike)
          : resolveText(o.monthly_cost || o.cost_text, '');
        const stressDelta = Number(o.stress_delta || 0);
        const actionBtn = isCurrent
          ? `<button class="${btnClass({ activeToggle: true, card: true })}" disabled type="button">${esc(ru ? 'Активен' : 'Active')}</button>`
          : unaffordable
            ? lockedAction({ label: ru ? 'Недостаточно средств' : 'Insufficient funds', reason: ru ? 'Недостаточно наличных для этого уровня жизни' : 'Insufficient cash for this living standard' })
            : `<button class="${btnClass({ card: true })}" data-set-lifestyle="${esc(tierId)}" type="button">${esc(ru ? 'Выбрать' : 'Select')}</button>`;
        return `
        <div class="${cx(TW.subCard, isCurrent && TW.selectedCard)}">
          <div class="${TW.kvRow}"><strong class="${isCurrent ? TW.accent : ''}">${esc(resolveText(o.label, humanizeEnum(tierId)))}</strong><span class="${pillClass({ extra: TW.num })}">${esc(costStr)}</span></div>
          ${o.bw_cost !== undefined ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(loadWord)} ${esc(o.bw_cost)} · ${esc(ru ? 'Стресс' : 'Stress')} ${stressDelta >= 0 ? '+' : ''}${stressDelta}</div>` : ''}
          ${cleanCue ? `<div class="${TW.smallNote}">${esc(cleanCue)}</div>` : ''}
          ${actionBtn}
        </div>`;
      }).join('') || emptyState({ title: ru ? 'Уровни жизни не загружены' : 'No living standards loaded' })}
    </div>
    ${modalFooter(`<button class="${btnClass()}" data-close="dlg-living-standard" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`, '<span></span>')}`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const errEl = body.querySelector<HTMLElement>('#living-std-error');
  body.querySelectorAll<HTMLButtonElement>('[data-set-lifestyle]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'set_lifestyle', { tier: btn.dataset.setLifestyle }, { errorEl: errEl, submitBtn: btn });
      }
    });
  });
  if (!dlg.open) dlg.showModal();
}

// Display-First Start Hobby Modal (PT-09 / SYS-02)
export function openHobbiesModal(
  hobbies: readonly (HobbyItemLike | LocalizedValue)[] | null | undefined,
  age: number,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-hobbies',
    ru ? 'Начать новое хобби' : 'Start a New Hobby',
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;
  const activeIds = new Set((Array.isArray(hobbies) ? hobbies : []).map((h) => {
    const obj = h && typeof h === 'object' ? (h as HobbyItemLike) : null;
    return String((obj && obj.id) || h || '');
  }));
  const eligible = POPULAR_HOBBIES.filter((h) => age >= (h.minAge || 6) && !activeIds.has(h.id));
  const list = eligible.length ? eligible : POPULAR_HOBBIES;

  body.innerHTML = `
    <div id="hobby-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
      ? 'Хобби снижают ежемесячный стресс, развивают мастерство и открывают клубы и конкурсы.'
      : 'Hobbies lower monthly stress, build mastery, and unlock clubs and competitions.')}</div>
    <label class="${TW.fieldLabel}" for="hobby-start-sel"><span>${esc(ru ? 'Выберите направление' : 'Choose Discipline')}</span>
      <select id="hobby-start-sel" class="${TW.selectInput}">
        ${list.map((h) => `<option value="${esc(h.id)}">${esc(ru ? h.ru : h.en)}</option>`).join('')}
      </select>
    </label>
    ${modalFooter(
      `<button class="${btnClass()}" data-close="dlg-hobbies" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
      `<button id="btn-start-hobby" class="${btnClass({ variant: 'primary' })}" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>`,
    )}`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const startBtn = body.querySelector<HTMLButtonElement>('#btn-start-hobby');
  const errEl = body.querySelector<HTMLElement>('#hobby-modal-error');
  if (startBtn) {
    startBtn.addEventListener('click', () => {
      const sel = body.querySelector<HTMLSelectElement>('#hobby-start-sel');
      const discipline = (sel && sel.value) || 'running';
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'start_hobby', { discipline }, { errorEl: errEl, submitBtn: startBtn });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Pets Modal: Adopt OR Train/Rename (PT-09 / SYS-02 / SYS-03)
export function openPetsModal(
  mode: string,
  idMeta: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const isManage = mode === 'manage';
  const host = ensureDialogHost(
    'dlg-pets',
    isManage ? (ru ? 'Уход, дрессировка и кличка питомца' : 'Train & Rename Pet') : (ru ? 'Завести питомца' : 'Adopt a Pet'),
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;

  if (!isManage) {
    body.innerHTML = `
      <div id="pets-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <label class="${TW.fieldLabel}" for="pet-species-sel"><span>${esc(ru ? 'Вид питомца' : 'Species')}</span>
        <select id="pet-species-sel" class="${TW.selectInput}">
          <option value="dog">${esc(ru ? 'Собака' : 'Dog')}</option>
          <option value="cat">${esc(ru ? 'Кошка' : 'Cat')}</option>
          <option value="bird">${esc(ru ? 'Птица' : 'Bird')}</option>
          <option value="small_pet">${esc(ru ? 'Мелкий питомец' : 'Small Pet')}</option>
          <option value="horse">${esc(ru ? 'Лошадь' : 'Horse')}</option>
        </select>
      </label>
      <label class="${TW.fieldLabel}" for="pet-origin-sel"><span>${esc(ru ? 'Откуда взять' : 'Origin')}</span>
        <select id="pet-origin-sel" class="${TW.selectInput}">
          <option value="shelter">${esc(ru ? 'Приют' : 'Shelter')}</option>
          <option value="breeder">${esc(ru ? 'Питомник' : 'Breeder')}</option>
        </select>
      </label>
      ${modalFooter(
        `<button class="${btnClass()}" data-close="dlg-pets" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
        `<button id="btn-adopt-pet" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Завести питомца' : 'Adopt Pet')}</button>`,
      )}`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const adoptBtn = body.querySelector<HTMLButtonElement>('#btn-adopt-pet');
    const errEl = body.querySelector<HTMLElement>('#pets-modal-error');
    if (adoptBtn) {
      adoptBtn.addEventListener('click', () => {
        const spSel = body.querySelector<HTMLSelectElement>('#pet-species-sel');
        const orSel = body.querySelector<HTMLSelectElement>('#pet-origin-sel');
        const species = (spSel && spSel.value) || 'dog';
        const origin = (orSel && orSel.value) || 'shelter';
        if (onApply) {
          void submitModalCommand(dlg, onApply, 'adopt_pet', { species, origin }, { errorEl: errEl, submitBtn: adoptBtn });
        }
      });
    }
  } else {
    const sancView = state.domainViews && state.domainViews.sanctuary as PanelRecord | undefined;
    const sancMeta = ((sancView && sancView.meta) || {}) as PanelRecord;
    const metaPets = idMeta && Array.isArray(idMeta.pets) ? idMeta.pets : [];
    const petsList = (metaPets.length > 0
      ? metaPets
      : (Array.isArray(sancMeta.pets) ? sancMeta.pets : [])) as PanelRecord[];
    const petIdOf = (pt: PanelRecord | null | undefined): string => String((pt && (pt.id || pt.ID || pt.pet_id)) || '').trim();
    const firstPetId = petsList.length ? petIdOf(petsList[0]) : '';
    const petSelectHTML = petsList.length > 0
      ? `<label class="${TW.fieldLabel}" for="pet-rename-sel"><span>${esc(ru ? 'Выберите питомца' : 'Select Pet')}</span>
          <select id="pet-rename-sel" class="${TW.selectInput}">
            ${petsList.map((pt, idx) => `<option value="${esc(petIdOf(pt))}">${esc(resolveText(pt.name || pt.custom_name || pt.species_label || pt.species, `${ru ? 'Питомец' : 'Pet'} #${idx + 1}`))}</option>`).join('')}
          </select>
        </label>`
      : '';
    body.innerHTML = `
      <div id="pets-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      ${petSelectHTML}
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Дрессировка и выставки' : 'Training & Shows')}</div>
        <div class="${TW.actionRow}">
          <button class="${btnClass({ card: true })}" data-train-pet="obedience" type="button">${esc(ru ? 'Дрессировка' : 'Train Obedience')}</button>
          <button class="${btnClass({ card: true })}" data-train-pet="therapy_cert" type="button">${esc(ru ? 'Сертификат терапевта' : 'Therapy Cert')}</button>
          <button class="${btnClass({ card: true })}" data-train-pet="enter_show" type="button">${esc(ru ? 'Выставка' : 'Enter Show')}</button>
        </div>
      </div>
      <div class="${cx(TW.subCard, TW.formStack)}">
        <label class="${TW.fieldLabel}" for="pet-rename-input"><span>${esc(ru ? 'Новая кличка питомца' : 'Rename Active Pet')}</span>
          <input id="pet-rename-input" class="${TW.textInput}" type="text" maxlength="24" placeholder="${esc(ru ? 'Введите кличку…' : 'Enter new name…')}">
        </label>
        ${modalFooter(
          `<button class="${btnClass({ card: true })}" data-close="dlg-pets" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`,
          `<button id="btn-rename-pet" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Переименовать' : 'Rename')}</button>`,
          { divider: false },
        )}
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const errEl = body.querySelector<HTMLElement>('#pets-modal-error');
    const selectedPetId = (): string => {
      const petSel = body.querySelector<HTMLSelectElement>('#pet-rename-sel');
      return petSel ? String(petSel.value || '') : firstPetId;
    };
    body.querySelectorAll<HTMLButtonElement>('[data-train-pet]').forEach((b) => {
      b.addEventListener('click', () => {
        if (onApply) {
          const pet_id = selectedPetId();
          const payload: PanelRecord = { mode: b.dataset.trainPet };
          if (pet_id) payload.pet_id = pet_id;
          void submitModalCommand(dlg, onApply, 'train_pet', payload, { errorEl: errEl, submitBtn: b });
        }
      });
    });
    const renameBtn = body.querySelector<HTMLButtonElement>('#btn-rename-pet');
    if (renameBtn) {
      renameBtn.addEventListener('click', () => {
        const inp = body.querySelector<HTMLInputElement>('#pet-rename-input');
        const custom_name = (inp ? inp.value : '').trim();
        if (!custom_name) return;
        const pet_id = selectedPetId();
        if (onApply) {
          void submitModalCommand(dlg, onApply, 'rename_pet', { pet_id, custom_name }, { errorEl: errEl, submitBtn: renameBtn });
        }
      });
    }
  }
  if (!dlg.open) dlg.showModal();
}

export function openFamilyPlanningModal(
  fpmOrData: PanelViewData | PanelRecord = {},
  partnerOrHasPartner: boolean | PanelRecord | null | undefined = false,
  onApply: PanelApplyFn = null,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const fpm = (fpmOrData && fpmOrData.meta && typeof fpmOrData.meta === 'object'
    ? fpmOrData.meta
    : (fpmOrData || {})) as PanelRecord;
  const partnerObj = (partnerOrHasPartner && typeof partnerOrHasPartner === 'object')
    ? (partnerOrHasPartner as PanelRecord)
    : null;
  const hasPartner = Boolean(partnerOrHasPartner);
  const partnerName = String((partnerObj && (partnerObj.full_name || partnerObj.name)) || '');
  const partnerId = Number((partnerObj && (partnerObj.person_id || partnerObj.entity_id)) || 0);
  const modalTitle = partnerName
    ? `${ru ? 'Семья и дети' : 'Family Planning'} · ${partnerName}`
    : (ru ? 'Планирование семьи и дети' : 'Family Planning & Children');
  const host = ensureDialogHost('dlg-family-planning', modalTitle, '');
  if (!host) return;
  const { dlg, body } = host;
  const availMap = getAvailabilityMap();
  const curContra = String(fpm.contraception_stance || fpm.contraception || 'none');
  const onParentalLeave = Boolean(fpm.on_parental_leave);
  const leaveMonths = Number(fpm.parental_leave_months_left || 0);
  const ttcActive = Boolean(fpm.trying_to_conceive || fpm.ttc);
  const contraLabels: Record<string, string> = {
    none: ru ? 'Без контрацепции' : 'None',
    barrier_pill: ru ? 'Барьерная / таблетки' : 'Barrier / Pill',
    larc: ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)',
  };

  body.innerHTML = `
    <div id="fp-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    ${kpiStrip([
      kpi({ label: ru ? 'Статус планирования' : 'Conception Stance', value: ttcActive ? (ru ? 'Планируем ребёнка' : 'Trying to Conceive') : (ru ? 'Не активно' : 'Not Actively Trying'), tone: ttcActive ? 'pos' : '', isText: true }),
      kpi({ label: ru ? 'Контрацепция' : 'Contraception', value: resolveText(fpm.contraception_text, contraLabels[curContra] || contraLabels.none), isText: true }),
      onParentalLeave ? kpi({ label: ru ? 'Декретный отпуск' : 'Parental Leave', value: formatMonths(leaveMonths, lang), tone: TW.accent }) : '',
    ])}
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Пути к родительству' : 'Pathways to Parenthood')}</div>
      <div class="${TW.actionRow}">
        ${hasPartner ? gatedActionButton({ cmd: 'modern:family_plan', label: ttcActive ? (ru ? 'Приостановить попытки' : 'Pause Trying') : (ru ? 'Планировать ребёнка' : 'Try to Conceive'), availabilityMap: availMap, attrs: 'data-fp-act="toggle_ttc"' }) : ''}
        ${fpm.can_start_ivf ? `<button class="${btnClass({ card: true })}" data-fp-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')}${fpm.ivf_cost ? ` · ${esc(resolveText(fpm.ivf_cost, ''))}` : ''}</button>` : ''}
        ${fpm.can_start_surrogacy !== false ? `<button class="${btnClass({ card: true })}" data-fp-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>` : ''}
        ${fpm.can_preserve_fertility !== false ? `<button class="${btnClass({ card: true })}" data-fp-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>` : ''}
        <button class="${btnClass({ card: true })}" data-fp-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
        <button class="${btnClass({ card: true })}" data-fp-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
        <button class="${btnClass({ card: true })}" data-fp-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
        ${onParentalLeave ? `<button class="${btnClass({ card: true })}" data-fp-act="end_parental_leave_early" data-fp-cmd="modern:end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>` : ''}
      </div>
      <div class="${cx(TW.cardGrid2, TW.dividerTop)}">
        <label class="${TW.fieldLabel}" for="fp-prenatal-sel"><span>${esc(ru ? 'Пренатальная подготовка' : 'Prenatal Preparation')}</span>
          <div class="${TW.actionRow}">
            <select id="fp-prenatal-sel" class="${TW.selectInput}">
              <option value="standard">${esc(ru ? 'Стандартная' : 'Standard')}</option>
              <option value="comprehensive">${esc(ru ? 'Расширенная' : 'Comprehensive')}</option>
            </select>
            <button class="${btnClass({ card: true })}" data-fp-act="set_prenatal_prep" type="button">${esc(ru ? 'Задать' : 'Set')}</button>
          </div>
        </label>
        <label class="${TW.fieldLabel}" for="fp-adopt-bracket-sel"><span>${esc(ru ? 'Возраст при усыновлении' : 'Adoption Age Bracket')}</span>
          <select id="fp-adopt-bracket-sel" class="${TW.selectInput}">
            <option value="infant">${esc(ru ? 'Младенец' : 'Infant')}</option>
            <option value="young">${esc(ru ? 'Дошкольник' : 'Young Child')}</option>
            <option value="older">${esc(ru ? 'Старший ребёнок' : 'Older Child')}</option>
          </select>
        </label>
      </div>
      <div class="${TW.actionRow}">
        <label class="${TW.schemaFieldInline}"><input id="fp-donor-egg-chk" type="checkbox"> <span>${esc(ru ? 'ЭКО: донорская яйцеклетка' : 'IVF: Donor Egg')}</span></label>
        <label class="${TW.schemaFieldInline}"><input id="fp-donor-sperm-chk" type="checkbox"> <span>${esc(ru ? 'ЭКО: донорская сперма' : 'IVF: Donor Sperm')}</span></label>
        <label class="${TW.schemaFieldInline}"><input id="fp-surr-xb-chk" type="checkbox"> <span>${esc(ru ? 'Суррогат.: за рубежом' : 'Surrogacy: Cross-Border')}</span></label>
        <label class="${TW.schemaFieldInline}"><input id="fp-adopt-intl-chk" type="checkbox"> <span>${esc(ru ? 'Международное усыновление' : 'International Adoption')}</span></label>
      </div>
      ${Array.isArray(fpm.kinship_candidates) && (fpm.kinship_candidates as PanelRecord[]).length ? `
      <label class="${TW.fieldLabel}" for="fp-kinship-child-sel"><span>${esc(ru ? 'Ребёнок для родственной опеки' : 'Kinship Guardianship Child')}</span>
        <select id="fp-kinship-child-sel" class="${TW.selectInput}">
          ${(fpm.kinship_candidates as PanelRecord[]).map((kc) => `<option value="${esc(String(kc.entity_id || kc.child_id || 0))}">${esc(resolveText(kc.name || kc.full_name, `#${kc.entity_id}`))}</option>`).join('')}
        </select>
      </label>` : ''}
    </div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <label class="${TW.fieldLabel}" for="fp-contraception-sel"><span>${esc(ru ? 'Контрацепция' : 'Contraception')}</span>
        <select id="fp-contraception-sel" class="${TW.selectInput}">
          <option value="none" ${curContra === 'none' ? 'selected' : ''}>${esc(ru ? 'Без контрацепции' : 'None')}</option>
          <option value="barrier_pill" ${curContra === 'barrier_pill' ? 'selected' : ''}>${esc(ru ? 'Барьерная / таблетки' : 'Barrier / Pill')}</option>
          <option value="larc" ${curContra === 'larc' ? 'selected' : ''}>${esc(ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)')}</option>
        </select>
      </label>
    </div>
    ${modalFooter(
      `<button class="${btnClass()}" data-close="dlg-family-planning" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`,
      `<button id="btn-fp-contra-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить' : 'Apply')}</button>`,
    )}`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const errEl = body.querySelector<HTMLElement>('#fp-modal-error');
  body.querySelectorAll<HTMLButtonElement>('[data-fp-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.fpAct || '';
      if (a === 'toggle_ttc' || a === 'set_prenatal_prep' || a === 'start_ivf' || a === 'start_surrogacy' || a === 'preserve_fertility' || a === 'start_adoption') {
        const payload: PanelRecord = { kind: a };
        if (partnerId > 0) payload.partner_id = partnerId;
        if (a === 'set_prenatal_prep') {
          const pSel = body.querySelector<HTMLSelectElement>('#fp-prenatal-sel');
          payload.prep_tier = (pSel && pSel.value) || 'standard';
        } else if (a === 'start_ivf') {
          const egg = body.querySelector<HTMLInputElement>('#fp-donor-egg-chk');
          const spm = body.querySelector<HTMLInputElement>('#fp-donor-sperm-chk');
          if (egg && egg.checked) payload.use_donor_egg = true;
          if (spm && spm.checked) payload.use_donor_sperm = true;
        } else if (a === 'start_surrogacy') {
          const xb = body.querySelector<HTMLInputElement>('#fp-surr-xb-chk');
          if (xb && xb.checked) payload.cross_border = true;
        } else if (a === 'start_adoption') {
          const bSel = body.querySelector<HTMLSelectElement>('#fp-adopt-bracket-sel');
          const intl = body.querySelector<HTMLInputElement>('#fp-adopt-intl-chk');
          payload.adopt_bracket = (bSel && bSel.value) || 'infant';
          if (intl && intl.checked) payload.international = true;
        }
        void submitModalCommand(dlg, onApply, 'modern:family_plan', payload, { errorEl: errEl, submitBtn: btn });
      } else if (a === 'accept_kinship_guardianship') {
        const kSel = body.querySelector<HTMLSelectElement>('#fp-kinship-child-sel');
        const cid = Number((kSel && kSel.value) || 0);
        void submitModalCommand(dlg, onApply, a, cid > 0 ? { target_child_id: cid } : {}, { errorEl: errEl, submitBtn: btn });
      } else if (a === 'end_parental_leave_early') {
        void submitModalCommand(dlg, onApply, 'modern:end_parental_leave_early', {}, { errorEl: errEl, submitBtn: btn });
      } else if (a) {
        void submitModalCommand(dlg, onApply, a, {}, { errorEl: errEl, submitBtn: btn });
      }
    });
  });
  const saveContra = body.querySelector<HTMLButtonElement>('#btn-fp-contra-save');
  if (saveContra) {
    saveContra.addEventListener('click', () => {
      const sel = body.querySelector<HTMLSelectElement>('#fp-contraception-sel');
      const stance = (sel && sel.value) || 'none';
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'set_contraception', { stance }, { errorEl: errEl, submitBtn: saveContra });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

export function openSwitchActorModal(switchableKin: readonly SocialContactDTO[], ru: boolean, onApply: PanelApplyFn): void {
  if (!onApply) return;
  const firstId = Number((switchableKin[0] && switchableKin[0].entity_id) || 0);
  const opened = openLabeledFieldsModal({
    id: 'dlg-switch-actor',
    title: ru ? 'Переключить активного персонажа' : 'Switch Active Character',
    bodyHtml: `<label class="${TW.fieldLabel}" for="switch-actor-sel"><span>${esc(ru ? 'Член семьи' : 'Family Member')}</span>
      <select id="switch-actor-sel" class="${TW.selectInput}">
        ${switchableKin.map((k) => `<option value="${esc(String(k.entity_id))}">${esc(k.full_name || `#${k.entity_id}`)} · ${esc(k.relation_label || humanizeEnum(k.relation))}</option>`).join('')}
      </select></label>`,
    confirmLabel: ru ? 'Переключиться' : 'Switch Actor',
    cmd: 'switch_actor',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#switch-actor-sel');
      return { target_person_id: Number((sel && sel.value) || firstId) };
    },
    onApply,
  });
  if (!opened && firstId > 0) void onApply('switch_actor', { target_person_id: firstId });
}

export function openChildMilestoneModal(cid: number, ms: string, ru: boolean, onApply: PanelApplyFn): void {
  if (!onApply) return;
  const opts: [string, string][] = ms === 'secondary_track'
    ? [
        ['stem', ru ? 'STEM (Математика и науки)' : 'STEM'],
        ['economics', ru ? 'Экономика и бизнес' : 'Economics'],
        ['humanities', ru ? 'Гуманитарный и право' : 'Humanities'],
        ['trades', ru ? 'Техникум и ремесло' : 'Vocational / Trades'],
        ['athletics', ru ? 'Спорт' : 'Athletics'],
      ]
    : [
        ['uni_prep', ru ? 'Подготовка к вузу' : 'University Prep'],
        ['apprenticeship', ru ? 'Стажировка / ремесло' : 'Trade Apprenticeship'],
        ['gap_year', ru ? 'Академ. год' : 'Gap Year'],
        ['workforce_entry', ru ? 'Выход на работу' : 'Workforce Entry'],
      ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-child-milestone',
    title: ms === 'secondary_track' ? (ru ? 'Выбор школьного профиля ребёнка' : 'Child Secondary Track Milestone') : (ru ? 'Развилка 16+ для подростка' : 'Teen Crossroads Milestone'),
    bodyHtml: `<label class="${TW.fieldLabel}" for="child-ms-choice"><span>${esc(ru ? 'Направление' : 'Choice')}</span>
      <select id="child-ms-choice" class="${TW.selectInput}">${opts.map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('')}</select></label>`,
    confirmLabel: ru ? 'Утвердить' : 'Resolve Milestone',
    cmd: 'resolve_child_milestone',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#child-ms-choice');
      return { child_id: cid, milestone: ms, choice: (sel && sel.value) || opts[0][0] };
    },
    onApply,
  });
  if (!opened) void onApply('resolve_child_milestone', { child_id: cid, milestone: ms, choice: opts[0][0] });
}

export function openSpecialNeedsCareModal(cid: number, ru: boolean, onApply: PanelApplyFn): void {
  if (!onApply) return;
  const specialNeedsOpts: [string, string][] = [
    ['early_intervention', ru ? 'Ранняя интервенция' : 'Early Intervention'],
    ['iep_advocacy', ru ? 'Индивидуальный план (IEP)' : 'IEP Advocacy'],
    ['respite_care', ru ? 'Передышка для семьи' : 'Respite Care'],
    ['guardianship_trust', ru ? 'Траст опеки' : 'Guardianship Trust'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-child-special-needs',
    title: ru ? 'Программа особого ухода за ребёнком' : 'Special Needs Care Plan',
    bodyHtml: `
      <label class="${TW.fieldLabel}" for="sn-plan-sel"><span>${esc(ru ? 'План поддержки' : 'Support Plan')}</span>
        <select id="sn-plan-sel" class="${TW.selectInput}">${specialNeedsOpts.map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('')}</select>
      </label>
      <label class="${TW.schemaFieldInline}"><input id="sn-hiki-chk" type="checkbox"> <span>${esc(ru ? 'Программа реинтеграции (хикикомори)' : 'Social Re-Entry Support')}</span></label>`,
    confirmLabel: ru ? 'Назначить' : 'Save Care Plan',
    cmd: 'manage_special_needs_care',
    buildPayload: (body) => {
      const sel = body.querySelector<HTMLSelectElement>('#sn-plan-sel');
      const chk = body.querySelector<HTMLInputElement>('#sn-hiki-chk');
      return { child_id: cid, plan: (sel && sel.value) || 'early_intervention', hikikomori_reentry: Boolean(chk && chk.checked) };
    },
    onApply,
  });
  if (!opened) void onApply('manage_special_needs_care', { child_id: cid, plan: 'early_intervention', hikikomori_reentry: false });
}
