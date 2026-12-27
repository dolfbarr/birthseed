/* Right-Pane Kinship/Opportunities, Separated Timelines Modal, Context-Aware Actions Palette, Main Menu, Save/Load & 5-Tab Settings */

import { state, $, THEMES, getThemeLabel, isLightTheme, showToast, updateNotificationBadge } from './state.js';
import { esc, formatMonths } from './format.js';
import { t, icon, humanizeEnum, localizeTimelineLabel, localizeCountryISO } from './i18n_ui.js';
import { resolveText, emptyState } from './ui_kit.js';
import { buildTypologyEmblemSVG } from './render_viz.js';

function localizeActionProse(txt, ru) {
  const s = resolveText(txt, '');
  if (!ru || !s) return s;
  return s
    .replace(/\bLikely\b/g, t('act.odds_likely'))
    .replace(/\bStretch\b/g, t('act.odds_stretch'))
    .replace(/\bDream\b/g, t('act.odds_dream'));
}

export function renderKinship(contacts, copy, onOpenPersonDossier) {
  const el = $('kinship-list');
  if (!el) return;
  const ru = state.lang === 'ru';
  if (!contacts || !contacts.length) {
    el.innerHTML = `<div class="muted small-note">${esc(copy.noContacts)}</div>`;
    return;
  }
  const darkMode = !isLightTheme(state.theme);
  el.innerHTML = contacts.slice(0, 6).map((c) => {
    const nm = c.full_name || c.name || '—';
    const rel = c.relation_label || humanizeEnum(c.relation);
    const agePart = c.age_years !== undefined && c.age_years !== null ? ` · ${c.age_years}` : '';
    const aff = Math.round(c.affinity ?? c.strength ?? 0);
    const showEmb = Number(c.typology_fog_tier || 0) >= 2 && Array.isArray(c.typology_axes) && c.typology_axes.length === 4;
    const emb = showEmb ? `<span class="emblem-24" title="${esc(c.typology_archetype_name || c.typology_archetype || '')}">${buildTypologyEmblemSVG(c.typology_axes, null, darkMode)}</span>` : '';
    const statusTxt = c.alive ? `${aff}%` : (ru ? 'Память' : 'Passed');
    const scoreCls = !c.alive ? 'muted small-note' : aff >= 75 ? 'pos bold' : 'muted bold';
    const pid = c.entity_id || c.person_id || '';
    return `
    <div class="bond-row ${pid ? 'u-pointer' : ''}" ${pid ? `data-open-dossier="${esc(String(pid))}" role="button" tabindex="0"` : ''}>
      <div class="bond-left">
        ${emb}
        <div class="bond-copy">
          <div class="bond-name">${esc(nm)}</div>
          <div class="bond-sub">${esc(rel)}${esc(agePart)}</div>
        </div>
      </div>
      <span class="num bond-score ${scoreCls}">${esc(statusTxt)}</span>
    </div>`;
  }).join('');
  if (onOpenPersonDossier) {
    el.querySelectorAll('[data-open-dossier]').forEach((row) => {
      const openFn = () => onOpenPersonDossier(Number(row.dataset.openDossier || 0));
      row.addEventListener('click', openFn);
      row.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); openFn(); } });
    });
  }
}

// Compute root timeline ID via parent_id chain so brand-new lives NEVER appear as branches of another life.
export function resolveTimelineRoot(tl, byId) {
  let cur = tl;
  const seen = new Set();
  while (cur && cur.parent_id && byId.has(cur.parent_id) && !seen.has(cur.id)) {
    seen.add(cur.id);
    cur = byId.get(cur.parent_id);
  }
  return (cur && cur.id) || (tl && tl.id) || '';
}

export function renderTimelines(timelines, onLoad) {
  const full = $('timeline-modal-list');
  const selA = $('diff-branch-a');
  const selB = $('diff-branch-b');
  const ru = state.lang === 'ru';
  const list = Array.isArray(timelines) ? timelines : [];
  const byId = new Map();
  list.forEach((tl) => byId.set(tl.id, tl));

  const activeTl = byId.get(state.timelineId) || list[0];
  const activeRoot = activeTl ? resolveTimelineRoot(activeTl, byId) : '';

  const currentBranches = list.filter((tl) => resolveTimelineRoot(tl, byId) === activeRoot);
  const otherLives = list.filter((tl) => resolveTimelineRoot(tl, byId) !== activeRoot);

  const renderRows = (rows) => rows.map((tl) => {
    const active = tl.id === state.timelineId;
    const parentObj = tl.parent_id ? byId.get(tl.parent_id) : null;
    const parentName = parentObj ? (parentObj.name || parentObj.id) : '';
    const ageSub = `${formatMonths(tl.head_tick || 0, state.lang)}${parentName ? ` · ${t('tl.from')} ${parentName}` : ''}`;
    return `
      <div class="branch-row ${active ? 'active' : ''}">
        <div>
          <div class="bold">${esc(tl.name || tl.id)} ${tl.is_ironman ? `<span class="pill pill-crit">${esc(ru ? 'Железная воля' : 'Ironman')}</span>` : ''}</div>
          <div class="muted small-note">${esc(ageSub)}</div>
        </div>
        ${active
          ? `<span class="pill pill-accent">${esc(t('tl.active'))}</span>`
          : `<button class="cmd-btn" data-load-tl="${esc(tl.id)}" type="button">${esc(t('tl.switch'))}</button>`}
      </div>`;
  }).join('');

  if (full) {
    full.innerHTML = `
      <div class="section-title">${esc(t('tl.current_branches'))}</div>
      <div class="compact-list">${renderRows(currentBranches) || '<div class="muted small-note">—</div>'}</div>
      ${otherLives.length ? `
        <div class="section-title divider-top">${esc(t('tl.other_lives'))}</div>
        <div class="compact-list">${renderRows(otherLives)}</div>` : ''}`;
  }

  if (selA && selB) {
    const opts = list.map((tl) => `<option value="${esc(tl.id)}">${esc(tl.name || tl.id)}</option>`).join('');
    const prevA = selA.value;
    const prevB = selB.value;
    selA.innerHTML = opts;
    selB.innerHTML = opts;
    if (list.some((tl) => tl.id === prevA)) selA.value = prevA;
    if (list.some((tl) => tl.id === prevB)) selB.value = prevB;
    else if (list.length > 1) selB.value = list[1].id;
  }

  if (full) {
    full.querySelectorAll('[data-load-tl]').forEach((btn) => {
      btn.addEventListener('click', () => onLoad && onLoad(btn.dataset.loadTl));
    });
  }
}

export function renderTimelineDiff(diff) {
  const el = $('timeline-diff-result');
  if (!el) return;
  const ru = state.lang === 'ru';
  if (!diff || !diff.metrics || !diff.metrics.length) {
    el.innerHTML = `<div class="muted small-note">${esc(t('tl.compare_empty'))}</div>`;
    return;
  }
  const tls = (state.bundle && state.bundle.timelines) || [];
  const byId = new Map(tls.map((tl) => [tl.id, tl.name || tl.id]));
  const lcaName = byId.get(diff.lca_branch) || diff.lca_branch || '—';

  const rows = diff.metrics.map((m) => {
    const delta = Number(m.delta_ba ?? m.delta ?? 0);
    const cls = delta > 0 ? 'pos' : delta < 0 ? 'neg' : 'muted';
    return `<tr>
      <td>${esc(humanizeEnum(m.metric))}</td>
      <td class="num">${Number(m.value_a || 0).toFixed(2)}</td>
      <td class="num">${Number(m.value_b || 0).toFixed(2)}</td>
      <td class="num ${cls}">${delta >= 0 ? '+' : ''}${delta.toFixed(2)}</td>
    </tr>`;
  }).join('');
  el.innerHTML = `<div class="muted small-note">${esc(ru ? 'Общий предок' : 'Common ancestor')}: ${esc(lcaName)} · ${esc(formatMonths(diff.lca_tick || 0, state.lang))}</div>
    <div class="data-table-wrap"><table class="data-table"><thead><tr><th>${esc(ru ? 'Показатель' : 'Metric')}</th><th class="num">${esc(ru ? 'Ветка A' : 'Branch A')}</th><th class="num">${esc(ru ? 'Ветка B' : 'Branch B')}</th><th class="num">Δ</th></tr></thead><tbody>${rows}</tbody></table></div>`;
}

let _oppActionHandler = null;
let _reopenDecisionHandler = null;

export function setNotificationHandlers({ onOppAction = null, onReopenDecision = null } = {}) {
  if (typeof onOppAction === 'function') _oppActionHandler = onOppAction;
  if (typeof onReopenDecision === 'function') _reopenDecisionHandler = onReopenDecision;
}

// Active Opportunities integrated cleanly into Notification Drawer + single toast on new ID (v3.2.1)
export function renderOpportunities(opps, copy, onOppAction) {
  if (typeof onOppAction === 'function') _oppActionHandler = onOppAction;
  const list = Array.isArray(opps) ? opps : [];
  const ru = state.lang === 'ru';
  if (!(state.seenOppIds instanceof Set)) state.seenOppIds = new Set();

  for (const o of list) {
    if (!o || !o.id) continue;
    if (!state.seenOppIds.has(o.id)) {
      state.seenOppIds.add(o.id);
      const titleTxt = resolveText(o.title, humanizeEnum(o.kind));
      showToast(`${ru ? 'Возможность' : 'Opportunity'}: ${titleTxt}`, false, 'milestone');
    }
  }
  updateNotificationBadge();

  const drawer = $('notif-drawer');
  if ($('notif-list') && (!drawer || !drawer.classList.contains('hidden'))) {
    renderNotificationsDrawer(state.notifications, state.notifFilter, {
      opps: list,
      onOppAction: onOppAction || _oppActionHandler,
      onReopenDecision: _reopenDecisionHandler,
    });
  }
}

export function renderScenarioOptions(scenarios) {
  const sel = $('new-scenario-select');
  if (!sel || !Array.isArray(scenarios) || !scenarios.length) return;
  const ru = state.lang === 'ru';
  const prev = sel.value;
  const diffRu = { easy: 'Лёгкий', normal: 'Обычный', medium: 'Средний', hard: 'Сложный', extreme: 'Экстрим' };
  sel.innerHTML = `<option value="">${esc(ru ? 'Свободная песочница' : 'Free Sandbox Birth')}</option>`
    + scenarios.map((sc) => {
      const diffLbl = ru ? (diffRu[String(sc.difficulty || '').toLowerCase()] || humanizeEnum(sc.difficulty)) : humanizeEnum(sc.difficulty);
      return `<option value="${esc(sc.id)}">${esc(sc.title)} · ${esc(diffLbl)}</option>`;
    }).join('');
  if (scenarios.some((s) => s.id === prev)) sel.value = prev;
}

export function renderDynamicSettingsOptions() {
  const ru = state.lang === 'ru';
  const themeSel = $('set-theme');
  if (themeSel) {
    themeSel.innerHTML = THEMES.map((id) => `<option value="${esc(id)}">${esc(getThemeLabel(id, state.lang))}</option>`).join('');
    themeSel.value = state.theme;
  }
  const langSel = $('set-lang');
  if (langSel && Array.isArray(state.languages) && state.languages.length) {
    langSel.innerHTML = state.languages.map((code) => {
      const lbl = code === 'en' ? 'English · EN' : code === 'ru' ? 'Русский · RU' : code.toUpperCase();
      return `<option value="${esc(code)}">${esc(lbl)}</option>`;
    }).join('');
    langSel.value = state.lang;
  }
  const ccySel = $('set-currency');
  if (ccySel && Array.isArray(state.displayCurrencies) && state.displayCurrencies.length) {
    ccySel.innerHTML = state.displayCurrencies.map((code) => {
      const lbl = code === 'local' ? (ru ? 'Местная валюта' : 'Local Currency') : code.toUpperCase();
      return `<option value="${esc(code)}">${esc(lbl)}</option>`;
    }).join('');
    ccySel.value = state.displayCurrency;
  }
  const unitsSel = $('set-units');
  if (unitsSel) {
    unitsSel.innerHTML = `<option value="metric">${esc(t('set.units_metric'))}</option><option value="imperial">${esc(t('set.units_imperial'))}</option>`;
    unitsSel.value = state.units || 'metric';
  }
  const cfSel = $('set-content-filter');
  if (cfSel) {
    cfSel.innerHTML = `<option value="standard">${esc(t('set.filter_standard'))}</option><option value="classroom">${esc(t('set.filter_classroom'))}</option>`;
    cfSel.value = state.contentFilter || 'standard';
  }
  const brSel = $('set-break-reminder');
  if (brSel) {
    brSel.innerHTML = [
      [0, ru ? 'Выкл.' : 'Off'],
      [45, ru ? 'Каждые 45 мин' : 'Every 45 min'],
      [60, ru ? 'Каждые 60 мин' : 'Every 60 min'],
      [90, ru ? 'Каждые 90 мин' : 'Every 90 min'],
      [120, ru ? 'Каждые 120 мин' : 'Every 120 min'],
    ].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
    brSel.value = String(state.breakReminderMinutes || 0);
  }
  const fsSel = $('set-font-scale');
  if (fsSel) fsSel.value = String(state.fontScale || 100);
  const psSel = $('set-play-speed');
  if (psSel) psSel.value = String(state.playSpeed || 1);

  const pbVal = state.displayPriceBasis || 'nominal';
  document.querySelectorAll('input[name="set_price_basis"]').forEach((r) => {
    r.checked = r.value === pbVal;
  });

  if ($('set-frightening')) $('set-frightening').checked = Boolean(state.leaveOutFrightening);
  if ($('set-pause-reflect')) $('set-pause-reflect').checked = Boolean(state.pauseAndReflect);
  if ($('set-hide-cards-auto')) $('set-hide-cards-auto').checked = Boolean(state.hideDecisionCardsAuto);
  if ($('set-tutorial-hints')) $('set-tutorial-hints').checked = Boolean(state.tutorialHintsEnabled);
  if ($('set-default-cadence')) {
    const el = $('set-default-cadence');
    el.innerHTML = [
      ['1m', ru ? '1 месяц' : '1 Month'],
      ['3m', ru ? '3 месяца' : '3 Months'],
      ['12m', ru ? '12 месяцев' : '12 Months'],
    ].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
    el.value = state.defaultCadence || '1m';
  }
  if ($('set-storyteller-preset')) {
    const el = $('set-storyteller-preset');
    el.innerHTML = [
      ['calm', ru ? 'Спокойный' : 'Calm'],
      ['balanced', ru ? 'Сбалансированный' : 'Balanced'],
      ['intense', ru ? 'Насыщенный' : 'Intense'],
    ].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
    el.value = state.storytellerPreset || 'balanced';
  }
  if ($('set-pronoun-policy')) {
    const el = $('set-pronoun-policy');
    el.innerHTML = [
      ['current', ru ? 'Текущие местоимения' : 'Current Pronouns'],
      ['historical', ru ? 'Исторические местоимения' : 'Historical Pronouns'],
    ].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
    el.value = state.pronounPolicy || 'current';
  }
  if ($('set-autopilot-preset')) {
    const el = $('set-autopilot-preset');
    el.innerHTML = [
      ['personality_driven', ru ? 'По характеру' : 'Personality-Driven'],
      ['balanced', ru ? 'Сбалансированный' : 'Balanced'],
      ['ambitious', ru ? 'Амбициозный' : 'Ambitious'],
      ['cautious', ru ? 'Осторожный' : 'Cautious'],
      ['underworld', ru ? 'Теневой' : 'Underworld'],
    ].map(([v, l]) => `<option value="${v}">${esc(l)}</option>`).join('');
    el.value = state.autopilotPreset || 'balanced';
  }
  const ms = state.autopilotMilestones || {};
  if ($('set-ap-ms-marriage')) $('set-ap-ms-marriage').checked = ms.marriage_or_proposal !== false;
  if ($('set-ap-ms-child')) $('set-ap-ms-child').checked = ms.child_birth_or_adoption !== false;
  if ($('set-ap-ms-grad')) $('set-ap-ms-grad').checked = ms.university_graduation !== false;
  if ($('set-ap-ms-layoff')) $('set-ap-ms-layoff').checked = ms.layoff_or_termination !== false;
  if ($('set-ap-ms-arrest')) $('set-ap-ms-arrest').checked = ms.arrest_indictment_audit !== false;
  if ($('set-ap-ms-reloc')) $('set-ap-ms-reloc').checked = ms.international_relocation !== false;
  if ($('set-ap-ms-illness')) $('set-ap-ms-illness').checked = ms.chronic_illness_or_crisis !== false;
  if ($('set-ap-ms-death')) $('set-ap-ms-death').checked = ms.death_or_heir_selection !== false;
  if ($('set-audio-enabled')) $('set-audio-enabled').checked = Boolean(state.audioEnabled);
  if ($('set-audio-master')) $('set-audio-master').value = String(state.masterVolume ?? 80);
  if ($('set-audio-music')) $('set-audio-music').value = String(state.musicVolume ?? 55);
  if ($('set-audio-sfx')) $('set-audio-sfx').value = String(state.sfxVolume ?? 65);
}

export function renderShortcutsHelpModal() {
  const body = $('shortcuts-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const rows = [
    ['Space', ru ? 'Старт / Пауза автопрокрутки времени' : 'Toggle Play / Pause'],
    ['1 – 5', ru ? 'Скорость симуляции (1x, 2x, 4x, 8x, 16x)' : 'Set Playback Speed (1x, 2x, 4x, 8x, 16x)'],
    ['.', ru ? 'Продвинуть время на 1 месяц' : 'Advance 1 month'],
    ['Ctrl+K / /', ru ? 'Открыть палитру действий' : 'Open Action Command Palette'],
    ['W', ru ? 'Открыть инспектор здоровья и стресса' : 'Open Vitals & Wellbeing Inspector'],
    ['F5 / Ctrl+S', ru ? 'Быстрое сохранение текущей жизни' : 'Quick Save Current Life'],
    ['F9', ru ? 'Открыть менеджер сохранений и загрузки' : 'Open Save / Load Manager'],
    ['B', ru ? 'Переключить Книгу жизни и Хронику' : 'Toggle Life Book & Chronicle'],
    ['F6 / T', ru ? 'Ветки времени и еженедельное испытание' : 'Timeline Branches & Weekly Challenge'],
    ['F2', ru ? 'Открыть настройки рабочей станции' : 'Open Workstation Settings'],
    ['1–9', ru ? 'Выбрать вариант в окне события' : 'Choose option in Decision Interrupt'],
    ['Esc', ru ? 'Закрыть окно / Главное меню' : 'Close Modal / Toggle Main Menu'],
    ['?', ru ? 'Показать эту справку по клавишам' : 'Show this Keyboard Shortcuts guide'],
  ];
  body.innerHTML = rows.map(([k, desc]) =>
    `<div class="kv-row"><kbd class="keycap">${esc(k)}</kbd><span class="small-note">${esc(desc)}</span></div>`
  ).join('');
}

const INTERNAL_WIRE_FIELD_RE = /^(?:seq|tick|idempotency_key)$/i;

function normalizeSchemaFieldType(f) {
  const raw = String((f && f.type) || 'string').toLowerCase();
  if (raw === 'bool' || raw === 'boolean') return 'boolean';
  if (raw === 'money_minor') return 'money_minor';
  if (raw === 'entity_id') return 'entity_id';
  if (raw === 'int' || raw === 'integer') return 'int';
  if (raw === 'float' || raw === 'number') return 'float';
  return 'string';
}

function resolveEntityOptionsForField(f) {
  const out = [];
  const seen = new Set();
  const pushOpt = (val, label) => {
    const k = String(val ?? '').trim();
    if (!k || seen.has(k)) return;
    seen.add(k);
    out.push({ value: k, label: String(label || k) });
  };
  if (Array.isArray(f && f.options) && f.options.length) {
    for (const o of f.options) {
      if (o && typeof o === 'object') pushOpt(o.value ?? o.id, o.label ?? o.name ?? o.title ?? o.value ?? o.id);
      else pushOpt(o, o);
    }
    return out;
  }
  const name = String((f && f.name) || '').toLowerCase();
  const views = (state && state.domainViews) || {};
  const bundle = (state && state.bundle) || {};
  if (/(?:^|_)(?:target|person|heir|child|partner|spouse|contact|mentor|friend)_id$/.test(name)) {
    const lists = [
      views.social_hub && views.social_hub.contacts,
      bundle.kinship,
      views.family_tree && views.family_tree.members,
    ];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const c of lst) {
        const id = c && (c.id ?? c.person_id ?? c.entity_id);
        if (id != null && id !== '') pushOpt(id, c.name || c.full_name || `#${id}`);
      }
    }
  } else if (/(?:^|_)(?:business|buyer_business|firm)_id$/.test(name)) {
    const lists = [views.businesses && views.businesses.items, bundle.businesses];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const b of lst) {
        const id = b && (b.id ?? b.business_id);
        if (id != null && id !== '') pushOpt(id, b.name || b.title || `#${id}`);
      }
    }
  } else if (/(?:^|_)property_id$/.test(name)) {
    const housingItems = (views.housing && Array.isArray(views.housing.items))
      ? views.housing.items.filter((i) => i && i.kind === 'property')
      : [];
    const lists = [housingItems, views.sanctuary && views.sanctuary.meta && views.sanctuary.meta.properties];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const p of lst) {
        const id = p && (p.id ?? p.property_id);
        if (id != null && id !== '') pushOpt(id, p.name || p.label || `#${id}`);
      }
    }
  } else if (/(?:^|_)loan_id$/.test(name)) {
    const housingLoans = (views.housing && Array.isArray(views.housing.items))
      ? views.housing.items.filter((i) => i && i.kind === 'loan')
      : [];
    const lists = [views.loans && views.loans.items, housingLoans];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const l of lst) {
        const id = l && (l.id ?? l.loan_id);
        if (id != null && id !== '') pushOpt(id, l.label || l.name || l.kind || `#${id}`);
      }
    }
  } else if (/(?:^|_)market_id$/.test(name)) {
    const lists = [state && state.fullMarkets, bundle.markets];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const m of lst) {
        const id = m && (m.id ?? m.market_id);
        if (id != null && id !== '') pushOpt(id, m.name || m.symbol || `#${id}`);
      }
    }
  } else if (/(?:^|_)pet_id$/.test(name)) {
    const pets = (views.identity && ((views.identity.meta && views.identity.meta.pets) || views.identity.pets)) || [];
    if (Array.isArray(pets)) {
      for (const p of pets) {
        const id = p && (p.id ?? p.pet_id);
        if (id != null && id !== '') pushOpt(id, p.name || p.species || `#${id}`);
      }
    }
  } else if (/(?:^|_)city_id$/.test(name)) {
    const lists = [views.mobility && views.mobility.cities, state && state.globalCityResults];
    for (const lst of lists) {
      if (!Array.isArray(lst)) continue;
      for (const c of lst) {
        const id = c && (c.city_id ?? c.id);
        if (id != null && id !== '') pushOpt(id, c.name || c.city_name || `#${id}`);
      }
    }
    if (bundle.overview && bundle.overview.city_id) {
      pushOpt(bundle.overview.city_id, bundle.overview.city_name || bundle.overview.city || `#${bundle.overview.city_id}`);
    }
  }
  return out;
}

function parseSchemaFieldValue(raw, typ) {
  if (typ === 'boolean') return { present: true, valid: true, value: Boolean(raw) };
  const s = String(raw ?? '').trim();
  if (s === '') return { present: false, valid: true, value: undefined };
  if (typ === 'int' || typ === 'entity_id') {
    const n = Number(s);
    if (!Number.isFinite(n) || !Number.isInteger(n)) return { present: true, valid: false, value: undefined };
    return { present: true, valid: true, value: Math.trunc(n) };
  }
  if (typ === 'float') {
    const n = Number(s);
    if (!Number.isFinite(n)) return { present: true, valid: false, value: undefined };
    return { present: true, valid: true, value: n };
  }
  if (typ === 'money_minor') {
    const n = Number(s);
    if (!Number.isFinite(n)) return { present: true, valid: false, value: undefined };
    return { present: true, valid: true, value: Math.round(n * 100) };
  }
  return { present: true, valid: true, value: s };
}

export function renderCommandSchemaForm(cmdObj, onPayloadChange, presetPayload = null, hubItem = null) {
  const wrap = $('cmd-schema-form');
  if (!wrap) return;
  const ru = state.lang === 'ru';
  const hasPreset = Boolean(presetPayload && typeof presetPayload === 'object' && Object.keys(presetPayload).length > 0);
  state.selectedCmdPayload = hasPreset ? { ...presetPayload } : {};
  state.selectedCmdValid = true;

  if (hubItem && !hubItem.cmdType && hubItem.intentId) {
    wrap.innerHTML = `<div class="muted small-note">${esc(ru ? 'Откроет соответствующий раздел управления.' : 'Opens the matching workspace panel or dialog.')}</div>`;
    return;
  }

  // PT-34: Omit noisy boilerplate "Параметры настроены автоматически."
  if (hasPreset) {
    wrap.innerHTML = hubItem && hubItem.costText
      ? `<div class="chip-row"><span class="pill num">${esc(hubItem.costText)}</span></div>`
      : '';
    return;
  }

  const allFields = (cmdObj && cmdObj.fields) || [];
  const fields = allFields.filter((f) => {
    if (!f || !f.name) return false;
    if (INTERNAL_WIRE_FIELD_RE.test(String(f.name)) && !f.required) return false;
    return true;
  });

  if (!fields.length) {
    wrap.innerHTML = '';
    return;
  }

  const fieldsHtml = fields.map((f, idx) => {
    const fid = `schema-f-${idx}`;
    const typ = normalizeSchemaFieldType(f);
    const label = f.title || humanizeEnum(f.name);
    const req = f.required ? ' *' : '';
    const reqAttr = f.required ? ' data-sf-required="1" required' : ' data-sf-required="0"';
    const minAttr = (f.min !== undefined && f.min !== null && f.min !== '') ? ` data-sf-min="${esc(String(f.min))}"` : '';
    const maxAttr = (f.max !== undefined && f.max !== null && f.max !== '') ? ` data-sf-max="${esc(String(f.max))}"` : '';

    if (typ === 'boolean') {
      const defBool = f.default === true || f.default === 'true';
      return `<label class="schema-field-inline" for="${fid}">
        <input id="${fid}" type="checkbox" data-sf-name="${esc(f.name)}" data-sf-type="boolean" data-sf-label="${esc(label)}" ${defBool ? 'checked' : ''}>
        <span>${esc(label)}${req}</span>
      </label>`;
    }
    if (Array.isArray(f.enum) && f.enum.length) {
      const defVal = (f.default !== undefined && f.default !== null && f.default !== '') ? String(f.default) : String(f.enum[0]);
      const opts = f.enum.map((v) => {
        const sv = String(v);
        return `<option value="${esc(sv)}" ${sv === defVal ? 'selected' : ''}>${esc(localizeActionProse(humanizeEnum(sv), ru))}</option>`;
      }).join('');
      return `<div class="schema-field">
        <label class="field-label" for="${fid}">${esc(label)}${req}</label>
        <select id="${fid}" class="text-input" data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}>${opts}</select>
      </div>`;
    }
    const isEntityLike = typ === 'entity_id' || /_id$/i.test(String(f.name || ''));
    if (isEntityLike) {
      const entityOpts = resolveEntityOptionsForField(f);
      if (entityOpts.length) {
        const defVal = (f.default !== undefined && f.default !== null && f.default !== '')
          ? String(f.default)
          : (f.required ? entityOpts[0].value : '');
        const blankOpt = f.required ? '' : `<option value="">${esc(ru ? '— Не выбрано —' : '— Select —')}</option>`;
        const opts = blankOpt + entityOpts.map((o) =>
          `<option value="${esc(o.value)}" ${o.value === defVal ? 'selected' : ''}>${esc(o.label)}</option>`
        ).join('');
        return `<div class="schema-field">
          <label class="field-label" for="${fid}">${esc(label)}${req}</label>
          <select id="${fid}" class="text-input" data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}>${opts}</select>
        </div>`;
      }
      if (typ === 'entity_id') {
        const defVal = (f.default !== undefined && f.default !== null) ? String(f.default) : '';
        return `<div class="schema-field">
          <label class="field-label" for="${fid}">${esc(label)}${req}</label>
          <input id="${fid}" class="text-input" type="number" step="1" min="1" data-sf-name="${esc(f.name)}" data-sf-type="entity_id" data-sf-label="${esc(label)}"${reqAttr}${minAttr || ' data-sf-min="1"'}${maxAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || (ru ? 'ID объекта' : 'Entity ID'))}">
        </div>`;
      }
    }
    if (typ === 'money_minor') {
      const defMinor = (f.default !== undefined && f.default !== null && f.default !== '') ? Number(f.default) : NaN;
      const defMajor = Number.isFinite(defMinor) ? String(defMinor / 100) : '';
      const minMajor = (f.min !== undefined && f.min !== null && f.min !== '') ? Number(f.min) / 100 : 0;
      const maxMajorAttr = (f.max !== undefined && f.max !== null && f.max !== '') ? ` max="${esc(String(Number(f.max) / 100))}"` : '';
      return `<div class="schema-field">
        <label class="field-label" for="${fid}">${esc(label)}${req}</label>
        <input id="${fid}" class="text-input" type="number" step="0.01" min="${esc(String(minMajor))}"${maxMajorAttr} data-sf-name="${esc(f.name)}" data-sf-type="money_minor" data-sf-label="${esc(label)}"${reqAttr}${minAttr || ' data-sf-min="0"'}${maxAttr} value="${esc(defMajor)}" placeholder="${esc(f.placeholder || f.description || '0.00')}">
      </div>`;
    }
    if (typ === 'int' || typ === 'float') {
      const step = typ === 'int' ? '1' : 'any';
      const defVal = (f.default !== undefined && f.default !== null) ? String(f.default) : '';
      const htmlMin = (f.min !== undefined && f.min !== null && f.min !== '') ? ` min="${esc(String(f.min))}"` : '';
      const htmlMax = (f.max !== undefined && f.max !== null && f.max !== '') ? ` max="${esc(String(f.max))}"` : '';
      return `<div class="schema-field">
        <label class="field-label" for="${fid}">${esc(label)}${req}</label>
        <input id="${fid}" class="text-input" type="number" step="${step}"${htmlMin}${htmlMax} data-sf-name="${esc(f.name)}" data-sf-type="${esc(typ)}" data-sf-label="${esc(label)}"${reqAttr}${minAttr}${maxAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
      </div>`;
    }
    const defVal = (f.default !== undefined && f.default !== null) ? String(f.default) : '';
    return `<div class="schema-field">
      <label class="field-label" for="${fid}">${esc(label)}${req}</label>
      <input id="${fid}" class="text-input" type="text" data-sf-name="${esc(f.name)}" data-sf-type="string" data-sf-label="${esc(label)}"${reqAttr} value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
    </div>`;
  }).join('');

  wrap.innerHTML = `${fieldsHtml}<div id="cmd-schema-validation" class="neg small-note hidden"></div>`;

  const syncFromForm = (notify = true) => {
    const obj = {};
    const errors = [];
    wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
      const name = inp.dataset.sfName;
      const typ = inp.dataset.sfType || 'string';
      const lbl = inp.dataset.sfLabel || name;
      const isReq = inp.dataset.sfRequired === '1';
      const rawVal = typ === 'boolean' ? Boolean(inp.checked) : inp.value;
      const parsed = parseSchemaFieldValue(rawVal, typ);
      if (!parsed.present) {
        if (isReq) {
          errors.push(ru ? `Заполните поле «${lbl}»` : `${lbl} is required`);
        }
        return;
      }
      if (!parsed.valid) {
        errors.push(ru ? `Некорректное значение в поле «${lbl}»` : `Invalid value for ${lbl}`);
        return;
      }
      if (typ === 'int' || typ === 'float' || typ === 'money_minor' || typ === 'entity_id') {
        if (inp.dataset.sfMin !== undefined && inp.dataset.sfMin !== '') {
          const minV = Number(inp.dataset.sfMin);
          if (Number.isFinite(minV) && parsed.value < minV) {
            const dispMin = typ === 'money_minor' ? (minV / 100).toFixed(2) : String(minV);
            errors.push(ru ? `Поле «${lbl}» должно быть не меньше ${dispMin}` : `${lbl} must be at least ${dispMin}`);
            return;
          }
        }
        if (inp.dataset.sfMax !== undefined && inp.dataset.sfMax !== '') {
          const maxV = Number(inp.dataset.sfMax);
          if (Number.isFinite(maxV) && parsed.value > maxV) {
            const dispMax = typ === 'money_minor' ? (maxV / 100).toFixed(2) : String(maxV);
            errors.push(ru ? `Поле «${lbl}» должно быть не больше ${dispMax}` : `${lbl} must be at most ${dispMax}`);
            return;
          }
        }
      }
      obj[name] = parsed.value;
    });
    state.selectedCmdPayload = obj;
    state.selectedCmdValid = errors.length === 0;
    const valBox = wrap.querySelector('#cmd-schema-validation') || $('cmd-schema-validation');
    if (valBox) {
      valBox.textContent = errors[0] || '';
      valBox.classList.toggle('hidden', errors.length === 0);
    }
    const applyBtn = $('btn-cmd-apply');
    if (applyBtn && errors.length > 0) {
      applyBtn.disabled = true;
    }
    if (notify && onPayloadChange) onPayloadChange();
  };

  syncFromForm(false);
  wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
    inp.addEventListener('input', () => syncFromForm(true));
    inp.addEventListener('change', () => syncFromForm(true));
  });
}

// Streamlined Plain-Language Action Preview Card (PT-34 / UP-09 / UP-52)
// Removes duplicate Ready pill and hides useless "Success Odds: 100%" on deterministic actions!
export function renderStructuredPreview(prev) {
  const box = $('cmd-preview-box');
  const applyBtn = $('btn-cmd-apply');
  if (!box) return;
  const ru = state.lang === 'ru';
  if (!prev) {
    if (applyBtn) applyBtn.disabled = true;
    box.innerHTML = `<div class="muted small-note">${esc(t('act.select_prompt'))}</div>`;
    return;
  }
  const ok = prev.valid === true && state.selectedCmdValid !== false;
  if (applyBtn) {
    applyBtn.disabled = !ok;
  }
  const deltas = Array.isArray(prev.guaranteed_deltas) ? prev.guaranteed_deltas : [];
  const odds = prev.odds;
  const rawOdds = odds && odds.final_odds !== undefined ? Math.round(Number(odds.final_odds) * 100) : null;
  const showOdds = rawOdds !== null && rawOdds < 100;
  const oddsTier = rawOdds === null ? '' : rawOdds >= 70 ? t('act.odds_likely') : rawOdds >= 35 ? t('act.odds_stretch') : t('act.odds_dream');
  const errMsg = localizeActionProse(prev.error_text || prev.error || '', ru);
  const summaryTxt = localizeActionProse(prev.summary || '', ru);

  // SA-59: Hide redundant empty preview box when an intent-only action already shows its subtitle in #cmd-selected-desc.
  if (ok && prev.intentOnly && !deltas.length && !showOdds && !errMsg) {
    box.innerHTML = '';
    return;
  }

  const effectChips = deltas.slice(0, 6).map((d) => {
    const lbl = localizeActionProse(resolveText(d.label, humanizeEnum(d.label && d.label.key)), ru);
    const rawDelta = String(d.delta || d.after || '').trim();
    const isNeg = rawDelta.startsWith('-');
    return `<span class="pill ${isNeg ? 'warn' : 'pos'}">${esc(lbl)}: <strong>${esc(rawDelta || '—')}</strong></span>`;
  }).join('');

  box.innerHTML = `
    <div class="preview-card ${ok ? 'preview-ok' : 'preview-blocked'}">
      ${(!ok || showOdds) ? `
      <div class="section-header-row">
        ${!ok ? `<span class="pill pill-crit">${esc(t('act.blocked'))}</span>` : '<span></span>'}
        ${showOdds ? `<span class="pill pill-accent num">${esc(t('act.odds'))}: ${rawOdds}% · ${esc(oddsTier)}</span>` : ''}
      </div>` : ''}
      ${errMsg ? `<div class="neg small-note">${esc(errMsg)}</div>` : ''}
      ${summaryTxt ? `<div class="small-note">${esc(summaryTxt)}</div>` : ''}
      ${effectChips
        ? `<div class="chip-row">${effectChips}</div>`
        : (!errMsg && !summaryTxt ? `<div class="muted small-note">${ok ? esc(ru ? 'Готово к выполнению.' : 'Ready to execute.') : ''}</div>` : '')}
    </div>`;
}

// Context-Aware Action Command Palette (960x660 Stitch UP-09 / UP-52 / PT-34 / PT-35)
export function renderCommandCatalog(filter, onSelect, onQuickRun = null) {
  const q = (filter || '').trim().toLowerCase();
  const ru = state.lang === 'ru';
  const hub = state.actionsHubData;
  const catTabsEl = $('cmd-cat-tabs');
  const toggleBtn = $('btn-cmd-toggle-locked');
  const el = $('cmd-list');
  if (!el) return;

  const cmdMap = new Map((state.commands || []).map((c) => [c.type, c]));

  let allItems = [];
  let cats = [];
  if (hub && Array.isArray(hub.items) && hub.items.length) {
    allItems = hub.items.filter((it) => it.visibility !== 'hidden').map((it) => ({
      key: it.id || it.cmd_type,
      cmdType: it.cmd_type || '',
      intentId: it.intent_id || '',
      title: localizeActionProse(it.title || humanizeEnum(it.cmd_type || it.id), ru),
      subtitle: localizeActionProse(it.subtitle || it.description || '', ru),
      category: it.category || 'general',
      catTitle: it.cat_title || humanizeEnum(it.category),
      available: Boolean(it.available),
      visibility: it.visibility || (it.available ? 'show' : 'locked'),
      lockReason: localizeActionProse(it.lock_reason || it.status_note || '', ru),
      costText: it.cost_text || '',
      payload: it.payload || null,
    }));
    cats = Array.isArray(hub.meta && hub.meta.categories) ? hub.meta.categories : [];
  } else {
    allItems = (state.commands || []).map((c) => ({
      key: c.type,
      cmdType: c.type,
      title: localizeActionProse(c.title || humanizeEnum(c.type), ru),
      subtitle: localizeActionProse(c.description || '', ru),
      category: c.category || 'general',
      catTitle: c.category_label || humanizeEnum(c.category),
      available: c.available !== false,
      visibility: c.available === false ? 'locked' : 'show',
      lockReason: localizeActionProse(c.lock_reason || '', ru),
      costText: '',
      payload: null,
    }));
  }

  const availCount = allItems.filter((i) => i.available).length;
  const lockedCount = allItems.filter((i) => !i.available).length;

  if (toggleBtn) {
    toggleBtn.classList.toggle('active-toggle', Boolean(state.actionsHubShowLocked));
    toggleBtn.innerHTML = `${icon('lock', 'ico-xs')} ${esc(t('act.show_locked'))} (${lockedCount})`;
  }

  if (catTabsEl) {
    const activeCat = state.actionsHubCategory || 'all';
    const tabsHTML = [
      `<button class="filter-pill ${activeCat === 'all' ? 'active' : ''}" data-hub-cat="all" type="button">${esc(t('act.available_now'))} (${availCount})</button>`,
      ...cats.map((c) => {
        const cnt = state.actionsHubShowLocked ? (c.ready_count + c.locked_count) : c.ready_count;
        if (cnt <= 0 && !state.actionsHubShowLocked) return '';
        return `<button class="filter-pill ${activeCat === c.id ? 'active' : ''}" data-hub-cat="${esc(c.id)}" type="button">${esc(c.title)} (${cnt})</button>`;
      }),
    ].join('');
    catTabsEl.innerHTML = tabsHTML;
    catTabsEl.querySelectorAll('[data-hub-cat]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.actionsHubCategory = btn.dataset.hubCat || 'all';
        renderCommandCatalog(filter, onSelect, onQuickRun);
      });
    });
  }

  const activeCat = state.actionsHubCategory || 'all';
  const filtered = allItems.filter((it) => {
    if (!state.actionsHubShowLocked && !it.available) return false;
    if (activeCat !== 'all' && it.category !== activeCat) return false;
    if (!q) return true;
    return it.title.toLowerCase().includes(q)
      || it.subtitle.toLowerCase().includes(q)
      || it.cmdType.toLowerCase().includes(q)
      || it.catTitle.toLowerCase().includes(q);
  });

  if (q && filtered.length < 5) {
    const seenCmds = new Set(filtered.map((f) => f.cmdType));
    (state.commands || []).forEach((c) => {
      if (seenCmds.has(c.type)) return;
      if (!state.actionsHubShowLocked && c.available === false) return;
      if (c.type.toLowerCase().includes(q) || (c.title && c.title.toLowerCase().includes(q)) || (c.category_label && c.category_label.toLowerCase().includes(q))) {
        filtered.push({
          key: c.type,
          cmdType: c.type,
          title: localizeActionProse(c.title || humanizeEnum(c.type), ru),
          subtitle: localizeActionProse(c.description || '', ru),
          category: c.category || 'general',
          catTitle: c.category_label || humanizeEnum(c.category),
          available: c.available !== false,
          visibility: c.available === false ? 'locked' : 'show',
          lockReason: localizeActionProse(c.lock_reason || '', ru),
          costText: '',
          payload: null,
        });
      }
    });
  }

  if ($('cmd-footer-meta')) {
    $('cmd-footer-meta').textContent = ru
      ? `${filtered.length} из ${allItems.length}`
      : `${filtered.length} of ${allItems.length}`;
  }

  el.innerHTML = filtered.map((c) => {
    const selected = state.selectedHubItem
      ? state.selectedHubItem.key === c.key
      : (c.cmdType && c.cmdType === state.selectedCmd);
    return `
      <div class="cmd-item ${selected ? 'selected' : ''} ${c.available ? '' : 'is-locked'}" data-cmd-key="${esc(c.key)}" data-cmd="${esc(c.cmdType)}" role="button" tabindex="0">
        <div class="cmd-item-row">
          <div class="cmd-item-copy">
            <span class="cmd-item-title bold" title="${esc(c.title)}">${esc(c.title)}</span>
            <div class="muted small-note cmd-item-meta">${esc(c.catTitle)}${c.costText ? ` · ${esc(c.costText)}` : ''}${c.lockReason && !c.available ? ` · ${esc(c.lockReason)}` : ''}</div>
          </div>
          ${c.available ? '' : `<span class="pill">${icon('lock', 'ico-xs')}</span>`}
        </div>
      </div>`;
  }).join('') || emptyState({ iconId: 'i-search', title: t('act.no_matches') });

  if (state.selectedHubItem && !filtered.some((x) => x.key === state.selectedHubItem.key)) {
    state.selectedHubItem = null;
    state.selectedCmd = '';
    state.selectedCmdPayload = {};
    if ($('cmd-selected-title')) $('cmd-selected-title').textContent = t('act.select_prompt');
    if ($('cmd-selected-desc')) $('cmd-selected-desc').textContent = '';
    if ($('cmd-selected-badge')) $('cmd-selected-badge').classList.add('hidden');
    if ($('cmd-schema-form')) $('cmd-schema-form').innerHTML = '';
    if ($('btn-cmd-apply')) {
      $('btn-cmd-apply').disabled = true;
      $('btn-cmd-apply').textContent = t('act.execute');
    }
    renderStructuredPreview(null);
  }

  el.querySelectorAll('.cmd-item').forEach((item) => {
    const pick = () => {
      const picked = filtered.find((x) => x.key === item.dataset.cmdKey) || filtered.find((x) => x.cmdType === item.dataset.cmd);
      if (!picked) return;
      state.selectedCmd = picked.cmdType;
      state.selectedHubItem = picked;
      const isIntentOnly = !picked.cmdType && Boolean(picked.intentId);
      const cmdObj = cmdMap.get(picked.cmdType) || { type: picked.cmdType, title: picked.title, fields: [] };
      if ($('cmd-selected-title')) $('cmd-selected-title').textContent = picked.title;
      if ($('cmd-selected-desc')) $('cmd-selected-desc').textContent = picked.subtitle || picked.lockReason || '';
      const badge = $('cmd-selected-badge');
      if (badge) {
        // PT-34: Never duplicate "Ready" pill; show badge only when action is locked/blocked!
        if (!picked.available) {
          badge.classList.remove('hidden');
          badge.className = 'pill pill-crit';
          badge.textContent = picked.lockReason || t('act.blocked');
        } else {
          badge.classList.add('hidden');
          badge.textContent = '';
        }
      }
      const applyBtn = $('btn-cmd-apply');
      if (applyBtn) {
        applyBtn.textContent = isIntentOnly
          ? (ru ? 'Открыть раздел' : 'Open Panel')
          : t('act.execute');
        applyBtn.disabled = !picked.available || (!picked.cmdType && !picked.intentId);
      }
      renderCommandSchemaForm(cmdObj, onSelect, picked.payload, picked);
      renderCommandCatalog(filter, onSelect, onQuickRun);
      if (picked.cmdType && picked.available && onSelect) {
        onSelect();
      } else if (isIntentOnly && picked.available) {
        renderStructuredPreview({
          valid: true,
          intentOnly: true,
        });
      } else {
        renderStructuredPreview({
          valid: false,
          error_text: picked.available ? '' : (picked.lockReason || t('act.blocked')),
        });
      }
    };
    item.addEventListener('click', () => pick());
    item.addEventListener('dblclick', () => {
      pick();
      const picked = filtered.find((x) => x.key === item.dataset.cmdKey) || filtered.find((x) => x.cmdType === item.dataset.cmd);
      if (picked && picked.available && onQuickRun) onQuickRun(picked);
    });
    item.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(); } });
  });

  if (!state.selectedHubItem && !state.selectedCmd && filtered.length > 0) {
    const firstEl = el.querySelector('.cmd-item:not(.is-locked)') || el.querySelector('.cmd-item');
    if (firstEl) firstEl.click();
  }
}

function localizeTimelineName(s, ru) {
  const raw = String(s || '')
    .replace(/^Random\s*·\s*Whole World$/i, ru ? 'Случайная · Весь мир' : 'Random · Whole World')
    .replace(/^Random\s*·\s*/i, ru ? 'Случайная · ' : 'Random · ');
  return localizeTimelineLabel(raw, ru ? 'ru' : 'en');
}

// 1:1 Stitch Editorial Main Menu Overlay (UP-05 / PT-01 / main_menu_save_load_light.html)
export function renderMainMenu(timelines, bundle, opts = {}) {
  const prev = $('main-menu-resume-preview');
  const ru = state.lang === 'ru';
  const ov = (bundle && bundle.overview) || {};
  const list = Array.isArray(timelines) ? timelines : [];
  const latest = list.find((tl) => tl.id === state.timelineId) || list[0] || null;
  const name = (latest && latest.character_name) || ov.full_name || (latest && localizeTimelineName(latest.name, ru)) || (ru ? 'Текущая жизнь' : 'Current Life');
  const loc = [
    (latest && latest.city) || ov.city_name,
    (latest && latest.country) || ov.country_name || (ov.country_iso3 ? localizeCountryISO(ov.country_iso3, '', state.lang) : ''),
  ].filter(Boolean).join(', ');
  const dateStr = (latest && latest.year)
    ? `${latest.year}-${String(latest.month || 1).padStart(2, '0')}`
    : String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  const nwStr = (latest && latest.net_worth_display) || (ov.net_worth_reserve && ov.net_worth_reserve.formatted) || '';
  const genNum = Number((latest && latest.generation) || ov.generation || 1);
  const agePart = ov.age_years !== undefined ? `${ru ? 'Возраст' : 'Age'} ${Math.floor(Number(ov.age_years))}` : '';

  if (prev) {
    prev.innerHTML = `
      <div class="main-menu-resume-meta">
        <div class="kv-row">
          <span class="section-title">${esc(t('menu.continue'))}</span>
          <span class="pill pos num">${esc(ru ? `Пок. ${genNum}` : `Gen ${genNum}`)}</span>
        </div>
        <div class="main-menu-resume-name">${esc(name)}</div>
        <div class="muted small-note num">${esc([agePart, dateStr, loc, nwStr].filter(Boolean).join(' · ') || (ru ? 'Активная сессия' : 'Active Session'))}</div>
      </div>`;
  }

  // Right Column 1: Live Weekly Challenge showcase card
  const wkEl = $('main-menu-weekly-card');
  if (wkEl) {
    const wk = opts.weekly || state.weeklySummary || null;
    const wkId = (wk && wk.week_id) || '2026-W52';
    const wkTitle = (wk && wk.title) || (ru ? 'Испытание недели' : 'Weekly Shared-Seed Challenge');
    const wkCode = (wk && wk.code) || '';
    wkEl.innerHTML = `
      <div class="section-header-row">
        <span class="section-title">${esc(t('menu.weekly'))}</span>
        <span class="pill warn num">${esc(wkId)}</span>
      </div>
      <div class="main-menu-serif-title">${esc(wkTitle)}</div>
      <div class="muted small-note">${esc(ru ? 'Единый детерминированный сид для сравнения стратегий.' : 'Shared deterministic seed for comparing strategies.')}</div>
      <div class="kv-row divider-top">
        <span class="muted small-note num">${esc(wkCode ? wkCode.slice(0, 18) : (ru ? 'Общий сид' : 'Shared Seed'))}</span>
        <button class="cmd-btn cmd-compact" data-menu-start-weekly type="button">${esc(ru ? 'Начать' : 'Start')}</button>
      </div>`;
    const wkBtn = wkEl.querySelector('[data-menu-start-weekly]');
    if (wkBtn && opts.onStartWeekly) {
      wkBtn.addEventListener('click', () => opts.onStartWeekly());
    }
  }

  // Right Column 2: Dynasty Legacy Ledger card
  const legEl = $('main-menu-legacy-card');
  if (legEl) {
    const hofItems = Array.isArray(opts.hof) ? opts.hof.slice(0, 3) : [];
    const rowsHtml = hofItems.length
      ? hofItems.map((h) => `
          <div class="kv-row main-menu-legacy-row">
            <div>
              <div class="bold small-note">${esc(h.full_name || h.name || '—')}</div>
              <div class="muted small-note num">${esc(h.lifespan || (h.age_years ? `${h.age_years}${ru ? 'л' : 'y'}` : ''))}</div>
            </div>
            <span class="num pos small-note bold">${esc(h.net_worth_display || h.final_nw || '')}</span>
          </div>`).join('')
      : `<div class="muted small-note">${esc(ru ? 'Завершённые жизни и династии появятся в Зале славы.' : 'Completed lives and dynasties are recorded in the Hall of Fame.')}</div>`;
    legEl.innerHTML = `
      <div class="section-header-row">
        <span class="section-title">${esc(t('menu.legacy'))}</span>
        <span class="muted small-note num">${hofItems.length ? `${hofItems.length} ${esc(ru ? 'недавн.' : 'recent')}` : esc(ru ? 'Летопись' : 'Ledger')}</span>
      </div>
      <div class="form-stack">${rowsHtml}</div>`;
  }

  // Right Column 3: Auto-Discovered Saves preview
  const savesEl = $('main-menu-saves-list');
  if (savesEl) {
    if (!list.length) {
      savesEl.innerHTML = `<div class="muted small-note">${esc(t('save_load.empty'))}</div>`;
    } else {
      savesEl.innerHTML = list.slice(0, 4).map((tl) => {
        const isActive = tl.id === state.timelineId;
        const rawName = String(tl.name || '').trim();
        const isGenericTlName = !rawName || /^(main|root|primary|new life|random life|custom birth|timeline|life|fork|br\d+\b)/i.test(rawName) || rawName === tl.id;
        const tlNameLoc = localizeTimelineName(rawName, ru);
        const charName = tl.character_name || tlNameLoc || tl.id;
        const cardTitle = (!isGenericTlName && tlNameLoc) ? tlNameLoc : charName;
        const tlLoc = [tl.city, tl.country].filter(Boolean).join(', ');
        const dateBit = tl.year ? `${tl.year}-${String(tl.month || 1).padStart(2, '0')}` : formatMonths(tl.head_tick || 0, state.lang);
        return `
          <div class="save-card ${isActive ? 'is-active' : ''}">
            <div class="kv-row">
              <div class="main-menu-save-copy">
                <strong class="pill-trunc" title="${esc(cardTitle)}"><span class="pill-trunc-text">${esc(cardTitle)}</span></strong>
                <div class="muted small-note num">${esc([tlLoc, dateBit, tl.net_worth_display].filter(Boolean).join(' · '))}</div>
              </div>
              ${isActive
                ? `<span class="pill pill-accent">${esc(t('tl.active'))}</span>`
                : `<button class="cmd-btn cmd-primary cmd-compact" data-menu-load-tl="${esc(tl.id)}" type="button">${esc(ru ? 'Загрузить' : 'Load')}</button>`}
            </div>
          </div>`;
      }).join('');
      if (opts.onLoadTimeline) {
        savesEl.querySelectorAll('[data-menu-load-tl]').forEach((btn) => {
          btn.addEventListener('click', () => opts.onLoadTimeline(btn.dataset.menuLoadTl));
        });
      }
    }
  }
}

// Save / Load Manager Modal [F9] (880x640 Stitch UP-59 / UP-60 / PT-37 / AUD-UI-01)
export function renderSaveLoadModal(timelines, activeId, handlers = {}) {
  const body = $('save-load-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const list = Array.isArray(timelines) ? timelines : [];

  // Show Open Saves Folder button inside Save/Load Manager when running in Electron (relocated from Topbar per PT-37)
  const folderBtn = $('btn-sl-open-folder');
  if (folderBtn) {
    const canOpenFolder = typeof window !== 'undefined'
      && window.birthseedDesktop
      && typeof window.birthseedDesktop.openSaveFolder === 'function';
    folderBtn.classList.toggle('hidden', !canOpenFolder);
  }

  const filter = state.saveLoadFilter || 'all';
  const query = String(state.saveLoadSearch || '').trim().toLowerCase();
  document.querySelectorAll('[data-sl-filter]').forEach((btn) => {
    btn.classList.toggle('active', btn.dataset.slFilter === filter);
  });

  if (!list.length) {
    body.innerHTML = emptyState({ iconId: 'i-folder-open', title: t('save_load.empty') });
    return;
  }

  const filtered = list.filter((tl) => {
    const kind = String(tl.save_kind || '').toLowerCase();
    const isBranch = Boolean(tl.parent_id);
    if (filter === 'manual' && kind !== 'manual' && kind !== 'quick_save') return false;
    if (filter === 'auto' && kind !== 'auto' && kind !== 'autosave') return false;
    if (filter === 'branch' && !isBranch && kind !== 'branch') return false;
    if (filter === 'ironman' && !tl.is_ironman) return false;
    if (!query) return true;
    const hay = `${tl.character_name || ''} ${tl.name || ''} ${tl.city || ''} ${tl.country || ''} ${tl.id || ''}`.toLowerCase();
    return hay.includes(query);
  });

  if (!filtered.length) {
    body.innerHTML = emptyState({
      iconId: 'i-search',
      title: ru ? 'По заданному фильтру сохранений не найдено.' : 'No saved lives match this filter.',
    });
    return;
  }

  body.innerHTML = `<div class="save-card-grid">${filtered.map((tl) => {
    const isActive = tl.id === activeId;
    const rawName = String(tl.name || '').trim();
    const isGenericTlName = !rawName || /^(main|root|primary|new life|random life|custom birth|timeline|life|fork|br\d+\b)/i.test(rawName) || rawName === tl.id;
    const tlNameLoc = localizeTimelineName(rawName, ru);
    const charName = tl.character_name || tlNameLoc || tl.id;
    const cardTitle = (!isGenericTlName && tlNameLoc) ? tlNameLoc : charName;
    const loc = [tl.city, tl.country].filter(Boolean).join(', ');
    const subParts = [];
    if (cardTitle !== charName && tl.character_name) subParts.push(tl.character_name);
    if (loc) subParts.push(loc);
    else if (tlNameLoc && tlNameLoc !== cardTitle) subParts.push(tlNameLoc);
    const subLine = subParts.join(' · ') || '—';
    const dateBit = tl.year ? `${tl.year}-${String(tl.month || 1).padStart(2, '0')}` : formatMonths(tl.head_tick || 0, state.lang);
    const kindRu = {
      manual: 'Вручную',
      quick_save: 'Быстрое',
      auto: 'Авто',
      autosave: 'Авто',
      branch: 'Ветка',
      checkpoint: 'Точка',
      scenario: 'Сценарий',
      sandbox: 'Песочница',
      random: 'Случайная',
      custom: 'Своя',
      ironman: 'Железная воля',
    };
    const kindLbl = tl.save_kind
      ? (ru ? (kindRu[String(tl.save_kind).toLowerCase()] || humanizeEnum(tl.save_kind)) : humanizeEnum(tl.save_kind))
      : (ru ? 'Сохранение' : 'Save');
    return `
      <div class="save-card ${isActive ? 'is-active' : ''}">
        <div class="section-header-row">
          <div class="footer-btn-group">
            <strong class="pill-trunc" title="${esc(cardTitle)}"><span class="pill-trunc-text">${esc(cardTitle)}</span></strong>
            ${isActive ? `<span class="pill pill-accent">${esc(t('tl.active'))}</span>` : `<span class="pill">${esc(kindLbl)}</span>`}
            ${tl.is_ironman ? `<span class="pill pill-crit">${esc(ru ? 'Железная воля' : 'Ironman')}</span>` : ''}
          </div>
          <span class="num pos bold">${esc(tl.net_worth_display || '')}</span>
        </div>
        <div class="kv-row small-note muted">
          <span>${esc(subLine)}</span>
          <span class="num">${esc(dateBit)}</span>
        </div>
        <div class="action-row divider-top">
          ${isActive
            ? `<button class="cmd-btn cmd-compact" data-sl-fork="${esc(tl.id)}" type="button">${esc(ru ? 'Создать ветку' : 'Fork Branch')}</button>`
            : `<button class="cmd-btn cmd-primary cmd-compact" data-sl-load="${esc(tl.id)}" type="button">${esc(ru ? 'Загрузить' : 'Load Life')}</button>`}
          ${handlers.onRename ? `<button class="cmd-btn cmd-compact" data-sl-rename="${esc(tl.id)}" type="button">${icon('pencil', 'ico-xs')} ${esc(ru ? 'Переименовать' : 'Rename')}</button>` : ''}
          ${!isActive && handlers.onDelete ? `<button class="cmd-btn cmd-danger cmd-compact icon-only" data-sl-delete="${esc(tl.id)}" type="button" title="${esc(ru ? 'Удалить сохранение' : 'Delete Save')}" aria-label="${esc(ru ? 'Удалить сохранение' : 'Delete Save')}">${icon('trash', 'ico-xs')}</button>` : ''}
        </div>
      </div>`;
  }).join('')}</div>`;

  body.querySelectorAll('[data-sl-load]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onLoad && handlers.onLoad(btn.dataset.slLoad));
  });
  body.querySelectorAll('[data-sl-fork]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onFork && handlers.onFork());
  });
  body.querySelectorAll('[data-sl-rename]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onRename && handlers.onRename(btn.dataset.slRename));
  });
  body.querySelectorAll('[data-sl-delete]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onDelete && handlers.onDelete(btn.dataset.slDelete));
  });
}

// Footer Active Processes Pill + Popover (UP-68)
export function renderActiveProcesses(processes, handlers = {}) {
  const pillBtn = $('btn-in-progress');
  const cntEl = $('in-progress-count');
  const listEl = $('in-progress-list');
  const ru = state.lang === 'ru';
  const items = Array.isArray(processes) ? processes : [];

  if (cntEl) cntEl.textContent = String(items.length);
  if (pillBtn) {
    pillBtn.classList.toggle('hidden', items.length === 0);
  }
  if (!items.length && $('in-progress-popover')) {
    $('in-progress-popover').classList.add('hidden');
  }
  if (!listEl) return;

  if (!items.length) {
    listEl.innerHTML = `<div class="muted small-note">${esc(ru ? 'Нет активных длительных процессов.' : 'No active multi-month processes.')}</div>`;
    return;
  }

  listEl.innerHTML = items.map((p, idx) => {
    const tot = Math.max(1, Number(p.months_total || 1));
    const elap = Math.max(0, Math.min(tot, Number(p.months_elapsed || 0)));
    const pct = Math.round((elap / tot) * 100);
    const remTxt = p.months_remaining > 0 ? formatMonths(p.months_remaining, state.lang) : (ru ? 'Скоро' : 'Soon');
    return `
      <div class="proc-row">
        <div class="kv-row">
          <strong class="small-note">${esc(resolveText(p.title, humanizeEnum(p.kind)))}</strong>
          <span class="num muted small-note">${esc(remTxt)}${p.eta_date ? ` · ${esc(p.eta_date)}` : ''}</span>
        </div>
        ${p.subtitle ? `<div class="muted small-note">${esc(resolveText(p.subtitle, ''))}</div>` : ''}
        <div class="bar-track"><div class="bar-fill accent" style="width:${pct}%"></div></div>
        <div class="action-row">
          ${p.route_tab ? `<button class="link-btn" data-proc-jump="${esc(p.route_tab)}" type="button">${esc(ru ? 'Перейти' : 'Open')}</button>` : ''}
          ${p.cancellable && p.cancel_cmd ? `<button class="link-btn neg" data-proc-cancel="${idx}" type="button">${esc(ru ? 'Отменить' : 'Cancel')}</button>` : ''}
        </div>
      </div>`;
  }).join('');

  listEl.querySelectorAll('[data-proc-jump]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onJump && handlers.onJump(btn.dataset.procJump));
  });
  listEl.querySelectorAll('[data-proc-cancel]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const proc = items[Number(btn.dataset.procCancel)];
      if (proc && handlers.onCancel) handlers.onCancel(proc);
    });
  });
}

// Footer Notification History Archive Drawer (UP-44 / PT-47 / AUD-UI-01 / v3.2.1 Opportunities + Minimized Decision)
export function renderNotificationsDrawer(notifications, filter = 'all', opts = {}) {
  const listEl = $('notif-list');
  const clearBtn = $('btn-notif-clear');
  const filterRow = $('notif-filter-row');
  if (!listEl) return;
  const ru = state.lang === 'ru';
  const allNotifs = Array.isArray(notifications) ? notifications : [];
  const opps = Array.isArray(opts.opps)
    ? opts.opps
    : ((state.bundle && Array.isArray(state.bundle.opportunities)) ? state.bundle.opportunities : []);
  const intrs = (state.bundle && Array.isArray(state.bundle.interrupts)) ? state.bundle.interrupts : [];
  const minIntr = (state.minimizedInterruptId && intrs.length > 0) ? intrs[0] : null;
  const onOppAction = (opts && typeof opts.onOppAction === 'function') ? opts.onOppAction : _oppActionHandler;
  const onReopenDecision = (opts && typeof opts.onReopenDecision === 'function') ? opts.onReopenDecision : _reopenDecisionHandler;
  const hasAny = allNotifs.length > 0 || opps.length > 0 || Boolean(minIntr);

  // PT-47: Hide Clear button when history is empty, hide filter pills when drawer has 0 items total
  if (clearBtn) clearBtn.classList.toggle('hidden', allNotifs.length === 0);
  if (filterRow) filterRow.classList.toggle('hidden', !hasAny);

  document.querySelectorAll('[data-notif-filter]').forEach((b) => {
    b.classList.toggle('active', b.dataset.notifFilter === filter);
  });

  const blocks = [];

  // 1) Active minimized pending decision pinned at top of drawer
  if (minIntr && (filter === 'all' || filter === 'error')) {
    const decTitle = resolveText(minIntr.title, humanizeEnum(minIntr.id));
    blocks.push(`
      <div class="notif-item sev-warning unread" data-notif-kind="decision">
        <div class="kv-row">
          <span class="pill pill-accent">${esc(t('notif.decision_badge'))}</span>
        </div>
        <div class="small-note bold">${esc(decTitle)}</div>
        <div class="notif-opp-actions">
          <button class="cmd-btn cmd-primary cmd-compact" data-notif-reopen-decision="1" type="button">${esc(t('intr.reopen'))}</button>
        </div>
      </div>`);
  }

  // 2) Active Opportunities rendered cleanly at top of drawer under 'all' and 'opportunity'
  if (opps.length && (filter === 'all' || filter === 'opportunity')) {
    const curTick = (state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0;
    opps.slice(0, 8).forEach((o) => {
      const rem = o.expires_in !== undefined && o.expires_in !== null
        ? Math.max(0, Number(o.expires_in))
        : Math.max(0, Number(o.expires_tick || 0) - curTick);
      const titleTxt = resolveText(o.title, humanizeEnum(o.kind));
      const sumTxt = resolveText(o.summary || o.subtitle, '');
      const pinLbl = o.pinned ? t('opp.unpin') : t('opp.pin');
      const disLbl = t('opp.dismiss');
      blocks.push(`
        <div class="notif-item sev-opportunity unread" data-notif-kind="opportunity" data-opp-row="${esc(o.id)}">
          <div class="kv-row">
            <span class="pill pill-accent">${esc(t('notif.opp_badge'))}</span>
            ${rem > 0 ? `<span class="muted small-note num">${esc(formatMonths(rem, state.lang))}</span>` : ''}
          </div>
          <div class="small-note bold">${esc(titleTxt)}</div>
          ${sumTxt ? `<div class="muted small-note">${esc(sumTxt)}</div>` : ''}
          <div class="notif-opp-actions">
            <button class="cmd-btn cmd-primary cmd-compact" data-opp-act="accept" data-opp-id="${esc(o.id)}" type="button">${esc(t('opp.accept'))}</button>
            <button class="cmd-btn cmd-compact ${o.pinned ? 'active-toggle' : ''}" data-opp-act="pin" data-opp-id="${esc(o.id)}" type="button" aria-pressed="${o.pinned ? 'true' : 'false'}">${esc(pinLbl)}</button>
            <button class="cmd-btn cmd-compact" data-opp-act="dismiss" data-opp-id="${esc(o.id)}" type="button">${esc(disLbl)}</button>
          </div>
        </div>`);
    });
  }

  // 3) Historical notifications
  const items = filter === 'opportunity'
    ? []
    : allNotifs.filter((n) => (filter === 'all' ? true : n.severity === filter));
  items.forEach((n) => {
    const sev = n.severity || 'info';
    const sevCls = sev === 'error' ? 'sev-error' : sev === 'warning' ? 'sev-warning' : sev === 'milestone' ? 'sev-milestone' : '';
    const pillCls = sev === 'error' ? 'pill-crit' : sev === 'milestone' ? 'pos' : sev === 'warning' ? 'warn' : '';
    const sevLbl = sev === 'error' ? (ru ? 'Важно' : 'Alert') : sev === 'milestone' ? (ru ? 'Веха' : 'Milestone') : (ru ? 'Инфо' : 'Info');
    const bodyTxt = resolveText(n.message || n.text || n.title, '');
    const dateTxt = n.date || n.simDate || '';
    blocks.push(`
      <div class="notif-item ${sevCls} ${n.read ? '' : 'unread'}">
        <div class="kv-row">
          <span class="pill ${pillCls}">${esc(sevLbl)}</span>
          <span class="muted small-note num">${esc(dateTxt)}</span>
        </div>
        <div class="small-note">${esc(bodyTxt)}</div>
      </div>`);
  });

  if (!blocks.length) {
    const emptyMsg = filter === 'opportunity'
      ? t('opp.none')
      : (ru ? 'История уведомлений пока пуста.' : 'No notifications recorded yet.');
    listEl.innerHTML = `<div class="muted small-note">${esc(emptyMsg)}</div>`;
    return;
  }
  listEl.innerHTML = blocks.join('');

  if (onOppAction) {
    listEl.querySelectorAll('[data-opp-act]').forEach((btn) => {
      btn.addEventListener('click', () => onOppAction(btn.dataset.oppAct, btn.dataset.oppId));
    });
  }
  if (onReopenDecision) {
    listEl.querySelectorAll('[data-notif-reopen-decision]').forEach((btn) => {
      btn.addEventListener('click', () => {
        const drawer = $('notif-drawer');
        if (drawer) drawer.classList.add('hidden');
        if ($('btn-notifications')) $('btn-notifications').setAttribute('aria-expanded', 'false');
        onReopenDecision();
      });
    });
  }
}
