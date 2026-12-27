/* Acyclic Action Dispatch Bus & Main Menu Visibility Primitive (Level 0) */

import { state, $ } from '../state.js';
import type { ActionHandler, ActionsBus, ActionsRegistry } from '../types/app.js';

const impl: Record<string, ActionHandler> = Object.create(null) as Record<string, ActionHandler>;

/**
 * Registers runtime action handlers from higher-layer action modules so lower layers
 * can invoke them without introducing circular ES module imports.
 */
export function registerActions(handlers: ActionsRegistry): void {
  Object.assign(impl, handlers);
}

function dispatch(name: keyof ActionsBus | string, ...args: unknown[]): unknown {
  const fn = impl[name];
  if (typeof fn !== 'function') {
    throw new Error(`actionsBus: handler "${name}" is not registered`);
  }
  return fn(...args);
}

export const actionsBus: ActionsBus = {
  refreshBundle: (...args: unknown[]) => dispatch('refreshBundle', ...args),
  resync: (...args: unknown[]) => dispatch('resync', ...args),
  advanceTicks: (...args: unknown[]) => dispatch('advanceTicks', ...args),
  applyCommand: (...args: unknown[]) => dispatch('applyCommand', ...args),
  reopenInterrupt: (...args: unknown[]) => dispatch('reopenInterrupt', ...args),
  resolveInterrupt: (...args: unknown[]) => dispatch('resolveInterrupt', ...args),
  forkActive: (...args: unknown[]) => dispatch('forkActive', ...args),
  savePrefs: (...args: unknown[]) => dispatch('savePrefs', ...args),
  renderAll: (...args: unknown[]) => dispatch('renderAll', ...args),
  refreshActionsHub: (...args: unknown[]) => dispatch('refreshActionsHub', ...args),
  refreshActionsHubIfStale: (...args: unknown[]) => dispatch('refreshActionsHubIfStale', ...args),
  refreshLocaleCatalog: (...args: unknown[]) => dispatch('refreshLocaleCatalog', ...args),
  handleOpportunityAction: (...args: unknown[]) => dispatch('handleOpportunityAction', ...args),
};

export function closeMainMenu(): void {
  const el = $('main-menu-overlay');
  state.mainMenuOpen = false;
  state.mainMenuDismissed = true;
  if (el) el.classList.add('hidden');
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.removeAttribute('data-boot-menu');
  }
}
