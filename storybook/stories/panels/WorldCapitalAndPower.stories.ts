import type { Meta, StoryObj } from '@storybook/html-vite';
import { renderCapitalPanel } from '../../../internal/webui/src/render_capital.js';
import { renderPowerPanel, openElectionBallotModal } from '../../../internal/webui/src/render_power.js';
import { renderWorldGroup, renderPeopleGroup } from '../../../internal/webui/src/render_center.js';
import { state } from '../../../internal/webui/src/state.js';
import type { PanelViewData } from '../../../internal/webui/src/types/panels.js';
import type { GenericDomainView } from '../../../internal/webui/src/types/renderers.js';
import {
  hydrateMockState,
  createMockCountries,
  mountDOMStory,
  ensureStoryDialogShell,
  money,
  storyLocale,
} from '../_fixtures/mock_data.js';
import { TW, btnClass } from '../../../internal/webui/src/ui_kit.js';

type CapitalSub = 'fo' | 'geo' | 'remit' | 'ledger';
type PowerSub = 'civic' | 'secrets' | 'crime' | 'items';

interface WorldCapitalPowerArgs {
  capitalSub: CapitalSub;
  powerSub: PowerSub;
}

const meta: Meta<WorldCapitalPowerArgs> = {
  title: 'Domain Panels/World, Capital, People & Power',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderWorldGroup`, `renderPeopleGroup`, `renderCapitalPanel` (`fo`/`geo`/`remit`/`ledger`), `renderPowerPanel` (`secrets`/`crime`/`civic`/`items`), and `openElectionBallotModal`.',
      },
    },
  },
  argTypes: {
    capitalSub: { control: 'select', options: ['fo', 'geo', 'remit', 'ledger'] },
    powerSub: { control: 'select', options: ['civic', 'secrets', 'crime', 'items'] },
  },
  args: {
    capitalSub: 'fo',
    powerSub: 'civic',
  },
};

export default meta;

export const WorldCapitalAndPowerWorkspace: StoryObj<WorldCapitalPowerArgs> = {
  render: ({ capitalSub, powerSub }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    const countries = createMockCountries(locale);

    const capitalViews: Record<CapitalSub, GenericDomainView & PanelViewData> = {
      fo: { meta: { active: true, tier_label: 'Single Family Office', strategy_label: 'Endowment Balanced', aum: money(14500000, '€', 'EUR'), gp_capital: money(11000000, '€', 'EUR'), lp_capital: money(3500000, '€', 'EUR'), hwm: money(14000000, '€', 'EUR'), accrued_carry: money(100000, '€', 'EUR'), monthly_opex: money(18500, '€', 'EUR') } },
      geo: { meta: { edges_count: 3, has_frozen_assets: false, frozen_offshore: money(0, '€', 'EUR'), escrow_total: money(0, '€', 'EUR') }, items: [{ from_iso3: 'GBR', to_iso3: 'CHE', kind: 'trade_pact', kind_label: ru ? 'Торговое соглашение' : 'Trade Pact', strength: 82 }] },
      remit: { meta: { abroad_count: 1 }, items: [{ entity_id: 205, name: ru ? 'Майя Браун' : 'Maya Brown', relation: 'aunt', country_iso3: 'DEU', fee_bps: 120, active_monthly: money(250, '€', 'EUR'), blocked: false }] },
      ledger: { meta: { conserved: true, net_worth_reserve: money(142850, '€', 'EUR'), equity_reserve: money(52309, '€', 'EUR'), total_debt_reserve: money(16364, '€', 'EUR'), resource_count: 2 }, items: [{ resource: 'EUR', balance: money(40826.49, '€', 'EUR'), fx_rate: 1.08 }] },
    };

    const parties = [
      { id: 'p_lib', name: ru ? 'Реформаторский альянс' : 'Reform Alliance', seat_share_pct: 42, approval_pct: 51, econ_axis: 15, inst_axis: 35, is_ruling: true, in_coalition: true },
      { id: 'p_lab', name: ru ? 'Социал-демократы' : 'Social Democrats', seat_share_pct: 36, approval_pct: 47, econ_axis: -25, inst_axis: 20, in_coalition: false },
    ];

    const powerViews: Record<PowerSub, GenericDomainView & PanelViewData> = {
      civic: {
        meta: {
          civic_track: 'competitive_parliamentary',
          title: ru ? 'Член парламента' : 'Member of Parliament',
          approval: 64,
          rule_of_law: 88,
          debt_to_gdp: 0.96,
          sovereign_rating: 'AA',
          in_office: true,
          can_vote: true,
          in_election_window: true,
          next_election_months: 14,
          parties,
        },
        items: [
          { rung: 1, role_badge: 'R1', title: ru ? 'Муниципальный советник' : 'City Councilor', salary_text: '€3,400/мес.', status: 'held', eligible: true, track_mode: 'election' },
          { rung: 3, role_badge: 'R3', title: ru ? 'Член парламента' : 'Member of Parliament', salary_text: '€7,900/мес.', status: 'active', eligible: true, track_mode: 'election' },
        ],
      },
      secrets: {
        meta: { own_count: 1, leverage_count: 1, active_ops_count: 0 },
        items: [
          { group: 'own', id: 's1', kind: 'offshore_account', kind_label: ru ? 'Офшорный траст' : 'Offshore Trust', severity: 32, band: 'low', exposed: false },
          { group: 'leverage', id: 's2', target_name: 'Marcus Vance', kind: 'procurement_kickback', kind_label: ru ? 'Конфликт интересов' : 'Procurement Conflict', severity: 68, band: 'high' },
        ],
      },
      crime: {
        meta: { legal_status: 'clean', heat: 0, syndicate_rank: 'none', convictions: 0 },
        items: [{ id: 'insider_tip', label: ru ? 'Инсайдерская торговля' : 'Insider Trading', tier: 2, success_odds: 0.62, arrest_risk: 0.24, available: true }],
      },
      items: {
        meta: {},
        items: [
          { group: 'owned', entity_id: 951, name: ru ? 'Профессиональный ноутбук' : 'Pro Workstation Laptop', category: 'tech', resale: money(1400, '€', 'EUR'), is_heirloom: false },
          { group: 'catalog', def_id: 'drivers_license', name: ru ? 'Водительские права' : "Driver's License", category: 'mobility', price: money(650, '€', 'EUR'), upkeep: money(0, '€', 'EUR'), available: true },
        ],
      },
    };

    const views = {
      world_news: { items: [{ date: '2058-08', domain: 'macro', sentiment: 'neutral', importance: 'notable', text: ru ? 'Торговый оборот ЕС вырос на 2.1%.' : 'European trade volume expanded 2.1% QoQ.' }] },
      estate: { meta: { heirship_label: 'UK Probate', will_preset: 'equal_heirs', will_preset_label: ru ? 'Поровну наследникам' : 'Equal Heirs', primary_heir_name: 'Leo Li', probate_pct: 2, est_estate_tax: money(0, '€', 'EUR'), term_life_active: true, term_life_face: money(500000, '€', 'EUR'), term_life_monthly: money(64, '€', 'EUR') }, items: [{ entity_id: 401, name: 'Leo Li', relation: 'Son', is_child: true, age_years: 4 }] },
      ...capitalViews,
      ...powerViews,
    };

    state.legacySub = 'estate';

    const html = `
      <div class="sb-stack">
        <div class="sb-demo-box sb-row">
          <button id="sb-open-ballot" class="${btnClass({ variant: 'primary' })}" type="button">${ru ? 'Открыть избирательный бюллетень' : 'Open Election Ballot Modal'}</button>
        </div>
        <div class="sb-grid-2">
          <div class="sb-demo-box sb-stack">
            <div class="sb-section-label">renderCapitalPanel ('${capitalSub}')</div>
            <div id="sb-capital-wrap"></div>
          </div>
          <div class="sb-demo-box sb-stack">
            <div class="sb-section-label">renderPowerPanel ('${powerSub}')</div>
            <div id="sb-power-wrap"></div>
          </div>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">renderWorldGroup ('map')</div>
          <div id="world-planners-sub" class="hidden"></div>
          <div id="world-content"></div>
        </div>
        <div class="sb-demo-box sb-stack">
          <div class="sb-section-label">renderPeopleGroup ('legacy' -> 'estate')</div>
          <div id="people-legacy-sub" class="${TW.subNav}"><button class="sub-btn active" data-legacy-sub="estate" type="button">Estate</button></div>
          <div id="people-content"></div>
        </div>
      </div>`;

    return mountDOMStory(html, (root) => {
      renderCapitalPanel(root.querySelector<HTMLElement>('#sb-capital-wrap'), capitalSub, capitalViews[capitalSub], () => {});
      renderPowerPanel(root.querySelector<HTMLElement>('#sb-power-wrap'), powerSub, powerViews[powerSub], () => {}, {});
      renderWorldGroup('map', countries, views, () => {}, () => {}, () => {});
      renderPeopleGroup('legacy', bundle.contacts, views, () => {}, {});
      root.querySelector('#sb-open-ballot')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-election-ballot', 'dlg-election-ballot-title', 'election-ballot-modal-body');
        openElectionBallotModal(parties, () => {});
      });
    });
  },
};
