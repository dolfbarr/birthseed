/* Center Workspace Shared Constants, Formatters & Helpers */

import { state } from '../state.js';
import { esc } from '../format.js';
import { icon, humanizeEnum, localizeCountryISO } from '../i18n_ui.js';
import { TW, btnClass, cx } from '../tw_classes.js';
import type { AvailabilityEntryObject } from '../types/app.js';
import type {
  CanonicalLanguageOption,
  CanonicalSideHustle,
  CareerTrackLabel,
  PanelRecord,
} from '../types/panels.js';

export function buildAvailabilityMap(): Map<string, AvailabilityEntryObject> {
  const map = new Map<string, AvailabilityEntryObject>();
  const hub = state && (state.actionsHubData || state.actionsHub);
  if (hub && Array.isArray(hub.items)) {
    for (const raw of hub.items) {
      const it = raw as AvailabilityEntryObject | null | undefined;
      if (it && it.cmd_type) map.set(it.cmd_type, it);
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
    bw_cost: 12,
  },
  {
    id: 'academic_tutoring',
    en: 'Academic Tutoring',
    ru: 'Репетиторство',
    descEn: 'Steady hourly tutoring income backed by your education and earned degrees.',
    descRu: 'Стабильный почасовой доход на базе образования и дипломов.',
    bw_cost: 14,
  },
  {
    id: 'freelance_consulting',
    en: 'Freelance Consulting',
    ru: 'Фриланс и консалтинг',
    descEn: 'Flexible client project income with strong skill scaling and mental load.',
    descRu: 'Гибкий доход от проектов клиентов с ростом навыков и нагрузкой.',
    bw_cost: 16,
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
    bw_cost: 15,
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
    bw_cost: 18,
  },
];

export function localizePropertyClass(raw: unknown, ru: boolean): string {
  const k = String(raw || '').trim().toLowerCase();
  const map: Record<string, string> = {
    residential: ru ? 'Жилая' : 'Residential',
    office: ru ? 'Офис' : 'Office',
    retail: ru ? 'Торговая' : 'Retail',
    warehouse: ru ? 'Склад' : 'Warehouse',
    multifamily: ru ? 'Многоквартирная' : 'Multifamily',
    land: ru ? 'Земля' : 'Land',
    agricultural: ru ? 'Земля' : 'Land',
    commercial: ru ? 'Коммерческая' : 'Commercial',
    industrial: ru ? 'Промышленная' : 'Industrial',
  };
  return map[k] || (ru ? 'Недвижимость' : 'Property');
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
