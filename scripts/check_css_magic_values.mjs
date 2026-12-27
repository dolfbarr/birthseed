#!/usr/bin/env node
/**
 * Birthseed Strict Zero-Magic-Values CSS & Inline-Style Linter + Tailwind v4 Drift Gate (Wave 4.0-F1)
 *
 * Zero-dependency Node ESM validator checking:
 *   1. Authored CSS (`design/tailwind.input.css`) for zero magic colors, lengths, durations, z-index, or data URIs outside token blocks.
 *   2. Theme CSS (`design/tailwind.theme.css`) 1:1 token parity against `design/tokens.json` (all 8 themes).
 *   3. HTML & JS (`internal/webui/assets/index.html`, `internal/webui/assets/js/*.js`) inline styles for zero magic colors/lengths/durations.
 *   4. Compiled CSS drift: verifies `internal/webui/assets/styles.css` is byte-identical to `./design/node_modules/.bin/tailwindcss -i design/tailwind.input.css`.
 */

import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

const TOKENS_PATH = path.join(repoRoot, 'design/tokens.json');
const THEME_CSS_PATH = path.join(repoRoot, 'design/tailwind.theme.css');
const INPUT_CSS_PATH = path.join(repoRoot, 'design/tailwind.input.css');
const COMPILED_CSS_PATH = path.join(repoRoot, 'internal/webui/assets/styles.css');
const SITE_INPUT_CSS_PATH = path.join(repoRoot, 'design/site.tailwind.input.css');
const SITE_COMPILED_CSS_PATH = path.join(repoRoot, 'site/styles.css');
const SITE_HTML_PATHS = [
  path.join(repoRoot, 'site/index.html'),
  path.join(repoRoot, 'site/404.html'),
  path.join(repoRoot, 'site/privacy.html'),
  path.join(repoRoot, 'site/demo/index.html'),
];
const SITE_JS_PATHS = [
  path.join(repoRoot, 'site/app.js'),
  path.join(repoRoot, 'site/demo/demo_boot.js'),
];
const INDEX_HTML_PATH = path.join(repoRoot, 'internal/webui/assets/index.html');
const SRC_DIR = path.join(repoRoot, 'internal/webui/src');
const STORIES_DIR = path.join(repoRoot, 'storybook/stories');
const TAILWIND_BIN = path.join(repoRoot, 'design/node_modules/.bin/tailwindcss');
const AUTHORED_CSS_LOC_CEILING = 250;
const SITE_CSS_LOC_CEILING = 200;

const TW_ARBITRARY_VALUE_RE = /(?:^|[\s"'`:!])(-?(?:[a-z][a-z0-9]*-)+)\[([^\]]+)\]/g;
const TW_VAR_SHORTHAND_RE = /(?<!var|theme)\((?:[a-z-]+:)?(--[a-zA-Z0-9_-]+)\)/g;

const ALLOWED_LENGTHS = new Set(['0', '0px', '1px', '100vh', '100vw']);
const DURATION_PROPS = new Set([
  'transition',
  'transition-duration',
  'transition-delay',
  'animation',
  'animation-duration',
  'animation-delay',
]);

const RAW_COLOR_RE = /(?:#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\s*\()/g;
const LENGTH_RE = /(?<![a-zA-Z0-9_-])(-?(?:\d+\.?\d*|\.\d+)(?:px|rem|em|ch|vh|vw|dvh|svh|lvh|vmin|vmax|ex|cm|mm|in|pt|pc))\b/gi;
const DURATION_RE = /(?<![a-zA-Z0-9_-])(\d*\.?\d+(?:ms|s))\b/gi;

function stripCommentsPreserveLines(src) {
  return src.replace(/\/\*[\s\S]*?\*\//g, (m) => m.replace(/[^\n]/g, ' '));
}

function stripVarAndThemeCalls(value) {
  return value
    .replace(/\bvar\(\s*--[a-zA-Z0-9_-]+/g, 'var(')
    .replace(/\btheme\(\s*--[a-zA-Z0-9_-]+/g, 'theme(');
}

/**
 * Parses authored CSS while tracking token-definition blocks (@theme, :root, [data-theme=...])
 * and reports any magic value in non-token declarations.
 */
function scanAuthoredCss(filePath, allowTokenDefs = true) {
  const rel = path.relative(repoRoot, filePath).split(path.sep).join('/');
  const violations = [];
  if (!fs.existsSync(filePath)) {
    violations.push({ file: rel, line: 1, rule: 'missing-file', message: `Missing required file: ${rel}` });
    return violations;
  }

  const rawSrc = fs.readFileSync(filePath, 'utf8');
  const src = stripCommentsPreserveLines(rawSrc);

  // Tokenize by `{`, `}`, `;` while tracking line numbers and block context.
  const blockStack = [];
  let buf = '';
  let bufStartLine = 1;
  let curLine = 1;

  const isInsideTokenBlock = () => blockStack.some((b) => b.isTokenBlock);
  const isInsideKeyframes = () => blockStack.some((b) => b.isKeyframes);

  const checkDeclaration = (declText, lineNo) => {
    const trimmed = declText.trim();
    if (!trimmed || trimmed.startsWith('@')) return;
    const colonIdx = trimmed.indexOf(':');
    if (colonIdx === -1) return;

    const prop = trimmed.slice(0, colonIdx).trim().toLowerCase();
    const rawVal = trimmed.slice(colonIdx + 1).trim();
    if (!prop || !rawVal) return;

    if (prop.startsWith('--') && allowTokenDefs && isInsideTokenBlock()) {
      return;
    }

    if (/data:image\//i.test(rawVal)) {
      violations.push({
        file: rel,
        line: lineNo,
        rule: 'raw-data-uri',
        message: `Inline data URI in "${prop}" — move into design/tailwind.theme.css`,
      });
      return;
    }

    const cleaned = stripVarAndThemeCalls(rawVal);

    for (const m of cleaned.matchAll(RAW_COLOR_RE)) {
      violations.push({
        file: rel,
        line: lineNo,
        rule: 'magic-color',
        message: `Magic color "${m[0]}" in "${prop}: ${rawVal.slice(0, 80)}"`,
      });
    }

    for (const m of cleaned.matchAll(LENGTH_RE)) {
      const tok = m[1].toLowerCase();
      if (ALLOWED_LENGTHS.has(tok)) continue;
      violations.push({
        file: rel,
        line: lineNo,
        rule: 'magic-length',
        message: `Magic length "${m[1]}" in "${prop}: ${rawVal.slice(0, 80)}"`,
      });
    }

    if (DURATION_PROPS.has(prop)) {
      for (const m of cleaned.matchAll(DURATION_RE)) {
        const tok = m[1].toLowerCase();
        if (tok === '0s' || tok === '0ms') continue;
        violations.push({
          file: rel,
          line: lineNo,
          rule: 'magic-duration',
          message: `Magic duration "${m[1]}" in "${prop}: ${rawVal.slice(0, 80)}"`,
        });
      }
    }

    if (prop === 'z-index' && /^-?\d+$/.test(cleaned)) {
      violations.push({
        file: rel,
        line: lineNo,
        rule: 'magic-z-index',
        message: `Magic z-index "${cleaned}" — use var(--z-*)`,
      });
    }

    if (prop === 'box-shadow' && !isInsideKeyframes() && cleaned !== 'none' && !/^var\(/.test(cleaned)) {
      violations.push({
        file: rel,
        line: lineNo,
        rule: 'magic-shadow',
        message: `Un-tokenized box-shadow "${rawVal.slice(0, 80)}" — use var(--shadow-*)`,
      });
    }
  };

  let inSingle = false;
  let inDouble = false;
  let parenDepth = 0;

  for (let i = 0; i < src.length; i++) {
    const ch = src[i];
    const prev = i > 0 ? src[i - 1] : '';

    if (ch === '\n') {
      curLine++;
    }

    if (!inDouble && ch === "'" && prev !== '\\') {
      inSingle = !inSingle;
      if (!buf.trim()) bufStartLine = curLine;
      buf += ch;
      continue;
    }
    if (!inSingle && ch === '"' && prev !== '\\') {
      inDouble = !inDouble;
      if (!buf.trim()) bufStartLine = curLine;
      buf += ch;
      continue;
    }
    if (inSingle || inDouble) {
      buf += ch;
      continue;
    }

    if (ch === '(') parenDepth++;
    else if (ch === ')') parenDepth = Math.max(0, parenDepth - 1);

    if (ch === '{' && parenDepth === 0) {
      const header = buf.trim();
      const isAtTheme = /^@theme\b/.test(header);
      const isAtKeyframes = /^@keyframes\b/.test(header);
      const isThemeSel = /(?:^|,)\s*(?::root|:host|\[data-theme\s*=)/.test(header);
      blockStack.push({
        header,
        isTokenBlock: isAtTheme || isThemeSel,
        isKeyframes: isAtKeyframes,
      });
      buf = '';
      bufStartLine = curLine;
    } else if (ch === '}' && parenDepth === 0) {
      if (buf.trim()) {
        checkDeclaration(buf, bufStartLine);
      }
      blockStack.pop();
      buf = '';
      bufStartLine = curLine;
    } else if (ch === ';' && parenDepth === 0) {
      checkDeclaration(buf, bufStartLine);
      buf = '';
      bufStartLine = curLine;
    } else {
      if (!buf.trim() && ch.trim()) {
        bufStartLine = curLine;
      }
      buf += ch;
    }
  }

  return violations;
}

/**
 * Verifies every theme color token in design/tokens.json matches design/tailwind.theme.css 1:1.
 */
function checkThemeParity(tokensPath, themeCssPath) {
  const violations = [];
  if (!fs.existsSync(tokensPath) || !fs.existsSync(themeCssPath)) {
    violations.push({
      file: 'design/tailwind.theme.css',
      line: 1,
      rule: 'theme-sync-missing',
      message: 'Missing design/tokens.json or design/tailwind.theme.css',
    });
    return { violations, tokenCount: 0 };
  }

  const tokens = JSON.parse(fs.readFileSync(tokensPath, 'utf8'));
  const css = stripCommentsPreserveLines(fs.readFileSync(themeCssPath, 'utf8'));

  // Count all custom properties defined in @theme blocks
  const themeVars = new Set();
  const atThemeRe = /@theme(?:\s+(?:inline|static|default))?\s*\{([\s\S]*?)\}/g;
  let tm;
  while ((tm = atThemeRe.exec(css)) !== null) {
    for (const m of tm[1].matchAll(/(--[a-zA-Z0-9_-]+)\s*:/g)) {
      themeVars.add(m[1]);
    }
  }

  const allThemes = {
    ...(tokens.themes || {}),
    ...(tokens.accessibilityLightVariants || {}),
  };

  for (const [themeName, themeDef] of Object.entries(allThemes)) {
    const selEscaped = themeName.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const blockRe = new RegExp(`\\[data-theme="${selEscaped}"\\]\\s*\\{([\\s\\S]*?)\\}`);
    const match = blockRe.exec(css);
    if (!match) {
      violations.push({
        file: 'design/tailwind.theme.css',
        line: 1,
        rule: 'missing-theme-selector',
        message: `Missing [data-theme="${themeName}"] selector block in design/tailwind.theme.css`,
      });
      continue;
    }
    const blockBody = match[1];
    const cssProps = new Map();
    for (const m of blockBody.matchAll(/(--[a-zA-Z0-9_-]+)\s*:\s*([^;]+);/g)) {
      cssProps.set(m[1], m[2].trim().toLowerCase());
    }
    for (const [tokKey, tokVal] of Object.entries(themeDef.tokens || {})) {
      const cssVar = `--${tokKey}`;
      const expected = String(tokVal).trim().toLowerCase();
      const actual = cssProps.get(cssVar);
      if (actual === undefined) {
        violations.push({
          file: 'design/tailwind.theme.css',
          line: 1,
          rule: 'missing-theme-token',
          message: `Theme "${themeName}" missing "${cssVar}" (expected ${tokVal})`,
        });
      } else if (actual !== expected) {
        violations.push({
          file: 'design/tailwind.theme.css',
          line: 1,
          rule: 'theme-token-drift',
          message: `Theme "${themeName}" drift on "${cssVar}": CSS has "${actual}", tokens.json has "${expected}"`,
        });
      }
    }
  }

  return { violations, tokenCount: themeVars.size };
}

function collectDeclaredThemeVars(themeCssPath) {
  const vars = new Set();
  if (!fs.existsSync(themeCssPath)) return vars;
  const css = stripCommentsPreserveLines(fs.readFileSync(themeCssPath, 'utf8'));
  for (const m of css.matchAll(/(--[a-zA-Z0-9_-]+)\s*:/g)) {
    vars.add(m[1]);
  }
  return vars;
}

/**
 * Enforces ADR-0007 §2.3 & §2.5:
 *   1. Authored CSS (`design/tailwind.input.css`) strictly <= 250 LOC.
 *   2. Zero Tailwind arbitrary bracket values (`bg-[#...]`, `p-[13px]`, `w-[272px]`, `grid-cols-[...]`, etc.).
 *   3. Every `(--token)` CSS variable shorthand referenced in HTML/TS/Stories/CSS is declared in `design/tailwind.theme.css`.
 */
function checkTailwindUtilityInvariants(inputCssPath, themeCssPath, indexPath, srcDir, storiesDir) {
  const locViolations = [];
  const arbitraryViolations = [];
  const varViolations = [];

  let inputLoc = 0;
  if (fs.existsSync(inputCssPath)) {
    const raw = fs.readFileSync(inputCssPath, 'utf8');
    inputLoc = raw.length === 0 ? 0 : raw.split('\n').length - (raw.endsWith('\n') ? 1 : 0);
    if (inputLoc > AUTHORED_CSS_LOC_CEILING) {
      locViolations.push({
        file: 'design/tailwind.input.css',
        line: inputLoc,
        rule: 'authored-css-loc-ceiling',
        message: `design/tailwind.input.css is ${inputLoc} LOC (ceiling: <= ${AUTHORED_CSS_LOC_CEILING} LOC per ADR-0007 §2.3)`,
      });
    }
  }

  let siteInputLoc = 0;
  if (fs.existsSync(SITE_INPUT_CSS_PATH)) {
    const raw = fs.readFileSync(SITE_INPUT_CSS_PATH, 'utf8');
    siteInputLoc = raw.length === 0 ? 0 : raw.split('\n').length - (raw.endsWith('\n') ? 1 : 0);
    if (siteInputLoc > SITE_CSS_LOC_CEILING) {
      locViolations.push({
        file: 'design/site.tailwind.input.css',
        line: siteInputLoc,
        rule: 'site-authored-css-loc-ceiling',
        message: `design/site.tailwind.input.css is ${siteInputLoc} LOC (ceiling: <= ${SITE_CSS_LOC_CEILING} LOC)`,
      });
    }
  }

  const declaredVars = collectDeclaredThemeVars(themeCssPath);
  const scanFiles = [];
  if (fs.existsSync(inputCssPath)) scanFiles.push(inputCssPath);
  if (fs.existsSync(SITE_INPUT_CSS_PATH)) scanFiles.push(SITE_INPUT_CSS_PATH);
  if (fs.existsSync(indexPath)) scanFiles.push(indexPath);
  for (const p of [...SITE_HTML_PATHS, ...SITE_JS_PATHS]) {
    if (fs.existsSync(p)) scanFiles.push(p);
  }
  collectSourceFiles(srcDir, scanFiles);
  collectSourceFiles(storiesDir, scanFiles);

  for (const absPath of scanFiles) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const raw = fs.readFileSync(absPath, 'utf8');
    const lines = raw.split('\n');
    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      const trimmed = line.trim();
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*') || trimmed.startsWith('<!--')) {
        continue;
      }

      for (const m of line.matchAll(TW_ARBITRARY_VALUE_RE)) {
        arbitraryViolations.push({
          file: rel,
          line: lineNo,
          rule: 'tailwind-arbitrary-value',
          message: `Tailwind arbitrary bracket utility "${m[1]}[${m[2]}]" is forbidden (ADR-0007 §2.5) — register a token in design/tailwind.theme.css`,
        });
      }

      for (const vm of line.matchAll(TW_VAR_SHORTHAND_RE)) {
        const token = vm[1];
        if (!declaredVars.has(token)) {
          varViolations.push({
            file: rel,
            line: lineNo,
            rule: 'tailwind-unregistered-var',
            message: `Unregistered Tailwind CSS variable shorthand "(${token})" — declare "${token}" in design/tailwind.theme.css`,
          });
        }
      }
    }
  }

  return { inputLoc, siteInputLoc, locViolations, arbitraryViolations, varViolations };
}

function collectSourceFiles(dir, out) {
  if (!fs.existsSync(dir)) return;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      if (ent.name === 'types' || ent.name === 'node_modules') continue;
      collectSourceFiles(full, out);
    } else if (ent.isFile() && ent.name.endsWith('.ts') && !ent.name.endsWith('.d.ts')) {
      out.push(full);
    }
  }
}

/**
 * Scans internal/webui/assets/index.html and src/**\/*.ts for inline styles with magic colors/lengths/durations.
 */
function scanHtmlAndJsInlineStyles(indexPath, srcDir) {
  const violations = [];
  const files = [];
  if (fs.existsSync(indexPath)) files.push(indexPath);
  collectSourceFiles(srcDir, files);

  const pureDynamicStyleRe = /^(?:width|left|margin-left|background)\s*:\s*\$\{[^}]+\}(?:%|px)?(?:\s*;\s*(?:width|left|margin-left|background)\s*:\s*\$\{[^}]+\}(?:%|px)?)*;?$/;

  for (const absPath of files) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const lines = fs.readFileSync(absPath, 'utf8').split('\n');

    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      const trimmed = line.trim();
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*') || trimmed.startsWith('<!--')) {
        continue;
      }

      // 1. HTML/template inline style="..." attributes
      const attrRe = /(?<![\w-])style\s*=\s*"([^"]*)"/g;
      let m;
      while ((m = attrRe.exec(line)) !== null) {
        const val = m[1].trim();
        if (pureDynamicStyleRe.test(val)) continue;
        const cleaned = stripVarAndThemeCalls(val.replace(/\$\{[^}]*\}/g, ''));
        if (RAW_COLOR_RE.test(cleaned) || LENGTH_RE.test(cleaned) || DURATION_RE.test(cleaned)) {
          violations.push({
            file: rel,
            line: lineNo,
            rule: 'inline-style-magic-value',
            message: `Magic inline style="${val.slice(0, 80)}"`,
          });
        }
        RAW_COLOR_RE.lastIndex = 0;
        LENGTH_RE.lastIndex = 0;
        DURATION_RE.lastIndex = 0;
      }

      // 2. Direct TS/JS .style.<prop> = '...' static literal assignments (ignoring dynamic template strings `${...}`)
      if (rel.endsWith('.ts') || rel.endsWith('.js')) {
        const jsStyleRe = /\.style\.([a-zA-Z]+)\s*=\s*(['"])([^'"]*)\2/g;
        let jm;
        while ((jm = jsStyleRe.exec(line)) !== null) {
          const prop = jm[1];
          const val = jm[3].trim();
          const cleaned = stripVarAndThemeCalls(val);
          let hasViolation = false;
          for (const cm of cleaned.matchAll(RAW_COLOR_RE)) {
            hasViolation = true;
            violations.push({
              file: rel,
              line: lineNo,
              rule: 'js-style-magic-color',
              message: `Static magic color "${cm[0]}" in .style.${prop} = "${val}"`,
            });
          }
          for (const lm of cleaned.matchAll(LENGTH_RE)) {
            if (ALLOWED_LENGTHS.has(lm[1].toLowerCase())) continue;
            hasViolation = true;
            violations.push({
              file: rel,
              line: lineNo,
              rule: 'js-style-magic-length',
              message: `Static magic length "${lm[1]}" in .style.${prop} = "${val}"`,
            });
          }
          if (!hasViolation && /transition|animation/i.test(prop)) {
            for (const dm of cleaned.matchAll(DURATION_RE)) {
              if (dm[1] === '0s' || dm[1] === '0ms') continue;
              violations.push({
                file: rel,
                line: lineNo,
                rule: 'js-style-magic-duration',
                message: `Static magic duration "${dm[1]}" in .style.${prop} = "${val}"`,
              });
            }
          }
        }
      }
    }
  }

  return violations;
}

function scanSiteStrictInlineStyles() {
  const violations = [];
  for (const absPath of SITE_HTML_PATHS) {
    if (!fs.existsSync(absPath)) continue;
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const lines = fs.readFileSync(absPath, 'utf8').split('\n');
    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      if (/<style\b/i.test(line)) {
        violations.push({
          file: rel,
          line: lineNo,
          rule: 'site-inline-style-tag',
          message: 'Inline <style> block is forbidden in site/ — use pure Tailwind CSS v4 utilities',
        });
      }
      const attrRe = /(?<![\w-])style\s*=\s*"([^"]*)"/g;
      let m;
      while ((m = attrRe.exec(line)) !== null) {
        violations.push({
          file: rel,
          line: lineNo,
          rule: 'site-inline-style-attr',
          message: `Inline style="${m[1].slice(0, 80)}" is forbidden in site/ — use Tailwind utilities`,
        });
      }
    }
  }
  for (const absPath of SITE_JS_PATHS) {
    if (!fs.existsSync(absPath)) continue;
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const lines = fs.readFileSync(absPath, 'utf8').split('\n');
    for (let i = 0; i < lines.length; i++) {
      const lineNo = i + 1;
      const line = lines[i];
      const trimmed = line.trim();
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*')) continue;
      const jsStyleRe = /\.style\.([a-zA-Z]+)\s*=\s*(['"])([^'"]*)\2/g;
      let jm;
      while ((jm = jsStyleRe.exec(line)) !== null) {
        violations.push({
          file: rel,
          line: lineNo,
          rule: 'site-js-inline-style',
          message: `Direct .style.${jm[1]} = "${jm[3]}" is forbidden in site/ JS — toggle Tailwind utility classes instead`,
        });
      }
    }
  }
  return violations;
}

/**
 * Verifies a compiled Tailwind CSS v4 stylesheet has zero drift vs its authored input.
 */
function checkCompiledPairDrift(inputPath, compiledPath, label) {
  const violations = [];
  const relCompiled = path.relative(repoRoot, compiledPath).split(path.sep).join('/');
  const relInput = path.relative(repoRoot, inputPath).split(path.sep).join('/');
  if (!fs.existsSync(compiledPath)) {
    violations.push({
      file: relCompiled,
      line: 1,
      rule: 'missing-compiled-css',
      message: `Missing compiled ${relCompiled}`,
    });
    return { violations, driftChecked: false };
  }

  const diskCss = fs.readFileSync(compiledPath, 'utf8');
  if (!diskCss.includes('tailwindcss v4')) {
    violations.push({
      file: relCompiled,
      line: 1,
      rule: 'missing-tailwind-banner',
      message: `${relCompiled} does not appear to be compiled by Tailwind CSS v4`,
    });
  }

  if (!fs.existsSync(TAILWIND_BIN)) {
    return { violations, driftChecked: false };
  }

  const tmpOut = path.join(os.tmpdir(), `birthseed-tw-drift-${label}-${process.pid}-${Date.now()}.css`);
  try {
    execFileSync(
      TAILWIND_BIN,
      ['-i', inputPath, '-o', tmpOut],
      { cwd: repoRoot, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024, stdio: ['ignore', 'pipe', 'pipe'] },
    );
    const freshCss = fs.readFileSync(tmpOut, 'utf8');
    if (freshCss !== diskCss) {
      violations.push({
        file: relCompiled,
        line: 1,
        rule: 'compiled-css-drift',
        message: `${relCompiled} is out of sync with ${relInput} — run ./design/node_modules/.bin/tailwindcss -i ${relInput} -o ${relCompiled}`,
      });
    }
    return { violations, driftChecked: true };
  } catch (err) {
    violations.push({
      file: relInput,
      line: 1,
      rule: 'tailwind-compile-error',
      message: `Tailwind CSS v4 compilation failed for ${relInput}: ${err.stderr || err.message}`,
    });
    return { violations, driftChecked: true };
  } finally {
    try {
      fs.unlinkSync(tmpOut);
    } catch {
      // ignore cleanup error
    }
  }
}

function checkCompiledDrift() {
  const webui = checkCompiledPairDrift(INPUT_CSS_PATH, COMPILED_CSS_PATH, 'webui');
  const site = checkCompiledPairDrift(SITE_INPUT_CSS_PATH, SITE_COMPILED_CSS_PATH, 'site');
  return {
    violations: [...webui.violations, ...site.violations],
    driftChecked: webui.driftChecked && site.driftChecked,
  };
}

function main() {
  const inputViolations = scanAuthoredCss(INPUT_CSS_PATH, true);
  const siteInputViolations = scanAuthoredCss(SITE_INPUT_CSS_PATH, true);
  const themeCssViolations = scanAuthoredCss(THEME_CSS_PATH, true);
  const { violations: parityViolations, tokenCount } = checkThemeParity(TOKENS_PATH, THEME_CSS_PATH);
  const inlineViolations = [...scanHtmlAndJsInlineStyles(INDEX_HTML_PATH, SRC_DIR), ...scanSiteStrictInlineStyles()];
  const {
    inputLoc,
    siteInputLoc,
    locViolations,
    arbitraryViolations,
    varViolations,
  } = checkTailwindUtilityInvariants(INPUT_CSS_PATH, THEME_CSS_PATH, INDEX_HTML_PATH, SRC_DIR, STORIES_DIR);
  const { violations: driftViolations, driftChecked } = checkCompiledDrift();

  const all = [
    ...inputViolations,
    ...siteInputViolations,
    ...themeCssViolations,
    ...parityViolations,
    ...inlineViolations,
    ...locViolations,
    ...arbitraryViolations,
    ...varViolations,
    ...driftViolations,
  ];

  console.log('=== Birthseed Zero-Magic-Values CSS & Tailwind v4 Drift Gate ===');
  console.log(`   - @theme tokens registered (design/tailwind.theme.css): ${tokenCount}`);
  console.log(`   - Authored CSS LOC WebUI (ceiling <= ${AUTHORED_CSS_LOC_CEILING}):              ${inputLoc}`);
  console.log(`   - Authored CSS LOC Site  (ceiling <= ${SITE_CSS_LOC_CEILING}):              ${siteInputLoc}`);
  console.log(`   - Authored CSS magic values (tailwind.input.css):       ${inputViolations.length}`);
  console.log(`   - Authored CSS magic values (site.tailwind.input.css):  ${siteInputViolations.length}`);
  console.log(`   - Theme CSS rule violations (tailwind.theme.css):       ${themeCssViolations.length}`);
  console.log(`   - Theme parity drift vs tokens.json (8 themes):         ${parityViolations.length}`);
  console.log(`   - HTML/TS/Site magic & inline styles:                   ${inlineViolations.length}`);
  console.log(`   - Tailwind arbitrary bracket utilities (ADR-0007):      ${arbitraryViolations.length}`);
  console.log(`   - Tailwind unregistered (--token) shorthands:           ${varViolations.length}`);
  console.log(`   - Compiled styles.css drift (${driftChecked ? 'verified via CLI' : 'CLI unavailable'}):       ${driftViolations.length}`);
  console.log('');

  if (all.length > 0) {
    for (const v of all.slice(0, 60)) {
      console.log(`   [FAIL] ${v.file}:${v.line} [${v.rule}] ${v.message}`);
    }
    if (all.length > 60) {
      console.log(`   ... +${all.length - 60} more violation(s)`);
    }
    console.log('');
    console.log(`Total violations: ${all.length}`);
    process.exit(1);
  }

  console.log('Total violations: 0');
}

main();
