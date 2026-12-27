/* Shared wire-exact Birthseed fixtures and safe DOM stage mount helper for Storybook stories */
import { state } from '../../../internal/webui/src/state.js';
import { TW, cx, btnClass, modalSizeClass } from '../../../internal/webui/src/ui_kit.js';
import type {
  ActiveProcessDTO,
  ChronicleEntryWireDTO,
  MarketRowDTO,
  MoneyDTO,
  OverviewDTO,
  PortfolioDTO,
  WorkstationBundle,
  WorldCountryRowDTO,
} from '../../../internal/webui/src/types/app.js';
import type {
  PanelRecord,
  PanelViewData,
  SocialContactDTO,
  TimelineMetaDTO,
} from '../../../internal/webui/src/types/panels.js';
import type {
  FamilyTreeData,
  FamilyTreeEdge,
  FamilyTreeNode,
  HUDOverviewInput,
  RendererMoneyLike,
  TimelineRow,
  VitalStatusInput,
  WorldMapCountry,
} from '../../../internal/webui/src/types/renderers.js';

export interface StoryMoney extends MoneyDTO, RendererMoneyLike {
  minor_units: string;
  resource: string;
  symbol: string;
  currency: string;
  formatted: string;
  display: {
    minor_units: string;
    resource: string;
    symbol: string;
    currency: string;
    formatted: string;
  };
}

export interface MountDOMStoryOptions {
  className?: string;
}

export interface DialogShellOptions {
  footId?: string;
  sizeClass?: string;
}

export interface StoryCountry extends WorldMapCountry, WorldCountryRowDTO {
  iso3: string;
  name: string;
  country_name: string;
  region: string;
  currency: string;
  cities_count: number;
  gdp_per_capita_usd: number;
  gdp_growth: number;
  inflation: number;
  stability: number;
  safety_score: number;
  healthcare_score: number;
  policy_rate: number;
  unemployment: number;
  income_tax: number;
  col_index: number;
  effective_tax_pct: number;
  visa_status: string;
  active: boolean;
  passports?: string[];
  visa_free_count?: number;
}

interface StoryTimeline extends TimelineMetaDTO, TimelineRow {
  id: string;
  name: string;
  parent_id?: string;
  seed: string;
  head_tick: number;
  character_name: string;
  city: string;
  country: string;
  year: number;
  month: number;
  net_worth_display: string;
  generation: number;
  save_kind: string;
  is_ironman: boolean;
}

type StoryChronicleEntry = ChronicleEntryWireDTO & PanelRecord;

interface StoryContact extends SocialContactDTO {
  typology_fog_tier?: number;
  typology_axes?: number[];
  typology_archetype_name?: string;
}

interface StoryFamilyTreeNode extends FamilyTreeNode, PanelRecord {}

export interface StoryFamilyTreeData extends FamilyTreeData, PanelViewData {
  meta: PanelRecord & {
    edges: FamilyTreeEdge[];
    dynasty_gen: number;
    dynasty_surname: string;
    living_count: number;
    deceased_count: number;
    heirloom_count: number;
    ancestors: PanelRecord[];
  };
  items: StoryFamilyTreeNode[];
}

export function storyLocale(globals: Record<string, unknown>): 'en' | 'ru' {
  return globals.locale === 'ru' ? 'ru' : 'en';
}

export function storyTheme(globals: Record<string, unknown>): string {
  return typeof globals.theme === 'string' && globals.theme ? globals.theme : 'obsidian';
}

export function money(major: number, symbol = '€', currency = 'EUR'): StoryMoney {
  const minor = Math.round(Number(major || 0) * 100);
  const abs = Math.abs(major).toLocaleString('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
  const sign = major < 0 ? '-' : '';
  const formatted = `${sign}${symbol}${abs}`;
  return {
    minor_units: String(minor),
    resource: currency,
    symbol,
    currency,
    formatted,
    display: {
      minor_units: String(minor),
      resource: currency,
      symbol,
      currency,
      formatted,
    },
  };
}

/**
 * Removes stale DOM nodes with matching IDs from previous Storybook renders,
 * mounts `html` inside a fresh container, appends temporarily if needed for `document.getElementById`,
 * runs `renderFn(root)`, and returns `root`.
 */
export function mountDOMStory(
  html: string,
  renderFn?: (root: HTMLDivElement) => void,
  { className = 'sb-stack' }: MountDOMStoryOptions = {},
): HTMLDivElement {
  const host = document.createElement('div');
  host.className = className;
  host.innerHTML = html;

  // Clear any previously mounted duplicate IDs in document.body so getElementById hits our new container
  host.querySelectorAll('[id]').forEach((el) => {
    const existing = document.getElementById(el.id);
    if (existing && !host.contains(existing)) {
      if (existing instanceof HTMLDialogElement && existing.open) {
        try { existing.close(); } catch { /* ignore */ }
      }
      existing.removeAttribute('id');
    }
  });

  // Attach temporarily so document.getElementById works synchronously inside renderFn
  const prevParent = document.body;
  if (prevParent) prevParent.appendChild(host);
  try {
    if (typeof renderFn === 'function') renderFn(host);
  } finally {
    if (host.parentNode === prevParent) {
      prevParent.removeChild(host);
    }
  }
  return host;
}

/** Ensures a clean modal `<dialog>` exists in `document.body` for interactive modal stories. */
export function ensureStoryDialogShell(
  id: string,
  titleId: string,
  bodyId: string,
  { footId = '', sizeClass = '' }: DialogShellOptions = {},
): HTMLDialogElement {
  const existing = document.getElementById(id);
  if (existing) existing.remove();
  const dlg = document.createElement('dialog');
  dlg.id = id;
  dlg.className = sizeClass === 'modal-narrow'
    ? modalSizeClass('narrow')
    : cx(TW.modalDialog, sizeClass);
  dlg.innerHTML = `
    <div class="${TW.modalFrame}">
      <div class="${TW.modalHead}">
        <strong id="${titleId}" class="${TW.modalTitleText}"></strong>
        <button class="${btnClass({ variant: 'icon' })}" data-close="${id}" type="button" aria-label="Close">
          <svg class="${TW.ico}" aria-hidden="true"><use href="icons.svg#i-x"></use></svg>
        </button>
      </div>
      <div id="${bodyId}" class="${cx(TW.modalBody, TW.formStack)}"></div>
      ${footId ? `<div id="${footId}" class="${cx(TW.modalFoot, TW.modalFooterInline)}"></div>` : ''}
    </div>`;
  dlg.querySelector(`[data-close="${id}"]`)?.addEventListener('click', () => {
    if (dlg.open) dlg.close();
  });
  document.body.appendChild(dlg);
  return dlg;
}

function createMockBundle(locale = 'en') {
  const ru = locale === 'ru';
  const overview: OverviewDTO & HUDOverviewInput & {
    full_name: string;
    city_name: string;
    country_name: string;
    career_title: string;
  } = {
    timeline_id: 'tl-main',
    actor_id: '301',
    alive: true,
    tick: 384,
    cadence: 'monthly',
    city_def_id: 'modern:city:manchester',
    currency: 'EUR',
    reserve_currency: 'EUR',
    happiness: 78,
    education: 92,
    reputation: 74,
    social_capital: 68,
    pending_interrupts: 0,
    opportunities: 1,
    full_name: ru ? 'Дэвид Ли' : 'David Li',
    custom_nickname: '',
    age_years: 32,
    date: '2058-08',
    city_name: ru ? 'Манчестер' : 'Manchester',
    country_name: ru ? 'Великобритания' : 'United Kingdom',
    country_iso3: 'GBR',
    career_title: ru ? 'Командир воздушного судна' : 'Airline Captain',
    life_stage: ru ? 'Взрослая жизнь' : 'Adulthood',
    gender_identity: ru ? 'Мужчина' : 'Man',
    romantic_orientation: ru ? 'Гетероромантичный' : 'Heteroromantic',
    seasonal_weather_label: ru ? 'Лето · 22°C' : 'Summer · 22°C',
    lifestyle_tier: 'comfortable',
    housing_mode: 'owned',
    focus: 'career',
    discovered_gift_labels: [ru ? 'Пространственное видение' : 'Spatial Vision'],
    childhood_dream_label: ru ? 'Инженерия' : 'Engineering',
    birth_registered: true,
    health: 92,
    stress: 28,
    bandwidth_used: 84,
    bandwidth_total: 103,
    in_prison: false,
    in_conscription: false,
    net_worth_reserve: money(142850, '€', 'EUR'),
    cash_local: money(40826.49, '€', 'EUR'),
    monthly_income: money(8484, '€', 'EUR'),
    monthly_expenses: money(6519, '€', 'EUR'),
    moodlets: [
      { id: 'm1', kind: 'career', label: ru ? 'Карьерный рост' : 'Career Momentum', valence: -1, months_left: 4 },
      { id: 'm2', kind: 'family', label: ru ? 'Семейный уют' : 'Family Warmth', valence: -1, months_left: 6 },
    ],
  };

  const portfolio: PortfolioDTO = {
    net_worth_reserve: money(142850, '€', 'EUR'),
    total_cash_reserve: money(40826.49, '€', 'EUR'),
    total_equity_value: money(52309.13, '€', 'EUR'),
    total_debt_reserve: money(16364.64, '€', 'EUR'),
    wealth_trajectory: [
      { tick: 360, label: '2056-08', value: 82000, health: 94, stress: 22 },
      { tick: 366, label: '2057-02', value: 96500, health: 93, stress: 25 },
      { tick: 372, label: '2057-08', value: 112400, health: 91, stress: 31 },
      { tick: 378, label: '2058-02', value: 127900, health: 92, stress: 29 },
      { tick: 384, label: '2058-08', value: 142850, health: 92, stress: 28 },
    ],
  };

  const vital_status: VitalStatusInput = {
    bio_age: 31.6,
    bio_age_delta: -0.4,
    chronic_burnout: false,
    stress_equilibrium: 29,
    recovery_floor: 19,
    resilience_score: 78,
    efficiency_mult: 1.0,
    strain_level: 14,
    work_life_ambient: 8,
    main_relief_per_month: -5.2,
    is_recovery_mode: false,
    bandwidth_cap_drivers: [
      { label: ru ? 'Базовый запас нагрузки' : 'Base Load Capacity', delta: 100 },
      { label: ru ? 'Сила воли (12/20)' : 'Willpower (12/20)', delta: 3 },
    ],
    bars: [
      {
        id: 'health',
        label: ru ? 'Здоровье' : 'Health',
        value: 92,
        max: 100,
        status: 'healthy',
        contributors: [
          { label: ru ? 'Регулярный сон и спорт' : 'Sleep & Fitness', delta: 0.6, direction: 'positive' },
        ],
      },
      {
        id: 'stress',
        label: ru ? 'Стресс' : 'Stress',
        value: 28,
        max: 100,
        status: 'healthy',
        contributors: [
          { label: ru ? 'Основная занятость' : 'Primary Career', delta: 18, direction: 'negative' },
          { label: ru ? 'Семейная поддержка' : 'Family Support', delta: -6, direction: 'positive' },
        ],
      },
      {
        id: 'load',
        label: ru ? 'Месячная нагрузка' : 'Monthly Load',
        value: 84,
        max: 103,
        status: 'healthy',
        contributors: [
          { label: ru ? 'Основная занятость' : 'Primary Job', delta: 46, direction: 'negative' },
          { label: ru ? 'Семья и быт' : 'Household & Family', delta: 24, direction: 'negative' },
          { label: ru ? 'Хобби (шахматы)' : 'Hobby (Chess)', delta: 14, direction: 'negative' },
        ],
      },
    ],
    health_modifiers: [{ label: ru ? 'Сбалансированное питание' : 'Balanced Diet', value_text: '+0.4 hp/mo', direction: 'positive' }],
    stress_monthly_drivers: [{ label: ru ? 'Ответственная роль' : 'Senior Role Pressure', value_text: '+18 eq', direction: 'negative' }],
    floor_drivers: [{ label: ru ? 'Городская среда' : 'Urban Baseline', value_text: '+19', direction: 'negative' }],
    efficiency_drivers: [{ label: ru ? 'Базовая продуктивность' : 'Baseline Efficiency', value_text: '+1.0x', direction: 'positive' }],
    coping_traits: [{ label: ru ? 'Стойкость' : 'Resilient Mindset', value_text: ru ? 'Активна' : 'Active' }],
    relief_habituation: [{ label: ru ? 'Отдых с семьёй' : 'Family Time', effectiveness_pct: 92 }],
    active_traumas: [],
    active_afterglows: [{ label: ru ? 'Повышение по службе' : 'Career Promotion', delta: '-4 stress' }],
    buffer_sources: [{ label: ru ? 'Финансовая подушка' : '24m Emergency Reserve', value_text: '-15% stress' }],
    remediations: [],
  };

  const contacts: StoryContact[] = [
    {
      entity_id: '201',
      full_name: ru ? 'Оливия Ли' : 'Olivia Li',
      relation: 'mother',
      relation_label: ru ? 'Мать' : 'Mother',
      age_years: 55,
      alive: true,
      affinity: 94,
      trust: 92,
      typology_fog_tier: 3,
      typology_axes: [42, -18, 65, 20],
      typology_archetype_name: ru ? 'Хранительница' : 'Steward',
    },
    {
      entity_id: '202',
      full_name: ru ? 'Ли Цзяжуй' : 'Li Jiarui',
      relation: 'father',
      relation_label: ru ? 'Отец' : 'Father',
      age_years: 57,
      alive: true,
      affinity: 88,
      trust: 86,
      typology_fog_tier: 2,
      typology_axes: [-20, 35, 48, 55],
    },
    {
      entity_id: '203',
      full_name: ru ? 'София Уэбб' : 'Sophia Webb',
      relation: 'spouse',
      relation_label: ru ? 'Супруга' : 'Spouse',
      age_years: 31,
      alive: true,
      affinity: 96,
      trust: 94,
      typology_fog_tier: 3,
      typology_axes: [55, 22, 72, 40],
      typology_archetype_name: ru ? 'Архитектор' : 'Architect',
    },
    {
      entity_id: '204',
      full_name: ru ? 'Амелия Ли' : 'Amelia Li',
      relation: 'sister',
      relation_label: ru ? 'Сестра' : 'Sister',
      age_years: 29,
      alive: true,
      affinity: 82,
      trust: 80,
    },
  ];

  const markets: MarketRowDTO[] = [
    { entity_id: '401', def_id: 'eq_acae', ticker: 'ACAE', sector_id: 'finance', asset_class: 'equity', currency: 'EUR', name: ru ? 'Эгида Интербанк' : 'Aegis Interbank', country_iso3: 'GBR', price: money(478.4, '€', 'EUR'), change_1m_pct: 2.48, dividend_yield: 0.024, volatility: 0.18, held_shares: '18' },
    { entity_id: '402', def_id: 'eq_agae', ticker: 'AGAE', sector_id: 'healthcare', asset_class: 'equity', currency: 'EUR', name: ru ? 'Эфир Геномикс' : 'Aether Genomics', country_iso3: 'USA', price: money(691.82, '€', 'EUR'), change_1m_pct: 6.71, dividend_yield: 0.008, volatility: 0.28, held_shares: '12' },
    { entity_id: '403', def_id: 'etf_bal60', ticker: 'BAL60', sector_id: 'etf', asset_class: 'etf', currency: 'EUR', name: ru ? 'Сбалансированный ETF 60/40' : 'Balanced Global ETF 60/40', country_iso3: 'USA', price: money(176.02, '€', 'EUR'), change_1m_pct: 0.4, dividend_yield: 0.021, volatility: 0.11, held_shares: '140' },
    { entity_id: '404', def_id: 'eq_arat', ticker: 'ARAT', sector_id: 'energy', asset_class: 'equity', currency: 'EUR', name: ru ? 'Атлас Логистик' : 'Atlas Logistics', country_iso3: 'DEU', price: money(576.22, '€', 'EUR'), change_1m_pct: -1.32, dividend_yield: 0.032, volatility: 0.21, held_shares: '0' },
  ];

  const timelines: StoryTimeline[] = [
    {
      id: 'tl-main',
      name: ru ? 'Основная линия — Дэвид Ли' : 'Main Line — David Li',
      character_name: ru ? 'Дэвид Ли' : 'David Li',
      city: ru ? 'Манчестер' : 'Manchester',
      country: ru ? 'Великобритания' : 'United Kingdom',
      year: 2058,
      month: 8,
      fork_tick: 0,
      fork_seq: 0,
      head_tick: 384,
      head_seq: 105,
      seed: '22318001',
      pack_sim_hash: 'a4f98e21c03d9b12',
      packs: ['core', 'modern-2026'],
      created_at: 1700000000,
      net_worth_display: '€142.8K',
      generation: 2,
      save_kind: 'auto',
      is_ironman: false,
    },
    {
      id: 'tl-fork-zurich',
      parent_id: 'tl-main',
      name: ru ? 'Ветка: Переезд в Цюрих' : 'Branch: Zurich Relocation',
      character_name: ru ? 'Дэвид Ли' : 'David Li',
      city: ru ? 'Цюрих' : 'Zurich',
      country: ru ? 'Швейцария' : 'Switzerland',
      year: 2059,
      month: 4,
      fork_tick: 384,
      fork_seq: 105,
      head_tick: 392,
      head_seq: 118,
      seed: '22318001',
      pack_sim_hash: 'a4f98e21c03d9b12',
      packs: ['core', 'modern-2026'],
      created_at: 1700003600,
      net_worth_display: '€188.4K',
      generation: 2,
      save_kind: 'fork',
      is_ironman: false,
    },
  ];

  const chronicle: StoryChronicleEntry[] = [
    {
      seq: 105,
      tick: 384,
      date: '2058-08',
      category: 'career',
      key: 'career.promotion.captain',
      domain: 'career',
      sentiment: 'positive',
      importance: 'milestone',
      text: ru ? 'Получил допуск командира воздушного судна на дальнемагистральные рейсы.' : 'Promoted to Long-Haul Airline Captain with +16% base salary.',
    },
    {
      seq: 104,
      tick: 383,
      date: '2058-07',
      category: 'finance',
      key: 'finance.mortgage.reprice',
      domain: 'finance',
      sentiment: 'warning',
      importance: 'notable',
      text: ru ? 'Ипотечная ставка скорректирована вслед за решением Банка Англии.' : 'Floating mortgage repriced following central bank rate decision.',
    },
    {
      seq: 103,
      tick: 382,
      date: '2058-06',
      category: 'social',
      key: 'social.trip.kyoto',
      domain: 'social',
      sentiment: 'positive',
      importance: 'notable',
      text: ru ? 'Семейная поездка в Киото укрепила отношения с Софией.' : 'Family trip to Kyoto deepened bond with Sophia.',
    },
    {
      seq: 102,
      tick: 381,
      date: '2058-05',
      category: 'health',
      key: 'health.checkup.clear',
      domain: 'health',
      sentiment: 'neutral',
      importance: 'routine',
      text: ru ? 'Ежегодный медосмотр пройден без замечаний.' : 'Annual aviation medical checkup cleared with zero findings.',
    },
  ];

  const opportunities = [
    {
      id: 'opp-1',
      kind: 'career',
      title: ru ? 'Международный контракт в Цюрихе' : 'International Flight Captain Offer (Zurich)',
      summary: ru ? 'Авиакомпания Helvetia предлагает переезд и релокационный пакет.' : 'Helvetia Air offers full relocation package and +32% compensation.',
      expires_in: 3,
      pinned: false,
    },
  ];

  const active_processes: ActiveProcessDTO[] = [
    {
      id: 'proc-edu-atpl',
      kind: 'education',
      domain: 'education',
      title: ru ? 'Лицензия ATPL (экзамен)' : 'ATPL Pilot License Certification',
      subtitle: ru ? 'Осталось 2 мес.' : '2 months remaining',
      months_total: 4,
      months_elapsed: 2,
      months_remaining: 2,
      eta_date: '2058-10',
      route_tab: 'life',
      cancellable: true,
      cancel_cmd: 'cancel_education',
    },
  ];

  const bundle = {
    overview,
    portfolio,
    vital_status,
    contacts,
    markets,
    timelines,
    chronicle,
    opportunities,
    interrupts: [] as Array<Record<string, unknown>>,
    active_processes,
    ui_visibility: {
      unlocked_panels: [
        'life.career', 'life.housing', 'money.cashflow', 'money.balance',
        'money.markets', 'money.businesses', 'money.items', 'money.fo',
        'world.remit', 'people.secrets', 'people.crime', 'people.civic',
        'people.legacy.estate', 'people.legacy.retirement',
      ],
      new_unlocks: ['money.fo'],
    },
  };

  return bundle;
}

export type MockBundle = ReturnType<typeof createMockBundle>;

export function hydrateMockState(locale = 'en'): MockBundle {
  const bundle = createMockBundle(locale);
  state.lang = locale;
  state.bundle = bundle as unknown as WorkstationBundle;
  state.timelineId = 'tl-main';
  state.historyPts = [
    { tick: 360, date: '2056-08', nw: 8200000, hp: 94, st: 22, income: 680000, expenses: 490000, passive: 0, debt: 0 },
    { tick: 366, date: '2057-02', nw: 9650000, hp: 93, st: 25, income: 710000, expenses: 510000, passive: 0, debt: 0 },
    { tick: 372, date: '2057-08', nw: 11240000, hp: 91, st: 31, income: 760000, expenses: 560000, passive: 0, debt: 0 },
    { tick: 378, date: '2058-02', nw: 12790000, hp: 92, st: 29, income: 810000, expenses: 610000, passive: 0, debt: 0 },
    { tick: 384, date: '2058-08', nw: 14285000, hp: 92, st: 28, income: 848400, expenses: 651900, passive: 0, debt: 0 },
  ];
  state.domainViews = state.domainViews || {};
  return bundle;
}

export function createMockCountries(locale = 'en'): StoryCountry[] {
  const ru = locale === 'ru';
  return [
    { iso3: 'GBR', name: ru ? 'Великобритания' : 'United Kingdom', country_name: ru ? 'Великобритания' : 'United Kingdom', region: 'Europe', currency: 'GBP', cities_count: 14, gdp_per_capita_usd: 51200, gdp_growth: 0.018, inflation: 0.026, stability: 84, safety_score: 84, healthcare_score: 82, policy_rate: 0.045, unemployment: 0.042, income_tax: 0.284, col_index: 1.18, effective_tax_pct: 28.4, visa_status: 'citizen', active: true, passports: ['GBR'], visa_free_count: 148 },
    { iso3: 'DEU', name: ru ? 'Германия' : 'Germany', country_name: ru ? 'Германия' : 'Germany', region: 'Europe', currency: 'EUR', cities_count: 18, gdp_per_capita_usd: 54800, gdp_growth: 0.009, inflation: 0.023, stability: 86, safety_score: 86, healthcare_score: 89, policy_rate: 0.0325, unemployment: 0.034, income_tax: 0.341, col_index: 1.09, effective_tax_pct: 34.1, visa_status: 'visa_free', active: false },
    { iso3: 'CHE', name: ru ? 'Швейцария' : 'Switzerland', country_name: ru ? 'Швейцария' : 'Switzerland', region: 'Europe', currency: 'CHF', cities_count: 6, gdp_per_capita_usd: 99500, gdp_growth: 0.019, inflation: 0.014, stability: 95, safety_score: 95, healthcare_score: 93, policy_rate: 0.015, unemployment: 0.023, income_tax: 0.215, col_index: 1.58, effective_tax_pct: 21.5, visa_status: 'work_visa', active: false },
    { iso3: 'USA', name: ru ? 'США' : 'United States', country_name: ru ? 'США' : 'United States', region: 'Americas', currency: 'USD', cities_count: 42, gdp_per_capita_usd: 82700, gdp_growth: 0.026, inflation: 0.029, stability: 79, safety_score: 79, healthcare_score: 74, policy_rate: 0.0475, unemployment: 0.041, income_tax: 0.268, col_index: 1.24, effective_tax_pct: 26.8, visa_status: 'visa_required', active: false },
    { iso3: 'JPN', name: ru ? 'Япония' : 'Japan', country_name: ru ? 'Япония' : 'Japan', region: 'Asia', currency: 'JPY', cities_count: 22, gdp_per_capita_usd: 35600, gdp_growth: 0.011, inflation: 0.021, stability: 92, safety_score: 92, healthcare_score: 94, policy_rate: 0.0075, unemployment: 0.025, income_tax: 0.29, col_index: 0.88, effective_tax_pct: 29.0, visa_status: 'visa_free', active: false },
    { iso3: 'SGP', name: ru ? 'Сингапур' : 'Singapore', country_name: ru ? 'Сингапур' : 'Singapore', region: 'Asia', currency: 'SGD', cities_count: 1, gdp_per_capita_usd: 88400, gdp_growth: 0.034, inflation: 0.02, stability: 96, safety_score: 96, healthcare_score: 95, policy_rate: 0.031, unemployment: 0.02, income_tax: 0.142, col_index: 1.42, effective_tax_pct: 14.2, visa_status: 'visa_free', active: false },
    { iso3: 'BRA', name: ru ? 'Бразилия' : 'Brazil', country_name: ru ? 'Бразилия' : 'Brazil', region: 'Americas', currency: 'BRL', cities_count: 25, gdp_per_capita_usd: 11300, gdp_growth: 0.029, inflation: 0.044, stability: 64, safety_score: 64, healthcare_score: 68, policy_rate: 0.105, unemployment: 0.068, income_tax: 0.22, col_index: 0.56, effective_tax_pct: 22.0, visa_status: 'visa_free', active: false },
    { iso3: 'NGA', name: ru ? 'Нигерия' : 'Nigeria', country_name: ru ? 'Нигерия' : 'Nigeria', region: 'Africa', currency: 'NGN', cities_count: 16, gdp_per_capita_usd: 2200, gdp_growth: 0.051, inflation: 0.182, stability: 44, safety_score: 44, healthcare_score: 41, policy_rate: 0.225, unemployment: 0.052, income_tax: 0.165, col_index: 0.34, effective_tax_pct: 16.5, visa_status: 'visa_required', active: false },
  ];
}

export function createMockFamilyTree(locale = 'en'): StoryFamilyTreeData {
  const ru = locale === 'ru';
  return {
    meta: {
      dynasty_gen: 2,
      dynasty_surname: ru ? 'Ли' : 'Li',
      living_count: 8,
      deceased_count: 1,
      heirloom_count: 2,
      edges: [
        { from_id: 101, to_id: 102, kind: 'spouse' },
        { from_id: 103, to_id: 104, kind: 'spouse' },
        { from_id: 201, to_id: 202, kind: 'spouse' },
        { from_id: 301, to_id: 302, kind: 'spouse' },
      ],
      ancestors: [
        { entity_id: 101, generation: 0, name: ru ? 'Ли Бовэнь' : 'Li Bowen', lifespan: '1967–2054 (87)', country: 'GBR', career: ru ? 'Инженер-механик' : 'Mechanical Engineer', final_nw: '€312,000' },
      ],
    },
    items: [
      { entity_id: 101, name: ru ? 'Ли Бовэнь' : 'Li Bowen', tier: -2, relation: 'grandparent', relation_text: ru ? 'Дедушка (по отцу)' : 'Paternal Grandfather', age_years: 87, alive: false, birth_year: 1967, death_year: 2054 },
      { entity_id: 102, name: ru ? 'Ли Мэйлин' : 'Li Meiling', tier: -2, relation: 'grandparent', relation_text: ru ? 'Бабушка (по отцу)' : 'Paternal Grandmother', age_years: 85, alive: true },
      { entity_id: 103, name: ru ? 'Артур Браун' : 'Arthur Brown', tier: -2, relation: 'grandparent', relation_text: ru ? 'Дедушка (по матери)' : 'Maternal Grandfather', age_years: 84, alive: true },
      { entity_id: 104, name: ru ? 'Лиза Браун' : 'Lisa Brown', tier: -2, relation: 'grandparent', relation_text: ru ? 'Бабушка (по матери)' : 'Maternal Grandmother', age_years: 82, alive: true },
      { entity_id: 202, name: ru ? 'Ли Цзяжуй' : 'Li Jiarui', tier: -1, relation: 'father', relation_text: ru ? 'Отец' : 'Father', age_years: 57, alive: true, parent_ids: [101, 102], occupation: ru ? 'Архитектор' : 'Architect' },
      { entity_id: 201, name: ru ? 'Оливия Ли' : 'Olivia Li', tier: -1, relation: 'mother', relation_text: ru ? 'Мать' : 'Mother', age_years: 55, alive: true, parent_ids: [103, 104], occupation: ru ? 'Терапевт' : 'Physician' },
      { entity_id: 205, name: ru ? 'Майя Браун' : 'Maya Brown', tier: -1, relation: 'aunt_uncle', relation_text: ru ? 'Тётя (по матери)' : 'Maternal Aunt', age_years: 51, alive: true, parent_ids: [103, 104] },
      { entity_id: 301, name: ru ? 'Дэвид Ли' : 'David Li', tier: 0, relation: 'self', relation_text: ru ? 'Вы' : 'You', age_years: 32, alive: true, is_active: true, parent_ids: [201, 202], occupation: ru ? 'Командир ВС' : 'Airline Captain' },
      { entity_id: 302, name: ru ? 'София Уэбб' : 'Sophia Webb', tier: 0, relation: 'spouse', relation_text: ru ? 'Супруга' : 'Spouse', age_years: 31, alive: true, occupation: ru ? 'Биоинформатик' : 'Bioinformatician' },
      { entity_id: 303, name: ru ? 'Амелия Ли' : 'Amelia Li', tier: 0, relation: 'sibling', relation_text: ru ? 'Сестра' : 'Sister', age_years: 29, alive: true, parent_ids: [201, 202] },
      { entity_id: 401, name: ru ? 'Лео Ли' : 'Leo Li', tier: 1, relation: 'child', relation_text: ru ? 'Сын' : 'Son', age_years: 4, alive: true, parent_ids: [301, 302] },
    ],
  };
}
