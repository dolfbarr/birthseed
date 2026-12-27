import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  buildFIRECurveSVG,
  buildGompertzSurvivalSVG,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, money, storyLocale } from '../_fixtures/mock_data.js';

const meta: Meta = {
  title: 'Data Visualizations/FIRE & Survival Curves',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Long-horizon projection curves: `buildFIRECurveSVG()` (wealth trajectory vs FI crossover target) and `buildGompertzSurvivalSVG()` (WHO Gompertz-Makeham survival curve).',
      },
    },
  },
};

export default meta;

export const FIREProjectionCurve: StoryObj = {
  render: (_args, { globals }) => {
    hydrateMockState(storyLocale(globals));
    const points = [
      { age: 30, net_worth: money(110000, '€', 'EUR') },
      { age: 35, net_worth: money(265000, '€', 'EUR') },
      { age: 40, net_worth: money(490000, '€', 'EUR') },
      { age: 45, net_worth: money(820000, '€', 'EUR') },
      { age: 50, net_worth: money(1290000, '€', 'EUR') },
      { age: 55, net_worth: money(1910000, '€', 'EUR') },
      { age: 60, net_worth: money(2740000, '€', 'EUR') },
    ];
    return `<div class="sb-demo-box">${buildFIRECurveSVG(points, money(1500000, '€', 'EUR'))}</div>`;
  },
};

export const GompertzSurvivalCurve: StoryObj = {
  render: (_args, { globals }) => {
    const lang = storyLocale(globals);
    hydrateMockState(lang);
    const survivalView = {
      meta: {
        country_name: lang === 'ru' ? 'Великобритания' : 'United Kingdom',
        country_iso3: 'GBR',
        current_age: 32,
        survival_at_age: 0.985,
        life_expectancy: 81.8,
        longevity_pct_better: 74,
      },
      items: [
        { age: 0, survival: 1.0 },
        { age: 20, survival: 0.992 },
        { age: 32, survival: 0.985 },
        { age: 50, survival: 0.955 },
        { age: 65, survival: 0.878 },
        { age: 75, survival: 0.725 },
        { age: 85, survival: 0.435 },
        { age: 95, survival: 0.112 },
        { age: 100, survival: 0.025 },
      ],
    };
    return `<div class="sb-demo-box">${buildGompertzSurvivalSVG(survivalView, lang)}</div>`;
  },
};
