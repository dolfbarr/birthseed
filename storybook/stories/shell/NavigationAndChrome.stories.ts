import type { Meta, StoryObj } from '@storybook/html-vite';
import { svgIcon, button, badge, TW, cx, pillClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Shell & Patterns/Navigation, Bars & Feedback',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Canonical Birthseed Editorial-Analytics workstation chrome: 48px unified Topbar, flush Primary Tabs + single-row `.sub-nav` pills with `.unlock-dot`, 32px Bottombar, Planned Queue pill, Toasts, Forms (`data-filter-control="true"` vs modal forms), Tables, and Skeleton Loaders.',
      },
    },
  },
};

export default meta;

export const TopbarTabsAndSubNav: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        <div class="sb-section-label">Unified 48px Header Bar (DESIGN.md §4.1)</div>
        <header class="${TW.topbar}" style="position: static; border: 1px solid var(--border); border-radius: var(--radius-md)">
          <div class="tb-left">
            <span class="tb-identity"><strong>${ru ? 'Дэвид Ли' : 'David Li'}</strong> · 32 · ${ru ? 'Манчестер, Великобритания' : 'Manchester, UK'}</span>
            <span class="${pillClass({ extra: 'mono' })}">2058-08</span>
          </div>
          <div class="tb-center">
            ${button({ label: ru ? 'Старт' : 'Play', variant: 'primary', iconId: 'i-play' })}
            <span class="${pillClass({ extra: 'mono' })}">2x</span>
            <span class="${cx(TW.muted, TW.smallNote, 'mono')}">+1m · +3m</span>
            ${button({ label: ru ? 'До события' : 'Next Event', variant: 'ghost', iconId: 'i-skip-forward' })}
            ${badge({ label: ru ? 'Автопилот' : 'Autopilot', tone: 'subtle' })}
          </div>
          <div class="tb-right">
            ${button({ label: ru ? 'Действия' : 'Actions', variant: 'ghost', iconId: 'i-command' })}
            ${button({ label: ru ? 'Сохранить' : 'Save', variant: 'secondary', iconId: 'i-save' })}
            ${button({ variant: 'icon', iconId: 'i-settings', title: ru ? 'Настройки' : 'Settings' })}
          </div>
        </header>

        <div class="sb-section-label">Primary Navigation + Single-Row Sub-Nav with .unlock-dot</div>
        <div class="sb-demo-box sb-stack" style="gap: 10px">
          <nav class="tab-bar" role="tablist" aria-label="${ru ? 'Основные разделы' : 'Primary Navigation'}">
            <button class="tab-btn" role="tab" aria-selected="false" type="button">${ru ? 'История' : 'Story'}</button>
            <button class="tab-btn" role="tab" aria-selected="false" type="button">${ru ? 'Жизнь' : 'Life'}</button>
            <button class="tab-btn active" role="tab" aria-selected="true" type="button">${ru ? 'Деньги' : 'Money'}<span class="${TW.unlockDot}" aria-hidden="true"></span></button>
            <button class="tab-btn" role="tab" aria-selected="false" type="button">${ru ? 'Мир' : 'World'}</button>
            <button class="tab-btn" role="tab" aria-selected="false" type="button">${ru ? 'Люди и власть' : 'People & Power'}<span class="${TW.unlockDot}" aria-hidden="true"></span></button>
          </nav>
          <div class="${TW.subNav}">
            <button class="sub-btn active" type="button">${ru ? 'Поток и налоги' : 'Cashflow & Tax'}</button>
            <button class="sub-btn" type="button">${ru ? 'Баланс и кредиты' : 'Balance & Credit'}</button>
            <button class="sub-btn" type="button">${ru ? 'Рынки' : 'Markets'}</button>
            <button class="sub-btn" type="button">${ru ? 'Бизнес' : 'Businesses'}</button>
            <button class="sub-btn" type="button">${ru ? 'Имущество' : 'Inventory'}</button>
            <button class="sub-btn" type="button">${ru ? 'Семейный офис' : 'Family Office'}<span class="${TW.unlockDot}" aria-hidden="true"></span></button>
          </div>
        </div>
      </div>`;
  },
};

export const BottombarToastsAndSkeletons: StoryObj = {
  render: (_args, { globals }) => {
    const ru = globals.locale === 'ru';
    return `
      <div class="sb-stack">
        <div class="sb-section-label">32px Footer Bar + Planned Action Queue Pill</div>
        <footer class="${TW.bottombar}" style="position: static; border: 1px solid var(--border); border-radius: var(--radius-md)">
          <div class="bb-left">
            <span class="bb-hint"><kbd>Space</kbd> ${ru ? 'Старт/Пауза' : 'Play/Pause'}</span>
            <span class="bb-hint"><kbd>Ctrl+K</kbd> ${ru ? 'Действия' : 'Actions'}</span>
            <span class="bb-hint"><kbd>F5</kbd> ${ru ? 'Сохранить' : 'Save'}</span>
            <span class="bb-hint"><kbd>?</kbd> ${ru ? 'Клавиши' : 'Shortcuts'}</span>
          </div>
          <div class="bb-right">
            <button class="${pillClass({ tone: 'accent' })}" type="button">${svgIcon('i-clock', 'ico-xs')} ${ru ? 'Запланировано (2)' : 'Planned (2)'}</button>
            <button class="${pillClass()}" type="button">${svgIcon('i-bell', 'ico-xs')} 3</button>
            <span class="${cx(TW.muted, TW.smallNote, 'mono')}">Birthseed v3.2.1</span>
          </div>
        </footer>

        <div class="sb-grid-2">
          <div class="sb-demo-box sb-stack" style="gap: 8px">
            <div class="sb-section-label">Semantic Toasts (UP-67)</div>
            <div class="toast toast-info">${ru ? 'Запланировано: Поиск работы (1 мес.)' : 'Planned: Toggle Job Search (1m)'}</div>
            <div class="toast toast-pos">${ru ? 'Ипотека успешно оформлена.' : 'Mortgage closed successfully.'}</div>
            <div class="toast toast-warn">${ru ? 'Месячная нагрузка превышает 95/100.' : 'Monthly load exceeds 95/100.'}</div>
            <div class="toast toast-err">${ru ? 'Недостаточно средств на счёте.' : 'Insufficient funds in account.'}</div>
          </div>
          <div class="sb-demo-box sb-stack" style="gap: 10px">
            <div class="sb-section-label">Content-Shaped Skeleton Loaders & Tables</div>
            <div class="skel-line" style="height: 16px; width: 65%"></div>
            <div class="skel-line" style="height: 12px; width: 90%"></div>
            <div class="skel-line" style="height: 12px; width: 48%"></div>
            <table class="${TW.dataTable}">
              <thead><tr><th>${ru ? 'Инструмент' : 'Instrument'}</th><th class="${TW.num}">${ru ? 'Цена' : 'Price'}</th><th class="${TW.num}">1M %</th></tr></thead>
              <tbody>
                <tr><td><span class="${pillClass({ extra: 'mono' })}">ACAE</span> Aegis Interbank</td><td class="${cx(TW.num, 'mono')}">€478.40</td><td class="${cx(TW.num, 'mono', TW.pos)}">+2.48%</td></tr>
                <tr><td><span class="${pillClass({ extra: 'mono' })}">ARAT</span> Atlas Logistics</td><td class="${cx(TW.num, 'mono')}">€576.22</td><td class="${cx(TW.num, 'mono', TW.neg)}">-1.32%</td></tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>`;
  },
};
