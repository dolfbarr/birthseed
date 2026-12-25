import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

test('v2.20.0 WebUI Civic Panel exposes Parties, 8-Role Ladder, 3-Stage Legislation, Budget, Citizen Vote & Post-Presidency + version parity', () => {
  const renderPower = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js/render_power.js'), 'utf8');
  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'desktop/electron/package.json'), 'utf8'));
  const siteApp = fs.readFileSync(path.join(repoRoot, 'site/app.js'), 'utf8');
  const siteHtml = fs.readFileSync(path.join(repoRoot, 'site/index.html'), 'utf8');

  assert.match(renderPower, /civic-parties-table/, 'render_power.js must render political parties table');
  assert.match(renderPower, /civic-ladder-table/, 'render_power.js must render 8-role constitutional ladder');
  assert.match(renderPower, /civic-parliament-panel/, 'render_power.js must render 3-stage legislation & national budget panel');
  assert.match(renderPower, /civic-post-office-panel/, 'render_power.js must render post-presidency panel');
  assert.match(renderPower, /cast_election_vote/, 'render_power.js must wire citizen voting');
  assert.match(renderPower, /contest_primary/, 'render_power.js must wire party primaries');
  assert.match(renderPower, /found_political_party/, 'render_power.js must wire founding a party');
  assert.match(renderPower, /draft_legislation/, 'render_power.js must wire 3-stage legislation');
  assert.match(renderPower, /set_national_budget/, 'render_power.js must wire national budget');
  assert.match(renderPower, /publish_political_memoir/, 'render_power.js must wire political memoir');
  assert.match(renderPower, /establish_presidential_foundation/, 'render_power.js must wire presidential foundation');
  assert.match(renderPower, /accept_envoy_mission/, 'render_power.js must wire diplomatic envoy');

  assert.match(pkg.version, /^(?:2\.2\d|[3-9]\.\d+)\.\d+$/, 'desktop/electron/package.json version must be >= 2.20.0');
  assert.match(siteApp, /DEFAULT_TAG = 'v(?:2\.2\d|[3-9]\.\d+)\.\d+'/, 'site/app.js DEFAULT_TAG must be >= v2.20.0');
  assert.match(siteHtml, /"softwareVersion": "(?:2\.2\d|[3-9]\.\d+)\.\d+"/, 'site/index.html softwareVersion must be >= 2.20.0');
});
