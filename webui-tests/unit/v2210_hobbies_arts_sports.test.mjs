import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

test('v2.21.0 WebUI render_center exposes Idol, Symphony, Pro Leagues, Olympics, Go/Chess & Fandom controls', () => {
  const panelsDir = path.resolve('internal/webui/assets/js/panels');
  const src = [
    fs.readFileSync(path.resolve('internal/webui/assets/js/render_center.js'), 'utf8'),
    ...(fs.existsSync(panelsDir) ? fs.readdirSync(panelsDir).filter((f) => f.endsWith('.js')).map((f) => fs.readFileSync(path.join(panelsDir, f), 'utf8')) : []),
  ].join('\n');
  for (const token of [
    'idol-symphony-panel',
    'data-idol-audition',
    'data-idol-act',
    'data-symphony-audition',
    'data-sports-olympics',
    'pro-league-select',
    'data-pro-draft',
    'data-pro-contract',
    'data-board-tourney',
    'data-adopt-club',
    'data-attend-match',
    'audition_idol',
    'idol_lifecycle_action',
    'audition_symphony',
    'compete_olympics',
    'enter_pro_draft',
    'negotiate_sports_contract',
    'compete_board_tournament',
    'adopt_favorite_club',
    'attend_club_match',
  ]) {
    assert.ok(src.includes(token), `render_center.js missing v2.21.0 token: ${token}`);
  }
  const pkg = JSON.parse(fs.readFileSync(path.resolve('desktop/electron/package.json'), 'utf8'));
  const siteApp = fs.readFileSync(path.resolve('site/app.js'), 'utf8');
  const siteHtml = fs.readFileSync(path.resolve('site/index.html'), 'utf8');
  assert.match(pkg.version, /^(?:2\.2[1-9]|[3-9]\.\d+)\.\d+$/, 'desktop/electron/package.json version must be >= 2.21.0');
  assert.match(siteApp, /DEFAULT_TAG = 'v(?:2\.2[1-9]|[3-9]\.\d+)\.\d+'/, 'site/app.js DEFAULT_TAG must be >= v2.21.0');
  assert.match(siteHtml, /"softwareVersion": "(?:2\.2[1-9]|[3-9]\.\d+)\.\d+"/, 'site/index.html softwareVersion must be >= v2.21.0');
});
