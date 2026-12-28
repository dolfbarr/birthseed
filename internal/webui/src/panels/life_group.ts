/* Life Group Workspace Dispatcher + Benchmarks & Housing Views */

import { state, $, isLightTheme } from '../state.js';
import { formatMoney, formatBigIntMinor, formatAge, esc, renderSkeleton } from '../format.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import { buildGompertzSurvivalSVG } from '../render_viz.js';
import {
  renderProfileIdentityView,
  renderHealthView,
  renderLifestyleView,
} from '../render_profile.js';
import {
  card,
  dataTable,
  gatedActionButton,
  confirmDialog,
  kpi,
  kpiStrip,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  buildAvailabilityMap,
  localizePropertyClass,
  resolveCountryName,
  isCommercialPropertyClass,
  isIncomeOnlyPropertyClass,
  isLandPropertyClass,
  propertyTiersForClass,
  openLabeledFieldsModal,
} from './center_shared.js';
import { openPropertyBuyModal } from './life_edu_property_modals.js';
import { openCareerToolsModal } from './life_career_modals.js';
import { renderLifeCareerSection, renderLifeEducationSection } from './life_career_edu.js';
import { hasNationalRegimeFlag, openPublicHousingQueueModal } from './v500_modals.js';
import type { MoneyLike } from '../types/app.js';
import type { DomainViewsMap, PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

export function renderLifeGroup(
  sub: string,
  views: DomainViewsMap,
  onApply: PanelApplyFn,
  onOpenActions?: ((cmd?: string) => void) | null,
  extraHandlers: ProfileExtraOptions = {},
): void {
  const el = $('life-content');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const vis = ((state.bundle && state.bundle.ui_visibility) || {}) as PanelRecord;
  const age = Number(ov.age_years || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll<HTMLElement>('[data-life-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.lifeSub === sub);
  });
  if (sub === 'profile') {
    renderProfileIdentityView(el, views.identity as PanelViewData | null | undefined, onApply, onOpenActions, {
      typology: views.typology,
      aspiration_pairs: views.aspiration_pairs,
      lang: state.lang,
      darkMode,
      onSaveAspiration: extraHandlers.onSaveAspiration,
      onExportAlbum: extraHandlers.onExportAlbum,
      onOpenIdentity: extraHandlers.onOpenIdentity,
      onOpenLifestyle: extraHandlers.onOpenLifestyle,
    });
    return;
  }
  if (sub === 'health') {
    renderHealthView(el, views.identity as PanelViewData | null | undefined, views.subscriptions as PanelViewData | null | undefined, onApply, { lang: state.lang });
    return;
  }
  if (sub === 'lifestyle') {
    renderLifestyleView(el, views.identity as PanelViewData | null | undefined, views.lifestyle as PanelViewData | null | undefined, views.subscriptions as PanelViewData | null | undefined, onApply, {
      agency_rhythm: views.agency_rhythm,
      sanctuary: views.sanctuary,
      lang: state.lang,
    });
    return;
  }
  const data = views[sub] as PanelViewData | null | undefined;
  if (!data) {
    el.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  if (sub === 'benchmarks') {
    const benchRows = (Array.isArray(data.rows) ? data.rows : []) as PanelRecord[];
    const rows = benchRows.map((r) => `
      <tr>
        <td class="${TW.bold}">${esc(r.label)}</td>
        <td class="${TW.num}">${esc(r.value_text)}</td>
        <td class="${TW.num}">P${Math.round(Number(r.cohort_pct || 0))}</td>
        <td class="${TW.num}">P${Math.round(Number(r.country_pct || 0))}</td>
        <td class="${TW.num}">P${Math.round(Number(r.global_pct || 0))}</td>
        <td class="${TW.accent}">${esc(r.summary_label || '')}</td>
      </tr>`).join('');
    const survSVG = buildGompertzSurvivalSVG(views.survival_curve, state.lang);
    el.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Сравнение со сверстниками' : 'Benchmarks')} · ${esc(resolveCountryName(data.country_iso3))} · ${esc(formatAge((data.age_years as number | string | null | undefined) || 0, state.lang))}</div>
      ${dataTable({
        columns: [
          { label: ru ? 'Показатель' : 'Metric' },
          { label: ru ? 'Значение' : 'Value', num: true },
          { label: ru ? 'Сверстники' : 'Cohort', num: true },
          { label: ru ? 'Страна' : 'Country', num: true },
          { label: ru ? 'Мир' : 'Global', num: true },
          { label: ru ? 'Уровень' : 'Standing' },
        ],
        rowsHtml: rows,
      })}
      ${survSVG}`;
    return;
  }
  const items = (data.items || []) as PanelRecord[];
  const loadWord = ru ? 'Нагрузка' : 'Load';
  if (sub === 'career') {
    renderLifeCareerSection({ el, ru, ov, age, data, items, loadWord, views, onApply });
    return;
  }
  if (sub === 'education') {
    renderLifeEducationSection({ el, ru, ov, age, vis, data, items, views, onApply, extraHandlers });
    return;
  }

  // 5A.4 Housing: Display-First Property & Commute Modals (PT-39 / SYS-02 / UP-72), Homestead Land Gating (UP-73)
  const meta = (data.meta || {}) as PanelRecord;
  const rentOpts = (Array.isArray(meta.rental_options) ? meta.rental_options : []) as PanelRecord[];
  const pqData = (views.property_quote || null) as PanelViewData | null;
  const pqMeta = ((pqData && pqData.meta) || {}) as PanelRecord;
  const sancView = views.sanctuary as PanelViewData | null | undefined;
  const sanc = ((sancView && sancView.meta) || {}) as PanelRecord;
  const sancProps = (Array.isArray(sanc.properties) ? sanc.properties : []) as PanelRecord[];
  const roomOpts = (Array.isArray(sanc.room_options) ? sanc.room_options : []) as PanelRecord[];
  const decorOpts = (Array.isArray(sanc.decor_options) ? sanc.decor_options : []) as PanelRecord[];
  const hs = (sanc.homestead || {}) as PanelRecord;
  const hsOpts = (Array.isArray(sanc.homestead_options) ? sanc.homestead_options : []) as PanelRecord[];
  const altDwell = (Array.isArray(sanc.alt_dwellings) ? sanc.alt_dwellings : []) as PanelRecord[];
  const propRows = items.filter((i) => i.kind === 'property');
  const loanRowsH = items.filter((i) => i.kind === 'loan');
  const coOwnerCands = (Array.isArray(meta.co_owner_candidates) ? meta.co_owner_candidates : []) as PanelRecord[];
  const bizView = views.businesses as PanelViewData | null | undefined;
  const ownedBusinesses = (Array.isArray(bizView && bizView.items)
    ? (bizView && bizView.items)
    : (Array.isArray((state.bundle as unknown as PanelRecord | null)?.businesses)
      ? ((state.bundle as unknown as PanelRecord).businesses as PanelRecord[])
      : [])) as PanelRecord[];
  const hasOwnedLandOrProp = Boolean(hs.active || sancProps.length > 0 || propRows.length > 0);
  const showHomestead = vis.show_homestead === false ? false : hasOwnedLandOrProp;
  const availMapH = buildAvailabilityMap();
  const overcrowdedSlots = Number(meta.overcrowded_slots || 0);

  const isOwnedHousing = meta.mode_id === 'owned';
  let housingCostLbl = ru ? 'Аренда / мес.' : 'Monthly Rent';
  let housingCostVal = String(meta.current_rent_text || '—');
  let housingCostCls: string = TW.warn;
  if (isOwnedHousing) {
    housingCostLbl = ru ? 'Ипотека / мес.' : 'Mortgage / mo';
    const nonZeroMortgages: PanelRecord[] = [];
    let mortSumMinor = 0n;
    let useDisp = false;
    let sampleMp: PanelRecord | null = null;
    for (const ln of loanRowsH) {
      const mp = ln && (ln.monthly_payment as PanelRecord | null | undefined);
      if (!mp) continue;
      const mpDisp = mp.display as PanelRecord | null | undefined;
      const hasDisp = Boolean(mpDisp && (mpDisp.minor_units !== undefined || mpDisp.minor !== undefined));
      const rawMinor = hasDisp && mpDisp
        ? Number(mpDisp.minor_units ?? mpDisp.minor ?? 0)
        : Number(mp.minor_units ?? mp.minor ?? 0);
      if (Number.isFinite(rawMinor) && rawMinor > 0) {
        if (!sampleMp) {
          sampleMp = mp;
          useDisp = hasDisp;
        }
        mortSumMinor += BigInt(Math.round(rawMinor));
        nonZeroMortgages.push(mp);
      }
    }
    if (mortSumMinor > 0n && sampleMp) {
      const sampleDisp = sampleMp.display as PanelRecord | null | undefined;
      housingCostVal = nonZeroMortgages.length === 1 && (sampleMp.formatted || (sampleDisp && sampleDisp.formatted))
        ? formatMoney(sampleMp as MoneyLike)
        : formatBigIntMinor(mortSumMinor, sampleMp as MoneyLike, useDisp).replace(/^\+/, '');
      housingCostCls = TW.warn;
    } else {
      housingCostVal = ru ? 'Выплачена' : 'Paid off';
      housingCostCls = TW.pos;
    }
  }

  const formatFloorArea = (sqm: unknown): string => {
    const n = Number(sqm || 0);
    if (state.units === 'imperial') {
      const sqft = Math.round(n * 10.7639);
      return `${sqft.toLocaleString(ru ? 'ru-RU' : 'en-US')} ${ru ? 'кв. фут.' : 'sq ft'}`;
    }
    return `${Math.round(n)} ${ru ? 'м²' : 'm²'}`;
  };

  const rows = propRows.map((i) => {
    const curRenoLvl = Math.max(0, Math.min(2, Number(i.renovation_level || 0)));
    const nextRenoLvl = Math.min(2, curRenoLvl + 1);
    const maxRenoReached = curRenoLvl >= 2;
    const isIncomeOnly = Boolean(i.is_income_only) || isIncomeOnlyPropertyClass(i.property_class);
    const isCommercial = isCommercialPropertyClass(i.property_class);
    const isLand = isLandPropertyClass(i.property_class);
    const pidStr = String(i.entity_id || '');
    const curRentMult = Number(i.rent_ask_mult || 1.1);
    return `
      <tr>
        <td>${esc(localizePropertyClass(i.property_class, ru))}</td>
        <td class="${TW.bold}">${esc(i.name || i.label)}${i.occupied_by_business_id ? ` <span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Под бизнесом' : 'Business HQ')}</span>` : ''}</td>
        <td>${esc(i.city || '—')} · ${esc(i.use_mode || '—')} · ${Math.round(Number(i.condition || 100))}%</td>
        <td class="${TW.num}">${esc(i.value_text || '—')}</td>
        <td class="${TW.num}">${esc(i.loan_text || '—')}</td>
        <td>
          <div class="${TW.actionRow}">
            ${!isIncomeOnly
              ? `<button class="${btnClass({ card: true })}" data-prop-act="toggle_property_rental" data-prop-id="${esc(pidStr)}" data-prop-primary="${i.is_primary ? '1' : '0'}" data-prop-agency="${i.managed_by_agency ? '1' : '0'}" type="button">${esc(i.is_primary ? (ru ? 'Сдать в аренду' : 'List as Rental') : (ru ? 'Сделать основным' : 'Set Primary'))}</button>`
              : ''}
            ${isCommercial && ownedBusinesses.length > 0
              ? `<button class="${btnClass({ card: true })}" data-prop-assign-biz="${esc(pidStr)}" type="button">${esc(ru ? 'Назначить бизнесу' : 'Assign to Business')}</button>`
              : ''}
            ${isLand
              ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-prop-land-dev="${esc(pidStr)}" type="button">${esc(ru ? 'Застроить участок' : 'Land Dev')}</button>`
              : ''}
            ${!i.is_primary ? `
              <div class="${TW.btnSeg}" role="group" aria-label="${esc(ru ? 'Множитель аренды' : 'Rent Multiplier')}">
                ${([0.85, 1.0, 1.1, 1.2] as const).map((mult) => `<button class="${cx(TW.segBtn, Math.abs(curRentMult - mult) < 0.03 && 'seg-active')}" data-prop-act="set_property_rent" data-prop-id="${esc(pidStr)}" data-rent-mult="${mult}" type="button">${mult.toFixed(mult === 0.85 ? 2 : 1)}x</button>`).join('')}
              </div>
              <button class="${btnClass({ activeToggle: Boolean(i.managed_by_agency), card: true })}" data-prop-agency-toggle="${esc(pidStr)}" data-prop-use="${esc(i.use_mode || (isCommercial ? 'commercial_rental' : 'rental'))}" data-prop-agency="${i.managed_by_agency ? '1' : '0'}" type="button">${esc(i.managed_by_agency ? (ru ? 'Агентство: Вкл' : 'Agency: On') : (ru ? 'Агентство' : 'Agency'))}</button>` : ''}
            ${coOwnerCands.length > 0 ? `<button class="${btnClass({ card: true })}" data-prop-co-own="${esc(pidStr)}" type="button">${esc(ru ? 'Совладение…' : 'Co-Own…')}</button>` : ''}
            <button class="${btnClass({ card: true })}" data-prop-act="repair_property" data-prop-id="${esc(pidStr)}" type="button">${esc(ru ? 'Ремонт' : 'Repair')}</button>
            <button class="${btnClass({ card: true })}" data-prop-act="renovate_property" data-prop-id="${esc(pidStr)}" data-prop-reno-lvl="${curRenoLvl}" ${maxRenoReached ? 'disabled' : ''} type="button">${esc(maxRenoReached ? (ru ? 'Макс. ремонт' : 'Max Renovated') : (ru ? `Реновация (ур. ${nextRenoLvl})` : `Renovate (L${nextRenoLvl})`))}</button>
            <button class="${btnClass({ variant: 'danger', card: true })}" data-prop-act="sell_property" data-prop-id="${esc(pidStr)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>
          </div>
        </td>
      </tr>`;
  }).join('');

  const commuteLabels: Record<string, string> = {
    walk: ru ? 'Пешком' : 'Walk',
    transit: ru ? 'Общественный транспорт' : 'Public Transit',
    car: ru ? 'Автомобиль' : 'Personal Car',
    remote: ru ? 'Удалённо' : 'Remote',
  };
  const curCommute = String(meta.commute_mode || ov.commute_mode || 'transit');
  const leaseLockMonths = Number(meta.lease_lock_months || 0);
  const leaseBadges: string[] = [];
  if (leaseLockMonths > 0) {
    leaseBadges.push(`<span class="${pillClass({ tone: 'warn' })}">${esc(ru ? `Договор ещё ${leaseLockMonths} мес.` : `Lease lock ${leaseLockMonths}m`)}${meta.early_break_fee_text ? ` · ${esc(meta.early_break_fee_text)}` : ''}</span>`);
  }
  if (overcrowdedSlots > 0) {
    leaseBadges.push(`<span class="${pillClass({ tone: 'crit' })}" id="housing-overcrowded-pill">${esc(ru ? `Перенаселение: +${overcrowdedSlots} чел.` : `Overcrowded: +${overcrowdedSlots} slots`)}</span>`);
  }
  const canShelter = meta.mode_id === 'emergency' || meta.mode_id === 'homeless' || Boolean(meta.can_enter_shelter);
  const pubQueueScheme = String(ov.public_housing_queue || '');
  const pubQueueTicks = Number(ov.public_housing_ticks || 0);
  const showPubHousing = age >= 18 && (
    Boolean(pubQueueScheme)
    || hasNationalRegimeFlag(ov, 'sgp_hdb_bto', 'eu_social_housing', 'student_coop')
    || String(ov.country_iso3 || '').toUpperCase() === 'SGP'
    || Boolean(ov.enrolled_study_mode)
    || Boolean(availMapH.get('apply_public_housing_queue'))
  );
  const pubHousingRowHTML = showPubHousing ? `
      <div class="${cx(TW.kvRow, TW.dividerTop)}" id="v500-public-housing-row">
        <span class="${TW.smallNote}">${esc(ru ? 'Очередь на госжильё' : 'Public Housing Queue')}: <strong>${esc(pubQueueScheme ? `${humanizeEnum(pubQueueScheme)} (${pubQueueTicks}${ru ? 'м' : 'm'})` : (ru ? 'Не в очереди' : 'Not Queued'))}</strong></span>
        <button id="btn-public-housing-queue" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Очередь жилья…' : 'Housing Queue…')}</button>
      </div>` : '';
  const leaseSwitcherHTML = age >= 18 ? card({
    id: 'housing-lease-switcher',
    title: esc(ru ? 'Аренда, транспорт и социальная поддержка' : 'Lease, Commute & Safety Net'),
    badgeHtml: leaseBadges.length ? `<div class="${TW.chipRow}">${leaseBadges.join('')}</div>` : '',
    bodyHtml: `
      <div class="${TW.actionRow}">
        ${meta.has_owned_local_home && meta.mode_id !== 'owned' ? `<button class="${btnClass({ variant: 'primary' })}" id="btn-move-owned-home" data-lease-mode="owned" data-lease-tier="" type="button">${esc(ru ? 'Переехать в своё жильё' : 'Move into Owned Home')}</button>` : ''}
        ${meta.has_living_local_parent ? `<button class="${btnClass({ activeToggle: meta.mode_id === 'parents' })}" data-lease-mode="parents" data-lease-tier="" ${meta.mode_id === 'parents' ? 'disabled' : ''} type="button">${esc(ru ? 'Жить с родителями' : 'Live with Parents')}</button>` : ''}
        <button class="${btnClass({ activeToggle: meta.mode_id === 'roommates' })}" data-lease-mode="roommates" data-lease-tier="studio" ${meta.mode_id === 'roommates' ? 'disabled' : ''} type="button">${esc(ru ? 'Снять комнату / соседи' : 'Roommates')}</button>
        ${meta.can_family_shelter ? `<button class="${btnClass()}" data-housing-cmd="request_family_shelter" type="button">${esc(ru ? 'Приют у родных' : 'Request Family Shelter')}</button>` : ''}
        ${meta.can_apply_basic_aid ? gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Социальная помощь' : 'Apply Basic Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_welfare"' }) : ''}
        ${gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Пособие по безработице' : 'Unemployment Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_unemployment"' })}
        ${gatedActionButton({ cmd: 'day_labor', label: ru ? 'Подённая работа' : 'Day Labor', availabilityMap: availMapH, attrs: 'data-housing-cmd="day_labor"' })}
        ${canShelter ? gatedActionButton({ cmd: 'enter_shelter', label: ru ? 'Муниципальный приют' : 'Public Shelter', availabilityMap: availMapH, attrs: 'data-housing-cmd="enter_shelter"' }) : ''}
        ${canShelter ? gatedActionButton({ cmd: 'enter_shelter', label: ru ? 'Переходное жильё' : 'Transitional Housing', availabilityMap: availMapH, attrs: 'data-housing-cmd="enter_shelter_transitional"' }) : ''}
      </div>
      <div class="${cx(TW.kvRow, TW.dividerTop)}">
        <span class="${TW.smallNote}">${esc(ru ? 'Способ дороги на работу' : 'Commute Mode')}: <strong>${esc(commuteLabels[curCommute] || humanizeEnum(curCommute))}</strong></span>
        <button id="btn-open-commute-modal" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Изменить дорогу' : 'Change Commute')}</button>
      </div>
      ${pubHousingRowHTML}
      ${rentOpts.length ? `
      <div class="${cx(TW.cardGrid3, TW.dividerTop)}">
        ${rentOpts.map((ro) => {
          const isCur = meta.mode_id === 'rent' && meta.tier_id === ro.tier;
          return `
            <div class="${cx(TW.subCard, isCur && TW.selectedCard)}">
              <div class="${TW.kvRow}"><strong>${esc(ro.label)}</strong><span class="${cx(TW.num, TW.bold)}">${esc(ro.monthly_rent_text)}</span></div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(formatFloorArea(ro.area_sqm || 0))} · ${esc(ru ? 'Залог' : 'Deposit')} ${esc(ro.deposit_text || '—')}</div>
              <button class="${btnClass({ activeToggle: isCur, card: true })}" data-lease-mode="rent" data-lease-tier="${esc(ro.tier)}" ${isCur ? 'disabled' : ''} type="button">${isCur ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Арендовать' : 'Sign Lease')}</button>
            </div>`;
        }).join('')}
      </div>` : ''}`,
  }) : '';

  const propertyAcquisitionCard = age >= 18 ? `
    <div class="card" id="property-acquisition-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${icon('home', TW.icoXs)} ${esc(ru ? 'Покупка недвижимости и самострой' : 'Property Purchase, Mortgage & Self-Build')}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">${pqMeta.purchase_price_text ? `${esc(ru ? 'Ориентир рынка' : 'Market Benchmark')}: ${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% ${esc(ru ? 'годовых' : 'APR')}` : esc(ru ? 'Рассчитайте ипотеку или покупку за наличные в отдельном окне.' : 'Calculate down payments, APR, and cash purchase options in a focused modal.')}</div>
        </div>
        <div class="${TW.actionRow}">
          <button id="btn-open-property-buy" class="${btnClass({ variant: 'primary', card: true })}" type="button">${icon('home', TW.icoXs)} ${esc(ru ? 'Купить недвижимость / Ипотека' : 'Buy Property / Mortgage')}</button>
          ${meta.self_build_active
            ? `<button class="${btnClass({ card: true })}" data-housing-cmd="advance_self_build_stage" type="button">${esc(ru ? 'Продвинуть этап стройки' : 'Advance Self-Build Stage')}</button>`
            : (hasOwnedLandOrProp ? gatedActionButton({ cmd: 'start_self_build', label: ru ? 'Начать самострой' : 'Start Self-Build', availabilityMap: availMapH, attrs: 'data-housing-cmd="start_self_build"' }) : '')}
        </div>
      </div>
    </div>` : '';

  const sanctuaryHTML = `
    ${altDwell.length ? `<div class="card" id="sanctuary-housing-card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Альтернативное и кочевое жильё' : 'Alternative & Nomadic Dwellings')}</div>
      <div class="${TW.cardGrid2}">
        ${altDwell.map((ad) => `
          <div class="${cx(TW.subCard, Boolean(ad.current) && TW.selectedCard)}">
            <div class="${TW.kvRow}"><strong>${esc(ad.label)}</strong><span class="${pillClass()}">${esc(ad.cost_text)}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ad.desc)}</div>
            <div class="${TW.actionRow}">
              <button class="${btnClass({ activeToggle: Boolean(ad.current), card: true })}" data-alt-dwelling="${esc(ad.mode)}" ${ad.current || age < 18 ? 'disabled' : ''} type="button">${ad.current ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Переехать' : 'Switch')}</button>
              ${!ad.current && age >= 18 ? `<button class="${btnClass({ card: true })}" data-alt-dwelling-custom="${esc(ad.mode)}" type="button">${esc(ru ? 'С названием…' : 'Custom Name…')}</button>` : ''}
            </div>
          </div>`).join('')}
      </div>
    </div>` : ''}
    ${sancProps.length ? `
    <div class="card" id="sanctuary-rooms-card">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Комнаты-убежища и стиль интерьера' : 'Sanctuary Rooms & Interior Decor')}</div>
      ${sancProps.map((pr) => {
        const prRooms = Array.isArray(pr.rooms) ? (pr.rooms as unknown[]) : [];
        const prRoomLabels = Array.isArray(pr.room_labels) ? (pr.room_labels as unknown[]) : [];
        return `
        <div class="${TW.subCard}">
          <div class="${TW.kvRow}"><strong>${esc(pr.name)}</strong><span class="${pillClass()}">${prRooms.length}/${Number(pr.max_rooms || 1)} ${esc(ru ? 'комн.' : 'rooms')} · ${esc(pr.decor_label || '—')}</span></div>
          <div class="${TW.chipRow}">${prRoomLabels.map((rl) => `<span class="${pillClass({ tone: 'pos' })}">${esc(rl)}</span>`).join('') || `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Комнаты ещё не обустроены' : 'No custom rooms yet')}</span>`}</div>
          <div class="${cx(TW.actionRow, TW.dividerTop)}">
            ${roomOpts.filter((ro) => !prRooms.includes(ro.kind)).slice(0, 4).map((ro) => `<button class="${btnClass({ card: true })}" data-reno-prop="${esc(pr.property_id)}" data-reno-room="${esc(ro.kind)}" type="button">+ ${esc(ro.name)} · ${esc(ro.cost_text)}</button>`).join('')}
          </div>
          <div class="${TW.actionRow}">
            ${decorOpts.map((dc) => `<button class="${btnClass({ activeToggle: pr.decor_style === dc.style, card: true })}" data-decor-prop="${esc(pr.property_id)}" data-decor-style="${esc(dc.style)}" type="button">${esc(dc.name)}</button>`).join('')}
          </div>
        </div>`;
      }).join('')}
    </div>` : ''}
    ${showHomestead ? card({
      id: 'sanctuary-homestead-card',
      title: esc(ru ? 'Подворье, сад, виноградник и приют' : 'Homesteading, Smallholding & Sanctuary'),
      badgeHtml: hs.active ? `<span class="${pillClass({ tone: 'pos' })}">${esc(hs.name)} · -${Number(hs.grocery_offset_pct || 0)}% ${esc(ru ? 'прод.' : 'groceries')}</span>` : '',
      bodyHtml: hs.active
        ? `<div class="${TW.kvRow}"><span>${esc(ru ? 'Почва' : 'Soil')}: ${Math.round(Number(hs.soil_health || 0))}% · ${esc(ru ? 'Урожаев' : 'Harvests')}: ${Number(hs.total_harvests || 0)}${hs.lifetime_market_text ? ` · ${esc(hs.lifetime_market_text)}` : ''}</span><button class="${btnClass({ variant: 'primary', card: true })}" data-tend-homestead="1" type="button">${esc(ru ? 'Ухаживать в сезон' : 'Tend Homestead')}</button></div>`
        : sancProps.length
          ? `<div class="${TW.actionRow}">${hsOpts.map((ho) => `<button class="${btnClass()}" data-est-hs-prop="${esc(sancProps[0].property_id)}" data-est-hs-kind="${esc(ho.kind)}" type="button">${esc(ho.name)} · ${esc(ho.cost_text)}</button>`).join('')}</div>`
          : '',
    }) : ''}`;

  el.innerHTML = `
    ${kpiStrip([
      kpi({ label: ru ? 'Тип жилья' : 'Housing Mode', value: String(meta.housing_mode || '—'), isText: true }),
      kpi({ label: ru ? 'Уровень' : 'Residence Tier', value: String(meta.tier || '—'), isText: true }),
      kpi({ label: housingCostLbl, value: housingCostVal, tone: housingCostCls === TW.pos ? 'pos' : 'warn' }),
      kpi({ label: ru ? 'Недвижимость' : 'Owned Properties', value: String(Number(meta.owned_count || 0)), tone: 'pos' }),
    ], { cols: 4 })}
    ${leaseSwitcherHTML}
    ${propertyAcquisitionCard}
    ${propRows.length ? card({
      bodyHtml: `
      <div class="${TW.sectionTitle}">${esc(ru ? 'Недвижимость' : 'Owned Real Estate')}</div>
      ${dataTable({
        columns: [
          { label: ru ? 'Тип' : 'Type' },
          { label: ru ? 'Объект' : 'Property' },
          { label: ru ? 'Детали' : 'Details' },
          { label: ru ? 'Стоимость' : 'Value', num: true },
          { label: ru ? 'Ипотечный долг' : 'Mortgage Debt', num: true },
          { label: ru ? 'Действия' : 'Actions' },
        ],
        rowsHtml: rows,
      })}`,
    }) : ''}
    ${sanctuaryHTML}`;

  const openBuyBtn = el.querySelector('#btn-open-property-buy');
  if (openBuyBtn) {
    openBuyBtn.addEventListener('click', () => openPropertyBuyModal(meta, pqData, onApply, extraHandlers.onRefreshPropertyQuote));
  }
  const openCommuteBtn = el.querySelector('#btn-open-commute-modal');
  if (openCommuteBtn) {
    openCommuteBtn.addEventListener('click', () => openCareerToolsModal('commute', { commuteMode: curCommute }, onApply));
  }
  const openPubHousingBtn = el.querySelector('#btn-public-housing-queue');
  if (openPubHousingBtn && onApply) {
    openPubHousingBtn.addEventListener('click', () => openPublicHousingQueueModal(ov, ru, onApply));
  }
  if (onApply) {
    el.querySelectorAll<HTMLElement>('[data-lease-mode]').forEach((btn) => btn.addEventListener('click', () => {
      const payload: PanelRecord = { mode: btn.dataset.leaseMode };
      if (btn.dataset.leaseTier) payload.tier = btn.dataset.leaseTier;
      void onApply('change_housing', payload);
    }));
    el.querySelectorAll<HTMLElement>('[data-housing-cmd]').forEach((btn) => btn.addEventListener('click', () => {
      const cmd = btn.dataset.housingCmd || '';
      if (cmd === 'apply_welfare') void onApply('apply_welfare', { program: 'basic_aid' });
      else if (cmd === 'apply_unemployment') void onApply('apply_welfare', { program: 'unemployment' });
      else if (cmd === 'enter_shelter') void onApply('enter_shelter', { target_stage: 'public_shelter' });
      else if (cmd === 'enter_shelter_transitional') void onApply('enter_shelter', { target_stage: 'transitional_housing' });
      else if (cmd) void onApply(cmd, {});
    }));
    el.querySelectorAll<HTMLElement>('[data-prop-agency-toggle]').forEach((btn) => btn.addEventListener('click', () => {
      const pid = Number(btn.dataset.propAgencyToggle);
      const managed = btn.dataset.propAgency === '1';
      void onApply('toggle_property_rental', {
        property_id: pid,
        is_primary: false,
        use_mode: btn.dataset.propUse || 'rental',
        managed_by_agency: !managed,
      });
    }));
    el.querySelectorAll<HTMLElement>('[data-prop-assign-biz]').forEach((btn) => btn.addEventListener('click', () => {
      const pid = Number(btn.dataset.propAssignBiz);
      const firstBizId = Number((ownedBusinesses[0] && ownedBusinesses[0].entity_id) || 0);
      const opened = openLabeledFieldsModal({
        id: 'dlg-prop-assign-biz',
        title: ru ? 'Назначить помещение бизнесу' : 'Assign Premises to Business',
        bodyHtml: `<label class="${TW.fieldLabel}" for="prop-assign-biz-sel"><span>${esc(ru ? 'Компания' : 'Business')}</span>
          <select id="prop-assign-biz-sel" class="${TW.selectInput}">
            ${ownedBusinesses.map((b) => `<option value="${esc(b.entity_id)}">${esc(b.name || `#${b.entity_id}`)}</option>`).join('')}
          </select></label>`,
        confirmLabel: ru ? 'Назначить' : 'Assign',
        cmd: 'assign_business_premises',
        buildPayload: (body) => {
          const sel = body.querySelector<HTMLSelectElement>('#prop-assign-biz-sel');
          return { business_id: Number((sel && sel.value) || firstBizId), property_id: pid };
        },
        onApply,
      });
      if (!opened && firstBizId > 0) void onApply('assign_business_premises', { business_id: firstBizId, property_id: pid });
    }));
    el.querySelectorAll<HTMLElement>('[data-prop-land-dev]').forEach((btn) => btn.addEventListener('click', () => {
      const pid = Number(btn.dataset.propLandDev);
      const devClasses: [string, string][] = [
        ['residential', ru ? 'Жилая' : 'Residential'],
        ['residential_multifamily', ru ? 'Доходный дом' : 'Multifamily'],
        ['commercial_retail', ru ? 'Торговая площадь' : 'Commercial Retail'],
        ['commercial_office', ru ? 'Офисный блок' : 'Commercial Office'],
        ['commercial_warehouse', ru ? 'Складской терминал' : 'Warehouse'],
      ];
      const initTiers = propertyTiersForClass('residential', ru);
      const opened = openLabeledFieldsModal({
        id: 'dlg-land-dev',
        title: ru ? 'Застройка земельного участка' : 'Land Development Project',
        bodyHtml: `
          <label class="${TW.fieldLabel}" for="land-dev-class"><span>${esc(ru ? 'Целевой класс' : 'Target Class')}</span>
            <select id="land-dev-class" class="${TW.selectInput}">${devClasses.map(([id, l]) => `<option value="${id}">${esc(l)}</option>`).join('')}</select>
          </label>
          <label class="${TW.fieldLabel}" for="land-dev-tier"><span>${esc(ru ? 'Тип / Класс' : 'Target Tier')}</span>
            <select id="land-dev-tier" class="${TW.selectInput}">${initTiers.map(([id, l]) => `<option value="${id}">${esc(l)}</option>`).join('')}</select>
          </label>
          <label class="${TW.schemaFieldInline}"><input id="land-dev-loan" type="checkbox"> <span>${esc(ru ? 'Использовать строительный кредит' : 'Use Construction Loan')}</span></label>`,
        confirmLabel: ru ? 'Начать застройку' : 'Start Development',
        onBind: (body) => {
          const clsSel = body.querySelector<HTMLSelectElement>('#land-dev-class');
          const tierSel = body.querySelector<HTMLSelectElement>('#land-dev-tier');
          if (clsSel && tierSel) {
            clsSel.addEventListener('change', () => {
              const nextTiers = propertyTiersForClass(clsSel.value, ru);
              tierSel.innerHTML = nextTiers.map(([id, l]) => `<option value="${id}">${esc(l)}</option>`).join('');
            });
          }
        },
        cmd: 'modern:cmd:start_land_development',
        buildPayload: (body) => {
          const clsSel = body.querySelector<HTMLSelectElement>('#land-dev-class');
          const tierSel = body.querySelector<HTMLSelectElement>('#land-dev-tier');
          const loanChk = body.querySelector<HTMLInputElement>('#land-dev-loan');
          return {
            property_id: pid,
            target_class: (clsSel && clsSel.value) || 'residential',
            target_tier: (tierSel && tierSel.value) || 'family_home',
            use_construction_loan: Boolean(loanChk && loanChk.checked),
          };
        },
        onApply,
      });
      if (!opened) void onApply('modern:cmd:start_land_development', { property_id: pid, target_class: 'residential', target_tier: 'family_home', use_construction_loan: false });
    }));
    el.querySelectorAll<HTMLElement>('[data-prop-co-own]').forEach((btn) => btn.addEventListener('click', () => {
      const pid = Number(btn.dataset.propCoOwn);
      const firstCandId = Number((coOwnerCands[0] && coOwnerCands[0].entity_id) || 0);
      const opened = openLabeledFieldsModal({
        id: 'dlg-co-own-prop',
        title: ru ? 'Оформить совладение' : 'Co-Own Property',
        bodyHtml: `
          <label class="${TW.fieldLabel}" for="co-own-person"><span>${esc(ru ? 'Совладелец' : 'Co-Owner')}</span>
            <select id="co-own-person" class="${TW.selectInput}">
              ${coOwnerCands.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name)}${c.relation ? ` · ${esc(c.relation)}` : ''}</option>`).join('')}
            </select>
          </label>
          <label class="${TW.fieldLabel}" for="co-own-share"><span>${esc(ru ? 'Доля совладельца' : 'Co-Owner Share')}: <strong id="co-own-share-val">50%</strong></span>
            <input id="co-own-share" class="w-full" type="range" min="1000" max="9000" step="500" value="5000">
          </label>`,
        confirmLabel: ru ? 'Оформить' : 'Confirm Co-Ownership',
        onBind: (body) => {
          const rng = body.querySelector<HTMLInputElement>('#co-own-share');
          const lbl = body.querySelector('#co-own-share-val');
          if (rng && lbl) rng.addEventListener('input', () => { lbl.textContent = `${Math.round(Number(rng.value || 5000) / 100)}%`; });
        },
        cmd: 'co_own_property',
        buildPayload: (body) => {
          const pSel = body.querySelector<HTMLSelectElement>('#co-own-person');
          const rng = body.querySelector<HTMLInputElement>('#co-own-share');
          return {
            property_id: pid,
            co_owner_id: Number((pSel && pSel.value) || firstCandId),
            share_bps: Number((rng && rng.value) || 5000),
          };
        },
        onApply,
      });
      if (!opened && firstCandId > 0) void onApply('co_own_property', { property_id: pid, co_owner_id: firstCandId, share_bps: 5000 });
    }));
    el.querySelectorAll<HTMLElement>('[data-prop-act]').forEach((btn) => btn.addEventListener('click', async () => {
      const act = btn.dataset.propAct || '';
      const pid = Number(btn.dataset.propId);
      if (act === 'renovate_property') {
        const curLvl = Number(btn.dataset.propRenoLvl || 0);
        const targetLvl = Math.min(2, Math.max(1, curLvl + 1));
        void onApply(act, { property_id: pid, target_level: targetLvl });
      } else if (act === 'set_property_rent') {
        const rent_ask_mult = Number(btn.dataset.rentMult || 1.1);
        void onApply('set_property_rent', { property_id: pid, rent_ask_mult });
      } else if (act === 'toggle_property_rental') {
        const isPrimary = btn.dataset.propPrimary === '1';
        const managed = btn.dataset.propAgency === '1';
        void onApply(act, {
          property_id: pid,
          is_primary: !isPrimary,
          use_mode: isPrimary ? 'rental' : 'primary',
          managed_by_agency: managed,
        });
      } else if (act === 'sell_property') {
        const ok = await confirmDialog({
          title: ru ? 'Продать недвижимость?' : 'Sell Property?',
          message: ru ? 'Объект будет продан по рыночной цене за вычетом остатка ипотеки и комиссии.' : 'This property will be sold at market value, settling any attached mortgage balance.',
          confirmLabel: ru ? 'Продать' : 'Sell Property',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) void onApply(act, { property_id: pid });
      } else if (act) {
        void onApply(act, { property_id: pid });
      }
    }));
    el.querySelectorAll<HTMLElement>('[data-alt-dwelling]').forEach((btn) => btn.addEventListener('click', () => {
      const mode = btn.dataset.altDwelling || '';
      void onApply('switch_alternative_dwelling', { mode });
    }));
    el.querySelectorAll<HTMLElement>('[data-alt-dwelling-custom]').forEach((btn) => btn.addEventListener('click', () => {
      const mode = btn.dataset.altDwellingCustom || '';
      const opened = openLabeledFieldsModal({
        id: 'dlg-alt-dwelling',
        title: ru ? 'Альтернативное жильё' : 'Switch Alternative Dwelling',
        bodyHtml: `<label class="${TW.fieldLabel}" for="alt-dwelling-name-input"><span>${esc(ru ? 'Название (необязательно)' : 'Custom Dwelling Name (optional)')}</span>
          <input id="alt-dwelling-name-input" class="${TW.textInput}" type="text" maxlength="40" placeholder="${esc(ru ? 'Например, Странник…' : 'e.g. Wanderer…')}"></label>`,
        confirmLabel: ru ? 'Переехать' : 'Switch Dwelling',
        cmd: 'switch_alternative_dwelling',
        buildPayload: (body) => {
          const nameInp = body.querySelector<HTMLInputElement>('#alt-dwelling-name-input');
          const customName = (nameInp && nameInp.value.trim()) || '';
          const payload: PanelRecord = { mode };
          if (customName) payload.name = customName;
          return payload;
        },
        onApply,
      });
      if (!opened) void onApply('switch_alternative_dwelling', { mode });
    }));
    el.querySelectorAll<HTMLElement>('[data-reno-prop]').forEach((btn) => btn.addEventListener('click', () => void onApply('renovate_property_room', { property_id: Number(btn.dataset.renoProp), room_kind: btn.dataset.renoRoom })));
    el.querySelectorAll<HTMLElement>('[data-decor-prop]').forEach((btn) => btn.addEventListener('click', () => void onApply('set_property_decor', { property_id: Number(btn.dataset.decorProp), decor_style: btn.dataset.decorStyle })));
    el.querySelectorAll<HTMLElement>('[data-est-hs-prop]').forEach((btn) => btn.addEventListener('click', () => {
      const kind = btn.dataset.estHsKind || '';
      if (sancProps.length > 1) {
        const opened = openLabeledFieldsModal({
          id: 'dlg-homestead-prop',
          title: ru ? 'Выбрать участок для подворья' : 'Select Property for Homestead',
          bodyHtml: `<label class="${TW.fieldLabel}" for="hs-prop-modal-sel"><span>${esc(ru ? 'Объект недвижимости' : 'Property')}</span>
            <select id="hs-prop-modal-sel" class="${TW.selectInput}">
              ${sancProps.map((sp) => `<option value="${esc(sp.property_id)}">${esc(sp.name || `#${sp.property_id}`)}</option>`).join('')}
            </select></label>`,
          confirmLabel: ru ? 'Основать подворье' : 'Establish Homestead',
          cmd: 'establish_homestead',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#hs-prop-modal-sel');
            return { property_id: Number((sel && sel.value) || btn.dataset.estHsProp), kind };
          },
          onApply,
        });
        if (opened) return;
      }
      void onApply('establish_homestead', { property_id: Number(btn.dataset.estHsProp), kind });
    }));
    el.querySelectorAll('[data-tend-homestead]').forEach((btn) => btn.addEventListener('click', () => void onApply('tend_homestead', {})));
  }
}
