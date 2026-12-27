/* Profile Shared Helpers, Dialog Hosts & Constants */

import { state } from '../state.js';
import { esc } from '../format.js';
import { humanizeEnum } from '../i18n_ui.js';
import { ensureModalDialog, infoPopover, lookupAvailability, modalFooter, resolveText, submitModalCommand } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import type {
  AvailabilityMap,
  LocalizedValue,
  WebUIState,
  WorkstationBundle,
} from '../types/app.js';
import type {
  CanonicalReligionSpec,
  DialogHost,
  GoalMetricSpec,
  HobbyItemLike,
  PanelApplyFn,
  PanelRecord,
  PanelViewData,
  PopularHobbySpec,
  ProfileExtraOptions,
  RoutineTierSummary,
  SingleSelectModalOptions,
  SubscriptionItemLike,
} from '../types/panels.js';

// Dynamic 10-Metric Custom Goal Definitions (100% aligned with Go modern.AllGoalMetricKinds)
export const GOAL_METRIC_SPECS: readonly GoalMetricSpec[] = [
  { id: 'savings_usd', en: 'Liquid Savings', ru: 'Сбережения', unitEn: 'USD', unitRu: 'USD', min: 100, max: 100000000, def: 10000, phEn: 'e.g. 10000', phRu: 'напр. 10000' },
  { id: 'net_worth_usd', en: 'Net Worth', ru: 'Чистый капитал', unitEn: 'USD', unitRu: 'USD', min: 1000, max: 1000000000, def: 100000, phEn: 'e.g. 100000', phRu: 'напр. 100000' },
  { id: 'education', en: 'Education Level', ru: 'Образование', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 80, phEn: '10–100', phRu: '10–100' },
  { id: 'health', en: 'Health Score', ru: 'Здоровье', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 90, phEn: '10–100', phRu: '10–100' },
  { id: 'reputation', en: 'Reputation', ru: 'Репутация', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 75, phEn: '10–100', phRu: '10–100' },
  { id: 'countries_visited', en: 'Countries Visited', ru: 'Посещённые страны', unitEn: 'countries', unitRu: 'стран', min: 1, max: 186, def: 10, phEn: '1–186', phRu: '1–186' },
  { id: 'books_read', en: 'Books Read', ru: 'Прочитано книг', unitEn: 'books', unitRu: 'книг', min: 1, max: 1000, def: 25, phEn: 'e.g. 25', phRu: 'напр. 25' },
  { id: 'hobby_skill', en: 'Top Hobby Mastery', ru: 'Мастерство хобби', unitEn: '0–100', unitRu: '0–100', min: 10, max: 100, def: 70, phEn: '10–100', phRu: '10–100' },
  { id: 'whims_fulfilled', en: 'Wishes Fulfilled', ru: 'Исполненные желания', unitEn: 'wishes', unitRu: 'желаний', min: 1, max: 500, def: 10, phEn: 'e.g. 10', phRu: 'напр. 10' },
  { id: 'vow_months', en: 'Life Vow Streak', ru: 'Верность обету', unitEn: 'months', unitRu: 'мес.', min: 6, max: 600, def: 24, phEn: 'e.g. 24', phRu: 'напр. 24' },
];

export const POPULAR_HOBBIES: readonly PopularHobbySpec[] = [
  { id: 'running', en: 'Running', ru: 'Бег', minAge: 6 },
  { id: 'painting', en: 'Painting', ru: 'Живопись', minAge: 6 },
  { id: 'guitar', en: 'Guitar', ru: 'Гитара', minAge: 8 },
  { id: 'chess', en: 'Chess', ru: 'Шахматы', minAge: 6 },
  { id: 'cooking', en: 'Cooking', ru: 'Кулинария', minAge: 12 },
  { id: 'photography', en: 'Photography', ru: 'Фотография', minAge: 10 },
  { id: 'creative_writing', en: 'Creative Writing', ru: 'Писательство', minAge: 10 },
  { id: 'coding_oss', en: 'Open-Source Coding', ru: 'Программирование', minAge: 12 },
  { id: 'gardening', en: 'Gardening', ru: 'Садоводство', minAge: 12 },
  { id: 'cycling', en: 'Cycling', ru: 'Велоспорт', minAge: 6 },
  { id: 'swimming', en: 'Swimming', ru: 'Плавание', minAge: 6 },
  { id: 'piano', en: 'Piano', ru: 'Фортепиано', minAge: 6 },
  { id: 'yoga', en: 'Yoga', ru: 'Йога', minAge: 12 },
  { id: 'woodworking', en: 'Woodworking', ru: 'Столярное дело', minAge: 16 },
  { id: 'martial_arts', en: 'Martial Arts', ru: 'Единоборства', minAge: 8 },
];

export const CANONICAL_RELIGIONS: readonly CanonicalReligionSpec[] = [
  { id: 'catholic', en: 'Catholicism', ru: 'Католицизм' },
  { id: 'protestant', en: 'Protestantism', ru: 'Протестантизм' },
  { id: 'orthodox', en: 'Eastern Orthodoxy', ru: 'Православие' },
  { id: 'sunni_islam', en: 'Sunni Islam', ru: 'Суннитский ислам' },
  { id: 'shia_islam', en: 'Shia Islam', ru: 'Шиитский ислам' },
  { id: 'hindu', en: 'Hinduism', ru: 'Индуизм' },
  { id: 'buddhist', en: 'Buddhism', ru: 'Буддизм' },
  { id: 'jewish', en: 'Judaism', ru: 'Иудаизм' },
  { id: 'sikh', en: 'Sikhism', ru: 'Сикхизм' },
  { id: 'shinto_folk', en: 'Shinto & Folk Traditions', ru: 'Синтоизм и народные традиции' },
  { id: 'indigenous_traditional', en: 'Indigenous Traditions', ru: 'Традиционные верования' },
];

// Six strictly distinct semantic chart tokens (PT-38: verified unique across all 8 themes, zero hex literals)
export const RHYTHM_SLOT_COLORS: readonly string[] = [
  'var(--chart-1)',
  'var(--chart-2)',
  'var(--chart-3)',
  'var(--chart-4)',
  'var(--chart-5)',
  'var(--chart-6)',
];

const MEDICAL_SUB_SLOTS = new Set(['health_plan', 'concierge_medicine']);
const MEDICAL_SUB_RE = /health_plan|concierge_med|medical_ins|dental_ins|private_health/i;

export function isMedicalSubscription(item: SubscriptionItemLike | unknown): boolean {
  if (!item || typeof item !== 'object') return false;
  const sub = item as SubscriptionItemLike;
  const slot = String(sub.slot || '').toLowerCase().trim();
  if (slot) return MEDICAL_SUB_SLOTS.has(slot);
  const defId = String(sub.def_id || sub.id || '').toLowerCase().trim();
  if (defId && MEDICAL_SUB_RE.test(defId)) return true;
  const cat = String(sub.category || '').toLowerCase().trim();
  if (cat === 'medical' || cat === 'health_insurance') return true;
  return false;
}

type ExtendedProfileState = WebUIState & {
  actionsAvailability?: AvailabilityMap;
};

type ExtendedBundle = WorkstationBundle & {
  actions?: AvailabilityMap;
};

export function getAvailabilityMap(extra: ProfileExtraOptions = {}): AvailabilityMap {
  if (extra && extra.actionsAvailability) return extra.actionsAvailability;
  const extState = state as ExtendedProfileState;
  if (extState.actionsAvailability) return extState.actionsAvailability;
  if (state.actionsHubData) return state.actionsHubData as AvailabilityMap;
  const extBundle = state.bundle as ExtendedBundle | null;
  if (extBundle && extBundle.actions) return extBundle.actions;
  return null;
}

export function isExplicitlyAvailable(cmd: string, availMap: AvailabilityMap): boolean {
  const entry = lookupAvailability(cmd, availMap);
  if (!entry) return false;
  if (typeof entry === 'boolean') return entry;
  if (typeof entry === 'string') return entry === 'available' || entry === 'ready';
  return entry.available === true || entry.status === 'available' || entry.status === 'ready';
}

export interface ProfilePanelBase {
  langStr: string;
  ru: boolean;
  idMeta: PanelRecord;
  ov: PanelRecord;
  age: number;
  subs: PanelRecord[];
}

export function resolveProfilePanelBase(
  idData: PanelViewData | null | undefined,
  subsData: PanelViewData | null | undefined,
  extra: ProfileExtraOptions = {},
): ProfilePanelBase {
  const langStr = String(extra.lang || state.lang || 'en');
  const ru = langStr === 'ru';
  const idMeta = ((idData && idData.meta) || {}) as PanelRecord;
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const age = Number(idMeta.age_years ?? extra.ageYears ?? ov.age_years ?? 0);
  const subs = (subsData && Array.isArray(subsData.items) ? subsData.items : []) as PanelRecord[];
  return { langStr, ru, idMeta, ov, age, subs };
}

export function renderActiveSubscriptionRows(plans: readonly PanelRecord[], ru: boolean): string {
  return plans.map((p) => `
        <div class="${TW.kvRow}">
          <span class="${TW.bold}">${esc(resolveText(p.name, ''))}</span>
          <span class="${TW.footerBtnGroup}">
            <span class="${pillClass({ extra: TW.num })}">${esc(resolveText(p.upkeep, ''))}</span>
            <button class="${btnClass({ card: true })}" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </span>
        </div>`).join('');
}

export function bindSubscriptionActions(wrap: HTMLElement, onApply: PanelApplyFn): void {
  wrap.querySelectorAll<HTMLElement>('[data-cancel-sub]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('cancel_subscription', { item_id: Number(btn.dataset.cancelSub) });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-buy-sub]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('buy_item', { item_def_id: btn.dataset.buySub });
    });
  });
}

export function canMountInteractiveDialog(id: string): boolean {
  if (typeof document === 'undefined') return false;
  if (document.getElementById(id)) return true;
  return typeof globalThis.HTMLDialogElement !== 'undefined';
}

export function ensureDialogHost(
  id: string,
  title: string,
  sizeClass = 'modal-narrow',
): DialogHost | null {
  const resolvedSize = sizeClass === 'modal-narrow' ? 'modal-narrow w-(--modal-w-narrow)' : sizeClass;
  const dlg = ensureModalDialog(id, title, { sizeClass: resolvedSize });
  if (!dlg || typeof dlg.showModal !== 'function') return null;
  const stem = id.replace(/^dlg-/, '');
  const body = (dlg.querySelector && (
    dlg.querySelector<HTMLElement>(`#${id}-body`)
    || dlg.querySelector<HTMLElement>(`#${stem}-modal-body`)
    || dlg.querySelector<HTMLElement>('.modal-body')
  ))
    || document.getElementById(`${id}-body`)
    || document.getElementById(`${stem}-modal-body`)
    || dlg;
  const foot = (dlg.querySelector && (
    dlg.querySelector<HTMLElement>(`#${id}-foot`)
    || dlg.querySelector<HTMLElement>(`#${stem}-modal-foot`)
    || dlg.querySelector<HTMLElement>('.modal-foot')
  ))
    || document.getElementById(`${id}-foot`)
    || document.getElementById(`${stem}-modal-foot`)
    || null;
  return { dlg, body, foot };
}

export function normalizeRoutineScore(raw: unknown, fallback = 80): number {
  const n = Number(raw);
  if (!Number.isFinite(n) || n <= 0) return fallback;
  if (n <= 1.0) {
    if (n >= 0.95) return 95;
    if (n >= 0.7) return 80;
    return 50;
  }
  if (n >= 90) return 95;
  if (n >= 65) return 80;
  return 50;
}

export function routineTierLabels(
  sleepScore: unknown,
  dietScore: unknown,
  ru: boolean,
): RoutineTierSummary {
  const sScore = normalizeRoutineScore(sleepScore, 80);
  const dScore = normalizeRoutineScore(dietScore, 80);
  const sleepLabel = sScore >= 90
    ? (ru ? 'Идеальный' : 'Optimal')
    : sScore >= 65
      ? (ru ? 'Хороший' : 'Healthy')
      : (ru ? 'Средний' : 'Moderate');
  const dietLabel = dScore >= 90
    ? (ru ? 'Строгий ЗОЖ' : 'Optimal Nutrition')
    : dScore >= 65
      ? (ru ? 'Сбалансированное' : 'Balanced')
      : (ru ? 'Обычное' : 'Standard');
  return { sScore, dScore, sleepLabel, dietLabel };
}

export function traitTipHtml(label: LocalizedValue | unknown, ru: boolean): string {
  const txt = resolveText(label, '');
  return infoPopover({
    label: txt,
    what: ru ? 'Личностная черта, влияющая на стресс, учёбу, отношения и случайные события.' : 'Personality trait shaping stress response, learning velocity, social warmth, and event outcomes.',
    formula: ru ? 'Активна постоянно и комбинируется с другими чертами и жизненным укладом.' : 'Applies continuously alongside innate attributes and lifestyle habits.',
    improve: ru ? 'Новые черты формируются через решения, обеты, хобби и длительный опыт.' : 'Earned traits develop organically through choices, vows, hobbies, and milestones.',
  });
}

export function hobbyTipHtml(hb: HobbyItemLike | LocalizedValue | unknown, ru: boolean): string {
  const isObj = Boolean(hb && typeof hb === 'object');
  const obj = isObj ? (hb as HobbyItemLike) : null;
  const lbl = resolveText(obj ? (obj.label || obj.name || humanizeEnum(obj.id)) : hb, '');
  const tier = obj ? resolveText(obj.tier, ru ? 'базовый' : 'Casual') : (ru ? 'активно' : 'Active');
  const skill = obj ? Math.round(Number(obj.skill || 0)) : 0;
  return infoPopover({
    label: lbl,
    what: ru ? `Увлечение (${tier} · мастерство ${skill}/100).` : `Active hobby (${tier} · mastery ${skill}/100).`,
    formula: ru ? 'Снижает стресс, даёт пассивное восстановление и открывает клубы, конкурсы и публикации.' : 'Eases monthly stress, builds mastery, and unlocks clubs, competitions, and published works.',
    improve: ru ? 'Повышайте уровень, посещайте клуб и участвуйте в соревнованиях в разделе «Образ жизни».' : 'Upgrade tier, attend hobby clubs, or enter competitions in the Lifestyle tab.',
  });
}

// Display-First Option Picker Modal helper for Parenting / Elder Care / Contraception (SYS-02)
export function openSingleSelectModal({
  id,
  title,
  label,
  options,
  current,
  confirmLabel,
  onSubmit,
}: SingleSelectModalOptions): boolean {
  const ru = state.lang === 'ru';
  const host = ensureDialogHost(id, title, 'modal-narrow');
  if (!host) return false;
  const { dlg, body } = host;
  body.innerHTML = `
    <div id="${esc(id)}-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <label class="${TW.fieldLabel}" for="${esc(id)}-select"><span>${esc(label)}</span>
      <select id="${esc(id)}-select" class="${TW.selectInput}">
        ${options.map(([v, l]) => `<option value="${esc(v)}" ${String(current) === String(v) ? 'selected' : ''}>${esc(l)}</option>`).join('')}
      </select>
    </label>
    ${modalFooter(
      `<button class="${btnClass()}" data-close="${esc(id)}" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
      `<button id="${esc(id)}-confirm" class="${btnClass({ variant: 'primary' })}" type="button">${esc(confirmLabel || (ru ? 'Применить' : 'Apply'))}</button>`,
    )}`;
  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const okBtn = body.querySelector<HTMLButtonElement>(`#${id}-confirm`);
  const errEl = body.querySelector<HTMLElement>(`#${id}-error`);
  if (okBtn) {
    okBtn.addEventListener('click', () => {
      const sel = body.querySelector<HTMLSelectElement>(`#${id}-select`);
      const val = (sel && sel.value) || current;
      if (onSubmit) {
        void submitModalCommand(dlg, () => onSubmit(val), id, {}, { errorEl: errEl, submitBtn: okBtn });
      } else {
        dlg.close();
      }
    });
  }
  if (!dlg.open) dlg.showModal();
  return true;
}
