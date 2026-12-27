/* Interactive Desktop App 8-Step Spotlight UI & Gameplay Tutorial + Just-in-Time Coaching Tips */

import { TW, btnClass, pillClass } from './tw_classes.js';
import type {
  CoachingTip,
  OverviewDTO,
  PortfolioDTO,
  TutorialControllerOptions,
  TutorialStep,
} from './types/app.js';

export interface CoachingBundleLike {
  overview?: Partial<OverviewDTO> | null;
  portfolio?: Partial<PortfolioDTO> | null;
}

/** @testExport */
export const TUTORIAL_STEPS: TutorialStep[] = [
  {
    id: 'topbar_time',
    selector: 'header.topbar',
    title_en: 'Time, Speeds & Next Event',
    title_ru: 'Время, скорость и переход к событию',
    body_en: 'Advance 1m or 3m, simulate live to the Next Event, adjust 1x–16x Play speeds, or save your progress anytime from the top bar.',
    body_ru: 'Продвигайте время на +1м или +3м, симулируйте до следующего события, меняйте скорость 1x–16x и сохраняйте прогресс с верхней панели.',
  },
  {
    id: 'vitals_bw',
    selector: '#vitals-inspector',
    title_en: 'Health, Stress & Monthly Load',
    title_ru: 'Здоровье, стресс и месячная нагрузка',
    body_en: 'Every commitment consumes monthly Load out of 100 base capacity. Exceeding capacity raises Strain and Stress—click any vital chip to inspect exact causes.',
    body_ru: 'Каждое занятие тратит месячную нагрузку из 100 базовых единиц. Перегрузка усиливает стресс — нажмите на индикатор, чтобы увидеть точные причины.',
  },
  {
    id: 'five_tabs',
    selector: '#primary-tablist',
    title_en: '5-Tab Life Workstation',
    title_ru: '5 разделов рабочей станции',
    body_en: 'Navigate across Story, Life, Money, World, and People & Power to guide every dimension of your character’s life.',
    body_ru: 'Переключайтесь между разделами История, Жизнь, Деньги, Мир и Люди и власть, чтобы управлять всеми сторонами жизни.',
  },
  {
    id: 'story_chronicle',
    selector: '#panel-story',
    title_en: 'Chronicle Bookmarks, Notes & Forking',
    title_ru: 'Закладки хроники, заметки и развилки',
    body_en: 'Bookmark unforgettable chronicle beats, add personal memoir notes woven into your exported Life Book, and fork timelines from any major decision.',
    body_ru: 'Отмечайте ключевые события закладками, добавляйте заметки в Книгу жизни и создавайте развилки прямо из окна решений.',
  },
  {
    id: 'actions_hub',
    selector: '#btn-actions',
    title_en: 'Action Command Center',
    title_ru: 'Центр действий',
    body_en: 'Every major life choice shows transparent deterministic preview deltas and calibrated odds before you commit—zero blind clicks.',
    body_ru: 'Каждое важное решение показывает прозрачный предпросмотр последствий и шансов до подтверждения — никаких слепых кликов.',
  },
  {
    id: 'money_markets',
    selector: '#tab-money',
    title_en: 'Money, Cashflow & Multi-Country Pensions',
    title_ru: 'Деньги, бюджет, рынки и пенсии',
    body_en: 'Inspect progressive taxes, Income vs. Expenses vs. Net Worth charts, sovereign bonds, real estate, and cross-border pension totalization.',
    body_ru: 'Изучайте налоги, графики доходов и капитала, облигации, недвижимость и суммирование пенсионного стажа между странами.',
  },
  {
    id: 'people_visas',
    selector: '#tab-people',
    title_en: 'Family Tree, Visas & Legacy',
    title_ru: 'Семейное древо, визы и наследие',
    body_en: 'Track up to 4 living generations, write a Farewell Letter to your heir, compare lives in the Hall of Fame, and inspect legal safety across 186 countries.',
    body_ru: 'Отслеживайте до 4 поколений, оставьте письмо наследнику, сравнивайте жизни в Зале славы и проверяйте правовые условия в 186 странах.',
  },
  {
    id: 'timelines_dynasty',
    selector: '#btn-settings',
    title_en: 'Settings, Branches & Offline Replays',
    title_ru: 'Настройки, ветки времени и повторы',
    body_en: 'Customize themes, currency basis, audio, timeline branches, mod packs, and cryptographic replays anytime in Settings.',
    body_ru: 'Управляйте темами, ценовым базисом, звуком, ветками времени, модами и проверкой повторов в окне Настроек.',
  },
];

export function evaluateCoachingTip(
  bundle: CoachingBundleLike | null | undefined,
  dismissedIds: ReadonlySet<string> = new Set<string>(),
  lang = 'en',
): CoachingTip | null {
  if (!bundle || !bundle.overview) return null;
  const ov = bundle.overview;
  const pf = bundle.portfolio || {};
  const ru = lang === 'ru';
  const rules: { id: string; when: () => boolean; en: string; ru: string }[] = [
    {
      id: 'tip_bw_overload',
      when: () => Number(ov.bandwidth_used || 0) > Number(ov.bandwidth_total || 100),
      en: 'Tip: Monthly Load is overloaded. Lower commitments or pick Rest focus to prevent burnout.',
      ru: 'Совет: месячная нагрузка превышена. Снизьте обязательства или выберите фокус «Отдых», чтобы избежать выгорания.',
    },
    {
      id: 'tip_debt_warn',
      when: () => Number((pf.total_debt_reserve && pf.total_debt_reserve.minor_units) || 0) > 5000000,
      en: 'Tip: High debt detected. Inspect Debt Service and refinancing options under Money → Balance Sheet.',
      ru: 'Совет: высокий уровень долга. Проверьте обслуживание и рефинансирование в разделе Деньги → Баланс.',
    },
    {
      id: 'tip_job_search',
      when: () => Number(ov.age_years || 0) >= 18 && !ov.career_title,
      en: 'Tip: Ready for work or study? Open Actions to launch a job search or apply for university.',
      ru: 'Совет: готовы к работе или учёбе? Откройте Центр действий для поиска вакансий или поступления в вуз.',
    },
    {
      id: 'tip_investing',
      when: () => Number(ov.age_years || 0) >= 18 && Number((ov.cash_local && ov.cash_local.minor_units) || 0) > 500000,
      en: 'Tip: Surplus cash loses purchasing power to inflation—open Money → Markets to invest.',
      ru: 'Совет: свободные наличные обесцениваются инфляцией — откройте Деньги → Рынки для инвестиций.',
    },
  ];
  for (const r of rules) {
    if (!dismissedIds.has(r.id) && r.when()) {
      return { id: r.id, text: ru ? r.ru : r.en };
    }
  }
  return null;
}

export class TutorialController {
  steps: TutorialStep[];
  stepIdx: number;
  active: boolean;
  completed: boolean;
  hintsEnabled: boolean;
  dismissedTips: Set<string>;
  onComplete: (completed: boolean) => void;
  onStepChange: (step: TutorialStep | null, idx: number, total: number) => void;

  constructor(opts: TutorialControllerOptions = {}) {
    this.steps = opts.steps || TUTORIAL_STEPS;
    this.stepIdx = 0;
    this.active = false;
    this.completed = Boolean(opts.completed);
    this.hintsEnabled = opts.hintsEnabled !== false;
    this.dismissedTips = new Set<string>();
    this.onComplete = opts.onComplete || (() => {});
    this.onStepChange = opts.onStepChange || (() => {});
  }

  start(fromIndex = 0): TutorialStep | null {
    this.stepIdx = Math.max(0, Math.min(this.steps.length - 1, fromIndex));
    this.active = true;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  currentStep(): TutorialStep | null {
    return this.steps[this.stepIdx] || null;
  }

  next(): TutorialStep | null {
    if (!this.active) return null;
    if (this.stepIdx >= this.steps.length - 1) {
      return this.finish(true);
    }
    this.stepIdx++;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  prev(): TutorialStep | null {
    if (!this.active) return null;
    if (this.stepIdx > 0) this.stepIdx--;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  skip(): null {
    return this.finish(true);
  }

  finish(markCompleted = true): null {
    this.active = false;
    if (markCompleted) this.completed = true;
    this.onComplete(this.completed);
    return null;
  }

  dismissTip(tipId: string | null | undefined): void {
    if (tipId) this.dismissedTips.add(tipId);
  }
}

export function renderTutorialOverlay(ctrl: TutorialController | null | undefined, lang = 'en'): void {
  if (typeof document === 'undefined') return;
  let root = document.getElementById('tutorial-overlay');
  const highlightTokens = TW.tutorialHighlight.split(' ');
  document.querySelectorAll('.tutorial-highlight').forEach((el) => {
    for (const tok of highlightTokens) el.classList.remove(tok);
  });
  if (!ctrl || !ctrl.active) {
    if (root) root.remove();
    return;
  }
  const step = ctrl.currentStep();
  if (!step) {
    if (root) root.remove();
    return;
  }
  const target = step.selector ? document.querySelector(step.selector) : null;
  if (target) {
    for (const tok of highlightTokens) target.classList.add(tok);
  }

  if (!root) {
    root = document.createElement('div');
    root.id = 'tutorial-overlay';
    root.className = TW.tutorialOverlay;
    root.setAttribute('role', 'dialog');
    root.setAttribute('aria-modal', 'false');
    root.setAttribute('aria-labelledby', 'tutorial-step-title');
    document.body.appendChild(root);
  }
  const ru = lang === 'ru';
  const title = ru ? step.title_ru : step.title_en;
  const body = ru ? step.body_ru : step.body_en;
  const isLast = ctrl.stepIdx >= ctrl.steps.length - 1;
  root.innerHTML = `
    <div class="${TW.tutorialCard}">
      <div class="${TW.tutorialCardHead}">
        <span class="${pillClass({ tone: 'accent' })}">${ctrl.stepIdx + 1} / ${ctrl.steps.length}</span>
        <strong id="tutorial-step-title">${escapeHTML(title)}</strong>
        <button id="btn-tut-skip" class="${btnClass()}" type="button">${ru ? 'Пропустить' : 'Skip'}</button>
      </div>
      <p class="${TW.tutorialCardBody}">${escapeHTML(body)}</p>
      <div class="${TW.tutorialCardActions}">
        <button id="btn-tut-prev" class="${btnClass()}" type="button" ${ctrl.stepIdx === 0 ? 'disabled' : ''}>${ru ? 'Назад' : 'Back'}</button>
        <button id="btn-tut-next" class="${btnClass({ variant: 'primary' })}" type="button">${isLast ? (ru ? 'Готово' : 'Finish') : (ru ? 'Далее' : 'Next')}</button>
      </div>
    </div>`;
  const skipBtn = document.getElementById('btn-tut-skip');
  const prevBtn = document.getElementById('btn-tut-prev');
  const nextBtn = document.getElementById('btn-tut-next');
  if (skipBtn) skipBtn.addEventListener('click', () => { ctrl.skip(); renderTutorialOverlay(ctrl, lang); });
  if (prevBtn) prevBtn.addEventListener('click', () => { ctrl.prev(); renderTutorialOverlay(ctrl, lang); });
  if (nextBtn) nextBtn.addEventListener('click', () => { ctrl.next(); renderTutorialOverlay(ctrl, lang); });
}

function escapeHTML(s: unknown): string {
  return String(s ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}
