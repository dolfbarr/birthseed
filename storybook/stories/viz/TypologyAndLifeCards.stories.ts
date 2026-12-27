import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  archetypeCodeForAxes,
  computeTypologyPalette,
  buildTypologyEmblemSVG,
  buildMyGrainSparklineSVG,
  buildVillageDioramaSVG,
  buildShareableLifeCardSVG,
  buildAgingPortraitSVG,
  buildPrintableLifeAlbumHTML,
} from '../../../internal/webui/src/render_viz.js';
import { hydrateMockState, money, storyLocale, storyTheme } from '../_fixtures/mock_data.js';
import { pillClass } from '../../../internal/webui/src/ui_kit.js';

interface TypologyArgs {
  horizon: number;
  venture: number;
  devotion: number;
  purpose: number;
}

const meta: Meta<TypologyArgs> = {
  title: 'Data Visualizations/Typology, Diorama & Life Cards',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Generative behavioral typology & legacy visuals: `buildTypologyEmblemSVG()`, `archetypeCodeForAxes()`, `computeTypologyPalette()`, `buildMyGrainSparklineSVG()`, `buildVillageDioramaSVG()`, `buildShareableLifeCardSVG()`, `buildAgingPortraitSVG()`, and `buildPrintableLifeAlbumHTML()`.',
      },
    },
  },
  argTypes: {
    horizon: { control: { type: 'range', min: -100, max: 100, step: 5 } },
    venture: { control: { type: 'range', min: -100, max: 100, step: 5 } },
    devotion: { control: { type: 'range', min: -100, max: 100, step: 5 } },
    purpose: { control: { type: 'range', min: -100, max: 100, step: 5 } },
  },
  args: {
    horizon: 48,
    venture: 34,
    devotion: -25,
    purpose: 62,
  },
};

export default meta;

export const TypologyEmblemAndMyGrain: StoryObj<TypologyArgs> = {
  render: ({ horizon, venture, devotion, purpose }, { globals }) => {
    const lang = storyLocale(globals);
    const dark = !['light', 'warm-sepia', 'okabe-ito-light', 'high_contrast_light'].includes(storyTheme(globals));
    hydrateMockState(lang);
    const axes = [horizon, venture, devotion, purpose];
    const aspired = [60, 50, 20, 75];
    const code = archetypeCodeForAxes(axes);
    const pal = computeTypologyPalette(axes);
    const grain = [
      { axes: [-15, 10, 20, 15] },
      { axes: [18, 22, 5, 38] },
      { axes: [35, 28, -12, 51] },
      { axes },
    ];
    return `
      <div class="sb-grid-2">
        <div class="sb-demo-box sb-stack">
          <div class="sb-row">
            <span class="${pillClass({ tone: 'accent', extra: 'mono' })}">${code}</span>
            <span class="${pillClass({ extra: 'mono' })}">Dark: ${pal.dark_primary}</span>
            <span class="${pillClass({ extra: 'mono' })}">Light: ${pal.light_primary}</span>
          </div>
          <div style="max-width: 240px">${buildTypologyEmblemSVG(axes, aspired, dark)}</div>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">Cross-Life "My Grain" Sparkline</div>
          ${buildMyGrainSparklineSVG(grain, lang)}
        </div>
      </div>`;
  },
};

export const VillageOfPastLivesDiorama: StoryObj<TypologyArgs> = {
  render: (_args, { globals }) => {
    const lang = storyLocale(globals);
    const dark = !['light', 'warm-sepia', 'okabe-ito-light', 'high_contrast_light'].includes(storyTheme(globals));
    hydrateMockState(lang);
    const plots = [
      { id: '1', full_name: 'David Li', archetype_code: 'GBAC', birth_country_iso3: 'GBR', age_years: 84, era_band: '2026+', dwelling_style: 'lighthouse', axes: [48, 34, -25, 62] },
      { id: '2', full_name: 'Elena Conti', archetype_code: 'RSKM', birth_country_iso3: 'ITA', age_years: 79, era_band: '1980s', dwelling_style: 'villa', axes: [-40, -30, 55, -20] },
      { id: '3', full_name: 'Kenji Sato', archetype_code: 'GBKM', birth_country_iso3: 'JPN', age_years: 91, era_band: '2000s', dwelling_style: 'garden_monument', axes: [62, 18, 44, -15] },
      { id: '4', full_name: 'Amina Okafor', archetype_code: 'RSAC', birth_country_iso3: 'NGA', age_years: 73, era_band: '2026+', dwelling_style: 'tower', axes: [-22, -18, -45, 70] },
    ];
    return `<div class="sb-demo-box">${buildVillageDioramaSVG(plots, { page: 0, pageSize: 6, totalCount: 4, darkMode: dark, lang })}</div>`;
  },
};

export const LifeCardPortraitAndPrintableAlbum: StoryObj<TypologyArgs> = {
  render: (_args, { globals }) => {
    const lang = storyLocale(globals);
    const bundle = hydrateMockState(lang);
    const summary = {
      meta: {
        full_name: bundle.overview.full_name,
        age_years: 84,
        death_cause: lang === 'ru' ? 'Естественные причины' : 'Natural Causes',
        final_city: bundle.overview.city_name,
        final_country: bundle.overview.country_name,
        final_nw: money(1480000, '€', 'EUR'),
        peak_nw: money(1890000, '€', 'EUR'),
        dynasty_generation: 2,
      },
    };
    const albumHtml = buildPrintableLifeAlbumHTML(
      {
        title: lang === 'ru' ? 'Альбом жизни — Дэвид Ли' : 'Life Album — David Li',
        full_name: bundle.overview.full_name,
        lifespan_text: '1994 – 2078 (84)',
        birth_place: 'Manchester, United Kingdom',
        current_place: 'Zurich, Switzerland',
        net_worth_text: '€1,480,000',
        dynasty_generation: 2,
        career_text: bundle.overview.career_title,
        typology: {
          axes: [48, 34, -25, 62],
          archetype_code: 'GBAC',
          archetype_name: 'Pathfinder',
          archetype_desc: 'Long-horizon builder balancing craft with bold leaps.',
          axis_rows: [{ name: 'Horizon', neg_label: 'Rooted', pos_label: 'Growth', value: 48, pole_code: 'G' }],
        },
        chapters: [{ number: 1, title: 'Early Wings', years: '1994–2018', city: 'Manchester', paragraphs: ['Completed flight academy with top honors.'] }],
        migration_isos: ['GBR', 'CHE'],
        curves: [{ net_worth_usd: 150000, survival_prob: 0.98 }, { net_worth_usd: 1480000, survival_prob: 0.45 }],
        family_nodes: [{ name: 'Sophia Webb', relation_text: 'Spouse', age_years: 83, typology_archetype: 'GBKC' }],
        farewells: ['Remembered for steady hands through every storm.'],
      },
      lang,
    );

    return `
      <div class="sb-stack">
        <div class="sb-grid-2">
          <div class="sb-demo-box">
            <div class="sb-section-label">Shareable End-of-Life Card</div>
            ${buildShareableLifeCardSVG(summary, bundle.overview, lang)}
          </div>
          <div class="sb-demo-box">
            <div class="sb-section-label">Aging Portrait SVG (Legacy Preview)</div>
            <div style="max-width: 180px">${buildAgingPortraitSVG(bundle.overview, lang)}</div>
          </div>
        </div>
        <div class="sb-demo-box">
          <div class="sb-section-label">Printable Life Album HTML Preview (Sandboxed iframe)</div>
          <iframe title="Printable Life Album Preview" sandbox="" style="width:100%;height:340px;border:1px solid var(--border);border-radius:var(--radius-md);background:#fff" srcdoc="${albumHtml.replace(/"/g, '&quot;')}"></iframe>
        </div>
      </div>`;
  },
};
