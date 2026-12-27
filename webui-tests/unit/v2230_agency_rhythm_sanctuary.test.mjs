import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

test('v2.23.0 Wave N WebUI Life Rhythm, Wishes/Vows, Rituals, Sanctuary & zero new top-level tabs', () => {
  const html = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/index.html'), 'utf8');
  // Strictly zero new top-level tabs (still exactly 5 primary workspace tabs: Story, Life, Money, World, People & Power).
  const topTabs = html.match(/id="tab-[a-z]+"[^>]*role="tab"/g) || [];
  assert.equal(topTabs.length, 5, `expected exactly 5 top-level tabs, got ${topTabs.length}`);

  const panelsDir = path.join(repoRoot, 'internal/webui/assets/js/panels');
  const readPanels = (barrel, pred) => [
    fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js', barrel), 'utf8'),
    ...(fs.existsSync(panelsDir) ? fs.readdirSync(panelsDir).filter((f) => f.endsWith('.js') && pred(f)).map((f) => fs.readFileSync(path.join(panelsDir, f), 'utf8')) : []),
  ].join('\n');

  const profileJs = readPanels('render_profile.js', (f) => f.startsWith('profile_'));
  assert.match(profileJs, /life-rhythm-card/);
  assert.match(profileJs, /set_life_rhythm/);
  assert.match(profileJs, /dismiss_whim/);
  assert.match(profileJs, /confront_fear/);
  assert.match(profileJs, /add_custom_goal/);
  assert.match(profileJs, /take_life_vow/);
  assert.match(profileJs, /resolve_vow_crossroads/);
  assert.match(profileJs, /toggle_ritual/);
  assert.match(profileJs, /start_passion_project/);
  assert.match(profileJs, /advance_passion_project/);
  assert.match(profileJs, /acquire_collection_piece/);
  assert.match(profileJs, /loan_collection_to_museum/);

  const centerJs = readPanels('render_center.js', (f) => !f.startsWith('profile_'));
  assert.match(centerJs, /sanctuary-housing-card/);
  assert.match(centerJs, /switch_alternative_dwelling/);
  assert.match(centerJs, /renovate_property_room/);
  assert.match(centerJs, /set_property_decor/);
  assert.match(centerJs, /establish_homestead/);
  assert.match(centerJs, /tend_homestead/);

  const hudJs = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js/render_hud.js'), 'utf8');
  assert.match(hudJs, /dossier-moodlets/);
  assert.match(hudJs, /ov\.moodlets/);
});

test('v2.23.0 release version parity across Electron, site, and wire TS SDK', () => {
  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'desktop/electron/package.json'), 'utf8'));
  const siteApp = fs.readFileSync(path.join(repoRoot, 'site/app.js'), 'utf8');
  const siteHtml = fs.readFileSync(path.join(repoRoot, 'site/index.html'), 'utf8');
  const wireDts = fs.readFileSync(path.join(repoRoot, 'sdk/ts/birthseed-wire.d.ts'), 'utf8');

  assert.match(pkg.version, /^(?:2\.2[3-9]|[3-9]\.\d+)\.\d+$/);
  assert.match(siteApp, /DEFAULT_TAG = 'v(?:2\.2[3-9]|[3-9]\.\d+)\.\d+'/);
  assert.match(siteHtml, /"softwareVersion": "(?:2\.2[3-9]|[3-9]\.\d+)\.\d+"/);
  assert.match(wireDts, /export interface MoodletChipDTO/);
});
