/* Thin Electron Desktop Chrome Bridge — integrates into single unified 48px .topbar (UP-03/UP-10) */

import { state, setTheme } from './state.js';

export function updateDesktopChromeLang(lang = state.lang) {
  const folderBtn = document.getElementById('desktop-folder-btn');
  if (folderBtn) {
    const ru = lang === 'ru';
    folderBtn.title = ru ? 'Открыть папку локальных сохранений SQLite' : 'Open local SQLite save directory';
    folderBtn.setAttribute('aria-label', folderBtn.title);
  }
}

export function mountDesktopChrome() {
  if (typeof window === 'undefined' || !window.birthseedDesktop) return;
  const api = window.birthseedDesktop;
  document.documentElement.classList.add('is-electron-desktop');
  if (api.platform) document.documentElement.dataset.platform = String(api.platform);

  // Mount native window controls inside the single 48px .topbar (#topbar-win-controls) — zero 32px CLS prepend, zero duplicate "Birthseed" wordmark.
  const host = document.getElementById('topbar-win-controls');
  if (host && !host.dataset.mounted) {
    host.dataset.mounted = '1';
    host.classList.remove('hidden');

    if (typeof api.openSaveFolder === 'function') {
      const folderBtn = document.createElement('button');
      folderBtn.id = 'desktop-folder-btn';
      folderBtn.type = 'button';
      folderBtn.className = 'desktop-win-btn';
      const title = state.lang === 'ru' ? 'Открыть папку локальных сохранений SQLite' : 'Open local SQLite save directory';
      folderBtn.title = title;
      folderBtn.setAttribute('aria-label', title);
      folderBtn.innerHTML = '<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-folder-open"></use></svg>';
      folderBtn.addEventListener('click', () => { api.openSaveFolder(); });
      host.appendChild(folderBtn);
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
      host.appendChild(mkBtn('Minimize window', 'win-min', () => api.windowMinimize && api.windowMinimize()));
      host.appendChild(mkBtn('Toggle maximize', 'win-max', () => api.windowToggleMaximize && api.windowToggleMaximize()));
      host.appendChild(mkBtn('Close window', 'x', () => api.windowClose && api.windowClose(), 'desktop-win-close'));
    }
  }

  // Sync Electron OS nativeTheme Dark/Light updates when theme === 'auto'
  if (typeof api.onNativeThemeChanged === 'function') {
    api.onNativeThemeChanged(() => {
      if (state.theme === 'auto') setTheme('auto');
    });
  }
}

mountDesktopChrome();
