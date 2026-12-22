/* Birthseed Next-Gen Workstation Entry Point (v2.7.0) */

import { state, THEMES, $, showToast, setTheme, applyFontScale } from './state.js';
import { mergeChronicleUnique, shouldIgnoreGlobalShortcut } from './format.js';
import { rpc, connectWS, setPushHandler } from './rpc.js';
import { renderBook, renderChronicle } from './render_center.js';
import { renderCommandCatalog, renderDynamicSettingsOptions } from './render_panels.js';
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
  forkActive,
  createTimeline,
  startDemoPreset,
  refreshWeeklyChallenge,
  startChallenge,
  savePrefs,
  applyContentFilterUI,
  switchCenterTab,
  toggleAutoPlay,
  toggleAutopilot,
  refreshLocaleCatalog,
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
  verifyReplayJSON,
  loadBundledLicenses,
  runTimelineDiff,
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
  setPushHandler(handleTickDeltaPush);
  const hello = await rpc('session.hello');
  state.headSeq = hello.head_seq || 0;
  state.timelineId = hello.active_timeline_id || 'main';
  state.languages = (Array.isArray(hello.languages) && hello.languages.length) ? hello.languages : ['en', 'ru'];
  state.displayCurrencies = (Array.isArray(hello.display_currencies) && hello.display_currencies.length)
    ? hello.display_currencies
    : ['local', 'usd', 'eur', 'gbp', 'rub', 'jpy', 'chf', 'cny'];
  state.lang = (hello.prefs && hello.prefs.lang) || state.languages[0] || 'en';
  state.displayCurrency = (hello.prefs && hello.prefs.display_currency) || 'local';
  state.displayPriceBasis = (hello.prefs && hello.prefs.display_price_basis) || 'nominal';
  state.playSpeed = (hello.prefs && hello.prefs.default_play_speed) || 1;
  state.units = (hello.prefs && hello.prefs.units) || 'metric';
  state.contentFilter = (hello.prefs && hello.prefs.content_filter) || 'standard';
  if (hello.prefs && hello.prefs.font_scale) applyFontScale(hello.prefs.font_scale);
  if (hello.prefs && typeof hello.prefs.audio_enabled === 'boolean') {
    state.audioEnabled = hello.prefs.audio_enabled;
    audioEngine.setConfig({ enabled: state.audioEnabled, playSpeed: state.playSpeed });
  }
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
  setTheme(reqTheme || savedTheme || (hello.prefs && hello.prefs.theme) || 'auto');
  if (typeof window !== 'undefined' && window.matchMedia) {
    const mq = window.matchMedia('(prefers-color-scheme: light)');
    const onSysChange = () => { if (state.theme === 'auto') setTheme('auto'); };
    if (mq.addEventListener) mq.addEventListener('change', onSysChange);
  }
  if (reqLang && state.languages.includes(reqLang) && reqLang !== state.lang) {
    state.lang = reqLang;
    await rpc('session.set_prefs', { lang: reqLang, theme: state.theme });
  }
  if (reqTab) {
    switchCenterTab(reqTab, reqSub);
  }
  if ($('footer-version')) $('footer-version').textContent = `Birthseed v${hello.sim_version}`;
  if ($('footer-pack-info')) $('footer-pack-info').textContent = `v${hello.sim_version}`;

  await resync();
  const cat = await rpc('commands.catalog', { lang: state.lang });
  state.commands = (cat && cat.commands) || [];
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

function wireEvents() {
  $('btn-play').addEventListener('click', () => { audioEngine.unlockFromGesture(); toggleAutoPlay(); });
  if ($('btn-speed')) $('btn-speed').addEventListener('click', () => { audioEngine.unlockFromGesture(); cyclePlaySpeed(); });
  if ($('btn-step-boundary')) $('btn-step-boundary').addEventListener('click', () => { audioEngine.unlockFromGesture(); stepUntilBoundary(); });
  if ($('btn-price-basis')) {
    $('btn-price-basis').addEventListener('click', () => {
      const order = ['nominal', 'real_2026', 'ppp_2026'];
      const curIdx = order.indexOf(state.displayPriceBasis || 'nominal');
      const next = order[(curIdx + 1) % order.length];
      state.displayPriceBasis = next;
      if ($('set-price-basis')) $('set-price-basis').value = next;
      savePrefs({ display_price_basis: next });
    });
  }
  if ($('btn-audio-mute')) {
    $('btn-audio-mute').addEventListener('click', () => {
      if (!audioEngine.enabled) {
        audioEngine.setConfig({ enabled: true, muted: false });
        audioEngine.unlockFromGesture();
        state.audioEnabled = true;
      } else {
        audioEngine.toggleMute();
      }
      renderAll();
    });
  }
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
  if ($('btn-tools-tutorial')) {
    $('btn-tools-tutorial').addEventListener('click', () => {
      $('dlg-tools').close();
      tutorialCtrl.start(0);
    });
  }
  if ($('btn-settings-tutorial')) {
    $('btn-settings-tutorial').addEventListener('click', () => {
      $('dlg-settings').close();
      tutorialCtrl.start(0);
    });
  }
  if ($('chron-search')) {
    $('chron-search').addEventListener('input', (e) => {
      state.chronSearch = e.target.value;
      renderChronicle((state.bundle && state.bundle.chronicle) || [], (seq) => applyCommand('toggle_star_chronicle', { seq }));
    });
  }
  if ($('btn-chron-milestones')) {
    $('btn-chron-milestones').addEventListener('click', () => {
      state.chronMilestonesOnly = !state.chronMilestonesOnly;
      renderChronicle((state.bundle && state.bundle.chronicle) || [], (seq) => applyCommand('toggle_star_chronicle', { seq }));
    });
  }
  if ($('btn-chron-note-add')) {
    $('btn-chron-note-add').addEventListener('click', async () => {
      const inp = $('chron-note-input');
      const txt = ((inp && inp.value) || '').trim();
      if (!txt) return;
      await applyCommand('add_journal_note', { text: txt });
      if (inp) inp.value = '';
    });
  }
  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', () => {
      audioEngine.setVisibilityHidden(document.visibilityState === 'hidden');
    });
  }
  $('btn-autopilot').addEventListener('click', () => toggleAutopilot());
  $('btn-step-1').addEventListener('click', () => { audioEngine.unlockFromGesture(); audioEngine.playSFX('tick'); advanceTicks(1); });
  $('btn-step-3').addEventListener('click', () => advanceTicks(3));
  $('btn-step-12').addEventListener('click', () => advanceTicks(12));
  $('btn-resync').addEventListener('click', () => resync());

  const openActionsDialog = () => {
    $('dlg-actions').showModal();
    $('cmd-search').focus();
  };
  $('btn-actions').addEventListener('click', openActionsDialog);
  $('btn-open-hub-footer').addEventListener('click', openActionsDialog);
  if ($('btn-launch')) $('btn-launch').addEventListener('click', () => openLaunchModal());
  if ($('btn-tools')) {
    $('btn-tools').addEventListener('click', () => {
      renderReplayVerifyReport(null);
      $('dlg-tools').showModal();
    });
  }
  $('btn-timelines').addEventListener('click', () => {
    $('dlg-timelines').showModal();
    refreshWeeklyChallenge();
  });
  if ($('btn-start-weekly')) $('btn-start-weekly').addEventListener('click', () => startChallenge(''));
  if ($('btn-start-challenge-code')) {
    $('btn-start-challenge-code').addEventListener('click', () => {
      const code = (($('challenge-code-input') && $('challenge-code-input').value) || '').trim();
      if (!code) { showToast('Enter a BS25-... challenge code first.', true); return; }
      startChallenge(code);
    });
  }
  $('btn-settings').addEventListener('click', () => $('dlg-settings').showModal());
  $('btn-fork-quick').addEventListener('click', () => forkActive(''));
  $('btn-fork-submit').addEventListener('click', () => {
    forkActive($('fork-name-input').value.trim());
    $('fork-name-input').value = '';
    $('dlg-timelines').close();
  });
  $('btn-new-timeline').addEventListener('click', () => createTimeline());
  if ($('btn-diff-run')) $('btn-diff-run').addEventListener('click', () => runTimelineDiff());

  $('btn-theme').addEventListener('click', () => {
    const next = THEMES[(THEMES.indexOf(state.theme) + 1) % THEMES.length];
    setTheme(next);
    savePrefs({ theme: next });
  });
  $('btn-lang').addEventListener('click', () => {
    const langs = state.languages && state.languages.length ? state.languages : ['en', 'ru'];
    const idx = langs.indexOf(state.lang);
    savePrefs({ lang: langs[(idx + 1) % langs.length] });
  });
  $('btn-save-settings').addEventListener('click', () => {
    savePrefs({
      theme: $('set-theme').value,
      lang: $('set-lang').value,
      display_currency: $('set-currency').value,
      display_price_basis: ($('set-price-basis') && $('set-price-basis').value) || 'nominal',
      default_play_speed: Number(($('set-play-speed') && $('set-play-speed').value) || 1),
      font_scale: Number(($('set-font-scale') && $('set-font-scale').value) || 100),
      units: $('set-units').value,
      content_filter: ($('set-content-filter') && $('set-content-filter').value) || 'standard',
      leave_out_frightening_scenes: Boolean($('set-frightening') && $('set-frightening').checked),
      pause_and_reflect: Boolean($('set-pause-reflect') && $('set-pause-reflect').checked),
      hide_decision_cards_auto: Boolean($('set-hide-cards-auto') && $('set-hide-cards-auto').checked),
      tutorial_hints_enabled: Boolean(!$('set-tutorial-hints') || $('set-tutorial-hints').checked),
      break_reminder_minutes: Number(($('set-break-reminder') && $('set-break-reminder').value) || 0),
      audio_enabled: Boolean($('set-audio-enabled') && $('set-audio-enabled').checked),
      master_volume: Number(($('set-audio-master') && $('set-audio-master').value) || 80),
      music_volume: Number(($('set-audio-music') && $('set-audio-music').value) || 55),
      sfx_volume: Number(($('set-audio-sfx') && $('set-audio-sfx').value) || 65),
    });
    $('dlg-settings').close();
  });

  // Left-rail & Right-rail shortcut buttons
  if ($('btn-view-cashflow')) $('btn-view-cashflow').addEventListener('click', () => switchCenterTab('money', 'cashflow'));
  if ($('btn-view-trajectory')) $('btn-view-trajectory').addEventListener('click', () => switchCenterTab('money', 'balance'));
  if ($('btn-view-markets')) $('btn-view-markets').addEventListener('click', () => switchCenterTab('money', 'markets'));
  if ($('btn-view-kinship')) $('btn-view-kinship').addEventListener('click', () => switchCenterTab('people', 'kinship'));

  // Browser Demo Adult Showcase preset switcher (present in site/demo/index.html)
  if ($('demo-preset-select')) {
    $('demo-preset-select').addEventListener('change', (e) => {
      startDemoPreset(e.target.value);
    });
  }

  $('btn-toggle-log').addEventListener('click', () => {
    switchCenterTab('story', state.activeTab === 'story' && state.storySub === 'book' ? 'chronicle' : 'book');
  });
  $('btn-prev-chap').addEventListener('click', () => {
    if (state.chapterIdx > 0) { state.chapterIdx--; renderBook(); }
  });
  $('btn-next-chap').addEventListener('click', () => {
    if (state.book && state.book.chapters && state.chapterIdx < state.book.chapters.length - 1) { state.chapterIdx++; renderBook(); }
  });
  if ($('memoir-voice')) {
    $('memoir-voice').addEventListener('change', async (e) => { state.memoirVoice = e.target.value; await refreshBook(); renderBook(); });
  }
  if ($('memoir-scope')) {
    $('memoir-scope').addEventListener('change', async (e) => { state.memoirScope = e.target.value; await refreshBook(); renderBook(); });
  }

  $('btn-export-md').addEventListener('click', async () => {
    try {
      const res = await rpc('export.biography', { lang: state.lang, format: 'md', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
      const blob = new Blob([res.markdown || ''], { type: 'text/markdown' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_biography_${state.timelineId}.md`;
      a.click();
      URL.revokeObjectURL(url);
      showToast('Exported biography Markdown.');
    } catch (e) { showToast(e.message, true); }
  });
  if ($('btn-export-json')) {
    $('btn-export-json').addEventListener('click', async () => {
      try {
        const res = await rpc('export.biography', { lang: state.lang, format: 'json', scope: state.memoirScope || 'actor', voice: state.memoirVoice || 'auto' });
        const blob = new Blob([JSON.stringify(res.book || {}, null, 2)], { type: 'application/json' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `birthseed_biography_${state.timelineId}.json`;
        a.click();
        URL.revokeObjectURL(url);
        showToast('Exported biography JSON.');
      } catch (e) { showToast(e.message, true); }
    });
  }

  const focusVitals = () => {
    const card = $('lbl-vitals');
    if (card) card.scrollIntoView({ behavior: 'smooth', block: 'center' });
  };
  ['btn-hud-hp', 'btn-hud-st', 'btn-hud-bw'].forEach((id) => {
    const el = $(id);
    if (el) el.addEventListener('click', focusVitals);
  });

  $('btn-chron-more').addEventListener('click', async () => {
    try {
      const page = await rpc('query.chronicle', { lang: state.lang, before_seq: state.chronicleBefore, limit: 40 });
      if (page.entries && page.entries.length) {
        state.bundle.chronicle = mergeChronicleUnique(page.entries, state.bundle.chronicle || []);
        renderChronicle(state.bundle.chronicle);
      } else {
        showToast('Reached start of chronicle.');
      }
    } catch (e) { showToast(e.message, true); }
  });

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
  document.querySelectorAll('[data-planner-sub]').forEach((btn) => {
    btn.addEventListener('click', async () => { state.plannerSub = btn.dataset.plannerSub; await hydrateMoneySub('planners'); renderAll(); });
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
  if ($('btn-launch-weekly')) $('btn-launch-weekly').addEventListener('click', async () => { $('dlg-launch').close(); await startChallenge(''); });
  if ($('btn-launch-code')) {
    $('btn-launch-code').addEventListener('click', async () => {
      const code = (($('launch-code-input') && $('launch-code-input').value) || '').trim();
      if (!code) { showToast('Enter a BS25-... challenge code first.', true); return; }
      $('dlg-launch').close();
      await startChallenge(code);
    });
  }
  if ($('btn-packs-validate')) $('btn-packs-validate').addEventListener('click', () => validateAllPacks());
  if ($('btn-replay-export')) $('btn-replay-export').addEventListener('click', () => exportActiveReplay());
  if ($('btn-replay-verify')) {
    $('btn-replay-verify').addEventListener('click', () => {
      const raw = (($('replay-json-input') && $('replay-json-input').value) || '').trim();
      if (!raw) { showToast('Paste or load a replay.json file first.', true); return; }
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

  document.querySelectorAll('.focus-pill').forEach((btn) => {
    btn.addEventListener('click', () => applyCommand('set_focus', { focus: btn.dataset.focus }));
  });
  document.querySelectorAll('[data-close]').forEach((btn) => {
    btn.addEventListener('click', () => $(btn.dataset.close).close());
  });

  $('cmd-search').addEventListener('input', (e) => renderCommandCatalog(e.target.value, previewSelectedCommand));
  $('btn-cmd-preview').addEventListener('click', () => previewSelectedCommand());
  $('btn-cmd-apply').addEventListener('click', async () => {
    if (!state.selectedCmd) return;
    let payload = {};
    try { payload = JSON.parse($('cmd-payload').value || '{}'); }
    catch (e) { showToast(`Invalid JSON: ${e.message}`, true); return; }
    await applyCommand(state.selectedCmd, payload);
    $('dlg-actions').close();
  });

  document.addEventListener('keydown', (e) => {
    if (tutorialCtrl.active) {
      if (e.key === 'Escape') { e.preventDefault(); tutorialCtrl.skip(); renderTutorialOverlay(tutorialCtrl, state.lang); return; }
      if (e.key === 'ArrowRight' || e.key === 'Enter') { e.preventDefault(); tutorialCtrl.next(); return; }
      if (e.key === 'ArrowLeft') { e.preventDefault(); tutorialCtrl.prev(); return; }
    }
    if (shouldIgnoreGlobalShortcut(e.target && e.target.tagName, Boolean(document.querySelector('dialog[open]')))) return;
    if (e.code === 'Space') { e.preventDefault(); advanceTicks(1); }
    else if (e.code === 'KeyM') { audioEngine.toggleMute(); renderAll(); }
    else if (e.code === 'Slash' || e.key === '/' || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) { e.preventDefault(); openActionsDialog(); }
    else if (e.code === 'KeyB') { switchCenterTab('story', state.activeTab === 'story' && state.storySub === 'book' ? 'chronicle' : 'book'); }
    else if (e.code === 'KeyT') { $('dlg-timelines').showModal(); refreshWeeklyChallenge(); }
    else if (e.code === 'KeyP') { openLaunchModal(); }
    else if (e.code === 'KeyW') { focusVitals(); }
    else if (e.code === 'F5' || e.key === 'F5') { e.preventDefault(); openLaunchModal(); }
    else if (e.code === 'F2' || e.key === 'F2') { e.preventDefault(); $('dlg-settings').showModal(); }
  });
}

wireEvents();
bootstrap().catch((e) => showToast(`Connection failed: ${e.message}`, true));
