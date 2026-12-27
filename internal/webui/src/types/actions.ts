/* Pure TypeScript interfaces for actions/*.ts and main.ts (type-only module — omitted from Vite ESM emit) */

import type {
  ActiveProcessDTO,
  AutopilotMilestonesDTO,
  CharacterPresetDTO,
  ChronicleEntryWireDTO,
  CommandSchemaDTO,
  EduDraft,
  LaunchCatalogData,
  LaunchCityCatalogEntry,
  LifeBookDTO,
  MarketRowDTO,
  MoneyDTO,
  OverviewDTO,
  PropQuoteDraft,
  RPCErrorLike,
  TickDeltaDTO,
  WebUIState,
  WorkstationBundle,
  WorldCountryRowDTO,
} from './app.js';
import type {
  LaunchOptionsDTO,
  PlannedActionDTO,
  SocialContactDTO,
  TimelineMetaDTO,
} from '../../../../sdk/ts/birthseed-wire.d.ts';
import type { DomainViewsMap } from './panels.js';
import type { PacksInfoView } from './renderers.js';

export type {
  LaunchOptionsDTO,
  PlannedActionDTO,
};

export interface ActionsStateExt extends WebUIState {
  selectedCmdPayload?: Record<string, unknown>;
  selectedCmdValid?: boolean;
  studioGivenEN?: string;
  studioGivenRU?: string;
  studioPatronymEN?: string;
  studioPatronymRU?: string;
  studioSurname1EN?: string;
  studioSurname1RU?: string;
  studioSurname2EN?: string;
  studioSurname2RU?: string;
}

export interface BirthseedWindow extends Window {
  __birthseedCoachDismissedAll?: boolean;
  __birthseedDismissedTips?: Set<string>;
}

type MoneyWithCurrency = MoneyDTO & {
  currency?: string;
};

export type OverviewExt = Partial<OverviewDTO> & {
  city_id?: number;
  cash_local?: MoneyWithCurrency;
  display_currency_code?: string;
  display_currency_symbol?: string;
  display_per_local_fx?: number;
  display_per_reserve_fx?: number;
};

export interface ApplyCommandOptions {
  immediate?: boolean;
  queue?: boolean;
  silentToast?: boolean;
  silentSuccessToast?: boolean;
  skipRefresh?: boolean;
  notify?: boolean;
}

export interface RenderAllOptions {
  forceCenter?: boolean;
}

export interface PlannedQueueHandlers {
  onCancel?: (id: string) => unknown;
}

export interface LaunchModalHandlers {
  onResume: (timelineId: string) => Promise<void>;
  onTogglePack: (packId: string) => Promise<void>;
  onStudioContextChange: () => Promise<unknown>;
}

export interface BusinessItem {
  entity_id: string | number;
  name?: string;
  currency?: string;
  headcount?: number;
  max_headcount?: number;
  pricing_lever?: number;
  marketing_lever?: number;
  reinvest_lever?: number;
  has_gm?: boolean;
  [key: string]: unknown;
}

export type EduDraftUpdate = Partial<EduDraft> & {
  uniIdx?: number;
};

export type PropQuoteDraftUpdate = Partial<PropQuoteDraft>;

export interface HubSelectedItem {
  cmdType?: string;
  intentId?: string;
  cmd_type?: string;
  available?: boolean;
  [key: string]: unknown;
}

interface ActionsHubItem {
  cmd_type?: string;
  available?: boolean;
  [key: string]: unknown;
}

export interface ActionsHubData {
  items?: ActionsHubItem[];
  [key: string]: unknown;
}

export interface PacksInfoData extends PacksInfoView {
  enabled_ids?: string[];
  [key: string]: unknown;
}

export interface WeeklySummaryData {
  week_id?: string;
  title?: string;
  code?: string;
  [key: string]: unknown;
}

interface LaunchRegionEntry {
  key?: string;
  label?: string;
}

interface LaunchCityEntryExt extends LaunchCityCatalogEntry {
  city_id?: string;
}

export interface LaunchCatalogExt extends LaunchCatalogData {
  cities?: LaunchCityEntryExt[];
  regions?: LaunchRegionEntry[];
}

export interface TimelineMetaExt extends TimelineMetaDTO {
  actor_name?: string;
}

export interface SocialContactExt extends SocialContactDTO {
  name?: string;
}

export interface TimelineMutationResponse {
  head_seq?: number;
  timeline_id?: string;
  id?: string;
  workstation?: WorkstationBundle | null;
}

export interface TimelineListResponse {
  timelines?: TimelineMetaExt[];
  active_timeline_id?: string;
}

export interface QueueActionResponse {
  planned_actions?: PlannedActionDTO[];
  active_processes?: ActiveProcessDTO[];
  planned_action?: PlannedActionDTO;
}

export interface ApplyCommandResponse {
  ok?: boolean;
  error_text?: string;
  new_seq?: number;
  head_seq?: number;
  notice?: { text?: string } | null;
}

export interface AdvanceDeltaResponse extends TickDeltaDTO {
  new_seq?: number;
  head_seq?: number;
  head_tick?: number;
}

export interface AutopilotQueryResponse {
  meta?: {
    enabled?: boolean;
    preset?: string;
    milestones?: Partial<AutopilotMilestonesDTO>;
  };
}

export interface SaveTimelineResponse {
  head_seq?: number;
}

export interface BiographyExportResponse {
  book?: LifeBookDTO | null;
  markdown?: string;
}

interface JournalTrajectoryPoint {
  tick?: number | string;
  date?: string;
  net_worth_usd?: number | string;
  health?: number | string;
  stress?: number | string;
  income_usd?: number | string;
  expenses_usd?: number | string;
  passive_income_usd?: number | string;
  debt_usd?: number | string;
}

export interface JournalTrajectoryResponse {
  items?: JournalTrajectoryPoint[];
  meta?: {
    player_notes?: unknown[];
    [key: string]: unknown;
  };
}

export interface LocaleCatalogResponse {
  strings?: Record<string, string>;
  messages?: Record<string, string>;
}

export interface CommandCatalogResponse {
  commands?: CommandSchemaDTO[];
}

export interface ChroniclePageResponse {
  entries?: ChronicleEntryWireDTO[];
}

export interface PacksValidateResponse {
  ok?: boolean;
  order?: string[];
  diagnostics?: unknown[];
}

export interface ReplayExportResponse {
  bundle?: Record<string, unknown>;
}

export interface ReplayVerifyResponse {
  verified?: boolean;
  error?: string;
  [key: string]: unknown;
}

export interface PresetsMutationResponse {
  presets?: CharacterPresetDTO[];
}

export interface WildcardRollResponse {
  seed?: string;
  premise_en?: string;
  premise_ru?: string;
  launch?: LaunchOptionsDTO;
}

interface DesktopSaveResultObj {
  saved?: boolean;
  path?: string;
  error?: string;
  canceled?: boolean;
  cancelled?: boolean;
}

export type DesktopSaveResult = boolean | string | DesktopSaveResultObj | null | undefined;

export type GlobalCitiesResponse =
  | Record<string, unknown>[]
  | { cities?: Record<string, unknown>[]; items?: Record<string, unknown>[] };

export type ErrorLikeInput = string | RPCErrorLike | Error | null | undefined;

export type DomainViewStore = DomainViewsMap;

export interface MarketsDomainView {
  items?: MarketRowDTO[];
  [key: string]: unknown;
}

export type CountryListInput = WorldCountryRowDTO[] | { items?: WorldCountryRowDTO[] } | null | undefined;
