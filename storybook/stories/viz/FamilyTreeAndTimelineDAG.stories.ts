import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  bindFamilyTreeInteractions,
  buildFamilyTreeHTML,
  buildTimelineDAGHTML,
  resolveTimelineRoot,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, createMockFamilyTree, storyLocale } from '../_fixtures/mock_data.js';

const meta: Meta = {
  title: 'Data Visualizations/Family Tree & Timeline DAG',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Interactive multi-generation nuclear-couple SVG pedigree (`buildFamilyTreeHTML`) and counterfactual branch DAG (`buildTimelineDAGHTML`).',
      },
    },
  },
};

export default meta;

export const NuclearCoupleFamilyTree: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    hydrateMockState(locale);
    const box = document.createElement('div');
    box.className = 'sb-demo-box';
    box.innerHTML = buildFamilyTreeHTML(createMockFamilyTree(locale));
    let zoom = 1;
    bindFamilyTreeInteractions(box, () => zoom, (z) => { zoom = z; });
    return box;
  },
};

export const CounterfactualTimelineDAG: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    hydrateMockState(locale);
    const timelines = [
      { id: 'tl-root', name: ru ? 'Линия рождения (1994)' : 'Origin Birth Line (1994)', head_tick: 240, is_ironman: false },
      { id: 'tl-career', parent_id: 'tl-root', name: ru ? 'Авиация — Манчестер' : 'Aviation — Manchester', head_tick: 384, is_ironman: false },
      { id: 'tl-startup', parent_id: 'tl-root', name: ru ? 'Стартап — Цюрих' : 'Startup — Zurich', head_tick: 396, is_ironman: true },
      { id: 'tl-heir', parent_id: 'tl-career', name: ru ? 'Поколение 2 — Лео Ли' : 'Gen 2 — Leo Li', head_tick: 720, is_ironman: false },
    ];
    const byId = new Map(timelines.map((tl) => [tl.id, tl]));
    const rootId = resolveTimelineRoot(timelines[3], byId);
    return `<div class="sb-demo-box" data-root-id="${rootId}">${buildTimelineDAGHTML(timelines, 'tl-career')}</div>`;
  },
};
