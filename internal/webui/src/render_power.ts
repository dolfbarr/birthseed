/* Power & Shadows Operations Panel: Secrets, Underground/Gambling/Detention, Citizen Politics & Civil Court, Card-Based Acquisitions Catalog */

import { $, state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton, stripTUIBrackets } from './format.js';
import { icon, humanizeEnum, localizeCountryISO } from './i18n_ui.js';
import { rpc } from './rpc.js';
import {
  confirmDialog,
  emptyState,
  segmentedControl,
  lockedAction,
  gatedActionButton,
  resolveText,
  submitModalCommand,
  openAmountPickerModal,
  ensureModalDialog,
} from './ui_kit.js';
import { TW, btnClass, pillClass, cx } from './tw_classes.js';
import type { ActionPreviewLike, AvailabilityEntry, AvailabilityEntryObject } from './types/app.js';
import type {
  ApplyCommandCallback,
  GenericDomainView,
  HUDOverviewInput,
  PartyRow,
  PowerExtraViews,
  PowerItem,
  PowerMeta,
  RendererMoneyLike,
} from './types/renderers.js';

function buildAvailabilityMap(): Map<string, AvailabilityEntry> {
  const map = new Map<string, AvailabilityEntry>();
  const hub = state && (state.actionsHubData || state.actionsHub);
  if (hub && Array.isArray(hub.items)) {
    for (const raw of hub.items) {
      const it = raw as AvailabilityEntryObject | null;
      if (it && it.cmd_type) map.set(it.cmd_type, it);
    }
  }
  const cmds = state && state.commands;
  if (Array.isArray(cmds)) {
    for (const c of cmds) {
      if (c && c.type && !map.has(c.type)) map.set(c.type, c as unknown as AvailabilityEntry);
    }
  }
  return map;
}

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
      <div class="${cx(TW.modalBtnRow, TW.modalFooterInline, TW.dividerTop)}">
        <button class="${btnClass()}" data-close="dlg-election-ballot" type="button">${esc(ru ? 'Отмена' : 'Cancel')}</button>
        <button id="btn-submit-ballot" class="${btnClass({ variant: 'primary' })}" type="button">${esc(ru ? 'Отдать голос' : 'Submit Ballot')}</button>
      </div>`;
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
    const covertBtns = [
      gatedActionButton({ cmd: 'counter_intel', label: ru ? 'Зачистить утечки' : 'Sweep Leaks', availabilityMap: availMap, attrs: 'data-pow-cmd="counter_intel" data-pow-mode="sweep_leaks"' }),
      gatedActionButton({ cmd: 'hire_pi', label: ru ? 'Нанять детектива' : 'Hire PI', availabilityMap: availMap, attrs: 'data-pow-cmd="hire_pi" data-pow-tier="1"' }),
      gatedActionButton({ cmd: 'corporate_espionage', label: ru ? 'Корп. разведка' : 'Corporate Espionage', availabilityMap: availMap, attrs: 'data-pow-cmd="corporate_espionage" data-pow-mode="insider_tip"' }),
    ].filter(Boolean).join('');
    const covertBarHTML = age >= 18 && covertBtns ? `
      <div class="card" id="covert-ops-panel">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${esc(ru ? 'Контрразведка и скрытые операции' : 'Counter-Intelligence & Covert Operations')}</strong>
          ${m.counter_intel_months_left ? `<span class="${pillClass({ tone: 'pos' })}">${esc(ru ? `Защита ${m.counter_intel_months_left} мес.` : `Protected ${m.counter_intel_months_left}m`)}</span>` : ''}
        </div>
        <div class="${TW.actionRow}">${covertBtns}</div>
      </div>` : '';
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
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Личные тайны' : 'Own Vulnerabilities')}</div><div class="${cx(TW.kpiVal, TW.warn)}">${esc(String(m.own_count ?? own.length))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Досье на других' : 'Leverage Dossiers')}</div><div class="${cx(TW.kpiVal, TW.accent)}">${esc(String(m.leverage_count ?? lev.length))}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Активные операции' : 'Active Ops')}</div><div class="${TW.kpiVal}">${esc(String(m.active_ops_count ?? 0))}</div></div>
        </div>
        ${covertBarHTML}
        <div class="${TW.sectionTitle}">${esc(ru ? 'Личные уязвимости' : 'Own Vulnerabilities')}</div>
        ${ownRows ? `<div class="${TW.dataTableWrap}">
          <table class="${TW.dataTable}">
            <thead><tr><th>${esc(ru ? 'Тип тайны' : 'Secret Kind')}</th><th class="${TW.num}">${esc(ru ? 'Тяжесть' : 'Severity')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${ownRows}</tbody>
          </table>
        </div>` : emptyState({ iconId: 'i-shield', title: ru ? 'Личных тайн нет' : 'No Personal Secrets', description: ru ? 'Компрометирующих уязвимостей не зафиксировано.' : 'No personal compromising secrets recorded.' })}
        <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Досье на персонажей' : 'Leverage Dossiers on NPCs')}</div>
        ${levRows ? `<div class="${TW.dataTableWrap}">
          <table class="${TW.dataTable}">
            <thead><tr><th>${esc(ru ? 'Цель' : 'Target')}</th><th>${esc(ru ? 'Тип' : 'Kind')}</th><th class="${TW.num}">${esc(ru ? 'Тяжесть' : 'Severity')}</th><th>${esc(ru ? 'Действия' : 'Operations')}</th></tr></thead>
            <tbody>${levRows}</tbody>
          </table>
        </div>` : emptyState({ iconId: 'i-search', title: ru ? 'Досье не собраны' : 'No Leverage Dossiers', description: ru ? 'Компромат на других персонажей пока не собран.' : 'No leverage dossiers acquired yet.' })}`;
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
      streetHTML = `
        <div class="card" id="street-racing-panel">
          <div class="${TW.sectionTitle}">${esc(ru ? 'Подпольные уличные гонки' : 'Underground Street Racing')}</div>
          <div class="${TW.dataTableWrap}">
            <table class="${TW.dataTable}">
              <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th class="${TW.num}">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="${TW.num}">${esc(ru ? 'Тюнинг' : 'Tune')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
              <tbody>${svRows}</tbody>
            </table>
          </div>
        </div>`;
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
      gambleHTML = `
        <div class="card" id="regulated-gambling-panel">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${esc(ru ? 'Регулируемые азартные игры' : 'Regulated Gambling')}</strong>
            <span class="${pillClass({ tone: gm.compulsion_active ? 'crit' : gm.self_excluded ? 'pos' : '' })}">${gm.self_excluded ? esc(ru ? `Самоисключение · ${formatMonths(gm.self_excluded_months, state.lang)}` : `Self-Excluded · ${formatMonths(gm.self_excluded_months, state.lang)}`) : esc(`${ru ? 'Риск зависимости' : 'Compulsion'} ${Math.round(gm.compulsion_risk || 0)}/100`)}</span>
          </div>
          <div class="${TW.kpiStrip}">
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Сессий / мес.' : 'Sessions / mo')}</div><div class="${TW.kpiVal}">${esc(String(gm.monthly_sessions ?? 0))}/${esc(String(gm.max_monthly_sessions ?? 6))}</div></div>
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Всего ставок' : 'Total Wagered')}</div><div class="${TW.kpiVal}">${esc(formatMoney(gm.total_wagered))}</div></div>
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Всего выплат' : 'Total Won')}</div><div class="${TW.kpiVal}">${esc(formatMoney(gm.total_won))}</div></div>
            <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Возраст' : 'Legal Age')}</div><div class="${gm.jurisdiction_legal ? TW.kpiVal : cx(TW.kpiValText, TW.neg)}">${gm.jurisdiction_legal ? `${esc(String(gm.min_gambling_age ?? 18))}+` : esc(ru ? 'Запрещено' : 'Banned')}</div></div>
          </div>
          <div class="${TW.actionRow}">
            ${profBtns}
            <button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="toggle_gambling_self_exclusion" type="button">${esc(ru ? 'Самоисключение · 12 мес.' : 'Self-Exclude · 12m')}</button>
          </div>
        </div>`;
    }

    const legalClean = String(m.legal_status || '').toLowerCase() === 'clean' || String(m.legal_status || '').toLowerCase() === 'чист';
    const prisonRoutines = Array.isArray(m.routines) ? m.routines : [];
    const wrongfulConvId = String(
      m.wrongful_conviction_id
      || (Array.isArray(m.criminal_record) && (m.criminal_record.find((r) => r && r.wrongful) || {}).id)
      || '',
    ).trim();
    const expungeConvId = String(
      m.expungeable_conviction_id
      || m.latest_conviction_id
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

    const inSyndicate = Boolean(m.syndicate_rank && String(m.syndicate_rank).toLowerCase() !== 'none' && String(m.syndicate_rank).toLowerCase() !== 'нет');
    const syndicateBtns = [
      ...(!inSyndicate ? [
        gatedActionButton({ cmd: 'join_syndicate', label: ru ? 'Вступить в синдикат' : 'Join Syndicate', availabilityMap: availMap, attrs: `data-pow-cmd="join_syndicate" data-pow-arch="${esc(joinArch)}"` }),
        gatedActionButton({ cmd: 'found_syndicate_crew', label: ru ? 'Основать группировку' : 'Found Syndicate Crew', availabilityMap: availMap, attrs: `data-pow-cmd="found_syndicate_crew" data-pow-arch="${esc(foundArch)}"` }),
      ] : [
        gatedActionButton({ cmd: 'promote_syndicate_rank', label: ru ? 'Повысить ранг' : 'Seek Promotion', primary: true, availabilityMap: availMap, attrs: 'data-pow-cmd="promote_syndicate_rank"' }),
        gatedActionButton({ cmd: 'manage_syndicate_racket', label: ru ? 'Запустить рэкет' : 'Run Racket', availabilityMap: availMap, attrs: `data-pow-cmd="manage_syndicate_racket" data-pow-id="${esc(racketId)}"` }),
      ]),
      gatedActionButton({ cmd: 'launder_proceeds', label: ru ? 'Легализовать через бизнес…' : 'Launder via Business Front…', availabilityMap: availMap, attrs: 'data-pow-cmd="launder_proceeds" data-pow-mode="business_front"' }),
      gatedActionButton({ cmd: 'launder_proceeds', label: ru ? 'Легализовать через офшор…' : 'Launder via Offshore…', availabilityMap: availMap, attrs: 'data-pow-cmd="launder_proceeds" data-pow-mode="offshore"' }),
      ...(Number(m.convictions || 0) > 0
        ? [gatedActionButton({ cmd: 'expunge_record', label: ru ? 'Погасить судимость' : 'Expunge Criminal Record', availabilityMap: availMap, attrs: `data-pow-cmd="expunge_record" data-pow-id="${esc(expungeConvId)}"` })]
        : []),
    ].filter(Boolean).join('');

    const syndicateHTML = !isClassroom && syndicateBtns ? `
      <div class="card" id="syndicate-laundering-panel">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('shield', TW.icoXs)} ${esc(ru ? 'Синдикат, отмывание доходов и судимости' : 'Syndicate Operations, Laundering & Record')}</strong>
          <span class="${pillClass({ tone: inSyndicate ? 'warn' : '' })}">${esc(m.syndicate_rank || (ru ? 'Вне синдиката' : 'Independent'))}</span>
        </div>
        <div class="${TW.actionRow}">${syndicateBtns}</div>
      </div>` : '';

    wrap.innerHTML = `
      ${prisonHTML}
      <div class="${TW.kpiStrip}">
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Правовой статус' : 'Legal Status')}</div><div class="${cx(TW.kpiValText, legalClean ? TW.pos : TW.warn)}">${esc(m.legal_status || (ru ? 'Чист' : 'Clean'))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Розыск' : 'Illicit Heat')}</div><div class="${cx(TW.kpiVal, heat >= 50 ? TW.neg : TW.warn)}">${esc(String(heat))}/100</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Ранг в синдикате' : 'Syndicate Rank')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(m.syndicate_rank || (ru ? 'Нет' : 'None'))}</div></div>
        <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Судимости' : 'Convictions')}</div><div class="${TW.kpiVal}">${esc(String(m.convictions ?? 0))}</div></div>
        ${Number(m.prison_months_left) > 0 ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Срок заключения' : 'Prison Left')}</div><div class="${cx(TW.kpiVal, TW.neg)}">${esc(formatMonths(m.prison_months_left, state.lang))}</div></div>` : ''}
      </div>
      ${rows ? `<div class="${TW.dataTableWrap}">
        <table class="${TW.dataTable}">
          <thead><tr><th>${esc(ru ? 'Операция' : 'Operation')}</th><th>${esc(ru ? 'Уровень' : 'Tier')}</th><th class="${TW.num}">${esc(ru ? 'Успех' : 'Success')}</th><th class="${TW.num}">${esc(ru ? 'Риск ареста' : 'Arrest Risk')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${rows}</tbody>
        </table>
      </div>` : emptyState({
        iconId: 'i-shield',
        title: ru ? 'Нет доступных операций' : 'No Illicit Operations Available',
        description: ru ? 'Операции теневого мира недоступны при текущем статусе персонажа.' : 'No illicit operations available at current age or status.',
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
    const civilCourtHTML = age >= 18 ? `
      <div class="card" id="civil-court-panel">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('scale', TW.icoXs)} ${esc(ru ? 'Гражданский суд и правовая защита' : 'Civil Court & Legal Standing')}</strong>
          <span class="${pillClass({ tone: clCases.length ? 'warn' : 'pos' })}">${clCases.length ? esc(ru ? `Дел в суде: ${clCases.length}` : `Active Cases: ${clCases.length}`) : esc(ru ? 'Нет активных исков' : 'No Active Lawsuits')}</span>
        </div>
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
        </div>
      </div>` : '';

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

    const billHTML = `
      <div class="card" id="civic-parliament-panel">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${esc(ru ? 'Парламент, законопроекты, лоббизм и госбюджет' : 'Parliament, Legislation, Lobbying & National Budget')}</strong>
          <span class="${pillClass()}">${esc(ru ? `Долг/ВВП ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%` : `Debt/GDP ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%`)}${m.sovereign_rating ? ` · ${esc(m.sovereign_rating)}` : ''}</span>
        </div>
        ${bill ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(bill.policy_label)} · <strong>${esc(bill.stage_label)}</strong> · ${Number(bill.support_pct || 0).toFixed(1)}%</div>` : ''}
        ${age >= 18 ? `<div class="${TW.actionRow}">
          ${(!bill || bill.stage === 'passed' || bill.stage === 'overridden' || bill.stage === 'failed') ? `<button class="${btnClass()}" data-pow-cmd="draft_legislation" data-pow-pol="education_funding" type="button">${esc(ru ? 'Внести законопроект' : 'Draft Bill')}</button>` : ''}
          ${bill && bill.can_amend ? `<button class="${btnClass()}" data-pow-cmd="negotiate_amendment" data-pow-tactic="bipartisan_compromise" type="button">${esc(ru ? 'Поправка +8.5%' : 'Amend +8.5%')}</button>` : ''}
          ${bill && bill.can_vote_floor ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="negotiate_amendment" data-pow-tactic="call_floor_vote" type="button">${esc(ru ? 'Голосование' : 'Floor Vote')}</button>` : ''}
          ${bill && bill.can_sign_veto ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="veto_legislation" data-pow-act="sign" type="button">${esc(ru ? 'Подписать закон' : 'Sign Law')}</button><button class="${btnClass()}" data-pow-cmd="veto_legislation" data-pow-act="veto" type="button">${esc(ru ? 'Вето' : 'Veto')}</button>` : ''}
          ${bill && bill.can_override ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="veto_legislation" data-pow-act="override_veto" type="button">${esc(ru ? 'Преодолеть вето 2/3' : 'Override Veto 2/3')}</button>` : ''}
          ${budget && budget.can_enact ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="set_national_budget" type="button">${esc(ru ? 'Утвердить бюджет' : 'Enact National Budget')}</button>` : ''}
          <button class="${btnClass()}" data-pow-cmd="lobby_policy" data-pow-target="tax_relief" type="button">${esc(ru ? 'Лоббировать налоговую политику' : 'Lobby Policy')}</button>
        </div>` : `<div class="${cx(TW.muted, TW.smallNote)}">${esc(ru ? 'Участие в выборах и политике открывается с 18 лет.' : 'Voting and political office unlock at age 18.')}</div>`}
      </div>`;

    const postHTML = postOffice && postOffice.eligible ? `
      <div class="card" id="civic-post-office-panel">
        <div class="${TW.sectionTitle}">${esc(ru ? 'Экс-лидер и общественное наследие' : 'Post-Presidency & Elder Statesperson')}</div>
        <div class="${TW.kpiStrip}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Высший пост' : 'Peak Office')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(postOffice.peak_office_text || '—')}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Пенсия' : 'Ex-Leader Pension')}</div><div class="${cx(TW.kpiVal, TW.pos)}">${esc(postOffice.monthly_pension_text || '—')}</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Дипмиссии' : 'Envoy Missions')}</div><div class="${TW.kpiVal}">${esc(String(postOffice.envoy_missions_completed ?? 0))}</div></div>
        </div>
        <div class="${TW.actionRow}">
          ${postOffice.can_publish_memoir ? `<button class="${btnClass({ variant: 'primary' })}" data-pow-cmd="publish_political_memoir" type="button">${esc(ru ? 'Опубликовать мемуары' : 'Publish Memoir')}</button>` : ''}
          ${postOffice.can_establish_foundation ? `<button class="${btnClass()}" data-pow-cmd="establish_presidential_foundation" type="button">${esc(ru ? 'Президентский фонд' : 'Presidential Foundation')}</button>` : ''}
          ${postOffice.can_accept_envoy ? `<button class="${btnClass()}" data-pow-cmd="accept_envoy_mission" type="button">${esc(ru ? 'Миссия спецпосланника' : 'Envoy Mission')}</button>` : ''}
        </div>
      </div>` : '';

    wrap.innerHTML = `
      <div class="card" id="civic-citizen-view">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('scale', TW.icoXs)} ${esc(ru ? 'Гражданский обзор · Политический климат' : 'Citizen View · Political Climate')}</strong>
          <span class="${pillClass()}">${esc(m.civic_track || '—')}${m.sovereign_rating ? ` · ${esc(m.sovereign_rating)}` : ''}</span>
        </div>
        <div class="${TW.kpiStrip4}">
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Ваш статус' : 'Standing')}</div><div class="${cx(TW.kpiValText, TW.accent)}">${esc(m.title || (ru ? 'Гражданин' : 'Private Citizen'))}</div></div>
          ${showApproval
            ? `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Одобрение' : 'Approval')}</div><div class="${cx(TW.kpiVal, approval >= 50 ? TW.pos : TW.warn)}">${esc(String(Math.round(approval)))}%</div></div>`
            : `<div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Следующие выборы' : 'Next Election')}</div><div class="max-w-full min-w-0 kpi-val kpi-val-text">${esc(nextElectionText)}</div></div>`}
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Верховенство права' : 'Rule of Law')}</div><div class="${TW.kpiVal}">${Math.round(Number(m.rule_of_law || 0))}/100</div></div>
          <div class="${TW.kpiBox}"><div class="${TW.kpiLbl}">${esc(ru ? 'Долг / ВВП' : 'Debt / GDP')}</div><div class="${TW.kpiVal}">${Math.round(Number(m.debt_to_gdp || 0) * 100)}%</div></div>
        </div>
        ${coalitionBarHTML}
        ${age >= 18 ? `<div class="${cx(TW.actionRow, TW.dividerTop)}">
          ${canVoteNow
            ? `<button id="btn-open-election-ballot" class="${btnClass({ variant: 'primary' })}" data-pow-cmd="cast_election_vote" type="button">${esc(ru ? 'Голосовать на выборах' : 'Cast Citizen Ballot')}</button>`
            : `<span class="${pillClass()}">${esc(ru ? `Выборы: ${nextElectionText}` : `Next Ballot: ${nextElectionText}`)}</span>`}
          <button id="btn-toggle-politics-career" class="${btnClass()}" type="button"${isDetainedOrIncarcerated && !inOffice ? ` disabled title="${esc(ru ? 'Недоступно под стражей или в заключении' : 'Unavailable while detained or incarcerated')}"` : ''}>${esc(careerOpen ? (ru ? 'Скрыть политическую карьеру' : 'Hide Political Career') : (ru ? 'Начать политическую карьеру' : 'Enter Political Career'))}</button>
        </div>` : `<div class="${cx(TW.muted, TW.smallNote, TW.dividerTop)}">${esc(ru ? 'Голосование и политическая карьера доступны с 18 лет.' : 'Voting and public office unlock at age 18.')}</div>`}
      </div>
      ${civilCourtHTML}
      <div id="politics-career-drawer" class="panel-body-stack${careerOpen ? '' : ' hidden'}">
        <div class="card">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${esc(ru ? 'Политическая карьера · Партии и должности (уровни 1–5)' : 'Political Career · Parties & Office Ladder R1–R5')}</strong>
            <div class="${TW.actionRow}">
              ${m.can_found_party ? `<button class="${btnClass()}" data-pow-cmd="found_political_party" type="button">${esc(ru ? 'Основать партию' : 'Found Political Party')}</button>` : ''}
              ${m.is_party_leader ? `<button class="${btnClass()}" data-pow-cmd="recruit_party_candidate" type="button">${esc(ru ? 'Привлечь кандидата' : 'Recruit Candidate')}</button>` : ''}
              ${rivals.length > 0 ? `<span class="${pillClass({ tone: 'warn' })}">${esc(ru ? `Соперники: ${rivals.length}` : `Rivals: ${rivals.length}`)}</span>` : ''}
            </div>
          </div>
          ${partyRows ? `<div class="${TW.dataTableWrap}">
            <table class="${TW.dataTable}" id="civic-parties-table">
              <thead><tr><th>${esc(ru ? 'Партия' : 'Party')}</th><th class="${TW.num}">${esc(ru ? 'Места' : 'Seats')}</th><th class="${TW.num}">${esc(ru ? 'Рейтинг' : 'Approval')}</th><th class="${TW.num}">${esc(ru ? 'Оси' : 'Axes')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
              <tbody>${partyRows}</tbody>
            </table>
          </div>` : `<div id="civic-parties-table">${emptyState({ iconId: 'i-scale', title: ru ? 'Нет активных партий' : 'No Active Parties', description: ru ? 'В текущей юрисдикции не зарегистрировано парламентских партий.' : 'No active parliamentary parties in this jurisdiction.' })}</div>`}
          <div class="${cx(TW.sectionTitle, TW.dividerTop)}">${esc(ru ? 'Конституционная лестница должностей · уровни 1–5' : 'Constitutional Office Ladder · R1–R5')}</div>
          ${rows ? `<div class="${TW.dataTableWrap}">
            <table class="${TW.dataTable}" id="civic-ladder-table">
              <thead><tr><th>${esc(ru ? 'Ранг' : 'Role')}</th><th>${esc(ru ? 'Должность' : 'Office')}</th><th class="${TW.num}">${esc(ru ? 'Оклад' : 'Stipend')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
              <tbody>${rows}</tbody>
            </table>
          </div>` : `<div id="civic-ladder-table">${emptyState({ iconId: 'i-landmark', title: ru ? 'Должности недоступны' : 'Office Ladder Unavailable', description: ru ? 'Лестница должностей недоступна в текущей юрисдикции.' : 'Civic ladder unavailable for current jurisdiction.' })}</div>`}
        </div>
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
      garageHTML = `
        <div class="card" id="garage-motorsport-panel">
          <div class="${TW.sectionHeaderRow}">
            <strong class="${TW.cardTitle}">${icon('car', TW.icoXs)} ${esc(ru ? 'Гараж и автоспорт' : 'Garage & Motorsport')}</strong>
            <span class="${pillClass()}">${esc(resolveCountryLabel(gm.country_iso3))} · ${esc(String(gm.vehicle_count ?? gVehs.length))}/${esc(String(gm.max_vehicles ?? 24))}</span>
          </div>
          <div class="${TW.dataTableWrap}">
            <table class="${TW.dataTable}">
              <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th>${esc(ru ? 'Класс' : 'Kind')}</th><th class="${TW.num}">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="${TW.num}">${esc(ru ? 'Тюнинг' : 'Tune')}</th><th class="${TW.num}">${esc(ru ? 'Трейд-ин 65%' : 'Trade-In 65%')}</th><th class="${TW.num}">${esc(ru ? 'Поб / Гон' : 'W / R')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead>
              <tbody>${garRows}</tbody>
            </table>
          </div>
        </div>`;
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
      <div class="card" id="acquisitions-catalog-card">
        <div class="${TW.sectionHeaderRow}">
          <strong class="${TW.cardTitle}">${icon('gem', TW.icoXs)} ${esc(ru ? 'Каталог приобретений' : 'Acquisitions Catalog')}</strong>
          ${segmentedControl(catFilters, acqFilter, 'data-acq-filter', { ariaLabel: ru ? 'Категории приобретений' : 'Acquisition Categories' })}
        </div>
        ${visibleCatalog.length ? `<div class="${TW.acqCardGrid}">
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
                    ? `<button class="${btnClass()}" data-pow-cmd="buy_item" data-pow-def="${esc(r.def_id)}" type="button">${esc(ru ? 'Купить' : 'Buy')}</button>`
                    : lockedAction({ shortReason: shortLock, reason: lockTxt })}
              </div>
            </div>`;
          }).join('')}
        </div>` : emptyState({
          iconId: 'i-gem',
          title: ru ? 'Нет доступных товаров' : 'No Items Available',
          description: ru ? 'В этой категории пока нет товаров.' : 'No items in this category.',
        })}
      </div>`;

    wrap.querySelectorAll<HTMLElement>('[data-acq-filter]').forEach((btn) => btn.addEventListener('click', () => {
      state.acqFilter = btn.dataset.acqFilter || 'all';
      renderPowerPanel(wrap, sub, data, onApply, extra);
    }));
  }

  wrap.querySelectorAll<HTMLElement>('[data-pow-cmd]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      const cmd = btn.dataset.powCmd;
      if (!onApply || !cmd) return;
      if (cmd === 'negotiate_nda') {
        onApply(cmd, { secret_id: btn.dataset.powId, payment_mode: 'lump_sum' });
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
        const canModal = typeof document !== 'undefined' && typeof globalThis.HTMLDialogElement !== 'undefined' && mkts.length > 1 && !btn.dataset.powTargetId;
        if (canModal) {
          const dlg = ensureModalDialog('dlg-power-picker', ru ? 'Корпоративная разведка' : 'Corporate Espionage', { sizeClass: 'modal-narrow w-(--modal-w-narrow)' });
          const body = document.getElementById('dlg-power-picker-body');
          const foot = document.getElementById('dlg-power-picker-foot');
          if (dlg && body) {
            body.innerHTML = `
              <div id="pow-pick-err" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
              <label class="${TW.fieldLabel}" for="pow-esp-target"><span>${esc(ru ? 'Целевая компания' : 'Target Firm')}</span>
                <select id="pow-esp-target" class="${TW.selectInput}">${mkts.map((mk) => `<option value="${esc(mk.entity_id)}">${esc(mk.name || mk.ticker || `#${mk.entity_id}`)}</option>`).join('')}</select>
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
                  const pickedId = Number((espSel && espSel.value) || 0);
                  submitModalCommand(dlg, onApply, 'corporate_espionage', { mode: btn.dataset.powMode || 'insider_tip', market_id: pickedId, target_firm_id: pickedId }, { errorEl: body.querySelector<HTMLElement>('#pow-pick-err'), submitBtn: goBtn });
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
        onApply(cmd, { secret_id: btn.dataset.powId, demand_kind: 'cash' });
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
      } else if (cmd === 'join_syndicate') {
        onApply(cmd, { archetype: btn.dataset.powArch || 'mafia_camorra' });
      } else if (cmd === 'found_syndicate_crew') {
        onApply(cmd, { archetype: btn.dataset.powArch || 'cyber_syndicate' });
      } else if (cmd === 'promote_syndicate_rank') {
        onApply(cmd, {});
      } else if (cmd === 'manage_syndicate_racket') {
        onApply(cmd, { racket_id: btn.dataset.powId || 'protection_extortion', stop: false });
      } else if (cmd === 'launder_proceeds') {
        const mode = btn.dataset.powMode || 'business_front';
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Легализация доходов' : 'Launder Proceeds',
          currency: 'USD',
          defaultMajor: 10000,
          minMajor: 1000,
          stepMajor: 1000,
          presets: [5000, 10000, 50000, 250000],
          confirmLabel: ru ? 'Легализовать' : 'Launder',
          buildPayload: (_maj, minor) => ({ mode, amount_usd: minor }),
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
        const ov: HUDOverviewInput = (state.bundle && state.bundle.overview) || {};
        const cashLocal = ov.cash_local as RendererMoneyLike | undefined;
        const localCcy = String((cashLocal && cashLocal.currency) || ov.currency || 'USD').toUpperCase();
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Лоббирование политики' : 'Lobby Policy',
          currency: localCcy,
          defaultMajor: 5000,
          minMajor: 500,
          stepMajor: 1000,
          presets: [2500, 5000, 25000, 100000],
          confirmLabel: ru ? 'Направить бюджет' : 'Submit Lobbying',
          buildPayload: (_maj, minor) => ({ target: btn.dataset.powTarget || 'tax_relief', budget_local: minor }),
          onPreview: (payload) => rpc<ActionPreviewLike | null>('sim.preview', { lang: state.lang, type: 'lobby_policy', payload }),
          onSubmit: async (payload, ctx) => {
            await submitModalCommand(ctx.dlg, onApply, 'lobby_policy', payload, { errorEl: ctx.errorEl, submitBtn: ctx.submitBtn });
          },
          lang: state.lang,
        });
        if (!opened) onApply(cmd, { target: btn.dataset.powTarget || 'tax_relief', budget_local: 500000 });
      } else if (cmd === 'declare_candidacy') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'apply_civic_appointment') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'cast_election_vote') {
        openElectionBallotModal((m && m.parties) || [], onApply);
      } else if (cmd === 'contest_primary') {
        onApply(cmd, { party_id: btn.dataset.powPid || '', target_rung: 3 });
      } else if (cmd === 'found_political_party') {
        onApply(cmd, { name: ru ? 'Движение гражданского обновления' : 'Civic Renewal Movement', econ_axis: 0.15, inst_axis: 0.65 });
      } else if (cmd === 'recruit_party_candidate') {
        onApply(cmd, {});
      } else if (cmd === 'draft_legislation') {
        onApply(cmd, { policy_id: btn.dataset.powPol || 'education_funding' });
      } else if (cmd === 'negotiate_amendment') {
        const tactic = btn.dataset.powTactic || 'bipartisan_compromise';
        onApply(cmd, { tactic, finalize_vote: tactic === 'call_floor_vote' });
      } else if (cmd === 'veto_legislation') {
        onApply(cmd, { action: btn.dataset.powAct || 'sign' });
      } else if (cmd === 'set_national_budget') {
        onApply(cmd, { tax_rate_pct: 0.24, healthcare_share: 0.23, education_share: 0.20, welfare_share: 0.27, defense_share: 0.13, infra_share: 0.17 });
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
      } else if (cmd === 'maintain_vehicle' || cmd === 'tune_vehicle') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid });
      } else if (cmd === 'enter_circuit_race') {
        onApply(cmd, { vehicle_id: btn.dataset.powVid, tier: 'amateur' });
      } else if (cmd === 'trade_in_vehicle') {
        onApply(cmd, { trade_in_vehicle_id: btn.dataset.powVid, target_item_def_id: btn.dataset.powTarget });
      } else if (cmd === 'enter_street_race') {
        const vid = btn.dataset.powVid;
        const opened = typeof globalThis.HTMLDialogElement !== 'undefined' && openAmountPickerModal({
          id: 'dlg-power-amount',
          title: ru ? 'Ставка в уличной гонке' : 'Street Race Wager',
          currency: 'USD',
          defaultMajor: 1000,
          minMajor: 100,
          stepMajor: 250,
          presets: [500, 1000, 5000, 15000],
          confirmLabel: ru ? 'Выйти на старт' : 'Enter Street Race',
          buildPayload: (_maj, minor) => ({ vehicle_id: vid, wager_usd: minor }),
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
      } else if (cmd === 'toggle_gambling_self_exclusion') {
        onApply(cmd, { months: 12, start_therapy: true });
      }
    });
  });
}
