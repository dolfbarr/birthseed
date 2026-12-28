import type { Meta, StoryObj } from '@storybook/html-vite';
import { buildFamilyTreeSVG, bindFamilyTreeInteractions } from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, mountDOMStory, storyLocale } from '../_fixtures/mock_data.js';

const meta: Meta = {
  title: 'Visualizations/Family Tree Interactions',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component: 'Interactive pan/zoom bindings for the family tree SVG via `bindFamilyTreeInteractions`.',
      },
    },
  },
};

export default meta;

export const InteractiveZoom: StoryObj = {
  render: (_args, ctx) => {
    const locale = storyLocale(ctx);
    return mountDOMStory((root) => {
      hydrateMockState(locale);
      let zoom = 1;
      root.innerHTML = buildFamilyTreeSVG(
        {
          items: [
            { id: '1', name: 'Elena Vance', relation: 'self', generation: 0, alive: true, age_years: 34 },
            { id: '2', name: 'Arthur Vance', relation: 'father', generation: -1, alive: true, age_years: 62 },
          ],
          meta: { active_id: '1' },
        },
        locale,
        zoom,
      );
      bindFamilyTreeInteractions(root, () => zoom, (next) => { zoom = next; });
    });
  },
};
