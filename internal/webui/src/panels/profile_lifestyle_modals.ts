/* Lifestyle Modals: Weekly Rhythm, Living Standard, Hobbies & Pets */

import { state } from '../state.js';
import { esc, formatMoney, formatBlocks } from '../format.js';
import { t, icon, humanizeEnum } from '../i18n_ui.js';
import { emptyState, lockedAction, resolveText, submitModalCommand } from '../ui_kit.js';
import {
  POPULAR_HOBBIES,
  RHYTHM_SLOT_COLORS,
  ensureDialogHost,
} from './profile_shared.js';
import type { LocalizedValue, MoneyLike } from '../types/app.js';
import type { HobbyItemLike, PanelApplyFn, PanelRecord } from '../types/panels.js';

export function buildVisualRhythmBlocks(
  arr: readonly number[],
  slotLabels: readonly LocalizedValue[],
): string {
  const out: string[] = [];
  arr.forEach((cnt, idx) => {
    for (let k = 0; k < Math.max(0, Math.min(40, cnt)); k++) {
      if (out.length < 40) {
        out.push(`<div class="rhythm-cell" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}" title="${esc(resolveText(slotLabels[idx], ''))}"></div>`);
      }
    }
  });
  while (out.length < 40) out.push('<div class="rhythm-cell rhythm-cell-empty"></div>');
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
    <div class="section-header-row">
      <span class="muted small-note">${esc(ru ? 'Распределите ровно 40 блоков (1 блок ≈ 2 часа в неделю).' : 'Allocate exactly 40 blocks (1 block ≈ 2 hours/week).')}</span>
      <span class="pill pill-accent" id="rhythm-modal-total-pill">${curSum}/40 · ${esc(loadWord)} ${esc(meta.rhythm_bw || 14)}</span>
    </div>
    <div class="rhythm-40-strip" id="rhythm-modal-40-strip" aria-hidden="true">${buildVisualRhythmBlocks(blocks, slotLabels)}</div>
    <div class="sub-card form-stack">
      <div class="kpi-lbl">${esc(ru ? 'Готовые пресеты' : 'Quick Presets')}</div>
      <div class="action-row">
        ${['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((pf) => `<button class="cmd-btn" data-rhythm-preset="${pf}" type="button">${esc(t('focus.' + pf, humanizeEnum(pf)))}</button>`).join('')}
        ${meta.custom_rhythm_active ? `<button class="cmd-btn" data-rhythm-reset="1" type="button">${esc(ru ? 'Сброс к фокусу' : 'Default Focus')}</button>` : ''}
      </div>
    </div>
    <div class="rhythm-grid">
      ${blocks.map((val, idx) => `
        <label class="rhythm-row">
          <span class="small-note"><i class="leg-dot u-dot-mr" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}"></i>${esc(resolveText(slotLabels[idx], ''))}</span>
          <input type="range" min="0" max="28" value="${val}" data-rhythm-slot="${idx}">
          <span class="num bold" data-rhythm-val="${idx}">${val}</span>
        </label>`).join('')}
    </div>
    <div id="rhythm-modal-budget-hint" class="muted small-note"></div>
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-close="dlg-life-rhythm" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-apply-rhythm" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Применить ритм' : 'Apply Weekly Rhythm')}</button>
    </div>`;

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
    <div id="living-std-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="card-grid-3">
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
          ? `<button class="cmd-btn active-toggle" disabled type="button">${esc(ru ? 'Активен' : 'Active')}</button>`
          : unaffordable
            ? lockedAction({ label: ru ? 'Недостаточно средств' : 'Insufficient funds', reason: ru ? 'Недостаточно наличных для этого уровня жизни' : 'Insufficient cash for this living standard' })
            : `<button class="cmd-btn" data-set-lifestyle="${esc(tierId)}" type="button">${esc(ru ? 'Выбрать' : 'Select')}</button>`;
        return `
        <div class="sub-card ${isCurrent ? 'selected-card' : ''}">
          <div class="kv-row"><strong class="${isCurrent ? 'accent' : ''}">${esc(resolveText(o.label, humanizeEnum(tierId)))}</strong><span class="pill num">${esc(costStr)}</span></div>
          ${o.bw_cost !== undefined ? `<div class="muted small-note">${esc(loadWord)} ${esc(o.bw_cost)} · ${esc(ru ? 'Стресс' : 'Stress')} ${stressDelta >= 0 ? '+' : ''}${stressDelta}</div>` : ''}
          ${cleanCue ? `<div class="small-note">${esc(cleanCue)}</div>` : ''}
          ${actionBtn}
        </div>`;
      }).join('') || emptyState({ title: ru ? 'Уровни жизни не загружены' : 'No living standards loaded' })}
    </div>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-living-standard" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      <span></span>
    </div>`;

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
    <div id="hobby-modal-error" class="modal-inline-error hidden" role="alert"></div>
    <div class="muted small-note">${esc(ru
      ? 'Хобби снижают ежемесячный стресс, развивают мастерство и открывают клубы и конкурсы.'
      : 'Hobbies lower monthly stress, build mastery, and unlock clubs and competitions.')}</div>
    <label class="field-label" for="hobby-start-sel"><span>${esc(ru ? 'Выберите направление' : 'Choose Discipline')}</span>
      <select id="hobby-start-sel" class="select-input">
        ${list.map((h) => `<option value="${esc(h.id)}">${esc(ru ? h.ru : h.en)}</option>`).join('')}
      </select>
    </label>
    <div class="modal-btn-row modal-footer-inline divider-top">
      <button class="cmd-btn" data-close="dlg-hobbies" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-start-hobby" class="cmd-btn cmd-primary" type="button">${icon('plus', 'ico-xs')} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>
    </div>`;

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
      <div id="pets-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <label class="field-label" for="pet-species-sel"><span>${esc(ru ? 'Вид питомца' : 'Species')}</span>
        <select id="pet-species-sel" class="select-input">
          <option value="dog">${esc(ru ? 'Собака' : 'Dog')}</option>
          <option value="cat">${esc(ru ? 'Кошка' : 'Cat')}</option>
          <option value="bird">${esc(ru ? 'Птица' : 'Bird')}</option>
          <option value="small_pet">${esc(ru ? 'Мелкий питомец' : 'Small Pet')}</option>
          <option value="horse">${esc(ru ? 'Лошадь' : 'Horse')}</option>
        </select>
      </label>
      <label class="field-label" for="pet-origin-sel"><span>${esc(ru ? 'Откуда взять' : 'Origin')}</span>
        <select id="pet-origin-sel" class="select-input">
          <option value="shelter">${esc(ru ? 'Приют' : 'Shelter')}</option>
          <option value="breeder">${esc(ru ? 'Питомник' : 'Breeder')}</option>
        </select>
      </label>
      <div class="modal-btn-row modal-footer-inline divider-top">
        <button class="cmd-btn" data-close="dlg-pets" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-adopt-pet" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Завести питомца' : 'Adopt Pet')}</button>
      </div>`;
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
    const petSelectHTML = petsList.length > 1
      ? `<label class="field-label" for="pet-rename-sel"><span>${esc(ru ? 'Выберите питомца' : 'Select Pet')}</span>
          <select id="pet-rename-sel" class="select-input">
            ${petsList.map((pt, idx) => `<option value="${esc(petIdOf(pt))}">${esc(resolveText(pt.name || pt.custom_name || pt.species_label || pt.species, `${ru ? 'Питомец' : 'Pet'} #${idx + 1}`))}</option>`).join('')}
          </select>
        </label>`
      : '';
    body.innerHTML = `
      <div id="pets-modal-error" class="modal-inline-error hidden" role="alert"></div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Дрессировка и выставки' : 'Training & Shows')}</div>
        <div class="action-row">
          <button class="cmd-btn" data-train-pet="obedience" type="button">${esc(ru ? 'Дрессировка' : 'Train Obedience')}</button>
          <button class="cmd-btn" data-train-pet="therapy_cert" type="button">${esc(ru ? 'Сертификат терапевта' : 'Therapy Cert')}</button>
          <button class="cmd-btn" data-train-pet="enter_show" type="button">${esc(ru ? 'Выставка' : 'Enter Show')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        ${petSelectHTML}
        <label class="field-label" for="pet-rename-input"><span>${esc(ru ? 'Новая кличка питомца' : 'Rename Active Pet')}</span>
          <input id="pet-rename-input" class="text-input" type="text" maxlength="24" placeholder="${esc(ru ? 'Введите кличку…' : 'Enter new name…')}">
        </label>
        <div class="modal-btn-row modal-footer-inline">
          <button class="cmd-btn" data-close="dlg-pets" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
          <button id="btn-rename-pet" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Переименовать' : 'Rename')}</button>
        </div>
      </div>`;
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    const errEl = body.querySelector<HTMLElement>('#pets-modal-error');
    body.querySelectorAll<HTMLButtonElement>('[data-train-pet]').forEach((b) => {
      b.addEventListener('click', () => {
        if (onApply) {
          void submitModalCommand(dlg, onApply, 'train_pet', { mode: b.dataset.trainPet }, { errorEl: errEl, submitBtn: b });
        }
      });
    });
    const renameBtn = body.querySelector<HTMLButtonElement>('#btn-rename-pet');
    if (renameBtn) {
      renameBtn.addEventListener('click', () => {
        const inp = body.querySelector<HTMLInputElement>('#pet-rename-input');
        const custom_name = (inp ? inp.value : '').trim();
        if (!custom_name) return;
        const petSel = body.querySelector<HTMLSelectElement>('#pet-rename-sel');
        const pet_id = petSel ? String(petSel.value || '') : firstPetId;
        if (onApply) {
          void submitModalCommand(dlg, onApply, 'rename_pet', { pet_id, custom_name }, { errorEl: errEl, submitBtn: renameBtn });
        }
      });
    }
  }
  if (!dlg.open) dlg.showModal();
}
