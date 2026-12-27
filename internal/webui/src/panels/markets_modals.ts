/* Brokerage Trade Ticket, Auto-Invest Modal & Full Markets Terminal */

import { state, $ } from '../state.js';
import { formatMoney, esc } from '../format.js';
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
} from '../ui_kit.js';
import { resolveCountryName } from './center_shared.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import type { ActionPreviewLike, MoneyLike } from '../types/app.js';
import type { MarketRowDTO, PanelApplyFn, PanelRecord, PanelViewData, PortfolioDTO } from '../types/panels.js';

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
  const mPrice = m.price as unknown as PanelRecord | undefined;
  const mDisplay = mPrice && mPrice.display as PanelRecord | undefined;
  const priceObj = (mDisplay && mDisplay.minor_units ? mDisplay : (mPrice || {})) as PanelRecord;
  const cashLocal = ov.cash_local as PanelRecord | undefined;
  const activeCcy = String(priceObj.currency || (mPrice && mPrice.currency) || (cashLocal && cashLocal.currency) || ov.currency || 'USD').toUpperCase();
  const priceSym = String(priceObj.symbol || (activeCcy === 'EUR' ? '€' : activeCcy === 'GBP' ? '£' : activeCcy === 'JPY' ? '¥' : '$'));
  const unitPriceMinor = Number(priceObj.minor_units ?? priceObj.minor ?? 0);
  const fmtEstCost = (sharesCount: number): string => {
    if (unitPriceMinor <= 0) return formatMoney(m.price);
    const totalMajor = (unitPriceMinor * sharesCount) / 100;
    return `${priceSym}${totalMajor.toLocaleString(ru ? 'ru-RU' : 'en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
  };
  const liq = state.tradeLiq as PanelViewData | null;
  const liqItems = (liq && Array.isArray(liq.items) ? liq.items : []) as PanelRecord[];
  const sellBtns = liqItems.length
    ? liqItems.map((p) => `<button class="${btnClass()}" data-sell-millis="${esc(String(p.qty_millis))}" type="button">${esc(ru ? 'Продать' : 'Sell')} ${esc(p.label)} · ${esc(p.gross_text || '')}</button>`).join('')
    : `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет акций для продажи.' : 'No sellable shares held.')}</span>`;

  const footerHTML = `
    <button id="btn-close-ticket" class="${btnClass()}" type="button">${esc(ru ? 'Закрыть' : 'Close')}</button>
    <button id="btn-trade-buy" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Купить акции' : 'Buy Shares')}</button>`;

  targetBox.innerHTML = `
    <div id="trade-ticket-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.kvRow}">
        <strong><span data-ticker="1">${esc(m.ticker || humanizeEnum(m.sector_id))}</span> · ${esc(m.name)}</strong>
        <span class="${pillClass({ tone: 'accent', extra: TW.num })}">${esc(formatMoney(m.price))}</span>
      </div>
      <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}">
        <span>${esc(ru ? 'В портфеле' : 'Held')}: <strong class="${TW.num}">${esc(m.held_shares || 0)}</strong></span>
        <span>${esc(ru ? 'Доступно' : 'Available Cash')}: <strong class="${TW.num}">${esc(formatMoney((pf.total_cash_reserve || ov.cash_local) as MoneyLike | null | undefined))}</strong></span>
      </div>
      <label class="${TW.fieldLabel}" for="trade-buy-qty"><span>${esc(ru ? 'Количество акций' : 'Shares to Buy')}</span>
        <input id="trade-buy-qty" class="${cx(TW.textInput, TW.num)}" type="number" min="1" step="1" value="1">
      </label>
      <div class="${cx(TW.kvRow, TW.smallNote)}">
        <span class="${TW.muted}">${esc(ru ? 'Расчётная стоимость' : 'Estimated Cost')}</span>
        <strong id="trade-est-cost" class="${TW.num}">${esc(formatMoney(m.price))}</strong>
      </div>
      <div id="trade-preview-box" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт эффекта сделки…' : 'Calculating order preview…')}</div>
      ${useModal && modalFoot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">${footerHTML}</div>`}
    </div>
    <div class="${cx(TW.subCard, TW.formStack)}">
      <div class="${TW.sectionTitle}">${esc(ru ? 'Продажа позиции' : 'Sell Position')}</div>
      <div class="${TW.actionRow}">${sellBtns}</div>
    </div>`;

  if (useModal && modalFoot) {
    modalFoot.classList.remove('hidden');
    modalFoot.innerHTML = footerHTML;
  }

  const errEl = targetBox.querySelector<HTMLElement>('#trade-ticket-error');
  const qtyEl = targetBox.querySelector<HTMLInputElement>('#trade-buy-qty');
  const estCostEl = targetBox.querySelector<HTMLElement>('#trade-est-cost');
  const prevBox = targetBox.querySelector<HTMLElement>('#trade-preview-box');

  const refreshTradePreview = async (): Promise<void> => {
    const shares = Math.max(1, parseInt((qtyEl && qtyEl.value) || '1', 10));
    if (estCostEl) {
      estCostEl.textContent = fmtEstCost(shares);
    }
    if (!prevBox) return;
    try {
      const res = await rpc<ActionPreviewLike>('sim.preview', {
        lang: state.lang,
        type: 'buy_asset',
        payload: { market_id: Number(m.entity_id), millis: shares * 1000 },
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
      const shares = Math.max(1, parseInt((qtyEl && qtyEl.value) || '1', 10));
      const ok = await submitModalCommand(
        useModal ? dlg : null,
        onApply,
        'buy_asset',
        { market_id: Number(m.entity_id), millis: shares * 1000 },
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
      ? 'Настройте автоматическое ежемесячное пополнение инвестиционного портфеля с сохранением подушки безопасности.'
      : 'Configure automated monthly market contributions while preserving your emergency cash reserve.')}</div>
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
      ${foot ? '' : `<div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">${aiFootHTML}</div>`}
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
    sum.innerHTML = `
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('top.networth'))}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(formatMoney(pfRec.net_worth_reserve as MoneyLike | null | undefined))}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('money.cash'))}</div><div class="${TW.kpiVal}">${esc(formatMoney(pfRec.total_cash_reserve as MoneyLike | null | undefined))}</div></div>
      <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('money.portfolio'))}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(formatMoney(pfRec.total_equity_value as MoneyLike | null | undefined))}</div></div>
      ${hasDebt ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(t('money.debt'))}</div><div class="${cx(TW.kpiVal, TW.warn)}">${esc(formatMoney(pfRec.total_debt_reserve as MoneyLike | null | undefined))}</div></div>` : ''}`;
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
      ${aiMode !== 'off' ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? `Подушка безопасности: ${aiRes} мес. расходов` : `Emergency Reserve: ${aiRes}m expenses`)}</div>` : ''}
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
      <div class="card">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${esc(ru ? 'Биржевой терминал · Акции и ETF' : 'Exchange Terminal · Equities & ETFs')}</strong>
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
            ${age >= 18 && hasAnyHeld ? `<button id="btn-sell-all-assets" class="${btnClass({ variant: 'danger' })}" type="button">${esc(ru ? 'Продать все акции' : 'Sell All Assets')}</button>` : ''}
          </div>
        </div>
        ${rows ? `<div class="${TW.dataTableWrap}"><table class="data-table mkt-table"><thead><tr><th>${esc(ru ? 'Инструмент' : 'Instrument')}</th><th class="${TW.num}">${esc(ru ? 'Цена' : 'Price')}</th><th class="${TW.num}">1M %</th><th>${esc(ru ? 'Тренд' : 'Trend')}</th><th class="${TW.num}">${esc(ru ? 'Шт.' : 'Qty')}</th><th>${esc(ru ? 'Сделка' : 'Trade')}</th></tr></thead><tbody>${rows}</tbody></table></div>` : emptyState({ iconId: 'i-chart', title: ru ? 'Нет доступных инструментов' : 'No Market Instruments', description: ru ? 'По выбранному фильтру инструменты не найдены.' : 'No instruments match the selected filter.' })}
      </div>`;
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
