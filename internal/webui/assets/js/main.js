/* BIRTHSEED Desktop Companion entry point (native zero-build ES module graph) */

import { state, THEMES, $, showToast, setTheme } from './state.js';
import { mergeChronicleUnique, shouldIgnoreGlobalShortcut } from './format.js';
import { rpc, connectWS, setPushHandler } from './rpc.js';
import { renderBook, renderChronicle } from './render_center.js';
import { renderCommandCatalog } from './render_panels.js';
import {
  resync,
  handleTickDeltaPush,
  previewSelectedCommand,
  applyCommand,
  advanceTicks,
  forkActive,
  createTimeline,
  savePrefs,
  switchCenterTab,
} from './actions.js';

async function bootstrap() {
  setPushHandler(handleTickDeltaPush);
  connectWS();
  const hello = await rpc('session.hello');
  state.headSeq = hello.head_seq || 0;
  state.timelineId = hello.active_timeline_id || 'main';
  state.lang = (hello.prefs && hello.prefs.lang) || 'en';
  state.displayCurrency = (hello.prefs && hello.prefs.display_currency) || 'local';
  state.units = (hello.prefs && hello.prefs.units) || 'metric';

  const qp = new URLSearchParams(location.search);
  const reqTheme = qp.get('theme');
  const reqLang = qp.get('lang');
  const reqTab = qp.get('tab');
  setTheme(reqTheme || (hello.prefs && hello.prefs.theme) || 'obsidian');
  if (reqLang && (reqLang === 'en' || reqLang === 'ru') && reqLang !== state.lang) {
    state.lang = reqLang;
    await rpc('session.set_prefs', { lang: reqLang, theme: state.theme });
  }
  if (reqTab && ['book', 'chronicle', 'markets', 'world'].includes(reqTab)) {
    switchCenterTab(reqTab);
  }
  $('footer-version').textContent = `BIRTHSEED Desktop v${hello.sim_version}`;
  $('footer-pack-info').textContent = `wire v${hello.wire_version} · ${(hello.pack_sim_hash || '').slice(0, 8)}`;

  const cat = await rpc('commands.catalog');
  state.commands = (cat && cat.commands) || [];
  renderCommandCatalog('', previewSelectedCommand);

  await resync();
}

function wireEvents() {
  $('btn-step-1').addEventListener('click', () => advanceTicks(1));
  $('btn-step-3').addEventListener('click', () => advanceTicks(3));
  $('btn-step-12').addEventListener('click', () => advanceTicks(12));
  $('btn-resync').addEventListener('click', () => resync());

  const openActionsDialog = () => {
    $('dlg-actions').showModal();
    $('cmd-search').focus();
  };
  $('btn-actions').addEventListener('click', openActionsDialog);
  $('btn-open-hub-footer').addEventListener('click', openActionsDialog);
  $('btn-timelines').addEventListener('click', () => $('dlg-timelines').showModal());
  $('btn-settings').addEventListener('click', () => $('dlg-settings').showModal());
  $('btn-fork-quick').addEventListener('click', () => forkActive(''));
  $('btn-fork-submit').addEventListener('click', () => {
    forkActive($('fork-name-input').value.trim());
    $('fork-name-input').value = '';
    $('dlg-timelines').close();
  });
  $('btn-new-timeline').addEventListener('click', () => createTimeline());

  $('btn-theme').addEventListener('click', () => {
    const next = THEMES[(THEMES.indexOf(state.theme) + 1) % THEMES.length];
    setTheme(next);
    savePrefs({ theme: next });
  });
  $('btn-lang').addEventListener('click', () => {
    const next = state.lang === 'en' ? 'ru' : 'en';
    savePrefs({ lang: next });
  });
  $('btn-save-settings').addEventListener('click', () => {
    savePrefs({
      theme: $('set-theme').value,
      lang: $('set-lang').value,
      display_currency: $('set-currency').value,
      units: $('set-units').value,
    });
    $('dlg-settings').close();
  });

  $('btn-view-markets').addEventListener('click', () => switchCenterTab('markets'));
  $('btn-toggle-log').addEventListener('click', () => {
    switchCenterTab(state.activeTab === 'book' ? 'chronicle' : 'book');
  });
  $('btn-prev-chap').addEventListener('click', () => {
    if (state.chapterIdx > 0) {
      state.chapterIdx--;
      renderBook();
    }
  });
  $('btn-next-chap').addEventListener('click', () => {
    if (state.book && state.book.chapters && state.chapterIdx < state.book.chapters.length - 1) {
      state.chapterIdx++;
      renderBook();
    }
  });
  $('btn-export-md').addEventListener('click', async () => {
    try {
      const res = await rpc('export.biography', { lang: state.lang, format: 'md' });
      const blob = new Blob([res.markdown || ''], { type: 'text/markdown' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `birthseed_biography_${state.timelineId}.md`;
      a.click();
      URL.revokeObjectURL(url);
      showToast('Exported biography Markdown.');
    } catch (e) {
      showToast(e.message, true);
    }
  });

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
    } catch (e) {
      showToast(e.message, true);
    }
  });

  document.querySelectorAll('.center-tab').forEach((btn) => {
    btn.addEventListener('click', () => switchCenterTab(btn.dataset.tab));
  });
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
    try {
      payload = JSON.parse($('cmd-payload').value || '{}');
    } catch (e) {
      showToast(`Invalid JSON: ${e.message}`, true);
      return;
    }
    await applyCommand(state.selectedCmd, payload);
    $('dlg-actions').close();
  });

  document.addEventListener('keydown', (e) => {
    if (shouldIgnoreGlobalShortcut(e.target && e.target.tagName, Boolean(document.querySelector('dialog[open]')))) return;
    if (e.code === 'Space') { e.preventDefault(); advanceTicks(1); }
    else if (e.code === 'Slash' || e.key === '/') { e.preventDefault(); openActionsDialog(); }
    else if (e.code === 'KeyB') { switchCenterTab(state.activeTab === 'book' ? 'chronicle' : 'book'); }
    else if (e.code === 'KeyT') { $('dlg-timelines').showModal(); }
    else if (e.code === 'KeyW') { focusVitals(); }
    else if (e.code === 'F2' || e.key === 'F2') { e.preventDefault(); $('dlg-settings').showModal(); }
  });
}

wireEvents();
bootstrap().catch((e) => showToast(`Connection failed: ${e.message}`, true));
