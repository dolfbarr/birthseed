/* HUD Identity, Character Dossier, 24m Trend & Vital Delta, Prominent Monthly Focus, 3-Bar Vitals, 5-Tab Vitals Inspector & Regime Banner */

import { state, $ } from './state.js';
import {
  formatMoney,
  formatNominalMoney,
  formatMoneyDiff,
  formatReserveDeltaMinor,
  formatAge,
  formatMonths,
  esc,
} from './format.js';
import { t, icon, humanizeEnum, formatCompactMoney, infoTip } from './i18n_ui.js';
import { buildCompactSparklineSVG } from './render_viz.js';

function cleanLabel(txt, fallbackKey) {
  const s = String(txt || '').trim();
  if (!s || s.includes('[missing:')) {
    const suffix = String(fallbackKey || '').split('.').pop();
    return humanizeEnum(suffix || fallbackKey);
  }
  return s;
}

export function renderHUDAndDossier(ov, pf) {
  const ru = state.lang === 'ru';
  const age = Number(ov.age_years ?? 0);
  const ageStr = formatAge(age, state.lang);
  const loc = [ov.city_name, ov.country_name || ov.country_iso3].filter(Boolean).join(', ');
  const nameStr = ov.custom_nickname ? `${ov.full_name || '--'} “${ov.custom_nickname}”` : (ov.full_name || '--');

  const cleanDate = String(ov.date || '--').replace(/\s*\([^)]*\)/g, '').trim();
  const hudId = $('hud-identity');
  if (hudId) {
    hudId.innerHTML = `<strong class="hud-name">${esc(nameStr)}</strong><span class="hud-sep">·</span><span class="hud-sub num">${esc(ageStr)}</span><span class="hud-sep">·</span><span class="hud-sub">${esc(loc || '--')}</span>`;
    hudId.title = `${nameStr} · ${ageStr} · ${loc} · ${cleanDate}${ov.seasonal_weather_label ? ' · ' + ov.seasonal_weather_label : ''}`;
  }
  const dateChip = $('hud-date-chip');
  if (dateChip) dateChip.textContent = cleanDate;

  // UP-20: simplistic SVG avatar hidden pending dedicated Avatar System update
  const portEl = $('dossier-portrait');
  if (portEl) {
    portEl.innerHTML = '';
    portEl.classList.add('hidden');
    portEl.setAttribute('aria-hidden', 'true');
  }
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

  const chipsEl = $('dossier-chips');
  if (chipsEl) {
    const chips = [];
    const giftLabels = Array.isArray(ov.discovered_gift_labels) && ov.discovered_gift_labels.length
      ? ov.discovered_gift_labels
      : (Array.isArray(ov.discovered_gifts) ? ov.discovered_gifts.map(humanizeEnum) : []);
    if (giftLabels.length) {
      chips.push(`<span class="pill pill-accent pill-wrap">${icon('spark', 'ico-xs')} ${esc(t('dossier.gifts'))}: ${esc(giftLabels.join(', '))}</span>`);
    }
    const dreamLbl = ov.childhood_dream_label || (ov.childhood_dream_track ? humanizeEnum(ov.childhood_dream_track) : '');
    if (dreamLbl) {
      chips.push(`<span class="pill pill-wrap ${ov.childhood_dream_fulfilled ? 'pos' : ''}">${icon(ov.childhood_dream_fulfilled ? 'star-filled' : 'target', 'ico-xs')} ${esc(t('dossier.dream'))}: ${esc(dreamLbl)}</span>`);
    }
    if (ov.birth_registered === false) {
      chips.push(`<span class="pill warn">${icon('alert', 'ico-xs')} ${esc(t('dossier.unregistered'))}</span>`);
    }
    if (ov.stateless_cohort_id) {
      const stLbl = ov.stateless_cohort_label || humanizeEnum(ov.stateless_cohort_id);
      chips.push(`<span class="pill warn pill-wrap">${icon('alert', 'ico-xs')} ${esc(t('dossier.stateless'))} · ${esc(stLbl)}</span>`);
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

  const moodRow = $('dossier-moodlets');
  if (moodRow) {
    const moodChips = Array.isArray(ov.moodlets) ? ov.moodlets.slice(0, 4) : [];
    if (moodChips.length) {
      moodRow.classList.remove('hidden');
      moodRow.innerHTML = moodChips.map((c) => {
        const cls = Number(c.valence || 0) >= 0 ? 'pos' : 'warn';
        const dur = c.months_left > 0 ? ` · ${formatMonths(c.months_left, state.lang)}` : '';
        const lbl = c.label || humanizeEnum(c.kind);
        const tip = c.description || c.tooltip || `${lbl}${dur}`;
        return `<span class="pill pill-wrap ${cls}" title="${esc(tip)}">${esc(lbl)}${esc(dur)}</span>`;
      }).join('');
    } else {
      moodRow.classList.add('hidden');
      moodRow.innerHTML = '';
    }
  }

  // 3-stage age-adapted Monthly Focus labels
  const isEarlyChild = age < 6;
  const isYouth = age >= 6 && age < 18;
  document.querySelectorAll('.focus-pill').forEach((btn) => {
    const fKey = btn.dataset.focus;
    btn.classList.toggle('active', fKey === ov.focus);
    const lblKey = isEarlyChild
      ? `focus.early.${fKey}`
      : (isYouth ? `focus.youth.${fKey}` : `focus.${fKey}`);
    const lblEl = btn.querySelector('.focus-lbl');
    if (lblEl) lblEl.textContent = t(lblKey, t(`focus.${fKey}`, fKey));
    else btn.textContent = t(lblKey, t(`focus.${fKey}`, fKey));
  });
  const hintEl = $('focus-effect-hint');
  if (hintEl && ov.focus) {
    const hintKey = isEarlyChild
      ? `focus.early.hint.${ov.focus}`
      : (isYouth ? `focus.youth.hint.${ov.focus}` : `focus.hint.${ov.focus}`);
    hintEl.textContent = t(hintKey, t(`focus.hint.${ov.focus}`, ''));
  }

  // Money Snapshot in Left Sidebar (AUD-18 #2: exact display/local currency parity)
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
  const netDiff = formatMoneyDiff(ov.monthly_income, ov.monthly_expenses, ov.cash_local);
  if ($('cf-net')) {
    $('cf-net').textContent = netDiff.text;
    $('cf-net').className = `num bold ${netDiff.minor >= 0n ? 'pos' : 'neg'}`;
  }
  if ($('cf-equity')) $('cf-equity').textContent = formatMoney(pf.total_equity_value);
  if ($('cf-debt')) $('cf-debt').textContent = formatMoney(pf.total_debt_reserve);

  const badgeEl = $('badge-timeline');
  if (badgeEl) {
    const tls = (state.bundle && state.bundle.timelines) || [];
    const curTl = tls.find((tl) => tl.id === state.timelineId);
    let tlLabel = (curTl && curTl.name) || (state.timelineId === 'main' ? (ru ? 'Основная' : 'Main') : state.timelineId);
    if (ru) {
      tlLabel = String(tlLabel).replace(/^Studio\s*·\s*/, 'Конструктор · ').replace(/^Custom Birth Studio$/, 'Конструктор жизни').replace(/^Main$/, 'Основная');
    } else {
      tlLabel = String(tlLabel).replace(/^Конструктор\s*·\s*/, 'Studio · ').replace(/^Конструктор жизни$/, 'Custom Birth Studio').replace(/^Основная$/, 'Main');
    }
    badgeEl.textContent = tlLabel;
    badgeEl.title = tlLabel;
    badgeEl.classList.add('pill-trunc');
  }

  if (Array.isArray(pf.wealth_trajectory) && pf.wealth_trajectory.length > state.historyPts.length) {
    state.historyPts = pf.wealth_trajectory.slice(-240).map((pt) => ({
      tick: pt.tick,
      date: String(pt.label || '').replace(/\s*\([^)]*\)/g, '').trim(),
      nw: Math.round(Number(pt.value || 0) * 100),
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
  const isChildFlatWealth = age < 14 && pts.every((p) => Math.abs(Number(p.nw || 0)) < 10000);
  const deltaBadge = $('cf-delta-badge');

  if (pts.length < 2) {
    if (deltaBadge) deltaBadge.classList.add('hidden');
    wrap.innerHTML = `<div class="muted small-note">${esc(ru ? 'График появится после 2 мес.' : 'Trend appears after 2m.')}</div>`;
    return;
  }

  const first = pts[0];
  const last = pts[pts.length - 1];
  const dNw = Math.round(Number(last.nw || 0) - Number(first.nw || 0));
  const nwDeltaTxt = formatReserveDeltaMinor(dNw, ov.net_worth_reserve);
  if (deltaBadge) {
    if (!isChildFlatWealth) {
      deltaBadge.classList.remove('hidden');
      deltaBadge.className = `pill ${dNw >= 0 ? 'pos' : 'neg'}`;
      deltaBadge.textContent = nwDeltaTxt;
    } else {
      deltaBadge.classList.add('hidden');
    }
  }

  const startDate = String(first.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  const rawEndDate = String(last.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  wrap.innerHTML = buildCompactSparklineSVG(pts, {
    hideWealth: isChildFlatWealth,
    startDate,
    endDate: rawEndDate === startDate ? '' : rawEndDate,
  });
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

// Persistent Conscription / Incarceration Regime Banner (UP-53)
export function renderRegimeBanner(bundle, onNavigate) {
  const el = $('regime-banner');
  if (!el) return;
  const ru = state.lang === 'ru';
  const procs = (bundle && Array.isArray(bundle.active_processes)) ? bundle.active_processes : [];
  const ov = (bundle && bundle.overview) || {};
  const regimeProc = procs.find((p) => p.kind === 'prison' || p.kind === 'conscription') || null;
  if (!regimeProc && !ov.in_prison && !ov.in_conscription) {
    el.classList.add('hidden');
    el.innerHTML = '';
    return;
  }
  const isPrison = (regimeProc && regimeProc.kind === 'prison') || Boolean(ov.in_prison);
  const title = (regimeProc && regimeProc.title)
    || (isPrison ? (ru ? 'Лишение свободы' : 'Incarceration Active') : (ru ? 'Срочная военная служба' : 'Military Conscription Active'));
  const rem = regimeProc && regimeProc.months_remaining > 0
    ? formatMonths(regimeProc.months_remaining, state.lang)
    : '';
  const eta = regimeProc && regimeProc.eta_date ? ` · ${regimeProc.eta_date}` : '';
  const sub = (regimeProc && regimeProc.subtitle)
    || (isPrison
      ? (ru ? 'Карьера, переезды и часть сделок ограничены до освобождения.' : 'Career, travel, and selected financial actions are restricted until release.')
      : (ru ? 'Военная служба ограничивает гражданскую карьеру и поездки до демобилизации.' : 'Mandatory service restricts civilian career and travel until discharge.'));
  const targetRoute = (regimeProc && regimeProc.route_tab) || (isPrison ? 'people:crime' : 'life:career');

  el.classList.remove('hidden');
  el.classList.toggle('regime-prison', isPrison);
  el.classList.toggle('regime-conscription', !isPrison);
  el.innerHTML = `
    <div class="regime-banner-left">
      <span class="pill ${isPrison ? 'pill-crit' : 'warn'}">${icon(isPrison ? 'gavel' : 'alert', 'ico-xs')} ${esc(title)}${rem ? ` · ${esc(rem)}` : ''}${esc(eta)}</span>
      <span class="small-note muted">${esc(sub)}</span>
    </div>
    <button class="cmd-btn" data-regime-jump="${esc(targetRoute)}" type="button">${esc(ru ? 'Подробнее' : 'Inspect')}</button>`;
  const jumpBtn = el.querySelector('[data-regime-jump]');
  if (jumpBtn && onNavigate) {
    jumpBtn.addEventListener('click', () => onNavigate(jumpBtn.dataset.regimeJump));
  }
}

// Tier-1 3-Bar Vitals Sidebar (UP-06 / UP-31 / UP-45): Health, Stress (calm .secondary + Eq tick), Load (BW).
// Resilience & non-urgent actions moved into #dlg-vitals 5-Tab Inspector!
export function renderVitals(vs, onApply, onOpenInspector) {
  const el = $('vitals-inspector');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov = (state.bundle && state.bundle.overview) || {};
  const bars = (vs && Array.isArray(vs.bars)) ? vs.bars : [];

  const healthBar = bars.find((b) => b.id === 'health') || {
    id: 'health',
    label: { text: t('top.health') },
    value: Number(ov.health ?? 80),
    max: 100,
    status: Number(ov.health ?? 80) < 35 ? 'critical' : Number(ov.health ?? 80) < 60 ? 'caution' : 'healthy',
    contributors: [],
  };
  const stressBar = bars.find((b) => b.id === 'stress') || {
    id: 'stress',
    label: { text: t('top.stress') },
    value: Number(ov.stress ?? 20),
    max: 100,
    status: Number(ov.stress ?? 20) >= 80 ? 'critical' : Number(ov.stress ?? 20) >= 60 ? 'caution' : 'healthy',
    contributors: [],
  };
  const bwUsed = Number(ov.bandwidth_used ?? 0);
  const bwTotal = Math.max(1, Number(ov.bandwidth_total ?? 100));
  const bwBar = bars.find((b) => b.id === 'bandwidth' || b.id === 'load') || {
    id: 'load',
    label: { text: t('top.bandwidth') },
    value: bwUsed,
    max: bwTotal,
    status: bwUsed > bwTotal ? 'critical' : (bwUsed / bwTotal) >= 0.82 ? 'caution' : 'healthy',
    contributors: [],
  };

  let html = '';
  if (vs && vs.bio_age > 0) {
    const off = Number(vs.bio_age_delta ?? vs.bio_age_offset ?? 0);
    const offCls = off <= 0 ? 'pos' : off >= 5 ? 'neg' : 'warn';
    const offUnit = ru ? 'г.' : 'y';
    html += `
      <div class="vital-meta-strip">
        <span class="pill ${offCls}">${esc(ru ? 'Биовозраст' : 'Bio-Age')} ${Number(vs.bio_age).toFixed(1)} · ${off >= 0 ? '+' : ''}${off.toFixed(1)}${offUnit}</span>
        ${vs.chronic_burnout ? `<span class="pill pill-crit">${esc(ru ? 'Выгорание' : 'Burnout')}</span>` : ''}
      </div>`;
  }

  const eqTarget = Math.max(0, Math.min(100, Math.round(Number(vs && vs.stress_equilibrium || 0))));
  const restFloor = Math.max(0, Math.min(100, Math.round(Number(vs && (vs.recovery_floor ?? vs.non_suppressible_floor) || 0))));
  const stressDrift = (stressBar.contributors || []).reduce((acc, d) => acc + Number(d.delta || 0), 0);

  const renderTier1Row = (bar, tabKey) => {
    const maxVal = Math.max(1, Number(bar.max || 100));
    const valNum = Number(bar.value || 0);
    const pct = Math.max(0, Math.min(100, (valNum / maxVal) * 100));
    const isBw = tabKey === 'load';
    const isStress = tabKey === 'stress';
    const fillKind = bar.status === 'critical'
      ? 'critical'
      : bar.status === 'caution'
        ? 'caution'
        : isBw
          ? 'accent'
          : isStress
            ? 'secondary'
            : 'healthy';
    const barLbl = cleanLabel(bar.label && bar.label.text, (bar.label && bar.label.key) || bar.id);
    const topDriver = (bar.contributors || [])[0];
    let subline = '';
    if (isStress) {
      const driftStr = Math.abs(stressDrift) >= 0.1 ? ` · ${stressDrift > 0 ? '+' : ''}${stressDrift.toFixed(1)}/${ru ? 'м' : 'mo'}` : '';
      subline = `<div class="driver-line"><span>${esc(ru ? 'Цель равн.' : 'Eq. Target')} ${eqTarget} · ${esc(ru ? 'Пол отдыха' : 'Rest floor')} ${restFloor}</span><span class="num ${stressDrift > 0.2 ? 'warn' : stressDrift < -0.2 ? 'pos' : 'muted'}">${esc(driftStr.replace(/^ · /, ''))}</span></div>`;
    } else if (topDriver) {
      const sign = Number(topDriver.delta || 0) > 0 ? '+' : '';
      const cls = topDriver.direction === 'positive' ? 'pos' : topDriver.direction === 'negative' ? 'neg' : 'muted';
      const lbl = cleanLabel(topDriver.label && topDriver.label.text, (topDriver.label && topDriver.label.key) || topDriver.category);
      subline = `<div class="driver-line"><span>${esc(lbl)}</span><span class="num ${cls}">${sign}${Number(topDriver.delta || 0).toFixed(1)}</span></div>`;
    }
    const eqTick = isStress && eqTarget > 0
      ? `<span class="vitals-eq-tick" style="left:${eqTarget}%" title="${esc(ru ? `Равновесный стресс: ${eqTarget}` : `Equilibrium Target: ${eqTarget}`)}"></span>`
      : '';
    return `
      <div class="vital-row vital-row-clickable" data-vitals-open="${esc(tabKey)}">
        <div class="kv-row"><span class="vital-lbl">${esc(barLbl)}${isBw ? ` ${infoTip('tip.bw')}` : ''}</span><span class="num vital-val">${Math.round(valNum)}/${Math.round(maxVal)}</span></div>
        <div class="bar-track bar-track-cap"><div class="bar-fill ${fillKind}" style="width:${pct.toFixed(1)}%"></div>${eqTick}</div>
        ${subline}
      </div>`;
  };

  html += renderTier1Row(healthBar, 'health');
  html += renderTier1Row(stressBar, 'stress');
  html += renderTier1Row(bwBar, 'load');

  // UP-45: Strictly gate inline sidebar remediations on urgent === true AND never show focus_recover here (already in Left Sidebar Focus!)
  const rems = (vs && Array.isArray(vs.remediations)) ? vs.remediations : [];
  const urgentRems = rems
    .filter((r) => Boolean(r.urgent) && Boolean(r.available) && Boolean(r.command_type) && r.action_id !== 'focus_recover')
    .slice(0, 2);
  if (urgentRems.length) {
    html += `
      <div class="vital-rems">
        ${urgentRems.map((r, i) => `<button class="cmd-btn cmd-danger" data-rem-idx="${i}" type="button" title="${esc(r.subtitle || '')}">${esc(r.label)}</button>`).join('')}
      </div>`;
  }

  el.innerHTML = html;
  el.querySelectorAll('[data-vitals-open]').forEach((row) => {
    const open = (e) => {
      if (e.target && e.target.closest && e.target.closest('button')) return;
      if (onOpenInspector) onOpenInspector(row.dataset.vitalsOpen);
    };
    row.addEventListener('click', open);
    row.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        if (onOpenInspector) onOpenInspector(row.dataset.vitalsOpen);
      }
    });
  });
  if (onApply && urgentRems.length) {
    el.querySelectorAll('[data-rem-idx]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const r = urgentRems[Number(btn.dataset.remIdx)];
        let payload = {};
        try { if (r.payload_json) payload = JSON.parse(r.payload_json); } catch { payload = {}; }
        onApply(r.command_type, payload);
      });
    });
  }
}

// 5-Tab Vitals & Wellbeing Inspector Modal (#dlg-vitals) [W] (UP-06 / UP-31)
export function renderVitalsModal(vs, ov, onApply) {
  const body = $('vitals-modal-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const tab = state.vitalsTab || 'overview';

  document.querySelectorAll('[data-vitals-tab]').forEach((b) => {
    const on = b.dataset.vitalsTab === tab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });

  const bars = (vs && Array.isArray(vs.bars)) ? vs.bars : [];
  const healthBar = bars.find((b) => b.id === 'health') || { value: Number((ov && ov.health) ?? 80), max: 100, contributors: [] };
  const stressBar = bars.find((b) => b.id === 'stress') || { value: Number((ov && ov.stress) ?? 20), max: 100, contributors: [] };
  const bwUsed = Number((ov && ov.bandwidth_used) ?? 0);
  const bwTotal = Math.max(1, Number((ov && ov.bandwidth_total) ?? 100));
  const resScore = Math.round(Number((vs && vs.resilience_score) || 0));

  const renderDriverList = (list, emptyTxt) => {
    if (!Array.isArray(list) || !list.length) return `<div class="muted small-note">${esc(emptyTxt)}</div>`;
    return list.map((d) => {
      const val = Number(d.delta ?? d.value ?? 0);
      const lbl = cleanLabel((d.label && d.label.text) || d.name || d.title, (d.label && d.label.key) || d.category || d.id);
      const cls = d.direction === 'positive' ? 'pos' : d.direction === 'negative' ? 'neg' : (val > 0 ? 'warn' : val < 0 ? 'pos' : 'muted');
      const valTxt = d.value_text || `${val > 0 ? '+' : ''}${val.toFixed(1)}`;
      return `<div class="kv-row"><span>${esc(lbl)}</span><span class="num bold ${cls}">${esc(valTxt)}</span></div>`;
    }).join('');
  };

  if (tab === 'overview') {
    const bioAge = Number((vs && vs.bio_age) || (ov && ov.age_years) || 0);
    const bioDelta = Number((vs && (vs.bio_age_delta ?? vs.bio_age_offset)) || 0);
    const eq = Math.round(Number((vs && vs.stress_equilibrium) || 0));
    const effPct = Math.round(Number((vs && vs.efficiency_mult) ?? 1) * 100);
    body.innerHTML = `
      <div class="kpi-strip kpi-strip-4">
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.health'))}</div><div class="kpi-val pos">${Math.round(healthBar.value || 0)}/100</div><div class="kpi-sub">${esc(ru ? 'Биовозраст' : 'Bio-Age')} ${bioAge.toFixed(1)} (${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)})</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.stress'))}</div><div class="kpi-val">${Math.round(stressBar.value || 0)}/100</div><div class="kpi-sub">${esc(ru ? 'Цель равн.' : 'Eq. Target')} ${eq}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.bandwidth'))}</div><div class="kpi-val accent">${bwUsed}/${bwTotal}</div><div class="kpi-sub">${esc(ru ? 'Эффективность' : 'Efficiency')} ${effPct}%</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Устойчивость' : 'Resilience')}</div><div class="kpi-val accent">${resScore}/100</div><div class="kpi-sub">${vs && vs.chronic_burnout ? esc(ru ? 'Хрон. выгорание' : 'Chronic Burnout') : esc(ru ? 'Стабильно' : 'Steady')}</div></div>
      </div>
      <div class="card-grid-2">
        <div class="sub-card">
          <div class="section-title">${esc(ru ? 'Ключевые факторы здоровья' : 'Top Health Drivers')}</div>
          ${renderDriverList(healthBar.contributors, ru ? 'Факторы здоровья сбалансированы.' : 'Health factors are balanced.')}
        </div>
        <div class="sub-card">
          <div class="section-title">${esc(ru ? 'Ключевые факторы стресса' : 'Top Stress Drivers')}</div>
          ${renderDriverList(stressBar.contributors, ru ? 'Стрессовые факторы минимальны.' : 'Stress drivers are minimal.')}
        </div>
      </div>`;
    return;
  }

  if (tab === 'health') {
    const bioAge = Number((vs && vs.bio_age) || (ov && ov.age_years) || 0);
    const bioDelta = Number((vs && (vs.bio_age_delta ?? vs.bio_age_offset)) || 0);
    body.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.health'))}</div><div class="kpi-val pos">${Math.round(healthBar.value || 0)}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Биовозраст' : 'Biological Age')}</div><div class="kpi-val ${bioDelta <= 0 ? 'pos' : 'warn'}">${bioAge.toFixed(1)}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Смещение' : 'Bio-Age Delta')}</div><div class="kpi-val ${bioDelta <= 0 ? 'pos' : 'neg'}">${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)} ${esc(ru ? 'г.' : 'yr')}</div></div>
      </div>
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Месячные факторы здоровья' : 'Monthly Health Contributors')}</div>
        ${renderDriverList(healthBar.contributors, ru ? 'Нет активных сдвигов здоровья.' : 'No active monthly health shifts.')}
      </div>
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Модификаторы здоровья и состояния' : 'Health Modifiers & Conditions')}</div>
        ${renderDriverList(vs && vs.health_modifiers, ru ? 'Активных хронических модификаторов нет.' : 'No active chronic health modifiers.')}
      </div>`;
    return;
  }

  if (tab === 'stress') {
    const eq = Math.round(Number((vs && vs.stress_equilibrium) || 0));
    const amb = Math.round(Number((vs && vs.work_life_ambient) || 0));
    const floor = Math.round(Number((vs && (vs.recovery_floor ?? vs.non_suppressible_floor)) || 0));
    const relief = Number((vs && vs.main_relief_per_month) || 0);
    body.innerHTML = `
      <div class="kpi-strip kpi-strip-4">
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.stress'))}</div><div class="kpi-val">${Math.round(stressBar.value || 0)}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Равновесная цель' : 'Equilibrium Target')}</div><div class="kpi-val accent">${eq}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пол отдыха' : 'Rest Floor')}</div><div class="kpi-val">${floor}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Фон работа/жизнь' : 'Work-Life Ambient')}</div><div class="kpi-val">${amb}</div></div>
      </div>
      <div class="sub-card">
        <div class="kv-row"><span>${esc(ru ? 'Восстановление в месяц' : 'Monthly Relief Capacity')}</span><span class="num pos bold">${relief >= 0 ? '-' : ''}${Math.abs(relief).toFixed(1)}/${esc(ru ? 'м' : 'mo')}</span></div>
        <div class="kv-row"><span>${esc(ru ? 'Режим восстановления' : 'Recovery Mode')}</span><span class="pill ${vs && vs.is_recovery_mode ? 'pos' : ''}">${esc(vs && vs.is_recovery_mode ? (ru ? 'Активен' : 'Active') : (ru ? 'Обычный' : 'Standard'))}</span></div>
      </div>
      <div class="card-grid-2">
        <div class="sub-card">
          <div class="section-title">${esc(ru ? 'Драйверы стресса' : 'Stress Monthly Drivers')}</div>
          ${renderDriverList((vs && vs.stress_monthly_drivers) || stressBar.contributors, ru ? 'Нет заметных источников стресса.' : 'No major stress drivers.')}
        </div>
        <div class="sub-card">
          <div class="section-title">${esc(ru ? 'Драйверы базового пола' : 'Baseline Floor Drivers')}</div>
          ${renderDriverList((vs && vs.floor_drivers) || (vs && vs.stress_modifiers), ru ? 'Базовый пол на минимуме.' : 'Baseline floor is at minimum.')}
        </div>
      </div>`;
    return;
  }

  if (tab === 'load') {
    const effPct = Math.round(Number((vs && vs.efficiency_mult) ?? 1) * 100);
    const strain = Number((vs && vs.strain_level) || 0);
    const bwBar = bars.find((b) => b.id === 'bandwidth' || b.id === 'load');
    body.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">${esc(t('top.bandwidth'))}</div><div class="kpi-val accent">${bwUsed}/${bwTotal}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Эффективность' : 'Efficiency Multiplier')}</div><div class="kpi-val ${effPct >= 95 ? 'pos' : 'warn'}">${effPct}%</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Перегрузка' : 'Strain Level')}</div><div class="kpi-val ${strain > 0 ? 'neg' : 'pos'}">${strain.toFixed(1)}</div></div>
      </div>
      <div class="sub-card">
        <div class="section-title">${esc(ru ? 'Распределение нагрузки и эффективности' : 'Load & Efficiency Breakdown')}</div>
        ${renderDriverList((vs && vs.efficiency_drivers) || (bwBar && bwBar.contributors), ru ? 'Нагрузка в пределах нормы.' : 'Monthly load is within healthy capacity.')}
      </div>`;
    return;
  }

  // Tab 5: Resilience & Care
  const coping = (vs && Array.isArray(vs.coping_traits)) ? vs.coping_traits : [];
  const hab = (vs && Array.isArray(vs.relief_habituation)) ? vs.relief_habituation : [];
  const traumas = (vs && Array.isArray(vs.active_traumas)) ? vs.active_traumas : [];
  const afterglows = (vs && Array.isArray(vs.active_afterglows)) ? vs.active_afterglows : [];
  const rems = (vs && Array.isArray(vs.remediations)) ? vs.remediations.filter((r) => r.available && r.command_type) : [];

  body.innerHTML = `
    <div class="kpi-strip">
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Устойчивость' : 'Resilience Score')}</div><div class="kpi-val accent">${resScore}/100</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активные травмы' : 'Active Traumas')}</div><div class="kpi-val ${traumas.length ? 'warn' : 'pos'}">${traumas.length}</div></div>
      <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Подъёмы' : 'Active Afterglows')}</div><div class="kpi-val pos">${afterglows.length}</div></div>
    </div>
    ${coping.length ? `<div class="sub-card"><div class="section-title">${esc(ru ? 'Черты совладания' : 'Coping Traits')}</div><div class="chip-row">${coping.map((c) => `<span class="pill">${esc(typeof c === 'string' ? humanizeEnum(c) : (c.label || humanizeEnum(c.id)))}</span>`).join('')}</div></div>` : ''}
    ${hab.length ? `<div class="sub-card"><div class="section-title">${esc(ru ? 'Привыкание к источникам отдыха' : 'Relief Habituation')}</div>${hab.map((h) => `<div class="kv-row"><span>${esc(h.label || humanizeEnum(h.channel || h.id))}</span><span class="num">${Math.round(Number(h.effectiveness_pct ?? h.pct ?? 100))}%</span></div>`).join('')}</div>` : ''}
    <div class="sub-card">
      <div class="section-title">${esc(ru ? 'Источники поддержки и буферы' : 'Buffer Sources')}</div>
      ${renderDriverList(vs && vs.buffer_sources, ru ? 'Нет дополнительных буферов.' : 'No extra buffer sources active.')}
    </div>
    <div class="sub-card">
      <div class="section-title">${esc(ru ? 'Доступные действия по восстановлению' : 'Available Care & Relief Actions')}</div>
      ${rems.length ? `<div class="action-row">${rems.map((r, i) => `<button class="cmd-btn ${r.urgent ? 'cmd-primary' : ''}" data-vitals-rem="${i}" type="button" title="${esc(r.subtitle || '')}">${esc(r.label)}</button>`).join('')}</div>` : `<div class="muted small-note">${esc(ru ? 'Дополнительных срочных мер не требуется.' : 'No extra care actions required right now.')}</div>`}
    </div>`;

  if (onApply && rems.length) {
    body.querySelectorAll('[data-vitals-rem]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const r = rems[Number(btn.dataset.vitalsRem)];
        let payload = {};
        try { if (r.payload_json) payload = JSON.parse(r.payload_json); } catch { payload = {}; }
        onApply(r.command_type, payload);
      });
    });
  }
}
