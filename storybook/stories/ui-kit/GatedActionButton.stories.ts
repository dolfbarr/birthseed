import type { Meta, StoryObj } from '@storybook/html-vite';
import { gatedActionButton, TW, cx, pillClass, type GatedActionButtonOptions } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta<GatedActionButtonOptions> = {
  title: 'UI Kit/Gated Action Button',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Single-source backend-gated action button (`gatedActionButton()`): enforces T1 hide (`age_locked`/`prereq`/`blocked`/`hidden`/`inapplicable` -> empty string), T2 locked (`need_cash`/`cooldown`/`locked` -> `lockedAction()`), and enabled `button()` when `available`.',
      },
    },
  },
  argTypes: {
    cmd: { control: 'text' },
    label: { control: 'text' },
    status: {
      control: 'select',
      options: ['available', 'need_cash', 'cooldown', 'locked', 'age_locked', 'prereq', 'blocked', 'hidden'],
    },
    reason: { control: 'text' },
    shortReason: { control: 'text' },
    primary: { control: 'boolean' },
    compact: { control: 'boolean' },
  },
  args: {
    cmd: 'take_mortgage',
    label: 'Apply for Mortgage',
    status: 'available',
    reason: 'Requires €42,000 down payment',
    shortReason: 'Need €42k',
    primary: true,
    compact: false,
  },
};

export default meta;

export const Playground: StoryObj<GatedActionButtonOptions> = {
  render: (args) => {
    const html = gatedActionButton(args);
    if (!html) {
      return `<span class="${pillClass({ tone: 'subtle' })}">T1 Hidden (returns empty string "")</span>`;
    }
    return html;
  },
};

export const T1AndT2Matrix: StoryObj<GatedActionButtonOptions> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    const availabilityMap = {
      start_business: { available: true },
      buy_property: { available: false, gate_reason: 'need_cash', lock_reason: ru ? 'Недостаточно средств (€45,000)' : 'Insufficient funds (€45,000)' },
      retake_license: { available: false, gate_reason: 'cooldown', lock_reason: ru ? 'Повтор через 2 мес.' : 'Available in 2 months' },
      run_for_office: { available: false, status: 'age_locked', lock_reason: ru ? 'Доступно с 25 лет' : 'Available from age 25' },
    };

    const hiddenOut = gatedActionButton({
      cmd: 'run_for_office',
      label: ru ? 'Баллотироваться' : 'Run for Office',
      availabilityMap,
    });

    return `
      <div class="sb-stack">
        <div class="sb-row">
          ${gatedActionButton({
            cmd: 'start_business',
            label: ru ? 'Открыть бизнес' : 'Launch Business',
            availabilityMap,
            primary: true,
            iconId: 'i-building',
          })}
          ${gatedActionButton({
            cmd: 'buy_property',
            label: ru ? 'Купить жильё' : 'Buy Property',
            availabilityMap,
            shortReason: ru ? 'Нужно €45к' : 'Need €45k',
          })}
          ${gatedActionButton({
            cmd: 'retake_license',
            label: ru ? 'Экзамен на лицензию' : 'License Exam',
            availabilityMap,
          })}
        </div>
        <div class="${cx(TW.smallNote, TW.muted)}">
          T1 hidden output for <code>age_locked</code>: <code>${JSON.stringify(hiddenOut)}</code>
        </div>
      </div>`;
  },
};
