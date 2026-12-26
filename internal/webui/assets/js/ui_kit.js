/* Birthseed WebUI Primitive Kit (UP-19, UP-25, UP-38, UP-57, SYS-01, PT-20, PT-40, PT-61)
 * Zero rpc/state imports — pure deterministic HTML builders + modal/popover helpers mirroring internal/tui/kit/ */

import { esc } from './format.js';

function isRussianDoc() {
  return typeof document !== 'undefined' && document.documentElement && document.documentElement.lang === 'ru';
}

/**
 * Safely unwraps LocalizedText ({ key, text }), strings, numbers, or nested label objects
 * so `[object Object]` can NEVER leak into rendered HTML.
 */
export function resolveText(val, fallback = '') {
  if (val === null || val === undefined) return String(fallback || '');
  if (typeof val === 'string') {
    const trimmed = val.trim();
    return trimmed || String(fallback || '');
  }
  if (typeof val === 'number' || typeof val === 'boolean') return String(val);
  if (Array.isArray(val)) {
    const joined = val.map((item) => resolveText(item, '')).filter(Boolean).join(', ');
    return joined || String(fallback || '');
  }
  if (typeof val === 'object') {
    if (typeof val.text === 'string' && val.text.trim()) return val.text.trim();
    if (val.label !== undefined && val.label !== val) {
      const fromLabel = resolveText(val.label, '');
      if (fromLabel) return fromLabel;
    }
    if (val.title !== undefined && val.title !== val) {
      const fromTitle = resolveText(val.title, '');
      if (fromTitle) return fromTitle;
    }
    if (typeof val.name === 'string' && val.name.trim()) return val.name.trim();
    if (typeof val.value_text === 'string' && val.value_text.trim()) return val.value_text.trim();
    return String(fallback || '');
  }
  return String(fallback || '');
}

export function svgIcon(name, sizeClass = 'ico-xs') {
  const id = String(name || '').startsWith('i-') ? name : `i-${name}`;
  return `<svg class="${esc(sizeClass)}" aria-hidden="true"><use href="icons.svg#${esc(id)}"></use></svg>`;
}

export function badge({
  label = '',
  tone = '',
  iconId = '',
  trunc = false,
  wrap = false,
  title = '',
  className = '',
} = {}) {
  const resolvedLabel = resolveText(label, '');
  const resolvedTitle = resolveText(title, '');
  const classes = ['pill'];
  if (tone === 'pos') classes.push('pos');
  else if (tone === 'neg') classes.push('neg');
  else if (tone === 'warn') classes.push('warn');
  else if (tone === 'accent') classes.push('pill-accent');
  else if (tone === 'crit') classes.push('pill-crit');
  else if (tone === 'subtle') classes.push('pill-subtle');
  if (trunc) classes.push('pill-trunc');
  if (wrap) classes.push('pill-wrap');
  if (className) classes.push(className);
  const titleAttr = resolvedTitle || trunc ? ` title="${esc(resolvedTitle || resolvedLabel)}"` : '';
  const ico = iconId ? `${svgIcon(iconId, 'ico-xs')} ` : '';
  const inner = trunc
    ? `${ico}<span class="pill-trunc-text">${esc(resolvedLabel)}</span>`
    : `${ico}${esc(resolvedLabel)}`;
  return `<span class="${classes.join(' ')}"${titleAttr}>${inner}</span>`;
}

export function button({
  label = '',
  variant = 'secondary',
  iconId = '',
  id = '',
  attrs = '',
  disabled = false,
  title = '',
  className = '',
  type = 'button',
} = {}) {
  const resolvedLabel = resolveText(label, '');
  const resolvedTitle = resolveText(title, '');
  const classes = ['cmd-btn'];
  if (variant === 'primary') classes.push('cmd-primary');
  else if (variant === 'ghost') classes.push('cmd-ghost');
  else if (variant === 'danger') classes.push('cmd-danger');
  else if (variant === 'icon') classes.push('icon-only');
  if (className) classes.push(className);
  const idAttr = id ? ` id="${esc(id)}"` : '';
  const disAttr = disabled ? ' disabled' : '';
  const titleAttr = resolvedTitle ? ` title="${esc(resolvedTitle)}"` : '';
  const extra = attrs ? ` ${attrs}` : '';
  const ico = iconId ? svgIcon(iconId, variant === 'icon' ? 'ico' : 'ico-xs') : '';
  const lbl = resolvedLabel ? `<span class="cmd-btn-label">${esc(resolvedLabel)}</span>` : '';
  return `<button type="${esc(type)}" class="${classes.join(' ')}"${idAttr}${disAttr}${titleAttr}${extra}>${ico}${lbl}</button>`;
}

export function dangerButton(opts = {}) {
  return button({ ...opts, variant: 'danger' });
}

/**
 * Compact non-overflowing disabled action button with concise visible label + full tooltip reason (PT-16 / PT-39 / SYS-01).
 */
export function lockedAction({
  label = '',
  reason = '',
  shortReason = '',
  iconId = 'i-lock',
  className = '',
  attrs = '',
} = {}) {
  const ru = isRussianDoc();
  const lbl = resolveText(label, '');
  const sr = resolveText(shortReason, '');
  const visible = (lbl && sr && lbl !== sr)
    ? `${lbl} · ${sr}`
    : (lbl || sr || (ru ? 'Недоступно' : 'Unavailable'));
  const fullTip = resolveText(reason || sr || lbl, visible);
  const cls = ['cmd-locked', className].filter(Boolean).join(' ');
  return button({
    label: visible,
    variant: 'secondary',
    iconId,
    disabled: true,
    title: fullTip,
    className: cls,
    attrs,
  });
}

function lookupAvailability(cmd, availabilityMap) {
  if (!cmd || !availabilityMap) return null;
  if (availabilityMap instanceof Map) {
    return availabilityMap.get(cmd) || null;
  }
  if (Array.isArray(availabilityMap)) {
    return availabilityMap.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
  }
  if (typeof availabilityMap === 'object') {
    if (Array.isArray(availabilityMap.items)) {
      return availabilityMap.items.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
    }
    return availabilityMap[cmd] || null;
  }
  return null;
}

function inferGateStatus(entry, explicitStatus) {
  if (explicitStatus) return String(explicitStatus).toLowerCase();
  if (entry === null || entry === undefined) return 'available';
  if (typeof entry === 'boolean') return entry ? 'available' : 'blocked';
  if (typeof entry === 'string') return entry.toLowerCase();
  if (typeof entry === 'object') {
    if (entry.status) return String(entry.status).toLowerCase();
    if (entry.visibility === 'hidden') return 'blocked';
    if (entry.available === true) return 'available';
    if (entry.available === false) {
      const code = String(entry.gate_reason || entry.reason_code || entry.lock_code || '').toLowerCase();
      if (code === 'need_cash' || code === 'insufficient_funds' || code === 'cooldown') return code;
      const reasonTxt = resolveText(entry.lock_reason || entry.reason || entry.status_note, '').toLowerCase();
      if (/insufficient|funds|cash|afford|недостаточно средств|не хватает/.test(reasonTxt)) return 'need_cash';
      if (/cooldown|wait|месяц|перезаряд|подожд/.test(reasonTxt)) return 'cooldown';
      return 'blocked';
    }
  }
  return 'available';
}

/**
 * Single-source backend-gated action button (PT-40 / SYS-03):
 * - age_locked / prereq / blocked / hidden / inapplicable -> returns '' (completely hidden)
 * - need_cash / cooldown / insufficient_funds / locked  -> returns compact disabled lockedAction with tooltip
 * - available / ready                                    -> returns enabled button
 */
export function gatedActionButton({
  cmd = '',
  label = '',
  availabilityMap = null,
  status = '',
  reason = '',
  shortReason = '',
  primary = false,
  compact = false,
  iconId = '',
  id = '',
  attrs = '',
  className = '',
} = {}) {
  const entry = lookupAvailability(cmd, availabilityMap);
  const gate = inferGateStatus(entry, status);

  if (gate === 'age_locked' || gate === 'prereq' || gate === 'blocked' || gate === 'hidden' || gate === 'inapplicable') {
    return '';
  }

  const ru = isRussianDoc();
  const entryReason = entry && typeof entry === 'object'
    ? resolveText(entry.lock_reason || entry.reason || entry.status_note, '')
    : '';
  const fullReason = resolveText(reason || entryReason, '');
  const compactCls = compact ? 'cmd-compact' : '';
  const mergedClass = [compactCls, className].filter(Boolean).join(' ');

  if (gate === 'need_cash' || gate === 'insufficient_funds' || gate === 'cooldown' || gate === 'locked') {
    const defaultShort = gate === 'cooldown'
      ? (ru ? 'На перезарядке' : 'On cooldown')
      : (gate === 'need_cash' || gate === 'insufficient_funds')
        ? (ru ? 'Недостаточно средств' : 'Insufficient funds')
        : resolveText(label, ru ? 'Недоступно' : 'Unavailable');
    return lockedAction({
      label,
      reason: fullReason || defaultShort,
      shortReason: shortReason || defaultShort,
      iconId: iconId || 'i-lock',
      className: mergedClass,
      attrs,
    });
  }

  const cmdAttr = cmd && !String(attrs || '').includes('data-cmd') ? `data-cmd="${esc(cmd)}"` : '';
  const mergedAttrs = [cmdAttr, attrs].filter(Boolean).join(' ');
  return button({
    label,
    variant: primary ? 'primary' : 'secondary',
    iconId,
    id,
    attrs: mergedAttrs,
    title: fullReason,
    className: mergedClass,
  });
}

/**
 * Unified Stitch Segmented Control using canonical `.btn-seg` + `.seg-btn.seg-active` (SYS-01 / AUD-UI-01).
 */
export function segmentedControl(
  items = [],
  activeKey = '',
  dataAttr = 'data-seg',
  { className = '', ariaLabel = '' } = {},
) {
  const list = Array.isArray(items) ? items : [];
  const wrapCls = ['btn-seg', className].filter(Boolean).join(' ');
  const aria = ariaLabel ? ` role="group" aria-label="${esc(ariaLabel)}"` : ' role="group"';
  const buttons = list.map((it) => {
    const key = String(it.key ?? it.id ?? it.value ?? '');
    const lbl = resolveText(it.label ?? it.title, key);
    const active = key === String(activeKey ?? '');
    const titleAttr = it.title && it.title !== lbl ? ` title="${esc(resolveText(it.title, ''))}"` : '';
    const extra = it.attrs ? ` ${it.attrs}` : '';
    return `<button type="button" class="seg-btn${active ? ' seg-active' : ''}" ${esc(dataAttr)}="${esc(key)}" aria-pressed="${active ? 'true' : 'false'}"${titleAttr}${extra}>${esc(lbl)}</button>`;
  }).join('');
  return `<div class="${wrapCls}"${aria}>${buttons}</div>`;
}

/**
 * Unified Time Horizon Bar (`1m` / `ytd` / `1y` / `5y` / `life` [+ optional `inheritance`]) (PT-20 / PT-21 / SYS-01).
 */
export function horizonBar(activeKey = '1y', options = null, attrs = {}) {
  const ru = isRussianDoc();
  const cfg = typeof attrs === 'string' ? { dataAttr: attrs } : (attrs || {});
  const dataAttr = cfg.dataAttr || 'data-horizon';
  const defaultOpts = [
    { key: '1m', label: ru ? '1 мес.' : '1M' },
    { key: 'ytd', label: ru ? 'С нач. года' : 'YTD' },
    { key: '1y', label: ru ? '1 год' : '1Y' },
    { key: '5y', label: ru ? '5 лет' : '5Y' },
    { key: 'life', label: ru ? 'С рождения' : 'Life' },
  ];
  if (cfg.includeInheritance) {
    defaultOpts.push({ key: 'inheritance', label: ru ? 'С наследства' : 'Since Inheritance' });
  }
  const items = Array.isArray(options) && options.length ? options : defaultOpts;
  return segmentedControl(items, activeKey, dataAttr, {
    className: ['horizon-bar', cfg.className].filter(Boolean).join(' '),
    ariaLabel: cfg.ariaLabel || (ru ? 'Период отображения' : 'Time horizon'),
  });
}

export function infoPopover({
  label = '',
  title = '',
  what = '',
  formula = '',
  improve = '',
  why = '',
  ariaLabel = '',
} = {}) {
  const ru = isRussianDoc();
  const resolvedLabel = resolveText(label || title, '');
  const resolvedWhat = resolveText(what, '');
  const resolvedFormula = resolveText(formula, '');
  const resolvedImprove = resolveText(improve || why, '');
  const resolvedAria = resolveText(ariaLabel || resolvedLabel, ru ? 'Подробнее' : 'More info');
  const parts = [];
  if (resolvedWhat) parts.push(resolvedWhat);
  if (resolvedFormula) parts.push(resolvedFormula);
  if (resolvedImprove) parts.push(resolvedImprove);
  const fallbackTitle = parts.join(' — ') || resolvedLabel;
  return `<button class="tip-btn" type="button" aria-label="${esc(resolvedAria)}" title="${esc(fallbackTitle)}" data-tip-title="${esc(resolvedLabel)}" data-tip-what="${esc(resolvedWhat)}" data-tip-formula="${esc(resolvedFormula)}" data-tip-improve="${esc(resolvedImprove)}">${svgIcon('i-info', 'ico-xs')}</button>`;
}

export function card({
  id = '',
  title = '',
  badgeHtml = '',
  actionsHtml = '',
  bodyHtml = '',
  className = '',
} = {}) {
  const idAttr = id ? ` id="${esc(id)}"` : '';
  const cls = className ? `card ${esc(className)}` : 'card';
  const head = (title || badgeHtml || actionsHtml)
    ? `<div class="section-header-row">${title ? `<strong class="card-title">${title}</strong>` : ''}${badgeHtml}${actionsHtml}</div>`
    : '';
  return `<div class="${cls}"${idAttr}>${head}${bodyHtml}</div>`;
}

export function kpi({
  label = '',
  value = '',
  sub = '',
  subTipHtml = '',
  tone = '',
  isText = false,
} = {}) {
  const resolvedLabel = resolveText(label, '');
  const resolvedVal = resolveText(value, '');
  const resolvedSub = resolveText(sub, '');
  const valCls = isText ? 'kpi-val-text' : 'kpi-val';
  const toneCls = tone ? ` ${esc(tone)}` : '';
  const subRow = (resolvedSub || subTipHtml)
    ? `<div class="kpi-sub"><span class="kpi-sub-text" title="${esc(resolvedSub)}">${esc(resolvedSub)}</span>${subTipHtml}</div>`
    : '';
  return `<div class="kpi-box"><div class="kpi-lbl">${esc(resolvedLabel)}</div><div class="${valCls}${toneCls}">${esc(resolvedVal)}</div>${subRow}</div>`;
}

export function emptyState({
  iconId = 'i-info',
  title = '',
  description = '',
  actionHtml = '',
  badgeHtml = '',
} = {}) {
  const resolvedTitle = resolveText(title, '');
  const resolvedDesc = resolveText(description, '');
  return `
    <div class="discover-card">
      <div class="discover-card-copy">
        <strong class="card-title">${svgIcon(iconId, 'ico')} ${esc(resolvedTitle)}</strong>
        ${resolvedDesc ? `<div class="muted small-note">${esc(resolvedDesc)}</div>` : ''}
      </div>
      ${badgeHtml}${actionHtml}
    </div>`;
}

export function modalShell({
  id = '',
  title = '',
  titleId = '',
  bodyHtml = '',
  footerHtml = '',
  sizeClass = '',
} = {}) {
  const tid = titleId || `${id}-title`;
  const dlgCls = sizeClass ? `modal-dialog ${esc(sizeClass)}` : 'modal-dialog';
  const closeLbl = isRussianDoc() ? 'Закрыть' : 'Close';
  return `
    <dialog id="${esc(id)}" class="${dlgCls}" aria-labelledby="${esc(tid)}">
      <div class="modal-frame">
        <div class="modal-head">
          <strong id="${esc(tid)}" class="modal-title-text">${esc(resolveText(title, ''))}</strong>
          <button class="cmd-btn icon-only" data-close="${esc(id)}" type="button" aria-label="${esc(closeLbl)}">${svgIcon('i-x', 'ico')}</button>
        </div>
        <div class="modal-body">${bodyHtml}</div>
        ${footerHtml ? `<div class="modal-foot">${footerHtml}</div>` : ''}
      </div>
    </dialog>`;
}

export function meterSegments(val, total = 4) {
  const clamped = Math.max(0, Math.min(total, Math.round((Number(val || 0) / 100) * total)));
  let segs = '';
  for (let i = 0; i < total; i += 1) {
    segs += `<i class="meter-seg ${i < clamped ? 'on' : ''}"></i>`;
  }
  return `<span class="meter-4" role="img" aria-label="${clamped}/${total}">${segs}</span>`;
}

/**
 * Interactive confirmation modal for destructive/irreversible actions (UP-25 / SYS-01).
 * Accepts BOTH `message` and `body` gracefully so callers never render empty bodies.
 */
export function confirmDialog({
  title = 'Confirm Action',
  message = '',
  body = '',
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  danger = true,
} = {}) {
  if (typeof document === 'undefined') return Promise.resolve(true);
  const dlg = document.getElementById('dlg-confirm');
  if (!dlg || typeof dlg.showModal !== 'function') {
    return Promise.resolve(true);
  }
  const titleEl = document.getElementById('dlg-confirm-title');
  const msgEl = document.getElementById('dlg-confirm-body');
  const okBtn = document.getElementById('btn-confirm-ok');
  const cancelBtn = document.getElementById('btn-confirm-cancel');
  const closeX = document.getElementById('btn-confirm-cancel-x');
  if (titleEl) titleEl.textContent = resolveText(title, 'Confirm Action');
  if (msgEl) msgEl.textContent = resolveText(message || body, '');
  if (okBtn) {
    okBtn.textContent = resolveText(confirmLabel, 'Confirm');
    okBtn.className = danger ? 'cmd-btn cmd-danger' : 'cmd-btn cmd-primary';
  }
  if (cancelBtn) cancelBtn.textContent = resolveText(cancelLabel, 'Cancel');

  return new Promise((resolve) => {
    let settled = false;
    const finish = (val) => {
      if (settled) return;
      settled = true;
      cleanup();
      if (dlg.open) dlg.close();
      resolve(val);
    };
    const onOk = () => finish(true);
    const onCancel = () => finish(false);
    const onNativeCancel = (e) => {
      e.preventDefault();
      finish(false);
    };
    const cleanup = () => {
      if (okBtn) okBtn.removeEventListener('click', onOk);
      if (cancelBtn) cancelBtn.removeEventListener('click', onCancel);
      if (closeX) closeX.removeEventListener('click', onCancel);
      dlg.removeEventListener('cancel', onNativeCancel);
    };
    if (okBtn) okBtn.addEventListener('click', onOk);
    if (cancelBtn) cancelBtn.addEventListener('click', onCancel);
    if (closeX) closeX.addEventListener('click', onCancel);
    dlg.addEventListener('cancel', onNativeCancel);
    if (!dlg.open) dlg.showModal();
  });
}

/**
 * Global click-to-open accessible (i) Info Popover controller (UP-57).
 * Call once during app startup.
 */
export function bindInfoPopovers(langProvider = () => 'en') {
  if (typeof document === 'undefined') return;
  let activePop = null;
  let activeAnchor = null;

  const closePop = () => {
    if (activePop) {
      activePop.remove();
      activePop = null;
    }
    if (activeAnchor) {
      activeAnchor.setAttribute('aria-expanded', 'false');
      activeAnchor = null;
    }
  };

  document.addEventListener('click', (e) => {
    const btn = e.target && e.target.closest ? e.target.closest('.tip-btn') : null;
    if (!btn) {
      if (activePop && !activePop.contains(e.target)) closePop();
      return;
    }
    e.stopPropagation();
    if (activeAnchor === btn) {
      closePop();
      return;
    }
    closePop();

    const ru = langProvider() === 'ru';
    const title = btn.dataset.tipTitle || '';
    const what = btn.dataset.tipWhat || btn.getAttribute('title') || '';
    const formula = btn.dataset.tipFormula || '';
    const improve = btn.dataset.tipImprove || '';
    if (!what && !formula && !improve) return;

    const pop = document.createElement('div');
    pop.className = 'info-popover';
    pop.setAttribute('role', 'tooltip');
    pop.innerHTML = `
      ${title ? `<div class="info-popover-title">${esc(title)}</div>` : ''}
      ${what ? `<div class="info-popover-sec"><span class="info-popover-lbl">${esc(ru ? 'Что это' : 'What it is')}</span><div>${esc(what)}</div></div>` : ''}
      ${formula ? `<div class="info-popover-sec"><span class="info-popover-lbl">${esc(ru ? 'Как считается' : 'How it is calculated')}</span><div>${esc(formula)}</div></div>` : ''}
      ${improve ? `<div class="info-popover-sec"><span class="info-popover-lbl">${esc(ru ? 'Как улучшить' : 'How to improve')}</span><div>${esc(improve)}</div></div>` : ''}`;

    const openDialog = btn.closest('dialog[open]');
    (openDialog || document.body).appendChild(pop);

    const rect = btn.getBoundingClientRect();
    const popRect = pop.getBoundingClientRect();
    const margin = 10;
    let top = rect.bottom + 6;
    if (top + popRect.height > window.innerHeight - margin) {
      top = Math.max(margin, rect.top - popRect.height - 6);
    }
    let left = rect.left + rect.width / 2 - popRect.width / 2;
    left = Math.max(margin, Math.min(window.innerWidth - popRect.width - margin, left));
    pop.style.top = `${Math.round(top)}px`;
    pop.style.left = `${Math.round(left)}px`;

    btn.setAttribute('aria-expanded', 'true');
    activePop = pop;
    activeAnchor = btn;
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && activePop) {
      closePop();
    }
  });
}
