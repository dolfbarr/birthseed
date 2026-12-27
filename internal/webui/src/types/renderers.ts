/* Shared TypeScript contracts for the 8 top-level WebUI renderers (Wave 4.4-2A) */

import type {
  ActionPreviewLike,
  ActiveProcessDTO,
  AvailabilityMap,
  CommandSchemaDTO,
  LocalizedValue,
  MarketRowDTO,
  MoneyDTO,
  MoneyLike,
  NotificationEntry,
  OverviewDTO,
  PortfolioDTO,
  ScenarioRowDTO,
  TrajectoryHistoryPoint,
  WebUIState,
  WorkstationBundle,
  WorldCountryRowDTO,
} from './app.js';

export type ApplyCommandCallback = (
  cmd: string,
  payload: Record<string, unknown>,
) => unknown;

export interface RendererMoneyLike extends MoneyLike {
  currency?: string;
  currency_symbol?: string;
  resource?: string;
  display?: RendererMoneyLike | null;
}

export interface RendererExtendedState extends WebUIState {
  actionsAvailability?: AvailabilityMap;
  cashflowPeriodMode?: string;
  selectedCmdPayload?: Record<string, unknown>;
  selectedCmdValid?: boolean;
}

export interface RendererBundleLike extends Partial<WorkstationBundle> {
  actions?: AvailabilityMap;
  kinship?: readonly KinshipContactLike[];
  businesses?: readonly Record<string, unknown>[];
}

export interface GenericDomainView<
  M = Record<string, unknown>,
  I = Record<string, unknown>,
> {
  view?: string;
  tick?: number;
  date?: string;
  summary?: string;
  meta?: M;
  items?: I[];
}

/* --- render_tools.ts --- */

interface ReplaySnapshot {
  state_sha256?: string;
  net_worth?: RendererMoneyLike | null;
  net_worth_usd?: number | string;
  final_tick?: number | string;
  final_age?: number;
}

export interface ReplayVerifyReport {
  verified?: boolean;
  sim_version?: string;
  error?: string;
  commands_played?: number | string;
  expected?: ReplaySnapshot | null;
  actual?: ReplaySnapshot | null;
}

export interface LicensesResponse {
  text?: string;
}

/* --- render_viz.ts --- */

export interface SparklinePoint {
  tick?: number;
  date?: string;
  nw?: number;
  hp?: number;
  st?: number;
  income?: number;
  expenses?: number;
}

export interface SparklineOptions {
  hideWealth?: boolean;
  startDate?: string;
  endDate?: string;
}

export interface TrajectoryMeta extends Record<string, unknown> {
  current_tick?: number;
  birth_tick?: number;
  inherited_tick?: number;
  is_heir?: boolean;
  symbol?: string;
  currency_symbol?: string;
  formatted?: string;
  display?: RendererMoneyLike | null;
}

export interface CashflowLineItem extends Record<string, unknown> {
  key?: string;
  group?: string;
  label?: LocalizedValue;
  amount?: RendererMoneyLike | null;
}

interface CashflowHorizonBucket extends Record<string, unknown> {
  months?: number;
  total_income?: RendererMoneyLike | null;
  total_expenses?: RendererMoneyLike | null;
  net_surplus?: RendererMoneyLike | null;
  savings_rate_pct?: number;
  total_tax?: RendererMoneyLike | null;
  total_housing?: RendererMoneyLike | null;
  total_living?: RendererMoneyLike | null;
  total_debt_service?: RendererMoneyLike | null;
  active_income?: CashflowLineItem[];
  passive_income?: CashflowLineItem[];
  tax_and_statutory?: CashflowLineItem[];
  housing?: CashflowLineItem[];
  living?: CashflowLineItem[];
  housing_and_living?: CashflowLineItem[];
  debt_service?: CashflowLineItem[];
}

export interface CashflowMeta extends Record<string, unknown> {
  horizons?: Record<string, CashflowHorizonBucket>;
  is_heir?: boolean;
  has_debt?: boolean;
  total_debt_minor?: number | string;
  cash_runway_months?: number;
  runway_months?: number;
  total_income?: RendererMoneyLike | null;
  total_inflow?: RendererMoneyLike | null;
  annual_income?: RendererMoneyLike | null;
  ytd_inflow?: RendererMoneyLike | null;
  total_expenses?: RendererMoneyLike | null;
  total_outflow?: RendererMoneyLike | null;
  annual_expenses?: RendererMoneyLike | null;
  ytd_outflow?: RendererMoneyLike | null;
  net_monthly?: RendererMoneyLike | null;
  net_surplus?: RendererMoneyLike | null;
  annual_net?: RendererMoneyLike | null;
  ytd_net?: RendererMoneyLike | null;
  total_tax?: RendererMoneyLike | null;
  total_housing?: RendererMoneyLike | null;
  total_living?: RendererMoneyLike | null;
  total_debt_service?: RendererMoneyLike | null;
  savings_rate_pct?: number;
  passive_coverage_pct?: number;
  dti_pct?: number;
  liquid_cash?: RendererMoneyLike | null;
  savings_balance?: RendererMoneyLike | null;
  unfunded_deficit?: boolean;
  deficit_unfunded?: boolean;
  arrears_accrued?: boolean;
  housing_and_living_label?: LocalizedValue;
  banking_tier?: string;
  banking_tier_label?: LocalizedValue;
  payment_rail_label?: string;
  payment_rail_tag?: string;
}

export interface DonutBucket {
  id?: string;
  key?: string;
  kind?: string;
  label?: string;
  pct?: number;
  amount?: RendererMoneyLike | null;
}

export interface WorldMapCountry extends Partial<WorldCountryRowDTO> {
  iso3: string;
  name: string;
}

interface MigrationArc {
  from_lon?: number;
  from_lat?: number;
  to_lon?: number;
  to_lat?: number;
  from_city?: string;
  to_city?: string;
}

export interface MigrationOverlay {
  meta?: {
    lived_isos?: string[];
    visited_isos?: string[];
    birth_iso3?: string;
    current_iso3?: string;
    alert_isos?: string[];
  };
  items?: MigrationArc[];
}

export interface FamilyTreeNode {
  entity_id?: string | number;
  person_id?: string | number;
  name?: string;
  tier?: number;
  tier_label?: string;
  parent_ids?: (string | number)[];
  relation?: string;
  relation_text?: string;
  is_active?: boolean;
  alive?: boolean;
  age_years?: number;
  birth_year?: number | string;
  death_year?: number | string;
  traits?: string[];
  occupation?: string;
  city?: string;
}

export interface FamilyTreeEdge {
  from_id?: string | number;
  to_id?: string | number;
  kind?: string;
}

export interface FamilyTreeData {
  items?: FamilyTreeNode[];
  meta?: {
    edges?: FamilyTreeEdge[];
  };
}

export interface TimelineRow {
  id: string;
  name?: string;
  parent_id?: string;
  head_tick?: number;
  seed?: string;
  is_ironman?: boolean;
  scenario_id?: string;
  character_name?: string;
  age_years?: number;
  year?: number;
  month?: number;
  city?: string;
  country?: string;
  net_worth_display?: string;
  generation?: number;
  save_kind?: string;
}

export interface FIREPoint {
  age: number;
  net_worth?: RendererMoneyLike | null;
  net_worth_usd?: number;
}

export interface AgingPortraitOverview {
  full_name?: string;
  age_years?: number;
  health?: number;
  stress?: number;
  alive?: boolean;
  gender_identity?: string;
}

export interface ShareableLifeSummary {
  meta?: {
    full_name?: string;
    age_years?: number;
    death_cause?: string;
    final_city?: string;
    final_country?: string;
    final_nw?: RendererMoneyLike | null;
    peak_nw?: RendererMoneyLike | null;
    dynasty_generation?: number;
  };
}

interface GompertzSurvivalPoint {
  age?: number;
  survival?: number;
}

export interface GompertzSurvivalView {
  meta?: {
    current_age?: number;
    survival_at_age?: number;
    life_expectancy?: number;
    longevity_pct_better?: number;
    country_name?: string;
    country_iso3?: string;
  };
  items?: GompertzSurvivalPoint[];
}

export interface TypologyPalette {
  hue_deg: number;
  dark_primary: string;
  dark_accent: string;
  light_primary: string;
  light_accent: string;
}

export interface MyGrainSparklinePoint {
  axes?: number[];
}

export interface VillagePlot extends Record<string, unknown> {
  id?: string;
  full_name?: string;
  era_band?: string;
  dwelling_style?: string;
  axes?: number[];
  axis_horizon?: number;
  axis_venture?: number;
  axis_devotion?: number;
  axis_purpose?: number;
  color_hex_dark?: string;
  color_hex_light?: string;
  archetype_code?: string;
  birth_country_iso3?: string;
  age_years?: number;
}

export interface VillageDioramaOptions {
  pageSize?: number;
  page?: number;
  totalCount?: number;
  darkMode?: boolean;
  lang?: string;
}

interface LifeAlbumAxisRow {
  name?: string;
  neg_label?: string;
  pos_label?: string;
  value?: number;
  pole_code?: string;
}

interface LifeAlbumChapter {
  number?: number | string;
  title?: string;
  years?: string;
  city?: string;
  paragraphs?: string[];
}

interface LifeAlbumCurvePoint {
  net_worth_usd?: number;
  survival_prob?: number;
}

interface LifeAlbumFamilyNode {
  Name?: string;
  name?: string;
  RelationText?: string;
  relation_text?: string;
  Relation?: string;
  relation?: string;
  AgeYears?: number;
  age_years?: number;
  TypologyArchetype?: string;
  typology_archetype?: string;
}

export interface LifeAlbumData {
  title?: string;
  full_name?: string;
  lifespan_text?: string;
  birth_place?: string;
  current_place?: string;
  net_worth_text?: string;
  dynasty_generation?: number;
  career_text?: string;
  typology?: {
    axes?: number[];
    archetype_code?: string;
    archetype_name?: string;
    archetype_desc?: string;
    aspiration?: {
      axes?: number[];
      delta_narrative?: string;
    } | null;
    axis_rows?: LifeAlbumAxisRow[];
  };
  chapters?: LifeAlbumChapter[];
  curves?: LifeAlbumCurvePoint[];
  migration_isos?: string[];
  family_nodes?: LifeAlbumFamilyNode[];
  farewells?: string[];
}

/* --- render_hud.ts --- */

interface MoodletChipLike {
  id?: string;
  kind?: string;
  label?: LocalizedValue;
  valence?: number;
  months_left: number;
  description?: LocalizedValue;
  tooltip?: LocalizedValue;
}

export interface HUDOverviewInput extends Partial<Omit<OverviewDTO, 'moodlets'>> {
  moodlets?: MoodletChipLike[];
  in_prison?: boolean;
  in_conscription?: boolean;
  generation?: number;
  legal_status?: string;
  credit_score?: number;
  city_id?: string | number;
  city?: string;
  display_currency_code?: string;
  display_currency_symbol?: string;
  display_per_local_fx?: number;
  display_per_reserve_fx?: number;
}

export interface HUDPortfolioInput extends Partial<PortfolioDTO> {}

export interface VitalDriverLike {
  id?: string;
  label?: LocalizedValue & { key?: string };
  name?: LocalizedValue;
  title?: LocalizedValue;
  category?: string;
  channel?: string;
  delta?: number | null;
  value?: number | null;
  direction?: string;
  value_text?: LocalizedValue;
  effectiveness_pct?: number | null;
  pct?: number | null;
}

export interface VitalBarLike {
  id: string;
  label?: LocalizedValue & { key?: string };
  value?: number;
  max?: number;
  net_monthly?: number;
  status?: string;
  contributors?: VitalDriverLike[];
}

export interface VitalRemediationLike {
  action_id?: string;
  label?: LocalizedValue;
  subtitle?: LocalizedValue;
  command_type?: string;
  payload_json?: string;
  available?: boolean;
  urgent?: boolean;
}

export interface VitalStatusInput {
  bio_age?: number;
  bio_age_delta?: number;
  bio_age_offset?: number;
  chronic_burnout?: boolean;
  net_monthly_delta?: number;
  stress_net_monthly?: number;
  stress_equilibrium?: number;
  work_life_ambient?: number;
  recovery_floor?: number;
  non_suppressible_floor?: number;
  main_relief_per_month?: number;
  is_recovery_mode?: boolean;
  stress_recover_mult?: number;
  stress_gain_mult?: number;
  efficiency_mult?: number;
  strain_level?: number;
  resilience_score?: number;
  bars?: VitalBarLike[];
  stress_monthly_drivers?: VitalDriverLike[];
  bandwidth_cap_drivers?: VitalDriverLike[];
  efficiency_drivers?: VitalDriverLike[];
  floor_drivers?: VitalDriverLike[];
  health_modifiers?: VitalDriverLike[];
  stress_modifiers?: VitalDriverLike[];
  buffer_sources?: VitalDriverLike[];
  coping_traits?: (string | VitalDriverLike)[];
  relief_habituation?: VitalDriverLike[];
  active_traumas?: unknown[];
  active_afterglows?: unknown[];
  remediations?: VitalRemediationLike[];
}

export interface RegimeBundleInput {
  active_processes?: ActiveProcessDTO[];
  overview?: HUDOverviewInput | null;
}

/* --- render_launch.ts --- */

interface LaunchRegionItem {
  key?: string;
  label?: string;
  country_count?: number;
  city_count?: number;
}

interface LaunchCityItem {
  city_id?: string;
  city_name?: string;
  country_name?: string;
  country_iso3?: string;
  median_formal_wage?: RendererMoneyLike | null;
  col_mult?: number;
}

export interface LaunchSelectOption {
  id: string;
  label: string;
}

export interface LaunchCatalogView {
  total_countries?: number;
  total_cities?: number;
  regions?: LaunchRegionItem[];
  cities?: LaunchCityItem[];
  scenarios?: ScenarioRowDTO[];
  family_classes?: LaunchSelectOption[];
  biological_sexes?: LaunchSelectOption[];
  genders?: LaunchSelectOption[];
  romantic_orientations?: LaunchSelectOption[];
  quick_starts?: LaunchSelectOption[];
  birth_eras?: LaunchSelectOption[];
  birth_months?: LaunchSelectOption[];
  family_structures?: LaunchSelectOption[];
  multiple_birth_modes?: LaunchSelectOption[];
  birth_registration_modes?: LaunchSelectOption[];
  religions?: LaunchSelectOption[];
  religiosities?: LaunchSelectOption[];
  social_strata?: LaunchSelectOption[];
  traditional_livelihoods?: LaunchSelectOption[];
  disabilities?: LaunchSelectOption[];
  ethnicities?: LaunchSelectOption[];
}

export interface WeeklyChallengeInfo {
  week_id?: string;
  code?: string;
  title?: string;
  ironman?: boolean;
}

interface PackEntry {
  id: string;
  kind?: string;
  version?: string;
  built_in?: boolean;
  builtin?: boolean;
}

export interface PacksInfoView {
  active_order?: string[];
  packs?: PackEntry[];
  sim_pack_hash?: string;
  stateless?: boolean;
}

export interface LaunchModalHandlers {
  onStudioContextChange?: () => void;
  onResume?: (timelineId: string) => void;
  onTogglePack?: (packId: string) => void;
}

/* --- render_capital.ts --- */

export interface CapitalMarketOption extends Record<string, unknown> {
  entity_id?: string | number;
  ticker?: string;
  name?: string;
  price?: RendererMoneyLike | null;
}

export interface CapitalMeta extends Record<string, unknown> {
  active?: boolean;
  fo_id?: string | number;
  eligible_for_sfo?: boolean;
  tier_label?: string;
  tier?: string;
  strategy_label?: string;
  strategy?: string;
  can_upgrade_mfo?: boolean;
  aum?: RendererMoneyLike | null;
  liquid_cash?: RendererMoneyLike | null;
  gp_capital?: RendererMoneyLike | null;
  gp_equity?: RendererMoneyLike | null;
  lp_capital?: RendererMoneyLike | null;
  max_additional_lp?: RendererMoneyLike | null;
  hwm?: RendererMoneyLike | null;
  accrued_carry?: RendererMoneyLike | null;
  monthly_opex?: RendererMoneyLike | null;
  markets?: CapitalMarketOption[];
  has_frozen_assets?: boolean;
  edges_count?: number;
  frozen_offshore?: RendererMoneyLike | null;
  escrow_total?: RendererMoneyLike | null;
  abroad_count?: number;
  recipients_count?: number;
  conserved?: boolean;
  net_worth_reserve?: RendererMoneyLike | null;
  equity_reserve?: RendererMoneyLike | null;
  total_debt_reserve?: RendererMoneyLike | null;
  resource_count?: number;
  conservation_error?: string;
}

export interface CapitalItem extends Record<string, unknown> {
  kind?: string;
  kind_label?: string;
  from_iso3?: string;
  to_iso3?: string;
  strength?: number;
  currency?: string;
  amount?: RendererMoneyLike | null;
  entity_id?: string | number;
  name?: string;
  relation?: string;
  relation_label?: string;
  country_iso3?: string;
  fee_bps?: number;
  active_monthly?: RendererMoneyLike | null;
  blocked?: boolean;
  sponsorship?: string;
  sponsorship_label?: string;
  resource?: string;
  balance?: RendererMoneyLike | null;
  fx_rate?: number;
}

export type CapitalPanelData = GenericDomainView<CapitalMeta, CapitalItem>;

/* --- render_money.ts --- */

export interface TaxBracketItem extends Record<string, unknown> {
  active_slice?: boolean;
  bracket?: string | number;
  range?: string;
  min_local?: RendererMoneyLike | null;
  max_local?: RendererMoneyLike | null;
  open_top?: boolean;
  rate_pct?: number;
  taxable?: RendererMoneyLike | null;
  tax_due?: RendererMoneyLike | null;
}

export interface TaxMeta extends Record<string, unknown> {
  effective_pit_pct?: number;
  eff_pit_pct?: number;
  country_name?: LocalizedValue;
  country_iso3?: string;
  tax_regime_text?: LocalizedValue;
  tax_regime?: string;
  regime?: string;
  cap_gains_rate_pct?: number;
  cgt_pct?: number;
  ytd_realized_pnl?: RendererMoneyLike | null;
  loss_carryforward?: RendererMoneyLike | null;
}

export interface CashflowExtraOptions {
  actionsAvailability?: AvailabilityMap;
  onOpenFireCalculator?: () => void;
  fireData?: GenericDomainView<FIREPlannerMeta, FIREPoint> | null;
}

export interface LoanItem extends Record<string, unknown> {
  loan_id?: string | number;
  property_id?: string | number;
  loan_kind?: string;
  label?: LocalizedValue;
  collateral_name?: LocalizedValue;
  rate_type_text?: LocalizedValue;
  remaining?: RendererMoneyLike | null;
  credit_limit?: RendererMoneyLike | null;
  annual_rate_pct?: number;
  monthly_payment?: RendererMoneyLike | null;
  remaining_months?: number;
  can_refinance?: boolean;
}

export interface BalanceMeta extends Record<string, unknown> {
  net_worth?: RendererMoneyLike | null;
  total_assets?: RendererMoneyLike | null;
  total_debt?: RendererMoneyLike | null;
  repayable_debt_count?: number;
  can_repay_debt?: boolean;
  can_file_bankruptcy?: boolean;
  heloc_property_id?: number;
  can_sbloc?: boolean;
  can_draw_credit?: boolean;
  draw_credit_reason?: LocalizedValue;
  credit_score?: number;
  credit_limit?: RendererMoneyLike | null;
}

export interface CreditModalContext {
  age: number;
  canDrawCreditLine?: boolean;
  canSbloc?: boolean;
  helocPropId: number;
  helocLoanId?: number;
  loans?: LoanItem[];
  defaultFacility?: string;
}

export interface LoansMeta extends Record<string, unknown> {
  sbloc_used?: RendererMoneyLike | null;
  sbloc_limit?: RendererMoneyLike | null;
  sbloc_collateral?: RendererMoneyLike | null;
  sbloc_ltv_pct?: number;
  bankrupt_months_left?: number;
}

export interface CDQuoteItem extends Record<string, unknown> {
  TenorMonths?: number;
  tenor_months?: number;
  AnnualRate?: number;
  annual_rate?: number;
  EarlyPenaltyPct?: number;
  early_penalty_pct?: number;
  country_id?: string | number;
  CountryID?: string | number;
  country_name?: LocalizedValue;
  CountryName?: LocalizedValue;
  iso3?: string;
  ISO3?: string;
}

export interface BondsCDModalOptions {
  countryId?: number;
  countryName?: LocalizedValue;
  cdQuotes?: readonly CDQuoteItem[];
  countries?: readonly { countryId: number; name: string }[];
}

export interface ExtendedMarketsMeta extends Record<string, unknown> {
  angel_accredited?: boolean;
  lp_qualified?: boolean;
  offshore_balance?: RendererMoneyLike | null;
  offshore_rate_pct?: number;
  cd_quotes?: CDQuoteItem[];
}

export interface ExtendedMarketItem extends Record<string, unknown> {
  group?: string;
  country_id?: string | number;
  country_name?: LocalizedValue;
  label?: LocalizedValue;
  iso3?: string;
  yield_1y?: number;
  yield_5y?: number;
  yield_10y?: number;
  owned_value?: RendererMoneyLike | null;
  bond_id?: string | number;
  principal?: RendererMoneyLike | null;
  accrued?: RendererMoneyLike | null;
  annual_rate?: number;
  tenor_months?: number;
  deposit_id?: string | number;
  entity_id?: string | number;
  deal_name?: LocalizedValue;
  sector?: LocalizedValue;
  min_ticket?: LocalizedValue;
  max_ticket?: LocalizedValue;
  min_ticket_usd?: number;
  max_ticket_usd?: number;
  maturity_mo?: number;
  slot?: number;
  offer_slot?: number;
  fund_name?: LocalizedValue;
  strategy?: LocalizedValue;
  min_commit?: LocalizedValue;
  max_commit?: LocalizedValue;
  min_commit_usd?: number;
  max_commit_usd?: number;
  lockup_mo?: number;
}

interface FIREJurisdictionRow {
  CountryName?: LocalizedValue;
  country_name?: LocalizedValue;
  ISO3?: string;
  iso3?: string;
  EffectivePITRate?: number;
  effective_pit_rate?: number;
  EffectiveCGTRate?: number;
  effective_cgt_rate?: number;
  ProjectedFIREAge?: string | number;
  projected_fire_age?: string | number;
}

export interface FIREPlannerMeta extends Record<string, unknown> {
  fi_progress_pct?: number;
  fi_number?: RendererMoneyLike | null;
  years_to_fi?: number | string | null;
  jurisdictions?: FIREJurisdictionRow[];
}

/* --- render_power.ts --- */

export interface PartyRow {
  id: string;
  name?: LocalizedValue;
  seat_share_pct?: number;
  approval_pct?: number;
  econ_axis?: number;
  inst_axis?: number;
  banned?: boolean;
  is_ruling?: boolean;
  in_coalition?: boolean;
}

interface ActiveBill {
  policy_label?: string;
  stage?: string;
  stage_label?: string;
  support_pct?: number;
  can_amend?: boolean;
  can_vote_floor?: boolean;
  can_sign_veto?: boolean;
  can_override?: boolean;
}

interface NationalBudget {
  can_enact?: boolean;
}

interface PostOfficeInfo {
  eligible?: boolean;
  peak_office_text?: string;
  monthly_pension_text?: string;
  envoy_missions_completed?: number;
  can_publish_memoir?: boolean;
  can_establish_foundation?: boolean;
  can_accept_envoy?: boolean;
}

interface CivilCaseRow {
  id?: string;
  case_id?: string;
  kind?: string;
  kind_label?: string;
  stage_label?: string;
}

interface PrisonRoutineItem {
  id: string;
  title?: string;
  desc?: string;
  active?: boolean;
}

interface CriminalRecordRow {
  id?: string;
  conviction_id?: string;
  wrongful?: boolean;
}

export interface PowerMeta extends Record<string, unknown> {
  counter_intel_months_left?: number;
  own_count?: number;
  leverage_count?: number;
  active_ops_count?: number;
  heat?: number;
  legal_status?: string;
  legal_status_id?: string;
  incarcerated?: boolean;
  detained?: boolean;
  pretrial?: boolean;
  prison_months_left?: number;
  good_behavior?: number;
  routines?: PrisonRoutineItem[];
  wrongful_conviction_id?: string;
  expungeable_conviction_id?: string;
  latest_conviction_id?: string;
  criminal_record?: CriminalRecordRow[];
  syndicate_archetypes?: (string | { id?: string })[];
  rackets?: (string | { id?: string })[];
  syndicate_rank?: string;
  convictions?: number | Record<string, unknown>[];
  convictions_count?: number;
  approval?: number;
  parties?: PartyRow[];
  active_bill?: ActiveBill | null;
  national_budget?: NationalBudget | null;
  post_office?: PostOfficeInfo | null;
  rivals?: unknown[];
  in_office?: boolean;
  is_party_leader?: boolean;
  rung?: number;
  current_rung?: number;
  campaign_active?: boolean;
  in_election_window?: boolean;
  can_vote?: boolean;
  next_election_text?: string;
  next_election_months?: number;
  debt_to_gdp?: number;
  sovereign_rating?: string;
  civic_track?: string;
  title?: string;
  rule_of_law?: number;
  can_found_party?: boolean;
}

export interface PowerItem extends Record<string, unknown> {
  id?: string;
  group?: string;
  kind?: string;
  kind_label?: LocalizedValue;
  severity?: number;
  band?: string;
  exposed?: boolean;
  target_name?: string;
  target_id?: string;
  label?: LocalizedValue;
  tier?: number;
  success_odds?: number;
  arrest_risk?: number;
  available?: boolean;
  lock_reason?: LocalizedValue;
  track_mode?: string;
  role_badge?: string;
  rung?: number;
  role?: string;
  portfolio?: string;
  title?: string;
  salary_text?: string;
  eligible?: boolean;
  status?: string;
  category?: string;
  category_id?: string;
  category_label?: string;
  store_aisle?: string;
  name?: string;
  is_heirloom?: boolean;
  resale?: RendererMoneyLike | null;
  upkeep?: RendererMoneyLike | string | null;
  entity_id?: string | number;
  min_age?: number;
  price?: RendererMoneyLike | null;
  owned?: boolean;
  def_id?: string;
}

interface GarageVehicleItem extends Record<string, unknown> {
  id?: string;
  item_id?: string;
  name?: string;
  kind?: string;
  kind_label?: string;
  condition?: number;
  tuning_tier?: number;
  can_street_race?: boolean;
  trade_in_credit?: RendererMoneyLike | null;
  wins?: number;
  races_entered?: number;
  can_maintain?: boolean;
  can_tune?: boolean;
  can_circuit_race?: boolean;
}

interface GamblingProfileItem extends Record<string, unknown> {
  id?: string;
  label?: LocalizedValue;
  min_stake_usd?: number;
}

export interface PowerExtraViews {
  container?: HTMLElement | null;
  garage?: GenericDomainView<{ classroom_suppressed?: boolean; country_iso3?: string; vehicle_count?: number; max_vehicles?: number }, GarageVehicleItem> | null;
  gambling?: GenericDomainView<{
    classroom_suppressed?: boolean;
    self_excluded?: boolean;
    self_excluded_months?: number;
    jurisdiction_legal?: boolean;
    min_gambling_age?: number;
    eligible?: boolean;
    compulsion_active?: boolean;
    compulsion_risk?: number;
    monthly_sessions?: number;
    max_monthly_sessions?: number;
    total_wagered?: RendererMoneyLike | null;
    total_won?: RendererMoneyLike | null;
  }, GamblingProfileItem> | null;
  crime?: GenericDomainView<PowerMeta, PowerItem> | null;
  civil_legal?: GenericDomainView<{ active_cases?: CivilCaseRow[] }, Record<string, unknown>> | null;
}

/* --- render_panels.ts --- */

export interface KinshipContactLike {
  entity_id?: string | number;
  person_id?: string | number;
  full_name?: string;
  name?: string;
  relation?: string;
  relation_label?: string;
  age_years?: number | null;
  affinity?: number | null;
  strength?: number | null;
  alive?: boolean;
  typology_fog_tier?: number;
  typology_axes?: number[];
  typology_archetype_name?: string;
  typology_archetype?: string;
}

interface TimelineMetricDiffLike {
  metric?: string;
  value_a?: number;
  value_b?: number;
  delta_ba?: number;
  delta?: number;
}

export interface TimelineDiffLike {
  lca_branch?: string;
  lca_tick?: number;
  metrics?: TimelineMetricDiffLike[];
}

export interface OpportunityLike {
  id: string;
  kind?: string;
  title?: LocalizedValue;
  summary?: LocalizedValue;
  subtitle?: LocalizedValue;
  pinned?: boolean;
  expires_in?: number | null;
  expires_tick?: number;
}

export interface NotificationHandlers {
  onOppAction?: ((action: string, oppId: string) => void) | null;
  onReopenDecision?: (() => void) | null;
}

export interface NotificationLike extends Partial<NotificationEntry> {
  title?: LocalizedValue;
}

export interface NotificationsDrawerOptions {
  opps?: OpportunityLike[];
  onOppAction?: ((action: string, oppId: string) => void) | null;
  onReopenDecision?: (() => void) | null;
}

interface CommandSchemaFieldOption {
  value?: string | number;
  id?: string | number;
  label?: string;
  name?: string;
  title?: string;
}

export interface CommandSchemaFieldLike {
  name: string;
  title?: string;
  type?: string;
  required?: boolean;
  enum?: (string | number)[];
  options?: (string | number | CommandSchemaFieldOption)[];
  default?: string | number | boolean | null;
  min?: string | number | null;
  max?: string | number | null;
  placeholder?: string;
  description?: string;
}

export interface CommandSchemaLike extends Partial<Omit<CommandSchemaDTO, 'fields'>> {
  type?: string;
  fields?: CommandSchemaFieldLike[];
}

export interface HubItemRecord {
  key: string;
  cmdType: string;
  intentId?: string;
  title: string;
  subtitle: string;
  category: string;
  catTitle: string;
  available: boolean;
  visibility: string;
  lockReason: string;
  costText: string;
  payload: Record<string, unknown> | null;
}

export interface StructuredPreviewLike extends ActionPreviewLike {
  error?: string;
  summary?: LocalizedValue;
  intentOnly?: boolean;
}

export interface MainMenuHofRow {
  full_name?: string;
  name?: string;
  lifespan?: string;
  age_years?: number;
  net_worth_display?: string;
  final_nw?: string;
}

export interface MainMenuOptions {
  weekly?: WeeklyChallengeInfo | null;
  hof?: MainMenuHofRow[];
  onStartWeekly?: () => void;
  onLoadTimeline?: (timelineId: string) => void;
}

export interface SaveLoadHandlers {
  onLoad?: (timelineId: string) => void;
  onFork?: () => void;
  onRename?: (timelineId: string) => void;
  onDelete?: (timelineId: string) => void;
}

export interface ActiveProcessesHandlers {
  onJump?: (routeTab: string) => void;
  onCancel?: (proc: ActiveProcessDTO) => void;
}
