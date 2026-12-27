#!/usr/bin/env node
/**
 * Birthseed Cross-Stack i18n Parity, Placeholder & Zero-Orphan Gate (ADR-0005 / v4.3.0)
 *
 * Enforces:
 * 1. 100% EN <-> RU key parity and {placeholder} parity across:
 *    - internal/webui/assets/js/i18n_ui.js (UI_DICT, ENUM_FALLBACKS)
 *    - internal/webui/assets/js/state.js (UI_COPY, THEME_LABELS)
 *    - desktop/electron/src/i18n.ts (ELECTRON_STRINGS)
 * 2. 100% 1:1 file parity (*_en.yaml <-> *_ru.yaml) and key parity across:
 *    - packs/core/locale/*.yaml
 *    - packs/modern-2026/locale/*.yaml
 * 3. Zero orphan keys in UI_DICT, UI_COPY, THEME_LABELS, and ELECTRON_STRINGS.
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { UI_DICT, ENUM_FALLBACKS } from '../internal/webui/assets/js/i18n_ui.js';
import { UI_COPY, THEME_LABELS, THEMES } from '../internal/webui/assets/js/state.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..');
const WEBUI_ASSETS_DIR = path.join(REPO_ROOT, 'internal', 'webui', 'assets');
const WEBUI_SRC_DIR = path.join(REPO_ROOT, 'internal', 'webui', 'src');
const ELECTRON_SRC_DIR = path.join(REPO_ROOT, 'desktop', 'electron', 'src');
const PACKS_DIRS = [
  path.join(REPO_ROOT, 'packs', 'core', 'locale'),
  path.join(REPO_ROOT, 'packs', 'modern-2026', 'locale'),
];

function extractPlaceholders(str) {
  return [...String(str).matchAll(/\{([a-zA-Z0-9_]+)\}/g)].map((m) => m[1]).sort();
}

function walkFiles(dir, ext) {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      out.push(...walkFiles(full, ext));
    } else if (ent.isFile() && ent.name.endsWith(ext)) {
      out.push(full);
    }
  }
  return out;
}

/**
 * Parses `ELECTRON_STRINGS` EN and RU maps from desktop/electron/src/i18n.ts without TS compilation.
 */
function parseElectronStrings(i18nTsPath) {
  const src = fs.readFileSync(i18nTsPath, 'utf8');
  const startIdx = src.indexOf('export const ELECTRON_STRINGS');
  if (startIdx < 0) {
    throw new Error('Could not find ELECTRON_STRINGS in desktop/electron/src/i18n.ts');
  }
  const blockStart = src.indexOf('{', src.indexOf('=', startIdx));
  let depth = 0;
  let blockEnd = -1;
  let inSingle = false;
  let inDouble = false;
  let escaped = false;
  for (let i = blockStart; i < src.length; i++) {
    const ch = src[i];
    if (escaped) {
      escaped = false;
      continue;
    }
    if (ch === '\\') {
      escaped = true;
      continue;
    }
    if (!inDouble && ch === "'") inSingle = !inSingle;
    else if (!inSingle && ch === '"') inDouble = !inDouble;
    if (inSingle || inDouble) continue;
    if (ch === '{') depth++;
    else if (ch === '}') {
      depth--;
      if (depth === 0) {
        blockEnd = i;
        break;
      }
    }
  }
  if (blockEnd < 0) {
    throw new Error('Unbalanced braces in ELECTRON_STRINGS');
  }
  const body = src.slice(blockStart + 1, blockEnd);

  const extractLangBlock = (lang) => {
    const re = new RegExp(`\\b${lang}\\s*:\\s*\\{`);
    const m = re.exec(body);
    if (!m) throw new Error(`Missing "${lang}" block in ELECTRON_STRINGS`);
    const open = m.index + m[0].length - 1;
    let d = 0;
    let s = false;
    let dq = false;
    let esc = false;
    let close = -1;
    for (let i = open; i < body.length; i++) {
      const ch = body[i];
      if (esc) { esc = false; continue; }
      if (ch === '\\') { esc = true; continue; }
      if (!dq && ch === "'") s = !s;
      else if (!s && ch === '"') dq = !dq;
      if (s || dq) continue;
      if (ch === '{') d++;
      else if (ch === '}') {
        d--;
        if (d === 0) { close = i; break; }
      }
    }
    const inner = body.slice(open + 1, close);
    const map = {};
    const entryRe = /([A-Za-z0-9_]+)\s*:\s*\n?\s*'((?:\\.|[^'\\])*)'/g;
    let em;
    while ((em = entryRe.exec(inner)) !== null) {
      map[em[1]] = em[2].replace(/\\n/g, '\n').replace(/\\'/g, "'");
    }
    return map;
  };

  return {
    en: extractLangBlock('en'),
    ru: extractLangBlock('ru'),
  };
}

/**
 * Extracts top-level keys under `strings:` in Birthseed locale YAML files.
 */
function parsePackLocaleYamlKeys(filePath) {
  const lines = fs.readFileSync(filePath, 'utf8').split(/\r?\n/);
  const keys = new Set();
  let inStrings = false;
  for (const line of lines) {
    if (/^strings\s*:\s*(?:#.*)?$/.test(line)) {
      inStrings = true;
      continue;
    }
    if (inStrings && /^\S/.test(line) && !/^\s*#/.test(line)) {
      inStrings = false;
    }
    if (!inStrings) continue;
    const m = /^  ([A-Za-z0-9_.-]+)\s*:\s*(?:#.*)?$/.exec(line);
    if (m) {
      keys.add(m[1]);
    }
  }
  return keys;
}

function checkDictParity(name, dict, errors) {
  const en = dict.en || {};
  const ru = dict.ru || {};
  const enKeys = Object.keys(en).sort();
  const ruKeys = Object.keys(ru).sort();
  for (const k of enKeys) {
    if (!Object.hasOwn(ru, k)) {
      errors.push(`[parity] ${name}.ru missing key "${k}"`);
      continue;
    }
    const enPh = extractPlaceholders(en[k]);
    const ruPh = extractPlaceholders(ru[k]);
    if (JSON.stringify(enPh) !== JSON.stringify(ruPh)) {
      errors.push(`[placeholders] ${name}[${k}] mismatch: en={${enPh.join(',')}} vs ru={${ruPh.join(',')}}`);
    }
  }
  for (const k of ruKeys) {
    if (!Object.hasOwn(en, k)) {
      errors.push(`[parity] ${name}.en missing key "${k}"`);
    }
  }
}

export function runI18nParityAudit() {
  const errors = [];
  const stats = {
    uiDictKeys: Object.keys(UI_DICT.en).length,
    uiCopyKeys: Object.keys(UI_COPY.en).length,
    themeLabelKeys: Object.keys(THEME_LABELS.en).length,
    enumFallbackKeys: Object.keys(ENUM_FALLBACKS.en).length,
    electronKeys: 0,
    packFilePairs: 0,
    packTotalKeys: 0,
  };

  // 1. Key & placeholder parity across JS dicts
  checkDictParity('UI_DICT', UI_DICT, errors);
  checkDictParity('UI_COPY', UI_COPY, errors);
  checkDictParity('THEME_LABELS', THEME_LABELS, errors);
  checkDictParity('ENUM_FALLBACKS', ENUM_FALLBACKS, errors);

  // 2. Key & placeholder parity for Electron i18n.ts
  const electronI18nPath = path.join(ELECTRON_SRC_DIR, 'i18n.ts');
  const electronStrings = parseElectronStrings(electronI18nPath);
  stats.electronKeys = Object.keys(electronStrings.en).length;
  checkDictParity('ELECTRON_STRINGS', electronStrings, errors);

  // 3. 1:1 file & key parity across packs/{core,modern-2026}/locale/*.yaml
  for (const localeDir of PACKS_DIRS) {
    const relDir = path.relative(REPO_ROOT, localeDir);
    const files = fs.readdirSync(localeDir).filter((f) => f.endsWith('.yaml')).sort();
    const enFiles = new Map();
    const ruFiles = new Map();
    for (const f of files) {
      if (f === 'en.yaml') enFiles.set('__base__', f);
      else if (f === 'ru.yaml') ruFiles.set('__base__', f);
      else if (f.endsWith('_en.yaml')) enFiles.set(f.slice(0, -'_en.yaml'.length), f);
      else if (f.endsWith('_ru.yaml')) ruFiles.set(f.slice(0, -'_ru.yaml'.length), f);
      else errors.push(`[pack-locale] unexpected non-en/ru filename in ${relDir}: ${f}`);
    }
    const allBases = new Set([...enFiles.keys(), ...ruFiles.keys()]);
    for (const base of [...allBases].sort()) {
      const enFile = enFiles.get(base);
      const ruFile = ruFiles.get(base);
      if (!enFile) {
        errors.push(`[pack-locale] ${relDir}/${ruFile} missing EN pair`);
        continue;
      }
      if (!ruFile) {
        errors.push(`[pack-locale] ${relDir}/${enFile} missing RU pair`);
        continue;
      }
      stats.packFilePairs++;
      const enKeys = parsePackLocaleYamlKeys(path.join(localeDir, enFile));
      const ruKeys = parsePackLocaleYamlKeys(path.join(localeDir, ruFile));
      stats.packTotalKeys += enKeys.size;
      for (const k of [...enKeys].sort()) {
        if (!ruKeys.has(k)) {
          errors.push(`[pack-locale] ${relDir}/${ruFile} missing key "${k}" from ${enFile}`);
        }
      }
      for (const k of [...ruKeys].sort()) {
        if (!enKeys.has(k)) {
          errors.push(`[pack-locale] ${relDir}/${enFile} missing key "${k}" from ${ruFile}`);
        }
      }
    }
  }

  // 4. Zero-orphan audit for UI_DICT (scans authoritative TS sources in internal/webui/src/)
  const indexHtml = fs.readFileSync(path.join(WEBUI_ASSETS_DIR, 'index.html'), 'utf8');
  const webuiSrcFiles = walkFiles(WEBUI_SRC_DIR, '.ts').filter((f) => !f.endsWith('.d.ts'));
  const webuiUsageCorpus = [
    indexHtml,
    ...webuiSrcFiles
      .filter((f) => path.basename(f) !== 'i18n_ui.ts')
      .map((f) => fs.readFileSync(f, 'utf8')),
  ].join('\n');
  // Include helper functions below ENUM_FALLBACKS in i18n_ui.ts (e.g. infoTip references tip.*)
  const i18nUiSrc = fs.readFileSync(path.join(WEBUI_SRC_DIR, 'i18n_ui.ts'), 'utf8');
  const i18nHelpersIdx = i18nUiSrc.indexOf('export function t(');
  const fullWebuiCorpus = webuiUsageCorpus + '\n' + (i18nHelpersIdx >= 0 ? i18nUiSrc.slice(i18nHelpersIdx) : '');

  const isKeyReferencedInWebUI = (key) => {
    if (fullWebuiCorpus.includes(`'${key}'`) || fullWebuiCorpus.includes(`"${key}"`)) {
      return true;
    }
    // Dynamic prefix patterns backed by real code templates:
    // focus.{early.|youth.}{hint.}<mode>
    if (key.startsWith('focus.')) {
      const mode = key.split('.').pop();
      return fullWebuiCorpus.includes(`'${mode}'`) || fullWebuiCorpus.includes(`"${mode}"`) || fullWebuiCorpus.includes(`data-focus="${mode}"`);
    }
    // sub.<slug> (matched by data-sub="<slug>" or subtab slug strings)
    if (key.startsWith('sub.')) {
      const slug = key.slice('sub.'.length);
      if (fullWebuiCorpus.includes(`data-sub="${slug}"`) || fullWebuiCorpus.includes(`sub-${slug}`)) {
        return true;
      }
      if (slug.startsWith('planner_')) {
        const subSlug = slug.slice('planner_'.length);
        return fullWebuiCorpus.includes(`data-planner-sub="${subSlug}"`) || fullWebuiCorpus.includes(`'${subSlug}'`);
      }
      if (slug.startsWith('legacy_')) {
        const subSlug = slug.slice('legacy_'.length);
        return fullWebuiCorpus.includes(`data-legacy-sub="${subSlug}"`) || fullWebuiCorpus.includes(`'${subSlug}'`);
      }
      return false;
    }
    // story.filter_<cat>
    if (key.startsWith('story.filter_')) {
      const cat = key.slice('story.filter_'.length);
      return fullWebuiCorpus.includes(`'${cat}'`) || fullWebuiCorpus.includes(`"${cat}"`) || fullWebuiCorpus.includes(`data-filter="${cat}"`);
    }
    // map.impact_<metric>
    if (key.startsWith('map.impact_')) {
      const metric = key.slice('map.impact_'.length);
      return fullWebuiCorpus.includes(`map.impact_`) && (fullWebuiCorpus.includes(`'${metric}'`) || fullWebuiCorpus.includes(`"${metric}"`));
    }
    // tip.<slug>
    if (key.startsWith('tip.')) {
      return fullWebuiCorpus.includes(`'${key}'`) || fullWebuiCorpus.includes(`"${key}"`);
    }
    // shortcuts.<id>
    if (key.startsWith('shortcuts.')) {
      const slug = key.slice('shortcuts.'.length);
      return fullWebuiCorpus.includes(`'${key}'`) || fullWebuiCorpus.includes(`"${key}"`) || fullWebuiCorpus.includes(`'${slug}'`) || fullWebuiCorpus.includes(`"${slug}"`);
    }
    return false;
  };

  for (const key of Object.keys(UI_DICT.en).sort()) {
    if (!isKeyReferencedInWebUI(key)) {
      errors.push(`[orphan] UI_DICT key "${key}" has zero references in internal/webui/{assets/index.html,src/**/*.ts}`);
    }
  }

  // 5. Zero-orphan audit for UI_COPY
  const stateExcludedCorpus = webuiSrcFiles
    .filter((f) => path.basename(f) !== 'state.ts')
    .map((f) => fs.readFileSync(f, 'utf8'))
    .join('\n');
  for (const key of Object.keys(UI_COPY.en).sort()) {
    const used =
      stateExcludedCorpus.includes(`.${key}`) ||
      stateExcludedCorpus.includes(`'${key}'`) ||
      stateExcludedCorpus.includes(`"${key}"`);
    if (!used) {
      errors.push(`[orphan] UI_COPY key "${key}" has zero references in internal/webui/src/**/*.ts`);
    }
  }

  // 6. Zero-orphan audit for THEME_LABELS (every key must belong to THEMES)
  const themeSet = new Set(THEMES);
  for (const key of Object.keys(THEME_LABELS.en).sort()) {
    if (!themeSet.has(key)) {
      errors.push(`[orphan] THEME_LABELS key "${key}" is not present in THEMES`);
    }
  }
  for (const themeId of THEMES) {
    if (!Object.hasOwn(THEME_LABELS.en, themeId) || !Object.hasOwn(THEME_LABELS.ru, themeId)) {
      errors.push(`[parity] THEME_LABELS missing entry for theme "${themeId}"`);
    }
  }

  // 7. Zero-orphan audit for ELECTRON_STRINGS
  const electronUsageCorpus = walkFiles(ELECTRON_SRC_DIR, '.ts')
    .filter((f) => path.basename(f) !== 'i18n.ts')
    .map((f) => fs.readFileSync(f, 'utf8'))
    .join('\n');
  for (const key of Object.keys(electronStrings.en).sort()) {
    const used =
      electronUsageCorpus.includes(`.${key}`) ||
      electronUsageCorpus.includes(`'${key}'`) ||
      electronUsageCorpus.includes(`"${key}"`);
    if (!used) {
      errors.push(`[orphan] ELECTRON_STRINGS key "${key}" has zero references in desktop/electron/src/*.ts`);
    }
  }

  return { ok: errors.length === 0, errors, stats };
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  const result = runI18nParityAudit();
  if (!result.ok) {
    console.error(`FAIL: i18n parity & zero-orphan audit found ${result.errors.length} issue(s):`);
    for (const err of result.errors) {
      console.error(`  - ${err}`);
    }
    process.exit(1);
  }
  console.log(
    `PASS: 100% EN<->RU key & placeholder parity + 0 orphan keys ` +
      `(UI_DICT=${result.stats.uiDictKeys}, UI_COPY=${result.stats.uiCopyKeys}, ` +
      `THEME_LABELS=${result.stats.themeLabelKeys}, ENUM_FALLBACKS=${result.stats.enumFallbackKeys}, ` +
      `ELECTRON_STRINGS=${result.stats.electronKeys}, pack_pairs=${result.stats.packFilePairs}, ` +
      `pack_keys=${result.stats.packTotalKeys}).`,
  );
}
