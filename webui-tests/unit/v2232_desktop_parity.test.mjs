import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

function makeMiniDOM() {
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
      dataset: {},
      style: {},
      children: [],
      classList: {
        add: (...c) => c.forEach((x) => classes.add(x)),
        remove: (...c) => c.forEach((x) => classes.delete(x)),
        toggle: (c, f) => {
          const on = f === undefined ? !classes.has(c) : Boolean(f);
          if (on) classes.add(c);
          else classes.delete(c);
          return on;
        },
        contains: (c) => classes.has(c),
      },
      setAttribute: (k, v) => attrs.set(k, String(v)),
      getAttribute: (k) => attrs.get(k) || null,
      appendChild: (c) => { node.children.push(c); return c; },
      showModal: () => { node.open = true; },
      close: () => { node.open = false; },
      addEventListener: (ev, fn) => {
        if (!listeners.has(ev)) listeners.set(ev, []);
        listeners.get(ev).push(fn);
      },
      click: () => {
        for (const fn of (listeners.get('click') || [])) fn({ target: node, currentTarget: node, preventDefault() {} });
      },
      dispatchChange: () => {
        for (const fn of (listeners.get('change') || [])) fn({ target: node, currentTarget: node, preventDefault() {} });
      },
      querySelectorAll: (sel) => {
        const parsed = node._parsed || [];
        if (sel.startsWith('#')) {
          const targetId = sel.slice(1);
          const hit = parsed.find((el) => el.id === targetId) || byId.get(targetId);
          return hit ? [hit] : [];
        }
        const attrMatch = sel.match(/^\[([a-z0-9-]+)(?:="([^"]*)")?\]$/i);
        if (attrMatch) {
          const attrName = attrMatch[1];
          const attrVal = attrMatch[2];
          return parsed.filter((el) => {
            if (!el._rawAttrs.has(attrName)) return false;
            return attrVal === undefined || el._rawAttrs.get(attrName) === attrVal;
          });
        }
        return [];
      },
      querySelector: (sel) => node.querySelectorAll(sel)[0] || null,
      get innerHTML() { return _html; },
      set innerHTML(v) {
        _html = String(v || '');
        const parsed = [];
        const re = /<(button|select|input|a)\b([^>]*)>/gi;
        let m;
        while ((m = re.exec(_html)) !== null) {
          const tag = m[1].toLowerCase();
          const raw = m[2];
          const el = makeNode(tag);
          el._rawAttrs = new Map();
          for (const am of raw.matchAll(/([a-z0-9-]+)="([^"]*)"/gi)) {
            el._rawAttrs.set(am[1], am[2]);
            if (am[1].startsWith('data-')) {
              const camel = am[1].slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
              el.dataset[camel] = am[2];
            }
            if (am[1] === 'id') {
              el.id = am[2];
              byId.set(el.id, el);
            }
            if (am[1] === 'value') el.value = am[2];
          }
          if (/\bchecked\b/i.test(raw)) el.checked = true;
          if (tag === 'select') {
            const closeIdx = _html.indexOf('</select>', m.index);
            if (closeIdx > m.index) {
              const body = _html.slice(m.index, closeIdx);
              const selOpt = body.match(/<option[^>]*value="([^"]*)"[^>]*selected/i) || body.match(/<option[^>]*value="([^"]*)"/i);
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

  const doc = {
    documentElement: makeNode('html'),
    body: makeNode('body'),
    createElement: (tag) => makeNode(tag),
    getElementById: (id) => byId.get(id) || null,
    querySelector: (sel) => {
      if (sel.startsWith('#')) return byId.get(sel.slice(1)) || null;
      return null;
    },
    querySelectorAll: (sel) => {
      if (sel === '.focus-pill') return doc._focusPills || [];
      return [];
    },
    _byId: byId,
    _makeNode: makeNode,
    _focusPills: [],
  };
  return doc;
}

test('v2.24.0 primary chrome exposes Command Palette (#btn-actions), Settings controls, and Shortcuts modal', () => {
  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'desktop/electron/package.json'), 'utf8'));
  assert.match(pkg.version, /^(?:2\.2\d|[3-9]\.\d+)\.\d+$/);

  const html = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/index.html'), 'utf8');
  assert.ok(html.includes('id="btn-actions"'), 'Topbar must expose #btn-actions Command Palette trigger (UP-09)');
  assert.ok(html.includes('id="foot-btn-actions"'), 'Footer must expose #foot-btn-actions shortcut pill');
  assert.ok(html.includes('id="foot-btn-help"'), 'Footer must expose #foot-btn-help');
  assert.ok(html.includes('id="dlg-shortcuts"'), 'index.html must expose #dlg-shortcuts');
  assert.ok(html.includes('id="set-autopilot-preset"'), 'Settings must expose #set-autopilot-preset');
  assert.ok(html.includes('id="set-default-cadence"'), 'Settings must expose #set-default-cadence');
  assert.ok(html.includes('id="set-storyteller-preset"'), 'Settings must expose #set-storyteller-preset');
  assert.ok(html.includes('id="set-pronoun-policy"'), 'Settings must expose #set-pronoun-policy');
  for (const ms of ['marriage', 'child', 'grad', 'layoff', 'arrest', 'reloc', 'illness', 'death']) {
    assert.ok(html.includes(`id="set-ap-ms-${ms}"`), `Settings must expose #set-ap-ms-${ms}`);
  }
});

test('v2.23.2 age-gated Monthly Focus (0-5 early childhood) and Aspiration Reflection (<13 locked)', async () => {
  const doc = makeMiniDOM();
  globalThis.document = doc;
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderHUDAndDossier } = await import('../../internal/webui/assets/js/render_hud.js');
  const { renderProfileIdentityView } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'en';
  doc._makeNode('span', 'hud-identity');
  doc._makeNode('span', 'hud-date-chip');
  doc._makeNode('div', 'dossier-portrait');
  doc._makeNode('div', 'dossier-name');
  doc._makeNode('div', 'dossier-sub');
  doc._makeNode('div', 'dossier-meta');
  doc._makeNode('div', 'focus-effect-hint');

  doc._focusPills = ['grind_career', 'upskill', 'network', 'scout_deals', 'recover'].map((f) => {
    const b = doc._makeNode('button');
    b.dataset.focus = f;
    return b;
  });

  renderHUDAndDossier({ full_name: 'Baby Lee', age_years: 2, focus: 'grind_career', date: '2026-01' }, {});
  assert.equal(doc._focusPills[0].textContent, 'Play');
  assert.equal(doc._focusPills[1].textContent, 'Curiosity');
  assert.match(doc.getElementById('focus-effect-hint').textContent, /play/i);

  state.lang = 'ru';
  renderHUDAndDossier({ full_name: 'Малыш', age_years: 1, focus: 'grind_career', date: '2026-01' }, {});
  assert.equal(doc._focusPills[0].textContent, 'Игры');
  assert.equal(doc._focusPills[1].textContent, 'Познание');

  // Aspiration quiz locked for age < 13, unlocked for age >= 13
  const wrap = doc._makeNode('div', 'life-content');
  const typ = { axes: [10, 20, 30, 40], axis_rows: [], archetype_code: 'ABCD', archetype_name: 'Test' };
  const aspPairs = { pairs: [{ prompt: 'Q1', left_label: 'L', right_label: 'R' }] };
  renderProfileIdentityView(wrap, { meta: { age_years: 8 }, items: [] }, null, null, { lang: 'en', typology: typ, aspiration_pairs: aspPairs });
  assert.ok(wrap.innerHTML.includes('bt-reflection-locked'), 'Age 8 must lock Aspiration Reflection quiz');
  assert.ok(!wrap.innerHTML.includes('bt-reflection-details'), 'Age 8 must not render 10-pair quiz');

  renderProfileIdentityView(wrap, { meta: { age_years: 15 }, items: [] }, null, null, { lang: 'en', typology: typ, aspiration_pairs: aspPairs });
  assert.ok(wrap.innerHTML.includes('bt-reflection-details'), 'Age 15 must unlock Aspiration Reflection quiz');
});

test('v2.23.2 Parenting, Elder Care, Self-Care 65+, Family Planning, Social Circles, Dating Filters & Global City Search', async () => {
  const doc = makeMiniDOM();
  globalThis.document = doc;
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const {
    renderKinshipFamilyView,
    renderRelationshipsDatingView,
    renderMobilityAndTravelView,
  } = await import('../../internal/webui/assets/js/render_profile.js');

  state.lang = 'en';
  const calls = [];
  const onApply = (cmd, payload) => calls.push({ cmd, payload });

  // 1. Kinship: Parenting + Elder Care + Self-Care 65+ + Family Planning + Contraception
  const wrap = doc._makeNode('div', 'people-content');
  renderKinshipFamilyView(
    wrap,
    { meta: { dynasty_gen: 2, living_count: 3, deceased_count: 0, heirloom_count: 1 }, items: [] },
    [],
    { items: [{ child_id: 101, name: 'Maya', age_years: 10, focus: 'academics', involvement: 80, trust: 90, school_plan: 'public', extracurriculars: ['music_arts'] }] },
    { meta: { self_care_mode: 'independent' }, items: [{ parent_id: 202, name: 'Elena', age_years: 78, care_mode: 'none', care_quality: 60 }] },
    { meta: { contraception_stance: 'barrier_pill', can_start_ivf: true, ivf_cost: '$12k' } },
    onApply,
    { lang: 'en', ageYears: 66 },
  );
  assert.ok(wrap.innerHTML.includes('self-elder-care-card'));
  wrap.querySelector('[data-child-school-btn="101"]').click();
  wrap.querySelector('[data-child-focus-btn="101"]').click();
  wrap.querySelector('[data-child-extra-id="robotics_coding"]').click();
  wrap.querySelector('[data-mentor-kind="homework_tutor"]').click();
  wrap.querySelector('[data-parent-care-btn="202"]').click();
  wrap.querySelector('#btn-self-elder-save').click();
  wrap.querySelector('#btn-self-elder-physio').click();
  wrap.querySelector('[data-fam-act="start_surrogacy"]').click();
  wrap.querySelector('[data-fam-act="preserve_fertility"]').click();
  wrap.querySelector('[data-fam-act="end_parental_leave_early"]').click();
  wrap.querySelector('#btn-contraception-save').click();

  const cmdNames = calls.map((c) => c.cmd);
  for (const expected of [
    'set_child_school', 'set_child_focus', 'toggle_child_extra', 'mentor_child',
    'set_parent_care', 'set_self_elder_care', 'modern:family_plan',
    'modern:end_parental_leave_early', 'set_contraception',
  ]) {
    assert.ok(cmdNames.includes(expected), `Expected command ${expected} in ${cmdNames.join(', ')}`);
  }

  // 2. Social Circles & Dating Profile Fine Filters
  calls.length = 0;
  renderRelationshipsDatingView(
    wrap,
    {
      meta: {
        committed_partner_count: 1,
        dating_profile: {
          active: true,
          platform: 'serious_site',
          intent: 'long_term',
          min_age: 24,
          max_age: 38,
          search_radius: 'metro',
          bio_presentation: 'ambitious',
          filter_shared_hobby: true,
          filter_education: true,
          filter_family_plans: false,
        },
        circle_priorities: { friends: 'high' },
      },
      items: [],
    },
    [],
    onApply,
    { lang: 'en', ageYears: 30 },
  );
  doc._makeNode('dialog', 'dlg-social-modal');
  const socModalBody = doc._makeNode('div', 'social-modal-body');
  doc._makeNode('h3', 'dlg-social-modal-title');
  wrap.querySelector('[data-open-soc-modal="dating"]').click();
  socModalBody.querySelector('#btn-dating-save').click();
  wrap.querySelector('[data-circle-prio="friends"]').click();
  const datingCall = calls.find((c) => c.cmd === 'manage_dating_profile');
  assert.ok(datingCall, 'manage_dating_profile must fire');
  assert.equal(datingCall.payload.min_age, 24);
  assert.equal(datingCall.payload.max_age, 38);
  assert.equal(datingCall.payload.search_radius, 'metro');
  assert.equal(datingCall.payload.bio_presentation, 'ambitious');
  assert.equal(datingCall.payload.filter_shared_hobby, true);
  assert.ok(calls.some((c) => c.cmd === 'set_social_priority' && c.payload.circle === 'friends'));

  // 3. Global 1,116-City Search & Promote
  calls.length = 0;
  let searched = '';
  renderMobilityAndTravelView(
    wrap,
    { meta: { passports: ['USA'] }, items: [] },
    { items: [] },
    onApply,
    {
      lang: 'en',
      globalCityQuery: 'Tokyo',
      globalCityResults: [{ id: 'jpn_tokyo', name: 'Tokyo', country_name: 'Japan', country_iso3: 'JPN' }],
      onSearchGlobalCities: (q) => { searched = q; },
    },
  );
  wrap.querySelector('#btn-global-city-search').click();
  assert.equal(searched, 'Tokyo');
  wrap.querySelector('[data-promote-city="jpn_tokyo"]').click();
  assert.ok(calls.some((c) => c.cmd === 'promote_and_relocate' && c.payload.global_city_id === 'jpn_tokyo'));
});

test('v2.23.2 Markets, Balance/Loans, Businesses, Estate, Secrets, Remittances, Housing, Death & Shortcuts parity', async () => {
  const doc = makeMiniDOM();
  globalThis.document = doc;
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { renderBalanceAndLoansView, renderExtendedMarketsSection, bindExtendedMarketsEvents } = await import('../../internal/webui/assets/js/render_money.js');
  const { renderCapitalPanel } = await import('../../internal/webui/assets/js/render_capital.js');
  const { renderPowerPanel } = await import('../../internal/webui/assets/js/render_power.js');
  const { renderFullMarkets, renderMoneyGroup, renderPeopleGroup, renderDeathModal } = await import('../../internal/webui/assets/js/render_center.js');
  const { renderDynamicSettingsOptions, renderShortcutsHelpModal } = await import('../../internal/webui/assets/js/render_panels.js');

  state.lang = 'en';
  state.bundle = { overview: { age_years: 35 }, contacts: [{ entity_id: 77, alive: true }] };
  const calls = [];
  const onApply = (cmd, payload) => calls.push({ cmd, payload });

  // 1. Extended Markets: Bond Tenor + Sell Bond + Open/Redeem CD + Angel + LP
  const mWrap = doc._makeNode('div');
  mWrap.innerHTML = renderExtendedMarketsSection({
    items: [
      { group: 'bond', country_id: 1, bond_id: 501, iso3: 'USA', country_name: 'United States', yield_1y: 4.5, yield_5y: 4.2, yield_10y: 4.4 },
      { group: 'deposit', deposit_id: 601, iso3: 'USA', country_name: 'United States', annual_rate: 4.1, tenor_months: 12 },
      { group: 'angel_offer', offer_slot: 0, deal_name: 'Seed AI', sector: 'tech', min_ticket: '$25k', maturity_mo: 60 },
      { group: 'lp_offer', offer_slot: 1, fund_name: 'Apex VC', strategy: 'VC', sector: 'tech', min_commit: '$250k', lockup_mo: 120 },
    ],
  }, onApply);
  bindExtendedMarketsEvents(mWrap, onApply);
  mWrap.querySelector('[data-buy-bond="1"]').click();
  mWrap.querySelector('[data-sell-bond="501"]').click();
  mWrap.querySelector('#btn-open-cd').click();
  mWrap.querySelector('[data-redeem-cd="601"]').click();
  mWrap.querySelector('[data-invest-angel="0"]').click();
  mWrap.querySelector('[data-commit-lp="1"]').click();
  await new Promise((r) => setTimeout(r, 0));
  for (const c of ['buy_bond', 'sell_bond', 'open_cd', 'redeem_cd', 'invest_angel', 'commit_lp_fund']) {
    assert.ok(calls.some((x) => x.cmd === c), `Markets must fire ${c}`);
  }

  // 2. Full Markets: Sell All Assets + sector filter/sort
  calls.length = 0;
  doc._makeNode('div', 'portfolio-summary');
  doc._makeNode('div', 'trade-ticket');
  const fullTbl = doc._makeNode('div', 'markets-full-table');
  doc._makeNode('div', 'markets-extended-wrap');
  renderFullMarkets(
    {},
    [
      { entity_id: 1, ticker: 'TECH', sector_id: 'tech', name: 'Tech Index', country_iso3: 'USA', change_1m_pct: 3.2, held_shares: 10 },
      { entity_id: 2, ticker: 'HLTH', sector_id: 'health', name: 'Health Index', country_iso3: 'USA', change_1m_pct: -1.1, held_shares: 0 },
    ],
    { items: [] },
    () => {},
    onApply,
  );
  fullTbl.querySelector('#btn-sell-all-assets').click();
  await Promise.resolve();
  assert.ok(calls.some((x) => x.cmd === 'modern:sell_all_assets'));

  // 3. Balance & Loans: prepay_loan, Display-First Credit & Borrowing modal (#dlg-credit-action), file_bankruptcy
  calls.length = 0;
  const bWrap = doc._makeNode('div', 'money-content');
  doc._makeNode('dialog', 'dlg-credit-action');
  const credBody = doc._makeNode('div', 'credit-action-modal-body');
  doc._makeNode('h3', 'dlg-credit-action-title');
  renderBalanceAndLoansView(
    bWrap,
    { meta: {}, items: [] },
    { items: [{ loan_id: 88, label: 'Auto Loan', can_refinance: false, remaining_months: 24, annual_rate_pct: 6.5 }] },
    onApply,
  );
  bWrap.querySelector('[data-loan-prepay="88"]').click();
  credBody.querySelector('#btn-credit-modal-submit').click();
  bWrap.querySelector('[data-open-credit="borrow"]').click();
  credBody.querySelector('#btn-credit-modal-submit').click();
  bWrap.querySelector('[data-open-credit="repay"]').click();
  credBody.querySelector('#btn-credit-modal-submit').click();
  bWrap.querySelector('[data-credit-act="file_bankruptcy"]').click();
  await Promise.resolve();
  for (const c of ['prepay_loan', 'draw_credit_line', 'repay_credit_line', 'file_bankruptcy']) {
    assert.ok(calls.some((x) => x.cmd === c), `Loans must fire ${c}`);
  }

  // 4. Businesses lifecycle
  calls.length = 0;
  doc._makeNode('div', 'money-markets-wrap');
  doc._makeNode('div', 'money-planners-sub');
  renderMoneyGroup(
    'businesses',
    {},
    [],
    { businesses: { items: [{ entity_id: 301, name: 'Acme Co', archetype: 'tech_startup', headcount: 5 }] } },
    () => {},
    onApply,
  );
  // V32-UI-20: Businesses table collapses 11 inline buttons into 2 crisp actions ([Manage] + [Exit])
  bWrap.querySelector('[data-biz-cmd="manage"]').click();
  await Promise.resolve();
  assert.ok(calls.some((x) => x.cmd === 'set_business_levers'), 'Businesses [Manage] fallback must fire set_business_levers');
  bWrap.querySelector('[data-biz-cmd="exit_business"]').click();
  await Promise.resolve();
  assert.ok(calls.some((x) => x.cmd === 'exit_business'), 'Businesses [Exit] must fire exit_business');

  // 5. Estate: child trust, charity, foundation
  calls.length = 0;
  const pWrap = doc._makeNode('div', 'people-content');
  doc._makeNode('div', 'people-legacy-sub');
  state.legacySub = 'estate';
  state.bundle.portfolio = { ...(state.bundle.portfolio || {}), total_cash_reserve: { minor_units: '30000000', formatted: '$300,000' } };
  renderPeopleGroup(
    'legacy',
    [],
    { estate: { meta: { will_preset: 'equal_family', has_living_child: true }, items: [{ entity_id: 401, name: 'Heir A', relation: 'Child', is_child: true, age_years: 12 }] } },
    onApply,
  );
  for (const cmd of ['create_child_trust', 'donate_charity', 'create_foundation']) {
    pWrap.querySelector(`[data-est-cmd="${cmd}"]`).click();
    assert.ok(calls.some((x) => x.cmd === cmd), `Estate must fire ${cmd}`);
  }

  // 6. Secrets: counter_intel, preemptive_confess, hire_pi, corporate_espionage
  calls.length = 0;
  const powWrap = doc._makeNode('div', 'power-content');
  renderPowerPanel(
    'secrets',
    { meta: { own_count: 1 }, items: [{ group: 'own', id: 'sec-1', kind: 'tax_evasion', severity: 60, exposed: false }] },
    onApply,
  );
  powWrap.querySelector('[data-pow-cmd="counter_intel"]').click();
  powWrap.querySelector('[data-pow-cmd="preemptive_confess"]').click();
  powWrap.querySelector('[data-pow-cmd="hire_pi"]').click();
  powWrap.querySelector('[data-pow-cmd="corporate_espionage"]').click();
  for (const cmd of ['counter_intel', 'preemptive_confess', 'hire_pi', 'corporate_espionage']) {
    assert.ok(calls.some((x) => x.cmd === cmd), `Secrets must fire ${cmd}`);
  }

  // 7. Remittances: recurring monthly + cancel
  calls.length = 0;
  const capWrap = doc._makeNode('div', 'capital-content');
  renderCapitalPanel(
    'remit',
    { meta: { abroad_count: 1 }, items: [{ entity_id: 55, name: 'Mom', relation: 'mother', country_iso3: 'BRA', fee_bps: 120, blocked: false }] },
    onApply,
  );
  capWrap.querySelector('[data-remit-monthly="55"]').click();
  capWrap.querySelector('[data-remit-cancel="55"]').click();
  await new Promise((r) => setTimeout(r, 0));
  assert.ok(calls.some((x) => x.cmd === 'modern:cmd:set_remittance' && x.payload.monthly_amount === 30000));
  assert.ok(calls.some((x) => x.cmd === 'modern:cmd:set_remittance' && x.payload.cancel === true));

  // 8. Death Modal: PetCustodyOverride + Evolved World
  const dBody = doc._makeNode('div', 'death-summary-body');
  let heirCall = null;
  let evolvedCalled = false;
  renderDeathModal(
    { meta: { full_name: 'Old Hero', age_years: 84 }, items: [{ entity_id: 909, name: 'Junior', relation: 'Child', age_years: 44, eligible: true }] },
    null,
    (id, pet) => { heirCall = { id, pet }; },
    () => {},
    () => { evolvedCalled = true; },
  );
  dBody.querySelector('#death-pet-custody').value = 'rehome_shelter';
  dBody.querySelector('[data-heir-id="909"]').click();
  assert.deepEqual(heirCall, { id: 909, pet: 'rehome_shelter' });
  dBody.querySelector('#btn-death-evolved-world').click();
  assert.equal(evolvedCalled, true);

  // 9. Settings & Shortcuts Help Modal
  ['set-default-cadence', 'set-storyteller-preset', 'set-pronoun-policy', 'set-autopilot-preset'].forEach((id) => doc._makeNode('select', id));
  ['marriage', 'child', 'grad', 'layoff', 'arrest', 'reloc', 'illness', 'death'].forEach((k) => doc._makeNode('input', `set-ap-ms-${k}`));
  state.defaultCadence = '3m';
  state.storytellerPreset = 'intense';
  state.pronounPolicy = 'historical';
  state.autopilotPreset = 'ambitious';
  renderDynamicSettingsOptions();
  assert.equal(doc.getElementById('set-default-cadence').value, '3m');
  assert.equal(doc.getElementById('set-storyteller-preset').value, 'intense');
  assert.equal(doc.getElementById('set-pronoun-policy').value, 'historical');
  assert.equal(doc.getElementById('set-autopilot-preset').value, 'ambitious');

  const sBody = doc._makeNode('div', 'shortcuts-body');
  renderShortcutsHelpModal();
  assert.ok(sBody.innerHTML.includes('Space') && sBody.innerHTML.includes('?'));
  state.lang = 'ru';
  renderShortcutsHelpModal();
  assert.ok(sBody.innerHTML.includes('Горячие') || sBody.innerHTML.includes('Продвинуть'));
});

test('v2.23.2 actions.js searchGlobalCities, startEvolvedWorld, savePrefs & refreshAutopilotStatus coverage', async () => {
  const doc = makeMiniDOM();
  globalThis.document = doc;
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const { searchGlobalCities, startEvolvedWorld, savePrefs, refreshAutopilotStatus } = await import('../../internal/webui/assets/js/actions.js');

  const rpcCalls = [];
  globalThis.birthseedWasmRPC = (reqJson) => {
    const req = JSON.parse(reqJson);
    const { method, params } = req;
    rpcCalls.push({ method, params });
    let result = {};
    if (method === 'query.global_cities') result = { cities: [{ id: 'fra_paris', name: 'Paris', country_iso3: 'FRA' }] };
    else if (method === 'timeline.evolved_world') result = { id: 'tl-evolved-1' };
    else if (method === 'session.set_prefs') result = { ...params };
    else if (method === 'query.autopilot') {
      result = { meta: { enabled: true, preset: 'ambitious', milestones: { marriage_or_proposal: false } } };
    } else if (method === 'query.workstation_bundle') {
      result = { overview: { age_years: 25, tick: 1 }, portfolio: {}, markets: [], contacts: [], chronicle: [], timelines: [] };
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result });
  };

  try {
    state.lang = 'en';
    doc._makeNode('dialog', 'dlg-death');
    doc._makeNode('button', 'btn-autopilot');
    doc._makeNode('span', 'lbl-autopilot');

    await searchGlobalCities('Paris');
    assert.equal(state.globalCityQuery, 'Paris');
    assert.equal(state.globalCityResults.length, 1);

    await startEvolvedWorld();
    assert.equal(state.timelineId, 'tl-evolved-1');

    await savePrefs({
      lang: 'en',
      default_cadence: '12m',
      storyteller_preset: 'calm',
      pronoun_policy: 'historical',
      autopilot_preset: 'cautious',
      autopilot_milestones: { death_or_heir_selection: true },
    });
    assert.equal(state.defaultCadence, '12m');
    assert.equal(state.storytellerPreset, 'calm');
    assert.equal(state.pronounPolicy, 'historical');
    assert.equal(state.autopilotPreset, 'ambitious');
    assert.equal(state.autopilotEnabled, true);
    assert.equal(state.autopilotMilestones.marriage_or_proposal, false);
  } finally {
    delete globalThis.birthseedWasmRPC;
  }
});
