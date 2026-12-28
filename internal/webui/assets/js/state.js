import { TW, cx, toastChipClass } from './tw_classes.js';
// internal/webui/src/state.ts
var THEMES = [
	'auto',
	'light',
	'obsidian',
	'warm-sepia',
	'midnight-slate',
	'okabe-ito',
	'okabe-ito-light',
	'high_contrast',
	'high_contrast_light'
];
function isThemeId(value) {
	return typeof value === 'string' && THEMES.includes(value);
}
/** @testExport */
var THEME_LABELS = {
	en: {
		auto: 'Auto · System',
		light: 'Editorial Paper Light',
		obsidian: 'Obsidian Dark',
		'warm-sepia': 'Warm Sepia',
		'midnight-slate': 'Midnight Slate',
		'okabe-ito': 'Okabe-Ito Dark',
		'okabe-ito-light': 'Okabe-Ito Light',
		high_contrast: 'High Contrast Dark',
		high_contrast_light: 'High Contrast Light'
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
		high_contrast_light: 'Высокий контраст · светлая'
	}
};
var UI_COPY = {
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
		noChapters: 'Advance time to begin the first chapter of your Literary Life Book.'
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
		noChapters: 'Продвиньте время, чтобы начать первую главу Книги жизни.'
	}
};
function loadLocalBookmarks() {
	const set = /* @__PURE__ */ new Set();
	try {
		const raw = typeof localStorage !== 'undefined' ? localStorage.getItem('birthseed_bookmarks') : '';
		if (raw) {
			const parsed = JSON.parse(raw);
			if (Array.isArray(parsed)) parsed.forEach((n) => set.add(Number(n)));
		}
	} catch {}
	return set;
}
export function persistLocalBookmarks(set) {
	try {
		if (typeof localStorage !== 'undefined') localStorage.setItem('birthseed_bookmarks', JSON.stringify(Array.from(set)));
	} catch {}
}
var state = {
	ws: null,
	wsReady: false,
	wsReconnectDelay: 1e3,
	wsReconnectTimer: null,
	nextRpcId: 1,
	pending: /* @__PURE__ */ new Map(),
	headSeq: 0,
	timelineId: 'main',
	lang: 'en',
	languages: ['en', 'ru'],
	displayCurrencies: [
		'local',
		'usd',
		'eur',
		'gbp',
		'rub',
		'jpy',
		'chf',
		'cny'
	],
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
	eduDraft: {
		degreeTier: '',
		majorId: '',
		specId: '',
		uniTier: '',
		seatTrack: '',
		paymentMode: 'cash',
		studyMode: 'full_time',
		targetISO3: ''
	},
	propQuoteDraft: {
		cityId: '',
		cityDefId: '',
		propClass: 'residential',
		propTier: 'apartment_1br',
		rateType: 'fixed',
		termMonths: 360,
		useMode: 'primary',
		jointSpouse: false,
		distressed: false
	},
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
		death_or_heir_selection: true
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
	seenOppIds: /* @__PURE__ */ new Set(),
	mainMenuOpen: false,
	mainMenuDismissed: false,
	vitalsTab: 'overview',
	prevProcessMap: /* @__PURE__ */ new Map(),
	prevUnlockedSet: /* @__PURE__ */ new Set(),
	seenPanelsInFlight: /* @__PURE__ */ new Set(),
	dirty: {
		book: true,
		markets: true,
		world: true,
		life: true,
		money: true,
		people: true
	}
};
var $ = (id) => document.getElementById(id);
var _notifSeq = 1;
export function updateNotificationBadge() {
	if (typeof document === 'undefined') return;
	const badge = $('notif-unread-badge');
	if (!badge) return;
	const activeOpps = state.bundle && Array.isArray(state.bundle.opportunities) ? state.bundle.opportunities.length : 0;
	const hasMinDecision = Boolean(state.minimizedInterruptId && state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0) ? 1 : 0;
	const n = Math.max(0, Number(state.unreadNotifications || 0)) + activeOpps + hasMinDecision;
	badge.textContent = n > 99 ? '99+' : String(n);
	badge.classList.toggle('hidden', n === 0);
}
export function pushNotification(arg = {}, legacySeverity = '', legacyCategory = '') {
	const { message = '', text = '', severity = 'info', category = 'milestone', date = '', simDate = '', tick = 0, toast = false } = typeof arg === 'string' ? {
		message: arg,
		severity: legacySeverity || 'info',
		category: legacyCategory || 'milestone'
	} : arg || {};
	const txt = String(message || text || '').trim();
	if (!txt) return;
	const ov = state.bundle?.overview;
	const resolvedDate = date || simDate || String(ov?.date || '').replace(/\s*\([^)]*\)/g, '').trim();
	const entry = {
		id: `n-${_notifSeq++}`,
		tick: tick || Number(ov?.tick || 0),
		date: resolvedDate,
		simDate: resolvedDate,
		category: category || (severity === 'error' ? 'warning' : 'milestone'),
		severity: severity || 'info',
		message: txt,
		text: txt,
		read: false
	};
	if (!Array.isArray(state.notifications)) state.notifications = [];
	state.notifications.unshift(entry);
	if (state.notifications.length > 120) state.notifications.length = 120;
	state.unreadNotifications = (state.unreadNotifications || 0) + 1;
	updateNotificationBadge();
	if (toast) showToast(txt, severity === 'error', severity === 'milestone' || category === 'milestone' || category === 'unlock' ? 'milestone' : '');
}
export function markAllNotificationsRead() {
	if (Array.isArray(state.notifications)) state.notifications.forEach((n) => {
		n.read = true;
	});
	state.unreadNotifications = 0;
	updateNotificationBadge();
}
/** @testExport */
export function clearToasts() {
	if (typeof document === 'undefined') return;
	const bar = $('toast-bar');
	if (bar) bar.innerHTML = '';
	document.querySelectorAll('.modal-toast-host').forEach((host) => {
		host.innerHTML = '';
	});
}
export function showToast(msg, isError = false, kind = '') {
	const intrDlg = typeof document !== 'undefined' ? document.getElementById('dlg-interrupt') : null;
	if (!isError && intrDlg && intrDlg.open) return;
	const openDialogs = typeof document !== 'undefined' ? Array.from(document.querySelectorAll('dialog[open]')) : [];
	const topDialog = openDialogs.length ? openDialogs[openDialogs.length - 1] : null;
	let stack = $('toast-bar');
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
		if (Array.from(stack.querySelectorAll('.toast-err')).some((el) => {
			const sp = el.querySelector && el.querySelector('span');
			return (sp ? sp.textContent : el.textContent) === textVal;
		})) return;
	}
	const chip = document.createElement('div');
	chip.className = toastChipClass(isError ? 'error' : kind === 'milestone' ? 'milestone' : 'info', !isError && kind !== 'milestone' ? 'toast-ok' : void 0);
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
	while (stack.children.length > 4) stack.firstElementChild?.remove();
	if (!isError) setTimeout(() => {
		if (chip.isConnected) chip.remove();
	}, kind === 'milestone' ? 5400 : 4200);
}
export function applyFontScale(pct) {
	const valid = [
		90,
		100,
		115,
		130
	].includes(Number(pct)) ? Number(pct) : 100;
	state.fontScale = valid;
	if (typeof document !== 'undefined' && document.documentElement) {
		const basePx = 13 * valid / 100;
		document.documentElement.style.fontSize = `${basePx}px`;
		document.documentElement.style.setProperty('--font-scale', String(valid / 100));
	}
}
function resolveEffectiveTheme(pref = state.theme) {
	if (isThemeId(pref) && pref !== 'auto') return pref;
	if (state.electronNativeTheme === 'dark') return 'obsidian';
	if (state.electronNativeTheme === 'light') return 'light';
	return typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'obsidian';
}
export function isLightTheme(pref = state.theme) {
	const eff = resolveEffectiveTheme(pref);
	return eff === 'light' || eff === 'warm-sepia' || eff === 'okabe-ito-light' || eff === 'high_contrast_light';
}
export function getThemeLabel(id, lang = state.lang) {
	const dict = THEME_LABELS[lang] || THEME_LABELS.en;
	if (isThemeId(id)) return dict[id] || THEME_LABELS.en[id] || id;
	return id;
}
export function setTheme(theme) {
	const norm = isThemeId(theme) ? theme : 'auto';
	state.theme = norm;
	const eff = resolveEffectiveTheme(norm);
	if (typeof document !== 'undefined' && document.documentElement) document.documentElement.dataset.theme = eff;
	try {
		if (norm === 'auto') localStorage.removeItem('birthseed_webui_theme');
		else localStorage.setItem('birthseed_webui_theme', norm);
	} catch {}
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
export function resetTimelineCaches() {
	clearToasts();
	state.domainViews = {};
	state.actionsHubData = null;
	state.actionsHubSeq = -1;
	state.actionsHubLang = '';
	state.fullMarkets = null;
	state.worldCountries = null;
	state.mapSelectedIso = '';
	state.bookmarkedSeqs = /* @__PURE__ */ new Set();
	state.historyPts = [];
	state.deathShownTick = -1;
	state.notifications = [];
	state.unreadNotifications = 0;
	state.seenOppIds = /* @__PURE__ */ new Set();
	state.prevProcessMap = /* @__PURE__ */ new Map();
	state.prevUnlockedSet = /* @__PURE__ */ new Set();
	updateNotificationBadge();
	markTabsDirty();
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
		income: extra.income !== void 0 ? Number(extra.income) : prev.income || 0,
		expenses: extra.expenses !== void 0 ? Number(extra.expenses) : prev.expenses || 0,
		passive: extra.passive !== void 0 ? Number(extra.passive) : prev.passive || 0,
		debt: extra.debt !== void 0 ? Number(extra.debt) : prev.debt || 0
	};
	if (existing >= 0) state.historyPts[existing] = pt;
	else state.historyPts.push(pt);
	state.historyPts.sort((a, b) => Number(a.tick || 0) - Number(b.tick || 0));
	if (state.historyPts.length > 240) state.historyPts = state.historyPts.slice(-240);
}
export function mergeHistoryPts(incomingPts) {
	if (!Array.isArray(incomingPts) || !incomingPts.length) return;
	const byTick = /* @__PURE__ */ new Map();
	for (const pt of state.historyPts || []) if (pt && Number.isFinite(Number(pt.tick))) byTick.set(Number(pt.tick), { ...pt });
	for (const raw of incomingPts) {
		if (!raw || !Number.isFinite(Number(raw.tick))) continue;
		const tick = Number(raw.tick);
		const prev = byTick.get(tick) || {};
		byTick.set(tick, {
			tick,
			date: raw.date || prev.date || '',
			nw: raw.nw !== void 0 && Number.isFinite(Number(raw.nw)) ? Number(raw.nw) : prev.nw || 0,
			hp: raw.hp !== void 0 && Number.isFinite(Number(raw.hp)) ? Number(raw.hp) : prev.hp || 0,
			st: raw.st !== void 0 && Number.isFinite(Number(raw.st)) ? Number(raw.st) : prev.st || 0,
			income: raw.income !== void 0 ? Number(raw.income) : prev.income || 0,
			expenses: raw.expenses !== void 0 ? Number(raw.expenses) : prev.expenses || 0,
			passive: raw.passive !== void 0 ? Number(raw.passive) : prev.passive || 0,
			debt: raw.debt !== void 0 ? Number(raw.debt) : prev.debt || 0
		});
	}
	state.historyPts = Array.from(byTick.values()).sort((a, b) => Number(a.tick || 0) - Number(b.tick || 0)).slice(-240);
}
export { $, THEMES, THEME_LABELS, UI_COPY, state };
