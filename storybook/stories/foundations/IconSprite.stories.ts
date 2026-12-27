import type { Meta, StoryObj } from '@storybook/html-vite';
import iconsRaw from '../../../internal/webui/assets/icons.svg?raw';
import { svgIcon, TW, cx, pillClass } from '../../../internal/webui/src/ui_kit.js';

interface IconSpriteArgs {
  sizeClass: string;
  filter: string;
}

const ALL_ICON_IDS: string[] = [...iconsRaw.matchAll(/<symbol\s+id="([^"]+)"/g)].map((m) => m[1]);

const meta: Meta<IconSpriteArgs> = {
  title: 'Foundations/Icon Sprite',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Complete offline SVG icon sprite (`internal/webui/assets/icons.svg`). Uniform `1.5px` stroke, `24x24` viewBox, `currentColor`. Always render via `svgIcon(name, sizeClass)` from `ui_kit.js` — raw Unicode dingbats are banned by `check_design_system.mjs`.',
      },
    },
  },
  argTypes: {
    sizeClass: {
      control: 'select',
      options: ['ico-xs', 'ico-sm', 'ico', 'ico-md', 'ico-lg', 'ico-xl'],
    },
    filter: { control: 'text' },
  },
  args: {
    sizeClass: 'ico',
    filter: '',
  },
};

export default meta;

export const AllIcons: StoryObj<IconSpriteArgs> = {
  render: ({ sizeClass, filter }) => {
    const q = String(filter || '').trim().toLowerCase();
    const list = q ? ALL_ICON_IDS.filter((id) => id.toLowerCase().includes(q)) : ALL_ICON_IDS;

    return `
      <div class="sb-stack">
        <div class="sb-row">
          <span class="${pillClass({ tone: 'accent' })}">${list.length} / ${ALL_ICON_IDS.length} symbols</span>
          <span class="${cx(TW.muted, TW.smallNote, 'mono')}">svgIcon('i-heart', '${sizeClass}')</span>
        </div>
        <div class="sb-icon-grid">
          ${list
            .map(
              (id) => `
              <div class="sb-icon-tile" title="svgIcon('${id}', '${sizeClass}')">
                ${svgIcon(id, sizeClass)}
                <span>${id}</span>
              </div>`,
            )
            .join('')}
        </div>
      </div>`;
  },
};

export const IconSizeScale: StoryObj<IconSpriteArgs> = {
  render: () => {
    const sizes = ['ico-xs', 'ico-sm', 'ico', 'ico-md', 'ico-lg', 'ico-xl'];
    return `
      <div class="sb-row" style="gap: 20px">
        ${sizes
          .map(
            (cls) => `
            <div class="sb-demo-box" style="display:flex;flex-direction:column;align-items:center;gap:8px;min-width:96px">
              ${svgIcon('i-compass', cls)}
              <span class="${cx('mono', TW.smallNote)}">.${cls}</span>
            </div>`,
          )
          .join('')}
      </div>`;
  },
};
