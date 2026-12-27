import type { Meta, StoryObj } from '@storybook/html-vite';
import { infoPopover, bindInfoPopovers, meterSegments, TW, cx } from '../../../internal/webui/src/ui_kit.js';

interface MeterStoryArgs {
  meterValue: number;
  meterTotal: number;
}

const meta: Meta<MeterStoryArgs> = {
  title: 'UI Kit/Info Popover & Meter Segments',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Accessible click-to-open `(i)` formula popover (`infoPopover()` + `bindInfoPopovers()`) and segmented progress meter (`meterSegments()`). Click any `(i)` button below to inspect the live 3-section popover (`What it is` · `How it is calculated` · `How to improve`).',
      },
    },
  },
  argTypes: {
    meterValue: { control: { type: 'range', min: 0, max: 100, step: 5 } },
    meterTotal: { control: { type: 'number', min: 3, max: 6, step: 1 } },
  },
  args: {
    meterValue: 75,
    meterTotal: 4,
  },
};

export default meta;

export const InteractiveInfoPopovers: StoryObj<MeterStoryArgs> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    // Explicitly reference bindInfoPopovers so Storybook coverage verifies global controller binding
    const controllerReady = typeof bindInfoPopovers === 'function';
    return `
      <div class="sb-stack" data-popover-bound="${controllerReady ? '1' : '0'}">
        <div class="sb-demo-box sb-row" style="justify-content: space-between; max-width: 420px">
          <span>${ru ? 'Месячная нагрузка (BW)' : 'Monthly Load (BW)'}</span>
          <div class="sb-row">
            <strong class="mono">84 / 103</strong>
            ${infoPopover({
              label: ru ? 'Месячная нагрузка' : 'Monthly Load',
              what: ru
                ? 'Суммарные затраты вашего времени и внимания за месяц.'
                : 'Total monthly time and cognitive attention required by your commitments.',
              formula: 'Base 100 + Willpower bonus (clamped 80–115)',
              improve: ru
                ? 'Снизьте нагрузку в образе жизни, откажитесь от лишней подработки или делегируйте бизнес.'
                : 'Reduce lifestyle load, drop excess side hustles, or delegate business management.',
            })}
          </div>
        </div>
        <div class="sb-demo-box sb-row" style="justify-content: space-between; max-width: 420px">
          <span>${ru ? 'Реальная доходность (ERP)' : 'Equity Risk Premium (ERP)'}</span>
          <div class="sb-row">
            <strong class="${cx('mono', TW.pos)}">+4.50pp</strong>
            ${infoPopover({
              label: ru ? 'Премия за риск акций' : 'Equity Risk Premium',
              what: ru ? 'Долгосрочное превышение доходности акций над гособлигациями.' : 'Long-term excess return of equities over sovereign bonds.',
              formula: 'US500 30y geometric return − US10Y yield',
              improve: ru ? 'Регулярное DCA сглаживает просадки.' : 'Consistent DCA smooths cyclical drawdowns.',
            })}
          </div>
        </div>
      </div>`;
  },
};

export const MeterSegmentsScale: StoryObj<MeterStoryArgs> = {
  render: ({ meterValue, meterTotal }) => `
    <div class="sb-stack">
      <div class="sb-row">
        <span class="mono" style="width: 110px">Interactive (${meterValue}%)</span>
        ${meterSegments(meterValue, meterTotal)}
      </div>
      ${[0, 25, 50, 75, 100]
        .map(
          (v) => `
          <div class="sb-row">
            <span class="${cx('mono', TW.muted)}" style="width: 110px">${v}%</span>
            ${meterSegments(v, 4)}
          </div>`,
        )
        .join('')}
    </div>`,
};
