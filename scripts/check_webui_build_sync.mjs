#!/usr/bin/env node
/**
 * Birthseed WebUI Build-Sync Determinism Gate (ADR-0006 / v4.4.0)
 *
 * Verifies byte-for-byte that running `node internal/webui/build_webui.mjs` produces
 * zero drift against the committed `internal/webui/assets/js/**\/*.js` files.
 * Restores pre-check files on mismatch so the gate never leaves a dirty working tree.
 */

import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..');
const ASSETS_JS_DIR = path.join(REPO_ROOT, 'internal', 'webui', 'assets', 'js');
const BUILD_SCRIPT = path.join(REPO_ROOT, 'internal', 'webui', 'build_webui.mjs');

function toPosix(p) {
  return p.split(path.sep).join('/');
}

function sha256(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

function snapshotDir(rootDir) {
  const map = new Map();
  if (!fs.existsSync(rootDir)) return map;
  const walk = (dir) => {
    for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
      const full = path.join(dir, ent.name);
      if (ent.isDirectory()) {
        walk(full);
      } else if (ent.isFile()) {
        const rel = toPosix(path.relative(rootDir, full));
        const content = fs.readFileSync(full);
        map.set(rel, { content, hash: sha256(content) });
      }
    }
  };
  walk(rootDir);
  return map;
}

function restoreSnapshot(rootDir, snapshot) {
  fs.rmSync(rootDir, { recursive: true, force: true });
  fs.mkdirSync(rootDir, { recursive: true });
  for (const [rel, entry] of snapshot.entries()) {
    const dest = path.join(rootDir, rel);
    fs.mkdirSync(path.dirname(dest), { recursive: true });
    fs.writeFileSync(dest, entry.content);
  }
}

export function runWebuiBuildSyncCheck() {
  if (!fs.existsSync(BUILD_SCRIPT)) {
    throw new Error(`Missing build script: ${BUILD_SCRIPT}`);
  }
  const before = snapshotDir(ASSETS_JS_DIR);

  try {
    execFileSync(process.execPath, [BUILD_SCRIPT], {
      cwd: REPO_ROOT,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
      maxBuffer: 16 * 1024 * 1024,
    });
  } catch (err) {
    restoreSnapshot(ASSETS_JS_DIR, before);
    throw new Error(`build_webui.mjs failed: ${err.stderr || err.message}`);
  }

  const after = snapshotDir(ASSETS_JS_DIR);
  const missingAfterBuild = [];
  const extraAfterBuild = [];
  const modifiedAfterBuild = [];

  for (const [rel, entry] of before.entries()) {
    const next = after.get(rel);
    if (!next) {
      missingAfterBuild.push(rel);
    } else if (next.hash !== entry.hash) {
      modifiedAfterBuild.push(rel);
    }
  }
  for (const rel of after.keys()) {
    if (!before.has(rel)) {
      extraAfterBuild.push(rel);
    }
  }

  const ok =
    missingAfterBuild.length === 0
    && extraAfterBuild.length === 0
    && modifiedAfterBuild.length === 0;

  if (!ok) {
    restoreSnapshot(ASSETS_JS_DIR, before);
  }

  return {
    ok,
    fileCount: after.size,
    missingAfterBuild,
    extraAfterBuild,
    modifiedAfterBuild,
  };
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  let result;
  try {
    result = runWebuiBuildSyncCheck();
  } catch (err) {
    console.error(`FAIL: ${err.message}`);
    process.exit(1);
  }
  if (!result.ok) {
    console.error('FAIL: internal/webui/assets/js is out of sync with `node internal/webui/build_webui.mjs`:');
    for (const f of result.modifiedAfterBuild) {
      console.error(`  [modified] internal/webui/assets/js/${f}`);
    }
    for (const f of result.extraAfterBuild) {
      console.error(`  [missing-committed] internal/webui/assets/js/${f}`);
    }
    for (const f of result.missingAfterBuild) {
      console.error(`  [stale-committed] internal/webui/assets/js/${f}`);
    }
    console.error('Run `node internal/webui/build_webui.mjs` and commit the updated compiled outputs.');
    process.exit(1);
  }
  console.log(`PASS: internal/webui/assets/js (${result.fileCount} files) is 100% byte-identical to fresh Vite 8 build.`);
}
