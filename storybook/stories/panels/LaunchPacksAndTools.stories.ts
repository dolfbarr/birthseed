import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderLaunchModal,
  renderStudioPreview,
  renderStudioAttributeSummary,
  renderStudioPresetsSelect,
  renderPackManagerCard,
} from '../../../internal/webui/src/render_launch.js';
import {
  renderReplayVerifyReport,
  renderLicensesModalText,
} from '../../../internal/webui/src/render_tools.js';
import { hydrateMockState, mountDOMStory, money, storyLocale } from '../_fixtures/mock_data.js';
import { TW, cx, pillClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Domain Panels/Launch Studio, Packs & Offline Tools',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers 100% of `render_launch.js` (`renderLaunchModal`, `renderStudioPreview`, `renderStudioAttributeSummary`, `renderStudioPresetsSelect`, `renderPackManagerCard`) and `render_tools.js` (`renderReplayVerifyReport`, `renderLicensesModalText`).',
      },
    },
  },
};

export default meta;

export const LaunchStudioAndPackManager: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const catalog = {
      total_countries: 186,
      total_cities: 1116,
      regions: [
        { key: 'whole_world', label: ru ? 'Весь мир' : 'Whole World', country_count: 186, city_count: 1116 },
        { key: 'europe', label: ru ? 'Европа' : 'Europe', country_count: 44, city_count: 280 },
        { key: 'asia', label: ru ? 'Азия' : 'Asia', country_count: 48, city_count: 340 },
      ],
      cities: [
        { city_id: 'modern:city:manchester', city_name: ru ? 'Манчестер' : 'Manchester', country_name: ru ? 'Великобритания' : 'United Kingdom', country_iso3: 'GBR', median_formal_wage: money(4400, '€', 'EUR'), col_mult: 1.12 },
        { city_id: 'modern:city:zurich', city_name: ru ? 'Цюрих' : 'Zurich', country_name: ru ? 'Швейцария' : 'Switzerland', country_iso3: 'CHE', median_formal_wage: money(8200, '€', 'EUR'), col_mult: 1.58 },
      ],
      scenarios: [
        { id: 'founder_grind', title: ru ? 'Основатель стартапа' : 'Startup Founder', difficulty: 'Hard', category: 'business', summary: ru ? 'Начните с €5,000 и выведите компанию на IPO.' : 'Bootstrap from €5,000 to a public IPO.' },
      ],
      family_classes: [{ id: 'middle', label: ru ? 'Средний класс' : 'Middle Class' }],
    };

    const packsInfo = {
      active_order: ['core', 'modern-2026'],
      sim_pack_hash: 'a4f98e21c03d9b12',
      stateless: false,
      packs: [
        { id: 'core', kind: 'core', version: '3.2.1', builtin: true },
        { id: 'modern-2026', kind: 'scenario', version: '3.2.1', builtin: true },
        { id: 'community-nordic-flavor', kind: 'mod', version: '1.0.0', builtin: false },
      ],
    };

    const poolInfo = {
      preview_full_name_en: 'David Li',
      preview_full_name_ru: 'Дэвид Ли',
      pool_id: 'gbr_modern',
      declension_class: 'none',
      display_order: 'given_family',
      given_names: [{ en: 'David', ru: 'Дэвид' }, { en: 'Elena', ru: 'Елена' }],
      surnames: [{ en: 'Li', ru: 'Ли' }, { en: 'Webb', ru: 'Уэбб' }],
      ethnicities: [{ id: 'british', en: 'British', ru: 'Британское' }],
    };

    const html = `
      <div class="sb-stack">
        <div class="sb-grid-2">
          <div class="sb-demo-box sb-stack">
            <div class="sb-section-label">Launch Modal Regions, Cities & Studio Preview</div>
            <div class="${TW.subNav}" role="tablist" aria-label="Launch Modes">
              <button class="sub-btn active" data-launch-tab="random_birth" role="tab" aria-selected="true" type="button">Random Birth</button>
              <button class="sub-btn" data-launch-tab="custom_birth" role="tab" aria-selected="false" type="button">Custom Studio</button>
              <button class="sub-btn" data-launch-tab="scenario" role="tab" aria-selected="false" type="button">Scenarios</button>
            </div>
            <div id="launch-pane-random_birth">
              <div id="launch-regions-list" class="sb-row"></div>
              <div id="launch-weekly-summary" style="margin-top: 8px"></div>
            </div>
            <div id="launch-pane-custom_birth">
              <div class="sb-row">
                <div id="studio-portrait-preview"></div>
                <div class="sb-stack" style="gap: 4px">
                  <strong id="studio-name-preview-en"></strong>
                  <span id="studio-name-preview-ru" class="${cx(TW.muted, TW.smallNote)}"></span>
                  <span id="studio-pool-badge" class="${pillClass({ tone: 'subtle' })}"></span>
                </div>
              </div>
              <div class="sb-row" style="margin-top: 8px">
                <select id="studio-preset-select" class="${TW.textInput}" aria-label="Studio Preset"></select>
                <select id="launch-studio-mode" class="${TW.textInput}" aria-label="Studio Mode"><option value="point_buy" selected>Point Buy</option><option value="sandbox">Sandbox</option></select>
                <span id="studio-pointbuy-pill" class="${pillClass({ tone: 'accent' })}"></span>
              </div>
              <div class="sb-row" style="margin-top: 8px">
                ${['int', 'phy', 'cha', 'wil', 'luk'].map((a) => `<label class="${TW.smallNote}">${a.toUpperCase()} <input id="launch-attr-${a}" type="range" min="4" max="20" value="12"><span id="val-attr-${a}" class="mono">12</span></label>`).join('')}
              </div>
              <div id="launch-city-count" class="${cx(TW.smallNote, TW.muted)}"></div>
              <table class="${TW.dataTable}"><tbody id="launch-cities-body"></tbody></table>
              <datalist id="dl-studio-given"></datalist>
              <datalist id="dl-studio-surname"></datalist>
              <select id="launch-ethnicity" class="hidden"></select>
              <select id="launch-secondary-ethnicity" class="hidden"></select>
              <select id="launch-family-class" class="hidden"></select>
            </div>
            <div id="launch-pane-scenario" class="hidden"><div id="launch-scenarios-list"></div></div>
            <div id="launch-saved-list"></div>
          </div>

          <div class="sb-demo-box sb-stack">
            <div class="sb-section-label">Pack Manager Card (renderPackManagerCard)</div>
            <div id="launch-packs-meta" class="${cx(TW.smallNote, TW.muted)}"></div>
            <div id="launch-packs-list" class="sb-stack" style="gap: 6px"></div>
          </div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderLaunchModal(catalog, packsInfo, { week_id: '2026-W52', title: 'Zurich Architect', code: 'BS25-ZRH-8841' }, bundle.timelines, {});
      renderStudioPreview(poolInfo);
      renderStudioAttributeSummary();
      renderStudioPresetsSelect([
        { id: 'balanced', name: ru ? 'Сбалансированный старт' : 'Balanced Start', launch: {} },
        { id: 'prodigy', name: ru ? 'Вундеркинд' : 'Prodigy', launch: {} },
      ]);
      renderPackManagerCard(packsInfo, {});
    });
  },
};

export const ReplayVerificationAndLicenses: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    hydrateMockState(locale);

    const html = `
      <div class="sb-grid-2">
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">${ru ? 'Криптографическая проверка реплея (renderReplayVerifyReport)' : 'Cryptographic Replay Verification'}</div>
          <div id="replay-verify-out"></div>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">${ru ? 'Лицензии и открытые данные (renderLicensesModalText)' : 'Third-Party & Open-Data Licenses'}</div>
          <pre id="tools-licenses-out" class="${cx(TW.smallNote, 'mono')}" style="white-space: pre-wrap; margin: 0"></pre>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderReplayVerifyReport({
        verified: true,
        sim_version: '3.2.1',
        commands_played: 148,
        expected: { state_sha256: '9f4a8b12d0e7c112aa44', final_tick: 384, final_age: 32, net_worth_usd: 14285000 },
        actual: { state_sha256: '9f4a8b12d0e7c112aa44', final_tick: 384, final_age: 32, net_worth_usd: 14285000 },
      });
      renderLicensesModalText({
        text: 'Birthseed Clean-Room Commercial Open Data\n- UN WPP 2024 (CC BY 3.0 IGO)\n- World Bank WDI (CC BY 4.0)\n- Natural Earth 110m (Public Domain)\n- Lucide Icons (ISC)',
      });
    });
  },
};
