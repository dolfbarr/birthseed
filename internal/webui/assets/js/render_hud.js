/* HUD Identity, Character Dossier, 24m Trend & Vital Delta, Prominent Monthly Focus, Mini Markets & Right-Pane Vitals */

import { state, $ } from './state.js';
import { safeBigInt, formatBigIntMinor, formatMoney, formatNominalMoney, formatAge, formatMonths, esc } from './format.js';
import { t, icon, humanizeEnum, formatCompactMoney, infoTip } from './i18n_ui.js';
import { buildCompactSparklineSVG, buildAgingPortraitSVG } from './render_viz.js';

export function renderHUDAndDossier(ov, pf) {
  const ru = state.lang === 'ru';
  const age = Number(ov.age_years ?? 0);
  const ageStr = formatAge(age, state.lang);
  const loc = [ov.city_name, ov.country_name || ov.country_iso3].filter(Boolean).join(', ');
  const nameStr = ov.custom_nickname ? `${ov.full_name || '--'} “${ov.custom_nickname}”` : (ov.full_name || '--');

  // Topbar Left ONLY: Character Name, Age, City/Country, Current Date (zero duplicate stat pills, zero parentheses!)
  const cleanDate = String(ov.date || '--').replace(/\s*\([^)]*\)/g, '').trim();
  const hudId = $('hud-identity');
  if (hudId) {
    hudId.textContent = `${nameStr} · ${ageStr} · ${loc || '--'} · ${cleanDate}`;
    hudId.title = `${nameStr} · ${ageStr} · ${loc} · ${cleanDate}${ov.seasonal_weather_label ? ' · ' + ov.seasonal_weather_label : ''}`;
  }

  // Left Sidebar Character Dossier
  const portEl = $('dossier-portrait');
  if (portEl) portEl.innerHTML = buildAgingPortraitSVG(ov, state.lang);
  if ($('dossier-name')) $('dossier-name').textContent = nameStr;

  const stageLbl = ov.life_stage ? humanizeEnum(ov.life_stage) : '';
  const roleLbl = ov.career_title || (age < 18 ? t('dossier.student') : t('dossier.independent'));
  const weatherBit = ov.seasonal_weather_label ? ` · ${ov.seasonal_weather_label}` : '';
  if ($('dossier-sub')) $('dossier-sub').textContent = `${roleLbl}${weatherBit}`;

  // Hide adult romantic/sexual orientation completely when age_years < 13
  const metaBits = [stageLbl, ov.gender_identity];
  if (age >= 13 && ov.romantic_orientation) metaBits.push(ov.romantic_orientation);
  if (ov.social_stratum_label || ov.social_stratum) {
    metaBits.push(ov.social_stratum_label || humanizeEnum(ov.social_stratum));
  }
  if (ov.traditional_livelihood_label || ov.traditional_livelihood_id) {
    metaBits.push(ov.traditional_livelihood_label || humanizeEnum(ov.traditional_livelihood_id));
  }
  const cleanMeta = metaBits.filter(Boolean);
  if ($('dossier-meta')) {
    $('dossier-meta').textContent = cleanMeta.length
      ? cleanMeta.join(' · ')
      : `${humanizeEnum(ov.lifestyle_tier)} · ${humanizeEnum(ov.housing_mode)}`;
  }

  // Semantic SVG Dossier Chips (zero raw Unicode dingbats!)
  const chipsEl = $('dossier-chips');
  if (chipsEl) {
    const chips = [];
    const giftLabels = Array.isArray(ov.discovered_gift_labels) && ov.discovered_gift_labels.length
      ? ov.discovered_gift_labels
      : (Array.isArray(ov.discovered_gifts) ? ov.discovered_gifts.map(humanizeEnum) : []);
    if (giftLabels.length) {
      chips.push(`<span class="pill pill-accent">${icon('spark', 'ico-xs')} ${esc(t('dossier.gifts'))}: ${esc(giftLabels.join(', '))}</span>`);
    }
    const dreamLbl = ov.childhood_dream_label || (ov.childhood_dream_track ? humanizeEnum(ov.childhood_dream_track) : '');
    if (dreamLbl) {
      chips.push(`<span class="pill ${ov.childhood_dream_fulfilled ? 'pos' : ''}">${icon(ov.childhood_dream_fulfilled ? 'star-filled' : 'target', 'ico-xs')} ${esc(t('dossier.dream'))}: ${esc(dreamLbl)}</span>`);
    }
    if (ov.birth_registered === false) {
      chips.push(`<span class="pill warn">${icon('alert', 'ico-xs')} ${esc(t('dossier.unregistered'))}</span>`);
    }
    if (ov.stateless_cohort_id) {
      const stLbl = ov.stateless_cohort_label || humanizeEnum(ov.stateless_cohort_id);
      chips.push(`<span class="pill warn">${icon('alert', 'ico-xs')} ${esc(t('dossier.stateless'))} · ${esc(stLbl)}</span>`);
    }
    if (ov.active_war_kind) {
      chips.push(`<span class="pill pill-crit">${icon('alert', 'ico-xs')} ${esc(t('dossier.conflict'))}</span>`);
    }
    if (chips.length) {
      chipsEl.classList.remove('hidden');
      chipsEl.innerHTML = chips.join('');
    } else {
      chipsEl.classList.add('hidden');
      chipsEl.innerHTML = '';
    }
  }

  // Situational Micro-Moodlets (v2.23.0 O2)
  const moodRow = $('dossier-moodlets');
  if (moodRow) {
    const moodChips = Array.isArray(ov.moodlets) ? ov.moodlets.slice(0, 4) : [];
    if (moodChips.length) {
      moodRow.classList.remove('hidden');
      moodRow.innerHTML = moodChips.map((c) => {
        const cls = Number(c.valence || 0) >= 0 ? 'pos' : 'warn';
        const dur = c.months_left > 0 ? ` · ${formatMonths(c.months_left, state.lang)}` : '';
        return `<span class="pill ${cls}">${esc(c.label || humanizeEnum(c.kind))}${esc(dur)}</span>`;
      }).join('');
    } else {
      moodRow.classList.add('hidden');
      moodRow.innerHTML = '';
    }
  }

  // Prominent Monthly Focus Selector (age-adapted labels + 1-line effect caption)
  const isYouth = age < 18;
  document.querySelectorAll('.focus-pill').forEach((btn) => {
    const fKey = btn.dataset.focus;
    btn.classList.toggle('active', fKey === ov.focus);
    const lblKey = isYouth ? `focus.youth.${fKey}` : `focus.${fKey}`;
    const lblEl = btn.querySelector('.focus-lbl');
    if (lblEl) lblEl.textContent = t(lblKey, t(`focus.${fKey}`, fKey));
    else btn.textContent = t(lblKey, t(`focus.${fKey}`, fKey));
  });
  const hintEl = $('focus-effect-hint');
  if (hintEl && ov.focus) {
    const hintKey = isYouth ? `focus.youth.hint.${ov.focus}` : `focus.hint.${ov.focus}`;
    hintEl.textContent = t(hintKey, t(`focus.hint.${ov.focus}`, ''));
  }

  // Money Snapshot in Left Sidebar (sole home of Net Worth + monthly cashflow summary)
  const isReal2026 = (ov.display_price_basis || state.displayPriceBasis) === 'real_2026';
  const nwEl = $('cf-nw');
  if (nwEl) {
    nwEl.textContent = formatCompactMoney(ov.net_worth_reserve);
    nwEl.title = isReal2026
      ? `${formatMoney(ov.net_worth_reserve)} · ${ru ? 'Цены 2026 · Номинал:' : '2026 Real · Nominal:'} ${formatNominalMoney(ov.net_worth_reserve)}`
      : formatMoney(ov.net_worth_reserve);
  }
  if ($('cf-cash')) $('cf-cash').textContent = formatMoney(ov.cash_local);
  if ($('cf-in')) $('cf-in').textContent = formatMoney(ov.monthly_income);
  if ($('cf-out')) $('cf-out').textContent = formatMoney(ov.monthly_expenses);
  const netMinor = safeBigInt(ov.monthly_income) - safeBigInt(ov.monthly_expenses);
  if ($('cf-net')) {
    $('cf-net').textContent = formatBigIntMinor(netMinor, ov.cash_local || ov.monthly_income);
    $('cf-net').className = `num bold ${netMinor >= 0n ? 'pos' : 'neg'}`;
  }
  if ($('cf-equity')) $('cf-equity').textContent = formatMoney(pf.total_equity_value);
  if ($('cf-debt')) $('cf-debt').textContent = formatMoney(pf.total_debt_reserve);

  // Badge timeline shows human timeline name instead of raw tl-... ID
  const badgeEl = $('badge-timeline');
  if (badgeEl) {
    const tls = (state.bundle && state.bundle.timelines) || [];
    const curTl = tls.find((tl) => tl.id === state.timelineId);
    badgeEl.textContent = (curTl && curTl.name) || (state.timelineId === 'main' ? (ru ? 'Основная' : 'Main') : state.timelineId);
  }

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
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const pts = state.historyPts.slice(-24);
  const isChildFlatWealth = age < 14 && pts.every((p) => Math.abs(Number(p.nw || 0)) < 100);

  if (pts.length < 2) {
    const hp = Math.round(Number(ov.health || 0));
    const st = Math.round(Number(ov.stress || 0));
    const edu = Math.round(Number(ov.education || 0));
    wrap.innerHTML = `
      <div class="trend-delta-row"><span class="muted">${esc(t('top.health'))}</span><span class="num pos bold">${hp}/100</span></div>
      <div class="trend-delta-row"><span class="muted">${esc(t('top.stress'))}</span><span class="num ${st >= 55 ? 'warn' : ''} bold">${st}/100</span></div>
      <div class="trend-delta-row"><span class="muted">${esc(ru ? 'Образование' : 'Education')}</span><span class="num accent bold">${edu}/100</span></div>
      <div class="muted small-note">${esc(ru ? 'Динамика появится после нескольких месяцев.' : 'Trend chart appears after advancing time.')}</div>`;
    return;
  }

  const first = pts[0];
  const last = pts[pts.length - 1];
  const dHp = Math.round(Number(last.hp || 0) - Number(first.hp || 0));
  const dSt = Math.round(Number(last.st || 0) - Number(first.st || 0));
  const dNw = Math.round(Number(last.nw || 0) - Number(first.nw || 0));
  const nwDeltaTxt = formatBigIntMinor(BigInt(dNw), ov.net_worth_reserve || ov.cash_local);

  const deltaHeader = `
    <div class="trend-delta-row">
      ${!isChildFlatWealth
        ? `<span><span class="muted">${esc(t('top.networth'))}</span> <strong class="num ${dNw >= 0 ? 'pos' : 'neg'}">${esc(nwDeltaTxt)}</strong></span>`
        : `<span><span class="muted">${esc(ru ? 'Учёба' : 'Study')}</span> <strong class="num accent">${Math.round(ov.education || 0)}/100</strong></span>`}
      <span class="num small-note">
        <span class="${dHp >= 0 ? 'pos' : 'neg'}">${esc(ru ? 'Зд' : 'HP')} ${dHp >= 0 ? '+' : ''}${dHp}</span>
        ·
        <span class="${dSt <= 0 ? 'pos' : 'warn'}">${esc(ru ? 'Стр' : 'St')} ${dSt >= 0 ? '+' : ''}${dSt}</span>
      </span>
    </div>`;

  wrap.innerHTML = deltaHeader + buildCompactSparklineSVG(pts, { hideWealth: isChildFlatWealth });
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
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const bars = (vs && vs.bars) || [];
  let html = '';

  if (vs && vs.bio_age > 0) {
    const off = Number(vs.bio_age_offset || 0);
    const offCls = off <= 0 ? 'pos' : off >= 5 ? 'neg' : 'warn';
    const eq = Math.round(Number(vs.stress_equilibrium || 0));
    const offUnit = ru ? 'г.' : 'y';
    html += `
      <div class="vital-meta-strip">
        <span class="pill ${offCls}">${esc(ru ? 'Биовозраст' : 'Bio-Age')} ${Number(vs.bio_age).toFixed(1)} · ${off >= 0 ? '+' : ''}${off.toFixed(1)}${offUnit}</span>
        <span class="pill">${esc(ru ? 'Баз. стресс' : 'Eq. Stress')} ${eq}</span>
      </div>`;
  }

  const cleanLabel = (txt, fallbackKey) => {
    const s = String(txt || '').trim();
    if (!s || s.includes('[missing:')) {
      const suffix = String(fallbackKey || '').split('.').pop();
      return humanizeEnum(suffix || fallbackKey);
    }
    return s;
  };

  // Monthly Load bar right inside Right Sidebar Vitals (avoid duplicate bar if vs.bars already includes bandwidth)
  const bwUsed = Number(ov.bandwidth_used ?? 0);
  const bwTotal = Math.max(1, Number(ov.bandwidth_total ?? 100));
  const bwPct = Math.max(0, Math.min(100, (bwUsed / bwTotal) * 100));
  const bwStatus = bwUsed > bwTotal ? 'critical' : bwPct >= 82 ? 'caution' : 'healthy';
  const hasBandwidthBar = bars.some((b) => b.id === 'bandwidth' || b.id === 'load');

  html += bars.map((bar) => {
    const pct = bar.max > 0 ? Math.max(0, Math.min(100, (bar.value / bar.max) * 100)) : 0;
    const isBw = bar.id === 'bandwidth' || bar.id === 'load';
    const drivers = (bar.contributors || []).slice(0, 3).map((d) => {
      const sign = d.delta > 0 ? '+' : '';
      const cls = d.direction === 'positive' ? 'pos' : d.direction === 'negative' ? 'neg' : 'muted';
      const lbl = cleanLabel(d.label && d.label.text, (d.label && d.label.key) || d.category);
      return `<div class="driver-line"><span>${esc(lbl)}</span><span class="num ${cls}">${sign}${Number(d.delta || 0).toFixed(1)}</span></div>`;
    }).join('');
    const barLbl = cleanLabel(bar.label && bar.label.text, (bar.label && bar.label.key) || bar.id);
    return `
      <div class="vital-card ${esc(bar.status || 'healthy')}">
        <div class="kv-row"><span class="bold">${esc(barLbl)}${isBw ? ` ${infoTip('tip.bw')}` : ''}</span><span class="num">${Math.round(bar.value || 0)}/${Math.round(bar.max || 100)}</span></div>
        <div class="bar-track"><div class="bar-fill ${esc(bar.status || 'healthy')}" style="width:${pct.toFixed(1)}%"></div></div>
        ${drivers}
      </div>`;
  }).join('');

  if (!hasBandwidthBar) {
    html += `
      <div class="vital-card ${bwStatus}">
        <div class="kv-row"><span class="bold">${esc(t('top.bandwidth'))} ${infoTip('tip.bw')}</span><span class="num">${bwUsed}/${bwTotal}</span></div>
        <div class="bar-track"><div class="bar-fill ${bwStatus}" style="width:${bwPct.toFixed(1)}%"></div></div>
      </div>`;
  }

  if (vs && (vs.resilience_score || (vs.relief_habituation && vs.relief_habituation.length))) {
    const resScoreStr = `${Math.round(vs.resilience_score || 0)}/100`;
    const copingTxt = vs.coping_summary && vs.coping_summary.text ? String(vs.coping_summary.text).trim() : '';
    const showCoping = copingTxt && copingTxt !== resScoreStr && !copingTxt.includes('[missing:');
    const habs = (vs.relief_habituation || []).slice(0, 4).map((h) => {
      const pct = h.delta !== undefined && h.delta !== null ? Math.round(Number(h.delta)) : 100;
      const lbl = cleanLabel(h.label && h.label.text, (h.label && h.label.key) || h.category);
      return `<div class="driver-line"><span>${esc(lbl)}</span><span class="num muted">${pct}%</span></div>`;
    }).join('');
    html += `
      <div class="vital-pillar">
        <div class="kv-row"><span class="bold">${esc(ru ? 'Устойчивость' : 'Resilience')}</span><span class="num accent">${resScoreStr}</span></div>
        ${showCoping ? `<div class="muted small-note">${esc(copingTxt)}</div>` : ''}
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
