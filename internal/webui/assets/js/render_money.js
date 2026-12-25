/* Money Workspace Renderers: Cashflow Waterfall, 4-Bracket Tax Breakdown, Balance Sheet Donut, Full Trajectory, Loans & Extended Markets */

import { state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton } from './format.js';
import { t, icon, humanizeEnum, infoTip } from './i18n_ui.js';
import { confirmDialog } from './ui_kit.js';
import {
  buildCashflowWaterfallSVG,
  buildBalanceSheetDonutSVG,
  buildFullTrajectorySVG,
  buildFIRECurveSVG,
} from './render_viz.js';

export function renderCashflowAndTaxView(wrap, cfData, taxData, onApply) {
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!cfData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m = cfData.meta || {};
  const items = cfData.items || [];
  const runway = Number(m.cash_runway_months ?? -1);
  const runwayTxt = runway < 0 ? t('money.unlimited') : `${runway} ${t('money.months')}`;

  const groupBlock = (groupKey, title) => {
    const rows = items.filter((i) => i.group === groupKey);
    if (!rows.length) return '';
    return `
      <div class="sub-card">
        <div class="section-title">${esc(title)}</div>
        ${rows.map((r) => `<div class="kv-row"><span>${esc(r.label)}</span><span class="num bold">${esc(formatMoney(r.amount))}</span></div>`).join('')}
      </div>`;
  };

  let taxHTML = '';
  const allMarkets = Array.isArray(state.fullMarkets) && state.fullMarkets.length
    ? state.fullMarkets
    : ((state.bundle && state.bundle.markets) || []);
  const heldMarkets = allMarkets.filter((mk) => Number(mk.held_shares || 0) > 0 && Number(mk.entity_id || 0) > 0);
  const harvestTarget = heldMarkets.slice().sort((a, b) => Number(a.change_1m_pct || 0) - Number(b.change_1m_pct || 0))[0] || null;
  if (taxData) {
    const tm = taxData.meta || {};
    const brackets = taxData.items || [];
    const bRows = brackets.map((b) => `
      <tr class="${b.active_slice ? 'selected-row' : ''}">
        <td class="bold">#${b.bracket}</td>
        <td>${esc(formatMoney(b.min_local))} – ${b.open_top ? '∞' : esc(formatMoney(b.max_local))}</td>
        <td class="num">${Number(b.rate_pct || 0).toFixed(1)}%</td>
        <td class="num">${esc(formatMoney(b.taxable))}</td>
        <td class="num warn">${esc(formatMoney(b.tax_due))}</td>
      </tr>`).join('');
    taxHTML = `
      <div class="card divider-top">
        <div class="section-header-row">
          <strong class="card-title">${esc(t('money.tax_title'))} · ${esc(tm.country_iso3 || '')}</strong>
          <span class="pill pill-accent">${esc(tm.tax_regime_text || humanizeEnum(tm.tax_regime))}</span>
        </div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.eff_pit'))}</div><div class="kpi-val warn">${Number(tm.effective_pit_pct || 0).toFixed(1)}%</div></div>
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

  const periodMode = state.cashflowPeriodMode || 'monthly';
  const dispIncome = periodMode === 'annual' ? (m.annual_income || m.total_income) : (periodMode === 'ytd' ? (m.ytd_inflow || m.total_income) : m.total_income);
  const dispOutflow = periodMode === 'annual' ? (m.annual_expenses || m.total_expenses) : (periodMode === 'ytd' ? (m.ytd_outflow || m.total_expenses) : m.total_expenses);
  const dispNet = periodMode === 'annual'
    ? (m.annual_net || m.net_monthly)
    : (periodMode === 'ytd'
      ? (m.ytd_net || m.net_monthly)
      : m.net_monthly);
  const lblInflow = periodMode === 'annual' ? (ru ? 'Доход за год' : 'Annual Income') : (periodMode === 'ytd' ? (ru ? 'Доход с нач. года' : 'YTD Income') : t('money.inflow'));
  const lblOutflow = periodMode === 'annual' ? (ru ? 'Расход за год' : 'Annual Outflow') : (periodMode === 'ytd' ? (ru ? 'Расход с нач. года' : 'YTD Outflow') : t('money.outflow'));
  const lblNet = periodMode === 'annual' ? (ru ? 'Итог за год' : 'Annual Net') : (periodMode === 'ytd' ? (ru ? 'Итог с нач. года' : 'YTD Net') : t('money.net'));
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
      <div class="footer-btn-group">
        <button class="filter-pill ${periodMode === 'monthly' ? 'active' : ''}" data-cf-period="monthly" type="button">${esc(t('money.period_monthly'))}</button>
        <button class="filter-pill ${periodMode === 'annual' ? 'active' : ''}" data-cf-period="annual" type="button">${esc(t('money.period_annual'))}</button>
        <button class="filter-pill ${periodMode === 'ytd' ? 'active' : ''}" data-cf-period="ytd" type="button">${esc(t('money.period_ytd'))}</button>
      </div>
      <span class="pill ${bankBadgeCls}" data-testid="banking-tier-badge"><span class="status-dot ${bankBadgeCls}"></span>${esc(tierLabel + railTag)}</span>
    </div>
    <div class="kpi-strip kpi-strip-4">
      <div class="kpi-box"><div class="kpi-lbl">${esc(lblInflow)}</div><div class="kpi-val pos">${esc(formatMoney(dispIncome))}</div><div class="kpi-sub">${esc(t('money.fi_cov'))} ${Number(m.passive_coverage_pct || 0).toFixed(1)}% ${infoTip('tip.fi')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(lblOutflow)}</div><div class="kpi-val neg">${esc(formatMoney(dispOutflow))}</div><div class="kpi-sub">${esc(t('money.dti'))} ${Number(m.dti_pct || 0).toFixed(1)}% ${infoTip('tip.dti')}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(lblNet)}</div><div class="kpi-val ${netCls}">${esc(formatMoney(dispNet))}</div><div class="kpi-sub">${esc(t('money.savings_rate'))} ${Number(m.savings_rate_pct || 0).toFixed(1)}%</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.runway'))}</div><div class="kpi-val">${esc(runwayTxt)}</div><div class="kpi-sub">${esc(tierLabel)}</div></div>
    </div>
    <div class="card">
      <div class="section-title">${esc(t('money.waterfall'))}</div>
      ${buildCashflowWaterfallSVG(m, items)}
    </div>
    <div class="card-grid-2">
      ${groupBlock('active_income', t('money.inflow'))}
      ${groupBlock('passive_income', t('money.fi_cov'))}
      ${groupBlock('tax_and_statutory', t('money.tax_due'))}
      ${groupBlock('housing_and_living', t('sub.housing'))}
      ${groupBlock('debt_service', t('money.debt'))}
    </div>
    ${taxHTML}`;

  wrap.querySelectorAll('[data-cf-period]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.cashflowPeriodMode = btn.dataset.cfPeriod || 'monthly';
      renderCashflowAndTaxView(wrap, cfData, taxData, onApply);
    });
  });
  wrap.querySelectorAll('[data-money-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.moneyAct === 'harvest_tax_loss' && onApply) {
        const mid = Number(btn.dataset.marketId || 0);
        if (mid > 0) onApply('modern:cmd:harvest_tax_loss', { market_id: mid });
      }
    });
  });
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
  const range = state.trajRange || 60;
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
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
          ${isAdult ? `<button class="cmd-btn" data-loan-prepay="${esc(ln.loan_id)}" type="button">${esc(ru ? 'Досрочно $1K' : 'Prepay $1K')}</button>` : ''}
        </div>
      </td>
    </tr>`).join('');

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.networth'))}</div><div class="kpi-val pos">${esc(formatMoney(bm.net_worth))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.total_assets'))}</div><div class="kpi-val accent">${esc(formatMoney(bm.total_assets))}</div></div>
      ${showTotalDebt ? `<div class="kpi-box"><div class="kpi-lbl">${esc(t('money.debt'))}</div><div class="kpi-val warn">${esc(formatMoney(bm.total_debt))}</div></div>` : ''}
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.loans_title'))}</div><div class="kpi-val">${loans.length}</div></div>
    </div>
    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.balance_title'))}</strong>
      </div>
      ${buildBalanceSheetDonutSVG(buckets, bm.total_assets)}
    </div>
    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.traj_title'))}</strong>
        <div class="sub-nav-inline">
          <button class="cmd-btn ${range === 12 ? 'cmd-primary' : ''}" data-traj-range="12" type="button">${esc(ru ? '1 год' : '1Y')}</button>
          <button class="cmd-btn ${range === 60 ? 'cmd-primary' : ''}" data-traj-range="60" type="button">${esc(ru ? '5 лет' : '5Y')}</button>
          <button class="cmd-btn ${range === 240 ? 'cmd-primary' : ''}" data-traj-range="240" type="button">${esc(ru ? 'Всё время' : 'All')}</button>
        </div>
      </div>
      ${buildFullTrajectorySVG(state.historyPts, range)}
    </div>
    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.loans_title'))}</strong>
        ${isAdult ? `
          <div class="action-row">
            <button class="cmd-btn" data-credit-act="draw_credit_line" type="button">${esc(ru ? 'Кредитная линия +$5K' : 'Draw Credit Line $5K')}</button>
            <button class="cmd-btn" data-credit-act="repay_credit_line" type="button">${esc(ru ? 'Погасить линию $5K' : 'Repay Credit Line $5K')}</button>
            <button class="cmd-btn" data-credit-act="sbloc" type="button">${esc(t('money.draw_sbloc'))}</button>
            <button class="cmd-btn" data-credit-act="repay_sbloc" type="button">${esc(ru ? 'Погасить SBLOC' : 'Repay SBLOC')}</button>
            <button class="cmd-btn" data-credit-act="heloc" data-heloc-prop="${esc(String(helocPropId))}" ${helocPropId > 0 ? '' : 'disabled'} title="${esc(helocPropId > 0 ? '' : (ru ? 'Требуется собственная недвижимость' : 'Requires an owned property'))}" type="button">${esc(t('money.draw_heloc'))}</button>
            ${age >= 65 ? `<button class="cmd-btn" data-credit-act="reverse_mortgage" type="button">${esc(t('money.reverse_mortgage'))}</button>` : ''}
            <button class="cmd-btn cmd-danger" data-credit-act="file_bankruptcy" type="button">${esc(ru ? 'Банкротство' : 'File Bankruptcy')}</button>
          </div>` : `<span class="pill">${icon('lock', 'ico-xs')} ${esc(ru ? 'Кредитование с 18 лет' : 'Credit unlocks at 18+')}</span>`}
      </div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Кредит' : 'Facility')}</th><th>${esc(ru ? 'Обеспечение / условия' : 'Collateral / Terms')}</th><th class="num">${esc(ru ? 'Остаток' : 'Remaining')}</th><th class="num">${esc(ru ? 'Ставка' : 'APR')}</th><th class="num">${esc(ru ? 'Платёж' : 'Monthly')}</th><th class="num">${esc(ru ? 'Срок' : 'Term')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${loanRows || `<tr><td colspan="7" class="muted">${esc(t('money.no_loans'))}</td></tr>`}</tbody>
        </table>
      </div>
    </div>`;

  wrap.querySelectorAll('[data-traj-range]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.trajRange = Number(btn.dataset.trajRange);
      renderBalanceAndLoansView(wrap, balData, loansData, onApply, onOpenActions);
    });
  });
  wrap.querySelectorAll('[data-loan-refi]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('refinance_loan', { loan_id: Number(btn.dataset.loanRefi), rate_type: 'fixed', term_months: 240 });
    });
  });
  wrap.querySelectorAll('[data-loan-prepay]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('prepay_loan', { loan_id: Number(btn.dataset.loanPrepay), amount: 100000 });
    });
  });
  wrap.querySelectorAll('[data-credit-act]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const act = btn.dataset.creditAct;
      if (act === 'sbloc') onApply('draw_sbloc', { amount: 5000000 });
      else if (act === 'repay_sbloc') onApply('repay_sbloc', { amount: 5000000 });
      else if (act === 'draw_credit_line') onApply('draw_credit_line', { amount: 500000 });
      else if (act === 'repay_credit_line') onApply('repay_credit_line', { amount: 500000 });
      else if (act === 'heloc') {
        const pid = Number(btn.dataset.helocProp || 0);
        if (pid > 0) onApply('modern:cmd:draw_heloc', { property_id: pid, amount: 5000000 });
      } else if (act === 'reverse_mortgage') onApply('open_reverse_mortgage', {});
      else if (act === 'file_bankruptcy') {
        const ok = await confirmDialog({
          title: ru ? 'Подать на банкротство?' : 'File for Bankruptcy?',
          body: ru ? 'Банкротство спишет часть долгов, но серьёзно снизит кредитный рейтинг и затронет активы.' : 'Filing for bankruptcy restructures debts but severely impacts your credit score and eligible assets.',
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
  const bonds = items.filter((i) => i.group === 'bond').slice(0, 12);
  const deposits = items.filter((i) => i.group === 'deposit');
  const angels = items.filter((i) => i.group === 'angel_offer');
  const lps = items.filter((i) => i.group === 'lp_offer');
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
          <option value="24">2Y</option>
          <option value="60" selected>5Y</option>
          <option value="120">10Y</option>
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
            <option value="3">3m</option>
            <option value="12" selected>12m</option>
            <option value="36">36m</option>
          </select>
          <button id="btn-open-cd" class="cmd-btn" type="button">${esc(ru ? 'Открыть вклад $5K' : 'Open CD $5K')}</button>
        </div>` : ''}
      </div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Эмитент' : 'Issuer')}</th><th class="num">1Y</th><th class="num">5Y</th><th class="num">10Y</th><th class="num">${esc(ru ? 'В портфеле' : 'Held')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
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
