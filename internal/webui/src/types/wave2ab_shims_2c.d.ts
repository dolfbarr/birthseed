/* Temporary Wave 2C ambient module shims for parallel Waves 2A & 2B (render_*.ts & panels/*.ts).
 * Coordinator deletes this file when merging Waves 2A + 2B + 2C. */

declare module '*/render_hud.js' {
  export function renderHUDAndDossier(
    ov: Partial<import('./app.js').OverviewDTO>,
    pf: Partial<import('./app.js').PortfolioDTO>,
  ): void;
  export function renderTrajectorySVG(): void;
  export function renderMiniMarkets(markets: readonly import('./app.js').MarketRowDTO[]): void;
  export function renderRegimeBanner(
    bundle: import('./app.js').WorkstationBundle,
    onNavigate: (route: string) => void,
  ): void;
  export function renderVitals(
    vs: Partial<import('../../../../sdk/ts/birthseed-wire.d.ts').VitalStatusDTO>,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onOpenInspector: (tab: string) => void,
  ): void;
  export function renderVitalsModal(
    vs: Partial<import('../../../../sdk/ts/birthseed-wire.d.ts').VitalStatusDTO>,
    ov: Partial<import('./app.js').OverviewDTO>,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
  ): void;
}

declare module '*/render_panels.js' {
  export interface NotificationDrawerHandlers {
    onOppAction?: ((act: string, oppId: string) => unknown) | null;
    onReopenDecision?: (() => unknown) | null;
  }

  export interface ActiveProcessesHandlers {
    onJump?: (route: string) => void;
    onCancel?: (proc: import('./app.js').ActiveProcessDTO) => unknown;
  }

  export interface MainMenuOptions {
    weekly?: Record<string, unknown> | null;
    hof?: unknown[];
    onStartWeekly?: () => Promise<void> | void;
    onLoadTimeline?: (id: string) => Promise<void> | void;
  }

  export interface SaveLoadHandlers {
    onLoad?: (id: string) => Promise<void> | void;
    onFork?: () => Promise<void> | void;
    onRename?: (id: string) => Promise<void> | void;
    onDelete?: (id: string) => Promise<void> | void;
  }

  export function renderKinship(
    contacts: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').SocialContactDTO[],
    copy: import('../state.js').UICopyDict,
    onOpenPersonDossier: (personId: number | string) => unknown,
  ): void;
  export function renderTimelines(
    timelines: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineMetaDTO[],
    onLoad: (id: string) => unknown,
  ): void;
  export function renderTimelineDiff(
    diff: import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineDiffWireDTO | Record<string, unknown>,
  ): void;
  export function setNotificationHandlers(handlers?: NotificationDrawerHandlers): void;
  export function renderOpportunities(
    opps: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').OpportunityDTO[],
    copy: import('../state.js').UICopyDict,
    onOppAction: (act: string, oppId: string) => unknown,
  ): void;
  export function renderScenarioOptions(
    scenarios: readonly import('./app.js').ScenarioRowDTO[],
  ): void;
  export function renderDynamicSettingsOptions(): void;
  export function renderShortcutsHelpModal(): void;
  export function renderStructuredPreview(
    prev: import('./app.js').ActionPreviewLike | null | undefined,
  ): void;
  export function renderCommandCatalog(
    filter: string,
    onSelect: () => unknown,
    onQuickRun?: ((...args: unknown[]) => unknown) | null,
  ): void;
  export function renderMainMenu(
    timelines: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineMetaDTO[],
    bundle: import('./app.js').WorkstationBundle | null,
    opts?: MainMenuOptions,
  ): void;
  export function renderSaveLoadModal(
    timelines: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineMetaDTO[],
    activeId: string,
    handlers?: SaveLoadHandlers,
  ): void;
  export function renderActiveProcesses(
    processes: readonly import('./app.js').ActiveProcessDTO[],
    handlers?: ActiveProcessesHandlers,
  ): void;
  export function renderNotificationsDrawer(
    notifications: readonly import('./app.js').NotificationEntry[],
    filter?: string,
    opts?: NotificationDrawerHandlers,
  ): void;
}

declare module '*/render_money.js' {
  export function openFIRECalculatorModal(fireData?: unknown): Promise<void>;
}

declare module '*/render_capital.js' {
  export function renderCapitalPanel(
    subOrEl: HTMLElement | string,
    dataOrSub: unknown,
    onApplyOrData?: unknown,
    maybeOnApply?: unknown,
  ): void;
}

declare module '*/render_power.js' {
  export function openElectionBallotModal(
    parties: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
  ): void;
  export function renderPowerPanel(
    subOrEl: HTMLElement | string,
    dataOrSub: unknown,
    onApplyOrData?: unknown,
    extraOrOnApply?: unknown,
    maybeExtra?: unknown,
  ): void;
}

declare module '*/render_launch.js' {
  export function renderStudioPreview(
    poolInfo: import('./app.js').NamePoolResponseDTO | null,
  ): void;
  export function renderStudioAttributeSummary(): void;
  export function renderStudioPresetsSelect(
    presets: readonly import('./app.js').CharacterPresetDTO[],
  ): void;
  export function renderLaunchModal(
    catalog: import('./app.js').LaunchCatalogData | null,
    packsInfo: Record<string, unknown> | null,
    weekly: Record<string, unknown> | null,
    timelines: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineMetaDTO[],
    handlers: import('./actions.js').LaunchModalHandlers,
  ): void;
  export function renderPackManagerCard(
    packsInfo: Record<string, unknown> | null,
    handlers: import('./actions.js').LaunchModalHandlers,
  ): void;
}

declare module '*/render_tools.js' {
  export function renderReplayVerifyReport(rep: Record<string, unknown> | null): void;
  export function renderLicensesModalText(res: unknown): void;
}

declare module '*/render_viz.js' {
  export function buildPrintableLifeAlbumHTML(album: unknown, lang?: string): string;
}

declare module '*/render_center.js' {
  export function renderInterrupts(
    intrs: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').InterruptDTO[],
    onResolve: (intrId: string, choiceId: string) => unknown,
    onForkHere: (name?: string) => unknown,
  ): void;
  export function renderBook(): void;
  export function renderChronicle(
    entries: readonly import('./app.js').ChronicleEntryWireDTO[],
  ): void;
  export function renderStoryGroup(
    timelines: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').TimelineMetaDTO[],
    worldNews: unknown,
  ): void;
  export function openEducationEnrollModal(
    eduData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onRefreshEducation: (nextDraft?: Record<string, unknown>) => unknown,
  ): void;
  export function openPropertyBuyModal(
    housingMeta: unknown,
    pqData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onRefreshPropertyQuote: (nextDraft?: Record<string, unknown>) => unknown,
  ): void;
  export function renderLifeGroup(
    sub: string,
    views: Record<string, unknown>,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onOpenActions: (cmdType?: string) => unknown,
    extraHandlers?: Record<string, unknown>,
  ): void;
  export function openRelocateCountryModal(
    country: import('./app.js').WorldCountryRowDTO,
    mobData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
  ): void;
  export function openCityCompareModal(
    country: import('./app.js').WorldCountryRowDTO,
    compareData: unknown,
    onOpenRelocate: () => unknown,
  ): void;
  export function openTripModal(
    country: import('./app.js').WorldCountryRowDTO,
    travelData: unknown,
    isOwnCountry: boolean,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
  ): void;
  export function openLanguageCourseModal(
    country: import('./app.js').WorldCountryRowDTO,
    mobData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
  ): void;
  export function renderMoneyGroup(
    sub: string,
    pf: Partial<import('./app.js').PortfolioDTO>,
    markets: readonly import('./app.js').MarketRowDTO[],
    views: Record<string, unknown>,
    onSelectTrade: (m: import('./app.js').MarketRowDTO) => unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onOpenActions: (cmdType?: string) => unknown,
    extraHandlers?: Record<string, unknown>,
  ): void;
  export function renderWorldGroup(
    sub: string,
    countries: readonly import('./app.js').WorldCountryRowDTO[],
    views: Record<string, unknown>,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onSelectMapISO: (iso: string) => unknown,
    onOpenActions: (cmdType?: string) => unknown,
  ): void;
  export function renderPeopleGroup(
    sub: string,
    contacts: readonly import('../../../../sdk/ts/birthseed-wire.d.ts').SocialContactDTO[],
    views: Record<string, unknown>,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    extraHandlers?: Record<string, unknown>,
  ): void;
  export function renderDeathModal(
    summary: unknown,
    reflection: unknown,
    onHeir: (heirId: string | number, petCustody?: string) => Promise<boolean>,
    onNewLife: () => void,
    onEvolvedWorld: () => Promise<boolean>,
  ): void;
}

declare module '*/render_profile.js' {
  export function renderProfileIdentityView(
    wrap: HTMLElement | null,
    idData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    onOpenActions: (cmdType?: string) => unknown,
    extra?: Record<string, unknown>,
  ): void;
  export function openFamilyPlanningModal(
    fpmOrData?: unknown,
    partnerOrHasPartner?: boolean,
    onApply?: ((type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown) | null,
    lang?: string,
  ): void;
  export function renderPersonDossierModal(
    detailData: unknown,
    onApply: (type: string, payload?: Record<string, unknown>, opts?: Record<string, unknown>) => unknown,
    extra?: Record<string, unknown>,
  ): void;
}
