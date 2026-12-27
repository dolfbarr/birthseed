import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderHUDAndDossier,
  renderTrajectorySVG,
  renderMiniMarkets,
  renderRegimeBanner,
  renderVitals,
  renderVitalsModal,
} from '../../../internal/webui/src/render_hud.js';
import { state } from '../../../internal/webui/src/state.js';
import { TW, cx, btnClass, pillClass } from '../../../internal/webui/src/ui_kit.js';
import { hydrateMockState, mountDOMStory, storyLocale } from '../_fixtures/mock_data.js';

interface HUDVitalsArgs {
  vitalsTab: string;
}

const meta: Meta<HUDVitalsArgs> = {
  title: 'Shell & Patterns/HUD, Dossier, Vitals & Regime Banner',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers 100% of `render_hud.js`: `renderHUDAndDossier`, `renderTrajectorySVG`, `renderMiniMarkets`, `renderRegimeBanner`, `renderVitals`, and `renderVitalsModal`.',
      },
    },
  },
  argTypes: {
    vitalsTab: { control: 'select', options: ['overview', 'health', 'stress', 'load', 'resilience'] },
  },
  args: {
    vitalsTab: 'load',
  },
};

export default meta;

export const LeftAndRightSidebars: StoryObj<HUDVitalsArgs> = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    const regimeBundle = {
      overview: { in_conscription: true },
      active_processes: [
        {
          id: 'proc-conscription',
          kind: 'conscription',
          domain: 'life',
          title: ru ? 'Срочная служба (12 мес.)' : 'Compulsory Military Service (12m)',
          subtitle: ru ? 'Осталось 7 мес. · Стандартная часть' : '7 months remaining · Active duty',
          months_elapsed: 5,
          months_total: 12,
          months_remaining: 7,
          eta_date: '2059-03',
          route_tab: 'life',
        },
      ],
    };

    const html = `
      <div id="regime-banner" class="${cx(TW.regimeBanner, 'hidden')}"></div>
      <div class="sb-grid-2">
        <div class="sb-demo-box sb-stack" style="max-width: 320px">
          <div class="sb-row" style="justify-content: space-between">
            <span id="hud-identity" class="${TW.smallNote}"></span>
            <span id="hud-date-chip" class="${pillClass({ extra: 'mono' })}"></span>
          </div>
          <div id="dossier-portrait" class="hidden"></div>
          <strong id="dossier-name" class="${TW.cardTitle}"></strong>
          <span id="badge-timeline" class="${pillClass({ tone: 'subtle' })}"></span>
          <div id="dossier-sub" class="${cx(TW.smallNote, TW.muted)}"></div>
          <div id="dossier-meta" class="${cx(TW.smallNote, TW.muted)}"></div>
          <div id="dossier-chips" class="${TW.actionRow}"></div>
          <div id="dossier-moodlets" class="${TW.actionRow}"></div>
          <div class="kpi-strip-2">
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${ru ? 'Наличные' : 'Cash'}</div><div id="cf-cash" class="${TW.kpiVal}"></div></div>
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${ru ? 'Капитал' : 'Net Worth'}</div><div id="cf-nw" class="${TW.kpiVal}"></div></div>
          </div>
          <div class="kv-list">
            <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Доход' : 'Income'}</span><span id="cf-in" class="mono"></span></div>
            <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Расход' : 'Expenses'}</span><span id="cf-out" class="mono"></span></div>
            <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Остаток / мес.' : 'Net / mo'}</span><span id="cf-net" class="mono"></span></div>
            <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Акции' : 'Equities'}</span><span id="cf-equity" class="mono"></span></div>
            <div class="${TW.kvRow}"><span class="${TW.muted}">${ru ? 'Долг' : 'Debt'}</span><span id="cf-debt" class="mono"></span></div>
          </div>
          <span id="cf-delta-badge" class="${pillClass({ tone: 'pos' })}"></span>
          <div id="svg-chart-wrap"></div>
          <div class="sb-row">
            <button class="${btnClass({ extra: 'focus-pill' })}" data-focus="career" type="button">${ru ? 'Карьера' : 'Career'}</button>
            <button class="${btnClass({ extra: 'focus-pill' })}" data-focus="rest" type="button">${ru ? 'Отдых' : 'Rest'}</button>
          </div>
          <div id="focus-effect-hint" class="${cx(TW.smallNote, TW.muted)}"></div>
        </div>

        <div class="sb-stack">
          <div class="sb-demo-box">
            <div class="sb-section-label">${ru ? 'Состояние и причины (renderVitals)' : 'Health & Stress Causes (renderVitals)'}</div>
            <div id="vitals-inspector"></div>
          </div>
          <div class="sb-demo-box">
            <div class="sb-section-label">${ru ? 'Мини-рынки (renderMiniMarkets)' : 'Mini Markets (renderMiniMarkets)'}</div>
            <div id="markets-mini"></div>
          </div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderRegimeBanner(regimeBundle, () => {});
      renderHUDAndDossier(bundle.overview, bundle.portfolio);
      renderTrajectorySVG();
      renderVitals(bundle.vital_status, () => {}, () => {});
      renderMiniMarkets(bundle.markets);
    });
  },
};

export const VitalsInspectorModal: StoryObj<HUDVitalsArgs> = {
  render: ({ vitalsTab }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    state.vitalsTab = vitalsTab;

    const tabs: readonly [string, string][] = [
      ['overview', ru ? 'Обзор' : 'Overview'],
      ['health', ru ? 'Здоровье и биовозраст' : 'Health & Bio-Age'],
      ['stress', ru ? 'Стресс' : 'Stress'],
      ['load', ru ? 'Нагрузка' : 'Load'],
      ['resilience', ru ? 'Устойчивость и забота' : 'Resilience & Care'],
    ];

    const html = `
      <div class="sb-demo-box sb-stack">
        <div class="${TW.subNav}" role="tablist" aria-label="${ru ? 'Разделы показателей' : 'Vitals Sections'}">
          ${tabs.map(([id, lbl]) => `<button class="sub-btn${id === vitalsTab ? ' active' : ''}" data-vitals-tab="${id}" role="tab" aria-selected="${id === vitalsTab ? 'true' : 'false'}" type="button">${lbl}</button>`).join('')}
        </div>
        <div id="vitals-modal-body"></div>
      </div>`;

    return mountDOMStory(html, (root) => {
      renderVitalsModal(bundle.vital_status, bundle.overview, () => {});
      root.querySelectorAll<HTMLElement>('[data-vitals-tab]').forEach((btn) => {
        btn.addEventListener('click', () => {
          state.vitalsTab = btn.dataset.vitalsTab || 'overview';
          renderVitalsModal(bundle.vital_status, bundle.overview, () => {});
        });
      });
    });
  },
};
