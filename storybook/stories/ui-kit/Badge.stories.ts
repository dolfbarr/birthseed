import type { Meta, StoryObj } from '@storybook/html-vite';
import { badge, type BadgeOptions } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta<BadgeOptions> = {
  title: 'UI Kit/Badge',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Semantic status pill (`badge()`). Supports 7 tones (`""`, `pos`, `neg`, `warn`, `accent`, `crit`, `subtle`), optional SVG icon, safe ellipsis truncation (`trunc: true` wraps inner text in `.pill-trunc-text` instead of applying `text-overflow` on `inline-flex`), and multi-line wrapping (`wrap: true`, `border-radius: 8px`).',
      },
    },
  },
  argTypes: {
    label: { control: 'text' },
    tone: { control: 'select', options: ['', 'pos', 'neg', 'warn', 'accent', 'crit', 'subtle'] },
    iconId: { control: 'select', options: ['', 'i-check', 'i-alert', 'i-shield', 'i-spark', 'i-clock', 'i-lock'] },
    trunc: { control: 'boolean' },
    wrap: { control: 'boolean' },
    title: { control: 'text' },
  },
  args: {
    label: 'Job Search Active',
    tone: 'pos',
    iconId: 'i-check',
    trunc: false,
    wrap: false,
    title: 'Active monthly recruiter matching',
  },
};

export default meta;

export const Playground: StoryObj<BadgeOptions> = {
  render: (args) => badge(args),
};

export const AllTonesAndModes: StoryObj<BadgeOptions> = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        <div class="sb-row">
          ${badge({ label: ru ? 'Базовый' : 'Default' })}
          ${badge({ label: ru ? 'Доступно' : 'Positive', tone: 'pos', iconId: 'i-check' })}
          ${badge({ label: ru ? 'Внимание' : 'Warning', tone: 'warn', iconId: 'i-alert' })}
          ${badge({ label: ru ? 'Дефицит' : 'Negative', tone: 'neg', iconId: 'i-alert' })}
          ${badge({ label: ru ? 'Акцент' : 'Accent', tone: 'accent', iconId: 'i-spark' })}
          ${badge({ label: ru ? 'Критично' : 'Critical', tone: 'crit', iconId: 'i-shield' })}
          ${badge({ label: ru ? 'Архив' : 'Subtle', tone: 'subtle' })}
        </div>
        <div class="sb-row" style="max-width: 320px">
          ${badge({
            label: ru ? 'Очень длинный заголовок карьерного достижения для проверки обрезки' : 'Very long career achievement label verifying safe truncation',
            tone: 'accent',
            trunc: true,
          })}
        </div>
        <div style="max-width: 260px">
          ${badge({
            label: ru ? 'Многострочное уведомление со скруглением 8px вместо деформированной капсулы' : 'Multi-line wrapped status badge using 8px radius instead of a distorted stadium pill',
            tone: 'warn',
            wrap: true,
          })}
        </div>
      </div>`;
  },
};
