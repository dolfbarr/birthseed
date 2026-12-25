import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const assetsDir = path.resolve(__dirname, '../../internal/webui/assets');

const indexHTML = fs.readFileSync(path.join(assetsDir, 'index.html'), 'utf8');
const stylesCSS = fs.readFileSync(path.join(assetsDir, 'styles.css'), 'utf8');
const iconsSVG = fs.readFileSync(path.join(assetsDir, 'icons.svg'), 'utf8');
const desktopChromeJS = fs.readFileSync(path.join(assetsDir, 'js/desktop_chrome.js'), 'utf8');
const renderHudJS = fs.readFileSync(path.join(assetsDir, 'js/render_hud.js'), 'utf8');

test('single version indicator (#footer-version only; zero duplicate wordmark or version in Electron chrome or Left Sidebar)', () => {
  assert.match(indexHTML, /id="footer-version"/, 'index.html must expose #footer-version');
  const leftAsideMatch = indexHTML.match(/<aside class="pane pane-left"[\s\S]*?<\/aside>/);
  assert.ok(leftAsideMatch, 'left sidebar aside must exist');
  assert.doesNotMatch(leftAsideMatch[0], /version|v2\.\d+/i, 'Left Sidebar must not render a version badge');

  // UP-03/UP-10: Electron window controls integrate into unified 48px .topbar (#topbar-win-controls), zero 32px #desktop-titlebar or duplicate Birthseed wordmark
  assert.match(desktopChromeJS, /getElementById\('topbar-win-controls'\)/);
  assert.doesNotMatch(desktopChromeJS, /desktop-titlebar/, 'Electron chrome must not prepend a separate 32px #desktop-titlebar');
  assert.doesNotMatch(desktopChromeJS, /api\.version/, 'Electron chrome must not render a duplicate version string');
});

test('Unified 48px Topbar & Clean Footer: ZERO duplicate stat pills, required CTAs, Command Palette restored, New Life relocated, zero #btn-resync', () => {
  const headerMatch = indexHTML.match(/<header class="topbar"[\s\S]*?<\/header>/);
  assert.ok(headerMatch, 'header.topbar must exist');
  const topbar = headerMatch[0];

  for (const forbidden of ['id="btn-hud-hp"', 'id="btn-hud-st"', 'id="btn-hud-bw"', 'id="hud-nw-val"', 'id="ws-status"', 'id="btn-price-basis"', 'id="btn-launch"']) {
    assert.ok(!topbar.includes(forbidden), `Topbar must NOT contain ${forbidden}`);
  }

  for (const required of ['id="btn-main-menu"', 'id="btn-play"', 'id="btn-actions"', 'id="btn-save"', 'id="btn-settings"', 'id="topbar-win-controls"']) {
    assert.ok(topbar.includes(required), `Topbar must contain ${required}`);
  }
  assert.ok(!indexHTML.includes('id="btn-resync"'), 'Footer must NOT contain unexplained #btn-resync (UP-07)');
  assert.ok(indexHTML.includes('id="btn-in-progress"'), 'Footer must contain #btn-in-progress popover trigger (UP-68)');
  assert.ok(indexHTML.includes('id="btn-notifications"'), 'Footer must contain #btn-notifications bell trigger (UP-44)');
  assert.ok(indexHTML.includes('id="foot-btn-help"'), 'Footer must contain #foot-btn-help');
  assert.ok(indexHTML.includes('id="dlg-shortcuts"'), 'index.html must contain #dlg-shortcuts');
});

test('Sidebars & Chronicle structural contracts: #focus-card, NO #branches-mini, #btn-add-note + #dlg-note + #chron-scroll-sentinel', () => {
  const leftAside = indexHTML.match(/<aside class="pane pane-left"[\s\S]*?<\/aside>/)?.[0] || '';
  const rightAside = indexHTML.match(/<aside class="pane pane-right"[\s\S]*?<\/aside>/)?.[0] || '';

  assert.ok(leftAside.includes('id="focus-card"'), 'Left Sidebar must include #focus-card Monthly Focus selector');
  assert.ok(!rightAside.includes('id="branches-mini"'), 'Right Sidebar must NOT include #branches-mini Timelines card');

  assert.ok(indexHTML.includes('id="btn-add-note"'), 'Chronicle must include #btn-add-note button');
  assert.ok(indexHTML.includes('id="dlg-note"'), 'index.html must include #dlg-note modal');
  assert.ok(indexHTML.includes('id="chron-scroll-sentinel"'), 'Chronicle must include #chron-scroll-sentinel for infinite scroll');
  assert.ok(!indexHTML.includes('id="chron-note-input"'), 'Chronicle must NOT contain legacy inline #chron-note-input');
  assert.ok(!indexHTML.includes('id="btn-chron-more"'), 'Chronicle must NOT contain legacy #btn-chron-more button');
});

test('dialog.modal-dialog enforces overflow: hidden (zero double scrollbars) and icons.svg uses uniform 1.5px stroke', () => {
  const modalBlock = stylesCSS.match(/dialog\.modal-dialog\s*\{[^}]*\}/);
  assert.ok(modalBlock, 'styles.css must define dialog.modal-dialog');
  assert.match(modalBlock[0], /overflow:\s*hidden\s*;/, 'dialog.modal-dialog must set overflow: hidden');

  const symbols = Array.from(iconsSVG.matchAll(/<symbol\s+[^>]*>/g)).map((m) => m[0]);
  assert.ok(symbols.length >= 40, `expected >= 40 SVG icons, got ${symbols.length}`);
  for (const sym of symbols) {
    assert.match(sym, /stroke-width="1\.5"/, `SVG symbol missing stroke-width="1.5": ${sym}`);
  }

  const requiredIcons = [
    'i-play', 'i-pause', 'i-skip-forward', 'i-bot', 'i-search', 'i-save',
    'i-rocket', 'i-settings', 'i-book', 'i-user', 'i-coins', 'i-map',
    'i-users', 'i-star', 'i-star-filled', 'i-note', 'i-x', 'i-refresh',
    'i-palette', 'i-sliders', 'i-volume', 'i-wrench', 'i-win-min', 'i-win-max',
  ];
  for (const id of requiredIcons) {
    assert.ok(iconsSVG.includes(`id="${id}"`), `icons.svg missing required symbol ${id}`);
  }
});

test('zero legacy [Bracket] button labels or raw Unicode dingbats in index.html and render_hud.js', () => {
  const buttonMatches = Array.from(indexHTML.matchAll(/<button\b[^>]*>([\s\S]*?)<\/button>/g));
  const legacyButtons = [];
  for (const m of buttonMatches) {
    const innerText = m[1].replace(/<[^>]+>/g, '').trim();
    if (/\[[^\]]+\]/.test(innerText)) {
      legacyButtons.push(innerText);
    }
  }
  assert.deepEqual(legacyButtons, [], `legacy [Bracket] button labels found in index.html: ${legacyButtons.join(', ')}`);

  for (const dingbat of ['✦', '◇', '✎']) {
    assert.ok(!indexHTML.includes(dingbat), `raw Unicode dingbat ${dingbat} found in index.html`);
    assert.ok(!renderHudJS.includes(dingbat), `raw Unicode dingbat ${dingbat} found in render_hud.js`);
  }
});
