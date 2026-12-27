import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

test('v2.19.0 WebUI Studio exposes progressive Disability/Neurodivergence picker and version parity', () => {
  const html = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/index.html'), 'utf8');
  const renderLaunch = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js/render_launch.js'), 'utf8');
  const actionsDir = path.join(repoRoot, 'internal/webui/assets/js/actions');
  const actions = [
    fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/js/actions.js'), 'utf8'),
    ...(fs.existsSync(actionsDir) ? fs.readdirSync(actionsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(actionsDir, f), 'utf8')) : []),
  ].join('\n');
  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'desktop/electron/package.json'), 'utf8'));
  const siteApp = fs.readFileSync(path.join(repoRoot, 'site/app.js'), 'utf8');

  assert.match(html, /id="launch-disability"/, 'index.html must include launch-disability selector');
  assert.match(renderLaunch, /launch-disability/, 'render_launch.js must populate launch-disability options');
  assert.match(actions, /disability_override/, 'actions.js must wire disability_override in studio launch DTO');
  assert.match(pkg.version, /^(?:2\.(?:19|2\d)|[3-9]\.\d+)\.\d+$/, 'desktop/electron/package.json version must be >= 2.19.0');
  assert.match(siteApp, /DEFAULT_TAG = 'v(?:2\.(?:19|2\d)|[3-9]\.\d+)\.\d+'/, 'site/app.js DEFAULT_TAG must be >= v2.19.0');
});
