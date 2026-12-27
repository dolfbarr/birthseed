import { renderPreviewSummaryHTML } from '../../../internal/webui/assets/js/ui_kit.js';

export default {
  title: 'UI Kit/Preview Summary',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Deterministic HTML renderer for live `sim.preview` responses (`renderPreviewSummaryHTML()`): surfaces guaranteed deltas, success odds %, projected interest rate, warnings, and localized block reasons.',
      },
    },
  },
};

export const AllPreviewStates = {
  render: (_args, { globals }) => {
    const lang = globals.locale === 'ru' ? 'ru' : 'en';
    const ru = lang === 'ru';

    const readyRes = {
      valid: true,
      guaranteed_deltas: [
        { label: ru ? 'Наличные' : 'Cash', delta_text: '-€12,000', tone: 'neg' },
        { label: ru ? 'Нагрузка' : 'Load', delta_text: '+8 BW', tone: 'neg' },
        { label: ru ? 'Репутация' : 'Reputation', delta_text: '+4', tone: 'pos' },
      ],
      odds: { final_odds: 0.78 },
      projected_rate: '6.15%',
      warnings: [
        ru ? 'Платежи начнутся со следующего месяца.' : 'Monthly payments begin next month.',
      ],
    };

    const deterministicRes = {
      valid: true,
      guaranteed_deltas: [
        { label: ru ? 'Стресс' : 'Stress', delta_text: '-6', tone: 'pos' },
      ],
      odds: { deterministic: true },
    };

    const blockedRes = {
      valid: false,
      error_text: ru
        ? 'Кредитный рейтинг 540 ниже минимального порога 580 для ипотеки.'
        : 'Credit score 540 is below the minimum 580 threshold required for a mortgage.',
    };

    return `
      <div class="sb-stack">
        <div class="sb-demo-box">
          <div class="sb-section-label">Probabilistic Preview (Deltas + Odds + Rate + Warning)</div>
          ${renderPreviewSummaryHTML(readyRes, lang)}
        </div>
        <div class="sb-demo-box">
          <div class="sb-section-label">Deterministic 100% Preview</div>
          ${renderPreviewSummaryHTML(deterministicRes, lang)}
        </div>
        <div class="sb-demo-box">
          <div class="sb-section-label">Blocked Preview (valid: false)</div>
          ${renderPreviewSummaryHTML(blockedRes, lang)}
        </div>
        <div class="sb-demo-box">
          <div class="sb-section-label">Empty Ready Fallback</div>
          ${renderPreviewSummaryHTML({ valid: true }, lang)}
        </div>
      </div>`;
  },
};
