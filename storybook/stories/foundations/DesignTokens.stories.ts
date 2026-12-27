import type { Meta, StoryObj } from '@storybook/html-vite';
import tokens from '../../../design/tokens.json';
import { TW, cx } from '../../../internal/webui/src/ui_kit.js';

interface ThemeTokenEntry {
  tokens?: Record<string, string>;
  [key: string]: unknown;
}

interface DesignTokensFile {
  themes?: Record<string, ThemeTokenEntry>;
  accessibilityLightVariants?: Record<string, ThemeTokenEntry>;
  spacing?: Record<string, string>;
  radii?: Record<string, string>;
  zIndex?: Record<string, number | string>;
}

const typedTokens = tokens as DesignTokensFile;

const meta: Meta = {
  title: 'Foundations/Design Tokens',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Single-source-of-truth design tokens loaded live from `design/tokens.json` (verified by `scripts/check_design_system.mjs`). Switch the Theme toolbar dropdown above to inspect all 8 Birthseed WCAG AA/AAA themes in real time.',
      },
    },
  },
};

export default meta;

const CORE_ROLES: readonly [string, string][] = [
  ['canvas', 'Application background'],
  ['surface', 'Primary card / modal'],
  ['surface-2', 'Recessed well / KPI'],
  ['surface-3', 'Progress track / hover'],
  ['chrome', 'Topbar & bottombar'],
  ['border', 'Hairline container border'],
  ['border-control', 'Interactive control border'],
  ['text', 'Primary ink'],
  ['muted', 'Secondary labels'],
  ['muted-2', 'Tertiary metadata'],
  ['accent', 'Primary brand accent'],
  ['accent-hover', 'Accent hover'],
  ['secondary', 'Warm secondary accent'],
  ['brand-bg', 'Primary CTA fill'],
  ['brand-fg', 'Primary CTA ink'],
  ['positive', 'Positive / healthy'],
  ['positive-bg', 'Positive tint'],
  ['warning', 'Warning / caution'],
  ['warning-bg', 'Warning tint'],
  ['negative', 'Negative / danger'],
  ['negative-bg', 'Negative tint'],
  ['critical-bg', 'Critical destructive bg'],
  ['stress-calm', 'Calm stress meter fill'],
  ['focus-ring', 'Keyboard focus ring'],
];

const CHART_ROLES: readonly string[] = [
  'chart-1',
  'chart-2',
  'chart-3',
  'chart-4',
  'chart-5',
  'chart-6',
  'chart-7',
  'chart-8',
];

function renderSwatch(name: string, desc: string, value: string): string {
  return `
    <div class="sb-swatch">
      <div class="sb-swatch-chip" style="background: var(--${name})"></div>
      <div class="sb-swatch-meta">
        <strong class="mono">--${name}</strong>
        <span class="${TW.muted}">${desc}</span>
        <span class="muted-2 mono">${value || ''}</span>
      </div>
    </div>`;
}

export const ColorPalette: StoryObj = {
  render: (_args, { globals }) => {
    const activeTheme = typeof globals.theme === 'string' && globals.theme ? globals.theme : 'obsidian';
    const themeObj: ThemeTokenEntry =
      (typedTokens.themes && typedTokens.themes[activeTheme]) ||
      (typedTokens.accessibilityLightVariants && typedTokens.accessibilityLightVariants[activeTheme]) ||
      (typedTokens.themes && typedTokens.themes.obsidian) ||
      {};
    const map: Record<string, unknown> = themeObj.tokens || themeObj;
    const tokenValue = (key: string): string => {
      const val = map[key];
      return typeof val === 'string' ? val : '';
    };

    return `
      <div class="sb-stack">
        <div>
          <div class="sb-section-label">Core Semantic Tokens · Active Theme: ${activeTheme}</div>
          <div class="sb-swatch-grid">
            ${CORE_ROLES.map(([key, desc]) => renderSwatch(key, desc, tokenValue(key))).join('')}
          </div>
        </div>
        <div>
          <div class="sb-section-label">Pairwise-Distinct Chart Palette (--chart-1 .. --chart-8)</div>
          <div class="sb-swatch-grid">
            ${CHART_ROLES.map((key, idx) => renderSwatch(key, `Series ${idx + 1}`, tokenValue(key))).join('')}
          </div>
        </div>
      </div>`;
  },
};

export const SpacingRadiiAndZIndex: StoryObj = {
  render: () => {
    const spacing = Object.entries(typedTokens.spacing || {});
    const radii = Object.entries(typedTokens.radii || {});
    const zIndex = Object.entries(typedTokens.zIndex || {});

    return `
      <div class="sb-stack">
        <div class="sb-demo-box">
          <div class="sb-section-label">Spacing Scale (design/tokens.json)</div>
          <div class="sb-stack" style="gap: 8px">
            ${spacing
              .map(
                ([k, v]) => `
                <div class="sb-row">
                  <span class="mono" style="width: 120px">--space-${k}</span>
                  <span class="${cx(TW.muted, 'mono')}" style="width: 60px">${v}</span>
                  <div style="height: 12px; width: ${v}; background: var(--accent); border-radius: 3px"></div>
                </div>`,
              )
              .join('')}
          </div>
        </div>

        <div class="sb-demo-box">
          <div class="sb-section-label">Border Radius Scale (Zero off-scale 5px/9px/10px radii)</div>
          <div class="sb-row" style="gap: 16px">
            ${radii
              .map(
                ([k, v]) => `
                <div style="display:flex;flex-direction:column;align-items:center;gap:6px">
                  <div style="width:56px;height:40px;background:var(--surface-2);border:1px solid var(--border-control);border-radius:${v}"></div>
                  <span class="${cx('mono', TW.smallNote)}">--radius-${k}</span>
                  <span class="${cx(TW.muted, TW.smallNote, 'mono')}">${v}</span>
                </div>`,
              )
              .join('')}
          </div>
        </div>

        <div class="sb-demo-box">
          <div class="sb-section-label">Collision-Free Z-Index Layer Scale</div>
          <table class="${TW.dataTable}">
            <thead><tr><th>Token</th><th class="${TW.num}">Value</th></tr></thead>
            <tbody>
              ${zIndex.map(([k, v]) => `<tr><td class="mono">--z-${k}</td><td class="${cx(TW.num, 'mono')}">${v}</td></tr>`).join('')}
            </tbody>
          </table>
        </div>
      </div>`;
  },
};
