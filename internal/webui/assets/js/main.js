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

const tutorialCtrl = new TutorialController({
  onComplete: () => {
    state.tutorialCompleted = true;
    try { localStorage.setItem('birthseed_tutorial_completed', '1'); } catch { /* ignore */ }
    savePrefs({ tutorial_completed: true });
  },
  onStepChange: () => renderTutorialOverlay(tutorialCtrl, state.lang),
});

async function bootstrap() {
  bindInfoPopovers(() => state.lang);
  setPushHandler(handleTickDeltaPush);
  setReconnectHandler(() => { resync().catch(() => {}); });
  const hello = await rpc('session.hello');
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
    window.birthseedDesktop.setLang(state.lang);
  }
  state.displayCurrency = hp.display_currency || 'local';
  const basisOrder = ['nominal', 'real_2026', 'ppp_2026'];
  const prefBasis = hp.display_price_basis;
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
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed}x`;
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
    const onSysChange = () => { if (state.theme === 'auto') setTheme('auto'); };
    if (mq.addEventListener) mq.addEventListener('change', onSysChange);
  }
  if (reqLang && state.languages.includes(reqLang) && reqLang !== state.lang) {
    state.lang = reqLang;
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.lang = state.lang;
    }
    if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.setLang === 'function') {
      window.birthseedDesktop.setLang(state.lang);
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
  if ($('footer-version')) $('footer-version').textContent = `Birthseed v${hello.sim_version}`;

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

function wireRovingTablist(containerId, onSelect) {
  const list = $(containerId);
  if (!list) return;
  list.addEventListener('keydown', (e) => {
    const tabs = Array.from(list.querySelectorAll('[role="tab"]'));
    const cur = tabs.indexOf(document.activeElement);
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

function switchSettingsTab(tabKey) {
  // UP-02: Audio tab hidden pending dedicated Soundscape update.
  state.settingsTab = (tabKey && tabKey !== 'audio') ? tabKey : 'appearance';
  document.querySelectorAll('[data-settings-tab]').forEach((b) => {
    const on = b.dataset.settingsTab === state.settingsTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['appearance', 'money', 'gameplay', 'audio', 'tools'].forEach((k) => {
    const p = $(`set-pane-${k}`);
    if (p) p.classList.toggle('hidden', k !== state.settingsTab);
  });
}

function wireBackdropClose() {
  // CRITICAL: Use mousedown + strict bounding-rect check instead of click === dlg!
  // In Chromium/Electron, clicking an <option> inside a native <select> inside a <dialog>
  // fires a synthetic click event with e.target === dlg, which previously slammed Settings shut!
  ['dlg-actions', 'dlg-timelines', 'dlg-launch', 'dlg-packs', 'dlg-tools', 'dlg-settings', 'dlg-note', 'dlg-shortcuts', 'dlg-save-load', 'dlg-vitals', 'dlg-identity', 'dlg-business-launch', 'dlg-business-levers', 'dlg-education-enroll', 'dlg-custom-goal', 'dlg-property-buy', 'dlg-credit-action', 'dlg-person-detail', 'dlg-social-modal', 'dlg-audit-ledger', 'dlg-relocate-country', 'dlg-city-compare', 'dlg-trip', 'dlg-lang-course', 'dlg-career-guide', 'dlg-career-modal', 'dlg-auto-invest', 'dlg-trade-ticket', 'dlg-hospitality-modal', 'dlg-will-modal', 'dlg-election-ballot', 'dlg-fire-calculator', 'dlg-family-planning'].forEach((id) => {
    const dlg = $(id);
    if (!dlg) return;
    dlg.addEventListener('mousedown', (e) => {
      if (e.target !== dlg) return;
      const r = dlg.getBoundingClientRect();
      const outside = e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
      if (outside) dlg.close();
    });
  });
  const tradeDlg = $('dlg-trade-ticket');
  if (tradeDlg) {
    tradeDlg.addEventListener('close', () => {
      state.tradeMarket = null;
      state.tradeLiq = null;
    });
  }
  // Pressing Escape on Decision Interrupt modal minimizes it cleanly so player can inspect tabs!
  const intrDlg = $('dlg-interrupt');
  if (intrDlg) {
    intrDlg.addEventListener('cancel', (e) => {
      e.preventDefault();
      minimizeInterrupt();
    });
  }
}

function openShortcutsModal() {
  renderShortcutsHelpModal();
  const dlg = $('dlg-shortcuts');
  if (dlg && !dlg.open) dlg.showModal();
}

function openSettingsModal() {
  stopAutoPlay(false);
  renderDynamicSettingsOptions();
  switchSettingsTab(state.settingsTab || 'appearance');
  const dlg = $('dlg-settings');
  if (dlg && !dlg.open) dlg.showModal();
}

function openTimelinesModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-timelines');
  if (dlg && !dlg.open) dlg.showModal();
  refreshWeeklyChallenge();
}

function wireChronicleInfiniteScroll() {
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

function wireEvents() {
  wireBackdropClose();
  wireChronicleInfiniteScroll();

  // Topbar Transport & CTA controls
  if ($('btn-main-menu')) $('btn-main-menu').addEventListener('click', () => openMainMenu());
  if ($('btn-play')) $('btn-play').addEventListener('click', () => { audioEngine.unlockFromGesture(); toggleAutoPlay(); });
  if ($('btn-speed')) $('btn-speed').addEventListener('click', () => { audioEngine.unlockFromGesture(); cyclePlaySpeed(); });
  if ($('btn-step-1')) $('btn-step-1').addEventListener('click', () => { audioEngine.unlockFromGesture(); audioEngine.playSFX('tick'); advanceTicks(1); });
  if ($('btn-step-3')) $('btn-step-3').addEventListener('click', () => advanceTicks(3));
  if ($('btn-step-boundary')) $('btn-step-boundary').addEventListener('click', () => { audioEngine.unlockFromGesture(); stepUntilBoundary(); });
  if ($('btn-autopilot')) $('btn-autopilot').addEventListener('click', () => toggleAutopilot());
  if ($('btn-actions')) $('btn-actions').addEventListener('click', () => openActionInHub());
  if ($('btn-save')) $('btn-save').addEventListener('click', () => saveActiveTimeline());
  if ($('btn-settings')) $('btn-settings').addEventListener('click', () => openSettingsModal());
  if ($('btn-intr-minimize')) $('btn-intr-minimize').addEventListener('click', () => minimizeInterrupt());
  if ($('btn-reopen-interrupt')) $('btn-reopen-interrupt').addEventListener('click', () => reopenInterrupt());
  if ($('btn-open-vitals')) $('btn-open-vitals').addEventListener('click', () => openVitalsModal('overview'));

  // Main Menu Overlay wiring (UP-05 / PT-01)
  if ($('btn-menu-close')) $('btn-menu-close').addEventListener('click', () => closeMainMenu());
  if ($('btn-menu-continue')) $('btn-menu-continue').addEventListener('click', () => closeMainMenu());
  if ($('btn-menu-new-life')) $('btn-menu-new-life').addEventListener('click', () => { closeMainMenu(); openLaunchModal(); });
  if ($('btn-menu-load')) $('btn-menu-load').addEventListener('click', () => { closeMainMenu(); openSaveLoadModal(); });
  if ($('btn-menu-manage-saves')) $('btn-menu-manage-saves').addEventListener('click', () => { closeMainMenu(); openSaveLoadModal(); });
  if ($('btn-menu-hof')) $('btn-menu-hof').addEventListener('click', () => { closeMainMenu(); state.legacySub = 'hof'; switchCenterTab('people', 'legacy'); });
  if ($('btn-menu-settings')) $('btn-menu-settings').addEventListener('click', () => { closeMainMenu(); openSettingsModal(); });
  if ($('btn-menu-mods')) $('btn-menu-mods').addEventListener('click', () => { closeMainMenu(); openPacksModal(); });
  if ($('btn-menu-tutorial')) $('btn-menu-tutorial').addEventListener('click', () => { closeMainMenu(); tutorialCtrl.start(0); });

  // Save / Load Manager wiring (UP-59 / UP-60 / PT-37)
  if ($('btn-sl-open-folder')) {
    $('btn-sl-open-folder').addEventListener('click', () => {
      if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.openSaveFolder === 'function') {
        window.birthseedDesktop.openSaveFolder();
      }
    });
  }
  if ($('sl-search')) {
    $('sl-search').addEventListener('input', (e) => {
      state.saveLoadSearch = e.target.value || '';
      rerenderSaveLoadModal();
    });
  }
  document.querySelectorAll('[data-sl-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.saveLoadFilter = btn.dataset.slFilter || 'all';
      rerenderSaveLoadModal();
    });
  });
  if ($('btn-sl-quick-save')) $('btn-sl-quick-save').addEventListener('click', async () => { await saveActiveTimeline(); openSaveLoadModal(); });
  if ($('btn-sl-new-life')) $('btn-sl-new-life').addEventListener('click', () => { if ($('dlg-save-load')) $('dlg-save-load').close(); openLaunchModal(); });

  // 5-Tab Vitals Inspector wiring (UP-06)
  document.querySelectorAll('[data-vitals-tab]').forEach((btn) => {
    btn.addEventListener('click', () => openVitalsModal(btn.dataset.vitalsTab));
  });

  // Dedicated Identity & Transition Modal wiring (UP-71 / V32-UI-05)
  if ($('btn-id-transition-apply')) {
    $('btn-id-transition-apply').addEventListener('click', async () => {
      const step = ($('id-transition-step') && $('id-transition-step').value) || 'social';
      const target_gender = ($('id-target-gender') && $('id-target-gender').value) || 'woman';
      await submitModalCommand(
        $('dlg-identity'),
        () => applyCommand('transition_step', { step, target_gender }),
        'transition_step',
        {},
        { errorEl: $('id-modal-error'), submitBtn: $('btn-id-transition-apply'), closeOnSuccess: true },
      );
    });
  }
  if ($('btn-id-nickname-save')) {
    $('btn-id-nickname-save').addEventListener('click', async () => {
      const custom_nickname = (($('id-nickname-input') && $('id-nickname-input').value) || '').trim();
      await submitModalCommand(
        $('dlg-identity'),
        () => applyCommand('set_nickname_epitaph', { custom_nickname }),
        'set_nickname_epitaph',
        {},
        { errorEl: $('id-modal-error'), submitBtn: $('btn-id-nickname-save'), closeOnSuccess: true },
      );
    });
  }

  // Business Launch & Tabbed Management Modals wiring (P0-1 / P0-2 / V32-UI-06 / V32-UI-20)
  if ($('btn-biz-launch-submit')) $('btn-biz-launch-submit').addEventListener('click', () => submitBusinessLaunchForm());
  ['biz-launch-sector', 'biz-launch-capital', 'biz-launch-gm'].forEach((id) => {
    const el = $(id);
    if (el) el.addEventListener(id === 'biz-launch-capital' ? 'input' : 'change', () => refreshBusinessLaunchPreview());
  });
  document.querySelectorAll('[data-biz-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchBusinessLeversTab(btn.dataset.bizTab));
  });
  if ($('btn-biz-levers-apply')) $('btn-biz-levers-apply').addEventListener('click', () => submitBusinessLeversForm());
  if ($('btn-biz-inject-submit')) $('btn-biz-inject-submit').addEventListener('click', () => submitBusinessCapitalForm());
  ['biz-lev-hc', 'biz-lev-pricing', 'biz-lev-marketing', 'biz-lev-reinvest', 'biz-lev-gm'].forEach((id) => {
    const el = $(id);
    if (el) el.addEventListener(id === 'biz-lev-gm' ? 'change' : 'input', () => refreshBusinessOpsPreview());
  });
  if ($('biz-inject-amount')) $('biz-inject-amount').addEventListener('input', () => refreshBusinessCapitalPreview());
  const adjustHC = (delta) => {
    const inp = $('biz-lev-hc');
    if (!inp) return;
    inp.value = String(Math.max(0, Number(inp.value || 0) + delta));
    refreshBusinessOpsPreview();
  };
  if ($('btn-biz-hc-m5')) $('btn-biz-hc-m5').addEventListener('click', () => adjustHC(-5));
  if ($('btn-biz-hc-m1')) $('btn-biz-hc-m1').addEventListener('click', () => adjustHC(-1));
  if ($('btn-biz-hc-p1')) $('btn-biz-hc-p1').addEventListener('click', () => adjustHC(1));
  if ($('btn-biz-hc-p5')) $('btn-biz-hc-p5').addEventListener('click', () => adjustHC(5));

  // Weekly Challenge Copy Code button
  if ($('btn-launch-copy-weekly')) {
    $('btn-launch-copy-weekly').addEventListener('click', async () => {
      const code = (state.weeklySummary && state.weeklySummary.code) || '';
      if (!code) return;
      try {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          await navigator.clipboard.writeText(code);
        }
        showToast(state.lang === 'ru' ? 'Код испытания скопирован' : 'Challenge code copied');
      } catch {
        if ($('launch-code-input')) $('launch-code-input').value = code;
      }
    });
  }

  // Clickable <kbd> Footer Shortcut Pills (UP-08)
  if ($('foot-btn-play')) $('foot-btn-play').addEventListener('click', () => { audioEngine.unlockFromGesture(); toggleAutoPlay(); });
  if ($('foot-btn-step')) $('foot-btn-step').addEventListener('click', () => { audioEngine.unlockFromGesture(); advanceTicks(1); });
  if ($('foot-btn-actions')) $('foot-btn-actions').addEventListener('click', () => openActionInHub());
  if ($('foot-btn-save')) $('foot-btn-save').addEventListener('click', () => saveActiveTimeline());
  if ($('foot-btn-load')) $('foot-btn-load').addEventListener('click', () => openSaveLoadModal());
  if ($('foot-btn-help')) $('foot-btn-help').addEventListener('click', () => openShortcutsModal());

  // Footer Planned Actions Queue Popover (PT-29), In Progress Popover & Notification History Drawer (UP-68 / UP-44)
  if ($('foot-btn-queue')) {
    $('foot-btn-queue').addEventListener('click', (e) => {
      e.stopPropagation();
      const pop = $('planned-queue-popover');
      if (!pop) return;
      const opening = pop.classList.contains('hidden');
      if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
      if ($('notif-drawer')) $('notif-drawer').classList.add('hidden');
      pop.classList.toggle('hidden', !opening);
      $('foot-btn-queue').setAttribute('aria-expanded', opening ? 'true' : 'false');
    });
  }
  if ($('btn-close-planned-queue')) {
    $('btn-close-planned-queue').addEventListener('click', () => {
      if ($('planned-queue-popover')) $('planned-queue-popover').classList.add('hidden');
      if ($('foot-btn-queue')) $('foot-btn-queue').setAttribute('aria-expanded', 'false');
    });
  }
  if ($('btn-in-progress')) {
    $('btn-in-progress').addEventListener('click', (e) => {
      e.stopPropagation();
      const pop = $('in-progress-popover');
      if (!pop) return;
      const opening = pop.classList.contains('hidden');
      if ($('planned-queue-popover')) $('planned-queue-popover').classList.add('hidden');
      if ($('notif-drawer')) $('notif-drawer').classList.add('hidden');
      pop.classList.toggle('hidden', !opening);
      $('btn-in-progress').setAttribute('aria-expanded', opening ? 'true' : 'false');
    });
  }
  if ($('btn-close-in-progress')) {
    $('btn-close-in-progress').addEventListener('click', () => {
      if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
      if ($('btn-in-progress')) $('btn-in-progress').setAttribute('aria-expanded', 'false');
    });
  }
  if ($('btn-notifications')) {
    $('btn-notifications').addEventListener('click', (e) => {
      e.stopPropagation();
      openNotificationsDrawer();
    });
  }
  if ($('btn-close-notif')) {
    $('btn-close-notif').addEventListener('click', () => {
      if ($('notif-drawer')) $('notif-drawer').classList.add('hidden');
      if ($('btn-notifications')) $('btn-notifications').setAttribute('aria-expanded', 'false');
    });
  }
  if ($('btn-notif-clear')) {
    $('btn-notif-clear').addEventListener('click', () => {
      state.notifications = [];
      state.unreadNotifications = 0;
      updateNotificationBadge();
      renderNotificationsDrawer(state.notifications, state.notifFilter);
    });
  }
  document.querySelectorAll('[data-notif-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.notifFilter = btn.dataset.notifFilter || 'all';
      renderNotificationsDrawer(state.notifications, state.notifFilter);
    });
  });
  document.addEventListener('click', (e) => {
    const pq = $('planned-queue-popover');
    if (pq && !pq.classList.contains('hidden') && !pq.contains(e.target) && e.target !== $('foot-btn-queue')) {
      pq.classList.add('hidden');
      if ($('foot-btn-queue')) $('foot-btn-queue').setAttribute('aria-expanded', 'false');
    }
    const ip = $('in-progress-popover');
    if (ip && !ip.classList.contains('hidden') && !ip.contains(e.target) && e.target !== $('btn-in-progress')) {
      ip.classList.add('hidden');
      if ($('btn-in-progress')) $('btn-in-progress').setAttribute('aria-expanded', 'false');
    }
    const nd = $('notif-drawer');
    if (nd && !nd.classList.contains('hidden') && !nd.contains(e.target) && e.target !== $('btn-notifications')) {
      nd.classList.add('hidden');
      if ($('btn-notifications')) $('btn-notifications').setAttribute('aria-expanded', 'false');
    }
  });

  // Coaching tip dismiss
  if ($('btn-coaching-dismiss')) {
    $('btn-coaching-dismiss').addEventListener('click', () => {
      const bar = $('coaching-tip-bar');
      if (bar) {
        const id = bar.dataset.tipId;
        if (id) (window.__birthseedDismissedTips || (window.__birthseedDismissedTips = new Set())).add(id);
        bar.classList.add('hidden');
      }
    });
  }

  // Export Dropdown in Story -> Life Book (PDF / Markdown / JSON)
  const expMenuBtn = $('btn-export-menu');
  const expMenu = $('export-dropdown-menu');
  const closeExportMenu = () => {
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
      if (!expMenu.classList.contains('hidden') && !expMenu.contains(e.target) && e.target !== expMenuBtn) {
        closeExportMenu();
      }
    });
  }
  if ($('btn-export-pdf')) {
    $('btn-export-pdf').addEventListener('click', () => { closeExportMenu(); exportPrintableLifeAlbum(); });
  }
  if ($('btn-export-md')) {
    $('btn-export-md').addEventListener('click', async () => {
      closeExportMenu();
      try {
        const res = await rpc('export.biography', { lang: state.lang, format: 'md', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
        const blob = new Blob([res.markdown || ''], { type: 'text/markdown' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `birthseed_biography_${state.timelineId}.md`;
        a.click();
        URL.revokeObjectURL(url);
        showToast(state.lang === 'ru' ? 'Мемуары экспортированы в Markdown.' : 'Exported biography Markdown.');
      } catch (e) { showToast(formatRPCError(e, state.lang), true); }
    });
  }
  if ($('btn-export-json')) {
    $('btn-export-json').addEventListener('click', async () => {
      closeExportMenu();
      try {
        const res = await rpc('export.biography', { lang: state.lang, format: 'json', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
        const blob = new Blob([JSON.stringify(res.book || {}, null, 2)], { type: 'application/json' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `birthseed_biography_${state.timelineId}.json`;
        a.click();
        URL.revokeObjectURL(url);
        showToast(state.lang === 'ru' ? 'Мемуары экспортированы в JSON.' : 'Exported biography JSON.');
      } catch (e) { showToast(formatRPCError(e, state.lang), true); }
    });
  }

  // Chronicle Search, Bookmarked Filter, Delegated Star Click, and Personal Note Modal (#dlg-note)
  if ($('chron-search')) {
    $('chron-search').addEventListener('input', (e) => {
      state.chronSearch = e.target.value;
      renderChronicle((state.bundle && state.bundle.chronicle) || []);
    });
  }
  if ($('btn-chron-milestones')) {
    $('btn-chron-milestones').addEventListener('click', () => {
      state.chronMilestonesOnly = !state.chronMilestonesOnly;
      renderChronicle((state.bundle && state.bundle.chronicle) || []);
    });
  }
  if ($('chronicle-list')) {
    $('chronicle-list').addEventListener('click', (e) => {
      const btn = e.target && e.target.closest ? e.target.closest('.chron-star-btn') : null;
      if (!btn) return;
      const seq = Number(btn.dataset.starSeq || 0);
      if (seq > 0) toggleChronicleBookmark(seq);
    });
  }
  if ($('btn-add-note')) {
    $('btn-add-note').addEventListener('click', () => {
      stopAutoPlay(false);
      const dlg = $('dlg-note');
      const ov = (state.bundle && state.bundle.overview) || {};
      if ($('note-modal-date')) $('note-modal-date').textContent = String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
      if ($('note-modal-input')) $('note-modal-input').value = '';
      if (dlg && !dlg.open) dlg.showModal();
      if ($('note-modal-input')) $('note-modal-input').focus();
    });
  }
  if ($('btn-note-modal-save')) {
    $('btn-note-modal-save').addEventListener('click', async () => {
      const inp = $('note-modal-input');
      const txt = ((inp && inp.value) || '').trim();
      if (!txt) return;
      await submitModalCommand(
        $('dlg-note'),
        () => applyCommand('add_journal_note', { text: txt }),
        'add_journal_note',
        {},
        {
          errorEl: $('note-modal-error'),
          submitBtn: $('btn-note-modal-save'),
          closeOnSuccess: true,
          onSuccess: () => { if (inp) inp.value = ''; },
        },
      );
    });
  }

  // 5-Tab Settings Modal wiring
  document.querySelectorAll('[data-settings-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchSettingsTab(btn.dataset.settingsTab));
  });
  if ($('btn-settings-timelines')) {
    $('btn-settings-timelines').addEventListener('click', () => {
      $('dlg-settings').close();
      $('dlg-timelines').showModal();
      refreshWeeklyChallenge();
    });
  }
  if ($('btn-settings-tools')) {
    $('btn-settings-tools').addEventListener('click', () => {
      $('dlg-settings').close();
      renderReplayVerifyReport(null);
      $('dlg-tools').showModal();
    });
  }
  if ($('btn-settings-packs')) {
    $('btn-settings-packs').addEventListener('click', () => {
      $('dlg-settings').close();
      openPacksModal();
    });
  }
  if ($('btn-settings-ledger')) {
    $('btn-settings-ledger').addEventListener('click', () => {
      $('dlg-settings').close();
      openAuditLedgerModal();
    });
  }
  if ($('btn-settings-tutorial')) {
    $('btn-settings-tutorial').addEventListener('click', () => {
      $('dlg-settings').close();
      tutorialCtrl.start(0);
    });
  }
  if ($('btn-tools-tutorial')) {
    $('btn-tools-tutorial').addEventListener('click', () => {
      $('dlg-tools').close();
      tutorialCtrl.start(0);
    });
  }
  if ($('btn-save-settings')) {
    $('btn-save-settings').addEventListener('click', async () => {
      const pbRadio = document.querySelector('input[name="set_price_basis"]:checked');
      const priceBasis = (pbRadio && pbRadio.value) || 'nominal';
      const btn = $('btn-save-settings');
      setModalError($('set-modal-error'), '');
      setButtonLoading(btn, true);
      try {
        const savedOk = await savePrefs({
          theme: $('set-theme').value,
          lang: $('set-lang').value,
          display_currency: $('set-currency').value,
          display_price_basis: priceBasis,
          default_play_speed: Number(($('set-play-speed') && $('set-play-speed').value) || 1),
          font_scale: Number(($('set-font-scale') && $('set-font-scale').value) || 100),
          units: $('set-units').value,
          content_filter: ($('set-content-filter') && $('set-content-filter').value) || 'standard',
          leave_out_frightening_scenes: Boolean($('set-frightening') && $('set-frightening').checked),
          pause_and_reflect: Boolean($('set-pause-reflect') && $('set-pause-reflect').checked),
          hide_decision_cards_auto: Boolean($('set-hide-cards-auto') && $('set-hide-cards-auto').checked),
          tutorial_hints_enabled: Boolean(!$('set-tutorial-hints') || $('set-tutorial-hints').checked),
          default_cadence: ($('set-default-cadence') && $('set-default-cadence').value) || '1m',
          storyteller_preset: ($('set-storyteller-preset') && $('set-storyteller-preset').value) || 'balanced',
          pronoun_policy: ($('set-pronoun-policy') && $('set-pronoun-policy').value) || 'current',
          autopilot_preset: ($('set-autopilot-preset') && $('set-autopilot-preset').value) || 'balanced',
          autopilot_milestones: {
            marriage_or_proposal: Boolean(!$('set-ap-ms-marriage') || $('set-ap-ms-marriage').checked),
            child_birth_or_adoption: Boolean(!$('set-ap-ms-child') || $('set-ap-ms-child').checked),
            university_graduation: Boolean(!$('set-ap-ms-grad') || $('set-ap-ms-grad').checked),
            layoff_or_termination: Boolean(!$('set-ap-ms-layoff') || $('set-ap-ms-layoff').checked),
            arrest_indictment_audit: Boolean(!$('set-ap-ms-arrest') || $('set-ap-ms-arrest').checked),
            international_relocation: Boolean(!$('set-ap-ms-reloc') || $('set-ap-ms-reloc').checked),
            chronic_illness_or_crisis: Boolean(!$('set-ap-ms-illness') || $('set-ap-ms-illness').checked),
            death_or_heir_selection: Boolean(!$('set-ap-ms-death') || $('set-ap-ms-death').checked),
          },
          break_reminder_minutes: Number(($('set-break-reminder') && $('set-break-reminder').value) || 0),
          audio_enabled: Boolean($('set-audio-enabled') && $('set-audio-enabled').checked),
          master_volume: Number(($('set-audio-master') && $('set-audio-master').value) || 80),
          music_volume: Number(($('set-audio-music') && $('set-audio-music').value) || 55),
          sfx_volume: Number(($('set-audio-sfx') && $('set-audio-sfx').value) || 65),
        });
        if (!savedOk) {
          setModalError($('set-modal-error'), state.lastCommandError || (state.lang === 'ru' ? 'Не удалось сохранить настройки.' : 'Failed to save settings.'));
          return;
        }
        if ($('set-autopilot-preset')) {
          state.autopilotPreset = $('set-autopilot-preset').value || 'balanced';
          state.autopilotMilestones = {
            marriage_or_proposal: Boolean(!$('set-ap-ms-marriage') || $('set-ap-ms-marriage').checked),
            child_birth_or_adoption: Boolean(!$('set-ap-ms-child') || $('set-ap-ms-child').checked),
            university_graduation: Boolean(!$('set-ap-ms-grad') || $('set-ap-ms-grad').checked),
            layoff_or_termination: Boolean(!$('set-ap-ms-layoff') || $('set-ap-ms-layoff').checked),
            arrest_indictment_audit: Boolean(!$('set-ap-ms-arrest') || $('set-ap-ms-arrest').checked),
            international_relocation: Boolean(!$('set-ap-ms-reloc') || $('set-ap-ms-reloc').checked),
            chronic_illness_or_crisis: Boolean(!$('set-ap-ms-illness') || $('set-ap-ms-illness').checked),
            death_or_heir_selection: Boolean(!$('set-ap-ms-death') || $('set-ap-ms-death').checked),
          };
          await applyCommand('toggle_autopilot', {
            preset: state.autopilotPreset,
            milestones: state.autopilotMilestones,
          }, { silentToast: true });
        }
        $('dlg-settings').close();
      } finally {
        setButtonLoading(btn, false);
      }
    });
  }

  // Timelines Modal wiring
  if ($('btn-start-weekly')) $('btn-start-weekly').addEventListener('click', () => startChallenge(''));
  if ($('btn-start-challenge-code')) {
    $('btn-start-challenge-code').addEventListener('click', () => {
      const code = (($('challenge-code-input') && $('challenge-code-input').value) || '').trim();
      if (!code) { showToast(state.lang === 'ru' ? 'Введите код испытания BS25-…' : 'Enter a BS25-… challenge code first.', true); return; }
      startChallenge(code);
    });
  }
  if ($('btn-fork-submit')) {
    $('btn-fork-submit').addEventListener('click', async () => {
      const btn = $('btn-fork-submit');
      setModalError($('tl-modal-error'), '');
      setButtonLoading(btn, true);
      try {
        const ok = await forkActive($('fork-name-input').value.trim());
        if (ok) {
          $('fork-name-input').value = '';
          if ($('dlg-timelines') && $('dlg-timelines').open) $('dlg-timelines').close();
        } else {
          setModalError($('tl-modal-error'), state.lastCommandError || (state.lang === 'ru' ? 'Не удалось создать ветку.' : 'Failed to fork timeline.'));
        }
      } finally {
        setButtonLoading(btn, false);
      }
    });
  }
  if ($('btn-new-timeline')) $('btn-new-timeline').addEventListener('click', () => createTimeline());
  if ($('btn-diff-run')) $('btn-diff-run').addEventListener('click', () => runTimelineDiff());

  // Left & Right Sidebar shortcuts
  if ($('btn-view-cashflow')) $('btn-view-cashflow').addEventListener('click', () => switchCenterTab('money', 'cashflow'));
  if ($('btn-view-trajectory')) $('btn-view-trajectory').addEventListener('click', () => switchCenterTab('money', 'balance'));
  if ($('btn-view-markets')) $('btn-view-markets').addEventListener('click', () => switchCenterTab('money', 'markets'));
  if ($('btn-view-kinship')) $('btn-view-kinship').addEventListener('click', () => switchCenterTab('people', 'kinship'));

  if ($('demo-preset-select')) {
    $('demo-preset-select').addEventListener('change', (e) => startDemoPreset(e.target.value));
  }

  if ($('btn-toggle-log')) {
    $('btn-toggle-log').addEventListener('click', () => {
      switchCenterTab('story', state.activeTab === 'story' && state.storySub === 'book' ? 'chronicle' : 'book');
    });
  }
  if ($('btn-prev-chap')) {
    $('btn-prev-chap').addEventListener('click', () => {
      if (state.chapterIdx > 0) { state.chapterIdx--; renderBook(); }
    });
  }
  if ($('btn-next-chap')) {
    $('btn-next-chap').addEventListener('click', () => {
      if (state.book && state.book.chapters && state.chapterIdx < state.book.chapters.length - 1) { state.chapterIdx++; renderBook(); }
    });
  }
  if ($('memoir-voice')) {
    $('memoir-voice').addEventListener('change', async (e) => { state.memoirVoice = e.target.value; await refreshBook(); renderBook(); });
  }
  if ($('memoir-scope')) {
    $('memoir-scope').addEventListener('change', async (e) => { state.memoirScope = e.target.value; await refreshBook(); renderBook(); });
  }

  document.querySelectorAll('[data-chron-cat]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.chronFilter = btn.dataset.chronCat;
      renderChronicle((state.bundle && state.bundle.chronicle) || []);
    });
  });

  // Primary 5-group tab navigation + roving tabindex
  document.querySelectorAll('#primary-tablist .center-tab[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => switchCenterTab(btn.dataset.tab));
  });
  wireRovingTablist('primary-tablist', (btn) => switchCenterTab(btn.dataset.tab));

  // Sub-tab wiring for all 5 groups
  document.querySelectorAll('[data-story-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateStorySub(btn.dataset.storySub); renderAll(); });
  });
  document.querySelectorAll('[data-life-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateLifeSub(btn.dataset.lifeSub); renderAll(); });
  });
  document.querySelectorAll('[data-money-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateMoneySub(btn.dataset.moneySub); renderAll(); });
  });
  document.querySelectorAll('[data-world-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydrateWorldSub(btn.dataset.worldSub); renderAll(); });
  });
  document.querySelectorAll('[data-people-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { await hydratePeopleSub(btn.dataset.peopleSub); renderAll(); });
  });
  document.querySelectorAll('[data-legacy-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { state.legacySub = btn.dataset.legacySub; await hydratePeopleSub('legacy'); renderAll(); });
  });

  // Launch & Custom Birth Studio modal wiring
  document.querySelectorAll('[data-launch-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.launchMode = btn.dataset.launchTab;
      renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], {
        onResume: async (id) => { $('dlg-launch').close(); await import('./actions.js').then((m) => m.loadTimeline(id)); },
        onTogglePack: async (pid) => { await import('./actions.js').then((m) => m.togglePackID(pid)); },
        onStudioContextChange: async () => refreshStudioNamePool(),
      });
    });
  });
  let citySearchTimer = null;
  if ($('launch-city-search')) {
    $('launch-city-search').addEventListener('input', (e) => {
      clearTimeout(citySearchTimer);
      citySearchTimer = setTimeout(() => searchLaunchCities(e.target.value), 180);
    });
  }
  let previewTimer = null;
  const schedulePreviewRefresh = () => {
    clearTimeout(previewTimer);
    previewTimer = setTimeout(() => refreshStudioNamePool(), 140);
  };
  ['launch-bio-sex', 'launch-gender', 'launch-birth-era', 'launch-ethnicity', 'launch-religion', 'launch-age-input'].forEach((id) => {
    if ($(id)) $(id).addEventListener('change', schedulePreviewRefresh);
  });
  ['launch-given-en', 'launch-patronym-en', 'launch-surname1-en', 'launch-surname2-en'].forEach((id) => {
    if ($(id)) $(id).addEventListener('input', schedulePreviewRefresh);
  });
  if ($('btn-roll-given')) $('btn-roll-given').addEventListener('click', () => rollStudioName('given'));
  if ($('btn-roll-surname')) $('btn-roll-surname').addEventListener('click', () => rollStudioName('surname'));
  if ($('btn-roll-fullname')) $('btn-roll-fullname').addEventListener('click', () => rollStudioName('full'));
  if ($('btn-studio-wildcard')) $('btn-studio-wildcard').addEventListener('click', () => triggerWildcardRoll());
  if ($('btn-studio-preset-save')) $('btn-studio-preset-save').addEventListener('click', () => saveStudioPreset());
  if ($('btn-studio-preset-delete')) $('btn-studio-preset-delete').addEventListener('click', () => deleteStudioPreset());
  if ($('studio-preset-select')) {
    $('studio-preset-select').addEventListener('change', (e) => selectStudioPreset(e.target.value));
  }
  if ($('launch-studio-mode')) {
    $('launch-studio-mode').addEventListener('change', () => renderStudioAttributeSummary());
  }
  ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => {
    if ($(`launch-attr-${k}`)) {
      $(`launch-attr-${k}`).addEventListener('input', () => {
        if ($('launch-studio-mode') && !$('launch-studio-mode').value) {
          $('launch-studio-mode').value = 'custom';
        }
        renderStudioAttributeSummary();
      });
    }
  });
  if ($('btn-studio-attrs-reset')) {
    $('btn-studio-attrs-reset').addEventListener('click', () => {
      ['int', 'phy', 'cha', 'wil', 'luk'].forEach((k) => { if ($(`launch-attr-${k}`)) $(`launch-attr-${k}`).value = '10'; });
      renderStudioAttributeSummary();
    });
  }
  if ($('btn-launch-reroll')) {
    $('btn-launch-reroll').addEventListener('click', () => {
      if ($('launch-seed-input')) $('launch-seed-input').value = String(Math.floor(Math.random() * 900000000) + 100000000);
    });
  }
  if ($('btn-launch-begin')) $('btn-launch-begin').addEventListener('click', () => submitLaunchNewWorld());
  if ($('btn-launch-weekly')) {
    $('btn-launch-weekly').addEventListener('click', async () => {
      const ok = await startChallenge('');
      if (ok && $('dlg-launch') && $('dlg-launch').open) $('dlg-launch').close();
    });
  }
  if ($('btn-launch-code')) {
    $('btn-launch-code').addEventListener('click', async () => {
      const code = (($('launch-code-input') && $('launch-code-input').value) || '').trim();
      if (!code) { showToast(state.lang === 'ru' ? 'Введите код испытания BS25-…' : 'Enter a BS25-… challenge code first.', true); return; }
      const ok = await startChallenge(code);
      if (ok && $('dlg-launch') && $('dlg-launch').open) $('dlg-launch').close();
    });
  }
  if ($('btn-packs-validate')) $('btn-packs-validate').addEventListener('click', () => validateAllPacks());
  if ($('btn-replay-export')) $('btn-replay-export').addEventListener('click', () => exportActiveReplay());
  if ($('btn-replay-verify')) {
    $('btn-replay-verify').addEventListener('click', () => {
      const raw = (($('replay-json-input') && $('replay-json-input').value) || '').trim();
      if (!raw) { showToast(state.lang === 'ru' ? 'Вставьте или загрузите файл повтора (JSON).' : 'Paste or load a replay.json file first.', true); return; }
      verifyReplayJSON(raw);
    });
  }
  if ($('replay-file-input')) {
    $('replay-file-input').addEventListener('change', async (e) => {
      const file = e.target.files && e.target.files[0];
      if (!file) return;
      const text = await file.text();
      if ($('replay-json-input')) $('replay-json-input').value = text;
      await verifyReplayJSON(text);
    });
  }
  if ($('btn-tools-export-md')) $('btn-tools-export-md').addEventListener('click', () => $('btn-export-md').click());
  if ($('btn-tools-export-json')) $('btn-tools-export-json').addEventListener('click', () => $('btn-export-json').click());
  if ($('btn-tools-licenses')) $('btn-tools-licenses').addEventListener('click', () => loadBundledLicenses());

  // Monthly Focus buttons in Left Sidebar
  document.querySelectorAll('.focus-pill').forEach((btn) => {
    btn.addEventListener('click', () => applyCommand('set_focus', { focus: btn.dataset.focus }));
  });
  document.querySelectorAll('[data-close]').forEach((btn) => {
    btn.addEventListener('click', () => $(btn.dataset.close).close());
  });

  // Actions Command Palette wiring (UP-09 / UP-52)
  if ($('cmd-search')) $('cmd-search').addEventListener('input', (e) => renderCommandCatalog(e.target.value, previewSelectedCommand));
  if ($('btn-cmd-toggle-locked')) {
    $('btn-cmd-toggle-locked').addEventListener('click', () => {
      state.actionsHubShowLocked = !state.actionsHubShowLocked;
      renderCommandCatalog(($('cmd-search') && $('cmd-search').value) || '', previewSelectedCommand);
    });
  }
  if ($('btn-cmd-apply')) {
    $('btn-cmd-apply').addEventListener('click', async () => {
      const item = state.selectedHubItem;
      if (item && !item.cmdType && item.intentId) {
        await handleIntentAction(item.intentId);
        return;
      }
      if (!state.selectedCmd || state.selectedCmdValid === false) return;
      const payload = (state.selectedCmdPayload && typeof state.selectedCmdPayload === 'object')
        ? state.selectedCmdPayload
        : {};
      const btn = $('btn-cmd-apply');
      setButtonLoading(btn, true);
      try {
        const ok = await applyCommand(state.selectedCmd, payload);
        if (ok) {
          await refreshActionsHub();
          renderCommandCatalog(($('cmd-search') && $('cmd-search').value) || '', previewSelectedCommand);
          $('dlg-actions').close();
        }
      } finally {
        setButtonLoading(btn, false);
      }
    });
  }

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', () => {
      audioEngine.setVisibilityHidden(document.visibilityState === 'hidden');
    });
  }

  // Global keyboard shortcuts — Canonical Typed Registry (ADR-0005 / UP-08, layout-independent via e.code!)
  document.addEventListener('keydown', (e) => {
    if (e.defaultPrevented) return;
    const intrDlg = $('dlg-interrupt');
    if (intrDlg && intrDlg.open) {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      let digit = '';
      if (e.key >= '1' && e.key <= '9') digit = e.key;
      else if (e.code && e.code.startsWith('Digit') && e.code.length === 6) digit = e.code[5];
      if (digit >= '1' && digit <= '9') {
        const btn = intrDlg.querySelector(`[data-choice-idx="${digit}"]`);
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
    const openDlg = document.querySelector('dialog[open]');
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
    if (openDlg && openDlg.id === 'dlg-actions' && matchShortcutEvent('actions_execute', e) && (!e.target || !['BUTTON', 'SELECT', 'TEXTAREA'].includes(e.target.tagName))) {
      const applyBtn = $('btn-cmd-apply');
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
    if (shouldIgnoreGlobalShortcut(e.target && e.target.tagName, Boolean(openDlg) || state.mainMenuOpen)) return;

    if (matchShortcutEvent('toggle_play', e)) {
      e.preventDefault();
      if (document.activeElement && document.activeElement.tagName === 'BUTTON') {
        document.activeElement.blur();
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

function initSubNavOverflow() {
  if (typeof document === 'undefined' || typeof document.querySelectorAll !== 'function') return;
  const wraps = document.querySelectorAll('.sub-nav-wrap');
  wraps.forEach((wrap) => {
    const nav = wrap.querySelector && wrap.querySelector('.sub-nav');
    if (!nav) return;
    const sync = () => {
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
bootstrap().catch((e) => showToast(`${state.lang === 'ru' ? 'Ошибка подключения' : 'Connection failed'}: ${formatRPCError(e, state.lang)}`, true));
