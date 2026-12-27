import type { Meta, StoryObj } from '@storybook/html-vite';
import { resolveText, svgIcon } from '../../../internal/webui/src/ui_kit.js';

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

    return `
      <div class="sb-stack">
        <div class="sb-row">
          ${svgIcon('i-check', 'ico-sm')}
          <strong>Zero <code>[object Object]</code> guarantee</strong>
        </div>
        <table class="data-table">
          <thead><tr><th>Case</th><th>Input</th><th>resolveText() Output</th></tr></thead>
          <tbody>
            ${cases
              .map(
                ([name, input, output]) => `
                <tr>
                  <td>${name}</td>
                  <td class="mono small-note">${JSON.stringify(input)}</td>
                  <td><strong>${output}</strong></td>
                </tr>`,
              )
              .join('')}
          </tbody>
        </table>
      </div>`;
  },
};
