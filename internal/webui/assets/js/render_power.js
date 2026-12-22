/* Power & Shadows Operations Panel: Secrets, Crime & Syndicate, Civic Politics, Inventory & Items (v2.6.0) */

import { $, state } from './state.js';
import { esc, formatMoney } from './format.js';

export function renderPowerPanel(sub, data, onApply, extra = {}) {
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
  const ru = state.lang === 'ru';
  const isClassroom = state.contentFilter === 'classroom';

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

    let streetHTML = '';
    const gar = extra.garage;
    const garVehs = (gar && gar.items) || [];
    if (!isClassroom && gar && !(gar.meta && gar.meta.classroom_suppressed) && garVehs.length > 0) {
      const svRows = garVehs.map((v) => `
        <tr>
          <td class="bold">${esc(v.name)}</td>
          <td class="num">${Math.round(v.condition || 0)}%</td>
          <td class="num">T${v.tuning_tier || 0}</td>
          <td>${v.can_street_race ? `<button class="cmd-btn" data-pow-cmd="enter_street_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? '[Уличная гонка $1,000]' : '[Street Race $1,000]')}</button>` : '<span class="muted">—</span>'}</td>
        </tr>`).join('');
      streetHTML = `
        <div class="card divider-top" id="street-racing-panel">
          <div class="section-title">${esc(ru ? 'ПОДПОЛЬНЫЕ УЛИЧНЫЕ ГОНКИ' : 'UNDERGROUND STREET RACING')}</div>
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th class="num">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="num">${esc(ru ? 'Тюнинг' : 'Tune')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${svRows}</tbody>
          </table>
        </div>`;
    }

    let gambleHTML = '';
    const gam = extra.gambling;
    const gm = (gam && gam.meta) || {};
    const gProfs = (gam && gam.items) || [];
    if (!isClassroom && gam && !gm.classroom_suppressed) {
      const profBtns = gProfs.map((pr) => `
        <button class="cmd-btn" data-pow-cmd="gamble_session" data-pow-prof="${esc(pr.id)}" data-pow-stake="${esc(String(Math.max(Number(pr.min_stake_usd || 10000), 10000)))}" type="button"${gm.eligible ? '' : ' disabled'}>${esc(pr.label)}</button>
      `).join('');
      gambleHTML = `
        <div class="card divider-top" id="regulated-gambling-panel">
          <div class="kv-row">
            <div class="section-title">${esc(ru ? 'РЕГУЛИРУЕМЫЕ АЗАРТНЫЕ ИГРЫ (ОТРИЦАТЕЛЬНОЕ МАТОЖИДАНИЕ)' : 'REGULATED GAMBLING (STRICTLY NEGATIVE EV)')}</div>
            <span class="pill ${gm.compulsion_active ? 'pill-crit' : gm.self_excluded ? 'pos' : ''}">${gm.self_excluded ? esc(ru ? `Самоисключение: ${gm.self_excluded_months}м` : `Self-Excluded: ${gm.self_excluded_months}m`) : esc(`${ru ? 'Риск' : 'Compulsion'} ${Math.round(gm.compulsion_risk || 0)}/100`)}</span>
          </div>
          <div class="kpi-strip">
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Сессий / мес' : 'Sessions / mo')}</div><div class="kpi-val">${esc(String(gm.monthly_sessions ?? 0))}/${esc(String(gm.max_monthly_sessions ?? 6))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Всего ставок' : 'Total Wagered')}</div><div class="kpi-val">${esc(formatMoney(gm.total_wagered))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Всего выплат' : 'Total Won')}</div><div class="kpi-val">${esc(formatMoney(gm.total_won))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Возраст' : 'Legal Age')}</div><div class="kpi-val">${gm.jurisdiction_legal ? `${esc(String(gm.min_gambling_age ?? 18))}+` : esc(ru ? 'Запрещено' : 'Banned')}</div></div>
          </div>
          <div class="action-row">
            ${profBtns}
            <button class="cmd-btn cmd-primary" data-pow-cmd="toggle_gambling_self_exclusion" type="button">${esc(ru ? 'Самоисключение (12м + терапия)' : 'Self-Exclude (12m + Therapy)')}</button>
          </div>
        </div>`;
    }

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
      </table>
      ${streetHTML}
      ${gambleHTML}`;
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

    const gar = extra.garage;
    const gm = (gar && gar.meta) || {};
    const gVehs = (gar && gar.items) || [];
    const garRows = gVehs.map((v) => {
      const tradeTarget = v.item_id === 'commuter_car' ? 'ev_crossover' : 'commuter_car';
      return `
      <tr>
        <td class="bold">${esc(v.name)}</td>
        <td>${esc(v.kind_label || v.kind)}</td>
        <td class="num">${Math.round(v.condition || 0)}%</td>
        <td class="num">T${v.tuning_tier || 0}</td>
        <td class="num pos">${esc(formatMoney(v.trade_in_credit))}</td>
        <td class="num">${v.wins || 0}/${v.races_entered || 0}</td>
        <td>
          ${v.can_maintain ? `<button class="cmd-btn" data-pow-cmd="maintain_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? '[ТО]' : '[Maintain]')}</button>` : ''}
          ${v.can_tune ? `<button class="cmd-btn" data-pow-cmd="tune_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? '[Тюнинг]' : '[Tune]')}</button>` : ''}
          ${v.can_circuit_race ? `<button class="cmd-btn cmd-primary" data-pow-cmd="enter_circuit_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? '[Трек]' : '[Circuit]')}</button>` : ''}
          <button class="cmd-btn" data-pow-cmd="trade_in_vehicle" data-pow-vid="${esc(v.id)}" data-pow-target="${esc(tradeTarget)}" type="button">${esc(ru ? '[Трейд-ин 65%]' : '[Trade-In 65%]')}</button>
        </td>
      </tr>`;
    }).join('');
    const garageHTML = gar ? `
      <div class="card divider-top" id="garage-motorsport-panel">
        <div class="kv-row">
          <div class="section-title">${esc(ru ? 'ГАРАЖ И АВТОСПОРТ' : 'GARAGE & MOTORSPORT')}</div>
          <span class="pill">${esc(String(gm.country_iso3 || ''))} · ${esc(ru ? `Авто ${gm.min_car_license_age || 18}+ / Мопед ${gm.min_moped_license_age || 16}+` : `Car ${gm.min_car_license_age || 18}+ / Moped ${gm.min_moped_license_age || 16}+`)}${gm.license_suspended ? ` · ${esc(ru ? `Лишение ${gm.suspended_months_left}м` : `Suspended ${gm.suspended_months_left}m`)}` : ''}</span>
        </div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Гараж' : 'Vehicles')}</div><div class="kpi-val">${esc(String(gm.vehicle_count ?? 0))}/${esc(String(gm.max_vehicles ?? 24))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Хранение/мес' : 'Storage/mo')}</div><div class="kpi-val">${esc(formatMoney(gm.monthly_storage))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Победы (трек)' : 'Circuit Wins')}</div><div class="kpi-val pos">${esc(String(gm.career_circuit_wins ?? 0))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Призовые' : 'Race Purses')}</div><div class="kpi-val accent">${esc(formatMoney(gm.total_race_purses))}</div></div>
        </div>
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th>${esc(ru ? 'Класс' : 'Kind')}</th><th class="num">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="num">${esc(ru ? 'Тюн.' : 'Tune')}</th><th class="num">${esc(ru ? 'Трейд-ин 65%' : 'Trade-In 65%')}</th><th class="num">${esc(ru ? 'Поб/Гон' : 'W/R')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead>
          <tbody>${garRows || `<tr><td colspan="7" class="muted">${esc(ru ? 'В гараже пока нет автомобилей или мотоциклов.' : 'No cars or motorcycles in garage yet.')}</td></tr>`}</tbody>
        </table>
      </div>` : '';

    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">Owned Assets</div><div class="kpi-val">${esc(String(m.owned_count ?? 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">Catalog Items</div><div class="kpi-val">${esc(String(m.catalog_count ?? 0))}</div></div>
      </div>
      ${garageHTML}
      <div class="section-title divider-top">OWNED PERSONAL ITEMS &amp; HEIRLOOMS</div>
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
      } else if (cmd === 'maintain_vehicle' || cmd === 'tune_vehicle') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid });
      } else if (cmd === 'enter_circuit_race') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid, tier: 'amateur' });
      } else if (cmd === 'trade_in_vehicle') {
        onApply(cmd, { trade_in_vehicle_id: btn.dataset.powVid, target_item_def_id: btn.dataset.powTarget });
      } else if (cmd === 'enter_street_race') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid, wager_usd: 100000 });
      } else if (cmd === 'gamble_session') {
        onApply(cmd, { game_profile: btn.dataset.powProf, stake_usd: Number(btn.dataset.powStake || 10000) });
      } else if (cmd === 'toggle_gambling_self_exclusion') {
        onApply(cmd, { months: 12, start_therapy: true });
      }
    });
  });
}
