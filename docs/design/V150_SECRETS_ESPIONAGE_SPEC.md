# Technical Specification: Worldline `v1.5.0` — Secrets, Fog-of-War & Espionage (`internal/systems/secrets`)

- **Target Release:** `v1.5.0` *(Note: `docs/architecture/ROADMAP.md` originally tracked this backlog item as `v1.3.0`, and `docs/architecture/IMPLEMENTATION_PLAN.md:288` listed `internal/systems/secrets` under `v0.3+`; it is scheduled as `v1.5.0` on top of the shipped `v1.0.0` GA kernel and post-`v1.0.0` golden-save/UI-Kit/professions/aptitude/dynasty/business milestones.)*
- **Repository Root:** `/home/dolf/Projects/dolfbarr/worldline`
- **Primary Packages:** `internal/domain/modern`, `internal/systems/secrets`, `internal/systems/{legal,politics,markets,social,business,crime,events,household}`, `internal/sim`, `internal/tui`, `packs/modern-2026`, `cmd/playthrough`
- **Kernel Modifications Required:** **Zero** (`ADR-0001-universal-kernel.md:37`; `SnapshotFormatVersion` remains `3` at `internal/kernel/snapshot.go:11`).

---

## 1. Architectural Fit & Package DAG Compliance

### 1.1 Existing Day-1 Hooks & Architectural Anchors
- **Universal Kernel (`docs/architecture/ADR-0001-universal-kernel.md:13-37`):** New domains register strongly typed components via `kernel.RegisterComponent[T]` (`internal/kernel/entity.go:180-203`), implement `kernel.System` (`internal/kernel/state.go:23-27`), and communicate strictly through `WorldState` components, `RelationGraph`, `ContractStore`, and `EventBus` (`internal/kernel/bus.go:32-112`).
- **Roadmap Scope (`docs/architecture/ROADMAP.md`):** Explicitly deferred to Post-`v1.0.0` to build on top of `v0.12.2` secret affairs (`RelModeAffairSecret`), `v0.17.0` T1–T3 crime/delayed investigations, `v0.17.1` syndicates/bribes/informants/WITSEC, `v0.17.2` civic offices/scandals, `v0.20.2` IPOs/`CapTable`, and `v0.21.3` non-criminal civil lawsuits (`CivilKindDefamationNDA`, `CivilKindIPPatent`).

### 1.2 Static `depguard` Boundaries (`.golangci.yml`)
Verified against `.golangci.yml:20-152` and `AGENTS.md:7-21`:

| Package | Allowed Internal Imports | Denied Imports (`.golangci.yml`) |
| :--- | :--- | :--- |
| `internal/domain/modern` | `worldline/internal/kernel` only | `internal/systems`, `internal/sim`, `internal/storage`, `packs` (`domain_modern_isolation`, `:78-89`) |
| `internal/systems/secrets` | `worldline/internal/kernel`, `worldline/internal/domain/modern`, `worldline/internal/statsdb` | `internal/sim`, `internal/storage`, `internal/tui`, `internal/i18n`, `packs`, `gopkg.in/yaml.v3` (`systems_isolation`, `:104-119`), `math/rand` (`no_global_math_rand`, `:140-146`), and **all sibling `internal/systems/*`** (`AGENTS.md:17`) |
| `internal/sim` | Orchestrator (`kernel`, `domain/modern`, `systems/*`, `packs`, `storage`, `statsdb`, `i18n`, `sim/wire`) | `math/rand` (`:140-146`) |
| `internal/tui` | `config`, `sim`, `sim/wire`, `kernel`, `i18n`, `domain/modern` (constants/read helpers) | `math/rand` (`:140-146`) |

**Required `.golangci.yml` Gap Closure:**
Currently `systems_isolation` (`.golangci.yml:104-119`) blocks `sim`, `storage`, `tui`, `i18n`, `packs`, and `yaml.v3`, but does **not** statically block sibling system imports (e.g., `secrets` importing `legal`). Add a dedicated `depguard` rule under `.golangci.yml:119`:

```yaml
        secrets_no_sibling_systems:
          files:
            - "**/internal/systems/secrets/**"
          deny:
            - pkg: "worldline/internal/systems/"
              desc: "internal/systems/secrets must never import sibling domain systems; communicate via WorldState, RelationGraph, and EventBus"
```

Because `internal/systems/secrets` is a flat single package with no subpackages, denying `worldline/internal/systems/` statically enforces the zero-sibling-import DAG invariant at lint time. All shared structs, enums, event payloads, pure odds helpers, and `FindOrCreateSecretsStore` live in `internal/domain/modern/secrets.go` and `internal/domain/modern/events.go`.

### 1.3 Tick Pipeline Phase Placement & EventBus Wiring
Current pipeline order in `internal/sim/bootstrap.go:445-494` (sorted by `(Phase, RegistrationOrder)` in `Engine.RegisterSystem`, `internal/sim/engine.go:183-191`):
1. `PhaseWorldMacro (0)`: `macro`, `simlod`, `techwaves`, `politics`
2. `PhasePolicy (1)`: `policy`
3. `PhaseMarkets (2)`: `markets`
4. `PhaseAIAgents (3)`: `agents`
5. `PhasePlayer (4)`: `migration`, `career`, `business`, `crime`, `housing`, `social`, **`secrets` (NEW)**, `hobbies`, `household`, `health`
6. `PhaseEvents (5)`: `opportunities`, `events`, `legal`
7. `PhaseAccounting (6)`: `accounting`

**Rationale for `PhasePlayer` placement (after `crime` & `social`, before `household`):**
1. Any secret created or updated in-tick by `business` (tainted fronts), `crime` (rackets/bribes/informants), or `social` (secret affairs/unplanned affair pregnancy) is synced into `CompSecrets` during the same tick.
2. Active covert operations (`CovertOpRecord`) and double-life concealment bandwidth (`modern.SecretsBandwidthCost`) are evaluated immediately by `household.Tick` (`internal/systems/household/system.go:934-947`) in the same phase.
3. Because `Engine.StepOneTick()` drains `e.Bus.Drain(ctx)` immediately after **each** system's `Tick()` (`internal/sim/engine.go:211-218`), `EventSecretExposed` emitted by `secrets.Tick` is consumed synchronously by `legal`, `politics`, `markets`, `social`, `business`, and `crime` **before** `events` (QBN storylets) and `legal` (enforcement/pretrial) execute in `PhaseEvents`.
4. `accounting.Tick` (`PhaseAccounting`) settles recurring `nda_hush_money` contracts; on shortfall, `accounting` emits `EventContractDefault` (`internal/systems/accounting/system.go:847-860`), drained immediately into `secrets.onContractDefault`.

**Bootstrap Wiring Changes (`internal/sim/bootstrap.go:446-494`):**
- Instantiate `secretsSys := secrets.New(capPool.ID)`, call `secretsSys.Subscribe(eng.Bus)`, and `eng.RegisterSystem(secretsSys)` between `socialSys` (`:486`) and `hobbies.New()` (`:487`).
- Promote `legalSys := legal.New()`, add `legalSys.Subscribe(eng.Bus)` (currently `legal.New()` at `:492` has no `Subscribe` call), and register `legalSys`.
- Extend existing `Subscribe(bus)` methods on `politics` (`internal/systems/politics/system.go:24`), `markets` (`internal/systems/markets/system.go:36`), `social` (`internal/systems/social/system.go:482`), `business` (`internal/systems/business/system.go:36`), and `crime` (`internal/systems/crime/system.go:27`).

**EventBus Cycle & Wave-Depth Safety (`internal/kernel/bus.go:15,82-112`):**
- `DefaultMaxEventWaveDepth = 16`, `DefaultMaxEventsPerTick = 100_000`.
- **Idempotency Guard:** `SecretRecord.ExposedTick` is stamped (`ws.Clock.Tick`) **before** `ctx.Bus.Emit(EventSecretExposed)`. All subscribers check `p.SecretID` / `ExposedTick` and never re-emit `EventSecretExposed` for an exposed record. `secrets.onTaxAudit` only elevates `EvidenceStrength` on unexposed financial records (`ExposedTick == 0`) without re-emitting exposure. Maximum BFS wave depth across the entire cascade is **2**.

---

## 2. Core Data Model (`CompSecrets` / `SecretRecord`)

### 2.1 Storage Topology & `v1.0.0` Save Compatibility
Mirroring `CompMacroRegime` on `MacroRegimePoolDefID = "modern:pool:macro_regime"` (`internal/domain/modern/components.go:28,31`, `internal/domain/modern/macro_shocks.go:19-56`), all secrets, fog-of-war dossiers, covert ops, and insider tips persist on a single canonical `$0`-balance `KindPool` entity:

- **Component Constant (`internal/domain/modern/components.go:30-32`):**
  - `CompSecrets = "modern:secrets"`
  - `SecretsPoolDefID = "modern:pool:secrets"`
- **Registry Registration (`internal/domain/modern/components.go:1568-1598`):**
  - `kernel.RegisterComponent[SecretsStoreComponent](reg, CompSecrets, 1, nil)`
- **Zero Churn on Existing Structs:** Zero new fields required on `PersonComponent`, `FirmComponent`, `CountryComponent`, `SocialProfileComponent`, or `SyndicateProfileComponent`. Action cooldowns reuse `PersonComponent.CommandCooldowns` (`components.go:721`).
- **Save-Safe Lazy Hydration:**
  - Read-only queries (`QuerySecrets`, `QueryHUD`, `QuerySocial`, `Plan()`) call `modern.FindSecretsStore(ws, reg)` which returns `(nil, SecretsStoreComponent{}, false)` cleanly when absent on `v1.0.0` golden saves (zero mutation during read/Preview).
  - Mutating paths (`secrets.Tick`, `Execute()`) call `modern.FindOrCreateSecretsStore(ws, reg)` to lazily spawn `modern:pool:secrets` (`KindPool`, `Alive: true`, `$0` ledger balance).
  - Existing `v1.0.0` golden fixtures (`testdata/golden/v1.0.0/*` per [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)) decode cleanly at `SnapshotFormatVersion = 3`, pass fixed-point `Encode -> Decode -> RebuildIndexes -> Encode`, and preserve `VerifyConservation() == nil`.

### 2.2 Secret Categories & Closed Kind Taxonomy (`internal/domain/modern/secrets.go`)
Closed string enums (enforced by `exhaustive` linter `.golangci.yml:151-152` and `packs/packcheck.go`):

| Category Constant | Kind Constant | Primary Subject Kind | Domain Coupling & Existing Source | Default Statute (Ticks) |
| :--- | :--- | :--- | :--- | :---: |
| `SecretCatPersonal` (`"personal"`) | `SecretKindHiddenAffair` (`"hidden_affair"`) | `KindPerson` | `RelModeAffairSecret` (`relationships_v122.go:17`), `CmdStartAffair` (`commands_expanded_v122.go:15`) | `0` (none) |
| `SecretCatPersonal` | `SecretKindUndisclosedAddiction` (`"undisclosed_addiction"`) | `KindPerson` | `HabitAlcohol`/`HabitSubstance` at `HabitStageDependent` (`habits.go:14-19`) | `0` (none) |
| `SecretCatPersonal` | `SecretKindHiddenPaternity` (`"hidden_paternity"`) | `KindPerson` | Affair/casual conception (`components.go:760`, `social/expanded_v122.go`) with undisclosed biological parent | `0` (none) |
| `SecretCatFinancial` (`"financial"`) | `SecretKindUndeclaredOffshore` (`"undeclared_offshore"`) | `KindPerson` | `PersonComponent.OffshoreBalanceUSD >= 5_000_000` (`components.go:654`, `legal/system.go:28`) | `72` (6y IRC §6531) |
| `SecretCatFinancial` | `SecretKindInsiderTrading` (`"insider_trading"`) | `KindPerson` | `OffenseInsiderTrading` (`crime.go:21`) or pre-earnings trade using `InsiderTipRecord` | `60` (5y SEC/18 USC §3282) |
| `SecretCatFinancial` | `SecretKindAccountingFraud` (`"accounting_fraud"`) | `KindBusiness` / `KindFirm` / `KindPerson` | `OffenseShellTaxFraud`, `OffenseEmbezzlement`, `FirmComponent.TaintedProceedsUSD` (`components.go:389`) | `72` (6y) |
| `SecretCatFinancial` | `SecretKindTradeSecretTheft` (`"trade_secret_theft"`) | `KindBusiness` / `KindPerson` | `CmdCorporateEspionage(mode="trade_secret")` targeting rival firm / `PatentRecord` (`components.go:552`) | `60` (5y) |
| `SecretCatCivic` (`"civic"`) | `SecretKindBribery` (`"bribery"`) | `KindPerson` | `SyndicateProfileComponent.Bribes` (`components.go:1525`), `StoryletCivicKickback`, `CmdAcceptIllicitCampaignFunds` | `60` (5y) |
| `SecretCatCivic` | `SecretKindElectionInterference` (`"election_interference"`) | `KindPerson` | Covert dark-money / disinformation ops during `CivicOfficeState.CampaignActive` (`components.go:959`) | `60` (5y) |
| `SecretCatCivic` | `SecretKindKompromat` (`"kompromat"`) | `KindPerson` | Actionable compromising dossier on rival exec, `RelCorruptOfficial`, or civic opponent / extortion trail | `0` (political/reputational) |
| `SecretCatCriminal` (`"criminal"`) | `SecretKindUnsolvedOffense` (`"unsolved_offense"`) | `KindPerson` | Undetected T1–T3 offenses & `DelayedInvestigation` (`crime.go:13-23`, `components.go:848`) | `60` (5y) / `84` (7y violent/org) |
| `SecretCatCriminal` | `SecretKindInformantIdentity` (`"informant_identity"`) | `KindPerson` | `CrewMemberRecord.IsInformant` (`components.go:1511`), `PrisonState.SnitchFlag` (`:1034`), `InWitnessProtection` (`:1560`) | `0` (lifetime underworld) |

### 2.3 Exact Go Struct Definitions (`internal/domain/modern/secrets.go`)
All slices are maintained strictly sorted by canonical ID (zero map iteration in simulation/serialization; bounded capacity for `< 0.15 ms/tick` soak SLA):

```go
const (
	MaxActiveSecrets   = 64
	MaxArchivedSecrets = 32
	MaxActiveCovertOps = 4
	MaxInsiderTips     = 6

	// Epistemic Fog-of-War tiers (IntelKnowledgeRecord.Tier).
	IntelUnknown   uint8 = 0
	IntelSuspected uint8 = 1
	IntelConfirmed uint8 = 2
)

// SecretRecord stores one canonical concealed fact, its proof quality, holders, witnesses,
// active NDA containment link, and statutory expiration.
type SecretRecord struct {
	ID                    string            `json:"id"`                                // "sec_000001" (monotonic NextSeq)
	SubjectID             kernel.EntityID   `json:"subject_id"`                        // Person or Business/Firm
	RelatedEntityID       kernel.EntityID   `json:"related_entity_id,omitempty"`       // Lover, child, target firm, or KindMarket
	Category              string            `json:"category"`                          // personal | financial | civic | criminal
	Kind                  string            `json:"kind"`                              // 1 of 12 SecretKind* constants
	Severity              float64           `json:"severity"`                          // 1..100
	EvidenceStrength      float64           `json:"evidence_strength"`                 // 0..100 (<35 weak, 35..69 mod, >=70 strong)
	HolderIDs             []kernel.EntityID `json:"holder_ids,omitempty"`              // Sorted unique entities holding actionable proof
	WitnessIDs            []kernel.EntityID `json:"witness_ids,omitempty"`             // Sorted unique witnesses with leak hazard
	SilencedWitnessIDs    []kernel.EntityID `json:"silenced_witness_ids,omitempty"`    // Sorted witnesses bound by active NDA
	CreatedTick           kernel.Tick       `json:"created_tick"`
	ExposedTick           kernel.Tick       `json:"exposed_tick,omitempty"`            // 0 = concealed; >0 = immutable exposed tick
	ExposureChannel       string            `json:"exposure_channel,omitempty"`        // whistleblower | investigative_press | blackmail_leak | preemptive_confession | regulatory_audit | rival_dump
	NDAContractID         kernel.ContractID `json:"nda_contract_id,omitempty"`         // Active kernel.Contract (Kind: "nda_hush_money")
	NDAExpiresTick        kernel.Tick       `json:"nda_expires_tick,omitempty"`
	StatuteExpiryTick     kernel.Tick       `json:"statute_expiry_tick,omitempty"`     // 0 = no statute expiry
	CountryISO3           string            `json:"country_iso3,omitempty"`
	IllicitAmountUSD      kernel.Amount     `json:"illicit_amount_usd,omitempty"`      // Rescaled on USD redenomination
	PreemptivelyConfessed bool              `json:"preemptively_confessed,omitempty"`
	ShredCount            int               `json:"shred_count,omitempty"`             // Diminishing returns + obstruction risk
	LeverageDemandActive  bool              `json:"leverage_demand_active,omitempty"`
	DemanderID            kernel.EntityID   `json:"demander_id,omitempty"`
	DemandAmountLocal     kernel.Amount     `json:"demand_amount_local,omitempty"`     // Rescaled on local currency redenomination
	DemandCurrency        kernel.ResourceID `json:"demand_currency,omitempty"`
}

// IntelKnowledgeRecord tracks Fog-of-War discovery state per (ViewerID, SecretID).
type IntelKnowledgeRecord struct {
	ViewerID        kernel.EntityID `json:"viewer_id"`
	SecretID        string          `json:"secret_id"`
	Tier            uint8           `json:"tier"`                      // IntelUnknown | IntelSuspected | IntelConfirmed
	Confidence      float64         `json:"confidence,omitempty"`      // 0..100
	SourceChannel   string          `json:"source_channel,omitempty"`  // pi | corp_espionage | rumor | witness | counter_intel
	LastUpdatedTick kernel.Tick     `json:"last_updated_tick,omitempty"`
}

// CovertOpRecord tracks a multi-month active PI, espionage, or counter-intelligence operation.
type CovertOpRecord struct {
	ID              string            `json:"id"`
	OperatorID      kernel.EntityID   `json:"operator_id"`
	TargetID        kernel.EntityID   `json:"target_id"`
	OpKind          string            `json:"op_kind"` // pi_basic | pi_corporate | corp_insider_tip | corp_trade_secret | corp_dirt | counter_sweep
	Scope           string            `json:"scope,omitempty"`
	StartedTick     kernel.Tick       `json:"started_tick"`
	ResolveTick     kernel.Tick       `json:"resolve_tick"`
	EscrowCostLocal kernel.Amount     `json:"escrow_cost_local,omitempty"`
	Currency        kernel.ResourceID `json:"currency,omitempty"`
	BandwidthCost   int               `json:"bandwidth_cost,omitempty"`
	SuccessOdds     float64           `json:"success_odds,omitempty"`
	DetectionRisk   float64           `json:"detection_risk,omitempty"`
}

// InsiderTipRecord stores a time-limited actionable pre-earnings/idiosyncratic market tip.
type InsiderTipRecord struct {
	ID                 string          `json:"id"`
	HolderID           kernel.EntityID `json:"holder_id"`
	MarketID           kernel.EntityID `json:"market_id"`
	TargetFirmID       kernel.EntityID `json:"target_firm_id,omitempty"`
	PredictedDirection int             `json:"predicted_direction"` // +1 bullish | -1 bearish
	MagnitudeBps       int64           `json:"magnitude_bps,omitempty"`
	ExpiresTick        kernel.Tick     `json:"expires_tick"`
	SourceSecretID     string          `json:"source_secret_id,omitempty"`
	Consumed           bool            `json:"consumed,omitempty"`
}

// SecretsStoreComponent (`modern:secrets`, SchemaVersion 1) persists on modern:pool:secrets.
type SecretsStoreComponent struct {
	NextSeq               uint64                 `json:"next_seq,omitempty"`
	Secrets               []SecretRecord         `json:"secrets,omitempty"`
	IntelDossiers         []IntelKnowledgeRecord `json:"intel_dossiers,omitempty"`
	ActiveOps             []CovertOpRecord       `json:"active_ops,omitempty"`
	InsiderTips           []InsiderTipRecord     `json:"insider_tips,omitempty"`
	CounterIntelUntilTick kernel.Tick            `json:"counter_intel_until_tick,omitempty"`
	CounterIntelActorID   kernel.EntityID        `json:"counter_intel_actor_id,omitempty"`
}
```

### 2.4 Fog-of-War Epistemic Projection Rules (Play Mode vs Sandbox Mode)
Mode detection follows existing Worldline semantics (`internal/domain/modern/components.go:644`, `internal/domain/modern/defs.go:55-56`, `internal/tui/model.go:1489-1498`, `internal/tui/drawer.go:716-725`):
- **Play Mode:** `pc.Mode != modern.LaunchModeCustomBirth` (`"random_birth"`).
- **Sandbox Mode:** `pc.Mode == modern.LaunchModeCustomBirth` (`"custom_birth"`).

| Relationship to Secret | Epistemic Tier | Play Mode Projection (`QuerySecrets` / `[i]` Drawer) | Sandbox Mode Projection (`IsSandbox == true`) |
| :--- | :--- | :--- | :--- |
| **Other entity's secret** (`SubjectID != actor`) | `IntelUnknown` | **Strictly omitted** from all DTOs (zero count/kind/severity leakage). Ambient hints appear only via organic `Strain`/`ComplianceRisk`/gossip storylets. | Shown **only** inside dedicated `[Sandbox Omniscience]` section with `[Hidden in Play]` badge, showing raw `Kind`, `Severity`, `EvidenceStrength`, `HolderIDs`, `WitnessIDs`, `StatuteExpiryTick`. |
| **Other entity's secret** | `IntelSuspected` | Shows `SubjectID`, `Category`, coarse severity (`Low`/`High`/`Critical`), masked kind (`"Suspected financial irregularity"`), `"1+ possible witness"`. Unlocks `CmdHirePI` (`+0.45` log-odds lead bonus); blocks blackmail & press leak. | Full fields + exact `Confidence` & `HolderIDs`, still badged `[Suspected — PI required for leverage]`. |
| **Other entity's secret** | `IntelConfirmed` (`actor` in `HolderIDs`) | Full visibility: exact `Kind`, `Severity`, `EvidenceStrength` (`Weak`/`Moderate`/`Strong`), known `WitnessIDs`, `StatuteExpiryTick`, active `NDAContractID`. Unlocks `CmdDemandBlackmail` & `CmdLeakToPress`. | Identical + exact numeric monthly leak probability. |
| **Player's own secret** (`SubjectID == actor`) | Own (`ExposedTick == 0`) | Player sees own `Kind`, `Severity`, direct `WitnessIDs` (lover, bribed official, co-founder), active `NDAContractID`, `StatuteExpiryTick`, and coarse **`ExposureRiskBand`** (`Quiet`/`Whispers`/`Heat`/`Imminent`). **External `HolderIDs` (rival PIs, journalists, secret informants) are HIDDEN until revealed by `CmdCounterIntel(sweep_leaks)` or `RelCorruptOfficial` tip-off.** | Also displays hidden external `HolderIDs`, exact `EvidenceStrength`, and exact monthly leak/whistleblower hazard `%`. |

**Hard Replay-Parity Invariant:** `IsSandbox` is strictly a **read-only projection flag** in `internal/sim/queries_secrets.go` and `internal/tui/`. Every `CommandHandler.Plan()` checks `slices.Contains(sec.HolderIDs, actor.ID)` (or `sec.SubjectID == actor.ID`), never `pc.Mode == LaunchModeCustomBirth`, guaranteeing bit-exact command parity across modes.

---

## 3. Mechanics, Player/NPC Action Surface & Exposure Cascade

All player mutations live in `internal/sim/commands_secrets.go`, implement two-phase `CommandHandler` (`Plan` read-only zero-RNG / `Execute` verified by `Plan.GuaranteedDeltas == Execute` in `internal/sim/plan_parity_test.go`), use `modern.ComputeLogOdds` and `modern.AnnualToTickHazard`, scale all USD real-2026 baselines via `modern.ScaleUSDReal2026ToLocal`, use `kernel.MulDiv` (`internal/kernel/types.go:117`) for all fixed-point ratios, and route every monetary transfer through existing SFC clearing accounts (`actor.ID`, NPC `target.ID`, `cc.HouseholdPoolID`, `cc.TreasuryID`, `e.CapPoolID`).

### 3.1 Two-Phase Command Catalog (`internal/sim/commands_secrets.go`)
All 8 commands have `CommandDurationMonths == 0` in `internal/sim/commands.go:111` (multi-month ops advance asynchronously via `CovertOpRecord` in `SecretsStoreComponent.ActiveOps` so they never lock unrelated actions).

| Command Constant (`Type`) | Payload Fields | SFC Cash Flow (`From -> To`, Ledger Reason) | Cooldown / BW | `SplitRNG` Tag & Dual-Odds Formula |
| :--- | :--- | :--- | :--- | :--- |
| `CmdHirePI` (`"hire_pi"`) | `TargetID`, `Scope`, `Tier` (`1` local / `2` corp intel) | T1 `$2,500` / T2 `$15,000` real USD scaled -> `PayWithAutoFX(actor -> cc.HouseholdPoolID, "secrets:pi_retainer")` | `3m` per target; `+4 BW` (`2m` op) | `SplitRNG(seed, "secrets:pi_resolve", targetID, tick)`<br>**Success** (`[0.12, 0.92]`): base `0.48` (T1) / `0.72` (T2), `+0.45` if `IntelSuspected`, `+0.06*(INT-10)`, `+0.30` if `RelFixer`/`RelCorruptOfficial`, `-0.20` if `RuleOfLaw >= 85`.<br>**Detect Risk** (`[0.03, 0.55]`): base `0.10` (T1) / `0.06` (T2), `+0.05*(target.INT-10)`, `+0.55` if target has `personal_security_detail` item (`v0.20.3` UHNW sub). |
| `CmdCorporateEspionage` (`"corporate_espionage"`) | `TargetFirmID`, `MarketID`, `Mode` (`"insider_tip" \| "trade_secret" \| "competitor_dirt"`), `BeneficiaryBizID` | `$8,000` (`insider_tip`), `$20,000` (`competitor_dirt`), `$35,000` (`trade_secret`) real USD scaled -> `PayWithAutoFX(actor -> cc.HouseholdPoolID, "secrets:corp_espionage")` | `12m` global; `+8 BW` (`2m` op) | `SplitRNG(seed, "secrets:corp_esp", targetID, tick)`<br>**Success** (`[0.15, 0.88]`): base `0.56`, `+0.08*(INT-10)`, `+0.012*(Edu-55)`, `+0.35` if actor/contact works in target sector.<br>**Detect Risk** (`[0.06, 0.65]`): base `0.18`, `+0.015*(RuleOfLaw-60)`, `+0.25` if target is public IPO (`PublicMarketID != 0`), `-0.05*(INT-10)`. |
| `CmdLeakToPress` (`"leak_to_press"`) | `SecretID`, `Anonymous bool` | `$0` (if actor breaches own NDA as payee: triggers `CivilKindDefamationNDA` defendant claim) | `6m`; `+4 BW` instant | `SplitRNG(seed, "secrets:press_leak", subjectID, tick)`<br>**Publish Odds** (`[0.10, 0.95]`): base by `CivicTrack` (`CPARM`/`CPRES`: `0.80`, `MDP`: `0.45`, `OPB`/`MJA`: `0.22`), `+0.025*(EvidenceStrength-45)`, `+0.012*(Severity-50)`.<br>**Source-Burn Risk** (when `Anonymous`): base `0.14`, `+0.35` under `OPB`/`MJA`, `-0.05*(INT-10)`. |
| `CmdDemandBlackmail` (`"demand_blackmail"`) | `SecretID`, `DemandKind` (`"cash" \| "civic_favor" \| "career_leverage"`), `DemandAmountLocal` | On cash compliance: `Transfer(target_or_HHPool -> actor, ccy, amt, "secrets:blackmail_payout", allowODForPool)` + `pc.DirtyProceedsUSD += usdAmt` | `6m` per secret; `+6 BW` | `SplitRNG(seed, "secrets:blackmail", subjectID, tick)`<br>**Compliance** (`[0.08, 0.90]`): base `0.52`, `+0.02*(Severity-50)`, `+0.018*(EvidenceStrength-50)`, `+0.45` `TraitCautious`, `-0.55` `TraitRiskTaker`, `-0.35*log1p(demand/targetRefWealth)`.<br>**Backfire Risk** (`1 - compliance` sub-roll): reports extortion (`+18 IllicitHeat`, `+12 ComplianceRisk`, `DelayedInvestigation` `OffenseClassFelWhiteCol`). |
| `CmdNegotiateNDA` (`"negotiate_nda"`) | `SecretID`, `CounterpartyID`, `PaymentMode` (`"lump_sum" \| "monthly_retainer"`), `DurationMonths` (`12..60`) | `lump_sum`: `PayWithAutoFX(actor -> cp_or_HHPool, "secrets:nda_settlement")`.<br>`monthly_retainer`: adds `kernel.Contract{Kind: "nda_hush_money", Direction: DirectionOutflow, Priority: PriorityUnsecuredDebt, OnDefault: DefaultCancel, ExpiresAt: now+dur}` | `3m` per secret; `+3 BW` | `SplitRNG(seed, "secrets:nda_accept", counterpartyID, tick)`<br>**Accept** (`[0.20, 0.95]`): base `0.64`, `+0.06*(CHA-10)`, `+0.25` if `LegalDefenseTier >= 1`, `+0.30` if payment >= `1.25x` anchor. For `criminal`/`civic` kinds, paying hush money adds `+8 ComplianceRisk`. |
| `CmdCounterIntel` (`"counter_intel"`) | `Mode` (`"sweep_leaks" \| "shred_evidence"`), `SecretID` | `sweep_leaks`: `$4,000`; `shred_evidence`: `$6,000` real USD scaled -> `PayWithAutoFX(actor -> cc.HouseholdPoolID, "secrets:counter_intel")` | `6m`; `+6 BW` (`sweep`) / `+8 BW` (`shred`) | `SplitRNG(seed, "secrets:counter_intel", actorID, tick)`<br>**Sweep:** deterministic discovery of hidden external `HolderIDs` + syndicate `IsInformant` flag + sets `CounterIntelUntilTick = now + 12` (`-40%` passive leak hazard).<br>**Shred Odds** (`[0.10, 0.85]`): base `0.68`, `-0.45*ShredCount`, `+0.06*(INT-10)`, `-0.012*(RuleOfLaw-60)`. Fail = **Obstruction**: `+25 EvidenceStrength`, `+20 ComplianceRisk`, immediate `EventSecretExposed("regulatory_audit")`. |
| `CmdPreemptiveConfess` (`"preemptive_confess"`) | `SecretID` | `$0` upfront (downstream fines/settlements discounted `-45%`) | `0m`; `0 BW` | Deterministic (`BaseRate: 1.0, FinalOdds: 1.0`). Sets `PreemptivelyConfessed = true`, `ExposedTick = now`, `ExposureChannel = "preemptive_confession"`, emits `EventSecretExposed{Preemptive: true}` + grants `ActiveAfterglow("clean_conscience")`. |
| `CmdCancelCovertOp` (`"cancel_covert_op"`) | `OpID` | Non-refundable retainer (already transferred on launch); clears `CovertOpRecord` & frees `BW` immediately | `0m`; frees `BW` | Deterministic (`1.0`). |

### 3.2 Deterministic Insider Trading Coupling (Zero Cross-System Import)
`internal/systems/markets/system.go:275-286` computes quarterly IPO earnings surprises deterministically from `kernel.SplitRNG(ws.Seed, "ipo_earnings", mid, quarterTick).NormFloat64()`, and line `163` computes sector equity idiosyncratic return from `kernel.SplitRNG(ws.Seed, "mkt_idio", mid, tick).NormFloat64()`.
- When `CmdCorporateEspionage(mode="insider_tip")` resolves in `secrets.Tick`:
  - For an IPO listing (`mc.IsCompanyListing`), `secrets` peeks the next quarter boundary `qTick` using the exact same pure formula (`SplitRNG(ws.Seed, "ipo_earnings", mid, qTick)`) — **without mutating `ws.RNG` or importing `internal/systems/markets`** — and stores `PredictedDirection` (`+1`/`-1`) and `MagnitudeBps` in `InsiderTipRecord{ExpiresTick: qTick}`.
  - For a sector equity, it peeks `SplitRNG(ws.Seed, "mkt_idio", mid, ws.Clock.Tick+1)` and stores a 1-tick directional signal.
  - Simultaneously seeds a `SecretKindInsiderTrading` record (`SubjectID: actor.ID`, `RelatedEntityID: mid`, `EvidenceStrength: 45`, `StatuteExpiryTick: now + 60`).
  - When the player trades `mid` via existing `CmdBuyEquity` / `CmdSellEquity` before `ExpiresTick` (or executes `CmdCommitOffense(insider_trading)`, receiving a `+0.35` log-odds bonus when holding an active tip), `secrets.Tick` detects the position change on `RelOwns(actor, mid)`, marks `tip.Consumed = true`, escalates `EvidenceStrength += 25`, and updates `IllicitAmountUSD` with the realized trade profit exposure.

### 3.3 Passive Leak, Whistleblower & NPC Intrigue Loop (`internal/systems/secrets/system.go`)
Each tick in `secrets.Tick(ctx)`:
1. **Sync Organic Secrets:** Inspect `ActiveActorID` (and direct contacts / owned firms / rivals, sorted by `EntityID`) to ensure live domain facts have canonical `SecretRecord` entries:
   - Active `RelModeAffairSecret` edge -> `SecretKindHiddenAffair` (`WitnessIDs: [loverID]`).
   - `PersonComponent.OffshoreBalanceUSD >= 5_000_000` -> `SecretKindUndeclaredOffshore`.
   - `HealthComponent` `HabitSubstance`/`HabitAlcohol` at `HabitStageDependent` (while employed at `Rung >= 3` or holding civic office) -> `SecretKindUndisclosedAddiction`.
   - Active `SyndicateProfileComponent.Bribes` or `CivicOffice.IllicitFundsTaken > 0` -> `SecretKindBribery`.
   - `SyndicateProfileComponent.Crew` with `IsInformant == true` -> `SecretKindInformantIdentity` (with `IntelUnknown` to player until `CounterIntel` sweep or PI).
   - Undetected `DelayedInvestigation` (`components.go:848`) -> `SecretKindUnsolvedOffense`.
2. **Resolve Matured `ActiveOps`:** Any `CovertOpRecord` with `ws.Clock.Tick >= op.ResolveTick` resolves deterministically via `SplitRNG`, updates `IntelDossiers` / `HolderIDs` / `InsiderTips`, or triggers counter-detection fallout.
3. **Statute & NDA Maintenance:** Expire `InsiderTips` past `ExpiresTick`, clear `NDAContractID` when `ws.Contracts.Get(id)` is inactive/expired, and cap/prune exposed archived records older than `60` ticks beyond `MaxArchivedSecrets`.
4. **Whistleblower & Investigative Press Hazard Rolls:** For each concealed secret (`ExposedTick == 0`) with `SubjectID == ws.ActiveActorID`:
   - `pWhistleYr = ComputeLogOdds(0.05, factors: unsilencedWitnesses, lowWitnessTrust<35, highWitnessStrain>65, frontGMWithoutHighBossTrust, crewInformant, evidenceStrength)` -> `AnnualToTickHazard(pWhistleYr, 12)`.
   - `pPressYr = ComputeLogOdds(0.03, factors: rep>=60, civicOfficeRung>=1, publicIPOListing, offshore>=$500K, pressFreedomByCivicTrack)` -> `AnnualToTickHazard(pPressYr, 12)`.
   - Multipliers: active valid `NDAContractID` applies `0.25x` to witness hazard; active `CounterIntelUntilTick > now` applies `0.60x` to press/PI hazard; active `BribeCivicPolitician`/`BribePoliceChief` in `RuleOfLaw < 60` applies `0.65x`.
   - On roll hit (`SplitRNG(ws.Seed, "secrets:leak_roll:"+sec.ID, sec.SubjectID, now)`):
     - If `len(ws.PendingInterrupts) == 0` and cooldown clear: enqueue `StoryletWhistleblowerWarning`, `StoryletPressInquiry`, or `StoryletBlackmailDemand` (when an external hostile `HolderID` exists — e.g. `RelRival` or `RelExSpouse`) giving the player an interactive containment decision.
     - If `EvidenceStrength >= 85 && RuleOfLaw >= 75` (dawn-raid / surprise scoop) or player previously ignored warning: immediately stamp `sec.ExposedTick = now` and emit `modern.EventSecretExposed`.

### 3.4 Exposure Cascade via `EventBus` (Zero Cross-System Imports)
New canonical event constants & payloads in `internal/domain/modern/events.go`:
- `EventSecretExposed = "modern:secret_exposed"` (`SecretExposedPayload{SecretID, SubjectID, RelatedEntityID, Category, Kind, Severity, EvidenceStrength, ExposureChannel, Preemptive, StatuteExpired, CountryISO3, IllicitAmountUSD, ExposedByID}`)
- `EventSecretBlackmailDemanded = "modern:secret_blackmail_demanded"` (`SecretBlackmailPayload`)
- `EventTradeSecretStolen = "modern:trade_secret_stolen"` (`TradeSecretStolenPayload{SecretID, ThiefBusinessID, VictimFirmID, SectorID, ProductivityDelta, ExpiresTick}`)

| Subscribing System | File & Method | Subscribed Event(s) | Deterministic Mechanical Effects |
| :--- | :--- | :--- | :--- |
| **`legal`** | `internal/systems/legal/system.go` (`Subscribe`, **NEW**) | `EventSecretExposed` | Ignores criminal penalties if `StatuteExpired`; scales fines/sentences `0.55x` if `Preemptive`.<br>- `undeclared_offshore`: `ComplianceRisk += 25..45`, emits `EventTaxAudit` (crosses `>= 65.0` hearing threshold at `legal/system.go:713`).<br>- `insider_trading` / `accounting_fraud`: SFC **SEC/Regulatory Fine** (`1.0x–2.5x IllicitAmountUSD`, `PayWithAutoFX(actor -> cc.TreasuryID, "legal:sec_fine")`, remainder as `PriorityTax` 24m installment contract); if `EvidenceStrength >= 60 && !Preemptive`, builds `PendingCase` (`OffenseClassFelWhiteCol`, `BuildLegalCase` + `BuildArrestBookingInterrupt`).<br>- `trade_secret_theft`: files `CivilKindIPPatent` (`civil_lawsuits_v0213.go:28`) defendant lawsuit (`StoryletCivilLawsuit`).<br>- `unsolved_offense`: activates `PendingCase` mapping `EvidenceStrength` to `EvidenceWeak`/`Moderate`/`Strong`.<br>- `informant_identity`: if `InWitnessProtection`, sets `syn.ProtocolBroken = true` (`legal/system.go:878`); else marks `syn.MarkedTraitor = true` / `InformantTestifying = true`. |
| **`politics`** | `internal/systems/politics/system.go:24` | `EventSecretExposed` | If subject has `CivicOffice != nil && (Rung >= 1 \|\| CampaignActive)`: `ScandalHeat += Severity * 0.65` (`0.35` if `Preemptive`), `ApprovalRating -= Severity * 0.35`, `CampaignBoostLogOdds -= 0.45..0.95` (electoral vote swing), `cc.LobbyInfluence *= 0.5`; if `Rung >= 1 && ScandalHeat >= 55`, immediately enqueues `BuildPoliticalScandalInterrupt` (`civic.go:762`). If subject is a rival NPC and player has `CampaignActive`, grants `+0.35` `CampaignBoostLogOdds`. |
| **`markets`** | `internal/systems/markets/system.go:36` | `EventSecretExposed` | For `SecretCatFinancial` targeting an entity owning an IPO listing (`FirmComponent.PublicMarketID != 0`) or `RelatedEntityID` `KindMarket`: crashes `MarketComponent.Price` by `-15%..-38%` (`-8%..-20%` if `Preemptive`) via `kernel.MulDiv`, clamped `>= minEquityPrice` (`100`), updates `mc.History`, logs `RecordWorldChronicle("market", "modern.chron.secret_stock_crash", ...)`. Non-IPO `accounting_fraud` applies `-4%..-8%` local sector market dip. |
| **`social`** | `internal/systems/social/system.go:482` | `EventSecretExposed` | - `hidden_affair`: drops primary spouse/partner `Strength -= 35..55` (`-22` if `Preemptive`), `MetaStrain += 40`, `MetaTrustCap = 65`, `MetaBetrayalScarUntil = now + 24`, enqueues `StoryletAffairDiscovery` (`relationships_v122.go:44`) or pushes to `StageSeparated` if `Strength < 20`.<br>- `hidden_paternity`: drops spouse `Strength -= 45`, `MetaStrain += 50`, reveals `RelChild`, creates `child_support` contract.<br>- `undisclosed_addiction`: spouse/family `Strength -= 15..25` (`-8` if `Preemptive`), `-10 Reputation` if `CareerRung >= 3` or safety-critical license.<br>- High-severity (`>= 70`) criminal/civic: `-15 Strength` on `RelFriend`/`RelColleague`/`RelMentor`, `-20..-35 Reputation`. |
| **`business`** | `internal/systems/business/system.go:36` | `EventTradeSecretStolen`, `EventSecretExposed` | On `EventTradeSecretStolen`: adds `+0.18` `Productivity` modifier (`ExpiresAt: now+12`) to thief business and `-12%` `MarketShare` + `RivalLobbyRegulation` on victim firm. On `EventSecretExposed` (`accounting_fraud`/`trade_secret_theft`): `BoardPressure += 35` (`components.go:403`), `MarketShare *= 0.80`. |
| **`crime`** | `internal/systems/crime/system.go:27` | `EventSecretExposed` | On `bribery`/`informant_identity`: `WiretapEvidence += 25`, `PredicateCount++`, strips exposed `BribeHook` and `RelCorruptOfficial` edge. |
| **`secrets`** | `internal/systems/secrets/system.go` (`Subscribe`) | `EventContractDefault`, `EventPersonDied`, `EventCurrencyRedenominated`, `EventFirmBankrupt`, `EventTaxAudit` | - `EventContractDefault` (`Kind == "nda_hush_money"`): revokes NDA silence, clears `NDAContractID`, enqueues `StoryletNDABreachNotice`.<br>- `EventPersonDied`: removes deceased from `HolderIDs`/`WitnessIDs`; if `Severity >= 75`, rolls `0.25` dead-man's switch (`StoryletDeadMansSwitch`).<br>- `EventCurrencyRedenominated`: rescales `DemandAmountLocal`, `ActiveOps[*].EscrowCostLocal` (and `IllicitAmountUSD` on USD redenom) via `kernel.MulDiv`.<br>- `EventFirmBankrupt`: cancels ops targeting firm; exposes trustee-discovered `accounting_fraud`.<br>- `EventTaxAudit`: elevates `EvidenceStrength += 20` on unexposed `undeclared_offshore`/`accounting_fraud` for `p.PersonID`. |

**Bandwidth Coupling (`internal/systems/household/system.go:934-948`):**
Add `used += modern.SecretsBandwidthCost(ws, ctx.Components, pid, pc.LegalStatus)` right after `CivicOfficeBandwidthCost`:
- `+4 BW` per active PI op, `+8 BW` per active corporate espionage op, `+2 BW` per concealed high-severity (`>= 60`) own secret (capped at `+10 BW` double-life load; `0` while incarcerated).

---

## 4. QBN Storylet Integration & TUI Surface

### 4.1 QBN Storylet Predicates, Interrupts & Autopilot
1. **Declarative Predicates (`internal/domain/modern/defs.go:136-231` & `internal/systems/events/system.go:44-94,294-502`):**
   - Extend `StoryletDef` with `omitempty` YAML/JSON fields: `RequireHasOwnSecret bool`, `RequireSecretKinds []string`, `MinSecretSeverity float64`, `RequireHoldsLeverage bool`, `RequireActiveNDA bool`.
   - Extend `StoryletChoiceDef` with `omitempty` fields: `SeedSecretKind string`, `SecretEvidenceDelta float64`.
   - Populate `storyletEvalCtx` inside `buildEvalCtx()` via `modern.FindSecretsStore(ws, ctx.Components)` (zero cross-system import).
   - Validate `RequireSecretKinds` and `SeedSecretKind` against closed `modern.IsValidSecretKind()` in `packs/packcheck.go`.
2. **Programmatic Interrupt Dilemmas (`internal/domain/modern/secrets.go` & `internal/sim/commands_secrets.go`):**
   Every interrupt guarantees `>= 1` unblocked `$0` choice (zero soft-lock invariant) and hooks into `resolveInterruptHandler` (`internal/sim/commands_modern.go`) and `scoreInterruptChoices` (`internal/sim/autopilot_surfaces.go`):
   - `StoryletBlackmailDemand` (`"secret_blackmail_demand"`): `pay_blackmail` (lump/NDA) / `counter_threaten` (if mutual kompromat held) / `preemptive_confess` (`$0`) / `refuse_defy` (`$0`).
   - `StoryletWhistleblowerWarning` (`"secret_whistleblower_warning"`): `offer_nda_severance` / `discredit_counter_intel` / `voluntary_disclose` (`$0`) / `ignore_threat` (`$0`).
   - `StoryletPressInquiry` (`"secret_press_inquiry"`): `file_injunction` / `give_preemptive_interview` (`$0`) / `no_comment_brace` (`$0`).
   - `StoryletNDABreachNotice` (`"secret_nda_breach"`): `emergency_catchup_pay` / `sue_nda_breach` (`CivilKindDefamationNDA` plaintiff) / `let_it_break` (`$0`).
   - `StoryletCorporateInsiderApproach` (`"secret_corp_insider_approach"`): `buy_insider_intel` / `report_to_regulators` (`+4 Rep`, `$0`) / `decline_clean` (`$0`).
   - `StoryletDeadMansSwitch` (`"secret_dead_mans_switch"`): `acquire_estate_vault` / `leave_sealed` (`$0`).
3. **YAML QBN Deck (`packs/modern-2026/storylets.yaml` + `packs/modern-2026/locale/{en,ru}.yaml`):**
   - 4 bilingual YAML storylets (`secret_double_life_slip`, `secret_offshore_papers_rumor`, `secret_rival_kompromat_offer`, `secret_journalist_source_protection`), all `CostUSD == 0` fallback-safe and passing `packs/packcheck.go` + `packs/l10n_ast_test.go`.

### 4.2 TUI Surface (Unified UI-Kit, `120x36` / `100x30` / `80x24`, EN/RU, ЙЦУКЕН Parity)
- **Projection Layer (`internal/sim/queries_secrets.go`):**
  - `Engine.QuerySecrets(lang string) SecretsView` returning:
    - `IsSandbox bool`, `ExposureRiskBand string`, `ExposureRiskText string`, `CounterIntelMonthsLeft int`
    - `OwnSecrets []SecretRowView` (fog-filtered external holders in Play mode)
    - `LeverageSecrets []SecretRowView` (`Confirmed` dossiers + `Suspected` leads)
    - `ActiveOps []CovertOpRowView`, `InsiderTips []InsiderTipRowView`
    - `SandboxHidden []SecretRowView` (strictly `nil` when `!IsSandbox`)
  - `HUDView` (`internal/sim/queries.go:22-99`): add `OwnSecretsCount int`, `LeverageCount int`, `ExposureRiskBand string`, `ActiveCovertOps int`; render a compact clickable pill in `internal/tui/hud.go` only when `OwnSecretsCount > 0 || LeverageCount > 0 || ActiveCovertOps > 0` respecting `MaxHUDLabelCells = 8` (`packs/packcheck.go:18`).
- **Unified UI-Kit Modal (`internal/tui/secrets_modal.go`):**
  - Follows `internal/tui/civic_modal.go` and `internal/tui/crime_modal.go` architecture (upgraded onto `v1.0.2` UI-Kit `Modal` stack):
    - **3 Tabs (`[1]`–`[3]` / `[Left]`/`[Right]` / `[h]`/`[l]`):**
      1. `Exposure & My Secrets` (`Мои тайны и риски`): `NewBorderlessTable` (`internal/tui/widgets.go:18`) of own secrets, `RenderMeter` (`widgets.go:152`) for exposure risk & evidence strength, NDA/statute columns, `[N]` Negotiate NDA, `[D]` Shred Evidence, `[C]` Preemptive Confess.
      2. `Leverage & Intel` (`Компромат и разведка`): Confirmed dossiers (`[B]` Blackmail, `[L]` Leak to Press) + Suspected leads (`[P]` Hire PI w/ lead bonus) + active `InsiderTips` ticker/direction/expiry table.
      3. `Covert Ops` (`Операции`): Active `CovertOpRecord` progress bars (`[X]` Cancel), launch actions (`[P]` Hire PI, `[E]` Corporate Espionage, `[S]` Counter-Intel Sweep), and when `m.IsSandboxMode()`, `[O]` toggleable `[Sandbox Omniscience]` table badged `[Hidden in Play]`.
    - **Modal Hygiene:** Uses `m.Theme.ModalBox`, `RenderScrollablePane` + `registerPaneRect("secrets_body", ...)` (preventing `PT-012` scroll bugs), adds `MinimizedSecrets` to `MinimizedModalKind` (`internal/tui/model.go:105-132`) with `[Tab]` Minimize-to-Dock, and routes every mutating action through `m.queuePreview(env)` (3-part Action Preview with Guaranteed Deltas + Dual Odds/Risk meters).
    - **Collision-Free Hotkey:** Bind **`[Z]`** (ЙЦУКЕН `'я' -> 'z'` via `internal/tui/keymap.go:16,19` — verified 0 existing `case "z":` bindings in `internal/tui/model.go`) on `viewLife` (`TabDesk`) and `TabSocial`, plus clickable HUD pill and Actions Hub (`internal/sim/queries_actions.go` under `ActionCatWorldCivic`, `ActionCatPeople`, and `ActionCatBusinessMoney`).
- **`[i]` Inspect Drawer Provenance (`internal/tui/drawer.go`):**
  - `InspectPerson` (`drawer.go:480-593`): adds compact `Intelligence` (`Разведка`) KV rows showing confirmed leverage count, suspected lead badge, active NDA status, or `"None — [P] Hire PI"` (Play mode), plus raw hidden secrets / informant flag strictly under `m.IsSandboxMode()`.
  - `InspectBusiness` / `InspectEquity` (`drawer.go:189-245`): displays active `InsiderTip` badge (`Bullish`/`Bearish`, expires in `Nm`) and trade-secret buff / accounting-fraud exposure tags.
  - `InspectStats` (`drawer.go:697`): displays `ExposureRiskBand`, `CounterIntel` shield remaining months, and covert-ops bandwidth load.
- **Chronicle & Life Book (`internal/kernel/bus.go:126-133`, `internal/chronicle/`):**
  - Personal espionage/blackmail/confession beats log with category `"secrets"` (`IsWorldNewsChronicle("secrets") == false`, retained unbounded in the personal Life Book) with matching EN/RU templates in `packs/modern-2026/locale/{en,ru}.yaml` and `chronicle_{en,ru}.yaml`.

---

## 5. Verification Contract & CI Gates

Every PR implementing `v1.5.0` must satisfy all existing `Makefile` / CI gates plus the `v1.5.0`-specific verification matrix:

1. **Static DAG & Lint Gate (`make lint`):**
   - `gofumpt -l .` (zero diff), `go vet ./...`, `golangci-lint run ./...` (`0` issues).
   - Verify `.golangci.yml` `secrets_no_sibling_systems` rule rejects any attempt in `internal/systems/secrets` to import `internal/systems/{legal,politics,markets,social,business,crime,events,household}`, `internal/sim`, `internal/i18n`, `packs`, or `math/rand`.
2. **Determinism & Replay Parity (`make determinism`):**
   - `go test -race -count=5 ./internal/sim -run TestDeterminism` (bit-exact snapshots across 5 runs with active PI ops, corporate espionage, blackmail, NDAs, and exposure cascades).
   - `TestPlanExecuteParity` (`internal/sim/plan_parity_test.go`) extended to cover all 8 `commands_secrets.go` handlers (`Plan.GuaranteedDeltas == Execute`, zero RNG mutation during `Plan()`).
   - `TestRedenominationInvariance` (`internal/sim/v0193_redenom_invariance_test.go`) extended to verify `DemandAmountLocal`, `CovertOpRecord.EscrowCostLocal`, `IllicitAmountUSD`, and `nda_hush_money` contracts rescale identically without cliff distortion under `1000:1` redenomination.
3. **Stock-Flow Conservation (`VerifyConservation()`):**
   - Unit + integration tests (`internal/systems/secrets/system_test.go`, `internal/sim/v150_secrets_test.go`) proving `ws.Ledger.VerifyConservation() == nil` on every tick across: PI retainers, corporate espionage outlays, blackmail cash transfers (`DirtyProceedsUSD` tagging), lump-sum NDA settlements, recurring `nda_hush_money` contracts, NDA default -> `EventContractDefault` -> breach cascade, and `legal` SEC fines / installment plans.
4. **Fog-of-War & Anti-Exploit Invariants:**
   - Assert Play-mode `QuerySecrets` and `InspectPerson` Drawer return **zero** `IntelUnknown` NPC secrets and **zero** hidden external `HolderIDs` on own secrets prior to `CmdCounterIntel(sweep_leaks)`.
   - Assert Sandbox mode exposes `SandboxHidden` read-only while `CmdDemandBlackmail` / `CmdLeakToPress` still reject unconfirmed secrets (`ActionBlockedError`).
   - Assert `PreemptiveConfess` strictly dominates involuntary exposure (`-45%` fine/scandal/crash discount) and idempotency prevents double-cascade on `ExposedTick > 0`.
5. **`v1.0.0` Golden Save Compatibility (8-Point Gate, [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md)):**
   - All 7 frozen `testdata/golden/v1.0.0/*` fixtures load with zero errors when `CompSecrets` is absent, pass `Encode -> Decode -> RebuildIndexes -> Encode` byte-identical fixed point, survive 120 post-load ticks with `VerifyConservation() == nil`, and return clean bilingual EN/RU `QuerySecrets` + `QueryHUD` outputs.
6. **Bilingual EN/RU `packcheck`, 3-Gate L10n & Visual QA:**
   - `go test -race ./packs/...` (`packs.Check` + `TestL10nASTAllCodeKeysExistAndMatchParams` at `packs/l10n_ast_test.go:21`), `internal/sim/l10n_audit_test.go`, and `internal/tui/l10n_audit_test.go` (`SecretsModal` Tabs 1–3 + all 6 interrupt modals + Drawer in `en` and `ru`, zero `{{` or `modern.` leaks).
   - Headless `internal/tui/layout_test.go` + `v150_secrets_ui_test.go` verifying `120x36`, `100x30`, `80x24`, `[Z]`/`'я'` ЙЦУКЕН parity, `[Tab]` minimize dock, and `registerPaneRect` mouse-wheel scroll; fresh `make shots` PNGs visually inspected via `read_file`.
7. **Per-Package Coverage Gate (`make cover` / `scripts/check_coverage.sh`):**
   - `internal/systems/secrets`: `>= 85%`
   - `internal/domain/modern`, `internal/sim`, `packs`: `>= 85%`
   - `internal/tui`: `>= 75%`
8. **End-to-End Playthrough Scenario (`make playthrough`):**
   - Add **Scenario 15** in `cmd/playthrough/` (*"Espionage, Kompromat, NDA Breach & Multi-System Exposure Cascade (10y)"*): spawns a corporate executive / IPO founder + civic candidate, runs `CmdHirePI` on a rival, executes `CmdCorporateEspionage("insider_tip")` & `"trade_secret"`, extracts `CmdDemandBlackmail`, binds a witness with a recurring `nda_hush_money` contract (`CmdNegotiateNDA`), forces NDA default -> verifies `EventContractDefault` -> breach -> `EventSecretExposed` cascade across `legal` (SEC fine + indictment), `markets` (IPO stock crash), `politics` (`ScandalHeat` / impeachment hearing), and `social` (spouse trust collapse), followed by `CmdPreemptiveConfess` discount verification and `VerifyConservation() == nil` across all 120 ticks.
