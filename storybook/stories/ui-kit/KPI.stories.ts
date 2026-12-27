import type { Meta, StoryObj } from '@storybook/html-vite';
import { kpi, infoPopover, type KPIOptions } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta<KPIOptions> = {
  title: 'UI Kit/KPI',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Single-source KPI tile (`kpi()`). Use `isText: false` (default) for `JetBrains Mono` `tabular-nums` figures and `isText: true` for `.kpi-val-text` strings (occupations, housing tiers, statuses) with proper EN/RU wrapping.',
      },
    },
  },
  argTypes: {
    label: { control: 'text' },
    value: { control: 'text' },
    sub: { control: 'text' },
    tone: { control: 'select', options: ['', 'pos', 'neg', 'warn'] },
    isText: { control: 'boolean' },
  },
  args: {
    label: 'Net Worth',
    value: '€142,850.00',
    sub: '+€3,240/mo surplus',
    tone: 'pos',
    isText: false,
  },
};

export default meta;

export const Playground: StoryObj<KPIOptions> = {
  render: (args) => `<div style="max-width: 260px">${kpi(args)}</div>`,
};

export const FourColumnStripAndTextVariant: StoryObj<KPIOptions> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    const tip = infoPopover({
      label: ru ? 'Долговая нагрузка (DTI)' : 'Debt-to-Income (DTI)',
      what: ru ? 'Доля ежемесячных платежей по кредитам от дохода.' : 'Share of monthly gross income consumed by debt service.',
      formula: 'Monthly Debt Service / Gross Monthly Income',
      improve: ru ? 'Погасите дорогие кредиты или увеличьте доход.' : 'Pay down high-APR balances or grow income.',
    });
    return `
      <div class="sb-stack">
        <div class="kpi-strip kpi-strip-4">
          ${kpi({ label: ru ? 'Капитал' : 'Net Worth', value: '€79,911.22', sub: ru ? 'За 24м: +€40,543' : '24m: +€40,543', tone: 'pos' })}
          ${kpi({ label: ru ? 'Наличные' : 'Liquid Cash', value: '€40,826.49', sub: ru ? 'Подушка: 24 мес.' : 'Runway: 24 mo' })}
          ${kpi({ label: ru ? 'Инвестиции' : 'Investments', value: '€21,309.13', sub: ru ? 'Акции и ETF' : 'Equities & ETFs' })}
          ${kpi({ label: ru ? 'Общий долг' : 'Total Debt', value: '€16,364.64', sub: ru ? 'DTI 14.2%' : 'DTI 14.2%', subTipHtml: tip, tone: 'warn' })}
        </div>
        <div class="kpi-strip kpi-strip-4">
          ${kpi({ label: ru ? 'Текущая роль' : 'Current Role', value: ru ? 'Командир воздушного судна' : 'Airline Captain', sub: ru ? 'Транспорт и авиация' : 'Transport & Aviation', isText: true })}
          ${kpi({ label: ru ? 'Жильё' : 'Housing', value: ru ? 'Своё жильё' : 'Owned Home', sub: ru ? 'Семейный дом · Манчестер' : 'Family Home · Manchester', isText: true })}
          ${kpi({ label: ru ? 'Ипотека / мес.' : 'Mortgage / mo', value: '€1,058.66', sub: ru ? 'Остаток €216,843' : 'Balance €216,843', tone: 'warn' })}
          ${kpi({ label: ru ? 'Кредитный рейтинг' : 'Credit Score', value: '848', sub: ru ? 'Отличный' : 'Excellent', tone: 'pos' })}
        </div>
      </div>`;
  },
};
