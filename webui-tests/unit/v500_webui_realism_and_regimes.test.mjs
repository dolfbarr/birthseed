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
    const clsMatches = [...rest.matchAll(/\.([a-zA-Z0-9_-]+)/g)];
    for (const cm of clsMatches) {
      if (!el.classList.contains(cm[1])) return false;
      rest = rest.replace(cm[0], '');
    }
    const attrMatches = [...rest.matchAll(/\[([a-zA-Z0-9_-]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]/g)];
    for (const am of attrMatches) {
      const k = am[1].toLowerCase();
      const expected = am[2] !== undefined ? am[2] : am[3] !== undefined ? am[3] : am[4];
      if (k === 'open') {
        if (!el.open) return false;
        continue;
      }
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
      dataset: {},
      style: { setProperty() {} },
      children,
      parentNode: null,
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
      click() {
        if (el.disabled) return;
        for (const fn of (listeners.get('click') || [])) fn({ target: el, currentTarget: el, preventDefault() {}, stopPropagation() {} });
      },
      dispatchEvent(evObj) {
        const name = typeof evObj === 'string' ? evObj : evObj.type;
        for (const fn of (listeners.get(name) || [])) fn({ target: el, currentTarget: el, preventDefault() {}, stopPropagation() {} });
      },
      appendChild(child) {
        child.parentNode = el;
        children.push(child);
        if (child.id) docMap.set(child.id, child);
        return child;
      },
      showModal() { el.open = true; },
      close() { el.open = false; },
      focus() {},
      get textContent() { return _textContent || _innerHTML.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim(); },
      set textContent(v) { _textContent = String(v ?? ''); },
      get innerHTML() { return _innerHTML; },
      set innerHTML(v) {
        _innerHTML = String(v ?? '');
        parsedNodes.length = 0;
        const tagRe = /<(button|input|select|option|div|span|article|dialog|table|tr|td|th|label|form|p|h[1-6]|details|summary)\b([^>]*)>/gi;
        let m;
        let activeSelect = null;
        while ((m = tagRe.exec(_innerHTML)) !== null) {
          const nodeTag = m[1].toLowerCase();
          const { attrs: aMap, dataset } = parseAttrs(m[2]);
          const node = makeEl(nodeTag, aMap.get('id') || '');
          for (const [ak, av] of aMap.entries()) {
            node.setAttribute(ak, av);
          }
          Object.assign(node.dataset, dataset);
          if (aMap.has('checked')) node.checked = true;
          if (aMap.has('disabled')) node.disabled = true;
          if (nodeTag === 'select') {
            activeSelect = node;
            node._options = [];
          } else if (nodeTag === 'option' && activeSelect) {
            activeSelect._options.push(node);
            if (!activeSelect.value || aMap.has('selected')) {
              activeSelect.value = aMap.get('value') ?? '';
            }
          }
          parsedNodes.push(node);
          if (node.id) docMap.set(node.id, node);
        }
      },
      querySelectorAll(sel) {
        const out = [];
        const walk = (n) => {
          for (const ch of n.children) {
            if (matchesSelector(ch, sel)) out.push(ch);
            walk(ch);
          }
        };
        walk(el);
        for (const pn of parsedNodes) {
          if (matchesSelector(pn, sel) && !out.includes(pn)) out.push(pn);
        }
        return out;
      },
      querySelector(sel) { return el.querySelectorAll(sel)[0] || null; },
    };
    if (id) docMap.set(id, el);
    return el;
  }

  const body = makeEl('body', '__body');
  const document = {
    body,
    documentElement: makeEl('html', '__html'),
    createElement(tag) { return makeEl(tag); },
    getElementById(id) { return docMap.get(id) || null; },
    querySelector(sel) { return body.querySelector(sel); },
    querySelectorAll(sel) { return body.querySelectorAll(sel); },
    addEventListener() {},
  };

  class MockHTMLDialogElement {}

  return {
    document,
    makeEl,
    install() {
      globalThis.document = document;
      globalThis.window = { matchMedia: () => ({ matches: false, addEventListener() {} }), addEventListener() {} };
      globalThis.HTMLDialogElement = MockHTMLDialogElement;
    },
  };
}

test('v5.0.0: openJobSearchPrefsModal emits canonical Go RemotePref enums (onsite/domestic/regional/global)', async () => {
  const dom = createMockDom();
  dom.install();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { openJobSearchPrefsModal } = await import('../../internal/webui/assets/js/panels/life_career_modals.js');
  state.lang = 'en';

  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return { applied: true }; };

  openJobSearchPrefsModal(false, onApply);
  const dlg = dom.document.getElementById('dlg-job-search-prefs');
  assert.ok(dlg && dlg.open, 'job search prefs dialog should open');
  const remSel = dom.document.getElementById('js-remote-pref');
  const optVals = remSel._options.map((o) => o.value);
  assert.deepEqual(optVals, ['', 'onsite', 'domestic', 'regional', 'global']);
  assert.ok(!optVals.includes('hybrid') && !optVals.includes('remote_only'));

  remSel.value = 'global';
  const brSel = dom.document.getElementById('js-target-branch');
  brSel.value = 'ic';
  dom.document.getElementById('dlg-job-search-prefs-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.length, 1);
  assert.equal(calls[0].cmd, 'toggle_job_search');
  assert.deepEqual(calls[0].payload, { active: true, not_seeking_job: false, remote_pref: 'global', target_branch: 'ic' });
});

test('v5.0.0: Career FTE schedule, Discrimination Claim, Underground Study & Student Loan Plan', async () => {
  const dom = createMockDom();
  dom.install();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifeCareerSection, renderLifeEducationSection } = await import('../../internal/webui/assets/js/panels/life_career_edu.js');

  state.lang = 'en';
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return { applied: true }; };

  // 1. Career: set_work_schedule segmented control + file_discrimination_claim modal
  const careerEl = dom.makeEl('div', 'life-career-root');
  dom.document.body.appendChild(careerEl);
  const ovCareer = { work_fte_pct: 80, age_years: 30 };
  renderLifeCareerSection({
    el: careerEl,
    ru: false,
    ov: ovCareer,
    age: 30,
    data: { meta: { employed: true, career_name: 'Engineer', salary_text: '$8,000', education: 75, credit_score: 720 } },
    items: [],
    loadWord: 'Load',
    views: {},
    onApply,
  });
  assert.match(careerEl.innerHTML, /80%/);
  const fte60Btn = careerEl.querySelector('[data-work-fte="60"]');
  assert.ok(fte60Btn, '60% FTE button should render when employed');
  fte60Btn.click();
  assert.equal(calls.at(-1).cmd, 'set_work_schedule');
  assert.deepEqual(calls.at(-1).payload, { fte_pct: 60 });

  const discBtn = careerEl.querySelector('#btn-file-disc-claim');
  assert.ok(discBtn, 'Discrimination claim button should render');
  discBtn.click();
  const discAxis = dom.document.getElementById('v500-disc-axis');
  const discDom = dom.document.getElementById('v500-disc-domain');
  const discCounsel = dom.document.getElementById('v500-disc-counsel');
  discAxis.value = 'ageism';
  discDom.value = 'credit';
  discCounsel.checked = true;
  dom.document.getElementById('dlg-v500-disc-claim-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'file_discrimination_claim');
  assert.deepEqual(calls.at(-1).payload, { axis: 'ageism', target_domain: 'credit', retain_counsel: true });

  // 2. Education: underground_study (age 13 school view + age 18 adult view) & set_student_loan_plan
  const eduMinorEl = dom.makeEl('div', 'life-edu-minor');
  dom.document.body.appendChild(eduMinorEl);
  renderLifeEducationSection({
    el: eduMinorEl,
    ru: false,
    ov: { female_edu_banned: true, underground_study_count: 2 },
    age: 13,
    vis: {},
    data: { meta: {} },
    items: [],
    views: {},
    onApply,
    extraHandlers: {},
  });
  assert.ok(eduMinorEl.querySelector('#btn-underground-study'), 'underground study button should render at age 13 under ban');

  const eduEl = dom.makeEl('div', 'life-edu-adult');
  dom.document.body.appendChild(eduEl);
  renderLifeEducationSection({
    el: eduEl,
    ru: true,
    ov: { female_edu_banned: true, underground_study_count: 4, student_loan_plan: 'idr_10pct', pslf_months: 48 },
    age: 22,
    vis: {},
    data: { meta: {} },
    items: [],
    views: {},
    onApply,
    extraHandlers: {},
  });
  assert.match(eduEl.innerHTML, /PSLF 48\/120/);
  eduEl.querySelector('#btn-underground-study').click();
  dom.document.getElementById('v500-study-channel').value = 'foreign_correspondence';
  dom.document.getElementById('dlg-v500-underground-study-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'underground_study');
  assert.deepEqual(calls.at(-1).payload, { channel: 'foreign_correspondence' });

  eduEl.querySelector('#btn-student-loan-plan').click();
  dom.document.getElementById('v500-loan-plan').value = 'pslf_public';
  dom.document.getElementById('dlg-v500-student-loan-plan-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'set_student_loan_plan');
  assert.deepEqual(calls.at(-1).payload, { plan: 'pslf_public' });
});

test('v5.0.0: Health Coverage (COBRA/ACA), Public Housing Queue, FX Mortgage & Frozen Deposit + 7 FX currencies', async () => {
  const dom = createMockDom();
  dom.install();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderHealthView } = await import('../../internal/webui/assets/js/panels/profile_health.js');
  const { renderLifeGroup } = await import('../../internal/webui/assets/js/panels/life_group.js');
  const { openPropertyBuyModal } = await import('../../internal/webui/assets/js/panels/life_edu_property_modals.js');
  const { renderBalanceAndLoansView } = await import('../../internal/webui/assets/js/render_money.js');

  state.lang = 'en';
  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return { applied: true }; };

  // 1. Health coverage (COBRA / ACA / Uninsured)
  state.bundle = {
    overview: {
      age_years: 34,
      country_iso3: 'USA',
      cobra_coverage_kind: 'cobra',
      cobra_months_left: 14,
      public_housing_queue: 'sgp_hdb_bto',
      public_housing_ticks: 7,
      national_regime_flags: ['sgp_hdb_bto'],
      frozen_deposit_local: { minor_units: '500000', formatted: '$5,000', resource: 'usd' },
    },
    ui_visibility: {},
  };
  const healthEl = dom.makeEl('div', 'health-root');
  dom.document.body.appendChild(healthEl);
  renderHealthView(healthEl, { meta: { age_years: 34, health: 88 } }, { meta: { healthcare_regime: 'MEP' }, items: [] }, onApply, { lang: 'en' });
  assert.match(healthEl.innerHTML, /COBRA: 14m/);
  healthEl.querySelector('#btn-manage-health-coverage').click();
  dom.document.getElementById('v500-health-plan-kind').value = 'aca_marketplace';
  dom.document.getElementById('dlg-v500-health-coverage-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'manage_health_coverage');
  assert.deepEqual(calls.at(-1).payload, { plan_kind: 'aca_marketplace' });

  // 2. Public Housing Queue in life_group housing
  const lifeEl = dom.makeEl('div', 'life-content');
  dom.document.body.appendChild(lifeEl);
  renderLifeGroup('housing', { housing: { meta: { mode_id: 'rent', tier_id: 'studio', housing_mode: 'Rent', tier: 'Studio' }, items: [] } }, onApply);
  assert.match(lifeEl.innerHTML, /7m/);
  lifeEl.querySelector('#btn-public-housing-queue').click();
  dom.document.getElementById('v500-housing-scheme').value = 'sgp_hdb_bto';
  dom.document.getElementById('dlg-v500-public-housing-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'apply_public_housing_queue');
  assert.deepEqual(calls.at(-1).payload, { scheme: 'sgp_hdb_bto' });

  // 3. FX Mortgage selector + revaluation warning in openPropertyBuyModal
  const propDlg = dom.makeEl('dialog', 'dlg-property-buy');
  const propBody = dom.makeEl('div', 'property-buy-modal-body');
  const propFoot = dom.makeEl('div', 'property-buy-modal-foot');
  dom.document.body.appendChild(propDlg);
  propDlg.appendChild(propBody);
  propDlg.appendChild(propFoot);
  openPropertyBuyModal(
    { re_cities: [{ city_id: '10', city_def_id: 'modern:city:warsaw', city_name: 'Warsaw', country_iso3: 'POL', is_local: true }] },
    {
      meta: { city_id: 10, city_def_id: 'modern:city:warsaw', purchase_price_minor: 30000000, purchase_price_text: '$300,000', annual_rate_pct: 5.5 },
      items: [{ down_pct: 20, down_payment_minor: 6000000, down_payment_text: '$60,000', monthly_payment_text: '$1,360', valid: true }],
    },
    onApply,
  );
  const fxSel = dom.document.getElementById('pq-fx-select');
  assert.deepEqual(fxSel._options.map((o) => o.value), ['', 'usd', 'eur', 'chf', 'gbp', 'jpy', 'sgd', 'cny']);
  fxSel.value = 'chf';
  fxSel.dispatchEvent('change');
  assert.equal(dom.document.getElementById('pq-fx-warn').classList.contains('hidden'), false);
  propBody.querySelector('[data-mort-down]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'take_mortgage');
  assert.equal(calls.at(-1).payload.fx_currency, 'chf');

  // 4. Retail banking: all 7 FX currencies in swap_retail_fx + withdraw_frozen_deposit when frozen > 0
  const moneyEl = dom.makeEl('div', 'money-balance-root');
  dom.document.body.appendChild(moneyEl);
  renderBalanceAndLoansView(
    moneyEl,
    { meta: { net_worth: { formatted: '$50,000' }, total_assets: { formatted: '$50,000' }, total_debt: { formatted: '$0' }, credit_score: 710 }, items: [] },
    { meta: {}, items: [] },
    onApply,
    { cashflowMeta: { banking_tier: 'formal_bank' } },
  );
  const fxSwapBtn = moneyEl.querySelector('[data-bank-cmd="swap_retail_fx"]');
  assert.ok(fxSwapBtn, 'swap_retail_fx button should render');
  fxSwapBtn.click();
  const fxTarget = dom.document.getElementById('fx-modal-target');
  assert.deepEqual(fxTarget._options.map((o) => o.value), ['USD', 'EUR', 'CHF', 'GBP', 'JPY', 'SGD', 'CNY']);

  const frozenBtn = moneyEl.querySelector('[data-bank-cmd="withdraw_frozen_deposit"]');
  assert.ok(frozenBtn, 'withdraw_frozen_deposit button should render when frozen_deposit_local > 0');
  frozenBtn.click();
  dom.document.getElementById('dlg-v500-frozen-deposit-submit').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'withdraw_frozen_deposit');
  assert.deepEqual(calls.at(-1).payload, { amount_local: 500000, accept_haircut: true });
});

test('v5.0.0: World/Identity WBL/SIGI/Guardianship badges, Hukou Points & Migration EAD/Hague consent', async () => {
  const dom = createMockDom();
  dom.install();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderProfileIdentityView } = await import('../../internal/webui/assets/js/panels/profile_identity.js');
  const { renderWorldGroup } = await import('../../internal/webui/assets/js/panels/world_group.js');
  const { openRelocateCountryModal } = await import('../../internal/webui/assets/js/panels/world_modals.js');
  const {
    openDiscriminationClaimModal,
    openUndergroundStudyModal,
    openStudentLoanPlanModal,
    openHealthCoverageModal,
    openPublicHousingQueueModal,
    openWithdrawFrozenDepositModal,
  } = await import('../../internal/webui/assets/js/panels/v500_modals.js');

  state.lang = 'en';
  state.mapOverlay = 'gdp';
  state.atlasView = 'map';
  state.mapSelectedIso = 'CHN';
  state.bundle = {
    overview: {
      age_years: 28,
      country_iso3: 'CHN',
      wbl_score: 78,
      sigi_score: 26,
      guardianship_active: true,
      trailing_spouse_ead: false,
      hague_consent_obtained: false,
      national_regime_flags: ['hukou_points', 'chn_presale_escrow'],
    },
    ui_visibility: {},
  };

  const calls = [];
  const onApply = async (cmd, payload) => { calls.push({ cmd, payload }); return { applied: true }; };

  // 1. Identity view: WBL/SIGI/Guardianship pills + Apply Hukou Points
  const profEl = dom.makeEl('div', 'prof-root');
  dom.document.body.appendChild(profEl);
  renderProfileIdentityView(profEl, { meta: { age_years: 28, innate: {}, passports: ['CHN'], host_law: {} }, items: [] }, onApply);
  assert.match(profEl.innerHTML, /WBL: 78\/100/);
  assert.match(profEl.innerHTML, /SIGI: 26/);
  assert.match(profEl.innerHTML, /Guardianship Active/);
  profEl.querySelector('[data-apply-hukou="1"]').click();
  assert.equal(calls.at(-1).cmd, 'apply_hukou_points');

  // 2. World group: passport strip Hukou button + own-country WBL/SIGI badges
  const worldEl = dom.makeEl('div', 'world-content');
  dom.document.body.appendChild(worldEl);
  renderWorldGroup(
    'map',
    [{ iso3: 'CHN', country_name: 'China', region: 'east_asia', gdp_per_capita_usd: 13000, stability: 72, active: true, cities_count: 8 }],
    {},
    onApply,
  );
  assert.match(worldEl.innerHTML, /WBL: 78\/100/);
  worldEl.querySelector('[data-apply-hukou="1"]').click();
  assert.equal(calls.at(-1).cmd, 'apply_hukou_points');

  // 3. Relocation modal: Trailing-Spouse EAD + Hague Consent
  const relDlg = dom.makeEl('dialog', 'dlg-relocate-country');
  const relBody = dom.makeEl('div', 'relocate-country-modal-body');
  const relFoot = dom.makeEl('div', 'relocate-country-modal-foot');
  dom.document.body.appendChild(relDlg);
  relDlg.appendChild(relBody);
  relDlg.appendChild(relFoot);
  openRelocateCountryModal({ iso3: 'CAN', country_name: 'Canada', cities: [{ def_id: 'modern:city:toronto', name: 'Toronto' }] }, { meta: {}, items: [] }, onApply);
  assert.match(relBody.innerHTML, /Spouse EAD/);
  assert.match(relBody.innerHTML, /Hague Consent/);
  relBody.querySelector('[data-rel-v500="request_spouse_ead"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'request_spouse_ead');
  relBody.querySelector('[data-rel-v500="request_hague_consent"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(calls.at(-1).cmd, 'request_hague_consent');
  assert.deepEqual(calls.at(-1).payload, { target_iso3: 'CAN' });

  // 4. Fallback paths when HTMLDialogElement is unavailable (ensures >=90% V8 line coverage on v500_modals.js)
  const savedDialog = globalThis.HTMLDialogElement;
  globalThis.HTMLDialogElement = undefined;
  try {
    const ovFb = { country_iso3: 'DEU', enrolled_study_mode: 'full_time', frozen_deposit_local: { minor_units: '120000' } };
    openDiscriminationClaimModal(true, onApply);
    openUndergroundStudyModal(ovFb, true, onApply);
    openStudentLoanPlanModal(ovFb, true, onApply);
    openHealthCoverageModal(ovFb, true, onApply);
    openPublicHousingQueueModal(ovFb, true, onApply);
    openWithdrawFrozenDepositModal(ovFb, true, onApply);
  } finally {
    globalThis.HTMLDialogElement = savedDialog;
  }
  assert.ok(calls.some((c) => c.cmd === 'withdraw_frozen_deposit' && c.payload.amount_local === 120000));
});
