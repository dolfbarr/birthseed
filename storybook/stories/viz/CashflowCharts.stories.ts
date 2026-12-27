import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  buildCashflowWaterfallSVG,
  buildCashflowSankeySVG,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, money, storyLocale } from '../_fixtures/mock_data.js';

const meta: Meta = {
  title: 'Data Visualizations/Cashflow Waterfall & Sankey',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Monthly cashflow flow visualizations: `buildCashflowSankeySVG()` (editorial Sankey income -> tax/housing/living/debt/surplus) and `buildCashflowWaterfallSVG()`.',
      },
    },
  },
};

export default meta;

function sampleCashflow() {
  const cfMeta = {
    total_income: money(8484, '€', 'EUR'),
    total_tax: money(2290, '€', 'EUR'),
    total_housing: money(1058, '€', 'EUR'),
    total_living: money(2110, '€', 'EUR'),
    total_debt_service: money(1061, '€', 'EUR'),
    net_monthly: money(1965, '€', 'EUR'),
    has_debt: true,
  };
  const cfItems = [
    { group: 'active_income', label: 'Salary', amount: money(7420, '€', 'EUR') },
    { group: 'passive_income', label: 'Dividends & Rent', amount: money(1064, '€', 'EUR') },
    { group: 'tax_and_statutory', label: 'Income Tax & NI', amount: money(2290, '€', 'EUR') },
    { group: 'housing_and_living', label: 'Housing & Living', amount: money(3168, '€', 'EUR') },
    { group: 'debt_service', label: 'Mortgage & Loans', amount: money(1061, '€', 'EUR') },
  ];
  return { cfMeta, cfItems };
}

export const CashflowSankey: StoryObj = {
  render: (_args, { globals }) => {
    hydrateMockState(storyLocale(globals));
    const { cfMeta, cfItems } = sampleCashflow();
    return `<div class="sb-demo-box">${buildCashflowSankeySVG(cfMeta, cfItems, 'month')}</div>`;
  },
};

export const CashflowWaterfall: StoryObj = {
  render: (_args, { globals }) => {
    hydrateMockState(storyLocale(globals));
    const { cfMeta, cfItems } = sampleCashflow();
    return `<div class="sb-demo-box">${buildCashflowWaterfallSVG(cfMeta, cfItems)}</div>`;
  },
};
