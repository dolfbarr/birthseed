import type { Meta, StoryObj } from '@storybook/html-vite';
import { lockedAction, type LockedActionOptions } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta<LockedActionOptions> = {
  title: 'UI Kit/Locked Action',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Compact disabled action button (`lockedAction()`) implementing T2 pre-click gating (`AGENTS.md §7`): renders a concise non-overflowing label + full localized tooltip reason instead of letting players click into an error toast.',
      },
    },
  },
  argTypes: {
    label: { control: 'text' },
    shortReason: { control: 'text' },
    reason: { control: 'text' },
    iconId: { control: 'select', options: ['i-lock', 'i-clock', 'i-shield'] },
  },
  args: {
    label: 'Take Mortgage',
    shortReason: 'Credit 580+',
    reason: 'Requires credit score 580+ and 20% down payment (€45,000).',
    iconId: 'i-lock',
  },
};

export default meta;

export const Playground: StoryObj<LockedActionOptions> = {
  render: (args) => lockedAction(args),
};

export const CommonGatingStates: StoryObj<LockedActionOptions> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-row">
        ${lockedAction({
          label: ru ? 'Купить дом' : 'Buy Home',
          shortReason: ru ? 'Рейтинг 580+' : 'Score 580+',
          reason: ru ? 'Требуется кредитный рейтинг от 580 и первый взнос €45,000.' : 'Requires credit score 580+ and €45,000 down payment.',
        })}
        ${lockedAction({
          label: ru ? 'Пересдать экзамен' : 'Retake Exam',
          shortReason: ru ? 'Через 3 мес.' : 'In 3m',
          reason: ru ? 'Повторная попытка лицензирования откроется через 3 месяца.' : 'License retake cooldown expires in 3 months.',
          iconId: 'i-clock',
        })}
        ${lockedAction({
          label: ru ? 'Подать заявку' : 'Apply Role',
          shortReason: ru ? 'Сначала сложите полномочия' : 'Resign public office first',
          reason: ru ? 'Полная политическая должность несовместима с частной работой.' : 'Full-time public office holders cannot hold private employment.',
        })}
      </div>`;
  },
};
