#!/usr/bin/env node
/**
 * Birthseed Promo Site & WASM Browser Demo Automated Sync Gate
 *
 * Zero-dependency Node ESM validator enforcing:
 *   1. Byte-identical sprite & favicon parity (`site/assets/{icons,favicon}.svg` === `internal/webui/assets/{icons,favicon}.svg`)
 *      and every `icons.svg#i-...` symbol referenced in `site/` exists in `site/assets/icons.svg`.
 *   2. Version parity against `internal/sim/engine.go` (`SimVersion`):
 *      `site/app.js` `DEFAULT_TAG`, `site/index.html` `"softwareVersion"`, `#nav-version-pill`, `#footer-version-pill`, and `site/demo/demo_boot.js`.
 *   3. Zero-drift WASM browser demo (`scripts/sync_site_demo.mjs --check`).
 *   4. Screenshot existence & size budget (`<= 512 KiB`) for every shot referenced in `site/index.html` & `site/app.js`
 *      (and 0 orphan PNGs when `--strict-orphans` is passed).
 *   5. Zero unbuilt desktop arch links (`linux_arm64.AppImage`, `macos_x64.dmg`, `windows_arm64_setup.exe`, etc.) in `site/index.html` & `site/app.js`.
 *   6. 100% EN <-> RU key parity in `site/app.js` `I18N`.
 *
 * Usage:
 *   node scripts/check_site_sync.mjs [--strict-orphans]
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { checkSiteDemoSync, readSimVersion } from './sync_site_demo.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

const MAX_SHOT_BYTES = 512 * 1024;
const FORBIDDEN_UNBUILT_PATTERNS = [
  'linux_arm64.AppImage',
  'linux_arm64.deb',
  'linux_aarch64.rpm',
  'macos_x64.dmg',
  'macos_x64.zip',
  'windows_arm64_setup.exe',
  'data-card-arch="linux:arm64"',
  'data-card-arch="darwin:x64"',
  'data-card-arch="windows:arm64"',
];

function extractAppJsI18nKeys(src, lang) {
  const i18nIdx = src.indexOf('var I18N = {');
  if (i18nIdx < 0) return null;
  const slice = src.slice(i18nIdx);
  const blockRe = new RegExp(`\\n    ${lang}\\s*:\\s*\\{([\\s\\S]*?)\\n    \\}`, 'm');
  const m = blockRe.exec(slice);
  if (!m) return null;
  const keys = new Set();
  for (const km of m[1].matchAll(/'([a-zA-Z0-9._-]+)'\s*:/g)) {
    keys.add(km[1]);
  }
  return keys;
}

export function runSiteSyncCheck(opts = {}) {
  const root = opts.root || repoRoot;
  const strictOrphans = Boolean(opts.strictOrphans);
  const errors = [];

  const simVersion = readSimVersion(root);
  const expectedTag = `v${simVersion}`;

  // 1. Byte-identical icons.svg and favicon.svg
  const webuiIconsPath = path.join(root, 'internal/webui/assets/icons.svg');
  const siteIconsPath = path.join(root, 'site/assets/icons.svg');
  const webuiFaviconPath = path.join(root, 'internal/webui/assets/favicon.svg');
  const siteFaviconPath = path.join(root, 'site/assets/favicon.svg');

  const webuiIconsBuf = fs.readFileSync(webuiIconsPath);
  const siteIconsBuf = fs.readFileSync(siteIconsPath);
  if (!webuiIconsBuf.equals(siteIconsBuf)) {
    errors.push('[icons-parity] site/assets/icons.svg is not byte-identical to internal/webui/assets/icons.svg');
  }

  const webuiFaviconBuf = fs.readFileSync(webuiFaviconPath);
  const siteFaviconBuf = fs.readFileSync(siteFaviconPath);
  if (!webuiFaviconBuf.equals(siteFaviconBuf)) {
    errors.push('[favicon-parity] site/assets/favicon.svg is not byte-identical to internal/webui/assets/favicon.svg');
  }

  // Verify every referenced icon symbol in site/{index,404,privacy}.html and site/app.js exists
  const definedSymbols = new Set();
  const siteIconsStr = siteIconsBuf.toString('utf8');
  for (const m of siteIconsStr.matchAll(/<symbol\s+[^>]*id="(i-[a-zA-Z0-9_-]+)"/g)) {
    definedSymbols.add(m[1]);
  }

  const siteScanFiles = [
    'site/index.html',
    'site/404.html',
    'site/privacy.html',
    'site/app.js',
  ];
  for (const rel of siteScanFiles) {
    const abs = path.join(root, rel);
    const txt = fs.readFileSync(abs, 'utf8');
    for (const m of txt.matchAll(/icons\.svg#(i-[a-zA-Z0-9_-]+)/g)) {
      if (!definedSymbols.has(m[1])) {
        errors.push(`[missing-icon] ${rel} references undefined symbol #${m[1]}`);
      }
    }
  }

  // 2. Version parity across site/app.js, site/index.html, site/demo/demo_boot.js
  const indexHtml = fs.readFileSync(path.join(root, 'site/index.html'), 'utf8');
  const appJs = fs.readFileSync(path.join(root, 'site/app.js'), 'utf8');
  const demoBootJs = fs.readFileSync(path.join(root, 'site/demo/demo_boot.js'), 'utf8');

  const defaultTagMatch = /DEFAULT_TAG\s*=\s*'([^']+)'/.exec(appJs);
  if (!defaultTagMatch || defaultTagMatch[1] !== expectedTag) {
    errors.push(`[version] site/app.js DEFAULT_TAG=${defaultTagMatch?.[1] || 'missing'} != ${expectedTag}`);
  }

  const swVerMatch = /"softwareVersion"\s*:\s*"([^"]+)"/.exec(indexHtml);
  if (!swVerMatch || swVerMatch[1] !== simVersion) {
    errors.push(`[version] site/index.html softwareVersion=${swVerMatch?.[1] || 'missing'} != ${simVersion}`);
  }

  const navPillMatch = /id="nav-version-pill">([^<]+)</.exec(indexHtml);
  if (!navPillMatch || navPillMatch[1] !== expectedTag) {
    errors.push(`[version] site/index.html #nav-version-pill=${navPillMatch?.[1] || 'missing'} != ${expectedTag}`);
  }

  const footerPillMatch = /id="footer-version-pill">([^<]+)</.exec(indexHtml);
  if (!footerPillMatch || footerPillMatch[1] !== expectedTag) {
    errors.push(`[version] site/index.html #footer-version-pill=${footerPillMatch?.[1] || 'missing'} != ${expectedTag}`);
  }

  if (!demoBootJs.includes(expectedTag)) {
    errors.push(`[version] site/demo/demo_boot.js does not reference ${expectedTag}`);
  }

  // 3. Zero-drift WASM browser demo check
  const demoSync = checkSiteDemoSync(root);
  if (!demoSync.ok) {
    errors.push(`[demo-sync] ${demoSync.reason}`);
  }

  // 4. Screenshot existence & <= 512 KiB size budget
  const readmePath = path.join(root, 'README.md');
  const readmeMd = fs.existsSync(readmePath) ? fs.readFileSync(readmePath, 'utf8') : '';
  const referencedShots = new Set();
  for (const txt of [indexHtml, appJs, readmeMd]) {
    for (const m of txt.matchAll(/assets\/shots\/([a-zA-Z0-9._-]+\.png)/g)) {
      referencedShots.add(m[1]);
    }
  }
  const shotsDir = path.join(root, 'site/assets/shots');
  for (const shot of [...referencedShots].sort()) {
    const absShot = path.join(shotsDir, shot);
    if (!fs.existsSync(absShot)) {
      errors.push(`[missing-shot] Referenced screenshot not found: site/assets/shots/${shot}`);
      continue;
    }
    const st = fs.statSync(absShot);
    if (st.size > MAX_SHOT_BYTES) {
      errors.push(`[oversized-shot] site/assets/shots/${shot} is ${st.size} bytes (> ${MAX_SHOT_BYTES} bytes)`);
    }
  }

  const orphanShots = [];
  if (strictOrphans && fs.existsSync(shotsDir)) {
    for (const name of fs.readdirSync(shotsDir).sort()) {
      if (name.endsWith('.png') && !referencedShots.has(name)) {
        orphanShots.push(name);
        errors.push(`[orphan-shot] Unreferenced PNG in site/assets/shots/${name}`);
      }
    }
  }

  // 5. Zero unbuilt desktop architecture links
  for (const [rel, txt] of [['site/index.html', indexHtml], ['site/app.js', appJs]]) {
    for (const pat of FORBIDDEN_UNBUILT_PATTERNS) {
      if (txt.includes(pat)) {
        errors.push(`[unbuilt-desktop-arch] Forbidden unbuilt desktop arch reference "${pat}" in ${rel}`);
      }
    }
  }

  // 6. EN <-> RU I18N key parity in site/app.js
  const enKeys = extractAppJsI18nKeys(appJs, 'en');
  const ruKeys = extractAppJsI18nKeys(appJs, 'ru');
  if (!enKeys || !ruKeys) {
    errors.push('[i18n] Could not parse I18N en/ru blocks in site/app.js');
  } else {
    for (const k of [...enKeys].sort()) {
      if (!ruKeys.has(k)) errors.push(`[i18n] site/app.js I18N.ru missing key "${k}"`);
    }
    for (const k of [...ruKeys].sort()) {
      if (!enKeys.has(k)) errors.push(`[i18n] site/app.js I18N.en missing key "${k}"`);
    }
  }

  return {
    ok: errors.length === 0,
    errors,
    stats: {
      simVersion,
      expectedTag,
      definedIcons: definedSymbols.size,
      referencedShots: referencedShots.size,
      orphanShots: orphanShots.length,
      i18nKeys: enKeys ? enKeys.size : 0,
    },
  };
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const strictOrphans = process.argv.includes('--strict-orphans');
  const res = runSiteSyncCheck({ strictOrphans });
  if (!res.ok) {
    console.error(`FAIL: Birthseed Promo Site Sync Gate found ${res.errors.length} violation(s):`);
    for (const e of res.errors) {
      console.error(`  - ${e}`);
    }
    process.exit(1);
  }
  console.log(
    `PASS: Promo site & WASM demo synced (version=${res.stats.expectedTag}, ` +
      `icons=${res.stats.definedIcons} byte-identical, shots=${res.stats.referencedShots} <= 512 KiB, ` +
      `i18n_keys=${res.stats.i18nKeys} EN<->RU parity, 0 unbuilt desktop arches, 0 demo drift).`,
  );
}
