/* Power & Shadows Operations Panel: Secrets, Crime & Syndicate, Civic Politics, Inventory & Items (v2.6.0) */

import { $ } from './state.js';
import { esc, formatMoney } from './format.js';

export function renderPowerPanel(sub, data, onApply) {
  const wrap = $('power-content');
  if (!wrap) return;
  document.querySelectorAll('[data-power-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.powerSub === sub);
  });
  if (!data) {
    wrap.innerHTML = '<p class="muted">Loading operations telemetry…</p>';
    return;
  }
  const m = data.meta || {};
  const items = data.items || [];

  if (sub === 'secrets') {
    const own = items.filter((r) => r.group === 'own');
    const lev = items.filter((r) => r.group === 'leverage');
    const ownRows = own.map((r) => `
      <tr>
        <td class="bold">${esc(r.kind)}</td>
        <td class="num"><span class="pill ${Number(r.severity) >= 75 ? 'pill-crit' : 'warn'}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
        <td>${r.exposed ? '<span class="neg bold">EXPOSED</span>' : '<span class="muted">CONCEALED</span>'}</td>
        <td>${!r.exposed ? `<button class="cmd-btn" data-pow-cmd="negotiate_nda" data-pow-id="${esc(r.id)}" type="button">[Negotiate NDA]</button>` : '—'}</td>
      </tr>`).join('');
    const levRows = lev.map((r) => `
      <tr>
        <td class="bold">${esc(r.target_name || r.target_id)}</td>
        <td>${esc(r.kind)}</td>
        <td class="num"><span class="pill ${Number(r.severity) >= 75 ? 'pill-crit' : 'warn'}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
        <td>
          <button class="cmd-btn" data-pow-cmd="demand_blackmail" data-pow-id="${esc(r.id)}" type="button">[Blackmail]</button>
          <button class="cmd-btn" data-pow-cmd="leak_to_press" data-pow-id="${esc(r.id)}" type="button">[Leak]</button>
        </td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Own Vulnerabilities</div><div class="kpi-val warn">${esc(String(m.own_count ?? 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Leverage Dossiers</div><div class="kpi-val accent">${esc(String(m.leverage_count ?? 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Active Ops</div><div class="kpi-val">${esc(String(m.active_ops_count ?? 0))}</div></div>
      </div>
      <div class="section-title">OWN VULNERABILITIES</div>
      <table class="data-table">
        <thead><tr><th>Secret Kind</th><th class="num">Severity</th><th>Status</th><th>Action</th></tr></thead>
        <tbody>${ownRows || '<tr><td colspan="4" class="muted">No personal compromising secrets recorded.</td></tr>'}</tbody>
      </table>
      <div class="section-title divider-top">LEVERAGE DOSSIERS ON NPCS</div>
      <table class="data-table">
        <thead><tr><th>Target</th><th>Kind</th><th class="num">Severity</th><th>Operations</th></tr></thead>
        <tbody>${levRows || '<tr><td colspan="4" class="muted">No kompromat or leverage dossiers acquired yet.</td></tr>'}</tbody>
      </table>`;
  } else if (sub === 'crime') {
    const heat = Number(m.heat ?? 0);
    const rows = items.map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td>Tier ${esc(String(r.tier ?? 1))}</td>
        <td class="num pos">${esc(String(r.success_odds ?? 0))}%</td>
        <td class="num neg">${esc(String(r.arrest_risk ?? 0))}%</td>
        <td>${r.available ? `<button class="cmd-btn" data-pow-cmd="commit_offense" data-pow-id="${esc(r.id)}" type="button">[Execute]</button>` : '<span class="muted">Locked</span>'}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Legal Status</div><div class="kpi-val ${String(m.legal_status).toLowerCase() === 'clean' ? 'pos' : 'warn'}">${esc(m.legal_status || 'Clean')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Illicit Heat</div><div class="kpi-val ${heat >= 50 ? 'neg' : 'warn'}">${esc(String(heat))}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Syndicate Rank</div><div class="kpi-val accent">${esc(m.syndicate_rank || 'None')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Convictions</div><div class="kpi-val">${esc(String(m.convictions ?? 0))}</div></div>
        ${Number(m.prison_months_left) > 0 ? `<div class="kpi-box"><div class="kpi-lbl">Prison Left</div><div class="kpi-val neg">${esc(String(m.prison_months_left))}m</div></div>` : ''}
      </div>
      <table class="data-table">
        <thead><tr><th>Operation</th><th>Tier</th><th class="num">Success</th><th class="num">Arrest Risk</th><th>Action</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="5" class="muted">No illicit operations available at current age/status.</td></tr>'}</tbody>
      </table>`;
  } else if (sub === 'civic') {
    const approval = Number(m.approval ?? 0);
    const rows = items.map((r) => `
      <tr>
        <td class="bold">Rung ${esc(String(r.rung))}</td>
        <td>${esc(r.title)}</td>
        <td class="num">${esc(r.salary_text || '—')}</td>
        <td><span class="pill ${r.eligible ? 'pos' : ''}">${esc(r.status || (r.eligible ? 'ELIGIBLE' : 'LOCKED'))}</span></td>
        <td>${r.eligible ? `<button class="cmd-btn cmd-primary" data-pow-cmd="declare_candidacy" data-pow-rung="${esc(String(r.rung))}" type="button">[Campaign]</button>` : '—'}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Track</div><div class="kpi-val">${esc(m.civic_track || '—')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Office</div><div class="kpi-val accent">${esc(m.title || 'Private Citizen')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Approval</div><div class="kpi-val ${approval >= 50 ? 'pos' : 'warn'}">${esc(String(approval))}%</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Campaign</div><div class="kpi-val">${m.campaign_active ? 'ACTIVE' : 'IDLE'}</div></div>
      </div>
      <table class="data-table">
        <thead><tr><th>Rung</th><th>Office</th><th class="num">Stipend</th><th>Status</th><th>Action</th></tr></thead>
        <tbody>${rows || '<tr><td colspan="5" class="muted">Civic ladder unavailable for current jurisdiction.</td></tr>'}</tbody>
      </table>`;
  } else if (sub === 'items') {
    const owned = items.filter((r) => r.group === 'owned');
    const catalog = items.filter((r) => r.group === 'catalog');
    const ownedRows = owned.map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.category)}</td>
        <td class="num pos">${esc(formatMoney(r.resale))}</td>
        <td class="num muted">${esc(r.upkeep || '—')}</td>
        <td><button class="cmd-btn" data-pow-cmd="sell_item" data-pow-eid="${esc(r.entity_id)}" type="button">[Sell]</button></td>
      </tr>`).join('');
    const catRows = catalog.map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(r.category)}</td>
        <td class="num">${esc(formatMoney(r.price))}</td>
        <td class="num muted">${esc(formatMoney(r.upkeep))}/mo</td>
        <td>${r.owned ? '<span class="pill pos">OWNED</span>' : `<button class="cmd-btn cmd-primary" data-pow-cmd="buy_item" data-pow-def="${esc(r.def_id)}" type="button">[Buy]</button>`}</td>
      </tr>`).join('');
    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Owned Assets</div><div class="kpi-val">${esc(String(m.owned_count ?? 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Catalog Items</div><div class="kpi-val">${esc(String(m.catalog_count ?? 0))}</div></div>
      </div>
      <div class="section-title">OWNED PERSONAL ITEMS &amp; HEIRLOOMS</div>
      <table class="data-table">
        <thead><tr><th>Item</th><th>Category</th><th class="num">Resale</th><th class="num">Upkeep</th><th>Action</th></tr></thead>
        <tbody>${ownedRows || '<tr><td colspan="5" class="muted">No durable personal items owned yet.</td></tr>'}</tbody>
      </table>
      <div class="section-title divider-top">ACQUISITION CATALOG</div>
      <table class="data-table">
        <thead><tr><th>Item</th><th>Category</th><th class="num">Price</th><th class="num">Monthly Upkeep</th><th>Action</th></tr></thead>
        <tbody>${catRows || '<tr><td colspan="5" class="muted">Catalog empty.</td></tr>'}</tbody>
      </table>`;
  }

  wrap.querySelectorAll('[data-pow-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const cmd = btn.dataset.powCmd;
      if (!onApply) return;
      if (cmd === 'negotiate_nda') {
        onApply(cmd, { secret_id: btn.dataset.powId, payment_mode: 'lump_sum' });
      } else if (cmd === 'leak_to_press') {
        onApply(cmd, { secret_id: btn.dataset.powId, anonymous: true });
      } else if (cmd === 'demand_blackmail') {
        onApply(cmd, { secret_id: btn.dataset.powId, demand_kind: 'cash' });
      } else if (cmd === 'commit_offense') {
        onApply(cmd, { offense_id: btn.dataset.powId });
      } else if (cmd === 'declare_candidacy') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung) });
      } else if (cmd === 'sell_item') {
        onApply(cmd, { item_id: Number(btn.dataset.powEid) });
      } else if (cmd === 'buy_item') {
        onApply(cmd, { item_def_id: btn.dataset.powDef });
      }
    });
  });
}
