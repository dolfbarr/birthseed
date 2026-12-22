/* Thin Electron Desktop Chrome Bridge — completely inert in standard browser / WASM mode */

import { state, setTheme } from './state.js';

export function updateDesktopChromeLang(lang = state.lang) {
  const folderBtn = document.getElementById('desktop-folder-btn');
  if (folderBtn) {
    const ru = lang === 'ru';
    folderBtn.textContent = ru ? 'Сохранения' : 'Saves';
    folderBtn.title = ru ? 'Открыть папку локальных сохранений SQLite' : 'Open local SQLite save directory';
  }
}

function mountDesktopChrome() {
  if (typeof window === 'undefined' || !window.birthseedDesktop) return;
  const api = window.birthseedDesktop;
  document.documentElement.classList.add('is-electron-desktop');
  if (api.platform) document.documentElement.dataset.platform = String(api.platform);

  // 1. Mount 32px frameless desktop titlebar (zero duplicate version string — version lives strictly in #footer-version)
  if (!document.getElementById('desktop-titlebar')) {
    const bar = document.createElement('div');
    bar.id = 'desktop-titlebar';
    bar.className = 'desktop-titlebar';
    bar.setAttribute('role', 'region');
    bar.setAttribute('aria-label', 'Desktop Window Controls');

    const title = document.createElement('div');
    title.className = 'desktop-titlebar-drag';
    title.textContent = 'Birthseed';

    const actions = document.createElement('div');
    actions.className = 'desktop-titlebar-actions';

    if (typeof api.openSaveFolder === 'function') {
      const folderBtn = document.createElement('button');
      folderBtn.id = 'desktop-folder-btn';
      folderBtn.type = 'button';
      folderBtn.className = 'desktop-win-btn desktop-folder-btn';
      folderBtn.textContent = state.lang === 'ru' ? 'Сохранения' : 'Saves';
      folderBtn.title = state.lang === 'ru' ? 'Открыть папку локальных сохранений SQLite' : 'Open local SQLite save directory';
      folderBtn.addEventListener('click', () => { api.openSaveFolder(); });
      actions.appendChild(folderBtn);
    }

    if (api.platform !== 'darwin') {
      const mkBtn = (label, iconId, fn, cls = '') => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `desktop-win-btn ${cls}`.trim();
        b.setAttribute('aria-label', label);
        b.title = label;
        b.innerHTML = `<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-${iconId}"></use></svg>`;
        b.addEventListener('click', fn);
        return b;
      };
      actions.appendChild(mkBtn('Minimize window', 'win-min', () => api.windowMinimize && api.windowMinimize()));
      actions.appendChild(mkBtn('Toggle maximize', 'win-max', () => api.windowToggleMaximize && api.windowToggleMaximize()));
      actions.appendChild(mkBtn('Close window', 'x', () => api.windowClose && api.windowClose(), 'desktop-win-close'));
    }

    bar.appendChild(title);
    bar.appendChild(actions);
    document.body.insertBefore(bar, document.body.firstChild);
  }

  // 2. Sync Electron OS nativeTheme Dark/Light updates when theme === 'auto'
  if (typeof api.onNativeThemeChanged === 'function') {
    api.onNativeThemeChanged(() => {
      if (state.theme === 'auto') setTheme('auto');
    });
  }
}

mountDesktopChrome();
