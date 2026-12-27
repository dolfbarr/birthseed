/* Wave 3A Unit Tests: Life & Money Display-First Modals, Deep Gating, Medical-Only Subscriptions & ui_kit Reuse */

import test from 'node:test';
import assert from 'node:assert/strict';

function createRichFakeDOM() {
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
      dataset: {},
      style: { setProperty() {} },
      children: [],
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
        node.children.push(c);
        if (c && c.id) byId.set(c.id, c);
        return c;
      },
      showModal: () => { node.open = true; },
      close: () => { node.open = false; },
      focus: () => {},
      setSelectionRange: () => {},
      addEventListener: (ev, fn) => {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      dispatchEvent: (ev) => {
        const type = typeof ev === 'string' ? ev : ev.type;
        const payload = typeof ev === 'string' ? { type, target: node, currentTarget: node, preventDefault() {}, stopPropagation() {} } : ev;
        for (const fn of (listeners.get(type) || [])) fn(payload);
      },
      click: () => node.dispatchEvent('click'),
      querySelectorAll: (sel) => {
        const parsed = node._parsed || [];
        if (sel.startsWith('#')) {
          const targetId = sel.slice(1);
          const hit = parsed.find((el) => el.id === targetId) || byId.get(targetId);
          return hit ? [hit] : [];
        }
        const radioChecked = sel.match(/^input\[name="([^"]+)"\]:checked$/);
        if (radioChecked) {
          return parsed.filter((el) => el.tagName === 'INPUT' && el.getAttribute('name') === radioChecked[1] && el.checked);
        }
        const attrMatch = sel.match(/^\[([a-z0-9-]+)(?:="([^"]*)")?\]$/i);
        if (attrMatch) {
          const attrName = attrMatch[1];
          const attrVal = attrMatch[2];
          return parsed.filter((el) => el._rawAttrs && el._rawAttrs.has(attrName) && (attrVal === undefined || el._rawAttrs.get(attrName) === attrVal));
        }
        return [];
      },
      querySelector: (sel) => node.querySelectorAll(sel)[0] || null,
      get innerHTML() { return _html; },
      set innerHTML(v) {
        _html = String(v || '');
        const parsed = [];
        const re = /<(button|select|input|textarea|div|span|strong)\b([^>]*)>/gi;
        let m;
        while ((m = re.exec(_html)) !== null) {
          const tname = m[1].toLowerCase();
          const raw = m[2];
          const el = makeNode(tname);
          el._rawAttrs = new Map();
          for (const am of raw.matchAll(/([a-z0-9-]+)="([^"]*)"/gi)) {
            el._rawAttrs.set(am[1], am[2]);
            el.setAttribute(am[1], am[2]);
            if (am[1] === 'id') {
              el.id = am[2];
              byId.set(el.id, el);
            }
            if (am[1] === 'value') el.value = am[2];
            if (am[1].startsWith('data-')) {
              const camel = am[1].slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
              el.dataset[camel] = am[2];
            }
          }
          if (/\bchecked\b/i.test(raw)) el.checked = true;
          if (/\bdisabled\b/i.test(raw)) el.disabled = true;
          if (tname === 'select') {
            const closeIdx = _html.indexOf('</select>', m.index);
            if (closeIdx > m.index) {
              const inner = _html.slice(m.index, closeIdx);
              const selOpt = inner.match(/<option[^>]*value="([^"]*)"[^>]*selected/i) || inner.match(/<option[^>]*value="([^"]*)"/i);
              if (selOpt) el.value = selOpt[1];
            }
          }
          parsed.push(el);
        }
        node._parsed = parsed;
      },
      get textContent() { return _text; },
      set textContent(v) { _text = String(v || ''); },
    };
    if (id) byId.set(id, node);
    return node;
  };

  const docEl = makeNode('html');
  docEl.lang = 'ru';
  const body = makeNode('body');
  globalThis.HTMLDialogElement = function HTMLDialogElement() {};
  globalThis.document = {
    documentElement: docEl,
    body,
    createElement: (tag) => makeNode(tag),
    getElementById: (id) => byId.get(id) || null,
    querySelector: (sel) => (sel.startsWith('#') ? (byId.get(sel.slice(1)) || null) : null),
    querySelectorAll: () => [],
  };
  return { byId, body, docEl, makeNode };
}

function assertZeroInlineMutationControls(html, contextLabel) {
  const re = /<(select|input|textarea)\b([^>]*)>/gi;
  const leaks = [];
  let m;
  while ((m = re.exec(html)) !== null) {
    const attrs = m[2] || '';
    if (!/data-filter-control="true"/i.test(attrs)) {
      leaks.push(`<${m[1]}${attrs}>`);
    }
  }
  assert.deepEqual(leaks, [], `${contextLabel}: found inline mutation form controls outside <dialog>: ${leaks.join(', ')}`);
}

function assertZeroBannedStrings(html, contextLabel) {
  assert.doesNotMatch(html, /\[object Object\]/, `${contextLabel}: leaked [object Object]`);
  assert.doesNotMatch(html, /[★✎💎✓🔒⚖]/, `${contextLabel}: leaked Unicode dingbat`);
  assert.doesNotMatch(html, /Древо \(SVG\)|>ISO3<|\bSimLOD\b|\bDTO\b|\bSFC\b/, `${contextLabel}: leaked dev jargon`);
  assert.doesNotMatch(html, /\[Нужно:|\[Недоступно\]|\[Разрешено\]/, `${contextLabel}: leaked raw TUI brackets`);
}

const M = (minor, sym = '€') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

test('Wave 3A Profile: Display-First Reflection modal, Religion change_belief modal (convert + disaffiliate) & infoPopover traits/hobbies', async () => {
  const { byId, makeNode } = createRichFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderProfileIdentityView } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'ru';
  state.actionsHubData = null;
  const applied = [];
  let savedChoices = null;
  const wrap = makeNode('div', 'life-content');

  renderProfileIdentityView(
    wrap,
    {
      meta: {
        age_years: 24,
        bio_sex_id: 'female',
        gender_id: 'woman',
        orientation_id: 'heteroromantic',
        belief_summary: 'Православие · Культурная традиция',
        religion_label: 'Православие',
        heritage_inline: 'Болгария',
        traits: ['Любознательная', { text: 'Упорная' }],
        congenital_traits: [{ label: 'Близорукость' }],
        hobbies: [{ id: 'chess', label: 'Шахматы', tier: 'Клуб', skill: 42 }],
        passports: ['BGR'],
        tax_residency_iso3: 'BGR',
      },
      items: [{ kind: 'language', name: 'Болгарский', cefr: 'C2', is_native: true }],
    },
    (cmd, p) => applied.push({ cmd, p }),
    () => {},
    {
      lang: 'ru',
      typology: { archetype_code: 'GBKC', archetype_name: 'Путник', axes: [10, 20, -10, 30], axis_rows: [] },
      aspiration_pairs: { pairs: [{ prompt: 'Корни или путь?', left_label: 'Корни', right_label: 'Путь' }] },
      onSaveAspiration: (ch) => { savedChoices = ch; },
    },
  );

  // Zero inline mutation controls (reflection radio inputs live inside modal!)
  assertZeroInlineMutationControls(wrap.innerHTML, 'Profile');
  assertZeroBannedStrings(wrap.innerHTML, 'Profile');
  assert.match(wrap.innerHTML, /btn-open-belief-modal/);
  assert.match(wrap.innerHTML, /btn-open-bt-reflection/);
  assert.match(wrap.innerHTML, /tip-btn/);
  assert.match(wrap.innerHTML, /Упорная/);
  assert.match(wrap.innerHTML, /Близорукость/);

  // Open Religion/Belief modal -> disaffiliate (become secular; UX-P0-11 async confirmDialog gate)
  wrap.querySelector('[data-open-belief]').click();
  const beliefDlg = byId.get('dlg-belief');
  assert.equal(beliefDlg.open, true);
  const beliefBody = byId.get('dlg-belief-body');
  beliefBody.querySelector('[data-belief-mode="disaffiliate"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.equal(beliefDlg.open, false);
  assert.deepEqual(applied[0], { cmd: 'change_belief', p: { mode: 'disaffiliate' } });

  // Open Religion/Belief modal -> convert to Buddhist
  wrap.querySelector('[data-open-belief]').click();
  const relSel = beliefBody.querySelector('#belief-target-sel');
  relSel.value = 'buddhist';
  beliefBody.querySelector('#btn-belief-convert').click();
  assert.deepEqual(applied[1], { cmd: 'change_belief', p: { mode: 'convert', target_religion: 'buddhist' } });

  // Open Aspiration Reflection modal -> save choices
  wrap.querySelector('#btn-open-bt-reflection').click();
  const btDlg = byId.get('dlg-aspiration-reflection');
  assert.equal(btDlg.open, true);
  byId.get('dlg-aspiration-reflection-body').querySelector('#btn-bt-submit').click();
  assert.equal(btDlg.open, false);
  assert.equal(Array.isArray(savedChoices), true);
  assert.equal(savedChoices.length, 10);
});

test('Wave 3A Health: Display-First Sleep/Diet modal emits 50/80/95 integer scale (PT-51), Medical-only insurance (PT-07) & deep gating (PT-06/PT-40)', async () => {
  const { byId, makeNode } = createRichFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderHealthView, isMedicalSubscription } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'ru';
  state.actionsHubData = null;
  const applied = [];
  const wrap = makeNode('div', 'life-content');

  // Verify strict medical-only subscription predicate
  assert.equal(isMedicalSubscription({ slot: 'health_plan', category: 'health', def_id: 'basic_health_plan' }), true);
  assert.equal(isMedicalSubscription({ slot: 'concierge_medicine', category: 'health', def_id: 'concierge_medicine' }), true);
  assert.equal(isMedicalSubscription({ slot: 'property_ins', category: 'utility', def_id: 'renter_home_insurance' }), false);
  assert.equal(isMedicalSubscription({ slot: 'transit_pass', category: 'transport', def_id: 'transit_pass' }), false);
  assert.equal(isMedicalSubscription({ slot: 'legal_retainer', category: 'legal', def_id: 'tax_legal_retainer' }), false);
  assert.equal(isMedicalSubscription({ slot: 'gym_club', category: 'health', def_id: 'gym_recovery_club' }), false);

  const mixedSubs = {
    meta: { healthcare_regime: 'Государственная' },
    items: [
      { group: 'catalog', def_id: 'basic_health_plan', name: 'Базовая медстраховка', category: 'health', slot: 'health_plan', upkeep: M(7559), owned: false },
      { group: 'catalog', def_id: 'renter_home_insurance', name: 'Страхование жилья и вещей', category: 'utility', slot: 'property_ins', upkeep: M(4500), owned: false },
      { group: 'catalog', def_id: 'transit_pass', name: 'Месячный проездной', category: 'transport', slot: 'transit_pass', upkeep: M(9500), owned: false },
      { group: 'catalog', def_id: 'tax_legal_retainer', name: 'Абонемент налогового юриста', category: 'legal', slot: 'legal_retainer', upkeep: M(32000), owned: false },
      { group: 'catalog', def_id: 'gym_recovery_club', name: 'Премиальный фитнес-клуб', category: 'health', slot: 'gym_club', upkeep: M(35000), owned: false },
    ],
  };

  // 1. Toddler age 2: zero inline selects, zero insurance purchase UI, zero inapplicable clinical/mental/habits cards
  state.bundle = { overview: { age_years: 2, health: 94, stress: 10 }, vital_status: { bio_age: 2.0, bio_age_delta: 0 } };
  renderHealthView(wrap, { meta: { age_years: 2, habits: [] } }, mixedSubs, (cmd, p) => applied.push({ cmd, p }), { lang: 'ru' });
  assertZeroInlineMutationControls(wrap.innerHTML, 'Health age 2');
  assertZeroBannedStrings(wrap.innerHTML, 'Health age 2');
  assert.match(wrap.innerHTML, /Покрывается семейной \/ государственной медициной до 18 лет/);
  assert.doesNotMatch(wrap.innerHTML, /data-buy-sub=/);
  assert.doesNotMatch(wrap.innerHTML, /request_accommodation/);
  assert.doesNotMatch(wrap.innerHTML, /toggle_psych_med/);
  assert.doesNotMatch(wrap.innerHTML, /toggle_hrt/);
  assert.doesNotMatch(wrap.innerHTML, /end_sabbatical_early/);
  assert.doesNotMatch(wrap.innerHTML, /distance_peer/);
  assert.doesNotMatch(wrap.innerHTML, /habits-rehab-card/);
  assert.doesNotMatch(wrap.innerHTML, /mental-health-card/);
  assert.match(wrap.innerHTML, /Сон: Хороший/);
  assert.match(wrap.innerHTML, /Питание: Сбалансированное/);

  // 2. Adult age 26 (healthy, no disability/burnout/sabbatical/habits): strictly medical-only plans, inapplicable buttons hidden
  state.bundle = { overview: { age_years: 26, health: 90, stress: 22 }, vital_status: { bio_age: 25.4, bio_age_delta: -0.6 } };
  renderHealthView(wrap, { meta: { age_years: 26, sleep_quality: 80, diet_quality: 80, habits: [] } }, mixedSubs, (cmd, p) => applied.push({ cmd, p }), { lang: 'ru' });
  assertZeroInlineMutationControls(wrap.innerHTML, 'Health age 26');
  assert.match(wrap.innerHTML, /Базовая медстраховка/);
  assert.doesNotMatch(wrap.innerHTML, /Страхование жилья/);
  assert.doesNotMatch(wrap.innerHTML, /Месячный проездной/);
  assert.doesNotMatch(wrap.innerHTML, /Абонемент налогового юриста/);
  assert.doesNotMatch(wrap.innerHTML, /Премиальный фитнес-клуб/);
  assert.doesNotMatch(wrap.innerHTML, /request_accommodation/);
  assert.doesNotMatch(wrap.innerHTML, /toggle_psych_med/);
  assert.doesNotMatch(wrap.innerHTML, /end_sabbatical_early/);
  assert.doesNotMatch(wrap.innerHTML, /habits-rehab-card/);

  // Open Sleep & Diet modal -> submit canonical 0..100 integers (95 & 50, NEVER 0.5/0.8/1.0!)
  wrap.querySelector('#btn-open-routine-habits').click();
  const rDlg = byId.get('dlg-routine-habits');
  assert.equal(rDlg.open, true);
  const rBody = byId.get('dlg-routine-habits-body');
  rBody.querySelector('#health-sleep-sel').value = '95';
  rBody.querySelector('#health-diet-sel').value = '50';
  rBody.querySelector('#btn-save-routine-habits').click();
  assert.equal(rDlg.open, false);
  assert.deepEqual(applied[0], { cmd: 'update_routine_habits', p: { sleep_quality: 95, diet_quality: 50 } });
});

test('Wave 3A Lifestyle: Age gating (<14 rhythm hidden, locked rituals hidden), 6 distinct colors, Display-First modals & non-medical subscriptions', async () => {
  const { byId, makeNode } = createRichFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderLifestyleView } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'ru';
  const applied = [];
  const wrap = makeNode('div', 'life-content');

  const lockedRituals = [
    { id: 'r1', name: 'Утренняя пробежка', available: false, active: false, lock_reason: 'Доступно с 12 лет.' },
    { id: 'r2', name: 'Медитация', available: false, active: false, lock_reason: 'Доступно с 14 лет.' },
  ];

  // 1. Toddler age 2: zero rhythm, zero locked rituals, zero pets, zero inline forms
  state.bundle = { overview: { age_years: 2 } };
  renderLifestyleView(
    wrap,
    { meta: { age_years: 2, hobbies: [] } },
    { items: [] },
    { items: [] },
    (cmd, p) => applied.push({ cmd, p }),
    { lang: 'ru', agency_rhythm: { meta: { routine_blocks: [10, 10, 6, 5, 5, 4], rituals: lockedRituals } } },
  );
  assertZeroInlineMutationControls(wrap.innerHTML, 'Lifestyle age 2');
  assertZeroBannedStrings(wrap.innerHTML, 'Lifestyle age 2');
  assert.doesNotMatch(wrap.innerHTML, /life-rhythm-card/);
  assert.doesNotMatch(wrap.innerHTML, /personal-rituals-card/);
  assert.doesNotMatch(wrap.innerHTML, /pets-companions-card/);

  // 2. Adult age 26: 6 distinct rhythm colors, Display-First Living Standard / Rhythm / Hobbies / Pets (0 pets hides train/rename!), non-medical subs surfaced
  state.bundle = { overview: { age_years: 26, pet_count: 0 } };
  renderLifestyleView(
    wrap,
    { meta: { age_years: 26, lifestyle_tier: 'modest', lifestyle_label: 'Скромный', hobbies: [], pets: [] } },
    { items: [{ tier: 'modest', label: 'Скромный', monthly_cost: '€1,100', bw_cost: 6, stress_delta: 0, current: true }, { tier: 'comfortable', label: 'Комфортный', monthly_cost: '€2,200', bw_cost: 4, stress_delta: -3, current: false }] },
    {
      items: [
        { group: 'catalog', def_id: 'basic_health_plan', name: 'Медстраховка', category: 'health', slot: 'health_plan', upkeep: M(12000), owned: false },
        { group: 'catalog', def_id: 'transit_pass', name: 'Месячный проездной', category: 'transport', slot: 'transit_pass', upkeep: M(9500), owned: false },
      ],
    },
    (cmd, p) => applied.push({ cmd, p }),
    {
      lang: 'ru',
      agency_rhythm: {
        meta: {
          routine_blocks: [12, 10, 6, 4, 4, 4],
          rituals: [
            { id: 'r_open', name: 'Вечерняя прогулка', available: true, active: false, bandwidth: 1, cost_text: '€0' },
            { id: 'r_lock', name: 'Закрытый ритуал', available: false, active: false },
          ],
        },
      },
    },
  );
  assertZeroInlineMutationControls(wrap.innerHTML, 'Lifestyle age 26');
  assertZeroBannedStrings(wrap.innerHTML, 'Lifestyle age 26');

  // Verify 6 distinct chart colors in rhythm strip
  for (let i = 1; i <= 6; i++) {
    assert.ok(wrap.innerHTML.includes(`var(--chart-${i})`), `Weekly rhythm must use distinct color var(--chart-${i})`);
  }
  // Only eligible ritual visible
  assert.match(wrap.innerHTML, /Вечерняя прогулка/);
  assert.doesNotMatch(wrap.innerHTML, /Закрытый ритуал/);
  // Non-medical subscription surfaced in Lifestyle, medical excluded
  assert.match(wrap.innerHTML, /Месячный проездной/);
  assert.doesNotMatch(wrap.innerHTML, /Медстраховка/);
  // With 0 pets, Train/Rename button hidden
  assert.match(wrap.innerHTML, /btn-open-adopt-pet/);
  assert.doesNotMatch(wrap.innerHTML, /btn-open-manage-pet/);

  // Test Living Standard modal
  wrap.querySelector('#btn-open-living-standard').click();
  byId.get('dlg-living-standard-body').querySelector('[data-set-lifestyle="comfortable"]').click();
  assert.deepEqual(applied[0], { cmd: 'set_lifestyle', p: { tier: 'comfortable' } });

  // Test Rhythm modal
  wrap.querySelector('#btn-open-life-rhythm').click();
  const rhythmBody = byId.get('dlg-life-rhythm-body');
  rhythmBody.querySelector('#btn-apply-rhythm').click();
  assert.equal(applied[1].cmd, 'set_life_rhythm');
  assert.deepEqual(applied[1].p.blocks, [12, 10, 6, 4, 4, 4]);

  // Test Start Hobby modal
  wrap.querySelector('#btn-open-hobbies-modal').click();
  const hbBody = byId.get('dlg-hobbies-body');
  hbBody.querySelector('#hobby-start-sel').value = 'guitar';
  hbBody.querySelector('#btn-start-hobby').click();
  assert.deepEqual(applied[2], { cmd: 'start_hobby', p: { discipline: 'guitar' } });

  // Test Adopt Pet modal
  wrap.querySelector('#btn-open-adopt-pet').click();
  const petBody = byId.get('dlg-pets-body');
  petBody.querySelector('#pet-species-sel').value = 'cat';
  petBody.querySelector('#pet-origin-sel').value = 'shelter';
  petBody.querySelector('#btn-adopt-pet').click();
  assert.deepEqual(applied[3], { cmd: 'adopt_pet', p: { species: 'cat', origin: 'shelter' } });
});

test('Wave 3A Money: Unified ui_kit.horizonBar, FIRE Calculator modal, Debt/Bankruptcy gating (PT-19) & Display-First Bonds/CDs (SYS-02)', async () => {
  const { byId, makeNode } = createRichFakeDOM();
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const {
    renderCashflowAndTaxView,
    renderBalanceAndLoansView,
    renderExtendedMarketsSection,
    bindExtendedMarketsEvents,
  } = await import('../../internal/webui/assets/js/render_money.js');

  state.lang = 'ru';
  state.bundle = { overview: { age_years: 29, cash_local: M(500000) } };
  state.domainViews = {};
  const applied = [];
  const onApply = (cmd, p) => applied.push({ cmd, p });

  // 1. Cashflow: shared horizon-bar, Быт и жильё label, FIRE Calculator button opening modal
  const cfWrap = makeNode('div', 'money-content');
  renderCashflowAndTaxView(
    cfWrap,
    {
      meta: {
        total_income: M(320000),
        total_expenses: M(190000),
        net_monthly: M(130000),
        savings_rate_pct: 40.6,
        has_debt: false,
        banking_tier: 'formal_bank',
      },
      items: [{ group: 'housing_and_living', label: 'Продукты и жильё', amount: M(-190000) }],
    },
    { meta: { effective_pit_pct: 18.0, country_name: 'Болгария' }, items: [] },
    onApply,
    {
      fireData: {
        meta: {
          fi_progress_pct: 22,
          fi_number: M(85000000),
          years_to_fi: 14,
          jurisdictions: [{ country_name: 'Швейцария', effective_pit_rate: 0.21, effective_cgt_rate: 0.0, projected_fire_age: 43 }],
        },
        items: [{ age: 29, net_worth_usd: 15000 }, { age: 43, net_worth_usd: 850000 }],
      },
    },
  );
  assertZeroInlineMutationControls(cfWrap.innerHTML, 'Cashflow');
  assertZeroBannedStrings(cfWrap.innerHTML, 'Cashflow');
  assert.match(cfWrap.innerHTML, /horizon-bar/);
  assert.match(cfWrap.innerHTML, /Быт и жильё/);
  assert.match(cfWrap.innerHTML, /btn-open-fire-calc/);
  // Empty tax brackets must render emptyState, NOT a bare empty <table>
  assert.doesNotMatch(cfWrap.innerHTML, /<tbody>\s*<\/tbody>/);

  // Open FIRE calculator modal
  cfWrap.querySelector('#btn-open-fire-calc').click();
  await Promise.resolve();
  const fireDlg = byId.get('dlg-fire-calculator');
  assert.equal(fireDlg.open, true);
  assert.match(byId.get('dlg-fire-calculator-body').innerHTML, /Швейцария/);

  // 2. Balance & Credit with 0 debt: HIDE Repay & Bankruptcy; shared horizon-bar on Net Worth Trajectory
  const balWrap = makeNode('div', 'money-content');
  renderBalanceAndLoansView(
    balWrap,
    {
      meta: {
        net_worth: M(1600000),
        total_assets: M(1600000),
        total_debt: M(0),
        credit_score: 740,
        repayable_debt_count: 0,
        can_repay_debt: false,
        can_file_bankruptcy: false,
      },
      items: [{ id: 'cash', label: 'Наличные', amount: M(1600000), pct: 100 }],
    },
    { items: [] },
    onApply,
  );
  assertZeroInlineMutationControls(balWrap.innerHTML, 'Balance 0-debt');
  assertZeroBannedStrings(balWrap.innerHTML, 'Balance 0-debt');
  assert.match(balWrap.innerHTML, /horizon-bar/);
  assert.match(balWrap.innerHTML, /data-open-credit="borrow"/);
  assert.doesNotMatch(balWrap.innerHTML, /data-open-credit="repay"/, 'Repay MUST be hidden when can_repay_debt is false');
  assert.doesNotMatch(balWrap.innerHTML, /file_bankruptcy/, 'Bankruptcy MUST be hidden when can_file_bankruptcy is false');
  assert.match(balWrap.innerHTML, /€0 \/ мес\./, 'Monthly service must include currency symbol');

  // 3. Extended Markets (Bonds & CDs): zero inline selects, clicking opens #dlg-bonds-cd modal
  const extWrap = makeNode('div', 'markets-extended-wrap');
  extWrap.innerHTML = renderExtendedMarketsSection({
    items: [
      { group: 'bond', country_id: 7, iso3: 'DEU', country_name: 'Германия', yield_1y: 3.1, yield_5y: 2.9, yield_10y: 3.0, owned_value: M(0) },
    ],
  }, onApply);
  bindExtendedMarketsEvents(extWrap, onApply);
  assertZeroInlineMutationControls(extWrap.innerHTML, 'Extended Markets');
  assertZeroBannedStrings(extWrap.innerHTML, 'Extended Markets');

  extWrap.querySelector('[data-buy-bond="7"]').click();
  const bondDlg = byId.get('dlg-bonds-cd');
  assert.equal(bondDlg.open, true);
  byId.get('dlg-bonds-cd-body').querySelector('#bond-modal-tenor').value = '120';
  byId.get('dlg-bonds-cd-body').querySelector('#btn-bond-modal-submit').click();
  assert.deepEqual(applied[0], { cmd: 'buy_bond', p: { country_id: 7, tenor_months: 120, principal: 500000 } });

  extWrap.querySelector('#btn-open-cd').click();
  byId.get('dlg-bonds-cd-body').querySelector('#cd-modal-tenor').value = '36';
  byId.get('dlg-bonds-cd-body').querySelector('#btn-cd-modal-submit').click();
  assert.deepEqual(applied[1], { cmd: 'open_cd', p: { principal: 500000, tenor_months: 36 } });
});
