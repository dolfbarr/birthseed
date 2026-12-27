/* Family Tree, Dynasty Lineage, Family Planning, Parenting, Elder Care & Mobility */

import { state } from '../state.js';
import { esc, formatAge, formatMonths, renderSkeleton } from '../format.js';
import { icon, humanizeEnum, localizeCountryISO } from '../i18n_ui.js';
import {
  confirmDialog,
  gatedActionButton,
  segmentedControl,
  emptyState,
  resolveText,
  submitModalCommand,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import { buildFamilyTreeHTML } from '../render_viz.js';
import {
  getAvailabilityMap,
  isExplicitlyAvailable,
  canMountInteractiveDialog,
  ensureDialogHost,
  openSingleSelectModal,
} from './profile_shared.js';
import type { PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions, SocialContactDTO } from '../types/panels.js';

// Canonical Display-First Family Planning Modal (PT-18 / PT-43 / V32-UI-05 / V32-UI-07)
export function openFamilyPlanningModal(
  fpmOrData: PanelViewData | PanelRecord = {},
  partnerOrHasPartner: boolean | PanelRecord | null | undefined = false,
  onApply: PanelApplyFn = null,
  lang: string = state.lang,
): void {
  const ru = lang === 'ru';
  const fpm = (fpmOrData && fpmOrData.meta && typeof fpmOrData.meta === 'object'
    ? fpmOrData.meta
    : (fpmOrData || {})) as PanelRecord;
  const partnerObj = (partnerOrHasPartner && typeof partnerOrHasPartner === 'object')
    ? (partnerOrHasPartner as PanelRecord)
    : null;
  const hasPartner = Boolean(partnerOrHasPartner);
  const partnerName = String((partnerObj && (partnerObj.full_name || partnerObj.name)) || '');
  const partnerId = Number((partnerObj && (partnerObj.person_id || partnerObj.entity_id)) || 0);
  const modalTitle = partnerName
    ? `${ru ? 'Семья и дети' : 'Family Planning'} · ${partnerName}`
    : (ru ? 'Планирование семьи и дети' : 'Family Planning & Children');
  const host = ensureDialogHost('dlg-family-planning', modalTitle, '');
  if (!host) return;
  const { dlg, body } = host;
  const availMap = getAvailabilityMap();
  const curContra = String(fpm.contraception_stance || fpm.contraception || 'none');
  const onParentalLeave = Boolean(fpm.on_parental_leave);
  const leaveMonths = Number(fpm.parental_leave_months_left || 0);
  const ttcActive = Boolean(fpm.trying_to_conceive || fpm.ttc);
  const contraLabels: Record<string, string> = {
    none: ru ? 'Без контрацепции' : 'None',
    barrier_pill: ru ? 'Барьерная / таблетки' : 'Barrier / Pill',
    larc: ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)',
  };

  body.innerHTML = `
    <div id="fp-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${TW.kpiStrip}">
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Статус планирования' : 'Conception Stance')}</div><div class="${cx(TW.kpiValText, ttcActive && TW.pos)}">${esc(ttcActive ? (ru ? 'Планируем ребёнка' : 'Trying to Conceive') : (ru ? 'Не активно' : 'Not Actively Trying'))}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Контрацепция' : 'Contraception')}</div><div class="${TW.kpiValText}">${esc(resolveText(fpm.contraception_text, contraLabels[curContra] || contraLabels.none))}</div></div>
      ${onParentalLeave ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Декретный отпуск' : 'Parental Leave')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(formatMonths(leaveMonths, lang))}</div></div>` : ''}
    </div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Пути к родительству' : 'Pathways to Parenthood')}</div>
      <div class="${TW.actionRow}">
        ${hasPartner ? gatedActionButton({ cmd: 'modern:family_plan', label: ttcActive ? (ru ? 'Приостановить попытки' : 'Pause Trying') : (ru ? 'Планировать ребёнка' : 'Try to Conceive'), availabilityMap: availMap, attrs: 'data-fp-act="toggle_ttc"' }) : ''}
        ${fpm.can_start_ivf ? `<button class="${btnClass({ card: true })}" data-fp-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')}${fpm.ivf_cost ? ` · ${esc(resolveText(fpm.ivf_cost, ''))}` : ''}</button>` : ''}
        ${fpm.can_start_surrogacy !== false ? `<button class="${btnClass({ card: true })}" data-fp-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>` : ''}
        ${fpm.can_preserve_fertility !== false ? `<button class="${btnClass({ card: true })}" data-fp-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>` : ''}
        <button class="${btnClass({ card: true })}" data-fp-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
        <button class="${btnClass({ card: true })}" data-fp-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
        <button class="${btnClass({ card: true })}" data-fp-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
        ${onParentalLeave ? `<button class="${btnClass({ card: true })}" data-fp-act="end_parental_leave_early" data-fp-cmd="modern:end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>` : ''}
      </div>
    </div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <label class="${TW.fieldLabel}" for="fp-contraception-sel"><span>${esc(ru ? 'Контрацепция' : 'Contraception')}</span>
        <select id="fp-contraception-sel" class="${TW.selectInput}">
          <option value="none" ${curContra === 'none' ? 'selected' : ''}>${esc(ru ? 'Без контрацепции' : 'None')}</option>
          <option value="barrier_pill" ${curContra === 'barrier_pill' ? 'selected' : ''}>${esc(ru ? 'Барьерная / таблетки' : 'Barrier / Pill')}</option>
          <option value="larc" ${curContra === 'larc' ? 'selected' : ''}>${esc(ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)')}</option>
        </select>
      </label>
    </div>
    <div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
      <button class="${btnClass()}" data-close="dlg-family-planning" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
      <button id="btn-fp-contra-save" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить' : 'Apply')}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  const errEl = body.querySelector<HTMLElement>('#fp-modal-error');
  body.querySelectorAll<HTMLButtonElement>('[data-fp-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.fpAct || '';
      if (a === 'toggle_ttc' || a === 'start_ivf' || a === 'start_surrogacy' || a === 'preserve_fertility' || a === 'start_adoption') {
        const payload: PanelRecord = { kind: a };
        if (partnerId > 0) payload.partner_id = partnerId;
        void submitModalCommand(dlg, onApply, 'modern:family_plan', payload, { errorEl: errEl, submitBtn: btn });
      } else if (a === 'end_parental_leave_early') {
        void submitModalCommand(dlg, onApply, 'modern:end_parental_leave_early', {}, { errorEl: errEl, submitBtn: btn });
      } else if (a) {
        void submitModalCommand(dlg, onApply, a, {}, { errorEl: errEl, submitBtn: btn });
      }
    });
  });
  const saveContra = body.querySelector<HTMLButtonElement>('#btn-fp-contra-save');
  if (saveContra) {
    saveContra.addEventListener('click', () => {
      const sel = body.querySelector<HTMLSelectElement>('#fp-contraception-sel');
      const stance = (sel && sel.value) || 'none';
      if (onApply) {
        void submitModalCommand(dlg, onApply, 'set_contraception', { stance }, { errorEl: errEl, submitBtn: saveContra });
      }
    });
  }
  if (!dlg.open) dlg.showModal();
}

// C. Interactive Family Tree, Dynasty Lineage, Parenting & Elder Care (PT-12 / PT-18 / PT-43 / SYS-02)
export function renderKinshipFamilyView(
  wrap: HTMLElement | null,
  treeData: PanelViewData | null | undefined,
  contacts: readonly SocialContactDTO[] | null | undefined,
  parentingData: PanelViewData | null | undefined,
  elderData: PanelViewData | null | undefined,
  familyPlanData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  const langStr = String(extra.lang || state.lang || 'en');
  const ru = langStr === 'ru';
  if (!treeData && !parentingData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const ftm = ((treeData && treeData.meta) || {}) as PanelRecord;
  const ancestors = (Array.isArray(ftm.ancestors) ? ftm.ancestors : []) as PanelRecord[];
  const children = ((parentingData && parentingData.items) || []) as PanelRecord[];
  const parents = ((elderData && elderData.items) || []) as PanelRecord[];
  const fpm = ((familyPlanData && familyPlanData.meta) || {}) as PanelRecord;
  const em = ((elderData && elderData.meta) || {}) as PanelRecord;
  const age = Number(extra.ageYears || 0);
  const isAdult = age >= 18;
  const vis = ((state.bundle && state.bundle.ui_visibility) || {}) as PanelRecord;
  const availMap = getAvailabilityMap(extra);
  const socialHubView = state.domainViews && state.domainViews.social_hub as PanelRecord | undefined;
  const socialMeta = ((socialHubView && socialHubView.meta) || {}) as PanelRecord;
  const hasPartner = Number(socialMeta.committed_partner_count || 0) > 0
    || (Array.isArray(contacts) && contacts.some((c) => ['spouse', 'civil_partner', 'partner'].includes(c.relation) && c.alive !== false));
  // PT-43: Hide standalone Parenting/Family Planning card when single with 0 children
  const showParenting = children.length > 0 || (hasPartner && (vis.show_parenting !== undefined ? Boolean(vis.show_parenting) : isAdult));
  const showElderCare = vis.show_elder_care !== undefined ? Boolean(vis.show_elder_care) : (parents.length > 0 || age >= 65);
  const treeTab = state.familyTreeTab || 'tree';

  const curContra = String(fpm.contraception_stance || fpm.contraception || 'none');
  const curSelfCare = String(em.self_care_mode || 'independent');
  const showEndParentalLeave = fpm.on_parental_leave !== undefined
    ? Boolean(fpm.on_parental_leave)
    : !availMap || isExplicitlyAvailable('modern:end_parental_leave_early', availMap);

  const childFocusOpts: [string, string][] = [
    ['balanced', ru ? 'Баланс' : 'Balanced'],
    ['academics', ru ? 'Учёба' : 'Academics'],
    ['stem_craft', ru ? 'STEM / Ремесло' : 'STEM & Craft'],
    ['arts_culture', ru ? 'Искусство' : 'Arts & Culture'],
    ['athletics', ru ? 'Спорт' : 'Athletics'],
    ['social_leadership', ru ? 'Лидерство' : 'Social Leadership'],
    ['practical_trade', ru ? 'Профессия' : 'Practical Trade'],
  ];
  const childSchoolOpts: [string, string][] = [
    ['public', ru ? 'Государственная' : 'Public'],
    ['tutored', ru ? 'С репетиторами' : 'Tutored'],
    ['private', ru ? 'Частная' : 'Private'],
  ];
  const childExtraOpts: [string, string][] = [
    ['robotics_coding', ru ? 'Робототехника' : 'Robotics'],
    ['music_arts', ru ? 'Музыка / Арт' : 'Music & Arts'],
    ['youth_sports', ru ? 'Спортсекция' : 'Youth Sports'],
    ['debate_mun', ru ? 'Дебаты' : 'Debate / MUN'],
    ['community_scout', ru ? 'Скауты' : 'Scouts'],
    ['language_club', ru ? 'Языки' : 'Languages'],
  ];
  const mentorOpts: [string, string][] = [
    ['homework_tutor', ru ? 'Уроки' : 'Homework'],
    ['shared_hobby', ru ? 'Хобби' : 'Hobby'],
    ['life_counsel', ru ? 'Беседа' : 'Counsel'],
    ['weekend_outing', ru ? 'Прогулка' : 'Outing'],
  ];
  const parentCareOpts: [string, string][] = [
    ['none', ru ? 'Без ухода' : 'None'],
    ['family_hands_on', ru ? 'Личный уход' : 'Family Hands-On'],
    ['sibling_split', ru ? 'С братьями/сёстрами' : 'Sibling Split'],
    ['in_home_aide', ru ? 'Сиделка на дому' : 'In-Home Aide'],
    ['assisted_facility', ru ? 'Пансионат' : 'Assisted Facility'],
  ];
  const selfCareOpts: [string, string][] = [
    ['independent', ru ? 'Самостоятельно' : 'Independent'],
    ['in_home_aide', ru ? 'Помощь на дому' : 'In-Home Aide'],
    ['assisted_living', ru ? 'Резиденция ухода' : 'Assisted Living'],
    ['family_co_residence', ru ? 'Жить с семьёй' : 'Family Co-Residence'],
  ];
  const contraOpts: [string, string][] = [
    ['none', ru ? 'Без контрацепции' : 'None'],
    ['barrier_pill', ru ? 'Барьерная / таблетки' : 'Barrier / Pill'],
    ['larc', ru ? 'Длительная (ВМС / имплант)' : 'Long-Acting (LARC)'],
  ];
  const labelFor = (opts: readonly [string, string][], val: string): string => {
    const hit = opts.find(([k]) => k === val);
    return hit ? hit[1] : humanizeEnum(val);
  };

  const dynastyHTML = ancestors.length
    ? `<div class="${TW.dataTableWrap}"><table class="${TW.dataTable}"><thead><tr><th>${esc(ru ? 'Пок.' : 'Gen')}</th><th>${esc(ru ? 'Имя' : 'Ancestor')}</th><th>${esc(ru ? 'Годы' : 'Lifespan')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Карьера' : 'Career')}</th><th class="${TW.num}">${esc(ru ? 'Итоговый капитал' : 'Final Net Worth')}</th></tr></thead><tbody>${ancestors.map((a) => `
      <tr class="${TW.uPointer}" data-person-id="${esc(String(a.entity_id || ''))}">
        <td class="${cx(TW.num, TW.bold)}">G${Number(a.generation || 1)}</td>
        <td class="${TW.bold}">${esc(resolveText(a.name, ''))}</td>
        <td class="${TW.num}">${esc(resolveText(a.lifespan, '—'))}</td>
        <td>${esc(resolveText(a.country, '—'))}</td>
        <td>${esc(resolveText(a.career, '—'))}</td>
        <td class="${cx(TW.num, TW.pos)}">${esc(resolveText(a.final_nw, '—'))}</td>
      </tr>`).join('')}</tbody></table></div>`
    : emptyState({
      iconId: 'i-tree',
      title: ru ? 'История династии пуста' : 'No prior dynasty generations yet',
      description: ru ? 'Записи о прошлых поколениях появятся после передачи наследия наследнику.' : 'Prior generations appear here after passing your legacy to an heir.',
    });

  const treeSegHTML = segmentedControl(
    [
      { key: 'tree', label: ru ? 'Древо семьи' : 'Family Tree' },
      { key: 'dynasty', label: ru ? `Династия (${ancestors.length})` : `Dynasty Lineage (${ancestors.length})` },
    ],
    treeTab,
    'data-ftree-tab',
    { ariaLabel: ru ? 'Вид семейного древа' : 'Family tree view' },
  );

  wrap.innerHTML = `
    <div class="${TW.kpiStrip4}">
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Поколение' : 'Dynasty Gen')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(ru ? `Пок. ${Number(ftm.dynasty_gen || 1)}` : `Gen ${Number(ftm.dynasty_gen || 1)}`)}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Живых родных' : 'Living Kin')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${Number(ftm.living_count || 0)}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Ушедших' : 'Deceased')}</div><div class="${cx(TW.kpiVal, TW.muted)}">${Number(ftm.deceased_count || 0)}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Реликвии' : 'Heirlooms')}</div><div class="${TW.kpiVal}">${Number(ftm.heirloom_count || 0)}</div></div>
    </div>

    <div class="card" id="family-tree-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${icon('tree', TW.icoXs)} ${esc(ru ? 'Семейное древо и династия' : 'Family Tree & Dynasty Lineage')}${ftm.dynasty_surname ? ` · ${esc(ftm.dynasty_surname)}` : ''}</strong>
        </div>
        ${treeSegHTML}
      </div>
      ${treeTab === 'dynasty' ? dynastyHTML : buildFamilyTreeHTML(treeData)}
    </div>

    ${(showParenting || showElderCare) ? `
    <div class="${showParenting && showElderCare ? TW.cardGrid2 : 'form-stack'}">
      ${showParenting ? `
      <div class="card" id="parenting-studio-card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Дети и планирование семьи' : 'Parenting & Minor Children')}</div>
        ${children.map((c) => {
          const cid = c.child_id || c.person_id || c.entity_id || '';
          const extras = Array.isArray(c.extracurriculars) ? (c.extracurriculars as string[]) : [];
          const schoolVal = String(c.school_plan_id || c.school_plan || 'public');
          const focusVal = String(c.focus || 'balanced');
          return `
          <div class="${TW.subCard}" data-child-card="${esc(String(cid))}">
            <div class="${TW.kvRow}"><span><strong class="${cx(TW.bold, TW.uPointer)}" data-person-id="${esc(String(cid))}">${esc(resolveText(c.name, ''))}</strong><span class="${TW.metaInline}">${esc(formatAge(c.age_years as number | string | null | undefined, langStr))}</span></span><span class="${pillClass()}">${esc(resolveText(c.focus_text || labelFor(childFocusOpts, focusVal), ''))}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Вовлечённость' : 'Involvement')} ${Number(c.involvement || 0)}% · ${esc(ru ? 'Доверие' : 'Trust')} ${Number(c.trust || 0)}% · ${esc(labelFor(childSchoolOpts, schoolVal))}</div>
            ${cid && isAdult ? `
              <div class="${cx(TW.actionRow, TW.dividerTop)}">
                <button class="${btnClass({ card: true })}" data-child-school-btn="${esc(String(cid))}" data-cur-school="${esc(schoolVal)}" type="button">${esc(ru ? 'Изменить школу' : 'Set School')}</button>
                <button class="${btnClass({ card: true })}" data-child-focus-btn="${esc(String(cid))}" data-cur-focus="${esc(focusVal)}" type="button">${esc(ru ? 'Изменить фокус' : 'Set Focus')}</button>
              </div>
              <div class="${TW.actionRow}">
                ${childExtraOpts.map(([eid, lbl]) => {
                  const enrolled = extras.includes(eid);
                  return `<button class="${btnClass({ activeToggle: enrolled, card: true })}" data-child-extra-cid="${esc(String(cid))}" data-child-extra-id="${eid}" data-child-extra-enroll="${enrolled ? '0' : '1'}" type="button">${esc(lbl)}</button>`;
                }).join('')}
              </div>
              <div class="${TW.actionRow}">
                ${mentorOpts.map(([mk, ml]) => `<button class="${btnClass({ card: true })}" data-mentor-cid="${esc(String(cid))}" data-mentor-kind="${mk}" type="button">${esc(ru ? 'Наставник:' : 'Mentor:')} ${esc(ml)}</button>`).join('')}
              </div>` : ''}
          </div>`;
        }).join('') || emptyState({ iconId: 'i-users', title: ru ? 'Несовершеннолетних детей нет' : 'No minor children in household' })}
        ${isAdult ? `
          <div class="${TW.dividerTop}" id="family-planning-controls">
            <div class="${TW.actionRow}">
              <button class="${btnClass()}" data-fam-act="toggle_ttc" type="button">${esc(ru ? 'Планировать ребёнка' : 'Try to Conceive')}</button>
              ${fpm.can_start_ivf ? `<button class="${btnClass()}" data-fam-act="start_ivf" type="button">${esc(ru ? 'ЭКО' : 'IVF')} · ${esc(resolveText(fpm.ivf_cost, ''))}</button>` : ''}
              <button class="${btnClass()}" data-fam-act="start_surrogacy" type="button">${esc(ru ? 'Суррогатное материнство' : 'Surrogacy')}</button>
              <button class="${btnClass()}" data-fam-act="preserve_fertility" type="button">${esc(ru ? 'Сохранение фертильности' : 'Fertility Preservation')}</button>
              <button class="${btnClass()}" data-fam-act="start_adoption" type="button">${esc(ru ? 'Усыновление' : 'Adopt / Kafala')}</button>
              <button class="${btnClass()}" data-fam-act="become_foster_parent" type="button">${esc(ru ? 'Приёмная семья' : 'Become Foster Parent')}</button>
              <button class="${btnClass()}" data-fam-act="accept_kinship_guardianship" type="button">${esc(ru ? 'Опека над роднёй' : 'Kinship Guardianship')}</button>
              ${showEndParentalLeave ? `<button class="${btnClass()}" data-fam-act="end_parental_leave_early" type="button">${esc(ru ? 'Завершить декрет раньше' : 'End Parental Leave Early')}</button>` : ''}
            </div>
            <div class="${cx(TW.kvRow, TW.dividerTop)}">
              <span class="${TW.smallNote}">${esc(ru ? 'Контрацепция' : 'Contraception')}: <strong>${esc(resolveText(fpm.contraception_text, labelFor(contraOpts, curContra)))}</strong></span>
              <button id="btn-contraception-save" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Изменить контрацепцию' : 'Edit Contraception')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}

      ${showElderCare ? `
      <div class="card" id="elder-care-studio-card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Уход за пожилыми родителями' : 'Elder Care & Aging Parents')}</div>
        ${parents.map((p) => {
          const pid = p.parent_id || p.person_id || '';
          const curMode = String(p.care_mode || 'family_hands_on');
          return `
          <div class="${TW.subCard}" data-parent-card="${esc(String(pid))}">
            <div class="${TW.kvRow}"><span><strong class="${cx(TW.bold, TW.uPointer)}" data-person-id="${esc(String(pid))}">${esc(resolveText(p.name, ''))}</strong><span class="${TW.metaInline}">${esc(formatAge(p.age_years as number | string | null | undefined, langStr))}</span></span><span class="${pillClass()}">${esc(resolveText(p.care_mode_tx || labelFor(parentCareOpts, curMode), ''))}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(p.care_need, ''))} · ${esc(ru ? 'Качество' : 'Quality')} ${Number(p.care_quality || 0)}%${p.monthly_cost ? ` · ${esc(resolveText(p.monthly_cost, ''))}` : ''}</div>
            ${pid && isAdult ? `
              <div class="${cx(TW.actionRow, TW.dividerTop)}">
                <button class="${btnClass({ variant: 'primary', card: true })}" data-parent-care-btn="${esc(String(pid))}" data-cur-care="${esc(curMode)}" type="button">${esc(ru ? 'Настроить уход' : 'Set Care')}</button>
                <button class="${btnClass({ variant: 'danger', card: true })}" data-estrange-id="${esc(String(pid))}" type="button">${esc(ru ? 'Прекратить общение' : 'Estrange')}</button>
              </div>` : ''}
          </div>`;
        }).join('') || emptyState({ iconId: 'i-heart', title: ru ? 'Уход за родителями не требуется' : 'No parents currently requiring elder care' })}
        ${age >= 65 ? `
          <div class="${cx(TW.subCard, TW.dividerTop)}" id="self-elder-care-card">
            <div class="${TW.kvRow}"><strong>${esc(ru ? 'Личный уход (65+)' : 'Self Elder Care (65+)')}</strong><span class="${pillClass({ tone: 'accent' })}">${esc(labelFor(selfCareOpts, curSelfCare))}</span></div>
            <div class="${cx(TW.actionRow, TW.dividerTop)}">
              <button id="btn-self-elder-save" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Изменить режим ухода' : 'Change Care Mode')}</button>
              <button id="btn-self-elder-physio" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Физиотерапия' : 'Toggle Physio')}</button>
            </div>
          </div>` : ''}
      </div>` : ''}
    </div>` : ''}`;

  // Family Tree tab switching & zoom/click handlers
  wrap.querySelectorAll<HTMLElement>('[data-ftree-tab]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.familyTreeTab = btn.dataset.ftreeTab || 'tree';
      renderKinshipFamilyView(wrap, treeData, contacts, parentingData, elderData, familyPlanData, onApply, extra);
    });
  });

  const treeSvg = wrap.querySelector<HTMLElement | SVGElement>('#family-tree-svg');
  if (treeSvg) {
    let curScale = 1;
    wrap.querySelectorAll<HTMLElement>('[data-ftree-zoom]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const act = btn.dataset.ftreeZoom;
        if (act === 'in') curScale = Math.min(2.0, curScale + 0.2);
        else if (act === 'out') curScale = Math.max(0.65, curScale - 0.2);
        else curScale = 1;
        treeSvg.style.transform = `scale(${curScale.toFixed(2)})`;
      });
    });
  }

  wrap.querySelectorAll<HTMLElement>('[data-person-id]').forEach((node) => {
    const open = (): void => {
      const pid = Number(node.dataset.personId || 0);
      if (pid > 0 && typeof extra.onOpenPersonDossier === 'function') {
        (extra.onOpenPersonDossier as (id: number) => void)(pid);
      }
    };
    node.addEventListener('click', open);
    node.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        open();
      }
    });
  });

  wrap.querySelectorAll<HTMLElement>('[data-child-school-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cid = Number(btn.dataset.childSchoolBtn);
      const cur = btn.dataset.curSchool || 'public';
      if (canMountInteractiveDialog('dlg-child-school')) {
        openSingleSelectModal({
          id: 'dlg-child-school',
          title: ru ? 'Школа ребёнка' : 'Child School Plan',
          label: ru ? 'Формат обучения' : 'Schooling Format',
          options: childSchoolOpts,
          current: cur,
          onSubmit: (plan) => onApply('set_child_school', { child_id: cid, plan }),
        });
      } else {
        void onApply('set_child_school', { child_id: cid, plan: cur });
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-child-focus-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cid = Number(btn.dataset.childFocusBtn);
      const cur = btn.dataset.curFocus || 'balanced';
      if (canMountInteractiveDialog('dlg-child-focus')) {
        openSingleSelectModal({
          id: 'dlg-child-focus',
          title: ru ? 'Фокус развития ребёнка' : 'Child Development Focus',
          label: ru ? 'Приоритет' : 'Focus Priority',
          options: childFocusOpts,
          current: cur,
          onSubmit: (focus) => onApply('set_child_focus', { child_id: cid, focus }),
        });
      } else {
        void onApply('set_child_focus', { child_id: cid, focus: cur });
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-child-extra-cid]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      void onApply('toggle_child_extra', {
        child_id: Number(btn.dataset.childExtraCid),
        extra_id: btn.dataset.childExtraId,
        enroll: btn.dataset.childExtraEnroll === '1',
      });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-mentor-cid]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      void onApply('mentor_child', { child_id: Number(btn.dataset.mentorCid), kind: btn.dataset.mentorKind });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-parent-care-btn]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const pid = Number(btn.dataset.parentCareBtn);
      const cur = btn.dataset.curCare || 'family_hands_on';
      if (canMountInteractiveDialog('dlg-parent-care')) {
        openSingleSelectModal({
          id: 'dlg-parent-care',
          title: ru ? 'Уход за родителем' : 'Parent Care Mode',
          label: ru ? 'Формат ухода' : 'Care Arrangement',
          options: parentCareOpts,
          current: cur,
          onSubmit: (mode) => onApply('set_parent_care', { parent_id: pid, mode }),
        });
      } else {
        void onApply('set_parent_care', { parent_id: pid, mode: cur });
      }
    });
  });
  const selfCareBtn = wrap.querySelector('#btn-self-elder-save');
  if (selfCareBtn && onApply) {
    selfCareBtn.addEventListener('click', () => {
      if (canMountInteractiveDialog('dlg-self-elder-care')) {
        openSingleSelectModal({
          id: 'dlg-self-elder-care',
          title: ru ? 'Личный уход (65+)' : 'Self Elder Care (65+)',
          label: ru ? 'Режим ухода' : 'Care Mode',
          options: selfCareOpts,
          current: curSelfCare,
          onSubmit: (mode) => onApply('set_self_elder_care', { mode }),
        });
      } else {
        void onApply('set_self_elder_care', { mode: curSelfCare });
      }
    });
  }
  const selfPhysioBtn = wrap.querySelector('#btn-self-elder-physio');
  if (selfPhysioBtn && onApply) {
    selfPhysioBtn.addEventListener('click', () => void onApply('set_self_elder_care', { toggle_physio: true }));
  }
  const contraBtn = wrap.querySelector('#btn-contraception-save');
  if (contraBtn && onApply) {
    contraBtn.addEventListener('click', () => {
      if (canMountInteractiveDialog('dlg-contraception')) {
        openSingleSelectModal({
          id: 'dlg-contraception',
          title: ru ? 'Контрацепция' : 'Contraception',
          label: ru ? 'Метод' : 'Method',
          options: contraOpts,
          current: curContra,
          onSubmit: (stance) => onApply('set_contraception', { stance }),
        });
      } else {
        void onApply('set_contraception', { stance: curContra });
      }
    });
  }
  wrap.querySelectorAll<HTMLElement>('[data-fam-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const a = btn.dataset.famAct;
      if (a === 'toggle_ttc') void onApply('modern:family_plan', { kind: 'toggle_ttc' });
      else if (a === 'start_ivf') void onApply('modern:family_plan', { kind: 'start_ivf' });
      else if (a === 'start_surrogacy') void onApply('modern:family_plan', { kind: 'start_surrogacy' });
      else if (a === 'preserve_fertility') void onApply('modern:family_plan', { kind: 'preserve_fertility' });
      else if (a === 'start_adoption') void onApply('modern:family_plan', { kind: 'start_adoption' });
      else if (a === 'end_parental_leave_early') void onApply('modern:end_parental_leave_early', {});
      else if (a === 'become_foster_parent') void onApply('become_foster_parent', {});
      else if (a === 'accept_kinship_guardianship') void onApply('accept_kinship_guardianship', {});
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-estrange-id]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const ok = await confirmDialog({
        title: ru ? 'Прекратить общение?' : 'Estrange Relative?',
        message: ru ? 'Вы разорвёте близкую связь с этим родственником.' : 'This will sever close contact with this relative.',
        confirmLabel: ru ? 'Прекратить' : 'Estrange',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) void onApply('estrange_relative', { target_id: Number(btn.dataset.estrangeId) });
    });
  });
}

export function renderMobilityAndTravelView(
  wrap: HTMLElement | null,
  mobData: PanelViewData | null | undefined,
  travelData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  const ru = String(extra.lang || state.lang || 'en') === 'ru';
  if (!mobData && !travelData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) ?? 18);
  const isAdult = age >= 18;
  const mm = ((mobData && mobData.meta) || {}) as PanelRecord;
  const pathways = ((mobData && mobData.items) || []) as PanelRecord[];
  const visas = (Array.isArray(mm.visas) ? mm.visas : []) as PanelRecord[];
  const langs = (Array.isArray(mm.languages) ? mm.languages : []) as PanelRecord[];
  const relCities = (Array.isArray(mm.relocate_cities) ? mm.relocate_cities : []) as PanelRecord[];
  const dests = ((travelData && travelData.items) || []) as PanelRecord[];
  const targetISO = String(mm.target_iso3 || '');
  const targetLbl = String(mm.target_name || targetISO || '');
  const filteredCities = targetISO
    ? relCities.filter((c) => c.country_iso3 === targetISO || !c.is_current).slice(0, 14)
    : relCities.filter((c) => !c.is_current).slice(0, 14);

  const passports = Array.isArray(mm.passports) ? (mm.passports as string[]) : [];
  const isCitizen = Boolean(mm.is_citizen) || (Boolean(targetISO) && passports.includes(targetISO));
  const visiblePathways = isCitizen
    ? pathways.filter((p) => p.kind !== 'permanent_res' && p.command_type !== 'apply_naturalization')
    : pathways;

  const stripBrackets = (txt: unknown): string => String(txt || '').replace(/^\[|\]$/g, '').trim();
  const globalCityResults = (Array.isArray(extra.globalCityResults) ? extra.globalCityResults : []) as PanelRecord[];

  wrap.innerHTML = `
    <div class="${TW.kpiStrip4}">
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Паспорта' : 'Passports')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(passports.map((p) => localizeCountryISO(p, String(p), state.lang)).join(', ') || '—')}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Налоговое резидентство' : 'Tax Residency')}</div><div class="${TW.kpiValText}">${esc(mm.tax_residency_iso3 ? localizeCountryISO(String(mm.tax_residency_iso3), '', state.lang) : '—')}</div></div>
      ${isCitizen
        ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Статус в стране' : 'Country Status')}</div><div class="${cx(TW.kpiValText, TW.pos)}">${esc(ru ? 'Гражданин' : 'Citizen')}</div></div>`
        : `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Путь к ПМЖ' : 'PR Progress')}</div><div class="${TW.kpiVal}">${Number(mm.stay_months || 0)}/${Number(mm.pr_req_months || 60)} ${esc(ru ? 'мес.' : 'm')}</div></div>`}
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Активные визы' : 'Active Visas')}</div><div class="${TW.kpiVal}">${visas.length}</div></div>
    </div>
    ${isAdult ? `
    <div class="card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Визы и пути переезда' : 'Visa & Residency Pathways')}${targetLbl ? ` · ${esc(targetLbl)}` : ''}</div>
      ${visiblePathways.length ? `<div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Программа' : 'Pathway')}</th><th>${esc(ru ? 'Сбор' : 'Fee')}</th><th>${esc(ru ? 'Капитал' : 'Capital Req.')}</th><th class="${TW.num}">${esc(ru ? 'Шанс' : 'Odds')}</th><th>${esc(ru ? 'Действие / Статус' : 'Action / Status')}</th></tr></thead>
          <tbody>${visiblePathways.map((p) => `
            <tr>
              <td class="${TW.bold}">${esc(resolveText(p.name, ''))}</td>
              <td>${esc(resolveText(p.fee_text, '—'))}</td>
              <td>${esc(resolveText(p.min_capital, '—'))}</td>
              <td class="${TW.num}">${esc(stripBrackets(resolveText(p.odds_text, '—')))}</td>
              <td>${p.already_held
                ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Оформлена' : 'Held')}</span>`
                : p.eligible && p.command_type
                  ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-mob-cmd="${esc(p.command_type)}" data-mob-kind="${esc(p.kind || '')}" data-mob-iso="${esc(targetISO)}" type="button">${esc(p.command_type === 'apply_naturalization' ? (ru ? 'Подать на гражданство' : 'Naturalize') : (ru ? 'Подать на визу' : 'Apply Visa'))}</button>`
                  : `<span class="${pillClass()}">${esc(stripBrackets(resolveText(p.blocked, ru ? 'Недоступна' : 'Locked')))}</span>`}</td>
            </tr>`).join('')}</tbody>
        </table>
      </div>` : emptyState({
        iconId: 'i-globe',
        title: isCitizen
          ? (ru ? 'Гражданство уже оформлено' : 'Citizenship Already Held')
          : (ru ? 'Выберите страну на карте мира' : 'Select a Country on the World Atlas'),
        description: isCitizen
          ? (ru ? 'Визы и ПМЖ в этой стране не требуются.' : 'No visa or residency pathway is required here.')
          : (ru ? 'Откройте Атлас мира, чтобы изучить визовые программы и переезд.' : 'Pick a destination in World Atlas to inspect visa pathways.'),
      })}
    </div>` : ''}
    ${isAdult && filteredCities.length ? `
    <div class="card" id="relocate-cities-card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Переезд в другой город' : 'Relocate to Another City')}</div>
      <div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th class="${TW.num}">${esc(ru ? 'Переезд' : 'Move Cost')}</th><th>${esc(ru ? 'Виза' : 'Visa Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${filteredCities.map((c) => `
            <tr>
              <td class="${TW.bold}">${esc(resolveText(c.name, ''))}</td>
              <td>${esc(resolveText(c.country_name, '') || localizeCountryISO(String(c.country_iso3 || ''), '', state.lang))}</td>
              <td class="${TW.num}">${esc(resolveText(c.move_cost_text, '—'))}</td>
              <td><span class="${pillClass({ tone: c.eligible_now ? 'pos' : '' })}">${esc(resolveText(c.visa_status_text, '—'))}</span></td>
              <td>${c.is_current
                ? `<span class="${pillClass()}">${esc(ru ? 'Текущий' : 'Current')}</span>`
                : c.eligible_now
                  ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-relocate-city-id="${esc(c.city_id)}" type="button">${esc(ru ? 'Переехать' : 'Relocate')}</button>`
                  : `<span class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(c.block_reason, ru ? 'Нужна виза' : 'Visa Required'))}</span>`}</td>
            </tr>`).join('')}</tbody>
        </table>
      </div>
    </div>` : ''}
    ${langs.length ? `
    <div class="card" id="language-courses-card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Языковые курсы и уровень CEFR' : 'Language Courses & CEFR Proficiency')}</div>
      <div class="${TW.cardGrid3}">
        ${langs.slice(0, 9).map((lg) => {
          const isActiveLang = Boolean(lg.IsActiveCourse || lg.is_active_course);
          const langBtnCls = btnClass({ variant: isActiveLang ? 'secondary' : 'primary', card: true });
          return `
          <div class="${cx(TW.subCard, isActiveLang && TW.selectedCard)}">
            <div class="${TW.kvRow}"><strong>${esc(resolveText(lg.Name || lg.name || lg.LangID || lg.lang_id, ''))}</strong><span class="${pillClass({ tone: isActiveLang ? 'pos' : '' })}">${esc(lg.CEFR || lg.cefr || 'A0')}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(lg.TuitionText || lg.tuition_text, ''))}</div>
            <button class="${langBtnCls}" data-lang-course="${esc(lg.LangID || lg.lang_id)}" data-lang-stop="${isActiveLang ? '1' : '0'}" type="button">${isActiveLang ? esc(ru ? 'Остановить курс' : 'Stop Course') : esc(ru ? 'Учить язык' : 'Enroll Course')}</button>
          </div>`;
        }).join('')}
      </div>
    </div>` : ''}
    ${isAdult ? `
    <div class="card" id="global-city-search-card">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${TW.cardTitle}">${esc(ru ? 'Поиск по 1 116 городам мира' : 'Global 1,116-City Search & Relocation')}</strong>
        <span class="${pillClass()}">186 ${esc(ru ? 'стран' : 'countries')}</span>
      </div>
      <div class="${TW.formRow}">
        <input id="global-city-search-input" class="${TW.textInput}" data-filter-control="true" type="search" value="${esc(extra.globalCityQuery || '')}" placeholder="${esc(ru ? 'Город или страна (например, Токио, Германия)…' : 'Search city or country (e.g. Tokyo, Germany)…')}">
        <button id="btn-global-city-search" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Найти' : 'Search')}</button>
      </div>
      ${globalCityResults.length ? `
        <div class="${cx(TW.dataTableWrap, TW.dividerTop)}">
          <table class="${TW.dataTable}">
            <thead><tr><th>${esc(ru ? 'Город' : 'City')}</th><th>${esc(ru ? 'Страна' : 'Country')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${globalCityResults.slice(0, 20).map((gc) => `
              <tr>
                <td class="${TW.bold}">${esc(resolveText(gc.name || gc.city_name || gc.id, ''))}</td>
                <td>${esc(resolveText(gc.country_name || gc.country, '') || localizeCountryISO(String(gc.country_iso3 || gc.iso3 || ''), '', state.lang))}</td>
                <td><button class="${btnClass({ card: true })}" data-promote-city="${esc(gc.id || gc.global_city_id || '')}" type="button">${esc(ru ? 'Переехать' : 'Promote & Relocate')}</button></td>
              </tr>`).join('')}</tbody>
          </table>
        </div>` : ''}
    </div>
    <div class="card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Путешествия и штампы в паспорте' : 'Destination Travel & Passport Stamps')}</div>
      <div class="${TW.cardGrid3}">
        ${dests.slice(0, 12).map((d) => `
          <div class="${TW.subCard}">
            <div class="${TW.kvRow}"><span class="${TW.bold}">${esc(resolveText(d.country || d.country_name, '') || localizeCountryISO(String(d.iso3 || ''), '', state.lang))}</span><span class="${pillClass({ tone: d.visited ? 'pos' : '' })}">${d.visited ? esc(ru ? 'Посещено' : 'Visited') : esc(resolveText(d.cost_text, ''))}</span></div>
            <button class="${btnClass({ card: true })}" data-travel-iso="${esc(d.iso3)}" type="button">${esc(ru ? 'Поехать' : 'Travel')}</button>
          </div>`).join('') || emptyState({ iconId: 'i-globe', title: ru ? 'Направления путешествий не загружены' : 'No travel destinations loaded' })}
      </div>
    </div>` : ''}`;

  wrap.querySelectorAll<HTMLElement>('[data-mob-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.mobCmd;
      if (cmd === 'apply_naturalization') void onApply('apply_naturalization', { target_iso3: btn.dataset.mobIso });
      else void onApply('apply_visa', { target_iso3: btn.dataset.mobIso, kind: btn.dataset.mobKind || 'work_skilled' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-relocate-city-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('relocate', { target_city_id: Number(btn.dataset.relocateCityId) });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-lang-course]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      if (btn.dataset.langStop === '1') void onApply('take_language_course', { language_id: '' });
      else void onApply('take_language_course', { language_id: btn.dataset.langCourse });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-travel-iso]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('take_vacation', { mode: 'abroad', target_iso3: btn.dataset.travelIso });
    });
  });
  const gcSearchBtn = wrap.querySelector('#btn-global-city-search');
  if (gcSearchBtn && typeof extra.onSearchGlobalCities === 'function') {
    const searchFn = extra.onSearchGlobalCities as (q: string) => void;
    gcSearchBtn.addEventListener('click', () => {
      const inp = wrap.querySelector<HTMLInputElement>('#global-city-search-input');
      const q = (inp && inp.value) || '';
      searchFn(q.trim());
    });
  }
  wrap.querySelectorAll<HTMLElement>('[data-promote-city]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply && btn.dataset.promoteCity) {
        void onApply('promote_and_relocate', { global_city_id: btn.dataset.promoteCity });
      }
    });
  });
}
