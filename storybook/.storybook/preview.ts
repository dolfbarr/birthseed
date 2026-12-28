import type { Preview } from '@storybook/html-vite';
import '../../internal/webui/assets/styles.css';
import './storybook.css';
import { bindInfoPopovers } from '../../internal/webui/src/ui_kit.js';
import { THEMES, state } from '../../internal/webui/src/state.js';
import type { ThemeId } from '../../internal/webui/src/types/app.js';

let popoversBound = false;

function toThemeId(value: unknown): ThemeId {
  if (typeof value === 'string' && (THEMES as readonly string[]).includes(value)) {
    return value as ThemeId;
  }
  return 'obsidian';
}

function ensureGlobalShellNodes(): void {
  if (typeof document === 'undefined' || !document.body) return;
  if (!document.getElementById('toast-bar')) {
    const bar = document.createElement('div');
    bar.id = 'toast-bar';
    bar.className = 'toast-stack';
    bar.setAttribute('aria-live', 'polite');
    document.body.appendChild(bar);
  }
  if (!document.getElementById('dlg-confirm')) {
    const dlg = document.createElement('dialog');
    dlg.id = 'dlg-confirm';
    dlg.className = 'modal-dialog modal-narrow';
    dlg.setAttribute('aria-labelledby', 'dlg-confirm-title');
    dlg.innerHTML = `
      <div class="modal-frame">
        <div class="modal-head">
          <strong id="dlg-confirm-title" class="modal-title-text">Confirm Action</strong>
          <button id="btn-confirm-cancel-x" class="cmd-btn icon-only" type="button" aria-label="Close">
            <svg class="ico" aria-hidden="true"><use href="icons.svg#i-x"></use></svg>
          </button>
        </div>
        <div class="modal-body">
          <p id="dlg-confirm-body" class="small-note"></p>
        </div>
        <div class="modal-foot modal-footer-inline">
          <button id="btn-confirm-cancel" class="cmd-btn" type="button">Cancel</button>
          <button id="btn-confirm-ok" class="cmd-btn cmd-danger" type="button">Confirm</button>
        </div>
      </div>`;
    document.body.appendChild(dlg);
  }
}

const preview: Preview = {
  tags: ['autodocs'],
  globalTypes: {
    theme: {
      name: 'Theme',
      description: 'Birthseed WCAG Theme (design/tokens.json)',
      toolbar: {
        icon: 'paintbrush',
        dynamicTitle: true,
        items: [
          { value: 'obsidian', title: 'Obsidian Dark (Default Dark)' },
          { value: 'light', title: 'Editorial Paper Light' },
          { value: 'warm-sepia', title: 'Warm Sepia' },
          { value: 'midnight-slate', title: 'Midnight Slate' },
          { value: 'okabe-ito', title: 'Okabe-Ito Dark (Colorblind)' },
          { value: 'high_contrast', title: 'High Contrast Dark (AAA)' },
          { value: 'okabe-ito-light', title: 'Okabe-Ito Light (Colorblind)' },
          { value: 'high_contrast_light', title: 'High Contrast Light (AAA)' },
        ],
      },
    },
    locale: {
      name: 'Locale',
      description: 'Bilingual UI Locale (EN / RU)',
      toolbar: {
        icon: 'globe',
        dynamicTitle: true,
        items: [
          { value: 'en', title: 'English (EN)' },
          { value: 'ru', title: 'Русский (RU)' },
        ],
      },
    },
    fontScale: {
      name: 'Font Scale',
      description: 'UI Font Scale (%)',
      toolbar: {
        icon: 'document',
        dynamicTitle: true,
        items: [
          { value: '90', title: '90%' },
          { value: '100', title: '100% (Default)' },
          { value: '115', title: '115%' },
          { value: '130', title: '130%' },
        ],
      },
    },
  },
  initialGlobals: {
    theme: 'obsidian',
    locale: 'en',
    fontScale: '100',
    a11y: {
      manual: true,
    },
  },
  parameters: {
    layout: 'padded',
    backgrounds: { disable: true },
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },
    a11y: {
      config: {
        rules: [
          { id: 'color-contrast', enabled: true },
        ],
      },
    },
    options: {
      storySort: {
        order: [
          'Foundations',
          ['Design Tokens', 'Typography & Scale', 'Icon Sprite', 'Chronicle Matrix'],
          'UI Kit',
          ['Button', 'Locked Action', 'Gated Action Button', 'Badge', 'KPI', 'Card', 'Empty State', 'Segmented Control', 'Horizon Bar', 'Info Popover', 'Meter Segments', 'Modal Shell & Controller', 'Preview Summary', 'Amount Picker Modal', 'Confirm Dialog', 'Utilities (resolveText & svgIcon)'],
          'Shell & Patterns',
          ['Navigation & Bars', 'Vitals & Regime Banner', 'Notifications & Processes', 'Forms, Tables & Toasts', 'Command Palette & Menus'],
          'Data Visualizations',
          ['Sparkline & Trajectory', 'Cashflow Waterfall & Sankey', 'Balance Sheet Donut', 'World Atlas Map', 'Family Tree', 'Timeline DAG', 'FIRE & Survival Curves', 'Typology & Village Diorama', 'Life Card, Portrait & Album'],
          'Domain Panels',
          ['Story & Interrupts', 'Profile, Health & Lifestyle', 'Kinship, Mobility & Relationships', 'Money & Markets', 'Capital & Power', 'Launch, Packs & Tools'],
        ],
      },
    },
  },
  decorators: [
    (storyFn, context) => {
      const theme = toThemeId(context.globals.theme);
      const locale = typeof context.globals.locale === 'string' && context.globals.locale ? context.globals.locale : 'en';
      const fontScale = Number(context.globals.fontScale || 100);

      document.documentElement.dataset.theme = theme;
      document.documentElement.lang = locale;
      document.documentElement.style.fontSize = `${Math.round((16 * fontScale) / 100)}px`;
      state.lang = locale;
      state.theme = theme;
      ensureGlobalShellNodes();

      if (!popoversBound) {
        popoversBound = true;
        bindInfoPopovers(() => state.lang || 'en');
      }

      const stage = document.createElement('div');
      stage.className = 'sb-birthseed-stage';
      stage.dataset.theme = theme;

      const out = storyFn();
      if (typeof out === 'string') {
        stage.innerHTML = out;
      } else if (out instanceof Node) {
        stage.appendChild(out);
      }
      return stage;
    },
  ],
};

export default preview;
