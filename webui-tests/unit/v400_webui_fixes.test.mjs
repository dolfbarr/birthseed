import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');
const jsDir = path.join(repoRoot, 'internal/webui/assets/js');

function createMiniDOM() {
  const byId = new Map();
  class MiniEl {
    constructor(tag, id = '') {
      this.tagName = String(tag || 'DIV').toUpperCase();
      this.id = id;
      this.dataset = {};
      this.attributes = new Map();
      this.listeners = new Map();
      this.children = [];
      this.className = '';
      this.value = '';
      this.checked = false;
      this.disabled = false;
      this.title = '';
      this._text = '';
      this._html = '';
      this.classList = {
        _set: new Set(),
        add: (...cls) => cls.forEach((c) => this.classList._set.add(c)),
        remove: (...cls) => cls.forEach((c) => this.classList._set.delete(c)),
        toggle: (c, force) => {
          if (force === undefined) {
            if (this.classList._set.has(c)) this.classList._set.delete(c);
            else this.classList._set.add(c);
          } else if (force) this.classList._set.add(c);
          else this.classList._set.delete(c);
        },
        contains: (c) => this.classList._set.has(c),
      };
      if (id) byId.set(id, this);
    }
    setAttribute(k, v) {
      const s = String(v);
      this.attributes.set(k, s);
      if (k === 'id') { this.id = s; byId.set(s, this); }
      if (k.startsWith('data-')) {
        const camel = k.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
        this.dataset[camel] = s;
      }
      if (k === 'value') this.value = s;
    }
    getAttribute(k) { return this.attributes.has(k) ? this.attributes.get(k) : null; }
    addEventListener(ev, fn) {
      if (!this.listeners.has(ev)) this.listeners.set(ev, []);
      this.listeners.get(ev).push(fn);
    }
    dispatchEvent(ev) {
      const list = this.listeners.get(ev.type || ev) || [];
      for (const fn of list) fn(typeof ev === 'string' ? { type: ev, target: this } : ev);
    }
    appendChild(child) {
      this.children.push(child);
      if (child && child.id) byId.set(child.id, child);
      return child;
    }
    remove() {}
    set textContent(v) { this._text = String(v ?? ''); }
    get textContent() { return this._text; }
    set innerHTML(html) {
      this._html = String(html ?? '');
      this.children = [];
      // Parse lightweight interactive controls from template HTML for unit tests
      const tagRe = /<(select|button)\b([^>]*)>([\s\S]*?)<\/\1>|<(input|use)\b([^>]*)\/?>|<(div)\b([^>]*id="cmd-schema-validation"[^>]*)>([\s\S]*?)<\/div>/gi;
      let m;
      while ((m = tagRe.exec(this._html)) !== null) {
        const tag = (m[1] || m[4] || m[6] || '').toLowerCase();
        const attrs = m[2] || m[5] || m[7] || '';
        const inner = m[3] || m[8] || '';
        const idM = /\bid="([^"]+)"/.exec(attrs);
        const child = new MiniEl(tag, idM ? idM[1] : '');
        const attrRe = /([a-zA-Z0-9_-]+)="([^"]*)"/g;
        let am;
        while ((am = attrRe.exec(attrs)) !== null) {
          child.setAttribute(am[1], am[2]);
        }
        if (/\bchecked\b/.test(attrs)) child.checked = true;
        if (/\brequired\b/.test(attrs)) child.setAttribute('required', 'true');
        if (tag === 'select') {
          const selOpt = /<option\b[^>]*value="([^"]*)"[^>]*selected/i.exec(inner);
          const firstOpt = /<option\b[^>]*value="([^"]*)"/i.exec(inner);
          child.value = selOpt ? selOpt[1] : (firstOpt ? firstOpt[1] : '');
        }
        this.children.push(child);
      }
    }
    get innerHTML() { return this._html; }
    querySelectorAll(sel) {
      const results = [];
      const visit = (node) => {
        for (const ch of node.children) {
          if (sel === '[data-sf-name]' && ch.dataset.sfName) results.push(ch);
          else if (sel === '[data-toggle-pack]' && ch.dataset.togglePack) results.push(ch);
          else if (sel.startsWith('#') && ch.id === sel.slice(1)) results.push(ch);
          else if (sel === 'use' && ch.tagName === 'USE') results.push(ch);
          visit(ch);
        }
      };
      visit(this);
      return results;
    }
    querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  }

  const docEl = new MiniEl('html');
  const body = new MiniEl('body');
  const doc = {
    documentElement: docEl,
    body,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => new MiniEl(tag),
    querySelectorAll: () => [],
    querySelector: () => null,
    _makeNode: (tag, id) => {
      const el = new MiniEl(tag, id);
      body.appendChild(el);
      return el;
    },
  };
  return { doc, byId, MiniEl };
}

test('v4.0.0 Wave D: every decomposed WebUI module in panels/*.js, actions/*.js & barrels is < 800 LOC', async () => {
  const barrels = ['render_center.js', 'render_profile.js', 'actions.js'];
  const panelsDir = path.join(jsDir, 'panels');
  const actionsDir = path.join(jsDir, 'actions');

  const panelFiles = fs.readdirSync(panelsDir).filter((f) => f.endsWith('.js')).sort();
  const actionFiles = fs.readdirSync(actionsDir).filter((f) => f.endsWith('.js')).sort();

  assert.ok(panelFiles.length >= 10, `expected >=10 split panel files, got ${panelFiles.length}`);
  assert.ok(actionFiles.length >= 5, `expected >=5 split action files, got ${actionFiles.length}`);

  const checked = [
    ...barrels.map((f) => path.join(jsDir, f)),
    ...panelFiles.map((f) => path.join(panelsDir, f)),
    ...actionFiles.map((f) => path.join(actionsDir, f)),
  ];

  for (const abs of checked) {
    const loc = fs.readFileSync(abs, 'utf8').split('\n').length;
    assert.ok(loc < 800, `${path.relative(repoRoot, abs)} has ${loc} LOC (must be < 800)`);
  }

  // Verify thin barrels re-export defined symbols cleanly
  const centerMod = await import('../../internal/webui/assets/js/render_center.js');
  const profileMod = await import('../../internal/webui/assets/js/render_profile.js');
  const actionsMod = await import('../../internal/webui/assets/js/actions.js');
  for (const [name, mod] of [['render_center.js', centerMod], ['render_profile.js', profileMod], ['actions.js', actionsMod]]) {
    const keys = Object.keys(mod);
    assert.ok(keys.length >= 15, `${name} barrel must export >=15 symbols, got ${keys.length}`);
    for (const k of keys) {
      assert.notEqual(mod[k], undefined, `${name} export '${k}' must not be undefined`);
    }
  }
});

test('QA-53: renderCommandSchemaForm renders & parses int, float, money_minor, entity_id, enum, bool and validates before dispatch', async () => {
  const { doc } = createMiniDOM();
  globalThis.document = doc;
  const wrap = doc._makeNode('div', 'cmd-schema-form');
  const applyBtn = doc._makeNode('button', 'btn-cmd-apply');
  doc._makeNode('div', 'cmd-preview-box');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderCommandSchemaForm, renderStructuredPreview } = await import('../../internal/webui/assets/js/render_panels.js');

  state.lang = 'en';
  state.bundle = {
    kinship: [
      { id: 42, name: 'Elena Novak' },
      { id: 77, name: 'Marcus Lin' },
    ],
  };
  state.domainViews = {};

  let changeCalls = 0;
  renderCommandSchemaForm({
    type: 'acquire_firm',
    fields: [
      { name: 'funding_mix', title: 'Funding Mix', type: 'string', enum: ['cash', 'debt', 'stock_swap'], default: 'cash', required: true },
      { name: 'leverage_pct', title: 'Leverage %', type: 'int', min: 0, max: 90, default: 25, required: true },
      { name: 'target_rate', title: 'Target Rate', type: 'float', min: 0.1, max: 20, default: 4.25 },
      { name: 'offer_amount', title: 'Offer Amount', type: 'money_minor', min: 10000, default: 250000, required: true },
      { name: 'target_id', title: 'Counterparty', type: 'entity_id', required: true },
      { name: 'buyer_business_id', title: 'Buyer Firm ID', type: 'entity_id', default: 5, required: true },
      { name: 'urgent', title: 'Expedite', type: 'bool', default: true },
    ],
  }, () => { changeCalls++; });

  // Initial parsed payload must carry proper JS types (numbers, minor units, booleans, dropdown entity_id)
  assert.equal(state.selectedCmdValid, true);
  assert.equal(state.selectedCmdPayload.funding_mix, 'cash');
  assert.equal(state.selectedCmdPayload.leverage_pct, 25);
  assert.equal(typeof state.selectedCmdPayload.leverage_pct, 'number');
  assert.equal(state.selectedCmdPayload.target_rate, 4.25);
  assert.equal(state.selectedCmdPayload.offer_amount, 250000);
  assert.equal(state.selectedCmdPayload.target_id, 42);
  assert.equal(state.selectedCmdPayload.buyer_business_id, 5);
  assert.equal(state.selectedCmdPayload.urgent, true);

  // Verify entity dropdown rendered for target_id (kinship options exist) and numeric input for buyer_business_id (no options)
  const inputs = wrap.querySelectorAll('[data-sf-name]');
  const targetSel = inputs.find((el) => el.dataset.sfName === 'target_id');
  const buyerInp = inputs.find((el) => el.dataset.sfName === 'buyer_business_id');
  const moneyInp = inputs.find((el) => el.dataset.sfName === 'offer_amount');
  const levInp = inputs.find((el) => el.dataset.sfName === 'leverage_pct');

  assert.equal(targetSel.tagName, 'SELECT', 'target_id with kinship options must render as <select>');
  assert.equal(buyerInp.tagName, 'INPUT', 'buyer_business_id without options must render numeric <input>');
  assert.equal(buyerInp.getAttribute('type'), 'number');
  assert.equal(moneyInp.getAttribute('step'), '0.01');
  assert.equal(moneyInp.value, '2500');

  // Updating money_minor in major units converts cleanly to integer minor units
  moneyInp.value = '1234.56';
  moneyInp.dispatchEvent('input');
  assert.equal(state.selectedCmdPayload.offer_amount, 123456);
  assert.equal(state.selectedCmdValid, true);
  assert.ok(changeCalls >= 1);

  // Invalid int (non-integer or out of max range) sets selectedCmdValid = false and disables #btn-cmd-apply
  levInp.value = '150';
  levInp.dispatchEvent('input');
  assert.equal(state.selectedCmdValid, false);
  assert.equal(applyBtn.disabled, true);
  renderStructuredPreview({ valid: true, summary: 'Ready' });
  assert.equal(applyBtn.disabled, true, 'renderStructuredPreview must keep #btn-cmd-apply disabled while schema form is invalid');

  // Restoring valid value re-enables dispatch
  levInp.value = '50';
  levInp.dispatchEvent('input');
  assert.equal(state.selectedCmdValid, true);
  assert.equal(state.selectedCmdPayload.leverage_pct, 50);
  renderStructuredPreview({ valid: true, summary: 'Ready' });
  assert.equal(applyBtn.disabled, false);
});

test('QA-42: renderPackManagerCard detects p.built_in (and legacy p.builtin fallback)', async () => {
  const { doc } = createMiniDOM();
  globalThis.document = doc;
  const wrap = doc._makeNode('div', 'launch-packs-list');
  doc._makeNode('span', 'launch-packs-meta');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderPackManagerCard } = await import('../../internal/webui/assets/js/render_launch.js');

  state.lang = 'en';
  renderPackManagerCard({
    active_order: ['core_modern', 'legacy_core', 'community_mod'],
    packs: [
      { id: 'core_modern', kind: 'scenario', version: '4.0.0', built_in: true },
      { id: 'legacy_core', kind: 'pack', version: '3.2.0', builtin: true },
      { id: 'community_mod', kind: 'mod', version: '1.0.0', built_in: false },
    ],
  }, {});

  assert.match(wrap.innerHTML, /core_modern[\s\S]*Core/);
  assert.match(wrap.innerHTML, /legacy_core[\s\S]*Core/);
  assert.match(wrap.innerHTML, /data-toggle-pack="community_mod"/);
  assert.doesNotMatch(wrap.innerHTML, /data-toggle-pack="core_modern"/, 'QA-42: built_in pack must NOT render a disable button');
  assert.doesNotMatch(wrap.innerHTML, /data-toggle-pack="legacy_core"/, 'QA-42: legacy builtin fallback must NOT render a disable button');
});

test('QA-58: Electron desktop_chrome subscribes to onSidecarStatus & onMaximizedChange; canceled saveTextFile/exportPDF shows NO false success toast', async () => {
  const { doc } = createMiniDOM();
  globalThis.document = doc;
  const host = doc._makeNode('div', 'topbar-win-controls');
  host.classList.add('hidden');
  const toastHost = doc._makeNode('div', 'toast-bar');
  const toastText = (el) => `${el.textContent || ''} ${(el.children || []).map((ch) => ch.textContent || '').join(' ')}`;

  let sidecarCb = null;
  let maxCb = null;
  let nextSaveResult = { saved: false };
  let nextPdfResult = { saved: false };

  globalThis.window = {
    birthseedDesktop: {
      platform: 'linux',
      windowMinimize: async () => {},
      windowToggleMaximize: async () => {},
      windowClose: async () => {},
      openSaveFolder: async () => '/tmp/saves',
      isMaximized: async () => false,
      onMaximizedChange: (cb) => { maxCb = cb; return () => {}; },
      onSidecarStatus: (cb) => { sidecarCb = cb; return () => {}; },
      saveTextFile: async () => nextSaveResult,
      exportPDF: async () => nextPdfResult,
    },
  };
  globalThis.birthseedDesktop = globalThis.window.birthseedDesktop;

  const { state, clearToasts } = await import('../../internal/webui/assets/js/state.js');
  const { mountDesktopChrome } = await import('../../internal/webui/assets/js/desktop_chrome.js');
  const { exportActiveReplay, exportPrintableLifeAlbum } = await import('../../internal/webui/assets/js/actions.js');

  state.lang = 'en';
  mountDesktopChrome();

  assert.equal(typeof sidecarCb, 'function', 'QA-58: must subscribe to window.birthseedDesktop.onSidecarStatus');
  assert.equal(typeof maxCb, 'function', 'QA-58: must subscribe to window.birthseedDesktop.onMaximizedChange');

  // Sync window maximize button state & icon
  maxCb(true);
  const maxBtn = doc.getElementById('desktop-win-max');
  assert.ok(maxBtn, '#desktop-win-max must be mounted');
  assert.equal(maxBtn.dataset.maximized, '1');
  assert.equal(maxBtn.getAttribute('aria-pressed'), 'true');
  assert.equal(maxBtn.querySelector('use').getAttribute('href'), 'icons.svg#i-win-restore');
  assert.equal(maxBtn.title, 'Restore window');

  maxCb(false);
  assert.equal(maxBtn.dataset.maximized, '0');
  assert.equal(maxBtn.getAttribute('aria-pressed'), 'false');
  assert.equal(maxBtn.querySelector('use').getAttribute('href'), 'icons.svg#i-win-max');
  assert.equal(maxBtn.title, 'Maximize window');

  // Sidecar status notices
  clearToasts();
  toastHost.children = [];
  sidecarCb({ state: 'restarting', attempt: 1, maxRestarts: 3 });
  assert.ok(toastHost.children.some((c) => /restarting \(1\/3\)/i.test(toastText(c))), 'restarting status must surface toast');
  sidecarCb({ state: 'recovered' });
  assert.ok(toastHost.children.some((c) => /restored/i.test(toastText(c))), 'recovered status must surface toast');
  sidecarCb({ state: 'failed' });
  assert.ok(toastHost.children.some((c) => /disconnected/i.test(toastText(c))), 'failed status must surface toast');

  // Canceled saveTextFile & exportPDF must NOT show false success toast
  const origFetch = globalThis.fetch;
  globalThis.fetch = async (_url, opts) => {
    const body = JSON.parse(opts.body);
    if (body.method === 'replay.export') {
      return { ok: true, json: async () => ({ result: { bundle: { version: '4.0.0' } } }) };
    }
    if (body.method === 'query.life_album') {
      return { ok: true, json: async () => ({ result: { character_name: 'Elena', chapters: [] } }) };
    }
    return { ok: true, json: async () => ({ result: {} }) };
  };

  try {
    state.timelineId = 'tl_qa58';
    toastHost.children = [];
    nextSaveResult = { saved: false };
    const rCancel = await exportActiveReplay();
    assert.equal(rCancel, false);
    assert.equal(toastHost.children.length, 0, 'QA-58: canceled saveTextFile must NOT show Exported toast');

    nextSaveResult = { canceled: true };
    const rCancel2 = await exportActiveReplay();
    assert.equal(rCancel2, false);
    assert.equal(toastHost.children.length, 0, 'QA-58: { canceled: true } must NOT show Exported toast');

    nextSaveResult = { saved: true, path: '/tmp/replay.json' };
    await exportActiveReplay();
    assert.ok(toastHost.children.some((c) => /Exported deterministic replay/i.test(toastText(c))), 'confirmed saveTextFile must show success toast');

    toastHost.children = [];
    nextPdfResult = { saved: false };
    await exportPrintableLifeAlbum();
    assert.equal(toastHost.children.length, 0, 'QA-58: canceled exportPDF must NOT show saved toast');

    nextPdfResult = { saved: true, path: '/tmp/album.pdf' };
    await exportPrintableLifeAlbum();
    assert.ok(toastHost.children.some((c) => /PDF Life Album saved/i.test(toastText(c))), 'confirmed exportPDF must show success toast');
  } finally {
    globalThis.fetch = origFetch;
    delete globalThis.birthseedDesktop;
    delete globalThis.window;
  }
});

test('RU Save/Load & Main Menu localize auto-generated branch labels like Br0 instead of leaking raw Latin', async () => {
  const { doc } = createMiniDOM();
  globalThis.document = doc;
  const slBody = doc._makeNode('div', 'save-load-body');
  const mmSaves = doc._makeNode('div', 'main-menu-saves-list');
  doc._makeNode('div', 'main-menu-resume-card');
  doc._makeNode('div', 'main-menu-hof-card');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderSaveLoadModal, renderMainMenu } = await import('../../internal/webui/assets/js/render_panels.js');
  const { localizeTimelineLabel } = await import('../../internal/webui/assets/js/i18n_ui.js');

  state.lang = 'ru';
  state.saveLoadFilter = 'all';
  state.saveLoadSearch = '';

  assert.equal(localizeTimelineLabel('Br0', 'ru'), 'Ветка 0');

  const tls = [
    { id: 'tl_br0', name: 'Br0', character_name: 'Анна Соколова', city: 'Москва', country: 'Россия', year: 2042, month: 6 },
    { id: 'tl_br1', name: 'Br1', character_name: '', city: 'Токио', country: 'Япония', year: 2045, month: 3 },
  ];

  renderSaveLoadModal(tls, 'tl_br0', {});
  assert.match(slBody.innerHTML, /Анна Соколова/);
  assert.match(slBody.innerHTML, /Ветка 1/);
  assert.doesNotMatch(slBody.innerHTML, /\bBr0\b/, 'RU #dlg-save-load must not display raw Latin Br0');
  assert.doesNotMatch(slBody.innerHTML, /\bBr1\b/, 'RU #dlg-save-load must not display raw Latin Br1');

  renderMainMenu(tls, { overview: { full_name: 'Анна Соколова' } }, {});
  assert.match(mmSaves.innerHTML, /Анна Соколова/);
  assert.match(mmSaves.innerHTML, /Ветка 1/);
  assert.doesNotMatch(mmSaves.innerHTML, /\bBr0\b/, 'RU Main Menu recent saves must not display raw Latin Br0');
});
