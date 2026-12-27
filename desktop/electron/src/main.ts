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
import { basename, join, resolve } from 'node:path';
import {
  formatString,
  getStrings,
  loadSavedLang,
  normalizeLang,
  saveLangPref,
  SupportedLang,
} from './i18n';
import {
  assertTrustedSender,
  isAllowedExternalUrl,
  isAllowedLocalUrl,
  isTrustedSender,
  MAX_PDF_HTML_BYTES,
  validatePdfHtmlPayload,
} from './security';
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

const allowedPdfTempFiles = new Set<string>();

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
        { label: s.menuViewZoomIn, accelerator: 'CmdOrCtrl+=', click: handlers.zoomIn },
        { label: s.menuViewZoomOut, accelerator: 'CmdOrCtrl+-', click: handlers.zoomOut },
        { label: s.menuViewResetZoom, accelerator: 'CmdOrCtrl+0', click: handlers.resetZoom },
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

  const printPartition = `birthseed-pdf-${process.pid}-${Date.now()}`;
  const printSession = session.fromPartition(printPartition, { cache: false });
  installSessionSecurity(printSession, () => ({
    expectedOrigin: activeOrigin,
    allowBlob: false,
    allowedFilePaths: allowedPdfTempFiles,
  }));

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
  ipcMain.on('birthseed:bootstrap', (event) => {
    if (!isTrustedSender(event, activeOrigin)) {
      event.returnValue = {
        authToken: '',
        platform: process.platform,
        version: app.getVersion(),
        lang: currentLang,
      };
      return;
    }
    event.returnValue = {
      authToken: sidecar?.getAuthToken() ?? '',
      platform: process.platform,
      version: app.getVersion(),
      lang: currentLang,
    };
  });

  ipcMain.handle('birthseed:win-minimize', (event) => {
    assertTrustedSender(event, activeOrigin);
    mainWindow?.minimize();
  });

  ipcMain.handle('birthseed:win-toggle-max', (event) => {
    assertTrustedSender(event, activeOrigin);
    if (!mainWindow) return;
    if (mainWindow.isMaximized()) mainWindow.unmaximize();
    else mainWindow.maximize();
  });

  ipcMain.handle('birthseed:win-is-maximized', (event): boolean => {
    assertTrustedSender(event, activeOrigin);
    return Boolean(mainWindow && !mainWindow.isDestroyed() && mainWindow.isMaximized());
  });

  ipcMain.handle('birthseed:win-close', (event) => {
    assertTrustedSender(event, activeOrigin);
    mainWindow?.close();
  });

  ipcMain.handle('birthseed:open-save-folder', async (event): Promise<string> => {
    assertTrustedSender(event, activeOrigin);
    if (saveDir) {
      ensurePrivateDir(saveDir);
      await shell.openPath(saveDir);
    }
    return saveDir;
  });

  ipcMain.handle(
    'birthseed:save-text-file',
    async (
      event,
      payload: { defaultName?: string; content?: string },
    ): Promise<{ saved: boolean; path?: string }> => {
      assertTrustedSender(event, activeOrigin);
      if (!mainWindow) return { saved: false };
      const s = getStrings(currentLang);
      const safeName = basename(String(payload?.defaultName || 'birthseed_export.txt'));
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
      writeFileSync(result.filePath, String(payload?.content ?? ''), { encoding: 'utf8', mode: 0o600 });
      try {
        chmodSync(result.filePath, 0o600);
      } catch {
        // Ignore platforms without POSIX chmod
      }
      return { saved: true, path: result.filePath };
    },
  );

  ipcMain.handle(
    'birthseed:export-pdf',
    async (
      event,
      payload: { defaultName?: string; html?: string },
    ): Promise<{ saved: boolean; path?: string; error?: string }> => {
      assertTrustedSender(event, activeOrigin);
      if (!mainWindow) return { saved: false };
      const s = getStrings(currentLang);
      const validated = validatePdfHtmlPayload(payload?.html, MAX_PDF_HTML_BYTES);
      if (!validated.ok) {
        const sizeMb = (validated.bytes / (1024 * 1024)).toFixed(2);
        const maxMb = (validated.maxBytes / (1024 * 1024)).toFixed(0);
        dialog.showErrorBox(
          s.pdfPayloadTooLargeTitle,
          formatString(s.pdfPayloadTooLargeDetail, { sizeMb, maxMb }),
        );
        return { saved: false, error: 'payload_too_large' };
      }

      const safeName = basename(String(payload?.defaultName || 'birthseed_life_album.pdf'));
      const result = await dialog.showSaveDialog(mainWindow, {
        title: s.savePdfTitle,
        defaultPath: join(app.getPath('documents'), safeName),
        filters: [{ name: s.savePdfFilterName, extensions: ['pdf'] }],
      });
      if (result.canceled || !result.filePath) {
        return { saved: false };
      }

      const pdfBuf = await renderBoundedHtmlToPdfBuffer(validated.html);
      writeFileSync(result.filePath, pdfBuf, { mode: 0o600 });
      try {
        chmodSync(result.filePath, 0o600);
      } catch {
        // Ignore platforms without POSIX chmod
      }
      return { saved: true, path: result.filePath };
    },
  );

  ipcMain.handle('birthseed:get-native-theme', (event): 'dark' | 'light' => {
    assertTrustedSender(event, activeOrigin);
    return nativeTheme.shouldUseDarkColors ? 'dark' : 'light';
  });

  ipcMain.handle('birthseed:set-lang', (event, lang: unknown): SupportedLang => {
    assertTrustedSender(event, activeOrigin);
    currentLang = normalizeLang(typeof lang === 'string' ? lang : undefined);
    if (shellPrefsPath) {
      saveLangPref(shellPrefsPath, currentLang);
    }
    applyApplicationMenu();
    return currentLang;
  });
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

  // Zoom accelerators (Ctrl+=, Ctrl+-, Ctrl+0; Cmd on macOS) even when Linux/Win menu is null
  win.webContents.on('before-input-event', (event, input) => {
    if (input.type !== 'keyDown') return;
    const mod = process.platform === 'darwin' ? input.meta : input.control;
    if (!mod || input.alt) return;
    if (input.key === '=' || input.key === '+') {
      event.preventDefault();
      applyZoomDelta(ZOOM_STEP);
    } else if (input.key === '-') {
      event.preventDefault();
      applyZoomDelta(-ZOOM_STEP);
    } else if (input.key === '0') {
      event.preventDefault();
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

  win.webContents.on('render-process-gone', (_event, details) => {
    if (details.reason === 'clean-exit') return;
    process.stderr.write(`Birthseed Desktop renderer gone: reason=${details.reason} exitCode=${details.exitCode}\n`);
    if (isSmokeExitMode()) {
      void handleFatalBootError(new Error(`render-process-gone (${details.reason})`));
      return;
    }
    if (readyEnv && !win.isDestroyed()) {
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

  sidecar = new SidecarSupervisor({
    binaryPath,
    dataDir: saveDir,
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
