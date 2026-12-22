/* Shared Desktop Companion client state, 6-theme WCAG registry & floating toast stack */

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
  en: {
    auto: 'Auto · System',
    obsidian: 'Obsidian Dark',
    light: 'Editorial Light',
    'okabe-ito': 'Okabe-Ito Dark',
    'okabe-ito-light': 'Okabe-Ito Light',
    high_contrast: 'High Contrast Dark',
    high_contrast_light: 'High Contrast Light',
  },
  ru: {
    auto: 'Авто · Система',
    obsidian: 'Обсидиан · тёмная',
    light: 'Редакционная · светлая',
    'okabe-ito': 'Okabe-Ito · тёмная',
    'okabe-ito-light': 'Okabe-Ito · светлая',
    high_contrast: 'Высокий контраст · тёмная',
    high_contrast_light: 'Высокий контраст · светлая',
  },
};

export const UI_COPY = {
  en: {
    dossier: 'Character',
    cashflow: 'Money Snapshot',
    trajectory: '24-Month Trend',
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
  },
  ru: {
    dossier: 'Персонаж',
    cashflow: 'Финансы в месяц',
    trajectory: 'Динамика за 24 мес.',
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
  },
};

function loadLocalBookmarks() {
  const set = new Set();
  try {
    const raw = typeof localStorage !== 'undefined' ? localStorage.getItem('birthseed_bookmarks') : '';
    if (raw) {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) parsed.forEach((n) => set.add(Number(n)));
    }
  } catch { /* ignore */ }
  return set;
}

export function persistLocalBookmarks(set) {
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('birthseed_bookmarks', JSON.stringify(Array.from(set)));
    }
  } catch { /* ignore */ }
}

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
  tutorialHintsEnabled: false,
  audioEnabled: false,
  masterVolume: 80,
  musicVolume: 55,
  sfxVolume: 65,
  settingsTab: 'appearance',
  chronSearch: '',
  chronMilestonesOnly: false,
  chronLoadingMore: false,
  chronExhausted: false,
  bookmarkedSeqs: loadLocalBookmarks(),
  hofCompareA: '',
  hofCompareB: '',
  bundle: null,
  fullMarkets: null,
  worldCountries: null,
  book: null,
  memoirVoice: 'auto',
  memoirScope: 'actor',
  chapterIdx: 0,
  activeTab: 'story',
  storySub: 'book',
  lifeSub: 'profile',
  moneySub: 'cashflow',
  worldSub: 'map',
  peopleSub: 'social',
  socialFilter: 'all',
  plannerSub: 'visa',
  legacySub: 'estate',
  mapOverlay: 'gdp',
  mapSelectedIso: '',
  trajRange: 60,
  chronFilter: 'all',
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
  resumePlayAfterInterrupt: false,
  minimizedInterruptId: '',
  playTimer: null,
  eduDraft: { degreeTier: '', majorId: '', specId: '', uniTier: '', seatTrack: '', paymentMode: 'cash', studyMode: 'full_time', targetISO3: '' },
  propQuoteDraft: { cityId: '', cityDefId: '', propClass: 'residential', propTier: 'apartment_1br', rateType: 'fixed', termMonths: 360, useMode: 'primary', jointSpouse: false, distressed: false },
  propQuoteData: null,
  autopilotEnabled: false,
  autopilotPreset: 'balanced',
  autopilotMilestones: {
    marriage_or_proposal: true,
    child_birth_or_adoption: true,
    university_graduation: true,
    layoff_or_termination: true,
    arrest_indictment_audit: true,
    international_relocation: true,
    chronic_illness_or_crisis: true,
    death_or_heir_selection: true,
  },
  autopilotPaused: false,
  autopilotPausedByInterrupt: false,
  defaultCadence: '1m',
  storytellerPreset: 'balanced',
  pronounPolicy: 'current',
  marketsSectorFilter: 'all',
  marketsSortBy: 'ticker',
  globalCityQuery: '',
  globalCityResults: [],
  autoInvestMode: 'off',
  autoInvestBasis: 'net_income',
  autoInvestPct: 15,
  autoInvestReserveMonths: 6,
  deathShownTick: -1,
  commands: [],
  actionsHubData: null,
  actionsHubCategory: 'all',
  actionsHubShowLocked: false,
  selectedCmd: '',
  selectedHubItem: null,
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
  // Top-Layer Modal Toast Host: when any native <dialog> is open, mount the toast INSIDE the open dialog
  // so it renders strictly ABOVE the blurred modal backdrop instead of trapped behind it!
  const openDialogs = typeof document !== 'undefined' ? Array.from(document.querySelectorAll('dialog[open]')) : [];
  const topDialog = openDialogs.length ? openDialogs[openDialogs.length - 1] : null;
  let stack = $('toast-bar');
  if (topDialog) {
    let host = topDialog.querySelector('.modal-toast-host');
    if (!host) {
      host = document.createElement('div');
      host.className = 'modal-toast-host toast-stack';
      host.setAttribute('aria-live', 'polite');
      topDialog.appendChild(host);
    }
    stack = host;
  }
  if (!stack) return;
  const chip = document.createElement('div');
  chip.className = `toast-chip ${isError ? 'toast-err' : kind === 'milestone' ? 'toast-milestone' : 'toast-ok'}`;
  chip.setAttribute('role', isError ? 'alert' : 'status');
  const txt = document.createElement('span');
  txt.textContent = String(msg || '');
  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'toast-close';
  closeBtn.setAttribute('aria-label', state.lang === 'ru' ? 'Закрыть уведомление' : 'Dismiss notification');
  closeBtn.innerHTML = '<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-x"></use></svg>';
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
    const basePx = (13 * valid) / 100;
    document.documentElement.style.fontSize = `${basePx}px`;
    document.documentElement.style.setProperty('--font-scale', String(valid / 100));
  }
}

export function resolveEffectiveTheme(pref = state.theme) {
  if (pref && pref !== 'auto' && THEMES.includes(pref)) return pref;
  const prefersLight = typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches;
  return prefersLight ? 'light' : 'obsidian';
}

export function isLightTheme(pref = state.theme) {
  const eff = resolveEffectiveTheme(pref);
  return eff === 'light' || eff === 'okabe-ito-light' || eff === 'high_contrast_light';
}

export function getThemeLabel(id, lang = state.lang) {
  const dict = THEME_LABELS[lang] || THEME_LABELS.en;
  return dict[id] || THEME_LABELS.en[id] || id;
}

export function setTheme(theme) {
  const norm = THEMES.includes(theme) ? theme : 'auto';
  state.theme = norm;
  const eff = resolveEffectiveTheme(norm);
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.dataset.theme = eff;
  }
  try {
    if (norm === 'auto') localStorage.removeItem('birthseed_webui_theme');
    else localStorage.setItem('birthseed_webui_theme', norm);
  } catch { /* ignore storage restrictions */ }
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
