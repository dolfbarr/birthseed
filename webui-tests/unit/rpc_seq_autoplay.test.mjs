import test from 'node:test';
import assert from 'node:assert/strict';

import { makeRPCError } from '../../internal/webui/assets/js/rpc.js';
import { formatRPCError } from '../../internal/webui/assets/js/format.js';
import { state } from '../../internal/webui/assets/js/state.js';
import {
  applyCommand,
  advanceTicks,
  resolveInterrupt,
  startAutoPlay,
  stopAutoPlay,
  toggleAutopilot,
} from '../../internal/webui/assets/js/actions.js';

function installMinimalDOM() {
  const prevDoc = globalThis.document;
  const prevWin = globalThis.window;
  const elements = new Map();

  const makeEl = (id = '') => ({
    id,
    textContent: '',
    innerHTML: '',
    value: '',
    title: '',
    placeholder: '',
    disabled: false,
    open: false,
    dataset: {},
    style: {},
    children: [],
    options: [],
    classList: {
      _set: new Set(),
      add(...c) { c.forEach((x) => this._set.add(x)); },
      remove(...c) { c.forEach((x) => this._set.delete(x)); },
      toggle(c, force) {
        if (force === undefined) {
          if (this._set.has(c)) this._set.delete(c);
          else this._set.add(c);
        } else if (force) this._set.add(c);
        else this._set.delete(c);
      },
      contains(c) { return this._set.has(c); },
    },
    setAttribute() {},
    removeAttribute() {},
    addEventListener() {},
    appendChild(child) { this.children.push(child); return child; },
    remove() {},
    showModal() { this.open = true; },
    close() { this.open = false; },
    querySelectorAll() { return []; },
    querySelector() { return null; },
  });

  globalThis.document = {
    documentElement: { dataset: {}, style: { setProperty() {} }, classList: makeEl().classList },
    getElementById(id) {
      if (!elements.has(id)) elements.set(id, makeEl(id));
      return elements.get(id);
    },
    querySelectorAll() { return []; },
    querySelector() { return null; },
    createElement() { return makeEl(); },
  };
  globalThis.window = globalThis.window || {};

  return {
    elements,
    restore() {
      globalThis.document = prevDoc;
      globalThis.window = prevWin;
    },
  };
}

function makeMockBundle(overrides = {}) {
  return {
    overview: {
      tick: 5,
      date: '2026-06',
      full_name: 'Test Citizen',
      age_years: 22,
      alive: true,
      health: 92,
      stress: 14,
      bandwidth_used: 20,
      bandwidth_total: 100,
      focus: 'upskill',
      net_worth_reserve: { minor_units: '150000', formatted: '$1,500', symbol: '$' },
      cash_local: { minor_units: '150000', formatted: '$1,500', symbol: '$' },
      monthly_income: { minor_units: '25000', formatted: '$250', symbol: '$' },
      monthly_expenses: { minor_units: '15000', formatted: '$150', symbol: '$' },
      ...(overrides.overview || {}),
    },
    portfolio: { wealth_trajectory: [], ...(overrides.portfolio || {}) },
    markets: [],
    interrupts: overrides.interrupts || [],
    vital_status: { bars: [] },
    contacts: [],
    timelines: [{ id: 'main', name: 'Main', head_tick: 5 }],
    opportunities: [],
    scenarios: [],
    chronicle: [],
  };
}

function resetSimState() {
  stopAutoPlay(false);
  state.headSeq = 10;
  state.timelineId = 'main';
  state.lang = 'en';
  state.playing = false;
  state.resumePlayAfterInterrupt = false;
  state.autopilotEnabled = false;
  state.autopilotPreset = 'balanced';
  state.advanceInFlight = false;
  state.refreshPromise = null;
  state.playSpeed = 16;
  state.activeTab = 'story';
  state.storySub = 'book';
  state.bundle = makeMockBundle();
  state.commands = [];
}

test('makeRPCError preserves code, data, message, and rawMessage', () => {
  const err = makeRPCError({
    code: -32002,
    message: 'expected_seq 10 != head_seq 12 (-32002)',
    data: { head_seq: 12 },
  });
  assert.ok(err instanceof Error);
  assert.equal(err.code, -32002);
  assert.deepEqual(err.data, { head_seq: 12 });
  assert.equal(err.rawMessage, 'expected_seq 10 != head_seq 12 (-32002)');
  assert.equal(err.message, 'expected_seq 10 != head_seq 12 (-32002)');
});

test('formatRPCError never leaks expected_seq, -32001, -32002, -32004, or [missing:] in EN or RU', () => {
  const cases = [
    makeRPCError({ code: -32002, message: 'expected_seq 4 != head_seq 7 (-32002)' }),
    makeRPCError({ code: -32004, message: 'sequence mismatch expected_seq 1 != head_seq 2 (-32004)' }),
    makeRPCError({ code: -32001, message: 'Action unavailable (-32001)' }),
    makeRPCError({ code: -32001, message: '[missing: modern.err.too_young]' }),
    makeRPCError({ code: -32003, message: 'interrupt pending (-32003)' }),
    makeRPCError({ code: -32005, message: 'ironman mode locked (-32005)' }),
    makeRPCError({ code: -32001, message: 'Need \u060b500 to proceed (-32001)' }),
  ];

  for (const lang of ['en', 'ru']) {
    for (const err of cases) {
      const out = formatRPCError(err, lang);
      assert.ok(out.length > 0, `empty message for ${err.message} (${lang})`);
      assert.doesNotMatch(out, /expected_seq/i, `leaked expected_seq: ${out}`);
      assert.doesNotMatch(out, /-3200[1-5]/, `leaked JSON-RPC code: ${out}`);
      assert.doesNotMatch(out, /\[missing:/i, `leaked missing i18n key: ${out}`);
      assert.doesNotMatch(out, /\u060b/, `leaked raw Afghani glyph: ${out}`);
    }
  }
  assert.match(formatRPCError(cases[6], 'en'), /AFN 500/);
});

test('applyCommand advances headSeq via new_seq and performs single -32002 auto-resync retry', async () => {
  const dom = installMinimalDOM();
  const prevBridge = globalThis.birthseedWasmRPC;
  resetSimState();

  const calls = [];
  let applyAttempt = 0;
  globalThis.birthseedWasmRPC = (rawReq) => {
    const req = JSON.parse(rawReq);
    calls.push({ method: req.method, params: req.params });

    if (req.method === 'sim.apply') {
      applyAttempt++;
      if (applyAttempt === 1) {
        return JSON.stringify({
          jsonrpc: '2.0',
          id: req.id,
          error: { code: -32002, message: 'expected_seq 10 != head_seq 15' },
        });
      }
      assert.equal(req.params.expected_seq, 15, 'retry must send freshly resynced head_seq');
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: { new_seq: 16, notice: { text: 'Focus updated' } },
      });
    }
    if (req.method === 'sim.resync') {
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: { head_seq: 15, timeline_id: 'main', workstation: makeMockBundle() },
      });
    }
    if (req.method === 'query.workstation_bundle') {
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: makeMockBundle() });
    }
    if (req.method === 'query.autopilot') {
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { meta: { enabled: false, preset: 'balanced' } } });
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: {} });
  };

  try {
    const ok = await applyCommand('set_focus', { focus: 'recover' });
    assert.equal(ok, true);
    assert.equal(applyAttempt, 2, 'sim.apply must retry exactly once after -32002');
    assert.equal(calls.filter((c) => c.method === 'sim.resync').length, 1, 'must resync once');
    assert.equal(state.headSeq, 16, 'state.headSeq must advance to res.new_seq');
  } finally {
    stopAutoPlay(false);
    globalThis.birthseedWasmRPC = prevBridge;
    dom.restore();
  }
});

test('advanceTicks handles -32002 single retry, pauses on interrupt with resumePlayAfterInterrupt, and resolveInterrupt auto-resumes Play', async () => {
  const dom = installMinimalDOM();
  const prevBridge = globalThis.birthseedWasmRPC;
  resetSimState();
  state.playing = true;
  state.autopilotEnabled = false;

  let advanceAttempt = 0;
  let pendingInterrupts = [];

  globalThis.birthseedWasmRPC = (rawReq) => {
    const req = JSON.parse(rawReq);
    if (req.method === 'sim.advance') {
      advanceAttempt++;
      if (advanceAttempt === 1) {
        return JSON.stringify({
          jsonrpc: '2.0',
          id: req.id,
          error: { code: -32002, message: 'expected_seq 10 != head_seq 11' },
        });
      }
      assert.equal(req.params.expected_seq, 11);
      pendingInterrupts = [{ id: 'intr-42', title: { text: 'Career Offer' }, choices: [{ id: 'accept', label: { text: 'Accept' } }] }];
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: {
          to_seq: 12,
          tick: 6,
          date: '2026-07',
          net_worth_usd: { minor_units: '160000' },
          health: 92,
          stress: 15,
          paused_by_interrupt: true,
        },
      });
    }
    if (req.method === 'sim.resync') {
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: { head_seq: 11, timeline_id: 'main', workstation: makeMockBundle({ interrupts: pendingInterrupts }) },
      });
    }
    if (req.method === 'sim.apply' && req.params.type === 'resolve_interrupt') {
      pendingInterrupts = [];
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { new_seq: 13 } });
    }
    if (req.method === 'query.workstation_bundle') {
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: makeMockBundle({ interrupts: pendingInterrupts }) });
    }
    if (req.method === 'query.autopilot') {
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { meta: { enabled: false, preset: 'balanced' } } });
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: {} });
  };

  try {
    const ok = await advanceTicks(1);
    assert.equal(ok, true);
    assert.equal(advanceAttempt, 2);
    assert.equal(state.headSeq, 12);
    assert.equal(state.playing, false, 'Play must pause when paused_by_interrupt is true');
    assert.equal(state.resumePlayAfterInterrupt, true, 'resumePlayAfterInterrupt must be armed');

    await resolveInterrupt('intr-42', 'accept');
    assert.equal(state.headSeq, 13);
    assert.equal(state.resumePlayAfterInterrupt, false);
    assert.equal(state.playing, true, 'Play must automatically resume after resolving interrupt');
  } finally {
    stopAutoPlay(false);
    globalThis.birthseedWasmRPC = prevBridge;
    dom.restore();
  }
});

test('toggleAutopilot auto-starts Play and startAutoPlay passes through pending interrupts when Autopilot is enabled', async () => {
  const dom = installMinimalDOM();
  const prevBridge = globalThis.birthseedWasmRPC;
  resetSimState();

  let autopilotServerState = false;
  let advanceCalls = 0;

  // Keep a pending interrupt in the bundle to prove Autopilot does NOT stall on it.
  const interruptFixture = [{ id: 'intr-auto-1', title: { text: 'Choice' }, choices: [{ id: 'c1', label: { text: 'Go' } }] }];

  globalThis.birthseedWasmRPC = (rawReq) => {
    const req = JSON.parse(rawReq);
    if (req.method === 'sim.apply' && req.params.type === 'toggle_autopilot') {
      autopilotServerState = Boolean(req.params.payload.enabled);
      return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { new_seq: state.headSeq + 1 } });
    }
    if (req.method === 'query.autopilot') {
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: { meta: { enabled: autopilotServerState, preset: 'balanced' } },
      });
    }
    if (req.method === 'sim.advance') {
      advanceCalls++;
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: {
          to_seq: state.headSeq + 1,
          tick: 5 + advanceCalls,
          date: `2026-0${Math.min(9, 6 + advanceCalls)}`,
          net_worth_usd: { minor_units: '150000' },
          health: 92,
          stress: 14,
          paused_by_interrupt: true,
        },
      });
    }
    if (req.method === 'query.workstation_bundle') {
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        result: makeMockBundle({ interrupts: interruptFixture }),
      });
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: {} });
  };

  try {
    await toggleAutopilot();
    assert.equal(state.autopilotEnabled, true);
    assert.equal(state.playing, true, 'toggling Autopilot ON must auto-start Play');

    // Wait for stepLoop to fire >= 2 times even while bundle has pending interrupts.
    await new Promise((r) => setTimeout(r, 280));
    assert.ok(advanceCalls >= 2, `expected Autopilot stepLoop to advance through pending interrupts (>=2 ticks), got ${advanceCalls}`);
    assert.equal(state.playing, true, 'Autopilot must keep Play running through paused_by_interrupt');
  } finally {
    stopAutoPlay(false);
    globalThis.birthseedWasmRPC = prevBridge;
    dom.restore();
  }
});
