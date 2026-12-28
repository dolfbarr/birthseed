/* Education Enrollment, Property/Mortgage Purchase & Career Guide Modals */

import { state, $ } from '../state.js';
import { formatMonths, esc } from '../format.js';
import { icon } from '../i18n_ui.js';
import {
  modalFooter,
  segmentedControl,
  lockedAction,
  resolveText,
  submitModalCommand,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  resolveCountryName,
  stripTUIBrackets,
  PROPERTY_CLASS_OPTIONS,
  propertyTiersForClass,
  propertyUseModesForClass,
  isIncomeOnlyPropertyClass,
} from './center_shared.js';
import { RETAIL_FX_CURRENCIES } from './v500_modals.js';
import type { EduDraft, PropQuoteDraft } from '../types/app.js';
import type { PanelApplyFn, PanelRecord, PanelViewData } from '../types/panels.js';

type ExtendedEduDraft = Partial<EduDraft> & { uniIdx?: number };
type RefreshEducationFn = ((patch: ExtendedEduDraft) => Promise<unknown> | unknown) | null | undefined;
type RefreshPropertyQuoteFn = ((patch: Partial<PropQuoteDraft>) => Promise<unknown> | unknown) | null | undefined;

// 5A.2 Display-First University Enrollment Modal (#dlg-education-enroll, PT-26 / UP-13 / UP-72)
export function openEducationEnrollModal(
  eduData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  onRefreshEducation?: RefreshEducationFn,
): void {
  const dlg = $('dlg-education-enroll') as HTMLDialogElement | null;
  const body = $('edu-enroll-modal-body');
  const foot = $('edu-enroll-modal-foot');
  const titleEl = $('dlg-edu-enroll-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (titleEl) titleEl.textContent = ru ? 'Поступление в университет · Пошаговый выбор' : 'University Enrollment & Financing';

  const items = ((eduData && eduData.items) || []) as PanelRecord[];
  const allDegrees = items.filter((i) => i.kind === 'degree');
  // PT-26: Filter ineligible degrees (e.g. PhD/MBA at age 18) out of the selectable dropdown!
  const eligibleDegrees = allDegrees.filter((d) => d.eligible !== false);
  const ineligibleDegrees = allDegrees.filter((d) => d.eligible === false);
  const degrees = eligibleDegrees.length ? eligibleDegrees : allDegrees;
  const faculties = items.filter((i) => i.kind === 'faculty');
  const eduMeta = ((eduData && eduData.meta) || {}) as PanelRecord;
  const uniOpts = (Array.isArray(eduMeta.uni_options) ? eduMeta.uni_options : []) as PanelRecord[];
  const parentSup = (eduMeta.parent_support || {}) as PanelRecord;
  const draft = (state.eduDraft || {}) as ExtendedEduDraft;
  const preferredDeg = String(draft.degreeTier || eduMeta.selected_degree || '');
  const selDegObj = degrees.find((d) => d.tier === preferredDeg && d.eligible !== false)
    || degrees.find((d) => d.eligible !== false)
    || degrees[0]
    || null;
  const selDeg = String((selDegObj && selDegObj.tier) || 'bachelors');
  const selMajor = String(draft.majorId || eduMeta.selected_major || (faculties[0] && faculties[0].id) || '');
  const selFacObj = faculties.find((f) => f.id === selMajor) || faculties[0] || null;
  const specs = ((selFacObj && Array.isArray(selFacObj.specializations)) ? selFacObj.specializations : []) as PanelRecord[];
  const selSpec = draft.specId && specs.some((s) => s.id === draft.specId) ? draft.specId : String((specs[0] && specs[0].id) || '');
  const selUniIdx = Math.max(0, Math.min(Math.max(0, uniOpts.length - 1), Number(draft.uniIdx || 0)));
  const selUni = uniOpts[selUniIdx] || null;
  const selStudyMode = String(draft.studyMode || 'full_time');
  const selCountry = String(draft.targetISO3 || eduMeta.country_iso3 || '');
  const canLoan = Boolean(eduMeta.can_student_loan || (selDegObj && selDegObj.can_use_loan));
  const canICL = Boolean(eduMeta.can_icl_loan || (selUni && selUni.icl_eligible));
  const canParentsFull = Boolean(parentSup.full_eligible);
  const canParentsCopay = Boolean(parentSup.copay_eligible);
  const selPayment = String(draft.paymentMode || (canLoan ? 'loan' : 'cash'));

  const payOptions = [
    { id: 'cash', label: ru ? 'Оплата наличными' : 'Pay Cash Upfront', ok: true },
    { id: 'loan', label: ru ? 'Студенческий кредит (отсрочка)' : 'Deferred Student Loan', ok: canLoan },
    { id: 'icl_loan', label: ru ? 'Кредит от дохода (ICL)' : 'Income-Contingent Loan (ICL)', ok: canICL },
    { id: 'parents_full', label: ru ? 'Оплата родителями (100%)' : 'Parents Pay Tuition (100%)', ok: canParentsFull },
    { id: 'parents_copay', label: ru ? 'Софинансирование с родителями' : 'Parents Co-Pay Tuition', ok: canParentsCopay },
  ];

  const isForeignTarget = Boolean(selCountry && eduMeta.country_iso3 && String(selCountry).toUpperCase() !== String(eduMeta.country_iso3).toUpperCase());
  const targetCountryName = resolveCountryName(selCountry || eduMeta.country_iso3, ru ? 'Дома' : 'Home');
  const isBachelors = selDeg === 'bachelors';
  const isThesisDeg = selDeg === 'masters' || selDeg === 'phd' || selDeg === 'doctorate';
  const minorFaculties = faculties.filter((f) => String(f.id || '') !== selMajor);

  const eduSummaryHTML = `
        <div class="${TW.smallNote}">
          <strong>${esc(selDegObj ? selDegObj.label : selDeg)}</strong>
          ${selUni ? ` · ${esc(selUni.cost_text || '')} · ${esc(selUni.payoff_line || '')}` : (selDegObj ? ` · ${esc(selDegObj.tuition_text || '')}` : '')}
          ${selDegObj && selDegObj.eligible === false && selDegObj.prereq_text ? ` · <span class="${TW.warn}">${esc(selDegObj.prereq_text)}</span>` : ''}
        </div>
        <div class="${TW.footerBtnGroup}">
          <button class="${btnClass()}" data-close="dlg-education-enroll" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
          <button id="btn-edu-enroll-submit" class="${btnClass({ variant: 'primary' })}" ${selDegObj && selDegObj.eligible !== false ? '' : 'disabled'} type="button">${esc(ru ? 'Подать заявление и поступить' : 'Submit Enrollment')}</button>
        </div>`;
  body.innerHTML = `
    <div id="education-enrollment-studio" class="form-stack">
      <div class="${TW.sectionHeaderRow}">
        <span class="${cx(TW.muted, TW.smallNote)}">${esc(eduMeta.country_note || (ru ? 'Выберите программу, вуз и способ финансирования.' : 'Choose your program, university tier, and tuition financing.'))}</span>
        <div class="${TW.footerBtnGroup}">
          <span class="${pillClass({ tone: 'accent' })}">${esc(targetCountryName)}${isForeignTarget ? (ru ? ' · За рубежом' : ' · Abroad') : (ru ? ' · Дома' : ' · Home')}</span>
          ${isForeignTarget
            ? `<button id="btn-edu-reset-home" class="${btnClass({ compact: true })}" type="button">${esc(ru ? 'Домашние вузы' : 'Domestic Unis')}</button>`
            : `<button id="btn-edu-open-atlas" class="${btnClass({ compact: true })}" type="button">${icon('globe', TW.icoXs)} ${esc(ru ? 'Учёба за рубежом → Атлас' : 'Study Abroad → Atlas')}</button>`}
        </div>
      </div>
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.sectionTitle}">${esc(ru ? '1. Программа и направление' : '1. Program & Field')}</div>
        <div class="${TW.eduStudioGrid}">
          <label class="${TW.fieldLabel}" for="edu-deg-select"><span>${esc(ru ? 'Степень / Программа' : 'Degree Tier')}</span>
            <select id="edu-deg-select" class="${TW.selectInput}">
              ${degrees.map((d) => `<option value="${esc(d.tier)}" ${d.tier === selDeg ? 'selected' : ''} ${d.eligible === false ? 'disabled' : ''}>${esc(resolveText(d.label, String(d.tier || '')))} · ${esc(formatMonths(Number(d.months || 0), state.lang))}${d.enrolled ? ` (${esc(ru ? 'Обучается' : 'Enrolled')})` : ''}</option>`).join('')}
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="edu-major-select"><span>${esc(ru ? 'Факультет' : 'Faculty / Major')}</span>
            <select id="edu-major-select" class="${TW.selectInput}">
              ${faculties.map((f) => `<option value="${esc(f.id)}" ${f.id === selMajor ? 'selected' : ''}>${esc(f.label)}</option>`).join('')}
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="edu-spec-select"><span>${esc(ru ? 'Специализация' : 'Specialization')}</span>
            <select id="edu-spec-select" class="${TW.selectInput}">
              ${specs.length ? specs.map((sp) => `<option value="${esc(sp.id)}" ${sp.id === selSpec ? 'selected' : ''}>${esc(sp.label)}</option>`).join('') : `<option value="">${esc(ru ? 'Общий поток' : 'General Track')}</option>`}
            </select>
          </label>
          ${isBachelors && minorFaculties.length ? `
          <label class="${TW.fieldLabel}" for="edu-minor-select"><span>${esc(ru ? 'Доп. специальность (Minor)' : 'Optional Minor')}</span>
            <select id="edu-minor-select" class="${TW.selectInput}">
              <option value="">${esc(ru ? 'Без доп. специальности' : 'None')}</option>
              ${minorFaculties.map((f) => `<option value="${esc(f.id)}">${esc(f.label)}</option>`).join('')}
            </select>
          </label>` : ''}
          ${isThesisDeg ? `
          <label class="${TW.fieldLabel}" for="edu-thesis-input"><span>${esc(ru ? 'Тема диссертации / работы' : 'Thesis / Research Topic')}</span>
            <input id="edu-thesis-input" class="${TW.textInput}" type="text" maxlength="80" placeholder="${esc(ru ? 'Необязательно…' : 'Optional thesis topic…')}">
          </label>` : ''}
        </div>
      </div>
      <div class="${cx(TW.subCard, TW.formStack)}">
        <div class="${TW.sectionTitle}">${esc(ru ? '2. Вуз, формат и оплата' : '2. University, Format & Financing')}</div>
        <div class="${TW.eduStudioGrid}">
          ${uniOpts.length ? `
          <label class="${TW.fieldLabel}" for="edu-uni-select"><span>${esc(ru ? 'Престиж вуза и квота' : 'University Tier & Seat')}</span>
            <select id="edu-uni-select" class="${TW.selectInput}">
              ${uniOpts.map((u, idx) => `<option value="${idx}" ${idx === selUniIdx ? 'selected' : ''}>${esc(stripTUIBrackets(u.title || ''))} · ${esc(u.cost_text || '')} · ${Math.round(Number(u.odds_pct || 0))}%</option>`).join('')}
            </select>
          </label>` : ''}
          <label class="${TW.fieldLabel}" for="edu-study-mode-select"><span>${esc(ru ? 'Формат обучения' : 'Study Mode')}</span>
            <select id="edu-study-mode-select" class="${TW.selectInput}">
              <option value="full_time" ${selStudyMode === 'full_time' ? 'selected' : ''}>${esc(ru ? 'Очное' : 'Full-Time')}</option>
              <option value="part_time_evening" ${selStudyMode === 'part_time_evening' ? 'selected' : ''}>${esc(ru ? 'Вечернее / заочное' : 'Part-Time / Evening')}</option>
              <option value="open_university" ${selStudyMode === 'open_university' ? 'selected' : ''}>${esc(ru ? 'Открытый университет' : 'Open University')}</option>
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="edu-payment-select"><span>${esc(ru ? 'Оплата обучения' : 'Tuition Financing')}</span>
            <select id="edu-payment-select" class="${TW.selectInput}">
              ${payOptions.map((po) => `<option value="${esc(po.id)}" ${po.id === selPayment ? 'selected' : ''} ${po.ok ? '' : 'disabled'}>${esc(po.label)}${po.ok ? '' : (ru ? ' — недоступно' : ' — unavailable')}</option>`).join('')}
            </select>
          </label>
        </div>
        ${isForeignTarget ? `<label class="${TW.schemaFieldInline}"><input id="edu-accompany-chk" type="checkbox"> <span>${esc(ru ? 'Переехать с семьёй на время учёбы' : 'Accompany Family Abroad')}</span></label>` : ''}
      </div>
      ${ineligibleDegrees.length ? `
      <details class="studio-adv-details">
        <summary class="${TW.studioAdvSummary}">${esc(ru ? `Недоступные пока программы (${ineligibleDegrees.length})` : `Locked Higher Degrees (${ineligibleDegrees.length})`)}</summary>
        <div class="form-stack">${ineligibleDegrees.map((d) => `<div class="${TW.kvRow}"><span class="${TW.muted}">${esc(resolveText(d.label, String(d.tier || '')))}</span><span class="${cx(TW.smallNote, TW.warn)}">${esc(d.prereq_text || (ru ? 'Требуется предыдущая степень' : 'Requires prior degree'))}</span></div>`).join('')}</div>
      </details>` : ''}
      <div id="edu-enroll-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      ${foot ? '' : `<div class="${TW.eduSummaryBar}">${eduSummaryHTML}</div>`}
    </div>`;
  if (foot) foot.innerHTML = eduSummaryHTML;
  const footScope: HTMLElement = foot || body;

  const degSel = body.querySelector<HTMLSelectElement>('#edu-deg-select');
  const majSel = body.querySelector<HTMLSelectElement>('#edu-major-select');
  const specSel = body.querySelector<HTMLSelectElement>('#edu-spec-select');
  const uniSel = body.querySelector<HTMLSelectElement>('#edu-uni-select');
  const modeSel = body.querySelector<HTMLSelectElement>('#edu-study-mode-select');
  const paySel = body.querySelector<HTMLSelectElement>('#edu-payment-select');
  const resetHomeBtn = body.querySelector('#btn-edu-reset-home');
  const openAtlasBtn = body.querySelector('#btn-edu-open-atlas');
  const closeEduBtn = footScope.querySelector('[data-close="dlg-education-enroll"]');
  if (closeEduBtn) closeEduBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });

  const rehydrateModal = async (patch: ExtendedEduDraft): Promise<void> => {
    if (onRefreshEducation) {
      await onRefreshEducation(patch);
      openEducationEnrollModal((state.domainViews.education as PanelViewData | undefined) || eduData, onApply, onRefreshEducation);
    }
  };
  if (degSel) degSel.addEventListener('change', () => void rehydrateModal({ degreeTier: degSel.value, uniIdx: 0 }));
  if (majSel) majSel.addEventListener('change', () => void rehydrateModal({ majorId: majSel.value, specId: '' }));
  if (resetHomeBtn) resetHomeBtn.addEventListener('click', () => void rehydrateModal({ targetISO3: String(eduMeta.country_iso3 || ''), uniIdx: 0 }));
  if (openAtlasBtn) {
    openAtlasBtn.addEventListener('click', () => {
      if (dlg.open) dlg.close();
      const tabWorld = $('tab-world');
      if (tabWorld) tabWorld.click();
    });
  }
  if (specSel) specSel.addEventListener('change', () => { state.eduDraft = { ...state.eduDraft, specId: specSel.value }; });
  if (uniSel) uniSel.addEventListener('change', () => { (state.eduDraft as ExtendedEduDraft).uniIdx = Number(uniSel.value || 0); });
  if (modeSel) modeSel.addEventListener('change', () => { state.eduDraft = { ...state.eduDraft, studyMode: modeSel.value }; });
  if (paySel) paySel.addEventListener('change', () => { state.eduDraft = { ...state.eduDraft, paymentMode: paySel.value }; });

  const eduErrEl = body.querySelector<HTMLElement>('#edu-enroll-error');
  const submitBtn = footScope.querySelector<HTMLButtonElement>('#btn-edu-enroll-submit');
  if (submitBtn && onApply) {
    submitBtn.addEventListener('click', async () => {
      const payMode = (paySel && paySel.value) || 'cash';
      const chosenUni = uniOpts[Number((uniSel && uniSel.value) || 0)] || null;
      const payload: PanelRecord = {
        kind: 'degree',
        degree_tier: (degSel && degSel.value) || selDeg,
        major_id: (majSel && majSel.value) || selMajor,
        specialization_id: (specSel && specSel.value) || selSpec,
        study_mode: (modeSel && modeSel.value) || 'full_time',
        payment_mode: payMode,
        use_loan: payMode === 'loan' || payMode === 'icl_loan',
      };
      if (chosenUni) {
        if (chosenUni.tier) payload.institution_tier = chosenUni.tier;
        if (chosenUni.seat) payload.seat_track = chosenUni.seat;
      }
      if (isForeignTarget && selCountry) {
        payload.target_country_iso3 = selCountry;
        const accChk = body.querySelector<HTMLInputElement>('#edu-accompany-chk');
        if (accChk && accChk.checked) payload.accompany_family = true;
      }
      const minorSel = body.querySelector<HTMLSelectElement>('#edu-minor-select');
      if (minorSel && minorSel.value) payload.minor_major_id = minorSel.value;
      const thesisInp = body.querySelector<HTMLInputElement>('#edu-thesis-input');
      if (thesisInp && thesisInp.value.trim()) payload.thesis_topic = thesisInp.value.trim();
      await submitModalCommand(dlg, onApply, 'enroll_education', payload, { errorEl: eduErrEl, submitBtn });
    });
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// 5A.4 Display-First Property & Mortgage Purchase Modal (#dlg-property-buy, PT-39 / UP-72)
export function openPropertyBuyModal(
  housingMeta: PanelRecord | null | undefined,
  pqData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  onRefreshPropertyQuote?: RefreshPropertyQuoteFn,
): void {
  const dlg = $('dlg-property-buy') as HTMLDialogElement | null;
  const body = $('property-buy-modal-body');
  const foot = $('property-buy-modal-foot');
  const titleEl = $('dlg-property-buy-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  if (titleEl) titleEl.textContent = ru ? 'Покупка недвижимости и ипотечный калькулятор' : 'Buy Property & Mortgage Calculator';

  const reCities = (housingMeta && Array.isArray(housingMeta.re_cities) ? housingMeta.re_cities : []) as PanelRecord[];
  const pqMeta = ((pqData && pqData.meta) || {}) as PanelRecord;
  const pqPresets = ((pqData && pqData.items) || []) as PanelRecord[];
  const pqDraft = (state.propQuoteDraft || {}) as Partial<PropQuoteDraft>;
  const curClass = String(pqDraft.propClass || pqMeta.property_class || 'residential');
  const tierOpts = propertyTiersForClass(curClass, ru);
  const rawTier = String(pqDraft.propTier || pqMeta.property_tier || tierOpts[0][0]);
  const curTier = tierOpts.some(([id]) => id === rawTier) ? rawTier : tierOpts[0][0];
  const useSpec = propertyUseModesForClass(curClass, ru);
  const rawUse = String(pqDraft.useMode || pqMeta.use_mode || useSpec.defaultMode);
  const curUse = useSpec.locked
    ? useSpec.defaultMode
    : (useSpec.options.some(([id]) => id === rawUse) ? rawUse : useSpec.defaultMode);
  const jointSpouseChecked = Boolean(pqDraft.jointSpouse) && Boolean(pqMeta.spouse_eligible);
  const distressedChecked = Boolean(pqDraft.distressed) && Boolean(pqMeta.distressed_allowed);
  const curFxCcy = String(pqDraft.fxCurrency || '').toLowerCase();
  const fullCashPreset = pqPresets.find((p) => Number(p.down_pct || 0) >= 100) || null;
  const cashAffordable = pqMeta.can_cash_purchase !== undefined
    ? Boolean(pqMeta.can_cash_purchase)
    : (fullCashPreset ? Boolean(fullCashPreset.valid) : true);

  const firstValidPresetIdx = pqPresets.findIndex((p) => p && Boolean(p.valid));
  const cashBuyBtnCls = btnClass({ variant: firstValidPresetIdx === -1 ? 'primary' : 'secondary' });

  const pqBadges: string[] = [];
  if (pqMeta.purchase_price_text) {
    pqBadges.push(`<span class="${pillClass({ tone: 'accent' })}">${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% ${esc(ru ? 'годовых' : 'APR')}</span>`);
  }
  if (pqMeta.stamp_duty_text) {
    pqBadges.push(`<span class="${pillClass({ tone: 'warn' })}">${esc(ru ? 'Герб. сбор' : 'Stamp Duty')}: ${esc(pqMeta.stamp_duty_text)}</span>`);
  }
  if (pqMeta.is_foreign) {
    pqBadges.push(`<span class="${pillClass({ tone: 'subtle' })}">${esc(ru ? 'Иностранный покупатель' : 'Foreign Buyer')}</span>`);
  }
  if (pqMeta.golden_visa_eligible) {
    pqBadges.push(`<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Золотая виза' : 'Golden Visa Eligible')}</span>`);
  }

  body.innerHTML = `
    <div id="property-mortgage-studio" class="form-stack">
      <div id="prop-buy-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <div class="${TW.sectionHeaderRow}">
        <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Настройте город, класс, формат и условия ипотеки перед покупкой.' : 'Configure city, property class, tier, and mortgage terms before committing.')}</span>
        ${pqBadges.length ? `<div class="${TW.chipRow}">${pqBadges.join('')}</div>` : ''}
      </div>
      <div class="${TW.eduStudioGrid}">
        <label class="${TW.fieldLabel}" for="pq-city-select"><span>${esc(ru ? 'Город' : 'City')}</span>
          <select id="pq-city-select" class="${TW.selectInput}">
            ${reCities.map((c) => {
              const val = c.city_id && c.city_id !== '0' ? `id:${String(c.city_id)}` : `def:${String(c.city_def_id || '')}`;
              const sel = (pqDraft.cityId && c.city_id === pqDraft.cityId) || (pqDraft.cityDefId && c.city_def_id === pqDraft.cityDefId) || (!pqDraft.cityId && !pqDraft.cityDefId && Boolean(c.is_local));
              const ctryLbl = c.country_name || resolveCountryName(c.country_iso3);
              return `<option value="${esc(val)}" ${sel ? 'selected' : ''}>${esc(c.city_name)}${ctryLbl ? ` · ${esc(ctryLbl)}` : ''}${c.is_local ? (ru ? ' · Текущий' : ' · Local') : ''}</option>`;
            }).join('')}
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-class-select"><span>${esc(ru ? 'Класс недвижимости' : 'Property Class')}</span>
          <select id="pq-class-select" class="${TW.selectInput}">
            ${PROPERTY_CLASS_OPTIONS.map((pc) => `<option value="${pc.id}" ${curClass === pc.id ? 'selected' : ''}>${esc(ru ? pc.ru : pc.en)}</option>`).join('')}
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-tier-select"><span>${esc(ru ? 'Тип / Класс объекта' : 'Property Tier / Grade')}</span>
          <select id="pq-tier-select" class="${TW.selectInput}">
            ${tierOpts.map(([tid, lbl]) => `<option value="${tid}" ${curTier === tid ? 'selected' : ''}>${esc(lbl)}</option>`).join('')}
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-use-select"><span>${esc(ru ? 'Назначение' : 'Use Mode')}</span>
          <select id="pq-use-select" class="${TW.selectInput}"${useSpec.locked ? ' disabled' : ''}>
            ${useSpec.options.map(([uid, ulbl]) => `<option value="${uid}" ${curUse === uid ? 'selected' : ''}>${esc(ulbl)}</option>`).join('')}
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-rate-select"><span>${esc(ru ? 'Ставка' : 'Rate Type')}</span>
          <select id="pq-rate-select" class="${TW.selectInput}">
            <option value="fixed" ${(pqDraft.rateType || 'fixed') === 'fixed' ? 'selected' : ''}>${esc(ru ? 'Фиксированная' : 'Fixed Rate')}</option>
            <option value="variable" ${pqDraft.rateType === 'variable' ? 'selected' : ''}>${esc(ru ? 'Плавающая (ARM)' : 'Variable (ARM)')}</option>
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-term-select"><span>${esc(ru ? 'Срок ипотеки' : 'Mortgage Term')}</span>
          <select id="pq-term-select" class="${TW.selectInput}">
            <option value="180" ${Number(pqDraft.termMonths || 360) === 180 ? 'selected' : ''}>15 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="240" ${Number(pqDraft.termMonths || 360) === 240 ? 'selected' : ''}>20 ${esc(ru ? 'лет' : 'Years')}</option>
            <option value="360" ${Number(pqDraft.termMonths || 360) === 360 ? 'selected' : ''}>30 ${esc(ru ? 'лет' : 'Years')}</option>
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="pq-fx-select"><span>${esc(ru ? 'Валюта ипотеки' : 'Mortgage Currency')}</span>
          <select id="pq-fx-select" class="${TW.selectInput}">
            <option value="" ${!curFxCcy ? 'selected' : ''}>${esc(ru ? 'Местная (по умолчанию)' : 'Local Currency (Default)')}</option>
            ${RETAIL_FX_CURRENCIES.map((code) => `<option value="${code.toLowerCase()}" ${curFxCcy === code.toLowerCase() ? 'selected' : ''}>${code}</option>`).join('')}
          </select>
        </label>
      </div>
      <div id="pq-fx-warn" class="${cx(TW.smallNote, TW.warn, !curFxCcy && 'hidden')}">${esc(ru
        ? 'Риск валютной переоценки: при девальвации местной валюты основной долг и платёж по валютной ипотеке вырастут.'
        : 'FX Revaluation Risk: foreign-currency mortgages revalue principal and payments upward if local currency depreciates.')}</div>
      ${(pqMeta.spouse_eligible || pqMeta.distressed_allowed) ? `
      <div class="${TW.actionRow}">
        ${pqMeta.spouse_eligible ? `<label class="${TW.schemaFieldInline}"><input id="pq-joint-chk" type="checkbox" ${jointSpouseChecked ? 'checked' : ''}> <span>${esc(ru ? 'Совместно с супругом(ой)' : 'Joint Mortgage with Spouse')}</span></label>` : ''}
        ${pqMeta.distressed_allowed ? `<label class="${TW.schemaFieldInline}"><input id="pq-distressed-chk" type="checkbox" ${distressedChecked ? 'checked' : ''}> <span>${esc(ru ? 'Проблемный объект (скидка, нужен ремонт)' : 'Distressed Foreclosure (Discounted)')}</span></label>` : ''}
      </div>` : ''}
      ${pqPresets.length ? `
      <div class="${cx(TW.cardGrid2, TW.dividerTop)}">
        ${pqPresets.map((pr, idx) => {
          const isFullCash = Number(pr.down_pct || 0) >= 100;
          const errTxt = resolveText(pr.error_text, ru ? 'Недостаточно средств' : 'Insufficient funds');
          const shortErr = errTxt.length > 34 ? `${errTxt.slice(0, 33).trim()}…` : errTxt;
          const presetBtnCls = btnClass({ variant: idx === firstValidPresetIdx ? 'primary' : 'secondary', card: true });
          return `
          <div class="${TW.subCard}">
            <div class="${TW.kvRow}"><strong>${esc(pr.down_pct)}% ${esc(ru ? 'взнос' : 'Down')}</strong><span class="${cx(TW.num, TW.bold)}">${esc(pr.down_payment_text)}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${isFullCash ? esc(ru ? 'Без ипотеки (наличные)' : 'All-Cash · No Mortgage') : `${esc(ru ? 'Платёж' : 'Monthly')}: ${esc(pr.monthly_payment_text)}`}</div>
            ${pr.valid
              ? `<button class="${presetBtnCls}" data-mort-down="${esc(String(pr.down_payment_minor || 0))}" ${isFullCash ? 'data-mort-cash-preset="1"' : ''} type="button">${esc(isFullCash ? (ru ? 'Купить за наличные' : 'Buy All-Cash') : (ru ? 'Оформить ипотеку' : 'Take Mortgage'))}</button>`
              : lockedAction({ shortReason: shortErr, reason: errTxt })}
          </div>`;
        }).join('')}
      </div>` : ''}
      ${pqMeta.cash_purchase_text ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
        ${cashAffordable && !fullCashPreset
          ? `<button class="${cashBuyBtnCls}" data-mort-cash="1" type="button">${esc(ru ? 'Купить за наличные' : 'Buy All-Cash')} · ${esc(pqMeta.cash_purchase_text)}</button>`
          : (!fullCashPreset && !cashAffordable)
            ? lockedAction({ shortReason: ru ? 'Недостаточно наличных' : 'Insufficient cash', reason: ru ? `Нужно ${String(pqMeta.cash_purchase_text)}` : `Requires ${String(pqMeta.cash_purchase_text)}` })
            : ''}
        ${pqMeta.est_monthly_rent_text ? `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Оценка аренды' : 'Est. Rent')}: ${esc(pqMeta.est_monthly_rent_text)}${pqMeta.floor_area_text ? ` · ${esc(pqMeta.floor_area_text)}` : ''}</span>` : ''}
      </div>` : ''}
      ${foot ? '' : modalFooter(`<button class="${btnClass()}" data-close="dlg-property-buy" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`, '')}
    </div>`;
  if (foot) {
    foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-property-buy" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
  }
  const footScope: HTMLElement = foot || body;

  const pqCloseBtn = footScope.querySelector('[data-close="dlg-property-buy"]');
  if (pqCloseBtn) pqCloseBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const pqErrEl = body.querySelector<HTMLElement>('#prop-buy-error');
  const pqCitySel = body.querySelector<HTMLSelectElement>('#pq-city-select');
  const pqClassSel = body.querySelector<HTMLSelectElement>('#pq-class-select');
  const pqTierSel = body.querySelector<HTMLSelectElement>('#pq-tier-select');
  const pqUseSel = body.querySelector<HTMLSelectElement>('#pq-use-select');
  const pqRateSel = body.querySelector<HTMLSelectElement>('#pq-rate-select');
  const pqTermSel = body.querySelector<HTMLSelectElement>('#pq-term-select');
  const pqFxSel = body.querySelector<HTMLSelectElement>('#pq-fx-select');
  const pqFxWarn = body.querySelector<HTMLElement>('#pq-fx-warn');
  const pqJointChk = body.querySelector<HTMLInputElement>('#pq-joint-chk');
  const pqDistChk = body.querySelector<HTMLInputElement>('#pq-distressed-chk');

  const triggerPQ = async (classChanged = false): Promise<void> => {
    const rawC = (pqCitySel && pqCitySel.value) || '';
    const cityId = rawC.startsWith('id:') ? rawC.slice(3) : '';
    const cityDefId = rawC.startsWith('def:') ? rawC.slice(4) : '';
    const nextClass = (pqClassSel && pqClassSel.value) || 'residential';
    const nextTiers = propertyTiersForClass(nextClass, ru);
    const nextUseSpec = propertyUseModesForClass(nextClass, ru);
    const pickedTier = (pqTierSel && pqTierSel.value) || nextTiers[0][0];
    const nextTier = (!classChanged && nextTiers.some(([id]) => id === pickedTier)) ? pickedTier : nextTiers[0][0];
    const pickedUse = (pqUseSel && pqUseSel.value) || nextUseSpec.defaultMode;
    const nextUse = nextUseSpec.locked
      ? nextUseSpec.defaultMode
      : (!classChanged && nextUseSpec.options.some(([id]) => id === pickedUse) ? pickedUse : nextUseSpec.defaultMode);
    const patch: Partial<PropQuoteDraft> = {
      cityId,
      cityDefId,
      propClass: nextClass,
      propTier: nextTier,
      useMode: nextUse,
      rateType: (pqRateSel && pqRateSel.value) || 'fixed',
      termMonths: Number((pqTermSel && pqTermSel.value) || 360),
      jointSpouse: Boolean(pqJointChk && pqJointChk.checked),
      distressed: Boolean(pqDistChk && pqDistChk.checked),
      fxCurrency: (pqFxSel && pqFxSel.value) || '',
    };
    state.propQuoteDraft = { ...(state.propQuoteDraft || {}), ...patch } as PropQuoteDraft;
    if (onRefreshPropertyQuote) {
      await onRefreshPropertyQuote(patch);
    }
    openPropertyBuyModal(housingMeta, (state.propQuoteData as PanelViewData | null) || pqData, onApply, onRefreshPropertyQuote);
  };
  if (pqClassSel) pqClassSel.addEventListener('change', () => void triggerPQ(true));
  if (pqFxSel) {
    pqFxSel.addEventListener('change', () => {
      const fxVal = pqFxSel.value || '';
      state.propQuoteDraft = { ...(state.propQuoteDraft || {}), fxCurrency: fxVal } as PropQuoteDraft;
      if (pqFxWarn) pqFxWarn.classList.toggle('hidden', !fxVal);
    });
  }
  [pqCitySel, pqTierSel, pqUseSel, pqRateSel, pqTermSel, pqJointChk, pqDistChk].forEach((el) => {
    if (el) el.addEventListener('change', () => void triggerPQ(false));
  });

  const buildMortgagePayload = (downMinor: number, cashPurchase: boolean): PanelRecord => {
    const effClass = (pqClassSel && pqClassSel.value) || String(pqMeta.property_class || 'residential');
    const effTier = (pqTierSel && pqTierSel.value) || String(pqMeta.property_tier || 'apartment_1br');
    const effUseSpec = propertyUseModesForClass(effClass, ru);
    const effUse = effUseSpec.locked
      ? effUseSpec.defaultMode
      : ((pqUseSel && pqUseSel.value) || String(pqMeta.use_mode || 'primary'));
    const isPrimary = effUse === 'primary' && !isIncomeOnlyPropertyClass(effClass);
    const payload: PanelRecord = {
      city_id: Number(pqMeta.city_id || 0),
      target_city_def_id: pqMeta.city_def_id || '',
      property_class: effClass,
      property_tier: effTier,
      purchase_price: Number(pqMeta.purchase_price_minor || 0),
      down_payment: cashPurchase ? Number(pqMeta.purchase_price_minor || 0) : downMinor,
      is_primary: isPrimary,
      use_mode: effUse,
      joint_with_spouse: Boolean(pqJointChk && pqJointChk.checked),
      distressed: Boolean(pqDistChk && pqDistChk.checked),
    };
    if (cashPurchase) {
      payload.cash_purchase = true;
    } else {
      payload.rate_type = (pqRateSel && pqRateSel.value) || 'fixed';
      payload.term_months = Number((pqTermSel && pqTermSel.value) || 360);
      const fxVal = ((pqFxSel && pqFxSel.value) || '').trim().toLowerCase();
      if (fxVal) payload.fx_currency = fxVal;
    }
    return payload;
  };

  if (onApply) {
    body.querySelectorAll<HTMLButtonElement>('[data-mort-down]').forEach((btn) => btn.addEventListener('click', async () => {
      const isCashPreset = btn.dataset.mortCashPreset === '1';
      await submitModalCommand(
        dlg,
        onApply,
        'take_mortgage',
        buildMortgagePayload(Number(btn.dataset.mortDown || 0), isCashPreset),
        { errorEl: pqErrEl, submitBtn: btn },
      );
    }));
    body.querySelectorAll<HTMLButtonElement>('[data-mort-cash]').forEach((btn) => btn.addEventListener('click', async () => {
      await submitModalCommand(
        dlg,
        onApply,
        'take_mortgage',
        buildMortgagePayload(Number(pqMeta.purchase_price_minor || 0), true),
        { errorEl: pqErrEl, submitBtn: btn },
      );
    }));
  }

  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

interface CareerGuideEntry {
  id: string;
  degreeTier?: string;
  majorId?: string;
  title: string;
  degree?: string;
  cred?: string;
  path?: string;
  tip: string;
}

// PT-28: Interactive Career Guide Modal (#dlg-career-guide) — replaces static inline wall
export function openCareerGuideModal(
  eduData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  onRefreshEducation?: RefreshEducationFn,
): void {
  const dlg = $('dlg-career-guide') as HTMLDialogElement | null;
  const body = $('career-guide-modal-body');
  const foot = $('career-guide-modal-foot');
  const titleEl = $('dlg-career-guide-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const tab = state.careerGuideTab || 'regulated';
  if (titleEl) titleEl.textContent = ru ? 'Гид по профессиям и траекториям' : 'Career Path & Requirements Guide';

  const regulated: CareerGuideEntry[] = [
    { id: 'medicine', degreeTier: 'professional', majorId: 'medicine', title: ru ? 'Медицина и хирургия' : 'Medicine & Surgery', degree: ru ? 'Медицина (MD / MBBS)' : 'Medical Degree (MD / MBBS)', cred: ru ? 'Медицинская лицензия' : 'Medical Board License', tip: ru ? 'Высокий интеллект, профильная школа, экзамен и ординатура.' : 'High intellect, science track, medical school, and board exam.' },
    { id: 'law', degreeTier: 'professional', majorId: 'law', title: ru ? 'Юриспруденция и адвокатура' : 'Law & Judiciary', degree: ru ? 'Право (LLB / JD)' : 'Law Degree (LLB / JD)', cred: ru ? 'Экзамен на статус адвоката' : 'Bar Admission Exam', tip: ru ? 'Сильная риторика, диплом юриста и сдача адвокатского экзамена.' : 'Strong charisma/intellect, law faculty, and bar exam qualification.' },
    { id: 'aviation', degreeTier: 'bachelors', majorId: 'engineering', title: ru ? 'Коммерческая авиация' : 'Commercial Aviation', degree: ru ? 'Авиация / Технический' : 'STEM / Aviation Track', cred: ru ? 'Лицензия пилота (CPL/ATPL)' : 'Commercial Pilot License (ATPL)', tip: ru ? 'Отличное здоровье, лётная сертификация и налёт часов.' : 'Clean medical exam, flight certification, and commercial hours.' },
    { id: 'engineering', degreeTier: 'bachelors', majorId: 'engineering', title: ru ? 'Инженерия и архитектура' : 'Engineering & Architecture', degree: ru ? 'Инженерия / Архитектура' : 'Engineering / Architecture BSc/MSc', cred: ru ? 'Лицензия инженера или архитектора' : 'PE / Chartered Architect License', tip: ru ? 'Математика, диплом бакалавра/магистра и профессиональная аттестация.' : 'STEM faculty degree plus chartered engineering or architecture exam.' },
    { id: 'finance', degreeTier: 'bachelors', majorId: 'finance_econ', title: ru ? 'Инвестбанкинг и финансы' : 'Investment Banking & Finance', degree: ru ? 'Экономика / Финансы / MBA' : 'Economics / Finance / MBA', cred: ru ? 'Сертификат CFA / CPA' : 'CFA / CPA Charter', tip: ru ? 'Финансовый факультет, аттестат CFA/CPA и карьера в секторе.' : 'Finance major, CFA/CPA credential, and corporate networking.' },
    { id: 'academia', degreeTier: 'bachelors', majorId: 'cs_ict', title: ru ? 'Наука и профессура' : 'Research & Tenure Track', degree: ru ? 'Бакалавр → Магистр → PhD' : 'Bachelor → Master → PhD', cred: ru ? 'Научные статьи и патенты' : 'Peer-Reviewed Papers & Patents', tip: ru ? 'Развивайте индекс Хирша через публикации и международные гранты.' : 'Build h-index via published papers, patents, and fellowships.' },
  ];
  const nontrad: CareerGuideEntry[] = [
    { id: 'writer', title: ru ? 'Писатель и сценарист' : 'Author & Screenwriter', path: ru ? 'Творческая студия → Книги / Сценарии' : 'Creative Studio → Books & Scripts', tip: ru ? 'Запускайте проекты в Творческой студии и накапливайте роялти.' : 'Produce manuscripts in Creative Studio to build lifetime royalties.' },
    { id: 'musician', title: ru ? 'Музыкант и дирижёр' : 'Musician & Symphony', path: ru ? 'Слепое прослушивание / Альбомы' : 'Symphony Audition / Albums', tip: ru ? 'Развивайте музыкальное хобби и проходите отбор в оркестр.' : 'Develop music mastery and pass blind symphony auditions.' },
    { id: 'director', title: ru ? 'Кинорежиссёр' : 'Film Director', path: ru ? 'Медиа-студия → Инди и кино' : 'Media Studio → Indie & Feature Films', tip: ru ? 'Начните с короткометражек и масштабируйте бюджеты фильмов.' : 'Start with indie productions and scale into theatrical features.' },
    { id: 'creator', title: ru ? 'Медиа-креатор и айдол' : 'Creator & Idol', path: ru ? 'Канал / Прослушивание в агентство' : 'Creator Channel / Idol Agency', tip: ru ? 'Настройте политику канала или пройдите прослушивание айдола.' : 'Set channel policy for subscriber growth or audition for an agency.' },
    { id: 'athlete', title: ru ? 'Профессиональный спорт' : 'Pro Athlete & Olympian', path: ru ? 'Драфт лиги / Олимпиада' : 'Pro Draft / Olympic Games', tip: ru ? 'Ранняя физическая подготовка, бои/сезоны и переход в тренеры.' : 'High physique, schedule seasons/bouts, then transition to coaching.' },
    { id: 'entrepreneur', title: ru ? 'Предприниматель и политик' : 'Founder & Statesperson', path: ru ? 'Бизнес → IPO / Выборы' : 'Venture → IPO / Civic Ladder R1–R5', tip: ru ? 'Откройте компанию в разделе Деньги или начните кампанию в Политике.' : 'Launch a venture under Money or enter public office under Politics.' },
  ];
  const list = tab === 'regulated' ? regulated : nontrad;
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);

  body.innerHTML = `
    <div class="${TW.sectionHeaderRow}">
      <span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите профессию, чтобы увидеть путь и сразу перейти к поступлению.' : 'Pick a career track to inspect prerequisites and jump straight into enrollment.')}</span>
      ${segmentedControl([
        { key: 'regulated', label: ru ? 'Регулируемые профессии' : 'Regulated Ladders' },
        { key: 'nontrad', label: ru ? 'Творчество, спорт и власть' : 'Non-Traditional Tracks' },
      ], tab, 'data-guide-tab')}
    </div>
    <div class="${TW.cardGrid2}">
      ${list.map((r) => `
        <div class="${TW.subCard}">
          <strong class="${TW.smallNote}">${esc(r.title)}</strong>
          <div class="${TW.chipRow}">
            ${r.degree ? `<span class="${pillClass({ tone: 'accent' })}">${esc(r.degree)}</span>` : ''}
            ${r.cred ? `<span class="${pillClass()}">${esc(r.cred)}</span>` : ''}
            ${r.path ? `<span class="${pillClass({ tone: 'accent' })}">${esc(r.path)}</span>` : ''}
          </div>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(r.tip)}</div>
          ${r.degreeTier && age >= 16 && eduData ? `<button class="${btnClass({ card: true })}" data-guide-prefill-deg="${esc(r.degreeTier)}" data-guide-prefill-maj="${esc(r.majorId)}" type="button">${esc(ru ? 'Подобрать программу' : 'Select Program')}</button>` : ''}
        </div>`).join('')}
    </div>`;

  body.querySelectorAll<HTMLElement>('[data-guide-tab]').forEach((btn) => btn.addEventListener('click', () => {
    state.careerGuideTab = btn.dataset.guideTab || 'regulated';
    openCareerGuideModal(eduData, onApply, onRefreshEducation);
  }));
  body.querySelectorAll<HTMLElement>('[data-guide-prefill-deg]').forEach((btn) => btn.addEventListener('click', async () => {
    const patch = {
      degreeTier: btn.dataset.guidePrefillDeg || state.eduDraft.degreeTier,
      majorId: btn.dataset.guidePrefillMaj || state.eduDraft.majorId,
    };
    state.eduDraft = { ...state.eduDraft, ...patch };
    if (dlg.open) dlg.close();
    if (onRefreshEducation) await onRefreshEducation(patch);
    openEducationEnrollModal((state.domainViews.education as PanelViewData | undefined) || eduData, onApply, onRefreshEducation);
  }));
  if (foot) {
    foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-career-guide" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
    const cgClose = foot.querySelector('[data-close="dlg-career-guide"]');
    if (cgClose) cgClose.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}
