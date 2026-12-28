import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

test('resolveSidecarBinaryPath strictly ignores BIRTHSEED_SIDECAR_BIN and devRepoRoot when isPackaged=true', async () => {
  const { resolveSidecarBinaryPath } = await import(pathToFileURL(join(distDir, 'sidecar.js')).href);
  const tmp = mkdtempSync(join(tmpdir(), 'bs-sidecar-pkg-'));
  const prevEnv = process.env.BIRTHSEED_SIDECAR_BIN;
  const exe = process.platform === 'win32' ? 'birthseed.exe' : 'birthseed';

  try {
    const rogueDir = join(tmp, 'rogue');
    const resourcesDir = join(tmp, 'resources');
    const bundledBinDir = join(resourcesDir, 'bin');
    const devRoot = join(tmp, 'dev');
    mkdirSync(rogueDir, { recursive: true });
    mkdirSync(bundledBinDir, { recursive: true });
    mkdirSync(devRoot, { recursive: true });

    const rogueBin = join(rogueDir, exe);
    const bundledBin = join(bundledBinDir, exe);
    const devBin = join(devRoot, exe);
    writeFileSync(rogueBin, '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    writeFileSync(bundledBin, '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    writeFileSync(devBin, '#!/bin/sh\nexit 0\n', { mode: 0o755 });

    process.env.BIRTHSEED_SIDECAR_BIN = rogueBin;

    // Unpackaged dev build honors env override
    assert.equal(resolveSidecarBinaryPath(resourcesDir, devRoot, false), rogueBin);

    // Packaged build MUST ignore BIRTHSEED_SIDECAR_BIN and resolve bundled binary only
    assert.equal(resolveSidecarBinaryPath(resourcesDir, devRoot, true), bundledBin);

    // Packaged build with missing bundled binary MUST throw even if env & devRoot exist
    assert.throws(
      () => resolveSidecarBinaryPath(join(tmp, 'empty-resources'), devRoot, true),
      /sidecar binary not found/i,
    );
  } finally {
    if (prevEnv !== undefined) process.env.BIRTHSEED_SIDECAR_BIN = prevEnv;
    else delete process.env.BIRTHSEED_SIDECAR_BIN;
    rmSync(tmp, { recursive: true, force: true });
  }
});

test('SidecarSupervisor recovers automatically on unexpected exit and enforces bounded retries on exhaustion', async () => {
  const { SidecarSupervisor } = await import(pathToFileURL(join(distDir, 'sidecar.js')).href);
  const tmp = mkdtempSync(join(tmpdir(), 'bs-sidecar-recover-'));

  try {
    // 1. Mock sidecar that crashes once after ready, then succeeds on restart #1
    const stateFile1 = join(tmp, 'count1.txt');
    const recoverScript = join(tmp, 'mock-recover.mjs');
    writeFileSync(
      recoverScript,
      `#!${process.execPath}
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
const stateFile = ${JSON.stringify(stateFile1)};
const n = existsSync(stateFile) ? Number(readFileSync(stateFile, 'utf8')) + 1 : 1;
writeFileSync(stateFile, String(n), 'utf8');
const port = 41000 + n;
console.log(JSON.stringify({
  ready: true,
  mode: 'web',
  addr: '127.0.0.1:' + port,
  http_url: 'http://127.0.0.1:' + port + '/',
  ws_url: 'ws://127.0.0.1:' + port + '/ws',
  sim_version: '2.23.2',
  wire_version: 1,
}));
if (n === 1) {
  setTimeout(() => process.exit(1), 40);
} else {
  process.on('SIGTERM', () => process.exit(0));
  setInterval(() => {}, 1000);
}
`,
      { mode: 0o755 },
    );

    const exitEvents = [];
    const recoveredEvents = [];
    const failedEvents = [];
    let resolveRecovered;
    const recoveredPromise = new Promise((r) => {
      resolveRecovered = r;
    });

    const sup1 = new SidecarSupervisor({
      binaryPath: recoverScript,
      dataDir: tmp,
      maxRestarts: 3,
      restartBackoffMs: 20,
      healthyResetMs: 50,
      onUnexpectedExit: (info) => exitEvents.push(info),
      onRecovered: (env, attempt) => {
        recoveredEvents.push({ env, attempt });
        resolveRecovered(env);
      },
      onRecoveryFailed: (err, attempts) => failedEvents.push({ err, attempts }),
    });

    const env1 = await sup1.start();
    assert.equal(env1.addr, '127.0.0.1:41001');
    const env2 = await recoveredPromise;
    assert.equal(env2.addr, '127.0.0.1:41002');
    assert.equal(exitEvents.length, 1);
    assert.deepEqual(exitEvents[0], { code: 1, signal: null, attempt: 1, maxRestarts: 3 });
    assert.equal(recoveredEvents.length, 1);
    assert.equal(failedEvents.length, 0);

    // Wait for healthyResetMs to reset consecutive restart counter
    await new Promise((r) => setTimeout(r, 90));
    assert.equal(sup1.getConsecutiveRestarts(), 0);
    await sup1.stop();

    // 2. Mock sidecar that crashes after initial ready and fails every restart -> exhausts maxRestarts (3)
    const stateFile2 = join(tmp, 'count2.txt');
    const failScript = join(tmp, 'mock-exhaust.mjs');
    writeFileSync(
      failScript,
      `#!${process.execPath}
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
const stateFile = ${JSON.stringify(stateFile2)};
const n = existsSync(stateFile) ? Number(readFileSync(stateFile, 'utf8')) + 1 : 1;
writeFileSync(stateFile, String(n), 'utf8');
if (n === 1) {
  console.log(JSON.stringify({
    ready: true,
    mode: 'web',
    addr: '127.0.0.1:42001',
    http_url: 'http://127.0.0.1:42001/',
    ws_url: 'ws://127.0.0.1:42001/ws',
    sim_version: '2.23.2',
    wire_version: 1,
  }));
  setTimeout(() => process.exit(2), 30);
} else {
  process.stderr.write('crash on boot #' + n + '\\n');
  process.exit(1);
}
`,
      { mode: 0o755 },
    );

    const exitEvents2 = [];
    const recoveredEvents2 = [];
    let resolveFailed;
    const failedPromise = new Promise((r) => {
      resolveFailed = r;
    });

    const sup2 = new SidecarSupervisor({
      binaryPath: failScript,
      dataDir: tmp,
      maxRestarts: 3,
      restartBackoffMs: 15,
      onUnexpectedExit: (info) => exitEvents2.push(info),
      onRecovered: (env, attempt) => recoveredEvents2.push({ env, attempt }),
      onRecoveryFailed: (err, attempts) => resolveFailed({ err, attempts }),
    });

    await sup2.start();
    const failure = await failedPromise;
    assert.equal(exitEvents2.length, 3);
    assert.deepEqual(
      exitEvents2.map((e) => e.attempt),
      [1, 2, 3],
    );
    assert.equal(recoveredEvents2.length, 0);
    assert.equal(failure.attempts, 3);
    assert.match(failure.err.message, /exited before ready/i);
    await sup2.stop();
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});
