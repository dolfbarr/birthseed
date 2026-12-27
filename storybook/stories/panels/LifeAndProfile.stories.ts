import type { Meta, StoryObj } from '@storybook/html-vite';
import {
  renderProfileIdentityView,
  renderHealthView,
  renderLifestyleView,
  renderHealthLifestyleView,
  openBeliefModal,
  openAspirationReflectionModal,
  openCustomGoalModal,
  openRoutineHabitsModal,
  openLifeRhythmModal,
  openLivingStandardModal,
  openHobbiesModal,
  openPetsModal,
} from '../../../internal/webui/src/render_profile.js';
import {
  renderLifeGroup,
  openEducationEnrollModal,
  openPropertyBuyModal,
  openCareerGuideModal,
  openCareerToolsModal,
} from '../../../internal/webui/src/render_center.js';
import { hydrateMockState, mountDOMStory, ensureStoryDialogShell, money, storyLocale } from '../_fixtures/mock_data.js';
import { TW, btnClass } from '../../../internal/webui/src/ui_kit.js';

interface LifeWorkspaceArgs {
  lifeSub: string;
}

const meta: Meta<LifeWorkspaceArgs> = {
  title: 'Domain Panels/Life, Profile, Health, Lifestyle & Modals',
  tags: ['autodocs'],
  parameters: {
    docs: {
      description: {
        component:
          'Covers `renderLifeGroup`, `renderProfileIdentityView`, `renderHealthView`, `renderLifestyleView`, `renderHealthLifestyleView`, plus all 12 Life transactional modal launchers (`openBeliefModal`, `openAspirationReflectionModal`, `openCustomGoalModal`, `openRoutineHabitsModal`, `openLifeRhythmModal`, `openLivingStandardModal`, `openHobbiesModal`, `openPetsModal`, `openEducationEnrollModal`, `openPropertyBuyModal`, `openCareerGuideModal`, `openCareerToolsModal`).',
      },
    },
  },
  argTypes: {
    lifeSub: { control: 'select', options: ['profile', 'career', 'education', 'health', 'lifestyle', 'housing', 'benchmarks'] },
  },
  args: {
    lifeSub: 'career',
  },
};

export default meta;

function createLifeFixtures(locale: 'en' | 'ru') {
  const ru = locale === 'ru';
  const idData = {
    meta: {
      age_years: 32,
      health: 92,
      stress: 28,
      biological_age: 31.6,
      sleep_quality: 80,
      diet_quality: 80,
      bio_sex_label: ru ? 'Мужской' : 'Male',
      gender_label: ru ? 'Мужчина' : 'Man',
      orientation_label: ru ? 'Гетероромантичный' : 'Heteroromantic',
      pronoun_policy_label: ru ? 'Он / его' : 'He / him',
      host_law: { summary_chip: ru ? 'Полная правовая защита' : 'Full Statutory Protection', public_expr_restricted: false },
      heritage_inline: ru ? 'Китайско-британское' : 'Chinese-British',
      belief_summary: ru ? 'Светский' : 'Secular',
      innate: { intellect: 15, physique: 13, charisma: 12, willpower: 14, luck: 11, edu_soft_cap: 88, social_soft_cap: 78 },
      congenital_traits: [ru ? 'Пространственное видение' : 'Spatial Vision'],
      earned_traits: [ru ? 'Дисциплинированный' : 'Disciplined'],
      hobbies: [{ id: 'chess', label: ru ? 'Шахматы' : 'Chess', tier: 2, skill: 64 }],
      passports: ['GBR'],
      tax_residency_iso3: 'GBR',
      tax_regime_text: ru ? 'Прогрессивная шкала Великобритании' : 'UK Progressive PIT',
      lifestyle_tier: 'comfortable',
      lifestyle_label: ru ? 'Комфортный' : 'Comfortable',
      birth_registered: true,
      habits: [],
      conditions: [],
      disabilities: [],
    },
    items: [
      { kind: 'language', name: ru ? 'Английский' : 'English', cefr: 'C2', is_native: true },
      { kind: 'language', name: ru ? 'Немецкий' : 'German', cefr: 'B1', is_active: true },
    ],
  };

  const subsData = {
    meta: { healthcare_regime: 'universal_single_payer' },
    items: [
      { group: 'active', slot: 'health_plan', def_id: 'private_dental', entity_id: 901, name: ru ? 'Частная стоматология' : 'Private Dental Plan', upkeep: money(85, '€', 'EUR'), owned: true },
    ],
  };

  const lifeOpts = {
    items: [
      { tier: 'frugal', label: ru ? 'Экономный' : 'Frugal', monthly_cost: money(1200, '€', 'EUR'), bw_cost: 6, stress_delta: 2 },
      { tier: 'comfortable', label: ru ? 'Комфортный' : 'Comfortable', monthly_cost: money(2400, '€', 'EUR'), bw_cost: 4, stress_delta: -2, current: true },
      { tier: 'affluent', label: ru ? 'Состоятельный' : 'Affluent', monthly_cost: money(5200, '€', 'EUR'), bw_cost: 3, stress_delta: -4 },
    ],
  };

  const agency_rhythm = {
    meta: {
      routine_blocks: [16, 4, 6, 4, 6, 4],
      rhythm_bw: 84,
      moodlets: [{ label: ru ? 'Карьерный подъём' : 'Career Momentum', valence: 'positive', months_left: 4 }],
      whims: [{ id: 'w1', kind: 'whim', label: ru ? 'Завершить партию в шахматном клубе' : 'Play a club chess match', months_left: 3 }],
      total_whims_done: 7,
      custom_goals: [{ id: 'g1', title: ru ? 'Накопить €250k' : 'Reach €250k Net Worth', metric_label: 'Net Worth', target_value: 250000, completed: false }],
      life_vows: [{ id: 'v1', name: ru ? 'Без потребительских долгов' : 'Zero Unsecured Debt', desc: ru ? 'Не брать потребительские кредиты' : 'Avoid unsecured personal loans', active: true, sustained_months: 18 }],
      rituals: [{ id: 'r1', name: ru ? 'Утренняя пробежка' : 'Morning Run', desc: ru ? '+здоровье, -стресс' : '+health, -stress', bandwidth: 2, cost_text: '€0/mo', active: true, available: true }],
    },
  };

  const sanctuary = {
    meta: {
      passion_projects: [{ id: 'pp1', title: ru ? 'Постройка деревянного каноэ' : 'Hand-Built Cedar Canoe', progress_months: 5, target_months: 12, completed: false }],
      passion_options: [{ kind: 'boat', name: ru ? 'Деревянная лодка' : 'Wooden Sailboat', cost_text: '€3,500' }],
      collections: [{ id: 'c1', name: ru ? 'Винтажные часы' : 'Vintage Horology', owned_count: 2, total_count: 5, completed: false, pieces: [{ piece_id: 'p1', name: 'Chronograph 1968', price_text: '€2,400', owned: true }] }],
      pets: [{ name: 'Biscuit', species: 'dog', species_label: ru ? 'Собака (Корги)' : 'Dog (Corgi)' }],
    },
  };

  const views = {
    identity: idData,
    subscriptions: subsData,
    lifestyle: lifeOpts,
    agency_rhythm,
    sanctuary,
    career: {
      meta: { career_name: ru ? 'Командир воздушного судна' : 'Airline Captain', salary_text: '€8,484/мес.', education: 92, credit_score: 848, employed: true, job_search_active: false, in_union: true },
      items: [
        { def_id: 'airline_captain', name: ru ? 'Командир воздушного судна' : 'Airline Captain', track_id: 'aviation', track_text: ru ? 'Транспорт и авиация' : 'Transport & Aviation', salary_text: '€8,484/мес.', eligible: true },
        { def_id: 'flight_ops_director', name: ru ? 'Директор лётных операций' : 'Flight Operations Director', track_id: 'aviation', track_text: ru ? 'Транспорт и авиация' : 'Transport & Aviation', salary_text: '€10,200/мес.', eligible: true },
      ],
    },
    education: {
      meta: { country_iso3: 'GBR', enrolled_degrees: [], earned_degrees: [{ tier: 'bachelors', label: ru ? 'Бакалавр инженерии' : 'B.Eng Aerospace Engineering' }], h_index: 2 },
      items: [
        { kind: 'degree', id: 'masters', label: ru ? 'Магистратура (M.Sc.)' : 'Master of Science (M.Sc.)', eligible: true, tuition_text: '€14,500/yr' },
      ],
    },
    housing: {
      meta: {
        housing_mode: ru ? 'Своё жильё' : 'Owned Home',
        mode_id: 'owned',
        tier: ru ? 'Семейный дом' : 'Family Home',
        tier_id: 'family_home',
        current_rent_text: '€0',
        owned_count: 1,
        commute_mode: 'public_transit',
        re_cities: [{ city_id: 1, name: ru ? 'Манчестер' : 'Manchester' }],
      },
      items: [
        { kind: 'property', entity_id: 701, property_class: 'residential', name: ru ? 'Жильё (Манчестер)' : 'Home (Manchester)', city: ru ? 'Манчестер' : 'Manchester', use_mode: 'primary', condition: 98, value_text: '€312,973', loan_text: '€216,843', is_primary: true },
        { kind: 'loan', monthly_payment: money(1058.66, '€', 'EUR') },
      ],
    },
    benchmarks: {
      country_iso3: 'GBR',
      age_years: 32,
      rows: [
        { label: ru ? 'Капитал' : 'Net Worth', value_text: '€142,850', cohort_pct: 84, country_pct: 79, global_pct: 94, summary_label: 'Top 16%' },
      ],
    },
  };

  return { idData, subsData, lifeOpts, agency_rhythm, sanctuary, views };
}

export const LifeWorkspaceTabs: StoryObj<LifeWorkspaceArgs> = {
  render: ({ lifeSub }, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    hydrateMockState(locale);
    const { idData, subsData, lifeOpts, agency_rhythm, sanctuary, views } = createLifeFixtures(locale);

    const html = `
      <div class="sb-stack">
        <div class="${TW.subNav}">
          ${['profile', 'career', 'education', 'health', 'lifestyle', 'housing', 'benchmarks']
            .map((s) => `<button class="sub-btn${s === lifeSub ? ' active' : ''}" data-life-sub="${s}" type="button">${s}</button>`)
            .join('')}
        </div>
        <div id="life-content" class="sb-stack"></div>
        <div class="sb-section-label">${ru ? 'Прямые рендереры профиля, здоровья и образа жизни' : 'Direct Profile, Health & Lifestyle Renderers'}</div>
        <div class="sb-grid-2">
          <div id="sb-direct-profile" class="sb-demo-box"></div>
          <div id="sb-direct-health" class="sb-demo-box"></div>
        </div>
        <div id="sb-direct-lifestyle" class="sb-demo-box"></div>
        <div id="sb-direct-combined" class="sb-demo-box"></div>
      </div>`;

    return mountDOMStory(html, (root) => {
      renderLifeGroup(lifeSub, views, () => {}, () => {}, {});
      renderProfileIdentityView(root.querySelector<HTMLElement>('#sb-direct-profile'), idData, () => {}, () => {}, { lang: locale });
      renderHealthView(root.querySelector<HTMLElement>('#sb-direct-health'), idData, subsData, () => {}, {});
      renderLifestyleView(root.querySelector<HTMLElement>('#sb-direct-lifestyle'), idData, lifeOpts, subsData, () => {}, { agency_rhythm, sanctuary });
      renderHealthLifestyleView(root.querySelector<HTMLElement>('#sb-direct-combined'), idData, lifeOpts, subsData, () => {}, { agency_rhythm, sanctuary });
    });
  },
};

export const LifeModalLaunchers: StoryObj<LifeWorkspaceArgs> = {
  render: (_args, { globals }) => {
    const locale = storyLocale(globals);
    const ru = locale === 'ru';
    hydrateMockState(locale);
    const { idData, lifeOpts, agency_rhythm, views } = createLifeFixtures(locale);

    const root = document.createElement('div');
    root.className = 'sb-demo-box sb-stack';
    const launchers: readonly [string, string][] = [
      ['belief', ru ? 'Религия (openBeliefModal)' : 'Belief Modal'],
      ['aspiration', ru ? 'Рефлексия типологии' : 'Aspiration Reflection'],
      ['goal', ru ? 'Личная цель' : 'Custom Goal'],
      ['routine', ru ? 'Сон и питание' : 'Sleep & Diet'],
      ['rhythm', ru ? 'Ритм недели' : 'Life Rhythm'],
      ['living', ru ? 'Уровень жизни' : 'Living Standard'],
      ['hobbies', ru ? 'Хобби' : 'Hobbies'],
      ['pets', ru ? 'Питомцы' : 'Pets'],
      ['edu', ru ? 'Поступление в ВУЗ' : 'Education Enroll'],
      ['prop', ru ? 'Покупка недвижимости' : 'Property / Mortgage'],
      ['guide', ru ? 'Гид карьер' : 'Career Guide'],
      ['tools', ru ? 'Подработка / инструменты' : 'Career Tools (Hustle)'],
    ];

    root.innerHTML = `
      <div class="sb-section-label">${ru ? 'Интерактивный запуск модалов вкладки «Жизнь»' : 'Interactive Life Modal Launchers'}</div>
      <div class="sb-row">
        ${launchers.map(([k, l]) => `<button class="${btnClass()}" data-launch-life-modal="${k}" type="button">${l}</button>`).join('')}
      </div>`;

    root.querySelectorAll<HTMLElement>('[data-launch-life-modal]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const k = btn.dataset.launchLifeModal;
        if (k === 'belief') openBeliefModal(idData.meta, () => {}, locale);
        else if (k === 'aspiration') openAspirationReflectionModal({ axes: [40, 20, -10, 50] }, [{ prompt: 'Risk vs Stability', left_label: 'Stability', right_label: 'Bold Venture' }], () => {}, locale);
        else if (k === 'goal') {
          ensureStoryDialogShell('dlg-custom-goal', 'dlg-custom-goal-title', 'custom-goal-modal-body');
          openCustomGoalModal(() => {}, locale);
        } else if (k === 'routine') openRoutineHabitsModal(idData.meta, () => {}, locale);
        else if (k === 'rhythm') openLifeRhythmModal(agency_rhythm.meta, () => {}, locale);
        else if (k === 'living') openLivingStandardModal(idData.meta, lifeOpts.items, () => {}, locale);
        else if (k === 'hobbies') openHobbiesModal(idData.meta.hobbies, 32, () => {}, locale);
        else if (k === 'pets') openPetsModal('adopt', idData.meta, () => {}, locale);
        else if (k === 'edu') {
          ensureStoryDialogShell('dlg-education-enroll', 'dlg-edu-enroll-title', 'edu-enroll-modal-body');
          openEducationEnrollModal(views.education, () => {}, () => {});
        } else if (k === 'prop') {
          ensureStoryDialogShell('dlg-property-buy', 'dlg-property-buy-title', 'property-buy-modal-body');
          openPropertyBuyModal(views.housing.meta, { meta: { market_price_text: '€315,000', rate_text: '5.85%' }, items: [] }, () => {}, () => {});
        } else if (k === 'guide') {
          ensureStoryDialogShell('dlg-career-guide', 'dlg-career-guide-title', 'career-guide-modal-body');
          openCareerGuideModal(views.education, () => {}, () => {});
        } else if (k === 'tools') {
          ensureStoryDialogShell('dlg-career-modal', 'dlg-career-modal-title', 'career-modal-body');
          openCareerToolsModal('hustle', views.career.meta, () => {});
        }
      });
    });

    return root;
  },
};
