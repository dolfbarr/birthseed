/* Shared WebUI state, view, transport, and component contract types consuming Go-generated SDK contracts */

import type {
  ActionPreviewDTO,
  ActiveProcessDTO,
  AutopilotMilestonesDTO,
  CharacterPresetDTO,
  ChronicleEntryWireDTO,
  CommandSchemaDTO,
  DeltaLineDTO,
  GenericViewDTO,
  LifeBookDTO,
  LocalizedText,
  MarketRowDTO,
  MoneyDTO,
  NamePoolResponseDTO,
  OddsBreakdownDTO,
  OverviewDTO,
  PortfolioDTO,
  RPCError,
  ScenarioRowDTO,
  TickDeltaDTO,
  WorkstationBundle,
  WorldCountryRowDTO,
} from '../../../../sdk/ts/birthseed-wire.d.ts';
import type {
  DomainErrorCode,
  RPCErrorCode,
} from '../../../../sdk/ts/birthseed-errors.ts';

export type {
  ActionPreviewDTO,
  ActiveProcessDTO,
  AutopilotMilestonesDTO,
  CharacterPresetDTO,
  ChronicleEntryWireDTO,
  CommandSchemaDTO,
  DeltaLineDTO,
  DomainErrorCode,
  GenericViewDTO,
  LifeBookDTO,
  LocalizedText,
  MarketRowDTO,
  MoneyDTO,
  NamePoolResponseDTO,
  OddsBreakdownDTO,
  OverviewDTO,
  PortfolioDTO,
  RPCError,
  RPCErrorCode,
  ScenarioRowDTO,
  TickDeltaDTO,
  WorkstationBundle,
  WorldCountryRowDTO,
};

export type LangCode = 'en' | 'ru';

export type ThemeId =
  | 'auto'
  | 'light'
  | 'obsidian'
  | 'warm-sepia'
  | 'midnight-slate'
  | 'okabe-ito'
  | 'okabe-ito-light'
  | 'high_contrast'
  | 'high_contrast_light';

export type EffectiveThemeId = Exclude<ThemeId, 'auto'>;

export type NativeThemePolarity = 'dark' | 'light';

export interface NotificationEntry {
  id: string;
  tick: number;
  date: string;
  simDate: string;
  category: string;
  severity: string;
  message: string;
  text: string;
  read: boolean;
}

export interface PushNotificationOptions {
  message?: string;
  text?: string;
  severity?: string;
  category?: string;
  date?: string;
  simDate?: string;
  tick?: number;
  toast?: boolean;
}

export interface TrajectoryHistoryPoint {
  tick: number;
  date: string;
  nw: number;
  hp: number;
  st: number;
  income: number;
  expenses: number;
  passive: number;
  debt: number;
}

export interface TrajectoryExtraFields {
  income?: number;
  expenses?: number;
  passive?: number;
  debt?: number;
}

export interface IncomingHistoryPoint {
  tick?: number | string;
  date?: string;
  nw?: number | string;
  hp?: number | string;
  st?: number | string;
  income?: number | string;
  expenses?: number | string;
  passive?: number | string;
  debt?: number | string;
}

export interface PendingRPCEntry {
  resolve: (value: unknown) => void;
  reject: (reason: Error) => void;
  timer: ReturnType<typeof setTimeout>;
}

export interface StructuredRPCError extends Error {
  rawMessage: string;
  code: number;
  data?: unknown;
}

export interface RPCErrorLike {
  code?: number;
  message?: string;
  rawMessage?: string;
  error_key?: string;
  data?: unknown;
}

export interface EduDraft {
  degreeTier: string;
  majorId: string;
  specId: string;
  uniTier: string;
  seatTrack: string;
  paymentMode: string;
  studyMode: string;
  targetISO3: string;
}

export interface PropQuoteDraft {
  cityId: string;
  cityDefId: string;
  propClass: string;
  propTier: string;
  rateType: string;
  termMonths: number;
  useMode: string;
  jointSpouse: boolean;
  distressed: boolean;
}

export interface DirtyTabsState {
  book: boolean;
  markets: boolean;
  world: boolean;
  life: boolean;
  money: boolean;
  people: boolean;
}

export interface LaunchCityCatalogEntry {
  city_id?: string;
  city_name?: string;
  country_iso3?: string;
  country_name?: string;
  city_def_id?: string;
  name?: string;
  median_formal_wage?: MoneyLike | null;
  col_mult?: number;
  [key: string]: unknown;
}

export interface LaunchCatalogData {
  total_countries?: number;
  total_cities?: number;
  regions?: { key?: string; label?: string; country_count?: number; city_count?: number }[];
  cities?: LaunchCityCatalogEntry[];
  scenarios?: ScenarioRowDTO[];
  [key: string]: unknown;
}

export interface WorldCountriesPayload {
  items?: WorldCountryRowDTO[];
}

export interface WebUIState {
  ws: WebSocket | null;
  wsReady: boolean;
  wsReconnectDelay: number;
  wsReconnectTimer: ReturnType<typeof setTimeout> | null;
  nextRpcId: number;
  pending: Map<number, PendingRPCEntry>;
  headSeq: number;
  timelineId: string;
  lang: string;
  languages: string[];
  displayCurrencies: string[];
  localeCatalog: Record<string, string>;
  theme: ThemeId;
  displayCurrency: string;
  displayPriceBasis: string;
  units: string;
  contentFilter: string;
  leaveOutFrightening: boolean;
  pauseAndReflect: boolean;
  hideDecisionCardsAuto: boolean;
  playSpeed: number;
  breakReminderMinutes: number;
  fontScale: number;
  tutorialCompleted: boolean;
  tutorialHintsEnabled: boolean;
  audioEnabled: boolean;
  masterVolume: number;
  musicVolume: number;
  sfxVolume: number;
  settingsTab: string;
  chronSearch: string;
  chronMilestonesOnly: boolean;
  chronLoadingMore: boolean;
  chronExhausted: boolean;
  bookmarkedSeqs: Set<number>;
  hofCompareA: string;
  hofCompareB: string;
  bundle: WorkstationBundle | null;
  fullMarkets: MarketRowDTO[] | null;
  worldCountries: WorldCountryRowDTO[] | WorldCountriesPayload | null;
  book: LifeBookDTO | null;
  memoirVoice: string;
  memoirScope: string;
  chapterIdx: number;
  activeTab: string;
  storySub: string;
  lifeSub: string;
  moneySub: string;
  worldSub: string;
  peopleSub: string;
  socialFilter: string;
  plannerSub: string;
  legacySub: string;
  mapOverlay: string;
  mapSelectedIso: string;
  atlasView: string;
  atlasSearch: string;
  trajRange: number;
  trajHorizon: string;
  cashflowHorizon: string;
  taxDrawerOpen: boolean;
  marketsMode: string;
  credTab: string;
  careerGuideTab: string;
  acqFilter: string;
  achFilter: string;
  politicsCareerOpen: boolean;
  socialSort: string;
  socialSearch: string;
  familyTreeTab: string;
  activeDossierId: number;
  activeDossierData: Record<string, unknown> | null;
  activeCreditModal: Record<string, unknown> | null;
  activeWeddingTargetId: number;
  activeDisputeTargetId: number;
  chronFilter: string;
  launchMode: string;
  launchRegion: string;
  launchCityId: string;
  launchCountryIso3: string;
  launchScenarioId: string;
  launchCatalog: LaunchCatalogData | null;
  studioNamePool: NamePoolResponseDTO | null;
  studioPresets: CharacterPresetDTO[];
  studioRollSeq: number;
  packsInfo: Record<string, unknown> | null;
  weeklySummary: Record<string, unknown> | null;
  domainViews: Record<string, GenericViewDTO | Record<string, unknown>>;
  tradeMarket: MarketRowDTO | null;
  tradeLiq: Record<string, unknown> | null;
  playing: boolean;
  boundaryRunning: boolean;
  resumePlayAfterInterrupt: boolean;
  minimizedInterruptId: string;
  playTimer: ReturnType<typeof setTimeout> | null;
  saveLoadSearch: string;
  saveLoadFilter: string;
  eduDraft: EduDraft;
  propQuoteDraft: PropQuoteDraft;
  propQuoteData: Record<string, unknown> | null;
  autopilotEnabled: boolean;
  autopilotPreset: string;
  autopilotMilestones: AutopilotMilestonesDTO;
  autopilotPaused: boolean;
  autopilotPausedByInterrupt: boolean;
  defaultCadence: string;
  storytellerPreset: string;
  pronounPolicy: string;
  marketsSectorFilter: string;
  marketsSortBy: string;
  globalCityQuery: string;
  globalCityResults: Record<string, unknown>[];
  autoInvestMode: string;
  autoInvestBasis: string;
  autoInvestPct: number;
  autoInvestReserveMonths: number;
  deathShownTick: number;
  commands: CommandSchemaDTO[];
  actionsHubData: Record<string, unknown> | null;
  actionsHubSeq: number;
  actionsHubLang: string;
  actionsHubCategory: string;
  actionsHubShowLocked: boolean;
  selectedCmd: string;
  selectedHubItem: Record<string, unknown> | null;
  chronicleBefore: number;
  historyPts: TrajectoryHistoryPoint[];
  advanceInFlight: boolean;
  refreshPromise: Promise<unknown> | null;
  notifications: NotificationEntry[];
  unreadNotifications: number;
  notifFilter: string;
  seenOppIds: Set<string>;
  mainMenuOpen: boolean;
  mainMenuDismissed: boolean;
  vitalsTab: string;
  prevProcessMap: Map<string, ActiveProcessDTO>;
  prevUnlockedSet: Set<string>;
  seenPanelsInFlight: Set<string>;
  dirty: DirtyTabsState;
  electronNativeTheme?: NativeThemePolarity;
  windowMaximized?: boolean;
  lastCommandError?: string;
  actionsHub?: Record<string, unknown> | null;
  mapRegion?: string;
  villagePage?: number;
}

export interface MoneyLike {
  minor_units?: string;
  symbol?: string;
  formatted?: string;
  display?: MoneyLike | null;
}

export interface LocalizedValueObject {
  text?: string;
  label?: LocalizedValue;
  title?: LocalizedValue;
  name?: string;
  value_text?: string;
}

export type LocalizedValue =
  | string
  | number
  | boolean
  | null
  | undefined
  | LocalizedValue[]
  | LocalizedValueObject
  | LocalizedText;

export interface AvailabilityEntryObject {
  cmd_type?: string;
  id?: string;
  key?: string;
  status?: string;
  visibility?: string;
  available?: boolean;
  gate_reason?: string;
  reason_code?: string;
  lock_code?: string;
  lock_reason?: LocalizedValue;
  reason?: LocalizedValue;
  status_note?: LocalizedValue;
}

export type AvailabilityEntry = boolean | string | AvailabilityEntryObject | null | undefined;

export type AvailabilityMap =
  | Map<string, AvailabilityEntry>
  | readonly AvailabilityEntryObject[]
  | { items?: readonly AvailabilityEntryObject[] }
  | Record<string, AvailabilityEntry>
  | null
  | undefined;

export interface SegmentedItem {
  key?: string | number;
  id?: string | number;
  value?: string | number;
  label?: LocalizedValue;
  title?: LocalizedValue;
  attrs?: string;
}

export interface HorizonOption {
  key: string;
  label: string;
  title?: string;
  attrs?: string;
}

export interface PreviewDeltaLike {
  label?: LocalizedValue;
  name?: LocalizedValue;
  metric?: LocalizedValue;
  delta_text?: LocalizedValue;
  delta?: LocalizedValue;
  after?: LocalizedValue;
  value_text?: LocalizedValue;
  text?: LocalizedValue;
  value?: LocalizedValue;
  tone?: string;
  positive?: boolean;
  negative?: boolean;
}

export interface ActionPreviewLike {
  valid?: boolean;
  error_text?: string;
  guaranteed_deltas?: readonly (string | DeltaLineDTO | PreviewDeltaLike)[];
  deltas?: readonly (string | DeltaLineDTO | PreviewDeltaLike)[];
  odds?: (OddsBreakdownDTO & { label?: LocalizedValue; text?: LocalizedValue }) | null;
  odds_text?: LocalizedValue;
  success_prob?: number;
  projected_rate?: string | number | null;
  warnings?: readonly LocalizedValue[];
}

export type ShortcutContext =
  | 'electron_menu'
  | 'global'
  | 'workstation'
  | 'modal'
  | 'interrupt'
  | 'tutorial';

export type ShortcutMod = 'none' | 'primary' | 'shift';

export interface ShortcutDef {
  readonly id: string;
  readonly context: ShortcutContext;
  readonly scope: string;
  readonly accelerator?: string;
  readonly code: string;
  readonly keys: readonly string[];
  readonly excludeCodes?: readonly string[];
  readonly mod: ShortcutMod;
  readonly helpGroup: string;
  readonly helpOrder: number;
  readonly keycap: string;
  readonly label_en: string;
  readonly label_ru: string;
}

export interface TutorialStep {
  id: string;
  selector: string;
  title_en: string;
  title_ru: string;
  body_en: string;
  body_ru: string;
}

export interface CoachingTip {
  id: string;
  text: string;
}

export interface TutorialControllerOptions {
  steps?: TutorialStep[];
  completed?: boolean;
  hintsEnabled?: boolean;
  onComplete?: (completed: boolean) => void;
  onStepChange?: (step: TutorialStep | null, idx: number, total: number) => void;
}

export interface AudioSimState {
  ageYears?: number;
  alive?: boolean;
  stress?: number;
  iso3?: string;
}

export interface AudioConfigUpdate {
  enabled?: boolean;
  muted?: boolean;
  masterVolume?: number;
  musicVolume?: number;
  sfxVolume?: number;
  playSpeed?: number;
}

export interface AudioEngineOptions {
  createAudioContext?: () => AudioContext | null;
  now?: () => number;
  enabled?: boolean;
  masterVolume?: number;
  musicVolume?: number;
  sfxVolume?: number;
}

export type AudioSFXKind = 'tick' | 'modal' | 'income' | 'milestone' | 'alert';

export interface AudioSFXOptions {
  speed?: number;
}

export type ActionHandler = (...args: unknown[]) => unknown;

export interface ActionsBus {
  refreshBundle: ActionHandler;
  resync: ActionHandler;
  advanceTicks: ActionHandler;
  applyCommand: ActionHandler;
  reopenInterrupt: ActionHandler;
  resolveInterrupt: ActionHandler;
  forkActive: ActionHandler;
  savePrefs: ActionHandler;
  renderAll: ActionHandler;
  refreshActionsHub: ActionHandler;
  refreshActionsHubIfStale: ActionHandler;
  refreshLocaleCatalog: ActionHandler;
  handleOpportunityAction: ActionHandler;
}

export type ActionsRegistry = Partial<Record<keyof ActionsBus, ActionHandler>> & Record<string, ActionHandler>;
