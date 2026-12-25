/* Thin Electron Desktop Chrome Bridge — integrates into single unified 48px .topbar (UP-03/UP-10) */

import { state, setTheme } from './state.js';

export function updateDesktopChromeLang(lang = state.lang) {
  const ru = lang === 'ru';
  const setTip = (id, enTxt, ruTxt) => {
    const el = document.getElementById(id);
    if (!el) return;
    const lbl = ru ? ruTxt : enTxt;
    el.title = lbl;
    el.setAttribute('aria-label', lbl);
  };
  setTip('desktop-folder-btn', 'Open local SQLite save directory', 'Открыть папку локальных сохранений SQLite');
  setTip('desktop-win-min', 'Minimize window', 'Свернуть окно');
  setTip('desktop-win-max', 'Toggle maximize', 'Развернуть / восстановить окно');
  setTip('desktop-win-close', 'Close window', 'Закрыть окно');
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
      folderBtn.innerHTML = '<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-folder-open"></use></svg>';
      folderBtn.addEventListener('click', () => { api.openSaveFolder(); });
      host.appendChild(folderBtn);
    }

    if (api.platform !== 'darwin') {
      const mkBtn = (id, iconId, fn, cls = '') => {
        const b = document.createElement('button');
        b.id = id;
        b.type = 'button';
        b.className = `desktop-win-btn ${cls}`.trim();
        b.innerHTML = `<svg class="ico-xs" aria-hidden="true"><use href="icons.svg#i-${iconId}"></use></svg>`;
        b.addEventListener('click', fn);
        return b;
      };
      host.appendChild(mkBtn('desktop-win-min', 'win-min', () => api.windowMinimize && api.windowMinimize()));
      host.appendChild(mkBtn('desktop-win-max', 'win-max', () => api.windowToggleMaximize && api.windowToggleMaximize()));
      host.appendChild(mkBtn('desktop-win-close', 'x', () => api.windowClose && api.windowClose(), 'desktop-win-close'));
    }
    updateDesktopChromeLang(state.lang);
  }

  // Sync Electron OS nativeTheme Dark/Light immediately and on OS updates when theme === 'auto'
  if (typeof api.getNativeTheme === 'function') {
    Promise.resolve(api.getNativeTheme()).then((t) => {
      if (t === 'dark' || t === 'light') {
        state.electronNativeTheme = t;
        if (state.theme === 'auto') setTheme('auto');
      }
    }).catch(() => {});
  }
  if (typeof api.onNativeThemeChanged === 'function') {
    api.onNativeThemeChanged((t) => {
      if (t === 'dark' || t === 'light') state.electronNativeTheme = t;
      if (state.theme === 'auto') setTheme('auto');
    });
  }
}

mountDesktopChrome();
