import test from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { basename, dirname, extname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const electronRoot = join(__dirname, '..');
const srcDir = join(electronRoot, 'src');
const distDir = join(electronRoot, 'dist');

test('v4.4.0 Vite 8 Electron build config, package scripts, and strict tsconfig invariants', () => {
  const viteConfigPath = join(electronRoot, 'vite.config.ts');
  assert.equal(existsSync(viteConfigPath), true, 'desktop/electron/vite.config.ts must exist');

  const pkg = JSON.parse(readFileSync(join(electronRoot, 'package.json'), 'utf8'));
  assert.match(pkg.scripts?.build ?? '', /\bvite\s+build\b/, 'package.json "build" script must invoke vite build');
  assert.equal(
    pkg.scripts?.typecheck,
    'tsc -p tsconfig.json --noEmit',
    'package.json "typecheck" script must remain tsc --noEmit',
  );

  const tsconfig = JSON.parse(readFileSync(join(electronRoot, 'tsconfig.json'), 'utf8'));
  assert.equal(tsconfig.compilerOptions?.strict, true, 'tsconfig.json must enforce strict: true');
  assert.equal(tsconfig.compilerOptions?.allowJs, false, 'tsconfig.json must enforce allowJs: false');
});

test('v4.4.0 Vite 8 CJS preserveModules output emits 1:1 modules + sourcemaps without inlining helpers', () => {
  for (const requiredFile of ['main.js', 'main.js.map', 'preload.js', 'preload.js.map']) {
    assert.equal(
      existsSync(join(distDir, requiredFile)),
      true,
      `expected Vite build artifact dist/${requiredFile} to exist`,
    );
  }

  const srcModules = readdirSync(srcDir)
    .filter((f) => f.endsWith('.ts') && !f.endsWith('.d.ts'))
    .map((f) => basename(f, extname(f)));
  assert.ok(srcModules.length >= 10, `expected >= 10 Electron TS modules, found ${srcModules.length}`);

  for (const modName of srcModules) {
    assert.equal(existsSync(join(distDir, `${modName}.js`)), true, `missing compiled dist/${modName}.js`);
    assert.equal(existsSync(join(distDir, `${modName}.js.map`)), true, `missing sourcemap dist/${modName}.js.map`);
  }

  const mainJs = readFileSync(join(distDir, 'main.js'), 'utf8');
  assert.match(
    mainJs,
    /require\(["']\.\/security\.js["']\)/,
    'dist/main.js must require ./security.js instead of inlining security.ts',
  );
  assert.match(
    mainJs,
    /require\(["']\.\/sidecar\.js["']\)/,
    'dist/main.js must require ./sidecar.js instead of inlining sidecar.ts',
  );
  assert.doesNotMatch(
    mainJs,
    /function\s+validatePdfHtmlPayload\b/,
    'dist/main.js must not inline security.ts function definitions',
  );
  assert.doesNotMatch(
    mainJs,
    /class\s+SidecarSupervisor\b|SidecarSupervisor\s*=\s*class\b/,
    'dist/main.js must not inline sidecar.ts class definitions',
  );

  const steamJs = readFileSync(join(distDir, 'steam.js'), 'utf8');
  assert.match(
    steamJs,
    /require\(["']steamworks\.js["']\)/,
    'dist/steam.js must preserve raw CJS require("steamworks.js") for Module._load interception',
  );
});
