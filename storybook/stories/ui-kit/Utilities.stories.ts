import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  resolveText,
  svgIcon,
  dataTable,
  lookupAvailability,
  TW,
  cx,
  btnClass,
  pillClass,
  chronRowClass,
  barFillClass,
  toastChipClass,
  notifItemClass,
  calloutClass,
  modalSizeClass,
} from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'UI Kit/Utilities (resolveText & svgIcon)',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Safe DTO unwrapping (`resolveText()`) preventing `[object Object]` leaks across `{ key, text }`, nested `{ label }`, `{ title }`, `{ name }`, `{ value_text }`, and array inputs, plus `svgIcon()` sprite rendering.',
      },
    },
  },
};

export default meta;

export const ResolveTextContract: StoryObj = {
  render: () => {
    const cases: readonly [string, unknown, string][] = [
      ['Plain string', 'Airline Captain', resolveText('Airline Captain')],
      ['LocalizedText { key, text }', { key: 'modern.role.pilot', text: 'Командир воздушного судна' }, resolveText({ key: 'modern.role.pilot', text: 'Командир воздушного судна' })],
      ['Nested { label: { text } }', { label: { text: 'Family Home' } }, resolveText({ label: { text: 'Family Home' } })],
      ['Array of LocalizedText', [{ text: 'English' }, { text: 'German' }], resolveText([{ text: 'English' }, { text: 'German' }])],
      ['Null with fallback', null, resolveText(null, 'Fallback Label')],
    ];

    const availSample = lookupAvailability('buy_index', [{ cmd_type: 'buy_index', available: true }]);
    const rowsHtml = cases
      .map(
        ([name, input, output]) => `
        <tr>
          <td>${name}</td>
          <td class="${cx('mono', TW.smallNote)}">${JSON.stringify(input)}</td>
          <td><strong>${output}</strong></td>
        </tr>`,
      )
      .join('');

    return `
      <div class="sb-stack">
        <div class="sb-row">
          ${svgIcon('i-check', 'ico-sm')}
          <strong>Zero <code>[object Object]</code> guarantee</strong>
          <span class="${pillClass({ tone: availSample ? 'pos' : '' })}">lookupAvailability: ${availSample ? 'available' : 'missing'}</span>
        </div>
        ${dataTable({
          columns: [{ label: 'Case' }, { label: 'Input' }, { label: 'resolveText() Output' }],
          rowsHtml,
        })}
      </div>`;
  },
};

export const TailwindUtilityBuilders: StoryObj = {
  render: () => `
    <div class="sb-stack">
      <div class="sb-row">
        <button class="${btnClass({ variant: 'primary' })}" type="button">Primary</button>
        <button class="${btnClass({ variant: 'secondary' })}" type="button">Secondary</button>
        <button class="${btnClass({ variant: 'danger', compact: true })}" type="button">Danger</button>
        <span class="${pillClass({ tone: 'pos' })}">Positive</span>
        <span class="${pillClass({ tone: 'accent' })}">Accent</span>
      </div>
      <div class="${chronRowClass('positive', 'milestone')}">
        <span class="${TW.chronDate}">2058-08</span>
        <span>Milestone chronicle row via chronRowClass()</span>
      </div>
      <div class="${TW.barTrack}">
        <div class="${barFillClass('healthy')}" style="width: 78%"></div>
      </div>
      <div class="${toastChipClass('milestone')}">Toast chip via toastChipClass()</div>
      <div class="${notifItemClass({ severity: 'opportunity', unread: true })}">Unread notification via notifItemClass()</div>
      <div class="${calloutClass('accent')}">Callout banner via calloutClass()</div>
      <div class="${cx(TW.smallNote, TW.muted)}">Modal preset classes: <code>${modalSizeClass('narrow')}</code></div>
    </div>`,
};
