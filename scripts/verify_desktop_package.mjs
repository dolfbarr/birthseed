#!/usr/bin/env node
/**
 * Packaged Desktop Build Launchability & Payload Verification Gate
 *
 * Verifies that packaged Electron desktop builds (Linux AppImage / linux-unpacked / deb / rpm,
 * macOS .app, Windows win-unpacked) embed the pure-Go Birthseed sidecar in the exact path
 * expected by `app.isPackaged === true`, match the declared release version, and actually boot
 * the packaged Electron executable WITHOUT `BIRTHSEED_SIDECAR_BIN` override until the renderer
 * loads `#hud-identity` and exits cleanly with code 0.
 *
 * Usage:
 *   node scripts/verify_desktop_package.mjs --release-dir=desktop/electron/release [--no-sandbox]
 *   node scripts/verify_desktop_package.mjs --unpacked=desktop/electron/release/linux-unpacked [--no-sandbox]
 *   node scripts/verify_desktop_package.mjs --appimage=/path/to/birthseed.AppImage [--rpm=/path/to/birthseed.rpm]
 */
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

function fail(msg) {
  process.stderr.write(`[verify_desktop_package] FAIL: ${msg}\n`);
  process.exit(1);
}

function info(msg) {
  process.stdout.write(`[verify_desktop_package] ${msg}\n`);
}

function parseArgs(argv) {
  const opts = {
    releaseDir: '',
    unpacked: '',
    appimage: '',
    rpm: '',
    deb: '',
    expectedVersion: '',
    noSandbox: false,
    extractAndRun: false,
    timeoutMs: 45_000,
  };
  for (const arg of argv) {
    if (arg.startsWith('--release-dir=')) opts.releaseDir = path.resolve(arg.slice('--release-dir='.length));
    else if (arg.startsWith('--unpacked=')) opts.unpacked = path.resolve(arg.slice('--unpacked='.length));
    else if (arg.startsWith('--appimage=')) opts.appimage = path.resolve(arg.slice('--appimage='.length));
    else if (arg.startsWith('--rpm=')) opts.rpm = path.resolve(arg.slice('--rpm='.length));
    else if (arg.startsWith('--deb=')) opts.deb = path.resolve(arg.slice('--deb='.length));
    else if (arg.startsWith('--expected-version=')) opts.expectedVersion = arg.slice('--expected-version='.length).trim();
    else if (arg.startsWith('--timeout-ms=')) opts.timeoutMs = Number(arg.slice('--timeout-ms='.length));
    else if (arg === '--no-sandbox') opts.noSandbox = true;
    else if (arg === '--extract-and-run') opts.extractAndRun = true;
    else fail(`Unknown argument: ${arg}`);
  }
  if (!opts.expectedVersion) {
    const pkgPath = path.join(repoRoot, 'desktop', 'electron', 'package.json');
    if (fs.existsSync(pkgPath)) {
      const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));
      if (typeof pkg.version === 'string' && pkg.version.trim()) {
        opts.expectedVersion = pkg.version.trim();
      }
    }
  }
  return opts;
}

function assertFileExists(filePath, label) {
  if (!fs.existsSync(filePath)) {
    fail(`${label} missing: ${filePath}`);
  }
  const st = fs.statSync(filePath);
  if (!st.isFile() || st.size === 0) {
    fail(`${label} is not a non-empty file: ${filePath}`);
  }
  return st;
}

function assertExecutable(filePath, label) {
  const st = assertFileExists(filePath, label);
  if (process.platform !== 'win32' && (st.mode & 0o111) === 0) {
    fail(`${label} is missing executable permission bits (mode=${(st.mode & 0o777).toString(8)}): ${filePath}`);
  }
}

function verifySidecarBinary(sidecarPath, expectedVersion, label) {
  assertExecutable(sidecarPath, `${label} bundled sidecar`);
  const res = spawnSync(sidecarPath, ['--version'], {
    encoding: 'utf8',
    timeout: 15_000,
    windowsHide: true,
  });
  if (res.error) {
    fail(`${label} failed to run sidecar --version (${sidecarPath}): ${res.error.message}`);
  }
  if (res.status !== 0) {
    fail(`${label} sidecar --version exited ${res.status}: ${res.stderr || res.stdout}`);
  }
  const out = `${res.stdout || ''}`.trim();
  if (!out) {
    fail(`${label} sidecar --version produced empty output`);
  }
  if (expectedVersion && !out.includes(expectedVersion)) {
    fail(`${label} sidecar version mismatch: got "${out}", expected to contain "${expectedVersion}"`);
  }
  info(`OK ${label} sidecar: ${out}`);
}

function cleanLaunchEnv(extraEnv = {}) {
  const env = { ...process.env };
  // Critical: packaged build MUST discover its own bundled resources/bin/birthseed
  delete env.BIRTHSEED_SIDECAR_BIN;
  delete env.BIRTHSEED_ELECTRON_NO_AUTOBOOT;
  delete env.BIRTHSEED_DATA_DIR;
  delete env.BIRTHSEED_CONFIG_PATH;
  return {
    ...env,
    BIRTHSEED_SMOKE_EXIT_ON_READY: '1',
    ELECTRON_ENABLE_LOGGING: '1',
    ...extraEnv,
  };
}

function runPackagedSmokeLaunch({ executable, args = [], expectedVersion, timeoutMs, label, allowFuseFallback = false }) {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'birthseed-pkg-smoke-'));
  const userDataDir = path.join(tmpDir, 'user-data');
  const resultFile = path.join(tmpDir, 'smoke-result.json');

  try {
    const launchArgs = [
      ...args,
      `--user-data-dir=${userDataDir}`,
    ];
    info(`Launching ${label}: ${executable} ${launchArgs.join(' ')}`);
    const res = spawnSync(executable, launchArgs, {
      encoding: 'utf8',
      timeout: timeoutMs,
      env: cleanLaunchEnv({ BIRTHSEED_SMOKE_RESULT_FILE: resultFile }),
      windowsHide: true,
    });

    if (res.error) {
      fail(`${label} spawn error: ${res.error.message}`);
    }
    const stderr = `${res.stderr || ''}`;
    const stdout = `${res.stdout || ''}`;

    if (
      allowFuseFallback &&
      res.status === 127 &&
      /fuse|Cannot mount AppImage|libfuse/i.test(`${stderr}\n${stdout}`)
    ) {
      return { fuseUnavailable: true };
    }

    if (res.signal) {
      fail(`${label} terminated by signal ${res.signal} (timeout=${timeoutMs}ms).\nSTDOUT:\n${stdout}\nSTDERR:\n${stderr}`);
    }
    if (res.status !== 0) {
      fail(`${label} exited with code ${res.status}.\nSTDOUT:\n${stdout}\nSTDERR:\n${stderr}`);
    }
    if (/Birthseed Desktop fatal startup error|Birthseed sidecar binary not found/i.test(stderr)) {
      fail(`${label} emitted fatal startup error on stderr:\n${stderr}`);
    }

    let smokeRaw = '';
    if (fs.existsSync(resultFile)) {
      smokeRaw = fs.readFileSync(resultFile, 'utf8').trim();
    } else {
      smokeRaw = stdout
        .split('\n')
        .map((l) => l.trim())
        .find((l) => l.includes('"smoke_ok":true')) || '';
    }
    if (!smokeRaw) {
      fail(`${label} exited 0 without producing smoke_ok payload (possible silent SingleInstanceLock early exit!).\nSTDOUT:\n${stdout}\nSTDERR:\n${stderr}`);
    }

    let payload;
    try {
      payload = JSON.parse(smokeRaw);
    } catch (err) {
      fail(`${label} invalid smoke JSON "${smokeRaw}": ${err.message}`);
    }
    if (payload.smoke_ok !== true) {
      fail(`${label} smoke_ok !== true: ${smokeRaw}`);
    }
    if (payload.packaged !== true) {
      fail(`${label} expected packaged=true, got ${JSON.stringify(payload.packaged)}`);
    }
    if (expectedVersion && payload.sim_version !== expectedVersion) {
      fail(`${label} sim_version mismatch: got "${payload.sim_version}", expected "${expectedVersion}"`);
    }
    if (!fs.existsSync(path.join(userDataDir, 'saves'))) {
      fail(`${label} did not initialize isolated saves dir at ${path.join(userDataDir, 'saves')}`);
    }
    info(`OK ${label} live launch verified (packaged=${payload.packaged}, sim_version=${payload.sim_version}, url=${payload.http_url})`);
    return { fuseUnavailable: false };
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
}

function verifyUnpackedDir(unpackedDir, opts) {
  if (!fs.existsSync(unpackedDir)) {
    fail(`Unpacked directory not found: ${unpackedDir}`);
  }
  const label = path.basename(unpackedDir);
  if (process.platform === 'darwin' && unpackedDir.endsWith('.app')) {
    const resourcesDir = path.join(unpackedDir, 'Contents', 'Resources');
    const exePath = path.join(unpackedDir, 'Contents', 'MacOS', 'Birthseed');
    assertFileExists(path.join(resourcesDir, 'app.asar'), `${label} app.asar`);
    verifySidecarBinary(path.join(resourcesDir, 'bin', 'birthseed'), opts.expectedVersion, label);
    assertExecutable(exePath, `${label} executable`);
    runPackagedSmokeLaunch({
      executable: exePath,
      args: opts.noSandbox ? ['--no-sandbox'] : [],
      expectedVersion: opts.expectedVersion,
      timeoutMs: opts.timeoutMs,
      label,
    });
    return;
  }

  const exeName = process.platform === 'win32' ? 'Birthseed.exe' : 'birthseed-desktop';
  const sidecarName = process.platform === 'win32' ? 'birthseed.exe' : 'birthseed';
  const exePath = path.join(unpackedDir, exeName);
  const resourcesDir = path.join(unpackedDir, 'resources');

  assertFileExists(path.join(resourcesDir, 'app.asar'), `${label} app.asar`);
  verifySidecarBinary(path.join(resourcesDir, 'bin', sidecarName), opts.expectedVersion, label);
  assertExecutable(exePath, `${label} executable`);

  runPackagedSmokeLaunch({
    executable: exePath,
    args: opts.noSandbox ? ['--no-sandbox'] : [],
    expectedVersion: opts.expectedVersion,
    timeoutMs: opts.timeoutMs,
    label,
  });
}

function verifyAppImage(appImagePath, opts) {
  assertExecutable(appImagePath, 'AppImage');
  const label = path.basename(appImagePath);
  const extractDir = fs.mkdtempSync(path.join(os.tmpdir(), 'birthseed-appimage-extract-'));

  try {
    const ext = spawnSync(appImagePath, ['--appimage-extract'], {
      cwd: extractDir,
      encoding: 'utf8',
      timeout: 30_000,
    });
    if (ext.error || ext.status !== 0) {
      fail(`${label} --appimage-extract failed: ${ext.error?.message || ext.stderr || ext.stdout}`);
    }
    const root = path.join(extractDir, 'squashfs-root');
    assertFileExists(path.join(root, 'resources', 'app.asar'), `${label} app.asar`);
    assertExecutable(path.join(root, 'birthseed-desktop'), `${label} birthseed-desktop`);
    verifySidecarBinary(path.join(root, 'resources', 'bin', 'birthseed'), opts.expectedVersion, label);
  } finally {
    fs.rmSync(extractDir, { recursive: true, force: true });
  }

  const baseArgs = [];
  const forceExtract = opts.extractAndRun || (process.platform === 'linux' && !fs.existsSync('/dev/fuse'));
  if (forceExtract) {
    baseArgs.push('--appimage-extract-and-run');
  }
  if (opts.noSandbox) {
    baseArgs.push('--no-sandbox');
  }

  const outcome = runPackagedSmokeLaunch({
    executable: appImagePath,
    args: baseArgs,
    expectedVersion: opts.expectedVersion,
    timeoutMs: opts.timeoutMs,
    label,
    allowFuseFallback: !forceExtract,
  });

  if (outcome.fuseUnavailable) {
    info(`${label}: FUSE mount unavailable in current environment; retrying with --appimage-extract-and-run`);
    runPackagedSmokeLaunch({
      executable: appImagePath,
      args: ['--appimage-extract-and-run', ...baseArgs],
      expectedVersion: opts.expectedVersion,
      timeoutMs: opts.timeoutMs,
      label: `${label} (extract-and-run)`,
      allowFuseFallback: false,
    });
  }
}

function verifyArchiveListing(tool, args, filePath, label) {
  assertFileExists(filePath, label);
  const res = spawnSync(tool, [...args, filePath], { encoding: 'utf8', timeout: 20_000 });
  if (res.error) {
    if (res.error.code === 'ENOENT') {
      info(`Skipping ${label} archive inspection (${tool} not installed on host)`);
      return;
    }
    fail(`${label} ${tool} error: ${res.error.message}`);
  }
  if (res.status !== 0) {
    fail(`${label} ${tool} exited ${res.status}: ${res.stderr}`);
  }
  const listing = `${res.stdout || ''}`;
  if (!listing.includes('resources/bin/birthseed')) {
    fail(`${label} archive does NOT contain resources/bin/birthseed`);
  }
  if (!listing.includes('resources/app.asar')) {
    fail(`${label} archive does NOT contain resources/app.asar`);
  }
  info(`OK ${label} archive contains resources/bin/birthseed and resources/app.asar`);
}

function discoverReleaseTargets(releaseDir, opts) {
  if (!fs.existsSync(releaseDir)) {
    fail(`Release directory not found: ${releaseDir}`);
  }
  const entries = fs.readdirSync(releaseDir, { withFileTypes: true });
  const targets = {
    unpacked: [],
    appimages: [],
    rpms: [],
    debs: [],
  };

  for (const ent of entries) {
    const full = path.join(releaseDir, ent.name);
    if (ent.isDirectory()) {
      if (ent.name === 'linux-unpacked' || ent.name === 'win-unpacked') {
        targets.unpacked.push(full);
      } else if (ent.name === 'mac' || ent.name.startsWith('mac-')) {
        const appBundle = path.join(full, 'Birthseed.app');
        if (fs.existsSync(appBundle)) {
          targets.unpacked.push(appBundle);
        }
      }
    } else if (ent.isFile()) {
      if (ent.name.endsWith('.AppImage')) targets.appimages.push(full);
      else if (ent.name.endsWith('.rpm')) targets.rpms.push(full);
      else if (ent.name.endsWith('.deb')) targets.debs.push(full);
    }
  }
  return targets;
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  let verifiedCount = 0;

  if (opts.releaseDir) {
    const discovered = discoverReleaseTargets(opts.releaseDir, opts);
    for (const dir of discovered.unpacked) {
      verifyUnpackedDir(dir, opts);
      verifiedCount += 1;
    }
    for (const img of discovered.appimages) {
      verifyAppImage(img, opts);
      verifiedCount += 1;
    }
    for (const rpmPath of discovered.rpms) {
      verifyArchiveListing('rpm', ['-qlp'], rpmPath, path.basename(rpmPath));
      verifiedCount += 1;
    }
    for (const debPath of discovered.debs) {
      verifyArchiveListing('dpkg-deb', ['-c'], debPath, path.basename(debPath));
      verifiedCount += 1;
    }
  }

  if (opts.unpacked) {
    verifyUnpackedDir(opts.unpacked, opts);
    verifiedCount += 1;
  }
  if (opts.appimage) {
    verifyAppImage(opts.appimage, opts);
    verifiedCount += 1;
  }
  if (opts.rpm) {
    verifyArchiveListing('rpm', ['-qlp'], opts.rpm, path.basename(opts.rpm));
    verifiedCount += 1;
  }
  if (opts.deb) {
    verifyArchiveListing('dpkg-deb', ['-c'], opts.deb, path.basename(opts.deb));
    verifiedCount += 1;
  }

  if (verifiedCount === 0) {
    fail('No packaged desktop artifacts specified or discovered. Pass --release-dir, --unpacked, --appimage, --rpm, or --deb.');
  }

  info(`ALL ${verifiedCount} packaged desktop build check(s) passed.`);
}

main();
