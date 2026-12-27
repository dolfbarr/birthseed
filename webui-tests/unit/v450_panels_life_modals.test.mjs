import test from 'node:test';
import assert from 'node:assert/strict';

function createMockDom() {
  const docMap = new Map();
  const docListeners = new Map();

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
        const fns = [...(listeners.get(type) || [])];
        fns.forEach((fn) => fn(evt));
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
      remove() { el.isConnected = false; },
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
        const tagRe = /<(button|select|input|textarea|div|span|strong|dialog|a|form|details|summary|canvas|svg)\b([^>]*)>/gi;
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
      for (const root of docMap.values()) {
        if (matchesSelector(root, sel)) out.push(root);
        out.push(...root.querySelectorAll(sel));
      }
      return out;
    },
    querySelector(sel) {
      if (sel.startsWith('#')) return this.getElementById(sel.slice(1));
      return this.querySelectorAll(sel)[0] || null;
    },
    addEventListener(ev, fn) {
      if (!docListeners.has(ev)) docListeners.set(ev, []);
      docListeners.get(ev).push(fn);
    },
    dispatchEvent(ev) {
      const type = typeof ev === 'string' ? ev : ev.type;
      (docListeners.get(type) || []).forEach((fn) => fn(ev));
    },
  };

  return { docMap, makeEl, ensureEl, documentObj };
}

const dom = createMockDom();
globalThis.document = dom.documentObj;
globalThis.window = { innerWidth: 1280, innerHeight: 800, matchMedia: () => ({ matches: true }) };
globalThis.HTMLDialogElement = class HTMLDialogElement {};

const { state } = await import('../../internal/webui/assets/js/state.js');
const { openCareerToolsModal } = await import('../../internal/webui/assets/js/panels/life_career_modals.js');
const {
  openEducationEnrollModal,
  openPropertyBuyModal,
  openCareerGuideModal,
} = await import('../../internal/webui/assets/js/panels/life_edu_property_modals.js');
const { renderLifeGroup } = await import('../../internal/webui/assets/js/panels/life_group.js');

const M = (minor, sym = '$') => ({
  minor_units: String(minor),
  symbol: sym,
  formatted: `${minor < 0 ? '-' : ''}${sym}${(Math.abs(minor) / 100).toFixed(2)}`,
});

const flush = () => new Promise((r) => setTimeout(r, 0));

test('v450 life_career_modals: hustle, school_track, creator, sports, and commute modals dispatch exact RPC payloads in EN and RU', async () => {
  const dlg = dom.ensureEl('dlg-career-modal', 'dialog');
  const body = dom.ensureEl('career-modal-body', 'div');
  const foot = dom.ensureEl('career-modal-foot', 'div');
  const titleEl = dom.ensureEl('dlg-career-modal-title', 'strong');
  const calls = [];
  const onApply = async (cmd, payload) => {
    calls.push({ cmd, payload });
    return true;
  };

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    dom.documentObj.documentElement.lang = lang;
    calls.length = 0;

    // 1. Hustle modal: backend list + active hustle -> switch, stop (auto-confirmed), incorporate, close
    openCareerToolsModal('hustle', {
      activeHustle: 'gig_delivery',
      age: 24,
      sideHustles: [
        { id: 'gig_delivery', label: 'Gig Delivery', desc: 'Deliver food', eligible: true, bw_cost: 12 },
        { id: 'freelance_consulting', label: 'Consulting', desc: 'Advisory', eligible: true, bw_cost: 15 },
        { id: 'teen_part_time', label: 'Teen Job', eligible: false, error_text: 'Ages 12-17 only', bw_cost: 8 },
      ],
    }, onApply);
    assert.equal(dlg.open, true);
    assert.ok(titleEl.textContent.length > 0);
    assert.match(body.innerHTML, /Ages 12-17 only/);
    const cards = body.querySelectorAll('[data-pick-hustle]');
    assert.equal(cards.length, 3);
    // Clicking disabled card must not change selection
    cards[2].click();
    // Clicking consulting card updates chosenHustle
    cards[1].click();
    assert.equal(cards[1].getAttribute('aria-pressed'), 'true');
    foot.querySelector('#btn-modal-save-hustle').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'toggle_side_hustle', payload: { hustle_id: 'freelance_consulting' } });

    // Re-open with fallback canonical list (no backend sideHustles) and stop/incorporate
    openCareerToolsModal('hustle', { activeHustle: 'gig_delivery', age: 25 }, onApply);
    foot.querySelector('#btn-modal-stop-hustle').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'toggle_side_hustle', payload: { hustle_id: '' } });

    openCareerToolsModal('hustle', { activeHustle: 'gig_delivery', age: 25 }, onApply);
    foot.querySelector('#btn-modal-incorp-hustle').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'incorporate_side_hustle', payload: { hire_manager: false } });

    openCareerToolsModal('hustle', { activeHustle: '', age: 15 }, onApply);
    foot.querySelector('[data-close="dlg-career-modal"]').click();
    assert.equal(dlg.open, false);

    // 2. School track modal
    openCareerToolsModal('school_track', { currentTrack: 'stem' }, onApply);
    assert.equal(dlg.open, true);
    const trackBtns = body.querySelectorAll('[data-pick-track]');
    assert.equal(trackBtns.length, 5);
    trackBtns[1].click();
    assert.equal(trackBtns[1].getAttribute('aria-pressed'), 'true');
    foot.querySelector('#btn-modal-save-track').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'enroll_education', payload: { kind: 'secondary_track', track: 'economics' } });
    openCareerToolsModal('school_track', { currentTrack: 'unknown' }, onApply);
    foot.querySelector('[data-close="dlg-career-modal"]').click();
    assert.equal(dlg.open, false);

    // 3. Creator modal
    openCareerToolsModal('creator', {
      channel: { niche: 'tech' },
      niches: [{ niche: 'tech', label: 'Tech' }, { niche: 'finance', label: 'Finance' }],
      policies: [{ policy: 'quality', label: 'Quality', current: true }, { policy: 'viral', label: 'Viral', current: false }],
    }, onApply);
    const nicheSel = body.querySelector('#creator-niche-select');
    nicheSel.value = 'finance';
    body.querySelectorAll('[data-creator-policy]')[1].click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'set_creator_channel_policy', payload: { policy: 'viral', niche: 'finance' } });
    openCareerToolsModal('creator', { channel: null, niches: [], policies: [] }, onApply);
    foot.querySelector('[data-close="dlg-career-modal"]').click();
    assert.equal(dlg.open, false);

    // 4. Sports modal (active + suspended/cooldown branches)
    const spCtx = {
      spMeta: {
        active: true,
        retired: false,
        discipline_id: 'swimming',
        can_compete: true,
        can_title_bout: true,
        can_compete_olympics: true,
        can_sign_endorsement: true,
        next_endorsement_monthly: M(500000),
        pro_team_league_id: 'soccer_pyramid',
        pro_leagues: [{ id: 'soccer_pyramid', label: 'Premier Pyramid' }],
        board_games: { chess_elo: 2150, chess_title: 'FM', go_rank: '3d' },
        favorite_club: { club_id: 'city_fc', matches_attended: 14 },
      },
      spDiscs: [{ id: 'swimming', label: 'Swimming', camp_fee: M(120000) }],
    };
    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-sports-bout="0"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'schedule_bout_or_season', payload: { discipline_id: 'swimming', title_bout: false } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-sports-bout="1"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'schedule_bout_or_season', payload: { discipline_id: 'swimming', title_bout: true } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-sports-olympics="1"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'compete_olympics', payload: { discipline_id: 'swimming' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-sports-endorse="1"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'sign_sports_endorsement', payload: {} });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-sports-retire="coach"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'retire_from_sport', payload: { transition_role: 'coach' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-pro-draft="1"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'enter_pro_draft', payload: { league_id: 'soccer_pyramid' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-pro-contract="renew"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'negotiate_sports_contract', payload: { mode: 'renew' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-board-tourney="chess"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'compete_board_tournament', payload: { game: 'chess', tier: 'local' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-adopt-club="football"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'adopt_favorite_club', payload: { sport: 'football' } });

    openCareerToolsModal('sports', spCtx, onApply);
    body.querySelector('[data-attend-match="derby"]').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'attend_club_match', payload: { with_friends: true, match_kind: 'derby' } });

    // Sports modal suspended & cooldown lockedAction branches
    openCareerToolsModal('sports', {
      spMeta: { suspended: true, suspension_months_left: 6, can_compete: false },
      spDiscs: [],
    }, onApply);
    assert.match(body.innerHTML, /cmd-locked/);
    openCareerToolsModal('sports', {
      spMeta: { suspended: false, cooldown_months_left: 3, can_compete: false },
      spDiscs: [],
    }, onApply);
    foot.querySelector('[data-close="dlg-career-modal"]').click();
    assert.equal(dlg.open, false);

    // 5. Commute modal
    openCareerToolsModal('commute', { commuteMode: 'car' }, onApply);
    const commSel = body.querySelector('#commute-mode-select');
    assert.equal(commSel.value, 'car');
    commSel.value = 'remote';
    foot.querySelector('#btn-set-commute').click();
    await flush();
    assert.deepEqual(calls.at(-1), { cmd: 'set_commute_mode', payload: { mode: 'remote', zone: 'downtown' } });
    openCareerToolsModal('commute', { commuteMode: 'walk' }, onApply);
    foot.querySelector('[data-close="dlg-career-modal"]').click();
    assert.equal(dlg.open, false);
  }
});

test('v450 life_edu_property_modals: education enrollment, property mortgage calculator, and career guide dispatch full flows', async () => {
  const eduDlg = dom.ensureEl('dlg-education-enroll', 'dialog');
  const eduBody = dom.ensureEl('edu-enroll-modal-body', 'div');
  const eduFoot = dom.ensureEl('edu-enroll-modal-foot', 'div');
  dom.ensureEl('dlg-edu-enroll-title', 'strong');
  const tabWorld = dom.ensureEl('tab-world', 'button');
  let worldTabClicks = 0;
  tabWorld.addEventListener('click', () => { worldTabClicks++; });

  const calls = [];
  const refreshPatches = [];
  const onApply = async (cmd, payload) => {
    calls.push({ cmd, payload });
    return true;
  };
  const onRefreshEdu = async (patch) => {
    refreshPatches.push(patch);
    state.eduDraft = { ...state.eduDraft, ...patch };
  };

  const eduData = {
    meta: {
      country_iso3: 'USA',
      selected_degree: 'bachelors',
      selected_major: 'cs_ict',
      can_student_loan: true,
      can_icl_loan: true,
      parent_support: { full_eligible: true, copay_eligible: true },
      uni_options: [
        { title: '[State U]', cost_text: '$12k/y', odds_pct: 82, tier: 'state', seat: 'merit', payoff_line: 'ROI 2.4x', icl_eligible: true },
        { title: '[Elite U]', cost_text: '$45k/y', odds_pct: 28, tier: 'elite', seat: 'tuition', payoff_line: 'ROI 3.1x' },
      ],
    },
    items: [
      { kind: 'degree', tier: 'bachelors', label: 'Bachelor', months: 48, eligible: true, tuition_text: '$12k' },
      { kind: 'degree', tier: 'masters', label: 'Master', months: 24, eligible: false, prereq_text: 'Needs Bachelor' },
      { kind: 'faculty', id: 'cs_ict', label: 'CS & ICT', specializations: [{ id: 'ai_ml', label: 'AI/ML' }, { id: 'sec', label: 'Security' }] },
      { kind: 'faculty', id: 'law', label: 'Law', specializations: [] },
    ],
  };

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    dom.documentObj.documentElement.lang = lang;
    state.eduDraft = { degreeTier: 'bachelors', majorId: 'cs_ict', specId: 'ai_ml', targetISO3: 'GBR', studyMode: 'full_time', paymentMode: 'loan', uniIdx: 0 };
    state.domainViews.education = eduData;

    openEducationEnrollModal(eduData, onApply, onRefreshEdu);
    assert.equal(eduDlg.open, true);
    assert.match(eduBody.innerHTML, /Needs Bachelor/);
    // Change selects & trigger rehydration
    const specSel = eduBody.querySelector('#edu-spec-select');
    specSel.value = 'sec';
    specSel.dispatchEvent('change');
    assert.equal(state.eduDraft.specId, 'sec');

    const uniSel = eduBody.querySelector('#edu-uni-select');
    uniSel.value = '1';
    uniSel.dispatchEvent('change');
    assert.equal(state.eduDraft.uniIdx, 1);

    const modeSel = eduBody.querySelector('#edu-study-mode-select');
    modeSel.value = 'part_time_evening';
    modeSel.dispatchEvent('change');
    assert.equal(state.eduDraft.studyMode, 'part_time_evening');

    const paySel = eduBody.querySelector('#edu-payment-select');
    paySel.value = 'icl_loan';
    paySel.dispatchEvent('change');
    assert.equal(state.eduDraft.paymentMode, 'icl_loan');

    // Submit enrollment with foreign target_country_iso3
    eduFoot.querySelector('#btn-edu-enroll-submit').click();
    await flush();
    const lastEdu = calls.at(-1);
    assert.equal(lastEdu.cmd, 'enroll_education');
    assert.equal(lastEdu.payload.target_country_iso3, 'GBR');
    assert.equal(lastEdu.payload.use_loan, true);
    assert.equal(lastEdu.payload.institution_tier, 'elite');

    // Reset home & degree/major change handlers
    openEducationEnrollModal(eduData, onApply, onRefreshEdu);
    eduBody.querySelector('#btn-edu-reset-home').click();
    await flush();
    assert.equal(refreshPatches.at(-1).targetISO3, 'USA');

    // Now domestic -> open atlas button switches to tab-world
    const prevWorld = worldTabClicks;
    eduBody.querySelector('#btn-edu-open-atlas').click();
    assert.equal(worldTabClicks, prevWorld + 1);
    assert.equal(eduDlg.open, false);

    openEducationEnrollModal(eduData, onApply, onRefreshEdu);
    const degSel = eduBody.querySelector('#edu-deg-select');
    degSel.value = 'bachelors';
    degSel.dispatchEvent('change');
    await flush();
    const majSel = eduBody.querySelector('#edu-major-select');
    majSel.value = 'law';
    majSel.dispatchEvent('change');
    await flush();
    eduFoot.querySelector('[data-close="dlg-education-enroll"]').click();
    assert.equal(eduDlg.open, false);

    // 2. Property buy & mortgage modal
    const propDlg = dom.ensureEl('dlg-property-buy', 'dialog');
    const propBody = dom.ensureEl('property-buy-modal-body', 'div');
    const propFoot = dom.ensureEl('property-buy-modal-foot', 'div');
    dom.ensureEl('dlg-property-buy-title', 'strong');
    const pqRefreshes = [];
    const housingMeta = {
      re_cities: [
        { city_id: '10', city_name: 'Austin', country_iso3: 'USA', is_local: true },
        { city_id: '0', city_def_id: 'berlin', city_name: 'Berlin', country_iso3: 'DEU', is_local: false },
      ],
    };
    const pqData = {
      meta: {
        city_id: 10,
        city_def_id: 'austin',
        property_class: 'residential',
        property_tier: 'apartment_1br',
        purchase_price_minor: 25000000,
        purchase_price_text: '$250,000',
        annual_rate_pct: 5.5,
        can_cash_purchase: true,
        cash_purchase_text: '$250,000',
        est_monthly_rent_text: '$1,800',
        floor_area_text: '68 m²',
      },
      items: [
        { down_pct: 20, down_payment_minor: 5000000, down_payment_text: '$50,000', monthly_payment_text: '$1,135', valid: true },
        { down_pct: 10, down_payment_minor: 2500000, down_payment_text: '$25,000', monthly_payment_text: '$1,290', valid: false, error_text: 'Credit score below minimum threshold required for 10% down' },
      ],
    };
    const onRefreshPQ = async (patch) => {
      pqRefreshes.push(patch);
      state.propQuoteDraft = { ...state.propQuoteDraft, ...patch };
    };
    state.propQuoteData = pqData;

    openPropertyBuyModal(housingMeta, pqData, onApply, onRefreshPQ);
    assert.equal(propDlg.open, true);
    assert.match(propBody.innerHTML, /cmd-locked/);

    // Trigger mortgage preset click
    propBody.querySelector('[data-mort-down="5000000"]').click();
    await flush();
    assert.equal(calls.at(-1).cmd, 'take_mortgage');
    assert.equal(calls.at(-1).payload.down_payment, 5000000);
    assert.equal(calls.at(-1).payload.rate_type, 'fixed');

    // Trigger cash purchase click
    openPropertyBuyModal(housingMeta, pqData, onApply, onRefreshPQ);
    propBody.querySelector('[data-mort-cash="1"]').click();
    await flush();
    assert.equal(calls.at(-1).cmd, 'take_mortgage');
    assert.equal(calls.at(-1).payload.cash_purchase, true);

    // Trigger city / tier / rate / term change handlers
    openPropertyBuyModal(housingMeta, pqData, onApply, onRefreshPQ);
    const citySel = propBody.querySelector('#pq-city-select');
    citySel.value = 'def:berlin';
    citySel.dispatchEvent('change');
    await flush();
    assert.equal(pqRefreshes.at(-1).cityDefId, 'berlin');

    // Also cover 100% cash preset + cashAffordable=false branch
    openPropertyBuyModal(housingMeta, {
      meta: { ...pqData.meta, can_cash_purchase: false },
      items: [{ down_pct: 100, down_payment_minor: 25000000, down_payment_text: '$250k', valid: true }],
    }, onApply, onRefreshPQ);
    propBody.querySelector('[data-mort-cash-preset="1"]').click();
    await flush();
    assert.equal(calls.at(-1).payload.cash_purchase, true);

    openPropertyBuyModal(housingMeta, {
      meta: { ...pqData.meta, can_cash_purchase: false },
      items: [],
    }, onApply, onRefreshPQ);
    assert.match(propBody.innerHTML, /cmd-locked/);
    propFoot.querySelector('[data-close="dlg-property-buy"]').click();
    assert.equal(propDlg.open, false);

    // 3. Career guide modal (regulated + nontrad + prefill jump to enrollment)
    const cgDlg = dom.ensureEl('dlg-career-guide', 'dialog');
    const cgBody = dom.ensureEl('career-guide-modal-body', 'div');
    const cgFoot = dom.ensureEl('career-guide-modal-foot', 'div');
    dom.ensureEl('dlg-career-guide-title', 'strong');
    state.bundle = { overview: { age_years: 20 } };
    state.careerGuideTab = 'regulated';

    openCareerGuideModal(eduData, onApply, onRefreshEdu);
    assert.equal(cgDlg.open, true);
    assert.match(cgBody.innerHTML, /data-guide-prefill-deg="professional"/);

    // Switch to nontrad tab
    cgBody.querySelector('[data-guide-tab="nontrad"]').click();
    assert.equal(state.careerGuideTab, 'nontrad');

    // Switch back to regulated and click prefill -> opens enrollment modal
    cgBody.querySelector('[data-guide-tab="regulated"]').click();
    cgBody.querySelector('[data-guide-prefill-deg="professional"]').click();
    await flush();
    assert.equal(state.eduDraft.degreeTier, 'professional');
    assert.equal(eduDlg.open, true);

    openCareerGuideModal(eduData, onApply, onRefreshEdu);
    cgFoot.querySelector('[data-close="dlg-career-guide"]').click();
    assert.equal(cgDlg.open, false);
  }
});

test('v450 life_career_edu & life_group: career studio/lab/sports/education/housing handlers and edge states', async () => {
  const el = dom.ensureEl('life-content', 'div');
  dom.ensureEl('dlg-career-modal', 'dialog');
  dom.ensureEl('career-modal-body', 'div');
  dom.ensureEl('career-modal-foot', 'div');
  dom.ensureEl('dlg-education-enroll', 'dialog');
  dom.ensureEl('edu-enroll-modal-body', 'div');
  dom.ensureEl('edu-enroll-modal-foot', 'div');
  dom.ensureEl('dlg-property-buy', 'dialog');
  dom.ensureEl('property-buy-modal-body', 'div');
  dom.ensureEl('property-buy-modal-foot', 'div');
  dom.ensureEl('dlg-career-guide', 'dialog');
  dom.ensureEl('career-guide-modal-body', 'div');
  dom.ensureEl('career-guide-modal-foot', 'div');

  const calls = [];
  const onApply = async (cmd, payload) => {
    calls.push({ cmd, payload });
    return true;
  };

  for (const lang of ['en', 'ru']) {
    state.lang = lang;
    dom.documentObj.documentElement.lang = lang;
    state.units = lang === 'en' ? 'imperial' : 'metric';
    state.bundle = {
      overview: { age_years: 58, country_iso3: 'USA', in_conscription: true, conscription_months_left: 9 },
      ui_visibility: { show_university: true, show_homestead: true },
      action_availability: { items: [] },
    };

    // 1. Career: conscription, employed + union + retire + side hustle + creative studio + idol + symphony + inventor lab + sports
    const views = {
      career: {
        meta: {
          career_name: 'Senior Engineer',
          salary_text: '$11,000/mo',
          education: 85,
          credit_score: 760,
          employed: true,
          in_union: true,
          job_search_active: false,
          side_hustle_id: 'freelance_consulting',
        },
        items: [
          { def_id: 'eng_lead', name: 'Lead Eng', track_id: 'tech', salary_text: '$14k', eligible: true },
          { def_id: 'ceo', name: 'CEO', sector: 'exec', salary_text: '$40k', eligible: false, block_reason: 'Need MBA' },
        ],
      },
      creative_studio: {
        meta: {
          unlocked: true,
          active_bandwidth: 14,
          total_royalties: M(420000),
          buyout_value: M(2500000),
          channel: { niche: 'tech', subscribers: 120000, ad_rev: M(180000) },
          channel_niches: [{ niche: 'tech', label: 'Tech' }],
          channel_policies: [{ policy: 'quality', label: 'Quality', current: true }],
          project_options: [
            { medium: 'book', label: 'Book', months: 6, min_budget: M(50000), min_budget_usd: 500, can_start: true },
            { medium: 'film', label: 'Film', months: 18, min_budget: M(9000000), can_start: false, block_reason: 'Low cash' },
          ],
          idol: { active: true, stage: 'group_active', stage_label: 'Active Group', fanclub_size: 42000, vocal_skill: 80, dance_skill: 75, contract_months_left: 12, trainee_debt: M(100000), can_audition: true, can_debut: true, can_comeback: true },
          symphony: { active: true, chair_label: 'Concertmaster', tier_label: 'Tier 1', monthly_stipend: M(350000), concerts_played: 18, can_audition: true },
        },
        items: [
          { medium_label: 'Novel', award_label: 'Bestseller', quality_score: 91, rights_sold: false, monthly_royalty: M(150000), lifetime_revenue: M(3200000) },
          { medium_label: 'EP', award_label: 'Gold', quality_score: 78, rights_sold: true, monthly_royalty: M(0), lifetime_revenue: M(900000) },
        ],
      },
      inventor_lab: {
        meta: {
          unlocked: true,
          active_bandwidth: 10,
          total_count: 2,
          max_prototypes: 16,
          monthly_royalty: M(300000),
          options: [
            { domain: 'robotics', label: 'Robotics', months: 12, min_budget: M(400000), min_budget_usd: 4000, can_start: true },
            { domain: 'biotech', label: 'Biotech', months: 24, min_budget: M(5000000), can_start: false, block_reason: 'Need lab' },
          ],
        },
        items: [
          { id: 'proto_1', domain_label: 'Drone', stage_label: 'Ready', months_done: 12, months_total: 12, quality_score: 88, monthly_royalty: M(0), can_commercialize: true },
          { id: 'proto_2', domain_label: 'Sensor', stage_label: 'Commercial', months_done: 6, months_total: 6, quality_score: 80, monthly_royalty: M(200000), can_commercialize: false, lifetime_revenue: M(2400000) },
        ],
      },
      sports_career: {
        meta: {
          unlocked: true,
          active: true,
          division_rank: 4,
          wins: 14,
          losses: 2,
          league_label: 'Premier',
          athletic_peak_factor: 0.92,
          peak_wear: 18,
          olympic_gold: 1,
          olympic_silver: 0,
          olympic_bronze: 1,
          olympic_pension_monthly: M(200000),
          lifetime_purse: M(8500000),
        },
        items: [{ id: 'swimming', label: 'Swimming', camp_fee: M(50000) }],
      },
    };

    calls.length = 0;
    renderLifeGroup('career', views, onApply);
    assert.match(el.innerHTML, /conscription-status-panel/);
    assert.match(el.innerHTML, /creative-studio-panel/);
    assert.match(el.innerHTML, /inventor-lab-panel/);
    assert.match(el.innerHTML, /sports-career-panel/);

    el.querySelector('#btn-toggle-job-search').click();
    el.querySelector('#btn-incorp-hustle').click();
    el.querySelector('#btn-open-hustle-modal').click();
    el.querySelector('#btn-open-creator-modal').click();
    el.querySelector('#btn-open-sports-modal').click();
    el.querySelector('[data-apply-job="eng_lead"]').click();
    el.querySelector('[data-career-act="run_job_hunt"]').click();
    el.querySelector('[data-career-act="negotiate_cola_raise"]').click();
    el.querySelector('[data-career-act="manage_union"]').click();
    el.querySelector('[data-career-act="resign_job"]').click();
    el.querySelector('[data-career-act="retire"]').click();
    el.querySelector('[data-start-creative="book"]').click();
    el.querySelector('[data-sell-catalog="1"]').click();
    el.querySelector('[data-start-proto="robotics"]').click();
    el.querySelector('[data-comm-proto="proto_1"]').click();
    el.querySelector('[data-idol-audition="mid_tier"]').click();
    el.querySelector('[data-idol-act="debut_eval"]').click();
    el.querySelector('[data-idol-act="solo_pivot"]').click();
    el.querySelector('[data-symphony-audition="violin"]').click();
    await flush();

    const cmds = new Set(calls.map((c) => c.cmd));
    for (const expected of [
      'toggle_job_search', 'incorporate_side_hustle', 'apply_job', 'run_campaign',
      'negotiate_cola_raise', 'manage_union', 'resign_job', 'retire',
      'start_creative_project', 'sell_catalog_rights', 'start_prototype',
      'commercialize_prototype', 'audition_idol', 'idol_lifecycle_action', 'audition_symphony',
    ]) {
      assert.ok(cmds.has(expected), `expected ${expected} in ${lang}`);
    }

    // Career active project + retired sports + empty jobs + child age<14 branch
    renderLifeGroup('career', {
      career: { meta: { job_search_active: false }, items: [] },
      creative_studio: { meta: { unlocked: true, active_project: { medium_label: 'Film', months_done: 3, months_total: 12, quality_score: 70 } }, items: [] },
      sports_career: { meta: { unlocked: true, active: false, retired: false, board_games: { chess_elo: 1800, go_rank: '1k' }, favorite_club: { club_id: 'metro', matches_attended: 5 } }, items: [] },
    }, onApply);
    el.querySelector('#btn-empty-start-search').click();
    assert.equal(calls.at(-1).cmd, 'toggle_job_search');

    state.bundle.overview.age_years = 10;
    renderLifeGroup('career', { career: { meta: {}, items: [] } }, onApply);
    assert.match(el.innerHTML, /16\+/);

    // 2. Education: age < 6, age 10, age 17 (enrolled, badges, credentials 3-tab, dest picker modal)
    state.bundle.overview.age_years = 4;
    renderLifeGroup('education', { education: { meta: {}, items: [] } }, onApply);
    assert.match(el.innerHTML, /6\+/);

    state.bundle.overview.age_years = 10;
    renderLifeGroup('education', {
      education: {
        meta: {
          secondary_track_label: 'STEM',
          magnet_school_label: 'Science Magnet',
          national_exam_score: 96,
          semester_exchange_label: 'Tokyo Exchange',
          h_index: 4,
          military_service_months: 240,
          military_officer_grade: 3,
          military_pension_vested: true,
          military_academy_label: 'West Point',
        },
        items: [],
      },
    }, onApply);
    assert.match(el.innerHTML, /h-index: 4/);

    state.bundle.overview.age_years = 17;
    state.credTab = '';
    const eduViews = {
      education: {
        meta: {
          country_iso3: 'USA',
          enrolled_degrees: [],
          earned_degrees: [{ tier: 'bachelors', tier_label: 'BSc', major_label: 'CS', country_iso3: 'USA' }],
          study_abroad: [{ iso3: 'DEU', country_name: 'Germany' }],
        },
        items: [{ kind: 'degree', tier: 'bachelors', label: 'BSc', eligible: true }],
      },
      credentials: {
        items: [
          { def_id: 'cpa', name: 'CPA', price: M(50000), exam_odds: 0.72, eligible_now: true },
          { def_id: 'cpa', name: 'CPA Dup', price: M(50000) },
          { def_id: 'bar', name: 'Bar', price: M(90000), blocked: true, reason: 'Need JD' },
          { def_id: 'dl', name: 'Driver License', owned: true, group: 'owned', price: M(5000) },
        ],
      },
    };
    renderLifeGroup('education', eduViews, onApply, null, { onRefreshEducation: async () => {} });
    el.querySelector('#btn-open-edu-enroll').click();
    el.querySelector('#btn-open-career-guide').click();
    el.querySelector('[data-buy-cred="cpa"]').click();
    el.querySelector('[data-edu-act="night_school"]').click();
    el.querySelector('[data-edu-act="apprenticeship"]').click();
    el.querySelector('[data-edu-act="publish_paper"]').click();
    el.querySelector('[data-edu-act="file_patent"]').click();
    el.querySelector('[data-v217-cmd="apply_military_academy"]').click();
    el.querySelector('[data-v217-cmd="take_civil_service_exam"]').click();

    // Open destination picker dialog for exchange & submit
    el.querySelector('[data-v217-cmd="apply_semester_exchange"]').click();
    const destDlg = dom.documentObj.getElementById('dlg-edu-dest-picker');
    assert.equal(destDlg.open, true);
    const destFoot = dom.documentObj.getElementById('dlg-edu-dest-picker-foot');
    destFoot.querySelector('#btn-edu-dest-submit').click();
    await flush();
    assert.equal(calls.at(-1).cmd, 'apply_semester_exchange');
    assert.equal(calls.at(-1).payload.target_iso3, 'DEU');

    // Open destination picker for gap year & cancel
    el.querySelector('[data-v217-cmd="start_gap_year"]').click();
    destFoot.querySelector('[data-close]').click();
    assert.equal(destDlg.open, false);

    // Switch credential tabs (earned / all)
    el.querySelector('[data-cred-tab="earned"]').click();
    assert.equal(state.credTab, 'earned');
    el.querySelector('[data-cred-tab="all"]').click();
    assert.equal(state.credTab, 'all');

    // 3. Housing: owned mortgages sum + paid off + lease switcher + property actions + sanctuary + homestead
    state.bundle.overview.age_years = 34;
    const housingViews = {
      housing: {
        meta: {
          mode_id: 'owned',
          housing_mode: 'Owned',
          tier: 'Family Home',
          owned_count: 2,
          commute_mode: 'car',
          lease_lock_months: 8,
          early_break_fee_text: '$1,200',
          has_living_local_parent: true,
          can_family_shelter: true,
          can_apply_basic_aid: true,
          can_enter_shelter: true,
          self_build_active: true,
          rental_options: [
            { tier: 'studio', label: 'Studio', monthly_rent_text: '$950', area_sqm: 32, deposit_text: '$1,900' },
          ],
        },
        items: [
          { kind: 'loan', monthly_payment: M(120000) },
          { kind: 'loan', monthly_payment: M(80000) },
          { kind: 'property', entity_id: 77, property_class: 'residential', name: 'Oak House', city: 'Austin', use_mode: 'primary', condition: 88, value_text: '$320k', loan_text: '$180k', is_primary: true, renovation_level: 1 },
          { kind: 'property', entity_id: 78, property_class: 'residential', name: 'Studio B', city: 'Austin', use_mode: 'rental', condition: 75, value_text: '$140k', loan_text: '—', is_primary: false, managed_by_agency: true, renovation_level: 2 },
        ],
      },
      property_quote: { meta: { purchase_price_text: '$250k', annual_rate_pct: 5.5 }, items: [] },
      sanctuary: {
        meta: {
          alt_dwellings: [{ mode: 'vanlife', label: 'Vanlife', cost_text: '$400/m', desc: 'Nomadic', current: false }],
          properties: [{ property_id: 77, name: 'Oak House', rooms: ['study'], room_labels: ['Study'], max_rooms: 3, decor_style: 'minimal', decor_label: 'Minimal' }],
          room_options: [{ kind: 'home_gym', name: 'Home Gym', cost_text: '$3,000' }],
          decor_options: [{ style: 'nordic', name: 'Nordic' }],
          homestead: { active: true, name: 'Garden', grocery_offset_pct: 25, soil_health: 92, total_harvests: 6, lifetime_market_text: '$4,200' },
          homestead_options: [{ kind: 'orchard', name: 'Orchard', cost_text: '$5,000' }],
        },
      },
    };
    calls.length = 0;
    renderLifeGroup('housing', housingViews, onApply);
    assert.match(el.innerHTML, /\$2,000/);
    el.querySelector('#btn-open-property-buy').click();
    el.querySelector('#btn-open-commute-modal').click();
    el.querySelector('[data-lease-mode="roommates"]').click();
    el.querySelector('[data-housing-cmd="apply_welfare"]').click();
    el.querySelector('[data-housing-cmd="apply_unemployment"]').click();
    el.querySelector('[data-housing-cmd="enter_shelter"]').click();
    el.querySelector('[data-housing-cmd="advance_self_build_stage"]').click();
    el.querySelector('[data-prop-act="toggle_property_rental"]').click();
    el.querySelector('[data-prop-act="set_property_rent"]').click();
    el.querySelector('[data-prop-act="repair_property"]').click();
    el.querySelector('[data-prop-act="renovate_property"]').click();
    el.querySelector('[data-prop-act="sell_property"]').click();
    el.querySelector('[data-alt-dwelling="vanlife"]').click();
    el.querySelector('[data-reno-prop="77"]').click();
    el.querySelector('[data-decor-prop="77"]').click();
    el.querySelector('[data-tend-homestead="1"]').click();
    await flush();

    const hCmds = new Set(calls.map((c) => c.cmd));
    for (const expected of [
      'change_housing', 'apply_welfare', 'enter_shelter', 'advance_self_build_stage',
      'toggle_property_rental', 'set_property_rent', 'repair_property', 'renovate_property',
      'sell_property', 'switch_alternative_dwelling', 'renovate_property_room', 'set_property_decor', 'tend_homestead',
    ]) {
      assert.ok(hCmds.has(expected), `expected housing cmd ${expected} in ${lang}`);
    }

    // Paid-off mortgage + establish_homestead + missing data skeleton + benchmarks
    renderLifeGroup('housing', {
      housing: { meta: { mode_id: 'owned', self_build_active: false }, items: [] },
      sanctuary: { meta: { properties: [{ property_id: 77, name: 'Plot', rooms: [], room_labels: [] }], homestead: { active: false }, homestead_options: [{ kind: 'orchard', name: 'Orchard', cost_text: '$5k' }] } },
    }, onApply);
    el.querySelector('[data-est-hs-prop="77"]').click();
    assert.equal(calls.at(-1).cmd, 'establish_homestead');

    renderLifeGroup('housing', {}, onApply);
    assert.match(el.innerHTML, /skel/);

    renderLifeGroup('benchmarks', {
      benchmarks: {
        country_iso3: 'USA',
        age_years: 34,
        rows: [{ label: 'Income', value_text: '$95k', cohort_pct: 78, country_pct: 72, global_pct: 94, summary_label: 'Upper' }],
      },
    }, onApply);
    assert.match(el.innerHTML, /P78/);
  }
});
