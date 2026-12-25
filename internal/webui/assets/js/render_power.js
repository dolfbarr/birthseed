/* Power & Shadows Operations Panel: Secrets, Underground/Gambling, Civic Politics, Inventory & Garage (100% EN/RU + Progressive Disclosure) */

import { $, state } from './state.js';
import { esc, formatMoney, formatMonths, renderSkeleton } from './format.js';
import { icon, humanizeEnum } from './i18n_ui.js';

export function renderPowerPanel(sub, data, onApply, extra = {}) {
  const wrap = $('power-content');
  if (!wrap) return;
  const ru = state.lang === 'ru';
  document.querySelectorAll('[data-power-sub]').forEach((b) => {
    b.classList.toggle('cmd-primary', b.dataset.powerSub === sub);
  });
  if (!data) {
    wrap.innerHTML = renderSkeleton('kpi-table');
    return;
  }
  const m = data.meta || {};
  const items = data.items || [];
  const isClassroom = state.contentFilter === 'classroom';
  const age = Number((state.bundle && state.bundle.overview && state.bundle.overview.age_years) || 0);

  if (sub === 'secrets') {
    const own = items.filter((r) => r.group === 'own');
    const lev = items.filter((r) => r.group === 'leverage');
    const covertBarHTML = age >= 18 ? `
      <div class="card divider-top" id="covert-ops-panel">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Контрразведка и скрытые операции' : 'Counter-Intelligence & Covert Operations')}</strong>
          ${m.counter_intel_months_left ? `<span class="pill pos">${esc(ru ? `Защита ${m.counter_intel_months_left} мес.` : `Protected ${m.counter_intel_months_left}m`)}</span>` : ''}
        </div>
        <div class="action-row">
          <button class="cmd-btn" data-pow-cmd="counter_intel" data-pow-mode="sweep_leaks" type="button">${esc(ru ? 'Зачистить утечки' : 'Sweep Leaks')}</button>
          <button class="cmd-btn" data-pow-cmd="hire_pi" data-pow-tier="1" type="button">${esc(ru ? 'Нанять детектива' : 'Hire PI')}</button>
          <button class="cmd-btn" data-pow-cmd="corporate_espionage" data-pow-mode="insider_tip" type="button">${esc(ru ? 'Корп. разведка' : 'Corporate Espionage')}</button>
        </div>
      </div>` : '';
    if (!own.length && !lev.length) {
      wrap.innerHTML = `
        <div class="discover-card">
          <div class="discover-card-copy">
            <strong class="card-title">${icon('shield', 'ico')} ${esc(ru ? 'Тайны и рычаги влияния' : 'Secrets & Leverage Dossiers')}</strong>
            <div class="muted small-note">${esc(ru
              ? 'У персонажа пока нет компрометирующих тайн и досье на других людей. Они появляются в результате рискованных решений, карьерных интриг и событий.'
              : 'No compromising personal secrets or leverage dossiers recorded yet. They emerge through high-stakes decisions, career rivalries, and life events.')}</div>
          </div>
          <span class="pill pos">${esc(ru ? 'Чистая репутация' : 'Clean Slate')}</span>
        </div>${covertBarHTML}`;
    } else {
      const ownRows = own.map((r) => `
        <tr>
          <td class="bold">${esc(r.kind_label || humanizeEnum(r.kind))}</td>
          <td class="num"><span class="pill ${Number(r.severity) >= 75 ? 'pill-crit' : 'warn'}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
          <td>${r.exposed ? `<span class="neg bold">${esc(ru ? 'Раскрыто' : 'Exposed')}</span>` : `<span class="muted">${esc(ru ? 'Скрыто' : 'Concealed')}</span>`}</td>
          <td>${!r.exposed ? `<div class="action-row">
            <button class="cmd-btn" data-pow-cmd="negotiate_nda" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Подписать NDA' : 'Negotiate NDA')}</button>
            <button class="cmd-btn" data-pow-cmd="counter_intel" data-pow-mode="shred_evidence" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Уничтожить улики' : 'Shred Evidence')}</button>
            <button class="cmd-btn" data-pow-cmd="preemptive_confess" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Признаться заранее' : 'Preemptive Confess')}</button>
          </div>` : '—'}</td>
        </tr>`).join('');
      const levRows = lev.map((r) => `
        <tr>
          <td class="bold">${esc(r.target_name || r.target_id)}</td>
          <td>${esc(r.kind_label || humanizeEnum(r.kind))}</td>
          <td class="num"><span class="pill ${Number(r.severity) >= 75 ? 'pill-crit' : 'warn'}">${esc(String(r.severity))}/100 ${esc(r.band || '')}</span></td>
          <td>
            <div class="action-row">
              <button class="cmd-btn" data-pow-cmd="demand_blackmail" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Шантаж' : 'Blackmail')}</button>
              <button class="cmd-btn" data-pow-cmd="leak_to_press" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Слив в прессу' : 'Leak')}</button>
            </div>
          </td>
        </tr>`).join('');
      wrap.innerHTML = `
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Личные тайны' : 'Own Vulnerabilities')}</div><div class="kpi-val warn">${esc(String(m.own_count ?? own.length))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Досье на других' : 'Leverage Dossiers')}</div><div class="kpi-val accent">${esc(String(m.leverage_count ?? lev.length))}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Активные операции' : 'Active Ops')}</div><div class="kpi-val">${esc(String(m.active_ops_count ?? 0))}</div></div>
        </div>
        ${covertBarHTML}
        <div class="section-title">${esc(ru ? 'Личные уязвимости' : 'Own Vulnerabilities')}</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Тип тайны' : 'Secret Kind')}</th><th class="num">${esc(ru ? 'Тяжесть' : 'Severity')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
            <tbody>${ownRows || `<tr><td colspan="4" class="muted">${esc(ru ? 'Личных тайн нет.' : 'No personal compromising secrets recorded.')}</td></tr>`}</tbody>
          </table>
        </div>
        <div class="section-title divider-top">${esc(ru ? 'Досье на персонажей' : 'Leverage Dossiers on NPCs')}</div>
        <div class="data-table-wrap">
          <table class="data-table">
            <thead><tr><th>${esc(ru ? 'Цель' : 'Target')}</th><th>${esc(ru ? 'Тип' : 'Kind')}</th><th class="num">${esc(ru ? 'Тяжесть' : 'Severity')}</th><th>${esc(ru ? 'Действия' : 'Operations')}</th></tr></thead>
            <tbody>${levRows || `<tr><td colspan="4" class="muted">${esc(ru ? 'Компромат пока не собран.' : 'No leverage dossiers acquired yet.')}</td></tr>`}</tbody>
          </table>
        </div>`;
    }
  } else if (sub === 'crime') {
    if (age < 18) {
      wrap.innerHTML = `
        <div class="discover-card">
          <div class="discover-card-copy">
            <strong class="card-title">${icon('lock', 'ico')} ${esc(ru ? 'Теневой мир и азартные игры' : 'Underground & Regulated Gambling')}</strong>
            <div class="muted small-note">${esc(ru
              ? 'Этот раздел становится доступен после совершеннолетия персонажа.'
              : 'This section unlocks once your character reaches adulthood.')}</div>
          </div>
          <span class="pill">18+</span>
        </div>`;
      return;
    }
    const heat = Number(m.heat ?? 0);
    const rows = items.map((r) => `
      <tr>
        <td class="bold">${esc(r.label)}</td>
        <td>${esc(ru ? `Ур. ${r.tier ?? 1}` : `Tier ${r.tier ?? 1}`)}</td>
        <td class="num pos">${esc(String(r.success_odds ?? 0))}%</td>
        <td class="num neg">${esc(String(r.arrest_risk ?? 0))}%</td>
        <td>${r.available ? `<button class="cmd-btn" data-pow-cmd="commit_offense" data-pow-id="${esc(r.id)}" type="button">${esc(ru ? 'Выполнить' : 'Execute')}</button>` : `<span class="muted small-note">${esc(ru ? 'Закрыто' : 'Locked')}</span>`}</td>
      </tr>`).join('');

    let streetHTML = '';
    const gar = extra.garage;
    const garVehs = (gar && gar.items) || [];
    if (!isClassroom && gar && !(gar.meta && gar.meta.classroom_suppressed) && garVehs.length > 0) {
      const svRows = garVehs.map((v) => `
        <tr>
          <td class="bold">${esc(v.name)}</td>
          <td class="num">${Math.round(v.condition || 0)}%</td>
          <td class="num">T${v.tuning_tier || 0}</td>
          <td>${v.can_street_race ? `<button class="cmd-btn" data-pow-cmd="enter_street_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Уличная гонка · $1,000' : 'Street Race · $1,000')}</button>` : '<span class="muted">—</span>'}</td>
        </tr>`).join('');
      streetHTML = `
        <div class="card divider-top" id="street-racing-panel">
          <div class="section-title">${esc(ru ? 'Подпольные уличные гонки' : 'Underground Street Racing')}</div>
          <div class="data-table-wrap">
            <table class="data-table">
              <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th class="num">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="num">${esc(ru ? 'Тюнинг' : 'Tune')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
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
      const profBtns = gProfs.map((pr) => `
        <button class="cmd-btn" data-pow-cmd="gamble_session" data-pow-prof="${esc(pr.id)}" data-pow-stake="${esc(String(Math.max(Number(pr.min_stake_usd || 10000), 10000)))}" type="button"${gm.eligible ? '' : ' disabled'}>${esc(pr.label)}</button>
      `).join('');
      gambleHTML = `
        <div class="card divider-top" id="regulated-gambling-panel">
          <div class="section-header-row">
            <strong class="card-title">${esc(ru ? 'Регулируемые азартные игры' : 'Regulated Gambling')}</strong>
            <span class="pill ${gm.compulsion_active ? 'pill-crit' : gm.self_excluded ? 'pos' : ''}">${gm.self_excluded ? esc(ru ? `Самоисключение · ${formatMonths(gm.self_excluded_months, state.lang)}` : `Self-Excluded · ${formatMonths(gm.self_excluded_months, state.lang)}`) : esc(`${ru ? 'Риск зависимости' : 'Compulsion'} ${Math.round(gm.compulsion_risk || 0)}/100`)}</span>
          </div>
          <div class="kpi-strip">
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Сессий / мес.' : 'Sessions / mo')}</div><div class="kpi-val">${esc(String(gm.monthly_sessions ?? 0))}/${esc(String(gm.max_monthly_sessions ?? 6))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Всего ставок' : 'Total Wagered')}</div><div class="kpi-val">${esc(formatMoney(gm.total_wagered))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Всего выплат' : 'Total Won')}</div><div class="kpi-val">${esc(formatMoney(gm.total_won))}</div></div>
            <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Возраст' : 'Legal Age')}</div><div class="kpi-val">${gm.jurisdiction_legal ? `${esc(String(gm.min_gambling_age ?? 18))}+` : esc(ru ? 'Запрещено' : 'Banned')}</div></div>
          </div>
          <div class="action-row">
            ${profBtns}
            <button class="cmd-btn cmd-primary" data-pow-cmd="toggle_gambling_self_exclusion" type="button">${esc(ru ? 'Самоисключение · 12 мес.' : 'Self-Exclude · 12m')}</button>
          </div>
        </div>`;
    }

    const legalClean = String(m.legal_status || '').toLowerCase() === 'clean' || String(m.legal_status || '').toLowerCase() === 'чист';
    const prisonRoutines = Array.isArray(m.routines) ? m.routines : [];
    const prisonHTML = m.incarcerated && prisonRoutines.length ? `
      <div class="card" id="prison-routine-panel">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Тюремный режим и УДО' : 'Custodial Prison Routine & Parole')}</strong>
          <span class="pill warn">${esc(formatMonths(m.prison_months_left || 0, state.lang))} · ${esc(ru ? 'Поведение' : 'Behavior')} ${Math.round(m.good_behavior || 0)}%</span>
        </div>
        <div class="card-grid-2">
          ${prisonRoutines.map((rt) => `
            <div class="sub-card ${rt.active ? 'selected-card' : ''}">
              <div class="kv-row"><strong>${esc(rt.title)}</strong>${rt.active ? `<span class="pill pos">${esc(ru ? 'Активен' : 'Active')}</span>` : ''}</div>
              <div class="muted small-note">${esc(rt.desc)}</div>
              <button class="cmd-btn ${rt.active ? 'cmd-primary' : ''}" data-pow-cmd="set_prison_routine" data-pow-id="${esc(rt.id)}" ${rt.active ? 'disabled' : ''} type="button">${esc(rt.active ? (ru ? 'Текущий' : 'Current') : (ru ? 'Выбрать' : 'Select'))}</button>
            </div>`).join('')}
        </div>
      </div>` : '';
    wrap.innerHTML = `
      ${prisonHTML}
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Правовой статус' : 'Legal Status')}</div><div class="kpi-val ${legalClean ? 'pos' : 'warn'}">${esc(m.legal_status || (ru ? 'Чист' : 'Clean'))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Розыск' : 'Illicit Heat')}</div><div class="kpi-val ${heat >= 50 ? 'neg' : 'warn'}">${esc(String(heat))}/100</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Ранг в синдикате' : 'Syndicate Rank')}</div><div class="kpi-val accent">${esc(m.syndicate_rank || (ru ? 'Нет' : 'None'))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Судимости' : 'Convictions')}</div><div class="kpi-val">${esc(String(m.convictions ?? 0))}</div></div>
        ${Number(m.prison_months_left) > 0 ? `<div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Срок заключения' : 'Prison Left')}</div><div class="kpi-val neg">${esc(formatMonths(m.prison_months_left, state.lang))}</div></div>` : ''}
      </div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Операция' : 'Operation')}</th><th>${esc(ru ? 'Уровень' : 'Tier')}</th><th class="num">${esc(ru ? 'Успех' : 'Success')}</th><th class="num">${esc(ru ? 'Риск ареста' : 'Arrest Risk')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${rows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Нет доступных операций для текущего статуса.' : 'No illicit operations available at current age or status.')}</td></tr>`}</tbody>
        </table>
      </div>
      ${streetHTML}
      ${gambleHTML}`;
  } else if (sub === 'civic') {
    const approval = Number(m.approval ?? 0);
    const parties = m.parties || [];
    const bill = m.active_bill || null;
    const budget = m.national_budget || null;
    const postOffice = m.post_office || null;
    const rivals = m.rivals || [];

    const partyRows = parties.map((p) => `
      <tr>
        <td class="bold">${esc(p.name)}</td>
        <td class="num">${Number(p.seat_share_pct || 0).toFixed(0)}%</td>
        <td class="num">${Number(p.approval_pct || 0).toFixed(0)}%</td>
        <td class="num muted">E:${Number(p.econ_axis || 0).toFixed(2)} · I:${Number(p.inst_axis || 0).toFixed(2)}</td>
        <td>${p.banned ? `<span class="pill pill-crit">${esc(ru ? 'Запрещена' : 'Banned')}</span>` : p.is_ruling ? `<span class="pill pos">${esc(ru ? 'Правящая' : 'Ruling')}</span>` : p.in_coalition ? `<span class="pill pill-accent">${esc(ru ? 'Коалиция' : 'Coalition')}</span>` : '<span class="muted">—</span>'}</td>
        <td>
          <div class="action-row">
            ${!p.banned && m.can_vote ? `<button class="cmd-btn" data-pow-cmd="cast_election_vote" data-pow-pid="${esc(p.id)}" type="button">${esc(ru ? 'Голос' : 'Vote')}</button>` : ''}
            ${!p.banned && age >= 18 ? `<button class="cmd-btn" data-pow-cmd="contest_primary" data-pow-pid="${esc(p.id)}" type="button">${esc(ru ? 'Праймериз' : 'Primary')}</button>` : ''}
          </div>
        </td>
      </tr>`).join('');

    const rows = items.map((r) => {
      const cmdName = r.track_mode === 'appointment' ? 'apply_civic_appointment' : 'declare_candidacy';
      const btnLbl = r.track_mode === 'appointment' ? (ru ? 'Заявка' : 'Apply') : (ru ? 'Кампания' : 'Campaign');
      return `
      <tr>
        <td class="bold">${esc(r.role_badge || ('R' + String(r.rung)))}</td>
        <td>${esc(r.title)}</td>
        <td class="num">${esc(r.salary_text || '—')}</td>
        <td><span class="pill ${r.eligible ? 'pos' : ''}">${esc(r.status || (r.eligible ? (ru ? 'Доступно' : 'Eligible') : (ru ? 'Закрыто' : 'Locked')))}</span></td>
        <td>${r.eligible ? `<button class="cmd-btn cmd-primary" data-pow-cmd="${esc(cmdName)}" data-pow-rung="${esc(String(r.rung))}" data-pow-role="${esc(r.role || '')}" data-pow-port="${esc(r.portfolio || '')}" type="button">${esc(btnLbl)}</button>` : '—'}</td>
      </tr>`;
    }).join('');

    const billHTML = `
      <div class="card divider-top" id="civic-parliament-panel">
        <div class="section-header-row">
          <strong class="card-title">${esc(ru ? 'Парламент, законопроекты и госбюджет' : 'Parliament, Legislation & National Budget')}</strong>
          <span class="pill">${esc(ru ? `Долг/ВВП ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%` : `Debt/GDP ${Math.round(Number(m.debt_to_gdp || 0) * 100)}%`)}${m.sovereign_rating ? ` · ${esc(m.sovereign_rating)}` : ''}</span>
        </div>
        ${bill ? `<div class="muted small-note">${esc(bill.policy_label)} · <strong>${esc(bill.stage_label)}</strong> · ${Number(bill.support_pct || 0).toFixed(1)}%</div>` : ''}
        ${age >= 18 ? `<div class="action-row">
          ${(!bill || bill.stage === 'passed' || bill.stage === 'overridden' || bill.stage === 'failed') ? `<button class="cmd-btn" data-pow-cmd="draft_legislation" data-pow-pol="education_funding" type="button">${esc(ru ? 'Внести законопроект' : 'Draft Bill')}</button>` : ''}
          ${bill && bill.can_amend ? `<button class="cmd-btn" data-pow-cmd="negotiate_amendment" data-pow-tactic="bipartisan_compromise" type="button">${esc(ru ? 'Поправка +8.5%' : 'Amend +8.5%')}</button>` : ''}
          ${bill && bill.can_vote_floor ? `<button class="cmd-btn cmd-primary" data-pow-cmd="negotiate_amendment" data-pow-tactic="call_floor_vote" type="button">${esc(ru ? 'Голосование' : 'Floor Vote')}</button>` : ''}
          ${bill && bill.can_sign_veto ? `<button class="cmd-btn cmd-primary" data-pow-cmd="veto_legislation" data-pow-act="sign" type="button">${esc(ru ? 'Подписать закон' : 'Sign Law')}</button><button class="cmd-btn" data-pow-cmd="veto_legislation" data-pow-act="veto" type="button">${esc(ru ? 'Вето' : 'Veto')}</button>` : ''}
          ${bill && bill.can_override ? `<button class="cmd-btn cmd-primary" data-pow-cmd="veto_legislation" data-pow-act="override_veto" type="button">${esc(ru ? 'Преодолеть вето 2/3' : 'Override Veto 2/3')}</button>` : ''}
          ${budget && budget.can_enact ? `<button class="cmd-btn cmd-primary" data-pow-cmd="set_national_budget" type="button">${esc(ru ? 'Утвердить бюджет' : 'Enact National Budget')}</button>` : ''}
        </div>` : `<div class="muted small-note">${esc(ru ? 'Участие в выборах и политике открывается с 18 лет.' : 'Voting and political office unlock at age 18.')}</div>`}
      </div>`;

    const postHTML = postOffice && postOffice.eligible ? `
      <div class="card divider-top" id="civic-post-office-panel">
        <div class="section-title">${esc(ru ? 'Экс-лидер и общественное наследие' : 'Post-Presidency & Elder Statesperson')}</div>
        <div class="kpi-strip">
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Высший пост' : 'Peak Office')}</div><div class="kpi-val accent">${esc(postOffice.peak_office_text || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пенсия' : 'Ex-Leader Pension')}</div><div class="kpi-val pos">${esc(postOffice.monthly_pension_text || '—')}</div></div>
          <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Дипмиссии' : 'Envoy Missions')}</div><div class="kpi-val">${esc(String(postOffice.envoy_missions_completed ?? 0))}</div></div>
        </div>
        <div class="action-row">
          ${postOffice.can_publish_memoir ? `<button class="cmd-btn cmd-primary" data-pow-cmd="publish_political_memoir" type="button">${esc(ru ? 'Опубликовать мемуары' : 'Publish Memoir')}</button>` : ''}
          ${postOffice.can_establish_foundation ? `<button class="cmd-btn" data-pow-cmd="establish_presidential_foundation" type="button">${esc(ru ? 'Президентский фонд' : 'Presidential Foundation')}</button>` : ''}
          ${postOffice.can_accept_envoy ? `<button class="cmd-btn" data-pow-cmd="accept_envoy_mission" type="button">${esc(ru ? 'Миссия спецпосланника' : 'Envoy Mission')}</button>` : ''}
        </div>
      </div>` : '';

    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Строй' : 'Track')}</div><div class="kpi-val">${esc(m.civic_track || '—')}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Пост' : 'Office')}</div><div class="kpi-val accent">${esc(m.title || (ru ? 'Гражданин' : 'Private Citizen'))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Рейтинг' : 'Approval')}</div><div class="kpi-val ${approval >= 50 ? 'pos' : 'warn'}">${esc(String(Math.round(approval)))}%</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Право / Индекс корр.' : 'Rule of Law / CPI')}</div><div class="kpi-val">${Math.round(Number(m.rule_of_law || 0))}/${Math.round(Number(m.corruption_index || 0))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Коалиция' : 'Coalition Spread')}</div><div class="kpi-val">${Number(m.coalition_diameter || 0).toFixed(2)}</div></div>
      </div>
      ${age >= 18 ? `<div class="action-row">
        ${m.can_vote ? `<button class="cmd-btn cmd-primary" data-pow-cmd="cast_election_vote" data-pow-pid="" type="button">${esc(ru ? 'Проголосовать на выборах' : 'Cast Citizen Ballot')}</button>` : ''}
        ${m.can_found_party ? `<button class="cmd-btn" data-pow-cmd="found_political_party" type="button">${esc(ru ? 'Основать партию' : 'Found Political Party')}</button>` : ''}
        ${m.is_party_leader ? `<button class="cmd-btn" data-pow-cmd="recruit_party_candidate" type="button">${esc(ru ? 'Привлечь кандидата' : 'Recruit Candidate')}</button>` : ''}
        ${rivals.length > 0 ? `<span class="pill warn">${esc(ru ? `Соперники: ${rivals.length}` : `Rivals: ${rivals.length}`)}</span>` : ''}
      </div>` : ''}
      <div class="section-title">${esc(ru ? 'Политические партии и парламент' : 'Political Parties & Parliament')}</div>
      <div class="data-table-wrap">
        <table class="data-table" id="civic-parties-table">
          <thead><tr><th>${esc(ru ? 'Партия' : 'Party')}</th><th class="num">${esc(ru ? 'Места' : 'Seats')}</th><th class="num">${esc(ru ? 'Рейтинг' : 'Approval')}</th><th class="num">${esc(ru ? 'Оси' : 'Axes')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${partyRows || `<tr><td colspan="6" class="muted">${esc(ru ? 'Нет активных партий.' : 'No active parties.')}</td></tr>`}</tbody>
        </table>
      </div>
      <div class="section-title divider-top">${esc(ru ? 'Конституционная лестница должностей · R1–R5' : 'Constitutional Office Ladder · R1–R5')}</div>
      <div class="data-table-wrap">
        <table class="data-table" id="civic-ladder-table">
          <thead><tr><th>${esc(ru ? 'Ранг' : 'Role')}</th><th>${esc(ru ? 'Должность' : 'Office')}</th><th class="num">${esc(ru ? 'Оклад' : 'Stipend')}</th><th>${esc(ru ? 'Статус' : 'Status')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${rows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Лестница должностей недоступна в текущей юрисдикции.' : 'Civic ladder unavailable for current jurisdiction.')}</td></tr>`}</tbody>
        </table>
      </div>
      ${billHTML}
      ${postHTML}`;
  } else if (sub === 'items') {
    const owned = items.filter((r) => r.group === 'owned');
    const catalog = items.filter((r) => r.group === 'catalog');
    const ownedRows = owned.map((r) => `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(humanizeEnum(r.category))}</td>
        <td class="num pos">${esc(formatMoney(r.resale))}</td>
        <td class="num muted">${esc(r.upkeep || '—')}</td>
        <td><button class="cmd-btn" data-pow-cmd="sell_item" data-pow-eid="${esc(r.entity_id)}" type="button">${esc(ru ? 'Продать' : 'Sell')}</button></td>
      </tr>`).join('');
    const catRows = catalog.map((r) => {
      const avail = r.available !== false;
      const lockTxt = r.lock_reason || (r.min_age && age < r.min_age ? `${r.min_age}+` : (ru ? 'Закрыто' : 'Locked'));
      return `
      <tr>
        <td class="bold">${esc(r.name)}</td>
        <td>${esc(humanizeEnum(r.category))}</td>
        <td class="num">${esc(formatMoney(r.price))}</td>
        <td class="num muted">${esc(formatMoney(r.upkeep))}/${esc(ru ? 'мес.' : 'mo')}</td>
        <td>${r.owned
          ? `<span class="pill pos">${esc(ru ? 'В наличии' : 'Owned')}</span>`
          : avail
            ? `<button class="cmd-btn cmd-primary" data-pow-cmd="buy_item" data-pow-def="${esc(r.def_id)}" type="button">${esc(ru ? 'Купить' : 'Buy')}</button>`
            : `<span class="pill" title="${esc(lockTxt)}">${icon('lock', 'ico-xs')} ${esc(lockTxt)}</span>`}</td>
      </tr>`;
    }).join('');

    const gar = extra.garage;
    const gm = (gar && gar.meta) || {};
    const gVehs = (gar && gar.items) || [];
    let garageHTML = '';
    if (gar) {
      if (!gVehs.length) {
        garageHTML = `
          <div class="discover-card" id="garage-motorsport-panel">
            <div class="discover-card-copy">
              <strong class="card-title">${icon('car', 'ico')} ${esc(ru ? 'Гараж и автоспорт' : 'Garage & Motorsport')}</strong>
              <div class="muted small-note">${esc(ru
                ? `Приобретите автомобиль или мотоцикл из каталога ниже, чтобы открыть ТО, тюнинг и трековые заезды. Права: авто ${gm.min_car_license_age || 18}+ · мопед ${gm.min_moped_license_age || 16}+.`
                : `Purchase a car or motorcycle from the catalog below to unlock maintenance, tuning, and circuit racing. Licenses: Car ${gm.min_car_license_age || 18}+ · Moped ${gm.min_moped_license_age || 16}+.`)}</div>
            </div>
            <span class="pill">0/${esc(String(gm.max_vehicles ?? 24))}</span>
          </div>`;
      } else {
        const garRows = gVehs.map((v) => {
          const tradeTarget = v.item_id === 'commuter_car' ? 'ev_crossover' : 'commuter_car';
          return `
          <tr>
            <td class="bold">${esc(v.name)}</td>
            <td>${esc(v.kind_label || humanizeEnum(v.kind))}</td>
            <td class="num">${Math.round(v.condition || 0)}%</td>
            <td class="num">T${v.tuning_tier || 0}</td>
            <td class="num pos">${esc(formatMoney(v.trade_in_credit))}</td>
            <td class="num">${v.wins || 0}/${v.races_entered || 0}</td>
            <td>
              <div class="action-row">
                ${v.can_maintain ? `<button class="cmd-btn" data-pow-cmd="maintain_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'ТО' : 'Maintain')}</button>` : ''}
                ${v.can_tune ? `<button class="cmd-btn" data-pow-cmd="tune_vehicle" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Тюнинг' : 'Tune')}</button>` : ''}
                ${v.can_circuit_race ? `<button class="cmd-btn cmd-primary" data-pow-cmd="enter_circuit_race" data-pow-vid="${esc(v.id)}" type="button">${esc(ru ? 'Трек' : 'Circuit')}</button>` : ''}
                <button class="cmd-btn" data-pow-cmd="trade_in_vehicle" data-pow-vid="${esc(v.id)}" data-pow-target="${esc(tradeTarget)}" type="button">${esc(ru ? 'Трейд-ин' : 'Trade-In')}</button>
              </div>
            </td>
          </tr>`;
        }).join('');
        garageHTML = `
          <div class="card divider-top" id="garage-motorsport-panel">
            <div class="section-header-row">
              <strong class="card-title">${esc(ru ? 'Гараж и автоспорт' : 'Garage & Motorsport')}</strong>
              <span class="pill">${esc(String(gm.country_iso3 || ''))} · ${esc(ru ? `Авто ${gm.min_car_license_age || 18}+ · Мопед ${gm.min_moped_license_age || 16}+` : `Car ${gm.min_car_license_age || 18}+ · Moped ${gm.min_moped_license_age || 16}+`)}${gm.license_suspended ? ` · ${esc(ru ? `Лишение ${formatMonths(gm.suspended_months_left, state.lang)}` : `Suspended ${formatMonths(gm.suspended_months_left, state.lang)}`)}` : ''}</span>
            </div>
            <div class="kpi-strip">
              <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Транспорт' : 'Vehicles')}</div><div class="kpi-val">${esc(String(gm.vehicle_count ?? 0))}/${esc(String(gm.max_vehicles ?? 24))}</div></div>
              <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Хранение / мес.' : 'Storage / mo')}</div><div class="kpi-val">${esc(formatMoney(gm.monthly_storage))}</div></div>
              <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Победы на треке' : 'Circuit Wins')}</div><div class="kpi-val pos">${esc(String(gm.career_circuit_wins ?? 0))}</div></div>
              <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Призовые' : 'Race Purses')}</div><div class="kpi-val accent">${esc(formatMoney(gm.total_race_purses))}</div></div>
            </div>
            <div class="data-table-wrap">
              <table class="data-table">
                <thead><tr><th>${esc(ru ? 'Транспорт' : 'Vehicle')}</th><th>${esc(ru ? 'Класс' : 'Kind')}</th><th class="num">${esc(ru ? 'Сост.' : 'Cond')}</th><th class="num">${esc(ru ? 'Тюнинг' : 'Tune')}</th><th class="num">${esc(ru ? 'Трейд-ин 65%' : 'Trade-In 65%')}</th><th class="num">${esc(ru ? 'Поб / Гон' : 'W / R')}</th><th>${esc(ru ? 'Действия' : 'Actions')}</th></tr></thead>
                <tbody>${garRows}</tbody>
              </table>
            </div>
          </div>`;
      }
    }

    wrap.innerHTML = `
      <div class="kpi-strip">
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'В собственности' : 'Owned Assets')}</div><div class="kpi-val">${esc(String(m.owned_count ?? owned.length))}</div></div>
        <div class="kpi-box"><div class="kpi-lbl">${esc(ru ? 'Каталог товаров' : 'Catalog Items')}</div><div class="kpi-val">${esc(String(m.catalog_count ?? catalog.length))}</div></div>
      </div>
      ${garageHTML}
      <div class="section-title divider-top">${esc(ru ? 'Личное имущество и реликвии' : 'Owned Personal Items & Heirlooms')}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Предмет' : 'Item')}</th><th>${esc(ru ? 'Категория' : 'Category')}</th><th class="num">${esc(ru ? 'Перепродажа' : 'Resale')}</th><th class="num">${esc(ru ? 'Содержание' : 'Upkeep')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${ownedRows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Личных предметов длительного пользования пока нет.' : 'No durable personal items owned yet.')}</td></tr>`}</tbody>
        </table>
      </div>
      <div class="section-title divider-top">${esc(ru ? 'Каталог приобретений' : 'Acquisition Catalog')}</div>
      <div class="data-table-wrap">
        <table class="data-table">
          <thead><tr><th>${esc(ru ? 'Предмет' : 'Item')}</th><th>${esc(ru ? 'Категория' : 'Category')}</th><th class="num">${esc(ru ? 'Цена' : 'Price')}</th><th class="num">${esc(ru ? 'Расход / мес.' : 'Monthly Upkeep')}</th><th>${esc(ru ? 'Действие' : 'Action')}</th></tr></thead>
          <tbody>${catRows || `<tr><td colspan="5" class="muted">${esc(ru ? 'Каталог пуст.' : 'Catalog empty.')}</td></tr>`}</tbody>
        </table>
      </div>`;
  }

  wrap.querySelectorAll('[data-pow-cmd]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const cmd = btn.dataset.powCmd;
      if (!onApply) return;
      if (cmd === 'negotiate_nda') {
        onApply(cmd, { secret_id: btn.dataset.powId, payment_mode: 'lump_sum' });
      } else if (cmd === 'counter_intel') {
        const mode = btn.dataset.powMode || 'sweep_leaks';
        const payload = { mode };
        if (btn.dataset.powId) payload.secret_id = btn.dataset.powId;
        onApply(cmd, payload);
      } else if (cmd === 'preemptive_confess') {
        onApply(cmd, { secret_id: btn.dataset.powId });
      } else if (cmd === 'hire_pi') {
        const contacts = (state.bundle && state.bundle.contacts) || [];
        const target = contacts.find((c) => c.alive !== false && Number(c.entity_id) > 0);
        onApply(cmd, { target_id: Number((target && target.entity_id) || 0), tier: Number(btn.dataset.powTier || 1) });
      } else if (cmd === 'corporate_espionage') {
        const mkts = (state.fullMarkets && state.fullMarkets.length ? state.fullMarkets : (state.bundle && state.bundle.markets)) || [];
        const firstMkt = mkts.find((mk) => Number(mk.entity_id) > 0);
        const targetId = Number(btn.dataset.powTargetId || (firstMkt && firstMkt.entity_id) || 0);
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
        onApply(cmd, { offense_id: btn.dataset.powId });
      } else if (cmd === 'set_prison_routine') {
        onApply(cmd, { routine: btn.dataset.powId });
      } else if (cmd === 'declare_candidacy') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'apply_civic_appointment') {
        onApply(cmd, { target_rung: Number(btn.dataset.powRung), target_role: btn.dataset.powRole || '', portfolio: btn.dataset.powPort || '' });
      } else if (cmd === 'cast_election_vote') {
        onApply(cmd, { party_id: btn.dataset.powPid || '' });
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
        onApply(cmd, { vehicle_id: btn.dataset.powVid, wager_usd: 100000 });
      } else if (cmd === 'gamble_session') {
        onApply(cmd, { game_profile: btn.dataset.powProf, stake_usd: Number(btn.dataset.powStake || 10000) });
      } else if (cmd === 'toggle_gambling_self_exclusion') {
        onApply(cmd, { months: 12, start_therapy: true });
      }
    });
  });
}
