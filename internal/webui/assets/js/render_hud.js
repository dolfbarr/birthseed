/* HUD, Character Dossier, Cashflow, Trajectory SVG, Mini Markets, and Vital Diagnostics renderers */

import { state, $ } from './state.js';
import { safeBigInt, formatBigIntMinor, formatMoney, meter4, esc } from './format.js';

export function renderHUDAndDossier(ov, pf) {
  $('hud-identity').textContent = `${ov.date || '--'} · Age ${ov.age_years ?? 0} · ${ov.city_name || '--'}, ${ov.country_iso3 || '--'}`;
  const hp = Math.round(ov.health || 0);
  const st = Math.round(ov.stress || 0);
  $('hud-hp-meter').textContent = meter4(hp);
  $('hud-hp-meter').className = `meter ${hp >= 60 ? 'pos' : hp >= 35 ? 'warn' : 'neg'}`;
  $('hud-hp-val').textContent = String(hp);
  $('hud-st-meter').textContent = meter4(st);
  $('hud-st-meter').className = `meter ${st >= 78 ? 'neg' : st >= 55 ? 'warn' : 'pos'}`;
  $('hud-st-val').textContent = String(st);
  $('hud-bw-val').textContent = `${ov.bandwidth_used ?? 0}/${ov.bandwidth_total ?? 100}`;
  $('hud-nw-val').textContent = formatMoney(ov.net_worth_reserve);

  $('dossier-name').textContent = ov.full_name || '--';
  $('dossier-sub').textContent = `${ov.career_title || 'Unemployed / Student'} · ${ov.city_name || '--'}`;
  $('dossier-meta').textContent = `Lifestyle: [${ov.lifestyle_tier || 'standard'}] · Housing: [${ov.housing_mode || 'default'}]`;
  document.querySelectorAll('.focus-pill').forEach((btn) => {
    btn.classList.toggle('active', btn.dataset.focus === ov.focus);
  });

  $('cf-cash').textContent = formatMoney(ov.cash_local);
  $('cf-in').textContent = formatMoney(ov.monthly_income);
  $('cf-out').textContent = formatMoney(ov.monthly_expenses);
  const netMinor = safeBigInt(ov.monthly_income) - safeBigInt(ov.monthly_expenses);
  $('cf-net').textContent = formatBigIntMinor(netMinor, ov.cash_local || ov.monthly_income);
  $('cf-net').className = `bold ${netMinor >= 0n ? 'pos' : 'neg'}`;
  $('cf-equity').textContent = formatMoney(pf.total_equity_value);
  $('cf-debt').textContent = formatMoney(pf.total_debt_reserve);
  if (Array.isArray(pf.wealth_trajectory) && pf.wealth_trajectory.length > state.historyPts.length) {
    state.historyPts = pf.wealth_trajectory.slice(-60).map((pt) => ({
      tick: pt.tick,
      date: pt.label || '',
      nw: Number(pt.value || 0),
      hp: pt.health !== undefined && pt.health !== null ? Number(pt.health) : Number(ov.health || 0),
      st: pt.stress !== undefined && pt.stress !== null ? Number(pt.stress) : Number(ov.stress || 0),
    }));
  }
}

export function renderTrajectorySVG() {
  const wrap = $('svg-chart-wrap');
  const pts = state.historyPts;
  if (!pts.length) {
    wrap.innerHTML = '<div class="muted">No telemetry yet</div>';
    return;
  }
  const w = 280;
  const h = 90;
  const pad = 6;
  const xs = (i) => pts.length === 1 ? w / 2 : pad + (i / (pts.length - 1)) * (w - pad * 2);
  const nwVals = pts.map((p) => p.nw);
  const minNW = Math.min(...nwVals);
  const maxNW = Math.max(...nwVals, minNW + 1);
  const yNW = (v) => h - pad - ((v - minNW) / (maxNW - minNW)) * (h - pad * 2);
  const yPct = (v) => h - pad - (Math.max(0, Math.min(100, v)) / 100) * (h - pad * 2);

  const poly = (fn) => pts.map((p, i) => `${xs(i).toFixed(1)},${fn(p).toFixed(1)}`).join(' ');
  const last = pts[pts.length - 1];
  const lastX = xs(pts.length - 1).toFixed(1);
  const singleLine = pts.length === 1
    ? `<line x1="${pad}" y1="${yNW(last.nw).toFixed(1)}" x2="${w - pad}" y2="${yNW(last.nw).toFixed(1)}" stroke="var(--positive)" stroke-width="2" />
       <line x1="${pad}" y1="${yPct(last.hp).toFixed(1)}" x2="${w - pad}" y2="${yPct(last.hp).toFixed(1)}" stroke="var(--accent)" stroke-width="1.5" />
       <line x1="${pad}" y1="${yPct(last.st).toFixed(1)}" x2="${w - pad}" y2="${yPct(last.st).toFixed(1)}" stroke="var(--warning)" stroke-width="1.5" />`
    : `<polyline fill="none" stroke="var(--positive)" stroke-width="2" points="${poly((p) => yNW(p.nw))}" />
       <polyline fill="none" stroke="var(--accent)" stroke-width="1.5" points="${poly((p) => yPct(p.hp))}" />
       <polyline fill="none" stroke="var(--warning)" stroke-width="1.5" points="${poly((p) => yPct(p.st))}" />`;
  wrap.innerHTML = `
    <svg viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" role="img" aria-label="Wealth, Health, Stress Trajectory">
      <line x1="0" y1="${h / 2}" x2="${w}" y2="${h / 2}" stroke="var(--border)" stroke-width="1" stroke-dasharray="3,3" />
      ${singleLine}
      <circle cx="${lastX}" cy="${yNW(last.nw).toFixed(1)}" r="3" fill="var(--positive)" />
      <circle cx="${lastX}" cy="${yPct(last.hp).toFixed(1)}" r="2.5" fill="var(--accent)" />
      <circle cx="${lastX}" cy="${yPct(last.st).toFixed(1)}" r="2.5" fill="var(--warning)" />
    </svg>`;
}

export function renderMiniMarkets(markets) {
  const el = $('markets-mini');
  const top = markets.slice(0, 5);
  if (!top.length) {
    el.innerHTML = '<div class="muted">No markets active.</div>';
    return;
  }
  el.innerHTML = top.map((m) => {
    const ch = Number(m.change_1m_pct || 0);
    const cls = ch >= 0 ? 'pos' : 'neg';
    const sign = ch >= 0 ? '+' : '';
    return `<div class="kv-row"><span>${esc(m.ticker || m.sector_id)}</span><span>${esc(formatMoney(m.price))} <span class="${cls}">${sign}${ch.toFixed(1)}%</span></span></div>`;
  }).join('');
}

export function renderVitals(vs) {
  const el = $('vitals-inspector');
  const bars = vs.bars || [];
  let html = bars.map((bar) => {
    const pct = bar.max > 0 ? Math.max(0, Math.min(100, (bar.value / bar.max) * 100)) : 0;
    const drivers = (bar.contributors || []).slice(0, 3).map((d) => {
      const sign = d.delta > 0 ? '+' : '';
      const cls = d.direction === 'positive' ? 'pos' : d.direction === 'negative' ? 'neg' : 'muted';
      return `<div class="driver-line"><span>${esc((d.label && d.label.text) || '')}</span><span class="${cls}">${sign}${Number(d.delta || 0).toFixed(1)}</span></div>`;
    }).join('');
    return `
      <div class="vital-card ${esc(bar.status || 'healthy')}">
        <div class="kv-row"><span class="bold">${esc((bar.label && bar.label.text) || bar.id)}</span><span>${Math.round(bar.value || 0)}/${Math.round(bar.max || 100)}</span></div>
        <div class="bar-track"><div class="bar-fill ${esc(bar.status || 'healthy')}" style="width:${pct.toFixed(1)}%"></div></div>
        ${drivers}
      </div>
    `;
  }).join('');
  if (vs.resilience_score || (vs.relief_habituation && vs.relief_habituation.length)) {
    const habs = (vs.relief_habituation || []).slice(0, 4).map((h) => {
      const pct = h.delta !== undefined && h.delta !== null ? Math.round(Number(h.delta)) : Math.round((h.efficacy_mult || 1) * 100);
      return `<div class="driver-line"><span>${esc((h.label && h.label.text) || h.category || '')}</span><span class="muted">${pct}%</span></div>`;
    }).join('');
    html += `
      <div class="vital-pillar">
        <div class="kv-row"><span class="bold">Resilience</span><span class="accent">${Math.round(vs.resilience_score || 0)}/100</span></div>
        ${vs.coping_summary && vs.coping_summary.text ? `<div class="muted">${esc(vs.coping_summary.text)}</div>` : ''}
        ${habs}
      </div>
    `;
  }
  el.innerHTML = html;
}
