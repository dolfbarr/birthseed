import { contextBridge, ipcRenderer } from 'electron';

interface BootstrapMeta {
  authToken: string;
  platform: string;
  version: string;
}

const meta = ipcRenderer.sendSync('birthseed:bootstrap') as BootstrapMeta;

contextBridge.exposeInMainWorld('birthseedDesktop', {
  authToken: meta.authToken,
  platform: meta.platform,
  version: meta.version,
  windowMinimize: (): Promise<void> => ipcRenderer.invoke('birthseed:win-minimize'),
  windowToggleMaximize: (): Promise<void> => ipcRenderer.invoke('birthseed:win-toggle-max'),
  windowClose: (): Promise<void> => ipcRenderer.invoke('birthseed:win-close'),
  openSaveFolder: (): Promise<string> => ipcRenderer.invoke('birthseed:open-save-folder'),
  saveTextFile: (defaultName: string, content: string): Promise<{ saved: boolean; path?: string }> =>
    ipcRenderer.invoke('birthseed:save-text-file', { defaultName, content }),
  exportPDF: (defaultName: string, html: string): Promise<{ saved: boolean; path?: string }> =>
    ipcRenderer.invoke('birthseed:export-pdf', { defaultName, html }),
  getNativeTheme: (): Promise<'dark' | 'light'> => ipcRenderer.invoke('birthseed:get-native-theme'),
  onNativeThemeChanged: (callback: (theme: 'dark' | 'light') => void): (() => void) => {
    const listener = (_event: Electron.IpcRendererEvent, theme: 'dark' | 'light') => {
      callback(theme);
    };
    ipcRenderer.on('birthseed:native-theme-changed', listener);
    return () => {
      ipcRenderer.removeListener('birthseed:native-theme-changed', listener);
    };
  },
});
