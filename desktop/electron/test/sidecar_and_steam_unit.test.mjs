import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

test('sidecar.js helpers: parseWorkshopDirsEnv, resolveSidecarBinaryPath, parseReadyEnvelopeLine & SidecarSupervisor edge cases', async () => {
  const {
    parseWorkshopDirsEnv,
    resolveSidecarBinaryPath,
    parseReadyEnvelopeLine,
    SidecarSupervisor,
  } = await import(pathToFileURL(join(distDir, 'sidecar.js')).href);

  // 1. parseWorkshopDirsEnv deduplication and empty handling
  const sep = process.platform === 'win32' ? ';' : ':';
  assert.deepEqual(parseWorkshopDirsEnv(''), []);
  assert.deepEqual(parseWorkshopDirsEnv(undefined), []);
  assert.deepEqual(parseWorkshopDirsEnv(`/a${sep}/b,/a${sep} /c `), ['/a', '/b', '/c']);

  // 2. resolveSidecarBinaryPath finds env override, resourcesPath, devRoot, and throws cleanly when missing
  const tmp = mkdtempSync(join(tmpdir(), 'bs-sidecar-unit-'));
  const prevEnv = process.env.BIRTHSEED_SIDECAR_BIN;
  try {
    const fakeBin = join(tmp, process.platform === 'win32' ? 'birthseed.exe' : 'birthseed');
    writeFileSync(fakeBin, '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    process.env.BIRTHSEED_SIDECAR_BIN = fakeBin;
    assert.equal(resolveSidecarBinaryPath('/nonexistent'), fakeBin);

    delete process.env.BIRTHSEED_SIDECAR_BIN;
    assert.equal(resolveSidecarBinaryPath(tmp), fakeBin);
    assert.equal(resolveSidecarBinaryPath('/nonexistent', tmp), fakeBin);
    assert.throws(() => resolveSidecarBinaryPath('/nonexistent-dir-xyz'), /sidecar binary not found/i);
  } finally {
    if (prevEnv !== undefined) process.env.BIRTHSEED_SIDECAR_BIN = prevEnv;
    else delete process.env.BIRTHSEED_SIDECAR_BIN;
    rmSync(tmp, { recursive: true, force: true });
  }

  // 3. parseReadyEnvelopeLine valid, defaults, non-JSON, malformed, incomplete
  assert.equal(parseReadyEnvelopeLine('not json'), null);
  assert.equal(parseReadyEnvelopeLine('{bad json}'), null);
  assert.equal(parseReadyEnvelopeLine('{"ready":false}'), null);
  const env1 = parseReadyEnvelopeLine('{"ready":true,"addr":"127.0.0.1:1","http_url":"http://127.0.0.1:1/","ws_url":"ws://127.0.0.1:1/ws"}');
  assert.equal(env1.mode, 'web');
  assert.equal(env1.wire_version, 1);
  assert.equal(env1.sim_version, '');

  // 4. SidecarSupervisor buildLaunchArgs, getters, start failure on non-existent binary & exit-before-ready, idempotent stop
  const prevWork = process.env.BIRTHSEED_WORKSHOP_DIRS;
  process.env.BIRTHSEED_WORKSHOP_DIRS = `/mod2${sep}/mod1`;
  const tmpTimeout = mkdtempSync(join(tmpdir(), 'bs-sidecar-timeout-'));
  try {
    const sup = new SidecarSupervisor({
      binaryPath: join(tmpTimeout, 'nonexistent-sidecar-bin'),
      dataDir: tmpTimeout,
      lang: 'ru',
      workshopDirs: ['/mod1'],
      extraArgs: ['--no-config'],
      startupTimeoutMs: 2000,
    });
    assert.equal(sup.getAuthToken().length, 64);
    assert.equal(sup.getReadyInfo(), null);
    assert.equal(sup.getPid(), undefined);
    const args = sup.buildLaunchArgs();
    assert.ok(args.includes('--lang') && args.includes('ru'));
    assert.ok(args.includes('--no-config'));
    assert.equal(args.filter((a) => a === '--pack-dir').length, 2);
    await sup.stop(); // idempotent when not started
    await assert.rejects(() => sup.start(), /exited before ready|ENOENT/i);

    // Timeout path with cross-platform sleeping script
    const sleepScript = join(tmpTimeout, 'sleep.mjs');
    writeFileSync(sleepScript, `#!${process.execPath}\nsetTimeout(() => {}, 5000);\n`, { mode: 0o755 });
    const supTimeout = new SidecarSupervisor({
      binaryPath: sleepScript,
      dataDir: tmpTimeout,
      startupTimeoutMs: 120,
      shutdownTimeoutMs: 200,
    });
    await assert.rejects(() => supTimeout.start(), /timed out|exited before ready/i);
  } finally {
    if (prevWork !== undefined) process.env.BIRTHSEED_WORKSHOP_DIRS = prevWork;
    else delete process.env.BIRTHSEED_WORKSHOP_DIRS;
    rmSync(tmpTimeout, { recursive: true, force: true });
  }
});

test('steam.js initOptionalSteamBridge returns NoopSteamBridge by default and falls back gracefully with --steam', async () => {
  const { initOptionalSteamBridge } = await import(pathToFileURL(join(distDir, 'steam.js')).href);
  const prev = process.env.BIRTHSEED_STEAM;
  delete process.env.BIRTHSEED_STEAM;
  try {
    const noop = initOptionalSteamBridge(['electron', 'main.js']);
    assert.equal(noop.enabled, false);
    assert.equal(noop.unlockAchievement('TEST_ACH'), false);
    noop.shutdown();

    const fallback = initOptionalSteamBridge(['electron', 'main.js', '--steam']);
    assert.equal(fallback.enabled, false);
    assert.equal(fallback.unlockAchievement('TEST_ACH'), false);
    fallback.shutdown();
  } finally {
    if (prev !== undefined) process.env.BIRTHSEED_STEAM = prev;
  }
});
