const path = require('node:path');

/** @type {import('dependency-cruiser').IConfiguration} */
module.exports = {
  forbidden: [
    {
      name: 'no-circular',
      severity: 'error',
      comment:
        'Zero circular dependencies allowed across WebUI TypeScript and Electron TypeScript sources.',
      from: {},
      to: {
        circular: true,
      },
    },
    {
      name: 'webui-primitives-no-upward-imports',
      severity: 'error',
      comment:
        'WebUI base/primitive modules must remain leaf/foundation layers and never import panels, actions, renderers, or main.ts.',
      from: {
        path: '(?:^|/)internal/webui/src/(state|format|rpc|i18n_ui|ui_kit|tw_classes|audio_engine|tutorial|shortcuts_registry)\\.ts$',
      },
      to: {
        path: '(?:^|/)internal/webui/src/(panels/|actions/|actions\\.ts$|render_.*\\.ts$|main\\.ts$)',
      },
    },
    {
      name: 'webui-panels-no-actions',
      severity: 'error',
      comment:
        'WebUI panel and render modules must not import action controllers or main.ts.',
      from: {
        path: '(?:^|/)internal/webui/src/(panels/.*\\.ts|render_.*\\.ts)$',
      },
      to: {
        path: '(?:^|/)internal/webui/src/(actions/|actions\\.ts$|main\\.ts$)',
      },
    },
    {
      name: 'electron-security-leaf',
      severity: 'error',
      comment:
        'Electron security, i18n, window_bounds, steam, error_catalog, shortcuts, and birthseed_errors_gen helper modules must never import main.ts or preload.ts.',
      from: {
        path: '(?:^|/)desktop/electron/src/(security|i18n|window_bounds|steam|error_catalog|shortcuts|birthseed_errors_gen)\\.ts$',
      },
      to: {
        path: '(?:^|/)desktop/electron/src/(main|preload)\\.ts$',
      },
    },
    {
      name: 'no-deprecated-core',
      comment: 'Disallow deprecated Node.js core modules.',
      severity: 'error',
      from: {},
      to: {
        dependencyTypes: ['core'],
        path: [
          '^v8/tools/codemap$',
          '^v8/tools/consarray$',
          '^v8/tools/csvparser$',
          '^v8/tools/logreader$',
          '^v8/tools/profile_view$',
          '^v8/tools/profile$',
          '^v8/tools/SourceMap$',
          '^v8/tools/splaytree$',
          '^v8/tools/tickprocessor-driver$',
          '^v8/tools/tickprocessor$',
          '^node-inspect/lib/_inspect$',
          '^node-inspect/lib/internal/inspect_client$',
          '^node-inspect/lib/internal/inspect_repl$',
          '^async_hooks$',
          '^punycode$',
          '^domain$',
          '^constants$',
          '^sys$',
          '^_linklist$',
          '^_stream_wrap$',
        ],
      },
    },
    {
      name: 'not-to-unresolvable',
      comment:
        'Every import must resolve to a real module (excluding optional steamworks.js and runtime-provided electron).',
      severity: 'error',
      from: {},
      to: {
        couldNotResolve: true,
        pathNot: '^(electron|steamworks\\.js)$',
      },
    },
  ],
  options: {
    doNotFollow: {
      path: 'node_modules',
    },
    tsPreCompilationDeps: true,
    tsConfig: {
      fileName: path.join(__dirname, 'desktop/electron/tsconfig.json'),
    },
    enhancedResolveOptions: {
      exportsFields: ['exports'],
      conditionNames: ['import', 'require', 'node', 'default'],
      mainFields: ['module', 'main', 'types', 'typings'],
    },
    reporterOptions: {
      text: {
        highlightFocused: true,
      },
    },
  },
};
