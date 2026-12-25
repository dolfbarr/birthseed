import test from 'node:test';
import assert from 'node:assert/strict';

import {
  uuidKey,
  safeBigInt,
  formatBigIntMinor,
  formatMoney,
  meter4,
  esc,
  mergeChronicleUnique,
  classifyTickDeltaPush,
  nextReconnectDelay,
  shouldIgnoreGlobalShortcut,
} from '../../internal/webui/assets/js/format.js';

test('safeBigInt preserves precision above Number.MAX_SAFE_INTEGER (2^53+1)', () => {
  const huge = '9007199254740993';
  assert.equal(safeBigInt({ minor_units: huge }), 9007199254740993n);
  assert.equal(safeBigInt({ minor_units: '-12345' }), -12345n);
  assert.equal(safeBigInt(null), 0n);
  assert.equal(safeBigInt({ minor_units: 'not-a-number' }), 0n);
});

test('formatBigIntMinor formats positive and negative big amounts with currency symbol', () => {
  assert.equal(formatBigIntMinor(12345600n, { symbol: '€' }), '+€123,456');
  assert.equal(formatBigIntMinor(-50000n, { display: { symbol: '₽' } }), '-₽500');
  assert.equal(formatBigIntMinor(0n, null), '+$0');
  assert.equal(formatBigIntMinor(900719925474099300n, { symbol: '$' }), '+$9,007,199,254,740,993');
});

test('formatMoney prefers display.formatted over native formatted', () => {
  assert.equal(formatMoney({ formatted: '$100', display: { formatted: '€92' } }), '€92');
  assert.equal(formatMoney({ formatted: '$100' }), '$100');
  assert.equal(formatMoney(null), '--');
});

test('meter4 clamps to [0..4] CSS segment bars with zero raw Unicode dingbats', () => {
  const m0 = meter4(0);
  const m50 = meter4(50);
  const m100 = meter4(100);
  assert.ok(m0.includes('data-filled="0"') && !/[█░]/.test(m0));
  assert.ok(m50.includes('data-filled="2"') && !/[█░]/.test(m50));
  assert.ok(m100.includes('data-filled="4"') && !/[█░]/.test(m100));
  assert.ok(meter4(150).includes('data-filled="4"'));
  assert.ok(meter4(-10).includes('data-filled="0"'));
});

test('esc neutralizes HTML injection characters', () => {
  assert.equal(esc('<script>"&\'</script>'), '&lt;script&gt;&quot;&amp;&#39;&lt;/script&gt;');
  assert.equal(esc(null), '');
});

test('mergeChronicleUnique deduplicates overlapping chronicle pages by seq', () => {
  const merged = mergeChronicleUnique(
    [{ seq: 1, text: 'a' }, { seq: 2, text: 'b' }],
    [{ seq: 2, text: 'b-dup' }, { seq: 3, text: 'c' }],
  );
  assert.deepEqual(merged.map((e) => e.seq), [1, 2, 3]);
});

test('classifyTickDeltaPush prevents duplicate refreshBundle on own sim.advance push', () => {
  assert.equal(classifyTickDeltaPush({ from_seq: 4, to_seq: 5 }, 5, false), 'skip');
  assert.equal(classifyTickDeltaPush({ from_seq: 4, to_seq: 5 }, 4, true), 'skip');
  assert.equal(classifyTickDeltaPush({ from_seq: 4, to_seq: 5 }, 4, false), 'apply');
  assert.equal(classifyTickDeltaPush({ from_seq: 6, to_seq: 7 }, 4, false), 'resync');
  assert.equal(classifyTickDeltaPush(null, 4, false), 'skip');
});

test('nextReconnectDelay applies exponential backoff capped at maxDelay', () => {
  assert.equal(nextReconnectDelay(1000, 30000), 2000);
  assert.equal(nextReconnectDelay(16000, 30000), 30000);
  assert.equal(nextReconnectDelay(30000, 30000), 30000);
});

test('shouldIgnoreGlobalShortcut blocks Space/hotkeys inside form fields and open dialogs', () => {
  assert.equal(shouldIgnoreGlobalShortcut('INPUT', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('textarea', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('SELECT', false), true);
  assert.equal(shouldIgnoreGlobalShortcut('BODY', true), true);
  assert.equal(shouldIgnoreGlobalShortcut('BODY', false), false);
});

test('uuidKey produces distinct non-empty keys', () => {
  const a = uuidKey();
  const b = uuidKey();
  assert.ok(a.length >= 8);
  assert.notEqual(a, b);
});

test('rpc() routes directly through globalThis.birthseedWasmRPC when WASM bridge is active', async () => {
  const { rpc, isWasmMode } = await import('../../internal/webui/assets/js/rpc.js');
  assert.equal(isWasmMode(), false);
  const calls = [];
  globalThis.birthseedWasmRPC = (raw) => {
    const req = JSON.parse(raw);
    calls.push(req);
    if (req.method === 'sim.advance') {
      return JSON.stringify({
        jsonrpc: '2.0',
        id: req.id,
        error: {
          code: -32090,
          message: 'demo cap',
          data: { code: 'demo_cap_reached', max_ticks: 120 },
        },
      });
    }
    return JSON.stringify({ jsonrpc: '2.0', id: req.id, result: { sim_version: '2.5.0', mode: 'wasm' } });
  };
  try {
    assert.equal(isWasmMode(), true);
    const res = await rpc('session.hello', {});
    assert.equal(res.sim_version, '2.5.0');
    assert.equal(calls.length, 1);
    assert.equal(calls[0].method, 'session.hello');
    assert.equal(typeof calls[0].id, 'number');
    assert.ok(Number.isInteger(calls[0].id) && calls[0].id >= 1);
    await assert.rejects(
      () => rpc('sim.advance', { ticks: 1 }),
      (err) => err.code === -32090 && err.data && err.data.code === 'demo_cap_reached',
    );
  } finally {
    delete globalThis.birthseedWasmRPC;
  }
});
