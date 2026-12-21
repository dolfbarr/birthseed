/* Right-rail & dialog renderers: Kinship, Timeline DAG, Opportunities, Scenarios, Command Catalog & Schema Forms */

import { state, $ } from './state.js';
import { esc } from './format.js';

export function renderKinship(contacts, copy) {
  const el = $('kinship-list');
  if (!contacts.length) {
    el.innerHTML = `<div class="muted">${esc(copy.noContacts)}</div>`;
    return;
  }
  el.innerHTML = contacts.slice(0, 8).map((c) => {
    if (!c.alive) {
      return `<div class="neg">† ${esc(c.full_name)} (${esc(c.relation)}${c.death_cause ? ' · ' + esc(c.death_cause) : ''})</div>`;
    }
    const star = c.relation === 'partner' || c.relation === 'spouse' ? '★ ' : '';
    return `<div class="kv-row"><span>${star}${esc(c.full_name)} <span class="muted">(${esc(c.relation)})</span></span><span>${Math.round(c.affinity || 0)}%</span></div>`;
  }).join('');
}

export function renderTimelines(timelines, onLoadTimeline) {
  const renderInto = (el) => {
    el.innerHTML = timelines.map((t) => {
      const active = t.id === state.timelineId;
      return `<div class="branch-row ${active ? 'active' : ''}">
        <span>${active ? '● ' : '○ '}${esc(t.name || t.id)} <span class="muted">t${t.head_tick}</span></span>
        ${active ? '<span class="accent">ACTIVE</span>' : `<button class="link-btn" data-load-tl="${esc(t.id)}" type="button">[Load]</button>`}
      </div>`;
    }).join('');
    el.querySelectorAll('[data-load-tl]').forEach((btn) => {
      btn.addEventListener('click', () => onLoadTimeline(btn.dataset.loadTl));
    });
  };
  renderInto($('timeline-dag-list'));
  renderInto($('dlg-timeline-list'));

  const selA = $('diff-branch-a');
  const selB = $('diff-branch-b');
  if (selA && selB && timelines.length) {
    const prevA = selA.value;
    const prevB = selB.value;
    const opts = timelines.map((t) => `<option value="${esc(t.id)}">${esc(t.name || t.id)} (t${t.head_tick})</option>`).join('');
    selA.innerHTML = opts;
    selB.innerHTML = opts;
    if (prevA && timelines.some((t) => t.id === prevA)) selA.value = prevA;
    if (prevB && timelines.some((t) => t.id === prevB)) selB.value = prevB;
    else if (timelines.length > 1) selB.value = timelines[1].id;
  }
}

export function renderTimelineDiff(diff) {
  const el = $('timeline-diff-out');
  if (!el) return;
  if (!diff || !diff.metrics || !diff.metrics.length) {
    el.innerHTML = '<div class="muted">No diff metrics available.</div>';
    return;
  }
  const rows = diff.metrics.map((m) => {
    const delta = Number(m.delta_ba || 0);
    const cls = delta > 0 ? 'pos' : delta < 0 ? 'neg' : 'muted';
    return `<tr>
      <td>${esc(m.metric)}</td>
      <td>${Number(m.value_a || 0).toFixed(2)}</td>
      <td>${Number(m.value_b || 0).toFixed(2)}</td>
      <td class="${cls}">${delta >= 0 ? '+' : ''}${delta.toFixed(2)}</td>
    </tr>`;
  }).join('');
  el.innerHTML = `<div class="muted">LCA: ${esc(diff.lca_branch || '-')} @t${diff.lca_tick || 0}</div>
    <table class="data-table"><thead><tr><th>Metric</th><th>Branch A</th><th>Branch B</th><th>Delta (B-A)</th></tr></thead><tbody>${rows}</tbody></table>`;
}

export function renderOpportunities(opps, copy, onOppAction) {
  const el = $('opps-list');
  if (!opps.length) {
    el.innerHTML = `<div class="muted">${esc(copy.noOpps)}</div>`;
    return;
  }
  el.innerHTML = opps.slice(0, 5).map((o) => `
    <div class="opp-card">
      <div class="kv-row"><span class="bold">${esc((o.title && o.title.text) || o.kind)}</span><span class="muted">exp t${o.expires_tick}</span></div>
      ${o.summary && o.summary.text ? `<div class="muted">${esc(o.summary.text)}</div>` : ''}
      <div class="opp-actions">
        <button class="cmd-btn cmd-primary" data-opp-act="accept" data-opp-id="${esc(o.id)}" type="button">Accept</button>
        <button class="cmd-btn" data-opp-act="pin" data-opp-id="${esc(o.id)}" type="button">${o.pinned ? 'Unpin' : 'Pin'}</button>
        <button class="cmd-btn" data-opp-act="dismiss" data-opp-id="${esc(o.id)}" type="button">Dismiss</button>
      </div>
    </div>
  `).join('');
  if (onOppAction) {
    el.querySelectorAll('[data-opp-act]').forEach((btn) => {
      btn.addEventListener('click', () => onOppAction(btn.dataset.oppAct, btn.dataset.oppId));
    });
  }
}

export function renderScenarioOptions(scenarios) {
  const sel = $('new-scenario-select');
  if (sel.options.length > 1 || !scenarios.length) return;
  scenarios.forEach((sc) => {
    const opt = document.createElement('option');
    opt.value = sc.id;
    opt.textContent = `${sc.title} (${sc.difficulty})`;
    sel.appendChild(opt);
  });
}

export function renderDynamicSettingsOptions() {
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
      const lbl = code === 'local' ? 'Local (Native)' : code.toUpperCase();
      return `<option value="${esc(code)}">${esc(lbl)}</option>`;
    }).join('');
    ccySel.value = state.displayCurrency;
  }
}

export function renderCommandSchemaForm(cmdObj, onPayloadChange) {
  const wrap = $('cmd-schema-form');
  const payloadBox = $('cmd-payload');
  if (!wrap) return;
  const fields = (cmdObj && cmdObj.fields) || [];
  if (!fields.length) {
    wrap.innerHTML = '<div class="muted">No parameters required.</div>';
    if (payloadBox) payloadBox.value = '{}';
    return;
  }
  const initPayload = {};
  wrap.innerHTML = fields.map((f, idx) => {
    const fid = `schema-f-${idx}`;
    const label = f.title || f.name;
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
      const opts = f.enum.map((v) => `<option value="${esc(v)}" ${v === defVal ? 'selected' : ''}>${esc(v)}</option>`).join('');
      return `<div class="schema-field">
        <label class="field-label" for="${fid}">${esc(label)}${req}</label>
        <select id="${fid}" class="text-input" data-sf-name="${esc(f.name)}" data-sf-type="string">${opts}</select>
      </div>`;
    }
    const inputType = isNum ? 'number' : 'text';
    const normType = isInt ? 'integer' : isNum ? 'number' : 'string';
    const defVal = f.default || '';
    if (defVal !== '') {
      initPayload[f.name] = isNum ? Number(defVal) : defVal;
    }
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
      const t = inp.dataset.sfType;
      if (t === 'boolean') {
        obj[name] = Boolean(inp.checked);
      } else if (t === 'integer') {
        if (inp.value !== '') obj[name] = parseInt(inp.value, 10);
      } else if (t === 'number') {
        if (inp.value !== '') obj[name] = parseFloat(inp.value);
      } else if (inp.value !== '') {
        obj[name] = inp.value;
      }
    });
    if (payloadBox) payloadBox.value = JSON.stringify(obj, null, 2);
    if (onPayloadChange) onPayloadChange();
  };

  wrap.querySelectorAll('[data-sf-name]').forEach((inp) => {
    inp.addEventListener('input', syncFromForm);
    inp.addEventListener('change', syncFromForm);
  });
}

export function renderCommandCatalog(filter, onSelect) {
  const q = filter.trim().toLowerCase();
  const list = state.commands.filter((c) => !q || c.type.toLowerCase().includes(q) || c.category.toLowerCase().includes(q) || (c.title && c.title.toLowerCase().includes(q)));
  const el = $('cmd-list');
  el.innerHTML = list.map((c) =>
    `<button class="cmd-item ${c.type === state.selectedCmd ? 'active' : ''}" data-cmd="${esc(c.type)}" type="button"><span>${esc(c.title || c.type)}</span><span class="muted">${esc(c.category)}</span></button>`
  ).join('');
  el.querySelectorAll('.cmd-item').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.selectedCmd = btn.dataset.cmd;
      const cmdObj = state.commands.find((c) => c.type === state.selectedCmd) || null;
      $('cmd-selected-name').textContent = (cmdObj && cmdObj.title) ? `${cmdObj.title} (${state.selectedCmd})` : state.selectedCmd;
      renderCommandSchemaForm(cmdObj, onSelect);
      renderCommandCatalog($('cmd-search').value, onSelect);
      if (onSelect) onSelect();
    });
  });
}
