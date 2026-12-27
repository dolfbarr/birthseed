#!/usr/bin/env node
/**
 * Birthseed Storybook 100% Component Coverage Gate
 *
 * Enforces that EVERY exported UI primitive, visual/SVG builder, HUD/shell renderer,
 * domain panel, and modal launcher across internal/webui/assets/js/{ui_kit,render_*}.js
 * has an active Storybook story under storybook/stories/**\/*.stories.js.
 *
 * Usage:
 *   node scripts/check_storybook_coverage.mjs
 *   node scripts/check_storybook_coverage.mjs --json
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');
const jsDir = path.join(repoRoot, 'internal/webui/assets/js');
const storiesDir = path.join(repoRoot, 'storybook/stories');

const TRACKED_MODULES = [
  'ui_kit.js',
  'render_viz.js',
  'render_hud.js',
  'render_panels.js',
  'render_money.js',
  'render_profile.js',
  'render_capital.js',
  'render_power.js',
  'render_launch.js',
  'render_tools.js',
  'render_center.js',
];

// Strictly non-rendering pure math/string/callback helpers (explicitly audited).
const NON_COMPONENT_ALLOWLIST = {
  'render_viz.js': new Set([
    'activeDisplayCurrencySymbol',
    'formatMapMetricLabel',
    'oklchToSRGBHex',
    'relativeLuminanceHex',
    'wcagContrastRatio',
  ]),
  'render_panels.js': new Set([
    'resolveTimelineRoot',
    'setNotificationHandlers',
  ]),
  'render_profile.js': new Set([
    'isMedicalSubscription',
  ]),
  'render_center.js': new Set([
    'localizeCareerTrack',
    'stripTUIBrackets',
    'canonicalLanguagesForCountry',
  ]),
};

function walkFiles(dir, suffix) {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      out.push(...walkFiles(full, suffix));
    } else if (entry.isFile() && entry.name.endsWith(suffix)) {
      out.push(full);
    }
  }
  return out.sort();
}

function extractExportedFunctions(filePath) {
  const src = fs.readFileSync(filePath, 'utf8');
  const names = [];
  const re = /^export\s+(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*\(/gm;
  let m;
  while ((m = re.exec(src)) !== null) {
    names.push(m[1]);
  }
  return names;
}

function parseStoryFile(filePath) {
  const src = fs.readFileSync(filePath, 'utf8');
  const rel = path.relative(repoRoot, filePath);
  const errors = [];

  if (!/export\s+default\s+\{[\s\S]*?\btitle\s*:/m.test(src)) {
    errors.push(`${rel}: missing 'export default { title: ... }'`);
  }
  if (!/\btags\s*:\s*\[[^\]]*['"]autodocs['"]/m.test(src)) {
    errors.push(`${rel}: missing "tags: ['autodocs']"`);
  }
  const namedStories = [...src.matchAll(/^export\s+const\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=/gm)].map((m) => m[1]);
  if (namedStories.length === 0) {
    errors.push(`${rel}: must export at least one named story`);
  }

  // Strip import statements to verify imported symbols are actually referenced in story code
  const bodyWithoutImports = src.replace(/^import[\s\S]*?from\s+['"][^'"]+['"];?\s*$/gm, '');

  const importedByModule = new Map();
  const importRe = /import\s+\{([\s\S]*?)\}\s+from\s+['"]([^'"]+)['"]/gm;
  let im;
  while ((im = importRe.exec(src)) !== null) {
    const rawList = im[1];
    const spec = im[2];
    const modName = path.basename(spec.split('?')[0]);
    if (!TRACKED_MODULES.includes(modName)) continue;

    const specs = rawList
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);

    for (const item of specs) {
      const aliasParts = item.split(/\s+as\s+/);
      const origName = aliasParts[0].trim();
      const localName = (aliasParts[1] || aliasParts[0]).trim();
      const usageRe = new RegExp(`\\b${localName.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\b`);
      if (usageRe.test(bodyWithoutImports)) {
        if (!importedByModule.has(modName)) importedByModule.set(modName, new Set());
        importedByModule.get(modName).add(origName);
      }
    }
  }

  const usesTokens = /design\/tokens\.json/.test(src);
  const usesIcons = /icons\.svg/.test(src);

  return { rel, errors, namedStories, importedByModule, usesTokens, usesIcons };
}

function main() {
  const jsonMode = process.argv.includes('--json');
  const storyFiles = walkFiles(storiesDir, '.stories.js');

  const globalCovered = new Map();
  const storyErrors = [];
  let totalStories = 0;
  let hasTokensStory = false;
  let hasIconsStory = false;

  for (const sf of storyFiles) {
    const parsed = parseStoryFile(sf);
    storyErrors.push(...parsed.errors);
    totalStories += parsed.namedStories.length;
    if (parsed.usesTokens) hasTokensStory = true;
    if (parsed.usesIcons) hasIconsStory = true;
    for (const [mod, set] of parsed.importedByModule.entries()) {
      if (!globalCovered.has(mod)) globalCovered.set(mod, new Set());
      for (const fn of set) globalCovered.get(mod).add(fn);
    }
  }

  const report = [];
  let totalRequired = 0;
  let totalCovered = 0;
  const missingAll = [];

  for (const mod of TRACKED_MODULES) {
    const modPath = path.join(jsDir, mod);
    const allow = NON_COMPONENT_ALLOWLIST[mod] || new Set();
    const exported = extractExportedFunctions(modPath).filter((fn) => !allow.has(fn));
    const covSet = globalCovered.get(mod) || new Set();
    const missing = exported.filter((fn) => !covSet.has(fn));
    const coveredCount = exported.length - missing.length;
    totalRequired += exported.length;
    totalCovered += coveredCount;
    for (const fn of missing) {
      missingAll.push(`${mod}:${fn}`);
    }
    report.push({
      module: mod,
      covered: coveredCount,
      total: exported.length,
      pct: exported.length ? Number(((coveredCount / exported.length) * 100).toFixed(1)) : 100,
      missing,
    });
  }

  const foundationsErrors = [];
  if (!hasTokensStory) foundationsErrors.push('Missing Foundations story importing design/tokens.json');
  if (!hasIconsStory) foundationsErrors.push('Missing Foundations story importing internal/webui/assets/icons.svg');

  const overallPct = totalRequired ? Number(((totalCovered / totalRequired) * 100).toFixed(1)) : 100;
  const ok =
    missingAll.length === 0 &&
    storyErrors.length === 0 &&
    foundationsErrors.length === 0 &&
    storyFiles.length > 0;

  if (jsonMode) {
    console.log(
      JSON.stringify(
        {
          ok,
          storyFiles: storyFiles.length,
          totalStories,
          totalCovered,
          totalRequired,
          overallPct,
          modules: report,
          storyErrors,
          foundationsErrors,
          missing: missingAll,
        },
        null,
        2,
      ),
    );
    process.exit(ok ? 0 : 1);
  }

  console.log('=== Birthseed Storybook 100% Component Coverage Gate ===');
  console.log(`Story files: ${storyFiles.length} | Named stories: ${totalStories}`);
  console.log('');
  console.log('MODULE                  COVERED   TOTAL   PCT     STATUS');
  console.log('--------------------------------------------------------');
  for (const row of report) {
    const st = row.missing.length === 0 ? 'PASS' : 'FAIL';
    console.log(
      `${row.module.padEnd(23)} ${String(row.covered).padStart(7)} ${String(row.total).padStart(7)} ${`${row.pct.toFixed(1)}%`.padStart(7)}   ${st}`,
    );
  }
  console.log('--------------------------------------------------------');
  console.log(
    `${'TOTAL'.padEnd(23)} ${String(totalCovered).padStart(7)} ${String(totalRequired).padStart(7)} ${`${overallPct.toFixed(1)}%`.padStart(7)}   ${ok ? 'PASS' : 'FAIL'}`,
  );

  if (foundationsErrors.length) {
    console.error('\nFoundations coverage errors:');
    for (const e of foundationsErrors) console.error(`  - ${e}`);
  }
  if (storyErrors.length) {
    console.error('\nStory structure errors:');
    for (const e of storyErrors) console.error(`  - ${e}`);
  }
  if (missingAll.length) {
    console.error(`\nUncovered WebUI components (${missingAll.length}):`);
    for (const m of missingAll) console.error(`  - ${m}`);
  }

  process.exit(ok ? 0 : 1);
}

main();
