/* HUD Identity, Character Dossier, 24m Trend & Vital Delta, Prominent Monthly Focus, 3-Bar Vitals, 5-Tab Vitals Inspector & Regime Banner */

import { state, $, mergeHistoryPts } from './state.js';
import {
  formatMoney,
  formatNominalMoney,
  formatMoneyDiff,
  formatReserveDeltaMinor,
  convertReserveDeltaToDisplay,
  formatAge,
  formatMonths,
  esc,
} from './format.js';
import { t, icon, humanizeEnum, formatCompactMoney, infoTip, localizeTimelineLabel, localizeCountryISO } from './i18n_ui.js';
import { resolveText, infoPopover } from './ui_kit.js';
import { TW, cx, btnClass, pillClass, barFillClass } from './tw_classes.js';
import type { BarFillTone } from './tw_classes.js';
import { buildCompactSparklineSVG } from './render_viz.js';
import type { LocalizedValue, MarketRowDTO } from './types/app.js';
import type {
  ApplyCommandCallback,
  HUDOverviewInput,
  HUDPortfolioInput,
  RegimeBundleInput,
  VitalBarLike,
  VitalDriverLike,
  VitalRemediationLike,
  VitalStatusInput,
} from './types/renderers.js';

function labelKeyOf(val: unknown): string | undefined {
  if (val && typeof val === 'object' && 'key' in val) {
    const k = (val as { key?: unknown }).key;
    return typeof k === 'string' ? k : undefined;
  }
  return undefined;
}

function cleanLabel(txt: LocalizedValue | unknown, fallbackKey?: string): string {
  const s = resolveText(txt, '').trim();
  if (!s || s.includes('[missing:')) {
    const suffix = String(fallbackKey || '').split('.').pop();
    return humanizeEnum(suffix || fallbackKey);
  }
  return s;
}

export function renderHUDAndDossier(ov: HUDOverviewInput, pf: HUDPortfolioInput): void {
  const ru = state.lang === 'ru';
  const age = Number(ov.age_years ?? 0);
  const ageStr = formatAge(age, state.lang);
  const loc = [ov.city_name, ov.country_name || (ov.country_iso3 ? localizeCountryISO(ov.country_iso3, '', state.lang) : '')].filter(Boolean).join(', ');
  const nameStr = ov.custom_nickname ? `${ov.full_name || '--'} “${ov.custom_nickname}”` : (ov.full_name || '--');

  const cleanDate = String(ov.date || '--').replace(/\s*\([^)]*\)/g, '').trim();
  const hudId = $('hud-identity');
  if (hudId) {
    hudId.innerHTML = `<strong class="${TW.hudName}">${esc(nameStr)}</strong><span class="${TW.hudSep}">·</span><span class="${cx(TW.hudSub, TW.num, 'shrink-0')}">${esc(ageStr)}</span><span class="${TW.hudSep}">·</span><span class="${TW.hudSub}">${esc(loc || '--')}</span>`;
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
  const dossierName = $('dossier-name');
  if (dossierName) dossierName.textContent = nameStr;

  const stageLbl = ov.life_stage ? humanizeEnum(ov.life_stage) : '';
  const roleLbl = ov.career_title || (age < 18 ? t('dossier.student') : t('dossier.independent'));
  const weatherBit = ov.seasonal_weather_label ? ` · ${ov.seasonal_weather_label}` : '';
  const dossierSub = $('dossier-sub');
  if (dossierSub) dossierSub.textContent = `${roleLbl}${weatherBit}`;

  // Hide adult romantic/sexual orientation completely when age_years < 13
  const metaBits: (string | undefined)[] = [stageLbl, ov.gender_identity];
  if (age >= 13 && ov.romantic_orientation) metaBits.push(ov.romantic_orientation);
  if (ov.social_stratum_label || ov.social_stratum) {
    metaBits.push(ov.social_stratum_label || humanizeEnum(ov.social_stratum));
  }
  if (ov.traditional_livelihood_label || ov.traditional_livelihood_id) {
    metaBits.push(ov.traditional_livelihood_label || humanizeEnum(ov.traditional_livelihood_id));
  }
  const cleanMeta = metaBits.filter(Boolean);
  const dossierMeta = $('dossier-meta');
  if (dossierMeta) {
    dossierMeta.textContent = cleanMeta.length
      ? cleanMeta.join(' · ')
      : `${humanizeEnum(ov.lifestyle_tier)} · ${humanizeEnum(ov.housing_mode)}`;
  }

  const chipsEl = $('dossier-chips');
  if (chipsEl) {
    const chips: string[] = [];
    const giftLabels = Array.isArray(ov.discovered_gift_labels) && ov.discovered_gift_labels.length
      ? ov.discovered_gift_labels
      : (Array.isArray(ov.discovered_gifts) ? ov.discovered_gifts.map(humanizeEnum) : []);
    if (giftLabels.length) {
      chips.push(`<span class="${pillClass({ tone: 'accent', wrap: true })}">${icon('spark', TW.icoXs)} ${esc(t('dossier.gifts'))}: ${esc(giftLabels.join(', '))}</span>`);
    }
    const dreamLbl = ov.childhood_dream_label || (ov.childhood_dream_track ? humanizeEnum(ov.childhood_dream_track) : '');
    if (dreamLbl) {
      chips.push(`<span class="${pillClass({ tone: ov.childhood_dream_fulfilled ? 'pos' : '', wrap: true })}">${icon(ov.childhood_dream_fulfilled ? 'star-filled' : 'target', TW.icoXs)} ${esc(t('dossier.dream'))}: ${esc(dreamLbl)}</span>`);
    }
    if (ov.birth_registered === false) {
      chips.push(`<span class="${pillClass({ tone: 'warn' })}">${icon('alert', TW.icoXs)} ${esc(t('dossier.unregistered'))}</span>`);
    }
    if (ov.stateless_cohort_id) {
      const stLbl = ov.stateless_cohort_label || humanizeEnum(ov.stateless_cohort_id);
      chips.push(`<span class="${pillClass({ tone: 'warn', wrap: true })}">${icon('alert', TW.icoXs)} ${esc(t('dossier.stateless'))} · ${esc(stLbl)}</span>`);
    }
    if (ov.active_war_kind) {
      chips.push(`<span class="${pillClass({ tone: 'crit' })}">${icon('alert', TW.icoXs)} ${esc(t('dossier.conflict'))}</span>`);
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
        const tone = Number(c.valence || 0) >= 0 ? 'pos' : 'warn';
        const dur = c.months_left > 0 ? ` · ${formatMonths(c.months_left, state.lang)}` : '';
        const lbl = resolveText(c.label, humanizeEnum(c.kind));
        const tip = resolveText(c.description || c.tooltip, `${lbl}${dur}`);
        return `<span class="${pillClass({ tone, wrap: true })}" title="${esc(tip)}">${esc(lbl)}${esc(dur)}</span>`;
      }).join('');
    } else {
      moodRow.classList.add('hidden');
      moodRow.innerHTML = '';
    }
  }

  // 3-stage age-adapted Monthly Focus labels
  const isEarlyChild = age < 6;
  const isYouth = age >= 6 && age < 18;
  document.querySelectorAll<HTMLButtonElement>('.focus-pill').forEach((btn) => {
    const fKey = btn.dataset.focus || '';
    btn.classList.toggle('active', fKey === ov.focus);
    const lockedAge16 = fKey === 'grind_career' && age < 16;
    btn.disabled = lockedAge16;
    btn.classList.toggle('hidden', lockedAge16);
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

  // Money Snapshot in Left Sidebar (PT-48 / AUD-UI-02 / AUD-UI-06)
  const isReal2026 = (ov.display_price_basis || state.displayPriceBasis) === 'real_2026';
  const nwEl = $('cf-nw');
  if (nwEl) {
    nwEl.textContent = formatCompactMoney(ov.net_worth_reserve);
    nwEl.title = isReal2026
      ? `${formatMoney(ov.net_worth_reserve)} · ${ru ? 'Цены 2026 · Номинал:' : '2026 Real · Nominal:'} ${formatNominalMoney(ov.net_worth_reserve)}`
      : formatMoney(ov.net_worth_reserve);
  }
  const cashEl = $('cf-cash');
  if (cashEl) {
    cashEl.textContent = formatCompactMoney(ov.cash_local);
    cashEl.title = formatMoney(ov.cash_local);
  }
  const cfIn = $('cf-in');
  if (cfIn) cfIn.textContent = formatMoney(ov.monthly_income);
  const cfOut = $('cf-out');
  if (cfOut) cfOut.textContent = formatMoney(ov.monthly_expenses);
  const netDiff = formatMoneyDiff(ov.monthly_income, ov.monthly_expenses, ov.cash_local);
  const cfNet = $('cf-net');
  if (cfNet) {
    cfNet.textContent = netDiff.text;
    cfNet.className = cx(TW.num, TW.bold, TW.cfNetVal, netDiff.minor >= 0n ? TW.pos : TW.neg);
  }
  const cfEq = $('cf-equity');
  if (cfEq) cfEq.textContent = formatMoney(pf.total_equity_value);
  const cfDebt = $('cf-debt');
  if (cfDebt) cfDebt.textContent = formatMoney(pf.total_debt_reserve);

  // PT-05 / SA-04 / SA-31: Clean full-width origin/timeline tag row below character name with localized country/scenario name
  const badgeEl = $('badge-timeline');
  if (badgeEl) {
    const tls = (state.bundle && state.bundle.timelines) || [];
    const curTl = tls.find((tl) => tl.id === state.timelineId);
    const rawTl = (curTl && curTl.name) || (state.timelineId === 'main' ? (ru ? 'Основная' : 'Main') : state.timelineId);
    const scId = (curTl && curTl.scenario_id) || ov.scenario_id || '';
    const tlLabel = localizeTimelineLabel(rawTl, state.lang, scId);
    badgeEl.innerHTML = `<span class="${TW.pillTruncText}">${esc(tlLabel)}</span>`;
    badgeEl.title = tlLabel;
    badgeEl.className = pillClass({ tone: 'subtle', trunc: true });
  }

  if (Array.isArray(pf.wealth_trajectory) && pf.wealth_trajectory.length) {
    mergeHistoryPts(pf.wealth_trajectory.slice(-240).map((pt) => ({
      tick: pt.tick,
      date: String(pt.label || '').replace(/\s*\([^)]*\)/g, '').trim(),
      nw: Math.round(Number(pt.value || 0) * 100),
      hp: pt.health !== undefined && pt.health !== null ? Number(pt.health) : Number(ov.health || 0),
      st: pt.stress !== undefined && pt.stress !== null ? Number(pt.stress) : Number(ov.stress || 0),
    })));
  }
}

export function renderTrajectorySVG(): void {
  const wrap = $('svg-chart-wrap');
  if (!wrap) return;
  const ru = state.lang === 'ru';
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const allPts = Array.isArray(state.historyPts) ? state.historyPts : [];
  const deltaBadge = $('cf-delta-badge');

  if (allPts.length < 2) {
    if (deltaBadge) deltaBadge.classList.add('hidden');
    wrap.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'График появится после 2 мес.' : 'Trend appears after 2m.')}</div>`;
    return;
  }

  // PT-48: Compute sparkline window strictly by 24-tick horizon (never sparse 8-year .slice(-24)!)
  const latestPt = allPts[allPts.length - 1];
  const latestTick = Number(latestPt && latestPt.tick || 0);
  let pts = allPts.filter((p) => Number(p.tick || 0) >= latestTick - 24);
  if (pts.length < 2) {
    pts = allPts.slice(-2);
  }
  const isChildFlatWealth = age < 14 && pts.every((p) => Math.abs(Number(p.nw || 0)) < 10000);

  const first = pts[0];
  const last = pts[pts.length - 1];
  const dNw = Math.round(Number(last.nw || 0) - Number(first.nw || 0));
  const rawDeltaTxt = formatReserveDeltaMinor(dNw, ov.net_worth_reserve);
  // QA-15: ALWAYS convert dNw to active display currency BEFORE compact suffix formatting so local symbols never prefix USD magnitude.
  const dispDelta = convertReserveDeltaToDisplay(dNw, ov.net_worth_reserve);
  let nwDeltaTxt = rawDeltaTxt;
  const absDispMajor = Math.abs(dispDelta.minor) / 100;
  if (absDispMajor >= 1_000_000) {
    const sign = dispDelta.minor >= 0 ? '+' : '-';
    const sym = dispDelta.symbol || '$';
    const compactVal = absDispMajor >= 1_000_000_000_000
      ? `${(absDispMajor / 1_000_000_000_000).toFixed(1)}${ru ? ' трлн' : 'T'}`
      : absDispMajor >= 1_000_000_000
        ? `${(absDispMajor / 1_000_000_000).toFixed(1)}${ru ? ' млрд' : 'B'}`
        : `${(absDispMajor / 1_000_000).toFixed(1)}${ru ? ' млн' : 'M'}`;
    nwDeltaTxt = `${sign}${sym}${compactVal}`;
  }
  const spanTicks = Math.max(1, Number(last.tick || 0) - Number(first.tick || 0));
  const periodLabel = ru ? `За ${spanTicks}м` : `${spanTicks}m`;
  const deltaTip = ru
    ? `Изменение чистого капитала за ${spanTicks} мес. (${first.date || ''} → ${last.date || ''})`
    : `Net worth change over ${spanTicks} months (${first.date || ''} → ${last.date || ''})`;

  if (deltaBadge) {
    if (!isChildFlatWealth) {
      deltaBadge.classList.remove('hidden');
      deltaBadge.className = pillClass({ tone: dNw >= 0 ? 'pos' : 'neg', extra: TW.num });
      deltaBadge.textContent = `${periodLabel}: ${nwDeltaTxt}`;
      deltaBadge.title = deltaTip;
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

export function renderMiniMarkets(markets: readonly Partial<MarketRowDTO>[] | null | undefined): void {
  const el = $('markets-mini');
  if (!el) return;
  const top = (markets || []).slice(0, 5);
  if (!top.length) {
    el.innerHTML = `<div class="${cx(TW.muted, TW.smallNote)}">—</div>`;
    return;
  }
  el.innerHTML = top.map((m) => {
    const ch = Number(m.change_1m_pct || 0);
    const cls = ch >= 0 ? TW.pos : TW.neg;
    const sign = ch >= 0 ? '+' : '';
    return `<div class="${TW.kvRow}"><span>${esc(m.ticker || humanizeEnum(m.sector_id))}</span><span class="${TW.num}">${esc(formatMoney(m.price))} <span class="${cls}">${sign}${ch.toFixed(1)}%</span></span></div>`;
  }).join('');
}

// Persistent Conscription / Incarceration Regime Banner (UP-53 / AUD-UI-01)
export function renderRegimeBanner(
  bundle: RegimeBundleInput | null | undefined,
  onNavigate?: ((routeTab: string) => void) | null,
): void {
  const el = $('regime-banner');
  if (!el) return;
  const ru = state.lang === 'ru';
  const procs = (bundle && Array.isArray(bundle.active_processes)) ? bundle.active_processes : [];
  const ov: HUDOverviewInput = (bundle && bundle.overview) || {};
  const regimeProc = procs.find((p) => p.kind === 'prison' || p.kind === 'conscription') || null;
  if (!regimeProc && !ov.in_prison && !ov.in_conscription) {
    el.classList.add('hidden');
    el.classList.remove('is-prison');
    el.innerHTML = '';
    return;
  }
  const isPrison = Boolean((regimeProc && regimeProc.kind === 'prison') || ov.in_prison);
  const title = resolveText(regimeProc && regimeProc.title, '')
    || (isPrison ? (ru ? 'Лишение свободы' : 'Incarceration Active') : (ru ? 'Срочная военная служба' : 'Military Conscription Active'));
  const rem = regimeProc && regimeProc.months_remaining > 0
    ? formatMonths(regimeProc.months_remaining, state.lang)
    : '';
  const eta = regimeProc && regimeProc.eta_date ? ` · ${regimeProc.eta_date}` : '';
  const sub = resolveText(regimeProc && regimeProc.subtitle, '')
    || (isPrison
      ? (ru ? 'Карьера, переезды и часть сделок ограничены до освобождения.' : 'Career, travel, and selected financial actions are restricted until release.')
      : (ru ? 'Военная служба ограничивает гражданскую карьеру и поездки до демобилизации.' : 'Mandatory service restricts civilian career and travel until discharge.'));
  const targetRoute = (regimeProc && regimeProc.route_tab) || (isPrison ? 'people:crime' : 'life:career');

  const regimeTone = isPrison ? 'crit' : 'warn';
  el.classList.remove('hidden');
  el.classList.toggle('is-prison', isPrison);
  el.innerHTML = `
    <div class="${TW.regimeBannerLeft}">
      <span class="${pillClass({ tone: regimeTone })}">${icon(isPrison ? 'gavel' : 'alert', TW.icoXs)} ${esc(title)}${rem ? ` · ${esc(rem)}` : ''}${esc(eta)}</span>
      <span class="${cx(TW.smallNote, TW.muted)}">${esc(sub)}</span>
    </div>
    <button class="${btnClass()}" data-regime-jump="${esc(targetRoute)}" type="button">${esc(ru ? 'Подробнее' : 'Inspect')}</button>`;
  const jumpBtn = el.querySelector<HTMLElement>('[data-regime-jump]');
  if (jumpBtn && onNavigate) {
    jumpBtn.addEventListener('click', () => onNavigate(jumpBtn.dataset.regimeJump || ''));
  }
}

function computeStressMonthlyDrift(
  vs: VitalStatusInput | null | undefined,
  stressBar: VitalBarLike | null | undefined,
  eqTarget: number,
): number {
  if (vs && vs.net_monthly_delta !== undefined && Number.isFinite(Number(vs.net_monthly_delta))) {
    return Number(vs.net_monthly_delta);
  }
  if (vs && vs.stress_net_monthly !== undefined && Number.isFinite(Number(vs.stress_net_monthly))) {
    return Number(vs.stress_net_monthly);
  }
  if (stressBar && stressBar.net_monthly !== undefined && Number.isFinite(Number(stressBar.net_monthly))) {
    return Number(stressBar.net_monthly);
  }
  if (vs && Array.isArray(vs.stress_monthly_drivers) && vs.stress_monthly_drivers.length > 0) {
    return vs.stress_monthly_drivers.reduce((acc, d) => acc + Number((d && d.delta) || 0), 0);
  }
  const cur = Number((stressBar && stressBar.value) ?? 0);
  const target = Number(eqTarget ?? (vs && vs.stress_equilibrium) ?? cur);
  if (!Number.isFinite(cur) || !Number.isFinite(target) || Math.abs(target - cur) < 0.05) {
    return 0;
  }
  const recoverMult = Number((vs && vs.stress_recover_mult) || 1);
  const gainMult = Number((vs && vs.stress_gain_mult) || 1);
  if (cur > target) {
    const dec = (0.55 + 0.025 * (cur - target)) * recoverMult;
    return -Math.min(cur - target, dec);
  }
  const inc = (0.75 + 0.02 * (target - cur)) * gainMult;
  return Math.min(target - cur, inc);
}

// Tier-1 3-Bar Vitals Sidebar (UP-06 / UP-31 / UP-45 / PT-42 / AUD-UI-03)
export function renderVitals(
  vs: VitalStatusInput | null | undefined,
  onApply?: ApplyCommandCallback | null,
  onOpenInspector?: ((tab: string | undefined) => void) | null,
): void {
  const el = $('vitals-inspector');
  if (!el) return;
  const ru = state.lang === 'ru';
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const bars: VitalBarLike[] = (vs && Array.isArray(vs.bars)) ? vs.bars : [];

  const healthBar: VitalBarLike = bars.find((b) => b.id === 'health') || {
    id: 'health',
    label: { text: t('top.health') },
    value: Number(ov.health ?? 80),
    max: 100,
    status: Number(ov.health ?? 80) < 35 ? 'critical' : Number(ov.health ?? 80) < 60 ? 'caution' : 'healthy',
    contributors: [],
  };
  const stressBar: VitalBarLike = bars.find((b) => b.id === 'stress') || {
    id: 'stress',
    label: { text: t('top.stress') },
    value: Number(ov.stress ?? 20),
    max: 100,
    status: Number(ov.stress ?? 20) >= 80 ? 'critical' : Number(ov.stress ?? 20) >= 60 ? 'caution' : 'healthy',
    contributors: [],
  };
  const bwUsed = Number(ov.bandwidth_used ?? 0);
  const bwTotal = Math.max(1, Number(ov.bandwidth_total ?? 100));
  const bwBar: VitalBarLike = bars.find((b) => b.id === 'bandwidth' || b.id === 'load') || {
    id: 'load',
    label: { text: t('top.bandwidth') },
    value: bwUsed,
    max: bwTotal,
    status: bwUsed > bwTotal ? 'critical' : (bwUsed / bwTotal) >= 0.82 ? 'caution' : 'healthy',
    contributors: [],
  };

  let html = '';
  if (vs && Number(vs.bio_age || 0) > 0) {
    const off = Number(vs.bio_age_delta ?? vs.bio_age_offset ?? 0);
    const offTone = off <= 0 ? 'pos' : off >= 5 ? 'neg' : 'warn';
    const offUnit = ru ? ' лет' : 'y';
    html += `
      <div class="${TW.vitalMetaStrip}">
        <span class="${pillClass({ tone: offTone })}">${esc(ru ? 'Биовозраст' : 'Bio-Age')} ${Number(vs.bio_age).toFixed(1)} · ${off >= 0 ? '+' : ''}${off.toFixed(1)}${offUnit}</span>
        ${vs.chronic_burnout ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ru ? 'Выгорание' : 'Burnout')}</span>` : ''}
      </div>`;
  }

  const eqTarget = Math.max(0, Math.min(100, Math.round(Number(vs && vs.stress_equilibrium || 0))));
  const restFloor = Math.max(0, Math.min(100, Math.round(Number(vs && (vs.recovery_floor ?? vs.non_suppressible_floor) || 0))));
  const stressDrift = computeStressMonthlyDrift(vs, stressBar, eqTarget);

  const renderTier1Row = (bar: VitalBarLike, tabKey: string): string => {
    const maxVal = Math.max(1, Number(bar.max || 100));
    const valNum = Number(bar.value || 0);
    const pct = Math.max(0, Math.min(100, (valNum / maxVal) * 100));
    const isBw = tabKey === 'load';
    const isStress = tabKey === 'stress';
    const fillKind: BarFillTone = bar.status === 'critical'
      ? 'critical'
      : bar.status === 'caution'
        ? 'caution'
        : isBw
          ? 'accent'
          : isStress
            ? 'secondary'
            : 'healthy';
    const barLbl = cleanLabel(bar.label, labelKeyOf(bar.label) || bar.id);
    const topDriver = (bar.contributors || [])[0];
    let subline = '';
    if (isStress) {
      const driftStr = Math.abs(stressDrift) >= 0.1 ? `${stressDrift > 0 ? '+' : ''}${stressDrift.toFixed(1)}/${ru ? 'м' : 'mo'}` : '';
      const compactEq = ru ? `Цель ${eqTarget} · Минимум ${restFloor}` : `Target ${eqTarget} · Minimum ${restFloor}`;
      subline = `<div class="${TW.driverLine}"><span class="${TW.driverLineTxt}">${esc(compactEq)}</span>${driftStr ? `<span class="${cx(TW.num, stressDrift > 0.2 ? TW.warn : stressDrift < -0.2 ? TW.pos : TW.muted)}">${esc(driftStr)}</span>` : ''}</div>`;
    } else if (topDriver) {
      const sign = Number(topDriver.delta || 0) > 0 ? '+' : '';
      const cls = topDriver.direction === 'positive' ? TW.pos : topDriver.direction === 'negative' ? TW.neg : TW.muted;
      const lbl = cleanLabel(topDriver.label, labelKeyOf(topDriver.label) || topDriver.category);
      subline = `<div class="${TW.driverLine}"><span class="${TW.driverLineTxt}">${esc(lbl)}</span><span class="${cx(TW.num, cls)}">${sign}${Number(topDriver.delta || 0).toFixed(1)}</span></div>`;
    }
    const eqTick = isStress && eqTarget > 0
      ? `<span class="${TW.vitalsEqTick}" style="left:${eqTarget}%" title="${esc(ru ? `Равновесный стресс: ${eqTarget}` : `Equilibrium Target: ${eqTarget}`)}"></span>`
      : '';
    const capDrivers = (vs && Array.isArray(vs.bandwidth_cap_drivers)) ? vs.bandwidth_cap_drivers : [];
    const bwFormulaTip = isBw && capDrivers.length
      ? infoPopover({
          label: ru ? 'Максимальная нагрузка' : 'Maximum Mental Load',
          what: ru
            ? 'Ваш месячный запас сил на работу, учёбу, хобби, семью и бизнес. Превышение лимита вызывает перегрузку и рост стресса.'
            : 'Your monthly cognitive & energy capacity across work, study, hobbies, family, and ventures. Exceeding it causes strain and stress.',
          formula: `${capDrivers.map((d) => {
            const dKey = labelKeyOf(d.label);
            const lbl = cleanLabel(d.label, dKey || d.category);
            const v = Math.round(Number(d.delta || 0));
            return `${lbl}: ${v > 0 && dKey !== 'bw_cap_base' ? '+' : ''}${v}`;
          }).join(' · ')} = ${Math.round(maxVal)}`,
          improve: ru ? 'Откройте «Разбор (W) → Нагрузка» для детальной раскладки.' : 'Open Inspect (W) → Mental Load for full breakdown.',
        })
      : (isBw ? infoTip('tip.bw') : '');
    return `
      <div class="${cx(TW.vitalRow, TW.vitalRowClickable)}" data-vitals-open="${esc(tabKey)}">
        <div class="${cx('kv-row flex justify-between min-w-0', TW.vitalHeadRow)}"><span class="${TW.vitalLbl}"><span class="${TW.vitalLblTxt}">${esc(barLbl)}</span>${bwFormulaTip}</span><span class="${cx(TW.num, TW.vitalVal)}">${Math.round(valNum)}/${Math.round(maxVal)}</span></div>
        <div class="${TW.barTrackEq}"><div class="${barFillClass(fillKind)}" style="width:${pct.toFixed(1)}%"></div>${eqTick}</div>
        ${subline}
      </div>`;
  };

  html += renderTier1Row(healthBar, 'health');
  html += renderTier1Row(stressBar, 'stress');
  html += renderTier1Row(bwBar, 'load');

  // PT-42 / UP-45: Match urgent sidebar CTA to actual bottleneck (never show Therapy/Sabbatical for low-stress BW overload!)
  const stressVal = Number(stressBar.value || 0);
  const healthVal = Number(healthBar.value || 100);
  const bwOverloaded = bwUsed > bwTotal;
  const stressHigh = stressVal >= 60 || Boolean(vs && vs.chronic_burnout);
  const healthLow = healthVal < 45;
  const rems: VitalRemediationLike[] = (vs && Array.isArray(vs.remediations)) ? vs.remediations : [];
  const isStressOnlyRem = (r: VitalRemediationLike): boolean => {
    const id = `${r.action_id || ''} ${r.command_type || ''}`.toLowerCase();
    return /therapy|sabbatical|vacation|psych|counsel|rehab/.test(id);
  };
  let urgentRems = rems
    .filter((r) => Boolean(r.urgent) && Boolean(r.available) && Boolean(r.command_type) && r.action_id !== 'focus_recover')
    .filter((r) => {
      if (isStressOnlyRem(r) && !stressHigh && !healthLow) return false;
      return true;
    })
    .slice(0, 2);

  // If the only bottleneck is Mental Load overload (low stress, good health), offer a direct workload-relief button
  if (!urgentRems.length && bwOverloaded && !stressHigh && ov.focus !== 'recover') {
    urgentRems = [{
      action_id: 'workload_relief',
      command_type: 'set_focus',
      payload_json: JSON.stringify({ focus: 'recover' }),
      label: ru ? 'Снизить нагрузку (Отдых)' : 'Ease Workload (Rest Focus)',
      subtitle: ru ? 'Переключить фокус месяца на восстановление нагрузки' : 'Switch monthly focus to relieve workload strain',
      urgent: true,
      available: true,
    }];
  }

  if (urgentRems.length) {
    const remBtnCls = btnClass({ variant: stressHigh || healthLow ? 'danger' : 'secondary' });
    html += `
      <div class="${TW.vitalRems}">
        ${urgentRems.map((r, i) => `<button class="${remBtnCls}" data-rem-idx="${i}" type="button" title="${esc(resolveText(r.subtitle, ''))}">${esc(resolveText(r.label, ''))}</button>`).join('')}
      </div>`;
  }

  el.innerHTML = html;
  el.querySelectorAll<HTMLElement>('[data-vitals-open]').forEach((row) => {
    const open = (e: Event): void => {
      const rawTarget = e.target as { closest?: (sel: string) => Element | null } | null;
      if (rawTarget && typeof rawTarget.closest === 'function' && rawTarget.closest('button')) return;
      if (onOpenInspector) onOpenInspector(row.dataset.vitalsOpen);
    };
    row.addEventListener('click', open);
    row.addEventListener('keydown', (e: Event) => {
      const ke = e as KeyboardEvent;
      if (ke.key === 'Enter' || ke.key === ' ') {
        ke.preventDefault();
        if (onOpenInspector) onOpenInspector(row.dataset.vitalsOpen);
      }
    });
  });
  if (onApply && urgentRems.length) {
    el.querySelectorAll<HTMLElement>('[data-rem-idx]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const r = urgentRems[Number(btn.dataset.remIdx)];
        let payload: Record<string, unknown> = {};
        try { if (r.payload_json) payload = JSON.parse(r.payload_json) as Record<string, unknown>; } catch { payload = {}; }
        if (r.command_type) onApply(r.command_type, payload);
      });
    });
  }
}

// 5-Tab Vitals & Wellbeing Inspector Modal (#dlg-vitals) [W] (UP-06 / UP-31 / PT-61 / AUD-UI-04)
export function renderVitalsModal(
  vs: VitalStatusInput | null | undefined,
  ov: HUDOverviewInput | null | undefined,
  onApply?: ApplyCommandCallback | null,
): void {
  const body = $('vitals-modal-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const tab = state.vitalsTab || 'overview';

  document.querySelectorAll<HTMLElement>('[data-vitals-tab]').forEach((b) => {
    const on = b.dataset.vitalsTab === tab;
    b.classList.toggle('active', on);
    b.setAttribute('aria-selected', on ? 'true' : 'false');
  });

  const bars: VitalBarLike[] = (vs && Array.isArray(vs.bars)) ? vs.bars : [];
  const healthBar: VitalBarLike = bars.find((b) => b.id === 'health') || { id: 'health', value: Number((ov && ov.health) ?? 80), max: 100, contributors: [] };
  const stressBar: VitalBarLike = bars.find((b) => b.id === 'stress') || { id: 'stress', value: Number((ov && ov.stress) ?? 20), max: 100, contributors: [] };
  const bwUsed = Number((ov && ov.bandwidth_used) ?? 0);
  const bwTotal = Math.max(1, Number((ov && ov.bandwidth_total) ?? 100));
  const resScore = Math.round(Number((vs && vs.resilience_score) || 0));

  const renderDriverList = (list: readonly VitalDriverLike[] | null | undefined, emptyTxt: string): string => {
    if (!Array.isArray(list) || !list.length) return `<div class="${cx(TW.muted, TW.smallNote)}">${esc(emptyTxt)}</div>`;
    return list.map((d) => {
      const val = Number(d.delta ?? d.value ?? 0);
      const lbl = cleanLabel(d.label || d.name || d.title, labelKeyOf(d.label) || d.category || d.id);
      const cls = d.direction === 'positive' ? TW.pos : d.direction === 'negative' ? TW.neg : (val > 0 ? TW.warn : val < 0 ? TW.pos : TW.muted);
      const valTxt = resolveText(d.value_text, '') || `${val > 0 ? '+' : ''}${val.toFixed(1)}`;
      return `<div class="${TW.kvRow}"><span>${esc(lbl)}</span><span class="${cx(TW.num, TW.bold, cls)}">${esc(valTxt)}</span></div>`;
    }).join('');
  };

  if (tab === 'overview') {
    const bioAge = Number((vs && vs.bio_age) || (ov && ov.age_years) || 0);
    const bioDelta = Number((vs && (vs.bio_age_delta ?? vs.bio_age_offset)) || 0);
    const eq = Math.round(Number((vs && vs.stress_equilibrium) || 0));
    const effPct = Math.round(Number((vs && vs.efficiency_mult) ?? 1) * 100);
    body.innerHTML = `
      <div class="${TW.kpiStrip4}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.health'))}</div><div class="${cx(TW.kpiVal, TW.pos)}">${Math.round(healthBar.value || 0)}/100</div><div class="${TW.kpiSub}">${esc(ru ? 'Биовозраст' : 'Bio-Age')} ${bioAge.toFixed(1)} (${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)})</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.stress'))}</div><div class="${TW.kpiVal}">${Math.round(stressBar.value || 0)}/100</div><div class="${TW.kpiSub}">${esc(ru ? 'Цель стресса' : 'Stress Target')} ${eq}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.bandwidth'))}</div><div class="${cx(TW.kpiVal, TW.accent)}">${bwUsed}/${bwTotal}</div><div class="${TW.kpiSub}">${esc(ru ? 'Эффективность' : 'Efficiency')} ${effPct}%</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Устойчивость' : 'Resilience')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${resScore}/100</div><div class="${TW.kpiSub}">${vs && vs.chronic_burnout ? esc(ru ? 'Хрон. выгорание' : 'Chronic Burnout') : esc(ru ? 'Стабильно' : 'Steady')}</div></div>
      </div>
      <div class="${TW.cardGrid2}">
        <div class="${TW.subCard}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Ключевые факторы здоровья' : 'Top Health Drivers')}</div>
          ${renderDriverList(healthBar.contributors, ru ? 'Факторы здоровья сбалансированы.' : 'Health factors are balanced.')}
        </div>
        <div class="${TW.subCard}">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Ключевые факторы стресса' : 'Top Stress Drivers')}</div>
          ${renderDriverList(stressBar.contributors, ru ? 'Стрессовые факторы минимальны.' : 'Stress drivers are minimal.')}
        </div>
      </div>`;
    return;
  }

  if (tab === 'health') {
    const bioAge = Number((vs && vs.bio_age) || (ov && ov.age_years) || 0);
    const bioDelta = Number((vs && (vs.bio_age_delta ?? vs.bio_age_offset)) || 0);
    body.innerHTML = `
      <div class="${TW.kpiStrip}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.health'))}</div><div class="${cx(TW.kpiVal, TW.pos)}">${Math.round(healthBar.value || 0)}/100</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Биовозраст' : 'Biological Age')}</div><div class="${cx(TW.kpiVal, bioDelta <= 0 ? TW.pos : TW.warn)}">${bioAge.toFixed(1)}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Смещение' : 'Bio-Age Delta')}</div><div class="${cx(TW.kpiVal, bioDelta <= 0 ? TW.pos : TW.neg)}">${bioDelta >= 0 ? '+' : ''}${bioDelta.toFixed(1)} ${esc(ru ? 'лет' : 'yr')}</div></div>
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Месячные факторы здоровья' : 'Monthly Health Contributors')}</div>
        ${renderDriverList(healthBar.contributors, ru ? 'Нет активных сдвигов здоровья.' : 'No active monthly health shifts.')}
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Модификаторы здоровья и состояния' : 'Health Modifiers & Conditions')}</div>
        ${renderDriverList(vs && vs.health_modifiers, ru ? 'Активных хронических модификаторов нет.' : 'No active chronic health modifiers.')}
      </div>`;
    return;
  }

  if (tab === 'stress') {
    const stressVal = Math.max(0, Math.min(100, Math.round(Number(stressBar.value || 0))));
    const eq = Math.max(0, Math.min(100, Math.round(Number((vs && vs.stress_equilibrium) || 0))));
    const amb = Math.round(Number((vs && vs.work_life_ambient) || 0));
    const floor = Math.round(Number((vs && (vs.recovery_floor ?? vs.non_suppressible_floor)) || 0));
    const relief = Number((vs && vs.main_relief_per_month) || 0);
    const monthlyDrivers = (vs && Array.isArray(vs.stress_monthly_drivers))
      ? vs.stress_monthly_drivers
      : [];
    const netDrift = computeStressMonthlyDrift(vs, stressBar, eq);
    const settlingLbl = stressVal > eq + 2
      ? (ru ? 'Снижается к равновесию' : 'Settling Toward Equilibrium')
      : stressVal < eq - 2
        ? (ru ? 'Тянется к равновесию' : 'Rising Toward Equilibrium')
        : (ru ? 'В равновесии' : 'At Equilibrium');
    const barFillCls: BarFillTone = stressVal >= 80 ? 'critical' : stressVal >= 60 ? 'caution' : 'secondary';

    body.innerHTML = `
      <div class="${cx(TW.card, TW.vitalsStressHero)}">
        <div class="${TW.sectionHeaderRow}">
          <div class="${TW.footerBtnGroup}">
            <strong class="${TW.cardTitle}">${esc(ru ? 'Текущий уровень стресса' : 'Effective Stress Level')}</strong>
            <span class="${pillClass({ tone: stressVal >= 60 ? 'warn' : 'pos' })}">${esc(settlingLbl)}</span>
          </div>
          <span class="${cx(TW.num, TW.bold)}">${stressVal} <span class="${TW.muted}">/ 100</span></span>
        </div>
        <div class="${TW.vitalsEqBarWrap}">
          <div class="${cx('bar-track bar-track-eq relative bg-surface-3 rounded-full overflow-visible', TW.vitalsStressTrack)}">
            <div class="${barFillClass(barFillCls)}" style="width:${stressVal}%"></div>
            <span class="${TW.vitalsEqTick}" style="left:${eq}%" title="${esc(ru ? `Равновесная цель: ${eq}` : `Equilibrium Target: ${eq}`)}"></span>
          </div>
          <div class="${cx(TW.kvRow, TW.muted, TW.smallNote, TW.num)}">
            <span>0 (${esc(ru ? 'Покой' : 'Calm')})</span>
            <span>${esc(ru ? 'Равновесие' : 'Target Equilibrium')}: ${eq}</span>
            <span>100 (${esc(ru ? 'Выгорание' : 'Burnout')})</span>
          </div>
        </div>
      </div>

      <div class="${TW.vitalsEqBox}">
        <div class="${TW.sectionHeaderRow}">
          <span class="${TW.sectionTitle}">${esc(ru ? '3-уровневая модель расчёта стресса' : '3-Layer Stress Reconciliation Model')}</span>
          <span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(ru ? 'ед. стресса · /мес.' : 'stress pts · /mo')}</span>
        </div>
        <div class="${TW.vitalsEqLayerHighlight}">
          <div class="${TW.kvRow}">
            <strong>(A) ${esc(ru ? 'Текущий эффективный стресс' : 'Current Effective Stress')}</strong>
            <span class="${cx(TW.num, TW.bold)}">${stressVal}/100</span>
          </div>
        </div>
        <div class="${TW.vitalsEqLayer}">
          <div class="${TW.kvRow}">
            <strong>(B) ${esc(ru ? 'Равновесная цель отдыха' : 'Resting Equilibrium Target')}</strong>
            <span class="${cx(TW.num, TW.bold, TW.accent)}">${eq}</span>
          </div>
          <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}"><span>${esc(ru ? 'Фон работа / жизнь' : 'Work-Life Ambient')}</span><span class="${TW.num}">${amb}</span></div>
          <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}"><span>${esc(ru ? 'Базовый пол отдыха' : 'Recovery Floor')}</span><span class="${TW.num}">${floor}</span></div>
          <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}"><span>${esc(ru ? 'Восстановление в месяц' : 'Monthly Relief Capacity')}</span><span class="${cx(TW.num, TW.pos)}">${relief >= 0 ? '-' : ''}${Math.abs(relief).toFixed(1)}/${esc(ru ? 'м' : 'mo')}</span></div>
          <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}"><span>${esc(ru ? 'Режим восстановления' : 'Recovery Mode')}</span><span class="${pillClass({ tone: vs && vs.is_recovery_mode ? 'pos' : '' })}">${esc(vs && vs.is_recovery_mode ? (ru ? 'Активен' : 'Active') : (ru ? 'Обычный' : 'Standard'))}</span></div>
        </div>
        <div class="${TW.vitalsEqLayer}">
          <div class="${TW.kvRow}">
            <strong>(C) ${esc(ru ? 'Прогноз месячного сдвига' : 'Projected Monthly Drift')}</strong>
            <span class="${cx(TW.num, TW.bold, netDrift > 0.2 ? TW.warn : netDrift < -0.2 ? TW.pos : TW.muted)}">${netDrift > 0 ? '+' : ''}${netDrift.toFixed(2)}/${esc(ru ? 'м' : 'mo')}</span>
          </div>
          ${renderDriverList(monthlyDrivers, ru ? 'Нет заметных источников стресса.' : 'No major stress drivers.')}
        </div>
      </div>

      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Драйверы базового пола' : 'Baseline Floor Drivers')}</div>
        ${renderDriverList((vs && vs.floor_drivers) || (vs && vs.stress_modifiers), ru ? 'Базовый пол на минимуме.' : 'Baseline floor is at minimum.')}
      </div>`;
    return;
  }

  if (tab === 'load') {
    const effPct = Math.round(Number((vs && vs.efficiency_mult) ?? 1) * 100);
    const strain = Number((vs && vs.strain_level) || 0);
    const bwBar = bars.find((b) => b.id === 'bandwidth' || b.id === 'load');
    const capDrivers = (vs && Array.isArray(vs.bandwidth_cap_drivers)) ? vs.bandwidth_cap_drivers : [];
    const capRowsHTML = capDrivers.length
      ? capDrivers.map((d) => {
          const v = Math.round(Number(d.delta || 0));
          const dKey = labelKeyOf(d.label);
          const isBase = dKey === 'bw_cap_base';
          const lbl = cleanLabel(d.label, dKey || d.category);
          const cls = isBase ? '' : (v > 0 ? TW.pos : v < 0 ? TW.neg : TW.muted);
          return `<div class="${TW.kvRow}"><span>${esc(lbl)}</span><span class="${cx(TW.num, TW.bold, cls)}">${isBase ? v : `${v > 0 ? '+' : ''}${v}`}</span></div>`;
        }).join('') + `<div class="${cx(TW.kvRow, TW.dividerTop)}"><strong>${esc(ru ? 'Итого максимум (лимит 80–115)' : 'Total Maximum Capacity (80–115 range)')}</strong><span class="${cx(TW.num, TW.bold, TW.accent)}">${bwTotal}</span></div>`
      : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'База 100 ± бонус силы воли (1.5 за очко от 10) − штрафы здоровья.' : 'Base 100 ± Willpower bonus (1.5 per point from 10) − health penalties.')}</div>`;
    const bwContribs = (bwBar && Array.isArray(bwBar.contributors)) ? bwBar.contributors : [];
    const bwRowsHTML = bwContribs.length
      ? bwContribs.map((d) => {
          const val = Number(d.delta ?? d.value ?? 0);
          const lbl = cleanLabel(d.label || d.name || d.title, labelKeyOf(d.label) || d.category || d.id);
          const valTxt = resolveText(d.value_text, '') || `${val > 0 ? '+' : ''}${Math.round(val)}`;
          const cls = val > 0 ? TW.warn : val < 0 ? TW.pos : TW.muted;
          return `<div class="${TW.kvRow}"><span>${esc(lbl)}</span><span class="${cx(TW.num, TW.bold, cls)}">${esc(valTxt)}</span></div>`;
        }).join('') + `<div class="${cx(TW.kvRow, TW.dividerTop)}"><strong>${esc(ru ? 'Итого текущая нагрузка' : 'Total Current Load')}</strong><span class="${cx(TW.num, TW.bold, TW.accent)}">${bwUsed}/${bwTotal}</span></div>`
      : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет активных затрат нагрузки.' : 'No active monthly load commitments.')}</div>`;
    const effDrivers = (vs && Array.isArray(vs.efficiency_drivers)) ? vs.efficiency_drivers : [];
    body.innerHTML = `
      <div class="${TW.kpiStrip}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.bandwidth'))}</div><div class="${cx(TW.kpiVal, TW.accent)}">${bwUsed}/${bwTotal}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Эффективность' : 'Efficiency Multiplier')}</div><div class="${cx(TW.kpiVal, effPct >= 95 ? TW.pos : TW.warn)}">${effPct}%</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Перегрузка' : 'Strain Level')}</div><div class="${cx(TW.kpiVal, strain > 0 ? TW.neg : TW.pos)}">${strain.toFixed(1)}</div></div>
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Как рассчитывается максимальная нагрузка' : 'How Maximum Mental Load Is Calculated')}</div>
        ${capRowsHTML}
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Текущие затраты нагрузки' : 'Current Load Breakdown')}</div>
        ${bwRowsHTML}
      </div>
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Факторы эффективности' : 'Efficiency Factors')}</div>
        ${renderDriverList(effDrivers, ru ? 'Эффективность в пределах нормы.' : 'Efficiency is within healthy range.')}
      </div>`;
    return;
  }

  // Tab 5: Resilience & Care (PT-61: safe LocalizedText unwrapping + real value_text/delta + no focus_recover + hide empty care card)
  const coping = (vs && Array.isArray(vs.coping_traits)) ? vs.coping_traits : [];
  const hab = (vs && Array.isArray(vs.relief_habituation)) ? vs.relief_habituation : [];
  const traumas = (vs && Array.isArray(vs.active_traumas)) ? vs.active_traumas : [];
  const afterglows = (vs && Array.isArray(vs.active_afterglows)) ? vs.active_afterglows : [];
  const needsCare = Number(stressBar.value || 0) >= 55 || Number(healthBar.value || 100) < 60 || Boolean(vs && vs.chronic_burnout);
  const rems: VitalRemediationLike[] = (vs && Array.isArray(vs.remediations))
    ? vs.remediations.filter((r) => Boolean(r.available) && Boolean(r.command_type) && r.action_id !== 'focus_recover' && (Boolean(r.urgent) || needsCare))
    : [];

  const formatHabVal = (h: VitalDriverLike | null | undefined): string => {
    const explicit = resolveText(h && h.value_text, '');
    if (explicit) return explicit;
    if (h && h.effectiveness_pct !== undefined && h.effectiveness_pct !== null) {
      return `${Math.round(Number(h.effectiveness_pct))}%`;
    }
    if (h && h.pct !== undefined && h.pct !== null) {
      return `${Math.round(Number(h.pct))}%`;
    }
    if (h && h.delta !== undefined && h.delta !== null) {
      const d = Number(h.delta);
      return `${d > 0 ? '+' : ''}${d.toFixed(1)}`;
    }
    return '—';
  };

  body.innerHTML = `
    <div class="${TW.kpiStrip}">
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Устойчивость' : 'Resilience Score')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${resScore}/100</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Активные травмы' : 'Active Traumas')}</div><div class="${cx(TW.kpiVal, traumas.length ? TW.warn : TW.pos)}">${traumas.length}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Подъёмы' : 'Active Afterglows')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${afterglows.length}</div></div>
    </div>
    ${coping.length ? `<div class="${TW.subCard}"><div class="${TW.sectionTitle}">${esc(ru ? 'Черты совладания' : 'Coping Traits')}</div><div class="${TW.chipRow}">${coping.map((c) => {
      const lbl = typeof c === 'string'
        ? humanizeEnum(c)
        : cleanLabel(c && (c.label || c.name || c.title), labelKeyOf(c && c.label) || (c && (c.id || c.category)));
      const valTxt = c && typeof c === 'object' ? resolveText(c.value_text, '') : '';
      return `<span class="${pillClass()}">${esc(lbl)}${valTxt ? ` · ${esc(valTxt)}` : ''}</span>`;
    }).join('')}</div></div>` : ''}
    ${hab.length ? `<div class="${TW.subCard}"><div class="${TW.sectionTitle}">${esc(ru ? 'Привыкание к источникам отдыха' : 'Relief Habituation')}</div>${hab.map((h) => {
      const lbl = cleanLabel(h && (h.label || h.name || h.title), labelKeyOf(h && h.label) || (h && (h.channel || h.category || h.id)));
      return `<div class="${TW.kvRow}"><span>${esc(lbl)}</span><span class="${TW.num}">${esc(formatHabVal(h))}</span></div>`;
    }).join('')}</div>` : ''}
    <div class="${TW.subCard}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Источники поддержки и буферы' : 'Buffer Sources')}</div>
      ${renderDriverList(vs && vs.buffer_sources, ru ? 'Нет дополнительных буферов.' : 'No extra buffer sources active.')}
    </div>
    ${rems.length ? `
    <div class="${TW.subCard}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Доступные действия по восстановлению' : 'Available Care & Relief Actions')}</div>
      <div class="${TW.actionRow}">${rems.map((r, i) => {
        const cls = btnClass({ variant: r.urgent ? 'primary' : 'secondary', card: true });
        return `<button class="${cls}" data-vitals-rem="${i}" type="button" title="${esc(resolveText(r.subtitle, ''))}">${esc(resolveText(r.label, ''))}</button>`;
      }).join('')}</div>
    </div>` : ''}`;

  if (onApply && rems.length) {
    body.querySelectorAll<HTMLElement>('[data-vitals-rem]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const r = rems[Number(btn.dataset.vitalsRem)];
        let payload: Record<string, unknown> = {};
        try { if (r.payload_json) payload = JSON.parse(r.payload_json) as Record<string, unknown>; } catch { payload = {}; }
        if (r.command_type) onApply(r.command_type, payload);
      });
    });
  }
}
