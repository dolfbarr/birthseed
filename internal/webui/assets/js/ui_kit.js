/* Birthseed WebUI Primitive Kit (UP-19, UP-25, UP-38, UP-57)
 * Zero rpc/state imports — pure deterministic HTML builders + modal/popover helpers mirroring internal/tui/kit/ */

import { esc } from './format.js';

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
  const titleAttr = title || trunc ? ` title="${esc(title || label)}"` : '';
  const ico = iconId ? `${svgIcon(iconId, 'ico-xs')} ` : '';
  const inner = trunc
    ? `${ico}<span class="pill-trunc-text">${esc(label)}</span>`
    : `${ico}${esc(label)}`;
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
  const classes = ['cmd-btn'];
  if (variant === 'primary') classes.push('cmd-primary');
  else if (variant === 'ghost') classes.push('cmd-ghost');
  else if (variant === 'danger') classes.push('cmd-danger');
  else if (variant === 'icon') classes.push('icon-only');
  if (className) classes.push(className);
  const idAttr = id ? ` id="${esc(id)}"` : '';
  const disAttr = disabled ? ' disabled' : '';
  const titleAttr = title ? ` title="${esc(title)}"` : '';
  const extra = attrs ? ` ${attrs}` : '';
  const ico = iconId ? svgIcon(iconId, variant === 'icon' ? 'ico' : 'ico-xs') : '';
  const lbl = label ? `<span>${esc(label)}</span>` : '';
  return `<button type="${esc(type)}" class="${classes.join(' ')}"${idAttr}${disAttr}${titleAttr}${extra}>${ico}${lbl}</button>`;
}

export function dangerButton(opts = {}) {
  return button({ ...opts, variant: 'danger' });
}

export function infoPopover({
  label = '',
  what = '',
  formula = '',
  improve = '',
  ariaLabel = '',
} = {}) {
  const ru = typeof document !== 'undefined' && document.documentElement && document.documentElement.lang === 'ru';
  const resolvedAria = ariaLabel || label || (ru ? 'Подробнее' : 'More info');
  const parts = [];
  if (what) parts.push(what);
  if (formula) parts.push(formula);
  if (improve) parts.push(improve);
  const fallbackTitle = parts.join(' — ') || label;
  return `<button class="tip-btn" type="button" aria-label="${esc(resolvedAria)}" title="${esc(fallbackTitle)}" data-tip-title="${esc(label)}" data-tip-what="${esc(what)}" data-tip-formula="${esc(formula)}" data-tip-improve="${esc(improve)}">${svgIcon('i-info', 'ico-xs')}</button>`;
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
  const valCls = isText ? 'kpi-val-text' : 'kpi-val';
  const toneCls = tone ? ` ${esc(tone)}` : '';
  const subRow = (sub || subTipHtml)
    ? `<div class="kpi-sub"><span class="kpi-sub-text" title="${esc(sub)}">${esc(sub)}</span>${subTipHtml}</div>`
    : '';
  return `<div class="kpi-box"><div class="kpi-lbl">${esc(label)}</div><div class="${valCls}${toneCls}">${esc(value)}</div>${subRow}</div>`;
}

export function emptyState({
  iconId = 'i-info',
  title = '',
  description = '',
  actionHtml = '',
  badgeHtml = '',
} = {}) {
  return `
    <div class="discover-card">
      <div class="discover-card-copy">
        <strong class="card-title">${svgIcon(iconId, 'ico')} ${esc(title)}</strong>
        ${description ? `<div class="muted small-note">${esc(description)}</div>` : ''}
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
  const ru = typeof document !== 'undefined' && document.documentElement && document.documentElement.lang === 'ru';
  const closeLbl = ru ? 'Закрыть' : 'Close';
  return `
    <dialog id="${esc(id)}" class="${dlgCls}" aria-labelledby="${esc(tid)}">
      <div class="modal-frame">
        <div class="modal-head">
          <strong id="${esc(tid)}" class="modal-title-text">${esc(title)}</strong>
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
 * Interactive confirmation modal for destructive/irreversible actions (UP-25).
 * Resolves to true if confirmed, false if cancelled.
 * Falls back to immediate true in non-DOM/mock environments where #dlg-confirm is absent.
 */
export function confirmDialog({
  title = 'Confirm Action',
  message = '',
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
  if (titleEl) titleEl.textContent = title;
  if (msgEl) msgEl.textContent = message;
  if (okBtn) {
    okBtn.textContent = confirmLabel;
    okBtn.className = danger ? 'cmd-btn cmd-danger' : 'cmd-btn cmd-primary';
  }
  if (cancelBtn) cancelBtn.textContent = cancelLabel;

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
      dlg.removeEventListener('cancel', onNativeCancel);
    };
    if (okBtn) okBtn.addEventListener('click', onOk);
    if (cancelBtn) cancelBtn.addEventListener('click', onCancel);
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
