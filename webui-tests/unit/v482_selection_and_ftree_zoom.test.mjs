import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import {
  bindFamilyTreeInteractions,
  bindWorldMapInteractions,
  buildFamilyTreeHTML,
  buildWorldMapSVG,
} from '../../internal/webui/assets/js/render_viz.js';
import { state } from '../../internal/webui/assets/js/state.js';

const ROOT = resolve(import.meta.dirname, '../..');

function makeFakeEl(tag, attrs = {}) {
  const listeners = new Map();
  const attrMap = new Map(Object.entries(attrs));
  const classSet = new Set((attrs.class || '').split(/\s+/).filter(Boolean));
  const el = {
    tagName: tag.toUpperCase(),
    dataset: { ...(attrs.dataset || {}) },
    textContent: attrs.textContent || '',
    clientWidth: attrs.clientWidth ?? 600,
    clientHeight: attrs.clientHeight ?? 400,
    scrollLeft: attrs.scrollLeft ?? 0,
    scrollTop: attrs.scrollTop ?? 0,
    style: {},
    classList: {
      add: (c) => classSet.add(c),
      remove: (c) => classSet.delete(c),
      contains: (c) => classSet.has(c),
    },
    getAttribute: (k) => (attrMap.has(k) ? String(attrMap.get(k)) : null),
    setAttribute: (k, v) => attrMap.set(k, String(v)),
    querySelectorAll: () => [],
    getBoundingClientRect: () => ({ left: 100, top: 80, width: el.clientWidth, height: el.clientHeight }),
    addEventListener: (type, fn) => {
      if (!listeners.has(type)) listeners.set(type, []);
      listeners.get(type).push(fn);
    },
    dispatch(type, evt = {}) {
      const fns = listeners.get(type) || [];
      for (const fn of fns) fn(evt);
    },
  };
  return el;
}

test('v4.8.2 CSS & Electron dragstart guard prevent hidden-container selection scroll while allowing prose selection', () => {
  const twInput = readFileSync(resolve(ROOT, 'design/tailwind.input.css'), 'utf8');
  const compiledCSS = readFileSync(resolve(ROOT, 'internal/webui/assets/styles.css'), 'utf8');
  const mainTS = readFileSync(resolve(ROOT, 'internal/webui/src/main.ts'), 'utf8');

  assert.match(twInput, /overflow:\s*clip;/, 'tailwind.input.css must enforce overflow: clip on root shell');
  assert.match(twInput, /user-select:\s*none;/, 'tailwind.input.css must disable chrome text selection on body');
  assert.match(twInput, /\.book-article[\s\S]*\.chron-card-body[\s\S]*user-select:\s*text;/, 'prose containers must opt into user-select: text');
  assert.match(compiledCSS, /overflow:\s*clip/, 'compiled styles.css must contain overflow: clip');
  assert.match(compiledCSS, /user-select:\s*none/, 'compiled styles.css must contain user-select: none');
  assert.match(mainTS, /addEventListener\('dragstart'/, 'main.ts must register global dragstart guard for Electron shell');
});

test('v4.8.2 buildFamilyTreeHTML emits explicit width/height/data-base-* and zoom readout badge without origin-top transform', () => {
  const html = buildFamilyTreeHTML({
    items: [
      { entity_id: 'self', name: 'Alex Morgan', relation: 'self', relation_text: 'You', age: 28, alive: true, closeness: 100 },
      { entity_id: 'mom', name: 'Elena Morgan', relation: 'mother', relation_text: 'Mother', age: 54, alive: true, closeness: 85 },
      { entity_id: 'dad', name: 'David Morgan', relation: 'father', relation_text: 'Father', age: 56, alive: true, closeness: 80 },
    ],
    meta: { edges: [{ from: 'mom', to: 'self', kind: 'parent' }, { from: 'dad', to: 'self', kind: 'parent' }] },
  });
  assert.match(html, /id="family-tree-svg"/, 'renders #family-tree-svg');
  assert.match(html, /data-base-w="\d+"/, 'emits data-base-w attribute');
  assert.match(html, /data-base-h="\d+"/, 'emits data-base-h attribute');
  assert.match(html, /width="\d+"\s+height="\d+"/, 'emits layout-accurate width and height attributes');
  assert.match(html, /id="ftree-zoom-pct"/, 'renders #ftree-zoom-pct badge');
  assert.doesNotMatch(html, /origin-top/, 'must not use CSS transform origin-top on family tree SVG');
});

test('v4.8.2 bindFamilyTreeInteractions scales SVG width/height, handles Ctrl+Wheel, fits on reset, and pans via pointer drag', async () => {
  const svg = makeFakeEl('svg', { 'data-base-w': '1000', 'data-base-h': '500' });
  const viewport = makeFakeEl('div', { class: 'ftree-viewport', clientWidth: 624, clientHeight: 400 });
  const zoomPct = makeFakeEl('span', { textContent: '100%' });
  const btnIn = makeFakeEl('button', { dataset: { ftreeZoom: 'in' } });
  const btnOut = makeFakeEl('button', { dataset: { ftreeZoom: 'out' } });
  const btnReset = makeFakeEl('button', { dataset: { ftreeZoom: 'reset' } });

  const container = {
    querySelector: (sel) => {
      if (sel === '#family-tree-svg') return svg;
      if (sel === '.ftree-viewport') return viewport;
      if (sel === '#ftree-zoom-pct') return zoomPct;
      return null;
    },
    querySelectorAll: (sel) => (sel === '[data-ftree-zoom]' ? [btnIn, btnOut, btnReset] : []),
  };

  let storedZoom = 1;
  const isPanClickSuppressed = bindFamilyTreeInteractions(
    container,
    () => storedZoom,
    (z) => { storedZoom = z; },
  );

  // Initial state: 100% -> 1000x500, no CSS transform
  assert.equal(svg.getAttribute('width'), '1000');
  assert.equal(svg.getAttribute('height'), '500');
  assert.equal(zoomPct.textContent, '100%');
  assert.equal(svg.style.transform, undefined);

  // Zoom in (+0.2 -> 1.2)
  btnIn.dispatch('click');
  assert.equal(storedZoom, 1.2);
  assert.equal(svg.getAttribute('width'), '1200');
  assert.equal(svg.getAttribute('height'), '600');
  assert.equal(zoomPct.textContent, '120%');

  // Zoom out (-0.2 -> 1.0)
  btnOut.dispatch('click');
  assert.equal(storedZoom, 1);
  assert.equal(svg.getAttribute('width'), '1000');
  assert.equal(zoomPct.textContent, '100%');

  // Ctrl+Wheel zoom in (+0.15 -> 1.15) with preventDefault
  let prevented = false;
  viewport.dispatch('wheel', {
    ctrlKey: true,
    metaKey: false,
    deltaY: -120,
    clientX: 400,
    clientY: 280,
    preventDefault: () => { prevented = true; },
  });
  assert.equal(prevented, true);
  assert.equal(storedZoom, 1.15);
  assert.equal(svg.getAttribute('width'), '1150');
  assert.equal(zoomPct.textContent, '115%');

  // Plain wheel without Ctrl/Meta must NOT hijack normal vertical scrolling
  let plainPrevented = false;
  viewport.dispatch('wheel', {
    ctrlKey: false,
    metaKey: false,
    deltaY: -120,
    clientX: 400,
    clientY: 280,
    preventDefault: () => { plainPrevented = true; },
  });
  assert.equal(plainPrevented, false);
  assert.equal(storedZoom, 1.15);

  // Reset fits wide tree (1000px inside 624px viewport => (624-24)/1000 = 0.6) and resets scroll
  btnReset.dispatch('click');
  assert.equal(storedZoom, 0.6);
  assert.equal(svg.getAttribute('width'), '600');
  assert.equal(svg.getAttribute('height'), '300');
  assert.equal(zoomPct.textContent, '60%');
  assert.equal(viewport.scrollLeft, 0);
  assert.equal(viewport.scrollTop, 0);

  // Pointer drag pan updates scrollLeft/scrollTop and suppresses post-drag click
  viewport.scrollLeft = 50;
  viewport.scrollTop = 40;
  viewport.dispatch('pointerdown', { button: 0, clientX: 200, clientY: 200 });
  viewport.dispatch('pointermove', { clientX: 160, clientY: 170 });
  assert.equal(viewport.classList.contains('is-panning'), true);
  assert.equal(viewport.scrollLeft, 90);
  assert.equal(viewport.scrollTop, 70);
  viewport.dispatch('pointerup');
  assert.equal(viewport.classList.contains('is-panning'), false);
  assert.equal(isPanClickSuppressed(), true);
  await new Promise((r) => setTimeout(r, 5));
  assert.equal(isPanClickSuppressed(), false);

  // Missing #family-tree-svg returns safe no-op predicate
  const noop = bindFamilyTreeInteractions({ querySelector: () => null, querySelectorAll: () => [] }, () => 1, () => {});
  assert.equal(noop(), false);
});

test('v4.8.2 World Atlas visa choropleth colors EU Free Move (Безвиз / Союз) and Domestic (Внутри страны) blue (var(--map-ramp-1)) and Active Visa cyan (var(--map-ramp-2))', () => {
  state.mapRegion = 'world';
  state.mapViewBox = null;
  const countries = [
    { iso3: 'BEL', name: 'Бельгия', visa_status: 'Внутри страны', stability: 85, active: true },
    { iso3: 'DEU', name: 'Германия', visa_status: 'Безвиз / Союз', stability: 88, active: true },
    { iso3: 'FRA', name: 'France', visa_status: 'Free Move', stability: 82, active: true },
    { iso3: 'GBR', name: 'Великобритания', visa_status: 'Без виз', stability: 80, active: true },
    { iso3: 'JPN', name: 'Япония', visa_status: 'Виза активна', stability: 90, active: true },
    { iso3: 'CHN', name: 'Китай', visa_status: 'Нужна виза', stability: 70, active: true },
    { iso3: 'PRK', name: 'КНДР', visa_status: 'Въезд закрыт', stability: 20, active: false },
  ];
  const html = buildWorldMapSVG(countries, 'visa', 'BEL', null);
  const fillOf = (iso) => {
    const m = html.match(new RegExp(`data-map-iso="${iso}"[^>]*fill="([^"]+)"`));
    assert.ok(m, `missing country path/marker for ${iso}`);
    return m[1];
  };
  assert.equal(fillOf('BEL'), 'var(--map-ramp-1)', 'Domestic (Внутри страны) must use map-ramp-1');
  assert.equal(fillOf('DEU'), 'var(--map-ramp-1)', 'EU Free Move RU (Безвиз / Союз) must use map-ramp-1');
  assert.equal(fillOf('FRA'), 'var(--map-ramp-1)', 'EU Free Move EN (Free Move) must use map-ramp-1');
  assert.equal(fillOf('GBR'), 'var(--map-ramp-1)', 'Visa-Free (Без виз) must use map-ramp-1');
  assert.equal(fillOf('JPN'), 'var(--map-ramp-2)', 'Visa Active RU (Виза активна) must use map-ramp-2');
  assert.equal(fillOf('CHN'), 'var(--map-ramp-4)', 'Visa Required (Нужна виза) must use map-ramp-4');
  assert.equal(fillOf('PRK'), 'var(--negative)', 'Restricted (Въезд закрыт) must use var(--negative)');
});

test('v4.8.2 World Atlas map persists zoom/pan viewBox across re-renders and clears it on Reset', () => {
  state.mapRegion = 'world';
  state.mapViewBox = null;
  const svg = makeFakeEl('svg', { viewBox: '0 0 1000 490' });
  const btnIn = makeFakeEl('button', { dataset: { mapZoom: 'in' } });
  const btnReset = makeFakeEl('button', { dataset: { mapZoom: 'reset' } });
  const btnEu = makeFakeEl('button', { dataset: { mapRegion: 'europe' } });
  const container = {
    querySelector: (sel) => (sel === '#world-map-svg' ? svg : null),
    querySelectorAll: (sel) => {
      if (sel === '[data-map-zoom]') return [btnIn, btnReset];
      if (sel === '[data-map-region]') return [btnEu];
      return [];
    },
  };
  const countries = [{ iso3: 'BEL', name: 'Belgium', visa_status: 'Domestic', stability: 85 }];
  bindWorldMapInteractions(container, countries, 'visa', () => {});

  // Zoom in twice and verify state.mapViewBox is persisted
  btnIn.dispatch('click');
  btnIn.dispatch('click');
  assert.ok(Array.isArray(state.mapViewBox) && state.mapViewBox.length === 4, 'state.mapViewBox must be saved on zoom');
  assert.ok(state.mapViewBox[2] < 600, `expected zoomed-in width < 600, got ${state.mapViewBox[2]}`);

  // Re-rendering buildWorldMapSVG (e.g., on country click or sim tick) must preserve exact viewBox!
  const rerendered = buildWorldMapSVG(countries, 'visa', 'BEL', null);
  const expectedVB = state.mapViewBox.map((v) => Number(v.toFixed(1))).join(' ');
  assert.match(rerendered, new RegExp(`viewBox="${expectedVB.replace(/\./g, '\\.')}"`), 'buildWorldMapSVG must restore persisted state.mapViewBox');

  // Reset clears state.mapViewBox back to full world view
  btnReset.dispatch('click');
  assert.equal(state.mapViewBox, null);
  assert.equal(svg.getAttribute('viewBox'), '0.0 0.0 1000.0 490.0');
});
