/**
 * Regression test for v4.7.0 CI Defect #2:
 *   #dlg-interrupt must NOT call showModal() on top of an open #dlg-launch
 *   when async renders (resync / WS push) arrive while Launch Studio is open.
 */
import test from 'node:test';
import assert from 'node:assert/strict';

function makeFakeDialog(id) {
  let isOpen = false;
  let showCalls = 0;
  let closeCalls = 0;
  return {
    id,
    tagName: 'DIALOG',
    classList: {
      _set: new Set(),
      add(c) { this._set.add(c); },
      remove(c) { this._set.delete(c); },
      toggle(c, f) { if (f === undefined) { if (this._set.has(c)) this._set.delete(c); else this._set.add(c); } else if (f) this._set.add(c); else this._set.delete(c); },
      contains(c) { return this._set.has(c); },
    },
    dataset: {},
    style: {},
    attributes: new Map(),
    setAttribute(k, v) { this.attributes.set(k, String(v)); },
    removeAttribute(k) { this.attributes.delete(k); },
    get open() { return isOpen; },
    set open(v) { isOpen = Boolean(v); },
    get showCalls() { return showCalls; },
    get closeCalls() { return closeCalls; },
    showModal() { isOpen = true; showCalls += 1; },
    close() { isOpen = false; closeCalls += 1; },
    querySelectorAll() { return []; },
    addEventListener() {},
  };
}

function makeFakeEl(id) {
  return {
    id,
    textContent: '',
    innerHTML: '',
    classList: {
      _set: new Set(),
      add(c) { this._set.add(c); },
      remove(c) { this._set.delete(c); },
      contains(c) { return this._set.has(c); },
    },
    attributes: new Map(),
    setAttribute(k, v) { this.attributes.set(k, String(v)); },
    removeAttribute(k) { this.attributes.delete(k); },
    querySelectorAll() { return []; },
    addEventListener() {},
  };
}

test('renderInterrupts suppresses #dlg-interrupt while #dlg-launch is open and opens once closed', async () => {
  const nodes = new Map();
  const intrDlg = makeFakeDialog('dlg-interrupt');
  const launchDlg = makeFakeDialog('dlg-launch');
  const mainMenu = makeFakeEl('main-menu-overlay');
  mainMenu.classList.add('hidden');
  nodes.set('dlg-interrupt', intrDlg);
  nodes.set('dlg-launch', launchDlg);
  nodes.set('main-menu-overlay', mainMenu);
  [
    'minimized-decision-banner',
    'min-dec-title',
    'dlg-interrupt-title',
    'intr-date-badge',
    'intr-body',
    'intr-hotkey-hint',
    'intr-autoresume-pill',
    'intr-autopilot-reason',
    'intr-choices',
    'intr-secondary-actions',
  ].forEach((id) => nodes.set(id, makeFakeEl(id)));

  const prevDoc = globalThis.document;
  globalThis.document = {
    getElementById: (id) => nodes.get(id) || null,
    querySelectorAll: () => [],
  };

  try {
    const { state } = await import('../../internal/webui/assets/js/state.js');
    const { renderInterrupts } = await import('../../internal/webui/assets/js/panels/story.js');

    state.lang = 'en';
    state.mainMenuOpen = false;
    state.minimizedInterruptId = '';
    state.autopilotEnabled = false;
    state.bundle = { overview: { date: 'Jan 2026' } };

    const sampleInterrupt = [{
      id: 'intr_async_1',
      title: { text: 'Unexpected Event' },
      body: { text: 'Choose how to respond.' },
      choices: [{ id: 'ok', label: { text: 'Continue' } }],
    }];

    // Case 1: #dlg-launch is open -> #dlg-interrupt must NOT call showModal().
    launchDlg.showModal();
    assert.equal(launchDlg.open, true);
    renderInterrupts(sampleInterrupt, () => {}, () => {});
    assert.equal(intrDlg.open, false, '#dlg-interrupt must not open over an active #dlg-launch');
    assert.equal(intrDlg.showCalls, 0);

    // Case 2: #dlg-interrupt was already open when #dlg-launch opened -> must close cleanly.
    intrDlg.open = true;
    renderInterrupts(sampleInterrupt, () => {}, () => {});
    assert.equal(intrDlg.open, false, '#dlg-interrupt must close when #dlg-launch is open');
    assert.equal(intrDlg.closeCalls, 1);

    // Case 3: once #dlg-launch closes, #dlg-interrupt opens normally.
    launchDlg.close();
    assert.equal(launchDlg.open, false);
    renderInterrupts(sampleInterrupt, () => {}, () => {});
    assert.equal(intrDlg.open, true, '#dlg-interrupt must open once #dlg-launch is closed');
    assert.equal(intrDlg.showCalls, 1);
  } finally {
    globalThis.document = prevDoc;
  }
});
