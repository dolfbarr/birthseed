/* Command Dispatch, Planned Queue, Interrupts, Timelines, Prefs & Tab Switching */

import {
  state,
  $,
  showToast,
  clearToasts,
  resetTimelineCaches,
  pushNotification,
  updateNotificationBadge,
  setTheme,
  markTabsDirty,
  recordTrajectoryPoint,
  applyFontScale,
} from '../state.js';
import {
  safeBigInt,
  uuidKey,
  formatRPCError,
} from '../format.js';
import { audioEngine } from '../audio_engine.js';
import { evaluateCoachingTip } from '../tutorial.js';
import { updateDesktopChromeLang } from '../desktop_chrome.js';
import { rpc } from '../rpc.js';
import { humanizeEnum } from '../i18n_ui.js';
import { renderPlannedQueue } from './chrome_l10n.js';
import {
  renderInterrupts,
  openEducationEnrollModal,
  openPropertyBuyModal,
} from '../render_center.js';
import {
  renderTimelines,
  renderTimelineDiff,
  renderDynamicSettingsOptions,
  renderStructuredPreview,
  renderShortcutsHelpModal,
  renderCommandCatalog,
  renderNotificationsDrawer,
} from '../render_panels.js';
import {
  isPanelUnlocked,
  markPanelsSeen,
  isSeqError,
  stopAutoPlay,
  startAutoPlay,
} from './visibility_playback.js';
import { actionsBus, closeMainMenu, registerActions } from './bus.js';
import {
  safeRPC,
  refreshBundle,
  resync,
  hydrateActiveTab,
  hydrateLifeSub,
} from './hydration.js';

export async function previewSelectedCommand() {
  if (!state.selectedCmd) return;
  const payload = (state.selectedCmdPayload && typeof state.selectedCmdPayload === 'object')
    ? state.selectedCmdPayload
    : {};
  try {
    const prev = await rpc('sim.preview', { lang: state.lang, type: state.selectedCmd, payload });
    renderStructuredPreview(prev);
  } catch (e) {
    renderStructuredPreview({ valid: false, error_text: formatRPCError(e, state.lang) });
  }
}

// ZERO instantaneous gameplay actions (v3.2.1): ONLY meta/control/interrupt commands execute immediately;
// EVERY gameplay/world-mutating command routes through sim.queue_action (both paused and playing).
const IMMEDIATE_META_COMMANDS = new Set([
  'resolve_interrupt',
  'toggle_autopilot',
  'set_focus',
  'set_cadence',
  'pass_to_heir',
  'switch_actor',
  'toggle_star_chronicle',
  'add_journal_note',
  'pin_memory_anchor',
  'set_nickname_epitaph',
  'pin_opportunity',
  '__save_prefs__',
]);

export async function queuePlannedAction(type, payload, opts = {}) {
  state.lastCommandError = '';
  try {
    const res = await rpc('sim.queue_action', {
      type,
      payload,
      lang: state.lang,
    });
    if (state.bundle && Array.isArray(res && res.planned_actions)) {
      state.bundle.planned_actions = res.planned_actions;
    }
    if (state.bundle && Array.isArray(res && res.active_processes)) {
      state.bundle.active_processes = res.active_processes;
    }
    renderPlannedQueue((state.bundle && state.bundle.planned_actions) || [], {
      onCancel: (id) => cancelQueuedAction(id),
    });
    const title = (res && res.planned_action && res.planned_action.title)
      || humanizeEnum(String(type || '').replace(/^modern:(?:cmd:)?/, ''));
    if (!opts.silentSuccessToast) {
      showToast(`${state.lang === 'ru' ? 'Запланировано' : 'Planned'}: ${title}`, false, 'info');
    }
    if (!opts.skipRefresh) {
      await refreshBundle();
    }
    return true;
  } catch (e) {
    // Graceful fallback for older servers or unit-test mocks that do not implement sim.queue_action
    if (e && (e.code === -32601 || /unknown method|not found/i.test(String(e.message || '')))) {
      return null;
    }
    const errMsg = formatRPCError(e, state.lang);
    state.lastCommandError = errMsg;
    if (!opts.silentToast) showToast(errMsg, true);
    return false;
  }
}

export async function cancelQueuedAction(id) {
  const targetId = String(id || '').trim();
  if (!targetId) return false;
  try {
    const res = await rpc('sim.cancel_queued_action', {
      id: targetId,
      lang: state.lang,
    });
    if (state.bundle && Array.isArray(res && res.planned_actions)) {
      state.bundle.planned_actions = res.planned_actions;
    }
    renderPlannedQueue((state.bundle && state.bundle.planned_actions) || [], {
      onCancel: (qid) => cancelQueuedAction(qid),
    });
    showToast(state.lang === 'ru' ? 'Запланированное действие отменено.' : 'Planned action cancelled.', false, 'info');
    await refreshBundle();
    return true;
  } catch (e) {
    const errMsg = formatRPCError(e, state.lang);
    state.lastCommandError = errMsg;
    showToast(errMsg, true);
    return false;
  }
}

// UP-67: High-Signal Notifications — applyCommand() is SILENT by default!
// Surfaces toast + Notification History entry only on server res.notice, explicit opts.notify, or errors.
export async function applyCommand(type, payload, opts = {}) {
  state.lastCommandError = '';
  if (type === '__save_prefs__') {
    await savePrefs(payload || {});
    actionsBus.renderAll({ forceCenter: true });
    return true;
  }
  const isImmediate = Boolean(
    opts.immediate === true
    || IMMEDIATE_META_COMMANDS.has(type)
    || String(type || '').startsWith('sandbox_'),
  );
  if (opts.queue === true || !isImmediate) {
    const queued = await queuePlannedAction(type, payload, opts);
    if (queued !== null) return queued;
  }
  const sendOnce = () => rpc('sim.apply', {
    timeline_id: state.timelineId,
    expected_seq: state.headSeq,
    idempotency_key: uuidKey(),
    type,
    payload,
  });
  try {
    let res;
    try {
      res = await sendOnce();
    } catch (e) {
      if (isSeqError(e)) {
        await resync();
        res = await sendOnce();
      } else {
        throw e;
      }
    }
    if (res && res.ok === false) {
      const errMsg = (res.error_text && String(res.error_text)) || (state.lang === 'ru' ? 'Не удалось выполнить действие.' : 'Action could not be completed.');
      state.lastCommandError = errMsg;
      if (!opts.silentToast) showToast(errMsg, true);
      return false;
    }
    state.headSeq = res.new_seq ?? res.head_seq ?? state.headSeq;
    markTabsDirty();
    if (!opts.skipRefresh) {
      await refreshBundle();
    }
    const noticeTxt = res && res.notice && res.notice.text;
    if (noticeTxt && !opts.silentToast) {
      showToast(noticeTxt, false, 'info');
    } else if (opts.notify && !opts.silentToast) {
      const cmdObj = (state.commands || []).find((c) => c.type === type);
      const label = (cmdObj && cmdObj.title) || type.replace(/^modern:cmd:/, '').replace(/_/g, ' ');
      showToast(`${state.lang === 'ru' ? 'Выполнено' : 'Done'}: ${label}`, false, 'info');
    }
    return true;
  } catch (e) {
    const errMsg = formatRPCError(e, state.lang);
    state.lastCommandError = errMsg;
    if (!opts.silentToast) showToast(errMsg, true);
    return false;
  }
}

export async function refreshEducationOptions(nextDraft = {}) {
  state.eduDraft = { ...(state.eduDraft || {}), ...nextDraft };
  const eduParams = {
    lang: state.lang,
    target_country_iso3: state.eduDraft.targetISO3 || '',
    degree_tier: state.eduDraft.degreeTier || '',
    major_id: state.eduDraft.majorId || '',
  };
  const edu = await safeRPC('query.education', eduParams);
  if (edu) state.domainViews.education = edu;
  actionsBus.renderAll();
}

export async function refreshPropertyQuote(nextDraft = {}) {
  state.propQuoteDraft = { ...(state.propQuoteDraft || {}), ...nextDraft };
  const pq = state.propQuoteDraft;
  const quote = await safeRPC('query.property_quote', {
    lang: state.lang,
    city_id: pq.cityId || '',
    city_def_id: pq.cityDefId || '',
    property_class: pq.propClass || 'residential',
    property_tier: pq.propTier || 'apartment_1br',
    rate_type: pq.rateType || 'fixed',
    term_months: Number(pq.termMonths || 360),
    use_mode: pq.useMode || 'primary',
    joint_with_spouse: Boolean(pq.jointSpouse),
    distressed: Boolean(pq.distressed),
  });
  state.propQuoteData = quote;
  actionsBus.renderAll();
}

export function minimizeInterrupt() {
  const intrs = (state.bundle && state.bundle.interrupts) || [];
  if (!intrs.length) return;
  state.minimizedInterruptId = intrs[0].id || '__active__';
  const dlg = $('dlg-interrupt');
  if (dlg && dlg.open) dlg.close();
  renderInterrupts(intrs, resolveInterrupt, (name) => forkActive(name));
  updateNotificationBadge();
  if ($('notif-drawer') && !$('notif-drawer').classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: actionsBus.handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
}

export function reopenInterrupt() {
  state.minimizedInterruptId = '';
  const intrs = (state.bundle && state.bundle.interrupts) || [];
  renderInterrupts(intrs, resolveInterrupt, (name) => forkActive(name));
  updateNotificationBadge();
  if ($('notif-drawer') && !$('notif-drawer').classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: actionsBus.handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
}

let resolveInterruptInFlight = false;

export async function resolveInterrupt(intrId, choiceId) {
  if (resolveInterruptInFlight) return;
  resolveInterruptInFlight = true;
  try {
    const shouldResume = Boolean(state.resumePlayAfterInterrupt);
    const ok = await applyCommand('resolve_interrupt', { interrupt_id: intrId, choice_id: choiceId }, { silentToast: true });
    if (!ok) return;
    state.minimizedInterruptId = '';
    state.autopilotPaused = false;
    state.autopilotPausedByInterrupt = false;
    const stillPending = state.bundle && state.bundle.interrupts && state.bundle.interrupts.length > 0;
    const alive = !state.bundle || !state.bundle.overview || state.bundle.overview.alive !== false;
    if (shouldResume && !stillPending && alive) {
      state.resumePlayAfterInterrupt = false;
      startAutoPlay();
    }
  } finally {
    resolveInterruptInFlight = false;
  }
}

export async function advanceTicks(ticks) {
  const count = Math.max(1, Number(ticks || 1));
  if (count > 1) {
    // PT-46: Multi-month step (+3m) runs real live 1-month ticks sequentially so zero silent jumps remain!
    for (let i = 0; i < count; i += 1) {
      const ok = await advanceTicks(1);
      if (!ok) return false;
      const ov = (state.bundle && state.bundle.overview) || {};
      if (ov.alive === false) return true;
      if (!state.autopilotEnabled && state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0) {
        return true;
      }
      if (state.autopilotPaused) return true;
    }
    return true;
  }

  if (state.advanceInFlight) return false;
  // If Autopilot was paused by a non-interrupt milestone, explicitly acknowledge & clear the pause
  // so clicking Start or +1m resumes cleanly instead of spinning at 0 ticks forever.
  if (state.autopilotEnabled && state.autopilotPaused && !state.autopilotPausedByInterrupt) {
    await applyCommand('toggle_autopilot', { resume_after_pause: true }, { silentToast: true });
    state.autopilotPaused = false;
  }
  state.advanceInFlight = true;
  const sendOnce = () => rpc('sim.advance', {
    timeline_id: state.timelineId,
    expected_seq: state.headSeq,
    idempotency_key: uuidKey(),
    ticks: 1,
  });
  try {
    let delta;
    try {
      delta = await sendOnce();
    } catch (e) {
      if (isSeqError(e)) {
        await resync();
        delta = await sendOnce();
      } else {
        throw e;
      }
    }
    state.headSeq = delta.to_seq ?? state.headSeq;
    recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
    markTabsDirty();
    const wasPlaying = state.playing;
    if (delta.paused_by_milestone) {
      state.autopilotPaused = true;
      state.autopilotPausedByInterrupt = Boolean(delta.paused_by_interrupt);
      if (wasPlaying) {
        if (delta.paused_by_interrupt) state.resumePlayAfterInterrupt = true;
        stopAutoPlay(Boolean(delta.paused_by_interrupt));
      }
    } else if (delta.paused_by_interrupt && !state.autopilotEnabled) {
      if (wasPlaying) {
        state.resumePlayAfterInterrupt = true;
        stopAutoPlay(true);
      }
    } else {
      state.autopilotPaused = false;
      state.autopilotPausedByInterrupt = false;
    }
    await refreshBundle();
    if (delta.paused_by_milestone && delta.paused_reason) {
      showToast(`${state.lang === 'ru' ? 'Веха' : 'Milestone'}: ${delta.paused_reason}`, false, 'milestone');
    }
    return true;
  } catch (e) {
    if (e && (e.code === -32005 || /interrupt pending/i.test(String(e.message || '')))) {
      const wasPlaying = state.playing;
      if (wasPlaying) state.resumePlayAfterInterrupt = true;
      stopAutoPlay(wasPlaying);
      await refreshBundle();
      reopenInterrupt();
      return false;
    }
    stopAutoPlay(false);
    const errMsg = formatRPCError(e, state.lang);
    state.lastCommandError = errMsg;
    showToast(errMsg, true);
    return false;
  } finally {
    state.advanceInFlight = false;
  }
}

export async function loadTimeline(id) {
  try {
    stopAutoPlay(false);
    const res = await rpc('timeline.load', { timeline_id: id });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    const dlg = $('dlg-timelines');
    if (dlg && dlg.open) dlg.close();
    const slDlg = $('dlg-save-load');
    if (slDlg && slDlg.open) slDlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function runTimelineDiff() {
  const a = $('diff-branch-a') && $('diff-branch-a').value;
  const b = $('diff-branch-b') && $('diff-branch-b').value;
  if (!a || !b) return;
  try {
    const diff = await rpc('timeline.diff', { branch_a_id: a, branch_b_id: b, lang: state.lang });
    renderTimelineDiff(diff);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function forkActive(name) {
  try {
    const res = await rpc('timeline.fork', { name: name || '' });
    if (res && res.id) {
      state.timelineId = res.id;
      if (res.head_seq !== undefined) state.headSeq = res.head_seq;
    }
    await refreshBundle();
    return true;
  } catch (e) {
    const msg = formatRPCError(e, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export async function createTimeline() {
  const name = ($('new-name-input') && $('new-name-input').value.trim()) || '';
  const sc = ($('new-scenario-select') && $('new-scenario-select').value) || '';
  const launch = sc ? { mode: 'scenario', scenario_id: sc } : { mode: 'random_birth' };
  try {
    stopAutoPlay(false);
    const res = await rpc('timeline.create', { name, launch });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    const dlg = $('dlg-timelines');
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function startDemoPreset(presetSlug) {
  const map = {
    age35: { mode: 'custom_birth', quick_start_preset: 'age35_mid_family', label: 'Age 35 · Mid-Career & Family' },
    age25: { mode: 'custom_birth', quick_start_preset: 'age25_early_career', label: 'Age 25 · Early Career' },
    age18: { mode: 'custom_birth', quick_start_preset: 'age18_uni_trade', label: 'Age 18 · University' },
    birth: { mode: 'random_birth', quick_start_preset: '', label: 'Age 0 · Classic Birth' },
  };
  const cfg = map[presetSlug] || map.age35;
  try {
    stopAutoPlay(false);
    const res = await rpc('timeline.create', {
      name: cfg.label,
      launch: { mode: cfg.mode, quick_start_preset: cfg.quick_start_preset },
    });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function refreshWeeklyChallenge() {
  try {
    const wk = await rpc('challenge.weekly', {});
    const info = $('weekly-challenge-info');
    if (info && wk) info.textContent = `${wk.week_id} · ${wk.title} · ${state.lang === 'ru' ? 'Код' : 'Code'}: ${wk.code}`;
  } catch { /* ignore */ }
}

export async function startChallenge(code = '') {
  try {
    stopAutoPlay(false);
    const res = await rpc('challenge.start', code ? { code } : {});
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    const dlg = $('dlg-timelines');
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
    return true;
  } catch (e) {
    const msg = formatRPCError(e, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export function applyContentFilterUI() {
  const isClassroom = state.contentFilter === 'classroom';
  const crimeBtn = document.querySelector('[data-people-sub="crime"]');
  if (crimeBtn) crimeBtn.classList.toggle('hidden', isClassroom);
  if (isClassroom && state.activeTab === 'people' && state.peopleSub === 'crime') {
    state.peopleSub = 'kinship';
  }
}

export async function savePrefs(next) {
  try {
    const prevLang = state.lang;
    const prefs = await rpc('session.set_prefs', next);
    state.lang = prefs.lang || state.lang;
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.lang = state.lang;
    }
    if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.setLang === 'function') {
      window.birthseedDesktop.setLang(state.lang);
    }
    state.displayCurrency = prefs.display_currency || state.displayCurrency;
    const validBases = ['nominal', 'real_2026', 'ppp_2026'];
    if (prefs.display_price_basis && validBases.includes(prefs.display_price_basis)) {
      state.displayPriceBasis = prefs.display_price_basis;
    }
    state.units = prefs.units || state.units;
    state.contentFilter = prefs.content_filter || state.contentFilter || 'standard';
    if (typeof prefs.leave_out_frightening_scenes === 'boolean') state.leaveOutFrightening = prefs.leave_out_frightening_scenes;
    if (typeof prefs.pause_and_reflect === 'boolean') state.pauseAndReflect = prefs.pause_and_reflect;
    if (prefs.auto_invest_mode) state.autoInvestMode = prefs.auto_invest_mode;
    if (prefs.auto_invest_basis) state.autoInvestBasis = prefs.auto_invest_basis;
    if (prefs.auto_invest_pct) state.autoInvestPct = prefs.auto_invest_pct;
    if (prefs.auto_invest_reserve_months) state.autoInvestReserveMonths = prefs.auto_invest_reserve_months;
    if (prefs.default_cadence) state.defaultCadence = prefs.default_cadence;
    if (prefs.storyteller_preset) state.storytellerPreset = prefs.storyteller_preset;
    if (prefs.pronoun_policy) state.pronounPolicy = prefs.pronoun_policy;
    if (prefs.autopilot_preset) state.autopilotPreset = prefs.autopilot_preset;
    if (prefs.autopilot_milestones && typeof prefs.autopilot_milestones === 'object') {
      state.autopilotMilestones = { ...state.autopilotMilestones, ...prefs.autopilot_milestones };
    }
    if (typeof prefs.hide_decision_cards_auto === 'boolean') state.hideDecisionCardsAuto = prefs.hide_decision_cards_auto;
    if (prefs.default_play_speed) state.playSpeed = prefs.default_play_speed;
    if (prefs.break_reminder_minutes !== undefined) state.breakReminderMinutes = prefs.break_reminder_minutes;
    if (prefs.font_scale) applyFontScale(prefs.font_scale);
    if (typeof prefs.tutorial_completed === 'boolean') state.tutorialCompleted = prefs.tutorial_completed;
    if (typeof prefs.tutorial_hints_enabled === 'boolean') state.tutorialHintsEnabled = prefs.tutorial_hints_enabled;
    if (typeof prefs.audio_enabled === 'boolean') state.audioEnabled = prefs.audio_enabled;
    if (typeof prefs.master_volume === 'number') state.masterVolume = prefs.master_volume;
    if (typeof prefs.music_volume === 'number') state.musicVolume = prefs.music_volume;
    if (typeof prefs.sfx_volume === 'number') state.sfxVolume = prefs.sfx_volume;
    audioEngine.setConfig({
      enabled: state.audioEnabled,
      masterVolume: state.masterVolume,
      musicVolume: state.musicVolume,
      sfxVolume: state.sfxVolume,
      playSpeed: state.playSpeed,
    });
    applyContentFilterUI();
    setTheme(prefs.theme || state.theme);
    if (state.lang !== prevLang) {
      await actionsBus.refreshLocaleCatalog();
      await actionsBus.refreshActionsHub();
      renderCommandCatalog(($('cmd-search') && $('cmd-search').value) || '', previewSelectedCommand);
    }
    await resync();
    return true;
  } catch (e) {
    const msg = formatRPCError(e, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

const LEGACY_TAB_MAP = {
  book: ['story', 'book'],
  chronicle: ['story', 'chronicle'],
  markets: ['money', 'markets'],
  world: ['world', 'map'],
  life: ['life', 'profile'],
  capital: ['money', 'fo'],
  power: ['people', 'secrets'],
  planners: ['world', 'planners'],
  legacy: ['people', 'legacy'],
};

export function switchCenterTab(tab, subOverride = '') {
  let targetTab = tab;
  let sub = subOverride;
  if (LEGACY_TAB_MAP[tab]) {
    [targetTab, sub] = LEGACY_TAB_MAP[tab];
    if (subOverride) sub = subOverride;
  }
  if (targetTab === 'people' && sub === 'items') {
    targetTab = 'money';
    sub = 'items';
  }
  if (!['story', 'life', 'money', 'world', 'people'].includes(targetTab)) targetTab = 'story';
  state.activeTab = targetTab;
  if (sub) {
    if (targetTab === 'story') state.storySub = sub;
    else if (targetTab === 'life') state.lifeSub = sub;
    else if (targetTab === 'money') state.moneySub = sub;
    else if (targetTab === 'world') state.worldSub = sub;
    else if (targetTab === 'people') state.peopleSub = sub;
  }
  document.querySelectorAll('#primary-tablist .center-tab').forEach((b) => {
    const on = b.dataset.tab === targetTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
    b.setAttribute('tabindex', on ? '0' : '-1');
  });
  ['story', 'life', 'money', 'world', 'people'].forEach((k) => {
    const p = $(`panel-${k}`);
    if (p) p.classList.toggle('hidden', k !== targetTab);
  });
  const activePanel = $(`panel-${targetTab}`);
  if (activePanel && typeof activePanel.querySelector === 'function') {
    const activePill = activePanel.querySelector('.sub-nav .sub-pill.active');
    if (activePill && typeof activePill.scrollIntoView === 'function') {
      try { activePill.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' }); } catch { /* ignore */ }
    }
    const navWrap = activePanel.querySelector('.sub-nav-wrap');
    const navEl = navWrap && typeof navWrap.querySelector === 'function' ? navWrap.querySelector('.sub-nav') : null;
    if (navWrap && navEl && navWrap.classList) {
      const left = Number(navEl.scrollLeft || 0);
      const cw = Number(navEl.clientWidth || 0);
      const sw = Number(navEl.scrollWidth || 0);
      navWrap.classList.toggle('has-overflow-left', left > 2);
      navWrap.classList.toggle('has-overflow-right', sw > cw + 2 && left + cw < sw - 2);
    }
  }
  hydrateActiveTab().then(() => actionsBus.renderAll());
}

registerActions({
  advanceTicks,
  applyCommand,
  reopenInterrupt,
  resolveInterrupt,
  forkActive,
  savePrefs,
});
