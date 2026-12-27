import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const assetsDir = path.resolve(__dirname, '../../internal/webui/assets');

test('v2.16.0 Custom Birth Studio HTML includes portrait preview, name dice, wildcard roll, presets, and point-buy sliders', () => {
  const html = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
  for (const id of [
    'studio-portrait-preview',
    'studio-name-preview-en',
    'studio-name-preview-ru',
    'studio-pool-badge',
    'btn-studio-wildcard',
    'btn-roll-fullname',
    'btn-roll-given',
    'btn-roll-surname',
    'launch-given-en',
    'launch-patronym-en',
    'launch-surname1-en',
    'launch-surname2-en',
    'launch-birth-month',
    'launch-ethnicity',
    'launch-secondary-ethnicity',
    'launch-religion',
    'launch-religiosity',
    'launch-family-structure',
    'launch-multiple-birth',
    'launch-social-stratum',
    'launch-livelihood',
    'launch-birth-reg',
    'launch-studio-mode',
    'studio-pointbuy-pill',
    'launch-attr-int',
    'launch-attr-phy',
    'launch-attr-cha',
    'launch-attr-wil',
    'launch-attr-luk',
    'studio-preset-select',
    'studio-preset-name',
    'btn-studio-preset-save',
    'btn-studio-preset-delete',
  ]) {
    assert.ok(html.includes(`id="${id}"`), `missing Custom Birth Studio control id="${id}"`);
  }
});

test('v2.16.0 render_viz.js life card exports semantic version stamp', () => {
  const vizJs = fs.readFileSync(path.join(assetsDir, 'js/render_viz.js'), 'utf8');
  assert.match(vizJs, /\bv2\.\d+\.\d+\b/, 'expected semantic version stamp in render_viz.js');
});

test('v2.16.0 actions.js wires query.name_pool, query.wildcard_roll, and presets.* RPCs', () => {
  const actionsDir = path.join(assetsDir, 'js/actions');
  const actJs = [
    fs.readFileSync(path.join(assetsDir, 'js/actions.js'), 'utf8'),
    ...(fs.existsSync(actionsDir) ? fs.readdirSync(actionsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(actionsDir, f), 'utf8')) : []),
  ].join('\n');
  for (const rpcMethod of ['query.name_pool', 'query.wildcard_roll', 'presets.list', 'presets.save', 'presets.delete']) {
    assert.ok(actJs.includes(rpcMethod), `expected RPC method ${rpcMethod} in actions.js`);
  }
});
