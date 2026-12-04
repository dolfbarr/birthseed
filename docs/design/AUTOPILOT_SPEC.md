# Worldline `v0.10.3` Whole-Character Autopilot Mode Specification

- **Target Document Path:** `docs/design/AUTOPILOT_SPEC.md`
- **Roadmap Reference:** `docs/architecture/ROADMAP.md` — **`v0.10.3` Whole-Character Autopilot Mode** (RTM #46)
- **Prerequisite Specifications:**
  - `v0.10.0`: [`V010_ACTIONS_HUB_CONFIG_SPEC.md`](./V010_ACTIONS_HUB_CONFIG_SPEC.md) (implemented on disk: `internal/config/config.go`, `internal/sim/queries_actions.go`, `internal/tui/{actions_hub,settings_modal,hud}.go`)
  - `v0.10.1`: [`EVENTS_ELIGIBILITY_AUDIT.md`](./EVENTS_ELIGIBILITY_AUDIT.md) (storylet eligibility context, `CanAffordInterruptChoice` `$0`-safe invariant, Wave Director)
  - `v0.10.2`: [`STRESSORS_AND_BURDEN_AUDIT.md`](./STRESSORS_AND_BURDEN_AUDIT.md), [`STRESS_RELIEF_AND_JOY_SPEC.md`](./STRESS_RELIEF_AND_JOY_SPEC.md), [`FAMILY_WEALTH_AND_SUPPORT_SPEC.md`](./FAMILY_WEALTH_AND_SUPPORT_SPEC.md), [`GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`](./GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md), [`BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md)
- **Hard Architectural Invariants:**
  - Strict acyclic package DAG (`AGENTS.md`, `.golangci.yml`): `internal/domain/modern` imports **only** `internal/kernel`; `internal/systems/*` never import `internal/sim`, `internal/i18n`, `packs`, or sibling systems; `internal/sim` owns orchestration across `Engine.Apply`, `Engine.Preview`, and `Engine.Query*`.
  - **Zero `internal/kernel` rewrites.**
  - Bit-exact determinism: `kernel.SplitRNG(ws.Seed, domainTag, actorID, tick)` exclusively; zero global `ws.RNG` mutations, zero `math/rand`, zero unsorted Go map iteration.
  - Strict double-entry Stock-Flow Consistency (`ws.Ledger.VerifyConservation() == nil` on every tick).
  - Backward-compatible `omitempty` JSON schema across snapshots and timeline diffs.
  - Bilingual EN/RU parity (`packs/modern-2026/locale/{en,ru}.yaml`, `packs/core/locale/{en,ru}.yaml`) using language-agnostic `kernel.TextRef` records in Chronicle and Wire DTOs.

---

## 1. Live Baseline Audit & Design Scope

Audit of the live workspace identifies four fragmented or incomplete automation mechanisms today:

| Existing Mechanism | Live Location | Structural Limitation | `v0.10.3` Resolution |
| :--- | :--- | :--- | :--- |
| **Annual Emergency Guardrail** | `internal/domain/modern/components.go:253` (`AutoPilotGuardrails`), `internal/systems/events/system.go:62-90` | Fires **only** under `kernel.CadenceYearly` (`12m`), checks raw USD cash (`ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) == 0`) instead of local/FX liquidity (documented in `EVENTS_ELIGIBILITY_AUDIT.md`), and takes zero decisions. | Preserved for manual runs (`Autopilot.Enabled == false`, keeping `TestEventsDirectorCriticalAmbientAndAutoPilotGuardrail` green); superseded by cadence-independent **Pause-on-Major-Milestone** guardrails whenever Autopilot is active. |
| **NPC Peer Economic Policy** | `internal/systems/social/system.go:286-439` (`SimpleActorPolicy`) | Hardcoded only for `IsPeer` / spouse / child NPCs using crude thresholds (`stress >= 60`, `age 18..55`); ignores traits, education/major fit, opportunities, interrupts, business levers, and `FocusMode`. | Kept isolated for background NPCs (`social.System`); active player/heir Autopilot runs a dedicated **6-dimension multi-factor utility engine** across all 4 decision surfaces. |
| **TUI Auto-Invest Helper** | `internal/tui/items_view.go:576-597` (`runMonthlyAutoInvest`) | Runs exclusively inside TUI `advanceTicks`; invisible to headless `sim.Engine`, `tools/balance`, and snapshot replays; ignores inflation, DTI, emergency runway scaling, and stress/personality. | When `pc.Autopilot.Enabled == true`, TUI `runMonthlyAutoInvest` yields cleanly to `sim.Engine`'s deterministic portfolio allocator inside Surface 4 (`AutoInvestMode` remains respected as a manual bias when Autopilot is OFF). |
| **Blocking Interrupt / Opp Modals** | `internal/sim/engine.go:142-207`, `internal/tui/model.go:2129-2231` | Halts simulation unconditionally on every `PendingInterrupt` and auto-opens modals for every unseen `Opportunity`, blocking autonomous runs and automated balance verification. | Autopilot evaluates every non-milestone interrupt and unpinned opportunity deterministically via utility-weighted softmax (`SplitRNG`), pausing ONLY on configured **Pause-on-Major-Milestone** beats or unrecoverable affordability traps. |

### Architecture Split (Respecting Acyclic DAG)
1. **`internal/domain/modern/autopilot.go`** *(imports only `internal/kernel`)*:
   - Schema structs (`AutopilotPreset`, `MilestoneGuardrails`, `AutopilotState` stored on `PersonComponent` with `omitempty`), `CharacterProfile`, `OutcomeVector`, `DriverContribution`, `DecisionCandidate`, pure dimensionless utility math (`ScoreCandidate`), log-sum-exp stabilized softmax (`SelectSoftmax`), and top-2 driver extraction (`TopTwoDrivers`).
2. **`internal/sim/autopilot.go` & `internal/sim/autopilot_surfaces.go`**:
   - Command `CmdToggleAutopilot` (`Plan`/`Execute` two-phase handler).
   - Surface evaluators building `DecisionCandidate` slices exclusively through existing read-only simulation helpers (`Engine.Preview`, `Engine.CanAffordInterruptChoice`, `Engine.NetWorthUSD`, `Engine.QueryEducationCatalog`, `Engine.QueryMarkets`, `Engine.QueryDesk`, `Engine.QuerySocial`, `Engine.QueryBusinesses`, `modern.EvaluateCareerMajorMatch`).
   - Milestone predicate evaluator (`CheckMilestonePreCommit`, `CheckMilestoneInterrupt`, `CheckMilestoneStateTransition`).
   - Headless tick integration cleanly driven inside `Engine.Advance(...)` (keeping `Engine.StepOneTick()` pure) so **TUI interactive runs, CLI scripts, timeline replays, and `tools/balance -mc` execute byte-identical Autopilot trajectories**.
3. **`internal/config/config.go`** & **`internal/tui/{hud,settings_modal,autopilot_modal,actions_hub,keymap,model,mouse}.go`**:
   - Persistent `config.yaml` defaults (`SchemaVersion = 2`, seamless upgrade from `v1`), `[Ctrl+A]` shortcut, `[/]` Actions Hub entries under `ActionCatSystem`, `[F2]` Settings rows + Autopilot Milestone sub-modal, and clickable `[Auto]` HUD Line-2 pill.

---

## 2. Toggleable Whole-Character Policy Controls

### 2.1 `CmdToggleAutopilot` (Two-Phase Command Contract)

- **Command ID:** `CmdToggleAutopilot = "toggle_autopilot"`
- **Duration (`CommandDurationMonths`):** `0` months (instant state transition, alongside `CmdSetCadence` and `CmdSetFocus` in `internal/sim/commands.go:73`).

```go
type ToggleAutopilotPayload struct {
	Enabled          *bool                        `json:"enabled,omitempty"`
	Preset           *modern.AutopilotPreset      `json:"preset,omitempty"`
	Milestones       *modern.MilestoneGuardrails  `json:"milestones,omitempty"`
	ResumeAfterPause bool                         `json:"resume_after_pause,omitempty"`
}
```

- **`Plan(state, payload)` (Read-Only, Zero RNG):**
  1. Validates active actor (`activeActorContext`) and `actor.Alive`.
  2. Validates `Preset` (if non-nil) belongs to `{"personality_driven", "cautious", "ambitious", "balanced"}`.
  3. Emits `GuaranteedDeltas`:
     - `Autopilot`: `Off` <-> `On (<PresetLabel>)` (localized `TextRef`).
     - `Preset` (if changed): previous preset -> next preset.
     - `Guardrails` (if changed): summary count of active milestone pauses (e.g., `6/8 active`).
  4. Returns `ActionPlan` with deterministic `OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}`.
- **`Execute(ctx, plan)`:**
  1. Applies updated fields onto `pc.Autopilot`.
  2. If turning ON or `ResumeAfterPause == true`: clears `pc.Autopilot.PausedReason` (`""`), sets `pc.Autopilot.PausedTick = 0`.
  3. Syncs legacy compatibility flag: whenever `pc.Autopilot.Enabled` has emergency vitals/audit guardrails active, `pc.AutoPilotGuardrails = true` (when `pc.Autopilot.Enabled` transitions OFF, restores `pc.AutoPilotGuardrails` to `pc.Autopilot.ManualGuardrailsBackup`, defaulting `true` from `DefaultLaunchOptions()`).
  4. Persists `CompPerson` and records Chronicle entry `"modern.chron.autopilot_toggled"` (`category: "life"`).

### 2.2 Entry Points (`[F2]` Settings, `[/]` Actions Hub, HUD `[Auto]` Pill)

#### A. `[F2]` Settings Modal & `config.yaml` (`SchemaVersion = 2`)
Because `internal/config/config.go` explicitly prohibits simulation packages from reading `config.Config`, user preferences in `config.yaml` serve as **session/launch defaults** pushed into `Engine` at character bootstrap and `[F2]` confirmation via `CmdToggleAutopilot`:

```yaml
schema_version: 2
autopilot_default: false                  # bool: enable Autopilot at Run start
autopilot_preset: "personality_driven"    # "personality_driven" | "cautious" | "ambitious" | "balanced"
autopilot_milestone_mode: "standard"      # "all" | "standard" | "minimal" | "off" | "custom"
autopilot_milestones:
  marriage_or_proposal: true
  child_birth_or_adoption: true
  university_graduation: true
  layoff_or_termination: true
  arrest_indictment_audit: true
  international_relocation: true
  chronic_illness_or_crisis: true
  death_or_heir_selection: true
```

- **Preset Bundles for `[F2]` Single-Row Cycling:**
  - `all`: All 8 milestone classes `true`.
  - `standard` *(default)*: All 8 milestone classes `true`.
  - `minimal`: Only critical existential milestones (`arrest_indictment_audit`, `chronic_illness_or_crisis`, `death_or_heir_selection`, `layoff_or_termination`).
  - `off`: All 8 milestone classes `false` (uninterrupted run to End Screen — identical to headless batch mode).
  - `custom`: User-edited individual checkboxes in the Autopilot Policy & Milestones sub-modal (`internal/tui/autopilot_modal.go`).
- **`[F2]` Modal Geometry Budget (`80x24` Fit):**
  - Live `settings_modal.go` currently displays 10 rows at `18/22` inner viewport lines under `compact` (`height <= 25`).
  - Adding 3 settings rows (`Autopilot on Start`, `Autopilot Preset`, `Milestone Guardrails` — `settingsRowCount = 13`) MUST introduce scrollable windowing (`maxVisible = 10` when `compact`, `SettingsScroll` tracking `SettingsCursor`, scroll indicator `▲/▼`) so `[F2]` stays strictly `18 <= 22` lines at `80x24` while showing all `13` rows cleanly at `100x30` (`24 <= 30`) and `120x36`.

#### B. `[/]` Actions Hub (`ActionCatSystem`)
Adds two deterministic rows inside `registerSystemActions` (`internal/sim/queries_actions.go:1427`, right after `sys:step_month` at `Order: 25` & `26`):
1. **`sys:toggle_autopilot`** (`ActionKindCommand`, `Shortcut: "[Ctrl+A]"`):
   - EN Title: `"Toggle Autopilot Mode"` · Subtitle: `"Let character traits & situation drive decisions"`
   - RU Title: `"Переключить автопилот"` · Subtitle: `"Персонаж сам принимает решения по характеру и ситуации"`
   - Keywords: `"autopilot auto bot idle policy preset personality автопилот авто ии режим"`
   - Command: `CmdToggleAutopilot{Enabled: !curEnabled}` (re-evaluates via `Engine.Preview()` every query, displaying status badge `[ON · Pers.]` / `[OFF]` or `[Вкл]` / `[Выкл]`).
2. **`sys:autopilot_config`** (`ActionKindIntent`, `IntentID: "open_autopilot_modal"`):
   - EN Title: `"Autopilot Temperament & Guardrails"` · Subtitle: `"Preset (Personality / Cautious / Ambitious / Balanced) & Pause triggers"`
   - RU Title: `"Характер и паузы автопилота"` · Subtitle: `"Пресет поведения и остановки на важных вехах"`
   - Keywords: `"autopilot preset cautious ambitious balanced guardrails milestones вехи пресет паузы"`
   - Opens `RenderAutopilotModal` (`[Ctrl+Shift+A]` or from Actions Hub / `[F2]` `[Enter]` on Guardrails row).

#### C. Clickable `[Auto]` HUD Badge / Pill (`internal/tui/hud.go`)
- Placed in Line 2 (`Y=1`) `pills` slice alongside `[Paused: N]`, `[Sandbox]`, `[Queue: N]`, `! N`, `Burnout`, `Bankrupt`, and Legal status pills.
- **Responsive Text & Color States:**

| State | Wide (`width >= 96`) EN / RU | Compact (`80x24`) EN / RU | Style | Left-Click Action |
| :--- | :--- | :--- | :--- | :--- |
| **OFF** | `[Auto:Off]` (`9c`) / `[Авто:Выкл]` (`11c`) | `[Auto]` (`6c`) / `[Авто]` (`6c`) | `m.Theme.Muted` | Dispatch `CmdToggleAutopilot{Enabled: true}` immediately |
| **ON (Running)** | `[Auto:Pers]` / `[Auto:Caut]` / `[Auto:Amb]` / `[Auto:Bal]` (`11c`) / RU `[Авто:Хар]` / `[Авто:Ост]` / `[Авто:Амб]` / `[Авто:Бал]` (`10c`) | `[Auto]` (`6c`) / `[Авто]` (`6c`) | `m.Theme.Positive` | Dispatch `CmdToggleAutopilot{Enabled: false}` (or right-click / Hub opens modal) |
| **Paused by Milestone** | `[Auto:Pause]` (`12c`) / `[Авто:Пауза]` (`12c`) | `[Auto!]` (`7c`) / `[Авто!]` (`7c`) | `m.Theme.Warning` | Opens Milestone Pause / Interrupt banner & cursor to resume or inspect |

- **`80x24` Line-2 Width Audit:**
  - Compact RU vitals (`Здор. 100 Стр. 12 Обр. 45 Реп. 10 Нал. $1.2K Кап. $5K`) = `~58` cells; `[Авто]` = `6` cells; total = `65 <= 80` (`15` cells reserve for `! 1` / `Ожог` without wrapping; `joinLeftRight` guarantees `ClampLine(line2, 80)`).
  - Keyboard shortcut: `[Ctrl+A]` added to `NormalizeKey` (`internal/tui/keymap.go`) and `model.go` global handler so mouse-free users can toggle Autopilot in 1 keystroke from any main screen.

### 2.3 Four Temperament Presets (`AutopilotPreset`)

| Preset ID | Code Enum | Reserve Buffer Target | Softmax Temp $\tau$ | Domain Weight Modifiers $(\Delta w)$ | Typical Behavioral Profile |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`personality_driven`** *(Default)* | `PresetPersonalityDriven` | $\text{clamp}(3.5 - 1.25\,A_{\text{risk}} + 0.5\mathbb{I}[\text{Dep}], 1.5, 6.0)$ mo | $\text{clamp}(0.35 + 0.12 A_{\text{risk}} + 0.10 A_{\text{cur}} - 0.10 A_{\text{dil}}, 0.18, 0.65)$ | **Pure trait readout** ($\Delta w = 0$ baseline; 100% driven by character axes, congenital/earned traits, vitals, and macro) | Faithful emergent simulation of the specific born/grown character |
| **`cautious`** | `PresetCautious` | `6.0` months | `0.22` | `+0.60 w_health`, `+0.55 w_stress_relief`, `+0.80 w_risk_penalty`, `-0.40 w_career` (for speculative jumps), `BurnoutGuardStress = 50` | Debt-averse saver, high bond allocation, early `FocusRecover`, low-risk storylet picks, zero unbacked startups |
| **`ambitious`** | `PresetAmbitious` | `2.0` months | `0.40` | `+0.65 w_career`, `+0.50 w_wealth`, `+0.40 w_edu`, `-0.45 w_risk_penalty`, `BurnoutGuardStress = 72`, permits temporary BW up to `1.05 * Cap` | Targets top ladders/MBA/management/startups, higher equity weight, relocates for elite hubs, pushes until high stress |
| **`balanced`** | `PresetBalanced` | `3.5` months | `0.35` | `+0.25 w_social`, `+0.20 w_health`, `+0.20 w_edu`, `+0.15 w_wealth`, `BurnoutGuardStress = 62` | Steady progression across health, career, family bonds, and 40/60 bond-equity diversification |

### 2.4 Pause-on-Major-Milestone Guardrails (`MilestoneGuardrails`)

Every tick or candidate commitment evaluates all 8 milestone triggers cleanly against `pc.Autopilot.Milestones`:

| Field Name | Pre-Commit Interception (Before `Apply`) | Post-Tick / Interrupt Interception (After `StepOneTick`) |
| :--- | :--- | :--- |
| `MarriageOrProposal` | Before Autopilot executes `CmdMarry` or commits to an explicit marriage choice | On incoming marriage/proposal/divorce storylet (`personal_relationship_spark` commitment choices, future `v0.12.0` proposal/divorce interrupts) |
| `ChildBirthOrAdoption` | Before Autopilot executes `CmdHaveChild` | On tick where `RelChild` count increases via spontaneous/partner birth or adoption interrupt (`v0.12.0`) |
| `UniversityGraduation` | *(Does not block enrollment)* | On tick when `EnrolledDegree` clears into a newly minted `EarnedDegrees` entry (player sees diploma/prestige & chooses career pivot) |
| `LayoffOrTermination` | — | On `career_layoff_notice` interrupt (`PendingLayoff != nil`), involuntary termination, or owned firm bankruptcy liquidation |
| `ArrestIndictmentAudit` | — | When `LegalStatus` enters `UnderAudit` / `Indicted` / `Incarcerated` OR `tax_enforcement_hearing` / `tax_audit_notice` (plus `v0.16.0` arrest storylets) queues |
| `InternationalRelocation` | Before Autopilot executes `CmdRelocate` across distinct `CountryID`, `CmdPromoteAndRelocate`, or cross-border `CmdPassToHeir` | On `expat_posting` / `lab_exchange` foreign relocation offer or `v0.14.x` visa approval interrupt |
| `ChronicIllnessOrCrisis` | — | When `Health <= 30`, `ChronicBurnout == true`, `v0.10.2` Tier-2 (`Stress >= 78`) or Tier-3 (`Stress >= 95`) break, `health_scare`, `burnout_warning`, `stress_overwork_crisis`, OR acute solvency crash (`LiquidCashLocal == 0 && TotalArrearsUSD > 0 && !Bankrupt`) / `bankruptcy_restructure` |
| `DeathOrHeirSelection` | — | Immediately when `!actor.Alive` (End Screen / heir handoff via `CmdPassToHeir`) |

**Pause Semantics:**
1. When a milestone fires, `Engine.Advance` sets `res.PausedByMilestone = true`, stores `pc.Autopilot.PausedReason` as a localized `kernel.TextRef` key (e.g., `modern.autopilot.pause.layoff`), sets `pc.Autopilot.PausedTick = ws.Clock.Tick`, and **terminates `Advance()` cleanly** (preserving `PausedByInterrupt = len(ws.PendingInterrupts) > 0`).
2. Autopilot remains armed (`Enabled = true`), but **refuses to auto-step or auto-resolve the pausing beat** while `ws.Clock.Tick == pc.Autopilot.PausedTick` (or while the specific pausing `PendingInterrupt` ID remains at `PendingInterrupts[0]`), until the player resolves the interrupt OR clicks `[Auto]` / sends `CmdToggleAutopilot{ResumeAfterPause: true}`.

---

## 3. Whole-Character Multi-Factor Utility Scoring (`SplitRNG` Softmax)

### 3.1 Full 6-Dimension Character State Vector $\Phi(s)$

Constructed strictly read-only once per decision boundary in `modern.BuildCharacterProfile(ws, components, netWorthUSD, annualOutflowUSD, ...)` using **sorted entity/currency scans** (zero map iteration ordering leaks):

1. **Traits, Innate Aptitudes, Congenital & Earned (`internal/domain/modern/aptitude.go`):**
   - `Innate`: centered biases $b_a = (\text{attr}_a - 10) / 10 \in [-0.9, +1.0]$ for `Intellect`, `Charisma`, `Constitution`, `Resolve`, `Luck`, `WealthAffinity`, plus `EffectiveFitness` & `CognitiveEdge`.
   - 6 Opposing Personality Axes $\in \{-1, 0, +1\}$:
     - $A_{\text{amb}}$ (`ambitious` vs `content`)
     - $A_{\text{risk}}$ (`risk_taker` vs `cautious`)
     - $A_{\text{dil}}$ (`diligent` vs `relaxed`)
     - $A_{\text{cur}}$ (`curious` vs `practical`)
     - $A_{\text{emp}}$ (`empathetic` vs `calculating`)
     - $A_{\text{soc}}$ (`gregarious` vs `introverted`)
     - Special commitment flag `IsLoyal` (`"loyal"` from `commands_social.go:281`).
   - `CongenitalTraits`: `prodigy`, `quick`, `sports_talent`, `robust`, `charming`, `calm`, `lucky` vs `frail`, `lame`, `slow_learner`, `socially_awkward`, `high_strung`, `unlucky`.
   - `EarnedTraits` + `v0.10.2` coping traits: `scholar`, `athletic`, `sociable`, `disciplined`, `investor`, `resilient`, `community_pillar` vs `lazy`, `uneducated`, `unhealthy`, `anxious`, `reclusive`.

2. **Vitals, Allostatic Load & Bandwidth (`STRESSORS_AND_BURDEN_AUDIT.md`):**
   - `Health = actor.BaseStats["core:stat:health"]`, quadratic deficit $\text{Def}_{\text{hp}} = \max(0, (72 - \text{Health})/72)^2$.
   - `Stress = actor.BaseStats["core:stat:stress"]`, quadratic strain $\text{Str}_{\text{p}} = \text{clamp}((\text{Stress} - 35)/65, 0, 1.5)^2$.
   - `ChronicBurnout`, `EffectiveTraumaLoad` (0..42), `BandwidthUsed`, `BandwidthCap`, `BWHeadroom = BandwidthCap - BandwidthUsed`.
   - Overload forecast for candidate consuming $\Delta \text{BW} > 0$:
     $$\text{OverloadPenalty}(\Delta\text{BW}) = \begin{cases} 0 & \text{if } \text{BWUsed} + \Delta\text{BW} \le \text{BWCap}_{\text{eff}} \\ 0.18 \cdot (\text{BWUsed} + \Delta\text{BW} - \text{BWCap}_{\text{eff}})^{1.5} & \text{otherwise} \end{cases}$$
     where $\text{BWCap}_{\text{eff}} = \text{BWCap} + 4\cdot\mathbb{I}[\text{Preset}=\text{Ambitious}] - 4\cdot\mathbb{I}[\text{Preset}=\text{Cautious}]$.

3. **Education, Degrees, Faculty Fit, Licenses & Resume (`education.go`, `education_v08.go`, `career_experience.go`):**
   - `Education`, `EnrolledDegree` (`DegreeProgressMonths`), `EarnedDegrees` (tier rank `0..6`, `MajorID`, `SpecializationID`, `InstitutionTier` `v0.10.2`), `PublicationsCount`, `PatentsCount`.
   - Active jurisdiction credentials `ActiveCredTags` (via `modern.ActiveCredTags(..., WorkISO3)`).
   - `CareerHistory` experience map, current `CareerComponent` (`Rung`, `TenureMonths`, `Performance`, `MonthlySalaryUSD`, `EmployerDistress`), `UnemployedMonths`.
   - Career/Academic Fit Score $\text{Fit}(d) \in [0, 1]$ computed directly from `EvaluateCareerMajorMatch` & `ScoreCareerRelevance` (`/ 100.0`).

4. **Family, Dependents & Social Network:**
   - `AgeYears`, life horizon $H(\text{age}) = \text{clamp}((68 - \text{age})/50, 0.05, 1.0)$.
   - `HasSpouse`, `MinorChildrenCount`, `ParentalSupportAvailable` (`v0.10.2`: `Age <= 25 && ParentsBuffer >= 1.5x && Strength >= 50`), `FamilyWealthClass`.
   - Relationship summary across `RelSpouse`, `RelChild`, `RelParent`, `RelMentor`, `RelFriend`, `RelColleague`: `ContactCount`, `AvgStrength`, `MaxStrainContactID`, `LowStrengthPriorityCount` (`Strength < 60 || Strain >= 30`).

5. **Balance Sheet, Liquid Runway, Arrears/DTI, Assets & Businesses:**
   - `LiquidCashUSD` (FX-converted sum of positive liquid currency balances via `ws.Ledger.FXRates`, sorted currency iteration).
   - `MonthlyOutflowUSD`: `Rent + LivingTier + DebtService + ChildCosts + TaxRetainer` (minimum `$400 USD` floor to avoid divide-by-zero).
   - `RunwayMonths = LiquidCashUSD / MonthlyOutflowUSD`.
   - `ReserveTargetUSD = ReserveBufferMonths * MonthlyOutflowUSD`, `ExcessLiquidityUSD = LiquidCashUSD - ReserveTargetUSD`.
   - `NetWorthUSD`, `ArrearsUSD`, `DTI` (`MonthlyDebtServiceUSD / max(NetIncomeUSD, 1)`), `CreditScore` (`300..850`), `Bankrupt`.
   - Portfolio shares (`EquityPct`, `BondPct`, `PropertyCount`, `BusinessCount`, `SelfManagedBusinessCount` bounded to `<= 2` per `v0.10.2`).

6. **Macro, Legal & Tax Geography (`CountryComponent`, `CityComponent`, `legal/system.go`):**
   - `Inflation`, `PolicyRate`, `Unemployment`, `StabilityIndex`, `EffectiveTaxRate`, `WelfareTier`, `CurrencyFXToUSD`.
   - `ComplianceRisk` (`0..100`), `LegalStatus` (`Clean`, `UnderAudit`, `Indicted`, `Incarcerated`).
   - `CityRentIndex`, `CityCostOfLiving`, `MedianWageUSD`.

---

### 3.2 Exact Multi-Factor Utility Formula $U(o \mid \Phi)$

Every evaluated option across all 4 surfaces maps onto a typed `DecisionCandidate`:

```go
type OutcomeVector struct {
	NetWorthDeltaUSD   float64 // Immediate + 12m expected net worth change (USD minor units)
	MonthlyIncomeDelta float64 // Permanent/recurring monthly after-tax income delta (USD/mo)
	EducationDelta     float64 // Direct Edu / degree completion value
	CareerLiftScore    float64 // Expected normalized ladder/perf/experience progression [-2, +4]
	HealthDelta        float64 // Direct + 3m expected health points
	StressDelta        float64 // Direct + 3m expected stress points (negative = relief)
	SocialDelta        float64 // Expected bond strength / -strain change
	RiskExposure       float64 // Combined legal/compliance/insolvency/layoff variance risk [0..5]
	BandwidthDelta     int     // Net BW change (+ consumes, - frees)
	CashCostUSD        kernel.Amount // Upfront liquid cash outlay required
	TrackFit           float64 // [0..1] alignment with Major/License/Experience
	IsIrreversible     bool
	LegalHazard        bool
	MortalityHazard    float64
	AffinityTraits     []string
	ConflictTraits     []string
	DriverHint         kernel.TextRef // Primary action domain label
}
```

#### Step 1: Dimensionless Outcome Normalization
Let wage scale $W_{\text{ref}} = \max(12 \cdot \text{MedianWageUSD}, \$12{,}000\text{ USD})$.
- $u_{\text{wealth}} = \text{sign}(\Delta\text{NW})\cdot \ln\!\left(1 + \frac{|\Delta\text{NW}|}{0.25\,W_{\text{ref}}}\right) + 1.15\,\frac{\Delta\text{Income}\cdot 12}{W_{\text{ref}}}$
- $u_{\text{edu}} = \frac{\Delta\text{Edu}}{12.0}$
- $u_{\text{career}} = \Delta\text{CareerLift} \cdot (0.55 + 0.45\,\text{TrackFit})$
- $u_{\text{health}} = \frac{\Delta\text{Health}}{10.0}$
- $u_{\text{stress}} = \frac{-\Delta\text{Stress}}{10.0}$ *(positive when reducing stress!)*
- $u_{\text{social}} = \frac{\Delta\text{Social}}{12.0}$

#### Step 2: Whole-Character Dynamic Weights $w_k(\Phi, \text{Preset})$
Each weight multiplies its normalized axis and registers a named `DriverContribution`:
1. **Wealth / Runway Weight:**
   $$w_{\text{wealth}} = 0.90 + 0.70\,\max(0, 1 - \text{RunwayMonths}/3.0) + 0.25\,A_{\text{amb}} + 0.18\,\mathbb{I}[\text{investor}] - 0.15\,A_{\text{emp}} + \Delta w_{\text{wealth}}(\text{Preset})$$
2. **Education Weight:**
   $$w_{\text{edu}} = (0.85\,H(\text{age}) + 0.45\,A_{\text{cur}} + 0.35\,\mathbb{I}[\text{prodigy/scholar}] - 0.25\,\mathbb{I}[\text{lazy}]) \cdot (1 - 0.45\,\mathbb{I}[\text{Runway}<2\text{m} \land \text{Unemployed}]) + \Delta w_{\text{edu}}(\text{Preset})$$
3. **Career Weight:**
   $$w_{\text{career}} = 0.95 + 0.45\,A_{\text{amb}} + 0.30\,A_{\text{dil}} + 0.75\,\mathbb{I}[\text{Unemployed} \land \text{Age}\in[18,64]] + 0.25\,\text{HighUnempMacro} - 0.80\,\mathbb{I}[\text{Retired}] + \Delta w_{\text{career}}(\text{Preset})$$
4. **Health Weight:**
   $$w_{\text{health}} = 0.85 + 2.80\,\text{Def}_{\text{hp}} + 0.40\,\mathbb{I}[\text{Age}\ge 55] + 0.25\,\mathbb{I}[\text{robust/athletic}] + \Delta w_{\text{health}}(\text{Preset})$$
5. **Stress Relief Weight:**
   $$w_{\text{stress}} = 0.65 + 2.50\,\text{Str}_{\text{p}} + 1.60\,\mathbb{I}[\text{ChronicBurnout}] + 0.35\,\mathbb{I}[\text{anxious/high\_strung}] - 0.20\,A_{\text{dil}} - 0.20\,\mathbb{I}[\text{resilient}] + \Delta w_{\text{stress}}(\text{Preset})$$
6. **Social / Family Weight:**
   $$w_{\text{social}} = 0.55 + 0.45\,A_{\text{soc}} + 0.35\,A_{\text{emp}} + 0.80\,\text{FamilyStrain} + 0.35\,\mathbb{I}[\text{HasSpouse} \lor \text{MinorChildren}>0] + 0.25\,\mathbb{I}[\text{IsLoyal}] + \Delta w_{\text{social}}(\text{Preset})$$
7. **Risk Penalty Weight:**
   $$w_{\text{risk}} = \text{clamp}\!\left(1.00 - 0.50\,A_{\text{risk}} - 0.30\,\text{LuckBias} + 0.45\,\mathbb{I}[\text{MinorChildren}>0] + 0.65\,\text{DTI} + \Delta w_{\text{risk}}(\text{Preset}),\; 0.30,\; 2.80\right)$$

#### Step 3: Trait Affinity, Macro Regime & Resource Guard Penalties
- **Trait Affinity Term:**
  $$T_{\text{trait}} = +0.55\,\#\text{MatchedAffinityTraits} - 0.65\,\#\text{MatchedConflictTraits}$$
- **Macro & Legal Regime Term ($M_{\text{macro}}$):**
  - High Inflation ($\ge 0.06$): equities / real assets / wage-indexed ventures receive $+0.35\cdot(\text{Inflation}-0.04)/0.04$; nominal unindexed bonds/cash hoarding receive $-0.30$.
  - Tight Policy Rate ($\ge 0.06$): debt-financed buys (variable mortgages, business loans) receive $-0.40$, sovereign bonds / debt payoff receive $+0.35$.
  - High Unemployment ($\ge 0.09$): steady salaried retention receives $+0.55$; speculative job resignation receives $-1.20$.
  - Low Country Stability ($< 0.45$) / High ComplianceRisk ($\ge 45$): legal compliance / tax retainer / defensive liquidity receive $+0.70$; risky offshore/tax-evasion or illiquid capital commitments receive $-1.50$.
- **Liquidity & Bandwidth Constraint Penalty ($P_{\text{guard}}$):**
  - If `CashCostUSD > 0` and `(LiquidCashUSD - CashCostUSD) < ReserveTargetUSD`:
    - When `ExcessLiquidityUSD >= CashCostUSD`: `0`
    - When encroaching on emergency buffer (only allowed for essential medical/legal/survival/negative-runway mitigation!):
      $$P_{\text{buf}} = 2.20 \cdot \frac{\text{ReserveTargetUSD} - (\text{LiquidCashUSD} - \text{CashCostUSD})}{\max(\text{ReserveTargetUSD}, \$1{,}000)}$$
  - Plus `OverloadPenalty(BandwidthDelta)` (`0.18 * overload^1.5`).

#### Step 4: Final Total Utility & Temperature-Controlled Softmax (`SplitRNG`)
$$U(o \mid \Phi) = \sum_{k \in \{\text{wealth,edu,career,health,stress,social}\}} w_k u_k - w_{\text{risk}}\cdot\text{RiskExposure} + T_{\text{trait}} + M_{\text{macro}} - P_{\text{guard}} + \text{Hysteresis}(o)$$

1. **Canonical Candidate Sort:** Candidates are ALWAYS sorted deterministically by `CandidateID` (`cmp.Compare(a.ID, b.ID)`) before scoring or RNG draw.
2. **Margin Dominance Pruning:** Let $u_{\max} = \max_i U(o_i)$. Any candidate with $U(o_i) < u_{\max} - 6.0\,\tau$ is pruned cleanly so softmax never selects severely dominated/suicidal alternatives.
3. **Stabilized Softmax & RNG Draw:**
   $$w_i = \exp\!\left(\frac{U(o_i) - u_{\max}}{\tau}\right), \qquad P(o_i) = \frac{w_i}{\sum_j w_j}$$
   Draw uniform $r \in [0, 1)$ from `kernel.SplitRNG(ws.Seed, surfaceDomainTag, actor.ID, ws.Clock.Tick)` (`surfaceDomainTag` unique per surface & sub-slot, e.g. `"autopilot:interrupt:0"`, `"autopilot:opp:camp_12_likely"`, `"autopilot:focus"`, `"autopilot:lifestyle"`, `"autopilot:pro:career"`, `"autopilot:pro:edu"`, `"autopilot:pro:finance"`, `"autopilot:pro:social"`). Select first $o_i$ where cumulative $P \ge r$.

---

## 4. Complete Coverage Across All 4 Decision Surfaces

### Surface 1: Blocking `PendingInterrupt` Storylets (`resolveAutopilotInterrupts`)
Executed BEFORE `StepOneTick` and immediately POST `StepOneTick` (up to safety cap `8` chained non-milestone interrupts/tick):
1. Inspect `head := ws.PendingInterrupts[0]` (strict FIFO matching `commands.go:346`).
2. **Milestone Gate:** If `MatchesInterruptMilestone(head, pc.Autopilot.Milestones)` is true (e.g., `career_layoff_notice`, `tax_enforcement_hearing`, `tax_audit_notice`, `bankruptcy_restructure`, `health_scare`, `burnout_warning`, `stress_overwork_crisis`, `autopilot_guardrail`, marriage/birth/graduation/arrest interrupts), halt immediately with `PausedByMilestone = true`.
3. **Affordability Filter (`>= 1` Safe Choice Invariant):** Filter `head.Choices` by `e.CanAffordInterruptChoice(head.StoryletID, ch.ID)`. If zero choices are affordable (should never occur per `EVENTS_ELIGIBILITY_AUDIT.md`, defensive guard), halt cleanly with `PausedByMilestone = true` rather than failing `StepOneTick`.
4. **Candidate Mapping:**
   - **YAML Pack Storylets:** Read `StoryletDef.Choices` directly (`CostUSD`, `CashDeltaUSD`, `modern.EffectiveChoiceStressDelta(StressDelta, Traits, Affinity, Conflict)`, `HealthDelta`, `EducationDelta`, `ReputationDelta`, `CreditDelta`, `TraitAffinity`, `TraitConflict`, `GrantTrait`).
   - **Dynamic Procedural Storylets (`commands_modern.go:55-69`):**
     - `job_interview_screen`: `prepare_thoroughly` (+success odds, `-6 Stress` / BW cost) vs `wing_it` (`+risk`, `0` prep) vs `decline_invite` (only scored higher if employed in better-paying/higher-fit role).
     - `job_interview_panel`: `deep_dive_pitch` (`Intellect` + `AxCuriosity` + IC role fit) vs `leadership_pitch` (`Charisma` + `AxAmbition` + Mgmt/MBA) vs `steady_textbook` (`AxDiligence` / `cautious`).
     - `job_interview_offer`: `accept_offer` vs `negotiate_comp` (rewarded when `Charisma/Resolve` high and `Runway >= 2.5m`; heavily penalized when `Unemployed && Runway < 2.0m`) vs `decline_offer` (negative utility if unemployed, unless starvation reserve intact and offer `< 0.75 * TargetWage`).
     - `career_promotion_fork`: `choose_ic` (high `Intellect`, `AxCuriosity`, `prodigy`, IC faculty) vs `choose_mgmt` (high `Charisma`, `AxAmbition`, `AxSociability`, `MBA`) vs `stay_raise` (`BWHeadroom < 4` or `Stress >= 68` or `cautious`).
5. **Dispatch:** `Engine.Apply(CmdResolveInterrupt{InterruptID: head.ID, ChoiceID: chosen.ID})`.

### Surface 2: Desk `Opportunities` (`evaluateAutopilotOpportunities`)
Runs pre-tick for `Age >= 18` over `ws.Opportunities` (sorted by `ID`):
- Skip any opportunity already recorded in `pc.Autopilot.EvaluatedOppTicks[opp.ID]` unless it was explicitly pinned AND is now within `1` tick of `ExpiresAt` (`ws.Clock.Tick >= opp.ExpiresAt - 1`).
- **Four Legal Actions Evaluated:**
  1. `accept(full)` via `CmdAcceptOpportunity{Mode: "full"}` — if `Preview()` returns `Ready` and milestone gate clears (`expat_posting` abroad requires `!Guardrails.InternationalRelocation`).
  2. `accept(light)` via `CmdAcceptOpportunity{Mode: "light"}` — reduced cost/BW commitment (note `v0.10.2` / `EVENTS_ELIGIBILITY_AUDIT.md` audit fixes prevent `franchise_buyout.light` $0 exploit and zero out `pass` campaign abuse).
  3. `pin` via `CmdPinOpportunity{Pin: true}` — scored positively ONLY if opportunity utility beats threshold (`U >= +0.85`), fails affordability solely because cash arrives within 2 ticks (`CashNeeded <= Cash + 2*NetMonthlyIncome`), and `TicksLeft >= 2`.
  4. `decline(pass)` via `CmdAcceptOpportunity{Mode: "pass"}` (when clear mismatch / negative expected utility) OR silent defer when neutral (`-0.2 < U < +0.4`).
- **Category Scoring:**
  - `OppCatCareer` (`job_offer`, `headhunter_pitch`, `research_fellowship`): Compares offered `CareerDefID` salary, rung, and `EvaluateCareerMajorMatch` vs current employment; respects `+18%` switch hurdle if currently employed `< 6m`.
  - `OppCatUniversity` (`skill_grant`, `uni_scholarship`, `lab_exchange`): Strong bonus when `Education < 70` or seeking higher degree + `AxCuriosity` + age `< 40`.
  - `OppCatBusiness` (`micro_venture`, `cofounder_pitch`, `franchise_buyout`, `discount_property`): Checks `SelfManagedBusinessCount < 2` (`v0.10.2`), `ExcessLiquidity >= Price`, `AxAmbition`/`AxRisk`, macro rate/inflation.
  - `OppCatLife`: Balances cost, stress relief, and social value; strictly prohibits farming `opp:pass` (expected relief scored per `STRESS_RELIEF_AND_JOY_SPEC.md`: `0` on campaign opps, `-1.0` once organic).

### Surface 3: Monthly `FocusMode` & `LifestyleTier` Optimization (`optimizeFocusAndLifestyle`)
Evaluates BEFORE `StepOneTick`:
1. **`FocusMode` (`CmdSetFocus`, all 5 kernel modes):**
   - `FocusRecover`: Urgent quadratic boost when `Stress >= BurnoutGuardStress` (`50..72` by preset), `ChronicBurnout`, `Health < 48`, or `BWUsed > BWCap + 6`; trades off `-1.5/mo` career perf (`STRESSORS_AND_BURDEN_AUDIT.md`).
   - `FocusGrindCareer`: Employed with `Performance < 75` (unlocking `PromotionChance >= 72` threshold in `education.go:430`) OR `Ambitious` / `Diligent` climbing ladder when `Stress < 55`.
   - `FocusUpskill`: `Age < 18` student, active `EnrolledDegree != ""`, `Education < 55`, OR pursuing degree/credential prerequisite (`scholar`, `curious`).
   - `FocusNetwork`: Active `UnemployedMonths >= 1`, sparse social graph (`< 4` contacts), managerial branch focus, or `gregarious` / `charming` profile with low Stress `< 55`.
   - `FocusScoutDeals`: Adult with `ExcessLiquidityUSD >= $15,000` (local FX equiv) + `investor` / `Ambitious` / `WealthAffinity > 12`.
   - **Stickiness Inertia:** Active `ws.Focus` receives `+0.45` bonus so healthy ticks don't oscillate needlessly.
2. **`LifestyleTier` (`CmdSetLifestyle`):**
   - Evaluates quarterly (`ws.Clock.Tick % 3 == 0`) OR immediately on acute stress/runway shock (`RunwayMonths < 2.5` when tier > `LifestyleFrugal`):
     - `LifestyleFrugal`: Mandatory dominant choice if `RunwayMonths < 2.5` or `ArrearsUSD > 0` or `PresetCautious && Runway < 5.0m`.
     - `LifestyleModest`: Default equilibrium (`Runway >= 3.5m` & positive net monthly savings >= `10%`).
     - `LifestyleComfortable`: Enabled when `Runway >= 9.0m`, `SurplusRatio >= 0.30` AFTER upgrade cost, zero arrears, and `Stress >= 35` or `content`/`relaxed`.
     - `LifestyleLuxury`: Restricted strictly to affluent tiers (`NetWorthUSD >= $1.2M`, `Runway >= 18.0m`, `SurplusRatio >= 0.35`, status/luxury profile; blocked under `PresetCautious` unless ultra-wealthy excess).
   - **Hysteresis:** Current `pc.LifestyleTier` receives `+0.60` inertia bonus + `3`-tick voluntary upgrade cooldown (downgrades immediate).

### Surface 4: Proactive Life & Portfolio Commands (`executeAutopilotProactive`)
Evaluates once per tick pre-step (`Age >= 18`, max `<= 2` executed commands per tick across 4 domain slots in deterministic priority order):

| Slot | Evaluated Commands | Activation Criteria & Anti-Abuse Gates |
| :--- | :--- | :--- |
| **Slot A: Career & Business** | `CmdToggleJobSearch`, `CmdApplyJob`, `CmdSetBusinessLevers`, `CmdStartBusiness`, `CmdExitBusiness`, `CmdResignJob`, `CmdRetire` | - Unemployed (not full-time `Day` degree & `!Retired`): activates `CmdToggleJobSearch` (setting `TargetTrack` = top `ScoreCareerRelevance` track, `TargetBranch` = IC vs Mgmt per traits) and applies via `CmdApplyJob` to top board match with `InterviewOdds >= 0.30` (`3`-tick application cooldown).<br>- Employed upgrade: applies only if `ExpectedSalary >= 1.18 * CurrentSalary` AND `TenureMonths >= 6` (or firm `DistressLevel >= 2`).<br>- Business: tunes `CmdSetBusinessLevers` quarterly; opens business only if `SelfManaged < 2`, `ExcessLiquidity >= 1.4*SeedCost`, `Ambitious/RiskTaker/Balanced`; exits distressed firm if negative trailing EBITDA >= `6m` + insolvency risk.<br>- **Anti-churn lock:** `CmdResignJob` blocked within `12` ticks of hire; allowed ONLY for acute `ChronicBurnout` when `Runway >= 8m`.<br>- `CmdRetire`: when `Age >= PensionAge` & passive income/pension covers lifestyle & not extreme `Ambitious`. |
| **Slot B: Education, Children & Credentials** | `CmdEnrollEducation`, `CmdSetChildSchool`, `CmdBuyItem` | - Enrollment (`EnrolledDegree == ""`, `!Retired`): scans `QueryEducationCatalog` (including `v0.10.2` Free Public, `InstitutionTier`, `ScholarshipDiscount`, and `Pay via Parents` when eligible!). Computes NPV of degree lift over `H(age)` vs net tuition & BW (`BWUsed + Deg.BW <= BWCap_eff`), avoids predatory loans if `CreditScore < 620` or `DTI > 0.25`.<br>- Credentials (`CmdBuyItem` category `"credential"`): purchases matching license (`medical_board_license`, `bar_exam_license`, `pe_engineering_license`, `cfa_charter`, `cyber_cert`, etc.) when owning prerequisite degree, `ExamOdds >= 0.55`, not on retake cooldown, and `ExcessLiquidity >= Cost`.<br>- Essential Gear (`used_laptop`, `workstation_pro`, `health_plan_plus`, `solar_backup`, `commuter_car`): bought ONLY if missing tag, `ExcessLiquidity >= 1.5 * Price`, clear ROI/health need.<br>- `CmdSetChildSchool`: upgrades dependents (`public -> tutored -> private`) only when `MonthlySurplus >= 2.5 * IncrementalCost`. |
| **Slot C: Finance, Debt, Real Estate & Legal** | `CmdLegalDefense`, `CmdSellAsset`/`CmdSellBond` (liquidity rescue), `CmdBuyBond`, `CmdBuyAsset`, `CmdTakeMortgage` | - **Emergency Defense First:** If `LegalStatus` is `UnderAudit`/`Indicted` and affordable without starving -> `CmdLegalDefense`. If `Runway < 0.75m && ArrearsUSD > 0` -> sells smallest liquid bond/equity chunk (`6`-tick sell cooldown).<br>- **Mortgage (`CmdTakeMortgage`):** Only if `Age >= 24`, `Tenure >= 12m`, unowned primary residence, down payment leaves `>= ReserveTargetUSD` untouched, `DTI_after <= 0.32`, and `PolicyRate < 0.085` (or rental savings positive).<br>- **Monthly Surplus Investing:** Strictly allocates ONLY `InvestBudget = ExcessLiquidityUSD - ReserveMinOrderFloor` (keeping `ReserveTargetUSD` 100% intact!). Allocates split ratio `BondShare` (`Cautious`: `0.75`, `Balanced`: `0.40`, `Ambitious`: `0.15`, `PersonalityDriven`: `clamp(0.45 - 0.25*AxRisk - 0.15*HighInflation, 0.10, 0.85)`) across home sovereign bonds (`CmdBuyBond`) vs top-scoring regional/tech index equities (`CmdBuyAsset`) respecting macro `Valuation` & `Inflation`. |
| **Slot D: Social, Family & Wellness** | `CmdSocialAction`, `CmdMarry`, `CmdHaveChild`, `CmdRunCampaign`, `CmdBiotechTherapy` | - `CmdSocialAction` (`deepen_bond` / `celebrate` / `mentor_chat`): Targets lowest-strength/highest-strain core bond OR relieves moderate stress (`Stress >= 45`), strictly subject to `3`-tick per-target cooldown and `STRESS_RELIEF_AND_JOY_SPEC.md` `-4/mo` social cap.<br>- `CmdMarry` / `CmdHaveChild`: Eligible at `Age >= 22`, partner `Strength >= 78`, `Runway >= 4m`; **strictly pauses pre-commit if `MarriageOrProposal` / `ChildBirthOrAdoption` guardrail is ON!**<br>- `CmdRunCampaign`: Only when `UnemployedMonths >= 2 && len(Opportunities) == 0 && ExcessLiquidity >= 2*Cost` (engine enforces `6`-tick cooldown; `opp:pass` yields 0 stress bonus). |

---

## 5. Chronicle Decision Rationale Trace & Anti-Soft-Lock Guardrails

### 5.1 Localized Chronicle Template (`modern.chron.autopilot_decision`)

Every actual state change executed by Autopilot records ONE structured `kernel.TextRef` Chronicle entry (`category: "autopilot"`), strictly **throttled to `<= 2` entries per tick** and **never emitted for hold/no-op ticks**:

- **Locale Keys (`packs/modern-2026/locale/{en,ru}.yaml`):**
  ```yaml
  # en.yaml
  modern.chron.autopilot_decision:
    text: "Autopilot chose {{.Action}} — driven by {{.Driver1}} and {{.Driver2}}."
  modern.chron.autopilot_toggled:
    text: "Autopilot {{.State}} ({{.Preset}})."
  modern.chron.autopilot_paused:
    text: "Autopilot paused at milestone: {{.Reason}}."

  # ru.yaml
  modern.chron.autopilot_decision:
    text: "Автопилот выбрал «{{.Action}}» — ключевые факторы: {{.Driver1}} и {{.Driver2}}."
  modern.chron.autopilot_toggled:
    text: "Автопилот: {{.State}} ({{.Preset}})."
  modern.chron.autopilot_paused:
    text: "Автопилот приостановлен на важной вехе: {{.Reason}}."
  ```
- **Top-2 Driver Selection Algorithm (`modern.TopTwoDrivers`):**
  During utility computation of the winning candidate $o^*$, each active term produces a typed `DriverContribution{Family string, Magnitude float64, TextRef kernel.TextRef}`:
  - Examples of localized driver keys (`modern.autopilot.driver.*`):
    - `cautious_preset` / `ambitious_preset` / `balanced_preset`
    - `trait_cautious`, `trait_risk_taker`, `trait_ambitious`, `trait_curious`, `trait_diligent`, `trait_empathetic`, `trait_gregarious`
    - `high_stress` (`"high stress ({{.Val}})"` / `"высокий стресс ({{.Val}})"`)
    - `low_health` (`"low health ({{.Val}})"` / `"низкое здоровье ({{.Val}})"`)
    - `bandwidth_strain` (`"bandwidth strain"` / `"перегрузка времени"`)
    - `low_runway` (`"low cash runway ({{.Months}}m)"` / `"малый запас денег ({{.Months}} мес.)"`)
    - `cash_surplus` (`"healthy cash buffer"` / `"достаточный резерв средств"`)
    - `career_fit` (`"{{.Track}} background match"` / `"профильный опыт ({{.Track}})"`)
    - `unemployed_urgency` (`"active job gap"` / `"поиск работы"`)
    - `dependents` (`"family responsibilities"` / `"забота о семье"`)
    - `high_inflation` (`"elevated inflation"` / `"высокая инфляция"`)
    - `legal_risk` (`"compliance exposure"` / `"налоговый/правовой риск"`)
  - Deduplicate by `Family`, filter `Magnitude > 0.05`, sort descending by `(Magnitude, TextRef.Key)`, and take top 2 (`Driver1`, `Driver2`; fallback to `modern.autopilot.driver.balanced_baseline` if `< 2`).

### 5.2 Anti-Soft-Lock & Anti-Exploit Invariants

| # | Hazard Class | Structural Guarantee Enforced in Code |
| :--- | :--- | :--- |
| **1** | **Emergency Liquidity Drain** | All discretionary spends (`CmdBuyAsset`, `CmdBuyBond`, `CmdBuyItem`, `CmdRunCampaign`, `CmdStartBusiness`, `CmdTakeMortgage`, `CmdGiftSupport`, non-free `CmdEnrollEducation`, `CostUSD > 0` optional storylets) MUST pass `LiquidCashUSD - SpendUSD >= max(ReserveTargetUSD, $1,000 USD)`. Only critical health, legal defense, or survival arrears draw below buffer. |
| **2** | **Quit / Rehire & Buy / Sell Loops** | `CmdResignJob` hard-blocked for `12` ticks post-hire and requires `ChronicBurnout && Runway >= 8m`. Job switches require `>= +18%` expected net salary (unless unemployed or distressed firm). `CmdSellItem` never triggered unless `Runway < 0.5m`, paired with `12`-tick item repurchase cooldown. `CmdSetFocus` (`+0.45`) and `CmdSetLifestyle` (`+0.60`, `3`-tick upgrade cooldown) carry hysteresis inertia. |
| **3** | **Criminal / Fatal Risk Gate** | Options carrying `LegalHazard == true`, `ComplianceRiskDelta >= +15`, `HealthDelta <= -15`, or `MortalityHazard > 0.02` are **hard-excluded** under `Cautious` and `Balanced`, and under `PersonalityDriven`/`Ambitious` require BOTH high `AxRisk`/`calculating` AND severe stress/insolvency (`Runway < 0.5m && UnemployedMonths >= 6`), triggering milestone pause if legal/health consequences manifest. |
| **4** | **Relief / Campaign Loop Exploit** | Autopilot caps `deepen_bond` (`STRESS_RELIEF_AND_JOY_SPEC.md` `1`-tick cooldown, `-4/mo` cap + `3`-tick per-target cooldown), never triggers `CmdRunCampaign` while `Opportunities` remain unaddressed or within `6`-tick cooldown, and values campaign `pass` at `0` stress utility. |
| **5** | **`Engine.Advance` Interrupt Deadlock** | If `PendingInterrupts[0]` has zero affordable choices OR matches an active Milestone Guardrail, Autopilot halts `Engine.Advance` cleanly with `PausedByMilestone = true` instead of spinning or emitting invalid commands. Every tick enforces bounded iterations (`<= 8` interrupts, `<= 2` proactive commands). |

---

## 6. Exact Go Schema (`omitempty`), TUI Integration & Test Contract

### 6.1 `internal/domain/modern/components.go` & `autopilot.go`

```go
// AutopilotPreset configures the whole-character decision temperament overlay.
type AutopilotPreset string

const (
	PresetPersonalityDriven AutopilotPreset = "personality_driven" // default
	PresetCautious          AutopilotPreset = "cautious"
	PresetAmbitious         AutopilotPreset = "ambitious"
	PresetBalanced          AutopilotPreset = "balanced"
)

// MilestoneGuardrails specifies which life beats automatically pause Autopilot for player review.
type MilestoneGuardrails struct {
	MarriageOrProposal       bool `json:"marriage_or_proposal,omitempty"`
	ChildBirthOrAdoption     bool `json:"child_birth_or_adoption,omitempty"`
	UniversityGraduation     bool `json:"university_graduation,omitempty"`
	LayoffOrTermination      bool `json:"layoff_or_termination,omitempty"`
	ArrestIndictmentAudit    bool `json:"arrest_indictment_audit,omitempty"`
	InternationalRelocation  bool `json:"international_relocation,omitempty"`
	ChronicIllnessOrCrisis   bool `json:"chronic_illness_or_crisis,omitempty"`
	DeathOrHeirSelection     bool `json:"death_or_heir_selection,omitempty"`
}

// AutopilotState persists active policy, cooldowns, and milestone pause state inside PersonComponent.
// Zero-valued when disabled so legacy snapshots omit it cleanly.
type AutopilotState struct {
	Enabled                 bool                   `json:"enabled,omitempty"`
	Preset                  AutopilotPreset        `json:"preset,omitempty"`
	Milestones              MilestoneGuardrails    `json:"milestones,omitempty"`
	ManualGuardrailsBackup  bool                   `json:"manual_guardrails_backup,omitempty"`
	PausedReasonKey         string                 `json:"paused_reason_key,omitempty"`
	PausedTick              kernel.Tick            `json:"paused_tick,omitempty"`
	PausedInterruptID       string                 `json:"paused_interrupt_id,omitempty"`
	LastJobApplyTick        kernel.Tick            `json:"last_job_apply_tick,omitempty"`
	LastHireTick            kernel.Tick            `json:"last_hire_tick,omitempty"`
	LastLifestyleSwitchTick kernel.Tick            `json:"last_lifestyle_switch_tick,omitempty"`
	LastSocialTicks         map[uint64]kernel.Tick `json:"last_social_ticks,omitempty"`
	LastItemSellTicks       map[string]kernel.Tick `json:"last_item_sell_ticks,omitempty"`
	EvaluatedOppTicks       map[string]kernel.Tick `json:"evaluated_opp_ticks,omitempty"`
	LastAutoDecisionTick    kernel.Tick            `json:"last_auto_decision_tick,omitempty"`
}
```

Addition to `PersonComponent` (`internal/domain/modern/components.go`):
```go
	Autopilot AutopilotState `json:"autopilot,omitempty"`
```

Addition to `sim.AdvanceResult` (`internal/sim/engine.go:33`) and `wire.TickDeltaDTO` (`internal/sim/wire/dto.go:86`) & `sim.HUDView` (`internal/sim/queries.go`):
```go
	PausedByMilestone   bool            `json:"paused_by_milestone,omitempty"`
	AutopilotEnabled    bool            `json:"autopilot_enabled,omitempty"`
	AutopilotPreset     string          `json:"autopilot_preset,omitempty"`
	AutopilotPausedNote string          `json:"autopilot_paused_note,omitempty"`
```

### 6.2 `Engine.Advance` Execution Flow (`internal/sim/engine.go` & `autopilot.go`)

```
Advance(requestedTicks):
  for i := 0; i < requestedTicks; i++:
    if pc.Autopilot.Enabled:
      1. If len(PendingInterrupts) > 0:
           if isPausedAtInterrupt(head) -> return PausedByInterrupt=true, PausedByMilestone=true
           resolveAutopilotInterrupts(max=8) -> if milestone hit -> return PausedByMilestone=true
      2. evaluateAutopilotOpportunities()
      3. optimizeFocusAndLifestyle()
      4. executeAutopilotProactive(max=2) -> if pre-commit milestone hit -> return PausedByMilestone=true
    tr, err := e.StepOneTick() // ZERO changes to StepOneTick invariants & conservation!
    if pc.Autopilot.Enabled:
      5. Check post-tick state milestones (Birth, Graduation, LegalStatus change, Critical Health/Stress/Solvency, Death):
           if milestone -> set PausedReason, return PausedByMilestone=true
      6. If tr.TriggeredInterrupt:
           resolveAutopilotInterrupts(max=8) -> if milestone hit -> set PausedByInterrupt=true, PausedByMilestone=true, break
    else if tr.TriggeredInterrupt:
      res.PausedByInterrupt = true
      break
```

*Legacy Compatibility:* When `pc.Autopilot.Enabled == false`, `Engine.Advance` behaves **identically** bit-for-bit to baseline `v0.10.0`.

### 6.3 Proposed File Touch Matrix

| Package | File | Responsibility |
| :--- | :--- | :--- |
| `internal/domain/modern` | `autopilot.go`, `autopilot_test.go`, `components.go` | Pure state profile, utility scoring, softmax (`SplitRNG`), `AutopilotState` `omitempty` fields |
| `internal/sim` | `autopilot.go`, `autopilot_surfaces.go`, `autopilot_test.go`, `engine.go`, `queries.go`, `queries_actions.go`, `bootstrap.go` | `CmdToggleAutopilot`, 4 surface evaluators, Milestone engine, Chronicle rationale emission, `ActionCatSystem` rows |
| `internal/sim/wire` | `dto.go` | `PausedByMilestone`, `AutopilotEnabled`, `AutopilotPreset`, `AutopilotPausedNote` |
| `internal/systems/events` | `system.go`, `system_test.go` | Suppress legacy duplicate `autopilot_guardrail` interrupt ONLY when `pc.Autopilot.Enabled == true`; fix local-FX cash balance check for legacy mode |
| `internal/config` | `config.go`, `config_test.go` | `CurrentSchemaVersion = 2`, Autopilot UX defaults, v1->v2 normalization |
| `internal/tui` | `hud.go`, `settings_modal.go`, `autopilot_modal.go`, `actions_hub.go`, `keymap.go`, `model.go`, `items_view.go`, `mouse.go`, `layout_test.go` | Clickable `[Auto]` HUD pill, `[Ctrl+A]`, scrollable `[F2]` + Milestone modal, yield `runMonthlyAutoInvest` |
| `packs/modern-2026/locale` & `packs/core/locale` | `en.yaml`, `ru.yaml` | `modern.chron.autopilot_*`, `modern.autopilot.driver.*`, `modern.autopilot.pause.*`, `ui.settings.autopilot_*`, `ui.hud.auto_*` |
| `tools/balance` | `main.go`, `mc_autopilot.go` *(extends `v0.10.2` `-mc`)* | Register Autopilot archetypes (`personality_driven`, `cautious`, `ambitious`, `balanced`) in `N = 200` Monte Carlo runner |

### 6.4 Determinism, Coverage & Monte Carlo Verification Contract

1. **Kernel Purity & Ledger Conservation:**
   - Zero edits inside `internal/kernel/`.
   - Every test asserts `ws.Ledger.VerifyConservation() == nil` after multi-decade Autopilot runs across random countries (`186` country cohort).
2. **Bit-Exact Determinism Gate:**
   - `go test -count=5 -race ./internal/sim -run TestAutopilotDeterminism` verifies two independent `Engine` runs from identical seed & preset execute identical `CommandSequence`, identical `Chronicle` keys, and identical `NetWorthUSD` / `BaseStats` / `EarnedDegrees` / `CareerHistory` at Age 18, 30, 45, 65, and Death, AND snapshot encode/decode mid-run replays bit-identically.
   - `TestAutopilotInterruptSafeChoiceInvariant`: iterates every storylet in `packs/modern-2026/storylets.yaml` + all dynamic interrupts under `$0` cash & `Arrears > 0`, asserting zero deadlocks / zero `ErrInvalidCommand` failures.
3. **Behavioral Differentiation & Anti-Exploit Tests:**
   - `TestAutopilotPresetDivergence`: identical seed across `Cautious` vs `Ambitious` produces statistically distinct bond/equity allocations, career risk, and lifestyle trajectories; opposing traits (`cautious` vs `risk_taker`, `scholar` vs `practical`) produce divergent `PersonalityDriven` choices and matching `modern.chron.autopilot_decision` Top-2 drivers.
   - `TestAutopilotMilestonePauses`: verifies clean halt + `PausedByMilestone == true` on all 8 guardrail categories (marriage pre-commit, child birth, university graduation, layoff, indictment/audit, international move, burnout/health crisis, death) and resume flow via `CmdToggleAutopilot{ResumeAfterPause: true}`.
   - `TestAutopilotAntiSoftLockNoChurn`: verifies 600-tick runs never violate emergency liquidity reserve for discretionary purchases, never enter quit/rehire loops (< 12 ticks), and never spam `deepen_bond` / `run_campaign`.
4. **Package Coverage & TUI Layout Gates:**
   - Maintain CI thresholds (`AGENTS.md`): `domain/modern` & `sim` `>= 85%`, `tui` `>= 75%` (`80x24`, `100x30`, `120x36` EN & RU snapshot tests for HUD `[Auto]` pill, scrollable `[F2]`, and Autopilot Milestone modal).
5. **Balanced `N = 200` Monte Carlo Contract (`tools/balance -mc -seeds 200 -workers 8 -strict` from `BALANCE_METHODOLOGY_RESEARCH.md`):**
   - Full-lifespan `Autopilot` cohorts (`PersonalityDriven`, `Cautious`, `Ambitious`, `Balanced`, `Milestones: off`, `N = 200` UN WPP 186-country weighted births + USA/Core-6 baseline) MUST stay inside the locked `BALANCE_METHODOLOGY_RESEARCH.md` §3 KPI envelopes without triggering exploit alerts:
     - `PersonalityDriven` & `Balanced` trajectories stay within **`Balanced` (`p10/p50/p90`)** envelopes: Burnout rate `8%–22%`, Bankruptcy rate `1%–5%`, Peak NW `p50 $350k–$750k`, `p90 <= $2.5M`, zero billionaire glitches;
     - `Ambitious` trajectories stay within **`Grinder` / `Risk-Taking Founder` (`p10/p50/p90`)** envelopes: Peak Rung `p50 >= 4`, Burnout rate `<= 55%` (never trivial `0%`, never universal `> 70%`), Bankruptcy `<= 32%`, zero `> $2B` infinite compounding exploits;
     - `Cautious` trajectories stay within **`Frugal Investor` (`p10/p50/p90`)** envelopes: Burnout rate `<= 10%`, Bankruptcy rate `<= 2%`, `p50 >= $650k` Peak NW.
