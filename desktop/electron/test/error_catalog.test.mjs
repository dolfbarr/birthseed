import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, dirname, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');
const electronRoot = resolve(__dirname, '..');
const repoRoot = resolve(__dirname, '..', '..', '..');

const VALID_RECOVERIES = new Set([
  'retry',
  'resync',
  'resolve_interrupt',
  'check_packs',
  'open_saves',
  'restart_sidecar',
  'none',
]);
const VALID_SEVERITIES = new Set(['info', 'warning', 'error']);

test('error_catalog.ts exhaustively resolves every Go DomainErrorCode and RPCErrorCode in EN & RU', async () => {
  const {
    ALL_DOMAIN_ERROR_CODES,
    ALL_RPC_ERROR_CODES,
    RPC_ERROR_CODES,
    isDomainErrorCode,
    isRPCErrorCode,
  } = await import(pathToFileURL(join(distDir, 'birthseed_errors_gen.js')).href);
  const {
    assertNever,
    resolveDomainError,
    resolveRPCError,
    formatCatalogError,
  } = await import(pathToFileURL(join(distDir, 'error_catalog.js')).href);
  const { ELECTRON_STRINGS } = await import(pathToFileURL(join(distDir, 'i18n.js')).href);

  assert.ok(ALL_RPC_ERROR_CODES.length >= 15, `expected >= 15 RPC error codes, got ${ALL_RPC_ERROR_CODES.length}`);
  assert.ok(ALL_DOMAIN_ERROR_CODES.length >= 40, `expected >= 40 domain error codes, got ${ALL_DOMAIN_ERROR_CODES.length}`);

  for (const code of ALL_DOMAIN_ERROR_CODES) {
    assert.equal(isDomainErrorCode(code), true, `isDomainErrorCode(${code}) must be true`);
    const entry = resolveDomainError(code);
    assert.ok(entry.messageKey in ELECTRON_STRINGS.en, `missing EN string for ${entry.messageKey}`);
    assert.ok(entry.messageKey in ELECTRON_STRINGS.ru, `missing RU string for ${entry.messageKey}`);
    assert.ok(VALID_RECOVERIES.has(entry.recovery), `invalid recovery ${entry.recovery} for ${code}`);
    assert.ok(VALID_SEVERITIES.has(entry.severity), `invalid severity ${entry.severity} for ${code}`);

    const enFormatted = formatCatalogError({ errorKey: code }, 'en');
    const ruFormatted = formatCatalogError({ errorKey: code }, 'ru');
    assert.ok(enFormatted && enFormatted.message.length > 0);
    assert.ok(ruFormatted && /[А-Яа-яЁё]/.test(ruFormatted.message));
  }

  for (const code of ALL_RPC_ERROR_CODES) {
    assert.equal(isRPCErrorCode(code), true, `isRPCErrorCode(${code}) must be true`);
    const entry = resolveRPCError(code);
    assert.ok(entry.messageKey in ELECTRON_STRINGS.en, `missing EN string for ${entry.messageKey}`);
    assert.ok(entry.messageKey in ELECTRON_STRINGS.ru, `missing RU string for ${entry.messageKey}`);
    assert.ok(VALID_RECOVERIES.has(entry.recovery), `invalid recovery ${entry.recovery} for ${code}`);
    assert.ok(VALID_SEVERITIES.has(entry.severity), `invalid severity ${entry.severity} for ${code}`);

    const enFormatted = formatCatalogError({ code }, 'en');
    const ruFormatted = formatCatalogError({ code }, 'ru');
    assert.ok(enFormatted && enFormatted.message.length > 0);
    assert.ok(ruFormatted && /[А-Яа-яЁё]/.test(ruFormatted.message));
  }

  // Distinct recovery actions for critical RPC errors
  assert.equal(resolveRPCError(RPC_ERROR_CODES.CodePackHashMismatch).recovery, 'check_packs');
  assert.equal(resolveRPCError(RPC_ERROR_CODES.CodeSeqMismatch).recovery, 'resync');
  assert.equal(resolveRPCError(RPC_ERROR_CODES.CodeInterruptPending).recovery, 'resolve_interrupt');
  assert.equal(resolveRPCError(RPC_ERROR_CODES.CodeNotAuthenticated).recovery, 'restart_sidecar');

  // errorKey takes precedence over numeric RPC code
  const specific = formatCatalogError(
    { code: RPC_ERROR_CODES.CodeInvalidInput, errorKey: 'modern.err.server.preset_name_required' },
    'en',
  );
  assert.equal(specific?.messageKey, 'errServerPresetNameRequired');

  // Unknown codes return null cleanly
  assert.equal(isDomainErrorCode('modern.err.does_not_exist'), false);
  assert.equal(isRPCErrorCode(-99999), false);
  assert.equal(formatCatalogError({ code: -99999, errorKey: 'unknown' }, 'en'), null);
  assert.equal(formatCatalogError(null, 'en'), null);

  // assertNever throws defensively at runtime if coerced
  assert.throws(() => assertNever('bogus_code'), /Unhandled error catalog code/);
});

test('error_catalog.ts compile-time gate: tsc --noEmit fails if a DomainErrorCode case is omitted', () => {
  const tscJsCandidates = [
    join(electronRoot, 'node_modules', 'typescript', 'bin', 'tsc'),
    join(repoRoot, 'webui-tests', 'node_modules', 'typescript', 'bin', 'tsc'),
  ];
  const tscJs = tscJsCandidates.find((p) => existsSync(p));
  const tscBinCandidates = [
    join(electronRoot, 'node_modules', '.bin', 'tsc'),
    join(repoRoot, 'webui-tests', 'node_modules', '.bin', 'tsc'),
  ];
  const tscBin = tscJs || tscBinCandidates.find((p) => existsSync(p));
  assert.ok(tscBin, 'expected local tsc binary to verify exhaustiveness gate');

  const tmp = mkdtempSync(join(tmpdir(), 'bs-err-exhaust-'));
  try {
    const genPath = join(electronRoot, 'src', 'birthseed_errors_gen').replace(/\\/g, '/');
    const badFile = join(tmp, 'incomplete_switch.ts');
    writeFileSync(
      badFile,
      [
        `import type { DomainErrorCode } from '${genPath}';`,
        `function assertNever(x: never): never { throw new Error(String(x)); }`,
        `export function broken(code: DomainErrorCode): string {`,
        `  switch (code) {`,
        `    case 'modern.err.no_cash.generic': return 'ok';`,
        `    default: return assertNever(code);`,
        `  }`,
        `}`,
      ].join('\n'),
      'utf8',
    );
    let failed = false;
    let stderr = '';
    try {
      const execCmd = tscJs ? process.execPath : tscBin;
      const execArgs = tscJs
        ? [tscJs, '--noEmit', '--strict', '--target', 'ES2022', '--module', 'CommonJS', badFile]
        : ['--noEmit', '--strict', '--target', 'ES2022', '--module', 'CommonJS', badFile];
      execFileSync(execCmd, execArgs, {
        encoding: 'utf8',
        stdio: 'pipe',
      });
    } catch (err) {
      failed = true;
      stderr = `${err.stdout || ''}\n${err.stderr || ''}`;
    }
    assert.equal(failed, true, 'tsc --noEmit MUST fail when DomainErrorCode switch is non-exhaustive');
    assert.match(stderr, /TS2345|is not assignable to parameter of type 'never'/);
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});
