import { $, state } from '../state.js';
// internal/webui/src/actions/bus.ts
var impl = Object.create(null);
/**
* Registers runtime action handlers from higher-layer action modules so lower layers
* can invoke them without introducing circular ES module imports.
*/
export function registerActions(handlers) {
	Object.assign(impl, handlers);
}
function dispatch(name, ...args) {
	const fn = impl[name];
	if (typeof fn !== 'function') throw new Error(`actionsBus: handler "${name}" is not registered`);
	return fn(...args);
}
var actionsBus = {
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
	handleOpportunityAction: (...args) => dispatch('handleOpportunityAction', ...args)
};
export function closeMainMenu() {
	const el = $('main-menu-overlay');
	state.mainMenuOpen = false;
	state.mainMenuDismissed = true;
	if (el) el.classList.add('hidden');
	if (typeof document !== 'undefined' && document.documentElement) document.documentElement.removeAttribute('data-boot-menu');
}
export { actionsBus };
