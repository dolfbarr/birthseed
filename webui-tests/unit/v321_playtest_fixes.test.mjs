/* v3.2.1 Playtest Frontend Fixes & Zero-Instantaneous-Gameplay-Actions Unit Suite */

import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');
const assetsDir = path.join(repoRoot, 'internal/webui/assets');

function createFakeDOM() {
  const byId = new Map();
  const makeNode = (tag = 'div', id = '') => {
    const listeners = new Map();
    const attrs = new Map();
    const classes = new Set();
    let _html = '';
    let _text = '';
    const node = {
      tagName: tag.toUpperCase(),
      id,
      value: '',
      checked: false,
      disabled: false,
      open: false,
      title: '',
      isConnected: true,
      dataset: {},
      style: { setProperty() {} },
      children: [],
      parentNode: null,
      get firstElementChild() { return node.children[0] || null; },
      get className() { return Array.from(classes).join(' '); },
      set className(v) {
        classes.clear();
        String(v || '').split(/\s+/).filter(Boolean).forEach((c) => classes.add(c));
      },
      classList: {
        add: (...cs) => cs.forEach((c) => classes.add(c)),
        remove: (...cs) => cs.forEach((c) => classes.delete(c)),
        toggle: (c, f) => {
          const on = f === undefined ? !classes.has(c) : Boolean(f);
          if (on) classes.add(c); else classes.delete(c);
          return on;
        },
        contains: (c) => classes.has(c),
      },
      setAttribute: (k, v) => attrs.set(k, String(v)),
      getAttribute: (k) => (attrs.has(k) ? attrs.get(k) : null),
      removeAttribute: (k) => attrs.delete(k),
      appendChild: (c) => {
        if (c) c.parentNode = node;
        node.children.push(c);
        if (c && c.id) byId.set(c.id, c);
        return c;
      },
      remove: () => {
        if (node.parentNode) {
          const idx = node.parentNode.children.indexOf(node);
          if (idx >= 0) node.parentNode.children.splice(idx, 1);
        }
        node.isConnected = false;
      },
      showModal: () => { node.open = true; },
      close: () => { node.open = false; },
      focus: () => {},
      addEventListener: (ev, fn) => {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      dispatchEvent: (ev) => {
        const list = listeners.get(ev.type || ev) || [];
        list.forEach((fn) => fn(ev));
      },
      querySelector: (sel) => {
        if (sel === 'span') return node.children.find((c) => c.tagName === 'SPAN') || null;
        if (sel === '.modal-toast-host') return node.children.find((c) => c.classList.contains('modal-toast-host')) || null;
        if (sel === '.modal-inline-error') return node.children.find((c) => c.classList.contains('modal-inline-error')) || null;
        return null;
      },
      querySelectorAll: (sel) => {
        if (sel === '.toast-err') return node.children.filter((c) => c.classList.contains('toast-err'));
        return [];
      },
      get innerHTML() { return _html; },
      set innerHTML(v) {
        _html = String(v || '');
        if (!_html) node.children.length = 0;
      },
      get textContent() { return _text; },
      set textContent(v) { _text = String(v || ''); },
    };
    if (id) byId.set(id, node);
    return node;
  };
  const body = makeNode('body');
  const documentElement = makeNode('html');
  const doc = {
    body,
    documentElement,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => makeNode(tag),
    querySelector: () => null,
    querySelectorAll: () => [],
    _makeNode: makeNode,
  };
  globalThis.document = doc;
  globalThis.window = { innerWidth: 1280, innerHeight: 800, addEventListener() {} };
  globalThis.HTMLDialogElement = function HTMLDialogElement() {};
  return doc;
}

test('v3.2.1 #1: Opportunities integrated into #notif-drawer + badge + single toast + non-overlapping #minimized-decision-banner', async () => {
  const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  const css = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');

  assert.ok(!html.includes('id="opps-card"'), '#opps-card must be removed from index.html');
  assert.match(html, /data-notif-filter="opportunity"/, '#notif-filter-row must include Opportunities filter pill');

  const bannerBlock = css.match(/\.minimized-decision-banner\s*\{[^}]*\}/)?.[0] || '';
  assert.ok(bannerBlock.length > 0, '.minimized-decision-banner CSS must exist');
  assert.doesNotMatch(bannerBlock, /position:\s*absolute/, '#minimized-decision-banner must NOT use position: absolute');
  assert.match(bannerBlock, /flex-shrink:\s*0/, '#minimized-decision-banner must sit in normal flex flow');

  const doc = createFakeDOM();
  doc._makeNode('div', 'toast-bar');
  const badgeEl = doc._makeNode('span', 'notif-unread-badge');
  badgeEl.classList.add('hidden');
  doc._makeNode('div', 'notif-drawer');
  const listEl = doc._makeNode('div', 'notif-list');
  doc._makeNode('div', 'notif-filter-row');
  doc._makeNode('button', 'btn-notif-clear');

  const { state, updateNotificationBadge } = await import('../../internal/webui/assets/js/state.js');
  const { renderOpportunities, renderNotificationsDrawer } = await import('../../internal/webui/assets/js/render_panels.js');

  state.lang = 'ru';
  state.notifications = [];
  state.unreadNotifications = 0;
  state.seenOppIds = new Set();
  state.minimizedInterruptId = 'intr-1';
  state.bundle = {
    overview: { tick: 10, date: '2040-05' },
    opportunities: [
      { id: 'opp-seed-1', kind: 'venture', title: { text: 'Инвестиция в стартап' }, summary: { text: 'Ранняя доля' }, expires_in: 3, pinned: false },
    ],
    interrupts: [
      { id: 'intr-1', title: { text: 'Срочный выбор' }, body: { text: 'Решите сейчас' }, choices: [{ id: 'c1', label: { text: 'Да' } }] },
    ],
  };

  renderOpportunities(state.bundle.opportunities, {}, () => {});
  // Second render with same ID must NOT emit a duplicate toast
  renderOpportunities(state.bundle.opportunities, {}, () => {});

  const toastBar = doc.getElementById('toast-bar');
  assert.equal(toastBar.children.length, 1, 'Brand-new opportunity must emit exactly ONE toast');
  assert.match(toastBar.children[0].children[0].textContent, /Возможность: Инвестиция в стартап/);

  // Bell badge includes active opportunities (1) + minimized decision (1) = 2
  updateNotificationBadge();
  assert.equal(badgeEl.textContent, '2', '#notif-unread-badge must count active opportunities + minimized decision');
  assert.equal(badgeEl.classList.contains('hidden'), false);

  // Drawer renders both minimized pending decision and opportunity under 'all'
  renderNotificationsDrawer([], 'all');
  assert.match(listEl.innerHTML, /Требуется решение/);
  assert.match(listEl.innerHTML, /Вернуться к решению/);
  assert.match(listEl.innerHTML, /Инвестиция в стартап/);
  assert.match(listEl.innerHTML, /Принять/);
  assert.match(listEl.innerHTML, /Закрепить/);
  assert.match(listEl.innerHTML, /Пропустить/);

  // Under 'opportunity' filter, only opportunities render
  renderNotificationsDrawer([{ id: 'n1', severity: 'milestone', message: 'Веха' }], 'opportunity');
  assert.match(listEl.innerHTML, /Инвестиция в стартап/);
  assert.doesNotMatch(listEl.innerHTML, /Веха/);
});

test('v3.2.1 #2: Family Tree SVG sorts paternal left & maternal right, guards invalid couples, targets exact biological child & never clips age', async () => {
  createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { buildFamilyTreeHTML } = await import('../../internal/webui/assets/js/render_viz.js');
  state.lang = 'ru';

  const html = buildFamilyTreeHTML({
    meta: {
      edges: [
        { from_id: 'gp_pat_m', to_id: 'gp_pat_f', kind: 'spouse' },
        { from_id: 'gp_mat_m', to_id: 'gp_mat_f', kind: 'spouse' },
        { from_id: 'father', to_id: 'mother', kind: 'spouse' },
      ],
    },
    items: [
      // Deliberately provide maternal grandparents FIRST to prove branchWeightOf sorts paternal LEFT and maternal RIGHT
      { entity_id: 'gp_mat_f', name: 'Елена Соколова', relation: 'grandmother', relation_text: 'Бабушка (по матери)', age_years: 77, alive: true, tier: 0 },
      { entity_id: 'gp_mat_m', name: 'Виктор Соколов', relation: 'grandfather', relation_text: 'Дедушка (по матери)', age_years: 79, alive: true, tier: 0 },
      { entity_id: 'gp_pat_m', name: 'Иван Петров', relation: 'grandfather', relation_text: 'Дедушка (по отцу)', age_years: 70, alive: true, tier: 0 },
      { entity_id: 'gp_pat_f', name: 'Ольга Петрова', relation: 'grandmother', relation_text: 'Бабушка (по отцу)', age_years: 68, alive: true, tier: 0 },
      { entity_id: 'father', name: 'Сергей Петров', relation: 'father', relation_text: 'Отец', age_years: 45, alive: true, tier: 1, parent_ids: ['gp_pat_m', 'gp_pat_f'] },
      { entity_id: 'mother', name: 'Анна Петрова', relation: 'mother', relation_text: 'Мать', age_years: 43, alive: true, tier: 1, parent_ids: ['gp_mat_m', 'gp_mat_f'] },
      { entity_id: 'self', name: 'Алексей Петров', relation: 'self', relation_text: 'Вы', age_years: 19, alive: true, is_active: true, tier: 2, parent_ids: ['father', 'mother'] },
    ],
  });

  // 1) nodeW widened to 196 and age digits never truncated
  assert.match(html, /width="196"/, 'Family tree nodeW must be widened to 196');
  assert.match(html, /Бабушка \(по матери\) · 77 лет/, 'Grandmother age 77 лет must not clip');
  assert.match(html, /Дедушка \(по отцу\) · 70 лет/, 'Grandfather age 70 лет must not clip');
  assert.match(html, /Вы · 19 лет/, 'Self age 19 лет must not clip');

  // 2) Paternal grandfather X < Maternal grandmother X (paternal left, maternal right)
  const xOf = (id) => {
    const m = html.match(new RegExp(`data-person-id="${id}"[^>]*>[\\s\\S]*?<rect[^>]*\\bx="([0-9.]+)"`));
    return m ? Number(m[1]) : NaN;
  };
  assert.ok(xOf('gp_pat_m') < xOf('gp_mat_f'), `Expected paternal GP (${xOf('gp_pat_m')}) left of maternal GP (${xOf('gp_mat_f')})`);
  assert.ok(xOf('father') < xOf('mother'), `Expected father (${xOf('father')}) left of mother (${xOf('mother')})`);

  // 3) Both paternal and maternal grandparent units drop separate branch paths onto Father and Mother independently
  const fatherCx = (xOf('father') + 98).toFixed(1);
  const motherCx = (xOf('mother') + 98).toFixed(1);
  assert.ok(html.includes(`M ${fatherCx}`), `Expected parent branch line dropping onto Father cx=${fatherCx}`);
  assert.ok(html.includes(`M ${motherCx}`), `Expected parent branch line dropping onto Mother cx=${motherCx}`);

  // 4) Conflicting lineage / same-sex grandparents without spouse edge must NOT be paired into a marriage couple
  const conflictHtml = buildFamilyTreeHTML({
    meta: { edges: [] },
    items: [
      { entity_id: 'g1', name: 'Бабушка 1', relation: 'grandmother', relation_text: 'Бабушка (по отцу)', age_years: 74, alive: true, tier: 0 },
      { entity_id: 'g2', name: 'Бабушка 2', relation: 'grandmother', relation_text: 'Бабушка (по матери)', age_years: 76, alive: true, tier: 0 },
      { entity_id: 'child', name: 'Тест', relation: 'self', relation_text: 'Вы', age_years: 20, alive: true, is_active: true, tier: 1, parent_ids: ['g1', 'g2'] },
    ],
  });
  assert.doesNotMatch(conflictHtml, /class="ftree-marriage-line"/, 'Conflicting-lineage/same-sex grandparents without spouse edge must not get a marriage bar');
});

test('v3.2.1 #3: Side Hustle modal uses canonical IDs & silentToast prevents duplicate error toasts', async () => {
  const doc = createFakeDOM();
  const toastBar = doc._makeNode('div', 'toast-bar');
  const dlg = doc._makeNode('dialog', 'dlg-career-modal');
  doc._makeNode('strong', 'dlg-career-modal-title');
  const body = doc._makeNode('div', 'career-modal-body');

  const { state, showToast } = await import('../../internal/webui/assets/js/state.js');
  const { openCareerToolsModal } = await import('../../internal/webui/assets/js/render_center.js');
  const { submitModalCommand } = await import('../../internal/webui/assets/js/ui_kit.js');

  state.lang = 'ru';
  // Fallback canonical catalog
  openCareerToolsModal('hustle', { activeHustle: '', age: 22 }, () => {});
  for (const fake of ['freelance_dev', '"tutoring"', '"rideshare"', 'handmade_crafts']) {
    assert.ok(!body.innerHTML.includes(fake), `Fake hustle ID ${fake} must be removed`);
  }
  for (const canonical of ['teen_part_time', 'academic_tutoring', 'freelance_consulting', 'gig_delivery', 'rideshare_driver', 'digital_microshop', 'skilled_handyman', 'indie_app_sideproject']) {
    assert.ok(body.innerHTML.includes(`data-pick-hustle="${canonical}"`), `Canonical hustle ID ${canonical} must be present`);
  }

  // Backend careerMeta.side_hustles preferred when provided
  openCareerToolsModal('hustle', {
    activeHustle: '',
    age: 22,
    sideHustles: [
      { id: 'gig_delivery', label: 'Доставка PRO', eligible: true, bw_cost: 14 },
      { id: 'rideshare_driver', label: 'Такси', eligible: false, error_text: 'Нужны водительские права', bw_cost: 15 },
    ],
  }, () => {});
  assert.match(body.innerHTML, /Доставка PRO/);
  assert.match(body.innerHTML, /Нужны водительские права/);

  // submitModalCommand passes { silentToast: true } when modal error banner exists
  const errEl = doc._makeNode('div', 'career-modal-error');
  let receivedOpts = null;
  state.lastCommandError = 'Недостаточно нагрузки';
  await submitModalCommand(dlg, (_cmd, _payload, opts) => {
    receivedOpts = opts;
    return false;
  }, 'toggle_side_hustle', { hustle_id: 'gig_delivery' }, { errorEl: errEl });
  assert.equal(receivedOpts && receivedOpts.silentToast, true, 'submitModalCommand must pass silentToast: true when errorEl exists');
  assert.equal(errEl.textContent, 'Недостаточно нагрузки');

  // showToast deduplicates identical active error toasts
  showToast('Ошибка валидации', true);
  showToast('Ошибка валидации', true);
  assert.equal(toastBar.children.length, 1, 'Identical active error toasts must be deduplicated');
});

test('v3.2.1 #4: Mortgage modal shows real backend block reason and suppresses duplicate bottom cash-locked button', async () => {
  const doc = createFakeDOM();
  doc._makeNode('dialog', 'dlg-property-buy');
  const body = doc._makeNode('div', 'property-buy-modal-body');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { openPropertyBuyModal } = await import('../../internal/webui/assets/js/render_center.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 28, country_iso3: 'RUS', city_name: 'Москва' } };
  openPropertyBuyModal(
    { city_name: 'Москва', cities: [] },
    {
      meta: {
        purchase_price_text: '12 000 000 ₽',
        annual_rate_pct: 14.5,
        cash_purchase_text: '12 000 000 ₽',
        can_cash_purchase: false,
      },
      items: [
        { down_pct: 20, down_payment_text: '2 400 000 ₽', monthly_payment_text: '120 000 ₽', valid: false, error_text: 'Рейтинг 580+ требуется' },
        { down_pct: 100, down_payment_text: '12 000 000 ₽', monthly_payment_text: '0 ₽', valid: false, error_text: 'Недостаточно наличных для покупки' },
      ],
    },
    () => {},
  );

  assert.match(body.innerHTML, /Рейтинг 580\+ требуется/, 'Real backend mortgage block reason must be shown directly');
  assert.doesNotMatch(body.innerHTML, />Недоступно</, 'Must never collapse real block reasons into generic Недоступно');
  const cashLockMatches = body.innerHTML.match(/Недостаточно наличных/g) || [];
  assert.equal(cashLockMatches.length, 2, 'Duplicate bottom Недостаточно наличных button must be suppressed when 100% preset card already renders (only card label + title tooltip appear)');
});

test('v3.2.1 #5: Bandwidth Breakdown Inspector renders BOTH Current Load Breakdown and Efficiency Factors', async () => {
  const doc = createFakeDOM();
  const body = doc._makeNode('div', 'vitals-modal-body');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderVitalsModal } = await import('../../internal/webui/assets/js/render_hud.js');

  state.lang = 'ru';
  state.vitalsTab = 'load';
  renderVitalsModal(
    {
      efficiency_mult: 0.92,
      strain_level: 1.5,
      efficiency_drivers: [
        { label: { text: 'Недосып' }, delta: -8, value_text: '-8%' },
      ],
      bars: [
        {
          id: 'bandwidth',
          value: 75,
          max: 100,
          contributors: [
            { label: { text: 'Основная работа' }, delta: 55 },
            { label: { text: 'Подработка' }, delta: 20 },
          ],
        },
      ],
    },
    { bandwidth_used: 75, bandwidth_total: 100 },
    () => {},
  );

  assert.match(body.innerHTML, /Текущие затраты нагрузки/, 'Must render Current Load Breakdown heading');
  assert.match(body.innerHTML, /Основная работа/, 'Must render bwBar.contributors even when efficiency_drivers is non-empty');
  assert.match(body.innerHTML, /\+55/, 'Must render +N load cost');
  assert.match(body.innerHTML, /75\/100/, 'Must render total bwUsed/bwTotal');
  assert.match(body.innerHTML, /Факторы эффективности/, 'Must render Efficiency Factors section');
  assert.match(body.innerHTML, /Недосып/, 'Must render efficiency_drivers');
});

test('v3.2.1 #6: Career vacancy table displays track_text / localizeCareerTrack(track_id) instead of raw macro sector', async () => {
  const doc = createFakeDOM();
  const lifeEl = doc._makeNode('div', 'life-content');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifeGroup, localizeCareerTrack, CAREER_TRACK_LABELS } = await import('../../internal/webui/assets/js/render_center.js');

  assert.ok(Object.keys(CAREER_TRACK_LABELS).length >= 25, 'Must map all 25 backend career track_ids');
  assert.equal(localizeCareerTrack('transport', 'ru'), 'Транспорт и авиация');
  assert.equal(localizeCareerTrack('transport', 'en'), 'Transport & Aviation');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 24, country_iso3: 'RUS' } };
  renderLifeGroup('career', {
    career: {
      meta: { job_search_active: true, education: 70, credit_score: 680 },
      items: [
        { def_id: 'pilot', name: 'Коммерческий пилот', sector: 'Consumer', track_id: 'transport', salary_text: '250 000 ₽', eligible: true },
        { def_id: 'judge', name: 'Судья', sector: 'Legal', track_id: 'law', track_text: 'Судебная власть', salary_text: '300 000 ₽', eligible: true },
      ],
    },
  }, () => {}, () => {});

  assert.match(lifeEl.innerHTML, /Транспорт и авиация/, 'Vacancy table must localize track_id=transport');
  assert.match(lifeEl.innerHTML, /Судебная власть/, 'Vacancy table must prefer explicit opt.track_text');
  assert.doesNotMatch(lifeEl.innerHTML, /<td>Consumer<\/td>/, 'Must not show raw macro sector when track_id is present');
});

test('v3.2.1 #7: Inventory (items) moved from People & Power to Money with seamless people:items -> money:items redirect', async () => {
  const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  const moneySection = html.match(/id="panel-money"[\s\S]*?<\/div>\s*<!-- Group 4: World/)?.[0] || '';
  const peopleSection = html.match(/id="panel-people"[\s\S]*?<\/section>/)?.[0] || '';

  assert.match(moneySection, /data-money-sub="items"/, 'Money sub-nav must include items');
  assert.doesNotMatch(peopleSection, /data-people-sub="items"/, 'People sub-nav must NOT include items');

  const doc = createFakeDOM();
  const moneyContent = doc._makeNode('div', 'money-content');
  doc._makeNode('div', 'money-markets-wrap');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderMoneyGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { navigateRouteTab } = await import('../../internal/webui/assets/js/actions.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 22 }, ui_visibility: { unlocked_panels: ['money', 'people.items'] } };

  navigateRouteTab('people:items');
  assert.equal(state.activeTab, 'money', 'people:items must redirect to money tab');
  assert.equal(state.moneySub, 'items', 'people:items must redirect to items subtab');

  renderMoneyGroup('items', {}, [], {
    items: {
      items: [
        { group: 'catalog', def_id: 'drivers_license', name: 'Водительские права', category: 'vehicles', price: { formatted: '35 000 ₽' }, upkeep: { formatted: '0 ₽' }, available: true },
      ],
    },
    garage: { meta: {}, items: [] },
  }, () => {}, () => {});
  assert.match(moneyContent.innerHTML, /Водительские права/, 'renderMoneyGroup(items) must render acquisitions catalog');
});

test('v3.2.1 #8 & Housing/Commute polish: CSS min-width/container/visited tokens, stale mobility refresh, hobby 100% guarantee, commute fallback & clean real-estate table', async () => {
  const css = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');
  assert.match(css, /\.center-panel\s*\{[^}]*min-width:\s*0;[^}]*width:\s*100%;/s);
  assert.match(css, /\.pane-scroll\s*\{[^}]*min-width:\s*0;/s);
  assert.match(css, /\.form-stack\s*\{[^}]*min-width:\s*0;/s);
  assert.match(css, /\.card-grid-4\s*\{[^}]*min-width:\s*0;/s);
  assert.match(css, /@container\s*\(max-width:\s*640px\)\s*\{\s*\.card-grid-2\s*\{\s*grid-template-columns:\s*minmax\(0,\s*1fr\);/s);
  assert.match(css, /\.map-country\.is-visited[^{]*\{[^}]*var\(--positive\)/s);

  const doc = createFakeDOM();
  const lifeEl = doc._makeNode('div', 'life-content');

  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifeGroup } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderLifestyleView } = await import('../../internal/webui/assets/js/render_profile.js');
  const { hydrateWorldSub } = await import('../../internal/webui/assets/js/actions.js');

  // 1) Stale mobility cache refresh when state.dirty.world === true
  const prevWasm = globalThis.birthseedWasmRPC;
  const called = [];
  globalThis.birthseedWasmRPC = (raw) => {
    const req = JSON.parse(raw);
    called.push(req.method);
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { meta: { refreshed: true }, items: [] } });
  };
  try {
    state.domainViews.mobility = { meta: { stale: true } };
    state.worldCountries = [{ iso3: 'RUS' }];
    state.domainViews.migration_arcs = { meta: {}, items: [] };
    state.domainViews.geo = { meta: {}, items: [] };
    state.dirty.world = true;
    await hydrateWorldSub('map');
    assert.ok(called.includes('query.mobility'), 'hydrateWorldSub(map) must refresh mobility when state.dirty.world is true');
    assert.equal(state.domainViews.mobility.meta.refreshed, true);
  } finally {
    if (prevWasm) globalThis.birthseedWasmRPC = prevWasm;
    else delete globalThis.birthseedWasmRPC;
  }

  // 2) Hobby tier-up 100% guarantee clarity
  state.lang = 'ru';
  state.bundle = { overview: { age_years: 20, commute_mode: 'car' } };
  renderLifestyleView(lifeEl, { meta: { age_years: 20, hobbies: [{ id: 'chess', name: 'Шахматы', tier: 'Любитель', skill: 45 }] } }, {}, {}, () => {});
  assert.match(lifeEl.innerHTML, /Повышение гарантировано \(100%\) при выполнении условий/);
  assert.match(lifeEl.innerHTML, /В клубную лигу \(100%\)/);

  // 3) Housing commute_mode fallback to overview.commute_mode + clean Owned Real Estate table (no loans, localized class, hidden when empty)
  renderLifeGroup('housing', {
    housing: {
      meta: { housing_mode: 'Аренда', tier: '1BR' },
      items: [
        { kind: 'loan', label: 'Кредитная карта', rate_type: 'fixed', remaining: { formatted: '50 000 ₽' }, monthly_payment: { formatted: '5 000 ₽' } },
      ],
    },
  }, () => {}, () => {});
  assert.match(lifeEl.innerHTML, /Автомобиль/, 'curCommute must fall back to overview.commute_mode');
  assert.doesNotMatch(lifeEl.innerHTML, /Кредитная карта/, 'Loans must NOT appear in Housing real-estate table');
  assert.doesNotMatch(lifeEl.innerHTML, /Стоимость \/ Остаток/, 'Empty Housing real-estate table must be hidden');

  renderLifeGroup('housing', {
    housing: {
      meta: { mode_id: 'owned', housing_mode: 'Собственное', tier: '1BR', owned_count: 1, current_rent_text: '€0' },
      items: [
        { kind: 'property', entity_id: 7, property_class: 'residential', name: 'Квартира в центре', city: 'Москва', use_mode: 'primary', condition: 95, value_text: '10 000 000 ₽', loan_text: '4 000 000 ₽', is_primary: true },
        { kind: 'loan', label: 'Ипотека #1', rate_type: 'fixed', monthly_payment: { minor_units: '12000000', symbol: '₽', formatted: '120 000 ₽' } },
      ],
    },
  }, () => {}, () => {});
  assert.match(lifeEl.innerHTML, /Ипотека \/ мес\./, 'Owned housing KPI must show Mortgage / mo');
  assert.match(lifeEl.innerHTML, /120 000 ₽/, 'Owned housing KPI must display active monthly mortgage payment');
  assert.doesNotMatch(lifeEl.innerHTML, /Аренда \/ мес\./, 'Owned housing KPI must not show Monthly Rent');
  assert.match(lifeEl.innerHTML, /Недвижимость/);
  assert.match(lifeEl.innerHTML, /<td>Жилая<\/td>/, 'property_class residential must localize to Жилая in RU');
  assert.match(lifeEl.innerHTML, /Ипотечный долг/);
  assert.doesNotMatch(lifeEl.innerHTML, /<td>Residential<\/td>/);

  // Owned housing with paid-off mortgage shows Выплачена
  renderLifeGroup('housing', {
    housing: {
      meta: { mode_id: 'owned', housing_mode: 'Собственное', tier: '1BR', owned_count: 1, current_rent_text: '€0' },
      items: [
        { kind: 'property', entity_id: 7, property_class: 'residential', name: 'Квартира в центре', city: 'Москва', use_mode: 'primary', condition: 95, value_text: '10 000 000 ₽', loan_text: '0 ₽', is_primary: true },
      ],
    },
  }, () => {}, () => {});
  assert.match(lifeEl.innerHTML, /Ипотека \/ мес\./);
  assert.match(lifeEl.innerHTML, /Выплачена/, 'Paid-off owned housing must show Выплачена');
});

test('v3.2.1 Zero Instantaneous Gameplay Actions: buy_item & enroll_education ALWAYS route through sim.queue_action (paused AND playing)', async () => {
  createFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { applyCommand } = await import('../../internal/webui/assets/js/actions.js');

  const prevWasm = globalThis.birthseedWasmRPC;
  const rpcCalls = [];
  globalThis.birthseedWasmRPC = (raw) => {
    const req = JSON.parse(raw);
    rpcCalls.push({ method: req.method, params: req.params });
    if (req.method === 'sim.queue_action') {
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { planned_action: { id: 'p1', title: req.params.type }, planned_actions: [] } });
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { new_seq: 11, ok: true } });
  };

  try {
    state.bundle = { overview: { tick: 10 }, planned_actions: [] };
    state.headSeq = 10;

    // Paused: buy_item (driver's license) & enroll_education (secondary track) -> sim.queue_action
    state.playing = false;
    await applyCommand('buy_item', { item_def_id: 'drivers_license' }, { skipRefresh: true, silentToast: true });
    await applyCommand('enroll_education', { kind: 'secondary_track', track: 'stem' }, { skipRefresh: true, silentToast: true });

    // Playing: STILL routes through sim.queue_action (zero instantaneous gameplay mutations!)
    state.playing = true;
    await applyCommand('buy_item', { item_def_id: 'drivers_license' }, { skipRefresh: true, silentToast: true });
    await applyCommand('enroll_education', { kind: 'secondary_track', track: 'stem' }, { skipRefresh: true, silentToast: true });

    // Meta command set_focus stays immediate via sim.apply
    await applyCommand('set_focus', { focus: 'upskill' }, { skipRefresh: true, silentToast: true });

    const queuedBuy = rpcCalls.filter((c) => c.method === 'sim.queue_action' && c.params.type === 'buy_item');
    const queuedEdu = rpcCalls.filter((c) => c.method === 'sim.queue_action' && c.params.type === 'enroll_education');
    const appliedGameplay = rpcCalls.filter((c) => c.method === 'sim.apply' && (c.params.type === 'buy_item' || c.params.type === 'enroll_education'));
    const appliedFocus = rpcCalls.filter((c) => c.method === 'sim.apply' && c.params.type === 'set_focus');

    assert.equal(queuedBuy.length, 2, 'buy_item must route through sim.queue_action both paused and playing');
    assert.equal(queuedEdu.length, 2, 'enroll_education must route through sim.queue_action both paused and playing');
    assert.equal(appliedGameplay.length, 0, 'Gameplay commands must NEVER call sim.apply directly');
    assert.equal(appliedFocus.length, 1, 'Meta command set_focus must execute immediately via sim.apply');
  } finally {
    state.playing = false;
    if (prevWasm) globalThis.birthseedWasmRPC = prevWasm;
    else delete globalThis.birthseedWasmRPC;
  }
});
