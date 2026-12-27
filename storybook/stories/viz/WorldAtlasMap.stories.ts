import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  buildWorldMapSVG,
  bindWorldMapInteractions,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, createMockCountries, storyLocale } from '../_fixtures/mock_data.js';
import { TW, cx } from '../../../internal/webui/src/ui_kit.js';

interface WorldAtlasArgs {
  overlay: string;
  selectedISO3: string;
}

const meta: Meta<WorldAtlasArgs> = {
  title: 'Data Visualizations/World Atlas Map',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Offline Natural Earth 110m 186-country vector choropleth (`buildWorldMapSVG`) with interactive zoom, pan, region focus, hover pills, and migration arcs (`bindWorldMapInteractions`).',
      },
    },
  },
  argTypes: {
    overlay: { control: 'select', options: ['gdp', 'col', 'visa', 'inflation', 'stability', 'rate'] },
    selectedISO3: { control: 'select', options: ['GBR', 'DEU', 'CHE', 'USA', 'JPN', 'SGP', 'BRA', 'NGA'] },
  },
  args: {
    overlay: 'gdp',
    selectedISO3: 'CHE',
  },
};

export default meta;

export const InteractiveAtlasWithMigrationArcs: StoryObj<WorldAtlasArgs> = {
  render: ({ overlay, selectedISO3 }, { globals }) => {
    const locale = storyLocale(globals);
    hydrateMockState(locale);
    const countries = createMockCountries(locale);
    const migrationOverlay = {
      meta: {
        birth_iso3: 'GBR',
        current_iso3: 'GBR',
        lived_isos: ['GBR', 'DEU'],
        visited_isos: ['JPN', 'CHE'],
        alert_isos: ['NGA'],
      },
      items: [
        { from_lon: -2.24, from_lat: 53.48, to_lon: 8.54, to_lat: 47.37, from_city: 'Manchester', to_city: 'Zurich' },
        { from_lon: -2.24, from_lat: 53.48, to_lon: 139.69, to_lat: 35.68, from_city: 'Manchester', to_city: 'Tokyo' },
      ],
    };

    const wrap = document.createElement('div');
    wrap.className = 'sb-demo-box';
    const status = document.createElement('div');
    status.className = cx(TW.smallNote, TW.muted);
    status.style.marginTop = '8px';
    status.textContent = `Selected ISO3: ${selectedISO3}`;

    const mapBox = document.createElement('div');
    mapBox.innerHTML = buildWorldMapSVG(countries, overlay, selectedISO3, migrationOverlay);
    bindWorldMapInteractions(mapBox, countries, overlay, (iso) => {
      status.textContent = `Clicked country ISO3: ${iso}`;
    });

    wrap.appendChild(mapBox);
    wrap.appendChild(status);
    return wrap;
  },
};
