import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { join, dirname, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');
const repoRoot = resolve(__dirname, '..', '..', '..');

test('shortcuts.ts has zero collisions across all contexts and overlapping context pairs', async () => {
  const {
    SHORTCUT_REGISTRY,
    ELECTRON_MENU_ACCELERATORS,
    detectShortcutCollisions,
  } = await import(pathToFileURL(join(distDir, 'shortcuts.js')).href);

  assert.deepEqual(detectShortcutCollisions(SHORTCUT_REGISTRY), []);
  assert.equal(ELECTRON_MENU_ACCELERATORS.zoom_in, 'CmdOrCtrl+=');
  assert.equal(ELECTRON_MENU_ACCELERATORS.zoom_out, 'CmdOrCtrl+-');
  assert.equal(ELECTRON_MENU_ACCELERATORS.zoom_reset, 'CmdOrCtrl+0');

  // Verify detector flags an injected collision
  const clashes = detectShortcutCollisions([
    ...SHORTCUT_REGISTRY,
    { ...SHORTCUT_REGISTRY[0], id: 'injected_conflict' },
  ]);
  assert.ok(clashes.length > 0, 'detectShortcutCollisions must flag duplicate chord');
});

test('shortcuts.ts maintains 100% parity with design/shortcuts.json and WebUI shortcuts_registry.js', async () => {
  const { SHORTCUT_REGISTRY: electronRegistry } = await import(pathToFileURL(join(distDir, 'shortcuts.js')).href);
  const { SHORTCUT_REGISTRY: webuiRegistry } = await import(
    pathToFileURL(join(repoRoot, 'internal', 'webui', 'assets', 'js', 'shortcuts_registry.js')).href
  );
  const canonical = JSON.parse(
    fs.readFileSync(join(repoRoot, 'design', 'shortcuts.json'), 'utf8'),
  );

  assert.deepEqual(electronRegistry, canonical.shortcuts, 'Electron shortcuts.ts drifted from design/shortcuts.json');
  assert.deepEqual(electronRegistry, webuiRegistry, 'Electron shortcuts.ts drifted from WebUI shortcuts_registry.js');
});

test('matchElectronZoomInput handles physical input.code (RU ЙЦУКЕН parity), key fallback, and platform modifiers', async () => {
  const { matchElectronZoomInput } = await import(pathToFileURL(join(distDir, 'shortcuts.js')).href);

  // Physical code on Linux/Windows (layout-independent even if key is Cyrillic)
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Equal', key: '=', control: true, alt: false }, 'linux'),
    'zoom_in',
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Minus', key: '-', control: true, alt: false }, 'win32'),
    'zoom_out',
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Digit0', key: '0', control: true, alt: false }, 'linux'),
    'zoom_reset',
  );

  // macOS uses meta (Command), ignores bare control
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Equal', meta: true, control: false, alt: false }, 'darwin'),
    'zoom_in',
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Equal', meta: false, control: true, alt: false }, 'darwin'),
    null,
  );

  // Fallback when input.code is absent (e.g., synthetic IPC tests)
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', key: '+', control: true, alt: false }, 'linux'),
    'zoom_in',
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', key: '-', control: true, alt: false }, 'linux'),
    'zoom_out',
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', key: '0', control: true, alt: false }, 'linux'),
    'zoom_reset',
  );

  // Rejects Alt modifier and keyUp
  assert.equal(
    matchElectronZoomInput({ type: 'keyDown', code: 'Equal', control: true, alt: true }, 'linux'),
    null,
  );
  assert.equal(
    matchElectronZoomInput({ type: 'keyUp', code: 'Equal', control: true, alt: false }, 'linux'),
    null,
  );
});
