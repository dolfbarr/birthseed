import test from 'node:test';
import assert from 'node:assert/strict';

import { UI_DICT, explainTypologyCode } from '../../internal/webui/assets/js/i18n_ui.js';
import {
  sanitizeCurrencyDisplay,
  formatAge,
  formatMoney,
  formatNominalMoney,
  formatBigIntMinor,
} from '../../internal/webui/assets/js/format.js';
import { UI_COPY, THEME_LABELS } from '../../internal/webui/assets/js/state.js';

test('100% EN/RU dictionary key parity across UI_DICT, UI_COPY, and THEME_LABELS', () => {
  const enKeys = Object.keys(UI_DICT.en).sort();
  const ruKeys = Object.keys(UI_DICT.ru).sort();
  const missingInRU = enKeys.filter((k) => !(k in UI_DICT.ru));
  const extraInRU = ruKeys.filter((k) => !(k in UI_DICT.en));
  assert.deepEqual(missingInRU, [], `UI_DICT.ru missing keys: ${missingInRU.join(', ')}`);
  assert.deepEqual(extraInRU, [], `UI_DICT.ru has extra keys: ${extraInRU.join(', ')}`);
  assert.ok(enKeys.length >= 150, `expected >= 150 UI_DICT keys, got ${enKeys.length}`);

  assert.deepEqual(Object.keys(UI_COPY.en).sort(), Object.keys(UI_COPY.ru).sort(), 'UI_COPY key mismatch');
  assert.deepEqual(Object.keys(THEME_LABELS.en).sort(), Object.keys(THEME_LABELS.ru).sort(), 'THEME_LABELS key mismatch');
});

test('zero English prose leaks in RU dictionary values and zero raw snake_case tokens in EN/RU UI strings', () => {
  // Known proper nouns / acronyms legitimately shared in Russian technical UI.
  const allowedLatinInRU = /\b(PDF|JSON|Markdown|Okabe-Ito|FIRE|WebAudio|RU|EN|USD|EUR|PPP|GDP|CPI|KPI|NDA|R1|R5|Esc)\b/g;
  const ruLeaks = [];
  const snakeCaseLeaks = [];

  for (const [dictName, dict] of [
    ['UI_DICT', UI_DICT],
    ['UI_COPY', UI_COPY],
    ['THEME_LABELS', THEME_LABELS],
  ]) {
    for (const [k, v] of Object.entries(dict.en)) {
      if (/\b[a-z]+_[a-z]+\b/.test(String(v))) {
        snakeCaseLeaks.push(`${dictName}.en[${k}] = ${v}`);
      }
    }
    for (const [k, v] of Object.entries(dict.ru)) {
      const s = String(v);
      if (/\b[a-z]+_[a-z]+\b/.test(s)) {
        snakeCaseLeaks.push(`${dictName}.ru[${k}] = ${s}`);
      }
      // Every RU string must contain Cyrillic (unless purely numeric/acronym).
      const stripped = s.replace(allowedLatinInRU, '').replace(/[^A-Za-zА-Яа-яЁё]/g, '');
      const hasCyrillic = /[А-Яа-яЁё]/.test(stripped);
      const latinWords = s.replace(allowedLatinInRU, '').match(/[A-Za-z]{3,}/g);
      if (!hasCyrillic || (latinWords && latinWords.length > 0)) {
        ruLeaks.push(`${dictName}.ru[${k}] = "${s}"`);
      }
    }
  }

  assert.deepEqual(snakeCaseLeaks, [], `raw snake_case in UI strings:\n${snakeCaseLeaks.join('\n')}`);
  assert.deepEqual(ruLeaks, [], `untranslated English leaks in RU UI strings:\n${ruLeaks.join('\n')}`);
});

test('sanitizeCurrencyDisplay replaces all 5 Linux zero-coverage currency symbols with ASCII ISO codes', () => {
  const expected = [
    ['\u060b1,250.00', 'AFN 1,250.00'], // ؋ Afghan Afghani
    ['\u09f345,000', 'BDT 45,000'],     // ৳ Bangladeshi Taka
    ['\ufdfc900,000', 'IRR 900,000'],   // ﷼ Iranian/Yemeni Rial
    ['\u17db12,500', 'KHR 12,500'],     // ៛ Cambodian Riel
    ['\u058f80,000', 'AMD 80,000'],     // ֏ Armenian Dram
  ];
  for (const [input, want] of expected) {
    assert.equal(sanitizeCurrencyDisplay(input), want);
    assert.equal(formatMoney({ formatted: input }), want);
    assert.equal(formatNominalMoney({ formatted: input }), want);
  }
  assert.equal(formatBigIntMinor(250000n, { symbol: '\u058f' }), '+AMD 2,500');
  assert.equal(formatBigIntMinor(-10000n, { display: { symbol: '\u09f3' } }), '-BDT 100');
});

test('formatAge applies accurate Russian CLDR pluralization and compact EN formatting', () => {
  const ruCases = [
    [0, '0 лет'],
    [1, '1 год'],
    [2, '2 года'],
    [3, '3 года'],
    [4, '4 года'],
    [5, '5 лет'],
    [11, '11 лет'],
    [12, '12 лет'],
    [14, '14 лет'],
    [21, '21 год'],
    [22, '22 года'],
    [25, '25 лет'],
    [72, '72 года'],
    [101, '101 год'],
    [111, '111 лет'],
  ];
  for (const [age, want] of ruCases) {
    assert.equal(formatAge(age, 'ru'), want, `formatAge(${age}, 'ru')`);
  }
  assert.equal(formatAge(0, 'en'), '0y');
  assert.equal(formatAge(1, 'en'), '1y');
  assert.equal(formatAge(72, 'en'), '72y');
});

test('explainTypologyCode decodes all 4 axes in EN and RU and handles invalid inputs', () => {
  const en1 = explainTypologyCode('RSKM', 'en');
  assert.match(en1, /R · Rooted/);
  assert.match(en1, /S · Steady/);
  assert.match(en1, /K · Kinship/);
  assert.match(en1, /M · Mastery/);

  const en2 = explainTypologyCode('gbac', 'en');
  assert.match(en2, /G · Global/);
  assert.match(en2, /B · Bold Venture/);
  assert.match(en2, /A · Ambition/);
  assert.match(en2, /C · Cause & Meaning/);

  const ru1 = explainTypologyCode('RSKM', 'ru');
  assert.match(ru1, /R · Укоренённость/);
  assert.match(ru1, /S · Стабильность/);
  assert.match(ru1, /K · Семья и близкие/);
  assert.match(ru1, /M · Мастерство/);

  const ru2 = explainTypologyCode('GBAC', 'ru');
  assert.match(ru2, /G · Глобальный горизонт/);
  assert.match(ru2, /B · Смелый риск/);
  assert.match(ru2, /A · Масштаб и амбиции/);
  assert.match(ru2, /C · Служение и созидание/);

  assert.equal(explainTypologyCode('', 'en'), '');
  assert.equal(explainTypologyCode('RSK', 'ru'), '');
});
