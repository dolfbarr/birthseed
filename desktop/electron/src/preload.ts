import { contextBridge, ipcRenderer } from 'electron';

export type DesktopLang = 'en' | 'ru';

export interface SidecarStatusEvent {
  state: 'restarting' | 'recovered' | 'failed';
  attempt?: number;
  maxRestarts?: number;
}

export interface BootstrapMeta {
  authToken: string;
  platform: string;
  version: string;
  lang?: DesktopLang;
}

export interface ResolvedDesktopError {
  message: string;
  messageKey: string;
  recovery: string;
  severity: 'info' | 'warning' | 'error';
}

export interface BirthseedDesktopBridge {
  authToken: string;
  platform: string;
  version: string;
  lang: DesktopLang;
  windowMinimize: () => Promise<void>;
  windowToggleMaximize: () => Promise<void>;
  windowClose: () => Promise<void>;
  isMaximized: () => Promise<boolean>;
  onMaximizedChange: (callback: (maximized: boolean) => void) => () => void;
  openSaveFolder: () => Promise<string>;
  saveTextFile: (defaultName: string, content: string) => Promise<{ saved: boolean; path?: string; error?: string }>;
  exportPDF: (defaultName: string, html: string) => Promise<{ saved: boolean; path?: string; error?: string }>;
  getNativeTheme: () => Promise<'dark' | 'light'>;
  onNativeThemeChanged: (callback: (theme: 'dark' | 'light') => void) => () => void;
  setLang: (lang: DesktopLang) => Promise<DesktopLang>;
  resolveError: (payload: { code?: number; errorKey?: string }) => Promise<ResolvedDesktopError | null>;
  onSidecarStatus: (callback: (status: SidecarStatusEvent) => void) => () => void;
}

const meta = ipcRenderer.sendSync('birthseed:bootstrap') as BootstrapMeta;

const bridge: BirthseedDesktopBridge = {
  authToken: meta?.authToken ?? '',
  platform: meta?.platform ?? '',
  version: meta?.version ?? '',
  lang: meta?.lang === 'ru' ? 'ru' : 'en',
  windowMinimize: (): Promise<void> => ipcRenderer.invoke('birthseed:win-minimize'),
  windowToggleMaximize: (): Promise<void> => ipcRenderer.invoke('birthseed:win-toggle-max'),
  windowClose: (): Promise<void> => ipcRenderer.invoke('birthseed:win-close'),
  isMaximized: (): Promise<boolean> => ipcRenderer.invoke('birthseed:win-is-maximized'),
  onMaximizedChange: (callback: (maximized: boolean) => void): (() => void) => {
    if (typeof callback !== 'function') return () => {};
    const listener = (_event: Electron.IpcRendererEvent, maximized: boolean) => {
      callback(Boolean(maximized));
    };
    ipcRenderer.on('birthseed:win-maximized-changed', listener);
    return () => {
      ipcRenderer.removeListener('birthseed:win-maximized-changed', listener);
    };
  },
  openSaveFolder: (): Promise<string> => ipcRenderer.invoke('birthseed:open-save-folder'),
  saveTextFile: (
    defaultName: string,
    content: string,
  ): Promise<{ saved: boolean; path?: string; error?: string }> =>
    ipcRenderer.invoke('birthseed:save-text-file', { defaultName, content }),
  exportPDF: (defaultName: string, html: string): Promise<{ saved: boolean; path?: string; error?: string }> =>
    ipcRenderer.invoke('birthseed:export-pdf', { defaultName, html }),
  getNativeTheme: (): Promise<'dark' | 'light'> => ipcRenderer.invoke('birthseed:get-native-theme'),
  onNativeThemeChanged: (callback: (theme: 'dark' | 'light') => void): (() => void) => {
    if (typeof callback !== 'function') return () => {};
    const listener = (_event: Electron.IpcRendererEvent, theme: 'dark' | 'light') => {
      callback(theme);
    };
    ipcRenderer.on('birthseed:native-theme-changed', listener);
    return () => {
      ipcRenderer.removeListener('birthseed:native-theme-changed', listener);
    };
  },
  setLang: (lang: DesktopLang): Promise<DesktopLang> => ipcRenderer.invoke('birthseed:set-lang', lang),
  resolveError: (payload: { code?: number; errorKey?: string }): Promise<ResolvedDesktopError | null> =>
    ipcRenderer.invoke('birthseed:resolve-error', payload),
  onSidecarStatus: (callback: (status: SidecarStatusEvent) => void): (() => void) => {
    if (typeof callback !== 'function') return () => {};
    const listener = (_event: Electron.IpcRendererEvent, status: SidecarStatusEvent) => {
      callback(status);
    };
    ipcRenderer.on('birthseed:sidecar-status', listener);
    return () => {
      ipcRenderer.removeListener('birthseed:sidecar-status', listener);
    };
  },
};

contextBridge.exposeInMainWorld('birthseedDesktop', bridge);
