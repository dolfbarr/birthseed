import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderCashflowAndTaxView,
  renderBalanceAndLoansView,
  renderExtendedMarketsSection,
  bindExtendedMarketsEvents,
  renderFIREPlannerEnhanced,
  openFIRECalculatorModal,
  openCreditActionModal,
  openBondsCDModal,
} from '../../../internal/webui/src/render_money.js';
import {
  renderMoneyGroup,
  renderFullMarkets,
  renderTradeTicket,
  openAutoInvestModal,
  openHospitalityModal,
  openWillModal,
} from '../../../internal/webui/src/render_center.js';
import { state } from '../../../internal/webui/src/state.js';
import type { MarketRowDTO } from '../../../internal/webui/src/types/app.js';
import {
  hydrateMockState,
  mountDOMStory,
  ensureStoryDialogShell,
  money,
  storyLocale,
} from '../_fixtures/mock_data.js';
import { TW, cx, btnClass } from '../../../internal/webui/src/ui_kit.js';

interface MoneyWorkspaceArgs {
  moneySub: string;
}

const meta: Meta<MoneyWorkspaceArgs> = {
  title: 'Domain Panels/Money, Markets, Credit & Planners',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers 100% of `render_money.js` (`renderCashflowAndTaxView`, `renderBalanceAndLoansView`, `renderExtendedMarketsSection`, `bindExtendedMarketsEvents`, `renderFIREPlannerEnhanced`, `openFIRECalculatorModal`, `openCreditActionModal`, `openBondsCDModal`) plus Money screens/modals from `render_center.js` (`renderMoneyGroup`, `renderFullMarkets`, `renderTradeTicket`, `openAutoInvestModal`, `openHospitalityModal`, `openWillModal`).',
      },
    },
  },
  argTypes: {
    moneySub: { control: 'select', options: ['cashflow', 'balance', 'markets', 'businesses'] },
  },
  args: {
    moneySub: 'cashflow',
  },
};

export default meta;

export const MoneyWorkspaceAndPlanners: StoryObj<MoneyWorkspaceArgs> = {
  render: ({ moneySub }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);

    const cfData = {
      meta: {
        total_income: money(8484, '€', 'EUR'),
        total_expenses: money(6519, '€', 'EUR'),
        total_tax: money(2290, '€', 'EUR'),
        total_housing: money(1058, '€', 'EUR'),
        total_living: money(2110, '€', 'EUR'),
        total_debt_service: money(1061, '€', 'EUR'),
        net_monthly: money(1965, '€', 'EUR'),
        savings_rate_pct: 23.2,
        passive_coverage_pct: 16.3,
        dti_pct: 14.2,
        cash_runway_months: 24,
        has_debt: true,
        banking_tier: 'formal_bank',
        banking_tier_label: ru ? 'Банковский счёт' : 'Formal Banking',
      },
      items: [
        { group: 'active_income', label: ru ? 'Основная зарплата' : 'Primary Salary', amount: money(7420, '€', 'EUR') },
        { group: 'passive_income', label: ru ? 'Дивиденды' : 'Dividends', amount: money(1064, '€', 'EUR') },
        { group: 'tax_and_statutory', label: ru ? 'Подоходный налог' : 'Income Tax', amount: money(2290, '€', 'EUR') },
        { group: 'housing', label: ru ? 'Ипотека и ЖКХ' : 'Mortgage & Utilities', amount: money(1450, '€', 'EUR') },
        { group: 'living', label: ru ? 'Жизнь и семья' : 'Living & Household', amount: money(2779, '€', 'EUR') },
      ],
    };

    const taxData = {
      meta: {
        country_iso3: 'GBR',
        country_name: ru ? 'Великобритания' : 'United Kingdom',
        tax_regime: 'progressive_pit',
        effective_pit_pct: 27.0,
        cap_gains_rate_pct: 20.0,
        ytd_realized_pnl: money(4200, '€', 'EUR'),
        loss_carryforward: money(0, '€', 'EUR'),
      },
      items: [
        { bracket: 'Basic', range: '€12.5k–€50k', rate_pct: 20, taxable: money(37500, '€', 'EUR'), tax_due: money(7500, '€', 'EUR'), active_slice: true },
        { bracket: 'Higher', range: '€50k–€125k', rate_pct: 40, taxable: money(32000, '€', 'EUR'), tax_due: money(12800, '€', 'EUR') },
      ],
    };

    const balData = {
      meta: {
        net_worth: money(142850, '€', 'EUR'),
        total_assets: money(359693, '€', 'EUR'),
        total_debt: money(216843, '€', 'EUR'),
        credit_score: 848,
        can_repay_debt: true,
        can_draw_credit: true,
        can_sbloc: true,
        credit_limit: money(35000, '€', 'EUR'),
      },
      items: [
        { key: 'real_estate', label: ru ? 'Недвижимость' : 'Real Estate', pct: 64.5, amount: money(232000, '€', 'EUR') },
        { key: 'equities', label: ru ? 'Акции и ETF' : 'Equities & ETFs', pct: 24.2, amount: money(86867, '€', 'EUR') },
        { key: 'cash', label: ru ? 'Наличные' : 'Cash', pct: 11.3, amount: money(40826, '€', 'EUR') },
      ],
    };

    const loansData = {
      items: [
        { loan_id: 501, loan_kind: 'mortgage', label: ru ? 'Ипотека (Манчестер)' : 'Residential Mortgage', remaining: money(216843, '€', 'EUR'), annual_rate_pct: 5.85, monthly_payment: money(1058.66, '€', 'EUR'), remaining_months: 288, can_refinance: true },
      ],
    };

    const extData = {
      meta: { angel_accredited: true, lp_qualified: false },
      items: [
        { group: 'bond', country_id: 1, iso3: 'GBR', country_name: ru ? 'Великобритания' : 'UK Gilts', yield_1y: 4.4, yield_5y: 4.2, yield_10y: 4.5, owned_value: money(12000, '€', 'EUR') },
        { group: 'deposit', deposit_id: 801, iso3: 'GBR', country_name: ru ? 'Срочный вклад 12м' : '12m Fixed CD', principal: money(15000, '€', 'EUR'), annual_rate: 4.75, tenor_months: 12 },
        { group: 'angel_offer', offer_slot: 0, deal_name: 'AeroGrid AI', sector: 'tech', min_ticket: '€10,000', maturity_mo: 48 },
      ],
    };

    const fireData = {
      meta: {
        fi_progress_pct: 28.4,
        fi_number: money(1500000, '€', 'EUR'),
        years_to_fi: 14,
        jurisdictions: [
          { country_name: ru ? 'Великобритания' : 'United Kingdom', iso3: 'GBR', effective_pit_rate: 0.27, effective_cgt_rate: 0.2, projected_fire_age: 46 },
          { country_name: ru ? 'Швейцария' : 'Switzerland', iso3: 'CHE', effective_pit_rate: 0.21, effective_cgt_rate: 0.0, projected_fire_age: 43 },
        ],
      },
      items: [
        { age: 32, net_worth: money(142850, '€', 'EUR') },
        { age: 40, net_worth: money(620000, '€', 'EUR') },
        { age: 48, net_worth: money(1680000, '€', 'EUR') },
      ],
    };

    const biz = {
      entity_id: 601,
      name: 'Northern Roasters Bistro',
      archetype: 'hospitality_venue',
      archetype_text: ru ? 'Ресторан' : 'Hospitality Venue',
      headcount: 8,
      venue_count: 1,
      revenue: money(28400, '€', 'EUR'),
      trailing_ebitda: money(6200, '€', 'EUR'),
      owner_equity: money(185000, '€', 'EUR'),
      is_hospitality: true,
      menu_tier: 'bistro',
      menu_tier_text: 'Bistro',
      hygiene_score: 94,
      star_rating: 2,
      reputation_score: 82,
    };

    const views = {
      cashflow: cfData,
      tax_breakdown: taxData,
      balance_sheet: balData,
      loans: loansData,
      markets_ext: extData,
      businesses: { meta: { tax_retainer_active: true, granted_patents_count: 1 }, items: [biz] },
    };

    state.tradeMarket = bundle.markets[0] as unknown as MarketRowDTO;
    state.tradeLiq = { items: [{ qty_millis: 1000, label: '1 share', gross_text: '€478.40' }] };

    const html = `
      <div class="sb-stack">
        <div class="sb-demo-box sb-row">
          <button id="sb-open-fire" class="${btnClass({ variant: 'primary' })}" type="button">${ru ? 'FIRE-калькулятор' : 'FIRE Calculator'}</button>
          <button id="sb-open-credit" class="${btnClass()}" type="button">${ru ? 'Кредит / Займ' : 'Borrow Credit'}</button>
          <button id="sb-open-bond" class="${btnClass()}" type="button">${ru ? 'Купить облигацию' : 'Buy Bond'}</button>
          <button id="sb-open-dca" class="${btnClass()}" type="button">${ru ? 'Автоинвестирование' : 'Auto-Invest DCA'}</button>
          <button id="sb-open-hosp" class="${btnClass()}" type="button">${ru ? 'Управление рестораном' : 'Hospitality Ops'}</button>
          <button id="sb-open-will" class="${btnClass()}" type="button">${ru ? 'Завещание' : 'Formal Will'}</button>
          <button id="sb-open-trade" class="${btnClass()}" type="button">${ru ? 'Тикет сделки' : 'Trade Ticket'}</button>
        </div>

        <div class="${TW.subNav}">
          ${['cashflow', 'balance', 'markets', 'businesses'].map((s) => `<button class="${cx(TW.subPill, s === moneySub && 'active')}" data-money-sub="${s}" type="button">${s}</button>`).join('')}
        </div>

        <div id="money-planners-sub" class="hidden"></div>
        <div id="money-content" class="sb-stack"></div>
        <div id="money-markets-wrap" class="sb-demo-box sb-stack">
          <div id="portfolio-summary"></div>
          <div id="markets-full-table"></div>
          <div id="markets-extended-wrap"></div>
          <div id="trade-ticket"></div>
        </div>

        <div class="sb-grid-2">
          <div id="sb-direct-cf" class="sb-demo-box"></div>
          <div id="sb-direct-bal" class="sb-demo-box"></div>
        </div>
        <div id="sb-direct-ext" class="sb-demo-box"></div>
        <div id="sb-direct-fire" class="sb-demo-box"></div>
      </div>`;

    return mountDOMStory(html, (root) => {
      renderMoneyGroup(moneySub, bundle.portfolio, bundle.markets, views, () => {}, () => {}, () => {}, {});
      renderFullMarkets(bundle.portfolio, bundle.markets, extData, () => {}, () => {});
      renderCashflowAndTaxView(root.querySelector<HTMLElement>('#sb-direct-cf'), cfData, taxData, () => {}, {});
      renderBalanceAndLoansView(root.querySelector<HTMLElement>('#sb-direct-bal'), balData, loansData, () => {}, () => {});
      const extEl = root.querySelector<HTMLElement>('#sb-direct-ext');
      if (extEl) {
        extEl.innerHTML = renderExtendedMarketsSection(extData, () => {});
        bindExtendedMarketsEvents(extEl, () => {});
      }
      const fireEl = root.querySelector<HTMLElement>('#sb-direct-fire');
      if (fireEl) {
        fireEl.innerHTML = renderFIREPlannerEnhanced(fireData.meta, fireData.items);
      }

      root.querySelector('#sb-open-fire')?.addEventListener('click', () => {
        void openFIRECalculatorModal(fireData);
      });
      root.querySelector('#sb-open-credit')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-credit-action', 'dlg-credit-action-title', 'credit-action-modal-body');
        openCreditActionModal('borrow', { age: 32, canDrawCreditLine: true, canSbloc: true, helocPropId: 0, loans: loansData.items }, () => {});
      });
      root.querySelector('#sb-open-bond')?.addEventListener('click', () => openBondsCDModal('bond', { countryId: 1, countryName: 'United Kingdom' }, () => {}));
      root.querySelector('#sb-open-dca')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-auto-invest', 'dlg-auto-invest-title', 'auto-invest-modal-body');
        openAutoInvestModal(() => {});
      });
      root.querySelector('#sb-open-hosp')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-hospitality-modal', 'dlg-hospitality-modal-title', 'hospitality-modal-body');
        openHospitalityModal(biz, () => {});
      });
      root.querySelector('#sb-open-will')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-will-modal', 'dlg-will-modal-title', 'will-modal-body');
        openWillModal({ meta: { will_preset: 'equal_heirs', heirship_label: 'UK Testamentary Freedom' }, items: [] }, () => {});
      });
      root.querySelector('#sb-open-trade')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-trade-ticket', 'dlg-trade-ticket-title', 'trade-ticket-modal-body', { footId: 'trade-ticket-modal-foot' });
        renderTradeTicket(() => {});
      });
    });
  },
};
