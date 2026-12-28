import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  openDiscriminationClaimModal,
  openUndergroundStudyModal,
  openStudentLoanPlanModal,
  openHealthCoverageModal,
  openPublicHousingQueueModal,
  openWithdrawFrozenDepositModal,
} from '../../../internal/webui/src/render_center.js';
import { hydrateMockState, mountDOMStory, money, storyLocale } from '../_fixtures/mock_data.js';
import { TW, btnClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Domain Panels/v5.0.0 Realism & Regime Modals',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers the six v5.0.0 transactional modal launchers (`openDiscriminationClaimModal`, `openUndergroundStudyModal`, `openStudentLoanPlanModal`, `openHealthCoverageModal`, `openPublicHousingQueueModal`, `openWithdrawFrozenDepositModal`).',
      },
    },
  },
};

export default meta;

export const V500ModalsGallery: StoryObj = {
  render: (_args, ctx) => {
    const locale = storyLocale(ctx.globals);
    const ru = locale === 'ru';
    const noopApply = () => Promise.resolve({ applied: true });
    const mockOv = {
      country_iso3: 'SGP',
      underground_study_count: 3,
      student_loan_plan: 'idr_10pct',
      pslf_months: 42,
      cobra_coverage_kind: 'cobra',
      cobra_months_left: 14,
      public_housing_queue: 'sgp_hdb_bto',
      public_housing_ticks: 9,
      frozen_deposit_local: money(50000, '$', 'USD'),
      national_regime_flags: ['sgp_hdb_bto'],
    };
    return mountDOMStory('', (root) => {
      hydrateMockState(locale);
      const wrap = document.createElement('div');
      wrap.className = TW.actionRow;
      const launchers: [string, () => void][] = [
        [ru ? 'Иск о дискриминации' : 'Discrimination Claim', () => openDiscriminationClaimModal(ru, noopApply)],
        [ru ? 'Подпольное обучение' : 'Underground Study', () => openUndergroundStudyModal(mockOv, ru, noopApply)],
        [ru ? 'План студ. займа' : 'Student Loan Plan', () => openStudentLoanPlanModal(mockOv, ru, noopApply)],
        [ru ? 'COBRA / Биржа' : 'Health Coverage', () => openHealthCoverageModal(mockOv, ru, noopApply)],
        [ru ? 'Очередь госжилья' : 'Public Housing Queue', () => openPublicHousingQueueModal(mockOv, ru, noopApply)],
        [ru ? 'Замороженный депозит' : 'Frozen Deposit Cash-Out', () => openWithdrawFrozenDepositModal(mockOv, ru, noopApply)],
      ];
      for (const [label, fn] of launchers) {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = btnClass();
        btn.textContent = label;
        btn.addEventListener('click', fn);
        wrap.appendChild(btn);
      }
      root.appendChild(wrap);
    });
  },
};
