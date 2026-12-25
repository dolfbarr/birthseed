/* Money Workspace Renderers: 6-Horizon SVG Sankey, Collapsible Tax Drawer, Fixed Bucket Donut, Credit & Borrowing Modal, Retail Banking & Extended Markets */

import { $, state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, infoTip } from './i18n_ui.js';
import { confirmDialog, infoPopover } from './ui_kit.js';
import {
  buildCashflowSankeySVG,
  buildBalanceSheetDonutSVG,
  buildFullTrajectorySVG,
  buildFIRECurveSVG,
} from './render_viz.js';

function normalizeHorizonKey(raw) {
  const s = String(raw || 'month').toLowerCase();
  if (s === 'monthly' || s === '1m' || s === 'month') return 'month';
  if (s === 'annual' || s === '1y' || s === 'year') return 'year';
  if (s === 'ytd') return 'ytd';
  if (s === '5y') return '5y';
  if (s === 'birth' || s === 'all') return 'birth';
  if (s === 'inheritance') return 'inheritance';
  return 'month';
}

export function renderCashflowAndTaxView(wrap, cfData, taxData, onApply) {
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!cfData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m = cfData.meta || {};
  const items = cfData.items || [];
  const horizons = (m.horizons && typeof m.horizons === 'object') ? m.horizons : null;
  const isHeir = Boolean(m.is_heir);
  const rawPeriod = state.cashflowHorizon || state.cashflowPeriodMode || 'month';
  let hKey = normalizeHorizonKey(rawPeriod);
  if (hKey === 'inheritance' && !isHeir) hKey = 'birth';
  const hObj = (horizons && horizons[hKey]) || null;

  const hasDebt = m.has_debt !== undefined
    ? Boolean(m.has_debt)
    : (Math.abs(Number(m.total_debt_minor || 0)) > 0 || items.some((i) => i.group === 'debt_service' && Math.abs(Number((i.amount && i.amount.minor_units) || 0)) > 0));

  const runway = Number(m.cash_runway_months ?? -1);
  const runwayTxt = runway < 0 ? t('money.unlimited') : `${runway} ${t('money.months')}`;

  const dispIncome = hObj
    ? hObj.total_income
    : (hKey === 'year' ? (m.annual_income || m.total_income) : (hKey === 'ytd' ? (m.ytd_inflow || m.total_income) : m.total_income));
  const dispOutflow = hObj
    ? hObj.total_expenses
    : (hKey === 'year' ? (m.annual_expenses || m.total_expenses) : (hKey === 'ytd' ? (m.ytd_outflow || m.total_expenses) : m.total_expenses));
  const dispNet = hObj
    ? hObj.net_surplus
    : (hKey === 'year' ? (m.annual_net || m.net_monthly) : (hKey === 'ytd' ? (m.ytd_net || m.net_monthly) : m.net_monthly));
  const savingsRate = hObj && hObj.savings_rate_pct !== undefined
    ? Number(hObj.savings_rate_pct)
    : Number(m.savings_rate_pct || 0);

  const horizonSpecs = [
    { key: 'month', legacy: 'monthly', label: t('money.period_monthly') },
    { key: 'ytd', legacy: 'ytd', label: t('money.period_ytd') },
    { key: 'year', legacy: 'annual', label: t('money.period_annual') },
    { key: '5y', legacy: '5y', label: t('money.period_5y') },
    { key: 'birth', legacy: 'birth', label: t('money.period_birth') },
  ];
  if (isHeir) {
    horizonSpecs.push({ key: 'inheritance', legacy: 'inheritance', label: t('money.period_inheritance') });
  }
  const activeHorizonSpec = horizonSpecs.find((h) => h.key === hKey) || horizonSpecs[0];
  const hTag = activeHorizonSpec.label;

  const lblInflow = `${ru ? 'Доходы' : 'Earned'} (${hTag})`;
  const lblOutflow = `${ru ? 'Расходы' : 'Spent'} (${hTag})`;
  const lblNet = `${ru ? 'Сбережения' : 'Saved'} (${hTag})`;

  const linesFor = (key, fallbackGroup) => {
    if (hObj && Array.isArray(hObj[key])) return hObj[key];
    return items.filter((i) => i.group === fallbackGroup);
  };

  const groupCard = (rows, title, iconId = '') => {
    if (!rows || !rows.length) return '';
    return `
      <div class="sub-card">
        <div class="section-title">${iconId ? `${icon(iconId, 'ico-xs')} ` : ''}${esc(title)}</div>
        ${rows.map((r) => `<div class="kv-row"><span>${esc(r.label)}</span><span class="num bold">${esc(formatMoney(r.amount))}</span></div>`).join('')}
      </div>`;
  };

  const livingHousingLabel = m.housing_and_living_label || t('money.living_housing');
  const housingLines = hObj && Array.isArray(hObj.housing) ? hObj.housing : items.filter((i) => i.group === 'housing_and_living' && /rent|mortg|hous|аренд|ипот|жиль/i.test(String(i.key || i.label || '')));
  const livingLines = hObj && Array.isArray(hObj.living) ? hObj.living : items.filter((i) => i.group === 'housing_and_living' && !housingLines.includes(i));

  const allMarkets = Array.isArray(state.fullMarkets) && state.fullMarkets.length
    ? state.fullMarkets
    : ((state.bundle && state.bundle.markets) || []);
  const heldMarkets = allMarkets.filter((mk) => Number(mk.held_shares || 0) > 0 && Number(mk.entity_id || 0) > 0);
  const harvestTarget = heldMarkets.slice().sort((a, b) => Number(a.change_1m_pct || 0) - Number(b.change_1m_pct || 0))[0] || null;

  let taxDrawerBtnHTML = '';
  let taxDrawerBodyHTML = '';
  if (taxData) {
    const tm = taxData.meta || {};
    const brackets = taxData.items || [];
    const effPit = Number(tm.effective_pit_pct || 0).toFixed(1);
    const bRows = brackets.map((b) => `
      <tr class="${b.active_slice ? 'selected-row' : ''}">
        <td class="bold">#${b.bracket}</td>
        <td>${esc(formatMoney(b.min_local))} – ${b.open_top ? '∞' : esc(formatMoney(b.max_local))}</td>
        <td class="num">${Number(b.rate_pct || 0).toFixed(1)}%</td>
        <td class="num">${esc(formatMoney(b.taxable))}</td>
        <td class="num warn">${esc(formatMoney(b.tax_due))}</td>
      </tr>`).join('');
    taxDrawerBtnHTML = `
      <button id="btn-tax-drawer-toggle" class="cmd-btn" type="button" aria-expanded="${state.taxDrawerOpen ? 'true' : 'false'}">
        ${icon('receipt', 'ico-xs')}
        <span>${esc(t('money.tax_details_btn'))} (${effPit}%)</span>
        ${icon('chevron-down', 'ico-xs')}
      </button>`;
    taxDrawerBodyHTML = `
      <div id="tax-details-drawer" class="tax-drawer-well ${state.taxDrawerOpen ? '' : 'hidden'}">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('money.tax_title'))} · ${esc(tm.country_iso3 || '')}</strong>
          <span class="pill pill-accent">${esc(tm.tax_regime_text || humanizeEnum(tm.tax_regime))}</span>
        </div>
        <div class="kpi-strip kpi-strip-4">
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.eff_pit'))}</div><div class="kpi-val warn">${effPit}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.cap_gains'))}</div><div class="kpi-val">${Number(tm.cap_gains_rate_pct || 0).toFixed(1)}%</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.ytd_pnl'))}</div><div class="kpi-val">${esc(formatMoney(tm.ytd_realized_pnl))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.loss_cf'))}</div><div class="kpi-val accent">${esc(formatMoney(tm.loss_carryforward))}</div></div>
        </div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(t('money.bracket'))}</th><th>${esc(t('money.range'))}</th><th class="num">${esc(t('money.rate'))}</th><th class="num">${esc(t('money.taxable'))}</th><th class="num">${esc(t('money.tax_due'))}</th></tr></thead>
            <tbody>${bRows}</tbody>
          </table>
        </div>
        <div class="action-row">
          <button class="cmd-btn" data-money-act="harvest_tax_loss" data-market-id="${esc(harvestTarget ? String(harvestTarget.entity_id) : '')}" ${harvestTarget ? '' : 'disabled'} title="${esc(harvestTarget ? `${harvestTarget.ticker || harvestTarget.name}` : (ru ? 'Нет позиций с убытком для зачёта' : 'No held market position eligible for tax-loss harvesting'))}" type="button">${esc(t('money.tax_harvest'))}</button>
        </div>
      </div>`;
  }

  const bankingTier = m.banking_tier || 'formal_bank';
  const tierLabel = m.banking_tier_label
    || (bankingTier === 'unbanked'
      ? (ru ? 'Без банка' : 'Unbanked')
      : (bankingTier === 'mobile_money' ? (ru ? 'Мобильный кошелёк' : 'Mobile Money') : (ru ? 'Банковский счёт' : 'Formal Bank')));
  const rawRail = String(m.payment_rail_label || m.payment_rail_tag || '').trim();
  const railLbl = rawRail && rawRail.toLowerCase() !== 'standard' ? rawRail.toUpperCase() : '';
  const railTag = railLbl ? ` · ${railLbl}` : '';
  const netMinorNum = Number((dispNet && ((dispNet.display && dispNet.display.minor_units) || dispNet.minor_units)) || 0);
  const netCls = netMinorNum >= 0 ? 'pos' : 'neg';
  const bankBadgeCls = bankingTier === 'unbanked' ? 'warn' : 'pos';

  wrap.innerHTML = `
    <div class="section-header-row">
      <div class="btn-seg horizon-seg" role="group" aria-label="${esc(ru ? 'Период отчёта' : 'Reporting Horizon')}">
        ${horizonSpecs.map((h) => `<button class="seg-btn ${hKey === h.key ? 'seg-active' : ''}" data-cf-period="${esc(h.key)}" type="button">${esc(h.label)}</button>`).join('')}
      </div>
      <span class="pill ${bankBadgeCls}" data-testid="banking-tier-badge"><span class="status-dot ${bankBadgeCls}"></span>${esc(tierLabel + railTag)}</span>
    </div>
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box">
        <div class="kpi-lbl">${esc(lblInflow)}</div>
        <div class="kpi-val pos">${esc(formatMoney(dispIncome))}</div>
        <div class="kpi-sub"><span class="kpi-sub-text">${esc(t('money.fi_cov'))} ${Number(m.passive_coverage_pct || 0).toFixed(1)}%</span>${infoTip('tip.fi')}</div>
      </div>
      <div class="kpi-box">
        <div class="kpi-lbl">${esc(lblOutflow)}</div>
        <div class="kpi-val neg">${esc(formatMoney(dispOutflow))}</div>
        ${hasDebt ? `<div class="kpi-sub"><span class="kpi-sub-text">${esc(t('money.dti'))} ${Number(m.dti_pct || 0).toFixed(1)}%</span>${infoTip('tip.dti')}</div>` : `<div class="kpi-sub"><span class="kpi-sub-text">${esc(livingHousingLabel)}</span></div>`}
      </div>
      <div class="kpi-box">
        <div class="kpi-lbl">${esc(lblNet)}</div>
        <div class="kpi-val ${netCls}">${esc(formatMoney(dispNet))}</div>
        <div class="kpi-sub"><span class="kpi-sub-text">${esc(t('money.savings_rate'))} ${savingsRate.toFixed(1)}%</span></div>
      </div>
      <div class="kpi-box">
        <div class="kpi-lbl">${esc(t('money.runway'))}</div>
        <div class="kpi-val-text">${esc(runwayTxt)}</div>
        <div class="kpi-sub"><span class="kpi-sub-text">${esc(tierLabel)}</span></div>
      </div>
    </div>
    <div class="card" id="cashflow-sankey-card">
      <div class="section-header-row">
        <div>
          <strong class="card-title">${esc(t('money.sankey_title'))}</strong>
          <div class="muted small-note">${esc(hTag)}${hObj && hObj.months ? ` · ${hObj.months} ${esc(t('money.months'))}` : ''}</div>
        </div>
        ${taxDrawerBtnHTML}
      </div>
      ${buildCashflowSankeySVG(m, items, hKey)}
      ${taxDrawerBodyHTML}
    </div>
    <div class="card-grid-2">
      ${groupCard(linesFor('active_income', 'active_income'), ru ? 'Активные доходы' : 'Active Income')}
      ${groupCard(linesFor('passive_income', 'passive_income'), ru ? 'Пассивные доходы' : 'Passive Income')}
      ${groupCard(linesFor('tax_and_statutory', 'tax_and_statutory'), ru ? 'Налоги и отчисления' : 'Taxes & Statutory')}
      ${housingLines.length
        ? groupCard(housingLines, ru ? 'Аренда и ипотека' : 'Rent & Mortgage', 'home')
        : ''}
      ${livingLines.length
        ? groupCard(livingLines, ru ? 'Питание и быт' : 'Food & Daily Living')
        : (!housingLines.length ? groupCard(linesFor('housing_and_living', 'housing_and_living'), livingHousingLabel) : '')}
      ${hasDebt ? groupCard(linesFor('debt_service', 'debt_service'), ru ? 'Обслуживание долга' : 'Debt Service') : ''}
    </div>`;

  wrap.querySelectorAll('[data-cf-period]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const next = btn.dataset.cfPeriod || 'month';
      state.cashflowHorizon = next;
      state.cashflowPeriodMode = next;
      renderCashflowAndTaxView(wrap, cfData, taxData, onApply);
    });
  });
  const taxToggle = wrap.querySelector('#btn-tax-drawer-toggle');
  if (taxToggle) {
    taxToggle.addEventListener('click', () => {
      state.taxDrawerOpen = !state.taxDrawerOpen;
      const dr = wrap.querySelector('#tax-details-drawer');
      if (dr) dr.classList.toggle('hidden', !state.taxDrawerOpen);
      taxToggle.setAttribute('aria-expanded', state.taxDrawerOpen ? 'true' : 'false');
    });
  }
  wrap.querySelectorAll('[data-money-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.moneyAct === 'harvest_tax_loss' && onApply) {
        const mid = Number(btn.dataset.marketId || 0);
        if (mid > 0) onApply('modern:cmd:harvest_tax_loss', { market_id: mid });
      }
    });
  });
}

export function openCreditActionModal(mode, ctx, onApply) {
  const dlg = $('dlg-credit-action');
  const body = $('credit-action-modal-body');
  const titleEl = $('dlg-credit-action-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const isRepay = mode === 'repay';
  if (titleEl) {
    titleEl.textContent = isRepay
      ? (ru ? 'Погасить долг или кредитную линию' : 'Repay Debt or Credit Line')
      : (ru ? 'Взять кредит или открыть линию' : 'Borrow / Draw Credit');
  }
  const facilities = [];
  if (!isRepay) {
    facilities.push({ id: 'draw_credit_line', label: ru ? 'Кредитная линия (без залога)' : 'Personal Credit Line' });
    if (ctx.canSbloc) facilities.push({ id: 'draw_sbloc', label: ru ? 'Кредит под портфель' : 'Portfolio Credit Line (SBLOC)' });
    if (ctx.helocPropId > 0) facilities.push({ id: 'draw_heloc', label: ru ? 'Кредит под залог жилья' : 'Home Equity Line (HELOC)' });
    if (ctx.age >= 65 && ctx.helocPropId > 0) facilities.push({ id: 'reverse_mortgage', label: ru ? 'Обратная ипотека (65+)' : 'Reverse Mortgage (65+)' });
  } else {
    facilities.push({ id: 'repay_credit_line', label: ru ? 'Погасить кредитную линию' : 'Repay Personal Credit Line' });
    if (ctx.canSbloc) facilities.push({ id: 'repay_sbloc', label: ru ? 'Погасить кредит под портфель' : 'Repay Portfolio Line (SBLOC)' });
    if (ctx.helocPropId > 0) facilities.push({ id: 'repay_heloc', label: ru ? 'Погасить кредит под залог жилья' : 'Repay Home Equity Line (HELOC)' });
    (ctx.loans || []).forEach((ln) => {
      facilities.push({ id: `loan:${ln.loan_id}`, label: `${ru ? 'Досрочно: ' : 'Prepay: '}${ln.label || humanizeEnum(ln.loan_kind)} (${formatMoney(ln.remaining)})` });
    });
  }

  const defaultAmt = isRepay ? 1000 : 5000;
  const presets = isRepay ? [500, 1000, 5000, 25000] : [1000, 5000, 15000, 50000];

  const defaultFac = ctx.defaultFacility || (facilities[0] && facilities[0].id) || '';

  body.innerHTML = `
    <label class="field-label" for="credit-modal-facility"><span>${esc(ru ? 'Инструмент' : 'Credit Facility')}</span>
      <select id="credit-modal-facility" class="select-input">
        ${facilities.map((f) => `<option value="${esc(f.id)}" ${f.id === defaultFac ? 'selected' : ''}>${esc(f.label)}</option>`).join('')}
      </select>
    </label>
    <label class="field-label" for="credit-modal-amount"><span>${esc(ru ? 'Сумма' : 'Amount')}</span>
      <input id="credit-modal-amount" class="text-input" type="number" min="100" step="100" value="${defaultAmt}">
    </label>
    <div class="action-row">
      ${presets.map((p) => `<button class="cmd-btn" data-credit-preset="${p}" type="button">${p.toLocaleString()}</button>`).join('')}
    </div>
    <div class="modal-btn-row modal-btn-end divider-top">
      <button class="cmd-btn" data-close="dlg-credit-action" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-credit-modal-submit" class="cmd-btn cmd-primary" type="button">${esc(isRepay ? t('money.repay_debt') : t('money.borrow_draw'))}</button>
    </div>`;

  body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll('[data-credit-preset]').forEach((b) => {
    b.addEventListener('click', () => {
      const inp = body.querySelector('#credit-modal-amount');
      if (inp) inp.value = b.dataset.creditPreset;
    });
  });
  const submitBtn = body.querySelector('#btn-credit-modal-submit');
  if (submitBtn && onApply) {
    submitBtn.addEventListener('click', () => {
      const fac = (body.querySelector('#credit-modal-facility') || {}).value || defaultFac;
      const amtMajor = Math.max(100, Number((body.querySelector('#credit-modal-amount') || {}).value || defaultAmt));
      const amtMinor = Math.round(amtMajor * 100);
      if (fac === 'draw_credit_line') onApply('draw_credit_line', { amount: amtMinor });
      else if (fac === 'repay_credit_line') onApply('repay_credit_line', { amount: amtMinor });
      else if (fac === 'draw_sbloc') onApply('draw_sbloc', { amount: amtMinor });
      else if (fac === 'repay_sbloc') onApply('repay_sbloc', { amount: amtMinor });
      else if (fac === 'draw_heloc' && ctx.helocPropId > 0) onApply('modern:cmd:draw_heloc', { property_id: ctx.helocPropId, amount: amtMinor });
      else if (fac === 'repay_heloc' && ctx.helocPropId > 0) onApply('modern:cmd:repay_heloc', { property_id: ctx.helocPropId, amount: amtMinor });
      else if (fac === 'reverse_mortgage') onApply('open_reverse_mortgage', { property_id: ctx.helocPropId || 0 });
      else if (fac.startsWith('loan:')) onApply('prepay_loan', { loan_id: Number(fac.slice(5)), amount: amtMinor });
      dlg.close();
    });
  }
  if (!dlg.open) dlg.showModal();
}

export function renderBalanceAndLoansView(wrap, balData, loansData, onApply, onOpenActions) {
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!balData && !loansData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const bm = (balData && balData.meta) || {};
  const buckets = (balData && balData.items) || [];
  const loans = (loansData && loansData.items) || [];
  const ov = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const isAdult = age >= 18;
  const vis = (state.bundle && state.bundle.ui_visibility) || {};
  const debtMinor = Math.abs(Number((bm.total_debt && bm.total_debt.minor_units) || 0));
  const showTotalDebt = vis.show_total_debt !== undefined ? Boolean(vis.show_total_debt) : (debtMinor > 0 || loans.length > 0);
  const ownedProps = ((state.domainViews && state.domainViews.housing && state.domainViews.housing.items) || [])
    .filter((i) => i.kind === 'property' && Number(i.entity_id || 0) > 0);
  const helocPropId = Number(
    (ownedProps[0] && ownedProps[0].entity_id)
    || ((loans.find((l) => Number(l.property_id || 0) > 0) || {}).property_id)
    || 0,
  );
  const eqMinor = Number((state.bundle && state.bundle.portfolio && state.bundle.portfolio.total_equity_value && state.bundle.portfolio.total_equity_value.minor_units) || 0);
  const canSbloc = eqMinor >= 2500000;
  const creditScore = Math.round(Number(bm.credit_score || ov.credit_score || 680));
  const creditBand = creditScore >= 760
    ? (ru ? 'Премиальный' : 'Prime')
    : creditScore >= 680
      ? (ru ? 'Надёжный' : 'Good')
      : creditScore >= 580
        ? (ru ? 'Умеренный' : 'Fair')
        : (ru ? 'Низкий' : 'Subprime');
  const creditCls = creditScore >= 720 ? 'pos' : creditScore >= 620 ? 'pill-accent' : 'warn';
  const monthlyDebtService = loans.reduce((acc, l) => acc + Math.abs(Number((l.monthly_payment && l.monthly_payment.minor_units) || 0)), 0);
  const trajMeta = (state.domainViews && state.domainViews.trajectory_meta) || {};
  const isHeir = Boolean(trajMeta.is_heir || (state.domainViews && state.domainViews.cashflow && state.domainViews.cashflow.meta && state.domainViews.cashflow.meta.is_heir));
  const curTrajH = state.trajHorizon || '5y';
  const trajWindows = [
    ['1y', ru ? '1 год' : '1Y'],
    ['2y', ru ? '2 года' : '2Y'],
    ['5y', ru ? '5 лет' : '5Y'],
    ['birth', ru ? 'С рождения' : 'Since Birth'],
  ];
  if (isHeir) trajWindows.push(['inheritance', ru ? 'С наследства' : 'Since Inheritance']);

  const bankingTier = (state.domainViews && state.domainViews.cashflow && state.domainViews.cashflow.meta && state.domainViews.cashflow.meta.banking_tier) || 'formal_bank';
  const bankingTierLabel = (state.domainViews && state.domainViews.cashflow && state.domainViews.cashflow.meta && state.domainViews.cashflow.meta.banking_tier_label)
    || (bankingTier === 'unbanked'
      ? (ru ? 'Без банка' : 'Unbanked')
      : (bankingTier === 'mobile_money' ? (ru ? 'Мобильный кошелёк' : 'Mobile Money') : (ru ? 'Банковский счёт' : 'Formal Bank')));

  const loanRows = loans.map((ln) => `
    <tr>
      <td class="bold">${esc(ln.label || humanizeEnum(ln.loan_kind))}</td>
      <td>${esc(ln.collateral_name || ln.rate_type_text || '—')}</td>
      <td class="num warn">${esc(formatMoney(ln.remaining))}</td>
      <td class="num">${Number(ln.annual_rate_pct || 0).toFixed(2)}%</td>
      <td class="num">${esc(formatMoney(ln.monthly_payment))}</td>
      <td class="num">${esc(formatMonths(ln.remaining_months || 0, state.lang))}</td>
      <td>
        <div class="action-row">
          ${ln.can_refinance
            ? `<button class="cmd-btn cmd-primary" data-loan-refi="${esc(ln.loan_id)}" type="button">${esc(t('money.refinance'))}</button>`
            : ''}
          ${isAdult ? `<button class="cmd-btn" data-open-credit="repay" data-loan-prepay="${esc(ln.loan_id)}" type="button">${esc(t('money.repay_debt'))}</button>` : ''}
        </div>
      </td>
    </tr>`).join('');

  const eligibleInstruments = [
    { name: ru ? 'Персональная кредитная линия' : 'Personal Credit Line', desc: ru ? 'Без залога · Гибкий лимит' : 'Unsecured · Revolving', apr: ru ? '6.5%–14% годовых' : '6.5%–14% APR' },
  ];
  if (canSbloc) {
    eligibleInstruments.push({ name: ru ? 'Кредит под портфель' : 'Securities-Backed Line (SBLOC)', desc: ru ? 'Под залог акций и облигаций' : 'Backed by investment portfolio', apr: ru ? '5.2%–8.5% годовых' : '5.2%–8.5% APR' });
  }
  if (helocPropId > 0) {
    eligibleInstruments.push({ name: ru ? 'Кредит под залог жилья' : 'Home Equity Line (HELOC)', desc: ru ? 'Под залог вашей недвижимости' : 'Backed by owned property equity', apr: ru ? '5.8%–9.0% годовых' : '5.8%–9.0% APR' });
  }
  if (age >= 65 && helocPropId > 0) {
    eligibleInstruments.push({ name: ru ? 'Обратная ипотека (65+)' : 'Reverse Mortgage (65+)', desc: ru ? 'Ежемесячные выплаты под залог дома' : 'Monthly equity draw in retirement', apr: ru ? '6.2% годовых' : '6.2% APR' });
  }

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.networth'))}</div><div class="kpi-val pos">${esc(formatMoney(bm.net_worth))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.total_assets'))}</div><div class="kpi-val accent">${esc(formatMoney(bm.total_assets))}</div></div>
      ${showTotalDebt ? `<div class="kpi-box"><div class="kpi-lbl">${esc(t('money.debt'))}</div><div class="kpi-val warn">${esc(formatMoney(bm.total_debt))}</div></div>` : ''}
      <div class="kpi-box">
        <div class="kpi-lbl">${esc(ru ? 'Кредитный рейтинг' : 'Credit Score')}</div>
        <div class="kpi-val">${creditScore}</div>
        <div class="kpi-sub"><span class="kpi-sub-text">${esc(creditBand)}</span>${infoPopover({
          label: ru ? 'Кредитный рейтинг' : 'Credit Score',
          what: ru ? 'Оценка платёжеспособности для ставок по ипотеке и кредитам.' : 'Creditworthiness rating governing mortgage & loan approval and APR.',
          formula: ru ? 'Вовремя оплаченные счета, низкая долговая нагрузка и стаж кредитной истории.' : 'On-time repayments, low utilization/DTI, and credit history length.',
          improve: ru ? 'Своевременно гасите обязательства и избегайте просрочек.' : 'Avoid missed payments and keep debt utilization low.',
        })}</div>
      </div>
    </div>

    <div class="card-grid-2">
      <div class="card">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('money.balance_title'))}</strong>
        </div>
        ${buildBalanceSheetDonutSVG(buckets, bm.total_assets)}
      </div>

      <div class="card" id="credit-borrowing-card">
        <div class="section-header-row">
          <div>
            <strong class="card-title">${esc(ru ? 'Кредиты и кредитные линии' : 'Credit & Borrowing')}</strong>
            <div class="muted small-note">${esc(ru ? 'Только доступные вам инструменты' : 'Eligible instruments only')}</div>
          </div>
          <span class="pill ${creditCls}">${creditScore} · ${esc(creditBand)}</span>
        </div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активных кредитов' : 'Active Facilities')}</div><div class="kpi-val">${loans.length}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Платёж / мес.' : 'Monthly Service')}</div><div class="kpi-val ${monthlyDebtService > 0 ? 'warn' : ''}">${esc(monthlyDebtService > 0 ? formatMoney({ minor_units: String(monthlyDebtService), symbol: (ov.cash_local && ov.cash_local.symbol) || '$' }) : (ru ? '0 / мес.' : '$0 / mo'))}</div></div>
        </div>
        <div class="form-stack">
          ${eligibleInstruments.map((inst) => `
            <div class="kv-row">
              <div><div class="bold">${esc(inst.name)}</div><div class="muted small-note">${esc(inst.desc)}</div></div>
              <span class="num small-note">${esc(inst.apr)}</span>
            </div>`).join('')}
        </div>
        ${isAdult ? `
          <div class="action-row divider-top">
            <button class="cmd-btn cmd-primary" data-open-credit="borrow" type="button">${esc(t('money.borrow_draw'))}</button>
            <button class="cmd-btn" data-open-credit="repay" type="button">${esc(t('money.repay_debt'))}</button>
            ${showTotalDebt ? `<button class="cmd-btn cmd-danger" data-credit-act="file_bankruptcy" type="button">${esc(ru ? 'Банкротство' : 'File Bankruptcy')}</button>` : ''}
          </div>` : `<div class="muted small-note divider-top">${icon('lock', 'ico-xs')} ${esc(ru ? 'Кредитование с 18 лет' : 'Credit unlocks at 18+')}</div>`}
      </div>
    </div>

    ${isAdult ? `
    <div class="card" id="retail-banking-card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.retail_banking'))}</strong>
        <span class="pill ${bankingTier === 'unbanked' ? 'warn' : 'pos'}">${esc(bankingTierLabel)}</span>
      </div>
      <div class="action-row">
        ${bankingTier === 'unbanked' ? `<button class="cmd-btn" data-bank-cmd="open_mobile_wallet" type="button">${esc(ru ? 'Открыть мобильный кошелёк' : 'Open Mobile Wallet')}</button>` : ''}
        ${bankingTier !== 'formal_bank' ? `<button class="cmd-btn cmd-primary" data-bank-cmd="open_bank_account" type="button">${esc(ru ? 'Открыть банковский счёт' : 'Open Bank Account')}</button>` : ''}
        <button class="cmd-btn" data-bank-cmd="deposit_savings" type="button">${esc(ru ? 'Пополнить сбережения' : 'Deposit Savings')}</button>
        <button class="cmd-btn" data-bank-cmd="withdraw_savings" type="button">${esc(ru ? 'Снять со сбережений' : 'Withdraw Savings')}</button>
        <button class="cmd-btn" data-bank-cmd="swap_retail_fx" type="button">${esc(ru ? 'Обмен валюты (FX)' : 'Swap Retail FX')}</button>
        ${bankingTier === 'unbanked' ? `<button class="cmd-btn cmd-danger" data-bank-cmd="borrow_moneylender" type="button">${esc(ru ? 'Микрозайм (высокий %)' : 'Moneylender Loan')}</button>` : ''}
      </div>
    </div>` : ''}

    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.traj_title'))}</strong>
        <div class="btn-seg">
          ${trajWindows.map(([hk, lbl]) => `<button class="seg-btn ${curTrajH === hk ? 'seg-active' : ''}" data-traj-horizon="${hk}" type="button">${esc(lbl)}</button>`).join('')}
        </div>
      </div>
      ${buildFullTrajectorySVG(state.historyPts, curTrajH, trajMeta)}
    </div>

    ${loans.length ? `
    <div class="card">
      <div class="section-title">${esc(t('money.loans_title'))}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Кредит' : 'Facility')}</th><th>${esc(ru ? 'Обеспечение / условия' : 'Collateral / Terms')}</th><th class="num">${esc(ru ? 'Остаток' : 'Remaining')}</th><th class="num">${esc(ru ? 'Ставка' : 'APR')}</th><th class="num">${esc(ru ? 'Платёж' : 'Monthly')}</th><th class="num">${esc(ru ? 'Срок' : 'Term')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${loanRows}</tbody>
        </table>
      </div>
    </div>` : ''}`;

  wrap.querySelectorAll('[data-traj-horizon]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.trajHorizon = btn.dataset.trajHorizon || '5y';
      renderBalanceAndLoansView(wrap, balData, loansData, onApply, onOpenActions);
    });
  });
  wrap.querySelectorAll('[data-loan-refi]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('refinance_loan', { loan_id: Number(btn.dataset.loanRefi), rate_type: 'fixed', term_months: 240 });
    });
  });
  wrap.querySelectorAll('[data-open-credit]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const defaultFacility = btn.dataset.loanPrepay ? `loan:${btn.dataset.loanPrepay}` : '';
      openCreditActionModal(btn.dataset.openCredit, { age, canSbloc, helocPropId, loans, defaultFacility }, onApply);
    });
  });
  wrap.querySelectorAll('[data-bank-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.bankCmd;
      if (cmd === 'open_mobile_wallet') onApply('open_mobile_wallet', {});
      else if (cmd === 'open_bank_account') onApply('open_bank_account', {});
      else if (cmd === 'deposit_savings') onApply('deposit_savings', { amount_local: 100000 });
      else if (cmd === 'withdraw_savings') onApply('withdraw_savings', { amount_local: 100000 });
      else if (cmd === 'swap_retail_fx') onApply('swap_retail_fx', { target_currency: 'USD', direction: 'buy', amount_local: 50000 });
      else if (cmd === 'borrow_moneylender') onApply('borrow_moneylender', { amount_local: 100000, term_months: 6 });
    });
  });
  wrap.querySelectorAll('[data-credit-act]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const act = btn.dataset.creditAct;
      if (act === 'file_bankruptcy') {
        const ok = await confirmDialog({
          title: ru ? 'Подать на банкротство?' : 'File for Bankruptcy?',
          message: ru ? 'Банкротство спишет часть долгов, но серьёзно снизит кредитный рейтинг и затронет активы.' : 'Filing for bankruptcy restructures debts but severely impacts your credit score and eligible assets.',
          confirmLabel: ru ? 'Подать на банкротство' : 'File Bankruptcy',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply('file_bankruptcy', {});
      }
    });
  });
}

export function renderExtendedMarketsSection(extData, onApply) {
  if (!extData || !extData.items) return '';
  const ru = state.lang === 'ru';
  const items = extData.items || [];
  const meta = extData.meta || {};
  const bonds = items.filter((i) => i.group === 'bond').slice(0, 12);
  const deposits = items.filter((i) => i.group === 'deposit');
  const angels = meta.angel_accredited !== false ? items.filter((i) => i.group === 'angel_offer') : [];
  const lps = meta.lp_qualified !== false ? items.filter((i) => i.group === 'lp_offer') : [];
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const isAdult = age >= 18;

  const bondRows = bonds.map((b) => `
    <tr>
      <td class="bold">${esc(b.iso3)} · ${esc(b.country_name)}</td>
      <td class="num">${Number(b.yield_1y || 0).toFixed(2)}%</td>
      <td class="num">${Number(b.yield_5y || 0).toFixed(2)}%</td>
      <td class="num">${Number(b.yield_10y || 0).toFixed(2)}%</td>
      <td class="num">${esc(formatMoney(b.owned_value))}</td>
      <td>${isAdult ? `<div class="action-row">
        <select class="compact-select" data-bond-tenor-sel="${esc(b.country_id)}" aria-label="${esc(ru ? 'Срок облигации' : 'Bond Tenor')}">
          <option value="24">${ru ? '2 г.' : '2Y'}</option>
          <option value="60" selected>${ru ? '5 л.' : '5Y'}</option>
          <option value="120">${ru ? '10 л.' : '10Y'}</option>
        </select>
        <button class="cmd-btn" data-buy-bond="${esc(b.country_id)}" type="button">${esc(ru ? 'Купить' : 'Buy')}</button>
        ${b.bond_id ? `<button class="cmd-btn" data-sell-bond="${esc(b.bond_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>` : ''}
      </div>` : `<span class="muted small-note">18+</span>`}</td>
    </tr>`).join('');

  const depRows = deposits.map((d) => `
    <tr>
      <td class="bold">${esc(d.iso3)} · ${esc(d.country_name)}</td>
      <td class="num">${esc(formatMoney(d.principal))}</td>
      <td class="num pos">${Number(d.annual_rate || 0).toFixed(2)}%</td>
      <td class="num">${esc(formatMonths(d.tenor_months, state.lang))}</td>
      <td>${isAdult && (d.deposit_id || d.entity_id) ? `<button class="cmd-btn" data-redeem-cd="${esc(d.deposit_id || d.entity_id)}" type="button">${esc(ru ? 'Закрыть' : 'Redeem')}</button>` : '—'}</td>
    </tr>`).join('');

  const altCards = [
    ...angels.map((a, idx) => `<div class="sub-card">
      <div class="bold">${esc(a.deal_name)}</div>
      <div class="muted small-note">${esc(ru ? 'Ангел' : 'Angel')} · ${esc(a.sector)} · ${esc(ru ? 'Мин.' : 'Min')} ${esc(a.min_ticket)} · ${esc(formatMonths(a.maturity_mo, state.lang))}</div>
      ${isAdult ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-invest-angel="${esc(String(a.offer_slot ?? idx))}" type="button">${esc(ru ? 'Инвестировать' : 'Invest Angel')}</button></div>` : ''}
    </div>`),
    ...lps.map((l, idx) => `<div class="sub-card">
      <div class="bold">${esc(l.fund_name)}</div>
      <div class="muted small-note">LP · ${esc(l.strategy)} · ${esc(l.sector)} · ${esc(ru ? 'Мин.' : 'Min')} ${esc(l.min_commit)} · ${esc(formatMonths(l.lockup_mo, state.lang))}</div>
      ${isAdult ? `<div class="action-row"><button class="cmd-btn cmd-primary" data-commit-lp="${esc(String(l.offer_slot ?? idx))}" type="button">${esc(ru ? 'Войти в фонд LP' : 'Commit LP Fund')}</button></div>` : ''}
    </div>`),
  ].join('');

  return `
    <div class="card divider-top">
      <div class="section-header-row">
        <strong class="card-title">${esc(ru ? 'Гособлигации и срочные вклады' : 'Sovereign Bonds & Fixed-Term Deposits')}</strong>
        ${isAdult ? `<div class="form-row">
          <select id="cd-tenor-sel" class="compact-select" aria-label="${esc(ru ? 'Срок вклада' : 'CD Tenor')}">
            <option value="3">${ru ? '3 мес.' : '3m'}</option>
            <option value="12" selected>${ru ? '12 мес.' : '12m'}</option>
            <option value="36">${ru ? '36 мес.' : '36m'}</option>
          </select>
          <button id="btn-open-cd" class="cmd-btn" type="button">${esc(ru ? 'Открыть вклад' : 'Open Fixed CD')}</button>
        </div>` : ''}
      </div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Эмитент' : 'Issuer')}</th><th class="num">${ru ? '1 г.' : '1Y'}</th><th class="num">${ru ? '5 л.' : '5Y'}</th><th class="num">${ru ? '10 л.' : '10Y'}</th><th class="num">${esc(ru ? 'В портфеле' : 'Held')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${bondRows || `<tr><td colspan="6" class="muted">${esc(ru ? 'Рынки облигаций не загружены.' : 'No bond markets listed.')}</td></tr>`}</tbody>
        </table>
      </div>
      ${deposits.length ? `
        <div class="section-title divider-top">${esc(ru ? 'Активные срочные вклады' : 'Active Fixed-Term CDs')}</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Банк / Страна' : 'Bank / Country')}</th><th class="num">${esc(ru ? 'Сумма' : 'Principal')}</th><th class="num">${esc(ru ? 'Ставка' : 'APY')}</th><th class="num">${esc(ru ? 'Срок' : 'Tenor')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${depRows}</tbody>
          </table>
        </div>` : ''}
      ${altCards ? `<div class="section-title divider-top">${esc(ru ? 'Венчурные и частные сделки' : 'Private Angel & VC/PE LP Deal Flow')}</div><div class="card-grid-2">${altCards}</div>` : ''}
    </div>`;
}

export function bindExtendedMarketsEvents(root, onApply) {
  if (!root || !onApply) return;
  root.querySelectorAll('[data-buy-bond]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const cid = btn.dataset.buyBond;
      const sel = root.querySelector(`[data-bond-tenor-sel="${cid}"]`);
      const tenor_months = Number((sel && sel.value) || 60);
      onApply('buy_bond', { country_id: Number(cid), tenor_months, principal: 500000 });
    });
  });
  root.querySelectorAll('[data-sell-bond]').forEach((btn) => {
    btn.addEventListener('click', () => {
      onApply('sell_bond', { bond_id: Number(btn.dataset.sellBond) });
    });
  });
  const openCdBtn = root.querySelector('#btn-open-cd');
  if (openCdBtn) {
    openCdBtn.addEventListener('click', () => {
      const tenor_months = Number((root.querySelector('#cd-tenor-sel') && root.querySelector('#cd-tenor-sel').value) || 12);
      onApply('open_cd', { principal: 500000, tenor_months });
    });
  }
  root.querySelectorAll('[data-redeem-cd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      onApply('redeem_cd', { deposit_id: Number(btn.dataset.redeemCd) });
    });
  });
  root.querySelectorAll('[data-invest-angel]').forEach((btn) => {
    btn.addEventListener('click', () => {
      onApply('invest_angel', { offer_slot: Number(btn.dataset.investAngel) });
    });
  });
  root.querySelectorAll('[data-commit-lp]').forEach((btn) => {
    btn.addEventListener('click', () => {
      onApply('commit_lp_fund', { offer_slot: Number(btn.dataset.commitLp) });
    });
  });
}

export function renderFIREPlannerEnhanced(meta, items) {
  const ru = state.lang === 'ru';
  const curve = buildFIRECurveSVG(items, meta.fi_number);
  const juris = Array.isArray(meta.jurisdictions) ? meta.jurisdictions : [];
  const jRows = juris.slice(0, 10).map((j) => `
    <tr>
      <td class="bold">${esc(j.CountryName || j.country_name || j.ISO3 || j.iso3 || '')}</td>
      <td class="num">${Number((j.EffectivePITRate || j.effective_pit_rate || 0) * 100).toFixed(1)}%</td>
      <td class="num">${Number((j.EffectiveCGTRate || j.effective_cgt_rate || 0) * 100).toFixed(1)}%</td>
      <td class="num">${j.ProjectedFIREAge || j.projected_fire_age || '--'}</td>
    </tr>`).join('');
  return `
    ${curve}
    ${jRows ? `
      <div class="card">
        <div class="section-title">${esc(ru ? 'Сравнение налоговых юрисдикций' : 'Tax Jurisdiction Comparison')}</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Юрисдикция' : 'Jurisdiction')}</th><th class="num">${esc(ru ? 'Эфф. НДФЛ' : 'Eff. PIT')}</th><th class="num">${esc(ru ? 'Налог на капитал' : 'Eff. CGT')}</th><th class="num">${esc(ru ? 'Возраст FIRE' : 'FIRE Age')}</th></tr></thead>
            <tbody>${jRows}</tbody>
          </table>
        </div>
      </div>` : ''}`;
}
