import { segmentedControl, horizonBar } from '../../../internal/webui/assets/js/ui_kit.js';

export default {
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

export const InteractiveHorizonBar = {
  render: ({ activeKey, includeInheritance }) => {
    const wrap = document.createElement('div');
    wrap.className = 'sb-stack';

    const draw = (current) => {
      wrap.innerHTML = `
        <div>
          <div class="sb-section-label">horizonBar('${current}', null, { includeInheritance: ${includeInheritance} })</div>
          ${horizonBar(current, null, { includeInheritance, dataAttr: 'data-demo-horizon' })}
        </div>
        <div class="small-note muted">Selected horizon: <strong class="mono">${current}</strong></div>`;
      wrap.querySelectorAll('[data-demo-horizon]').forEach((btn) => {
        btn.addEventListener('click', () => draw(btn.dataset.demoHorizon));
      });
    };

    draw(activeKey);
    return wrap;
  },
};

export const CustomSegmentedControl = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    const wrap = document.createElement('div');
    const items = [
      { key: 'all', label: ru ? 'Все' : 'All' },
      { key: 'opportunity', label: ru ? 'Возможности' : 'Opportunities' },
      { key: 'milestone', label: ru ? 'Вехи' : 'Milestones' },
      { key: 'finance', label: ru ? 'Финансы' : 'Finance' },
    ];

    const draw = (active) => {
      wrap.innerHTML = segmentedControl(items, active, 'data-demo-seg', {
        ariaLabel: ru ? 'Фильтр уведомлений' : 'Notification filter',
      });
      wrap.querySelectorAll('[data-demo-seg]').forEach((b) => {
        b.addEventListener('click', () => draw(b.dataset.demoSeg));
      });
    };

    draw('all');
    return wrap;
  },
};
