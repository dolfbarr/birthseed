/* Birthseed WebUI Primitive Kit (UP-19, UP-25, UP-38, UP-57, SYS-01, PT-20, PT-40, PT-61)
 * Zero rpc/state imports — pure deterministic HTML builders + modal/popover helpers mirroring internal/tui/kit/ */

import {
  displayMajorToNativeMinor,
  esc,
  resolveActiveDisplayCurrency,
  setButtonLoading,
  type ButtonLike,
} from './format.js';
import { state } from './state.js';
import { cx, TW, btnClass, pillClass } from './tw_classes.js';
export {
  cx,
  TW,
  btnClass,
  pillClass,
  chronRowClass,
  barFillClass,
  toastChipClass,
  notifItemClass,
  calloutClass,
  modalSizeClass,
} from './tw_classes.js';
/** @testExport */
export type {
  ClassPart,
  TWKey,
  BtnVariant,
  BtnClassOptions,
  PillTone,
  PillClassOptions,
  ChronSentiment,
  ChronImportance,
  ChronRowClassOptions,
  BarFillTone,
  ToastChipKind,
  NotifSeverity,
  NotifItemClassOptions,
  CalloutTone,
  ModalSizePreset,
} from './tw_classes.js';
import type {
  ActionPreviewLike,
  AvailabilityEntry,
  AvailabilityEntryObject,
  AvailabilityMap,
  HorizonOption,
  LocalizedValue,
  LocalizedValueObject,
  PreviewDeltaLike,
  SegmentedItem,
} from './types/app.js';

export interface BadgeOptions {
  label?: LocalizedValue;
  tone?: string;
  iconId?: string;
  trunc?: boolean;
  wrap?: boolean;
  title?: LocalizedValue;
  className?: string;
}

export interface ButtonOptions {
  label?: LocalizedValue;
  variant?: string;
  iconId?: string;
  id?: string;
  attrs?: string;
  disabled?: boolean;
  title?: LocalizedValue;
  className?: string;
  type?: string;
}

export interface LockedActionOptions {
  label?: LocalizedValue;
  reason?: LocalizedValue;
  shortReason?: LocalizedValue;
  iconId?: string;
  className?: string;
  attrs?: string;
}

export interface GatedActionButtonOptions {
  cmd?: string;
  label?: LocalizedValue;
  availabilityMap?: AvailabilityMap;
  status?: string;
  reason?: LocalizedValue;
  shortReason?: LocalizedValue;
  primary?: boolean;
  compact?: boolean;
  iconId?: string;
  id?: string;
  attrs?: string;
  className?: string;
}

export interface SegmentedControlOptions {
  className?: string;
  ariaLabel?: string;
}

export interface HorizonBarAttrs {
  dataAttr?: string;
  includeInheritance?: boolean;
  className?: string;
  ariaLabel?: string;
}

export interface InfoPopoverOptions {
  label?: LocalizedValue;
  title?: LocalizedValue;
  what?: LocalizedValue;
  formula?: LocalizedValue;
  improve?: LocalizedValue;
  why?: LocalizedValue;
  ariaLabel?: LocalizedValue;
}

export interface CardOptions {
  id?: string;
  title?: string;
  badgeHtml?: string;
  actionsHtml?: string;
  bodyHtml?: string;
  className?: string;
}

export interface KPIOptions {
  label?: LocalizedValue;
  labelTipHtml?: string;
  value?: LocalizedValue;
  valueTitle?: LocalizedValue;
  sub?: LocalizedValue;
  subTipHtml?: string;
  tone?: string;
  isText?: boolean;
}

export interface KPIStripOptions {
  cols?: 4;
  className?: string;
  id?: string;
}

export interface KVRowOptions {
  label?: LocalizedValue;
  labelHtml?: string;
  labelMuted?: boolean;
  value?: LocalizedValue;
  valueHtml?: string;
  num?: boolean;
  bold?: boolean;
  tone?: 'pos' | 'neg' | 'warn' | 'muted' | '';
  className?: string;
}

interface DataTableColumn {
  label: LocalizedValue;
  num?: boolean;
  className?: string;
}

export interface DataTableOptions {
  columns: readonly DataTableColumn[];
  rowsHtml: string;
  emptyHtml?: string;
  tableClass?: string;
  wrapClass?: string;
  id?: string;
}

export interface ModalFooterOptions {
  inline?: boolean;
  split?: boolean;
  divider?: boolean;
  className?: string;
}

export interface EmptyStateOptions {
  iconId?: string;
  title?: LocalizedValue;
  description?: LocalizedValue;
  actionHtml?: string;
  badgeHtml?: string;
}

export interface ModalShellOptions {
  id?: string;
  title?: LocalizedValue;
  titleId?: string;
  bodyHtml?: string;
  footerHtml?: string;
  sizeClass?: string;
}

export interface EnsureModalOptions {
  sizeClass?: string;
  onClose?: (() => void) | null;
}

export interface SubmitModalCommandOptions {
  errorEl?: HTMLElement | null;
  submitBtn?: HTMLButtonElement | ButtonLike | null;
  closeOnSuccess?: boolean;
  onSuccess?: ((ok: boolean) => unknown) | null;
  fallbackError?: string;
}

export type ApplyCommandFn = (
  cmd: string,
  payload: Record<string, unknown>,
  opts?: { silentToast?: boolean },
) => unknown;

interface AmountPickerSubmitContext {
  dlg: HTMLDialogElement;
  errorEl: HTMLElement | null;
  submitBtn: HTMLButtonElement | null;
}

export interface AmountPickerModalOptions {
  id?: string;
  title?: LocalizedValue;
  subtitle?: string;
  currency?: string;
  settlementCurrency?: string;
  fxDisplayPerSettlement?: number;
  defaultMajor?: number;
  minMajor?: number;
  maxMajor?: number;
  stepMajor?: number;
  presets?: readonly number[];
  confirmLabel?: string;
  extraFieldsHtml?: string;
  buildPayload?: ((major: number, minor: number, body: HTMLElement) => Record<string, unknown>) | null;
  onPreview?: ((payload: Record<string, unknown>) => Promise<ActionPreviewLike | null> | ActionPreviewLike | null) | null;
  onSubmit?: ((payload: Record<string, unknown>, ctx: AmountPickerSubmitContext) => Promise<unknown> | unknown) | null;
  lang?: string;
}

export interface ConfirmDialogOptions {
  title?: LocalizedValue;
  message?: LocalizedValue;
  body?: LocalizedValue;
  confirmLabel?: LocalizedValue;
  cancelLabel?: LocalizedValue;
  danger?: boolean;
}

function isRussianDoc(): boolean {
  return typeof document !== 'undefined' && document.documentElement && document.documentElement.lang === 'ru';
}

function isPromiseLike(val: unknown): val is PromiseLike<unknown> {
  return val !== null && (typeof val === 'object' || typeof val === 'function')
    && typeof (val as { then?: unknown }).then === 'function';
}

/**
 * Safely unwraps LocalizedText ({ key, text }), strings, numbers, or nested label objects
 * so `[object Object]` can NEVER leak into rendered HTML.
 */
export function resolveText(val: LocalizedValue | unknown, fallback = ''): string {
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
    const obj = val as LocalizedValueObject;
    if (typeof obj.text === 'string' && obj.text.trim()) return obj.text.trim();
    if (obj.label !== undefined && obj.label !== val) {
      const fromLabel = resolveText(obj.label, '');
      if (fromLabel) return fromLabel;
    }
    if (obj.title !== undefined && obj.title !== val) {
      const fromTitle = resolveText(obj.title, '');
      if (fromTitle) return fromTitle;
    }
    if (typeof obj.name === 'string' && obj.name.trim()) return obj.name.trim();
    if (typeof obj.value_text === 'string' && obj.value_text.trim()) return obj.value_text.trim();
    return String(fallback || '');
  }
  return String(fallback || '');
}

export function svgIcon(name: string, sizeClass = 'ico-xs'): string {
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
}: BadgeOptions = {}): string {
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
}: ButtonOptions = {}): string {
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
  const hasAriaLabel = /\baria-label=/.test(extra);
  const isLoadingBtn = /\bis-loading\b/.test(className || '');
  const autoAriaLabel = !hasAriaLabel
    ? (isLoadingBtn ? (resolvedLabel || resolvedTitle) : (variant === 'icon' ? resolvedTitle : ''))
    : '';
  const ariaLabelAttr = autoAriaLabel ? ` aria-label="${esc(autoAriaLabel)}"` : '';
  const ariaBusyAttr = isLoadingBtn && !/\baria-busy=/.test(extra) ? ' aria-busy="true"' : '';
  const ico = iconId ? svgIcon(iconId, variant === 'icon' ? 'ico' : 'ico-xs') : '';
  const lbl = resolvedLabel ? `<span class="cmd-btn-label">${esc(resolvedLabel)}</span>` : '';
  return `<button type="${esc(type)}" class="${classes.join(' ')}"${idAttr}${disAttr}${titleAttr}${ariaLabelAttr}${ariaBusyAttr}${extra}>${ico}${lbl}</button>`;
}

export function dangerButton(opts: ButtonOptions = {}): string {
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
}: LockedActionOptions = {}): string {
  const ru = isRussianDoc();
  const lbl = resolveText(label, '');
  const sr = resolveText(shortReason, '');
  const visible = (lbl && sr && lbl !== sr)
    ? `${lbl} · ${sr}`
    : (lbl || sr || (ru ? 'Недоступно' : 'Unavailable'));
  const fullTip = resolveText(reason || sr || lbl, visible);
  const cls = cx('cmd-locked', className);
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

export function lookupAvailability(cmd: string, availabilityMap: AvailabilityMap): AvailabilityEntry {
  if (!cmd || !availabilityMap) return null;
  if (availabilityMap instanceof Map) {
    return availabilityMap.get(cmd) || null;
  }
  if (Array.isArray(availabilityMap)) {
    return availabilityMap.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
  }
  if (typeof availabilityMap === 'object') {
    if ('items' in availabilityMap && Array.isArray(availabilityMap.items)) {
      return availabilityMap.items.find((it) => it && (it.cmd_type === cmd || it.id === cmd || it.key === cmd)) || null;
    }
    return (availabilityMap as Record<string, AvailabilityEntry>)[cmd] || null;
  }
  return null;
}

function inferGateStatus(entry: AvailabilityEntry, explicitStatus: string): string {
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
}: GatedActionButtonOptions = {}): string {
  const entry = lookupAvailability(cmd, availabilityMap);
  const gate = inferGateStatus(entry, status);

  if (gate === 'age_locked' || gate === 'prereq' || gate === 'blocked' || gate === 'hidden' || gate === 'inapplicable') {
    return '';
  }

  const ru = isRussianDoc();
  const entryObj = entry && typeof entry === 'object' ? (entry as AvailabilityEntryObject) : null;
  const entryReason = entryObj
    ? resolveText(entryObj.lock_reason || entryObj.reason || entryObj.status_note, '')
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
  items: readonly SegmentedItem[] = [],
  activeKey: string | number = '',
  dataAttr = 'data-seg',
  { className = '', ariaLabel = '' }: SegmentedControlOptions = {},
): string {
  const list = Array.isArray(items) ? items : [];
  const wrapCls = ['btn-seg', className].filter(Boolean).join(' ');
  const aria = ariaLabel ? ` role="group" aria-label="${esc(ariaLabel)}"` : ' role="group"';
  const buttons = list.map((it) => {
    const key = String(it.key ?? it.id ?? it.value ?? '');
    const lbl = resolveText(it.label ?? it.title, key);
    const active = key === String(activeKey ?? '');
    const titleAttr = it.title && it.title !== lbl ? ` title="${esc(resolveText(it.title, ''))}"` : '';
    const extra = it.attrs ? ` ${it.attrs}` : '';
    const segCls = active ? TW.segBtn.replace(/^seg-btn\b/, 'seg-btn seg-active') : TW.segBtn;
    return `<button type="button" class="${segCls}" ${esc(dataAttr)}="${esc(key)}" aria-pressed="${active ? 'true' : 'false'}"${titleAttr}${extra}>${esc(lbl)}</button>`;
  }).join('');
  return `<div class="${wrapCls}"${aria}>${buttons}</div>`;
}

/**
 * Unified Time Horizon Bar (`1m` / `ytd` / `1y` / `5y` / `life` [+ optional `inheritance`]) (PT-20 / PT-21 / SYS-01).
 */
export function horizonBar(
  activeKey = '1y',
  options: readonly HorizonOption[] | null = null,
  attrs: string | HorizonBarAttrs = {},
): string {
  const ru = isRussianDoc();
  const cfg: HorizonBarAttrs = typeof attrs === 'string' ? { dataAttr: attrs } : (attrs || {});
  const dataAttr = cfg.dataAttr || 'data-horizon';
  const defaultOpts: HorizonOption[] = [
    { key: '1m', label: ru ? '1 мес.' : '1M' },
    { key: 'ytd', label: ru ? 'С начала года' : 'YTD' },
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
}: InfoPopoverOptions = {}): string {
  const ru = isRussianDoc();
  const resolvedLabel = resolveText(label || title, '');
  const resolvedWhat = resolveText(what, '');
  const resolvedFormula = resolveText(formula, '');
  const resolvedImprove = resolveText(improve || why, '');
  const resolvedAria = resolveText(ariaLabel || resolvedLabel, ru ? 'Подробнее' : 'More info');
  const parts: string[] = [];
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
}: CardOptions = {}): string {
  const idAttr = id ? ` id="${esc(id)}"` : '';
  const cls = className ? `card ${esc(className)}` : 'card';
  const head = (title || badgeHtml || actionsHtml)
    ? `<div class="section-header-row">${title ? `<strong class="card-title">${title}</strong>` : ''}${badgeHtml}${actionsHtml}</div>`
    : '';
  return `<div class="${cls}"${idAttr}>${head}${bodyHtml}</div>`;
}

export function kpi({
  label = '',
  labelTipHtml = '',
  value = '',
  valueTitle = '',
  sub = '',
  subTipHtml = '',
  tone = '',
  isText = false,
}: KPIOptions = {}): string {
  const resolvedLabel = resolveText(label, '');
  const resolvedVal = resolveText(value, '');
  const resolvedTitle = resolveText(valueTitle, '') || (resolvedVal.length > 10 ? resolvedVal : '');
  const resolvedSub = resolveText(sub, '');
  const valCls = isText ? 'kpi-val-text' : 'kpi-val';
  const toneCls = tone ? ` ${esc(tone)}` : '';
  const titleAttr = resolvedTitle ? ` title="${esc(resolvedTitle)}"` : '';
  const lblInner = labelTipHtml ? `${esc(resolvedLabel)} ${labelTipHtml}` : esc(resolvedLabel);
  const subRow = (resolvedSub || subTipHtml)
    ? `<div class="kpi-sub"><span class="kpi-sub-text" title="${esc(resolvedSub)}">${esc(resolvedSub)}</span>${subTipHtml}</div>`
    : '';
  return `<div class="kpi-box"><div class="kpi-lbl">${lblInner}</div><div class="${valCls}${toneCls}"${titleAttr}>${esc(resolvedVal)}</div>${subRow}</div>`;
}

export function kpiStrip(items: readonly string[], opts: KPIStripOptions = {}): string {
  const base = opts.cols === 4 ? TW.kpiStrip4 : TW.kpiStrip;
  const cls = cx(base, opts.className);
  const idAttr = opts.id ? ` id="${esc(opts.id)}"` : '';
  const body = (Array.isArray(items) ? items : []).filter(Boolean).join('');
  return `<div class="${cls}"${idAttr}>${body}</div>`;
}

export function kvRow({
  label = '',
  labelHtml,
  labelMuted = false,
  value = '',
  valueHtml,
  num = false,
  bold = false,
  tone = '',
  className = '',
}: KVRowOptions): string {
  const toneCls = tone === 'pos'
    ? TW.pos
    : tone === 'neg'
      ? TW.neg
      : tone === 'warn'
        ? TW.warn
        : tone === 'muted'
          ? TW.muted
          : '';
  const valCls = cx(num && TW.num, bold && TW.bold, toneCls);
  const lblPart = labelHtml !== undefined
    ? labelHtml
    : `<span${labelMuted ? ` class="${TW.muted}"` : ''}>${esc(resolveText(label, ''))}</span>`;
  const valPart = valueHtml !== undefined
    ? valueHtml
    : `<span${valCls ? ` class="${valCls}"` : ''}>${esc(resolveText(value, ''))}</span>`;
  return `<div class="${cx(TW.kvRow, className)}">${lblPart}${valPart}</div>`;
}

export function dataTable({
  columns,
  rowsHtml,
  emptyHtml,
  tableClass = '',
  wrapClass = '',
  id = '',
}: DataTableOptions): string {
  if (!rowsHtml && emptyHtml !== undefined) return emptyHtml;
  const cols = Array.isArray(columns) ? columns : [];
  const headCells = cols.map((c) => {
    const cls = cx(c.num && TW.num, c.className);
    return `<th${cls ? ` class="${cls}"` : ''}>${esc(resolveText(c.label, ''))}</th>`;
  }).join('');
  const tblCls = tableClass
    ? (tableClass.includes('data-table') ? tableClass : cx(TW.dataTable, tableClass))
    : TW.dataTable;
  const idAttr = id ? ` id="${esc(id)}"` : '';
  return `<div class="${cx(TW.dataTableWrap, wrapClass)}"><table class="${tblCls}"${idAttr}><thead><tr>${headCells}</tr></thead><tbody>${rowsHtml}</tbody></table></div>`;
}

export function modalFooter(
  leftHtml: string,
  rightHtml = '',
  { inline = true, split = false, divider = true, className = '' }: ModalFooterOptions = {},
): string {
  const base = split
    ? cx(TW.modalBtnRow, TW.modalFooterSplit, divider && TW.dividerTop)
    : inline
      ? cx(TW.modalBtnRow, TW.modalFooterInline, divider && TW.dividerTop)
      : TW.modalFoot;
  return `<div class="${cx(base, className)}">${leftHtml}${rightHtml}</div>`;
}

export function emptyState({
  iconId = 'i-info',
  title = '',
  description = '',
  actionHtml = '',
  badgeHtml = '',
}: EmptyStateOptions = {}): string {
  const resolvedTitle = resolveText(title, '');
  const resolvedDesc = resolveText(description, '');
  return `
    <div class="${TW.discoverCard}">
      <div class="${TW.discoverCardCopy}">
        <strong class="${TW.cardTitle}">${svgIcon(iconId, 'ico')} ${esc(resolvedTitle)}</strong>
        ${resolvedDesc ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(resolvedDesc)}</div>` : ''}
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
}: ModalShellOptions = {}): string {
  const tid = titleId || `${id}-title`;
  const dlgCls = sizeClass ? `modal-dialog ${esc(sizeClass)}` : 'modal-dialog';
  const closeLbl = isRussianDoc() ? 'Закрыть' : 'Close';
  return `
    <dialog id="${esc(id)}" class="${dlgCls}" aria-labelledby="${esc(tid)}">
      <div class="${TW.modalFrame}">
        <div class="${TW.modalHead}">
          <strong id="${esc(tid)}" class="${TW.modalTitleText}">${esc(resolveText(title, ''))}</strong>
          <button class="${btnClass({ variant: 'icon' })}" data-close="${esc(id)}" type="button" aria-label="${esc(closeLbl)}">${svgIcon('i-x', 'ico')}</button>
        </div>
        <div class="${TW.modalBody}">${bodyHtml}</div>
        ${footerHtml ? `<div class="modal-foot">${footerHtml}</div>` : ''}
      </div>
    </dialog>`;
}

export function meterSegments(val: number | string | null | undefined, total = 4): string {
  const clamped = Math.max(0, Math.min(total, Math.round((Number(val || 0) / 100) * total)));
  let segs = '';
  for (let i = 0; i < total; i += 1) {
    segs += `<i class="meter-seg ${i < clamped ? 'on' : ''}"></i>`;
  }
  return `<span class="meter-4" role="img" aria-label="${clamped}/${total}">${segs}</span>`;
}

/**
 * Unified dynamic modal creator/reuser with safe Chromium/Electron bounding-rect backdrop guard (V32-UI-04 / V32-UI-21).
 * Prevents `<select>` dropdown interactions inside `<dialog>` from ever slamming modals shut.
 */
export function ensureModalDialog(
  id: string,
  title: LocalizedValue = '',
  { sizeClass = '', onClose = null }: EnsureModalOptions = {},
): HTMLDialogElement | null {
  if (typeof document === 'undefined') return null;
  const ru = isRussianDoc() || state.lang === 'ru';
  let dlg = document.getElementById(id) as HTMLDialogElement | null;
  if (!dlg) {
    dlg = document.createElement('dialog');
    dlg.id = id;
    dlg.className = ['modal-dialog', sizeClass].filter(Boolean).join(' ');
    dlg.setAttribute('aria-labelledby', `${id}-title`);
    dlg.innerHTML = `
      <div class="${TW.modalFrame}">
        <div class="${TW.modalHead}">
          <strong id="${esc(id)}-title" class="${TW.modalTitleText}">${esc(resolveText(title, ''))}</strong>
          <button class="${btnClass({ variant: 'icon' })}" data-close="${esc(id)}" type="button" aria-label="${esc(ru ? 'Закрыть' : 'Close')}">${svgIcon('i-x', 'ico')}</button>
        </div>
        <div id="${esc(id)}-body" class="${cx(TW.modalBody, 'form-stack min-w-0')}"></div>
        <div id="${esc(id)}-foot" class="${cx(TW.modalFoot, 'modal-footer-inline flex-wrap hidden')}"></div>
      </div>`;
    if (document.body) document.body.appendChild(dlg);
  }
  const titleEl = document.getElementById(`${id}-title`) || (dlg.querySelector && dlg.querySelector('.modal-title-text'));
  if (titleEl && title) titleEl.textContent = resolveText(title, '');

  const dialogRef = dlg;
  if (!dialogRef.dataset || dialogRef.dataset.bsModalBound !== '1') {
    if (dialogRef.dataset) dialogRef.dataset.bsModalBound = '1';
    const closeBtn = dialogRef.querySelector && dialogRef.querySelector(`[data-close="${id}"]`);
    if (closeBtn) closeBtn.addEventListener('click', () => { if (dialogRef.open && typeof dialogRef.close === 'function') dialogRef.close(); });
    dialogRef.addEventListener('mousedown', (e: MouseEvent) => {
      if (e.target !== dialogRef) return;
      const rect = typeof dialogRef.getBoundingClientRect === 'function' ? dialogRef.getBoundingClientRect() : null;
      if (!rect || (rect.width === 0 && rect.height === 0)) return;
      const inside = e.clientX >= rect.left && e.clientX <= rect.right && e.clientY >= rect.top && e.clientY <= rect.bottom;
      if (!inside && typeof dialogRef.close === 'function') dialogRef.close();
    });
  }
  if (typeof onClose === 'function') {
    if (dialogRef._bsOnCloseListener && typeof dialogRef.removeEventListener === 'function') {
      dialogRef.removeEventListener('close', dialogRef._bsOnCloseListener);
    }
    dialogRef._bsOnCloseListener = onClose;
    if (typeof dialogRef.addEventListener === 'function') {
      dialogRef.addEventListener('close', onClose);
    }
  }
  return dialogRef;
}

export function setModalError(errorEl: HTMLElement | null | undefined, message = ''): void {
  if (!errorEl) return;
  const msg = String(message || '').trim();
  if (!msg) {
    errorEl.textContent = '';
    if (errorEl.classList) errorEl.classList.add('hidden');
  } else {
    errorEl.textContent = msg;
    if (errorEl.classList) errorEl.classList.remove('hidden');
  }
}

export function ensureModalErrorBanner(
  dlg: HTMLDialogElement | HTMLElement | null | undefined,
  explicitErrorEl: HTMLElement | null = null,
): HTMLElement | null {
  if (explicitErrorEl) return explicitErrorEl;
  if (!dlg || typeof dlg.querySelector !== 'function') return null;
  let errEl = dlg.querySelector<HTMLElement>('.modal-inline-error');
  if (errEl) return errEl;
  if (typeof document === 'undefined' || typeof document.createElement !== 'function') return null;
  const body = dlg.querySelector('.modal-body') || dlg;
  errEl = document.createElement('div');
  errEl.className = cx(TW.modalInlineError, 'hidden');
  errEl.setAttribute('role', 'alert');
  if (typeof body.prepend === 'function') body.prepend(errEl);
  else if (typeof body.insertBefore === 'function' && body.firstChild) body.insertBefore(errEl, body.firstChild);
  else if (typeof body.appendChild === 'function') body.appendChild(errEl);
  return errEl;
}

/**
 * Shared modal command submission controller (V32-UI-05):
 * - Sets loading state on submitBtn
 * - Awaits onApply(cmd, payload)
 * - Keeps modal open and displays state.lastCommandError in `.modal-inline-error` when ok === false
 * - Closes modal ONLY when ok !== false (and closeOnSuccess !== false)
 */
export function submitModalCommand(
  dlg: HTMLDialogElement | null | undefined,
  onApply: ApplyCommandFn | null | undefined,
  cmd: string,
  payload: Record<string, unknown> = {},
  {
    errorEl = null,
    submitBtn = null,
    closeOnSuccess = true,
    onSuccess = null,
    fallbackError = '',
  }: SubmitModalCommandOptions = {},
): Promise<boolean> {
  const ru = isRussianDoc() || state.lang === 'ru';
  const banner = ensureModalErrorBanner(dlg, errorEl);
  setModalError(banner, '');
  if (typeof onApply !== 'function') return Promise.resolve(false);
  setButtonLoading(submitBtn, true);

  const finish = (ok: boolean): boolean | Promise<boolean> => {
    setButtonLoading(submitBtn, false);
    if (!ok) {
      const msg = String(state.lastCommandError || fallbackError || (ru ? 'Не удалось выполнить действие.' : 'Action could not be completed.'));
      setModalError(banner, msg);
      return false;
    }
    setModalError(banner, '');
    if (typeof onSuccess === 'function') {
      const sRes = onSuccess(ok);
      if (isPromiseLike(sRes)) {
        return Promise.resolve(sRes).then(() => {
          if (closeOnSuccess && dlg && typeof dlg.close === 'function' && dlg.open !== false) dlg.close();
          return true;
        });
      }
    }
    if (closeOnSuccess && dlg && typeof dlg.close === 'function' && dlg.open !== false) {
      dlg.close();
    }
    return true;
  };

  let res: unknown;
  try {
    res = banner ? onApply(cmd, payload, { silentToast: true }) : onApply(cmd, payload);
  } catch (err: unknown) {
    const errMsg = err instanceof Error ? err.message : (err && typeof err === 'object' && 'message' in err ? String((err as { message?: unknown }).message ?? '') : '');
    if (!state.lastCommandError && errMsg) {
      state.lastCommandError = errMsg;
    }
    return Promise.resolve(finish(false));
  }
  if (isPromiseLike(res)) {
    return Promise.resolve(res).then(
      (val) => finish(val !== false),
      (err: unknown) => {
        const errMsg = err instanceof Error ? err.message : (err && typeof err === 'object' && 'message' in err ? String((err as { message?: unknown }).message ?? '') : '');
        if (!state.lastCommandError && errMsg) {
          state.lastCommandError = errMsg;
        }
        return finish(false);
      },
    );
  }
  return Promise.resolve(finish(res !== false));
}

/**
 * Pure deterministic HTML builder for live `sim.preview` responses (V32-UI-02 / V32-UI-06).
 * Reads canonical wire fields: `valid`, `error_text`, `guaranteed_deltas`, `odds_text`/`odds`, `warnings`.
 */
export function renderPreviewSummaryHTML(res: ActionPreviewLike | null | undefined, lang = 'en'): string {
  const ru = lang === 'ru';
  if (!res || typeof res !== 'object') {
    return `<span class="muted">${esc(ru ? 'Предпросмотр недоступен.' : 'Preview unavailable.')}</span>`;
  }
  const parts: string[] = [];
  if (res.valid === false && res.error_text) {
    parts.push(`<div class="neg bold">${esc(res.error_text)}</div>`);
  }
  const deltas = Array.isArray(res.guaranteed_deltas)
    ? res.guaranteed_deltas
    : (Array.isArray(res.deltas) ? res.deltas : []);
  if (deltas.length) {
    parts.push(deltas.map((d) => {
      if (typeof d === 'string') return `<span class="pill">${esc(d)}</span>`;
      const item = d as PreviewDeltaLike;
      const lbl = resolveText(item.label || item.name || item.metric, '');
      const val = resolveText(item.delta_text || item.delta || item.after || item.value_text || item.text || item.value, '');
      const txt = lbl && val ? `${lbl}: ${val}` : (lbl || val);
      const tone = item.tone === 'pos' || item.positive ? 'pos' : (item.tone === 'neg' || item.negative ? 'neg' : '');
      return txt ? `<span class="pill ${tone}">${esc(txt)}</span>` : '';
    }).filter(Boolean).join(' '));
  }
  const oddsObj = res.odds || null;
  const oddsPct = oddsObj && (oddsObj.final_odds !== undefined || oddsObj.deterministic)
    ? (oddsObj.deterministic ? 100 : Math.round(Number(oddsObj.final_odds || 0) * 100))
    : (typeof res.success_prob === 'number' && Number.isFinite(res.success_prob) ? Math.round(res.success_prob * 100) : null);
  const oddsText = oddsPct !== null
    ? `${oddsPct}%`
    : resolveText(res.odds_text || (oddsObj && (oddsObj.label || oddsObj.text)), '');
  if (oddsText) {
    parts.push(`<span class="${pillClass({ tone: 'accent' })}">${esc(ru ? 'Шанс' : 'Odds')}: ${esc(oddsText)}</span>`);
  }
  if (res.projected_rate !== undefined && res.projected_rate !== null && res.projected_rate !== '') {
    parts.push(`<span class="${pillClass()}">${esc(ru ? 'Ставка' : 'Rate')}: ${esc(String(res.projected_rate))}</span>`);
  }
  const warnings = Array.isArray(res.warnings) ? res.warnings : [];
  if (warnings.length) {
    parts.push(warnings.map((w) => `<div class="warn small-note">${esc(resolveText(w, ''))}</div>`).join(''));
  }
  if (!parts.length) {
    return `<span class="pos">${esc(ru ? 'Действие готово к выполнению.' : 'Action ready to execute.')}</span>`;
  }
  return `<div class="${TW.actionRow}">${parts.join(' ')}</div>`;
}

/**
 * Reusable Amount Picker Modal with local currency clarity, quick presets, live `sim.preview`,
 * pinned `.modal-foot` ([Cancel] left, [Primary] right), and `.modal-inline-error` (V32-UI-23).
 */
export function openAmountPickerModal({
  id = 'dlg-amount-picker',
  title = '',
  subtitle = '',
  currency = '',
  settlementCurrency = '',
  fxDisplayPerSettlement = 1,
  defaultMajor = 1000,
  minMajor = 1,
  maxMajor,
  stepMajor = 100,
  presets = [500, 1000, 5000, 25000],
  confirmLabel = '',
  extraFieldsHtml = '',
  buildPayload = null,
  onPreview = null,
  onSubmit = null,
  lang = state.lang || 'en',
}: AmountPickerModalOptions = {}): HTMLDialogElement | null {
  const ru = lang === 'ru';
  const activeCcy = resolveActiveDisplayCurrency(
    (state.bundle && state.bundle.overview) as Record<string, unknown> | null | undefined,
    state.displayCurrency,
  );
  const ccy = String(currency || activeCcy.code || 'USD').toUpperCase();
  const settCcy = String(settlementCurrency || '').trim().toUpperCase();
  const fxNum = Number(fxDisplayPerSettlement);
  const fxRatio = Number.isFinite(fxNum) && fxNum > 0 ? fxNum : 1;
  const isConverted = Boolean(settCcy && settCcy !== ccy && Math.abs(fxRatio - 1) > 0.001);
  if (typeof document === 'undefined') return null;
  if (!document.getElementById(id) && typeof globalThis.HTMLDialogElement === 'undefined') return null;
  const dlg = ensureModalDialog(id, title || (ru ? 'Выбор суммы' : 'Select Amount'), { sizeClass: 'modal-narrow' });
  if (!dlg || typeof dlg.showModal !== 'function') return null;
  const body = document.getElementById(`${id}-body`);
  const foot = document.getElementById(`${id}-foot`);
  if (!body) return dlg;

  const presetBtns = (Array.isArray(presets) ? presets : []).map((v) => (
    `<button class="${btnClass()}" type="button" data-amt-preset="${esc(String(v))}">${esc(Number(v).toLocaleString('en-US'))} ${esc(ccy)}</button>`
  )).join('');
  const maxAttr = maxMajor !== undefined && Number.isFinite(Number(maxMajor)) && Number(maxMajor) > 0
    ? ` max="${esc(String(maxMajor))}"`
    : '';

  body.innerHTML = `
    <div id="${esc(id)}-error" class="${cx(TW.modalInlineError, 'hidden')}" role="alert"></div>
    ${subtitle ? `<div class="${cx(TW.muted, TW.smallNote)}">${esc(subtitle)}</div>` : ''}
    ${extraFieldsHtml}
    <label class="${TW.fieldLabel}" for="${esc(id)}-input">
      <span>${esc(ru ? `Сумма (${ccy})` : `Amount (${ccy})`)} <span class="${pillClass({ tone: 'subtle' })}" data-currency="1">${esc(ccy)}</span></span>
      <input id="${esc(id)}-input" class="${cx(TW.textInput, TW.num)}" type="number" min="${esc(String(minMajor))}"${maxAttr} step="${esc(String(stepMajor))}" value="${esc(String(defaultMajor))}">
    </label>
    ${presetBtns ? `<div class="${TW.actionRow}">${presetBtns}</div>` : ''}
    ${isConverted ? `<div id="${esc(id)}-settlement-hint" class="${cx(TW.muted, TW.smallNote)}" data-settlement-hint="1"></div>` : ''}
    ${onPreview ? `<div id="${esc(id)}-preview" class="${cx(TW.previewBox, TW.muted, TW.smallNote)}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</div>` : ''}`;

  if (foot) {
    foot.classList.remove('hidden');
    foot.innerHTML = `
      <button class="${btnClass()}" type="button" data-amt-cancel="1">${esc(ru ? 'Отмена' : 'Cancel')}</button>
      <button id="${esc(id)}-submit" class="${btnClass({ variant: 'primary' })}" type="button">${esc(confirmLabel || (ru ? 'Подтвердить' : 'Confirm'))}</button>`;
  }

  const inp = body.querySelector<HTMLInputElement>(`#${id}-input`);
  const errEl = body.querySelector<HTMLElement>(`#${id}-error`);
  const settHintEl = body.querySelector<HTMLElement>(`#${id}-settlement-hint`);
  const prevEl = body.querySelector<HTMLElement>(`#${id}-preview`);
  const cancelBtn = foot ? foot.querySelector<HTMLButtonElement>('[data-amt-cancel="1"]') : null;
  const submitBtn = foot ? foot.querySelector<HTMLButtonElement>(`#${id}-submit`) : null;

  const getMajor = (): number => {
    const floor = Number(minMajor || 1);
    const val = Math.max(floor, Number((inp && inp.value) || defaultMajor || 0));
    if (maxMajor !== undefined && Number.isFinite(Number(maxMajor)) && Number(maxMajor) >= floor) {
      return Math.min(Number(maxMajor), val);
    }
    return val;
  };
  const updateSettlementHint = (major: number): void => {
    if (!settHintEl || !isConverted) return;
    const localApprox = Math.round(displayMajorToNativeMinor(major, fxRatio) / 100).toLocaleString('en-US');
    settHintEl.textContent = ru
      ? `≈ ${localApprox} ${settCcy} (расчёт в ${settCcy})`
      : `≈ ${localApprox} ${settCcy} settlement`;
  };
  const getPayload = (): Record<string, unknown> => {
    const major = getMajor();
    const minor = isConverted || Math.abs(fxRatio - 1) > 0.001
      ? displayMajorToNativeMinor(major, fxRatio)
      : Math.round(major * 100);
    return typeof buildPayload === 'function' ? buildPayload(major, minor, body) : { amount: minor };
  };

  const refreshPreview = async (): Promise<void> => {
    updateSettlementHint(getMajor());
    if (!onPreview || !prevEl) return;
    prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Расчёт эффекта…' : 'Calculating preview…')}</span>`;
    try {
      const res = await onPreview(getPayload());
      prevEl.innerHTML = renderPreviewSummaryHTML(res, lang);
    } catch {
      prevEl.innerHTML = `<span class="${TW.muted}">${esc(ru ? 'Предпросмотр временно недоступен.' : 'Preview currently unavailable.')}</span>`;
    }
  };

  body.querySelectorAll<HTMLElement>('[data-amt-preset]').forEach((b) => {
    b.addEventListener('click', () => {
      if (inp) inp.value = String(b.dataset.amtPreset || defaultMajor);
      void refreshPreview();
    });
  });
  if (inp) inp.addEventListener('input', () => { void refreshPreview(); });
  body.querySelectorAll('select, input[type="checkbox"]').forEach((el) => {
    el.addEventListener('change', () => { void refreshPreview(); });
  });
  if (cancelBtn) cancelBtn.addEventListener('click', () => { if (dlg.open && typeof dlg.close === 'function') dlg.close(); });
  if (submitBtn) {
    submitBtn.addEventListener('click', async () => {
      if (typeof onSubmit === 'function') {
        await onSubmit(getPayload(), { dlg, errorEl: errEl, submitBtn });
      }
    });
  }

  if (!dlg.open && typeof dlg.showModal === 'function') dlg.showModal();
  void refreshPreview();
  return dlg;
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
}: ConfirmDialogOptions = {}): Promise<boolean> {
  if (typeof document === 'undefined') return Promise.resolve(true);
  const dlg = document.getElementById('dlg-confirm') as HTMLDialogElement | null;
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
    okBtn.className = danger ? btnClass({ variant: 'danger' }) : btnClass({ variant: 'primary' });
  }
  if (cancelBtn) cancelBtn.textContent = resolveText(cancelLabel, 'Cancel');

  return new Promise<boolean>((resolve) => {
    let settled = false;
    const finish = (val: boolean): void => {
      if (settled) return;
      settled = true;
      cleanup();
      if (dlg.open) dlg.close();
      resolve(val);
    };
    const onOk = (): void => finish(true);
    const onCancel = (): void => finish(false);
    const onNativeCancel = (e: Event): void => {
      e.preventDefault();
      finish(false);
    };
    const cleanup = (): void => {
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
export function bindInfoPopovers(langProvider: () => string = () => 'en'): void {
  if (typeof document === 'undefined') return;
  let activePop: HTMLDivElement | null = null;
  let activeAnchor: HTMLElement | null = null;

  const closePop = (): void => {
    if (activePop) {
      activePop.remove();
      activePop = null;
    }
    if (activeAnchor) {
      activeAnchor.setAttribute('aria-expanded', 'false');
      activeAnchor = null;
    }
  };

  document.addEventListener('click', (e: MouseEvent) => {
    const target = e.target as HTMLElement | null;
    const btn = target && target.closest ? target.closest<HTMLElement>('.tip-btn') : null;
    if (!btn) {
      if (activePop && target && !activePop.contains(target)) closePop();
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
    pop.className = TW.infoPopover;
    pop.setAttribute('role', 'tooltip');
    pop.innerHTML = `
      ${title ? `<div class="${TW.infoPopoverTitle}">${esc(title)}</div>` : ''}
      ${what ? `<div class="${TW.infoPopoverSec}"><span class="${TW.infoPopoverLbl}">${esc(ru ? 'Что это' : 'What it is')}</span><div>${esc(what)}</div></div>` : ''}
      ${formula ? `<div class="${TW.infoPopoverSec}"><span class="${TW.infoPopoverLbl}">${esc(ru ? 'Как считается' : 'How it is calculated')}</span><div>${esc(formula)}</div></div>` : ''}
      ${improve ? `<div class="${TW.infoPopoverSec}"><span class="${TW.infoPopoverLbl}">${esc(ru ? 'Как улучшить' : 'How to improve')}</span><div>${esc(improve)}</div></div>` : ''}`;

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

  document.addEventListener('keydown', (e: KeyboardEvent) => {
    if (e.key === 'Escape' && activePop) {
      if (typeof e.preventDefault === 'function') e.preventDefault();
      if (typeof e.stopImmediatePropagation === 'function') e.stopImmediatePropagation();
      closePop();
    }
  }, true);
}
