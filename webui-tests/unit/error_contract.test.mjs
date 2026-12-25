import test from 'node:test';
import assert from 'node:assert/strict';

import { formatRPCError } from '../../internal/webui/assets/js/format.js';
import { renderStructuredPreview } from '../../internal/webui/assets/js/render_panels.js';

const FORBIDDEN_LEAK_RE = /(?:^|\b)(?:sim:|rpc:|HTTP\s+\d{3}|invalid command|expected_seq|modern:cmd:|\[missing:|-3200\d|unknown transition step)/i;
const RAW_SNAKE_RE = /\b[a-z]{3,}_[a-z]{3,}(?:_[a-z0-9]+)*\b/;

test('error_contract: formatRPCError never leaks raw developer strings or snake_case in EN or RU', () => {
  const hostileErrors = [
    { code: -32001, message: 'sim: invalid command start_business: missing seed_capital' },
    { code: -32002, message: 'expected_seq mismatch: got 12 want 13' },
    { code: -32004, message: 'pending interrupt blocks advance' },
    { code: -32099, message: 'HTTP 500 Internal Server Error' },
    { code: 0, message: 'modern:cmd:draw_heloc failed: invalid draw_heloc plan' },
    { code: 0, message: '[missing:ui.err.unknown_transition_step]' },
    { code: 0, message: 'unknown transition step ""' },
    { code: 0, message: 'rpc: invalid_payload_field_name' },
    new Error('WebSocket disconnected'),
    new Error('RPC timeout'),
  ];

  for (const lang of ['en', 'ru']) {
    for (const err of hostileErrors) {
      const out = formatRPCError(err, lang);
      assert.equal(typeof out, 'string');
      assert.ok(out.length > 0, `empty error output for ${JSON.stringify(err)} (${lang})`);
      assert.ok(!FORBIDDEN_LEAK_RE.test(out), `leaked raw developer pattern in "${out}" (${lang}) from ${err.message}`);
      assert.ok(!RAW_SNAKE_RE.test(out), `leaked raw snake_case token in "${out}" (${lang}) from ${err.message}`);
    }
  }
});

test('error_contract: renderStructuredPreview({ valid: false }) ALWAYS disables #btn-cmd-apply', () => {
  const fakeBox = { innerHTML: '' };
  const fakeApplyBtn = { disabled: false };
  const prevDoc = globalThis.document;
  globalThis.document = {
    getElementById(id) {
      if (id === 'cmd-preview-box') return fakeBox;
      if (id === 'btn-cmd-apply') return fakeApplyBtn;
      return null;
    },
  };
  try {
    renderStructuredPreview({ valid: false, error_text: 'Insufficient cash.' });
    assert.equal(fakeApplyBtn.disabled, true, '#btn-cmd-apply MUST be disabled when prev.valid === false');
    assert.ok(fakeBox.innerHTML.includes('Insufficient cash.'));

    renderStructuredPreview({ valid: undefined, error_text: 'Preview unavailable.' });
    assert.equal(fakeApplyBtn.disabled, true, '#btn-cmd-apply MUST be disabled when prev.valid is not strictly true');

    renderStructuredPreview({ valid: true, guaranteed_deltas: [] });
    assert.equal(fakeApplyBtn.disabled, false, '#btn-cmd-apply MUST be enabled when prev.valid === true');

    renderStructuredPreview(null);
    assert.equal(fakeApplyBtn.disabled, true, '#btn-cmd-apply MUST be disabled when preview is null');
  } finally {
    globalThis.document = prevDoc;
  }
});
