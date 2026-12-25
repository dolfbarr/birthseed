import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire, Module } from 'node:module';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = dirname(fileURLToPath(import.meta.url));
const preloadPath = join(__dirname, '..', 'dist', 'preload.js');
const requireCjs = createRequire(import.meta.url);

function loadPreloadWithMockElectron(bootstrapMeta) {
  const exposed = {};
  const invokeCalls = [];
  const listeners = new Map();

  const mockElectron = {
    contextBridge: {
      exposeInMainWorld(key, api) {
        exposed[key] = api;
      },
    },
    ipcRenderer: {
      sendSync(channel) {
        assert.equal(channel, 'birthseed:bootstrap');
        return bootstrapMeta;
      },
      async invoke(channel, ...args) {
        invokeCalls.push({ channel, args });
        if (channel === 'birthseed:win-is-maximized') return true;
        if (channel === 'birthseed:open-save-folder') return '/tmp/saves';
        if (channel === 'birthseed:save-text-file') return { saved: true, path: '/tmp/out.md' };
        if (channel === 'birthseed:export-pdf') return { saved: true, path: '/tmp/out.pdf' };
        if (channel === 'birthseed:get-native-theme') return 'dark';
        if (channel === 'birthseed:set-lang') return args[0];
        return undefined;
      },
      on(channel, fn) {
        const list = listeners.get(channel) ?? [];
        list.push(fn);
        listeners.set(channel, list);
      },
      removeListener(channel, fn) {
        const list = listeners.get(channel) ?? [];
        listeners.set(
          channel,
          list.filter((item) => item !== fn),
        );
      },
    },
  };

  const origLoad = Module._load;
  delete requireCjs.cache[requireCjs.resolve(preloadPath)];
  Module._load = function patchedLoad(request, parent, isMain) {
    if (request === 'electron') return mockElectron;
    return origLoad.call(this, request, parent, isMain);
  };
  try {
    requireCjs(preloadPath);
  } finally {
    Module._load = origLoad;
  }

  return { api: exposed.birthseedDesktop, invokeCalls, listeners };
}

test('preload.ts exposes complete typed birthseedDesktop bridge, IPC methods, setLang, and event unsubscribers', async () => {
  const { api, invokeCalls, listeners } = loadPreloadWithMockElectron({
    authToken: 'tok_abc123',
    platform: 'linux',
    version: '2.23.2',
    lang: 'ru',
  });

  assert.ok(api, 'birthseedDesktop must be exposed on main world');
  assert.equal(api.authToken, 'tok_abc123');
  assert.equal(api.platform, 'linux');
  assert.equal(api.version, '2.23.2');
  assert.equal(api.lang, 'ru');

  await api.windowMinimize();
  await api.windowToggleMaximize();
  await api.windowClose();
  assert.equal(await api.isMaximized(), true);
  assert.equal(await api.openSaveFolder(), '/tmp/saves');
  assert.deepEqual(await api.saveTextFile('life.md', '# Life'), { saved: true, path: '/tmp/out.md' });
  assert.deepEqual(await api.exportPDF('album.pdf', '<html></html>'), { saved: true, path: '/tmp/out.pdf' });
  assert.equal(await api.getNativeTheme(), 'dark');
  assert.equal(await api.setLang('ru'), 'ru');
  assert.equal(await api.setLang('en'), 'en');

  assert.deepEqual(
    invokeCalls.map((c) => c.channel),
    [
      'birthseed:win-minimize',
      'birthseed:win-toggle-max',
      'birthseed:win-close',
      'birthseed:win-is-maximized',
      'birthseed:open-save-folder',
      'birthseed:save-text-file',
      'birthseed:export-pdf',
      'birthseed:get-native-theme',
      'birthseed:set-lang',
      'birthseed:set-lang',
    ],
  );
  assert.deepEqual(invokeCalls[5].args, [{ defaultName: 'life.md', content: '# Life' }]);
  assert.deepEqual(invokeCalls[6].args, [{ defaultName: 'album.pdf', html: '<html></html>' }]);

  // Event listeners: onMaximizedChange
  const maxEvents = [];
  const offMax = api.onMaximizedChange((v) => maxEvents.push(v));
  assert.equal((listeners.get('birthseed:win-maximized-changed') ?? []).length, 1);
  listeners.get('birthseed:win-maximized-changed')[0]({}, true);
  listeners.get('birthseed:win-maximized-changed')[0]({}, false);
  assert.deepEqual(maxEvents, [true, false]);
  offMax();
  assert.equal((listeners.get('birthseed:win-maximized-changed') ?? []).length, 0);

  // Event listeners: onNativeThemeChanged
  const themeEvents = [];
  const offTheme = api.onNativeThemeChanged((t) => themeEvents.push(t));
  listeners.get('birthseed:native-theme-changed')[0]({}, 'light');
  assert.deepEqual(themeEvents, ['light']);
  offTheme();
  assert.equal((listeners.get('birthseed:native-theme-changed') ?? []).length, 0);

  // Event listeners: onSidecarStatus
  const sidecarEvents = [];
  const offSidecar = api.onSidecarStatus((s) => sidecarEvents.push(s));
  listeners.get('birthseed:sidecar-status')[0]({}, { state: 'restarting', attempt: 1, maxRestarts: 3 });
  listeners.get('birthseed:sidecar-status')[0]({}, { state: 'recovered', attempt: 1 });
  assert.deepEqual(sidecarEvents, [
    { state: 'restarting', attempt: 1, maxRestarts: 3 },
    { state: 'recovered', attempt: 1 },
  ]);
  offSidecar();
  assert.equal((listeners.get('birthseed:sidecar-status') ?? []).length, 0);
});

test('preload.ts falls back cleanly when bootstrap meta is empty or non-ru', () => {
  const { api } = loadPreloadWithMockElectron(null);
  assert.equal(api.authToken, '');
  assert.equal(api.platform, '');
  assert.equal(api.version, '');
  assert.equal(api.lang, 'en');
});
