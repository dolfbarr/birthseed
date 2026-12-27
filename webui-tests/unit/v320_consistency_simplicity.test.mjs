import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, '../..');
const ASSETS = path.join(ROOT, 'internal/webui/assets');

function createInteractiveDOM() {
  const byId = new Map();
  const makeNode = (tag = 'div', id = '') => {
    const classes = new Set();
    const listeners = new Map();
    const attrs = new Map();
    const children = [];
    const node = {
      tagName: tag.toUpperCase(),
      id,
      value: '',
      checked: false,
      disabled: false,
      open: false,
      textContent: '',
      style: {},
      dataset: {},
      children,
      _html: '',
      _rect: { left: 100, right: 500, top: 100, bottom: 400, width: 400, height: 300 },
      classList: {
        add: (...c) => c.forEach((x) => x && classes.add(x)),
        remove: (...c) => c.forEach((x) => classes.delete(x)),
        toggle: (x, f) => {
          if (f === undefined) {
            if (classes.has(x)) classes.delete(x);
            else classes.add(x);
          } else if (f) classes.add(x);
          else classes.delete(x);
        },
        contains: (x) => classes.has(x),
      },
      get className() { return Array.from(classes).join(' '); },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((x) => classes.add(x));
      },
      setAttribute(k, v) {
        attrs.set(k, String(v));
        if (k === 'id') { this.id = String(v); byId.set(this.id, this); }
        if (k === 'class') this.className = String(v);
        if (k.startsWith('data-')) {
          const camel = k.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
          this.dataset[camel] = String(v);
        }
      },
      getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
      removeAttribute(k) { attrs.delete(k); },
      addEventListener(ev, fn) {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      dispatchEvent(evOrType, payload = {}) {
        const type = typeof evOrType === 'string' ? evOrType : evOrType.type;
        const ev = typeof evOrType === 'string' ? { type, target: node, currentTarget: node, ...payload } : evOrType;
        for (const fn of listeners.get(type) || []) fn(ev);
      },
      click() { this.dispatchEvent('click'); },
      focus() {},
      getBoundingClientRect() { return this._rect; },
      showModal() { this.open = true; },
      close() {
        const wasOpen = this.open;
        this.open = false;
        if (wasOpen) this.dispatchEvent('close');
      },
      appendChild(child) {
        children.push(child);
        if (child && child.id) byId.set(child.id, child);
        return child;
      },
      prepend(child) {
        children.unshift(child);
        if (child && child.id) byId.set(child.id, child);
        return child;
      },
      _parseChildrenFromHTML(html) {
        children.length = 0;
        const tagRe = /<(button|input|select|div|span|strong|dialog)\b([^>]*)>/gi;
        let m;
        while ((m = tagRe.exec(html))) {
          const cTag = m[1];
          const rawAttrs = m[2] || '';
          const child = makeNode(cTag);
          const attrRe = /([a-zA-Z0-9_-]+)="([^"]*)"/g;
          let am;
          while ((am = attrRe.exec(rawAttrs))) {
            child.setAttribute(am[1], am[2]);
            if (am[1] === 'value') child.value = am[2];
          }
          if (/\bdisabled\b/.test(rawAttrs)) child.disabled = true;
          children.push(child);
        }
      },
      get innerHTML() { return this._html; },
      set innerHTML(v) {
        this._html = String(v || '');
        this._parseChildrenFromHTML(this._html);
      },
      _matches(sel) {
        if (sel.startsWith('#')) return this.id === sel.slice(1);
        if (sel.startsWith('.')) return classes.has(sel.slice(1));
        if (sel.startsWith('[')) {
          const mm = sel.match(/^\[([a-zA-Z0-9_-]+)(?:="([^"]*)")?\]$/);
          if (!mm) return false;
          const got = this.getAttribute(mm[1]);
          return mm[2] === undefined ? got !== null : got === mm[2];
        }
        return this.tagName === sel.toUpperCase();
      },
      querySelectorAll(sel) {
        const parts = sel.split(',').map((s) => s.trim()).filter(Boolean);
        const out = [];
        const walk = (n) => {
          for (const ch of n.children || []) {
            if (parts.some((p) => ch._matches(p))) out.push(ch);
            walk(ch);
          }
        };
        walk(this);
        return out;
      },
      querySelector(sel) { return this.querySelectorAll(sel)[0] || null; },
    };
    if (id) byId.set(id, node);
    return node;
  };

  const body = makeNode('body', 'doc-body');
  const doc = {
    documentElement: makeNode('html', 'doc-html'),
    body,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => makeNode(tag),
    querySelectorAll: (sel) => body.querySelectorAll(sel),
    querySelector: (sel) => body.querySelector(sel),
  };
  doc.documentElement.lang = 'ru';
  globalThis.document = doc;
  globalThis.HTMLDialogElement = function HTMLDialogElement() {};
  return { doc, byId, makeNode, body };
}

test('V32-UI-04 & V32-UI-05: ensureModalDialog backdrop guard & submitModalCommand error/close contract', async () => {
  const { body } = createInteractiveDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { ensureModalDialog, submitModalCommand, openAmountPickerModal, renderPreviewSummaryHTML } = await import('../../internal/webui/assets/js/ui_kit.js');

  state.lang = 'ru';
  let closedCount = 0;
  const dlg = ensureModalDialog('dlg-test-v32', 'Заголовок теста', {
    sizeClass: 'modal-narrow',
    onClose: () => { closedCount += 1; },
  });
  assert.ok(dlg, 'ensureModalDialog must create dialog');
  assert.ok(dlg.innerHTML.includes('modal-title-text'), 'ensureModalDialog must use standardized .modal-title-text');
  dlg.showModal();
  assert.equal(dlg.open, true);

  // Clicking INSIDE dialog rect (e.g. native <select> popup in Chromium/Electron) must NOT close modal
  dlg.dispatchEvent('mousedown', { target: dlg, clientX: 250, clientY: 200 });
  assert.equal(dlg.open, true, 'V32-UI-04: mousedown inside bounding rect must not dismiss dialog');

  // Clicking OUTSIDE dialog rect (true backdrop click) MUST close modal & invoke onClose
  dlg.dispatchEvent('mousedown', { target: dlg, clientX: 10, clientY: 10 });
  assert.equal(dlg.open, false, 'V32-UI-04: mousedown outside bounding rect closes dialog');
  assert.equal(closedCount, 1, 'onClose callback invoked');

  // submitModalCommand: keeps modal open & renders state.lastCommandError on failure
  dlg.showModal();
  const errEl = body.appendChild(globalThis.document.createElement('div'));
  errEl.setAttribute('class', 'modal-inline-error hidden');
  const btn = globalThis.document.createElement('button');
  state.lastCommandError = 'Недостаточно ликвидных средств';
  const okFail = await submitModalCommand(dlg, async () => false, 'test_cmd', {}, { errorEl: errEl, submitBtn: btn });
  assert.equal(okFail, false);
  assert.equal(dlg.open, true, 'V32-UI-05: modal stays open on command failure');
  assert.equal(errEl.textContent, 'Недостаточно ликвидных средств');
  assert.equal(errEl.classList.contains('hidden'), false);

  // submitModalCommand: clears error & closes modal on success
  state.lastCommandError = '';
  const okPass = await submitModalCommand(dlg, async () => true, 'test_cmd', {}, { errorEl: errEl, submitBtn: btn });
  assert.equal(okPass, true);
  assert.equal(dlg.open, false, 'V32-UI-05: modal closes when command succeeds');
  assert.equal(errEl.classList.contains('hidden'), true);

  // renderPreviewSummaryHTML handles canonical sim.preview shape
  const prevHtml = renderPreviewSummaryHTML({
    valid: true,
    guaranteed_deltas: [{ label: 'Наличные', delta_text: '-$5,000', tone: 'neg' }],
    odds_text: '84%',
    projected_rate: '7.2% APR',
    warnings: ['Высокая долговая нагрузка'],
  }, 'ru');
  assert.match(prevHtml, /Наличные: -\$5,000/);
  assert.match(prevHtml, /84%/);
  assert.match(prevHtml, /7\.2% APR/);
  assert.match(prevHtml, /Высокая долговая нагрузка/);

  // openAmountPickerModal renders presets, currency, live preview & submits built payload
  let pickedPayload = null;
  const pickerDlg = openAmountPickerModal({
    id: 'dlg-test-picker',
    title: 'Тест суммы',
    currency: 'EUR',
    defaultMajor: 2000,
    presets: [1000, 5000],
    onPreview: async () => ({ valid: true, guaranteed_deltas: [{ label: 'Кэш', delta_text: '-€2,000' }] }),
    onSubmit: (payload, ctx) => {
      pickedPayload = payload;
      ctx.dlg.close();
    },
    lang: 'ru',
  });
  assert.ok(pickerDlg && pickerDlg.open);
  const foot = globalThis.document.getElementById('dlg-test-picker-foot');
  assert.match(foot.innerHTML, /Отмена/);
  foot.querySelector('#dlg-test-picker-submit').click();
  assert.deepEqual(pickedPayload, { amount: 200000 });
  assert.equal(pickerDlg.open, false);
});

test('V32-UI-02: #dlg-credit-action sends flat sim.preview payload and handles error fallback without hanging', async () => {
  const { makeNode, body } = createInteractiveDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { openCreditActionModal } = await import('../../internal/webui/assets/js/render_money.js');

  const dlg = makeNode('dialog', 'dlg-credit-action');
  makeNode('strong', 'dlg-credit-action-title');
  const crBody = makeNode('div', 'credit-action-modal-body');
  dlg.appendChild(crBody);
  body.appendChild(dlg);

  state.lang = 'ru';
  state.bundle = { overview: { currency: 'USD', cash_local: { currency: 'USD', symbol: '$' } } };

  const rpcCalls = [];
  globalThis.birthseedWasmRPC = (rawReq) => {
    const req = typeof rawReq === 'string' ? JSON.parse(rawReq) : rawReq;
    rpcCalls.push(req);
    return JSON.stringify({
      jsonrpc: '2.0',
      id: req.id || 1,
      result: {
        valid: true,
        odds_text: '92%',
        projected_rate: '8.5%',
        guaranteed_deltas: [{ label: 'Долг', delta_text: '+$5,000' }],
      },
    });
  };

  openCreditActionModal('borrow', { canDrawCreditLine: true, age: 30 }, async () => true);
  await new Promise((r) => setTimeout(r, 25));

  assert.equal(rpcCalls.length >= 1, true);
  assert.equal(rpcCalls[0].method, 'sim.preview');
  assert.equal(rpcCalls[0].params.type, 'draw_credit_line', 'V32-UI-02: flat top-level type (never nested command)');
  assert.equal(rpcCalls[0].params.command, undefined, 'V32-UI-02: no legacy nested command wrapper');
  assert.match(crBody.querySelector('#credit-modal-preview').innerHTML, /92%/);
  assert.match(crBody.querySelector('#credit-modal-preview').innerHTML, /\+\$5,000/);

  // RPC failure must show clean fallback (never stick on "Расчёт…")
  globalThis.birthseedWasmRPC = () => JSON.stringify({ jsonrpc: '2.0', id: 2, error: { code: -32000, message: 'offline' } });
  openCreditActionModal('borrow', { canDrawCreditLine: true, age: 30 }, async () => true);
  await new Promise((r) => setTimeout(r, 25));
  const errHtml = crBody.querySelector('#credit-modal-preview').innerHTML;
  assert.doesNotMatch(errHtml, /Расчёт…/, 'V32-UI-02: preview must not stick on loading text after RPC error');
  delete globalThis.birthseedWasmRPC;
});

test('V32-UI-03: renderTradeTicket uses dedicated #dlg-trade-ticket and clears state on native close', async () => {
  const { makeNode, body } = createInteractiveDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderTradeTicket } = await import('../../internal/webui/assets/js/render_center.js');

  const dlg = makeNode('dialog', 'dlg-trade-ticket');
  makeNode('strong', 'dlg-trade-ticket-title');
  const tBody = makeNode('div', 'trade-ticket-modal-body');
  const tFoot = makeNode('div', 'trade-ticket-modal-foot');
  dlg.appendChild(tBody);
  dlg.appendChild(tFoot);
  body.appendChild(dlg);

  const autoDlg = makeNode('dialog', 'dlg-auto-invest');
  body.appendChild(autoDlg);

  globalThis.birthseedWasmRPC = async () => ({ valid: true, guaranteed_deltas: [{ label: 'Кэш', delta_text: '-$120' }] });
  state.lang = 'en';
  state.bundle = { overview: { currency: 'USD' }, portfolio: { total_cash_reserve: { formatted: '$5,000', currency: 'USD', minor_units: 500000 } } };
  state.tradeMarket = { entity_id: 77, ticker: 'ACME', name: 'Acme Corp', price: { formatted: '$120.00', currency: 'USD', minor_units: 12000 }, held_shares: 3 };
  state.tradeLiq = { items: [{ qty_millis: 1000, label: '1 sh', gross_text: '$120' }] };

  renderTradeTicket(async () => true);
  assert.equal(dlg.open, true, 'V32-UI-03: dedicated #dlg-trade-ticket opens');
  assert.equal(autoDlg.open, false, 'V32-UI-03: #dlg-auto-invest is never hijacked');
  assert.match(tFoot.innerHTML, /btn-close-ticket[\s\S]*btn-trade-buy/, 'V32-UI-09: Close left, Buy primary right');

  // Native Escape / close event must clear state.tradeMarket & state.tradeLiq
  dlg.close();
  assert.equal(state.tradeMarket, null, 'V32-UI-03: native close clears tradeMarket');
  assert.equal(state.tradeLiq, null, 'V32-UI-03: native close clears tradeLiq');
  delete globalThis.birthseedWasmRPC;
});

test('V32-UI-01, V32-UI-06, V32-UI-07, V32-UI-10, V32-UI-14, V32-UI-20: Businesses 2-button row, 4-tab levers, no decoy input, clean drawer close & direct container render', async () => {
  const { makeNode, body } = createInteractiveDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderMoneyGroup, openFireCalculatorModal, openFamilyPlanningModal } = await import('../../internal/webui/assets/js/render_center.js');
  const { openFIRECalculatorModal } = await import('../../internal/webui/assets/js/render_money.js');
  const { openFamilyPlanningModal: canonicalFP } = await import('../../internal/webui/assets/js/render_profile.js');
  const { openNotificationsDrawer } = await import('../../internal/webui/assets/js/actions.js');
  const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  // V32-UI-07: Single canonical references re-exported (zero duplicate modal implementations)
  assert.equal(openFireCalculatorModal, openFIRECalculatorModal);
  assert.equal(openFamilyPlanningModal, canonicalFP);

  // V32-UI-01 & V32-UI-06: Static source contracts
  const actionsDir = path.join(ASSETS, 'js/actions');
  const actionsSrc = [
    fs.readFileSync(path.join(ASSETS, 'js/actions.js'), 'utf8'),
    ...(fs.existsSync(actionsDir) ? fs.readdirSync(actionsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(actionsDir, f), 'utf8')) : []),
  ].join('\n');
  assert.match(actionsSrc, /import\s*\{[\s\S]*openEducationEnrollModal[\s\S]*\}\s*from\s*'\.\.?\/render_center\.js'/, 'V32-UI-01: actions modules import openEducationEnrollModal');
  const indexHtml = fs.readFileSync(path.join(ASSETS, 'index.html'), 'utf8');
  assert.doesNotMatch(indexHtml, /id="biz-launch-name"/, 'V32-UI-06: decoy #biz-launch-name removed');
  assert.match(indexHtml, /id="dlg-trade-ticket"/, 'V32-UI-03: dedicated #dlg-trade-ticket exists in index.html');
  assert.match(indexHtml, /data-biz-tab="ops"[\s\S]*data-biz-tab="capital"[\s\S]*data-biz-tab="growth"[\s\S]*data-biz-tab="exit"/, 'V32-UI-20: 4-tab #dlg-business-levers in index.html');

  // V32-UI-10: openNotificationsDrawer closes #planned-queue-popover and resets aria-expanded
  const notifPop = makeNode('div', 'notif-drawer');
  notifPop.classList.add('hidden');
  const queuePop = makeNode('div', 'planned-queue-popover');
  const notifBtn = makeNode('button', 'btn-notifications');
  const queueBtn = makeNode('button', 'foot-btn-queue');
  queueBtn.setAttribute('aria-expanded', 'true');
  body.appendChild(notifPop);
  body.appendChild(queuePop);
  body.appendChild(notifBtn);
  body.appendChild(queueBtn);
  openNotificationsDrawer();
  assert.equal(notifPop.classList.contains('hidden'), false);
  assert.equal(queuePop.classList.contains('hidden'), true, 'V32-UI-10: sibling planned queue closed');
  assert.equal(queueBtn.getAttribute('aria-expanded'), 'false', 'V32-UI-10: sibling aria-expanded reset');

  // V32-UI-13 & V32-UI-20: Businesses row has strictly 2 actions ([Manage] + [Exit]) and toggles tax retainer dynamically
  state.lang = 'en';
  state.bundle = { overview: { age_years: 30, currency: 'USD' }, contacts: [], markets: [] };
  const moneyEl = makeNode('div', 'money-content');
  makeNode('div', 'money-markets-wrap');
  makeNode('div', 'money-planners-sub');
  body.appendChild(moneyEl);
  let openedLevers = null;
  const applied = [];
  renderMoneyGroup(
    'businesses',
    {},
    [],
    { businesses: { meta: { tax_retainer_active: true }, items: [{ entity_id: 501, name: 'Nova Labs', archetype: 'tech_startup', headcount: 4 }] } },
    () => {},
    (cmd, p) => applied.push({ cmd, p }),
    () => {},
    { onOpenBusinessLevers: (biz, tab) => { openedLevers = { biz, tab }; } },
  );
  const bizRowBtns = moneyEl.querySelectorAll('[data-biz-cmd]');
  assert.equal(bizRowBtns.length, 2, 'V32-UI-20: Businesses row collapses 11 buttons to 2 ([Manage] + [Exit])');
  moneyEl.querySelector('[data-biz-cmd="manage"]').click();
  assert.equal(openedLevers.biz.entity_id, 501);
  assert.equal(openedLevers.tab, 'ops');
  moneyEl.querySelector('[data-biz-global="set_tax_retainer"]').click();
  assert.deepEqual(applied[0], { cmd: 'set_tax_retainer', p: { enable: false } }, 'V32-UI-13: set_tax_retainer toggles current state');

  // V32-UI-14: renderCapitalPanel & renderPowerPanel accept explicit container element without ID swap
  const customCap = makeNode('div', 'custom-cap-slot');
  renderCapitalPanel(customCap, 'fo', { meta: { active: false }, items: [] }, () => {});
  assert.equal(customCap.id, 'custom-cap-slot', 'V32-UI-14: container ID untouched');
  assert.ok(customCap.innerHTML.length > 0);
  const customPow = makeNode('div', 'custom-pow-slot');
  renderPowerPanel(customPow, 'secrets', { meta: { own_count: 0 }, items: [] }, () => {});
  assert.equal(customPow.id, 'custom-pow-slot', 'V32-UI-14: container ID untouched');
  assert.ok(customPow.innerHTML.length > 0);
});

test('V32-UI-11 / V32-L10N-15, V32-L10N-16, V32-L10N-20: Full 186-country ISO3 coverage, Death Reflection fix & strict RU assertion gate', async () => {
  const { makeNode, body } = createInteractiveDOM();
  const { ISO3_FALLBACK_NAMES } = await import('../../internal/webui/assets/js/format.js');
  const { localizeCountryISO } = await import('../../internal/webui/assets/js/i18n_ui.js');
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderDeathModal } = await import('../../internal/webui/assets/js/render_center.js');

  // V32-L10N-16: All 186 countries covered in EN & RU
  const isoKeys = Object.keys(ISO3_FALLBACK_NAMES);
  assert.ok(isoKeys.length >= 186, `ISO3 fallback table covers all 186 countries (got ${isoKeys.length})`);
  assert.ok(isoKeys.every((k) => ISO3_FALLBACK_NAMES[k].en && ISO3_FALLBACK_NAMES[k].ru), 'Every ISO3 entry has both EN and RU names');
  assert.equal(localizeCountryISO('BTN', '', 'ru'), 'Бутан');
  assert.equal(localizeCountryISO('ISL', '', 'ru'), 'Исландия');
  assert.equal(localizeCountryISO('URY', '', 'en'), 'Uruguay');

  // V32-UI-11 / V32-L10N-15: Death modal Cohort Peers localizes ISO3 properly (never prints "ru"!)
  state.lang = 'ru';
  state.bundle = { overview: { full_name: 'Иван Петров', age_years: 80 } };
  const dBody = makeNode('div', 'death-summary-body');
  body.appendChild(dBody);
  renderDeathModal(
    { meta: { full_name: 'Иван Петров', age_years: 80, death_cause: 'Старость' }, items: [] },
    { meta: { summary_note: 'Итог', cohort_peers: [{ name: 'Ли Мин', country_iso3: 'KOR', summary_text: 'Инженер' }] }, items: [{ label: 'Возраст', actor_value: '80', benchmark_text: '78', delta_text: '+2', source_note: 'UN' }] },
    () => {},
    () => {},
    () => {},
  );
  assert.match(dBody.innerHTML, /Южная Корея/, 'V32-UI-11: Cohort peer ISO3 localized to RU country name');
  assert.doesNotMatch(dBody.innerHTML, /<span class="muted">ru<\/span>/, 'V32-UI-11: never leaks "ru" as fallback country');

  // V32-L10N-20: workstation_assertions.mjs removes blanket /^[A-Z]{3}$/ exemption
  const assertSrc = fs.readFileSync(path.join(ROOT, 'webui-tests/e2e/helpers/workstation_assertions.mjs'), 'utf8');
  assert.doesNotMatch(assertSrc, /if\s*\(\/\^\[A-Z\]\{3\}\$\/\.test\(tok\)\)\s*return\s+true;/, 'V32-L10N-20: blanket 3-letter uppercase exemption removed');
});

test('V32-UI-24 & V32-UI-25: Calm 2-section Lifestyle (<details> for unstarted Magnum Opus) & decluttered Contact Cards', async () => {
  const { makeNode, body } = createInteractiveDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifestyleView, renderRelationshipsDatingView } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 28, health: 88, stress: 20 } };

  // V32-UI-24: Lifestyle uses 2 calm groups + collapses unstarted Magnum Opus / Collections into <details>
  const lifeEl = makeNode('div', 'life-content');
  body.appendChild(lifeEl);
  renderLifestyleView(
    lifeEl,
    { meta: { age_years: 28, lifestyle_tier: 'modest', hobbies: [] } },
    { items: [{ tier: 'modest', label: 'Скромный', current: true }] },
    { items: [] },
    () => {},
    {
      lang: 'ru',
      agency_rhythm: { meta: { routine_blocks: [10, 10, 6, 5, 5, 4] } },
      sanctuary: { meta: { passion_projects: [], passion_options: [{ kind: 'novel', name: 'Роман', cost_text: '$1,000' }], collections: [{ id: 'c1', name: 'Книги', owned_count: 0, total_count: 5 }] } },
    },
  );
  assert.match(lifeEl.innerHTML, /id="lifestyle-daily-living"/);
  assert.match(lifeEl.innerHTML, /id="lifestyle-personal-pursuits"/);
  assert.match(lifeEl.innerHTML, /<details class="studio-adv-details" id="lifestyle-magnum-details"/, 'V32-UI-24: unstarted Magnum Opus/Collections tucked in <details>');

  // V32-UI-25: Contact Card hides compatibility when compatibility_label === '', has zero duplicate compatibility on subtitle, caps inline buttons to 2
  const socEl = makeNode('div', 'people-content');
  body.appendChild(socEl);
  renderRelationshipsDatingView(
    socEl,
    {
      meta: { committed_partner_count: 0 },
      items: [
        {
          person_id: 10,
          name: 'Дмитрий',
          relation: 'friend',
          relation_text: 'Друг',
          age_years: 29,
          strength: 75,
          compatibility: 82,
          compatibility_label: '',
          alive: true,
          available_actions: [
            { kind: 'hang_out', title: 'Встретиться', command_type: 'social_action', payload: { target_id: 10, kind: 'hang_out' }, enabled: true },
            { kind: 'ask_favor', title: 'Попросить помощь', command_type: 'social_action', payload: { target_id: 10, kind: 'ask_favor' }, enabled: true },
            { kind: 'gift', title: 'Подарить', command_type: 'social_action', payload: { target_id: 10, kind: 'gift' }, enabled: true },
          ],
        },
        {
          person_id: 11,
          name: 'Елена',
          relation: 'dating',
          relation_text: 'Симпатия',
          age_years: 27,
          strength: 80,
          compatibility: 91,
          compatibility_label: 'Отличная пара',
          alive: true,
          available_actions: [
            { kind: 'date_night', title: 'Свидание', command_type: 'social_action', payload: { target_id: 11, kind: 'date_night' }, enabled: true },
            { kind: 'propose', title: 'Сделать предложение', command_type: 'propose', payload: { target_id: 11 }, enabled: false, reason: 'Нужна близость 90+' },
          ],
        },
      ],
    },
    [],
    () => {},
    { lang: 'ru', ageYears: 28 },
  );
  const cardParts = socEl.innerHTML.split('data-contact-id="');
  const dmitryHtml = cardParts.find((p) => p.startsWith('10"')) || '';
  assert.ok(dmitryHtml.length > 0, 'Dmitry contact card rendered');
  assert.doesNotMatch(dmitryHtml, /Совместимость 82%/, 'V32-UI-25: suppresses compatibility badge when compatibility_label is empty');
  const dmitryCmdBtns = dmitryHtml.match(/data-soc-cmd="/g) || [];
  assert.equal(dmitryCmdBtns.length, 2, 'V32-UI-25: caps inline contact card actions to 2 buttons');

  const elenaHtml = cardParts.find((p) => p.startsWith('11"')) || '';
  assert.ok(elenaHtml.length > 0, 'Elena contact card rendered');
  const compatMatches = elenaHtml.match(/Совместимость 91%/g) || [];
  assert.equal(compatMatches.length, 1, 'V32-UI-25: compatibility appears at most once (never duplicated on subtitle)');
});
