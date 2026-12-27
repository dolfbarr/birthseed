import type { Meta, StoryObj } from '@storybook/html-vite';
import { TW, cx, chronRowClass, pillClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Foundations/Chronicle Matrix',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          '12-cell Chronicle visual grading matrix (`UP-56`): `Sentiment (positive | negative | warning | neutral)` × `Importance (milestone | notable | routine)`.',
      },
    },
  },
};

export default meta;

type Sentiment = 'positive' | 'negative' | 'warning' | 'neutral';
type Importance = 'milestone' | 'notable' | 'routine';

const SENTIMENTS: readonly Sentiment[] = ['positive', 'negative', 'warning', 'neutral'];
const IMPORTANCES: readonly Importance[] = ['milestone', 'notable', 'routine'];

const SAMPLE_COPY: Record<'en' | 'ru', Record<Sentiment, Record<Importance, string>>> = {
  en: {
    positive: {
      milestone: 'Graduated with Distinction in Systems Engineering (University of Manchester).',
      notable: 'Promoted to Senior Software Engineer with a +14% salary raise.',
      routine: 'Completed a calm month of balanced study and family dinners.',
    },
    negative: {
      milestone: 'Company restructured; laid off with 2 months statutory severance.',
      notable: 'Unexpected dental emergency cost €640 out of pocket.',
      routine: 'Overtime week pushed fatigue slightly above baseline.',
    },
    warning: {
      milestone: 'Central bank raised policy rate to 6.25%; floating mortgage repriced.',
      notable: 'Monthly load reached 96/100; chronic burnout risk rising.',
      routine: 'Local consumer prices crept up +0.4% this month.',
    },
    neutral: {
      milestone: 'Relocated residence from Lyon to Zurich under Skilled Work Visa.',
      notable: 'Renewed residential apartment lease for another 12 months.',
      routine: 'Autumn arrived across Northern Europe (11°C).',
    },
  },
  ru: {
    positive: {
      milestone: 'Диплом с отличием по системной инженерии (Университет Манчестера).',
      notable: 'Повышение до старшего инженера с ростом оклада на +14%.',
      routine: 'Спокойный месяц учёбы и семейных ужинов.',
    },
    negative: {
      milestone: 'Реструктуризация компании: сокращение с выходным пособием за 2 мес.',
      notable: 'Внеплановое лечение у стоматолога обошлось в €640.',
      routine: 'Переработки слегка усилили усталость.',
    },
    warning: {
      milestone: 'Центробанк поднял ключевую ставку до 6.25%; ставка по ипотеке выросла.',
      notable: 'Месячная нагрузка достигла 96/100; растёт риск выгорания.',
      routine: 'Потребительские цены выросли на +0.4% за месяц.',
    },
    neutral: {
      milestone: 'Переезд из Лиона в Цюрих по рабочей визе квалифицированного специалиста.',
      notable: 'Договор аренды квартиры продлён ещё на 12 месяцев.',
      routine: 'В Северной Европе наступила осень (11°C).',
    },
  },
};

export const TwelveCellMatrix: StoryObj = {
  render: (_args, { globals }) => {
    const lang: 'en' | 'ru' = globals.locale === 'ru' ? 'ru' : 'en';
    return `
      <div class="sb-stack">
        ${SENTIMENTS.map(
          (sent) => `
          <div>
            <div class="sb-section-label">Sentiment: ${sent}</div>
            <div class="sb-stack" style="gap: 6px">
              ${IMPORTANCES.map(
                (imp) => `
                <div class="${chronRowClass(sent, imp)}">
                  <span class="${cx(TW.chronDate, 'mono')}">2048-09</span>
                  <span class="${pillClass({ tone: 'subtle' })}">${imp}</span>
                  <span class="chron-text">${SAMPLE_COPY[lang][sent][imp]}</span>
                </div>`,
              ).join('')}
            </div>
          </div>`,
        ).join('')}
      </div>`;
  },
};
