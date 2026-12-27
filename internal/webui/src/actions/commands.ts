/* Command Dispatch, Planned Queue, Interrupts, Timelines, Prefs & Tab Switching */

import {
  state,
  $,
  showToast,
  resetTimelineCaches,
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
import { rpc } from '../rpc.js';
import { humanizeEnum } from '../i18n_ui.js';
import { renderPlannedQueue } from './chrome_l10n.js';
import { renderInterrupts } from '../render_center.js';
import {
  renderTimelineDiff,
  renderStructuredPreview,
  renderCommandCatalog,
  renderNotificationsDrawer,
} from '../render_panels.js';
import {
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
} from './hydration.js';
import type { ActionPreviewLike } from '../types/app.js';
import type {
  ActionsStateExt,
  AdvanceDeltaResponse,
  ApplyCommandOptions,
  ApplyCommandResponse,
  DomainViewStore,
  EduDraftUpdate,
  ErrorLikeInput,
  PropQuoteDraftUpdate,
  QueueActionResponse,
  TimelineMutationResponse,
  WeeklySummaryData,
} from '../types/actions.js';
import type {
  SessionPrefsDTO,
  TimelineDiffWireDTO,
} from '../../../../sdk/ts/birthseed-wire.d.ts';

const extState = (): ActionsStateExt => state as ActionsStateExt;
const domainViews = (): DomainViewStore => state.domainViews as DomainViewStore;

export async function previewSelectedCommand(): Promise<void> {
  if (!state.selectedCmd) return;
  const rawPayload = extState().selectedCmdPayload;
  const payload = (rawPayload && typeof rawPayload === 'object') ? rawPayload : {};
  try {
    const prev = await rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: state.selectedCmd, payload });
    renderStructuredPreview(prev);
  } catch (e: unknown) {
    renderStructuredPreview({ valid: false, error_text: formatRPCError(e as ErrorLikeInput, state.lang) });
  }
}

// ZERO instantaneous gameplay actions (v3.2.1): ONLY meta/control/interrupt commands execute immediately;
// EVERY gameplay/world-mutating command routes through sim.queue_action (both paused and playing).
const IMMEDIATE_META_COMMANDS = new Set<string>([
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

export async function queuePlannedAction(
  type: string,
  payload: Record<string, unknown> | undefined,
  opts: ApplyCommandOptions = {},
): Promise<boolean | null> {
  state.lastCommandError = '';
  try {
    const res = await rpc<QueueActionResponse>('sim.queue_action', {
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
  } catch (e: unknown) {
    // Graceful fallback for older servers or unit-test mocks that do not implement sim.queue_action
    const errObj = (e && typeof e === 'object') ? (e as { code?: unknown; message?: unknown }) : null;
    if (errObj && (errObj.code === -32601 || /unknown method|not found/i.test(String(errObj.message || '')))) {
      return null;
    }
    const errMsg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = errMsg;
    if (!opts.silentToast) showToast(errMsg, true);
    return false;
  }
}

export async function cancelQueuedAction(id: string): Promise<boolean> {
  const targetId = String(id || '').trim();
  if (!targetId) return false;
  try {
    const res = await rpc<QueueActionResponse>('sim.cancel_queued_action', {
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
  } catch (e: unknown) {
    const errMsg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = errMsg;
    showToast(errMsg, true);
    return false;
  }
}

// UP-67: High-Signal Notifications — applyCommand() is SILENT by default!
// Surfaces toast + Notification History entry only on server res.notice, explicit opts.notify, or errors.
export async function applyCommand(
  type: string,
  payload?: Record<string, unknown>,
  opts: ApplyCommandOptions = {},
): Promise<boolean> {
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
  const sendOnce = (): Promise<ApplyCommandResponse> => rpc<ApplyCommandResponse>('sim.apply', {
    timeline_id: state.timelineId,
    expected_seq: state.headSeq,
    idempotency_key: uuidKey(),
    type,
    payload,
  });
  try {
    let res: ApplyCommandResponse;
    try {
      res = await sendOnce();
    } catch (e: unknown) {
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
  } catch (e: unknown) {
    const errMsg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = errMsg;
    if (!opts.silentToast) showToast(errMsg, true);
    return false;
  }
}

export async function refreshEducationOptions(nextDraft: EduDraftUpdate = {}): Promise<void> {
  state.eduDraft = { ...(state.eduDraft || {}), ...nextDraft };
  const eduParams = {
    lang: state.lang,
    target_country_iso3: state.eduDraft.targetISO3 || '',
    degree_tier: state.eduDraft.degreeTier || '',
    major_id: state.eduDraft.majorId || '',
  };
  const edu = await safeRPC('query.education', eduParams);
  if (edu) domainViews().education = edu;
  actionsBus.renderAll();
}

export async function refreshPropertyQuote(nextDraft: PropQuoteDraftUpdate = {}): Promise<void> {
  state.propQuoteDraft = { ...(state.propQuoteDraft || {}), ...nextDraft };
  const pq = state.propQuoteDraft;
  const quote = await safeRPC<Record<string, unknown>>('query.property_quote', {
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

export function minimizeInterrupt(): void {
  const intrs = (state.bundle && state.bundle.interrupts) || [];
  if (!intrs.length) return;
  state.minimizedInterruptId = intrs[0].id || '__active__';
  const dlg = $('dlg-interrupt') as HTMLDialogElement | null;
  if (dlg && dlg.open) dlg.close();
  renderInterrupts(intrs, resolveInterrupt, (name) => forkActive(name));
  updateNotificationBadge();
  const drawer = $('notif-drawer');
  if (drawer && !drawer.classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: (act, oppId) => actionsBus.handleOpportunityAction(act, oppId),
      onReopenDecision: reopenInterrupt,
    });
  }
}

export function reopenInterrupt(): void {
  state.minimizedInterruptId = '';
  const intrs = (state.bundle && state.bundle.interrupts) || [];
  renderInterrupts(intrs, resolveInterrupt, (name) => forkActive(name));
  updateNotificationBadge();
  const drawer = $('notif-drawer');
  if (drawer && !drawer.classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: (act, oppId) => actionsBus.handleOpportunityAction(act, oppId),
      onReopenDecision: reopenInterrupt,
    });
  }
}

let resolveInterruptInFlight = false;

export async function resolveInterrupt(intrId: string, choiceId: string): Promise<void> {
  if (resolveInterruptInFlight) return;
  resolveInterruptInFlight = true;
  try {
    const shouldResume = Boolean(state.resumePlayAfterInterrupt);
    const ok = await applyCommand('resolve_interrupt', { interrupt_id: intrId, choice_id: choiceId }, { silentToast: true });
    if (!ok) return;
    state.minimizedInterruptId = '';
    state.autopilotPaused = false;
    state.autopilotPausedByInterrupt = false;
    const stillPending = Boolean(state.bundle && state.bundle.interrupts && state.bundle.interrupts.length > 0);
    const alive = !state.bundle || !state.bundle.overview || state.bundle.overview.alive !== false;
    if (shouldResume && !stillPending && alive) {
      state.resumePlayAfterInterrupt = false;
      startAutoPlay();
    }
  } finally {
    resolveInterruptInFlight = false;
  }
}

export async function advanceTicks(ticks: number | string): Promise<boolean> {
  const count = Math.max(1, Number(ticks || 1));
  if (count > 1) {
    // PT-46: Multi-month step (+3m) runs real live 1-month ticks sequentially so zero silent jumps remain!
    for (let i = 0; i < count; i += 1) {
      const ok = await advanceTicks(1);
      if (!ok) return false;
      const ov = (state.bundle && state.bundle.overview) || null;
      if (ov && ov.alive === false) return true;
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
  const sendOnce = (): Promise<AdvanceDeltaResponse> => rpc<AdvanceDeltaResponse>('sim.advance', {
    timeline_id: state.timelineId,
    expected_seq: state.headSeq,
    idempotency_key: uuidKey(),
    ticks: 1,
  });
  try {
    let delta: AdvanceDeltaResponse;
    try {
      delta = await sendOnce();
    } catch (e: unknown) {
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
  } catch (e: unknown) {
    const errObj = (e && typeof e === 'object') ? (e as { code?: unknown; message?: unknown }) : null;
    if (errObj && (errObj.code === -32005 || /interrupt pending/i.test(String(errObj.message || '')))) {
      const wasPlaying = state.playing;
      if (wasPlaying) state.resumePlayAfterInterrupt = true;
      stopAutoPlay(wasPlaying);
      await refreshBundle();
      reopenInterrupt();
      return false;
    }
    stopAutoPlay(false);
    const errMsg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = errMsg;
    showToast(errMsg, true);
    return false;
  } finally {
    state.advanceInFlight = false;
  }
}

export async function loadTimeline(id: string): Promise<void> {
  try {
    stopAutoPlay(false);
    const res = await rpc<TimelineMutationResponse>('timeline.load', { timeline_id: id });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || id;
    state.bundle = res.workstation ?? null;
    state.fullMarkets = (res.workstation && res.workstation.markets) || null;
    state.worldCountries = (res.workstation && res.workstation.countries) || null;
    markTabsDirty();
    const dlg = $('dlg-timelines') as HTMLDialogElement | null;
    if (dlg && dlg.open) dlg.close();
    const slDlg = $('dlg-save-load') as HTMLDialogElement | null;
    if (slDlg && slDlg.open) slDlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function runTimelineDiff(): Promise<void> {
  const aEl = $('diff-branch-a') as HTMLSelectElement | null;
  const bEl = $('diff-branch-b') as HTMLSelectElement | null;
  const a = aEl && aEl.value;
  const b = bEl && bEl.value;
  if (!a || !b) return;
  try {
    const diff = await rpc<TimelineDiffWireDTO>('timeline.diff', { branch_a_id: a, branch_b_id: b, lang: state.lang });
    renderTimelineDiff(diff);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function forkActive(name?: string): Promise<boolean> {
  try {
    const res = await rpc<TimelineMutationResponse>('timeline.fork', { name: name || '' });
    if (res && res.id) {
      state.timelineId = res.id;
      if (res.head_seq !== undefined) state.headSeq = res.head_seq;
    }
    await refreshBundle();
    return true;
  } catch (e: unknown) {
    const msg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export async function createTimeline(): Promise<void> {
  const nameEl = $('new-name-input') as HTMLInputElement | null;
  const scEl = $('new-scenario-select') as HTMLSelectElement | null;
  const name = (nameEl && nameEl.value.trim()) || '';
  const sc = (scEl && scEl.value) || '';
  const launch = sc ? { mode: 'scenario', scenario_id: sc } : { mode: 'random_birth' };
  try {
    stopAutoPlay(false);
    const res = await rpc<TimelineMutationResponse>('timeline.create', { name, launch });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || state.timelineId;
    state.bundle = res.workstation ?? null;
    markTabsDirty();
    const dlg = $('dlg-timelines') as HTMLDialogElement | null;
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

interface DemoPresetConfig {
  mode: string;
  quick_start_preset: string;
  label: string;
}

export async function startDemoPreset(presetSlug: string): Promise<void> {
  const map: Record<string, DemoPresetConfig> = {
    age35: { mode: 'custom_birth', quick_start_preset: 'age35_mid_family', label: 'Age 35 · Mid-Career & Family' },
    age25: { mode: 'custom_birth', quick_start_preset: 'age25_early_career', label: 'Age 25 · Early Career' },
    age18: { mode: 'custom_birth', quick_start_preset: 'age18_uni_trade', label: 'Age 18 · University' },
    birth: { mode: 'random_birth', quick_start_preset: '', label: 'Age 0 · Classic Birth' },
  };
  const cfg = map[presetSlug] || map.age35;
  try {
    stopAutoPlay(false);
    const res = await rpc<TimelineMutationResponse>('timeline.create', {
      name: cfg.label,
      launch: { mode: cfg.mode, quick_start_preset: cfg.quick_start_preset },
    });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || state.timelineId;
    state.bundle = res.workstation ?? null;
    markTabsDirty();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  }
}

export async function refreshWeeklyChallenge(): Promise<void> {
  try {
    const wk = await rpc<WeeklySummaryData>('challenge.weekly', {});
    const info = $('weekly-challenge-info');
    if (info && wk) info.textContent = `${wk.week_id} · ${wk.title} · ${state.lang === 'ru' ? 'Код' : 'Code'}: ${wk.code}`;
  } catch { /* ignore */ }
}

export async function startChallenge(code = ''): Promise<boolean> {
  try {
    stopAutoPlay(false);
    const res = await rpc<TimelineMutationResponse>('challenge.start', code ? { code } : {});
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || state.timelineId;
    state.bundle = res.workstation ?? null;
    markTabsDirty();
    const dlg = $('dlg-timelines') as HTMLDialogElement | null;
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    actionsBus.renderAll({ forceCenter: true });
    return true;
  } catch (e: unknown) {
    const msg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export function applyContentFilterUI(): void {
  const isClassroom = state.contentFilter === 'classroom';
  const crimeBtn = document.querySelector('[data-people-sub="crime"]');
  if (crimeBtn) crimeBtn.classList.toggle('hidden', isClassroom);
  if (isClassroom && state.activeTab === 'people' && state.peopleSub === 'crime') {
    state.peopleSub = 'kinship';
  }
}

export async function savePrefs(next: Record<string, unknown>): Promise<boolean> {
  try {
    const prevLang = state.lang;
    const prefs = await rpc<Partial<SessionPrefsDTO>>('session.set_prefs', next);
    state.lang = prefs.lang || state.lang;
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.lang = state.lang;
    }
    if (typeof window !== 'undefined' && window.birthseedDesktop && typeof window.birthseedDesktop.setLang === 'function') {
      window.birthseedDesktop.setLang(state.lang as 'en' | 'ru');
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
      const cmdSearch = $('cmd-search') as HTMLInputElement | null;
      renderCommandCatalog((cmdSearch && cmdSearch.value) || '', previewSelectedCommand);
    }
    await resync();
    return true;
  } catch (e: unknown) {
    const msg = formatRPCError(e as ErrorLikeInput, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

const LEGACY_TAB_MAP: Record<string, readonly [string, string]> = {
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

export function switchCenterTab(tab: string, subOverride = ''): void {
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
  document.querySelectorAll<HTMLElement>('#primary-tablist .center-tab').forEach((b) => {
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
  advanceTicks: (ticks) => advanceTicks(ticks as number | string),
  applyCommand: (type, payload, opts) => applyCommand(
    type as string,
    payload as Record<string, unknown> | undefined,
    opts as ApplyCommandOptions | undefined,
  ),
  reopenInterrupt: () => reopenInterrupt(),
  resolveInterrupt: (intrId, choiceId) => resolveInterrupt(intrId as string, choiceId as string),
  forkActive: (name) => forkActive(name as string | undefined),
  savePrefs: (next) => savePrefs(next as Record<string, unknown>),
});
