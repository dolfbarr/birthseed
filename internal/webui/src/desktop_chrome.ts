/* Thin Electron Desktop Chrome Bridge — integrates into single unified 48px .topbar (UP-03/UP-10, QA-58) */

import { state, setTheme, showToast } from './state.js';
import { TW, cx } from './tw_classes.js';
import type { BirthseedDesktopBridge, SidecarStatusEvent } from './types/globals.d.ts';

let boundDesktopApi: BirthseedDesktopBridge | null = null;

function syncMaximizedButton(maximized: unknown): void {
  const isMax = Boolean(maximized);
  state.windowMaximized = isMax;
  const btn = document.getElementById('desktop-win-max');
  if (!btn) return;
  btn.dataset.maximized = isMax ? '1' : '0';
  btn.setAttribute('aria-pressed', isMax ? 'true' : 'false');
  const iconId = isMax ? 'i-win-restore' : 'i-win-max';
  const useEl = btn.querySelector && btn.querySelector('use');
  if (useEl) {
    useEl.setAttribute('href', `icons.svg#${iconId}`);
  } else {
    btn.innerHTML = `<svg class="${TW.icoXs}" aria-hidden="true"><use href="icons.svg#${iconId}"></use></svg>`;
  }
  updateDesktopChromeLang(state.lang);
}

function handleSidecarStatus(status: SidecarStatusEvent | null | undefined): void {
  if (!status || typeof status !== 'object') return;
  const ru = state.lang === 'ru';
  const st = String(status.state || '').toLowerCase();
  if (st === 'restarting') {
    const attempt = Number(status.attempt || 0);
    const maxRestarts = Number(status.maxRestarts || 0);
    const suffix = attempt > 0
      ? (maxRestarts > 0 ? ` (${attempt}/${maxRestarts})` : ` (${attempt})`)
      : '';
    showToast(
      ru
        ? `Движок симуляции перезапускается${suffix}…`
        : `Simulation engine restarting${suffix}…`,
      true,
    );
  } else if (st === 'recovered') {
    showToast(
      ru
        ? 'Связь с движком симуляции восстановлена'
        : 'Simulation engine connection restored',
    );
  } else if (st === 'failed' || st === 'disconnected' || st === 'exited') {
    showToast(
      ru
        ? 'Движок симуляции остановлен. Перезапустите приложение.'
        : 'Simulation engine disconnected. Please restart the app.',
      true,
    );
  }
}

export function updateDesktopChromeLang(lang: string = state.lang): void {
  const ru = lang === 'ru';
  const setTip = (id: string, enTxt: string, ruTxt: string): void => {
    const el = document.getElementById(id);
    if (!el) return;
    const lbl = ru ? ruTxt : enTxt;
    el.title = lbl;
    el.setAttribute('aria-label', lbl);
  };
  setTip('desktop-folder-btn', 'Open local SQLite save directory', 'Открыть папку локальных сохранений SQLite');
  setTip('desktop-win-min', 'Minimize window', 'Свернуть окно');
  const maxBtn = document.getElementById('desktop-win-max');
  const isMax = Boolean(state.windowMaximized || (maxBtn && maxBtn.dataset && maxBtn.dataset.maximized === '1'));
  setTip(
    'desktop-win-max',
    isMax ? 'Restore window' : 'Maximize window',
    isMax ? 'Восстановить окно' : 'Развернуть окно',
  );
  setTip('desktop-win-close', 'Close window', 'Закрыть окно');
}

export function mountDesktopChrome(): void {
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
      const openSaveFolder = api.openSaveFolder;
      const folderBtn = document.createElement('button');
      folderBtn.id = 'desktop-folder-btn';
      folderBtn.type = 'button';
      folderBtn.className = cx(TW.desktopWinBtn, 'hidden');
      folderBtn.innerHTML = `<svg class="${TW.icoXs}" aria-hidden="true"><use href="icons.svg#i-folder-open"></use></svg>`;
      folderBtn.addEventListener('click', () => { void openSaveFolder(); });
      host.appendChild(folderBtn);
    }

    if (api.platform !== 'darwin') {
      const mkBtn = (id: string, iconId: string, fn: () => void, cls = ''): HTMLButtonElement => {
        const b = document.createElement('button');
        b.id = id;
        b.type = 'button';
        b.className = cx(TW.desktopWinBtn, cls);
        b.innerHTML = `<svg class="${TW.icoXs}" aria-hidden="true"><use href="icons.svg#i-${iconId}"></use></svg>`;
        b.addEventListener('click', fn);
        return b;
      };
      host.appendChild(mkBtn('desktop-win-min', 'win-min', () => { if (api.windowMinimize) void api.windowMinimize(); }));
      host.appendChild(mkBtn('desktop-win-max', 'win-max', () => { if (api.windowToggleMaximize) void api.windowToggleMaximize(); }));
      host.appendChild(mkBtn('desktop-win-close', 'x', () => { if (api.windowClose) void api.windowClose(); }, TW.desktopWinClose));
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
  if (typeof api.isMaximized === 'function') {
    Promise.resolve(api.isMaximized()).then((m) => syncMaximizedButton(Boolean(m))).catch(() => {});
  }

  if (boundDesktopApi !== api) {
    boundDesktopApi = api;
    if (typeof api.onNativeThemeChanged === 'function') {
      api.onNativeThemeChanged((t) => {
        if (t === 'dark' || t === 'light') state.electronNativeTheme = t;
        if (state.theme === 'auto') setTheme('auto');
      });
    }
    if (typeof api.onMaximizedChange === 'function') {
      api.onMaximizedChange((maximized) => syncMaximizedButton(Boolean(maximized)));
    }
    if (typeof api.onSidecarStatus === 'function') {
      api.onSidecarStatus((status) => handleSidecarStatus(status));
    }
  }
}

mountDesktopChrome();
