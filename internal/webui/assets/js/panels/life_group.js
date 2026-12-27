/* Life Group Workspace Dispatcher + Benchmarks & Housing Views */

import { state, $, isLightTheme } from '../state.js';
import { formatMoney, formatBigIntMinor, formatAge, formatMonths, esc, renderSkeleton } from '../format.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import { buildGompertzSurvivalSVG, buildVillageDioramaSVG } from '../render_viz.js';
import {
  renderProfileIdentityView,
  renderHealthView,
  renderLifestyleView,
} from '../render_profile.js';
import {
  gatedActionButton,
  confirmDialog,
  infoPopover,
} from '../ui_kit.js';
import {
  buildAvailabilityMap,
  localizePropertyClass,
  resolveCountryName,
} from './center_shared.js';
import { openPropertyBuyModal } from './life_edu_property_modals.js';
import { openCareerToolsModal } from './life_career_modals.js';
import { renderLifeCareerSection, renderLifeEducationSection } from './life_career_edu.js';

export function renderLifeGroup(sub, views, onApply, onOpenActions, extraHandlers = {}) {
  const el = $('life-content');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const age = Number(ov.age_years || 0);
  const darkMode = !isLightTheme(state.theme);

  document.querySelectorAll('[data-life-sub]').forEach((b) => {
    b.classList.toggle('active', b.dataset.lifeSub === sub);
  });
  if (sub === 'profile') {
    renderProfileIdentityView(el, views.identity, onApply, onOpenActions, {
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
    renderHealthView(el, views.identity, views.subscriptions, onApply, { lang: state.lang });
    return;
  }
  if (sub === 'lifestyle') {
    renderLifestyleView(el, views.identity, views.lifestyle, views.subscriptions, onApply, {
      agency_rhythm: views.agency_rhythm,
      sanctuary: views.sanctuary,
      lang: state.lang,
    });
    return;
  }
  const data = views[sub];
  if (!data) {
    el.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  if (sub === 'benchmarks') {
    const rows = (data.rows || []).map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td class="num">${esc(r.value_text)}</td>
        <td class="num">P${Math.round(r.cohort_pct || 0)}</td>
        <td class="num">P${Math.round(r.country_pct || 0)}</td>
        <td class="num">P${Math.round(r.global_pct || 0)}</td>
        <td class="accent">${esc(r.summary_label || '')}</td>
      </tr>`).join('');
    const survSVG = buildGompertzSurvivalSVG(views.survival_curve, state.lang);
    el.innerHTML = `<div class="muted small-note">${esc(ru ? 'Сравнение со сверстниками' : 'Benchmarks')} · ${esc(resolveCountryName(data.country_iso3))} · ${esc(formatAge(data.age_years || 0, state.lang))}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="num">${esc(ru ? 'Значение' : 'Value')}</th><th class="num">${esc(ru ? 'Сверстники' : 'Cohort')}</th><th class="num">${esc(ru ? 'Страна' : 'Country')}</th><th class="num">${esc(ru ? 'Мир' : 'Global')}</th><th>${esc(ru ? 'Уровень' : 'Standing')}</th></tr></thead><tbody>${rows}</tbody></table></div>
      ${survSVG}`;
    return;
  }
  const items = data.items || [];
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
  const meta = data.meta || {};
  const rentOpts = Array.isArray(meta.rental_options) ? meta.rental_options : [];
  const pqData = views.property_quote || null;
  const pqMeta = (pqData && pqData.meta) || {};
  const sanc = (views.sanctuary && views.sanctuary.meta) || {};
  const sancProps = Array.isArray(sanc.properties) ? sanc.properties : [];
  const roomOpts = Array.isArray(sanc.room_options) ? sanc.room_options : [];
  const decorOpts = Array.isArray(sanc.decor_options) ? sanc.decor_options : [];
  const hs = sanc.homestead || {};
  const hsOpts = Array.isArray(sanc.homestead_options) ? sanc.homestead_options : [];
  const altDwell = Array.isArray(sanc.alt_dwellings) ? sanc.alt_dwellings : [];
  const propRows = items.filter((i) => i.kind === 'property');
  const loanRowsH = items.filter((i) => i.kind === 'loan');
  const hasOwnedLandOrProp = Boolean(hs.active || sancProps.length > 0 || propRows.length > 0);
  const showHomestead = vis.show_homestead === false ? false : hasOwnedLandOrProp;
  const availMapH = buildAvailabilityMap();

  const isOwnedHousing = meta.mode_id === 'owned';
  let housingCostLbl = ru ? 'Аренда / мес.' : 'Monthly Rent';
  let housingCostVal = meta.current_rent_text || '—';
  let housingCostCls = 'warn';
  if (isOwnedHousing) {
    housingCostLbl = ru ? 'Ипотека / мес.' : 'Mortgage / mo';
    const nonZeroMortgages = [];
    let mortSumMinor = 0n;
    let useDisp = false;
    let sampleMp = null;
    for (const ln of loanRowsH) {
      const mp = ln && ln.monthly_payment;
      if (!mp) continue;
      const hasDisp = Boolean(mp.display && (mp.display.minor_units !== undefined || mp.display.minor !== undefined));
      const rawMinor = hasDisp
        ? Number(mp.display.minor_units ?? mp.display.minor ?? 0)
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
      housingCostVal = nonZeroMortgages.length === 1 && (sampleMp.formatted || (sampleMp.display && sampleMp.display.formatted))
        ? formatMoney(sampleMp)
        : formatBigIntMinor(mortSumMinor, sampleMp, useDisp).replace(/^\+/, '');
      housingCostCls = 'warn';
    } else {
      housingCostVal = ru ? 'Выплачена' : 'Paid off';
      housingCostCls = 'pos';
    }
  }

  const formatFloorArea = (sqm) => {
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
    return `
      <tr>
        <td>${esc(localizePropertyClass(i.property_class, ru))}</td>
        <td class="bold">${esc(i.name || i.label)}</td>
        <td>${esc(i.city || '—')} · ${esc(i.use_mode || '—')} · ${Math.round(i.condition || 100)}%</td>
        <td class="num">${esc(i.value_text || '—')}</td>
        <td class="num">${esc(i.loan_text || '—')}</td>
        <td>
          <div class="action-row">
            <button class="cmd-btn" data-prop-act="toggle_property_rental" data-prop-id="${esc(i.entity_id)}" data-prop-primary="${i.is_primary ? '1' : '0'}" data-prop-agency="${i.managed_by_agency ? '1' : '0'}" type="button">${esc(i.is_primary ? (ru ? 'Сдать в аренду' : 'List as Rental') : (ru ? 'Сделать основным' : 'Set Primary'))}</button>
            ${!i.is_primary ? `<button class="cmd-btn" data-prop-act="set_property_rent" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Аренда +10%' : 'Set Rent 1.1x')}</button>` : ''}
            <button class="cmd-btn" data-prop-act="repair_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Ремонт' : 'Repair')}</button>
            <button class="cmd-btn" data-prop-act="renovate_property" data-prop-id="${esc(i.entity_id)}" data-prop-reno-lvl="${curRenoLvl}" ${maxRenoReached ? 'disabled' : ''} type="button">${esc(maxRenoReached ? (ru ? 'Макс. ремонт' : 'Max Renovated') : (ru ? `Реновация (ур. ${nextRenoLvl})` : `Renovate (L${nextRenoLvl})`))}</button>
            <button class="cmd-btn cmd-danger" data-prop-act="sell_property" data-prop-id="${esc(i.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>
          </div>
        </td>
      </tr>`;
  }).join('');

  const commuteLabels = {
    walk: ru ? 'Пешком' : 'Walk',
    transit: ru ? 'Общественный транспорт' : 'Public Transit',
    car: ru ? 'Автомобиль' : 'Personal Car',
    remote: ru ? 'Удалённо' : 'Remote',
  };
  const curCommute = meta.commute_mode || (state.bundle && state.bundle.overview && state.bundle.overview.commute_mode) || 'transit';
  const leaseSwitcherHTML = age >= 18 ? `
    <div class="card" id="housing-lease-switcher">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Аренда, транспорт и социальная поддержка' : 'Lease, Commute & Safety Net')}</strong>
        ${meta.lease_lock_months > 0 ? `<span class="pill warn">${esc(ru ? `Договор ещё ${meta.lease_lock_months} мес.` : `Lease lock ${meta.lease_lock_months}m`)}${meta.early_break_fee_text ? ` · ${esc(meta.early_break_fee_text)}` : ''}</span>` : ''}
      </div>
      <div class="action-row">
        ${meta.has_living_local_parent ? `<button class="cmd-btn ${meta.mode_id === 'parents' ? 'active-toggle' : ''}" data-lease-mode="parents" data-lease-tier="" ${meta.mode_id === 'parents' ? 'disabled' : ''} type="button">${esc(ru ? 'Жить с родителями' : 'Live with Parents')}</button>` : ''}
        <button class="cmd-btn ${meta.mode_id === 'roommates' ? 'active-toggle' : ''}" data-lease-mode="roommates" data-lease-tier="studio" ${meta.mode_id === 'roommates' ? 'disabled' : ''} type="button">${esc(ru ? 'Снять комнату / соседи' : 'Roommates')}</button>
        ${meta.can_family_shelter ? `<button class="cmd-btn" data-housing-cmd="request_family_shelter" type="button">${esc(ru ? 'Приют у родных' : 'Request Family Shelter')}</button>` : ''}
        ${meta.can_apply_basic_aid ? gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Социальная помощь' : 'Apply Basic Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_welfare"' }) : ''}
        ${gatedActionButton({ cmd: 'apply_welfare', label: ru ? 'Пособие по безработице' : 'Unemployment Aid', availabilityMap: availMapH, attrs: 'data-housing-cmd="apply_unemployment"' })}
        ${gatedActionButton({ cmd: 'day_labor', label: ru ? 'Подённая работа' : 'Day Labor', availabilityMap: availMapH, attrs: 'data-housing-cmd="day_labor"' })}
        ${(meta.mode_id === 'homeless' || meta.can_enter_shelter) ? gatedActionButton({ cmd: 'enter_shelter', label: ru ? 'Муниципальный приют' : 'Enter Shelter', availabilityMap: availMapH, attrs: 'data-housing-cmd="enter_shelter"' }) : ''}
      </div>
      <div class="kv-row divider-top">
        <span class="small-note">${esc(ru ? 'Способ дороги на работу' : 'Commute Mode')}: <strong>${esc(commuteLabels[curCommute] || humanizeEnum(curCommute))}</strong></span>
        <button id="btn-open-commute-modal" class="cmd-btn" type="button">${esc(ru ? 'Изменить дорогу' : 'Change Commute')}</button>
      </div>
      ${rentOpts.length ? `
      <div class="card-grid-3 divider-top">
        ${rentOpts.map((ro) => {
          const isCur = meta.mode_id === 'rent' && meta.tier_id === ro.tier;
          return `
            <div class="sub-card ${isCur ? 'selected-card' : ''}">
              <div class="kv-row"><strong>${esc(ro.label)}</strong><span class="num bold">${esc(ro.monthly_rent_text)}</span></div>
              <div class="muted small-note">${esc(formatFloorArea(ro.area_sqm || 0))} · ${esc(ru ? 'Залог' : 'Deposit')} ${esc(ro.deposit_text || '—')}</div>
              <button class="cmd-btn ${isCur ? 'active-toggle' : ''}" data-lease-mode="rent" data-lease-tier="${esc(ro.tier)}" ${isCur ? 'disabled' : ''} type="button">${isCur ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Арендовать' : 'Sign Lease')}</button>
            </div>`;
        }).join('')}
      </div>` : ''}
    </div>` : '';

  const propertyAcquisitionCard = age >= 18 ? `
    <div class="card" id="property-acquisition-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${icon('home', 'ico-xs')} ${esc(ru ? 'Покупка недвижимости и самострой' : 'Property Purchase, Mortgage & Self-Build')}</strong>
          <div class="muted small-note">${pqMeta.purchase_price_text ? `${esc(ru ? 'Ориентир рынка' : 'Market Benchmark')}: ${esc(pqMeta.purchase_price_text)} · ${Number(pqMeta.annual_rate_pct || 0).toFixed(2)}% ${esc(ru ? 'годовых' : 'APR')}` : esc(ru ? 'Рассчитайте ипотеку или покупку за наличные в отдельном окне.' : 'Calculate down payments, APR, and cash purchase options in a focused modal.')}</div>
        </div>
        <div class="action-row">
          <button id="btn-open-property-buy" class="cmd-btn cmd-primary" type="button">${icon('home', 'ico-xs')} ${esc(ru ? 'Купить недвижимость / Ипотека' : 'Buy Property / Mortgage')}</button>
          ${meta.self_build_active
            ? `<button class="cmd-btn" data-housing-cmd="advance_self_build_stage" type="button">${esc(ru ? 'Продвинуть этап стройки' : 'Advance Self-Build Stage')}</button>`
            : (hasOwnedLandOrProp ? gatedActionButton({ cmd: 'start_self_build', label: ru ? 'Начать самострой' : 'Start Self-Build', availabilityMap: availMapH, attrs: 'data-housing-cmd="start_self_build"' }) : '')}
        </div>
      </div>
    </div>` : '';

  const sanctuaryHTML = `
    ${altDwell.length ? `<div class="card" id="sanctuary-housing-card">
      <div class="section-title">${esc(ru ? 'Альтернативное и кочевое жильё' : 'Alternative & Nomadic Dwellings')}</div>
      <div class="card-grid-2">
        ${altDwell.map((ad) => `
          <div class="sub-card ${ad.current ? 'selected-card' : ''}">
            <div class="kv-row"><strong>${esc(ad.label)}</strong><span class="pill">${esc(ad.cost_text)}</span></div>
            <div class="muted small-note">${esc(ad.desc)}</div>
            <button class="cmd-btn ${ad.current ? 'active-toggle' : ''}" data-alt-dwelling="${esc(ad.mode)}" ${ad.current || age < 18 ? 'disabled' : ''} type="button">${ad.current ? esc(ru ? 'Текущее' : 'Current') : esc(ru ? 'Переехать' : 'Switch')}</button>
          </div>`).join('')}
      </div>
    </div>` : ''}
    ${sancProps.length ? `
    <div class="card" id="sanctuary-rooms-card">
      <div class="section-title">${esc(ru ? 'Комнаты-убежища и стиль интерьера' : 'Sanctuary Rooms & Interior Decor')}</div>
      ${sancProps.map((pr) => `
        <div class="sub-card">
          <div class="kv-row"><strong>${esc(pr.name)}</strong><span class="pill">${(pr.rooms || []).length}/${pr.max_rooms || 1} ${esc(ru ? 'комн.' : 'rooms')} · ${esc(pr.decor_label || '—')}</span></div>
          <div class="chip-row">${(pr.room_labels || []).map((rl) => `<span class="pill pos">${esc(rl)}</span>`).join('') || `<span class="muted small-note">${esc(ru ? 'Комнаты ещё не обустроены' : 'No custom rooms yet')}</span>`}</div>
          <div class="action-row divider-top">
            ${roomOpts.filter((ro) => !(pr.rooms || []).includes(ro.kind)).slice(0, 4).map((ro) => `<button class="cmd-btn" data-reno-prop="${esc(pr.property_id)}" data-reno-room="${esc(ro.kind)}" type="button">+ ${esc(ro.name)} · ${esc(ro.cost_text)}</button>`).join('')}
          </div>
          <div class="action-row">
            ${decorOpts.map((dc) => `<button class="cmd-btn ${pr.decor_style === dc.style ? 'active-toggle' : ''}" data-decor-prop="${esc(pr.property_id)}" data-decor-style="${esc(dc.style)}" type="button">${esc(dc.name)}</button>`).join('')}
          </div>
        </div>`).join('')}
    </div>` : ''}
    ${showHomestead ? `
    <div class="card" id="sanctuary-homestead-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Подворье, сад, виноградник и приют' : 'Homesteading, Smallholding & Sanctuary')}</strong>
        ${hs.active ? `<span class="pill pos">${esc(hs.name)} · -${hs.grocery_offset_pct || 0}% ${esc(ru ? 'прод.' : 'groceries')}</span>` : ''}
      </div>
      ${hs.active
        ? `<div class="kv-row"><span>${esc(ru ? 'Почва' : 'Soil')}: ${Math.round(hs.soil_health || 0)}% · ${esc(ru ? 'Урожаев' : 'Harvests')}: ${hs.total_harvests || 0}${hs.lifetime_market_text ? ` · ${esc(hs.lifetime_market_text)}` : ''}</span><button class="cmd-btn cmd-primary" data-tend-homestead="1" type="button">${esc(ru ? 'Ухаживать в сезон' : 'Tend Homestead')}</button></div>`
        : sancProps.length
          ? `<div class="action-row">${hsOpts.map((ho) => `<button class="cmd-btn" data-est-hs-prop="${esc(sancProps[0].property_id)}" data-est-hs-kind="${esc(ho.kind)}" type="button">${esc(ho.name)} · ${esc(ho.cost_text)}</button>`).join('')}</div>`
          : ''}
    </div>` : ''}`;

  el.innerHTML = `
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Тип жилья' : 'Housing Mode')}</div><div class="kpi-val-text">${esc(meta.housing_mode || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Уровень' : 'Residence Tier')}</div><div class="kpi-val-text">${esc(meta.tier || '—')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(housingCostLbl)}</div><div class="kpi-val ${housingCostCls}">${esc(housingCostVal)}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Недвижимость' : 'Owned Properties')}</div><div class="kpi-val pos">${meta.owned_count || 0}</div></div>
    </div>
    ${leaseSwitcherHTML}
    ${propertyAcquisitionCard}
    ${propRows.length ? `<div class="card">
      <div class="section-title">${esc(ru ? 'Недвижимость' : 'Owned Real Estate')}</div>
      <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Тип' : 'Type')}</th><th>${esc(ru ? 'Объект' : 'Property')}</th><th>${esc(ru ? 'Детали' : 'Details')}</th><th class="num">${esc(ru ? 'Стоимость' : 'Value')}</th><th class="num">${esc(ru ? 'Ипотечный долг' : 'Mortgage Debt')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead><tbody>${rows}</tbody></table></div>
    </div>` : ''}
    ${sanctuaryHTML}`;

  const openBuyBtn = el.querySelector('#btn-open-property-buy');
  if (openBuyBtn) {
    openBuyBtn.addEventListener('click', () => openPropertyBuyModal(meta, pqData, onApply, extraHandlers.onRefreshPropertyQuote));
  }
  const openCommuteBtn = el.querySelector('#btn-open-commute-modal');
  if (openCommuteBtn) {
    openCommuteBtn.addEventListener('click', () => openCareerToolsModal('commute', { commuteMode: curCommute }, onApply));
  }
  if (onApply) {
    el.querySelectorAll('[data-lease-mode]').forEach((btn) => btn.addEventListener('click', () => {
      const payload = { mode: btn.dataset.leaseMode };
      if (btn.dataset.leaseTier) payload.tier = btn.dataset.leaseTier;
      onApply('change_housing', payload);
    }));
    el.querySelectorAll('[data-housing-cmd]').forEach((btn) => btn.addEventListener('click', () => {
      const cmd = btn.dataset.housingCmd;
      if (cmd === 'apply_welfare') onApply('apply_welfare', { program: 'basic_aid' });
      else if (cmd === 'apply_unemployment') onApply('apply_welfare', { program: 'unemployment' });
      else if (cmd === 'enter_shelter') onApply('enter_shelter', { target_stage: 'public_shelter' });
      else onApply(cmd, {});
    }));
    el.querySelectorAll('[data-prop-act]').forEach((btn) => btn.addEventListener('click', async () => {
      const act = btn.dataset.propAct;
      const pid = Number(btn.dataset.propId);
      if (act === 'renovate_property') {
        const curLvl = Number(btn.dataset.propRenoLvl || 0);
        const targetLvl = Math.min(2, Math.max(1, curLvl + 1));
        onApply(act, { property_id: pid, target_level: targetLvl });
      } else if (act === 'set_property_rent') {
        onApply('set_property_rent', { property_id: pid, rent_ask_mult: 1.1 });
      } else if (act === 'toggle_property_rental') {
        const isPrimary = btn.dataset.propPrimary === '1';
        const managed = btn.dataset.propAgency === '1';
        onApply(act, {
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
        if (ok) onApply(act, { property_id: pid });
      } else {
        onApply(act, { property_id: pid });
      }
    }));
    el.querySelectorAll('[data-alt-dwelling]').forEach((btn) => btn.addEventListener('click', () => onApply('switch_alternative_dwelling', { mode: btn.dataset.altDwelling })));
    el.querySelectorAll('[data-reno-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('renovate_property_room', { property_id: Number(btn.dataset.renoProp), room_kind: btn.dataset.renoRoom })));
    el.querySelectorAll('[data-decor-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('set_property_decor', { property_id: Number(btn.dataset.decorProp), decor_style: btn.dataset.decorStyle })));
    el.querySelectorAll('[data-est-hs-prop]').forEach((btn) => btn.addEventListener('click', () => onApply('establish_homestead', { property_id: Number(btn.dataset.estHsProp), kind: btn.dataset.estHsKind })));
    el.querySelectorAll('[data-tend-homestead]').forEach((btn) => btn.addEventListener('click', () => onApply('tend_homestead', {})));
  }
}
