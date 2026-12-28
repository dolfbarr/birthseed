/*! Offline Fluid SVG Visualizations with Strict Fixed Gutters & Zero Overlaps (v2.7.0) */

import { esc, formatMoney, formatAge } from './format.js';
import { t, formatCompactMoney, localizeCountryISO } from './i18n_ui.js';
import { state, isLightTheme } from './state.js';
import { TW, cx as twCx, btnClass, pillClass } from './tw_classes.js';
import {
  WORLD_MAP_WIDTH,
  WORLD_MAP_HEIGHT,
  WORLD_GLOBE_OUTLINE,
  WORLD_GRATICULES,
  WORLD_COUNTRY_PATHS,
  WORLD_COUNTRY_CENTROIDS,
  WORLD_SMALL_ISOS,
  projectNaturalEarth,
} from './world_geo_data.js';
import type {
  AgingPortraitOverview,
  CashflowLineItem,
  CashflowMeta,
  DonutBucket,
  FamilyTreeData,
  FamilyTreeNode,
  FIREPoint,
  GompertzSurvivalView,
  LifeAlbumData,
  MigrationOverlay,
  MyGrainSparklinePoint,
  RendererMoneyLike,
  ShareableLifeSummary,
  SparklineOptions,
  SparklinePoint,
  TimelineRow,
  TrajectoryMeta,
  TypologyPalette,
  VillageDioramaOptions,
  VillagePlot,
  WorldMapCountry,
} from './types/renderers.js';

const CHART_COLORS: readonly string[] = [
  'var(--chart-1)',
  'var(--chart-2)',
  'var(--chart-3)',
  'var(--chart-4)',
  'var(--chart-5)',
  'var(--chart-6)',
  'var(--chart-7)',
  'var(--chart-8)',
];

function rgbHex(r: number, g: number, b: number): string {
  const h = (n: number): string => Math.max(0, Math.min(255, Math.round(n))).toString(16).padStart(2, '0');
  return String.fromCharCode(35) + h(r) + h(g) + h(b);
}

const DISPLAY_CCY_SYMBOLS: Record<string, string> = {
  usd: '$',
  eur: '€',
  gbp: '£',
  rub: '₽',
  jpy: '¥',
  cny: '¥',
  chf: 'CHF ',
  cad: 'CA$',
  aud: 'A$',
  krw: '₩',
  inr: '₹',
  brl: 'R$',
  pln: 'zł',
  try: '₺',
  sek: 'kr',
  nok: 'kr',
};

function activeDisplayCurrencySymbol(moneyOrMeta: RendererMoneyLike | TrajectoryMeta | null | undefined = null): string {
  const pickSym = (obj: RendererMoneyLike | TrajectoryMeta | null | undefined): string => {
    if (!obj || typeof obj !== 'object') return '';
    if (obj.display && typeof obj.display.symbol === 'string' && obj.display.symbol.trim()) {
      return obj.display.symbol.trim();
    }
    if (typeof obj.symbol === 'string' && obj.symbol.trim()) {
      return obj.symbol.trim();
    }
    if (typeof obj.currency_symbol === 'string' && obj.currency_symbol.trim()) {
      return obj.currency_symbol.trim();
    }
    if (typeof obj.formatted === 'string') {
      const m = obj.formatted.trim().match(/^[-+]?\s*([^\d\s.,-]+)/);
      if (m && m[1]) return m[1];
    }
    return '';
  };
  const direct = pickSym(moneyOrMeta);
  if (direct) return direct;
  const b = state && state.bundle;
  if (b) {
    const ov = b.overview as (typeof b.overview & { cash_reserve?: RendererMoneyLike }) | undefined;
    const pf = b.portfolio;
    const fromBundle = pickSym(ov && ov.cash_reserve)
      || pickSym(ov && ov.net_worth_reserve)
      || pickSym(pf && pf.net_worth_reserve)
      || pickSym(pf && pf.total_cash_reserve);
    if (fromBundle) return fromBundle;
  }
  const code = String((state && state.displayCurrency) || '').toLowerCase();
  if (code && DISPLAY_CCY_SYMBOLS[code]) return DISPLAY_CCY_SYMBOLS[code];
  return '$';
}

// 1. Compact Left-Rail Sparkline (40px single-series emerald area curve matching Stitch 1:1)
export function buildCompactSparklineSVG(pts: readonly SparklinePoint[] | null | undefined, opts: SparklineOptions = {}): string {
  if (!pts || !pts.length) {
    return `<div class="${twCx(TW.muted, TW.smallNote)}">${esc(t('story.no_chapters'))}</div>`;
  }
  const hideWealth = Boolean(opts.hideWealth);
  const w = 236;
  const h = 42;
  const padX = 4;
  const padY = 5;
  const xs = (i: number): number => (pts.length === 1 ? w / 2 : padX + (i / (pts.length - 1)) * (w - padX * 2));
  const series = hideWealth ? pts.map((p) => Number(p.hp || 0)) : pts.map((p) => Number(p.nw || 0));
  const minV = Math.min(...series);
  const maxV = Math.max(...series, minV + 1);
  const ys = (v: number): number => h - padY - ((v - minV) / (maxV - minV)) * (h - padY * 2);
  const linePts = series.map((v, i) => `${xs(i).toFixed(1)},${ys(v).toFixed(1)}`).join(' ');
  const areaPts = `${xs(0).toFixed(1)},${h} ${linePts} ${xs(series.length - 1).toFixed(1)},${h}`;
  const lastX = xs(series.length - 1).toFixed(1);
  const lastY = ys(series[series.length - 1]).toFixed(1);
  const strokeCol = hideWealth ? 'var(--accent)' : 'var(--positive)';
  const startLbl = opts.startDate || (pts[0] && pts[0].date) || '';
  const endLbl = opts.endDate || (pts[pts.length - 1] && pts[pts.length - 1].date) || '';

  return `
    <svg viewBox="0 0 ${w} ${h}" class="${TW.sparkSvg}" role="img" aria-label="${esc(t('pane.trajectory'))}">
      <defs>
        <linearGradient id="bs-spark-grad" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="${strokeCol}" stop-opacity="0.24" />
          <stop offset="100%" stop-color="${strokeCol}" stop-opacity="0.01" />
        </linearGradient>
      </defs>
      <polygon points="${areaPts}" fill="url(#bs-spark-grad)" />
      <polyline fill="none" stroke="${strokeCol}" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round" points="${linePts}" />
      <circle cx="${lastX}" cy="${lastY}" r="2.6" fill="${strokeCol}" />
    </svg>
    ${(startLbl || endLbl) ? `<div class="${TW.sparkAxisRow}"><span class="${TW.num}">${esc(startLbl)}</span><span class="${TW.num}">${esc(endLbl)}</span></div>` : ''}`;
}

// 2. Full Interactive Multi-Series Trajectory Chart (UP-23: Tick-filtered standardized horizons 1Y/2Y/5Y/Birth/Inheritance)
export function buildFullTrajectorySVG(
  pts: readonly SparklinePoint[] | null | undefined,
  rangeOrHorizon: number | string = '5y',
  meta: TrajectoryMeta = {},
): string {
  const allPts: readonly SparklinePoint[] = Array.isArray(pts) ? pts : [];
  let sliced: readonly SparklinePoint[] = allPts;
  if (typeof rangeOrHorizon === 'number') {
    const lastTick = allPts.length ? Number(allPts[allPts.length - 1].tick || 0) : 0;
    const minTick = Math.max(0, lastTick - Math.max(12, rangeOrHorizon));
    const byTick = allPts.filter((p) => Number(p.tick || 0) >= minTick);
    sliced = byTick.length >= 2 ? byTick : allPts.slice(-Math.max(12, rangeOrHorizon));
  } else {
    const hKey = String(rangeOrHorizon || '5y').toLowerCase();
    const curTick = Number((meta && meta.current_tick) || (allPts.length ? allPts[allPts.length - 1].tick : 0) || 0);
    const birthTick = Number((meta && meta.birth_tick) || 0);
    const inhTick = Number((meta && meta.inherited_tick) || 0);
    let cutoff = 0;
    if (hKey === '1m' || hKey === 'month') cutoff = Math.max(0, curTick - 1);
    else if (hKey === 'ytd') cutoff = Math.max(0, curTick - ((curTick % 12) || 12));
    else if (hKey === '1y' || hKey === 'year') cutoff = Math.max(0, curTick - 12);
    else if (hKey === '2y') cutoff = Math.max(0, curTick - 24);
    else if (hKey === '5y') cutoff = Math.max(0, curTick - 60);
    else if (hKey === 'inheritance') cutoff = Math.max(0, inhTick);
    else if (hKey === 'birth' || hKey === 'life' || hKey === 'all') cutoff = Math.max(0, birthTick);
    const filtered = allPts.filter((p) => Number(p.tick || 0) >= cutoff);
    sliced = filtered.length >= 2 ? filtered : allPts;
  }
  if (sliced.length < 2) {
    return `<div class="${twCx(TW.muted, TW.smallNote)}">${esc(t('story.no_chapters'))}</div>`;
  }
  const w = 780;
  const h = 215;
  const leftG = 78;
  const rightG = 20;
  const topG = 16;
  const botG = 28;
  const plotW = w - leftG - rightG;
  const plotH = h - topG - botG;

  const sym = activeDisplayCurrencySymbol(meta);
  const ru = state.lang === 'ru';
  const vals = sliced.map((p) => Number(p.nw || 0) / 100);
  const incVals = sliced.map((p) => Number(p.income || 0) * 12 / 100);
  const expVals = sliced.map((p) => Number(p.expenses || 0) * 12 / 100);
  const hasFlow = incVals.some((v) => v > 0) || expVals.some((v) => v > 0);
  const allMoney = hasFlow ? vals.concat(incVals, expVals) : vals;
  const minV = Math.min(...allMoney, 0);
  const maxV = Math.max(...allMoney, minV + 1000);
  const xs = (i: number): number => leftG + (i / (sliced.length - 1)) * plotW;
  const ys = (v: number): number => topG + plotH - ((v - minV) / (maxV - minV)) * plotH;
  const yPct = (v: number | undefined): number => topG + plotH - (Math.max(0, Math.min(100, Number(v || 0))) / 100) * plotH;

  const fmtAxis = (n: number): string => {
    const abs = Math.abs(n);
    const s = n < 0 ? '-' : '';
    if (abs >= 1e6) return `${s}${sym}${(abs / 1e6).toFixed(1)}${ru ? ' млн' : 'M'}`;
    if (abs >= 1e3) return `${s}${sym}${Math.round(abs / 1e3)}${ru ? ' тыс.' : 'k'}`;
    return `${s}${sym}${Math.round(abs)}`;
  };

  const gridLines = [0, 0.5, 1].map((frac) => {
    const val = minV + (maxV - minV) * frac;
    const y = ys(val);
    return `
      <line x1="${leftG}" y1="${y.toFixed(1)}" x2="${w - rightG}" y2="${y.toFixed(1)}" stroke="var(--border)" stroke-width="1" stroke-dasharray="3,3" />
      <text x="${leftG - 8}" y="${(y + 4).toFixed(1)}" text-anchor="end" fill="var(--muted)" font-size="11">${esc(fmtAxis(val))}</text>`;
  }).join('');

  const xLabels = [0, Math.floor((sliced.length - 1) / 2), sliced.length - 1].map((idx) => {
    const pt = sliced[idx];
    const anchor = idx === 0 ? 'start' : idx === sliced.length - 1 ? 'end' : 'middle';
    return `<text x="${xs(idx).toFixed(1)}" y="${h - 8}" text-anchor="${anchor}" fill="var(--muted)" font-size="11">${esc(pt.date || `t${pt.tick}`)}</text>`;
  }).join('');

  const areaPts = `${xs(0).toFixed(1)},${(topG + plotH).toFixed(1)} ${sliced.map((p, i) => `${xs(i).toFixed(1)},${ys(Number(p.nw || 0) / 100).toFixed(1)}`).join(' ')} ${xs(sliced.length - 1).toFixed(1)},${(topG + plotH).toFixed(1)}`;
  const nwPts = sliced.map((p, i) => `${xs(i).toFixed(1)},${ys(Number(p.nw || 0) / 100).toFixed(1)}`).join(' ');
  const incPts = hasFlow ? sliced.map((_p, i) => `${xs(i).toFixed(1)},${ys(incVals[i]).toFixed(1)}`).join(' ') : '';
  const expPts = hasFlow ? sliced.map((_p, i) => `${xs(i).toFixed(1)},${ys(expVals[i]).toFixed(1)}`).join(' ') : '';
  const hpPts = sliced.map((p, i) => `${xs(i).toFixed(1)},${yPct(p.hp).toFixed(1)}`).join(' ');
  const stPts = sliced.map((p, i) => `${xs(i).toFixed(1)},${yPct(p.st).toFixed(1)}`).join(' ');

  return `
    <div class="${TW.vizBox}">
      <svg viewBox="0 0 ${w} ${h}" class="${TW.vizSvgFull}" role="img" aria-label="${esc(t('money.traj_title'))}">
        ${gridLines}
        ${xLabels}
        <polygon points="${areaPts}" fill="var(--positive)" opacity="0.12" />
        <polyline fill="none" stroke="var(--positive)" stroke-width="2.2" stroke-linejoin="round" points="${nwPts}" />
        ${incPts ? `<polyline fill="none" stroke="var(--chart-2)" stroke-width="1.8" stroke-linejoin="round" points="${incPts}" />` : ''}
        ${expPts ? `<polyline fill="none" stroke="var(--negative)" stroke-width="1.6" stroke-dasharray="4,2" stroke-linejoin="round" points="${expPts}" />` : ''}
        <polyline fill="none" stroke="var(--accent)" stroke-width="1.4" stroke-linejoin="round" points="${hpPts}" />
        <polyline fill="none" stroke="var(--warning)" stroke-width="1.3" stroke-dasharray="3,3" points="${stPts}" />
      </svg>
      <div class="${TW.svgLegendRow}">
        <span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-pos bg-positive')}"></i>${esc(t('top.networth'))}</span>
        ${hasFlow ? `<span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-chart2 bg-chart-2')}"></i>${esc(state.lang === 'ru' ? 'Годовой доход' : 'Annual Income')}</span><span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-neg bg-negative')}"></i>${esc(state.lang === 'ru' ? 'Годовые расходы' : 'Annual Expenses')}</span>` : ''}
        <span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-accent bg-accent')}"></i>${esc(t('top.health'))} · 0–100</span>
        <span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-warn bg-warning')}"></i>${esc(t('top.stress'))} · 0–100</span>
      </div>
    </div>`;
}

// 3. Cashflow Waterfall SVG (20px stepped horizontal bars with clean fixed label gutter — Stitch 1:1)
export function buildCashflowWaterfallSVG(
  cfMeta: CashflowMeta,
  cfItems: readonly CashflowLineItem[] | null | undefined,
): string {
  const sumGroup = (g: string): number => (cfItems || []).filter((i) => i.group === g).reduce((acc, i) => acc + Math.max(0, Number(i.amount && i.amount.minor_units || 0)), 0);
  const activeIn = sumGroup('active_income');
  const passiveIn = sumGroup('passive_income');
  const taxOut = sumGroup('tax_and_statutory');
  const livOut = sumGroup('housing_and_living');
  const debtOut = sumGroup('debt_service');
  const gross = activeIn + passiveIn;
  const net = gross - (taxOut + livOut + debtOut);
  const sym = (cfMeta.total_income && ((cfMeta.total_income.display && cfMeta.total_income.display.symbol) || cfMeta.total_income.symbol)) || '$';
  const fmtOut = (minor: number): string => (minor > 0 ? `-${formatCompactMoney({ minor_units: String(minor), symbol: sym })}` : `${sym}0`);

  const maxV = Math.max(gross, taxOut + livOut + debtOut, Math.abs(net), 1);
  const pctOf = (v: number): number => Math.max(v > 0 ? 2 : 0, Math.min(100, (v / maxV) * 100));
  const taxOff = gross > 0 ? Math.max(0, ((gross - taxOut) / maxV) * 100) : 0;
  const livOff = gross > 0 ? Math.max(0, ((gross - taxOut - livOut) / maxV) * 100) : 0;
  const debtOff = gross > 0 ? Math.max(0, ((gross - taxOut - livOut - debtOut) / maxV) * 100) : 0;

  const rows = [
    { label: t('money.inflow'), w: pctOf(gross), off: 0, color: 'var(--accent)', disp: formatMoney(cfMeta.total_income) },
    { label: t('money.tax_due'), w: pctOf(taxOut), off: taxOff, color: 'var(--negative)', disp: fmtOut(taxOut) },
    { label: t('sub.housing'), w: pctOf(livOut), off: livOff, color: 'var(--secondary)', disp: fmtOut(livOut) },
    { label: t('money.debt'), w: pctOf(debtOut), off: debtOff, color: 'var(--warning)', disp: fmtOut(debtOut) },
    { label: t('money.net'), w: pctOf(Math.abs(net)), off: 0, color: net >= 0 ? 'var(--positive)' : 'var(--negative)', disp: formatMoney(cfMeta.net_monthly) },
  ];

  return `
    <div class="${TW.waterfallList}" role="img" aria-label="${esc(t('money.waterfall'))}">
      ${rows.map((r) => `
          <div class="${TW.wfRow}">
            <span class="${TW.wfLbl}">${esc(r.label)}</span>
            <div class="${TW.wfTrack}"><div class="${TW.wfBar}" style="width:${r.w.toFixed(1)}%;margin-left:${r.off.toFixed(1)}%;background:${r.color}"></div></div>
            <span class="${TW.wfVal}">${esc(r.disp)}</span>
          </div>`).join('')}
    </div>`;
}

interface SankeyRawNode {
  label: string;
  value: number;
  color: string;
  isSavings?: boolean;
}

interface SankeyLayoutNode extends SankeyRawNode {
  y: number;
  h: number;
}

// 3B. Offline Editorial SVG Sankey Diagram (UP-18 / UP-22 / UP-80 / UP-81 — 100% theme-token driven, zero hexes)
export function buildCashflowSankeySVG(
  cfMeta: CashflowMeta | null | undefined,
  cfItems: readonly CashflowLineItem[] | null | undefined,
  horizonKey = 'month',
): string {
  const ru = state.lang === 'ru';
  const m: CashflowMeta = cfMeta || {};
  const horizons = (m.horizons && typeof m.horizons === 'object') ? m.horizons : null;
  const hData = (horizons && horizons[horizonKey]) || null;

  const minorOf = (moneyObj: RendererMoneyLike | null | undefined): number => Math.max(0, Math.abs(Number((moneyObj && ((moneyObj.display && moneyObj.display.minor_units) ?? moneyObj.minor_units)) || 0)));
  const sumLines = (lines: readonly CashflowLineItem[] | undefined): number => (Array.isArray(lines) ? lines : []).reduce((acc, ln) => acc + minorOf(ln.amount), 0);
  const sumGroup = (g: string): number => (cfItems || []).filter((i) => i.group === g).reduce((acc, i) => acc + minorOf(i.amount), 0);

  const sym = (m.total_income && ((m.total_income.display && m.total_income.display.symbol) || m.total_income.symbol)) || '$';
  const fmtVal = (minor: number): string => formatCompactMoney({ minor_units: String(Math.round(minor)), symbol: sym });

  const activeLines = hData ? (hData.active_income || []) : (cfItems || []).filter((i) => i.group === 'active_income');
  const passiveLines = hData ? (hData.passive_income || []) : (cfItems || []).filter((i) => i.group === 'passive_income');

  const activeIn = hData ? sumLines(activeLines) : sumGroup('active_income');
  const passiveIn = hData ? sumLines(passiveLines) : sumGroup('passive_income');
  const totalIn = hData ? Math.max(minorOf(hData.total_income), activeIn + passiveIn) : Math.max(minorOf(m.total_income), activeIn + passiveIn);

  const taxOut = hData ? minorOf(hData.total_tax) : (minorOf(m.total_tax) || sumGroup('tax_and_statutory'));
  const housingOut = hData ? minorOf(hData.total_housing) : minorOf(m.total_housing);
  let livingOut = hData ? minorOf(hData.total_living) : minorOf(m.total_living);
  if (housingOut === 0 && livingOut === 0) {
    const combined = hData ? sumLines(hData.housing_and_living) : sumGroup('housing_and_living');
    livingOut = combined;
  }
  const hasDebt = m.has_debt !== undefined ? Boolean(m.has_debt) : (sumGroup('debt_service') > 0);
  const debtOut = hasDebt ? (hData ? minorOf(hData.total_debt_service) : (minorOf(m.total_debt_service) || sumGroup('debt_service'))) : 0;
  const totalOut = taxOut + housingOut + livingOut + debtOut;
  const netSavings = Math.max(0, totalIn - totalOut);
  const deficit = Math.max(0, totalOut - totalIn);

  // QA-19: Distinguish actual liquid cash/savings drawdown from unpaid deficit / arrears / debt accrual.
  const ov = state.bundle && state.bundle.overview;
  const pf = state.bundle && state.bundle.portfolio;
  const hasExplicitCashField = m.liquid_cash !== undefined || m.savings_balance !== undefined;
  const liquidCashMinor = hasExplicitCashField
    ? Number((m.liquid_cash && ((m.liquid_cash.display && m.liquid_cash.display.minor_units) ?? m.liquid_cash.minor_units)) || 0)
      + Number((m.savings_balance && ((m.savings_balance.display && m.savings_balance.display.minor_units) ?? m.savings_balance.minor_units)) || 0)
    : Number((pf && pf.total_cash_reserve && pf.total_cash_reserve.minor_units) ?? (ov && ov.cash_local && ov.cash_local.minor_units) ?? 1);
  const hasBundleCashContext = hasExplicitCashField || Boolean(state.bundle && (state.bundle.portfolio || state.bundle.overview));
  const isUnfundedDeficit = Boolean(
    m.unfunded_deficit
    || m.deficit_unfunded
    || m.arrears_accrued
    || (m.runway_months !== undefined && Number(m.runway_months) <= 0)
    || (hasBundleCashContext && liquidCashMinor <= 0),
  );

  if (totalIn <= 0 && totalOut <= 0) {
    return `<div class="${twCx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет денежных потоков за выбранный период.' : 'No cashflow recorded for this horizon.')}</div>`;
  }

  // Left income sources (top up to 4 non-zero streams, or grouped Active + Passive)
  const leftRaw: SankeyRawNode[] = [];
  if (activeIn > 0) leftRaw.push({ label: ru ? 'Активный доход' : 'Active Income', value: activeIn, color: 'var(--chart-1)' });
  if (passiveIn > 0) leftRaw.push({ label: ru ? 'Пассивный доход' : 'Passive Income', value: passiveIn, color: 'var(--chart-5)' });
  if (deficit > 0) {
    leftRaw.push({
      label: isUnfundedDeficit
        ? (ru ? 'Дефицит / долг' : 'Unpaid Deficit / Arrears')
        : (ru ? 'Из сбережений' : 'Savings Draw'),
      value: deficit,
      color: isUnfundedDeficit ? 'var(--negative)' : 'var(--warning)',
    });
  }
  if (!leftRaw.length) leftRaw.push({ label: ru ? 'Доходы' : 'Income', value: Math.max(1, totalOut), color: 'var(--chart-1)' });

  const rightRaw: SankeyRawNode[] = [];
  if (taxOut > 0) rightRaw.push({ label: ru ? 'Налоги и сборы' : 'Taxes & Statutory', value: taxOut, color: 'var(--chart-2)' });
  if (housingOut > 0) rightRaw.push({ label: ru ? 'Аренда / Ипотека' : 'Rent & Mortgage', value: housingOut, color: 'var(--chart-7)' });
  if (livingOut > 0) rightRaw.push({ label: ru ? 'Питание и быт' : 'Food & Daily Living', value: livingOut, color: 'var(--chart-8)' });
  if (hasDebt && debtOut > 0) rightRaw.push({ label: ru ? 'Обслуживание долга' : 'Debt Service', value: debtOut, color: 'var(--warning)' });
  if (netSavings > 0) rightRaw.push({ label: ru ? 'Чистые сбережения' : 'Net Savings', value: netSavings, color: 'var(--positive)', isSavings: true });
  if (!rightRaw.length) rightRaw.push({ label: ru ? 'Баланс' : 'Balance', value: Math.max(1, totalIn), color: 'var(--positive)', isSavings: true });

  const W = 820;
  const minNodeH = 30;
  const gap = 10;
  const maxNodes = Math.max(leftRaw.length, rightRaw.length, 1);
  const topY = deficit > 0 ? 40 : 28;
  const usableH = Math.max(196, maxNodes * (minNodeH + gap) + 12);
  const H = topY + usableH + 18;
  const xL = 164;
  const nodeW = 12;
  const xC = 374;
  const hubW = 14;
  const xR = 576;

  const layoutColumn = (nodes: SankeyRawNode[], totalVal: number): SankeyLayoutNode[] => {
    const totalGaps = Math.max(0, nodes.length - 1) * gap;
    const minTotal = nodes.length * minNodeH + totalGaps;
    const colH = Math.max(usableH, minTotal);
    const extraAvail = Math.max(0, colH - minTotal);
    const denom = Math.max(1, totalVal);
    let y = topY;
    return nodes.map((n) => {
      const h = minNodeH + (n.value / denom) * extraAvail;
      const out: SankeyLayoutNode = { ...n, y, h };
      y += h + gap;
      return out;
    });
  };

  const flowPool = Math.max(totalIn + deficit, totalOut, 1);
  const leftNodes = layoutColumn(leftRaw, leftRaw.reduce((a, b) => a + b.value, 0));
  const rightNodes = layoutColumn(rightRaw, rightRaw.reduce((a, b) => a + b.value, 0));
  const colBottom = Math.max(
    leftNodes.length ? leftNodes[leftNodes.length - 1].y + leftNodes[leftNodes.length - 1].h : topY + 60,
    rightNodes.length ? rightNodes[rightNodes.length - 1].y + rightNodes[rightNodes.length - 1].h : topY + 60,
  );
  const finalH = Math.max(H, Math.ceil(colBottom + 18));
  const hubH = Math.max(64, Math.min(colBottom - topY, Math.max(
    leftNodes.reduce((a, b) => a + b.h, 0),
    rightNodes.reduce((a, b) => a + b.h, 0),
  )));
  const hubY = topY + Math.max(0, (colBottom - topY - hubH) / 2);

  const ribbon = (x1: number, y1a: number, y1b: number, x2: number, y2a: number, y2b: number, col: string, op = '0.20'): string => {
    const mx = ((x1 + x2) / 2).toFixed(1);
    return `<path d="M ${x1} ${y1a.toFixed(1)} C ${mx} ${y1a.toFixed(1)}, ${mx} ${y2a.toFixed(1)}, ${x2} ${y2a.toFixed(1)} L ${x2} ${y2b.toFixed(1)} C ${mx} ${y2b.toFixed(1)}, ${mx} ${y1b.toFixed(1)}, ${x1} ${y1b.toFixed(1)} Z" fill="${col}" fill-opacity="${op}" />`;
  };

  let curHubL = hubY;
  const leftSum = Math.max(1, leftNodes.reduce((a, b) => a + b.value, 0));
  const leftRibbons = leftNodes.map((n) => {
    const slice = (n.value / leftSum) * hubH;
    const path = ribbon(xL + nodeW, n.y, n.y + n.h, xC, curHubL, curHubL + slice, n.color, '0.18');
    curHubL += slice;
    return path;
  }).join('');

  let curHubR = hubY;
  const rightSum = Math.max(1, rightNodes.reduce((a, b) => a + b.value, 0));
  const rightRibbons = rightNodes.map((n) => {
    const slice = (n.value / rightSum) * hubH;
    const path = ribbon(xC + hubW, curHubR, curHubR + slice, xR, n.y, n.y + n.h, n.color, n.isSavings ? '0.24' : '0.18');
    curHubR += slice;
    return path;
  }).join('');

  const leftRects = leftNodes.map((n) => {
    const midY = n.y + n.h / 2;
    return `
      <rect x="${xL}" y="${n.y.toFixed(1)}" width="${nodeW}" height="${n.h.toFixed(1)}" rx="2" fill="${n.color}" />
      <text x="${xL - 10}" y="${(midY - 3).toFixed(1)}" text-anchor="end" fill="var(--text)" font-size="11.5" font-weight="600" class="${TW.sankeyNodeLbl}">${esc(n.label)}</text>
      <text x="${xL - 10}" y="${(midY + 11).toFixed(1)}" text-anchor="end" fill="var(--muted)" font-size="10.5" class="${TW.sankeyNodeVal}">${esc(fmtVal(n.value))}</text>`;
  }).join('');

  const rightRects = rightNodes.map((n) => {
    const midY = n.y + n.h / 2;
    const pct = flowPool > 0 ? Math.round((n.value / flowPool) * 100) : 0;
    const txtFill = n.isSavings ? 'var(--positive)' : 'var(--text)';
    return `
      <rect x="${xR}" y="${n.y.toFixed(1)}" width="${nodeW}" height="${n.h.toFixed(1)}" rx="2" fill="${n.color}" />
      <text x="${xR + nodeW + 10}" y="${(midY - 3).toFixed(1)}" text-anchor="start" fill="${txtFill}" font-size="11.5" font-weight="600" class="${TW.sankeyNodeLbl}">${esc(n.label)}</text>
      <text x="${xR + nodeW + 10}" y="${(midY + 11).toFixed(1)}" text-anchor="start" fill="${n.isSavings ? 'var(--positive)' : 'var(--muted)'}" font-size="10.5" class="${TW.sankeyNodeVal}">${esc(fmtVal(n.value))} (${pct}%)</text>`;
  }).join('');

  const hubTitle = deficit > 0
    ? `${ru ? 'Поток' : 'Total Flow'} ${fmtVal(flowPool)}`
    : `${ru ? 'Поток' : 'Earned'} ${fmtVal(totalIn)}`;
  const hubSub = deficit > 0
    ? (isUnfundedDeficit
      ? (ru ? `Доход ${fmtVal(totalIn)} · Дефицит ${fmtVal(deficit)}` : `Income ${fmtVal(totalIn)} · Deficit ${fmtVal(deficit)}`)
      : (ru ? `Доход ${fmtVal(totalIn)} · Из сбер. ${fmtVal(deficit)}` : `Income ${fmtVal(totalIn)} · Savings ${fmtVal(deficit)}`))
    : '';
  const hubTitleY = hubSub ? Math.max(13, hubY - 20) : Math.max(14, hubY - 8);

  return `
    <div class="${TW.sankeyWrap}">
      <svg viewBox="0 0 ${W} ${finalH}" class="${TW.sankeySvg}" role="img" aria-label="${esc(t('money.sankey_title'))}">
        ${leftRibbons}
        ${rightRibbons}
        ${leftRects}
        <rect x="${xC}" y="${hubY.toFixed(1)}" width="${hubW}" height="${hubH.toFixed(1)}" rx="3" fill="var(--text)" />
        <text x="${xC + hubW / 2}" y="${hubTitleY.toFixed(1)}" text-anchor="middle" fill="var(--text)" font-size="11" font-weight="600" class="${TW.sankeyNodeVal}">${esc(hubTitle)}</text>
        ${hubSub ? `<text x="${xC + hubW / 2}" y="${(hubTitleY + 13).toFixed(1)}" text-anchor="middle" fill="var(--muted)" font-size="9.5" class="${TW.sankeyNodeVal}">${esc(hubSub)}</text>` : ''}
        ${rightRects}
      </svg>
    </div>`;
}

// 4. Multi-Asset Allocation Donut SVG + Tabular 3-Col Legend (UP-24: explicit bucket-key color binding, collapsed 0% footnote, overflow-safe center total)
const DONUT_BUCKET_COLORS: Record<string, string> = {
  equities: 'var(--chart-1)',
  stocks: 'var(--chart-1)',
  real_estate: 'var(--chart-2)',
  property: 'var(--chart-2)',
  bonds: 'var(--chart-3)',
  fixed_income: 'var(--chart-3)',
  business: 'var(--chart-4)',
  businesses: 'var(--chart-4)',
  private: 'var(--chart-4)',
  cash: 'var(--chart-5)',
  liquid: 'var(--chart-5)',
  savings: 'var(--chart-5)',
  retirement: 'var(--chart-6)',
  pension: 'var(--chart-6)',
  crypto: 'var(--chart-7)',
  collectibles: 'var(--chart-8)',
  items: 'var(--chart-8)',
  other: 'var(--chart-7)',
};

function resolveDonutBucketColor(bucket: DonutBucket | null | undefined, fallbackIdx: number): string {
  const rawKey = String((bucket && (bucket.key || bucket.id || bucket.kind || bucket.label)) || '').toLowerCase();
  for (const [k, token] of Object.entries(DONUT_BUCKET_COLORS)) {
    if (rawKey.includes(k)) return token;
  }
  return CHART_COLORS[fallbackIdx % CHART_COLORS.length];
}

export function buildBalanceSheetDonutSVG(
  buckets: readonly DonutBucket[] | null | undefined,
  totalAssetsMoney: RendererMoneyLike | null | undefined,
): string {
  const ru = state.lang === 'ru';
  const indexed = (buckets || []).map((b, idx) => ({ b, idx, col: resolveDonutBucketColor(b, idx) }));
  const nonZero = indexed.filter(({ b }) => Number(b.pct || 0) > 0);
  const zeroBuckets = indexed.filter(({ b }) => Number(b.pct || 0) <= 0);
  const r = 56;
  const c = 2 * Math.PI * r;
  let offset = 0;

  const segs = nonZero.length
    ? nonZero.map(({ b, col }) => {
        const frac = Math.max(0, Math.min(1, Number(b.pct || 0) / 100));
        const dash = frac * c;
        const seg = `<circle cx="80" cy="80" r="${r}" fill="none" stroke="${col}" stroke-width="18" stroke-dasharray="${dash.toFixed(2)} ${(c - dash).toFixed(2)}" stroke-dashoffset="${(-offset).toFixed(2)}" transform="rotate(-90 80 80)" />`;
        offset += dash;
        return seg;
      }).join('')
    : `<circle cx="80" cy="80" r="${r}" fill="none" stroke="var(--surface-3)" stroke-width="18" />`;

  const bucketFallback = (b: DonutBucket | null | undefined): string => {
    if (b && b.label && String(b.label).trim()) return String(b.label).trim();
    const id = String((b && b.id) || '').toLowerCase();
    const map: Record<string, string> = ru
      ? { cash: 'Наличные', equities: 'Акции и ETF', bonds_cds: 'Облигации', real_estate: 'Недвижимость', businesses: 'Бизнес', retirement: 'Пенсия', alternatives: 'Инвестиции', collectibles: 'Активы' }
      : { cash: 'Cash', equities: 'Equities', bonds_cds: 'Bonds & CDs', real_estate: 'Real Estate', businesses: 'Businesses', retirement: 'Retirement', alternatives: 'Alternatives', collectibles: 'Collectibles' };
    return map[id] || (ru ? 'Активы' : 'Assets');
  };

  const legend = (nonZero.length ? nonZero : indexed).map(({ b, col }) => `
    <div class="${TW.donutLegRow}">
      <span class="${twCx(TW.legItem, 'min-w-0 overflow-hidden')}"><i class="${TW.legDot}" style="background:${col}"></i><span class="overflow-hidden text-ellipsis whitespace-nowrap min-w-0 donut-leg-lbl">${esc(bucketFallback(b))}</span></span>
      <span class="${twCx(TW.num, TW.muted)}">${Number(b.pct || 0).toFixed(1)}%</span>
      <span class="${twCx(TW.num, TW.bold)}">${esc(formatCompactMoney(b.amount))}</span>
    </div>`).join('');

  const centerText = formatCompactMoney(totalAssetsMoney);
  const centerSize = centerText.length > 9 ? '11.5' : centerText.length > 7 ? '13' : '14.5';
  const zeroFootnote = zeroBuckets.length && nonZero.length
    ? `<div class="${TW.donutZeroFootnote}">${esc(ru ? 'Нулевые классы (0%): ' : '0% buckets: ')}${esc(zeroBuckets.map(({ b }) => b.label).join(', '))}</div>`
    : '';

  return `
    <div class="${TW.donutLayout}">
      <div class="${TW.donutSvgBox}">
        <svg viewBox="0 0 160 160" class="${TW.donutSvg}" role="img" aria-label="${esc(t('money.balance_title'))}">
          <circle cx="80" cy="80" r="${r}" fill="none" stroke="var(--surface-2)" stroke-width="18" />
          ${segs}
          <text x="80" y="73" text-anchor="middle" fill="var(--muted)" font-size="9.5">${esc(t('money.total_assets'))}</text>
          <text x="80" y="92" text-anchor="middle" fill="var(--text)" font-size="${centerSize}" font-weight="700" class="sankey-num text-2xs font-mono tabular-nums fill-muted">${esc(centerText)}</text>
        </svg>
      </div>
      <div class="${TW.donutLegend}">${legend}</div>
    </div>
    ${zeroFootnote}`;
}

// 5. Offline 186-Country Natural Earth 110m Vector Choropleth World Map SVG
const MAP_REGION_VIEWS: Record<string, readonly [number, number, number, number]> = {
  world: [0, 0, WORLD_MAP_WIDTH, WORLD_MAP_HEIGHT],
  europe: [425, 48, 220, 145],
  asia: [565, 58, 360, 250],
  americas: [60, 42, 345, 420],
  africa: [410, 165, 250, 245],
  oceania: [715, 255, 255, 195],
};

function choroplethColorFor(c: WorldMapCountry | undefined, overlay: string): string {
  if (!c) return 'var(--surface-2)';
  // Token-driven choropleth ramp (automatically respects all 6 themes including okabe-ito & high_contrast)
  if (overlay === 'visa') {
    const vs = String(c.visa_status || '').toLowerCase();
    if (
      vs.includes('citizen') ||
      vs.includes('home') ||
      vs.includes('domestic') ||
      vs.includes('free move') ||
      vs.includes('free_move') ||
      vs.includes('free movement') ||
      vs.includes('граждан') ||
      vs.includes('дом') ||
      vs.includes('внутри') ||
      vs.includes('безвиз') ||
      vs.includes('без виз') ||
      vs.includes('союз') ||
      vs.includes('свобод') ||
      vs.includes('visa-free') ||
      vs.includes('visa_free') ||
      vs.includes('schengen') ||
      vs.includes('шенген') ||
      /\b(eu|ес)\b/.test(vs)
    ) {
      return 'var(--map-ramp-1)';
    }
    if (vs.includes('active') || vs.includes('активн') || vs.includes('held') || vs.includes('permit') || vs.includes('оформ') || vs.includes('внж') || vs.includes('пмж')) {
      return 'var(--map-ramp-2)';
    }
    if (vs.includes('e-visa') || vs.includes('eta') || vs.includes('arrival') || vs.includes('электр')) {
      return 'var(--map-ramp-3)';
    }
    if (vs.includes('closed') || vs.includes('restrict') || vs.includes('ban') || vs.includes('закр') || vs.includes('огран')) {
      return 'var(--negative)';
    }
    return 'var(--map-ramp-4)';
  }
  if (overlay === 'col') {
    const col = Number(c.col_index || 60);
    if (col < 45) return 'var(--map-ramp-1)';
    if (col < 68) return 'var(--map-ramp-2)';
    if (col < 92) return 'var(--map-ramp-3)';
    if (col < 115) return 'var(--map-ramp-4)';
    return 'var(--map-ramp-5)';
  }
  if (overlay === 'inflation') {
    const v = Number(c.inflation || 0) * 100;
    if (v <= 2.2) return 'var(--map-ramp-1)';
    if (v <= 4.0) return 'var(--map-ramp-2)';
    if (v <= 7.5) return 'var(--map-ramp-3)';
    if (v <= 14.0) return 'var(--warning)';
    return 'var(--negative)';
  }
  if (overlay === 'stability') {
    const v = Number(c.stability || 50);
    if (v >= 82) return 'var(--map-ramp-1)';
    if (v >= 68) return 'var(--map-ramp-2)';
    if (v >= 52) return 'var(--map-ramp-3)';
    if (v >= 36) return 'var(--map-ramp-4)';
    return 'var(--map-ramp-5)';
  }
  if (overlay === 'rate') {
    const v = Number(c.policy_rate || 0) * 100;
    if (v <= 2.0) return 'var(--map-ramp-4)';
    if (v <= 4.5) return 'var(--map-ramp-3)';
    if (v <= 8.0) return 'var(--map-ramp-2)';
    if (v <= 14.0) return 'var(--map-ramp-1)';
    return 'var(--secondary)';
  }
  const g = Number(c.gdp_growth || 0) * 100;
  if (g >= 4.5) return 'var(--map-ramp-1)';
  if (g >= 2.5) return 'var(--map-ramp-2)';
  if (g >= 1.0) return 'var(--map-ramp-3)';
  if (g >= 0.0) return 'var(--map-ramp-4)';
  return 'var(--map-ramp-5)';
}

/** @testExport */
export function formatMapMetricLabel(c: WorldMapCountry | null | undefined, overlay: string, ru: boolean): string {
  if (!c) return '';
  if (overlay === 'visa') {
    return c.visa_status || (ru ? 'Требуется виза' : 'Visa Required');
  }
  if (overlay === 'col') {
    return `${ru ? 'Стоимость жизни' : 'CoL Index'} ${Math.round(Number(c.col_index || 60))}`;
  }
  if (overlay === 'inflation') {
    return `${ru ? 'Инфляция' : 'Inflation'} ${(Number(c.inflation || 0) * 100).toFixed(1)}%`;
  }
  if (overlay === 'stability') {
    return `${ru ? 'Стабильность' : 'Stability'} ${Math.round(Number(c.stability || 0))}/100`;
  }
  if (overlay === 'rate') {
    return `${ru ? 'Ставка ЦБ' : 'Policy Rate'} ${(Number(c.policy_rate || 0) * 100).toFixed(1)}%`;
  }
  const g = Number(c.gdp_growth || 0) * 100;
  return `${ru ? 'Рост ВВП' : 'GDP Growth'} ${g >= 0 ? '+' : ''}${g.toFixed(1)}%`;
}

function legendStopsFor(overlay: string, ru: boolean): [string, string][] {
  if (overlay === 'visa') {
    return [
      ['var(--map-ramp-1)', ru ? 'Без виз / Дом' : 'Visa-Free / Home'],
      ['var(--map-ramp-2)', ru ? 'Есть виза / ВНЖ' : 'Visa / Permit Held'],
      ['var(--map-ramp-3)', ru ? 'e-Visa / По прилёте' : 'e-Visa / eTA'],
      ['var(--map-ramp-4)', ru ? 'Нужна виза' : 'Visa Required'],
      ['var(--negative)', ru ? 'Ограничено' : 'Restricted'],
    ];
  }
  if (overlay === 'col') {
    return [
      ['var(--map-ramp-1)', '< 45'],
      ['var(--map-ramp-2)', '45–67'],
      ['var(--map-ramp-3)', '68–91'],
      ['var(--map-ramp-4)', '92–114'],
      ['var(--map-ramp-5)', '115+'],
    ];
  }
  if (overlay === 'inflation') {
    return [
      ['var(--map-ramp-1)', '<= 2.2%'],
      ['var(--map-ramp-2)', '2.2–4%'],
      ['var(--map-ramp-3)', '4–7.5%'],
      ['var(--warning)', '7.5–14%'],
      ['var(--negative)', '> 14%'],
    ];
  }
  if (overlay === 'stability') {
    return [
      ['var(--map-ramp-1)', '>= 82'],
      ['var(--map-ramp-2)', '68–81'],
      ['var(--map-ramp-3)', '52–67'],
      ['var(--map-ramp-4)', '36–51'],
      ['var(--map-ramp-5)', '< 36'],
    ];
  }
  if (overlay === 'rate') {
    return [
      ['var(--map-ramp-4)', '<= 2%'],
      ['var(--map-ramp-3)', '2–4.5%'],
      ['var(--map-ramp-2)', '4.5–8%'],
      ['var(--map-ramp-1)', '8–14%'],
      ['var(--secondary)', '> 14%'],
    ];
  }
  return [
    ['var(--map-ramp-1)', '>= +4.5%'],
    ['var(--map-ramp-2)', '+2.5–4.5%'],
    ['var(--map-ramp-3)', '+1.0–2.5%'],
    ['var(--map-ramp-4)', '0–1.0%'],
    ['var(--map-ramp-5)', '< 0%'],
  ];
}

export function buildWorldMapSVG(
  countries: readonly WorldMapCountry[] | null | undefined,
  overlay = 'gdp',
  selectedISO3 = '',
  migrationOverlay: MigrationOverlay | null | undefined = null,
): string {
  const ru = state.lang === 'ru';
  const byISO = new Map<string, WorldMapCountry>();
  (countries || []).forEach((c) => {
    if (c && c.iso3) byISO.set(c.iso3, c);
  });
  const migMeta = (migrationOverlay && migrationOverlay.meta) || {};
  const migArcs = (migrationOverlay && migrationOverlay.items) || [];
  const livedSet = new Set(Array.isArray(migMeta.lived_isos) ? migMeta.lived_isos : []);
  const visitedSet = new Set(Array.isArray(migMeta.visited_isos) ? migMeta.visited_isos : []);
  const birthISO = migMeta.birth_iso3 || '';
  const currentISO = migMeta.current_iso3 || '';
  const activeRegion = state.mapRegion || 'world';
  const savedVB = Array.isArray(state.mapViewBox) && state.mapViewBox.length === 4 ? state.mapViewBox : null;
  const vb = savedVB ? savedVB.map((v) => Number(v.toFixed(1))) : (MAP_REGION_VIEWS[activeRegion] || MAP_REGION_VIEWS.world);

  const graticuleSVG = WORLD_GRATICULES.map((d, idx) => (
    `<path d="${d}" fill="none" stroke="var(--border)" stroke-width="${idx === 1 ? '0.8' : '0.45'}" stroke-dasharray="${idx === 1 ? '4,4' : '2,4'}" opacity="${idx === 1 ? '0.65' : '0.35'}" />`
  )).join('');

  const countryPolysSVG = Object.entries(WORLD_COUNTRY_PATHS).map(([iso, d]) => {
    const c = byISO.get(iso);
    const isSel = iso === selectedISO3;
    const isLived = livedSet.has(iso) || iso === birthISO || iso === currentISO;
    const isVisited = visitedSet.has(iso);
    const fill = choroplethColorFor(c, overlay);
    const fillOp = !c ? '0.28' : isSel ? '0.96' : c.active ? '0.88' : '0.72';
    const stroke = isSel ? 'var(--text)' : isLived ? 'var(--accent)' : 'var(--canvas)';
    const strokeW = isSel ? '1.8' : isLived ? '1.1' : '0.55';
    const title = c
      ? `${c.name} · ${formatMapMetricLabel(c, overlay, ru)} · ${ru ? 'Стаб.' : 'Stab.'} ${Math.round(c.stability || 0)}/100`
      : localizeCountryISO(iso, '', ru ? 'ru' : 'en');
    const interactiveAttrs = c
      ? `class="${twCx(TW.mapCountry, isSel && 'is-selected', isLived && 'is-lived', isVisited && 'is-visited')}" data-map-iso="${esc(iso)}" role="button" tabindex="0" aria-label="${esc(c.name)}"`
      : `class="map-country is-empty"`;
    return `<path ${interactiveAttrs} d="${d}" fill="${fill}" fill-opacity="${fillOp}" stroke="${stroke}" stroke-width="${strokeW}" vector-effect="non-scaling-stroke"><title>${esc(title)}</title></path>`;
  }).join('');

  const microMarkersSVG = Array.from(WORLD_SMALL_ISOS).map((iso) => {
    const c = byISO.get(iso);
    const pt = WORLD_COUNTRY_CENTROIDS[iso];
    if (!c || !pt) return '';
    const isSel = iso === selectedISO3;
    const isLived = livedSet.has(iso) || iso === birthISO || iso === currentISO;
    const fill = choroplethColorFor(c, overlay);
    const r = isSel ? 5.2 : isLived ? 4.2 : 3.1;
    const title = `${c.name} · ${formatMapMetricLabel(c, overlay, ru)}`;
    return `<circle class="${twCx(TW.mapMicro, isSel && 'is-selected')}" data-map-iso="${esc(iso)}" role="button" tabindex="0" aria-label="${esc(c.name)}" cx="${pt[0]}" cy="${pt[1]}" r="${r}" fill="${fill}" stroke="${isSel ? 'var(--text)' : 'var(--canvas)'}" stroke-width="${isSel ? '1.8' : '0.9'}" vector-effect="non-scaling-stroke"><title>${esc(title)}</title></circle>`;
  }).join('');

  // Geopolitical alert markers (Stitch world_atlas_planners_light.html · PT-64)
  const explicitAlerts = Array.isArray(migMeta.alert_isos) ? migMeta.alert_isos : [];
  const lowStabAlerts = (countries || [])
    .filter((c) => c && c.iso3 && Number(c.stability || 100) > 0 && Number(c.stability || 100) < 38)
    .slice(0, 10)
    .map((c) => c.iso3);
  const alertISOs = Array.from(new Set([...explicitAlerts, ...lowStabAlerts])).slice(0, 12);
  const alertMarkersSVG = alertISOs.map((iso) => {
    const pt = WORLD_COUNTRY_CENTROIDS[iso];
    if (!pt) return '';
    const c = byISO.get(iso);
    const lbl = c ? `${c.name} · ${ru ? 'Геополитический риск' : 'Geopolitical Alert'}` : (ru ? 'Геополитический риск' : 'Geopolitical Alert');
    return `<circle class="${TW.mapAlertMarker}" data-map-iso="${esc(iso)}" cx="${pt[0]}" cy="${pt[1]}" r="4.2" fill="var(--secondary)" stroke="var(--surface)" stroke-width="1.2" vector-effect="non-scaling-stroke"><title>${esc(lbl)}</title></circle>`;
  }).join('');

  const arcsSVG = migArcs.map((arc) => {
    const [x1, y1] = projectNaturalEarth(Number(arc.from_lon || 0), Number(arc.from_lat || 0));
    const [x2, y2] = projectNaturalEarth(Number(arc.to_lon || 0), Number(arc.to_lat || 0));
    const mx = (x1 + x2) / 2;
    const dist = Math.hypot(x2 - x1, y2 - y1);
    const my = Math.min(y1, y2) - Math.min(64, Math.max(12, dist * 0.24));
    return `<path d="M${x1.toFixed(1)},${y1.toFixed(1)} Q${mx.toFixed(1)},${my.toFixed(1)} ${x2.toFixed(1)},${y2.toFixed(1)}" fill="none" stroke="var(--accent)" stroke-width="2" stroke-dasharray="5,3" opacity="0.92" vector-effect="non-scaling-stroke"><title>${esc(arc.from_city)} → ${esc(arc.to_city)}</title></path>`;
  }).join('');

  const pinMarkers: string[] = [];
  if (birthISO && WORLD_COUNTRY_CENTROIDS[birthISO]) {
    const [bx, by] = WORLD_COUNTRY_CENTROIDS[birthISO];
    pinMarkers.push(`
      <g class="map-origin-pin" pointer-events="none">
        <circle cx="${bx}" cy="${by}" r="7.5" fill="none" stroke="var(--warning)" stroke-width="2" vector-effect="non-scaling-stroke" />
        <circle cx="${bx}" cy="${by}" r="3.2" fill="var(--warning)" stroke="var(--canvas)" stroke-width="1" vector-effect="non-scaling-stroke" />
      </g>`);
  }
  if (currentISO && currentISO !== birthISO && WORLD_COUNTRY_CENTROIDS[currentISO]) {
    const [cx, cy] = WORLD_COUNTRY_CENTROIDS[currentISO];
    pinMarkers.push(`
      <g class="map-current-pin" pointer-events="none">
        <circle cx="${cx}" cy="${cy}" r="7" fill="none" stroke="var(--accent)" stroke-width="2" vector-effect="non-scaling-stroke" />
        <circle cx="${cx}" cy="${cy}" r="3" fill="var(--accent)" stroke="var(--canvas)" stroke-width="1" vector-effect="non-scaling-stroke" />
      </g>`);
  }

  const regions: [string, string][] = [
    ['world', ru ? 'Весь мир' : 'World'],
    ['europe', ru ? 'Европа' : 'Europe'],
    ['asia', ru ? 'Азия' : 'Asia'],
    ['americas', ru ? 'Америка' : 'Americas'],
    ['africa', ru ? 'Африка' : 'Africa'],
    ['oceania', ru ? 'Океания' : 'Oceania'],
  ];
  const stops = legendStopsFor(overlay, ru);
  const selObj = byISO.get(selectedISO3);
  const initialHint = selObj
    ? `${selObj.name} · ${formatMapMetricLabel(selObj, overlay, ru)}`
    : (ru ? 'Наведите на любую из 186 стран или нажмите для выбора' : 'Hover or click any of 186 countries to inspect');

  return `
    <div class="${twCx('viz-box flex flex-col w-full min-w-0', TW.mapAtlasBox)}">
      <div class="${TW.mapToolbar}">
        <div class="${TW.mapRegionPills}">
          ${regions.map(([id, lbl]) => {
            const regCls = btnClass({ variant: activeRegion === id ? 'primary' : 'secondary', extra: TW.mapRegBtn });
            return `<button class="${regCls}" data-map-region="${id}" type="button">${esc(lbl)}</button>`;
          }).join('')}
        </div>
        <div class="${TW.mapZoomControls}">
          <button class="${btnClass({ extra: TW.mapZoomBtn })}" data-map-zoom="out" type="button" aria-label="${esc(ru ? 'Отдалить карту' : 'Zoom out')}">−</button>
          <button class="${btnClass({ extra: TW.mapZoomBtn })}" data-map-zoom="in" type="button" aria-label="${esc(ru ? 'Приблизить карту' : 'Zoom in')}">+</button>
          <button class="${btnClass({ extra: TW.mapZoomBtn })}" data-map-zoom="reset" type="button">${esc(ru ? 'Сброс' : 'Reset')}</button>
        </div>
      </div>
      <div class="${TW.mapStage}">
        <div class="${TW.mapHoverPill}" id="world-map-hover-pill">${esc(initialHint)}</div>
        <svg viewBox="${vb.join(' ')}" class="viz-svg-map" id="world-map-svg" role="group" aria-label="${esc(t('sub.map'))}">
          <path d="${WORLD_GLOBE_OUTLINE}" class="map-ocean" />
          ${graticuleSVG}
          <g class="map-countries-layer">${countryPolysSVG}</g>
          <g class="map-micros-layer">${microMarkersSVG}</g>
          <g class="map-alerts-layer">${alertMarkersSVG}</g>
          <g class="map-arcs-layer">${arcsSVG}</g>
          ${pinMarkers.join('')}
        </svg>
        <div class="${TW.mapDockedLegend}">
          ${stops.map(([col, lbl]) => `<span class="${TW.legItem}"><i class="${TW.legDot}" style="background:${col}"></i>${esc(lbl)}</span>`).join('')}
          ${alertISOs.length ? `<span class="${TW.legItem}"><i class="${twCx(TW.legDot, 'leg-dot-alert bg-secondary')}"></i>${esc(ru ? 'Риск' : 'Alert')}</span>` : ''}
        </div>
      </div>
    </div>`;
}

export function bindWorldMapInteractions(
  container: HTMLElement | null | undefined,
  countries: readonly WorldMapCountry[] | null | undefined,
  overlay: string,
  onSelectISO?: ((iso: string) => void) | null,
): void {
  if (!container) return;
  const svg = container.querySelector<SVGSVGElement>('#world-map-svg');
  const pill = container.querySelector<HTMLElement>('#world-map-hover-pill');
  if (!svg) return;
  const ru = state.lang === 'ru';
  const byISO = new Map<string, WorldMapCountry>();
  (countries || []).forEach((c) => {
    if (c && c.iso3) byISO.set(c.iso3, c);
  });

  let vb: number[] = (svg.getAttribute('viewBox') || `0 0 ${WORLD_MAP_WIDTH} ${WORLD_MAP_HEIGHT}`).split(' ').map(Number);
  const applyVB = (persist = true): void => {
    vb[2] = Math.max(WORLD_MAP_WIDTH / 6, Math.min(WORLD_MAP_WIDTH, vb[2]));
    vb[3] = vb[2] * (WORLD_MAP_HEIGHT / WORLD_MAP_WIDTH);
    vb[0] = Math.max(-40, Math.min(WORLD_MAP_WIDTH - vb[2] + 40, vb[0]));
    vb[1] = Math.max(-25, Math.min(WORLD_MAP_HEIGHT - vb[3] + 25, vb[1]));
    svg.setAttribute('viewBox', vb.map((v) => v.toFixed(1)).join(' '));
    state.mapViewBox = persist ? [vb[0], vb[1], vb[2], vb[3]] : null;
  };

  const zoomBy = (factor: number, anchorX: number = vb[0] + vb[2] / 2, anchorY: number = vb[1] + vb[3] / 2): void => {
    const newW = Math.max(WORLD_MAP_WIDTH / 6, Math.min(WORLD_MAP_WIDTH, vb[2] * factor));
    const ratio = newW / vb[2];
    const newH = newW * (WORLD_MAP_HEIGHT / WORLD_MAP_WIDTH);
    vb = [anchorX - (anchorX - vb[0]) * ratio, anchorY - (anchorY - vb[1]) * ratio, newW, newH];
    applyVB();
  };

  container.querySelectorAll<HTMLElement>('[data-map-region]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const reg = btn.dataset.mapRegion || 'world';
      state.mapRegion = reg;
      vb = [...(MAP_REGION_VIEWS[reg] || MAP_REGION_VIEWS.world)];
      applyVB();
      container.querySelectorAll<HTMLElement>('[data-map-region]').forEach((b) => {
        b.className = btnClass({ variant: b.dataset.mapRegion === reg ? 'primary' : 'secondary', extra: TW.mapRegBtn });
      });
    });
  });

  container.querySelectorAll<HTMLElement>('[data-map-zoom]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const act = btn.dataset.mapZoom;
      if (act === 'in') zoomBy(0.72);
      else if (act === 'out') zoomBy(1.38);
      else {
        state.mapRegion = 'world';
        vb = [...MAP_REGION_VIEWS.world];
        applyVB(false);
        container.querySelectorAll<HTMLElement>('[data-map-region]').forEach((b) => {
          b.className = btnClass({ variant: b.dataset.mapRegion === 'world' ? 'primary' : 'secondary', extra: TW.mapRegBtn });
        });
      }
    });
  });

  svg.addEventListener('wheel', (e: WheelEvent) => {
    e.preventDefault();
    const rect = svg.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    const fx = (e.clientX - rect.left) / rect.width;
    const fy = (e.clientY - rect.top) / rect.height;
    zoomBy(e.deltaY > 0 ? 1.18 : 0.84, vb[0] + fx * vb[2], vb[1] + fy * vb[3]);
  }, { passive: false });

  let drag: { x: number; y: number; vb0: number; vb1: number } | null = null;
  let moved = false;
  svg.addEventListener('pointerdown', (e: PointerEvent) => {
    if (e.button !== 0) return;
    drag = { x: e.clientX, y: e.clientY, vb0: vb[0], vb1: vb[1] };
    moved = false;
    svg.classList.add('is-panning');
  });
  svg.addEventListener('pointermove', (e: PointerEvent) => {
    const rawTarget = e.target as { closest?: (sel: string) => (HTMLElement | SVGElement) | null } | null;
    const target = rawTarget && typeof rawTarget.closest === 'function' ? rawTarget.closest('[data-map-iso]') : null;
    if (pill && target) {
      const iso = target.dataset.mapIso;
      const c = iso ? byISO.get(iso) : undefined;
      if (c) {
        pill.textContent = `${c.name} · ${formatMapMetricLabel(c, overlay, ru)}`;
      }
    }
    if (!drag) return;
    const dx = e.clientX - drag.x;
    const dy = e.clientY - drag.y;
    if (Math.hypot(dx, dy) > 4) moved = true;
    const rect = svg.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    vb[0] = drag.vb0 - (dx / rect.width) * vb[2];
    vb[1] = drag.vb1 - (dy / rect.height) * vb[3];
    applyVB();
  });
  const endDrag = (): void => {
    drag = null;
    svg.classList.remove('is-panning');
  };
  svg.addEventListener('pointerup', endDrag);
  svg.addEventListener('pointerleave', endDrag);

  svg.querySelectorAll<HTMLElement | SVGElement>('[data-map-iso]').forEach((el) => {
    const pick = (): void => {
      if (moved) return;
      if (onSelectISO) onSelectISO(el.dataset.mapIso || '');
    };
    el.addEventListener('click', pick);
    el.addEventListener('keydown', (e: Event) => {
      const ke = e as KeyboardEvent;
      if (ke.key === 'Enter' || ke.key === ' ') {
        ke.preventDefault();
        if (onSelectISO) onSelectISO(el.dataset.mapIso || '');
      }
    });
  });
}

interface InternalFamilyNode extends FamilyTreeNode {
  _id: string;
}

interface FamilyUnit {
  unitId: string;
  tierKey: number;
  members: InternalFamilyNode[];
  parentUnitId: string;
}

interface FamilyNodePos {
  x: number;
  y: number;
  cx: number;
  cy: number;
  node: InternalFamilyNode;
  unitId: string;
}

interface FamilyUnitBounds {
  x1: number;
  x2: number;
  y: number;
  cy: number;
  isCouple: boolean;
  originX: number;
  originY: number;
}

// 6. True Genealogical Nuclear-Couple SVG Family Tree (PT-45 / UP-40)
// - Nuclear couples [P1]==[P2] strictly adjacent with horizontal marriage bar (never split by age sorting)
// - Children & cousins positioned beneath their actual parent couple/parent unit (paternal left, maternal right)
// - Distinct vertical lane midY per nuclear family unit (ZERO shared horizontal "Alabama" bus!)
// - Full-width subtle top generation band headers above each tier (ZERO text-vs-node overlap!)
export function buildFamilyTreeHTML(treeData: FamilyTreeData | null | undefined): string {
  const ru = state.lang === 'ru';
  const rawNodes = (treeData && treeData.items) || [];
  const meta = (treeData && treeData.meta) || {};
  const edges = Array.isArray(meta.edges) ? meta.edges : [];
  if (!rawNodes.length) {
    return `<p class="${twCx(TW.muted, TW.smallNote)}">${esc(ru ? 'Узлы семейного древа пока не записаны.' : 'No family lineage nodes recorded yet.')}</p>`;
  }

  const nodeIdOf = (n: FamilyTreeNode, fallback = ''): string => String(n.entity_id || n.person_id || fallback);
  const nodeById = new Map<string, InternalFamilyNode>();
  const tierById = new Map<string, number>();
  const byTier = new Map<number, { label: string; list: InternalFamilyNode[] }>();

  rawNodes.forEach((n, idx) => {
    const id = nodeIdOf(n, `n-${idx}`);
    const tKey = Number(n.tier || 0);
    const wrapped: InternalFamilyNode = { ...n, _id: id };
    nodeById.set(id, wrapped);
    tierById.set(id, tKey);
    if (!byTier.has(tKey)) {
      byTier.set(tKey, { label: n.tier_label || (ru ? `Поколение ${tKey}` : `Generation ${tKey}`), list: [] });
    }
    byTier.get(tKey)!.list.push(wrapped);
  });

  // Sort tiers top-down: grandparents -> parents -> self -> children
  // Note: Engine emits grandparents as lowest/highest tier depending on convention;
  // verify direction using parent_ids / parent_child edges so parents ALWAYS render above children!
  let sortedTiers = Array.from(byTier.keys()).sort((a, b) => a - b);
  let parentAboveScore = 0;
  nodeById.forEach((n) => {
    const cTier = tierById.get(n._id);
    (Array.isArray(n.parent_ids) ? n.parent_ids : []).forEach((pid) => {
      const pTier = tierById.get(String(pid));
      if (pTier !== undefined && cTier !== undefined && pTier !== cTier) {
        parentAboveScore += pTier < cTier ? 1 : -1;
      }
    });
  });
  edges.forEach((ed) => {
    const k = String(ed.kind || '');
    if (k === 'parent_child' || k === 'parent') {
      const aT = tierById.get(String(ed.from_id || ''));
      const bT = tierById.get(String(ed.to_id || ''));
      if (aT !== undefined && bT !== undefined && aT !== bT) {
        parentAboveScore += aT < bT ? 1 : -1;
      }
    }
  });
  if (parentAboveScore < 0) {
    sortedTiers = sortedTiers.reverse();
  }
  const tierOrderIdx = new Map<number, number>(sortedTiers.map((tKey, i) => [tKey, i]));

  // Build parent->child map & spouse/partner pairs strictly within same tier
  const parentsOf = new Map<string, Set<string>>();
  const addParentLink = (parentId: string | number, childId: string | number): void => {
    const pid = String(parentId || '');
    const cid = String(childId || '');
    if (!nodeById.has(pid) || !nodeById.has(cid) || pid === cid) return;
    const pTier = tierById.get(pid);
    const cTier = tierById.get(cid);
    if ((pTier !== undefined ? (tierOrderIdx.get(pTier) ?? 0) : 0) >= (cTier !== undefined ? (tierOrderIdx.get(cTier) ?? 0) : 0)) return;
    if (!parentsOf.has(cid)) parentsOf.set(cid, new Set());
    parentsOf.get(cid)!.add(pid);
  };

  const spousePartnerOf = new Map<string, string>();
  const explicitSpousePairs = new Set<string>();
  const exPartners: [string, string, string][] = [];
  const pairKeyOf = (a: string, b: string): string => (a < b ? `${a}:${b}` : `${b}:${a}`);
  const registerCouple = (aId: string | number, bId: string | number): void => {
    const a = String(aId || '');
    const b = String(bId || '');
    if (!nodeById.has(a) || !nodeById.has(b) || a === b) return;
    if (tierById.get(a) !== tierById.get(b)) return;
    if (!spousePartnerOf.has(a) && !spousePartnerOf.has(b)) {
      spousePartnerOf.set(a, b);
      spousePartnerOf.set(b, a);
    }
  };

  edges.forEach((ed) => {
    const a = String(ed.from_id || '');
    const b = String(ed.to_id || '');
    const k = String(ed.kind || '');
    if (k === 'spouse' || k === 'partner') {
      explicitSpousePairs.add(pairKeyOf(a, b));
      registerCouple(a, b);
    } else if (k === 'ex_partner' || k === 'ex_spouse') {
      if (nodeById.has(a) && nodeById.has(b)) exPartners.push([a, b, k]);
    } else if (k === 'parent_child' || k === 'parent') {
      const aT = tierById.get(a);
      const bT = tierById.get(b);
      const aIdx = aT !== undefined ? tierOrderIdx.get(aT) : undefined;
      const bIdx = bT !== undefined ? tierOrderIdx.get(bT) : undefined;
      if (aIdx !== undefined && bIdx !== undefined) {
        if (aIdx < bIdx) addParentLink(a, b);
        else if (bIdx < aIdx) addParentLink(b, a);
      }
    }
  });

  const relCombinedOf = (n: InternalFamilyNode | undefined): string => `${(n && n.relation) || ''} ${(n && n.relation_text) || ''}`.toLowerCase();
  const lineageSideOf = (n: InternalFamilyNode | undefined): string => {
    const rel = relCombinedOf(n);
    if (rel.includes('paternal') || rel.includes('по отцу') || rel.includes('отцовск')) return 'paternal';
    if (rel.includes('maternal') || rel.includes('по матери') || rel.includes('материнск')) return 'maternal';
    return '';
  };
  const grandparentRoleOf = (n: InternalFamilyNode | undefined): string => {
    const rel = relCombinedOf(n);
    if (rel.includes('grandmother') || rel.includes('бабушк')) return 'grandmother';
    if (rel.includes('grandfather') || rel.includes('дедушк')) return 'grandfather';
    return '';
  };

  nodeById.forEach((n) => {
    const pids = Array.isArray(n.parent_ids) ? n.parent_ids.map(String).filter((id) => nodeById.has(id)) : [];
    pids.forEach((pid) => addParentLink(pid, n._id));
    if (pids.length === 2) {
      const pA = nodeById.get(pids[0]);
      const pB = nodeById.get(pids[1]);
      const sideA = lineageSideOf(pA);
      const sideB = lineageSideOf(pB);
      const gpA = grandparentRoleOf(pA);
      const gpB = grandparentRoleOf(pB);
      const hasExplicitEdge = explicitSpousePairs.has(pairKeyOf(pids[0], pids[1]));
      const conflictingLineage = Boolean(sideA && sideB && sideA !== sideB);
      const sameSexGrandparentsWithoutEdge = Boolean(gpA && gpB && gpA === gpB && !hasExplicitEdge);
      if (!conflictingLineage && !sameSexGrandparentsWithoutEdge) {
        registerCouple(pids[0], pids[1]);
      }
    }
  });

  // Determine paternal (left) vs maternal (right) branch hints from BOTH relation AND relation_text
  const branchWeightOf = (n: InternalFamilyNode): number => {
    const rel = relCombinedOf(n);
    if (rel.includes('paternal') || rel.includes('по отцу') || rel.includes('отцовск')) return 0;
    if (rel.includes('maternal') || rel.includes('по матери') || rel.includes('материнск')) return 3;
    if (/\bfather\b/.test(rel) || /(?:^|[^а-яё])(?:отец|отца|папа)(?:$|[^а-яё])/.test(rel)) return 0;
    if (/\bmother\b/.test(rel) || /(?:^|[^а-яё])(?:мать|матери|мама)(?:$|[^а-яё])/.test(rel)) return 3;
    if (rel.includes('self') || n.is_active) return 1;
    if (rel.includes('spouse') || rel.includes('partner') || rel.includes('супруг') || rel.includes('партн')) return 1.1;
    if (rel.includes('sibling') || rel.includes('brother') || rel.includes('sister') || rel.includes('брат') || rel.includes('сестр')) return 1.3;
    if (rel.includes('uncle') || rel.includes('aunt') || rel.includes('дяд') || rel.includes('тёт') || rel.includes('тет')) return 2;
    if (rel.includes('cousin') || rel.includes('кузен') || rel.includes('двоюрод')) return 2.5;
    return 1.8;
  };

  // Build nuclear family units per tier: each unit is { unitId, members: [n] or [n1, n2], parentUnitKey, tierKey }
  const unitsByTier = new Map<number, FamilyUnit[]>();
  const unitOfNode = new Map<string, FamilyUnit>();

  sortedTiers.forEach((tKey) => {
    const list = byTier.get(tKey)!.list.slice();
    const visited = new Set<string>();
    const units: FamilyUnit[] = [];

    // Prefer deterministic order by branch weight then active/age, while ALWAYS pairing spouses strictly adjacent!
    list.sort((a, b) => {
      const bw = branchWeightOf(a) - branchWeightOf(b);
      if (Math.abs(bw) > 0.01) return bw;
      if (a.is_active !== b.is_active) return a.is_active ? -1 : 1;
      return Number(b.age_years || 0) - Number(a.age_years || 0);
    });

    list.forEach((n) => {
      if (visited.has(n._id)) return;
      visited.add(n._id);
      const partnerId = spousePartnerOf.get(n._id);
      const members: InternalFamilyNode[] = [n];
      if (partnerId && !visited.has(partnerId) && tierById.get(partnerId) === tKey) {
        visited.add(partnerId);
        const partner = nodeById.get(partnerId);
        if (partner) {
          // Keep active actor or blood member on the left of their married-in spouse
          if (partner.is_active && !n.is_active) {
            members.unshift(partner);
          } else {
            members.push(partner);
          }
        }
      }
      const unitId = `u-${tKey}-${members.map((m) => m._id).join('_')}`;
      const unit: FamilyUnit = { unitId, tierKey: tKey, members, parentUnitId: '' };
      units.push(unit);
      members.forEach((m) => unitOfNode.set(m._id, unit));
    });
    unitsByTier.set(tKey, units);
  });

  // Resolve each unit's primary layout parentUnitId AND all genealogical parent->child edges (so BOTH spouses in a couple connect to their respective parents!)
  const childrenOfUnit = new Map<string, FamilyUnit[]>();
  const edgeChildrenOfUnit = new Map<string, FamilyUnit[]>();
  sortedTiers.forEach((tKey, tIdx) => {
    if (tIdx === 0) return;
    const units = unitsByTier.get(tKey) || [];
    units.forEach((u) => {
      let foundParentUnit: FamilyUnit | null = null;
      const seenParentUnits = new Set<string>();
      for (const m of u.members) {
        const pset = parentsOf.get(m._id);
        if (pset && pset.size > 0) {
          for (const pid of pset) {
            const pu = unitOfNode.get(pid);
            if (!pu || (tierOrderIdx.get(pu.tierKey) ?? pu.tierKey) >= (tierOrderIdx.get(u.tierKey) ?? u.tierKey)) continue;
            if (!foundParentUnit) {
              foundParentUnit = pu;
            }
            if (!seenParentUnits.has(pu.unitId)) {
              seenParentUnits.add(pu.unitId);
              if (!edgeChildrenOfUnit.has(pu.unitId)) edgeChildrenOfUnit.set(pu.unitId, []);
              edgeChildrenOfUnit.get(pu.unitId)!.push(u);
            }
          }
        }
      }
      if (foundParentUnit) {
        u.parentUnitId = foundParentUnit.unitId;
        if (!childrenOfUnit.has(foundParentUnit.unitId)) childrenOfUnit.set(foundParentUnit.unitId, []);
        childrenOfUnit.get(foundParentUnit.unitId)!.push(u);
      }
    });
  });

  // Collect explicit same-tier sibling pairs so aunts/uncles without a visible shared grandparent still connect cleanly (SA-55)
  const siblingPairs: [string, string][] = [];
  edges.forEach((ed) => {
    if (String(ed.kind || '') === 'sibling') {
      const a = String(ed.from_id || '');
      const b = String(ed.to_id || '');
      if (nodeById.has(a) && nodeById.has(b) && a !== b && tierById.get(a) === tierById.get(b)) {
        siblingPairs.push([a, b]);
      }
    }
  });

  // Order units in each tier so children are grouped strictly under their parent unit's left-to-right order,
  // and blood siblings without a visible parent sit adjacent for clean bracket bridges!
  const unitXHint = new Map<string, number>();
  sortedTiers.forEach((tKey, tIdx) => {
    const units = unitsByTier.get(tKey) || [];
    if (tIdx === 0) {
      units.sort((a, b) => {
        const wa = Math.min(...a.members.map(branchWeightOf));
        const wb = Math.min(...b.members.map(branchWeightOf));
        return wa - wb;
      });
    } else {
      const prevUnits = unitsByTier.get(sortedTiers[tIdx - 1]) || [];
      const prevOrder = new Map<string, number>(prevUnits.map((pu, idx) => [pu.unitId, idx]));
      units.sort((a, b) => {
        const pa = a.parentUnitId && prevOrder.has(a.parentUnitId) ? prevOrder.get(a.parentUnitId)! : 999;
        const pb = b.parentUnitId && prevOrder.has(b.parentUnitId) ? prevOrder.get(b.parentUnitId)! : 999;
        if (pa !== pb) return pa - pb;
        const wa = Math.min(...a.members.map(branchWeightOf));
        const wb = Math.min(...b.members.map(branchWeightOf));
        return wa - wb;
      });
    }
    units.forEach((u, idx) => unitXHint.set(u.unitId, idx));
  });

  // SA-55 / v3.2.1: True Reingold-Tilford / D3-hierarchy bottom-up pedigree layout + non-occluding left generation rail!
  const nodeW = 196;
  const nodeH = 64;
  const coupleGap = 24;
  const siblingGap = 24;
  const familyGap = 42;
  const railW = 152;
  const padL = railW + 18;
  const padR = 28;
  const padT = 24;
  const laneStep = 10;

  const unitWidth = (u: FamilyUnit): number => (u.members.length === 2 ? nodeW * 2 + coupleGap : nodeW);

  // Bottom-up subtree width computation (D3/Reingold-Tilford invariant: every parent sits centered over its children!)
  const subtreeWidth = new Map<string, number>();
  for (let tIdx = sortedTiers.length - 1; tIdx >= 0; tIdx -= 1) {
    const units = unitsByTier.get(sortedTiers[tIdx]) || [];
    units.forEach((u) => {
      const ownW = unitWidth(u);
      const kids = childrenOfUnit.get(u.unitId) || [];
      if (!kids.length) {
        subtreeWidth.set(u.unitId, ownW);
      } else {
        let kidsW = 0;
        kids.forEach((cu, idx) => {
          if (idx > 0) kidsW += siblingGap;
          kidsW += subtreeWidth.get(cu.unitId) || unitWidth(cu);
        });
        subtreeWidth.set(u.unitId, Math.max(ownW, kidsW));
      }
    });
  }

  // Assign X coordinates top-down: root units occupy their subtree span; child units center strictly beneath their parent!
  const unitCenterX = new Map<string, number>();
  const tierConnectorH = new Map<number, number>();
  const tierNodeY = new Map<number, number>();
  let curY = padT;
  sortedTiers.forEach((tKey, tIdx) => {
    const units = unitsByTier.get(tKey) || [];
    tierNodeY.set(tKey, curY);
    const parentFamilyCount = units.filter((u) => (edgeChildrenOfUnit.get(u.unitId) || []).length > 0).length;
    const connH = Math.max(46, 26 + Math.max(1, parentFamilyCount) * laneStep);
    tierConnectorH.set(tIdx, connH);
    curY += nodeH + (tIdx < sortedTiers.length - 1 ? connH : 26);
  });

  // Compute root-level span per tier (units with no parentUnitId) & place children directly under parents
  let maxTreeRight = padL + 540;
  const placeSubtree = (u: FamilyUnit, leftX: number): void => {
    const span = subtreeWidth.get(u.unitId) || unitWidth(u);
    const cx = leftX + span / 2;
    unitCenterX.set(u.unitId, cx);
    maxTreeRight = Math.max(maxTreeRight, cx + unitWidth(u) / 2);
    const kids = childrenOfUnit.get(u.unitId) || [];
    if (!kids.length) return;
    let kidsTotal = 0;
    kids.forEach((cu, idx) => {
      if (idx > 0) kidsTotal += siblingGap;
      kidsTotal += subtreeWidth.get(cu.unitId) || unitWidth(cu);
    });
    let cursor = cx - kidsTotal / 2;
    kids.forEach((cu) => {
      const kSpan = subtreeWidth.get(cu.unitId) || unitWidth(cu);
      placeSubtree(cu, cursor);
      cursor += kSpan + siblingGap;
    });
  };

  sortedTiers.forEach((tKey) => {
    const units = unitsByTier.get(tKey) || [];
    // Compute already-placed right edge on this tier so orphan/root units never collide with child subtrees!
    let cursor = padL;
    units.forEach((u) => {
      if (unitCenterX.has(u.unitId)) {
        const rightEdge = unitCenterX.get(u.unitId)! + unitWidth(u) / 2;
        if (rightEdge + familyGap > cursor) cursor = rightEdge + familyGap;
      }
    });
    // Place root units (units without a parent in an upper tier) in clean left-to-right order
    const roots = units.filter((u) => !unitCenterX.has(u.unitId));
    if (roots.length) {
      // If tier 0, start at padL; otherwise pack cleanly after placed subtrees with familyGap
      let rx = cursor;
      roots.forEach((u) => {
        const span = subtreeWidth.get(u.unitId) || unitWidth(u);
        placeSubtree(u, rx);
        rx += span + familyGap;
      });
    }
    // Enforce zero horizontal overlap on every tier after subtree placement (sweep left-to-right)
    const placed = units.slice().sort((a, b) => (unitCenterX.get(a.unitId) || 0) - (unitCenterX.get(b.unitId) || 0));
    let minLeft = padL;
    placed.forEach((u) => {
      const w = unitWidth(u);
      const curCx = unitCenterX.get(u.unitId) || (minLeft + w / 2);
      const left = curCx - w / 2;
      if (left < minLeft) {
        unitCenterX.set(u.unitId, minLeft + w / 2);
      }
      const finalRight = (unitCenterX.get(u.unitId) || 0) + w / 2;
      maxTreeRight = Math.max(maxTreeRight, finalRight);
      minLeft = finalRight + siblingGap;
    });
  });

  const svgW = Math.max(760, Math.ceil(maxTreeRight + padR));
  const svgH = Math.max(200, curY);

  // Place nodes & non-occluding left generation rail labels (ZERO connectors ever cross generation labels!)
  const posById = new Map<string, FamilyNodePos>();
  const unitBounds = new Map<string, FamilyUnitBounds>();
  const tierLabelsSVG: string[] = [];
  const nodesSVG: string[] = [];

  const splitRailLabel = (rawLbl: string): string[] => {
    const clean = String(rawLbl || '').trim();
    if (clean.length <= 18) return [clean];
    const colon = clean.indexOf(':');
    if (colon > 0 && colon < clean.length - 1) {
      return [clean.slice(0, colon).trim(), clean.slice(colon + 1).trim()];
    }
    const mid = Math.floor(clean.length / 2);
    const sp = clean.indexOf(' ', mid - 4);
    if (sp > 0) return [clean.slice(0, sp), clean.slice(sp + 1)];
    return [clean];
  };

  sortedTiers.forEach((tKey) => {
    const g = byTier.get(tKey)!;
    const units = unitsByTier.get(tKey) || [];
    const y = tierNodeY.get(tKey)!;

    // Non-occluding left generation rail label (lines NEVER cross through it!)
    const railLines = splitRailLabel(g.label);
    const railTextY = railLines.length > 1 ? y + 26 : y + 36;
    tierLabelsSVG.push(`
      <g class="ftree-band-hdr" data-tier="${esc(String(tKey))}">
        <rect class="ftree-band-bg" x="12" y="${(y + 4).toFixed(1)}" width="${(railW - 12).toFixed(1)}" height="${(nodeH - 8).toFixed(1)}" rx="6" />
        ${railLines.map((ln, idx) => `<text x="20" y="${(railTextY + idx * 14).toFixed(1)}" class="ftree-gen-lbl">${esc(ln.length > 20 ? `${ln.slice(0, 19)}…` : ln)}</text>`).join('')}
      </g>`);

    units.forEach((u) => {
      const w = unitWidth(u);
      const cx = unitCenterX.get(u.unitId) || (padL + w / 2);
      let x = cx - w / 2;
      const uStartX = x;
      u.members.forEach((n, mIdx) => {
        if (mIdx > 0) x += coupleGap;
        posById.set(n._id, {
          x,
          y,
          cx: x + nodeW / 2,
          cy: y + nodeH / 2,
          node: n,
          unitId: u.unitId,
        });

        const isSelf = Boolean(n.is_active);
        const isDeceased = n.alive === false;
        const stroke = isSelf ? 'var(--accent)' : isDeceased ? 'var(--border)' : 'var(--border-control)';
        const strokeW = isSelf ? '1.8' : '1.15';
        const fill = isSelf ? 'var(--positive-bg)' : isDeceased ? 'var(--surface-2)' : 'var(--surface)';
        const dash = isDeceased ? ' stroke-dasharray="4 2"' : '';
        const lifeLine = isDeceased
          ? `${n.birth_year || '?'}–${n.death_year || '?'}`
          : formatAge(n.age_years || 0, state.lang);
        const relLabel = String(n.relation_text || n.relation || '').trim();
        const trunc = (s: string | undefined, max: number): string => (s && s.length > max ? `${s.slice(0, max - 1)}…` : (s || ''));
        // Never clip age digits: preserve full ` · ${lifeLine}` suffix within 34-char budget
        const maxSubChars = 34;
        const suffix = lifeLine ? ` · ${lifeLine}` : '';
        const availRelChars = Math.max(8, maxSubChars - suffix.length);
        const subTxt = `${trunc(relLabel, availRelChars)}${suffix}`;
        const occOrTrait = (Array.isArray(n.traits) && n.traits[0]) || n.occupation || n.city || '';
        const pidVal = n.entity_id || n.person_id;
        const pidAttr = pidVal ? ` data-person-id="${esc(String(pidVal))}"` : '';

        const accessibleLabel = [n.name || '', subTxt, occOrTrait].filter(Boolean).join(' · ');

        nodesSVG.push(`
          <g class="${twCx(TW.ftreeSvgNode, isSelf && 'is-self', isDeceased && 'is-deceased')}"${pidAttr} data-family-unit="${esc(u.unitId)}" data-tier="${esc(String(tKey))}" role="button" tabindex="0" aria-label="${esc(accessibleLabel)}">
            <rect class="ftree-node-rect" x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${nodeW}" height="${nodeH}" rx="8" fill="${fill}" stroke="${stroke}" stroke-width="${strokeW}"${dash} />
            <text aria-hidden="true" x="${(x + 10).toFixed(1)}" y="${(y + 20).toFixed(1)}" fill="var(--text)" font-size="12" font-weight="${isSelf ? '700' : '600'}" class="ftree-node-title">${esc(trunc(n.name, 24))}</text>
            <text aria-hidden="true" x="${(x + 10).toFixed(1)}" y="${(y + 37).toFixed(1)}" fill="${isSelf ? 'var(--positive)' : 'var(--muted)'}" font-size="9.5" class="${TW.sankeyNodeVal}">${esc(subTxt)}</text>
            ${occOrTrait ? `<text aria-hidden="true" x="${(x + 10).toFixed(1)}" y="${(y + 53).toFixed(1)}" fill="var(--muted-2)" font-size="9">${esc(trunc(occOrTrait, 30))}</text>` : ''}
          </g>`);
        x += nodeW;
      });
      unitBounds.set(u.unitId, {
        x1: uStartX,
        x2: x,
        y,
        cy: y + nodeH / 2,
        isCouple: u.members.length === 2,
        originX: u.members.length === 2 ? (uStartX + nodeW + coupleGap / 2) : (uStartX + nodeW / 2),
        originY: u.members.length === 2 ? (y + nodeH / 2) : (y + nodeH),
      });
    });
  });

  // Render genealogical connectors:
  // 1) Clean horizontal marriage bars between adjacent nuclear couples [P1]==[P2]
  // 2) Isolated per-family T-branches with UNIQUE vertical lane midY per family unit!
  // 3) Subtle overhead sibling brackets for blood siblings whose shared parent is not in the tree (SA-55)
  // 4) Dashed ex-partner links
  const edgesSVG: string[] = [];

  sortedTiers.forEach((tKey, tIdx) => {
    const units = unitsByTier.get(tKey) || [];
    let laneIdx = 0;

    units.forEach((u) => {
      const ub = unitBounds.get(u.unitId);
      if (!ub) return;

      // Clean inline marriage bar between strictly adjacent spouses
      if (u.members.length === 2) {
        const p1 = posById.get(u.members[0]._id);
        const p2 = posById.get(u.members[1]._id);
        if (p1 && p2) {
          const isSelfCouple = Boolean(p1.node.is_active || p2.node.is_active);
          const col = isSelfCouple ? 'var(--accent)' : 'var(--border-control)';
          const mx1 = p1.x + nodeW;
          const mx2 = p2.x;
          const my = p1.cy;
          edgesSVG.push(
            `<line class="ftree-marriage-line" data-couple-unit="${esc(u.unitId)}" x1="${mx1.toFixed(1)}" y1="${my.toFixed(1)}" x2="${mx2.toFixed(1)}" y2="${my.toFixed(1)}" stroke="${col}" stroke-width="2.2" />`,
          );
        }
      }

      // Dedicated per-family parent -> children bus with unique vertical lane midY
      const childUnits = edgeChildrenOfUnit.get(u.unitId) || [];
      if (childUnits.length > 0) {
        const childPositions: FamilyNodePos[] = [];
        const uMemberIds = new Set(u.members.map((m) => m._id));
        childUnits.forEach((cu) => {
          const matchedMembers = cu.members.filter((cm) => {
            const pset = parentsOf.get(cm._id);
            return Boolean(pset && Array.from(pset).some((pid) => uMemberIds.has(pid)));
          });
          const targets = matchedMembers.length ? matchedMembers : (cu.members.length === 1 ? cu.members : []);
          targets.forEach((cm) => {
            const cp = posById.get(cm._id);
            if (cp) childPositions.push(cp);
          });
        });
        if (childPositions.length > 0) {
          const nextNodeY = tierNodeY.get(sortedTiers[tIdx + 1]) ?? (ub.y + nodeH + 46);
          const baseLaneY = ub.y + nodeH + 14;
          const maxLaneY = nextNodeY - 12;
          const rawMidY = baseLaneY + laneIdx * laneStep;
          const midY = Math.min(maxLaneY, rawMidY);
          laneIdx += 1;

          const col = u.members.some((m) => m.is_active) ? 'var(--accent)' : 'var(--border-control)';
          const minX = Math.min(ub.originX, ...childPositions.map((c) => c.cx));
          const maxX = Math.max(ub.originX, ...childPositions.map((c) => c.cx));
          const parts = [
            `M ${ub.originX.toFixed(1)} ${ub.originY.toFixed(1)} L ${ub.originX.toFixed(1)} ${midY.toFixed(1)}`,
          ];
          if (Math.abs(maxX - minX) > 0.5) {
            parts.push(`M ${minX.toFixed(1)} ${midY.toFixed(1)} L ${maxX.toFixed(1)} ${midY.toFixed(1)}`);
          }
          childPositions.forEach((cp) => {
            parts.push(`M ${cp.cx.toFixed(1)} ${midY.toFixed(1)} L ${cp.cx.toFixed(1)} ${cp.y.toFixed(1)}`);
          });
          edgesSVG.push(
            `<path class="ftree-branch-line" data-family-unit="${esc(u.unitId)}" data-mid-y="${midY.toFixed(1)}" d="${parts.join(' ')}" fill="none" stroke="${col}" stroke-width="1.45" />`,
          );
        }
      }
    });
  });

  // SA-55: Draw explicit overhead sibling bracket for blood siblings (e.g. Father <-> Paternal Uncle) when no shared parent node is present
  const drawnSiblingKeys = new Set<string>();
  siblingPairs.forEach(([aId, bId]) => {
    const pa = posById.get(aId);
    const pb = posById.get(bId);
    if (!pa || !pb) return;
    const key = aId < bId ? `${aId}:${bId}` : `${bId}:${aId}`;
    if (drawnSiblingKeys.has(key)) return;
    drawnSiblingKeys.add(key);
    const pA = parentsOf.get(aId);
    const pB = parentsOf.get(bId);
    if (pA && pB && Array.from(pA).some((pid) => pB.has(pid))) return; // Already linked via shared parent bus!
    const topY = Math.max(8, pa.y - 12);
    edgesSVG.push(
      `<path class="ftree-branch-line" d="M ${pa.cx.toFixed(1)} ${pa.y.toFixed(1)} L ${pa.cx.toFixed(1)} ${topY.toFixed(1)} L ${pb.cx.toFixed(1)} ${topY.toFixed(1)} L ${pb.cx.toFixed(1)} ${pb.y.toFixed(1)}" fill="none" stroke="var(--muted-2)" stroke-width="1.2" stroke-dasharray="4 3" />`,
    );
  });

  // Render dashed ex-partner connectors cleanly without colliding with parent-child buses
  const drawnEx = new Set<string>();
  exPartners.forEach(([aId, bId]) => {
    const key = [aId, bId].sort().join(':');
    if (drawnEx.has(key)) return;
    drawnEx.add(key);
    const a = posById.get(aId);
    const b = posById.get(bId);
    if (!a || !b) return;
    const left = a.cx <= b.cx ? a : b;
    const right = a.cx <= b.cx ? b : a;
    if (Math.abs(left.y - right.y) < 10) {
      const arcY = left.y - 6;
      edgesSVG.push(
        `<path class="${TW.ftreeExLine}" d="M ${left.cx.toFixed(1)} ${left.y.toFixed(1)} Q ${((left.cx + right.cx) / 2).toFixed(1)} ${arcY.toFixed(1)} ${right.cx.toFixed(1)} ${right.y.toFixed(1)}" fill="none" stroke="var(--secondary)" stroke-width="1.4" stroke-dasharray="4 3" />`,
      );
    } else {
      edgesSVG.push(
        `<line class="${TW.ftreeExLine}" x1="${left.cx.toFixed(1)}" y1="${left.cy.toFixed(1)}" x2="${right.cx.toFixed(1)}" y2="${right.cy.toFixed(1)}" stroke="var(--secondary)" stroke-width="1.3" stroke-dasharray="4 3" />`,
      );
    }
  });

  return `
    <div class="${TW.ftreeWrap}" data-ftree-canvas="1">
      <div class="${TW.ftreeToolbar}">
        <span class="${twCx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нажмите на любого родственника, чтобы открыть подробное досье.' : 'Click any family member to open their full Person Dossier.')}</span>
        <div class="${TW.btnSeg}">
          <button class="${TW.segBtn}" data-ftree-zoom="out" type="button" aria-label="${esc(ru ? 'Отдалить' : 'Zoom Out')}">−</button>
          <span id="ftree-zoom-pct" class="${twCx(TW.muted, TW.smallNote, TW.num)}">100%</span>
          <button class="${TW.segBtn}" data-ftree-zoom="in" type="button" aria-label="${esc(ru ? 'Приблизить' : 'Zoom In')}">+</button>
          <button class="${TW.segBtn}" data-ftree-zoom="reset" type="button">${esc(ru ? 'Сброс' : 'Reset')}</button>
        </div>
      </div>
      <div class="${TW.ftreeViewport}">
        <svg viewBox="0 0 ${svgW} ${svgH}" width="${svgW}" height="${svgH}" data-base-w="${svgW}" data-base-h="${svgH}" class="${TW.ftreeSvg}" id="family-tree-svg" role="group" aria-label="${esc(ru ? 'Интерактивное семейное древо' : 'Interactive Family Tree')}">
          <g class="ftree-labels">${tierLabelsSVG.join('')}</g>
          <g class="ftree-edges">${edgesSVG.join('')}</g>
          <g class="ftree-nodes-layer">${nodesSVG.join('')}</g>
        </svg>
      </div>
    </div>`;
}

/**
 * Binds layout-accurate SVG width/height zoom (no CSS transform clipping),
 * cursor-anchored Ctrl/Meta+Wheel zoom, and click-drag panning to #family-tree-svg.
 * Returns a predicate reporting whether the most recent pointer gesture was a pan drag.
 */
export function bindFamilyTreeInteractions(
  container: HTMLElement,
  getZoom: () => number,
  setZoom: (z: number) => void,
): () => boolean {
  const treeSvg = container.querySelector<HTMLElement | SVGElement>('#family-tree-svg');
  let suppressClick = false;
  if (!treeSvg) return () => false;

  const viewport = container.querySelector<HTMLElement>('.ftree-viewport');
  const zoomPctEl = container.querySelector<HTMLElement>('#ftree-zoom-pct');
  const baseW = Math.max(100, Number(treeSvg.getAttribute('data-base-w') || 800));
  const baseH = Math.max(100, Number(treeSvg.getAttribute('data-base-h') || 400));
  const initZ = getZoom();
  let curScale = Number.isFinite(initZ) && initZ >= 0.5 && initZ <= 2.25 ? initZ : 1;

  const applyTreeZoom = (nextScale: number, anchorX?: number, anchorY?: number): void => {
    const clamped = Math.round(Math.min(2.25, Math.max(0.5, nextScale)) * 100) / 100;
    const prevW = Math.max(1, Math.round(baseW * curScale));
    const prevH = Math.max(1, Math.round(baseH * curScale));
    const nextW = Math.max(1, Math.round(baseW * clamped));
    const nextH = Math.max(1, Math.round(baseH * clamped));
    const fx = viewport ? (anchorX !== undefined ? anchorX : viewport.clientWidth / 2) : 0;
    const fy = viewport ? (anchorY !== undefined ? anchorY : viewport.clientHeight / 2) : 0;
    const ratioX = viewport ? (viewport.scrollLeft + fx) / prevW : 0.5;
    const ratioY = viewport ? (viewport.scrollTop + fy) / prevH : 0.5;
    curScale = clamped;
    setZoom(clamped);
    treeSvg.setAttribute('width', String(nextW));
    treeSvg.setAttribute('height', String(nextH));
    if (zoomPctEl) zoomPctEl.textContent = `${Math.round(clamped * 100)}%`;
    if (viewport) {
      viewport.scrollLeft = Math.max(0, Math.round(ratioX * nextW - fx));
      viewport.scrollTop = Math.max(0, Math.round(ratioY * nextH - fy));
    }
  };

  applyTreeZoom(curScale);

  container.querySelectorAll<HTMLElement>('[data-ftree-zoom]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const act = btn.dataset.ftreeZoom;
      if (act === 'in') applyTreeZoom(curScale + 0.2);
      else if (act === 'out') applyTreeZoom(curScale - 0.2);
      else {
        const fit = viewport && viewport.clientWidth > 64 && baseW > viewport.clientWidth - 24
          ? Math.max(0.5, Math.min(1, (viewport.clientWidth - 24) / baseW))
          : 1;
        applyTreeZoom(fit);
        if (viewport) {
          viewport.scrollLeft = 0;
          viewport.scrollTop = 0;
        }
      }
    });
  });

  if (viewport && typeof viewport.addEventListener === 'function') {
    viewport.addEventListener('wheel', (e: WheelEvent) => {
      if (!e.ctrlKey && !e.metaKey) return;
      e.preventDefault();
      const rect = viewport.getBoundingClientRect();
      applyTreeZoom(curScale + (e.deltaY < 0 ? 0.15 : -0.15), e.clientX - rect.left, e.clientY - rect.top);
    }, { passive: false });

    let pan: { x: number; y: number; left: number; top: number; moved: boolean } | null = null;
    viewport.addEventListener('pointerdown', (e: PointerEvent) => {
      if (e.button !== 0) return;
      pan = { x: e.clientX, y: e.clientY, left: viewport.scrollLeft, top: viewport.scrollTop, moved: false };
    });
    viewport.addEventListener('pointermove', (e: PointerEvent) => {
      if (!pan) return;
      const dx = e.clientX - pan.x;
      const dy = e.clientY - pan.y;
      if (!pan.moved && Math.hypot(dx, dy) > 4) {
        pan.moved = true;
        viewport.classList.add('is-panning');
      }
      if (pan.moved) {
        viewport.scrollLeft = pan.left - dx;
        viewport.scrollTop = pan.top - dy;
      }
    });
    const finishPan = (): void => {
      if (!pan) return;
      if (pan.moved) {
        suppressClick = true;
        setTimeout(() => { suppressClick = false; }, 0);
      }
      pan = null;
      viewport.classList.remove('is-panning');
    };
    viewport.addEventListener('pointerup', finishPan);
    viewport.addEventListener('pointercancel', finishPan);
    viewport.addEventListener('pointerleave', finishPan);
  }
  return () => suppressClick;
}

// Compute root timeline ID via parent_id chain so brand-new lives NEVER appear as branches of another life.
export function resolveTimelineRoot(
  tl: TimelineRow | null | undefined,
  byId: ReadonlyMap<string, TimelineRow>,
): string {
  let cur = tl;
  const seen = new Set<string>();
  while (cur && cur.parent_id && byId.has(cur.parent_id) && !seen.has(cur.id)) {
    seen.add(cur.id);
    cur = byId.get(cur.parent_id);
  }
  return (cur && cur.id) || (tl && tl.id) || '';
}

// 7. Git-Style Timeline Branching DAG SVG (strictly connects ONLY real parent_id forks — NEVER unrelated lives!)
export function buildTimelineDAGHTML(timelines: readonly TimelineRow[] | null | undefined, activeId: string): string {
  const ru = state.lang === 'ru';
  const list = Array.isArray(timelines) ? timelines : [];
  if (!list.length) return `<p class="${twCx(TW.muted, TW.smallNote)}">${esc(ru ? 'Веток времени пока нет.' : 'No timeline branches recorded.')}</p>`;
  const byId = new Map<string, TimelineRow>(list.map((tl) => [tl.id, tl]));
  const activeTl = byId.get(activeId) || list[0];
  const activeRoot = resolveTimelineRoot(activeTl, byId);
  const treeList = list.filter((tl) => resolveTimelineRoot(tl, byId) === activeRoot);
  const yById = new Map<string, number>();
  const rowH = 42;
  treeList.forEach((tl, idx) => yById.set(tl.id, 24 + idx * rowH));
  const h = Math.max(64, treeList.length * rowH + 16);
  const svgNodes = treeList.map((tl) => {
    const y = yById.get(tl.id)!;
    const parentY = tl.parent_id && yById.has(tl.parent_id) ? yById.get(tl.parent_id)! : null;
    const x = parentY !== null ? 54 : 24;
    const active = tl.id === activeId;
    const branchLine = parentY !== null
      ? `<path d="M24,${parentY} C24,${y} 38,${y} ${x},${y}" fill="none" stroke="${active ? 'var(--accent)' : 'var(--border-control)'}" stroke-width="2" />`
      : '';
    return `
      ${branchLine}
      <circle cx="${x}" cy="${y}" r="${active ? 7 : 5}" fill="${active ? 'var(--accent)' : 'var(--surface)'}" stroke="${active ? 'var(--text)' : 'var(--accent)'}" stroke-width="2" />
      <text x="${x + 16}" y="${y + 4}" fill="var(--text)" font-size="12" font-weight="${active ? 700 : 500}">${esc(tl.name || tl.id)} · ${ru ? `мес. ${tl.head_tick || 0}` : `month ${tl.head_tick || 0}`}${tl.is_ironman ? (ru ? ' · Железная воля' : ' · Ironman') : ''}</text>`;
  }).join('');

  return `
    <div class="${TW.vizBox}">
      <svg viewBox="0 0 560 ${h}" class="${TW.vizSvgDag}" role="img" aria-label="${esc(t('pane.branches'))}">
        ${svgNodes}
      </svg>
    </div>`;
}

// 8. FIRE Crossover Curve SVG (SYS-05: responsive full-width & active display currency)
export function buildFIRECurveSVG(
  points: readonly FIREPoint[] | null | undefined,
  fiNumberMoney: RendererMoneyLike | null | undefined,
): string {
  if (!points || points.length < 2) return '';
  const w = 780;
  const h = 210;
  const leftG = 86;
  const rightG = 20;
  const topG = 16;
  const botG = 28;
  const plotW = w - leftG - rightG;
  const plotH = h - topG - botG;

  const sym = activeDisplayCurrencySymbol(fiNumberMoney);
  const fiDisp = Number((fiNumberMoney && ((fiNumberMoney.display && fiNumberMoney.display.minor_units) ?? fiNumberMoney.minor_units)) || 0) / 100;
  const vals = points.map((p) => Number((p.net_worth && ((p.net_worth.display && p.net_worth.display.minor_units) ?? p.net_worth.minor_units)) ? (Number((p.net_worth.display && p.net_worth.display.minor_units) ?? p.net_worth.minor_units) / 100) : (p.net_worth_usd || 0)));
  const maxV = Math.max(...vals, fiDisp * 1.15, 10000);
  const xs = (i: number): number => leftG + (i / (points.length - 1)) * plotW;
  const ys = (v: number): number => topG + plotH - (Math.max(0, v) / maxV) * plotH;
  const poly = points.map((_p, i) => `${xs(i).toFixed(1)},${ys(vals[i]).toFixed(1)}`).join(' ');
  const fiY = ys(fiDisp);

  const ru = state.lang === 'ru';
  const fmtAxis = (n: number): string => (n >= 1e6
    ? `${sym}${(n / 1e6).toFixed(1)}${ru ? ' млн' : 'M'}`
    : `${sym}${Math.round(n / 1e3)}${ru ? ' тыс.' : 'k'}`);
  return `
    <div class="${TW.vizBox}">
      <svg viewBox="0 0 ${w} ${h}" class="${TW.vizSvgFull}" role="img" aria-label="${esc(ru ? 'Кривая прогноза финансовой независимости' : 'FIRE Projection Curve')}">
        <line x1="${leftG}" y1="${fiY.toFixed(1)}" x2="${w - rightG}" y2="${fiY.toFixed(1)}" stroke="var(--warning)" stroke-width="1.5" stroke-dasharray="5,3" />
        <text x="${leftG - 8}" y="${(fiY + 4).toFixed(1)}" text-anchor="end" fill="var(--warning)" font-size="11">${esc(ru ? 'Цель' : 'FI')} ${esc(fmtAxis(fiDisp))}</text>
        <text x="${leftG - 8}" y="${topG + 10}" text-anchor="end" fill="var(--muted)" font-size="11">${esc(fmtAxis(maxV))}</text>
        <text x="${leftG}" y="${h - 6}" fill="var(--muted)" font-size="11">${esc(ru ? formatAge(points[0].age, 'ru') : `Age ${points[0].age}`)}</text>
        <text x="${w - rightG}" y="${h - 6}" text-anchor="end" fill="var(--muted)" font-size="11">${esc(ru ? formatAge(points[points.length - 1].age, 'ru') : `Age ${points[points.length - 1].age}`)}</text>
        <polyline fill="none" stroke="var(--positive)" stroke-width="2.4" stroke-linejoin="round" points="${poly}" />
      </svg>
    </div>`;
}

// 9. Procedural Aging SVG Character Portrait (v2.9.0, 100% deterministic & offline)
export function buildAgingPortraitSVG(ov: AgingPortraitOverview | null | undefined, lang = 'en'): string {
  const name = String((ov && ov.full_name) || 'Birthseed');
  let h = 2166136261;
  for (let i = 0; i < name.length; i += 1) {
    h ^= name.charCodeAt(i);
    h = Math.imul(h, 16777619) >>> 0;
  }
  const age = Math.max(0, Number((ov && ov.age_years) || 0));
  const hp = Math.max(0, Math.min(100, Number((ov && ov.health) ?? 85)));
  const st = Math.max(0, Math.min(100, Number((ov && ov.stress) ?? 20)));
  const alive = ov && ov.alive !== undefined ? Boolean(ov.alive) : true;
  const genderStr = String((ov && ov.gender_identity) || '').toLowerCase();

  const skinTones = ['rgb(243,210,179)', 'rgb(230,184,156)', 'rgb(209,154,114)', 'rgb(176,116,79)', 'rgb(130,80,54)', 'rgb(247,222,200)'];
  const hairBase = ['rgb(30,41,59)', 'rgb(63,42,29)', 'rgb(92,61,40)', 'rgb(138,90,50)', 'rgb(43,29,23)', 'rgb(107,76,53)'];
  const coatColors = ['var(--chart-1)', 'var(--chart-5)', 'var(--chart-4)', 'var(--chart-2)', 'var(--chart-7)', 'var(--accent)'];
  const skin = skinTones[h % skinTones.length];
  const baseHair = hairBase[(h >>> 4) % hairBase.length];
  const coat = coatColors[(h >>> 8) % coatColors.length];

  // Hair silvering progression across life stages
  const hairColor = age >= 65 ? 'var(--scroll-thumb)' : age >= 50 ? 'var(--muted-2)' : baseHair;
  const ringColor = !alive ? 'var(--muted)' : hp >= 65 ? 'var(--positive)' : hp >= 35 ? 'var(--warning)' : 'var(--negative)';
  const ringCirc = 2 * Math.PI * 28;
  const ringDash = (hp / 100) * ringCirc;

  const isChild = age < 13;
  const isLongHair = genderStr.includes('woman') || genderStr.includes('жен') || ((h >>> 12) % 3 === 0);
  const headR = isChild ? 10.5 : 11.5;
  const headY = isChild ? 27 : 25;
  const hasGlasses = age >= 46 || ((h >>> 15) % 4 === 0 && age >= 16);
  const hasWrinkles = age >= 52;
  const label = lang === 'ru'
    ? `Портрет: ${name}, ${age} лет`
    : `Portrait: ${name}, age ${age}`;

  const hairBack = isLongHair
    ? `<path d="M18,${headY} C17,${headY + 14} 20,${headY + 18} 22,${headY + 18} L42,${headY + 18} C44,${headY + 18} 47,${headY + 14} 46,${headY} Z" fill="${hairColor}" />`
    : '';
  const hairTop = `<path d="M${32 - headR - 1},${headY + 1} C${32 - headR},${headY - headR - 3} ${32 + headR},${headY - headR - 3} ${32 + headR + 1},${headY + 1} C${32 + headR - 2},${headY - 4} ${32 - headR + 2},${headY - 4} ${32 - headR - 1},${headY + 1} Z" fill="${hairColor}" />`;
  const glasses = hasGlasses
    ? `<g fill="none" stroke="var(--text)" stroke-width="1.1" opacity="0.82"><rect x="24.2" y="${headY - 2.2}" width="6.2" height="4.2" rx="1.4"/><rect x="33.6" y="${headY - 2.2}" width="6.2" height="4.2" rx="1.4"/><line x1="30.4" y1="${headY - 0.3}" x2="33.6" y2="${headY - 0.3}"/></g>`
    : '';
  const wrinkles = hasWrinkles
    ? `<path d="M27,${headY - 5.5} Q32,${headY - 6.5} 37,${headY - 5.5}" fill="none" stroke="rgba(15,23,42,0.28)" stroke-width="0.8"/>`
    : '';
  const brows = st >= 75
    ? `<line x1="25" y1="${headY - 3.6}" x2="29.8" y2="${headY - 2.3}" stroke="var(--text)" stroke-width="1.0" stroke-linecap="round"/><line x1="39" y1="${headY - 3.6}" x2="34.2" y2="${headY - 2.3}" stroke="var(--text)" stroke-width="1.0" stroke-linecap="round"/>`
    : '';
  const mouth = !alive || st >= 75
    ? `<path d="M28.5,${headY + 6.2} Q32,${headY + 4.3} 35.5,${headY + 6.2}" fill="none" stroke="var(--text)" stroke-width="1.1" stroke-linecap="round"/>`
    : hp >= 65 && st < 45
      ? `<path d="M28,${headY + 4.6} Q32,${headY + 8.0} 36,${headY + 4.6}" fill="none" stroke="var(--text)" stroke-width="1.2" stroke-linecap="round"/>`
      : hp >= 45
        ? `<path d="M28.5,${headY + 4.8} Q32,${headY + 6.8} 35.5,${headY + 4.8}" fill="none" stroke="var(--text)" stroke-width="1.1" stroke-linecap="round"/>`
        : `<line x1="29" y1="${headY + 5.5}" x2="35" y2="${headY + 5.5}" stroke="var(--text)" stroke-width="1.1" stroke-linecap="round"/>`;

  return `
    <svg viewBox="0 0 64 64" class="${TW.portraitSvg}" role="img" aria-label="${esc(label)}">
      <circle cx="32" cy="32" r="30" fill="var(--surface-2)" />
      <circle cx="32" cy="32" r="28" fill="none" stroke="var(--border)" stroke-width="2.5" />
      <circle cx="32" cy="32" r="28" fill="none" stroke="${ringColor}" stroke-width="2.5" stroke-dasharray="${ringDash.toFixed(1)} ${ringCirc.toFixed(1)}" transform="rotate(-90 32 32)" />
      <clipPath id="cp-port-${h}"><circle cx="32" cy="32" r="25.5" /></clipPath>
      <g clip-path="url(#cp-port-${h})">
        ${hairBack}
        <path d="M12,62 C13,46 21,42 32,42 C43,42 51,46 52,62 Z" fill="${coat}" />
        <rect x="28.5" y="${headY + headR - 2}" width="7" height="8" rx="3" fill="${skin}" />
        <circle cx="32" cy="${headY}" r="${headR}" fill="${skin}" />
        ${hairTop}
        <circle cx="27.5" cy="${headY - 0.3}" r="1.2" fill="var(--text)" />
        <circle cx="36.5" cy="${headY - 0.3}" r="1.2" fill="var(--text)" />
        ${wrinkles}
        ${brows}
        ${glasses}
        ${mouth}
      </g>
    </svg>`;
}

// 10. Shareable End-of-Life Visual Life Card SVG (theme-aware Light Editorial & Obsidian Dark)
export function buildShareableLifeCardSVG(
  summary: ShareableLifeSummary | null | undefined,
  ov: (AgingPortraitOverview & { city_name?: string; country_name?: string }) | null | undefined,
  lang = 'en',
): string {
  const meta = (summary && summary.meta) || {};
  const ru = lang === 'ru';
  const light = isLightTheme(state.theme);
  const name = meta.full_name || (ov && ov.full_name) || 'Birthseed';
  const age = meta.age_years ?? (ov && ov.age_years) ?? 0;
  const cause = meta.death_cause || (ru ? 'Жизнь завершена' : 'Life Concluded');
  const city = meta.final_city || (ov && ov.city_name) || '';
  const country = meta.final_country || (ov && ov.country_name) || '';
  const loc = [city, country].filter(Boolean).join(', ') || 'Earth';
  const finalNW = formatMoney(meta.final_nw);
  const peakNW = formatMoney(meta.peak_nw);
  const gen = Number(meta.dynasty_generation || 1);
  const subtitle = ru
    ? `Поколение ${gen} · Возраст ${age} · ${loc}`
    : `Generation ${gen} · Age ${age} · ${loc}`;

  const pal = light
    ? {
        bg1: rgbHex(247, 245, 240),
        bg2: rgbHex(255, 255, 255),
        stroke: rgbHex(194, 189, 178),
        accent: rgbHex(27, 94, 60),
        muted: rgbHex(95, 93, 86),
        line: rgbHex(229, 225, 214),
        title: rgbHex(20, 20, 19),
        sub: rgbHex(74, 73, 68),
        err: rgbHex(185, 28, 28),
        box: rgbHex(239, 236, 228),
        boxStroke: rgbHex(229, 225, 214),
        pos: rgbHex(22, 101, 52),
      }
    : {
        bg1: rgbHex(13, 17, 23),
        bg2: rgbHex(22, 27, 34),
        stroke: rgbHex(48, 54, 61),
        accent: rgbHex(63, 185, 120),
        muted: rgbHex(139, 148, 158),
        line: rgbHex(30, 37, 47),
        title: rgbHex(230, 237, 243),
        sub: rgbHex(155, 167, 180),
        err: rgbHex(248, 113, 113),
        box: rgbHex(30, 37, 47),
        boxStroke: rgbHex(48, 54, 61),
        pos: rgbHex(63, 185, 120),
      };

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 420" width="800" height="420" role="img" aria-label="${esc(name)} ${esc(ru ? 'Карточка жизни' : 'Life Card')}">
  <defs>
    <linearGradient id="bs-card-bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="${pal.bg1}"/>
      <stop offset="100%" stop-color="${pal.bg2}"/>
    </linearGradient>
  </defs>
  <rect width="800" height="420" rx="16" fill="url(#bs-card-bg)" stroke="${pal.stroke}" stroke-width="1.5"/>
  <text x="44" y="54" fill="${pal.accent}" font-family="ui-monospace, SFMono-Regular, monospace" font-size="13" font-weight="700" letter-spacing="2">${esc(ru ? 'BIRTHSEED · ПАМЯТЬ О ЖИЗНИ' : 'BIRTHSEED · IN MEMORIAM')}</text>
  <text x="756" y="54" text-anchor="end" fill="${pal.muted}" font-family="ui-monospace, SFMono-Regular, monospace" font-size="13">v4.8.0</text>
  <line x1="44" y1="74" x2="756" y2="74" stroke="${pal.line}" stroke-width="1.2"/>
  <text x="44" y="132" fill="${pal.title}" font-family="system-ui, -apple-system, sans-serif" font-size="34" font-weight="700">${esc(name)}</text>
  <text x="44" y="166" fill="${pal.sub}" font-family="system-ui, -apple-system, sans-serif" font-size="17">${esc(subtitle)}</text>
  <text x="44" y="202" fill="${pal.err}" font-family="system-ui, -apple-system, sans-serif" font-size="16">${esc(cause)}</text>
  <rect x="44" y="236" width="336" height="110" rx="12" fill="${pal.box}" stroke="${pal.boxStroke}" stroke-width="1"/>
  <text x="68" y="272" fill="${pal.muted}" font-family="system-ui, -apple-system, sans-serif" font-size="13" font-weight="600">${esc(ru ? 'ИТОГОВЫЙ КАПИТАЛ' : 'FINAL NET WORTH')}</text>
  <text x="68" y="318" fill="${pal.pos}" font-family="ui-monospace, SFMono-Regular, monospace" font-size="28" font-weight="700">${esc(finalNW)}</text>
  <rect x="420" y="236" width="336" height="110" rx="12" fill="${pal.box}" stroke="${pal.boxStroke}" stroke-width="1"/>
  <text x="444" y="272" fill="${pal.muted}" font-family="system-ui, -apple-system, sans-serif" font-size="13" font-weight="600">${esc(ru ? 'ПИКОВЫЙ КАПИТАЛ' : 'PEAK NET WORTH')}</text>
  <text x="444" y="318" fill="${pal.accent}" font-family="ui-monospace, SFMono-Regular, monospace" font-size="28" font-weight="700">${esc(peakNW)}</text>
  <text x="44" y="388" fill="${pal.muted}" font-family="ui-monospace, SFMono-Regular, monospace" font-size="12">${esc(ru ? 'dolfbarr.github.io/birthseed · 100% детерминированная симуляция жизни в 186 странах' : 'dolfbarr.github.io/birthseed · 100% Deterministic 186-Country Life & Macro Simulation')}</text>
</svg>`;
}

// 11. Gompertz Country Cohort Survival Curve SVG S(age) 0..100y (v2.14.0 D2)
export function buildGompertzSurvivalSVG(survivalView: GompertzSurvivalView | null | undefined, lang = 'en'): string {
  const meta = (survivalView && survivalView.meta) || {};
  const pts = (survivalView && survivalView.items) || [];
  if (pts.length < 2) return '';
  const ru = lang === 'ru';
  const w = 780;
  const h = 200;
  const leftG = 52;
  const rightG = 20;
  const topG = 16;
  const botG = 28;
  const plotW = w - leftG - rightG;
  const plotH = h - topG - botG;
  const xs = (age: number | undefined): number => leftG + (Math.max(0, Math.min(100, Number(age || 0))) / 100) * plotW;
  const ys = (s: number | undefined): number => topG + plotH - Math.max(0, Math.min(1, Number(s || 0))) * plotH;
  const poly = pts.map((p) => `${xs(p.age).toFixed(1)},${ys(p.survival).toFixed(1)}`).join(' ');
  const curAge = Number(meta.current_age || 0);
  const curS = Number(meta.survival_at_age ?? 1);
  const mx = xs(curAge);
  const my = ys(curS);
  const le = Number(meta.life_expectancy || 73).toFixed(1);
  const pctBetter = Number(meta.longevity_pct_better || 0).toFixed(1);
  return `
    <div class="${TW.vizBox}">
      <div class="${TW.kvRow}">
        <strong>${esc(ru ? 'Кривая дожития Гомперца' : 'Gompertz Country Survival Curve')} · ${esc(meta.country_name || (meta.country_iso3 ? localizeCountryISO(meta.country_iso3, '', lang) : ''))}</strong>
        <span class="${pillClass({ tone: 'accent' })}">${esc(ru ? `Продолжительность жизни ${le} лет` : `LE ${le}y`)} · ${esc(formatAge(curAge, lang))} · ${(curS * 100).toFixed(1)}% · P${pctBetter}</span>
      </div>
      <svg viewBox="0 0 ${w} ${h}" class="${TW.vizSvgFull}" role="img" aria-label="${esc(ru ? 'Кривая дожития Гомперца' : 'Gompertz Country Survival Curve')}">
        <line x1="${leftG}" y1="${ys(0.5).toFixed(1)}" x2="${w - rightG}" y2="${ys(0.5).toFixed(1)}" stroke="var(--border)" stroke-dasharray="3,3" />
        <text x="${leftG - 6}" y="${topG + 8}" text-anchor="end" fill="var(--muted)" font-size="10">100%</text>
        <text x="${leftG - 6}" y="${(ys(0.5) + 4).toFixed(1)}" text-anchor="end" fill="var(--muted)" font-size="10">50%</text>
        <text x="${leftG - 6}" y="${topG + plotH}" text-anchor="end" fill="var(--muted)" font-size="10">0%</text>
        <text x="${leftG}" y="${h - 6}" fill="var(--muted)" font-size="10">${ru ? '0 л.' : '0y'}</text>
        <text x="${xs(50).toFixed(1)}" y="${h - 6}" text-anchor="middle" fill="var(--muted)" font-size="10">${ru ? '50 л.' : '50y'}</text>
        <text x="${w - rightG}" y="${h - 6}" text-anchor="end" fill="var(--muted)" font-size="10">${ru ? '100 л.' : '100y'}</text>
        <polyline fill="none" stroke="var(--accent)" stroke-width="2.2" stroke-linejoin="round" points="${poly}" />
        <line x1="${mx.toFixed(1)}" y1="${topG}" x2="${mx.toFixed(1)}" y2="${topG + plotH}" stroke="var(--warning)" stroke-dasharray="3,2" />
        <circle cx="${mx.toFixed(1)}" cy="${my.toFixed(1)}" r="4.5" fill="var(--positive)" stroke="var(--canvas)" stroke-width="1.5" />
      </svg>
    </div>`;
}

// =============================================================================
// 12. v2.22.0 Wave M: Deterministic OKLCH Palette, Generative Botanical Emblem,
//     Bradley-Terry Solver, Village of Past Lives Diorama & Printable PDF Album
//     (Shared bit-exact math with internal/domain/modern/typology_emblem.go)
// =============================================================================

const EMBLEM_DARK_BG = rgbHex(11, 17, 32);
const EMBLEM_LIGHT_BG = rgbHex(248, 250, 252);

function clampEmblem01(x: number): number {
  return x < 0 ? 0 : x > 1 ? 1 : x;
}

function linearToSRGBChannel(c: number): number {
  const x = clampEmblem01(c);
  return x <= 0.0031308 ? 12.92 * x : 1.055 * Math.pow(x, 1 / 2.4) - 0.055;
}

function srgbChannelToLinear(c: number): number {
  const x = clampEmblem01(c);
  return x <= 0.04045 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4);
}

function oklabToLinearSRGB(L: number, a: number, b: number): [number, number, number] {
  const l_ = L + 0.3963377774 * a + 0.2158037573 * b;
  const m_ = L - 0.1055613458 * a - 0.0638541728 * b;
  const s_ = L - 0.0894841775 * a - 1.2914855480 * b;
  const l = l_ * l_ * l_;
  const m = m_ * m_ * m_;
  const s = s_ * s_ * s_;
  return [
    +4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s,
  ];
}

function inSRGBGamut(r: number, g: number, b: number): boolean {
  return r >= 0 && r <= 1 && g >= 0 && g <= 1 && b >= 0 && b <= 1;
}

function oklchToSRGBHex(L: number, C: number, Hdeg: number): string {
  const cl = clampEmblem01(Number(L || 0));
  const cc = Math.max(0, Number(C || 0));
  const rad = (Number(Hdeg || 0) * Math.PI) / 180;
  const cosH = Math.cos(rad);
  const sinH = Math.sin(rad);
  let [r, g, b] = oklabToLinearSRGB(cl, cc * cosH, cc * sinH);
  if (!inSRGBGamut(r, g, b)) {
    let lo = 0;
    let hi = cc;
    for (let i = 0; i < 14; i++) {
      const mid = 0.5 * (lo + hi);
      const [mr, mg, mb] = oklabToLinearSRGB(cl, mid * cosH, mid * sinH);
      if (inSRGBGamut(mr, mg, mb)) lo = mid;
      else hi = mid;
    }
    [r, g, b] = oklabToLinearSRGB(cl, lo * cosH, lo * sinH);
  }
  const toHex = (v: number): string => Math.round(linearToSRGBChannel(v) * 255).toString(16).padStart(2, '0');
  return `#${toHex(r)}${toHex(g)}${toHex(b)}`;
}

function relativeLuminanceHex(hexStr: string): number {
  const s = String(hexStr || '').trim().replace(/^#/, '');
  if (s.length !== 6) return 0;
  const r = srgbChannelToLinear(parseInt(s.slice(0, 2), 16) / 255);
  const g = srgbChannelToLinear(parseInt(s.slice(2, 4), 16) / 255);
  const b = srgbChannelToLinear(parseInt(s.slice(4, 6), 16) / 255);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** @testExport */
export function wcagContrastRatio(hexA: string, hexB: string): number {
  let l1 = relativeLuminanceHex(hexA);
  let l2 = relativeLuminanceHex(hexB);
  if (l1 < l2) [l1, l2] = [l2, l1];
  return (l1 + 0.05) / (l2 + 0.05);
}

function clampOKLCHForContrast(baseL: number, baseC: number, hueDeg: number, bgHex: string, minRatio: number, lighten: boolean): string {
  let L = baseL;
  let C = baseC;
  let hex = oklchToSRGBHex(L, C, hueDeg);
  for (let step = 0; step < 30 && wcagContrastRatio(hex, bgHex) < minRatio; step++) {
    L = lighten ? Math.min(0.98, L + 0.02) : Math.max(0.14, L - 0.02);
    if (step >= 12) C *= 0.92;
    hex = oklchToSRGBHex(L, C, hueDeg);
  }
  return hex;
}

export function archetypeCodeForAxes(axes: readonly number[] | null | undefined): string {
  const a = Array.isArray(axes) ? axes : [0, 0, 0, 0];
  return (
    (Number(a[0] || 0) < 0 ? 'R' : 'G') +
    (Number(a[1] || 0) < 0 ? 'S' : 'B') +
    (Number(a[2] || 0) < 0 ? 'K' : 'A') +
    (Number(a[3] || 0) < 0 ? 'M' : 'C')
  );
}

export function computeTypologyPalette(axes: readonly number[] | null | undefined): TypologyPalette {
  const a = Array.isArray(axes) ? axes : [0, 0, 0, 0];
  const s0 = Number(a[0] || 0);
  const s1 = Number(a[1] || 0);
  const s2 = Number(a[2] || 0);
  const s3 = Number(a[3] || 0);
  const hue = (((Math.atan2(s3, s0) * 180) / Math.PI) + 25 + 360) % 360;
  const accentHue = (hue + 42) % 360;
  const norm = Math.max(0.15, Math.min(1, Math.sqrt(s0 * s0 + s1 * s1 + s2 * s2 + s3 * s3) / 140));
  const chroma = 0.07 + 0.11 * norm;
  return {
    hue_deg: Math.round(hue * 10) / 10,
    dark_primary: clampOKLCHForContrast(0.79, chroma, hue, EMBLEM_DARK_BG, 7.5, true),
    dark_accent: clampOKLCHForContrast(0.82, chroma * 0.85, accentHue, EMBLEM_DARK_BG, 7.5, true),
    light_primary: clampOKLCHForContrast(0.42, chroma, hue, EMBLEM_LIGHT_BG, 6.0, false),
    light_accent: clampOKLCHForContrast(0.44, chroma * 0.85, accentHue, EMBLEM_LIGHT_BG, 6.0, false),
  };
}

let _emblemUid = 0;

export function buildTypologyEmblemSVG(
  axes: readonly number[] | null | undefined,
  aspiredAxes: readonly number[] | null = null,
  darkMode = true,
): string {
  const a = Array.isArray(axes) && axes.length >= 4 ? axes.map((x) => Number(x || 0)) : [0, 0, 0, 0];
  const pal = computeTypologyPalette(a);
  const pri = darkMode ? pal.dark_primary : pal.light_primary;
  const acc = darkMode ? pal.dark_accent : pal.light_accent;
  const petals = Math.max(4, Math.min(10, 4 + Math.round(((a[2] + 100) / 200) * 6)));
  const vNorm = (a[1] + 100) / 200;
  const ctrlX = 16 - 10 * vNorm;
  const ctrlY = 34 - 12 * vNorm;
  const tipY = 14 - 4 * vNorm;
  const uid = `tp${++_emblemUid}`;
  const d = `M60 54 C${(60 - ctrlX).toFixed(1)} ${ctrlY.toFixed(1)} ${(60 - ctrlX * 0.55).toFixed(1)} ${(tipY + 8).toFixed(1)} 60 ${tipY.toFixed(1)} C${(60 + ctrlX * 0.55).toFixed(1)} ${(tipY + 8).toFixed(1)} ${(60 + ctrlX).toFixed(1)} ${ctrlY.toFixed(1)} 60 54 Z`;
  const ring = a[0] < 0
    ? `<circle cx="60" cy="60" r="52" fill="none" stroke="${acc}" stroke-width="1.6" opacity="0.65"/>`
    : `<circle cx="60" cy="60" r="52" fill="none" stroke="${acc}" stroke-width="1.6" stroke-dasharray="5 3" opacity="0.75"/>`;
  let uses = '';
  for (let i = 0; i < petals; i++) {
    const ang = ((i * 360) / petals).toFixed(1);
    uses += `<use href="#${uid}" transform="rotate(${ang} 60 60)"/>`;
  }
  let ghost = '';
  if (Array.isArray(aspiredAxes) && aspiredAxes.length >= 4) {
    const ap = aspiredAxes.map((x) => Number(x || 0));
    const aPal = computeTypologyPalette(ap);
    const aCol = darkMode ? aPal.dark_accent : aPal.light_accent;
    const aPetals = Math.max(4, Math.min(10, 4 + Math.round(((ap[2] + 100) / 200) * 6)));
    const aV = (ap[1] + 100) / 200;
    const outerR = 44 + 4 * aV;
    const innerR = 20 - 6 * aV;
    const pts: string[] = [];
    for (let i = 0; i < aPetals * 2; i++) {
      const r = i % 2 === 0 ? outerR : innerR;
      const rad = (i * Math.PI) / aPetals - Math.PI / 2;
      pts.push(`${(60 + r * Math.cos(rad)).toFixed(1)},${(60 + r * Math.sin(rad)).toFixed(1)}`);
    }
    ghost = `<polygon points="${pts.join(' ')}" fill="none" stroke="${aCol}" stroke-width="1.4" stroke-dasharray="3 2" opacity="0.9"/>`;
  }
  const core = a[3] < 0
    ? `<polygon points="60,48 70,60 60,72 50,60" fill="${pri}" stroke="${acc}" stroke-width="1.4"/>`
    : `<circle cx="60" cy="60" r="10" fill="none" stroke="${pri}" stroke-width="1.8"/><circle cx="60" cy="60" r="3.5" fill="${acc}"/>`;
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120" role="img" aria-label="${esc(state.lang === 'ru' ? 'Типология' : 'Typology')} ${archetypeCodeForAxes(a)}"><defs><path id="${uid}" d="${d}"/></defs>${ring}<g fill="${pri}" fill-opacity=".22" stroke="${pri}" stroke-width="1.5">${uses}</g>${ghost}${core}</svg>`;
}

// 13. Cross-Life "My Grain" 20-life Evolution Sparkline SVG
export function buildMyGrainSparklineSVG(sparkline: readonly MyGrainSparklinePoint[] | null | undefined, lang = 'en'): string {
  const pts = Array.isArray(sparkline) ? sparkline : [];
  if (pts.length < 2) return '';
  const w = 520;
  const h = 110;
  const padX = 20;
  const padY = 14;
  const xs = (i: number): number => padX + (i / (pts.length - 1)) * (w - padX * 2);
  const ys = (v: number | undefined): number => padY + ((100 - Math.max(-100, Math.min(100, Number(v || 0)))) / 200) * (h - padY * 2);
  const colors = ['var(--chart-1)', 'var(--chart-2)', 'var(--chart-4)', 'var(--positive)'];
  const labels = lang === 'ru' ? ['Горизонт', 'Риск', 'Преданность', 'Смысл'] : ['Horizon', 'Venture', 'Devotion', 'Purpose'];
  const lines = [0, 1, 2, 3].map((ax) => {
    const poly = pts.map((p, i) => `${xs(i).toFixed(1)},${ys(p.axes && p.axes[ax]).toFixed(1)}`).join(' ');
    return `<polyline fill="none" stroke="${colors[ax]}" stroke-width="1.8" stroke-linejoin="round" points="${poly}" />`;
  }).join('');
  return `
    <div class="${TW.vizBox}">
      <svg viewBox="0 0 ${w} ${h}" class="${TW.vizSvgFull}" role="img" aria-label="${esc(lang === 'ru' ? 'Эволюция архетипов' : 'My Grain Evolution')}">
        <line x1="${padX}" y1="${(h / 2).toFixed(1)}" x2="${w - padX}" y2="${(h / 2).toFixed(1)}" stroke="var(--border)" stroke-dasharray="3,3" />
        ${lines}
      </svg>
      <div class="${TW.svgLegendRow}">
        ${labels.map((lbl, i) => `<span class="${TW.legItem}"><i class="${TW.legDot}" style="background:${colors[i]}"></i>${esc(lbl)}</span>`).join('')}
      </div>
    </div>`;
}

// 14. "Village of Past Lives" Offline Interactive Diorama SVG (virtualized pagination for 3,000+ lives)
export function buildVillageDioramaSVG(
  plots: readonly VillagePlot[] | null | undefined,
  opts: VillageDioramaOptions = {},
): string {
  const all = Array.isArray(plots) ? plots : [];
  const pageSize = Math.max(12, Math.min(60, Number(opts.pageSize || 36)));
  const page = Math.max(0, Number(opts.page || 0));
  const totalCount = Number(opts.totalCount || all.length);
  const totalPages = Math.max(1, Math.ceil(totalCount / pageSize));
  const slice = all.length > pageSize ? all.slice(page * pageSize, (page + 1) * pageSize) : all;
  const darkMode = opts.darkMode !== false;
  const ru = opts.lang === 'ru';

  if (!slice.length) {
    return `<div class="${twCx(TW.muted, TW.smallNote)}">${esc(ru ? 'Архивных жизней пока нет — завершите жизнь, чтобы построить первый дом в деревне.' : 'No archived past lives yet — complete a life to raise the first dwelling in your village.')}</div>`;
  }

  const cols = 6;
  const cellW = 136;
  const cellH = 112;
  const rows = Math.ceil(slice.length / cols);
  const w = cols * cellW + 24;
  const h = Math.max(160, rows * cellH + 44);

  const eraSky = (era: string | undefined): string => {
    if (era === '1960s') return 'var(--warning-bg)';
    if (era === '1980s') return 'var(--selected-bg)';
    if (era === '2000s') return 'var(--positive-bg)';
    return 'var(--surface-2)';
  };

  const dwellingGlyph = (style: string | undefined, x: number, y: number, col: string): string => {
    switch (style) {
      case 'tower':
        return `<rect x="${x + 14}" y="${y + 22}" width="26" height="44" rx="2" fill="${col}" fill-opacity="0.28" stroke="${col}" stroke-width="1.5"/><line x1="${x + 21}" y1="${y + 30}" x2="${x + 33}" y2="${y + 30}" stroke="${col}"/><line x1="${x + 21}" y1="${y + 40}" x2="${x + 33}" y2="${y + 40}" stroke="${col}"/><line x1="${x + 21}" y1="${y + 50}" x2="${x + 33}" y2="${y + 50}" stroke="${col}"/>`;
      case 'lighthouse':
        return `<polygon points="${x + 22},${y + 66} ${x + 32},${y + 66} ${x + 30},${y + 24} ${x + 24},${y + 24}" fill="${col}" fill-opacity="0.3" stroke="${col}" stroke-width="1.5"/><circle cx="${x + 27}" cy="${y + 20}" r="5" fill="${col}"/>`;
      case 'garden_monument':
        return `<rect x="${x + 16}" y="${y + 42}" width="22" height="24" rx="3" fill="${col}" fill-opacity="0.22" stroke="${col}" stroke-width="1.5"/><circle cx="${x + 27}" cy="${y + 32}" r="11" fill="${col}" fill-opacity="0.25" stroke="${col}" stroke-width="1.3"/>`;
      case 'villa':
        return `<polygon points="${x + 8},${y + 40} ${x + 28},${y + 24} ${x + 48},${y + 40}" fill="${col}" fill-opacity="0.32" stroke="${col}" stroke-width="1.5"/><rect x="${x + 12}" y="${y + 40}" width="32" height="26" fill="${col}" fill-opacity="0.18" stroke="${col}" stroke-width="1.5"/>`;
      default:
        return `<polygon points="${x + 12},${y + 44} ${x + 27},${y + 28} ${x + 42},${y + 44}" fill="${col}" fill-opacity="0.28" stroke="${col}" stroke-width="1.5"/><rect x="${x + 15}" y="${y + 44}" width="24" height="22" fill="${col}" fill-opacity="0.16" stroke="${col}" stroke-width="1.4"/>`;
    }
  };

  const plotsSVG = slice.map((p, idx) => {
    const colIdx = idx % cols;
    const rowIdx = Math.floor(idx / cols);
    const x = 12 + colIdx * cellW;
    const y = 26 + rowIdx * cellH;
    const axes = Array.isArray(p.axes) ? p.axes : [p.axis_horizon || 0, p.axis_venture || 0, p.axis_devotion || 0, p.axis_purpose || 0];
    const pal = computeTypologyPalette(axes);
    const strokeCol = darkMode ? (p.color_hex_dark || pal.dark_primary) : (p.color_hex_light || pal.light_primary);
    const petals = Math.max(4, Math.min(10, 4 + Math.round(((Number(axes[2] || 0) + 100) / 200) * 6)));
    const fCx = x + 94;
    const fCy = y + 44;
    let flower = `<circle cx="${fCx}" cy="${fCy}" r="18" fill="none" stroke="${strokeCol}" stroke-width="1" ${Number(axes[0] || 0) >= 0 ? 'stroke-dasharray="3 2"' : ''} opacity="0.6"/>`;
    for (let k = 0; k < petals; k++) {
      const ang = (k * 2 * Math.PI) / petals;
      const px = fCx + Math.cos(ang) * 9.5;
      const py = fCy + Math.sin(ang) * 9.5;
      flower += `<circle cx="${px.toFixed(1)}" cy="${py.toFixed(1)}" r="4.2" fill="${strokeCol}" fill-opacity="0.35" stroke="${strokeCol}" stroke-width="1"/>`;
    }
    flower += `<circle cx="${fCx}" cy="${fCy}" r="3.2" fill="${strokeCol}"/>`;
    const shortName = String(p.full_name || 'Life').slice(0, 16);
    const label = `${p.archetype_code || archetypeCodeForAxes(axes)} · ${p.birth_country_iso3 || ''} ${formatAge(p.age_years || 0, opts.lang || 'en')}`;
    return `
      <g class="${TW.villagePlot}" data-village-id="${esc(p.id)}" role="button" tabindex="0" aria-label="${esc(p.full_name || p.id)} · ${esc(label)}">
        <rect x="${x}" y="${y}" width="${cellW - 8}" height="${cellH - 10}" rx="8" fill="${eraSky(p.era_band)}" stroke="${strokeCol}" stroke-opacity="0.45" stroke-width="1.2"/>
        ${dwellingGlyph(p.dwelling_style, x, y, strokeCol)}
        ${flower}
        <text aria-hidden="true" x="${x + 8}" y="${y + 82}" fill="var(--text)" font-size="10.5" font-weight="600">${esc(shortName)}</text>
        <text aria-hidden="true" x="${x + 8}" y="${y + 95}" fill="var(--muted)" font-size="9">${esc(label)}</text>
      </g>`;
  }).join('');

  return `
    <div class="${TW.villageDioramaWrap}">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${TW.cardTitle}">${esc(ru ? 'Деревня прошлых жизней' : 'Village of Past Lives')}</strong>
        <span class="${pillClass({ tone: 'accent' })}">${esc(ru ? `Квартал ${page + 1}/${totalPages} · Всего ${totalCount}` : `District ${page + 1}/${totalPages} · ${totalCount} lives`)}</span>
      </div>
      <svg viewBox="0 0 ${w} ${h}" class="${TW.villageSvg}" role="group" aria-label="${esc(ru ? 'Диорама деревни прошлых жизней' : 'Village of Past Lives Diorama')}">
        <rect x="0" y="0" width="${w}" height="${h}" rx="10" fill="var(--canvas)" />
        ${plotsSVG}
      </svg>
    </div>`;
}

// 15. Printable Multi-Page PDF Life Album HTML Builder (Zero External Dependencies, @media print)
export function buildPrintableLifeAlbumHTML(album: LifeAlbumData | null | undefined, lang = 'en'): string {
  const a: LifeAlbumData = album || {};
  const ru = lang === 'ru';
  const typ = a.typology || {};
  const axes = Array.isArray(typ.axes) ? typ.axes : [0, 0, 0, 0];
  const aspAxes = typ.aspiration && Array.isArray(typ.aspiration.axes) ? typ.aspiration.axes : null;
  const flowerSVG = buildTypologyEmblemSVG(axes, aspAxes, false);
  const axisRows = Array.isArray(typ.axis_rows) ? typ.axis_rows : [];
  const chapters = Array.isArray(a.chapters) ? a.chapters : [];
  const curves = Array.isArray(a.curves) ? a.curves : [];
  const migISOs = Array.isArray(a.migration_isos) ? a.migration_isos : [];
  const famNodes = Array.isArray(a.family_nodes) ? a.family_nodes : [];
  const farewells = Array.isArray(a.farewells) ? a.farewells : [];

  // Build crisp inline annual Net Worth & Survival SVG for print.
  const cw = 620;
  const ch = 160;
  const minNW = Math.min(0, ...curves.map((c) => Number(c.net_worth_usd || 0)));
  const maxNW = Math.max(1000, ...curves.map((c) => Number(c.net_worth_usd || 0)));
  const cx = (i: number): number => (curves.length <= 1 ? 310 : 40 + (i / (curves.length - 1)) * 550);
  const cyNW = (v: number | undefined): number => 136 - ((Number(v || 0) - minNW) / (maxNW - minNW)) * 116;
  const cySurv = (s: number | undefined): number => 136 - Math.max(0, Math.min(1, Number(s || 0))) * 116;
  const nwPoly = curves.map((c, i) => `${cx(i).toFixed(1)},${cyNW(c.net_worth_usd).toFixed(1)}`).join(' ');
  const svPoly = curves.map((c, i) => `${cx(i).toFixed(1)},${cySurv(c.survival_prob).toFixed(1)}`).join(' ');

  return `<!DOCTYPE html>
<html lang="${ru ? 'ru' : 'en'}">
<head>
<meta charset="UTF-8">
<title>${esc(a.title || a.full_name || 'Birthseed Life Album')}</title>
<style>
  @page { size: A4; margin: 16mm; }
  body { font-family: Georgia, "Times New Roman", serif; color: rgb(20, 20, 19); background: rgb(255, 255, 255); margin: 0; line-height: 1.5; }
  .page { page-break-after: always; padding: 8px 0; }
  .page:last-child { page-break-after: auto; }
  .cover { text-align: center; padding: 36px 20px; border: 2px solid rgb(203, 213, 225); border-radius: 12px; }
  .cover-flower { width: 170px; height: 170px; margin: 16px auto; }
  .eyebrow { font-family: system-ui, sans-serif; font-size: 11px; letter-spacing: 2px; text-transform: uppercase; color: rgb(74, 73, 68); }
  h1 { font-size: 32px; margin: 10px 0 6px; }
  h2 { font-size: 18px; border-bottom: 1px solid rgb(203, 213, 225); padding-bottom: 4px; margin-top: 18px; font-family: system-ui, sans-serif; }
  .meta { color: rgb(74, 73, 68); font-size: 14px; }
  .album-arch { font-family: system-ui, sans-serif; font-weight: 700; font-size: 18px; }
  .album-desc { max-width: 480px; margin: 8px auto; }
  .album-asp { font-style: italic; color: rgb(51, 65, 85); }
  .album-meta-top { margin-top: 18px; }
  .album-svg { width: 100%; height: auto; margin-top: 12px; border: 1px solid rgb(226, 232, 240); border-radius: 8px; }
  .axis-table, .fam-table { width: 100%; border-collapse: collapse; margin-top: 12px; font-family: system-ui, sans-serif; font-size: 13px; }
  .axis-table th, .axis-table td, .fam-table th, .fam-table td { border-bottom: 1px solid rgb(226, 232, 240); padding: 6px 8px; text-align: left; }
  .bar { height: 8px; background: rgb(226, 232, 240); border-radius: 4px; overflow: hidden; }
  .bar > i { display: block; height: 100%; background: rgb(27, 94, 60); }
  .chapter { margin-bottom: 14px; }
  .chapter h3 { font-size: 15px; margin: 8px 0 4px; }
  .pills { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; }
  .pill { font-family: system-ui, sans-serif; font-size: 12px; padding: 3px 9px; border: 1px solid rgb(148, 163, 184); border-radius: 999px; }
</style>
</head>
<body>
  <section class="page cover">
    <div class="eyebrow">BIRTHSEED · ${esc(ru ? 'АЛЬБОМ ЖИЗНИ' : 'LIFE ALBUM')}</div>
    <h1>${esc(a.full_name || 'Birthseed')}</h1>
    <div class="meta">${esc(a.lifespan_text || '')} · ${esc(a.birth_place || '')} → ${esc(a.current_place || '')}</div>
    <div class="cover-flower">${flowerSVG}</div>
    <div class="album-arch">${esc(typ.archetype_code || '')} · ${esc(typ.archetype_name || '')}</div>
    <p class="meta album-desc">${esc(typ.archetype_desc || '')}</p>
    ${typ.aspiration ? `<p class="album-asp">${esc(typ.aspiration.delta_narrative || '')}</p>` : ''}
    <div class="meta album-meta-top">${esc(ru ? 'Капитал' : 'Net Worth')}: <strong>${esc(a.net_worth_text || '—')}</strong> · ${esc(ru ? 'Поколение' : 'Generation')} ${a.dynasty_generation || 1}${a.career_text ? ` · ${esc(a.career_text)}` : ''}</div>
    <table class="axis-table">
      <thead><tr><th>${esc(ru ? 'Ось' : 'Axis')}</th><th>${esc(ru ? 'Полюса' : 'Poles')}</th><th>${esc(ru ? 'Значение' : 'Score')}</th></tr></thead>
      <tbody>${axisRows.map((r) => `<tr><td><strong>${esc(r.name)}</strong></td><td>${esc(r.neg_label)} ↔ ${esc(r.pos_label)}</td><td>${Number(r.value) >= 0 ? '+' : ''}${r.value} · ${esc(r.pole_code)}</td></tr>`).join('')}</tbody>
    </table>
  </section>

  <section class="page">
    <h2>${esc(ru ? 'Главы биографии' : 'Memoir Chapters')}</h2>
    ${chapters.map((ch) => `<div class="chapter"><h3>${esc(ru ? 'Глава' : 'Chapter')} ${ch.number}: ${esc(ch.title)} <span class="meta">· ${esc(ch.years)}${ch.city ? ' · ' + esc(ch.city) : ''}</span></h3>${(ch.paragraphs || []).map((p) => `<p>${esc(p)}</p>`).join('')}</div>`).join('') || `<p class="meta">${esc(ru ? 'Хроника ещё только начинается.' : 'The chronicle is just beginning.')}</p>`}
  </section>

  <section class="page">
    <h2>${esc(ru ? 'Миграция, капитал и кривая дожития' : 'World Migration, Wealth & Survival Curves')}</h2>
    <div class="pills">${migISOs.map((iso) => `<span class="pill">${esc(iso)}</span>`).join('')}</div>
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${cw} ${ch}" class="album-svg">
      <line x1="40" y1="136" x2="590" y2="136" stroke="rgb(148,163,184)" />
      ${nwPoly ? `<polyline fill="none" stroke="rgb(27,94,60)" stroke-width="2.4" points="${nwPoly}" />` : ''}
      ${svPoly ? `<polyline fill="none" stroke="rgb(15,92,140)" stroke-width="1.8" stroke-dasharray="4 3" points="${svPoly}" />` : ''}
      <text x="44" y="18" font-size="11" fill="rgb(27,94,60)" font-family="system-ui">${esc(ru ? 'Капитал (USD)' : 'Net Worth (USD)')}</text>
      <text x="210" y="18" font-size="11" fill="rgb(15,92,140)" font-family="system-ui">${esc(ru ? 'Кривая дожития S(возраст)' : 'Survival Curve S(age)')}</text>
    </svg>
    <h2>${esc(ru ? 'Семейное древо и прощания' : 'Family Tree & Farewells')}</h2>
    <table class="fam-table">
      <thead><tr><th>${esc(ru ? 'Имя' : 'Name')}</th><th>${esc(ru ? 'Связь' : 'Relation')}</th><th>${esc(ru ? 'Возраст' : 'Age')}</th><th>${esc(ru ? 'Архетип' : 'Archetype')}</th></tr></thead>
      <tbody>${famNodes.slice(0, 24).map((n) => `<tr><td>${esc(n.Name || n.name)}</td><td>${esc(n.RelationText || n.relation_text || n.Relation || n.relation)}</td><td>${n.AgeYears ?? n.age_years ?? 0}</td><td>${esc(n.TypologyArchetype || n.typology_archetype || '—')}</td></tr>`).join('')}</tbody>
    </table>
    ${farewells.length ? `<h2>${esc(ru ? 'Прощальные слова' : 'Farewells')}</h2><ul>${farewells.map((f) => `<li>${esc(f)}</li>`).join('')}</ul>` : ''}
  </section>
</body>
</html>`;
}
