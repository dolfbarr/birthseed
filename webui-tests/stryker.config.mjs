/** @type {import('@stryker-mutator/api/core').PartialStrykerOptions} */
export default {
  packageManager: 'pnpm',
  testRunner: 'command',
  commandRunner: {
    command: 'node --test webui-tests/unit/webui_core.test.mjs webui-tests/unit/ui_kit_and_v300_panels.test.mjs webui-tests/unit/v300_webui_coverage.test.mjs webui-tests/property/v400_property.test.mjs',
  },
  coverageAnalysis: 'off',
  mutate: [
    'internal/webui/assets/js/format.js:1-208',
    'internal/webui/assets/js/format.js:416-548',
    'internal/webui/assets/js/ui_kit.js:1-404',
    'internal/webui/assets/js/i18n_ui.js:1066-1210',
  ],
  ignorePatterns: [
    '.git/**',
    '.worktrees/**',
    'bin/**',
    'dist/**',
    'docs/**',
    'desktop/**',
    'site/**',
    'storybook/**',
    'testdata/**',
    'tools/**',
    'webui-tests/reports/**',
    'webui-tests/node_modules/**',
  ],
  reporters: ['clear-text', 'progress', 'json'],
  jsonReporter: {
    fileName: 'webui-tests/reports/mutation/stryker-report.json',
  },
  tempDirName: 'webui-tests/.stryker-tmp',
  cleanTempDir: true,
  concurrency: 4,
  timeoutMS: 15000,
  thresholds: {
    high: 90,
    low: 70,
    break: process.env.STRYKER_BREAK_THRESHOLD ? Number(process.env.STRYKER_BREAK_THRESHOLD) : null,
  },
};
