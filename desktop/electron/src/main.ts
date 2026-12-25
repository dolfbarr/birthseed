import { app, BrowserWindow, dialog, ipcMain, Menu, nativeTheme, session, shell } from 'electron';
import { mkdirSync, writeFileSync } from 'node:fs';
import { basename, join, resolve } from 'node:path';
import { ReadyEnvelope, resolveSidecarBinaryPath, SidecarSupervisor } from './sidecar';
import { initOptionalSteamBridge, SteamBridge } from './steam';

let mainWindow: BrowserWindow | null = null;
let sidecar: SidecarSupervisor | null = null;
let readyEnv: ReadyEnvelope | null = null;
let steamBridge: SteamBridge | null = null;
let saveDir = '';

function isAllowedLoopbackURL(rawUrl: string, expectedOrigin: string): boolean {
  try {
    const parsed = new URL(rawUrl);
    return parsed.origin === expectedOrigin;
  } catch {
    return false;
  }
}

function registerIPC(): void {
  ipcMain.on('birthseed:bootstrap', (event) => {
    event.returnValue = {
      authToken: sidecar?.getAuthToken() ?? '',
      platform: process.platform,
      version: app.getVersion(),
    };
  });

  ipcMain.handle('birthseed:win-minimize', () => {
    mainWindow?.minimize();
  });

  ipcMain.handle('birthseed:win-toggle-max', () => {
    if (!mainWindow) return;
    if (mainWindow.isMaximized()) mainWindow.unmaximize();
    else mainWindow.maximize();
  });

  ipcMain.handle('birthseed:win-close', () => {
    mainWindow?.close();
  });

  ipcMain.handle('birthseed:open-save-folder', async (): Promise<string> => {
    if (saveDir) {
      mkdirSync(saveDir, { recursive: true });
      await shell.openPath(saveDir);
    }
    return saveDir;
  });

  ipcMain.handle(
    'birthseed:save-text-file',
    async (_event, payload: { defaultName?: string; content?: string }): Promise<{ saved: boolean; path?: string }> => {
      if (!mainWindow) return { saved: false };
      const safeName = basename(String(payload?.defaultName || 'birthseed_export.txt'));
      const result = await dialog.showSaveDialog(mainWindow, {
        title: 'Save Birthseed Export',
        defaultPath: join(app.getPath('documents'), safeName),
        filters: [
          { name: 'Birthseed Exports', extensions: ['json', 'md', 'html', 'txt'] },
          { name: 'All Files', extensions: ['*'] },
        ],
      });
      if (result.canceled || !result.filePath) {
        return { saved: false };
      }
      writeFileSync(result.filePath, String(payload?.content ?? ''), { encoding: 'utf8', mode: 0o600 });
      return { saved: true, path: result.filePath };
    },
  );

  ipcMain.handle(
    'birthseed:export-pdf',
    async (_event, payload: { defaultName?: string; html?: string }): Promise<{ saved: boolean; path?: string }> => {
      if (!mainWindow) return { saved: false };
      const safeName = basename(String(payload?.defaultName || 'birthseed_life_album.pdf'));
      const result = await dialog.showSaveDialog(mainWindow, {
        title: 'Save Printable PDF Life Album',
        defaultPath: join(app.getPath('documents'), safeName),
        filters: [{ name: 'PDF Document', extensions: ['pdf'] }],
      });
      if (result.canceled || !result.filePath) {
        return { saved: false };
      }
      const printWin = new BrowserWindow({
        show: false,
        width: 900,
        height: 1200,
        webPreferences: {
          contextIsolation: true,
          sandbox: true,
          nodeIntegration: false,
          javascript: false,
        },
      });
      try {
        const html = String(payload?.html ?? '<!doctype html><html><body></body></html>');
        await printWin.loadURL(`data:text/html;charset=utf-8,${encodeURIComponent(html)}`);
        const pdfBuf = await printWin.webContents.printToPDF({
          printBackground: true,
          pageSize: 'A4',
          preferCSSPageSize: true,
        });
        writeFileSync(result.filePath, pdfBuf, { mode: 0o600 });
        return { saved: true, path: result.filePath };
      } finally {
        printWin.destroy();
      }
    },
  );

  ipcMain.handle('birthseed:get-native-theme', (): 'dark' | 'light' =>
    nativeTheme.shouldUseDarkColors ? 'dark' : 'light',
  );
}

async function createMainWindow(env: ReadyEnvelope): Promise<void> {
  const expectedOrigin = new URL(env.http_url).origin;

  // Enforce strict loopback-only CSP + block all non-loopback requests (zero outbound telemetry).
  session.defaultSession.webRequest.onBeforeRequest((details, callback) => {
    const allowed =
      details.url.startsWith(expectedOrigin) ||
      details.url.startsWith(env.ws_url) ||
      details.url.startsWith('data:') ||
      details.url.startsWith('blob:');
    callback({ cancel: !allowed });
  });

  const win = new BrowserWindow({
    width: 1440,
    height: 900,
    minWidth: 1024,
    minHeight: 680,
    title: 'Birthseed',
    backgroundColor: nativeTheme.shouldUseDarkColors ? '#0b1120' : '#f8fafc',
    frame: process.platform === 'darwin',
    titleBarStyle: process.platform === 'darwin' ? 'hiddenInset' : 'hidden',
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

  win.webContents.setWindowOpenHandler(({ url }) => {
    if (url.startsWith('https://github.com/dolfbarr/birthseed') || url.startsWith('https://dolfbarr.github.io/birthseed')) {
      void shell.openExternal(url);
    }
    return { action: 'deny' };
  });

  win.webContents.on('will-navigate', (event, targetUrl) => {
    if (!isAllowedLoopbackURL(targetUrl, expectedOrigin)) {
      event.preventDefault();
    }
  });

  win.once('ready-to-show', () => {
    win.show();
  });

  win.on('closed', () => {
    mainWindow = null;
  });

  nativeTheme.on('updated', () => {
    const mode = nativeTheme.shouldUseDarkColors ? 'dark' : 'light';
    mainWindow?.webContents.send('birthseed:native-theme-changed', mode);
  });

  await win.loadURL(env.http_url);
}

async function boot(): Promise<void> {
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
  // Remove default Electron menu on Linux/Windows so F5, Ctrl+R, Space, and / reach the app's global hotkeys cleanly.
  if (process.platform !== 'darwin') {
    Menu.setApplicationMenu(null);
  }
  steamBridge = initOptionalSteamBridge(process.argv);

  saveDir = process.env.BIRTHSEED_DATA_DIR || join(app.getPath('userData'), 'saves');
  mkdirSync(saveDir, { recursive: true });

  const devRoot = app.isPackaged ? undefined : resolve(__dirname, '..', '..', '..');
  const binaryPath = resolveSidecarBinaryPath(process.resourcesPath, devRoot);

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
  });

  registerIPC();
  readyEnv = await sidecar.start();
  await createMainWindow(readyEnv);

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0 && readyEnv) {
      void createMainWindow(readyEnv);
    }
  });
}

let isQuitting = false;
app.on('before-quit', (event) => {
  if (isQuitting) return;
  isQuitting = true;
  event.preventDefault();
  void (async () => {
    try {
      await sidecar?.stop();
    } finally {
      steamBridge?.shutdown();
      app.exit(0);
    }
  })();
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

void boot().catch((err: unknown) => {
  const msg = err instanceof Error ? err.message : String(err);
  process.stderr.write(`Birthseed Desktop fatal startup error: ${msg}\n`);
  dialog.showErrorBox('Birthseed Startup Error', msg);
  void sidecar?.stop().finally(() => app.exit(1));
});
