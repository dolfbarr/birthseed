import test from 'node:test';
import assert from 'node:assert/strict';

function makeEl(tag = 'div', id = '') {
  const listeners = new Map();
  const classes = new Set();
  const attrs = new Map();
  const children = [];
  let _innerHTML = '';
  let _textContent = '';
  const el = {
    tagName: tag.toUpperCase(),
    id,
    value: '',
    checked: false,
    disabled: false,
    open: false,
    min: '',
    max: '',
    placeholder: '',
    dataset: {},
    style: { setProperty() {} },
    children,
    firstChild: null,
    get firstElementChild() { return children[0] || null; },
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
    removeEventListener(ev, fn) {
      const list = listeners.get(ev);
      if (!list) return;
      const idx = list.indexOf(fn);
      if (idx >= 0) list.splice(idx, 1);
    },
    dispatchEvent(ev) {
      const fns = (listeners.get(ev.type || ev) || []).slice();
      fns.forEach((fn) => fn(typeof ev === 'string' ? { type: ev, preventDefault() {}, stopPropagation() {}, target: el } : ev));
    },
    click() { this.dispatchEvent({ type: 'click', preventDefault() {}, stopPropagation() {}, target: el }); },
    appendChild(child) { children.push(child); el.firstChild = children[0]; child.parentNode = el; return child; },
    remove() {
      el.isConnected = false;
      if (el.parentNode && Array.isArray(el.parentNode.children)) {
        const idx = el.parentNode.children.indexOf(el);
        if (idx >= 0) el.parentNode.children.splice(idx, 1);
      }
    },
    contains(target) { return target === el || children.some((c) => c === target || (c.contains && c.contains(target))); },
    closest(sel) {
      if (sel === '.tip-btn' && classes.has('tip-btn')) return el;
      if (sel === 'dialog[open]' && el.tagName === 'DIALOG' && el.open) return el;
      return null;
    },
    getBoundingClientRect() { return { top: 680, bottom: 700, left: 950, right: 970, width: 200, height: 120 }; },
    isConnected: true,
    showModal() { el.open = true; },
    close() { el.open = false; },
    scrollIntoView() {},
    focus() {},
    get innerHTML() { return _innerHTML; },
    set innerHTML(v) {
      _innerHTML = String(v || '');
      children.length = 0;
      if (el._cached) el._cached.clear();
      if (el._cachedQsa) el._cachedQsa.clear();
    },
    get textContent() { return _textContent; },
    set textContent(v) { _textContent = String(v || ''); },
    querySelector(sel) { return el.querySelectorAll(sel)[0] || null; },
    querySelectorAll(sel) {
      const out = [];
      if (sel.startsWith('#')) {
        const wantId = sel.slice(1);
        const rx = new RegExp(`id=["']${wantId}["']`);
        if (rx.test(_innerHTML)) {
          if (!el._cached) el._cached = new Map();
          if (!el._cached.has(wantId)) {
            const sub = makeEl('input', wantId);
            const valM = _innerHTML.match(new RegExp(`id=["']${wantId}["'][^>]*value=["']([^"']*)["']`));
            if (valM) sub.value = valM[1];
            el._cached.set(wantId, sub);
          }
          out.push(el._cached.get(wantId));
        }
        return out;
      }
      const attrM = sel.match(/^\[([a-z0-9-]+)\]$/i);
      if (attrM) {
        if (!el._cachedQsa) el._cachedQsa = new Map();
        if (el._cachedQsa.has(sel)) return el._cachedQsa.get(sel);
        const attr = attrM[1];
        const rx = new RegExp(`<[^>]*${attr}=["']([^"']*)["'][^>]*>`, 'g');
        let m;
        while ((m = rx.exec(_innerHTML)) !== null) {
          const b = makeEl('button');
          const tagHtml = m[0];
          const dataRx = /data-([a-z0-9-]+)=["']([^"']*)["']/gi;
          let dm;
          while ((dm = dataRx.exec(tagHtml)) !== null) {
            const key = dm[1].replace(/-([a-z])/g, (_, c) => c.toUpperCase());
            b.dataset[key] = dm[2];
          }
          out.push(b);
        }
        el._cachedQsa.set(sel, out);
      }
      return out;
    },
  };
  return el;
}

function installFakeDOM() {
  const byId = new Map();
  const docListeners = new Map();
  const body = makeEl('body');
  const docEl = makeEl('html');
  docEl.lang = 'en';

  const getOrCreate = (id, tag = 'div') => {
    if (!byId.has(id)) {
      const el = makeEl(tag, id);
      byId.set(id, el);
    }
    return byId.get(id);
  };

  globalThis.window = {
    innerWidth: 1024,
    innerHeight: 768,
    matchMedia: () => ({ matches: false, addEventListener() {} }),
  };
  globalThis.document = {
    documentElement: docEl,
    body,
    getElementById(id) { return byId.get(id) || null; },
    createElement(tag) { return makeEl(tag); },
    querySelectorAll() { return []; },
    addEventListener(ev, fn) {
      if (!docListeners.has(ev)) docListeners.set(ev, []);
      docListeners.get(ev).push(fn);
    },
    dispatchEvent(ev) {
      const fns = (docListeners.get(ev.type || ev) || []).slice();
      fns.forEach((fn) => fn(ev));
    },
  };
  return { byId, getOrCreate, body, docEl };
}

test('ui_kit.js pure primitives, confirmDialog, and bindInfoPopovers enforce deterministic HTML & DOM contracts', async () => {
  const { getOrCreate, body, docEl } = installFakeDOM();
  const kit = await import('../../internal/webui/assets/js/ui_kit.js');

  assert.match(kit.svgIcon('check', 'ico-sm'), /icons\.svg#i-check/);
  assert.match(kit.svgIcon('i-star', 'ico'), /icons\.svg#i-star/);

  for (const tone of ['pos', 'neg', 'warn', 'accent', 'crit', 'subtle']) {
    const html = kit.badge({ label: `Tone <${tone}>`, tone, iconId: 'check', trunc: true, wrap: true, className: 'extra' });
    assert.match(html, /pill-trunc/);
    assert.match(html, /pill-wrap/);
    assert.match(html, /&lt;/);
    assert.match(html, /icons\.svg#i-check/);
  }

  for (const variant of ['primary', 'secondary', 'ghost', 'danger', 'icon']) {
    const html = kit.button({ label: 'Act', variant, iconId: 'plus', id: `btn-${variant}`, disabled: true, title: 'Tip', attrs: 'data-x="1"', className: 'c1' });
    assert.match(html, /disabled/);
    assert.match(html, /data-x="1"/);
  }
  assert.match(kit.dangerButton({ label: 'Delete' }), /cmd-danger/);

  docEl.lang = 'ru';
  const popRu = kit.infoPopover({ label: 'Доход', what: 'Что', formula: 'Формула', improve: 'Совет' });
  assert.match(popRu, /data-tip-title="Доход"/);
  assert.match(kit.infoPopover({}), /aria-label="Подробнее"/);
  const shellRu = kit.modalShell({ id: 'dlg-x', title: 'Окно', bodyHtml: '<p>Body</p>', footerHtml: '<button>OK</button>', sizeClass: 'modal-md' });
  assert.match(shellRu, /aria-label="Закрыть"/);
  assert.match(shellRu, /modal-foot/);

  docEl.lang = 'en';
  assert.match(kit.infoPopover({}), /aria-label="More info"/);
  assert.match(kit.modalShell({ id: 'dlg-y', title: 'Dialog', bodyHtml: '<p>Hi</p>' }), /aria-label="Close"/);

  assert.match(kit.card({ id: 'c1', title: 'Card Title', badgeHtml: '<span>B</span>', actionsHtml: '<button>A</button>', bodyHtml: '<p>B</p>', className: 'sub' }), /id="c1"/);
  assert.match(kit.card({ bodyHtml: '<p>Plain</p>' }), /<div class="card"><p>Plain<\/p><\/div>/);
  assert.match(kit.kpi({ label: 'NW', value: '$10k', sub: 'Sub', subTipHtml: '<i></i>', tone: 'pos', isText: true }), /kpi-val-text pos/);
  assert.match(kit.emptyState({ title: 'Nothing', description: 'Add item', badgeHtml: '<span>0</span>', actionHtml: '<button>New</button>' }), /discover-card/);
  assert.match(kit.meterSegments(75, 4), /aria-label="3\/4"/);
  assert.match(kit.meterSegments(-10, 4), /aria-label="0\/4"/);

  // confirmDialog fallback when #dlg-confirm absent
  assert.equal(await kit.confirmDialog({ title: 'No Dialog' }), true);

  // confirmDialog with real #dlg-confirm: confirm, cancel, and native Escape cancel
  const dlgConfirm = getOrCreate('dlg-confirm', 'dialog');
  getOrCreate('dlg-confirm-title', 'strong');
  getOrCreate('dlg-confirm-body', 'div');
  const okBtn = getOrCreate('btn-confirm-ok', 'button');
  const cancelBtn = getOrCreate('btn-confirm-cancel', 'button');

  const p1 = kit.confirmDialog({ title: 'Delete Save?', message: 'Irreversible', confirmLabel: 'Yes', cancelLabel: 'No', danger: true });
  assert.equal(dlgConfirm.open, true);
  assert.match(okBtn.className, /cmd-danger/);
  okBtn.click();
  assert.equal(await p1, true);
  assert.equal(dlgConfirm.open, false);

  const p2 = kit.confirmDialog({ title: 'Proceed?', danger: false });
  assert.match(okBtn.className, /cmd-primary/);
  cancelBtn.click();
  assert.equal(await p2, false);

  const p3 = kit.confirmDialog({ title: 'Escape Test' });
  dlgConfirm.dispatchEvent({ type: 'cancel', preventDefault() {} });
  assert.equal(await p3, false);

  // bindInfoPopovers lifecycle: open -> clamp near edge -> toggle close -> reopen -> Escape close -> outside click close
  kit.bindInfoPopovers(() => 'ru');
  const tipBtn = makeEl('button');
  tipBtn.className = 'tip-btn';
  tipBtn.dataset = { tipTitle: 'Индекс', tipWhat: 'Описание', tipFormula: 'A + B', tipImprove: 'Улучшить' };

  document.dispatchEvent({ type: 'click', target: tipBtn, stopPropagation() {} });
  assert.equal(body.children.length, 1);
  assert.equal(tipBtn.getAttribute('aria-expanded'), 'true');
  assert.match(body.children[0].innerHTML, /Что это/);
  assert.match(body.children[0].innerHTML, /Как считается/);
  assert.match(body.children[0].innerHTML, /Как улучшить/);

  // Toggle same button closes popover
  document.dispatchEvent({ type: 'click', target: tipBtn, stopPropagation() {} });
  assert.equal(body.children.length, 0);
  assert.equal(tipBtn.getAttribute('aria-expanded'), 'false');

  // Reopen & Escape closes popover
  document.dispatchEvent({ type: 'click', target: tipBtn, stopPropagation() {} });
  assert.equal(body.children.length, 1);
  document.dispatchEvent({ type: 'keydown', key: 'Escape' });
  assert.equal(body.children.length, 0);

  // Reopen & outside click closes popover
  document.dispatchEvent({ type: 'click', target: tipBtn, stopPropagation() {} });
  assert.equal(body.children.length, 1);
  document.dispatchEvent({ type: 'click', target: makeEl('div'), stopPropagation() {} });
  assert.equal(body.children.length, 0);
});

test('render_profile.js custom goal modal, person dossier, social action modals, and mobility/travel render & dispatch commands', async () => {
  const { getOrCreate } = installFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const prof = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'en';
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. Custom Goal Modal
  const dlgGoal = getOrCreate('dlg-custom-goal', 'dialog');
  const bodyGoal = getOrCreate('custom-goal-modal-body', 'div');
  getOrCreate('dlg-custom-goal-title', 'strong');
  prof.openCustomGoalModal(onApply, 'ru');
  assert.equal(dlgGoal.open, true);
  assert.match(bodyGoal.innerHTML, /btn-modal-goal-save/);
  const metricSel = bodyGoal.querySelector('#modal-goal-metric');
  if (metricSel) {
    metricSel.value = 'net_worth_usd';
    metricSel.dispatchEvent('change');
  }
  const saveGoalBtn = bodyGoal.querySelector('#btn-modal-goal-save');
  assert.ok(saveGoalBtn);
  saveGoalBtn.click();
  assert.equal(dlgGoal.open, false);
  assert.equal(applied[0].cmd, 'add_custom_goal');

  // 2. Person Dossier Modal (loading skeleton + populated EN & RU)
  const dlgPerson = getOrCreate('dlg-person-detail', 'dialog');
  const bodyPerson = getOrCreate('person-detail-modal-body', 'div');
  const titlePerson = getOrCreate('dlg-person-detail-title', 'strong');
  prof.renderPersonDossierModal(null, onApply);
  assert.equal(dlgPerson.open, true);
  assert.match(bodyPerson.innerHTML, /skeleton/);

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    prof.renderPersonDossierModal({
      meta: {
        person_id: 42,
        full_name: 'Elena Rostova',
        relation: 'spouse',
        relation_text: lang === 'ru' ? 'Супруга' : 'Spouse',
        age_years: 34,
        city: 'Vienna',
        country: 'Austria',
        occupation: 'Architect',
        gender: 'female',
        gender_text: lang === 'ru' ? 'Женский' : 'Female',
        nationality: 'AUT',
        employer: 'Studio V',
        alive: true,
        health: 88,
        closeness: 92,
        trust: 89,
        romance: 85,
        respect: 90,
        compatibility: 84,
        compat_factors: [{ label: 'Values', score: 90 }, { label: 'Lifestyle', score: 78 }],
        traits_text: ['Calm', 'Ambitious'],
        earned_degrees: [{ tier: 'masters' }],
        shared_history: [{ year: 2030, text: 'Married in Vienna' }],
        ties: [{ person_id: 99, name: 'Lukas', relation_text: 'Son' }],
        available_actions: [{ id: 'spend_time', label: 'Spend Time', cmd: 'spend_time_person' }],
      },
    }, onApply);
    assert.match(titlePerson.textContent, /Elena Rostova/);
    assert.match(bodyPerson.innerHTML, /Married in Vienna/);
    assert.match(bodyPerson.innerHTML, /84%/);
  }

  // 3. Social Action Modal (dating, budget, wedding, dispute)
  const dlgSoc = getOrCreate('dlg-social-modal', 'dialog');
  const bodySoc = getOrCreate('social-modal-body', 'div');
  getOrCreate('dlg-social-modal-title', 'strong');
  const partner = { person_id: 42, name: 'Elena Rostova', romance: 70, closeness: 82 };
  for (const kind of ['dating', 'budget', 'wedding', 'dispute']) {
    prof.openSocialActionModal(kind, { active_dispute: { title: 'Chores', severity: 40 } }, partner, onApply);
    assert.equal(dlgSoc.open, true);
    assert.ok(bodySoc.innerHTML.length > 80);
  }

  // 4. Mobility & Travel View (EN & RU)
  const mobWrap = makeEl('div');
  state.bundle = { overview: { age_years: 30 } };
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    prof.renderMobilityAndTravelView(mobWrap, {
      meta: {
        passports: ['DEU', 'POL'],
        tax_residency_iso3: 'DEU',
        target_iso3: 'CHE',
        target_name: 'Switzerland',
        visas: [{ country_iso3: 'CHE', kind_label: 'Work Permit', months_left: 24 }],
        relocate_cities: [
          { city_id: 101, name: 'Zurich', country_iso3: 'CHE', move_cost_text: '$4,200', eligible_now: true, visa_status_text: 'Visa Ready' },
        ],
      },
      items: [
        { name: 'Work Permit', kind: 'work', command_type: 'apply_visa', eligible: true, fee_text: '$1,200', min_capital: '$5,000', odds_text: '82%' },
        { name: 'Digital Nomad', kind: 'digital_nomad', eligible: false, blocked: 'Income threshold', fee_text: '$400' },
      ],
    }, {
      items: [
        { iso3: 'CHE', country_name: 'Switzerland', cost_text: '$1,200', region: 'Europe' },
      ],
    }, onApply, { ageYears: 30, lang });
    assert.match(mobWrap.innerHTML, /Zurich/);
    assert.match(mobWrap.innerHTML, /Switzerland/);
  }
});

test('render_center.js Education/Property modals & Money/World/Power panels render complete views and wire actions', async () => {
  const { getOrCreate } = installFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const center = await import('../../internal/webui/assets/js/render_center.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.lang = 'en';
  state.overview = { age_years: 32, country_iso3: 'DEU', city_name: 'Berlin', cash_local: { minor_units: '5000000', formatted: '€50,000', symbol: '€' } };
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. Education Enroll Modal
  const dlgEdu = getOrCreate('dlg-education-enroll', 'dialog');
  const bodyEdu = getOrCreate('edu-enroll-modal-body', 'div');
  getOrCreate('dlg-edu-enroll-title', 'strong');
  center.openEducationEnrollModal({
    meta: {
      country_iso3: 'DEU',
      credit_score: 740,
      can_student_loan: true,
      can_icl_loan: true,
      parent_support: { full_eligible: true, copay_eligible: true },
      uni_options: [{ title: 'TU Berlin', cost_text: '€500/yr', payoff_line: '+18% salary', odds_pct: 84, tier: 'flagship', seat: 'public', icl_eligible: true }],
      study_abroad_destinations: [{ iso3: 'DEU', name: 'Germany', is_home: true }, { iso3: 'GBR', name: 'United Kingdom' }],
    },
    items: [
      { kind: 'degree', tier: 'bachelors', label: 'Bachelor', months: 36, eligible: true, can_use_loan: true },
      { kind: 'faculty', id: 'computer_science', label: 'Computer Science', specializations: [{ id: 'systems', label: 'Systems' }] },
    ],
  }, onApply, () => {});
  assert.equal(dlgEdu.open, true);
  assert.match(bodyEdu.innerHTML, /TU Berlin/);
  assert.match(bodyEdu.innerHTML, /Computer Science/);
  const submitEduBtn = bodyEdu.querySelector('#btn-edu-enroll-submit');
  assert.ok(submitEduBtn);
  submitEduBtn.click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(applied.some((a) => a.cmd === 'enroll_education' && a.payload.degree_tier === 'bachelors' && a.payload.institution_tier === 'flagship'), true);

  // 2. Property Buy Modal
  const dlgProp = getOrCreate('dlg-property-buy', 'dialog');
  const bodyProp = getOrCreate('property-buy-modal-body', 'div');
  getOrCreate('dlg-property-buy-title', 'strong');
  center.openPropertyBuyModal(
    { re_cities: [{ city_id: '10', city_def_id: 'berlin', city_name: 'Berlin', country_iso3: 'DEU', is_local: true }] },
    {
      meta: { purchase_price_text: '€350,000', annual_rate_pct: 4.15 },
      items: [
        { preset_id: 'dp20', label: '20% Down', down_payment_text: '€70,000', monthly_payment_text: '€1,360/mo', affordable: true, down_pct: 20 },
        { preset_id: 'cash', label: '100% Cash', down_payment_text: '€350,000', monthly_payment_text: '€0/mo', affordable: false, down_pct: 100 },
      ],
    },
    onApply,
    () => {},
  );
  assert.equal(dlgProp.open, true);
  assert.match(bodyProp.innerHTML, /€350,000/);
  assert.match(bodyProp.innerHTML, /20% Down/);

  // 3. Money Group: businesses (hospitality + casino), family_office, audit
  const moneyEl = getOrCreate('money-content', 'div');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    center.renderMoneyGroup('businesses', {}, [], {
      businesses: {
        meta: { can_found: true },
        items: [
          {
            entity_id: 77,
            name: 'Bistro Nova',
            archetype: 'restaurant',
            archetype_text: 'Restaurant',
            is_hospitality: true,
            venue_count: 2,
            hygiene_score: 88,
            star_rating: 4,
            menu_tier: 'bistro',
            hygiene_budget_tier: 'strict',
            reputation_score: 81,
            can_expand_venue: true,
            monthly_revenue: { formatted: '€24,000' },
            monthly_profit: { formatted: '€6,200' },
            valuation: { formatted: '€420,000' },
          },
        ],
      },
    }, () => {}, onApply, () => {});
    assert.match(moneyEl.innerHTML, /Bistro Nova/);

    center.renderMoneyGroup('ledger', {}, [], {
      ledger: {
        meta: { count: 2 },
        items: [
          { tick: 384, date: '2058-01', category: 'salary', description: 'Monthly net salary', delta: { formatted: '+€4,500', minor_units: '450000' } },
          { tick: 384, date: '2058-01', category: 'rent', description: 'Apartment lease', delta: { formatted: '-€1,400', minor_units: '-140000' } },
        ],
      },
    }, () => {}, onApply, () => {});
    assert.ok(moneyEl.innerHTML.length > 50);
  }

  // 4. World Group: news + planners
  const worldEl = getOrCreate('world-content', 'div');
  state.lang = 'ru';
  center.renderWorldGroup('news', [], {
    world_news: {
      items: [
        { date: '2030-05', domain: 'economy', sentiment: 'positive', importance: 'major', text: 'Инфляция замедлилась в еврозоне.', affects_actor: true },
      ],
    },
  }, onApply, () => {}, () => {});
  assert.match(worldEl.innerHTML, /Инфляция замедлилась/);
  assert.match(worldEl.innerHTML, /Затрагивает вас/);

  // 5. Power Panel: items (acquisitions + garage)
  const peopleEl = getOrCreate('people-content', 'div');
  state.lang = 'ru';
  state.bundle = { overview: { age_years: 32 } };
  renderPowerPanel('items', {
    meta: { garage_capacity: 2 },
    items: [
      { group: 'owned', entity_id: 1, name: 'Велосипед', category: 'vehicles', resale: { formatted: '€450' }, is_heirloom: false },
      { group: 'owned', entity_id: 2, name: 'Семейные часы', category: 'luxury', resale: { formatted: '€3,000' }, is_heirloom: true },
      { group: 'catalog', def_id: 'laptop_pro', name: 'Ноутбук Pro', category: 'tech', price: { formatted: '€2,100' }, upkeep: { formatted: '€15' }, available: true },
      { group: 'catalog', def_id: 'sports_car', name: 'Спорткар', category: 'vehicles', price: { formatted: '€85,000' }, upkeep: { formatted: '€600' }, available: false, min_age: 18 },
    ],
  }, onApply, {
    ageYears: 32,
    lang: 'ru',
    garage: {
      meta: { capacity: 2 },
      items: [{ id: 5, item_id: 'commuter_car', name: 'Седан', kind: 'sedan', kind_label: 'Седан', condition: 92, tuning_tier: 1, trade_in_credit: { formatted: '€12,000' }, wins: 1, races_entered: 2, can_maintain: true, can_tune: true, can_circuit_race: true }],
    },
  });
  assert.match(peopleEl.innerHTML, /Велосипед/);
  assert.match(peopleEl.innerHTML, /Реликвия/);
  assert.match(peopleEl.innerHTML, /Техника/);
  assert.doesNotMatch(peopleEl.innerHTML, />Vehicles<|>Tech</);
});

test('renderPowerPanel (secrets/crime/civic), renderWorldGroup (atlas/planners), renderLifeGroup (career) & renderPeopleGroup (legacy) wire complete EN/RU behaviors', async () => {
  const { getOrCreate } = installFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const center = await import('../../internal/webui/assets/js/render_center.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');

  state.bundle = { overview: { age_years: 42, country_iso3: 'DEU', city_name: 'Berlin', cash_local: { minor_units: '5000000', formatted: '€50,000', symbol: '€' } } };
  state.overview = state.bundle.overview;
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  const peopleEl = getOrCreate('people-content', 'div');
  const worldEl = getOrCreate('world-content', 'div');
  const lifeEl = getOrCreate('life-content', 'div');

  // 1. renderPowerPanel: secrets (empty + populated), crime (classroom + standard), civic (parties + ladder + bill)
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    state.contentFilter = 'standard';
    renderPowerPanel('secrets', { meta: { counter_intel_months_left: 6 }, items: [] }, onApply);
    assert.match(peopleEl.innerHTML, /covert-ops-panel/);
    renderPowerPanel('secrets', {
      meta: { own_count: 1, leverage_count: 1, active_ops_count: 1 },
      items: [
        { group: 'own', id: 's1', kind: 'tax_evasion', kind_label: 'Tax Discrepancy', severity: 80, band: 'High', exposed: false },
        { group: 'leverage', id: 'l1', target_name: 'Viktor', kind: 'bribery', severity: 65, band: 'Med' },
      ],
    }, onApply);
    assert.match(peopleEl.innerHTML, /Tax Discrepancy/);
    assert.match(peopleEl.innerHTML, /Viktor/);
    peopleEl.querySelectorAll('[data-pow-cmd]').slice(0, 3).forEach((b) => b.click());

    state.contentFilter = 'classroom';
    renderPowerPanel('crime', { meta: {}, items: [] }, onApply);
    state.contentFilter = 'standard';
    renderPowerPanel('crime', {
      meta: { heat: 35, prison_months: 0, record_count: 1, legal_retainer: false, active_case: { kind: 'fraud', stage_label: 'Trial', bail_text: '€5,000' } },
      items: [
        { group: 'syndicate', id: 'syn1', name: 'Shadow Guild', tier: 2, member: false },
        { group: 'ops', id: 'op1', title: 'Smuggling Run', risk_pct: 40, payout_text: '€12,000', available: true },
        { group: 'civil', id: 'c1', kind: 'defamation', kind_label: 'Defamation', stage_label: 'Filing', can_settle: true },
      ],
    }, onApply);
    assert.ok(peopleEl.innerHTML.length > 100);

    state.politicsCareerOpen = true;
    renderPowerPanel('civic', {
      meta: {
        office_title: 'City Councilor',
        rung: 2,
        approval: 64,
        party_name: 'Civic Forward',
        is_party_leader: true,
        parties: [
          { id: 'p1', name: 'Civic Forward', seat_share_pct: 34, approval_pct: 52, econ_axis: 10, social_axis: 20, joined: true },
          { id: 'p2', name: 'Green Union', seat_share_pct: 26, approval_pct: 44, econ_axis: -15, social_axis: 45, joined: false },
        ],
        active_bill: { id: 'b1', kind_label: 'Transit Bill', label: 'Transit Modernization', support_pct: 58 },
        national_budget: { debt_to_gdp_pct: 62, deficit_pct: 2.4 },
        post_office: { speaking_fees: { formatted: '€8,000/mo' }, board_seats: 2 },
      },
      items: [
        { rung: 1, role_id: 'local_board', title: 'Local Board', stipend: { formatted: '€1,500' }, eligible: true },
        { rung: 2, role_id: 'city_council', title: 'City Councilor', stipend: { formatted: '€4,200' }, held: true, eligible: false },
      ],
    }, onApply);
    assert.match(peopleEl.innerHTML, /Civic Forward/);
    assert.match(peopleEl.innerHTML, /City Councilor/);
  }

  // 2. renderWorldGroup: atlas + planners (tax / fire / compare)
  const countries = [
    { iso3: 'DEU', name: 'Germany', region: 'Europe', gdp_per_capita: 52000, gini: 31.7, inflation_pct: 2.3, life_expectancy: 81.4, unemp_pct: 5.5, is_current: true, tax_top_pct: 45, visa_openness: 0.7 },
    { iso3: 'CHE', name: 'Switzerland', region: 'Europe', gdp_per_capita: 93000, gini: 33.1, inflation_pct: 1.4, life_expectancy: 83.9, unemp_pct: 2.4, tax_top_pct: 36, visa_openness: 0.5 },
    { iso3: 'JPN', name: 'Japan', region: 'Asia', gdp_per_capita: 34000, gini: 32.9, inflation_pct: 2.5, life_expectancy: 84.8, unemp_pct: 2.6, tax_top_pct: 45, visa_openness: 0.45 },
  ];
  state.mapSelectedIso = 'CHE';
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const viewMode of ['map', 'table']) {
      state.atlasView = viewMode;
      center.renderWorldGroup('map', countries, {
        geo: {
          meta: { active_crises: 1, sanction_exposure: 'Low' },
          items: [{ id: 'g1', title: 'Trade Tariff Shift', region: 'Europe', severity: 35, affects_actor: true }],
        },
        world_news: { items: [{ date: '2035-04', domain: 'macro', text: 'ECB holds rates steady.' }] },
      }, onApply, () => {}, () => {});
      assert.match(worldEl.innerHTML, /Switzerland/);
    }
    state.atlasView = 'map';

    for (const pSub of ['visa', 'city', 'fire']) {
      state.plannerSub = pSub;
      center.renderWorldGroup('planners', countries, {
        planner_visa: {
          items: [{ iso3: 'CHE', country: 'Switzerland', visa_status: 'Work Permit', work_odds: 74, income_tax: 22.4, upfront: 'CHF 1,200' }],
        },
        planner_city: {
          items: [{ city_name: 'Zurich', country_iso3: 'CHE', gross_income: { formatted: 'CHF 8,500' }, living_cost: { formatted: 'CHF 4,200' }, net_surplus: { formatted: 'CHF 2,600' }, eff_tax_pct: 20.5, visa_status: 'Eligible' }],
        },
        planner_fire: {
          meta: { fi_progress_pct: 42, fi_number: { minor_units: '110000000', formatted: '€1,100,000' }, years_to_fi: 12, jurisdictions: [{ country_name: 'Switzerland', effective_pit_rate: 0.22, effective_cgt_rate: 0, projected_fire_age: 48 }] },
          items: [{ age: 36, net_worth: { minor_units: '18500000' } }, { age: 48, net_worth: { minor_units: '115000000' } }],
        },
      }, onApply, () => {}, () => {});
      assert.ok(worldEl.innerHTML.length > 100);
    }
  }

  // 3. renderLifeGroup: career (populated active job + offers + gigs + union)
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    center.renderLifeGroup('career', {
      career: {
        meta: {
          employed: true,
          current_role: 'Senior Systems Engineer',
          employer_name: 'Nordic Cloud GmbH',
          track_label: 'Technology',
          seniority: 4,
          monthly_gross: { formatted: '€7,500' },
          monthly_net: { formatted: '€4,650' },
          performance: 84,
          burnout_risk: 22,
          remote_eligible: true,
          union_eligible: true,
          union_member: false,
          can_ask_raise: true,
          can_seek_promo: true,
          can_quit: true,
          gig_active: true,
          gig_income: { formatted: '€420' },
        },
        items: [
          { group: 'offer', id: 'o1', name: 'Staff Engineer', sector: 'Technology', employer: 'Helvetia Systems', salary_text: '€9,200/mo', match_pct: 88, eligible: true },
          { group: 'gig', id: 'g1', name: 'Consulting Sprint', sector: 'Consulting', salary_text: '€95/h', load_pct: 12, active: false },
          { group: 'peer', id: 'p1', name: 'Marcus Weber', sector: 'Engineering', role: 'Engineering Manager', closeness: 72 },
        ],
      },
    }, onApply, () => {});
    assert.match(lifeEl.innerHTML, /Staff Engineer/);
    assert.match(lifeEl.innerHTML, /negotiate_cola_raise/);
  }

  // 4. renderPeopleGroup: legacy (estate + bucket_list + retirement accumulation & payout)
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const legSub of ['estate', 'bucket_list', 'retirement']) {
      state.legacySub = legSub;
      state.bundle.overview.age_years = legSub === 'retirement' ? 67 : 42;
      center.renderPeopleGroup('legacy', [], {
        estate: {
          meta: {
            net_estate: { formatted: '€640,000' },
            estate_tax_est: { formatted: '€32,000' },
            will_preset: 'equal_heirs',
            will_preset_label: 'Equal Split',
            designated_heir_name: 'Lukas',
            dynasty_generation: 2,
          },
          items: [
            { id: 'h1', name: 'Lukas', relation_text: 'Son', share_pct: 100, age_years: 16 },
          ],
        },
        bucket_list: {
          items: [
            { id: 'bl1', title: 'Publish a Book', category: 'culture', progress: '1/1', progress_pct: 100, completed: true },
            { id: 'bl2', title: 'Visit 15 Countries', category: 'travel', progress: '9/15', progress_pct: 60, completed: false, selected: true },
          ],
        },
        retirement: {
          meta: {
            retired: true,
            pension_balance: { formatted: '€380,000' },
            state_pension_monthly: { formatted: '€1,850' },
            private_annuity_monthly: { formatted: '€1,420' },
            replacement_rate_pct: 72,
            can_retire: false,
            can_claim_pension: true,
            retirement_age: 65,
          },
          items: [
            { id: 'ret1', title: 'Mentor Young Engineers', active: true },
          ],
        },
      }, onApply);
      assert.ok(peopleEl.innerHTML.length > 100);
    }
  }
  assert.ok(applied.length >= 1);
});

test('render_money.js, render_panels.js, render_launch.js & render_profile.js (health/lifestyle) cover populated EN/RU flows & modals', async () => {
  const { getOrCreate } = installFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const money = await import('../../internal/webui/assets/js/render_money.js');
  const panels = await import('../../internal/webui/assets/js/render_panels.js');
  const launch = await import('../../internal/webui/assets/js/render_launch.js');
  const prof = await import('../../internal/webui/assets/js/render_profile.js');

  state.bundle = {
    overview: {
      age_years: 36,
      country_iso3: 'DEU',
      city_name: 'Berlin',
      full_name: 'Clara Becker',
      cash_local: { minor_units: '2500000', formatted: '€25,000', symbol: '€' },
      net_worth: { minor_units: '18500000', formatted: '€185,000', symbol: '€' },
    },
    markets: [{ entity_id: 11, ticker: 'DAX', name: 'Germany ETF', held_shares: 10, unrealized_pnl_minor: -50000 }],
  };
  state.overview = state.bundle.overview;
  state.historyPts = [
    { tick: 216, age: 18, net_worth: 5000, cash: 5000 },
    { tick: 360, age: 30, net_worth: 95000, cash: 18000 },
    { tick: 432, age: 36, net_worth: 185000, cash: 25000 },
  ];
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  // 1. render_money.js: cashflow + tax drawer + credit modal + balance + extended markets + FIRE
  const cfWrap = makeEl('div');
  const balWrap = makeEl('div');
  const dlgCredit = getOrCreate('dlg-credit-action', 'dialog');
  const bodyCredit = getOrCreate('credit-action-modal-body', 'div');
  getOrCreate('dlg-credit-action-title', 'strong');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    state.taxDrawerOpen = true;
    for (const tier of ['unbanked', 'mobile_money', 'formal_bank']) {
      money.renderCashflowAndTaxView(cfWrap, {
        meta: {
          banking_tier: tier,
          payment_rail_tag: tier === 'formal_bank' ? 'SEPA' : 'standard',
          total_inflow: { minor_units: '650000', formatted: '€6,500', symbol: '€' },
          total_outflow: { minor_units: '410000', formatted: '€4,100', symbol: '€' },
          net_surplus: { minor_units: '240000', formatted: '€2,400', symbol: '€' },
          savings_rate_pct: 36.9,
          passive_coverage_pct: 21.4,
          dti_pct: 18.2,
          has_debt: true,
          runway_months: 6.1,
        },
        items: [
          { group: 'active_income', label: 'Salary', amount: { minor_units: '550000', formatted: '€5,500' } },
          { group: 'passive_income', label: 'Dividends', amount: { minor_units: '100000', formatted: '€1,000' } },
          { group: 'tax_and_statutory', label: 'Income Tax', amount: { minor_units: '-160000', formatted: '-€1,600' } },
          { group: 'housing', label: 'Rent', amount: { minor_units: '-140000', formatted: '-€1,400' } },
          { group: 'living', label: 'Groceries', amount: { minor_units: '-70000', formatted: '-€700' } },
          { group: 'debt_service', label: 'Student Loan', amount: { minor_units: '-40000', formatted: '-€400' } },
        ],
      }, {
        meta: {
          country_iso3: 'DEU',
          tax_regime: 'progressive',
          effective_pit_pct: 27.5,
          cap_gains_rate_pct: 26.4,
          ytd_realized_pnl: { formatted: '€1,200' },
          loss_carryforward: { formatted: '€450' },
        },
        items: [{ bracket: 'B1', range: '€0–€11,604', rate_pct: 0, taxable: { formatted: '€11,604' }, tax_due: { formatted: '€0' } }],
      }, onApply);
      assert.match(cfWrap.innerHTML, /cashflow-sankey-card/);
    }

    state.domainViews = { cashflow: { meta: { banking_tier: 'formal_bank', is_heir: true } } };
    money.renderBalanceAndLoansView(balWrap, {
      meta: {
        net_worth: { formatted: '€185,000' },
        total_assets: { formatted: '€215,000', minor_units: '21500000' },
        total_debt: { formatted: '€30,000', minor_units: '3000000' },
        credit_score: 748,
        can_sbloc: true,
        heloc_property_id: 5,
      },
      items: [
        { bucket: 'cash', label: 'Cash', value: { minor_units: '2500000', formatted: '€25,000' } },
        { bucket: 'equities', label: 'Equities', value: { minor_units: '19000000', formatted: '€190,000' } },
      ],
    }, {
      items: [
        { loan_id: 'ln1', loan_kind: 'mortgage', label: 'Home Mortgage', remaining: { formatted: '€30,000', minor_units: '3000000' }, annual_rate_pct: 3.8, monthly_payment: { formatted: '€400', minor_units: '40000' }, remaining_months: 84, can_refinance: true },
      ],
    }, onApply, () => {});
    assert.match(balWrap.innerHTML, /retail-banking-card/);

    for (const mode of ['borrow', 'repay']) {
      money.openCreditActionModal(mode, {
        loans: [{ loan_id: 'ln1', label: 'Home Mortgage', remaining: { formatted: '€30,000' } }],
        canSbloc: true,
        helocPropId: 5,
      }, onApply);
      assert.equal(dlgCredit.open, true);
      assert.ok(bodyCredit.innerHTML.length > 80);
    }

    const extHTML = money.renderExtendedMarketsSection({
      meta: { cds_count: 1, bonds_count: 1, private_equity_count: 1 },
      items: [
        { kind: 'cd', id: 'cd1', label: '12m CD', principal: { formatted: '€10,000' }, apy_pct: 4.2, months_left: 8 },
        { kind: 'bond', id: 'b1', label: '10Y Bund', face_value: { formatted: '€5,000' }, coupon_pct: 2.8, yield_pct: 3.1, held_units: 2 },
        { kind: 'private_equity', id: 'pe1', label: 'Seed Syndicate', nav: { formatted: '€25,000' }, committed: { formatted: '€20,000' } },
      ],
    }, onApply);
    assert.ok(extHTML.length > 60);
    const extRoot = makeEl('div');
    extRoot.innerHTML = extHTML;
    money.bindExtendedMarketsEvents(extRoot, onApply);

    const fireHTML = money.renderFIREPlannerEnhanced(
      {
        fi_number: { minor_units: '110000000', formatted: '€1,100,000' },
        jurisdictions: [{ country_name: 'Switzerland', effective_pit_rate: 0.22, effective_cgt_rate: 0.0, projected_fire_age: 48 }],
      },
      [
        { age: 36, net_worth: { minor_units: '18500000' } },
        { age: 42, net_worth: { minor_units: '58000000' } },
        { age: 50, net_worth: { minor_units: '125000000' } },
      ],
    );
    assert.match(fireHTML, /Switzerland/);
  }

  // 2. render_panels.js: timelines, diff, opportunities, schema form, save/load, processes, notifications
  getOrCreate('timelines-list', 'div');
  getOrCreate('timeline-diff-out', 'div');
  getOrCreate('opps-list', 'div');
  getOrCreate('cmd-schema-form', 'div');
  getOrCreate('shortcuts-body', 'div');
  getOrCreate('menu-resume-preview', 'div');
  getOrCreate('save-load-body', 'div');
  getOrCreate('btn-in-progress', 'button');
  getOrCreate('in-progress-count', 'span');
  getOrCreate('in-progress-list', 'div');
  getOrCreate('notif-list', 'div');
  getOrCreate('new-scenario-select', 'select');
  getOrCreate('set-theme', 'select');
  getOrCreate('set-currency', 'select');
  getOrCreate('set-price-basis', 'select');
  getOrCreate('set-units', 'select');
  getOrCreate('set-content-filter', 'select');
  getOrCreate('set-font-scale', 'select');
  getOrCreate('set-date-format', 'select');

  const tls = [
    { id: 'tl1', name: 'Main', character_name: 'Clara Becker', city: 'Berlin', country: 'Germany', year: 2056, month: 4, head_tick: 432, save_kind: 'manual' },
    { id: 'tl2', parent_id: 'tl1', name: 'Fork · Zurich', character_name: 'Clara Becker', city: 'Zurich', country: 'Switzerland', year: 2058, month: 1, head_tick: 453, save_kind: 'branch' },
  ];
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    panels.renderTimelines(tls, () => {});
    panels.renderTimelineDiff({
      left_label: 'Main',
      right_label: 'Fork',
      metrics: [{ metric: 'net_worth', left: '€185k', right: '€240k', delta: '+€55k' }],
      divergent_events: [{ tick: 440, text: 'Relocated to Zurich' }],
    });
    panels.renderOpportunities([
      { id: 'op1', kind: 'job_offer', title: { text: 'Lead Architect' }, expires_tick: 440, summary: { text: 'High salary role' } },
    ], { empty: 'None' }, () => {});
    panels.renderScenarioOptions([{ id: 'sc1', title: 'Zurich Baron', difficulty: 'hard' }]);
    panels.renderDynamicSettingsOptions();
    panels.renderShortcutsHelpModal();
    panels.renderCommandSchemaForm({
      type: 'invest_market',
      title: 'Trade Asset',
      fields: [
        { name: 'side', title: 'Side', type: 'string', enum: ['buy', 'sell'], default: 'buy' },
        { name: 'shares', title: 'Shares', type: 'integer', min: 1, max: 1000, default: 10 },
        { name: 'confirm', title: 'Confirm', type: 'boolean', default: true },
        { name: 'note', title: 'Note', type: 'string', default: '' },
      ],
    }, () => {});
    panels.renderMainMenu(tls, state.bundle);
    panels.renderSaveLoadModal(tls, 'tl1', { onLoad: () => {}, onFork: () => {}, onRename: () => {}, onDelete: () => {}, onExport: () => {} });
    panels.renderActiveProcesses([
      { id: 'pr1', kind: 'degree', title: 'MSc Computer Science', subtitle: 'TU Berlin', months_total: 24, months_elapsed: 16, months_remaining: 8, route_tab: 'life', cancellable: true, cancel_cmd: 'drop_degree' },
    ], { onJump: () => {}, onCancel: () => {} });
    panels.renderNotificationsDrawer([
      { id: 'n1', severity: 'info', text: 'Dividend Paid: +€340 credited', msg: 'Dividend Paid: +€340 credited', unread: true, date: '2056-04' },
      { id: 'n2', severity: 'warn', text: 'Checkup Reminder: Annual exam due', msg: 'Checkup Reminder: Annual exam due', unread: false, date: '2056-03' },
    ], 'all');
  }
  assert.match(getOrCreate('save-load-body').innerHTML, /Clara Becker/);
  assert.match(getOrCreate('cmd-schema-form').innerHTML, /Side/);
  assert.match(getOrCreate('in-progress-list').innerHTML, /MSc Computer Science/);
  assert.match(getOrCreate('notif-list').innerHTML, /Dividend Paid/);

  // 3. render_launch.js: studio preview + attribute summary + presets + pack manager
  getOrCreate('studio-name-preview', 'div');
  getOrCreate('studio-name-preview-ru', 'div');
  getOrCreate('studio-attr-summary', 'div');
  getOrCreate('studio-preset-select', 'select');
  getOrCreate('pack-manager-list', 'div');
  getOrCreate('launch-country', 'select').value = 'DEU';
  getOrCreate('launch-gender', 'select').value = 'female';
  getOrCreate('launch-first-name', 'input').value = 'Clara';
  getOrCreate('launch-last-name', 'input').value = 'Becker';
  for (const attr of ['health', 'intellect', 'charisma', 'looks', 'luck']) {
    getOrCreate(`studio-attr-${attr}`, 'input').value = '60';
  }
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    launch.renderStudioPreview({ country_name: 'Germany', surname_sample: 'Becker', female_sample: 'Clara' });
    launch.renderStudioAttributeSummary();
    launch.renderStudioPresetsSelect([{ id: 'p1', name: 'Berlin Founder' }]);
    launch.renderPackManagerCard({
      packs: [{ id: 'modern-2026', name: 'Modern 2026', version: '3.0.0', kind: 'scenario', active: true, builtin: true }],
    }, { onToggle: () => {}, onReload: () => {} });
  }
  assert.match(getOrCreate('shortcuts-body').innerHTML, /Space/);

  // 3b. renderLaunchModal across all 3 launch tabs (EN & RU)
  getOrCreate('launch-pane-random_birth', 'div');
  getOrCreate('launch-pane-custom_birth', 'div');
  getOrCreate('launch-pane-scenario', 'div');
  getOrCreate('launch-regions-list', 'div');
  getOrCreate('launch-city-count', 'span');
  getOrCreate('launch-cities-body', 'tbody');
  getOrCreate('launch-scenarios-list', 'div');
  getOrCreate('launch-weekly-card', 'div');
  getOrCreate('launch-recent-timelines', 'div');
  const catalog = {
    total_countries: 186,
    total_cities: 1116,
    regions: [
      { key: 'whole_world', label: 'Whole World', country_count: 186, city_count: 1116 },
      { key: 'europe', label: 'Europe', country_count: 44, city_count: 280 },
      { key: 'core_6', label: 'Legacy Core 6', country_count: 6, city_count: 6 },
    ],
    cities: [
      { city_id: 'modern:city:berlin', city_name: 'Berlin', country_name: 'Germany', country_iso3: 'DEU', median_formal_wage: { formatted: '€4,200' }, col_index: 1.05 },
      { city_id: 'modern:city:zurich', city_name: 'Zurich', country_name: 'Switzerland', country_iso3: 'CHE', median_formal_wage: { formatted: 'CHF 7,400' }, col_index: 1.55 },
    ],
    scenarios: [
      { id: 'zurich_property_baron', title: 'Zurich Property Baron', difficulty: 'hard', summary: 'Build a real estate portfolio in Zurich.', city_name: 'Zurich', country_iso3: 'CHE' },
    ],
  };
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const mode of ['random_birth', 'custom_birth', 'scenario']) {
      state.launchMode = mode;
      launch.renderLaunchModal(
        catalog,
        { packs: [{ id: 'modern-2026', name: 'Modern 2026', version: '3.0.0', kind: 'scenario', active: true }] },
        { id: 'wk1', title: 'Alpine Climb', seed: 99999, summary: 'Reach CHF 1M net worth.' },
        tls,
        { onStartRandom: () => {}, onStartCustom: () => {}, onStartScenario: () => {}, onStartWeekly: () => {}, onLoadTimeline: () => {} },
      );
    }
  }
  assert.doesNotMatch(getOrCreate('launch-regions-list').innerHTML, /core_6/);
  assert.match(getOrCreate('launch-cities-body').innerHTML, /Zurich/);
  assert.match(getOrCreate('launch-scenarios-list').innerHTML, /Zurich Property Baron/);

  // 4. render_profile.js: renderHealthView, renderLifestyleView & renderKinshipFamilyView (populated EN & RU)
  const healthWrap = makeEl('div');
  const lifeWrap = makeEl('div');
  const kinWrap = makeEl('div');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    prof.renderHealthView(healthWrap, {
      meta: {
        health: 82,
        stress: 38,
        mental_health: 78,
        sleep_hours: 7.2,
        fitness: 70,
        biological_age: 34.5,
        insurance_tier: 'private_gold',
        insurance_label: 'Private Gold',
        conditions: [{ id: 'c1', name: 'Seasonal Allergy', severity: 20, managed: true }],
        active_therapy: true,
        habits: [{ id: 'running', label: 'Running', active: true, streak_months: 8 }],
      },
      items: [{ id: 'checkup', label: 'Annual Checkup', cost_text: '€120', available: true }],
    }, {
      meta: { active_substances: [{ id: 'caffeine', label: 'Caffeine', level: 25 }] },
      items: [],
    }, onApply, { ageYears: 36, lang });
    assert.ok(healthWrap.innerHTML.length > 200);

    prof.renderLifestyleView(lifeWrap, {
      meta: {
        lifestyle_tier: 'comfortable',
        lifestyle_label: 'Comfortable',
        diet_tier: 'mediterranean',
        sanctuary_level: 2,
        rituals: [{ id: 'r1', label: 'Evening Walk', active: true }],
        wishes: [{ id: 'w1', label: 'Learn Piano', active: true }],
        hobbies: [{ id: 'h1', label: 'Photography', skill: 64, active: true }],
      },
      items: [],
    }, {
      items: [{ id: 'comfortable', label: 'Comfortable', monthly_cost: { formatted: '€1,800' }, active: true }],
    }, { items: [] }, onApply, { ageYears: 36, lang });
    assert.ok(lifeWrap.innerHTML.length > 200);

    for (const ftTab of ['tree', 'lineage']) {
      state.familyTreeTab = ftTab;
      prof.renderKinshipFamilyView(
        kinWrap,
        {
          meta: {
            actor_name: 'Clara Becker',
            actor_birth_year: 2020,
            ancestors: [
              { person_id: 1, name: 'Hans Becker', relation: 'father', generation: -1, birth_year: 1990, alive: true },
              { person_id: 2, name: 'Greta Becker', relation: 'mother', generation: -1, birth_year: 1992, alive: true },
              { person_id: 3, name: 'Otto Becker', relation: 'grandfather', generation: -2, birth_year: 1962, death_year: 2040, alive: false },
            ],
          },
          items: [
            { person_id: 10, name: 'Elena Rostova', relation: 'spouse', alive: true, age_years: 34 },
            { person_id: 20, name: 'Lukas Becker', relation: 'child', alive: true, age_years: 10 },
          ],
        },
        [
          { person_id: 10, name: 'Elena Rostova', relation: 'spouse', alive: true, age_years: 34, closeness: 90 },
          { person_id: 20, name: 'Lukas Becker', relation: 'child', alive: true, age_years: 10, closeness: 95 },
        ],
        {
          items: [
            { person_id: 20, name: 'Lukas Becker', age_years: 10, focus: 'academics', school_tier: 'private', extracurricular: 'robotics_coding', closeness: 95 },
          ],
        },
        {
          meta: { self_care_mode: 'home_aide' },
          items: [
            { person_id: 1, name: 'Hans Becker', age_years: 74, health: 62, care_mode: 'assisted', closeness: 84 },
          ],
        },
        {
          meta: { contraception_stance: 'active', fertility_pct: 68, can_try_conceive: true, can_adopt: true },
        },
        onApply,
        { ageYears: 66, lang },
      );
      assert.match(kinWrap.innerHTML, /Lukas Becker/);
      assert.match(kinWrap.innerHTML, /Hans Becker/);
    }
  }
});

test('desktop_chrome.js mounts window controls & syncs nativeTheme; renderLifeGroup covers education, housing, fame & benchmarks', async () => {
  const { getOrCreate, docEl } = installFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const chrome = await import('../../internal/webui/assets/js/desktop_chrome.js');
  const center = await import('../../internal/webui/assets/js/render_center.js');

  // 1. desktop_chrome.js
  const host = getOrCreate('topbar-win-controls', 'div');
  host.classList.add('hidden');
  let themeCb = null;
  const calls = [];
  window.birthseedDesktop = {
    platform: 'linux',
    openSaveFolder: () => calls.push('folder'),
    windowMinimize: () => calls.push('min'),
    windowToggleMaximize: () => calls.push('max'),
    windowClose: () => calls.push('close'),
    getNativeTheme: async () => 'dark',
    onNativeThemeChanged: (cb) => { themeCb = cb; },
  };
  state.theme = 'auto';
  chrome.mountDesktopChrome();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(docEl.classList.contains('is-electron-desktop'), true);
  assert.equal(state.electronNativeTheme, 'dark');
  assert.equal(host.children.length, 4);
  host.children.forEach((b) => b.click());
  assert.deepEqual(calls, ['folder', 'min', 'max', 'close']);
  if (themeCb) themeCb('light');
  assert.equal(state.electronNativeTheme, 'light');
  chrome.updateDesktopChromeLang('ru');
  delete window.birthseedDesktop;

  // 2. renderLifeGroup: education, housing, fame, benchmarks (EN & RU)
  const lifeEl = getOrCreate('life-content', 'div');
  state.bundle = { overview: { age_years: 28, country_iso3: 'DEU', city_name: 'Berlin' } };
  const applied = [];
  const onApply = (cmd, payload) => applied.push({ cmd, payload });

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const credTab of ['degrees', 'certs', 'courses']) {
      state.eduCredTab = credTab;
      center.renderLifeGroup('education', {
        education: {
          meta: {
            country_iso3: 'DEU',
            credit_score: 720,
            enrolled_program: { label: 'BSc Computer Science', months_left: 14, gpa: 3.7, progress_pct: 61 },
            earned_degrees: [{ tier: 'high_school', tier_label: 'High School', country_iso3: 'DEU' }],
            can_enroll: true,
          },
          items: [
            { kind: 'degree', tier: 'masters', label: 'Master of Science', months: 24, eligible: true, tuition_text: '€1,000' },
            { kind: 'certification', id: 'aws_sa', label: 'Cloud Architect', months: 4, cost_text: '€300', eligible: true },
            { kind: 'course', id: 'lang_de', label: 'German C1', months: 3, cost_text: '€200', eligible: true },
          ],
        },
      }, onApply, () => {}, { onOpenEduModal: () => calls.push('edu_modal') });
      assert.ok(lifeEl.innerHTML.length > 150);
    }

    center.renderLifeGroup('housing', {
      housing: {
        meta: {
          mode: 'rent',
          mode_label: 'Renting',
          rent_monthly: { formatted: '€1,350' },
          quality: 74,
          can_buy: true,
          can_self_build: true,
          self_build_stage: 2,
          homestead_enabled: true,
          re_cities: [{ city_id: '10', city_name: 'Berlin', country_iso3: 'DEU', is_local: true }],
        },
        items: [
          { kind: 'property', entity_id: 50, name: 'Kreuzberg Flat', property_class: 'apartment', city_name: 'Berlin', value: { formatted: '€320,000' }, equity: { formatted: '€110,000' }, monthly_rent_in: { formatted: '€1,400' }, rented_out: true },
          { kind: 'loan', entity_id: 51, name: 'Home Mortgage', remaining: { formatted: '€210,000' }, monthly_payment: { formatted: '€1,100' }, apr_pct: 3.9 },
        ],
      },
    }, onApply, () => {}, { onOpenPropModal: () => calls.push('prop_modal') });
    assert.match(lifeEl.innerHTML, /Kreuzberg Flat/);

    center.renderLifeGroup('fame', {
      fame: {
        meta: { fame_score: 64, reputation_score: 78, followers: 185000, brand_tier: 'National', active_discipline: 'esports', can_sponsor: true },
        items: [
          { group: 'discipline', id: 'music', label: 'Symphony / Music', level: 45, active: false },
          { group: 'discipline', id: 'sports', label: 'Pro Athletics', level: 72, active: true },
          { group: 'milestone', title: 'National Championship', year: 2048 },
        ],
      },
    }, onApply, () => {});
    assert.ok(lifeEl.innerHTML.length > 100);

    center.renderLifeGroup('benchmarks', {
      benchmarks: {
        country_iso3: 'DEU',
        age_years: 28,
        rows: [
          { metric_id: 'net_worth', label: 'Net Worth', value_text: '€185,000', cohort_pct: 78, country_pct: 72, global_pct: 91, summary_label: 'P72 DEU / P91 glb' },
          { metric_id: 'longevity', label: 'Bio-Age', value_text: '26.5y (-1.5y)', cohort_pct: 68, country_pct: 68, global_pct: 80, summary_label: 'P68 Bio-Age' },
        ],
      },
    }, onApply, () => {});
    assert.match(lifeEl.innerHTML, /P72 DEU/);
  }

  // 3. render_hud.js: renderVitalsModal (5 tabs, EN & RU) + renderRegimeBanner
  const hud = await import('../../internal/webui/assets/js/render_hud.js');
  getOrCreate('vitals-modal-body', 'div');
  getOrCreate('regime-banner', 'div');
  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    for (const vTab of ['overview', 'health', 'stress', 'bandwidth', 'resilience']) {
      state.vitalsTab = vTab;
      hud.renderVitalsModal({
        bars: [
          { id: 'health', value: 78, max: 100, contributors: [{ name: 'Exercise', delta: 4.2, direction: 'positive' }] },
          { id: 'stress', value: 64, max: 100, contributors: [{ name: 'Overwork', delta: 14.5, direction: 'negative' }] },
        ],
        bio_age: 29.2,
        bio_age_delta: 1.2,
        stress_equilibrium: 42,
        efficiency_mult: 0.94,
        resilience_score: 74,
        stress_drivers: [{ name: 'Overwork', delta: 14.5 }],
        bandwidth_items: [{ name: 'Career', value: 45 }, { name: 'Family', value: 25 }],
        coping_traits: [{ id: 'mindfulness', label: 'Mindfulness' }],
        relief_habituation: [{ channel: 'gaming', label: 'Gaming', effectiveness_pct: 65 }],
        conditions: [{ name: 'Insomnia', severity: 35 }],
      }, { age_years: 28, health: 78, stress: 64, bandwidth_used: 70, bandwidth_total: 100, full_name: 'Clara Becker', country_iso3: 'DEU' }, onApply);
      assert.ok(getOrCreate('vitals-modal-body').innerHTML.length > 80);
    }
    hud.renderRegimeBanner({
      overview: { age_years: 28, country_iso3: 'DEU', prison_months_left: 6, unemployed_months: 4, health: 22, stress: 88, debt_in_default: true },
    }, () => {});
  }
});

test('v3.1.0 Wave 2 ui_kit.js primitives & regression fixes (SYS-01, PT-40, PT-47, PT-48, PT-61, PT-62)', async () => {
  const { getOrCreate, docEl } = installFakeDOM();
  const kit = await import('../../internal/webui/assets/js/ui_kit.js');
  const hud = await import('../../internal/webui/assets/js/render_hud.js');
  const panels = await import('../../internal/webui/assets/js/render_panels.js');
  const { state } = await import('../../internal/webui/assets/js/state.js');

  // resolveText never produces [object Object]
  assert.equal(kit.resolveText({ key: 'k', text: 'Therapy' }), 'Therapy');
  assert.equal(kit.resolveText({ label: { text: 'Nested' } }), 'Nested');
  assert.equal(kit.resolveText({}, 'Fallback'), 'Fallback');
  assert.doesNotMatch(kit.resolveText({ unknown: 1 }, ''), /\[object Object\]/);

  // horizonBar & segmentedControl emit canonical .seg-btn.seg-active
  docEl.lang = 'ru';
  const hBar = kit.horizonBar('5y', null, { dataAttr: 'data-traj-horizon', includeInheritance: true });
  assert.match(hBar, /class="btn-seg horizon-bar"/);
  assert.match(hBar, /data-traj-horizon="5y"/);
  assert.match(hBar, /seg-btn seg-active/);
  assert.match(hBar, /С наследства/);
  docEl.lang = 'en';

  // lockedAction & gatedActionButton visibility rules (PT-40)
  const availMap = new Map([
    ['blocked_cmd', { available: false, status: 'age_locked' }],
    ['prereq_cmd', { available: false, status: 'prereq' }],
    ['cash_cmd', { available: false, status: 'need_cash', lock_reason: 'Need $5,000' }],
    ['ready_cmd', { available: true, status: 'available' }],
  ]);
  assert.equal(kit.gatedActionButton({ cmd: 'blocked_cmd', label: 'Hidden', availabilityMap: availMap }), '');
  assert.equal(kit.gatedActionButton({ cmd: 'prereq_cmd', label: 'Hidden', availabilityMap: availMap }), '');
  const lockedHtml = kit.gatedActionButton({ cmd: 'cash_cmd', label: 'Buy Car', availabilityMap: availMap, compact: true });
  assert.match(lockedHtml, /disabled/);
  assert.match(lockedHtml, /cmd-locked/);
  assert.match(lockedHtml, /Need \$5,000/);
  const readyHtml = kit.gatedActionButton({ cmd: 'ready_cmd', label: 'Apply', availabilityMap: availMap, primary: true });
  assert.match(readyHtml, /cmd-primary/);
  assert.doesNotMatch(readyHtml, /disabled/);

  // confirmDialog accepts body alias & infoPopover accepts { title, what, why }
  const dlg = getOrCreate('dlg-confirm', 'dialog');
  getOrCreate('dlg-confirm-title', 'strong');
  const bodyEl = getOrCreate('dlg-confirm-body', 'p');
  const okBtn = getOrCreate('btn-confirm-ok', 'button');
  getOrCreate('btn-confirm-cancel', 'button');
  getOrCreate('btn-confirm-cancel-x', 'button');
  const p = kit.confirmDialog({ title: 'Sell', body: 'Sell all equity holdings?' });
  assert.equal(bodyEl.textContent, 'Sell all equity holdings?');
  okBtn.click();
  assert.equal(await p, true);
  assert.equal(dlg.open, false);

  const tipHtml = kit.infoPopover({ title: 'Pension', what: 'Monthly benefit', why: 'Work longer' });
  assert.match(tipHtml, /data-tip-title="Pension"/);
  assert.match(tipHtml, /data-tip-improve="Work longer"/);

  // PT-61: Vitals Resilience tab unwraps LocalizedText objects without [object Object] or fake 100%, hides focus_recover
  const vitBody = getOrCreate('vitals-modal-body', 'div');
  state.lang = 'ru';
  state.vitalsTab = 'resilience';
  hud.renderVitalsModal({
    bars: [{ id: 'health', value: 98, max: 100 }, { id: 'stress', value: 22, max: 100 }],
    resilience_score: 82,
    coping_traits: [{ label: { key: 'coping.stoic', text: 'Стойкость' }, value_text: '-10%' }],
    relief_habituation: [{ label: { key: 'hab.rest', text: 'Отдых' }, value_text: '85%' }],
    remediations: [{ action_id: 'focus_recover', command_type: 'set_focus', available: true, urgent: false, label: 'Отдых' }],
  }, { health: 98, stress: 22 }, () => {});
  assert.doesNotMatch(vitBody.innerHTML, /\[object Object\]/);
  assert.match(vitBody.innerHTML, /Стойкость/);
  assert.match(vitBody.innerHTML, /85%/);
  assert.doesNotMatch(vitBody.innerHTML, /Доступные действия по восстановлению/);

  // PT-47: Notifications drawer hides Clear & filter pills when empty
  const notifList = getOrCreate('notif-list', 'div');
  const clearBtn = getOrCreate('btn-notif-clear', 'button');
  const filterRow = getOrCreate('notif-filter-row', 'div');
  panels.renderNotificationsDrawer([], 'all');
  assert.equal(clearBtn.classList.contains('hidden'), true);
  assert.equal(filterRow.classList.contains('hidden'), true);
  panels.renderNotificationsDrawer([{ id: '1', severity: 'milestone', message: 'Graduated', date: '2040-06', read: false }], 'all');
  assert.equal(clearBtn.classList.contains('hidden'), false);
  assert.equal(filterRow.classList.contains('hidden'), false);
  assert.match(notifList.innerHTML, /sev-milestone/);
  assert.match(notifList.innerHTML, /Graduated/);

  // PT-48: Sparkline delta computes strictly over 24-tick horizon and includes explicit period label
  state.bundle = { overview: { age_years: 30, net_worth_reserve: { symbol: '€', minor_units: '2000000' } } };
  state.historyPts = [
    { tick: 10, date: '2050-01', nw: 100000 },
    { tick: 100, date: '2057-07', nw: 1500000 },
    { tick: 124, date: '2059-07', nw: 2000000 },
  ];
  const deltaBadge = getOrCreate('cf-delta-badge', 'span');
  getOrCreate('svg-chart-wrap', 'div');
  hud.renderTrajectorySVG();
  assert.match(deltaBadge.textContent, /За 24м:/);
  // Multi-million 24m delta compacts cleanly so #cf-delta-badge never crowds Chart link in left sidebar.
  state.historyPts = [
    { tick: 100, date: '2057-07', nw: 100000000 },
    { tick: 124, date: '2059-07', nw: 1320000000 },
  ];
  hud.renderTrajectorySVG();
  assert.match(deltaBadge.textContent, /За 24м:.*млн/);
  state.lang = 'en';
});
