/* Capital & State Endgame Panel: Family Office 2/20, Geopolitics & Sanctions, Remittances, SFC Ledger (v2.6.0) */

import { $, state } from './state.js';
import { esc, formatMoney } from './format.js';

export function renderCapitalPanel(sub, data, onApply) {
  const wrap = $('capital-content');
  if (!wrap) return;
  document.querySelectorAll('[data-capital-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.capitalSub === sub);
  });
  if (!data) {
    wrap.innerHTML = '<p class="muted">Loading capital telemetry…</p>';
    return;
  }
  const m = data.meta || {};
  const items = data.items || [];

  if (sub === 'fo') {
    const active = Boolean(m.active);
    const tierLabel = active ? (m.tier || 'Single Family Office') : 'Not Established';
    const stratLabel = m.strategy || '—';
    const canUpgrade = Boolean(m.can_upgrade_mfo);
    wrap.innerHTML = `
      <div class="section-header-row">
        <strong>FAMILY OFFICE (2/20 GP/LP) · ${esc(tierLabel)}</strong>
        <span class="pill pill-accent">${esc(stratLabel)}</span>
      </div>
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Total AUM</div><div class="kpi-val pos">${esc(formatMoney(m.aum))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">GP Capital</div><div class="kpi-val">${esc(formatMoney(m.gp_capital))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">External LP</div><div class="kpi-val accent">${esc(formatMoney(m.lp_capital))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">High Water Mark</div><div class="kpi-val">${esc(formatMoney(m.hwm))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Accrued 20% Carry</div><div class="kpi-val pos">${esc(formatMoney(m.accrued_carry))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Monthly OpEx</div><div class="kpi-val neg">${esc(formatMoney(m.monthly_opex))}</div></div>
      </div>
      <div class="modal-btn-row">
        ${!active ? '<button class="cmd-btn cmd-primary" data-cap-act="establish_fo" type="button">[Establish Single Family Office]</button>' : ''}
        ${active ? '<button class="cmd-btn" data-cap-act="fund_fo" type="button">[Contribute GP Capital (+$1M)]</button>' : ''}
        ${active && canUpgrade ? '<button class="cmd-btn cmd-primary" data-cap-act="raise_lp" type="button">[Raise External LP Capital (MFO)]</button>' : ''}
        ${active ? '<button class="cmd-btn" data-cap-act="withdraw_fo" type="button">[Withdraw GP Capital ($500K)]</button>' : ''}
      </div>
      <p class="muted">Single Family Offices manage proprietary capital; Multi-Family Offices (MFO) unlock external LP mandates under 2% management / 20% carry over High Water Mark.</p>`;
  } else if (sub === 'geo') {
    const edges = items.filter((r) => r.kind !== 'frozen_escrow');
    const escrows = items.filter((r) => r.kind === 'frozen_escrow');
    const edgeRows = edges.map((r) => `
      <tr>
        <td class="bold">${esc(r.from_iso3)} ↔ ${esc(r.to_iso3)}</td>
        <td>${esc(r.kind)}</td>
        <td class="num">${esc(String(r.strength ?? 0))}</td>
      </tr>`).join('');
    const escrowRows = escrows.map((r) => `
      <tr>
        <td class="bold">${esc(r.currency)}</td>
        <td class="num warn">${esc(formatMoney(r.amount))}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Active Corridors</div><div class="kpi-val">${esc(String(m.edges_count ?? 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Frozen Assets</div><div class="kpi-val ${m.has_frozen_assets ? 'neg' : 'pos'}">${m.has_frozen_assets ? 'FROZEN' : 'CLEAR'}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Frozen Offshore</div><div class="kpi-val warn">${esc(formatMoney(m.frozen_offshore))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Escrow Total</div><div class="kpi-val accent">${esc(formatMoney(m.escrow_total))}</div></div>
      </div>
      <table class="data-table">
        <thead><tr><th>Corridor</th><th>Regime / Relation</th><th class="num">Strength</th></tr></thead>
        <tbody>${edgeRows || '<tr><td colspan="3" class="muted">No active bilateral geopolitical alerts affecting your holdings.</td></tr>'}</tbody>
      </table>
      ${escrows.length ? `
        <div class="section-title divider-top">FROZEN ESCROW BY CURRENCY</div>
        <table class="data-table">
          <thead><tr><th>Currency</th><th class="num">Escrow Balance</th></tr></thead>
          <tbody>${escrowRows}</tbody>
        </table>` : ''}`;
  } else if (sub === 'remit') {
    const rows = items.map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.relation)}</td>
        <td>${esc(r.country_iso3)}</td>
        <td class="num">${esc(String(r.fee_bps ?? 0))} bps</td>
        <td class="num">${esc(formatMoney(r.active_monthly))}</td>
        <td><span class="pill ${r.blocked ? 'pill-crit' : 'pos'}">${r.blocked ? 'BLOCKED' : esc(r.sponsorship || 'OPEN')}</span></td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Kin Abroad</div><div class="kpi-val">${esc(String(m.recipients_count ?? 0))}</div></div>
      </div>
      <table class="data-table">
        <thead><tr><th>Recipient</th><th>Relation</th><th>ISO3</th><th class="num">Fee</th><th class="num">Monthly Wire</th><th>Status / Visa</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="6" class="muted">No cross-border family remittance corridors active.</td></tr>'}</tbody>
      </table>`;
  } else if (sub === 'ledger') {
    const conserved = Boolean(m.conserved);
    const rows = items.map((r) => `
      <tr>
        <td class="bold">${esc(r.resource)}</td>
        <td class="num bold">${esc(formatMoney(r.balance))}</td>
        <td class="num muted">${r.fx_rate ? Number(r.fx_rate).toFixed(4) : '1.0000'}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Conservation</div><div class="kpi-val ${conserved ? 'pos' : 'neg'}">${conserved ? 'BALANCED ($0.00 drift)' : 'DRIFT ALERT'}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Net Worth</div><div class="kpi-val pos">${esc(formatMoney(m.net_worth_reserve))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Equity Portfolio</div><div class="kpi-val accent">${esc(formatMoney(m.equity_reserve))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Total Debt</div><div class="kpi-val warn">${esc(formatMoney(m.total_debt_reserve))}</div></div>
      </div>
      <table class="data-table">
        <thead><tr><th>Resource / Currency</th><th class="num">Actor Balance</th><th class="num">FX per Reserve</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="3" class="muted">No active ledger balances.</td></tr>'}</tbody>
      </table>
      <div class="sfc-audit-bar">
        <span>SFC Double-Entry Invariant · <code>Ledger.VerifyConservation()</code> · ${esc(String(m.resource_count ?? 0))} active currencies</span>
        <span class="pill ${conserved ? 'pos' : 'pill-crit'}">${conserved ? 'VERIFIED OK' : esc(m.conservation_error || 'ERROR')}</span>
      </div>`;
  }

  wrap.querySelectorAll('[data-cap-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!state.bundle || !state.bundle.overview || !onApply) return;
      const act = btn.dataset.capAct;
      if (act === 'establish_fo') {
        onApply('modern:cmd:establish_family_office', {});
      } else if (act === 'fund_fo') {
        onApply('modern:cmd:fund_family_office', { amount: 100000000 });
      } else if (act === 'withdraw_fo') {
        onApply('modern:cmd:fund_family_office', { amount: 50000000, withdraw: true });
      } else if (act === 'raise_lp') {
        onApply('modern:cmd:raise_fo_lp_capital', { target_lp_amount: 500000000 });
      }
    });
  });
}
