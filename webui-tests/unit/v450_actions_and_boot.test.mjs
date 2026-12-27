import test from 'node:test';
import assert from 'node:assert/strict';

function createMockDom() {
  const docMap = new Map();

  function parseAttrs(raw) {
    const attrs = new Map();
    const dataset = {};
    const attrRe = /([a-zA-Z_:][a-zA-Z0-9_.:-]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;
    let m;
    while ((m = attrRe.exec(raw)) !== null) {
      const name = m[1].toLowerCase();
      const val = m[2] !== undefined ? m[2] : m[3] !== undefined ? m[3] : m[4] !== undefined ? m[4] : '';
      attrs.set(name, val);
      if (name.startsWith('data-')) {
        const camel = name.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
        dataset[camel] = val;
      }
    }
    return { attrs, dataset };
  }

  function matchesSingle(el, sel) {
    const s = sel.trim();
    if (!s) return false;
    if (s.startsWith('#')) return el.id === s.slice(1);
    let rest = s;
    const tagMatch = rest.match(/^([a-zA-Z][a-zA-Z0-9_-]*)/);
    if (tagMatch) {
      if (el.tagName !== tagMatch[1].toUpperCase()) return false;
      rest = rest.slice(tagMatch[0].length);
    }
    const idMatch = rest.match(/#([a-zA-Z0-9_-]+)/);
    if (idMatch) {
      if (el.id !== idMatch[1]) return false;
      rest = rest.replace(idMatch[0], '');
    }
    for (const cm of rest.matchAll(/\.([a-zA-Z0-9_-]+)/g)) {
      if (!el.classList.contains(cm[1])) return false;
      rest = rest.replace(cm[0], '');
    }
    for (const am of rest.matchAll(/\[([a-zA-Z0-9_-]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g)) {
      const k = am[1].toLowerCase();
      const expected = am[2] !== undefined ? am[2] : am[3] !== undefined ? am[3] : am[4];
      if (k === 'open') { if (!el.open) return false; continue; }
      if (!el.hasAttribute(k)) return false;
      if (expected !== undefined && el.getAttribute(k) !== expected) return false;
    }
    return true;
  }

  function matchesSelector(el, sel) {
    return String(sel || '').split(',').some((part) => matchesSingle(el, part));
  }

  function makeEl(tag = 'div', id = '') {
    const listeners = new Map();
    const classes = new Set();
    const attrs = new Map();
    const children = [];
    const parsedNodes = [];
    let _innerHTML = '';
    let _textContent = '';

    const el = {
      tagName: tag.toUpperCase(),
      id,
      value: '',
      checked: false,
      disabled: false,
      open: false,
      scrollTop: 0,
      scrollLeft: 0,
      clientWidth: 100,
      scrollWidth: 200,
      dataset: {},
      style: { setProperty() {} },
      children,
      firstChild: null,
      parentNode: null,
      isConnected: true,
      get firstElementChild() { return children[0] || parsedNodes[0] || null; },
      classList: {
        add(...cs) { cs.forEach((c) => { if (c) classes.add(c); }); },
        remove(...cs) { cs.forEach((c) => classes.delete(c)); },
        toggle(c, force) {
          const on = force === undefined ? !classes.has(c) : Boolean(force);
          if (on) classes.add(c); else classes.delete(c);
          return on;
        },
        contains(c) { return classes.has(c); },
      },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((c) => classes.add(c));
      },
      get className() { return Array.from(classes).join(' '); },
      setAttribute(k, v) {
        const key = String(k).toLowerCase();
        attrs.set(key, String(v));
        if (key === 'id') el.id = String(v);
        if (key === 'class') el.className = String(v);
        if (key === 'disabled') el.disabled = true;
        if (key === 'value') el.value = String(v);
        if (key.startsWith('data-')) {
          const camel = key.slice(5).replace(/-([a-z0-9])/g, (_, c) => c.toUpperCase());
          el.dataset[camel] = String(v);
        }
      },
      getAttribute(k) { return attrs.has(String(k).toLowerCase()) ? attrs.get(String(k).toLowerCase()) : null; },
      hasAttribute(k) { return attrs.has(String(k).toLowerCase()); },
      removeAttribute(k) {
        const key = String(k).toLowerCase();
        attrs.delete(key);
        if (key === 'disabled') el.disabled = false;
      },
      addEventListener(ev, fn) {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      removeEventListener(ev, fn) {
        const list = listeners.get(ev);
        if (!list) return;
        const idx = list.indexOf(fn);
        if (idx !== -1) list.splice(idx, 1);
      },
      dispatchEvent(ev) {
        const type = typeof ev === 'string' ? ev : ev.type;
        const evt = typeof ev === 'string'
          ? { type, target: el, currentTarget: el, preventDefault() {}, stopPropagation() {}, stopImmediatePropagation() {} }
          : ev;
        [...(listeners.get(type) || [])].forEach((fn) => fn(evt));
      },
      click() {
        if (el.disabled) return;
        this.dispatchEvent({ type: 'click', target: el, currentTarget: el, preventDefault() {}, stopPropagation() {} });
      },
      appendChild(child) {
        children.push(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      prepend(child) {
        children.unshift(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      insertBefore(child) {
        children.unshift(child);
        child.parentNode = el;
        el.firstChild = children[0];
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      remove() {
        el.isConnected = false;
        if (el.parentNode && Array.isArray(el.parentNode.children)) {
          const idx = el.parentNode.children.indexOf(el);
          if (idx !== -1) el.parentNode.children.splice(idx, 1);
          el.parentNode.firstChild = el.parentNode.children[0] || null;
        }
      },
      contains(target) { return target === el || children.includes(target) || parsedNodes.includes(target); },
      closest(sel) { return matchesSelector(el, sel) ? el : null; },
      getBoundingClientRect() { return { left: 10, top: 10, right: 210, bottom: 110, width: 200, height: 100 }; },
      showModal() { el.open = true; },
      close() { el.open = false; this.dispatchEvent('close'); },
      focus() {},
      scrollIntoView() {},
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v || '');
        children.length = 0;
        parsedNodes.length = 0;
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|tr|form|details|summary)\b([^>]*)>/gi;
        let m;
        while ((m = tagRe.exec(_innerHTML)) !== null) {
          const tagName = m[1].toLowerCase();
          const { attrs: aMap, dataset: ds } = parseAttrs(m[2] || '');
          const node = makeEl(tagName, aMap.get('id') || '');
          for (const [k, val] of aMap.entries()) node.setAttribute(k, val);
          Object.assign(node.dataset, ds);
          if (aMap.has('checked')) node.checked = true;
          if (tagName === 'select') {
            const closeIdx = _innerHTML.indexOf('</select>', m.index);
            const inner = closeIdx !== -1 ? _innerHTML.slice(m.index + m[0].length, closeIdx) : '';
            const optRe = /<option\b([^>]*)>/gi;
            let om;
            let firstVal = null;
            let selVal = null;
            while ((om = optRe.exec(inner)) !== null) {
              const oa = parseAttrs(om[1] || '').attrs;
              const ov = oa.get('value') ?? '';
              if (firstVal === null) firstVal = ov;
              if (oa.has('selected')) selVal = ov;
            }
            node.value = selVal !== null ? selVal : (firstVal ?? '');
          }
          parsedNodes.push(node);
        }
      },
      get textContent() { return _textContent; },
      set textContent(v) { _textContent = String(v || ''); },
      querySelectorAll(sel) {
        const out = [];
        const seen = new Set();
        const visit = (list) => {
          for (const n of list) {
            if (seen.has(n)) continue;
            seen.add(n);
            if (matchesSelector(n, sel)) out.push(n);
            if (n._parsedNodes && n._parsedNodes.length) visit(n._parsedNodes);
            if (n.children && n.children.length) visit(n.children);
          }
        };
        visit(parsedNodes);
        visit(children);
        return out;
      },
      querySelector(sel) {
        const found = this.querySelectorAll(sel)[0] || null;
        if (found) return found;
        if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
        return null;
      },
      _parsedNodes: parsedNodes,
    };
    return el;
  }

  function ensureEl(id, tag = 'div') {
    if (!docMap.has(id)) docMap.set(id, makeEl(tag, id));
    return docMap.get(id);
  }

  const documentObj = {
    documentElement: makeEl('html'),
    body: makeEl('body'),
    activeElement: null,
    getElementById(id) {
      if (docMap.has(id)) return docMap.get(id);
      for (const root of docMap.values()) {
        const hit = root.querySelector(`#${id}`);
        if (hit && hit.id === id) return hit;
      }
      return null;
    },
    createElement(tag) { return makeEl(tag); },
    querySelectorAll(sel) {
      const out = [];
      const seen = new Set();
      for (const root of docMap.values()) {
        if (!seen.has(root) && matchesSelector(root, sel)) { seen.add(root); out.push(root); }
        for (const h of root.querySelectorAll(sel)) {
          if (!seen.has(h)) { seen.add(h); out.push(h); }
        }
      }
      return out;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return this.getElementById(sel.slice(1));
      return this.querySelectorAll(sel)[0] || null;
    },
    addEventListener() {},
  };

  return { docMap, makeEl, ensureEl, documentObj };
}

const dom = createMockDom();
globalThis.document = dom.documentObj;
globalThis.location = { protocol: 'https:', host: '127.0.0.1:8080', search: '?menu=1&theme=auto' };
globalThis.window = {
  innerWidth: 1280,
  innerHeight: 800,
  matchMedia: () => ({ matches: true }),
  birthseedDesktop: {
    authToken: 'test-token-123',
    setLang() {},
    saveTextFile: async () => ({ saved: true, path: '/tmp/x.txt' }),
    exportPDF: async () => ({ saved: true, path: '/tmp/album.pdf' }),
  },
};
globalThis.birthseedDesktop = globalThis.window.birthseedDesktop;
globalThis.HTMLDialogElement = class HTMLDialogElement {};

// Unref timers > 500ms so toast/save auto-clear timers never stall node --test exit
const origSetTimeout = globalThis.setTimeout;
globalThis.setTimeout = (fn, ms, ...args) => {
  const t = origSetTimeout(fn, ms, ...args);
  if (ms >= 500 && t && typeof t.unref === 'function') t.unref();
  return t;
};

const flush = () => new Promise((r) => origSetTimeout(r, 0));

// Import boot_prepaint first while location.search & documentElement are set
await import('../../internal/webui/assets/js/boot_prepaint.js');

const { state } = await import('../../internal/webui/assets/js/state.js');
const { rpc, connectWS, setPushHandler, setReconnectHandler, rejectPendingRPCs } = await import('../../internal/webui/assets/js/rpc.js');
const modalsBiz = await import('../../internal/webui/assets/js/actions/modals_business.js');
const visPlay = await import('../../internal/webui/assets/js/actions/visibility_playback.js');
const cmdsMod = await import('../../internal/webui/assets/js/actions/commands.js');
const intentsMod = await import('../../internal/webui/assets/js/actions/intents_routing.js');
const hubMod = await import('../../internal/webui/assets/js/actions/hub_render.js');

test('v450 boot_prepaint: sets resolved theme and data-boot-menu from URL params and desktop context', () => {
  assert.equal(dom.documentObj.documentElement.getAttribute('data-theme'), 'obsidian');
  assert.equal(dom.documentObj.documentElement.getAttribute('data-boot-menu'), '1');
});

test('v450 rpc: exercises HTTP fetch error/success branches and WebSocket RPC + push + reconnect lifecycle', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  const prevFetch = globalThis.fetch;
  const prevWS = globalThis.WebSocket;
  globalThis.birthseedWasmRPC = undefined;

  try {
    // 1. HTTP fetch success with Bearer header
    let lastHeaders = null;
    globalThis.fetch = async (_url, opts) => {
      lastHeaders = opts.headers;
      return { ok: true, status: 200, json: async () => ({ result: { ok: true } }) };
    };
    const r1 = await rpc('ping', {});
    assert.deepEqual(r1, { ok: true });
    assert.equal(lastHeaders.Authorization, 'Bearer test-token-123');

    // 2. HTTP non-OK with JSON error & without JSON error & invalid body & RPC error
    globalThis.fetch = async () => ({ ok: false, status: 400, json: async () => ({ error: { code: -32001, message: 'Bad req' } }) });
    await assert.rejects(() => rpc('bad', {}), (err) => err.code === -32001);

    globalThis.fetch = async () => ({ ok: false, status: 503, json: async () => { throw new Error('not json'); } });
    await assert.rejects(() => rpc('down', {}), (err) => err.code === -32099 && /503/.test(err.message));

    globalThis.fetch = async () => ({ ok: true, status: 200, json: async () => null });
    await assert.rejects(() => rpc('empty', {}), (err) => err.code === -32099 && /502/.test(err.message));

    globalThis.fetch = async () => ({ ok: true, status: 200, json: async () => ({ error: { code: -32002, message: 'Seq mismatch' } }) });
    await assert.rejects(() => rpc('seq', {}), (err) => err.code === -32002);

    // 3. WebSocket connect, RPC resolve/reject, push tick_delta, reconnect, error, close
    const wsInstances = [];
    class MockWS {
      static OPEN = 1;
      constructor(url, protocols) {
        this.url = url;
        this.protocols = protocols;
        this.readyState = 1;
        this.sent = [];
        this._listeners = new Map();
        wsInstances.push(this);
      }
      addEventListener(ev, fn) {
        if (!this._listeners.has(ev)) this._listeners.set(ev, []);
        this._listeners.get(ev).push(fn);
      }
      emit(ev, payload) { (this._listeners.get(ev) || []).forEach((fn) => fn(payload)); }
      send(s) { this.sent.push(JSON.parse(s)); }
    }
    globalThis.WebSocket = MockWS;

    let pushed = null;
    let reconnected = 0;
    setPushHandler((p) => { pushed = p; });
    setReconnectHandler(() => { reconnected++; });

    connectWS();
    const ws = wsInstances[0];
    assert.match(ws.url, /^wss:\/\//);
    assert.ok(ws.protocols.includes('bearer.test-token-123'));
    ws.emit('open', {});
    assert.equal(state.wsReady, true);

    // Send RPC over WS and resolve
    const pOk = rpc('ws.ping', { x: 1 });
    const req1 = ws.sent.at(-1);
    ws.emit('message', { data: JSON.stringify({ id: req1.id, result: { pong: true } }) });
    assert.deepEqual(await pOk, { pong: true });

    // Send RPC over WS and reject with error
    const pErr = rpc('ws.fail', {});
    const req2 = ws.sent.at(-1);
    ws.emit('message', { data: JSON.stringify({ id: req2.id, error: { code: -32005, message: 'Interrupt pending' } }) });
    await assert.rejects(() => pErr, (e) => e.code === -32005);

    // Invalid JSON ignored; push tick_delta delivered
    ws.emit('message', { data: '{bad json' });
    ws.emit('message', { data: JSON.stringify({ method: 'sim.tick_delta', params: { tick: 99 } }) });
    assert.deepEqual(pushed, { tick: 99 });

    // Error & Close rejects pending + triggers reconnect
    const pDrop = rpc('ws.drop', {});
    ws.emit('error', {});
    ws.emit('close', {});
    await assert.rejects(() => pDrop, /disconnected/);
    assert.equal(state.wsReady, false);

    // Second open invokes reconnectHandler
    ws.emit('open', {});
    assert.equal(reconnected, 1);

    // Clean up reconnect timer
    if (state.wsReconnectTimer) clearTimeout(state.wsReconnectTimer);
    state.wsReconnectTimer = null;
    state.ws = null;
    state.wsReady = false;
    rejectPendingRPCs('cleanup');
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
    globalThis.fetch = prevFetch;
    globalThis.WebSocket = prevWS;
  }
});

test('v450 actions/modals_business: save/load rename+delete, main menu, packs, business launch & 4-tab levers modal', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  const rpcLog = [];
  let failMethod = '';

  const baseBundle = {
    overview: { name: 'Alex', age_years: 32, city_id: 5, currency: 'USD', cash_local: { currency: 'USD' }, alive: true, tick: 10 },
    portfolio: {},
    timelines: [{ id: 'tl1', name: 'Main', actor_name: 'Alex', active: true }, { id: 'tl2', name: 'Alt', actor_name: 'Maya' }],
    contacts: [{ entity_id: 201, name: 'Jordan', age_years: 30, alive: true }],
    markets: [{ entity_id: 301, name: 'Acme Corp', ticker: 'ACME' }],
    countries: [{ iso3: 'SGP', country_name: 'Singapore' }],
    ui_visibility: { unlocked_panels: ['money', 'life.career'] },
  };

  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    rpcLog.push(req);
    if (failMethod && req.method === failMethod) {
      return JSON.stringify({ error: { code: -32000, message: `Fail ${req.method}` } });
    }
    if (req.method === 'timeline.list') return JSON.stringify({ result: { timelines: baseBundle.timelines, active_timeline_id: 'tl1' } });
    if (req.method === 'challenge.weekly') return JSON.stringify({ result: { week_id: '2026-W10', title: 'Sprint', code: 'WK10' } });
    if (req.method === 'query.hall_of_fame') return JSON.stringify({ result: { items: [] } });
    if (req.method === 'packs.list') return JSON.stringify({ result: { packs: [{ id: 'base', built_in: true }] } });
    if (req.method === 'sim.preview') return JSON.stringify({ result: { valid: true, guaranteed_deltas: [{ label: 'Cash', delta: '-$10k' }] } });
    if (req.method === 'sim.queue_action') return JSON.stringify({ result: { planned_actions: [], planned_action: { title: req.params.type } } });
    if (req.method === 'sim.apply') return JSON.stringify({ result: { ok: true, new_seq: 11 } });
    if (req.method === 'query.workstation_bundle') return JSON.stringify({ result: { head_seq: 11, timeline_id: 'tl1', ...baseBundle } });
    if (req.method === 'timeline.load' || req.method === 'timeline.create' || req.method === 'challenge.start') {
      return JSON.stringify({ result: { head_seq: 12, timeline_id: 'tl2', workstation: baseBundle } });
    }
    if (req.method === 'timeline.fork') return JSON.stringify({ result: { id: 'tl3', head_seq: 13 } });
    return JSON.stringify({ result: { ok: true } });
  };

  // Seed required DOM shells
  for (const id of [
    'toast-bar', 'main-menu-overlay', 'menu-continue-card', 'menu-weekly-card', 'menu-hof-strip', 'menu-recent-list',
    'dlg-packs', 'launch-packs-list', 'launch-packs-meta', 'dlg-save-load', 'save-load-list',
    'dlg-vitals', 'vitals-modal-body', 'dlg-identity', 'id-nickname-input',
    'dlg-business-launch', 'biz-launch-preview', 'biz-launch-sector', 'biz-launch-capital', 'biz-launch-gm', 'lbl-biz-launch-capital', 'biz-launch-error', 'btn-biz-launch-submit',
    'dlg-business-levers', 'lbl-biz-inject-amount', 'btn-biz-inject-submit', 'biz-levers-summary', 'biz-lev-hc', 'biz-lev-pricing', 'biz-lev-marketing', 'biz-lev-reinvest', 'biz-lev-gm',
    'biz-levers-error', 'biz-inject-presets', 'biz-inject-amount', 'biz-ops-preview', 'biz-capital-preview', 'biz-debt-section', 'biz-growth-section', 'biz-exit-section',
    'biz-pane-ops', 'biz-pane-capital', 'biz-pane-growth', 'biz-pane-exit', 'btn-biz-levers-apply',
    'dlg-interrupt', 'dlg-death',
  ]) {
    dom.ensureEl(id, id.startsWith('dlg-') ? 'dialog' : 'div');
  }

  try {
    state.bundle = baseBundle;
    state.timelineId = 'tl1';
    state.lang = 'en';

    // 1. Main Menu (success & error fallback)
    await modalsBiz.openMainMenu();
    assert.equal(state.mainMenuOpen, true);
    modalsBiz.closeMainMenu();
    assert.equal(state.mainMenuOpen, false);

    // 2. Packs modal (success & error)
    await modalsBiz.openPacksModal();
    failMethod = 'packs.list';
    await modalsBiz.openPacksModal();
    failMethod = '';

    // 3. Save/Load modal: rename (empty validation -> valid rename -> error) + delete
    await modalsBiz.openSaveLoadModal();
    const slList = dom.documentObj.getElementById('save-load-list');
    const renameBtn = slList.querySelector('[data-sl-rename]');
    if (renameBtn) {
      renameBtn.click();
      await flush();
      const rBody = dom.documentObj.getElementById('dlg-rename-timeline-body');
      const rFoot = dom.documentObj.getElementById('dlg-rename-timeline-foot');
      const inp = rBody.querySelector('#rename-tl-input');
      inp.value = '   ';
      rFoot.querySelector('#btn-rename-tl-save').click();
      await flush();
      assert.match(rBody.querySelector('#rename-tl-error').textContent, /non-empty/i);

      inp.value = 'Renamed Run';
      rFoot.querySelector('#btn-rename-tl-save').click();
      await flush();
      assert.ok(rpcLog.some((r) => r.method === 'timeline.rename' && r.params.name === 'Renamed Run'));
    }
    const delBtn = slList.querySelector('[data-sl-delete]');
    if (delBtn) {
      delBtn.click();
      await flush();
      assert.ok(rpcLog.some((r) => r.method === 'timeline.delete'));
    }

    // 4. Vitals & Identity modals
    modalsBiz.openVitalsModal('mental');
    assert.equal(dom.documentObj.getElementById('dlg-vitals').open, true);
    modalsBiz.openIdentityModal();
    assert.equal(dom.documentObj.getElementById('dlg-identity').open, true);

    // 5. Business Launch modal + preview + submit
    dom.documentObj.getElementById('biz-launch-sector').value = 'tech';
    dom.documentObj.getElementById('biz-launch-capital').value = '50000';
    dom.documentObj.getElementById('biz-launch-gm').checked = true;
    modalsBiz.openBusinessLaunchModal();
    await flush();
    await modalsBiz.submitBusinessLaunchForm();
    assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params.type === 'start_business'));

    // 6. Business Levers modal: all 4 tabs (ops, capital, growth, exit) + every action button
    const biz = { entity_id: 88, name: 'Nova Labs', headcount: 6, max_headcount: 20, pricing_lever: 0.1, marketing_lever: 0.2, reinvest_lever: 0.3, has_gm: false };
    modalsBiz.openBusinessLeversModal(biz, 'ops');
    await flush();
    await modalsBiz.submitBusinessLeversForm();
    assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params.type === 'set_business_levers'));

    modalsBiz.openBusinessLeversModal(biz, 'capital');
    await flush();
    dom.documentObj.getElementById('biz-inject-presets').querySelector('[data-biz-inj-preset="25000"]').click();
    await flush();
    await modalsBiz.submitBusinessCapitalForm();
    assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params.type === 'inject_business_capital'));

    const debtSec = dom.documentObj.getElementById('biz-debt-section');
    debtSec.querySelector('#biz-debt-amount').dispatchEvent('input');
    await flush();
    debtSec.querySelector('#btn-biz-take-debt').click();
    await flush();
    debtSec.querySelector('#btn-biz-raise-round').click();
    await flush();

    modalsBiz.switchBusinessLeversTab('growth');
    const growthSec = dom.documentObj.getElementById('biz-growth-section');
    growthSec.querySelector('#btn-biz-foreign-sub').click();
    await flush();
    growthSec.querySelector('#btn-biz-franchise').click();
    await flush();
    growthSec.querySelector('#btn-biz-cofounder').click();
    await flush();
    growthSec.querySelector('#btn-biz-acquire').click();
    await flush();

    modalsBiz.switchBusinessLeversTab('exit');
    const exitSec = dom.documentObj.getElementById('biz-exit-section');
    exitSec.querySelector('#btn-biz-ipo').click();
    await flush();
    exitSec.querySelector('#btn-biz-handover').click();
    await flush();
    exitSec.querySelector('#btn-biz-exit-now').click();
    await flush();

    const queuedTypes = new Set(rpcLog.filter((r) => r.method === 'sim.queue_action').map((r) => r.params.type));
    for (const expected of [
      'take_business_debt', 'raise_funding_round', 'open_foreign_subsidiary', 'launch_franchise_network',
      'recruit_cofounder', 'acquire_firm', 'take_company_public', 'handover_business', 'exit_business',
    ]) {
      assert.ok(queuedTypes.has(expected), `expected queued business cmd ${expected}`);
    }
  } finally {
    globalThis.birthseedWasmRPC = prevWasm;
  }
});

test('v450 actions/visibility_playback, commands, intents_routing & hub_render: full workflow & error branches', async () => {
  const prevWasm = globalThis.birthseedWasmRPC;
  const rpcLog = [];
  let advanceMode = 'milestone';
  let seqOnce = false;
  let queueUnknown = false;

  const makeBundle = (overrides = {}) => ({
    overview: { name: 'Alex', age_years: 18, city_id: 1, country_iso3: 'USA', currency: 'USD', alive: true, tick: 20, focus: 'grind_career', ...(overrides.overview || {}) },
    portfolio: {},
    timelines: [{ id: 'tl1', name: 'Main' }],
    contacts: [{ entity_id: 50, name: 'Sam', relation: 'Friend' }],
    countries: [{ iso3: 'DEU', country_name: 'Germany', cities: [{ def_id: 'berlin', name: 'Berlin' }] }],
    interrupts: overrides.interrupts || [],
    opportunities: [{ id: 'opp1', title: 'Grant', summary: 'Apply' }],
    active_processes: overrides.active_processes || [],
    planned_actions: [],
    chronicle: [{ seq: 5, text: 'Event 5' }],
    ui_visibility: overrides.ui_visibility || { unlocked_panels: ['money', 'life.career'], new_unlocks: ['life.career', 'money', 'life.education.university', 'people.social.dating', 'people.kinship.parenting'], secrets_count: 2 },
  });

  globalThis.birthseedWasmRPC = (reqStr) => {
    const req = JSON.parse(reqStr);
    rpcLog.push(req);
    if (req.method === 'sim.advance') {
      if (seqOnce) {
        seqOnce = false;
        return JSON.stringify({ error: { code: -32002, message: 'seq mismatch' } });
      }
      if (advanceMode === 'interrupt_err') return JSON.stringify({ error: { code: -32005, message: 'interrupt pending' } });
      if (advanceMode === 'generic_err') return JSON.stringify({ error: { code: -32000, message: 'boom' } });
      if (advanceMode === 'dead') return JSON.stringify({ result: { to_seq: 22, tick: 21, alive: false, ticks_executed: 1 } });
      if (advanceMode === 'zero') return JSON.stringify({ result: { to_seq: 22, tick: 21, alive: true, ticks_executed: 0 } });
      return JSON.stringify({ result: { to_seq: 22, tick: 21, alive: true, ticks_executed: 1, paused_by_milestone: true, paused_reason: 'Graduated' } });
    }
    if (req.method === 'sim.queue_action') {
      if (queueUnknown) return JSON.stringify({ error: { code: -32601, message: 'unknown method' } });
      return JSON.stringify({ result: { planned_actions: [{ id: 'q1', title: 'Job' }], planned_action: { title: 'Job' } } });
    }
    if (req.method === 'sim.cancel_queued_action') return JSON.stringify({ result: { planned_actions: [] } });
    if (req.method === 'sim.apply') return JSON.stringify({ result: { ok: true, new_seq: 23, notice: { text: 'Done!' } } });
    if (req.method === 'query.workstation_bundle') return JSON.stringify({ result: { head_seq: 22, timeline_id: 'tl1', ...makeBundle() } });
    if (req.method === 'query.autopilot') return JSON.stringify({ result: { meta: { enabled: true, preset: 'balanced', milestones: { graduation: true } } } });
    if (req.method === 'timeline.save') return JSON.stringify({ result: { head_seq: 24 } });
    if (req.method === 'session.set_prefs') return JSON.stringify({ result: { ...req.params, lang: req.params.lang || state.lang, display_price_basis: 'real_2026', font_scale: 115, audio_enabled: false, master_volume: 0.5, music_volume: 0.4, sfx_volume: 0.6, auto_invest_mode: 'index', auto_invest_basis: 'net_income', auto_invest_pct: 20, auto_invest_reserve_months: 6, default_cadence: 'month', storyteller_preset: 'balanced', pronoun_policy: 'standard', autopilot_preset: 'balanced', autopilot_milestones: {}, hide_decision_cards_auto: true, default_play_speed: 4, break_reminder_minutes: 60, tutorial_completed: true, tutorial_hints_enabled: true, leave_out_frightening_scenes: false, pause_and_reflect: true } });
    if (req.method === 'query.chronicle') return JSON.stringify({ result: { entries: [{ seq: 2, text: 'Earlier' }] } });
    if (req.method === 'query.global_cities') return JSON.stringify({ result: { cities: [{ city_name: 'Berlin', country_iso3: 'DEU' }] } });
    if (req.method === 'timeline.evolved_world') return JSON.stringify({ result: { timeline_id: 'tl_evolved' } });
    if (req.method === 'query.life_summary') return JSON.stringify({ result: { items: [{ entity_id: 99, name: 'Heir', relation: 'Child', age_years: 25, eligible: true }] } });
    if (req.method === 'query.life_reflection') return JSON.stringify({ result: { meta: {}, items: [] } });
    if (req.method === 'query.asset_liquidation') return JSON.stringify({ result: { items: [] } });
    if (req.method === 'query.social_person_detail') return JSON.stringify({ result: { person: { entity_id: 50, name: 'Sam' }, actions: [] } });
    if (req.method === 'query.sfc_ledger') return JSON.stringify({ result: { meta: {}, items: [] } });
    if (req.method === 'locale.catalog') return JSON.stringify({ result: { strings: { hello: 'world' } } });
    if (req.method === 'query.actions_hub') return JSON.stringify({ result: { items: [{ cmd_type: 'retire', available: false }] } });
    if (req.method === 'commands.catalog') return JSON.stringify({ result: { commands: [{ type: 'retire', title: 'Retire', category: 'life' }] } });
    if (req.method === 'challenge.weekly') return JSON.stringify({ result: { week_id: 'W1', title: 'Challenge', code: 'C1' } });
    if (req.method === 'challenge.start' || req.method === 'timeline.create') return JSON.stringify({ result: { head_seq: 1, timeline_id: 'tl_new', workstation: makeBundle() } });
    return JSON.stringify({ result: { meta: {}, items: [] } });
  };

  // Seed minimal DOM elements
  for (const id of [
    'toast-bar', 'sidebar-finance-block', 'tab-story', 'tab-life', 'tab-money', 'tab-world', 'tab-people',
    'panel-story', 'panel-life', 'panel-money', 'panel-world', 'panel-people',
    'btn-play', 'lbl-play', 'ico-play-use', 'btn-step-boundary', 'lbl-next-event', 'btn-speed', 'set-play-speed',
    'btn-autopilot', 'lbl-autopilot', 'btn-save', 'lbl-save', 'ico-save-use',
    'dlg-actions', 'cmd-search', 'cmd-selected-title', 'cmd-preview-box', 'btn-cmd-apply', 'cmd-list', 'cmd-cat-tabs', 'cmd-schema-form',
    'dlg-settings', 'dlg-shortcuts', 'dlg-timelines', 'weekly-challenge-info', 'notif-drawer', 'btn-notifications',
    'in-progress-popover', 'btn-in-progress', 'planned-queue-popover', 'foot-btn-queue',
    'dlg-audit-ledger', 'audit-ledger-modal-body', 'audit-ledger-modal-foot', 'dlg-audit-ledger-title',
    'dlg-death', 'death-summary-body', 'death-modal-foot', 'dlg-interrupt', 'minimized-decision-banner',
    'coaching-tip-bar', 'coaching-tip-text', 'dlg-fire-calculator', 'dlg-relocate-country', 'relocate-country-modal-body', 'relocate-country-modal-foot',
    'dlg-city-compare', 'city-compare-modal-body', 'city-compare-modal-foot', 'dlg-trip', 'trip-modal-body', 'trip-modal-foot',
    'dlg-lang-course', 'lang-course-modal-body', 'lang-course-modal-foot', 'dlg-education-enroll', 'edu-enroll-modal-body', 'edu-enroll-modal-foot',
    'dlg-person-dossier', 'person-dossier-body', 'dlg-family-planning', 'family-planning-body',
  ]) {
    dom.ensureEl(id, id.startsWith('dlg-') ? 'dialog' : 'div');
  }
  const nav = dom.ensureEl('subtab-nav-holder', 'div');
  nav.innerHTML = `
    <button data-life-sub="career"></button>
    <button data-life-sub="education"></button>
    <button data-people-sub="social"></button>
    <button data-people-sub="kinship"></button>
    <button data-people-sub="secrets"></button>
    <button data-people-sub="crime"></button>
    <button data-settings-tab="appearance"></button>
    <button data-settings-tab="gameplay"></button>
  `;

  try {
    state.lang = 'en';
    state.bundle = makeBundle();
    state.prevUnlockedSet = new Set(['life.housing']);
    state.contentFilter = 'classroom';
    assert.equal(visPlay.isPanelUnlocked('people.crime'), false);
    assert.equal(visPlay.isPanelUnlocked('money.items'), false);

    // Apply UI visibility with new unlocks + secrets count + locked fallbacks
    state.activeTab = 'money';
    state.moneySub = 'businesses';
    visPlay.applyUIVisibility({
      unlocked_panels: ['life.career', 'people.secrets'],
      new_unlocks: ['life.career', 'money', 'life.education.university', 'people.social.dating', 'people.kinship.parenting'],
      secrets_count: 3,
      show_finance_sidebar: true,
    });
    assert.equal(state.activeTab, 'story');

    state.activeTab = 'people';
    state.peopleSub = 'crime';
    visPlay.applyUIVisibility({ unlocked_panels: ['money'], secrets_count: 0 });
    assert.equal(state.peopleSub, 'social');

    // markPanelsSeen
    state.bundle.ui_visibility = { unlocked_panels: ['money'], new_unlocks: ['money'] };
    visPlay.markPanelsSeen(['money']);
    await flush();
    assert.ok(rpcLog.some((r) => r.method === 'ui.mark_panels_seen'));

    // trackCompletedActiveProcesses
    state.prevProcessMap = new Map([['p1', { id: 'p1', title: 'MBA', months_remaining: 1 }]]);
    visPlay.trackCompletedActiveProcesses({ active_processes: [] });

    // stepUntilBoundary: seq retry + milestone break, dead, zero, -32005, generic error
    state.bundle = makeBundle();
    state.autopilotEnabled = true;
    state.autopilotPaused = true;
    state.autopilotPausedByInterrupt = false;
    seqOnce = true;
    advanceMode = 'milestone';
    await visPlay.stepUntilBoundary();
    assert.equal(state.boundaryRunning, false);

    state.autopilotEnabled = false;
    advanceMode = 'dead';
    await visPlay.stepUntilBoundary();
    advanceMode = 'zero';
    await visPlay.stepUntilBoundary();
    advanceMode = 'interrupt_err';
    await visPlay.stepUntilBoundary();
    advanceMode = 'generic_err';
    await visPlay.stepUntilBoundary();

    // Playback controls & saveActiveTimeline & toggleAutopilot
    visPlay.setPlaySpeed(8);
    assert.equal(state.playSpeed, 8);
    visPlay.cyclePlaySpeed();
    assert.equal(state.playSpeed, 16);
    visPlay.startAutoPlay();
    assert.equal(state.playing, true);
    visPlay.toggleAutoPlay();
    assert.equal(state.playing, false);
    await visPlay.toggleAutopilot();
    await visPlay.saveActiveTimeline();
    assert.ok(rpcLog.some((r) => r.method === 'timeline.save'));

    // Commands: queue fallback to sim.apply + cancelQueuedAction + advanceTicks multi + startDemoPreset + startChallenge + savePrefs
    queueUnknown = true;
    const okFallback = await cmdsMod.applyCommand('apply_job', { career_def_id: 'dev' }, { notify: true });
    assert.equal(okFallback, true);
    queueUnknown = false;
    await cmdsMod.cancelQueuedAction('q1');

    state.autopilotEnabled = false;
    state.bundle = makeBundle({ interrupts: [{ id: 'i1', title: 'Choice', choices: [{ id: 'c1', label: 'Yes' }] }] });
    cmdsMod.minimizeInterrupt();
    assert.equal(state.minimizedInterruptId, 'i1');
    cmdsMod.reopenInterrupt();
    assert.equal(state.minimizedInterruptId, '');
    state.resumePlayAfterInterrupt = true;
    await cmdsMod.resolveInterrupt('i1', 'c1');
    visPlay.stopAutoPlay(false);

    advanceMode = 'milestone';
    await cmdsMod.advanceTicks(2);
    await cmdsMod.startDemoPreset('age25');
    await cmdsMod.startChallenge('WK10');
    cmdsMod.applyContentFilterUI();
    await cmdsMod.savePrefs({ lang: 'ru', theme: 'light' });
    assert.equal(state.lang, 'ru');
    state.lang = 'en';

    // Intents & routing
    intentsMod.navigateRouteTab('people:items');
    assert.equal(state.activeTab, 'money');
    assert.equal(state.moneySub, 'items');
    intentsMod.navigateRouteTab('people:legacy:retirement');
    assert.equal(state.legacySub, 'retirement');

    const country = { iso3: 'DEU', country_name: 'Germany', cities: [{ def_id: 'berlin', name: 'Berlin' }] };
    await intentsMod.openPersonDossier(50);
    await intentsMod.openWorldRelocateModal(country);
    await intentsMod.openWorldCityCompareModal(country);
    await intentsMod.openWorldTripModal(country, false);
    await intentsMod.openWorldLangCourseModal(country);
    await intentsMod.openWorldStudyAbroadModal(country);
    await intentsMod.openFireModal();
    await intentsMod.openFamilyPlanningFlow({ entity_id: 50 });
    await intentsMod.openAuditLedgerModal();
    dom.documentObj.getElementById('audit-ledger-modal-foot').querySelector('[data-close]').click();

    for (const intent of [
      'open_tax_fire_sim', 'open_visa_matrix', 'open_city_compare', 'open_job_search',
      'identity_beliefs', 'toggle_play', 'step_month', 'cycle_focus', 'toggle_inspector',
      'open_settings', 'open_autopilot_modal', 'open_help', 'fork_timeline', 'toggle_lang', 'cycle_icon_mode',
    ]) {
      const handled = await intentsMod.handleIntentAction(intent);
      assert.equal(handled, true, `expected intent ${intent} handled`);
    }
    visPlay.stopAutoPlay(false);
    assert.equal(await intentsMod.handleIntentAction('nonexistent_intent'), false);
    intentsMod.openNotificationsDrawer();
    intentsMod.openNotificationsDrawer();

    // Hub render: locale catalog, openActionInHub, bookmark, loadMoreChronicle, searchGlobalCities, startEvolvedWorld, openDeathDialog, selectTradeMarket, handleOpportunityAction
    await hubMod.refreshLocaleCatalog();
    await hubMod.refreshActionsHubIfStale(true);
    await hubMod.openActionInHub('retire');
    await hubMod.toggleChronicleBookmark(5);
    state.chronicleBefore = 5;
    state.chronExhausted = false;
    await hubMod.loadMoreChronicle();
    await hubMod.searchGlobalCities('Berlin');
    assert.equal(state.globalCityResults.length, 1);
    await hubMod.openDeathDialog();
    assert.equal(await hubMod.startEvolvedWorld(), true);
    await hubMod.selectTradeMarket({ entity_id: 11, name: 'Tech' });
    await hubMod.handleOpportunityAction('accept', 'opp1');
    await hubMod.handleOpportunityAction('pin', 'opp1');
    await hubMod.handleOpportunityAction('dismiss', 'opp1');
  } finally {
    visPlay.stopAutoPlay(false);
    globalThis.birthseedWasmRPC = prevWasm;
  }
});
