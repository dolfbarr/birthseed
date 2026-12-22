import test from 'node:test';
import assert from 'node:assert/strict';
import { spawn, execFileSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import * as readline from 'node:readline';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const desktopDir = resolve(__dirname, '..');
const repoRoot = resolve(desktopDir, '../..');
const pkg = JSON.parse(readFileSync(join(desktopDir, 'package.json'), 'utf8'));

function findOrBuildSidecar(tempDir) {
  const exe = process.platform === 'win32' ? 'birthseed.exe' : 'birthseed';
  const candidates = [
    process.env.BIRTHSEED_SIDECAR_BIN,
    join(desktopDir, 'resources', 'bin', exe),
    join(repoRoot, 'bin', exe),
    join(repoRoot, exe),
    '/tmp/birthseed-v2231',
  ].filter(Boolean);

  for (const p of candidates) {
    if (existsSync(p)) return p;
  }

  const built = join(tempDir, exe);
  execFileSync('go', ['build', '-o', built, './cmd/birthseed'], {
    cwd: repoRoot,
    stdio: 'pipe',
    timeout: 120_000,
  });
  return built;
}

function waitForReadyEnvelope(child, timeoutMs = 15_000) {
  return new Promise((resolveReady, rejectReady) => {
    let settled = false;
    const stderrChunks = [];
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      rejectReady(new Error(`sidecar ready timeout after ${timeoutMs}ms: ${stderrChunks.join('')}`));
    }, timeoutMs);

    const rl = readline.createInterface({ input: child.stdout });
    rl.on('line', (line) => {
      if (settled) return;
      const trimmed = line.trim();
      if (!trimmed.startsWith('{') || !trimmed.endsWith('}')) return;
      try {
        const parsed = JSON.parse(trimmed);
        if (parsed.ready === true && parsed.http_url && parsed.ws_url) {
          settled = true;
          clearTimeout(timer);
          rl.close();
          resolveReady(parsed);
        }
      } catch {
        // Ignore non-JSON log lines
      }
    });

    child.stderr.on('data', (buf) => {
      if (stderrChunks.length < 32) stderrChunks.push(buf.toString('utf8'));
    });

    child.once('exit', (code, signal) => {
      if (!settled) {
        settled = true;
        clearTimeout(timer);
        rl.close();
        rejectReady(new Error(`sidecar exited early code=${code} signal=${signal} stderr=${stderrChunks.join('')}`));
      }
    });
  });
}

async function stopChildGracefully(child, timeoutMs = 5_000) {
  if (!child || child.exitCode !== null) return { code: child?.exitCode ?? 0, signal: child?.signalCode ?? null };
  return new Promise((resolveExit) => {
    const timer = setTimeout(() => {
      try { child.kill('SIGKILL'); } catch { /* ignore */ }
    }, timeoutMs);
    child.once('exit', (code, signal) => {
      clearTimeout(timer);
      resolveExit({ code, signal });
    });
    child.kill('SIGTERM');
  });
}

test('real pure-Go sidecar honors --ready-json, version parity, bearer auth-token env contract, and clean SIGTERM shutdown', async () => {
  const workDir = mkdtempSync(join(tmpdir(), 'birthseed-sidecar-rt-'));
  const dataDir = join(workDir, 'data');
  const authToken = randomBytes(32).toString('hex');
  let child = null;

  try {
    const binPath = findOrBuildSidecar(workDir);
    child = spawn(
      binPath,
      [
        '--serve', 'web',
        '--no-browser',
        '--listen', '127.0.0.1:0',
        '--auth-token-env', 'BIRTHSEED_AUTH_TOKEN',
        '--ready-json',
        '--data-dir', dataDir,
        '--no-config',
        '--log-file=off',
      ],
      {
        env: { ...process.env, BIRTHSEED_AUTH_TOKEN: authToken },
        stdio: ['pipe', 'pipe', 'pipe'],
      },
    );

    const ready = await waitForReadyEnvelope(child);
    assert.equal(ready.ready, true);
    assert.equal(ready.mode, 'web');
    assert.match(ready.addr, /^127\.0\.0\.1:\d+$/);
    assert.equal(ready.http_url, `http://${ready.addr}/`);
    assert.equal(ready.ws_url, `ws://${ready.addr}/ws`);
    assert.equal(ready.sim_version, pkg.version, `sidecar sim_version (${ready.sim_version}) must match desktop/electron/package.json (${pkg.version})`);
    assert.equal(ready.wire_version, 1);

    // 1. /healthz responds 200 OK on loopback
    const healthRes = await fetch(`${ready.http_url}healthz`);
    assert.equal(healthRes.status, 200);

    const rpcBody = JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'session.hello', params: {} });

    // 2. Unauthenticated POST /rpc MUST be rejected (401)
    const unauthRes = await fetch(`${ready.http_url}rpc`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: rpcBody,
    });
    assert.equal(unauthRes.status, 401, 'unauthenticated /rpc request must be rejected with 401');

    // 3. Wrong bearer token MUST be rejected (401)
    const badAuthRes = await fetch(`${ready.http_url}rpc`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: 'Bearer invalid-token-0000',
      },
      body: rpcBody,
    });
    assert.equal(badAuthRes.status, 401, 'wrong bearer token must be rejected with 401');

    // 4. Valid bearer token MUST succeed and return matching version & wire_version
    const okRes = await fetch(`${ready.http_url}rpc`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${authToken}`,
      },
      body: rpcBody,
    });
    assert.equal(okRes.status, 200);
    const okJson = await okRes.json();
    assert.equal(okJson.error, undefined);
    assert.equal(okJson.result.sim_version, pkg.version);
    assert.equal(okJson.result.wire_version, 1);

    // 5. Authenticated timeline.save succeeds cleanly
    const saveRes = await fetch(`${ready.http_url}rpc`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${authToken}`,
      },
      body: JSON.stringify({ jsonrpc: '2.0', id: 2, method: 'timeline.save', params: {} }),
    });
    assert.equal(saveRes.status, 200);
    const saveJson = await saveRes.json();
    assert.equal(saveJson.error, undefined);

    // 6. Clean SIGTERM shutdown
    const exitInfo = await stopChildGracefully(child);
    assert.ok(
      exitInfo.code === 0 || exitInfo.signal === 'SIGTERM',
      `expected clean SIGTERM exit, got code=${exitInfo.code} signal=${exitInfo.signal}`,
    );
  } finally {
    if (child && child.exitCode === null) {
      try { child.kill('SIGKILL'); } catch { /* ignore */ }
    }
    rmSync(workDir, { recursive: true, force: true });
  }
});
