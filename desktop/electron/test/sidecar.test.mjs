import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = join(__dirname, '..');

test('electron-builder.yml configures unsigned cross-platform desktop targets and legal notices', () => {
  const cfg = readFileSync(join(rootDir, 'electron-builder.yml'), 'utf8');
  assert.match(cfg, /appId:\s*io\.github\.dolfbarr\.Birthseed/);
  assert.match(cfg, /maintainer:/);
  assert.match(cfg, /target:\s*AppImage/);
  assert.match(cfg, /target:\s*deb/);
  assert.match(cfg, /target:\s*rpm/);
  assert.match(cfg, /target:\s*dmg/);
  assert.match(cfg, /target:\s*nsis/);
  assert.match(cfg, /identity:\s*null/);
  assert.match(cfg, /signAndEditExecutable:\s*false/);
  assert.match(cfg, /EULA\.txt/);
  assert.match(cfg, /THIRD_PARTY_NOTICES\.md/);
});

test('main.ts enforces contextIsolation, sandbox, nodeIntegration:false, and loopback-only requests', () => {
  const src = readFileSync(join(rootDir, 'src', 'main.ts'), 'utf8');
  assert.match(src, /contextIsolation:\s*true/);
  assert.match(src, /sandbox:\s*true/);
  assert.match(src, /nodeIntegration:\s*false/);
  assert.match(src, /webSecurity:\s*true/);
  assert.match(src, /onBeforeRequest/);
  assert.match(src, /nativeTheme\.on\('updated'/);
  assert.match(src, /sidecar\?\.stop\(\)/);
});

test('sidecar.ts passes bearer token strictly via env var and forwards ordered workshop --pack-dir overlays', () => {
  const src = readFileSync(join(rootDir, 'src', 'sidecar.ts'), 'utf8');
  assert.match(src, /'--auth-token-env',\s*'BIRTHSEED_AUTH_TOKEN'/);
  assert.match(src, /'--ready-json'/);
  assert.match(src, /BIRTHSEED_AUTH_TOKEN:\s*this\.authToken/);
  assert.doesNotMatch(src, /'--auth-token',/);
  assert.match(src, /child\.kill\('SIGTERM'\)/);
  assert.match(src, /BIRTHSEED_WORKSHOP_DIRS/);
  assert.match(src, /'--pack-dir',\s*dir/);
});

test('preload.ts exposes only typed birthseedDesktop bridge via contextBridge', () => {
  const src = readFileSync(join(rootDir, 'src', 'preload.ts'), 'utf8');
  assert.match(src, /contextBridge\.exposeInMainWorld\('birthseedDesktop'/);
  assert.match(src, /saveTextFile/);
  assert.match(src, /openSaveFolder/);
  assert.match(src, /onNativeThemeChanged/);
});
