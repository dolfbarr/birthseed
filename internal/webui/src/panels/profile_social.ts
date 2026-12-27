/* Relationships, Compatibility, Spotlight & Social Circle Priority View */

import { state } from '../state.js';
import { esc, formatAge, renderSkeleton } from '../format.js';
import { icon, humanizeEnum } from '../i18n_ui.js';
import { emptyState, lockedAction, resolveText } from '../ui_kit.js';
import { TW, cx, btnClass, pillClass, barFillClass, type PillTone } from '../tw_classes.js';
import { openSocialActionModal } from './profile_social_modals.js';
import { openFamilyPlanningModal } from './profile_kinship.js';
import type { PanelApplyFn, PanelRecord, PanelViewData, ProfileExtraOptions, SocialContactDTO } from '../types/panels.js';

// F. Structured Relationships, Compatibility, Spotlight & Social Circle Priority (PT-30 / PT-31 / PT-43 / SYS-02)
export function renderRelationshipsDatingView(
  wrap: HTMLElement | null,
  socialData: PanelViewData | null | undefined,
  contacts: readonly SocialContactDTO[] | null | undefined,
  onApply: PanelApplyFn,
  extra: ProfileExtraOptions = {},
): void {
  if (!wrap) return;
  const langStr = String(extra.lang || state.lang || 'en');
  const ru = langStr === 'ru';
  if (!socialData && (!Array.isArray(contacts) || contacts.length === 0)) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m = ((socialData && socialData.meta) || {}) as PanelRecord;
  const dp = (m.dating_profile || {}) as PanelRecord;
  const age = Number(extra.ageYears || 0);
  const isAdult = age >= 18;
  const vis = ((state.bundle && state.bundle.ui_visibility) || {}) as PanelRecord;
  const showDating = vis.show_dating !== undefined ? Boolean(vis.show_dating) : isAdult;
  const hasPartner = Number(m.committed_partner_count || 0) > 0;
  const showJointBudget = vis.show_joint_budget !== undefined ? Boolean(vis.show_joint_budget) : (isAdult && hasPartner);

  const rawItems: PanelRecord[] = (socialData && Array.isArray(socialData.items) && socialData.items.length)
    ? (socialData.items as PanelRecord[])
    : (Array.isArray(contacts) ? contacts.map((c) => ({
        group: c.alive === false ? 'memorial' : 'contact',
        person_id: Number(c.entity_id || 0),
        name: c.full_name || '—',
        relation: c.relation || '',
        relation_text: c.relation_label || humanizeEnum(c.relation),
        age_years: c.age_years || 0,
        city: c.city_name || '',
        strength: Math.round(Number(c.trust ?? c.affinity ?? 0)),
        compatibility: Math.round(Number(c.compatibility ?? 0)),
        alive: c.alive !== false,
        typology_badge: c.typology_badge || '',
        typology_archetype_name: c.typology_archetype_name || '',
        available_actions: [],
      })) : []);

  const romanceRels = new Set(['spouse', 'civil_partner', 'partner', 'dating', 'fling', 'app_match', 'ex_spouse', 'ex_partner']);
  const committedRels = new Set(['spouse', 'civil_partner', 'partner']);
  const familyRels = new Set(['parent', 'mother', 'father', 'sibling', 'child', 'grandparent', 'grandchild', 'aunt_uncle', 'cousin']);
  const workRels = new Set(['mentor', 'boss', 'coworker', 'colleague', 'business_partner', 'client', 'investor']);
  const relOf = (r: PanelRecord): string => String(r.relation || '');
  const living = rawItems.filter((r) => r.group !== 'memorial' && r.alive !== false);
  const romanceList = living.filter((r) => romanceRels.has(relOf(r)) || Boolean(r.is_secret_affair));
  const familyList = living.filter((r) => familyRels.has(relOf(r)));
  const workList = living.filter((r) => workRels.has(relOf(r)) || r.circle === 'work' || r.circle === 'useful');
  const rivalList = living.filter((r) => r.relation === 'rival' || Number(r.rivalry_score || 0) >= 40);
  const friendsList = living.filter((r) => !romanceRels.has(relOf(r)) && !familyRels.has(relOf(r)) && !workList.includes(r) && !rivalList.includes(r));
  const memorialList = rawItems.filter((r) => r.group === 'memorial' || r.alive === false);

  const curFilter = (typeof extra.filter === 'string' ? extra.filter : state.socialFilter) || 'all';
  const curSort = state.socialSort || 'closeness';
  const curSearch = String(state.socialSearch || '').trim().toLowerCase();

  let filtered = curFilter === 'romance'
    ? romanceList
    : curFilter === 'family'
      ? familyList
      : curFilter === 'friends'
        ? friendsList
        : curFilter === 'work'
          ? workList
          : curFilter === 'rivals'
            ? rivalList
            : curFilter === 'memorial'
              ? memorialList
              : living;

  if (curSearch) {
    filtered = filtered.filter((c) => String(c.name || '').toLowerCase().includes(curSearch) || String(c.relation_text || '').toLowerCase().includes(curSearch) || String(c.occupation || '').toLowerCase().includes(curSearch));
  }
  filtered = filtered.slice().sort((a, b) => {
    if (curSort === 'compatibility') return Number(b.compatibility || 0) - Number(a.compatibility || 0);
    if (curSort === 'age') return Number(b.age_years || 0) - Number(a.age_years || 0);
    return Number(b.strength || 0) - Number(a.strength || 0);
  });

  const primaryPartner = romanceList.find((r) => ['spouse', 'civil_partner', 'partner', 'dating'].includes(relOf(r))) || romanceList[0] || null;
  const isCommittedSpotlight = Boolean(primaryPartner && committedRels.has(relOf(primaryPartner)));
  const disputePartner = living.find((r) => Boolean(r.has_active_dispute)) || null;
  const circlePriorities = (m.circle_priorities || {}) as Record<string, string>;

  const spotlightTag = primaryPartner
    ? (isCommittedSpotlight ? (ru ? 'Партнёр и семья' : 'Household Spotlight') : (ru ? 'Симпатия и знакомства' : 'Dating & Match'))
    : (ru ? 'Личная жизнь' : 'Social & Dating');

  const datingModalBtnCls = btnClass({ variant: primaryPartner ? 'secondary' : 'primary', card: true });
  const spotlightHTML = (primaryPartner || showDating || showJointBudget) ? `
    <div class="${cx('card', TW.spotlightCard)}" id="social-spotlight-card">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <div class="${TW.footerBtnGroup}">
            <span class="${pillClass({ tone: 'subtle' })}">${esc(spotlightTag)}</span>
            ${primaryPartner && Number(primaryPartner.compatibility || 0) > 0 ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Совместимость' : 'Compatibility')} ${Math.round(Number(primaryPartner.compatibility || 0))}%</span>` : ''}
            ${showDating ? `<span class="${pillClass({ tone: dp.active ? 'pos' : '' })}">${esc(dp.active ? (ru ? 'Анкета: Активна' : 'Dating: Active') : (ru ? 'Анкета: На паузе' : 'Dating: Paused'))}</span>` : ''}
          </div>
          <strong class="${cx(TW.cardTitle, TW.uPointer)}" ${primaryPartner ? `data-open-dossier="${esc(String(primaryPartner.person_id || 0))}"` : ''}>
            ${primaryPartner
              ? `${esc(resolveText(primaryPartner.name, ''))} · ${esc(resolveText(primaryPartner.relation_text || humanizeEnum(primaryPartner.relation), ''))} · ${esc(formatAge((primaryPartner.age_years as number | string | null | undefined) || 0, langStr))}`
              : (() => {
                if (!ru) return esc('Single · Open to Connections');
                const idView = state.domainViews && state.domainViews.identity as PanelRecord | undefined;
                const idv = ((idView && idView.meta) || {}) as PanelRecord;
                const ov = ((state.bundle && state.bundle.overview) || {}) as unknown as PanelRecord;
                const g = String(idv.gender_id || ov.gender_id || idv.bio_sex_id || ov.bio_sex_id || '').toLowerCase();
                if (g === 'woman' || g === 'female' || g === 'girl') return esc('Свободна');
                return esc('Свободен');
              })()}
          </strong>
          <div class="${cx(TW.muted, TW.smallNote)}">
            ${primaryPartner
              ? `${esc(primaryPartner.city || m.city_hub_text || '')}${primaryPartner.occupation ? ` · ${esc(primaryPartner.occupation)}` : ''}${isCommittedSpotlight && m.household_finance_mode_text ? ` · ${esc(resolveText(m.household_finance_mode_text, ''))}` : ''}`
              : esc(dp.active ? `${resolveText(dp.platform_text || humanizeEnum(dp.platform), '')} · ${Number(dp.active_matches || 0)}/${Number(dp.match_cap || 16)}` : (ru ? 'Управляйте знакомствами и кругом общения через компактные диалоги.' : 'Manage dating preferences and household finances on demand.'))}
          </div>
        </div>
        <div class="${TW.actionRow}">
          ${isCommittedSpotlight && isAdult ? `<button class="${btnClass({ card: true })}" id="btn-spotlight-family-plan" type="button">${esc(ru ? 'Обсудить семью и детей' : 'Family Planning')}</button>` : ''}
          ${showJointBudget ? `<button class="${btnClass({ card: true })}" data-open-soc-modal="budget" type="button">${esc(ru ? 'Совместный бюджет' : 'Joint Household Budget')}</button>` : ''}
          ${primaryPartner && primaryPartner.can_marry_direct ? `<button class="${btnClass({ variant: 'primary', card: true })}" data-open-soc-modal="wedding" type="button">${esc(ru ? 'Планировщик свадьбы' : 'Wedding Planner')}</button>` : ''}
          ${disputePartner ? `<button class="${btnClass({ variant: 'danger', card: true })}" data-open-soc-modal="dispute" type="button">${esc(ru ? 'Разрешить конфликт' : 'Resolve Dispute')}</button>` : ''}
          ${showDating ? `<button class="${btnClass({ card: true })}" data-dating-quick-toggle="1" type="button">${esc(dp.active ? (ru ? 'Пауза анкеты' : 'Pause Dating') : (ru ? 'Включить анкету' : 'Enable Dating'))}</button>` : ''}
          ${showDating ? `<button class="${datingModalBtnCls}" data-open-soc-modal="dating" type="button">${esc(ru ? 'Знакомства и свахи' : 'Dating & Matchmaking')}</button>` : ''}
        </div>
      </div>
    </div>` : '';

  const renderContactCard = (c: PanelRecord): string => {
    const acts = (Array.isArray(c.available_actions) ? c.available_actions : []) as PanelRecord[];
    const btnHTML: string[] = [];
    const personId = Number(c.person_id || 0);
    if (c.alive !== false && personId > 0) {
      // V32-UI-25: Cap inline contact card actions to 2 crisp buttons (+ Dossier click for full actions)
      btnHTML.push(`<button class="${btnClass({ card: true })}" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: personId, kind: 'deepen_bond' }))}" type="button">${esc(ru ? 'Провести время' : 'Spend Time')}</button>`);
      const topCtxAct = acts.find((a) => a && a.kind !== 'deepen_bond' && a.enabled !== false)
        || acts.find((a) => a && a.kind !== 'deepen_bond');
      if (topCtxAct) {
        const lbl = resolveText(topCtxAct.title || humanizeEnum(topCtxAct.kind), '');
        if (topCtxAct.enabled === false) {
          btnHTML.push(lockedAction({
            label: lbl,
            shortReason: ru ? 'Недоступно' : 'Locked',
            reason: resolveText(topCtxAct.reason || topCtxAct.lock_reason || topCtxAct.blocked_reason, ru ? 'Действие пока недоступно' : 'Action currently unavailable'),
          }));
        } else {
          const isKeyRomantic = topCtxAct.kind === 'marry' || topCtxAct.kind === 'propose' || topCtxAct.kind === 'ask_out' || topCtxAct.kind === 'date_night';
          const ctxActBtnCls = btnClass({ variant: isKeyRomantic ? 'primary' : 'secondary', card: true });
          btnHTML.push(`<button class="${ctxActBtnCls}" data-soc-cmd="${esc(topCtxAct.command_type)}" data-soc-payload="${esc(JSON.stringify(topCtxAct.payload || {}))}" type="button">${esc(lbl)}</button>`);
        }
      } else if (isAdult) {
        btnHTML.push(`<button class="${btnClass({ card: true })}" data-soc-cmd="social_action" data-soc-payload="${esc(JSON.stringify({ target_id: personId, kind: 'gift_support' }))}" type="button">${esc(ru ? 'Подарок' : 'Gift')}</button>`);
      }
    }
    const trustPct = Math.max(0, Math.min(100, Math.round(Number(c.strength || 0))));
    const compat = Math.round(Number(c.compatibility || 0));
    const compatTone: PillTone = compat >= 75 ? 'pos' : compat >= 50 ? 'subtle' : 'warn';
    const isBloodRel = familyRels.has(relOf(c));
    const hasExplicitEmptyCompat = c.compatibility_label !== undefined && String(c.compatibility_label || '').trim() === '';
    const showCardCompat = c.alive !== false && !isBloodRel && compat > 0 && !hasExplicitEmptyCompat;
    const compatBadgeTitle = resolveText(c.compatibility_label || c.compat_tier_text, '');
    const curPin = String(c.pin_level || c.contact_pin || 'pin_normal');
    const nextPin = curPin === 'pin_high' ? 'pin_low' : curPin === 'pin_low' ? 'pin_normal' : 'pin_high';
    const pinLabel = curPin === 'pin_high' ? (ru ? 'Приоритет: Выс.' : 'Pinned High') : curPin === 'pin_low' ? (ru ? 'Приоритет: Низ.' : 'Pinned Low') : (ru ? 'Закрепить' : 'Pin');
    return `
      <div class="${cx(TW.subCard, TW.contactCard)}" data-contact-id="${esc(String(personId))}">
        <div class="${TW.kvRow}">
          <span class="${TW.uPointer}" data-open-dossier="${esc(String(personId))}">
            <strong class="${TW.bold}">${esc(resolveText(c.name, ''))}</strong>
            <span class="${TW.metaInline}">${esc(formatAge((c.age_years as number | string | null | undefined) || 0, langStr))}${c.city ? ` · ${esc(c.city)}` : ''}</span>
          </span>
          <span class="${TW.footerBtnGroup}">
            ${c.alive !== false && personId > 0 ? `<button class="${btnClass({ compact: true, activeToggle: curPin === 'pin_high' })}" data-contact-pin-id="${esc(String(personId))}" data-contact-pin-next="${nextPin}" type="button" title="${esc(pinLabel)}">${icon('pin', TW.icoXs)}</button>` : ''}
            ${showCardCompat ? `<span class="${pillClass({ tone: compatTone })}" title="${esc(compatBadgeTitle)}">${esc(ru ? 'Совместимость' : 'Compatibility')} ${compat}%</span>` : ''}
            <span class="${pillClass({ tone: romanceRels.has(relOf(c)) ? 'accent' : '' })}">${esc(resolveText(c.relation_text || humanizeEnum(c.relation), ''))}</span>
          </span>
        </div>
        ${c.alive !== false ? `
          <div class="${cx(TW.kvRow, TW.smallNote, TW.muted)}">
            <span>${esc(ru ? 'Доверие' : 'Closeness')} ${trustPct}%${c.romance ? ` · ${esc(ru ? 'Романтика' : 'Romance')} ${Math.round(Number(c.romance))}%` : ''}${c.occupation ? ` · ${esc(c.occupation)}` : ''}</span>
            <button class="${TW.linkBtn}" data-open-dossier="${esc(String(personId))}" type="button">${esc(ru ? 'Досье' : 'Dossier')}</button>
          </div>
          <div class="${TW.barTrack}"><div class="${barFillClass('accent')}" style="width:${trustPct}%"></div></div>
          ${btnHTML.length ? `<div class="${TW.actionRow}">${btnHTML.join('')}</div>` : ''}
        ` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(resolveText(c.death_cause, ru ? 'Ушёл из жизни' : 'Deceased'))}${c.death_year ? ` · ${esc(c.death_year)}` : ''}</div>`}
      </div>`;
  };

  // 5-Circle Social Priority Selector with full 4-level controls (off / low / norm / high)
  const circleCards = [
    { key: 'partner', name: ru ? 'Партнёр' : 'Partner', bw: ru ? '+8% Нагрузка' : '+8% Load', decay: ru ? '-45% угасание романтики' : '-45% Romance decay', net: ru ? 'Глубина отношений' : 'Household harmony' },
    { key: 'family', name: ru ? 'Семья' : 'Family', bw: ru ? '+6% Нагрузка' : '+6% Load', decay: ru ? '-35% угасание семьи' : '-35% Family decay', net: ru ? 'Базовый шанс связей' : 'Base network odds' },
    { key: 'friends', name: ru ? 'Друзья' : 'Friends', bw: ru ? '+8% Нагрузка' : '+8% Load', decay: ru ? '-40% угасание друзей' : '-40% Friends decay', net: ru ? '+12% к шансам' : '+12% Network odds' },
    { key: 'work', name: ru ? 'Карьерная сеть' : 'Career Network', bw: ru ? '+14% Нагрузка' : '+14% Load', decay: ru ? '-30% угасание коллег' : '-30% Work decay', net: ru ? '+35% карьерных связей' : '+35% Career odds' },
    { key: 'useful', name: ru ? 'Сообщество' : 'Community', bw: ru ? '+10% Нагрузка' : '+10% Load', decay: ru ? '-15% общее угасание' : '-15% All decay', net: ru ? '+20% обществ. связей' : '+20% Civic odds' },
  ];
  const prioLevels: readonly [string, string][] = [
    ['off', ru ? 'Выкл.' : 'Off'],
    ['low', ru ? 'Низ.' : 'Low'],
    ['norm', ru ? 'Обыч.' : 'Norm'],
    ['high', ru ? 'Выс.' : 'High'],
  ];
  const prioRu: Record<string, string> = { off: 'Выкл.', low: 'Низкий', norm: 'Обычный', normal: 'Обычный', high: 'Высокий' };
  const locPrio = (p: string): string => (ru ? (prioRu[String(p || 'norm').toLowerCase()] || humanizeEnum(p)) : humanizeEnum(p));

  wrap.innerHTML = `
    ${spotlightHTML}
    <div class="card" id="social-hub-panel">
      <div class="${TW.sectionHeaderRow}">
        <div class="${TW.subNavInline}">
          <button class="${cx(TW.filterPill, curFilter === 'all' && 'active')}" data-soc-filter="all" type="button">${esc(ru ? 'Все' : 'All')} (${living.length})</button>
          <button class="${cx(TW.filterPill, curFilter === 'family' && 'active')}" data-soc-filter="family" type="button">${esc(ru ? 'Семья' : 'Family')} (${familyList.length})</button>
          <button class="${cx(TW.filterPill, curFilter === 'romance' && 'active')}" data-soc-filter="romance" type="button">${esc(ru ? 'Романтика' : 'Romantic')} (${romanceList.length})</button>
          <button class="${cx(TW.filterPill, curFilter === 'friends' && 'active')}" data-soc-filter="friends" type="button">${esc(ru ? 'Друзья' : 'Friends')} (${friendsList.length})</button>
          <button class="${cx(TW.filterPill, curFilter === 'work' && 'active')}" data-soc-filter="work" type="button">${esc(ru ? 'Работа / Наставники' : 'Work / Mentors')} (${workList.length})</button>
          ${rivalList.length ? `<button class="${cx(TW.filterPill, curFilter === 'rivals' && 'active')}" data-soc-filter="rivals" type="button">${esc(ru ? 'Соперники' : 'Rivals')} (${rivalList.length})</button>` : ''}
          ${memorialList.length ? `<button class="${cx(TW.filterPill, curFilter === 'memorial' && 'active')}" data-soc-filter="memorial" type="button">${esc(ru ? 'Память' : 'Memorial')} (${memorialList.length})</button>` : ''}
        </div>
        <div class="${TW.footerBtnGroup}">
          <input id="social-contact-search" class="${cx(TW.textInput, TW.uMw180)}" data-filter-control="true" type="search" value="${esc(state.socialSearch || '')}" placeholder="${esc(ru ? 'Поиск контакта…' : 'Search contact…')}">
          <select id="social-sort-sel" class="${TW.compactSelect}" data-filter-control="true" aria-label="${esc(ru ? 'Сортировка' : 'Sort contacts')}">
            <option value="closeness" ${curSort === 'closeness' ? 'selected' : ''}>${esc(ru ? 'По близости' : 'Sort: Closeness')}</option>
            <option value="compatibility" ${curSort === 'compatibility' ? 'selected' : ''}>${esc(ru ? 'По совместимости' : 'Sort: Compatibility')}</option>
            <option value="age" ${curSort === 'age' ? 'selected' : ''}>${esc(ru ? 'По возрасту' : 'Sort: Age')}</option>
          </select>
        </div>
      </div>
      <div class="${TW.cardGrid2}">
        ${filtered.map(renderContactCard).join('') || emptyState({ iconId: 'i-users', title: ru ? 'Контактов не найдено' : 'No contacts in this category yet' })}
      </div>
    </div>

    ${isAdult ? `
    <div class="card" id="social-circles-priority-panel">
      <div class="${TW.sectionHeaderRow}">
        <div>
          <strong class="${TW.cardTitle}">${esc(ru ? 'Приоритет социальных кругов' : 'Social Circle Priority')}</strong>
          <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Определяет, на какой круг направляется основное время и нагрузка в месяц.' : 'Anchor your monthly social bandwidth. Adjusts Load, bond decay, and networking odds.')}</div>
        </div>
      </div>
      <div class="${TW.cardGrid3}">
        ${circleCards.map((cc) => {
          const curLevelRaw = String(circlePriorities[cc.key] || 'norm').toLowerCase();
          const curLevel = curLevelRaw === 'normal' ? 'norm' : curLevelRaw;
          const isHigh = curLevel === 'high';
          return `
          <div class="${cx(TW.prioritySelectCard, isHigh && 'active')}">
            <button class="${TW.kvRow}" data-circle-prio="${cc.key}" data-circle-next="${isHigh ? 'norm' : 'high'}" type="button">
              <strong>${esc(cc.name)}</strong>${isHigh ? `<span class="${pillClass({ tone: 'pos' })}">${icon('check', TW.icoXs)}</span>` : `<span class="${pillClass()}">${esc(locPrio(curLevel))}</span>`}
            </button>
            <div class="${cx(TW.smallNote, TW.num, TW.muted)}">${esc(cc.bw)}</div>
            <div class="${cx(TW.smallNote, TW.pos)}">${esc(cc.decay)}</div>
            <div class="${cx(TW.smallNote, TW.muted)}">${esc(cc.net)}</div>
            <div class="${TW.btnSeg}" role="group" aria-label="${esc(cc.name)}">
              ${prioLevels.map(([lv, lbl]) => `<button class="${cx(TW.segBtn, curLevel === lv && 'seg-active')}" data-circle-level-key="${cc.key}" data-circle-level-val="${lv}" type="button" aria-pressed="${curLevel === lv ? 'true' : 'false'}">${esc(lbl)}</button>`).join('')}
            </div>
          </div>`;
        }).join('')}
      </div>
    </div>` : ''}`;

  wrap.querySelectorAll<HTMLElement>('[data-soc-filter]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.socialFilter = btn.dataset.socFilter || 'all';
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, { ...extra, filter: state.socialFilter });
    });
  });
  const searchInp = wrap.querySelector<HTMLInputElement>('#social-contact-search');
  if (searchInp) {
    searchInp.addEventListener('input', () => {
      state.socialSearch = searchInp.value;
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, extra);
      const ag = wrap.querySelector<HTMLInputElement>('#social-contact-search');
      if (ag) { ag.focus(); ag.setSelectionRange(ag.value.length, ag.value.length); }
    });
  }
  const sortSel = wrap.querySelector<HTMLSelectElement>('#social-sort-sel');
  if (sortSel) {
    sortSel.addEventListener('change', () => {
      state.socialSort = sortSel.value || 'closeness';
      renderRelationshipsDatingView(wrap, socialData, contacts, onApply, extra);
    });
  }
  const fpSpotlightBtn = wrap.querySelector('#btn-spotlight-family-plan');
  if (fpSpotlightBtn) {
    fpSpotlightBtn.addEventListener('click', () => {
      if (typeof extra.onOpenFamilyPlanning === 'function') {
        (extra.onOpenFamilyPlanning as (partner: PanelRecord | null) => void)(primaryPartner);
        return;
      }
      const fpView = state.domainViews && state.domainViews.family_plan as PanelRecord | undefined;
      const fpm = ((fpView && fpView.meta) || {}) as PanelRecord;
      openFamilyPlanningModal(fpm, true, onApply, langStr);
    });
  }
  wrap.querySelectorAll('[data-dating-quick-toggle]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (onApply) void onApply('manage_dating_profile', { action: 'toggle' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-open-dossier]').forEach((el) => {
    el.addEventListener('click', () => {
      const pid = Number(el.dataset.openDossier || 0);
      if (pid > 0 && typeof extra.onOpenPersonDossier === 'function') {
        (extra.onOpenPersonDossier as (id: number) => void)(pid);
      }
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-open-soc-modal]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const kind = btn.dataset.openSocModal || '';
      const target = kind === 'dispute' ? disputePartner : primaryPartner;
      openSocialActionModal(kind, m, target, onApply);
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-soc-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      let payload: PanelRecord = {};
      try { payload = JSON.parse(btn.dataset.socPayload || '{}') as PanelRecord; } catch { payload = {}; }
      const cmd = btn.dataset.socCmd || '';
      if (cmd) void onApply(cmd, payload);
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-contact-pin-id]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      void onApply('set_contact_pin', { target_id: Number(btn.dataset.contactPinId), pin: btn.dataset.contactPinNext || 'pin_high' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-circle-prio]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      void onApply('set_social_priority', { circle: btn.dataset.circlePrio, priority: btn.dataset.circleNext || 'high' });
    });
  });
  wrap.querySelectorAll<HTMLElement>('[data-circle-level-key]').forEach((btn) => {
    btn.addEventListener('click', () => {
      if (!onApply) return;
      void onApply('set_social_priority', { circle: btn.dataset.circleLevelKey, priority: btn.dataset.circleLevelVal || 'norm' });
    });
  });
}
