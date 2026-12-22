/* Shared Desktop Companion client state, 6-theme WCAG registry & floating toast stack (v2.7.0) */

export const THEMES = [
  'auto',
  'obsidian',
  'light',
  'okabe-ito',
  'okabe-ito-light',
  'high_contrast',
  'high_contrast_light',
];

export const THEME_LABELS = {
  auto: 'Auto (System)',
  obsidian: 'Obsidian',
  light: 'Light',
  'okabe-ito': 'Okabe-Ito Dark',
  'okabe-ito-light': 'Okabe-Ito Light',
  high_contrast: 'High Contrast Dark',
  high_contrast_light: 'High Contrast Light',
};

export const UI_COPY = {
  en: {
    dossier: 'Character',
    cashflow: 'Money Snapshot',
    trajectory: 'Recent Trend',
    markets: 'Markets Snapshot',
    vitals: 'Health & Stress Causes',
    kinship: 'Close Relationships',
    branches: 'Timeline Branches',
    opps: 'Active Opportunities',
    cfCash: 'Liquid Cash',
    cfIn: 'Income / mo',
    cfOut: 'Expenses / mo',
    cfNet: 'Net / mo',
    cfEq: 'Portfolio',
    cfDebt: 'Total Debt',
    noContacts: 'No close contacts recorded yet.',
    noOpps: 'No active opportunities right now.',
    noChapters: 'Advance time to begin the first chapter of your Literary Life Book.',
    hotkeys: 'Space: +1m · /: Actions · F5: New Life & Packs · B: Book/Log · F2: Settings',
  },
  ru: {
    dossier: 'Персонаж',
    cashflow: 'Финансы в месяц',
    trajectory: 'Тренд за период',
    markets: 'Сводка рынков',
    vitals: 'Состояние и причины',
    kinship: 'Близкие связи',
    branches: 'Ветки времени',
    opps: 'Возможности',
    cfCash: 'Наличные',
    cfIn: 'Доход / мес.',
    cfOut: 'Расход / мес.',
    cfNet: 'Остаток / мес.',
    cfEq: 'Инвестиции',
    cfDebt: 'Общий долг',
    noContacts: 'Близких контактов пока нет.',
    noOpps: 'Активных возможностей сейчас нет.',
    noChapters: 'Продвиньте время, чтобы начать первую главу Книги жизни.',
    hotkeys: 'Пробел: +1м · /: Действия · F5: Новая жизнь · B: Книга/Хроника · F2: Настройки',
  },
};

export const state = {
  ws: null,
  wsReady: false,
  wsReconnectDelay: 1000,
  wsReconnectTimer: null,
  nextRpcId: 1,
  pending: new Map(),
  headSeq: 0,
  timelineId: 'main',
  lang: 'en',
  languages: ['en', 'ru'],
  displayCurrencies: ['local', 'usd', 'eur', 'gbp', 'rub', 'jpy', 'chf', 'cny'],
  localeCatalog: {},
  theme: 'auto',
  displayCurrency: 'local',
  displayPriceBasis: 'nominal',
  units: 'metric',
  contentFilter: 'standard',
  leaveOutFrightening: false,
  pauseAndReflect: false,
  hideDecisionCardsAuto: false,
  playSpeed: 1,
  breakReminderMinutes: 0,
  fontScale: 100,
  tutorialCompleted: false,
  tutorialHintsEnabled: true,
  audioEnabled: false,
  masterVolume: 80,
  musicVolume: 55,
  sfxVolume: 65,
  chronSearch: '',
  chronMilestonesOnly: false,
  hofCompareA: '',
  hofCompareB: '',
  bundle: null,
  fullMarkets: null,
  worldCountries: null,
  book: null,
  memoirVoice: 'auto',
  memoirScope: 'actor',
  chapterIdx: 0,
  // 5-group next-gen IA + subviews
  activeTab: 'story',
  storySub: 'book',
  lifeSub: 'profile',
  moneySub: 'cashflow',
  worldSub: 'map',
  peopleSub: 'kinship',
  plannerSub: 'visa',
  legacySub: 'estate',
  mapOverlay: 'gdp',
  mapSelectedIso: '',
  trajRange: 60,
  chronFilter: 'all',
  // Launch & Packs
  launchMode: 'custom_birth',
  launchRegion: 'whole_world',
  launchCityId: '',
  launchCountryIso3: '',
  launchScenarioId: '',
  launchCatalog: null,
  studioNamePool: null,
  studioPresets: [],
  studioRollSeq: 1,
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
    money: true,
    people: true,
  },
};

export const $ = (id) => document.getElementById(id);

export function showToast(msg, isError = false, kind = '') {
  const stack = $('toast-bar');
  if (!stack) return;
  const chip = document.createElement('div');
  chip.className = `toast-chip ${isError ? 'toast-err' : kind === 'milestone' ? 'toast-milestone' : 'toast-ok'}`;
  chip.setAttribute('role', isError ? 'alert' : 'status');
  const txt = document.createElement('span');
  txt.textContent = String(msg || '');
  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'toast-close';
  closeBtn.setAttribute('aria-label', 'Dismiss notification');
  closeBtn.textContent = '×';
  closeBtn.addEventListener('click', () => chip.remove());
  chip.appendChild(txt);
  chip.appendChild(closeBtn);
  stack.appendChild(chip);
  while (stack.children.length > 4) {
    stack.firstElementChild.remove();
  }
  if (!isError) {
    setTimeout(() => { if (chip.isConnected) chip.remove(); }, kind === 'milestone' ? 5400 : 4200);
  }
}

export function applyFontScale(pct) {
  const valid = [90, 100, 115, 130].includes(Number(pct)) ? Number(pct) : 100;
  state.fontScale = valid;
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.style.fontSize = valid === 100 ? '' : `${valid}%`;
  }
}

export function resolveEffectiveTheme(pref) {
  if (pref && pref !== 'auto' && THEMES.includes(pref)) return pref;
  const prefersLight = typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches;
  return prefersLight ? 'light' : 'obsidian';
}

export function setTheme(theme) {
  const norm = THEMES.includes(theme) ? theme : 'auto';
  state.theme = norm;
  const eff = resolveEffectiveTheme(norm);
  document.documentElement.dataset.theme = eff;
  try {
    if (norm === 'auto') localStorage.removeItem('birthseed_webui_theme');
    else localStorage.setItem('birthseed_webui_theme', norm);
  } catch { /* ignore storage restrictions */ }
  const label = norm === 'auto' ? `Auto (${THEME_LABELS[eff] || eff})` : (THEME_LABELS[norm] || norm);
  const btn = $('btn-theme-lbl');
  if (btn) btn.textContent = label;
  const sel = $('set-theme');
  if (sel) sel.value = norm;
}

export function markTabsDirty() {
  state.dirty.book = true;
  state.dirty.markets = true;
  state.dirty.world = true;
  state.dirty.life = true;
  state.dirty.money = true;
  state.dirty.people = true;
}

export function recordTrajectoryPoint(tick, date, nwMinorBigInt, health, stress, extra = {}) {
  const nwNum = Number(nwMinorBigInt);
  const existing = state.historyPts.findIndex((p) => p.tick === tick);
  const prev = existing >= 0 ? state.historyPts[existing] : {};
  const pt = {
    tick,
    date,
    nw: Number.isFinite(nwNum) ? nwNum : 0,
    hp: Number(health || 0),
    st: Number(stress || 0),
    income: extra.income !== undefined ? Number(extra.income) : (prev.income || 0),
    expenses: extra.expenses !== undefined ? Number(extra.expenses) : (prev.expenses || 0),
    passive: extra.passive !== undefined ? Number(extra.passive) : (prev.passive || 0),
    debt: extra.debt !== undefined ? Number(extra.debt) : (prev.debt || 0),
  };
  if (existing >= 0) state.historyPts[existing] = pt;
  else state.historyPts.push(pt);
  if (state.historyPts.length > 240) state.historyPts = state.historyPts.slice(-240);
}
