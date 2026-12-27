import type { Meta, StoryObj } from '@storybook/html-vite';
import { card, emptyState, badge, button, TW } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'UI Kit/Card & Empty State',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Editorial container `card()` and blame-free `emptyState()` discovery card from `ui_kit.js`.',
      },
    },
  },
};

export default meta;

export const EditorialCardWithKVRows: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return card({
      title: ru ? 'Автоинвестирование (DCA)' : 'Auto-Investing (DCA)',
      badgeHtml: badge({
        label: ru ? 'Сбалансированный 50/50 · 10% от свободного кэша' : 'Balanced 50/50 · 10% free cashflow',
        tone: 'pos',
      }),
      actionsHtml: button({
        label: ru ? 'Настроить' : 'Configure',
        variant: 'primary',
      }),
      bodyHtml: `
        <div class="kv-list">
          <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Подушка безопасности' : 'Emergency Reserve'}</span><strong class="mono">24 ${ru ? 'мес.' : 'months'}</strong></div>
          <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Целевое распределение' : 'Target Allocation'}</span><strong>50% ETF / 50% Bonds</strong></div>
          <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Налоговое резидентство' : 'Tax Residency'}</span><strong>${ru ? 'Великобритания' : 'United Kingdom'}</strong></div>
        </div>`,
    });
  },
};

export const EmptyStates: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        ${emptyState({
          iconId: 'i-briefcase',
          title: ru ? 'Вакансий пока нет' : 'No Active Vacancies Yet',
          description: ru
            ? 'Запустите активный поиск работы или кампанию, чтобы получать целевые предложения по вашему профилю.'
            : 'Enable active job search or launch a targeted hunt to discover roles matching your resume and credentials.',
          actionHtml: button({ label: ru ? 'Включить поиск работы' : 'Start Job Search', variant: 'primary' }),
        })}
        ${emptyState({
          iconId: 'i-paw',
          title: ru ? 'Питомцев пока нет' : 'No Pets Yet',
          description: ru
            ? 'Приютите собаку, кошку или птицу — питомцы снижают стресс и приносят тёплые события.'
            : 'Adopt a companion from a local shelter to buffer stress and unlock lifelong bond milestones.',
          badgeHtml: badge({ label: ru ? 'Доступно' : 'Available', tone: 'subtle' }),
          actionHtml: button({ label: ru ? 'Приютить питомца' : 'Adopt a Pet', variant: 'secondary', iconId: 'i-paw' }),
        })}
      </div>`;
  },
};
