import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { execFileSync } from 'node:child_process';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

const vizMod = await import(
  pathToFileURL(path.join(repoRoot, 'internal/webui/assets/js/render_viz.js')).href
);

test('v2.22.0 OKLCH hex Go/JS cross-parity, WCAG contrast & < 1.4 KB SVG emblem', () => {
  const vectors = [
    [-80, -70, -60, -75],
    [-80, 70, -60, 75],
    [80, -70, 60, -75],
    [80, 70, 60, 75],
    [1, 0, 0, 0],
    [100, 100, 100, 100],
    [-100, -100, -100, -100],
    [42, -18, 65, 33],
  ];

  // Query Go ComputeTypologyPalette directly via `go test` output or verify identical math.
  const goOut = execFileSync(
    'go',
    ['test', '-v', './internal/domain/modern', '-run', '^TestV2220ParityVectorDump$'],
    { cwd: repoRoot, encoding: 'utf8' },
  );
  const goRows = new Map();
  for (const line of goOut.split('\n')) {
    const m = line.match(/PARITY_VECTOR\s+(\S+)\s+(#[0-9a-f]{6})\s+(#[0-9a-f]{6})\s+(#[0-9a-f]{6})\s+(#[0-9a-f]{6})/);
    if (m) {
      goRows.set(m[1], {
        dark_primary: m[2],
        dark_accent: m[3],
        light_primary: m[4],
        light_accent: m[5],
      });
    }
  }
  assert.equal(goRows.size, vectors.length, `expected ${vectors.length} Go parity vectors, got ${goRows.size}`);

  for (const v of vectors) {
    const key = v.join(',');
    const jsPal = vizMod.computeTypologyPalette(v);
    const goPal = goRows.get(key);
    assert.ok(goPal, `missing Go parity row for ${key}`);
    assert.equal(jsPal.dark_primary, goPal.dark_primary, `dark_primary mismatch for ${key}`);
    assert.equal(jsPal.dark_accent, goPal.dark_accent, `dark_accent mismatch for ${key}`);
    assert.equal(jsPal.light_primary, goPal.light_primary, `light_primary mismatch for ${key}`);
    assert.equal(jsPal.light_accent, goPal.light_accent, `light_accent mismatch for ${key}`);

    assert.ok(vizMod.wcagContrastRatio(jsPal.dark_primary, '#0b1120') >= 7.5, `dark contrast < 7.5 for ${key}`);
    assert.ok(vizMod.wcagContrastRatio(jsPal.light_primary, '#f8fafc') >= 6.0, `light contrast < 6.0 for ${key}`);

    const svg = vizMod.buildTypologyEmblemSVG(v, null, true);
    assert.ok(Buffer.byteLength(svg, 'utf8') < 1400, `SVG for ${key} exceeds 1.4 KB (${Buffer.byteLength(svg, 'utf8')} bytes)`);
    assert.match(svg, /viewBox="0 0 120 120"/);
    assert.match(svg, /<use href="#tp/);
  }
});

test('v2.22.0 3,000-life Village of Past Lives virtualized diorama render speed & Printable PDF Life Album', () => {
  const styles = ['cottage', 'villa', 'tower', 'garden_monument', 'lighthouse'];
  const eras = ['1960s', '1980s', '2000s', '2026+'];
  const lives = [];
  for (let i = 0; i < 3000; i++) {
    lives.push({
      id: `life_${i}`,
      full_name: `Resident ${i}`,
      birth_country_iso3: i % 2 === 0 ? 'USA' : 'JPN',
      final_country_iso3: i % 3 === 0 ? 'DEU' : 'USA',
      birth_year: 1960 + (i % 66),
      end_year: 2040 + (i % 66),
      age_years: 70 + (i % 20),
      era_band: eras[i % eras.length],
      dwelling_style: styles[i % styles.length],
      axes: [(i % 201) - 100, ((i * 7) % 201) - 100, ((i * 13) % 201) - 100, ((i * 17) % 201) - 100],
      archetype_code: 'GBAC',
    });
  }

  const t0 = performance.now();
  const html = vizMod.buildVillageDioramaSVG(lives, { page: 42, pageSize: 36, totalCount: 3000, darkMode: true, lang: 'en' });
  const elapsedMs = performance.now() - t0;
  assert.ok(elapsedMs < 50, `3,000-life Village Diorama render took ${elapsedMs.toFixed(2)}ms (want < 50ms)`);
  assert.match(html, /District 43\/84 · 3000 lives/);
  assert.match(html, /data-village-id="life_1512"/);

  const albumHTML = vizMod.buildPrintableLifeAlbumHTML({
    title: 'Memoir of Ada',
    full_name: 'Ada Horizon',
    lifespan_text: '2026–2106 (80)',
    birth_place: 'Berlin',
    current_place: 'Tokyo, Japan',
    net_worth_text: '$1,250,000',
    dynasty_generation: 2,
    typology: {
      axes: [72, 44, 58, 66],
      archetype_code: 'GBAC',
      archetype_name: 'Horizon Architect',
      archetype_desc: 'Pursues global breakthroughs.',
      axis_rows: [
        { name: 'Horizon', neg_label: 'Rooted', pos_label: 'Global', value: 72, pole_code: 'G' },
      ],
      aspiration: { axes: [60, 30, -20, 75], delta_narrative: 'Closer to kinship.' },
    },
    chapters: [{ number: 1, title: 'Early Years', years: '2026–2044', city: 'Berlin', paragraphs: ['Born in winter.'] }],
    migration_isos: ['DEU', 'JPN'],
    curves: [
      { age_years: 20, year: 2046, net_worth_usd: 15000, survival_prob: 0.99 },
      { age_years: 80, year: 2106, net_worth_usd: 1250000, survival_prob: 0.42 },
    ],
    family_nodes: [{ Name: 'Ada Horizon', RelationText: 'You', AgeYears: 80, TypologyArchetype: 'GBAC' }],
    farewells: ['Remembered for wide horizons.'],
  }, 'en');
  assert.match(albumHTML, /@page \{ size: A4/);
  assert.match(albumHTML, /Ada Horizon/);
  assert.match(albumHTML, /viewBox="0 0 120 120"/);
  assert.ok(!albumHTML.includes('.webm'), 'PDF album must never include .webm video export');
});

test('v2.22.0 Electron PDF IPC bridge and release version parity', () => {
  const mainTs = fs.readFileSync(path.join(repoRoot, 'desktop/electron/src/main.ts'), 'utf8');
  const preloadTs = fs.readFileSync(path.join(repoRoot, 'desktop/electron/src/preload.ts'), 'utf8');
  assert.match(mainTs, /birthseed:export-pdf/);
  assert.match(mainTs, /printToPDF/);
  assert.match(preloadTs, /exportPDF/);

  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'desktop/electron/package.json'), 'utf8'));
  const siteApp = fs.readFileSync(path.join(repoRoot, 'site/app.js'), 'utf8');
  const siteHtml = fs.readFileSync(path.join(repoRoot, 'site/index.html'), 'utf8');
  assert.match(pkg.version, /^(?:2\.2[2-9]|[3-9]\.\d+)\.\d+$/);
  assert.match(siteApp, /DEFAULT_TAG = 'v(?:2\.2[2-9]|[3-9]\.\d+)\.\d+'/);
  assert.match(siteHtml, /"softwareVersion": "(?:2\.2[2-9]|[3-9]\.\d+)\.\d+"/);
});
