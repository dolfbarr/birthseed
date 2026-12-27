import type { StorybookConfig } from '@storybook/html-vite';

const repoRoot = decodeURIComponent(
  new URL('../..', import.meta.url).pathname
    .replace(/^\/([A-Za-z]:\/)/, '$1')
    .replace(/\/$/, ''),
);

const config: StorybookConfig = {
  stories: ['../stories/**/*.stories.ts'],
  addons: ['@storybook/addon-docs', '@storybook/addon-a11y'],
  framework: {
    name: '@storybook/html-vite',
    options: {},
  },
  staticDirs: [
    { from: '../../internal/webui/assets', to: '/' },
  ],
  core: {
    disableTelemetry: true,
  },
  async viteFinal(viteConfig) {
    viteConfig.server = viteConfig.server || {};
    viteConfig.server.fs = viteConfig.server.fs || {};
    viteConfig.server.fs.allow = [
      ...(viteConfig.server.fs.allow || []),
      repoRoot,
    ];
    return viteConfig;
  },
};

export default config;
