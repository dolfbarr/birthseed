import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const assetsRoot = path.resolve(import.meta.dirname, '../../internal/webui/assets/js');

function readPanelBundle(barrelFile, filterFn) {
  const chunks = [fs.readFileSync(path.join(assetsRoot, barrelFile), 'utf8')];
  const panelsDir = path.join(assetsRoot, 'panels');
  if (fs.existsSync(panelsDir)) {
    for (const f of fs.readdirSync(panelsDir).sort()) {
      if (f.endsWith('.js') && filterFn(f)) {
        chunks.push(fs.readFileSync(path.join(panelsDir, f), 'utf8'));
      }
    }
  }
  return chunks.join('\n');
}

test('v2.15.0 WebUI renders cohort peers & offline humanitarian NGO directory in Death Modal', () => {
  const src = readPanelBundle('render_center.js', (f) => !f.startsWith('profile_'));
  assert.match(src, /cohort_peers/);
  assert.match(src, /humanitarian_ngos/);
  assert.match(src, /The World This Life Met/);
});

test('v2.15.0 WebUI surfaces unregistered birth, statelessness, stratum, livelihood & active conflict badges', () => {
  const hudSrc = fs.readFileSync(path.join(assetsRoot, 'render_hud.js'), 'utf8');
  assert.match(hudSrc, /birth_registered/);
  assert.match(hudSrc, /stateless_cohort_id/);
  assert.match(hudSrc, /social_stratum/);
  assert.match(hudSrc, /traditional_livelihood_id/);
  assert.match(hudSrc, /active_war_kind/);
});

test('v2.15.0 WebUI exposes register_birth, become_foster_parent, accept_kinship_guardianship & estrange_relative controls', () => {
  const profSrc = readPanelBundle('render_profile.js', (f) => f.startsWith('profile_'));
  assert.match(profSrc, /register_birth/);
  assert.match(profSrc, /become_foster_parent/);
  assert.match(profSrc, /accept_kinship_guardianship/);
  assert.match(profSrc, /estrange_relative/);
});
