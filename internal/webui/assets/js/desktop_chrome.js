/* Thin Electron Desktop Chrome Bridge (v2.8.0) — completely inert in standard browser / WASM mode */

import { state, setTheme } from './state.js';

function mountDesktopChrome() {
  if (typeof window === 'undefined' || !window.birthseedDesktop) return;
  const api = window.birthseedDesktop;
  document.documentElement.classList.add('is-electron-desktop');
  if (api.platform) document.documentElement.dataset.platform = String(api.platform);

  // 1. Mount 32px frameless desktop titlebar with window controls & Save Folder shortcut
  if (!document.getElementById('desktop-titlebar')) {
    const bar = document.createElement('div');
    bar.id = 'desktop-titlebar';
    bar.className = 'desktop-titlebar';
    bar.setAttribute('role', 'region');
    bar.setAttribute('aria-label', 'Desktop Window Controls');

    const title = document.createElement('div');
    title.className = 'desktop-titlebar-drag';
    title.textContent = `Birthseed Desktop${api.version ? ` v${api.version}` : ''}`;

    const actions = document.createElement('div');
    actions.className = 'desktop-titlebar-actions';

    if (typeof api.openSaveFolder === 'function') {
      const folderBtn = document.createElement('button');
      folderBtn.type = 'button';
      folderBtn.className = 'desktop-win-btn desktop-folder-btn';
      folderBtn.textContent = 'Saves';
      folderBtn.title = 'Open local SQLite save directory';
      folderBtn.addEventListener('click', () => { api.openSaveFolder(); });
      actions.appendChild(folderBtn);
    }

    if (api.platform !== 'darwin') {
      const mkBtn = (label, sym, fn, cls = '') => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `desktop-win-btn ${cls}`.trim();
        b.setAttribute('aria-label', label);
        b.title = label;
        b.textContent = sym;
        b.addEventListener('click', fn);
        return b;
      };
      actions.appendChild(mkBtn('Minimize window', '—', () => api.windowMinimize && api.windowMinimize()));
      actions.appendChild(mkBtn('Toggle maximize', '□', () => api.windowToggleMaximize && api.windowToggleMaximize()));
      actions.appendChild(mkBtn('Close window', '×', () => api.windowClose && api.windowClose(), 'desktop-win-close'));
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
