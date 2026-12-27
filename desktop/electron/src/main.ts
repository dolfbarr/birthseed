import {
  app,
  BrowserWindow,
  dialog,
  ipcMain,
  Menu,
  MenuItemConstructorOptions,
  nativeTheme,
  screen,
  session,
  shell,
} from 'electron';
import { chmodSync, existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import {
  formatString,
  getStrings,
  loadSavedLang,
  normalizeLang,
  saveLangPref,
  SupportedLang,
} from './i18n';
import { formatCatalogError, ResolvedErrorMessage } from './error_catalog';
import {
  assertTrustedSender,
  clampFilenameUtf8,
  isAllowedExternalUrl,
  isAllowedLocalUrl,
  isTrustedSender,
  MAX_FILENAME_UTF8_BYTES,
  MAX_PDF_HTML_BYTES,
  validatePdfHtmlPayload,
} from './security';
import {
  ELECTRON_MENU_ACCELERATORS,
  matchElectronZoomInput,
} from './shortcuts';
import {
  ReadyEnvelope,
  resolveSidecarBinaryPath,
  SidecarSupervisor,
} from './sidecar';
import { initOptionalSteamBridge, SteamBridge } from './steam';
import {
  DisplayRect,
  loadWindowBounds,
  MIN_WINDOW_HEIGHT,
  MIN_WINDOW_WIDTH,
  saveWindowBounds,
  WindowBoundsState,
} from './window_bounds';

export { isAllowedLocalUrl, isTrustedSender } from './security';

export const MIN_ZOOM_FACTOR = 0.75;
export const MAX_ZOOM_FACTOR = 1.5;
export const ZOOM_STEP = 0.1;
export const MAX_RENDERER_CRASH_RELOADS = 3;
export const RENDERER_CRASH_RESET_MS = 60_000;
export const PDF_PRINT_PARTITION = 'birthseed-pdf-print';
export const GITHUB_REPO_URL = 'https://github.com/dolfbarr/birthseed';
export const WEBSITE_URL = 'https://dolfbarr.github.io/birthseed/';

let mainWindow: BrowserWindow | null = null;
let sidecar: SidecarSupervisor | null = null;
let readyEnv: ReadyEnvelope | null = null;
let steamBridge: SteamBridge | null = null;
let activeOrigin = '';
let activeWsUrl = '';
let saveDir = '';
let boundsFilePath = '';
let shellPrefsPath = '';
let currentLang: SupportedLang = 'en';
let sessionSecurityInstalled = false;
let themeListenerInstalled = false;
let pdfPrintSession: Electron.Session | null = null;

const allowedPdfTempFiles = new Set<string>();

/**
 * Registers an `ipcMain.handle` listener wrapped with strict `senderFrame` origin verification
 * against the active local sidecar origin (ADR-0004 §3.2).
 */
export function handleVerified<TArgs extends unknown[], TResult>(
  channel: string,
  handler: (event: Electron.IpcMainInvokeEvent, ...args: TArgs) => TResult | Promise<TResult>,
): void {
  ipcMain.handle(channel, (event, ...args) => {
    assertTrustedSender(event, activeOrigin);
    return handler(event, ...(args as TArgs));
  });
}

/**
 * Registers an `ipcMain.on` listener wrapped with strict `senderFrame` origin verification
 * against the active local sidecar origin (ADR-0004 §3.2).
 */
export function onVerified<TArgs extends unknown[]>(
  channel: string,
  handler: (event: Electron.IpcMainEvent, ...args: TArgs) => void,
  onUntrusted?: (event: Electron.IpcMainEvent) => void,
): void {
  ipcMain.on(channel, (event, ...args) => {
    if (!isTrustedSender(event, activeOrigin)) {
      if (onUntrusted) {
        onUntrusted(event);
      }
      return;
    }
    handler(event, ...(args as TArgs));
  });
}

/**
 * Forwards OS Russian locale (`ru`) to the Go sidecar on true first boot when neither
 * Electron's `shell-prefs.json` nor the sidecar's `prefs.json` exists yet (QA-58).
 */
export function resolveInitialSidecarLang(
  shellPrefsFile: string,
  saveDataDir: string,
  osLocale?: string,
): SupportedLang | undefined {
  if ((shellPrefsFile && existsSync(shellPrefsFile)) || (saveDataDir && existsSync(join(saveDataDir, 'prefs.json')))) {
    return undefined;
  }
  return normalizeLang(osLocale) === 'ru' ? 'ru' : undefined;
}

export function isSmokeExitMode(): boolean {
  return process.env.BIRTHSEED_SMOKE_EXIT_ON_READY === '1';
}

export function clampZoomFactor(factor: number): number {
  if (!Number.isFinite(factor)) return 1.0;
  const clamped = Math.min(MAX_ZOOM_FACTOR, Math.max(MIN_ZOOM_FACTOR, factor));
  return Math.round(clamped * 100) / 100;
}

export function resolveAppIconPath(baseDir: string = __dirname): string | undefined {
  const candidates = [
    resolve(baseDir, '..', 'build', 'icon.png'),
    resolve(baseDir, '..', 'build', 'icons', '512x512.png'),
  ];
  for (const candidate of candidates) {
    if (existsSync(candidate)) {
      return candidate;
    }
  }
  return undefined;
}

export function writeRestrictedFile(
  filePath: string,
  data: string | Uint8Array,
  encoding?: BufferEncoding,
): void {
  if (encoding && typeof data === 'string') {
    writeFileSync(filePath, data, { encoding, mode: 0o600 });
  } else {
    writeFileSync(filePath, data, { mode: 0o600 });
  }
  try {
    chmodSync(filePath, 0o600);
  } catch {
    // Ignore platforms without POSIX chmod
  }
}

export function ensurePrivateDir(dirPath: string): void {
  mkdirSync(dirPath, { recursive: true, mode: 0o750 });
  try {
    chmodSync(dirPath, 0o750);
  } catch {
    // Ignore platforms without POSIX chmod
  }
}

export function buildMacMenuTemplate(
  lang: SupportedLang,
  handlers: {
    openSaveFolder: () => void;
    zoomIn: () => void;
    zoomOut: () => void;
    resetZoom: () => void;
    openExternal: (url: string) => void;
  },
): MenuItemConstructorOptions[] {
  const s = getStrings(lang);
  return [
    {
      label: 'Birthseed',
      submenu: [
        { role: 'about', label: s.menuAppAbout },
        { type: 'separator' },
        { role: 'hide', label: s.menuAppHide },
        { role: 'hideOthers', label: s.menuAppHideOthers },
        { role: 'unhide', label: s.menuAppUnhide },
        { type: 'separator' },
        { role: 'quit', label: s.menuAppQuit },
      ],
    },
    {
      label: s.menuFile,
      submenu: [
        { label: s.menuFileOpenSaves, click: handlers.openSaveFolder },
        { type: 'separator' },
        { role: 'close', label: s.menuFileClose },
      ],
    },
    {
      label: s.menuEdit,
      submenu: [
        { role: 'undo', label: s.menuEditUndo },
        { role: 'redo', label: s.menuEditRedo },
        { type: 'separator' },
        { role: 'cut', label: s.menuEditCut },
        { role: 'copy', label: s.menuEditCopy },
        { role: 'paste', label: s.menuEditPaste },
        { role: 'selectAll', label: s.menuEditSelectAll },
      ],
    },
    {
      label: s.menuView,
      submenu: [
        { label: s.menuViewZoomIn, accelerator: ELECTRON_MENU_ACCELERATORS.zoom_in, click: handlers.zoomIn },
        { label: s.menuViewZoomOut, accelerator: ELECTRON_MENU_ACCELERATORS.zoom_out, click: handlers.zoomOut },
        { label: s.menuViewResetZoom, accelerator: ELECTRON_MENU_ACCELERATORS.zoom_reset, click: handlers.resetZoom },
        { type: 'separator' },
        { role: 'togglefullscreen', label: s.menuViewToggleFullscreen },
      ],
    },
    {
      label: s.menuWindow,
      submenu: [
        { role: 'minimize', label: s.menuWindowMinimize },
        { role: 'zoom', label: s.menuWindowZoom },
        { type: 'separator' },
        { role: 'front', label: s.menuWindowFront },
      ],
    },
    {
      label: s.menuHelp,
      submenu: [
        { label: s.menuHelpRepo, click: () => handlers.openExternal(GITHUB_REPO_URL) },
        { label: s.menuHelpSite, click: () => handlers.openExternal(WEBSITE_URL) },
      ],
    },
  ];
}

function applyZoomDelta(delta: number | 'reset'): void {
  if (!mainWindow || mainWindow.isDestroyed()) return;
  const next =
    delta === 'reset'
      ? 1.0
      : clampZoomFactor(mainWindow.webContents.getZoomFactor() + delta);
  mainWindow.webContents.setZoomFactor(next);
}

function applyApplicationMenu(): void {
  if (process.platform === 'darwin') {
    const template = buildMacMenuTemplate(currentLang, {
      openSaveFolder: () => {
        if (saveDir) {
          ensurePrivateDir(saveDir);
          void shell.openPath(saveDir);
        }
      },
      zoomIn: () => applyZoomDelta(ZOOM_STEP),
      zoomOut: () => applyZoomDelta(-ZOOM_STEP),
      resetZoom: () => applyZoomDelta('reset'),
      openExternal: (url: string) => {
        if (isAllowedExternalUrl(url)) {
          void shell.openExternal(url);
        }
      },
    });
    Menu.setApplicationMenu(Menu.buildFromTemplate(template));
  } else {
    // Remove default Electron menu on Linux/Windows so F5, Ctrl+R, Space, and / reach the app's global hotkeys cleanly.
    Menu.setApplicationMenu(null);
  }
}

export function installSessionSecurity(
  targetSession: Electron.Session,
  getPolicy: () => {
    expectedOrigin: string;
    wsUrl?: string;
    allowBlob?: boolean;
    allowedFilePaths?: ReadonlySet<string>;
  },
): void {
  targetSession.setPermissionRequestHandler((_webContents, _permission, callback) => {
    callback(false);
  });
  targetSession.setPermissionCheckHandler(() => false);
  targetSession.webRequest.onBeforeRequest((details, callback) => {
    const policy = getPolicy();
    const allowed = isAllowedLocalUrl(details.url, policy.expectedOrigin, {
      wsUrl: policy.wsUrl,
      allowBlob: policy.allowBlob,
      allowInlineMediaData: true,
      allowBoundedHtmlData: false,
      allowedFilePaths: policy.allowedFilePaths,
    });
    callback({ cancel: !allowed });
  });
}

function ensureGlobalSessionAndThemeListeners(): void {
  if (!sessionSecurityInstalled) {
    sessionSecurityInstalled = true;
    installSessionSecurity(session.defaultSession, () => ({
      expectedOrigin: activeOrigin,
      wsUrl: activeWsUrl,
      allowBlob: true,
    }));
  }

  if (!themeListenerInstalled) {
    themeListenerInstalled = true;
    nativeTheme.on('updated', () => {
      const mode = nativeTheme.shouldUseDarkColors ? 'dark' : 'light';
      if (mainWindow && !mainWindow.isDestroyed()) {
        mainWindow.webContents.send('birthseed:native-theme-changed', mode);
      }
    });
  }
}

function updateActiveReadyEnvelope(env: ReadyEnvelope): void {
  readyEnv = env;
  activeOrigin = new URL(env.http_url).origin;
  activeWsUrl = env.ws_url;
}

function collectDisplayWorkAreas(): DisplayRect[] {
  try {
    return screen.getAllDisplays().map((d) => ({
      x: d.workArea.x,
      y: d.workArea.y,
      width: d.workArea.width,
      height: d.workArea.height,
    }));
  } catch {
    return [];
  }
}

function persistMainWindowBounds(win: BrowserWindow): void {
  if (!boundsFilePath || win.isDestroyed()) return;
  const normal = win.getNormalBounds();
  const payload: WindowBoundsState = {
    x: normal.x,
    y: normal.y,
    width: normal.width,
    height: normal.height,
    isMaximized: win.isMaximized(),
  };
  saveWindowBounds(boundsFilePath, payload);
}

function getOrCreatePdfPrintSession(): Electron.Session {
  if (!pdfPrintSession) {
    pdfPrintSession = session.fromPartition(PDF_PRINT_PARTITION, { cache: false });
    installSessionSecurity(pdfPrintSession, () => ({
      expectedOrigin: activeOrigin,
      allowBlob: false,
      allowedFilePaths: allowedPdfTempFiles,
    }));
  }
  return pdfPrintSession;
}

export async function renderBoundedHtmlToPdfBuffer(html: string): Promise<Buffer> {
  const tempDir = mkdtempSync(join(tmpdir(), 'birthseed-pdf-'));
  try {
    chmodSync(tempDir, 0o700);
  } catch {
    // Ignore platforms without POSIX chmod
  }
  const tempHtmlPath = resolve(join(tempDir, 'album.html'));
  writeFileSync(tempHtmlPath, html, { encoding: 'utf8', mode: 0o600 });
  try {
    chmodSync(tempHtmlPath, 0o600);
  } catch {
    // Ignore platforms without POSIX chmod
  }
  allowedPdfTempFiles.add(tempHtmlPath);

  const printSession = getOrCreatePdfPrintSession();

  const printWin = new BrowserWindow({
    show: false,
    width: 900,
    height: 1200,
    webPreferences: {
      session: printSession,
      contextIsolation: true,
      sandbox: true,
      nodeIntegration: false,
      webSecurity: true,
      allowRunningInsecureContent: false,
      javascript: false,
    },
  });

  printWin.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
  printWin.webContents.on('will-navigate', (event, targetUrl) => {
    if (
      !isAllowedLocalUrl(targetUrl, activeOrigin, {
        allowBlob: false,
        allowInlineMediaData: false,
        allowedFilePaths: allowedPdfTempFiles,
      })
    ) {
      event.preventDefault();
    }
  });

  try {
    await printWin.loadFile(tempHtmlPath);
    return await printWin.webContents.printToPDF({
      printBackground: true,
      pageSize: 'A4',
      preferCSSPageSize: true,
    });
  } finally {
    printWin.destroy();
    allowedPdfTempFiles.delete(tempHtmlPath);
    rmSync(tempDir, { recursive: true, force: true });
  }
}

export function registerIPC(): void {
  onVerified(
    'birthseed:bootstrap',
    (event) => {
      event.returnValue = {
        authToken: sidecar?.getAuthToken() ?? '',
        platform: process.platform,
        version: app.getVersion(),
        lang: currentLang,
      };
    },
    (event) => {
      event.returnValue = {
        authToken: '',
        platform: process.platform,
        version: app.getVersion(),
        lang: currentLang,
      };
    },
  );

  handleVerified('birthseed:win-minimize', () => {
    mainWindow?.minimize();
  });

  handleVerified('birthseed:win-toggle-max', () => {
    if (!mainWindow) return;
    if (mainWindow.isMaximized()) mainWindow.unmaximize();
    else mainWindow.maximize();
  });

  handleVerified('birthseed:win-is-maximized', (): boolean => {
    return Boolean(mainWindow && !mainWindow.isDestroyed() && mainWindow.isMaximized());
  });

  handleVerified('birthseed:win-close', () => {
    mainWindow?.close();
  });

  handleVerified('birthseed:open-save-folder', async (): Promise<string> => {
    if (saveDir) {
      ensurePrivateDir(saveDir);
      await shell.openPath(saveDir);
    }
    return saveDir;
  });

  handleVerified(
    'birthseed:save-text-file',
    async (
      _event,
      payload: { defaultName?: string; content?: string },
    ): Promise<{ saved: boolean; path?: string; error?: string }> => {
      if (!mainWindow) return { saved: false };
      const s = getStrings(currentLang);
      const safeName = clampFilenameUtf8(
        payload?.defaultName,
        'birthseed_export.txt',
        MAX_FILENAME_UTF8_BYTES,
      );
      try {
        const result = await dialog.showSaveDialog(mainWindow, {
          title: s.saveExportTitle,
          defaultPath: join(app.getPath('documents'), safeName),
          filters: [
            { name: s.saveExportFilterName, extensions: ['json', 'md', 'html', 'txt'] },
            { name: s.saveExportAllFiles, extensions: ['*'] },
          ],
        });
        if (result.canceled || !result.filePath) {
          return { saved: false };
        }
        writeRestrictedFile(result.filePath, String(payload?.content ?? ''), 'utf8');
        return { saved: true, path: result.filePath };
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err);
        process.stderr.write(`Birthseed Desktop saveTextFile error: ${msg}\n`);
        return { saved: false, error: 'save_failed' };
      }
    },
  );

  handleVerified(
    'birthseed:export-pdf',
    async (
      _event,
      payload: { defaultName?: string; html?: string },
    ): Promise<{ saved: boolean; path?: string; error?: string }> => {
      if (!mainWindow) return { saved: false };
      const s = getStrings(currentLang);
      const validated = validatePdfHtmlPayload(payload?.html, MAX_PDF_HTML_BYTES);
      if (!validated.ok) {
        if (validated.reason === 'empty') {
          return { saved: false, error: 'empty_html' };
        }
        const sizeMb = (validated.bytes / (1024 * 1024)).toFixed(2);
        const maxMb = (validated.maxBytes / (1024 * 1024)).toFixed(0);
        dialog.showErrorBox(
          s.pdfPayloadTooLargeTitle,
          formatString(s.pdfPayloadTooLargeDetail, { sizeMb, maxMb }),
        );
        return { saved: false, error: 'payload_too_large' };
      }

      const safeName = clampFilenameUtf8(
        payload?.defaultName,
        'birthseed_life_album.pdf',
        MAX_FILENAME_UTF8_BYTES,
      );
      try {
        const result = await dialog.showSaveDialog(mainWindow, {
          title: s.savePdfTitle,
          defaultPath: join(app.getPath('documents'), safeName),
          filters: [{ name: s.savePdfFilterName, extensions: ['pdf'] }],
        });
        if (result.canceled || !result.filePath) {
          return { saved: false };
        }

        const pdfBuf = await renderBoundedHtmlToPdfBuffer(validated.html);
        writeRestrictedFile(result.filePath, pdfBuf);
        return { saved: true, path: result.filePath };
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err);
        process.stderr.write(`Birthseed Desktop exportPDF error: ${msg}\n`);
        return { saved: false, error: 'export_failed' };
      }
    },
  );

  handleVerified('birthseed:get-native-theme', (): 'dark' | 'light' => {
    return nativeTheme.shouldUseDarkColors ? 'dark' : 'light';
  });

  handleVerified('birthseed:set-lang', (_event, lang: unknown): SupportedLang => {
    currentLang = normalizeLang(typeof lang === 'string' ? lang : undefined);
    if (shellPrefsPath) {
      saveLangPref(shellPrefsPath, currentLang);
    }
    applyApplicationMenu();
    return currentLang;
  });

  handleVerified(
    'birthseed:resolve-error',
    (_event, payload: { code?: number; errorKey?: string } | null | undefined): ResolvedErrorMessage | null => {
      return formatCatalogError(payload, currentLang);
    },
  );
}

function attachWindowErgonomics(win: BrowserWindow): void {
  // Localized right-click context menu for copy/paste/select-all
  win.webContents.on('context-menu', (_event, params) => {
    const s = getStrings(currentLang);
    const items: MenuItemConstructorOptions[] = [];
    if (params.isEditable) {
      items.push(
        { role: 'cut', label: s.contextMenuCut, enabled: params.editFlags.canCut },
        { role: 'copy', label: s.contextMenuCopy, enabled: params.editFlags.canCopy },
        { role: 'paste', label: s.contextMenuPaste, enabled: params.editFlags.canPaste },
        { type: 'separator' },
        { role: 'selectAll', label: s.contextMenuSelectAll, enabled: params.editFlags.canSelectAll },
      );
    } else if (params.selectionText && params.selectionText.trim().length > 0) {
      items.push(
        { role: 'copy', label: s.contextMenuCopy },
        { role: 'selectAll', label: s.contextMenuSelectAll },
      );
    }
    if (items.length > 0) {
      Menu.buildFromTemplate(items).popup({ window: win });
    }
  });

  // Zoom accelerators (Ctrl+=, Ctrl+-, Ctrl+0; Cmd on macOS) via canonical shortcut registry (ADR-0005)
  win.webContents.on('before-input-event', (event, input) => {
    const zoomAction = matchElectronZoomInput(input, process.platform);
    if (!zoomAction) return;
    event.preventDefault();
    if (zoomAction === 'zoom_in') {
      applyZoomDelta(ZOOM_STEP);
    } else if (zoomAction === 'zoom_out') {
      applyZoomDelta(-ZOOM_STEP);
    } else if (zoomAction === 'zoom_reset') {
      applyZoomDelta('reset');
    }
  });

  // Emit maximize state changes for unified frameless chrome (UP-03)
  const emitMaximized = () => {
    if (!win.isDestroyed()) {
      win.webContents.send('birthseed:win-maximized-changed', win.isMaximized());
    }
  };
  win.on('maximize', () => {
    emitMaximized();
    persistMainWindowBounds(win);
  });
  win.on('unmaximize', () => {
    emitMaximized();
    persistMainWindowBounds(win);
  });

  let saveTimer: ReturnType<typeof setTimeout> | null = null;
  const scheduleBoundsSave = () => {
    if (saveTimer) clearTimeout(saveTimer);
    saveTimer = setTimeout(() => {
      saveTimer = null;
      persistMainWindowBounds(win);
    }, 250);
  };
  win.on('resize', scheduleBoundsSave);
  win.on('move', scheduleBoundsSave);
  win.on('close', () => {
    if (saveTimer) {
      clearTimeout(saveTimer);
      saveTimer = null;
    }
    persistMainWindowBounds(win);
  });

  // Renderer crash & load-failure recovery handlers
  win.webContents.on('did-fail-load', (_event, errorCode, errorDescription, validatedURL, isMainFrame) => {
    if (!isMainFrame || errorCode === -3) return; // Ignore aborted sub-loads
    process.stderr.write(
      `Birthseed Desktop did-fail-load (${errorCode}: ${errorDescription}) url=${validatedURL}\n`,
    );
    if (isSmokeExitMode()) {
      void handleFatalBootError(new Error(`did-fail-load (${errorCode}: ${errorDescription})`));
      return;
    }
    const s = getStrings(currentLang);
    dialog.showErrorBox(
      s.rendererLoadErrorTitle,
      formatString(s.rendererLoadErrorDetail, { code: errorCode, description: errorDescription }),
    );
  });

  let rendererCrashReloads = 0;
  let crashResetTimer: ReturnType<typeof setTimeout> | null = null;
  win.on('closed', () => {
    if (crashResetTimer) {
      clearTimeout(crashResetTimer);
      crashResetTimer = null;
    }
  });

  win.webContents.on('render-process-gone', (_event, details) => {
    if (details.reason === 'clean-exit') return;
    process.stderr.write(`Birthseed Desktop renderer gone: reason=${details.reason} exitCode=${details.exitCode}\n`);
    if (isSmokeExitMode()) {
      void handleFatalBootError(new Error(`render-process-gone (${details.reason})`));
      return;
    }
    rendererCrashReloads += 1;
    if (readyEnv && !win.isDestroyed() && rendererCrashReloads <= MAX_RENDERER_CRASH_RELOADS) {
      if (crashResetTimer) clearTimeout(crashResetTimer);
      crashResetTimer = setTimeout(() => {
        crashResetTimer = null;
        rendererCrashReloads = 0;
      }, RENDERER_CRASH_RESET_MS);
      crashResetTimer.unref();
      void win.loadURL(readyEnv.http_url);
    } else {
      const s = getStrings(currentLang);
      dialog.showErrorBox(
        s.rendererCrashTitle,
        formatString(s.rendererCrashDetail, { reason: details.reason }),
      );
    }
  });
}

async function createMainWindow(env: ReadyEnvelope): Promise<void> {
  updateActiveReadyEnvelope(env);
  ensureGlobalSessionAndThemeListeners();

  const bounds = boundsFilePath
    ? loadWindowBounds(boundsFilePath, collectDisplayWorkAreas(), MIN_WINDOW_WIDTH, MIN_WINDOW_HEIGHT)
    : loadWindowBounds('', collectDisplayWorkAreas(), MIN_WINDOW_WIDTH, MIN_WINDOW_HEIGHT);
  const iconPath = resolveAppIconPath();

  const win = new BrowserWindow({
    ...(bounds.x !== undefined && bounds.y !== undefined ? { x: bounds.x, y: bounds.y } : {}),
    width: bounds.width,
    height: bounds.height,
    minWidth: MIN_WINDOW_WIDTH,
    minHeight: MIN_WINDOW_HEIGHT,
    title: 'Birthseed',
    ...(iconPath ? { icon: iconPath } : {}),
    backgroundColor: nativeTheme.shouldUseDarkColors ? '#0D1117' : '#F7F5F0',
    frame: process.platform === 'darwin',
    ...(process.platform === 'darwin' ? { titleBarStyle: 'hiddenInset' as const } : {}),
    show: false,
    webPreferences: {
      preload: join(__dirname, 'preload.js'),
      contextIsolation: true,
      sandbox: true,
      nodeIntegration: false,
      webSecurity: true,
      allowRunningInsecureContent: false,
      spellcheck: false,
    },
  });

  mainWindow = win;
  attachWindowErgonomics(win);

  win.webContents.setWindowOpenHandler(({ url }) => {
    if (isAllowedExternalUrl(url)) {
      void shell.openExternal(url);
    }
    return { action: 'deny' };
  });

  win.webContents.on('will-navigate', (event, targetUrl) => {
    if (!isAllowedLocalUrl(targetUrl, activeOrigin, { allowBlob: false, allowInlineMediaData: false })) {
      event.preventDefault();
    }
  });

  win.once('ready-to-show', () => {
    if (isSmokeExitMode()) return;
    if (bounds.isMaximized) {
      win.maximize();
    }
    win.show();
  });

  win.on('closed', () => {
    if (mainWindow === win) {
      mainWindow = null;
    }
  });

  await win.loadURL(env.http_url);

  if (isSmokeExitMode()) {
    let rendererReady = true;
    if (typeof win.webContents.executeJavaScript === 'function') {
      rendererReady = Boolean(
        await win.webContents.executeJavaScript(
          'Boolean(document.querySelector("#hud-identity"))',
          true,
        ),
      );
    }
    if (!rendererReady) {
      throw new Error('Birthseed renderer loaded without #hud-identity shell');
    }
    const smokeJson = JSON.stringify({
      smoke_ok: true,
      packaged: app.isPackaged,
      sim_version: env.sim_version,
      wire_version: env.wire_version,
      http_url: env.http_url,
    });
    if (process.env.BIRTHSEED_SMOKE_RESULT_FILE) {
      writeFileSync(process.env.BIRTHSEED_SMOKE_RESULT_FILE, `${smokeJson}\n`, {
        encoding: 'utf8',
        mode: 0o600,
      });
    }
    process.stdout.write(`${smokeJson}\n`);
    app.quit();
  }
}

export async function boot(): Promise<void> {
  if (!app.requestSingleInstanceLock()) {
    app.quit();
    return;
  }

  app.on('second-instance', () => {
    if (mainWindow) {
      if (mainWindow.isMinimized()) mainWindow.restore();
      mainWindow.focus();
    }
  });

  await app.whenReady();

  const userDataDir = app.getPath('userData');
  ensurePrivateDir(userDataDir);
  saveDir = process.env.BIRTHSEED_DATA_DIR || join(userDataDir, 'saves');
  ensurePrivateDir(saveDir);

  boundsFilePath = join(userDataDir, 'window-state.json');
  shellPrefsPath = join(userDataDir, 'shell-prefs.json');
  currentLang = loadSavedLang(shellPrefsPath, app.getLocale());

  applyApplicationMenu();
  ensureGlobalSessionAndThemeListeners();
  steamBridge = initOptionalSteamBridge(process.argv);

  const devRoot = app.isPackaged ? undefined : resolve(__dirname, '..', '..', '..');
  const binaryPath = resolveSidecarBinaryPath(process.resourcesPath, devRoot, app.isPackaged);

  const extraArgs: string[] = [];
  if (process.env.BIRTHSEED_CONFIG_PATH) {
    extraArgs.push('--config', process.env.BIRTHSEED_CONFIG_PATH);
  } else if (process.env.BIRTHSEED_DATA_DIR) {
    extraArgs.push('--config', join(saveDir, 'config.yaml'));
  }

  const initialSidecarLang = resolveInitialSidecarLang(shellPrefsPath, saveDir, app.getLocale());

  sidecar = new SidecarSupervisor({
    binaryPath,
    dataDir: saveDir,
    ...(initialSidecarLang ? { lang: initialSidecarLang } : {}),
    extraArgs,
    onUnexpectedExit: ({ attempt, maxRestarts }) => {
      if (mainWindow && !mainWindow.isDestroyed()) {
        mainWindow.webContents.send('birthseed:sidecar-status', {
          state: 'restarting',
          attempt,
          maxRestarts,
        });
      }
    },
    onRecovered: (newEnv, attempt) => {
      updateActiveReadyEnvelope(newEnv);
      if (mainWindow && !mainWindow.isDestroyed()) {
        mainWindow.webContents.once('did-finish-load', () => {
          if (mainWindow && !mainWindow.isDestroyed()) {
            mainWindow.webContents.send('birthseed:sidecar-status', {
              state: 'recovered',
              attempt,
            });
          }
        });
        void mainWindow.loadURL(newEnv.http_url);
      }
    },
    onRecoveryFailed: (err, attempts) => {
      if (mainWindow && !mainWindow.isDestroyed()) {
        mainWindow.webContents.send('birthseed:sidecar-status', {
          state: 'failed',
          attempt: attempts,
        });
      }
      const s = getStrings(currentLang);
      dialog.showErrorBox(
        s.sidecarCrashTitle,
        formatString(s.sidecarCrashDetail, { attempts, detail: err.message }),
      );
    },
  });

  registerIPC();
  const initialEnv = await sidecar.start();
  await createMainWindow(initialEnv);

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0 && readyEnv) {
      void createMainWindow(readyEnv);
    }
  });
}

export async function stopRuntime(): Promise<void> {
  try {
    await sidecar?.stop();
  } finally {
    steamBridge?.shutdown();
  }
}

export async function handleFatalBootError(err: unknown): Promise<void> {
  const msg = err instanceof Error ? err.message : String(err);
  process.stderr.write(`Birthseed Desktop fatal startup error: ${msg}\n`);
  if (!isSmokeExitMode()) {
    const s = getStrings(currentLang);
    dialog.showErrorBox(s.startupErrorTitle, formatString(s.startupErrorDetail, { detail: msg }));
  }
  try {
    app.releaseSingleInstanceLock?.();
  } catch {
    // Ignore if single-instance lock was never acquired
  }
  try {
    await stopRuntime();
  } catch {
    // Ignore shutdown errors during fatal exit
  }
  app.exit(1);
}

let isQuitting = false;
if (process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT !== '1') {
  app.on('before-quit', (event) => {
    if (isQuitting) return;
    isQuitting = true;
    event.preventDefault();
    void stopRuntime().finally(() => {
      app.exit(0);
    });
  });

  app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') {
      app.quit();
    }
  });

  void boot().catch((err: unknown) => {
    void handleFatalBootError(err);
  });
}
