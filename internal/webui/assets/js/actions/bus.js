/* Acyclic Action Dispatch Bus & Main Menu Visibility Primitive (Level 0) */

import { state, $ } from '../state.js';

/** @type {Record<string, (...args: any[]) => any>} */
const impl = Object.create(null);

/**
 * Registers runtime action handlers from higher-layer action modules so lower layers
 * can invoke them without introducing circular ES module imports.
 * @param {Record<string, (...args: any[]) => any>} handlers
 */
export function registerActions(handlers) {
  Object.assign(impl, handlers);
}

/**
 * @param {string} name
 * @param {any[]} args
 */
function dispatch(name, ...args) {
  const fn = impl[name];
  if (typeof fn !== 'function') {
    throw new Error(`actionsBus: handler "${name}" is not registered`);
  }
  return fn(...args);
}

export const actionsBus = {
  refreshBundle: (...args) => dispatch('refreshBundle', ...args),
  resync: (...args) => dispatch('resync', ...args),
  advanceTicks: (...args) => dispatch('advanceTicks', ...args),
  applyCommand: (...args) => dispatch('applyCommand', ...args),
  reopenInterrupt: (...args) => dispatch('reopenInterrupt', ...args),
  resolveInterrupt: (...args) => dispatch('resolveInterrupt', ...args),
  forkActive: (...args) => dispatch('forkActive', ...args),
  savePrefs: (...args) => dispatch('savePrefs', ...args),
  renderAll: (...args) => dispatch('renderAll', ...args),
  refreshActionsHub: (...args) => dispatch('refreshActionsHub', ...args),
  refreshActionsHubIfStale: (...args) => dispatch('refreshActionsHubIfStale', ...args),
  refreshLocaleCatalog: (...args) => dispatch('refreshLocaleCatalog', ...args),
  handleOpportunityAction: (...args) => dispatch('handleOpportunityAction', ...args),
};

export function closeMainMenu() {
  const el = $('main-menu-overlay');
  state.mainMenuOpen = false;
  state.mainMenuDismissed = true;
  if (el) el.classList.add('hidden');
  if (typeof document !== 'undefined' && document.documentElement) {
    document.documentElement.removeAttribute('data-boot-menu');
  }
}
