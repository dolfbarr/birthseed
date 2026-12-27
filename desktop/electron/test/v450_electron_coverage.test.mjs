import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);
const { SidecarSupervisor } = require('../dist/sidecar.js');
const { isAllowedExternalUrl, validatePdfHtmlPayload, clampFilenameUtf8 } = require('../dist/security.js');
const { assertNever, resolveDomainError, resolveRPCError, formatCatalogError } = require('../dist/error_catalog.js');
const { loadSavedLang } = require('../dist/i18n.js');

test('v450 sidecar: covers spawn error, startup timeout, concurrent start guard, cached readyInfo, and SIGKILL fallback', async () => {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'bs-v450-sidecar-'));
  try {
    // 1. Spawn error (nonexistent binary)
    const badSup = new SidecarSupervisor({
      binaryPath: path.join(tmpDir, 'does-not-exist-bin'),
      dataDir: tmpDir,
      startupTimeoutMs: 500,
    });
    await assert.rejects(() => badSup.start(), /ENOENT/);

    // 2. Startup timeout + concurrent start guard
    const hangScript = path.join(tmpDir, 'hang.sh');
    fs.writeFileSync(hangScript, `#!/bin/sh\necho "booting..." >&2\nexec "${process.execPath}" -e "setTimeout(() => {}, 10000)"\n`, { mode: 0o755 });
    const slowSup = new SidecarSupervisor({
      binaryPath: hangScript,
      dataDir: tmpDir,
      startupTimeoutMs: 120,
      shutdownTimeoutMs: 120,
    });
    const p1 = slowSup.start();
    // Calling start() while start is already in progress must reject
    await assert.rejects(() => slowSup.start(), /already in progress/);
    await assert.rejects(() => p1, /timed out/);

    // 3. Ready process: second start() returns cached readyInfo; stop() falls back to SIGKILL when SIGTERM trapped
    const stubbornScript = path.join(tmpDir, 'stubborn.sh');
    fs.writeFileSync(
      stubbornScript,
      `#!/bin/sh\nexec "${process.execPath}" -e 'process.on("SIGTERM", () => {}); console.log(JSON.stringify({ready:true,addr:"127.0.0.1:49999",http_url:"http://127.0.0.1:49999/",ws_url:"ws://127.0.0.1:49999/ws",sim_version:"4.5.0",wire_version:1})); setTimeout(() => {}, 10000);'\n`,
      { mode: 0o755 },
    );
    const stubSup = new SidecarSupervisor({
      binaryPath: stubbornScript,
      dataDir: tmpDir,
      startupTimeoutMs: 3000,
      shutdownTimeoutMs: 120,
    });
    const env1 = await stubSup.start();
    assert.equal(env1.http_url, 'http://127.0.0.1:49999/');
    // Calling start() again returns the cached ready envelope immediately
    const env2 = await stubSup.start();
    assert.deepEqual(env2, env1);
    // Stop must escalate to SIGKILL after shutdownTimeoutMs and cleanly null proc
    await stubSup.stop();
    assert.equal(stubSup.proc, null);
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});

test('v450 security, error_catalog & i18n: covers boundary branches and unknown fallbacks', () => {
  // Malformed URL & protocol rejections
  assert.equal(isAllowedExternalUrl('not-a-url'), false);
  assert.equal(isAllowedExternalUrl('javascript:alert(1)'), false);
  assert.equal(isAllowedExternalUrl('file:///etc/passwd'), false);
  assert.equal(isAllowedExternalUrl('https://github.com/dolfbarr/birthseed'), true);

  // PDF payload validation bounds & non-string input
  assert.equal(validatePdfHtmlPayload(null).ok, false);
  assert.equal(validatePdfHtmlPayload('   ').ok, false);
  assert.equal(validatePdfHtmlPayload('<html><body>ok</body></html>').ok, true);

  // UTF-8 filename clamping with multi-byte Cyrillic characters never splits runes
  const longCyrillic = 'Биография_'.repeat(30) + '.pdf';
  const clamped = clampFilenameUtf8(longCyrillic, 'fallback.pdf', 64);
  assert.ok(Buffer.byteLength(clamped, 'utf8') <= 64);
  assert.ok(!clamped.includes('\uFFFD'));

  // Error catalog exhaustive assertNever guards & unknown formatCatalogError fallback
  assert.throws(() => assertNever('unexpected'), /Unhandled error catalog code/);
  assert.throws(() => resolveDomainError('UNKNOWN_FUTURE_CODE', 'en'), /Unhandled error catalog code/);
  assert.throws(() => resolveRPCError(-32999, 'en'), /Unhandled error catalog code/);
  assert.equal(formatCatalogError({ code: -32999 }, 'en'), null);
  assert.equal(formatCatalogError({ code: -32999 }, 'ru'), null);

  // i18n loadSavedLang with corrupt file recovers cleanly
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'bs-v450-i18n-'));
  try {
    fs.writeFileSync(path.join(tmpDir, 'desktop-prefs.json'), '{not-json');
    assert.equal(loadSavedLang(tmpDir), 'en');
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
});
