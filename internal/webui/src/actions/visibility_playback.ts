/* Progressive UI Visibility, Playback Loop, Step-to-Boundary & Autopilot */

import {
  state,
  $,
  showToast,
  pushNotification,
  markTabsDirty,
  recordTrajectoryPoint,
} from '../state.js';
import {
  playSpeedDelayMs,
  formatRPCError,
  setButtonLoading,
  uuidKey,
  safeBigInt,
} from '../format.js';
import { audioEngine } from '../audio_engine.js';
import { TW } from '../tw_classes.js';
import { rpc } from '../rpc.js';
import { t, humanizeEnum } from '../i18n_ui.js';
import { renderInterrupts } from '../render_center.js';
import { actionsBus } from './bus.js';
import type {
  ActiveProcessDTO,
  WorkstationBundle,
} from '../types/app.js';
import type {
  AdvanceDeltaResponse,
  AutopilotQueryResponse,
  ErrorLikeInput,
  SaveTimelineResponse,
} from '../types/actions.js';
import type { UIVisibilityDTO } from '../../../../sdk/ts/birthseed-wire.d.ts';

type PrimaryTabId = 'story' | 'life' | 'money' | 'world' | 'people';

interface VisibilitySubtabEntry {
  key: string;
  altKey?: string;
  tab: PrimaryTabId;
  sub: string;
  legacySub?: string;
  sel: string;
}

const VISIBILITY_SUBTAB_MAP: readonly VisibilitySubtabEntry[] = [
  { key: 'life.career', tab: 'life', sub: 'career', sel: '[data-life-sub="career"]' },
  { key: 'life.housing', tab: 'life', sub: 'housing', sel: '[data-life-sub="housing"]' },
  { key: 'money.cashflow', tab: 'money', sub: 'cashflow', sel: '[data-money-sub="cashflow"]' },
  { key: 'money.balance', tab: 'money', sub: 'balance', sel: '[data-money-sub="balance"]' },
  { key: 'money.markets', tab: 'money', sub: 'markets', sel: '[data-money-sub="markets"]' },
  { key: 'money.businesses', tab: 'money', sub: 'businesses', sel: '[data-money-sub="businesses"]' },
  { key: 'money.items', altKey: 'people.items', tab: 'money', sub: 'items', sel: '[data-money-sub="items"]' },
  { key: 'money.fo', tab: 'money', sub: 'fo', sel: '[data-money-sub="fo"]' },
  { key: 'world.remit', tab: 'world', sub: 'remit', sel: '[data-world-sub="remit"]' },
  { key: 'people.secrets', tab: 'people', sub: 'secrets', sel: '[data-people-sub="secrets"]' },
  { key: 'people.crime', tab: 'people', sub: 'crime', sel: '[data-people-sub="crime"]' },
  { key: 'people.civic', tab: 'people', sub: 'civic', sel: '[data-people-sub="civic"]' },
  { key: 'people.legacy.estate', tab: 'people', sub: 'legacy', legacySub: 'estate', sel: '[data-legacy-sub="estate"]' },
  { key: 'people.legacy.retirement', tab: 'people', sub: 'legacy', legacySub: 'retirement', sel: '[data-legacy-sub="retirement"]' },
];

export function isPanelUnlocked(panelKey: string): boolean {
  const vis = state.bundle && state.bundle.ui_visibility;
  if (!vis || !Array.isArray(vis.unlocked_panels)) return true;
  if (panelKey === 'people.crime' && state.contentFilter === 'classroom') return false;
  if (panelKey === 'money.items' || panelKey === 'people.items') {
    return vis.unlocked_panels.includes('money.items') || vis.unlocked_panels.includes('people.items');
  }
  return vis.unlocked_panels.includes(panelKey);
}

function setUnlockDot(el: Element | null, show: boolean): void {
  if (!el) return;
  let dot = el.querySelector('.unlock-dot');
  if (show) {
    if (!dot) {
      dot = document.createElement('span');
      dot.className = TW.unlockDot;
      dot.setAttribute('aria-hidden', 'true');
      el.appendChild(dot);
    }
  } else if (dot) {
    dot.remove();
  }
}

export function markPanelsSeen(panelKeys: string | readonly string[]): void {
  const keys = (Array.isArray(panelKeys) ? panelKeys : [panelKeys]).filter((k): k is string => {
    if (!k || state.seenPanelsInFlight.has(k)) return false;
    const vis = state.bundle && state.bundle.ui_visibility;
    return Boolean(vis && Array.isArray(vis.new_unlocks) && vis.new_unlocks.includes(k));
  });
  if (!keys.length) return;
  const vis = state.bundle && state.bundle.ui_visibility;
  if (vis && Array.isArray(vis.new_unlocks)) {
    vis.new_unlocks = vis.new_unlocks.filter((k) => !keys.includes(k));
  }
  keys.forEach((k) => state.seenPanelsInFlight.add(k));
  rpc('ui.mark_panels_seen', { panels: keys })
    .catch(() => {})
    .finally(() => {
      keys.forEach((k) => state.seenPanelsInFlight.delete(k));
    });
}

export function applyUIVisibility(vis: UIVisibilityDTO | null | undefined): void {
  if (!vis || !Array.isArray(vis.unlocked_panels)) return;
  const unlocked = new Set<string>(vis.unlocked_panels);
  const newUnlocks = new Set<string>(Array.isArray(vis.new_unlocks) ? vis.new_unlocks : []);

  // Track newly unlocked panels across ticks to log high-signal notifications (UP-46 / UP-67)
  if (state.prevUnlockedSet.size > 0) {
    for (const key of unlocked) {
      if (!state.prevUnlockedSet.has(key)) {
        const tail = key.split('.').pop() || key;
        const subKey = `sub.${tail}`;
        const lbl = t(subKey, humanizeEnum(tail));
        pushNotification(
          state.lang === 'ru' ? `Открыт новый раздел: ${lbl}` : `New section unlocked: ${lbl}`,
          'milestone',
          'unlock',
        );
      }
    }
  }
  state.prevUnlockedSet = new Set<string>(unlocked);

  // Sidebar finance card (UP-15: hidden for minors with $0 cash/assets/debt)
  const finCard = $('sidebar-finance-block');
  if (finCard && vis.show_finance_sidebar !== undefined) {
    finCard.classList.toggle('hidden', !vis.show_finance_sidebar);
  }

  // Primary Money tab visibility
  const moneyTab = $('tab-money');
  if (moneyTab) {
    moneyTab.classList.toggle('hidden', !unlocked.has('money'));
  }

  // PT-04: Hide Education & Credentials subtab completely for toddlers (< 6)
  const actorAge = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const eduSubBtn = document.querySelector('[data-life-sub="education"]');
  if (eduSubBtn) {
    eduSubBtn.classList.toggle('hidden', actorAge < 6);
  }
  if (state.activeTab === 'life' && state.lifeSub === 'education' && actorAge < 6) {
    state.lifeSub = 'profile';
  }

  // Subtabs visibility & unlock dots + parent tab rollup
  const parentHasNew: Record<PrimaryTabId, boolean> = {
    story: false,
    life: false,
    money: false,
    world: false,
    people: false,
  };
  for (const entry of VISIBILITY_SUBTAB_MAP) {
    const isClassroomBlocked = entry.key === 'people.crime' && state.contentFilter === 'classroom';
    const ok = (unlocked.has(entry.key) || Boolean(entry.altKey && unlocked.has(entry.altKey))) && !isClassroomBlocked;
    const btn = document.querySelector(entry.sel);
    if (btn) {
      btn.classList.toggle('hidden', !ok);
      const isNew = ok && (newUnlocks.has(entry.key) || Boolean(entry.altKey && newUnlocks.has(entry.altKey)));
      setUnlockDot(btn, isNew);
      if (isNew) parentHasNew[entry.tab] = true;
    }
  }
  if (newUnlocks.has('money') && unlocked.has('money')) parentHasNew.money = true;
  if (newUnlocks.has('life.education.university')) {
    setUnlockDot(document.querySelector('[data-life-sub="education"]'), true);
    parentHasNew.life = true;
  }
  if (newUnlocks.has('people.social.dating') || newUnlocks.has('people.social.joint_budget')) {
    setUnlockDot(document.querySelector('[data-people-sub="social"]'), true);
    parentHasNew.people = true;
  }
  if (newUnlocks.has('people.kinship.parenting') || newUnlocks.has('people.kinship.elder_care')) {
    setUnlockDot(document.querySelector('[data-people-sub="kinship"]'), true);
    parentHasNew.people = true;
  }

  const tabs: readonly PrimaryTabId[] = ['story', 'life', 'money', 'world', 'people'];
  tabs.forEach((tabId) => {
    setUnlockDot($(`tab-${tabId}`), Boolean(parentHasNew[tabId]));
  });

  // UP-43: Secrets Count Badge on People -> Secrets subtab when secrets_count > 0
  const secBtn = document.querySelector('[data-people-sub="secrets"]');
  if (secBtn) {
    const sc = Number(vis.secrets_count || 0);
    let badge = secBtn.querySelector('.secrets-count-badge');
    if (sc > 0) {
      if (!badge) {
        badge = document.createElement('span');
        badge.className = TW.secretsCountBadge;
        secBtn.appendChild(badge);
      }
      badge.textContent = String(sc);
    } else if (badge) {
      badge.remove();
    }
  }

  // Auto-fallback if currently active tab or subtab became hidden
  if (state.activeTab === 'money' && !unlocked.has('money')) {
    state.activeTab = 'story';
    document.querySelectorAll<HTMLElement>('#primary-tablist .center-tab').forEach((b) => {
      const on = b.dataset.tab === 'story';
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
      b.setAttribute('tabindex', on ? '0' : '-1');
    });
    tabs.forEach((k) => {
      const p = $(`panel-${k}`);
      if (p) p.classList.toggle('hidden', k !== 'story');
    });
  }
  if (state.activeTab === 'life' && ((state.lifeSub === 'career' && !unlocked.has('life.career')) || (state.lifeSub === 'housing' && !unlocked.has('life.housing')))) {
    state.lifeSub = 'profile';
  }
  if (state.activeTab === 'money') {
    const curKey = `money.${state.moneySub}`;
    const curUnlocked = state.moneySub === 'items'
      ? (unlocked.has('money.items') || unlocked.has('people.items'))
      : unlocked.has(curKey);
    if (!curUnlocked) {
      const firstOpen = ['cashflow', 'balance', 'markets', 'businesses', 'items', 'fo'].find((s) => (
        s === 'items' ? (unlocked.has('money.items') || unlocked.has('people.items')) : unlocked.has(`money.${s}`)
      ));
      if (firstOpen) state.moneySub = firstOpen;
    }
  }
  if (state.activeTab === 'world') {
    const curKey = `world.${state.worldSub}`;
    if (state.worldSub === 'remit' && !unlocked.has(curKey)) {
      state.worldSub = 'map';
    }
  }
  if (state.activeTab === 'people') {
    const curKey = `people.${state.peopleSub}`;
    if (['secrets', 'crime', 'civic'].includes(state.peopleSub) && (!unlocked.has(curKey) || (state.peopleSub === 'crime' && state.contentFilter === 'classroom'))) {
      state.peopleSub = 'social';
    }
    if (state.peopleSub === 'legacy') {
      if (state.legacySub === 'estate' && !unlocked.has('people.legacy.estate')) state.legacySub = 'hof';
      if (state.legacySub === 'retirement' && !unlocked.has('people.legacy.retirement')) state.legacySub = 'hof';
    }
  }
}

export function trackCompletedActiveProcesses(bundle: WorkstationBundle | null | undefined): void {
  const procs = (bundle && Array.isArray(bundle.active_processes)) ? bundle.active_processes : [];
  const nextMap = new Map<string, ActiveProcessDTO>();
  procs.forEach((p) => { if (p && p.id) nextMap.set(p.id, p); });
  if (state.prevProcessMap.size > 0) {
    for (const [id, prev] of state.prevProcessMap.entries()) {
      if (!nextMap.has(id) && prev && Number(prev.months_remaining || 0) <= 2) {
        const msg = state.lang === 'ru'
          ? `Завершено: ${prev.title || humanizeEnum(prev.kind)}`
          : `Completed: ${prev.title || humanizeEnum(prev.kind)}`;
        pushNotification(msg, 'milestone', 'process');
        showToast(msg, false, 'milestone');
      }
    }
  }
  state.prevProcessMap = nextMap;
}

export function isSeqError(err: unknown): boolean {
  if (!err || typeof err !== 'object') return false;
  const code = (err as { code?: unknown }).code;
  return code === -32002 || code === -32004;
}

export function updatePlayButtonUI(): void {
  const btn = $('btn-play');
  const lbl = $('lbl-play');
  const ico = $('ico-play-use');
  if (lbl) lbl.textContent = state.playing ? t('top.pause') : t('top.play');
  if (ico) ico.setAttribute('href', state.playing ? 'icons.svg#i-pause' : 'icons.svg#i-play');
  if (btn) btn.classList.toggle('cmd-primary', true);
}

export function updateBoundaryButtonUI(): void {
  const btn = $('btn-step-boundary');
  const lbl = $('lbl-next-event');
  const running = Boolean(state.boundaryRunning);
  if (btn) {
    btn.classList.toggle('seg-active', running);
    btn.classList.toggle('is-fast-forwarding', running);
    btn.setAttribute('aria-pressed', running ? 'true' : 'false');
  }
  if (lbl) {
    lbl.textContent = running ? t('top.stop_event') : t('top.next_event');
  }
}

export function stopBoundaryLoop(): void {
  if (!state.boundaryRunning) return;
  state.boundaryRunning = false;
  updateBoundaryButtonUI();
}

export function stopAutoPlay(preserveResume = false): void {
  stopBoundaryLoop();
  const wasPlaying = state.playing;
  state.playing = false;
  if (!preserveResume) {
    state.resumePlayAfterInterrupt = false;
  }
  if (state.playTimer) {
    clearTimeout(state.playTimer);
    state.playTimer = null;
  }
  updatePlayButtonUI();
  if (wasPlaying && state.bundle) {
    actionsBus.renderAll({ forceCenter: true });
  }
}

export function startAutoPlay(): void {
  if (state.playing) return;
  if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) return;
  state.playing = true;
  state.resumePlayAfterInterrupt = false;
  updatePlayButtonUI();

  const stepLoop = async (): Promise<void> => {
    if (!state.playing) return;
    if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) {
      stopAutoPlay();
      return;
    }
    // When Autopilot is ON, do NOT abort on pending interrupts — let the backend autopilot resolver run!
    if (!state.autopilotEnabled && state.bundle && state.bundle.interrupts && state.bundle.interrupts.length > 0) {
      state.resumePlayAfterInterrupt = true;
      stopAutoPlay(true);
      renderInterrupts(
        state.bundle.interrupts,
        (id, cid) => actionsBus.resolveInterrupt(id, cid),
        (name) => actionsBus.forkActive(name),
      );
      return;
    }
    const ok = Boolean(await actionsBus.advanceTicks(1));
    if (!ok) return;
    if (state.playing) {
      state.playTimer = setTimeout(stepLoop, playSpeedDelayMs(state.playSpeed));
    }
  };
  state.playTimer = setTimeout(stepLoop, 120);
}

export function toggleAutoPlay(): void {
  if (state.boundaryRunning) {
    stopBoundaryLoop();
    return;
  }
  if (state.playing) {
    stopAutoPlay(false);
    return;
  }
  startAutoPlay();
}

export function setPlaySpeed(speed: number | string): void {
  const opts = [1, 2, 4, 8, 16];
  const val = opts.includes(Number(speed)) ? Number(speed) : 1;
  state.playSpeed = val;
  audioEngine.setConfig({ playSpeed: state.playSpeed });
  const speedBtn = $('btn-speed');
  if (speedBtn) speedBtn.textContent = `${state.playSpeed}x`;
  const speedSel = $('set-play-speed') as HTMLSelectElement | null;
  if (speedSel) speedSel.value = String(state.playSpeed);
  actionsBus.savePrefs({ default_play_speed: state.playSpeed });
}

export function cyclePlaySpeed(): void {
  const opts = [1, 2, 4, 8, 16];
  const idx = opts.indexOf(Number(state.playSpeed || 1));
  setPlaySpeed(opts[(idx + 1) % opts.length]);
}

const NEXT_FRAME = (): Promise<void> => new Promise<void>((resolve) => {
  if (typeof requestAnimationFrame === 'function') requestAnimationFrame(() => resolve());
  else setTimeout(resolve, 0);
});

const BOUNDARY_AGE_MILESTONES = new Set<number>([18, 30, 50, 65, 75]);

// PT-46: Real live max-speed tick-by-tick simulation loop (replaces single-shot 24-tick teleport RPC).
// Cancellable immediately via Space, Pause, or clicking #btn-step-boundary again; respects Autopilot;
// records every monthly trajectory point and updates HUD/chart/chronicle live each tick.
export async function stepUntilBoundary(): Promise<void> {
  if (state.boundaryRunning) {
    stopBoundaryLoop();
    return;
  }
  if (state.advanceInFlight) return;
  if (state.playing) stopAutoPlay(false);

  if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) return;
  if (!state.autopilotEnabled && state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0) {
    actionsBus.reopenInterrupt();
    return;
  }

  state.boundaryRunning = true;
  updateBoundaryButtonUI();

  try {
    if (state.autopilotEnabled && state.autopilotPaused && !state.autopilotPausedByInterrupt) {
      await actionsBus.applyCommand('toggle_autopilot', { resume_after_pause: true }, { silentToast: true });
      state.autopilotPaused = false;
    }

    let ticksRun = 0;
    while (state.boundaryRunning) {
      const prevOv = (state.bundle && state.bundle.overview) || null;
      const prevTick = prevOv && prevOv.tick !== undefined ? Number(prevOv.tick) : null;
      const prevSeq = state.headSeq;
      const prevAge = Math.floor(Number((prevOv && prevOv.age_years) || 0));

      state.advanceInFlight = true;
      let delta: AdvanceDeltaResponse;
      try {
        const sendOne = (): Promise<AdvanceDeltaResponse> => rpc<AdvanceDeltaResponse>('sim.advance', {
          timeline_id: state.timelineId,
          expected_seq: state.headSeq,
          idempotency_key: uuidKey(),
          ticks: 1,
        });
        try {
          delta = await sendOne();
        } catch (e: unknown) {
          if (isSeqError(e)) {
            await actionsBus.resync();
            delta = await sendOne();
          } else {
            throw e;
          }
        }
      } finally {
        state.advanceInFlight = false;
      }

      const nextSeq = delta.to_seq ?? delta.new_seq ?? delta.head_seq ?? state.headSeq;
      const nextTick = delta.tick ?? delta.head_tick ?? null;
      state.headSeq = nextSeq;
      if (nextTick !== null) {
        recordTrajectoryPoint(nextTick, delta.date || '', safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
      }
      ticksRun += 1;
      markTabsDirty();
      await actionsBus.refreshBundle();

      const curOv = (state.bundle && state.bundle.overview) || null;
      const curAge = Math.floor(Number((curOv && curOv.age_years) || 0));
      const hasInterrupt = !state.autopilotEnabled
        && Boolean(state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0);

      if (delta.alive === false || (curOv && curOv.alive === false)) {
        audioEngine.playSFX('milestone', { speed: state.playSpeed });
        break;
      }
      if (delta.paused_by_milestone) {
        state.autopilotPaused = true;
        state.autopilotPausedByInterrupt = Boolean(delta.paused_by_interrupt);
        audioEngine.playSFX('milestone', { speed: state.playSpeed });
        if (delta.paused_reason) {
          showToast(delta.paused_reason, false, 'milestone');
        }
        break;
      }
      if (delta.paused_by_interrupt || hasInterrupt) {
        audioEngine.playSFX('milestone', { speed: state.playSpeed });
        break;
      }
      if (curAge > prevAge && BOUNDARY_AGE_MILESTONES.has(curAge)) {
        audioEngine.playSFX('milestone', { speed: state.playSpeed });
        showToast(
          state.lang === 'ru' ? `Возрастная веха: ${curAge} лет` : `Age milestone reached: ${curAge}`,
          false,
          'milestone',
        );
        break;
      }
      // Stall / mock-RPC no-progress safety guard (prevents spinning if backend/mock returned 0 ticks)
      if (delta.ticks_executed === 0 || (ticksRun > 1 && nextSeq === prevSeq && (nextTick === null || nextTick === prevTick))) {
        break;
      }

      await NEXT_FRAME();
    }
  } catch (e: unknown) {
    const errObj = (e && typeof e === 'object') ? (e as { code?: unknown; message?: unknown }) : null;
    if (errObj && (errObj.code === -32005 || /interrupt pending/i.test(String(errObj.message || '')))) {
      await actionsBus.refreshBundle();
      actionsBus.reopenInterrupt();
      return;
    }
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  } finally {
    state.advanceInFlight = false;
    state.boundaryRunning = false;
    updateBoundaryButtonUI();
  }
}

export interface AutopilotDomainsState {
  domain_career: boolean;
  domain_finance: boolean;
  domain_romance: boolean;
  domain_social: boolean;
  domain_health: boolean;
}

const autopilotDomains: AutopilotDomainsState = {
  domain_career: true,
  domain_finance: true,
  domain_romance: true,
  domain_social: true,
  domain_health: true,
};

/** @testExport */
export function getAutopilotDomains(): AutopilotDomainsState {
  return { ...autopilotDomains };
}

export function setAutopilotDomains(next: Partial<AutopilotDomainsState>): void {
  if (typeof next.domain_career === 'boolean') autopilotDomains.domain_career = next.domain_career;
  if (typeof next.domain_finance === 'boolean') autopilotDomains.domain_finance = next.domain_finance;
  if (typeof next.domain_romance === 'boolean') autopilotDomains.domain_romance = next.domain_romance;
  if (typeof next.domain_social === 'boolean') autopilotDomains.domain_social = next.domain_social;
  if (typeof next.domain_health === 'boolean') autopilotDomains.domain_health = next.domain_health;
}

export function syncAutopilotDomainInputs(): void {
  const pairs: readonly (readonly [string, keyof AutopilotDomainsState])[] = [
    ['set-ap-dom-career', 'domain_career'],
    ['set-ap-dom-finance', 'domain_finance'],
    ['set-ap-dom-romance', 'domain_romance'],
    ['set-ap-dom-social', 'domain_social'],
    ['set-ap-dom-health', 'domain_health'],
  ];
  for (const [id, key] of pairs) {
    const el = $(id) as HTMLInputElement | null;
    if (el) el.checked = autopilotDomains[key];
  }
}

export async function refreshAutopilotStatus(): Promise<void> {
  try {
    const ap = await rpc<AutopilotQueryResponse>('query.autopilot', { lang: state.lang });
    const meta = ((ap && ap.meta) || {}) as Record<string, unknown>;
    state.autopilotEnabled = Boolean(meta.enabled);
    state.autopilotPreset = String(meta.preset || state.autopilotPreset || 'balanced');
    if (meta.milestones && typeof meta.milestones === 'object') {
      state.autopilotMilestones = { ...state.autopilotMilestones, ...(meta.milestones as Record<string, boolean>) };
    }
    setAutopilotDomains({
      domain_career: typeof meta.domain_career === 'boolean' ? meta.domain_career : undefined,
      domain_finance: typeof meta.domain_finance === 'boolean' ? meta.domain_finance : undefined,
      domain_romance: typeof meta.domain_romance === 'boolean' ? meta.domain_romance : undefined,
      domain_social: typeof meta.domain_social === 'boolean' ? meta.domain_social : undefined,
      domain_health: typeof meta.domain_health === 'boolean' ? meta.domain_health : undefined,
    });
    syncAutopilotDomainInputs();
    const btn = $('btn-autopilot');
    const lbl = $('lbl-autopilot');
    const dot = $('autopilot-dot');
    // UP-10: Keep label text constant ('Autopilot' / 'Автопилот') so toggling causes 0px topbar shift!
    if (lbl) lbl.textContent = t('top.auto_off');
    if (dot) dot.className = state.autopilotEnabled ? TW.statusDotPulse : TW.statusDot;
    if (btn) {
      btn.classList.remove('cmd-primary');
      btn.classList.toggle('is-autopilot-active', state.autopilotEnabled);
      btn.setAttribute('aria-pressed', state.autopilotEnabled ? 'true' : 'false');
    }
  } catch { /* ignore */ }
}

export async function toggleAutopilot(): Promise<void> {
  const nextEnabled = !state.autopilotEnabled;
  state.autopilotPaused = false;
  state.autopilotPausedByInterrupt = false;
  const ok = Boolean(await actionsBus.applyCommand('toggle_autopilot', {
    enabled: nextEnabled,
    preset: state.autopilotPreset || 'balanced',
    milestones: state.autopilotMilestones,
    ...getAutopilotDomains(),
  }, { silentToast: true }));
  if (!ok) return;
  await refreshAutopilotStatus();
  // Auto-start Play cleanly when toggling Autopilot ON
  if (state.autopilotEnabled && !state.playing) {
    startAutoPlay();
  }
}

let saveCheckTimer: ReturnType<typeof setTimeout> | null = null;
export async function saveActiveTimeline(): Promise<void> {
  const btn = $('btn-save') as HTMLButtonElement | null;
  const lbl = $('lbl-save');
  const ico = $('ico-save-use');
  setButtonLoading(btn, true);
  try {
    const res = await rpc<SaveTimelineResponse>('timeline.save', {});
    if (res && res.head_seq !== undefined) state.headSeq = res.head_seq;
    // UP-67: Replace synchronous "Saved" toast with inline #btn-save checkmark confirmation (1.5s)
    if (lbl) lbl.textContent = t('top.saved');
    if (ico) ico.setAttribute('href', 'icons.svg#i-check');
    if (btn) btn.classList.add('is-saved');
    if (saveCheckTimer !== null) clearTimeout(saveCheckTimer);
    saveCheckTimer = setTimeout(() => {
      if (lbl) lbl.textContent = t('top.save');
      if (ico) ico.setAttribute('href', 'icons.svg#i-save');
      if (btn) btn.classList.remove('is-saved');
    }, 1500);
  } catch (e: unknown) {
    showToast(formatRPCError(e as ErrorLikeInput, state.lang), true);
  } finally {
    setButtonLoading(btn, false);
  }
}
