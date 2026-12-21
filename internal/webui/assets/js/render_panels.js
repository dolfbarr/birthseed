/* Right-rail & dialog renderers: Kinship, Timeline DAG, Opportunities, Scenarios, Command Catalog */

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
}

export function renderOpportunities(opps, copy) {
  const el = $('opps-list');
  if (!opps.length) {
    el.innerHTML = `<div class="muted">${esc(copy.noOpps)}</div>`;
    return;
  }
  el.innerHTML = opps.slice(0, 5).map((o) =>
    `<div class="kv-row"><span>${esc((o.title && o.title.text) || o.kind)}</span><span class="muted">exp t${o.expires_tick}</span></div>`
  ).join('');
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

export function renderCommandCatalog(filter, onSelect) {
  const q = filter.trim().toLowerCase();
  const list = state.commands.filter((c) => !q || c.type.toLowerCase().includes(q) || c.category.toLowerCase().includes(q));
  const el = $('cmd-list');
  el.innerHTML = list.map((c) =>
    `<button class="cmd-item ${c.type === state.selectedCmd ? 'active' : ''}" data-cmd="${esc(c.type)}" type="button"><span>${esc(c.type)}</span><span class="muted">${esc(c.category)}</span></button>`
  ).join('');
  el.querySelectorAll('.cmd-item').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.selectedCmd = btn.dataset.cmd;
      $('cmd-selected-name').textContent = state.selectedCmd;
      renderCommandCatalog($('cmd-search').value, onSelect);
      if (onSelect) onSelect();
    });
  });
}
