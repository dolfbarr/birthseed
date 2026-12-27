import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { UI_DICT, ENUM_FALLBACKS, explainTypologyCode } from '../../internal/webui/assets/js/i18n_ui.js';
import {
  sanitizeCurrencyDisplay,
  formatAge,
  formatMoney,
  formatNominalMoney,
  formatBigIntMinor,
} from '../../internal/webui/assets/js/format.js';
import { UI_COPY, THEME_LABELS } from '../../internal/webui/assets/js/state.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const WEBUI_ASSETS_DIR = path.resolve(__dirname, '../../internal/webui/assets');
const WEBUI_JS_DIR = path.join(WEBUI_ASSETS_DIR, 'js');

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

test('Gate 3 (UP-61): ENUM_FALLBACKS has 100% EN/RU parity, zero RU English leaks, and covers critical backend enums', () => {
  const allowedLatinInRU = /\b(PDF|JSON|Markdown|Okabe-Ito|FIRE|WebAudio|RU|EN|USD|EUR|PPP|GDP|CPI|KPI|NDA|R1|R5|Esc|IT|AI|SaaS|ETF|IPO|REIT|VC|PE|NGO|VIP|FX|MNC|ICT|WHV|DNV|LGR|ESG|STEM|CEFR)\b/g;
  const requiredBackendEnums = [
    'independent', 'in_home_aide', 'assisted_living', 'family_co_residence',
    'rent', 'parents', 'roommates', 'owned_primary', 'emergency',
    'separate', 'pooled', 'proportional', 'partner_supported',
    'personality_driven', 'underworld', 'cautious', 'ambitious', 'balanced',
  ];
  const enKeys = Object.keys(ENUM_FALLBACKS.en || {}).sort();
  const ruKeys = Object.keys(ENUM_FALLBACKS.ru || {}).sort();
  assert.ok(enKeys.length >= 60, `expected >= 60 ENUM_FALLBACKS.en entries, got ${enKeys.length}`);
  assert.deepEqual(enKeys, ruKeys, 'ENUM_FALLBACKS EN/RU key parity mismatch');
  for (const req of requiredBackendEnums) {
    assert.ok(req in ENUM_FALLBACKS.en, `ENUM_FALLBACKS.en missing required backend enum "${req}"`);
    assert.ok(req in ENUM_FALLBACKS.ru, `ENUM_FALLBACKS.ru missing required backend enum "${req}"`);
  }
  const issues = [];
  for (const k of enKeys) {
    const en = String(ENUM_FALLBACKS.en[k] || '');
    const ru = String(ENUM_FALLBACKS.ru[k] || '');
    if (!en || !ru) {
      issues.push(`ENUM_FALLBACKS[${k}] has empty en/ru`);
      continue;
    }
    if (/\b[a-z]+_[a-z]+\b/.test(en)) issues.push(`ENUM_FALLBACKS.en[${k}] leaks snake_case: ${en}`);
    if (/\b[a-z]+_[a-z]+\b/.test(ru)) issues.push(`ENUM_FALLBACKS.ru[${k}] leaks snake_case: ${ru}`);
    const stripped = ru.replace(allowedLatinInRU, '');
    const latinWords = stripped.match(/[A-Za-z]{3,}/g);
    if (!/[А-Яа-яЁё]/.test(stripped) || (latinWords && latinWords.length > 0)) {
      issues.push(`ENUM_FALLBACKS.ru[${k}] has untranslated English: "${ru}"`);
    }
  }
  assert.deepEqual(issues, [], `ENUM_FALLBACKS parity/L10n issues:\n${issues.join('\n')}`);
});

function walkWebuiJs(dir, prefix = '') {
  const out = [];
  if (!fs.existsSync(dir)) return out;
  for (const ent of fs.readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    const rel = prefix ? `${prefix}/${ent.name}` : ent.name;
    const full = path.join(dir, ent.name);
    if (ent.isDirectory()) out.push(...walkWebuiJs(full, rel));
    else if (ent.isFile() && ent.name.endsWith('.js')) out.push(rel);
  }
  return out;
}

test('Gate 3 (UP-61): every static t(...) call across WebUI JS resolves in both UI_DICT.en and UI_DICT.ru', () => {
  const jsFiles = walkWebuiJs(WEBUI_JS_DIR);
  assert.ok(jsFiles.length >= 10, `expected >= 10 WebUI JS files, got ${jsFiles.length}`);
  const missing = [];
  const callRe = /(?:^|[^A-Za-z0-9_.$])t\(\s*['"]([a-zA-Z0-9_.-]+)['"]\s*[,)]/g;
  for (const fname of jsFiles) {
    const src = fs.readFileSync(path.join(WEBUI_JS_DIR, fname), 'utf8');
    let m;
    while ((m = callRe.exec(src)) !== null) {
      const key = m[1];
      if (!(key in UI_DICT.en)) missing.push(`${fname}: t('${key}') missing in UI_DICT.en`);
      if (!(key in UI_DICT.ru)) missing.push(`${fname}: t('${key}') missing in UI_DICT.ru`);
    }
  }
  assert.deepEqual(missing, [], `Missing UI_DICT keys referenced by t():\n${missing.join('\n')}`);
});

test('Gate 3 (UP-61): index.html static UI controls are wired for RU localization and Electron setLang IPC is connected', () => {
  const html = fs.readFileSync(path.join(WEBUI_ASSETS_DIR, 'index.html'), 'utf8');
  const allJS = walkWebuiJs(WEBUI_JS_DIR)
    .map((f) => fs.readFileSync(path.join(WEBUI_JS_DIR, f), 'utf8'))
    .join('\n');

  // Verify Electron setLang IPC bridge is invoked from WebUI boot & settings save.
  const mainJS = fs.readFileSync(path.join(WEBUI_JS_DIR, 'main.js'), 'utf8');
  const actionsJS = [
    fs.readFileSync(path.join(WEBUI_JS_DIR, 'actions.js'), 'utf8'),
    ...walkWebuiJs(path.join(WEBUI_JS_DIR, 'actions')).map((f) => fs.readFileSync(path.join(WEBUI_JS_DIR, 'actions', f), 'utf8')),
  ].join('\n');
  assert.match(mainJS, /birthseedDesktop(?:\?\.|\.)setLang/, 'main.js must sync language to Electron IPC on boot');
  assert.match(actionsJS, /birthseedDesktop(?:\?\.|\.)setLang/, 'actions.js must sync language to Electron IPC on save');

  // Check static elements with visible English prose in index.html that carry an id="...":
  // every static-copy element inside dialogs/chrome should be referenced in JS localization.
  const allowedStaticText = new Set([
    'BIRTHSEED', 'Birthseed', 'UTF-8', 'JSON', 'PDF', 'USD', 'EUR', 'GBP', 'JPY', 'RUB', 'CHF',
    'English', 'Русский', 'Okabe-Ito', '2026', '2000', '1980', '1960',
  ]);
  const tagRe = /<(h[1-6]|label|button|summary|th|legend|p|span|div)\b([^>]*)>([^<]+)<\/\1>/g;
  const untranslated = [];
  let m;
  while ((m = tagRe.exec(html)) !== null) {
    const [, tag, attrs, rawText] = m;
    const text = rawText.replace(/&[a-z#0-9]+;/gi, ' ').replace(/\s+/g, ' ').trim();
    if (!text || !/[A-Za-z]{3,}/.test(text)) continue;
    if (allowedStaticText.has(text)) continue;
    // Skip keyboard shortcut badges like "Space", "Esc", "Ctrl+S" or pure version placeholders
    if (/^(?:Space|Esc|Enter|Tab|Ctrl\+[A-Za-z0-9]|Birthseed v[\d.]+|English|Русский)$/i.test(text)) continue;

    const idMatch = attrs.match(/\bid="([^"]+)"/);
    if (!idMatch) {
      // Check data-* attribute selectors localized via querySelectorAll in actions.js / render_*.js
      const dataMatch = attrs.match(/\b(data-(?:[a-z-]+))="([^"]+)"/);
      if (dataMatch) {
        const [, dataAttr, dataVal] = dataMatch;
        if (allJS.includes(`[${dataAttr}="${dataVal}"]`) || (allJS.includes(dataAttr) && allJS.includes(`'${dataVal}'`)) || (allJS.includes(dataAttr) && allJS.includes(`"${dataVal}"`))) {
          continue;
        }
        untranslated.push(`<${tag} ${dataAttr}="${dataVal}"> not localized in JS: "${text.slice(0, 60)}"`);
        continue;
      }
      if (tag === 'label' || tag === 'button' || tag === 'th' || tag === 'summary' || tag === 'h2' || tag === 'h3' || tag === 'h4') {
        untranslated.push(`<${tag}> without id/data-attr: "${text.slice(0, 60)}"`);
      }
      continue;
    }
    const id = idMatch[1];
    if (!allJS.includes(id)) {
      untranslated.push(`<${tag} id="${id}"> not referenced in JS localization: "${text.slice(0, 60)}"`);
    }
  }
  assert.deepEqual(untranslated, [], `Untranslated static elements in index.html:\n${untranslated.join('\n')}`);
});

test('Gate 3 (UP-61): SVG visualizations and compact money formatting render zero English leaks in RU', async () => {
  const {
    buildFIRECurveSVG,
    buildGompertzSurvivalSVG,
    buildShareableLifeCardSVG,
  } = await import('../../internal/webui/assets/js/render_viz.js');
  const { formatCompactMoney } = await import('../../internal/webui/assets/js/i18n_ui.js');
  const { state } = await import('../../internal/webui/assets/js/state.js');
  const prevLang = state.lang;
  try {
    state.lang = 'ru';
    const compactB = formatCompactMoney({ minor_units: '250000000000', symbol: '$' });
    assert.match(compactB, /млрд/, `expected RU млрд suffix, got ${compactB}`);
    const compactM = formatCompactMoney({ minor_units: '420000000', symbol: '$' });
    assert.match(compactM, /млн/, `expected RU млн suffix, got ${compactM}`);
    const compactK = formatCompactMoney({ minor_units: '1500000', symbol: '$' });
    assert.match(compactK, /тыс/, `expected RU тыс suffix, got ${compactK}`);

    const fireSvg = buildFIRECurveSVG(
      [{ age: 32, net_worth: { minor_units: '10000000', symbol: '$' } }, { age: 52, net_worth: { minor_units: '160000000', symbol: '$' } }],
      { minor_units: '150000000', symbol: '$' },
    );
    assert.ok(!/>\s*Age\b/.test(fireSvg), 'FIRE SVG leaked English "Age" in RU');

    const gompSvg = buildGompertzSurvivalSVG({
      meta: { current_age: 35, survival_at_age: 0.96, cohort_life_expectancy: 82, country_name: 'Германия' },
      items: [{ age: 0, survival: 1 }, { age: 50, survival: 0.95 }, { age: 100, survival: 0.05 }],
    }, 'ru');
    assert.ok(!/>\s*(?:0y|50y|100y)\s*</.test(gompSvg), 'Gompertz SVG leaked English 0y/50y/100y in RU');
    assert.match(gompSvg, /50\s*л\./, 'Gompertz SVG should show RU age axis labels');

    const cardSvg = buildShareableLifeCardSVG(
      { full_name: 'Анна Соколова', age_years: 84, residence_country: 'Германия', career_title: 'Архитектор', net_worth: { formatted: '$1.2 млн' }, typology_code: 'RSKM', custom_epitaph: 'Жила ярко' },
      { full_name: 'Анна Соколова', age_years: 84, residence_country: 'Германия' },
      'ru',
    );
    assert.ok(!cardSvg.includes('IN MEMORIAM'), 'Life Card SVG leaked English IN MEMORIAM in RU');
    assert.ok(!cardSvg.includes('Deterministic'), 'Life Card SVG leaked English footer in RU');
    assert.match(cardSvg, /ПАМЯТЬ О ЖИЗНИ/, 'Life Card SVG should render RU header');
  } finally {
    state.lang = prevLang;
  }
});
