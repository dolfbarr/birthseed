import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  SHORTCUT_CONTEXTS,
  SHORTCUT_REGISTRY,
  OVERLAPPING_CONTEXT_PAIRS,
  detectShortcutCollisions,
  formatKeycap,
  getShortcutsHelpRows,
  isEditableEventTarget,
  matchShortcutEvent,
} from '../../internal/webui/assets/js/shortcuts_registry.js';
import { bindInfoPopovers } from '../../internal/webui/assets/js/ui_kit.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '../..');

test('shortcuts_registry: zero collisions within any context or overlapping context pair', () => {
  assert.deepEqual(
    SHORTCUT_CONTEXTS,
    ['electron_menu', 'global', 'workstation', 'modal', 'interrupt', 'tutorial'],
  );
  assert.deepEqual(OVERLAPPING_CONTEXT_PAIRS, [
    ['electron_menu', 'global'],
    ['electron_menu', 'workstation'],
    ['global', 'workstation'],
  ]);
  assert.deepEqual(detectShortcutCollisions(SHORTCUT_REGISTRY), []);

  // Verify collision detector catches both intra-context and overlapping-context clashes
  const injectedIntra = [
    ...SHORTCUT_REGISTRY,
    { ...SHORTCUT_REGISTRY[0], id: 'dup_zoom_in' },
  ];
  assert.ok(
    detectShortcutCollisions(injectedIntra).some((c) => c.includes('intra-context collision')),
    'must catch intra-context collisions',
  );

  const injectedCross = [
    ...SHORTCUT_REGISTRY,
    {
      ...SHORTCUT_REGISTRY.find((s) => s.id === 'command_palette_mod'),
      id: 'cross_conflict',
      context: 'workstation',
      scope: 'workstation',
    },
  ];
  assert.ok(
    detectShortcutCollisions(injectedCross).some((c) => c.includes('overlapping-context collision')),
    'must catch overlapping-context collisions',
  );
});

test('shortcuts_registry: 100% parity with canonical design/shortcuts.json and Electron shortcuts.ts', () => {
  const canonical = JSON.parse(
    fs.readFileSync(path.join(REPO_ROOT, 'design', 'shortcuts.json'), 'utf8'),
  );
  assert.deepEqual(SHORTCUT_REGISTRY, canonical.shortcuts, 'WebUI registry must match design/shortcuts.json 1:1');

  const electronTs = fs.readFileSync(
    path.join(REPO_ROOT, 'desktop', 'electron', 'src', 'shortcuts.ts'),
    'utf8',
  );
  for (const def of canonical.shortcuts) {
    assert.ok(
      electronTs.includes(`id: '${def.id}'`),
      `desktop/electron/src/shortcuts.ts missing shortcut id "${def.id}"`,
    );
    assert.ok(
      electronTs.includes(`code: '${def.code}'`),
      `desktop/electron/src/shortcuts.ts missing code "${def.code}" for "${def.id}"`,
    );
  }
});

test('shortcuts_registry: RU ЙЦУКЕН Slash vs Period separation and strict modifier hygiene', () => {
  // On RU ЙЦУКЕН layout, physical Slash emits e.key === '.'
  const ruSlashEvent = { code: 'Slash', key: '.', shiftKey: false, ctrlKey: false, metaKey: false, altKey: false };
  assert.equal(matchShortcutEvent('command_palette_slash', ruSlashEvent), true);
  assert.equal(matchShortcutEvent('advance_month', ruSlashEvent), false);

  // Physical Period emits Cyrillic 'ю' on RU ЙЦУКЕН
  const ruPeriodEvent = { code: 'Period', key: 'ю', shiftKey: false, ctrlKey: false, metaKey: false, altKey: false };
  assert.equal(matchShortcutEvent('advance_month', ruPeriodEvent), true);
  assert.equal(matchShortcutEvent('command_palette_slash', ruPeriodEvent), false);

  // Shift+Slash / '?' opens shortcuts help and not command palette
  const helpEvent = { code: 'Slash', key: '?', shiftKey: true, ctrlKey: false, metaKey: false, altKey: false };
  assert.equal(matchShortcutEvent('shortcuts_help', helpEvent), true);
  assert.equal(matchShortcutEvent('command_palette_slash', helpEvent), false);

  // Alt modifier MUST block every workstation & global shortcut
  const altBlocked = [
    ['vitals_inspector', { code: 'KeyW', key: 'w', altKey: true }],
    ['toggle_book_chronicle', { code: 'KeyB', key: 'b', altKey: true }],
    ['timelines_t', { code: 'KeyT', key: 't', altKey: true }],
    ['command_palette_mod', { code: 'KeyK', key: 'k', ctrlKey: true, altKey: true }],
    ['quick_save_mod', { code: 'KeyS', key: 's', ctrlKey: true, altKey: true }],
    ['toggle_play', { code: 'Space', key: ' ', altKey: true }],
    ['settings_f2', { code: 'F2', key: 'F2', altKey: true }],
    ['quick_save_f5', { code: 'F5', key: 'F5', altKey: true }],
    ['timelines_f6', { code: 'F6', key: 'F6', altKey: true }],
    ['save_load_manager', { code: 'F9', key: 'F9', altKey: true }],
  ];
  for (const [id, evt] of altBlocked) {
    assert.equal(matchShortcutEvent(id, evt), false, `${id} must ignore Alt-modified event`);
  }

  // Editable target helper
  assert.equal(isEditableEventTarget({ tagName: 'INPUT' }), true);
  assert.equal(isEditableEventTarget({ tagName: 'textarea' }), true);
  assert.equal(isEditableEventTarget({ tagName: 'SELECT' }), true);
  assert.equal(isEditableEventTarget({ tagName: 'DIV', isContentEditable: true }), true);
  assert.equal(isEditableEventTarget({ tagName: 'BUTTON' }), false);
  assert.equal(isEditableEventTarget(null), false);
});

test('shortcuts_registry: getShortcutsHelpRows renders platform keycaps and complete EN/RU rows without English leaks in RU', () => {
  assert.equal(formatKeycap('{mod}+K / /', false), 'Ctrl+K / /');
  assert.equal(formatKeycap('{mod}+K / /', true), '⌘+K / /');

  const enWinRows = getShortcutsHelpRows('en', false);
  const enMacRows = getShortcutsHelpRows('en', true);
  const ruWinRows = getShortcutsHelpRows('ru', false);

  assert.equal(enWinRows.length, enMacRows.length);
  assert.equal(enWinRows.length, ruWinRows.length);

  const enKeys = enWinRows.map(([k]) => k);
  const macKeys = enMacRows.map(([k]) => k);
  assert.ok(enKeys.includes('Ctrl+='), 'must list Electron Zoom In');
  assert.ok(enKeys.includes('Ctrl+-'), 'must list Electron Zoom Out');
  assert.ok(enKeys.includes('Ctrl+0'), 'must list Electron Reset Zoom');
  assert.ok(macKeys.includes('⌘+='), 'macOS must render ⌘+=');
  assert.ok(enKeys.includes('Enter'), 'must list Actions Palette Enter');
  assert.ok(enKeys.includes('← / → / Enter / Esc'), 'must list Tutorial controls');
  assert.ok(
    enWinRows.some(([, desc]) => desc.includes('Vitals Inspector')),
    'must list Vitals 1-5 tab switcher',
  );

  for (const [, desc] of ruWinRows) {
    assert.match(desc, /[А-Яа-яЁё]/, `RU shortcut description must be Cyrillic: "${desc}"`);
    assert.ok(!/\b(?:Zoom|Open|Toggle|Desktop|Tutorial|Switch|Choose)\b/i.test(desc), `RU shortcut description leaked English: "${desc}"`);
  }
});

test('ui_kit: Escape on active info popover prevents default and stops immediate propagation so Main Menu does not open', () => {
  const prevDoc = globalThis.document;
  const prevWin = globalThis.window;

  const listeners = { click: [], keydown: [] };
  const makeNode = (tag) => ({
    tagName: tag.toUpperCase(),
    className: '',
    dataset: {},
    style: {},
    attrs: {},
    children: [],
    parent: null,
    innerHTML: '',
    appendChild(child) { child.parent = this; this.children.push(child); return child; },
    remove() {
      if (this.parent) {
        const idx = this.parent.children.indexOf(this);
        if (idx >= 0) this.parent.children.splice(idx, 1);
      }
    },
    contains(t) { return t === this || this.children.includes(t); },
    closest(sel) { return sel === '.tip-btn' && this.className === 'tip-btn' ? this : null; },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    getAttribute(k) { return this.attrs[k] ?? null; },
    getBoundingClientRect() { return { top: 40, bottom: 60, left: 40, right: 60, width: 20, height: 20 }; },
  });
  const body = makeNode('body');
  globalThis.window = { innerWidth: 1280, innerHeight: 800 };
  globalThis.document = {
    body,
    createElement: (tag) => makeNode(tag),
    addEventListener(type, fn, capture) {
      if (!listeners[type]) listeners[type] = [];
      listeners[type].push({ fn, capture: Boolean(capture) });
    },
  };

  try {
    let mainMenuOpened = false;
    // Register bubble-phase listener FIRST (just like main.js wireEvents() runs before bootstrap()!)
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !e.defaultPrevented) {
        mainMenuOpened = true;
      }
    });

    // Register popover handler AFTER (just like bootstrap() -> bindInfoPopovers())
    bindInfoPopovers(() => 'en');

    const tipBtn = makeNode('button');
    tipBtn.className = 'tip-btn';
    tipBtn.dataset = { tipTitle: 'Load', tipWhat: 'Monthly capacity' };
    for (const h of listeners.click) {
      h.fn({ target: tipBtn, stopPropagation() {} });
    }
    assert.equal(body.children.length, 1, 'popover should be mounted');

    // Dispatch Escape honoring capture-phase before bubble-phase + stopImmediatePropagation
    const evt = {
      key: 'Escape',
      defaultPrevented: false,
      stopped: false,
      preventDefault() { this.defaultPrevented = true; },
      stopImmediatePropagation() { this.stopped = true; },
    };
    const ordered = [
      ...listeners.keydown.filter((h) => h.capture),
      ...listeners.keydown.filter((h) => !h.capture),
    ];
    for (const h of ordered) {
      h.fn(evt);
      if (evt.stopped) break;
    }

    assert.equal(evt.defaultPrevented, true, 'Escape must call preventDefault()');
    assert.equal(evt.stopped, true, 'Escape must call stopImmediatePropagation()');
    assert.equal(body.children.length, 0, 'popover must close on Escape');
    assert.equal(mainMenuOpened, false, 'Main Menu MUST NOT open when closing an active popover with Escape');
  } finally {
    globalThis.document = prevDoc;
    globalThis.window = prevWin;
  }
});
