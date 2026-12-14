# Worldline `v1.6.0` Technical Specification: Replayability, Scenarios, Decision Planners & Commercial Distribution/Code-Signing

- **Target Release:** `v1.6.0` (`SimVersion = "1.6.0"`)
- **Codebase Baseline:** `worldline` repository (`v1.0.0` GA at `internal/sim/engine.go:18`; assumes prerequisite post-`v1.0.0` infrastructure from `v1.0.1` `TimelineStore` wiring & `v1.0.4`/`v1.0.5` clean-room legal artifacts `LICENSE`/`EULA.txt`/`NOTICE`/`THIRD_PARTY_NOTICES.md`)
- **Primary Packages:** `internal/kernel`, `internal/domain/modern`, `internal/sim`, `internal/storage`, `internal/config`, `internal/tui`, `packs/modern-2026`, `packs`, `cmd/worldline`, `.github/workflows/{release,verify}.yml`, `packaging/`
- **Hard Architectural Invariants:**
  - Zero `depguard` DAG violations (`.golangci.yml:20-146`): `internal/domain/modern` imports only `internal/kernel`; `internal/storage` never imports `internal/sim`, `internal/systems`, or `internal/tui`; `internal/systems/*` never import `internal/sim`, `internal/storage`, `internal/tui`, `internal/i18n`, `packs`, or `gopkg.in/yaml.v3`.
  - Zero global `math/rand` imports (`.golangci.yml:140-146`); all stochastic draws use `kernel.RNG` / `kernel.SplitRNG`.
  - 100% SFC conservation (`ws.Ledger.VerifyConservation() == nil`) after bootstrap, adult quick-start, scenario spawn, evolved-world spawn, and every atomic tick.
  - Zero RNG or `WorldState` mutations inside all Pillar B Decision Planner read-only projections.
  - 100% backward load compatibility with frozen `v1.0.0` snapshots and `timelines.sqlite` Schema v2 databases.

---

## 1. Pillar A — Curated Scenarios, Adult Quick-Starts, Ironman & Hall of Fame

### 1.1 Exposing Hidden `LaunchOptions` Fields & Explicit Seed Input

#### Current Codebase Gap (Verified)
- `internal/sim/bootstrap.go:37-54` already defines `LaunchOptions` with `StartingAge` (`:40`), `StartingCashUSD` (`:43`), `StartingEducation` (`:44`), `FamilyWealthClass` (`:45`), `BiologicalSex`/`GenderIdentity`/`RomanticOrientation` (`:46-48`), `EthnicityOverride` (`:49`), `ReligionOverride` (`:50`), and `ReligiosityOverride` (`:51`).
- `internal/sim/bootstrap_v131.go:43-47, 101-117` already consumes `EthnicityOverride`, `ReligionOverride`, and `ReligiosityOverride` when `opts.Mode == modern.LaunchModeCustomBirth`.
- However, `internal/tui/model.go:270-277`, `internal/tui/modals.go:172-233`, `internal/tui/model.go:2269-2342`, and `internal/tui/model.go:2412-2457` only expose `LaunchMode`, `LaunchBirthRegion`, `LaunchSearchQuery`, `LaunchFamilyClass`, and `LaunchGender`, hardcoding `"[> Begin Life (Age 0)]"` (`modals.go:233`) and offering only blind seed reroll (`rerollLaunchSeed`, `model.go:2363-2374`).

#### `LaunchOptions` & Mode Extensions
1. **`internal/domain/modern/defs.go:54-57`**: Add canonical mode constant:
   ```go
   const (
       LaunchModeRandomBirth = "random_birth"
       LaunchModeCustomBirth = "custom_birth"
       LaunchModeScenario    = "scenario"
   )
   ```
   Keep `Model.IsSandboxMode()` (`internal/tui/model.go:1489-1499`) returning `true` **strictly** when `pc.Mode == modern.LaunchModeCustomBirth && !ws.IronmanMode` so scenarios and Ironman runs never inherit Sandbox privileges.
2. **`internal/sim/bootstrap.go:37-54`**: Extend `LaunchOptions`:
   ```go
   type LaunchOptions struct {
       // Existing fields (:38-53) preserved unchanged...
       QuickStartPreset string // "" (Age 0), "age18_uni_trade", "age25_early_career", "age35_mid_family", "age50_late_pivot"
       ScenarioID       string // optional ID from packs/modern-2026/scenarios.yaml
       Ironman          bool   // locks single timeline; disables fork/switch/diff/switch_actor
   }
   ```
3. **Override Gating Fix (`internal/sim/bootstrap.go:575, 594` & `internal/sim/bootstrap_v131.go:43, 101`)**:
   Replace `mode == modern.LaunchModeCustomBirth` checks with helper `allowLaunchOverrides(mode string) bool { return mode == modern.LaunchModeCustomBirth || mode == modern.LaunchModeScenario }` so Scenario YAML manifests can deterministically specify `country_iso3`, `city_def_id`, `starting_cash_usd`, `family_wealth_class`, `ethnicity_override`, `religion_override`, and `religiosity_override` without flagging the actor as `Sandbox`.
4. **TUI Launch Screen (`internal/tui/model.go:270-277`, `internal/tui/modals.go:32-340`, `internal/tui/model.go:2239-2457`)**:
   - Add 3 top-level launch tabs on `RenderLaunchFork`: `[1] True Birth`, `[2] Custom / Sandbox`, `[3] Scenarios`, plus `[H] Hall of Fame` button.
   - Add `Model` fields:
     - `LaunchQuickStart string` (cycles `Age 0` / `Age 18` / `Age 25` / `Age 35` / `Age 50`; available in both `RandomBirth` and `CustomBirth`; locked when `ScenarioID != ""`).
     - `LaunchIronman bool` (`[Ctrl+I]` toggle; defaults `false` in Custom, optional in True Birth, forced `true` for ranked Scenario Medal runs).
     - `LaunchSeedInput string` + `LaunchSeedEditing bool` (`[Ctrl+S]` opens inline numeric/string seed editor: decimal `uint64` parsed directly via `strconv.ParseUint`, arbitrary UTF-8 string hashed deterministically via SHA-256 first 8 bytes LE -> rebuilds `sim.NewModernEngine(seed, cad)` on Enter; `[R]`/`[Ctrl+R]` retains random reroll).
     - Custom Birth inline parameter panel (sub-modal or collapsible drawer inside Sandbox mode so `80x24` stays clean):
       - `StartingAge` (`0` or `18..65`, synced with Quick-Start preset or direct `[Ctrl+A]` custom step).
       - `StartingCashUSD` (`Auto` `-1`, `$0`, `$5K`, `$25K`, `$100K`, `$500K`, `$2M`, `$10M` or direct numeric input).
       - `EthnicityOverride` (`Auto` + `statsdb.TopCountryEthnicities(selectedISO3, 12)` from `internal/statsdb/heritage.go:1787-1805`, reset to `""` whenever selected city's `CountryISO3` changes).
       - `ReligionOverride` (`Auto` + `modern.AllCanonicalReligions()` from `internal/domain/modern/religion.go:99-100`).
       - `ReligiosityOverride` (`Auto` / `secular` / `cultural` / `observant` / `devout`).
       - `RomanticOrientation` (`Auto` / `heteroromantic` / `homoromantic` / `biromantic` / `aromantic`).
   - Fix dynamic launch button label at `internal/tui/modals.go:233`: render `Begin Life (Age %d)` / `Начать жизнь (%d л.)` reflecting effective `StartingAge`, plus `[Ironman]` badge when armed.

### 1.2 Adult Quick-Start Presets (SFC-Conserved Provisioning)

#### Current Gap
`SpawnCharacter` (`internal/sim/bootstrap.go:562-857`) handles `StartingAge >= 18` minimally (cash, education scalar, completed secondary school, `JobBoardDefIDs`, `HousingRoommates`), leaving Age 25/35/50 characters with zero work history, zero degrees, zero pension accruals, zero family/partner, and zero Turn-0 chronicle (`bootstrap.go:806` only emits `modern.chron.born` when `startAge == 0`).

#### Specification (`internal/sim/quickstart.go`)
Define canonical deterministic presets in `internal/domain/modern/quickstart.go` and provision them inside `SpawnCharacter` via `e.applyQuickStartPreset(person, cc, city, famWealth, opts)` using isolated `qsRNG := kernel.SplitRNG(ws.Seed, "quickstart_v160", person.ID, ws.Clock.Tick)` (preserving Tick-0 `Age 0` RNG stream bit-identically):

| Preset ID | `StartingAge` | Education & Credentials | Career & Resume (`CareerHistory`) | Financial State (All SFC Transfers) | Household & Family |
| :--- | :---: | :--- | :--- | :--- | :--- |
| `age18_uni_trade` | `18` | Secondary completed (`Edu 48–62`), `SecondaryTrack` set (`stem`/`economics`/`trades`), `ScholarshipVoucherPct` sampled if high `Edu` + modest family | `JobBoardDefIDs` populated, `0` months prior track experience | `statsdb.SampleStartingWealth` from `cc.HouseholdPoolID` | `HousingParents` (if local parent alive) else `HousingRoommates`; living birth parents/siblings |
| `age25_early_career` | `25` | 1 earned degree (`bachelors` or `vocational` weighted by `cc.TertiaryEnrollRate` & `famWealth.Class`), valid `FacultyDef` + `SpecializationID`, optional deferred student loan (`PendingStudentLoans`) if US/UK/private tier | Employed at local city `KindFirm` matching faculty (`Rung 1–2`), `CareerHistory` seeded with `36m` (`PeakRung: 2`), `PensionContribMonthsByISO[cc.ISO3] = 36` | `3–6m` scaled local wages liquid cash + small retirement wrapper (`0.5x–1.5x` annual cap) transferred from `cc.HouseholdPoolID` | `HousingRent` (`Tier1BR`) with active `rent` contract or `HousingRoommates`; 1–2 work/alumni `RelFriend`/`RelColleague` contacts |
| `age35_mid_family` | `35` | Earned `bachelors` (or `masters` for `Affluent`/`Middle`), `Edu 64–82`; matching non-jurisdiction cert or local license if in regulated track | Employed at local `KindFirm` (`Rung 3`, `CareerHistory` `144m`, `PeakRung: 3`), `PensionContribMonthsByISO[cc.ISO3] = 144`, `PensionAvgRealWageByISO[cc.ISO3]` set | `6–12m` emergency cash + retirement wrapper balance (`3–5y` contributions) + either `HousingRent` (`Tier2BR`) or primary `KindProperty` + `LoanKindMortgage` (if `Middle`/`Affluent`/`UltraWealthy`) | Spawned `RelSpouse` (age `32–38`, employed, matching `PreferredTargetGender` & `IdentityFamilyLaw` check, `RelSpouse` symmetric strength `78`) + `1–2` `RelChild` entities (ages `2–9`, blended `BlendParentHeritage`), `HouseholdFinanceMode = proportional_split` |
| `age50_late_pivot` | `50` | Earned degree + `Edu 68–86` | Employed (`Rung 4`, `CareerHistory` `288m`, `PeakRung: 4`, `UnemployedMonths: 0`, high `JobSearchActive: false`), `PensionContribMonthsByISO[cc.ISO3] = 288` (vested in all 186 countries where `VestYears <= 20`) | `12–18m` liquid cash + seasoned `RetirementAccounts` balance (`10–15y` compounded real equity/bond return) + 1–2 equity/bond holdings (`CapPoolID`/`TreasuryID` SFC transfer) + owned primary `KindProperty` (partially amortized mortgage or paid-off) | Optional spouse + 1–2 teen/young-adult children (`ages 15–23`), aging parents (`ages 74–84`, `ParentCareMode` active hook); `Health` adjusted for age (`78–84`), `BioAgeOffsetYears = 0` |

- **SFC Invariant:** Every cash grant, retirement balance seed, property equity, equity share purchase, and mortgage principal originates via `ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID / e.CapPoolID / cc.TreasuryID, ...)` and ends with `ws.Ledger.VerifyConservation()`.
- **Turn-0 Chronicle Fix (`bootstrap.go:806-817`):** When `startAge > 0`, emit `modern.chron.quickstart_begin` (params: `Age`, `City`, `Country`, `Preset`) so Book Chronicle (`internal/chronicle`) and Desk Life Story never start blank.

### 1.3 Data-Driven Scenario Challenges (`packs/modern-2026/scenarios.yaml`)

#### Pack Schema & Loader Integration
- **Domain Structs (`internal/domain/modern/scenarios.go`, zero forbidden imports):**
  ```go
  type ScenarioObjectiveDef struct {
      ID              string      `yaml:"id" json:"id"`
      Kind            string      `yaml:"kind" json:"kind"` // "net_worth_usd" | "own_business_ev_usd" | "ipo_company" | "dynasty_generation" | "civic_rung" | "citizenships_count" | "survive_years" | "zero_convictions" | "zero_illicit_funds" | "bucket_completed" | "no_bankruptcy" | "custom_flag"
      Comparator      string      `yaml:"comparator,omitempty" json:"comparator,omitempty"` // ">=" (default) | "<=" | "=="
      TargetValue     float64     `yaml:"target_value" json:"target_value"`
      TargetISO3      string      `yaml:"target_iso3,omitempty" json:"target_iso3,omitempty"`
      Required        bool        `yaml:"required" json:"required"` // true = Win condition; false = Bonus/Medal tier trigger
      MedalTier       string      `yaml:"medal_tier,omitempty" json:"medal_tier,omitempty"` // "bronze" | "silver" | "gold"
      DeadlineAge     int         `yaml:"deadline_age,omitempty" json:"deadline_age,omitempty"`
      DeadlineTick    kernel.Tick `yaml:"deadline_tick,omitempty" json:"deadline_tick,omitempty"`
      LabelKey        string      `yaml:"label_key" json:"label_key"`
  }

  type ScenarioFailRuleDef struct {
      Kind     string `yaml:"kind" json:"kind"` // "any_conviction" | "any_illicit_funds" | "bankruptcy" | "death_before_win" | "emigrated_before_win" | "deadline_missed"
      LabelKey string `yaml:"label_key" json:"label_key"`
  }

  type ScenarioStartSpec struct {
      CountryISO3         string        `yaml:"country_iso3" json:"country_iso3"`
      CityDefID           string        `yaml:"city_def_id" json:"city_def_id"`
      StartingAge         int           `yaml:"starting_age" json:"starting_age"`
      StartingCashUSD     kernel.Amount `yaml:"starting_cash_usd" json:"starting_cash_usd"`
      StartingEducation   float64       `yaml:"starting_education,omitempty" json:"starting_education,omitempty"`
      FamilyWealthClass   string        `yaml:"family_wealth_class,omitempty" json:"family_wealth_class,omitempty"`
      QuickStartPreset    string        `yaml:"quick_start_preset,omitempty" json:"quick_start_preset,omitempty"`
      StorytellerPreset   string        `yaml:"storyteller_preset,omitempty" json:"storyteller_preset,omitempty"`
      InitialVisaKind     string        `yaml:"initial_visa_kind,omitempty" json:"initial_visa_kind,omitempty"` // e.g. "asylum"
      CitizenshipISO3     string        `yaml:"citizenship_iso3,omitempty" json:"citizenship_iso3,omitempty"`   // distinct from Residence CountryISO3 for refugee starts
      InitialMacroShock   string        `yaml:"initial_macro_shock,omitempty" json:"initial_macro_shock,omitempty"` // e.g. "credit_crisis"
      LockIronmanDefault  bool          `yaml:"lock_ironman_default,omitempty" json:"lock_ironman_default,omitempty"`
      FixedSeed           uint64        `yaml:"fixed_seed,omitempty" json:"fixed_seed,omitempty"` // 0 = player/random seed
      DisableAutopilot    bool          `yaml:"disable_autopilot,omitempty" json:"disable_autopilot,omitempty"`
  }

  type ScenarioDef struct {
      ID         string                 `yaml:"id" json:"id"`
      TitleKey   string                 `yaml:"title_key" json:"title_key"`
      SummaryKey string                 `yaml:"summary_key" json:"summary_key"`
      Difficulty string                 `yaml:"difficulty" json:"difficulty"` // "standard" | "hard" | "extreme"
      Category   string                 `yaml:"category" json:"category"`     // "mobility" | "macro" | "dynasty" | "civic" | "business"
      Start      ScenarioStartSpec      `yaml:"start" json:"start"`
      Objectives []ScenarioObjectiveDef `yaml:"objectives" json:"objectives"`
      FailRules  []ScenarioFailRuleDef  `yaml:"fail_rules,omitempty" json:"fail_rules,omitempty"`
  }
  ```
- **Loader (`packs/loader.go`):** Add `Scenarios map[string]modern.ScenarioDef` to `LoadedBundle` (`:170-188`), `ScenarioList() []modern.ScenarioDef` sorted by `ID`, `mergeOptionalYAML(fsys, path.Join(dir, "scenarios.yaml"), ...)` with duplicate-ID rejection (`:477`), and include `Scenarios: b.ScenarioList()` in `computeSimPackHash` (`:641-670`). `packs/embed.go:7` (`modern-2026/*.yaml`) automatically embeds `scenarios.yaml` with zero glob changes.
- **`packs/packcheck.go` Validation (`checkScenarios`):**
  - Verify `ID != ""`, `Difficulty` in `{standard, hard, extreme}`, `Start.StartingAge` in `[0, 80]`.
  - Verify `Start.CountryISO3` and `Start.CityDefID` exist in `DefaultFullEarthDataset()` (via `packcheck_sync.go`).
  - Verify `Start.InitialMacroShock` (if set) is a valid shock constant (`ShockEnergy`..`ShockHousingBust`).
  - Verify every `Objective.Kind` and `FailRule.Kind` belongs to the canonical switch enum (no dead strings).
  - Verify every scenario defines at least 1 `Required: true` win objective and valid EN/RU locale keys (`TitleKey`, `SummaryKey`, `Objective.LabelKey`, `FailRule.LabelKey`).
- **Four Canonical Launch Scenarios (`packs/modern-2026/scenarios.yaml`):**
  1. **`refugee_to_founder` ("Refugee to Founder", Hard):**
     - `Start`: `CitizenshipISO3: "SYR"` (Tier-4 passport + `DocumentedStatePersecution: true`), `CountryISO3: "DEU"`, `CityDefID: "modern:city:berlin"`, `InitialVisaKind: "asylum"`, `StartingAge: 22`, `StartingCashUSD: 150_000` (`$1,500`), `StartingEducation: 52`, `FamilyWealthClass: "extreme_poverty"`, `LockIronmanDefault: true`. Host German fluency starts at `15.0` (A1).
     - `Objectives`: Bronze (`own_business_ev_usd >= 500_000` / `$500K` EV + legal residency), Silver (`own_business_ev_usd >= 5_000_000` + `citizenships_count >= 2` German naturalization), Gold (`ipo_company >= 1` OR `own_business_ev_usd >= 50_000_000` before `DeadlineAge: 55`).
     - `FailRules`: `death_before_win`, `any_conviction`.
  2. **`high_fx_survivor` ("High-FX Survivor", Hard):**
     - `Start`: `CountryISO3: "TUR"`, `CityDefID: "modern:city:istanbul"`, `StartingAge: 25`, `QuickStartPreset: "age25_early_career"`, `StartingCashUSD: 300_000` (`$3,000`), `InitialMacroShock: "credit_crisis"`, `StorytellerPreset: "intense"`, `LockIronmanDefault: true`.
     - `Objectives`: Survive `20` years (`survive_years >= 20`) with `no_bankruptcy == 1`; Bronze (`net_worth_usd >= 250_000`), Silver (`net_worth_usd >= 1_000_000` without emigrating before year 10), Gold (`net_worth_usd >= 5_000_000` + `no_bankruptcy == 1`).
     - `FailRules`: `bankruptcy`, `death_before_win`.
  3. **`three_gen_dynasty` ("3-Generation Dynasty", Standard):**
     - `Start`: `CountryISO3: "DEU"` (with `Pflichtteil` forced heirship), `CityDefID: "modern:city:berlin"`, `StartingAge: 25`, `FamilyWealthClass: "working_class"`, `StartingCashUSD: 500_000` (`$5,000`), `LockIronmanDefault: true`.
     - `Objectives`: Reach `dynasty_generation >= 3` with continuous lineage (`len(DynastyLineage) >= 2`); Bronze (`net_worth_usd >= 1_000_000` in Gen 3), Silver (`net_worth_usd >= 10_000_000` + `heirloom_gen_count >= 3`), Gold (`net_worth_usd >= 50_000_000` + active `PrivateFoundationAccount` + `heirloom_gen_count >= 3`).
     - `FailRules`: `death_before_win` (only triggers when `len(eligibleHeirs) == 0` upon death).
  4. **`clean_hands_politician` ("Clean-Hands Politician", Extreme):**
     - `Start`: `CountryISO3: "USA"`, `CityDefID: "modern:city:nyc"`, `StartingAge: 28`, `StartingEducation: 72`, `StartingCashUSD: 1_500_000` (`$15,000`), `FamilyWealthClass: "middle_class"`, `LockIronmanDefault: true`.
     - `Objectives`: Bronze (`civic_rung >= 2` Mayor/MP + `zero_convictions == 1` + `zero_illicit_funds == 1`), Silver (`civic_rung >= 3` Senator/Minister + `zero_convictions == 1` + `zero_illicit_funds == 1`), Gold (`civic_rung >= 4` National Executive + `Reputation >= 75` + `zero_convictions == 1` + `zero_illicit_funds == 1` + `ScandalHeat <= 10`).
     - `FailRules`: `any_conviction`, `any_illicit_funds` (`CivicOffice.IllicitFundsTaken > 0 || pc.DirtyProceedsUSD > 0 || Syndicate.Rank > 0`), `death_before_win`.

#### Runtime State & Deterministic Evaluation
- **WorldState & Domain Component Separation:** `internal/kernel` MUST NOT import `internal/domain/modern` (`.golangci.yml:22-34`). Therefore, store scenario runtime state as a typed component `CompScenario = "modern:scenario"` on a canonical singleton pool entity `modern:pool:scenario` (`internal/domain/modern/scenarios.go`, registered in `modern.RegisterAll` at `components.go:1568-1598` — matching `CompMacroRegime` on `modern:pool:macro_regime` and `CompTechWaves` on `modern:pool:techwaves`), and store only primitive `IronmanMode bool` (`json:"ironman_mode,omitempty"`) and `WorldOriginEpoch int` (`json:"world_origin_epoch,omitempty"`) on `kernel.WorldState`. This keeps `internal/kernel` 100% domain-agnostic.
- **`ScenarioRuntimeComponent` (`CompScenario = "modern:scenario"`, schema v1):**
  ```go
  type ScenarioRuntimeComponent struct {
      ScenarioID      string      `json:"scenario_id"`
      Status          string      `json:"status"` // "active" | "won" | "failed"
      BestMedal       string      `json:"best_medal,omitempty"` // "" | "bronze" | "silver" | "gold"
      CompletedObjIDs []string    `json:"completed_obj_ids,omitempty"`
      StartedTick     kernel.Tick `json:"started_tick"`
      ResolvedTick    kernel.Tick `json:"resolved_tick,omitempty"`
      FailReasonKey   string      `json:"fail_reason_key,omitempty"`
      VerifiedIronman bool        `json:"verified_ironman,omitempty"`
      EverBankrupt    bool        `json:"ever_bankrupt,omitempty"`
      EverConvicted   bool        `json:"ever_convicted,omitempty"`
      EverIllicit     bool        `json:"ever_illicit,omitempty"`
      EverEmigrated   bool        `json:"ever_emigrated,omitempty"`
  }
  ```
- **Evaluation Hook:** Evaluate scenario objectives deterministically once per tick at the end of `Engine.StepOneTick()` (`internal/sim/engine.go:229`, right after `Clock.Tick = nextTick` and `VerifyConservation()`, before returning `TickResult`) via `e.evaluateScenarioProgress()` (zero RNG calls). On first medal upgrade or `active -> won/failed` transition:
  - Emit a localized Chronicle milestone (`modern.chron.scenario_medal` / `modern.chron.scenario_won` / `modern.chron.scenario_failed`).
  - Surface an interactive Scenario Completion banner/modal on TUI (player may continue playing for higher medals or finish and archive to Hall of Fame).

### 1.4 Ironman Mode Enforcement

Ironman is enforced at **three independent defense-in-depth layers** so neither TUI shortcuts nor direct Engine/Storage calls can bypass it:
1. **Kernel & Engine Layer (`internal/kernel/state.go`, `internal/sim/commands_social.go:1718-1755`):**
   - `ws.IronmanMode = opts.Ironman` set strictly at `SpawnCharacter` (`bootstrap.go:542`) and immutable thereafter (no command exists to toggle it off).
   - `switchActorHandler.Plan` (`commands_social.go:1720`) returns `ActionBlockedError{Status: wire.ActionStatusSandboxOnly}` when `state.IronmanMode` is true.
   - `Engine.IsIronman() bool` returns `e != nil && e.State != nil && e.State.IronmanMode`.
2. **Storage Layer (`internal/storage/timeline.go:253-284`):**
   - `TimelineMeta` adds `IsIronman bool`, `ScenarioID string`, `QuickStartPreset string`, `WorldEpochYear int`.
   - `TimelineStore.ForkTimeline(...)` rejects any fork whose parent timeline has `parent.IsIronman == true` with sentinel `ErrIronmanForkForbidden`.
   - When `IsIronman == true`, `TimelineStore` writes only forward-progressing head keyframes (tagging the timeline `is_ironman = 1`) and refuses loading any tick `< head_tick` for interactive resume (`ErrIronmanRewindForbidden`).
3. **TUI Layer (`internal/tui/model.go`, `internal/tui/hud.go`, `internal/tui/views.go`, `internal/tui/diff.go`, `internal/sim/queries_actions.go:3286-3309`):**
   - `Model.IsSandboxMode()` returns `false` whenever `m.Engine.IsIronman()`.
   - `ForkTimeline()` (`model.go:3986`), `SwitchNextTimeline()` (`model.go:4026`), and `OpenTimelineDiff()` (`diff.go:15`) immediately fail with localized `"ui.ironman.locked"` banner.
   - `RenderHUD` (`hud.go:253-263`) renders a distinct `[Ironman]` / `[IM]` pill (or `[Scenario: <Medal>]`) in place of `[Sandbox]`.
   - Autosave on exit (`q` / `ctrl+c`) and on every turn commit flushes the single Ironman timeline via `TimelineStore.RecordTurn` + `SaveKeyframeSync` (on exit/death/succession), preventing Alt+F4 save-scumming of resolved tick outcomes.
   - **Verification Seal (`VerifiedIronman`):** Marked `true` in `hall_of_fame` iff `ws.IronmanMode == true && timeline.ParentID == "" && packSimHash == embeddedCanonicalHash && !usedCustomPackDir`.

### 1.5 SQLite-Backed Hall of Fame / Past Lives Archive

- **Persistence Location:** `hall_of_fame` table inside `<dataDir>/state/timelines.sqlite` (Schema v3; survives across new games and sessions because `timelines.sqlite` is user-scoped under `$XDG_DATA_HOME/worldline/state/timelines.sqlite` or `--data-dir`).
- **Auto-Recording Triggers:**
  1. Active actor death (`!actor.Alive`, triggered once idempotently via `RecordPastLife` when `ShowEndScreen` opens or `RunHeadless` finishes).
  2. Voluntary retirement + succession (`CmdPassToHeir` archives the retiring predecessor automatically before switching `ActiveActorID`).
  3. Scenario Victory / Failure (updates existing `hall_of_fame` row for `(timeline_id, actor_entity_id)` via `ON CONFLICT(timeline_id, actor_entity_id) DO UPDATE` so upgrading from Bronze -> Gold updates the archived record without duplicates).
- **Stored Summary Metrics (see §4.1 DDL):** `id`, `timeline_id`, `actor_entity_id`, `full_name_en`, `full_name_ru`, `birth_country_iso3`, `birth_city_def_id`, `final_country_iso3`, `final_city_def_id`, `birth_year`, `end_year`, `age_years`, `outcome` (`deceased` | `retired` | `scenario_won` | `scenario_failed`), `death_cause_key`, `launch_mode`, `quick_start_preset`, `scenario_id`, `scenario_medal`, `is_ironman`, `verified_ironman`, `seed`, `dynasty_generation`, `final_net_worth_usd`, `peak_net_worth_usd`, `peak_career_def_id`, `peak_civic_rung`, `bucket_completed`, `bucket_total`, `chronicle_highlights_json`, `world_snapshot_tick`, `archived_at`.
- **TUI Hall of Fame Modal (`internal/tui/hall_of_fame_modal.go`):**
  - Entrypoints: Launch Screen `[H]`, End Screen `[H]`, Actions Hub `sys:hall_of_fame`.
  - Filter pills: `[All] [Ironman] [Scenarios] [Dynasties]`.
  - Sort keys: `[1] Net Worth`, `[2] Age`, `[3] Generation`, `[4] Recent`, `[5] Scenario Medal`.
  - Borderless table (`NewBorderlessTable`) inside `ScrollablePane` + expandable right/bottom RailCard detail showing biography highlights, badges (`[Ironman ✓]`, `[Gold]`, `[Gen 3]`), and direct action `[W] New Life in This Evolved World` (if the corresponding timeline keyframe still exists in `timelines.sqlite`).

### 1.6 "New Life in Evolved World" (`2070+` / Persistent World Continuation)

#### Problem Solved
Today `RestartNewLife()` (`internal/tui/endscreen.go:94-194`) discards the entire evolved world and spins up a fresh Tick-0 (2026) `NewModernEngine`. Players who build a 50-year world with mature `TechWaves` (`ai_automation`, `clean_energy`, `biotech_longevity`, `orbital_defense` — `internal/systems/techwaves/system.go:24-64`), shifted CPI/FX/sovereign rates, active climate/macro regimes, and promoted SimLOD cities cannot start a fresh unrelated life inside that evolved future world.

#### Exact Mechanics (`Engine.SpawnNewLifeInEvolvedWorld(opts LaunchOptions) (kernel.EntityID, error)`)
1. **Command / Engine Entrypoint (`internal/sim/bootstrap_evolved.go`):**
   - Callable from End Screen `[W: New Life in Evolved World]` (available anytime a life ends or retires, highlighted when `ws.Clock.Year(ws.Clock.Tick) >= 2070` — `Tick >= 528` — and also available at any `Tick >= 12` or loaded from an archived `hall_of_fame` timeline keyframe).
   - Also supports a CLI/Launch quick preset `--evolve-to-year=2070` (or Launch Screen toggle `World Era: 2026 | 2070 (Evolved)` which runs a fast headless world-only advance of `528` ticks — measured at `~0.18s` via [`PERFORMANCE_AND_PERSISTENCE_SPEC.md`](PERFORMANCE_AND_PERSISTENCE_SPEC.md) — with `ActiveActorID == 0` so macro, CPI, FX, TechWaves, and SimLOD evolve deterministically before spawning the player).
2. **State Preservation vs Reset Contract:**
   - **PRESERVED (World State):** `ws.Clock.Tick` (e.g., `528+` = year `2070+`), all `KindCountry` (CPI, GDP, Inflation, PolicyRate, TaxRates, RulingCoalition, NextElectionTick), all `KindCity` (Population, PropertyIndex, RentIndex, ActiveDisasters), all `KindMarket` (evolved prices, histories, IPO listings), all `KindFirm`/`KindBusiness`, `MacroRegimeComponent`, `TechWavesComponent` (`GlobalLongevityYears`, mature waves), `SimLODComponent`, `ws.Ledger` (all existing balances & FX rates), `ws.CurrencyEpoch`, `ws.RedenomFactor`, and all prior `KindPerson` entities (now autonomous background NPCs / historical figures).
   - **CLEARED (Previous Protagonist Transient Buffers):** `ws.Opportunities = nil`, `ws.PendingInterrupts = nil`, `ws.StoryletCooldowns = make(map[string]kernel.Tick)`, `ws.Focus = kernel.FocusRecover`.
   - **PRESERVED ARCHIVE:** Prior protagonist's `Chronicle` remains archived in `chronicle_archive` under the old `actor_id` (`migrations.go:79`), so the new unrelated character starts with a clean personal Life Story while World News continues uninterrupted.
3. **Evolved-World Scaling on Spawn (`SpawnCharacter` CPI/Redenom Awareness):**
   - **CRITICAL BUG PREVENTION:** In existing `bootstrap.go:569, 575-582, 695-699, 1444-1655`, `SpawnCharacter` and `fundBirthParents` use unscaled `city.MedianFormalWage` (stored in 2026 real minor units) directly for `SampleStartingWealth`, `SampleFamilyWealth`, `homeCost`, and parent salaries. At Tick 0 (`CPI = 1.0`, `Redenom = 1.0`) that is exact, but at Year `2070` (`Tick = 528`, `CPI = 2.8–15.0` or post-redenomination), unscaled 2026 wages would spawn an impoverished character in a 2070 world.
   - **Fix:** In `SpawnCharacter` (`bootstrap.go:569-602`) and `fundBirthParents` (`bootstrap.go:1444-1755`), scale base wages via `modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])` and scale `StartingCashUSD` via `modern.ScaleUSDReal2026ToLocal(opts.StartingCashUSD, modern.USCPIIndex(ws, e.Components), fx)` when `ws.Clock.Tick > 0`. At `Tick == 0`, `CPIIndex == 1.0`, `RedenomFactor == 1.0`, and `USCPIIndex == 1.0`, so **Tick-0 output remains 100% bit-identical** (zero `TestDeterminism` drift).
   - Also set `prop.BaselinePropertyIndex = city.PropertyIndex` and `prop.BaselineCPIIndex = cc.CPIIndex` (instead of hardcoded `1.0` at `bootstrap.go:1548-1549`) for parental homes spawned in evolved worlds.
   - Ensure `cc.HouseholdPoolID` transfers continue using `allowOverdraft=true` (`bootstrap.go:696, 1452`), preserving exact zero-sum SFC conservation.
   - Set `pc.DynastyGeneration = 1`, `pc.DynastyFounderID = person.ID`, `pc.DynastyFoundedTick = ws.Clock.Tick`, `pc.WorldOriginYear = ws.Clock.Year(ws.Clock.Tick)`, and emit `modern.chron.born_evolved_world` recording current year and mature tech waves.
   - Increment `ws.WorldOriginEpoch++` and ensure `birthRNG := kernel.SplitRNG(ws.Seed, "coming_of_age", kernel.EntityID(ws.WorldOriginEpoch), ws.Clock.Tick)` produces unique identities even if spawned at the same tick.

---

## 2. Pillar B — Interactive Decision Planners (Read-Only Projections on Unified UI-Kit)

### 2.1 Architectural Contract & Unified UI-Kit Composition
- **Strict Read-Only Invariant:** Every planner query lives in `internal/sim/queries_planners.go` and takes read-only parameters, **never** calling `ws.RNG`, `SetComponent`, `ws.Ledger.Transfer`, or `PromoteCityToActive`. Enforced by a unit test comparing `EncodeSnapshot()` bytes before and after running all 3 planners.
- **Tick-Keyed Memoization:** Aligns with [`PERFORMANCE_AND_PERSISTENCE_SPEC.md`](PERFORMANCE_AND_PERSISTENCE_SPEC.md) P1.1 — TUI caches planner DTOs keyed by `(ActiveTimelineID, Tick, cmdSeq, Lang, DisplayCurrency, MeasurementUnits, filterHash)` so cursor movement and scrolling perform zero recomputation.
- **Unified UI-Kit Primitives (`internal/tui/widgets.go`, `viewport_pane.go`, `styles.go`, `textwrap.go`):**
  - All 3 planners share a single modal shell (`renderPlannerShell` built on the `v1.0.2` UI-Kit `Modal` contract):
    - Header: Title + active filter/mode chips + `[Tab: Min]` (`ui.dock.minimize_btn`) via `joinLeftRightOpt`.
    - Filter/Control Strip: Interactive clickable pills (`m.addHit`) with `[1..9]`/`[F]`/`[S]`/arrow toggles.
    - Body: `NewBorderlessTable` (`widgets.go:18-97`), `RenderMeter` (`widgets.go:152-210`), `RenderRailCard` (`widgets.go:213-254`), and `RenderScrollablePane` (`viewport_pane.go:41-127`) with `registerPaneHits` + `registerPaneRect` for wheel scrolling and mouse selection.
    - Footer: `Theme.RuleLine` + clickable action buttons + keyboard hints, verified across `120x36` (Wide), `100x30` (Standard), and `80x24` (Compact stacked cards / narrow-table fallback).
    - Minimizable to the `[1] Life` Opportunities Dock (`[Tab]`) and preserves full Russian ЙЦУКЕН parity via `NormalizeKey` (`internal/tui/keymap.go:25-80`).

### 2.2 Planner 1 — 186-Country Visa & Relocation Matrix

#### Query Contract (`internal/sim/queries_planners.go`)
```go
type VisaMatrixFilter struct {
    SearchQuery    string // EN/RU country name or ISO3 substring
    AccessFilter   string // "all" | "free_move" | "eligible_now" | "dnv" | "golden_visa" | "asylum"
    LanguageFilter string // "all" | "fluent_b1" | "english_friendly"
    TaxFilter      string // "all" | "zero_pit" | "territorial" | "expat_flat"
    COLBand        string // "all" | "low" (<0.70) | "mid" (0.70..1.20) | "high" (>1.20)
    RightsFilter   string // "all" | "marriage_equal" | "lgr_accessible" | "competitive_civic" | "safe_expr"
    AffordableOnly bool   // true -> CanAffordUpfront == true
    SkillFitOnly   bool   // true -> actor meets skilled visa education/degree baseline or DNV/ICT
    SortBy         string // "access" | "col_asc" | "wage_desc" | "tax_asc" | "upfront_asc" | "nat_years"
}

type VisaMatrixRow struct {
    ISO3                string
    CountryName         string
    Region              string
    RepCityDefID        string // capital or highest-pop promoted city in country
    RepCityName         string
    Currency            kernel.ResourceID
    VisaStatus          string // home | domestic | free_move | active_visa | visa_required | sanctioned
    VisaStatusText      string
    BestVisaKind        string
    BestVisaText        string
    BestVisaOddsPct     int    // deterministic analytical odds via ComputeSkilledVisaOdds / ComputeDNVVisaOdds / 100
    DNVEligible         bool
    GoldenVisaMinUSD    kernel.Amount
    GoldenVisaRE        bool
    DualCitAllowed      bool
    NaturalizationYears int
    UpfrontCostText     string
    UpfrontCostUSD      kernel.Amount
    CanAffordUpfront    bool
    COLMult             float64
    RepWageUSD          kernel.Amount
    RepWageText         string
    PITRate             float64
    CGTRate             float64
    TaxRegimeKey        string // zero_pit | territorial | expat_flat | worldwide
    ExpatRegimeText     string // e.g. "Beckham 24%/6y", "IFICI 20%/10y", "Zero PIT"
    HostLangName        string
    HostLangCEFR        string
    EnglishTier         string
    CivicTrack          string
    CivicTrackText      string
    SameSexUnionTier    modern.SameSexUnionTier
    GenderLGR           modern.GenderLGRTier
    SafeExpression      bool
    IsPromoted          bool
}

type VisaMatrixView struct {
    Passports      []string
    TotalCountries int
    MatchedCount   int
    Filter         VisaMatrixFilter
    Rows           []VisaMatrixRow
}

func (e *Engine) QueryVisaMatrix(lang string, f VisaMatrixFilter) VisaMatrixView
```

#### Data Sources & Exact Computation
- Iterates all `186` countries from `SimLODComponent.Countries` (`internal/domain/modern/components.go:1369-1439`), overlaying live `KindCountry` / `CountryComponent` state whenever `lc.Promoted && lc.EntityID != 0` so promoted countries reflect real-time CPI, FX, taxes, sanctions, and coalitions.
- Representative city per country: prefers the promoted active city (highest population) or capital `SimLODCity`, falling back to highest-population non-synthetic `SimLODCity`.
- Calls existing zero-RNG domain helpers directly (zero duplicated rules):
  - `e.EstimateCityMobilityQuote(ws, ws.ActiveActorID, tgt)` (`internal/sim/queries_migration.go:176-390`) for `VisaStatus`, `BestVisaKind`, `MoveCostLocal`, `VisaFeeLocal`, `EstExitTaxLocal`, `TotalUpfrontLocal`, `CanAffordUpfront`, `HostLangID`, `HostLangFluency`.
  - `modern.CountryMobilityProfileForISO(iso, gdp)` (`internal/domain/modern/mobility_v140.go:147-250`) for `DualCitizenshipAllowed`, `NaturalizationYears`, `GoldenVisaMinUSD`, `GoldenVisaAllowRealEstate`.
  - `modern.DigitalNomadPolicyForISO(iso, repWageUSD)` (`internal/domain/modern/mobility_v142.go:121-156`) for DNV eligibility.
  - `modern.AutoExpatTaxRegimeForArrival(iso, sectorID, edu, bestVisaKind)` + `modern.IsZeroPITISO` + `modern.IsTerritorialTaxISO` + `modern.ExpatRegimeKeyForISO` (`mobility_v142.go:30-62, 185-284`).
  - `modern.IdentityFamilyLawFor(iso)` (`internal/domain/modern/identity_family_law.go:144-344`) for `UnionTier`, `GenderLGR`, `PublicExpressionRestricted`.
  - `modern.CountryLanguageProfileForISO(iso)` (`languages_v140.go`) for `EnglishTier`.
  - `modern.EffectiveCountryCivic(cc)` (`civic.go`) for `CivicTrack`.
- **Interactive TUI Integration (`internal/tui/visa_matrix_modal.go`):**
  - Entrypoints: `[3] People & World -> World` toolbar `[X: Visa Matrix]` (free key on `handleWorldKey` `model.go:3729-3790`), `MobilityModal` `[M: 186-Country Matrix]`, Actions Hub `world:visa_matrix`.
  - Live filter bar (cycles via hotkeys `[1] Access`, `[2] Tax`, `[3] COL`, `[4] Lang`, `[5] Rights`, `[6] Affordable`, `[S] Sort`, `[/]` text filter).
  - Row actions: `[Enter]` opens `MobilityModal(row.ISO3)` to apply for visa/language; `[C]` adds `row.RepCityDefID` to City Side-by-Side Comparison; `[P]` opens `PromoteAndRelocate` Action Preview directly when `VisaStatus` allows entry.

### 2.3 Planner 2 — City Side-by-Side Comparison (2–3 Cities)

#### Query Contract (`internal/sim/queries_planners.go`)
```go
type CityComparisonCol struct {
    CityDefID             string
    CityID                kernel.EntityID // 0 if SimLOD cohort
    CityName              string
    CountryISO3           string
    CountryName           string
    IsCurrentHome         bool
    IsPromoted            bool
    Currency              kernel.ResourceID
    // Wages & Purchasing Power
    MedianWageLocalText   string
    MedianWageDisplayText string
    EstRoleNetMonthlyText string // actor's current/expected role salary post-tax in DisplayCurrency
    EstRoleNetMonthlyUSD  kernel.Amount
    // Housing & Cost of Living
    COLMult               float64
    COLDeltaPct           float64
    RentIndex             float64
    EstMonthlyRentText    string // 1BR or actor's current HousingTier + nomad surcharge if DNV
    EstMonthlyLivingText  string // EstimateMonthlyLivingCostWithHousehold projection
    EstMonthlySurplusText string
    EstMonthlySurplusUSD  kernel.Amount
    // Taxes
    PITRate               float64
    EffectivePITRate      float64 // reflects AutoExpatTaxRegimeForArrival / ZeroPIT / Territorial / US CBT residual
    CGTRate               float64
    TaxRegimeSummary      string
    EstExitTaxFromHereText string
    // Healthcare & Safety
    HealthcareRegimeText  string
    HealthcareOOPPct      float64
    PaidSickTierText      string
    LifeExpectancy        float64
    HomicidePer100K       float64
    // 6-Channel Climate & Natural Hazards (Schema v3)
    SeismicAnnualPct      float64
    CycloneAnnualPct      float64
    FloodAnnualPct        float64
    DroughtHeatAnnualPct  float64
    CoastalTsunamiRisk    bool
    BuildingResilience    float64
    CompositeHazardScore  float64 // 0..100 normalized annual shock index
    ActiveDisasterText    string
    // Mobility, Distance & Timezone
    DistanceText          string
    DistanceKm            float64
    TZDiffHours           int
    TZStressNote          string // from TimezoneDesyncPenalty
    VisaStatusText        string
    BestVisaText          string
    TotalUpfrontText      string
    HostLangSummary       string // e.g. "German (B1 52%)"
}

type CityComparisonView struct {
    BaselineCityDefID string
    Columns           []CityComparisonCol // len 2..3 (slot 0 defaults to actor's ResidenceCity)
}

func (e *Engine) QueryCityComparison(lang string, cityDefIDs []string) CityComparisonView
```

#### Calculation Parity & Pure Projection Details
- Accepts `2` or `3` `cityDefID`s (deduplicated; if `< 2` supplied, auto-fills slot 0 with `pc.ResidenceCityID` and slot 1 with currently selected `CityCursor` city or top global hub).
- Resolves each city from either active `KindCity` + `KindCountry` OR `SimLODCity` + `SimLODCountry` into a unified read-only `(CityComponent, CountryComponent)` snapshot struct (zero entity mutation).
- **Rent & Living Projection:** Invokes `household.EstimateMonthlyLivingCostWithHousehold(ws, projCity, projCC, projPC, false, sharedHousing, agg)` (`internal/systems/household/system.go:1376`) directly on the read-only stack-allocated `projCity`/`projCC` structs — guaranteeing bit-identical monthly rent and living estimates to the real household engine.
- **Net Wage & Tax Parity:** Computes estimated gross monthly wage for the actor's active `CareerDef.WageMult` (or `1.0` median formal wage if unemployed/child) scaled by `modern.ScaledNominalAmount(projCity.MedianFormalWage, projCC.CPIIndex, redenom)`, applies `modern.AutoExpatTaxRegimeForArrival` + church tax (`ComputeMonthlyChurchTax`) + US Citizenship-Based FEIE/FTC residual (`world_helpers.go:511-559` extracted into a pure read-only helper `modern.EstimateIncomeTaxBreakdown(...)` shared by both `WithholdIncomeTaxForIncome` and `QueryCityComparison`/`QueryTaxFIRESimulation`).
- **TUI (`internal/tui/city_compare_modal.go`):**
  - Entrypoints: `[3] People & World -> World` `[C: Compare Cities]`, `GlobalSearchModal` (`[Ctrl+D]` or `[Tab]` pin city to compare), `VisaMatrixModal` `[C]`, Actions Hub `world:city_compare`.
  - Slot management: `[1]/[2]/[3]` opens inline 1,116-city picker for that slot; `[X]` clears slot 3; `[Enter]` triggers `Relocate` / `PromoteAndRelocate` preview for the focused comparison column; `[V]` opens `MobilityModal` for that column's ISO3.
  - Layout: Wide (`>=100` cols) renders a 3-column or 4-column `NewBorderlessTable` (`Metric | City A | City B | City C`) with delta color highlighting (green = strictly better than baseline City A, red = worse); Compact (`80x24`) renders 2 columns side-by-side with `[Left/Right]` column paging across slots 2 & 3.

### 2.4 Planner 3 — Tax & FIRE Simulator

#### Query Contract (`internal/sim/queries_planners.go`)
```go
type TaxFIRESimParams struct {
    SWRPct              float64       // 3.0, 3.5, 4.0 (default), 4.5
    ExpectedRealReturn  float64       // 0.04, 0.05 (default), 0.06, 0.07 (annual real return)
    AnnualSpendOverride kernel.Amount // 0 = derive from QueryCashflow essential outflow * 12 (in USD minor units)
    MonthlySaveOverride kernel.Amount // 0 = derive from max(QueryCashflow.NetMonthlySurplus, 0) (in USD minor units)
    WrapperStrategy     string        // "max_wrapper" (default) | "taxable_only" | "balanced_50_50"
    CompareISO3s        []string      // up to 2 alternative tax-residency ISO3s (e.g. ["ARE", "PRT"])
    AssumeExpatRegime   bool          // true = apply AutoExpatTaxRegimeForArrival for candidate ISO3s
    IncludeStatePension bool          // true = offset required FIRE drawdown after StatRetireAge via vested/projected pension
}

type FIREJurisdictionRow struct {
    ISO3                  string
    CountryName           string
    IsCurrent             bool
    TaxRegimeLabel        string // e.g. "Beckham 24% (6y)", "Territorial 0%", "Worldwide 36%"
    EffectiveIncomeTaxPct float64
    USResidualTaxPct      float64 // non-zero if USA citizen without full FEIE/FTC shelter
    EffectiveCGTPct       float64
    CGTExemptHoldMonths   int
    WrapperName           string
    WrapperTaxTreatment   string // "EET" | "TEE" | "None"
    WrapperAnnualCapUSD   kernel.Amount
    WrapperMatchPct       float64
    AnnualTaxSavingsUSD   kernel.Amount // delta vs current residence
    ExitTaxAndControlsUSD kernel.Amount // one-time relocation tax friction from current residence
    BreakEvenYears        float64       // ExitTaxAndControlsUSD / AnnualTaxSavingsUSD (0 if <=0 friction; -1 if never)
    ProjectedFIREAge      int           // -1 if unreachable before age 90
    ProjectedYearsToFI    float64
    ProjectedNWAtAge65USD kernel.Amount
}

type FIREMilestonePoint struct {
    AgeYears          int
    PortfolioUSD      kernel.Amount
    WrapperBalanceUSD kernel.Amount
    TaxableBalanceUSD kernel.Amount
    AnnualPassiveUSD  kernel.Amount // Portfolio * SWR + eligible state pension
    TargetSpendUSD    kernel.Amount
    FIProgressPct     float64       // 0..100+
}

type TaxFIRESimView struct {
    Params                  TaxFIRESimParams
    CurrentAge              int
    CurrentInvestableUSD    kernel.Amount // liquid + equities + bonds + CDs + offshore + retirement wrappers
    CurrentRetWrapperUSD    kernel.Amount
    AnnualSpendUSD          kernel.Amount
    AnnualSavingsUSD        kernel.Amount
    FIRENumberGrossUSD      kernel.Amount // AnnualSpendUSD / (SWRPct / 100)
    FIRENumberNetPensionUSD kernel.Amount // reduced by PV/offset of projected State Pension at StatRetireAge
    StatePensionAnnualUSD   kernel.Amount // from EstimateMonthlyStatePensionBreakdown at StatRetireAge
    StatePensionStartAge    int
    ProjectedFIREAge        int           // -1 if unreachable <= 90
    ProjectedYearsToFI      float64
    WrapperTaxAlphaUSD      kernel.Amount // projected lifetime tax saved by max_wrapper vs taxable_only at FIRE age
    IsUSCitizen             bool
    USFEIECapUSD            kernel.Amount
    Milestones              []FIREMilestonePoint // 5-year intervals from CurrentAge to min(max(FIREAge+15, 75), 90)
    Jurisdictions           []FIREJurisdictionRow
}

func (e *Engine) QueryTaxFIRESimulation(lang string, params TaxFIRESimParams) TaxFIRESimView
```

#### Exact Financial Projection Formulas (Deterministic, Zero RNG)
1. **Baseline Inputs:** Derived directly from live `e.QueryCashflow(lang)` (`internal/sim/queries_cashflow.go:41-483`), `e.QueryRetirement(lang)` (`internal/sim/queries_retirement.go:91-261`), `modern.EstimateTotalRetirementBalanceUSD` (`pension.go`), and investable holdings (liquid cash + equities + sovereign bonds + CDs + offshore balance, converted via `ws.Ledger.FXRates` into USD cents).
2. **Pure Tax Extractor (`internal/domain/modern/tax_projection.go`):** Extract the rate/FEIE/FTC/church-tax math from `WithholdIncomeTaxForIncome` (`world_helpers.go:459-575`) and `ComputeCapitalGainsTaxSplitWithHolding` (`mobility_v142.go:328-394`) into pure side-effect-free functions `EstimateIncomeTaxBreakdown` and `EstimateCapitalGainsTaxBreakdown`, so both live settlement and the simulator stay 100% single-source-of-truth.
3. **Year-by-Year Compounding & Wrapper Optimization (`CurrentAge .. 90`):**
   - Each simulated year `y`:
     - Allocate `annualSavings` between the jurisdiction's active `RetirementAccount` wrapper (up to `AnnualWrapperCapLocalWithCPI` converted to USD, adding employer/state `WrapperMatchRate` up to match ceiling; `EET` adds pre-tax gross-up `1 / (1 - effPIT)` and taxes drawdown at `effPIT * 0.80`; `TEE` contributes post-tax with `0%` exit drag) and taxable brokerage (annual dividend/turnover tax drag modeled at `0.25 * r_real * effCGT` unless `EqCGTExemptMonths > 0` or foreign-passive-exempt expat/territorial regime applies).
     - Compound real balances by `(1 + ExpectedRealReturn)` (clamped `[0.01, 0.12]`).
     - At age `>= pol.StatRetireAge`, add projected state pension `EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pol.StatRetireAge) * 12` (converted to USD).
     - `FIREAge` is the first age where `PortfolioUSD * (SWRPct/100) * (1 - effectiveWithdrawalTaxRate) + StatePensionActiveUSD >= AnnualSpendUSD`.
     - Compute `WrapperTaxAlphaUSD` by running the same loop under `taxable_only` and taking `MaxWrapperNW - TaxableOnlyNW` at `min(max(FIREAge, CurrentAge+15), 65)`.
4. **Cross-Border Tax Residency Comparison:**
   - Evaluates current tax residency + up to 2 user-selectable ISO3s (defaults: `ARE` [Zero PIT/Territorial] and `PRT` or `SGP` [Expat/Provident hub], user-editable via `[J]` country picker across all 186 countries).
   - Computes exact one-time departure cost = `ExitTax` (`15%` above `fromCC.ExitTaxThreshold`, `queries_migration.go:333-345`) + `CapitalControlRate` levy (`queries_migration.go:346-353`) + move/visa fee, and divides by `AnnualTaxSavingsUSD` to produce exact `BreakEvenYears`.
   - Explicitly flags US citizens (`HasCitizenship(pc, citISO, "USA")`) with live `FEIEAnnualCapUSD` and residual US tax so players immediately see why moving to a 0% PIT jurisdiction still carries US CBT residual above the FEIE cap and on capital gains.
5. **TUI (`internal/tui/tax_fire_modal.go`):**
   - Entrypoints: `[2] Career & Money -> Cashflow` `[F: Tax & FIRE Sim]` (`cashflow_view.go:14-41`, adding `TabCashflow` dispatch at `model.go:1775`), `RetirementModal` `[F: FIRE Planner]`, Actions Hub `biz:tax_fire_sim`.
   - Controls: `[1/2]` SWR (`3.0–4.5%`), `[3/4]` Real Return (`4–7%`), `[W]` Wrapper Strategy cycle, `[P]` Toggle State Pension offset, `[E]` Toggle Expat Tax Regime assumption, `[J]` Change comparison countries, `[+/-]` Adjust target annual spend (`±10%`).
   - Renders FIRE KPI header + `RenderMeter` progress bar + `NewBorderlessTable` for 5-year compounding trajectory + `NewBorderlessTable` for 3-jurisdiction tax/break-even comparison inside `ScrollablePane`.

---

## 3. Pillar C — Cross-Platform Commercial Distribution & Binary Code-Signing Pipeline

### 3.1 Target Release Pipeline Topology (`.github/workflows/release.yml`)

Current `.github/workflows/release.yml` (`lines 1-220`) builds 6 unsigned static binaries (`linux/{amd64,arm64}`, `darwin/{amd64,arm64}`, `windows/{amd64,arm64}`) into `.tar.gz`/`.zip`, computes `SHA256SUMS.txt`, and publishes a GitHub Release via `softprops/action-gh-release@v3`.

`v1.6.0` upgrades the DAG into 6 clean stages with zero duplicate builds:

```
resolve-tag -> verify (verify.yml) -> package (linux / macos+sign+notarize / windows+sign)
                                            |
                                            v
                                  attest-and-publish (SBOM + SLSA + GitHub Release)
                                            |
                    +-----------+-----------+-----------+-----------+-----------+
                    v           v           v           v           v           v
              publish-brew  publish-scoop publish-winget publish-aur publish-itch publish-steam
```

- **Legal Packaging Parity (`v1.0.4`):** Every archive copies `README.md`, `CHANGELOG.md`, `LICENSE`, `NOTICE`, and `THIRD_PARTY_NOTICES.md` into `dist/<folder>/` (updating `release.yml:86, 111, 139`).
- **Graceful Secret/Dry-Run Gating:** Every signing and downstream distribution job checks an explicit repository variable/secret gate (e.g., `vars.ENABLE_MACOS_SIGNING == 'true'`, `vars.ENABLE_WINDOWS_SIGNING == 'true'`, `vars.ENABLE_DIST_HOMEBREW == 'true'`, etc.) and supports `workflow_dispatch` input `dry_run: boolean` so the entire pipeline can be validated end-to-end on tag/RC runs without accidentally pushing live store packages. Prereleases (`needs.resolve-tag.outputs.prerelease == 'true'`) NEVER push to stable Homebrew/Scoop/Winget/AUR/Steam-`public` channels.

### 3.2 macOS Developer ID Code-Signing & `xcrun notarytool` Notarization

- **Authoritative Requirements:** Apple Developer Documentation ([Notarizing macOS software before distribution](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution) & [Customizing the notarization workflow](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution/customizing-the-notarization-workflow)).
- **Required GitHub Secrets (`macos-latest` job):**
  - `APPLE_DEVELOPER_ID_CERT_P12_B64`: Base64-encoded `Developer ID Application` `.p12` certificate (plus optional `APPLE_INSTALLER_CERT_P12_B64` `Developer ID Installer` `.p12` if shipping `.pkg`).
  - `APPLE_DEVELOPER_ID_CERT_PASSWORD`: Password protecting the `.p12`.
  - `APPLE_SIGNING_IDENTITY`: e.g. `"Developer ID Application: <Legal Name> (<TEAMID>)"`.
  - `APPLE_API_KEY_P8_B64`, `APPLE_API_KEY_ID`, `APPLE_API_ISSUER_ID`: App Store Connect API Key (recommended over Apple ID + app-specific password for CI automation; zero 2FA expiry).
- **Exact Signing & Notarization Steps in `package` (`matrix.os == 'macos-latest'`):**
  1. **Ephemeral CI Keychain (always cleaned up in `if: always()`):**
     ```bash
     KEYCHAIN_PATH="$RUNNER_TEMP/worldline-signing.keychain-db"
     KEYCHAIN_PASS="$(openssl rand -base64 32)"
     security create-keychain -p "$KEYCHAIN_PASS" "$KEYCHAIN_PATH"
     security set-keychain-settings -lut 21600 "$KEYCHAIN_PATH"
     security unlock-keychain -p "$KEYCHAIN_PASS" "$KEYCHAIN_PATH"
     echo "$APPLE_DEVELOPER_ID_CERT_P12_B64" | base64 --decode > "$RUNNER_TEMP/devid.p12"
     security import "$RUNNER_TEMP/devid.p12" -P "$APPLE_DEVELOPER_ID_CERT_PASSWORD" -A -t cert -f pkcs12 -k "$KEYCHAIN_PATH"
     security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$KEYCHAIN_PASS" "$KEYCHAIN_PATH"
     security list-keychains -d user -s "$KEYCHAIN_PATH" login.keychain-db
     ```
  2. **Sign Each Architecture Binary (`arm64`, `amd64`) with Hardened Runtime + Secure Timestamp:**
     ```bash
     codesign --force --options runtime --timestamp \
       --sign "$APPLE_SIGNING_IDENTITY" \
       "$dir/worldline"
     codesign --verify --strict --verbose=2 "$dir/worldline"
     ```
  3. **Submit ZIP to `xcrun notarytool` & Wait Synchronously:**
     ```bash
     echo "$APPLE_API_KEY_P8_B64" | base64 --decode > "$RUNNER_TEMP/AuthKey.p8"
     ditto -c -k --keepParent "$dir/worldline" "$RUNNER_TEMP/worldline_${arch}_notary.zip"
     xcrun notarytool submit "$RUNNER_TEMP/worldline_${arch}_notary.zip" \
       --key "$RUNNER_TEMP/AuthKey.p8" \
       --key-id "$APPLE_API_KEY_ID" \
       --issuer "$APPLE_API_ISSUER_ID" \
       --wait --timeout 15m
     ```
     On failure, fetch Apple's JSON audit log via `xcrun notarytool log <submission-id> ...` before exiting non-zero.
  4. **Critical Apple Stapling Constraint & Offline `.pkg`/`.app` Strategy:**
     - Per Apple Developer Docs: *"While you can notarize a ZIP archive, you can't staple to it directly"* — and `xcrun stapler staple` **cannot** staple bare Mach-O binaries or `.tar.gz` archives.
     - Therefore:
       - **CLI/Homebrew `.tar.gz` archives (`worldline_${tag}_darwin_{arm64,amd64}.tar.gz`):** Contain the signed, notarized Mach-O binary; Apple's notary service registers the binary's CDHash online so Gatekeeper approves execution when online. Do NOT invoke `xcrun stapler staple` on bare Mach-O or `.tar.gz`/`.zip`.
       - **Offline-Verified macOS Installer `.pkg` & Steam/itch.io `.app` Bundle:** Build universal (`lipo -create`) or per-arch `.app`/`.pkg` (`productbuild --sign "Developer ID Installer: ..."`), submit to `xcrun notarytool submit --wait`, THEN run:
         ```bash
         xcrun stapler staple "artifacts/worldline_${tag}_darwin_universal.pkg"
         xcrun stapler validate "artifacts/worldline_${tag}_darwin_universal.pkg"
         spctl --assess --type install --verbose=4 "artifacts/worldline_${tag}_darwin_universal.pkg"
         ```
         (And `spctl --assess --type execute --verbose=4 Worldline.app` for `.app` bundles.)

### 3.3 Windows Authenticode via Azure Artifact Signing (formerly Trusted Signing)

- **Authoritative Requirements:** Microsoft Learn ([Azure Artifact Signing documentation](https://learn.microsoft.com/en-us/azure/artifact-signing/) & `azure/artifact-signing-action@v2`).
- **Permissions & Authentication (OIDC, zero long-lived client secrets):**
  - Job-level `permissions: { id-token: write, contents: read }`.
  - Authenticate via `azure/login@v3` with federated credentials (`AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, `AZURE_SUBSCRIPTION_ID`).
- **Exact Signing & Verification Steps in `package` (`matrix.os == 'windows-latest'`):**
  Sign both `dist\worldline_${tag}_windows_amd64\worldline.exe` and `dist\worldline_${tag}_windows_arm64\worldline.exe` **before** `Compress-Archive` (`release.yml:149`):
  ```yaml
  - name: Azure OIDC Login
    if: ${{ matrix.os == 'windows-latest' && vars.ENABLE_WINDOWS_SIGNING == 'true' }}
    uses: azure/login@v3
    with:
      client-id: ${{ secrets.AZURE_CLIENT_ID }}
      tenant-id: ${{ secrets.AZURE_TENANT_ID }}
      subscription-id: ${{ secrets.AZURE_SUBSCRIPTION_ID }}

  - name: Sign Windows binaries with Azure Artifact Signing
    if: ${{ matrix.os == 'windows-latest' && vars.ENABLE_WINDOWS_SIGNING == 'true' }}
    uses: azure/artifact-signing-action@v2
    with:
      endpoint: ${{ vars.AZURE_SIGNING_ENDPOINT }} # e.g. https://eus.codesigning.azure.net/
      signing-account-name: ${{ vars.AZURE_SIGNING_ACCOUNT }}
      certificate-profile-name: ${{ vars.AZURE_CERT_PROFILE }}
      files-folder: ${{ github.workspace }}\dist
      files-folder-filter: exe
      files-folder-recurse: true
      file-digest: SHA256
      timestamp-rfc3161: http://timestamp.acs.microsoft.com
      timestamp-digest: SHA256

  - name: Verify Authenticode signatures
    if: ${{ matrix.os == 'windows-latest' && vars.ENABLE_WINDOWS_SIGNING == 'true' }}
    shell: pwsh
    run: |
      $ErrorActionPreference = "Stop"
      foreach ($exe in Get-ChildItem -Path dist -Filter worldline.exe -Recurse) {
        & signtool.exe verify /pa /v $exe.FullName
        if ($LASTEXITCODE -ne 0) { throw "Authenticode verification failed for $($exe.FullName)" }
      }
  ```
- **Pre-Mortem — Geographic Eligibility Fallback:** Per Microsoft Learn, Public Trust **Individual Developer** validation is restricted to **US and Canada**, while Public Trust **Organizations** are supported in **US, Canada, EU, UK, Australia, New Zealand, Japan, South Korea, Singapore, Switzerland, Norway, and Israel**. If the publishing entity is outside those jurisdictions, support an alternate signing step (`vars.WINDOWS_SIGNING_PROVIDER == 'hsm_signtool'`) invoking `signtool.exe sign /fd SHA256 /tr http://timestamp.digicert.com /td SHA256` against cloud HSM (DigiCert KeyLocker / SSL.com eSigner / SignPath) with identical `/pa /v` post-verification.

### 3.4 SBOM & SLSA Build Provenance Attestations

- **Compiled-Linkage CycloneDX SBOM (`publish-release` job):**
  - Generate an exact compiled-binary CycloneDX JSON SBOM using `github.com/CycloneDX/cyclonedx-gomod`:
    ```bash
    go install github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@v1.9.0
    cyclonedx-gomod app -json -main ./cmd/worldline -packages -licenses -output release-assets/worldline_${tag}.cdx.json .
    ```
  - Why `cyclonedx-gomod app -main ./cmd/worldline` instead of scanning `go.mod` globally: as verified in [`COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md`](COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md), `github.com/hashicorp/golang-lru/v2` (`MPL-2.0`) appears in `go.sum` as an uncompiled transitive dependency of `modernc.org/libc`. Targeting `-main ./cmd/worldline` emits strictly the compiled module graph (0 copyleft entries) and attaches `worldline_${tag}.cdx.json` to the GitHub Release alongside `SHA256SUMS.txt`.
- **GitHub Artifact Attestations (SLSA Build Provenance + SBOM):**
  - Job permissions on `publish-release`:
    ```yaml
    permissions:
      contents: write
      id-token: write
      attestations: write
    ```
  - Step using `actions/attest@v4`:
    ```yaml
    - name: Attest SLSA Build Provenance & CycloneDX SBOM
      uses: actions/attest@v4
      with:
        subject-path: |
          release-assets/worldline_*.tar.gz
          release-assets/worldline_*.zip
        sbom-path: release-assets/worldline_${{ needs.resolve-tag.outputs.tag }}.cdx.json
    ```
  - End-user verification command documented in `README.md`:
    ```bash
    gh attestation verify worldline_v1.6.0_darwin_arm64.tar.gz --owner <github-owner>
    ```

### 3.5 Automated Package Manager & Storefront Pipelines

All 6 channel publishers run as independent parallel jobs after `publish-release` (`needs: [resolve-tag, publish-release]`, `if: needs.resolve-tag.outputs.prerelease == 'false' && inputs.dry_run != true`), consuming exact checksums from `SHA256SUMS.txt` generated in `publish-release` (never rebuilding binaries).

1. **Homebrew Tap (`<owner>/homebrew-tap`, `Formula/worldline.rb`):**
   - Generator script `packaging/homebrew/render_formula.py` emits a Ruby formula conforming to [Homebrew Formula Cookbook](https://docs.brew.sh/Formula-Cookbook) using `on_macos` / `on_linux` and `on_arm` / `on_intel` blocks pointing at the 4 signed/checksummed GitHub Release `.tar.gz` URLs:
     ```ruby
     class Worldline < Formula
       desc "Deterministic, Stock-Flow Consistent global life & economic simulator"
       homepage "https://github.com/<owner>/worldline"
       version "<version>"
       license "<SPDX-or-commercial>"

       on_macos do
         on_arm do
           url "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_darwin_arm64.tar.gz"
           sha256 "<darwin_arm64_sha256>"
         end
         on_intel do
           url "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_darwin_amd64.tar.gz"
           sha256 "<darwin_amd64_sha256>"
         end
       end

       on_linux do
         on_arm do
           url "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_linux_arm64.tar.gz"
           sha256 "<linux_arm64_sha256>"
         end
         on_intel do
           url "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_linux_amd64.tar.gz"
           sha256 "<linux_amd64_sha256>"
         end
       end

       def install
         bin.install "worldline"
         prefix.install "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md", "README.md", "CHANGELOG.md"
       end

       test do
         assert_match "worldline #{version}", shell_output("#{bin}/worldline --version")
         system "#{bin}/worldline", "--headless-sim=6", "--no-config", "--log-file=off"
       end
     end
     ```
   - CI checks out `<owner>/homebrew-tap` using fine-grained PAT `HOMEBREW_TAP_TOKEN`, opens a PR on branch `release/v<version>` (validating `ruby -c Formula/worldline.rb`).

2. **Scoop Bucket (`<owner>/scoop-bucket`, `bucket/worldline.json`):**
   - Generator `packaging/scoop/render_manifest.py` emits Scoop JSON per [Scoop App Manifests](https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests):
     ```json
     {
       "version": "<version>",
       "description": "Deterministic global life & economic simulator",
       "homepage": "https://github.com/<owner>/worldline",
       "license": { "identifier": "<license>", "url": "https://github.com/<owner>/worldline/blob/main/LICENSE" },
       "architecture": {
         "64bit": {
           "url": "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_windows_amd64.zip",
           "hash": "<windows_amd64_sha256>",
           "extract_dir": "worldline_v<version>_windows_amd64"
         },
         "arm64": {
           "url": "https://github.com/<owner>/worldline/releases/download/v<version>/worldline_v<version>_windows_arm64.zip",
           "hash": "<windows_arm64_sha256>",
           "extract_dir": "worldline_v<version>_windows_arm64"
         }
       },
       "bin": "worldline.exe",
       "checkver": "github",
       "autoupdate": {
         "architecture": {
           "64bit": {
             "url": "https://github.com/<owner>/worldline/releases/download/v$version/worldline_v$version_windows_amd64.zip",
             "extract_dir": "worldline_v$version_windows_amd64"
           },
           "arm64": {
             "url": "https://github.com/<owner>/worldline/releases/download/v$version/worldline_v$version_windows_arm64.zip",
             "extract_dir": "worldline_v$version_windows_arm64"
           }
         },
         "hash": { "url": "$baseurl/SHA256SUMS.txt" }
       }
     }
     ```
   - CI validates JSON schema and opens PR against `<owner>/scoop-bucket` using `SCOOP_BUCKET_TOKEN`.

3. **Winget (`microsoft/winget-pkgs`):**
   - Multi-file manifest schema v1.12.0 (`https://aka.ms/winget-manifest.installer.1.12.0.schema.json`) using `InstallerType: zip` + `NestedInstallerType: portable` + `NestedInstallerFiles` (`RelativeFilePath: worldline_v<version>_windows_<arch>\worldline.exe`, `PortableCommandAlias: worldline`) for `x64` and `arm64`.
   - Initial submission created once via `wingetcreate new`; subsequent releases render `packaging/winget/` manifests and submit via `wingetcreate submit --token` using `WINGET_PAT` so `RelativeFilePath` stays deterministic across version bumps.

4. **Arch AUR (`worldline-bin`):**
   - Generator `packaging/aur/render_pkgbuild.py` renders `PKGBUILD` conforming to [Arch AUR Submission Guidelines](https://wiki.archlinux.org/title/AUR_submission_guidelines):
     - `pkgname=worldline-bin`, `pkgver=<version>` (Arch forbids hyphens in `pkgver`), `pkgrel=1`, `arch=('x86_64' 'aarch64')`, `provides=('worldline')`, `conflicts=('worldline')`, `depends=()` (zero runtime shared libs needed for static `CGO_ENABLED=0` Go binaries).
     - `source_x86_64=("worldline_${pkgver}_amd64.tar.gz::https://github.com/.../worldline_v${pkgver}_linux_amd64.tar.gz")` + `sha256sums_x86_64=(...)` and matching `source_aarch64`/`sha256sums_aarch64`.
     - `package()` installs binary via `install -Dm755 "${srcdir}/worldline_v${pkgver}_linux_${_arch}/worldline" "${pkgdir}/usr/bin/worldline"` and legal notices to `/usr/share/licenses/${pkgname}/`.
   - CI runs inside `archlinux:base-devel` container (non-root `builder` user) to run `makepkg --printsrcinfo > .SRCINFO` and validate `namcap PKGBUILD`, then pushes strictly to `master` branch of `ssh://aur@aur.archlinux.org/worldline-bin.git` using `AUR_SSH_PRIVATE_KEY` (`ed25519`, pinned `aur.archlinux.org` `known_hosts`).

5. **itch.io (`butler`):**
   - Include `.itch.toml` in each staged itch.io build directory (`packaging/itch/.itch.toml`):
     ```toml
     [[actions]]
     name = "play"
     path = "worldline.exe"
     platform = "windows"
     console = true

     [[actions]]
     name = "play"
     path = "worldline"
     platform = "linux"
     console = true

     [[actions]]
     name = "play"
     path = "Worldline.app"
     platform = "osx"
     ```
   - CI downloads official `butler` binary (`https://broth.itch.zone/butler/linux-amd64/LATEST/archive/default`), verifies `butler -V`, and pushes all 6 channels with `BUTLER_API_KEY`:
     ```bash
     for spec in "linux_amd64:linux-amd64" "linux_arm64:linux-arm64" "darwin_amd64:osx-amd64" "darwin_arm64:osx-arm64" "windows_amd64:windows-amd64" "windows_arm64:windows-arm64"; do
       IFS=: read -r suffix channel <<< "$spec"
       butler push "staged-itch/${suffix}" "${ITCH_TARGET}:${channel}" --userversion "$version" --if-changed
     done
     ```
   - `butler push --validate` dry-run runs even when `dry_run == true`.

6. **Steamworks (SteamPipe CLI/TUI Packaging & PTY Launch Architecture):**
   - **Critical Commercial TUI-on-Steam Engineering Requirement:** Steam's client (Desktop Linux, Steam Deck Gaming Mode / Gamescope, and macOS Steam) launches game executables **without an interactive TTY (`isatty(stdin) == false`)**. Invoking a raw Bubble Tea binary (`tea.NewProgram(..., tea.WithAltScreen())`, `cmd/worldline/main.go:230`) directly from Steam on Linux/macOS/Steam Deck exits with a TTY error.
   - **Platform-Specific Steam Launch Architecture (`packaging/steam/`):**
     - **Windows Depot (`depot_build_<WIN_DEPOT>.vdf`):** Launch `worldline.exe` (Windows `CONSOLE` subsystem attaches `conhost.exe` / Windows Terminal when launched by Steam; set UTF-8 codepage `65001` + `ENABLE_VIRTUAL_TERMINAL_PROCESSING` at startup in `cmd/worldline/main_windows.go`, or ship a small GUI-subsystem `worldline-launcher.exe` spawning Windows Terminal / `conhost.exe` with `120x36` buffer).
     - **Linux / Steam Deck Depot (`depot_build_<LINUX_DEPOT>.vdf`):** Target **Steam Linux Runtime 3.0 (Sniper)** container. Bundle a pinned Apache-2.0 GPU terminal emulator (`alacritty`) + bundled DejaVu Sans Mono / JetBrains Mono (SIL OFL 1.1) font + `run_worldline.sh`:
       ```bash
       exec "$DIR/runtime/alacritty" --config-file "$DIR/runtime/alacritty.toml" -e "$DIR/worldline" --data-dir "${XDG_DATA_HOME:-$HOME/.local/share}/worldline"
       ```
       Renders a TrueColor terminal inside Gamescope / Steam Deck Gaming Mode and X11/Wayland with zero host-terminal dependency.
     - **macOS Depot (`depot_build_<MAC_DEPOT>.vdf`):** Wrap signed `worldline` Mach-O inside a signed, Apple-notarized, **stapled** `Worldline.app` bundle signed with Steamworks-required Hardened Runtime entitlements (`com.apple.security.cs.disable-library-validation`, `com.apple.security.cs.allow-dyld-environment-variables`) if linking Steamworks SDK, and enable **"64-Bit Binaries Included"** + **"App Bundles Are Notarized"** in Steamworks Partner Dashboard.
   - **SteamPipe VDFs (`packaging/steam/app_build.vdf.tmpl`, `depot_build_*.vdf.tmpl`):**
     - Dedicated **Steam Build Account** (permissions strictly `Edit App Metadata` + `Publish App Changes`).
     - CI command: `steamcmd +login "$STEAM_BUILD_USER" "$STEAM_BUILD_PASS" +run_app_build "$(realpath packaging/steam/out/app_build.vdf)" +quit`.
     - `SetLive` targets strictly `"staging"` or `"beta"` branch in CI; promotion to `"public"` remains a manual Steamworks Partner release gate.
     - `Preview` flag set to `"1"` on `dry_run == true` to validate VDF syntax locally without uploading.

---

## 4. Data Model, Schema Migration (`timelines.sqlite` v2 -> v3) & Verification Contract

### 4.1 `timelines.sqlite` Schema Migration v2 -> v3 (`internal/storage/migrations.go`)

Bump `CurrentSchemaVersion` (`internal/storage/migrations.go:10`) from `2` to `3` and append migration `version: 3` inside `migrations` (`:17-83`):

```sql
-- Migration v3 (atomic transaction via runMigrations, internal/storage/migrations.go:97-119)
ALTER TABLE timelines ADD COLUMN is_ironman INTEGER NOT NULL DEFAULT 0;
ALTER TABLE timelines ADD COLUMN scenario_id TEXT NOT NULL DEFAULT '';
ALTER TABLE timelines ADD COLUMN quick_start_preset TEXT NOT NULL DEFAULT '';
ALTER TABLE timelines ADD COLUMN world_epoch_year INTEGER NOT NULL DEFAULT 2026;

CREATE TABLE IF NOT EXISTS hall_of_fame (
    id                        TEXT PRIMARY KEY,
    timeline_id               TEXT NOT NULL,
    actor_entity_id           INTEGER NOT NULL,
    full_name_en              TEXT NOT NULL,
    full_name_ru              TEXT NOT NULL,
    birth_country_iso3        TEXT NOT NULL,
    birth_city_def_id         TEXT NOT NULL,
    final_country_iso3        TEXT NOT NULL,
    final_city_def_id         TEXT NOT NULL,
    birth_year                INTEGER NOT NULL,
    end_year                  INTEGER NOT NULL,
    age_years                 INTEGER NOT NULL,
    outcome                   TEXT NOT NULL, -- deceased | retired | scenario_won | scenario_failed
    death_cause_key           TEXT NOT NULL DEFAULT '',
    launch_mode               TEXT NOT NULL, -- random_birth | custom_birth | scenario
    quick_start_preset        TEXT NOT NULL DEFAULT '',
    scenario_id               TEXT NOT NULL DEFAULT '',
    scenario_medal            TEXT NOT NULL DEFAULT '', -- '' | bronze | silver | gold
    is_ironman                INTEGER NOT NULL DEFAULT 0,
    verified_ironman          INTEGER NOT NULL DEFAULT 0,
    seed                      INTEGER NOT NULL,
    dynasty_generation        INTEGER NOT NULL DEFAULT 1,
    final_net_worth_usd       INTEGER NOT NULL DEFAULT 0,
    peak_net_worth_usd        INTEGER NOT NULL DEFAULT 0,
    peak_career_def_id        TEXT NOT NULL DEFAULT '',
    peak_civic_rung           INTEGER NOT NULL DEFAULT 0,
    bucket_completed          INTEGER NOT NULL DEFAULT 0,
    bucket_total              INTEGER NOT NULL DEFAULT 0,
    chronicle_highlights_json TEXT NOT NULL DEFAULT '[]',
    world_snapshot_tick       INTEGER NOT NULL DEFAULT 0,
    archived_at               INTEGER NOT NULL,
    UNIQUE(timeline_id, actor_entity_id)
);

CREATE INDEX IF NOT EXISTS idx_hof_archived ON hall_of_fame(archived_at DESC);
CREATE INDEX IF NOT EXISTS idx_hof_networth ON hall_of_fame(final_net_worth_usd DESC);
CREATE INDEX IF NOT EXISTS idx_hof_scenario ON hall_of_fame(scenario_id, scenario_medal, verified_ironman);
CREATE INDEX IF NOT EXISTS idx_hof_ironman  ON hall_of_fame(verified_ironman, final_net_worth_usd DESC);
```

*(Note: If `v2.0.0` `v1 -> v3` or `v3 -> v4` SQLite migrations (`command_log.idempotency_key` in [`V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md`](V200_PLATFORM_WIRE_MODSDK_ERA_SPEC.md)) execute sequentially in `runMigrations`, increment `CurrentSchemaVersion` monotonically across releases without rewriting prior migration steps.)*

- **Foreign-Key Design Choice:** `hall_of_fame.timeline_id` intentionally does **not** carry a cascading `FOREIGN KEY` delete against `timelines(id)` so deleting old gameplay timeline branches or keyframes never erases a player's permanent Hall of Fame achievements. `"New Life in Evolved World"` from Hall of Fame checks whether `GetTimeline(ctx, entry.TimelineID)` + `LoadNearestKeyframe(ctx, entry.TimelineID, entry.WorldSnapshotTick)` still exist.
- **Storage API Additions (`internal/storage/timeline.go`):**
  - Sentinel errors: `ErrIronmanForkForbidden`, `ErrIronmanRewindForbidden`.
  - Update `CreateTimeline` (`:233`), `GetTimeline` (`:387`), `ListTimelines` (`:413`), and `ForkTimeline` (`:253`) to persist/read `is_ironman`, `scenario_id`, `quick_start_preset`, `world_epoch_year`, and reject `ForkTimeline` when `parent.IsIronman == true`.
  - Add `UpsertHallOfFame(ctx context.Context, rec HallOfFameRecord) error`, `QueryHallOfFame(ctx context.Context, filter HallOfFameFilter) ([]HallOfFameRecord, error)`, and `GetHallOfFameEntry(ctx context.Context, id string) (HallOfFameRecord, error)`.
- **Snapshot & Config Compatibility (`internal/kernel/snapshot.go:11`, `internal/config/config.go`):**
  - All new fields on `WorldState` (`IronmanMode`, `WorldOriginEpoch`) and `PersonComponent` (`QuickStartPreset`, `WorldOriginYear`) use `omitempty`; `CompScenario` is an optional component registered at SchemaVersion 1.
  - Add optional `DefaultIronman bool` (`yaml:"default_ironman,omitempty"`) and `DefaultQuickStart string` (`yaml:"default_quick_start,omitempty"`) to `Config` without breaking `v1.0.0` `config.yaml` schema v2 loading.

### 4.2 Verification Contract & CI Gates

Every PR and release (`make check` + `.github/workflows/verify.yml` + `.github/workflows/release.yml`) MUST satisfy:

1. **Golden Save & SQLite Migration Compatibility (`v1.0.0` -> `v1.6.0`):**
   - Load all 7 frozen `testdata/golden/v1.0.0/` fixtures ([`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md) §2 & §4) with zero panics, zero data loss, byte-identical re-encode fixed point, and 120-tick post-load conservation.
   - Copy frozen `v1.0.0` `timeline.sqlite` (Schema v2) into `t.TempDir()`, open via `storage.OpenTimelineStore`, assert automatic migration `v2 -> v3`, verify `SchemaVersion() == 3`, verify pre-existing timelines default `is_ironman = 0, scenario_id = '', world_epoch_year = 2026`, verify `UpsertHallOfFame` + `QueryHallOfFame`, and verify `ForkTimeline` fails with `ErrIronmanForkForbidden` on an Ironman timeline while succeeding on legacy v2 timelines.
2. **Determinism & SFC Conservation:**
   - `go test -race -count=5 ./internal/sim -run TestDeterminism`: extend determinism tests to cover all 4 Adult Quick-Start presets, all 4 scenarios (`refugee_to_founder`, `high_fx_survivor`, `three_gen_dynasty`, `clean_hands_politician`), Ironman mode, and `SpawnNewLifeInEvolvedWorld` at Year `2070` (`Tick = 528`), asserting bit-identical snapshot hashes across dual independent runs and `VerifyConservation() == nil` on every tick.
   - **Zero-Mutation Planner Test (`internal/sim/planners_v160_test.go`):** Assert `bytes.Equal(beforeSnap, afterSnap)` across `QueryVisaMatrix` (all filter permutations across 186 countries), `QueryCityComparison` (2 and 3 cities mixing active + SimLOD cohorts), and `QueryTaxFIRESimulation` (all wrapper strategies, US citizen vs non-US citizen, cross-border residency pairs).
   - **Single-Source-of-Truth Parity Tests:** Assert `QueryCityComparison` rent/living/tax figures match `EstimateMonthlyLivingCostWithHousehold` and `WithholdIncomeTaxForIncome` to the exact minor unit; assert `QueryTaxFIRESimulation` exit-tax & FEIE figures match `EstimateCityMobilityQuote` and `FEIEAnnualCapUSD`.
3. **Pack & Localization Validation (`packs/packcheck.go`, `l10n_audit_test.go`):**
   - `packs.Check` validates `scenarios.yaml` (`checkScenarios`), 100% EN/RU key/placeholder/plural parity, `rumorph` templates, and `checkRUUntranslatedASCII`.
   - `packs/l10n_ast_test.go`, `internal/sim/l10n_audit_test.go`, and `internal/tui/l10n_audit_test.go` pass with zero untranslated tokens or missing keys.
4. **Per-Package Coverage & Lint Gates (`scripts/check_coverage.sh:94-105`, `.golangci.yml`):**
   - `make fmt-check vet lint` (0 `golangci-lint` issues, strict `depguard` compliance).
   - `worldline/internal/kernel >= 90.0%`; `worldline/internal/{sim,systems/*,storage,domain/modern,statsdb,i18n,config,chronicle}`, `worldline/packs >= 85.0%`; `worldline/internal/tui >= 75.0%`; `worldline/cmd/* >= 70.0%`; `worldline/tools/* >= 60.0%`.
5. **TUI Responsive Matrix & Visual Verification (`internal/tui/layout_test.go`, `tools/tuishot`):**
   - Test all new surfaces (`LaunchFork` with Custom overrides/Quick-Starts/Scenarios/Seed editor, `HallOfFameModal`, `VisaMatrixModal`, `CityComparisonModal`, `TaxFIRESimModal`, Ironman HUD pill, Evolved-World End Screen) at `120x36`, `100x30`, and `80x24` in both `en` and `ru` + `--ascii`, asserting zero line overflow, valid `PaneRect`/`PaneHit` scroll bounds, `Tab` minimize dock round-trip, and ЙЦУКЕН key parity.
6. **Distribution & Release Dry-Run CI Gates (`.github/workflows/verify.yml` + `release.yml`):**
   - Add a `packaging-dry-run` job in `verify.yml` (runs on every PR touching `packaging/` or `.github/workflows/release.yml`): renders Homebrew `worldline.rb` (`ruby -c`), Scoop `worldline.json`, Winget YAML manifests, AUR `PKGBUILD` (`bash -n`), `.itch.toml`, Steamworks VDF templates, and runs `cyclonedx-gomod app -json -main ./cmd/worldline` asserting zero `GPL`/`LGPL`/`AGPL`/`MPL` licenses in the compiled SBOM.
   - Verify `--version`, `--licenses`, `--headless-sim=24 --scenario=refugee_to_founder --ironman --no-config --log-file=off`, and `--headless-sim=12 --quick-start=age35_mid_family --no-config --log-file=off` on native Linux, macOS, and Windows runners.

---

### Pre-Mortem Risk Matrix

| Failure Mode | Trigger | Concrete Mitigation in Spec |
| :--- | :--- | :--- |
| **Evolved-World (`2070+`) wage/wealth deflation bug** | `SpawnCharacter` using unscaled 2026 `MedianFormalWage` when `CPIIndex > 1.0` or `RedenomFactor > 1.0` | Scale adult/parent wages & cash via `ScaledNominalAmount` / `ScaleUSDReal2026ToLocal` whenever `ws.Clock.Tick > 0`; unit test Year-2070 spawn under `CPI = 4.0` + `RedenomFactor = 1000`. |
| **Apple `stapler` failure on `.tar.gz` / bare Mach-O** | Calling `xcrun stapler staple` on ZIP/tarball/Mach-O in `release.yml` | Notarize `.zip` via `notarytool --wait` (registers CDHash online); staple strictly `.pkg` / `.app` bundles only. |
| **Azure Artifact Signing regional rejection** | Individual developer outside US/CA or org outside supported 12 regions | Document exact Microsoft Learn regional matrix and wire clean `hsm_signtool` fallback provider in `release.yml`. |
| **Steam Deck / Linux Steam TTY crash** | Launching raw Bubble Tea TUI directly from Steam without an attached PTY | Bundle Apache-2.0 GPU terminal launcher (`alacritty` + SIL OFL monospace font) inside Linux/Steam Deck depot targeting Steam Linux Runtime 3.0 (Sniper). |
| **False-positive `MPL-2.0` in SBOM** | Running module-level SBOM generator over `go.mod`/`go.sum` instead of compiled `./cmd/worldline` graph | Use `cyclonedx-gomod app -main ./cmd/worldline` and add CI license assertion verifying zero copyleft entries. |
| **`v1.0.0` golden save regression** | Adding non-`omitempty` fields or mutating `SnapshotFormatVersion` without upcaster | Keep all new `WorldState`/`PersonComponent` JSON fields strictly `omitempty`; store scenario state in optional `CompScenario` pool component; enforce 7-fixture golden CI suite. |

---

## Sources
- Apple Developer Documentation — Notarizing macOS software before distribution & customizing the notarization workflow (`codesign`, `xcrun notarytool`, `xcrun stapler` constraints): https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution
- Microsoft Learn — Azure Artifact Signing (formerly Trusted Signing), regional eligibility, OIDC GitHub Actions (`azure/artifact-signing-action@v2`), and TSA endpoint `http://timestamp.acs.microsoft.com`: https://learn.microsoft.com/en-us/azure/artifact-signing/
- GitHub Docs — Using Artifact Attestations (`actions/attest@v4`, SLSA build provenance, SBOM attestations, `gh attestation verify`): https://docs.github.com/en/actions/how-tos/security-for-github-actions/using-artifact-attestations
- OWASP CycloneDX — `cyclonedx-gomod` Go compiled-application SBOM generator: https://github.com/CycloneDX/cyclonedx-gomod
- Homebrew Documentation — Formula Cookbook (`on_macos`, `on_linux`, `on_arm`, `on_intel`, prebuilt binary archives, taps): https://docs.brew.sh/Formula-Cookbook
- Microsoft Learn — Windows Package Manager (WinGet) Manifests (`InstallerType: zip`, `NestedInstallerType: portable`, `wingetcreate update --submit`): https://learn.microsoft.com/en-us/windows/package-manager/package/manifest
- ScoopInstaller — Scoop App Manifests (`architecture`, `64bit`/`arm64`, `bin`, `checkver`, `autoupdate`): https://github.com/ScoopInstaller/Scoop/wiki/App-Manifests
- Arch Linux Wiki — AUR Submission Guidelines (`PKGBUILD`, `-bin`, `.SRCINFO`, `ssh://aur@aur.archlinux.org`): https://wiki.archlinux.org/title/AUR_submission_guidelines
- itch.io — Butler Official Documentation (`butler push`, channels, `--userversion`, `BUTLER_API_KEY`, `.itch.toml`): https://itch.io/docs/butler
- Valve Steamworks Documentation — Uploading to Steam / SteamPipe (`steamcmd`, `+run_app_build`, `app_build.vdf`, `depot_build.vdf`, macOS notarization/entitlements, Steam Linux Runtime): https://partner.steamgames.com/doc/sdk/uploading
