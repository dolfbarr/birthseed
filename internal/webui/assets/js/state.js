/* Shared Desktop Companion client state and theme/copy definitions */

export const THEMES = ['obsidian', 'light', 'okabe-ito', 'high_contrast'];

export const UI_COPY = {
  en: {
    dossier: 'CHARACTER DOSSIER',
    cashflow: 'CASHFLOW & CAPITAL',
    trajectory: 'TRAJECTORY (SVG)',
    markets: 'MARKETS SNAPSHOT',
    vitals: 'VITAL DIAGNOSTICS',
    kinship: 'KINSHIP & LEGACY',
    branches: 'TIMELINE DAG',
    opps: 'OPPORTUNITIES',
    tabBook: 'Life Book',
    tabChron: 'Chronicle',
    tabMkts: 'Markets',
    tabWorld: 'World',
    tabLife: 'Life',
    tabCapital: 'Capital',
    tabPower: 'Power',
    tabPlanners: 'Planners',
    tabLegacy: 'Legacy',
    cfCash: 'Cash',
    cfIn: 'Income/mo',
    cfOut: 'Expenses/mo',
    cfNet: 'Net/mo',
    cfEq: 'Portfolio',
    cfDebt: 'Debt',
    noContacts: 'No close contacts recorded yet.',
    noOpps: 'No active opportunities right now.',
    noChapters: 'Advance time to generate the first chapter of your Literary Life Book.',
    hotkeys: '[Space] +1m · [B] Book/Log · [/] Actions · [T] DAG · [F5] Launch · [F2] Settings',
  },
  ru: {
    dossier: 'ДОСЬЕ ПЕРСОНАЖА',
    cashflow: 'КЭШФЛОУ И КАПИТАЛ',
    trajectory: 'ТРАЕКТОРИЯ (SVG)',
    markets: 'СВОДКА РЫНКОВ',
    vitals: 'ДИАГНОСТИКА ВИТАЛОВ',
    kinship: 'СЕМЬЯ И НАСЛЕДИЕ',
    branches: 'ВЕТКИ ВРЕМЕНИ',
    opps: 'ВОЗМОЖНОСТИ',
    tabBook: 'Книга жизни',
    tabChron: 'Хроника',
    tabMkts: 'Рынки',
    tabWorld: 'Мир',
    tabLife: 'Жизнь',
    tabCapital: 'Капитал',
    tabPower: 'Власть',
    tabPlanners: 'Планировщик',
    tabLegacy: 'Наследие',
    cfCash: 'Наличные',
    cfIn: 'Доход/мес',
    cfOut: 'Расход/мес',
    cfNet: 'Чистый/мес',
    cfEq: 'Портфель',
    cfDebt: 'Долг',
    noContacts: 'Близких контактов пока нет.',
    noOpps: 'Активных предложений сейчас нет.',
    noChapters: 'Продвиньте время, чтобы сформировать первую главу Книги Жизни.',
    hotkeys: '[Space] +1м · [B] Книга/Лог · [/] Действия · [T] Ветки · [F5] Старт · [F2] Настройки',
  },
};

export const state = {
  nextRpcId: 1,
  ws: null,
  wsReady: false,
  wsReconnectDelay: 1000,
  wsReconnectTimer: null,
  pending: new Map(),
  headSeq: 0,
  timelineId: 'main',
  lang: 'en',
  languages: ['en', 'ru'],
  displayCurrencies: ['local', 'usd', 'eur', 'gbp', 'rub', 'jpy', 'chf', 'cny'],
  localeCatalog: {},
  theme: 'obsidian',
  displayCurrency: 'local',
  units: 'metric',
  bundle: null,
  fullMarkets: null,
  worldCountries: null,
  book: null,
  memoirVoice: 'auto',
  memoirScope: 'actor',
  chapterIdx: 0,
  activeTab: 'book',
  lifeSub: 'career',
  capitalSub: 'fo',
  powerSub: 'secrets',
  plannerSub: 'visa',
  legacySub: 'hof',
  launchMode: 'custom_birth',
  launchRegion: 'whole_world',
  launchCityId: '',
  launchCountryIso3: '',
  launchScenarioId: '',
  launchCatalog: null,
  packsInfo: null,
  weeklySummary: null,
  domainViews: {},
  tradeMarket: null,
  tradeLiq: null,
  playing: false,
  playTimer: null,
  autopilotEnabled: false,
  autopilotPreset: 'balanced',
  deathShownTick: -1,
  commands: [],
  selectedCmd: '',
  chronicleBefore: 0,
  historyPts: [],
  advanceInFlight: false,
  refreshPromise: null,
  dirty: {
    book: true,
    markets: true,
    world: true,
    life: true,
    capital: true,
    power: true,
    planners: true,
    legacy: true,
  },
};

export const $ = (id) => document.getElementById(id);

export function showToast(msg, isErr = false) {
  const bar = $('toast-bar');
  if (!bar) return;
  bar.textContent = msg;
  bar.style.color = isErr ? 'var(--negative)' : 'var(--accent)';
  bar.classList.add('visible');
  clearTimeout(bar._timer);
  bar._timer = setTimeout(() => bar.classList.remove('visible'), 4000);
}

export function setTheme(theme) {
  const norm = THEMES.includes(theme) ? theme : 'obsidian';
  state.theme = norm;
  document.documentElement.setAttribute('data-theme', norm);
  const label = norm === 'obsidian' ? 'Obsidian'
    : norm === 'light' ? 'Light'
      : norm === 'high_contrast' ? 'High Contrast'
        : 'Okabe-Ito';
  const btn = $('btn-theme');
  if (btn) btn.textContent = label;
  const sel = $('set-theme');
  if (sel) sel.value = norm;
}

export function markTabsDirty() {
  state.dirty.book = true;
  state.dirty.markets = true;
  state.dirty.world = true;
  state.dirty.life = true;
  state.dirty.capital = true;
  state.dirty.power = true;
  state.dirty.planners = true;
  state.dirty.legacy = true;
}

export function recordTrajectoryPoint(tick, date, nwMinorBigInt, health, stress) {
  const nwMajor = Number(nwMinorBigInt) / 100.0;
  const prev = state.historyPts[state.historyPts.length - 1];
  if (prev && prev.tick === tick) {
    prev.nw = nwMajor;
    prev.hp = health;
    prev.st = stress;
    return;
  }
  state.historyPts.push({ tick, date, nw: nwMajor, hp: health, st: stress });
  if (state.historyPts.length > 60) {
    state.historyPts.shift();
  }
}
