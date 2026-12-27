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
const ICONS_PATH = path.join(repoRoot, 'internal/webui/assets/icons.svg');
const SRC_DIR = path.join(repoRoot, 'internal/webui/src');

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

    // Track entering theme block (:root, [data-theme="..."], or Tailwind v4 @layer theme / @layer properties / @property --tw-*)
    if (
      braceDepth === 0 &&
      (trimmed.startsWith(':root') ||
        trimmed.includes('[data-theme=') ||
        /^@layer\s+(?:theme|properties)\s*\{/.test(trimmed) ||
        /^@property\s+--tw-/.test(trimmed))
    ) {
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

  // 3. Required CSS primitives / tokens & typography invariants (CI Gate 1)
  const requiredChecks = [
    { name: '.bar-fill.secondary', test: /\.bar-fill\.secondary\b/.test(src), ref: 'UP-25 / UP-31 invisible calm stress bar' },
    { name: '.unlock-dot', test: /\.unlock-dot\b/.test(src), ref: 'UP-46 newly unlocked green dot' },
    { name: '--warning-bg', test: /--warning-bg\s*:/.test(src), ref: 'UP-56 Chronicle warning surface token' },
    { name: '--warning-border', test: /--warning-border\s*:/.test(src), ref: 'UP-56 Chronicle warning border token' },
    { name: '--negative-border', test: /--negative-border\s*:/.test(src), ref: 'UP-56 Chronicle negative border token' },
    { name: 'select chevron right-padding (>=28px)', test: /select[^{]*\{[^}]*padding-right\s*:\s*(2[89]|3[0-9]|4[0-9])px/s.test(src), ref: 'UP-01 dropdown chevron clearance' },
    { name: 'table.data-table th sans font (CI Gate 1)', test: /table\.data-table\s+th\s*\{[^}]*font-family\s*:\s*var\(--font-sans\)/s.test(src), ref: 'PT-23 non-monospace table headers' },
    { name: 'table.data-table th.num sans override (CI Gate 1)', test: /table\.data-table\s+th\.num\s*\{[^}]*font-family\s*:\s*var\(--font-sans\)/s.test(src), ref: 'PT-23 non-monospace numeric table headers' },
    { name: 'table.data-table td.num right-align (CI Gate 1)', test: /table\.data-table\s+th\.num\s*,\s*table\.data-table\s+td\.num\s*\{[^}]*text-align\s*:\s*right/s.test(src), ref: 'AUD-UI-02 scoped numeric table alignment' },
  ];
  for (const chk of requiredChecks) {
    if (!chk.test) {
      findings.missingCssPrimitives.push({ item: chk.name, reason: chk.ref });
    }
  }

  // 4. Ban global `.num { ... text-align: right ... }` (AUD-UI-02 / CI Gate 1)
  findings.globalNumRightAlign = [];
  const numRuleRe = /(^|\n)\s*\.num\s*\{([^}]*)\}/g;
  let nm;
  while ((nm = numRuleRe.exec(src)) !== null) {
    if (/text-align\s*:\s*right/i.test(nm[2])) {
      const lineNo = src.slice(0, nm.index).split('\n').length;
      findings.globalNumRightAlign.push({
        file: 'internal/webui/assets/styles.css',
        line: lineNo,
        snippet: nm[0].trim().slice(0, 120),
      });
    }
  }

  return findings;
}

// --- CI Gate 1: Bidirectional HTML/JS <-> styles.css Class Integrity + icons.svg Symbol Check ---

function extractCssDefinedClasses(stylesSrc) {
  // Strip comments and parse rule selectors cleanly (including nested @layer / @media / @container / @supports blocks)
  const noComments = stylesSrc.replace(/\/\*[\s\S]*?\*\//g, '');
  const defined = new Set();
  const utilityClasses = new Set();
  const blockStack = []; // 'at', 'layer-utilities', or 'rule'
  let buf = '';

  for (let i = 0; i < noComments.length; i++) {
    const ch = noComments[i];
    if (ch === '{') {
      const header = buf.trim();
      if (/^@layer\s+utilities\b/.test(header)) {
        blockStack.push('layer-utilities');
      } else if (/^@layer\s+(?:base|components)\b/.test(header)) {
        blockStack.push('at');
      } else if (/^@(?:media|supports|container)\b/.test(header)) {
        blockStack.push('at');
      } else if (header.startsWith('@')) {
        blockStack.push('rule');
      } else {
        const insideRule = blockStack.includes('rule');
        const inUtilities = blockStack.includes('layer-utilities');
        if (!insideRule) {
          const selClean = header.replace(/\[[^\]]*\]/g, '');
          const clsRe = /\.((?:\\.|[a-zA-Z0-9_-])+)/g;
          let m;
          while ((m = clsRe.exec(selClean)) !== null) {
            const unescaped = m[1].replace(/\\(.)/g, '$1');
            defined.add(unescaped);
            if (inUtilities) utilityClasses.add(unescaped);
          }
        }
        blockStack.push('rule');
      }
      buf = '';
    } else if (ch === '}') {
      blockStack.pop();
      buf = '';
    } else if (ch === ';' && blockStack.includes('rule')) {
      buf = '';
    } else {
      buf += ch;
    }
  }
  return { defined, utilityClasses };
}

function walkSourceFiles(dir) {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      if (ent.name === 'types' || ent.name === 'node_modules') continue;
      out.push(...walkSourceFiles(full));
    } else if (ent.isFile() && ent.name.endsWith('.ts') && !ent.name.endsWith('.d.ts')) {
      out.push(full);
    }
  }
  return out;
}

function scanClassAndIconIntegrity(stylesPath, indexPath, iconsPath, srcDir) {
  const stylesSrc = fs.existsSync(stylesPath) ? fs.readFileSync(stylesPath, 'utf8') : '';
  const { defined: definedClasses, utilityClasses } = extractCssDefinedClasses(stylesSrc);

  // Extract defined symbols from icons.svg
  const definedIcons = new Set();
  if (fs.existsSync(iconsPath)) {
    const iconSrc = fs.readFileSync(iconsPath, 'utf8');
    const symRe = /<symbol\s+[^>]*id="(i-[a-zA-Z0-9_-]+)"/g;
    let m;
    while ((m = symRe.exec(iconSrc)) !== null) {
      definedIcons.add(m[1]);
    }
  }

  const files = [];
  if (fs.existsSync(indexPath)) files.push(indexPath);
  files.push(...walkSourceFiles(srcDir));

  const referencedClasses = new Set();
  const classLocations = new Map();
  const missingIconSymbols = [];

  const recordClass = (cls, rel, lineNo) => {
    if (!cls || cls.length < 2) return;
    if (/^\d/.test(cls) || cls.endsWith('-')) return;
    if (!/^[a-zA-Z_-][a-zA-Z0-9_-]*$/.test(cls)) return;
    referencedClasses.add(cls);
    if (!classLocations.has(cls)) classLocations.set(cls, `${rel}:${lineNo}`);
  };

  for (const absPath of files) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const src = fs.readFileSync(absPath, 'utf8');
    const lines = src.split('\n');
    let insideStandalonePrintDoc = false;

    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      const trimmed = line.trim();
      if (/<!doctype html>/i.test(trimmed)) insideStandalonePrintDoc = true;
      if (insideStandalonePrintDoc) {
        if (/<\/html>/i.test(trimmed)) insideStandalonePrintDoc = false;
        continue;
      }
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*') || trimmed.startsWith('<!--')) {
        continue;
      }

      // 1. Static HTML/template class="..." attributes
      const classAttrRe = /\bclass\s*=\s*"([^"]*)"/g;
      let cm;
      while ((cm = classAttrRe.exec(line)) !== null) {
        // Remove ${...} interpolations before splitting static class names
        const cleaned = cm[1].replace(/\$\{[^}]*\}/g, ' ');
        for (const tok of cleaned.split(/\s+/)) {
          recordClass(tok.trim(), rel, lineNo);
        }
        // Extract only THEN/ELSE branch string literals after `?` or `:` inside ${...} (never equality condition strings or typed builder option objects)
        const interpRe = /\$\{([^}]*)\}/g;
        let im;
        while ((im = interpRe.exec(cm[1])) !== null) {
          const expr = im[1].trim();
          if (/^(?:pillClass|btnClass|chronRowClass|barFillClass|toastChipClass|notifItemClass|calloutClass|modalSizeClass)\s*\(/.test(expr)) {
            continue;
          }
          const qIdx = expr.indexOf('?');
          if (qIdx === -1) continue;
          const branchPart = expr.slice(qIdx + 1).replace(/(?:===|!==|==|!=)\s*'[^']*'/g, '');
          const strLitRe = /'([a-zA-Z0-9_ -]+)'/g;
          let sm;
          while ((sm = strLitRe.exec(branchPart)) !== null) {
            for (const tok of sm[1].split(/\s+/)) {
              recordClass(tok.trim(), rel, lineNo);
            }
          }
        }
      }

      // 2. classList.add / remove / toggle / contains (for toggle/contains, only extract the 1st argument, never the boolean expression!)
      const clSingleRe = /classList\.(?:toggle|contains)\(\s*['"]([a-zA-Z_-][a-zA-Z0-9_-]*)['"]/g;
      let clm;
      while ((clm = clSingleRe.exec(line)) !== null) {
        recordClass(clm[1], rel, lineNo);
      }
      const clMultiRe = /classList\.(?:add|remove)\(([^)]+)\)/g;
      while ((clm = clMultiRe.exec(line)) !== null) {
        const strLitRe = /['"]([a-zA-Z_-][a-zA-Z0-9_-]*)['"]/g;
        let sm;
        while ((sm = strLitRe.exec(clm[1])) !== null) {
          recordClass(sm[1], rel, lineNo);
        }
      }

      // 3. className = '...' or className = "..."
      const cnRe = /\bclassName\s*=\s*['"]([^'"]+)['"]/g;
      let cnm;
      while ((cnm = cnRe.exec(line)) !== null) {
        for (const tok of cnm[1].split(/\s+/)) {
          recordClass(tok.trim(), rel, lineNo);
        }
      }

      // 4. Icon symbol checks: icons.svg#i-..., icon('...'), svgIcon('...'), iconId: '...'
      const hrefIconRe = /icons\.svg#(i-[a-zA-Z0-9_-]+)/g;
      let hm;
      while ((hm = hrefIconRe.exec(line)) !== null) {
        if (!definedIcons.has(hm[1])) {
          missingIconSymbols.push({ file: rel, line: lineNo, symbol: hm[1], snippet: trimmed.slice(0, 120) });
        }
      }
      const fnIconRe = /\b(?:icon|svgIcon)\(\s*'([a-zA-Z0-9_-]+)'/g;
      let fm;
      while ((fm = fnIconRe.exec(line)) !== null) {
        const sym = fm[1].startsWith('i-') ? fm[1] : `i-${fm[1]}`;
        if (!definedIcons.has(sym)) {
          missingIconSymbols.push({ file: rel, line: lineNo, symbol: sym, snippet: trimmed.slice(0, 120) });
        }
      }
      const idIconRe = /\biconId\s*:\s*'([a-zA-Z0-9_-]+)'/g;
      let idm;
      while ((idm = idIconRe.exec(line)) !== null) {
        const sym = idm[1].startsWith('i-') ? idm[1] : `i-${idm[1]}`;
        if (!definedIcons.has(sym)) {
          missingIconSymbols.push({ file: rel, line: lineNo, symbol: sym, snippet: trimmed.slice(0, 120) });
        }
      }
    }
  }

  // Also scan raw full file text for any defined class token (handles dynamic template patterns like `tone-${x}`, `chron-${y}`, `cat-${z}`, `seg-${i}`, `desktop-os-${os}`, `is-${s}`, `rhythm-c-${i}`)
  const allAssetText = files.map((f) => fs.readFileSync(f, 'utf8')).join('\n');

  // Known semantic / SVG / structural Tier C empty marker hook classes (ADR-0007) that intentionally
  // carry no dedicated CSS rule or are matched via JS runtime hooks, Playwright E2E, unit tests, or SVG layers.
  const ALLOWED_HOOK_CLASSES = new Set([
    // State, toggle & lifecycle hooks
    'hidden', 'active', 'is-active', 'is-open', 'is-visible', 'is-empty', 'is-saved', 'is-selected',
    'is-loading', 'is-fast-forwarding', 'is-autopilot-active', 'is-prison', 'is-panning', 'is-locked',
    'is-disabled', 'is-ok', 'is-err', 'is-electron-desktop', 'is-self', 'is-deceased', 'is-lived', 'is-visited',
    'active-toggle', 'seg-active', 'selected', 'selected-row', 'unread', 'unlocked', 'starred', 'on',
    'has-overflow-left', 'has-overflow-right', 'tutorial-highlight',
    // Typography, icon & semantic tone markers
    'ico', 'ico-xs', 'ico-sm', 'ico-lg', 'num', 'bold', 'muted', 'pos', 'neg', 'warn', 'accent',
    'healthy', 'caution', 'critical', 'secondary', 'small-note', 'meta-inline', 'entity-name',
    'meta-line', 'section-title', 'card-title', 'side-card-title', 'divider-top',
    // Workstation shell, chrome, navigation & footer markers
    'topbar', 'topbar-group', 'topbar-brand', 'topbar-transport', 'topbar-controls', 'topbar-vdiv',
    'topbar-win-controls', 'desktop-win-btn', 'desktop-win-close', 'hud-identity', 'hud-name',
    'hud-sep', 'hud-sub', 'hud-date-chip', 'autopilot-chip', 'status-dot',
    'workstation', 'pane', 'pane-left', 'pane-right', 'pane-center', 'pane-scroll',
    'center-panel', 'center-scroll', 'center-header', 'center-tabs', 'center-tab',
    'minimized-decision-banner', 'min-dec-left', 'regime-banner', 'regime-banner-left',
    'sub-nav-wrap', 'sub-nav', 'sub-nav-scroll', 'sub-nav-scroll-left', 'sub-nav-scroll-right',
    'sub-nav-inline', 'sub-pill', 'filter-pill',
    'bottombar', 'footer-shortcuts', 'footer-shortcut-btn', 'keycap', 'footer-ver',
    'bottombar-right', 'footer-btn-group', 'footer-pill-btn', 'notif-badge', 'secrets-count-badge',
    // Cards, layout grids, KPIs & sidebar markers
    'panel-body-stack', 'card', 'side-card', 'sub-card', 'selected-card', 'spotlight-card',
    'discover-card', 'discover-card-copy', 'section-header-row', 'action-row', 'chip-row',
    'compact-list', 'trade-ticket', 'conscription-card', 'detention-card', 'otd-card',
    'branch-row', 'studio-adv-details', 'studio-adv-summary', 'life-card-preview', 'sfc-audit-bar',
    'tax-drawer-well', 'ballot-list', 'ballot-radio-card', 'priority-select-card',
    'planned-queue-item', 'planned-queue-copy', 'auto-invest-summary', 'contact-card',
    'pack-row', 'replay-report',
    'kpi-strip', 'kpi-strip-4', 'kpi-box', 'kpi-lbl', 'kpi-val', 'kpi-val-text', 'kpi-sub', 'kpi-sub-text',
    'finance-head-row', 'finance-tiles-2', 'kpi-well', 'kpi-well-lbl', 'kpi-well-val',
    'finance-mini-row', 'cf-net-val', 'finance-spark-head',
    'dossier-head-row', 'dossier-portrait', 'portrait-svg', 'dossier-head-text',
    'dossier-name-row', 'dossier-origin-row',
    'card-grid-2', 'card-grid-3', 'card-grid-4', 'kv-grid-2', 'kv-block', 'kv-row',
    'kv-lbl-with-tip', 'trait-tip-chip', 'edu-studio-grid', 'edu-summary-bar',
    'studio-card-grid', 'studio-tile', 'acq-card-grid', 'acq-card', 'tools-grid',
    'relocate-city-grid', 'relocate-city-card', 'city-compare-grid', 'health-plan-row', 'health-plan-name',
    // Controls, buttons, pills, forms, modals, popovers & toasts markers
    'cmd-btn', 'cmd-btn-label', 'cmd-primary', 'cmd-ghost', 'cmd-danger', 'cmd-compact',
    'cmd-locked', 'cmd-save-cta', 'icon-only', 'link-btn', 'tip-btn', 'btn-seg', 'seg-btn',
    'seg-div', 'horizon-bar', 'pill', 'badge', 'pill-trunc', 'pill-trunc-text', 'pill-wrap',
    'pill-subtle', 'pill-accent', 'pill-crit', 'unlock-dot', 'typo-code-badge', 'legal-pill',
    'focus-pill', 'focus-grid', 'focus-card-btn', 'focus-card-wide', 'focus-lbl', 'focus-hint-caption',
    'text-input', 'compact-select', 'select-input', 'code-input', 'note-textarea',
    'field-label', 'field-label-inline', 'form-row', 'form-stack', 'schema-field',
    'schema-form', 'schema-field-inline', 'radio-card-grid', 'radio-card',
    'preview-box', 'preview-card', 'preview-ok', 'preview-blocked',
    'dropdown-wrap', 'dropdown-menu', 'dropdown-item', 'search-field-wrap', 'search-field-ico',
    'modal-dialog', 'modal-narrow', 'settings-dialog', 'vitals-dialog', 'actions-dialog',
    'saveload-dialog', 'launch-dialog', 'death-dialog', 'interrupt-dialog',
    'modal-frame', 'modal-head', 'modal-title-text', 'modal-body', 'modal-foot',
    'modal-footer-inline', 'modal-footer-split', 'modal-btn-end', 'modal-btn-row',
    'modal-inline-error', 'modal-split', 'settings-tabs', 'settings-tab',
    'settings-scroll-body', 'settings-pane',
    'interrupt-modal-title-group', 'interrupt-body', 'interrupt-choices-col',
    'intr-choice-btn', 'intr-choice-left', 'intr-autoresume-slot',
    'actions-modal-body', 'actions-sticky-controls', 'actions-search-bar', 'actions-search-input',
    'actions-cat-tabs', 'cmd-list', 'cmd-item', 'cmd-item-row', 'cmd-item-copy',
    'cmd-item-title', 'cmd-item-meta', 'cmd-detail',
    'toast-stack', 'modal-toast-host', 'toast-chip', 'toast-err', 'toast-milestone', 'toast-close',
    'info-popover', 'info-popover-title', 'info-popover-sec', 'info-popover-lbl',
    'footer-popover', 'footer-popover-head', 'footer-popover-body', 'proc-row',
    'notif-drawer', 'notif-filter-row', 'notif-item', 'sev-error', 'sev-warning',
    'sev-milestone', 'sev-opportunity', 'notif-opp-actions',
    // Vitals, bonds, chronicle, book, tables, viz, atlas, ftree, launch, main-menu & legacy markers
    'meter-4', 'meter-seg', 'vitals-stack', 'vital-meta-strip', 'vital-row', 'vital-head-row',
    'vital-lbl', 'vital-lbl-txt', 'vital-val', 'vital-row-clickable', 'vital-rems',
    'driver-line', 'driver-line-txt', 'stat-bar-row', 'bar-track', 'bar-track-eq',
    'bar-track-cap', 'bar-fill', 'vitals-eq-tick', 'vitals-stress-hero', 'vitals-eq-bar-wrap',
    'vitals-stress-track', 'vitals-eq-box', 'vitals-eq-layer', 'vitals-eq-layer-highlight',
    'bonds-list', 'bond-row', 'bond-left', 'bond-copy', 'bond-name', 'bond-sub', 'bond-score',
    'coalition-bar', 'coalition-seg', 'heir-split-bar', 'heir-split-seg',
    'seg-chart-1', 'seg-chart-2', 'seg-chart-3', 'seg-chart-4', 'seg-chart-5', 'seg-chart-6',
    'memoir-controls', 'memoir-controls-left', 'book-article', 'book-meta', 'book-headline',
    'book-prose', 'book-prose-good', 'book-prose-bad', 'book-prose-note', 'book-prose-bridge',
    'book-milestone', 'book-milestones-wrap', 'book-stats-strip', 'book-stat-chip',
    'book-stat-lbl', 'book-stat-val',
    'chron-toolbar', 'chron-search-input', 'chron-cat-pills', 'chronicle-list',
    'chron-year-divider', 'chron-year-pill', 'chron-year-line', 'chron-year-ms-badge',
    'chron-row', 'chron-row-note', 'chron-imp-routine', 'chron-imp-notable', 'chron-imp-milestone',
    'chron-sent-positive', 'chron-sent-negative', 'chron-sent-warning', 'chron-sent-neutral',
    'chron-card-body', 'chron-meta-line', 'chron-date', 'chron-sep', 'chron-cat-lbl',
    'chron-headline', 'chron-cause', 'chron-scroll-sentinel', 'chron-star-btn',
    'data-table-wrap', 'data-table', 'mkt-table', 'mkt-inst-cell', 'mkt-ticker-badge',
    'mkt-inst-name', 'mkt-mini-spark',
    'skeleton-stack', 'skeleton-kpi-grid', 'skeleton-kpi', 'skeleton-card', 'skeleton-map-box',
    'skeleton-line', 'sk-h-lg', 'sk-w-35', 'sk-w-45', 'sk-w-50', 'sk-w-60', 'sk-w-65',
    'sk-w-70', 'sk-w-75', 'sk-w-80', 'sk-w-85', 'sk-w-90', 'sk-w-95', 'sk-w-100',
    'svg-chart-wrap', 'spark-svg', 'spark-axis-row', 'viz-box', 'viz-svg-full', 'viz-svg-dag',
    'world-atlas-grid', 'world-atlas-grid-table', 'world-atlas-map-card', 'world-atlas-inspector',
    'inspector-metrics', 'map-atlas-box', 'map-toolbar', 'map-region-pills', 'map-zoom-controls',
    'map-reg-btn', 'map-zoom-btn', 'map-impact-banner', 'map-stage', 'map-hover-pill',
    'map-docked-legend', 'viz-svg-map', 'map-ocean', 'map-country', 'map-micro', 'map-alert-marker',
    'map-countries-layer', 'map-micros-layer', 'map-alerts-layer', 'map-arcs-layer',
    'map-origin-pin', 'map-current-pin', 'world-passport-strip', 'world-passport-strip-title',
    'world-passport-item', 'world-table-filters', 'svg-legend-row', 'leg-item', 'leg-dot',
    'leg-dot-pos', 'leg-dot-chart2', 'leg-dot-neg', 'leg-dot-accent', 'leg-dot-warn', 'leg-dot-alert',
    'waterfall-list', 'wf-row', 'wf-lbl', 'wf-track', 'wf-bar', 'wf-val',
    'donut-layout', 'donut-svg-box', 'donut-svg', 'donut-legend', 'donut-leg-row',
    'donut-leg-lbl', 'donut-zero-footnote',
    'sankey-wrap', 'sankey-svg', 'sankey-node-lbl', 'sankey-node-val', 'sankey-num',
    'ftree-wrap', 'ftree-toolbar', 'ftree-viewport', 'ftree-svg', 'ftree-svg-node',
    'ftree-band-bg', 'ftree-band-hdr', 'ftree-gen-lbl', 'ftree-marriage-line',
    'ftree-branch-line', 'ftree-ex-line', 'ftree-edges', 'ftree-labels',
    'ftree-nodes-layer', 'ftree-node-rect', 'ftree-node-title',
    'launch-studio-body', 'launch-main-col', 'launch-mode-tabs', 'launch-card',
    'launch-weekly-strip', 'launch-code-field', 'launch-seed-field', 'launch-search-row',
    'launch-region-grid', 'launch-region-card', 'launch-scenario-card', 'launch-scenario-list',
    'launch-table-scroll', 'launch-controls-grid', 'studio-preview-bar', 'studio-portrait-box',
    'studio-preview-meta', 'studio-preview-head', 'studio-action-grid', 'studio-preset-row',
    'studio-preset-select', 'studio-preset-input', 'studio-name-grid', 'studio-input-dice',
    'studio-attrs-box', 'studio-mode-select', 'studio-sliders-grid',
    'tutorial-overlay', 'tutorial-card', 'tutorial-card-head', 'tutorial-card-body',
    'tutorial-card-actions', 'coaching-tip', 'trophy-grid', 'trophy-card',
    'ach-ring-card', 'ach-ring-svg', 'ach-ring-copy', 'ach-ring-foot',
    'typology-layout', 'emblem-box', 'emblem-24', 'typology-axes-col', 'axis-bar-block',
    'axis-track', 'axis-center', 'axis-dot', 'bt-pairs-list', 'bt-pair-row',
    'bt-pair-btns', 'bt-opt', 'village-diorama-wrap', 'village-svg', 'village-plot',
    'moodlet-strip', 'rhythm-40-strip', 'rhythm-cell', 'rhythm-cell-empty', 'rhythm-grid', 'rhythm-row',
    'main-menu-overlay', 'main-menu-shell', 'main-menu-left', 'main-menu-top-stack',
    'main-menu-brand', 'main-menu-wordmark', 'main-menu-continue-card', 'main-menu-resume-meta',
    'main-menu-resume-name', 'main-menu-continue-btn', 'main-menu-right',
    'main-menu-showcase-grid', 'main-menu-showcase-card', 'main-menu-serif-title',
    'main-menu-legacy-row', 'main-menu-saves-card', 'main-menu-save-copy',
    'main-menu-nav', 'main-menu-nav-btn', 'main-menu-nav-copy', 'main-menu-foot',
    'saveload-controls', 'save-card', 'save-card-grid',
    'u-pointer', 'u-center', 'u-mw-96', 'u-mw-180', 'u-mw-340', 'u-flex-between', 'u-dot-mr',
  ]);

  const undefinedHtmlJsClasses = [];
  for (const cls of [...referencedClasses].sort()) {
    if (definedClasses.has(cls)) continue;
    if (ALLOWED_HOOK_CLASSES.has(cls)) continue;
    undefinedHtmlJsClasses.push({
      className: cls,
      location: classLocations.get(cls) || '',
    });
  }

  const deadCssClasses = [];
  for (const cls of [...definedClasses].sort()) {
    if (utilityClasses.has(cls)) continue;
    if (referencedClasses.has(cls)) continue;
    // Check if class appears anywhere in HTML/JS text (handles dynamic constructions like `chron-tone-${t}`, `desktop-os-${os}`, `rhythm-seg-${i}`)
    if (allAssetText.includes(cls)) continue;
    // Check dynamic prefix patterns actually used in JS
    if (/^(?:desktop-os-|rhythm-c-|rhythm-seg-|chron-tone-|chron-imp-|chron-sent-|pill-|sev-|tone-|bar-|cat-)/.test(cls)) {
      const prefix = cls.replace(/[a-z0-9]+$/, '');
      if (allAssetText.includes(prefix)) continue;
    }
    deadCssClasses.push(cls);
  }

  return {
    definedClassCount: definedClasses.size,
    referencedClassCount: referencedClasses.size,
    definedIconCount: definedIcons.size,
    missingIconSymbols,
    undefinedHtmlJsClasses,
    deadCssClasses,
  };
}

// --- CI Gate 2 (Static) & CI Gate 7 (ui_kit.js Control Reuse Lint) ---

function scanDisplayFirstAndUiKitReuse(indexPath, srcDir) {
  const inlineCenterControls = [];
  const uiKitViolations = [];
  const rawTuiBrackets = [];

  // 1. Static CI Gate 2: Inspect <section class="pane pane-center"> in index.html for non-filter form inputs
  if (fs.existsSync(indexPath)) {
    const html = fs.readFileSync(indexPath, 'utf8');
    const centerStart = html.indexOf('<section class="pane pane-center"');
    const rightStart = html.indexOf('<aside class="pane pane-right"');
    const centerSlice = centerStart >= 0 && rightStart > centerStart
      ? html.slice(centerStart, rightStart)
      : '';
    if (centerSlice) {
      const tagRe = /<(input|select|textarea)\b([^>]*)>/gi;
      let tm;
      while ((tm = tagRe.exec(centerSlice)) !== null) {
        const attrs = tm[2];
        if (/type\s*=\s*"hidden"/i.test(attrs)) continue;
        if (/data-filter-control\s*=\s*"true"/i.test(attrs)) continue;
        const offset = centerStart + tm.index;
        const lineNo = html.slice(0, offset).split('\n').length;
        inlineCenterControls.push({
          file: 'internal/webui/assets/index.html',
          line: lineNo,
          tag: tm[1].toLowerCase(),
          snippet: tm[0].slice(0, 120),
        });
      }
    }
  }

  // 2. Static CI Gate 7 & Gate 3 (TUI brackets) across TS source files (including panels/ and actions/ submodules)
  for (const absPath of walkSourceFiles(srcDir)) {
    const ent = path.basename(absPath);
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const src = fs.readFileSync(absPath, 'utf8');
    const lines = src.split('\n');

      for (let i = 0; i < lines.length; i++) {
        const lineNo = i + 1;
        const line = lines[i];
        const trimmed = line.trim();
        if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*')) continue;

        // CI Gate 7a: Ban legacy duplicate horizon bar (`2 года` / `data-nw-horizon="2y"` hand-rolled horizon buttons; ignore CD tenor <option value="24">)
        if ((/data-(?:nw-horizon|cf-period)\s*=\s*"2y"/.test(line) || (/seg-btn/.test(line) && /['"`]2 года['"`]/.test(line)))) {
          uiKitViolations.push({
            file: rel,
            line: lineNo,
            rule: 'duplicate-horizon-bar',
            snippet: trimmed.slice(0, 120),
          });
        }

        // CI Gate 7b: Ban broken confirmDialog({ body: ... }) calls (must use `message:`)
        if (/\bconfirmDialog\s*\(\s*\{[^}]*\bbody\s*:/.test(line)) {
          uiKitViolations.push({
            file: rel,
            line: lineNo,
            rule: 'broken-confirmDialog-prop',
            snippet: trimmed.slice(0, 120),
          });
        }

        // CI Gate 7c: Ban broken infoPopover({ title: ... }) or infoPopover({ why: ... }) outside ui_kit.ts
        if (ent !== 'ui_kit.ts' && ent !== 'ui_kit.js' && /\binfoPopover\s*\(\s*\{[^}]*\b(?:title|why)\s*:/.test(line)) {
          uiKitViolations.push({
            file: rel,
            line: lineNo,
            rule: 'broken-infoPopover-prop',
            snippet: trimmed.slice(0, 120),
          });
        }

        // CI Gate 7d: Ban unguarded LocalizedText object interpolation on known contributor fields (`esc(h.label)`, `esc(d.label)`, `esc(c.label)`)
        if (/\besc\(\s*(?:h|d|c|it|item|row)\.label\s*\)/.test(line)) {
          uiKitViolations.push({
            file: rel,
            line: lineNo,
            rule: 'unguarded-localized-text-label',
            snippet: trimmed.slice(0, 120),
          });
        }

        // CI Gate 3 (static): Ban literal raw TUI bracketed tokens in UI output (excluding stripTUIBrackets sanitizer regex)
        if (/\[(Нужно:|Недоступно|Разрешено)/.test(line) && !/stripTUIBrackets|replace\(/.test(line)) {
          rawTuiBrackets.push({
            file: rel,
            line: lineNo,
            snippet: trimmed.slice(0, 120),
          });
        }
      }

      // Multi-line check for confirmDialog({ ... body: ... }) and infoPopover({ ... title:/why: ... })
      const confirmRe = /\bconfirmDialog\s*\(\s*\{([\s\S]{0,400}?)\}\s*\)/g;
      let cm;
      while ((cm = confirmRe.exec(src)) !== null) {
        if (/\bbody\s*:/.test(cm[1])) {
          const lineNo = src.slice(0, cm.index).split('\n').length;
          if (!uiKitViolations.some((v) => v.file === rel && v.line === lineNo && v.rule === 'broken-confirmDialog-prop')) {
            uiKitViolations.push({
              file: rel,
              line: lineNo,
              rule: 'broken-confirmDialog-prop',
              snippet: cm[0].replace(/\s+/g, ' ').slice(0, 120),
            });
          }
        }
      }
      if (ent !== 'ui_kit.ts' && ent !== 'ui_kit.js') {
        const infoRe = /\binfoPopover\s*\(\s*\{([\s\S]{0,500}?)\}\s*\)/g;
        let im;
        while ((im = infoRe.exec(src)) !== null) {
          if (/\b(?:title|why)\s*:/.test(im[1])) {
            const lineNo = src.slice(0, im.index).split('\n').length;
            if (!uiKitViolations.some((v) => v.file === rel && v.line === lineNo && v.rule === 'broken-infoPopover-prop')) {
              uiKitViolations.push({
                file: rel,
                line: lineNo,
                rule: 'broken-infoPopover-prop',
                snippet: im[0].replace(/\s+/g, ' ').slice(0, 120),
              });
            }
          }
        }
      }
  }

  return { inlineCenterControls, uiKitViolations, rawTuiBrackets };
}

function scanJsAndHtml(indexPath, srcDir) {
  const hardcodedHexInJs = [];
  const inlineStylesStatic = [];
  const inlineStylesDynamic = [];
  const dingbatViolations = [];

  const files = [];
  if (fs.existsSync(indexPath)) files.push(indexPath);
  files.push(...walkSourceFiles(srcDir));

  // Banned raw ASCII/Unicode UI dingbats (UP-38 / CI Gate 3).
  // Deliberately excludes Russian guillemets «...», middle dot ·, ellipsis …, and JS syntax like (i) => or arr[i].
  const unicodeDingbatRegex = /[★☆✦◇✎♪▲▼►◄●○◆■□▪▫█░✓✔✕✖✗✘⚡⚠ℹ⚖]|💎|🔒/gu;
  const standaloneGuillemetArrowRegex = /(?<!«[^»]*?)»/g;
  const htmlAsciiInfoBadgeRegex = /(?:>|['"`]\s*)(?:\[i\]|\(i\)|\[[?xX]\])(?:\s*<|\s*['"`])/g;

  for (const absPath of files) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const isJs = rel.endsWith('.ts') || rel.endsWith('.js');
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
  const assetFindings = scanJsAndHtml(INDEX_PATH, SRC_DIR);
  const integrityFindings = scanClassAndIconIntegrity(STYLES_PATH, INDEX_PATH, ICONS_PATH, SRC_DIR);
  const gate27Findings = scanDisplayFirstAndUiKitReuse(INDEX_PATH, SRC_DIR);

  const codebaseViolationsTotal =
    cssFindings.hardcodedHexOutsideTheme.length +
    cssFindings.missingCssPrimitives.length +
    cssFindings.zIndexCollisions.length +
    cssFindings.globalNumRightAlign.length +
    assetFindings.hardcodedHexInJs.length +
    assetFindings.inlineStylesStatic.length +
    assetFindings.dingbatViolations.length +
    integrityFindings.missingIconSymbols.length +
    integrityFindings.undefinedHtmlJsClasses.length +
    integrityFindings.deadCssClasses.length +
    gate27Findings.inlineCenterControls.length +
    gate27Findings.uiKitViolations.length +
    gate27Findings.rawTuiBrackets.length;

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
      cssGlobalNumRightAlign: cssFindings.globalNumRightAlign.length,
      jsHardcodedHex: assetFindings.hardcodedHexInJs.length,
      inlineStyleViolations: assetFindings.inlineStylesStatic.length,
      inlineStyleDynamicInfo: assetFindings.inlineStylesDynamic.length,
      asciiUnicodeDingbats: assetFindings.dingbatViolations.length,
      missingIconSymbols: integrityFindings.missingIconSymbols.length,
      undefinedHtmlJsClasses: integrityFindings.undefinedHtmlJsClasses.length,
      deadCssClasses: integrityFindings.deadCssClasses.length,
      inlineCenterControls: gate27Findings.inlineCenterControls.length,
      uiKitViolations: gate27Findings.uiKitViolations.length,
      rawTuiBrackets: gate27Findings.rawTuiBrackets.length,
    },
    details: {
      cssHardcodedHexOutsideTheme: cssFindings.hardcodedHexOutsideTheme,
      cssMissingPrimitives: cssFindings.missingCssPrimitives,
      cssZIndexCollisions: cssFindings.zIndexCollisions,
      cssGlobalNumRightAlign: cssFindings.globalNumRightAlign,
      jsHardcodedHex: assetFindings.hardcodedHexInJs,
      inlineStyleViolations: assetFindings.inlineStylesStatic,
      asciiUnicodeDingbats: assetFindings.dingbatViolations,
      missingIconSymbols: integrityFindings.missingIconSymbols,
      undefinedHtmlJsClasses: integrityFindings.undefinedHtmlJsClasses,
      deadCssClasses: integrityFindings.deadCssClasses,
      inlineCenterControls: gate27Findings.inlineCenterControls,
      uiKitViolations: gate27Findings.uiKitViolations,
      rawTuiBrackets: gate27Findings.rawTuiBrackets,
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
    console.log(`   - Hardcoded hex colors in TS (src/**/*.ts):        ${assetFindings.hardcodedHexInJs.length}`);
    const byFileHex = new Map();
    for (const f of assetFindings.hardcodedHexInJs) {
      byFileHex.set(f.file, (byFileHex.get(f.file) || 0) + 1);
    }
    for (const [file, count] of byFileHex.entries()) {
      console.log(`       ${file}: ${count} occurrence(s)`);
    }
    console.log(`   - Avoidable inline style= (index.html + src/*.ts): ${assetFindings.inlineStylesStatic.length} (plus ${assetFindings.inlineStylesDynamic.length} dynamic runtime bar/chart bindings)`);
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
    console.log(`   - Global .num { text-align: right } (Gate 1):      ${cssFindings.globalNumRightAlign.length}`);
    for (const f of cssFindings.globalNumRightAlign) {
      console.log(`       ${f.file}:${f.line} ${f.snippet}`);
    }
    console.log(`   - Missing icons.svg symbols (Gate 1):              ${integrityFindings.missingIconSymbols.length}`);
    for (const f of integrityFindings.missingIconSymbols) {
      console.log(`       ${f.file}:${f.line} #${f.symbol} ${f.snippet}`);
    }
    console.log(`   - Undefined HTML/JS classes (Gate 1):              ${integrityFindings.undefinedHtmlJsClasses.length}`);
    for (const f of integrityFindings.undefinedHtmlJsClasses.slice(0, 40)) {
      console.log(`       .${f.className} (${f.location})`);
    }
    if (integrityFindings.undefinedHtmlJsClasses.length > 40) {
      console.log(`       ... +${integrityFindings.undefinedHtmlJsClasses.length - 40} more`);
    }
    console.log(`   - Dead/orphaned CSS classes (Gate 1):              ${integrityFindings.deadCssClasses.length}`);
    for (const cls of integrityFindings.deadCssClasses.slice(0, 40)) {
      console.log(`       .${cls}`);
    }
    if (integrityFindings.deadCssClasses.length > 40) {
      console.log(`       ... +${integrityFindings.deadCssClasses.length - 40} more`);
    }
    console.log(`   - Static inline center controls (Gate 2):          ${gate27Findings.inlineCenterControls.length}`);
    for (const f of gate27Findings.inlineCenterControls) {
      console.log(`       ${f.file}:${f.line} <${f.tag}> ${f.snippet}`);
    }
    console.log(`   - Raw TUI bracket tokens in UI (Gate 3):           ${gate27Findings.rawTuiBrackets.length}`);
    for (const f of gate27Findings.rawTuiBrackets) {
      console.log(`       ${f.file}:${f.line} ${f.snippet}`);
    }
    console.log(`   - ui_kit.js control reuse violations (Gate 7):     ${gate27Findings.uiKitViolations.length}`);
    for (const f of gate27Findings.uiKitViolations) {
      console.log(`       ${f.file}:${f.line} [${f.rule}] ${f.snippet}`);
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
