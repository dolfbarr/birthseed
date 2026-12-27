import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderKinshipFamilyView,
  renderMobilityAndTravelView,
  renderRelationshipsDatingView,
  renderPersonDossierModal,
  openFamilyPlanningModal,
  openSocialActionModal,
} from '../../../internal/webui/src/render_profile.js';
import {
  openRelocateCountryModal,
  openCityCompareModal,
  openTripModal,
  openLanguageCourseModal,
} from '../../../internal/webui/src/render_center.js';
import {
  hydrateMockState,
  createMockFamilyTree,
  createMockCountries,
  mountDOMStory,
  ensureStoryDialogShell,
  storyLocale,
} from '../_fixtures/mock_data.js';
import { btnClass } from '../../../internal/webui/src/ui_kit.js';

const meta: Meta = {
  title: 'Domain Panels/Kinship, Mobility, Relationships & Dossier',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderKinshipFamilyView`, `renderMobilityAndTravelView`, `renderRelationshipsDatingView`, `renderPersonDossierModal`, `openFamilyPlanningModal`, `openSocialActionModal`, `openRelocateCountryModal`, `openCityCompareModal`, `openTripModal`, and `openLanguageCourseModal`.',
      },
    },
  },
};

export default meta;

export const KinshipRelationshipsAndMobility: StoryObj = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    const bundle = hydrateMockState(locale);
    const treeData = createMockFamilyTree(locale);
    const countries = createMockCountries(locale);

    const parentingData = { items: [{ child_id: 401, name: ru ? 'Лео Ли' : 'Leo Li', age_years: 4, focus: 'balanced', involvement: 82, trust: 90, school_plan_id: 'public', extracurriculars: [] }] };
    const elderData = { meta: { self_care_mode: 'independent' }, items: [] };
    const familyPlanData = { meta: { contraception_stance: 'standard', can_start_ivf: false, on_parental_leave: false } };

    const socialData = {
      meta: {
        committed_partner_count: 1,
        dating_profile: { active: false, platform: 'standard', intent: 'long_term', min_age: 26, max_age: 38, active_matches: 0, match_cap: 5 },
        household_finance_mode: 'proportional_split',
        circle_priorities: { family: 'high', friends: 'norm', work: 'norm', useful: 'low' },
      },
      items: [
        {
          group: 'contact',
          person_id: 203,
          name: ru ? 'София Уэбб' : 'Sophia Webb',
          relation: 'spouse',
          relation_text: ru ? 'Супруга' : 'Spouse',
          age_years: 31,
          city: ru ? 'Манчестер' : 'Manchester',
          occupation: ru ? 'Биоинформатик' : 'Bioinformatician',
          strength: 96,
          romance: 92,
          compatibility: 88,
          alive: true,
          available_actions: [{ kind: 'spend_time', title: ru ? 'Провести время' : 'Spend Quality Time', command_type: 'spend_time', payload: { contact_id: 203 }, enabled: true }],
        },
      ],
    };

    const mobData = {
      meta: {
        passports: ['GBR'],
        tax_residency_iso3: 'GBR',
        stay_months: 384,
        pr_req_months: 60,
        is_citizen: true,
        target_iso3: 'CHE',
        target_name: ru ? 'Швейцария' : 'Switzerland',
        visas: [],
        relocate_cities: [
          { city_id: 201, name: ru ? 'Цюрих' : 'Zurich', country_iso3: 'CHE', country_name: ru ? 'Швейцария' : 'Switzerland', move_cost_text: '€4,200', visa_status_text: ru ? 'Рабочая виза' : 'Work Visa', eligible_now: true },
        ],
        languages: [{ lang_id: 'deu', name: ru ? 'Немецкий' : 'German', cefr: 'B1', tuition_text: '€320/мес.', is_active_course: false }],
      },
      items: [{ name: ru ? 'Рабочая виза B' : 'Skilled Work Permit B', kind: 'skilled_work', fee_text: '€650', min_capital: '€5,000', odds_text: '84%', eligible: true }],
    };

    const travelData = {
      items: [
        { iso3: 'JPN', country: ru ? 'Япония' : 'Japan', visited: true, cost_text: '€2,100' },
        { iso3: 'CHE', country: ru ? 'Швейцария' : 'Switzerland', visited: false, cost_text: '€980' },
      ],
    };

    const html = `
      <div class="sb-stack">
        <div class="sb-demo-box sb-row">
          <button id="sb-open-dossier" class="${btnClass({ variant: 'primary' })}" type="button">${ru ? 'Досье контакта' : 'Open Person Dossier'}</button>
          <button id="sb-open-fplan" class="${btnClass()}" type="button">${ru ? 'Планирование семьи' : 'Family Planning'}</button>
          <button id="sb-open-social" class="${btnClass()}" type="button">${ru ? 'Семейный бюджет' : 'Household Finance'}</button>
          <button id="sb-open-reloc" class="${btnClass()}" type="button">${ru ? 'Переезд и визы' : 'Relocate & Visas'}</button>
          <button id="sb-open-compare" class="${btnClass()}" type="button">${ru ? 'Сравнить города' : 'Compare Cities'}</button>
          <button id="sb-open-trip" class="${btnClass()}" type="button">${ru ? 'Поездка' : 'Plan Trip'}</button>
          <button id="sb-open-lang" class="${btnClass()}" type="button">${ru ? 'Курс языка' : 'Language Course'}</button>
        </div>
        <div id="sb-rel-wrap" class="sb-demo-box"></div>
        <div id="sb-kin-wrap" class="sb-demo-box"></div>
        <div id="sb-mob-wrap" class="sb-demo-box"></div>
      </div>`;

    return mountDOMStory(html, (root) => {
      renderRelationshipsDatingView(root.querySelector<HTMLElement>('#sb-rel-wrap'), socialData, bundle.contacts, () => {}, {});
      renderKinshipFamilyView(root.querySelector<HTMLElement>('#sb-kin-wrap'), treeData, bundle.contacts, parentingData, elderData, familyPlanData, () => {}, {});
      renderMobilityAndTravelView(root.querySelector<HTMLElement>('#sb-mob-wrap'), mobData, travelData, () => {}, {});

      root.querySelector('#sb-open-dossier')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-person-detail', 'dlg-person-detail-title', 'person-detail-modal-body');
        renderPersonDossierModal({
          meta: {
            person_id: 203,
            full_name: ru ? 'София Уэбб' : 'Sophia Webb',
            relation: 'spouse',
            relation_text: ru ? 'Супруга' : 'Spouse',
            age_years: 31,
            city: ru ? 'Манчестер' : 'Manchester',
            country: ru ? 'Великобритания' : 'United Kingdom',
            occupation: ru ? 'Биоинформатик' : 'Bioinformatician',
            gender_text: ru ? 'Женщина' : 'Woman',
            nationality: 'GBR',
            alive: true,
            health: 95,
            strength: 96,
            trust: 94,
            romance: 92,
            influence: 64,
            strain: 6,
            compatibility: 88,
            compat_tier_text: ru ? 'Высокая совместимость' : 'High Compatibility',
            compat_factors: [{ label: ru ? 'Общие ценности' : 'Shared Values', delta: 14, delta_text: '+14' }],
            traits_text: [ru ? 'Аналитический ум' : 'Analytical'],
            shared_history: [{ date: '2054-06', text: ru ? 'Свадьба в Манчестере.' : 'Married in Manchester.' }],
            ties: [{ name: ru ? 'Лео Ли' : 'Leo Li', relation_text: ru ? 'Сын' : 'Son' }],
            available_actions: [{ kind: 'spend_time', title: ru ? 'Провести время' : 'Spend Quality Time', command_type: 'spend_time', payload: { contact_id: 203 }, enabled: true }],
          },
        }, () => {}, {});
      });

      root.querySelector('#sb-open-fplan')?.addEventListener('click', () => {
        openFamilyPlanningModal(familyPlanData, true, () => {}, locale);
      });
      root.querySelector('#sb-open-social')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-social-modal', 'dlg-social-modal-title', 'social-modal-body');
        openSocialActionModal('budget', socialData.meta, socialData.items[0], () => {});
      });
      root.querySelector('#sb-open-reloc')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-relocate-country', 'dlg-relocate-country-title', 'relocate-country-modal-body');
        openRelocateCountryModal(countries[2], mobData, () => {});
      });
      root.querySelector('#sb-open-compare')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-city-compare', 'dlg-city-compare-title', 'city-compare-modal-body');
        openCityCompareModal(countries[2], { items: [{ label: 'Median Wage', a_text: '€4,800', b_text: '€8,200' }] }, () => {});
      });
      root.querySelector('#sb-open-trip')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-trip', 'dlg-trip-title', 'trip-modal-body');
        openTripModal(countries[4], travelData, false, () => {});
      });
      root.querySelector('#sb-open-lang')?.addEventListener('click', () => {
        ensureStoryDialogShell('dlg-lang-course', 'dlg-lang-course-title', 'lang-course-modal-body');
        openLanguageCourseModal(countries[1], mobData, () => {});
      });
    });
  },
};
