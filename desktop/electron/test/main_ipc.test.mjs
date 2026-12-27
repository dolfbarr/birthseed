import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire, Module } from 'node:module';
import { existsSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = join(__dirname, '..');
const mainPath = join(rootDir, 'dist', 'main.js');
const steamPath = join(rootDir, 'dist', 'steam.js');
const requireCjs = createRequire(import.meta.url);

function loadMainWithMockElectron(tempDir) {
  const ipcOnHandlers = new Map();
  const ipcHandleHandlers = new Map();
  const errorBoxes = [];
  const openedPaths = [];
  const openedExternal = [];
  let appMenu = null;
  let saveDialogResult = { canceled: false, filePath: join(tempDir, 'export.txt') };
  let pdfDialogResult = { canceled: false, filePath: join(tempDir, 'album.pdf') };
  let isMax = false;
  let winClosed = false;
  let winMinimized = false;
  let winFocused = false;
  let winRestored = false;
  let winShown = false;
  let lastPrintLoadedFile = '';
  let lastPrintSessionPolicy = null;
  let zoomFactor = 1.0;
  let loadedUrls = [];
  let executeJsResult = true;
  const exitCodes = [];
  let quitCalls = 0;
  let releasedLocks = 0;
  const sentMessages = [];
  const poppedMenus = [];
  const createdWindows = [];
  const appListeners = new Map();
  const themeListeners = new Map();

  class MockBrowserWindow {
    static getAllWindows() {
      return createdWindows.filter((w) => !w.destroyed);
    }
    constructor(opts) {
      this.opts = opts;
      this.destroyed = false;
      this.minimized = false;
      this.winEvents = new Map();
      this.wcEvents = new Map();
      this.windowOpenHandler = null;
      createdWindows.push(this);
      this.webContents = {
        send: (ch, ...args) => {
          sentMessages.push({ ch, args });
        },
        on: (ev, fn) => {
          const list = this.wcEvents.get(ev) ?? [];
          list.push(fn);
          this.wcEvents.set(ev, list);
        },
        once: (ev, fn) => {
          const wrapper = (...args) => {
            this.wcEvents.set(
              ev,
              (this.wcEvents.get(ev) ?? []).filter((f) => f !== wrapper),
            );
            fn(...args);
          };
          const list = this.wcEvents.get(ev) ?? [];
          list.push(wrapper);
          this.wcEvents.set(ev, list);
        },
        setWindowOpenHandler: (fn) => {
          this.windowOpenHandler = fn;
        },
        getZoomFactor: () => zoomFactor,
        setZoomFactor: (z) => {
          zoomFactor = z;
        },
        executeJavaScript: async () => executeJsResult,
        printToPDF: async () => Buffer.from('%PDF-1.4\n%%EOF\n'),
      };
    }
    emitWin(ev, ...args) {
      for (const fn of this.winEvents.get(ev) ?? []) fn(...args);
    }
    emitWC(ev, ...args) {
      for (const fn of this.wcEvents.get(ev) ?? []) fn(...args);
    }
    isDestroyed() {
      return this.destroyed;
    }
    destroy() {
      this.destroyed = true;
    }
    isMaximized() {
      return isMax;
    }
    isMinimized() {
      return this.minimized;
    }
    restore() {
      this.minimized = false;
      winRestored = true;
    }
    focus() {
      winFocused = true;
    }
    show() {
      winShown = true;
    }
    getNormalBounds() {
      return { x: 100, y: 80, width: 1400, height: 860 };
    }
    maximize() {
      isMax = true;
      this.emitWin('maximize');
    }
    unmaximize() {
      isMax = false;
      this.emitWin('unmaximize');
    }
    minimize() {
      this.minimized = true;
      winMinimized = true;
    }
    close() {
      winClosed = true;
      this.emitWin('close');
      this.destroyed = true;
      this.emitWin('closed');
    }
    async loadFile(filePath) {
      lastPrintLoadedFile = filePath;
      assert.equal(existsSync(filePath), true, 'PDF temp HTML file must exist when loadFile runs');
      if (process.platform !== 'win32') {
        assert.equal(statSync(filePath).mode & 0o777, 0o600, 'PDF temp HTML must be 0600');
      }
    }
    async loadURL(url) {
      loadedUrls.push(url);
    }
    on(ev, fn) {
      const list = this.winEvents.get(ev) ?? [];
      list.push(fn);
      this.winEvents.set(ev, list);
    }
    once(ev, fn) {
      const wrapper = (...args) => {
        this.winEvents.set(
          ev,
          (this.winEvents.get(ev) ?? []).filter((f) => f !== wrapper),
        );
        fn(...args);
      };
      const list = this.winEvents.get(ev) ?? [];
      list.push(wrapper);
      this.winEvents.set(ev, list);
    }
  }

  const mockSessionFactory = () => {
    const sess = {
      permReqHandler: null,
      permCheckHandler: null,
      beforeRequestHandler: null,
      setPermissionRequestHandler(fn) {
        this.permReqHandler = fn;
      },
      setPermissionCheckHandler(fn) {
        this.permCheckHandler = fn;
      },
      webRequest: {
        onBeforeRequest(fn) {
          sess.beforeRequestHandler = fn;
          lastPrintSessionPolicy = fn;
        },
      },
    };
    return sess;
  };

  const defaultSession = mockSessionFactory();
  const partitionCalls = [];
  let lastSaveDialogOpts = null;
  let saveDialogCalls = 0;
  const mockElectron = {
    app: {
      isPackaged: false,
      getVersion: () => '2.23.2',
      getPath: (name) => join(tempDir, name),
      getLocale: () => 'en-US',
      requestSingleInstanceLock: () => true,
      releaseSingleInstanceLock: () => {
        releasedLocks += 1;
      },
      whenReady: async () => {},
      on: (ev, fn) => {
        const list = appListeners.get(ev) ?? [];
        list.push(fn);
        appListeners.set(ev, list);
      },
      quit: () => {
        quitCalls += 1;
      },
      exit: (code) => {
        exitCodes.push(code);
      },
    },
    BrowserWindow: MockBrowserWindow,
    dialog: {
      showSaveDialog: async (_win, opts) => {
        saveDialogCalls += 1;
        lastSaveDialogOpts = opts;
        if (opts.filters?.[0]?.extensions?.includes('pdf')) {
          return pdfDialogResult;
        }
        return saveDialogResult;
      },
      showErrorBox: (title, content) => {
        errorBoxes.push({ title, content });
      },
    },
    ipcMain: {
      on: (ch, fn) => ipcOnHandlers.set(ch, fn),
      handle: (ch, fn) => ipcHandleHandlers.set(ch, fn),
    },
    Menu: {
      buildFromTemplate: (tpl) => ({
        tpl,
        popup: () => {
          poppedMenus.push(tpl);
        },
      }),
      setApplicationMenu: (m) => {
        appMenu = m;
      },
    },
    nativeTheme: {
      shouldUseDarkColors: true,
      on: (ev, fn) => {
        const list = themeListeners.get(ev) ?? [];
        list.push(fn);
        themeListeners.set(ev, list);
      },
    },
    screen: {
      getAllDisplays: () => [{ workArea: { x: 0, y: 0, width: 1920, height: 1080 } }],
    },
    session: {
      defaultSession,
      fromPartition: (name, opts) => {
        partitionCalls.push({ name, opts });
        return mockSessionFactory();
      },
    },
    shell: {
      openPath: async (p) => {
        openedPaths.push(p);
        return '';
      },
      openExternal: async (u) => {
        openedExternal.push(u);
      },
    },
  };

  const prevNoBoot = process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT;
  process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT = '1';
  const origLoad = Module._load;
  delete requireCjs.cache[requireCjs.resolve(mainPath)];
  Module._load = function patchedLoad(request, parent, isMain) {
    if (request === 'electron') return mockElectron;
    return origLoad.call(this, request, parent, isMain);
  };
  let mod;
  try {
    mod = requireCjs(mainPath);
  } finally {
    Module._load = origLoad;
    if (prevNoBoot !== undefined) process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT = prevNoBoot;
    else delete process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT;
  }

  return {
    mod,
    mockElectron,
    defaultSession,
    ipcOnHandlers,
    ipcHandleHandlers,
    errorBoxes,
    openedPaths,
    openedExternal,
    getAppMenu: () => appMenu,
    setSaveDialogResult: (r) => {
      saveDialogResult = r;
    },
    setPdfDialogResult: (r) => {
      pdfDialogResult = r;
    },
    setExecuteJsResult: (v) => {
      executeJsResult = v;
    },
    getState: () => ({
      isMax,
      winClosed,
      winMinimized,
      winFocused,
      winRestored,
      winShown,
      zoomFactor,
      loadedUrls,
      exitCodes,
      quitCalls,
      releasedLocks,
      sentMessages,
      poppedMenus,
      createdWindows,
      appListeners,
      themeListeners,
      lastPrintLoadedFile,
      lastPrintSessionPolicy,
      partitionCalls,
      saveDialogCalls,
      lastSaveDialogOpts,
    }),
  };
}

test('app icon assets exist and electron-builder.yml wires icons and Linux desktop metadata', () => {
  const requiredAssets = [
    'build/icon.svg',
    'build/icon.png',
    'build/icon.ico',
    'build/icons/16x16.png',
    'build/icons/32x32.png',
    'build/icons/48x48.png',
    'build/icons/64x64.png',
    'build/icons/128x128.png',
    'build/icons/256x256.png',
    'build/icons/512x512.png',
  ];
  for (const rel of requiredAssets) {
    const abs = join(rootDir, rel);
    assert.equal(existsSync(abs), true, `Missing required icon asset: ${rel}`);
    assert.ok(statSync(abs).size > 200, `Icon asset looks empty: ${rel}`);
  }

  const cfg = readFileSync(join(rootDir, 'electron-builder.yml'), 'utf8');
  assert.match(cfg, /build\/icon\.png/);
  assert.match(cfg, /icon:\s*build\/icons/);
  assert.match(cfg, /icon:\s*build\/icon\.ico/);
  assert.match(cfg, /StartupWMClass:\s*Birthseed/);
  assert.match(cfg, /GenericName:/);
  assert.match(cfg, /Keywords:/);
});

test('main.ts helpers: zoom clamping, icon resolution, macOS EN/RU menu, session permission denial & URL filtering', async () => {
  const tmp = mkdtempSync(join(tmpdir(), 'bs-main-unit-'));
  try {
    const env = loadMainWithMockElectron(tmp);
    const {
      clampZoomFactor,
      resolveAppIconPath,
      buildMacMenuTemplate,
      installSessionSecurity,
      ensurePrivateDir,
      renderBoundedHtmlToPdfBuffer,
      registerIPC,
    } = env.mod;

    // 1. Zoom clamping
    assert.equal(clampZoomFactor(0.1), 0.75);
    assert.equal(clampZoomFactor(3.0), 1.5);
    assert.equal(clampZoomFactor(1.10000001), 1.1);
    assert.equal(clampZoomFactor(Number.NaN), 1.0);

    // 2. Icon resolution
    const iconPath = resolveAppIconPath(join(rootDir, 'dist'));
    assert.ok(iconPath && iconPath.endsWith('build/icon.png'));
    assert.equal(resolveAppIconPath(join(tmp, 'missing')), undefined);

    // 3. Private directory permissions (0750)
    const privDir = join(tmp, 'private-dir');
    ensurePrivateDir(privDir);
    if (process.platform !== 'win32') {
      assert.equal(statSync(privDir).mode & 0o777, 0o750);
    }

    // 4. Localized macOS menu templates (EN & RU)
    const calls = [];
    const handlers = {
      openSaveFolder: () => calls.push('saves'),
      zoomIn: () => calls.push('zoomIn'),
      zoomOut: () => calls.push('zoomOut'),
      resetZoom: () => calls.push('resetZoom'),
      openExternal: (u) => calls.push(u),
    };
    const enMenu = buildMacMenuTemplate('en', handlers);
    const ruMenu = buildMacMenuTemplate('ru', handlers);
    assert.equal(enMenu.length, 6);
    assert.equal(ruMenu.length, 6);
    assert.equal(ruMenu[1].label, 'Файл');
    assert.equal(ruMenu[5].label, 'Справка');
    enMenu[1].submenu[0].click();
    enMenu[3].submenu[0].click();
    enMenu[3].submenu[1].click();
    enMenu[3].submenu[2].click();
    enMenu[5].submenu[0].click();
    enMenu[5].submenu[1].click();
    assert.deepEqual(calls.slice(0, 4), ['saves', 'zoomIn', 'zoomOut', 'resetZoom']);
    assert.match(calls[4], /github\.com\/dolfbarr\/birthseed/);
    assert.match(calls[5], /dolfbarr\.github\.io\/birthseed/);

    // 5. Session security denies all Chromium permissions and blocks spoofing URLs
    installSessionSecurity(env.defaultSession, () => ({
      expectedOrigin: 'http://127.0.0.1:4321',
      wsUrl: 'ws://127.0.0.1:4321/ws',
      allowBlob: true,
    }));
    let permGranted = true;
    env.defaultSession.permReqHandler({}, 'media', (granted) => {
      permGranted = granted;
    });
    assert.equal(permGranted, false);
    assert.equal(env.defaultSession.permCheckHandler(), false);

    const checkUrl = (url) => {
      let result = null;
      env.defaultSession.beforeRequestHandler({ url }, (res) => {
        result = res;
      });
      return result;
    };
    assert.deepEqual(checkUrl('http://127.0.0.1:4321/rpc'), { cancel: false });
    assert.deepEqual(checkUrl('ws://127.0.0.1:4321/ws'), { cancel: false });
    assert.deepEqual(checkUrl('http://127.0.0.1:4321@attacker.example/'), { cancel: true });
    assert.deepEqual(checkUrl('http://127.0.0.1:43210/'), { cancel: true });
    assert.deepEqual(checkUrl('https://example.com/'), { cancel: true });
    assert.deepEqual(checkUrl('file:///etc/passwd'), { cancel: true });

    // 6. Bounded PDF rendering writes ephemeral 0600 temp file and cleans it up in finally
    const pdfBuf = await renderBoundedHtmlToPdfBuffer('<!doctype html><html><body>Album</body></html>');
    assert.ok(Buffer.isBuffer(pdfBuf));
    assert.match(pdfBuf.toString('utf8'), /%PDF-1\.4/);
    const st = env.getState();
    assert.ok(st.lastPrintLoadedFile.endsWith('album.html'));
    assert.equal(existsSync(st.lastPrintLoadedFile), false, 'Temp HTML file must be deleted after PDF render');

    // 7. IPC handler registration enforces senderFrame origin check on every single channel
    registerIPC();
    const bootstrapEvt = { senderFrame: { url: 'https://attacker.example/' }, returnValue: null };
    env.ipcOnHandlers.get('birthseed:bootstrap')(bootstrapEvt);
    assert.equal(bootstrapEvt.returnValue.authToken, '');

    for (const [channel, handler] of env.ipcHandleHandlers.entries()) {
      await assert.rejects(
        async () => handler({ senderFrame: { url: 'https://attacker.example/' } }, {}),
        /Untrusted IPC sender/,
        `IPC handler ${channel} must reject untrusted senders`,
      );
    }
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});

test('boot() wires trusted/untrusted IPC handlers, bounded PDF export, ergonomics, and crash hooks', async () => {
  const tmp = mkdtempSync(join(tmpdir(), 'bs-main-boot-'));
  const prevBin = process.env.BIRTHSEED_SIDECAR_BIN;
  const prevDataDir = process.env.BIRTHSEED_DATA_DIR;
  const prevResourcesPath = process.resourcesPath;
  const mockSidecar = join(tmp, 'mock-sidecar.mjs');
  writeFileSync(
    mockSidecar,
    `#!${process.execPath}
console.log(JSON.stringify({
  ready: true,
  mode: 'web',
  addr: '127.0.0.1:45123',
  http_url: 'http://127.0.0.1:45123/',
  ws_url: 'ws://127.0.0.1:45123/ws',
  sim_version: '2.23.2',
  wire_version: 1,
}));
process.on('SIGTERM', () => process.exit(0));
setInterval(() => {}, 1000);
`,
    { mode: 0o755 },
  );

  process.env.BIRTHSEED_SIDECAR_BIN = mockSidecar;
  process.env.BIRTHSEED_DATA_DIR = join(tmp, 'saves');
  process.resourcesPath = join(tmp, 'resources');

  let env;
  try {
    env = loadMainWithMockElectron(tmp);
    await env.mod.boot();

    const st = env.getState();
    assert.equal(st.createdWindows.length, 1);
    const win = st.createdWindows[0];
    assert.deepEqual(st.loadedUrls, ['http://127.0.0.1:45123/']);

    // ready-to-show shows window
    win.emitWin('ready-to-show');
    assert.equal(env.getState().winShown, true);

    const trustedEvt = { senderFrame: { url: 'http://127.0.0.1:45123/index.html' } };
    const spoofedEvt = { senderFrame: { url: 'http://127.0.0.1:45123@attacker.example/' } };
    const portPrefixEvt = { senderFrame: { url: 'http://127.0.0.1:451230/' } };

    // Bootstrap IPC: trusted receives real 64-char token, spoofed/port-prefix receives empty token
    const bootOk = { ...trustedEvt, returnValue: null };
    env.ipcOnHandlers.get('birthseed:bootstrap')(bootOk);
    assert.equal(bootOk.returnValue.authToken.length, 64);
    assert.equal(bootOk.returnValue.lang, 'en');

    const bootSpoof = { ...spoofedEvt, returnValue: null };
    env.ipcOnHandlers.get('birthseed:bootstrap')(bootSpoof);
    assert.equal(bootSpoof.returnValue.authToken, '');

    // Reject spoofed & port-prefix senders on every invoke handler even after activeOrigin is live
    for (const [channel, handler] of env.ipcHandleHandlers.entries()) {
      await assert.rejects(async () => handler(spoofedEvt, {}), /Untrusted IPC sender/, channel);
      await assert.rejects(async () => handler(portPrefixEvt, {}), /Untrusted IPC sender/, channel);
    }

    // Window controls + maximize state emission
    assert.equal(await env.ipcHandleHandlers.get('birthseed:win-is-maximized')(trustedEvt), false);
    await env.ipcHandleHandlers.get('birthseed:win-toggle-max')(trustedEvt);
    assert.equal(await env.ipcHandleHandlers.get('birthseed:win-is-maximized')(trustedEvt), true);
    await env.ipcHandleHandlers.get('birthseed:win-toggle-max')(trustedEvt);
    assert.equal(await env.ipcHandleHandlers.get('birthseed:win-is-maximized')(trustedEvt), false);
    await env.ipcHandleHandlers.get('birthseed:win-minimize')(trustedEvt);
    assert.equal(env.getState().winMinimized, true);

    // second-instance restores & focuses minimized window
    for (const fn of st.appListeners.get('second-instance') ?? []) fn();
    assert.equal(env.getState().winRestored, true);
    assert.equal(env.getState().winFocused, true);

    // Open save folder
    const dir = await env.ipcHandleHandlers.get('birthseed:open-save-folder')(trustedEvt);
    assert.equal(dir, join(tmp, 'saves'));
    assert.equal(env.openedPaths.includes(join(tmp, 'saves')), true);

    // Save text file (0600 permissions + canceled path)
    const savedTxt = await env.ipcHandleHandlers.get('birthseed:save-text-file')(trustedEvt, {
      defaultName: 'chronicle.md',
      content: '# Chronicle',
    });
    assert.equal(savedTxt.saved, true);
    assert.equal(readFileSync(savedTxt.path, 'utf8'), '# Chronicle');
    if (process.platform !== 'win32') {
      assert.equal(statSync(savedTxt.path).mode & 0o777, 0o600);
    }
    env.setSaveDialogResult({ canceled: true });
    assert.deepEqual(
      await env.ipcHandleHandlers.get('birthseed:save-text-file')(trustedEvt, { defaultName: 'a.txt', content: 'x' }),
      { saved: false },
    );

    // Export PDF: empty HTML rejected BEFORE Save dialog (QA-58)
    const dialogsBeforeEmpty = env.getState().saveDialogCalls;
    const emptyPdf = await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, {
      defaultName: 'empty.pdf',
      html: '   ',
    });
    assert.deepEqual(emptyPdf, { saved: false, error: 'empty_html' });
    assert.equal(env.getState().saveDialogCalls, dialogsBeforeEmpty, 'empty HTML must not open Save dialog');

    // Export PDF: valid <=8 MiB writes 0600 PDF, clamps >255-byte Cyrillic defaultName, reuses single print partition
    const savedPdf = await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, {
      defaultName: `${'Альбом'.repeat(40)}.pdf`,
      html: '<!doctype html><html><body>Hi</body></html>',
    });
    assert.equal(savedPdf.saved, true);
    if (process.platform !== 'win32') {
      assert.equal(statSync(savedPdf.path).mode & 0o777, 0o600);
    }
    const pdfDefaultBase = env.getState().lastSaveDialogOpts.defaultPath.split(/[\\/]/).pop();
    assert.ok(Buffer.byteLength(pdfDefaultBase, 'utf8') <= 255, 'PDF default filename must be <= 255 UTF-8 bytes');
    assert.ok(pdfDefaultBase.endsWith('.pdf'));

    // Second PDF export reuses the exact same PDF print partition (no partition leak)
    const savedPdf2 = await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, {
      defaultName: 'life2.pdf',
      html: '<!doctype html><html><body>Hi 2</body></html>',
    });
    assert.equal(savedPdf2.saved, true);
    assert.equal(env.getState().partitionCalls.length, 1, 'PDF print session partition must be reused across exports');
    assert.equal(env.getState().partitionCalls[0].name, 'birthseed-pdf-print');

    // Write failure inside exportPDF is caught cleanly and returns { saved: false, error: 'export_failed' }
    env.setPdfDialogResult({ canceled: false, filePath: join(tmp, 'nonexistent-dir', 'fail.pdf') });
    const failedPdf = await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, {
      defaultName: 'fail.pdf',
      html: '<p>fail</p>',
    });
    assert.deepEqual(failedPdf, { saved: false, error: 'export_failed' });

    env.setPdfDialogResult({ canceled: true });
    assert.deepEqual(
      await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, { defaultName: 'life.pdf', html: '<p>x</p>' }),
      { saved: false },
    );

    const hugeHtml = 'a'.repeat(8 * 1024 * 1024 + 16);
    const tooLarge = await env.ipcHandleHandlers.get('birthseed:export-pdf')(trustedEvt, {
      defaultName: 'huge.pdf',
      html: hugeHtml,
    });
    assert.deepEqual(tooLarge, { saved: false, error: 'payload_too_large' });
    assert.ok(env.errorBoxes.some((b) => /PDF Export Limit Exceeded/i.test(b.title)));

    // Native theme getter & listener
    assert.equal(await env.ipcHandleHandlers.get('birthseed:get-native-theme')(trustedEvt), 'dark');
    for (const fn of st.themeListeners.get('updated') ?? []) fn();
    assert.ok(st.sentMessages.some((m) => m.ch === 'birthseed:native-theme-changed' && m.args[0] === 'dark'));

    // Language switch IPC persists shell-prefs.json
    assert.equal(await env.ipcHandleHandlers.get('birthseed:set-lang')(trustedEvt, 'ru'), 'ru');
    assert.equal(await env.ipcHandleHandlers.get('birthseed:set-lang')(trustedEvt, 'en'), 'en');

    // Window open handler & will-navigate enforcement
    assert.deepEqual(win.windowOpenHandler({ url: 'https://github.com/dolfbarr/birthseed' }), { action: 'deny' });
    assert.deepEqual(win.windowOpenHandler({ url: 'https://evil.example/' }), { action: 'deny' });
    assert.deepEqual(env.openedExternal, ['https://github.com/dolfbarr/birthseed']);

    let navPrevented = false;
    win.emitWC('will-navigate', { preventDefault: () => { navPrevented = true; } }, 'http://127.0.0.1:451230/evil');
    assert.equal(navPrevented, true);
    let navAllowedPrevented = false;
    win.emitWC('will-navigate', { preventDefault: () => { navAllowedPrevented = true; } }, 'http://127.0.0.1:45123/ok');
    assert.equal(navAllowedPrevented, false);

    // Zoom hotkeys & context menus
    const modKey = process.platform === 'darwin' ? { meta: true, control: false } : { meta: false, control: true };
    win.emitWC('before-input-event', { preventDefault: () => {} }, { type: 'keyDown', key: '=', alt: false, ...modKey });
    assert.equal(env.getState().zoomFactor, 1.1);
    win.emitWC('before-input-event', { preventDefault: () => {} }, { type: 'keyDown', key: '-', alt: false, ...modKey });
    assert.equal(env.getState().zoomFactor, 1.0);
    win.emitWC('before-input-event', { preventDefault: () => {} }, { type: 'keyDown', key: '=', alt: false, ...modKey });
    win.emitWC('before-input-event', { preventDefault: () => {} }, { type: 'keyDown', key: '0', alt: false, ...modKey });
    assert.equal(env.getState().zoomFactor, 1.0);

    win.emitWC('context-menu', {}, { isEditable: true, editFlags: { canCut: true, canCopy: true, canPaste: true, canSelectAll: true } });
    win.emitWC('context-menu', {}, { isEditable: false, selectionText: 'hello', editFlags: {} });
    assert.equal(st.poppedMenus.length, 2);

    // Renderer error & crash hooks: auto-reload capped at MAX_RENDERER_CRASH_RELOADS (3), 4th crash shows dialog (QA-58)
    win.emitWC('did-fail-load', {}, -105, 'ERR_NAME_NOT_RESOLVED', 'http://127.0.0.1:45123/', true);
    assert.ok(env.errorBoxes.some((b) => /Interface Load Error/i.test(b.title)));
    const crashesBefore = env.errorBoxes.filter((b) => /Display Process Interrupted/i.test(b.title)).length;
    win.emitWC('render-process-gone', {}, { reason: 'crashed', exitCode: 1 });
    win.emitWC('render-process-gone', {}, { reason: 'crashed', exitCode: 1 });
    win.emitWC('render-process-gone', {}, { reason: 'crashed', exitCode: 1 });
    assert.equal(env.getState().loadedUrls.length, 4, 'initial load + 3 capped reloads');
    assert.equal(
      env.errorBoxes.filter((b) => /Display Process Interrupted/i.test(b.title)).length,
      crashesBefore,
      'first 3 crashes auto-reload without dialog',
    );
    // 4th crash must stop reloading and display fatal renderer error box instead of infinite loop
    win.emitWC('render-process-gone', {}, { reason: 'oom', exitCode: 1 });
    assert.equal(env.getState().loadedUrls.length, 4, '4th crash must not trigger infinite reload loop');
    assert.equal(
      env.errorBoxes.filter((b) => /Display Process Interrupted/i.test(b.title)).length,
      crashesBefore + 1,
      '4th crash must surface error dialog',
    );

    // Close window persists window-state.json & activate recreates window
    await env.ipcHandleHandlers.get('birthseed:win-close')(trustedEvt);
    assert.equal(env.getState().winClosed, true);
    assert.equal(existsSync(join(tmp, 'userData', 'window-state.json')), true);
  } finally {
    await env?.mod?.stopRuntime?.();
    process.resourcesPath = prevResourcesPath;
    if (prevBin !== undefined) process.env.BIRTHSEED_SIDECAR_BIN = prevBin;
    else delete process.env.BIRTHSEED_SIDECAR_BIN;
    if (prevDataDir !== undefined) process.env.BIRTHSEED_DATA_DIR = prevDataDir;
    else delete process.env.BIRTHSEED_DATA_DIR;
    rmSync(tmp, { recursive: true, force: true });
  }
});

test('steam.ts activates when optional steamworks.js module is available', () => {
  const activated = [];
  const origLoad = Module._load;
  const prevSteam = process.env.BIRTHSEED_STEAM;
  const prevAppId = process.env.STEAM_APP_ID;
  process.env.BIRTHSEED_STEAM = '1';
  process.env.STEAM_APP_ID = '480';
  delete requireCjs.cache[requireCjs.resolve(steamPath)];

  Module._load = function patchedLoad(request, parent, isMain) {
    if (request === 'steamworks.js') {
      return {
        init(appId) {
          assert.equal(appId, 480);
          return {
            achievement: {
              activate(id) {
                activated.push(id);
                if (id === 'THROW') throw new Error('boom');
                return true;
              },
            },
          };
        },
      };
    }
    return origLoad.call(this, request, parent, isMain);
  };

  try {
    const { initOptionalSteamBridge } = requireCjs(steamPath);
    const bridge = initOptionalSteamBridge(['electron', 'main.js']);
    assert.equal(bridge.enabled, true);
    assert.equal(bridge.unlockAchievement('ACH_FIRST_JOB'), true);
    assert.equal(bridge.unlockAchievement('THROW'), false);
    bridge.shutdown();
    assert.deepEqual(activated, ['ACH_FIRST_JOB', 'THROW']);
  } finally {
    Module._load = origLoad;
    if (prevSteam !== undefined) process.env.BIRTHSEED_STEAM = prevSteam;
    else delete process.env.BIRTHSEED_STEAM;
    if (prevAppId !== undefined) process.env.STEAM_APP_ID = prevAppId;
    else delete process.env.STEAM_APP_ID;
  }
});

test('handleFatalBootError always exits non-zero and releases single-instance lock even when sidecar is null', async () => {
  const tmp = mkdtempSync(join(tmpdir(), 'birthseed-fatal-boot-'));
  const prevSmoke = process.env.BIRTHSEED_SMOKE_EXIT_ON_READY;
  delete process.env.BIRTHSEED_SMOKE_EXIT_ON_READY;
  let env;
  try {
    env = loadMainWithMockElectron(tmp);
    await env.mod.handleFatalBootError(new Error('Birthseed sidecar binary not found'));
    assert.deepEqual(env.getState().exitCodes, [1], 'must call app.exit(1) even when sidecar was never created');
    assert.equal(env.getState().releasedLocks, 1, 'must release single-instance lock so retries are not blocked');
    assert.equal(env.errorBoxes.length, 1, 'interactive mode shows fatal startup dialog');

    process.env.BIRTHSEED_SMOKE_EXIT_ON_READY = '1';
    await env.mod.handleFatalBootError('plain string failure');
    assert.deepEqual(env.getState().exitCodes, [1, 1], 'smoke mode also exits with code 1');
    assert.equal(env.errorBoxes.length, 1, 'smoke mode must not block on modal dialog.showErrorBox');
  } finally {
    if (prevSmoke !== undefined) process.env.BIRTHSEED_SMOKE_EXIT_ON_READY = prevSmoke;
    else delete process.env.BIRTHSEED_SMOKE_EXIT_ON_READY;
    rmSync(tmp, { recursive: true, force: true });
  }
});

test('boot smoke exit mode verifies #hud-identity, prints smoke JSON, and quits cleanly without showing window', async () => {
  const tmp = mkdtempSync(join(tmpdir(), 'birthseed-smoke-boot-'));
  const fakeScript = join(tmp, process.platform === 'win32' ? 'fake.cmd' : 'fake.sh');
  if (process.platform === 'win32') {
    writeFileSync(
      fakeScript,
      '@echo off\r\necho {"ready":true,"mode":"web","addr":"127.0.0.1:45124","http_url":"http://127.0.0.1:45124/","ws_url":"ws://127.0.0.1:45124/ws","sim_version":"3.2.0","wire_version":1}\r\nping -n 30 127.0.0.1 >NUL\r\n',
      'utf8',
    );
  } else {
    writeFileSync(
      fakeScript,
      '#!/usr/bin/env sh\nprintf \'{"ready":true,"mode":"web","addr":"127.0.0.1:45124","http_url":"http://127.0.0.1:45124/","ws_url":"ws://127.0.0.1:45124/ws","sim_version":"3.2.0","wire_version":1}\\n\'\nexec sleep 30\n',
      { mode: 0o755 },
    );
  }

  const prevBin = process.env.BIRTHSEED_SIDECAR_BIN;
  const prevDataDir = process.env.BIRTHSEED_DATA_DIR;
  const prevSmoke = process.env.BIRTHSEED_SMOKE_EXIT_ON_READY;
  const prevSmokeFile = process.env.BIRTHSEED_SMOKE_RESULT_FILE;
  const smokeResultPath = join(tmp, 'smoke-result.json');
  let env;
  try {
    process.env.BIRTHSEED_SIDECAR_BIN = fakeScript;
    process.env.BIRTHSEED_DATA_DIR = join(tmp, 'saves');
    process.env.BIRTHSEED_SMOKE_EXIT_ON_READY = '1';
    process.env.BIRTHSEED_SMOKE_RESULT_FILE = smokeResultPath;

    env = loadMainWithMockElectron(tmp);
    await env.mod.boot();
    assert.equal(env.getState().quitCalls, 1, 'smoke mode must quit cleanly once renderer loads');
    const win = env.getState().createdWindows[0];
    win.emitWin('ready-to-show');
    assert.equal(env.getState().winShown, false, 'smoke mode must not flash window on screen');
    const fileParsed = JSON.parse(readFileSync(smokeResultPath, 'utf8'));
    assert.equal(fileParsed.smoke_ok, true);
    assert.equal(fileParsed.sim_version, '3.2.0');

    // Verify smoke-mode renderer failure paths call exit(1) instead of blocking on dialogs
    win.emitWC('did-fail-load', {}, -105, 'ERR_FAILED', 'http://127.0.0.1:45124/', true);
    win.emitWC('render-process-gone', {}, { reason: 'crashed', exitCode: 1 });
    await new Promise((r) => setTimeout(r, 20));
    assert.ok(env.getState().exitCodes.includes(1), 'smoke mode renderer errors must exit(1)');
    assert.equal(env.errorBoxes.length, 0, 'smoke mode renderer errors must not pop blocking dialogs');
    await env.mod.stopRuntime();

    // Missing #hud-identity must reject boot()
    const envFail = loadMainWithMockElectron(tmp);
    envFail.setExecuteJsResult(false);
    await assert.rejects(() => envFail.mod.boot(), /without #hud-identity shell/);
    await envFail.mod.stopRuntime();
  } finally {
    await env?.mod?.stopRuntime?.();
    if (prevBin !== undefined) process.env.BIRTHSEED_SIDECAR_BIN = prevBin;
    else delete process.env.BIRTHSEED_SIDECAR_BIN;
    if (prevDataDir !== undefined) process.env.BIRTHSEED_DATA_DIR = prevDataDir;
    else delete process.env.BIRTHSEED_DATA_DIR;
    if (prevSmoke !== undefined) process.env.BIRTHSEED_SMOKE_EXIT_ON_READY = prevSmoke;
    else delete process.env.BIRTHSEED_SMOKE_EXIT_ON_READY;
    if (prevSmokeFile !== undefined) process.env.BIRTHSEED_SMOKE_RESULT_FILE = prevSmokeFile;
    else delete process.env.BIRTHSEED_SMOKE_RESULT_FILE;
    rmSync(tmp, { recursive: true, force: true });
  }
});

test('resolveInitialSidecarLang forwards OS ru locale only on first boot without saved prefs, and boot_prepaint.js preserves server theme', async () => {
  const { runInNewContext } = await import('node:vm');
  const tmp = mkdtempSync(join(tmpdir(), 'birthseed-locale-prepaint-'));
  try {
    const env = loadMainWithMockElectron(tmp);
    const { resolveInitialSidecarLang } = env.mod;
    const shellPrefs = join(tmp, 'shell-prefs.json');
    const savesDir = join(tmp, 'saves');

    // First boot on Russian OS -> forwards 'ru'
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'ru-RU'), 'ru');
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'ru'), 'ru');
    // First boot on English/other OS -> undefined (sidecar default)
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'en-US'), undefined);
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'de-DE'), undefined);

    // Once shell-prefs.json exists -> does not force --lang
    writeFileSync(shellPrefs, JSON.stringify({ lang: 'en' }), 'utf8');
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'ru-RU'), undefined);
    rmSync(shellPrefs);

    // Once saves/prefs.json exists -> does not force --lang
    const { mkdirSync } = await import('node:fs');
    mkdirSync(savesDir, { recursive: true });
    writeFileSync(join(savesDir, 'prefs.json'), JSON.stringify({ lang: 'en' }), 'utf8');
    assert.equal(resolveInitialSidecarLang(shellPrefs, savesDir, 'ru-RU'), undefined);

    // Verify boot_prepaint.js preserves server-injected data-theme when localStorage is empty (QA-58)
    const prepaintSrc = readFileSync(
      join(rootDir, '..', '..', 'internal', 'webui', 'assets', 'js', 'boot_prepaint.js'),
      'utf8',
    );
    const attrs = { 'data-theme': 'warm-sepia' };
    const ctx = {
      URLSearchParams,
      location: { search: '' },
      localStorage: { getItem: () => null },
      window: {
        birthseedDesktop: {},
        matchMedia: () => ({ matches: true }),
      },
      document: {
        documentElement: {
          getAttribute: (k) => attrs[k] ?? null,
          setAttribute: (k, v) => {
            attrs[k] = v;
          },
        },
      },
    };
    runInNewContext(prepaintSrc, ctx);
    assert.equal(attrs['data-theme'], 'warm-sepia', 'must preserve server-injected data-theme when localStorage is empty');
    assert.equal(attrs['data-boot-menu'], '1');
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});
