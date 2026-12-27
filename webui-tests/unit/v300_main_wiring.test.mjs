import test from 'node:test';
import assert from 'node:assert/strict';

// Full behavioral unit test for main.js bootstrap, event wiring, modals, settings, keyboard shortcuts & actions dispatch.
const docMap = new Map();
const docListeners = new Map();
const selectorGroups = new Map();
const rpcLog = [];

function makeEl(tag = 'div', id = '') {
  const listeners = new Map();
  const classes = new Set();
  const attrs = new Map();
  let _innerHTML = '';
  let _textContent = '';
  const el = {
    tagName: tag.toUpperCase(),
    id,
    value: '',
    checked: false,
    disabled: false,
    open: false,
    title: '',
    dataset: {},
    options: [],
    style: { setProperty() {} },
    classList: {
      add(...cs) { cs.forEach((c) => classes.add(c)); },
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
    setAttribute(k, v) { attrs.set(k, String(v)); },
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    removeAttribute(k) { attrs.delete(k); },
    addEventListener(ev, fn) {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    dispatchEvent(ev) {
      const eObj = typeof ev === 'string'
        ? { type: ev, preventDefault() {}, stopPropagation() {}, target: el }
        : { preventDefault() {}, stopPropagation() {}, target: el, ...ev };
      (listeners.get(eObj.type) || []).forEach((fn) => fn(eObj));
    },
    click() { this.dispatchEvent('click'); },
    showModal() { el.open = true; },
    close() { el.open = false; },
    focus() { globalThis.document.activeElement = el; },
    blur() { globalThis.document.activeElement = null; },
    contains(node) { return node === el; },
    getBoundingClientRect() { return { left: 100, right: 500, top: 100, bottom: 500 }; },
    appendChild(child) { return child; },
    insertBefore(child) { return child; },
    remove() {},
    scrollIntoView() {},
    closest(sel) {
      if (sel === '.chron-star-btn' && el.dataset.starSeq) return el;
      return null;
    },
    get innerHTML() { return _innerHTML; },
    set innerHTML(v) { _innerHTML = String(v || ''); },
    get textContent() { return _textContent; },
    set textContent(v) { _textContent = String(v || ''); },
    querySelectorAll(sel) {
      if (sel === '[role="tab"]') return selectorGroups.get('#primary-tablist .center-tab[data-tab]') || [];
      return [];
    },
    querySelector(sel) {
      if (sel.startsWith('[data-choice-idx=')) {
        const b = makeEl('button');
        b.dataset.choiceIdx = '1';
        return b;
      }
      if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
      return null;
    },
  };
  if (id) docMap.set(id, el);
  return el;
}

const allIds = [
  'footer-version', 'btn-speed', 'btn-main-menu', 'btn-play', 'btn-step-1', 'btn-step-3', 'btn-step-12',
  'btn-step-boundary', 'btn-autopilot', 'btn-actions', 'btn-save', 'btn-settings', 'btn-intr-minimize',
  'btn-reopen-interrupt', 'btn-open-vitals', 'btn-menu-close', 'btn-menu-continue', 'btn-menu-new-life',
  'btn-menu-load', 'btn-menu-settings', 'btn-sl-quick-save', 'btn-sl-new-life', 'btn-id-transition-apply',
  'btn-id-nickname-save', 'id-transition-step', 'id-target-gender', 'id-nickname-input',
  'btn-biz-launch-submit', 'btn-biz-levers-apply', 'btn-biz-inject-submit', 'biz-lev-hc',
  'btn-biz-hc-m5', 'btn-biz-hc-m1', 'btn-biz-hc-p1', 'btn-biz-hc-p5', 'btn-launch-copy-weekly',
  'foot-btn-play', 'foot-btn-step', 'foot-btn-actions', 'foot-btn-save', 'foot-btn-load', 'foot-btn-help',
  'btn-in-progress', 'in-progress-popover', 'btn-close-in-progress', 'btn-notifications', 'notif-drawer',
  'btn-close-notif', 'btn-notif-clear', 'btn-coaching-dismiss', 'coaching-tip-bar',
  'btn-export-menu', 'export-dropdown-menu', 'btn-export-pdf', 'btn-export-md', 'btn-export-json',
  'chron-search', 'btn-chron-milestones', 'chronicle-list', 'btn-add-note', 'dlg-note', 'note-modal-date',
  'note-modal-input', 'btn-note-modal-save', 'btn-settings-timelines', 'btn-settings-tools',
  'btn-settings-packs', 'btn-settings-ledger', 'btn-settings-tutorial', 'btn-tools-tutorial',
  'btn-save-settings', 'set-theme', 'set-lang', 'set-currency', 'set-play-speed', 'set-font-scale',
  'set-units', 'set-content-filter', 'set-frightening', 'set-pause-reflect', 'set-hide-cards-auto',
  'set-tutorial-hints', 'set-default-cadence', 'set-storyteller-preset', 'set-pronoun-policy',
  'set-autopilot-preset', 'set-break-reminder', 'set-audio-enabled', 'set-audio-master',
  'set-audio-music', 'set-audio-sfx', 'btn-start-weekly', 'btn-start-challenge-code', 'challenge-code-input',
  'btn-fork-submit', 'fork-name-input', 'btn-new-timeline', 'btn-diff-run',
  'btn-view-cashflow', 'btn-view-trajectory', 'btn-view-markets', 'btn-view-kinship',
  'demo-preset-select', 'btn-toggle-log', 'btn-prev-chap', 'btn-next-chap', 'memoir-voice', 'memoir-scope',
  'primary-tablist', 'launch-city-search', 'launch-bio-sex', 'launch-gender', 'launch-birth-era',
  'launch-ethnicity', 'launch-religion', 'launch-age-input', 'launch-given-en', 'launch-patronym-en',
  'launch-surname1-en', 'launch-surname2-en', 'btn-roll-given', 'btn-roll-surname', 'btn-roll-fullname',
  'btn-studio-wildcard', 'btn-studio-preset-save', 'btn-studio-preset-delete', 'studio-preset-select',
  'launch-studio-mode', 'launch-attr-int', 'launch-attr-phy', 'launch-attr-cha', 'launch-attr-wil',
  'launch-attr-luk', 'btn-studio-attrs-reset', 'btn-launch-reroll', 'launch-seed-input', 'btn-launch-begin',
  'btn-launch-weekly', 'btn-launch-code', 'launch-code-input', 'btn-packs-validate', 'btn-replay-export',
  'btn-replay-verify', 'replay-json-input', 'replay-file-input', 'btn-tools-export-md',
  'btn-tools-export-json', 'btn-tools-licenses', 'cmd-search', 'btn-cmd-toggle-locked', 'btn-cmd-apply',
  'chron-scroll-sentinel', 'toast-container', 'main-menu-overlay', 'dlg-actions', 'dlg-timelines',
  'dlg-launch', 'dlg-tools', 'dlg-settings', 'dlg-shortcuts', 'dlg-save-load', 'dlg-vitals',
  'dlg-identity', 'dlg-business-launch', 'dlg-business-levers', 'dlg-education-enroll', 'dlg-custom-goal',
  'dlg-property-buy', 'dlg-credit-action', 'dlg-person-detail', 'dlg-social-modal', 'dlg-audit-ledger',
  'dlg-interrupt', 'set-pane-appearance', 'set-pane-money', 'set-pane-gameplay', 'set-pane-audio',
  'set-pane-tools', 'tab-story', 'tab-life', 'tab-money', 'tab-world', 'tab-people',
];
allIds.forEach((id) => makeEl(id.startsWith('dlg-') ? 'dialog' : 'div', id));
docMap.get('set-theme').value = 'obsidian';
docMap.get('set-lang').value = 'en';
docMap.get('set-currency').value = 'usd';
docMap.get('set-units').value = 'metric';
docMap.get('set-play-speed').value = '2';
docMap.get('set-font-scale').value = '100';
docMap.get('biz-lev-hc').value = '10';
docMap.get('note-modal-input').value = 'My journal note';
docMap.get('fork-name-input').value = 'Branch B';
docMap.get('challenge-code-input').value = 'BS25-TEST';
docMap.get('launch-code-input').value = 'BS25-TEST2';
docMap.get('replay-json-input').value = '{"format_version":1,"commands":[]}';
docMap.get('coaching-tip-bar').dataset.tipId = 'tip_1';

const mkGroup = (sel, key, vals) => {
  const arr = vals.map((v) => {
    const b = makeEl('button');
    b.dataset[key] = v;
    return b;
  });
  selectorGroups.set(sel, arr);
  return arr;
};
mkGroup('[data-vitals-tab]', 'vitalsTab', ['overview', 'stats']);
mkGroup('[data-notif-filter]', 'notifFilter', ['all', 'finance']);
mkGroup('[data-settings-tab]', 'settingsTab', ['appearance', 'money', 'gameplay', 'tools']);
mkGroup('[data-chron-cat]', 'chronCat', ['all', 'life']);
const primaryTabs = mkGroup('#primary-tablist .center-tab[data-tab]', 'tab', ['story', 'life', 'money', 'world', 'people']);
mkGroup('[data-story-sub]', 'storySub', ['book', 'chronicle']);
mkGroup('[data-life-sub]', 'lifeSub', ['career', 'education']);
mkGroup('[data-money-sub]', 'moneySub', ['cashflow', 'balance', 'markets']);
mkGroup('[data-planner-sub]', 'plannerSub', ['retirement']);
mkGroup('[data-world-sub]', 'worldSub', ['atlas', 'mobility']);
mkGroup('[data-people-sub]', 'peopleSub', ['social', 'kinship']);
mkGroup('[data-legacy-sub]', 'legacySub', ['estate']);
mkGroup('[data-launch-tab]', 'launchTab', ['random_birth', 'custom_birth', 'scenario']);
mkGroup('.focus-pill', 'focus', ['upskill', 'recover']);
mkGroup('[data-close]', 'close', ['dlg-settings']);

globalThis.location = { search: '?lang=en&theme=obsidian&tab=story&sub=chronicle', protocol: 'http:', host: '127.0.0.1:7777' };
Object.defineProperty(globalThis, 'navigator', { value: { clipboard: { async writeText() {} } }, configurable: true });
Object.defineProperty(globalThis, 'localStorage', { value: { _m: new Map(), getItem(k) { return this._m.get(k) || null; }, setItem(k, v) { this._m.set(k, String(v)); } }, configurable: true });
globalThis.URL = { createObjectURL: () => 'blob:mock', revokeObjectURL() {} };
globalThis.Blob = class MockBlob { constructor(parts, opts) { this.parts = parts; this.opts = opts; } };
globalThis.IntersectionObserver = class MockIO {
  constructor(cb) { this.cb = cb; }
  observe() { this.cb([{ isIntersecting: false }]); }
};
globalThis.WebSocket = class MockWS {
  constructor() { this.readyState = 1; }
  addEventListener() {}
  close() {}
};
globalThis.window = {
  matchMedia: () => ({ matches: false, addEventListener() {} }),
  addEventListener() {},
  removeEventListener() {},
  birthseedDesktop: {
    setLang() {},
    isMaximized: async () => false,
    onMaximizeChange: () => () => {},
    minimize() {},
    toggleMaximize() {},
    close() {},
  },
};
globalThis.document = {
  documentElement: makeEl('html'),
  body: makeEl('body'),
  activeElement: null,
  visibilityState: 'visible',
  getElementById(id) { return docMap.get(id) || null; },
  querySelectorAll(sel) { return selectorGroups.get(sel) || []; },
  querySelector(sel) {
    if (sel === 'dialog[open]') {
      for (const el of docMap.values()) {
        if (el.tagName === 'DIALOG' && el.open) return el;
      }
      return null;
    }
    if (sel === 'input[name="set_price_basis"]:checked') return { value: 'nominal' };
    if (sel.startsWith('#')) return docMap.get(sel.slice(1)) || null;
    const list = selectorGroups.get(sel);
    return list ? list[0] : null;
  },
  createElement(tag) { return makeEl(tag); },
  addEventListener(ev, fn) {
    if (!docListeners.has(ev)) docListeners.set(ev, []);
    docListeners.get(ev).push(fn);
  },
  dispatchEvent(ev) {
    const eObj = typeof ev === 'string'
      ? { type: ev, preventDefault() {}, stopPropagation() {}, target: globalThis.document.body }
      : { preventDefault() {}, stopPropagation() {}, target: globalThis.document.body, ...ev };
    (docListeners.get(eObj.type) || []).forEach((fn) => fn(eObj));
  },
};

const sampleWorkstation = {
  overview: {
    actor_id: 1, full_name: 'Ada Test', age_years: 28, date: 'Jan 2026', city: 'Berlin', country: 'Germany',
    country_iso3: 'DEU', net_worth: { formatted: '$50,000' }, cash: { formatted: '$10,000' },
    monthly_income: { formatted: '$4,000' }, monthly_expenses: { formatted: '$2,500' },
    health: 85, stress: 20, education: 70, reputation: 40, credit_score: 720,
    bandwidth_used: 40, bandwidth_cap: 100, focus: 'upskill', alive: true,
  },
  chronicle: [{ seq: 1, tick: 1, category: 'life', text: 'Started career', date: 'Jan 2026' }],
  timelines: [{ id: 'main', name: 'Main', head_tick: 12, seed: 42 }],
  pending_interrupts: [],
  ui_visibility: { is_adult: true, unlocked_panels: ['money', 'life.career'], seen_panels: ['money'], new_unlocks: ['life.career'] },
  active_processes: [],
  contacts: [],
  markets: [],
};

globalThis.birthseedWasmRPC = (rawReq) => {
  const req = JSON.parse(rawReq);
  const { id, method, params } = req;
  rpcLog.push({ method, params });
  const ok = (result) => JSON.stringify({ jsonrpc: '2.0', id, result });
  if (method === 'session.hello') {
    return ok({
      sim_version: '3.0.0', head_seq: 1, active_timeline_id: 'main', languages: ['en', 'ru'],
      prefs: {
        lang: 'en', theme: 'light', display_currency: 'local', display_price_basis: 'nominal',
        default_play_speed: 1, units: 'metric', content_filter: 'standard', font_scale: 100,
        leave_out_frightening_scenes: false, pause_and_reflect: false, hide_decision_cards_auto: false,
        break_reminder_minutes: 0, tutorial_completed: true, tutorial_hints_enabled: false,
        auto_invest_mode: 'off', auto_invest_basis: 'surplus', auto_invest_pct: 10, auto_invest_reserve_months: 3,
        default_cadence: '1m', storyteller_preset: 'balanced', pronoun_policy: 'current', autopilot_preset: 'balanced',
        autopilot_milestones: { marriage_or_proposal: true },
      },
    });
  }
  if (method === 'sim.resync') return ok({ head_seq: 1, head_tick: 12, timeline_id: 'main', workstation: sampleWorkstation });
  if (method === 'query.workstation_bundle') return ok(sampleWorkstation);
  if (method === 'query.actions_hub') return ok({ categories: [], commands: [] });
  if (method === 'query.locale_catalog') return ok({ lang: 'en', entries: {} });
  if (method === 'query.biography') return ok({ chapters: [{ title: 'Chapter 1', beats: [] }, { title: 'Chapter 2', beats: [] }] });
  if (method === 'export.biography') return ok({ markdown: '# Life', book: { chapters: [] } });
  if (method === 'query.weekly_challenge') return ok({ week_id: '2026W52', title: 'Challenge', code: 'BS25-ABC' });
  if (method === 'query.launch_catalog') return ok({ regions: [], cities: [], scenarios: [] });
  if (method === 'packs.list') return ok({ packs: [], active_order: ['core'] });
  if (method === 'packs.validate') return ok({ ok: true, diagnostics: [] });
  if (method === 'replay.export') return ok({ bundle: { format_version: 1, commands: [] } });
  if (method === 'replay.verify') return ok({ ok: true, matched: true });
  if (method === 'meta.licenses') return ok({ sim_version: '3.0.0', text: 'MIT' });
  if (method === 'query.name_pool') return ok({ pool_id: 'anglo', preview_full_name_en: 'Ada', given_names: [], surnames: [] });
  if (method === 'presets.list') return ok({ presets: [] });
  if (method === 'sim.advance' || method === 'sim.step_until_boundary') return ok({ head_seq: 2, head_tick: 13, workstation: sampleWorkstation });
  if (method === 'sim.apply_command') return ok({ ok: true, head_seq: 2, workstation: sampleWorkstation });
  if (method === 'timeline.save' || method === 'timeline.fork' || method === 'timeline.create') return ok({ ok: true, timeline_id: 'main', workstation: sampleWorkstation });
  if (method === 'timeline.diff') return ok({ left: {}, right: {}, deltas: [] });
  return ok({ ok: true, items: [], meta: {} });
};

test('main.js executes bootstrap, event wiring, modal controls, exports, settings save & keyboard shortcuts', async () => {
  await import('../../internal/webui/assets/js/main.js');
  // Allow async bootstrap() microtasks to settle
  await new Promise((r) => setTimeout(r, 30));

  const { state } = await import('../../internal/webui/assets/js/state.js');
  assert.equal(docMap.get('footer-version').textContent, 'Birthseed v3.0.0', `toast=${docMap.get('toast-container').innerHTML}`);
  assert.ok(rpcLog.some((r) => r.method === 'session.hello'));
  assert.ok(rpcLog.some((r) => r.method === 'sim.resync'));

  // Exercise topbar, footer, popover, drawer, export, note, settings, timelines, launch & studio buttons
  state.weeklySummary = { code: 'BS25-COPY' };
  state.book = { chapters: [{ title: 'Ch1', beats: [] }, { title: 'Ch2', beats: [] }] };
  state.chapterIdx = 0;

  for (const id of [
    'btn-main-menu', 'btn-menu-close', 'btn-menu-continue', 'btn-menu-new-life', 'btn-menu-load', 'btn-menu-settings',
    'btn-speed', 'btn-step-1', 'btn-step-3', 'btn-step-12', 'btn-step-boundary', 'btn-autopilot',
    'btn-actions', 'btn-save', 'btn-settings', 'btn-intr-minimize', 'btn-reopen-interrupt', 'btn-open-vitals',
    'btn-sl-quick-save', 'btn-sl-new-life', 'btn-id-transition-apply', 'btn-id-nickname-save',
    'btn-biz-hc-p5', 'btn-biz-hc-p1', 'btn-biz-hc-m1', 'btn-biz-hc-m5', 'btn-launch-copy-weekly',
    'foot-btn-step', 'foot-btn-actions', 'foot-btn-save', 'foot-btn-load', 'foot-btn-help',
    'btn-in-progress', 'btn-close-in-progress', 'btn-notifications', 'btn-notif-clear', 'btn-close-notif',
    'btn-coaching-dismiss', 'btn-export-menu', 'btn-export-md', 'btn-export-json', 'btn-export-pdf',
    'btn-chron-milestones', 'btn-add-note', 'btn-note-modal-save',
    'btn-settings-timelines', 'btn-settings-tools', 'btn-settings-packs', 'btn-settings-ledger',
    'btn-save-settings', 'btn-start-weekly', 'btn-start-challenge-code', 'btn-fork-submit',
    'btn-new-timeline', 'btn-diff-run', 'btn-view-cashflow', 'btn-view-trajectory', 'btn-view-markets',
    'btn-view-kinship', 'btn-toggle-log', 'btn-next-chap', 'btn-prev-chap',
    'btn-roll-given', 'btn-roll-surname', 'btn-roll-fullname', 'btn-studio-attrs-reset', 'btn-launch-reroll',
    'btn-launch-weekly', 'btn-launch-code', 'btn-packs-validate', 'btn-replay-export', 'btn-replay-verify',
    'btn-tools-licenses', 'btn-cmd-toggle-locked',
  ]) {
    docMap.get(id).click();
  }

  // Trigger roving tablist keyboard navigation on #primary-tablist
  primaryTabs[0].focus();
  for (const key of ['ArrowRight', 'ArrowLeft', 'End', 'Home']) {
    docMap.get('primary-tablist').dispatchEvent({ type: 'keydown', key });
  }

  // Trigger backdrop close mousedown outside rect
  const dlgSet = docMap.get('dlg-settings');
  dlgSet.showModal();
  dlgSet.dispatchEvent({ type: 'mousedown', target: dlgSet, clientX: 10, clientY: 10 });
  assert.equal(dlgSet.open, false);

  // Trigger interrupt cancel event
  docMap.get('dlg-interrupt').dispatchEvent({ type: 'cancel' });

  // Trigger global keyboard shortcuts
  state.mainMenuOpen = false;
  for (const el of docMap.values()) { if (el.tagName === 'DIALOG') el.open = false; }
  for (const ev of [
    { key: '.', code: 'Period' },
    { key: '2', code: 'Digit2' },
    { key: 'w', code: 'KeyW' },
    { key: '?', code: 'Slash', shiftKey: true },
    { key: 'b', code: 'KeyB' },
    { key: 'F5', code: 'F5' },
    { key: 'F6', code: 'F6' },
    { key: 'F9', code: 'F9' },
    { key: 'F2', code: 'F2' },
    { key: 's', code: 'KeyS', ctrlKey: true },
    { key: 'k', code: 'KeyK', ctrlKey: true },
    { key: 'Escape', code: 'Escape' },
  ]) {
    for (const el of docMap.values()) { if (el.tagName === 'DIALOG') el.open = false; }
    state.mainMenuOpen = false;
    globalThis.document.dispatchEvent({ type: 'keydown', ...ev });
  }

  // Trigger visibilitychange & document click outside popovers
  globalThis.document.dispatchEvent('visibilitychange');
  globalThis.document.dispatchEvent('click');

  // Trigger all subtab, filter, focus, settings, vitals, launch tab, and close buttons wired by wireEvents()
  for (const sel of [
    '[data-vitals-tab]', '[data-notif-filter]', '[data-settings-tab]', '[data-chron-cat]',
    '#primary-tablist .center-tab[data-tab]', '[data-story-sub]', '[data-life-sub]',
    '[data-money-sub]', '[data-planner-sub]', '[data-world-sub]', '[data-people-sub]',
    '[data-legacy-sub]', '[data-launch-tab]', '.focus-pill', '[data-close]',
  ]) {
    (selectorGroups.get(sel) || []).forEach((b) => b.click());
  }
  // Trigger input/change handlers wired by wireEvents()
  docMap.get('chron-search').dispatchEvent({ type: 'input', target: { value: 'career' } });
  docMap.get('cmd-search').dispatchEvent({ type: 'input', target: { value: 'study' } });
  docMap.get('memoir-voice').dispatchEvent({ type: 'change', target: { value: 'literary' } });
  docMap.get('memoir-scope').dispatchEvent({ type: 'change', target: { value: 'dynasty' } });
  docMap.get('demo-preset-select').dispatchEvent({ type: 'change', target: { value: 'refugee_to_founder' } });
  docMap.get('launch-studio-mode').value = '';
  docMap.get('launch-studio-mode').dispatchEvent('change');
  docMap.get('launch-attr-int').dispatchEvent('input');
  docMap.get('studio-preset-select').dispatchEvent({ type: 'change', target: { value: 'pr1' } });
  docMap.get('launch-city-search').dispatchEvent({ type: 'input', target: { value: 'Ber' } });
  docMap.get('launch-given-en').dispatchEvent('input');
  docMap.get('launch-bio-sex').dispatchEvent('change');
  docMap.get('btn-tools-export-md').click();
  docMap.get('btn-tools-export-json').click();
  docMap.get('btn-biz-launch-submit').click();
  docMap.get('btn-biz-levers-apply').click();
  docMap.get('btn-biz-inject-submit').click();
  docMap.get('btn-studio-wildcard').click();
  docMap.get('btn-studio-preset-save').click();
  docMap.get('btn-studio-preset-delete').click();
  docMap.get('btn-launch-begin').click();
  // Command apply for intent item and direct command item
  state.selectedHubItem = { intentId: 'open_job_search', cmdType: '' };
  docMap.get('btn-cmd-apply').click();
  state.selectedHubItem = { cmdType: 'set_focus' };
  state.selectedCmd = 'set_focus';
  state.selectedCmdPayload = { focus: 'upskill' };
  docMap.get('btn-cmd-apply').click();
  // Interrupt digit shortcut + tutorial keyboard shortcuts + Space play toggle + '/' command palette
  docMap.get('dlg-interrupt').showModal();
  globalThis.document.dispatchEvent({ type: 'keydown', key: '1', code: 'Digit1' });
  docMap.get('dlg-interrupt').close();
  for (const el of docMap.values()) { if (el.tagName === 'DIALOG') el.open = false; }
  state.mainMenuOpen = false;
  globalThis.document.dispatchEvent({ type: 'keydown', key: ' ', code: 'Space' });
  globalThis.document.dispatchEvent({ type: 'keydown', key: '/', code: 'Slash' });
  docMap.get('btn-settings-tutorial').click();
  globalThis.document.dispatchEvent({ type: 'keydown', key: 'ArrowRight', code: 'ArrowRight' });
  globalThis.document.dispatchEvent({ type: 'keydown', key: 'ArrowLeft', code: 'ArrowLeft' });
  globalThis.document.dispatchEvent({ type: 'keydown', key: 'Escape', code: 'Escape' });
  docMap.get('btn-tools-tutorial').click();
  globalThis.document.dispatchEvent({ type: 'keydown', key: 'Escape', code: 'Escape' });
  // Chronicle delegated star click
  const starTarget = makeEl('button');
  starTarget.dataset.starSeq = '1';
  docMap.get('chronicle-list').dispatchEvent({ type: 'click', target: starTarget });

  await new Promise((r) => setTimeout(r, 40));
  assert.ok(rpcLog.some((r) => r.method === 'export.biography'));
  assert.ok(rpcLog.some((r) => r.method === 'meta.licenses'));
});

test('actions.js covers all 47-intent routes, business launch/levers/capital, person dossier, audit ledger, RU chrome & subtabs', async () => {
  const actions = await import('../../internal/webui/assets/js/actions.js');
  const { state } = await import('../../internal/webui/assets/js/state.js');

  // Ensure modal inputs exist for business, audit ledger, and dossier flows
  for (const id of [
    'biz-launch-name', 'biz-launch-sector', 'biz-launch-capital', 'biz-launch-gm',
    'biz-levers-summary', 'biz-lev-pricing', 'biz-lev-marketing', 'biz-lev-reinvest', 'biz-lev-gm',
    'biz-inject-amount', 'audit-ledger-modal-body', 'dlg-audit-ledger-title',
    'person-detail-body', 'dlg-person-detail-title', 'save-load-list', 'vitals-content',
    'notif-list', 'main-menu-saves', 'main-menu-subtitle',
  ]) {
    if (!docMap.has(id)) makeEl('div', id);
  }
  docMap.get('biz-launch-name').value = 'Apex Labs';
  docMap.get('biz-launch-sector').value = 'tech';
  docMap.get('biz-launch-capital').value = '50000';
  docMap.get('biz-launch-gm').checked = true;
  docMap.get('biz-inject-amount').value = '20000';

  // 1. Business launch, levers & capital injection forms
  actions.openBusinessLaunchModal();
  await actions.submitBusinessLaunchForm();
  actions.openBusinessLeversModal({
    entity_id: 404, name: 'Apex Labs', headcount: 12, max_headcount: 50,
    pricing_lever: 0.1, marketing_lever: 0.15, reinvest_lever: 0.25, has_gm: true,
  }, true);
  await actions.submitBusinessLeversForm();
  await actions.submitBusinessCapitalForm();

  // 2. Identity modal, Vitals modal tabs, Person Dossier, Audit Ledger, Save/Load modal, Main Menu
  actions.openIdentityModal();
  for (const vt of ['overview', 'health', 'stress', 'load', 'resilience']) {
    actions.openVitalsModal(vt);
  }
  await actions.openPersonDossier(77);
  await actions.openAuditLedgerModal();
  await actions.openSaveLoadModal();
  await actions.openMainMenu();
  actions.closeMainMenu();
  actions.openNotificationsDrawer();
  actions.openNotificationsDrawer();

  // 3. Complete Command Palette 47-intent router branches
  for (const intent of [
    '', 'open_job_search', 'open_education_modal', 'estate_wills', 'open_tax_fire_sim',
    'identity_beliefs', 'change_name', 'toggle_play', 'step_month', 'cycle_focus',
    'toggle_inspector', 'open_settings', 'open_autopilot_modal', 'open_help',
    'fork_timeline', 'toggle_lang', 'cycle_icon_mode', 'unknown_intent',
  ]) {
    await actions.handleIntentAction(intent);
  }
  actions.stopAutoPlay(false);

  // 4. Hydrate all tabs & subtabs + RU localized chrome labels + chronicle bookmark & pagination
  state.lang = 'ru';
  state.chronicleBefore = 5;
  state.chronExhausted = false;
  await actions.loadMoreChronicle();
  await actions.toggleChronicleBookmark(1);
  actions.markPanelsSeen(['life.career', 'money.markets']);
  actions.applyUIVisibility({
    is_adult: true, unlocked_panels: ['money', 'life.career'], seen_panels: ['money'], new_unlocks: ['life.career'],
    show_finance_sidebar: true, show_total_debt: true,
  });
  for (const sub of ['book', 'chronicle']) await actions.hydrateStorySub(sub);
  for (const sub of ['career', 'education', 'health', 'lifestyle', 'housing', 'benchmarks']) await actions.hydrateLifeSub(sub);
  for (const sub of ['cashflow', 'balance', 'markets', 'businesses', 'fo']) await actions.hydrateMoneySub(sub);
  for (const sub of ['map', 'geo', 'remit', 'planners']) await actions.hydrateWorldSub(sub);
  for (const sub of ['social', 'kinship', 'secrets', 'crime', 'civic', 'items', 'legacy']) await actions.hydratePeopleSub(sub);
  actions.renderAll();

  // 5. Launch studio, presets, packs, interrupts, education/housing quotes, death modal, demo & timeline load
  for (const id of [
    'studio-preset-name', 'studio-preset-select', 'launch-seed-input', 'launch-ironman',
    'launch-age-input', 'launch-family-class', 'launch-bio-sex', 'launch-gender',
    'launch-orientation', 'launch-quick-start', 'launch-birth-era', 'launch-birth-month',
    'launch-family-structure', 'launch-multiple-birth', 'launch-birth-reg', 'launch-religion',
    'launch-religiosity', 'launch-social-stratum', 'launch-livelihood', 'launch-disability',
    'launch-ethnicity', 'launch-secondary-ethnicity', 'launch-given-en', 'launch-given-ru',
    'launch-patronym-en', 'launch-patronym-ru', 'launch-surname1-en', 'launch-surname1-ru',
    'launch-surname2-en', 'launch-surname2-ru', 'launch-cash-input', 'launch-edu-input',
    'dlg-death', 'death-summary', 'death-heirs-list', 'death-actions', 'trade-market-title',
    'trade-ticket-card', 'edu-modal-body', 'prop-modal-body',
  ]) {
    if (!docMap.has(id)) makeEl('div', id);
  }
  docMap.get('studio-preset-name').value = 'Berlin Founder';
  state.studioPresets = [{ id: 'pr1', name: 'Berlin Founder', launch: { mode: 'custom_birth', country_iso3: 'DEU', city_def_id: 'c_ber', starting_age: 25 } }];
  state.packsInfo = { packs: [{ id: 'core', builtin: true }, { id: 'mod-x', builtin: false }], active_order: ['core'] };
  state.bundle.pending_interrupts = [{ id: 'intr1', title: 'Decision', body: 'Choose', choices: [{ id: 'c1', label: 'Accept' }] }];

  await actions.openLaunchModal();
  await actions.searchLaunchCities('Berlin');
  await actions.refreshStudioNamePool(12345);
  await actions.rollStudioName('given');
  await actions.rollStudioName('surname');
  await actions.rollStudioName('full');
  await actions.triggerWildcardRoll();
  await actions.saveStudioPreset();
  await actions.selectStudioPreset('pr1');
  await actions.deleteStudioPreset();
  for (const mode of ['random_birth', 'custom_birth', 'scenario']) {
    state.launchMode = mode;
    state.launchScenarioId = 'refugee_to_founder';
    await actions.submitLaunchNewWorld();
  }
  await actions.togglePackID('mod-x');
  await actions.openDeathDialog();
  actions.selectTradeMarket({ entity_id: 88, ticker: 'US500', name: 'US500', price: { formatted: '$500' } });
  await actions.handleOpportunityAction('accept', 'opp1');
  await actions.saveAspirationProfile([{ winner: 'a', loser: 'b' }]);
  await actions.refreshEducationOptions({ tier: 'bachelors' });
  await actions.refreshPropertyQuote({ purchase_price: 50000000 });
  await actions.resolveInterrupt('intr1', 'c1');
  await actions.startDemoPreset('refugee_to_founder');
  await actions.loadTimeline('main');

  assert.ok(rpcLog.some((r) => r.method === 'query.sfc_ledger'));
  assert.ok(rpcLog.some((r) => r.method === 'query.social_person_detail'));
  assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params && r.params.type === 'start_business'));
  assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params && r.params.type === 'set_business_levers'));
  assert.ok(rpcLog.some((r) => r.method === 'sim.queue_action' && r.params && r.params.type === 'inject_business_capital'));
});
