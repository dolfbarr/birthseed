/* Center Workspace Shared Constants, Formatters & Helpers */

import { state } from '../state.js';
import { esc, resolveActiveDisplayCurrency, type DisplayCurrencySpec } from '../format.js';
import { icon, humanizeEnum, localizeCountryISO } from '../i18n_ui.js';
import { confirmDialog, ensureModalDialog, modalFooter, submitModalCommand } from '../ui_kit.js';
import { TW, btnClass, cx } from '../tw_classes.js';
import type { AvailabilityEntryObject } from '../types/app.js';
import type {
  CanonicalLanguageOption,
  CanonicalSideHustle,
  CareerTrackLabel,
  PanelApplyFn,
  PanelRecord,
} from '../types/panels.js';

export function buildAvailabilityMap(): Map<string, AvailabilityEntryObject> {
  const map = new Map<string, AvailabilityEntryObject>();
  const cmdCounts = new Map<string, number>();
  const hub = state && (state.actionsHubData || state.actionsHub);
  if (hub && Array.isArray(hub.items)) {
    for (const raw of hub.items) {
      const it = raw as AvailabilityEntryObject | null | undefined;
      if (!it) continue;
      if (it.id) map.set(it.id, it);
      if (it.cmd_type) cmdCounts.set(it.cmd_type, (cmdCounts.get(it.cmd_type) || 0) + 1);
    }
    for (const raw of hub.items) {
      const it = raw as AvailabilityEntryObject | null | undefined;
      if (!it || !it.cmd_type) continue;
      const prev = map.get(it.cmd_type);
      if ((cmdCounts.get(it.cmd_type) || 0) === 1 || !prev || (!prev.available && it.available)) {
        map.set(it.cmd_type, it);
      }
    }
  }
  const cmds = state && state.commands;
  if (Array.isArray(cmds)) {
    for (const c of cmds) {
      if (c && c.type && !map.has(c.type)) {
        map.set(c.type, c as unknown as AvailabilityEntryObject);
      }
    }
  }
  return map;
}

export const CAREER_TRACK_LABELS: Record<string, CareerTrackLabel> = {
  tech: { en: 'Tech & Software', ru: 'Технологии и IT' },
  finance: { en: 'Finance & Banking', ru: 'Финансы и банкинг' },
  medicine: { en: 'Medicine & Surgery', ru: 'Медицина и хирургия' },
  allied_health: { en: 'Allied Health', ru: 'Смежная медицина' },
  law: { en: 'Law & Judiciary', ru: 'Право и юриспруденция' },
  science: { en: 'Science & Research', ru: 'Наука и исследования' },
  energy: { en: 'Energy & Utilities', ru: 'Энергетика' },
  consumer: { en: 'Retail & Consumer', ru: 'Торговля и сервис' },
  real_estate: { en: 'Real Estate & Development', ru: 'Недвижимость и девелопмент' },
  defense: { en: 'Defense & Aerospace', ru: 'Оборона и аэрокосмос' },
  education: { en: 'Education & Academia', ru: 'Образование и академия' },
  transport: { en: 'Transport & Aviation', ru: 'Транспорт и авиация' },
  policy: { en: 'Public Policy & Civil Service', ru: 'Госслужба и политика' },
  sports: { en: 'Pro Sports', ru: 'Про-спорт' },
  coaching: { en: 'Coaching & Athletics', ru: 'Тренерство и спорт' },
  creative: { en: 'Creative Arts & Design', ru: 'Творчество и дизайн' },
  strategy: { en: 'Strategy & Chess', ru: 'Стратегия и шахматы' },
  hospitality: { en: 'Hospitality & Culinary', ru: 'Гостеприимство и рестораны' },
  trades: { en: 'Skilled Trades', ru: 'Ремёсла и инженерия' },
  media: { en: 'Media & Film', ru: 'Медиа и кино' },
  public_safety: { en: 'Public Safety', ru: 'Безопасность и службы' },
  military: { en: 'Military Service', ru: 'Военная служба' },
  agritech: { en: 'AgriTech & Farming', ru: 'Агротех и сельское хозяйство' },
  esports: { en: 'Esports & Gaming', ru: 'Киберспорт' },
  mining: { en: 'Mining & Extraction', ru: 'Горное дело и добыча' },
};

export function localizeCareerTrack(trackId: unknown, lang: string = state.lang): string {
  const key = String(trackId || '').trim().toLowerCase();
  if (!key) return '';
  const entry = CAREER_TRACK_LABELS[key];
  if (entry) return lang === 'ru' ? entry.ru : entry.en;
  return humanizeEnum(key);
}

export const CANONICAL_SIDE_HUSTLES: readonly CanonicalSideHustle[] = [
  {
    id: 'teen_part_time',
    en: 'Teen Part-Time Job',
    ru: 'Подработка для подростков',
    descEn: 'Entry part-time shift work for teens (14–17) to build savings and early work habits.',
    descRu: 'Неполный рабочий день для подростков (14–17 лет): первые деньги и опыт.',
    bw_cost: 14,
  },
  {
    id: 'academic_tutoring',
    en: 'Academic Tutoring',
    ru: 'Репетиторство',
    descEn: 'Steady hourly tutoring income backed by your education and earned degrees.',
    descRu: 'Стабильный почасовой доход на базе образования и дипломов.',
    bw_cost: 12,
  },
  {
    id: 'freelance_consulting',
    en: 'Freelance Consulting',
    ru: 'Фриланс и консалтинг',
    descEn: 'Flexible client project income with strong skill scaling and mental load.',
    descRu: 'Гибкий доход от проектов клиентов с ростом навыков и нагрузкой.',
    bw_cost: 14,
  },
  {
    id: 'gig_delivery',
    en: 'Gig Delivery',
    ru: 'Курьерская доставка',
    descEn: 'Fast on-demand delivery earnings with minimal credential barriers.',
    descRu: 'Быстрый заработок на доставке без строгих требований к диплому.',
    bw_cost: 14,
  },
  {
    id: 'rideshare_driver',
    en: 'Rideshare Driver',
    ru: 'Водитель такси',
    descEn: 'Driving passengers on flexible hours; stronger net yield with your own car.',
    descRu: 'Поездки по гибкому графику; выше доход при наличии личного авто.',
    bw_cost: 15,
  },
  {
    id: 'digital_microshop',
    en: 'Digital Microshop',
    ru: 'Интернет-магазин',
    descEn: 'Run an online niche storefront with scalable recurring sales.',
    descRu: 'Нишевый онлайн-магазин с потенциалом масштабирования выручки.',
    bw_cost: 14,
  },
  {
    id: 'skilled_handyman',
    en: 'Skilled Handyman',
    ru: 'Мастер на час',
    descEn: 'Practical repair and trade jobs; boosted by technical skills and certifications.',
    descRu: 'Ремонтные и бытовые работы; выше доход при наличии ремесленных навыков.',
    bw_cost: 15,
  },
  {
    id: 'indie_app_sideproject',
    en: 'Indie App / Side Project',
    ru: 'Инди-приложение / пет-проект',
    descEn: 'Build software or digital tools with compounding product revenue potential.',
    descRu: 'Разработка софта и цифровых продуктов с накопительным доходом.',
    bw_cost: 14,
  },
];

export const PROPERTY_CLASS_OPTIONS: readonly { id: string; en: string; ru: string }[] = [
  { id: 'residential', en: 'Residential', ru: 'Жилая' },
  { id: 'commercial_retail', en: 'Commercial Retail', ru: 'Торговая площадь' },
  { id: 'commercial_office', en: 'Commercial Office', ru: 'Офисный блок' },
  { id: 'commercial_warehouse', en: 'Warehouse', ru: 'Складской терминал' },
  { id: 'residential_multifamily', en: 'Multifamily', ru: 'Доходный дом' },
  { id: 'land_agri_timber', en: 'Land & Timber', ru: 'Земля и лес' },
];

export function isCommercialPropertyClass(raw: unknown): boolean {
  const k = String(raw || '').trim().toLowerCase();
  return k === 'commercial_retail' || k === 'retail'
    || k === 'commercial_office' || k === 'office'
    || k === 'commercial_warehouse' || k === 'warehouse'
    || k === 'commercial' || k === 'industrial';
}

export function isLandPropertyClass(raw: unknown): boolean {
  const k = String(raw || '').trim().toLowerCase();
  return k === 'land_agri_timber' || k === 'land' || k === 'agricultural';
}

export function isIncomeOnlyPropertyClass(raw: unknown): boolean {
  const k = String(raw || '').trim().toLowerCase();
  return k !== '' && k !== 'residential';
}

export function propertyTiersForClass(propClass: unknown, ru: boolean): [string, string][] {
  const k = String(propClass || 'residential').trim().toLowerCase();
  if (isCommercialPropertyClass(k)) {
    return [
      ['small', ru ? 'Малый формат' : 'Small Starter'],
      ['mid', ru ? 'Средний формат' : 'Mid-Tier Space'],
      ['prime', ru ? 'Класс A (Премиум)' : 'Class A Prime'],
    ];
  }
  if (k === 'residential_multifamily' || k === 'multifamily') {
    return [
      ['4plex', ru ? '4-кв. дом (4plex)' : '4-Plex (4 units)'],
      ['12unit', ru ? '12-кв. дом' : '12-Unit Building'],
      ['40unit', ru ? '40-кв. комплекс' : '40-Unit Block'],
    ];
  }
  if (isLandPropertyClass(k)) {
    return [
      ['small_plot', ru ? 'Участок (5 га)' : 'Small Plot (5 ha)'],
      ['cropland', ru ? 'Пашня (40 га)' : 'Cropland (40 ha)'],
      ['timberland', ru ? 'Лес (150 га)' : 'Timberland (150 ha)'],
    ];
  }
  return [
    ['studio', ru ? 'Студия' : 'Studio'],
    ['apartment_1br', ru ? 'Квартира 1-комн.' : '1BR Apartment'],
    ['family_home', ru ? 'Семейный дом' : 'Family Home'],
    ['suburban_house', ru ? 'Загородный дом' : 'Suburban House'],
    ['luxury_penthouse', ru ? 'Пентхаус / Люкс' : 'Luxury Penthouse'],
    ['luxury_villa', ru ? 'Вилла / Поместье' : 'Luxury Villa'],
    ['private_island', ru ? 'Частный остров' : 'Private Island'],
  ];
}

export function propertyUseModesForClass(
  propClass: unknown,
  ru: boolean,
): { locked: boolean; defaultMode: string; options: [string, string][] } {
  const k = String(propClass || 'residential').trim().toLowerCase();
  if (isCommercialPropertyClass(k)) {
    return {
      locked: true,
      defaultMode: 'commercial_rental',
      options: [['commercial_rental', ru ? 'Коммерческая аренда' : 'Commercial Rental']],
    };
  }
  if (k === 'residential_multifamily' || k === 'multifamily' || isLandPropertyClass(k)) {
    return {
      locked: true,
      defaultMode: 'rental',
      options: [['rental', ru ? 'Доходная аренда' : 'Investment Rental']],
    };
  }
  return {
    locked: false,
    defaultMode: 'primary',
    options: [
      ['primary', ru ? 'Основное жильё' : 'Primary Residence'],
      ['rental', ru ? 'Сдача в аренду' : 'Investment Rental'],
      ['vacation', ru ? 'Отпускная дача' : 'Vacation Home'],
    ],
  };
}

export function localizePropertyClass(raw: unknown, ru: boolean): string {
  const k = String(raw || '').trim().toLowerCase();
  const map: Record<string, string> = {
    residential: ru ? 'Жилая' : 'Residential',
    residential_multifamily: ru ? 'Доходный дом' : 'Multifamily',
    multifamily: ru ? 'Доходный дом' : 'Multifamily',
    land_agri_timber: ru ? 'Земля и лес' : 'Land & Timber',
    land: ru ? 'Земля и лес' : 'Land & Timber',
    agricultural: ru ? 'Земля и лес' : 'Land & Timber',
    commercial_retail: ru ? 'Торговая площадь' : 'Commercial Retail',
    retail: ru ? 'Торговая площадь' : 'Commercial Retail',
    commercial_office: ru ? 'Офисный блок' : 'Commercial Office',
    office: ru ? 'Офисный блок' : 'Commercial Office',
    commercial_warehouse: ru ? 'Складской терминал' : 'Warehouse',
    warehouse: ru ? 'Складской терминал' : 'Warehouse',
    commercial: ru ? 'Коммерческая' : 'Commercial',
    industrial: ru ? 'Промышленная' : 'Industrial',
  };
  return map[k] || (ru ? 'Недвижимость' : 'Property');
}

export function getActiveDisplayCurrency(): DisplayCurrencySpec {
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as Record<string, unknown>;
  return resolveActiveDisplayCurrency(ov, state.displayCurrency);
}

export interface LabeledFieldsModalOptions {
  id: string;
  title: string;
  bodyHtml: string;
  confirmLabel?: string;
  cancelLabel?: string;
  danger?: boolean;
  onBind?: (body: HTMLElement, dlg: HTMLDialogElement) => void;
  cmd: string;
  buildPayload: (body: HTMLElement) => PanelRecord | null;
  onApply: PanelApplyFn;
}

export function openLabeledFieldsModal(opts: LabeledFieldsModalOptions): boolean {
  if (typeof document === 'undefined' || typeof globalThis.HTMLDialogElement === 'undefined') {
    return false;
  }
  const ru = state.lang === 'ru';
  const dlg = ensureModalDialog(opts.id, opts.title, { sizeClass: 'modal-narrow w-(--modal-w-narrow)' });
  if (!dlg || typeof dlg.showModal !== 'function') return false;
  const body = document.getElementById(`${opts.id}-body`);
  const foot = document.getElementById(`${opts.id}-foot`);
  if (!body) return false;
  body.innerHTML = `<div id="${esc(opts.id)}-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>${opts.bodyHtml}`;
  const footHtml = `
    <button class="${btnClass()}" data-close="${esc(opts.id)}" type="button">${esc(opts.cancelLabel || (ru ? 'Отмена' : 'Cancel'))}</button>
    <button id="${esc(opts.id)}-submit" class="${btnClass({ variant: opts.danger ? 'danger' : 'primary' })}" type="button">${esc(opts.confirmLabel || (ru ? 'Применить' : 'Apply'))}</button>`;
  if (foot) {
    foot.classList.remove('hidden');
    foot.innerHTML = footHtml;
  } else {
    body.innerHTML += modalFooter(footHtml, '');
  }
  const footScope: HTMLElement = foot || body;
  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => {
    if (dlg.open && typeof dlg.close === 'function') dlg.close();
  }));
  if (typeof opts.onBind === 'function') opts.onBind(body, dlg);
  const submitBtn = footScope.querySelector<HTMLButtonElement>(`#${opts.id}-submit`);
  const errEl = body.querySelector<HTMLElement>(`#${opts.id}-error`);
  if (submitBtn && opts.onApply) {
    submitBtn.addEventListener('click', () => {
      const payload = opts.buildPayload(body);
      if (payload === null) return;
      void submitModalCommand(dlg, opts.onApply, opts.cmd, payload, { errorEl: errEl, submitBtn });
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
  return true;
}

export function resolveCountryName(iso3: unknown, fallback = ''): string {
  return localizeCountryISO(String(iso3 || ''), fallback, state.lang);
}

export function stripTUIBrackets(raw: unknown): string {
  return String(raw || '')
    .replace(/\[(?:Разрешено|Недоступно|Allowed|Unavailable|Locked|Eligible)\]/gi, '')
    .replace(/\[(?:Нужно|Needs?):\s*([^\]]+)\]/gi, '$1')
    .replace(/\s{2,}/g, ' ')
    .trim();
}

const MACRO_LANG_LABELS: Record<string, CareerTrackLabel> = {
  english: { en: 'English', ru: 'Английский' },
  spanish: { en: 'Spanish', ru: 'Испанский' },
  french: { en: 'French', ru: 'Французский' },
  german: { en: 'German', ru: 'Немецкий' },
  italian: { en: 'Italian', ru: 'Итальянский' },
  portuguese: { en: 'Portuguese', ru: 'Португальский' },
  russian: { en: 'Russian', ru: 'Русский' },
  mandarin: { en: 'Mandarin Chinese', ru: 'Китайский (мандарин)' },
  japanese: { en: 'Japanese', ru: 'Японский' },
  korean: { en: 'Korean', ru: 'Корейский' },
  arabic: { en: 'Arabic', ru: 'Арабский' },
  hindi: { en: 'Hindi', ru: 'Хинди' },
  turkish: { en: 'Turkish', ru: 'Турецкий' },
  dutch: { en: 'Dutch', ru: 'Нидерландский' },
  polish: { en: 'Polish', ru: 'Польский' },
  swedish: { en: 'Swedish', ru: 'Шведский' },
  vietnamese: { en: 'Vietnamese', ru: 'Вьетнамский' },
  thai: { en: 'Thai', ru: 'Тайский' },
  indonesian: { en: 'Indonesian', ru: 'Индонезийский' },
};

const COUNTRY_MACRO_LANGS: Record<string, readonly string[]> = {
  USA: ['english'], GBR: ['english'], CAN: ['english', 'french'], AUS: ['english'], NZL: ['english'], IRL: ['english'], SGP: ['english', 'mandarin'],
  ESP: ['spanish'], MEX: ['spanish'], ARG: ['spanish'], COL: ['spanish'], CHL: ['spanish'], PER: ['spanish'],
  FRA: ['french'], BEL: ['dutch', 'french'], CHE: ['german', 'french', 'italian'], LUX: ['french', 'german'],
  DEU: ['german'], AUT: ['german'],
  ITA: ['italian'],
  PRT: ['portuguese'], BRA: ['portuguese'],
  RUS: ['russian'], BLR: ['russian'], KAZ: ['russian'],
  CHN: ['mandarin'], TWN: ['mandarin'], HKG: ['mandarin', 'english'],
  JPN: ['japanese'],
  KOR: ['korean'],
  SAU: ['arabic'], ARE: ['arabic', 'english'], EGY: ['arabic'], MAR: ['arabic', 'french'], QAT: ['arabic', 'english'], JOR: ['arabic'],
  IND: ['hindi', 'english'],
  TUR: ['turkish'], AZE: ['turkish'],
  NLD: ['dutch'],
  POL: ['polish'],
  SWE: ['swedish'],
  VNM: ['vietnamese'],
  THA: ['thai'],
  IDN: ['indonesian'],
};

export function canonicalLanguagesForCountry(
  iso3: unknown,
  countryName: unknown,
  ru: boolean,
): CanonicalLanguageOption[] {
  const code = String(iso3 || '').toUpperCase().trim();
  const macro = COUNTRY_MACRO_LANGS[code];
  if (macro && macro.length) {
    return macro.map((id) => ({
      id,
      label: (MACRO_LANG_LABELS[id] && (ru ? MACRO_LANG_LABELS[id].ru : MACRO_LANG_LABELS[id].en)) || humanizeEnum(id),
    }));
  }
  const out: CanonicalLanguageOption[] = [];
  if (/^[A-Z]{3}$/.test(code)) {
    const labelName = String(countryName || code);
    out.push({
      id: `local_national:${code}`,
      label: ru
        ? `Национальный язык (${labelName})`
        : `National Language (${labelName})`,
    });
  }
  out.push({
    id: 'english',
    label: ru ? 'Английский (международный)' : 'English (International)',
  });
  return out;
}

const CANONICAL_DOMAINS = new Set(['life', 'career', 'finance', 'health', 'social', 'civic', 'world', 'legal', 'education']);

export function normalizeChronDomain(c: PanelRecord | { domain?: string; category?: string } | null | undefined): string {
  const rec = c as { domain?: unknown; category?: unknown } | null | undefined;
  const raw = String((rec && (rec.domain || rec.category)) || 'life').toLowerCase().trim();
  if (CANONICAL_DOMAINS.has(raw)) return raw;
  if (raw === 'event' || raw === 'milestone' || raw === 'story') return 'life';
  if (raw === 'money' || raw === 'business' || raw === 'market' || raw === 'tax') return 'finance';
  if (raw === 'work' || raw === 'job') return 'career';
  if (raw === 'family' || raw === 'kinship' || raw === 'relationship') return 'social';
  if (raw === 'crime' || raw === 'court' || raw === 'law') return 'legal';
  if (raw === 'politics' || raw === 'government') return 'civic';
  if (raw === 'school' || raw === 'university' || raw === 'study') return 'education';
  if (raw === 'geo' || raw === 'travel' || raw === 'macro') return 'world';
  return 'life';
}

export function normalizeSentiment(raw: unknown): 'positive' | 'negative' | 'warning' | 'neutral' {
  const s = String(raw || 'neutral').toLowerCase().trim();
  if (s === 'positive' || s === 'good') return 'positive';
  if (s === 'negative' || s === 'bad') return 'negative';
  if (s === 'warning' || s === 'warn' || s === 'caution') return 'warning';
  return 'neutral';
}

export function normalizeImportance(raw: unknown): 'milestone' | 'notable' | 'routine' {
  const imp = String(raw || 'routine').toLowerCase().trim();
  if (imp === 'milestone' || imp === 'major') return 'milestone';
  if (imp === 'notable' || imp === 'medium') return 'notable';
  return 'routine';
}

export function buildCareerRoadmapTriggerHTML(ru: boolean): string {
  return `
    <div class="card" id="career-roadmap-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${icon('briefcase', TW.icoXs)} ${esc(ru ? 'Гид по профессиям' : 'Career Path Guide')}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Медицина, право, авиация, инженерия, финансы, наука, творчество и спорт — требования и быстрый подбор программы.' : 'Medicine, law, aviation, engineering, finance, research, arts & sports — prerequisites and quick degree matching.')}</div>
        </div>
        <button id="btn-open-career-guide" class="${btnClass()}" type="button">${icon('compass', TW.icoXs)} ${esc(ru ? 'Открыть гид' : 'Open Guide')}</button>
      </div>
    </div>`;
}

export function buildProgressRingSVG(pct: number | string | null | undefined, unlocked: unknown): string {
  const p = Math.max(0, Math.min(100, Number(pct || 0)));
  const r = 16;
  const c = 2 * Math.PI * r;
  const dash = ((p / 100) * c).toFixed(1);
  return `<svg class="${TW.achRingSvg}" viewBox="0 0 40 40" width="40" height="40" aria-hidden="true">
    <circle cx="20" cy="20" r="${r}" fill="none" stroke="var(--surface-3)" stroke-width="3.5" />
    <circle cx="20" cy="20" r="${r}" fill="none" stroke="${unlocked ? 'var(--positive)' : 'var(--accent)'}" stroke-width="3.5" stroke-dasharray="${dash} ${c.toFixed(1)}" stroke-linecap="round" transform="rotate(-90 20 20)" />
    <text x="20" y="23" text-anchor="middle" font-size="9.5" font-weight="700" fill="var(--text)">${Math.round(p)}%</text>
  </svg>`;
}

export async function confirmRetireAction(ru: boolean, onApply: PanelApplyFn): Promise<void> {
  if (!onApply) return;
  const ok = await confirmDialog({
    title: ru ? 'Выйти на пенсию?' : 'Retire from Workforce?',
    message: ru ? 'Вы завершите активную карьеру и перейдёте на пенсионное обеспечение.' : 'You will leave active employment and transition into retirement.',
    confirmLabel: ru ? 'Выйти на пенсию' : 'Retire',
    cancelLabel: ru ? 'Отмена' : 'Cancel',
    danger: true,
  });
  if (ok) void onApply('retire', {});
}
