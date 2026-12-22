#!/usr/bin/env node
/* Zero-dependency V8 JS/TS Coverage Merger & Threshold Gate (>= 80% default)
 * Merges Node NODE_V8_COVERAGE JSONs + Playwright Chromium/Electron page.coverage.stopJSCoverage() JSONs
 * across all internal/webui/assets/js/*.js (and optionally desktop/electron/dist/*.js).
 */
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

function parseArgs(argv) {
  let minPct = 80;
  let includeElectron = false;
  const dirs = [];
  for (const arg of argv) {
    if (arg.startsWith('--min=')) {
      minPct = Number(arg.slice('--min='.length));
    } else if (arg === '--include-electron') {
      includeElectron = true;
    } else if (arg.startsWith('--dir=')) {
      dirs.push(path.resolve(arg.slice('--dir='.length)));
    }
  }
  return { minPct, includeElectron, dirs };
}

function mapUrlToRelPath(rawUrl) {
  if (!rawUrl || typeof rawUrl !== 'string') return null;
  let clean = rawUrl.split('?')[0].split('#')[0];
  if (clean.startsWith('http://127.0.0.1:') || clean.startsWith('http://localhost:')) {
    const idx = clean.indexOf('/js/');
    if (idx !== -1) {
      return `internal/webui/assets${clean.slice(idx)}`;
    }
    return null;
  }
  if (clean.startsWith('file://')) {
    try {
      clean = fileURLToPath(clean);
    } catch {
      return null;
    }
  }
  const abs = path.resolve(clean);
  if (!abs.startsWith(repoRoot + path.sep)) return null;
  return path.relative(repoRoot, abs).split(path.sep).join('/');
}

function computeLineTable(src) {
  const lines = src.split('\n');
  const out = [];
  let offset = 0;
  let inBlockComment = false;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const start = offset;
    const end = offset + Buffer.byteLength(line, 'utf8');
    offset = end + 1; // '\n'

    let trimmed = line.trim();
    let isCode = true;
    if (inBlockComment) {
      isCode = false;
      const closeIdx = trimmed.indexOf('*/');
      if (closeIdx !== -1) {
        inBlockComment = false;
        trimmed = trimmed.slice(closeIdx + 2).trim();
        if (trimmed && !trimmed.startsWith('//')) isCode = true;
      }
    } else if (!trimmed || trimmed.startsWith('//')) {
      isCode = false;
    } else if (trimmed.startsWith('/*')) {
      isCode = false;
      const closeIdx = trimmed.indexOf('*/', 2);
      if (closeIdx === -1) {
        inBlockComment = true;
      } else {
        const rest = trimmed.slice(closeIdx + 2).trim();
        if (rest && !rest.startsWith('//')) isCode = true;
      }
    }
    // Skip pure punctuation / brace-only / static import-export framing lines that V8 never emits instructions for
    if (isCode) {
      if (/^[{}()[\],;]+$/.test(trimmed)) isCode = false;
      else if (/^(import|export)\s*\{?\s*$/.test(trimmed)) isCode = false;
      else if (/^\}\s*from\s*['"][^'"]+['"];?$/.test(trimmed)) isCode = false;
      else if (/^import\s+[\w*\s{},]+\s+from\s+['"][^'"]+['"];?$/.test(trimmed)) isCode = false;
      else if (/^else\s*\{?$/.test(trimmed) || /^\}\s*else\s*\{?$/.test(trimmed)) isCode = false;
      else if (/^\}\s*catch(\s*\([^)]*\))?\s*\{?$/.test(trimmed) || /^\}\s*finally\s*\{?$/.test(trimmed)) isCode = false;
      else if (/^[A-Za-z0-9_$]+,?$/.test(trimmed)) isCode = false;
      else if (/^['"][^'"]+['"],?$/.test(trimmed)) isCode = false;
    }

    const leadSpaces = line.length - line.trimStart().length;
    const probeOffset = start + Buffer.byteLength(line.slice(0, leadSpaces), 'utf8');
    out.push({ lineNo: i + 1, start, end, probeOffset, isCode, text: trimmed });
  }
  return out;
}

// Evaluate which code lines were executed in a single V8 ScriptCoverage record.
// V8 ranges are nested: the innermost (smallest) range covering probeOffset determines count.
function markCoveredLinesForScript(lineTable, functions, coveredSet) {
  const flatRanges = [];
  for (const fn of functions || []) {
    for (const r of fn.ranges || []) {
      if (r.endOffset > r.startOffset) {
        flatRanges.push(r);
      }
    }
  }
  if (!flatRanges.length) return;
  // Sort by smallest span first so first match is the innermost range
  flatRanges.sort((a, b) => (a.endOffset - a.startOffset) - (b.endOffset - b.startOffset));

  for (const ln of lineTable) {
    if (!ln.isCode || coveredSet.has(ln.lineNo)) continue;
    const p = ln.probeOffset;
    for (let i = 0; i < flatRanges.length; i++) {
      const r = flatRanges[i];
      if (p >= r.startOffset && p < r.endOffset) {
        if (r.count > 0) coveredSet.add(ln.lineNo);
        break;
      }
    }
  }
}

function collectJsonFiles(dir) {
  if (!fs.existsSync(dir)) return [];
  const results = [];
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) results.push(...collectJsonFiles(full));
    else if (ent.isFile() && ent.name.endsWith('.json')) results.push(full);
  }
  return results;
}

function main() {
  const { minPct, includeElectron, dirs } = parseArgs(process.argv.slice(2));
  if (!dirs.length) {
    console.error('Usage: node scripts/check_js_coverage.mjs --dir=<v8-cov-dir> [--dir=...] [--min=80] [--include-electron]');
    process.exit(2);
  }

  // Enumerate all canonical JS targets so untouched files are counted at 0%
  const targets = new Map();
  const webuiJsDir = path.join(repoRoot, 'internal/webui/assets/js');
  for (const f of fs.readdirSync(webuiJsDir).sort()) {
    if (f.endsWith('.js')) {
      const rel = `internal/webui/assets/js/${f}`;
      const src = fs.readFileSync(path.join(webuiJsDir, f), 'utf8');
      targets.set(rel, { rel, lineTable: computeLineTable(src), covered: new Set() });
    }
  }
  if (includeElectron) {
    const elecDistDir = path.join(repoRoot, 'desktop/electron/dist');
    if (fs.existsSync(elecDistDir)) {
      for (const f of fs.readdirSync(elecDistDir).sort()) {
        if (f.endsWith('.js')) {
          const rel = `desktop/electron/dist/${f}`;
          const src = fs.readFileSync(path.join(elecDistDir, f), 'utf8');
          targets.set(rel, { rel, lineTable: computeLineTable(src), covered: new Set() });
        }
      }
    }
  }

  let jsonCount = 0;
  for (const d of dirs) {
    for (const file of collectJsonFiles(d)) {
      jsonCount++;
      let parsed;
      try {
        parsed = JSON.parse(fs.readFileSync(file, 'utf8'));
      } catch {
        continue;
      }
      const entries = Array.isArray(parsed) ? parsed : Array.isArray(parsed.result) ? parsed.result : [];
      for (const entry of entries) {
        const rel = mapUrlToRelPath(entry.url);
        if (!rel || !targets.has(rel)) continue;
        const target = targets.get(rel);
        markCoveredLinesForScript(target.lineTable, entry.functions, target.covered);
      }
    }
  }

  let totalLines = 0;
  let totalCovered = 0;
  console.log(`Merged ${jsonCount} V8 coverage artifact(s)`);
  console.log(`${'FILE'.padEnd(46)} ${'COV'.padStart(7)}  ${'LINES'.padStart(11)}  STATUS`);
  console.log('-'.repeat(76));
  for (const [rel, t] of targets.entries()) {
    const codeLines = t.lineTable.filter((l) => l.isCode);
    const total = codeLines.length;
    const cov = t.covered.size;
    totalLines += total;
    totalCovered += cov;
    const pct = total > 0 ? (cov / total) * 100 : 100;
    const status = pct >= minPct ? 'OK' : 'LOW';
    console.log(`${rel.padEnd(46)} ${pct.toFixed(1).padStart(6)}%  ${`${cov}/${total}`.padStart(11)}  ${status}`);
  }
  console.log('-'.repeat(76));
  const totalPct = totalLines > 0 ? (totalCovered / totalLines) * 100 : 0;
  const pass = totalPct >= minPct;
  console.log(`TOTAL JS LINE COVERAGE: ${totalPct.toFixed(2)}% (${totalCovered}/${totalLines})  MIN: ${minPct.toFixed(1)}%  [${pass ? 'PASS' : 'FAIL'}]`);

  if (!pass) {
    console.error(`\nERROR: JS line coverage ${totalPct.toFixed(2)}% is below required floor ${minPct.toFixed(1)}%`);
    process.exit(1);
  }
}

main();
