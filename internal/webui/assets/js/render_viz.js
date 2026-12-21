/* Offline Fluid SVG Visualizations with Strict Fixed Gutters & Zero Overlaps (v2.7.0) */

import { esc, formatMoney } from './format.js';
import { t, formatCompactMoney } from './i18n_ui.js';

const CHART_COLORS = [
  'var(--chart-1)',
  'var(--chart-2)',
  'var(--chart-3)',
  'var(--chart-4)',
  'var(--chart-5)',
  'var(--chart-6)',
  'var(--muted)',
  'var(--accent)',
];

// 1. Compact Left-Rail Sparkline (strictly 80px tall, aspect-preserving coordinates, never stretched)
export function buildCompactSparklineSVG(pts) {
  if (!pts || !pts.length) {
    return `<div class="muted small-note">${esc(t('story.no_chapters'))}</div>`;
  }
  const w = 260;
  const h = 76;
  const padX = 8;
  const padY = 8;
  const xs = (i) => (pts.length === 1 ? w / 2 : padX + (i / (pts.length - 1)) * (w - padX * 2));
  const nwVals = pts.map((p) => Number(p.nw || 0));
  const minNW = Math.min(...nwVals);
  const maxNW = Math.max(...nwVals, minNW + 1);
  const yNW = (v) => h - padY - ((v - minNW) / (maxNW - minNW)) * (h - padY * 2);
  const yPct = (v) => h - padY - (Math.max(0, Math.min(100, Number(v || 0))) / 100) * (h - padY * 2);
  const poly = (fn) => pts.map((p, i) => `${xs(i).toFixed(1)},${fn(p).toFixed(1)}`).join(' ');
  const last = pts[pts.length - 1];
  const lastX = xs(pts.length - 1).toFixed(1);

  const lines = pts.length === 1
    ? `<line x1="${padX}" y1="${yNW(last.nw).toFixed(1)}" x2="${w - padX}" y2="${yNW(last.nw).toFixed(1)}" stroke="var(--positive)" stroke-width="2" />
       <line x1="${padX}" y1="${yPct(last.hp).toFixed(1)}" x2="${w - padX}" y2="${yPct(last.hp).toFixed(1)}" stroke="var(--accent)" stroke-width="1.5" />`
    : `<polyline fill="none" stroke="var(--positive)" stroke-width="2" stroke-linejoin="round" points="${poly((p) => yNW(p.nw))}" />
       <polyline fill="none" stroke="var(--accent)" stroke-width="1.5" stroke-linejoin="round" points="${poly((p) => yPct(p.hp))}" />
       <polyline fill="none" stroke="var(--warning)" stroke-width="1.4" stroke-dasharray="3,2" points="${poly((p) => yPct(p.st))}" />`;

  return `
    <svg viewBox="0 0 ${w} ${h}" class="spark-svg" role="img" aria-label="${esc(t('pane.trajectory'))}">
      <line x1="${padX}" y1="${(h / 2).toFixed(1)}" x2="${w - padX}" y2="${(h / 2).toFixed(1)}" stroke="var(--border)" stroke-width="1" stroke-dasharray="3,3" />
      ${lines}
      <circle cx="${lastX}" cy="${yNW(last.nw).toFixed(1)}" r="3" fill="var(--positive)" />
      <circle cx="${lastX}" cy="${yPct(last.hp).toFixed(1)}" r="2.5" fill="var(--accent)" />
    </svg>
    <div class="svg-legend-row">
      <span class="leg-item"><i class="leg-dot" style="background:var(--positive)"></i>${esc(t('top.networth'))}</span>
      <span class="leg-item"><i class="leg-dot" style="background:var(--accent)"></i>${esc(t('top.health'))}</span>
      <span class="leg-item"><i class="leg-dot" style="background:var(--warning)"></i>${esc(t('top.stress'))}</span>
    </div>`;
}

// 2. Full Interactive Multi-Series Trajectory Chart (for Money -> Balance Sheet & History)
export function buildFullTrajectorySVG(pts, rangeMonths = 60) {
  const sliced = (pts || []).slice(-Math.max(12, rangeMonths));
  if (sliced.length < 2) {
    return `<div class="muted small-note">${esc(t('story.no_chapters'))}</div>`;
  }
  const w = 640;
  const h = 190;
  const leftG = 64;
  const rightG = 16;
  const topG = 14;
  const botG = 28;
  const plotW = w - leftG - rightG;
  const plotH = h - topG - botG;

  const vals = sliced.map((p) => Number(p.nw || 0) / 100);
  const minV = Math.min(...vals, 0);
  const maxV = Math.max(...vals, minV + 1000);
  const xs = (i) => leftG + (i / (sliced.length - 1)) * plotW;
  const ys = (v) => topG + plotH - ((v - minV) / (maxV - minV)) * plotH;
  const yPct = (v) => topG + plotH - (Math.max(0, Math.min(100, Number(v || 0))) / 100) * plotH;

  const fmtAxis = (n) => {
    const abs = Math.abs(n);
    const s = n < 0 ? '-' : '';
    if (abs >= 1e6) return `${s}$${(abs / 1e6).toFixed(1)}M`;
    if (abs >= 1e3) return `${s}$${Math.round(abs / 1e3)}k`;
    return `${s}$${Math.round(abs)}`;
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
  const hpPts = sliced.map((p, i) => `${xs(i).toFixed(1)},${yPct(p.hp).toFixed(1)}`).join(' ');
  const stPts = sliced.map((p, i) => `${xs(i).toFixed(1)},${yPct(p.st).toFixed(1)}`).join(' ');

  return `
    <div class="viz-box">
      <svg viewBox="0 0 ${w} ${h}" class="viz-svg-full" role="img" aria-label="${esc(t('money.traj_title'))}">
        ${gridLines}
        ${xLabels}
        <polygon points="${areaPts}" fill="var(--positive)" opacity="0.12" />
        <polyline fill="none" stroke="var(--positive)" stroke-width="2.2" stroke-linejoin="round" points="${nwPts}" />
        <polyline fill="none" stroke="var(--accent)" stroke-width="1.6" stroke-linejoin="round" points="${hpPts}" />
        <polyline fill="none" stroke="var(--warning)" stroke-width="1.5" stroke-dasharray="4,3" points="${stPts}" />
      </svg>
      <div class="svg-legend-row">
        <span class="leg-item"><i class="leg-dot" style="background:var(--positive)"></i>${esc(t('top.networth'))}</span>
        <span class="leg-item"><i class="leg-dot" style="background:var(--accent)"></i>${esc(t('top.health'))} (0–100)</span>
        <span class="leg-item"><i class="leg-dot" style="background:var(--warning)"></i>${esc(t('top.stress'))} (0–100)</span>
      </div>
    </div>`;
}

// 3. Cashflow Waterfall SVG (horizontal stacked bars with clean fixed label gutter — zero text collision)
export function buildCashflowWaterfallSVG(cfMeta, cfItems) {
  const sumGroup = (g) => (cfItems || []).filter((i) => i.group === g).reduce((acc, i) => acc + Math.max(0, Number(i.amount && i.amount.minor_units || 0)), 0);
  const activeIn = sumGroup('active_income');
  const passiveIn = sumGroup('passive_income');
  const taxOut = sumGroup('tax_and_statutory');
  const livOut = sumGroup('housing_and_living');
  const debtOut = sumGroup('debt_service');
  const gross = Math.max(1, activeIn + passiveIn);
  const net = (activeIn + passiveIn) - (taxOut + livOut + debtOut);

  const rows = [
    { label: t('money.inflow'), val: activeIn + passiveIn, color: 'var(--positive)', disp: formatMoney(cfMeta.total_income) },
    { label: t('money.tax_due'), val: taxOut, color: 'var(--warning)', disp: `-${formatCompactMoney({ minor_units: String(taxOut), symbol: (cfMeta.total_income && cfMeta.total_income.symbol) || '$' })}` },
    { label: t('sub.housing'), val: livOut, color: 'var(--chart-4)', disp: `-${formatCompactMoney({ minor_units: String(livOut), symbol: (cfMeta.total_income && cfMeta.total_income.symbol) || '$' })}` },
    { label: t('money.debt'), val: debtOut, color: 'var(--negative)', disp: `-${formatCompactMoney({ minor_units: String(debtOut), symbol: (cfMeta.total_income && cfMeta.total_income.symbol) || '$' })}` },
    { label: t('money.net'), val: Math.abs(net), color: net >= 0 ? 'var(--accent)' : 'var(--negative)', disp: formatMoney(cfMeta.net_monthly) },
  ];

  const maxV = Math.max(gross, ...rows.map((r) => r.val), 1);
  return `
    <div class="waterfall-list" role="img" aria-label="${esc(t('money.waterfall'))}">
      ${rows.map((r) => {
        const pct = Math.max(2, Math.min(100, (r.val / maxV) * 100));
        return `
          <div class="wf-row">
            <span class="wf-lbl">${esc(r.label)}</span>
            <div class="wf-track"><div class="wf-bar" style="width:${pct.toFixed(1)}%;background:${r.color}"></div></div>
            <span class="wf-val">${esc(r.disp)}</span>
          </div>`;
      }).join('')}
    </div>`;
}

// 4. Multi-Asset Allocation Donut SVG + HTML Legend Grid (zero overlapping callout labels)
export function buildBalanceSheetDonutSVG(buckets, totalAssetsMoney) {
  const nonZero = (buckets || []).filter((b) => Number(b.pct || 0) > 0);
  const r = 58;
  const c = 2 * Math.PI * r;
  let offset = 0;

  const segs = nonZero.length
    ? nonZero.map((b, idx) => {
        const frac = Math.max(0, Math.min(1, Number(b.pct || 0) / 100));
        const dash = frac * c;
        const col = CHART_COLORS[idx % CHART_COLORS.length];
        const seg = `<circle cx="80" cy="80" r="${r}" fill="none" stroke="${col}" stroke-width="20" stroke-dasharray="${dash.toFixed(2)} ${(c - dash).toFixed(2)}" stroke-dashoffset="${(-offset).toFixed(2)}" transform="rotate(-90 80 80)" />`;
        offset += dash;
        return seg;
      }).join('')
    : `<circle cx="80" cy="80" r="${r}" fill="none" stroke="var(--border)" stroke-width="20" />`;

  const legend = (buckets || []).map((b, idx) => {
    const col = CHART_COLORS[idx % CHART_COLORS.length];
    return `
      <div class="donut-leg-item">
        <span class="leg-item"><i class="leg-dot" style="background:${col}"></i>${esc(b.label)}</span>
        <span class="num bold">${esc(formatCompactMoney(b.amount))} <span class="muted">(${Number(b.pct || 0).toFixed(1)}%)</span></span>
      </div>`;
  }).join('');

  return `
    <div class="donut-layout">
      <div class="donut-svg-box">
        <svg viewBox="0 0 160 160" class="donut-svg" role="img" aria-label="${esc(t('money.balance_title'))}">
          ${segs}
          <text x="80" y="75" text-anchor="middle" fill="var(--muted)" font-size="10">${esc(t('money.total_assets'))}</text>
          <text x="80" y="94" text-anchor="middle" fill="var(--text)" font-size="14" font-weight="700">${esc(formatCompactMoney(totalAssetsMoney))}</text>
        </svg>
      </div>
      <div class="donut-legend">${legend}</div>
    </div>`;
}

// 5. Offline 186-Country Interactive Vector World Map SVG (Hub clusters + continent silhouettes, zero colliding labels)
const HUB_COORDS = {
  USA: [-98, 39], CAN: [-106, 56], MEX: [-102, 23], BRA: [-52, -14], ARG: [-64, -34], COL: [-74, 4], CHL: [-71, -33],
  GBR: [-2, 54], FRA: [2, 46], DEU: [10, 51], CHE: [8, 47], ESP: [-4, 40], ITA: [12, 42], NLD: [5, 52], SWE: [16, 62],
  POL: [19, 52], RUS: [62, 59], UKR: [31, 49], TUR: [35, 39], ARE: [54, 24], SAU: [45, 24], ISR: [35, 31], EGY: [30, 26],
  NGA: [8, 9], ZAF: [25, -29], KEN: [38, 1], MAR: [-7, 32], IND: [79, 21], CHN: [104, 35], JPN: [138, 36], KOR: [128, 36],
  SGP: [104, 1], IDN: [117, -2], VNM: [106, 16], THA: [101, 15], AUS: [134, -25], NZL: [173, -41],
};

export function buildWorldMapSVG(countries, overlay = 'gdp', selectedISO3 = '') {
  const w = 720;
  const h = 320;
  const projX = (lon) => ((lon + 180) / 360) * (w - 24) + 12;
  const projY = (lat) => ((90 - lat) / 180) * (h - 24) + 12;

  const colorFor = (c) => {
    if (overlay === 'inflation') {
      const v = Number(c.inflation || 0) * 100;
      return v <= 3 ? 'var(--positive)' : v <= 8 ? 'var(--warning)' : 'var(--negative)';
    }
    if (overlay === 'stability') {
      const v = Number(c.stability || 50);
      return v >= 70 ? 'var(--positive)' : v >= 45 ? 'var(--warning)' : 'var(--negative)';
    }
    if (overlay === 'rate') {
      const v = Number(c.policy_rate || 0) * 100;
      return v <= 3 ? 'var(--accent)' : v <= 7 ? 'var(--positive)' : 'var(--warning)';
    }
    const g = Number(c.gdp_growth || 0) * 100;
    return g >= 2.5 ? 'var(--positive)' : g >= 0.5 ? 'var(--accent)' : g >= 0 ? 'var(--warning)' : 'var(--negative)';
  };

  // Simplified clean offline continent polygons (equirectangular schematic)
  const continents = `
    <path d="M40,55 L175,45 L215,90 L185,145 L130,155 L95,120 L55,95 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>
    <path d="M180,165 L235,175 L258,225 L220,290 L195,285 L175,215 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>
    <path d="M325,52 L425,45 L435,105 L360,118 L320,98 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>
    <path d="M330,126 L418,128 L442,185 L402,262 L355,258 L318,175 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>
    <path d="M430,45 L645,52 L658,145 L585,190 L495,180 L435,130 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>
    <path d="M578,215 L660,218 L668,268 L588,272 Z" fill="var(--surface-2)" stroke="var(--border)" stroke-width="1"/>`;

  const dots = (countries || []).map((c, idx) => {
    const coord = HUB_COORDS[c.iso3];
    // Deterministic fallback spread for extended countries without losing overlap clarity
    const lon = coord ? coord[0] : (((idx * 47) % 320) - 160);
    const lat = coord ? coord[1] : ((((idx * 29) % 110) - 45));
    const cx = projX(lon);
    const cy = projY(lat);
    const isSel = c.iso3 === selectedISO3;
    const isHub = Boolean(coord);
    const r = isSel ? 7 : isHub ? 4.8 : 2.6;
    const col = colorFor(c);
    return `
      <g class="map-pin" data-map-iso="${esc(c.iso3)}" role="button" tabindex="0" aria-label="${esc(c.name)} (${esc(c.iso3)})">
        <circle cx="${cx.toFixed(1)}" cy="${cy.toFixed(1)}" r="${r}" fill="${col}" stroke="${isSel ? 'var(--text)' : 'var(--canvas)'}" stroke-width="${isSel ? 2 : 1}" opacity="${isHub || isSel ? '0.95' : '0.55'}">
          <title>${esc(c.name)} (${esc(c.iso3)}) · GDP ${(Number(c.gdp_growth || 0) * 100).toFixed(1)}% · CPI ${(Number(c.inflation || 0) * 100).toFixed(1)}%</title>
        </circle>
      </g>`;
  }).join('');

  return `
    <div class="viz-box">
      <svg viewBox="0 0 ${w} ${h}" class="viz-svg-map" role="img" aria-label="${esc(t('sub.map'))}">
        <rect x="0" y="0" width="${w}" height="${h}" fill="var(--canvas)" rx="6" />
        <line x1="12" y1="${(h / 2).toFixed(1)}" x2="${w - 12}" y2="${(h / 2).toFixed(1)}" stroke="var(--border)" stroke-dasharray="4,4" opacity="0.5" />
        ${continents}
        ${dots}
      </svg>
      <div class="svg-legend-row">
        <span class="leg-item"><i class="leg-dot" style="background:var(--positive)"></i>Strong / Stable</span>
        <span class="leg-item"><i class="leg-dot" style="background:var(--accent)"></i>Moderate</span>
        <span class="leg-item"><i class="leg-dot" style="background:var(--warning)"></i>Elevated Risk</span>
        <span class="leg-item"><i class="leg-dot" style="background:var(--negative)"></i>Stressed</span>
      </div>
    </div>`;
}

// 6. 5-Tier Generational Family Tree (Fluid HTML Tier Grid + Connector Lines — zero text overlap!)
export function buildFamilyTreeHTML(treeData) {
  const nodes = (treeData && treeData.items) || [];
  if (!nodes.length) {
    return `<p class="muted">No family lineage nodes recorded yet.</p>`;
  }
  const byTier = new Map();
  nodes.forEach((n) => {
    const k = Number(n.tier || 0);
    if (!byTier.has(k)) byTier.set(k, { label: n.tier_label || `Gen ${k}`, list: [] });
    byTier.get(k).list.push(n);
  });
  const sortedTiers = Array.from(byTier.keys()).sort((a, b) => a - b);
  return `
    <div class="ftree-wrap">
      ${sortedTiers.map((k) => {
        const g = byTier.get(k);
        return `
          <div class="ftree-tier">
            <div class="ftree-tier-lbl">${esc(g.label)}</div>
            <div class="ftree-nodes">
              ${g.list.map((n) => `
                <div class="ftree-node ${n.is_active ? 'active' : ''} ${n.alive ? '' : 'deceased'}">
                  <div class="ftree-name">${esc(n.name)}</div>
                  <div class="muted small-note">${esc(n.relation_text || n.relation)} · ${n.age_years || 0}y${n.alive ? '' : ' †'}</div>
                  ${n.occupation ? `<div class="small-note">${esc(n.occupation)}</div>` : ''}
                </div>`).join('')}
            </div>
          </div>`;
      }).join('')}
    </div>`;
}

// 7. Git-Style Timeline Branching DAG SVG + Interactive Cards
export function buildTimelineDAGHTML(timelines, activeId) {
  const list = Array.isArray(timelines) ? timelines : [];
  if (!list.length) return `<p class="muted">No timeline branches recorded.</p>`;
  const rowH = 42;
  const h = Math.max(64, list.length * rowH + 16);
  const svgNodes = list.map((tl, idx) => {
    const y = 24 + idx * rowH;
    const x = tl.parent_id ? 54 : 24;
    const active = tl.id === activeId;
    const branchLine = tl.parent_id
      ? `<path d="M24,24 C24,${y} 38,${y} ${x},${y}" fill="none" stroke="${active ? 'var(--accent)' : 'var(--border-control)'}" stroke-width="2" />`
      : '';
    return `
      ${branchLine}
      <circle cx="${x}" cy="${y}" r="${active ? 7 : 5}" fill="${active ? 'var(--accent)' : 'var(--surface)'}" stroke="${active ? 'var(--text)' : 'var(--accent)'}" stroke-width="2" />
      <text x="${x + 16}" y="${y + 4}" fill="var(--text)" font-size="12" font-weight="${active ? 700 : 500}">${esc(tl.name || tl.id)} · tick ${tl.head_tick || 0}${tl.is_ironman ? ' · Ironman' : ''}</text>`;
  }).join('');

  return `
    <div class="viz-box">
      <svg viewBox="0 0 560 ${h}" class="viz-svg-dag" role="img" aria-label="${esc(t('pane.branches'))}">
        <line x1="24" y1="24" x2="24" y2="${Math.max(24, 24 + (list.length - 1) * rowH)}" stroke="var(--border-control)" stroke-width="2" />
        ${svgNodes}
      </svg>
    </div>`;
}

// 8. FIRE Crossover Curve SVG
export function buildFIRECurveSVG(points, fiNumberMoney) {
  if (!points || points.length < 2) return '';
  const w = 620;
  const h = 175;
  const leftG = 64;
  const rightG = 16;
  const topG = 14;
  const botG = 26;
  const plotW = w - leftG - rightG;
  const plotH = h - topG - botG;

  const fiUSD = Number(fiNumberMoney && fiNumberMoney.minor_units || 0) / 100;
  const vals = points.map((p) => Number(p.net_worth_usd || 0));
  const maxV = Math.max(...vals, fiUSD * 1.15, 10000);
  const xs = (i) => leftG + (i / (points.length - 1)) * plotW;
  const ys = (v) => topG + plotH - (Math.max(0, v) / maxV) * plotH;
  const poly = points.map((p, i) => `${xs(i).toFixed(1)},${ys(Number(p.net_worth_usd || 0)).toFixed(1)}`).join(' ');
  const fiY = ys(fiUSD);

  const fmtAxis = (n) => (n >= 1e6 ? `$${(n / 1e6).toFixed(1)}M` : `$${Math.round(n / 1e3)}k`);
  return `
    <div class="viz-box">
      <svg viewBox="0 0 ${w} ${h}" class="viz-svg-full" role="img" aria-label="FIRE Projection Curve">
        <line x1="${leftG}" y1="${fiY.toFixed(1)}" x2="${w - rightG}" y2="${fiY.toFixed(1)}" stroke="var(--warning)" stroke-width="1.5" stroke-dasharray="5,3" />
        <text x="${leftG - 8}" y="${(fiY + 4).toFixed(1)}" text-anchor="end" fill="var(--warning)" font-size="11">FI ${esc(fmtAxis(fiUSD))}</text>
        <text x="${leftG - 8}" y="${topG + 10}" text-anchor="end" fill="var(--muted)" font-size="11">${esc(fmtAxis(maxV))}</text>
        <text x="${leftG}" y="${h - 6}" fill="var(--muted)" font-size="11">Age ${points[0].age}</text>
        <text x="${w - rightG}" y="${h - 6}" text-anchor="end" fill="var(--muted)" font-size="11">Age ${points[points.length - 1].age}</text>
        <polyline fill="none" stroke="var(--positive)" stroke-width="2.4" stroke-linejoin="round" points="${poly}" />
      </svg>
    </div>`;
}
