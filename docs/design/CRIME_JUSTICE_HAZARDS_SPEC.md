# Worldline Design Specification: Criminal Paths, Justice/Prison Loop, Multi-Hazard Disasters & Regional Social Reality (`v0.17.0–v0.17.1`)

- **Target Document Path:** `docs/design/CRIME_JUSTICE_HAZARDS_SPEC.md`
- **Status:** `v0.17.0` Signed Off (`Triage A4–A5`, incl. §2.5.1 Prison Networking); §3–4 Hazards & Regional Events Deferred `Post-v1.0.0` (`Triage A6`); Organized Crime Split to [`ORGANIZED_CRIME_SPEC.md`](./ORGANIZED_CRIME_SPEC.md)
- **Version Alignment:** `v0.17.0` Criminal Paths (`T1–T3`), Plea/Trial/Prison Loop (Standing Routine + Auto-Fast-Forward + Guard/Inmate Networking §2.5.1) & Criminal Record (domestic expungement with strict-visa `S` felony retention); **Post-`v1.0.0` (After `v0.19.0`):** City-Level Natural Disasters & Regional Social Reality Events (§3–§4, aligned with [`docs/engineering/PROBABILITY_CALIBRATION.md`](../engineering/PROBABILITY_CALIBRATION.md) and `worlddata.sqlite` v3)
- **Codebase Baseline Audited:** `internal/systems/legal/system.go`, `internal/sim/commands_legal.go`, `internal/sim/commands.go`, `internal/sim/commands_modern.go`, `internal/sim/wire/dto.go`, `internal/domain/modern/components.go`, `internal/storage/worlddata.go`, `internal/storage/fullearth.go`, `packs/modern-2026/{careers,items,storylets}.yaml`

---

## 0. Architectural Invariants & Cross-Cutting Contracts

All mechanics in this specification execute on the existing deterministic kernel with zero kernel rewrites:

1. **Deterministic RNG & Phase Order:** Every stochastic check uses `kernel.SplitRNG(ws.Seed, domainTag, entityID, ws.Clock.Tick)` inside its owning system. Execution phases preserve `kernel.Phase` order:
   - `PhaseWorldMacro`: `hazards.System` (city-level natural disasters updating `CityComponent`, `PropertyComponent`, `FirmComponent`, and emitting `modern:hazard_struck` events).
   - `PhasePlayer`: `crime.System` (active criminal rackets, delayed white-collar detection rolls, `IllicitHeat` decay, AML/SAR scrutiny).
   - `PhaseEvents`: `legal.System` (pretrial arraignment/hearing scheduling, active prison routine & health/stress wear, parole eligibility & compliance, criminal record expiry) and `events.System` (ILO/World Bank regional social reality storylets).
2. **Stock-Flow Ledger Conservation (`VerifyConservation()`):** Zero unbacked currency minting or destruction. Every flow pairs explicit ledger accounts:
   - Illicit street/smuggling/embezzlement payouts: `cc.HouseholdPoolID` (or `firmID` for corporate embezzlement / `e.CapPoolID` for insider market profits) $\rightarrow$ `actor.ID`.
   - Bail escrow: `actor.ID` $\rightarrow$ `cc.TreasuryID` (tracked in `PendingCase.BailEscrowUSD` and refunded `cc.TreasuryID` $\rightarrow$ `actor.ID` upon court appearance).
   - Fines, restitution, asset forfeiture, and filing fees: `actor.ID` (and offshore `e.CapPoolID` fallback) $\rightarrow$ `cc.TreasuryID`.
   - Prison workshop wages: `cc.TreasuryID` $\rightarrow$ `actor.ID`.
   - Catastrophe insurance premiums and payouts: `actor.ID`/`firmID` $\leftrightarrow$ `e.CapPoolID` (underwriting capital pool).
   - Mutual aid contributions / bridge grants: `actor.ID` $\leftrightarrow$ `cc.HouseholdPoolID`.
3. **Empirical Probability Primitives (`internal/statsdb/`):**
   - Action success, detection, trial acquittal, parole, and expungement probabilities use `ComputeLogOdds`:
     $$p = \operatorname{clamp}\!\left(\sigma\!\left(\operatorname{logit}(p_0) + \sum_i \beta_i x_i\right),\; p_{\min},\; p_{\max}\right)$$
     with exact marginal probability contributions exported to `wire.OddsBreakdownDTO`.
   - Recurring monthly hazards (disasters, delayed occupational fraud detection, active racket busts, prison yard incidents, regional social events) author strictly in **annualized probability** $p_{\text{yr}}$ and convert per tick via `AnnualToTickHazard`:
     $$p_{\text{tick}} = 1 - (1 - p_{\text{yr}})^{1/12}$$
4. **Zero Soft-Lock Interrupt Contract:** Every blocking `kernel.PendingInterrupt` (arrest booking, court plea/trial, prison yard conflict, disaster response, regional crisis) guarantees at least one `$0` free choice (`CanAffordInterruptChoice` enforced upfront in UI and `resolve_interrupt.Plan`).
5. **Engine-Level Cooldowns & Failure Severity:** All action cooldowns persist inside `WorldState` / `PersonComponent` (`internal/sim`), enforcing parity across TUI, automated bots, and `tools/balance -mc`. Consequence curves follow the user-approved **"Realistic, Slightly Softened"** contract ([`BALANCE_METHODOLOGY_RESEARCH.md`](BALANCE_METHODOLOGY_RESEARCH.md) Part 4): real economic/legal friction paired with non-instant-death guardrails and post-crisis adaptation damping.

---

## 1. Criminal Paths & Risk Tiers

### 1.1 Empirical Calibration Anchors (FBI UCR / UNODC / ACFE)

| Offense Domain | Authoritative Empirical Benchmark | Worldline Base Parameter |
| :--- | :--- | :--- |
| **Larceny-Theft / Shoplifting** | FBI UCR/CDE 2022–2024 clearance: **`~12%`** ([FBI CDE](https://cde.ucr.cjis.gov/)) | Base Arrest Risk `12%` per operation |
| **Residential / Commercial Burglary** | FBI UCR/CDE 2022–2024 clearance: **`~13%`** ([FBI CDE](https://cde.ucr.cjis.gov/)) | Base Arrest Risk `14%` per operation |
| **Motor Vehicle Theft** | FBI UCR/CDE 2022–2023 clearance: **`8.2%–9.3%`** ([FBI CDE](https://cde.ucr.cjis.gov/)) | Base Arrest Risk `10%` per operation |
| **Street Robbery** | FBI UCR/CDE 2022–2024 clearance: **`23%–24%`** ([FBI CDE](https://cde.ucr.cjis.gov/)) | Base Arrest Risk `24%` per operation |
| **Occupational Fraud / Embezzlement** | ACFE *Report to the Nations 2024*: `89%` asset misappropriation, median loss `$120,000`, **median `12m` duration before detection**; `43%` uncovered via tips, `14%` internal audit, `13%` management review ([ACFE](https://www.acfe.com/)) | Base Ongoing Detection Hazard **`50%/yr`** (`5.6%/mo` via `AnnualToTickHazard`), yielding `12m` median detection horizon |
| **Financial Statement / Shell Tax Fraud** | ACFE 2024: `5%` of schemes, median loss `$800,000`; IRS high-wealth audit rate `0.9%–6.6%/yr` multiplied under anomaly red flags | Immediate `ComplianceRisk +18..+35` + `28%/yr` delayed audit/indictment hazard |
| **Cross-Country Clearance Variance** | UNODC CTS & national policing capacity ([UNODC](https://dataunodc.un.org/)) | Country `enforcement_clearance_mult` in `[0.55, 1.45]` (e.g., SGP `1.40`, JPN `1.35`, DEU `1.15`, USA `1.00`, TUR `0.85`, NGA `0.55`) |

### 1.2 Three Criminal Tiers & Operations Catalog

All criminal actions execute through a unified two-phase command `commit_offense` (`OffenseID`, optional `StakeUSD` / `TargetFirmID`).

| Tier & Offense ID | Eligibility & Prerequisites | Cooldown / BW | Payout Formula (2026 Real / City Wage) | Base Success $p_{\text{succ}}$ | Base Arrest Risk $p_{\text{det}}$ | Offense Class & Heat Delta |
| :--- | :--- | :---: | :--- | :---: | :---: | :--- |
| **T1: `petty_theft`** | Age `>= 16` (`<18` routes to juvenile diversion/fine); not incarcerated | `3m` / `10 BW` | `0.15x–0.35x` city median wage | `74%` | `12%` | `misdemeanor`; `+8 Heat`, `Rep -2` |
| **T1: `burglary`** | Age `>= 18`; not incarcerated | `3m` / `14 BW` | `0.60x–1.40x` city median wage | `62%` | `14%` | `felony_property`; `+14 Heat`, `Rep -4` |
| **T1: `auto_theft`** | Age `>= 18`; not incarcerated | `4m` / `16 BW` | `1.00x–2.20x` city median wage | `56%` | `10%` | `felony_property`; `+16 Heat`, `Rep -4` |
| **T1: `street_robbery`** *(optional — see Q1)* | Age `>= 18`; not incarcerated | `4m` / `14 BW` | `0.45x–1.10x` city median wage | `64%` | `24%` | `felony_violent`; `+22 Heat`, `Rep -12`, injury risk |
| **T2: `fence_goods`** | Age `>= 18`; `UnderworldRep >= 15` OR working stake `>= 1.5x` median wage | `6m` / `20 BW` | Stake `1.5x–3.0x` wage $\rightarrow$ `+35%–60%` net margin | `68%` | `15%` (+`18%/yr` tail `6m`) | `felony_property`; `+15 Heat`, `UnderworldRep +4` |
| **T2: `smuggling_run`** | Age `>= 18`; `UnderworldRep >= 20` OR business front; stake `4x–10x` wage | `6m` / `24 BW` | Stake $\times (1 + 0.55..1.10) \times (1 + 1.5 \cdot \text{CapCtrlRate})$ | `58%` | `18%` (stake seized on fail/arrest) | `felony_organized`; `+22 Heat`, `UnderworldRep +6` |
| **T2: `underground_racket`** *(ongoing toggle)* | Age `>= 21`; `UnderworldRep >= 35`; not incarcerated | Toggle / `22 BW` | Recurring `1.2x–2.5x` city median wage/mo | `100%` monthly flow | `22%/yr` (`2.05%/mo` base) + rival violence event | `felony_organized`; `+5 Heat/mo`, `UnderworldRep +2/mo` |
| **T3: `corporate_embezzlement`** *(ongoing or lump)* | Age `>= 21`; employed `Rung >= 2` in `finance`/`tech`/`consumer`/`real_estate` OR `FirmComponent` co-owner | `6m` / `12 BW` | `0.5x–1.8x` monthly salary (or `4%–10%` firm revenue) per cycle | `78%` | `6%` immediate + **`50%/yr` (`5.6%/mo`) delayed** (ACFE 12m median) | `felony_white_collar`; `+14 Heat`, `ComplianceRisk +10` |
| **T3: `insider_trading`** | Age `>= 21`; `Rung >= 3` in `finance`/`tech`/`defense` OR `Reputation >= 55`; liquid stake `$10K–$500K` | `12m` / `10 BW` | Stake $\times (+22\%..+48\%)$ front-running sector shock | `82%` | `14%` immediate + `24%/yr` (`2.26%/mo`) 24m regulator lookback | `felony_white_collar`; `+16 Heat`, `ComplianceRisk +15` |
| **T3: `shell_tax_fraud`** | Age `>= 21`; owns `KindBusiness` OR `OffshoreBalanceUSD > 0` | `12m` / `14 BW` | Retains `30%–45%` of annual business/income tax liability | `85%` | `5%` immediate + `28%/yr` (`2.70%/mo`) audit lookback | `felony_white_collar`; `ComplianceRisk +22` |

### 1.3 Resolution Matrix, `IllicitHeat` & Money Laundering

1. **Three-Outcome Resolution per Executed Action:**
   - **Clean Success** (roll $u_1 < p_{\text{succ}}$ and $u_2 \ge p_{\text{det}}$): Payout transfers cleanly via SFC Ledger; `IllicitHeat` and `DirtyProceedsUSD` increment; white-collar/fencing registers a `DelayedInvestigation` record ticking for `12m–24m` via `AnnualToTickHazard`.
   - **Botched / Aborted Escape** (roll $u_1 \ge p_{\text{succ}}$ and $u_2 \ge p_{\text{det}}$): Zero payout (smuggling/fencing forfeits `50%` of stake to `HouseholdPoolID`), `+0.5 * HeatDelta`, `+6 Stress`, optional minor physical injury (`-4..-8 Health` on T1/T2).
   - **Detected & Arrested** (roll $u_2 < p_{\text{det}}$ regardless of $u_1$): Zero payout (full stake forfeited), immediate transition to `LegalStatusArrested` and enqueue of `criminal_arrest_booking` interrupt (Section 2.2).
2. **`IllicitHeat` (`0..100`) & Unlaundered Proceeds (`DirtyProceedsUSD`):**
   - `IllicitHeat` decays `-2.5/mo` when no active racket/embezzlement is running and `DirtyProceedsUSD < $10,000` (otherwise `-0.75/mo`). High `IllicitHeat` adds `+0.025 * Heat` logit penalty directly to `p_det` on all subsequent operations and enables passive police investigation rolls when `IllicitHeat >= 65`.
   - Proceeds above `$10,000` (2026 real USD) increment `PersonComponent.DirtyProceedsUSD`. Deploying unlaundered cash into formal real estate, equities, or bonds increases `ComplianceRisk` by `+4..+14` (AML Suspicious Activity Report trigger).
   - **`launder_proceeds` Command:** Requires a player-owned `KindBusiness` (cash-intensive `consumer`/`real_estate` front) or active offshore custody (`CHE`/`SGP`/`CYM`). Cleans up to `25%` of monthly firm revenue (or `$100K` offshore) per tick at a `15%–25%` structuring haircut (`actor.ID` $\rightarrow$ `e.CapPoolID`), reducing `DirtyProceedsUSD` with a small `4%–7%` AML detection risk.

### 1.4 Transparent Dual-Odds `Preview()` Wire Contract

`internal/sim/wire/dto.go` currently exposes a single `Odds *OddsBreakdownDTO` on `ActionPreviewDTO`. Criminal commands have two distinct stochastic axes (operational execution vs. detection/arrest). Extend `sim.ActionPlan` and `wire.ActionPreviewDTO` with one optional additive field (strictly backward-compatible via `omitempty`):

```go
// internal/sim/wire/dto.go
type ActionPreviewDTO struct {
    CommandType      string            `json:"command_type"`
    Valid            bool              `json:"valid"`
    ErrorText        string            `json:"error_text,omitempty"`
    GuaranteedDeltas []DeltaLineDTO    `json:"guaranteed_deltas,omitempty"`
    Odds             *OddsBreakdownDTO `json:"odds,omitempty"`      // Primary: Operation Success Odds
    RiskOdds         *OddsBreakdownDTO `json:"risk_odds,omitempty"` // Secondary: Detection / Arrest Risk
    OnSuccess        []DeltaLineDTO    `json:"on_success,omitempty"`
    OnFailure        []DeltaLineDTO    `json:"on_failure,omitempty"`
}
```

- **`Odds` (Success) Factors (`ComputeLogOdds`, clamped `[0.10, 0.92]`):**
  - T1 Street: `PHY` (`+0.08*(PHY-10)`), `LCK` (`+0.05*(LCK-10)`), `Stress >= 70` (`-0.35`), country wealth/security target hardening (`-0.25` in high-GDP nations).
  - T2 Organized: `CHA` (`+0.07*(CHA-10)`), `INT` (`+0.06*(INT-10)`), `UnderworldRep` (`+0.015*UR`), business front bonus (`+0.30`).
  - T3 White-Collar: `INT` (`+0.10*(INT-10)`), `Education` (`+0.015*(Edu-50)`), `Rung` seniority access (`+0.20*(Rung-2)`), `ComplianceRisk >= 40` (`-0.40`).
- **`RiskOdds` (Detection/Arrest) Factors (`ComputeLogOdds`, clamped `[0.03, 0.85]`):**
  - Base rate anchored to Section 1.1 FBI UCR / ACFE table $\times$ country `enforcement_clearance_mult`,
  - `+0.025 * IllicitHeat` (active police heat),
  - `+0.30` per active unexpunged conviction (police database / probation scrutiny),
  - `+0.45 * log10(max(1, StakeUSD / $50,000))` (stake visibility scaling for T2/T3),
  - `-0.06 * (INT - 10)` (operational security), `-0.04 * (LCK - 10)`, `-0.25` if player has active business front / Tier 2 compliance counsel (white-collar only).

---

## 2. Full Justice, Sentencing & Prison Gameplay Loop

### 2.1 End-to-End Lifecycle State Machine

```mermaid
flowchart TD
    Clean["clean / under_audit"] -->|"Arrested or Indicted"| Arrest["arrested (criminal_arrest_booking)"]
    Arrest -->|"Post Bail or Bondsman"| Indicted["indicted (2-3m Pretrial Window)"]
    Arrest -->|"Pretrial Detention ($0)"| Detained["indicted (Pretrial Jail, Credit 1:1)"]
    Indicted -->|"TrialTick reached"| Court["criminal_court_hearing"]
    Detained -->|"TrialTick reached"| Court
    Court -->|"Accept Plea Bargain (100%)"| PleaOutcome["Discounted Term (0m Probation or 35-50% Off) + Record"]
    Court -->|"Contest Trial (12% / 22% / 35% BJS Base)"| TrialRoll{"Acquittal Roll"}
    TrialRoll -->|"Acquitted"| Clean
    TrialRoll -->|"Convicted"| FullSentence["Full Term (6m-15y) + Forfeiture + Record"]
    PleaOutcome -->|"Sentence > 0m"| Prison["incarcerated (Active Prison Loop)"]
    PleaOutcome -->|"Probation (0m)"| Parole["parole / probation"]
    FullSentence --> Prison
    Prison -->|"Routine: GED / Workshop / Yard PT / Hustle"| Prison
    Prison -->|"45% or 60% Served"| ParoleBoard{"Parole Hearing"}
    ParoleBoard -->|"Granted"| Parole
    ParoleBoard -->|"Denied (retry +12m)"| Prison
    Prison -->|"Sentence Complete or 85% Good-Time"| Released["clean (Active CriminalRecord)"]
    Parole -->|"Parole Complete"| Released
    Parole -->|"New Offense Detected"| Prison
    Released -->|"3y / 5y / 10y Clean Wait + petition_expungement"| Expunged["clean (Record Expunged)"]
```

### 2.2 Stage 1–2: Arrest, Bail & Scaled Legal Defense

1. **Booking Interrupt (`criminal_arrest_booking`):** Fires immediately upon arrest (or when `ComplianceRisk >= 65` escalates to criminal indictment). Populates `PersonComponent.PendingCase` (`OffenseID`, `Class`, `IllicitUSD`, `EvidenceStrength`, `BailUSD`, `PleaMonths`, `PleaFineUSD`, `TrialMonths`, `TrialFineUSD`, `TrialTick = Tick + 2`).
   - **Choice 1 — Post Full Bail:** Transfers `BailUSD` (`0.5x–3.0x` median monthly wage for T1; `10%–25%` of `IllicitUSD` capped at `$250K` for T2/T3) to `cc.TreasuryID` escrow. Refunded on court appearance. Player remains free for `2–3m` pretrial window.
   - **Choice 2 — Bail Bondsman:** Pays non-refundable `10%` of `BailUSD` to `cc.HouseholdPoolID` (`CreditScore -15`). Player remains free for pretrial window.
   - **Choice 3 — Pretrial Detention (`$0` free fallback):** Held in custody for `2m` (credited 1:1 against any sentence), `+5 Stress/mo`, active job suspended, businesses continue if `HasGM == true`.
2. **Tiered Defense Counsel Retainer (`commands_legal.go` Recalibration):**
   - Current `commands_legal.go` prices Tier 1 at `$25,000` and Tier 2 at `$120,000` globally, pricing out non-millionaire defendants. Replace with offense-class-scaled retainers (CPI/FX-adjusted):
     - **Tier 0 (Public Defender):** `$0` (always available).
     - **Tier 1 (Private / Boutique Defense):** `$3,500` (Misdemeanor / T1 Street), `$10,000` (T2 Organized), `$25,000` (T3 White-Collar / High-Wealth Tax).
     - **Tier 2 (Elite Trial Firm):** `$20,000` (T1 Street), `$45,000` (T2 Organized), `$120,000` (T3 White-Collar / High-Wealth Tax).
   - Retainer can be purchased or upgraded during the `2–3m` pretrial window via `legal_defense`.

### 2.3 Stage 3: Plea Bargain vs. Contested Trial (BJS Recalibration)

Replaces the uncalibrated `legal.ComputeTrialAcquittalOdds` (`35% / 57% / 79%`, cap `90%`) in `internal/systems/legal/system.go` to match [BJS Federal Justice Statistics Program (FJSP)](https://bjs.ojp.gov/) (`85%–92%` federal conviction, `90%–95%` guilty pleas) and State Court Processing Statistics (SCPS) (`66%–76%` state felony conviction, `94%–95%` guilty pleas):

- **Recalibrated Base Acquittal Odds (`ComputeLogOdds`, clamped `[0.04, 0.55]`):**
  - **Tier 0 (Public Defender):** **`12%`** base (`logit = -1.992`)
  - **Tier 1 (Boutique Counsel):** **`22%`** base (`logit = -1.266`)
  - **Tier 2 (Elite Trial Firm):** **`35%`** base (`logit = -0.619`)
- **Log-Odds Trial Modifiers:**
  - `EvidenceStrength`: `weak` (circumstantial / offshore) `+0.40`, `moderate` (audit / tip) `0.00`, `strong` (caught in the act / surveillance) `-0.60`.
  - Prior unexpunged convictions: `-0.25` per prior felony (capped at `-0.75`).
  - Character witness (`Reputation` & `CHA`): `clamp(Reputation * 0.003 + (CHA - 10) * 0.025, -0.20, +0.25)`.
- **Plea Bargain vs. Trial Penalty (`criminal_court_hearing`):**
  - **Accept Plea Bargain (`100%` deterministic):** Reduces custodial term by **`40%`** (first-time `misdemeanor` pleas down to **`0m` Probation + Fine**), reduces statutory fine by `25%`, refunds full bail escrow, adds conviction to `CriminalRecord`.
  - **Contest at Trial:** Refunds bail escrow regardless of verdict. On **Acquittal**: charges dismissed, zero record, `Reputation +3`, `Stress -8`. On **Conviction**: full guideline term (reflecting the empirical BJS trial penalty vs. plea), **`100%` forfeiture of tracked `IllicitUSD`** + statutory fine (best-effort domestic + offshore seizure), `Reputation -15` (`-8` misdemeanor), `CreditScore -60` (felony), enters `LegalStatusIncarcerated`.
  - *(Backward Compatibility)*: Pure civil-adjacent offshore tax compliance hearings (`StoryletTaxEnforcement`) retain `ChoiceSettleFine` alongside `ChoiceContestTrial` (using the recalibrated `12% / 22% / 35%` formula).

### 2.4 Stage 4: Scaled Sentencing Table (`6m–15y` / `6–180 ticks`)

Statutory trial sentence before plea discount is computed deterministically as:
$$\text{Months} = \operatorname{clamp}\!\left(\operatorname{round}\!\left(\text{BaseMonths}(\text{Class}, \text{IllicitUSD}) \cdot (1 + 0.25 \cdot \min(\text{PriorFelonies}, 3)) \cdot \text{CountrySentencingMult}\right),\; 6,\; 180\right)$$

| Offense Class | Statutory Trial Range | Plea Bargain Range | Loss / Magnitude Scaling (USSG §2B1.1 Proxy) |
| :--- | :---: | :---: | :--- |
| **`misdemeanor`** (`petty_theft`) | `6m – 12m` | `0m` (Probation, 1st offense) or `6m` | Flat base `6m` (`+3m` if repeat offender) |
| **`felony_property`** (`burglary`, `auto_theft`, `fence_goods`) | `12m – 36m` (`1y–3y`) | `6m – 22m` | `12m + 8 * log10(max(1, IllicitUSD / $5,000))` |
| **`felony_violent`** (`street_robbery`) | `36m – 96m` (`3y–8y`) | `24m – 60m` | Base `48m` (`+18m` if victim injured) |
| **`felony_organized`** (`smuggling_run`, `underground_racket`) | `36m – 120m` (`3y–10y`) | `22m – 72m` | `36m + 24 * log10(max(1, IllicitUSD / $25,000))` |
| **`felony_white_collar`** (`embezzlement`, `insider_trading`, `shell_tax_fraud`) | `12m – 180m` (`1y–15y`) | `6m – 108m` | `12m + 38 * log10(max(1, IllicitUSD / $25,000))` (`$100K -> ~35m`, `$1M -> ~73m`, `$10M+ -> 110–180m`) |

- **Country Punitiveness Multiplier (`SentencingMult`):** SGP `1.25`, USA `1.15`, NGA `1.05`, TUR `1.00`, JPN `0.85`, DEU `0.70` (EU/Nordic baseline `0.60–0.75`).

### 2.5 Stage 5: Active Prison Loop & Parole Mechanics

While `LegalStatus == modern.LegalStatusIncarcerated`, formal employment is suspended, passive real estate/businesses continue if delegated (`ManagedByAgency` / `HasGM`), and the player selects a standing **Prison Routine** via `prison_routine` (`Plan`/`Execute`, `$0` cost):

| Routine ID | Monthly Skill / Economic Effect | Behavior & Wear Effects | Strategic Role |
| :--- | :--- | :--- | :--- |
| **`prison_ged_study`** | Completes `SecondaryCompleted` (GED) in `12m` (if missing) or grants `vocational` cert in `18m`; `+0.35 Edu/mo` (via `ApplySoftCapGain`) | `GoodBehavior +3.0/mo`, `Stress +0.5/mo`, `Health -0.35/mo` | Unlocks RAND meta-analysis post-release hiring boost (`+13%` GED / `+28%` vocational) & `+12%` parole odds ([RAND](https://www.rand.org/)) |
| **`prison_workshop`** | Institutional wage `0.10x` city median wage (`TreasuryID -> actor.ID`); `+0.15 Edu/mo` (trades) | `GoodBehavior +2.5/mo`, `Stress +0.8/mo`, `Health -0.45/mo` | Builds legal commissary & re-entry cash buffer |
| **`prison_yard_pt`** | Physical maintenance (`PHY` resilience) | `GoodBehavior +1.5/mo`, `Stress -0.8/mo`, `Health +0.25/mo` (net positive in OECD prisons) | Counters long-sentence health/stress decay; lowers yard-conflict injury risk |
| **`prison_hustle`** | Illicit earnings `0.25x` city median wage (`HouseholdPoolID -> actor.ID`); `UnderworldRep +2/mo` | `GoodBehavior -4.0/mo`, `Stress +1.2/mo`, `18%/yr` infraction risk (`+3m` term, solitary `+10 Stress`) | High-risk underworld network path; forfeits early parole |

- **Institutional Health Wear (Country-Calibrated):** Base monthly wear scales with country GDP/healthcare quality (`-0.25/mo` DEU/JPN/SGP, `-0.45/mo` USA/TUR, `-0.80/mo` NGA), softened by `PHY` and `prison_yard_pt` so multi-year terms remain survivable without trivializing incarceration.
- **Prison Events (Annualized Poisson via `AnnualToTickHazard`, `~1.5/yr`):**
  1. `prison_yard_conflict` (`0.75/yr`): Stand Ground (`PHY`/`WIL` roll: `-6..-14 Health` vs deterrence & `+2 UnderworldRep`), Pay Commissary (`$150` CPI-scaled), or Alert Guards (`$0`, safe health, `+GoodBehavior`, sets `snitch` flag elevating future conflict weight).
  2. `prison_legal_clinic` (`0.45/yr`): File Sentence Appeal (`INT` + counsel roll -> `15%–25%` chance to shave `20%` off remaining term) or Tutor Inmates (`$0`, `+6 GoodBehavior`, `+3 Rep`, `-2 Stress`).
  3. `prison_infirmary_check` (`0.40/yr` if `Health <= 55`): Free Prison Clinic (`+8 Health`), Family/Private Medical Petition (`$800` CPI-scaled, `+18 Health`), or Tough It Out (`$0`, `-4 Health`).
- **Parole Hearings & Early Release (Anchored to [BJS NCRP](https://bjs.ojp.gov/) `~44%` mean time served):**
  - First `prison_parole_hearing` triggers at **`45%` of sentence served** (non-violent / property / white-collar) or **`60%`** (violent / organized / repeat felony), repeating every `12m` if denied.
  - Approval odds (`ComputeLogOdds`, clamped `[0.08, 0.90]`): Base `40%`, `GoodBehavior` (`+0.025*(Score-50)`), GED/Vocational completed in prison (`+0.50` logit), first-time offender (`+0.40` logit), Tier 1/2 counsel representation (`+0.35` / `+0.60` logit), disciplinary infractions (`-0.75` each).
  - Statutory Good-Time Ceiling: Mandatory release to parole at **`85%`** served if `GoodBehavior >= 75`.
  - **Parole Status (`LegalStatusParole`):** Lasts for remaining unserved sentence (capped at `24m`). Actor may work, rent, and study; cross-border `relocate` is locked; any detected new offense immediately revokes parole and appends remaining balance to the new term.

### 2.5.1 Prison Guard & Inmate Networking (`v0.17.0` -> `v0.17.1` Bridge)

#### A. Empirical Grounding & Architectural Fit

Incarceration shapes both institutional survival and post-release trajectories through two distinct network channels:
1. **Correctional Staff & Contraband Vulnerability:** U.S. Department of Justice Office of the Inspector General (DOJ OIG) evaluations ([Report 16-05, *Review of the Federal Bureau of Prisons' Contraband Interdiction Efforts*, and subsequent staff-screening advisories](https://oig.justice.gov/reports)) document that compromised or under-screened facility staff constitute a primary conduit for unauthorized phones, contraband, and disciplinary blind spots inside custodial institutions.
2. **Inmate Peer Criminal Capital:** [Bayer, Hjalmarsson, & Pozen (2009), *The Quarterly Journal of Economics*](https://doi.org/10.1162/qjec.2009.124.1.105) demonstrate causally (over 8,000 inmates across 169 facilities) that overlapping sentence exposure refines specialized criminal capital among offenders with prior offense exposure and fosters durable post-release local crime networks.

During `LegalStatus == modern.LegalStatusIncarcerated`, `Engine.Advance` auto-fast-forwards across `3m`/`12m` turns while the player's Standing Routine (`prison_ged_study`, `prison_workshop`, `prison_yard_pt`, `prison_hustle`) ticks monthly in `legal.System` (`PhaseEvents`). Alongside the 3 baseline prison storylets (`prison_yard_conflict`, `prison_legal_clinic`, `prison_infirmary_check`), `legal.System` evaluates **4 custom person-bound networking events** using `AnnualToTickHazard` and binds each spawned or reused NPC to `kernel.PendingInterrupt.TargetID` (as defined in `ROMANCE_AND_SOCIAL_SPEC.md` §4.1).

#### B. Graph Taxonomy & `O(1)` Budget Compliance

Zero modifications to `kernel.Relation` or `kernel.RelationGraph` internals are needed. Reuses existing `RelAcquaintance` (`"acquaintance"`), `RelFriend` (`"friend"`), and adds two additive relation constants in `internal/kernel/graph.go` shared cleanly with `v0.17.1`:

| Constant (`internal/kernel/graph.go`) | Wire String | `Symmetric` | Prison Role & Post-Release Continuity | Canonical `Tags` (Sorted) | Canonical `Meta` Keys |
| :--- | :--- | :---: | :--- | :--- | :--- |
| `RelAcquaintance` *(existing)* | `"acquaintance"` | `false` | Sympathetic/straight guard or neutral cellmate (`< 50` Trust) | `origin:prison`, `role:prison_guard\|white_collar_financier\|syndicate_lieutenant` | `favor`, `influence`, `prison_tick`, `last_action_tick` |
| `RelFriend` *(existing)* | `"friend"` | `true` | Trusted inmate study partner or yard-solidarity peer | `origin:prison`, `inmate_ally`, `role:white_collar_financier\|syndicate_lieutenant` | `favor`, `influence`, `prison_tick`, `last_action_tick` |
| `RelFixer` *(additive)* | `"fixer"` | `false` | Corrupt/co-opted prison guard (retains post-release contraband/bribe utility) | `origin:prison`, `role:prison_guard`, `corrupt_staff` | `favor`, `influence`, `compromise`, `audit_risk`, `last_action_tick` |
| `RelSyndicateContact` *(additive)* | `"syndicate_contact"` | `false` | Veteran syndicate lieutenant or white-collar ring sponsor (direct `v0.17.1` bridge) | `origin:prison`, `inmate_ally`, `syndicate_sponsor:<archetype>`, `role:*` | `favor`, `influence`, `loyalty`, `archetype_code`, `last_action_tick` |

- **O(1) Graph Budget Extension (Bucket `B6: Underworld & Institutional`):**
  - Preserves `NETWORKING_AND_SOCIAL_CAPITAL_SPEC.md` §2.2 Buckets `B0–B5` (`<= 28` living non-family edges) and adds **Bucket `B6`** capped strictly at **`<= 4` living non-family edges** (`<= 2` `RelFixer` including `<= 1` active `role:prison_guard`, plus `<= 2` `RelSyndicateContact` including `<= 2` `origin:prison` inmate allies), raising the global living non-family cap to **`<= 32`**.
  - **Deterministic Quarterly Pruning (`social.System`):** Any `origin:prison` contact who was NOT promoted into an active `v0.17.1` syndicate crew/bribe hook, is not VIP-pinned (`pin_high`), and has `Strength < 25 && idle >= 36m` post-release is pruned deterministically in ascending `(Strength ASC, influence ASC, last_action_tick ASC, RelationID ASC)` order. Dead or dismissed guards (after OIG sting) set `Alive = false` with `tag:faded` (excluded from Memorial).

#### C. `SplitRNG` Determinism & Guard/Inmate NPC Spawning

All stochastic checks and NPC generation inside `legal.System` strictly avoid `ws.RNG` so prison networking never perturbs macro/market streams:
- Event trigger & inmate/guard selection: `kernel.SplitRNG(ws.Seed, "prison_net_roll", actor.ID, ws.Clock.Tick)`
- Guard NPC identity generation: `kernel.SplitRNG(ws.Seed, "prison_guard_npc", actor.ID, ws.Clock.Tick)` (country-matched `statsdb.GenerateIdentity`, age `26..58`, `LifestyleModest`)
- Inmate NPC identity generation: `kernel.SplitRNG(ws.Seed, "prison_inmate_npc", actor.ID, ws.Clock.Tick)` (country-matched or cross-border cohort if `felony_organized`, age `max(20, pc.AgeYears-6)..min(68, pc.AgeYears+16)`)
- Escape/cleanup audit rolls: `kernel.SplitRNG(ws.Seed, "prison_guard_outcome", actor.ID, ws.Clock.Tick)`
- Existing living `origin:prison` contacts in the same country are reused in ascending `RelationID` order before spawning a new NPC when `B6` bucket limits apply.

#### D. Four Interactive Custom Prison Networking Events (3-Way Choices + `$0` Safe Option)

All 4 events evaluate via `AnnualToTickHazard(p_yr, 12)` during `LegalStatusIncarcerated`, respect a `12m` global prison-networking pacing floor, enforce `CanAffordInterruptChoice` upfront on paid choices, and route all cash flows strictly through `ws.Ledger.PayWithAutoFX` / `Transfer` (`VerifyConservation() == nil`):

| Event ID & Target | Annualized Trigger (`AnnualToTickHazard`) & Context Gate | 3-Way Choices (1: Constructive / 2: Neutral / 3: Reckless) | Mechanical Effects, `ComplianceRisk` vs `Trust` & `v0.17.1` Bridge |
| :--- | :--- | :--- | :--- |
| **1. `prison_guard_contraband_proposition`**<br>*(Prison Guard)* | `p_yr = clamp(0.28 + 0.35*(1 - CorruptionIndex/100) + 0.12*bool(Routine=="prison_hustle"), 0.15, 0.72)`<br>• Gate: `RemainingMonths >= 4`, `Cooldown: 24m` | **1. Constructive (`guard_decline_stay_clean`, `$0` safe):** Decline contraband politely; stick to rules.<br>**2. Neutral (`guard_info_trade`, `$0`):** Trade benign block gossip to calm tensions without smuggling.<br>**3. Reckless (`guard_smuggle_channel`, `0.25x` median wage -> `HouseholdPoolID`):** Pay guard for an illicit phone & contraband pipeline. | **1:** `GoodBehavior +5`, `Stress -2`, `0` `ComplianceRisk`; if `GoodBehavior >= 65 && CHA >= 11`, binds `RelAcquaintance` (`Trust 42`, `Favor +0.5`, `+0.15` parole log-odds).<br>**2:** Binds `RelFixer` (`Trust 52`, `Favor +1.0`), `ComplianceRisk +4`, `Stress +3`, scrubs `1` minor infraction flag if present.<br>**3:** Binds `RelFixer` (`tag:corrupt_staff`, `Trust 65`, `Favor +1.5`), `UnderworldRep +8`, `ComplianceRisk +14`, `Stress +4`; unlocks **+50% external racket continuity** while locked up & **`14%/yr` OIG Contraband Audit** (`+9m` sentence, `GoodBehavior = 10`, `ComplianceRisk +20`, guard fired if caught); survives release as an active corrupt contact. |
| **2. `prison_guard_parole_pull`**<br>*(Guard / Custodial Staff)* | `p_yr = clamp(0.30 + 0.15*bool(hasFixerGuard) + 0.10*bool(GoodBehavior<55), 0.15, 0.55)`<br>• Gate: `ServedRatio >= 0.30`, `RemainingMonths >= 6`, `Cooldown: 30m` | **1. Constructive (`guard_formal_certify`, `$0` safe):** Request official documentation of GED/workshop hours only.<br>**2. Neutral (`guard_scrub_record`, `$0` if `Favor >= 1.5`, else `0.30x` wage -> `HouseholdPoolID`):** Have guard quietly omit minor disciplinary write-ups from parole packet.<br>**3. Reckless (`guard_furlough_escape`, `1.20x` wage -> `HouseholdPoolID` or `$0` if `UnderworldRep >= 45` syndicate debt):** Attempt a bribed medical-transfer prison break. | **1:** `GoodBehavior +6`, `+0.25` parole log-odds on next `prison_parole_hearing`, `+4 Trust`, `0` `ComplianceRisk`.<br>**2:** Clears `1` infraction, `GoodBehavior +10`, `Favor -1.5`, `ComplianceRisk +8`, adds `8%/yr` post-release audit risk.<br>**3:** `ComputeLogOdds` escape roll (`p0 = 0.32`, `+0.08*(INT-10)`, `+0.06*(LCK-10)`, `+0.012*(100-CorruptionIndex)`, `+0.02*(Guard.Trust-50)`, clamped `[0.12, 0.72]`). **Win:** Sets `LegalStatus = "fugitive"`, `IllicitHeat = 95`, `ComplianceRisk = 90`, blocks formal domestic jobs/banking/visas, forces underground syndicate life or flight to low-`RuleOfLaw` country. **Fail:** `+24m` added sentence, `GoodBehavior = 0`, `Stress +20`, guard severed. |
| **3. `prison_inmate_white_collar_cellmate`**<br>*(White-Collar Financier)* | `p_yr = clamp(0.32 + 0.22*bool(whiteCollarConviction) + 0.10*bool(Edu>=45), 0.20, 0.62)`<br>• Gate: `RemainingMonths >= 3`, `Cooldown: 24m` | **1. Constructive (`inmate_wc_study_circle`, `$0` safe):** Form a clean law/accounting study group in the library.<br>**2. Neutral (`inmate_wc_commissary_advice`, `$0`):** Help structure legal commissary budgeting & appeals without new fraud.<br>**3. Reckless (`inmate_wc_shell_blueprint`, `$0`):** Learn shell-company layering, trade-invoicing & corporate front evasion. | **1:** `+3.5 Education` (via `ApplySoftCapGain`), `GoodBehavior +3`, `Stress -3`; creates `RelFriend` (`Trust 62`, `Favor +1.5`, `tag:role:white_collar_financier`); post-release grants `+0.30` log-odds on first legitimate `start_business`.<br>**2:** `+1.5 Education`, `RelAcquaintance` (`Trust 52`, `Favor +1.0`), `Stress -2`, `0` `ComplianceRisk`.<br>**3:** `UnderworldRep +10`, `+2.5 Education`, `GoodBehavior -4`, `ComplianceRisk +8`; creates **`RelSyndicateContact`** (`Trust 68`, `Favor +2.0`, `tag:syndicate_sponsor:white_collar_ring`); **bridges into `v0.17.1`** with a post-release warm intro into a **White-Collar Conspiracy Ring** / **Cyber Syndicate** + permanent `+15%` `launder_proceeds` throughput efficiency bonus. |
| **4. `prison_inmate_syndicate_lieutenant`**<br>*(Veteran Syndicate Lieutenant)* | `p_yr = clamp(0.34 + 0.24*bool(UnderworldRep>=20) + 0.16*bool(Routine=="prison_hustle"), 0.18, 0.68)`<br>• Gate: `RemainingMonths >= 4`, `Cooldown: 24m` | **1. Constructive (`inmate_lt_polite_distance`, `$0` safe):** Maintain courteous distance; focus on vocational/yard routine without owing favors.<br>**2. Neutral (`inmate_lt_yard_solidarity`, `$0`):** Train together and observe prison silence (`omertà`) without taking crew tasks.<br>**3. Reckless (`inmate_lt_crew_sponsorship`, `$0`):** Handle cellblock logistics/collections and take a formal syndicate blood oath / referral. | **1:** `GoodBehavior +2`, `Stress -2`, binds neutral `RelAcquaintance` (`Trust 35`), `0` underworld debt.<br>**2:** Binds `RelFriend` (`Trust 58`, `Favor +1.0`, `tag:inmate_ally`), `Stress -4`, reduces `prison_yard_conflict` physical injury risk by `-40%` while incarcerated, `UnderworldRep +4`, `GoodBehavior -1`.<br>**3:** `UnderworldRep +16`, `GoodBehavior -8`, `Stress +5`, `12%/yr` disciplinary infraction risk (`+3m` term). Binds **`RelSyndicateContact`** (`Trust 74`, `Favor +2.5`, `tag:syndicate_sponsor:<regional_archetype>` matching country); **bridges into `v0.17.1`** by queuing `syndicate_post_release_welcome` upon release — offering immediate **`Soldier` entry** (`+0.45` sponsorship log-odds, skipping `Associate` probation) or crew seed backing! |

#### E. Bilingual EN/RU `TextRef` Keys (`packs/modern-2026/locale/{en,ru}.yaml`)

| `TextRef` Key | English (`en.yaml`) | Russian (`ru.yaml`) |
| :--- | :--- | :--- |
| `modern.rel.fixer` | `Fixer / Inside Contact` | `Решала / Связной` |
| `modern.rel.syndicate_contact` | `Syndicate Contact` | `Контакт в синдикате` |
| `modern.story.prison_guard_contraband.title` | `Quiet Offer From Guard {{.Target}}` | `Тихое предложение от надзирателя ({{.Target}})` |
| `modern.story.prison_guard_contraband.body` | `Correctional officer {{.Target}} hints at off-the-books access to phones and outside channels.` | `Сотрудник охраны {{.Target}} намекает на нелегальный канал связи и передач с волей.` |
| `modern.story.prison_guard_contraband.choice_clean` | `Decline politely and stay clean ($0)` | `Вежливо отказаться и не нарушать режим ($0)` |
| `modern.story.prison_guard_contraband.choice_info` | `Trade harmless yard rumors for goodwill ($0)` | `Обменяться безопасными слухами ради лояльности ($0)` |
| `modern.story.prison_guard_contraband.choice_smuggle` | `Pay for contraband phone & pipeline` | `Оплатить нелегальный телефон и канал связи` |
| `modern.story.prison_guard_parole.title` | `File Adjustment With {{.Target}}` | `Корректировка дела через {{.Target}}` |
| `modern.story.prison_guard_parole.body` | `With parole review approaching, {{.Target}} offers varying degrees of influence over your custodial dossier.` | `Приближается комиссия по УДО; {{.Target}} предлагает разные способы повлиять на ваше личное дело.` |
| `modern.story.prison_guard_parole.choice_certify` | `Request formal conduct & study certification ($0)` | `Запросить официальную характеристику по учёбе ($0)` |
| `modern.story.prison_guard_parole.choice_scrub` | `Have minor write-ups scrubbed from your file` | `Убрать мелкие взыскания из досье` |
| `modern.story.prison_guard_parole.choice_escape` | `Bribe for a staged medical-transport escape` | `Подкупить конвой для побега при этапировании` |
| `modern.story.prison_inmate_wc.title` | `Cellblock Connection: {{.Target}}` | `Знакомство в камере: {{.Target}}` |
| `modern.story.prison_inmate_wc.body` | `Former financier {{.Target}} splits time between the prison law library and mapping offshore compliance loopholes.` | `Бывший финансист {{.Target}} проводит дни между тюремной библиотекой и разбором офшорных схем.` |
| `modern.story.prison_inmate_wc.choice_study` | `Form a legitimate law & accounting study circle ($0)` | `Создать учебный кружок по праву и учёту ($0)` |
| `modern.story.prison_inmate_wc.choice_budget` | `Collaborate on commissary budgets & appeal notes ($0)` | `Помогать с расчётами и апелляциями ($0)` |
| `modern.story.prison_inmate_wc.choice_shell` | `Learn shell-front laundering blueprints ($0)` | `Изучить схемы отмывания через фиктивные фирмы ($0)` |
| `modern.story.prison_inmate_lt.title` | `Veteran Shot-Caller: {{.Target}}` | `Авторитетный сиделец: {{.Target}}` |
| `modern.story.prison_inmate_lt.body` | `Syndicate lieutenant {{.Target}} watches the yard closely and tests who can be trusted after release.` | `Ветеран синдиката {{.Target}} присматривается к новичкам и оценивает, на кого можно опереться после выхода.` |
| `modern.story.prison_inmate_lt.choice_distance` | `Keep respectful distance and focus on trade certs ($0)` | `Держать уважительную дистанцию и учиться ($0)` |
| `modern.story.prison_inmate_lt.choice_solidarity` | `Train together and honor block silence ($0)` | `Тренироваться вместе и соблюдать кодекс ($0)` |
| `modern.story.prison_inmate_lt.choice_sponsor` | `Run cellblock errands for formal syndicate sponsorship ($0)` | `Взять поручения ради рекомендации в синдикат ($0)` |
| `modern.chron.prison_escape_success` | `Slipped custody with corrupt guard aid — now wanted as a fugitive` | `Побег при содействии охраны — теперь вы в федеральном розыске` |
| `modern.chron.prison_escape_failed` | `Escape attempt thwarted (+24m added to sentence)` | `Попытка побега сорвалась (+24 мес. к сроку)` |
| `modern.chron.prison_syndicate_intro` | `Prison ally {{.Target}} opened a warm introduction into the local syndicate` | `Тюремный союзник {{.Target}} дал рекомендацию в местный синдикат` |

### 2.6 Stage 6: Criminal Record Collateral Consequences & Expungement

`PersonComponent.CriminalRecord` (`[]ConvictionRecord`) stores `{ID, OffenseID, Class, ConvictedTick, CompletedTick, CountryISO3, Expunged, ExpungedTick}`.

1. **Formal Career & Credit Effects (`apply_job`, `opportunities`, `commands_modern.go`):**
   - **Unexpunged Misdemeanor:** `-0.25` logit hiring penalty on corporate `Rung >= 2` roles; zero sector bans.
   - **Unexpunged Felony (Property/Violent/Organized):** Hard-blocks `finance` (`Rung >= 2`), `defense` (all rungs), and `science` (`Rung >= 3`); applies `-0.85` logit hiring penalty on `Rung >= 2` corporate roles; `Rung 1` (`retail_associate`, `field_technician`, `it_support_tech`) and entrepreneurship remain open (`-0.25` logit penalty, **offset by `+0.35` logit** if actor completed GED/Vocational in prison per RAND study).
   - **Unexpunged White-Collar Felony:** Hard-blocks `finance` (all rungs) and executive `Rung >= 4` roles across all sectors; adds `+0.30/mo` permanent baseline `ComplianceRisk` scrutiny until expunged.
2. **International Visa & Relocation Inadmissibility (`relocate` / `v0.14.0` Visa Integration):**
   - **Strict Jurisdictions (USA, CAN, AUS, NZL, JPN, SGP, GBR — INA §212(a)(2) & IRPA model):**
     - Unexpunged felony: **`-85%` (hard-blocked without waiver)** on Work/Student/Investor/Tourist relocation; eligible for formal rehabilitation waiver after `60m` (`5y`, CAN IRPA) or `120m` (`10y`, US waiver proxy). Petty-offense exception: single misdemeanor with sentence `<= 6m` carries only `-20%` penalty.
     - Foreign expungement nuance (see Alignment Question Q4): Under real U.S. INA law, domestic expungements do not erase felony inadmissibility without a waiver.
   - **Moderate Jurisdictions (EU/Schengen, CHE, KOR, TWN — ETIAS/SIS model):**
     - Unexpunged felony: `-55%` logit penalty (hard-block for active `felony_organized` / SIS alerts); **clears to `0%`** once legally expunged.
   - **Open / Emerging Jurisdictions & Citizenship Return:**
     - Returning to `CitizenshipCountryID` is always `100%` permitted. Humanitarian/Disaster Asylum (Section 3.5) ignores `misdemeanor` and `tax_evasion` records (UNHCR Article 1F bars only `felony_violent` / `felony_organized`).
3. **Expungement / Record Sealing Path (`petition_expungement` command):**

| Record Class | Clean Wait Post-`CompletedTick` | Filing Fee (2026 Real USD, CPI-Scaled) | Base Approval Odds (`ComputeLogOdds`) | Cooldown on Denial |
| :--- | :---: | :---: | :---: | :---: |
| **`misdemeanor`** | `36m` (`3y`) | `$1,000` (`$0` legal-aid if cash `< 1x` median wage) | `78%` (`+counsel`, `+Rep`, `+employed`) | `12m` |
| **`felony_property` / `felony_white_collar`** | `60m` (`5y`) + fines paid | `$3,500` | `60%` (`+Tier 1/2 counsel`, `+GED/degree`, `-priors`) | `12m` |
| **`felony_violent` / `felony_organized`** | `120m` (`10y`) + fines paid | `$8,000` (Executive Pardon / Clemency track) | `35%` (`+Elite counsel`, `+Rep >= 40`) | `24m` |

---

## 3. City-Level Multi-Hazard Disasters (USGS / NOAA / EM-DAT)

### 3.1 Deprecating Country-Level `SeismicHazard` (`worlddata.sqlite` Schema v3)

In `internal/storage/fullearth.go:369-403`, country-level `SeismicHazard` assigns `USA = 0.35` uniformly to New York, Austin, Chicago, and San Francisco, while omitting floods (EM-DAT #1 global hazard by frequency), tropical cyclones, and severe heatwaves/droughts ([EM-DAT](https://www.emdat.be/)).

**`worlddata.sqlite` v3 City Schema Extension (`WorldCityRecord`, `modern.CityComponent`, `modern.SimLODCity`):**
- Deprecate `countries.seismic_hazard` (retained as legacy read-only column `0` or removed in v3 migration).
- Add 6 calibrated city-level columns to `cities`:
  - `seismic_annual_prob REAL NOT NULL` — Annualized Poisson probability of damaging `M >= 6.5` / MMI VII+ urban shaking (`p_yr = 1 - (1 - p_30)^(1/30)`).
  - `cyclone_annual_prob REAL NOT NULL` — Annualized probability of damaging tropical cyclone/typhoon/hurricane strike (`Cat 1+` wind/surge).
  - `flood_annual_prob REAL NOT NULL` — Annualized probability of major fluvial/pluvial/coastal urban flooding.
  - `drought_heat_annual_prob REAL NOT NULL` — Annualized probability of severe prolonged heatwave (`>= 5` extreme days) or municipal drought rationing.
  - `coastal_tsunami_risk INTEGER NOT NULL` — Boolean (`0/1`, NOAA NCEI coastal subduction tsunami run-up zone; triggers tsunami multiplier on `Major`/`Catastrophic` seismic hits).
  - `building_code_resilience REAL NOT NULL` — Structural resilience index `[0.25, 0.95]` governing damage and injury attenuation.

### 3.2 Empirical City Hazard Calibration Table (Curated Anchors)

| City (`ISO3`) | `seismic_annual_prob` | `cyclone_annual_prob` | `flood_annual_prob` | `drought_heat_annual_prob` | Tsunami Flag | Building Resilience | Primary Empirical Anchor |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| **San Francisco** (`USA`) | `0.0420` | `0.000` | `0.025` | `0.045` | `1` | `0.88` | [USGS](https://earthquake.usgs.gov/) UCERF3 Bay Area `~72%–74%` 30y `M>=6.7` |
| **New York** (`USA`) | `0.0010` | `0.025` | `0.038` | `0.040` | `0` | `0.86` | Low intraplate seismicity; NOAA coastal storm surge |
| **Miami** (`USA`) | `0.0003` | `0.115` | `0.095` | `0.055` | `0` | `0.84` | [NOAA](https://www.ngdc.noaa.gov/hazard/) Atlantic hurricane return ~8–9y; king-tide flood |
| **Austin** (`USA`) | `0.0004` | `0.015` | `0.045` | `0.095` | `0` | `0.82` | Flash flood alley + severe summer heat dome |
| **Berlin** (`DEU`) | `0.0005` | `0.000` | `0.018` | `0.035` | `0` | `0.90` | Low seismic; European summer heatwave trend |
| **Tokyo** (`JPN`) | `0.0394` | `0.095` | `0.042` | `0.055` | `1` | `0.94` | Japan HERP `70%` 30y `M7` (`3.94%/yr`); Western Pacific typhoons |
| **Singapore** (`SGP`) | `0.0008` | `0.002` | `0.022` | `0.050` | `0` | `0.93` | Equatorial (outside Coriolis cyclone belt); urban drainage |
| **Istanbul** (`TUR`) | `0.0185` | `0.000` | `0.032` | `0.065` | `1` | `0.58` | Main Marmara Fault `35%–47%` 30y `M>7.3` (`1.43%–2.10%/yr`) |
| **Lagos** (`NGA`) | `0.0004` | `0.000` | `0.140` | `0.095` | `0` | `0.36` | Coastal lagoon pluvial/tidal flooding (EM-DAT West Africa) |
| **Manila** (`PHL`) | `0.0350` | `0.180` | `0.155` | `0.060` | `1` | `0.48` | Pacific Ring of Fire + highest urban typhoon frequency |
| **Jakarta** (`IDN`) | `0.0280` | `0.005` | `0.165` | `0.050` | `1` | `0.46` | Subsidence + monsoon flood; Sunda Arc seismicity |
| **Mumbai** (`IND`) | `0.0080` | `0.045` | `0.150` | `0.090` | `0` | `0.50` | Arabian Sea cyclones + intense monsoon flooding |
| **Santiago** (`CHL`) | `0.0450` | `0.000` | `0.025` | `0.085` | `0` | `0.85` | Nazca subduction megathrust + central Chile megadrought |
| **Cairo** (`EGY`) | `0.0090` | `0.000` | `0.015` | `0.135` | `0` | `0.52` | Nile/MENA extreme heat & water stress |

- **Offline Deterministic Fallback for Remaining ~1,060 Cities (`tools/ingest/` & `fullearth.go`):** Derived from `(Latitude, Longitude)`, regional tectonic/monsoon/cyclone basin masks (`|lat| in [6°, 34°]` western oceanic basins for cyclones), and `GDPPerCapitaUSD` for `building_code_resilience` (`clamp(0.30 + 0.16 * log10(gdp/500), 0.30, 0.92)`), guaranteeing 100% offline coverage.

### 3.3 Monthly Poisson Hazard Engine & Impact Matrix (`internal/systems/hazards`)

Each tick (`PhaseWorldMacro`), `hazards.System` evaluates all 4 channels for the protagonist's residence city plus any city where the protagonist owns `KindProperty` or `KindBusiness`:
- **Seasonal Weighting:** Monthly hazard rate $p_{\text{tick}}(m)$ preserves the exact annual survival integral $\prod_{m=1}^{12}(1 - p_{\text{tick}}(m)) = 1 - p_{\text{yr}}$ while concentrating cyclones in local storm season (NH Jul–Nov / SH Jan–Apr) and heatwaves in local summer (NH Jun–Sep / SH Dec–Mar); seismic stays uniform `AnnualToTickHazard(p_yr, 12)`.
- **Severity Roll on Trigger:** `65%` **Moderate**, `28%` **Major**, `7%` **Catastrophic** (per-city per-channel cooldown: `24m` for seismic/drought, `12m` for cyclone/flood).

| Hazard Channel | Property Value & Repair Shock (Mod / Maj / Cat) | Business Uptime & Sector Mitigation | Health & Mortality Impact (Softened Guardrail) | Macro / City Ripple |
| :--- | :--- | :--- | :--- | :--- |
| **Seismic** *(+`1.35x` if `coastal_tsunami_risk` & Maj/Cat)* | Value `-6% / -16% / -32%` $\times (1 - 0.5\cdot R)$; Repair `4% / 12% / 28%` of value | Downtime `1m / 2m / 4m` (`UptimeMult 0.50/0.20/0.0`); `remote_ready` tech firms cut revenue loss `60%` | Health `-6 / -16 / -30` $\times (1 - 0.65\cdot R)$; **Guardrail:** if pre-hit `Health > 30`, clamped to `>= 8` (no cheap insta-death); `Health <= 25` on Catastrophic can trigger `DeathCauseNaturalDisaster` | City `PropertyIndex` dips & mean-reverts over `18m–36m` |
| **Cyclone / Typhoon** | Value `-4% / -12% / -24%`; Repair `3% / 10% / 22%` | Downtime `1m / 2m / 3m`; `solar_backup` (`grid_resilient`) halves home stress & remote disruption | Health `-4 / -10 / -18`; interrupt **Evacuate** choice (`$350` CPI-scaled) cuts injury `70%` | `RentIndex` temporary spike (`+6%` for `6m`) |
| **Urban Flood** | Value `-3% / -10% / -20%`; Repair `3% / 9% / 18%`; Rental `VacantMonths +2 / +4` | Downtime `1m / 2m` (highest on `consumer`/`real_estate`; near-zero on `remote_global`) | Health `-3 / -8 / -14` + `2m` elevated acute illness risk (`IllnessRiskMult * 1.4`) in low-GDP cities | Local utility & transport disruption |
| **Drought / Heatwave** | Value `0% / -3% / -6%` (minimal structural loss) | `energy` & onsite `consumer` output `-15% / -30%` for `2m–3m` | Health `-4 / -10 / -18` (amplified `1.5x` if `Age >= 65` or `LifestyleFrugal`; attenuated `60%` by `solar_backup` or `Comfortable/Luxury`) | Temporary `CostOfLivingMult +12% / +25% / +45%` for `2m–4m` |

*(Where $R = \text{building\_code\_resilience}$.)*

### 3.4 Catastrophe Insurance & Swiss Re Protection Gap

Anchored to [Swiss Re *sigma* 2024](https://www.swissre.com/) (`43%` global economic losses insured vs. `57%` protection gap; `80%–90%` uninsured in emerging markets):

- **Commands:** `toggle_hazard_insurance` (`TargetKind: "property" | "business"`, `TargetID`). Attaches a recurring monthly `kernel.Contract` (`actor.ID`/`firmID` $\rightarrow$ `e.CapPoolID`).
- **Actuarial Monthly Premium:**
  $$\text{MonthlyPremium} = \text{AssetValue} \cdot \frac{1.25}{12} \cdot \left(0.18 \cdot p_{\text{seismic}} + 0.14 \cdot p_{\text{cyclone}} + 0.12 \cdot p_{\text{flood}}\right) \cdot \text{PenetrationSurcharge}$$
  where `PenetrationSurcharge = 1.0` for high-penetration economies (`insurance_penetration >= 0.35`: USA, DEU, JPN, SGP) and scales up to `1.45` in under-insured emerging markets (`insurance_penetration < 0.15`: NGA, IDN, PHL), organically reproducing real regional protection gaps without forbidding coverage.
- **Payout Mechanics:**
  - **Property:** Covers **`80%`** of structural repair damage above a `5%` asset-value deductible (`e.CapPoolID` $\rightarrow$ `actor.ID`).
  - **Business Interruption:** Covers **`70%`** of lost monthly baseline revenue during hazard downtime (`e.CapPoolID` $\rightarrow$ `firmID`).
  - **Uninsured Fallback:** Unpaid repair bills convert to an automatic structural depreciation (`CurrentValue` reduced permanently until repaired) or optional disaster-relief loan (`PolicyRate + 1%`) — zero forced instant bankruptcy.

### 3.5 Humanitarian / TPS / Disaster Asylum Relocation Eligibility

- Triggered when a **`Major`** or **`Catastrophic`** disaster strikes `pc.ResidenceCityID` (or city cumulative stability drops `< 30` post-event).
- Sets `PersonComponent.HumanitarianEligibleUntilTick = ws.Clock.Tick + 24` (`24m` relocation window).
- Effects inside `relocate` (and `v0.14.0` Visa System):
  - Unlocks **`VisaPathHumanitarian`** (no employer sponsorship, tertiary degree, or investor threshold required).
  - Waives `50%` of `movingCost` via resettlement assistance (`targetCC.TreasuryID` $\rightarrow$ `targetCC.HouseholdPoolID`) and exempts departing `ExitTaxThreshold` and `CapitalControlRate` emergency exit levies.
  - Approval Odds (`ComputeLogOdds`): Neighboring regional hubs `78%–88%`, OECD humanitarian destinations (DEU, CAN, SWE, AUS) `58%–72%`, strict hubs (SGP, JPN) `18%–28%`; ignores `misdemeanor` and `tax_evasion` records (UNHCR Article 1F excludes only `felony_violent` / `felony_organized`).

---

## 4. Regional Social Reality Events (ILO / World Bank / OECD)

### 4.1 Country-Level Socioeconomic Indicators (`worlddata.sqlite` v3)

Add 5 country-level columns to `countries` (`WorldCountryRecord` & `modern.CountryComponent`) ingested offline via `tools/ingest/` from [ILOSTAT](https://ilostat.ilo.org/data/bulk/), [World Bank Open Data API v2](https://api.worldbank.org/v2/), and [OECD](https://www.oecd.org/):

| Country (`ISO3`) | `informal_emp_rate` (ILOSTAT) | `poverty_headcount_rate` (WB Vulnerability) | `strike_days_per_1k` (ILOSTAT) | `housing_overburden_rate` (OECD `>40%`) | `insurance_penetration` (Swiss Re) | `enforcement_clearance_mult` (UNODC) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **USA** | `0.10` | `0.11` | `18` | `0.18` | `0.62` | `1.00` |
| **DEU** | `0.09` | `0.09` | `24` | `0.13` | `0.58` | `1.15` |
| **JPN** | `0.13` | `0.10` | `1` | `0.11` | `0.55` | `1.35` |
| **SGP** | `0.06` | `0.04` | `0` | `0.09` | `0.60` | `1.40` |
| **TUR** | `0.28` | `0.22` | `12` | `0.24` | `0.14` | `0.85` |
| **NGA** | `0.92` | `0.63` | `45` | `0.34` | `0.04` | `0.55` |

*(Fallback regressions for the remaining 174 economies derive smoothly from `GDPPerCapitaUSD`, `IncomeGini`, `InitInflation`, `RegimeType`, and `Region`.)*

### 4.2 Five Context-Locked Regional Event Families

All events execute inside `events.System` using `AnnualToTickHazard(annual_rate, 12)`, obey the `12m` global non-crisis narrative pacing gap (`EVENTS_CATALOG.md`), apply `EffectiveChoiceStressDelta` trait modifiers, and guarantee `>= 1` free (`$0`) choice (or `>= 2` free fallbacks alongside paid choices):

| Event ID | Annualized Trigger Weight & Context Gate | Choices & Mechanical Outcomes | Item / Tag Mitigations & Trait Affinities |
| :--- | :--- | :--- | :--- |
| **`regional_general_strike`** | `p_yr = clamp(0.04 + strike_days/150 + max(0, CPI-0.05)*1.5, 0.01, 0.45)`; Age `18+`, employed or business owner; Cooldown `24m` | 1. **Join Solidarity Picket (`$0`)**: `-20%` current-month salary (or `-15%` firm revenue), `Rep +5`, grants `solidarity_network` (`12m`)<br>2. **Work Through / Remote Bypass (`$0`)**: Full pay; if onsite `Stress +9, Rep -4`; if `remote_ready` `Stress +2, Rep -1`<br>3. **Unpaid Pause (`$0`)**: `-15%` salary, `Stress -4` | `remote_ready` (`used_laptop`/`workstation_pro`) neutralizes crossing-line friction; Aff: `empathetic` (1), `calculating` (2) |
| **`urban_transit_grid_shutdown`** | `p_yr = clamp(0.05 + (1 - gdp_norm)*0.25 + strike_days/200, 0.02, 0.40)`; Age `16+`, onsite worker or enrolled student; Cooldown `18m` | 1. **Private Ride / Backup Fuel (Paid `$180–$450` CPI-scaled)**: Zero stress/performance loss<br>2. **Endure Commute / Outage (`$0`)**: `Stress +8`, `Health -2`, job `Performance -4`<br>3. **Carpool / Neighbor Share (`$0`, req friend `>=40` or `CHA >= 11`)**: `Stress +2`, `Rep +3`, deepens local bond | **Auto-mitigated** (ambient note only, zero penalty) if actor owns `commuter_car` (`vehicle`) OR `solar_backup` (`grid_resilient`) OR holds `remote_global` job |
| **`regional_housing_squeeze`** | `p_yr = clamp(housing_overburden * 0.9 + max(0, RentIndex-1.15)*0.4, 0.02, 0.35)`; Age `18+`, renting (non-primary homeowner); Cooldown `24m` | 1. **Absorb Rent Hike (`$0` upfront)**: `+18%` monthly rent modifier (`12m`), `Stress +4`<br>2. **Downsize / Roommates (`$0`)**: `-22%` rent (`12m`), `Stress +6`, `Rep -1`<br>3. **Tenant Collective Appeal (`$0`)**: `CHA`/`INT` log-odds roll $\rightarrow$ caps hike at `+4%` + `Rep +5`, or fails (`+18%` hike + `Stress +8`) | Eliminates dead housing inflation tension in NYC, Berlin, Istanbul, Tokyo; Aff: `cautious` (2), `gregarious` (3) |
| **`community_mutual_aid`** | `p_yr = clamp(0.08 + informal_emp_rate*0.30 + post_disaster_bonus, 0.05, 0.45)`; Age `18+`; dual mode (Contributor when solvent / Recipient when distressed); Cooldown `24m` | **Solvent:** 1. **Contribute Cash (`0.25x` wage $\rightarrow$ `HouseholdPoolID`)**: `Rep +7`, `Stress -3`, grants `mutual_aid_credit` (`36m`)<br>2. **Volunteer Time (`$0`, `-15 BW` this tick)**: `Rep +5`, `Stress +1`, grants `mutual_aid_credit`<br>3. **Decline (`$0`)**: `Rep -2`<br>**Distressed (cash `< 0.5x` upkeep or post-disaster):** Draw `$0`-interest bridge grant (`0.75x` wage from `HouseholdPoolID`) if `mutual_aid_credit` or `Rep >= 25` | Directly models rotating savings (*Ajo/Esusu*) & post-crisis community resilience in high-informality nations |
| **`distressed_household_youth_tradeoff`** | `p_yr = clamp(child_labour_rate * 1.4, 0.002, 0.45)` **ONLY** if Age `10–17` AND (`StartingWealthTier == bottom` OR household cash distress); Cooldown `36m` (max twice in youth) | 1. **Informal Market / Workshop Shift (`$0`)**: Transitions to `SchoolStatusNightSchool` (or `NotEnrolled`), adds `+0.35x` local median wage/mo family cash, `Stress +7`, `Health -3`<br>2. **Stay Full-Time in School (`$0`)**: Keeps full schooling & `Edu`, `Stress +8`, `Health -2` (household strain)<br>3. **Apply for Community / NGO Stipend (`$0`)**: `INT`/`LCK` roll $\rightarrow$ preserves schooling + `$80` CPI-scaled grant | Fires authentically in high-`child_labour_rate` economies (`NGA 31%`, `TUR 4.5%`) and virtually never (`<0.5%`) in wealthy OECD households |
| **`informal_sector_hustle`** *(adult complement)* | `p_yr = clamp(informal_emp_rate * 0.65, 0.04, 0.55)`; Age `18+`, unemployed & non-incarcerated; Cooldown `12m` | 1. **Unregistered Micro-Trade (`$0`)**: Earns `0.50x–0.75x` formal wage for `3m` (`HouseholdPoolID -> actor.ID`), zero tax, zero criminal record, `Stress +4`, zero credit-score gain<br>2. **Keep Formal Job Search (`$0`)**: `+5%` next formal interview odds, `Stress +2` | Prevents artificial unemployment dead-ends in high-informality economies (`NGA 92%`, `IND`, `BRA`, `TUR`) without pushing players into crime |

---

## 5. System Architecture, Pre-Mortem Risk Controls & Verification Contract

### 5.1 Package Layout & Data Ownership

- **New Simulation Packages:**
  - `internal/systems/crime/` (`system.go`, `odds.go`, `system_test.go`) — `IllicitHeat` decay, active rackets, delayed white-collar fraud detection rolls, AML/SAR compliance triggers.
  - `internal/systems/hazards/` (`system.go`, `seasonality.go`, `system_test.go`) — 4-channel city Poisson hazard engine, damage/uptime/health settlement, catastrophe insurance payouts, humanitarian eligibility tokens.
  - `internal/systems/legal/` (extended) — Recalibrated `ComputeTrialAcquittalOdds` (`12% / 22% / 35%`), full pretrial/sentencing/prison routine/parole/expungement progression.
- **Command Handlers (`internal/sim/`):**
  - `commands_crime.go`: `commit_offense`, `toggle_racket`, `launder_proceeds`.
  - `commands_legal.go` (extended): `prison_routine`, `petition_expungement`, scaled `legal_defense`, plus interrupt resolvers `resolveArrestBooking`, `resolveCourtHearing`, `resolveParoleHearing`, `resolvePrisonEvent`.
  - `commands_hazards.go`: `toggle_hazard_insurance`, `resolveDisasterResponse`.
- **Component & Schema Changes (`internal/domain/modern/components.go`, `internal/storage/worlddata.go`):**
  - `PersonComponent`: add `LegalStatus` states (`arrested`, `parole`), `IllicitHeat`, `DirtyProceedsUSD`, `UnderworldRep`, `PendingCase *LegalCase`, `PrisonState *PrisonState`, `CriminalRecord []ConvictionRecord`, `HumanitarianEligibleUntilTick`, `MutualAidCreditUntilTick` (all `omitempty` for backward-compatible snapshot deserialization).
  - `CityComponent` & `WorldCityRecord` (v3): 4 annualized hazard probabilities + `CoastalTsunamiRisk` + `BuildingCodeResilience`.
  - `PropertyComponent` / `FirmComponent`: `HazardInsured bool`, `RepairBacklogLocal kernel.Amount`, `DowntimeMonthsLeft int`.

### 5.2 Pre-Mortem Failure Modes & Engineered Controls

| Failure Mode | Root Cause Risk | Engineered Mitigation |
| :--- | :--- | :--- |
| **Crime Money-Printer Exploit** | Bots chaining low-detection `auto_theft` or `embezzlement` faster than risk compounds | Engine-enforced `3m–12m` cooldowns + compounding `IllicitHeat` logit penalty + `DirtyProceedsUSD` AML SAR escalation + `100%` illicit forfeiture on conviction; verified by `tools/balance -mc` Exploit Bot `< $150M` p90 cap |
| **Unavoidable Prison Death Spiral** | Multi-year `5y–15y` term applying old `+1.5 Stress/mo` & health wear killing actor before release | Active `prison_yard_pt` & `prison_ged_study` routines offset stress/health wear; country-scaled institutional wear; parole unlocks at `45%`/`60%` served (`85%` good-time cap) |
| **Unfair Instant-Death Disaster RNG** | Single catastrophic quake ending a healthy 35-year run with zero counterplay | Non-instant-death guardrail when pre-hit `Health > 30`; evacuation choice cuts cyclone injury `70%`; `solar_backup` & `commuter_car` mitigate disruption; `24m` hazard cooldown & post-crisis adaptation damper |
| **Bail / Fine / Repair Soft-Lock** | Blocking modal requiring cash player lacks | `CanAffordInterruptChoice` gates paid choices upfront; every modal includes `$0` fallback (pretrial detention, public defender, uninsured asset depreciation, infirmary queue) |
| **Ledger Conservation Violation** | Illicit payouts, bail refunds, or insurance claims mutating cash directly | Every transfer routes through `ws.Ledger.Transfer` / `PayWithAutoFX` against canonical pools (`HouseholdPoolID`, `TreasuryID`, `CapPoolID`), verified every tick by `VerifyConservation()` |

### 5.3 Verification & CI Gates

1. **Unit & Determinism Tests:** `go test -race ./...` + `TestDeterminism -count=5` across crime, trial, prison, parole, expungement, 4-channel disasters, and regional events.
2. **Empirical Monte Carlo Calibration (`tools/balance -mc -seeds 10000`):**
   - Trial acquittal rates converge to `12% ± 2%` (T0), `22% ± 2%` (T1), `35% ± 3%` (T2) at neutral modifiers.
   - Ongoing corporate embezzlement median detection duration converges to `12m ± 2m` (ACFE 2024).
   - City hazard 30-year cumulative incidence matches anchors (Tokyo M7 `~70% ± 3%`, SF `~72% ± 3%`, Istanbul `~43% ± 4%`, NYC seismic `< 4%`).
   - Crime-focused bot archetype net-worth p50 remains strictly bounded with `> 40%` lifetime arrest/conviction rate under sustained offending.
3. **Bilingual Parity (`packcheck`):** 100% EN/RU localization key coverage across all new commands, `Preview()` factor labels, chronicle templates, storylets, and legal/prison/disaster status pills.
4. **Prison Guard & Inmate Networking (`TestPrisonNetworkingAutoFastForwardAndO1Caps`):** Advances `60m` incarceration under `12m` Auto-FF cadence; verifies clean pause on each custom event, `$0` fallback availability (`CanAffordInterruptChoice`), `B6 <= 4` / total non-family `<= 32` cap enforcement, and bit-exact `SplitRNG` determinism (`-count=5`).
5. **Prison-to-Syndicate Bridge (`TestPrisonToSyndicateBridgeHandover`):** Verifies `prison_inmate_syndicate_lieutenant` (`inmate_lt_crew_sponsorship`) and `prison_inmate_white_collar_cellmate` (`inmate_wc_shell_blueprint`) persist `RelSyndicateContact` across prison release and unlock `Soldier` sponsorship or `LaunderEfficiencyBonus` in `v0.17.1` with zero ledger conservation drift (`VerifyConservation() == nil`).

---

## 6. Design Alignment Questions (Select One Option per Question Before Implementation)

1. **Q1 — Criminal Offense Scope & Violence Boundary:**
   - **A)** Full 3-tier catalog including non-graphic violent street robbery (`street_robbery`) with injury risk and severe violent-felony sentencing alongside property, organized, and white-collar paths.
   - **B)** Strictly non-violent economic offenses only (theft, burglary, auto theft, fencing, smuggling, embezzlement, insider trading, shell tax fraud — omit violent robbery entirely).
   - **C)** Organized & white-collar financial crimes only (focus Worldline on economic/corporate wrongdoing and skip petty street crime).

2. **Q2 — Multi-Year Prison Sentence Pacing (`6m–15y`):**
   - **A)** Standing Routine + Auto-Fast-Forward (`3m`/`12m` cadence remains usable in prison, pausing only on Yard Conflicts, Parole Hearings, GED/Cert completion, or Release — a 10y sentence plays in ~2–3 min).
   - **B)** Granular `1m` prison turns (forces monthly cadence during incarceration for tick-by-tick prison management).
   - **C)** Narrative Montage Compression (sentences `> 2y` skip routine ticking and resolve via 2–3 landmark turning-point interrupts: study, conflict, parole).

3. **Q3 — Catastrophic Disaster Lethality:**
   - **A)** Realistic, Slightly Softened (recommended — aligns with `BALANCE_METHODOLOGY_RESEARCH.md` Part 4: heavy asset/uptime/injury hits, non-instant-death guardrail while `Health > 30`, automatic post-crisis adaptation damper).
   - **B)** Strict Empirical Tail Mortality (catastrophic M7.5+ quake in a low-building-code city can kill even a healthy protagonist on an unlucky roll).
   - **C)** Economic & Health-Friction Only (disasters damage property, business uptime, and health, but are capped so they never directly cause `DeathCauseNaturalDisaster`).

4. **Q4 — Criminal Record & Foreign Expungement Recognition on Visas:**
   - **A)** Country-Authentic Divergence (EU/Schengen respects domestic expungement immediately; strict jurisdictions like USA/CAN/AUS/JPN still require a `5y–10y` waiver/rehabilitation wait for felonies, matching real INA §212 / IRPA law).
   - **B)** Unified Global Expungement (once a conviction is expunged domestically, all international visa penalties clear uniformly for predictable UX).
   - **C)** Domestic Career & Credit Only (criminal records penalize formal jobs, credit score, and compliance risk, but do not restrict international relocation/visas).

---

## Sources

- **FBI Uniform Crime Reporting (UCR) / Crime Data Explorer (CDE):** https://cde.ucr.cjis.gov/
- **UN Office on Drugs and Crime (UNODC) Open Data:** https://dataunodc.un.org/
- **U.S. Bureau of Justice Statistics (BJS — FJSP, SCPS, NCRP, NCVS):** https://bjs.ojp.gov/ | https://bjs.ojp.gov/programs/ncvs
- **Association of Certified Fraud Examiners (ACFE) — *Occupational Fraud 2024: A Report to the Nations*:** https://www.acfe.com/
- **RAND Corporation — Correctional Education Meta-Analysis (Recidivism & Post-Release Employment):** https://www.rand.org/
- **USGS Earthquake Hazards Program (UCERF3 / NSHM):** https://earthquake.usgs.gov/
- **NOAA NCEI Natural Hazards & Historical Tsunami Database:** https://www.ngdc.noaa.gov/hazard/
- **EM-DAT (CRED) International Disaster Database:** https://www.emdat.be/
- **Swiss Re Institute (*sigma* Natural Catastrophes & Resilience Protection Gap):** https://www.swissre.com/
- **International Labour Organization (ILOSTAT — Informal Employment, Child Labour, Strikes/Lockouts):** https://ilostat.ilo.org/data/bulk/
- **World Bank Open Data API v2 (World Development Indicators & Poverty Headcount):** https://api.worldbank.org/v2/
- **OECD Affordable Housing Database (Housing Cost Overburden Rate):** https://www.oecd.org/
