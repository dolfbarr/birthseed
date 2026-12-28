import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { mkdtempSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

test('clampBoundsToDisplays keeps valid bounds, clamps partial edges, and recovers off-screen disconnected monitors', async () => {
  const {
    clampBoundsToDisplays,
    DEFAULT_WINDOW_WIDTH,
    DEFAULT_WINDOW_HEIGHT,
    MIN_WINDOW_WIDTH,
    MIN_WINDOW_HEIGHT,
  } = await import(pathToFileURL(join(distDir, 'window_bounds.js')).href);

  const primary = { x: 0, y: 0, width: 1920, height: 1040 };
  const secondaryRight = { x: 1920, y: 0, width: 2560, height: 1400 };
  const secondaryLeft = { x: -1920, y: 0, width: 1920, height: 1080 };

  // 1. Valid bounds on primary monitor stay intact
  assert.deepEqual(
    clampBoundsToDisplays({ x: 120, y: 80, width: 1400, height: 860, isMaximized: false }, [primary]),
    { x: 120, y: 80, width: 1400, height: 860, isMaximized: false },
  );

  // 2. Valid bounds on secondary monitor stay on secondary monitor
  assert.deepEqual(
    clampBoundsToDisplays(
      { x: 2100, y: 100, width: 1600, height: 900, isMaximized: true },
      [primary, secondaryRight],
    ),
    { x: 2100, y: 100, width: 1600, height: 900, isMaximized: true },
  );

  // 3. Negative-coordinate left monitor stays valid
  assert.deepEqual(
    clampBoundsToDisplays(
      { x: -1700, y: 60, width: 1440, height: 900, isMaximized: false },
      [primary, secondaryLeft],
    ),
    { x: -1700, y: 60, width: 1440, height: 900, isMaximized: false },
  );

  // 4. Disconnected monitor (completely off-screen x=2600) snaps & centers onto primary display
  const snapped = clampBoundsToDisplays(
    { x: 2600, y: 120, width: 1440, height: 900, isMaximized: false },
    [primary],
  );
  assert.equal(snapped.x, Math.floor((1920 - 1440) / 2));
  assert.equal(snapped.y, Math.floor((1040 - 900) / 2));
  assert.equal(snapped.width, 1440);
  assert.equal(snapped.height, 900);

  // 5. Partially protruding right/bottom edge clamps cleanly inside workArea
  const clampedEdge = clampBoundsToDisplays(
    { x: 1200, y: 600, width: 1200, height: 800, isMaximized: false },
    [primary],
  );
  assert.equal(clampedEdge.x, 1920 - 1200);
  assert.equal(clampedEdge.y, 1040 - 800);

  // 6. Oversized window on smaller display (1366x720) caps to workArea size
  const smallDisplay = { x: 0, y: 0, width: 1366, height: 720 };
  const fitted = clampBoundsToDisplays(
    { x: 0, y: 0, width: 2000, height: 1200, isMaximized: false },
    [smallDisplay],
  );
  assert.equal(fitted.width, 1366);
  assert.equal(fitted.height, 720);

  // 7. Tiny/NaN dimensions enforce minWidth/minHeight and empty displays omit x/y safely
  const emptyDisplays = clampBoundsToDisplays({ width: 200, height: 100, isMaximized: false }, []);
  assert.deepEqual(emptyDisplays, {
    width: MIN_WINDOW_WIDTH,
    height: MIN_WINDOW_HEIGHT,
    isMaximized: false,
  });

  const defaults = clampBoundsToDisplays(null, []);
  assert.deepEqual(defaults, {
    width: DEFAULT_WINDOW_WIDTH,
    height: DEFAULT_WINDOW_HEIGHT,
    isMaximized: false,
  });
});

test('loadWindowBounds & saveWindowBounds persist JSON with 0600/0750 permissions and recover from corrupt JSON', async () => {
  const { loadWindowBounds, saveWindowBounds, DEFAULT_WINDOW_WIDTH, DEFAULT_WINDOW_HEIGHT } = await import(
    pathToFileURL(join(distDir, 'window_bounds.js')).href
  );
  const tmp = mkdtempSync(join(tmpdir(), 'bs-bounds-test-'));
  const displays = [{ x: 0, y: 0, width: 1920, height: 1080 }];
  try {
    const dirPath = join(tmp, 'state');
    const filePath = join(dirPath, 'window-state.json');

    // Missing file returns centered defaults
    const initial = loadWindowBounds(filePath, displays);
    assert.equal(initial.width, DEFAULT_WINDOW_WIDTH);
    assert.equal(initial.height, DEFAULT_WINDOW_HEIGHT);
    assert.equal(initial.isMaximized, false);

    // Save & reload round-trip
    assert.equal(
      saveWindowBounds(filePath, { x: 150, y: 90, width: 1320, height: 820, isMaximized: true }),
      true,
    );
    if (process.platform !== 'win32') {
      assert.equal(statSync(filePath).mode & 0o777, 0o600);
      assert.equal(statSync(dirPath).mode & 0o777, 0o750);
    }

    const loaded = loadWindowBounds(filePath, displays);
    assert.deepEqual(loaded, { x: 150, y: 90, width: 1320, height: 820, isMaximized: true });

    // Corrupt JSON falls back cleanly
    writeFileSync(filePath, '{broken json', 'utf8');
    const recovered = loadWindowBounds(filePath, displays);
    assert.equal(recovered.width, DEFAULT_WINDOW_WIDTH);
    assert.equal(recovered.height, DEFAULT_WINDOW_HEIGHT);
    assert.equal(recovered.isMaximized, false);

    // Primitive JSON falls back cleanly
    writeFileSync(filePath, 'null', 'utf8');
    const recoveredNull = loadWindowBounds(filePath, displays);
    assert.equal(recoveredNull.width, DEFAULT_WINDOW_WIDTH);
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});
