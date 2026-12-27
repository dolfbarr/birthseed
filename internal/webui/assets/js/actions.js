/* Simulation actions, resilient seq-sync transport, 5-group data hydration, Actions Hub, Launch/Packs & Replays */

import {
  state,
  UI_COPY,
  $,
  showToast,
  clearToasts,
  resetTimelineCaches,
  pushNotification,
  markAllNotificationsRead,
  updateNotificationBadge,
  setTheme,
  markTabsDirty,
  recordTrajectoryPoint,
  mergeHistoryPts,
  applyFontScale,
  persistLocalBookmarks,
} from './state.js';
import {
  safeBigInt,
  uuidKey,
  mergeChronicleUnique,
  classifyTickDeltaPush,
  playSpeedDelayMs,
  formatRPCError,
  setButtonLoading,
  esc,
} from './format.js';
import { audioEngine } from './audio_engine.js';
import { evaluateCoachingTip } from './tutorial.js';
import { updateDesktopChromeLang } from './desktop_chrome.js';
import { rpc } from './rpc.js';
import { t, humanizeEnum, localizeCountryISO } from './i18n_ui.js';
import { buildPrintableLifeAlbumHTML } from './render_viz.js';
import {
  renderHUDAndDossier,
  renderTrajectorySVG,
  renderMiniMarkets,
  renderVitals,
  renderVitalsModal,
  renderRegimeBanner,
} from './render_hud.js';
import {
  renderInterrupts,
  renderChronicle,
  renderStoryGroup,
  renderLifeGroup,
  renderMoneyGroup,
  renderWorldGroup,
  renderPeopleGroup,
  renderDeathModal,
  openEducationEnrollModal,
  openRelocateCountryModal,
  openCityCompareModal,
  openTripModal,
  openLanguageCourseModal,
} from './render_center.js';
import { openFIRECalculatorModal } from './render_money.js';
import {
  renderKinship,
  renderTimelines,
  renderTimelineDiff,
  renderOpportunities,
  renderScenarioOptions,
  renderDynamicSettingsOptions,
  renderCommandCatalog,
  renderStructuredPreview,
  renderShortcutsHelpModal,
  renderMainMenu,
  renderSaveLoadModal,
  renderActiveProcesses,
  renderNotificationsDrawer,
  setNotificationHandlers,
} from './render_panels.js';
import {
  renderLaunchModal,
  renderPackManagerCard,
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
} from './render_launch.js';
import {
  renderProfileIdentityView,
  renderPersonDossierModal,
  openFamilyPlanningModal,
} from './render_profile.js';
import { renderCapitalPanel } from './render_capital.js';
import { renderReplayVerifyReport, renderLicensesModalText } from './render_tools.js';
import { ensureModalDialog, submitModalCommand, setModalError, renderPreviewSummaryHTML, confirmDialog } from './ui_kit.js';

const VISIBILITY_SUBTAB_MAP = [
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

export function isPanelUnlocked(panelKey) {
  const vis = state.bundle && state.bundle.ui_visibility;
  if (!vis || !Array.isArray(vis.unlocked_panels)) return true;
  if (panelKey === 'people.crime' && state.contentFilter === 'classroom') return false;
  if (panelKey === 'money.items' || panelKey === 'people.items') {
    return vis.unlocked_panels.includes('money.items') || vis.unlocked_panels.includes('people.items');
  }
  return vis.unlocked_panels.includes(panelKey);
}

function setUnlockDot(el, show) {
  if (!el) return;
  let dot = el.querySelector('.unlock-dot');
  if (show) {
    if (!dot) {
      dot = document.createElement('span');
      dot.className = 'unlock-dot';
      dot.setAttribute('aria-hidden', 'true');
      el.appendChild(dot);
    }
  } else if (dot) {
    dot.remove();
  }
}

export function markPanelsSeen(panelKeys) {
  const keys = (Array.isArray(panelKeys) ? panelKeys : [panelKeys]).filter((k) => {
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

export function applyUIVisibility(vis) {
  if (!vis || !Array.isArray(vis.unlocked_panels)) return;
  const unlocked = new Set(vis.unlocked_panels);
  const newUnlocks = new Set(Array.isArray(vis.new_unlocks) ? vis.new_unlocks : []);

  // Track newly unlocked panels across ticks to log high-signal notifications (UP-46 / UP-67)
  if (state.prevUnlockedSet.size > 0) {
    for (const key of unlocked) {
      if (!state.prevUnlockedSet.has(key)) {
        const subKey = `sub.${key.split('.').pop()}`;
        const lbl = t(subKey, humanizeEnum(key.split('.').pop()));
        pushNotification(
          state.lang === 'ru' ? `Открыт новый раздел: ${lbl}` : `New section unlocked: ${lbl}`,
          'milestone',
          'unlock',
        );
      }
    }
  }
  state.prevUnlockedSet = new Set(unlocked);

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
  const parentHasNew = { story: false, life: false, money: false, world: false, people: false };
  for (const entry of VISIBILITY_SUBTAB_MAP) {
    const isClassroomBlocked = entry.key === 'people.crime' && state.contentFilter === 'classroom';
    const ok = (unlocked.has(entry.key) || (entry.altKey && unlocked.has(entry.altKey))) && !isClassroomBlocked;
    const btn = document.querySelector(entry.sel);
    if (btn) {
      btn.classList.toggle('hidden', !ok);
      const isNew = ok && (newUnlocks.has(entry.key) || (entry.altKey && newUnlocks.has(entry.altKey)));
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

  ['story', 'life', 'money', 'world', 'people'].forEach((tabId) => {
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
        badge.className = 'secrets-count-badge';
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
    document.querySelectorAll('#primary-tablist .center-tab').forEach((b) => {
      const on = b.dataset.tab === 'story';
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
      b.setAttribute('tabindex', on ? '0' : '-1');
    });
    ['story', 'life', 'money', 'world', 'people'].forEach((k) => {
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

function trackCompletedActiveProcesses(bundle) {
  const procs = (bundle && Array.isArray(bundle.active_processes)) ? bundle.active_processes : [];
  const nextMap = new Map();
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

function isSeqError(err) {
  return Boolean(err && (err.code === -32002 || err.code === -32004));
}

function updatePlayButtonUI() {
  const btn = $('btn-play');
  const lbl = $('lbl-play');
  const ico = $('ico-play-use');
  if (lbl) lbl.textContent = state.playing ? t('top.pause') : t('top.play');
  if (ico) ico.setAttribute('href', state.playing ? 'icons.svg#i-pause' : 'icons.svg#i-play');
  if (btn) btn.classList.toggle('cmd-primary', true);
}

function updateBoundaryButtonUI() {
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

export function stopBoundaryLoop() {
  if (!state.boundaryRunning) return;
  state.boundaryRunning = false;
  updateBoundaryButtonUI();
}

export function stopAutoPlay(preserveResume = false) {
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
    renderAll({ forceCenter: true });
  }
}

export function startAutoPlay() {
  if (state.playing) return;
  if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) return;
  state.playing = true;
  state.resumePlayAfterInterrupt = false;
  updatePlayButtonUI();

  const stepLoop = async () => {
    if (!state.playing) return;
    if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) {
      stopAutoPlay();
      return;
    }
    // When Autopilot is ON, do NOT abort on pending interrupts — let the backend autopilot resolver run!
    if (!state.autopilotEnabled && state.bundle && state.bundle.interrupts && state.bundle.interrupts.length > 0) {
      state.resumePlayAfterInterrupt = true;
      stopAutoPlay(true);
      renderInterrupts(state.bundle.interrupts, resolveInterrupt, (name) => forkActive(name));
      return;
    }
    const ok = await advanceTicks(1);
    if (!ok) return;
    if (state.playing) {
      state.playTimer = setTimeout(stepLoop, playSpeedDelayMs(state.playSpeed));
    }
  };
  state.playTimer = setTimeout(stepLoop, 120);
}

export function toggleAutoPlay() {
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

export function setPlaySpeed(speed) {
  const opts = [1, 2, 4, 8, 16];
  const val = opts.includes(Number(speed)) ? Number(speed) : 1;
  state.playSpeed = val;
  audioEngine.setConfig({ playSpeed: state.playSpeed });
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed}x`;
  if ($('set-play-speed')) $('set-play-speed').value = String(state.playSpeed);
  savePrefs({ default_play_speed: state.playSpeed });
}

export function cyclePlaySpeed() {
  const opts = [1, 2, 4, 8, 16];
  const idx = opts.indexOf(Number(state.playSpeed || 1));
  setPlaySpeed(opts[(idx + 1) % opts.length]);
}

const NEXT_FRAME = () => new Promise((resolve) => {
  if (typeof requestAnimationFrame === 'function') requestAnimationFrame(() => resolve());
  else setTimeout(resolve, 0);
});

const BOUNDARY_AGE_MILESTONES = new Set([18, 30, 50, 65, 75]);

// PT-46: Real live max-speed tick-by-tick simulation loop (replaces single-shot 24-tick teleport RPC).
// Cancellable immediately via Space, Pause, or clicking #btn-step-boundary again; respects Autopilot;
// records every monthly trajectory point and updates HUD/chart/chronicle live each tick.
export async function stepUntilBoundary() {
  if (state.boundaryRunning) {
    stopBoundaryLoop();
    return;
  }
  if (state.advanceInFlight) return;
  if (state.playing) stopAutoPlay(false);

  if (state.bundle && state.bundle.overview && state.bundle.overview.alive === false) return;
  if (!state.autopilotEnabled && state.bundle && Array.isArray(state.bundle.interrupts) && state.bundle.interrupts.length > 0) {
    reopenInterrupt();
    return;
  }

  state.boundaryRunning = true;
  updateBoundaryButtonUI();

  try {
    if (state.autopilotEnabled && state.autopilotPaused && !state.autopilotPausedByInterrupt) {
      await applyCommand('toggle_autopilot', { resume_after_pause: true }, { silentToast: true });
      state.autopilotPaused = false;
    }

    let ticksRun = 0;
    while (state.boundaryRunning) {
      const prevOv = (state.bundle && state.bundle.overview) || {};
      const prevTick = prevOv.tick !== undefined ? Number(prevOv.tick) : null;
      const prevSeq = state.headSeq;
      const prevAge = Math.floor(Number(prevOv.age_years || 0));

      state.advanceInFlight = true;
      let delta;
      try {
        const sendOne = () => rpc('sim.advance', {
          timeline_id: state.timelineId,
          expected_seq: state.headSeq,
          idempotency_key: uuidKey(),
          ticks: 1,
        });
        try {
          delta = await sendOne();
        } catch (e) {
          if (isSeqError(e)) {
            await resync();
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
      await refreshBundle();

      const curOv = (state.bundle && state.bundle.overview) || {};
      const curAge = Math.floor(Number(curOv.age_years || 0));
      const hasInterrupt = !state.autopilotEnabled
        && state.bundle
        && Array.isArray(state.bundle.interrupts)
        && state.bundle.interrupts.length > 0;

      if (delta.alive === false || curOv.alive === false) {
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
  } catch (e) {
    if (e && (e.code === -32005 || /interrupt pending/i.test(String(e.message || '')))) {
      await refreshBundle();
      reopenInterrupt();
      return;
    }
    showToast(formatRPCError(e, state.lang), true);
  } finally {
    state.advanceInFlight = false;
    state.boundaryRunning = false;
    updateBoundaryButtonUI();
  }
}

export async function refreshAutopilotStatus() {
  try {
    const ap = await rpc('query.autopilot', { lang: state.lang });
    const meta = (ap && ap.meta) || {};
    state.autopilotEnabled = Boolean(meta.enabled);
    state.autopilotPreset = meta.preset || state.autopilotPreset || 'balanced';
    if (meta.milestones && typeof meta.milestones === 'object') {
      state.autopilotMilestones = { ...state.autopilotMilestones, ...meta.milestones };
    }
    const btn = $('btn-autopilot');
    const lbl = $('lbl-autopilot');
    // UP-10: Keep label text constant ('Autopilot' / 'Автопилот') so toggling causes 0px topbar shift!
    if (lbl) lbl.textContent = t('top.auto_off');
    if (btn) {
      btn.classList.remove('cmd-primary');
      btn.classList.toggle('is-autopilot-active', state.autopilotEnabled);
      btn.setAttribute('aria-pressed', state.autopilotEnabled ? 'true' : 'false');
    }
  } catch { /* ignore */ }
}

export async function toggleAutopilot() {
  const nextEnabled = !state.autopilotEnabled;
  state.autopilotPaused = false;
  state.autopilotPausedByInterrupt = false;
  const ok = await applyCommand('toggle_autopilot', {
    enabled: nextEnabled,
    preset: state.autopilotPreset || 'balanced',
    milestones: state.autopilotMilestones,
  }, { silentToast: true });
  if (!ok) return;
  await refreshAutopilotStatus();
  // Auto-start Play cleanly when toggling Autopilot ON
  if (state.autopilotEnabled && !state.playing) {
    startAutoPlay();
  }
}

let saveCheckTimer = null;
export async function saveActiveTimeline() {
  const btn = $('btn-save');
  const lbl = $('lbl-save');
  const ico = $('ico-save-use');
  setButtonLoading(btn, true);
  try {
    const res = await rpc('timeline.save', {});
    if (res && res.head_seq !== undefined) state.headSeq = res.head_seq;
    // UP-67: Replace synchronous "Saved" toast with inline #btn-save checkmark confirmation (1.5s)
    if (lbl) lbl.textContent = t('top.saved');
    if (ico) ico.setAttribute('href', 'icons.svg#i-check');
    if (btn) btn.classList.add('is-saved');
    clearTimeout(saveCheckTimer);
    saveCheckTimer = setTimeout(() => {
      if (lbl) lbl.textContent = t('top.save');
      if (ico) ico.setAttribute('href', 'icons.svg#i-save');
      if (btn) btn.classList.remove('is-saved');
    }, 1500);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  } finally {
    setButtonLoading(btn, false);
  }
}

export async function refreshLocaleCatalog() {
  try {
    const cat = await rpc('locale.catalog', { lang: state.lang });
    state.localeCatalog = (cat && (cat.strings || cat.messages)) || {};
  } catch {
    state.localeCatalog = {};
  }
}

export async function refreshActionsHub() {
  try {
    const [hub, cat] = await Promise.all([
      safeRPC('query.actions_hub', { lang: state.lang }),
      safeRPC('commands.catalog', { lang: state.lang }),
    ]);
    if (hub) {
      state.actionsHubData = hub;
      state.actionsHubSeq = state.headSeq;
      state.actionsHubLang = state.lang;
    }
    if (cat && Array.isArray(cat.commands)) state.commands = cat.commands;
  } catch { /* ignore */ }
}

let actionsHubInFlight = null;

export async function refreshActionsHubIfStale(force = false) {
  if (!force && state.actionsHubData && state.actionsHubSeq === state.headSeq && state.actionsHubLang === state.lang) {
    return;
  }
  if (actionsHubInFlight) return actionsHubInFlight;
  actionsHubInFlight = (async () => {
    try {
      const hub = await safeRPC('query.actions_hub', { lang: state.lang });
      if (hub) {
        state.actionsHubData = hub;
        state.actionsHubSeq = state.headSeq;
        state.actionsHubLang = state.lang;
      }
    } catch { /* ignore */ }
  })();
  try { await actionsHubInFlight; } finally { actionsHubInFlight = null; }
}

export async function openActionInHub(cmdType = '') {
  stopAutoPlay(false);
  const dlg = $('dlg-actions');
  if (dlg && !dlg.open) dlg.showModal();
  await refreshActionsHub();
  const search = $('cmd-search');
  if (cmdType) {
    state.selectedCmd = cmdType;
    state.actionsHubCategory = 'all';
    if (search) search.value = '';
    // If target command is locked, show locked so user sees why
    const hubItem = state.actionsHubData && Array.isArray(state.actionsHubData.items)
      ? state.actionsHubData.items.find((i) => i.cmd_type === cmdType)
      : null;
    if (hubItem && !hubItem.available) state.actionsHubShowLocked = true;
  }
  renderCommandCatalog((search && search.value) || '', previewSelectedCommand);
  if (cmdType) {
    const hit = document.querySelector(`.cmd-item[data-cmd="${cmdType}"]`);
    if (hit) hit.click();
    else {
      const cmdObj = (state.commands || []).find((c) => c.type === cmdType);
      if (cmdObj) {
        if ($('cmd-selected-title')) $('cmd-selected-title').textContent = cmdObj.title || cmdType;
        previewSelectedCommand();
      }
    }
  } else if (search) {
    search.focus();
  }
}

export async function toggleChronicleBookmark(seq) {
  const numSeq = Number(seq || 0);
  if (!numSeq) return;
  if (state.bookmarkedSeqs.has(numSeq)) state.bookmarkedSeqs.delete(numSeq);
  else state.bookmarkedSeqs.add(numSeq);
  persistLocalBookmarks(state.bookmarkedSeqs);
  if (state.bundle && state.bundle.overview) {
    const cur = new Set(Array.isArray(state.bundle.overview.starred_chronicle_seqs) ? state.bundle.overview.starred_chronicle_seqs : []);
    if (state.bookmarkedSeqs.has(numSeq)) cur.add(numSeq);
    else cur.delete(numSeq);
    state.bundle.overview.starred_chronicle_seqs = Array.from(cur);
  }
  renderChronicle((state.bundle && state.bundle.chronicle) || []);
  // Sync with backend silently
  await applyCommand('toggle_star_chronicle', { seq: numSeq }, { silentToast: true, skipRefresh: true });
}

export async function loadMoreChronicle() {
  if (state.chronLoadingMore || state.chronExhausted || !state.bundle) return;
  if (!state.chronicleBefore || state.chronicleBefore <= 1) {
    state.chronExhausted = true;
    renderChronicle(state.bundle.chronicle || []);
    return;
  }
  state.chronLoadingMore = true;
  renderChronicle(state.bundle.chronicle || []);
  try {
    const page = await rpc('query.chronicle', { lang: state.lang, before_seq: state.chronicleBefore, limit: 40 });
    if (page && Array.isArray(page.entries) && page.entries.length > 0) {
      const prevLen = (state.bundle.chronicle || []).length;
      state.bundle.chronicle = mergeChronicleUnique(page.entries, state.bundle.chronicle || []);
      if (state.bundle.chronicle.length === prevLen) state.chronExhausted = true;
    } else {
      state.chronExhausted = true;
    }
  } catch {
    state.chronExhausted = true;
  } finally {
    state.chronLoadingMore = false;
    renderChronicle((state.bundle && state.bundle.chronicle) || []);
  }
}

function applyLocalizedChromeLabels() {
  const ru = state.lang === 'ru';
  const copy = UI_COPY[state.lang] || UI_COPY.en;
  const setText = (id, txt) => { const el = $(id); if (el) el.textContent = txt; };
  const setPlaceholder = (id, txt) => { const el = $(id); if (el) el.placeholder = txt; };
  const setTipAttr = (id, txt, alsoAria = false) => {
    const el = $(id);
    if (!el) return;
    el.title = txt;
    if (alsoAria) el.setAttribute('aria-label', txt);
  };
  const setAriaSel = (sel, txt) => {
    document.querySelectorAll(sel).forEach((el) => { el.setAttribute('aria-label', txt); });
  };
  const setOpts = (id, entries) => {
    const sel = $(id);
    if (!sel || !sel.options) return;
    entries.forEach(([idx, txt]) => {
      if (sel.options[idx]) sel.options[idx].text = txt;
    });
  };

  if (typeof document !== 'undefined') {
    if (document.documentElement) document.documentElement.lang = state.lang || 'en';
    document.title = ru ? 'Birthseed — Рабочая станция симуляции жизни' : 'Birthseed — Life Simulation Workstation';
  }

  updatePlayButtonUI();
  updateBoundaryButtonUI();
  setText('btn-step-1', ru ? '+1м' : '+1m');
  setText('btn-step-3', ru ? '+3м' : '+3m');
  setTipAttr('btn-main-menu', ru ? 'Главное меню' : 'Main Menu', true);
  setTipAttr('btn-play', ru ? 'Старт / Пауза (Пробел)' : 'Play / Pause (Space)');
  setTipAttr('btn-speed', ru ? 'Скорость симуляции (1–5)' : 'Cycle Playback Speed (1–5)');
  setTipAttr('btn-step-1', ru ? 'Шаг на 1 месяц (.)' : 'Advance 1 month (.)');
  setTipAttr('btn-step-3', ru ? 'Промотать 3 месяца подряд' : 'Simulate 3 months live');
  setTipAttr('btn-step-boundary', ru ? 'Симулировать на макс. скорости до события или вехи' : 'Simulate live at max speed until next event or milestone');
  setTipAttr('btn-autopilot', ru ? 'Переключить автопилот' : 'Toggle Autopilot');
  setTipAttr('btn-actions', ru ? 'Центр действий (Ctrl+K или /)' : 'Action Command Palette (Ctrl+K or /)');
  setTipAttr('btn-save', ru ? 'Быстрое сохранение (F5 / Ctrl+S)' : 'Quick Save Snapshot (F5 / Ctrl+S)');
  setTipAttr('btn-settings', ru ? 'Настройки (F2)' : 'Settings (F2)', true);
  setTipAttr('btn-open-vitals', ru ? 'Открыть инспектор состояния (W)' : 'Open Vitals Inspector (W)');
  setTipAttr('btn-notifications', ru ? 'История уведомлений' : 'Notification History');
  setTipAttr('btn-intr-minimize', ru ? 'Свернуть, чтобы осмотреть вкладки' : 'Minimize to inspect tabs');
  setTipAttr('btn-launch-copy-weekly', ru ? 'Скопировать код испытания' : 'Copy Weekly Code');
  setTipAttr('btn-roll-given', ru ? 'Случайное имя' : 'Roll Given Name');
  setTipAttr('btn-roll-surname', ru ? 'Случайная фамилия' : 'Roll Surname');
  setAriaSel('[data-close], #btn-close-in-progress, #btn-close-notif, #btn-confirm-cancel-x', ru ? 'Закрыть' : 'Close');
  setAriaSel('#btn-coaching-dismiss', ru ? 'Скрыть подсказку' : 'Dismiss tip');
  setAriaSel('#btn-menu-close', ru ? 'Вернуться в рабочую станцию' : 'Return to Workstation');
  setAriaSel('.topbar-transport', ru ? 'Управление временем симуляции' : 'Simulation Time Controls');
  setAriaSel('#topbar-win-controls', ru ? 'Управление окном' : 'Window Controls');
  setAriaSel('aside.pane-left', ru ? 'Сводка персонажа' : 'Character Summary');
  setAriaSel('.focus-grid', ru ? 'Фокус месяца' : 'Monthly Focus');
  setAriaSel('section.pane-center', ru ? 'Основная рабочая область' : 'Primary Workspace');
  setAriaSel('#primary-tablist', ru ? 'Разделы рабочей области' : 'Workspace Sections');
  setAriaSel('#minimized-decision-banner', ru ? 'Ожидающее решение' : 'Pending Decision');
  setAriaSel('aside.pane-right', ru ? 'Состояние и связи' : 'Diagnostics and Bonds');
  setAriaSel('#footer-hotkeys', ru ? 'Горячие клавиши' : 'Keyboard Shortcuts');
  setAriaSel('#in-progress-popover', ru ? 'Активные процессы' : 'In Progress');
  setAriaSel('#notif-drawer', ru ? 'Уведомления' : 'Notifications');
  setAriaSel('.launch-mode-tabs', ru ? 'Режим запуска' : 'Launch Mode');
  setAriaSel('#studio-preset-select', ru ? 'Сохранённые пресеты персонажа' : 'Saved Character Presets');
  setAriaSel('#launch-studio-mode', ru ? 'Режим распределения качеств' : 'Attribute Allocation Mode');
  setAriaSel('.settings-tabs', ru ? 'Разделы настроек' : 'Settings Categories');
  setAriaSel('[role="radiogroup"]', ru ? 'Ценовой базис' : 'Price Basis');
  setAriaSel('#panel-story .sub-nav', ru ? 'Разделы истории' : 'Story Views');
  setAriaSel('#panel-life .sub-nav', ru ? 'Разделы жизни' : 'Life Views');
  setAriaSel('#panel-money .sub-nav', ru ? 'Разделы финансов' : 'Money Views');
  setAriaSel('#panel-world .sub-nav', ru ? 'Разделы мира' : 'World Views');
  setAriaSel('#panel-people .sub-nav', ru ? 'Разделы людей и власти' : 'People and Power Views');

  setText('lbl-next-event', state.boundaryRunning ? t('top.stop_event') : t('top.next_event'));
  setText('lbl-autopilot', t('top.auto_off'));
  setText('lbl-actions', t('top.actions'));
  if (!$('btn-save') || !$('btn-save').classList.contains('is-saved')) {
    setText('lbl-save', t('top.save'));
  }
  setText('lbl-vitals-inspect', t('vitals.inspect'));
  setText('dlg-vitals-title', t('vitals.title'));
  setText('lbl-vit-tab-overview', t('vitals.tab.overview'));
  setText('lbl-vit-tab-health', t('vitals.tab.health'));
  setText('lbl-vit-tab-stress', t('vitals.tab.stress'));
  setText('lbl-vit-tab-load', t('vitals.tab.load'));
  setText('lbl-vit-tab-resilience', t('vitals.tab.resilience'));
  setText('lbl-vit-switch-hint', ru ? 'Вкладка' : 'Switch Tab');
  setText('lbl-vit-esc-hint', ru ? 'Закрыть' : 'Close');
  setText('btn-vitals-done', ru ? 'Готово' : 'Done');
  setText('dlg-identity-title', t('identity.title'));
  setText('dlg-biz-launch-title', t('biz.launch_title'));
  setText('dlg-biz-levers-title', t('biz.levers_title'));
  setText('main-menu-subtitle', t('menu.subtitle'));
  setText('lbl-menu-continue', t('menu.continue'));
  setText('lbl-menu-new-life', t('menu.new_life'));
  setText('lbl-menu-new-life-sub', ru ? 'Случайное рождение · Конструктор · Сценарии' : 'Random Birth · Custom Sandbox · Scenarios');
  setText('lbl-menu-load', t('menu.load_life'));
  setText('lbl-menu-hof', t('menu.hall_of_fame'));
  setText('lbl-menu-settings', t('menu.settings'));
  setText('lbl-menu-mods', t('menu.mods'));
  setText('lbl-menu-tutorial', t('menu.tutorial'));
  setText('lbl-menu-exit', t('menu.close'));
  setText('main-menu-meta-stamp', ru ? '186 стран · Макро v4' : '186 Countries · Macro v4');
  setText('lbl-menu-recent-saves', t('menu.recent_saves'));
  setText('btn-menu-manage-saves', t('pane.all'));
  setText('dlg-save-load-title', t('save_load.title'));
  setText('btn-sl-quick-save', t('save_load.quick_save'));
  setText('btn-sl-new-life', t('save_load.new_life'));
  setText('lbl-sl-open-folder', t('save_load.open_folder'));
  setPlaceholder('sl-search', t('save_load.search'));
  document.querySelectorAll('[data-sl-filter]').forEach((b) => {
    const f = b.dataset.slFilter;
    if (f === 'all') b.textContent = t('save_load.filter_all');
    else if (f === 'manual') b.textContent = t('save_load.filter_manual');
    else if (f === 'auto') b.textContent = t('save_load.filter_auto');
    else if (f === 'branch') b.textContent = t('save_load.filter_branch');
    else if (f === 'ironman') b.textContent = t('save_load.filter_ironman');
  });
  setText('lbl-foot-queue', t('foot.planned'));
  setText('lbl-planned-queue-head', t('foot.planned'));
  setText('lbl-in-progress', t('foot.in_progress'));
  setText('lbl-in-progress-head', t('foot.in_progress'));
  setText('lbl-notif-head', t('foot.notifications'));
  setText('lbl-opps-tag', t('opp.actionable'));
  setText('lbl-cmd-enter-hint', t('act.enter_hint'));
  setText('lbl-cmd-esc-hint', ru ? 'Закрыть' : 'Close');
  setText('dlg-packs-title', ru ? 'Моды и языковые пакеты' : 'Mod & Locale Packs');
  setText('lbl-copy-weekly', ru ? 'Копировать код' : 'Copy Code');

  setText('lbl-tab-story', t('nav.story'));
  setText('lbl-tab-life', t('nav.life'));
  setText('lbl-tab-money', t('nav.money'));
  setText('lbl-tab-world', t('nav.world'));
  setText('lbl-tab-people', t('nav.people'));

  setText('lbl-dossier', copy.dossier);
  setText('lbl-focus', t('pane.focus'));
  setText('lbl-cashflow', copy.cashflow);
  setText('lbl-trajectory', copy.trajectory);
  setText('lbl-markets', copy.markets);
  setText('lbl-vitals', copy.vitals);
  setText('lbl-kinship', copy.kinship);
  setText('lbl-opps', copy.opps);

  setText('lbl-cf-nw', t('top.networth'));
  setText('lbl-cf-cash', copy.cfCash);
  setText('lbl-cf-in', copy.cfIn);
  setText('lbl-cf-out', copy.cfOut);
  setText('lbl-cf-net', copy.cfNet);
  setText('lbl-cf-eq', copy.cfEq);
  setText('lbl-cf-debt', copy.cfDebt);

  setText('btn-view-cashflow', t('pane.details'));
  setText('btn-view-trajectory', t('pane.full_chart'));
  setText('btn-view-markets', t('pane.all'));
  setText('btn-view-kinship', t('pane.family_tree'));

  // Story controls
  setText('lbl-memoir-voice', t('story.voice'));
  setText('lbl-memoir-scope', t('story.scope'));
  setText('lbl-export-menu', t('pane.export'));
  setText('lbl-exp-pdf', t('pane.export_pdf'));
  setText('lbl-exp-md', t('pane.export_md'));
  setText('lbl-exp-json', t('pane.export_json'));
  setText('lbl-chron-milestones', t('story.milestones'));
  setText('lbl-add-note', t('story.add_note'));
  setPlaceholder('chron-search', t('story.search'));
  setText('lbl-prev-chap', t('story.prev'));
  setText('lbl-next-chap', t('story.next'));
  setText('btn-toggle-log', t('story.toggle_log'));

  if ($('memoir-voice')) {
    const opts = $('memoir-voice').options;
    if (opts[0]) opts[0].text = t('story.voice_auto');
    if (opts[1]) opts[1].text = t('story.voice_literary');
    if (opts[2]) opts[2].text = t('story.voice_chronicle');
  }
  if ($('memoir-scope')) {
    const opts = $('memoir-scope').options;
    if (opts[0]) opts[0].text = t('story.scope_actor');
    if (opts[1]) opts[1].text = t('story.scope_dynasty');
  }

  // Footer shortcuts (UP-08 PC Strategy Keymap)
  setText('lbl-foot-play', t('foot.play'));
  setText('lbl-foot-step', t('foot.step1'));
  setText('lbl-foot-actions', t('foot.actions'));
  setText('lbl-foot-save', t('foot.save'));
  setText('lbl-foot-load', t('foot.load'));
  setText('lbl-foot-help', t('foot.help'));
  setText('dlg-shortcuts-title', t('help.title'));
  setText('footer-seq', ru ? `Месяц ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}` : `Month ${(state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0}`);

  // Modals
  setText('lbl-intr-badge', t('intr.required'));
  setText('lbl-intr-minimize', t('intr.minimize'));
  setText('min-dec-badge', t('intr.required'));
  setText('btn-reopen-interrupt', t('intr.reopen'));
  setText('dlg-note-title', t('story.note_title'));
  setPlaceholder('note-modal-input', t('story.note_placeholder'));
  setText('btn-note-modal-save', t('story.note_save'));
  setText('btn-note-modal-cancel', t('story.note_cancel'));
  setText('dlg-actions-title', t('act.title'));
  setPlaceholder('cmd-search', t('act.search'));
  setText('btn-cmd-preview', t('act.preview'));
  setText('btn-cmd-apply', t('act.execute'));
  setText('lbl-adv-payload', t('act.adv_payload'));

  // 5-Tab Settings Modal labels
  setText('dlg-settings-title', t('set.title'));
  setText('lbl-set-tab-appearance', t('set.tab.appearance'));
  setText('lbl-set-tab-money', t('set.tab.money'));
  setText('lbl-set-tab-gameplay', t('set.tab.gameplay'));
  setText('lbl-set-tab-audio', t('set.tab.audio'));
  setText('lbl-set-tab-tools', t('set.tab.tools'));
  setText('lbl-set-theme', t('set.theme'));
  setText('lbl-set-lang', t('set.lang'));
  setText('lbl-set-font-scale', t('set.font_scale'));
  setText('lbl-set-currency', t('set.currency'));
  setText('lbl-set-units', t('set.units'));
  setText('lbl-set-price-basis', t('set.price_basis'));
  setText('lbl-pb-nominal', t('set.price_nominal'));
  setText('lbl-pb-nominal-desc', t('set.price_nominal_desc'));
  setText('lbl-pb-real', t('set.price_real'));
  setText('lbl-pb-real-desc', t('set.price_real_desc'));
  setText('lbl-pb-ppp', t('set.price_ppp'));
  setText('lbl-pb-ppp-desc', t('set.price_ppp_desc'));
  setText('lbl-set-play-speed', t('set.play_speed'));
  setText('lbl-set-content-filter', t('set.content_filter'));
  setText('lbl-set-cadence', ru ? 'Шаг хода по умолчанию' : 'Default Cadence');
  setText('lbl-set-storyteller', ru ? 'Темп рассказчика' : 'Storyteller Preset');
  setText('lbl-set-pronoun', ru ? 'Политика местоимений' : 'Pronoun Policy');
  setText('lbl-set-autopilot-preset', ru ? 'Характер автопилота' : 'Autopilot Preset');
  setText('lbl-set-ap-milestones', ru ? 'Паузы автопилота на ключевых вехах' : 'Autopilot Milestone Guardrails');
  setText('lbl-ap-ms-marriage', ru ? 'Брак или предложение' : 'Marriage or proposal');
  setText('lbl-ap-ms-child', ru ? 'Рождение ребёнка или усыновление' : 'Childbirth or adoption');
  setText('lbl-ap-ms-grad', ru ? 'Окончание университета' : 'University graduation');
  setText('lbl-ap-ms-layoff', ru ? 'Увольнение или сокращение' : 'Layoff or termination');
  setText('lbl-ap-ms-arrest', ru ? 'Арест, обвинение или проверка' : 'Arrest, indictment or audit');
  setText('lbl-ap-ms-reloc', ru ? 'Международный переезд' : 'International relocation');
  setText('lbl-ap-ms-illness', ru ? 'Хроническая болезнь или кризис' : 'Chronic illness or crisis');
  setText('lbl-ap-ms-death', ru ? 'Смерть или выбор наследника' : 'Death or heir selection');
  setText('lbl-set-break', t('set.break_reminder'));
  setText('lbl-set-frightening', t('set.frightening'));
  setText('lbl-set-pause-reflect', t('set.pause_reflect'));
  setText('lbl-set-hide-cards', t('set.hide_cards_auto'));
  setText('lbl-set-hints', t('set.tutorial_hints'));
  setText('lbl-set-audio-enabled', t('set.audio_enabled'));
  setText('lbl-set-audio-master', t('set.audio_master'));
  setText('lbl-set-audio-music', t('set.audio_music'));
  setText('lbl-set-audio-sfx', t('set.audio_sfx'));
  setText('lbl-set-open-timelines', t('set.open_timelines'));
  setText('lbl-set-open-tools', t('set.open_tools'));
  setText('lbl-set-open-packs', t('set.open_packs'));
  setText('lbl-set-open-ledger', t('set.open_ledger'));
  setText('lbl-set-replay-tut', t('set.replay_tutorial'));
  setText('btn-save-settings', t('set.apply'));
  setText('btn-settings-cancel', t('set.cancel'));

  // Notifications drawer & Interrupt modal footer
  setText('btn-notif-clear', ru ? 'Очистить' : 'Clear');
  document.querySelectorAll('[data-notif-filter]').forEach((b) => {
    const f = b.dataset.notifFilter;
    if (f === 'all') b.textContent = ru ? 'Все' : 'All';
    else if (f === 'opportunity') b.textContent = t('notif.filter_opp');
    else if (f === 'milestone') b.textContent = ru ? 'Вехи' : 'Milestones';
    else if (f === 'error') b.textContent = ru ? 'Важное' : 'Alerts';
  });
  setText('intr-hotkey-hint', ru ? 'Нажмите 1–9 для выбора · Esc чтобы свернуть' : 'Press 1–9 to choose · Esc to minimize');

  // Timelines Modal labels
  setText('dlg-timelines-title', t('tl.title'));
  setPlaceholder('fork-name-input', t('tl.fork_placeholder'));
  setText('btn-fork-submit', t('tl.fork_btn'));
  setPlaceholder('new-name-input', t('tl.new_placeholder'));
  setText('btn-new-timeline', t('tl.new_btn'));
  setText('lbl-tl-weekly', t('tl.weekly_title'));
  setText('btn-start-weekly', t('tl.start_weekly'));
  setText('btn-start-challenge-code', t('tl.launch_code'));
  setText('lbl-tl-compare', t('tl.compare_title'));
  setText('btn-diff-run', t('tl.compare_btn'));

  // Launch Studio, Tools & Death modal labels
  setText('dlg-launch-title', ru ? 'Новая жизнь · Конструктор 186 стран' : 'New Life · 186-Country Sandbox');
  setText('dlg-tools-title', ru ? 'Повторы, проверка и офлайн-инструменты' : 'Replays, Verification & Offline Tools');
  setText('dlg-death-title', ru ? 'Завершение главы — Наследование' : 'End of Chapter — Succession');
  setText('btn-launch-begin', ru ? 'Начать жизнь' : 'Begin Life');
  setText('btn-launch-reroll', ru ? 'Новый сид' : 'Reroll');
  setText('lbl-launch-ironman', ru ? 'Железная воля' : 'Ironman Lock');
  setText('lbl-launch-weekly', ru ? 'Еженедельное испытание' : 'Weekly Shared-Seed Challenge');
  setText('btn-launch-weekly', ru ? 'Начать испытание' : 'Launch Weekly');
  setText('btn-launch-code', ru ? 'Запуск' : 'Launch');
  setText('lbl-launch-saved', ru ? 'Продолжить сохранённую жизнь' : 'Continue Saved Life');
  setText('lbl-launch-packs', ru ? 'Моды и языковые пакеты' : 'Mod & Locale Packs');
  setText('btn-packs-validate', ru ? 'Проверить пакеты' : 'Validate Packs');
  setPlaceholder('launch-seed-input', ru ? 'Сид · необязательно' : 'Seed · optional');

  // Launch Custom Sandbox Studio controls
  setText('btn-studio-wildcard', ru ? 'Случайная судьба' : 'Wildcard Roll');
  setText('btn-roll-fullname', ru ? 'Случайное имя' : 'Roll Full Name');
  setPlaceholder('studio-preset-name', ru ? 'Название пресета…' : 'Preset name…');
  setText('btn-studio-preset-save', ru ? 'Сохранить' : 'Save');
  setText('btn-studio-preset-delete', ru ? 'Удалить' : 'Delete');
  setPlaceholder('launch-city-search', ru ? 'Поиск по 186 странам и 1 116 городам…' : 'Filter 186 countries / 1,116 cities…');
  setText('th-launch-city', ru ? 'Город / Страна' : 'City / Country');
  setText('th-launch-wage', ru ? 'Медиан. зарплата' : 'Median Wage');
  setText('th-launch-col', ru ? 'Инд. цен' : 'COL');
  setText('th-launch-sel', ru ? 'Выбор' : 'Select');
  setText('lbl-studio-given', ru ? 'Имя' : 'Given Name');
  setText('lbl-studio-patronym', ru ? 'Отчество' : 'Patronymic');
  setText('lbl-studio-surname1', ru ? 'Фамилия' : 'Primary Surname');
  setText('lbl-studio-surname2', ru ? 'Вторая фамилия' : 'Second Surname');
  setPlaceholder('launch-given-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-patronym-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-surname1-en', ru ? 'Авто' : 'Auto');
  setPlaceholder('launch-surname2-en', ru ? 'Авто' : 'Auto');
  setText('btn-roll-given', ru ? 'Бросок' : 'Roll');
  setText('btn-roll-surname', ru ? 'Бросок' : 'Roll');
  setText('lbl-studio-adv-identity', ru ? 'Личность, происхождение и стартовые условия' : 'Identity, Background & Starting Conditions');
  setText('lbl-launch-family-class', ru ? 'Достаток семьи' : 'Family Class');
  setText('lbl-launch-bio-sex', ru ? 'Биологический пол' : 'Biological Sex');
  setText('lbl-launch-gender', ru ? 'Гендерная идентичность' : 'Gender Identity');
  setText('lbl-launch-orientation', ru ? 'Ориентация' : 'Orientation');
  setText('lbl-launch-quick-start', ru ? 'Быстрый старт' : 'Quick-Start');
  setText('lbl-launch-birth-era', ru ? 'Эпоха рождения' : 'Birth Era');
  setText('lbl-launch-birth-month', ru ? 'Месяц рождения' : 'Birth Month');
  setText('lbl-launch-ethnicity', ru ? 'Основная этничность' : 'Primary Ethnicity');
  setText('lbl-launch-sec-ethnicity', ru ? 'Этничность второго родителя' : 'Secondary Parent Ethnicity');
  setText('lbl-launch-religion', ru ? 'Религия' : 'Religion');
  setText('lbl-launch-religiosity', ru ? 'Религиозность' : 'Religiosity');
  setText('lbl-launch-family-struct', ru ? 'Состав семьи' : 'Family Structure');
  setText('lbl-launch-mult-birth', ru ? 'Многоплодие' : 'Multiple Birth');
  setText('lbl-launch-stratum', ru ? 'Социальный слой' : 'Social Stratum');
  setText('lbl-launch-livelihood', ru ? 'Традиционный уклад' : 'Traditional Livelihood');
  setText('lbl-launch-birth-reg', ru ? 'Регистрация рождения' : 'Birth Registration');
  setText('lbl-launch-banking-tier', ru ? 'Доступ к банкам' : 'Banking Tier');
  setText('lbl-launch-disability', ru ? 'Особенности здоровья' : 'Neuro / Disability');
  setText('lbl-launch-age', ru ? 'Стартовый возраст' : 'Start Age');
  setText('lbl-launch-cash', ru ? 'Стартовые средства · USD' : 'Start Cash · USD');
  setPlaceholder('launch-cash-input', ru ? 'По умолч.' : 'Default');
  setOpts('launch-birth-era', [
    [0, ru ? '2026 · Современность' : '2026 · Modern Era'],
    [1, ru ? '2000 · Рубеж тысячелетий' : '2000 · Turn of the Millennium'],
    [2, ru ? '1980 · Эпоха компьютеризации' : '1980 · Disinflation & Computing Boom'],
    [3, ru ? '1960 · Послевоенный подъём' : '1960 · Post-War Expansion'],
  ]);
  setOpts('launch-banking-tier', [
    [0, ru ? 'Авто · по статистике страны' : 'Auto · Global Findex'],
    [1, ru ? 'Банковский счёт' : 'Formal Bank'],
    [2, ru ? 'Мобильный кошелёк' : 'Mobile Money Wallet'],
    [3, ru ? 'Без банковского доступа' : 'Unbanked'],
  ]);
  setText('lbl-studio-adv-attrs', ru ? 'Природные качества (выбор баллов)' : 'Innate Attributes (Optional Point-Buy)');
  setText('lbl-studio-attrs-hdr', ru ? 'Природные качества' : 'Innate Attributes');
  setOpts('launch-studio-mode', [
    [0, ru ? 'Случайное распределение' : 'Sampled Automatically'],
    [1, ru ? 'Свой баланс · 55 очков' : 'Custom · Balanced Point-Buy 55'],
    [2, ru ? 'Песочница · свободные ползунки 1–20' : 'Sandbox · Free Sliders 1–20'],
  ]);
  setText('btn-studio-attrs-reset', ru ? 'Сброс' : 'Reset');
  setText('lbl-studio-attr-int', t('prof.intellect'));
  setText('lbl-studio-attr-phy', t('prof.physique'));
  setText('lbl-studio-attr-cha', t('prof.charisma'));
  setText('lbl-studio-attr-wil', t('prof.willpower'));
  setText('lbl-studio-attr-luk', t('prof.luck'));

  // Tools modal controls
  setText('btn-replay-export', ru ? 'Экспорт повтора JSON' : 'Export Replay JSON');
  setText('btn-tools-export-md', ru ? 'Экспорт мемуаров Markdown' : 'Export Memoir Markdown');
  setText('btn-tools-export-json', ru ? 'Экспорт мемуаров JSON' : 'Export Memoir JSON');
  setText('btn-tools-licenses', ru ? 'Лицензии открытых данных' : 'Open-Data Licenses');
  setText('btn-tools-tutorial', ru ? 'Повторить обучение' : 'Replay Tutorial Tour');
  setText('tools-helpline-footer', ru
    ? 'Офлайн-справочник линий поддержки: +7 495 989-50-50 (РФ) · 116 123 (ЕС/Великобритания) · 988 (США/Канада) · findahelpline.com'
    : 'Offline Crisis Support: 988 US/CA · 116 123 UK/EU · +7 495 989-50-50 RU · findahelpline.com');
  setText('lbl-tools-verify-hdr', ru ? 'Проверка детерминированного повтора' : 'Verify Deterministic Replay Bundle');
  setText('btn-replay-verify', ru ? 'Проверить повтор' : 'Verify Replay');
  setPlaceholder('replay-json-input', ru ? 'Вставьте JSON повтора или выберите файл .json…' : 'Paste exported replay JSON or select a .json file…');
  setText('lbl-tools-licenses-hdr', ru ? 'Лицензии и источники данных' : 'Bundled Licenses & Attributions');

  // Phase 4 & Phase 5 modal static chrome
  setText('lbl-id-step-title', ru ? 'Гендерная идентичность и шаги перехода' : 'Gender & Transition Steps');
  setText('lbl-id-step', ru ? 'Этап' : 'Step');
  setOpts('id-transition-step', [
    [0, ru ? 'Социальный переход' : 'Social Transition'],
    [1, ru ? 'Клиническая поддержка' : 'Clinical / Gender-Affirming Care'],
    [2, ru ? 'Смена юридического маркера' : 'Legal Gender Marker Update'],
  ]);
  setText('lbl-id-target-gender', ru ? 'Целевая гендерная идентичность' : 'Target Gender Identity');
  setOpts('id-target-gender', [
    [0, ru ? 'Женщина' : 'Woman'],
    [1, ru ? 'Мужчина' : 'Man'],
    [2, ru ? 'Небинарная персона' : 'Non-Binary'],
  ]);
  setText('btn-id-transition-apply', ru ? 'Применить этап' : 'Apply Transition Step');
  setText('btn-id-close', ru ? 'Отмена' : 'Cancel');
  setText('lbl-id-nick-title', ru ? 'Личное прозвище' : 'Custom Nickname');
  setPlaceholder('id-nickname-input', ru ? 'Прозвище (необязательно)…' : 'Optional nickname…');
  setText('btn-id-nickname-save', ru ? 'Сохранить прозвище' : 'Save Nickname');

  setText('lbl-biz-launch-sector', ru ? 'Отрасль' : 'Sector');
  setOpts('biz-launch-sector', [
    [0, ru ? 'Технологии' : 'Technology'],
    [1, ru ? 'Потребительский сектор' : 'Consumer & Retail'],
    [2, ru ? 'Финансы' : 'Finance'],
    [3, ru ? 'Здравоохранение' : 'Healthcare'],
    [4, ru ? 'Недвижимость' : 'Real Estate'],
    [5, ru ? 'Энергетика' : 'Energy'],
    [6, ru ? 'Право и консалтинг' : 'Legal & Advisory'],
    [7, ru ? 'Оборона и аэрокосмос' : 'Defense & Aerospace'],
  ]);
  const activeLocalCcy = String(
    (state.bundle && state.bundle.overview && ((state.bundle.overview.cash_local && state.bundle.overview.cash_local.currency) || state.bundle.overview.currency))
    || 'USD',
  ).toUpperCase();
  setText('lbl-biz-launch-capital', ru ? `Стартовый капитал (${activeLocalCcy})` : `Seed Capital (${activeLocalCcy})`);
  setText('lbl-biz-launch-gm', ru ? 'Нанять директора (снижает нагрузку владельца)' : 'Hire General Manager (reduces founder Load)');
  setText('btn-biz-launch-cancel', ru ? 'Отмена' : 'Cancel');
  setText('btn-biz-launch-submit', ru ? 'Открыть бизнес' : 'Launch Business');

  setText('dlg-biz-levers-title', ru ? 'Управление бизнесом' : 'Manage Business');
  setText('lbl-biz-tab-ops', ru ? 'Операции' : 'Operations');
  setText('lbl-biz-tab-capital', ru ? 'Капитал и долг' : 'Capital & Debt');
  setText('lbl-biz-tab-growth', ru ? 'Рост и M&A' : 'Growth & M&A');
  setText('lbl-biz-tab-exit', ru ? 'Преемственность и выход' : 'Succession & Exit');
  setText('lbl-biz-lev-hdr', ru ? 'Штат и операционные рычаги' : 'Staffing & Operating Levers');
  setText('lbl-biz-lev-hc', ru ? 'Штат сотрудников' : 'Headcount');
  setText('lbl-biz-lev-pricing', ru ? 'Ценовой рычаг (от -0.25 до +0.25)' : 'Pricing Lever (-0.25 to +0.25)');
  setText('lbl-biz-lev-marketing', ru ? 'Доля маркетинга (от 0 до 0.50)' : 'Marketing Spend Ratio (0 to 0.50)');
  setText('lbl-biz-lev-reinvest', ru ? 'Доля реинвестирования (от 0 до 1.00)' : 'Reinvestment Ratio (0 to 1.00)');
  setText('lbl-biz-lev-gm', ru ? 'Нанят генеральный директор' : 'General Manager Active');
  setText('btn-biz-levers-apply', ru ? 'Применить параметры' : 'Apply Levers');
  setText('btn-biz-levers-close', ru ? 'Закрыть' : 'Close');
  setText('lbl-biz-inject-hdr', ru ? 'Внести личный капитал' : 'Inject Owner Capital');
  setText('lbl-biz-inject-amount', ru ? `Сумма вложения (${activeLocalCcy})` : `Injection Amount (${activeLocalCcy})`);
  setText('btn-biz-inject-submit', ru ? `Внести капитал (${activeLocalCcy})` : `Inject Capital (${activeLocalCcy})`);

  setText('btn-timelines-close', ru ? 'Закрыть' : 'Close');
  setText('btn-tools-close', ru ? 'Закрыть' : 'Close');
  setText('btn-shortcuts-close', ru ? 'Закрыть' : 'Close');
  setText('btn-sl-close', ru ? 'Закрыть' : 'Close');
  setText('dlg-trade-ticket-title', ru ? 'Заявка на сделку' : 'Trade Ticket');
  setText('dlg-confirm-title', ru ? 'Подтверждение действия' : 'Confirm Action');
  setText('btn-confirm-cancel', ru ? 'Отмена' : 'Cancel');
  setText('btn-confirm-ok', ru ? 'Подтвердить' : 'Confirm');
  setText('dlg-edu-enroll-title', ru ? 'Поступление в университет' : 'University Enrollment');
  setText('dlg-custom-goal-title', ru ? 'Новая личная цель' : 'Add Custom Goal');
  setText('dlg-property-buy-title', ru ? 'Покупка недвижимости и ипотека' : 'Buy Property & Mortgage Calculator');
  setText('dlg-credit-action-title', ru ? 'Кредиты и кредитные линии' : 'Credit & Borrowing');
  setText('dlg-person-detail-title', ru ? 'Досье человека' : 'Person Dossier');
  setText('dlg-social-modal-title', ru ? 'Отношения' : 'Relationships');
  setText('dlg-audit-ledger-title', ru ? 'Аудит баланса двойной записи' : 'Double-Entry Audit Ledger');

  const subLabels = {
    '[data-story-sub="book"]': 'sub.book',
    '[data-story-sub="chronicle"]': 'sub.chronicle',
    '[data-story-sub="dag"]': 'sub.dag',
    '[data-chron-cat="all"]': 'story.filter_all',
    '[data-chron-cat="life"]': 'story.filter_life',
    '[data-chron-cat="career"]': 'story.filter_career',
    '[data-chron-cat="finance"]': 'story.filter_finance',
    '[data-chron-cat="health"]': 'story.filter_health',
    '[data-chron-cat="social"]': 'story.filter_social',
    '[data-chron-cat="civic"]': 'story.filter_civic',
    '[data-chron-cat="world"]': 'story.filter_world',
    '[data-chron-cat="legal"]': 'story.filter_legal',
    '[data-chron-cat="education"]': 'story.filter_education',
    '[data-life-sub="profile"]': 'sub.profile',
    '[data-life-sub="career"]': 'sub.career',
    '[data-life-sub="education"]': 'sub.education',
    '[data-life-sub="health"]': 'sub.health',
    '[data-life-sub="lifestyle"]': 'sub.lifestyle',
    '[data-life-sub="housing"]': 'sub.housing',
    '[data-life-sub="benchmarks"]': 'sub.benchmarks',
    '[data-money-sub="cashflow"]': 'sub.cashflow',
    '[data-money-sub="balance"]': 'sub.balance',
    '[data-money-sub="markets"]': 'sub.markets',
    '[data-money-sub="businesses"]': 'sub.businesses',
    '[data-money-sub="items"]': 'sub.items',
    '[data-money-sub="fo"]': 'sub.fo',
    '[data-world-sub="map"]': 'sub.map',
    '[data-world-sub="news"]': 'sub.world_news',
    '[data-world-sub="remit"]': 'sub.remit',
    '[data-people-sub="social"]': 'sub.social',
    '[data-people-sub="kinship"]': 'sub.kinship',
    '[data-people-sub="secrets"]': 'sub.secrets',
    '[data-people-sub="crime"]': 'sub.crime',
    '[data-people-sub="civic"]': 'sub.civic',
    '[data-people-sub="legacy"]': 'sub.legacy',
    '[data-legacy-sub="estate"]': 'sub.legacy_estate',
    '[data-legacy-sub="hof"]': 'sub.legacy_hof',
    '[data-legacy-sub="bucket"]': 'sub.legacy_bucket',
    '[data-legacy-sub="retirement"]': 'sub.legacy_retirement',
  };
  Object.entries(subLabels).forEach(([sel, key]) => {
    const el = document.querySelector(sel);
    if (el) el.textContent = t(key);
  });
  document.querySelectorAll('.sub-nav-scroll-left').forEach((btn) => {
    btn.setAttribute('aria-label', t('ui.scroll_left'));
  });
  document.querySelectorAll('.sub-nav-scroll-right').forEach((btn) => {
    btn.setAttribute('aria-label', t('ui.scroll_right'));
  });

  updateDesktopChromeLang(state.lang);
}

export function renderPlannedQueue(plannedActions, handlers = {}) {
  const btn = $('foot-btn-queue');
  const cnt = $('foot-queue-count');
  const pop = $('planned-queue-popover');
  const listEl = $('planned-queue-list');
  const list = Array.isArray(plannedActions) ? plannedActions : [];
  const ru = state.lang === 'ru';

  if (btn) {
    btn.classList.toggle('hidden', list.length === 0);
  }
  if (cnt) {
    cnt.textContent = String(list.length);
  }
  if (pop && list.length === 0) {
    pop.classList.add('hidden');
    if (btn) btn.setAttribute('aria-expanded', 'false');
  }
  if (!listEl) return;
  if (!list.length) {
    listEl.innerHTML = `<div class="muted small-note">${esc(ru ? 'Очередь запланированных действий пуста.' : 'No planned actions queued.')}</div>`;
    return;
  }
  listEl.innerHTML = list.map((pa) => {
    const etaTxt = pa.eta_date
      ? `${ru ? 'Исполнение' : 'Executes'}: ${pa.eta_date}`
      : (ru ? 'Выполнится в след. месяце' : 'Executes next month');
    return `
      <div class="planned-queue-item">
        <div class="planned-queue-copy">
          <strong class="small-note">${esc(pa.title || humanizeEnum(pa.command_type))}</strong>
          ${pa.subtitle ? `<span class="muted small-note">${esc(pa.subtitle)}</span>` : ''}
          <span class="muted small-note num">${esc(etaTxt)}</span>
        </div>
        ${pa.cancellable !== false ? `<button class="cmd-btn" data-cancel-queued="${esc(pa.id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>` : ''}
      </div>`;
  }).join('');

  listEl.querySelectorAll('[data-cancel-queued]').forEach((cBtn) => {
    cBtn.addEventListener('click', () => {
      if (handlers.onCancel) handlers.onCancel(cBtn.dataset.cancelQueued);
    });
  });
}

let lastCenterRenderAt = 0;

export function renderAll(opts = {}) {
  if (!state.bundle) return;
  const b = state.bundle;
  const ov = b.overview || {};
  const pf = b.portfolio || {};
  const copy = UI_COPY[state.lang] || UI_COPY.en;

  // Sync backend starred seqs into local Set
  if (Array.isArray(ov.starred_chronicle_seqs)) {
    ov.starred_chronicle_seqs.forEach((s) => state.bookmarkedSeqs.add(Number(s)));
  }

  applyLocalizedChromeLabels();
  applyUIVisibility(b.ui_visibility);
  trackCompletedActiveProcesses(b);
  updateNotificationBadge();

  const settingsDlg = $('dlg-settings');
  if (!settingsDlg || !settingsDlg.open) {
    renderDynamicSettingsOptions();
  }

  renderHUDAndDossier(ov, pf);
  renderRegimeBanner(b, navigateRouteTab);
  renderActiveProcesses(b.active_processes || [], {
    onJump: (route) => {
      if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
      navigateRouteTab(route);
    },
    onCancel: async (proc) => {
      if (proc && proc.cancel_cmd) {
        await applyCommand(proc.cancel_cmd, proc.cancel_payload || {}, { immediate: true });
      }
    },
  });
  renderPlannedQueue(b.planned_actions || [], {
    onCancel: (id) => cancelQueuedAction(id),
  });
  setNotificationHandlers({ onOppAction: handleOpportunityAction, onReopenDecision: reopenInterrupt });
  if ($('notif-drawer') && !$('notif-drawer').classList.contains('hidden')) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
  audioEngine.updateSimState({ ageYears: ov.age_years, alive: ov.alive, stress: ov.stress, iso3: ov.country_iso3 });
  if ($('btn-speed')) $('btn-speed').textContent = `${state.playSpeed || 1}x`;

  renderTrajectorySVG();
  renderMiniMarkets(b.markets || []);
  renderInterrupts(b.interrupts || [], resolveInterrupt, (name) => forkActive(name));
  renderVitals(b.vital_status || {}, applyCommand, (tab) => openVitalsModal(tab));
  if ($('dlg-vitals') && $('dlg-vitals').open) {
    renderVitalsModal(b.vital_status || {}, ov, applyCommand);
  }
  renderKinship(b.contacts || [], copy, openPersonDossier);
  renderTimelines(b.timelines || [], loadTimeline);
  renderOpportunities(b.opportunities || [], copy, handleOpportunityAction);
  renderScenarioOptions(b.scenarios || []);

  // Just-in-time dismissible coaching tip
  const tipBar = $('coaching-tip-bar');
  if (tipBar && state.tutorialHintsEnabled && !window.__birthseedCoachDismissedAll) {
    const tip = evaluateCoachingTip(b, window.__birthseedDismissedTips || (window.__birthseedDismissedTips = new Set()), state.lang);
    if (tip) {
      tipBar.dataset.tipId = tip.id;
      if ($('coaching-tip-text')) $('coaching-tip-text').textContent = tip.text;
      tipBar.classList.remove('hidden');
    } else {
      tipBar.classList.add('hidden');
    }
  } else if (tipBar) {
    tipBar.classList.add('hidden');
  }

  // AUD-18 #4: Throttle heavy center-pane DOM rebuilds at 8x/16x autoplay while preserving scroll position & open inputs!
  const now = Date.now();
  const isFastAutoplay = Boolean(state.playing && Number(state.playSpeed || 1) >= 8 && !opts.forceCenter);
  const centerEl = document.querySelector('.center-scroll');
  const activeInputInCenter = Boolean(
    centerEl && document.activeElement && centerEl.contains(document.activeElement)
    && ['INPUT', 'SELECT', 'TEXTAREA'].includes(document.activeElement.tagName),
  );
  if (isFastAutoplay && (activeInputInCenter || now - lastCenterRenderAt < 140)) {
    if (ov.alive === false && state.deathShownTick !== ov.tick) {
      state.deathShownTick = ov.tick;
      stopAutoPlay(false);
      openDeathDialog();
    }
    return;
  }
  lastCenterRenderAt = now;
  const savedScrollTop = centerEl ? centerEl.scrollTop : 0;

  if (state.activeTab === 'story') {
    renderStoryGroup(b.timelines || [], state.domainViews.world_news);
  } else if (state.activeTab === 'life') {
    renderLifeGroup(state.lifeSub, {
      identity: state.domainViews.identity,
      typology: state.domainViews.typology,
      aspiration_pairs: state.domainViews.aspiration_pairs,
      career: state.domainViews.career,
      creative_studio: state.domainViews.creative_studio,
      inventor_lab: state.domainViews.inventor_lab,
      sports_career: state.domainViews.sports_career,
      education: state.domainViews.education,
      credentials: state.domainViews.credentials,
      lifestyle: state.domainViews.lifestyle,
      subscriptions: state.domainViews.subscriptions,
      agency_rhythm: state.domainViews.agency_rhythm,
      sanctuary: state.domainViews.sanctuary,
      housing: state.domainViews.housing,
      property_quote: state.propQuoteData,
      benchmarks: state.domainViews.benchmarks,
      survival_curve: state.domainViews.survival_curve,
    }, applyCommand, openActionInHub, {
      onSaveAspiration: saveAspirationProfile,
      onExportAlbum: exportPrintableLifeAlbum,
      onRefreshEducation: refreshEducationOptions,
      onRefreshPropertyQuote: refreshPropertyQuote,
      onOpenIdentity: openIdentityModal,
      onOpenLifestyle: () => switchCenterTab('life', 'lifestyle'),
    });
  } else if (state.activeTab === 'money') {
    renderMoneyGroup(state.moneySub, pf, state.fullMarkets || b.markets || [], {
      cashflow: state.domainViews.cashflow,
      tax: state.domainViews.tax,
      balance: state.domainViews.balance,
      loans: state.domainViews.loans,
      markets_ext: state.domainViews.markets_ext,
      businesses: state.domainViews.businesses,
      items: state.domainViews.items,
      garage: state.domainViews.garage,
      fo: state.domainViews.fo,
      ledger: state.domainViews.ledger,
      planner_visa: state.domainViews.planner_visa,
      planner_city: state.domainViews.planner_city,
      planner_fire: state.domainViews.planner_fire,
    }, selectTradeMarket, applyCommand, openActionInHub, {
      onOpenBusinessLaunch: openBusinessLaunchModal,
      onOpenBusinessLevers: openBusinessLeversModal,
      onOpenFireModal: openFireModal,
    });
  } else if (state.activeTab === 'world') {
    renderWorldGroup(state.worldSub, state.worldCountries || b.countries || [], {
      migration_arcs: state.domainViews.migration_arcs,
      mobility: state.domainViews.mobility,
      travel: state.domainViews.travel,
      geo: state.domainViews.geo,
      remit: state.domainViews.remit,
      world_news: state.domainViews.world_news,
      planner_city: state.domainViews.planner_city,
      onSearchGlobalCities: searchGlobalCities,
      onOpenRelocateModal: openWorldRelocateModal,
      onOpenCityCompareModal: openWorldCityCompareModal,
      onOpenTripModal: openWorldTripModal,
      onOpenLangCourseModal: openWorldLangCourseModal,
      onOpenStudyAbroadModal: openWorldStudyAbroadModal,
    }, applyCommand, async (iso) => {
      state.mapSelectedIso = iso;
      const list = state.worldCountries || b.countries || [];
      const target = list.find((c) => c.iso3 === iso);
      if (target) await openWorldRelocateModal(target);
    }, openActionInHub);
  } else if (state.activeTab === 'people') {
    renderPeopleGroup(state.peopleSub, b.contacts || [], {
      social_hub: state.domainViews.social_hub,
      family_tree: state.domainViews.family_tree,
      parenting: state.domainViews.parenting,
      elder_care: state.domainViews.elder_care,
      family_plan: state.domainViews.family_plan,
      secrets: state.domainViews.secrets,
      crime: state.domainViews.crime,
      civic: state.domainViews.civic,
      civil_legal: state.domainViews.civil_legal,
      items: state.domainViews.items,
      garage: state.domainViews.garage,
      gambling: state.domainViews.gambling,
      estate: state.domainViews.estate,
      legacy_hof: state.domainViews.legacy_hof,
      hof_summary: state.domainViews.hof_summary,
      hof_compare: state.domainViews.hof_compare,
      my_grain: state.domainViews.my_grain,
      trophy_wall: state.domainViews.trophy_wall,
      legacy_bucket: state.domainViews.legacy_bucket,
      legacy_retirement: state.domainViews.legacy_retirement,
      multi_country_pensions: state.domainViews.multi_country_pensions,
      planner_fire: state.domainViews.planner_fire,
    }, applyCommand, {
      onOpenPersonDossier: openPersonDossier,
      onOpenFireModal: openFireModal,
      onOpenFamilyPlanning: openFamilyPlanningFlow,
    });
    const vPrev = $('btn-village-prev');
    if (vPrev) {
      vPrev.addEventListener('click', async () => {
        state.villagePage = Math.max(0, Number(state.villagePage || 0) - 1);
        await hydratePeopleSub('legacy');
        renderAll({ forceCenter: true });
      });
    }
    const vNext = $('btn-village-next');
    if (vNext) {
      vNext.addEventListener('click', async () => {
        state.villagePage = Number(state.villagePage || 0) + 1;
        await hydratePeopleSub('legacy');
        renderAll({ forceCenter: true });
      });
    }
    const cmpBtn = $('btn-hof-compare');
    if (cmpBtn) {
      cmpBtn.addEventListener('click', async () => {
        const a = $('hof-cmp-a') && $('hof-cmp-a').value;
        const bId = $('hof-cmp-b') && $('hof-cmp-b').value;
        if (!a || !bId) return;
        state.domainViews.hof_compare = await safeRPC('query.compare_lives', { id_a: a, id_b: bId });
        renderAll({ forceCenter: true });
      });
    }
  }

  if (centerEl && savedScrollTop > 0 && state.playing) {
    centerEl.scrollTop = savedScrollTop;
  }

  if (ov.alive === false && state.deathShownTick !== ov.tick) {
    state.deathShownTick = ov.tick;
    stopAutoPlay(false);
    openDeathDialog();
  }
}

export async function searchGlobalCities(query) {
  state.globalCityQuery = String(query || '').trim();
  try {
    const res = await rpc('query.global_cities', { query: state.globalCityQuery, limit: 20, lang: state.lang });
    state.globalCityResults = Array.isArray(res) ? res : ((res && (res.cities || res.items)) || []);
  } catch (e) {
    state.globalCityResults = [];
    showToast(formatRPCError(e, state.lang), true);
  }
  renderAll();
}

export async function startEvolvedWorld() {
  try {
    const res = await rpc('timeline.evolved_world', {});
    resetTimelineCaches();
    const nextId = (res && (res.timeline_id || res.id)) || '';
    if (nextId) state.timelineId = nextId;
    state.book = null;
    const dlg = $('dlg-death');
    if (dlg && dlg.open) dlg.close();
    await resync();
    return true;
  } catch (e) {
    const msg = formatRPCError(e, state.lang);
    state.lastCommandError = msg;
    showToast(msg, true);
    return false;
  }
}

export async function openDeathDialog() {
  try {
    const [summary, reflection] = await Promise.all([
      rpc('query.life_summary', { lang: state.lang }),
      safeRPC('query.life_reflection', { lang: state.lang }),
    ]);
    renderDeathModal(
      summary,
      reflection,
      async (heirId, petCustody) => {
        stopAutoPlay(false);
        state.minimizedInterruptId = '';
        const payload = { heir_id: heirId };
        if (petCustody) payload.pet_custody_override = petCustody;
        const ok = await submitModalCommand(
          $('dlg-death'),
          (_c, p) => applyCommand('pass_to_heir', p, { immediate: true }),
          'pass_to_heir',
          payload,
          { closeOnSuccess: true },
        );
        return ok;
      },
      () => {
        $('dlg-death').close();
        openLaunchModal();
      },
      () => startEvolvedWorld(),
    );
    const dlg = $('dlg-death');
    const mmEl = $('main-menu-overlay');
    const mainMenuVisible = Boolean(state.mainMenuOpen || (mmEl && !mmEl.classList.contains('hidden')));
    const pdfBtn = $('btn-death-pdf-album');
    if (pdfBtn) pdfBtn.addEventListener('click', () => exportPrintableLifeAlbum());
    if (dlg && !dlg.open && !mainMenuVisible) dlg.showModal();
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function selectTradeMarket(m) {
  state.tradeMarket = m;
  state.tradeLiq = null;
  try {
    state.tradeLiq = await rpc('query.asset_liquidation', { lang: state.lang, market_id: String(m.entity_id || '') });
  } catch {
    state.tradeLiq = null;
  }
  renderAll();
}

export async function handleOpportunityAction(act, oppId) {
  if (act === 'accept') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'full' });
  else if (act === 'pin') await applyCommand('pin_opportunity', { opportunity_id: oppId }, { immediate: true });
  else if (act === 'dismiss') await applyCommand('accept_opportunity', { opportunity_id: oppId, choice_id: 'pass' }, { immediate: true });
}

async function safeRPC(method, params) {
  try { return await rpc(method, params); } catch { return null; }
}

export async function refreshBook() {
  const res = await safeRPC('export.biography', {
    lang: state.lang,
    format: 'json',
    scope: state.memoirScope || 'actor',
    voice: state.memoirVoice || 'auto',
  });
  state.book = (res && res.book) || null;
  state.dirty.book = false;
  if (state.book && state.book.chapters && state.book.chapters.length > 0) {
    if (state.chapterIdx >= state.book.chapters.length) state.chapterIdx = state.book.chapters.length - 1;
  } else {
    state.chapterIdx = 0;
  }
}

export async function hydrateStorySub(sub = state.storySub) {
  state.storySub = sub;
  if (sub === 'book') await refreshBook();
  else if (sub === 'chronicle') {
    const [otd, traj] = await Promise.all([
      safeRPC('query.on_this_day', { lang: state.lang }),
      safeRPC('query.journal_trajectory', { lang: state.lang }),
    ]);
    state.domainViews.on_this_day = otd;
    state.domainViews.player_notes = (traj && traj.meta && Array.isArray(traj.meta.player_notes))
      ? traj.meta.player_notes
      : [];
  } else if (sub === 'news') state.domainViews.world_news = await safeRPC('query.world_news', { lang: state.lang });
}

export async function saveAspirationProfile(choices) {
  try {
    const res = await rpc('sim.save_aspiration_profile', { lang: state.lang, choices });
    if (state.domainViews.typology) {
      state.domainViews.typology.aspiration = res;
    } else {
      state.domainViews.typology = await safeRPC('query.typology', { lang: state.lang });
    }
    renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function exportPrintableLifeAlbum() {
  try {
    const album = await rpc('query.life_album', { lang: state.lang });
    const html = buildPrintableLifeAlbumHTML(album, state.lang);
    const fn = `birthseed_life_album_${state.timelineId || 'life'}.pdf`;
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.exportPDF === 'function') {
      const res = await globalThis.birthseedDesktop.exportPDF(fn, html);
      if (res && res.saved) showToast(state.lang === 'ru' ? 'PDF-альбом сохранён' : 'PDF Life Album saved');
      return;
    }
    const iframe = document.createElement('iframe');
    iframe.style.position = 'fixed';
    iframe.style.right = '0';
    iframe.style.bottom = '0';
    iframe.style.width = '0';
    iframe.style.height = '0';
    iframe.style.border = '0';
    document.body.appendChild(iframe);
    const doc = iframe.contentWindow && iframe.contentWindow.document;
    if (doc) {
      doc.open();
      doc.write(html);
      doc.close();
      iframe.contentWindow.focus();
      iframe.contentWindow.print();
    }
    setTimeout(() => iframe.remove(), 1500);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function hydrateLifeSub(sub = state.lifeSub) {
  if ((sub === 'career' && !isPanelUnlocked('life.career')) || (sub === 'housing' && !isPanelUnlocked('life.housing'))) {
    sub = 'profile';
  }
  state.lifeSub = sub;
  const p = { lang: state.lang };
  if (sub === 'career') markPanelsSeen(['life.career']);
  else if (sub === 'education') markPanelsSeen(['life.education.university']);
  else if (sub === 'health') markPanelsSeen(['life.health.adult']);
  else if (sub === 'housing') markPanelsSeen(['life.housing', 'life.housing.homestead']);
  if (sub === 'profile') {
    const [id, typ, pairs] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.typology', p),
      safeRPC('query.aspiration_pairs', p),
    ]);
    state.domainViews.identity = id;
    state.domainViews.typology = typ;
    state.domainViews.aspiration_pairs = pairs;
  } else if (sub === 'career') {
    const [car, cs, inv, sp] = await Promise.all([
      safeRPC('query.character', p),
      safeRPC('query.creative_studio', p),
      safeRPC('query.inventor_lab', p),
      safeRPC('query.sports_career', p),
    ]);
    state.domainViews.career = car;
    state.domainViews.creative_studio = cs;
    state.domainViews.inventor_lab = inv;
    state.domainViews.sports_career = sp;
  } else if (sub === 'education') {
    const eduParams = {
      lang: state.lang,
      target_country_iso3: (state.eduDraft && state.eduDraft.targetISO3) || '',
      degree_tier: (state.eduDraft && state.eduDraft.degreeTier) || '',
      major_id: (state.eduDraft && state.eduDraft.majorId) || '',
    };
    const [edu, cred] = await Promise.all([safeRPC('query.education', eduParams), safeRPC('query.credentials', p)]);
    state.domainViews.education = edu;
    state.domainViews.credentials = cred;
  } else if (sub === 'health' || sub === 'lifestyle') {
    const [id, life, subs, ar, sanc] = await Promise.all([
      safeRPC('query.identity', p),
      safeRPC('query.lifestyle', p),
      safeRPC('query.subscriptions', p),
      safeRPC('query.agency_rhythm', p),
      safeRPC('query.sanctuary', p),
    ]);
    state.domainViews.identity = id;
    state.domainViews.lifestyle = life;
    state.domainViews.subscriptions = subs;
    state.domainViews.agency_rhythm = ar;
    state.domainViews.sanctuary = sanc;
  } else if (sub === 'housing') {
    const pq = state.propQuoteDraft || {};
    const [hs, sanc, quote] = await Promise.all([
      safeRPC('query.housing', p),
      safeRPC('query.sanctuary', p),
      safeRPC('query.property_quote', {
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
      }),
    ]);
    state.domainViews.housing = hs;
    state.domainViews.sanctuary = sanc;
    state.propQuoteData = quote;
  } else if (sub === 'benchmarks') {
    const [bm, sc] = await Promise.all([safeRPC('query.benchmarks', p), safeRPC('query.survival_curve', p)]);
    state.domainViews.benchmarks = bm;
    state.domainViews.survival_curve = sc;
  }
  state.dirty.life = false;
}

export async function hydrateMoneySub(sub = state.moneySub) {
  if (!isPanelUnlocked('money')) return;
  if (!isPanelUnlocked(`money.${sub}`)) {
    const fallback = ['cashflow', 'balance', 'markets', 'businesses', 'items', 'fo', 'planners', 'ledger'].find((s) => isPanelUnlocked(`money.${s}`));
    if (!fallback) return;
    sub = fallback;
  }
  state.moneySub = sub;
  if (sub === 'items') markPanelsSeen(['money', 'money.items', 'people.items']);
  else markPanelsSeen(['money', `money.${sub}`]);
  const p = { lang: state.lang };
  if (sub === 'cashflow') {
    const [cf, tx] = await Promise.all([safeRPC('query.cashflow', p), safeRPC('query.tax_breakdown', p)]);
    state.domainViews.cashflow = cf;
    state.domainViews.tax = tx;
  } else if (sub === 'balance') {
    const reqs = [
      safeRPC('query.balance_sheet', p),
      safeRPC('query.loans', p),
      safeRPC('query.journal_trajectory', p),
      state.domainViews.housing ? Promise.resolve(state.domainViews.housing) : safeRPC('query.housing', p),
    ];
    const [bal, ln, traj, hs] = await Promise.all(reqs);
    state.domainViews.balance = bal;
    state.domainViews.loans = ln;
    state.domainViews.trajectory_meta = (traj && traj.meta) || {};
    if (hs) state.domainViews.housing = hs;
    if (traj && Array.isArray(traj.items) && traj.items.length) {
      mergeHistoryPts(traj.items.slice(-240).map((pt) => ({
        tick: pt.tick,
        date: pt.date || '',
        nw: Number(pt.net_worth_usd || 0),
        hp: Number(pt.health || 0),
        st: Number(pt.stress || 0),
        income: Number(pt.income_usd || 0),
        expenses: Number(pt.expenses_usd || 0),
        passive: Number(pt.passive_income_usd || 0),
        debt: Number(pt.debt_usd || 0),
      })));
    }
  } else if (sub === 'markets') {
    const [mk, ext] = await Promise.all([safeRPC('query.markets', { lang: state.lang, offset: 0, limit: 60 }), safeRPC('query.markets_extended', p)]);
    state.fullMarkets = mk;
    state.domainViews.markets_ext = ext;
    state.dirty.markets = false;
  } else if (sub === 'businesses') state.domainViews.businesses = await safeRPC('query.businesses', p);
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    state.domainViews.items = it;
    state.domainViews.garage = gar;
  } else if (sub === 'fo') state.domainViews.fo = await safeRPC('query.family_office', p);
  else if (sub === 'ledger') state.domainViews.ledger = await safeRPC('query.sfc_ledger', p);
  else if (sub === 'planners') {
    const pSub = state.plannerSub || 'visa';
    const map = { visa: 'query.planner_visa', city: 'query.planner_city_compare', fire: 'query.planner_tax_fire' };
    state.domainViews[`planner_${pSub}`] = await safeRPC(map[pSub] || map.visa, p);
  }
  state.dirty.money = false;
}

export async function hydrateWorldSub(sub = state.worldSub, isoOverride = '') {
  if (sub === 'planners' || sub === 'mobility' || sub === 'macro') {
    sub = 'map';
  }
  if (sub === 'remit' && !isPanelUnlocked('world.remit')) {
    sub = 'map';
  }
  state.worldSub = sub;
  if (sub === 'remit') markPanelsSeen(['world.remit']);
  const p = { lang: state.lang };
  if (sub === 'map') {
    const worldDirty = Boolean(state.dirty.world);
    const reqs = [];
    if (!state.worldCountries || worldDirty) {
      reqs.push(safeRPC('query.world_map', p).then((wm) => { state.worldCountries = wm; }));
    }
    if (!state.domainViews.migration_arcs || worldDirty) {
      reqs.push(safeRPC('query.migration_arcs', p).then((ma) => { state.domainViews.migration_arcs = ma; }));
    }
    if (!state.domainViews.geo) {
      reqs.push(safeRPC('query.geopolitics', p).then((g) => { state.domainViews.geo = g; }));
    }
    if (!state.domainViews.mobility || worldDirty) {
      reqs.push(safeRPC('query.mobility', { lang: state.lang, target_iso3: isoOverride || state.mapSelectedIso || '' }).then((mb) => { state.domainViews.mobility = mb; }));
    }
    if (reqs.length) await Promise.all(reqs);
    state.dirty.world = false;
  } else if (sub === 'news') {
    const [wn, geo] = await Promise.all([safeRPC('query.world_news', p), safeRPC('query.geopolitics', p)]);
    state.domainViews.world_news = wn;
    state.domainViews.geo = geo;
  } else if (sub === 'geo') state.domainViews.geo = await safeRPC('query.geopolitics', p);
  else if (sub === 'remit') state.domainViews.remit = await safeRPC('query.remittances', p);
}

export async function hydratePeopleSub(sub = state.peopleSub) {
  if (['secrets', 'crime', 'civic', 'items'].includes(sub) && !isPanelUnlocked(`people.${sub}`)) {
    sub = 'social';
  }
  state.peopleSub = sub;
  if (sub === 'social') markPanelsSeen(['people.social.dating', 'people.social.joint_budget']);
  else if (sub === 'kinship') markPanelsSeen(['people.kinship.parenting', 'people.kinship.elder_care']);
  else if (['secrets', 'crime', 'civic', 'items'].includes(sub)) markPanelsSeen([`people.${sub}`]);
  else if (sub === 'legacy') {
    if (state.legacySub === 'estate' && !isPanelUnlocked('people.legacy.estate')) state.legacySub = 'hof';
    if (state.legacySub === 'retirement' && !isPanelUnlocked('people.legacy.retirement')) state.legacySub = 'hof';
    if (state.legacySub === 'estate') markPanelsSeen(['people.legacy.estate']);
    if (state.legacySub === 'retirement') markPanelsSeen(['people.legacy.retirement']);
  }
  const p = { lang: state.lang };
  if (sub === 'social') {
    state.domainViews.social_hub = await safeRPC('query.social_hub', p);
  } else if (sub === 'kinship') {
    const [ft, par, eld, fp] = await Promise.all([
      safeRPC('query.family_tree', p),
      safeRPC('query.parenting', p),
      safeRPC('query.elder_care', p),
      safeRPC('query.family_plan', p),
    ]);
    state.domainViews.family_tree = ft;
    state.domainViews.parenting = par;
    state.domainViews.elder_care = eld;
    state.domainViews.family_plan = fp;
  } else if (sub === 'secrets') state.domainViews.secrets = await safeRPC('query.secrets', p);
  else if (sub === 'crime') {
    const [cr, gar, gam] = await Promise.all([
      safeRPC('query.crime_legal', p),
      safeRPC('query.garage', p),
      safeRPC('query.gambling', p),
    ]);
    state.domainViews.crime = cr;
    state.domainViews.garage = gar;
    state.domainViews.gambling = gam;
  } else if (sub === 'civic') {
    const [cv, cl] = await Promise.all([safeRPC('query.civic', p), safeRPC('query.civil_legal', p)]);
    state.domainViews.civic = cv;
    state.domainViews.civil_legal = cl;
  }
  else if (sub === 'items') {
    const [it, gar] = await Promise.all([
      safeRPC('query.items', p),
      safeRPC('query.garage', p),
    ]);
    state.domainViews.items = it;
    state.domainViews.garage = gar;
  } else if (sub === 'legacy') {
    const lSub = state.legacySub || 'estate';
    if (lSub === 'estate') state.domainViews.estate = await safeRPC('query.estate', p);
    else if (lSub === 'hof') {
      const vOff = Number(state.villagePage || 0) * 36;
      const [hof, hofSum, grain, tw] = await Promise.all([
        safeRPC('query.hall_of_fame', { limit: 30 }),
        safeRPC('query.hall_of_fame_summary', { limit: 50 }),
        safeRPC('query.my_grain', { lang: state.lang, offset: vOff, limit: 36 }),
        safeRPC('query.trophy_wall', p),
      ]);
      state.domainViews.legacy_hof = hof;
      state.domainViews.hof_summary = hofSum;
      state.domainViews.my_grain = grain;
      state.domainViews.trophy_wall = tw;
    } else if (lSub === 'bucket') state.domainViews.legacy_bucket = await safeRPC('query.bucket_list', p);
    else {
      const [ret, mp] = await Promise.all([safeRPC('query.retirement', p), safeRPC('query.multi_country_pensions', p)]);
      state.domainViews.legacy_retirement = ret;
      state.domainViews.multi_country_pensions = mp;
    }
  }
  state.dirty.people = false;
}

export async function hydrateActiveTab() {
  const tasks = [];
  if (state.activeTab === 'story') tasks.push(hydrateStorySub(state.storySub));
  else if (state.activeTab === 'life') tasks.push(hydrateLifeSub(state.lifeSub));
  else if (state.activeTab === 'money') tasks.push(hydrateMoneySub(state.moneySub));
  else if (state.activeTab === 'world') tasks.push(hydrateWorldSub(state.worldSub));
  else if (state.activeTab === 'people') tasks.push(hydratePeopleSub(state.peopleSub));
  // SA-45/SA-47: Keep backend Plan() action availability synced on interactive action tabs
  if (!state.playing && state.activeTab !== 'story') tasks.push(refreshActionsHubIfStale(false));
  await Promise.all(tasks);
}

export async function refreshBundle() {
  if (state.refreshPromise) return state.refreshPromise;
  state.refreshPromise = (async () => {
    const needCountries = state.activeTab === 'world';
    const b = await rpc('query.workstation_bundle', {
      lang: state.lang,
      include_countries: needCountries,
      markets_limit: state.activeTab === 'money' && state.moneySub === 'markets' ? 60 : 5,
    });
    state.bundle = b;
    state.chronExhausted = false;
    if (needCountries && Array.isArray(b.countries)) {
      state.worldCountries = b.countries;
      state.dirty.world = false;
    }
    if (b && b.overview) {
      const ov = b.overview;
      recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
    }
    await hydrateActiveTab();
    renderAll();
  })();
  try { await state.refreshPromise; } finally { state.refreshPromise = null; }
}

export async function resync() {
  const prevTimelineId = state.timelineId;
  const res = await rpc('sim.resync', { lang: state.lang });
  state.headSeq = res.head_seq || 0;
  state.timelineId = res.timeline_id || state.timelineId;
  if (prevTimelineId && state.timelineId && state.timelineId !== prevTimelineId) {
    resetTimelineCaches();
  }
  state.bundle = res.workstation;
  state.chronExhausted = false;
  if (res.workstation && Array.isArray(res.workstation.markets)) state.fullMarkets = res.workstation.markets;
  if (res.workstation && Array.isArray(res.workstation.countries)) state.worldCountries = res.workstation.countries;
  markTabsDirty();
  if (res.workstation && res.workstation.overview) {
    const ov = res.workstation.overview;
    recordTrajectoryPoint(ov.tick, ov.date, safeBigInt(ov.net_worth_reserve), ov.health, ov.stress);
  }
  await Promise.all([hydrateActiveTab(), refreshAutopilotStatus()]);
  renderAll();
}

export function handleTickDeltaPush(delta) {
  const action = classifyTickDeltaPush(delta, state.headSeq, state.advanceInFlight);
  if (action === 'skip') return;
  if (action === 'resync') { resync().catch(() => {}); return; }
  state.headSeq = delta.to_seq || state.headSeq;
  recordTrajectoryPoint(delta.tick, delta.date, safeBigInt(delta.net_worth_usd), delta.health, delta.stress);
  markTabsDirty();
  refreshBundle().catch(() => {});
}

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
    renderAll({ forceCenter: true });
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
  renderAll();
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
  renderAll();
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
      onOppAction: handleOpportunityAction,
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
      onOppAction: handleOpportunityAction,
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
    renderAll({ forceCenter: true });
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
    renderAll({ forceCenter: true });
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
    renderAll({ forceCenter: true });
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
    renderAll({ forceCenter: true });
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
      await refreshLocaleCatalog();
      await refreshActionsHub();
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
  hydrateActiveTab().then(() => renderAll());
}

function launchModalHandlers() {
  return {
    onResume: async (tlId) => {
      const dlg = $('dlg-launch');
      if (dlg && dlg.open) dlg.close();
      await loadTimeline(tlId);
    },
    onTogglePack: async (packId) => togglePackID(packId),
    onStudioContextChange: async () => refreshStudioNamePool(),
  };
}

function collectStudioLaunchPayload() {
  const mode = state.launchMode || 'custom_birth';
  const ironman = Boolean($('launch-ironman-chk') && $('launch-ironman-chk').checked);
  const launch = { mode, ironman };
  const birthEra = (($('launch-birth-era') && $('launch-birth-era').value) || '').trim();
  if (birthEra) launch.birth_era = birthEra;
  if (mode === 'random_birth') {
    launch.birth_region = state.launchRegion || 'whole_world';
  } else if (mode === 'custom_birth') {
    launch.city_def_id = state.launchCityId || '';
    launch.country_iso3 = state.launchCountryIso3 || '';
    launch.family_wealth_class = ($('launch-family-class') && $('launch-family-class').value) || '';
    launch.biological_sex = ($('launch-bio-sex') && $('launch-bio-sex').value) || '';
    launch.gender_identity = ($('launch-gender') && $('launch-gender').value) || '';
    launch.romantic_orientation = ($('launch-orientation') && $('launch-orientation').value) || '';
    launch.quick_start_preset = ($('launch-quick-start') && $('launch-quick-start').value) || '';
    launch.ethnicity_override = ($('launch-ethnicity') && $('launch-ethnicity').value) || '';
    launch.secondary_ethnicity_override = ($('launch-secondary-ethnicity') && $('launch-secondary-ethnicity').value) || '';
    launch.religion_override = ($('launch-religion') && $('launch-religion').value) || '';
    launch.religiosity_override = ($('launch-religiosity') && $('launch-religiosity').value) || '';
    launch.family_structure = ($('launch-family-structure') && $('launch-family-structure').value) || '';
    launch.multiple_birth_mode = ($('launch-multiple-birth') && $('launch-multiple-birth').value) || '';
    launch.social_stratum_override = ($('launch-social-stratum') && $('launch-social-stratum').value) || '';
    launch.traditional_livelihood_override = ($('launch-livelihood') && $('launch-livelihood').value) || '';
    launch.birth_registered_override = ($('launch-birth-reg') && $('launch-birth-reg').value) || '';
    launch.banking_tier_override = ($('launch-banking-tier') && $('launch-banking-tier').value) || '';
    launch.disability_override = ($('launch-disability') && $('launch-disability').value) || '';
    const bmVal = Number(($('launch-birth-month') && $('launch-birth-month').value) || 0);
    if (bmVal >= 1 && bmVal <= 12) launch.birth_month = bmVal;
    const givenEN = (($('launch-given-en') && $('launch-given-en').value) || '').trim();
    const patEN = (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim();
    const sur1EN = (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim();
    const sur2EN = (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim();
    if (givenEN) launch.custom_given_en = givenEN;
    if (state.studioGivenRU && givenEN === state.studioGivenEN) launch.custom_given_ru = state.studioGivenRU;
    if (patEN) launch.custom_patronymic_en = patEN;
    if (state.studioPatronymRU && patEN === state.studioPatronymEN) launch.custom_patronymic_ru = state.studioPatronymRU;
    if (sur1EN) launch.custom_surname1_en = sur1EN;
    if (state.studioSurname1RU && sur1EN === state.studioSurname1EN) launch.custom_surname1_ru = state.studioSurname1RU;
    if (sur2EN) launch.custom_surname2_en = sur2EN;
    if (state.studioSurname2RU && sur2EN === state.studioSurname2EN) launch.custom_surname2_ru = state.studioSurname2RU;
    const studioMode = ($('launch-studio-mode') && $('launch-studio-mode').value) || '';
    if (studioMode) {
      launch.studio_mode = studioMode;
      launch.innate_intellect = Number(($('launch-attr-int') && $('launch-attr-int').value) || 10);
      launch.innate_physique = Number(($('launch-attr-phy') && $('launch-attr-phy').value) || 10);
      launch.innate_charisma = Number(($('launch-attr-cha') && $('launch-attr-cha').value) || 10);
      launch.innate_willpower = Number(($('launch-attr-wil') && $('launch-attr-wil').value) || 10);
      launch.innate_luck = Number(($('launch-attr-luk') && $('launch-attr-luk').value) || 10);
    }
    const ageVal = Number(($('launch-age-input') && $('launch-age-input').value) || 0);
    if (ageVal > 0) launch.starting_age = ageVal;
    const cashMajor = Number(($('launch-cash-input') && $('launch-cash-input').value) || 0);
    if (cashMajor > 0) launch.starting_cash_minor = String(Math.round(cashMajor * 100));
  } else if (mode === 'scenario') {
    launch.scenario_id = state.launchScenarioId || '';
  }
  return launch;
}

function applyLaunchDTOToStudioForm(dto) {
  if (!dto) return;
  const setVal = (id, val) => {
    const el = $(id);
    if (el && val !== undefined && val !== null) el.value = String(val);
  };
  if (dto.country_iso3) state.launchCountryIso3 = dto.country_iso3;
  if (dto.city_def_id) state.launchCityId = dto.city_def_id;
  setVal('launch-family-class', dto.family_wealth_class || '');
  setVal('launch-bio-sex', dto.biological_sex || '');
  setVal('launch-gender', dto.gender_identity || '');
  setVal('launch-orientation', dto.romantic_orientation || '');
  setVal('launch-quick-start', dto.quick_start_preset || '');
  setVal('launch-birth-era', dto.birth_era || '2026');
  setVal('launch-birth-month', dto.birth_month ? String(dto.birth_month) : '');
  setVal('launch-ethnicity', dto.ethnicity_override || '');
  setVal('launch-secondary-ethnicity', dto.secondary_ethnicity_override || '');
  setVal('launch-religion', dto.religion_override || '');
  setVal('launch-religiosity', dto.religiosity_override || '');
  setVal('launch-family-structure', dto.family_structure || 'two_parents');
  setVal('launch-multiple-birth', dto.multiple_birth_mode || '');
  setVal('launch-social-stratum', dto.social_stratum_override || '');
  setVal('launch-livelihood', dto.traditional_livelihood_override || '');
  setVal('launch-birth-reg', dto.birth_registered_override || '');
  setVal('launch-banking-tier', dto.banking_tier_override || '');
  setVal('launch-disability', dto.disability_override || '');
  setVal('launch-given-en', dto.custom_given_en || '');
  setVal('launch-patronym-en', dto.custom_patronymic_en || '');
  setVal('launch-surname1-en', dto.custom_surname1_en || '');
  setVal('launch-surname2-en', dto.custom_surname2_en || '');
  setVal('launch-age-input', dto.starting_age || 0);
  if (dto.starting_cash_minor) {
    setVal('launch-cash-input', Math.round(Number(dto.starting_cash_minor) / 100));
  }
  setVal('launch-studio-mode', dto.studio_mode || '');
  setVal('launch-attr-int', dto.innate_intellect || 10);
  setVal('launch-attr-phy', dto.innate_physique || 10);
  setVal('launch-attr-cha', dto.innate_charisma || 10);
  setVal('launch-attr-wil', dto.innate_willpower || 10);
  setVal('launch-attr-luk', dto.innate_luck || 10);
  if ($('launch-ironman-chk')) $('launch-ironman-chk').checked = Boolean(dto.ironman);
  renderStudioAttributeSummary();
}

export async function refreshStudioNamePool(customSeed) {
  try {
    const req = {
      lang: state.lang,
      iso3: state.launchCountryIso3 || 'USA',
      city_def_id: state.launchCityId || '',
      ethnicity_id: ($('launch-ethnicity') && $('launch-ethnicity').value) || '',
      religion_id: ($('launch-religion') && $('launch-religion').value) || '',
      biological_sex: ($('launch-bio-sex') && $('launch-bio-sex').value) || 'female',
      birth_era: ($('launch-birth-era') && $('launch-birth-era').value) || '2026',
      limit: 50,
      seed: customSeed || (216000 + state.studioRollSeq),
      preview_given_en: (($('launch-given-en') && $('launch-given-en').value) || '').trim(),
      preview_given_ru: (state.studioGivenRU && (($('launch-given-en') && $('launch-given-en').value) || '').trim() === state.studioGivenEN) ? state.studioGivenRU : '',
      preview_patronym_en: (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim(),
      preview_patronym_ru: (state.studioPatronymRU && (($('launch-patronym-en') && $('launch-patronym-en').value) || '').trim() === state.studioPatronymEN) ? state.studioPatronymRU : '',
      preview_surname1_en: (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim(),
      preview_surname1_ru: (state.studioSurname1RU && (($('launch-surname1-en') && $('launch-surname1-en').value) || '').trim() === state.studioSurname1EN) ? state.studioSurname1RU : '',
      preview_surname2_en: (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim(),
      preview_surname2_ru: (state.studioSurname2RU && (($('launch-surname2-en') && $('launch-surname2-en').value) || '').trim() === state.studioSurname2EN) ? state.studioSurname2RU : '',
    };
    const res = await rpc('query.name_pool', req);
    state.studioNamePool = res;
    renderStudioPreview(res);
    return res;
  } catch {
    return null;
  }
}

export async function rollStudioName(part = 'full') {
  state.studioRollSeq = (state.studioRollSeq || 1) + 1;
  const rollSeed = (Date.now() & 0xfffffff) + state.studioRollSeq * 97;
  const res = await refreshStudioNamePool(rollSeed);
  if (!res) return;
  if (part === 'given' || part === 'full') {
    if ($('launch-given-en')) $('launch-given-en').value = res.rolled_given_en || '';
    state.studioGivenEN = res.rolled_given_en || '';
    state.studioGivenRU = res.rolled_given_ru || '';
  }
  if (part === 'surname' || part === 'full') {
    if ($('launch-surname1-en')) $('launch-surname1-en').value = res.rolled_surname1_en || '';
    if ($('launch-surname2-en')) $('launch-surname2-en').value = res.rolled_surname2_en || '';
    state.studioSurname1EN = res.rolled_surname1_en || '';
    state.studioSurname1RU = res.rolled_surname1_ru || '';
    state.studioSurname2EN = res.rolled_surname2_en || '';
    state.studioSurname2RU = res.rolled_surname2_ru || '';
  }
  if (part === 'full' && $('launch-patronym-en')) {
    $('launch-patronym-en').value = res.rolled_patronym_en || '';
    state.studioPatronymEN = res.rolled_patronym_en || '';
    state.studioPatronymRU = res.rolled_patronym_ru || '';
  }
  await refreshStudioNamePool(rollSeed);
}

export async function triggerWildcardRoll() {
  try {
    state.studioRollSeq = (state.studioRollSeq || 1) + 1;
    const res = await rpc('query.wildcard_roll', {
      lang: state.lang,
      seed: (Date.now() & 0xfffffff) + state.studioRollSeq * 131,
    });
    if (!res || !res.launch) return;
    state.launchMode = 'custom_birth';
    applyLaunchDTOToStudioForm(res.launch);
    const noteEl = $('studio-wildcard-note');
    if (noteEl) {
      noteEl.textContent = state.lang === 'ru' ? (res.premise_ru || res.premise_en || '') : (res.premise_en || '');
    }
    await refreshStudioNamePool(res.seed);
    renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function saveStudioPreset() {
  const nameInp = $('studio-preset-name');
  const name = ((nameInp && nameInp.value) || '').trim();
  if (!name) {
    showToast(state.lang === 'ru' ? 'Введите название пресета.' : 'Enter a preset name first.', true);
    return;
  }
  try {
    const launch = collectStudioLaunchPayload();
    launch.mode = 'custom_birth';
    const res = await rpc('presets.save', { name, launch });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
    if (nameInp) nameInp.value = '';
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function selectStudioPreset(presetId) {
  if (!presetId) return;
  const found = (state.studioPresets || []).find((p) => p.id === presetId);
  if (!found || !found.launch) return;
  applyLaunchDTOToStudioForm(found.launch);
  await refreshStudioNamePool();
  renderLaunchModal(state.launchCatalog, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
}

export async function deleteStudioPreset() {
  const sel = $('studio-preset-select');
  const id = (sel && sel.value) || '';
  if (!id) {
    showToast(state.lang === 'ru' ? 'Выберите пресет для удаления.' : 'Select a preset to delete.', true);
    return;
  }
  try {
    const res = await rpc('presets.delete', { id });
    state.studioPresets = (res && res.presets) || [];
    renderStudioPresetsSelect(state.studioPresets);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function openLaunchModal() {
  stopAutoPlay(false);
  closeMainMenu();
  const dlg = $('dlg-launch');
  if (dlg && !dlg.open) dlg.showModal();
  const q = ($('launch-city-search') && $('launch-city-search').value) || '';
  try {
    const [cat, packs, wk, presetsRes] = await Promise.all([
      rpc('query.launch_catalog', { lang: state.lang, query: q, limit: 40 }),
      rpc('packs.list', {}),
      rpc('challenge.weekly', {}),
      rpc('presets.list', {}).catch(() => ({ presets: [] })),
    ]);
    state.launchCatalog = cat;
    state.packsInfo = packs;
    state.weeklySummary = wk;
    state.studioPresets = (presetsRes && presetsRes.presets) || [];
    if (!state.launchCityId && cat && cat.cities && cat.cities.length) {
      state.launchCityId = cat.cities[0].city_id;
      state.launchCountryIso3 = cat.cities[0].country_iso3;
    }
    if (!state.launchScenarioId && cat && cat.scenarios && cat.scenarios.length) {
      state.launchScenarioId = cat.scenarios[0].id;
    }
    renderLaunchModal(cat, packs, wk, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
    await refreshStudioNamePool();
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function searchLaunchCities(query) {
  try {
    const cat = await rpc('query.launch_catalog', { lang: state.lang, query, limit: 40 });
    state.launchCatalog = cat;
    renderLaunchModal(cat, state.packsInfo, state.weeklySummary, (state.bundle && state.bundle.timelines) || [], launchModalHandlers());
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function submitLaunchNewWorld() {
  const btn = $('btn-launch-begin');
  setButtonLoading(btn, true);
  try {
    stopAutoPlay(false);
    const mode = state.launchMode || 'random_birth';
    const seed = (($('launch-seed-input') && $('launch-seed-input').value) || '').trim();
    const launch = collectStudioLaunchPayload();
    let name = state.lang === 'ru' ? 'Новая жизнь' : 'New Life';
    if (mode === 'random_birth') {
      const regObj = state.launchCatalog && Array.isArray(state.launchCatalog.regions)
        ? state.launchCatalog.regions.find((r) => r.key === launch.birth_region)
        : null;
      const regLabel = (regObj && regObj.label) || humanizeEnum(launch.birth_region || 'whole_world');
      name = state.lang === 'ru' ? `Случайное рождение · ${regLabel}` : `Random · ${regLabel}`;
    } else if (mode === 'custom_birth') {
      const countryLabel = launch.country_iso3 ? localizeCountryISO(launch.country_iso3, '', state.lang) : '';
      name = launch.custom_given_en
        ? `${launch.custom_given_en}${launch.custom_surname1_en ? ` ${launch.custom_surname1_en}` : ''}`
        : (countryLabel ? `${state.lang === 'ru' ? 'Конструктор' : 'Studio'} · ${countryLabel}` : (state.lang === 'ru' ? 'Конструктор жизни' : 'Custom Birth Studio'));
    } else if (mode === 'scenario') {
      const scObj = state.launchCatalog && Array.isArray(state.launchCatalog.scenarios)
        ? state.launchCatalog.scenarios.find((s) => s.id === launch.scenario_id)
        : null;
      const scTitle = (scObj && scObj.title) || humanizeEnum(launch.scenario_id || '');
      name = `${state.lang === 'ru' ? 'Сценарий' : 'Scenario'}: ${scTitle}`;
    }
    const res = await rpc('timeline.create', { name, seed, launch });
    resetTimelineCaches();
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id;
    state.bundle = res.workstation;
    markTabsDirty();
    const dlg = $('dlg-launch');
    if (dlg && dlg.open) dlg.close();
    closeMainMenu();
    await hydrateActiveTab();
    renderAll({ forceCenter: true });
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  } finally {
    setButtonLoading(btn, false);
  }
}

export async function togglePackID(packId) {
  if (!state.packsInfo) return;
  const active = new Set(state.packsInfo.enabled_ids || []);
  if (active.has(packId)) active.delete(packId);
  else active.add(packId);
  try {
    const res = await rpc('packs.apply', { pack_ids: Array.from(active) });
    state.headSeq = res.head_seq || 0;
    state.timelineId = res.timeline_id || 'main';
    state.bundle = res.workstation;
    state.packsInfo = await rpc('packs.list', {});
    renderPackManagerCard(state.packsInfo, launchModalHandlers());
    markTabsDirty();
    showToast(`${state.lang === 'ru' ? 'Конфигурация пакетов обновлена' : 'Updated pack configuration'} · ${packId}`);
    await hydrateActiveTab();
    renderAll();
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function validateAllPacks() {
  try {
    const rep = await rpc('packs.validate', {});
    if (rep.ok) showToast(`${state.lang === 'ru' ? 'Пакеты проверены' : 'Pack validation OK'} · ${(rep.order || []).join(', ')}`);
    else showToast(`${state.lang === 'ru' ? 'Найдено проблем в пакетах' : 'Pack validation issues'}: ${(rep.diagnostics || []).length}`, true);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function exportActiveReplay() {
  try {
    const res = await rpc('replay.export', { timeline_id: state.timelineId });
    const raw = JSON.stringify(res.bundle || {}, null, 2);
    if (typeof globalThis.birthseedDesktop !== 'undefined' && typeof globalThis.birthseedDesktop.saveTextFile === 'function') {
      await globalThis.birthseedDesktop.saveTextFile(`birthseed_replay_${state.timelineId}.json`, raw);
    } else {
      const blob = new Blob([raw], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_replay_${state.timelineId}.json`;
      a.click();
      URL.revokeObjectURL(url);
    }
    showToast(`${state.lang === 'ru' ? 'Экспортирован повтор' : 'Exported deterministic replay'} · ${state.timelineId}`);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

export async function verifyReplayJSON(rawText) {
  try {
    const parsed = JSON.parse(rawText);
    const rep = await rpc('replay.verify', { bundle: parsed });
    renderReplayVerifyReport(rep);
    showToast(
      rep.verified
        ? (state.lang === 'ru' ? 'Повтор проверен побитово' : 'Replay verified bit-exact')
        : `${state.lang === 'ru' ? 'Расхождение повтора' : 'Replay mismatch'}: ${rep.error || 'failed'}`,
      !rep.verified,
    );
  } catch (e) {
    showToast(`${state.lang === 'ru' ? 'Некорректный JSON повтора' : 'Invalid replay JSON'}: ${e.message}`, true);
  }
}

export async function loadBundledLicenses() {
  try {
    const res = await rpc('meta.licenses', {});
    renderLicensesModalText(res);
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

// Editorial Main Menu Overlay (UP-05 / PT-01 / SA-50 zero-flicker reveal)
export async function openMainMenu() {
  stopAutoPlay(false);
  const el = $('main-menu-overlay');
  if (!el) return;
  state.mainMenuOpen = true;
  // SA-43: Never allow top-layer <dialog> interrupts or death modals to trap clicks over Main Menu
  const intrDlg = $('dlg-interrupt');
  if (intrDlg && intrDlg.open) intrDlg.close();
  const deathDlg = $('dlg-death');
  if (deathDlg && deathDlg.open) deathDlg.close();
  const menuOpts = (wk, hof) => ({
    weekly: wk,
    hof: Array.isArray(hof) ? hof : ((hof && (hof.items || hof.lives)) || []),
    onStartWeekly: async () => {
      closeMainMenu();
      await startChallenge('');
    },
    onLoadTimeline: async (id) => {
      closeMainMenu();
      await loadTimeline(id);
    },
  });
  try {
    const [res, wk, hof] = await Promise.all([
      safeRPC('timeline.list', {}),
      safeRPC('challenge.weekly', {}),
      safeRPC('query.hall_of_fame', { limit: 3 }),
    ]);
    if (wk) state.weeklySummary = wk;
    const tls = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
    renderMainMenu(tls, state.bundle, menuOpts(wk, hof));
  } catch {
    renderMainMenu((state.bundle && state.bundle.timelines) || [], state.bundle, menuOpts(state.weeklySummary, []));
  }
  if (state.mainMenuOpen) {
    el.classList.remove('hidden');
    if (typeof document !== 'undefined' && document.documentElement) {
      document.documentElement.removeAttribute('data-boot-menu');
    }
  }
}

export function closeMainMenu() {
  const el = $('main-menu-overlay');
  state.mainMenuOpen = false;
  state.mainMenuDismissed = true;
  if (el) el.classList.add('hidden');
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.removeAttribute('data-boot-menu');
  }
}

// Dedicated Mod & Locale Pack Manager Modal (relocated out of #dlg-launch per PT-02)
export async function openPacksModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-packs');
  if (dlg && !dlg.open) dlg.showModal();
  try {
    const packs = await rpc('packs.list', {});
    state.packsInfo = packs;
    renderPackManagerCard(packs, launchModalHandlers());
  } catch (e) {
    showToast(formatRPCError(e, state.lang), true);
  }
}

let cachedSaveLoadTimelines = [];
let cachedSaveLoadActiveId = '';

export function rerenderSaveLoadModal() {
  const dlg = $('dlg-save-load');
  const ru = state.lang === 'ru';
  renderSaveLoadModal(cachedSaveLoadTimelines, cachedSaveLoadActiveId || state.timelineId, {
    onLoad: async (id) => {
      if (dlg && dlg.open) dlg.close();
      await loadTimeline(id);
    },
    onFork: async () => {
      if (dlg && dlg.open) dlg.close();
      await forkActive('');
    },
    onRename: async (id) => {
      const target = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const curName = String(target.name || target.actor_name || '').trim();
      const rDlg = ensureModalDialog('dlg-rename-timeline', ru ? 'Переименовать сохранение' : 'Rename Timeline', { sizeClass: 'modal-narrow' });
      const rBody = $('dlg-rename-timeline-body');
      const rFoot = $('dlg-rename-timeline-foot');
      if (!rDlg || !rBody) return;
      rBody.innerHTML = `
        <div id="rename-tl-error" class="modal-inline-error hidden" role="alert"></div>
        <label class="field-label" for="rename-tl-input"><span>${esc(ru ? 'Новое название' : 'New Timeline Name')}</span>
          <input id="rename-tl-input" class="text-input" type="text" maxlength="64" value="${esc(curName)}" placeholder="${esc(ru ? 'Введите название…' : 'Enter timeline name…')}">
        </label>`;
      const footHTML = `
        <button class="cmd-btn" data-close="dlg-rename-timeline" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-rename-tl-save" class="cmd-btn cmd-primary" type="button">${esc(ru ? 'Сохранить' : 'Rename')}</button>`;
      if (rFoot) {
        rFoot.classList.remove('hidden');
        rFoot.innerHTML = footHTML;
      } else {
        rBody.innerHTML += `<div class="modal-btn-row modal-footer-inline divider-top">${footHTML}</div>`;
      }
      const fScope = rFoot || rBody;
      fScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => { if (rDlg.open) rDlg.close(); }));
      const saveBtn = fScope.querySelector('#btn-rename-tl-save');
      const errEl = rBody.querySelector('#rename-tl-error');
      if (saveBtn) {
        saveBtn.addEventListener('click', async () => {
          const nextName = ((rBody.querySelector('#rename-tl-input') || {}).value || '').trim();
          if (!nextName) {
            setModalError(errEl, ru ? 'Введите непустое название.' : 'Please enter a non-empty name.');
            return;
          }
          setButtonLoading(saveBtn, true);
          try {
            await rpc('timeline.rename', { timeline_id: id, name: nextName });
            if (rDlg.open) rDlg.close();
            const listRes = await safeRPC('timeline.list', {});
            if (listRes && Array.isArray(listRes.timelines)) {
              cachedSaveLoadTimelines = listRes.timelines;
              cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
            }
            rerenderSaveLoadModal();
            if (id === state.timelineId) await refreshBundle();
          } catch (e) {
            setModalError(errEl, formatRPCError(e, state.lang));
          } finally {
            setButtonLoading(saveBtn, false);
          }
        });
      }
      if (!rDlg.open && typeof rDlg.showModal === 'function') rDlg.showModal();
    },
    onDelete: async (id) => {
      const target = cachedSaveLoadTimelines.find((x) => x && x.id === id) || {};
      const label = String(target.actor_name || target.name || id).trim();
      const ok = await confirmDialog({
        title: ru ? 'Удалить сохранение?' : 'Delete Saved Timeline?',
        message: ru
          ? `Сохранение «${label}» будет безвозвратно удалено из локальной базы.`
          : `Saved timeline "${label}" will be permanently deleted from local storage.`,
        confirmLabel: ru ? 'Удалить' : 'Delete Save',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (!ok) return;
      try {
        await rpc('timeline.delete', { timeline_id: id });
        const listRes = await safeRPC('timeline.list', {});
        if (listRes && Array.isArray(listRes.timelines)) {
          cachedSaveLoadTimelines = listRes.timelines;
          cachedSaveLoadActiveId = listRes.active_timeline_id || state.timelineId;
        } else {
          cachedSaveLoadTimelines = cachedSaveLoadTimelines.filter((x) => x && x.id !== id);
        }
        rerenderSaveLoadModal();
      } catch (e) {
        showToast(formatRPCError(e, state.lang), true);
      }
    },
  });
}

// Save / Load Manager Modal [F9] (UP-59 / UP-60 / PT-37)
export async function openSaveLoadModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-save-load');
  if (dlg && !dlg.open) dlg.showModal();
  const res = await safeRPC('timeline.list', {});
  cachedSaveLoadTimelines = (res && Array.isArray(res.timelines)) ? res.timelines : ((state.bundle && state.bundle.timelines) || []);
  cachedSaveLoadActiveId = (res && res.active_timeline_id) || state.timelineId;
  rerenderSaveLoadModal();
}

// 5-Tab Vitals & Wellbeing Inspector Modal [W] (UP-06 / UP-31)
export function openVitalsModal(tabKey = 'overview') {
  state.vitalsTab = tabKey || 'overview';
  const b = state.bundle || {};
  renderVitalsModal(b.vital_status || {}, b.overview || {}, applyCommand);
  const dlg = $('dlg-vitals');
  if (dlg && !dlg.open) dlg.showModal();
}

// Dedicated Identity & Transition Modal (UP-71)
export function openIdentityModal() {
  stopAutoPlay(false);
  const ov = (state.bundle && state.bundle.overview) || {};
  const nickInp = $('id-nickname-input');
  if (nickInp) nickInp.value = ov.custom_nickname || '';
  const dlg = $('dlg-identity');
  if (dlg && !dlg.open) dlg.showModal();
}

// Business Launch Modal (P0-1 / SA-34 / V32-UI-06)
export async function refreshBusinessLaunchPreview() {
  const prevEl = $('biz-launch-preview');
  if (!prevEl) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const cityId = Number(ov.city_id || 0);
  const sector = ($('biz-launch-sector') && $('biz-launch-sector').value) || 'tech';
  const capLocal = Math.max(100, Number(($('biz-launch-capital') && $('biz-launch-capital').value) || 25000));
  const hireGM = Boolean($('biz-launch-gm') && $('biz-launch-gm').checked);
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта и шансов…' : 'Calculating preview & odds…')}</span>`;
  try {
    const res = await rpc('sim.preview', {
      lang: state.lang,
      type: 'start_business',
      payload: {
        city_id: cityId,
        sector_id: sector,
        seed_capital: Math.round(capLocal * 100),
        hire_manager: hireGM,
      },
    });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

export function openBusinessLaunchModal() {
  stopAutoPlay(false);
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const localCcy = String((ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  if ($('lbl-biz-launch-capital')) {
    $('lbl-biz-launch-capital').textContent = ru ? `Стартовый капитал (${localCcy})` : `Seed Capital (${localCcy})`;
  }
  setModalError($('biz-launch-error'), '');
  const dlg = $('dlg-business-launch');
  if (dlg && !dlg.open) dlg.showModal();
  refreshBusinessLaunchPreview();
}

export async function submitBusinessLaunchForm() {
  const ov = (state.bundle && state.bundle.overview) || {};
  const cityId = Number(ov.city_id || 0);
  const sector = ($('biz-launch-sector') && $('biz-launch-sector').value) || 'tech';
  const capLocal = Math.max(100, Number(($('biz-launch-capital') && $('biz-launch-capital').value) || 25000));
  const hireGM = Boolean($('biz-launch-gm') && $('biz-launch-gm').checked);
  await submitModalCommand(
    $('dlg-business-launch'),
    () => applyCommand('start_business', {
      city_id: cityId,
      sector_id: sector,
      seed_capital: Math.round(capLocal * 100),
      hire_manager: hireGM,
    }),
    'start_business',
    {},
    {
      errorEl: $('biz-launch-error'),
      submitBtn: $('btn-biz-launch-submit'),
      closeOnSuccess: true,
    },
  );
}

// Unified Tabbed Business Management Modal (P0-2 / V32-UI-20)
let activeLeversBusiness = null;
let activeLeversTab = 'ops';

export function switchBusinessLeversTab(tabKey = 'ops') {
  activeLeversTab = ['ops', 'capital', 'growth', 'exit'].includes(tabKey) ? tabKey : 'ops';
  document.querySelectorAll('[data-biz-tab]').forEach((b) => {
    const on = b.dataset.bizTab === activeLeversTab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });
  ['ops', 'capital', 'growth', 'exit'].forEach((k) => {
    const pane = $(`biz-pane-${k}`);
    if (pane) pane.classList.toggle('hidden', k !== activeLeversTab);
  });
  const applyBtn = $('btn-biz-levers-apply');
  if (applyBtn) applyBtn.classList.toggle('hidden', activeLeversTab !== 'ops');
  if (activeLeversTab === 'ops') refreshBusinessOpsPreview();
  if (activeLeversTab === 'capital') refreshBusinessCapitalPreview();
}

export async function refreshBusinessOpsPreview() {
  const prevEl = $('biz-ops-preview');
  if (!prevEl || !activeLeversBusiness) return;
  const ru = state.lang === 'ru';
  const payload = {
    business_id: Number(activeLeversBusiness.entity_id),
    headcount: Math.max(0, Number(($('biz-lev-hc') && $('biz-lev-hc').value) || activeLeversBusiness.headcount || 0)),
    pricing_lever: Number(($('biz-lev-pricing') && $('biz-lev-pricing').value) ?? activeLeversBusiness.pricing_lever ?? 0),
    marketing_lever: Number(($('biz-lev-marketing') && $('biz-lev-marketing').value) ?? activeLeversBusiness.marketing_lever ?? 0.1),
    reinvest_lever: Number(($('biz-lev-reinvest') && $('biz-lev-reinvest').value) ?? activeLeversBusiness.reinvest_lever ?? 0.2),
    has_gm: Boolean($('biz-lev-gm') && $('biz-lev-gm').checked),
  };
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
  try {
    const res = await rpc('sim.preview', { lang: state.lang, type: 'set_business_levers', payload });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

export async function refreshBusinessCapitalPreview() {
  const prevEl = $('biz-capital-preview');
  if (!prevEl || !activeLeversBusiness) return;
  const ru = state.lang === 'ru';
  const amtMajor = Math.max(100, Number(($('biz-inject-amount') && $('biz-inject-amount').value) || 10000));
  prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
  try {
    const res = await rpc('sim.preview', {
      lang: state.lang,
      type: 'inject_business_capital',
      payload: { business_id: Number(activeLeversBusiness.entity_id), amount: Math.round(amtMajor * 100) },
    });
    prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
  } catch {
    prevEl.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
  }
}

function renderBusinessLeversSubTabs(biz, bizCcy) {
  const ru = state.lang === 'ru';
  const bid = Number(biz.entity_id);
  const dlg = $('dlg-business-levers');
  const errEl = $('biz-levers-error');

  // Inject presets
  const presetsWrap = $('biz-inject-presets');
  if (presetsWrap) {
    presetsWrap.innerHTML = [5000, 25000, 100000, 500000].map((v) => (
      `<button class="cmd-btn" type="button" data-biz-inj-preset="${v}">${esc(v.toLocaleString('en-US'))} ${esc(bizCcy)}</button>`
    )).join('');
    presetsWrap.querySelectorAll('[data-biz-inj-preset]').forEach((b) => {
      b.addEventListener('click', () => {
        if ($('biz-inject-amount')) $('biz-inject-amount').value = String(b.dataset.bizInjPreset);
        refreshBusinessCapitalPreview();
      });
    });
  }

  // Tab 2: Debt & Equity Financing
  const debtSec = $('biz-debt-section');
  if (debtSec) {
    debtSec.innerHTML = `
      <div class="section-title">${esc(ru ? 'Корпоративный долг и раунд финансирования' : 'Corporate Debt & Equity Round')}</div>
      <label class="field-label" for="biz-debt-amount">
        <span>${esc(ru ? `Сумма кредита (${bizCcy})` : `Debt Facility Amount (${bizCcy})`)}</span>
        <input id="biz-debt-amount" class="text-input num" type="number" min="1000" step="5000" value="50000">
      </label>
      <div id="biz-debt-preview" class="preview-box muted small-note">${esc(ru ? 'Укажите сумму для расчёта условий.' : 'Enter an amount to preview terms.')}</div>
      <div class="action-row">
        <button id="btn-biz-take-debt" class="cmd-btn" type="button">${esc(ru ? `Взять кредит (${bizCcy})` : `Take Debt (${bizCcy})`)}</button>
        <button id="btn-biz-raise-round" class="cmd-btn" type="button">${esc(ru ? 'Привлечь раунд инвестиций' : 'Raise Equity Round')}</button>
      </div>`;
    const debtInp = debtSec.querySelector('#biz-debt-amount');
    const debtPrev = debtSec.querySelector('#biz-debt-preview');
    const refreshDebtPrev = async () => {
      if (!debtPrev) return;
      const amt = Math.max(1000, Number((debtInp && debtInp.value) || 50000));
      try {
        const res = await rpc('sim.preview', { lang: state.lang, type: 'take_business_debt', payload: { business_id: bid, amount: Math.round(amt * 100) } });
        debtPrev.innerHTML = renderPreviewSummaryHTML(res, state.lang);
      } catch {
        debtPrev.innerHTML = `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
      }
    };
    if (debtInp) debtInp.addEventListener('input', refreshDebtPrev);
    const takeBtn = debtSec.querySelector('#btn-biz-take-debt');
    if (takeBtn) {
      takeBtn.addEventListener('click', () => {
        const amt = Math.max(1000, Number((debtInp && debtInp.value) || 50000));
        submitModalCommand(dlg, () => applyCommand('take_business_debt', { business_id: bid, amount: Math.round(amt * 100) }), 'take_business_debt', {}, { errorEl: errEl, submitBtn: takeBtn });
      });
    }
    const roundBtn = debtSec.querySelector('#btn-biz-raise-round');
    if (roundBtn) {
      roundBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('raise_funding_round', { business_id: bid, secondary_pct: 0 }), 'raise_funding_round', {}, { errorEl: errEl, submitBtn: roundBtn });
      });
    }
  }

  // Tab 3: Growth, M&A & Co-Founders (with explicit target pickers — V32-UI-13 / V32-UI-20)
  const growthSec = $('biz-growth-section');
  if (growthSec) {
    const countries = (state.worldCountries || (state.bundle && state.bundle.countries) || []);
    const subTargets = countries.length
      ? countries.slice(0, 60).map((c) => ({ iso3: c.iso3, name: c.country_name || localizeCountryISO(c.iso3, c.iso3, state.lang) }))
      : ['SGP', 'GBR', 'DEU', 'CHE', 'USA', 'ARE', 'NLD', 'IRL', 'JPN'].map((iso) => ({ iso3: iso, name: localizeCountryISO(iso, iso, state.lang) }));
    const adultContacts = ((state.bundle && state.bundle.contacts) || []).filter((c) => c && c.alive !== false && Number(c.age_years ?? 18) >= 18);
    const mkts = ((state.domainViews && state.domainViews.markets && state.domainViews.markets.items) || (state.bundle && state.bundle.markets) || []);
    growthSec.innerHTML = `
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Международная экспансия и франшиза' : 'Foreign Subsidiary & Franchising')}</div>
        <div class="form-row">
          <select id="biz-sub-country" class="text-input">${subTargets.map((c) => `<option value="${esc(c.iso3)}">${esc(c.name)}</option>`).join('')}</select>
          <button id="btn-biz-foreign-sub" class="cmd-btn" type="button">${esc(ru ? 'Открыть филиал' : 'Open Foreign Sub')}</button>
          <button id="btn-biz-franchise" class="cmd-btn" type="button">${esc(ru ? 'Франшиза' : 'Franchise')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Пригласить сооснователя' : 'Recruit Co-Founder')}</div>
        ${adultContacts.length ? `
          <div class="form-row">
            <select id="biz-cofounder-select" class="text-input">${adultContacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name || `#${c.entity_id}`)}</option>`).join('')}</select>
            <input id="biz-cofounder-bps" class="text-input u-mw-96 num" type="number" min="100" max="4900" step="100" value="1500" title="${esc(ru ? 'Доля в базисных пунктах (1500 = 15%)' : 'Equity in bps (1500 = 15%)')}">
            <button id="btn-biz-cofounder" class="cmd-btn" type="button">${esc(ru ? 'Пригласить' : 'Recruit')}</button>
          </div>` : `<div class="muted small-note">${esc(ru ? 'Нет подходящих совершеннолетних контактов для приглашения.' : 'No eligible adult contacts available to recruit.')}</div>`}
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Поглощение компании (M&A)' : 'Acquire Firm (M&A)')}</div>
        ${mkts.length ? `
          <div class="form-row">
            <select id="biz-acquire-select" class="text-input">${mkts.map((m) => `<option value="${esc(m.entity_id)}">${esc(m.name || m.ticker || `#${m.entity_id}`)}</option>`).join('')}</select>
            <button id="btn-biz-acquire" class="cmd-btn" type="button">${esc(ru ? 'Поглотить' : 'Acquire Firm')}</button>
          </div>` : `<div class="muted small-note">${esc(ru ? 'Откройте раздел «Рынки», чтобы выбрать целевую компанию.' : 'Open Markets first to load acquisition targets.')}</div>`}
      </div>`;
    const subBtn = growthSec.querySelector('#btn-biz-foreign-sub');
    if (subBtn) {
      subBtn.addEventListener('click', () => {
        const iso = (growthSec.querySelector('#biz-sub-country') && growthSec.querySelector('#biz-sub-country').value) || 'SGP';
        submitModalCommand(dlg, () => applyCommand('open_foreign_subsidiary', { business_id: bid, target_iso3: iso }), 'open_foreign_subsidiary', {}, { errorEl: errEl, submitBtn: subBtn });
      });
    }
    const franBtn = growthSec.querySelector('#btn-biz-franchise');
    if (franBtn) {
      franBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('launch_franchise_network', { business_id: bid }), 'launch_franchise_network', {}, { errorEl: errEl, submitBtn: franBtn });
      });
    }
    const cfBtn = growthSec.querySelector('#btn-biz-cofounder');
    if (cfBtn) {
      cfBtn.addEventListener('click', () => {
        const cid = Number((growthSec.querySelector('#biz-cofounder-select') && growthSec.querySelector('#biz-cofounder-select').value) || 0);
        const bps = Math.max(100, Math.min(4900, Number((growthSec.querySelector('#biz-cofounder-bps') && growthSec.querySelector('#biz-cofounder-bps').value) || 1500)));
        if (cid > 0) {
          submitModalCommand(dlg, () => applyCommand('recruit_cofounder', { business_id: bid, person_id: cid, equity_bps: bps }), 'recruit_cofounder', {}, { errorEl: errEl, submitBtn: cfBtn });
        }
      });
    }
    const acqBtn = growthSec.querySelector('#btn-biz-acquire');
    if (acqBtn) {
      acqBtn.addEventListener('click', () => {
        const tid = Number((growthSec.querySelector('#biz-acquire-select') && growthSec.querySelector('#biz-acquire-select').value) || 0);
        if (tid > 0) {
          submitModalCommand(dlg, () => applyCommand('acquire_firm', { buyer_business_id: bid, target_firm_id: tid, funding_mix: 'cash' }), 'acquire_firm', {}, { errorEl: errEl, submitBtn: acqBtn });
        }
      });
    }
  }

  // Tab 4: Succession, IPO & Exit
  const exitSec = $('biz-exit-section');
  if (exitSec) {
    exitSec.innerHTML = `
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Выход на биржу и передача наследнику' : 'IPO & Family Succession')}</div>
        <div class="action-row">
          <button id="btn-biz-ipo" class="cmd-btn" type="button">${esc(ru ? 'Провести IPO' : 'Launch IPO')}</button>
          <button id="btn-biz-handover" class="cmd-btn" type="button">${esc(ru ? 'Передать наследнику' : 'Handover to Heir')}</button>
        </div>
      </div>
      <div class="sub-card form-stack">
        <div class="section-title">${esc(ru ? 'Продажа или закрытие компании' : 'Sell or Exit Business')}</div>
        <div class="muted small-note">${esc(ru ? 'Полный выход ликвидирует вашу долю и переводит выручку на личный счёт.' : 'Exiting sells your ownership stake and credits proceeds to your personal account.')}</div>
        <div class="action-row">
          <button id="btn-biz-exit-now" class="cmd-btn cmd-danger" type="button">${esc(ru ? 'Выйти из бизнеса' : 'Exit Business')}</button>
        </div>
      </div>`;
    const ipoBtn = exitSec.querySelector('#btn-biz-ipo');
    if (ipoBtn) {
      ipoBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('take_company_public', { business_id: bid, secondary_sell_pct: 10 }), 'take_company_public', {}, { errorEl: errEl, submitBtn: ipoBtn });
      });
    }
    const handBtn = exitSec.querySelector('#btn-biz-handover');
    if (handBtn) {
      handBtn.addEventListener('click', () => {
        submitModalCommand(dlg, () => applyCommand('handover_business', { business_id: bid }), 'handover_business', {}, { errorEl: errEl, submitBtn: handBtn });
      });
    }
    const exitBtn = exitSec.querySelector('#btn-biz-exit-now');
    if (exitBtn) {
      exitBtn.addEventListener('click', async () => {
        const confirmed = await confirmDialog({
          title: ru ? 'Подтвердить выход из бизнеса' : 'Confirm Business Exit',
          message: ru ? `Вы уверены, что хотите продать или закрыть «${biz.name}»?` : `Are you sure you want to sell or exit "${biz.name}"?`,
          confirmLabel: ru ? 'Выйти из бизнеса' : 'Exit Business',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!confirmed) return;
        submitModalCommand(dlg, () => applyCommand('exit_business', { business_id: bid }), 'exit_business', {}, { errorEl: errEl, submitBtn: exitBtn });
      });
    }
  }
}

export function openBusinessLeversModal(biz, initialTabOrFocusCapital = false) {
  if (!biz) return;
  stopAutoPlay(false);
  activeLeversBusiness = biz;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const bizCcy = String(biz.currency || (ov.cash_local && ov.cash_local.currency) || ov.currency || 'USD').toUpperCase();
  if ($('lbl-biz-inject-amount')) {
    $('lbl-biz-inject-amount').textContent = ru ? `Сумма вложения (${bizCcy})` : `Injection Amount (${bizCcy})`;
  }
  if ($('btn-biz-inject-submit')) {
    $('btn-biz-inject-submit').textContent = ru ? `Внести капитал (${bizCcy})` : `Inject Capital (${bizCcy})`;
  }
  if ($('biz-levers-summary')) {
    $('biz-levers-summary').textContent = `${biz.name} · ${ru ? 'Штат' : 'Staff'}: ${biz.headcount || 0}${biz.max_headcount ? `/${biz.max_headcount}` : ''}`;
  }
  if ($('biz-lev-hc')) $('biz-lev-hc').value = String(Number(biz.headcount || 1));
  if ($('biz-lev-pricing')) $('biz-lev-pricing').value = String(Number(biz.pricing_lever ?? 0));
  if ($('biz-lev-marketing')) $('biz-lev-marketing').value = String(Number(biz.marketing_lever ?? 0.1));
  if ($('biz-lev-reinvest')) $('biz-lev-reinvest').value = String(Number(biz.reinvest_lever ?? 0.2));
  if ($('biz-lev-gm')) $('biz-lev-gm').checked = Boolean(biz.has_gm);
  setModalError($('biz-levers-error'), '');
  renderBusinessLeversSubTabs(biz, bizCcy);
  const startTab = typeof initialTabOrFocusCapital === 'string'
    ? initialTabOrFocusCapital
    : (initialTabOrFocusCapital ? 'capital' : 'ops');
  switchBusinessLeversTab(startTab);
  const dlg = $('dlg-business-levers');
  if (dlg && !dlg.open) dlg.showModal();
  if (startTab === 'capital' && $('biz-inject-amount')) $('biz-inject-amount').focus();
}

export async function submitBusinessLeversForm() {
  if (!activeLeversBusiness) return;
  const payload = {
    business_id: Number(activeLeversBusiness.entity_id),
    headcount: Math.max(0, Number(($('biz-lev-hc') && $('biz-lev-hc').value) || activeLeversBusiness.headcount || 0)),
    pricing_lever: Number(($('biz-lev-pricing') && $('biz-lev-pricing').value) ?? activeLeversBusiness.pricing_lever ?? 0),
    marketing_lever: Number(($('biz-lev-marketing') && $('biz-lev-marketing').value) ?? activeLeversBusiness.marketing_lever ?? 0.1),
    reinvest_lever: Number(($('biz-lev-reinvest') && $('biz-lev-reinvest').value) ?? activeLeversBusiness.reinvest_lever ?? 0.2),
    has_gm: Boolean($('biz-lev-gm') && $('biz-lev-gm').checked),
  };
  await submitModalCommand(
    $('dlg-business-levers'),
    () => applyCommand('set_business_levers', payload),
    'set_business_levers',
    payload,
    {
      errorEl: $('biz-levers-error'),
      submitBtn: $('btn-biz-levers-apply'),
      closeOnSuccess: true,
    },
  );
}

export async function submitBusinessCapitalForm() {
  if (!activeLeversBusiness) return;
  const major = Math.max(1000, Number(($('biz-inject-amount') && $('biz-inject-amount').value) || 10000));
  await submitModalCommand(
    $('dlg-business-levers'),
    () => applyCommand('inject_business_capital', {
      business_id: Number(activeLeversBusiness.entity_id),
      amount: Math.round(major * 100),
    }),
    'inject_business_capital',
    {},
    {
      errorEl: $('biz-levers-error'),
      submitBtn: $('btn-biz-inject-submit'),
      closeOnSuccess: true,
    },
  );
}

export function navigateRouteTab(routeStr) {
  const raw = String(routeStr || '').trim();
  if (!raw) return;
  const parts = raw.split(/[:./]/).filter(Boolean);
  let tab = parts[0] || 'story';
  let sub = parts[1] || '';
  const tertiary = parts[2] || '';
  if (tab === 'people' && sub === 'items') {
    tab = 'money';
    sub = 'items';
  }
  if ((tab === 'money' || tab === 'world') && sub === 'planners' && tertiary) state.plannerSub = tertiary;
  if (tab === 'people' && sub === 'legacy' && tertiary) state.legacySub = tertiary;
  switchCenterTab(tab, sub);
}

// Person Dossier Modal (#dlg-person-detail, UP-39 / PT-43)
export async function openPersonDossier(personId) {
  const pid = Number(personId || 0);
  if (!pid) return;
  stopAutoPlay(false);
  state.activeDossierId = pid;
  const data = await safeRPC('query.social_person_detail', { lang: state.lang, person_id: pid });
  state.activeDossierData = data;
  if (data) {
    renderPersonDossierModal(data, applyCommand, {
      onOpenFamilyPlanning: openFamilyPlanningFlow,
    });
  }
}

// PT-63 / PT-64 / PT-32 / PT-33: World Atlas 4 Focused Modals + FIRE Calculator + Partner Family Planning
export async function openWorldRelocateModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  state.mapSelectedIso = country.iso3;
  const mob = await safeRPC('query.mobility', { lang: state.lang, target_iso3: country.iso3 });
  if (mob) state.domainViews.mobility = mob;
  openRelocateCountryModal(country, mob || state.domainViews.mobility, applyCommand);
}

export async function openWorldCityCompareModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  state.mapSelectedIso = country.iso3;
  const tgtCityDef = (Array.isArray(country.cities) && country.cities[0] && country.cities[0].def_id) || '';
  const payload = tgtCityDef ? { lang: state.lang, cities: [tgtCityDef] } : { lang: state.lang };
  const cmp = await safeRPC('query.planner_city_compare', payload);
  if (cmp) state.domainViews.planner_city = cmp;
  openCityCompareModal(country, cmp || state.domainViews.planner_city, () => openWorldRelocateModal(country));
}

export async function openWorldTripModal(country, isOwnCountry = false) {
  if (!country) return;
  stopAutoPlay(false);
  const tr = await safeRPC('query.travel', { lang: state.lang });
  if (tr) state.domainViews.travel = tr;
  openTripModal(country, tr || state.domainViews.travel, isOwnCountry, applyCommand);
}

export async function openWorldLangCourseModal(country) {
  if (!country) return;
  stopAutoPlay(false);
  const mob = await safeRPC('query.mobility', { lang: state.lang, target_iso3: country.iso3 });
  if (mob) state.domainViews.mobility = mob;
  openLanguageCourseModal(country, mob || state.domainViews.mobility, applyCommand);
}

// SA-62: Launch University Enrollment modal pre-targeted to a foreign country from World Atlas
export async function openWorldStudyAbroadModal(country) {
  if (!country || !country.iso3) return;
  stopAutoPlay(false);
  await refreshEducationOptions({ targetISO3: country.iso3, uniIdx: 0 });
  openEducationEnrollModal(state.domainViews.education, applyCommand, refreshEducationOptions);
}

export async function openFireModal() {
  stopAutoPlay(false);
  const fire = await safeRPC('query.planner_tax_fire', { lang: state.lang });
  if (fire) state.domainViews.planner_fire = fire;
  await openFIRECalculatorModal(fire || state.domainViews.planner_fire);
}

export async function openFamilyPlanningFlow(partner = null) {
  stopAutoPlay(false);
  const fp = await safeRPC('query.family_plan', { lang: state.lang });
  if (fp) state.domainViews.family_plan = fp;
  openFamilyPlanningModal(fp || state.domainViews.family_plan, Boolean(partner), applyCommand, state.lang);
}

// Relocated Audit Ledger Modal (#dlg-audit-ledger, UP-29 — moved from Money subtab to Settings -> Tools)
export async function openAuditLedgerModal() {
  stopAutoPlay(false);
  const dlg = $('dlg-audit-ledger');
  const body = $('audit-ledger-modal-body');
  const foot = $('audit-ledger-modal-foot');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if ($('dlg-audit-ledger-title')) {
    $('dlg-audit-ledger-title').textContent = t('set.open_ledger');
  }
  const data = await safeRPC('query.sfc_ledger', { lang: state.lang });
  state.domainViews.ledger = data;
  renderCapitalPanel(body, 'ledger', data, applyCommand);
  if (foot) {
    foot.innerHTML = `<button class="cmd-btn" data-close="dlg-audit-ledger" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const closeBtn = foot.querySelector('[data-close="dlg-audit-ledger"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// Complete 47-Intent Command Palette Router (UP-52): zero dead or disabled ActionKindIntent rows!
const INTENT_ROUTES = {
  open_job_search: 'life:career',
  open_education_modal: 'life:education',
  open_credentials_modal: 'life:education',
  open_lifestyle_modal: 'life:lifestyle',
  open_plans_modal: 'life:health',
  open_travel_modal: 'world:map',
  dating_profile: 'people:social',
  household_finance: 'money:cashflow',
  resolve_dispute: 'people:social',
  contraception: 'people:kinship',
  social_circles: 'people:social',
  family_planning: 'people:kinship',
  open_wedding_modal: 'people:social',
  parenting: 'people:kinship',
  elder_care: 'people:kinship',
  open_family_tree: 'people:kinship',
  estate_wills: 'people:legacy:estate',
  open_remittance: 'world:remit',
  open_family_office: 'money:fo',
  open_housing_modal: 'life:housing',
  open_credit_modal: 'money:balance',
  open_mortgage_modal: 'life:housing',
  open_items_shop: 'money:items',
  retirement: 'people:legacy:retirement',
  open_global_search: 'world:map',
  open_mobility_modal: 'world:map',
  open_crime_modal: 'people:crime',
  open_civil_modal: 'people:civic',
  open_civic_modal: 'people:civic',
  open_secrets_modal: 'people:secrets',
  open_journal_graph: 'story:chronicle',
  open_life_review: 'life:benchmarks',
  open_memoir_reader: 'story:book',
  open_hall_of_fame: 'people:legacy:hof',
};

export async function handleIntentAction(intentId) {
  const id = String(intentId || '').trim();
  if (!id) return false;
  const actDlg = $('dlg-actions');
  if (actDlg && actDlg.open) actDlg.close();

  if (id === 'open_tax_fire_sim') {
    await openFireModal();
    return true;
  }
  if (id === 'open_visa_matrix') {
    state.atlasView = 'table';
    state.mapOverlay = 'visa';
    await switchCenterTab('world', 'map');
    return true;
  }
  if (id === 'open_city_compare') {
    await switchCenterTab('world', 'map');
    const list = state.worldCountries || (state.bundle && state.bundle.countries) || [];
    const sel = list.find((c) => c.iso3 === state.mapSelectedIso) || list[0];
    if (sel) await openWorldCityCompareModal(sel);
    return true;
  }
  if (INTENT_ROUTES[id]) {
    navigateRouteTab(INTENT_ROUTES[id]);
    return true;
  }
  if (id === 'identity_beliefs' || id === 'change_name') {
    openIdentityModal();
    return true;
  }
  if (id === 'toggle_play') {
    toggleAutoPlay();
    return true;
  }
  if (id === 'step_month') {
    await advanceTicks(1);
    return true;
  }
  if (id === 'cycle_focus') {
    const order = ['grind_career', 'upskill', 'network', 'scout_deals', 'recover'];
    const cur = (state.bundle && state.bundle.overview && state.bundle.overview.focus) || 'grind_career';
    const next = order[(order.indexOf(cur) + 1) % order.length];
    await applyCommand('set_focus', { focus: next });
    return true;
  }
  if (id === 'toggle_inspector') {
    openVitalsModal('overview');
    return true;
  }
  if (id === 'open_settings' || id === 'open_autopilot_modal') {
    const targetTab = id === 'open_autopilot_modal' ? 'gameplay' : 'appearance';
    state.settingsTab = targetTab;
    renderDynamicSettingsOptions();
    document.querySelectorAll('[data-settings-tab]').forEach((b) => {
      const on = b.dataset.settingsTab === targetTab;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    ['appearance', 'money', 'gameplay', 'audio', 'tools'].forEach((k) => {
      const p = $(`set-pane-${k}`);
      if (p) p.classList.toggle('hidden', k !== targetTab);
    });
    const dlg = $('dlg-settings');
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'open_help') {
    renderShortcutsHelpModal();
    const dlg = $('dlg-shortcuts');
    if (dlg && !dlg.open) dlg.showModal();
    return true;
  }
  if (id === 'fork_timeline' || id === 'compare_timelines') {
    const dlg = $('dlg-timelines');
    if (dlg && !dlg.open) dlg.showModal();
    refreshWeeklyChallenge();
    return true;
  }
  if (id === 'toggle_lang') {
    const nextLang = state.lang === 'ru' ? 'en' : 'ru';
    await savePrefs({ lang: nextLang });
    return true;
  }
  if (id === 'cycle_icon_mode') {
    const nextTheme = state.theme === 'light' ? 'obsidian' : 'light';
    setTheme(nextTheme);
    await savePrefs({ theme: nextTheme });
    return true;
  }
  return false;
}

export function openNotificationsDrawer() {
  const drawer = $('notif-drawer');
  const btn = $('btn-notifications');
  if (!drawer) return;
  const opening = drawer.classList.contains('hidden');
  if ($('in-progress-popover')) $('in-progress-popover').classList.add('hidden');
  if ($('btn-in-progress')) $('btn-in-progress').setAttribute('aria-expanded', 'false');
  if ($('planned-queue-popover')) $('planned-queue-popover').classList.add('hidden');
  if ($('foot-btn-queue')) $('foot-btn-queue').setAttribute('aria-expanded', 'false');
  drawer.classList.toggle('hidden', !opening);
  if (btn) btn.setAttribute('aria-expanded', opening ? 'true' : 'false');
  if (opening) {
    markAllNotificationsRead();
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      onOppAction: handleOpportunityAction,
      onReopenDecision: reopenInterrupt,
    });
  }
}
