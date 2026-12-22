/* HUD, Character Dossier, Compact Sparkline, Mini Markets, and 5-Pillar Vital Diagnostics (v2.7.0) */

import { state, $ } from './state.js';
import { safeBigInt, formatBigIntMinor, formatMoney, formatNominalMoney, esc } from './format.js';
import { t, humanizeEnum, formatCompactMoney } from './i18n_ui.js';
import { buildCompactSparklineSVG, buildAgingPortraitSVG } from './render_viz.js';

export function renderHUDAndDossier(ov, pf) {
  const ageUnit = state.lang === 'ru' ? ' лет' : 'y';
  const weatherBit = ov.seasonal_weather_label ? ` · ${ov.seasonal_weather_label}` : '';
  $('hud-identity').textContent = `${ov.date || '--'} · ${ov.age_years ?? 0}${ageUnit} · ${ov.city_name || '--'}${weatherBit}`;
  $('hud-identity').title = `${ov.full_name || ''} · ${ov.city_name || ''}, ${ov.country_name || ov.country_iso3 || ''}${weatherBit}`;

  const hp = Math.round(ov.health || 0);
  const st = Math.round(ov.stress || 0);
  const hpFill = $('hud-hp-bar');
  if (hpFill) {
    hpFill.style.width = `${Math.max(0, Math.min(100, hp))}%`;
    hpFill.className = `mini-bar-fill ${hp >= 60 ? 'healthy' : hp >= 35 ? 'caution' : 'critical'}`;
  }
  $('hud-hp-val').textContent = String(hp);

  const stFill = $('hud-st-bar');
  if (stFill) {
    stFill.style.width = `${Math.max(0, Math.min(100, st))}%`;
    stFill.className = `mini-bar-fill ${st >= 78 ? 'critical' : st >= 55 ? 'caution' : 'healthy'}`;
  }
  $('hud-st-val').textContent = String(st);

  $('hud-bw-val').textContent = `${ov.bandwidth_used ?? 0}/${ov.bandwidth_total ?? 100}`;
  const isReal2026 = (ov.display_price_basis || state.displayPriceBasis) === 'real_2026';
  const nwFull = isReal2026
    ? `${formatMoney(ov.net_worth_reserve)} (2026 real · Nominal: ${formatNominalMoney(ov.net_worth_reserve)})`
    : formatMoney(ov.net_worth_reserve);
  $('hud-nw-val').textContent = formatCompactMoney(ov.net_worth_reserve) + (isReal2026 ? ' [2026]' : '');
  $('hud-nw-val').title = nwFull;

  const portEl = $('dossier-portrait');
  if (portEl) portEl.innerHTML = buildAgingPortraitSVG(ov, state.lang);
  $('dossier-name').textContent = ov.custom_nickname ? `${ov.full_name || '--'} "${ov.custom_nickname}"` : (ov.full_name || '--');
  const stageLbl = ov.life_stage ? humanizeEnum(ov.life_stage) : '';
  const roleLbl = ov.career_title || (state.lang === 'ru' ? 'Без работы / учёба' : 'Student / Independent');
  $('dossier-sub').textContent = `${roleLbl} · ${ov.city_name || '--'}${weatherBit}`;

  const idBits = [ov.gender_identity, ov.romantic_orientation, stageLbl].filter(Boolean);
  if (Array.isArray(ov.discovered_gifts) && ov.discovered_gifts.length) {
    idBits.push(`✦ ${ov.discovered_gifts.map(humanizeEnum).join(', ')}`);
  }
  if (ov.childhood_dream_track) {
    idBits.push(`${ov.childhood_dream_fulfilled ? '★' : '◇'} ${humanizeEnum(ov.childhood_dream_track)}`);
  }
  if (ov.birth_registered === false) {
    idBits.push(state.lang === 'ru' ? '⚠ Рождение не зарегистрировано' : '⚠ Unregistered Birth');
  }
  if (ov.stateless_cohort_id) {
    idBits.push(state.lang === 'ru' ? `⚠ Без гражданства (${humanizeEnum(ov.stateless_cohort_id)})` : `⚠ Stateless (${humanizeEnum(ov.stateless_cohort_id)})`);
  }
  if (ov.social_stratum) {
    idBits.push(humanizeEnum(ov.social_stratum));
  }
  if (ov.traditional_livelihood_id) {
    idBits.push(humanizeEnum(ov.traditional_livelihood_id));
  }
  if (ov.active_war_kind) {
    idBits.push(state.lang === 'ru' ? '⚠ Региональный конфликт' : '⚠ Active Conflict');
  }
  $('dossier-meta').textContent = idBits.length
    ? idBits.join(' · ')
    : `${humanizeEnum(ov.lifestyle_tier)} · ${humanizeEnum(ov.housing_mode)}`;

  // v2.23.0 O2: Situational Micro-Moodlets emotional weather chips in Life HUD dossier.
  const metaEl = $('dossier-meta');
  if (metaEl && metaEl.parentElement) {
    let moodRow = $('dossier-moodlets');
    if (!moodRow) {
      moodRow = document.createElement('div');
      moodRow.id = 'dossier-moodlets';
      moodRow.className = 'moodlet-strip';
      metaEl.insertAdjacentElement('afterend', moodRow);
    }
    const chips = Array.isArray(ov.moodlets) ? ov.moodlets.slice(0, 4) : [];
    if (chips.length) {
      moodRow.classList.remove('hidden');
      moodRow.innerHTML = chips.map((c) => {
        const cls = Number(c.valence || 0) >= 0 ? 'pos' : 'warn';
        const dur = c.months_left > 0 ? ` · ${c.months_left}m` : '';
        return `<span class="pill ${cls}">${esc(c.label || humanizeEnum(c.kind))}${esc(dur)}</span>`;
      }).join('');
    } else {
      moodRow.classList.add('hidden');
      moodRow.innerHTML = '';
    }
  }

  document.querySelectorAll('.focus-pill').forEach((btn) => {
    const fKey = btn.dataset.focus;
    btn.classList.toggle('active', fKey === ov.focus);
    btn.textContent = t(`focus.${fKey}`, btn.textContent);
  });

  $('cf-cash').textContent = formatMoney(ov.cash_local);
  $('cf-in').textContent = formatMoney(ov.monthly_income);
  $('cf-out').textContent = formatMoney(ov.monthly_expenses);
  const netMinor = safeBigInt(ov.monthly_income) - safeBigInt(ov.monthly_expenses);
  $('cf-net').textContent = formatBigIntMinor(netMinor, ov.cash_local || ov.monthly_income);
  $('cf-net').className = `num bold ${netMinor >= 0n ? 'pos' : 'neg'}`;
  $('cf-equity').textContent = formatMoney(pf.total_equity_value);
  $('cf-debt').textContent = formatMoney(pf.total_debt_reserve);

  if (Array.isArray(pf.wealth_trajectory) && pf.wealth_trajectory.length > state.historyPts.length) {
    state.historyPts = pf.wealth_trajectory.slice(-240).map((pt) => ({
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
  if (!wrap) return;
  wrap.innerHTML = buildCompactSparklineSVG(state.historyPts.slice(-24));
}

export function renderMiniMarkets(markets) {
  const el = $('markets-mini');
  if (!el) return;
  const top = (markets || []).slice(0, 5);
  if (!top.length) {
    el.innerHTML = '<div class="muted small-note">—</div>';
    return;
  }
  el.innerHTML = top.map((m) => {
    const ch = Number(m.change_1m_pct || 0);
    const cls = ch >= 0 ? 'pos' : 'neg';
    const sign = ch >= 0 ? '+' : '';
    return `<div class="kv-row"><span>${esc(m.ticker || humanizeEnum(m.sector_id))}</span><span class="num">${esc(formatMoney(m.price))} <span class="${cls}">${sign}${ch.toFixed(1)}%</span></span></div>`;
  }).join('');
}

export function renderVitals(vs, onApply) {
  const el = $('vitals-inspector');
  if (!el) return;
  const bars = (vs && vs.bars) || [];
  let html = '';

  if (vs && vs.bio_age > 0) {
    const off = Number(vs.bio_age_offset || 0);
    const offCls = off <= 0 ? 'pos' : off >= 5 ? 'neg' : 'warn';
    const eq = Math.round(Number(vs.stress_equilibrium || 0));
    html += `
      <div class="vital-meta-strip">
        <span class="pill ${offCls}">Bio-Age ${Number(vs.bio_age).toFixed(1)} (${off >= 0 ? '+' : ''}${off.toFixed(1)}y)</span>
        <span class="pill">Eq. Stress ${eq}</span>
      </div>`;
  }

  html += bars.map((bar) => {
    const pct = bar.max > 0 ? Math.max(0, Math.min(100, (bar.value / bar.max) * 100)) : 0;
    const drivers = (bar.contributors || []).slice(0, 3).map((d) => {
      const sign = d.delta > 0 ? '+' : '';
      const cls = d.direction === 'positive' ? 'pos' : d.direction === 'negative' ? 'neg' : 'muted';
      return `<div class="driver-line"><span>${esc((d.label && d.label.text) || '')}</span><span class="num ${cls}">${sign}${Number(d.delta || 0).toFixed(1)}</span></div>`;
    }).join('');
    return `
      <div class="vital-card ${esc(bar.status || 'healthy')}">
        <div class="kv-row"><span class="bold">${esc((bar.label && bar.label.text) || humanizeEnum(bar.id))}</span><span class="num">${Math.round(bar.value || 0)}/${Math.round(bar.max || 100)}</span></div>
        <div class="bar-track"><div class="bar-fill ${esc(bar.status || 'healthy')}" style="width:${pct.toFixed(1)}%"></div></div>
        ${drivers}
      </div>`;
  }).join('');

  if (vs && (vs.resilience_score || (vs.relief_habituation && vs.relief_habituation.length))) {
    const habs = (vs.relief_habituation || []).slice(0, 4).map((h) => {
      const pct = h.delta !== undefined && h.delta !== null ? Math.round(Number(h.delta)) : 100;
      return `<div class="driver-line"><span>${esc((h.label && h.label.text) || humanizeEnum(h.category))}</span><span class="num muted">${pct}%</span></div>`;
    }).join('');
    html += `
      <div class="vital-pillar">
        <div class="kv-row"><span class="bold">Resilience</span><span class="num accent">${Math.round(vs.resilience_score || 0)}/100</span></div>
        ${vs.coping_summary && vs.coping_summary.text ? `<div class="muted small-note">${esc(vs.coping_summary.text)}</div>` : ''}
        ${habs}
      </div>`;
  }

  const rems = (vs && vs.remediations) || [];
  const availRems = rems.filter((r) => r.available && r.command_type).slice(0, 3);
  if (availRems.length) {
    html += `
      <div class="vital-rems">
        ${availRems.map((r, i) => `<button class="cmd-btn" data-rem-idx="${i}" type="button" title="${esc(r.subtitle || '')}">${esc(r.label)}</button>`).join('')}
      </div>`;
  }

  el.innerHTML = html;
  if (onApply && availRems.length) {
    el.querySelectorAll('[data-rem-idx]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const r = availRems[Number(btn.dataset.remIdx)];
        let payload = {};
        try { if (r.payload_json) payload = JSON.parse(r.payload_json); } catch { payload = {}; }
        onApply(r.command_type, payload);
      });
    });
  }
}
