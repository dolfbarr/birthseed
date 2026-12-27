/* Power & Shadows Operations Panel: Secrets, Underground/Gambling/Detention, Citizen Politics & Civil Court, Card-Based Acquisitions Catalog */

import { $, state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton, stripTUIBrackets, displayMajorToNativeMinor } from './format.js';
import { icon, humanizeEnum, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import {
  card,
  confirmDialog,
  dataTable,
  emptyState,
  kpi,
  kpiStrip,
  modalFooter,
  segmentedControl,
  lockedAction,
  gatedActionButton,
  resolveText,
  submitModalCommand,
  openAmountPickerModal,
  ensureModalDialog,
} from './ui_kit.js';
import { TW, btnClass, pillClass, cx } from './tw_classes.js';
import { buildAvailabilityMap, getActiveDisplayCurrency, openLabeledFieldsModal } from './panels/center_shared.js';
import type { ActionPreviewLike } from './types/app.js';
import type {
  ApplyCommandCallback,
  GenericDomainView,
  HUDOverviewInput,
  PartyRow,
  PowerExtraViews,
  PowerItem,
  PowerMeta,
} from './types/renderers.js';

function resolveCountryLabel(iso3: string | undefined): string {
  return localizeCountryISO(iso3, '', state.lang);
}

function firstCatalogEnum(cmdType: string, fieldName: string, fallback: string): string {
  const cmds = (state && state.commands) || [];
  const entry = cmds.find((c) => c && c.type === cmdType);
  if (entry && Array.isArray(entry.fields)) {
    const f = entry.fields.find((x) => x && x.name === fieldName);
    if (f && Array.isArray(f.enum) && f.enum.length > 0) return String(f.enum[0]);
  }
  return fallback;
}

export function openElectionBallotModal(
  parties: readonly PartyRow[] | null | undefined,
  onApply?: ApplyCommandCallback | null,
): void {
  const dlg = $('dlg-election-ballot') as HTMLDialogElement | null;
  const body = $('election-ballot-modal-body');
  const titleEl = $('dlg-election-ballot-title');
  const ru = state.lang === 'ru';
  if (!dlg || !body) {
    if (onApply && parties && parties[0]) {
      onApply('cast_election_vote', { party_id: parties[0].id });
    }
    return;
  }
  if (titleEl) titleEl.textContent = ru ? 'Избирательный бюллетень' : 'Election Ballot';
  const eligible = (Array.isArray(parties) ? parties : []).filter((p) => p && !p.banned);
  if (!eligible.length) {
    body.innerHTML = emptyState({
      iconId: 'i-scale',
      title: ru ? 'Нет партий в бюллетене' : 'No Parties on Ballot',
      description: ru ? 'В текущей юрисдикции нет допущенных к выборам партий.' : 'No eligible parties are standing in this election.',
    });
  } else {
    body.innerHTML = `
      <div id="ballot-modal-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
      <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Выберите партию, за которую отдадите свой голос на текущих выборах.' : 'Select the party you wish to vote for in the current election.')}</div>
      <div class="${TW.ballotList}" role="radiogroup" aria-label="${esc(ru ? 'Выбор партии' : 'Choose Party')}">
        ${eligible.map((p, idx) => `
          <label class="${TW.ballotRadioCard}">
            <input type="radio" name="election_ballot_party" value="${esc(p.id)}" ${idx === 0 ? 'checked' : ''}>
            <div class="${TW.formStack}">
              <div class="${TW.kvRow}">
                <strong>${esc(resolveText(p.name, p.id))}</strong>
                <span class="${pillClass()}">${Number(p.seat_share_pct || 0).toFixed(0)}% ${esc(ru ? 'мест' : 'seats')}</span>
              </div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Рейтинг поддержки' : 'Approval')}: ${Number(p.approval_pct || 0).toFixed(0)}%${p.is_ruling ? ` · ${esc(ru ? 'Правящая' : 'Ruling')}` : ''}</div>
            </div>
          </label>`).join('')}
      </div>
      ${modalFooter(
        `<button class="${btnClass()}" data-close="dlg-election-ballot" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>`,
        `<button id="btn-submit-ballot" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Отдать голос' : 'Submit Ballot')}</button>`,
      )}`;
    const closeBtn = body.querySelector('[data-close="dlg-election-ballot"]');
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dlg.open) dlg.close(); });
    const submitBtn = body.querySelector<HTMLButtonElement>('#btn-submit-ballot');
    const errBox = body.querySelector<HTMLElement>('#ballot-modal-error');
    if (submitBtn) {
      submitBtn.addEventListener('click', async () => {
        const picked = body.querySelector<HTMLInputElement>('input[name="election_ballot_party"]:checked');
        const pid = (picked && picked.value) || (eligible[0] && eligible[0].id) || '';
        if (!pid) return;
        await submitModalCommand(dlg, onApply, 'cast_election_vote', { party_id: pid }, {
          errorEl: errBox,
          submitBtn,
          closeOnSuccess: true,
        });
      });
    }
  }
  if (!dlg.open) {
    try { dlg.showModal(); } catch { /* ignore */ }
  }
}

function itemCategoryIcon(cat: string | undefined, aisle = '', catId = ''): string {
  const s = `${catId || ''} ${aisle || ''} ${cat || ''}`.toLowerCase();
  if (/veh|car|auto|moto|boat|transport|mobility|транспорт|авто/.test(s)) return 'car';
  if (/tech_office|tech|comp|gear|elec|снаряж|техник/.test(s)) return 'laptop';
  if (/home_appliances|home|furn|appl|utility|дом|быт|мебел/.test(s)) return 'home';
  if (/health|med|здоров|медиц/.test(s)) return 'heart';
  if (/hobby_fitness|youth|toy|sport|hobby|досуг|хобби|спорт/.test(s)) return 'star';
  if (/personal_luxury|ultra_luxury|lux|art|watch|jewel|люкс|роскош|коллекц|украш/.test(s)) return 'gem';
  return 'star';
}

function itemCategoryBucket(cat: string | undefined, aisle = '', catId = ''): string {
  const s = `${catId || ''} ${aisle || ''} ${cat || ''}`.toLowerCase();
  if (/veh|car|auto|moto|transport|mobility|транспорт|авто/.test(s)) return 'vehicles';
  if (/tech_office|tech|comp|gear|elec|снаряж|техник/.test(s)) return 'tech';
  if (/home_appliances|home|furn|appl|utility|дом|быт|мебел/.test(s)) return 'home';
  if (/hobby_fitness|youth|pocket|toy|sport|hobby|досуг|хобби|спорт/.test(s)) return 'youth';
  return 'luxury';
}

export function renderPowerPanel(
  subOrEl: string | HTMLElement | null | undefined,
  dataOrSub?: GenericDomainView<PowerMeta, PowerItem> | string | null,
  onApplyOrData?: ApplyCommandCallback | GenericDomainView<PowerMeta, PowerItem> | null,
  extraOrOnApply: PowerExtraViews | ApplyCommandCallback | null = {},
  maybeExtra: PowerExtraViews = {},
): void {
  let wrap: HTMLElement | null = null;
  let sub: string;
  let data: GenericDomainView<PowerMeta, PowerItem> | null | undefined;
  let onApply: ApplyCommandCallback | null | undefined;
  let extra: PowerExtraViews;
  if (subOrEl && typeof subOrEl === 'object') {
    wrap = subOrEl;
    sub = typeof dataOrSub === 'string' ? dataOrSub : '';
    data = (onApplyOrData && typeof onApplyOrData === 'object') ? onApplyOrData : null;
    onApply = typeof extraOrOnApply === 'function' ? extraOrOnApply : undefined;
    extra = maybeExtra || {};
  } else {
    sub = typeof subOrEl === 'string' ? subOrEl : '';
    data = (dataOrSub && typeof dataOrSub === 'object') ? dataOrSub : null;
    onApply = typeof onApplyOrData === 'function' ? onApplyOrData : undefined;
    extra = (extraOrOnApply && typeof extraOrOnApply === 'object') ? extraOrOnApply : {};
    wrap = (extra && extra.container) || $('power-content') || $('people-content');
  }
  if (!wrap) return;
  const ru = state.lang === 'ru';
  document.querySelectorAll<HTMLElement>('[data-power-sub]').forEach((b) => {
    b.classList.toggle('active-toggle', b.dataset.powerSub === sub);
  });
  if (!data) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m: PowerMeta = data.meta || {};
  const items: PowerItem[] = data.items || [];
  const isClassroom = state.contentFilter === 'classroom';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);
  const availMap = buildAvailabilityMap();

  if (sub === 'secrets') {
    const own = items.filter((r) => r.group === 'own');
    const lev = items.filter((r) => r.group === 'leverage');
    const activeOps = (Array.isArray(m.active_ops) ? m.active_ops : []) as Record<string, unknown>[];
    const covertBtns = [
      gatedActionButton({ cmd: 'counter_intel', label: ru ? 'Зачистить утечки' : 'Sweep Leaks', availabilityMap: availMap, attrs: 'data-pow-cmd="counter_intel" data-pow-mode="sweep_leaks"' }),
      gatedActionButton({ cmd: 'hire_pi', label: ru ? 'Нанять детектива' : 'Hire PI', availabilityMap: availMap, attrs: 'data-pow-cmd="hire_pi" data-pow-tier="1"' }),
      gatedActionButton({ cmd: 'corporate_espionage', label: ru ? 'Корп. разведка' : 'Corporate Espionage', availabilityMap: availMap, attrs: 'data-pow-cmd="corporate_espionage" data-pow-mode="insider_tip"' }),
    ].filter(Boolean).join('');
    const activeOpsHTML = activeOps.length ? `
      <div class="${cx(TW.formStack, TW.dividerTop)}" id="secrets-active-ops">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Текущие скрытые операции' : 'Active Covert Operations')}</div>
        ${activeOps.map((op) => `
          <div class="${TW.kvRow}">
            <span><strong>${esc(resolveText(op.kind_label || humanizeEnum(String(op.kind || '')), ''))}</strong>${op.target_name ? ` · ${esc(String(op.target_name))}` : ''}<span class="${TW.metaInline}">${esc(formatMonths(Number(op.months_left || 0), state.lang))}</span></span>
            <button class="${btnClass({ variant: 'danger', card: true })}" data-pow-cmd="cancel_covert_op" data-pow-id="${esc(String(op.id || ''))}" type="button">${esc(ru ? 'Отменить операцию' : 'Cancel Op')}</button>
          </div>`).join('')}
      </div>` : '';
    const covertBarHTML = age >= 18 && (covertBtns || activeOps.length || Number(m.counter_intel_months_left || 0) > 0)
      ? card({
        id: 'covert-ops-panel',
        title: esc(ru ? 'Контрразведка и скрытые операции' : 'Counter-Intelligence & Covert Operations'),
        badgeHtml: Number(m.counter_intel_months_left || 0) > 0 ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? `Защита ${m.counter_intel_months_left} мес.` : `Protected ${m.counter_intel_months_left}m`)}</span>` : '',
        bodyHtml: `${covertBtns ? `<div class="${TW.actionRow}">${covertBtns}</div>` : ''}${activeOpsHTML}`,
      })
      : '';
    if (!own.length && !lev.length) {
      wrap.innerHTML = `${emptyState({
        iconId: 'i-shield',
        title: ru ? 'Тайны и рычаги влияния' : 'Secrets & Leverage Dossiers',
        description: ru
          ? 'У персонажа пока нет компрометирующих тайн и досье на других людей. Они появляются в результате рискованных решений, карьерных интриг и событий.'
          : 'No compromising personal secrets or leverage dossiers recorded yet. They emerge through high-stakes decisions, career rivalries, and life events.',
        badgeHtml: `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Чистая репутация' : 'Clean Slate')}</span>`,
      })}${covertBarHTML}`;
    } else {
      const ownRows = own.map((r) => `
        <tr>
          <td class="${TW.bold}">${esc(resolveText(r.kind_label, humanizeEnum(r.kind)))}</td>
          <td class="${TW.num}"><span class="${pillClass({ tone: Number(r.severity) >= 75 ? 'crit' : 'warn' })}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
          <td>${r.exposed ? `<span class="${cx(TW.neg, TW.bold)}">${esc(ru ? 'Раскрыто' : 'Exposed')}</span>` : `<span class="${TW.muted}">${esc(ru ? 'Скрыто' : 'Concealed')}</span>`}</td>
          <td>${!r.exposed ? `<div class="${TW.actionRow}">
            <button class="${btnClass()}" data-pow-cmd="negotiate_nda" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Подписать NDA' : 'Negotiate NDA')}</button>
            <button class="${btnClass()}" data-pow-cmd="counter_intel" data-pow-mode="shred_evidence" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Уничтожить улики' : 'Shred Evidence')}</button>
            <button class="${btnClass()}" data-pow-cmd="preemptive_confess" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Признаться заранее' : 'Preemptive Confess')}</button>
          </div>` : '—'}</td>
        </tr>`).join('');
      const levRows = lev.map((r) => `
        <tr>
          <td class="${TW.bold}">${esc(r.target_name || r.target_id)}</td>
          <td>${esc(resolveText(r.kind_label, humanizeEnum(r.kind)))}</td>
          <td class="${TW.num}"><span class="${pillClass({ tone: Number(r.severity) >= 75 ? 'crit' : 'warn' })}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
          <td>
            <div class="${TW.actionRow}">
              <button class="${btnClass()}" data-pow-cmd="demand_blackmail" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Шантаж' : 'Blackmail')}</button>
              <button class="${btnClass()}" data-pow-cmd="leak_to_press" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Слив в прессу' : 'Leak')}</button>
            </div>
          </td>
        </tr>`).join('');
      wrap.innerHTML = `
        ${kpiStrip([
          kpi({ label: ru ? 'Личные тайны' : 'Own Vulnerabilities', value: String(m.own_count ?? own.length), tone: 'warn' }),
          kpi({ label: ru ? 'Досье на других' : 'Leverage Dossiers', value: String(m.leverage_count ?? lev.length), tone: TW.accent }),
          kpi({ label: ru ? 'Активные операции' : 'Active Ops', value: String(m.active_ops_count ?? 0) }),
        ])}
        ${covertBarHTML}
        <div class="${TW.sectionTitle}">${esc(ru ? 'Личные уязвимости' : 'Own Vulnerabilities')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Тип тайны' : 'Secret Kind' },
            { label: ru ? 'Тяжесть' : 'Severity', num: true },
            { label: ru ? 'Статус' : 'Status' },
            { label: ru ? 'Действие' : 'Action' },
          ],
          rowsHtml: ownRows,
          emptyHtml: emptyState({ iconId: 'i-shield', title: ru ? 'Личных тайн нет' : 'No Personal Secrets', description: ru ? 'Компрометирующих уязвимостей не зафиксировано.' : 'No personal compromising secrets recorded.' }),
        })}
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Досье на персонажей' : 'Leverage Dossiers on NPCs')}</div>
        ${dataTable({
          columns: [
            { label: ru ? 'Цель' : 'Target' },
            { label: ru ? 'Тип' : 'Kind' },
            { label: ru ? 'Тяжесть' : 'Severity', num: true },
            { label: ru ? 'Действия' : 'Operations' },
          ],
          rowsHtml: levRows,
          emptyHtml: emptyState({ iconId: 'i-search', title: ru ? 'Досье не собраны' : 'No Leverage Dossiers', description: ru ? 'Компромат на других персонажей пока не собран.' : 'No leverage dossiers acquired yet.' }),
        })}`;
    }
  } else if (sub === 'crime') {
    if (age < 18) {
      wrap.innerHTML = emptyState({
        iconId: 'i-lock',
        title: ru ? 'Теневой мир и азартные игры' : 'Underground & Regulated Gambling',
        description: ru ? 'Этот раздел становится доступен после совершеннолетия персонажа.' : 'This section unlocks once your character reaches adulthood.',
        badgeHtml: `<span class="${pillClass()}">18+</span>`,
      });
      return;
    }
    const heat = Number(m.heat ?? 0);
    const rows = items.map((r) => `
      <tr>
        <td class="${TW.bold}">${esc(resolveText(r.label, humanizeEnum(r.id)))}</td>
        <td>${esc(ru ? `Ур. ${r.tier ?? 1}` : `Tier ${r.tier ?? 1}`)}</td>
        <td class="${cx(TW.num, TW.pos)}">${esc(String(r.success_odds ?? 0))}%</td>
        <td class="${cx(TW.num, TW.neg)}">${esc(String(r.arrest_risk ?? 0))}%</td>
        <td>${r.available ? `<button class="${btnClass()}" data-pow-cmd="commit_offense" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Выполнить' : 'Execute')}</button>` : lockedAction({ shortReason: ru ? 'Закрыто' : 'Locked', reason: r.lock_reason || (ru ? 'Недоступно для текущего статуса' : 'Locked for current status') })}</td>
      </tr>`).join('');

    let streetHTML = '';
    const gar = extra.garage;
    const garVehs = (gar && gar.items) || [];
    if (!isClassroom && gar && !(gar.meta && gar.meta.classroom_suppressed) && garVehs.length > 0) {
      const svRows = garVehs.map((v) => `
        <tr>
          <td class="${TW.bold}">${esc(v.name)}</td>
          <td class="${TW.num}">${Math.round(v.condition || 0)}%</td>
          <td class="${TW.num}">T${v.tuning_tier || 0}</td>
          <td>${v.can_street_race ? `<button class="${btnClass()}" data-pow-cmd="enter_street_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Уличная гонка' : 'Street Race')}</button>` : `<span class="${TW.muted}">—</span>`}</td>
        </tr>`).join('');
      streetHTML = card({
        id: 'street-racing-panel',
        bodyHtml: `
          <div class="${TW.sectionTitle}">${esc(ru ? 'Подпольные уличные гонки' : 'Underground Street Racing')}</div>
          ${dataTable({
            columns: [
              { label: ru ? 'Транспорт' : 'Vehicle' },
              { label: ru ? 'Сост.' : 'Cond', num: true },
              { label: ru ? 'Тюнинг' : 'Tune', num: true },
              { label: ru ? 'Действие' : 'Action' },
            ],
            rowsHtml: svRows,
          })}`,
      });
    }

    let gambleHTML = '';
    const gam = extra.gambling;
    const gm = (gam && gam.meta) || {};
    const gProfs = (gam && gam.items) || [];
    if (!isClassroom && gam && !gm.classroom_suppressed) {
      const gLockReason = gm.self_excluded
        ? (ru ? 'Активно самоисключение' : 'Self-excluded')
        : (!gm.jurisdiction_legal
          ? (ru ? 'Запрещено в этой стране' : 'Prohibited in jurisdiction')
          : (ru ? `Доступно с ${gm.min_gambling_age ?? 18} лет или превышен лимит` : `Requires age ${gm.min_gambling_age ?? 18}+ or monthly limit reached`));
      const gShort = gm.self_excluded
        ? (ru ? 'Самоисключение' : 'Self-excluded')
        : (!gm.jurisdiction_legal ? (ru ? 'Запрещено' : 'Banned') : (ru ? 'Недоступно' : 'Locked'));
      const profBtns = gProfs.map((pr) => (gm.eligible
        ? `<button class="${btnClass()}" data-pow-cmd="gamble_session" data-pow-prof="${esc(pr.id)}" data-pow-stake="${esc(String(Math.max(Number(pr.min_stake_usd || 10000), 10000)))}" type="button">${esc(resolveText(pr.label, pr.id))}</button>`
        : lockedAction({ label: resolveText(pr.label, pr.id), shortReason: gShort, reason: gLockReason }))).join('');
      gambleHTML = card({
        id: 'regulated-gambling-panel',
        title: esc(ru ? 'Регулируемые азартные игры' : 'Regulated Gambling'),
        badgeHtml: `<span class="${pillClass({ tone: gm.compulsion_active ? 'crit' : gm.self_excluded ? 'pos' : '' })}">${gm.self_excluded ? esc(ru ? `Самоисключение · ${formatMonths(gm.self_excluded_months, state.lang)}` : `Self-Excluded · ${formatMonths(gm.self_excluded_months, state.lang)}`) : esc(`${ru ? 'Риск зависимости' : 'Compulsion'} ${Math.round(gm.compulsion_risk || 0)}/100`)}</span>`,
        bodyHtml: `
          ${kpiStrip([
            kpi({ label: ru ? 'Сессий / мес.' : 'Sessions / mo', value: `${gm.monthly_sessions ?? 0}/${gm.max_monthly_sessions ?? 6}` }),
            kpi({ label: ru ? 'Всего ставок' : 'Total Wagered', value: formatMoney(gm.total_wagered) }),
            kpi({ label: ru ? 'Всего выплат' : 'Total Won', value: formatMoney(gm.total_won) }),
            kpi({ label: ru ? 'Возраст' : 'Legal Age', value: gm.jurisdiction_legal ? `${gm.min_gambling_age ?? 18}+` : (ru ? 'Запрещено' : 'Banned'), tone: gm.jurisdiction_legal ? '' : 'neg', isText: !gm.jurisdiction_legal }),
          ])}
          <div class="${TW.actionRow}">
            ${profBtns}
            ${gm.eligible && gProfs.length ? `<button class="${btnClass()}" data-pow-cmd="gamble_session_custom" data-pow-prof="${esc(gProfs[0].id)}" type="button">${esc(ru ? 'Своя ставка…' : 'Custom Stake…')}</button>` : ''}
            <button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="toggle_gambling_self_exclusion" type="button">${esc(ru ? 'Самоисключение / Лимит…' : 'Self-Exclude / Limit…')}</button>
          </div>`,
      });
    }

    const legalClean = String(m.legal_status || '').toLowerCase() === 'clean' || String(m.legal_status || '').toLowerCase() === 'чист';
    const prisonRoutines = Array.isArray(m.routines) ? m.routines : [];
    const convictionsArr = Array.isArray(m.convictions) ? (m.convictions as Record<string, unknown>[]) : [];
    const convictionsCount = m.convictions_count !== undefined
      ? Number(m.convictions_count || 0)
      : (Array.isArray(m.convictions) ? m.convictions.length : Number(m.convictions || 0));
    const wrongfulConvId = String(
      m.wrongful_conviction_id
      || (convictionsArr.find((r) => r && r.wrongful) || {}).id
      || (Array.isArray(m.criminal_record) && (m.criminal_record.find((r) => r && r.wrongful) || {}).id)
      || '',
    ).trim();
    const expungeConvId = String(
      m.expungeable_conviction_id
      || m.latest_conviction_id
      || (convictionsArr.find((r) => r && r.expungeable !== false) || {}).id
      || (Array.isArray(m.criminal_record) && m.criminal_record[0] && (m.criminal_record[0].id || m.criminal_record[0].conviction_id))
      || '',
    ).trim();
    const prisonHTML = m.incarcerated ? `
      <div class="${cx(TW.card, TW.detentionCard)}" id="prison-routine-panel">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('lock', TW.icoXs)} ${esc(ru ? 'Места лишения свободы · Режим, защита и апелляция' : 'Incarceration & Detention · Routine, Defense & Appeals')}</strong>
          <span class="${pillClass({ tone: 'crit' })}">${esc(formatMonths(m.prison_months_left || 0, state.lang))} · ${esc(ru ? 'Поведение' : 'Behavior')} ${Math.round(m.good_behavior || 0)}%</span>
        </div>
        ${prisonRoutines.length ? `<div class="${TW.cardGrid2}">
          ${prisonRoutines.map((rt) => `
            <div class="${cx(TW.subCard, Boolean(rt.active) && TW.selectedCard)}">
              <div class="${TW.kvRow}"><strong>${esc(rt.title)}</strong>${rt.active ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Активен' : 'Active')}</span>` : ''}</div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(rt.desc)}</div>
              <button class="${btnClass({ activeToggle: Boolean(rt.active) })}" data-pow-cmd="set_prison_routine" data-pow-id="${esc(rt.id)}" ${rt.active ? 'disabled' : ''} type="button">${esc(rt.active ? (ru ? 'Текущий' : 'Current') : (ru ? 'Выбрать' : 'Select'))}</button>
            </div>`).join('')}
        </div>` : ''}
        <div class="${cx(TW.actionRow, TW.dividerTop)}">
          ${gatedActionButton({ cmd: 'legal_defense', label: ru ? 'Нанять элитного адвоката' : 'Retain Elite Defense Counsel', primary: true, availabilityMap: availMap, attrs: 'data-pow-cmd="legal_defense" data-pow-tier="2"' })}
          ${gatedActionButton({ cmd: 'appeal_wrongful_conviction', label: ru ? 'Подать апелляцию' : 'File Appeal', availabilityMap: availMap, attrs: `data-pow-cmd="appeal_wrongful_conviction" data-pow-id="${esc(wrongfulConvId)}"` })}
        </div>
      </div>` : '';

    // PT-51: Use canonical backend syndicate archetypes & racket IDs (NEVER invalid "smuggling"/"cyber_fraud"/"protection"/"latest"!)
    const firstArch = Array.isArray(m.syndicate_archetypes) ? m.syndicate_archetypes[0] : undefined;
    const joinArch = (typeof firstArch === 'string' ? firstArch : (firstArch && firstArch.id))
      || firstCatalogEnum('join_syndicate', 'archetype', 'mafia_camorra');
    const foundArch = firstCatalogEnum('found_syndicate_crew', 'archetype', 'cyber_syndicate');
    const firstRacket = Array.isArray(m.rackets) ? m.rackets[0] : undefined;
    const racketId = (typeof firstRacket === 'string' ? firstRacket : (firstRacket && firstRacket.id))
      || firstCatalogEnum('manage_syndicate_racket', 'racket_id', 'protection_extortion');

    const inSyndicate = Boolean(m.has_syndicate || (m.syndicate_rank && String(m.syndicate_rank).toLowerCase() !== 'none' && String(m.syndicate_rank).toLowerCase() !== 'нет'));
    const syndCrew = (Array.isArray(m.syndicate_crew) ? m.syndicate_crew : []) as Record<string, unknown>[];
    const syndBribes = (Array.isArray(m.syndicate_bribes) ? m.syndicate_bribes : []) as Record<string, unknown>[];
    const syndRackets = (Array.isArray(m.syndicate_rackets) ? m.syndicate_rackets : []) as Record<string, unknown>[];
    const syndicateBtns = [
      ...(!inSyndicate ? [
        gatedActionButton({ cmd: 'join_syndicate', label: ru ? 'Вступить в синдикат' : 'Join Syndicate', availabilityMap: availMap, attrs: `data-pow-cmd="join_syndicate" data-pow-arch="${esc(joinArch)}"` }),
        gatedActionButton({ cmd: 'found_syndicate_crew', label: ru ? 'Основать группировку' : 'Found Syndicate Crew', availabilityMap: availMap, attrs: `data-pow-cmd="found_syndicate_crew" data-pow-arch="${esc(foundArch)}"` }),
      ] : [
        gatedActionButton({ cmd: 'promote_syndicate_rank', label: ru ? 'Повысить ранг' : 'Seek Promotion', primary: true, availabilityMap: availMap, attrs: 'data-pow-cmd="promote_syndicate_rank"' }),
        gatedActionButton({ cmd: 'manage_syndicate_racket', label: ru ? 'Управление рэкетом' : 'Manage Racket', availabilityMap: availMap, attrs: `data-pow-cmd="manage_syndicate_racket" data-pow-id="${esc(racketId)}"` }),
        gatedActionButton({ cmd: 'recruit_crew', label: ru ? 'Нанять бойца…' : 'Recruit Crew…', availabilityMap: availMap, attrs: 'data-pow-cmd="recruit_crew" data-pow-act="recruit"' }),
        gatedActionButton({ cmd: 'bribe_official', label: ru ? 'Подкупить чиновника…' : 'Bribe Official…', availabilityMap: availMap, attrs: 'data-pow-cmd="bribe_official"' }),
        gatedActionButton({ cmd: 'syndicate_buyout_clean', label: ru ? 'Выход из синдиката' : 'Clean Buyout', availabilityMap: availMap, attrs: 'data-pow-cmd="syndicate_buyout_clean"' }),
      ]),
      ...(m.can_witness_protection ? [
        gatedActionButton({ cmd: 'accept_witness_protection', label: ru ? 'Защита свидетелей' : 'Witness Protection', primary: true, availabilityMap: availMap, attrs: 'data-pow-cmd="accept_witness_protection"' }),
      ] : []),
      gatedActionButton({ cmd: 'launder_proceeds', label: ru ? 'Легализовать через бизнес…' : 'Launder via Business Front…', availabilityMap: availMap, attrs: 'data-pow-cmd="launder_proceeds" data-pow-mode="business_front"' }),
      gatedActionButton({ cmd: 'launder_proceeds', label: ru ? 'Легализовать через офшор…' : 'Launder via Offshore…', availabilityMap: availMap, attrs: 'data-pow-cmd="launder_proceeds" data-pow-mode="offshore"' }),
      ...(convictionsCount > 0 && convictionsArr.length === 0
        ? [gatedActionButton({ cmd: 'expunge_record', label: ru ? 'Погасить судимость' : 'Expunge Criminal Record', availabilityMap: availMap, attrs: `data-pow-cmd="expunge_record" data-pow-id="${esc(expungeConvId)}"` })]
        : []),
    ].filter(Boolean).join('');

    const syndicateExtraHTML = `
      ${syndRackets.length ? `<div class="${cx(TW.formStack, TW.dividerTop)}" id="syndicate-rackets-list">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Рэкеты и прикрытия' : 'Syndicate Rackets')}</div>
        ${syndRackets.map((rk) => `<div class="${TW.kvRow}">
          <span><strong>${esc(resolveText(rk.title || humanizeEnum(String(rk.racket_id || rk.id || '')), ''))}</strong>${rk.front_firm_name ? ` · ${esc(String(rk.front_firm_name))}` : ''}</span>
          <button class="${btnClass({ card: true })}" data-pow-cmd="manage_syndicate_racket" data-pow-id="${esc(String(rk.racket_id || rk.id || ''))}" data-pow-stop="${rk.active ? '1' : '0'}" type="button">${esc(rk.active ? (ru ? 'Остановить' : 'Stop Racket') : (ru ? 'Запустить' : 'Run Racket'))}</button>
        </div>`).join('')}
      </div>` : ''}
      ${syndCrew.length ? `<div class="${cx(TW.formStack, TW.dividerTop)}" id="syndicate-crew-list">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Команда синдиката' : 'Syndicate Crew')}</div>
        ${syndCrew.map((cm) => `<div class="${TW.kvRow}">
          <span><strong>${esc(String(cm.name || cm.id || ''))}</strong> · ${esc(resolveText(cm.role_text || humanizeEnum(String(cm.role || '')), ''))} · ${esc(ru ? 'Лояльность' : 'Loyalty')} ${Math.round(Number(cm.loyalty || 0))}%</span>
          <div class="${TW.actionRow}">
            <button class="${btnClass({ card: true })}" data-pow-cmd="recruit_crew" data-pow-act="bonus" data-pow-id="${esc(String(cm.id || ''))}" type="button">${esc(ru ? 'Премия' : 'Bonus')}</button>
            <button class="${btnClass({ variant: 'danger', card: true })}" data-pow-cmd="recruit_crew" data-pow-act="dismiss" data-pow-id="${esc(String(cm.id || ''))}" type="button">${esc(ru ? 'Уволить' : 'Dismiss')}</button>
          </div>
        </div>`).join('')}
      </div>` : ''}
      ${syndBribes.length ? `<div class="${cx(TW.formStack, TW.dividerTop)}" id="syndicate-bribes-list">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Подкупленные чиновники' : 'Bribed Officials')}</div>
        ${syndBribes.map((br) => `<div class="${TW.kvRow}">
          <span><strong>${esc(resolveText(br.role_text || humanizeEnum(String(br.role || '')), ''))}</strong>${br.monthly_fee_text ? ` · ${esc(String(br.monthly_fee_text))}` : ''}</span>
          <button class="${btnClass({ card: true })}" data-pow-cmd="bribe_official" data-pow-role="${esc(String(br.role || ''))}" data-pow-cancel="${br.active ? '1' : '0'}" type="button">${esc(br.active ? (ru ? 'Прекратить' : 'Cancel Bribe') : (ru ? 'Подкупить' : 'Bribe'))}</button>
        </div>`).join('')}
      </div>` : ''}
      ${convictionsArr.length ? `<div class="${cx(TW.formStack, TW.dividerTop)}" id="crime-convictions-list">
        <div class="${TW.kpiLbl}">${esc(ru ? 'Судимости' : 'Criminal Convictions')}</div>
        ${convictionsArr.map((cv) => `<div class="${TW.kvRow}">
          <span><strong>${esc(resolveText(cv.offense || cv.id, ''))}</strong>${cv.wrongful ? ` <span class="${pillClass({ tone: 'warn' })}">${esc(ru ? 'Ошибочная' : 'Wrongful')}</span>` : ''}</span>
          ${cv.expungeable !== false ? `<button class="${btnClass({ card: true })}" data-pow-cmd="expunge_record" data-pow-id="${esc(String(cv.id || ''))}" type="button">${esc(ru ? 'Погасить судимость' : 'Expunge Record')}</button>` : ''}
        </div>`).join('')}
      </div>` : ''}`;

    const syndicateHTML = !isClassroom && (syndicateBtns || syndCrew.length || syndBribes.length || convictionsArr.length)
      ? card({
        id: 'syndicate-laundering-panel',
        title: `${icon('shield', TW.icoXs)} ${esc(ru ? 'Синдикат, отмывание доходов и судимости' : 'Syndicate Operations, Laundering & Record')}`,
        badgeHtml: `<div class="${TW.chipRow}">
          <span class="${pillClass({ tone: inSyndicate ? 'warn' : '' })}">${esc(m.syndicate_rank || (ru ? 'Вне синдиката' : 'Independent'))}</span>
          ${m.dirty_proceeds_text ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ru ? 'Грязные средства' : 'Dirty Proceeds')}: ${esc(String(m.dirty_proceeds_text))}</span>` : ''}
        </div>`,
        bodyHtml: `${syndicateBtns ? `<div class="${TW.actionRow}">${syndicateBtns}</div>` : ''}${syndicateExtraHTML}`,
      })
      : '';

    wrap.innerHTML = `
      ${prisonHTML}
      ${kpiStrip([
        kpi({ label: ru ? 'Правовой статус' : 'Legal Status', value: m.legal_status || (ru ? 'Чист' : 'Clean'), tone: legalClean ? 'pos' : 'warn', isText: true }),
        kpi({ label: ru ? 'Розыск' : 'Illicit Heat', value: `${heat}/100`, tone: heat >= 50 ? 'neg' : 'warn' }),
        kpi({ label: ru ? 'Ранг в синдикате' : 'Syndicate Rank', value: m.syndicate_rank || (ru ? 'Нет' : 'None'), tone: TW.accent, isText: true }),
        kpi({ label: ru ? 'Судимости' : 'Convictions', value: String(convictionsCount) }),
        m.underworld_rep !== undefined ? kpi({ label: ru ? 'Репутация в тени' : 'Underworld Rep', value: `${Math.round(Number(m.underworld_rep || 0))}` }) : '',
        Number(m.prison_months_left) > 0 ? kpi({ label: ru ? 'Срок заключения' : 'Prison Left', value: formatMonths(m.prison_months_left, state.lang), tone: 'neg' }) : '',
      ])}
      ${dataTable({
        columns: [
          { label: ru ? 'Операция' : 'Operation' },
          { label: ru ? 'Уровень' : 'Tier' },
          { label: ru ? 'Успех' : 'Success', num: true },
          { label: ru ? 'Риск ареста' : 'Arrest Risk', num: true },
          { label: ru ? 'Действие' : 'Action' },
        ],
        rowsHtml: rows,
        emptyHtml: emptyState({
          iconId: 'i-shield',
          title: ru ? 'Нет доступных операций' : 'No Illicit Operations Available',
          description: ru ? 'Операции теневого мира недоступны при текущем статусе персонажа.' : 'No illicit operations available at current age or status.',
        }),
      })}
      ${syndicateHTML}
      ${streetHTML}
      ${gambleHTML}`;
  } else if (sub === 'civic') {
    // 5C.3 Politics: Clean Citizen View vs Opt-in Political Career + Election Ballot Modal (PT-17 / UP-47 / UP-69)
    const approval = Number(m.approval ?? 0);
    const parties: PartyRow[] = m.parties || [];
    const bill = m.active_bill || null;
    const budget = m.national_budget || null;
    const postOffice = m.post_office || null;
    const rivals = m.rivals || [];
    const inOffice = Boolean(m.in_office || m.is_party_leader || (m.rung && Number(m.rung) > 0) || (m.current_rung && Number(m.current_rung) > 0));
    const showApproval = inOffice || Boolean(m.campaign_active);
    const inElectionWindow = m.in_election_window !== undefined ? Boolean(m.in_election_window) : Boolean(m.can_vote);
    const canVoteNow = Boolean(m.can_vote && inElectionWindow && parties.filter((p) => p && !p.banned).length > 0);
    const nextElectionText = m.next_election_text
      || (Number(m.next_election_months || 0) > 0 ? formatMonths(m.next_election_months, state.lang) : (ru ? 'По расписанию' : 'Scheduled'));
    const ovCivic: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
    const dvCrime = state.domainViews && state.domainViews.crime as GenericDomainView<PowerMeta, PowerItem> | undefined;
    const crimeMeta: PowerMeta = (dvCrime && dvCrime.meta)
      || (extra.crime && extra.crime.meta)
      || {};
    const legalStatusRaw = String(
      m.legal_status_id
      || m.legal_status
      || crimeMeta.legal_status_id
      || crimeMeta.legal_status
      || ovCivic.legal_status
      || '',
    ).toLowerCase();
    const isDetainedOrIncarcerated = Boolean(
      ovCivic.in_prison
      || m.incarcerated
      || m.detained
      || m.pretrial
      || crimeMeta.incarcerated
      || /detain|pretrial|pre_trial|incarcerat|prison|custody|арест|сизо|заключ/.test(legalStatusRaw),
    );
    const careerOpen = Boolean((state.politicsCareerOpen && !isDetainedOrIncarcerated) || inOffice);

    const totalSeats = parties.reduce((acc, p) => acc + Math.max(0, Number(p.seat_share_pct || 0)), 0) || 100;
    const seatColors = [
      'seg-chart-1 bg-chart-1',
      'seg-chart-2 bg-chart-2',
      'seg-chart-3 bg-chart-3',
      'seg-chart-4 bg-chart-4',
      'seg-chart-5 bg-chart-5',
      'seg-chart-6 bg-chart-6',
    ];
    const coalitionBarHTML = parties.length ? `
      <div class="${TW.coalitionBar}" role="img" aria-label="${esc(ru ? 'Распределение мест в парламенте' : 'Parliamentary seat share')}">
        ${parties.slice(0, 6).map((p, idx) => {
          const share = Number(p.seat_share_pct || 0);
          const pct = Math.max(4, Math.round((share / totalSeats) * 100));
          return `<div class="${cx(TW.coalitionSeg, seatColors[idx % seatColors.length])}" style="width:${pct}%" title="${esc(resolveText(p.name, p.id))}: ${share.toFixed(0)}%">${pct >= 10 ? `<span>${share.toFixed(0)}%</span>` : ''}</div>`;
        }).join('')}
      </div>
      <div class="${TW.svgLegendRow}" id="civic-parliament-legend">
        ${parties.slice(0, 6).map((p, idx) => `<span class="${TW.legItem}"><i class="${cx(TW.legDot, seatColors[idx % seatColors.length])}"></i><span>${esc(resolveText(p.name, p.id))}</span> <strong class="${TW.num}">${Number(p.seat_share_pct || 0).toFixed(0)}%</strong></span>`).join('')}
      </div>` : '';

    // Civil Court Card (UP-69)
    const cl = (extra.civil_legal && extra.civil_legal.meta) || {};
    const clCases = Array.isArray(cl.active_cases) ? cl.active_cases : [];
    const civilCourtHTML = age >= 18
      ? card({
        id: 'civil-court-panel',
        title: `${icon('scale', TW.icoXs)} ${esc(ru ? 'Гражданский суд и правовая защита' : 'Civil Court & Legal Standing')}`,
        badgeHtml: `<span class="${pillClass({ tone: clCases.length ? 'warn' : 'pos' })}">${clCases.length ? esc(ru ? `Дел в суде: ${clCases.length}` : `Active Cases: ${clCases.length}`) : esc(ru ? 'Нет активных исков' : 'No Active Lawsuits')}</span>`,
        bodyHtml: `
        ${clCases.length ? `<div class="${TW.formStack}">${clCases.map((cs) => `
          <div class="${TW.kvRow}">
            <span><strong>${esc(cs.kind_label || humanizeEnum(cs.kind))}</strong> · ${esc(cs.stage_label || '')}</span>
            <button class="${btnClass()}" data-pow-cmd="settle_civil_lawsuit" data-pow-id="${esc(cs.id || cs.case_id)}" type="button">${esc(ru ? 'Урегулировать иск' : 'Settle Lawsuit')}</button>
          </div>`).join('')}</div>` : ''}
        <div class="${cx(TW.actionRow, TW.dividerTop)}">
          <button class="${btnClass()}" data-pow-cmd="file_civil_lawsuit" data-pow-kind="wrongful_termination" type="button">${esc(ru ? 'Незаконное увольнение' : 'Wrongful Termination Suit')}</button>
          <button class="${btnClass()}" data-pow-cmd="file_civil_lawsuit" data-pow-kind="landlord_tenant_breach" type="button">${esc(ru ? 'Нарушение аренды' : 'Landlord / Tenant Breach')}</button>
          <button class="${btnClass()}" data-pow-cmd="file_civil_lawsuit" data-pow-kind="defamation_nda" type="button">${esc(ru ? 'Клевета / NDA' : 'Defamation / NDA Suit')}</button>
          <button class="${btnClass()}" data-pow-cmd="file_civil_lawsuit" data-pow-kind="ip_patent_infringement" type="button">${esc(ru ? 'Патент / ИС' : 'IP / Patent Suit')}</button>
          <button class="${btnClass()}" data-pow-cmd="file_civil_lawsuit" data-pow-kind="medical_malpractice" type="button">${esc(ru ? 'Врачебная ошибка' : 'Medical Malpractice')}</button>
          <button class="${btnClass()}" data-pow-cmd="legal_defense" data-pow-tier="1" type="button">${esc(ru ? 'Юридическая защита (ур. 1)' : 'Retain Counsel (Tier 1)')}</button>
        </div>`,
      })
      : '';

    // Opt-in Political Career Drawer
    const partyRows = parties.map((p) => `
      <tr>
        <td class="${TW.bold}">${esc(resolveText(p.name, p.id))}</td>
        <td class="${TW.num}">${Number(p.seat_share_pct || 0).toFixed(0)}%</td>
        <td class="${TW.num}">${Number(p.approval_pct || 0).toFixed(0)}%</td>
        <td class="${cx(TW.num, TW.muted)}">${esc(ru ? `Экон.: ${Number(p.econ_axis || 0).toFixed(2)} · Инст.: ${Number(p.inst_axis || 0).toFixed(2)}` : `E:${Number(p.econ_axis || 0).toFixed(2)} · I:${Number(p.inst_axis || 0).toFixed(2)}`)}</td>
        <td>${p.banned ? `<span class="${pillClass({ tone: 'crit' })}">${esc(ru ? 'Запрещена' : 'Banned')}</span>` : p.is_ruling ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? 'Правящая' : 'Ruling')}</span>` : p.in_coalition ? `<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Коалиция' : 'Coalition')}</span>` : `<span class="${TW.muted}">—</span>`}</td>
        <td>
          <div class="${TW.actionRow}">
            ${!p.banned && age >= 18 ? `<button class="${btnClass()}" data-pow-cmd="contest_primary" data-pow-pid="${esc(p.id)}" type="button">${esc(ru ? 'Праймериз' : 'Primary')}</button>` : `<span class="${TW.muted}">—</span>`}
          </div>
        </td>
      </tr>`).join('');

    const rows = items.map((r) => {
      const cmdName = r.track_mode === 'appointment' ? 'apply_civic_appointment' : 'declare_candidacy';
      const btnLbl = r.track_mode === 'appointment' ? (ru ? 'Заявка' : 'Apply') : (ru ? 'Кампания' : 'Campaign');
      return `
      <tr>
        <td class="${TW.bold}">${esc(r.role_badge || ('R' + String(r.rung)))}</td>
        <td>${esc(r.title)}</td>
        <td class="${TW.num}">${esc(r.salary_text || '—')}</td>
        <td><span class="${pillClass({ tone: r.eligible ? 'pos' : '' })}">${esc(stripTUIBrackets(r.status || (r.eligible ? (ru ? 'Доступно' : 'Eligible') : (ru ? 'Закрыто' : 'Locked'))))}</span></td>
        <td>${r.eligible ? `<button class="${btnClass()}" data-pow-cmd="${esc(cmdName)}" data-pow-rung="${esc(String(r.rung))}" data-pow-role="${esc(r.role || '')}" data-pow-port="${esc(r.portfolio || '')}" type="button">${esc(btnLbl)}</button>` : '—'}</td>
      </tr>`;
    }).join('');

    const budgetRec = (budget || null) as Record<string, unknown> | null;
    const fiscalBalPct = budgetRec && budgetRec.fiscal_balance_pct !== undefined ? Number(budgetRec.fiscal_balance_pct) : null;
    const billHTML = card({
      id: 'civic-parliament-panel',
      title: esc(ru ? 'Парламент, законопроекты, лоббизм и госбюджет' : 'Parliament, Legislation, Lobbying & National Budget'),
      badgeHtml: `<div class="${TW.chipRow}">
        <span class="${pillClass()}">${esc(ru ? `Долг/ВВП ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%` : `Debt/GDP ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%`)}${m.sovereign_rating ? ` · ${esc(m.sovereign_rating)}` : ''}</span>
        ${m.corruption_index !== undefined ? `<span class="${pillClass({ tone: Number(m.corruption_index) >= 60 ? 'warn' : '' })}">${esc(ru ? 'Коррупция' : 'Corruption')} ${Math.round(Number(m.corruption_index || 0))}/100</span>` : ''}
        ${fiscalBalPct !== null ? `<span class="${pillClass({ tone: fiscalBalPct >= 0 ? 'pos' : 'neg' })}">${esc(ru ? 'Баланс бюджета' : 'Fiscal Balance')} ${fiscalBalPct >= 0 ? '+' : ''}${fiscalBalPct.toFixed(1)}%</span>` : ''}
      </div>`,
      bodyHtml: `
        ${bill ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(bill.policy_label)} · <strong>${esc(bill.stage_label)}</strong> · ${Number(bill.support_pct || 0).toFixed(1)}%</div>` : ''}
        ${age >= 18 ? `<div class="${TW.actionRow}">
          ${(m.campaign_active || inOffice) ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="campaign_action" type="button">${esc(ru ? 'Действие кампании…' : 'Campaign Action…')}</button>` : ''}
          ${inOffice ? `<button class="${btnClass()}" data-pow-cmd="enact_civic_policy" type="button">${esc(ru ? 'Принять указ / меру…' : 'Enact Civic Policy…')}</button>` : ''}
          ${(m.campaign_active || inOffice) ? `<button class="${btnClass()}" data-pow-cmd="accept_illicit_campaign_funds" type="button">${esc(ru ? 'Теневое финансирование' : 'Illicit Campaign Funds')}</button>` : ''}
          ${(!bill || bill.stage === 'passed' || bill.stage === 'overridden' || bill.stage === 'failed') ? `<button class="${btnClass()}" data-pow-cmd="draft_legislation" data-pow-pol="education_funding" type="button">${esc(ru ? 'Внести законопроект' : 'Draft Bill')}</button>` : ''}
          ${bill && bill.can_amend ? `<button class="${btnClass()}" data-pow-cmd="negotiate_amendment" data-pow-tactic="bipartisan_compromise" type="button">${esc(ru ? 'Поправка +8.5%' : 'Amend +8.5%')}</button>` : ''}
          ${bill && bill.can_vote_floor ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="negotiate_amendment" data-pow-tactic="call_floor_vote" type="button">${esc(ru ? 'Голосование' : 'Floor Vote')}</button>` : ''}
          ${bill && bill.can_sign_veto ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="veto_legislation" data-pow-act="sign" type="button">${esc(ru ? 'Подписать закон' : 'Sign Law')}</button><button class="${btnClass()}" data-pow-cmd="veto_legislation" data-pow-act="veto" type="button">${esc(ru ? 'Вето' : 'Veto')}</button>` : ''}
          ${bill && bill.can_override ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="veto_legislation" data-pow-act="override_veto" type="button">${esc(ru ? 'Преодолеть вето 2/3' : 'Override Veto 2/3')}</button>` : ''}
          ${budget && budget.can_enact ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="set_national_budget" type="button">${esc(ru ? 'Утвердить бюджет' : 'Enact National Budget')}</button>` : ''}
          <button class="${btnClass()}" data-pow-cmd="lobby_policy" data-pow-target="tax_relief" type="button">${esc(ru ? 'Лоббировать политику…' : 'Lobby Policy…')}</button>
          ${inOffice ? `<button class="${btnClass({ variant: 'danger' })}" data-pow-cmd="resign_civic_office" type="button">${esc(ru ? 'Уйти в отставку' : 'Resign Office')}</button>` : ''}
        </div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Участие в выборах и политике открывается с 18 лет.' : 'Voting and political office unlock at age 18.')}</div>`}`,
    });

    const postHTML = postOffice && postOffice.eligible
      ? card({
        id: 'civic-post-office-panel',
        bodyHtml: `
        <div class="${TW.sectionTitle}">${esc(ru ? 'Экс-лидер и общественное наследие' : 'Post-Presidency & Elder Statesperson')}</div>
        ${kpiStrip([
          kpi({ label: ru ? 'Высший пост' : 'Peak Office', value: postOffice.peak_office_text || '—', tone: TW.accent, isText: true }),
          kpi({ label: ru ? 'Пенсия' : 'Ex-Leader Pension', value: postOffice.monthly_pension_text || '—', tone: 'pos' }),
          kpi({ label: ru ? 'Дипмиссии' : 'Envoy Missions', value: String(postOffice.envoy_missions_completed ?? 0) }),
        ])}
        <div class="${TW.actionRow}">
          ${postOffice.can_publish_memoir ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="publish_political_memoir" type="button">${esc(ru ? 'Опубликовать мемуары' : 'Publish Memoir')}</button>` : ''}
          ${postOffice.can_establish_foundation ? `<button class="${btnClass()}" data-pow-cmd="establish_presidential_foundation" type="button">${esc(ru ? 'Президентский фонд' : 'Presidential Foundation')}</button>` : ''}
          ${postOffice.can_accept_envoy ? `<button class="${btnClass()}" data-pow-cmd="accept_envoy_mission" type="button">${esc(ru ? 'Миссия спецпосланника' : 'Envoy Mission')}</button>` : ''}
        </div>`,
      })
      : '';

    wrap.innerHTML = `
      ${card({
        id: 'civic-citizen-view',
        title: `${icon('scale', TW.icoXs)} ${esc(ru ? 'Гражданский обзор · Политический климат' : 'Citizen View · Political Climate')}`,
        badgeHtml: `<span class="${pillClass()}">${esc(m.civic_track || '—')}${m.sovereign_rating ? ` · ${esc(m.sovereign_rating)}` : ''}</span>`,
        bodyHtml: `
        ${kpiStrip([
          kpi({ label: ru ? 'Ваш статус' : 'Standing', value: m.title || (ru ? 'Гражданин' : 'Private Citizen'), tone: TW.accent, isText: true }),
          showApproval
            ? kpi({ label: ru ? 'Одобрение' : 'Approval', value: `${Math.round(approval)}%`, tone: approval >= 50 ? 'pos' : 'warn' })
            : `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Следующие выборы' : 'Next Election')}</div><div class="max-w-full min-w-0 kpi-val kpi-val-text">${esc(nextElectionText)}</div></div>`,
          kpi({ label: ru ? 'Верховенство права' : 'Rule of Law', value: `${Math.round(Number(m.rule_of_law || 0))}/100` }),
          kpi({ label: ru ? 'Долг / ВВП' : 'Debt / GDP', value: `${Math.round(Number(m.debt_to_gdp || 0) * 100)}%` }),
        ], { cols: 4 })}
        ${coalitionBarHTML}
        ${age >= 18 ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
          ${canVoteNow
            ? `<button id="btn-open-election-ballot" class="${btnClass({ variant: 'primary' })}" data-pow-cmd="cast_election_vote" type="button">${esc(ru ? 'Голосовать на выборах' : 'Cast Citizen Ballot')}</button>`
            : `<span class="${pillClass()}">${esc(ru ? `Выборы: ${nextElectionText}` : `Next Ballot: ${nextElectionText}`)}</span>`}
          <button id="btn-toggle-politics-career" class="${btnClass()}" type="button"${isDetainedOrIncarcerated && !inOffice ? ` disabled title="${esc(ru ? 'Недоступно под стражей или в заключении' : 'Unavailable while detained or incarcerated')}"` : ''}>${esc(careerOpen ? (ru ? 'Скрыть политическую карьеру' : 'Hide Political Career') : (ru ? 'Начать политическую карьеру' : 'Enter Political Career'))}</button>
        </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${esc(ru ? 'Голосование и политическая карьера доступны с 18 лет.' : 'Voting and public office unlock at age 18.')}</div>`}`,
      })}
      ${civilCourtHTML}
      <div id="politics-career-drawer" class="panel-body-stack${careerOpen ? '' : ' hidden'}">
        ${card({
          title: esc(ru ? 'Политическая карьера · Партии и должности (уровни 1–5)' : 'Political Career · Parties & Office Ladder R1–R5'),
          actionsHtml: `
            <div class="${TW.actionRow}">
              ${m.can_found_party ? `<button class="${btnClass()}" data-pow-cmd="found_political_party" type="button">${esc(ru ? 'Основать партию' : 'Found Political Party')}</button>` : ''}
              ${m.is_party_leader ? `<button class="${btnClass()}" data-pow-cmd="set_party_platform" type="button">${esc(ru ? 'Платформа партии…' : 'Set Party Platform…')}</button>` : ''}
              ${m.is_party_leader ? `<button class="${btnClass()}" data-pow-cmd="recruit_party_candidate" type="button">${esc(ru ? 'Привлечь кандидата' : 'Recruit Candidate')}</button>` : ''}
              ${rivals.length > 0 ? `<span class="${pillClass({ tone: 'warn' })}">${esc(ru ? `Соперники: ${rivals.length}` : `Rivals: ${rivals.length}`)}</span>` : ''}
            </div>`,
          bodyHtml: `
          ${dataTable({
            id: 'civic-parties-table',
            columns: [
              { label: ru ? 'Партия' : 'Party' },
              { label: ru ? 'Места' : 'Seats', num: true },
              { label: ru ? 'Рейтинг' : 'Approval', num: true },
              { label: ru ? 'Оси' : 'Axes', num: true },
              { label: ru ? 'Статус' : 'Status' },
              { label: ru ? 'Действие' : 'Action' },
            ],
            rowsHtml: partyRows,
            emptyHtml: `<div id="civic-parties-table">${emptyState({ iconId: 'i-scale', title: ru ? 'Нет активных партий' : 'No Active Parties', description: ru ? 'В текущей юрисдикции не зарегистрировано парламентских партий.' : 'No active parliamentary parties in this jurisdiction.' })}</div>`,
          })}
          <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Конституционная лестница должностей · уровни 1–5' : 'Constitutional Office Ladder · R1–R5')}</div>
          ${dataTable({
            id: 'civic-ladder-table',
            columns: [
              { label: ru ? 'Ранг' : 'Role' },
              { label: ru ? 'Должность' : 'Office' },
              { label: ru ? 'Оклад' : 'Stipend', num: true },
              { label: ru ? 'Статус' : 'Status' },
              { label: ru ? 'Действие' : 'Action' },
            ],
            rowsHtml: rows,
            emptyHtml: `<div id="civic-ladder-table">${emptyState({ iconId: 'i-landmark', title: ru ? 'Должности недоступны' : 'Office Ladder Unavailable', description: ru ? 'Лестница должностей недоступна в текущей юрисдикции.' : 'Civic ladder unavailable for current jurisdiction.' })}</div>`,
          })}`,
        })}
        ${billHTML}
        ${postHTML}
      </div>`;
    const toggleCareerBtn = wrap.querySelector<HTMLButtonElement>('#btn-toggle-politics-career');
    if (toggleCareerBtn) {
      toggleCareerBtn.addEventListener('click', () => {
        if (toggleCareerBtn.disabled || (isDetainedOrIncarcerated && !inOffice)) return;
        state.politicsCareerOpen = !careerOpen;
        renderPowerPanel(wrap, sub, data, onApply, extra);
      });
    }
  } else if (sub === 'items') {
    // 5C.3 Card-Based Acquisitions Catalog (UP-48) + Heirloom Toggle (UP-69) + Hide Vanity Counters & Empty Garage <16
    const owned = items.filter((r) => r.group === 'owned');
    const catalog = items.filter((r) => r.group === 'catalog');
    const acqFilter = state.acqFilter || 'all';
    const visibleCatalog = catalog.filter((r) => {
      const b = itemCategoryBucket(r.category, r.store_aisle, r.category_id);
      if (age < 16 && b === 'vehicles') return false;
      if (acqFilter === 'all') return true;
      return b === acqFilter;
    });

    const gar = extra.garage;
    const gm = (gar && gar.meta) || {};
    const gVehs = (gar && gar.items) || [];
    let garageHTML = '';
    // UP-48: Hide Garage completely when <16 or empty!
    if (gar && age >= 16 && gVehs.length > 0) {
      const garRows = gVehs.map((v) => {
        const tradeTarget = v.item_id === 'commuter_car' ? 'ev_crossover' : 'commuter_car';
        return `
        <tr>
          <td class="${TW.bold}">${esc(v.name)}</td>
          <td>${esc(v.kind_label || humanizeEnum(v.kind))}</td>
          <td class="${TW.num}">${Math.round(v.condition || 0)}%</td>
          <td class="${TW.num}">T${v.tuning_tier || 0}</td>
          <td class="${cx(TW.num, TW.pos)}">${esc(formatMoney(v.trade_in_credit))}</td>
          <td class="${TW.num}">${v.wins || 0}/${v.races_entered || 0}</td>
          <td>
            <div class="${TW.actionRow}">
              ${v.can_maintain ? `<button class="${btnClass()}" data-pow-cmd="maintain_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'ТО' : 'Maintain')}</button>` : ''}
              ${v.can_tune ? `<button class="${btnClass()}" data-pow-cmd="tune_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Тюнинг' : 'Tune')}</button>` : ''}
              ${v.can_circuit_race ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="enter_circuit_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Трек' : 'Circuit')}</button>` : ''}
              <button class="${btnClass()}" data-pow-cmd="trade_in_vehicle" data-pow-vid="${esc(v.id)}" data-pow-target="${esc(tradeTarget)}" type="button">${esc(ru ? 'Трейд-ин' : 'Trade-In')}</button>
            </div>
          </td>
        </tr>`;
      }).join('');
      garageHTML = card({
        id: 'garage-motorsport-panel',
        title: `${icon('car', TW.icoXs)} ${esc(ru ? 'Гараж и автоспорт' : 'Garage & Motorsport')}`,
        badgeHtml: `<span class="${pillClass()}">${esc(resolveCountryLabel(gm.country_iso3))} · ${esc(String(gm.vehicle_count ?? gVehs.length))}/${esc(String(gm.max_vehicles ?? 24))}</span>`,
        bodyHtml: dataTable({
          columns: [
            { label: ru ? 'Транспорт' : 'Vehicle' },
            { label: ru ? 'Класс' : 'Kind' },
            { label: ru ? 'Сост.' : 'Cond', num: true },
            { label: ru ? 'Тюнинг' : 'Tune', num: true },
            { label: ru ? 'Трейд-ин 65%' : 'Trade-In 65%', num: true },
            { label: ru ? 'Поб / Гон' : 'W / R', num: true },
            { label: ru ? 'Действия' : 'Actions' },
          ],
          rowsHtml: garRows,
        }),
      });
    }

    const locItemCat = (cat: string | undefined): string => {
      if (!ru) return humanizeEnum(cat);
      const map: Record<string, string> = {
        vehicle: 'Транспорт', vehicles: 'Транспорт', transport: 'Транспорт',
        tech: 'Техника', electronics: 'Техника', gear: 'Техника',
        home: 'Дом', household: 'Дом', furniture: 'Дом',
        youth: 'Досуг и юность', hobby: 'Хобби', leisure: 'Досуг', sport: 'Спорт',
        luxury: 'Люкс', collectible: 'Коллекция', art: 'Искусство', watch: 'Часы', jewelry: 'Украшения',
        education: 'Образование', health: 'Здоровье', music: 'Музыка', instrument: 'Инструмент',
      };
      return map[String(cat || '').toLowerCase()] || humanizeEnum(cat);
    };

    const ownedCardsHTML = owned.length ? `
      <div class="card">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Личное имущество и семейные реликвии' : 'Owned Personal Items & Heirlooms')}</div>
        <div class="${TW.acqCardGrid}">
          ${owned.map((r) => `
            <div class="${cx(TW.subCard, TW.acqCard, Boolean(r.is_heirloom) && TW.selectedCard)}">
              <div class="${TW.kvRow}">
                <strong>${icon(itemCategoryIcon(r.category, r.store_aisle, r.category_id), TW.icoXs)} ${esc(r.name)}</strong>
                ${r.is_heirloom ? `<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Реликвия' : 'Heirloom')}</span>` : `<span class="${pillClass()}">${esc(r.category_label || locItemCat(r.category))}</span>`}
              </div>
              <div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Перепродажа' : 'Resale')}: <strong class="${TW.pos}">${esc(formatMoney(r.resale))}</strong>${r.upkeep ? ` · ${esc(r.upkeep)}` : ''}</div>
              <div class="${TW.actionRow}">
                <button class="${btnClass()}" data-pow-cmd="designate_heirloom" data-pow-eid="${esc(r.entity_id)}" data-pow-heirloom="${r.is_heirloom ? '0' : '1'}" type="button">${esc(r.is_heirloom ? (ru ? 'Снять статус' : 'Unmark Heirloom') : (ru ? 'Сделать реликвией' : 'Mark Heirloom'))}</button>
                <button class="${btnClass()}" data-pow-cmd="sell_item" data-pow-eid="${esc(r.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button>
              </div>
            </div>`).join('')}
        </div>
      </div>` : '';

    const catFilters = [
      { key: 'all', label: ru ? 'Все' : 'All' },
      ...(age >= 16 ? [{ key: 'vehicles', label: ru ? 'Транспорт' : 'Vehicles' }] : []),
      { key: 'tech', label: ru ? 'Техника' : 'Tech & Gear' },
      { key: 'home', label: ru ? 'Дом' : 'Home' },
      { key: 'youth', label: ru ? 'Досуг и юность' : 'Youth & Hobby' },
      { key: 'luxury', label: ru ? 'Коллекция и люкс' : 'Luxury' },
    ];

    wrap.innerHTML = `
      ${garageHTML}
      ${ownedCardsHTML}
      ${card({
        id: 'acquisitions-catalog-card',
        title: `${icon('gem', TW.icoXs)} ${esc(ru ? 'Каталог приобретений' : 'Acquisitions Catalog')}`,
        actionsHtml: segmentedControl(catFilters, acqFilter, 'data-acq-filter', { ariaLabel: ru ? 'Категории приобретений' : 'Acquisition Categories' }),
        bodyHtml: visibleCatalog.length ? `<div class="${TW.acqCardGrid}">
          ${visibleCatalog.map((r) => {
            const avail = r.available !== false;
            const lockTxt = resolveText(r.lock_reason, r.min_age && age < r.min_age ? `${r.min_age}+` : (ru ? 'Закрыто' : 'Locked'));
            const isCashLock = /недостаточно|средств|cash|funds|afford/i.test(lockTxt);
            const shortLock = isCashLock
              ? (ru ? 'Недостаточно средств' : 'Insufficient funds')
              : (r.min_age && age < r.min_age ? `${r.min_age}+` : (ru ? 'Недоступно' : 'Unavailable'));
            const upkeepMoney = (r.upkeep && typeof r.upkeep === 'object') ? r.upkeep : null;
            return `
            <div class="${cx(TW.subCard, TW.acqCard, Boolean(r.owned) && TW.selectedCard)}">
              <div class="${TW.kvRow}">
                <strong>${icon(itemCategoryIcon(r.category, r.store_aisle, r.category_id), TW.icoXs)} ${esc(r.name)}</strong>
                <span class="${pillClass()}">${esc(r.category_label || locItemCat(r.category))}</span>
              </div>
              <div class="${TW.kvRow}">
                <span class="${cx(TW.num, TW.bold)}">${esc(formatMoney(r.price))}</span>
                <span class="${cx(TW.muted, TW.smallNote)}">${esc(formatMoney(upkeepMoney))}/${esc(ru ? 'мес.' : 'mo')}</span>
              </div>
              <div class="${TW.actionRow}">
                ${r.owned
                  ? `<span class="${pillClass({ tone: 'pos' })}">${icon('check', TW.icoXs)} ${esc(ru ? 'В наличии' : 'Owned')}</span>`
                  : avail
                    ? `<button class="${btnClass()}" data-pow-cmd="buy_item" data-pow-def="${esc(r.def_id)}" type="button">${esc(ru ? 'Купить' : 'Buy')}</button>${itemCategoryBucket(r.category, r.store_aisle, r.category_id) === 'vehicles' ? `<button class="${btnClass({ compact: true })}" data-pow-cmd="buy_item_financed" data-pow-def="${esc(r.def_id)}" type="button">${esc(ru ? 'В автокредит…' : 'Auto-Loan…')}</button>` : ''}`
                    : lockedAction({ shortReason: shortLock, reason: lockTxt })}
              </div>
            </div>`;
          }).join('')}
        </div>` : emptyState({
          iconId: 'i-gem',
          title: ru ? 'Нет доступных товаров' : 'No Items Available',
          description: ru ? 'В этой категории пока нет товаров.' : 'No items in this category.',
        }),
      })}`;

    wrap.querySelectorAll<HTMLElement>('[data-acq-filter]').forEach((btn) => btn.addEventListener('click', () => {
      state.acqFilter = btn.dataset.acqFilter || 'all';
      renderPowerPanel(wrap, sub, data, onApply, extra);
    }));
  }

  const catalogVehicles = items.filter((r) => r.group === 'catalog' && itemCategoryBucket(r.category, r.store_aisle, r.category_id) === 'vehicles');
  wrap.querySelectorAll<HTMLElement>('[data-pow-cmd]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const cmd = btn.dataset.powCmd;
      if (!onApply || !cmd) return;
      const fx = getActiveDisplayCurrency();
      if (cmd === 'negotiate_nda') {
        const sid = btn.dataset.powId || '';
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-nda',
          title: ru ? 'Условия соглашения о неразглашении (NDA)' : 'Negotiate NDA Terms',
          bodyHtml: `<label class="${TW.fieldLabel}" for="nda-pay-mode"><span>${esc(ru ? 'Формат оплаты' : 'Payment Mode')}</span>
            <select id="nda-pay-mode" class="${TW.selectInput}">
              <option value="lump_sum">${esc(ru ? 'Разовая выплата' : 'Lump Sum')}</option>
              <option value="monthly_retainer">${esc(ru ? 'Ежемесячный платёж' : 'Monthly Retainer')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Подписать NDA' : 'Negotiate NDA',
          cmd: 'negotiate_nda',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#nda-pay-mode');
            return { secret_id: sid, payment_mode: (sel && sel.value) || 'lump_sum' };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { secret_id: sid, payment_mode: 'lump_sum' });
      } else if (cmd === 'cancel_covert_op') {
        onApply(cmd, { op_id: btn.dataset.powId || '' });
      } else if (cmd === 'counter_intel') {
        const mode = btn.dataset.powMode || 'sweep_leaks';
        const payload: Record<string, unknown> = { mode };
        if (btn.dataset.powId) payload.secret_id = btn.dataset.powId;
        onApply(cmd, payload);
      } else if (cmd === 'preemptive_confess') {
        onApply(cmd, { secret_id: btn.dataset.powId });
      } else if (cmd === 'hire_pi') {
        const contacts = ((state.bundle && state.bundle.contacts) || []).filter((c) => c && c.alive !== false && Number(c.entity_id) > 0);
        const canModal = typeof document !== 'undefined' && typeof globalThis.HTMLDialogElement !== 'undefined' && contacts.length > 0;
        if (canModal) {
          const dlg = ensureModalDialog('dlg-power-picker', ru ? 'Нанять частного детектива' : 'Hire Private Investigator', { sizeClass: 'modal-narrow w-(--modal-w-narrow)' });
          const body = document.getElementById('dlg-power-picker-body');
          const foot = document.getElementById('dlg-power-picker-foot');
          if (dlg && body) {
            body.innerHTML = `
              <div id="pow-pick-err" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
              <label class="${TW.fieldLabel}" for="pow-pi-target"><span>${esc(ru ? 'Объект наблюдения' : 'Target Person')}</span>
                <select id="pow-pi-target" class="${TW.selectInput}">${contacts.map((c) => `<option value="${esc(c.entity_id)}">${esc(c.full_name || `#${c.entity_id}`)}</option>`).join('')}</select>
              </label>
              <label class="${TW.fieldLabel}" for="pow-pi-tier"><span>${esc(ru ? 'Уровень расследования' : 'Investigation Tier')}</span>
                <select id="pow-pi-tier" class="${TW.selectInput}">
                  <option value="1">${esc(ru ? 'Уровень 1 · Базовая проверка' : 'Tier 1 · Standard Background')}</option>
                  <option value="2">${esc(ru ? 'Уровень 2 · Глубокое расследование' : 'Tier 2 · Deep Investigation')}</option>
                </select>
              </label>`;
            if (foot) {
              foot.classList.remove('hidden');
              foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-power-picker" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button><button id="btn-pow-pi-go" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Нанять' : 'Hire PI')}</button>`;
              const closeEl = foot.querySelector('[data-close="dlg-power-picker"]');
              if (closeEl) closeEl.addEventListener('click', () => dlg.close());
              const goBtn = foot.querySelector<HTMLButtonElement>('#btn-pow-pi-go');
              if (goBtn) {
                goBtn.addEventListener('click', () => {
                  const targetSel = body.querySelector<HTMLSelectElement>('#pow-pi-target');
                  const tierSel = body.querySelector<HTMLSelectElement>('#pow-pi-tier');
                  const target_id = Number((targetSel && targetSel.value) || 0);
                  const tier = Number((tierSel && tierSel.value) || 1);
                  submitModalCommand(dlg, onApply, 'hire_pi', { target_id, tier }, { errorEl: body.querySelector<HTMLElement>('#pow-pick-err'), submitBtn: goBtn });
                });
              }
            }
            if (!dlg.open) dlg.showModal();
            return;
          }
        }
        const target = contacts[0];
        onApply(cmd, { target_id: Number((target && target.entity_id) || 0), tier: Number(btn.dataset.powTier || 1) });
      } else if (cmd === 'corporate_espionage') {
        const mkts = ((state.fullMarkets && state.fullMarkets.length ? state.fullMarkets : (state.bundle && state.bundle.markets)) || []).filter((mk) => Number(mk.entity_id) > 0);
        const firstMkt = mkts[0];
        const targetId = Number(btn.dataset.powTargetId || (firstMkt && firstMkt.entity_id) || 0);
        const canModal = typeof document !== 'undefined' && typeof globalThis.HTMLDialogElement !== 'undefined' && mkts.length > 0 && !btn.dataset.powTargetId;
        if (canModal) {
          const dlg = ensureModalDialog('dlg-power-picker', ru ? 'Корпоративная разведка' : 'Corporate Espionage', { sizeClass: 'modal-narrow w-(--modal-w-narrow)' });
          const body = document.getElementById('dlg-power-picker-body');
          const foot = document.getElementById('dlg-power-picker-foot');
          if (dlg && body) {
            body.innerHTML = `
              <div id="pow-pick-err" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
              <label class="${TW.fieldLabel}" for="pow-esp-target"><span>${esc(ru ? 'Целевая компания' : 'Target Firm')}</span>
                <select id="pow-esp-target" class="${TW.selectInput}">${mkts.map((mk) => `<option value="${esc(mk.entity_id)}">${esc(mk.name || mk.ticker || `#${mk.entity_id}`)}</option>`).join('')}</select>
              </label>
              <label class="${TW.fieldLabel}" for="pow-esp-mode"><span>${esc(ru ? 'Тип операции' : 'Operation Mode')}</span>
                <select id="pow-esp-mode" class="${TW.selectInput}">
                  <option value="insider_tip">${esc(ru ? 'Инсайдерская наводка' : 'Insider Tip')}</option>
                  <option value="trade_secret">${esc(ru ? 'Коммерческая тайна' : 'Trade Secret')}</option>
                  <option value="competitor_dirt">${esc(ru ? 'Компромат на конкурента' : 'Competitor Dirt')}</option>
                </select>
              </label>`;
            if (foot) {
              foot.classList.remove('hidden');
              foot.innerHTML = `<button class="${btnClass()}" data-close="dlg-power-picker" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button><button id="btn-pow-esp-go" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Запустить' : 'Run Operation')}</button>`;
              const closeEl = foot.querySelector('[data-close="dlg-power-picker"]');
              if (closeEl) closeEl.addEventListener('click', () => dlg.close());
              const goBtn = foot.querySelector<HTMLButtonElement>('#btn-pow-esp-go');
              if (goBtn) {
                goBtn.addEventListener('click', () => {
                  const espSel = body.querySelector<HTMLSelectElement>('#pow-esp-target');
                  const modeSel = body.querySelector<HTMLSelectElement>('#pow-esp-mode');
                  const pickedId = Number((espSel && espSel.value) || 0);
                  submitModalCommand(dlg, onApply, 'corporate_espionage', { mode: (modeSel && modeSel.value) || btn.dataset.powMode || 'insider_tip', market_id: pickedId, target_firm_id: pickedId }, { errorEl: body.querySelector<HTMLElement>('#pow-pick-err'), submitBtn: goBtn });
                });
              }
            }
            if (!dlg.open) dlg.showModal();
            return;
          }
        }
        onApply(cmd, {
          mode: btn.dataset.powMode || 'insider_tip',
          market_id: targetId,
          target_firm_id: targetId,
        });
      } else if (cmd === 'leak_to_press') {
        onApply(cmd, { secret_id: btn.dataset.powId, anonymous: true });
      } else if (cmd === 'demand_blackmail') {
        const sid = btn.dataset.powId || '';
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-blackmail',
          title: ru ? 'Требование по компромату' : 'Demand Blackmail Leverage',
          bodyHtml: `<label class="${TW.fieldLabel}" for="bm-kind-sel"><span>${esc(ru ? 'Тип требования' : 'Demand Type')}</span>
            <select id="bm-kind-sel" class="${TW.selectInput}">
              <option value="cash">${esc(ru ? 'Деньги (выкуп)' : 'Cash Payout')}</option>
              <option value="civic_favor">${esc(ru ? 'Политическая услуга' : 'Civic Favor')}</option>
              <option value="career_leverage">${esc(ru ? 'Карьерный рычаг' : 'Career Leverage')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Выдвинуть требование' : 'Demand',
          danger: true,
          cmd: 'demand_blackmail',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#bm-kind-sel');
            return { secret_id: sid, demand_kind: (sel && sel.value) || 'cash' };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { secret_id: sid, demand_kind: 'cash' });
      } else if (cmd === 'commit_offense') {
        const ok = await confirmDialog({
          title: ru ? 'Совершить правонарушение?' : 'Commit Illicit Offense?',
          message: ru ? 'Операция несёт риск ареста, судимости, конфискации активов и тюремного срока.' : 'This operation carries arrest risk, criminal record, asset seizure, and possible incarceration.',
          confirmLabel: ru ? 'Выполнить' : 'Proceed',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply(cmd, { offense_id: btn.dataset.powId });
      } else if (cmd === 'set_prison_routine') {
        onApply(cmd, { routine: btn.dataset.powId });
      } else if (cmd === 'legal_defense') {
        const tierNum = Number(btn.dataset.powTier);
        onApply(cmd, { tier: tierNum === 2 ? 2 : 1 });
      } else if (cmd === 'appeal_wrongful_conviction') {
        const cid = String(btn.dataset.powId || '').trim();
        onApply(cmd, cid ? { conviction_id: cid } : {});
      } else if (cmd === 'join_syndicate' || cmd === 'found_syndicate_crew') {
        const defArch = btn.dataset.powArch || (cmd === 'join_syndicate' ? 'mafia_camorra' : 'cyber_syndicate');
        const archOpts: [string, string][] = [
          ['mafia_camorra', ru ? 'Мафия / Каморра' : 'Mafia / Camorra'],
          ['cartel', ru ? 'Картель' : 'Cartel'],
          ['triad_yakuza', ru ? 'Триада / Якудза' : 'Triad / Yakuza'],
          ['bratva_eurasian', ru ? 'Евразийская братва' : 'Eurasian Bratva'],
          ['cyber_syndicate', ru ? 'Кибер-синдикат' : 'Cyber Syndicate'],
          ['white_collar_ring', ru ? 'Беловоротничковый синдикат' : 'White-Collar Ring'],
        ];
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-syndicate-arch',
          title: cmd === 'join_syndicate' ? (ru ? 'Вступить в синдикат' : 'Join Syndicate') : (ru ? 'Основать группировку' : 'Found Syndicate Crew'),
          bodyHtml: `<label class="${TW.fieldLabel}" for="synd-arch-sel"><span>${esc(ru ? 'Архетип синдиката' : 'Syndicate Archetype')}</span>
            <select id="synd-arch-sel" class="${TW.selectInput}">${archOpts.map(([v, l]) => `<option value="${v}" ${v === defArch ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select></label>`,
          confirmLabel: cmd === 'join_syndicate' ? (ru ? 'Вступить' : 'Join') : (ru ? 'Основать' : 'Found Crew'),
          danger: true,
          cmd,
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#synd-arch-sel');
            return { archetype: (sel && sel.value) || defArch };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { archetype: defArch });
      } else if (cmd === 'promote_syndicate_rank' || cmd === 'syndicate_buyout_clean') {
        onApply(cmd, {});
      } else if (cmd === 'accept_witness_protection') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-witsec',
          title: ru ? 'Программа защиты свидетелей' : 'Witness Protection Program',
          bodyHtml: `<label class="${TW.schemaFieldInline}"><input id="witsec-family-chk" type="checkbox" checked> <span>${esc(ru ? 'Включить близкую семью в переезд' : 'Include Immediate Family')}</span></label>`,
          confirmLabel: ru ? 'Принять защиту' : 'Enter WITSEC',
          cmd: 'accept_witness_protection',
          buildPayload: (body) => {
            const chk = body.querySelector<HTMLInputElement>('#witsec-family-chk');
            return { include_family: Boolean(chk && chk.checked) };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { include_family: true });
      } else if (cmd === 'recruit_crew') {
        const act = btn.dataset.powAct || 'recruit';
        if (act === 'bonus' || act === 'dismiss') {
          onApply(cmd, { action: act, member_id: btn.dataset.powId || '' });
        } else {
          const opened = openLabeledFieldsModal({
            id: 'dlg-pow-crew',
            title: ru ? 'Нанять бойца в команду' : 'Recruit Syndicate Crew Member',
            bodyHtml: `<label class="${TW.fieldLabel}" for="crew-role-sel"><span>${esc(ru ? 'Роль' : 'Role')}</span>
              <select id="crew-role-sel" class="${TW.selectInput}">
                <option value="enforcer">${esc(ru ? 'Силовик (Enforcer)' : 'Enforcer')}</option>
                <option value="smuggler">${esc(ru ? 'Контрабандист (Smuggler)' : 'Smuggler')}</option>
                <option value="hacker">${esc(ru ? 'Хакер (Hacker)' : 'Hacker')}</option>
                <option value="accountant">${esc(ru ? 'Бухгалтер (Accountant)' : 'Accountant')}</option>
              </select></label>`,
            confirmLabel: ru ? 'Нанять' : 'Recruit',
            cmd: 'recruit_crew',
            buildPayload: (body) => {
              const sel = body.querySelector<HTMLSelectElement>('#crew-role-sel');
              return { action: 'recruit', role: (sel && sel.value) || 'enforcer' };
            },
            onApply,
          });
          if (!opened) onApply(cmd, { action: 'recruit', role: 'enforcer' });
        }
      } else if (cmd === 'bribe_official') {
        if (btn.dataset.powRole) {
          onApply(cmd, { role: btn.dataset.powRole, cancel: btn.dataset.powCancel === '1' });
        } else {
          const opened = openLabeledFieldsModal({
            id: 'dlg-pow-bribe',
            title: ru ? 'Подкупить должностное лицо' : 'Bribe Official',
            bodyHtml: `<label class="${TW.fieldLabel}" for="bribe-role-sel"><span>${esc(ru ? 'Должность' : 'Official Role')}</span>
              <select id="bribe-role-sel" class="${TW.selectInput}">
                <option value="police_chief">${esc(ru ? 'Начальник полиции' : 'Police Chief')}</option>
                <option value="prosecutor_judge">${esc(ru ? 'Прокурор / Судья' : 'Prosecutor / Judge')}</option>
                <option value="customs_port">${esc(ru ? 'Таможня / Порт' : 'Customs & Port')}</option>
                <option value="civic_politician">${esc(ru ? 'Чиновник / Политик' : 'Civic Politician')}</option>
              </select></label>`,
            confirmLabel: ru ? 'Установить связь' : 'Establish Bribe',
            danger: true,
            cmd: 'bribe_official',
            buildPayload: (body) => {
              const sel = body.querySelector<HTMLSelectElement>('#bribe-role-sel');
              return { role: (sel && sel.value) || 'police_chief', cancel: false };
            },
            onApply,
          });
          if (!opened) onApply(cmd, { role: 'police_chief', cancel: false });
        }
      } else if (cmd === 'manage_syndicate_racket') {
        if (btn.dataset.powStop !== undefined) {
          onApply(cmd, { racket_id: btn.dataset.powId || 'protection_extortion', stop: btn.dataset.powStop === '1' });
        } else {
          const defRacket = btn.dataset.powId || 'protection_extortion';
          const racketOpts: [string, string][] = [
            ['protection_extortion', ru ? 'Крышевание и охрана' : 'Protection & Extortion'],
            ['smuggling_corridor', ru ? 'Контрабандный коридор' : 'Smuggling Corridor'],
            ['bid_rigging_waste', ru ? 'Сговор на торгах' : 'Bid Rigging & Waste'],
            ['cyber_fraud_ops', ru ? 'Кибермошенничество' : 'Cyber Fraud Ops'],
            ['illicit_finance_skim', ru ? 'Теневые финоперации' : 'Illicit Finance Skim'],
          ];
          const opened = openLabeledFieldsModal({
            id: 'dlg-pow-racket',
            title: ru ? 'Управление рэкетом' : 'Manage Syndicate Racket',
            bodyHtml: `
              <label class="${TW.fieldLabel}" for="racket-id-sel"><span>${esc(ru ? 'Направление рэкета' : 'Racket')}</span>
                <select id="racket-id-sel" class="${TW.selectInput}">${racketOpts.map(([v, l]) => `<option value="${v}" ${v === defRacket ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select>
              </label>
              <label class="${TW.schemaFieldInline}"><input id="racket-stop-chk" type="checkbox"> <span>${esc(ru ? 'Остановить выбранный рэкет' : 'Stop Selected Racket')}</span></label>`,
            confirmLabel: ru ? 'Применить' : 'Apply',
            cmd: 'manage_syndicate_racket',
            buildPayload: (body) => {
              const sel = body.querySelector<HTMLSelectElement>('#racket-id-sel');
              const stp = body.querySelector<HTMLInputElement>('#racket-stop-chk');
              return { racket_id: (sel && sel.value) || defRacket, stop: Boolean(stp && stp.checked) };
            },
            onApply,
          });
          if (!opened) onApply(cmd, { racket_id: defRacket, stop: false });
        }
      } else if (cmd === 'launder_proceeds') {
        const mode = btn.dataset.powMode || 'business_front';
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Легализация доходов' : 'Launder Proceeds',
          currency: fx.code,
          defaultMajor: 10000,
          minMajor: 1000,
          stepMajor: 1000,
          presets: [5000, 10000, 50000, 250000],
          confirmLabel: ru ? 'Легализовать' : 'Launder',
          buildPayload: (maj) => ({ mode, amount_usd: displayMajorToNativeMinor(maj, fx.displayPerReserveFx) }),
          onPreview: (payload) => rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type: 'launder_proceeds', payload }),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'launder_proceeds', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
          },
          lang: state.lang,
        });
        if (!opened) onApply(cmd, { mode, amount_usd: 1000000 });
      } else if (cmd === 'expunge_record') {
        const cid = String(btn.dataset.powId || '').trim();
        onApply(cmd, cid ? { conviction_id: cid } : {});
      } else if (cmd === 'file_civil_lawsuit') {
        onApply(cmd, { kind: btn.dataset.powKind || 'wrongful_termination', retain_counsel: true });
      } else if (cmd === 'settle_civil_lawsuit') {
        onApply(cmd, { case_id: btn.dataset.powId || '' });
      } else if (cmd === 'lobby_policy') {
        const defTarget = btn.dataset.powTarget || 'tax_relief';
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Лоббирование политики' : 'Lobby Policy',
          currency: fx.code,
          defaultMajor: 5000,
          minMajor: 500,
          stepMajor: 1000,
          presets: [2500, 5000, 25000, 100000],
          extraFieldsHtml: `<label class="${TW.fieldLabel}" for="lobby-target-sel"><span>${esc(ru ? 'Цель лоббирования' : 'Policy Target')}</span>
            <select id="lobby-target-sel" class="${TW.selectInput}">
              <option value="tax_relief" ${defTarget === 'tax_relief' ? 'selected' : ''}>${esc(ru ? 'Снижение налогов' : 'Tax Relief')}</option>
              <option value="ease_controls" ${defTarget === 'ease_controls' ? 'selected' : ''}>${esc(ru ? 'Смягчение контроля капитала' : 'Ease Capital Controls')}</option>
              <option value="pro_market_tilt" ${defTarget === 'pro_market_tilt' ? 'selected' : ''}>${esc(ru ? 'Поддержка бизнеса и рынков' : 'Pro-Market Tilt')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Направить бюджет' : 'Submit Lobbying',
          buildPayload: (maj, _minor, bodyEl) => {
            const tSel = bodyEl.querySelector<HTMLSelectElement>('#lobby-target-sel');
            return { target: (tSel && tSel.value) || defTarget, budget_local: displayMajorToNativeMinor(maj, fx.displayPerLocalFx) };
          },
          onPreview: (payload) => rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type: 'lobby_policy', payload }),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'lobby_policy', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
          },
          lang: state.lang,
        });
        if (!opened) onApply(cmd, { target: defTarget, budget_local: 500000 });
      } else if (cmd === 'campaign_action') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-campaign',
          title: ru ? 'Действие избирательной кампании' : 'Campaign Action',
          bodyHtml: `<label class="${TW.fieldLabel}" for="camp-act-sel"><span>${esc(ru ? 'Мероприятие' : 'Campaign Event')}</span>
            <select id="camp-act-sel" class="${TW.selectInput}">
              <option value="town_hall">${esc(ru ? 'Встреча с избирателями' : 'Town Hall')}</option>
              <option value="media_blitz">${esc(ru ? 'Медиа-кампания' : 'Media Blitz')}</option>
              <option value="fundraise">${esc(ru ? 'Сбор средств' : 'Fundraise')}</option>
              <option value="policy_brief">${esc(ru ? 'Программный брифинг' : 'Policy Brief')}</option>
              <option value="patronage_networking">${esc(ru ? 'Нетворкинг с элитами' : 'Patronage Networking')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Провести' : 'Execute',
          cmd: 'campaign_action',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#camp-act-sel');
            return { kind: (sel && sel.value) || 'town_hall' };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { kind: 'town_hall' });
      } else if (cmd === 'enact_civic_policy' || cmd === 'draft_legislation') {
        const defPol = btn.dataset.powPol || 'education_funding';
        const polOpts: [string, string][] = [
          ['education_funding', ru ? 'Финансирование образования' : 'Education Funding'],
          ['healthcare_subsidy', ru ? 'Субсидии здравоохранению' : 'Healthcare Subsidy'],
          ['tax_cut', ru ? 'Снижение налогов' : 'Tax Cut'],
          ['tax_hike', ru ? 'Повышение налогов' : 'Tax Hike'],
          ['local_policing', ru ? 'Муниципальная безопасность' : 'Local Policing'],
          ['local_cost_relief', ru ? 'Снижение стоимости жизни' : 'Local Cost Relief'],
          ['anti_corruption_taskforce', ru ? 'Антикоррупционный комитет' : 'Anti-Corruption Taskforce'],
          ['ease_controls', ru ? 'Смягчение контроля капитала' : 'Ease Capital Controls'],
          ['regional_infra', ru ? 'Региональная инфраструктура' : 'Regional Infrastructure'],
          ['national_infra_bill', ru ? 'Национальный инфраструктурный акт' : 'National Infrastructure Bill'],
        ];
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-policy',
          title: cmd === 'draft_legislation' ? (ru ? 'Внести законопроект' : 'Draft Legislation') : (ru ? 'Принять государственную меру' : 'Enact Civic Policy'),
          bodyHtml: `<label class="${TW.fieldLabel}" for="civic-pol-sel"><span>${esc(ru ? 'Инициатива' : 'Policy Initiative')}</span>
            <select id="civic-pol-sel" class="${TW.selectInput}">${polOpts.map(([v, l]) => `<option value="${v}" ${v === defPol ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select></label>`,
          confirmLabel: cmd === 'draft_legislation' ? (ru ? 'Внести законопроект' : 'Draft Bill') : (ru ? 'Принять' : 'Enact'),
          cmd,
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#civic-pol-sel');
            return { policy_id: (sel && sel.value) || defPol };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { policy_id: defPol });
      } else if (cmd === 'accept_illicit_campaign_funds') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-illicit-funds',
          title: ru ? 'Теневое финансирование кампании' : 'Accept Illicit Campaign Funds',
          bodyHtml: `<label class="${TW.schemaFieldInline}"><input id="illicit-kickback-chk" type="checkbox"> <span>${esc(ru ? 'Личный откат (выше риск расследования)' : 'Direct Personal Kickback (higher scandal risk)')}</span></label>`,
          confirmLabel: ru ? 'Принять средства' : 'Accept Funds',
          danger: true,
          cmd: 'accept_illicit_campaign_funds',
          buildPayload: (body) => {
            const chk = body.querySelector<HTMLInputElement>('#illicit-kickback-chk');
            return { direct_kickback: Boolean(chk && chk.checked) };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { direct_kickback: false });
      } else if (cmd === 'resign_civic_office') {
        const ok = await confirmDialog({
          title: ru ? 'Уйти в отставку с поста?' : 'Resign Civic Office?',
          message: ru ? 'Вы досрочно сложите полномочия и завершите текущий срок на государственной должности.' : 'You will step down from public office immediately.',
          confirmLabel: ru ? 'Уйти в отставку' : 'Resign Office',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply(cmd, {});
      } else if (cmd === 'declare_candidacy') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'apply_civic_appointment') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'cast_election_vote') {
        openElectionBallotModal((m && m.parties) || [], onApply);
      } else if (cmd === 'contest_primary') {
        onApply(cmd, { party_id: btn.dataset.powPid || '', target_rung: 3 });
      } else if (cmd === 'found_political_party' || cmd === 'set_party_platform') {
        const isFound = cmd === 'found_political_party';
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-party',
          title: isFound ? (ru ? 'Основать политическую партию' : 'Found Political Party') : (ru ? 'Платформа партии' : 'Set Party Platform'),
          bodyHtml: `
            ${isFound ? `<label class="${TW.fieldLabel}" for="party-name-inp"><span>${esc(ru ? 'Название партии' : 'Party Name')}</span>
              <input id="party-name-inp" class="${TW.textInput}" type="text" maxlength="60" value="${esc(ru ? 'Движение гражданского обновления' : 'Civic Renewal Movement')}"></label>` : ''}
            <label class="${TW.fieldLabel}" for="party-econ-rng"><span>${esc(ru ? 'Экономическая ось (-1.0..+1.0)' : 'Economic Axis (-1.0..+1.0)')}: <strong id="party-econ-val">0.15</strong></span>
              <input id="party-econ-rng" class="w-full" type="range" min="-1" max="1" step="0.05" value="0.15">
            </label>
            <label class="${TW.fieldLabel}" for="party-inst-rng"><span>${esc(ru ? 'Институциональная ось (-1.0..+1.0)' : 'Institutional Axis (-1.0..+1.0)')}: <strong id="party-inst-val">0.65</strong></span>
              <input id="party-inst-rng" class="w-full" type="range" min="-1" max="1" step="0.05" value="0.65">
            </label>`,
          confirmLabel: isFound ? (ru ? 'Основать партию' : 'Found Party') : (ru ? 'Обновить платформу' : 'Update Platform'),
          onBind: (body) => {
            const eR = body.querySelector<HTMLInputElement>('#party-econ-rng');
            const iR = body.querySelector<HTMLInputElement>('#party-inst-rng');
            const eV = body.querySelector('#party-econ-val');
            const iV = body.querySelector('#party-inst-val');
            if (eR && eV) eR.addEventListener('input', () => { eV.textContent = Number(eR.value || 0).toFixed(2); });
            if (iR && iV) iR.addEventListener('input', () => { iV.textContent = Number(iR.value || 0).toFixed(2); });
          },
          cmd,
          buildPayload: (body) => {
            const nInp = body.querySelector<HTMLInputElement>('#party-name-inp');
            const eR = body.querySelector<HTMLInputElement>('#party-econ-rng');
            const iR = body.querySelector<HTMLInputElement>('#party-inst-rng');
            const econ_axis = Number((eR && eR.value) || 0.15);
            const inst_axis = Number((iR && iR.value) || 0.65);
            if (isFound) {
              return { name: ((nInp && nInp.value) || '').trim() || (ru ? 'Движение гражданского обновления' : 'Civic Renewal Movement'), econ_axis, inst_axis };
            }
            const payload: Record<string, unknown> = { econ_axis, inst_axis };
            if (m.party_id) payload.party_id = m.party_id;
            return payload;
          },
          onApply,
        });
        if (!opened) {
          if (isFound) onApply(cmd, { name: ru ? 'Движение гражданского обновления' : 'Civic Renewal Movement', econ_axis: 0.15, inst_axis: 0.65 });
          else onApply(cmd, { party_id: m.party_id || '', econ_axis: 0.15, inst_axis: 0.65 });
        }
      } else if (cmd === 'recruit_party_candidate') {
        onApply(cmd, {});
      } else if (cmd === 'negotiate_amendment') {
        const defTactic = btn.dataset.powTactic || 'bipartisan_compromise';
        if (defTactic === 'call_floor_vote') {
          onApply(cmd, { tactic: 'call_floor_vote', finalize_vote: true });
        } else {
          const opened = openLabeledFieldsModal({
            id: 'dlg-pow-amend',
            title: ru ? 'Переговоры по поправкам' : 'Negotiate Bill Amendment',
            bodyHtml: `<label class="${TW.fieldLabel}" for="amend-tactic-sel"><span>${esc(ru ? 'Тактика переговоров' : 'Negotiation Tactic')}</span>
              <select id="amend-tactic-sel" class="${TW.selectInput}">
                <option value="bipartisan_compromise">${esc(ru ? 'Двухпартийный компромисс' : 'Bipartisan Compromise')}</option>
                <option value="fiscal_concession">${esc(ru ? 'Бюджетная уступка' : 'Fiscal Concession')}</option>
                <option value="union_backing">${esc(ru ? 'Поддержка профсоюзов' : 'Union Backing')}</option>
                <option value="party_whip">${esc(ru ? 'Партийная дисциплина' : 'Party Whip')}</option>
                <option value="call_floor_vote">${esc(ru ? 'Вынести на голосование' : 'Call Floor Vote')}</option>
              </select></label>`,
            confirmLabel: ru ? 'Применить тактику' : 'Execute Tactic',
            cmd: 'negotiate_amendment',
            buildPayload: (body) => {
              const sel = body.querySelector<HTMLSelectElement>('#amend-tactic-sel');
              const tactic = (sel && sel.value) || defTactic;
              return { tactic, finalize_vote: tactic === 'call_floor_vote' };
            },
            onApply,
          });
          if (!opened) onApply(cmd, { tactic: defTactic, finalize_vote: false });
        }
      } else if (cmd === 'veto_legislation') {
        onApply(cmd, { action: btn.dataset.powAct || 'sign' });
      } else if (cmd === 'set_national_budget') {
        const presets: Record<string, { tax: number; hc: number; edu: number; wel: number; def: number; inf: number }> = {
          balanced: { tax: 0.24, hc: 0.22, edu: 0.20, wel: 0.26, def: 0.14, inf: 0.18 },
          growth: { tax: 0.19, hc: 0.18, edu: 0.24, wel: 0.18, def: 0.14, inf: 0.26 },
          welfare: { tax: 0.31, hc: 0.28, edu: 0.22, wel: 0.30, def: 0.08, inf: 0.12 },
        };
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-budget',
          title: ru ? 'Утверждение национального бюджета' : 'Enact National Budget',
          bodyHtml: `
            <label class="${TW.fieldLabel}" for="budg-preset-sel"><span>${esc(ru ? 'Профиль расходов' : 'Spending Preset')}</span>
              <select id="budg-preset-sel" class="${TW.selectInput}">
                <option value="balanced">${esc(ru ? 'Сбалансированный' : 'Balanced')}</option>
                <option value="growth">${esc(ru ? 'Рост и инфраструктура' : 'Growth & Infrastructure')}</option>
                <option value="welfare">${esc(ru ? 'Социальное государство' : 'Welfare & Healthcare')}</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="budg-tax-rng"><span>${esc(ru ? 'Налоговая ставка' : 'Tax Rate')}: <strong id="budg-tax-val">24%</strong></span>
              <input id="budg-tax-rng" class="w-full" type="range" min="0.12" max="0.45" step="0.01" value="0.24">
            </label>`,
          confirmLabel: ru ? 'Утвердить бюджет' : 'Enact Budget',
          onBind: (body) => {
            const pSel = body.querySelector<HTMLSelectElement>('#budg-preset-sel');
            const tRng = body.querySelector<HTMLInputElement>('#budg-tax-rng');
            const tVal = body.querySelector('#budg-tax-val');
            if (pSel && tRng && tVal) {
              pSel.addEventListener('change', () => {
                const pr = presets[pSel.value] || presets.balanced;
                tRng.value = String(pr.tax);
                tVal.textContent = `${Math.round(pr.tax * 100)}%`;
              });
              tRng.addEventListener('input', () => { tVal.textContent = `${Math.round(Number(tRng.value || 0.24) * 100)}%`; });
            }
          },
          cmd: 'set_national_budget',
          buildPayload: (body) => {
            const pSel = body.querySelector<HTMLSelectElement>('#budg-preset-sel');
            const tRng = body.querySelector<HTMLInputElement>('#budg-tax-rng');
            const pr = presets[(pSel && pSel.value) || 'balanced'] || presets.balanced;
            return {
              tax_rate_pct: Number((tRng && tRng.value) || pr.tax),
              healthcare_share: pr.hc,
              education_share: pr.edu,
              welfare_share: pr.wel,
              defense_share: pr.def,
              infra_share: pr.inf,
            };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { tax_rate_pct: 0.24, healthcare_share: 0.23, education_share: 0.20, welfare_share: 0.27, defense_share: 0.13, infra_share: 0.17 });
      } else if (cmd === 'publish_political_memoir') {
        onApply(cmd, { title: ru ? 'Мемуары государственной службы' : 'Memoirs of Public Service' });
      } else if (cmd === 'establish_presidential_foundation') {
        onApply(cmd, { focus: 'scholarships' });
      } else if (cmd === 'accept_envoy_mission') {
        onApply(cmd, { mission_kind: 'scar_mediation' });
      } else if (cmd === 'designate_heirloom') {
        onApply(cmd, { item_entity_id: Number(btn.dataset.powEid), designate: btn.dataset.powHeirloom === '1' });
      } else if (cmd === 'sell_item') {
        onApply(cmd, { item_id: Number(btn.dataset.powEid) });
      } else if (cmd === 'buy_item') {
        onApply(cmd, { item_def_id: btn.dataset.powDef });
      } else if (cmd === 'buy_item_financed') {
        const defId = btn.dataset.powDef || '';
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-autoloan',
          title: ru ? 'Покупка транспорта в автокредит' : 'Finance Vehicle with Auto-Loan',
          bodyHtml: `
            <label class="${TW.fieldLabel}" for="autoloan-down-sel"><span>${esc(ru ? 'Первоначальный взнос' : 'Down Payment')}</span>
              <select id="autoloan-down-sel" class="${TW.selectInput}">
                <option value="0.10">10%</option>
                <option value="0.20" selected>20%</option>
                <option value="0.30">30%</option>
              </select>
            </label>
            <label class="${TW.fieldLabel}" for="autoloan-term-sel"><span>${esc(ru ? 'Срок автокредита' : 'Loan Term')}</span>
              <select id="autoloan-term-sel" class="${TW.selectInput}">
                <option value="36">36 ${esc(ru ? 'мес.' : 'months')}</option>
                <option value="48" selected>48 ${esc(ru ? 'мес.' : 'months')}</option>
                <option value="60">60 ${esc(ru ? 'мес.' : 'months')}</option>
                <option value="72">72 ${esc(ru ? 'мес.' : 'months')}</option>
              </select>
            </label>`,
          confirmLabel: ru ? 'Оформить автокредит' : 'Finance Vehicle',
          cmd: 'buy_item',
          buildPayload: (body) => {
            const dSel = body.querySelector<HTMLSelectElement>('#autoloan-down-sel');
            const tSel = body.querySelector<HTMLSelectElement>('#autoloan-term-sel');
            return {
              item_def_id: defId,
              finance_auto_loan: true,
              down_payment_pct: Number((dSel && dSel.value) || 0.20),
              term_months: Number((tSel && tSel.value) || 48),
            };
          },
          onApply,
        });
        if (!opened) onApply('buy_item', { item_def_id: defId, finance_auto_loan: true, down_payment_pct: 0.20, term_months: 48 });
      } else if (cmd === 'maintain_vehicle' || cmd === 'tune_vehicle') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid });
      } else if (cmd === 'enter_circuit_race') {
        const vid = btn.dataset.powVid || '';
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-circuit',
          title: ru ? 'Кольцевые автогонки' : 'Enter Circuit Race',
          bodyHtml: `<label class="${TW.fieldLabel}" for="circuit-tier-sel"><span>${esc(ru ? 'Класс заезда' : 'Race Tier')}</span>
            <select id="circuit-tier-sel" class="${TW.selectInput}">
              <option value="amateur">${esc(ru ? 'Любительский (Amateur)' : 'Amateur')}</option>
              <option value="pro">${esc(ru ? 'Профессиональный (Pro)' : 'Pro')}</option>
            </select></label>`,
          confirmLabel: ru ? 'На старт' : 'Enter Race',
          cmd: 'enter_circuit_race',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#circuit-tier-sel');
            return { vehicle_id: vid, tier: (sel && sel.value) || 'amateur' };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { vehicle_id: vid, tier: 'amateur' });
      } else if (cmd === 'trade_in_vehicle') {
        const vid = btn.dataset.powVid || '';
        const defTarget = btn.dataset.powTarget || 'ev_crossover';
        const targetOpts = catalogVehicles.length
          ? catalogVehicles.map((cv) => [String(cv.def_id || ''), String(cv.name || cv.def_id || '')] as [string, string])
          : ([
              ['commuter_car', ru ? 'Городской седан' : 'Commuter Car'],
              ['ev_crossover', ru ? 'Электро-кроссовер' : 'EV Crossover'],
              ['sports_coupe', ru ? 'Спорткупе' : 'Sports Coupe'],
            ] as [string, string][]);
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-tradein',
          title: ru ? 'Трейд-ин автомобиля' : 'Trade-In Vehicle',
          bodyHtml: `<label class="${TW.fieldLabel}" for="tradein-target-sel"><span>${esc(ru ? 'Новый автомобиль' : 'Target Vehicle')}</span>
            <select id="tradein-target-sel" class="${TW.selectInput}">${targetOpts.map(([v, l]) => `<option value="${esc(v)}" ${v === defTarget ? 'selected' : ''}>${esc(l)}</option>`).join('')}</select></label>`,
          confirmLabel: ru ? 'Обменять' : 'Confirm Trade-In',
          cmd: 'trade_in_vehicle',
          buildPayload: (body) => {
            const sel = body.querySelector<HTMLSelectElement>('#tradein-target-sel');
            return { trade_in_vehicle_id: vid, target_item_def_id: (sel && sel.value) || defTarget };
          },
          onApply,
        });
        if (!opened) onApply(cmd, { trade_in_vehicle_id: vid, target_item_def_id: defTarget });
      } else if (cmd === 'enter_street_race') {
        const vid = btn.dataset.powVid;
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Ставка в уличной гонке' : 'Street Race Wager',
          currency: fx.code,
          defaultMajor: 1000,
          minMajor: 100,
          stepMajor: 250,
          presets: [500, 1000, 5000, 15000],
          confirmLabel: ru ? 'Выйти на старт' : 'Enter Street Race',
          buildPayload: (maj) => ({ vehicle_id: vid, wager_usd: displayMajorToNativeMinor(maj, fx.displayPerReserveFx) }),
          onPreview: (payload) => rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type: 'enter_street_race', payload }),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'enter_street_race', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
          },
          lang: state.lang,
        });
        if (!opened) onApply(cmd, { vehicle_id: vid, wager_usd: 100000 });
      } else if (cmd === 'gamble_session') {
        const ok = await confirmDialog({
          title: ru ? 'Сыграть на деньги?' : 'Enter Gambling Session?',
          message: ru ? 'Ставка может быть полностью проиграна, а регулярная игра повышает риск зависимости.' : 'Your stake may be lost completely and repeated gambling increases addiction risk.',
          confirmLabel: ru ? 'Сделать ставку' : 'Place Wager',
          cancelLabel: ru ? 'Отмена' : 'Cancel',
          danger: true,
        });
        if (ok) onApply(cmd, { game_profile: btn.dataset.powProf, stake_usd: Number(btn.dataset.powStake || 10000) });
      } else if (cmd === 'gamble_session_custom') {
        const defProf = btn.dataset.powProf || 'table_low_edge';
        openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Игровая сессия · Своя ставка' : 'Gambling Session · Custom Stake',
          currency: fx.code,
          defaultMajor: 500,
          minMajor: 50,
          stepMajor: 100,
          presets: [100, 500, 2500, 10000],
          extraFieldsHtml: `<label class="${TW.fieldLabel}" for="gamble-prof-sel"><span>${esc(ru ? 'Тип игры' : 'Game Profile')}</span>
            <select id="gamble-prof-sel" class="${TW.selectInput}">
              <option value="table_low_edge" ${defProf === 'table_low_edge' ? 'selected' : ''}>${esc(ru ? 'Настольные игры (низкая маржа)' : 'Table Games (Low Edge)')}</option>
              <option value="slots_standard" ${defProf === 'slots_standard' ? 'selected' : ''}>${esc(ru ? 'Слоты' : 'Standard Slots')}</option>
              <option value="high_roller" ${defProf === 'high_roller' ? 'selected' : ''}>${esc(ru ? 'VIP-стол (High Roller)' : 'High Roller')}</option>
            </select></label>`,
          confirmLabel: ru ? 'Сделать ставку' : 'Place Wager',
          buildPayload: (maj, _minor, bodyEl) => {
            const pSel = bodyEl.querySelector<HTMLSelectElement>('#gamble-prof-sel');
            return { game_profile: (pSel && pSel.value) || defProf, stake_usd: displayMajorToNativeMinor(maj, fx.displayPerReserveFx) };
          },
          onPreview: (payload) => rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type: 'gamble_session', payload }),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'gamble_session', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
          },
          lang: state.lang,
        });
      } else if (cmd === 'toggle_gambling_self_exclusion') {
        const opened = openLabeledFieldsModal({
          id: 'dlg-pow-self-excl',
          title: ru ? 'Самоисключение и лимит потерь' : 'Gambling Self-Exclusion & Loss Limit',
          bodyHtml: `
            <label class="${TW.fieldLabel}" for="gam-excl-months"><span>${esc(ru ? 'Срок самоисключения (мес.)' : 'Self-Exclusion Months')}</span>
              <input id="gam-excl-months" class="${TW.textInput}" type="number" min="0" max="60" value="12">
            </label>
            <label class="${TW.fieldLabel}" for="gam-loss-limit"><span>${esc(ru ? `Месячный лимит потерь (${fx.code}, необяз.)` : `Monthly Loss Limit (${fx.code}, optional)`)}</span>
              <input id="gam-loss-limit" class="${TW.textInput}" type="number" min="0" step="100" value="0">
            </label>
            <label class="${TW.schemaFieldInline}"><input id="gam-excl-therapy" type="checkbox" checked> <span>${esc(ru ? 'Начать терапию зависимости' : 'Start Compulsion Therapy')}</span></label>`,
          confirmLabel: ru ? 'Применить' : 'Apply Limit',
          cmd: 'toggle_gambling_self_exclusion',
          buildPayload: (body) => {
            const mInp = body.querySelector<HTMLInputElement>('#gam-excl-months');
            const lInp = body.querySelector<HTMLInputElement>('#gam-loss-limit');
            const tChk = body.querySelector<HTMLInputElement>('#gam-excl-therapy');
            const payload: Record<string, unknown> = {
              months: Math.max(0, Math.round(Number((mInp && mInp.value) || 12))),
              start_therapy: Boolean(tChk && tChk.checked),
            };
            const lossMajor = Number((lInp && lInp.value) || 0);
            if (lossMajor > 0) payload.monthly_loss_limit_usd = displayMajorToNativeMinor(lossMajor, fx.displayPerReserveFx);
            return payload;
          },
          onApply,
        });
        if (!opened) onApply(cmd, { months: 12, start_therapy: true });
      }
    });
  });
}
