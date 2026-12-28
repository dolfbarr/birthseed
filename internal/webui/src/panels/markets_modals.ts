/* Brokerage Trade Ticket, Auto-Invest Modal & Full Markets Terminal */

import { state, $ } from '../state.js';
import { formatMoney, esc, resolveActiveDisplayCurrency } from '../format.js';
import { t, icon, humanizeEnum } from '../i18n_ui.js';
import { rpc } from '../rpc.js';
import {
  renderExtendedMarketsSection,
  bindExtendedMarketsEvents,
} from '../render_money.js';
import {
  emptyState,
  confirmDialog,
  infoPopover,
  submitModalCommand,
  renderPreviewSummaryHTML,
  kpi,
  card,
  dataTable,
  modalFooter,
} from '../ui_kit.js';
import { resolveCountryName } from './center_shared.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import type { ActionPreviewLike, MoneyLike } from '../types/app.js';
import type { MarketRowDTO, PanelApplyFn, PanelRecord, PanelViewData, PortfolioDTO } from '../types/panels.js';

function formatDisplayMinor(minorUnits: number, sym: string, ru: boolean): string {
  const major = minorUnits / 100;
  return `${sym}${major.toLocaleString(ru ? 'ru-RU' : 'en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

function marketUnitMinor(m: MarketRowDTO): { minor: number; sym: string } {
  const mPrice = m.price as unknown as PanelRecord | undefined;
  const mDisplay = mPrice && mPrice.display as PanelRecord | undefined;
  const priceObj = (mDisplay && mDisplay.minor_units ? mDisplay : (mPrice || {})) as PanelRecord;
  return {
    minor: Number(priceObj.minor_units ?? priceObj.minor ?? 0),
    sym: String(priceObj.symbol || ''),
  };
}

function openSellPctModal(
  allMkts: readonly MarketRowDTO[],
  curSector: string,
  sectorLabel: string,
  onApply: PanelApplyFn,
): void {
  const dlg = $('dlg-trade-ticket') as HTMLDialogElement | null;
  const modalBody = $('trade-ticket-modal-body');
  const modalFoot = $('trade-ticket-modal-foot');
  const titleEl = $('dlg-trade-ticket-title');
  const inlineBox = $('trade-ticket');
  const useModal = Boolean(dlg && modalBody);
  const targetBox = useModal ? modalBody : inlineBox;
  if (!targetBox) return;

  state.tradeMarket = null;
  state.tradeLiq = null;
  const ru = state.lang === 'ru';
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const ccy = resolveActiveDisplayCurrency(ov, state.displayCurrency);
  const scopedMkts = curSector === 'all' ? allMkts : allMkts.filter((m) => m.sector_id === curSector);
  let totalGrossMinor = 0;
  let heldCount = 0;
  let priceSym = ccy.symbol || '$';
  for (const m of scopedMkts) {
    const held = Number(m.held_shares || 0);
    if (held <= 0) continue;
    heldCount += 1;
    const u = marketUnitMinor(m);
    if (u.sym) priceSym = u.sym;
    totalGrossMinor += u.minor * held;
  }
  const scopeText = curSector === 'all'
    ? (ru ? `Все позиции портфеля (${heldCount})` : `All held equities (${heldCount})`)
    : `${sectorLabel} (${heldCount})`;
  if (useModal && titleEl) {
    titleEl.textContent = ru ? 'Продать часть акций (%)' : 'Sell Equity Share (%)';
  }
  if (!useModal && inlineBox) inlineBox.classList.remove('hidden');

  const quickPcts = [10, 25, 50, 75] as const;
  const initPct = 25;
  const footHTML = `
    <button id="btn-sell-pct-cancel" class="${btnClass()}" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
    <button id="btn-sell-pct-confirm" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Продать долю' : 'Sell Share')}</button>`;

  targetBox.innerHTML = `
    <div id="sell-pct-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.kvRow}">
        <strong>${esc(scopeText)}</strong>
        <span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy.code)}</span>
      </div>
      <div class="${TW.actionRow}">
        ${quickPcts.map((p) => `<button class="${btnClass({ variant: p === initPct ? 'primary' : 'secondary', compact: true })}" data-sell-pct-preset="${p}" type="button">${p}%</button>`).join('')}
      </div>
      <label class="${TW.fieldLabel}" for="sell-pct-input"><span>${esc(ru ? 'Процент продажи (1–100%)' : 'Percentage to Sell (1–100%)')}</span>
        <input id="sell-pct-input" class="${cx(TW.textInput, TW.num)}" type="number" min="1" max="100" step="1" value="${initPct}">
      </label>
      <div class="${cx(TW.kvRow, TW.smallNote)}">
        <span class="${TW.muted}">${esc(ru ? 'Ориентировочная выручка (брутто)' : 'Estimated Gross Proceeds')}</span>
        <strong id="sell-pct-est-proceeds" class="${TW.num}">${esc(formatDisplayMinor((totalGrossMinor * initPct) / 100, priceSym, ru))}</strong>
      </div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Учитываются налог на прирост капитала, локапы IPO и залог SBLOC.' : 'Capital gains tax, IPO lockups, and SBLOC collateral limits apply automatically.')}</div>
      ${useModal && modalFoot ? '' : modalFooter(footHTML, '')}
    </div>`;

  if (useModal && modalFoot) {
    modalFoot.classList.remove('hidden');
    modalFoot.innerHTML = footHTML;
  }

  const errEl = targetBox.querySelector<HTMLElement>('#sell-pct-error');
  const pctInput = targetBox.querySelector<HTMLInputElement>('#sell-pct-input');
  const estEl = targetBox.querySelector<HTMLElement>('#sell-pct-est-proceeds');
  const clampPct = (): number => {
    const raw = Number((pctInput && pctInput.value) || initPct);
    if (!Number.isFinite(raw)) return initPct;
    return Math.min(100, Math.max(1, Math.round(raw)));
  };
  const syncEstimate = (): void => {
    const pct = clampPct();
    if (estEl) estEl.textContent = formatDisplayMinor((totalGrossMinor * pct) / 100, priceSym, ru);
  };
  if (pctInput) pctInput.addEventListener('input', syncEstimate);
  targetBox.querySelectorAll<HTMLButtonElement>('[data-sell-pct-preset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const val = Number(btn.dataset.sellPctPreset || initPct);
      if (pctInput) pctInput.value = String(val);
      syncEstimate();
    });
  });

  const closeModal = (): void => {
    if (useModal && dlg && dlg.open) dlg.close();
    if (inlineBox) inlineBox.classList.add('hidden');
  };
  const rootBtns: HTMLElement = (useModal && modalFoot) ? modalFoot : targetBox;
  const cancelBtn = rootBtns.querySelector('#btn-sell-pct-cancel');
  if (cancelBtn) cancelBtn.addEventListener('click', closeModal);
  const confirmBtn = rootBtns.querySelector<HTMLButtonElement>('#btn-sell-pct-confirm');
  if (confirmBtn && onApply) {
    confirmBtn.addEventListener('click', async () => {
      const percent = clampPct();
      const payload = curSector !== 'all' ? { percent, sector_id: curSector } : { percent };
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'modern:sell_all_assets',
        payload,
        { errorEl: errEl, submitBtn: confirmBtn, closeOnSuccess: false },
      );
      if (ok) closeModal();
    });
  }
  if (useModal && dlg && !dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function renderTradeTicket(onApply: PanelApplyFn): void {
  const inlineBox = $('trade-ticket');
  const m = state.tradeMarket;
  const dlg = $('dlg-trade-ticket') as HTMLDialogElement | null;
  const modalBody = $('trade-ticket-modal-body');
  const modalFoot = $('trade-ticket-modal-foot');
  const titleEl = $('dlg-trade-ticket-title');
  if (!m) {
    if (inlineBox) {
      inlineBox.classList.add('hidden');
      inlineBox.innerHTML = '';
    }
    if (dlg && dlg.open) dlg.close();
    return;
  }
  const ru = state.lang === 'ru';
  const useModal = Boolean(dlg && modalBody);
  const targetBox = useModal ? modalBody : inlineBox;
  if (!targetBox) return;
  if (useModal && dlg) {
    if (inlineBox) {
      inlineBox.classList.add('hidden');
      inlineBox.innerHTML = '';
    }
    if (titleEl) titleEl.textContent = `${ru ? 'Торговая заявка' : 'Trade Ticket'}: ${m.ticker || humanizeEnum(m.sector_id)}`;
    if (!dlg.dataset.tradeCloseBound) {
      dlg.dataset.tradeCloseBound = '1';
      dlg.addEventListener('close', () => {
        state.tradeMarket = null;
        state.tradeLiq = null;
      });
    }
  } else if (inlineBox) {
    inlineBox.classList.remove('hidden');
  }
  const pf = ((state.bundle && state.bundle.portfolio) || {}) as unknown as PanelRecord;
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const ccy = resolveActiveDisplayCurrency(ov, state.displayCurrency);
  const unitInfo = marketUnitMinor(m);
  const priceSym = unitInfo.sym || ccy.symbol || '$';
  const unitPriceMinor = unitInfo.minor;
  const fmtEstCost = (sharesCount: number): string => {
    if (unitPriceMinor <= 0) return formatMoney(m.price);
    return formatDisplayMinor(unitPriceMinor * sharesCount, priceSym, ru);
  };
  const liq = state.tradeLiq as PanelViewData | null;
  const liqItems = (liq && Array.isArray(liq.items) ? liq.items : []) as PanelRecord[];
  const liqMeta = (liq && liq.meta ? liq.meta : {}) as PanelRecord;
  const heldMillisFromRow = Math.round(Number(m.held_shares || 0) * 1000);
  const maxItemMillis = liqItems.reduce((mx, p) => Math.max(mx, Number(p.qty_millis || 0)), 0);
  const sellableMillis = liqMeta.sellable_millis !== undefined
    ? Number(liqMeta.sellable_millis)
    : (maxItemMillis > 0 ? maxItemMillis : heldMillisFromRow);
  const sellBtns = sellableMillis > 0
    ? [10, 25, 50, 100].map((pct) => {
      const millis = pct === 100 ? sellableMillis : Math.max(1, Math.floor((sellableMillis * pct) / 100));
      return `<button class="${btnClass()}" data-sell-pct="${pct}" data-sell-millis="${millis}" type="button">${esc(ru ? 'Продать' : 'Sell')} ${pct}% · ${esc(fmtEstCost(millis / 1000))}</button>`;
    }).join('')
    : `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет акций для продажи.' : 'No sellable shares held.')}</span>`;
  const maxSellShares = Math.round((sellableMillis / 1000) * 1000) / 1000;
  const customSellRow = sellableMillis > 0 ? `
      <div class="${TW.formRow}">
        <label class="${TW.fieldLabel}" for="trade-sell-qty"><span>${esc(ru ? 'Продать шт. (дробные)' : 'Custom Shares to Sell')}</span>
          <input id="trade-sell-qty" class="${cx(TW.textInput, TW.num)}" type="number" min="0.01" max="${maxSellShares}" step="0.25" value="${Math.min(1, maxSellShares)}">
        </label>
        <button id="btn-trade-sell-custom" class="${btnClass({ variant: 'secondary' })}" type="button">${esc(ru ? 'Продать шт.' : 'Sell Shares')}</button>
      </div>` : '';

  const footerHTML = `
    <button id="btn-close-ticket" class="${btnClass()}" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    <button id="btn-trade-buy" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Купить акции' : 'Buy Shares')}</button>`;

  targetBox.innerHTML = `
    <div id="trade-ticket-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.kvRow}">
        <strong><span data-ticker="1">${esc(m.ticker || humanizeEnum(m.sector_id))}</span> · ${esc(m.name)}</strong>
        <span class="${TW.actionRow}">
          <span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy.code)}</span>
          <span class="${pillClass({ tone: 'accent', extra: TW.num })}">${esc(formatMoney(m.price))}</span>
        </span>
      </div>
      <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}">
        <span>${esc(ru ? 'В портфеле' : 'Held')}: <strong class="${TW.num}">${esc(m.held_shares || 0)}</strong></span>
        <span>${esc(ru ? 'Доступно' : 'Available Cash')}: <strong class="${TW.num}">${esc(formatMoney((pf.total_cash_reserve || ov.cash_local) as MoneyLike | null | undefined))}</strong></span>
      </div>
      <label class="${TW.fieldLabel}" for="trade-buy-qty"><span>${esc(ru ? 'Количество акций (поддерживаются дробные)' : 'Shares to Buy (fractional supported)')}</span>
        <input id="trade-buy-qty" class="${cx(TW.textInput, TW.num)}" type="number" min="0.01" step="0.25" value="1">
      </label>
      <div class="${cx(TW.kvRow, TW.smallNote)}">
        <span class="${TW.muted}">${esc(ru ? 'Расчётная стоимость' : 'Estimated Cost')}</span>
        <strong id="trade-est-cost" class="${TW.num}">${esc(formatMoney(m.price))}</strong>
      </div>
      <div id="trade-preview-box" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт эффекта сделки…' : 'Calculating order preview…')}</div>
      ${useModal && modalFoot ? '' : modalFooter(footerHTML, '')}
    </div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Продажа позиции' : 'Sell Position')}</div>
      <div class="${TW.actionRow}">${sellBtns}</div>
      ${customSellRow}
    </div>`;

  if (useModal && modalFoot) {
    modalFoot.classList.remove('hidden');
    modalFoot.innerHTML = footerHTML;
  }

  const errEl = targetBox.querySelector<HTMLElement>('#trade-ticket-error');
  const qtyEl = targetBox.querySelector<HTMLInputElement>('#trade-buy-qty');
  const estCostEl = targetBox.querySelector<HTMLElement>('#trade-est-cost');
  const prevBox = targetBox.querySelector<HTMLElement>('#trade-preview-box');

  const parseShareOrder = (): { shares: number; millis: number } => {
    const raw = Number((qtyEl && qtyEl.value) || '1');
    const shares = Number.isFinite(raw) && raw >= 0.01 ? Math.round(raw * 1000) / 1000 : 0.01;
    const millis = Math.max(10, Math.round(shares * 1000));
    return { shares, millis };
  };

  const refreshTradePreview = async (): Promise<void> => {
    const { shares, millis } = parseShareOrder();
    if (estCostEl) {
      estCostEl.textContent = fmtEstCost(shares);
    }
    if (!prevBox) return;
    try {
      const res = await rpc<ActionPreviewLike>('sim.preview', {
        lang: state.lang,
        type: 'buy_asset',
        payload: { market_id: Number(m.entity_id), millis },
      });
      prevBox.innerHTML = renderPreviewSummaryHTML(res, state.lang);
    } catch {
      prevBox.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
    }
  };
  if (qtyEl) qtyEl.addEventListener('input', () => void refreshTradePreview());
  void refreshTradePreview();

  const closeTicket = (): void => {
    state.tradeMarket = null;
    state.tradeLiq = null;
    if (useModal && dlg && dlg.open) dlg.close();
    if (inlineBox) inlineBox.classList.add('hidden');
  };
  const rootForBtns: HTMLElement = (useModal && modalFoot) ? modalFoot : targetBox;
  const closeBtn = rootForBtns.querySelector('#btn-close-ticket');
  if (closeBtn) closeBtn.addEventListener('click', closeTicket);
  const buyBtn = rootForBtns.querySelector<HTMLButtonElement>('#btn-trade-buy');
  if (buyBtn && onApply) {
    buyBtn.addEventListener('click', async () => {
      const { millis } = parseShareOrder();
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'buy_asset',
        { market_id: Number(m.entity_id), millis },
        { errorEl: errEl, submitBtn: buyBtn, closeOnSuccess: false },
      );
      if (ok) closeTicket();
    });
  }
  targetBox.querySelectorAll<HTMLButtonElement>('[data-sell-millis]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      if (!onApply) return;
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'sell_asset',
        { market_id: Number(m.entity_id), millis: Number(btn.dataset.sellMillis) },
        { errorEl: errEl, submitBtn: btn, closeOnSuccess: false },
      );
      if (ok) closeTicket();
    });
  });
  const customSellBtn = targetBox.querySelector<HTMLButtonElement>('#btn-trade-sell-custom');
  const sellQtyEl = targetBox.querySelector<HTMLInputElement>('#trade-sell-qty');
  if (customSellBtn && sellQtyEl && onApply) {
    customSellBtn.addEventListener('click', async () => {
      const raw = Number(sellQtyEl.value || '0');
      const millis = Math.min(sellableMillis, Math.max(10, Math.round((Number.isFinite(raw) ? raw : 0) * 1000)));
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'sell_asset',
        { market_id: Number(m.entity_id), millis },
        { errorEl: errEl, submitBtn: customSellBtn, closeOnSuccess: false },
      );
      if (ok) closeTicket();
    });
  }
  if (useModal && dlg && !dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

export function openAutoInvestModal(onApply: PanelApplyFn): void {
  const dlg = $('dlg-auto-invest') as HTMLDialogElement | null;
  const body = $('auto-invest-modal-body');
  const foot = $('auto-invest-modal-foot');
  const titleEl = $('dlg-auto-invest-title');
  if (!dlg || !body) return;
  const ru = state.lang === 'ru';
  const aiMode = state.autoInvestMode || 'off';
  const aiBasis = state.autoInvestBasis || 'net_income';
  const aiPct = Number(state.autoInvestPct || 15);
  const aiRes = Number(state.autoInvestReserveMonths || 6);
  if (titleEl) titleEl.textContent = ru ? 'Автоинвестирование (DCA)' : 'Automated Monthly Investing (DCA)';

  const aiFootHTML = `
        <button class="${btnClass()}" data-close="dlg-auto-invest" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-ai-save" class="${btnClass({ variant: 'primary' })}" type="button">${icon('check', TW.icoXs)} ${esc(ru ? 'Сохранить правило' : 'Save Rule')}</button>`;
  body.innerHTML = `
    <div id="ai-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
      ? 'Настройте автоматическое ежемесячное инвестирование и пополнение кэш-резерва. Комиссия робо-советника — 0.75% за каждый авто-ордер; если кэш падает ниже 75% подушки (или появляются просрочки), акции автоматически продаются для пополнения кэша.'
      : 'Configure automated monthly investing and cash-reserve protection. Robo-advisor fee is 0.75% per automated order; if liquid cash drops below 75% of your reserve floor (or arrears occur), equities are automatically sold to refill cash.')}</div>
    <div class="${TW.formStack}">
      <label class="${TW.fieldLabel}" for="ai-mode-sel"><span>${esc(ru ? 'Портфель' : 'Target Strategy')}</span>
        <select id="ai-mode-sel" class="${TW.selectInput}">
          <option value="off" ${aiMode === 'off' ? 'selected' : ''}>${esc(ru ? 'Выключено' : 'Off')}</option>
          <option value="bonds" ${aiMode === 'bonds' ? 'selected' : ''}>${esc(ru ? 'Надёжные облигации' : 'Safe Sovereign Bonds')}</option>
          <option value="index" ${aiMode === 'index' ? 'selected' : ''}>${esc(ru ? 'Индексный фонд' : 'Broad Index Fund')}</option>
          <option value="tech" ${aiMode === 'tech' ? 'selected' : ''}>${esc(ru ? 'Технологии и рост' : 'Tech / Growth')}</option>
          <option value="balanced_50_50" ${aiMode === 'balanced_50_50' ? 'selected' : ''}>${esc(ru ? 'Сбалансированный 50/50' : 'Balanced 50/50')}</option>
        </select>
      </label>
      <label class="${TW.fieldLabel}" for="ai-basis-sel"><span>${esc(ru ? 'База расчёта' : 'Funding Basis')}</span>
        <select id="ai-basis-sel" class="${TW.selectInput}">
          <option value="net_income" ${aiBasis === 'net_income' ? 'selected' : ''}>${esc(ru ? '% от чистого дохода' : '% of Net Income')}</option>
          <option value="cash_surplus" ${aiBasis === 'cash_surplus' ? 'selected' : ''}>${esc(ru ? '% от свободного кэша' : '% of Cash Above Reserve')}</option>
        </select>
      </label>
      <div class="${TW.cardGrid2}">
        <label class="${TW.fieldLabel}" for="ai-pct-sel"><span>${esc(ru ? 'Доля взноса' : 'Allocation %')}</span>
          <select id="ai-pct-sel" class="${TW.selectInput}">
            ${[5, 10, 15, 25, 50, 75].map((p) => `<option value="${p}" ${aiPct === p ? 'selected' : ''}>${p}%</option>`).join('')}
          </select>
        </label>
        <label class="${TW.fieldLabel}" for="ai-res-sel"><span>${esc(ru ? 'Подушка безопасности' : 'Emergency Reserve')}</span>
          <select id="ai-res-sel" class="${TW.selectInput}">
            ${[3, 6, 12, 24].map((r) => `<option value="${r}" ${aiRes === r ? 'selected' : ''}>${esc(ru ? `${r} мес. расходов` : `${r}m Expenses`)}</option>`).join('')}
          </select>
        </label>
      </div>
      ${foot ? '' : modalFooter(aiFootHTML, '')}
    </div>`;
  if (foot) foot.innerHTML = aiFootHTML;
  const footScope: HTMLElement = foot || body;

  const closeBtn = footScope.querySelector('[data-close="dlg-auto-invest"]');
  if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
  const errEl = body.querySelector<HTMLElement>('#ai-modal-error');
  const saveAIBtn = footScope.querySelector<HTMLButtonElement>('#btn-ai-save');
  if (saveAIBtn && onApply) {
    saveAIBtn.addEventListener('click', async () => {
      const modeSel = body.querySelector<HTMLSelectElement>('#ai-mode-sel');
      const basisSel = body.querySelector<HTMLSelectElement>('#ai-basis-sel');
      const pctSel = body.querySelector<HTMLSelectElement>('#ai-pct-sel');
      const resSel = body.querySelector<HTMLSelectElement>('#ai-res-sel');
      const mode = (modeSel && modeSel.value) || 'off';
      const basis = (basisSel && basisSel.value) || 'net_income';
      const pct = Number((pctSel && pctSel.value) || 15);
      const reserve = Number((resSel && resSel.value) || 6);
      state.autoInvestMode = mode;
      state.autoInvestBasis = basis;
      state.autoInvestPct = pct;
      state.autoInvestReserveMonths = reserve;
      await submitModalCommand(
        dlg,
        onApply,
        '__save_prefs__',
        {
          auto_invest_mode: mode,
          auto_invest_basis: basis,
          auto_invest_pct: pct,
          auto_invest_reserve_months: reserve,
        },
        { errorEl: errEl, submitBtn: saveAIBtn },
      );
    });
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

// 5B.3 Exchange / Brokerage Terminal + Display-First Auto-Invest Summary Card (PT-20 / SYS-02 / UP-26)
export function renderFullMarkets(
  pf: PortfolioDTO | PanelRecord | null | undefined,
  markets: readonly MarketRowDTO[] | null | undefined,
  extData: PanelViewData | null | undefined,
  onSelectTrade: ((market: MarketRowDTO) => void) | null | undefined,
  onApply: PanelApplyFn,
): void {
  const ru = state.lang === 'ru';
  const vis = ((state.bundle && state.bundle.ui_visibility) || {}) as PanelRecord;
  const pfRec = (pf || {}) as PanelRecord;
  const debtRes = pfRec.total_debt_reserve as PanelRecord | undefined;
  const hasDebt = vis.show_total_debt !== false && Number((debtRes && (debtRes.minor_units || debtRes.minor)) || 0) > 0;
  const sum = $('portfolio-summary');
  if (sum) {
    sum.innerHTML = [
      kpi({ label: t('top.networth'), value: formatMoney(pfRec.net_worth_reserve as MoneyLike | null | undefined), tone: 'pos' }),
      kpi({ label: t('money.cash'), value: formatMoney(pfRec.total_cash_reserve as MoneyLike | null | undefined) }),
      kpi({ label: t('money.portfolio'), value: formatMoney(pfRec.total_equity_value as MoneyLike | null | undefined), tone: TW.accent }),
      hasDebt ? kpi({ label: t('money.debt'), value: formatMoney(pfRec.total_debt_reserve as MoneyLike | null | undefined), tone: 'warn' }) : '',
    ].filter(Boolean).join('');
  }
  renderTradeTicket(onApply);
  const tbl = $('markets-full-table');
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const aiMode = state.autoInvestMode || 'off';
  const aiBasis = state.autoInvestBasis || 'net_income';
  const aiPct = Number(state.autoInvestPct || 15);
  const aiRes = Number(state.autoInvestReserveMonths || 6);
  const modeLabels: Record<string, string> = {
    off: ru ? 'Выключено' : 'Off',
    bonds: ru ? 'Надёжные облигации' : 'Safe Sovereign Bonds',
    index: ru ? 'Индексный фонд' : 'Broad Index Fund',
    tech: ru ? 'Технологии и рост' : 'Tech / Growth',
    balanced_50_50: ru ? 'Сбалансированный 50/50' : 'Balanced 50/50',
  };
  const basisLabel = aiBasis === 'cash_surplus'
    ? (ru ? 'от свободного кэша' : 'of surplus cash')
    : (ru ? 'от чистого дохода' : 'of net income');

  const autoInvestHTML = age >= 18 ? `
    <div class="${cx(TW.card, TW.autoInvestSummary, aiMode !== 'off' && 'is-active')}" id="auto-invest-card">
      <div class="${TW.sectionHeaderRow}">
        <div class="${TW.kvLblWithTip}">
          <strong class="${TW.cardTitle}">${icon('chart', TW.icoXs)} ${esc(ru ? 'Автоинвестирование (DCA)' : 'Automated Investing (DCA)')}</strong>
          ${infoPopover({
            label: ru ? 'Автоинвестирование (DCA)' : 'Dollar-Cost Averaging (Auto-Invest)',
            what: ru ? 'Автоматически направляет заданную долю дохода или свободного кэша на рынок каждый месяц.' : 'Automatically allocates a set share of net income or surplus cash into chosen assets each month.',
            formula: ru ? 'Ежемесячный взнос после сохранения резервной подушки расходов.' : 'Monthly allocation executed above your emergency reserve floor.',
            improve: ru ? 'Сохраняет подушку безопасности и снижает риск неудачного времени входа.' : 'Maintains your emergency reserve while building long-term compounding wealth.',
          })}
          <span class="${pillClass({ tone: aiMode !== 'off' ? 'pos' : '' })}">${esc(aiMode !== 'off' ? `${modeLabels[aiMode] || aiMode} · ${aiPct}% ${basisLabel}` : (ru ? 'Выкл.' : 'Off'))}</span>
        </div>
        <button id="btn-open-auto-invest" class="${btnClass({ variant: aiMode === 'off' ? 'secondary' : 'primary' })}" type="button">${esc(ru ? 'Настроить' : 'Configure')}</button>
      </div>
      ${aiMode !== 'off' ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? `Подушка безопасности: ${aiRes} мес. расходов · Комиссия робо-советника 0.75% · Автопродажа акций при кэше < 75% резерва` : `Emergency Reserve: ${aiRes}m expenses · 0.75% robo-advisor fee · Auto-sells equities if cash < 75% reserve`)}</div>` : ''}
    </div>` : '';

  if (tbl) {
    const allMkts = Array.isArray(markets) ? markets : [];
    const hasAnyHeld = allMkts.some((m) => Number(m.held_shares || 0) > 0);
    const sectors = Array.from(new Set(allMkts.map((m) => m.sector_id).filter(Boolean))).sort();
    const curSector = state.marketsSectorFilter || 'all';
    const curSort = state.marketsSortBy || 'ticker';
    const viewMkts = curSector === 'all' ? allMkts.slice() : allMkts.filter((m) => m.sector_id === curSector);
    viewMkts.sort((a, b) => {
      if (curSort === 'change_desc') return Number(b.change_1m_pct || 0) - Number(a.change_1m_pct || 0);
      if (curSort === 'held_desc') return Number(b.held_shares || 0) - Number(a.held_shares || 0);
      return String(a.ticker || a.sector_id || '').localeCompare(String(b.ticker || b.sector_id || ''));
    });
    const secRu: Record<string, string> = {
      tech: 'Технологии', energy: 'Энергетика', finance: 'Финансы', real_estate: 'Недвижимость',
      consumer: 'Потребительский сектор', defense: 'Оборона', healthcare: 'Здравоохранение', legal: 'Юриспруденция',
      etf_world: 'Глобальный ETF мира', etf_us500: 'ETF США 500', etf_eu: 'ETF Европы', etf_apac: 'ETF Азии и Тихоокеанья',
      etf_em: 'ETF развивающихся рынков', etf_domestic: 'Национальные индексные ETF',
      etf_balanced_6040: 'Сбалансированный фонд 60/40', etf_target_date_2050: 'Фонд целевой даты 2050',
      reit_domestic: 'Внутренние фонды REIT', reit_global: 'Глобальный фонд REIT',
      gold: 'Физическое золото', commodities: 'Сырьевые товары', crypto_majors: 'Крупные криптовалюты',
    };
    const locSector = (s: string): string => (ru ? (secRu[String(s || '').toLowerCase()] || humanizeEnum(s)) : humanizeEnum(s));
    const rows = viewMkts.slice(0, 60).map((m) => {
      const origIdx = allMkts.indexOf(m);
      const ch = Number(m.change_1m_pct || 0);
      const cls = ch >= 0 ? TW.pos : TW.neg;
      const trendPts = ch >= 0 ? '2,14 14,11 26,12 38,5 50,3' : '2,4 14,7 26,6 38,12 50,14';
      const sparkSVG = `<svg class="${TW.mktMiniSpark}" viewBox="0 0 52 18" width="40" height="16" aria-hidden="true"><polyline fill="none" stroke="${ch >= 0 ? 'var(--positive)' : 'var(--negative)'}" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" points="${trendPts}"/></svg>`;
      const tickerLabel = m.ticker || locSector(m.sector_id);
      const mktCountry = resolveCountryName(m.country_iso3, ru ? 'Глобальный' : 'Global');
      return `<tr>
        <td>
          <div class="mkt-inst-cell" title="${esc(`${m.name} · ${mktCountry}`)}">
            <span class="${TW.mktTickerBadge}"${m.ticker ? ' data-ticker="1"' : ''}>${esc(tickerLabel)}</span>
            <span class="${TW.mktInstName}">${esc(m.name)}</span>
          </div>
        </td>
        <td class="${TW.num}">${esc(formatMoney(m.price))}</td>
        <td class="${cx(TW.num, cls)}">${ch >= 0 ? '+' : ''}${ch.toFixed(2)}%</td>
        <td>${sparkSVG}</td>
        <td class="${cx(TW.num, TW.bold)}">${esc(m.held_shares || 0)}</td>
        <td>${age >= 18 ? `<button class="${btnClass({ variant: 'primary', compact: true })}" data-trade-idx="${origIdx}" type="button">${esc(ru ? 'Торговать' : 'Trade')}</button>` : `<span class="${cx(TW.muted, TW.smallNote)}">18+</span>`}</td>
      </tr>`;
    }).join('');
    tbl.innerHTML = `
      ${autoInvestHTML}
      ${card({
        title: esc(ru ? 'Биржевой терминал · Акции и ETF' : 'Exchange Terminal · Equities & ETFs'),
        actionsHtml: `
          <div class="${TW.formRow}">
            <select id="markets-sector-filter" class="${TW.compactSelect}" data-filter-control="true" aria-label="${esc(ru ? 'Фильтр по сектору' : 'Sector Filter')}">
              <option value="all" ${curSector === 'all' ? 'selected' : ''}>${esc(ru ? 'Все секторы' : 'All Sectors')}</option>
              ${sectors.map((s) => `<option value="${esc(s)}" ${curSector === s ? 'selected' : ''}>${esc(locSector(s))}</option>`).join('')}
            </select>
            <select id="markets-sort-sel" class="${TW.compactSelect}" data-filter-control="true" aria-label="${esc(ru ? 'Сортировка рынков' : 'Sort Markets')}">
              <option value="ticker" ${curSort === 'ticker' ? 'selected' : ''}>${esc(ru ? 'По тикеру' : 'Sort: Ticker')}</option>
              <option value="change_desc" ${curSort === 'change_desc' ? 'selected' : ''}>${esc(ru ? 'По росту 1M %' : 'Sort: 1M %')}</option>
              <option value="held_desc" ${curSort === 'held_desc' ? 'selected' : ''}>${esc(ru ? 'По доле в портфеле' : 'Sort: Held')}</option>
            </select>
            ${age >= 18 && hasAnyHeld ? `<button id="btn-sell-pct-assets" class="${btnClass({ variant: 'secondary' })}" type="button">${esc(ru ? 'Продать %…' : 'Sell %…')}</button><button id="btn-sell-all-assets" class="${btnClass({ variant: 'danger' })}" type="button">${esc(ru ? 'Продать все акции' : 'Sell All Assets')}</button>` : ''}
          </div>`,
        bodyHtml: dataTable({
          columns: [
            { label: ru ? 'Инструмент' : 'Instrument' },
            { label: ru ? 'Цена' : 'Price', num: true },
            { label: '1M %', num: true },
            { label: ru ? 'Тренд' : 'Trend' },
            { label: ru ? 'Шт.' : 'Qty', num: true },
            { label: ru ? 'Сделка' : 'Trade' },
          ],
          rowsHtml: rows,
          tableClass: 'data-table mkt-table',
          emptyHtml: emptyState({ iconId: 'i-chart', title: ru ? 'Нет доступных инструментов' : 'No Market Instruments', description: ru ? 'По выбранному фильтру инструменты не найдены.' : 'No instruments match the selected filter.' }),
        }),
      })}`;
    const openAIBtn = tbl.querySelector('#btn-open-auto-invest');
    if (openAIBtn) {
      openAIBtn.addEventListener('click', () => openAutoInvestModal(onApply));
    }
    const secSel = tbl.querySelector<HTMLSelectElement>('#markets-sector-filter');
    if (secSel) {
      secSel.addEventListener('change', () => {
        state.marketsSectorFilter = secSel.value || 'all';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sortSel = tbl.querySelector<HTMLSelectElement>('#markets-sort-sel');
    if (sortSel) {
      sortSel.addEventListener('change', () => {
        state.marketsSortBy = sortSel.value || 'ticker';
        renderFullMarkets(pf, markets, extData, onSelectTrade, onApply);
      });
    }
    const sellPctBtn = tbl.querySelector('#btn-sell-pct-assets');
    if (sellPctBtn && onApply) {
      sellPctBtn.addEventListener('click', () => {
        openSellPctModal(allMkts, curSector, curSector === 'all' ? '' : locSector(curSector), onApply);
      });
    }
    const sellAllBtn = tbl.querySelector('#btn-sell-all-assets');
    if (sellAllBtn && onApply) {
      sellAllBtn.addEventListener('click', async () => {
        const ok = await confirmDialog({
          title: ru ? 'Продать все акции?' : 'Sell All Market Assets?',
          message: ru ? 'Все открытые позиции на фондовом рынке будут ликвидированы по текущей цене.' : 'All held market positions will be liquidated at current market prices.',
          confirmLabel: ru ? 'Продать всё' : 'Sell All',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (!ok) return;
        const sector_id = state.marketsSectorFilter && state.marketsSectorFilter !== 'all' ? state.marketsSectorFilter : '';
        void onApply('modern:sell_all_assets', sector_id ? { sector_id } : {});
      });
    }
    if (onSelectTrade) {
      tbl.querySelectorAll<HTMLElement>('[data-trade-idx]').forEach((btn) => {
        btn.addEventListener('click', () => onSelectTrade(allMkts[Number(btn.dataset.tradeIdx)]));
      });
    }
  }
  const extWrap = $('markets-extended-wrap');
  if (extWrap) {
    extWrap.innerHTML = renderExtendedMarketsSection(extData, onApply);
    bindExtendedMarketsEvents(extWrap, onApply);
  }
}
