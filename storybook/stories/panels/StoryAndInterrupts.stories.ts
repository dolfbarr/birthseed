import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderStoryGroup,
  renderBook,
  renderChronicle,
  renderInterrupts,
  renderDeathModal,
} from '../../../internal/webui/src/render_center.js';
import { state } from '../../../internal/webui/src/state.js';
import type { LifeBookDTO } from '../../../internal/webui/src/types/app.js';
import { hydrateMockState, mountDOMStory, money, storyLocale } from '../_fixtures/mock_data.js';
import { TW, cx, btnClass, pillClass } from '../../../internal/webui/src/ui_kit.js';

interface StoryArgs {
  storySub: string;
}

const meta: Meta<StoryArgs> = {
  title: 'Domain Panels/Story, Chronicle, Interrupts & Death Modal',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderStoryGroup`, `renderBook`, `renderChronicle`, `renderInterrupts`, and `renderDeathModal` from `render_center.js`.',
      },
    },
  },
  argTypes: {
    storySub: { control: 'select', options: ['book', 'chronicle', 'news'] },
  },
  args: {
    storySub: 'book',
  },
};

export default meta;

export const LifeBookAndChronicle: StoryObj<StoryArgs> = {
  render: ({ storySub }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    state.storySub = storySub;
    state.chapterIdx = 0;
    state.book = {
      title: ru ? 'Книга жизни — Дэвид Ли' : 'Life Book — David Li',
      total_events: 24,
      chapters: [
        {
          number: 1,
          title: ru ? 'Крылья над Манчестером' : 'Wings Over Manchester',
          start_year: 2046,
          end_year: 2058,
          start_age: 20,
          end_age: 32,
          city: ru ? 'Манчестер' : 'Manchester',
          highlights: [
            { label: ru ? 'Капитал Δ' : 'Net Worth Δ', value: '+€142,850', kind: 'stat_delta' },
            { label: ru ? 'Вехи' : 'Milestones', value: '6', kind: 'milestone' },
          ],
          paragraphs: [
            { text: ru ? 'После окончания лётной академии Дэвид получил лицензию коммерческого пилота и приступил к регулярным европейским рейсам.' : 'Following flight academy graduation, David earned his commercial aviation license and entered European regional service.', tone: 'good' },
            { text: ru ? 'В 2055 году семья приобрела собственный дом в пригороде Манчестера.' : 'In 2055, the household closed on a family home outside Manchester.', tone: 'note' },
          ],
        },
      ],
    } as unknown as LifeBookDTO;

    const html = `
      <div class="sb-demo-box sb-stack">
        <div class="sb-row" style="justify-content: space-between">
          <div class="${TW.subNav}">
            <button class="sub-btn" data-story-sub="book" type="button">${ru ? 'Книга жизни' : 'Life Book'}</button>
            <button class="sub-btn" data-story-sub="chronicle" type="button">${ru ? 'Хроника' : 'Chronicle'}</button>
            <button class="sub-btn" data-story-sub="news" type="button">${ru ? 'Новости мира' : 'World News'}</button>
          </div>
          <span id="center-badge" class="${pillClass({ tone: 'subtle' })}"></span>
        </div>
        <div id="story-sub-book">
          <article id="book-article" class="${TW.bookArticle}"></article>
          <div id="book-footer-left" class="${cx(TW.smallNote, TW.muted)}"></div>
        </div>
        <div id="story-sub-chronicle" class="hidden">
          <div id="on-this-day-strip"></div>
          <div class="sb-row">
            <button id="btn-chron-milestones" class="${btnClass()}" type="button">${ru ? 'Вехи' : 'Milestones'}</button>
            <button class="sub-btn active" data-chron-cat="all" type="button">${ru ? 'Все' : 'All'}</button>
            <button class="sub-btn" data-chron-cat="career" type="button">${ru ? 'Карьера' : 'Career'}</button>
          </div>
          <div id="chronicle-list" class="sb-stack" style="gap: 6px; margin-top: 8px"></div>
          <div id="chron-scroll-sentinel"></div>
        </div>
        <div id="story-sub-news" class="hidden">
          <div id="world-news-list" class="sb-stack" style="gap: 6px"></div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderBook();
      renderChronicle(bundle.chronicle);
      renderStoryGroup(bundle.timelines, {
        items: [
          { date: '2058-08', domain: 'macro', sentiment: 'warning', importance: 'notable', text: ru ? 'ЕЦБ сохранил базовую ставку без изменений на уровне 3.25%.' : 'ECB held benchmark policy rate steady at 3.25%.', affects_actor: true },
        ],
      });
    });
  },
};

export const DecisionInterruptAndDeathEpilogue: StoryObj<StoryArgs> = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const html = `
      <div class="sb-stack">
        <div id="minimized-decision-banner" class="hidden">
          <span id="min-dec-title"></span>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-row" style="justify-content: space-between">
            <strong id="dlg-interrupt-title" class="${TW.cardTitle}"></strong>
            <span id="intr-date-badge" class="${pillClass({ extra: 'mono' })}"></span>
          </div>
          <div id="intr-autoresume-pill" class="${cx(TW.smallNote, TW.muted)}"></div>
          <div id="intr-autopilot-reason" class="${cx(TW.smallNote, TW.warn)}"></div>
          <div id="intr-body"></div>
          <div id="intr-choices" class="sb-stack" style="gap: 8px"></div>
          <div class="sb-row" style="justify-content: space-between">
            <span id="intr-hotkey-hint" class="${cx(TW.smallNote, TW.muted)}"></span>
            <div id="intr-secondary-actions" class="sb-row"></div>
          </div>
        </div>

        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">${ru ? 'Финал жизни и наследие (renderDeathModal)' : 'Death Epilogue & Succession (renderDeathModal)'}</div>
          <div id="death-summary-body"></div>
          <div id="death-modal-foot" class="${cx(TW.modalFoot, TW.modalFooterSplit)}"></div>
        </div>
      </div>`;

    return mountDOMStory(html, () => {
      renderInterrupts(
        [
          {
            id: 'intr-demo-1',
            kind: 'decision',
            tick: 384,
            title: { key: 'demo.intr.title', text: ru ? 'Предложение о повышении в Цюрихе' : 'Senior Captain Offer in Zurich' },
            body: { key: 'demo.intr.body', text: ru ? 'Авиакомпания предлагает контракт на 5 лет с релокацией семьи и +32% к доходу.' : 'A Swiss carrier offers a 5-year contract with family relocation and +32% base pay.' },
            autopilot_pause_reason: { key: 'demo.intr.pause', text: ru ? 'Автопилот поставил паузу: крупное карьерное решение.' : 'Autopilot paused: major relocation milestone guardrail.' },
            choices: [
              { id: 'accept', label: { key: 'demo.intr.accept', text: ru ? 'Принять оффер и переехать' : 'Accept Offer & Relocate' }, cost: money(4500, '€', 'EUR') },
              { id: 'decline', label: { key: 'demo.intr.decline', text: ru ? 'Остаться в Манчестере' : 'Stay in Manchester' } },
            ],
          },
        ],
        () => {},
        () => {},
      );

      renderDeathModal(
        {
          meta: {
            full_name: bundle.overview.full_name,
            age_years: 84,
            death_cause: ru ? 'Естественные причины' : 'Natural Causes',
            final_city: bundle.overview.city_name,
            final_country: bundle.overview.country_name,
            final_nw: money(1480000, '€', 'EUR'),
            peak_nw: money(1890000, '€', 'EUR'),
            dynasty_generation: 2,
          },
          items: [
            { entity_id: 401, name: ru ? 'Лео Ли' : 'Leo Li', relation: ru ? 'Сын' : 'Son', age_years: 56, eligible: true },
          ],
        },
        {
          meta: {
            summary_note: ru ? 'Спокойная и насыщенная жизнь с сильной семейной династией.' : 'A grounded, accomplished life leaving a resilient second generation.',
            custom_epitaph: ru ? 'Всегда держал курс ровно.' : 'Always kept a steady heading.',
            farewells: [ru ? 'София Уэбб: «Лучший штурман в моей жизни.»' : 'Sophia Webb: "The steadiest navigator I ever knew."'],
            quirky_trivia: [{ label: ru ? 'Стран посещено' : 'Countries Visited', value: '14' }],
            album: [{ title: ru ? 'Командир воздушного судна' : 'Airline Captain', age_years: 32, echoed: true }],
          },
          items: [
            { label: ru ? 'Продолжительность жизни' : 'Lifespan', actor_value: '84y', benchmark_text: 'UK 81.8y', delta_text: '+2.2y', source_note: 'UN WPP 2024' },
          ],
        },
        () => {},
        () => {},
        () => {},
      );
    });
  },
};
