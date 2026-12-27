import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

import { checkSiteDemoSync, readSimVersion } from '../../scripts/sync_site_demo.mjs';
import { runSiteSyncCheck } from '../../scripts/check_site_sync.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '../..');

const SITE_APP_JS = path.join(repoRoot, 'site/app.js');
const SITE_INDEX_HTML = path.join(repoRoot, 'site/index.html');
const RELEASE_YML = path.join(repoRoot, '.github/workflows/release.yml');
const ELECTRON_BUILDER_YML = path.join(repoRoot, 'desktop/electron/electron-builder.yml');

function buildMockAssets(tag, { includeRpm = true } = {}) {
  const names = [
    `birthseed_${tag}_linux_x86_64.AppImage`,
    `birthseed_${tag}_linux_amd64.deb`,
    ...(includeRpm ? [`birthseed_${tag}_linux_x86_64.rpm`] : []),
    `birthseed_${tag}_macos_arm64.dmg`,
    `birthseed_${tag}_macos_arm64.zip`,
    `birthseed_${tag}_windows_x64_setup.exe`,
    `birthseed_${tag}_windows_x64.zip`,
    `birthseed_${tag}_linux_amd64.tar.gz`,
    `birthseed_${tag}_linux_arm64.tar.gz`,
    `birthseed_${tag}_darwin_arm64.tar.gz`,
    `birthseed_${tag}_darwin_amd64.tar.gz`,
    `birthseed_${tag}_windows_amd64.zip`,
    `birthseed_${tag}_windows_arm64.zip`,
    `birthseed_${tag}_sdk.tar.gz`,
    `birthseed_${tag}.cdx.json`,
    'SHA256SUMS.txt',
    'SHA256SUMS.txt.sigstore.json',
  ];
  return names.map((name, idx) => ({
    name,
    size: 1024 * 1024 * (idx + 2),
    browser_download_url: `https://github.com/dolfbarr/birthseed/releases/download/${tag}/${name}`,
  }));
}

function makeMockElement(tag, attrs = {}) {
  const classes = new Set((attrs.class || '').split(/\s+/).filter(Boolean));
  const attrMap = new Map(Object.entries(attrs));
  const listeners = new Map();
  const children = [];
  const el = {
    tagName: tag.toUpperCase(),
    id: attrs.id || '',
    href: attrs.href || '',
    textContent: attrs.text || '',
    alt: '',
    width: 0,
    height: 0,
    children,
    classList: {
      add: (...c) => c.forEach((x) => classes.add(x)),
      remove: (...c) => c.forEach((x) => classes.delete(x)),
      toggle: (c, force) => {
        if (force === undefined) {
          if (classes.has(c)) classes.delete(c);
          else classes.add(c);
        } else if (force) {
          classes.add(c);
        } else {
          classes.delete(c);
        }
      },
      contains: (c) => classes.has(c),
    },
    getAttribute: (k) => (attrMap.has(k) ? attrMap.get(k) : null),
    setAttribute: (k, v) => {
      attrMap.set(k, String(v));
      if (k === 'href') el.href = String(v);
    },
    removeAttribute: (k) => attrMap.delete(k),
    addEventListener: (ev, fn) => {
      if (!listeners.has(ev)) listeners.set(ev, []);
      listeners.get(ev).push(fn);
    },
    click: () => {
      for (const fn of listeners.get('click') || []) fn({ preventDefault: () => {} });
    },
    querySelector: (sel) => {
      if (sel === 'span') return children.find((c) => c.tagName === 'SPAN') || null;
      if (sel === 'a.link-accent') return children.find((c) => c.tagName === 'A' && c.classList.contains('link-accent')) || null;
      if (sel === '[data-size]') return children.find((c) => c.getAttribute('data-size') !== null) || null;
      return null;
    },
    querySelectorAll: () => [],
  };
  return el;
}

function createPromoSandbox({ fetchImpl, userAgent = 'Mozilla/5.0 (X11; Linux x86_64)', platform = 'Linux x86_64', prefersDark = false }) {
  const byId = new Map();
  const allEls = [];

  const register = (tag, attrs = {}) => {
    const el = makeMockElement(tag, attrs);
    if (el.id) byId.set(el.id, el);
    allEls.push(el);
    return el;
  };

  for (const id of [
    'release-tag', 'nav-version-pill', 'footer-version-pill', 'mobile-dialog-title',
    'hero-download-btn', 'hero-download-lbl', 'hero-detected-note', 'detected-label',
    'hero-preview-img', 'hero-theme-sync-pill', 'showcase-theme-badge',
    'tui-preview-img', 'tui-shot-caption', 'tui-shot-meta',
    'theme-toggle', 'theme-toggle-lbl', 'mobile-theme-toggle', 'theme-ico-use',
    'lang-toggle', 'lang-toggle-lbl',
    'quickstart-shell', 'quickstart-platform', 'quickstart-code',
    'sha-cmd', 'cosign-cmd', 'sha-file-link', 'sigstore-link', 'sbom-link', 'sdk-link',
    'release-matrix', 'copy-sha-btn', 'copy-sha-lbl',
  ]) {
    register(id.includes('btn') || id.includes('link') ? 'a' : 'div', { id });
  }

  for (const os of ['linux', 'darwin', 'windows']) {
    register('article', { 'data-desktop-os': os });
    register('span', { 'data-rec-badge': os, class: 'hidden' });
    const pBtn = register('a', { 'data-desktop-primary': os });
    pBtn.children.push(makeMockElement('span'));
    const sBtn = register('a', { 'data-desktop-secondary': os });
    sBtn.children.push(makeMockElement('span'));
    if (os === 'linux') {
      const tBtn = register('a', { 'data-desktop-tertiary': os });
      tBtn.children.push(makeMockElement('span'));
    }
    register('span', { 'data-desktop-file': os });
    register('span', { 'data-desktop-size': os });
    register('button', { 'data-cli-os': os });
  }

  const cliTargets = [
    ['linux-amd64', 'linux'],
    ['linux-arm64', 'linux'],
    ['darwin-arm64', 'darwin'],
    ['darwin-amd64', 'darwin'],
    ['windows-amd64', 'windows'],
    ['windows-arm64', 'windows'],
  ];
  for (const [key, os] of cliTargets) {
    const tr = register('tr', { 'data-target': key, 'data-row-os': os });
    tr.children.push(makeMockElement('a', { class: 'link-accent' }));
    tr.children.push(makeMockElement('td', { 'data-size': '' }));
  }

  const querySelector = (sel) => {
    const attrEq = /^\[([a-z0-9-]+)="([^"]+)"\]$/.exec(sel);
    if (attrEq) {
      return allEls.find((e) => e.getAttribute(attrEq[1]) === attrEq[2]) || null;
    }
    const rowMatch = /^#release-matrix tr\[data-target="([^"]+)"\]$/.exec(sel);
    if (rowMatch) {
      return allEls.find((e) => e.tagName === 'TR' && e.getAttribute('data-target') === rowMatch[1]) || null;
    }
    return null;
  };

  const querySelectorAll = (sel) => {
    if (sel === '[data-cli-os]') return allEls.filter((e) => e.getAttribute('data-cli-os') !== null);
    if (sel === '.tui-tab') return [];
    if (sel === '[data-i18n]') return [];
    if (sel === 'img[data-shot-light][data-shot-dark]') return [];
    return [];
  };

  const docAttrs = new Map();
  const documentElement = {
    lang: 'en',
    setAttribute: (k, v) => docAttrs.set(k, String(v)),
    getAttribute: (k) => (docAttrs.has(k) ? docAttrs.get(k) : null),
    removeAttribute: (k) => docAttrs.delete(k),
  };

  const storage = new Map();
  const localStorage = {
    getItem: (k) => (storage.has(k) ? storage.get(k) : null),
    setItem: (k, v) => storage.set(k, String(v)),
    removeItem: (k) => storage.delete(k),
  };

  let mqChangeListener = null;
  let currentDark = prefersDark;
  const matchMedia = () => ({
    get matches() { return currentDark; },
    addEventListener: (ev, fn) => { if (ev === 'change') mqChangeListener = fn; },
  });

  const sandbox = {
    document: {
      documentElement,
      getElementById: (id) => byId.get(id) || null,
      querySelector,
      querySelectorAll,
    },
    window: {
      matchMedia,
      setTimeout: () => 0,
    },
    navigator: {
      userAgent,
      platform,
      language: 'en-US',
    },
    localStorage,
    fetch: fetchImpl,
    Array,
    Object,
    String,
    Math,
    Error,
  };
  sandbox.window.document = sandbox.document;

  const src = fs.readFileSync(SITE_APP_JS, 'utf8');
  vm.runInNewContext(src, sandbox, { filename: 'site/app.js' });

  return {
    byId,
    querySelector,
    documentElement,
    triggerSchemeChange: (dark) => {
      currentDark = dark;
      if (mqChangeListener) mqChangeListener();
    },
    flush: () => new Promise((r) => setImmediate(r)).then(() => new Promise((r) => setImmediate(r))),
  };
}

test('v4.7.0 site/app.js accepts published v2.23.0 (< DEFAULT_TAG), updates all URLs/commands, and hides missing .rpm', async () => {
  const assets = buildMockAssets('v2.23.0', { includeRpm: false });
  assert.equal(assets.length, 16);
  const assetUrls = new Set(assets.map((a) => a.browser_download_url));

  const env = createPromoSandbox({
    fetchImpl: () => Promise.resolve({
      ok: true,
      status: 200,
      json: () => Promise.resolve({ tag_name: 'v2.23.0', draft: false, assets }),
    }),
  });
  await env.flush();

  assert.equal(env.byId.get('release-tag').textContent, 'v2.23.0');
  assert.equal(env.byId.get('nav-version-pill').textContent, 'v2.23.0');
  assert.equal(env.byId.get('footer-version-pill').textContent, 'v2.23.0');

  const heroHref = env.byId.get('hero-download-btn').href;
  assert.equal(heroHref, 'https://github.com/dolfbarr/birthseed/releases/download/v2.23.0/birthseed_v2.23.0_linux_x86_64.AppImage');
  assert.ok(assetUrls.has(heroHref));

  // Missing .rpm button is hidden -> zero 404 download buttons
  const rpmBtn = env.querySelector('[data-desktop-tertiary="linux"]');
  assert.equal(rpmBtn.classList.contains('hidden'), true, '.rpm button must be hidden when absent from v2.23.0 assets');

  // Primary & secondary links on all 3 Desktop cards belong to v2.23.0 real assets
  for (const os of ['linux', 'darwin', 'windows']) {
    const p = env.querySelector(`[data-desktop-primary="${os}"]`);
    const s = env.querySelector(`[data-desktop-secondary="${os}"]`);
    assert.ok(assetUrls.has(p.href), `primary ${os} href not in v2.23.0 assets: ${p.href}`);
    assert.ok(assetUrls.has(s.href), `secondary ${os} href not in v2.23.0 assets: ${s.href}`);
    assert.equal(s.classList.contains('hidden'), false);
  }

  // Cosign & Windows SHA-256 verification commands dynamically track v2.23.0
  assert.match(env.byId.get('cosign-cmd').textContent, /@refs\/tags\/v2\.23\.0"/);
  env.querySelector('[data-cli-os="windows"]').click();
  assert.equal(
    env.byId.get('sha-cmd').textContent,
    'Get-FileHash birthseed_v2.23.0_windows_x64_setup.exe -Algorithm SHA256',
  );
});

test('v4.7.0 site/app.js upgrades to v4.7.0 / v5.0.0 (17 assets incl. .rpm) and reveals .rpm button', async () => {
  for (const tag of ['v4.7.0', 'v5.0.0']) {
    const assets = buildMockAssets(tag, { includeRpm: true });
    assert.equal(assets.length, 17);
    const assetUrls = new Set(assets.map((a) => a.browser_download_url));

    const env = createPromoSandbox({
      fetchImpl: () => Promise.resolve({
        ok: true,
        status: 200,
        json: () => Promise.resolve({ tag_name: tag, draft: false, assets }),
      }),
    });
    await env.flush();

    assert.equal(env.byId.get('release-tag').textContent, tag);
    const rpmBtn = env.querySelector('[data-desktop-tertiary="linux"]');
    assert.equal(rpmBtn.classList.contains('hidden'), false, `.rpm must be visible for ${tag}`);
    assert.equal(rpmBtn.href, `https://github.com/dolfbarr/birthseed/releases/download/${tag}/birthseed_${tag}_linux_x86_64.rpm`);
    assert.ok(assetUrls.has(rpmBtn.href));
    assert.ok(env.byId.get('cosign-cmd').textContent.includes(`@refs/tags/${tag}"`));
    env.querySelector('[data-cli-os="windows"]').click();
    assert.equal(
      env.byId.get('sha-cmd').textContent,
      `Get-FileHash birthseed_${tag}_windows_x64_setup.exe -Algorithm SHA256`,
    );
  }
});

test('v4.7.0 site/app.js gracefully falls back on draft, empty assets, or fetch failure without broken links', async () => {
  const simVersion = readSimVersion(repoRoot);
  const expectedTag = `v${simVersion}`;

  const cases = [
    () => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ tag_name: 'v9.9.9', draft: true, assets: buildMockAssets('v9.9.9') }) }),
    () => Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({ tag_name: 'v9.9.9', draft: false, assets: [] }) }),
    () => Promise.reject(new Error('network offline')),
    () => Promise.resolve({ ok: false, status: 403, json: () => Promise.resolve({}) }),
  ];

  for (const fetchImpl of cases) {
    const env = createPromoSandbox({ fetchImpl });
    await env.flush();
    assert.equal(env.byId.get('release-tag').textContent, expectedTag);
    assert.equal(
      env.byId.get('hero-download-btn').href,
      `https://github.com/dolfbarr/birthseed/releases/download/${expectedTag}/birthseed_${expectedTag}_linux_x86_64.AppImage`,
    );
    assert.equal(env.querySelector('[data-desktop-tertiary="linux"]').classList.contains('hidden'), false);
  }
});

test('v4.7.0 site/app.js never emits unbuilt desktop arch URLs on ARM64 Linux/Windows or Intel Mac & enforces explicit data-theme', async () => {
  const uaCases = [
    { userAgent: 'Mozilla/5.0 (X11; Linux aarch64)', platform: 'Linux aarch64', prefersDark: true },
    { userAgent: 'Mozilla/5.0 (Windows NT 10.0; ARM64)', platform: 'Win32', prefersDark: false },
    { userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)', platform: 'MacIntel', prefersDark: true },
  ];

  for (const cfg of uaCases) {
    const env = createPromoSandbox({
      ...cfg,
      fetchImpl: () => Promise.reject(new Error('offline')),
    });
    await env.flush();

    assert.equal(env.documentElement.getAttribute('data-theme'), cfg.prefersDark ? 'dark' : 'light');
    env.triggerSchemeChange(!cfg.prefersDark);
    assert.equal(env.documentElement.getAttribute('data-theme'), cfg.prefersDark ? 'light' : 'dark');

    const urls = [
      env.byId.get('hero-download-btn').href,
      ...['linux', 'darwin', 'windows'].flatMap((os) => [
        env.querySelector(`[data-desktop-primary="${os}"]`).href,
        env.querySelector(`[data-desktop-secondary="${os}"]`).href,
        ...(os === 'linux' ? [env.querySelector(`[data-desktop-tertiary="${os}"]`).href] : []),
      ]),
    ];
    for (const url of urls) {
      assert.doesNotMatch(url, /linux_arm64\.AppImage|linux_arm64\.deb|linux_aarch64\.rpm|macos_x64\.|windows_arm64_setup\.exe/);
    }
  }
});

test('v4.7.0 asset-contract parity: every filename in site/index.html & site/app.js matches .github/workflows/release.yml + electron-builder.yml', async () => {
  const simVersion = readSimVersion(repoRoot);
  const tag = `v${simVersion}`;

  const releaseYml = fs.readFileSync(RELEASE_YML, 'utf8');
  const ebYml = fs.readFileSync(ELECTRON_BUILDER_YML, 'utf8');

  // Parse electron-builder.yml artifactName patterns
  assert.match(ebYml, /artifactName:\s*"birthseed_v\$\{version\}_linux_\$\{arch\}\.\$\{ext\}"/);
  assert.match(ebYml, /artifactName:\s*"birthseed_v\$\{version\}_macos_\$\{arch\}\.\$\{ext\}"/);
  assert.match(ebYml, /artifactName:\s*"birthseed_v\$\{version\}_windows_\$\{arch\}\.\$\{ext\}"/);
  assert.match(ebYml, /artifactName:\s*"birthseed_v\$\{version\}_windows_\$\{arch\}_setup\.\$\{ext\}"/);

  // Parse built Desktop commands directly from .github/workflows/release.yml
  const builtAssets = new Set();
  if (/electron-builder --linux AppImage deb rpm --x64/.test(releaseYml)) {
    builtAssets.add(`birthseed_${tag}_linux_x86_64.AppImage`);
    builtAssets.add(`birthseed_${tag}_linux_amd64.deb`);
    builtAssets.add(`birthseed_${tag}_linux_x86_64.rpm`);
  }
  if (/electron-builder --mac dmg zip --arm64/.test(releaseYml)) {
    builtAssets.add(`birthseed_${tag}_macos_arm64.dmg`);
    builtAssets.add(`birthseed_${tag}_macos_arm64.zip`);
  }
  if (/electron-builder --win nsis zip --x64/.test(releaseYml)) {
    builtAssets.add(`birthseed_${tag}_windows_x64_setup.exe`);
    builtAssets.add(`birthseed_${tag}_windows_x64.zip`);
  }

  // Parse 6 CLI archives + SDK + SBOM + SHA256SUMS + Cosign bundle from release.yml
  for (const os of ['linux', 'darwin', 'windows']) {
    for (const arch of ['amd64', 'arm64']) {
      const ext = os === 'windows' ? '.zip' : '.tar.gz';
      const expectedCheck = `release-assets/birthseed_\${tag}_${os}_${arch}${ext}`;
      assert.ok(releaseYml.includes(expectedCheck), `release.yml missing check for ${expectedCheck}`);
      builtAssets.add(`birthseed_${tag}_${os}_${arch}${ext}`);
    }
  }
  assert.ok(releaseYml.includes('release-assets/birthseed_${tag}_sdk.tar.gz'));
  assert.ok(releaseYml.includes('release-assets/birthseed_${tag}.cdx.json'));
  assert.ok(releaseYml.includes('SHA256SUMS.txt.sigstore.json'));
  builtAssets.add(`birthseed_${tag}_sdk.tar.gz`);
  builtAssets.add(`birthseed_${tag}.cdx.json`);
  builtAssets.add('SHA256SUMS.txt');
  builtAssets.add('SHA256SUMS.txt.sigstore.json');

  assert.equal(builtAssets.size, 17, `Expected 17 release pipeline artifacts, got ${builtAssets.size}`);

  // Verify EVERY download URL in static site/index.html is in builtAssets
  const html = fs.readFileSync(SITE_INDEX_HTML, 'utf8');
  const htmlDownloadRe = /https:\/\/github\.com\/dolfbarr\/birthseed\/releases\/download\/([^/]+)\/([^"'\s<]+)/g;
  const seenHtmlAssets = new Set();
  for (const m of html.matchAll(htmlDownloadRe)) {
    assert.equal(m[1], tag, `site/index.html release link tag mismatch: ${m[0]}`);
    assert.ok(builtAssets.has(m[2]), `site/index.html links unbuilt release asset: ${m[2]}`);
    seenHtmlAssets.add(m[2]);
  }
  assert.equal(seenHtmlAssets.size, 17, `site/index.html must expose all 17 built release assets (got ${seenHtmlAssets.size})`);

  // Verify EVERY download URL emitted by site/app.js runtime is in builtAssets
  const env = createPromoSandbox({ fetchImpl: () => Promise.reject(new Error('offline')) });
  await env.flush();
  const runtimeLinks = [
    env.byId.get('hero-download-btn').href,
    env.byId.get('sha-file-link').href,
    env.byId.get('sigstore-link').href,
    env.byId.get('sbom-link').href,
    env.byId.get('sdk-link').href,
    ...['linux', 'darwin', 'windows'].flatMap((os) => [
      env.querySelector(`[data-desktop-primary="${os}"]`).href,
      env.querySelector(`[data-desktop-secondary="${os}"]`).href,
      ...(os === 'linux' ? [env.querySelector(`[data-desktop-tertiary="${os}"]`).href] : []),
    ]),
    ...['linux-amd64', 'linux-arm64', 'darwin-arm64', 'darwin-amd64', 'windows-amd64', 'windows-arm64'].map(
      (k) => env.querySelector(`#release-matrix tr[data-target="${k}"]`).querySelector('a.link-accent').href,
    ),
  ];
  for (const url of runtimeLinks) {
    const m = /\/releases\/download\/([^/]+)\/([^/]+)$/.exec(url);
    assert.ok(m, `Invalid release URL from site/app.js: ${url}`);
    assert.equal(m[1], tag);
    assert.ok(builtAssets.has(m[2]), `site/app.js emitted unbuilt release asset: ${m[2]}`);
  }
});

test('v4.7.0 icons.svg & favicon.svg byte-parity, DEFAULT_TAG == v<SimVersion>, sync_site_demo --check, and check_site_sync', () => {
  const simVersion = readSimVersion(repoRoot);
  const appJs = fs.readFileSync(SITE_APP_JS, 'utf8');
  assert.match(appJs, new RegExp(`DEFAULT_TAG = 'v${simVersion.replace(/\./g, '\\.')}'`));

  const webuiIcons = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/icons.svg'));
  const siteIcons = fs.readFileSync(path.join(repoRoot, 'site/assets/icons.svg'));
  assert.equal(webuiIcons.equals(siteIcons), true, 'site/assets/icons.svg must be byte-identical to internal/webui/assets/icons.svg');

  const webuiFavicon = fs.readFileSync(path.join(repoRoot, 'internal/webui/assets/favicon.svg'));
  const siteFavicon = fs.readFileSync(path.join(repoRoot, 'site/assets/favicon.svg'));
  assert.equal(webuiFavicon.equals(siteFavicon), true, 'site/assets/favicon.svg must be byte-identical to internal/webui/assets/favicon.svg');

  const demoRes = checkSiteDemoSync(repoRoot);
  assert.equal(demoRes.ok, true, demoRes.reason);

  const syncRes = runSiteSyncCheck({ root: repoRoot });
  assert.equal(syncRes.ok, true, syncRes.errors.join('\n'));
});
