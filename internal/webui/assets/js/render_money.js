/* Money Workspace Renderers: Cashflow Waterfall, 4-Bracket Tax Breakdown, Balance Sheet Donut, Full Trajectory, Loans & Extended Markets (v2.7.0) */

import { state, $ } from './state.js';
import { esc, formatMoney } from './format.js';
import { t, humanizeEnum, infoTip } from './i18n_ui.js';
import {
  buildCashflowWaterfallSVG,
  buildBalanceSheetDonutSVG,
  buildFullTrajectorySVG,
  buildFIRECurveSVG,
} from './render_viz.js';

export function renderCashflowAndTaxView(wrap, cfData, taxData, onApply) {
  if (!wrap) return;
  if (!cfData) {
    wrap.innerHTML = `<p class="muted">${esc(t('story.no_chapters'))}</p>`;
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
          <button class="cmd-btn" data-money-act="harvest_tax_loss" type="button">${esc(t('money.tax_harvest'))}</button>
        </div>
      </div>`;
  }

  const periodMode = state.cashflowPeriodMode || 'monthly';
  const dispIncome = periodMode === 'annual' ? (m.annual_income || m.total_income) : (periodMode === 'ytd' ? (m.ytd_inflow || m.total_income) : m.total_income);
  const dispOutflow = periodMode === 'annual' ? (m.annual_expenses || m.total_expenses) : (periodMode === 'ytd' ? (m.ytd_outflow || m.total_expenses) : m.total_expenses);
  const dispNet = periodMode === 'annual' ? (m.annual_net || m.net_monthly) : m.net_monthly;
  const bankingTier = m.banking_tier || 'formal_bank';
  const railTag = m.payment_rail_tag ? ` · ${String(m.payment_rail_tag).toUpperCase()}` : '';
  const tierLabel = bankingTier === 'unbanked' ? 'Unbanked' : (bankingTier === 'mobile_money' ? 'Mobile Money' : 'Formal Bank');

  wrap.innerHTML = `
    <div class="section-header-row">
      <div class="footer-btn-group">
        <button class="cmd-btn ${periodMode === 'monthly' ? 'cmd-primary' : ''}" data-cf-period="monthly" type="button">Monthly</button>
        <button class="cmd-btn ${periodMode === 'annual' ? 'cmd-primary' : ''}" data-cf-period="annual" type="button">Annual (x12)</button>
        <button class="cmd-btn ${periodMode === 'ytd' ? 'cmd-primary' : ''}" data-cf-period="ytd" type="button">YTD</button>
      </div>
      <span class="pill pill-accent" data-testid="banking-tier-badge">${esc(tierLabel + railTag)}</span>
    </div>
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.inflow'))}</div><div class="kpi-val pos">${esc(formatMoney(dispIncome))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.outflow'))}</div><div class="kpi-val neg">${esc(formatMoney(dispOutflow))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.net'))}</div><div class="kpi-val accent">${esc(formatMoney(dispNet))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.savings_rate'))}</div><div class="kpi-val">${Number(m.savings_rate_pct || 0).toFixed(1)}%</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.fi_cov'))} ${infoTip('tip.fi')}</div><div class="kpi-val pos">${Number(m.passive_coverage_pct || 0).toFixed(1)}%</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.dti'))} ${infoTip('tip.dti')}</div><div class="kpi-val warn">${Number(m.dti_pct || 0).toFixed(1)}%</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.runway'))}</div><div class="kpi-val">${esc(runwayTxt)}</div></div>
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
        onApply('modern:cmd:harvest_tax_loss', {});
      }
    });
  });
}

export function renderBalanceAndLoansView(wrap, balData, loansData, onApply) {
  if (!wrap) return;
  const bm = (balData && balData.meta) || {};
  const buckets = (balData && balData.items) || [];
  const loans = (loansData && loansData.items) || [];
  const range = state.trajRange || 60;

  const loanRows = loans.map((ln) => `
    <tr>
      <td class="bold">${esc(ln.label || humanizeEnum(ln.loan_kind))}</td>
      <td>${esc(ln.collateral_name || ln.rate_type_text || '—')}</td>
      <td class="num warn">${esc(formatMoney(ln.remaining))}</td>
      <td class="num">${Number(ln.annual_rate_pct || 0).toFixed(2)}%</td>
      <td class="num">${esc(formatMoney(ln.monthly_payment))}</td>
      <td class="num">${ln.remaining_months || 0}m</td>
      <td>
        ${ln.can_refinance
          ? `<button class="cmd-btn cmd-primary" data-loan-refi="${esc(ln.loan_id)}" type="button">${esc(t('money.refinance'))}</button>`
          : `<span class="muted small-note">${esc(ln.refi_reason || '—')}</span>`}
      </td>
    </tr>`).join('');

  wrap.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.networth'))}</div><div class="kpi-val pos">${esc(formatMoney(bm.net_worth))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.total_assets'))}</div><div class="kpi-val accent">${esc(formatMoney(bm.total_assets))}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(t('money.debt'))}</div><div class="kpi-val warn">${esc(formatMoney(bm.total_debt))}</div></div>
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
          <button class="cmd-btn ${range === 12 ? 'cmd-primary' : ''}" data-traj-range="12" type="button">1Y</button>
          <button class="cmd-btn ${range === 60 ? 'cmd-primary' : ''}" data-traj-range="60" type="button">5Y</button>
          <button class="cmd-btn ${range === 240 ? 'cmd-primary' : ''}" data-traj-range="240" type="button">All</button>
        </div>
      </div>
      ${buildFullTrajectorySVG(state.historyPts, range)}
    </div>
    <div class="card">
      <div class="section-header-row">
        <strong class="card-title">${esc(t('money.loans_title'))}</strong>
        <div class="action-row">
          <button class="cmd-btn" data-credit-act="sbloc" type="button">${esc(t('money.draw_sbloc'))}</button>
          <button class="cmd-btn" data-credit-act="heloc" type="button">${esc(t('money.draw_heloc'))}</button>
          <button class="cmd-btn" data-credit-act="reverse_mortgage" type="button">Reverse Mortgage (65+)</button>
        </div>
      </div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>Facility</th><th>Collateral / Terms</th><th class="num">Remaining</th><th class="num">APR</th><th class="num">Monthly</th><th class="num">Term</th><th>Action</th></tr></thead>
          <tbody>${loanRows || `<tr><td colspan="7" class="muted">${esc(t('money.no_loans'))}</td></tr>`}</tbody>
        </table>
      </div>
    </div>`;

  wrap.querySelectorAll('[data-traj-range]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.trajRange = Number(btn.dataset.trajRange);
      renderBalanceAndLoansView(wrap, balData, loansData, onApply);
    });
  });
  wrap.querySelectorAll('[data-loan-refi]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) onApply('refinance_mortgage', { loan_id: Number(btn.dataset.loanRefi) });
    });
  });
  wrap.querySelectorAll('[data-credit-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      if (btn.dataset.creditAct === 'sbloc') onApply('draw_sbloc', { amount_local: 5000000 });
      else if (btn.dataset.creditAct === 'heloc') onApply('modern:cmd:draw_heloc', { amount_local: 5000000 });
      else if (btn.dataset.creditAct === 'reverse_mortgage') onApply('open_reverse_mortgage', {});
    });
  });
}

export function renderExtendedMarketsSection(extData, onApply) {
  if (!extData || !extData.items) return '';
  const items = extData.items || [];
  const bonds = items.filter((i) => i.group === 'bond').slice(0, 12);
  const deposits = items.filter((i) => i.group === 'deposit');
  const angels = items.filter((i) => i.group === 'angel_offer');
  const lps = items.filter((i) => i.group === 'lp_offer');

  const bondRows = bonds.map((b) => `
    <tr>
      <td class="bold">${esc(b.iso3)} · ${esc(b.country_name)}</td>
      <td class="num">${Number(b.yield_1y || 0).toFixed(2)}%</td>
      <td class="num">${Number(b.yield_5y || 0).toFixed(2)}%</td>
      <td class="num">${Number(b.yield_10y || 0).toFixed(2)}%</td>
      <td class="num">${esc(formatMoney(b.owned_value))}</td>
      <td><button class="cmd-btn" data-buy-bond="${esc(b.country_id)}" type="button">Buy 5Y</button></td>
    </tr>`).join('');

  const depRows = deposits.map((d) => `
    <tr>
      <td class="bold">${esc(d.iso3)} · ${esc(d.country_name)}</td>
      <td class="num">${esc(formatMoney(d.principal))}</td>
      <td class="num pos">${Number(d.annual_rate || 0).toFixed(2)}%</td>
      <td class="num">${d.tenor_months}m</td>
    </tr>`).join('');

  const altCards = [
    ...angels.map((a) => `<div class="sub-card"><div class="bold">${esc(a.deal_name)}</div><div class="muted small-note">Angel · ${esc(a.sector)} · Min ${esc(a.min_ticket)} · ${a.maturity_mo}m</div></div>`),
    ...lps.map((l) => `<div class="sub-card"><div class="bold">${esc(l.fund_name)}</div><div class="muted small-note">LP (${esc(l.strategy)}) · ${esc(l.sector)} · Min ${esc(l.min_commit)} · ${l.lockup_mo}m</div></div>`),
  ].join('');

  return `
    <div class="card divider-top">
      <div class="section-title">Sovereign Bonds &amp; Fixed-Term Deposits</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>Issuer</th><th class="num">1Y</th><th class="num">5Y</th><th class="num">10Y</th><th class="num">Held</th><th>Action</th></tr></thead>
          <tbody>${bondRows || '<tr><td colspan="6" class="muted">No bond markets listed.</td></tr>'}</tbody>
        </table>
      </div>
      ${deposits.length ? `
        <div class="section-title divider-top">Active Fixed-Term CDs</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>Bank / Country</th><th class="num">Principal</th><th class="num">APY</th><th class="num">Tenor</th></tr></thead>
            <tbody>${depRows}</tbody>
          </table>
        </div>` : ''}
      ${altCards ? `<div class="section-title divider-top">Private Angel &amp; VC/PE LP Deal Flow</div><div class="card-grid-2">${altCards}</div>` : ''}
    </div>`;
}

export function bindExtendedMarketsEvents(root, onApply) {
  if (!root || !onApply) return;
  root.querySelectorAll('[data-buy-bond]').forEach((btn) => {
    btn.addEventListener('click', () => {
      onApply('buy_bond', { country_id: Number(btn.dataset.buyBond), tenor_months: 60, amount: 500000 });
    });
  });
}

export function renderFIREPlannerEnhanced(meta, items) {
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
        <div class="section-title">Tax Jurisdiction Comparison</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>Jurisdiction</th><th class="num">Eff. PIT</th><th class="num">Eff. CGT</th><th class="num">FIRE Age</th></tr></thead>
            <tbody>${jRows}</tbody>
          </table>
        </div>
      </div>` : ''}`;
}
