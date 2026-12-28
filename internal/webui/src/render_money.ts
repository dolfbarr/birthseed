/* Money Workspace Renderers: Unified Horizon Controls, Cashflow Sankey, FIRE Calculator Modal, Tax Drawer, Balance & Credit Gating, Retail Banking & Display-First Bonds/CDs */

import { $, state } from './state.js';
import {
  displayMajorToNativeMinor,
  esc,
  formatBigIntMinor,
  formatDisplayAmountMajor,
  formatMoney,
  formatMonths,
  nativeMinorToDisplayMajor,
  renderSkeleton,
  resolveActiveDisplayCurrency,
  safeDisplayBigInt,
} from './format.js';
import { t, icon, humanizeEnum, formatCompactMoney, infoTip, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import {
  card,
  confirmDialog,
  dataTable,
  infoPopover,
  horizonBar,
  kpi,
  kpiStrip,
  kvRow,
  modalFooter,
  emptyState,
  gatedActionButton,
  resolveText,
  submitModalCommand,
  renderPreviewSummaryHTML,
  openAmountPickerModal,
} from './ui_kit.js';
import { ensureDialogHost } from './panels/profile_shared.js';
import {
  RETAIL_FX_CURRENCIES,
  frozenDepositMinor,
  openWithdrawFrozenDepositModal,
} from './panels/v500_modals.js';
import { TW, btnClass, pillClass, cx, type PillTone } from './tw_classes.js';
import {
  buildCashflowSankeySVG,
  buildBalanceSheetDonutSVG,
  buildFullTrajectorySVG,
  buildFIRECurveSVG,
} from './render_viz.js';
import type { ActionPreviewLike, AvailabilityEntryObject, AvailabilityMap, MarketRowDTO } from './types/app.js';
import type {
  ApplyCommandCallback,
  BalanceMeta,
  BondsCDModalOptions,
  CashflowExtraOptions,
  CashflowLineItem,
  CashflowMeta,
  CDQuoteItem,
  CreditModalContext,
  DonutBucket,
  ExtendedMarketItem,
  ExtendedMarketsMeta,
  FIREPlannerMeta,
  FIREPoint,
  GenericDomainView,
  HUDOverviewInput,
  LoanItem,
  LoansMeta,
  RendererBundleLike,
  RendererExtendedState,
  RendererMoneyLike,
  TaxBracketItem,
  TaxMeta,
  TrajectoryMeta,
} from './types/renderers.js';

const rState: RendererExtendedState = state;
let cachedExtCDQuotes: readonly CDQuoteItem[] = [];
let cachedExtCountries: readonly { countryId: number; name: string }[] = [];

function previewSimCommand(type: string, payload: Record<string, unknown>): Promise<ActionPreviewLike | null> {
  return rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type, payload });
}

function formatSettlementApprox(displayMajor: number, fxDisplayPerNative: number, nativeCode: string, ru: boolean): string {
  const approx = Math.round(displayMajorToNativeMinor(displayMajor, fxDisplayPerNative) / 100).toLocaleString('en-US');
  return ru ? `≈ ${approx} ${nativeCode} (расчёт в ${nativeCode})` : `≈ ${approx} ${nativeCode} settlement`;
}

function makeAmountModalHandlers(onApply: ApplyCommandCallback, cmd: string) {
  return {
    onPreview: (payload: Record<string, unknown>) => previewSimCommand(cmd, payload),
    onSubmit: async (
      payload: Record<string, unknown>,
      ctx: { dlg: HTMLDialogElement; errorEl: HTMLElement | null; submitBtn: HTMLButtonElement | null },
    ) => {
      await submitModalCommand(ctx.dlg, onApply, cmd, payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
    },
  };
}

function openPreviewFormModal(opts: {
  id: string;
  title: string;
  submitId: string;
  submitLabel: string;
  cmd: string;
  fieldsHtml: string;
  buildPayload: (body: HTMLElement) => Record<string, unknown>;
  onApply: ApplyCommandCallback;
}): boolean {
  const ru = state.lang === 'ru';
  if (!canMountInteractiveDialog(opts.id)) return false;
  const host = ensureDialogHost(opts.id, opts.title, 'modal-narrow w-(--modal-w-narrow)');
  if (!host) return false;
  const { dlg, body, foot } = host;
  const btnsHtml = `
    <button class="${btnClass()}" data-close="${esc(opts.id)}" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
    <button id="${esc(opts.submitId)}" class="${btnClass({ variant: 'primary' })}" type="button">${esc(opts.submitLabel)}</button>`;
  body.innerHTML = `
    <div id="${esc(opts.id)}-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    ${opts.fieldsHtml}
    <div id="${esc(opts.id)}-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</div>
    ${foot ? '' : modalFooter(btnsHtml, '')}`;
  if (foot) {
    foot.classList.remove('hidden');
    foot.innerHTML = btnsHtml;
  }
  const footScope = foot || body;
  const prevEl = body.querySelector<HTMLElement>(`#${opts.id}-preview`);
  const errEl = body.querySelector<HTMLElement>(`#${opts.id}-error`);
  const subBtn = footScope.querySelector<HTMLButtonElement>(`#${opts.submitId}`);
  let seq = 0;
  const refresh = async (): Promise<void> => {
    if (!prevEl) return;
    const mySeq = ++seq;
    try {
      const res = await previewSimCommand(opts.cmd, opts.buildPayload(body));
      if (mySeq !== seq) return;
      prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
    } catch {
      if (mySeq !== seq) return;
      prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
    }
  };
  dlg.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll('select, input').forEach((el) => el.addEventListener('change', () => { void refresh(); }));
  if (subBtn) {
    subBtn.addEventListener('click', async () => {
      await submitModalCommand(dlg, opts.onApply, opts.cmd, opts.buildPayload(body), { errorEl: errEl, submitBtn: subBtn });
    });
  }
  if (!dlg.open) dlg.showModal();
  void refresh();
  return true;
}

function openTaxLossHarvestModal(
  heldMarkets: readonly MarketRowDTO[],
  allMarkets: readonly MarketRowDTO[],
  defaultMarketId: number,
  onApply: ApplyCommandCallback,
): boolean {
  const ru = state.lang === 'ru';
  const heldOpts = heldMarkets.map((mk) => {
    const id = Number(mk.entity_id || 0);
    const label = `${mk.ticker || mk.name || `#${id}`} (${Number(mk.change_1m_pct || 0).toFixed(1)}%)`;
    return `<option value="${esc(String(id))}" ${id === defaultMarketId ? 'selected' : ''}>${esc(label)}</option>`;
  }).join('');
  const swapOpts = [
    `<option value="0">${esc(ru ? 'Без замены (в кэш)' : 'None (hold cash)')}</option>`,
    ...allMarkets.filter((mk) => Number(mk.entity_id || 0) > 0).map((mk) => {
      const id = Number(mk.entity_id || 0);
      return `<option value="${esc(String(id))}">${esc(`${mk.ticker || humanizeEnum(mk.sector_id)} · ${mk.name || ''}`)}</option>`;
    }),
  ].join('');
  return openPreviewFormModal({
    id: 'dlg-tax-harvest',
    title: ru ? 'Фиксация налогового убытка (TLH)' : 'Tax-Loss Harvesting',
    submitId: 'btn-tlh-submit',
    submitLabel: t('money.tax_harvest'),
    cmd: 'modern:cmd:harvest_tax_loss',
    fieldsHtml: `
      <label class="${TW.fieldLabel}" for="tlh-market-sel"><span>${esc(ru ? 'Позиция для фиксации убытка' : 'Position to Harvest')}</span>
        <select id="tlh-market-sel" class="${TW.selectInput}">${heldOpts}</select>
      </label>
      <label class="${TW.fieldLabel}" for="tlh-swap-sel"><span>${esc(ru ? 'Замещающий актив (анти-wash-sale)' : 'Wash-Sale Replacement (Optional)')}</span>
        <select id="tlh-swap-sel" class="${TW.selectInput}">${swapOpts}</select>
      </label>`,
    buildPayload: (body) => {
      const marketSel = body.querySelector<HTMLSelectElement>('#tlh-market-sel');
      const swapSel = body.querySelector<HTMLSelectElement>('#tlh-swap-sel');
      const mid = Number((marketSel && marketSel.value) || defaultMarketId);
      const swapId = Number((swapSel && swapSel.value) || 0);
      return swapId > 0 && swapId !== mid
        ? { market_id: mid, swap_target_market_id: swapId }
        : { market_id: mid };
    },
    onApply,
  });
}

function openRefinanceLoanModal(loanId: number, onApply: ApplyCommandCallback): boolean {
  if (!hasNativeDialogModalSupport('dlg-refinance-loan')) return false;
  const ru = state.lang === 'ru';
  return openPreviewFormModal({
    id: 'dlg-refinance-loan',
    title: ru ? 'Рефинансирование кредита' : 'Refinance Loan',
    submitId: 'btn-refi-submit',
    submitLabel: t('money.refinance'),
    cmd: 'refinance_loan',
    fieldsHtml: `
      <div class="${TW.cardGrid2}">
        <label class="${TW.fieldLabel}" for="refi-rate-type"><span>${esc(ru ? 'Тип ставки' : 'Rate Type')}</span>
          <select id="refi-rate-type" class="${TW.selectInput}">
            <option value="fixed" selected>${esc(ru ? 'Фиксированная' : 'Fixed')}</option>
            <option value="variable">${esc(ru ? 'Плавающая' : 'Variable')}</option>
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="refi-term-months"><span>${esc(ru ? 'Новый срок' : 'New Term')}</span>
          <select id="refi-term-months" class="${TW.selectInput}">
            <option value="180">${esc(ru ? '15 лет (180 мес.)' : '15 Years (180m)')}</option>
            <option value="240" selected>${esc(ru ? '20 лет (240 мес.)' : '20 Years (240m)')}</option>
            <option value="360">${esc(ru ? '30 лет (360 мес.)' : '30 Years (360m)')}</option>
          </select>
        </label>
      </div>`,
    buildPayload: (body) => {
      const rateSel = body.querySelector<HTMLSelectElement>('#refi-rate-type');
      const termSel = body.querySelector<HTMLSelectElement>('#refi-term-months');
      return {
        loan_id: loanId,
        rate_type: (rateSel && rateSel.value) || 'fixed',
        term_months: Number((termSel && termSel.value) || 240),
      };
    },
    onApply,
  });
}

function openAltInvestmentModal(
  kind: 'angel' | 'lp',
  slot: number,
  dealName: string,
  minUsdMinor: number,
  maxUsdMinor: number,
  onApply: ApplyCommandCallback,
): boolean {
  const ru = state.lang === 'ru';
  if (!(minUsdMinor > 0 || maxUsdMinor > 0)) return false;
  if (!canMountInteractiveDialog('dlg-alt-invest')) return false;
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const defaultMinUsd = kind === 'angel' ? 2500000 : 25000000;
  const defaultMaxUsd = kind === 'angel' ? 25000000 : 250000000;
  const minMinor = minUsdMinor > 0 ? minUsdMinor : defaultMinUsd;
  const maxMinor = maxUsdMinor >= minMinor ? maxUsdMinor : Math.max(minMinor * 4, defaultMaxUsd);
  const minDisp = Math.max(1, Math.round(nativeMinorToDisplayMajor(minMinor, ccy.displayPerReserveFx)));
  const maxDisp = Math.max(minDisp, Math.round(nativeMinorToDisplayMajor(maxMinor, ccy.displayPerReserveFx)));
  const span = Math.max(0, maxDisp - minDisp);
  const presets = Array.from(new Set([
    minDisp,
    Math.round(minDisp + span * 0.25),
    Math.round(minDisp + span * 0.5),
    maxDisp,
  ])).filter((v) => v > 0);
  const cmd = kind === 'angel' ? 'invest_angel' : 'commit_lp_fund';
  const fieldKey = kind === 'angel' ? 'ticket_usd' : 'commitment_usd';
  const titleBase = kind === 'angel'
    ? (ru ? 'Ангельская инвестиция' : 'Angel Investment')
    : (ru ? 'Вложение в фонд (LP)' : 'Private Fund Commitment (LP)');
  const opened = openAmountPickerModal({
    id: 'dlg-alt-invest',
    title: dealName ? `${titleBase} · ${dealName}` : titleBase,
    subtitle: ru
      ? `Диапазон: ${formatDisplayAmountMajor(minDisp, ccy, 'ru-RU')} – ${formatDisplayAmountMajor(maxDisp, ccy, 'ru-RU')}`
      : `Range: ${formatDisplayAmountMajor(minDisp, ccy, 'en-US')} – ${formatDisplayAmountMajor(maxDisp, ccy, 'en-US')}`,
    currency: ccy.code,
    settlementCurrency: 'USD',
    fxDisplayPerSettlement: ccy.displayPerReserveFx,
    defaultMajor: minDisp,
    minMajor: minDisp,
    maxMajor: maxDisp,
    stepMajor: Math.max(100, Math.round(minDisp / 10)),
    presets,
    confirmLabel: kind === 'angel' ? (ru ? 'Инвестировать' : 'Commit Capital') : (ru ? 'Подписать LP' : 'Commit LP Capital'),
    buildPayload: (_maj, minorUsd) => ({ offer_slot: slot, [fieldKey]: minorUsd }),
    ...makeAmountModalHandlers(onApply, cmd),
    lang: state.lang,
  });
  return Boolean(opened);
}

function formatKpiMoney(moneyObj: RendererMoneyLike | null | undefined): { value: string; valueTitle: string } {
  const full = formatMoney(moneyObj);
  if (full.length > 11 && moneyObj && typeof moneyObj === 'object') {
    return { value: formatCompactMoney(moneyObj, state.lang), valueTitle: full };
  }
  return { value: full, valueTitle: full };
}

function normalizeHorizonKey(raw: string | undefined): string {
  const s = String(raw || 'month').toLowerCase();
  if (s === 'monthly' || s === '1m' || s === 'month') return 'month';
  if (s === 'annual' || s === '1y' || s === 'year') return 'year';
  if (s === 'ytd') return 'ytd';
  if (s === '5y') return '5y';
  if (s === 'birth' || s === 'life' || s === 'all') return 'birth';
  if (s === 'inheritance') return 'inheritance';
  return 'month';
}

function getAvailabilityMap(extra: CashflowExtraOptions = {}): AvailabilityMap {
  if (extra && extra.actionsAvailability) return extra.actionsAvailability;
  if (rState.actionsAvailability) return rState.actionsAvailability;
  if (state.actionsHubData) return state.actionsHubData as AvailabilityMap;
  const bundleLike = state.bundle as RendererBundleLike | null;
  if (bundleLike && bundleLike.actions) return bundleLike.actions;
  return null;
}

function canMountInteractiveDialog(id: string): boolean {
  if (typeof document === 'undefined') return false;
  if (document.getElementById(id)) return true;
  return typeof globalThis.HTMLDialogElement !== 'undefined';
}

function hasNativeDialogModalSupport(id: string): boolean {
  if (typeof document === 'undefined') return false;
  if (document.getElementById(id)) return true;
  return typeof globalThis.HTMLDialogElement !== 'undefined'
    && typeof globalThis.HTMLDialogElement.prototype?.showModal === 'function';
}

// Display-First Tax & FIRE Calculator Modal (PT-64 / V32-UI-07: single canonical implementation)
export async function openFIRECalculatorModal(
  fireData: GenericDomainView<FIREPlannerMeta, FIREPoint> | null = null,
): Promise<void> {
  const ru = state.lang === 'ru';
  const host = ensureDialogHost(
    'dlg-fire-calculator',
    ru ? 'Калькулятор FIRE и налоговых юрисдикций' : 'Tax & FIRE Calculator',
    '',
  );
  if (!host) return;
  const { dlg, body, foot } = host;

  const renderContent = (data: GenericDomainView<FIREPlannerMeta, FIREPoint> | null | undefined): void => {
    const meta: FIREPlannerMeta = (data && data.meta) || {};
    const items: FIREPoint[] = (data && Array.isArray(data.items)) ? data.items : [];
    const fiPct = meta.fi_progress_pct !== undefined ? `${meta.fi_progress_pct}%` : '0%';
    const fiTarget = formatMoney(meta.fi_number);
    const yearsToFi = meta.years_to_fi !== undefined && meta.years_to_fi !== null ? String(meta.years_to_fi) : '--';
    body.innerHTML = `
      ${kpiStrip([
        kpi({ label: ru ? 'Прогресс к FI' : 'FI Progress', value: fiPct, tone: 'pos' }),
        kpi({ label: ru ? 'Цель FI' : 'FI Target', value: fiTarget, tone: 'accent' }),
        kpi({ label: ru ? 'Лет до FI' : 'Years to FI', value: yearsToFi }),
      ])}
      ${renderFIREPlannerEnhanced(meta, items)}
      ${foot ? '' : modalFooter(`<button class="${btnClass()}" data-close="dlg-fire-calculator" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`, '')}`;
    if (foot) {
      foot.classList.remove('hidden');
      foot.innerHTML = `<span></span><button class="${btnClass()}" data-close="dlg-fire-calculator" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>`;
      foot.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
    }
    body.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  };

  if (!dlg.open) dlg.showModal();
  const cached = fireData || (state.domainViews && state.domainViews.planner_fire as GenericDomainView<FIREPlannerMeta, FIREPoint> | undefined) || null;
  if (cached) {
    renderContent(cached);
    return;
  }

  body.innerHTML = renderSkeleton('kpi-table');
  try {
    const res = await rpc<GenericDomainView<FIREPlannerMeta, FIREPoint>>('query.planner_tax_fire', { lang: state.lang });
    if (state.domainViews) state.domainViews.planner_fire = res as unknown as Record<string, unknown>;
    renderContent(res);
  } catch {
    body.innerHTML = emptyState({
      iconId: 'i-chart',
      title: ru ? 'Данные калькулятора FIRE недоступны' : 'FIRE Calculator Unavailable',
      description: ru ? 'Попробуйте открыть калькулятор позже, когда будут собраны данные о доходах.' : 'Try again once income and balance sheet data are available.',
    });
  }
}

export function renderCashflowAndTaxView(
  wrap: HTMLElement | null | undefined,
  cfData: GenericDomainView<CashflowMeta, CashflowLineItem> | null | undefined,
  taxData: GenericDomainView<TaxMeta, TaxBracketItem> | null | undefined,
  onApply?: ApplyCommandCallback | null,
  extra: CashflowExtraOptions = {},
): void {
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!cfData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m: CashflowMeta = cfData.meta || {};
  const items: CashflowLineItem[] = cfData.items || [];
  const horizons = (m.horizons && typeof m.horizons === 'object') ? m.horizons : null;
  const isHeir = Boolean(m.is_heir);
  const rawPeriod = state.cashflowHorizon || rState.cashflowPeriodMode || 'month';
  let hKey = normalizeHorizonKey(rawPeriod);
  if (hKey === 'inheritance' && !isHeir) hKey = 'birth';
  const hObj = (horizons && horizons[hKey]) || null;

  const hasDebt = m.has_debt !== undefined
    ? Boolean(m.has_debt)
    : (Math.abs(Number(m.total_debt_minor || 0)) > 0 || items.some((i) => i.group === 'debt_service' && Math.abs(Number((i.amount && i.amount.minor_units) || 0)) > 0));

  const runway = Number(m.cash_runway_months ?? m.runway_months ?? -1);
  const runwayTxt = runway < 0 ? t('money.unlimited') : `${Math.round(runway * 10) / 10} ${t('money.months')}`;

  const dispIncome = hObj
    ? hObj.total_income
    : (hKey === 'year' ? (m.annual_income || m.total_income || m.total_inflow) : (hKey === 'ytd' ? (m.ytd_inflow || m.total_income || m.total_inflow) : (m.total_income || m.total_inflow)));
  const dispOutflow = hObj
    ? hObj.total_expenses
    : (hKey === 'year' ? (m.annual_expenses || m.total_expenses || m.total_outflow) : (hKey === 'ytd' ? (m.ytd_outflow || m.total_expenses || m.total_outflow) : (m.total_expenses || m.total_outflow)));
  const dispNet = hObj
    ? hObj.net_surplus
    : (hKey === 'year' ? (m.annual_net || m.net_monthly || m.net_surplus) : (hKey === 'ytd' ? (m.ytd_net || m.net_monthly || m.net_surplus) : (m.net_monthly || m.net_surplus)));
  const savingsRate = hObj && hObj.savings_rate_pct !== undefined
    ? Number(hObj.savings_rate_pct)
    : Number(m.savings_rate_pct || 0);

  const horizonSpecs = [
    { key: 'month', legacy: 'monthly', label: t('money.period_monthly') },
    { key: 'ytd', legacy: 'ytd', label: t('money.period_ytd') },
    { key: 'year', legacy: 'annual', label: t('money.period_annual') },
    { key: '5y', legacy: '5y', label: t('money.period_5y') },
    { key: 'birth', legacy: 'birth', label: t('money.period_birth') },
  ];
  if (isHeir) {
    horizonSpecs.push({ key: 'inheritance', legacy: 'inheritance', label: t('money.period_inheritance') });
  }
  const activeHorizonSpec = horizonSpecs.find((h) => h.key === hKey) || horizonSpecs[0];
  const hTag = activeHorizonSpec.label;

  const lblInflow = `${ru ? 'Доходы' : 'Earned'} (${hTag})`;
  const lblOutflow = `${ru ? 'Расходы' : 'Spent'} (${hTag})`;
  const lblNet = `${ru ? 'Сбережения' : 'Saved'} (${hTag})`;

  const linesFor = (key: string, fallbackGroup: string): CashflowLineItem[] => {
    const hVal = hObj ? hObj[key] : undefined;
    if (Array.isArray(hVal)) return hVal as CashflowLineItem[];
    return items.filter((i) => i.group === fallbackGroup);
  };

  const groupCard = (rows: readonly CashflowLineItem[] | undefined, title: string, iconId = ''): string => {
    if (!rows || !rows.length) return '';
    return `
      <div class="${TW.subCard}">
        <div class="${TW.sectionTitle}">${iconId ? `${icon(iconId, TW.icoXs)} ` : ''}${esc(title)}</div>
        ${rows.map((r) => kvRow({ label: resolveText(r.label, ''), valueHtml: `<span class="${cx(TW.num, TW.bold)}">${esc(formatMoney(r.amount))}</span>` })).join('')}
      </div>`;
  };

  // PT-64 / PT-48: Clean Быт и жильё / Living & Housing category label
  const livingHousingLabel = resolveText(m.housing_and_living_label, t('money.living_housing'));
  const housingLines = hObj && Array.isArray(hObj.housing)
    ? hObj.housing
    : items.filter((i) => (i.group === 'housing' || (i.group === 'housing_and_living' && /rent|mortg|hous|аренд|ипот|жиль/i.test(String(i.key || i.label || '')))));
  const livingLines = hObj && Array.isArray(hObj.living)
    ? hObj.living
    : items.filter((i) => i.group === 'living' || (i.group === 'housing_and_living' && !housingLines.includes(i)));

  const allMarkets = Array.isArray(state.fullMarkets) && state.fullMarkets.length
    ? state.fullMarkets
    : ((state.bundle && state.bundle.markets) || []);
  const heldMarkets = allMarkets.filter((mk) => Number(mk.held_shares || 0) > 0 && Number(mk.entity_id || 0) > 0);
  const harvestTarget = heldMarkets.slice().sort((a, b) => Number(a.change_1m_pct || 0) - Number(b.change_1m_pct || 0))[0] || null;

  let taxDrawerBtnHTML = '';
  let taxDrawerBodyHTML = '';
  if (taxData) {
    const tm: TaxMeta = taxData.meta || {};
    const brackets: TaxBracketItem[] = Array.isArray(taxData.items) ? taxData.items : [];
    const effPit = Number(tm.effective_pit_pct ?? tm.eff_pit_pct ?? 0).toFixed(1);
    const bRows = brackets.map((b) => `
      <tr class="${b.active_slice ? 'selected-row bg-selected-bg text-selected-fg' : ''}">
        <td class="${TW.bold}">#${esc(String(b.bracket || ''))}</td>
        <td>${b.range ? esc(b.range) : `${esc(formatMoney(b.min_local))} – ${b.open_top ? '∞' : esc(formatMoney(b.max_local))}`}</td>
        <td class="${TW.num}">${Number(b.rate_pct || 0).toFixed(1)}%</td>
        <td class="${TW.num}">${esc(formatMoney(b.taxable))}</td>
        <td class="${cx(TW.num, TW.warn)}">${esc(formatMoney(b.tax_due))}</td>
      </tr>`).join('');
    taxDrawerBtnHTML = `
      <button id="btn-tax-drawer-toggle" class="${btnClass()}" type="button" aria-expanded="${state.taxDrawerOpen ? 'true' : 'false'}">
        ${icon('receipt', TW.icoXs)}
        <span>${esc(t('money.tax_details_btn'))} (${effPit}%)</span>
        ${icon('chevron-down', TW.icoXs)}
      </button>`;
    const taxTableHTML = dataTable({
      columns: [
        { label: t('money.bracket') },
        { label: t('money.range') },
        { label: t('money.rate'), num: true },
        { label: t('money.taxable'), num: true },
        { label: t('money.tax_due'), num: true },
      ],
      rowsHtml: bRows,
      emptyHtml: emptyState({
        iconId: 'i-receipt',
        title: ru ? 'Налоговые ступени отсутствуют' : 'No Tax Brackets Applicable',
        description: ru ? 'В текущей юрисдикции действует нулевая или единая ставка НДФЛ.' : 'Zero or flat personal income tax applies in this jurisdiction.',
      }),
    });
    taxDrawerBodyHTML = `
      <div id="tax-details-drawer" class="${cx(TW.taxDrawerWell, !state.taxDrawerOpen && 'hidden')}">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${esc(t('money.tax_title'))}${tm.country_name || tm.country_iso3 ? ` · ${esc(resolveText(tm.country_name, '') || localizeCountryISO(tm.country_iso3, '', state.lang))}` : ''}</strong>
          <span class="${pillClass({ tone: 'accent' })}">${esc(resolveText(tm.tax_regime_text || humanizeEnum(tm.tax_regime || tm.regime), ''))}</span>
        </div>
        ${kpiStrip([
          kpi({ label: t('money.eff_pit'), value: `${effPit}%`, tone: 'warn' }),
          kpi({ label: t('money.cap_gains'), value: `${Number(tm.cap_gains_rate_pct ?? tm.cgt_pct ?? 0).toFixed(1)}%` }),
          kpi({ label: t('money.ytd_pnl'), value: formatMoney(tm.ytd_realized_pnl) }),
          kpi({ label: t('money.loss_cf'), value: formatMoney(tm.loss_carryforward), tone: 'accent' }),
        ], { cols: 4 })}
        ${taxTableHTML}
        ${harvestTarget ? `<div class="${TW.actionRow}">
          <button class="${btnClass()}" data-money-act="harvest_tax_loss" data-market-id="${esc(String(harvestTarget.entity_id))}" title="${esc(harvestTarget.ticker || harvestTarget.name)}" type="button">${esc(t('money.tax_harvest'))}</button>
        </div>` : ''}
      </div>`;
  }

  const bankingTier = m.banking_tier || 'formal_bank';
  const tierLabel = resolveText(
    m.banking_tier_label,
    bankingTier === 'unbanked'
      ? (ru ? 'Без банка' : 'Unbanked')
      : (bankingTier === 'mobile_money' ? (ru ? 'Мобильный кошелёк' : 'Mobile Money') : (ru ? 'Банковский счёт' : 'Formal Bank')),
  );
  const rawRail = String(m.payment_rail_label || m.payment_rail_tag || '').trim();
  const railLbl = rawRail && rawRail.toLowerCase() !== 'standard' ? rawRail.toUpperCase() : '';
  const railTag = railLbl ? ` · ${railLbl}` : '';
  const netMinorNum = Number((dispNet && ((dispNet.display && dispNet.display.minor_units) || dispNet.minor_units)) || 0);
  const netCls = netMinorNum >= 0 ? 'pos' : 'neg';
  const bankBadgeCls: PillTone = bankingTier === 'unbanked' ? 'warn' : 'pos';

  /*! SYS-01 / PT-20: Unified ui_kit.horizonBar (emits data-cf-period="<key>" buttons) */
  const horizonHTML = horizonBar(hKey, horizonSpecs, {
    dataAttr: 'data-cf-period',
    className: 'horizon-seg',
    ariaLabel: ru ? 'Период отчёта' : 'Reporting Horizon',
  });

  wrap.innerHTML = `
    <div class="${TW.sectionHeaderRow}">
      ${horizonHTML}
      <div class="${TW.footerBtnGroup}">
        <button id="btn-open-fire-calc" class="${btnClass()}" type="button">${icon('chart', TW.icoXs)} ${esc(ru ? 'Калькулятор FIRE' : 'Tax & FIRE')}</button>
        <span class="${pillClass({ tone: bankBadgeCls })}" data-testid="banking-tier-badge"><span class="${bankingTier === 'unbanked' ? TW.statusDotWarn : TW.statusDotPos}"></span>${esc(tierLabel + railTag)}</span>
      </div>
    </div>
    ${kpiStrip([
      kpi({ label: lblInflow, ...formatKpiMoney(dispIncome), sub: `${t('money.fi_cov')} ${Number(m.passive_coverage_pct || 0).toFixed(1)}%`, subTipHtml: infoTip('tip.fi'), tone: 'pos' }),
      kpi({
        label: lblOutflow,
        ...formatKpiMoney(dispOutflow),
        sub: hasDebt ? `${t('money.dti')} ${Number(m.dti_pct || 0).toFixed(1)}%` : livingHousingLabel,
        subTipHtml: hasDebt ? infoTip('tip.dti') : '',
        tone: 'neg',
      }),
      kpi({ label: lblNet, ...formatKpiMoney(dispNet), sub: `${t('money.savings_rate')} ${savingsRate.toFixed(1)}%`, tone: netCls }),
      kpi({ label: t('money.runway'), value: runwayTxt, sub: tierLabel, isText: true }),
    ], { cols: 4 })}
    <div class="card" id="cashflow-sankey-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${esc(t('money.sankey_title'))}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(hTag)}${hObj && hObj.months ? ` · ${hObj.months} ${esc(t('money.months'))}` : ''}</div>
        </div>
        ${taxDrawerBtnHTML}
      </div>
      ${buildCashflowSankeySVG(m, items, hKey)}
      ${taxDrawerBodyHTML}
    </div>
    <div class="${TW.cardGrid2}">
      ${groupCard(linesFor('active_income', 'active_income'), ru ? 'Активные доходы' : 'Active Income')}
      ${groupCard(linesFor('passive_income', 'passive_income'), ru ? 'Пассивные доходы' : 'Passive Income')}
      ${groupCard(linesFor('tax_and_statutory', 'tax_and_statutory'), ru ? 'Налоги и отчисления' : 'Taxes & Statutory')}
      ${housingLines.length
        ? groupCard(housingLines, ru ? 'Быт и жильё · аренда и ипотека' : 'Living & Housing · Rent & Mortgage', 'home')
        : ''}
      ${livingLines.length
        ? groupCard(livingLines, livingHousingLabel)
        : (!housingLines.length ? groupCard(linesFor('housing_and_living', 'housing_and_living'), livingHousingLabel) : '')}
      ${hasDebt ? groupCard(linesFor('debt_service', 'debt_service'), ru ? 'Обслуживание долга' : 'Debt Service') : ''}
    </div>`;

  wrap.querySelectorAll<HTMLElement>('[data-cf-period]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const next = btn.dataset.cfPeriod || 'month';
      state.cashflowHorizon = next;
      rState.cashflowPeriodMode = next;
      renderCashflowAndTaxView(wrap, cfData, taxData, onApply, extra);
    });
  });
  const fireBtn = wrap.querySelector('#btn-open-fire-calc');
  if (fireBtn) {
    fireBtn.addEventListener('click', () => {
      if (typeof extra.onOpenFireCalculator === 'function') {
        extra.onOpenFireCalculator();
        return;
      }
      openFIRECalculatorModal(extra.fireData || null);
    });
  }
  const taxToggle = wrap.querySelector('#btn-tax-drawer-toggle');
  if (taxToggle) {
    taxToggle.addEventListener('click', () => {
      state.taxDrawerOpen = !state.taxDrawerOpen;
      const dr = wrap.querySelector('#tax-details-drawer');
      if (dr) dr.classList.toggle('hidden', !state.taxDrawerOpen);
      taxToggle.setAttribute('aria-expanded', state.taxDrawerOpen ? 'true' : 'false');
    });
  }
  wrap.querySelectorAll<HTMLElement>('[data-money-act]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (btn.dataset.moneyAct === 'harvest_tax_loss' && onApply) {
        const mid = Number(btn.dataset.marketId || 0);
        if (mid > 0 && heldMarkets.length > 0 && openTaxLossHarvestModal(heldMarkets, allMarkets, mid, onApply)) {
          return;
        }
        if (mid > 0) onApply('modern:cmd:harvest_tax_loss', { market_id: mid });
      }
    });
  });
}

export function openCreditActionModal(
  mode: string | undefined,
  ctx: CreditModalContext,
  onApply?: ApplyCommandCallback | null,
): void {
  const dlg = $('dlg-credit-action') as HTMLDialogElement | null;
  const body = $('credit-action-modal-body');
  const foot = $('credit-action-modal-foot');
  const titleEl = $('dlg-credit-action-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const isRepay = mode === 'repay';
  if (titleEl) {
    titleEl.textContent = isRepay
      ? (ru ? 'Погасить долг или кредитную линию' : 'Repay Debt or Credit Line')
      : (ru ? 'Взять кредит или открыть линию' : 'Borrow / Draw Credit');
  }
  const facilities: { id: string; label: string }[] = [];
  if (!isRepay) {
    if (ctx.canDrawCreditLine !== false) {
      facilities.push({ id: 'draw_credit_line', label: ru ? 'Кредитная линия (без залога)' : 'Personal Credit Line' });
    }
    if (ctx.canSbloc) facilities.push({ id: 'draw_sbloc', label: ru ? 'Кредит под портфель' : 'Portfolio Credit Line (SBLOC)' });
    if (ctx.helocPropId > 0) facilities.push({ id: 'draw_heloc', label: ru ? 'Кредит под залог жилья' : 'Home Equity Line (HELOC)' });
    if (ctx.age >= 65 && ctx.helocPropId > 0) facilities.push({ id: 'reverse_mortgage', label: ru ? 'Обратная ипотека (65+)' : 'Reverse Mortgage (65+)' });
  } else {
    const helocLoan = (ctx.loans || []).find((ln) => String(ln.loan_kind || '').toLowerCase() === 'heloc');
    facilities.push({ id: 'repay_credit_line', label: ru ? 'Погасить кредитную линию' : 'Repay Personal Credit Line' });
    if (ctx.canSbloc) facilities.push({ id: 'repay_sbloc', label: ru ? 'Погасить кредит под портфель' : 'Repay Portfolio Line (SBLOC)' });
    if (helocLoan && Number(helocLoan.loan_id) > 0) facilities.push({ id: 'repay_heloc', label: ru ? 'Погасить кредит под залог жилья' : 'Repay Home Equity Line (HELOC)' });
    (ctx.loans || []).forEach((ln) => {
      facilities.push({ id: `loan:${ln.loan_id}`, label: `${ru ? 'Досрочно: ' : 'Prepay: '}${resolveText(ln.label || humanizeEnum(ln.loan_kind), '')} (${formatMoney(ln.remaining)})` });
    });
  }

  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const locale = ru ? 'ru-RU' : 'en-US';
  const fmtPreset = (n: number): string => formatDisplayAmountMajor(n, ccy, locale);

  const defaultAmt = isRepay ? 1000 : 5000;
  const presets = isRepay ? [500, 1000, 5000, 25000] : [1000, 5000, 15000, 50000];
  const defaultFac = ctx.defaultFacility || (facilities[0] && facilities[0].id) || '';
  const isRevDefault = defaultFac === 'reverse_mortgage';

  const footBtnsHTML = `
      <button class="${btnClass()}" data-close="dlg-credit-action" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="btn-credit-modal-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(isRepay ? t('money.repay_debt') : t('money.borrow_draw'))}</button>`;
  body.innerHTML = `
    <div id="credit-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <label class="${TW.fieldLabel}" for="credit-modal-facility"><span>${esc(ru ? 'Инструмент' : 'Credit Facility')} · <span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy.code)}</span></span>
      <select id="credit-modal-facility" class="${TW.selectInput}">
        ${facilities.map((f) => `<option value="${esc(f.id)}" ${f.id === defaultFac ? 'selected' : ''}>${esc(f.label)}</option>`).join('')}
      </select>
    </label>
    <label id="credit-modal-amount-wrap" class="${cx(TW.fieldLabel, isRevDefault && 'hidden')}" for="credit-modal-amount"><span>${esc(ru ? `Сумма (${ccy.code})` : `Amount (${ccy.code})`)}</span>
      <input id="credit-modal-amount" class="${TW.textInput}" type="number" min="100" step="100" value="${defaultAmt}">
    </label>
    <div id="credit-modal-presets-wrap" class="${cx(TW.actionRow, isRevDefault && 'hidden')}">
      ${presets.map((p) => `<button class="${btnClass()}" data-credit-preset="${p}" type="button">${esc(fmtPreset(p))}</button>`).join('')}
    </div>
    <label id="credit-modal-rev-draw-wrap" class="${cx(TW.fieldLabel, !isRevDefault && 'hidden')}" for="credit-modal-rev-draw"><span>${esc(ru ? `Ежемесячная выплата (${ccy.code}, необязательно)` : `Monthly Draw (${ccy.code}, optional)`)}</span>
      <input id="credit-modal-rev-draw" class="${cx(TW.textInput, TW.num)}" type="number" min="0" step="100" value="0">
    </label>
    ${ccy.isConvertedFromLocal ? `<div id="credit-modal-settlement-hint" class="${cx(TW.muted, TW.smallNote)}" data-settlement-hint="1">${esc(formatSettlementApprox(defaultAmt, ccy.displayPerLocalFx, ccy.localCode, ru))}</div>` : ''}
    <div id="credit-modal-preview" class="${TW.subCard}" role="status" aria-live="polite">
      ${kvRow({ labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Валюта кредита' : 'Loan Currency')}</span>`, valueHtml: `<span class="${cx(TW.num, TW.bold)}" data-currency="1">${esc(ccy.symbol ? `${ccy.code} (${ccy.symbol.trim()})` : ccy.code)}</span>` })}
      ${kvRow({ labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Шанс одобрения' : 'Approval Odds')}</span>`, valueHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт…' : 'Calculating…')}</span>` })}
    </div>
    ${foot ? '' : modalFooter(footBtnsHTML, '')}`;
  if (foot) {
    foot.innerHTML = footBtnsHTML;
  }
  const footScope = foot || body;

  const mkSpec = (cmd: string, payload: Record<string, unknown>): { cmd: string; payload: Record<string, unknown> } => ({ cmd, payload });
  const buildCommandSpec = (): { cmd: string; payload: Record<string, unknown> } | null => {
    const facSelEl = body.querySelector<HTMLSelectElement>('#credit-modal-facility');
    const amtInpEl = body.querySelector<HTMLInputElement>('#credit-modal-amount');
    const revDrawEl = body.querySelector<HTMLInputElement>('#credit-modal-rev-draw');
    const fac = (facSelEl && facSelEl.value) || defaultFac;
    const amtMajor = Math.max(100, Number((amtInpEl && amtInpEl.value) || defaultAmt));
    const amtMinor = displayMajorToNativeMinor(amtMajor, ccy.displayPerLocalFx);
    if (fac === 'draw_credit_line') return mkSpec('draw_credit_line', { amount: amtMinor });
    if (fac === 'repay_credit_line') return mkSpec('repay_credit_line', { amount: amtMinor });
    if (fac === 'draw_sbloc') return mkSpec('draw_sbloc', { amount: amtMinor });
    if (fac === 'repay_sbloc') return mkSpec('repay_sbloc', { amount: amtMinor });
    if (fac === 'draw_heloc' && ctx.helocPropId > 0) return mkSpec('modern:cmd:draw_heloc', { property_id: ctx.helocPropId, amount: amtMinor });
    if (fac === 'repay_heloc') {
      const helocLoan = (ctx.loans || []).find((ln) => String(ln.loan_kind || '').toLowerCase() === 'heloc');
      const helocLoanId = helocLoan ? Number(helocLoan.loan_id) : Number(ctx.helocLoanId || 0);
      return helocLoanId > 0 ? mkSpec('modern:cmd:repay_heloc', { loan_id: helocLoanId, amount: amtMinor }) : null;
    }
    if (fac === 'reverse_mortgage') {
      const drawMajor = Math.max(0, Number((revDrawEl && revDrawEl.value) || 0));
      const drawMinor = drawMajor > 0 ? displayMajorToNativeMinor(drawMajor, ccy.displayPerLocalFx) : 0;
      const revPayload: Record<string, unknown> = { property_id: ctx.helocPropId || 0 };
      if (drawMinor > 0) revPayload.monthly_draw_local = drawMinor;
      return mkSpec('open_reverse_mortgage', revPayload);
    }
    if (fac.startsWith('loan:')) return mkSpec('prepay_loan', { loan_id: Number(fac.slice(5)), amount: amtMinor });
    return null;
  };

  let previewSeq = 0;
  const previewBox = body.querySelector<HTMLElement>('#credit-modal-preview');
  const errBox = body.querySelector<HTMLElement>('#credit-modal-error');
  const settHintEl = body.querySelector<HTMLElement>('#credit-modal-settlement-hint');
  const submitBtn = footScope.querySelector<HTMLButtonElement>('#btn-credit-modal-submit');
  const ccyDisplayRow = kvRow({
    labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Валюта кредита' : 'Loan Currency')}</span>`,
    valueHtml: `<span class="${cx(TW.num, TW.bold)}" data-currency="1">${esc(ccy.symbol ? `${ccy.code} (${ccy.symbol.trim()})` : ccy.code)}</span>`,
  });
  const syncCreditVisibility = (): void => {
    const facSelEl = body.querySelector<HTMLSelectElement>('#credit-modal-facility');
    const isRev = ((facSelEl && facSelEl.value) || defaultFac) === 'reverse_mortgage';
    const amtWrap = body.querySelector<HTMLElement>('#credit-modal-amount-wrap');
    const presetsWrap = body.querySelector<HTMLElement>('#credit-modal-presets-wrap');
    const revWrap = body.querySelector<HTMLElement>('#credit-modal-rev-draw-wrap');
    if (amtWrap) amtWrap.classList.toggle('hidden', isRev);
    if (presetsWrap) presetsWrap.classList.toggle('hidden', isRev);
    if (revWrap) revWrap.classList.toggle('hidden', !isRev);
    if (settHintEl && ccy.isConvertedFromLocal) {
      const amtEl = body.querySelector<HTMLInputElement>(isRev ? '#credit-modal-rev-draw' : '#credit-modal-amount');
      const v = Number((amtEl && amtEl.value) || (isRev ? 0 : defaultAmt));
      settHintEl.textContent = v > 0 ? formatSettlementApprox(v, ccy.displayPerLocalFx, ccy.localCode, ru) : '';
    }
  };
  const refreshCreditPreview = async (): Promise<void> => {
    syncCreditVisibility();
    const spec = buildCommandSpec();
    if (!spec || !previewBox) return;
    const mySeq = ++previewSeq;
    try {
      // V32-UI-02: Send flat { lang, type, payload } matching handleSimPreviewLocked (dispatcher.go:1203)
      const res = await previewSimCommand(spec.cmd, spec.payload);
      if (mySeq !== previewSeq || !res) return;
      const oddsObj = res.odds || null;
      const hasOdds = Boolean(oddsObj && (oddsObj.final_odds !== undefined || oddsObj.deterministic));
      const oddsPct = hasOdds && oddsObj
        ? (oddsObj.deterministic ? 100 : Math.round(Number(oddsObj.final_odds || 0) * 100))
        : (typeof res.success_prob === 'number' && Number.isFinite(res.success_prob) ? Math.round(res.success_prob * 100) : null);
      const oddsText = oddsPct !== null ? `${oddsPct}%` : resolveText(res.odds_text || (oddsObj && (oddsObj.label || oddsObj.text)), '');
      const oddsCls = oddsPct === null ? TW.pos : (oddsPct >= 75 ? TW.pos : oddsPct >= 40 ? TW.warn : TW.neg);
      const rawDeltas = Array.isArray(res.guaranteed_deltas)
        ? res.guaranteed_deltas
        : (Array.isArray(res.deltas) ? res.deltas : []);
      const deltaRows = rawDeltas.slice(0, 4).map((d) => {
        if (typeof d === 'string') return `<div class="${TW.smallNote}">${esc(d)}</div>`;
        const rec = d as Record<string, unknown>;
        const lbl = resolveText(rec.label || rec.name || rec.metric, '');
        const val = resolveText(rec.delta_text || rec.delta || rec.after || rec.value_text, '');
        return lbl && val ? kvRow({ labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(lbl)}</span>`, valueHtml: `<span class="${cx(TW.num, TW.smallNote, TW.bold)}">${esc(val)}</span>` }) : '';
      }).join('');
      const rateRow = res.projected_rate !== undefined && res.projected_rate !== null && res.projected_rate !== ''
        ? kvRow({ labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Прогнозная ставка' : 'Projected Rate')}</span>`, valueHtml: `<span class="${cx(TW.num, TW.smallNote, TW.bold)}">${esc(String(res.projected_rate))}</span>` })
        : '';
      const warnRows = (Array.isArray(res.warnings) ? res.warnings : []).map((w) => (
        `<div class="${cx(TW.smallNote, TW.warn)}">${esc(resolveText(w, ''))}</div>`
      )).join('');
      const errBlock = res.valid === false && res.error_text
        ? `<div class="${cx(TW.smallNote, TW.neg)}">${esc(res.error_text)}</div>`
        : '';
      previewBox.innerHTML = `
        ${ccyDisplayRow}
        ${oddsText ? kvRow({ labelHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Шанс одобрения' : 'Approval Odds')}</span>`, valueHtml: `<span class="${cx(TW.num, TW.bold, oddsCls)}">${esc(oddsText)}</span>` }) : ''}
        ${rateRow}
        ${deltaRows}
        ${warnRows}
        ${errBlock}`;
      if (submitBtn) submitBtn.disabled = res.valid === false;
    } catch {
      if (mySeq !== previewSeq) return;
      previewBox.innerHTML = `
        ${ccyDisplayRow}
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Предпросмотр условий временно недоступен — вы всё равно можете отправить заявку.' : 'Live preview currently unavailable — you may still submit this request.')}</div>`;
      if (submitBtn) submitBtn.disabled = false;
    }
  };

  footScope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll<HTMLElement>('[data-credit-preset]').forEach((b) => {
    b.addEventListener('click', () => {
      const inp = body.querySelector<HTMLInputElement>('#credit-modal-amount');
      if (inp && b.dataset.creditPreset) inp.value = b.dataset.creditPreset;
      refreshCreditPreview();
    });
  });
  const facSel = body.querySelector<HTMLSelectElement>('#credit-modal-facility');
  const amtInp = body.querySelector<HTMLInputElement>('#credit-modal-amount');
  const revDrawInp = body.querySelector<HTMLInputElement>('#credit-modal-rev-draw');
  if (facSel) facSel.addEventListener('change', () => refreshCreditPreview());
  if (amtInp) amtInp.addEventListener('input', () => refreshCreditPreview());
  if (revDrawInp) revDrawInp.addEventListener('input', () => refreshCreditPreview());
  if (submitBtn && onApply) {
    submitBtn.addEventListener('click', async () => {
      const spec = buildCommandSpec();
      if (!spec) return;
      if (spec.cmd === 'open_reverse_mortgage') {
        const ok = await confirmDialog({
          title: ru ? 'Оформить обратную ипотеку?' : 'Open Reverse Mortgage?',
          message: ru ? 'Долг под залог дома будет накапливаться с процентами и уменьшит наследуемую долю недвижимости.' : 'Equity drawn accrues compound interest against your home and reduces the estate passed to heirs.',
          confirmLabel: ru ? 'Оформить' : 'Open Reverse Mortgage',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!ok) return;
      }
      await submitModalCommand(dlg, onApply, spec.cmd, spec.payload, { errorEl: errBox, submitBtn, closeOnSuccess: true });
    });
  }
  if (!dlg.open) dlg.showModal();
  refreshCreditPreview();
}

export function renderBalanceAndLoansView(
  wrap: HTMLElement | null | undefined,
  balData: GenericDomainView<BalanceMeta, DonutBucket & Record<string, unknown>> | null | undefined,
  loansData: GenericDomainView<LoansMeta, LoanItem> | null | undefined,
  onApply?: ApplyCommandCallback | null,
  onOpenActions?: (() => void) | null,
): void {
  if (!wrap) return;
  const ru = state.lang === 'ru';
  if (!balData && !loansData) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const bm: BalanceMeta = (balData && balData.meta) || {};
  const buckets: DonutBucket[] = (balData && balData.items) || [];
  const loans: LoanItem[] = (loansData && loansData.items) || [];
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const age = Number(ov.age_years || 0);
  const isAdult = age >= 18;
  const vis = (state.bundle && state.bundle.ui_visibility) || null;
  const availMap = getAvailabilityMap();
  const debtMinor = Math.abs(Number((bm.total_debt && bm.total_debt.minor_units) || 0));
  const repayableCount = bm.repayable_debt_count !== undefined
    ? Number(bm.repayable_debt_count)
    : loans.filter((l) => Math.abs(Number((l.remaining && l.remaining.minor_units) || 1)) > 0).length;
  // PT-19 / SYS-03: Strict Wave 1 debt & bankruptcy gating (HIDE Repay & Bankruptcy when 0 debt!)
  const hasRepayableDebt = bm.can_repay_debt !== undefined
    ? Boolean(bm.can_repay_debt)
    : (repayableCount > 0 || debtMinor > 0 || loans.length > 0);
  const canFileBankruptcy = bm.can_file_bankruptcy !== undefined
    ? Boolean(bm.can_file_bankruptcy)
    : hasRepayableDebt;
  const showTotalDebt = vis && vis.show_total_debt !== undefined
    ? Boolean(vis.show_total_debt)
    : (debtMinor > 0 || loans.length > 0 || repayableCount > 0);

  const housingView = state.domainViews && state.domainViews.housing as GenericDomainView | undefined;
  const ownedProps = ((housingView && housingView.items) || [])
    .filter((i) => i.kind === 'property' && Number(i.entity_id || 0) > 0);
  const helocPropId = Number(
    (ownedProps[0] && ownedProps[0].entity_id)
    || bm.heloc_property_id
    || ((loans.find((l) => Number(l.property_id || 0) > 0) || {}).property_id)
    || 0,
  );
  const eqMinor = Number((state.bundle && state.bundle.portfolio && state.bundle.portfolio.total_equity_value && state.bundle.portfolio.total_equity_value.minor_units) || 0);
  const canSbloc = Boolean(bm.can_sbloc) || eqMinor >= 2500000;
  let drawCreditEntry: AvailabilityEntryObject | null = null;
  if (availMap && typeof availMap === 'object') {
    if (availMap instanceof Map) {
      const v = availMap.get('draw_credit_line');
      if (v && typeof v === 'object') drawCreditEntry = v;
    } else if (Array.isArray(availMap)) {
      const v = availMap.find((x) => x && x.cmd_type === 'draw_credit_line');
      if (v) drawCreditEntry = v;
    } else if ('draw_credit_line' in availMap) {
      const v = (availMap as Record<string, unknown>).draw_credit_line;
      if (v && typeof v === 'object') drawCreditEntry = v as AvailabilityEntryObject;
    }
  }
  const canDrawCreditLine = bm.can_draw_credit !== undefined
    ? Boolean(bm.can_draw_credit)
    : (drawCreditEntry ? drawCreditEntry.available !== false : true);
  const drawCreditReason = resolveText(
    bm.draw_credit_reason || (drawCreditEntry && (drawCreditEntry.lock_reason || drawCreditEntry.reason)),
    ru ? 'Требуется подтверждённый доход' : 'Verified income required',
  );
  const canBorrowAny = canDrawCreditLine || canSbloc || helocPropId > 0;
  const borrowBtnHtml = canBorrowAny
    ? `<button class="${btnClass({ variant: 'primary' })}" data-open-credit="borrow" type="button">${esc(ru ? 'Взять займ' : t('money.borrow_draw'))}</button>`
    : gatedActionButton({
        cmd: 'draw_credit_line',
        label: ru ? 'Взять займ' : t('money.borrow_draw'),
        status: 'locked',
        reason: drawCreditReason,
        shortReason: ru ? 'Нужен доход' : 'Income required',
      });
  const creditScore = Math.round(Number(bm.credit_score || ov.credit_score || 680));
  const creditBand = creditScore >= 760
    ? (ru ? 'Премиальный' : 'Prime')
    : creditScore >= 680
      ? (ru ? 'Надёжный' : 'Good')
      : creditScore >= 580
        ? (ru ? 'Умеренный' : 'Fair')
        : (ru ? 'Низкий' : 'Subprime');
  const creditCls: PillTone = creditScore >= 720 ? 'pos' : creditScore >= 620 ? 'accent' : 'warn';
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const locale = ru ? 'ru-RU' : 'en-US';
  const monthlyDebtServiceMinor = loans.reduce((acc, l) => {
    const v = safeDisplayBigInt(l.monthly_payment);
    return acc + (v < 0n ? -v : v);
  }, 0n);
  const sampleLoanPay = loans.find((l) => l.monthly_payment)?.monthly_payment
    || ({ symbol: ccy.symbol, display: { symbol: ccy.symbol, currency: ccy.code } } as RendererMoneyLike);
  const monthlyServiceText = monthlyDebtServiceMinor > 0n
    ? formatBigIntMinor(monthlyDebtServiceMinor, sampleLoanPay, true).replace(/^\+/, '')
    : `${formatDisplayAmountMajor(0, ccy, locale)} / ${ru ? 'мес.' : 'mo'}`;

  // Credit line visibility (limit, APR, utilized)
  const creditLineLoan = loans.find((l) => /credit_line|revolving|overdraft/i.test(String(l.loan_kind || ''))) || null;
  const creditLineLimit = creditLineLoan && creditLineLoan.credit_limit
    ? formatMoney(creditLineLoan.credit_limit)
    : (bm.credit_limit ? formatMoney(bm.credit_limit) : (ru ? 'По кредитному рейтингу' : 'Score-based'));
  const creditLineUtilized = creditLineLoan && creditLineLoan.remaining
    ? formatMoney(creditLineLoan.remaining)
    : formatDisplayAmountMajor(0, ccy, locale);
  const creditLineAPR = creditLineLoan && creditLineLoan.annual_rate_pct
    ? `${Number(creditLineLoan.annual_rate_pct).toFixed(2)}%`
    : (ru ? '6.5%–14% годовых' : '6.5%–14% APR');

  const lm: LoansMeta = (loansData && loansData.meta) || {};
  const bankruptMonthsLeft = Math.max(0, Number(lm.bankrupt_months_left || 0));
  const sblocLtvPct = Number(lm.sbloc_ltv_pct || 0);
  const hasSblocTelemetry = Boolean(
    lm.sbloc_limit || lm.sbloc_used || lm.sbloc_collateral || sblocLtvPct > 0,
  );
  const sblocLtvTone: PillTone = sblocLtvPct >= 70 ? 'crit' : sblocLtvPct >= 50 ? 'warn' : 'pos';
  const sblocTelemetryHTML = hasSblocTelemetry ? `
    <div class="${TW.subCard}" data-testid="sbloc-telemetry">
      ${kvRow({
        label: ru ? 'Кредит под портфель: использовано / лимит' : 'SBLOC Used / Limit',
        valueHtml: `<span class="${cx(TW.num, TW.bold)}">${esc(formatMoney(lm.sbloc_used))} / ${esc(formatMoney(lm.sbloc_limit))}</span>`,
      })}
      ${kvRow({
        label: ru ? 'Залог портфеля · доля долга' : 'Collateral · LTV',
        valueHtml: `<span class="${TW.actionRow}"><span class="${cx(TW.num, TW.muted)}">${esc(formatMoney(lm.sbloc_collateral))}</span><span class="${pillClass({ tone: sblocLtvTone, extra: TW.num })}">${sblocLtvPct.toFixed(1)}% · ${esc(ru ? '50% лимит / 70% колл' : '50% draw / 70% call')}</span></span>`,
      })}
    </div>` : '';
  const bankruptcyBannerHTML = bankruptMonthsLeft > 0 ? `
    <div class="${cx(TW.subCard, TW.detentionCard)}" data-testid="bankruptcy-countdown" role="status">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${cx(TW.bold, TW.neg)}">${icon('alert', TW.icoXs)} ${esc(ru ? 'Активный режим банкротства' : 'Active Bankruptcy Period')}</strong>
        <span class="${pillClass({ tone: 'crit', extra: TW.num })}">${esc(ru ? `Осталось ${formatMonths(bankruptMonthsLeft, 'ru')}` : `${formatMonths(bankruptMonthsLeft, 'en')} remaining`)}</span>
      </div>
    </div>` : '';

  const trajMeta = ((state.domainViews && state.domainViews.trajectory_meta) || {}) as TrajectoryMeta;
  const cfView = state.domainViews && state.domainViews.cashflow as GenericDomainView<CashflowMeta> | undefined;
  const cfViewMeta = cfView && cfView.meta;
  const isHeir = Boolean(trajMeta.is_heir || (cfViewMeta && cfViewMeta.is_heir));
  const curTrajH = state.trajHorizon || '5y';
  const trajOpts = [
    { key: '1m', label: t('money.period_monthly') },
    { key: 'ytd', label: t('money.period_ytd') },
    { key: '1y', label: t('money.period_annual') },
    { key: '5y', label: t('money.period_5y') },
    { key: 'birth', label: t('money.period_birth') },
  ];
  if (isHeir) trajOpts.push({ key: 'inheritance', label: t('money.period_inheritance') });
  // SYS-01 / PT-20 / PT-21: Shared ui_kit.horizonBar on Net Worth Trajectory chart!
  const trajHorizonHTML = horizonBar(curTrajH, trajOpts, {
    dataAttr: 'data-traj-horizon',
    ariaLabel: ru ? 'Период динамики капитала' : 'Net worth chart horizon',
  });

  const bankingTier = (cfViewMeta && cfViewMeta.banking_tier) || 'formal_bank';
  const bankingTierLabel = resolveText(
    cfViewMeta && cfViewMeta.banking_tier_label,
    bankingTier === 'unbanked'
      ? (ru ? 'Без банка' : 'Unbanked')
      : (bankingTier === 'mobile_money' ? (ru ? 'Мобильный кошелёк' : 'Mobile Money') : (ru ? 'Банковский счёт' : 'Formal Bank')),
  );

  const loanRows = loans.map((ln) => `
    <tr>
      <td class="${TW.bold}">${esc(resolveText(ln.label || humanizeEnum(ln.loan_kind), ''))}</td>
      <td>${esc(resolveText(ln.collateral_name || ln.rate_type_text, '—'))}</td>
      <td class="${cx(TW.num, TW.warn)}">${esc(formatMoney(ln.remaining))}</td>
      <td class="${TW.num}">${Number(ln.annual_rate_pct || 0).toFixed(2)}%</td>
      <td class="${TW.num}">${esc(formatMoney(ln.monthly_payment))}</td>
      <td class="${TW.num}">${esc(formatMonths(ln.remaining_months || 0, state.lang))}</td>
      <td>
        <div class="${TW.actionRow}">
          ${ln.can_refinance
            ? `<button class="${btnClass({ variant: 'primary' })}" data-loan-refi="${esc(ln.loan_id)}" type="button">${esc(t('money.refinance'))}</button>`
            : ''}
          ${isAdult ? `<button class="${btnClass()}" data-open-credit="repay" data-loan-prepay="${esc(ln.loan_id)}" type="button">${esc(t('money.repay_debt'))}</button>` : ''}
        </div>
      </td>
    </tr>`).join('');

  const eligibleInstruments = [
    {
      name: ru ? 'Персональная кредитная линия' : 'Personal Credit Line',
      desc: ru
        ? `Лимит: ${creditLineLimit} · Использовано: ${creditLineUtilized}`
        : `Limit: ${creditLineLimit} · Utilized: ${creditLineUtilized}`,
      apr: creditLineAPR,
    },
  ];
  if (canSbloc) {
    eligibleInstruments.push({ name: ru ? 'Кредит под портфель' : 'Securities-Backed Line (SBLOC)', desc: ru ? 'Под залог акций и облигаций' : 'Backed by investment portfolio', apr: ru ? '5.2%–8.5% годовых' : '5.2%–8.5% APR' });
  }
  if (helocPropId > 0) {
    eligibleInstruments.push({ name: ru ? 'Кредит под залог жилья' : 'Home Equity Line (HELOC)', desc: ru ? 'Под залог вашей недвижимости' : 'Backed by owned property equity', apr: ru ? '5.8%–9.0% годовых' : '5.8%–9.0% APR' });
  }
  if (age >= 65 && helocPropId > 0) {
    eligibleInstruments.push({ name: ru ? 'Обратная ипотека (65+)' : 'Reverse Mortgage (65+)', desc: ru ? 'Ежемесячные выплаты под залог дома' : 'Monthly equity draw in retirement', apr: ru ? '6.2% годовых' : '6.2% APR' });
  }

  const bankButtons = [
    bankingTier === 'unbanked' ? gatedActionButton({
      cmd: 'open_mobile_wallet',
      label: ru ? 'Открыть мобильный кошелёк' : 'Open Mobile Wallet',
      availabilityMap: availMap,
      attrs: 'data-bank-cmd="open_mobile_wallet"',
    }) : '',
    bankingTier !== 'formal_bank' ? gatedActionButton({
      cmd: 'open_bank_account',
      label: ru ? 'Открыть банковский счёт' : 'Open Bank Account',
      availabilityMap: availMap,
      primary: true,
      attrs: 'data-bank-cmd="open_bank_account"',
    }) : '',
    gatedActionButton({
      cmd: 'deposit_savings',
      label: ru ? 'Пополнить сбережения' : 'Deposit Savings',
      availabilityMap: availMap,
      attrs: 'data-bank-cmd="deposit_savings"',
    }),
    gatedActionButton({
      cmd: 'withdraw_savings',
      label: ru ? 'Снять со сбережений' : 'Withdraw Savings',
      availabilityMap: availMap,
      attrs: 'data-bank-cmd="withdraw_savings"',
    }),
    gatedActionButton({
      cmd: 'swap_retail_fx',
      label: ru ? 'Обмен валюты' : 'Swap Retail FX',
      availabilityMap: availMap,
      attrs: 'data-bank-cmd="swap_retail_fx"',
    }),
    frozenDepositMinor(ov as Record<string, unknown>) > 0 ? gatedActionButton({
      cmd: 'withdraw_frozen_deposit',
      label: `${ru ? 'Снять замороженный депозит' : 'Withdraw Frozen Deposit'} (${formatMoney(ov.frozen_deposit_local as RendererMoneyLike | null | undefined)})`,
      availabilityMap: availMap,
      attrs: 'data-bank-cmd="withdraw_frozen_deposit"',
    }) : '',
    bankingTier === 'unbanked' ? gatedActionButton({
      cmd: 'borrow_moneylender',
      label: ru ? 'Микрозайм (высокий %)' : 'Moneylender Loan',
      availabilityMap: availMap,
      className: 'cmd-danger bg-negative-bg text-negative border-negative-border font-semibold not-disabled:hover:bg-critical-bg not-disabled:hover:text-critical-fg not-disabled:hover:border-critical-bg',
      attrs: 'data-bank-cmd="borrow_moneylender"',
    }) : '',
  ].filter(Boolean);

  wrap.innerHTML = `
    ${kpiStrip([
      kpi({ label: t('top.networth'), ...formatKpiMoney(bm.net_worth), tone: 'pos' }),
      kpi({ label: t('money.total_assets'), ...formatKpiMoney(bm.total_assets), tone: 'accent' }),
      showTotalDebt ? kpi({ label: t('money.debt'), ...formatKpiMoney(bm.total_debt), tone: 'warn' }) : '',
      kpi({
        label: ru ? 'Кредитный рейтинг' : 'Credit Score',
        value: String(creditScore),
        sub: creditBand,
        subTipHtml: infoPopover({
          label: ru ? 'Кредитный рейтинг' : 'Credit Score',
          what: ru ? 'Оценка платёжеспособности для ставок по ипотеке и кредитам.' : 'Creditworthiness rating governing mortgage & loan approval and APR.',
          formula: ru ? 'Вовремя оплаченные счета, низкая долговая нагрузка и стаж кредитной истории.' : 'On-time repayments, low utilization/DTI, and credit history length.',
          improve: ru ? 'Своевременно гасите обязательства и избегайте просрочек.' : 'Avoid missed payments and keep debt utilization low.',
        }),
      }),
    ])}

    <div class="${TW.cardGrid2}">
      ${card({
        title: esc(t('money.balance_title')),
        bodyHtml: buildBalanceSheetDonutSVG(buckets, bm.total_assets),
      })}

      <div class="card" id="credit-borrowing-card">
        <div class="${TW.sectionHeaderRow}">
          <div>
            <strong class="${TW.cardTitle}">${esc(ru ? 'Кредиты и кредитные линии' : 'Credit & Borrowing')}</strong>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Только доступные вам инструменты' : 'Eligible instruments only')}</div>
          </div>
          <span class="${pillClass({ tone: creditCls })}">${creditScore} · ${esc(creditBand)}</span>
        </div>
        ${kpiStrip([
          kpi({ label: ru ? 'Активных кредитов' : 'Active Facilities', value: String(loans.length) }),
          kpi({ label: ru ? 'Платёж / мес.' : 'Monthly Service', value: monthlyServiceText, tone: monthlyDebtServiceMinor > 0n ? 'warn' : '' }),
        ])}
        ${bankruptcyBannerHTML}
        ${sblocTelemetryHTML}
        <div class="${TW.formStack}">
          ${eligibleInstruments.map((inst) => `
            <div class="${TW.kvRow}">
              <div><div class="${TW.bold}">${esc(inst.name)}</div><div class="${cx(TW.muted, TW.smallNote)}">${esc(inst.desc)}</div></div>
              <span class="${pillClass({ extra: TW.num })}">${esc(inst.apr)}</span>
            </div>`).join('')}
        </div>
        ${isAdult ? `
          <div class="${cx(TW.actionRow, TW.dividerTop)}">
            ${borrowBtnHtml}
            ${hasRepayableDebt ? `<button class="${btnClass()}" data-open-credit="repay" type="button">${esc(t('money.repay_debt'))}</button>` : ''}
            ${canFileBankruptcy ? `<button class="${btnClass({ variant: 'danger' })}" data-credit-act="file_bankruptcy" type="button">${esc(ru ? 'Объявить банкротство' : 'File Bankruptcy')}</button>` : ''}
          </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${icon('lock', TW.icoXs)} ${esc(ru ? 'Кредитование с 18 лет' : 'Credit unlocks at 18+')}</div>`}
      </div>
    </div>

    ${isAdult && bankButtons.length ? card({
      id: 'retail-banking-card',
      title: esc(t('money.retail_banking')),
      badgeHtml: `<span class="${pillClass({ tone: bankingTier === 'unbanked' ? 'warn' : 'pos' })}">${esc(bankingTierLabel)}</span>`,
      bodyHtml: `<div class="${TW.actionRow}">${bankButtons.join('')}</div>`,
    }) : ''}

    ${card({
      title: esc(t('money.traj_title')),
      actionsHtml: trajHorizonHTML,
      bodyHtml: buildFullTrajectorySVG(state.historyPts, curTrajH, trajMeta),
    })}

    ${loans.length ? card({
      bodyHtml: `
      <div class="${TW.sectionTitle}">${esc(t('money.loans_title'))}</div>
      ${dataTable({
        columns: [
          { label: ru ? 'Кредит' : 'Facility' },
          { label: ru ? 'Обеспечение / условия' : 'Collateral / Terms' },
          { label: ru ? 'Остаток' : 'Remaining', num: true },
          { label: ru ? 'Ставка' : 'APR', num: true },
          { label: ru ? 'Платёж' : 'Monthly', num: true },
          { label: ru ? 'Срок' : 'Term', num: true },
          { label: ru ? 'Действие' : 'Action' },
        ],
        rowsHtml: loanRows,
      })}`,
    }) : ''}`;

  wrap.querySelectorAll<HTMLElement>('[data-traj-horizon]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.trajHorizon = btn.dataset.trajHorizon || '5y';
      renderBalanceAndLoansView(wrap, balData, loansData, onApply, onOpenActions);
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-loan-refi]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const loanId = Number(btn.dataset.loanRefi);
      if (openRefinanceLoanModal(loanId, onApply)) return;
      onApply('refinance_loan', { loan_id: loanId, rate_type: 'fixed', term_months: 240 });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-open-credit]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const defaultFacility = btn.dataset.loanPrepay ? `loan:${btn.dataset.loanPrepay}` : '';
      openCreditActionModal(btn.dataset.openCredit, { age, canDrawCreditLine, canSbloc, helocPropId, loans, defaultFacility }, onApply);
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-bank-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const cmd = btn.dataset.bankCmd;
      const curOv: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
      const bankCcy = resolveActiveDisplayCurrency(curOv as Record<string, unknown>, state.displayCurrency);
      const bankCcyOpts = {
        currency: bankCcy.code,
        settlementCurrency: bankCcy.localCode,
        fxDisplayPerSettlement: bankCcy.displayPerLocalFx,
      };
      if (cmd === 'open_mobile_wallet') onApply('open_mobile_wallet', {});
      else if (cmd === 'open_bank_account') onApply('open_bank_account', {});
      else if (cmd === 'deposit_savings' || cmd === 'withdraw_savings') {
        const isDeposit = cmd === 'deposit_savings';
        const opened = canMountInteractiveDialog('dlg-bank-amount') && openAmountPickerModal({
          id: 'dlg-bank-amount',
          title: isDeposit ? (ru ? 'Пополнить накопительный счёт' : 'Deposit to Savings') : (ru ? 'Снять с накопительного счёта' : 'Withdraw from Savings'),
          ...bankCcyOpts,
          defaultMajor: 1000,
          minMajor: 50,
          stepMajor: 100,
          presets: [500, 1000, 5000, 25000],
          confirmLabel: isDeposit ? (ru ? 'Внести' : 'Deposit') : (ru ? 'Снять' : 'Withdraw'),
          buildPayload: (_maj, minor) => ({ amount_local: minor }),
          ...makeAmountModalHandlers(onApply, cmd),
          lang: state.lang,
        });
        if (!opened) onApply(cmd, { amount_local: displayMajorToNativeMinor(1000, bankCcy.displayPerLocalFx) });
      } else if (cmd === 'withdraw_frozen_deposit') {
        openWithdrawFrozenDepositModal(ov as Record<string, unknown>, ru, onApply);
      } else if (cmd === 'swap_retail_fx') {
        const extraFieldsHtml = `
          <div class="${TW.cardGrid2}">
            <label class="${TW.fieldLabel}" for="fx-modal-target"><span>${esc(ru ? 'Целевая валюта' : 'Target Currency')}</span>
              <select id="fx-modal-target" class="${TW.selectInput}">
                ${RETAIL_FX_CURRENCIES.map((code) => `<option value="${code}">${code}</option>`).join('')}
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="fx-modal-dir"><span>${esc(ru ? 'Операция' : 'Direction')}</span>
              <select id="fx-modal-dir" class="${TW.selectInput}">
                <option value="buy">${esc(ru ? 'Купить' : 'Buy')}</option>
                <option value="sell">${esc(ru ? 'Продать' : 'Sell')}</option>
              </select>
            </label>
          </div>`;
        const opened = canMountInteractiveDialog('dlg-bank-amount') && openAmountPickerModal({
          id: 'dlg-bank-amount',
          title: ru ? 'Обмен валюты' : 'Retail Currency Swap',
          ...bankCcyOpts,
          defaultMajor: 500,
          minMajor: 50,
          stepMajor: 100,
          presets: [250, 500, 2500, 10000],
          extraFieldsHtml,
          confirmLabel: ru ? 'Обменять' : 'Swap FX',
          buildPayload: (_maj, minor, bodyEl) => {
            const targetSel = bodyEl.querySelector<HTMLSelectElement>('#fx-modal-target');
            const dirSel = bodyEl.querySelector<HTMLSelectElement>('#fx-modal-dir');
            return {
              target_currency: (targetSel && targetSel.value) || 'USD',
              direction: (dirSel && dirSel.value) || 'buy',
              amount_local: minor,
            };
          },
          ...makeAmountModalHandlers(onApply, 'swap_retail_fx'),
          lang: state.lang,
        });
        if (!opened) onApply('swap_retail_fx', { target_currency: 'USD', direction: 'buy', amount_local: displayMajorToNativeMinor(500, bankCcy.displayPerLocalFx) });
      } else if (cmd === 'borrow_moneylender') {
        const termFieldHtml = `
          <label class="${TW.fieldLabel}" for="ml-modal-term"><span>${esc(ru ? 'Срок займа' : 'Loan Term')}</span>
            <select id="ml-modal-term" class="${TW.selectInput}">
              <option value="3">${esc(ru ? '3 месяца' : '3 Months')}</option>
              <option value="6" selected>${esc(ru ? '6 месяцев' : '6 Months')}</option>
              <option value="12">${esc(ru ? '12 месяцев' : '12 Months')}</option>
            </select>
          </label>`;
        const opened = canMountInteractiveDialog('dlg-bank-amount') && openAmountPickerModal({
          id: 'dlg-bank-amount',
          title: ru ? 'Микрозайм' : 'Informal Moneylender Loan',
          ...bankCcyOpts,
          defaultMajor: 1000,
          minMajor: 100,
          stepMajor: 100,
          presets: [500, 1000, 2500, 5000],
          extraFieldsHtml: termFieldHtml,
          confirmLabel: ru ? 'Оформить микрозайм' : 'Borrow Loan',
          buildPayload: (_maj, minor, bodyEl) => {
            const termSel = bodyEl.querySelector<HTMLSelectElement>('#ml-modal-term');
            return { amount_local: minor, term_months: Number((termSel && termSel.value) || 6) };
          },
          ...makeAmountModalHandlers(onApply, 'borrow_moneylender'),
          lang: state.lang,
        });
        if (!opened) onApply('borrow_moneylender', { amount_local: displayMajorToNativeMinor(1000, bankCcy.displayPerLocalFx), term_months: 6 });
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-credit-act]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const act = btn.dataset.creditAct;
      if (act === 'file_bankruptcy') {
        const ok = await confirmDialog({
          title: ru ? 'Подать на банкротство?' : 'File for Bankruptcy?',
          message: ru ? 'Банкротство спишет часть долгов, но серьёзно снизит кредитный рейтинг и затронет активы.' : 'Filing for bankruptcy restructures debts but severely impacts your credit score and eligible assets.',
          confirmLabel: ru ? 'Подать на банкротство' : 'File Bankruptcy',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply('file_bankruptcy', {});
      }
    });
  });
}

// Display-First Sovereign Bonds & Fixed-Term CD Purchase Modal (SYS-02 / V32-UI-04 / V32-UI-05 / V32-UI-06)
export function openBondsCDModal(
  kind: string,
  opts: BondsCDModalOptions = {},
  onApply: ApplyCommandCallback | null = null,
): boolean {
  const ru = state.lang === 'ru';
  const isBond = kind === 'bond';
  const host = ensureDialogHost(
    'dlg-bonds-cd',
    isBond
      ? (ru ? 'Купить государственные облигации' : 'Buy Sovereign Bonds')
      : (ru ? 'Открыть срочный вклад' : 'Open Fixed-Term Deposit'),
    'modal-narrow w-(--modal-w-narrow)',
  );
  if (!host) return false;
  const { dlg, body, foot } = host;
  const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
  const ccy = resolveActiveDisplayCurrency(ov as Record<string, unknown>, state.displayCurrency);
  const locale = ru ? 'ru-RU' : 'en-US';
  const fmtPreset = (p: number): string => formatDisplayAmountMajor(p, ccy, locale);

  const cid = Number(opts.countryId || 1);
  const countryName = resolveText(opts.countryName, ru ? 'Государственные облигации' : 'Sovereign Issuer');
  const cdQuotes = Array.isArray(opts.cdQuotes) && opts.cdQuotes.length ? opts.cdQuotes : cachedExtCDQuotes;
  const cdCountriesFromQuotes = cdQuotes
    .map((q) => {
      const qCid = Number(q.country_id ?? q.CountryID ?? 0);
      if (!(qCid > 0)) return null;
      const qName = resolveText(q.country_name || q.CountryName, '') || localizeCountryISO(q.iso3 || q.ISO3, '', state.lang) || `#${qCid}`;
      return { countryId: qCid, name: qName };
    })
    .filter((x): x is { countryId: number; name: string } => x !== null);
  const cdCountries = cdCountriesFromQuotes.length
    ? cdCountriesFromQuotes
    : (Array.isArray(opts.countries) && opts.countries.length ? opts.countries : cachedExtCountries);
  const quoteByTenor = new Map<number, { rate: number; penalty: number }>();
  cdQuotes.forEach((q) => {
    const tm = Number(q.TenorMonths ?? q.tenor_months ?? 0);
    const rate = Number(q.AnnualRate ?? q.annual_rate ?? 0);
    const pen = Number(q.EarlyPenaltyPct ?? q.early_penalty_pct ?? 0);
    if (tm > 0) quoteByTenor.set(tm, { rate, penalty: pen });
  });
  const formatCdTenorOpt = (m: number, lbl: string, sel: boolean): string => {
    const q = quoteByTenor.get(m);
    const rateTxt = q && q.rate > 0 ? ` · ${(q.rate > 1 ? q.rate : q.rate * 100).toFixed(2)}%` : '';
    return `<option value="${m}"${sel ? ' selected' : ''}>${esc(lbl + rateTxt)}</option>`;
  };
  const tenorOpts = isBond
    ? `<option value="24">${esc(ru ? '2 года' : '2 Years')}</option><option value="60" selected>${esc(ru ? '5 лет' : '5 Years')}</option><option value="120">${esc(ru ? '10 лет' : '10 Years')}</option>`
    : `${formatCdTenorOpt(3, ru ? '3 месяца' : '3 Months', false)}${formatCdTenorOpt(12, ru ? '12 месяцев' : '12 Months', true)}${formatCdTenorOpt(36, ru ? '36 месяцев' : '36 Months', false)}`;
  const cdCountrySelectorHtml = !isBond && cdCountries.length > 0 ? `
    <label class="${TW.fieldLabel}" for="cd-modal-country"><span>${esc(ru ? 'Страна банка (необязательно)' : 'Issuing Country (Optional)')}</span>
      <select id="cd-modal-country" class="${TW.selectInput}">
        <option value="0">${esc(ru ? 'Местный банк (по умолчанию)' : 'Domestic Bank (Default)')}</option>
        ${cdCountries.map((c) => `<option value="${esc(String(c.countryId))}">${esc(c.name)}</option>`).join('')}
      </select>
    </label>` : '';
  const bondTipsHtml = isBond ? `
    <label class="${TW.fieldLabelInline}" for="bond-modal-tips">
      <input id="bond-modal-tips" type="checkbox">
      <span>${esc(ru ? 'Индексируемые по инфляции (TIPS / ОФЗ-ИН)' : 'Inflation-Linked (TIPS / Linker)')}</span>
    </label>` : '';
  const tenorId = isBond ? 'bond-modal-tenor' : 'cd-modal-tenor';
  const principalId = isBond ? 'bond-modal-principal' : 'cd-modal-principal';
  const presetAttr = isBond ? 'data-bond-preset' : 'data-cd-preset';
  const submitId = isBond ? 'btn-bond-modal-submit' : 'btn-cd-modal-submit';
  const submitLbl = isBond ? (ru ? 'Купить облигации' : 'Buy Bonds') : (ru ? 'Открыть вклад' : 'Open Fixed CD');

  body.innerHTML = `
    <div id="bonds-cd-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    ${isBond ? `<div class="${TW.subCard}">
      <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Эмитент' : 'Issuer')}</span><span class="${TW.bold}">${esc(countryName)}</span></div>
      <div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Валюта ввода' : 'Display Currency')}</span><span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy.code)}</span></div>
    </div>` : `<div class="${TW.kvRow}"><span class="${TW.muted}">${esc(ru ? 'Валюта ввода' : 'Display Currency')}</span><span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy.code)}</span></div>`}
    ${cdCountrySelectorHtml}
    <label class="${TW.fieldLabel}" for="${tenorId}"><span>${esc(isBond ? (ru ? 'Срок облигации' : 'Bond Tenor') : (ru ? 'Срок вклада' : 'Deposit Tenor'))}</span>
      <select id="${tenorId}" class="${TW.selectInput}">${tenorOpts}</select>
    </label>
    ${bondTipsHtml}
    <label class="${TW.fieldLabel}" for="${principalId}"><span>${esc(ru ? `Сумма (${ccy.code})` : `Principal Amount (${ccy.code})`)}</span>
      <input id="${principalId}" class="${cx(TW.textInput, TW.num)}" type="number" min="500" step="500" value="5000">
    </label>
    <div class="${TW.actionRow}">
      ${[1000, 5000, 15000, 50000].map((p) => `<button class="${btnClass()}" ${presetAttr}="${p}" type="button">${esc(fmtPreset(p))}</button>`).join('')}
    </div>
    ${ccy.isConvertedFromLocal ? `<div id="bonds-cd-settlement-hint" class="${cx(TW.muted, TW.smallNote)}" data-settlement-hint="1">${esc(formatSettlementApprox(5000, ccy.displayPerLocalFx, ccy.localCode, ru))}</div>` : ''}
    <div id="bonds-cd-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</div>
    ${foot ? '' : modalFooter(
      `<button class="${btnClass()}" data-close="dlg-bonds-cd" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
      `<button id="${submitId}" class="${btnClass({ variant: 'primary' })}" type="button">${esc(submitLbl)}</button>`,
    )}`;

  if (foot) {
    foot.classList.remove('hidden');
    foot.innerHTML = `
      <button class="${btnClass()}" data-close="dlg-bonds-cd" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="${submitId}" class="${btnClass({ variant: 'primary' })}" type="button">${esc(submitLbl)}</button>`;
  }

  const errEl = body.querySelector<HTMLElement>('#bonds-cd-error');
  const prevEl = body.querySelector<HTMLElement>('#bonds-cd-preview');
  const settHintEl = body.querySelector<HTMLElement>('#bonds-cd-settlement-hint');
  const tenorEl = body.querySelector<HTMLSelectElement>(`#${tenorId}`);
  const prinEl = body.querySelector<HTMLInputElement>(`#${principalId}`);
  const tipsEl = body.querySelector<HTMLInputElement>('#bond-modal-tips');
  const cdCountryEl = body.querySelector<HTMLSelectElement>('#cd-modal-country');
  const subBtn = (foot && foot.querySelector<HTMLButtonElement>(`#${submitId}`)) || body.querySelector<HTMLButtonElement>(`#${submitId}`);

  const buildSpec = (): { cmd: string; payload: Record<string, unknown> } => {
    const tenor_months = Number((tenorEl && tenorEl.value) || (isBond ? 60 : 12));
    const major = Math.max(500, Number((prinEl && prinEl.value) || 5000));
    const principal = displayMajorToNativeMinor(major, ccy.displayPerLocalFx);
    if (isBond) {
      const bondPayload: Record<string, unknown> = {
        country_id: cid,
        tenor_months,
        principal,
      };
      if (tipsEl && tipsEl.checked) bondPayload.inflation_linked = true;
      return {
        cmd: 'buy_bond',
        payload: bondPayload,
      };
    }
    const selCid = Number((cdCountryEl && cdCountryEl.value) || 0);
    const cdPayload: Record<string, unknown> = { principal, tenor_months };
    if (selCid > 0) cdPayload.country_id = selCid;
    return { cmd: 'open_cd', payload: cdPayload };
  };

  let pSeq = 0;
  const refreshPreview = async (): Promise<void> => {
    if (settHintEl && ccy.isConvertedFromLocal) {
      const major = Math.max(500, Number((prinEl && prinEl.value) || 5000));
      settHintEl.textContent = formatSettlementApprox(major, ccy.displayPerLocalFx, ccy.localCode, ru);
    }
    if (!prevEl) return;
    const mySeq = ++pSeq;
    const spec = buildSpec();
    try {
      const res = await previewSimCommand(spec.cmd, spec.payload);
      if (mySeq !== pSeq) return;
      prevEl.innerHTML = renderPreviewSummaryHTML(res, state.lang);
    } catch {
      if (mySeq !== pSeq) return;
      prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
    }
  };

  dlg.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => dlg.close()));
  body.querySelectorAll<HTMLElement>(`[${presetAttr}]`).forEach((b) => {
    b.addEventListener('click', () => {
      const val = isBond ? b.dataset.bondPreset : b.dataset.cdPreset;
      if (prinEl && val) prinEl.value = val;
      refreshPreview();
    });
  });
  if (tenorEl) tenorEl.addEventListener('change', refreshPreview);
  if (prinEl) prinEl.addEventListener('input', refreshPreview);
  if (tipsEl) tipsEl.addEventListener('change', refreshPreview);
  if (cdCountryEl) cdCountryEl.addEventListener('change', refreshPreview);
  if (subBtn && onApply) {
    subBtn.addEventListener('click', async () => {
      const spec = buildSpec();
      await submitModalCommand(dlg, onApply, spec.cmd, spec.payload, { errorEl: errEl, submitBtn: subBtn, closeOnSuccess: true });
    });
  }
  if (!dlg.open) dlg.showModal();
  refreshPreview();
  return true;
}

export function renderExtendedMarketsSection(
  extData: GenericDomainView<ExtendedMarketsMeta, ExtendedMarketItem> | null | undefined,
  onApply?: ApplyCommandCallback | null,
): string {
  void onApply;
  if (!extData || !extData.items) return '';
  const ru = state.lang === 'ru';
  const items = extData.items || [];
  const meta: ExtendedMarketsMeta = extData.meta || {};
  const bonds = items.filter((i) => i.group === 'bond').slice(0, 12);
  const deposits = items.filter((i) => i.group === 'deposit');
  const angels = meta.angel_accredited !== false ? items.filter((i) => i.group === 'angel_offer') : [];
  const lps = meta.lp_qualified !== false ? items.filter((i) => i.group === 'lp_offer') : [];
  cachedExtCDQuotes = Array.isArray(meta.cd_quotes) ? meta.cd_quotes : [];
  cachedExtCountries = bonds
    .map((b) => ({
      countryId: Number(b.country_id || 0),
      name: resolveText(b.country_name || b.label, '') || localizeCountryISO(b.iso3, '', state.lang),
    }))
    .filter((c) => c.countryId > 0 && Boolean(c.name));
  const offshoreMinor = safeDisplayBigInt(meta.offshore_balance);
  const offshoreChipHTML = offshoreMinor > 0n
    ? `<span class="${pillClass({ tone: 'accent', extra: TW.num })}" data-testid="offshore-summary-chip">${esc(ru ? 'Офшор' : 'Offshore')}: ${esc(formatMoney(meta.offshore_balance))}${Number(meta.offshore_rate_pct || 0) > 0 ? ` · ${Number(meta.offshore_rate_pct).toFixed(1)}%` : ''}</span>`
    : '';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const isAdult = age >= 18;

  const bondRows = bonds.map((b) => {
    const issuerLabel = resolveText(b.country_name || b.label, '') || localizeCountryISO(b.iso3, '', state.lang);
    return `
    <tr>
      <td class="${TW.bold}">${esc(issuerLabel)}</td>
      <td class="${TW.num}">${Number(b.yield_1y || 0).toFixed(2)}%</td>
      <td class="${TW.num}">${Number(b.yield_5y || 0).toFixed(2)}%</td>
      <td class="${TW.num}">${Number(b.yield_10y || 0).toFixed(2)}%</td>
      <td class="${TW.num}">${esc(formatMoney(b.owned_value))}</td>
      <td>${isAdult ? `<div class="${TW.actionRow}">
        <button class="${btnClass()}" data-buy-bond="${esc(b.country_id)}" data-bond-country="${esc(issuerLabel)}" type="button">${esc(ru ? 'Купить' : 'Buy')}</button>
        ${b.bond_id ? `<button class="${btnClass()}" data-sell-bond="${esc(b.bond_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>` : ''}
      </div>` : `<span class="${cx(TW.muted, TW.smallNote)}">18+</span>`}</td>
    </tr>`;
  }).join('');

  const depRows = deposits.map((d) => `
    <tr>
      <td class="${TW.bold}">${esc(resolveText(d.country_name || d.label, '') || localizeCountryISO(d.iso3, '', state.lang))}</td>
      <td class="${TW.num}">${esc(formatMoney(d.principal))}</td>
      <td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(d.accrued))}</td>
      <td class="${cx(TW.num, TW.pos)}">${Number(d.annual_rate || 0).toFixed(2)}%</td>
      <td class="${TW.num}">${esc(formatMonths(d.tenor_months, state.lang))}</td>
      <td>${isAdult && (d.deposit_id || d.entity_id) ? `<button class="${btnClass()}" data-redeem-cd="${esc(d.deposit_id || d.entity_id)}" type="button">${esc(ru ? 'Закрыть' : 'Redeem')}</button>` : '—'}</td>
    </tr>`).join('');

  const altCards = [
    ...angels.map((a, idx) => {
      const slot = a.slot ?? a.offer_slot ?? idx;
      const dealName = resolveText(a.deal_name, '');
      return `<div class="${TW.subCard}">
      <div class="${TW.bold}">${esc(dealName)}</div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Ангел' : 'Angel')} · ${esc(resolveText(a.sector, ''))} · ${esc(ru ? 'Мин.' : 'Min')} ${esc(resolveText(a.min_ticket, ''))} · ${esc(formatMonths(a.maturity_mo, state.lang))}</div>
      ${isAdult ? `<div class="${TW.actionRow}"><button class="${btnClass()}" data-invest-angel="${esc(String(slot))}" data-deal-name="${esc(dealName)}" data-min-usd="${esc(String(a.min_ticket_usd || 0))}" data-max-usd="${esc(String(a.max_ticket_usd || 0))}" type="button">${esc(ru ? 'Инвестировать…' : 'Invest Angel…')}</button></div>` : ''}
    </div>`;
    }),
    ...lps.map((l, idx) => {
      const slot = l.slot ?? l.offer_slot ?? idx;
      const fundName = resolveText(l.fund_name, '');
      return `<div class="${TW.subCard}">
      <div class="${TW.bold}">${esc(fundName)}</div>
      <div class="${cx(TW.muted, TW.smallNote)}">LP · ${esc(resolveText(l.strategy, ''))} · ${esc(resolveText(l.sector, ''))} · ${esc(ru ? 'Мин.' : 'Min')} ${esc(resolveText(l.min_commit, ''))} · ${esc(formatMonths(l.lockup_mo, state.lang))}</div>
      ${isAdult ? `<div class="${TW.actionRow}"><button class="${btnClass()}" data-commit-lp="${esc(String(slot))}" data-deal-name="${esc(fundName)}" data-min-usd="${esc(String(l.min_commit_usd || 0))}" data-max-usd="${esc(String(l.max_commit_usd || 0))}" type="button">${esc(ru ? 'Войти в фонд LP…' : 'Commit LP Fund…')}</button></div>` : ''}
    </div>`;
    }),
  ].join('');

  const bondsBodyHTML = dataTable({
    columns: [
      { label: ru ? 'Эмитент' : 'Issuer' },
      { label: ru ? '1 год' : '1Y', num: true },
      { label: ru ? '5 лет' : '5Y', num: true },
      { label: ru ? '10 лет' : '10Y', num: true },
      { label: ru ? 'В портфеле' : 'Held', num: true },
      { label: ru ? 'Действие' : 'Action' },
    ],
    rowsHtml: bonds.length ? bondRows : '',
    emptyHtml: emptyState({
      iconId: 'i-coins',
      title: ru ? 'Рынки облигаций пока не загружены' : 'No Bond Markets Listed',
      description: ru ? 'Гособлигации и вклады появятся, как только откроются рынки капитала.' : 'Sovereign bond yields and fixed deposits appear once capital markets hydrate.',
    }),
  });

  return card({
    id: 'bonds-deposits-card',
    title: esc(ru ? 'Гособлигации и срочные вклады' : 'Sovereign Bonds & Fixed-Term Deposits'),
    badgeHtml: offshoreChipHTML,
    actionsHtml: isAdult ? `<div class="${TW.actionRow}">
          <button id="btn-open-cd" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Открыть срочный вклад' : 'Open Fixed CD')}</button>
        </div>` : '',
    bodyHtml: `
      ${bondsBodyHTML}
      ${deposits.length ? `
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Активные срочные вклады' : 'Active Fixed-Term CDs')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Банк / Страна' : 'Bank / Country' },
            { label: ru ? 'Сумма' : 'Principal', num: true },
            { label: ru ? 'Начислено' : 'Accrued', num: true },
            { label: ru ? 'Ставка' : 'APY', num: true },
            { label: ru ? 'Срок' : 'Tenor', num: true },
            { label: ru ? 'Действие' : 'Action' },
          ],
          rowsHtml: depRows,
        })}` : ''}
      ${altCards ? `<div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Венчурные и частные сделки' : 'Private Angel & VC/PE LP Deal Flow')}</div><div class="${TW.cardGrid2}">${altCards}</div>` : ''}`,
  });
}

export function bindExtendedMarketsEvents(
  root: HTMLElement | null | undefined,
  onApply?: ApplyCommandCallback | null,
): void {
  if (!root || !onApply) return;
  const ru = state.lang === 'ru';
  root.querySelectorAll<HTMLElement>('[data-buy-bond]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const cid = Number(btn.dataset.buyBond);
      const countryName = btn.dataset.bondCountry || '';
      if (canMountInteractiveDialog('dlg-bonds-cd')) {
        openBondsCDModal('bond', { countryId: cid, countryName }, onApply);
      } else {
        onApply('buy_bond', { country_id: cid, tenor_months: 60, principal: 500000 });
      }
    });
  });
  root.querySelectorAll<HTMLElement>('[data-sell-bond]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Продать облигацию досрочно?' : 'Sell Sovereign Bond Early?',
        message: ru ? 'Продажа на вторичном рынке закроет будущие купонные выплаты и может понести дисконт.' : 'Selling on the secondary market forfeits remaining coupons and may incur market price slippage.',
        confirmLabel: ru ? 'Продать облигацию' : 'Sell Bond',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('sell_bond', { bond_id: Number(btn.dataset.sellBond) });
    });
  });
  const openCdBtn = root.querySelector('#btn-open-cd');
  if (openCdBtn) {
    openCdBtn.addEventListener('click', () => {
      if (canMountInteractiveDialog('dlg-bonds-cd')) {
        openBondsCDModal('cd', { cdQuotes: cachedExtCDQuotes, countries: cachedExtCountries }, onApply);
      } else {
        onApply('open_cd', { principal: 500000, tenor_months: 12 });
      }
    });
  }
  root.querySelectorAll<HTMLElement>('[data-redeem-cd]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Закрыть вклад досрочно?' : 'Redeem Certificate of Deposit Early?',
        message: ru ? 'Досрочное снятие депозита влечёт штраф и потерю начисленных процентов.' : 'Early CD withdrawal incurs an early-redemption penalty and forfeits accrued interest.',
        confirmLabel: ru ? 'Закрыть вклад' : 'Redeem CD',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('redeem_cd', { deposit_id: Number(btn.dataset.redeemCd) });
    });
  });
  root.querySelectorAll<HTMLElement>('[data-invest-angel]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const slot = Number(btn.dataset.investAngel);
      if (openAltInvestmentModal('angel', slot, btn.dataset.dealName || '', Number(btn.dataset.minUsd || 0), Number(btn.dataset.maxUsd || 0), onApply)) {
        return;
      }
      const ok = await confirmDialog({
        title: ru ? 'Инвестировать в стартап?' : 'Commit Angel Investment?',
        message: ru ? 'Капитал будет заморожен в неликвидной сделке с высоким риском полной потери средств.' : 'Capital will be locked in an illiquid early-stage startup with high risk of total loss.',
        confirmLabel: ru ? 'Инвестировать' : 'Commit Capital',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('invest_angel', { offer_slot: slot });
    });
  });
  root.querySelectorAll<HTMLElement>('[data-commit-lp]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const slot = Number(btn.dataset.commitLp);
      if (openAltInvestmentModal('lp', slot, btn.dataset.dealName || '', Number(btn.dataset.minUsd || 0), Number(btn.dataset.maxUsd || 0), onApply)) {
        return;
      }
      const ok = await confirmDialog({
        title: ru ? 'Вложить капитал в фонд (LP)?' : 'Commit Capital to Private Fund (LP)?',
        message: ru ? 'Средства будут зафиксированы на многолетний срок работы фонда без возможности быстрого вывода.' : 'Funds will be locked for a multi-year private fund commitment with illiquid exit timing.',
        confirmLabel: ru ? 'Подписать обязательство' : 'Commit LP Capital',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) onApply('commit_lp_fund', { offer_slot: slot });
    });
  });
}

export function renderFIREPlannerEnhanced(
  meta: FIREPlannerMeta,
  items: readonly FIREPoint[] | null | undefined,
): string {
  const ru = state.lang === 'ru';
  const curve = buildFIRECurveSVG(items, meta.fi_number);
  const juris = Array.isArray(meta.jurisdictions) ? meta.jurisdictions : [];
  const jRows = juris.slice(0, 10).map((j) => `
    <tr>
      <td class="${TW.bold}">${esc(resolveText(j.CountryName || j.country_name, '') || localizeCountryISO(j.ISO3 || j.iso3, '', state.lang))}</td>
      <td class="${TW.num}">${Number((j.EffectivePITRate || j.effective_pit_rate || 0) * 100).toFixed(1)}%</td>
      <td class="${TW.num}">${Number((j.EffectiveCGTRate || j.effective_cgt_rate || 0) * 100).toFixed(1)}%</td>
      <td class="${TW.num}">${j.ProjectedFIREAge || j.projected_fire_age || '--'}</td>
    </tr>`).join('');
  return `
    ${curve}
    ${jRows ? card({
      bodyHtml: `
        <div class="${TW.sectionTitle}">${esc(ru ? 'Сравнение налоговых юрисдикций' : 'Tax Jurisdiction Comparison')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Юрисдикция' : 'Jurisdiction' },
            { label: ru ? 'Эфф. НДФЛ' : 'Eff. PIT', num: true },
            { label: ru ? 'Налог на капитал' : 'Eff. CGT', num: true },
            { label: ru ? 'Возраст FIRE' : 'FIRE Age', num: true },
          ],
          rowsHtml: jRows,
        })}`,
    }) : ''}`;
}
