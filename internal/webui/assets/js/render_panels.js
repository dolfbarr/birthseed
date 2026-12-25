/* Right-Pane Kinship/Opportunities, Separated Timelines Modal, Context-Aware Actions Hub & 5-Tab Settings */

import { state, $, THEMES, getThemeLabel, isLightTheme } from './state.js';
import { esc, formatMonths } from './format.js';
import { t, icon, humanizeEnum } from './i18n_ui.js';
import { buildTypologyEmblemSVG } from './render_viz.js';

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
      <div class="compact-list">${renderRows(currentBranches) || `<div class="muted small-note">—</div>`}</div>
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

export function renderOpportunities(opps, copy, onOppAction) {
  const el = $('opps-list');
  const card = $('opps-card');
  if (!el) return;
  if (!opps || !opps.length) {
    if (card) card.classList.add('hidden');
    el.innerHTML = '';
    return;
  }
  if (card) card.classList.remove('hidden');
  const curTick = (state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0;
  el.innerHTML = opps.slice(0, 5).map((o) => {
    const rem = Math.max(0, Number(o.expires_tick || 0) - curTick);
    return `
    <div class="opp-card">
      <div class="kv-row"><span class="bold">${esc((o.title && o.title.text) || humanizeEnum(o.kind))}</span><span class="muted small-note">${esc(formatMonths(rem, state.lang))}</span></div>
      ${o.summary && o.summary.text ? `<div class="muted small-note">${esc(o.summary.text)}</div>` : ''}
      <div class="opp-actions">
        <button class="cmd-btn cmd-primary" data-opp-act="accept" data-opp-id="${esc(o.id)}" type="button">${esc(t('opp.accept'))}</button>
        <button class="cmd-btn" data-opp-act="pin" data-opp-id="${esc(o.id)}" type="button">${esc(o.pinned ? t('opp.unpin') : t('opp.pin'))}</button>
        <button class="cmd-btn" data-opp-act="dismiss" data-opp-id="${esc(o.id)}" type="button">${esc(t('opp.dismiss'))}</button>
      </div>
    </div>`;
  }).join('');
  if (onOppAction) {
    el.querySelectorAll('[data-opp-act]').forEach((btn) => {
      btn.addEventListener('click', () => onOppAction(btn.dataset.oppAct, btn.dataset.oppId));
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

const RAW_DEV_FIELD_RE = /(?:^|_)(?:id|def_id|entity_id|city_id|country_id|market_id|business_id|bond_id|case_id|child_id|loan_id|property_id|target_id|heir_id|minor|minor_units|purchase_price|down_payment|amount_local|budget_usd|commitment_usd|millis|seq|tick)$/i;

export function renderCommandSchemaForm(cmdObj, onPayloadChange, presetPayload = null, hubItem = null) {
  const wrap = $('cmd-schema-form');
  if (!wrap) return;
  const ru = state.lang === 'ru';
  const hasPreset = Boolean(presetPayload && typeof presetPayload === 'object' && Object.keys(presetPayload).length > 0);
  state.selectedCmdPayload = hasPreset ? { ...presetPayload } : {};

  if (hubItem && !hubItem.cmdType && hubItem.intentId) {
    wrap.innerHTML = `<div class="muted small-note">${esc(ru ? 'Откроет соответствующий раздел или окно управления.' : 'Opens the dedicated workspace panel or dialog for this action.')}</div>`;
    return;
  }

  if (hasPreset) {
    const costBit = hubItem && hubItem.costText ? ` · ${esc(hubItem.costText)}` : '';
    wrap.innerHTML = `<div class="muted small-note">${esc(ru ? 'Параметры настроены автоматически.' : 'Parameters are pre-configured for your character.')}${costBit}</div>`;
    return;
  }

  const allFields = (cmdObj && cmdObj.fields) || [];
  const fields = allFields.filter((f) => {
    if (Array.isArray(f.enum) && f.enum.length) return true;
    if (f.type === 'bool' || f.type === 'boolean') return true;
    if (RAW_DEV_FIELD_RE.test(String(f.name || ''))) return false;
    return f.type === 'string' || f.type === 'text';
  });

  if (!fields.length) {
    wrap.innerHTML = `<div class="muted small-note">${esc(t('act.no_params'))}</div>`;
    return;
  }
  const initPayload = {};
  wrap.innerHTML = fields.map((f, idx) => {
    const fid = `schema-f-${idx}`;
    const label = f.title || humanizeEnum(f.name);
    const req = f.required ? ' *' : '';
    const isBool = f.type === 'bool' || f.type === 'boolean';
    if (isBool) {
      const defBool = f.default === 'true';
      if (defBool) initPayload[f.name] = true;
      return `<label class="schema-field-inline" for="${fid}">
        <input id="${fid}" type="checkbox" data-sf-name="${esc(f.name)}" data-sf-type="boolean" ${defBool ? 'checked' : ''}>
        <span>${esc(label)}${req}</span>
      </label>`;
    }
    if (Array.isArray(f.enum) && f.enum.length) {
      const defVal = f.default || f.enum[0];
      initPayload[f.name] = defVal;
      const opts = f.enum.map((v) => `<option value="${esc(v)}" ${v === defVal ? 'selected' : ''}>${esc(humanizeEnum(v))}</option>`).join('');
      return `<div class="schema-field">
        <label class="field-label" for="${fid}">${esc(label)}${req}</label>
        <select id="${fid}" class="text-input" data-sf-name="${esc(f.name)}" data-sf-type="string">${opts}</select>
      </div>`;
    }
    const defVal = f.default || '';
    if (defVal !== '') initPayload[f.name] = defVal;
    return `<div class="schema-field">
      <label class="field-label" for="${fid}">${esc(label)}${req}</label>
      <input id="${fid}" class="text-input" type="text" data-sf-name="${esc(f.name)}" data-sf-type="string" value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
    </div>`;
  }).join('');

  state.selectedCmdPayload = initPayload;
  const syncFromForm = () => {
    const obj = {};
    wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
      const name = inp.dataset.sfName;
      const typ = inp.dataset.sfType;
      if (typ === 'boolean') obj[name] = Boolean(inp.checked);
      else if (inp.value !== '') obj[name] = inp.value;
    });
    state.selectedCmdPayload = obj;
    if (onPayloadChange) onPayloadChange();
  };
  wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
    inp.addEventListener('input', syncFromForm);
    inp.addEventListener('change', syncFromForm);
  });
}

// Streamlined Plain-Language Action Preview Card (UP-09 / UP-52 / UP-71):
// Crisp effect chips + success odds pill (no sprawling Before/After/Change table), and ALWAYS disables #btn-cmd-apply if prev.valid !== true!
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
  const ok = prev.valid === true;
  if (applyBtn) {
    applyBtn.disabled = !ok;
  }
  const deltas = Array.isArray(prev.guaranteed_deltas) ? prev.guaranteed_deltas : [];
  const odds = prev.odds;
  const oddsPct = odds && odds.final_odds !== undefined ? Math.round(Number(odds.final_odds) * 100) : null;
  const errMsg = prev.error_text || prev.error || '';
  const summaryTxt = prev.summary || '';

  const effectChips = deltas.slice(0, 6).map((d) => {
    const lbl = (d.label && d.label.text) || humanizeEnum(d.label && d.label.key);
    const rawDelta = String(d.delta || d.after || '').trim();
    const isNeg = rawDelta.startsWith('-');
    return `<span class="pill ${isNeg ? 'warn' : 'pos'}">${esc(lbl)}: <strong>${esc(rawDelta || '—')}</strong></span>`;
  }).join('');

  box.innerHTML = `
    <div class="preview-card ${ok ? 'preview-ok' : 'preview-blocked'}">
      <div class="section-header-row">
        <span class="pill ${ok ? 'pos' : 'pill-crit'}">${esc(ok ? t('act.ready') : t('act.blocked'))}</span>
        ${oddsPct !== null ? `<span class="pill pill-accent">${esc(t('act.odds'))}: ${oddsPct}%</span>` : ''}
      </div>
      ${errMsg ? `<div class="neg small-note">${esc(errMsg)}</div>` : ''}
      ${summaryTxt ? `<div class="small-note">${esc(summaryTxt)}</div>` : ''}
      ${effectChips
        ? `<div class="chip-row">${effectChips}</div>`
        : (!errMsg && !summaryTxt ? `<div class="muted small-note">${ok ? esc(ru ? 'Действие готово к выполнению.' : 'Action is valid and ready to execute.') : ''}</div>` : '')}
    </div>`;
}

// Context-Aware Action Command Center powered by query.actions_hub + commands.catalog fallback
export function renderCommandCatalog(filter, onSelect) {
  const q = (filter || '').trim().toLowerCase();
  const hub = state.actionsHubData;
  const catTabsEl = $('cmd-cat-tabs');
  const toggleBtn = $('btn-cmd-toggle-locked');
  const el = $('cmd-list');
  if (!el) return;

  const cmdMap = new Map((state.commands || []).map((c) => [c.type, c]));

  // Build unified items list from query.actions_hub when available, falling back to commands.catalog
  let allItems = [];
  let cats = [];
  if (hub && Array.isArray(hub.items) && hub.items.length) {
    allItems = hub.items.filter((it) => it.visibility !== 'hidden').map((it) => ({
      key: it.id || it.cmd_type,
      cmdType: it.cmd_type || '',
      intentId: it.intent_id || '',
      title: it.title || humanizeEnum(it.cmd_type || it.id),
      subtitle: it.subtitle || it.description || '',
      category: it.category || 'general',
      catTitle: it.cat_title || humanizeEnum(it.category),
      available: Boolean(it.available),
      visibility: it.visibility || (it.available ? 'show' : 'locked'),
      lockReason: it.lock_reason || it.status_note || '',
      costText: it.cost_text || '',
      payload: it.payload || null,
    }));
    cats = Array.isArray(hub.meta && hub.meta.categories) ? hub.meta.categories : [];
  } else {
    allItems = (state.commands || []).map((c) => ({
      key: c.type,
      cmdType: c.type,
      title: c.title || humanizeEnum(c.type),
      subtitle: c.description || '',
      category: c.category || 'general',
      catTitle: c.category_label || humanizeEnum(c.category),
      available: c.available !== false,
      visibility: c.available === false ? 'locked' : 'show',
      lockReason: c.lock_reason || '',
      costText: '',
      payload: null,
    }));
  }

  const availCount = allItems.filter((i) => i.available).length;
  const lockedCount = allItems.filter((i) => !i.available).length;

  if (toggleBtn) {
    toggleBtn.classList.toggle('cmd-primary', Boolean(state.actionsHubShowLocked));
    toggleBtn.innerHTML = `${icon('lock', 'ico-xs')} ${esc(t('act.show_locked'))} · ${lockedCount}`;
  }

  if (catTabsEl) {
    const activeCat = state.actionsHubCategory || 'all';
    const tabsHTML = [
      `<button class="cmd-btn ${activeCat === 'all' ? 'cmd-primary' : ''}" data-hub-cat="all" type="button">${esc(t('act.available_now'))} · ${availCount}</button>`,
      ...cats.map((c) => {
        const cnt = state.actionsHubShowLocked ? (c.ready_count + c.locked_count) : c.ready_count;
        if (cnt <= 0 && !state.actionsHubShowLocked) return '';
        return `<button class="cmd-btn ${activeCat === c.id ? 'cmd-primary' : ''}" data-hub-cat="${esc(c.id)}" type="button">${esc(c.title)} · ${cnt}</button>`;
      }),
    ].join('');
    catTabsEl.innerHTML = tabsHTML;
    catTabsEl.querySelectorAll('[data-hub-cat]').forEach((btn) => {
      btn.addEventListener('click', () => {
        state.actionsHubCategory = btn.dataset.hubCat || 'all';
        renderCommandCatalog(filter, onSelect);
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

  // Also include matching direct commands from commands.catalog when searching
  if (q && filtered.length < 5) {
    const seenCmds = new Set(filtered.map((f) => f.cmdType));
    (state.commands || []).forEach((c) => {
      if (seenCmds.has(c.type)) return;
      if (!state.actionsHubShowLocked && c.available === false) return;
      if (c.type.toLowerCase().includes(q) || (c.title && c.title.toLowerCase().includes(q)) || (c.category_label && c.category_label.toLowerCase().includes(q))) {
        filtered.push({
          key: c.type,
          cmdType: c.type,
          title: c.title || humanizeEnum(c.type),
          subtitle: c.description || '',
          category: c.category || 'general',
          catTitle: c.category_label || humanizeEnum(c.category),
          available: c.available !== false,
          visibility: c.available === false ? 'locked' : 'show',
          lockReason: c.lock_reason || '',
          costText: '',
          payload: null,
        });
      }
    });
  }

  el.innerHTML = filtered.map((c) => {
    const selected = state.selectedHubItem
      ? state.selectedHubItem.key === c.key
      : (c.cmdType && c.cmdType === state.selectedCmd);
    return `
      <div class="cmd-item ${selected ? 'selected' : ''} ${c.available ? '' : 'is-locked'}" data-cmd-key="${esc(c.key)}" data-cmd="${esc(c.cmdType)}" role="button" tabindex="0">
        <div class="kv-row">
          <span class="cmd-item-title bold">${esc(c.title)}</span>
          ${c.available
            ? (c.costText ? `<span class="pill">${esc(c.costText)}</span>` : '')
            : `<span class="pill">${icon('lock', 'ico-xs')}</span>`}
        </div>
        <div class="muted small-note">${esc(c.catTitle)}${c.lockReason && !c.available ? ` · ${esc(c.lockReason)}` : ''}</div>
      </div>`;
  }).join('') || `<div class="muted small-note">${esc(t('act.no_matches'))}</div>`;

  // Sync right-pane detail cleanly when the previously selected item is no longer in the visible list.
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
        badge.classList.remove('hidden');
        badge.className = `pill ${picked.available ? 'pos' : 'pill-crit'}`;
        badge.textContent = picked.available ? t('act.ready') : (picked.lockReason || t('act.blocked'));
      }
      const applyBtn = $('btn-cmd-apply');
      if (applyBtn) {
        applyBtn.textContent = isIntentOnly
          ? (state.lang === 'ru' ? 'Открыть раздел' : 'Open Panel')
          : t('act.execute');
        applyBtn.disabled = !picked.available || (!picked.cmdType && !picked.intentId);
      }
      renderCommandSchemaForm(cmdObj, onSelect, picked.payload, picked);
      renderCommandCatalog(filter, onSelect);
      if (picked.cmdType && picked.available && onSelect) {
        onSelect();
      } else if (isIntentOnly && picked.available) {
        renderStructuredPreview({
          valid: true,
          summary: picked.subtitle || (state.lang === 'ru' ? 'Переход в соответствующий раздел рабочего пространства.' : 'Navigates directly to the matching workspace panel or modal.'),
        });
      } else {
        renderStructuredPreview({
          valid: false,
          error_text: picked.available ? '' : (picked.lockReason || t('act.blocked')),
        });
      }
    };
    item.addEventListener('click', pick);
    item.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(); } });
  });

  // Auto-select the first visible executable or intent action when opening the Command Palette so the right panel is never blank.
  if (!state.selectedHubItem && !state.selectedCmd && filtered.length > 0) {
    const firstEl = el.querySelector('.cmd-item:not(.is-locked)') || el.querySelector('.cmd-item');
    if (firstEl) firstEl.click();
  }
}

// Editorial Main Menu Overlay (UP-05)
export function renderMainMenu(timelines, bundle) {
  const prev = $('main-menu-resume-preview');
  if (!prev) return;
  const ru = state.lang === 'ru';
  const ov = (bundle && bundle.overview) || {};
  const list = Array.isArray(timelines) ? timelines : [];
  const latest = list.find((tl) => tl.id === state.timelineId) || list[0] || null;
  const name = (latest && latest.character_name) || ov.full_name || (latest && latest.name) || (ru ? 'Текущая жизнь' : 'Current Life');
  const loc = [
    (latest && latest.city) || ov.city_name,
    (latest && latest.country) || ov.country_name || ov.country_iso3,
  ].filter(Boolean).join(', ');
  const dateStr = (latest && latest.year)
    ? `${latest.year}-${String(latest.month || 1).padStart(2, '0')}`
    : String(ov.date || '').replace(/\s*\([^)]*\)/g, '').trim();
  const nwStr = (latest && latest.net_worth_display) || (ov.net_worth_reserve && ov.net_worth_reserve.formatted) || '';
  prev.innerHTML = `
    <div class="sub-card">
      <div class="kv-row">
        <strong>${esc(name)}</strong>
        ${dateStr ? `<span class="pill pill-accent">${esc(dateStr)}</span>` : ''}
      </div>
      <div class="muted small-note">${esc(loc || (ru ? 'Активная сессия' : 'Active Session'))}${nwStr ? ` · ${esc(nwStr)}` : ''}</div>
    </div>`;
}

// Save / Load Manager Modal [F9] (UP-59) — Rich disk-discovered save cards from timeline.list
export function renderSaveLoadModal(timelines, activeId, handlers = {}) {
  const body = $('save-load-body');
  if (!body) return;
  const ru = state.lang === 'ru';
  const list = Array.isArray(timelines) ? timelines : [];
  if (!list.length) {
    body.innerHTML = `<div class="muted small-note">${esc(t('save_load.empty'))}</div>`;
    return;
  }
  const locTlName = (s) => {
    const raw = String(s || '');
    if (!ru) return raw;
    return raw
      .replace(/^Studio\s*·\s*/, 'Конструктор · ')
      .replace(/^Custom Birth Studio$/, 'Конструктор жизни')
      .replace(/^Random\s*·\s*Whole World$/, 'Случайная · Весь мир')
      .replace(/^Random\s*·\s*/, 'Случайная · ')
      .replace(/^Main$/, 'Основная');
  };
  body.innerHTML = `<div class="save-card-grid">${list.map((tl) => {
    const isActive = tl.id === activeId;
    const tlNameLoc = locTlName(tl.name);
    const charName = tl.character_name || tlNameLoc || tl.id;
    const loc = [tl.city, tl.country].filter(Boolean).join(', ');
    const dateBit = tl.year ? `${tl.year}-${String(tl.month || 1).padStart(2, '0')}` : formatMonths(tl.head_tick || 0, state.lang);
    const kindRu = { manual: 'Вручную', auto: 'Авто', autosave: 'Авто', branch: 'Ветка', checkpoint: 'Точка' };
    const kindLbl = tl.save_kind
      ? (ru ? (kindRu[String(tl.save_kind).toLowerCase()] || humanizeEnum(tl.save_kind)) : humanizeEnum(tl.save_kind))
      : (ru ? 'Сохранение' : 'Save');
    return `
      <div class="save-card ${isActive ? 'active' : ''}">
        <div class="section-header-row">
          <strong class="pill-trunc" title="${esc(charName)}">${esc(charName)}</strong>
          ${isActive ? `<span class="pill pill-accent">${esc(t('tl.active'))}</span>` : `<span class="pill">${esc(kindLbl)}</span>`}
        </div>
        <div class="muted small-note">${esc(loc || (tlNameLoc && tlNameLoc !== charName ? tlNameLoc : '—'))}</div>
        <div class="kv-row small-note">
          <span class="num">${esc(dateBit)}</span>
          <span class="num pos bold">${esc(tl.net_worth_display || '')}</span>
        </div>
        <div class="action-row divider-top">
          ${isActive
            ? `<button class="cmd-btn" data-sl-fork="${esc(tl.id)}" type="button">${esc(ru ? 'Создать ветку' : 'Fork Branch')}</button>`
            : `<button class="cmd-btn cmd-primary" data-sl-load="${esc(tl.id)}" type="button">${esc(ru ? 'Загрузить' : 'Load Life')}</button>`}
          ${tl.is_ironman ? `<span class="pill pill-crit">${esc(ru ? 'Железная воля' : 'Ironman')}</span>` : ''}
        </div>
      </div>`;
  }).join('')}</div>`;

  body.querySelectorAll('[data-sl-load]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onLoad && handlers.onLoad(btn.dataset.slLoad));
  });
  body.querySelectorAll('[data-sl-fork]').forEach((btn) => {
    btn.addEventListener('click', () => handlers.onFork && handlers.onFork());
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
          <strong class="small-note">${esc(p.title || humanizeEnum(p.kind))}</strong>
          <span class="num muted small-note">${esc(remTxt)}${p.eta_date ? ` · ${esc(p.eta_date)}` : ''}</span>
        </div>
        ${p.subtitle ? `<div class="muted small-note">${esc(p.subtitle)}</div>` : ''}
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

// Footer Notification History Archive Drawer (UP-44)
export function renderNotificationsDrawer(notifications, filter = 'all') {
  const listEl = $('notif-list');
  if (!listEl) return;
  const ru = state.lang === 'ru';
  document.querySelectorAll('[data-notif-filter]').forEach((b) => {
    b.classList.toggle('active', b.dataset.notifFilter === filter);
  });
  const items = (Array.isArray(notifications) ? notifications : []).filter((n) => {
    if (filter === 'all') return true;
    return n.severity === filter;
  });
  if (!items.length) {
    listEl.innerHTML = `<div class="muted small-note">${esc(ru ? 'История уведомлений пока пуста.' : 'No notifications recorded yet.')}</div>`;
    return;
  }
  listEl.innerHTML = items.map((n) => {
    const cls = n.severity === 'error' ? 'pill-crit' : n.severity === 'milestone' ? 'pos' : '';
    const sevLbl = n.severity === 'error' ? (ru ? 'Важно' : 'Alert') : n.severity === 'milestone' ? (ru ? 'Веха' : 'Milestone') : (ru ? 'Инфо' : 'Info');
    return `
      <div class="notif-item ${n.read ? '' : 'unread'}">
        <div class="kv-row">
          <span class="pill ${cls}">${esc(sevLbl)}</span>
          <span class="muted small-note num">${esc(n.simDate || '')}</span>
        </div>
        <div class="small-note">${esc(n.text)}</div>
      </div>`;
  }).join('');
}
