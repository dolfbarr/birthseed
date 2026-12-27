#!/usr/bin/env node
/**
 * Birthseed Strict TypeScript-Only Source Guardrail (ADR-0006 / v4.4.0)
 *
 * Enforces:
 * 1. Zero `.js`, `.mjs`, `.cjs` source files inside TS-authoritative source directories:
 *    - internal/webui/src/
 *    - desktop/electron/src/
 *    - sdk/ts/
 *    - storybook/stories/ (unless --skip-storybook is passed)
 *    - storybook/.storybook/ (unless --skip-storybook is passed)
 * 2. Strict 1:1 file correspondence between `internal/webui/src/**\/*.ts` (excluding `src/types/**` and `*.d.ts`)
 *    and compiled `internal/webui/assets/js/**\/*.js`, plus zero `.map` / `.js.map` files inside `internal/webui/assets/`.
 * 3. Strict compiler flags (`strict: true` AND explicit `allowJs: false`) in:
 *    - internal/webui/tsconfig.json
 *    - desktop/electron/tsconfig.json
 *    - sdk/ts/tsconfig.json
 *    - storybook/tsconfig.json (if present and not --skip-storybook)
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..');

const BANNED_EXTS = new Set(['.js', '.mjs', '.cjs']);

function walkFiles(dir) {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    if (ent.name === 'node_modules') continue;
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      out.push(...walkFiles(full));
    } else if (ent.isFile()) {
      out.push(full);
    }
  }
  return out;
}

function toPosix(p) {
  return p.split(path.sep).join('/');
}

export function runNoJsSourcesCheck(opts = {}) {
  const skipStorybook = Boolean(opts.skipStorybook);
  const errors = [];

  const sourceDirs = [
    'internal/webui/src',
    'desktop/electron/src',
    'sdk/ts',
    ...(skipStorybook ? [] : ['storybook/stories', 'storybook/.storybook']),
  ];

  // 1. Ban .js / .mjs / .cjs source files in all TS source directories
  let bannedFileCount = 0;
  for (const relDir of sourceDirs) {
    const absDir = path.join(REPO_ROOT, relDir);
    if (!fs.existsSync(absDir)) {
      errors.push(`[missing-dir] Required TypeScript source directory does not exist: ${relDir}`);
      continue;
    }
    for (const absFile of walkFiles(absDir)) {
      const ext = path.extname(absFile).toLowerCase();
      if (BANNED_EXTS.has(ext)) {
        bannedFileCount += 1;
        errors.push(`[banned-js-source] Non-TypeScript source file forbidden in ${relDir}: ${toPosix(path.relative(REPO_ROOT, absFile))}`);
      }
    }
  }

  // 2. Verify 1:1 parity between internal/webui/src/**/*.ts (excl. types/ & *.d.ts) and internal/webui/assets/js/**/*.js
  const webuiSrcDir = path.join(REPO_ROOT, 'internal/webui/src');
  const webuiAssetsDir = path.join(REPO_ROOT, 'internal/webui/assets');
  const webuiJsDir = path.join(webuiAssetsDir, 'js');

  const expectedJs = new Set();
  for (const absFile of walkFiles(webuiSrcDir)) {
    const rel = toPosix(path.relative(webuiSrcDir, absFile));
    if (rel === 'types' || rel.startsWith('types/')) continue;
    if (!rel.endsWith('.ts') || rel.endsWith('.d.ts')) continue;
    expectedJs.add(`${rel.slice(0, -3)}.js`);
  }

  const actualJs = new Set();
  for (const absFile of walkFiles(webuiJsDir)) {
    const rel = toPosix(path.relative(webuiJsDir, absFile));
    if (!rel.endsWith('.js')) {
      errors.push(`[unexpected-asset] Non-.js artifact inside internal/webui/assets/js/: internal/webui/assets/js/${rel}`);
      continue;
    }
    actualJs.add(rel);
  }

  for (const relJs of [...expectedJs].sort()) {
    if (!actualJs.has(relJs)) {
      errors.push(`[missing-compiled-js] Missing compiled output for internal/webui/src/${relJs.slice(0, -3)}.ts -> internal/webui/assets/js/${relJs}`);
    }
  }
  for (const relJs of [...actualJs].sort()) {
    if (!expectedJs.has(relJs)) {
      errors.push(`[orphan-compiled-js] Orphan JS file with no matching TS source: internal/webui/assets/js/${relJs}`);
    }
  }

  // 2b. Ban any .map / .js.map files anywhere under internal/webui/assets/
  let mapFileCount = 0;
  for (const absFile of walkFiles(webuiAssetsDir)) {
    if (absFile.endsWith('.map')) {
      mapFileCount += 1;
      errors.push(`[banned-sourcemap] Sourcemap artifact forbidden inside embedded assets: ${toPosix(path.relative(REPO_ROOT, absFile))}`);
    }
  }

  // 3. Enforce strict: true and explicit allowJs: false in all tsconfig.json files
  const tsconfigs = [
    { rel: 'internal/webui/tsconfig.json', required: true },
    { rel: 'desktop/electron/tsconfig.json', required: true },
    { rel: 'sdk/ts/tsconfig.json', required: true },
    ...(!skipStorybook ? [{ rel: 'storybook/tsconfig.json', required: false }] : []),
  ];

  let checkedTsconfigs = 0;
  for (const cfg of tsconfigs) {
    const absPath = path.join(REPO_ROOT, cfg.rel);
    if (!fs.existsSync(absPath)) {
      if (cfg.required) {
        errors.push(`[missing-tsconfig] Required tsconfig not found: ${cfg.rel}`);
      }
      continue;
    }
    checkedTsconfigs += 1;
    let parsed;
    try {
      parsed = JSON.parse(fs.readFileSync(absPath, 'utf8'));
    } catch (err) {
      errors.push(`[invalid-tsconfig] Failed to parse ${cfg.rel}: ${err.message}`);
      continue;
    }
    const co = parsed && typeof parsed.compilerOptions === 'object' ? parsed.compilerOptions : {};
    if (co.strict !== true) {
      errors.push(`[tsconfig-strict] ${cfg.rel} must set compilerOptions.strict = true (got ${JSON.stringify(co.strict)})`);
    }
    if (co.allowJs !== false) {
      errors.push(`[tsconfig-allowjs] ${cfg.rel} must explicitly set compilerOptions.allowJs = false (got ${JSON.stringify(co.allowJs)})`);
    }
  }

  return {
    ok: errors.length === 0,
    errors,
    stats: {
      checkedSourceDirs: sourceDirs.length,
      bannedFileCount,
      expectedCompiledModules: expectedJs.size,
      actualCompiledModules: actualJs.size,
      mapFileCount,
      checkedTsconfigs,
    },
  };
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const argv = process.argv.slice(2);
  const skipStorybook = argv.includes('--skip-storybook');
  const result = runNoJsSourcesCheck({ skipStorybook });
  if (!result.ok) {
    console.error(`FAIL: TypeScript-only source guardrail found ${result.errors.length} violation(s):`);
    for (const err of result.errors) {
      console.error(`  - ${err}`);
    }
    process.exit(1);
  }
  console.log(
    `PASS: Zero banned JS sources (${result.stats.checkedSourceDirs} dirs), ` +
      `1:1 WebUI TS->JS parity (${result.stats.expectedCompiledModules}/${result.stats.actualCompiledModules} modules, 0 orphans, 0 sourcemaps), ` +
      `strict:true + allowJs:false verified across ${result.stats.checkedTsconfigs} tsconfig(s).`,
  );
}
