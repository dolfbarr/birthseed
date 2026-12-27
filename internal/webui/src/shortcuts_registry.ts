/* Canonical Typed-Shape Shortcut Registry synchronized 1:1 with design/shortcuts.json & Electron shortcuts.ts (ADR-0005 / v4.3.0) */

import type { ShortcutContext, ShortcutDef } from './types/app.js';

export interface KeyboardEventLike {
  altKey?: boolean;
  ctrlKey?: boolean;
  metaKey?: boolean;
  shiftKey?: boolean;
  code?: string;
  key?: string;
}

export interface EditableTargetLike {
  tagName?: string;
  isContentEditable?: boolean;
}

/** @testExport */
export const SHORTCUT_CONTEXTS: readonly ShortcutContext[] = Object.freeze([
  'electron_menu',
  'global',
  'workstation',
  'modal',
  'interrupt',
  'tutorial',
] as const);

/** @testExport */
export const OVERLAPPING_CONTEXT_PAIRS: readonly (readonly [ShortcutContext, ShortcutContext])[] = Object.freeze([
  ['electron_menu', 'global'],
  ['electron_menu', 'workstation'],
  ['global', 'workstation'],
] as const);

/** @testExport */
export const SHORTCUT_REGISTRY: readonly ShortcutDef[] = Object.freeze([
  {
    id: 'zoom_in',
    context: 'electron_menu',
    scope: 'window',
    accelerator: 'CmdOrCtrl+=',
    code: 'Equal',
    keys: ['=', '+'],
    mod: 'primary',
    helpGroup: 'zoom_in',
    helpOrder: 130,
    keycap: '{mod}+=',
    label_en: 'Zoom In (Desktop)',
    label_ru: 'Увеличить масштаб окна',
  },
  {
    id: 'zoom_out',
    context: 'electron_menu',
    scope: 'window',
    accelerator: 'CmdOrCtrl+-',
    code: 'Minus',
    keys: ['-'],
    mod: 'primary',
    helpGroup: 'zoom_out',
    helpOrder: 131,
    keycap: '{mod}+-',
    label_en: 'Zoom Out (Desktop)',
    label_ru: 'Уменьшить масштаб окна',
  },
  {
    id: 'zoom_reset',
    context: 'electron_menu',
    scope: 'window',
    accelerator: 'CmdOrCtrl+0',
    code: 'Digit0',
    keys: ['0'],
    mod: 'primary',
    helpGroup: 'zoom_reset',
    helpOrder: 132,
    keycap: '{mod}+0',
    label_en: 'Reset Zoom to Actual Size (Desktop)',
    label_ru: 'Сбросить масштаб до 100%',
  },
  {
    id: 'command_palette_mod',
    context: 'global',
    scope: 'app',
    code: 'KeyK',
    keys: ['k', 'K'],
    mod: 'primary',
    helpGroup: 'command_palette',
    helpOrder: 40,
    keycap: '{mod}+K / /',
    label_en: 'Open Action Command Palette',
    label_ru: 'Открыть палитру действий',
  },
  {
    id: 'quick_save_mod',
    context: 'global',
    scope: 'app',
    code: 'KeyS',
    keys: ['s', 'S'],
    mod: 'primary',
    helpGroup: 'quick_save',
    helpOrder: 60,
    keycap: 'F5 / {mod}+S',
    label_en: 'Quick Save Current Life',
    label_ru: 'Быстрое сохранение текущей жизни',
  },
  {
    id: 'toggle_play',
    context: 'workstation',
    scope: 'workstation',
    code: 'Space',
    keys: [' '],
    mod: 'none',
    helpGroup: 'toggle_play',
    helpOrder: 10,
    keycap: 'Space',
    label_en: 'Toggle Play / Pause',
    label_ru: 'Старт / Пауза автопрокрутки времени',
  },
  {
    id: 'speed_1',
    context: 'workstation',
    scope: 'workstation',
    code: 'Digit1',
    keys: ['1'],
    mod: 'none',
    helpGroup: 'playback_speed',
    helpOrder: 20,
    keycap: '1 – 5',
    label_en: 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)',
    label_ru: 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)',
  },
  {
    id: 'speed_2',
    context: 'workstation',
    scope: 'workstation',
    code: 'Digit2',
    keys: ['2'],
    mod: 'none',
    helpGroup: 'playback_speed',
    helpOrder: 20,
    keycap: '1 – 5',
    label_en: 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)',
    label_ru: 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)',
  },
  {
    id: 'speed_3',
    context: 'workstation',
    scope: 'workstation',
    code: 'Digit3',
    keys: ['3'],
    mod: 'none',
    helpGroup: 'playback_speed',
    helpOrder: 20,
    keycap: '1 – 5',
    label_en: 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)',
    label_ru: 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)',
  },
  {
    id: 'speed_4',
    context: 'workstation',
    scope: 'workstation',
    code: 'Digit4',
    keys: ['4'],
    mod: 'none',
    helpGroup: 'playback_speed',
    helpOrder: 20,
    keycap: '1 – 5',
    label_en: 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)',
    label_ru: 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)',
  },
  {
    id: 'speed_5',
    context: 'workstation',
    scope: 'workstation',
    code: 'Digit5',
    keys: ['5'],
    mod: 'none',
    helpGroup: 'playback_speed',
    helpOrder: 20,
    keycap: '1 – 5',
    label_en: 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)',
    label_ru: 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)',
  },
  {
    id: 'advance_month',
    context: 'workstation',
    scope: 'workstation',
    code: 'Period',
    keys: ['.'],
    excludeCodes: ['Slash'],
    mod: 'none',
    helpGroup: 'advance_month',
    helpOrder: 30,
    keycap: '.',
    label_en: 'Advance 1 month',
    label_ru: 'Продвинуть время на 1 месяц',
  },
  {
    id: 'command_palette_slash',
    context: 'workstation',
    scope: 'workstation',
    code: 'Slash',
    keys: ['/'],
    mod: 'none',
    helpGroup: 'command_palette',
    helpOrder: 40,
    keycap: '{mod}+K / /',
    label_en: 'Open Action Command Palette',
    label_ru: 'Открыть палитру действий',
  },
  {
    id: 'vitals_inspector',
    context: 'workstation',
    scope: 'workstation',
    code: 'KeyW',
    keys: ['w', 'W'],
    mod: 'none',
    helpGroup: 'vitals_inspector',
    helpOrder: 50,
    keycap: 'W',
    label_en: 'Open Vitals & Wellbeing Inspector',
    label_ru: 'Открыть инспектор здоровья и стресса',
  },
  {
    id: 'quick_save_f5',
    context: 'workstation',
    scope: 'workstation',
    code: 'F5',
    keys: ['F5'],
    mod: 'none',
    helpGroup: 'quick_save',
    helpOrder: 60,
    keycap: 'F5 / {mod}+S',
    label_en: 'Quick Save Current Life',
    label_ru: 'Быстрое сохранение текущей жизни',
  },
  {
    id: 'save_load_manager',
    context: 'workstation',
    scope: 'workstation',
    code: 'F9',
    keys: ['F9'],
    mod: 'none',
    helpGroup: 'save_load_manager',
    helpOrder: 70,
    keycap: 'F9',
    label_en: 'Open Save / Load Manager',
    label_ru: 'Открыть менеджер сохранений и загрузки',
  },
  {
    id: 'toggle_book_chronicle',
    context: 'workstation',
    scope: 'workstation',
    code: 'KeyB',
    keys: ['b', 'B'],
    mod: 'none',
    helpGroup: 'toggle_book_chronicle',
    helpOrder: 80,
    keycap: 'B',
    label_en: 'Toggle Life Book & Chronicle',
    label_ru: 'Переключить Книгу жизни и Хронику',
  },
  {
    id: 'timelines_f6',
    context: 'workstation',
    scope: 'workstation',
    code: 'F6',
    keys: ['F6'],
    mod: 'none',
    helpGroup: 'timelines',
    helpOrder: 90,
    keycap: 'F6 / T',
    label_en: 'Timeline Branches & Weekly Challenge',
    label_ru: 'Ветки времени и еженедельное испытание',
  },
  {
    id: 'timelines_t',
    context: 'workstation',
    scope: 'workstation',
    code: 'KeyT',
    keys: ['t', 'T'],
    mod: 'none',
    helpGroup: 'timelines',
    helpOrder: 90,
    keycap: 'F6 / T',
    label_en: 'Timeline Branches & Weekly Challenge',
    label_ru: 'Ветки времени и еженедельное испытание',
  },
  {
    id: 'settings_f2',
    context: 'workstation',
    scope: 'workstation',
    code: 'F2',
    keys: ['F2'],
    mod: 'none',
    helpGroup: 'settings',
    helpOrder: 100,
    keycap: 'F2',
    label_en: 'Open Workstation Settings',
    label_ru: 'Открыть настройки рабочей станции',
  },
  {
    id: 'shortcuts_help',
    context: 'workstation',
    scope: 'workstation',
    code: 'Slash',
    keys: ['?'],
    mod: 'shift',
    helpGroup: 'shortcuts_help',
    helpOrder: 140,
    keycap: '?',
    label_en: 'Show this Keyboard Shortcuts guide',
    label_ru: 'Показать эту справку по клавишам',
  },
  {
    id: 'workstation_escape',
    context: 'workstation',
    scope: 'workstation',
    code: 'Escape',
    keys: ['Escape'],
    mod: 'none',
    helpGroup: 'escape',
    helpOrder: 120,
    keycap: 'Esc',
    label_en: 'Close Popover / Modal / Toggle Main Menu',
    label_ru: 'Закрыть подсказку / окно / Главное меню',
  },
  {
    id: 'vitals_tab_1',
    context: 'modal',
    scope: 'dlg-vitals',
    code: 'Digit1',
    keys: ['1'],
    mod: 'none',
    helpGroup: 'vitals_tabs',
    helpOrder: 105,
    keycap: '1 – 5',
    label_en: 'Switch tabs inside Vitals Inspector',
    label_ru: 'Переключить вкладки в инспекторе здоровья',
  },
  {
    id: 'vitals_tab_2',
    context: 'modal',
    scope: 'dlg-vitals',
    code: 'Digit2',
    keys: ['2'],
    mod: 'none',
    helpGroup: 'vitals_tabs',
    helpOrder: 105,
    keycap: '1 – 5',
    label_en: 'Switch tabs inside Vitals Inspector',
    label_ru: 'Переключить вкладки в инспекторе здоровья',
  },
  {
    id: 'vitals_tab_3',
    context: 'modal',
    scope: 'dlg-vitals',
    code: 'Digit3',
    keys: ['3'],
    mod: 'none',
    helpGroup: 'vitals_tabs',
    helpOrder: 105,
    keycap: '1 – 5',
    label_en: 'Switch tabs inside Vitals Inspector',
    label_ru: 'Переключить вкладки в инспекторе здоровья',
  },
  {
    id: 'vitals_tab_4',
    context: 'modal',
    scope: 'dlg-vitals',
    code: 'Digit4',
    keys: ['4'],
    mod: 'none',
    helpGroup: 'vitals_tabs',
    helpOrder: 105,
    keycap: '1 – 5',
    label_en: 'Switch tabs inside Vitals Inspector',
    label_ru: 'Переключить вкладки в инспекторе здоровья',
  },
  {
    id: 'vitals_tab_5',
    context: 'modal',
    scope: 'dlg-vitals',
    code: 'Digit5',
    keys: ['5'],
    mod: 'none',
    helpGroup: 'vitals_tabs',
    helpOrder: 105,
    keycap: '1 – 5',
    label_en: 'Switch tabs inside Vitals Inspector',
    label_ru: 'Переключить вкладки в инспекторе здоровья',
  },
  {
    id: 'actions_execute',
    context: 'modal',
    scope: 'dlg-actions',
    code: 'Enter',
    keys: ['Enter'],
    mod: 'none',
    helpGroup: 'actions_execute',
    helpOrder: 106,
    keycap: 'Enter',
    label_en: 'Execute selected action in Command Palette',
    label_ru: 'Выполнить выбранное действие в центре действий',
  },
  {
    id: 'modal_escape',
    context: 'modal',
    scope: 'dialog',
    code: 'Escape',
    keys: ['Escape'],
    mod: 'none',
    helpGroup: 'escape',
    helpOrder: 120,
    keycap: 'Esc',
    label_en: 'Close Popover / Modal / Toggle Main Menu',
    label_ru: 'Закрыть подсказку / окно / Главное меню',
  },
  {
    id: 'interrupt_choice_1',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit1',
    keys: ['1'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_2',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit2',
    keys: ['2'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_3',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit3',
    keys: ['3'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_4',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit4',
    keys: ['4'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_5',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit5',
    keys: ['5'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_6',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit6',
    keys: ['6'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_7',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit7',
    keys: ['7'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_8',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit8',
    keys: ['8'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_choice_9',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Digit9',
    keys: ['9'],
    mod: 'none',
    helpGroup: 'interrupt_choices',
    helpOrder: 110,
    keycap: '1 – 9',
    label_en: 'Choose option in Decision Interrupt',
    label_ru: 'Выбрать вариант в окне события',
  },
  {
    id: 'interrupt_minimize',
    context: 'interrupt',
    scope: 'dlg-interrupt',
    code: 'Escape',
    keys: ['Escape'],
    mod: 'none',
    helpGroup: 'interrupt_minimize',
    helpOrder: 111,
    keycap: 'Esc',
    label_en: 'Minimize Decision Interrupt to inspect tabs',
    label_ru: 'Свернуть окно решения для просмотра вкладок',
  },
  {
    id: 'tutorial_skip',
    context: 'tutorial',
    scope: 'tutorial',
    code: 'Escape',
    keys: ['Escape'],
    mod: 'none',
    helpGroup: 'tutorial_controls',
    helpOrder: 125,
    keycap: '← / → / Enter / Esc',
    label_en: 'Navigate or skip Tutorial Tour',
    label_ru: 'Навигация и пропуск обучения',
  },
  {
    id: 'tutorial_prev',
    context: 'tutorial',
    scope: 'tutorial',
    code: 'ArrowLeft',
    keys: ['ArrowLeft'],
    mod: 'none',
    helpGroup: 'tutorial_controls',
    helpOrder: 125,
    keycap: '← / → / Enter / Esc',
    label_en: 'Navigate or skip Tutorial Tour',
    label_ru: 'Навигация и пропуск обучения',
  },
  {
    id: 'tutorial_next_arrow',
    context: 'tutorial',
    scope: 'tutorial',
    code: 'ArrowRight',
    keys: ['ArrowRight'],
    mod: 'none',
    helpGroup: 'tutorial_controls',
    helpOrder: 125,
    keycap: '← / → / Enter / Esc',
    label_en: 'Navigate or skip Tutorial Tour',
    label_ru: 'Навигация и пропуск обучения',
  },
  {
    id: 'tutorial_next_enter',
    context: 'tutorial',
    scope: 'tutorial',
    code: 'Enter',
    keys: ['Enter'],
    mod: 'none',
    helpGroup: 'tutorial_controls',
    helpOrder: 125,
    keycap: '← / → / Enter / Esc',
    label_en: 'Navigate or skip Tutorial Tour',
    label_ru: 'Навигация и пропуск обучения',
  },
]);

const SHORTCUT_BY_ID: Map<string, ShortcutDef> = new Map(SHORTCUT_REGISTRY.map((s) => [s.id, s]));

function isMacPlatform(): boolean {
  if (typeof window !== 'undefined' && window.birthseedDesktop && window.birthseedDesktop.platform) {
    return window.birthseedDesktop.platform === 'darwin';
  }
  if (typeof navigator !== 'undefined') {
    const plat = String(navigator.platform || navigator.userAgent || '');
    return /mac/i.test(plat);
  }
  return false;
}

/** @testExport */
export function formatKeycap(template: string | null | undefined, mac: boolean = isMacPlatform()): string {
  const modLabel = mac ? '⌘' : 'Ctrl';
  return String(template || '').replace(/\{mod\}/g, modLabel);
}

/**
 * Returns deduplicated, ordered [keycap, description] rows for #dlg-shortcuts,
 * covering Workstation, Global, Modal, Interrupt, Tutorial, and Desktop Zoom controls.
 */
export function getShortcutsHelpRows(lang = 'en', mac: boolean = isMacPlatform()): [string, string][] {
  const ru = lang === 'ru';
  const seenGroups = new Set<string>();
  const entries: { order: number; keycap: string; description: string; group: string }[] = [];
  for (const def of SHORTCUT_REGISTRY) {
    if (seenGroups.has(def.helpGroup)) continue;
    seenGroups.add(def.helpGroup);
    const label = ru ? def.label_ru : def.label_en;
    entries.push({
      order: def.helpOrder,
      keycap: formatKeycap(def.keycap, mac),
      description: label,
      group: def.helpGroup,
    });
  }
  entries.sort((a, b) => a.order - b.order);
  return entries.map((e) => [e.keycap, e.description]);
}

export function isEditableEventTarget(target: EventTarget | EditableTargetLike | null | undefined): boolean {
  if (!target || typeof target !== 'object') return false;
  const candidate = target as EditableTargetLike;
  const tag = String(candidate.tagName || '').toUpperCase();
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || Boolean(candidate.isContentEditable);
}

/**
 * Matches a KeyboardEvent against a registered shortcut id using layout-independent
 * `e.code` first (preserving RU ЙЦУКЕН parity) with strict `!e.altKey` / modifier hygiene.
 */
export function matchShortcutEvent(id: string, e: KeyboardEventLike | null | undefined): boolean {
  if (!e) return false;
  const def = SHORTCUT_BY_ID.get(id);
  if (!def) return false;
  if (e.altKey) return false;

  const hasPrimary = Boolean(e.ctrlKey || e.metaKey);
  const hasShift = Boolean(e.shiftKey);
  if (def.mod === 'primary') {
    if (!hasPrimary || hasShift) return false;
  } else if (def.mod === 'shift') {
    if (hasPrimary) return false;
    if (!(e.key === '?' || (e.code === def.code && hasShift))) return false;
  } else {
    if (hasPrimary) return false;
    if (def.code === 'Slash' && hasShift) return false;
  }

  if (Array.isArray(def.excludeCodes) && e.code && def.excludeCodes.includes(e.code)) {
    return false;
  }
  if (e.code && e.code === def.code) return true;
  if (typeof e.key === 'string' && def.keys.includes(e.key)) return true;
  return false;
}

/** @testExport */
export function detectShortcutCollisions(defs: readonly ShortcutDef[] = SHORTCUT_REGISTRY): string[] {
  const collisions: string[] = [];
  const ids = new Set<string>();
  const byContextScope = new Map<string, ShortcutDef>();
  const byContext = new Map<ShortcutContext, Map<string, ShortcutDef>>();

  for (const def of defs) {
    if (ids.has(def.id)) {
      collisions.push(`duplicate shortcut id "${def.id}"`);
    }
    ids.add(def.id);

    const chord = `${def.mod}:${def.code}`;
    const scopeKey = `${def.context}|${def.scope}|${chord}`;
    const existing = byContextScope.get(scopeKey);
    if (existing) {
      collisions.push(
        `intra-context collision in ${def.context}/${def.scope} on ${chord}: "${existing.id}" vs "${def.id}"`,
      );
    } else {
      byContextScope.set(scopeKey, def);
    }

    let ctxMap = byContext.get(def.context);
    if (!ctxMap) {
      ctxMap = new Map<string, ShortcutDef>();
      byContext.set(def.context, ctxMap);
    }
    if (!ctxMap.has(chord)) {
      ctxMap.set(chord, def);
    }
  }

  for (const [ctxA, ctxB] of OVERLAPPING_CONTEXT_PAIRS) {
    const mapA = byContext.get(ctxA);
    const mapB = byContext.get(ctxB);
    if (!mapA || !mapB) continue;
    for (const [chord, defA] of mapA.entries()) {
      const defB = mapB.get(chord);
      if (defB) {
        collisions.push(
          `overlapping-context collision (${ctxA} ∩ ${ctxB}) on ${chord}: "${defA.id}" vs "${defB.id}"`,
        );
      }
    }
  }

  return collisions;
}
