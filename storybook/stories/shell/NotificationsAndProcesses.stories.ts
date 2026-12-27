import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderKinship,
  renderOpportunities,
  renderActiveProcesses,
  renderNotificationsDrawer,
} from '../../../internal/webui/src/render_panels.js';
import type { NotificationEntry } from '../../../internal/webui/src/types/app.js';
import { hydrateMockState, mountDOMStory, storyLocale } from '../_fixtures/mock_data.js';
import { TW, btnClass, pillClass } from '../../../internal/webui/src/ui_kit.js';

interface NotificationsArgs {
  notifFilter: string;
}

const meta: Meta<NotificationsArgs> = {
  title: 'Shell & Patterns/Notifications, Processes & Close Kin',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderNotificationsDrawer` (unified Opportunities + Alerts drawer), `renderOpportunities`, `renderActiveProcesses` (footer popover), and `renderKinship` (right-sidebar Close Kin list).',
      },
    },
  },
  argTypes: {
    notifFilter: { control: 'select', options: ['all', 'opportunity', 'milestone', 'warning', 'info'] },
  },
  args: {
    notifFilter: 'all',
  },
};

export default meta;

export const NotificationsDrawerAndOpportunities: StoryObj<NotificationsArgs> = {
  render: ({ notifFilter }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    const notifications: NotificationEntry[] = [
      { id: 'n1', tick: 384, simDate: '2058-08', category: 'career', severity: 'milestone', message: ru ? 'Повышение: Командир воздушного судна.' : 'Promoted to Airline Captain.', text: ru ? 'Повышение: Командир воздушного судна.' : 'Promoted to Airline Captain.', date: '2058-08', read: false },
      { id: 'n2', tick: 383, simDate: '2058-07', category: 'finance', severity: 'warning', message: ru ? 'Ставка по ипотеке пересмотрена до 6.25%.' : 'Floating mortgage rate adjusted to 6.25%.', text: ru ? 'Ставка по ипотеке пересмотрена до 6.25%.' : 'Floating mortgage rate adjusted to 6.25%.', date: '2058-07', read: false },
      { id: 'n3', tick: 382, simDate: '2058-06', category: 'finance', severity: 'info', message: ru ? 'Дивиденды по ETF зачислены на счёт.' : 'Quarterly ETF dividend credited.', text: ru ? 'Дивиденды по ETF зачислены на счёт.' : 'Quarterly ETF dividend credited.', date: '2058-06', read: true },
    ];

    const html = `
      <div class="sb-grid-2">
        <div id="notif-drawer" class="sb-demo-box sb-stack">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${ru ? 'Уведомления и возможности' : 'Notifications & Opportunities'}</strong>
            <button id="btn-notif-clear" class="${btnClass({ variant: 'ghost' })}" type="button">${ru ? 'Очистить' : 'Clear'}</button>
          </div>
          <div id="notif-filter-row" class="${TW.subNav}">
            <button class="sub-btn" data-notif-filter="all" type="button">${ru ? 'Все' : 'All'}</button>
            <button class="sub-btn" data-notif-filter="opportunity" type="button">${ru ? 'Возможности' : 'Opportunities'}</button>
            <button class="sub-btn" data-notif-filter="milestone" type="button">${ru ? 'Вехи' : 'Milestones'}</button>
            <button class="sub-btn" data-notif-filter="warning" type="button">${ru ? 'Предупреждения' : 'Warnings'}</button>
          </div>
          <div id="notif-list" class="sb-stack" style="gap: 8px"></div>
        </div>

        <div class="sb-stack">
          <div class="sb-demo-box">
            <div class="sb-section-label">${ru ? 'Активные процессы (renderActiveProcesses)' : 'Active Processes (renderActiveProcesses)'}</div>
            <button id="btn-in-progress" class="${pillClass({ tone: 'accent' })}" type="button">${ru ? 'В процессе' : 'In Progress'} (<span id="in-progress-count">0</span>)</button>
            <div id="in-progress-popover" style="margin-top: 10px">
              <div id="in-progress-list" class="sb-stack" style="gap: 8px"></div>
            </div>
          </div>

          <div class="sb-demo-box">
            <div class="sb-section-label">${ru ? 'Близкие связи (renderKinship)' : 'Close Kin (renderKinship)'}</div>
            <div id="kinship-list"></div>
          </div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderNotificationsDrawer(notifications, notifFilter, {
        opps: bundle.opportunities,
        onOppAction: () => {},
        onReopenDecision: () => {},
      });
      renderOpportunities(bundle.opportunities, {}, () => {});
      renderActiveProcesses(bundle.active_processes, { onJump: () => {}, onCancel: () => {} });
      renderKinship(bundle.contacts, { noContacts: ru ? 'Нет связей' : 'No contacts' }, () => {});
    });
  },
};
