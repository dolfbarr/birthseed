import type { Meta, StoryObj } from '@storybook/html-vite';
import { button, dangerButton, type ButtonOptions } from '../../../internal/webui/src/ui_kit.js';

interface ButtonStoryArgs extends ButtonOptions {
  loading?: boolean;
}

const meta: Meta<ButtonStoryArgs> = {
  title: 'UI Kit/Button',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Canonical button primitives `button()` and `dangerButton()` from `ui_kit.js`. Enforce max 1 `.cmd-primary` per section/modal (`DESIGN.md §6.2`).',
      },
    },
  },
  argTypes: {
    label: { control: 'text' },
    variant: { control: 'select', options: ['primary', 'secondary', 'ghost', 'danger', 'icon'] },
    iconId: { control: 'select', options: ['', 'i-save', 'i-play', 'i-plus', 'i-trash', 'i-settings', 'i-download'] },
    disabled: { control: 'boolean' },
    loading: { control: 'boolean' },
    title: { control: 'text' },
  },
  args: {
    label: 'Save Life',
    variant: 'primary',
    iconId: 'i-save',
    disabled: false,
    loading: false,
    title: 'Quick Save (F5)',
  },
};

export default meta;

export const Playground: StoryObj<ButtonStoryArgs> = {
  render: ({ loading, ...args }) =>
    button({
      ...args,
      className: loading ? 'is-loading' : '',
    }),
};

export const AllVariants: StoryObj<ButtonStoryArgs> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        <div class="sb-row">
          ${button({ label: ru ? 'Сохранить' : 'Primary CTA', variant: 'primary', iconId: 'i-save' })}
          ${button({ label: ru ? 'Вторичное действие' : 'Secondary', variant: 'secondary', iconId: 'i-sliders' })}
          ${button({ label: ru ? 'Отмена' : 'Ghost', variant: 'ghost' })}
          ${dangerButton({ label: ru ? 'Удалить сохранение' : 'Danger Action', iconId: 'i-trash' })}
          ${button({ variant: 'icon', iconId: 'i-settings', title: ru ? 'Настройки' : 'Settings' })}
        </div>
        <div class="sb-row">
          ${button({ label: ru ? 'Заблокировано' : 'Disabled Primary', variant: 'primary', disabled: true })}
          ${button({ label: ru ? 'Недоступно' : 'Disabled Secondary', variant: 'secondary', disabled: true })}
          ${button({ label: ru ? 'Сохранение…' : 'Loading (Zero-CLS)', variant: 'primary', className: 'is-loading' })}
          ${dangerButton({ label: ru ? 'Недоступно' : 'Disabled Danger', disabled: true })}
        </div>
      </div>`;
  },
};
