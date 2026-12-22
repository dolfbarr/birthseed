/* Interactive Desktop App 8-Step Spotlight UI & Gameplay Tutorial + Just-in-Time Coaching Tips (v2.14.0 D4) */

export const TUTORIAL_STEPS = [
  {
    id: 'topbar_time',
    selector: 'header.topbar',
    title_en: 'Time, Speeds (1x–16x) & 2026 Prices',
    title_ru: 'Время, скорость (1x–16x) и цены 2026 года',
    body_en: 'Advance 1m/3m/12m, jump to the Next Decision (»), adjust 1x–16x Play speeds, mute procedural audio [M], or toggle Real 2026 Purchasing Power.',
    body_ru: 'Продвигайте время (+1м/+3м/+12м), переходите к следующему решению (»), выбирайте скорость 1x–16x, звук [M] и цены 2026 года.',
  },
  {
    id: 'vitals_bw',
    selector: '.topbar-vitals',
    title_en: 'Health, Stress & Bandwidth [W]',
    title_ru: 'Здоровье, стресс и запас сил [W]',
    body_en: 'Every commitment consumes monthly Bandwidth (100 base). Exceeding Bandwidth raises Strain and Stress—click any vital chip to inspect exact causes.',
    body_ru: 'Каждое занятие тратит месячный запас сил (базово 100). Перегрузка усиливает стресс — нажмите на индикатор, чтобы увидеть точные причины.',
  },
  {
    id: 'five_tabs',
    selector: '#primary-tablist',
    title_en: '5-Tab Life Workstation',
    title_ru: '5 разделов рабочей станции',
    body_en: 'Navigate across Story (Life Book & Chronicle), Life (Career, Education, Health), Money (Cashflow & Markets), World (186 Countries), and People & Power.',
    body_ru: 'Переключайтесь между разделами: История, Жизнь (карьера, учёба, здоровье), Деньги (бюджет и рынки), Мир (186 стран) и Люди и власть.',
  },
  {
    id: 'story_chronicle',
    selector: '#panel-story',
    title_en: 'Chronicle Bookmarks (★), Notes (✎) & Fork Here',
    title_ru: 'Закладки хроники (★), заметки (✎) и развилка',
    body_en: 'Star unforgettable chronicle beats, write 1-line memoir notes woven into your exported Life Book, and click "What If? Fork Here" on any major decision.',
    body_ru: 'Отмечайте ключевые моменты звёздочкой, добавляйте заметки в Книгу жизни и создавайте ветку «Что если?» прямо в окне выбора.',
  },
  {
    id: 'actions_hub',
    selector: '#btn-actions',
    title_en: 'Actions Command Center [/]',
    title_ru: 'Центр действий [/]',
    body_en: 'Every major life choice shows transparent deterministic Preview() deltas and calibrated odds before you commit—zero blind clicks.',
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
    body_en: 'Track up to 4 living generations, write a Farewell Letter to your heir, compare lives in the Hall of Fame, and check legal-safety badges in 186 countries.',
    body_ru: 'Отслеживайте до 4 поколений, оставьте письмо наследнику, сравнивайте жизни в Зале славы и проверяйте правовые бейджи 186 стран.',
  },
  {
    id: 'timelines_dynasty',
    selector: '#btn-timelines',
    title_en: 'Timelines, Replays & Settings [F2]',
    title_ru: 'Ветки времени, повторы и настройки [F2]',
    body_en: 'Fork parallel timelines anytime outside Ironman, replay this tour anytime from Settings or Tools, and enjoy 100% offline deterministic simulation.',
    body_ru: 'Создавайте параллельные ветки в любой момент (вне Железной воли), перезапускайте тур в Настройках и играйте полностью офлайн.',
  },
];

export function evaluateCoachingTip(bundle, dismissedIds = new Set(), lang = 'en') {
  if (!bundle || !bundle.overview) return null;
  const ov = bundle.overview;
  const pf = bundle.portfolio || {};
  const ru = lang === 'ru';
  const rules = [
    {
      id: 'tip_bw_overload',
      when: () => Number(ov.bandwidth_used || 0) > Number(ov.bandwidth_total || 100),
      en: 'Tip: Monthly Bandwidth is overloaded. Lower commitments or pick Recover focus to prevent Strain burnout.',
      ru: 'Совет: запас сил перегружен. Снизьте нагрузку или выберите фокус «Восстановление», чтобы избежать выгорания.',
    },
    {
      id: 'tip_debt_warn',
      when: () => Number((pf.total_debt_reserve && pf.total_debt_reserve.minor_units) || 0) > 5000000,
      en: 'Tip: High debt detected. Inspect Debt Service and refinancing options under Money -> Balance.',
      ru: 'Совет: высокий уровень долга. Проверьте обслуживание и рефинансирование в разделе Деньги -> Баланс.',
    },
    {
      id: 'tip_job_search',
      when: () => Number(ov.age_years || 0) >= 18 && !ov.career_title,
      en: 'Tip: Ready for work or study? Open Actions [/] to launch a job search or apply for university.',
      ru: 'Совет: готовы к работе или учёбе? Откройте Центр действий [/] для поиска вакансий или поступления в вуз.',
    },
    {
      id: 'tip_investing',
      when: () => Number(ov.age_years || 0) >= 18 && Number((ov.cash_local && ov.cash_local.minor_units) || 0) > 500000,
      en: 'Tip: Surplus cash loses purchasing power to inflation—open Money -> Markets to invest or set Auto-Invest.',
      ru: 'Совет: свободные наличные обесцениваются инфляцией — откройте Деньги -> Рынки для инвестиций.',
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
  constructor(opts = {}) {
    this.steps = opts.steps || TUTORIAL_STEPS;
    this.stepIdx = 0;
    this.active = false;
    this.completed = Boolean(opts.completed);
    this.hintsEnabled = opts.hintsEnabled !== false;
    this.dismissedTips = new Set();
    this.onComplete = opts.onComplete || (() => {});
    this.onStepChange = opts.onStepChange || (() => {});
  }

  start(fromIndex = 0) {
    this.stepIdx = Math.max(0, Math.min(this.steps.length - 1, fromIndex));
    this.active = true;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  currentStep() {
    return this.steps[this.stepIdx] || null;
  }

  next() {
    if (!this.active) return null;
    if (this.stepIdx >= this.steps.length - 1) {
      return this.finish(true);
    }
    this.stepIdx++;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  prev() {
    if (!this.active) return null;
    if (this.stepIdx > 0) this.stepIdx--;
    this.onStepChange(this.currentStep(), this.stepIdx, this.steps.length);
    return this.currentStep();
  }

  skip() {
    return this.finish(true);
  }

  finish(markCompleted = true) {
    this.active = false;
    if (markCompleted) this.completed = true;
    this.onComplete(this.completed);
    return null;
  }

  dismissTip(tipId) {
    if (tipId) this.dismissedTips.add(tipId);
  }
}

export function renderTutorialOverlay(ctrl, lang = 'en') {
  if (typeof document === 'undefined') return;
  let root = document.getElementById('tutorial-overlay');
  document.querySelectorAll('.tutorial-highlight').forEach((el) => el.classList.remove('tutorial-highlight'));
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
  if (target) target.classList.add('tutorial-highlight');

  if (!root) {
    root = document.createElement('div');
    root.id = 'tutorial-overlay';
    root.className = 'tutorial-overlay';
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
    <div class="tutorial-card">
      <div class="tutorial-card-head">
        <span class="pill pill-accent">${ctrl.stepIdx + 1} / ${ctrl.steps.length}</span>
        <strong id="tutorial-step-title">${escapeHTML(title)}</strong>
        <button id="btn-tut-skip" class="cmd-btn" type="button">${ru ? 'Пропустить [Esc]' : 'Skip [Esc]'}</button>
      </div>
      <p class="tutorial-card-body">${escapeHTML(body)}</p>
      <div class="tutorial-card-actions">
        <button id="btn-tut-prev" class="cmd-btn" type="button" ${ctrl.stepIdx === 0 ? 'disabled' : ''}>${ru ? 'Назад' : 'Back'}</button>
        <button id="btn-tut-next" class="cmd-btn cmd-primary" type="button">${isLast ? (ru ? 'Готово' : 'Finish') : (ru ? 'Далее' : 'Next')}</button>
      </div>
    </div>`;
  const skipBtn = document.getElementById('btn-tut-skip');
  const prevBtn = document.getElementById('btn-tut-prev');
  const nextBtn = document.getElementById('btn-tut-next');
  if (skipBtn) skipBtn.addEventListener('click', () => { ctrl.skip(); renderTutorialOverlay(ctrl, lang); });
  if (prevBtn) prevBtn.addEventListener('click', () => { ctrl.prev(); renderTutorialOverlay(ctrl, lang); });
  if (nextBtn) nextBtn.addEventListener('click', () => { ctrl.next(); renderTutorialOverlay(ctrl, lang); });
}

function escapeHTML(s) {
  return String(s ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}
