import { esc, formatMoney } from '../format.js';
import { humanizeEnum } from '../i18n_ui.js';
import { gatedActionButton, submitModalCommand } from '../ui_kit.js';
import { TW, btnClass, cx, pillClass } from '../tw_classes.js';
import { openLabeledFieldsModal } from './center_shared.js';
// internal/webui/src/panels/v500_modals.ts
var RETAIL_FX_CURRENCIES = [
	'USD',
	'EUR',
	'CHF',
	'GBP',
	'JPY',
	'SGD',
	'CNY'
];
export function hasNationalRegimeFlag(ov, ...targets) {
	const norm = (Array.isArray(ov.national_regime_flags) ? ov.national_regime_flags : []).map((f) => String(f || '').toLowerCase());
	return targets.some((t) => norm.includes(t.toLowerCase()));
}
export function isHukouPointsEligibleContext(ov) {
	const iso = String(ov.country_iso3 || '').toUpperCase();
	const stratum = String(ov.social_stratum || '').toLowerCase();
	return hasNationalRegimeFlag(ov, 'hukou_points', 'chn_presale_escrow') || stratum === 'hukou_rural' || iso === 'CHN';
}
export function frozenDepositMinor(ov) {
	const fd = ov.frozen_deposit_local;
	if (!fd) return 0;
	return Math.max(0, Number(fd.minor_units ?? fd.minor ?? 0));
}
export function renderInstitutionBadgesHTML(ov, ru) {
	const badges = [];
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
	if (ov.guardianship_active) badges.push(`<span class="${pillClass({ tone: 'crit' })}" data-v500-badge="guardianship">${esc(ru ? 'Режим опеки активен' : 'Guardianship Active')}</span>`);
	return badges.length ? `<div class="${TW.chipRow}" id="v500-institution-badges">${badges.join('')}</div>` : '';
}
export function openDiscriminationClaimModal(ru, onApply) {
	const axes = [
		['sexism', ru ? 'Гендерная дискриминация' : 'Gender / Sexism'],
		['ageism', ru ? 'Возрастная дискриминация' : 'Ageism'],
		['racism_caste_foreigner', ru ? 'Этническая / кастовая / статус иностранца' : 'Race / Caste / Foreigner Bias'],
		['classism', ru ? 'Социальное происхождение (классизм)' : 'Class / Socioeconomic Bias'],
		['ableism', ru ? 'Дискриминация по инвалидности' : 'Disability / Ableism'],
		['religion', ru ? 'Религиозная дискриминация' : 'Religious Bias']
	];
	const domains = [
		['employment', ru ? 'Трудоустройство и карьера' : 'Employment & Workplace'],
		['housing', ru ? 'Жильё и аренда' : 'Housing'],
		['credit', ru ? 'Кредитование и ипотека' : 'Credit & Lending'],
		['education', ru ? 'Образование' : 'Education']
	];
	if (!openLabeledFieldsModal({
		id: 'dlg-v500-disc-claim',
		title: ru ? 'Иск в комиссию по равенству / суд' : 'File Equality Tribunal / Discrimination Claim',
		bodyHtml: `
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Документальная правовая процедура оспаривания институциональной дискриминации. Шансы зависят от верховенства права, правовых гарантий и поддержки профсоюза или адвоката.' : 'Formal legal recourse challenging documented institutional barriers. Outcome scales with rule of law, workplace legal protections, union backing, and legal counsel.')}</div>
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
			axis: body.querySelector('#v500-disc-axis')?.value || 'sexism',
			target_domain: body.querySelector('#v500-disc-domain')?.value || 'employment',
			retain_counsel: Boolean(body.querySelector('#v500-disc-counsel')?.checked)
		}),
		onApply
	}) && onApply) onApply('file_discrimination_claim', {
		axis: 'sexism',
		target_domain: 'employment',
		retain_counsel: false
	});
}
export function openUndergroundStudyModal(ov, ru, onApply) {
	const count = Number(ov.underground_study_count || 0);
	const channels = [
		['home_circle', ru ? 'Домашний учебный кружок (+3.0 обр.)' : 'Home Study Circle (+3.0 Edu)'],
		['radio_online', ru ? 'Радио и онлайн-уроки (+2.5 обр., ниже риск)' : 'Radio / Online Lessons (+2.5 Edu, lower risk)'],
		['foreign_correspondence', ru ? 'Заочный зарубежный курс (+4.0 обр.)' : 'Foreign Correspondence (+4.0 Edu)']
	];
	if (!openLabeledFieldsModal({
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
		buildPayload: (body) => ({ channel: body.querySelector('#v500-study-channel')?.value || 'home_circle' }),
		onApply
	}) && onApply) onApply('underground_study', { channel: 'home_circle' });
}
export function openStudentLoanPlanModal(ov, ru, onApply) {
	const curPlan = String(ov.student_loan_plan || 'standard');
	const pslf = Number(ov.pslf_months || 0);
	const plans = [
		['standard', ru ? 'Стандартный (10 лет)' : 'Standard (10-Year Fixed)'],
		['idr_10pct', ru ? 'Доходный план — 10% от дохода' : 'Income-Driven (IDR 10%)'],
		['pslf_public', ru ? 'Списание за госслужбу (120 мес.)' : 'Public Service Forgiveness (PSLF 120m)']
	];
	if (!openLabeledFieldsModal({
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
		buildPayload: (body) => ({ plan: body.querySelector('#v500-loan-plan')?.value || 'standard' }),
		onApply
	}) && onApply) onApply('set_student_loan_plan', { plan: 'idr_10pct' });
}
export function openHealthCoverageModal(ov, ru, onApply) {
	const curKind = String(ov.cobra_coverage_kind || 'uninsured');
	const monthsLeft = Number(ov.cobra_months_left || 0);
	const plans = [
		['cobra', ru ? 'Продление полиса (до 18 мес.)' : 'COBRA Continuation (up to 18m)'],
		['aca_marketplace', ru ? 'Биржа медстрахования' : 'ACA Marketplace Plan'],
		['uninsured', ru ? 'Без страховки' : 'Uninsured']
	];
	if (!openLabeledFieldsModal({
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
		buildPayload: (body) => ({ plan_kind: body.querySelector('#v500-health-plan-kind')?.value || 'aca_marketplace' }),
		onApply
	}) && onApply) onApply('manage_health_coverage', { plan_kind: 'aca_marketplace' });
}
export function openPublicHousingQueueModal(ov, ru, onApply) {
	const curQueue = String(ov.public_housing_queue || '');
	const curTicks = Number(ov.public_housing_ticks || 0);
	const defaultScheme = hasNationalRegimeFlag(ov, 'sgp_hdb_bto') || String(ov.country_iso3 || '').toUpperCase() === 'SGP' ? 'sgp_hdb_bto' : ov.enrolled_study_mode ? 'student_coop' : 'eu_social_housing';
	const schemes = [
		['sgp_hdb_bto', ru ? 'Сингапур: субсидированное госжильё' : 'Singapore HDB BTO Queue'],
		['eu_social_housing', ru ? 'Европейское социальное жильё' : 'EU Social Housing Queue'],
		['student_coop', ru ? 'Студенческий кооператив' : 'Student Housing Co-op']
	];
	if (!openLabeledFieldsModal({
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
		buildPayload: (body) => ({ scheme: body.querySelector('#v500-housing-scheme')?.value || defaultScheme }),
		onApply
	}) && onApply) onApply('apply_public_housing_queue', { scheme: defaultScheme });
}
export function openWithdrawFrozenDepositModal(ov, ru, onApply) {
	const minor = frozenDepositMinor(ov);
	const formatted = formatMoney(ov.frozen_deposit_local);
	if (!openLabeledFieldsModal({
		id: 'dlg-v500-frozen-deposit',
		title: ru ? 'Снятие замороженного депозита' : 'Withdraw Frozen Deposit',
		bodyHtml: `
      <div class="${TW.kvRow}">
        <span class="${TW.muted}">${esc(ru ? 'Замороженный остаток' : 'Frozen Deposit Balance')}</span>
        <strong class="${cx(TW.num, TW.warn)}">${esc(formatted)}</strong>
      </div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Кризисный вывод средств осуществляется с дисконтом 85% (выплата 15% наличными).' : 'Crisis cash-out applies the published 85% haircut (15% cash payout realized).')}</div>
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
			amount_local: Math.max(0, Math.round(Number(body.querySelector('#v500-frozen-amt')?.value || minor))),
			accept_haircut: Boolean(body.querySelector('#v500-frozen-haircut')?.checked)
		}),
		onApply
	}) && onApply) onApply('withdraw_frozen_deposit', {
		amount_local: minor,
		accept_haircut: true
	});
}
export function renderMigrationV500HTML(ov, availMap, ru) {
	const eadActive = Boolean(ov.trailing_spouse_ead);
	const hagueOK = Boolean(ov.hague_consent_obtained);
	return `
    <div id="rel-v500-family-permits" class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Разрешения семьи: право на работу супруга и согласие по Гаагской конвенции' : 'Family Permits: Trailing-Spouse EAD & Hague Child Consent')}</div>
      <div class="${TW.chipRow}">
        <span class="${pillClass({ tone: eadActive ? 'pos' : 'subtle' })}" data-v500-badge="spouse_ead">${esc(ru ? 'Право на работу супруга' : 'Spouse EAD')}: ${esc(eadActive ? ru ? 'Активно' : 'Active' : ru ? 'Нет' : 'Not Active')}</span>
        <span class="${pillClass({ tone: hagueOK ? 'pos' : 'subtle' })}" data-v500-badge="hague_consent">${esc(ru ? 'Гаагское согласие' : 'Hague Consent')}: ${esc(hagueOK ? ru ? 'Получено' : 'Obtained' : ru ? 'Не получено' : 'Not Obtained')}</span>
      </div>
      <div class="${TW.actionRow}">
        ${eadActive ? '' : gatedActionButton({
		cmd: 'request_spouse_ead',
		label: ru ? 'Запросить право на работу супруга' : 'Request Spouse EAD',
		availabilityMap: availMap,
		compact: true,
		attrs: 'data-rel-v500="request_spouse_ead"'
	})}
        ${hagueOK ? '' : gatedActionButton({
		cmd: 'request_hague_consent',
		label: ru ? 'Запросить Гаагское согласие' : 'Request Hague Consent',
		availabilityMap: availMap,
		compact: true,
		attrs: 'data-rel-v500="request_hague_consent"'
	})}
      </div>
    </div>`;
}
export function bindMigrationV500Actions(body, dlg, targetISO3, onApply, errEl) {
	body.querySelectorAll('[data-rel-v500]').forEach((btn) => {
		btn.addEventListener('click', async () => {
			if (!onApply) return;
			const cmd = btn.dataset.relV500 || '';
			await submitModalCommand(dlg, onApply, cmd, cmd === 'request_hague_consent' ? { target_iso3: targetISO3 } : {}, {
				errorEl: errEl,
				submitBtn: btn
			});
		});
	});
}
export function renderHukouActionButtonHTML(ru) {
	return `<button class="${btnClass({ compact: true })}" data-apply-hukou="1" type="button">${esc(ru ? 'Подать на городской Хукоу (баллы)' : 'Apply Urban Hukou Points')}</button>`;
}
export { RETAIL_FX_CURRENCIES };
