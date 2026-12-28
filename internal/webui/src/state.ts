/* Shared Desktop Companion client state, 6-theme WCAG registry & floating toast stack */

import { TW, toastChipClass, cx } from './tw_classes.js';
import type {
  ActiveProcessDTO,
  EffectiveThemeId,
  IncomingHistoryPoint,
  NotificationEntry,
  PendingRPCEntry,
  PushNotificationOptions,
  ThemeId,
  TrajectoryExtraFields,
  TrajectoryHistoryPoint,
  WebUIState,
} from './types/app.js';

export const THEMES: readonly ThemeId[] = [
  'auto',
  'light',
  'obsidian',
  'warm-sepia',
  'midnight-slate',
  'okabe-ito',
  'okabe-ito-light',
  'high_contrast',
  'high_contrast_light',
];

function isThemeId(value: string | null | undefined): value is ThemeId {
  return typeof value === 'string' && (THEMES as readonly string[]).includes(value);
}

/** @testExport */
export const THEME_LABELS: Record<string, Record<ThemeId, string>> = {
  en: {
    auto: 'Auto · System',
    light: 'Editorial Paper Light',
    obsidian: 'Obsidian Dark',
    'warm-sepia': 'Warm Sepia',
    'midnight-slate': 'Midnight Slate',
    'okabe-ito': 'Okabe-Ito Dark',
    'okabe-ito-light': 'Okabe-Ito Light',
    high_contrast: 'High Contrast Dark',
    high_contrast_light: 'High Contrast Light',
  },
  ru: {
    auto: 'Авто · Система',
    light: 'Редакционная бумага · светлая',
    obsidian: 'Обсидиан · тёмная',
    'warm-sepia': 'Тёплая сепия · светлая',
    'midnight-slate': 'Полуночный сланец · тёмная',
    'okabe-ito': 'Okabe-Ito · тёмная',
    'okabe-ito-light': 'Okabe-Ito · светлая',
    high_contrast: 'Высокий контраст · тёмная',
    high_contrast_light: 'Высокий контраст · светлая',
  },
};

export interface UICopyDict {
  dossier: string;
  cashflow: string;
  trajectory: string;
  markets: string;
  vitals: string;
  branches: string;
  opps: string;
  cfCash: string;
  cfIn: string;
  cfOut: string;
  cfNet: string;
  cfEq: string;
  cfDebt: string;
  noContacts: string;
  noChapters: string;
}

export const UI_COPY: Record<string, UICopyDict> = {
  en: {
    dossier: 'Character',
    cashflow: 'Finances',
    trajectory: '24-Month Trend',
    markets: 'Markets Snapshot',
    vitals: 'Health & Stress Causes',
    branches: 'Timeline Branches',
    opps: 'Active Opportunities',
    cfCash: 'Liquid Cash',
    cfIn: 'Income / mo',
    cfOut: 'Expenses / mo',
    cfNet: 'Net / mo',
    cfEq: 'Portfolio',
    cfDebt: 'Total Debt',
    noContacts: 'No close contacts recorded yet.',
    noChapters: 'Advance time to begin the first chapter of your Literary Life Book.',
  },
  ru: {
    dossier: 'Персонаж',
    cashflow: 'Финансы',
    trajectory: 'Динамика за 24 мес.',
    markets: 'Сводка рынков',
    vitals: 'Состояние и причины',
    branches: 'Ветки времени',
    opps: 'Возможности',
    cfCash: 'Наличные',
    cfIn: 'Доход / мес.',
    cfOut: 'Расход / мес.',
    cfNet: 'Остаток / мес.',
    cfEq: 'Инвестиции',
    cfDebt: 'Общий долг',
    noContacts: 'Близких контактов пока нет.',
    noChapters: 'Продвиньте время, чтобы начать первую главу Книги жизни.',
  },
};

function loadLocalBookmarks(): Set<number> {
  const set = new Set<number>();
  try {
    const raw = typeof localStorage !== 'undefined' ? localStorage.getItem('birthseed_bookmarks') : '';
    if (raw) {
      const parsed: unknown = JSON.parse(raw);
      if (Array.isArray(parsed)) parsed.forEach((n) => set.add(Number(n)));
    }
  } catch { /* ignore */ }
  return set;
}

export function persistLocalBookmarks(set: Iterable<number>): void {
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('birthseed_bookmarks', JSON.stringify(Array.from(set)));
    }
  } catch { /* ignore */ }
}

export const state: WebUIState = {
  ws: null,
  wsReady: false,
  wsReconnectDelay: 1000,
  wsReconnectTimer: null,
  nextRpcId: 1,
  pending: new Map<number, PendingRPCEntry>(),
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
  atlasView: 'map',
  atlasSearch: '',
  trajRange: 60,
  trajHorizon: '5y',
  cashflowHorizon: 'month',
  taxDrawerOpen: false,
  marketsMode: 'pro',
  credTab: 'eligible',
  careerGuideTab: 'regulated',
  acqFilter: 'all',
  achFilter: 'all',
  politicsCareerOpen: false,
  socialSort: 'closeness',
  socialSearch: '',
  familyTreeTab: 'tree',
  familyTreeZoom: 1,
  mapViewBox: null,
  activeDossierId: 0,
  activeDossierData: null,
  activeCreditModal: null,
  activeWeddingTargetId: 0,
  activeDisputeTargetId: 0,
  chronFilter: 'all',
  launchMode: 'random_birth',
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
  boundaryRunning: false,
  resumePlayAfterInterrupt: false,
  minimizedInterruptId: '',
  playTimer: null,
  saveLoadSearch: '',
  saveLoadFilter: 'all',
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
  actionsHubSeq: -1,
  actionsHubLang: '',
  actionsHubCategory: 'all',
  actionsHubShowLocked: false,
  selectedCmd: '',
  selectedHubItem: null,
  selectedBusinessId: 0,
  bizCockpitTab: 'overview',
  chronicleBefore: 0,
  historyPts: [],
  advanceInFlight: false,
  refreshPromise: null,
  notifications: [],
  unreadNotifications: 0,
  notifFilter: 'all',
  seenOppIds: new Set<string>(),
  mainMenuOpen: false,
  mainMenuDismissed: false,
  vitalsTab: 'overview',
  prevProcessMap: new Map<string, ActiveProcessDTO>(),
  prevUnlockedSet: new Set<string>(),
  seenPanelsInFlight: new Set<string>(),
  dirty: {
    book: true,
    markets: true,
    world: true,
    life: true,
    money: true,
    people: true,
  },
};

export const $ = (id: string): HTMLElement | null => document.getElementById(id);

let _notifSeq = 1;

export function updateNotificationBadge(): void {
  if (typeof document === 'undefined') return;
  const badge = $('notif-unread-badge');
  if (!badge) return;
  const activeOpps = (state.bundle && Array.isArray(state.bundle.opportunities))
    ? state.bundle.opportunities.length
    : 0;
  const hasMinDecision = Boolean(
    state.minimizedInterruptId
    && state.bundle
    && Array.isArray(state.bundle.interrupts)
    && state.bundle.interrupts.length > 0,
  ) ? 1 : 0;
  const n = Math.max(0, Number(state.unreadNotifications || 0)) + activeOpps + hasMinDecision;
  badge.textContent = n > 99 ? '99+' : String(n);
  badge.classList.toggle('hidden', n === 0);
}

export function pushNotification(
  arg: string | PushNotificationOptions = {},
  legacySeverity = '',
  legacyCategory = '',
): void {
  const opts: PushNotificationOptions = (typeof arg === 'string')
    ? { message: arg, severity: legacySeverity || 'info', category: legacyCategory || 'milestone' }
    : (arg || {});
  const {
    message = '',
    text = '',
    severity = 'info',
    category = 'milestone',
    date = '',
    simDate = '',
    tick = 0,
    toast = false,
  } = opts;
  const txt = String(message || text || '').trim();
  if (!txt) return;
  const ov = state.bundle?.overview;
  const resolvedDate = date || simDate || String(ov?.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  const entry: NotificationEntry = {
    id: `n-${_notifSeq++}`,
    tick: tick || Number(ov?.tick || 0),
    date: resolvedDate,
    simDate: resolvedDate,
    category: category || (severity === 'error' ? 'warning' : 'milestone'),
    severity: severity || 'info',
    message: txt,
    text: txt,
    read: false,
  };
  if (!Array.isArray(state.notifications)) state.notifications = [];
  state.notifications.unshift(entry);
  if (state.notifications.length > 120) state.notifications.length = 120;
  state.unreadNotifications = (state.unreadNotifications || 0) + 1;
  updateNotificationBadge();
  if (toast) {
    showToast(txt, severity === 'error', severity === 'milestone' || category === 'milestone' || category === 'unlock' ? 'milestone' : '');
  }
}

export function markAllNotificationsRead(): void {
  if (Array.isArray(state.notifications)) {
    state.notifications.forEach((n) => { n.read = true; });
  }
  state.unreadNotifications = 0;
  updateNotificationBadge();
}

/** @testExport */
export function clearToasts(): void {
  if (typeof document === 'undefined') return;
  const bar = $('toast-bar');
  if (bar) bar.innerHTML = '';
  document.querySelectorAll('.modal-toast-host').forEach((host) => {
    host.innerHTML = '';
  });
}

export function showToast(msg: unknown, isError = false, kind = ''): void {
  // UP-67: Never flash background non-error toast while #dlg-interrupt is open.
  const intrDlg = typeof document !== 'undefined'
    ? (document.getElementById('dlg-interrupt') as HTMLDialogElement | null)
    : null;
  if (!isError && intrDlg && intrDlg.open) return;

  // Top-Layer Modal Toast Host: when any native <dialog> is open, mount the toast INSIDE the open dialog
  // so it renders strictly ABOVE the blurred modal backdrop instead of trapped behind it!
  const openDialogs = typeof document !== 'undefined'
    ? Array.from(document.querySelectorAll('dialog[open]'))
    : [];
  const topDialog = openDialogs.length ? openDialogs[openDialogs.length - 1] : null;
  let stack: Element | null = $('toast-bar');
  if (topDialog) {
    let host = topDialog.querySelector('.modal-toast-host');
    if (!host) {
      host = document.createElement('div');
      host.className = cx(TW.modalToastHost, 'toast-stack');
      host.setAttribute('aria-live', 'polite');
      topDialog.appendChild(host);
    }
    stack = host;
  }
  if (!stack) return;
  const textVal = String(msg || '');
  if (isError && typeof stack.querySelectorAll === 'function') {
    const existingErrs = Array.from(stack.querySelectorAll('.toast-err'));
    if (existingErrs.some((el) => {
      const sp = el.querySelector && el.querySelector('span');
      return (sp ? sp.textContent : el.textContent) === textVal;
    })) {
      return;
    }
  }
  const chip = document.createElement('div');
  chip.className = toastChipClass(
    isError ? 'error' : kind === 'milestone' ? 'milestone' : 'info',
    !isError && kind !== 'milestone' ? 'toast-ok' : undefined,
  );
  chip.setAttribute('role', isError ? 'alert' : 'status');
  const txt = document.createElement('span');
  txt.textContent = textVal;
  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = TW.toastClose;
  closeBtn.setAttribute('aria-label', state.lang === 'ru' ? 'Закрыть уведомление' : 'Dismiss notification');
  closeBtn.innerHTML = `<svg class="${TW.icoXs}" aria-hidden="true"><use href="icons.svg#i-x"></use></svg>`;
  closeBtn.addEventListener('click', () => chip.remove());
  chip.appendChild(txt);
  chip.appendChild(closeBtn);
  stack.appendChild(chip);
  while (stack.children.length > 4) {
    stack.firstElementChild?.remove();
  }
  if (!isError) {
    setTimeout(() => { if (chip.isConnected) chip.remove(); }, kind === 'milestone' ? 5400 : 4200);
  }
}

export function applyFontScale(pct: number | string): void {
  const valid = [90, 100, 115, 130].includes(Number(pct)) ? Number(pct) : 100;
  state.fontScale = valid;
  if (typeof document !== 'undefined' && document.documentElement) {
    const basePx = (13 * valid) / 100;
    document.documentElement.style.fontSize = `${basePx}px`;
    document.documentElement.style.setProperty('--font-scale', String(valid / 100));
  }
}

function resolveEffectiveTheme(pref: string = state.theme): EffectiveThemeId {
  if (isThemeId(pref) && pref !== 'auto') return pref;
  if (state.electronNativeTheme === 'dark') return 'obsidian';
  if (state.electronNativeTheme === 'light') return 'light';
  const prefersLight = typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches;
  return prefersLight ? 'light' : 'obsidian';
}

export function isLightTheme(pref: string = state.theme): boolean {
  const eff = resolveEffectiveTheme(pref);
  return eff === 'light' || eff === 'warm-sepia' || eff === 'okabe-ito-light' || eff === 'high_contrast_light';
}

export function getThemeLabel(id: string, lang: string = state.lang): string {
  const dict = THEME_LABELS[lang] || THEME_LABELS.en;
  if (isThemeId(id)) {
    return dict[id] || THEME_LABELS.en[id] || id;
  }
  return id;
}

export function setTheme(theme: string): void {
  const norm: ThemeId = isThemeId(theme) ? theme : 'auto';
  state.theme = norm;
  const eff = resolveEffectiveTheme(norm);
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.dataset.theme = eff;
  }
  try {
    if (norm === 'auto') localStorage.removeItem('birthseed_webui_theme');
    else localStorage.setItem('birthseed_webui_theme', norm);
  } catch { /* ignore storage restrictions */ }
  const sel = $('set-theme') as HTMLSelectElement | null;
  if (sel) sel.value = norm;
}

export function markTabsDirty(): void {
  state.dirty.book = true;
  state.dirty.markets = true;
  state.dirty.world = true;
  state.dirty.life = true;
  state.dirty.money = true;
  state.dirty.people = true;
}

export function resetTimelineCaches(): void {
  clearToasts();
  state.domainViews = {};
  state.actionsHubData = null;
  state.actionsHubSeq = -1;
  state.actionsHubLang = '';
  state.fullMarkets = null;
  state.worldCountries = null;
  state.mapSelectedIso = '';
  state.bookmarkedSeqs = new Set<number>();
  state.historyPts = [];
  state.deathShownTick = -1;
  state.notifications = [];
  state.unreadNotifications = 0;
  state.seenOppIds = new Set<string>();
  state.prevProcessMap = new Map<string, ActiveProcessDTO>();
  state.prevUnlockedSet = new Set<string>();
  updateNotificationBadge();
  markTabsDirty();
}

export function recordTrajectoryPoint(
  tick: number,
  date: string,
  nwMinorBigInt: bigint | number,
  health: number,
  stress: number,
  extra: TrajectoryExtraFields = {},
): void {
  const nwNum = Number(nwMinorBigInt);
  const existing = state.historyPts.findIndex((p) => p.tick === tick);
  const prev: Partial<TrajectoryHistoryPoint> = existing >= 0 ? state.historyPts[existing] : {};
  const pt: TrajectoryHistoryPoint = {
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
  state.historyPts.sort((a, b) => Number(a.tick || 0) - Number(b.tick || 0));
  if (state.historyPts.length > 240) state.historyPts = state.historyPts.slice(-240);
}

export function mergeHistoryPts(incomingPts: readonly IncomingHistoryPoint[] | null | undefined): void {
  if (!Array.isArray(incomingPts) || !incomingPts.length) return;
  const byTick = new Map<number, TrajectoryHistoryPoint>();
  for (const pt of (state.historyPts || [])) {
    if (pt && Number.isFinite(Number(pt.tick))) byTick.set(Number(pt.tick), { ...pt });
  }
  for (const raw of incomingPts) {
    if (!raw || !Number.isFinite(Number(raw.tick))) continue;
    const tick = Number(raw.tick);
    const prev: Partial<TrajectoryHistoryPoint> = byTick.get(tick) || {};
    byTick.set(tick, {
      tick,
      date: raw.date || prev.date || '',
      nw: raw.nw !== undefined && Number.isFinite(Number(raw.nw)) ? Number(raw.nw) : (prev.nw || 0),
      hp: raw.hp !== undefined && Number.isFinite(Number(raw.hp)) ? Number(raw.hp) : (prev.hp || 0),
      st: raw.st !== undefined && Number.isFinite(Number(raw.st)) ? Number(raw.st) : (prev.st || 0),
      income: raw.income !== undefined ? Number(raw.income) : (prev.income || 0),
      expenses: raw.expenses !== undefined ? Number(raw.expenses) : (prev.expenses || 0),
      passive: raw.passive !== undefined ? Number(raw.passive) : (prev.passive || 0),
      debt: raw.debt !== undefined ? Number(raw.debt) : (prev.debt || 0),
    });
  }
  state.historyPts = Array.from(byTick.values())
    .sort((a, b) => Number(a.tick || 0) - Number(b.tick || 0))
    .slice(-240);
}
