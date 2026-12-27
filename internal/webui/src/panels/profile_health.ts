/* Health & Clinical Care View + Custom Goal & Routine Modals */

import { $, state } from '../state.js';
import { esc, formatMoney, renderSkeleton } from '../format.js';
import { t, icon } from '../i18n_ui.js';
import {
  infoPopover,
  gatedActionButton,
  lockedAction,
  emptyState,
  resolveText,
  submitModalCommand,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  GOAL_METRIC_SPECS,
  isMedicalSubscription,
  getAvailabilityMap,
  isExplicitlyAvailable,
  ensureDialogHost,
  normalizeRoutineScore,
  routineTierLabels,
} from './profile_shared.js';
import type { MoneyLike } from '../types/app.js';
import type { GoalMetricSpec, PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

// Display-First Custom Goal Builder Modal (#dlg-custom-goal · UP-50 / UP-72 / V32-UI-05 / V32-UI-06)
export function openCustomGoalModal(onApply: PanelApplyFn, lang: string = state.lang): void {
  const dlg = $('dlg-custom-goal') as HTMLDialogElement | null;
  const body = $('custom-goal-modal-body');
  const foot = $('custom-goal-modal-foot');
  const titleEl = $('dlg-custom-goal-title');
  if (!dlg || !body) return;
  const ru = lang === 'ru';
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const cashLocal = ov.cash_local as PanelRecord | undefined;
  const activeCcy = String((cashLocal && cashLocal.currency) || ov.currency || 'USD').toUpperCase();
  const unitForSpec = (s: GoalMetricSpec): string => (s.id === 'savings_usd' || s.id === 'net_worth_usd'
    ? (ru ? `${activeCcy} (в экв. USD)` : `${activeCcy} (USD equiv.)`)
    : (ru ? s.unitRu : s.unitEn));
  const firstSpec = GOAL_METRIC_SPECS[0];
  if (titleEl) titleEl.textContent = ru ? 'Новая личная цель' : 'Add Custom Goal';
  const footBtnsHTML = `
      <button class="${btnClass()}" data-close="dlg-custom-goal" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-modal-goal-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить цель' : 'Save Goal')}</button>`;
  body.innerHTML = `
    <div id="custom-goal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <label class="${TW.fieldLabel}" for="modal-goal-title"><span>${esc(ru ? 'Название цели' : 'Goal Name')}</span>
      <input id="modal-goal-title" class="${TW.textInput}" type="text" maxlength="80" placeholder="${esc(ru ? 'Напр. Финансовая подушка…' : 'e.g. Reach €150,000 Net Worth…')}">
    </label>
    <label class="${TW.fieldLabel}" for="modal-goal-metric"><span>${esc(ru ? 'Показатель' : 'Metric')}</span>
      <select id="modal-goal-metric" class="${TW.selectInput}">
        ${GOAL_METRIC_SPECS.map((s) => `<option value="${esc(s.id)}">${esc(ru ? s.ru : s.en)}</option>`).join('')}
      </select>
    </label>
    <label class="${TW.fieldLabel}" for="modal-goal-target"><span id="modal-goal-target-lbl">${esc(ru ? `Целевое значение · ${unitForSpec(firstSpec)}` : `Target Value · ${unitForSpec(firstSpec)}`)}</span>
      <input id="modal-goal-target" class="${TW.textInput}" type="number" min="${firstSpec.min}" max="${firstSpec.max}" value="${firstSpec.def}" placeholder="${esc(ru ? firstSpec.phRu : firstSpec.phEn)}">
    </label>
    ${foot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">${footBtnsHTML}</div>`}`;
  if (foot) foot.innerHTML = footBtnsHTML;
  const footScope: HTMLElement = foot || body;

  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const metricSel = body.querySelector<HTMLSelectElement>('#modal-goal-metric');
  const targetInp = body.querySelector<HTMLInputElement>('#modal-goal-target');
  const targetLbl = body.querySelector<HTMLElement>('#modal-goal-target-lbl');
  if (metricSel && targetInp && targetLbl) {
    metricSel.addEventListener('change', () => {
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metricSel.value) || firstSpec;
      targetLbl.textContent = ru ? `Целевое значение · ${unitForSpec(spec)}` : `Target Value · ${unitForSpec(spec)}`;
      targetInp.min = String(spec.min);
      targetInp.max = String(spec.max);
      targetInp.value = String(spec.def);
      targetInp.placeholder = ru ? spec.phRu : spec.phEn;
    });
  }
  const saveBtn = footScope.querySelector<HTMLButtonElement>('#btn-modal-goal-save');
  const errEl = body.querySelector<HTMLElement>('#custom-goal-error');
  if (saveBtn) {
    saveBtn.addEventListener('click', () => {
      const titleInput = body.querySelector<HTMLInputElement>('#modal-goal-title');
      const title = (titleInput ? titleInput.value : '').trim();
      const metric = (metricSel && metricSel.value) || 'savings_usd';
      const spec = GOAL_METRIC_SPECS.find((s) => s.id === metric) || firstSpec;
      const target = Number((targetInp && targetInp.value) || spec.def);
      const finalTitle = title || (ru ? `${spec.ru}: ${target}` : `${spec.en}: ${target}`);
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'add_custom_goal', { title: finalTitle, metric_kind: metric, target_value: Math.max(1, target) }, { errorEl: errEl, submitBtn: saveBtn });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

// Display-First Sleep & Diet Routine Modal (PT-06 / PT-51: canonical 0..100 integer scores 50/80/95!)
export function openRoutineHabitsModal(
  idMeta: PanelRecord | null | undefined,
  onApply: PanelApplyFn,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const host = ensureDialogHost(
    'dlg-routine-habits',
    ru ? 'Режим сна и питания' : 'Sleep & Diet Routine',
    'modal-narrow',
  );
  if (!host) return;
  const { dlg, body } = host;
  const routineHabits = (idMeta && idMeta.routine_habits) as PanelRecord | undefined;
  const curSleep = normalizeRoutineScore(idMeta && (idMeta.sleep_quality ?? (routineHabits && routineHabits.sleep_quality)), 80);
  const curDiet = normalizeRoutineScore(idMeta && (idMeta.diet_quality ?? (routineHabits && routineHabits.diet_quality)), 80);

  body.innerHTML = `
    <div id="routine-habits-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
      ? 'Сон и питание снижают риск хронических болезней, замедляют биовозраст и ускоряют обучение и рост хобби (месячную нагрузку не увеличивают).'
      : 'Sleep and diet lower chronic disease risk, slow bio-age wear, and boost learning & hobby speed (zero monthly load penalty).')}</div>
    <label class="${TW.fieldLabel}" for="health-sleep-sel"><span>${esc(ru ? 'Сон' : 'Sleep Routine')}</span>
      <select id="health-sleep-sel" class="${TW.selectInput}">
        <option value="50" ${curSleep === 50 ? 'selected' : ''}>${esc(ru ? 'Средний (50/100)' : 'Moderate (50/100)')}</option>
        <option value="80" ${curSleep === 80 ? 'selected' : ''}>${esc(ru ? 'Хороший (80/100)' : 'Healthy (80/100)')}</option>
        <option value="95" ${curSleep === 95 ? 'selected' : ''}>${esc(ru ? 'Идеальный (95/100)' : 'Optimal (95/100)')}</option>
      </select>
    </label>
    <label class="${TW.fieldLabel}" for="health-diet-sel"><span>${esc(ru ? 'Питание' : 'Diet Routine')}</span>
      <select id="health-diet-sel" class="${TW.selectInput}">
        <option value="50" ${curDiet === 50 ? 'selected' : ''}>${esc(ru ? 'Обычное (50/100)' : 'Standard (50/100)')}</option>
        <option value="80" ${curDiet === 80 ? 'selected' : ''}>${esc(ru ? 'Сбалансированное (80/100)' : 'Balanced (80/100)')}</option>
        <option value="95" ${curDiet === 95 ? 'selected' : ''}>${esc(ru ? 'Строгий ЗОЖ (95/100)' : 'Optimal Nutrition (95/100)')}</option>
      </select>
    </label>
    <div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
      <button class="${btnClass()}" data-close="dlg-routine-habits" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-save-routine-habits" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Сохранить режим' : 'Save Routine')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const saveBtn = body.querySelector<HTMLButtonElement>('#btn-save-routine-habits');
  const errEl = body.querySelector<HTMLElement>('#routine-habits-error');
  if (saveBtn) {
    saveBtn.addEventListener('click', () => {
      const sleepSel = body.querySelector<HTMLSelectElement>('#health-sleep-sel');
      const dietSel = body.querySelector<HTMLSelectElement>('#health-diet-sel');
      const sleep_quality = normalizeRoutineScore(sleepSel && sleepSel.value, 80);
      const diet_quality = normalizeRoutineScore(dietSel && dietSel.value, 80);
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'update_routine_habits', { sleep_quality, diet_quality }, { errorEl: errEl, submitBtn: saveBtn });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

// A. Dedicated Health & Clinical Care Panel (UP-66 / UP-57 / PT-06 / PT-07 / PT-40 / PT-51 / SYS-02 / SYS-03)
export function renderHealthView(
  wrap: HTMLElement | null,
  idData: PanelViewData | null | undefined,
  subsData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  const langStr = String(extra.lang || state.lang || 'en');
  const ru = langStr === 'ru';
  if (!idData && !subsData) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const idMeta = ((idData && idData.meta) || {}) as PanelRecord;
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const vs = ((state.bundle && state.bundle.vital_status) || {}) as unknown as PanelRecord;
  const availMap = getAvailabilityMap(extra);
  const age = Number(idMeta.age_years ?? extra.ageYears ?? ov.age_years ?? 0);
  const hp = Math.round(Number(ov.health ?? idMeta.health ?? 85));
  const bioAge = Number(vs.bio_age ?? idMeta.biological_age ?? age ?? 0);
  const bioDelta = Number(vs.bio_age_delta ?? vs.bio_age_offset ?? 0);
  const bioCls = bioDelta <= 0 ? TW.pos : bioDelta >= 4 ? TW.neg : TW.warn;
  const habits = (Array.isArray(idMeta.habits) ? idMeta.habits : []) as PanelRecord[];
  const subs = (subsData && Array.isArray(subsData.items) ? subsData.items : []) as PanelRecord[];
  // PT-07 / SYS-03: Strict medical-only subscription filtering (zero housing/transit/tax-lawyer/gym leaks!)
  const activeMedicalPlans = subs.filter((s) => s.group === 'active' && isMedicalSubscription(s));
  const catMedicalPlans = subs.filter((s) => s.group === 'catalog' && isMedicalSubscription(s) && !s.owned);
  const hcRegime = resolveText((subsData && subsData.meta && subsData.meta.healthcare_regime) || '', ru ? 'Стандарт' : 'Standard');

  const hpStatusLabel = hp >= 80
    ? (ru ? 'Отличное' : 'Optimal')
    : hp >= 55
      ? (ru ? 'Стабильное' : 'Stable')
      : (ru ? 'Требует внимания' : 'Needs Care');

  const routineHabits = idMeta.routine_habits as PanelRecord | undefined;
  const { sleepLabel, dietLabel } = routineTierLabels(
    idMeta.sleep_quality ?? (routineHabits && routineHabits.sleep_quality),
    idMeta.diet_quality ?? (routineHabits && routineHabits.diet_quality),
    ru,
  );

  // Live condition & state inference for deep zero-error gating (PT-06 / PT-40)
  const conditions = [
    ...(Array.isArray(idMeta.conditions) ? idMeta.conditions : []),
    ...(Array.isArray(vs.conditions) ? vs.conditions : []),
  ];
  const condStr = conditions.map((c) => {
    const rec = c && typeof c === 'object' ? (c as PanelRecord) : null;
    return resolveText(rec ? (rec.id || rec.kind || rec.name || rec) : c, '').toLowerCase();
  }).join(' ');
  const hasDisability = Boolean(
    (Array.isArray(idMeta.disabilities) && idMeta.disabilities.length > 0)
    || idMeta.has_disability
    || idMeta.disability_id
    || /autis|adhd|dyslex|deaf|blind|mobility|disab|neurodiv/.test(condStr)
    || isExplicitlyAvailable('request_accommodation', availMap),
  );
  const hasPsychCondition = Boolean(
    vs.chronic_burnout
    || idMeta.has_psych_condition
    || idMeta.psych_med_active
    || /depress|burnout|ptsd|anxiety|bipolar|panic/.test(condStr)
    || isExplicitlyAvailable('toggle_psych_med', availMap),
  );
  const canToggleHRT = Boolean(
    idMeta.can_toggle_hrt
    || idMeta.hrt_active
    || isExplicitlyAvailable('toggle_hrt', availMap),
  );
  const onSabbatical = Boolean(
    ov.on_sabbatical
    || idMeta.on_sabbatical
    || vs.on_sabbatical
    || isExplicitlyAvailable('end_sabbatical_early', availMap),
  );
  const hasToxicPeer = Boolean(
    idMeta.has_toxic_peer
    || ov.has_toxic_peer
    || isExplicitlyAvailable('distance_peer', availMap),
  );

  const psychMedActive = Boolean(idMeta.psych_med_active || ov.psych_med_active || vs.psych_med_active);
  const bioSex = String(idMeta.bio_sex_id || ov.biological_sex || '').toLowerCase();
  const heavySmoker = habits.some((h) => /smok/i.test(String((h && (h.kind || h.id)) || '')) && /depend|heavy|завис/i.test(String((h && (h.stage || h.stage_text)) || '')));
  const eligibleCancerPrograms: string[] = Array.isArray(idMeta.eligible_cancer_screenings)
    ? (idMeta.eligible_cancer_screenings as string[])
    : (() => {
        const list: string[] = [];
        if (bioSex === 'female') {
          if (age >= 21 && age <= 65) list.push('cervical_pap');
          if (age >= 40 && age <= 74) list.push('mammography');
        }
        if (bioSex === 'male' && age >= 50 && age <= 72) list.push('psa');
        if (age >= 45 && age <= 75) list.push('colonoscopy');
        if (heavySmoker && age >= 50 && age <= 80) list.push('ldct');
        return list;
      })();
  const CANCER_SCREEN_LABELS: Record<string, string> = {
    cervical_pap: ru ? 'Онкоскрининг (ПАП-тест)' : 'Cervical Screening (Pap)',
    mammography: ru ? 'Маммография' : 'Mammography Screening',
    colonoscopy: ru ? 'Колоноскопия' : 'Colonoscopy Screening',
    psa: ru ? 'ПСА-скрининг' : 'PSA Prostate Screening',
    ldct: ru ? 'КТ-скрининг лёгких' : 'Lung LDCT Screening',
  };
  const cancerScreeningBtns = eligibleCancerPrograms.map((prog) => gatedActionButton({
    cmd: 'cancer_screening',
    label: CANCER_SCREEN_LABELS[prog] || (ru ? 'Онкоскрининг' : 'Cancer Screening'),
    availabilityMap: availMap,
    attrs: `data-cancer-screen="${esc(prog)}"`,
  }));

  // Wire EVERY clinical & mental-health action through ui_kit.gatedActionButton (PT-40)
  const clinicalButtons = [
    age >= 18 ? gatedActionButton({
      cmd: 'preventive_screening',
      label: ru ? 'Годовой чекап' : 'Annual Physical',
      availabilityMap: availMap,
      primary: true,
      attrs: 'data-health-cmd="preventive_screening"',
    }) : '',
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Диагностика симптомов' : 'Clinic Workup',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="symptom_workup"',
    }),
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Стоматолог' : 'Dental Checkup',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="dental_checkup"',
    }),
    gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Очки / зрение' : 'Vision / Glasses',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="glasses"',
    }),
    age >= 18 ? gatedActionButton({
      cmd: 'visit_clinic_workup',
      label: ru ? 'Лазерная коррекция' : 'LASIK Vision',
      availabilityMap: availMap,
      attrs: 'data-clinic-workup="lasik"',
    }) : '',
    ...cancerScreeningBtns,
    age >= 25 ? gatedActionButton({
      cmd: 'biotech_therapy',
      label: ru ? 'Биотех-терапия долголетия' : 'Biotech Longevity Therapy',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="biotech_therapy"',
    }) : '',
    gatedActionButton({
      cmd: 'request_accommodation',
      label: ru ? 'Адаптация на работе / учёбе' : 'Request Accommodation',
      availabilityMap: availMap,
      status: hasDisability ? '' : 'blocked',
      attrs: 'data-health-cmd="request_accommodation"',
    }),
    gatedActionButton({
      cmd: 'toggle_psych_med',
      label: psychMedActive
        ? (ru ? 'Отменить психотропные препараты' : 'Pause Psych Meds')
        : (ru ? 'Начать психотерапевтические препараты' : 'Start Psych Meds'),
      availabilityMap: availMap,
      status: hasPsychCondition ? '' : 'blocked',
      attrs: `data-health-cmd="toggle_psych_med" data-psych-med-active="${psychMedActive ? '1' : '0'}"`,
    }),
    gatedActionButton({
      cmd: 'toggle_hrt',
      label: ru ? 'Гормональная терапия (HRT)' : 'Toggle HRT',
      availabilityMap: availMap,
      status: age >= 16 && canToggleHRT ? '' : 'blocked',
      attrs: 'data-health-cmd="toggle_hrt"',
    }),
    age >= 18 ? gatedActionButton({
      cmd: 'set_organ_donor_status',
      label: ru ? 'Донор органов: согласие' : 'Organ Donor: Opt In',
      availabilityMap: availMap,
      attrs: 'data-organ-donor="opt_in"',
    }) : '',
    age >= 65 ? gatedActionButton({
      cmd: 'elect_palliative_care',
      label: ru ? 'Паллиативная помощь' : 'Palliative Directive',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="elect_palliative_care"',
    }) : '',
  ].filter(Boolean);

  const mentalButtons = [
    age >= 16 ? gatedActionButton({
      cmd: 'attend_therapy',
      label: ru ? 'Сеанс психотерапии' : 'Therapy Session',
      availabilityMap: availMap,
      primary: true,
      attrs: 'data-health-cmd="attend_therapy"',
    }) : '',
    age >= 18 ? gatedActionButton({
      cmd: 'take_vacation',
      label: ru ? 'Восстановительный отпуск' : 'Restorative Vacation',
      availabilityMap: availMap,
      attrs: 'data-health-cmd="take_vacation"',
    }) : '',
    gatedActionButton({
      cmd: 'end_sabbatical_early',
      label: ru ? 'Выйти из саббатикала' : 'End Sabbatical Early',
      availabilityMap: availMap,
      status: age >= 18 && onSabbatical ? '' : 'blocked',
      attrs: 'data-health-cmd="end_sabbatical_early"',
    }),
    gatedActionButton({
      cmd: 'distance_peer',
      label: ru ? 'Дистанцироваться от токсичного окружения' : 'Distance Toxic Peer',
      availabilityMap: availMap,
      status: age >= 12 && hasToxicPeer ? '' : 'blocked',
      attrs: 'data-health-cmd="distance_peer"',
    }),
  ].filter(Boolean);

  const insuranceBodyHTML = age < 18
    ? `<p class="${cx(TW.muted, TW.smallNote)}" id="health-insurance-minor-note">${esc(ru
        ? 'Покрывается семейной / государственной медициной до 18 лет.'
        : 'Covered under family or public healthcare until age 18.')}</p>`
    : `
      ${activeMedicalPlans.map((p) => `
        <div class="${TW.kvRow}">
          <span class="${TW.bold}">${esc(resolveText(p.name, ''))}</span>
          <span class="${TW.footerBtnGroup}">
            <span class="${pillClass({ extra: TW.num })}">${esc(resolveText(p.upkeep, ''))}</span>
            <button class="${btnClass({ card: true })}" data-cancel-sub="${esc(p.entity_id)}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>
          </span>
        </div>`).join('') || emptyState({ iconId: 'i-stethoscope', title: ru ? 'Дополнительных частных планов нет' : 'No Active Private Health Plans', description: ru ? 'Оформите дополнительную медицинскую страховку ниже при необходимости.' : 'Enroll in supplemental medical coverage below if needed.' })}
      ${catMedicalPlans.slice(0, 5).map((p) => `
        <div class="${cx(TW.kvRow, TW.healthPlanRow)}">
          <span class="${TW.healthPlanName}">${esc(resolveText(p.name, ''))}</span>
          <span class="${TW.footerBtnGroup}">
            <span class="${pillClass({ extra: TW.num })}">${esc(formatMoney(p.upkeep as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'mo')}</span>
            ${p.blocked
              ? lockedAction({ label: ru ? 'Недоступно' : 'Unavailable', reason: resolveText(p.reason, '') })
              : `<button class="${btnClass({ variant: 'primary', card: true })}" data-buy-sub="${esc(p.def_id)}" type="button">${esc(ru ? 'Оформить' : 'Enroll')}</button>`}
          </span>
        </div>`).join('')}`;

  const mentalAndHabitsHTML = (mentalButtons.length || habits.length) ? `
    <div class="${mentalButtons.length && habits.length ? TW.cardGrid2 : 'form-stack'}">
      ${mentalButtons.length ? `
        <div class="card" id="mental-health-card">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Ментальное здоровье и восстановление' : 'Mental Health & Restorative Leave')}</div>
          <div class="${TW.actionRow}">${mentalButtons.join('')}</div>
        </div>` : ''}

      ${habits.length ? `
        <div class="card" id="habits-rehab-card">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Привычки и программы реабилитации' : 'Habits & Rehab Recovery')}</div>
          ${habits.map((h) => {
            const hKind = esc(resolveText(h.kind || h.id, ''));
            const quitBtn = gatedActionButton({
              cmd: 'quit_habit',
              label: ru ? 'Бросить' : 'Quit',
              availabilityMap: availMap,
              attrs: `data-quit-habit="${hKind}"`,
            });
            const outBtn = gatedActionButton({
              cmd: 'rehab_program',
              label: ru ? 'Амбулаторно' : 'Outpatient',
              availabilityMap: availMap,
              attrs: `data-rehab-kind="${hKind}" data-rehab-mode="outpatient"`,
            });
            const inBtn = gatedActionButton({
              cmd: 'rehab_program',
              label: ru ? 'Стационар' : 'Inpatient Rehab',
              availabilityMap: availMap,
              primary: true,
              attrs: `data-rehab-kind="${hKind}" data-rehab-mode="inpatient"`,
            });
            return `
            <div class="${TW.kvRow}">
              <span>${esc(resolveText(h.label, ''))}<span class="${TW.metaInline}">${esc(resolveText(h.stage_text, ''))}</span></span>
              <div class="${TW.actionRow}">${quitBtn}${outBtn}${inBtn}</div>
            </div>`;
          }).join('')}
        </div>` : ''}
    </div>` : '';

  const hpPillTone = hp >= 75 ? 'pos' : hp >= 50 ? 'warn' : 'crit';
  wrap.innerHTML = `
    <div class="${TW.cardGrid2}" id="health-clinical-panel">
      <div class="card">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('stethoscope', TW.icoXs)} ${esc(ru ? 'Клинический статус и биовозраст' : 'Clinical Status & Bio-Age Delta')}</strong>
          <span class="${pillClass({ tone: hpPillTone })}">${esc(hpStatusLabel)} · ${hp}/100</span>
        </div>
        <div class="${TW.subCard}">
          <div class="${TW.kvRow}">
            <div>
              <div class="${TW.bold}">${esc(ru ? `Биовозраст ${bioAge.toFixed(1)} лет` : `Effective Bio-Age ${bioAge.toFixed(1)}y`)} · <span class="${bioCls}">${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)}${ru ? ' лет' : 'y'}</span></div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Отражает накопленный эффект сна, фитнеса, стресса и профилактики.' : 'Driven by fitness, sleep recovery, preventive care, and chronic stress load.')}</div>
            </div>
            ${infoPopover({
              label: ru ? 'Биологический возраст' : 'Effective Bio-Age',
              what: ru ? 'Разница между фактическим возрастом и состоянием организма.' : 'Gap between chronological age and physiological wear.',
              formula: ru ? 'Фактический возраст + хронический стресс + вредные привычки − фитнес и терапия.' : 'Chronological age − fitness & biotech longevity + stress & habit wear.',
              improve: ru ? 'Улучшайте сон и питание, проходите скрининги и держите стресс ниже 55.' : 'Improve sleep/diet habits, schedule screenings, and avoid chronic burnout.',
            })}
          </div>
        </div>
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.health'))}</div><div class="${cx(TW.kpiVal, TW.pos)}">${hp}/100</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Стресс' : 'Stress')}</div><div class="${TW.kpiVal}">${Math.round(Number(ov.stress ?? idMeta.stress ?? 20))}/100</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Режим медицины' : 'Health System')}</div><div class="${TW.kpiValText}">${esc(hcRegime)}</div></div>
        </div>
      </div>

      <div class="card" id="health-insurance-card">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('shield', TW.icoXs)} ${esc(ru ? 'Медицинская страховка и планы' : 'Health Insurance & Plans')}</strong>
          ${age >= 18 ? `<span class="${pillClass()}">${activeMedicalPlans.length} ${esc(ru ? 'акт.' : 'active')}</span>` : ''}
        </div>
        ${insuranceBodyHTML}
      </div>
    </div>

    <div class="card" id="clinical-checkups-card">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${TW.cardTitle}">${esc(ru ? 'Клинические обследования, скрининги и режим' : 'Clinical Checkups, Screenings & Routine')}</strong>
        <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Профилактика, диагностика и уход' : 'Preventive & clinical interventions')}</span>
      </div>
      ${clinicalButtons.length ? `<div class="${TW.actionRow}">${clinicalButtons.join('')}</div>` : ''}
      <div class="${cx(TW.kvRow, TW.dividerTop)}" id="health-routine-summary">
        <div class="${TW.chipRow}">
          <span class="${pillClass()}">${esc(ru ? `Сон: ${sleepLabel}` : `Sleep: ${sleepLabel}`)}</span>
          <span class="${pillClass()}">${esc(ru ? `Питание: ${dietLabel}` : `Diet: ${dietLabel}`)}</span>
        </div>
        <button id="btn-open-routine-habits" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Изменить режим' : 'Edit Routine')}</button>
      </div>
    </div>

    ${mentalAndHabitsHTML}`;

  wrap.querySelectorAll<HTMLElement>('[data-health-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.healthCmd || '';
      if (cmd === 'request_accommodation') void onApply('request_accommodation', { mode: 'workplace_iep' });
      else if (cmd === 'elect_palliative_care') void onApply('elect_palliative_care', { elect_hospice: true, advance_directive_dnr: false });
      else if (cmd === 'toggle_psych_med') void onApply('toggle_psych_med', { enable: btn.dataset.psychMedActive !== '1' });
      else if (cmd === 'toggle_hrt') void onApply('toggle_hrt', {});
      else if (cmd === 'biotech_therapy') void onApply('biotech_therapy', {});
      else if (cmd === 'distance_peer') void onApply('distance_peer', {});
      else if (cmd === 'end_sabbatical_early') void onApply('end_sabbatical_early', {});
      else if (cmd) void onApply(cmd, {});
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-clinic-workup]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('visit_clinic_workup', { mode: btn.dataset.clinicWorkup });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-cancer-screen]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('cancer_screening', { program: btn.dataset.cancerScreen });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-organ-donor]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('set_organ_donor_status', { status: btn.dataset.organDonor });
    });
  });
  const openRoutineBtn = wrap.querySelector('#btn-open-routine-habits');
  if (openRoutineBtn) {
    openRoutineBtn.addEventListener('click', () => openRoutineHabitsModal(idMeta, onApply, langStr));
  }
  wrap.querySelectorAll<HTMLElement>('[data-quit-habit]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('quit_habit', { kind: btn.dataset.quitHabit, mode: 'med_assisted' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-rehab-kind]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('rehab_program', { kind: btn.dataset.rehabKind, mode: btn.dataset.rehabMode || 'outpatient' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-cancel-sub]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('cancel_subscription', { item_id: Number(btn.dataset.cancelSub) });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-buy-sub]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('buy_item', { item_def_id: btn.dataset.buySub });
    });
  });
}
