import type { Meta, StoryObj } from '@storybook/html-vite';
import { segmentedControl, horizonBar, TW, cx } from '../../../internal/webui/src/ui_kit.js';

interface HorizonStoryArgs {
  activeKey: string;
  includeInheritance: boolean;
}

const meta: Meta<HorizonStoryArgs> = {
  title: 'UI Kit/Segmented Control & Horizon Bar',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Canonical Stitch segmented control (`segmentedControl()`) and financial time-horizon bar (`horizonBar()` with `1m / ytd / 1y / 5y / life` and optional `includeInheritance`).',
      },
    },
  },
  argTypes: {
    activeKey: { control: 'select', options: ['1m', 'ytd', '1y', '5y', 'life', 'inheritance'] },
    includeInheritance: { control: 'boolean' },
  },
  args: {
    activeKey: '1y',
    includeInheritance: false,
  },
};

export default meta;

export const InteractiveHorizonBar: StoryObj<HorizonStoryArgs> = {
  render: ({ activeKey, includeInheritance }) => {
    const wrap = document.createElement('div');
    wrap.className = 'sb-stack';

    const draw = (current: string): void => {
      wrap.innerHTML = `
        <div>
          <div class="sb-section-label">horizonBar('${current}', null, { includeInheritance: ${includeInheritance} })</div>
          ${horizonBar(current, null, { includeInheritance, dataAttr: 'data-demo-horizon' })}
        </div>
        <div class="${cx(TW.smallNote, TW.muted)}">Selected horizon: <strong class="mono">${current}</strong></div>`;
      wrap.querySelectorAll<HTMLElement>('[data-demo-horizon]').forEach((btn) => {
        btn.addEventListener('click', () => {
          if (btn.dataset.demoHorizon) draw(btn.dataset.demoHorizon);
        });
      });
    };

    draw(activeKey);
    return wrap;
  },
};

export const CustomSegmentedControl: StoryObj<HorizonStoryArgs> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    const wrap = document.createElement('div');
    const items = [
      { key: 'all', label: ru ? 'Все' : 'All' },
      { key: 'opportunity', label: ru ? 'Возможности' : 'Opportunities' },
      { key: 'milestone', label: ru ? 'Вехи' : 'Milestones' },
      { key: 'finance', label: ru ? 'Финансы' : 'Finance' },
    ];

    const draw = (active: string): void => {
      wrap.innerHTML = segmentedControl(items, active, 'data-demo-seg', {
        ariaLabel: ru ? 'Фильтр уведомлений' : 'Notification filter',
      });
      wrap.querySelectorAll<HTMLElement>('[data-demo-seg]').forEach((b) => {
        b.addEventListener('click', () => {
          if (b.dataset.demoSeg) draw(b.dataset.demoSeg);
        });
      });
    };

    draw('all');
    return wrap;
  },
};
