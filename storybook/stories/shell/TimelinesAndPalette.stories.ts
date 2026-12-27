import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderTimelines,
  renderTimelineDiff,
  renderCommandCatalog,
  renderCommandSchemaForm,
  renderStructuredPreview,
  renderShortcutsHelpModal,
} from '../../../internal/webui/src/render_panels.js';
import { state } from '../../../internal/webui/src/state.js';
import type { CommandSchemaDTO } from '../../../internal/webui/src/types/app.js';
import { hydrateMockState, mountDOMStory, storyLocale } from '../_fixtures/mock_data.js';
import { TW, cx, btnClass, pillClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Shell & Patterns/Timelines, Command Palette & Shortcuts',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderTimelines`, `renderTimelineDiff`, `renderCommandCatalog`, `renderCommandSchemaForm`, `renderStructuredPreview`, and `renderShortcutsHelpModal`.',
      },
    },
  },
};

export default meta;

export const CommandPaletteAndSchemaForm: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    hydrateMockState(locale);
    state.actionsHubData = {
      meta: {
        categories: [
          { id: 'career', title: ru ? 'Карьера' : 'Career', ready_count: 2, locked_count: 1 },
          { id: 'finance', title: ru ? 'Финансы' : 'Finance', ready_count: 1, locked_count: 0 },
        ],
      },
      items: [
        {
          id: 'cmd-1',
          cmd_type: 'apply_job',
          title: ru ? 'Откликнуться на вакансию' : 'Apply for Position',
          subtitle: ru ? 'Подать заявку в выбранном секторе' : 'Submit an application in your target track',
          category: 'career',
          cat_title: ru ? 'Карьера' : 'Career',
          available: true,
          visibility: 'visible',
          cost_text: '+0 €',
        },
        {
          id: 'cmd-2',
          cmd_type: 'take_mortgage',
          title: ru ? 'Оформить ипотеку' : 'Apply for Mortgage',
          subtitle: ru ? 'Покупка жилья в выбранном городе' : 'Finance a residential property purchase',
          category: 'finance',
          cat_title: ru ? 'Финансы' : 'Finance',
          available: false,
          visibility: 'locked',
          lock_reason: ru ? 'Нужен рейтинг 580+' : 'Requires credit score 580+',
        },
      ],
    };

    const sampleCmd: CommandSchemaDTO = {
      type: 'set_focus',
      category: 'life',
      available: true,
      fields: [
        { name: 'focus', title: ru ? 'Месячный фокус' : 'Monthly Focus', type: 'string', enum: ['career', 'study', 'social', 'projects', 'rest'], default: 'career' },
        { name: 'notify', title: ru ? 'Уведомлять в хронике' : 'Record in Chronicle', type: 'bool', default: 'true' },
      ],
    };

    const html = `
      <div class="sb-demo-box sb-stack">
        <div class="sb-row" style="justify-content: space-between">
          <div id="cmd-cat-tabs" class="${TW.subNav}"></div>
          <button id="btn-cmd-toggle-locked" class="${btnClass()}" type="button"></button>
        </div>
        <div class="sb-grid-2">
          <div id="cmd-list" class="sb-stack" style="gap: 6px"></div>
          <div class="sb-stack">
            <div class="sb-row">
              <strong id="cmd-selected-title" class="${TW.cardTitle}"></strong>
              <span id="cmd-selected-badge" class="${pillClass()}"></span>
            </div>
            <div id="cmd-selected-desc" class="${cx(TW.smallNote, TW.muted)}"></div>
            <div id="cmd-schema-form" class="form-stack"></div>
            <div id="cmd-preview-box" class="${TW.previewBox}"></div>
            <div class="sb-row" style="justify-content: flex-end">
              <button id="btn-cmd-apply" class="${btnClass({ variant: 'primary' })}" type="button">${ru ? 'Запланировать' : 'Queue Action'}</button>
            </div>
          </div>
        </div>
        <div id="cmd-footer-meta" class="${cx(TW.smallNote, TW.muted)}"></div>
      </div>`;

    return mountDOMStory(html, () => {
      renderCommandCatalog('', () => {}, () => {});
      renderCommandSchemaForm(sampleCmd, () => {});
      renderStructuredPreview({
        valid: true,
        summary: ru ? 'Готово к постановке в очередь на следующий месяц.' : 'Ready to queue for next simulation tick.',
        odds: { base_rate: 0.72, final_odds: 0.86, deterministic: false },
        guaranteed_deltas: [
          { label: ru ? 'Нагрузка' : 'Load', delta: '+6 BW' },
          { label: ru ? 'Стресс' : 'Stress', delta: '-3' },
        ],
      });
    });
  },
};

export const TimelinesDiffAndShortcuts: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const html = `
      <div class="sb-grid-2">
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">${ru ? 'Ветки и сравнение (renderTimelines + renderTimelineDiff)' : 'Timelines & Diff'}</div>
          <div id="timeline-modal-list"></div>
          <div class="sb-row">
            <select id="diff-branch-a" class="${TW.textInput}" aria-label="${ru ? 'Ветка A' : 'Branch A'}"></select>
            <select id="diff-branch-b" class="${TW.textInput}" aria-label="${ru ? 'Ветка B' : 'Branch B'}"></select>
          </div>
          <div id="timeline-diff-result"></div>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">${ru ? 'Горячие клавиши (renderShortcutsHelpModal)' : 'Keyboard Shortcuts (renderShortcutsHelpModal)'}</div>
          <div id="shortcuts-body"></div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderTimelines(bundle.timelines, () => {});
      renderTimelineDiff({
        lca_branch: 'tl-main',
        lca_tick: 384,
        metrics: [
          { metric: ru ? 'Капитал (€)' : 'Net Worth (€)', value_a: 142850, value_b: 188400, delta_ba: 45550 },
          { metric: ru ? 'Здоровье' : 'Health', value_a: 92, value_b: 88, delta_ba: -4 },
          { metric: ru ? 'Стресс' : 'Stress', value_a: 28, value_b: 35, delta_ba: 7 },
        ],
      });
      renderShortcutsHelpModal();
    });
  },
};
