import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderMainMenu,
  renderSaveLoadModal,
  renderScenarioOptions,
  renderDynamicSettingsOptions,
} from '../../../internal/webui/src/render_panels.js';
import { hydrateMockState, mountDOMStory, storyLocale } from '../_fixtures/mock_data.js';
import { TW, btnClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Shell & Patterns/Main Menu, Save Manager & Settings',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderMainMenu`, `renderSaveLoadModal`, `renderScenarioOptions`, and `renderDynamicSettingsOptions`.',
      },
    },
  },
};

export default meta;

export const MainMenuCardsAndSaves: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const html = `
      <div class="sb-stack">
        <div class="sb-grid-3">
          <div class="sb-demo-box"><div id="main-menu-resume-preview"></div></div>
          <div class="sb-demo-box"><div id="main-menu-weekly-card"></div></div>
          <div class="sb-demo-box"><div id="main-menu-legacy-card"></div></div>
        </div>
        <div class="sb-demo-box">
          <div class="sb-section-label">${ru ? 'Сохранённые жизни (Главное меню)' : 'Saved Lives (Main Menu)'}</div>
          <div id="main-menu-saves-list"></div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderMainMenu(bundle.timelines, { overview: bundle.overview, portfolio: bundle.portfolio }, {
        weekly: { week_id: '2026-W52', title: ru ? 'Недельный вызов: Архитектор в Цюрихе' : 'Weekly Challenge: Zurich Architect', code: 'BS25-ZRH-8841' },
        hof: [{ full_name: ru ? 'Елена Конти' : 'Elena Conti', lifespan: '1970–2054 (84)', net_worth_display: '€1.82M' }],
        onStartWeekly: () => {},
        onLoadTimeline: () => {},
      });
    });
  },
};

export const SaveLoadAndDynamicSettings: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const html = `
      <div class="sb-grid-2">
        <div class="sb-demo-box sb-stack">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${ru ? 'Менеджер сохранений (F9)' : 'Save / Load Manager (F9)'}</strong>
            <button id="btn-sl-open-folder" class="${btnClass({ extra: 'hidden' })}" type="button"></button>
          </div>
          <div class="${TW.subNav}">
            <button class="sub-btn active" data-sl-filter="all" type="button">${ru ? 'Все' : 'All'}</button>
            <button class="sub-btn" data-sl-filter="manual" type="button">${ru ? 'Ручные' : 'Manual'}</button>
          </div>
          <div id="save-load-body"></div>
        </div>

        <div class="sb-demo-box sb-stack">
          <strong class="${TW.cardTitle}">${ru ? 'Динамические опции настроек и сценариев' : 'Dynamic Settings & Scenarios'}</strong>
          <label class="${TW.fieldLabel}"><span>${ru ? 'Сценарий' : 'Scenario'}</span><select id="new-scenario-select" class="${TW.textInput}"></select></label>
          <label class="${TW.fieldLabel}"><span>${ru ? 'Тема' : 'Theme'}</span><select id="set-theme" class="${TW.textInput}"></select></label>
          <label class="${TW.fieldLabel}"><span>${ru ? 'Язык' : 'Language'}</span><select id="set-lang" class="${TW.textInput}"></select></label>
          <label class="${TW.fieldLabel}"><span>${ru ? 'Валюта' : 'Display Currency'}</span><select id="set-currency" class="${TW.textInput}"></select></label>
          <label class="${TW.fieldLabel}"><span>${ru ? 'Темп событий' : 'Storyteller Pacing'}</span><select id="set-storyteller-preset" class="${TW.textInput}"></select></label>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderSaveLoadModal(bundle.timelines, 'tl-main', {
        onLoad: () => {},
        onFork: () => {},
        onRename: () => {},
        onDelete: () => {},
      });
      renderScenarioOptions([
        { id: 'founder_grind', title: ru ? 'Основатель стартапа' : 'Startup Founder', difficulty: 'Hard', category: 'business', summary: '' },
        { id: 'quiet_steward', title: ru ? 'Хранитель династии' : 'Dynasty Steward', difficulty: 'Normal', category: 'dynasty', summary: '' },
      ]);
      renderDynamicSettingsOptions();
    });
  },
};
