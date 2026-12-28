/* Life Group Sub-Views: Career & Education */

import { state } from '../state.js';
import { formatMoney, formatMonths, esc } from '../format.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import {
  card,
  dataTable,
  emptyState,
  kpi,
  kpiStrip,
  segmentedControl,
  lockedAction,
  gatedActionButton,
  confirmDialog,
  resolveText,
} from '../ui_kit.js';
import { TW, cx, btnClass, pillClass } from '../tw_classes.js';
import {
  buildAvailabilityMap,
  localizeCareerTrack,
  resolveCountryName,
  buildCareerRoadmapTriggerHTML,
} from './center_shared.js';
import { openEducationEnrollModal, openCareerGuideModal } from './life_edu_property_modals.js';
import {
  openCareerToolsModal,
  openJobSearchPrefsModal,
  openIncorporateChannelModal,
  openCareerBudgetModal,
  openSellCatalogWorkModal,
  openIdolPostTrackModal,
  openSymphonyAuditionModal,
  openEducationOptionPickerModal,
  openEduDestinationPickerModal,
} from './life_career_modals.js';
import {
  openDiscriminationClaimModal,
  openUndergroundStudyModal,
  openStudentLoanPlanModal,
} from './v500_modals.js';
import type { MoneyLike } from '../types/app.js';
import type { DomainViewsMap, PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions } from '../types/panels.js';

export interface LifeCareerSectionArgs {
  el: HTMLElement;
  ru: boolean;
  ov: PanelRecord;
  age: number;
  data: PanelViewData;
  items: PanelRecord[];
  loadWord: string;
  views: DomainViewsMap;
  onApply: PanelApplyFn;
}

export interface LifeEducationSectionArgs {
  el: HTMLElement;
  ru: boolean;
  ov: PanelRecord;
  age: number;
  vis: PanelRecord;
  data: PanelViewData;
  items: PanelRecord[];
  views: DomainViewsMap;
  onApply: PanelApplyFn;
  extraHandlers: ProfileExtraOptions;
}

export function renderLifeCareerSection({
  el,
  ru,
  ov,
  age,
  data,
  items,
  loadWord,
  views,
  onApply,
}: LifeCareerSectionArgs): void {
  const meta = (data.meta || {}) as PanelRecord;
  const conscriptionCard = (ov.in_conscription || meta.in_conscription) ? `
    <div class="${cx('card', TW.conscriptionCard)}" id="conscription-status-panel">
      <div class="${TW.sectionHeaderRow}">
        <strong class="${TW.cardTitle}">${icon('shield', TW.icoXs)} ${esc(ru ? 'Срочная военная служба' : 'Active Conscription Service')}</strong>
        <span class="${pillClass({ tone: 'warn' })}">${esc(formatMonths(Number(ov.conscription_months_left || meta.conscription_months_left || 0), state.lang))}</span>
      </div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Гражданское трудоустройство приостановлено на время прохождения обязательной службы. Сохраняйте здоровье и дисциплину.' : 'Civilian employment is paused during mandatory service. Maintain health and discipline until discharge.')}</div>
    </div>` : '';

  const rows = items.slice(0, 30).map((r) => {
    const trackDisplay = resolveText(r.track_text, '') || localizeCareerTrack(r.track_id, state.lang) || String(r.sector || '');
    return `
    <tr>
      <td class="${TW.bold}">${esc(r.name)}</td>
      <td>${esc(trackDisplay)}</td>
      <td class="${TW.num}">${esc(r.salary_text || '')}</td>
      <td>${r.eligible ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-apply-job="${esc(r.def_id)}" type="button">${esc(ru ? 'Откликнуться' : 'Apply')}</button>` : `<span class="${cx(TW.muted, TW.smallNote)}">${esc(r.block_reason || (ru ? 'Недоступно' : 'Locked'))}</span>`}</td>
    </tr>`;
  }).join('');

  // Card-Based Studios (UP-64 / SYS-02: Display-First — zero inline <select> forms)
  const cs = views.creative_studio as PanelViewData | null | undefined;
  const csMeta = ((cs && cs.meta) || {}) as PanelRecord;
  const csCatalog = ((cs && cs.items) || []) as PanelRecord[];
  let studioHTML = '';
  if (cs && csMeta.unlocked) {
    const ch = (csMeta.channel || null) as PanelRecord | null;
    const proj = (csMeta.active_project || null) as PanelRecord | null;
    const policies = (csMeta.channel_policies || []) as PanelRecord[];
    const niches = (csMeta.channel_niches || []) as PanelRecord[];
    const projOpts = (csMeta.project_options || []) as PanelRecord[];
    const curNicheObj = niches.find((n) => ch && n.niche === ch.niche) || niches[0] || null;
    const curPolObj = policies.find((p) => Boolean(p.current)) || null;
    const projBlock = proj
      ? `<div class="${cx(TW.subCard, TW.selectedCard)}"><div class="${TW.kvRow}"><span>${icon('film', TW.icoXs)} ${esc(ru ? 'В производстве' : 'In Production')}: <strong>${esc(proj.medium_label)}</strong></span><span class="${cx(TW.num, TW.accent)}">${esc(proj.months_done)}/${esc(proj.months_total)} ${esc(ru ? 'мес.' : 'm')} · ${esc(ru ? 'Качество' : 'Quality')} ${Math.round(Number(proj.quality_score || 0))}</span></div></div>`
      : `<div class="${TW.studioCardGrid}">${projOpts.map((opt) => `
          <div class="${cx(TW.subCard, TW.studioTile)}">
            <div class="${TW.kvRow}"><strong>${icon('film', TW.icoXs)} ${esc(opt.label)}</strong><span class="${pillClass()}">${esc(formatMonths(opt.months as number | string | null | undefined, state.lang))}</span></div>
            <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Бюджет' : 'Budget')}: ${esc(formatMoney(opt.min_budget as MoneyLike | null | undefined))}</div>
            ${opt.can_start
              ? `<div class="${TW.actionRow}">
                  <button class="${btnClass({ card: true })}" data-start-creative="${esc(opt.medium)}" data-creative-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Запустить проект' : 'Produce')}</button>
                  <button class="${btnClass({ compact: true })}" data-start-creative-custom="${esc(opt.medium)}" data-creative-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Бюджет…' : 'Budget…')}</button>
                </div>`
              : lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: String(opt.block_reason || (ru ? 'Недостаточно средств или свободного времени для запуска проекта.' : 'Insufficient budget or bandwidth to launch this project.')) })}
          </div>`).join('')}</div>`;
    const catRows = csCatalog.slice(0, 8).map((w) => `<tr><td class="${TW.bold}">${esc(w.medium_label)}</td><td>${esc(w.award_label)}</td><td class="${TW.num}">${Math.round(Number(w.quality_score || 0))}</td><td class="${cx(TW.num, TW.pos)}">${w.rights_sold ? esc(ru ? 'Продано' : 'Sold') : esc(formatMoney(w.monthly_royalty as MoneyLike | null | undefined))}</td><td class="${TW.num}">${esc(formatMoney(w.lifetime_revenue as MoneyLike | null | undefined))}</td></tr>`).join('');
    const buyoutVal = csMeta.buyout_value as PanelRecord | undefined;
    const buyoutAmt = Boolean(buyoutVal && Number(buyoutVal.minor_units || buyoutVal.minor || 0) > 0);
    const idol = (csMeta.idol || {}) as PanelRecord;
    const sym = (csMeta.symphony || {}) as PanelRecord;
    const idolComebackBtnCls = btnClass({ variant: idol.can_debut ? 'secondary' : 'primary', card: true });
    const idolHTML = `
      <div class="${cx(TW.subCard, TW.dividerTop)}" id="idol-symphony-panel">
        <div class="${TW.kvRow}">
          <strong>${icon('music', TW.icoXs)} ${esc(ru ? 'Сценическое искусство: Айдол и Симфония' : 'Performing Arts: Idol & Symphony')}</strong>
          <span class="${pillClass()}">${idol.active ? `${esc(idol.stage_label || idol.stage)} · ${Number(idol.fanclub_size || 0).toLocaleString()} ${esc(ru ? 'фанатов' : 'fans')}` : sym.active ? `${esc(sym.chair_label || sym.chair_rank)}${sym.tier_label ? ` · ${esc(sym.tier_label)}` : ''}` : esc(ru ? 'Доступно к отбору' : 'Auditions Open')}</span>
        </div>
        ${idol.active ? `<div class="${cx(TW.smallNote, TW.muted)}">${esc(ru ? 'Вокал/Танцы' : 'Vocal/Dance')}: ${Math.round(Number(idol.vocal_skill || 0))}/${Math.round(Number(idol.dance_skill || 0))} · ${esc(ru ? 'Контракт' : 'Contract')}: ${esc(formatMonths(Number(idol.contract_months_left || 0), state.lang))} · ${esc(ru ? 'Долг стажёра' : 'Trainee Debt')}: ${esc(formatMoney(idol.trainee_debt as MoneyLike | null | undefined))}</div>` : ''}
        ${sym.active ? `<div class="${cx(TW.smallNote, TW.muted)}">${esc(ru ? 'Симфония' : 'Symphony')}: ${esc(sym.chair_label || '')} · ${esc(formatMoney(sym.monthly_stipend as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'm')} · ${Number(sym.concerts_played || 0)} ${esc(ru ? 'концертов' : 'concerts')}</div>` : ''}
        <div class="${TW.actionRow}">
          ${idol.can_audition ? `
            <button class="${btnClass({ card: true })}" data-idol-audition="indie" type="button">${esc(ru ? 'Айдол: Инди' : 'Idol: Indie')}</button>
            <button class="${btnClass({ card: true })}" data-idol-audition="mid_tier" type="button">${esc(ru ? 'Прослушивание айдола' : 'Audition Idol Agency')}</button>
            <button class="${btnClass({ card: true })}" data-idol-audition="big_agency" type="button">${esc(ru ? 'Айдол: Топ-агентство' : 'Idol: Big Agency')}</button>` : ''}
          ${idol.can_debut ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-idol-act="debut_eval" type="button">${esc(ru ? 'Оценка дебюта' : 'Debut Evaluation')}</button>` : ''}
          ${idol.can_comeback ? `<button class="${idolComebackBtnCls}" data-idol-act="comeback_tour" type="button">${esc(ru ? 'Камбэк и тур' : 'Comeback & Tour')}</button>` : ''}
          ${idol.active ? `<button class="${btnClass({ card: true })}" data-idol-act="renew_contract" type="button">${esc(ru ? 'Продлить контракт' : 'Renew Contract')}</button>` : ''}
          ${idol.active && idol.stage === 'group_active' ? `<button class="${btnClass({ card: true })}" data-idol-act="solo_pivot" type="button">${esc(ru ? 'Соло-дебют' : 'Solo Pivot')}</button>` : ''}
          ${idol.active ? `<button class="${btnClass({ card: true })}" data-idol-act="disband_transition" type="button">${esc(ru ? 'Пост-айдол переход…' : 'Post-Idol Transition…')}</button>` : ''}
          ${sym.can_audition ? `
            <button class="${btnClass({ card: true })}" data-symphony-audition="violin" type="button">${esc(ru ? 'Слепое прослушивание в оркестр' : 'Blind Symphony Audition')}</button>
            <button class="${btnClass({ compact: true })}" data-symphony-pick="1" type="button">${esc(ru ? 'Инструмент…' : 'Instrument…')}</button>` : ''}
        </div>
      </div>`;
    studioHTML = card({
      id: 'creative-studio-panel',
      title: `${icon('film', TW.icoXs)} ${esc(ru ? 'Творческая и медиа-студия' : 'Creative & Media Studio')}`,
      actionsHtml: `
        <div class="${TW.actionRow}">
          <span class="${pillClass({ tone: 'accent' })}">${esc(loadWord)} ${Number(csMeta.active_bandwidth || 0)} · ${esc(formatMoney(csMeta.total_royalties as MoneyLike | null | undefined))}</span>
          ${ch && age >= 18 ? `<button id="btn-incorp-channel" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Оформить канал в бизнес' : 'Incorporate Channel')}</button>` : ''}
          <button id="btn-open-creator-modal" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Настроить канал' : 'Configure Channel')}</button>
        </div>`,
      bodyHtml: `
      <div class="${TW.subCard}">
        <div class="${TW.kvRow}">
          <span>${esc(ru ? 'Медиа-канал' : 'Creator Channel')}: <strong>${esc((curNicheObj && curNicheObj.label) || (ru ? 'Не настроен' : 'Not configured'))}</strong>${curPolObj ? ` · ${esc(curPolObj.label)}` : ''}</span>
          ${ch ? `<span class="${cx(TW.num, TW.muted, TW.smallNote)}">${Number(ch.subscribers || 0).toLocaleString()} ${esc(ru ? 'подписчиков' : 'subs')} · ${esc(formatMoney(ch.ad_rev as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'm')}</span>` : ''}
        </div>
      </div>
      ${projBlock}
      ${catRows ? dataTable({
        columns: [
          { label: ru ? 'Проект' : 'Work' },
          { label: ru ? 'Оценка' : 'Reception' },
          { label: ru ? 'Качество' : 'Quality', num: true },
          { label: ru ? 'Роялти / мес.' : 'Royalty / mo', num: true },
          { label: ru ? 'Всего' : 'Lifetime', num: true },
        ],
        rowsHtml: catRows,
      }) : ''}
      ${buyoutAmt ? `<div class="${TW.actionRow}">
        <button class="${btnClass()}" data-sell-catalog="1" type="button">${esc(ru ? 'Продать права на каталог' : 'Sell Catalog IP Rights')} · ${esc(formatMoney(csMeta.buyout_value as MoneyLike | null | undefined))}</button>
        ${csCatalog.some((w) => !w.rights_sold && w.id) ? `<button class="${btnClass({ compact: true })}" data-sell-catalog-work="1" type="button">${esc(ru ? 'Продать отдельную работу…' : 'Sell Single Work…')}</button>` : ''}
      </div>` : ''}
      ${idolHTML}`,
    });
  }
  const inv = views.inventor_lab as PanelViewData | null | undefined;
  const invMeta = ((inv && inv.meta) || {}) as PanelRecord;
  const invItems = ((inv && inv.items) || []) as PanelRecord[];
  let inventorHTML = '';
  if (inv && invMeta.unlocked) {
    const invOpts = (invMeta.options || []) as PanelRecord[];
    const protoCards = `<div class="${TW.studioCardGrid}">${invOpts.map((opt) => `
      <div class="${cx(TW.subCard, TW.studioTile)}">
        <div class="${TW.kvRow}"><strong>${icon('flask', TW.icoXs)} ${esc(opt.label)}</strong><span class="${pillClass()}">${esc(formatMonths(opt.months as number | string | null | undefined, state.lang))}</span></div>
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Грант/бюджет' : 'R&D Cost')}: ${esc(formatMoney(opt.min_budget as MoneyLike | null | undefined))}</div>
        ${opt.can_start
          ? `<div class="${TW.actionRow}">
              <button class="${btnClass({ card: true })}" data-start-proto="${esc(opt.domain)}" data-proto-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Разработать' : 'Prototype')}</button>
              <button class="${btnClass({ compact: true })}" data-start-proto-custom="${esc(opt.domain)}" data-proto-budget="${esc(String(opt.min_budget_usd || 0))}" type="button">${esc(ru ? 'Бюджет…' : 'Budget…')}</button>
            </div>`
          : lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: String(opt.block_reason || (ru ? 'Недостаточно бюджета или пропускной способности лаборатории.' : 'Insufficient budget or lab bandwidth.')) })}
      </div>`).join('')}</div>`;
    const protoRows = invItems.slice(0, 8).map((pr) => `<tr><td class="${TW.bold}">${esc(pr.domain_label)}</td><td>${esc(pr.stage_label)}</td><td class="${TW.num}">${esc(pr.months_done)}/${esc(pr.months_total)} ${esc(ru ? 'мес.' : 'm')}</td><td class="${TW.num}">${Math.round(Number(pr.quality_score || 0))}</td><td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(pr.monthly_royalty as MoneyLike | null | undefined))}</td><td>${pr.can_commercialize ? `<button class="${btnClass({ card: true })}" data-comm-proto="${esc(pr.id)}" data-comm-mode="license" type="button">${esc(ru ? 'Лицензия' : 'License')}</button> <button class="${btnClass({ card: true })}" data-comm-proto="${esc(pr.id)}" data-comm-mode="product_launch" type="button">${esc(ru ? 'Запуск' : 'Launch')}</button>` : esc(formatMoney(pr.lifetime_revenue as MoneyLike | null | undefined))}</td></tr>`).join('');
    inventorHTML = card({
      id: 'inventor-lab-panel',
      title: `${icon('flask', TW.icoXs)} ${esc(ru ? 'Лаборатория изобретателя' : "Inventor's Lab")}`,
      badgeHtml: `<span class="${pillClass()}">${esc(loadWord)} ${Number(invMeta.active_bandwidth || 0)} · ${Number(invMeta.total_count || 0)}/${Number(invMeta.max_prototypes || 16)} · ${esc(formatMoney(invMeta.monthly_royalty as MoneyLike | null | undefined))}/${esc(ru ? 'мес.' : 'm')}</span>`,
      bodyHtml: `
      ${protoCards}
      ${protoRows ? dataTable({
        columns: [
          { label: ru ? 'Прототип' : 'Prototype' },
          { label: ru ? 'Этап' : 'Stage' },
          { label: ru ? 'Срок' : 'Term', num: true },
          { label: ru ? 'Качество' : 'Quality', num: true },
          { label: ru ? 'Роялти / мес.' : 'Royalty / mo', num: true },
          { label: ru ? 'Итог / Действие' : 'Action / Total' },
        ],
        rowsHtml: protoRows,
      }) : ''}`,
    });
  }
  const sp = views.sports_career as PanelViewData | null | undefined;
  const spMeta = ((sp && sp.meta) || {}) as PanelRecord;
  const spDiscs = ((sp && sp.items) || []) as PanelRecord[];
  let sportsHTML = '';
  if (sp && (spMeta.unlocked || spMeta.active || spMeta.retired || spMeta.board_games || spMeta.favorite_club)) {
    const bg = (spMeta.board_games || null) as PanelRecord | null;
    const fc = (spMeta.favorite_club || null) as PanelRecord | null;
    const medalsTotal = Number(spMeta.olympic_gold || 0) + Number(spMeta.olympic_silver || 0) + Number(spMeta.olympic_bronze || 0);
    sportsHTML = card({
      id: 'sports-career-panel',
      title: `${icon('trophy', TW.icoXs)} ${esc(ru ? 'Профессиональный спорт, Олимпиада, Го/Шахматы и клуб' : 'Pro Sports, Olympics, Go/Chess & Fandom')}`,
      actionsHtml: `
        <div class="${TW.actionRow}">
          <span class="${pillClass()}">${spMeta.active ? `#${Number(spMeta.division_rank || 65)} · ${Number(spMeta.wins || 0)}-${Number(spMeta.losses || 0)}` : spMeta.retired ? esc(spMeta.post_career_role_label || (ru ? 'В отставке' : 'Retired')) : esc(ru ? 'Любитель' : 'Amateur')}</span>
          <button id="btn-open-sports-modal" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Открыть спортивную карьеру' : 'Open Sports Career')}</button>
        </div>`,
      bodyHtml: spMeta.active || spMeta.retired || medalsTotal > 0 ? kpiStrip([
        kpi({ label: ru ? 'Лига / Пояс' : 'League / Belt', value: String(spMeta.pro_team_league_label || spMeta.belt_dan_label || spMeta.league_label || '—'), isText: true }),
        kpi({ label: ru ? 'Пик / Износ' : 'Peak / Wear', value: `${Math.round(Number(spMeta.athletic_peak_factor || 1) * 100)}% / ${Math.round(Number(spMeta.peak_wear || 0))}` }),
        kpi({ label: ru ? 'Медали / Пенсия' : 'Olympics / Pension', value: `${ru ? `${Number(spMeta.olympic_gold || 0)}З ${Number(spMeta.olympic_silver || 0)}С ${Number(spMeta.olympic_bronze || 0)}Б` : `${Number(spMeta.olympic_gold || 0)}G ${Number(spMeta.olympic_silver || 0)}S ${Number(spMeta.olympic_bronze || 0)}B`} · ${formatMoney(spMeta.olympic_pension_monthly as MoneyLike | null | undefined)}/${ru ? 'мес.' : 'm'}`, tone: 'pos', isText: true }),
        kpi({ label: ru ? 'Гонорары' : 'Career Purse', value: formatMoney(spMeta.lifetime_purse as MoneyLike | null | undefined), tone: 'pos' }),
      ]) : `<div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}">
        <span>${esc(ru ? 'Шахматы / Го' : 'Chess / Go')}: ${bg ? `${ru ? 'Эло' : 'Elo'} ${Number(bg.chess_elo || 0)} ${esc(bg.chess_title || '')} · ${ru ? 'Го' : 'Go'} ${esc(bg.go_rank || '—')}` : '—'}</span>
        <span>${esc(ru ? 'Любимый клуб' : 'Favorite Club')}: ${fc ? `${esc(humanizeEnum(fc.club_id || ''))} · ${Number(fc.matches_attended || 0)}` : '—'}</span>
      </div>`,
    });
  }
  const jsActive = Boolean(meta.job_search_active);
  const jsNotSeeking = Boolean(meta.not_seeking_job);
  const jsState = jsActive ? 'active' : (jsNotSeeking ? 'not_looking' : 'paused');
  const activeHustle = String(meta.side_hustle_id || '');
  const hustleLabels: Record<string, string> = {
    teen_part_time: ru ? 'Подработка для подростков' : 'Teen Part-Time Job',
    academic_tutoring: ru ? 'Репетиторство' : 'Academic Tutoring',
    freelance_consulting: ru ? 'Фриланс и консалтинг' : 'Freelance Consulting',
    gig_delivery: ru ? 'Курьерская доставка' : 'Gig Delivery',
    rideshare_driver: ru ? 'Водитель такси' : 'Rideshare Driver',
    digital_microshop: ru ? 'Интернет-магазин' : 'Digital Microshop',
    skilled_handyman: ru ? 'Мастер на час' : 'Skilled Handyman',
    indie_app_sideproject: ru ? 'Инди-приложение / пет-проект' : 'Indie App / Side Project',
    creator_channel: ru ? 'Медиа-канал' : 'Creator Channel',
    licensed_advisory: ru ? 'Лицензированная практика' : 'Licensed Advisory',
  };
  const availMap = buildAvailabilityMap();
  const canRetire = age >= 55 || Boolean(meta.can_early_fire);
  const jsSegHTML = segmentedControl([
    { key: 'active', label: ru ? 'Активен' : 'Active', attrs: !jsActive ? 'id="btn-toggle-job-search" data-next-active="1"' : '' },
    { key: 'paused', label: ru ? 'Пауза' : 'Paused', attrs: jsActive ? 'id="btn-toggle-job-search" data-next-active="0"' : '' },
    { key: 'not_looking', label: ru ? 'Не ищу' : 'Not Looking' },
  ], jsState, 'data-job-search-mode', { className: 'h-(--size-btn-h) py-0', ariaLabel: ru ? 'Статус поиска работы' : 'Job Search Mode' });
  const curFtePct = Number(ov.work_fte_pct || 100);
  const fteSegHTML = meta.employed ? segmentedControl([
    { key: '50', label: '50%' },
    { key: '60', label: '60%' },
    { key: '80', label: '80%' },
    { key: '100', label: '100%' },
  ], String(curFtePct), 'data-work-fte', { className: 'h-(--size-btn-h) py-0', ariaLabel: ru ? 'Занятость (FTE)' : 'Work Schedule (FTE)' }) : '';

  el.innerHTML = `
    ${conscriptionCard}
    ${kpiStrip([
      kpi({ label: ru ? 'Текущая роль' : 'Current Role', value: String(meta.career_name || (ru ? 'Нет' : 'None')), isText: true }),
      kpi({ label: ru ? 'Зарплата' : 'Salary', value: String(meta.salary_text || '—'), tone: 'pos' }),
      kpi({ label: ru ? 'Образование' : 'Education', value: `${Math.round(Number(meta.education || 0))}/100` }),
      kpi({ label: ru ? 'Кредитный рейтинг' : 'Credit Score', value: String(Math.round(Number(meta.credit_score || 0))), tone: TW.accent }),
    ], { cols: 4 })}
    ${age >= 16 ? card({
      title: esc(ru ? 'Управление карьерой и поиском работы' : 'Career & Job Search Controls'),
      badgeHtml: `<span class="${pillClass({ tone: jsActive ? 'pos' : '' })}">${jsActive ? esc(ru ? 'Поиск работы активен' : 'Job Search Active') : jsNotSeeking ? esc(ru ? 'Не ищу работу' : 'Not Looking') : esc(ru ? 'Поиск на паузе' : 'Paused')}</span>`,
      bodyHtml: `
      <div class="${TW.actionRow}">
        ${jsSegHTML}
        <button id="btn-job-search-prefs" class="${btnClass({ compact: true })}" type="button">${esc(ru ? 'Предпочтения…' : 'Search Prefs…')}</button>
        ${gatedActionButton({ cmd: 'run_campaign', label: ru ? 'Кампания поиска работы' : 'Run Job Hunt Campaign', availabilityMap: availMap, attrs: 'data-career-act="run_job_hunt"' })}
        ${meta.employed ? `
          ${gatedActionButton({ cmd: 'negotiate_cola_raise', label: ru ? 'Попросить повышение' : 'Negotiate Raise', availabilityMap: availMap, attrs: 'data-career-act="negotiate_cola_raise"' })}
          <button class="${btnClass()}" data-career-act="manage_union" data-union-member="${meta.in_union || meta.union_member ? '1' : '0'}" type="button">${esc(meta.in_union || meta.union_member ? (ru ? 'Выйти из профсоюза' : 'Leave Union') : (ru ? 'Вступить в профсоюз' : 'Join Union'))}</button>
          <button class="${btnClass({ variant: 'danger' })}" data-career-act="resign_job" type="button">${esc(ru ? 'Уволиться' : 'Resign')}</button>` : ''}
        ${age >= 18 ? `<button id="btn-file-disc-claim" class="${btnClass({ compact: true })}" type="button">${esc(ru ? 'Иск о дискриминации…' : 'Discrimination Claim…')}</button>` : ''}
        ${canRetire ? `<button class="${btnClass()}" data-career-act="retire" type="button">${esc(ru ? 'Выйти на пенсию' : 'Retire')}</button>` : ''}
      </div>
      ${meta.employed ? `<div class="${cx(TW.kvRow, TW.dividerTop)}" id="work-schedule-fte-row">
        <span class="${TW.smallNote}">${esc(ru ? 'График работы (FTE)' : 'Work Schedule (FTE)')}: <strong class="${TW.num}">${curFtePct}%</strong></span>
        ${fteSegHTML}
      </div>` : ''}
      <div class="${cx(TW.kvRow, TW.dividerTop)}">
        <span class="${TW.smallNote}">${esc(ru ? 'Подработка / фриланс' : 'Side Hustle')}: <strong>${esc(activeHustle ? (hustleLabels[activeHustle] || humanizeEnum(activeHustle)) : (ru ? 'Не активна' : 'None'))}</strong></span>
        <div class="${TW.actionRow}">
          <button id="btn-open-hustle-modal" class="${btnClass({ card: true })}" type="button">${esc(activeHustle ? (ru ? 'Изменить подработку' : 'Manage Hustle') : (ru ? 'Начать подработку' : 'Start Side Hustle'))}</button>
          ${activeHustle && age >= 18 ? `<button class="${btnClass({ variant: 'primary', card: true })}" id="btn-incorp-hustle" type="button">${esc(ru ? 'Оформить в бизнес' : 'Incorporate Hustle')}</button>
          <button class="${btnClass({ card: true })}" id="btn-incorp-hustle-gm" type="button">${esc(ru ? 'В бизнес (с ГМ)' : 'Incorporate w/ GM')}</button>` : ''}
        </div>
      </div>`,
    }) : emptyState({
      iconId: 'i-briefcase',
      title: ru ? 'Карьера и рынок труда' : 'Career & Labor Market',
      description: ru ? 'Официальное трудоустройство и карьера открываются в старшем подростковом возрасте. Пока сосредоточьтесь на учёбе и развитии талантов.' : 'Formal employment unlocks in late adolescence. Focus on schooling and developing innate talents first.',
      badgeHtml: `<span class="${pillClass()}">16+</span>`,
    })}
    ${age >= 14 ? card({
      bodyHtml: `
      <div class="${TW.sectionTitle}">${esc(ru ? 'Доступные вакансии и профессии' : 'Career Openings & Tracks')}</div>
      ${dataTable({
        columns: [
          { label: ru ? 'Профессия' : 'Role' },
          { label: ru ? 'Сектор' : 'Sector' },
          { label: ru ? 'Оценка дохода' : 'Est. Salary', num: true },
          { label: ru ? 'Действие' : 'Action' },
        ],
        rowsHtml: rows,
        emptyHtml: emptyState({
          iconId: 'i-briefcase',
          title: ru ? 'Вакансий пока нет' : 'No Open Listings Yet',
          description: jsActive
            ? (ru ? 'Поиск работы активен — свежие предложения появятся в начале следующего месяца.' : 'Job search is active — fresh openings refresh at the start of next month.')
            : (ru ? 'Включите активный поиск работы, чтобы рынок подобрал подходящие вакансии.' : 'Start an active job search to receive fresh local and sector openings.'),
          actionHtml: !jsActive && age >= 16 ? `<button class="${btnClass({ variant: 'primary' })}" id="btn-empty-start-search" type="button">${esc(ru ? 'Включить поиск работы' : 'Start Job Search')}</button>` : '',
        }),
      })}`,
    }) : ''}
    ${studioHTML}
    ${inventorHTML}
    ${sportsHTML}`;
  if (onApply) {
    el.querySelectorAll<HTMLElement>('[data-job-search-mode]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const mode = btn.dataset.jobSearchMode || 'paused';
        if (mode === 'active') void onApply('toggle_job_search', { active: true, not_seeking_job: false });
        else if (mode === 'not_looking') void onApply('toggle_job_search', { active: false, not_seeking_job: true });
        else void onApply('toggle_job_search', { active: false, not_seeking_job: false });
      });
    });
    const jsPrefsBtn = el.querySelector('#btn-job-search-prefs');
    if (jsPrefsBtn) {
      jsPrefsBtn.addEventListener('click', () => openJobSearchPrefsModal(ru, onApply));
    }
    el.querySelectorAll<HTMLElement>('[data-work-fte]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('set_work_schedule', { fte_pct: Number(btn.dataset.workFte || 100) });
    }));
    const discClaimBtn = el.querySelector('#btn-file-disc-claim');
    if (discClaimBtn) {
      discClaimBtn.addEventListener('click', () => openDiscriminationClaimModal(ru, onApply));
    }
    const emptySearchBtn = el.querySelector('#btn-empty-start-search');
    if (emptySearchBtn) {
      emptySearchBtn.addEventListener('click', () => void onApply('toggle_job_search', { active: true }));
    }
    const openHustleBtn = el.querySelector('#btn-open-hustle-modal');
    if (openHustleBtn) {
      openHustleBtn.addEventListener('click', () => openCareerToolsModal('hustle', { activeHustle, age, sideHustles: meta.side_hustles }, onApply));
    }
    const openCreatorBtn = el.querySelector('#btn-open-creator-modal');
    if (openCreatorBtn) {
      openCreatorBtn.addEventListener('click', () => openCareerToolsModal('creator', {
        channel: csMeta.channel,
        niches: csMeta.channel_niches || [],
        policies: csMeta.channel_policies || [],
      }, onApply));
    }
    const incChannelBtn = el.querySelector('#btn-incorp-channel');
    if (incChannelBtn) {
      incChannelBtn.addEventListener('click', () => openIncorporateChannelModal(ru, onApply));
    }
    const openSportsBtn = el.querySelector('#btn-open-sports-modal');
    if (openSportsBtn) {
      openSportsBtn.addEventListener('click', () => openCareerToolsModal('sports', { spMeta, spDiscs }, onApply));
    }
    const incBtn = el.querySelector('#btn-incorp-hustle');
    if (incBtn) {
      incBtn.addEventListener('click', () => void onApply('incorporate_side_hustle', { hire_manager: false }));
    }
    const incGmBtn = el.querySelector('#btn-incorp-hustle-gm');
    if (incGmBtn) {
      incGmBtn.addEventListener('click', () => void onApply('incorporate_side_hustle', { hire_manager: true }));
    }
    el.querySelectorAll<HTMLElement>('[data-apply-job]').forEach((btn) => btn.addEventListener('click', () => void onApply('apply_job', { career_def_id: btn.dataset.applyJob })));
    el.querySelectorAll<HTMLElement>('[data-career-act]').forEach((btn) => btn.addEventListener('click', async () => {
      const act = btn.dataset.careerAct || '';
      if (act === 'run_job_hunt') {
        void onApply('run_campaign', { kind: 'job_hunt' });
      } else if (act === 'manage_union') {
        const isMember = btn.dataset.unionMember === '1';
        void onApply('manage_union', { join: !isMember });
      } else if (act === 'resign_job') {
        const ok = await confirmDialog({
          title: ru ? 'Уволиться с текущей работы?' : 'Resign from Current Job?',
          message: ru ? 'Вы потеряете ежемесячную зарплату и рабочий стаж на текущей позиции.' : 'You will leave your current role and forfeit its monthly salary.',
          confirmLabel: ru ? 'Уволиться' : 'Resign',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) void onApply('resign_job', {});
      } else if (act === 'retire') {
        const ok = await confirmDialog({
          title: ru ? 'Выйти на пенсию?' : 'Retire from Workforce?',
          message: ru ? 'Вы завершите активную карьеру и перейдёте на пенсионное обеспечение.' : 'You will leave active employment and transition into retirement.',
          confirmLabel: ru ? 'Выйти на пенсию' : 'Retire',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) void onApply('retire', {});
      } else if (act) {
        void onApply(act, {});
      }
    }));
    el.querySelectorAll<HTMLElement>('[data-start-creative]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('start_creative_project', { medium: btn.dataset.startCreative, budget_usd: Number(btn.dataset.creativeBudget || 0) });
    }));
    el.querySelectorAll<HTMLElement>('[data-start-creative-custom]').forEach((btn) => btn.addEventListener('click', () => {
      openCareerBudgetModal('creative', btn.dataset.startCreativeCustom || '', Number(btn.dataset.creativeBudget || 10000), ru, onApply);
    }));
    el.querySelectorAll('[data-sell-catalog]').forEach((btn) => btn.addEventListener('click', async () => {
      const ok = await confirmDialog({
        title: ru ? 'Продать права на каталог?' : 'Sell Catalog Rights?',
        message: ru ? 'Вы получите единовременную выплату, но навсегда откажетесь от будущих авторских роялти.' : 'You will receive a lump sum buyout and permanently forfeit all future catalog royalties.',
        confirmLabel: ru ? 'Продать права' : 'Sell Catalog Rights',
        cancelLabel: ru ? 'Отмена' : 'Cancel',
        danger: true,
      });
      if (ok) void onApply('sell_catalog_rights', {});
    }));
    el.querySelectorAll('[data-sell-catalog-work]').forEach((btn) => btn.addEventListener('click', () => {
      openSellCatalogWorkModal(csCatalog.filter((w) => !w.rights_sold && w.id), ru, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-start-proto]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('start_prototype', { domain: btn.dataset.startProto, budget_usd: Number(btn.dataset.protoBudget || 0) });
    }));
    el.querySelectorAll<HTMLElement>('[data-start-proto-custom]').forEach((btn) => btn.addEventListener('click', () => {
      openCareerBudgetModal('prototype', btn.dataset.startProtoCustom || '', Number(btn.dataset.protoBudget || 50000), ru, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-comm-proto]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('commercialize_prototype', { prototype_id: btn.dataset.commProto, mode: btn.dataset.commMode || 'license' });
    }));
    el.querySelectorAll<HTMLElement>('[data-idol-audition]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('audition_idol', { agency_tier: btn.dataset.idolAudition || 'mid_tier' });
    }));
    el.querySelectorAll<HTMLElement>('[data-idol-act]').forEach((btn) => btn.addEventListener('click', () => {
      const mode = btn.dataset.idolAct || 'comeback_tour';
      if (mode === 'disband_transition' && openIdolPostTrackModal(ru, onApply)) return;
      void onApply('idol_lifecycle_action', { mode });
    }));
    el.querySelectorAll<HTMLElement>('[data-symphony-audition]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('audition_symphony', { instrument: btn.dataset.symphonyAudition || 'violin' });
    }));
    el.querySelectorAll<HTMLElement>('[data-symphony-pick]').forEach((btn) => btn.addEventListener('click', () => {
      openSymphonyAuditionModal(ru, onApply);
    }));
  }
}

export function renderLifeEducationSection({
  el,
  ru,
  ov,
  age,
  vis,
  data,
  items,
  views,
  onApply,
  extraHandlers,
}: LifeEducationSectionArgs): void {
  if (age < 5) {
    el.innerHTML = emptyState({
      iconId: 'i-graduation',
      title: ru ? 'Раннее детство' : 'Early Childhood',
      description: ru ? 'Школьное обучение начнётся с 5–6 лет. Сейчас ребёнок растёт и развивает базовые склонности.' : 'Formal schooling begins around age 5–6. Early childhood focuses on growth and foundational development.',
      badgeHtml: `<span class="${pillClass()}">6+</span>`,
    });
    return;
  }
  const schoolOptionButtonsHTML = (age >= 5 && age <= 18) ? `
    <div class="${cx(TW.actionRow, TW.dividerTop)}" id="school-options-bar">
      ${([
        ['apply_magnet', ru ? 'Спецшкола' : 'Apply Magnet School'],
        ['bridge_evening', ru ? 'Вечерний мост' : 'Bridge Evening'],
        ['homeschool', ru ? 'Домашнее обучение' : 'Homeschool'],
        ['futoko_recovery', ru ? 'Восстановление учёбы' : 'School Recovery'],
        ['club_tournament', ru ? 'Школьный турнир' : 'Club Tournament'],
      ] as const).map(([act, lbl]) => `<button class="${btnClass({ card: true })}" data-school-opt="${act}" type="button">${esc(lbl)}</button>`).join('')}
    </div>` : '';
  const bindSchoolOptions = (): void => {
    if (!onApply) return;
    el.querySelectorAll<HTMLElement>('[data-school-opt]').forEach((btn) => btn.addEventListener('click', () => {
      void onApply('set_school_option', { action: btn.dataset.schoolOpt });
    }));
  };
  const degrees = items.filter((i) => i.kind === 'degree');
  const eduMeta = (data.meta || {}) as PanelRecord;
  const eduBadges: string[] = [];
  if (eduMeta.secondary_track_label) eduBadges.push(`<span class="${pillClass()}">${esc(eduMeta.secondary_track_label)}</span>`);
  if (eduMeta.magnet_school_label) eduBadges.push(`<span class="${pillClass({ tone: 'accent' })}">${esc(eduMeta.magnet_school_label)}</span>`);
  if (Number(eduMeta.national_exam_score || 0) > 0) eduBadges.push(`<span class="${pillClass({ tone: 'pos' })}">${esc(eduMeta.national_exam_label || (ru ? 'Экзамен' : 'Exam'))}: ${Math.round(Number(eduMeta.national_exam_score || 0))}</span>`);
  if (eduMeta.semester_exchange_label) eduBadges.push(`<span class="${pillClass({ tone: 'accent' })}">${esc(eduMeta.semester_exchange_label)}</span>`);
  if (Number(eduMeta.h_index || 0) > 0) eduBadges.push(`<span class="${pillClass()}">h-index: ${Number(eduMeta.h_index)}</span>`);
  if (Number(eduMeta.military_service_months || 0) > 0) eduBadges.push(`<span class="${pillClass({ tone: eduMeta.military_pension_vested ? 'pos' : '' })}">${esc(ru ? 'Служба' : 'Military')}: ${esc(formatMonths(Number(eduMeta.military_service_months), state.lang))}${Number(eduMeta.military_officer_grade || 0) > 0 ? ` · ${ru ? 'Оф.-' : 'O-'}${Number(eduMeta.military_officer_grade)}` : ''}${eduMeta.military_pension_vested ? (ru ? ' · Воен. пенсия (20 л.)' : ' · 20y DB') : ''}</span>`);
  if (eduMeta.military_academy_label) eduBadges.push(`<span class="${pillClass({ tone: 'accent' })}">${esc(eduMeta.military_academy_label)}</span>`);
  if (ov.student_loan_plan || Number(ov.pslf_months || 0) > 0) {
    eduBadges.push(`<span class="${pillClass({ tone: 'accent' })}" data-v500-badge="student_loan_plan">${esc(ru ? 'Займ' : 'Loan Plan')}: ${esc(humanizeEnum(ov.student_loan_plan || 'standard'))} · PSLF ${Number(ov.pslf_months || 0)}/120</span>`);
  }
  const undergroundStudyHTML = ov.female_edu_banned && age >= 12 ? `
    <div class="${cx(TW.kvRow, TW.dividerTop)}" id="v500-underground-study-row">
      <span class="${TW.smallNote}">${esc(ru ? 'Подпольное / заочное обучение (сессий)' : 'Underground / Informal Study')}: <strong class="${TW.num}">${Number(ov.underground_study_count || 0)}</strong></span>
      <button id="btn-underground-study" class="${btnClass({ variant: 'primary', card: true })}" type="button">${esc(ru ? 'Заняться учёбой…' : 'Underground Study…')}</button>
    </div>` : '';

  // School-only view for ages 5-13 (PT-04: no adult university tuition copy, diplomas, or career wall!)
  if (age < 14) {
    el.innerHTML = card({
      id: 'education-overview-card',
      title: `${icon('graduation', TW.icoXs)} ${esc(ru ? 'Школьное обучение' : 'Primary & Secondary Schooling')}`,
      badgeHtml: `<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Школьник' : 'In School')}</span>`,
      bodyHtml: `
        ${eduBadges.length ? `<div class="${TW.chipRow}">${eduBadges.join('')}</div>` : ''}
        <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru
          ? 'Персонаж учится в школе. Выбор профильного класса, экзамены, университет и профессиональные лицензии откроются в подростковом возрасте (14–16+).'
          : 'Currently attending school. Secondary tracks, national exams, university enrollment, and licenses unlock in adolescence (14–16+).')}</div>
        ${undergroundStudyHTML}
        ${schoolOptionButtonsHTML}`,
    });
    bindSchoolOptions();
    const ugBtnMinor = el.querySelector('#btn-underground-study');
    if (ugBtnMinor && onApply) ugBtnMinor.addEventListener('click', () => openUndergroundStudyModal(ov, ru, onApply));
    return;
  }

  const enrolledDegs = (Array.isArray(eduMeta.enrolled_degrees) ? eduMeta.enrolled_degrees : []) as PanelRecord[];
  const earnedDegs = (Array.isArray(eduMeta.earned_degrees) ? eduMeta.earned_degrees : []) as PanelRecord[];
  const canUni = vis.show_university !== false && age >= 16;
  const isEnrolled = enrolledDegs.length > 0;
  const availMap = buildAvailabilityMap();

  // PT-28: Deduplicate credentials by def_id, auto-select Earned when Eligible is 0, hide empty tables!
  const credView = views.credentials as PanelViewData | null | undefined;
  const rawCreds = ((credView && credView.items) || []) as PanelRecord[];
  const seenCredIds = new Set<string>();
  const allCreds = rawCreds.filter((c) => {
    const id = String((c && c.def_id) || '');
    if (!id) return true;
    if (seenCredIds.has(id)) return false;
    seenCredIds.add(id);
    return true;
  });
  const ownedCreds = allCreds.filter((c) => Boolean(c.owned) || c.group === 'owned');
  const catalogCreds = allCreds.filter((c) => c.group !== 'owned');
  const eligibleCreds = catalogCreds.filter((c) => !c.owned && (Boolean(c.eligible_now) || !c.blocked));
  const showCredsCard = (age >= 16 || ownedCreds.length > 0) && (ownedCreds.length > 0 || catalogCreds.length > 0);
  const defaultCredTab = eligibleCreds.length > 0 ? 'eligible' : (ownedCreds.length > 0 ? 'earned' : 'all');
  const credTab = state.credTab || defaultCredTab;
  const shownCreds = credTab === 'earned' ? ownedCreds : credTab === 'eligible' ? eligibleCreds : catalogCreds;

  const credsCardHTML = showCredsCard ? card({
    id: 'credentials-3tab-card',
    title: `${icon('award', TW.icoXs)} ${esc(ru ? 'Профессиональные лицензии и сертификаты' : 'Professional Licenses & Certificates')}`,
    actionsHtml: segmentedControl([
      { key: 'earned', label: `${ru ? 'Получено' : 'Earned'} (${ownedCreds.length})` },
      { key: 'eligible', label: `${ru ? 'Доступно сейчас' : 'Eligible Now'} (${eligibleCreds.length})` },
      { key: 'all', label: `${ru ? 'Все' : 'Browse All'} (${catalogCreds.length})` },
    ], credTab, 'data-cred-tab'),
    bodyHtml: dataTable({
      columns: [
        { label: ru ? 'Лицензия' : 'Credential' },
        { label: ru ? 'Сбор' : 'Fee', num: true },
        { label: ru ? 'Шанс' : 'Odds', num: true },
        { label: ru ? 'Статус / Действие' : 'Status / Action' },
      ],
      rowsHtml: shownCreds.map((l) => `
            <tr>
              <td class="${TW.bold}">${esc(l.name)}</td>
              <td class="${TW.num}">${esc(formatMoney(l.price as MoneyLike | null | undefined))}</td>
              <td class="${cx(TW.num, TW.muted)}">${l.exam_odds ? `${Math.round(Number(l.exam_odds) * 100)}%` : '—'}</td>
              <td>${l.owned
                ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Есть' : 'Held')}</span>`
                : l.blocked
                  ? lockedAction({ shortReason: ru ? 'Недоступно' : 'Locked', reason: String(l.reason || (ru ? 'Не выполнены требования' : 'Requirements not met')) })
                  : `<button class="${btnClass({ variant: 'primary', card: true })}" data-buy-cred="${esc(l.def_id)}" type="button">${esc(ru ? 'Сдать экзамен' : 'Take Exam')}</button>`}</td>
            </tr>`).join(''),
      emptyHtml: emptyState({
        iconId: 'i-award',
        title: credTab === 'earned' ? (ru ? 'Полученных лицензий пока нет' : 'No Licenses Earned Yet') : (ru ? 'Нет доступных лицензий' : 'No Eligible Licenses Right Now'),
        description: credTab === 'eligible' && ownedCreds.length > 0
          ? (ru ? 'Все доступные сейчас лицензии уже получены — переключитесь на вкладку «Получено» или «Все».' : 'Switch to Earned or Browse All to inspect requirements for higher credentials.')
          : (ru ? 'Повышайте образование и навыки, чтобы открыть профессиональные экзамены.' : 'Advance your education and skills to unlock professional board exams.'),
      }),
    }),
  }) : '';

  const inSecondarySchool = age >= 14 && age <= 18 && !isEnrolled && !earnedDegs.length;
  const extraEduActions = [
    ...(inSecondarySchool ? [`<button class="${btnClass()}" data-edu-act="secondary_track" type="button">${esc(ru ? 'Выбрать профиль школы' : 'Choose School Track')}</button>`] : []),
    ...(age >= 16 ? [
      gatedActionButton({ cmd: 'enroll_education', label: ru ? 'Вечерняя школа' : 'Enroll Night School', availabilityMap: availMap, attrs: 'data-edu-act="night_school"' }),
      gatedActionButton({ cmd: 'enroll_apprenticeship', label: ru ? 'Стажировка (ЧПУ / IT)' : 'Trade Apprenticeship', availabilityMap: availMap, attrs: 'data-edu-act="apprenticeship"' }),
      `<button class="${btnClass({ compact: true })}" data-edu-pick="apprenticeship" type="button">${esc(ru ? 'Специальность…' : 'Trade…')}</button>`,
      gatedActionButton({ cmd: 'publish_paper', label: ru ? 'Опубликовать статью' : 'Publish Paper', availabilityMap: availMap, attrs: 'data-edu-act="publish_paper"' }),
      `<button class="${btnClass({ compact: true })}" data-edu-pick="publish_paper" type="button">${esc(ru ? 'Тема статьи…' : 'Topic…')}</button>`,
      gatedActionButton({ cmd: 'file_patent', label: ru ? 'Подать патент' : 'File Patent', availabilityMap: availMap, attrs: 'data-edu-act="file_patent"' }),
      `<button class="${btnClass({ compact: true })}" data-edu-pick="file_patent" type="button">${esc(ru ? 'Сектор патента…' : 'Sector…')}</button>`,
      gatedActionButton({ cmd: 'enter_exam_retake_year', label: ru ? 'Год пересдачи' : 'Exam Retake Year', availabilityMap: availMap, attrs: 'data-v217-cmd="enter_exam_retake_year"' }),
      gatedActionButton({ cmd: 'apply_semester_exchange', label: ru ? 'Семестр по обмену' : 'Semester Exchange', availabilityMap: availMap, attrs: 'data-v217-cmd="apply_semester_exchange"' }),
      gatedActionButton({ cmd: 'start_gap_year', label: ru ? 'Академ. год' : 'Gap Year', availabilityMap: availMap, attrs: 'data-v217-cmd="start_gap_year"' }),
      gatedActionButton({ cmd: 'take_civil_service_exam', label: ru ? 'Экзамен госслужбы' : 'Civil-Service Exam', availabilityMap: availMap, attrs: 'data-v217-cmd="take_civil_service_exam"' }),
      gatedActionButton({ cmd: 'apply_military_academy', label: ru ? 'Военная академия' : 'Military Academy', availabilityMap: availMap, attrs: 'data-v217-cmd="apply_military_academy"' }),
      `<button class="${btnClass({ compact: true })}" data-edu-pick="apply_military_academy" type="button">${esc(ru ? 'Род войск…' : 'Branch…')}</button>`,
      ...(age >= 18 ? [`<button id="btn-student-loan-plan" class="${btnClass({ compact: true })}" type="button">${esc(ru ? 'План студ. займа…' : 'Student Loan Plan…')}</button>`] : []),
    ] : []),
  ].filter(Boolean).join('');

  el.innerHTML = `
    ${card({
      id: 'education-overview-card',
      title: `${icon('graduation', TW.icoXs)} ${esc(ru ? 'Образование, дипломы и поступление' : 'Education Overview & Academic Status')}`,
      actionsHtml: `
        <div class="${TW.footerBtnGroup}">
          <span class="${pillClass({ tone: isEnrolled ? 'accent' : '' })}">${esc(isEnrolled ? (ru ? `Обучается (${enrolledDegs.length})` : `Enrolled (${enrolledDegs.length})`) : (ru ? 'Сейчас не учится' : 'Not Enrolled'))}</span>
          ${canUni && degrees.length && !isEnrolled ? `<button id="btn-open-edu-enroll" class="${btnClass({ variant: 'primary', card: true })}" type="button">${icon('graduation', TW.icoXs)} ${esc(ru ? 'Поступить в университет' : 'Enroll / Apply to University')}</button>` : ''}
          ${canUni && degrees.length && isEnrolled ? `<button id="btn-open-edu-enroll" class="${btnClass({ card: true })}" type="button">${esc(ru ? 'Программы обучения' : 'Degree Programs')}</button>` : ''}
        </div>`,
      bodyHtml: `
      ${eduBadges.length ? `<div class="${TW.chipRow}">${eduBadges.join('')}</div>` : ''}
      ${isEnrolled ? `<div class="form-stack">${enrolledDegs.map((d) => `
        <div class="${TW.kvRow}">
          <span><strong>${esc(d.tier_label || humanizeEnum(d.tier))}</strong>${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` <span class="${TW.metaInline}">${esc(d.country_name || resolveCountryName(d.country_iso3))}</span>` : ''}</span>
          <span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Осталось' : 'Remaining')}: ${esc(formatMonths(Number(d.months_left || 0), state.lang))}</span>
        </div>`).join('')}</div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(eduMeta.country_note || (ru ? 'В данный момент персонаж не обучается в вузе.' : 'Not currently enrolled in a university program.'))}</div>`}
      <div class="${TW.dividerTop}">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Полученные дипломы' : 'Earned Degrees')}</div>
        ${earnedDegs.length ? `<div class="${TW.chipRow}">${earnedDegs.map((d) => `<span class="${pillClass({ tone: 'pos' })}">${esc(d.tier_label || humanizeEnum(d.tier))}${d.major_label ? ` · ${esc(d.major_label)}` : ''}${d.country_iso3 ? ` (${esc(d.country_name || resolveCountryName(d.country_iso3))})` : ''}</span>`).join('')}</div>` : emptyState({
          iconId: 'i-graduation',
          title: ru ? 'Полученных дипломов пока нет' : 'No Degrees Earned Yet',
          description: ru ? 'Завершённые программы высшего и профессионального образования появятся здесь.' : 'Completed higher and professional education programs will appear here.',
        })}
      </div>
      ${undergroundStudyHTML}
      ${schoolOptionButtonsHTML}
      ${extraEduActions ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">${extraEduActions}</div>` : ''}`,
    })}
    ${buildCareerRoadmapTriggerHTML(ru)}
    ${credsCardHTML}`;

  const openEnrollBtn = el.querySelector('#btn-open-edu-enroll');
  if (openEnrollBtn) {
    openEnrollBtn.addEventListener('click', () => openEducationEnrollModal(data, onApply, extraHandlers.onRefreshEducation));
  }
  const openGuideBtn = el.querySelector('#btn-open-career-guide');
  if (openGuideBtn) {
    openGuideBtn.addEventListener('click', () => openCareerGuideModal(data, onApply, extraHandlers.onRefreshEducation));
  }
  el.querySelectorAll<HTMLElement>('[data-cred-tab]').forEach((btn) => btn.addEventListener('click', () => {
    state.credTab = btn.dataset.credTab || 'all';
    renderLifeEducationSection({ el, ru, ov, age, vis, data, items, views, onApply, extraHandlers });
  }));
  bindSchoolOptions();
  if (onApply) {
    const ugBtn = el.querySelector('#btn-underground-study');
    if (ugBtn) ugBtn.addEventListener('click', () => openUndergroundStudyModal(ov, ru, onApply));
    const loanPlanBtn = el.querySelector('#btn-student-loan-plan');
    if (loanPlanBtn) loanPlanBtn.addEventListener('click', () => openStudentLoanPlanModal(ov, ru, onApply));
    el.querySelectorAll<HTMLElement>('[data-buy-cred]').forEach((btn) => btn.addEventListener('click', () => void onApply('buy_item', { item_def_id: btn.dataset.buyCred })));
    el.querySelectorAll<HTMLElement>('[data-edu-pick]').forEach((btn) => btn.addEventListener('click', () => {
      openEducationOptionPickerModal(btn.dataset.eduPick || '', ru, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-edu-act]').forEach((btn) => btn.addEventListener('click', () => {
      const act = btn.dataset.eduAct;
      if (act === 'publish_paper') void onApply('publish_paper', { topic: 'applied_research' });
      else if (act === 'file_patent') void onApply('file_patent', { sector_id: 'tech' });
      else if (act === 'apprenticeship') void onApply('enroll_apprenticeship', { trade_spec: 'elec_hvac' });
      else if (act === 'night_school') void onApply('enroll_education', { kind: 'night_school' });
      else if (act === 'secondary_track') openCareerToolsModal('school_track', { currentTrack: eduMeta.secondary_track || '' }, onApply);
    }));
    el.querySelectorAll<HTMLElement>('[data-v217-cmd]').forEach((btn) => btn.addEventListener('click', () => {
      const cmd = btn.dataset.v217Cmd || '';
      if (cmd === 'apply_semester_exchange' || cmd === 'start_gap_year') {
        openEduDestinationPickerModal(cmd, eduMeta, ov, ru, onApply);
      } else if (cmd === 'apply_military_academy') {
        void onApply(cmd, { branch: 'officer' });
      } else if (cmd) {
        void onApply(cmd, {});
      }
    }));
  }
}
