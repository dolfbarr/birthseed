/* Birthseed Editorial-Analytics Workstation Entry Point */

import { state, $, showToast, setTheme, applyFontScale, updateNotificationBadge } from './state.js';
import { shouldIgnoreGlobalShortcut, formatRPCError, setButtonLoading } from './format.js';
import { isEditableEventTarget, matchShortcutEvent } from './shortcuts_registry.js';
import { rpc, connectWS, setPushHandler, setReconnectHandler } from './rpc.js';
import { bindInfoPopovers, submitModalCommand, setModalError } from './ui_kit.js';
import { renderBook, renderChronicle } from './render_center.js';
import {
  renderCommandCatalog,
  renderDynamicSettingsOptions,
  renderShortcutsHelpModal,
  renderNotificationsDrawer,
} from './render_panels.js';
import { audioEngine } from './audio_engine.js';
import { TutorialController, renderTutorialOverlay } from './tutorial.js';
import {
  resync,
  handleTickDeltaPush,
  previewSelectedCommand,
  applyCommand,
  advanceTicks,
  stepUntilBoundary,
  cyclePlaySpeed,
  setPlaySpeed,
  forkActive,
  createTimeline,
  startDemoPreset,
  refreshWeeklyChallenge,
  startChallenge,
  savePrefs,
  saveActiveTimeline,
  applyContentFilterUI,
  switchCenterTab,
  toggleAutoPlay,
  stopAutoPlay,
  toggleAutopilot,
  minimizeInterrupt,
  reopenInterrupt,
  refreshLocaleCatalog,
  refreshActionsHub,
  openActionInHub,
  toggleChronicleBookmark,
  loadMoreChronicle,
  refreshBook,
  hydrateStorySub,
  hydrateLifeSub,
  hydrateMoneySub,
  hydrateWorldSub,
  hydratePeopleSub,
  openLaunchModal,
  searchLaunchCities,
  submitLaunchNewWorld,
  refreshStudioNamePool,
  rollStudioName,
  triggerWildcardRoll,
  saveStudioPreset,
  selectStudioPreset,
  deleteStudioPreset,
  validateAllPacks,
  exportActiveReplay,
  exportPrintableLifeAlbum,
  verifyReplayJSON,
  loadBundledLicenses,
  runTimelineDiff,
  openMainMenu,
  closeMainMenu,
  openPacksModal,
  openSaveLoadModal,
  rerenderSaveLoadModal,
  openVitalsModal,
  openIdentityModal,
  submitBusinessLaunchForm,
  refreshBusinessLaunchPreview,
  submitBusinessLeversForm,
  submitBusinessCapitalForm,
  switchBusinessLeversTab,
  refreshBusinessOpsPreview,
  refreshBusinessCapitalPreview,
  handleIntentAction,
  openNotificationsDrawer,
  openAuditLedgerModal,
  renderAll,
} from './actions.js';
import { renderLaunchModal, renderStudioAttributeSummary } from './render_launch.js';
import { renderReplayVerifyReport } from './render_tools.js';
import type {
  ActionsStateExt,
  BiographyExportResponse,
  BirthseedWindow,
  ErrorLikeInput,
  HubSelectedItem,
  WeeklySummaryData,
} from './types/actions.js';
import type { SessionHelloDTO } from '../../../sdk/ts/birthseed-wire.d.ts';

const extState = (): ActionsStateExt => state as ActionsStateExt;

function inputVal(id: string): string {
  const el = $(id) as HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement | null;
  return (el && el.value) || '';
}

function checkboxChecked(id: string, defaultWhenMissing = false): boolean {
  const el = $(id) as HTMLInputElement | null;
  return el ? Boolean(el.checked) : defaultWhenMissing;
}

function dialogEl(id: string): HTMLDialogElement | null {
  return $(id) as HTMLDialogElement | null;
}

const tutorialCtrl = new TutorialController({
  onComplete: () => {
    state.tutorialCompleted = true;
    try { localStorage.setItem('birthseed_tutorial_completed', '1'); } catch { /* ignore */ }
    savePrefs({ tutorial_completed: true });
  },
  onStepChange: () => renderTutorialOverlay(tutorialCtrl, state.lang),
});

async function bootstrap(): Promise<void> {
  bindInfoPopovers(() => state.lang);
  setPushHandler(handleTickDeltaPush);
  setReconnectHandler(() => { resync().catch(() => {}); });
  const hello = await rpc<SessionHelloDTO>('session.hello');
  state.headSeq = hello.head_seq || 0;
  state.timelineId = hello.active_timeline_id || 'main';
  state.languages = (Array.isArray(hello.languages) && hello.languages.length) ? hello.languages : ['en', 'ru'];
  state.displayCurrencies = (Array.isArray(hello.display_currencies) && hello.display_currencies.length)
    ? hello.display_currencies
    : ['local', 'usd', 'eur', 'gbp', 'rub', 'jpy', 'chf', 'cny'];
  const hp = hello.prefs || {};
  state.lang = hp.lang || state.languages[0] || 'en';
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.lang = state.lang;
  }
  if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.setLang === 'function') {
    window.birthseedDesktop.setLang(state.lang as 'en' | 'ru');
  }
  state.displayCurrency = hp.display_currency || 'local';
  const basisOrder = ['nominal', 'real_2026', 'ppp_2026'];
  const prefBasis = hp.display_price_basis || '';
  state.displayPriceBasis = basisOrder.includes(prefBasis) ? prefBasis : 'nominal';
  state.playSpeed = hp.default_play_speed || 1;
  state.units = hp.units || 'metric';
  state.contentFilter = hp.content_filter || 'standard';
  if (typeof hp.leave_out_frightening_scenes === 'boolean') state.leaveOutFrightening = hp.leave_out_frightening_scenes;
  if (typeof hp.pause_and_reflect === 'boolean') state.pauseAndReflect = hp.pause_and_reflect;
  if (typeof hp.hide_decision_cards_auto === 'boolean') state.hideDecisionCardsAuto = hp.hide_decision_cards_auto;
  if (typeof hp.break_reminder_minutes === 'number') state.breakReminderMinutes = hp.break_reminder_minutes;
  if (typeof hp.tutorial_completed === 'boolean') state.tutorialCompleted = hp.tutorial_completed;
  if (typeof hp.tutorial_hints_enabled === 'boolean') {
    state.tutorialHintsEnabled = hp.tutorial_hints_enabled;
  } else {
    state.tutorialHintsEnabled = false;
  }
  if (hp.auto_invest_mode) state.autoInvestMode = hp.auto_invest_mode;
  if (hp.auto_invest_basis) state.autoInvestBasis = hp.auto_invest_basis;
  if (hp.auto_invest_pct) state.autoInvestPct = hp.auto_invest_pct;
  if (hp.auto_invest_reserve_months) state.autoInvestReserveMonths = hp.auto_invest_reserve_months;
  if (hp.default_cadence) state.defaultCadence = hp.default_cadence;
  if (hp.storyteller_preset) state.storytellerPreset = hp.storyteller_preset;
  if (hp.pronoun_policy) state.pronounPolicy = hp.pronoun_policy;
  if (hp.autopilot_preset) state.autopilotPreset = hp.autopilot_preset;
  if (hp.autopilot_milestones && typeof hp.autopilot_milestones === 'object') {
    state.autopilotMilestones = { ...state.autopilotMilestones, ...hp.autopilot_milestones };
  }
  if (hp.font_scale) applyFontScale(hp.font_scale);
  // UP-02: Legacy procedural WebAudio disabled until dedicated Soundscape update ships.
  state.audioEnabled = false;
  audioEngine.setConfig({ enabled: false, playSpeed: state.playSpeed });
  const speedBtn = $('btn-speed');
  if (speedBtn) speedBtn.textContent = `${state.playSpeed}x`;
  applyContentFilterUI();
  renderDynamicSettingsOptions();

  const qp = new URLSearchParams(location.search);
  const reqTheme = qp.get('theme');
  let savedTheme = '';
  try { savedTheme = localStorage.getItem('birthseed_webui_theme') || ''; } catch { savedTheme = ''; }
  const reqLang = qp.get('lang');
  const reqTab = qp.get('tab');
  const reqSub = qp.get('sub') || '';
  const reqTutorial = qp.get('tutorial') === '1';
  setTheme(reqTheme || hp.theme || savedTheme || 'auto');
  if (typeof window !== 'undefined' && window.matchMedia) {
    const mq = window.matchMedia('(prefers-color-scheme: light)');
    const onSysChange = (): void => { if (state.theme === 'auto') setTheme('auto'); };
    if (mq.addEventListener) mq.addEventListener('change', onSysChange);
  }
  if (reqLang && state.languages.includes(reqLang) && reqLang !== state.lang) {
    state.lang = reqLang;
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.lang = state.lang;
    }
    if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.setLang === 'function') {
      window.birthseedDesktop.setLang(state.lang as 'en' | 'ru');
    }
    await rpc('session.set_prefs', { lang: reqLang, theme: state.theme });
  }
  if (reqTab) {
    switchCenterTab(reqTab, reqSub);
  }
  const willOpenMainMenu = !reqTutorial && (
    qp.get('menu') === '1'
    || (typeof window !== 'undefined' && Boolean(window.birthseedDesktop) && qp.get('autostart') !== '1' && !reqTab && !state.mainMenuDismissed)
  );
  if (willOpenMainMenu) {
    state.mainMenuOpen = true;
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.setAttribute('data-boot-menu', '1');
    }
  } else if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.removeAttribute('data-boot-menu');
  }

  // Single version indicator in the entire app: #footer-version ONLY!
  const footerVer = $('footer-version');
  if (footerVer) footerVer.textContent = `Birthseed v${hello.sim_version}`;

  await resync();
  if (willOpenMainMenu) {
    await openMainMenu();
  }
  await refreshActionsHub();
  renderCommandCatalog('', previewSelectedCommand);
  connectWS();
  refreshLocaleCatalog().then(() => renderAll()).catch(() => {});
  if (reqTutorial) {
    tutorialCtrl.start(0);
  }
}

function wireRovingTablist(containerId: string, onSelect: (el: HTMLElement) => void): void {
  const list = $(containerId);
  if (!list) return;
  list.addEventListener('keydown', (e: KeyboardEvent) => {
    const tabs = Array.from(list.querySelectorAll<HTMLElement>('[role="tab"]'));
    const activeEl = document.activeElement as HTMLElement | null;
    const cur = activeEl ? tabs.indexOf(activeEl) : -1;
    if (cur < 0) return;
    let next = cur;
    if (e.key === 'ArrowRight') next = (cur + 1) % tabs.length;
    else if (e.key === 'ArrowLeft') next = (cur - 1 + tabs.length) % tabs.length;
    else if (e.key === 'Home') next = 0;
    else if (e.key === 'End') next = tabs.length - 1;
    else return;
    e.preventDefault();
    tabs[next].focus();
    onSelect(tabs[next]);
  });
}

function switchSettingsTab(tabKey: string | undefined): void {
  // UP-02: Audio tab hidden pending dedicated Soundscape update.
  state.settingsTab = (tabKey && tabKey !== 'audio') ? tabKey : 'appearance';
  document.querySelectorAll<HTMLElement>('[data-settings-tab]').forEach((b) => {
    const on = b.dataset.settingsTab === state.settingsTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['appearance', 'money', 'gameplay', 'audio', 'tools'].forEach((k) => {
    const p = $(`set-pane-${k}`);
    if (p) p.classList.toggle('hidden', k !== state.settingsTab);
  });
}

function wireBackdropClose(): void {
  // CRITICAL: Use mousedown + strict bounding-rect check instead of click === dlg!
  // In Chromium/Electron, clicking an <option> inside a native <select> inside a <dialog>
  // fires a synthetic click event with e.target === dlg, which previously slammed Settings shut!
  [
    'dlg-actions', 'dlg-timelines', 'dlg-launch', 'dlg-packs', 'dlg-tools', 'dlg-settings',
    'dlg-note', 'dlg-shortcuts', 'dlg-save-load', 'dlg-vitals', 'dlg-identity', 'dlg-business-launch',
    'dlg-business-levers', 'dlg-education-enroll', 'dlg-custom-goal', 'dlg-property-buy',
    'dlg-credit-action', 'dlg-person-detail', 'dlg-social-modal', 'dlg-audit-ledger',
    'dlg-relocate-country', 'dlg-city-compare', 'dlg-trip', 'dlg-lang-course', 'dlg-career-guide',
    'dlg-career-modal', 'dlg-auto-invest', 'dlg-trade-ticket', 'dlg-hospitality-modal',
    'dlg-will-modal', 'dlg-election-ballot', 'dlg-fire-calculator', 'dlg-family-planning',
  ].forEach((id) => {
    const dlg = dialogEl(id);
    if (!dlg) return;
    dlg.addEventListener('mousedown', (e: MouseEvent) => {
      if (e.target !== dlg) return;
      const r = dlg.getBoundingClientRect();
      const outside = e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
      if (outside) dlg.close();
    });
  });
  const tradeDlg = dialogEl('dlg-trade-ticket');
  if (tradeDlg) {
    tradeDlg.addEventListener('close', () => {
      state.tradeMarket = null;
      state.tradeLiq = null;
    });
  }
  // Pressing Escape on Decision Interrupt modal minimizes it cleanly so player can inspect tabs!
  const intrDlg = dialogEl('dlg-interrupt');
  if (intrDlg) {
    intrDlg.addEventListener('cancel', (e) => {
      e.preventDefault();
      minimizeInterrupt();
    });
  }
}

function openShortcutsModal(): void {
  renderShortcutsHelpModal();
  const dlg = dialogEl('dlg-shortcuts');
  if (dlg && !dlg.open) dlg.showModal();
}

function openSettingsModal(): void {
  stopAutoPlay(false);
  renderDynamicSettingsOptions();
  switchSettingsTab(state.settingsTab || 'appearance');
  const dlg = dialogEl('dlg-settings');
  if (dlg && !dlg.open) dlg.showModal();
}

function openTimelinesModal(): void {
  stopAutoPlay(false);
  const dlg = dialogEl('dlg-timelines');
  if (dlg && !dlg.open) dlg.showModal();
  refreshWeeklyChallenge();
}

function wireChronicleInfiniteScroll(): void {
  const sentinel = $('chron-scroll-sentinel');
  if (!sentinel || typeof IntersectionObserver === 'undefined') return;
  const obs = new IntersectionObserver((entries) => {
    for (const ent of entries) {
      if (ent.isIntersecting && state.activeTab === 'story' && state.storySub === 'chronicle') {
        loadMoreChronicle();
      }
    }
  }, { rootMargin: '120px' });
  obs.observe(sentinel);
}

function wireEvents(): void {
  wireBackdropClose();
  wireChronicleInfiniteScroll();

  // Topbar Transport & CTA controls
  $('btn-main-menu')?.addEventListener('click', () => openMainMenu());
  $('btn-play')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); toggleAutoPlay(); });
  $('btn-speed')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); cyclePlaySpeed(); });
  $('btn-step-1')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); audioEngine.playSFX('tick'); advanceTicks(1); });
  $('btn-step-3')?.addEventListener('click', () => advanceTicks(3));
  $('btn-step-boundary')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); stepUntilBoundary(); });
  $('btn-autopilot')?.addEventListener('click', () => toggleAutopilot());
  $('btn-actions')?.addEventListener('click', () => openActionInHub());
  $('btn-save')?.addEventListener('click', () => saveActiveTimeline());
  $('btn-settings')?.addEventListener('click', () => openSettingsModal());
  $('btn-intr-minimize')?.addEventListener('click', () => minimizeInterrupt());
  $('btn-reopen-interrupt')?.addEventListener('click', () => reopenInterrupt());
  $('btn-open-vitals')?.addEventListener('click', () => openVitalsModal('overview'));

  // Main Menu Overlay wiring (UP-05 / PT-01)
  $('btn-menu-close')?.addEventListener('click', () => closeMainMenu());
  $('btn-menu-continue')?.addEventListener('click', () => closeMainMenu());
  $('btn-menu-new-life')?.addEventListener('click', () => { closeMainMenu(); openLaunchModal(); });
  $('btn-menu-load')?.addEventListener('click', () => { closeMainMenu(); openSaveLoadModal(); });
  $('btn-menu-manage-saves')?.addEventListener('click', () => { closeMainMenu(); openSaveLoadModal(); });
  $('btn-menu-hof')?.addEventListener('click', () => { closeMainMenu(); state.legacySub = 'hof'; switchCenterTab('people', 'legacy'); });
  $('btn-menu-settings')?.addEventListener('click', () => { closeMainMenu(); openSettingsModal(); });
  $('btn-menu-mods')?.addEventListener('click', () => { closeMainMenu(); openPacksModal(); });
  $('btn-menu-tutorial')?.addEventListener('click', () => { closeMainMenu(); tutorialCtrl.start(0); });

  // Save / Load Manager wiring (UP-59 / UP-60 / PT-37)
  $('btn-sl-open-folder')?.addEventListener('click', () => {
    if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.openSaveFolder === 'function') {
      window.birthseedDesktop.openSaveFolder();
    }
  });
  const slSearch = $('sl-search') as HTMLInputElement | null;
  if (slSearch) {
    slSearch.addEventListener('input', (e) => {
      state.saveLoadSearch = ((e.target as HTMLInputElement | null)?.value) || '';
      rerenderSaveLoadModal();
    });
  }
  document.querySelectorAll<HTMLElement>('[data-sl-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.saveLoadFilter = btn.dataset.slFilter || 'all';
      rerenderSaveLoadModal();
    });
  });
  $('btn-sl-quick-save')?.addEventListener('click', async () => { await saveActiveTimeline(); openSaveLoadModal(); });
  $('btn-sl-new-life')?.addEventListener('click', () => { dialogEl('dlg-save-load')?.close(); openLaunchModal(); });

  // 5-Tab Vitals Inspector wiring (UP-06)
  document.querySelectorAll<HTMLElement>('[data-vitals-tab]').forEach((btn) => {
    btn.addEventListener('click', () => openVitalsModal(btn.dataset.vitalsTab));
  });

  // Dedicated Identity & Transition Modal wiring (UP-71 / V32-UI-05)
  $('btn-id-transition-apply')?.addEventListener('click', async () => {
    const step = inputVal('id-transition-step') || 'social';
    const target_gender = inputVal('id-target-gender') || 'woman';
    await submitModalCommand(
      dialogEl('dlg-identity'),
      () => applyCommand('transition_step', { step, target_gender }),
      'transition_step',
      {},
      { errorEl: $('id-modal-error'), submitBtn: $('btn-id-transition-apply') as HTMLButtonElement | null, closeOnSuccess: true },
    );
  });
  $('btn-id-nickname-save')?.addEventListener('click', async () => {
    const custom_nickname = inputVal('id-nickname-input').trim();
    await submitModalCommand(
      dialogEl('dlg-identity'),
      () => applyCommand('set_nickname_epitaph', { custom_nickname }),
      'set_nickname_epitaph',
      {},
      { errorEl: $('id-modal-error'), submitBtn: $('btn-id-nickname-save') as HTMLButtonElement | null, closeOnSuccess: true },
    );
  });

  // Business Launch & Tabbed Management Modals wiring (P0-1 / P0-2 / V32-UI-06 / V32-UI-20)
  $('btn-biz-launch-submit')?.addEventListener('click', () => submitBusinessLaunchForm());
  ['biz-launch-sector', 'biz-launch-capital', 'biz-launch-gm'].forEach((id) => {
    const el = $(id);
    if (el) el.addEventListener(id === 'biz-launch-capital' ? 'input' : 'change', () => refreshBusinessLaunchPreview());
  });
  document.querySelectorAll<HTMLElement>('[data-biz-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchBusinessLeversTab(btn.dataset.bizTab));
  });
  $('btn-biz-levers-apply')?.addEventListener('click', () => submitBusinessLeversForm());
  $('btn-biz-inject-submit')?.addEventListener('click', () => submitBusinessCapitalForm());
  ['biz-lev-hc', 'biz-lev-pricing', 'biz-lev-marketing', 'biz-lev-reinvest', 'biz-lev-gm'].forEach((id) => {
    const el = $(id);
    if (el) el.addEventListener(id === 'biz-lev-gm' ? 'change' : 'input', () => refreshBusinessOpsPreview());
  });
  $('biz-inject-amount')?.addEventListener('input', () => refreshBusinessCapitalPreview());
  const adjustHC = (delta: number): void => {
    const inp = $('biz-lev-hc') as HTMLInputElement | null;
    if (!inp) return;
    inp.value = String(Math.max(0, Number(inp.value || 0) + delta));
    refreshBusinessOpsPreview();
  };
  $('btn-biz-hc-m5')?.addEventListener('click', () => adjustHC(-5));
  $('btn-biz-hc-m1')?.addEventListener('click', () => adjustHC(-1));
  $('btn-biz-hc-p1')?.addEventListener('click', () => adjustHC(1));
  $('btn-biz-hc-p5')?.addEventListener('click', () => adjustHC(5));

  // Weekly Challenge Copy Code button
  $('btn-launch-copy-weekly')?.addEventListener('click', async () => {
    const wk = state.weeklySummary as WeeklySummaryData | null;
    const code = (wk && wk.code) || '';
    if (!code) return;
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(code);
      }
      showToast(state.lang === 'ru' ? 'Код испытания скопирован' : 'Challenge code copied');
    } catch {
      const codeInp = $('launch-code-input') as HTMLInputElement | null;
      if (codeInp) codeInp.value = code;
    }
  });

  // Clickable <kbd> Footer Shortcut Pills (UP-08)
  $('foot-btn-play')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); toggleAutoPlay(); });
  $('foot-btn-step')?.addEventListener('click', () => { audioEngine.unlockFromGesture(); advanceTicks(1); });
  $('foot-btn-actions')?.addEventListener('click', () => openActionInHub());
  $('foot-btn-save')?.addEventListener('click', () => saveActiveTimeline());
  $('foot-btn-load')?.addEventListener('click', () => openSaveLoadModal());
  $('foot-btn-help')?.addEventListener('click', () => openShortcutsModal());

  // Footer Planned Actions Queue Popover (PT-29), In Progress Popover & Notification History Drawer (UP-68 / UP-44)
  $('foot-btn-queue')?.addEventListener('click', (e) => {
    e.stopPropagation();
    const pop = $('planned-queue-popover');
    if (!pop) return;
    const opening = pop.classList.contains('hidden');
    $('in-progress-popover')?.classList.add('hidden');
    $('notif-drawer')?.classList.add('hidden');
    pop.classList.toggle('hidden', !opening);
    $('foot-btn-queue')?.setAttribute('aria-expanded', opening ? 'true' : 'false');
  });
  $('btn-close-planned-queue')?.addEventListener('click', () => {
    $('planned-queue-popover')?.classList.add('hidden');
    $('foot-btn-queue')?.setAttribute('aria-expanded', 'false');
  });
  $('btn-in-progress')?.addEventListener('click', (e) => {
    e.stopPropagation();
    const pop = $('in-progress-popover');
    if (!pop) return;
    const opening = pop.classList.contains('hidden');
    $('planned-queue-popover')?.classList.add('hidden');
    $('notif-drawer')?.classList.add('hidden');
    pop.classList.toggle('hidden', !opening);
    $('btn-in-progress')?.setAttribute('aria-expanded', opening ? 'true' : 'false');
  });
  $('btn-close-in-progress')?.addEventListener('click', () => {
    $('in-progress-popover')?.classList.add('hidden');
    $('btn-in-progress')?.setAttribute('aria-expanded', 'false');
  });
  $('btn-notifications')?.addEventListener('click', (e) => {
    e.stopPropagation();
    openNotificationsDrawer();
  });
  $('btn-close-notif')?.addEventListener('click', () => {
    $('notif-drawer')?.classList.add('hidden');
    $('btn-notifications')?.setAttribute('aria-expanded', 'false');
  });
  $('btn-notif-clear')?.addEventListener('click', () => {
    state.notifications = [];
    state.unreadNotifications = 0;
    updateNotificationBadge();
    renderNotificationsDrawer(state.notifications, state.notifFilter);
  });
  document.querySelectorAll<HTMLElement>('[data-notif-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.notifFilter = btn.dataset.notifFilter || 'all';
      renderNotificationsDrawer(state.notifications, state.notifFilter);
    });
  });
  document.addEventListener('click', (e) => {
    const targetNode = (e.target || null) as Node | null;
    const pq = $('planned-queue-popover');
    if (pq && !pq.classList.contains('hidden') && (!targetNode || !pq.contains(targetNode)) && e.target !== $('foot-btn-queue')) {
      pq.classList.add('hidden');
      $('foot-btn-queue')?.setAttribute('aria-expanded', 'false');
    }
    const ip = $('in-progress-popover');
    if (ip && !ip.classList.contains('hidden') && (!targetNode || !ip.contains(targetNode)) && e.target !== $('btn-in-progress')) {
      ip.classList.add('hidden');
      $('btn-in-progress')?.setAttribute('aria-expanded', 'false');
    }
    const nd = $('notif-drawer');
    if (nd && !nd.classList.contains('hidden') && (!targetNode || !nd.contains(targetNode)) && e.target !== $('btn-notifications')) {
      nd.classList.add('hidden');
      $('btn-notifications')?.setAttribute('aria-expanded', 'false');
    }
  });

  // Coaching tip dismiss
  $('btn-coaching-dismiss')?.addEventListener('click', () => {
    const bar = $('coaching-tip-bar');
    if (bar) {
      const id = bar.dataset.tipId;
      const win = window as BirthseedWindow;
      if (id) (win.__birthseedDismissedTips || (win.__birthseedDismissedTips = new Set<string>())).add(id);
      bar.classList.add('hidden');
    }
  });

  // Export Dropdown in Story -> Life Book (PDF / Markdown / JSON)
  const expMenuBtn = $('btn-export-menu');
  const expMenu = $('export-dropdown-menu');
  const closeExportMenu = (): void => {
    if (expMenu) expMenu.classList.add('hidden');
    if (expMenuBtn) expMenuBtn.setAttribute('aria-expanded', 'false');
  };
  if (expMenuBtn && expMenu) {
    expMenuBtn.addEventListener('click', (e) => {
      e.stopPropagation();
      const opening = expMenu.classList.contains('hidden');
      expMenu.classList.toggle('hidden', !opening);
      expMenuBtn.setAttribute('aria-expanded', opening ? 'true' : 'false');
    });
    document.addEventListener('click', (e) => {
      const targetNode = (e.target || null) as Node | null;
      if (!expMenu.classList.contains('hidden') && (!targetNode || !expMenu.contains(targetNode)) && e.target !== expMenuBtn) {
        closeExportMenu();
      }
    });
  }
  $('btn-export-pdf')?.addEventListener('click', () => { closeExportMenu(); exportPrintableLifeAlbum(); });
  $('btn-export-md')?.addEventListener('click', async () => {
    closeExportMenu();
    try {
      const res = await rpc<BiographyExportResponse>('export.biography', { lang: state.lang, format: 'md', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
      const blob = new Blob([res.markdown || ''], { type: 'text/markdown' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_biography_${state.timelineId}.md`;
      a.click();
      URL.revokeObjectURL(url);
      showToast(state.lang === 'ru' ? 'Мемуары экспортированы в Markdown.' : 'Exported biography Markdown.');
    } catch (e: unknown) { showToast(formatRPCError(e as ErrorLikeInput, state.lang), true); }
  });
  $('btn-export-json')?.addEventListener('click', async () => {
    closeExportMenu();
    try {
      const res = await rpc<BiographyExportResponse>('export.biography', { lang: state.lang, format: 'json', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
      const blob = new Blob([JSON.stringify(res.book || {}, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_biography_${state.timelineId}.json`;
      a.click();
      URL.revokeObjectURL(url);
      showToast(state.lang === 'ru' ? 'Мемуары экспортированы в JSON.' : 'Exported biography JSON.');
    } catch (e: unknown) { showToast(formatRPCError(e as ErrorLikeInput, state.lang), true); }
  });

  // Chronicle Search, Bookmarked Filter, Delegated Star Click, and Personal Note Modal (#dlg-note)
  $('chron-search')?.addEventListener('input', (e) => {
    state.chronSearch = ((e.target as HTMLInputElement | null)?.value) || '';
    renderChronicle((state.bundle && state.bundle.chronicle) || []);
  });
  $('btn-chron-milestones')?.addEventListener('click', () => {
    state.chronMilestonesOnly = !state.chronMilestonesOnly;
    renderChronicle((state.bundle && state.bundle.chronicle) || []);
  });
  $('chronicle-list')?.addEventListener('click', (e) => {
    const rawTarget = e.target as { closest?: (sel: string) => Element | null } | null;
    const btn = (rawTarget && typeof rawTarget.closest === 'function')
      ? (rawTarget.closest('.chron-star-btn') as HTMLElement | null)
      : null;
    if (!btn) return;
    const seq = Number(btn.dataset.starSeq || 0);
    if (seq > 0) toggleChronicleBookmark(seq);
  });
  $('btn-add-note')?.addEventListener('click', () => {
    stopAutoPlay(false);
    const dlg = dialogEl('dlg-note');
    const ov = (state.bundle && state.bundle.overview) || null;
    const dateEl = $('note-modal-date');
    if (dateEl) dateEl.textContent = String((ov && ov.date) || '').replace(/\s*\([^)]*\)/g, '').trim();
    const noteInp = $('note-modal-input') as HTMLTextAreaElement | HTMLInputElement | null;
    if (noteInp) noteInp.value = '';
    if (dlg && !dlg.open) dlg.showModal();
    if (noteInp) noteInp.focus();
  });
  $('btn-note-modal-save')?.addEventListener('click', async () => {
    const inp = $('note-modal-input') as HTMLTextAreaElement | HTMLInputElement | null;
    const txt = ((inp && inp.value) || '').trim();
    if (!txt) return;
    await submitModalCommand(
      dialogEl('dlg-note'),
      () => applyCommand('add_journal_note', { text: txt }),
      'add_journal_note',
      {},
      {
        errorEl: $('note-modal-error'),
        submitBtn: $('btn-note-modal-save') as HTMLButtonElement | null,
        closeOnSuccess: true,
        onSuccess: () => { if (inp) inp.value = ''; },
      },
    );
  });

  // 5-Tab Settings Modal wiring
  document.querySelectorAll<HTMLElement>('[data-settings-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchSettingsTab(btn.dataset.settingsTab));
  });
  $('btn-settings-timelines')?.addEventListener('click', () => {
    dialogEl('dlg-settings')?.close();
    dialogEl('dlg-timelines')?.showModal();
    refreshWeeklyChallenge();
  });
  $('btn-settings-tools')?.addEventListener('click', () => {
    dialogEl('dlg-settings')?.close();
    renderReplayVerifyReport(null);
    dialogEl('dlg-tools')?.showModal();
  });
  $('btn-settings-packs')?.addEventListener('click', () => {
    dialogEl('dlg-settings')?.close();
    openPacksModal();
  });
  $('btn-settings-ledger')?.addEventListener('click', () => {
    dialogEl('dlg-settings')?.close();
    openAuditLedgerModal();
  });
  $('btn-settings-tutorial')?.addEventListener('click', () => {
    dialogEl('dlg-settings')?.close();
    tutorialCtrl.start(0);
  });
  $('btn-tools-tutorial')?.addEventListener('click', () => {
    dialogEl('dlg-tools')?.close();
    tutorialCtrl.start(0);
  });
  $('btn-save-settings')?.addEventListener('click', async () => {
    const pbRadio = document.querySelector<HTMLInputElement>('input[name="set_price_basis"]:checked');
    const priceBasis = (pbRadio && pbRadio.value) || 'nominal';
    const btn = $('btn-save-settings') as HTMLButtonElement | null;
    setModalError($('set-modal-error'), '');
    setButtonLoading(btn, true);
    try {
      const savedOk = await savePrefs({
        theme: inputVal('set-theme'),
        lang: inputVal('set-lang'),
        display_currency: inputVal('set-currency'),
        display_price_basis: priceBasis,
        default_play_speed: Number(inputVal('set-play-speed') || 1),
        font_scale: Number(inputVal('set-font-scale') || 100),
        units: inputVal('set-units'),
        content_filter: inputVal('set-content-filter') || 'standard',
        leave_out_frightening_scenes: checkboxChecked('set-frightening'),
        pause_and_reflect: checkboxChecked('set-pause-reflect'),
        hide_decision_cards_auto: checkboxChecked('set-hide-cards-auto'),
        tutorial_hints_enabled: checkboxChecked('set-tutorial-hints', true),
        default_cadence: inputVal('set-default-cadence') || '1m',
        storyteller_preset: inputVal('set-storyteller-preset') || 'balanced',
        pronoun_policy: inputVal('set-pronoun-policy') || 'current',
        autopilot_preset: inputVal('set-autopilot-preset') || 'balanced',
        autopilot_milestones: {
          marriage_or_proposal: checkboxChecked('set-ap-ms-marriage', true),
          child_birth_or_adoption: checkboxChecked('set-ap-ms-child', true),
          university_graduation: checkboxChecked('set-ap-ms-grad', true),
          layoff_or_termination: checkboxChecked('set-ap-ms-layoff', true),
          arrest_indictment_audit: checkboxChecked('set-ap-ms-arrest', true),
          international_relocation: checkboxChecked('set-ap-ms-reloc', true),
          chronic_illness_or_crisis: checkboxChecked('set-ap-ms-illness', true),
          death_or_heir_selection: checkboxChecked('set-ap-ms-death', true),
        },
        break_reminder_minutes: Number(inputVal('set-break-reminder') || 0),
        audio_enabled: checkboxChecked('set-audio-enabled'),
        master_volume: Number(inputVal('set-audio-master') || 80),
        music_volume: Number(inputVal('set-audio-music') || 55),
        sfx_volume: Number(inputVal('set-audio-sfx') || 65),
      });
      if (!savedOk) {
        setModalError($('set-modal-error'), state.lastCommandError || (state.lang === 'ru' ? 'Не удалось сохранить настройки.' : 'Failed to save settings.'));
        return;
      }
      const apPresetEl = $('set-autopilot-preset') as HTMLSelectElement | null;
      if (apPresetEl) {
        state.autopilotPreset = apPresetEl.value || 'balanced';
        state.autopilotMilestones = {
          marriage_or_proposal: checkboxChecked('set-ap-ms-marriage', true),
          child_birth_or_adoption: checkboxChecked('set-ap-ms-child', true),
          university_graduation: checkboxChecked('set-ap-ms-grad', true),
          layoff_or_termination: checkboxChecked('set-ap-ms-layoff', true),
          arrest_indictment_audit: checkboxChecked('set-ap-ms-arrest', true),
          international_relocation: checkboxChecked('set-ap-ms-reloc', true),
          chronic_illness_or_crisis: checkboxChecked('set-ap-ms-illness', true),
          death_or_heir_selection: checkboxChecked('set-ap-ms-death', true),
        };
        await applyCommand('toggle_autopilot', {
          preset: state.autopilotPreset,
          milestones: state.autopilotMilestones,
        }, { silentToast: true });
      }
      dialogEl('dlg-settings')?.close();
    } finally {
      setButtonLoading(btn, false);
    }
  });

  // Timelines Modal wiring
  $('btn-start-weekly')?.addEventListener('click', () => startChallenge(''));
  $('btn-start-challenge-code')?.addEventListener('click', () => {
    const code = inputVal('challenge-code-input').trim();
    if (!code) { showToast(state.lang === 'ru' ? 'Введите код испытания BS25-…' : 'Enter a BS25-… challenge code first.', true); return; }
    startChallenge(code);
  });
  $('btn-fork-submit')?.addEventListener('click', async () => {
    const btn = $('btn-fork-submit') as HTMLButtonElement | null;
    const forkInp = $('fork-name-input') as HTMLInputElement | null;
    setModalError($('tl-modal-error'), '');
    setButtonLoading(btn, true);
    try {
      const ok = await forkActive(((forkInp && forkInp.value) || '').trim());
      if (ok) {
        if (forkInp) forkInp.value = '';
        const tlDlg = dialogEl('dlg-timelines');
        if (tlDlg && tlDlg.open) tlDlg.close();
      } else {
        setModalError($('tl-modal-error'), state.lastCommandError || (state.lang === 'ru' ? 'Не удалось создать ветку.' : 'Failed to fork timeline.'));
      }
    } finally {
      setButtonLoading(btn, false);
    }
  });
  $('btn-new-timeline')?.addEventListener('click', () => createTimeline());
  $('btn-diff-run')?.addEventListener('click', () => runTimelineDiff());

  // Left & Right Sidebar shortcuts
  $('btn-view-cashflow')?.addEventListener('click', () => switchCenterTab('money', 'cashflow'));
  $('btn-view-trajectory')?.addEventListener('click', () => switchCenterTab('money', 'balance'));
  $('btn-view-markets')?.addEventListener('click', () => switchCenterTab('money', 'markets'));
  $('btn-view-kinship')?.addEventListener('click', () => switchCenterTab('people', 'kinship'));

  $('demo-preset-select')?.addEventListener('change', (e) => {
    const val = ((e.target as HTMLSelectElement | null)?.value) || '';
    startDemoPreset(val);
  });

  $('btn-toggle-log')?.addEventListener('click', () => {
    switchCenterTab('story', state.activeTab === 'story' && state.storySub === 'book' ? 'chronicle' : 'book');
  });
  $('btn-prev-chap')?.addEventListener('click', () => {
    if (state.chapterIdx > 0) { state.chapterIdx--; renderBook(); }
  });
  $('btn-next-chap')?.addEventListener('click', () => {
    if (state.book && state.book.chapters && state.chapterIdx < state.book.chapters.length - 1) { state.chapterIdx++; renderBook(); }
  });
  $('memoir-voice')?.addEventListener('change', async (e) => {
    state.memoirVoice = ((e.target as HTMLSelectElement | null)?.value) || 'auto';
    await refreshBook();
    renderBook();
  });
  $('memoir-scope')?.addEventListener('change', async (e) => {
    state.memoirScope = ((e.target as HTMLSelectElement | null)?.value) || 'actor';
    await refreshBook();
    renderBook();
  });

  document.querySelectorAll<HTMLElement>('[data-chron-cat]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.chronFilter = btn.dataset.chronCat || 'all';
      renderChronicle((state.bundle && state.bundle.chronicle) || []);
    });
  });

  // Primary 5-group tab navigation + roving tabindex
  document.querySelectorAll<HTMLElement>('#primary-tablist .center-tab[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchCenterTab(btn.dataset.tab || 'story'));
  });
  wireRovingTablist('primary-tablist', (btn) => switchCenterTab(btn.dataset.tab || 'story'));

  // Sub-tab wiring for all 5 groups
  document.querySelectorAll<HTMLElement>('[data-story-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateStorySub(btn.dataset.storySub); renderAll(); });
  });
  document.querySelectorAll<HTMLElement>('[data-life-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateLifeSub(btn.dataset.lifeSub); renderAll(); });
  });
  document.querySelectorAll<HTMLElement>('[data-money-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateMoneySub(btn.dataset.moneySub); renderAll(); });
  });
  document.querySelectorAll<HTMLElement>('[data-world-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateWorldSub(btn.dataset.worldSub); renderAll(); });
  });
  document.querySelectorAll<HTMLElement>('[data-people-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydratePeopleSub(btn.dataset.peopleSub); renderAll(); });
  });
  document.querySelectorAll<HTMLElement>('[data-legacy-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { state.legacySub = btn.dataset.legacySub || 'estate'; await hydratePeopleSub('legacy'); renderAll(); });
  });

  // Launch & Custom Birth Studio modal wiring
  document.querySelectorAll<HTMLElement>('[data-launch-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.launchMode = btn.dataset.launchTab || 'random_birth';
      renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], {
        onResume: async (id: string) => { dialogEl('dlg-launch')?.close(); await import('./actions.js').then((m) => m.loadTimeline(id)); },
        onTogglePack: async (pid: string) => { await import('./actions.js').then((m) => m.togglePackID(pid)); },
        onStudioContextChange: async () => refreshStudioNamePool(),
      });
    });
  });
  let citySearchTimer: ReturnType<typeof setTimeout> | null = null;
  $('launch-city-search')?.addEventListener('input', (e) => {
    if (citySearchTimer !== null) clearTimeout(citySearchTimer);
    const val = ((e.target as HTMLInputElement | null)?.value) || '';
    citySearchTimer = setTimeout(() => searchLaunchCities(val), 180);
  });
  let previewTimer: ReturnType<typeof setTimeout> | null = null;
  const schedulePreviewRefresh = (): void => {
    if (previewTimer !== null) clearTimeout(previewTimer);
    previewTimer = setTimeout(() => refreshStudioNamePool(), 140);
  };
  ['launch-bio-sex', 'launch-gender', 'launch-birth-era', 'launch-ethnicity', 'launch-religion', 'launch-age-input'].forEach((id) => {
    $(id)?.addEventListener('change', schedulePreviewRefresh);
  });
  ['launch-given-en', 'launch-patronym-en', 'launch-surname1-en', 'launch-surname2-en'].forEach((id) => {
    $(id)?.addEventListener('input', schedulePreviewRefresh);
  });
  $('btn-roll-given')?.addEventListener('click', () => rollStudioName('given'));
  $('btn-roll-surname')?.addEventListener('click', () => rollStudioName('surname'));
  $('btn-roll-fullname')?.addEventListener('click', () => rollStudioName('full'));
  $('btn-studio-wildcard')?.addEventListener('click', () => triggerWildcardRoll());
  $('btn-studio-preset-save')?.addEventListener('click', () => saveStudioPreset());
  $('btn-studio-preset-delete')?.addEventListener('click', () => deleteStudioPreset());
  $('studio-preset-select')?.addEventListener('change', (e) => {
    selectStudioPreset(((e.target as HTMLSelectElement | null)?.value) || '');
  });
  $('launch-studio-mode')?.addEventListener('change', () => renderStudioAttributeSummary());
  ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => {
    $(`launch-attr-${k}`)?.addEventListener('input', () => {
      const modeSel = $('launch-studio-mode') as HTMLSelectElement | null;
      if (modeSel && !modeSel.value) {
        modeSel.value = 'custom';
      }
      renderStudioAttributeSummary();
    });
  });
  $('btn-studio-attrs-reset')?.addEventListener('click', () => {
    ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => {
      const el = $(`launch-attr-${k}`) as HTMLInputElement | null;
      if (el) el.value = '10';
    });
    renderStudioAttributeSummary();
  });
  $('btn-launch-reroll')?.addEventListener('click', () => {
    const seedInp = $('launch-seed-input') as HTMLInputElement | null;
    if (seedInp) seedInp.value = String(Math.floor(Math.random() * 900000000) + 100000000);
  });
  $('btn-launch-begin')?.addEventListener('click', () => submitLaunchNewWorld());
  $('btn-launch-weekly')?.addEventListener('click', async () => {
    const ok = await startChallenge('');
    const dlg = dialogEl('dlg-launch');
    if (ok && dlg && dlg.open) dlg.close();
  });
  $('btn-launch-code')?.addEventListener('click', async () => {
    const code = inputVal('launch-code-input').trim();
    if (!code) { showToast(state.lang === 'ru' ? 'Введите код испытания BS25-…' : 'Enter a BS25-… challenge code first.', true); return; }
    const ok = await startChallenge(code);
    const dlg = dialogEl('dlg-launch');
    if (ok && dlg && dlg.open) dlg.close();
  });
  $('btn-packs-validate')?.addEventListener('click', () => validateAllPacks());
  $('btn-replay-export')?.addEventListener('click', () => exportActiveReplay());
  $('btn-replay-verify')?.addEventListener('click', () => {
    const raw = inputVal('replay-json-input').trim();
    if (!raw) { showToast(state.lang === 'ru' ? 'Вставьте или загрузите файл повтора (JSON).' : 'Paste or load a replay.json file first.', true); return; }
    verifyReplayJSON(raw);
  });
  $('replay-file-input')?.addEventListener('change', async (e) => {
    const inp = e.target as HTMLInputElement | null;
    const file = inp && inp.files && inp.files[0];
    if (!file) return;
    const text = await file.text();
    const textArea = $('replay-json-input') as HTMLTextAreaElement | null;
    if (textArea) textArea.value = text;
    await verifyReplayJSON(text);
  });
  $('btn-tools-export-md')?.addEventListener('click', () => $('btn-export-md')?.click());
  $('btn-tools-export-json')?.addEventListener('click', () => $('btn-export-json')?.click());
  $('btn-tools-licenses')?.addEventListener('click', () => loadBundledLicenses());

  // Monthly Focus buttons in Left Sidebar
  document.querySelectorAll<HTMLElement>('.focus-pill').forEach((btn) => {
    btn.addEventListener('click', () => applyCommand('set_focus', { focus: btn.dataset.focus }));
  });
  document.querySelectorAll<HTMLElement>('[data-close]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.close) dialogEl(btn.dataset.close)?.close();
    });
  });

  // Actions Command Palette wiring (UP-09 / UP-52)
  $('cmd-search')?.addEventListener('input', (e) => {
    renderCommandCatalog(((e.target as HTMLInputElement | null)?.value) || '', previewSelectedCommand);
  });
  $('btn-cmd-toggle-locked')?.addEventListener('click', () => {
    state.actionsHubShowLocked = !state.actionsHubShowLocked;
    renderCommandCatalog(inputVal('cmd-search'), previewSelectedCommand);
  });
  $('btn-cmd-apply')?.addEventListener('click', async () => {
    const item = state.selectedHubItem as HubSelectedItem | null;
    if (item && !item.cmdType && item.intentId) {
      await handleIntentAction(item.intentId);
      return;
    }
    const s = extState();
    if (!state.selectedCmd || s.selectedCmdValid === false) return;
    const payload = (s.selectedCmdPayload && typeof s.selectedCmdPayload === 'object')
      ? s.selectedCmdPayload
      : {};
    const btn = $('btn-cmd-apply') as HTMLButtonElement | null;
    setButtonLoading(btn, true);
    try {
      const ok = await applyCommand(state.selectedCmd, payload);
      if (ok) {
        await refreshActionsHub();
        renderCommandCatalog(inputVal('cmd-search'), previewSelectedCommand);
        dialogEl('dlg-actions')?.close();
      }
    } finally {
      setButtonLoading(btn, false);
    }
  });

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', () => {
      audioEngine.setVisibilityHidden(document.visibilityState === 'hidden');
    });
  }

  // Global keyboard shortcuts — Canonical Typed Registry (ADR-0005 / UP-08, layout-independent via e.code!)
  document.addEventListener('keydown', (e: KeyboardEvent) => {
    if (e.defaultPrevented) return;
    const intrDlg = dialogEl('dlg-interrupt');
    if (intrDlg && intrDlg.open) {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      let digit = '';
      if (e.key >= '1' && e.key <= '9') digit = e.key;
      else if (e.code && e.code.startsWith('Digit') && e.code.length === 6) digit = e.code[5];
      if (digit >= '1' && digit <= '9') {
        const btn = intrDlg.querySelector<HTMLButtonElement>(`[data-choice-idx="${digit}"]`);
        if (btn && !btn.disabled) {
          e.preventDefault();
          btn.click();
          return;
        }
      }
      return;
    }
    if (tutorialCtrl.active) {
      if (matchShortcutEvent('tutorial_skip', e)) { e.preventDefault(); tutorialCtrl.skip(); renderTutorialOverlay(tutorialCtrl, state.lang); return; }
      if (matchShortcutEvent('tutorial_next_arrow', e) || matchShortcutEvent('tutorial_next_enter', e)) { e.preventDefault(); tutorialCtrl.next(); return; }
      if (matchShortcutEvent('tutorial_prev', e)) { e.preventDefault(); tutorialCtrl.prev(); return; }
    }
    const openDlg = document.querySelector<HTMLDialogElement>('dialog[open]');
    const targetEl = (e.target && typeof (e.target as { tagName?: unknown }).tagName === 'string')
      ? (e.target as Element)
      : null;
    // Number keys 1-5 inside Vitals Inspector switch tabs cleanly (Stitch UP-31)
    if (openDlg && openDlg.id === 'dlg-vitals') {
      const vitTabs = ['overview', 'health', 'stress', 'load', 'resilience'];
      for (let i = 0; i < vitTabs.length; i++) {
        if (matchShortcutEvent(`vitals_tab_${i + 1}`, e)) {
          e.preventDefault();
          openVitalsModal(vitTabs[i]);
          return;
        }
      }
    }
    // Enter inside Command Palette executes the selected available action (Stitch UP-09)
    if (openDlg && openDlg.id === 'dlg-actions' && matchShortcutEvent('actions_execute', e) && (!targetEl || !['BUTTON', 'SELECT', 'TEXTAREA'].includes(targetEl.tagName))) {
      const applyBtn = $('btn-cmd-apply') as HTMLButtonElement | null;
      if (applyBtn && !applyBtn.disabled) {
        e.preventDefault();
        applyBtn.click();
        return;
      }
    }
    if (!openDlg && state.mainMenuOpen && matchShortcutEvent('workstation_escape', e)) {
      e.preventDefault();
      closeMainMenu();
      return;
    }
    if (matchShortcutEvent('command_palette_mod', e)) {
      e.preventDefault();
      if (openDlg && openDlg.id === 'dlg-actions') openDlg.close();
      else if (!openDlg && !state.mainMenuOpen) openActionInHub();
      return;
    }
    if (matchShortcutEvent('quick_save_mod', e)) {
      if (isEditableEventTarget(e.target)) return;
      e.preventDefault();
      saveActiveTimeline();
      return;
    }
    if (shouldIgnoreGlobalShortcut(targetEl && targetEl.tagName, Boolean(openDlg) || state.mainMenuOpen)) return;

    if (matchShortcutEvent('toggle_play', e)) {
      e.preventDefault();
      const activeEl = document.activeElement as HTMLElement | null;
      if (activeEl && activeEl.tagName === 'BUTTON' && typeof activeEl.blur === 'function') {
        activeEl.blur();
      }
      audioEngine.unlockFromGesture();
      toggleAutoPlay();
    } else if (matchShortcutEvent('shortcuts_help', e)) {
      e.preventDefault();
      openShortcutsModal();
    } else if (matchShortcutEvent('command_palette_slash', e) || (e.code === 'Slash' && !e.shiftKey && !e.ctrlKey && !e.metaKey && !e.altKey)) {
      // QA-55: Check physical Slash BEFORE e.key === '.' so RU ЙЦУКЕН Slash opens Actions Palette instead of +1m advance.
      e.preventDefault();
      openActionInHub();
    } else if (matchShortcutEvent('advance_month', e) || (e.key === '.' && e.code !== 'Slash' && !e.ctrlKey && !e.metaKey && !e.altKey)) {
      e.preventDefault();
      audioEngine.unlockFromGesture();
      advanceTicks(1);
    } else if (
      matchShortcutEvent('speed_1', e)
      || matchShortcutEvent('speed_2', e)
      || matchShortcutEvent('speed_3', e)
      || matchShortcutEvent('speed_4', e)
      || matchShortcutEvent('speed_5', e)
    ) {
      e.preventDefault();
      const digit = e.code && e.code.startsWith('Digit') ? Number(e.code.slice(5)) : Number(e.key);
      const speeds = [1, 2, 4, 8, 16];
      if (speeds[digit - 1]) setPlaySpeed(speeds[digit - 1]);
    } else if (matchShortcutEvent('vitals_inspector', e)) {
      e.preventDefault();
      openVitalsModal('overview');
    } else if (matchShortcutEvent('toggle_book_chronicle', e)) {
      e.preventDefault();
      switchCenterTab('story', state.activeTab === 'story' && state.storySub === 'book' ? 'chronicle' : 'book');
    } else if (matchShortcutEvent('timelines_f6', e) || matchShortcutEvent('timelines_t', e)) {
      e.preventDefault();
      openTimelinesModal();
    } else if (matchShortcutEvent('quick_save_f5', e)) {
      e.preventDefault();
      saveActiveTimeline();
    } else if (matchShortcutEvent('save_load_manager', e)) {
      e.preventDefault();
      openSaveLoadModal();
    } else if (matchShortcutEvent('settings_f2', e)) {
      e.preventDefault();
      openSettingsModal();
    } else if (matchShortcutEvent('workstation_escape', e)) {
      e.preventDefault();
      const activeInfoPop = document.querySelector('.info-popover');
      const pq = $('planned-queue-popover');
      const ip = $('in-progress-popover');
      const nd = $('notif-drawer');
      if (activeInfoPop) activeInfoPop.remove();
      else if (pq && !pq.classList.contains('hidden')) pq.classList.add('hidden');
      else if (ip && !ip.classList.contains('hidden')) ip.classList.add('hidden');
      else if (nd && !nd.classList.contains('hidden')) nd.classList.add('hidden');
      else openMainMenu();
    }
  });
}

function initSubNavOverflow(): void {
  if (typeof document === 'undefined' || typeof document.querySelectorAll !== 'function') return;
  const wraps = document.querySelectorAll('.sub-nav-wrap');
  wraps.forEach((wrap) => {
    const nav = wrap.querySelector && wrap.querySelector('.sub-nav');
    if (!nav) return;
    const sync = (): void => {
      const left = Number(nav.scrollLeft || 0);
      const cw = Number(nav.clientWidth || 0);
      const sw = Number(nav.scrollWidth || 0);
      if (wrap.classList) {
        wrap.classList.toggle('has-overflow-left', left > 2);
        wrap.classList.toggle('has-overflow-right', sw > cw + 2 && left + cw < sw - 2);
      }
    };
    nav.addEventListener('scroll', sync, { passive: true });
    const leftBtn = wrap.querySelector('.sub-nav-scroll-left');
    const rightBtn = wrap.querySelector('.sub-nav-scroll-right');
    if (leftBtn) {
      leftBtn.addEventListener('click', () => {
        if (typeof nav.scrollBy === 'function') nav.scrollBy({ left: -160, behavior: 'smooth' });
        else nav.scrollLeft = Math.max(0, Number(nav.scrollLeft || 0) - 160);
      });
    }
    if (rightBtn) {
      rightBtn.addEventListener('click', () => {
        if (typeof nav.scrollBy === 'function') nav.scrollBy({ left: 160, behavior: 'smooth' });
        else nav.scrollLeft = Number(nav.scrollLeft || 0) + 160;
      });
    }
    if (typeof ResizeObserver === 'function') {
      const ro = new ResizeObserver(sync);
      ro.observe(nav);
    }
    sync();
  });
}

wireEvents();
initSubNavOverflow();
bootstrap().catch((e: unknown) => showToast(`${state.lang === 'ru' ? 'Ошибка подключения' : 'Connection failed'}: ${formatRPCError(e as ErrorLikeInput, state.lang)}`, true));
