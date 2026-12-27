import test from 'node:test';
import assert from 'node:assert/strict';
import * as fc from 'fast-check';

import {
  esc,
  sanitizeCurrencyDisplay,
  safeBigInt,
  safeDisplayBigInt,
  formatBigIntMinor,
  formatMoneyDiff,
  convertReserveDeltaToDisplay,
  formatReserveDeltaMinor,
  formatMoney,
  formatNominalMoney,
  deflateAmountToReal2026,
  meter4,
  formatAge,
  formatMonths,
  formatBlocks,
  formatYearsLabel,
} from '../../internal/webui/assets/js/format.js';
import { resolveText } from '../../internal/webui/assets/js/ui_kit.js';
import {
  humanizeEnum,
  formatCompactMoney,
  explainTypologyCode,
} from '../../internal/webui/assets/js/i18n_ui.js';

const SCRIPT_LOCKED_GLYPHS = ['\u060b', '\u09f3', '\ufdfc', '\u17db', '\u058f'];

test('property: esc() neutralizes all HTML/XSS special characters for arbitrary unicode strings', () => {
  fc.assert(
    fc.property(fc.string({ unit: 'grapheme', maxLength: 120 }), (raw) => {
      const out = esc(raw);
      assert.equal(typeof out, 'string');
      assert.ok(!/[<>"']/.test(out), `unescaped HTML metacharacter in ${out}`);
      // Every '&' must begin one of the 5 canonical escaped entities.
      const bareAmp = out.replace(/&(amp|lt|gt|quot|#39);/g, '');
      assert.ok(!bareAmp.includes('&'), `unescaped ampersand in ${out}`);
      assert.ok(out.length >= raw.length);
    }),
    { numRuns: 250 },
  );

  // Nullish and primitive inputs never throw.
  fc.assert(
    fc.property(fc.oneof(fc.constant(null), fc.constant(undefined), fc.integer(), fc.boolean()), (v) => {
      const out = esc(v);
      assert.equal(typeof out, 'string');
      assert.ok(!/[<>"']/.test(out));
    }),
    { numRuns: 100 },
  );
});

test('property: resolveText() never throws or emits [object Object] for arbitrary nested inputs', () => {
  const nestedArb = fc.letrec((tie) => ({
    node: fc.oneof(
      { depthSize: 'small' },
      fc.constant(null),
      fc.constant(undefined),
      fc.string({ maxLength: 40 }).filter((s) => !s.includes('[object Object]')),
      fc.integer(),
      fc.boolean(),
      fc.array(tie('node'), { maxLength: 4 }),
      fc.record(
        {
          key: fc.option(fc.string({ maxLength: 20 }), { nil: undefined }),
          text: fc.option(fc.string({ maxLength: 30 }).filter((s) => !s.includes('[object Object]')), { nil: undefined }),
          label: fc.option(tie('node'), { nil: undefined }),
          title: fc.option(tie('node'), { nil: undefined }),
          name: fc.option(fc.string({ maxLength: 20 }).filter((s) => !s.includes('[object Object]')), { nil: undefined }),
          value_text: fc.option(fc.string({ maxLength: 20 }).filter((s) => !s.includes('[object Object]')), { nil: undefined }),
        },
        { requiredKeys: [] },
      ),
    ),
  })).node;

  fc.assert(
    fc.property(nestedArb, fc.string({ maxLength: 20 }).filter((s) => !s.includes('[object Object]')), (val, fallback) => {
      const out = resolveText(val, fallback);
      assert.equal(typeof out, 'string');
      assert.ok(!out.includes('[object Object]'), `leaked [object Object]: ${out}`);
    }),
    { numRuns: 300 },
  );
});

test('property: money formatters never emit NaN/undefined/Infinity or script-locked glyphs', () => {
  const symArb = fc.constantFrom('$', '€', '£', '¥', '₽', '\u060b', '\u09f3', '\ufdfc', '\u17db', '\u058f', 'CHF ');
  const langArb = fc.constantFrom('en', 'ru');

  fc.assert(
    fc.property(
      fc.bigInt({ min: -10_000_000_000_000n, max: 10_000_000_000_000n }),
      fc.bigInt({ min: -10_000_000_000_000n, max: 10_000_000_000_000n }),
      symArb,
      langArb,
      (a, b, sym, lang) => {
        const sample = {
          minor_units: a.toString(),
          symbol: sym,
          formatted: `${a < 0n ? '-' : ''}${sym}${(a < 0n ? -a : a) / 100n}.00`,
        };
        const other = {
          minor_units: b.toString(),
          symbol: sym,
          formatted: `${b < 0n ? '-' : ''}${sym}${(b < 0n ? -b : b) / 100n}.00`,
        };

        assert.equal(safeBigInt(sample), a);
        assert.equal(safeDisplayBigInt(sample), a);

        const outputs = [
          formatBigIntMinor(a, sample, true),
          formatMoneyDiff(sample, other, sample).text,
          formatMoney(sample),
          formatNominalMoney(sample),
          formatCompactMoney(sample, lang),
          formatReserveDeltaMinor(Number(a % 1_000_000_000n), sample),
          sanitizeCurrencyDisplay(`${sym}123.45`),
        ];
        for (const out of outputs) {
          assert.equal(typeof out, 'string');
          assert.ok(out.length > 0);
          assert.ok(!/\b(NaN|undefined|Infinity)\b/.test(out), `bad numeric token in ${out}`);
          for (const g of SCRIPT_LOCKED_GLYPHS) {
            assert.ok(!out.includes(g), `unreplaced script-locked glyph in ${out}`);
          }
        }

        // Exact sign check on formatBigIntMinor.
        const formatted = formatBigIntMinor(a, sample, true);
        if (a < 0n) {
          assert.ok(formatted.startsWith('-'), `expected leading '-' for ${a}, got ${formatted}`);
        } else {
          assert.ok(formatted.startsWith('+'), `expected leading '+' for ${a}, got ${formatted}`);
        }
      },
    ),
    { numRuns: 250 },
  );
});

test('property: formatMoney/formatCompactMoney/convertReserveDeltaToDisplay handle arbitrary malformed values', () => {
  fc.assert(
    fc.property(
      fc.oneof(
        fc.constant(null),
        fc.constant(undefined),
        fc.record({
          minor_units: fc.oneof(fc.string({ maxLength: 16 }), fc.constant(null), fc.constant(undefined)),
          formatted: fc.option(fc.string({ maxLength: 20 }), { nil: undefined }),
          symbol: fc.option(fc.string({ maxLength: 5 }), { nil: undefined }),
        }),
      ),
      fc.double({ noDefaultInfinity: false, noNaN: false }),
      fc.constantFrom('en', 'ru'),
      (m, delta, lang) => {
        const f1 = formatMoney(m);
        const f2 = formatCompactMoney(m, lang);
        const conv = convertReserveDeltaToDisplay(delta, m);
        assert.equal(typeof f1, 'string');
        assert.equal(typeof f2, 'string');
        assert.ok(Number.isFinite(conv.minor), `non-finite minor: ${conv.minor}`);
        assert.ok(!/\b(NaN|undefined|Infinity)\b/.test(f2), `bad compact money: ${f2}`);
      },
    ),
    { numRuns: 200 },
  );
});

test('property: enum, duration, typology, meter, and deflator formatters maintain strict invariants', () => {
  // Explicit Object.prototype pollution/lookup guard (verified fixed with Object.hasOwn in i18n_ui.js).
  for (const protoKey of ['toString', 'valueOf', 'constructor', 'hasOwnProperty', '__proto__']) {
    const res = humanizeEnum(protoKey);
    assert.equal(typeof res, 'string', `humanizeEnum(${protoKey}) must return string, got ${typeof res}`);
    assert.ok(res.length > 0);
  }
  assert.equal(humanizeEnum('toString'), 'ToString');

  fc.assert(
    fc.property(
      fc.string({ maxLength: 40 }),
      fc.double({ min: -1000, max: 10000, noNaN: false }),
      fc.double({ min: -100, max: 100, noNaN: false }),
      fc.constantFrom('en', 'ru'),
      (rawEnum, num, deflator, lang) => {
        const h = humanizeEnum(rawEnum);
        assert.equal(typeof h, 'string');
        assert.ok(h.length > 0);

        const age = formatAge(num, lang);
        const mos = formatMonths(num, lang);
        const blks = formatBlocks(num, lang);
        const yrs = formatYearsLabel(num, lang, 1);
        for (const s of [age, mos, blks, yrs]) {
          assert.equal(typeof s, 'string');
          assert.ok(!/\b(NaN|undefined|Infinity)\b/.test(s), `bad duration format: ${s}`);
        }

        const m = meter4(num);
        const match = m.match(/data-filled="(\d+)"/);
        assert.ok(match, `meter4 missing data-filled: ${m}`);
        const filled = Number(match[1]);
        assert.ok(filled >= 0 && filled <= 4, `meter4 filled=${filled} out of [0,4]`);

        const defl = deflateAmountToReal2026(10000, deflator);
        assert.equal(typeof defl, 'number');
        assert.ok(!Number.isNaN(defl), `deflateAmountToReal2026 returned NaN for ${deflator}`);

        const typ = explainTypologyCode(rawEnum, lang);
        assert.equal(typeof typ, 'string');
      },
    ),
    { numRuns: 200 },
  );
});
