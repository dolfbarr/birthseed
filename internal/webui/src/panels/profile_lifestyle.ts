/* Lifestyle, Weekly Rhythm, Hobbies, Pets & Personal Goals View */

import { state } from '../state.js';
import { esc, formatMoney, formatMonths, formatBlocks, renderSkeleton } from '../format.js';
import { icon, humanizeEnum, infoTip } from '../i18n_ui.js';
import { card, lockedAction, emptyState, resolveText, infoPopover } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import { openLabeledFieldsModal } from './center_shared.js';
import {
  RHYTHM_SLOT_COLORS,
  isMedicalSubscription,
  hobbyTipHtml,
  resolveProfilePanelBase,
  renderActiveSubscriptionRows,
  bindSubscriptionActions,
} from './profile_shared.js';
import { renderHealthView, openCustomGoalModal } from './profile_health.js';
import {
  buildVisualRhythmBlocks,
  openLifeRhythmModal,
  openLivingStandardModal,
  openHobbiesModal,
  openPetsModal,
} from './profile_lifestyle_modals.js';
import type { LocalizedValue, MoneyLike } from '../types/app.js';
import type { HobbyItemLike, PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

// B. Dedicated Lifestyle, Weekly Rhythm, Hobbies, Pets & Personal Goals Panel (PT-08 / PT-09 / PT-38 / SYS-02 / SYS-03)
export function renderLifestyleView(
  wrap: HTMLElement | null,
  idData: PanelViewData | null | undefined,
  lifeOpts: PanelViewData | null | undefined,
  subsData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  if (!idData && !lifeOpts && !extra.agency_rhythm) {
    wrap.innerHTML = renderSkeleton('cards');
    return;
  }
  const { langStr, ru, idMeta, ov, age, subs } = resolveProfilePanelBase(idData, subsData, extra);
  const opts = (lifeOpts && Array.isArray(lifeOpts.items) ? lifeOpts.items : []) as PanelRecord[];
  // Non-medical subscriptions belong cleanly in Lifestyle (PT-07 / SYS-03)
  const activeNonMedPlans = subs.filter((s) => s.group === 'active' && !isMedicalSubscription(s));
  const catNonMedPlans = subs.filter((s) => s.group === 'catalog' && !isMedicalSubscription(s) && !s.owned);
  const arView = (extra.agency_rhythm || extra.agency) as PanelViewData | undefined;
  const ar = ((arView && arView.meta) || {}) as PanelRecord;
  const sancView = extra.sanctuary as PanelViewData | undefined;
  const sanc = ((sancView && sancView.meta) || {}) as PanelRecord;
  const rawBlocks = Array.isArray(ar.routine_blocks) && ar.routine_blocks.length === 6
    ? ar.routine_blocks
    : (Array.isArray(ar.rhythm_blocks) && ar.rhythm_blocks.length === 6 ? ar.rhythm_blocks : [10, 10, 6, 5, 5, 4]);
  const blocks = rawBlocks.map(Number);
  const slotLabels: LocalizedValue[] = Array.isArray(ar.rhythm_slot_labels) && ar.rhythm_slot_labels.length === 6
    ? (ar.rhythm_slot_labels as LocalizedValue[])
    : (ru
      ? ['Работа / Учёба', 'Отдых / Сон', 'Семья / Общение', 'Хобби / Ремесло', 'Спорт / Природа', 'Проекты']
      : ['Work / Study', 'Rest / Sleep', 'Family / Social', 'Hobbies / Craft', 'Fitness / Outdoors', 'Side Ventures']);
  const whims = (Array.isArray(ar.whims) ? ar.whims : []) as PanelRecord[];
  const goals = (Array.isArray(ar.custom_goals) ? ar.custom_goals : []) as PanelRecord[];
  const vows = (Array.isArray(ar.life_vows) ? ar.life_vows : []) as PanelRecord[];
  const moodlets = (Array.isArray(ar.moodlets) ? ar.moodlets : []) as PanelRecord[];
  const rituals = (Array.isArray(ar.rituals) ? ar.rituals : []) as PanelRecord[];
  // PT-09: Hide ALL age-locked / unavailable ritual cards; hide entire section when 0 eligible rituals exist
  const eligibleRituals = rituals.filter((r) => Boolean(r.active) || r.available !== false);
  const passions = (Array.isArray(sanc.passion_projects) ? sanc.passion_projects : []) as PanelRecord[];
  const passionOpts = (Array.isArray(sanc.passion_options) ? sanc.passion_options : []) as PanelRecord[];
  const collections = (Array.isArray(sanc.collections) ? sanc.collections : []) as PanelRecord[];
  const hobbies = (Array.isArray(idMeta.hobbies) ? idMeta.hobbies : []) as (HobbyItemLike | LocalizedValue)[];
  const petsList = (Array.isArray(idMeta.pets) ? idMeta.pets : (Array.isArray(sanc.pets) ? sanc.pets : [])) as PanelRecord[];
  const petCount = petsList.length || Number(idMeta.pet_count || ov.pet_count || 0);
  const loadWord = ru ? 'Нагрузка' : 'Load';
  const curYouthPolicy = String(idMeta.youth_allowance_policy_id || idMeta.youth_allowance_policy || 'balanced');

  // 1. Display-First Living Standard (18+) OR Youth Pocket Money Policy (6-17, UP-16 / PT-08)
  const curTierObj = opts.find((o) => Boolean(o.current) || Boolean(o.active) || (o.tier || o.id) === idMeta.lifestyle_tier) || opts[0] || null;
  const curTierCost = curTierObj
    ? (typeof curTierObj.monthly_cost === 'object' && curTierObj.monthly_cost !== null
      ? formatMoney(curTierObj.monthly_cost as MoneyLike)
      : resolveText(curTierObj.monthly_cost || curTierObj.cost_text, ''))
    : '';
  const curStressDelta = curTierObj ? Number(curTierObj.stress_delta || 0) : 0;
  const lifestyleCardHTML = age >= 18 ? `
    <div class="card" id="lifestyle-tier-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${esc(ru ? 'Уровень жизни и ежемесячный бюджет' : 'Living Standard & Monthly Lifestyle Tier')}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">
            ${esc(resolveText(idMeta.lifestyle_label || (curTierObj && curTierObj.label) || humanizeEnum(idMeta.lifestyle_tier), ru ? 'Скромный' : 'Modest'))}
            ${curTierCost ? ` · ${esc(curTierCost)}` : ''}
            ${curTierObj && curTierObj.bw_cost !== undefined ? ` · ${esc(loadWord)} ${esc(curTierObj.bw_cost)} · ${esc(ru ? 'Стресс' : 'Stress')} ${curStressDelta >= 0 ? '+' : ''}${curStressDelta}` : ''}
          </div>
        </div>
        <button id="btn-open-living-standard" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Изменить уровень жизни' : 'Change Living Standard')}</button>
      </div>
    </div>` : (age >= 6 ? card({
    id: 'youth-allowance-policy-card',
    title: esc(ru ? 'Карманные деньги · стратегия (6–17 лет)' : 'Youth Pocket Money Policy (Ages 6–17)'),
    badgeHtml: `<span class="${pillClass({ tone: 'accent' })}">${esc(resolveText(idMeta.youth_allowance_policy_label || humanizeEnum(curYouthPolicy), ''))}</span>`,
    bodyHtml: `
      <div class="${TW.cardGrid4}">
        ${([
          ['save', ru ? 'Копить (90% в копилку)' : 'Save Most (90% saved)', ru ? 'Быстрый старт к 18 годам' : 'Builds nest egg for age 18'],
          ['balanced', ru ? 'Сбалансировано (50/50)' : 'Balanced (50/50)', ru ? 'Умеренные траты и сбережения' : 'Steady savings + mood boost'],
          ['fun_friends', ru ? 'Друзья и прогулки' : 'Fun & Friends', ru ? 'Крепче дружба и настроение' : 'Higher friend warmth & mood'],
          ['books_hobbies', ru ? 'Книги и хобби' : 'Books & Hobbies', ru ? 'Ускоряет учёбу и хобби' : 'Boosts aptitude & hobby skill'],
        ] as const).map(([pid, plbl, pdesc]) => `
          <div class="${cx(TW.subCard, curYouthPolicy === pid && TW.selectedCard)}">
            <div class="${TW.bold}">${esc(plbl)}</div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(pdesc)}</div>
            <button class="${btnClass({ activeToggle: curYouthPolicy === pid, card: true })}" data-youth-policy="${pid}" ${curYouthPolicy === pid ? 'disabled' : ''} type="button">${esc(curYouthPolicy === pid ? (ru ? 'Выбрано' : 'Active') : (ru ? 'Выбрать' : 'Select'))}</button>
          </div>`).join('')}
      </div>`,
  }) : '');

  // 2. Display-First 40-Block Weekly Life Rhythm (PT-08 / PT-38: Hidden for age < 14, 6 distinct colors, sliders in modal!)
  const rhythmCardHTML = age >= 14 ? `
    <div class="card" id="life-rhythm-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${esc(ru ? 'Недельный ритм жизни · 40 блоков' : 'Weekly Life Rhythm · 40 Blocks')}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Баланс времени на неделю (1 блок ≈ 2 ч)' : 'Weekly time allocation (1 block ≈ 2 hrs)')}</div>
        </div>
        <div class="${TW.footerBtnGroup}">
          <span class="${pillClass({ tone: 'accent' })}" id="rhythm-total-pill">${blocks.reduce((a, b) => a + b, 0)}/40 · ${esc(loadWord)} ${esc(ar.rhythm_bw || 14)} ${infoTip('tip.bw')}</span>
          <button id="btn-open-life-rhythm" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Настроить ритм' : 'Configure Rhythm')}</button>
        </div>
      </div>
      <div class="${TW.rhythm40Strip}" id="rhythm-40-strip" aria-hidden="true">${buildVisualRhythmBlocks(blocks, slotLabels)}</div>
      <div class="${cx(TW.cardGrid3, TW.dividerTop)}">
        ${blocks.map((val, idx) => `
          <div class="${cx(TW.kvRow, TW.smallNote)}">
            <span><i class="${cx(TW.legDot, TW.uDotMr)}" style="background:${RHYTHM_SLOT_COLORS[idx % RHYTHM_SLOT_COLORS.length]}"></i>${esc(resolveText(slotLabels[idx], ''))}</span>
            <span class="${cx(TW.num, TW.bold)}">${esc(formatBlocks(val, langStr))}</span>
          </div>`).join('')}
      </div>
      ${moodlets.length ? `<div class="${cx(TW.moodletStrip, TW.dividerTop)}">${moodlets.map((m) => `<span class="${pillClass({ tone: Number(m.valence || 0) >= 0 ? 'pos' : 'warn' })}">${esc(resolveText(m.label, ''))} · ${esc(formatMonths(m.months_left as number | string | null | undefined, langStr))}</span>`).join('')}</div>` : ''}
    </div>` : '';

  // 3. Wishes, Fears & Personal Goals (Display-First Modal Builder UP-72)
  const agencyCardHTML = (age >= 6 || whims.length || goals.length) ? `
    <div class="${age >= 18 ? TW.cardGrid2 : 'form-stack'}" id="agency-wishes-vows-card">
      <div class="card">
        <div class="${TW.sectionHeaderRow}">
          <div>
            <strong class="${TW.cardTitle}">${esc(ru ? 'Желания, страхи и личные цели' : 'Wishes, Fears & Personal Goals')}</strong>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? `Исполнено желаний: ${Number(ar.total_whims_done || 0)}` : `Wishes fulfilled: ${Number(ar.total_whims_done || 0)}`)}</div>
          </div>
          ${age >= 12 ? `<button id="btn-open-custom-goal" class="${btnClass({ variant: 'primary', card: true })}" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Добавить цель' : 'Add Custom Goal')}</button>` : ''}
        </div>
        ${whims.length ? whims.map((w) => `
          <div class="${TW.kvRow}">
            <span><span class="${pillClass({ tone: w.kind === 'fear' ? 'warn' : 'accent' })}">${esc(w.kind === 'fear' ? (ru ? 'Страх' : 'Fear') : (ru ? 'Желание' : 'Wish'))}</span> ${esc(resolveText(w.label, ''))}<span class="${TW.metaInline}">${esc(formatMonths(w.months_left as number | string | null | undefined, langStr))}</span></span>
            <span class="${TW.footerBtnGroup}">
              ${w.kind === 'fear' && !w.confronted && age >= 18 ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-confront-fear="${esc(w.id)}" type="button">${esc(ru ? 'Преодолеть' : 'Confront')}</button>` : ''}
              <button class="${btnClass({ variant: 'icon' })}" data-dismiss-whim="${esc(w.id)}" type="button" aria-label="${esc(ru ? 'Скрыть' : 'Dismiss')}">${icon('x', TW.icoXs)}</button>
            </span>
          </div>`).join('') : emptyState({ iconId: 'i-spark', title: ru ? 'Новые желания появятся скоро' : 'Rolling Wishes', description: ru ? 'Новые желания появятся в следующем месяце.' : 'Rolling wishes appear as life unfolds.' })}
        ${goals.length ? `
          <div class="${cx(TW.dividerTop, TW.formStack)}">
            <div class="${TW.kpiLbl}">${esc(ru ? 'Активные личные цели' : 'Active Custom Goals')}</div>
            ${goals.map((g) => `<div class="${TW.subCard}"><div class="${TW.kvRow}"><strong>${esc(resolveText(g.title, ''))}</strong><span class="${pillClass({ tone: g.completed ? 'pos' : '' })}">${g.completed ? icon('check', TW.icoXs) : (g.deadline_left ? esc(formatMonths(g.deadline_left as number | string | null | undefined, langStr)) : esc(ru ? 'Активна' : 'Active'))}</span></div><div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(g.metric_label, ''))} ≥ ${esc(g.target_value)}</div></div>`).join('')}
          </div>` : ''}
      </div>

      ${age >= 18 ? card({
        title: esc(ru ? 'Личные жизненные обеты' : 'Personal Life Vows'),
        bodyHtml: vows.map((v) => `
          <div class="${TW.kvRow}">
            <div>
              <div class="${TW.bold}">${esc(resolveText(v.name || v.title, ''))} ${v.active ? `<span class="${pillClass({ tone: 'pos' })}">${esc(formatMonths(v.sustained_months as number | string | null | undefined, langStr))}</span>` : ''}</div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(v.desc, ''))}</div>
            </div>
            <div>
              ${!v.active
                ? `<button class="${btnClass({ card: true })}" data-take-vow="${esc(v.id)}" type="button">${esc(ru ? 'Принять' : 'Adopt')}</button>`
                : v.pending_crossroads
                  ? `<div class="${TW.actionRow}"><button class="${btnClass({ variant: 'primary', card: true })}" data-resolve-vow="${esc(v.id)}" data-vow-res="make_amends" type="button">${esc(ru ? 'Искупить' : 'Amends')}</button><button class="${btnClass({ card: true })}" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button></div>`
                  : `<button class="${btnClass({ card: true })}" data-resolve-vow="${esc(v.id)}" data-vow-res="renounce" type="button">${esc(ru ? 'Сложить' : 'Renounce')}</button>`}
            </div>
          </div>`).join('') || emptyState({ iconId: 'i-shield', title: ru ? 'Обетов пока нет' : 'No Vows Available', description: ru ? 'Личные обеты появятся по мере взросления.' : 'Personal life vows unlock as life progresses.' }),
      }) : ''}
    </div>` : '';

  // 4. Display-First Hobbies & Pets (PT-09 / SYS-02 / SYS-03: Zero inline selects; hide toddler pets; hide pet actions when 0 pets!)
  const hobbiesCardHTML = age >= 6 ? card({
    id: 'hobbies-clubs-card',
    title: `${icon('spark', TW.icoXs)} ${esc(ru ? 'Хобби и клубы' : 'Hobbies & Clubs')}`,
    actionsHtml: `
        <div class="${TW.footerBtnGroup}">
          <span class="${pillClass()}">${hobbies.length} ${esc(ru ? 'акт.' : 'active')}</span>
          <button id="btn-open-hobbies-modal" class="${btnClass({ variant: 'primary', card: true })}" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Начать хобби' : 'Start Hobby')}</button>
        </div>`,
    bodyHtml: hobbies.length ? hobbies.map((hb) => {
      const hbObj = hb && typeof hb === 'object' ? (hb as HobbyItemLike) : null;
      const hbId = hbObj ? String(hbObj.id || '') : String(hb);
      const hbLbl = resolveText(hbObj ? (hbObj.label || hbObj.name || humanizeEnum(hbId)) : hb, '');
      const hbTier = hbObj ? resolveText(hbObj.tier, '') : '';
      const hbTierKey = hbObj ? String(hbObj.tier_id || hbObj.tier_key || hbObj.tier || '').toLowerCase() : '';
      const hbSkill = hbObj ? Math.round(Number(hbObj.skill || 0)) : 0;
      const hbMedals = hbObj ? Number(hbObj.medals || 0) : 0;
      const isEliteTier = /elite|нац|академ|national/.test(hbTierKey);
      const isCompTier = !isEliteTier && /comp|клубн|турнир|youth|regional|сборн/.test(hbTierKey);
      let upgradeBtnHTML = '';
      if (!isEliteTier) {
        const guaranteedTip = ru
          ? 'Повышение гарантировано (100%) при выполнении условий'
          : 'Guaranteed promotion (100%) once requirements are met';
        if (!isCompTier && (age < 10 || hbSkill < 35)) {
          upgradeBtnHTML = lockedAction({
            label: ru ? 'Повысить ур.' : 'Upgrade Tier',
            shortReason: age < 10 ? (ru ? 'С 10 лет' : 'Age 10+') : (ru ? 'Навык 35+' : 'Skill 35+'),
            reason: ru ? 'Для клубных турниров нужен возраст 10+ и навык ≥ 35. Повышение гарантировано (100%) при выполнении условий.' : 'Club / Regional League requires age 10+ and skill >= 35. Guaranteed promotion (100%) once requirements are met.',
          });
        } else if (isCompTier && (age < 14 || hbSkill < 70 || (hbMedals < 1 && hbSkill < 80))) {
          upgradeBtnHTML = lockedAction({
            label: ru ? 'В сборную' : 'National Squad',
            shortReason: age < 14 ? (ru ? 'С 14 лет' : 'Age 14+') : (ru ? 'Навык 70+ и медаль' : 'Skill 70+ & Medal'),
            reason: ru ? 'Отбор в национальную сборную требует возраст 14+, навык ≥ 70 и турнирную медаль (или навык ≥ 80). Повышение гарантировано (100%) при выполнении условий.' : 'National Squad requires age 14+, skill >= 70 and a tournament medal (or skill >= 80). Guaranteed promotion (100%) once requirements are met.',
          });
        } else {
          upgradeBtnHTML = `<button class="${btnClass({ card: true })}" data-hobby-cmd="upgrade_hobby_tier" data-hobby-id="${esc(hbId)}" type="button" title="${esc(guaranteedTip)}">${esc(isCompTier ? (ru ? 'Отбор в сборную (100%)' : 'National Tryout (100%)') : (ru ? 'В клубную лигу (100%)' : 'Join Club League (100%)'))}</button>`;
        }
      }
      return `
        <div class="${TW.subCard}">
          <div class="${TW.kvRow}">
            <span class="${TW.kvLblWithTip}"><strong>${esc(hbLbl)}</strong>${hobbyTipHtml(hb, ru)}</span>
            <span class="${pillClass({ tone: 'accent' })}">${esc(hbTier ? `${hbTier} · ` : '')}${hbSkill}/100</span>
          </div>
          <div class="${cx(TW.actionRow, TW.dividerTop)}">
            ${upgradeBtnHTML}
            <button class="${btnClass({ card: true })}" data-hobby-cmd="attend_hobby_club" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Клуб' : 'Club')}</button>
            <button class="${btnClass({ card: true })}" data-hobby-cmd="enter_competition" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Конкурс' : 'Compete')}</button>
            <button class="${btnClass({ card: true })}" data-hobby-cmd="publish_work" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Опубликовать' : 'Publish')}</button>
            <button class="${btnClass({ variant: 'ghost', card: true })}" data-hobby-cmd="drop_hobby" data-hobby-id="${esc(hbId)}" type="button">${esc(ru ? 'Бросить' : 'Drop')}</button>
          </div>
        </div>`;
    }).join('') : emptyState({
      iconId: 'i-spark',
      title: ru ? 'Активных хобби пока нет' : 'No active hobbies yet',
      description: ru ? 'Выберите хобби, чтобы снижать стресс, развивать мастерство и открывать клубы.' : 'Pick a hobby to ease stress, build mastery, and join clubs.',
    }),
  }) : '';

  const petsCardHTML = age >= 16 ? card({
    id: 'pets-companions-card',
    title: `${icon('paw', TW.icoXs)} ${esc(ru ? 'Питомцы' : 'Pets & Companions')}`,
    actionsHtml: `
        <div class="${TW.actionRow}">
          <button id="btn-open-adopt-pet" class="${btnClass({ variant: 'primary', card: true })}" type="button">${icon('plus', TW.icoXs)} ${esc(ru ? 'Завести питомца' : 'Adopt Pet')}</button>
          ${petCount > 0 ? `<button id="btn-open-manage-pet" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Уход и кличка' : 'Train & Rename')}</button>` : ''}
        </div>`,
    bodyHtml: petCount > 0
      ? (petsList.length
        ? petsList.map((pt) => `<div class="${TW.kvRow}"><span class="${TW.bold}">${esc(resolveText(pt.name || pt.species, ru ? 'Питомец' : 'Pet'))}</span><span class="${pillClass({ tone: 'pos' })}">${esc(resolveText(pt.species_label || pt.species, ''))}</span></div>`).join('')
        : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? `Активных питомцев: ${petCount}.` : `Active companions: ${petCount}.`)}</div>`)
      : emptyState({
        iconId: 'i-paw',
        title: ru ? 'Питомцев пока нет' : 'No companions yet',
        description: ru ? 'Питомцы снижают ежемесячный стресс и дарят тепло дома.' : 'Companions ease monthly stress and brighten daily life.',
      }),
  }) : (age >= 6 ? card({
    id: 'pets-companions-card',
    title: `${icon('paw', TW.icoXs)} ${esc(ru ? 'Питомцы' : 'Pets & Companions')}`,
    bodyHtml: `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Самостоятельно завести питомца можно с 16 лет.' : 'Independent pet adoption unlocks at age 16.')}</div>`,
  }) : '');

  const hobbiesAndPetsHTML = (hobbiesCardHTML || petsCardHTML)
    ? `<div class="${hobbiesCardHTML && petsCardHTML ? TW.cardGrid2 : 'form-stack'}" id="hobbies-pets-grid">${hobbiesCardHTML}${petsCardHTML}</div>`
    : '';

  // 5. Signature Personal Rituals (PT-09: strictly eligible/active only; hide whole section if 0!)
  const ritualsCardHTML = eligibleRituals.length ? card({
    id: 'personal-rituals-card',
    title: `${esc(ru ? 'Личные ритуалы · 1–2 ед. нагрузки' : 'Daily Rituals · 1–2 Load')} ${infoTip('tip.bw')}`,
    badgeHtml: `<span class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Формируют главу «Как они жили»' : 'Shapes "How They Lived" Memoir')}</span>`,
    bodyHtml: `
      <div class="${TW.cardGrid2}">
        ${eligibleRituals.map((r) => `
          <div class="${cx(TW.subCard, Boolean(r.active) && TW.selectedCard)}">
            <div class="${TW.kvRow}">
              <span class="${TW.kvLblWithTip}"><strong class="${r.active ? TW.accent : ''}">${esc(resolveText(r.name || r.title, ''))}</strong>${infoPopover({ label: resolveText(r.name || r.title, ''), what: resolveText(r.desc, ''), formula: `${loadWord} ${Number(r.bandwidth || 1)} · ${resolveText(r.cost_text, '')}` })}</span>
              <span class="${pillClass()}">${esc(loadWord)} ${Number(r.bandwidth || 1)}${r.cost_text ? ` · ${esc(resolveText(r.cost_text, ''))}` : ''}</span>
            </div>
            ${r.desc ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(r.desc, ''))}</div>` : ''}
            <button class="${btnClass({ activeToggle: Boolean(r.active), card: true })}" data-toggle-ritual="${esc(r.id)}" type="button">${esc(r.active ? (ru ? 'Активен' : 'Active') : (ru ? 'Начать' : 'Start'))}</button>
          </div>`).join('')}
      </div>`,
  }) : '';

  // 6. Magnum Opus Passion Projects & Collections (18+, V32-UI-24: collapsed in <details> until started)
  const hasStartedPassionOrCol = passions.length > 0 || collections.some((c) => Number(c.owned_count || 0) > 0);
  const passionColInnerHTML = `
    <div class="${TW.cardGrid2}" id="passion-collections-card">
      <div class="card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Проекты дела жизни' : 'Magnum Opus Passion Projects')}</div>
        ${passions.map((p) => `
          <div class="${TW.subCard}">
            <div class="${TW.kvRow}"><strong>${esc(resolveText(p.title || p.name, ''))}</strong><span class="${pillClass({ tone: p.completed ? 'pos' : 'accent' })}">${p.completed ? esc(ru ? 'Реликвия' : 'Heirloom') : `${esc(p.progress_months)}/${esc(p.target_months)} ${esc(ru ? 'мес.' : 'm')}`}</span></div>
            ${p.inscription ? `<div class="${cx(TW.muted, TW.smallNote)}">“${esc(resolveText(p.inscription, ''))}”</div>` : ''}
            ${!p.completed ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-advance-passion="${esc(p.id)}" type="button">${esc(ru ? 'Продвинуть проект' : 'Workshop Sprint')}</button>` : ''}
          </div>`).join('')}
        ${passionOpts.length ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
          ${passionOpts.slice(0, 5).map((opt) => `<button class="${btnClass()}" data-start-passion="${esc(opt.kind)}" type="button">${esc(resolveText(opt.name, ''))} · ${esc(resolveText(opt.cost_text, ''))}</button>`).join('')}
        </div>` : ''}
      </div>

      <div class="card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Коллекции и личная галерея · 5/5' : 'Themed Collections & Gallery · 5/5')}</div>
        ${collections.slice(0, 7).map((col) => {
          const pieces = (Array.isArray(col.pieces) ? col.pieces : []) as PanelRecord[];
          const nextPiece = pieces.find((pc) => !pc.owned);
          return `
            <div class="${TW.kvRow}">
              <div>
                <div class="${TW.bold}">${esc(resolveText(col.name || col.title, ''))} <span class="${pillClass({ tone: col.completed ? 'pos' : '' })}">${Number(col.owned_count || 0)}/${Number(col.total_count || 5)}</span></div>
                <div class="${cx(TW.muted, TW.smallNote)}">${nextPiece ? `${esc(resolveText(nextPiece.name, ''))} · ${esc(resolveText(nextPiece.price_text || nextPiece.cost_text, ''))}` : (col.museum_loan ? esc(ru ? 'В музейной галерее' : 'On Museum Loan') : esc(ru ? 'Коллекция собрана' : 'Set Complete'))}</div>
              </div>
              <div>
                ${nextPiece ? `<button class="${btnClass({ card: true })}" data-acq-col="${esc(col.id)}" data-acq-piece="${esc(nextPiece.piece_id || nextPiece.id)}" type="button">${esc(ru ? 'Купить' : 'Acquire')}</button>` : ''}
                ${col.completed && !col.museum_loan ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-loan-col="${esc(col.id)}" type="button">${esc(ru ? 'В музей' : 'Museum Loan')}</button>` : ''}
              </div>
            </div>`;
        }).join('') || emptyState({ iconId: 'i-gem', title: ru ? 'Коллекций пока нет' : 'No collections started yet' })}
      </div>
    </div>`;
  const passionColHTML = age >= 18 && (passions.length || passionOpts.length || collections.length)
    ? (hasStartedPassionOrCol
      ? passionColInnerHTML
      : `<details class="studio-adv-details" id="lifestyle-magnum-details">
          <summary class="${TW.studioAdvSummary}">${esc(ru ? 'Проекты дела жизни и коллекции (необязательно)' : 'Magnum Opus Projects & Collections (Optional)')}</summary>
          ${passionColInnerHTML}
        </details>`)
    : '';

  // 7. Non-Medical Recurring Subscriptions (PT-07 / SYS-03: surfaced cleanly here for 18+ instead of leaking into Health!)
  const nonMedSubsHTML = age >= 18 && (activeNonMedPlans.length || catNonMedPlans.length) ? card({
    id: 'lifestyle-subscriptions-card',
    title: esc(ru ? 'Бытовые, транспортные и сервисные подписки' : 'Lifestyle, Transit & Service Subscriptions'),
    badgeHtml: `<span class="${pillClass()}">${activeNonMedPlans.length} ${esc(ru ? 'акт.' : 'active')}</span>`,
    bodyHtml: `
      ${renderActiveSubscriptionRows(activeNonMedPlans, ru)}
      ${catNonMedPlans.slice(0, 6).map((p) => `
        <div class="${TW.kvRow}">
          <span>${esc(resolveText(p.name, ''))}</span>
          <span class="${TW.footerBtnGroup}">
            <span class="${pillClass({ extra: TW.num })}">${esc(formatMoney(p.upkeep as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'mo')}</span>
            ${p.blocked
              ? lockedAction({ label: ru ? 'Недоступно' : 'Unavailable', reason: resolveText(p.reason, '') })
              : `<button class="${btnClass({ card: true })}" data-buy-sub="${esc(p.def_id)}" type="button">${esc(ru ? 'Оформить' : 'Subscribe')}</button>`}
          </span>
        </div>`).join('')}`,
  }) : '';

  const fallbackEarlyHTML = (!lifestyleCardHTML && !rhythmCardHTML && !agencyCardHTML && !hobbiesAndPetsHTML && !ritualsCardHTML)
    ? emptyState({
      iconId: 'i-spark',
      title: ru ? 'Раннее детство' : 'Early Childhood',
      description: ru ? 'Увлечения, карманные деньги и личный ритм откроются по мере взросления.' : 'Hobbies, allowance policies, and weekly rhythm unlock as you grow up.',
    })
    : '';

  const dailyLivingGroupHTML = (lifestyleCardHTML || rhythmCardHTML || nonMedSubsHTML)
    ? `<div class="panel-body-stack" id="lifestyle-daily-living">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Повседневная жизнь и ритм' : 'Daily Living & Routine')}</div>
        ${lifestyleCardHTML}
        ${rhythmCardHTML}
        ${nonMedSubsHTML}
      </div>` : '';

  const personalPursuitsGroupHTML = (agencyCardHTML || hobbiesAndPetsHTML || ritualsCardHTML || passionColHTML)
    ? `<div class="panel-body-stack" id="lifestyle-personal-pursuits">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Личные цели и увлечения' : 'Personal Pursuits')}</div>
        ${agencyCardHTML}
        ${hobbiesAndPetsHTML}
        ${ritualsCardHTML}
        ${passionColHTML}
      </div>` : '';

  wrap.innerHTML = `
    ${fallbackEarlyHTML}
    ${dailyLivingGroupHTML}
    ${personalPursuitsGroupHTML}`;

  // Wire handlers
  const openLivingBtn = wrap.querySelector('#btn-open-living-standard');
  if (openLivingBtn) {
    openLivingBtn.addEventListener('click', () => openLivingStandardModal(idMeta, opts, onApply, langStr));
  }
  const openRhythmBtn = wrap.querySelector('#btn-open-life-rhythm');
  if (openRhythmBtn) {
    openRhythmBtn.addEventListener('click', () => openLifeRhythmModal(ar, onApply, langStr));
  }
  const openHobbiesBtn = wrap.querySelector('#btn-open-hobbies-modal');
  if (openHobbiesBtn) {
    openHobbiesBtn.addEventListener('click', () => openHobbiesModal(hobbies, age, onApply, langStr));
  }
  const openAdoptPetBtn = wrap.querySelector('#btn-open-adopt-pet');
  if (openAdoptPetBtn) {
    openAdoptPetBtn.addEventListener('click', () => openPetsModal('adopt', idMeta, onApply, langStr));
  }
  const openManagePetBtn = wrap.querySelector('#btn-open-manage-pet');
  if (openManagePetBtn) {
    openManagePetBtn.addEventListener('click', () => openPetsModal('manage', idMeta, onApply, langStr));
  }
  wrap.querySelectorAll<HTMLElement>('[data-youth-policy]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('modern:cmd:set_youth_allowance_policy', { policy: btn.dataset.youthPolicy });
    });
  });
  const openGoalBtn = wrap.querySelector('#btn-open-custom-goal');
  if (openGoalBtn) {
    openGoalBtn.addEventListener('click', () => openCustomGoalModal(onApply, langStr));
  }
  wrap.querySelectorAll<HTMLElement>('[data-dismiss-whim]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('dismiss_whim', { whim_id: btn.dataset.dismissWhim });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-confront-fear]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('confront_fear', { whim_id: btn.dataset.confrontFear });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-take-vow]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('take_life_vow', { vow_id: btn.dataset.takeVow });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-resolve-vow]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('resolve_vow_crossroads', { vow_id: btn.dataset.resolveVow, resolution: btn.dataset.vowRes });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-toggle-ritual]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('toggle_ritual', { ritual_id: btn.dataset.toggleRitual });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-start-passion]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      const kind = btn.dataset.startPassion || '';
      const contacts = ((state.bundle && state.bundle.contacts) || []).filter((c) => c && c.alive !== false && Number(c.entity_id) > 0);
      const opened = openLabeledFieldsModal({
        id: 'dlg-start-passion',
        title: ru ? 'Начать проект дела жизни' : 'Start Passion Project',
        bodyHtml: `
          <label class="${TW.fieldLabel}" for="passion-title-inp"><span>${esc(ru ? 'Название (необязательно)' : 'Custom Title (optional)')}</span>
            <input id="passion-title-inp" class="${TW.textInput}" type="text" maxlength="60" placeholder="${esc(ru ? 'Напр. Семейная хроника…' : 'e.g. Magnum Opus…')}">
          </label>
          ${contacts.length ? `<label class="${TW.fieldLabel}" for="passion-cobuilder-sel"><span>${esc(ru ? 'Соавтор / партнёр (необязательно)' : 'Co-Builder (optional)')}</span>
            <select id="passion-cobuilder-sel" class="${TW.selectInput}">
              <option value="0">${esc(ru ? 'В одиночку' : 'Solo Project')}</option>
              ${contacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.full_name || `#${c.entity_id}`)}</option>`).join('')}
            </select>
          </label>` : ''}`,
        confirmLabel: ru ? 'Начать проект' : 'Start Project',
        cmd: 'start_passion_project',
        buildPayload: (body) => {
          const tInp = body.querySelector<HTMLInputElement>('#passion-title-inp');
          const cSel = body.querySelector<HTMLSelectElement>('#passion-cobuilder-sel');
          const payload: PanelRecord = { kind };
          if (tInp && tInp.value.trim()) payload.title = tInp.value.trim();
          const coId = Number((cSel && cSel.value) || 0);
          if (coId > 0) payload.co_builder_id = coId;
          return payload;
        },
        onApply,
      });
      if (!opened) void onApply('start_passion_project', { kind });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-advance-passion]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('advance_passion_project', { project_id: btn.dataset.advancePassion });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-acq-col]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('acquire_collection_piece', { collection_id: btn.dataset.acqCol, piece_id: btn.dataset.acqPiece });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-loan-col]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('loan_collection_to_museum', { collection_id: btn.dataset.loanCol });
    });
  });
  bindSubscriptionActions(wrap, onApply);
  wrap.querySelectorAll<HTMLElement>('[data-hobby-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply || !btn.dataset.hobbyCmd) return;
      void onApply(btn.dataset.hobbyCmd, { discipline: btn.dataset.hobbyId });
    });
  });
}

// Backward-compatible export for unit tests that call renderHealthLifestyleView directly
export function renderHealthLifestyleView(
  wrap: HTMLElement | null,
  idData: PanelViewData | null | undefined,
  lifeOpts: PanelViewData | null | undefined,
  subsData: PanelViewData | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (extra && extra.mode === 'health') {
    return renderHealthView(wrap, idData, subsData, onApply, extra);
  }
  return renderLifestyleView(wrap, idData, lifeOpts, subsData, onApply, extra);
}
