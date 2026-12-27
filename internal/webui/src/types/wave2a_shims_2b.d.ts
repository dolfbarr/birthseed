/* Temporary Wave 4.4-2B shims for Wave 4.4-2A sibling renderers (deleted upon Wave 2A+2B merge). */

declare module '*/render_viz.js' {
  export function buildShareableLifeCardSVG(
    summary: unknown,
    ov: unknown,
    lang?: string,
  ): string;
  export function buildTypologyEmblemSVG(
    axes: unknown,
    aspiredAxes?: unknown,
    darkMode?: boolean,
  ): string;
  export function buildFamilyTreeHTML(treeData: unknown): string;
  export function buildGompertzSurvivalSVG(
    survivalView: unknown,
    lang?: string,
  ): string;
  export function buildVillageDioramaSVG(
    plots: unknown,
    opts?: Record<string, unknown>,
  ): string;
  export function buildMyGrainSparklineSVG(
    sparkline: unknown,
    lang?: string,
  ): string;
  export function buildWorldMapSVG(
    countries: unknown,
    overlay?: string,
    selectedISO3?: string,
    migrationOverlay?: unknown,
  ): string;
  export function bindWorldMapInteractions(
    container: HTMLElement | null,
    countries: unknown,
    overlay: string,
    onSelectISO?: (iso: string) => void,
  ): void;
}

declare module '*/render_money.js' {
  type ShimApplyFn = (
    type: string,
    payload: Record<string, unknown>,
    opts?: { silentToast?: boolean },
  ) => Promise<unknown> | unknown;

  export function openFIRECalculatorModal(
    fireData?: Record<string, unknown> | null,
  ): Promise<void>;
  export function renderCashflowAndTaxView(
    wrap: HTMLElement | null,
    cfData: unknown,
    taxData: unknown,
    onApply?: ShimApplyFn | null,
    extra?: Record<string, unknown>,
  ): void;
  export function renderBalanceAndLoansView(
    wrap: HTMLElement | null,
    balData: unknown,
    loansData: unknown,
    onApply?: ShimApplyFn | null,
    onOpenActions?: (() => void) | null,
  ): void;
  export function renderExtendedMarketsSection(
    extData: unknown,
    onApply?: ShimApplyFn | null,
  ): string;
  export function bindExtendedMarketsEvents(
    root: ParentNode | null,
    onApply?: ShimApplyFn | null,
  ): void;
  export function renderFIREPlannerEnhanced(
    meta: Record<string, unknown>,
    items: readonly Record<string, unknown>[],
  ): string;
}

declare module '*/render_capital.js' {
  export function renderCapitalPanel(
    subOrEl: string | HTMLElement | null,
    dataOrSub?: unknown,
    onApplyOrData?: unknown,
    maybeOnApply?: unknown,
  ): void;
}

declare module '*/render_power.js' {
  type ShimApplyFn = (
    type: string,
    payload: Record<string, unknown>,
    opts?: { silentToast?: boolean },
  ) => Promise<unknown> | unknown;

  export function openElectionBallotModal(
    parties: readonly Record<string, unknown>[],
    onApply?: ShimApplyFn | null,
  ): void;
  export function renderPowerPanel(
    subOrEl: string | HTMLElement | null,
    dataOrSub?: unknown,
    onApplyOrData?: unknown,
    extraOrOnApply?: unknown,
    maybeExtra?: unknown,
  ): void;
}
