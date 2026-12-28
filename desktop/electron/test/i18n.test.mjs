import test from 'node:test';
import assert from 'node:assert/strict';
import { join, dirname } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { mkdtempSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';

const __dirname = dirname(fileURLToPath(import.meta.url));
const distDir = join(__dirname, '..', 'dist');

function extractPlaceholders(str) {
  return [...str.matchAll(/\{([a-zA-Z0-9_]+)\}/g)].map((m) => m[1]).sort();
}

test('i18n.ts has 100% EN/RU key parity, placeholder parity, and Cyrillic RU localization', async () => {
  const { ELECTRON_STRINGS, getStrings, normalizeLang, formatString } = await import(pathToFileURL(join(distDir, 'i18n.js')).href);

  const enKeys = Object.keys(ELECTRON_STRINGS.en).sort();
  const ruKeys = Object.keys(ELECTRON_STRINGS.ru).sort();
  assert.ok(enKeys.length >= 30, 'expected complete Electron shell string catalog');
  assert.deepEqual(ruKeys, enKeys, 'EN and RU catalogs must have identical keys');

  for (const key of enKeys) {
    const enVal = ELECTRON_STRINGS.en[key];
    const ruVal = ELECTRON_STRINGS.ru[key];
    assert.equal(typeof enVal, 'string', `en.${key} must be a string`);
    assert.equal(typeof ruVal, 'string', `ru.${key} must be a string`);
    assert.ok(enVal.trim().length > 0, `en.${key} must be non-empty`);
    assert.ok(ruVal.trim().length > 0, `ru.${key} must be non-empty`);
    assert.match(ruVal, /[А-Яа-яЁё]/, `ru.${key} must contain Cyrillic translation, got: ${ruVal}`);
    assert.deepEqual(
      extractPlaceholders(ruVal),
      extractPlaceholders(enVal),
      `Placeholder mismatch for key ${key}`,
    );
  }

  assert.equal(normalizeLang('ru'), 'ru');
  assert.equal(normalizeLang('ru-RU'), 'ru');
  assert.equal(normalizeLang('RU_RU'), 'ru');
  assert.equal(normalizeLang('en'), 'en');
  assert.equal(normalizeLang('en-US'), 'en');
  assert.equal(normalizeLang('fr-FR'), 'en');
  assert.equal(normalizeLang(''), 'en');
  assert.equal(normalizeLang(null), 'en');

  assert.equal(getStrings('en').saveExportTitle, ELECTRON_STRINGS.en.saveExportTitle);
  assert.equal(getStrings('ru').saveExportTitle, ELECTRON_STRINGS.ru.saveExportTitle);

  assert.equal(
    formatString('Attempt {attempt}/{maxRestarts} {unknown}', { attempt: 2, maxRestarts: 3 }),
    'Attempt 2/3 {unknown}',
  );
});

test('i18n.ts loadSavedLang & saveLangPref persist with 0600 file and 0750 directory permissions', async () => {
  const { loadSavedLang, saveLangPref } = await import(pathToFileURL(join(distDir, 'i18n.js')).href);
  const tmp = mkdtempSync(join(tmpdir(), 'bs-i18n-test-'));
  try {
    const cfgDir = join(tmp, 'prefs');
    const cfgPath = join(cfgDir, 'shell-prefs.json');

    // Missing file falls back to OS locale
    assert.equal(loadSavedLang(cfgPath, 'ru-RU'), 'ru');
    assert.equal(loadSavedLang(cfgPath, 'en-US'), 'en');

    // Save & reload
    assert.equal(saveLangPref(cfgPath, 'ru'), true);
    assert.equal(loadSavedLang(cfgPath, 'en-US'), 'ru');
    if (process.platform !== 'win32') {
      assert.equal(statSync(cfgPath).mode & 0o777, 0o600);
      assert.equal(statSync(cfgDir).mode & 0o777, 0o750);
    }

    // Switch back to en
    assert.equal(saveLangPref(cfgPath, 'en'), true);
    assert.equal(loadSavedLang(cfgPath, 'ru-RU'), 'en');

    // Corrupt JSON falls back cleanly
    writeFileSync(cfgPath, '{not valid json', 'utf8');
    assert.equal(loadSavedLang(cfgPath, 'ru-RU'), 'ru');
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});
