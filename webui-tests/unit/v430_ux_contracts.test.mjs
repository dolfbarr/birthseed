import test from 'node:test';
import assert from 'node:assert/strict';

import { formatRPCError } from '../../internal/webui/assets/js/format.js';
import { runI18nParityAudit } from '../../scripts/check_i18n_parity.mjs';

test('v430: cross-stack i18n parity, placeholder parity, and zero-orphan gate passes', () => {
  const result = runI18nParityAudit();
  assert.deepEqual(result.errors, [], `i18n parity/orphan violations:\n${result.errors.join('\n')}`);
  assert.equal(result.ok, true);
  assert.ok(result.stats.packFilePairs >= 10, 'expected >= 10 pack EN/RU YAML file pairs');
  assert.ok(result.stats.electronKeys >= 50, 'expected >= 50 Electron i18n keys');
});

test('v430: formatRPCError separates -32004 (CodePackHashMismatch) from -32002 (CodeSeqMismatch) in EN and RU', () => {
  const seqEn = formatRPCError({ code: -32002, message: 'seq mismatch' }, 'en');
  const packEn = formatRPCError({ code: -32004, message: 'pack hash mismatch' }, 'en');
  assert.notEqual(packEn, seqEn, '-32004 must not share -32002 session sync copy in EN');
  assert.match(packEn, /pack/i);

  const seqRu = formatRPCError({ code: -32002, message: 'seq mismatch' }, 'ru');
  const packRu = formatRPCError({ code: -32004, message: 'pack hash mismatch' }, 'ru');
  assert.notEqual(packRu, seqRu, '-32004 must not share -32002 session sync copy in RU');
  assert.match(packRu, /пакет/i);
});
