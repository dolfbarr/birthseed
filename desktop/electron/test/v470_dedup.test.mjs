import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire, Module } from 'node:module';
import { chmodSync, mkdtempSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const mainPath = join(__dirname, '..', 'dist', 'main.js');
const requireCjs = createRequire(import.meta.url);

function loadMainExport() {
  const prevNoBoot = process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT;
  process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT = '1';
  const origLoad = Module._load;
  const mockElectron = {
    app: { on() {}, getPath: () => tmpdir(), isPackaged: false, exit() {}, quit() {} },
    BrowserWindow: class {},
    dialog: { showErrorBox() {} },
    ipcMain: { handle() {}, on() {} },
    Menu: { buildFromTemplate: () => ({}), setApplicationMenu() {} },
    nativeTheme: { shouldUseDarkColors: true, on() {} },
    screen: { getAllDisplays: () => [], getPrimaryDisplay: () => ({ workArea: { x: 0, y: 0, width: 1280, height: 800 } }) },
    session: { defaultSession: {}, fromPartition: () => ({}) },
    shell: { openExternal: async () => {}, openPath: async () => '' },
  };
  delete requireCjs.cache[mainPath];
  Module._load = function patchedLoad(request, parent, isMain) {
    if (request === 'electron') return mockElectron;
    return origLoad.call(this, request, parent, isMain);
  };
  try {
    return requireCjs(mainPath);
  } finally {
    Module._load = origLoad;
    if (prevNoBoot === undefined) delete process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT;
    else process.env.BIRTHSEED_ELECTRON_NO_AUTOBOOT = prevNoBoot;
  }
}

test('v470 writeRestrictedFile writes UTF-8 text, plain strings, and binary Uint8Array with 0600 mode', () => {
  const { writeRestrictedFile } = loadMainExport();
  assert.equal(typeof writeRestrictedFile, 'function');
  const dir = mkdtempSync(join(tmpdir(), 'bs-v470-restricted-'));
  try {
    const txtPath = join(dir, 'export.txt');
    writeRestrictedFile(txtPath, 'Привет, Birthseed!\n', 'utf8');
    assert.equal(readFileSync(txtPath, 'utf8'), 'Привет, Birthseed!\n');
    if (process.platform !== 'win32') {
      assert.equal(statSync(txtPath).mode & 0o777, 0o600);
    }

    const binPath = join(dir, 'album.pdf');
    const pdfBytes = Buffer.from('%PDF-1.4\n1 0 obj\n<<>>\nendobj\n');
    writeRestrictedFile(binPath, pdfBytes);
    assert.deepEqual(readFileSync(binPath), pdfBytes);
    if (process.platform !== 'win32') {
      assert.equal(statSync(binPath).mode & 0o777, 0o600);
    }

    // Overwriting an existing looser-mode file must tighten permissions back to 0600
    const loosePath = join(dir, 'loose.json');
    writeFileSync(loosePath, '{"old":1}', { mode: 0o644 });
    if (process.platform !== 'win32') {
      chmodSync(loosePath, 0o644);
      assert.equal(statSync(loosePath).mode & 0o777, 0o644);
    }
    writeRestrictedFile(loosePath, '{"new":2}');
    assert.equal(readFileSync(loosePath, 'utf8'), '{"new":2}');
    if (process.platform !== 'win32') {
      assert.equal(statSync(loosePath).mode & 0o777, 0o600);
    }
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
