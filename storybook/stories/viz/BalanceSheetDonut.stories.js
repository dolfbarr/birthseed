import { buildBalanceSheetDonutSVG } from '../../../internal/webui/assets/js/render_viz.js';
import { hydrateMockState, money } from '../_fixtures/mock_data.js';

export default {
  title: 'Data Visualizations/Balance Sheet Donut',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Asset allocation ring chart (`buildBalanceSheetDonutSVG`) using pairwise-distinct `--chart-1..8` series tokens.',
      },
    },
  },
};

export const AssetAllocation = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    hydrateMockState(globals.locale || 'en');
    const buckets = [
      { key: 'real_estate', label: ru ? 'Недвижимость' : 'Real Estate', pct: 58.2, amount: money(312973, '€', 'EUR') },
      { key: 'equities', label: ru ? 'Акции и ETF' : 'Equities & ETFs', pct: 22.4, amount: money(120450, '€', 'EUR') },
      { key: 'cash', label: ru ? 'Наличные' : 'Liquid Cash', pct: 12.1, amount: money(65100, '€', 'EUR') },
      { key: 'bonds', label: ru ? 'Облигации и вклады' : 'Bonds & CDs', pct: 7.3, amount: money(39200, '€', 'EUR') },
    ];
    return `<div class="sb-demo-box">${buildBalanceSheetDonutSVG(buckets, money(537723, '€', 'EUR'))}</div>`;
  },
};
