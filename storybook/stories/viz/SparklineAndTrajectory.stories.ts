import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  buildCompactSparklineSVG,
  buildFullTrajectorySVG,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, storyLocale } from '../_fixtures/mock_data.js';

interface TrajectoryArgs {
  horizon: string;
}

const meta: Meta<TrajectoryArgs> = {
  title: 'Data Visualizations/Sparkline & Trajectory',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Left-sidebar 24m net-worth sparkline (`buildCompactSparklineSVG`) and full interactive multi-horizon trajectory SVG (`buildFullTrajectorySVG`).',
      },
    },
  },
  argTypes: {
    horizon: { control: 'select', options: ['1m', 'ytd', '1y', '2y', '5y', 'birth'] },
  },
  args: {
    horizon: '5y',
  },
};

export default meta;

export const CompactSparkline: StoryObj<TrajectoryArgs> = {
  render: (_args, { globals }) => {
    hydrateMockState(storyLocale(globals));
    const pts = [
      { tick: 360, date: '2056-08', nw: 4200000, hp: 94 },
      { tick: 364, date: '2056-12', nw: 5100000, hp: 93 },
      { tick: 368, date: '2057-04', nw: 6050000, hp: 92 },
      { tick: 372, date: '2057-08', nw: 6820000, hp: 90 },
      { tick: 376, date: '2057-12', nw: 7490000, hp: 91 },
      { tick: 380, date: '2058-04', nw: 8910000, hp: 92 },
      { tick: 384, date: '2058-08', nw: 14285000, hp: 92 },
    ];
    return `<div class="sb-demo-box" style="max-width: 280px">${buildCompactSparklineSVG(pts, { startDate: '2056-08', endDate: '2058-08' })}</div>`;
  },
};

export const FullTrajectoryChart: StoryObj<TrajectoryArgs> = {
  render: ({ horizon }, { globals }) => {
    hydrateMockState(storyLocale(globals));
    const pts = [
      { tick: 324, date: '2053-08', nw: 1800000, hp: 95, st: 18, income: 420000, expenses: 350000 },
      { tick: 336, date: '2054-08', nw: 3100000, hp: 94, st: 24, income: 490000, expenses: 390000 },
      { tick: 348, date: '2055-08', nw: 5400000, hp: 93, st: 27, income: 580000, expenses: 440000 },
      { tick: 360, date: '2056-08', nw: 8200000, hp: 92, st: 32, income: 680000, expenses: 490000 },
      { tick: 372, date: '2057-08', nw: 11240000, hp: 91, st: 30, income: 760000, expenses: 560000 },
      { tick: 384, date: '2058-08', nw: 14285000, hp: 92, st: 28, income: 848400, expenses: 651900 },
    ];
    return `<div class="sb-demo-box">${buildFullTrajectorySVG(pts, horizon, { current_tick: 384, birth_tick: 0, symbol: '€' })}</div>`;
  },
};
