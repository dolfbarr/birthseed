#!/usr/bin/env node
/**
 * Birthseed Automated Design-System Gate (UP-19 / UP-38 / UP-56)
 *
 * Zero-dependency Node ESM validator & codebase drift scanner.
 *
 * Modes:
 *   node scripts/check_design_system.mjs           # Strict CI mode (fails on schema, WCAG, OR codebase violations)
 *   node scripts/check_design_system.mjs --report  # Baseline report mode (fails ONLY on tokens.json schema/WCAG errors; prints full codebase violation baseline)
 *   node scripts/check_design_system.mjs --json    # Emit machine-readable JSON report (can be combined with --report)
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

const TOKENS_PATH = path.join(repoRoot, 'design/tokens.json');
const STYLES_PATH = path.join(repoRoot, 'internal/webui/assets/styles.css');
const INDEX_PATH = path.join(repoRoot, 'internal/webui/assets/index.html');
const JS_DIR = path.join(repoRoot, 'internal/webui/assets/js');

const REQUIRED_THEMES = [
  'light',
  'obsidian',
  'warm-sepia',
  'midnight-slate',
  'okabe-ito',
  'high_contrast',
];

const REQUIRED_THEME_TOKENS = [
  'canvas',
  'surface',
  'surface-2',
  'surface-3',
  'chrome',
  'border',
  'border-control',
  'text',
  'muted',
  'muted-2',
  'accent',
  'accent-hover',
  'secondary',
  'brand-bg',
  'brand-fg',
  'positive',
  'positive-bg',
  'positive-border',
  'negative',
  'negative-bg',
  'negative-border',
  'warning',
  'warning-bg',
  'warning-border',
  'critical-bg',
  'critical-fg',
  'selected-bg',
  'selected-fg',
  'focus-ring',
  'stress-calm',
  'stress-warn',
  'stress-crit',
  'chart-1',
  'chart-2',
  'chart-3',
  'chart-4',
  'chart-5',
  'chart-6',
  'chart-7',
  'chart-8',
];

const CHRONICLE_CELL_KEYS = [
  'positive.milestone', 'positive.notable', 'positive.routine',
  'negative.milestone', 'negative.notable', 'negative.routine',
  'warning.milestone', 'warning.notable', 'warning.routine',
  'neutral.milestone', 'neutral.notable', 'neutral.routine',
];

// --- Color & WCAG 2.1 Math ---

function parseColor(raw) {
  if (typeof raw !== 'string') return null;
  const s = raw.trim();
  const hexMatch = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.exec(s);
  if (hexMatch) {
    let h = hexMatch[1];
    if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
    return {
      r: parseInt(h.slice(0, 2), 16),
      g: parseInt(h.slice(2, 4), 16),
      b: parseInt(h.slice(4, 6), 16),
      a: 1,
    };
  }
  const rgbaMatch = /^rgba?\(\s*([0-9.]+)\s*,\s*([0-9.]+)\s*,\s*([0-9.]+)(?:\s*,\s*([0-9.]+))?\s*\)$/.exec(s);
  if (rgbaMatch) {
    return {
      r: Number(rgbaMatch[1]),
      g: Number(rgbaMatch[2]),
      b: Number(rgbaMatch[3]),
      a: rgbaMatch[4] !== undefined ? Number(rgbaMatch[4]) : 1,
    };
  }
  return null;
}

function compositeOver(fg, bg) {
  const a = Math.max(0, Math.min(1, fg.a));
  return {
    r: fg.r * a + bg.r * (1 - a),
    g: fg.g * a + bg.g * (1 - a),
    b: fg.b * a + bg.b * (1 - a),
    a: 1,
  };
}

function relativeLuminance(rgb) {
  const toLin = (v) => {
    const c = v / 255;
    return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
  };
  return 0.2126 * toLin(rgb.r) + 0.7152 * toLin(rgb.g) + 0.0722 * toLin(rgb.b);
}

function contrastRatio(fgRaw, bgRaw, baseBgRaw = null) {
  let fg = parseColor(fgRaw);
  let bg = parseColor(bgRaw);
  if (!fg || !bg) return null;
  if (bg.a < 1) {
    const base = parseColor(baseBgRaw);
    if (!base) return null;
    bg = compositeOver(bg, base);
  }
  if (fg.a < 1) {
    fg = compositeOver(fg, bg);
  }
  const l1 = relativeLuminance(fg);
  const l2 = relativeLuminance(bg);
  const hi = Math.max(l1, l2);
  const lo = Math.min(l1, l2);
  return (hi + 0.05) / (lo + 0.05);
}

// --- Pillar 1: Validate design/tokens.json ---

function validateTokensFile(tokensPath) {
  const errors = [];
  const wcagSummary = [];

  if (!fs.existsSync(tokensPath)) {
    return { errors: [`Missing canonical token file: ${path.relative(repoRoot, tokensPath)}`], wcagSummary };
  }

  let data;
  try {
    data = JSON.parse(fs.readFileSync(tokensPath, 'utf8'));
  } catch (err) {
    return { errors: [`Invalid JSON in design/tokens.json: ${err.message}`], wcagSummary };
  }

  const requiredTop = [
    'meta', 'themes', 'typography', 'spacing', 'radii',
    'zIndex', 'modals', 'controls', 'unlockDot', 'icons', 'chronicleMatrix',
  ];
  for (const key of requiredTop) {
    if (!data[key] || typeof data[key] !== 'object') {
      errors.push(`tokens.json missing required top-level section "${key}"`);
    }
  }

  // Validate z-index uniqueness
  if (data.zIndex && typeof data.zIndex === 'object') {
    const seenZ = new Map();
    for (const [k, v] of Object.entries(data.zIndex)) {
      if (typeof v !== 'number' || !Number.isFinite(v)) {
        errors.push(`zIndex.${k} must be a finite number`);
        continue;
      }
      if (seenZ.has(v)) {
        errors.push(`zIndex collision in tokens.json: "${k}" and "${seenZ.get(v)}" both use ${v}`);
      }
      seenZ.set(v, k);
    }
    if (data.zIndex.toast === data.zIndex.tutorial) {
      errors.push('zIndex.toast must not collide with zIndex.tutorial');
    }
  }

  // Validate 12-cell Chronicle Matrix
  if (data.chronicleMatrix && data.chronicleMatrix.cells) {
    for (const cellKey of CHRONICLE_CELL_KEYS) {
      const cell = data.chronicleMatrix.cells[cellKey];
      if (!cell) {
        errors.push(`chronicleMatrix.cells missing "${cellKey}"`);
        continue;
      }
      for (const field of ['railWidth', 'railColor', 'bg', 'border', 'icon', 'tuiRail']) {
        if (typeof cell[field] !== 'string' || !cell[field]) {
          errors.push(`chronicleMatrix.cells["${cellKey}"] missing "${field}"`);
        }
      }
    }
  } else {
    errors.push('chronicleMatrix.cells missing');
  }

  // Validate controls metrics (UP-01, UP-38, UP-57, UP-70)
  const selPadRight = Number.parseInt(data.controls?.select?.paddingRight || '0', 10);
  if (selPadRight < 28) {
    errors.push(`controls.select.paddingRight must be >= 28px for chevron clearance (got ${selPadRight}px)`);
  }
  if (data.icons?.strokeWidth !== 1.5) {
    errors.push(`icons.strokeWidth must be 1.5 (got ${data.icons?.strokeWidth})`);
  }
  if (!data.modals?.presets?.settings?.fixedHeightAcrossTabs) {
    errors.push('modals.presets.settings.fixedHeightAcrossTabs must be true (UP-70)');
  }
  if (data.unlockDot?.size !== '6px' || data.unlockDot?.color !== 'var(--positive)') {
    errors.push('unlockDot must specify size "6px" and color "var(--positive)" (UP-46)');
  }

  // Validate all 6 canonical themes + optional accessibilityLightVariants
  const allThemeSets = [];
  for (const name of REQUIRED_THEMES) {
    if (!data.themes || !data.themes[name]) {
      errors.push(`themes missing required theme "${name}"`);
    } else {
      allThemeSets.push([name, data.themes[name]]);
    }
  }
  if (data.accessibilityLightVariants && typeof data.accessibilityLightVariants === 'object') {
    for (const [name, theme] of Object.entries(data.accessibilityLightVariants)) {
      allThemeSets.push([name, theme]);
    }
  }

  for (const [themeName, theme] of allThemeSets) {
    const t = theme.tokens || {};
    for (const tok of REQUIRED_THEME_TOKENS) {
      if (typeof t[tok] !== 'string' || !t[tok].trim()) {
        errors.push(`theme "${themeName}" missing token "${tok}"`);
      }
    }

    // Polarity / Light-hex-in-Dark guard
    const canvasRgb = parseColor(t.canvas);
    const surfaceRgb = parseColor(t.surface);
    const textRgb = parseColor(t.text);
    if (canvasRgb && surfaceRgb && textRgb) {
      const cLum = relativeLuminance(canvasRgb);
      const sLum = relativeLuminance(surfaceRgb);
      const tLum = relativeLuminance(textRgb);
      if (theme.polarity === 'dark') {
        if (cLum > 0.15 || sLum > 0.15) {
          errors.push(`theme "${themeName}" (dark) has light surface/canvas luminance (canvas=${cLum.toFixed(3)}, surface=${sLum.toFixed(3)})`);
        }
        if (tLum < 0.65) {
          errors.push(`theme "${themeName}" (dark) has dark ink luminance (text=${tLum.toFixed(3)})`);
        }
      } else if (theme.polarity === 'light') {
        if (cLum < 0.70 || sLum < 0.70) {
          errors.push(`theme "${themeName}" (light) has dark surface/canvas luminance (canvas=${cLum.toFixed(3)}, surface=${sLum.toFixed(3)})`);
        }
        if (tLum > 0.15) {
          errors.push(`theme "${themeName}" (light) has light ink luminance (text=${tLum.toFixed(3)})`);
        }
      } else {
        errors.push(`theme "${themeName}" has invalid polarity "${theme.polarity}"`);
      }
    }

    // Distinct chart-1..8 and accent !== chart-1
    const chartSeen = new Map();
    for (let i = 1; i <= 8; i++) {
      const k = `chart-${i}`;
      const val = String(t[k] || '').toLowerCase();
      if (chartSeen.has(val)) {
        errors.push(`theme "${themeName}" duplicate chart color: ${k} === ${chartSeen.get(val)} (${val})`);
      }
      chartSeen.set(val, k);
    }
    if (String(t.accent || '').toLowerCase() === String(t['chart-1'] || '').toLowerCase()) {
      errors.push(`theme "${themeName}" collides --accent with --chart-1 (${t.accent})`);
    }

    // WCAG 2.1 contrast assertions
    const minText = theme.wcagTarget === 'AAA' ? 7.0 : 4.5;
    const minUi = 3.0;

    const textPairs = [
      ['text', 'canvas', minText],
      ['text', 'surface', minText],
      ['text', 'surface-2', minText],
      ['muted', 'canvas', minText],
      ['muted', 'surface', minText],
      ['muted-2', 'surface', minText],
      ['accent', 'surface', minText],
      ['secondary', 'surface', minText],
      ['brand-fg', 'brand-bg', minText],
      ['positive', 'surface', minText],
      ['positive', 'positive-bg', minText],
      ['negative', 'surface', minText],
      ['negative', 'negative-bg', minText],
      ['warning', 'surface', minText],
      ['warning', 'warning-bg', minText],
      ['critical-fg', 'critical-bg', minText],
      ['selected-fg', 'selected-bg', minText],
    ];

    const uiPairs = [
      ['border-control', 'surface', minUi],
      ['focus-ring', 'surface', minUi],
      ['stress-calm', 'surface-3', minUi],
      ['stress-warn', 'surface-3', minUi],
      ['stress-crit', 'surface-3', minUi],
      ['positive', 'surface', minUi],
    ];

    let minObservedText = Infinity;
    let minObservedUi = Infinity;
    let themeFailCount = 0;

    for (const [fgKey, bgKey, threshold] of textPairs) {
      const ratio = contrastRatio(t[fgKey], t[bgKey], t.surface);
      if (ratio === null) {
        errors.push(`theme "${themeName}" unparseable color pair ${fgKey} (${t[fgKey]}) on ${bgKey} (${t[bgKey]})`);
        themeFailCount++;
        continue;
      }
      if (ratio < minObservedText) minObservedText = ratio;
      if (ratio < threshold) {
        errors.push(`theme "${themeName}" WCAG text contrast fail: ${fgKey} (${t[fgKey]}) on ${bgKey} (${t[bgKey]}) = ${ratio.toFixed(2)}:1 < ${threshold}:1`);
        themeFailCount++;
      }
    }

    for (const [fgKey, bgKey, threshold] of uiPairs) {
      const ratio = contrastRatio(t[fgKey], t[bgKey], t.surface);
      if (ratio === null) {
        errors.push(`theme "${themeName}" unparseable UI color pair ${fgKey} on ${bgKey}`);
        themeFailCount++;
        continue;
      }
      if (ratio < minObservedUi) minObservedUi = ratio;
      if (ratio < threshold) {
        errors.push(`theme "${themeName}" WCAG UI contrast fail: ${fgKey} (${t[fgKey]}) on ${bgKey} (${t[bgKey]}) = ${ratio.toFixed(2)}:1 < ${threshold}:1`);
        themeFailCount++;
      }
    }

    wcagSummary.push({
      theme: themeName,
      polarity: theme.polarity,
      wcagTarget: theme.wcagTarget,
      minTextRatio: Number(minObservedText.toFixed(2)),
      minUiRatio: Number(minObservedUi.toFixed(2)),
      status: themeFailCount === 0 ? 'PASS' : 'FAIL',
    });
  }

  return { errors, wcagSummary, tokens: data };
}

// --- Pillar 3: Codebase Baseline Scanner ---

function scanStylesCss(stylesPath) {
  const findings = {
    hardcodedHexOutsideTheme: [],
    missingCssPrimitives: [],
    zIndexCollisions: [],
    missingSelectChevronPadding: false,
  };

  if (!fs.existsSync(stylesPath)) {
    return findings;
  }

  const src = fs.readFileSync(stylesPath, 'utf8');
  const lines = src.split('\n');

  let inThemeBlock = false;
  let braceDepth = 0;
  let currentSelector = '';
  const zIndexMap = new Map();

  for (let i = 0; i < lines.length; i++) {
    const lineNo = i + 1;
    const raw = lines[i];
    // Strip single-line block comments for cleaner detection
    const clean = raw.replace(/\/\*.*?\*\//g, '');
    const trimmed = clean.trim();

    if (!trimmed) continue;

    // Track entering theme block (:root or [data-theme="..."])
    if (braceDepth === 0 && (trimmed.startsWith(':root') || trimmed.includes('[data-theme='))) {
      inThemeBlock = true;
    }

    if (braceDepth === 0 && trimmed.includes('{')) {
      currentSelector = trimmed.split('{')[0].trim();
    } else if (braceDepth === 0 && !trimmed.includes(';') && !trimmed.startsWith('@') && !trimmed.startsWith('/*')) {
      currentSelector = trimmed;
    }

    // Count braces
    for (const ch of clean) {
      if (ch === '{') braceDepth++;
      else if (ch === '}') {
        braceDepth = Math.max(0, braceDepth - 1);
        if (braceDepth === 0) {
          inThemeBlock = false;
          currentSelector = '';
        }
      }
    }

    // 1. Hardcoded hex outside theme blocks (ignore CSS ID selectors like #btn-play before `{` or url(#...))
    if (!inThemeBlock && clean.includes(':')) {
      const propPart = clean.slice(clean.indexOf(':') + 1);
      const hexMatches = propPart.match(/#[0-9a-fA-F]{3,8}\b/g);
      if (hexMatches) {
        for (const hex of hexMatches) {
          findings.hardcodedHexOutsideTheme.push({
            file: 'internal/webui/assets/styles.css',
            line: lineNo,
            hex,
            snippet: trimmed.slice(0, 120),
          });
        }
      }
    }

    // 2. Z-index tracking
    const zMatch = /z-index\s*:\s*(\d+)/.exec(clean);
    if (zMatch) {
      const val = Number(zMatch[1]);
      if (!zIndexMap.has(val)) zIndexMap.set(val, []);
      zIndexMap.get(val).push({ selector: currentSelector || `line:${lineNo}`, line: lineNo });
    }
  }

  for (const [val, entries] of zIndexMap.entries()) {
    // Ignore local stacking contexts (z-index <= 10) unless identical global overlay layer (>= 100)
    if (val >= 100 && entries.length > 1) {
      findings.zIndexCollisions.push({
        zIndex: val,
        occurrences: entries,
      });
    }
  }

  // 3. Required CSS primitives / tokens check
  const requiredChecks = [
    { name: '.bar-fill.secondary', test: /\.bar-fill\.secondary\b/.test(src), ref: 'UP-25 / UP-31 invisible calm stress bar' },
    { name: '.unlock-dot', test: /\.unlock-dot\b/.test(src), ref: 'UP-46 newly unlocked green dot' },
    { name: '--warning-bg', test: /--warning-bg\s*:/.test(src), ref: 'UP-56 Chronicle warning surface token' },
    { name: '--warning-border', test: /--warning-border\s*:/.test(src), ref: 'UP-56 Chronicle warning border token' },
    { name: '--negative-border', test: /--negative-border\s*:/.test(src), ref: 'UP-56 Chronicle negative border token' },
    { name: 'select chevron right-padding (>=28px)', test: /select[^{]*\{[^}]*padding-right\s*:\s*(2[89]|3[0-9]|4[0-9])px/s.test(src), ref: 'UP-01 dropdown chevron clearance' },
  ];
  for (const chk of requiredChecks) {
    if (!chk.test) {
      findings.missingCssPrimitives.push({ item: chk.name, reason: chk.ref });
    }
  }

  return findings;
}

function scanJsAndHtml(indexPath, jsDir) {
  const hardcodedHexInJs = [];
  const inlineStylesStatic = [];
  const inlineStylesDynamic = [];
  const dingbatViolations = [];

  const files = [];
  if (fs.existsSync(indexPath)) files.push(indexPath);
  if (fs.existsSync(jsDir)) {
    for (const ent of fs.readdirSync(jsDir).sort()) {
      if (ent.endsWith('.js')) files.push(path.join(jsDir, ent));
    }
  }

  // Banned raw ASCII/Unicode UI dingbats (UP-38).
  // Deliberately excludes Russian guillemets «...», middle dot ·, ellipsis …, and JS syntax like (i) => or arr[i].
  const unicodeDingbatRegex = /[★☆✦◇✎♪▲▼►◄●○◆■□▪▫█░✓✔✕✖✗✘⚡⚠ℹ]/g;
  const standaloneGuillemetArrowRegex = /(?<!«[^»]*?)»/g;
  const htmlAsciiInfoBadgeRegex = /(?:>|['"`]\s*)(?:\[i\]|\(i\)|\[[?xX]\])(?:\s*<|\s*['"`])/g;

  for (const absPath of files) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const isJs = rel.endsWith('.js');
    const lines = fs.readFileSync(absPath, 'utf8').split('\n');

    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      const trimmed = line.trim();

      // Skip pure comment lines
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*') || trimmed.startsWith('<!--')) {
        continue;
      }

      // 1. Hardcoded hex colors in JS
      if (isJs) {
        // Match hex inside string literals / template literals, skipping #id selectors & URL fragments like icons.svg#i-play
        const hexRe = /(['"`])([^'"`]*?)#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})\b/g;
        let m;
        // Simpler & more accurate: find all #RGB/#RRGGBB preceded by quote, space, colon, comma, or `(` (not word char or `=` or `svg`)
        const strictHexRe = /(?:^|[\s:'"`,(])(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3})(?![0-9a-fA-F_-])/g;
        while ((m = strictHexRe.exec(line)) !== null) {
          const hex = m[1];
          // Exclude common HTML id prefixes that happen to be 3/6 hex chars (none like #abc/#def usually, but guard `#btn`, etc. already excluded by regex)
          hardcodedHexInJs.push({
            file: rel,
            line: lineNo,
            hex,
            snippet: trimmed.slice(0, 120),
          });
        }
      }

      // 2. Inline style= attributes (negative lookbehind avoids data-*-style="...")
      const styleRe = /(?<![\w-])style\s*=\s*"([^"]*)"/g;
      let sm;
      while ((sm = styleRe.exec(line)) !== null) {
        const val = sm[1].trim();
        // Dynamic runtime geometry/data bindings (progress bar width, cap tick left, waterfall bar offset, dynamic swatch bg)
        const isPureDynamic = /^(?:width|left|margin-left|background)\s*:\s*\$\{[^}]+\}(?:%|px)?(?:\s*;\s*(?:width|left|margin-left|background)\s*:\s*\$\{[^}]+\}(?:%|px)?)*;?$/.test(val);
        if (isPureDynamic) {
          inlineStylesDynamic.push({ file: rel, line: lineNo, value: val });
        } else {
          inlineStylesStatic.push({ file: rel, line: lineNo, value: val, snippet: trimmed.slice(0, 120) });
        }
      }

      // 3. Raw ASCII / Unicode UI dingbats (UP-38)
      const matchedGlyphs = [];
      const um = line.match(unicodeDingbatRegex);
      if (um) matchedGlyphs.push(...um);
      if (line.includes('»') && !line.includes('«')) {
        const gm = line.match(standaloneGuillemetArrowRegex);
        if (gm) matchedGlyphs.push(...gm);
      }
      const am = line.match(htmlAsciiInfoBadgeRegex);
      if (am) matchedGlyphs.push(...am.map((s) => s.trim()));
      if (matchedGlyphs.length > 0) {
        dingbatViolations.push({
          file: rel,
          line: lineNo,
          glyphs: [...new Set(matchedGlyphs)],
          snippet: trimmed.slice(0, 120),
        });
      }
    }
  }

  return {
    hardcodedHexInJs,
    inlineStylesStatic,
    inlineStylesDynamic,
    dingbatViolations,
  };
}

function main() {
  const argv = process.argv.slice(2);
  const reportOnly = argv.includes('--report');
  const jsonMode = argv.includes('--json');

  const tokenResult = validateTokensFile(TOKENS_PATH);
  const cssFindings = scanStylesCss(STYLES_PATH);
  const assetFindings = scanJsAndHtml(INDEX_PATH, JS_DIR);

  const codebaseViolationsTotal =
    cssFindings.hardcodedHexOutsideTheme.length +
    cssFindings.missingCssPrimitives.length +
    cssFindings.zIndexCollisions.length +
    assetFindings.hardcodedHexInJs.length +
    assetFindings.inlineStylesStatic.length +
    assetFindings.dingbatViolations.length;

  const summary = {
    mode: reportOnly ? 'report' : 'strict',
    tokensValidation: {
      status: tokenResult.errors.length === 0 ? 'PASS' : 'FAIL',
      errorCount: tokenResult.errors.length,
      errors: tokenResult.errors,
      wcagMatrix: tokenResult.wcagSummary,
    },
    codebaseBaseline: {
      totalViolations: codebaseViolationsTotal,
      cssHardcodedHexOutsideTheme: cssFindings.hardcodedHexOutsideTheme.length,
      cssMissingPrimitives: cssFindings.missingCssPrimitives.length,
      cssZIndexCollisions: cssFindings.zIndexCollisions.length,
      jsHardcodedHex: assetFindings.hardcodedHexInJs.length,
      inlineStyleViolations: assetFindings.inlineStylesStatic.length,
      inlineStyleDynamicInfo: assetFindings.inlineStylesDynamic.length,
      asciiUnicodeDingbats: assetFindings.dingbatViolations.length,
    },
    details: {
      cssHardcodedHexOutsideTheme: cssFindings.hardcodedHexOutsideTheme,
      cssMissingPrimitives: cssFindings.missingCssPrimitives,
      cssZIndexCollisions: cssFindings.zIndexCollisions,
      jsHardcodedHex: assetFindings.hardcodedHexInJs,
      inlineStyleViolations: assetFindings.inlineStylesStatic,
      asciiUnicodeDingbats: assetFindings.dingbatViolations,
    },
  };

  if (jsonMode) {
    console.log(JSON.stringify(summary, null, 2));
  } else {
    console.log('=== Birthseed Design-System Gate (UP-19 / UP-38 / UP-56) ===');
    console.log(`Mode: ${reportOnly ? 'REPORT (tokens strict, codebase baseline non-blocking)' : 'STRICT CI'}`);
    console.log('');
    console.log('1. Canonical Tokens & WCAG 2.1 Contrast (design/tokens.json)');
    console.log('   THEME                  POLARITY  TARGET  MIN_TEXT  MIN_UI  STATUS');
    console.log('   ' + '-'.repeat(66));
    for (const row of tokenResult.wcagSummary) {
      console.log(
        `   ${row.theme.padEnd(22)} ${row.polarity.padEnd(9)} ${row.wcagTarget.padEnd(7)} ` +
        `${(row.minTextRatio.toFixed(2) + ':1').padStart(8)}  ${(row.minUiRatio.toFixed(2) + ':1').padStart(6)}  ${row.status}`
      );
    }
    if (tokenResult.errors.length > 0) {
      console.log('');
      console.log(`   [FAIL] ${tokenResult.errors.length} token/WCAG error(s):`);
      for (const e of tokenResult.errors) console.log(`     - ${e}`);
    } else {
      console.log('   [PASS] Schema, polarity locks, distinct charts, z-index scale, 12-cell Chronicle matrix, and WCAG contrast verified.');
    }

    console.log('');
    console.log('2. WebUI Codebase Baseline Scan (Phase 4 burn-down target = 0)');
    console.log(`   - Hardcoded hex outside theme blocks (styles.css): ${cssFindings.hardcodedHexOutsideTheme.length}`);
    for (const f of cssFindings.hardcodedHexOutsideTheme) {
      console.log(`       ${f.file}:${f.line} [${f.hex}] ${f.snippet}`);
    }
    console.log(`   - Missing CSS primitives / tokens (styles.css):    ${cssFindings.missingCssPrimitives.length}`);
    for (const f of cssFindings.missingCssPrimitives) {
      console.log(`       ${f.item} (${f.reason})`);
    }
    console.log(`   - Z-index collisions (styles.css):                 ${cssFindings.zIndexCollisions.length}`);
    for (const f of cssFindings.zIndexCollisions) {
      const locs = f.occurrences.map((o) => `${o.selector}@L${o.line}`).join(', ');
      console.log(`       z-index: ${f.zIndex} -> ${locs}`);
    }
    console.log(`   - Hardcoded hex colors in JS (assets/js/*.js):     ${assetFindings.hardcodedHexInJs.length}`);
    const byFileHex = new Map();
    for (const f of assetFindings.hardcodedHexInJs) {
      byFileHex.set(f.file, (byFileHex.get(f.file) || 0) + 1);
    }
    for (const [file, count] of byFileHex.entries()) {
      console.log(`       ${file}: ${count} occurrence(s)`);
    }
    console.log(`   - Avoidable inline style= (index.html + js/*.js):  ${assetFindings.inlineStylesStatic.length} (plus ${assetFindings.inlineStylesDynamic.length} dynamic runtime bar/chart bindings)`);
    for (const f of assetFindings.inlineStylesStatic.slice(0, 12)) {
      console.log(`       ${f.file}:${f.line} style="${f.value}"`);
    }
    if (assetFindings.inlineStylesStatic.length > 12) {
      console.log(`       ... +${assetFindings.inlineStylesStatic.length - 12} more`);
    }
    console.log(`   - Raw ASCII/Unicode UI dingbats (UP-38):           ${assetFindings.dingbatViolations.length}`);
    for (const f of assetFindings.dingbatViolations) {
      console.log(`       ${f.file}:${f.line} [${f.glyphs.join(' ')}] ${f.snippet}`);
    }

    console.log('');
    console.log(`Total codebase baseline violations: ${codebaseViolationsTotal}`);
  }

  if (tokenResult.errors.length > 0) {
    process.exit(1);
  }
  if (!reportOnly && codebaseViolationsTotal > 0) {
    process.exit(1);
  }
}

main();
