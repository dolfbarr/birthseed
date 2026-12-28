#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const errors = [];
const read = (rel) => fs.readFileSync(path.join(root, rel), 'utf8');
const cmpSemver = (a, b) => (a[0] - b[0]) || (a[1] - b[1]) || (a[2] - b[2]);

function satisfiesRange(ver, expr) {
  for (const part of expr.trim().split(/\s+/)) {
    const m = part.match(/^(>=|<=|>|<|=)?(\d+)\.(\d+)\.(\d+)$/);
    if (!m) return false;
    const op = m[1] || '=';
    const c = cmpSemver(ver, [+m[2], +m[3], +m[4]]);
    if ((op === '>=' && c < 0) || (op === '<=' && c > 0) || (op === '>' && c <= 0) || (op === '<' && c >= 0) || (op === '=' && c !== 0)) return false;
  }
  return true;
}

// 1. Extract SimVersion from internal/sim/engine.go
const engineSrc = read('internal/sim/engine.go');
const simMatch = engineSrc.match(/^const\s+SimVersion\s*=\s*"(\d+)\.(\d+)\.(\d+)"/m);
if (!simMatch) {
  console.error('[check_docs_sync] FAIL: could not parse SimVersion from internal/sim/engine.go');
  process.exit(1);
}
const simVer = [+simMatch[1], +simMatch[2], +simMatch[3]];
const simStr = `${simVer[0]}.${simVer[1]}.${simVer[2]}`;
const majorMinor = `v${simVer[0]}.${simVer[1]}`;

// 2. README.md & SECURITY.md reference current SimVersion major.minor
for (const rel of ['README.md', 'SECURITY.md']) {
  if (!read(rel).includes(majorMinor)) {
    errors.push(`[version-drift] ${rel} does not reference current SimVersion minor ${majorMinor} (${simStr})`);
  }
}

// 3. docs/modding/PACK_SDK_GUIDE.md engine_compat accepts current SimVersion
const packGuide = read('docs/modding/PACK_SDK_GUIDE.md');
const compatMatch = packGuide.match(/engine_compat:\s*"([^"]+)"/);
if (!compatMatch) {
  errors.push('[pack-sdk] docs/modding/PACK_SDK_GUIDE.md missing engine_compat example');
} else if (!satisfiesRange(simVer, compatMatch[1])) {
  errors.push(`[pack-sdk] PACK_SDK_GUIDE.md engine_compat "${compatMatch[1]}" rejects SimVersion ${simStr}`);
}

// 4. Zero unindexed .md files in docs/design/
const designIndex = read('docs/design/INDEX.md');
for (const name of fs.readdirSync(path.join(root, 'docs/design')).sort()) {
  if (!name.endsWith('.md') || name === 'INDEX.md') continue;
  if (!designIndex.includes(name)) {
    errors.push(`[unindexed-design-doc] docs/design/${name} is missing from docs/design/INDEX.md`);
  }
}

// 5. Zero banned RED dataset tokens in active non-historical docs (excluding explicit ban lists)
const activeDocs = [
  'README.md', 'SECURITY.md', 'CONTRIBUTING.md', 'AGENTS.md',
  'docs/INDEX.md', 'docs/modding/PACK_SDK_GUIDE.md',
  'docs/engineering/LOCAL_SETUP.md', 'docs/engineering/RELEASE_AND_PLAYTEST_RUNBOOK.md',
  'docs/engineering/TECH_STACK.md', 'docs/engineering/CICD_AND_QUALITY_GATES.md',
  'docs/engineering/GIT_AND_GH_WORKFLOW.md', 'docs/engineering/DATA_SOURCES.md',
  'docs/engineering/MUTATION_TESTING_BASELINE.md',
  'docs/design/INDEX.md',
  'docs/design/V2250_LIVING_CIRCLES_HOSTING_DREAM_VENTURES_SPEC.md',
  'docs/design/V2260_DEEP_COMPUTATIONAL_ENGINE_AND_GLOBAL_DATA_SPEC.md',
  'docs/design/V2270_ALMANAC_OPEN_DATA_ENCYCLOPEDIA_SPEC.md',
  'docs/design/V2220_PROCEDURAL_AUDIO_AND_GLOBAL_LOCALES_SPEC.md',
];
const bannedRe = /\b(v-dem|ipu\s+parline)\b/i;
const exclusionRe = /\b(ban|banned|hard-ban|hard-bans|forbid|forbidden|zero|excl|exclude|excluding|never|prohibit|replaced|retir)/i;
for (const rel of activeDocs) {
  read(rel).split('\n').forEach((line, idx) => {
    const m = line.match(bannedRe);
    if (m && !exclusionRe.test(line)) {
      errors.push(`[banned-red-token] ${rel}:${idx + 1} references banned RED source "${m[0]}"`);
    }
  });
}

// 6. Zero broken relative file links in README.md, docs/INDEX.md, and docs/design/INDEX.md
const linkFiles = ['README.md', 'docs/INDEX.md', 'docs/design/INDEX.md'];
const linkRe = /!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g;
for (const rel of linkFiles) {
  const baseDir = path.dirname(path.join(root, rel));
  const text = read(rel);
  for (const m of text.matchAll(linkRe)) {
    const raw = m[1];
    if (/^(https?:|mailto:|#)/.test(raw)) continue;
    const clean = decodeURIComponent(raw.split('#')[0].split('?')[0]);
    if (!clean) continue;
    const target = path.resolve(baseDir, clean);
    if (!fs.existsSync(target)) {
      errors.push(`[broken-link] ${rel} -> ${raw} (resolved: ${path.relative(root, target)})`);
    }
  }
}

if (errors.length > 0) {
  for (const err of errors) console.error(`[check_docs_sync] FAIL: ${err}`);
  process.exit(1);
}
console.log(`[check_docs_sync] PASS: SimVersion=${simStr}, PACK_SDK_GUIDE compat="${compatMatch[1]}", docs/design/ indexed, ${activeDocs.length} active docs clean, ${linkFiles.length} link roots verified.`);
