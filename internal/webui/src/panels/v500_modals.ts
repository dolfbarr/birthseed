/* v5.0.0 Realism, Structural Bias Recourse & National Regime Modals + Helpers */

import { esc, formatMoney } from '../format.js';
import { humanizeEnum } from '../i18n_ui.js';
import { gatedActionButton, submitModalCommand } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import { openLabeledFieldsModal } from './center_shared.js';
import type { AvailabilityMap, MoneyLike } from '../types/app.js';
import type { PanelApplyFn, PanelRecord } from '../types/panels.js';

export const RETAIL_FX_CURRENCIES = ['USD', 'EUR', 'CHF', 'GBP', 'JPY', 'SGD', 'CNY'] as const;

export function hasNationalRegimeFlag(ov: PanelRecord, ...targets: string[]): boolean {
  const flags = Array.isArray(ov.national_regime_flags) ? (ov.national_regime_flags as unknown[]) : [];
  const norm = flags.map((f) => String(f || '').toLowerCase());
  return targets.some((t) => norm.includes(t.toLowerCase()));
}

export function isHukouPointsEligibleContext(ov: PanelRecord): boolean {
  const iso = String(ov.country_iso3 || '').toUpperCase();
  const stratum = String(ov.social_stratum || '').toLowerCase();
  return hasNationalRegimeFlag(ov, 'hukou_points', 'chn_presale_escrow')
    || stratum === 'hukou_rural'
    || iso === 'CHN';
}

export function frozenDepositMinor(ov: PanelRecord): number {
  const fd = ov.frozen_deposit_local as PanelRecord | null | undefined;
  if (!fd) return 0;
  return Math.max(0, Number(fd.minor_units ?? fd.minor ?? 0));
}

export function renderInstitutionBadgesHTML(ov: PanelRecord, ru: boolean): string {
  const badges: string[] = [];
  const wbl = Number(ov.wbl_score || 0);
  const sigi = Number(ov.sigi_score || 0);
  if (wbl > 0) {
    const tone = wbl >= 80 ? 'pos' : wbl < 55 ? 'warn' : 'subtle';
    badges.push(`<span class="${pillClass({ tone })}" data-v500-badge="wbl">${esc(ru ? 'Правовой индекс' : 'WBL')}: ${wbl.toFixed(0)}/100</span>`);
  }
  if (sigi > 0) {
    const tone = sigi <= 20 ? 'pos' : sigi >= 40 ? 'warn' : 'subtle';
    badges.push(`<span class="${pillClass({ tone })}" data-v500-badge="sigi">${esc(ru ? 'Гендерные нормы' : 'SIGI')}: ${sigi.toFixed(0)}</span>`);
  }
  if (ov.guardianship_active) {
    badges.push(`<span class="${pillClass({ tone: 'crit' })}" data-v500-badge="guardianship">${esc(ru ? 'Режим опеки активен' : 'Guardianship Active')}</span>`);
  }
  return badges.length ? `<div class="${TW.chipRow}" id="v500-institution-badges">${badges.join('')}</div>` : '';
}

export function openDiscriminationClaimModal(ru: boolean, onApply: PanelApplyFn): void {
  const axes: readonly [string, string][] = [
    ['sexism', ru ? 'Гендерная дискриминация' : 'Gender / Sexism'],
    ['ageism', ru ? 'Возрастная дискриминация' : 'Ageism'],
    ['racism_caste_foreigner', ru ? 'Этническая / кастовая / статус иностранца' : 'Race / Caste / Foreigner Bias'],
    ['classism', ru ? 'Социальное происхождение (классизм)' : 'Class / Socioeconomic Bias'],
    ['ableism', ru ? 'Дискриминация по инвалидности' : 'Disability / Ableism'],
    ['religion', ru ? 'Религиозная дискриминация' : 'Religious Bias'],
  ];
  const domains: readonly [string, string][] = [
    ['employment', ru ? 'Трудоустройство и карьера' : 'Employment & Workplace'],
    ['housing', ru ? 'Жильё и аренда' : 'Housing'],
    ['credit', ru ? 'Кредитование и ипотека' : 'Credit & Lending'],
    ['education', ru ? 'Образование' : 'Education'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-disc-claim',
    title: ru ? 'Иск в комиссию по равенству / суд' : 'File Equality Tribunal / Discrimination Claim',
    bodyHtml: `
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
        ? 'Документальная правовая процедура оспаривания институциональной дискриминации. Шансы зависят от верховенства права, правовых гарантий и поддержки профсоюза или адвоката.'
        : 'Formal legal recourse challenging documented institutional barriers. Outcome scales with rule of law, workplace legal protections, union backing, and legal counsel.')}</div>
      <label class="${TW.fieldLabel}" for="v500-disc-axis"><span>${esc(ru ? 'Основание иска' : 'Discrimination Ground')}</span>
        <select id="v500-disc-axis" class="${TW.selectInput}">
          ${axes.map(([val, lbl]) => `<option value="${val}">${esc(lbl)}</option>`).join('')}
        </select>
      </label>
      <label class="${TW.fieldLabel}" for="v500-disc-domain"><span>${esc(ru ? 'Сфера нарушения' : 'Claim Domain')}</span>
        <select id="v500-disc-domain" class="${TW.selectInput}">
          ${domains.map(([val, lbl]) => `<option value="${val}">${esc(lbl)}</option>`).join('')}
        </select>
      </label>
      <label class="${TW.schemaFieldInline}" for="v500-disc-counsel">
        <input id="v500-disc-counsel" type="checkbox">
        <span>${esc(ru ? 'Привлечь частного адвоката (+шанс выигрыша)' : 'Retain Legal Counsel (+win odds)')}</span>
      </label>`,
    confirmLabel: ru ? 'Подать иск' : 'File Claim',
    cmd: 'file_discrimination_claim',
    buildPayload: (body) => ({
      axis: body.querySelector<HTMLSelectElement>('#v500-disc-axis')?.value || 'sexism',
      target_domain: body.querySelector<HTMLSelectElement>('#v500-disc-domain')?.value || 'employment',
      retain_counsel: Boolean(body.querySelector<HTMLInputElement>('#v500-disc-counsel')?.checked),
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('file_discrimination_claim', { axis: 'sexism', target_domain: 'employment', retain_counsel: false });
  }
}

export function openUndergroundStudyModal(ov: PanelRecord, ru: boolean, onApply: PanelApplyFn): void {
  const count = Number(ov.underground_study_count || 0);
  const channels: readonly [string, string][] = [
    ['home_circle', ru ? 'Домашний учебный кружок (+3.0 обр.)' : 'Home Study Circle (+3.0 Edu)'],
    ['radio_online', ru ? 'Радио и онлайн-уроки (+2.5 обр., ниже риск)' : 'Radio / Online Lessons (+2.5 Edu, lower risk)'],
    ['foreign_correspondence', ru ? 'Заочный зарубежный курс (+4.0 обр.)' : 'Foreign Correspondence (+4.0 Edu)'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-underground-study',
    title: ru ? 'Подпольное / заочное обучение' : 'Underground & Correspondence Study',
    bodyHtml: `
      <div class="${TW.kvRow}">
        <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Пройдено неформальных сессий' : 'Completed informal sessions')}</span>
        <span class="${pillClass({ tone: 'accent' })}">${count}</span>
      </div>
      <label class="${TW.fieldLabel}" for="v500-study-channel"><span>${esc(ru ? 'Формат обучения' : 'Study Channel')}</span>
        <select id="v500-study-channel" class="${TW.selectInput}">
          ${channels.map(([val, lbl]) => `<option value="${val}">${esc(lbl)}</option>`).join('')}
        </select>
      </label>`,
    confirmLabel: ru ? 'Заняться учёбой' : 'Study Now',
    cmd: 'underground_study',
    buildPayload: (body) => ({
      channel: body.querySelector<HTMLSelectElement>('#v500-study-channel')?.value || 'home_circle',
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('underground_study', { channel: 'home_circle' });
  }
}

export function openStudentLoanPlanModal(ov: PanelRecord, ru: boolean, onApply: PanelApplyFn): void {
  const curPlan = String(ov.student_loan_plan || 'standard');
  const pslf = Number(ov.pslf_months || 0);
  const plans: readonly [string, string][] = [
    ['standard', ru ? 'Стандартный (10 лет)' : 'Standard (10-Year Fixed)'],
    ['idr_10pct', ru ? 'Доходный план — 10% от дохода' : 'Income-Driven (IDR 10%)'],
    ['pslf_public', ru ? 'Списание за госслужбу (120 мес.)' : 'Public Service Forgiveness (PSLF 120m)'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-student-loan-plan',
    title: ru ? 'План погашения студенческих займов' : 'Student Loan Repayment Plan',
    bodyHtml: `
      <div class="${TW.chipRow}">
        <span class="${pillClass()}">${esc(ru ? 'Текущий план' : 'Current Plan')}: ${esc(humanizeEnum(curPlan))}</span>
        <span class="${pillClass({ tone: pslf >= 120 ? 'pos' : 'accent' })}">${esc(ru ? 'Госслужба' : 'PSLF')}: ${pslf}/120</span>
      </div>
      <label class="${TW.fieldLabel}" for="v500-loan-plan"><span>${esc(ru ? 'Выберите план' : 'Repayment Plan')}</span>
        <select id="v500-loan-plan" class="${TW.selectInput}">
          ${plans.map(([val, lbl]) => `<option value="${val}" ${curPlan === val ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
        </select>
      </label>`,
    confirmLabel: ru ? 'Применить план' : 'Update Plan',
    cmd: 'set_student_loan_plan',
    buildPayload: (body) => ({
      plan: body.querySelector<HTMLSelectElement>('#v500-loan-plan')?.value || 'standard',
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('set_student_loan_plan', { plan: 'idr_10pct' });
  }
}

export function openHealthCoverageModal(ov: PanelRecord, ru: boolean, onApply: PanelApplyFn): void {
  const curKind = String(ov.cobra_coverage_kind || 'uninsured');
  const monthsLeft = Number(ov.cobra_months_left || 0);
  const plans: readonly [string, string][] = [
    ['cobra', ru ? 'Продление полиса (до 18 мес.)' : 'COBRA Continuation (up to 18m)'],
    ['aca_marketplace', ru ? 'Биржа медстрахования' : 'ACA Marketplace Plan'],
    ['uninsured', ru ? 'Без страховки' : 'Uninsured'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-health-coverage',
    title: ru ? 'Управление медстраховкой' : 'Manage Health Coverage (COBRA / ACA)',
    bodyHtml: `
      <div class="${TW.chipRow}">
        <span class="${pillClass()}">${esc(ru ? 'Покрытие' : 'Coverage')}: ${esc(humanizeEnum(curKind))}</span>
        ${monthsLeft > 0 ? `<span class="${pillClass({ tone: 'warn' })}">${esc(ru ? 'Продление' : 'COBRA')}: ${monthsLeft} ${esc(ru ? 'мес.' : 'm left')}</span>` : ''}
      </div>
      <label class="${TW.fieldLabel}" for="v500-health-plan-kind"><span>${esc(ru ? 'План покрытия' : 'Coverage Plan')}</span>
        <select id="v500-health-plan-kind" class="${TW.selectInput}">
          ${plans.map(([val, lbl]) => `<option value="${val}" ${curKind === val ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
        </select>
      </label>`,
    confirmLabel: ru ? 'Сохранить покрытие' : 'Update Coverage',
    cmd: 'manage_health_coverage',
    buildPayload: (body) => ({
      plan_kind: body.querySelector<HTMLSelectElement>('#v500-health-plan-kind')?.value || 'aca_marketplace',
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('manage_health_coverage', { plan_kind: 'aca_marketplace' });
  }
}

export function openPublicHousingQueueModal(ov: PanelRecord, ru: boolean, onApply: PanelApplyFn): void {
  const curQueue = String(ov.public_housing_queue || '');
  const curTicks = Number(ov.public_housing_ticks || 0);
  const defaultScheme = hasNationalRegimeFlag(ov, 'sgp_hdb_bto') || String(ov.country_iso3 || '').toUpperCase() === 'SGP'
    ? 'sgp_hdb_bto'
    : (ov.enrolled_study_mode ? 'student_coop' : 'eu_social_housing');
  const schemes: readonly [string, string][] = [
    ['sgp_hdb_bto', ru ? 'Сингапур: субсидированное госжильё' : 'Singapore HDB BTO Queue'],
    ['eu_social_housing', ru ? 'Европейское социальное жильё' : 'EU Social Housing Queue'],
    ['student_coop', ru ? 'Студенческий кооператив' : 'Student Housing Co-op'],
  ];
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-public-housing',
    title: ru ? 'Очередь на социальное / субсидированное жильё' : 'Public & Subsidized Housing Queue',
    bodyHtml: `
      ${curQueue ? `<div class="${TW.chipRow}"><span class="${pillClass({ tone: 'accent' })}">${esc(humanizeEnum(curQueue))} · ${curTicks} ${esc(ru ? 'мес.' : 'm')}</span></div>` : ''}
      <label class="${TW.fieldLabel}" for="v500-housing-scheme"><span>${esc(ru ? 'Программа жилья' : 'Housing Scheme')}</span>
        <select id="v500-housing-scheme" class="${TW.selectInput}">
          ${schemes.map(([val, lbl]) => `<option value="${val}" ${(curQueue || defaultScheme) === val ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
        </select>
      </label>`,
    confirmLabel: ru ? 'Встать в очередь' : 'Join Queue',
    cmd: 'apply_public_housing_queue',
    buildPayload: (body) => ({
      scheme: body.querySelector<HTMLSelectElement>('#v500-housing-scheme')?.value || defaultScheme,
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('apply_public_housing_queue', { scheme: defaultScheme });
  }
}

export function openWithdrawFrozenDepositModal(ov: PanelRecord, ru: boolean, onApply: PanelApplyFn): void {
  const minor = frozenDepositMinor(ov);
  const formatted = formatMoney(ov.frozen_deposit_local as MoneyLike | null | undefined);
  const opened = openLabeledFieldsModal({
    id: 'dlg-v500-frozen-deposit',
    title: ru ? 'Снятие замороженного депозита' : 'Withdraw Frozen Deposit',
    bodyHtml: `
      <div class="${TW.kvRow}">
        <span class="${TW.muted}">${esc(ru ? 'Замороженный остаток' : 'Frozen Deposit Balance')}</span>
        <strong class="${cx(TW.num, TW.warn)}">${esc(formatted)}</strong>
      </div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
        ? 'Кризисный вывод средств осуществляется с дисконтом 85% (выплата 15% наличными).'
        : 'Crisis cash-out applies the published 85% haircut (15% cash payout realized).')}</div>
      <label class="${TW.fieldLabel}" for="v500-frozen-amt"><span>${esc(ru ? 'Сумма списания (в минорных ед., 0 = всё)' : 'Withdraw Amount (minor units, 0 = full)')}</span>
        <input id="v500-frozen-amt" class="${cx(TW.textInput, TW.num)}" type="number" min="0" max="${minor}" value="${minor}">
      </label>
      <label class="${TW.schemaFieldInline}" for="v500-frozen-haircut">
        <input id="v500-frozen-haircut" type="checkbox" checked>
        <span>${esc(ru ? 'Подтверждаю дисконт 85% при выводе' : 'Accept published 85% haircut on withdrawal')}</span>
      </label>`,
    confirmLabel: ru ? 'Вывести средства' : 'Cash Out Deposit',
    danger: true,
    cmd: 'withdraw_frozen_deposit',
    buildPayload: (body) => ({
      amount_local: Math.max(0, Math.round(Number(body.querySelector<HTMLInputElement>('#v500-frozen-amt')?.value || minor))),
      accept_haircut: Boolean(body.querySelector<HTMLInputElement>('#v500-frozen-haircut')?.checked),
    }),
    onApply,
  });
  if (!opened && onApply) {
    void onApply('withdraw_frozen_deposit', { amount_local: minor, accept_haircut: true });
  }
}

export function renderMigrationV500HTML(
  ov: PanelRecord,
  availMap: AvailabilityMap,
  ru: boolean,
): string {
  const eadActive = Boolean(ov.trailing_spouse_ead);
  const hagueOK = Boolean(ov.hague_consent_obtained);
  return `
    <div id="rel-v500-family-permits" class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Разрешения семьи: право на работу супруга и согласие по Гаагской конвенции' : 'Family Permits: Trailing-Spouse EAD & Hague Child Consent')}</div>
      <div class="${TW.chipRow}">
        <span class="${pillClass({ tone: eadActive ? 'pos' : 'subtle' })}" data-v500-badge="spouse_ead">${esc(ru ? 'Право на работу супруга' : 'Spouse EAD')}: ${esc(eadActive ? (ru ? 'Активно' : 'Active') : (ru ? 'Нет' : 'Not Active'))}</span>
        <span class="${pillClass({ tone: hagueOK ? 'pos' : 'subtle' })}" data-v500-badge="hague_consent">${esc(ru ? 'Гаагское согласие' : 'Hague Consent')}: ${esc(hagueOK ? (ru ? 'Получено' : 'Obtained') : (ru ? 'Не получено' : 'Not Obtained'))}</span>
      </div>
      <div class="${TW.actionRow}">
        ${eadActive
          ? ''
          : gatedActionButton({ cmd: 'request_spouse_ead', label: ru ? 'Запросить право на работу супруга' : 'Request Spouse EAD', availabilityMap: availMap, compact: true, attrs: 'data-rel-v500="request_spouse_ead"' })}
        ${hagueOK
          ? ''
          : gatedActionButton({ cmd: 'request_hague_consent', label: ru ? 'Запросить Гаагское согласие' : 'Request Hague Consent', availabilityMap: availMap, compact: true, attrs: 'data-rel-v500="request_hague_consent"' })}
      </div>
    </div>`;
}

export function bindMigrationV500Actions(
  body: HTMLElement,
  dlg: HTMLDialogElement,
  targetISO3: string,
  onApply: PanelApplyFn,
  errEl: HTMLElement | null,
): void {
  body.querySelectorAll<HTMLButtonElement>('[data-rel-v500]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const cmd = btn.dataset.relV500 || '';
      const payload: PanelRecord = cmd === 'request_hague_consent' ? { target_iso3: targetISO3 } : {};
      await submitModalCommand(dlg, onApply, cmd, payload, { errorEl: errEl, submitBtn: btn });
    });
  });
}

export function renderHukouActionButtonHTML(ru: boolean): string {
  return `<button class="${btnClass({ compact: true })}" data-apply-hukou="1" type="button">${esc(ru ? 'Подать на городской Хукоу (баллы)' : 'Apply Urban Hukou Points')}</button>`;
}
