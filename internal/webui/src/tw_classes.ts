/* Birthseed Pure Utility-First Tailwind CSS v4 Composition Primitives (v4.6.0 / ADR-0007)
 * Zero-dependency leaf TypeScript module. Every utility class is backed strictly by
 * design/tailwind.theme.css tokens or zero-bracket @custom-variant / @utility directives
 * in design/tailwind.input.css. Semantic/test marker classes always lead each token string. */

export type ClassPart = string | false | null | undefined;

/**
 * Deterministically composes non-empty class strings.
 */
export function cx(...parts: readonly ClassPart[]): string {
  const out: string[] = [];
  for (let i = 0; i < parts.length; i += 1) {
    const part = parts[i];
    if (typeof part === 'string') {
      const trimmed = part.trim();
      if (trimmed) out.push(trimmed);
    }
  }
  return out.join(' ');
}

/**
 * Canonical immutable Tailwind CSS v4 utility map covering the entire WebUI surface.
 * Semantic and test-hook marker classes appear first so runtime JS selectors and
 * Playwright/unit locators remain 100% stable across Waves 1A-2.
 */
export const TW = {
  /* --- Icons & Typography --- */
  ico: 'ico w-(--size-ico) h-(--size-ico) shrink-0 ico-align',
  icoXs: 'ico-xs w-(--size-ico-xs) h-(--size-ico-xs) shrink-0 ico-xs-align',
  bold: 'bold font-semibold',
  muted: 'muted text-muted',
  accent: 'accent text-accent',
  pos: 'pos text-positive',
  neg: 'neg text-negative',
  warn: 'warn text-warning',
  smallNote: 'small-note text-body-sm wrap-anywhere',
  metaInline: 'meta-inline text-muted text-sm-tight ml-1-5 font-normal',
  num: 'num font-mono tabular-nums',
  entityName: 'entity-name text-title-md font-bold text-text wrap-anywhere leading-title',
  metaLine: 'meta-line text-meta text-muted-2 mt-0-5 wrap-anywhere',
  sectionTitle: 'section-title text-label font-bold text-muted-2 uppercase tracking-wider mb-1',
  cardTitle: 'card-title text-title-sm font-semibold text-text',
  sideCardTitle: 'side-card-title m-0 text-caption font-bold text-muted-2 uppercase tracking-widest',
  dividerTop: 'divider-top pt-2-5 border-t border-border',

  /* --- Topbar & Electron Desktop Chrome --- */
  topbar: 'topbar flex flex-nowrap items-center justify-between gap-x-2-5 gap-y-1-5 h-(--size-topbar) min-h-(--size-topbar) max-w-full overflow-hidden px-3 bg-chrome border-b border-border shrink-0 select-none',
  topbarGroup: 'topbar-group flex items-center flex-nowrap gap-1-5 min-w-0',
  topbarBrand: 'topbar-brand grow shrink basis-(--size-brand-basis) min-w-0 gap-2 overflow-hidden',
  topbarTransport: 'topbar-transport flex-none justify-center gap-1-5 min-w-0',
  topbarControls: 'topbar-controls flex-none justify-end gap-1-25 min-w-0',
  topbarVdiv: 'topbar-vdiv w-px h-(--size-vdiv-h) bg-border-control shrink-0',
  topbarWinControls: 'topbar-win-controls inline-flex items-center gap-0-5 ml-1 pl-1-5 border-l border-border no-drag',
  desktopWinBtn: 'desktop-win-btn inline-flex items-center justify-center border border-transparent bg-transparent text-muted text-body-sm leading-none min-w-(--size-btn-win) h-(--size-btn-win) px-1-5 rounded-sm cursor-pointer hover:bg-surface-2 hover:text-text',
  desktopWinClose: 'desktop-win-close hover:bg-critical-bg hover:text-critical-fg',
  hudIdentity: 'hud-identity inline-flex items-center gap-1-5 text-text text-body-lg whitespace-nowrap overflow-hidden min-w-0',
  hudName: 'hud-name font-semibold text-text overflow-hidden text-ellipsis whitespace-nowrap',
  hudSep: 'hud-sep text-muted-2 font-normal shrink-0',
  hudSub: 'hud-sub text-muted text-body-md font-medium overflow-hidden text-ellipsis whitespace-nowrap',
  hudDateChip: 'hud-date-chip font-mono tabular-nums text-sm font-semibold text-accent bg-selected-bg py-0-5 px-2 rounded-2sm whitespace-nowrap shrink-0',
  autopilotChip: 'autopilot-chip bg-surface border-border-control text-muted is-autopilot:bg-positive-bg is-autopilot:text-positive is-autopilot:border-positive-border is-autopilot:font-semibold',
  statusDot: 'status-dot w-(--size-dot-status) h-(--size-dot-status) rounded-full bg-muted-2 inline-block shrink-0',
  statusDotPos: 'status-dot pos w-(--size-dot-status) h-(--size-dot-status) rounded-full bg-positive inline-block shrink-0',
  statusDotWarn: 'status-dot warn w-(--size-dot-status) h-(--size-dot-status) rounded-full bg-warning inline-block shrink-0',
  statusDotPulse: 'status-dot w-(--size-dot-status) h-(--size-dot-status) rounded-full bg-positive inline-block shrink-0 shadow-pulse-ring animate-pulse-dot',

  /* --- Workstation 3-Pane Shell & Navigation --- */
  workstation: 'workstation flex-auto min-h-0 grid grid-cols-(--grid-cols-workstation) gap-0 p-0 bg-canvas',
  pane: 'pane relative flex flex-col min-w-0 min-h-0 bg-canvas border-0 rounded-none overflow-hidden @container',
  paneLeft: 'pane-left border-r border-border',
  paneRight: 'pane-right border-l border-border',
  paneCenter: 'pane-center',
  paneScroll: 'pane-scroll flex-auto min-w-0 min-h-0 overflow-y-auto overflow-x-hidden scrollbar-stable p-3 flex flex-col gap-2-5',
  centerPanel: 'center-panel min-w-0 w-full',
  centerScroll: 'center-scroll pt-4 px-6 pb-6 gap-3-5',
  centerHeader: 'center-header flex items-center justify-between px-6 bg-surface border-b border-border shrink-0 min-w-0',
  centerTabs: 'center-tabs flex items-center gap-6 overflow-x-auto scrollbar-none min-w-0 flex-auto',
  centerTab: 'center-tab inline-flex items-center gap-0 py-2-75 px-0 bg-transparent text-muted border-0 border-b-2 border-b-transparent rounded-none font-medium text-body-lg cursor-pointer whitespace-nowrap transition-colors duration-(--duration-fast) ease-standard hover:text-text is-active:bg-transparent is-active:text-accent is-active:border-b-accent is-active:font-semibold',
  minimizedDecisionBanner: 'minimized-decision-banner shrink-0 mt-2 mx-6 mb-0 flex items-center justify-between gap-2-5 py-1-5 px-3 bg-surface border border-border-control border-l-3 border-l-accent rounded-md',
  minDecLeft: 'min-dec-left flex items-center gap-2 min-w-0 text-body-sub',
  regimeBanner: 'regime-banner flex items-center justify-between gap-2-5 py-2 px-4 bg-warning-bg border-b border-warning-border text-warning text-body-sub shrink-0 is-prison:bg-negative-bg is-prison:border-negative-border is-prison:text-negative',
  regimeBannerLeft: 'regime-banner-left flex items-center gap-2 min-w-0 flex-wrap',
  subNavWrap: 'sub-nav-wrap relative flex items-center mb-3 border-b border-border min-w-0',
  subNav: 'sub-nav flex flex-nowrap gap-1 items-center min-h-(--size-subnav) pb-2-5 mb-3 border-b border-border overflow-x-auto scrollbar-none',
  subNavScroll: 'sub-nav-scroll absolute top-0-5 z-(--z-raised) inline-flex items-center justify-center w-(--size-btn-scroll) h-(--size-btn-scroll) p-0 rounded-full border border-border-control bg-surface text-muted cursor-pointer opacity-0 pointer-events-none transition-all duration-(--duration-fast) ease-standard hover:bg-surface-3 hover:text-text',
  subNavScrollLeft: 'sub-nav-scroll-left left-0',
  subNavScrollRight: 'sub-nav-scroll-right right-0',
  subNavInline: 'sub-nav-inline flex flex-wrap gap-1-5 items-center',
  subPill: 'sub-pill inline-flex items-center gap-1-25 h-(--size-btn-pill-h) py-1-25 px-2-75 rounded-full border border-transparent bg-transparent text-muted text-body-sm font-medium cursor-pointer whitespace-nowrap shrink-0 transition-colors duration-(--duration-fast) ease-standard hover:bg-surface-3 hover:text-text is-active:bg-brand-bg is-active:text-brand-fg is-active:font-semibold',
  filterPill: 'filter-pill inline-flex items-center gap-1 h-(--size-btn-filter-h) py-0 px-2-75 rounded-full border border-border bg-surface text-muted text-sm font-medium cursor-pointer whitespace-nowrap hover:border-accent hover:text-text is-active:bg-brand-bg is-active:text-brand-fg is-active:border-brand-bg is-active:font-semibold',

  /* --- Bottom Footer Bar --- */
  bottombar: 'bottombar flex flex-nowrap items-center justify-between gap-2 h-(--size-footer) min-h-(--size-footer) px-4 bg-chrome border-t border-border text-sm-tight text-muted-2 shrink-0',
  footerShortcuts: 'footer-shortcuts flex flex-nowrap items-center gap-1-5 overflow-x-auto min-w-0 flex-auto scrollbar-none',
  footerShortcutBtn: 'footer-shortcut-btn inline-flex items-center gap-1-25 py-0-5 px-1-75 bg-transparent text-muted border-0 rounded-2sm text-sm-tight cursor-pointer whitespace-nowrap hover:bg-surface-2 hover:text-text',
  keycap: 'keycap inline-flex items-center justify-center min-w-(--size-keycap-min) py-px px-1-25 font-mono text-keycap font-semibold text-muted bg-surface-2 border border-border-control rounded-xs',
  footerVer: 'footer-ver font-mono text-label font-semibold text-muted whitespace-nowrap shrink-0',
  bottombarRight: 'bottombar-right flex items-center gap-1-5 flex-nowrap shrink-0',
  footerBtnGroup: 'footer-btn-group flex items-center gap-2 flex-wrap',
  footerPillBtn: 'footer-pill-btn relative inline-flex items-center gap-1-25 h-(--size-btn-footer-pill) py-0 px-2-25 rounded-full border border-border-control bg-surface-2 text-text text-label-xs font-semibold cursor-pointer whitespace-nowrap hover:border-accent hover:bg-selected-bg hover:text-selected-fg',
  notifBadge: 'notif-badge inline-flex items-center justify-center min-w-(--size-badge-min) h-(--size-badge-min) py-0 px-1 rounded-full bg-accent text-brand-fg font-mono text-micro font-bold',
  secretsCountBadge: 'secrets-count-badge inline-flex items-center justify-center min-w-(--size-badge-min) h-(--size-badge-min) py-0 px-1 ml-1-25 rounded-full bg-warning-bg border border-warning-border text-warning font-mono text-micro font-bold',

  /* --- Surfaces, Cards & Layout Stacks --- */
  panelBodyStack: 'panel-body-stack flex flex-col gap-3-5 min-w-0',
  card: 'card bg-surface border border-border rounded-lg py-3-5 px-4 shadow-card flex flex-col gap-2-5 min-w-0',
  sideCard: 'side-card bg-surface border border-border rounded-lg py-3 px-3-25 shadow-card flex flex-col gap-2 min-w-0',
  subCard: 'sub-card bg-surface-2 border border-border rounded-md-plus py-2-5 px-3 flex flex-col gap-1-5 min-w-0',
  selectedCard: 'selected-card border-accent bg-selected-bg',
  spotlightCard: 'spotlight-card border-accent-border-card bg-surface shadow-card',
  discoverCard: 'discover-card bg-surface-2 border border-border rounded-lg py-3-5 px-4 flex items-center justify-between gap-3 flex-wrap',
  discoverCardCopy: 'discover-card-copy flex flex-col gap-0-75 min-w-0 grow shrink basis-(--size-discover-basis)',
  sectionHeaderRow: 'section-header-row flex items-center justify-between gap-2 flex-wrap min-w-0 mb-1',
  actionRow: 'action-row flex flex-wrap gap-1-5 items-center',
  chipRow: 'chip-row flex flex-wrap gap-1-5 items-center',
  compactList: 'compact-list flex flex-col gap-1-25',
  tradeTicket: 'trade-ticket bg-surface border border-accent rounded-lg-sm py-3 px-3-5 mb-3 flex flex-col gap-2',
  conscriptionCard: 'conscription-card border-warning-border bg-warning-bg',
  detentionCard: 'detention-card border-negative-border bg-negative-bg',
  otdCard: 'otd-card bg-selected-bg border-accent-border-otd mb-2-5',
  branchRow: 'branch-row bg-surface-2 border border-border rounded-md py-1-5 px-2-5 flex flex-row items-center justify-between gap-2 min-w-0 is-active:border-accent is-active:bg-selected-bg',
  studioAdvDetails: 'studio-adv-details bg-surface-2 border border-border rounded-md py-2 px-3',
  studioAdvSummary: 'studio-adv-summary cursor-pointer text-body-sm font-semibold text-muted',
  lifeCardPreview: 'life-card-preview w-full rounded-lg overflow-hidden border border-border mb-2',
  sfcAuditBar: 'sfc-audit-bar flex flex-wrap items-center justify-between gap-2 py-2-25 px-3 bg-surface-2 border border-border rounded-md text-body-sub',
  taxDrawerWell: 'tax-drawer-well mt-2-5 py-3 px-3-5 bg-surface-2 border border-border rounded-md flex flex-col gap-2-5',
  ballotList: 'ballot-list flex flex-col gap-2',
  ballotRadioCard: 'ballot-radio-card flex items-start gap-2-5 py-2-5 px-3 rounded-md border border-border bg-surface-2 cursor-pointer has-checked:border-accent has-checked:bg-selected-bg',
  prioritySelectCard: 'priority-select-card flex flex-col gap-1-5 py-2-5 px-3 border border-border rounded-md bg-surface-2 text-left cursor-pointer text-text is-active:border-accent is-active:bg-selected-bg is-active:text-selected-fg is-selected:border-accent is-selected:bg-selected-bg is-selected:text-selected-fg',
  plannedQueueItem: 'planned-queue-item flex items-center justify-between gap-2-5 py-2 px-2-5 rounded-md bg-surface-2 border border-border',
  plannedQueueCopy: 'planned-queue-copy flex flex-col gap-0-5 min-w-0 flex-auto',
  autoInvestSummary: 'auto-invest-summary border-border bg-surface mt-2-5 is-active:border-accent',
  contactCard: 'contact-card flex flex-col gap-1-5',
  packRow: 'pack-row flex items-center justify-between gap-2 py-2 px-2-5 border border-border rounded-md bg-surface-2',
  replayReport: 'replay-report flex flex-col gap-1-5 p-3 rounded-md border border-border bg-surface-2 is-ok:border-positive-border is-ok:bg-positive-bg is-err:border-negative-border is-err:bg-negative-bg',

  /* --- KPI Strips, Wells & Sidebar Finance --- */
  kpiStrip: 'kpi-strip grid grid-cols-(--grid-cols-kpi) gap-2-5',
  kpiStrip4: 'kpi-strip kpi-strip-4 grid grid-cols-4 gap-2-5',
  kpiBox: 'kpi-box bg-surface border border-border rounded-lg-sm py-3 px-3-5 shadow-card flex flex-col gap-1 min-w-0',
  kpiLbl: 'kpi-lbl text-sm-tight text-muted font-medium',
  kpiVal: 'kpi-val font-mono text-kpi-fluid font-semibold tabular-nums whitespace-nowrap overflow-hidden text-ellipsis max-w-full min-w-0 wrap-normal break-normal leading-btn',
  kpiValText: 'kpi-val-text font-sans text-title-lg font-semibold leading-kpi-text whitespace-normal wrap-normal break-normal hyphens-auto',
  kpiSub: 'kpi-sub flex items-center gap-1 text-label-xs text-muted-2 min-w-0',
  kpiSubText: 'kpi-sub-text block overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  financeHeadRow: 'finance-head-row flex-nowrap gap-1-5',
  financeTiles2: 'finance-tiles-2 grid grid-cols-2 gap-1-75',
  kpiWell: 'kpi-well bg-surface-2 border border-border rounded-md py-1-5 px-1-75 flex flex-col gap-0-5 min-w-0',
  kpiWellLbl: 'kpi-well-lbl text-caption text-muted-2 font-medium',
  kpiWellVal: 'kpi-well-val text-kpi-well tracking-tight-2 text-left overflow-hidden text-ellipsis whitespace-nowrap',
  financeMiniRow: 'finance-mini-row flex items-center justify-between gap-2 min-w-0',
  cfNetVal: 'cf-net-val whitespace-nowrap shrink-0',
  financeSparkHead: 'finance-spark-head flex items-center justify-between gap-1-5 min-w-0',
  dossierHeadRow: 'dossier-head-row flex items-center gap-2-5',
  dossierPortrait: 'dossier-portrait w-(--size-portrait-dossier) h-(--size-portrait-dossier) flex-none basis-(--size-portrait-dossier) rounded-lg-sm overflow-hidden',
  portraitSvg: 'portrait-svg block w-full h-full',
  dossierHeadText: 'dossier-head-text min-w-0 flex-auto',
  dossierNameRow: 'dossier-name-row flex items-start justify-between gap-1-5 min-w-0',
  dossierOriginRow: 'dossier-origin-row flex items-center min-w-0 mt-0-75 mb-0-5',

  /* --- Structural Grids & Key-Value Rows --- */
  cardGrid2: 'card-grid-2 grid grid-cols-2 gap-3 min-w-0',
  cardGrid3: 'card-grid-3 grid grid-cols-(--grid-cols-card-3) gap-2-5 min-w-0',
  cardGrid4: 'card-grid-4 grid grid-cols-4 gap-2-5 min-w-0',
  kvGrid2: 'kv-grid-2 grid grid-cols-(--grid-cols-kv-2) gap-2-5',
  kvBlock: 'kv-block flex flex-col gap-0-75 min-w-0',
  kvRow: 'kv-row flex justify-between items-center gap-x-3 gap-y-2 min-w-0',
  kvLblWithTip: 'kv-lbl-with-tip inline-flex items-center gap-1-25 flex-wrap',
  traitTipChip: 'trait-tip-chip inline-flex items-center gap-1',
  eduStudioGrid: 'edu-studio-grid grid grid-cols-(--grid-cols-edu) gap-x-3 gap-y-2-5',
  eduSummaryBar: 'edu-summary-bar flex items-center justify-between gap-3 flex-wrap py-2-5 px-3 bg-surface-2 border border-border rounded-md-plus',
  studioCardGrid: 'studio-card-grid grid grid-cols-(--grid-cols-studio-card) gap-2-5',
  studioTile: 'studio-tile flex flex-col justify-between gap-2',
  acqCardGrid: 'acq-card-grid grid grid-cols-(--grid-cols-acq-card) gap-2-5',
  acqCard: 'acq-card flex flex-col justify-between gap-2',
  toolsGrid: 'tools-grid grid grid-cols-(--grid-cols-tools) gap-2',
  relocateCityGrid: 'relocate-city-grid grid grid-cols-(--grid-cols-relocate-city) gap-2-5',
  relocateCityCard: 'relocate-city-card flex flex-col justify-between gap-1-5',
  cityCompareGrid: 'city-compare-grid grid grid-cols-2 gap-3',
  healthPlanRow: 'health-plan-row flex-wrap gap-x-2-5 gap-y-1-5',
  healthPlanName: 'health-plan-name grow shrink basis-(--size-health-plan-basis) min-w-(--size-health-plan-min) wrap-normal break-normal',

  /* --- Interactive Controls, Buttons, Focus & Forms --- */
  cmdBtnLabel: 'cmd-btn-label overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  linkBtn: 'link-btn inline-flex items-center gap-1 min-h-(--size-btn-link-h) py-px px-1-5 bg-transparent text-accent border border-transparent rounded-2sm text-sm font-medium cursor-pointer whitespace-nowrap hover:bg-selected-bg hover:text-accent-hover',
  tipBtn: 'tip-btn inline-flex items-center justify-center min-w-(--size-btn-tip) min-h-(--size-btn-tip) bg-transparent border-0 rounded-full text-muted-2 cursor-pointer p-0 shrink-0 align-middle hover:bg-surface-2 hover:text-accent',
  btnSeg: 'btn-seg inline-flex items-center gap-0-5 p-0-5 bg-surface-2 border border-border rounded-md',
  segBtn: 'seg-btn inline-flex items-center justify-center gap-1 h-(--size-btn-seg-h) py-0 px-2 border border-transparent rounded-sm bg-transparent text-muted font-sans tabular-nums text-sm-seg font-medium cursor-pointer whitespace-nowrap not-disabled:hover:text-text not-disabled:hover:bg-surface-hover-72 is-active:bg-surface is-active:text-accent is-active:font-semibold is-active:shadow-seg',
  segDiv: 'seg-div w-px h-(--size-seg-div-h) bg-border-control mx-0-5 shrink-0',
  focusGrid: 'focus-grid grid grid-cols-2 gap-1-5',
  focusCardBtn: 'focus-card-btn inline-flex items-center justify-start gap-1-5 min-h-(--size-ctrl-compact-h) py-1-25 px-2 rounded-md border border-border bg-surface text-text text-sm-plus font-medium cursor-pointer text-left min-w-0 overflow-hidden transition-colors duration-(--duration-fast) ease-standard hover:border-accent hover:bg-surface-2 is-active:bg-selected-bg is-active:text-selected-fg is-active:border-2 is-active:border-accent is-active:py-1 is-active:px-1-75 is-active:font-semibold',
  focusCardWide: 'focus-card-wide col-span-full justify-center',
  focusLbl: 'focus-lbl overflow-hidden text-ellipsis whitespace-nowrap',
  focusHintCaption: 'focus-hint-caption text-label-sm text-muted-2 pt-1-5 border-t border-border leading-hint',
  textInput: 'text-input bg-surface text-text border border-border-control rounded-md py-1-5 px-2-5 min-h-(--size-ctrl-h) min-w-0 max-w-full focus:border-accent focus:outline-none focus:shadow-focus-ring',
  compactSelect: 'compact-select bg-surface text-text border border-border-control rounded-md py-1 px-2-5 min-h-(--size-ctrl-compact-h) min-w-0 max-w-full text-body-sub focus:border-accent focus:outline-none focus:shadow-focus-ring',
  selectInput: 'select-input bg-surface text-text border border-border-control rounded-md py-1-5 px-2-5 min-h-(--size-ctrl-h) min-w-0 max-w-full focus:border-accent focus:outline-none focus:shadow-focus-ring',
  codeInput: 'code-input bg-surface text-text border border-border-control rounded-md py-1-5 px-2-5 min-h-(--size-ctrl-h) min-w-0 max-w-full font-mono text-body-sub w-full focus:border-accent focus:outline-none focus:shadow-focus-ring',
  noteTextarea: 'note-textarea w-full resize-y min-h-(--size-textarea-min) bg-surface-2',
  fieldLabel: 'field-label flex flex-col gap-1 text-body-sm text-muted font-medium',
  fieldLabelInline: 'field-label-inline inline-flex items-center gap-1-5 text-body-sm text-muted',
  formRow: 'form-row flex flex-wrap gap-2 items-center',
  formStack: 'form-stack flex flex-col gap-2-5 min-w-0',
  schemaField: 'schema-field flex flex-col gap-1',
  schemaForm: 'schema-form flex flex-col gap-2 empty:hidden',
  schemaFieldInline: 'schema-field-inline inline-flex items-center gap-1-5 text-body-toast cursor-pointer',
  radioCardGrid: 'radio-card-grid grid grid-cols-(--grid-cols-radio) gap-2 mt-1',
  radioCard: 'radio-card flex items-start gap-2-5 py-2-5 px-3 bg-surface border border-border rounded-md-plus cursor-pointer text-text has-checked:border-2 has-checked:border-accent has-checked:py-2-25 has-checked:px-2-75 has-checked:bg-selected-bg',
  previewBox: 'preview-box bg-surface border border-border rounded-md p-2-5 text-body-md overflow-x-auto empty:hidden',
  previewCard: 'preview-card flex flex-col gap-2',
  previewOk: 'preview-ok border-l-3 border-l-positive pl-2',
  previewBlocked: 'preview-blocked border-l-3 border-l-negative pl-2',
  dropdownWrap: 'dropdown-wrap relative',
  dropdownMenu: 'dropdown-menu absolute right-0 top-(--offset-dropdown-top) z-(--z-dropdown) min-w-(--size-dropdown-min) bg-surface border border-border-control rounded-lg-sm p-1-25 shadow-modal flex flex-col gap-0-5',
  dropdownItem: 'dropdown-item flex items-center gap-2 w-full py-1-75 px-2-5 border-0 rounded-sm bg-transparent text-text text-body-md text-left cursor-pointer hover:bg-selected-bg hover:text-selected-fg',
  searchFieldWrap: 'search-field-wrap relative grow shrink basis-(--size-search-basis) min-w-0',
  searchFieldIco: 'search-field-ico absolute left-2-5 top-1/2 -translate-y-1/2 text-muted-2 pointer-events-none',

  /* --- Badges, Unlock Dot, Meters & Vitals --- */
  pillTruncText: 'pill-trunc-text block overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  unlockDot: 'unlock-dot w-(--size-dot-sm) h-(--size-dot-sm) rounded-full bg-positive shadow-unlock-ring inline-block shrink-0 ml-1-25',
  typoCodeBadge: 'typo-code-badge cursor-help',
  legalPill: 'legal-pill self-start mt-1 whitespace-normal',
  meter4: 'meter-4 inline-flex items-center gap-0-5 align-middle',
  meterSeg: 'meter-seg inline-block w-(--size-meter-w) h-(--size-meter-h) rounded-micro bg-surface-3 is-on:bg-accent',
  vitalsStack: 'vitals-stack flex flex-col gap-2-75',
  vitalMetaStrip: 'vital-meta-strip flex flex-wrap gap-1-25',
  vitalRow: 'vital-row flex flex-col gap-1 min-w-0',
  vitalHeadRow: 'vital-head-row flex-nowrap items-center gap-1-5',
  vitalLbl: 'vital-lbl inline-flex items-center gap-1 text-body-compact font-medium text-text whitespace-nowrap min-w-0 overflow-hidden',
  vitalLblTxt: 'vital-lbl-txt overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  vitalVal: 'vital-val text-sm-plus font-semibold text-text whitespace-nowrap shrink-0',
  vitalRowClickable: 'vital-row-clickable cursor-pointer py-1-25 px-1-5 my-(--spacing-neg-1-25) mx-(--spacing-neg-1-5) rounded-md transition-colors duration-(--duration-fast) ease-standard hover:bg-surface-2',
  vitalRems: 'vital-rems flex flex-wrap gap-1-25 mt-0-5',
  driverLine: 'driver-line flex justify-between items-center gap-1-5 text-label-xs text-muted-2 min-w-0',
  driverLineTxt: 'driver-line-txt overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  statBarRow: 'stat-bar-row flex flex-col gap-1 mb-1-5',
  barTrack: 'bar-track relative h-(--size-bar-track) bg-surface-3 rounded-full overflow-hidden',
  barTrackEq: 'bar-track bar-track-eq relative h-(--size-bar-track) bg-surface-3 rounded-full overflow-visible',
  barTrackCap: 'bar-track bar-track-cap relative h-(--size-bar-track-cap) bg-surface-3 rounded-full overflow-visible',
  vitalsEqTick: 'vitals-eq-tick absolute top-(--spacing-neg-0-75) bottom-(--spacing-neg-0-75) w-(--size-eq-tick) bg-accent rounded-2xs pointer-events-none',
  vitalsStressHero: 'vitals-stress-hero gap-2-5',
  vitalsEqBarWrap: 'vitals-eq-bar-wrap flex flex-col gap-1-5',
  vitalsStressTrack: 'vitals-stress-track h-(--size-bar-track-stress)',
  vitalsEqBox: 'vitals-eq-box bg-surface-2 border border-border rounded-md py-3 px-3-5 flex flex-col gap-2',
  vitalsEqLayer: 'vitals-eq-layer bg-surface border border-border rounded-sm py-2-5 px-3 flex flex-col gap-1-25',
  vitalsEqLayerHighlight: 'vitals-eq-layer vitals-eq-layer-highlight bg-surface-3 border border-border rounded-sm py-2-5 px-3 flex flex-col gap-1-25',
  bondsList: 'bonds-list flex flex-col',
  bondRow: 'bond-row flex items-center justify-between gap-2 py-1-75 px-0 border-b border-border first:pt-0-5 last:border-b-0 last:pb-0',
  bondLeft: 'bond-left flex items-center gap-1-5 min-w-0',
  bondCopy: 'bond-copy flex flex-col min-w-0',
  bondName: 'bond-name text-body-sub font-semibold text-text whitespace-nowrap overflow-hidden text-ellipsis',
  bondSub: 'bond-sub text-label-xs text-muted-2 whitespace-nowrap overflow-hidden text-ellipsis',
  bondScore: 'bond-score text-body-sm shrink-0',
  coalitionBar: 'coalition-bar flex w-full h-(--size-coalition-bar-h) rounded-md overflow-hidden border border-border my-2-5 mx-0',
  coalitionSeg: 'coalition-seg flex items-center justify-center text-xs-rem font-semibold text-brand-fg whitespace-nowrap overflow-hidden py-0 px-1-5',
  heirSplitBar: 'heir-split-bar flex w-full h-(--size-coalition-bar-h) rounded-md overflow-hidden border border-border my-2-5 mx-0',
  heirSplitSeg: 'heir-split-seg flex items-center justify-center text-xs-rem font-semibold text-brand-fg whitespace-nowrap overflow-hidden py-0 px-1-5',

  /* --- Modals, Overlays, Popovers & Toasts --- */
  modalDialog: 'modal-dialog p-0 border border-border-control rounded-lg bg-surface text-text w-(--modal-w-standard) max-h-(--modal-max-h) overflow-hidden shadow-modal backdrop:bg-backdrop backdrop:backdrop-blur-backdrop',
  modalFrame: 'modal-frame flex flex-col h-full max-h-(--modal-max-h) overflow-hidden',
  modalHead: 'modal-head flex items-center justify-between gap-2-5 py-3-25 px-4-5 bg-surface border-b border-border shrink-0',
  modalTitleText: 'modal-title-text text-title font-semibold text-text',
  modalBody: 'modal-body py-4 px-4-5 overflow-y-auto overflow-x-hidden scrollbar-stable flex flex-col gap-3 flex-auto min-h-0',
  modalFoot: 'modal-foot flex items-center justify-end gap-2 py-2-75 px-4-5 bg-surface-2 border-t border-border shrink-0',
  modalFooterInline: 'modal-footer-inline flex items-center justify-end gap-2 flex-wrap',
  modalFooterSplit: 'modal-footer-split flex items-center justify-between gap-2-5 flex-wrap',
  modalBtnEnd: 'modal-btn-end justify-end',
  modalBtnRow: 'modal-btn-row flex flex-wrap gap-2',
  modalInlineError: 'modal-inline-error py-2 px-2-75 rounded-sm border border-negative-border bg-negative-bg text-negative text-sm-tight leading-err',
  modalSplit: 'modal-split grid grid-cols-(--grid-cols-modal-split) gap-4 min-h-0 flex-auto overflow-hidden',
  settingsTabs: 'settings-tabs flex items-center gap-4-5 py-0 px-4-5 bg-surface border-b border-border overflow-x-auto shrink-0',
  settingsTab: 'settings-tab inline-flex items-center gap-1-5 py-2-5 px-0 border-0 border-b-2 border-b-transparent rounded-none bg-transparent text-muted text-body-sub font-medium cursor-pointer whitespace-nowrap hover:text-text is-active:text-accent is-active:border-b-accent is-active:font-semibold',
  settingsScrollBody: 'settings-scroll-body flex-auto min-h-0 overflow-y-auto',
  settingsPane: 'settings-pane flex flex-col gap-3',
  interruptModalTitleGroup: 'interrupt-modal-title-group flex items-center gap-2 min-w-0 flex-wrap',
  interruptBody: 'interrupt-body m-0 text-lead leading-intr text-text',
  interruptChoicesCol: 'interrupt-choices-col flex flex-col gap-2',
  intrChoiceBtn: 'intr-choice-btn flex items-center justify-between gap-2-5 w-full py-3 px-3-5 text-left bg-surface text-text border border-border-control rounded-md-plus text-body-lg font-medium cursor-pointer transition-colors duration-(--duration-fast) ease-standard not-disabled:hover:border-accent not-disabled:hover:bg-selected-bg not-disabled:hover:text-selected-fg is-disabled:opacity-56 is-disabled:bg-surface-2 is-disabled:cursor-not-allowed',
  intrChoiceLeft: 'intr-choice-left flex items-center gap-2-5 min-w-0',
  intrAutoresumeSlot: 'intr-autoresume-slot min-h-(--size-autoresume-slot) flex items-center shrink-0',
  actionsModalBody: 'actions-modal-body gap-2-5 overflow-hidden',
  actionsStickyControls: 'actions-sticky-controls flex flex-col gap-2 pb-2-5 border-b border-border shrink-0',
  actionsSearchBar: 'actions-search-bar flex gap-2 items-center',
  actionsSearchInput: 'actions-search-input flex-auto',
  actionsCatTabs: 'actions-cat-tabs gap-1-25',
  cmdList: 'cmd-list flex flex-col gap-1 min-h-0 overflow-y-auto overflow-x-hidden scrollbar-stable pr-1',
  cmdItem: 'cmd-item shrink-0 min-h-(--size-cmd-item) flex flex-col justify-center py-2 px-2-5 border border-transparent rounded-md bg-transparent cursor-pointer min-w-0 overflow-hidden transition-colors duration-(--duration-fast) ease-standard hover:bg-surface-2 is-selected:border-accent-border-mid is-selected:bg-selected-bg is-selected:text-selected-fg is-locked:opacity-65',
  cmdItemRow: 'cmd-item-row flex items-center justify-between gap-2 min-w-0',
  cmdItemCopy: 'cmd-item-copy flex flex-col gap-0-5 min-w-0 flex-auto overflow-hidden',
  cmdItemTitle: 'cmd-item-title block overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  cmdItemMeta: 'cmd-item-meta overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  cmdDetail: 'cmd-detail flex flex-col gap-2-5 min-w-0 min-h-0 overflow-y-auto py-3 px-3-5 bg-surface-2 border border-border rounded-lg-sm',
  toastStack: 'toast-stack fixed right-4 bottom-11 z-(--z-toast) flex flex-col gap-2 max-w-(--overlay-toast-max-w) pointer-events-none',
  modalToastHost: 'modal-toast-host fixed right-5 bottom-5 z-(--z-modal-toast) flex flex-col gap-2 max-w-(--overlay-modal-toast-max-w) pointer-events-none',
  toastClose: 'toast-close bg-transparent border-0 text-muted rounded-2sm min-w-(--size-btn-scroll) min-h-(--size-btn-scroll) inline-flex items-center justify-center cursor-pointer hover:bg-surface-2 hover:text-text',
  infoPopover: 'info-popover fixed z-(--z-popover) w-(--overlay-info-pop-w) bg-surface text-text border border-border-control rounded-md py-2-5 px-3 shadow-modal flex flex-col gap-1-75 text-sm leading-pop',
  infoPopoverTitle: 'info-popover-title font-semibold text-text pb-1 border-b border-border',
  infoPopoverSec: 'info-popover-sec flex flex-col gap-0-5 text-muted',
  infoPopoverLbl: 'info-popover-lbl text-xs-rem font-bold uppercase tracking-wide text-muted-2',
  footerPopover: 'footer-popover fixed right-4 bottom-9-5 z-(--z-popover) w-(--overlay-footer-pop-w) max-h-(--overlay-footer-pop-max-h) bg-surface text-text border border-border-control rounded-lg shadow-modal flex flex-col overflow-hidden',
  footerPopoverHead: 'footer-popover-head flex items-center justify-between gap-2 py-2-5 px-3-5 border-b border-border bg-surface',
  footerPopoverBody: 'footer-popover-body py-2-5 px-3-5 overflow-y-auto scrollbar-stable flex flex-col gap-2',
  procRow: 'proc-row bg-surface-2 border border-border rounded-md py-2 px-2-5 flex flex-col gap-1-5',
  notifDrawer: 'notif-drawer flex flex-col',
  notifFilterRow: 'notif-filter-row py-2 px-3-5 border-b border-border bg-surface-2 shrink-0',
  notifOppActions: 'notif-opp-actions flex flex-wrap items-center gap-1-5 mt-1',

  /* --- Chronicle & Book of Life --- */
  memoirControls: 'memoir-controls flex flex-wrap items-center justify-between gap-2 mb-3',
  memoirControlsLeft: 'memoir-controls-left flex flex-wrap items-center gap-2-5',
  bookArticle: 'book-article max-w-(--size-book-measure) mx-auto bg-surface border border-border rounded-lg py-5-5 px-6-5 shadow-card font-serif text-title-lg leading-book',
  bookMeta: 'book-meta text-sm text-muted-2 mb-1-5 font-mono',
  bookHeadline: 'book-headline font-serif text-display-md font-semibold mt-1 mb-3-5 leading-title text-text',
  bookProse: 'book-prose mt-0 mb-3',
  bookProseGood: 'book-prose-good border-l-2 border-l-positive pl-3',
  bookProseBad: 'book-prose-bad border-l-2 border-l-negative pl-3',
  bookProseNote: 'book-prose-note text-muted italic',
  bookProseBridge: 'book-prose-bridge text-muted text-body-lg',
  bookMilestone: 'book-milestone py-2-25 px-3-25 my-2-5 mx-0 bg-surface-2 border-l-3 border-l-accent rounded-sm text-body-prose-sm',
  bookMilestonesWrap: 'book-milestones-wrap flex flex-col gap-2 mt-4',
  bookStatsStrip: 'book-stats-strip grid grid-cols-(--grid-cols-book-stat) gap-2 mt-3 mb-4-5 py-2-5 px-3 bg-surface-2 border border-border rounded-md',
  bookStatChip: 'book-stat-chip flex flex-col gap-0-5 min-w-0',
  bookStatLbl: 'book-stat-lbl text-xs-plus text-muted uppercase tracking-wide',
  bookStatVal: 'book-stat-val text-body-lg font-semibold text-text',
  chronToolbar: 'chron-toolbar flex gap-2 items-center mb-2-5 flex-wrap',
  chronSearchInput: 'chron-search-input w-full pl-8 bg-surface',
  chronCatPills: 'chron-cat-pills mb-3',
  chronicleList: 'chronicle-list flex flex-col gap-2 mt-1-5',
  chronYearDivider: 'chron-year-divider flex items-center gap-2-5 mt-2 mb-0-5',
  chronYearPill: 'chron-year-pill font-mono text-label font-semibold text-accent bg-selected-bg py-0-5 px-2 rounded-sm',
  chronYearLine: 'chron-year-line flex-auto h-px bg-border',
  chronYearMsBadge: 'chron-year-ms-badge ml-1-5 text-2xs-rem',
  chronRowNote: 'chron-row-note border-l-3 border-l-accent',
  chronCardBody: 'chron-card-body flex flex-col gap-0-75 min-w-0 flex-auto',
  chronMetaLine: 'chron-meta-line flex items-center gap-1-5 text-label text-muted-2',
  chronDate: 'chron-date font-mono text-muted-2 text-label',
  chronSep: 'chron-sep text-border-control',
  chronCatLbl: 'chron-cat-lbl font-semibold text-accent',
  chronHeadline: 'chron-headline font-medium text-text leading-body',
  chronHeadlineMilestone: 'chron-headline font-serif text-title-sm font-semibold text-text leading-body',
  chronCause: 'chron-cause block text-muted text-sm-seg mt-0-5',
  chronScrollSentinel: 'chron-scroll-sentinel py-2-5 px-0 text-center text-sm text-muted-2',
  chronStarBtn: 'chron-star-btn inline-flex items-center justify-center w-(--size-btn-star) h-(--size-btn-star) p-0 bg-transparent border-0 text-muted-2 rounded-sm cursor-pointer shrink-0 hover:bg-surface-2 hover:text-accent is-starred:text-accent',

  /* --- Tables, Markets & Skeletons --- */
  dataTableWrap: 'data-table-wrap overflow-x-auto w-full',
  dataTable: 'data-table w-full border-collapse text-body-table',
  mktTable: 'data-table mkt-table w-full border-collapse text-sm-tight',
  mktInstCell: 'mkt-inst-cell flex items-center gap-1-25 min-w-0 max-w-(--size-mkt-inst-max)',
  mktTickerBadge: 'mkt-ticker-badge inline-flex items-center py-px px-1-25 rounded-2sm bg-surface-2 border border-border font-mono text-2xs-rem font-bold text-text shrink-0',
  mktInstName: 'mkt-inst-name overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  mktMiniSpark: 'mkt-mini-spark block',
  skeletonStack: 'skeleton-stack flex flex-col gap-2-5 w-full',
  skeletonKpiGrid: 'skeleton-kpi-grid grid grid-cols-(--grid-cols-skeleton) gap-2-5',
  skeletonKpi: 'skeleton-kpi h-(--size-skeleton-kpi) bg-shimmer animate-shimmer rounded-sm',
  skeletonCard: 'skeleton-card bg-surface border border-border rounded-lg p-3-5 flex flex-col gap-2',
  skeletonMapBox: 'skeleton-map-box h-(--size-skeleton-map)',
  skeletonLine: 'skeleton-line h-(--size-skeleton-line) bg-shimmer animate-shimmer rounded-sm',
  skeletonLineLg: 'skeleton-line sk-h-lg h-(--size-skeleton-line-lg) bg-shimmer animate-shimmer rounded-sm',

  /* --- Visualizations, World Atlas, Charts & Family Tree --- */
  svgChartWrap: 'svg-chart-wrap flex-none flex flex-col gap-0-75',
  sparkSvg: 'spark-svg block w-full h-(--size-spark-h)',
  sparkAxisRow: 'spark-axis-row flex justify-between items-center text-xs-plus text-muted-2',
  vizBox: 'viz-box flex flex-col gap-2 w-full min-w-0',
  vizSvgFull: 'viz-svg-full block w-full h-auto',
  vizSvgDag: 'viz-svg-dag block w-full h-auto',
  worldAtlasGrid: 'world-atlas-grid grid grid-cols-(--grid-cols-atlas) gap-3-5 items-start',
  worldAtlasGridTable: 'world-atlas-grid world-atlas-grid-table grid grid-cols-1 gap-3-5 items-start',
  worldAtlasMapCard: 'world-atlas-map-card p-3',
  worldAtlasInspector: 'world-atlas-inspector gap-2-5',
  inspectorMetrics: 'inspector-metrics flex flex-col gap-1-5 pt-1-5 border-t border-border',
  mapAtlasBox: 'map-atlas-box gap-2-5',
  mapToolbar: 'map-toolbar flex flex-wrap items-center justify-between gap-1-5',
  mapRegionPills: 'map-region-pills flex flex-wrap gap-1 min-w-0',
  mapZoomControls: 'map-zoom-controls flex flex-nowrap gap-1 shrink-0',
  mapRegBtn: 'map-reg-btn py-0-75 px-1-75 text-label-sm min-h-(--size-btn-seg-h) whitespace-nowrap',
  mapZoomBtn: 'map-zoom-btn py-0-75 px-1-75 text-label-sm min-h-(--size-btn-seg-h) whitespace-nowrap',
  mapImpactBanner: 'map-impact-banner py-2 px-3 rounded-md bg-surface-2 border border-border text-body-sm text-muted',
  mapStage: 'map-stage relative w-full bg-canvas border border-border rounded-lg-sm overflow-hidden',
  mapHoverPill: 'map-hover-pill absolute top-2-5 left-3 z-(--z-raised) max-w-(--size-map-pill-max-w) py-1 px-2-5 rounded-full bg-surface-glass border border-border text-sm-seg font-semibold text-text pointer-events-none whitespace-nowrap overflow-hidden text-ellipsis',
  mapDockedLegend: 'map-docked-legend absolute left-2-5 bottom-2 z-(--z-raised) flex flex-nowrap items-center gap-1-75 py-1 px-2 rounded-md bg-surface-glass-92 border border-border text-2xs-rem text-muted whitespace-nowrap max-w-(--size-map-legend-max-w) overflow-x-auto scrollbar-none',
  vizSvgMap: 'viz-svg-map block w-full aspect-world-map max-h-(--size-map-max-h) h-auto cursor-grab select-none touch-none is-panning:cursor-grabbing',
  mapOcean: 'map-ocean fill-map-ocean stroke-border stroke-1',
  mapCountry: 'map-country cursor-pointer transition-all duration-(--duration-fast) ease-standard',
  mapMicro: 'map-micro cursor-pointer transition-all duration-(--duration-fast) ease-standard hover:brightness-114 focus-visible:brightness-114 focus-visible:outline-none',
  mapAlertMarker: 'map-alert-marker cursor-pointer',
  worldPassportStrip: 'world-passport-strip flex flex-wrap items-center gap-x-3-5 gap-y-1-5 py-2-25 px-3 rounded-md bg-surface-2 border border-border text-sm-tight',
  worldPassportStripTitle: 'world-passport-strip-title font-bold text-accent',
  worldPassportItem: 'world-passport-item inline-flex items-center gap-1-25 flex-wrap',
  worldTableFilters: 'world-table-filters flex flex-wrap items-center justify-between gap-2 mb-2-5',
  svgLegendRow: 'svg-legend-row flex flex-wrap gap-2-5 text-sm-tight text-muted mt-1',
  legItem: 'leg-item inline-flex items-center gap-1-25',
  legDot: 'leg-dot inline-block w-(--size-dot-leg) h-(--size-dot-leg) rounded-full shrink-0',
  waterfallList: 'waterfall-list flex flex-col gap-2-25',
  wfRow: 'wf-row grid grid-cols-(--grid-cols-wf) items-center gap-2-5',
  wfLbl: 'wf-lbl text-body-md text-muted font-medium wrap-anywhere',
  wfTrack: 'wf-track h-(--size-wf-track) bg-surface-2 rounded-sm overflow-hidden border-0 relative',
  wfBar: 'wf-bar h-full rounded-2sm',
  wfVal: 'wf-val font-mono text-body-md font-semibold text-right whitespace-nowrap',
  donutLayout: 'donut-layout flex flex-wrap gap-x-4 gap-y-3 items-center',
  donutSvgBox: 'donut-svg-box flex-none basis-(--size-donut-box) w-(--size-donut-box) max-w-full mx-auto',
  donutSvg: 'donut-svg block w-full h-auto',
  donutLegend: 'donut-legend grow shrink basis-(--size-donut-leg-basis) flex flex-col gap-0-5 min-w-0',
  donutLegRow: 'donut-leg-row grid grid-cols-(--grid-cols-donut-leg) items-center gap-2 py-1-25 px-0 border-b border-border last:border-b-0 text-body-sm',
  donutLegLbl: 'donut-leg-lbl overflow-hidden text-ellipsis whitespace-nowrap min-w-0',
  donutZeroFootnote: 'donut-zero-footnote mt-2 text-label-xs text-muted',
  sankeyWrap: 'sankey-wrap w-full overflow-x-auto py-1-5 px-0',
  sankeySvg: 'sankey-svg block w-full h-auto min-w-0',
  sankeyNodeLbl: 'sankey-node-lbl text-xs-svg font-semibold fill-text',
  sankeyNodeVal: 'sankey-node-val text-2xs font-mono tabular-nums fill-muted',
  ftreeWrap: 'ftree-wrap flex flex-col gap-3 bg-surface-2 rounded-lg-sm p-3-5',
  ftreeToolbar: 'ftree-toolbar flex items-center justify-between gap-2 mb-2 flex-wrap',
  ftreeViewport: 'ftree-viewport w-full overflow-auto max-h-(--size-ftree-max-h) bg-surface-2 border border-border rounded-md p-3 select-none cursor-grab is-panning:cursor-grabbing',
  ftreeSvg: 'ftree-svg block mx-auto max-w-none select-none',
  ftreeSvgNode: 'ftree-svg-node cursor-pointer',
  ftreeBandBg: 'ftree-band-bg fill-surface stroke-border stroke-1',
  ftreeBandHdr: 'ftree-band-hdr pointer-events-none',
  ftreeGenLbl: 'ftree-gen-lbl fill-muted text-2xs font-bold tracking-wider',
  ftreeMarriageLine: 'ftree-marriage-line',
  ftreeBranchLine: 'ftree-branch-line',
  ftreeExLine: 'ftree-ex-line opacity-78',

  /* --- Launch Studio --- */
  launchStudioBody: 'launch-studio-body gap-3-5',
  launchMainCol: 'launch-main-col flex flex-col gap-3-5 min-w-0',
  launchModeTabs: 'launch-mode-tabs flex flex-wrap gap-1-5',
  launchCard: 'launch-card bg-surface-2 border border-border rounded-lg-sm py-3 px-3-5 flex flex-col gap-2',
  launchWeeklyStrip: 'launch-weekly-strip mt-1',
  launchCodeField: 'launch-code-field grow shrink basis-(--size-launch-code-basis) min-w-(--size-launch-code-min)',
  launchSeedField: 'launch-seed-field w-(--size-launch-seed-w)',
  launchSearchRow: 'launch-search-row items-center gap-2-5',
  launchRegionGrid: 'launch-region-grid grid grid-cols-(--grid-cols-launch-region) gap-2-5',
  launchRegionCard: 'launch-region-card text-left bg-surface text-text border border-border rounded-md-plus py-3 px-3-5 cursor-pointer is-selected:border-2 is-selected:border-accent is-selected:py-2-75 is-selected:px-3-25 is-selected:bg-selected-bg is-selected:text-selected-fg',
  launchScenarioCard: 'launch-scenario-card text-left bg-surface text-text border border-border rounded-md-plus py-3 px-3-5 cursor-pointer is-selected:border-2 is-selected:border-accent is-selected:py-2-75 is-selected:px-3-25 is-selected:bg-selected-bg is-selected:text-selected-fg',
  launchScenarioList: 'launch-scenario-list flex flex-col gap-2-5 max-h-(--size-launch-scenario-max-h) overflow-y-auto scrollbar-stable pt-1 pr-3 pb-1-5 pl-0-5',
  launchTableScroll: 'launch-table-scroll max-h-(--size-launch-table-max-h) overflow-auto scrollbar-stable border border-border rounded-md bg-surface',
  launchControlsGrid: 'launch-controls-grid grid grid-cols-(--grid-cols-launch-ctrl) gap-x-3-5 gap-y-2-5 mt-2-5',
  studioPreviewBar: 'studio-preview-bar flex items-start gap-3-5 py-3-5 px-4 bg-surface-2 border border-border rounded-lg-sm',
  studioPortraitBox: 'studio-portrait-box w-(--size-portrait-studio) h-(--size-portrait-studio) flex-none basis-(--size-portrait-studio) rounded-full overflow-hidden bg-surface border border-border flex items-center justify-center',
  studioPreviewMeta: 'studio-preview-meta flex-auto min-w-0 flex flex-col gap-2',
  studioPreviewHead: 'studio-preview-head flex flex-wrap items-center justify-between gap-2',
  studioActionGrid: 'studio-action-grid flex flex-col gap-2-5 mt-0-5',
  studioPresetRow: 'studio-preset-row flex-wrap gap-2',
  studioPresetSelect: 'studio-preset-select grow shrink basis-(--size-preset-select-basis) min-w-(--size-preset-select-min)',
  studioPresetInput: 'studio-preset-input grow shrink basis-(--size-preset-input-basis) min-w-(--size-preset-input-min)',
  studioNameGrid: 'studio-name-grid grid grid-cols-2 gap-x-4 gap-y-2-5',
  studioInputDice: 'studio-input-dice flex gap-1-5 items-center',
  studioAttrsBox: 'studio-attrs-box mt-2 py-2-5 px-3 bg-surface-2 border border-border rounded-lg-sm flex flex-col gap-2',
  studioModeSelect: 'studio-mode-select min-w-(--size-studio-mode-min)',
  studioSlidersGrid: 'studio-sliders-grid grid grid-cols-(--grid-cols-studio-slider) gap-2',

  /* --- Tutorial, Trophy, Typology, Village & Rhythm --- */
  tutorialOverlay: 'tutorial-overlay fixed right-5 bottom-11 z-(--z-tutorial) max-w-(--overlay-tutorial-max-w)',
  tutorialCard: 'tutorial-card bg-surface text-text border border-accent rounded-lg py-3-5 px-4 shadow-modal',
  tutorialCardHead: 'tutorial-card-head flex items-center gap-2 justify-between mb-2 flex-wrap',
  tutorialCardBody: 'tutorial-card-body mt-0 mb-3 text-body-lg leading-tut',
  tutorialCardActions: 'tutorial-card-actions flex justify-end gap-2',
  tutorialHighlight: 'tutorial-highlight outline-2 outline-accent outline-offset-(--spacing-0-5)',
  coachingTip: 'coaching-tip fixed left-1/2 bottom-10-5 -translate-x-1/2 z-(--z-popover) flex items-center justify-between gap-2-5 max-w-(--overlay-coaching-max-w) py-2 px-3-5 bg-surface border border-border-control border-l-3 border-l-accent rounded-md shadow-modal text-body-compact text-text',
  trophyGrid: 'trophy-grid grid grid-cols-(--grid-cols-trophy) gap-2-5 mt-2 items-stretch',
  trophyCard: 'trophy-card border border-border rounded-md-plus py-2-25 px-2-75 bg-surface-2 is-unlocked:border-positive-border is-unlocked:bg-positive-bg',
  achRingCard: 'ach-ring-card flex items-start gap-2-5 h-full',
  achRingSvg: 'ach-ring-svg flex-none basis-(--size-ach-ring)',
  achRingCopy: 'ach-ring-copy flex flex-col gap-1-25 min-w-0 flex-auto h-full',
  achRingFoot: 'ach-ring-foot mt-auto pt-1 flex items-center justify-between gap-1-5',
  typologyLayout: 'typology-layout grid grid-cols-(--grid-cols-typology) gap-3-5 items-start mt-2',
  emblemBox: 'emblem-box flex flex-col items-center gap-1',
  emblem24: 'emblem-24 w-(--size-emblem-sm) h-(--size-emblem-sm) inline-flex shrink-0 align-middle mr-1',
  typologyAxesCol: 'typology-axes-col flex flex-col gap-2 min-w-0',
  axisBarBlock: 'axis-bar-block flex flex-col gap-0-75',
  axisTrack: 'axis-track relative h-(--size-axis-track) rounded-full bg-surface-3 overflow-visible',
  axisCenter: 'axis-center absolute left-1/2 top-(--spacing-neg-0-25) bottom-(--spacing-neg-0-25) w-(--size-axis-center) bg-muted-2 opacity-60',
  axisDot: 'axis-dot absolute top-1/2 w-(--size-dot-axis) h-(--size-dot-axis) rounded-full bg-accent -translate-1/2 border-(length:--border-width-thick) border-surface',
  btPairsList: 'bt-pairs-list flex flex-col gap-2 mt-2-5',
  btPairRow: 'bt-pair-row p-2-5 border border-border rounded-md-plus bg-surface-2 flex flex-col gap-1-5',
  btPairBtns: 'bt-pair-btns grid grid-cols-2 gap-2',
  btOpt: 'bt-opt flex items-start gap-1-5 text-body-md cursor-pointer',
  villageDioramaWrap: 'village-diorama-wrap flex flex-col gap-2',
  villageSvg: 'village-svg w-full h-auto block rounded-lg-sm',
  villagePlot: 'village-plot cursor-pointer',
  moodletStrip: 'moodlet-strip flex flex-wrap gap-1 mt-0-5',
  rhythm40Strip: 'rhythm-40-strip grid grid-cols-(--grid-cols-rhythm-40) gap-0-75 pt-1-5 pb-1',
  rhythmCell: 'rhythm-cell h-(--size-rhythm-cell) rounded-3xs',
  rhythmCellEmpty: 'rhythm-cell rhythm-cell-empty h-(--size-rhythm-cell) rounded-3xs bg-surface-3',
  rhythmGrid: 'rhythm-grid grid grid-cols-2 gap-x-3-5 gap-y-2 mt-2',
  rhythmRow: 'rhythm-row grid grid-cols-(--grid-cols-rhythm-row) items-center gap-2',

  /* --- Main Menu & Save Cards --- */
  mainMenuOverlay: 'main-menu-overlay fixed inset-0 z-(--z-drawer) bg-canvas flex items-center justify-center p-5 overflow-y-auto',
  mainMenuShell: 'main-menu-shell w-(--overlay-main-menu-w) min-h-(--overlay-main-menu-min-h) max-h-(--overlay-main-menu-max-h) bg-surface border border-border rounded-xl shadow-modal grid grid-cols-(--grid-cols-main-menu) overflow-hidden',
  mainMenuLeft: 'main-menu-left py-6-5 px-7 flex flex-col justify-between gap-4-5 border-r border-border overflow-y-auto scrollbar-stable',
  mainMenuTopStack: 'main-menu-top-stack flex flex-col gap-4',
  mainMenuBrand: 'main-menu-brand flex flex-col gap-1',
  mainMenuWordmark: 'main-menu-wordmark font-serif text-display-xl font-semibold tracking-tight-2 leading-tight-ui m-0 text-text',
  mainMenuContinueCard: 'main-menu-continue-card bg-surface border border-border rounded-lg py-3-5 px-4 shadow-card flex flex-col gap-3',
  mainMenuResumeMeta: 'main-menu-resume-meta flex flex-col gap-1',
  mainMenuResumeName: 'main-menu-resume-name font-serif text-display-sm font-semibold text-text leading-btn',
  mainMenuContinueBtn: 'main-menu-continue-btn w-full min-h-(--size-continue-btn-h)',
  mainMenuRight: 'main-menu-right py-6 px-6-5 bg-surface-2 flex flex-col gap-3-5 overflow-y-auto scrollbar-stable',
  mainMenuShowcaseGrid: 'main-menu-showcase-grid grid grid-cols-2 gap-3',
  mainMenuShowcaseCard: 'main-menu-showcase-card justify-between py-3 px-3-5',
  mainMenuSerifTitle: 'main-menu-serif-title font-serif text-title-md font-semibold text-text leading-wrap',
  mainMenuLegacyRow: 'main-menu-legacy-row py-1 px-0 border-b border-border last:border-b-0',
  mainMenuSavesCard: 'main-menu-saves-card flex-auto py-3-5 px-4',
  mainMenuSaveCopy: 'main-menu-save-copy flex flex-col gap-0-5 min-w-0 flex-auto',
  mainMenuNav: 'main-menu-nav flex flex-col gap-1',
  mainMenuNavBtn: 'main-menu-nav-btn flex items-center gap-2-75 w-full py-2-25 px-3 border border-transparent rounded-md bg-transparent text-text text-body-lg font-medium text-left cursor-pointer transition-colors duration-(--duration-fast) ease-standard hover:bg-surface-2 hover:border-border',
  mainMenuNavCopy: 'main-menu-nav-copy flex flex-col gap-px min-w-0',
  mainMenuFoot: 'main-menu-foot pt-3 border-t border-border flex items-center justify-between gap-2',
  saveloadControls: 'saveload-controls py-2-5 px-4-5 bg-surface-2 border-b border-border flex flex-col gap-2 flex-none',
  saveCard: 'save-card bg-surface border border-border rounded-lg py-2-75 px-3-25 flex flex-col gap-1-5 is-active:border-accent is-active:bg-selected-bg',
  saveCardGrid: 'save-card-grid flex flex-col gap-2-25',

  /* --- Semantic Utility Aliases --- */
  uPointer: 'u-pointer cursor-pointer',
  uCenter: 'u-center text-center',
  uMw96: 'u-mw-96 max-w-(--size-mw-96)',
  uMw180: 'u-mw-180 max-w-(--size-mw-180)',
  uMw340: 'u-mw-340 max-w-(--size-mw-340)',
  uFlexBetween: 'u-flex-between justify-between items-center',
  uDotMr: 'u-dot-mr mr-1-25',
} as const;

export type TWKey = keyof typeof TW;

/* --- Typed Variant Builders --- */

export type BtnVariant = 'secondary' | 'primary' | 'ghost' | 'danger' | 'icon' | 'save-cta';

export interface BtnClassOptions {
  variant?: BtnVariant;
  compact?: boolean;
  card?: boolean;
  locked?: boolean;
  activeToggle?: boolean;
  loading?: boolean;
  extra?: string;
}

const BTN_BASE =
  'cmd-btn relative inline-flex items-center justify-center gap-1-25 max-w-full rounded-md border leading-btn font-medium cursor-pointer whitespace-nowrap shrink-0 transition-colors duration-(--duration-fast) ease-standard disabled:opacity-54 disabled:cursor-not-allowed is-toggled:border-accent is-toggled:bg-selected-bg is-toggled:text-selected-fg is-toggled:font-semibold';

const BTN_SIZE_DEFAULT = 'min-h-(--size-btn-h) py-1 px-2-5 text-body-md';

const BTN_VARIANT_MAP: Readonly<Record<BtnVariant, string>> = {
  secondary:
    'bg-surface text-text border-border-control not-disabled:hover:border-accent not-disabled:hover:bg-selected-bg not-disabled:hover:text-selected-fg',
  primary:
    'cmd-primary bg-brand-bg text-brand-fg border-brand-bg font-semibold not-disabled:hover:bg-accent-hover not-disabled:hover:border-accent-hover not-disabled:hover:text-brand-fg',
  ghost:
    'cmd-ghost bg-transparent text-muted border-transparent not-disabled:hover:text-text not-disabled:hover:border-transparent not-disabled:hover:bg-surface-2',
  danger:
    'cmd-danger bg-negative-bg text-negative border-negative-border font-semibold not-disabled:hover:bg-critical-bg not-disabled:hover:text-critical-fg not-disabled:hover:border-critical-bg',
  icon:
    'icon-only py-1 px-1-5 min-w-(--size-btn-icon) bg-transparent border-transparent text-muted not-disabled:hover:bg-surface-2 not-disabled:hover:border-transparent not-disabled:hover:text-text',
  'save-cta':
    'cmd-save-cta bg-surface text-text border-border-control font-medium not-disabled:hover:border-accent not-disabled:hover:bg-selected-bg not-disabled:hover:text-selected-fg is-saved:bg-positive is-saved:border-positive is-saved:text-brand-fg',
};

export function btnClass(opts: BtnClassOptions = {}): string {
  const variant: BtnVariant = opts.variant ?? 'secondary';
  const hasCustomSize = Boolean(opts.compact || opts.card || variant === 'icon' || (opts.extra && opts.extra.includes('map-reg-btn')));
  return cx(
    BTN_BASE,
    !hasCustomSize && BTN_SIZE_DEFAULT,
    BTN_VARIANT_MAP[variant],
    opts.compact && 'cmd-compact min-h-(--size-btn-compact-h) py-0-75 px-2 text-sm-tight',
    opts.card && 'min-h-(--size-btn-card-h) py-1 px-2-5 text-body-compact leading-btn-card overflow-hidden text-ellipsis',
    opts.locked && 'cmd-locked overflow-hidden text-ellipsis',
    opts.activeToggle && 'active-toggle border-accent bg-selected-bg text-selected-fg font-semibold',
    opts.loading && 'is-loading pointer-events-none opacity-85',
    opts.extra,
  );
}

export type PillTone = '' | 'neutral' | 'pos' | 'neg' | 'warn' | 'accent' | 'crit' | 'subtle';

export interface PillClassOptions {
  tone?: PillTone;
  trunc?: boolean;
  wrap?: boolean;
  kind?: 'pill' | 'badge';
  extra?: string;
}

const PILL_BASE =
  'inline-flex items-center gap-1 py-0-5 px-2 rounded-full text-label-xs font-semibold border whitespace-nowrap shrink-0';

const PILL_TONE_MAP: Readonly<Record<PillTone, string>> = {
  '': 'border-border bg-surface-2 text-muted',
  neutral: 'border-border bg-surface-2 text-muted',
  pos: 'pos bg-positive-bg border-positive-border text-positive',
  neg: 'neg bg-negative-bg border-negative-border text-negative',
  warn: 'warn bg-warning-bg border-warning-border text-warning',
  accent: 'pill-accent bg-selected-bg border-accent-border-soft text-selected-fg',
  crit: 'pill-crit bg-negative-bg text-negative border-negative-border font-semibold',
  subtle: 'pill-subtle bg-surface-2 border-transparent text-muted font-medium',
};

export function pillClass(opts: PillClassOptions = {}): string {
  const kind = opts.kind === 'badge' ? 'badge' : 'pill';
  const tone: PillTone = opts.tone ?? '';
  return cx(
    kind,
    PILL_BASE,
    PILL_TONE_MAP[tone],
    opts.trunc && 'pill-trunc max-w-full min-w-0 overflow-hidden text-ellipsis whitespace-nowrap',
    opts.wrap && 'pill-wrap rounded-md whitespace-normal wrap-break-word hyphens-auto leading-wrap shrink',
    opts.extra,
  );
}

export type ChronSentiment = 'positive' | 'negative' | 'warning' | 'neutral';
export type ChronImportance = 'routine' | 'notable' | 'milestone';

export interface ChronRowClassOptions {
  isNote?: boolean;
  extra?: string;
}

const CHRON_ROW_BASE =
  'chron-row flex items-start justify-between gap-3 rounded-lg border shadow-card text-body-lg';

const CHRON_IMP_MAP: Readonly<Record<ChronImportance, string>> = {
  routine: 'chron-imp-routine border-l-2 py-2 px-3',
  notable: 'chron-imp-notable border-l-3 py-2-5 px-3-25',
  milestone: 'chron-imp-milestone border-l-4 py-3 px-3-5 font-medium',
};

const CHRON_CELL_MAP: Readonly<Record<ChronSentiment, Readonly<Record<ChronImportance, string>>>> = {
  positive: {
    routine: 'chron-sent-positive bg-surface border-border border-l-positive',
    notable: 'chron-sent-positive bg-surface border-border border-l-positive',
    milestone: 'chron-sent-positive bg-positive-bg border-positive-border border-l-positive',
  },
  negative: {
    routine: 'chron-sent-negative bg-surface border-border border-l-negative',
    notable: 'chron-sent-negative bg-surface border-border border-l-negative',
    milestone: 'chron-sent-negative bg-negative-bg border-negative-border border-l-negative',
  },
  warning: {
    routine: 'chron-sent-warning bg-surface border-border border-l-warning',
    notable: 'chron-sent-warning bg-surface border-border border-l-warning',
    milestone: 'chron-sent-warning bg-warning-bg border-warning-border border-l-warning',
  },
  neutral: {
    routine: 'chron-sent-neutral bg-surface border-border border-l-border-control',
    notable: 'chron-sent-neutral bg-surface border-border border-l-accent',
    milestone: 'chron-sent-neutral bg-selected-bg border-accent border-l-accent',
  },
};

export function chronRowClass(
  sentiment: ChronSentiment = 'neutral',
  importance: ChronImportance = 'routine',
  opts: ChronRowClassOptions = {},
): string {
  return cx(
    CHRON_ROW_BASE,
    CHRON_IMP_MAP[importance],
    CHRON_CELL_MAP[sentiment][importance],
    opts.isNote && 'chron-row-note border-l-3 border-l-accent',
    opts.extra,
  );
}

export type BarFillTone = 'healthy' | 'secondary' | 'caution' | 'critical' | 'accent';

const BAR_FILL_MAP: Readonly<Record<BarFillTone, string>> = {
  healthy: 'bar-fill healthy h-full rounded-full bg-positive',
  secondary: 'bar-fill secondary h-full rounded-full bg-stress-calm',
  caution: 'bar-fill caution h-full rounded-full bg-stress-warn',
  critical: 'bar-fill critical h-full rounded-full bg-stress-crit',
  accent: 'bar-fill accent h-full rounded-full bg-accent',
};

export function barFillClass(tone: BarFillTone = 'accent', extra?: string): string {
  return cx(BAR_FILL_MAP[tone], extra);
}

export type ToastChipKind = 'info' | 'error' | 'milestone';

const TOAST_BASE =
  'toast-chip pointer-events-auto flex items-center justify-between gap-2-5 py-2-25 px-3 rounded-md-plus border border-border-control border-l-3 bg-surface text-text shadow-modal text-body-toast';

const TOAST_KIND_MAP: Readonly<Record<ToastChipKind, string>> = {
  info: 'border-l-accent',
  error: 'toast-err border-l-negative',
  milestone: 'toast-milestone border-l-positive',
};

export function toastChipClass(kind: ToastChipKind = 'info', extra?: string): string {
  return cx(TOAST_BASE, TOAST_KIND_MAP[kind], extra);
}

export type NotifSeverity = 'info' | 'error' | 'warning' | 'milestone' | 'opportunity';

export interface NotifItemClassOptions {
  severity?: NotifSeverity;
  unread?: boolean;
  extra?: string;
}

const NOTIF_BASE =
  'notif-item py-2 px-2-5 border border-border border-l-3 rounded-md flex flex-col gap-0-75';

const NOTIF_SEV_MAP: Readonly<Record<NotifSeverity, string>> = {
  info: 'bg-surface-2 border-l-accent',
  error: 'sev-error bg-negative-bg border-l-negative',
  warning: 'sev-warning bg-warning-bg border-l-warning',
  milestone: 'sev-milestone bg-positive-bg border-l-positive',
  opportunity: 'sev-opportunity bg-surface border-l-accent',
};

export function notifItemClass(opts: NotifItemClassOptions = {}): string {
  const severity: NotifSeverity = opts.severity ?? 'info';
  return cx(
    NOTIF_BASE,
    NOTIF_SEV_MAP[severity],
    opts.unread && 'unread bg-surface border-accent-border-unread border-l-accent',
    opts.extra,
  );
}

export type CalloutTone = 'neutral' | 'positive' | 'negative' | 'warning' | 'accent';

const CALLOUT_BASE = 'rounded-md border py-2-5 px-3 flex flex-col gap-1-5 text-body-sm';

const CALLOUT_TONE_MAP: Readonly<Record<CalloutTone, string>> = {
  neutral: 'bg-surface-2 border-border text-text',
  positive: 'bg-positive-bg border-positive-border text-positive',
  negative: 'bg-negative-bg border-negative-border text-negative',
  warning: 'bg-warning-bg border-warning-border text-warning',
  accent: 'bg-selected-bg border-accent-border-card text-selected-fg',
};

export function calloutClass(tone: CalloutTone = 'neutral', extra?: string): string {
  return cx(CALLOUT_BASE, CALLOUT_TONE_MAP[tone], extra);
}

export type ModalSizePreset =
  | 'standard'
  | 'narrow'
  | 'settings'
  | 'vitals'
  | 'actions'
  | 'saveload'
  | 'launch'
  | 'death'
  | 'interrupt';

const MODAL_SIZE_MAP: Readonly<Record<ModalSizePreset, string>> = {
  standard: 'w-(--modal-w-standard)',
  narrow: 'modal-narrow w-(--modal-w-narrow)',
  settings: 'settings-dialog w-(--modal-w-settings) h-(--modal-h-settings)',
  vitals: 'vitals-dialog w-(--modal-w-standard) h-(--modal-h-vitals)',
  actions: 'actions-dialog w-(--modal-w-actions) h-(--modal-h-actions)',
  saveload: 'saveload-dialog w-(--modal-w-standard) h-(--modal-h-saveload)',
  launch: 'launch-dialog w-(--modal-w-launch) h-(--modal-h-launch)',
  death: 'death-dialog w-(--modal-w-standard)',
  interrupt: 'interrupt-dialog w-(--modal-w-interrupt) min-h-(--modal-interrupt-min-h)',
};

export function modalSizeClass(preset: ModalSizePreset = 'standard', extra?: string): string {
  return cx(TW.modalDialog, MODAL_SIZE_MAP[preset], extra);
}
