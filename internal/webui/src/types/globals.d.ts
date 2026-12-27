/* Global ambient declarations for Electron Desktop IPC bridge, js/wasm RPC bridge, and browser APIs */

export type DesktopLang = 'en' | 'ru';

export type SidecarLifecycleState =
  | 'restarting'
  | 'recovered'
  | 'failed'
  | 'disconnected'
  | 'exited';

export interface SidecarStatusEvent {
  state: SidecarLifecycleState | string;
  attempt?: number;
  maxRestarts?: number;
}

export interface ResolvedDesktopError {
  message: string;
  messageKey: string;
  recovery: string;
  severity: 'info' | 'warning' | 'error';
}

export interface DesktopFileResult {
  saved: boolean;
  path?: string;
  error?: string;
}

export interface BirthseedDesktopBridge {
  authToken?: string;
  platform?: string;
  version?: string;
  lang?: DesktopLang;
  isElectron?: boolean;
  windowMinimize?: () => Promise<void> | void;
  windowToggleMaximize?: () => Promise<void> | void;
  windowClose?: () => Promise<void> | void;
  isMaximized?: () => Promise<boolean> | boolean;
  onMaximizedChange?: (callback: (maximized: boolean) => void) => (() => void) | void;
  openSaveFolder?: () => Promise<string> | void;
  saveTextFile?: (defaultName: string, content: string) => Promise<DesktopFileResult>;
  exportPDF?: (defaultName: string, html: string) => Promise<DesktopFileResult>;
  getNativeTheme?: () => Promise<'dark' | 'light'> | 'dark' | 'light';
  onNativeThemeChanged?: (callback: (theme: 'dark' | 'light') => void) => (() => void) | void;
  setLang?: (lang: DesktopLang) => Promise<DesktopLang> | void;
  resolveError?: (payload: { code?: number; errorKey?: string }) => Promise<ResolvedDesktopError | null>;
  onSidecarStatus?: (callback: (status: SidecarStatusEvent) => void) => (() => void) | void;
}

declare global {
  interface Window {
    birthseedDesktop?: BirthseedDesktopBridge;
    webkitAudioContext?: typeof AudioContext;
  }

  interface HTMLDialogElement {
    _bsOnCloseListener?: () => void;
  }

  // eslint-disable-next-line no-var
  var birthseedWasmRPC: ((raw: string) => string) | undefined;
  // eslint-disable-next-line no-var
  var birthseedDesktop: BirthseedDesktopBridge | undefined;
}
