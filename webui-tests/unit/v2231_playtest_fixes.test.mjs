import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { formatCompactMoney } from '../../internal/webui/assets/js/i18n_ui.js';
import { buildTimelineDAGHTML, buildShareableLifeCardSVG } from '../../internal/webui/assets/js/render_viz.js';
import { state } from '../../internal/webui/assets/js/state.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const assetsDir = path.resolve(__dirname, '../../internal/webui/assets');

test('v2.23.1 formatCompactMoney formats <10,000 synthetic minor_units cleanly (fixes Waterfall --- bug)', () => {
  assert.equal(formatCompactMoney({ minor_units: '367863', symbol: 'CHF' }), 'CHF3,679');
  assert.equal(formatCompactMoney({ minor_units: '-367863', symbol: 'CHF' }), '-CHF3,679');
  assert.equal(formatCompactMoney({ minor_units: '0', symbol: '€' }), '€0.00');
  assert.equal(formatCompactMoney({ minor_units: '2500000', symbol: '$' }), '$25.0k');
  assert.equal(formatCompactMoney({ minor_units: '150000000', symbol: '€' }), '€1.50M');
});

test('v2.23.1 buildTimelineDAGHTML never connects unrelated independent root lives', () => {
  const html = buildTimelineDAGHTML([
    { id: 'life_a', name: 'Life A', head_tick: 120, parent_id: '' },
    { id: 'life_b', name: 'Life B', head_tick: 24, parent_id: '' },
    { id: 'fork_a', name: 'Fork A1', head_tick: 150, parent_id: 'life_a' },
  ], 'life_a');
  // Only 1 real parent_id edge (life_a -> fork_a), NEVER an edge between life_a and life_b
  const paths = html.match(/<path /g) || [];
  assert.equal(paths.length, 1, `expected exactly 1 parent_id edge in DAG, got ${paths.length}`);
});

test('v2.23.1 buildShareableLifeCardSVG respects Light Editorial vs Obsidian Dark themes', () => {
  const prevTheme = state.theme;
  try {
    state.theme = 'light';
    const lightSVG = buildShareableLifeCardSVG({ meta: { full_name: 'Elena Rossi', age_years: 82 } }, {}, 'en');
    assert.ok(lightSVG.includes('#f7f5f0'), 'light life card must use Stitch v2.24.0 paper canvas #f7f5f0');
    assert.ok(!lightSVG.includes('#0d1117'), 'light life card must not hardcode dark obsidian canvas');

    state.theme = 'obsidian';
    const darkSVG = buildShareableLifeCardSVG({ meta: { full_name: 'Elena Rossi', age_years: 82 } }, {}, 'en');
    assert.ok(darkSVG.includes('#0d1117'), 'obsidian life card must use Stitch v2.24.0 dark canvas #0d1117');
  } finally {
    state.theme = prevTheme;
  }
});

test('v2.23.1 Stitch 1:1 CSS tokens, floating white cards, scrollbars & modal fixes are enforced', () => {
  const css = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');
  const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  const mainJs = fs.readFileSync(path.join(assetsDir, 'js/main.js'), 'utf8');
  const stateJs = fs.readFileSync(path.join(assetsDir, 'js/state.js'), 'utf8');

  assert.ok(!css.includes('#8b877d'), 'wireframe olive border #8b877d must be removed from styles.css');
  assert.ok(css.includes('::-webkit-scrollbar'), 'custom 6px pill scrollbars must be defined in styles.css');
  assert.ok(css.includes('--chrome: #ffffff;'), 'light theme chrome must be pure white #ffffff');
  assert.ok(css.includes('dialog[open] > .modal-toast-host'), 'top-layer modal toast host CSS must be present');
  assert.ok(css.includes('.minimized-decision-banner'), 'minimized decision banner CSS must be present');
  assert.ok(html.includes('data-theme="light"'), 'index.html must default to Stitch light editorial theme');
  assert.ok(html.includes('id="minimized-decision-banner"'), 'index.html must include minimized decision banner');
  assert.ok(html.includes('id="btn-intr-minimize"'), 'interrupt modal must include Minimize button');
  assert.ok(mainJs.includes("dlg.addEventListener('mousedown'"), 'modal outside-click dismissal must use mousedown (fixes native <select> bug)');
  assert.ok(mainJs.includes('stopAutoPlay(false)'), 'opening settings/actions/launch modals must pause Auto-Play');
  assert.ok(stateJs.includes('modal-toast-host'), 'showToast must mount inside open dialog Top Layer');
});
