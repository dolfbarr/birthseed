/* Right-Pane Kinship/Timelines/Opportunities, Structured Command Palette & Settings Renderers (v2.7.0) */

import { state, $, THEMES, THEME_LABELS } from './state.js';
import { esc } from './format.js';
import { t, humanizeEnum } from './i18n_ui.js';
import { buildTypologyEmblemSVG } from './render_viz.js';

export function renderKinship(contacts, copy) {
  const el = $('kinship-list');
  if (!el) return;
  if (!contacts || !contacts.length) {
    el.innerHTML = `<div class="muted small-note">${esc(copy.noContacts)}</div>`;
    return;
  }
  el.innerHTML = contacts.slice(0, 6).map((c) => {
    const nm = c.full_name || c.name || '—';
    const rel = c.relation_label || humanizeEnum(c.relation);
    const aff = Math.round(c.affinity ?? c.strength ?? 0);
    const showEmb = Number(c.typology_fog_tier || 0) >= 2 && Array.isArray(c.typology_axes) && c.typology_axes.length === 4;
    const emb = showEmb ? `<span class="emblem-24" title="${esc(c.typology_archetype_name || c.typology_archetype || '')}">${buildTypologyEmblemSVG(c.typology_axes, null, true)}</span>` : '';
    return `
    <div class="kv-row">
      <span class="kin-row-name">${emb}<span>${esc(nm)} <span class="muted small-note">(${esc(rel)})</span></span></span>
      <span class="num ${c.alive ? 'pos' : 'muted'}">${c.alive ? `${aff}%` : '†'}</span>
    </div>`;
  }).join('');
}

export function renderTimelines(timelines, onLoad) {
  const mini = $('branches-mini');
  const full = $('timeline-modal-list');
  const selA = $('diff-branch-a');
  const selB = $('diff-branch-b');
  const renderRows = (list, limit) => list.slice(0, limit).map((tl) => {
    const active = tl.id === state.timelineId;
    return `
      <div class="branch-row ${active ? 'active' : ''}">
        <div>
          <div class="bold">${esc(tl.name || tl.id)} ${tl.is_ironman ? '<span class="pill pill-crit">Ironman</span>' : ''}</div>
          <div class="muted small-note">${tl.head_tick || 0}m${tl.parent_id ? ' · from ' + esc(tl.parent_id) : ''}</div>
        </div>
        ${active ? '<span class="pill pill-accent">Active</span>' : `<button class="cmd-btn" data-load-tl="${esc(tl.id)}" type="button">Switch</button>`}
      </div>`;
  }).join('');
  if (mini) mini.innerHTML = renderRows(timelines || [], 4);
  if (full) full.innerHTML = renderRows(timelines || [], 40);
  if (selA && selB && Array.isArray(timelines)) {
    const opts = timelines.map((tl) => `<option value="${esc(tl.id)}">${esc(tl.name || tl.id)}</option>`).join('');
    const prevA = selA.value;
    const prevB = selB.value;
    selA.innerHTML = opts;
    selB.innerHTML = opts;
    if (timelines.some((tl) => tl.id === prevA)) selA.value = prevA;
    if (timelines.some((tl) => tl.id === prevB)) selB.value = prevB;
    else if (timelines.length > 1) selB.value = timelines[1].id;
  }
  document.querySelectorAll('[data-load-tl]').forEach((btn) => {
    btn.addEventListener('click', () => onLoad(btn.dataset.loadTl));
  });
}

export function renderTimelineDiff(diff) {
  const el = $('timeline-diff-result');
  if (!el) return;
  if (!diff || !diff.metrics || !diff.metrics.length) {
    el.innerHTML = '<div class="muted small-note">Select two branches and compare to inspect divergence.</div>';
    return;
  }
  const rows = diff.metrics.map((m) => {
    const delta = Number(m.delta || 0);
    const cls = delta > 0 ? 'pos' : delta < 0 ? 'neg' : 'muted';
    return `<tr>
      <td>${esc(humanizeEnum(m.metric))}</td>
      <td class="num">${Number(m.value_a || 0).toFixed(2)}</td>
      <td class="num">${Number(m.value_b || 0).toFixed(2)}</td>
      <td class="num ${cls}">${delta >= 0 ? '+' : ''}${delta.toFixed(2)}</td>
    </tr>`;
  }).join('');
  el.innerHTML = `<div class="muted small-note">Common ancestor: ${esc(diff.lca_branch || '—')} (month ${diff.lca_tick || 0})</div>
    <table class="data-table"><thead><tr><th>Metric</th><th class="num">Branch A</th><th class="num">Branch B</th><th class="num">Delta</th></tr></thead><tbody>${rows}</tbody></table>`;
}

export function renderOpportunities(opps, copy, onOppAction) {
  const el = $('opps-list');
  if (!el) return;
  if (!opps || !opps.length) {
    el.innerHTML = `<div class="muted small-note">${esc(copy.noOpps)}</div>`;
    return;
  }
  const curTick = (state.bundle && state.bundle.overview && state.bundle.overview.tick) || 0;
  el.innerHTML = opps.slice(0, 5).map((o) => {
    const rem = Math.max(0, Number(o.expires_tick || 0) - curTick);
    return `
    <div class="opp-card">
      <div class="kv-row"><span class="bold">${esc((o.title && o.title.text) || humanizeEnum(o.kind))}</span><span class="muted small-note">${rem}m</span></div>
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
  if (!sel || sel.options.length > 1 || !scenarios.length) return;
  scenarios.forEach((sc) => {
    const opt = document.createElement('option');
    opt.value = sc.id;
    opt.textContent = `${sc.title} (${humanizeEnum(sc.difficulty)})`;
    sel.appendChild(opt);
  });
}

export function renderDynamicSettingsOptions() {
  const themeSel = $('set-theme');
  if (themeSel) {
    themeSel.innerHTML = THEMES.map((id) => `<option value="${esc(id)}">${esc(THEME_LABELS[id] || id)}</option>`).join('');
    themeSel.value = state.theme;
  }
  const langSel = $('set-lang');
  if (langSel && Array.isArray(state.languages) && state.languages.length) {
    langSel.innerHTML = state.languages.map((code) => {
      const lbl = code === 'en' ? 'English (EN)' : code === 'ru' ? 'Русский (RU)' : code.toUpperCase();
      return `<option value="${esc(code)}">${esc(lbl)}</option>`;
    }).join('');
    langSel.value = state.lang;
  }
  const ccySel = $('set-currency');
  if (ccySel && Array.isArray(state.displayCurrencies) && state.displayCurrencies.length) {
    ccySel.innerHTML = state.displayCurrencies.map((code) => {
      const lbl = code === 'local' ? (state.lang === 'ru' ? 'Местная валюта' : 'Local Currency') : code.toUpperCase();
      return `<option value="${esc(code)}">${esc(lbl)}</option>`;
    }).join('');
    ccySel.value = state.displayCurrency;
  }
  const cfSel = $('set-content-filter');
  if (cfSel) {
    cfSel.value = state.contentFilter || 'standard';
  }
}

export function renderCommandSchemaForm(cmdObj, onPayloadChange) {
  const wrap = $('cmd-schema-form');
  const payloadBox = $('cmd-payload');
  if (!wrap) return;
  const fields = (cmdObj && cmdObj.fields) || [];
  if (!fields.length) {
    wrap.innerHTML = `<div class="muted small-note">${esc(t('act.no_params'))}</div>`;
    if (payloadBox) payloadBox.value = '{}';
    return;
  }
  const initPayload = {};
  wrap.innerHTML = fields.map((f, idx) => {
    const fid = `schema-f-${idx}`;
    const label = f.title || humanizeEnum(f.name);
    const req = f.required ? ' *' : '';
    const isBool = f.type === 'bool' || f.type === 'boolean';
    const isInt = f.type === 'int' || f.type === 'integer';
    const isNum = isInt || f.type === 'float' || f.type === 'number';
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
    const inputType = isNum ? 'number' : 'text';
    const normType = isInt ? 'integer' : isNum ? 'number' : 'string';
    const defVal = f.default || '';
    if (defVal !== '') initPayload[f.name] = isNum ? Number(defVal) : defVal;
    return `<div class="schema-field">
      <label class="field-label" for="${fid}">${esc(label)}${req}</label>
      <input id="${fid}" class="text-input" type="${inputType}" data-sf-name="${esc(f.name)}" data-sf-type="${normType}" value="${esc(defVal)}" placeholder="${esc(f.placeholder || f.description || '')}">
    </div>`;
  }).join('');

  if (payloadBox) payloadBox.value = JSON.stringify(initPayload, null, 2);
  const syncFromForm = () => {
    const obj = {};
    wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
      const name = inp.dataset.sfName;
      const typ = inp.dataset.sfType;
      if (typ === 'boolean') obj[name] = Boolean(inp.checked);
      else if (typ === 'integer') { if (inp.value !== '') obj[name] = parseInt(inp.value, 10); }
      else if (typ === 'number') { if (inp.value !== '') obj[name] = parseFloat(inp.value); }
      else if (inp.value !== '') obj[name] = inp.value;
    });
    if (payloadBox) payloadBox.value = JSON.stringify(obj, null, 2);
    if (onPayloadChange) onPayloadChange();
  };
  wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
    inp.addEventListener('input', syncFromForm);
    inp.addEventListener('change', syncFromForm);
  });
}

// Structured Human-Readable Action Preview Card (Zero Raw JSON Dump!)
export function renderStructuredPreview(prev) {
  const box = $('cmd-preview-box');
  if (!box) return;
  if (!prev) {
    box.innerHTML = `<div class="muted small-note">Select an action to inspect guaranteed impact and odds.</div>`;
    return;
  }
  const ok = Boolean(prev.valid);
  const deltas = Array.isArray(prev.guaranteed_deltas) ? prev.guaranteed_deltas : [];
  const odds = prev.odds;
  const oddsPct = odds && odds.final_odds !== undefined ? Math.round(Number(odds.final_odds) * 100) : null;

  const deltaRows = deltas.map((d) => `
    <tr>
      <td>${esc((d.label && d.label.text) || humanizeEnum(d.label && d.label.key))}</td>
      <td class="num muted">${esc(d.before || '—')}</td>
      <td class="num bold">${esc(d.after || '—')}</td>
      <td class="num ${String(d.delta || '').startsWith('-') ? 'neg' : 'pos'}">${esc(d.delta || '')}</td>
    </tr>`).join('');

  box.innerHTML = `
    <div class="preview-card ${ok ? 'preview-ok' : 'preview-blocked'}">
      <div class="section-header-row">
        <span class="pill ${ok ? 'pos' : 'pill-crit'}">${esc(ok ? t('act.ready') : t('act.blocked'))}</span>
        ${oddsPct !== null ? `<span class="pill pill-accent">${esc(t('act.odds'))}: ${oddsPct}%</span>` : ''}
      </div>
      ${prev.error ? `<div class="neg small-note">${esc(prev.error)}</div>` : ''}
      ${deltaRows ? `
        <table class="data-table">
          <thead><tr><th>Effect</th><th class="num">Before</th><th class="num">After</th><th class="num">Change</th></tr></thead>
          <tbody>${deltaRows}</tbody>
        </table>` : `<div class="muted small-note">${ok ? 'Action is valid and ready to execute.' : ''}</div>`}
    </div>`;
}

export function renderCommandCatalog(filter, onSelect) {
  const q = (filter || '').trim().toLowerCase();
  const list = (state.commands || []).filter((c) => !q || c.type.toLowerCase().includes(q) || c.category.toLowerCase().includes(q) || (c.title && c.title.toLowerCase().includes(q)));
  const el = $('cmd-list');
  if (!el) return;
  el.innerHTML = list.map((c) => `
    <div class="cmd-item ${c.type === state.selectedCmd ? 'selected' : ''}" data-cmd="${esc(c.type)}" role="button" tabindex="0">
      <div class="bold">${esc(c.title || humanizeEnum(c.type))}</div>
      <div class="muted small-note">${esc(humanizeEnum(c.category))}</div>
    </div>`).join('') || '<div class="muted small-note">No matching actions.</div>';

  el.querySelectorAll('.cmd-item').forEach((item) => {
    const pick = () => {
      state.selectedCmd = item.dataset.cmd;
      const cmdObj = state.commands.find((c) => c.type === state.selectedCmd);
      $('cmd-selected-title').textContent = (cmdObj && cmdObj.title) || humanizeEnum(state.selectedCmd);
      renderCommandSchemaForm(cmdObj, null);
      renderCommandCatalog(filter, onSelect);
      if (onSelect) onSelect();
    };
    item.addEventListener('click', pick);
    item.addEventListener('keydown', (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick(); } });
  });
}
