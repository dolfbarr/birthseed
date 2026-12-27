import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  cx,
  TW,
  btnClass,
  pillClass,
  chronRowClass,
  barFillClass,
  toastChipClass,
  notifItemClass,
  calloutClass,
  modalSizeClass,
} from '../../internal/webui/assets/js/tw_classes.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

const INPUT_CSS = path.join(repoRoot, 'design/tailwind.input.css');
const THEME_CSS = path.join(repoRoot, 'design/tailwind.theme.css');
const INDEX_HTML = path.join(repoRoot, 'internal/webui/assets/index.html');
const SRC_DIR = path.join(repoRoot, 'internal/webui/src');
const STORIES_DIR = path.join(repoRoot, 'storybook/stories');

const ARBITRARY_RE = /(?:^|[\s"'`:!])(-?(?:[a-z][a-z0-9]*-)+)\[([^\]]+)\]/g;
const VAR_SHORTHAND_RE = /(?<!var|theme)\((?:[a-z-]+:)?(--[a-zA-Z0-9_-]+)\)/g;

function walkTs(dir, out = []) {
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) {
      if (ent.name === 'types' || ent.name === 'node_modules') continue;
      walkTs(full, out);
    } else if (ent.isFile() && ent.name.endsWith('.ts') && !ent.name.endsWith('.d.ts')) {
      out.push(full);
    }
  }
  return out;
}

test('ADR-0007 §2.3: design/tailwind.input.css stays strictly <= 250 LOC and @layer components uses pure @apply', () => {
  const src = fs.readFileSync(INPUT_CSS, 'utf8');
  const loc = src.split('\n').length - (src.endsWith('\n') ? 1 : 0);
  assert.ok(loc <= 250, `Expected design/tailwind.input.css <= 250 LOC, got ${loc}`);

  const compStart = src.indexOf('@layer components {');
  assert.ok(compStart >= 0, 'design/tailwind.input.css must define @layer components');
  let depth = 0;
  let compEnd = -1;
  for (let i = compStart; i < src.length; i += 1) {
    if (src[i] === '{') depth += 1;
    else if (src[i] === '}') {
      depth -= 1;
      if (depth === 0) {
        compEnd = i;
        break;
      }
    }
  }
  assert.ok(compEnd > compStart, 'unterminated @layer components block');
  const compBody = src.slice(compStart + '@layer components {'.length, compEnd);
  const ruleRe = /\{([^}]*)\}/g;
  let m;
  let ruleCount = 0;
  while ((m = ruleRe.exec(compBody)) !== null) {
    ruleCount += 1;
    const inner = m[1].trim();
    const stmts = inner.split(';').map((s) => s.trim()).filter(Boolean);
    assert.ok(stmts.length > 0, 'empty rule in @layer components');
    for (const stmt of stmts) {
      assert.ok(stmt.startsWith('@apply '), `non-@apply declaration in @layer components: ${stmt}`);
    }
  }
  assert.ok(ruleCount >= 20, `expected >= 20 @apply shims in @layer components, got ${ruleCount}`);
});

test('ADR-0007 §2.5: zero Tailwind arbitrary bracket utilities and 100% registered (--token) shorthands across HTML, TS, Stories, and input CSS', () => {
  const themeSrc = fs.readFileSync(THEME_CSS, 'utf8');
  const declaredVars = new Set();
  for (const m of themeSrc.matchAll(/(--[a-zA-Z0-9_-]+)\s*:/g)) {
    declaredVars.add(m[1]);
  }
  assert.ok(declaredVars.size >= 350, `expected >= 350 declared tokens in tailwind.theme.css, got ${declaredVars.size}`);

  const files = [INPUT_CSS, INDEX_HTML, ...walkTs(SRC_DIR), ...walkTs(STORIES_DIR)];
  const arbitraryHits = [];
  const unknownVars = [];

  for (const absPath of files) {
    const rel = path.relative(repoRoot, absPath).split(path.sep).join('/');
    const lines = fs.readFileSync(absPath, 'utf8').split('\n');
    for (let i = 0; i < lines.length; i += 1) {
      const line = lines[i];
      const trimmed = line.trim();
      if (trimmed.startsWith('//') || trimmed.startsWith('*') || trimmed.startsWith('/*') || trimmed.startsWith('<!--')) {
        continue;
      }
      for (const m of line.matchAll(ARBITRARY_RE)) {
        arbitraryHits.push(`${rel}:${i + 1} ${m[1]}[${m[2]}]`);
      }
      for (const vm of line.matchAll(VAR_SHORTHAND_RE)) {
        if (!declaredVars.has(vm[1])) {
          unknownVars.push(`${rel}:${i + 1} (${vm[1]})`);
        }
      }
    }
  }

  assert.deepEqual(arbitraryHits, [], `Found forbidden Tailwind arbitrary bracket values: ${arbitraryHits.join(', ')}`);
  assert.deepEqual(unknownVars, [], `Found unregistered (--token) shorthands: ${unknownVars.join(', ')}`);
});

test('ADR-0007 §2.1: tw_classes.js deterministic composition and variant builders cover all presets', () => {
  assert.equal(cx('a', false, null, undefined, '  b  ', ''), 'a b');
  assert.ok(TW.card.startsWith('card '));

  assert.ok(btnClass().includes('cmd-btn') && btnClass().includes('bg-surface'));
  assert.ok(btnClass({ variant: 'primary', compact: true, card: true, locked: true, activeToggle: true, loading: true, extra: 'x' }).includes('cmd-primary'));
  assert.ok(btnClass({ variant: 'ghost' }).includes('cmd-ghost'));
  assert.ok(btnClass({ variant: 'danger' }).includes('cmd-danger'));
  assert.ok(btnClass({ variant: 'icon' }).includes('icon-only'));
  assert.ok(btnClass({ variant: 'save-cta' }).includes('cmd-save-cta'));

  assert.ok(pillClass().startsWith('pill '));
  assert.ok(pillClass({ kind: 'badge', tone: 'pos', trunc: true, wrap: true, extra: 'e' }).startsWith('badge '));
  for (const tone of ['neutral', 'neg', 'warn', 'accent', 'crit', 'subtle']) {
    assert.ok(pillClass({ tone }).includes('pill'));
  }

  for (const sent of ['positive', 'negative', 'warning', 'neutral']) {
    for (const imp of ['routine', 'notable', 'milestone']) {
      const cls = chronRowClass(sent, imp, { isNote: imp === 'routine', extra: 'x' });
      assert.ok(cls.includes(`chron-sent-${sent}`) && cls.includes(`chron-imp-${imp}`));
    }
  }
  assert.ok(chronRowClass().includes('chron-sent-neutral'));

  for (const tone of ['healthy', 'secondary', 'caution', 'critical', 'accent']) {
    assert.ok(barFillClass(tone, 'x').includes(`bar-fill ${tone}`));
  }
  assert.ok(barFillClass().includes('bar-fill accent'));

  for (const kind of ['info', 'error', 'milestone']) {
    assert.ok(toastChipClass(kind, 'x').includes('toast-chip'));
  }
  assert.ok(toastChipClass().includes('toast-chip'));

  for (const severity of ['info', 'error', 'warning', 'milestone', 'opportunity']) {
    assert.ok(notifItemClass({ severity, unread: severity === 'info', extra: 'x' }).includes('notif-item'));
  }
  assert.ok(notifItemClass().includes('notif-item'));

  for (const tone of ['neutral', 'positive', 'negative', 'warning', 'accent']) {
    assert.ok(calloutClass(tone, 'x').includes('rounded-md'));
  }
  assert.ok(calloutClass().includes('bg-surface-2'));

  for (const preset of ['standard', 'narrow', 'settings', 'vitals', 'actions', 'saveload', 'launch', 'death', 'interrupt']) {
    assert.ok(modalSizeClass(preset, 'x').includes('modal-dialog'));
  }
  assert.ok(modalSizeClass().includes('w-(--modal-w-standard)'));
});
