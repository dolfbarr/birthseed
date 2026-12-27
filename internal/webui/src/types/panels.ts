/* Type-only helper interfaces for panel renderers and domain modals */

import type {
  AvailabilityMap,
  ChronicleEntryWireDTO,
  GenericViewDTO,
  LocalizedValue,
  MarketRowDTO,
  MoneyLike,
  PortfolioDTO,
  WorldCountryRowDTO,
} from './app.js';
import type {
  InterruptDTO,
  SocialContactDTO,
  TimelineMetaDTO,
} from '../../../../sdk/ts/birthseed-wire.d.ts';
import type { ApplyCommandFn } from '../ui_kit.js';

export type {
  ChronicleEntryWireDTO,
  InterruptDTO,
  MarketRowDTO,
  PortfolioDTO,
  SocialContactDTO,
  TimelineMetaDTO,
  WorldCountryRowDTO,
};

export type PanelRecord = Record<string, unknown>;

export interface PanelViewData {
  view?: string;
  tick?: number;
  date?: string;
  summary?: string;
  items?: PanelRecord[];
  meta?: PanelRecord;
  [key: string]: unknown;
}

export type DomainViewsMap = Record<string, PanelViewData | GenericViewDTO | PanelRecord | null | undefined>;

export interface CareerTrackLabel {
  en: string;
  ru: string;
}

export interface CanonicalSideHustle {
  id: string;
  en: string;
  ru: string;
  descEn: string;
  descRu: string;
  bw_cost: number;
}

export interface CanonicalLanguageOption {
  id: string;
  label: string;
}

export interface GoalMetricSpec {
  id: string;
  en: string;
  ru: string;
  unitEn: string;
  unitRu: string;
  min: number;
  max: number;
  def: number;
  phEn: string;
  phRu: string;
}

export interface PopularHobbySpec {
  id: string;
  en: string;
  ru: string;
  minAge: number;
}

export interface CanonicalReligionSpec {
  id: string;
  en: string;
  ru: string;
}

export interface DialogHost {
  dlg: HTMLDialogElement;
  body: HTMLElement;
  foot: HTMLElement | null;
}

export interface RoutineTierSummary {
  sScore: number;
  dScore: number;
  sleepLabel: string;
  dietLabel: string;
}

export interface SingleSelectModalOptions {
  id: string;
  title: string;
  label: string;
  options: readonly [string, string][];
  current: string;
  confirmLabel?: string;
  onSubmit?: (value: string) => Promise<unknown> | unknown;
}

export interface ProfileExtraOptions {
  actionsAvailability?: AvailabilityMap;
  onOpenActions?: () => void;
  onRefreshEducation?: () => Promise<unknown> | unknown;
  onRefreshPropertyQuote?: () => Promise<unknown> | unknown;
  onSaveAspiration?: (axes: number[]) => Promise<unknown> | unknown;
  onSwitchSub?: (sub: string) => void;
  onOpenDossier?: (entityId: number) => void;
  onRefreshView?: (viewName?: string) => Promise<unknown> | unknown;
  onSelectTrade?: (market: MarketRowDTO) => void;
  [key: string]: unknown;
}

export interface HobbyItemLike {
  id?: string;
  label?: LocalizedValue;
  name?: LocalizedValue;
  tier?: LocalizedValue;
  skill?: number | string;
  [key: string]: unknown;
}

export interface SubscriptionItemLike {
  id?: string;
  def_id?: string;
  slot?: string;
  category?: string;
  name?: LocalizedValue;
  label?: LocalizedValue;
  active?: boolean;
  monthly_cost?: MoneyLike | null;
  [key: string]: unknown;
}

export interface DesktopSaveResultLike {
  canceled?: boolean;
  cancelled?: boolean;
  saved?: boolean;
  path?: string;
  error?: unknown;
}

export type PanelApplyFn = ApplyCommandFn | null | undefined;
