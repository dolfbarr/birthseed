/* Money & Wealth Workspace Group Renderer (Stitch Business Command Center v4.8.0) */

import { state, $ } from '../state.js';
import {
  formatMoney,
  esc,
  safeDisplayBigInt,
  formatBigIntMinor,
  resolveActiveDisplayCurrency,
  displayMajorToNativeMinor,
  formatDisplayAmountMajor,
  type DisplayCurrencySpec,
} from '../format.js';
import { rpc } from '../rpc.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import { renderCashflowAndTaxView, renderBalanceAndLoansView } from '../render_money.js';
import { renderCapitalPanel } from '../render_capital.js';
import { renderPowerPanel } from '../render_power.js';
import {
  emptyState,
  gatedActionButton,
  confirmDialog,
  openAmountPickerModal,
  submitModalCommand,
  dataTable,
  kpi,
  kpiStrip,
  card,
  segmentedControl,
  kvRow,
  ensureModalDialog,
  modalFooter,
  setModalError,
  renderPreviewSummaryHTML,
} from '../ui_kit.js';
import { buildAvailabilityMap, resolveCountryName } from './center_shared.js';
import { TW, btnClass, pillClass, cx } from '../tw_classes.js';
import { renderFullMarkets } from './markets_modals.js';
import { openHospitalityModal } from './world_modals.js';
import type { ActionPreviewLike, MoneyLike } from '../types/app.js';
import type {
  DomainViewsMap,
  MarketRowDTO,
  PanelApplyFn,
  PanelRecord,
  PanelViewData,
  PortfolioDTO,
  ProfileExtraOptions,
} from '../types/panels.js';

const COCKPIT_TABS = ['ops', 'capital', 'rd', 'growth', 'exit'] as const;
type CockpitTabKey = (typeof COCKPIT_TABS)[number];

const normTab = (raw: string | undefined): CockpitTabKey =>
  ((COCKPIT_TABS as readonly string[]).includes(String(raw || '')) ? (raw as CockpitTabKey) : 'ops');

const fmtSum = (sumMinor: bigint, sample: MoneyLike | null | undefined): string => {
  const s = formatBigIntMinor(sumMinor, sample, true);
  return s.startsWith('+') ? s.slice(1) : s;
};

const roleLbl = (role: string, ru: boolean): string => (
  role === 'exec_chair' ? (ru ? 'Исполн. пред.' : 'Exec Chair')
    : role === 'non_exec_chair' ? (ru ? 'Неисп. пред.' : 'Non-Exec Chair')
      : role === 'ousted' ? (ru ? 'Отстранён' : 'Ousted')
        : (ru ? 'Основатель-CEO' : 'Founder CEO')
);

const sliderRow = (id: string, label: string, valPct: number, maxPct: number, stepPct = 5): string =>
  `<div class="flex flex-col gap-1 min-w-0"><div class="${TW.kvRow}"><label class="${TW.smallNote}" for="${esc(id)}">${esc(label)}</label><span id="${esc(id)}-val" class="${cx(TW.num, TW.bold, TW.smallNote)}">${valPct}%</span></div><input id="${esc(id)}" class="w-full accent-accent" type="range" min="0" max="${maxPct}" step="${stepPct}" value="${valPct}"></div>`;

const subBox = (title: string, body: string, extraCls = ''): string =>
  `<div class="${cx(TW.subCard, TW.formStack, extraCls)}"><div class="${TW.sectionTitle}">${esc(title)}</div>${body}</div>`;

const snapPricing = (val: unknown): number =>
  [-0.2, -0.1, 0, 0.1, 0.2].reduce((best, c) => (Math.abs(c - Number(val ?? 0)) < Math.abs(best - Number(val ?? 0)) ? c : best), 0);

const numIn = (el: HTMLElement, sel: string, fb: number): number => Number(el.querySelector<HTMLInputElement>(sel)?.value || fb);
const strIn = (el: HTMLElement, sel: string, fb: string): string => el.querySelector<HTMLSelectElement>(sel)?.value || fb;

async function confirmAndExitBusiness(bid: number, onApply: PanelApplyFn, ru: boolean): Promise<void> {
  if (!onApply) return;
  const ok = await confirmDialog({
    title: ru ? 'Продать или закрыть бизнес?' : 'Exit Business?',
    message: ru ? 'Компания будет продана или ликвидирована, а ваша доля переведена в ликвидные средства.' : 'This venture will be exited and your owner equity settled to cash.',
    confirmLabel: ru ? 'Продать бизнес' : 'Exit Business',
    cancelLabel: ru ? 'Отмена' : 'Cancel',
    danger: true,
  });
  if (ok) void onApply('exit_business', { business_id: bid });
}

function bindStartBusinessButtons(el: HTMLElement, onApply: PanelApplyFn, extra?: ProfileExtraOptions): void {
  el.querySelectorAll('[data-biz-start]').forEach((btn) => btn.addEventListener('click', () => {
    if (extra && typeof extra.onOpenBusinessLaunch === 'function') {
      (extra.onOpenBusinessLaunch as () => void)();
      return;
    }
    const cityId = Number((((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord).city_id || 0);
    if (onApply) void onApply('start_business', { city_id: cityId, sector_id: 'tech', seed_capital: 2500000 });
  }));
}

function openSpinoutModal(patents: readonly PanelRecord[], ccy: DisplayCurrencySpec, onApply: PanelApplyFn): void {
  const ru = state.lang === 'ru';
  const dlg = ensureModalDialog('dlg-spinout-deeptech', ru ? 'Техно-спин-офф по патенту' : 'Spinout Deep-Tech Venture', { sizeClass: 'modal-narrow' });
  const body = $('dlg-spinout-deeptech-body');
  const foot = $('dlg-spinout-deeptech-foot');
  if (!dlg || !body) {
    if (onApply) void onApply('spinout_deep_tech', { patent_id: String((patents[0] && patents[0].id) || ''), seed_capital: 5000000 });
    return;
  }
  const cityId = Number((((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord).city_id || 0);
  body.innerHTML = `<div id="spinout-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    <label class="${TW.fieldLabel}" for="spinout-patent-sel"><span>${esc(ru ? 'Выданный патент' : 'Granted Patent')}</span><select id="spinout-patent-sel" class="${TW.selectInput}">${patents.map((p) => `<option value="${esc(p.id)}">${esc(p.title || p.id)}${p.sector_id ? ` · ${esc(humanizeEnum(p.sector_id))}` : ''}</option>`).join('')}</select></label>
    <label class="${TW.fieldLabel}" for="spinout-seed-amt"><span>${esc(ru ? `Стартовый капитал (${ccy.code})` : `Seed Capital (${ccy.code})`)}</span><input id="spinout-seed-amt" class="${cx(TW.textInput, TW.num)}" type="number" min="5000" step="5000" value="50000"></label>
    <label class="${TW.schemaFieldInline}" for="spinout-hire-gm"><input id="spinout-hire-gm" type="checkbox"><span>${esc(ru ? 'Нанять директора при запуске' : 'Hire General Manager at Launch')}</span></label>`;
  const fHtml = `<button class="${btnClass()}" data-close="dlg-spinout-deeptech" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button><button id="btn-spinout-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Запустить спин-офф' : 'Launch Spinout')}</button>`;
  if (foot) { foot.classList.remove('hidden'); foot.innerHTML = fHtml; } else body.innerHTML += modalFooter(fHtml, '');
  const scope = foot || body;
  scope.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => { if (dlg.open) dlg.close(); }));
  const subBtn = scope.querySelector<HTMLButtonElement>('#btn-spinout-submit');
  const errEl = body.querySelector<HTMLElement>('#spinout-modal-error');
  if (subBtn && onApply) {
    subBtn.addEventListener('click', () => {
      setModalError(errEl, '');
      void submitModalCommand(dlg, onApply, 'spinout_deep_tech', {
        patent_id: strIn(body, '#spinout-patent-sel', ''),
        city_id: cityId,
        seed_capital: displayMajorToNativeMinor(Math.max(1000, numIn(body, '#spinout-seed-amt', 50000)), ccy.displayPerLocalFx),
        hire_manager: Boolean(body.querySelector<HTMLInputElement>('#spinout-hire-gm')?.checked),
      }, { errorEl: errEl, submitBtn: subBtn });
    });
  }
  if (!dlg.open && typeof dlg.showModal === 'function') dlg.showModal();
}

function openOffshoreTransferModal(ccy: DisplayCurrencySpec, onApply: PanelApplyFn): void {
  const ru = state.lang === 'ru';
  const dlg = openAmountPickerModal({
    id: 'dlg-offshore-transfer',
    title: ru ? 'Офшорный перевод' : 'Offshore Transfer',
    subtitle: ru ? 'Выберите направление, юрисдикцию и сумму перевода.' : 'Choose transfer direction, jurisdiction, and amount.',
    currency: ccy.code,
    settlementCurrency: 'USD',
    fxDisplayPerSettlement: ccy.displayPerReserveFx,
    defaultMajor: 25000,
    minMajor: 1000,
    stepMajor: 1000,
    presets: [10000, 25000, 100000, 500000],
    extraFieldsHtml: `<div class="${TW.cardGrid2}">
      <label class="${TW.fieldLabel}" for="offshore-dir-sel"><span>${esc(ru ? 'Направление' : 'Direction')}</span>
        <select id="offshore-dir-sel" class="${TW.selectInput}"><option value="deposit">${esc(ru ? 'Внести в офшор' : 'Deposit Offshore')}</option><option value="withdraw">${esc(ru ? 'Вывести обратно' : 'Withdraw Back')}</option></select>
      </label>
      <label class="${TW.fieldLabel}" for="offshore-jur-sel"><span>${esc(ru ? 'Юрисдикция' : 'Jurisdiction')}</span>
        <select id="offshore-jur-sel" class="${TW.selectInput}">${['CHE', 'SGP', 'LUX', 'CYM', 'ARE'].map((iso) => `<option value="${iso}">${esc(resolveCountryName(iso))}</option>`).join('')}</select>
      </label></div>`,
    confirmLabel: ru ? 'Выполнить перевод' : 'Execute Transfer',
    buildPayload: (major, _minor, bodyEl) => ({
      direction: bodyEl.querySelector<HTMLSelectElement>('#offshore-dir-sel')?.value || 'deposit',
      amount_usd: displayMajorToNativeMinor(major, ccy.displayPerReserveFx),
      jurisdiction: bodyEl.querySelector<HTMLSelectElement>('#offshore-jur-sel')?.value || 'CHE',
    }),
    onPreview: (payload) => rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'offshore_transfer', payload }),
    onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'offshore_transfer', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
    lang: state.lang,
  });
  if (!dlg && onApply) void onApply('offshore_transfer', { direction: 'deposit', amount_usd: 2500000, jurisdiction: 'CHE' });
}

function renderPortfolioHeaderAndKpis(items: readonly PanelRecord[], taxOn: boolean, spinoutHTML: string, ru: boolean): string {
  const sumKey = (k: string): [bigint, MoneyLike | null] => {
    let sum = 0n;
    let sample: MoneyLike | null = null;
    for (const b of items) {
      const m = b[k] as MoneyLike | null | undefined;
      if (m && !sample) sample = m;
      sum += safeDisplayBigInt(m);
    }
    return [sum, sample];
  };
  const [eqSum, sEq] = sumKey('owner_equity');
  const [revSum, sRev] = sumKey('revenue');
  const [ebSum, sEb] = sumKey('trailing_ebitda');
  const [debtSum, sDebt] = sumKey('debt');
  const tranches = items.reduce((acc, b) => acc + Number(b.debt_tranches_count || (Array.isArray(b.debt_tranches) ? b.debt_tranches.length : 0)), 0);
  const margin = revSum > 0n ? ((Number(ebSum) / Number(revSum)) * 100).toFixed(1) : '';
  const fb = sEq || sRev || sEb || sDebt;
  return `<div class="${TW.sectionHeaderRow}"><div class="flex flex-col gap-0-5 min-w-0"><h2 class="font-serif text-display-sm font-semibold text-text m-0 leading-title">${esc(ru ? 'Бизнес-портфель' : 'Business Portfolio')}</h2><span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Управление компаниями, капиталом и операционной стратегией' : 'Active corporate holdings, governance, and capital allocation')}</span></div><div class="${TW.actionRow}"><button class="${btnClass({ activeToggle: taxOn })}" data-biz-global="set_tax_retainer" type="button"><span class="${taxOn ? TW.statusDotPos : TW.statusDot}" aria-hidden="true"></span><span>${esc(taxOn ? (ru ? 'Налоговый советник: вкл.' : 'Tax Advisor: On') : (ru ? 'Налоговый советник: выкл.' : 'Tax Advisor: Off'))}</span></button><button class="${btnClass()}" data-biz-global="offshore_transfer" type="button">${esc(ru ? 'Офшорный перевод' : 'Offshore Transfer')}</button>${spinoutHTML}<button class="${btnClass({ variant: 'primary' })}" data-biz-start="1" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Основать бизнес' : 'Found Business')}</button></div></div>${kpiStrip([
    kpi({ label: ru ? 'Доля владельца' : 'Owner Equity', value: fmtSum(eqSum, sEq || fb), sub: `${items.length} ${ru ? 'активн.' : 'active'}`, tone: eqSum > 0n ? 'pos' : '' }),
    kpi({ label: ru ? 'Выручка / мес.' : 'Monthly Revenue', value: fmtSum(revSum, sRev || fb), sub: ru ? `Компаний: ${items.length}` : `Across ${items.length} ${items.length === 1 ? 'venture' : 'ventures'}` }),
    kpi({ label: ru ? 'EBITDA (12м)' : 'Trailing EBITDA', value: fmtSum(ebSum, sEb || fb), sub: margin ? `${margin}% ${ru ? 'маржа' : 'margin'}` : (ru ? 'Операционная прибыль' : 'Operating margin'), tone: ebSum > 0n ? 'pos' : ebSum < 0n ? 'neg' : '' }),
    kpi({ label: ru ? 'Корпоративный долг' : 'Corporate Debt', value: fmtSum(debtSum, sDebt || fb), sub: tranches > 0 ? (ru ? `Траншей: ${tranches}` : `${tranches} active`) : (ru ? 'Без долга' : 'Debt-free'), tone: debtSum > 0n ? 'warn' : '' }),
  ], { cols: 4 })}`;
}

function renderVentureSelectorStrip(items: readonly PanelRecord[], activeBizId: number, ru: boolean): string {
  return `<div id="biz-venture-selector" class="grid grid-cols-1 md:grid-cols-2 gap-3 min-w-0">${items.map((b) => {
    const bid = Number(b.entity_id); const sel = bid === activeBizId;
    const eqPct = Math.round(Number(b.founder_equity_bps ?? 10000) / 100);
    return `<button class="${cx(TW.subCard, sel && TW.selectedCard, 'text-left text-text cursor-pointer hover:border-accent transition-colors')}" data-biz-select="${esc(bid)}" type="button" aria-pressed="${sel ? 'true' : 'false'}"><div class="${TW.kvRow}"><div class="flex flex-col gap-0-75 min-w-0"><div class="${TW.chipRow}"><strong class="font-serif text-title-sm font-semibold text-text">${esc(b.name)}</strong><span class="${pillClass({ tone: 'subtle' })}">${esc(b.archetype_text || humanizeEnum(b.archetype))}</span></div><div class="${cx(TW.muted, TW.smallNote, TW.chipRow)}">${b.city ? `<span>${esc(b.city)}</span>` : ''}${b.funding_stage ? `<span>${esc(b.funding_stage)}</span>` : ''}<span class="${cx(TW.num, TW.pos)}">${eqPct}% ${esc(ru ? 'доли' : 'Equity')}</span>${b.is_hospitality ? `<span class="${pillClass({ tone: 'warn', extra: TW.num })}">${Number(b.venue_count || 1)} ${esc(ru ? 'тчк' : 'v.')}${b.star_rating ? ` · ${icon('star-filled', TW.icoXs)} ${esc(b.star_rating)}` : ''}</span>` : ''}</div></div><div class="flex flex-col items-end shrink-0"><span class="${cx(TW.num, TW.bold, 'text-text whitespace-nowrap')}">${esc(formatMoney(b.revenue as MoneyLike | null | undefined))}<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? '/м' : '/mo')}</span></span><span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выручка' : 'Revenue')}</span></div></div></button>`;
  }).join('')}</div>`;
}

function renderCockpitOpsTab(b: PanelRecord, bizMeta: PanelRecord, ru: boolean): string {
  const hc = Number(b.headcount || 1); const maxHc = Number(b.max_headcount || 250);
  const role = String(b.executive_role || 'founder_ceo'); const ousted = role === 'ousted';
  const mktPct = Math.max(0, Math.min(30, Math.round(Number(b.marketing_lever ?? 0.1) * 100)));
  const reinvPct = Math.max(0, Math.min(50, Math.round(Number(b.reinvest_lever ?? 0.2) * 100)));
  const rdPct = Math.max(0, Math.min(25, Math.round(Number(b.rd_alloc_bps || 0) / 100)));
  const divPct = Math.max(0, Math.min(80, Math.round(Number(b.dividend_payout_bps || 0) / 100)));
  const ownedCRE = (Array.isArray(bizMeta.owned_commercial_properties) ? bizMeta.owned_commercial_properties : []) as PanelRecord[];
  const premId = String(b.assigned_premises_id || '');
  const roleSeg = segmentedControl(['founder_ceo', 'exec_chair', 'non_exec_chair'].map((k) => ({ key: k, label: roleLbl(k, ru), attrs: ousted ? 'disabled' : '' })), ousted ? '' : role, 'data-biz-role', { ariaLabel: ru ? 'Роль основателя' : 'Executive Role' });
  const priceSeg = segmentedControl([['-0.2', '-20%'], ['-0.1', '-10%'], ['0', '0%'], ['0.1', '+10%'], ['0.2', '+20%']].map(([k, label]) => ({ key: k, label, attrs: b.pricing_locked ? 'disabled' : '' })), String(snapPricing(b.pricing_lever)), 'data-biz-pricing', { ariaLabel: ru ? 'Ценовая стратегия' : 'Pricing Strategy' });
  return `<div class="${TW.cardGrid2}"><div class="${TW.formStack}"><div class="${TW.sectionTitle}">${esc(ru ? 'Штат и корпоративное управление' : 'Staffing & Governance')}</div><div class="${cx(TW.subCard, TW.formStack)}"><div class="${TW.kvRow}"><strong class="${TW.smallNote}">${esc(ru ? 'Штат сотрудников' : 'Headcount')}</strong><div class="flex items-center gap-1 shrink-0">${[-5, -1].map((d) => `<button class="${btnClass({ compact: true, extra: TW.num })}" data-biz-hc-delta="${d}" type="button">${d}</button>`).join('')}<span id="biz-op-hc-val" class="${pillClass({ tone: 'accent', extra: cx(TW.num, 'whitespace-nowrap') })}">${hc} / ${maxHc}</span>${[1, 5].map((d) => `<button class="${btnClass({ compact: true, extra: TW.num })}" data-biz-hc-delta="${d}" type="button">+${d}</button>`).join('')}</div></div><span class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(ru ? 'ФОТ' : 'Payroll')}: ${esc(formatMoney(b.payroll as MoneyLike | null | undefined))}${b.onboarding_cost_per_hire ? ` · ${esc(ru ? 'Наём' : 'Hire')}: ${esc(formatMoney(b.onboarding_cost_per_hire as MoneyLike | null | undefined))}` : ''}</span></div><div class="${cx(TW.subCard, TW.formStack)}"><div class="${TW.kvRow}"><strong class="${TW.smallNote}">${esc(ru ? 'Роль основателя' : 'Executive Role')}</strong>${ousted ? `<span class="${pillClass({ tone: 'neg' })}">${icon('lock', TW.icoXs)} ${esc(ru ? 'Отстранён' : 'Ousted')}</span>` : ''}</div>${roleSeg}</div><div class="${TW.subCard}"><label class="${TW.kvRow}" for="biz-op-gm"><span class="flex flex-col gap-0-5 min-w-0"><strong class="${TW.smallNote}">${esc(ru ? 'Генеральный директор (GM)' : 'General Manager Delegation')}</strong><span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Снижает личную нагрузку основателя' : 'Reduces founder monthly load')}</span></span><input id="biz-op-gm" type="checkbox" ${b.has_gm ? 'checked' : ''}></label></div><div class="${cx(TW.subCard, TW.formStack)}"><div class="${TW.kvRow}"><strong class="${TW.smallNote}">${esc(ru ? 'Коммерческое помещение' : 'Commercial Premises')}</strong>${b.assigned_premises_name ? `<span class="${pillClass({ tone: 'pos' })}">${icon('building', TW.icoXs)} ${esc(b.assigned_premises_name)}</span>` : `<span class="${pillClass({ tone: 'subtle' })}">${esc(ru ? 'Рыночная аренда' : 'Market Lease')}</span>`}</div>${ownedCRE.length ? `<div class="${TW.formRow}"><select id="biz-op-premises-sel" class="${cx(TW.selectInput, 'flex-auto')}">${ownedCRE.map((p) => `<option value="${esc(p.entity_id)}" ${String(p.entity_id) === premId ? 'selected' : ''}>${esc(p.name)}${p.city_name ? ` (${esc(p.city_name)})` : ''}</option>`).join('')}</select><button id="btn-biz-assign-premises" class="${btnClass({ compact: true })}" type="button">${esc(ru ? 'Назначить' : 'Assign Premises')}</button></div>` : ''}<div class="${TW.actionRow}"><button id="btn-biz-buy-cre" class="${btnClass({ compact: true })}" type="button">${icon('home', TW.icoXs)} ${esc(ru ? 'Купить коммерческую площадь' : 'Buy Commercial Space')}</button></div></div></div><div class="${TW.formStack}"><div class="${TW.sectionTitle}">${esc(ru ? 'Рычаги стратегии и распределения' : 'Strategy & Allocation Levers')}</div><div class="${cx(TW.subCard, TW.formStack)}"><div class="${TW.kvRow}"><strong class="${TW.smallNote}">${esc(ru ? 'Ценовая стратегия' : 'Pricing Strategy')}</strong>${b.pricing_locked ? `<span class="${pillClass({ tone: 'warn' })}">${icon('lock', TW.icoXs)} ${esc(ru ? 'Фиксировано франшизой' : 'Locked by Franchise')}</span>` : ''}</div>${priceSeg}</div><div class="${cx(TW.subCard, TW.formStack)}">${sliderRow('biz-op-marketing', ru ? 'Бюджет маркетинга' : 'Marketing Spend', mktPct, 30)}${sliderRow('biz-op-reinvest', ru ? 'Реинвестирование прибыли' : 'Profit Reinvestment', reinvPct, 50)}${sliderRow('biz-op-rd', ru ? 'Корпоративный бюджет R&D' : 'Corporate R&D Budget', rdPct, 25)}${sliderRow('biz-op-dividend', ru ? 'Выплата дивидендов' : 'Dividend Payout', divPct, 80)}</div></div></div><div class="${cx(TW.modalFooterSplit, TW.dividerTop)}"><div id="biz-cockpit-preview" class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(ru ? 'Измените параметры для предпросмотра эффекта.' : 'Adjust levers to preview projected impact.')}</div><div class="${TW.actionRow}"><button id="btn-biz-op-reset" class="${btnClass()}" type="button">${esc(ru ? 'Сбросить' : 'Reset')}</button><button id="btn-biz-op-apply" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Применить стратегию' : 'Apply Strategy')}</button></div></div>`;
}

function renderCockpitCapitalTab(b: PanelRecord, bizMeta: PanelRecord, ccy: DisplayCurrencySpec, ru: boolean): string {
  const tranches = (Array.isArray(b.debt_tranches) ? b.debt_tranches : []) as PanelRecord[];
  const investors = (Array.isArray(bizMeta.investor_contacts) ? bizMeta.investor_contacts : []) as PanelRecord[];
  const isPub = Boolean(b.is_public) || Boolean(b.ticker);
  const injBody = `<label class="${TW.fieldLabel}" for="biz-cap-inject-amt"><span>${esc(ru ? `Сумма (${ccy.code})` : `Amount (${ccy.code})`)}</span><input id="biz-cap-inject-amt" class="${cx(TW.textInput, TW.num)}" type="number" min="1000" step="5000" value="25000"></label>
    <div class="${TW.actionRow}">${[5000, 25000, 100000, 500000].map((p) => `<button class="${btnClass({ compact: true, extra: TW.num })}" data-biz-cap-preset="${p}" type="button">${esc(formatDisplayAmountMajor(p, ccy))}</button>`).join('')}</div>
    ${ccy.isConvertedFromLocal ? `<div class="${cx(TW.muted, TW.smallNote, TW.num)}">${esc(ru ? `Расчёт в ${ccy.localCode}` : `Settled in ${ccy.localCode}`)}</div>` : ''}
    <div class="${TW.actionRow}"><button id="btn-biz-cap-inject" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Внести капитал' : 'Inject Capital')}</button></div>`;
  const debtBody = `<div class="${TW.formRow}"><input id="biz-cap-debt-amt" class="${cx(TW.textInput, TW.num, 'flex-auto')}" type="number" min="1000" step="5000" value="50000" aria-label="${esc(ru ? 'Сумма кредита' : 'Debt amount')}"><button id="btn-biz-cap-debt" class="${btnClass()}" type="button">${esc(ru ? `Взять долг (${ccy.code})` : `Take Debt (${ccy.code})`)}</button></div>
    ${tranches.length ? `<div class="${TW.formStack}">${tranches.map((tr) => `<div class="${TW.branchRow}"><div class="flex flex-col gap-0-5 min-w-0"><strong class="${cx(TW.smallNote, TW.num)}">${esc(formatMoney(tr.remaining as MoneyLike | null | undefined))}</strong><span class="${cx(TW.muted, TW.smallNote, TW.num)}">${Number(tr.annual_rate_pct || 0).toFixed(2)}% APR · ${Number(tr.remaining_months || 0)}${esc(ru ? 'м' : 'm')}</span></div><div class="${TW.actionRow}"><button class="${btnClass({ compact: true })}" data-biz-repay-tranche="${esc(tr.tranche_id)}" type="button">${esc(ru ? 'Погасить' : 'Repay')}</button><select class="${TW.compactSelect}" data-biz-refi-term="${esc(tr.tranche_id)}" aria-label="${esc(ru ? 'Срок' : 'Term')}"><option value="24">24${esc(ru ? 'м' : 'm')}</option><option value="36" selected>36${esc(ru ? 'м' : 'm')}</option><option value="60">60${esc(ru ? 'м' : 'm')}</option></select><button class="${btnClass({ compact: true })}" data-biz-refi-tranche="${esc(tr.tranche_id)}" type="button">${esc(ru ? 'Рефинанс.' : 'Refinance')}</button></div></div>`).join('')}</div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Активных долговых траншей нет.' : 'No active corporate debt tranches.')}</div>`}`;
  const eqBody = `<div class="${TW.cardGrid2}">
      <div class="${TW.formStack}">${sliderRow('biz-cap-secondary-pct', ru ? 'Вторичная продажа доли при раунде' : 'Founder Secondary Sale %', 0, 25)}<div class="${TW.actionRow}"><button id="btn-biz-cap-round" class="${btnClass()}" type="button">${esc(ru ? 'Привлечь раунд инвестиций' : 'Raise Funding Round')}</button></div></div>
      <div class="${TW.formStack}"><strong class="${TW.smallNote}">${esc(ru ? 'Питч инвестору' : 'Pitch Investor')}</strong>${investors.length ? `<div class="${TW.formRow}"><select id="biz-cap-investor-sel" class="${cx(TW.selectInput, 'flex-auto')}">${investors.map((inv) => `<option value="${esc(inv.entity_id)}">${esc(inv.name)}</option>`).join('')}</select><button id="btn-biz-cap-pitch" class="${btnClass()}" type="button">${esc(ru ? 'Презентовать' : 'Pitch Investor')}</button></div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Среди контактов нет инвесторов.' : 'No investor contacts in network.')}</div>`}</div>
    </div>
    ${isPub ? `<div class="${cx(TW.cardGrid2, TW.dividerTop)}">
      <div class="${TW.formStack}"><label class="${TW.fieldLabel}" for="biz-cap-buyback-amt"><span>${esc(ru ? `Обратный выкуп акций (${ccy.code})` : `Share Buyback (${ccy.code})`)}</span><input id="biz-cap-buyback-amt" class="${cx(TW.textInput, TW.num)}" type="number" min="1000" step="10000" value="50000"></label><div class="${TW.actionRow}"><button id="btn-biz-cap-buyback" class="${btnClass()}" type="button">${esc(ru ? 'Выкупить акции' : 'Share Buyback')}</button></div></div>
      <div class="${TW.formStack}">${sliderRow('biz-cap-issuance-pct', ru ? 'Допэмиссия акций (SPO)' : 'Secondary Offering Issuance', 10, 25)}<div class="${TW.actionRow}"><button id="btn-biz-cap-offering" class="${btnClass()}" type="button">${esc(ru ? 'Провести SPO' : 'Secondary Offering')}</button></div></div>
    </div>` : ''}`;
  return `<div class="${TW.cardGrid2}">${subBox(ru ? 'Вливание капитала владельца' : 'Inject Owner Capital', injBody)}${subBox(ru ? 'Корпоративные кредитные линии' : 'Corporate Debt Facilities', debtBody)}</div>${subBox(ru ? 'Капитал и рынки акций' : 'Equity & Capital Markets', eqBody)}`;
}

function renderCockpitRdVenuesTab(b: PanelRecord, ru: boolean): string {
  const rdProgs = (Array.isArray(b.rd_programs) ? b.rd_programs : []) as PanelRecord[];
  const rdOpts: readonly [string, string, string][] = [
    ['rd_efficiency', ru ? 'Эффективность процессов' : 'Process Efficiency', ru ? 'Снижает издержки и повышает маржу' : 'Lowers unit costs and expands margin'],
    ['rd_adjacent_sku', ru ? 'Смежная линейка' : 'Adjacent Product Line', ru ? 'Расширяет адресный рынок и выручку' : 'Expands addressable market and revenue'],
    ['rd_breakthrough_ip', ru ? 'Прорывной патент' : 'Breakthrough IP', ru ? 'Создаёт защищённую интеллектуальную собственность' : 'Generates defensible proprietary IP moat'],
  ];
  const showHosp = Boolean(b.is_hospitality) || Boolean(b.can_expand_venue);
  return `<div class="${TW.formStack}">
    <div class="${TW.sectionTitle}">${esc(ru ? 'Корпоративные программы R&D' : 'Corporate R&D Programs')}</div>
    <div class="${TW.cardGrid3}">${rdOpts.map(([k, title, desc]) => `<div class="${cx(TW.subCard, 'justify-between')}"><div class="flex flex-col gap-1"><strong class="${TW.smallNote}">${icon('flask', TW.icoXs)} ${esc(title)}</strong><span class="${cx(TW.muted, TW.smallNote)}">${esc(desc)}</span></div><div class="${TW.actionRow}"><button class="${btnClass({ compact: true })}" data-biz-launch-rd="${k}" type="button">${esc(ru ? 'Запустить R&D' : 'Launch Program')}</button></div></div>`).join('')}</div>
    ${rdProgs.length ? subBox(ru ? 'Текущие и завершённые проекты R&D' : 'Active & Completed R&D', `<div class="${TW.compactList}">${rdProgs.map((p) => `<div class="${TW.kvRow}"><span class="${TW.smallNote}">${esc(p.kind_label || humanizeEnum(p.kind))}</span><span class="${pillClass({ tone: p.completed ? 'pos' : 'accent', extra: TW.num })}">${p.completed ? `${icon('check', TW.icoXs)} ${esc(ru ? 'Завершено' : 'Completed')}` : `${Number(p.progress_months || 0)}/${Number(p.total_months || 12)}${esc(ru ? 'м' : 'm')}`}</span></div>`).join('')}</div>`) : ''}
    ${showHosp ? `<div class="${TW.card}" id="hospitality-ops-panel"><div class="${TW.sectionHeaderRow}">
      <div><strong class="${TW.cardTitle}">${esc(b.name)} · ${esc(b.archetype_text || humanizeEnum(b.archetype))}</strong><div class="${cx(TW.muted, TW.smallNote)}">${b.is_hospitality ? `${esc(ru ? 'Кухня' : 'Cuisine')}: ${esc(b.origin_cuisine_iso3 && b.origin_cuisine_iso3 !== 'LOCAL' ? resolveCountryName(b.origin_cuisine_iso3) : (ru ? 'Местная' : 'Local'))} · ${esc(b.menu_tier_text || humanizeEnum(b.menu_tier || ''))} · ${esc(ru ? 'Репутация' : 'Rep')} ${Math.round(Number(b.reputation_score || 0))}` : ''}</div></div>
      <div class="${TW.actionRow}">
        <span class="${pillClass({ extra: TW.num })}">${Number(b.venue_count || 1)} ${esc(ru ? 'точек' : 'venues')}${b.is_hospitality ? ` · ${esc(ru ? 'Гигиена' : 'Hygiene')} ${Math.round(Number(b.hygiene_score || 0))}` : ''}${b.star_rating ? ` · ${icon('star-filled', TW.icoXs)} ${esc(b.star_rating)}` : ''}</span>
        ${b.is_hospitality ? `<button class="${btnClass()}" data-open-hosp-modal="${esc(b.entity_id)}" type="button">${esc(ru ? 'Настроить кухню и сервис' : 'Configure Hospitality')}</button>` : ''}
        ${b.can_expand_venue ? `<button class="${btnClass({ variant: 'primary' })}" data-expand-venue="${esc(b.entity_id)}" type="button">${esc(ru ? 'Открыть новую точку' : 'Expand New Location')}${b.expand_venue_cost ? ` · ${esc(formatMoney(b.expand_venue_cost as MoneyLike | null | undefined))}` : ''}</button>` : ''}
      </div>
    </div></div>` : ''}
    ${b.is_casino ? `<div class="${TW.subCard}">${kvRow({ labelHtml: `<strong>${esc(ru ? 'Лицензионный комплаенс казино' : 'Casino Regulatory Compliance')}</strong>`, valueHtml: `<span class="${pillClass({ tone: b.casino_suspended ? 'neg' : 'pos', extra: TW.num })}">${Math.round(Number(b.casino_compliance || 0))}/100 · ${esc(b.casino_suspended ? (ru ? 'Приостановлено' : 'Suspended') : (ru ? 'Действует' : 'Compliant'))}</span>` })}</div>` : ''}
  </div>`;
}

function renderCockpitGrowthTab(b: PanelRecord, markets: readonly MarketRowDTO[] | null | undefined, ru: boolean): string {
  const isos = ['SGP', 'GBR', 'DEU', 'CHE', 'USA', 'ARE', 'NLD', 'IRL', 'JPN', 'CAN'];
  const contacts = (((state.bundle && state.bundle.contacts) || []) as unknown as PanelRecord[]).filter((c) => c && c.alive !== false && Number(c.age_years ?? 18) >= 18);
  const mkts = Array.isArray(markets) ? markets : [];
  const subBody = `<div class="${TW.formRow}"><select id="biz-gr-sub-iso" class="${cx(TW.selectInput, 'flex-auto')}">${isos.map((iso) => `<option value="${iso}">${esc(resolveCountryName(iso))}</option>`).join('')}</select><button id="btn-biz-gr-sub" class="${btnClass()}" type="button">${esc(ru ? 'Открыть филиал' : 'Open Subsidiary')}</button></div><div class="${TW.actionRow}"><button id="btn-biz-gr-franchise" class="${btnClass()}" type="button">${esc(ru ? 'Запустить сеть франшиз' : 'Launch Franchise Network')}</button></div>`;
  const cfBody = contacts.length
    ? `<select id="biz-gr-cofounder-sel" class="${TW.selectInput}">${contacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.name || c.full_name || `#${c.entity_id}`)}</option>`).join('')}</select>${sliderRow('biz-gr-cofounder-pct', ru ? 'Доля сооснователя' : 'Co-Founder Equity %', 15, 45)}<div class="${TW.actionRow}"><button id="btn-biz-gr-cofounder" class="${btnClass()}" type="button">${esc(ru ? 'Пригласить' : 'Recruit Co-Founder')}</button></div>`
    : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет подходящих совершеннолетних контактов.' : 'No eligible adult contacts available.')}</div>`;
  const maBody = mkts.length
    ? `<div class="${TW.cardGrid2}"><label class="${TW.fieldLabel}" for="biz-gr-acq-target"><span>${esc(ru ? 'Целевая компания' : 'Target Firm')}</span><select id="biz-gr-acq-target" class="${TW.selectInput}">${mkts.map((m) => `<option value="${esc(m.entity_id)}">${esc(m.name || m.ticker || `#${m.entity_id}`)}</option>`).join('')}</select></label><label class="${TW.fieldLabel}" for="biz-gr-acq-mix"><span>${esc(ru ? 'Структура финансирования' : 'Funding Mix')}</span><select id="biz-gr-acq-mix" class="${TW.selectInput}"><option value="cash">${esc(ru ? 'Денежные средства' : 'Cash')}</option><option value="debt">${esc(ru ? 'Кредитное плечо' : 'Debt Financing')}</option><option value="stock_swap">${esc(ru ? 'Обмен акциями' : 'Stock Swap')}</option></select></label></div><div class="${TW.cardGrid2}">${sliderRow('biz-gr-acq-lev', ru ? 'Кредитное плечо' : 'Leverage %', 30, 80, 10)}${sliderRow('biz-gr-acq-stock', ru ? 'Доля оплаты акциями' : 'Stock Consideration %', 0, 100, 10)}</div><div class="${TW.actionRow}"><button id="btn-biz-gr-acquire" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Поглотить компанию' : 'Acquire Firm')}</button></div>`
    : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Откройте раздел «Рынки», чтобы загрузить цели.' : 'Open Markets to load acquisition targets.')}</div>`;
  const ctrl = (b.can_proxy_fight || b.can_lbo)
    ? subBox(ru ? 'Корпоративный контроль и LBO' : 'Corporate Control & LBO', `<div class="${TW.cardGrid2}">${b.can_proxy_fight ? `<div class="${TW.actionRow}"><button id="btn-biz-gr-proxy" class="${btnClass()}" type="button">${esc(ru ? 'Запустить прокси-войну' : 'Launch Proxy Fight')}</button></div>` : '<div></div>'}${b.can_lbo ? `<div class="${TW.formStack}">${sliderRow('biz-gr-lbo-lev', ru ? 'Кредитное плечо LBO' : 'LBO Leverage %', 50, 80, 10)}<div class="${TW.actionRow}"><button id="btn-biz-gr-lbo" class="${btnClass()}" type="button">${esc(ru ? 'Выкупить с биржи (LBO)' : 'Take Private (LBO)')}</button></div></div>` : ''}</div>`)
    : '';
  return `<div class="${TW.cardGrid2}">${subBox(ru ? 'Международная экспансия и франшиза' : 'Foreign Subsidiary & Franchise', subBody)}${subBox(ru ? 'Пригласить сооснователя' : 'Recruit Co-Founder', cfBody)}</div>${subBox(ru ? 'Слияния и поглощения (M&A)' : 'Acquire Firm (M&A)', maBody)}${ctrl}`;
}

function renderCockpitExitTab(b: PanelRecord, bizMeta: PanelRecord, ru: boolean): string {
  const heirs = (Array.isArray(bizMeta.heir_candidates) ? bizMeta.heir_candidates : []) as PanelRecord[];
  const curHeir = String(b.business_heir_id || '');
  const ipoBody = `${sliderRow('biz-ex-ipo-sec', ru ? 'Вторичная продажа доли при IPO' : 'Secondary Sell % at IPO', 10, 30)}<div class="${TW.actionRow}"><button id="btn-biz-ex-ipo" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Провести IPO' : 'Launch IPO')}</button></div>`;
  const heirBody = `${b.business_heir_name ? `<div class="${TW.chipRow}"><span class="${pillClass({ tone: 'pos' })}">${esc(b.business_heir_name)}</span></div>` : ''}${heirs.length ? `<div class="${TW.formRow}"><select id="biz-ex-heir-sel" class="${cx(TW.selectInput, 'flex-auto')}">${heirs.map((h) => `<option value="${esc(h.entity_id)}" ${String(h.entity_id) === curHeir ? 'selected' : ''}>${esc(h.name)}${h.relation ? ` · ${esc(h.relation)}` : ''}</option>`).join('')}</select><button id="btn-biz-ex-assign-heir" class="${btnClass()}" type="button">${esc(ru ? 'Назначить' : 'Assign Business Heir')}</button></div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Нет подходящих наследников.' : 'No eligible business heirs yet.')}</div>`}<div class="${TW.actionRow}"><button id="btn-biz-ex-handover" class="${btnClass()}" type="button">${esc(ru ? 'Передать бизнес наследнику' : 'Handover to Heir')}</button></div>`;
  const dangerBody = `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Полный выход ликвидирует вашу долю и переводит выручку на личный счёт.' : 'Exiting sells your ownership stake and credits proceeds to your personal account.')}</div><div class="${TW.actionRow}"><button id="btn-biz-ex-exit" class="${btnClass({ variant: 'danger' })}" type="button">${esc(ru ? 'Продать / Закрыть бизнес' : 'Sell / Exit Business')}</button></div>`;
  return `<div class="${TW.cardGrid2}">${subBox(ru ? 'Выход на биржу (IPO)' : 'Initial Public Offering (IPO)', ipoBody)}${subBox(ru ? 'Преемственность и наследник' : 'Succession & Business Heir', heirBody)}</div>${subBox(ru ? 'Опасная зона — Продажа или выход' : 'Danger Zone — Sell / Exit Business', dangerBody, TW.detentionCard)}`;
}

function renderActiveVentureCockpit(b: PanelRecord, bizMeta: PanelRecord, markets: readonly MarketRowDTO[] | null | undefined, ccy: DisplayCurrencySpec, tab: CockpitTabKey, ru: boolean): string {
  const role = String(b.executive_role || 'founder_ceo');
  const hc = Number(b.headcount || 0);
  const maxHc = Number(b.max_headcount || 0);
  const tabs: readonly [CockpitTabKey, string][] = [
    ['ops', ru ? 'Операции' : 'Operations'], ['capital', ru ? 'Капитал и долг' : 'Capital & Debt'],
    ['rd', ru ? 'R&D и точки' : 'R&D & Venues'], ['growth', ru ? 'Рост и M&A' : 'Growth & M&A'], ['exit', ru ? 'IPO и выход' : 'IPO & Exit'],
  ];
  const panes: readonly [CockpitTabKey, string][] = [
    ['ops', renderCockpitOpsTab(b, bizMeta, ru)], ['capital', renderCockpitCapitalTab(b, bizMeta, ccy, ru)],
    ['rd', renderCockpitRdVenuesTab(b, ru)], ['growth', renderCockpitGrowthTab(b, markets, ru)], ['exit', renderCockpitExitTab(b, bizMeta, ru)],
  ];
  return card({
    id: 'business-venture-cockpit',
    bodyHtml: `
      <div class="${TW.sectionHeaderRow}">
        <div class="${TW.chipRow}"><h3 class="font-serif text-title font-semibold text-text m-0">${esc(b.name)}</h3><span class="${pillClass({ tone: 'subtle' })}">${esc(b.archetype_text || humanizeEnum(b.archetype))}</span>${b.city ? `<span class="${cx(TW.muted, TW.smallNote)}">${esc(b.city)}</span>` : ''}<span class="${pillClass({ tone: role === 'ousted' ? 'neg' : 'accent' })}">${esc(roleLbl(role, ru))}</span>${b.ticker ? `<span class="${pillClass({ extra: TW.num })}" data-ticker="1">${esc(b.ticker)}</span>` : ''}${b.frozen ? `<span class="${pillClass({ tone: 'neg' })}">${icon('alert', TW.icoXs)} ${esc(ru ? 'Заморожен' : 'Frozen')}</span>` : ''}</div>
        <div class="${TW.chipRow}"><span class="${pillClass({ extra: TW.num })}">${esc(ru ? 'Касса' : 'Cash')} ${esc(formatMoney(b.cash as MoneyLike | null | undefined))}</span><span class="${pillClass({ extra: TW.num })}">${esc(ru ? 'Штат' : 'Staff')} ${hc}${maxHc ? `/${maxHc}` : ''}</span><span class="${pillClass({ extra: TW.num })}">${esc(ru ? 'Долг' : 'Debt')} ${esc(formatMoney(b.debt as MoneyLike | null | undefined))}</span><span class="${pillClass({ extra: TW.num })}">${esc(ru ? 'ФОТ/м' : 'Payroll/mo')} ${esc(formatMoney(b.payroll as MoneyLike | null | undefined))}</span></div>
      </div>
      <div class="${TW.settingsTabs}" role="tablist" aria-label="${esc(ru ? 'Разделы компании' : 'Venture Cockpit Tabs')}">${tabs.map(([k, l]) => `<button class="${cx(TW.settingsTab, tab === k && 'active')}" data-biz-cockpit-tab="${k}" role="tab" aria-selected="${tab === k ? 'true' : 'false'}" type="button">${esc(l)}</button>`).join('')}</div>
      ${panes.map(([k, html]) => `<div id="biz-cockpit-pane-${k}" class="${cx(TW.formStack, tab !== k && 'hidden')}">${html}</div>`).join('')}`,
  });
}

function renderHoldingsTable(items: readonly PanelRecord[], ru: boolean): string {
  return dataTable({
    columns: [
      { label: ru ? 'Компания' : 'Business' }, { label: ru ? 'Тип' : 'Type' }, { label: ru ? 'Штат' : 'Staff', num: true },
      { label: ru ? 'Точки' : 'Venues', num: true }, { label: ru ? 'Выручка / мес.' : 'Rev / mo', num: true },
      { label: 'EBITDA', num: true }, { label: ru ? 'Доля' : 'Equity', num: true }, { label: ru ? 'Управление' : 'Actions' },
    ],
    rowsHtml: items.map((b) => `<tr>
      <td class="${TW.bold}">${esc(b.name)}</td>
      <td>${esc(b.archetype_text || humanizeEnum(b.archetype))}${b.is_casino ? ` <span class="${pillClass({ tone: b.casino_suspended ? 'neg' : '' })}">${Math.round(Number(b.casino_compliance || 0))}/100</span>` : ''}</td>
      <td class="${TW.num}">${Number(b.headcount || 0)}</td>
      <td class="${TW.num}">${Number(b.venue_count || 1)}${b.is_hospitality && b.star_rating ? ` · ${esc(b.star_rating)} ${icon('star-filled', TW.icoXs)}` : ''}</td>
      <td class="${TW.num}">${esc(formatMoney(b.revenue as MoneyLike | null | undefined))}</td>
      <td class="${TW.num}">${esc(formatMoney(b.trailing_ebitda as MoneyLike | null | undefined))}</td>
      <td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(b.owner_equity as MoneyLike | null | undefined))}</td>
      <td><div class="${TW.actionRow}"><button class="${btnClass()}" data-biz-cmd="manage" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Управлять' : 'Manage')}</button><button class="${btnClass({ variant: 'danger' })}" data-biz-cmd="exit_business" data-biz-id="${esc(b.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Exit')}</button></div></td>
    </tr>`).join(''),
  });
}

function bindSliderDisplay(el: HTMLElement, id: string, onChange?: () => void): HTMLInputElement | null {
  const inp = el.querySelector<HTMLInputElement>(`#${id}`);
  const valEl = el.querySelector<HTMLElement>(`#${id}-val`);
  if (!inp) return null;
  const sync = (): void => { if (valEl) valEl.textContent = `${Number(inp.value || 0)}%`; if (onChange) onChange(); };
  inp.addEventListener('input', sync);
  inp.addEventListener('change', sync);
  return inp;
}

function bindCockpitHandlers(el: HTMLElement, b: PanelRecord, ccy: DisplayCurrencySpec, onApply: PanelApplyFn, reRender: () => void, ru: boolean): void {
  const bid = Number(b.entity_id);
  const maxHc = Number(b.max_headcount || 250);
  const initMktPct = Math.max(0, Math.min(30, Math.round(Number(b.marketing_lever ?? 0.1) * 100)));
  const initReinvPct = Math.max(0, Math.min(50, Math.round(Number(b.reinvest_lever ?? 0.2) * 100)));
  const initRole = String(b.executive_role || 'founder_ceo');
  let draftHc = Number(b.headcount || 1);
  let draftPricing = snapPricing(b.pricing_lever);
  let draftRole = initRole;

  el.querySelectorAll<HTMLElement>('[data-biz-cockpit-tab]').forEach((tabBtn) => tabBtn.addEventListener('click', () => {
    const nextTab = normTab(tabBtn.dataset.bizCockpitTab);
    state.bizCockpitTab = nextTab;
    el.querySelectorAll<HTMLElement>('[data-biz-cockpit-tab]').forEach((tb) => {
      const on = tb.dataset.bizCockpitTab === nextTab;
      tb.classList.toggle('active', on);
      tb.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    COCKPIT_TABS.forEach((k) => { el.querySelector<HTMLElement>(`#biz-cockpit-pane-${k}`)?.classList.toggle('hidden', k !== nextTab); });
  }));

  const prevEl = el.querySelector<HTMLElement>('#biz-cockpit-preview');
  const readLevers = (): PanelRecord => ({
    business_id: bid, headcount: draftHc, pricing_lever: draftPricing,
    marketing_lever: numIn(el, '#biz-op-marketing', initMktPct) / 100,
    reinvest_lever: numIn(el, '#biz-op-reinvest', initReinvPct) / 100,
    has_gm: el.querySelector<HTMLInputElement>('#biz-op-gm')?.checked ?? Boolean(b.has_gm),
  });
  const refreshOpsPreview = async (): Promise<void> => {
    if (!prevEl) return;
    try { prevEl.innerHTML = renderPreviewSummaryHTML(await rpc<ActionPreviewLike>('sim.preview', { lang: state.lang, type: 'set_business_levers', payload: readLevers() }), state.lang); }
    catch { prevEl.textContent = ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.'; }
  };

  const toggleSeg = (attr: string, match: (v: string) => boolean): void => {
    el.querySelectorAll<HTMLElement>(`[${attr}]`).forEach((node) => {
      const on = match(node.getAttribute(attr) || '');
      node.classList.toggle('seg-active', on);
      node.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
  };
  ['biz-op-marketing', 'biz-op-reinvest', 'biz-op-rd', 'biz-op-dividend'].forEach((sid) => bindSliderDisplay(el, sid, () => void refreshOpsPreview()));
  el.querySelector<HTMLInputElement>('#biz-op-gm')?.addEventListener('change', () => void refreshOpsPreview());
  el.querySelectorAll<HTMLElement>('[data-biz-hc-delta]').forEach((btn) => btn.addEventListener('click', () => {
    draftHc = Math.max(0, Math.min(maxHc, draftHc + Number(btn.dataset.bizHcDelta || 0)));
    const hcVal = el.querySelector<HTMLElement>('#biz-op-hc-val');
    if (hcVal) hcVal.textContent = `${draftHc} / ${maxHc}`;
    void refreshOpsPreview();
  }));
  el.querySelectorAll<HTMLButtonElement>('[data-biz-role]').forEach((btn) => btn.addEventListener('click', () => {
    if (btn.disabled) return;
    draftRole = btn.dataset.bizRole || initRole;
    toggleSeg('data-biz-role', (v) => v === draftRole);
  }));
  el.querySelectorAll<HTMLButtonElement>('[data-biz-pricing]').forEach((btn) => btn.addEventListener('click', () => {
    if (btn.disabled) return;
    draftPricing = Number(btn.dataset.bizPricing ?? 0);
    toggleSeg('data-biz-pricing', (v) => Number(v) === draftPricing);
    void refreshOpsPreview();
  }));
  el.querySelector('#btn-biz-op-reset')?.addEventListener('click', reRender);
  el.querySelector('#btn-biz-op-apply')?.addEventListener('click', async () => {
    if (!onApply) return;
    const lv = readLevers();
    const lvChanged = draftHc !== Number(b.headcount || 1) || Math.abs(draftPricing - snapPricing(b.pricing_lever)) > 0.001
      || Math.abs(Number(lv.marketing_lever) - initMktPct / 100) > 0.001
      || Math.abs(Number(lv.reinvest_lever) - initReinvPct / 100) > 0.001 || Boolean(lv.has_gm) !== Boolean(b.has_gm);
    const nextRd = Math.round(numIn(el, '#biz-op-rd', 0) * 100);
    const nextDiv = Math.round(numIn(el, '#biz-op-dividend', 0) * 100);
    const govChanged = initRole !== 'ousted' && (draftRole !== initRole || nextRd !== Math.max(0, Math.min(2500, Number(b.rd_alloc_bps || 0))) || nextDiv !== Math.max(0, Math.min(8000, Number(b.dividend_payout_bps || 0))));
    if (lvChanged || !govChanged) await onApply('set_business_levers', lv);
    if (govChanged) await onApply('modern:cmd:set_corporate_governance', { business_id: bid, executive_role: draftRole, dividend_payout_bps: nextDiv, rd_alloc_bps: nextRd });
  });
  el.querySelector('#btn-biz-buy-cre')?.addEventListener('click', () => {
    $('tab-life')?.click();
    document.querySelector<HTMLElement>('[data-life-sub="housing"]')?.click();
  });

  ['biz-cap-secondary-pct', 'biz-cap-issuance-pct', 'biz-gr-cofounder-pct', 'biz-gr-acq-lev', 'biz-gr-acq-stock', 'biz-gr-lbo-lev', 'biz-ex-ipo-sec'].forEach((sid) => bindSliderDisplay(el, sid));
  el.querySelectorAll<HTMLElement>('[data-biz-cap-preset]').forEach((btn) => btn.addEventListener('click', () => {
    const inp = el.querySelector<HTMLInputElement>('#biz-cap-inject-amt');
    if (inp) inp.value = String(btn.dataset.bizCapPreset || '25000');
  }));
  const wireCmds: readonly [string, () => [string, PanelRecord] | null][] = [
    ['#btn-biz-assign-premises', () => { const pid = Number(strIn(el, '#biz-op-premises-sel', '0')); return pid > 0 ? ['assign_business_premises', { business_id: bid, property_id: pid }] : null; }],
    ['#btn-biz-cap-inject', () => ['inject_business_capital', { business_id: bid, amount: displayMajorToNativeMinor(Math.max(100, numIn(el, '#biz-cap-inject-amt', 25000)), ccy.displayPerLocalFx) }]],
    ['#btn-biz-cap-debt', () => ['take_business_debt', { business_id: bid, amount: displayMajorToNativeMinor(Math.max(1000, numIn(el, '#biz-cap-debt-amt', 50000)), ccy.displayPerLocalFx) }]],
    ['#btn-biz-cap-round', () => ['raise_funding_round', { business_id: bid, secondary_pct: numIn(el, '#biz-cap-secondary-pct', 0) }]],
    ['#btn-biz-cap-pitch', () => { const inv = Number(strIn(el, '#biz-cap-investor-sel', '0')); return inv > 0 ? ['pitch_investor', { investor_id: inv, sector_id: String(b.sector || 'tech') }] : null; }],
    ['#btn-biz-cap-buyback', () => ['modern:cmd:corporate_buyback', { business_id: bid, amount: displayMajorToNativeMinor(Math.max(1000, numIn(el, '#biz-cap-buyback-amt', 50000)), ccy.displayPerLocalFx) }]],
    ['#btn-biz-cap-offering', () => ['modern:cmd:secondary_offering', { business_id: bid, issuance_bps: Math.round(numIn(el, '#biz-cap-issuance-pct', 10) * 100) }]],
    ['#btn-biz-gr-sub', () => ['open_foreign_subsidiary', { business_id: bid, target_iso3: strIn(el, '#biz-gr-sub-iso', 'SGP') }]],
    ['#btn-biz-gr-franchise', () => ['launch_franchise_network', { business_id: bid }]],
    ['#btn-biz-gr-cofounder', () => { const pid = Number(strIn(el, '#biz-gr-cofounder-sel', '0')); return pid > 0 ? ['recruit_cofounder', { business_id: bid, person_id: pid, equity_bps: Math.round(numIn(el, '#biz-gr-cofounder-pct', 15) * 100) }] : null; }],
    ['#btn-biz-gr-acquire', () => { const tid = Number(strIn(el, '#biz-gr-acq-target', '0')); return tid > 0 ? ['acquire_firm', { buyer_business_id: bid, target_firm_id: tid, funding_mix: strIn(el, '#biz-gr-acq-mix', 'cash'), leverage_pct: numIn(el, '#biz-gr-acq-lev', 0), stock_consideration_bps: Math.round(numIn(el, '#biz-gr-acq-stock', 0) * 100) }] : null; }],
    ['#btn-biz-gr-proxy', () => ['modern:cmd:launch_proxy_fight', { business_id: bid }]],
    ['#btn-biz-gr-lbo', () => ['modern:cmd:take_private_lbo', { business_id: bid, leverage_pct: numIn(el, '#biz-gr-lbo-lev', 50) }]],
    ['#btn-biz-ex-ipo', () => ['take_company_public', { business_id: bid, secondary_sell_pct: numIn(el, '#biz-ex-ipo-sec', 10) }]],
    ['#btn-biz-ex-assign-heir', () => { const hid = Number(strIn(el, '#biz-ex-heir-sel', '0')); return hid > 0 ? ['assign_business_heir', { business_id: bid, heir_id: hid }] : null; }],
    ['#btn-biz-ex-handover', () => ['handover_business', { business_id: bid }]],
  ];
  wireCmds.forEach(([sel, mk]) => el.querySelector(sel)?.addEventListener('click', () => {
    const req = onApply ? mk() : null;
    if (req) void onApply!(req[0], req[1]);
  }));
  el.querySelectorAll<HTMLElement>('[data-biz-repay-tranche]').forEach((btn) => btn.addEventListener('click', () => {
    if (!onApply) return;
    const trId = String(btn.dataset.bizRepayTranche || '');
    const dlg = openAmountPickerModal({
      id: 'dlg-repay-biz-debt', title: ru ? 'Погасить корпоративный долг' : 'Repay Corporate Debt', currency: ccy.code,
      settlementCurrency: ccy.localCode, fxDisplayPerSettlement: ccy.displayPerLocalFx,
      defaultMajor: 10000, minMajor: 500, stepMajor: 500, presets: [5000, 10000, 50000, 100000],
      extraFieldsHtml: `<label class="${TW.fieldLabel}" for="repay-debt-source"><span>${esc(ru ? 'Источник средств' : 'Funding Source')}</span><select id="repay-debt-source" class="${TW.selectInput}"><option value="business_cash">${esc(ru ? 'Касса компании' : 'Business Cash')}</option><option value="owner_injection">${esc(ru ? 'Личные средства' : 'Owner Injection')}</option></select></label>`,
      confirmLabel: ru ? 'Погасить' : 'Repay Tranche',
      buildPayload: (major, _m, bodyEl) => ({ business_id: bid, tranche_id: trId, amount: displayMajorToNativeMinor(major, ccy.displayPerLocalFx), source: strIn(bodyEl, '#repay-debt-source', 'business_cash') }),
      onSubmit: (payload, ctx) => submitModalCommand(ctx.dlg, onApply, 'modern:cmd:repay_business_debt', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn }),
      lang: state.lang,
    });
    if (!dlg) void onApply('modern:cmd:repay_business_debt', { business_id: bid, tranche_id: trId, amount: 1000000, source: 'business_cash' });
  }));
  el.querySelectorAll<HTMLElement>('[data-biz-refi-tranche]').forEach((btn) => btn.addEventListener('click', () => {
    const trId = String(btn.dataset.bizRefiTranche || '');
    if (onApply) void onApply('modern:cmd:refinance_business_debt', { business_id: bid, tranche_id: trId, new_term_months: Number(strIn(el, `[data-biz-refi-term="${trId}"]`, '36')) });
  }));
  el.querySelectorAll<HTMLElement>('[data-biz-launch-rd]').forEach((btn) => btn.addEventListener('click', () => {
    if (onApply) void onApply('modern:cmd:launch_rd_program', { business_id: bid, kind: String(btn.dataset.bizLaunchRd || 'rd_efficiency') });
  }));
  el.querySelector('#btn-biz-ex-exit')?.addEventListener('click', () => void confirmAndExitBusiness(bid, onApply, ru));
}

export function renderMoneyGroup(
  sub: string,
  pf: PortfolioDTO | PanelRecord | null | undefined,
  markets: readonly MarketRowDTO[] | null | undefined,
  views: DomainViewsMap,
  onSelectTrade: ((market: MarketRowDTO) => void) | null | undefined,
  onApply: PanelApplyFn,
  onOpenActions?: (() => void) | null,
  extraHandlers: ProfileExtraOptions = {},
): void {
  const ru = state.lang === 'ru';
  const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
  const age = Number(ov.age_years || 0);
  document.querySelectorAll<HTMLElement>('[data-money-sub]').forEach((b) => b.classList.toggle('active', b.dataset.moneySub === sub));
  $('money-markets-wrap')?.classList.toggle('hidden', sub !== 'markets');
  $('money-planners-sub')?.classList.toggle('hidden', sub !== 'planners');
  const el = $('money-content');
  if (el) el.classList.toggle('hidden', sub === 'markets');

  if (sub === 'markets') { renderFullMarkets(pf, markets, views.markets_ext as PanelViewData | null | undefined, onSelectTrade, onApply); return; }
  if (!el) return;
  if (sub === 'cashflow' || sub === 'planners') { renderCashflowAndTaxView(el, views.cashflow, views.tax, onApply); return; }
  if (sub === 'balance') { renderBalanceAndLoansView(el, views.balance, views.loans, onApply, onOpenActions); return; }
  if (sub === 'items') { renderPowerPanel(el, 'items', views.items, onApply, { garage: views.garage }); return; }
  if (sub === 'fo' || sub === 'ledger') { renderCapitalPanel(el, sub, views[sub], onApply); return; }
  if (sub !== 'businesses') return;

  const bizView = views.businesses as PanelViewData | null | undefined;
  const items = ((bizView && bizView.items) || []) as PanelRecord[];
  const bizMeta = ((bizView && bizView.meta) || {}) as PanelRecord;
  const ccy = resolveActiveDisplayCurrency(ov, state.displayCurrency);
  const availMap = buildAvailabilityMap();
  const patents = (Array.isArray(bizMeta.granted_patents) ? bizMeta.granted_patents : []) as PanelRecord[];
  const spinEntry = availMap.get('spinout_deep_tech');
  const hasPatents = Number(bizMeta.granted_patents_count || bizMeta.patents_count || patents.length || 0) > 0
    || Boolean(spinEntry && (spinEntry.available === true || spinEntry.status === 'available' || spinEntry.status === 'ready'));
  const spinoutBtnHTML = gatedActionButton({
    cmd: 'spinout_deep_tech', label: ru ? 'Техно-спин-офф' : 'Spinout Deep-Tech',
    availabilityMap: availMap, status: hasPatents ? '' : 'blocked', attrs: 'data-biz-global="spinout_deep_tech"',
  });
  const triggerSpinout = (): void => {
    if (patents.length > 0) openSpinoutModal(patents, ccy, onApply);
    else if (onApply) void onApply('spinout_deep_tech', { seed_capital: 5000000 });
  };

  if (!items.length) {
    el.innerHTML = emptyState({
      iconId: 'i-briefcase',
      title: ru ? 'Собственный бизнес и заведения' : 'Businesses & Ventures',
      description: ru ? 'Основывайте компании, рестораны, магазины или технологические стартапы, нанимайте сотрудников и расширяйте сеть точек.' : 'Found companies, hospitality venues, retail stores, or tech startups, hire staff, and expand across locations.',
      actionHtml: age >= 18
        ? `<div class="${TW.actionRow}"><button class="${btnClass({ variant: 'primary' })}" data-biz-start="1" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Основать бизнес' : 'Found Business')}</button>${spinoutBtnHTML}</div>`
        : `<span class="${pillClass()}">${icon('lock', TW.icoXs)} 18+</span>`,
    });
    bindStartBusinessButtons(el, onApply, extraHandlers);
    el.querySelectorAll<HTMLElement>('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
      if (btn.dataset.bizGlobal === 'spinout_deep_tech') triggerSpinout();
    }));
    return;
  }

  const taxOn = Boolean(bizMeta.tax_retainer_active);
  const activeBiz = items.find((x) => Number(x.entity_id) === Number(state.selectedBusinessId)) || items[0];
  state.selectedBusinessId = Number(activeBiz.entity_id);
  const activeTab = normTab(state.bizCockpitTab);
  state.bizCockpitTab = activeTab;
  const reRender = (): void => renderMoneyGroup(sub, pf, markets, views, onSelectTrade, onApply, onOpenActions, extraHandlers);

  el.innerHTML = `<div class="${TW.panelBodyStack}">
    ${renderPortfolioHeaderAndKpis(items, taxOn, spinoutBtnHTML, ru)}
    ${renderVentureSelectorStrip(items, Number(activeBiz.entity_id), ru)}
    ${renderActiveVentureCockpit(activeBiz, bizMeta, markets, ccy, activeTab, ru)}
    ${renderHoldingsTable(items, ru)}
  </div>`;

  bindStartBusinessButtons(el, onApply, extraHandlers);
  el.querySelectorAll<HTMLElement>('[data-biz-select]').forEach((btn) => btn.addEventListener('click', () => {
    const nextId = Number(btn.dataset.bizSelect || 0);
    if (nextId > 0 && nextId !== state.selectedBusinessId) { state.selectedBusinessId = nextId; reRender(); }
  }));
  bindCockpitHandlers(el, activeBiz, ccy, onApply, reRender, ru);

  if (onApply) {
    el.querySelectorAll<HTMLElement>('[data-biz-global]').forEach((btn) => btn.addEventListener('click', () => {
      const g = btn.dataset.bizGlobal;
      if (g === 'spinout_deep_tech') triggerSpinout();
      else if (g === 'set_tax_retainer') void onApply('set_tax_retainer', { enable: !taxOn });
      else if (g === 'offshore_transfer') openOffshoreTransferModal(ccy, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-biz-cmd]').forEach((btn) => btn.addEventListener('click', async () => {
      const cmd = btn.dataset.bizCmd;
      const bid = Number(btn.dataset.bizId);
      const biz = items.find((x) => Number(x.entity_id) === bid) || null;
      if (cmd === 'manage' || cmd === 'set_business_levers' || cmd === 'inject_business_capital') {
        if (extraHandlers && typeof extraHandlers.onOpenBusinessLevers === 'function' && biz) {
          (extraHandlers.onOpenBusinessLevers as (b: PanelRecord, tab: string) => void)(biz, cmd === 'inject_business_capital' ? 'capital' : 'ops');
          return;
        }
        void onApply('set_business_levers', {
          business_id: bid, headcount: Number((biz && biz.headcount) || 1) + 1,
          pricing_lever: Number((biz && biz.pricing_lever) ?? 0), marketing_lever: Number((biz && biz.marketing_lever) ?? 0.1),
          reinvest_lever: Number((biz && biz.reinvest_lever) ?? 0.2), has_gm: Boolean(biz && biz.has_gm),
        });
      } else if (cmd === 'exit_business') {
        await confirmAndExitBusiness(bid, onApply, ru);
      }
    }));
    el.querySelectorAll<HTMLElement>('[data-open-hosp-modal]').forEach((btn) => btn.addEventListener('click', () => {
      const biz = items.find((x) => Number(x.entity_id) === Number(btn.dataset.openHospModal));
      if (biz) openHospitalityModal(biz, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-expand-venue]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('expand_venue_location', { business_id: Number(btn.dataset.expandVenue) });
    }));
  }
}
