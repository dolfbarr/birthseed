# Worldline Technical Specification: Housing, Consumer Credit, Personal Assets Lifecycle, Global Macro Shocks & Playable Survival (`v0.15.0`–`v0.16.1`)

- **Target Document Path:** `docs/design/HOUSING_CREDIT_MACRO_SPEC.md`
- **Target Releases:** `v0.15.0` (Residential Housing Deepening & Monthly Cashflow Panel), `v0.15.1` (Consumer Credit, Installment Loans, Trade Unions & Professional Associations, `drivers_license` Car Gate & Expanded / Youth Shop), `v0.15.2` (Personal Asset Lifecycle & Commercial Real Estate), `v0.16.0` (Global Macro Shock Regimes, Duration Bonds, Vol & Inflation COLA), and `v0.16.1` (Total-NW Audits, Deep Bankruptcy, Welfare & Playable Homelessness)
- **Roadmap Alignment Note:** Aligned to the atomic SemVer sequence `v0.15.0`–`v0.16.1` in `docs/architecture/ROADMAP.md` (superseding earlier `v0.12.0`–`v0.13.0` / `v0.14.0`–`v0.15.0` draft slots). In `v0.15.1`, Trade Unions & Professional Associations (monthly dues -> `-30%` layoff hazard & `+4%` interview boost) and the `drivers_license` car purchase gate (credential introduced in `v0.10.1`) ship alongside consumer credit and the expanded/youth shop.
- **Audited Baseline:** `SimVersion = "0.7.0"` (`internal/systems/{household,business,career,macro,policy,markets,accounting,events,legal}`, `internal/sim/{commands_modern,commands_business,bootstrap,queries}.go`, `packs/modern-2026/{items,geography,sectors}.yaml`, `docs/design/BALANCE_METHODOLOGY_RESEARCH.md`).
- **Binding Constraints:** Zero kernel rewrites; acyclic package DAG (`AGENTS.md`); bit-exact determinism (`SplitRNG`, sorted entity iteration, 128-bit `MulDiv`); SFC `Ledger.VerifyConservation()` on every tick; `v1 -> v2` component schema upcasters; bilingual `en`/`ru` `TextRef` parity; locked "realistic, slightly softened with post-crisis adaptation damper" failure contract.

---

## 0. Current Baseline Gaps Resolved by This Specification

| Subsystem / File | Verified Deficit in `v0.7.0` | Remediation in `v0.15.0`–`v0.16.1` |
| :--- | :--- | :--- |
| `internal/systems/household/system.go:460-540` | Housing rent and food/living are coupled inside `LifestyleTier`; failed upkeep preserves `Luxury` for `+1.2` Stress; entry-level NYC worker has `-$1,352/mo` Frugal deficit. | Decouple `HousingMode`/`HousingTier` from `LifestyleTier`; add Parents & Roommates (`45–60%`); enforce auto-downgrade cascade & eviction. |
| `internal/sim/bootstrap.go:986-990` | `NetWorthUSD` adds `PropertyComponent.CurrentValue` without subtracting mortgage principal (taking a mortgage inflates NW by borrowed principal). | Track exact amortized `LoanComponent.RemainingPrincipal`; extract unified `modern.EstimateTotalNetWorthUSD` subtracting all debt principal. |
| `internal/sim/commands_modern.go:1949-2065` | Single fixed 20y mortgage (`policy_rate + 2.5%`), 20% down only, salary-only DTI, no principal amortization, no ARM, no refinance. | Add `CompLoan` with Fixed/Variable mortgages, credit-score pricing, multi-source DTI, amortization, refinancing, auto/installment loans, and credit lines. |
| `internal/systems/business/system.go:310-375` | `tickRentalProperties` never updates `CurrentValue` from `PropertyIndex`; player businesses pay `$0` premises rent; no commercial real estate. | Add `internal/systems/housing` for live valuation sync, wear, repairs, renovations, commercial classes (`retail`/`office`/`warehouse`), and own-business rent synergy. |
| `packs/modern-2026/items.yaml`, `internal/sim/queries.go:748-749` | Only 8 items; Health/Stress `ModifierStack` entries unread; no slot exclusivity; Career & Money tab hard-locked `< 18`. | Expand basic catalog + Age-12+ Youth Pocket-Money Shop; wire Health/Stress modifiers; enforce slot exclusivity, condition wear, repair, trade-in, and idle leasing. |
| `internal/systems/macro/system.go`, `markets/system.go:118` | Independent low-variance Gaussian noise (`SD = 0.003` GDP/CPI; hardcoded `SD = 0.022` equity); `SectorDef.Volatility` dead. | Add synchronized `CompMacroRegime` (5 shock types + housing boom/bust); wire `SectorDef.Volatility` with systematic/idiosyncratic factor model. |
| `internal/systems/accounting/system.go:68-109` | Sovereign bonds redeem at instant par with floating `PolicyRate` and zero default risk (risk-free `36%` `TUR` carry exploit). | Replace with fixed-coupon `1Y/5Y/10Y` bonds priced by exact discrete PV duration on secondary sale + endogenous sovereign debt haircuts. |
| `internal/systems/career/system.go:256-328` | Active salaries have zero inflation COLA; real wages silently erode in high-inflation regimes. | Add annual partial employer COLA (`55–80%` CPI pass-through) + `CmdNegotiateCOLARaise`. |
| `internal/systems/{household,legal,events}/system.go` | Wealth audits evaluate liquid cash only (`$2M` cash check); bankruptcy requires `>= 2` active arrears contracts and has no homelessness/welfare loop. | Switch all wealth checks to `EstimateTotalNetWorthUSD` with IRS-anchored brackets; add voluntary/involuntary deep bankruptcy, country-tiered welfare, 3-tier homelessness, and post-crisis `CrisisAdaptation` damper. |

---

## 1. Housing & Real Estate Deepening (`v0.15.0` / `v0.15.2`)

### 1.1 Architectural Boundary & Data Model (`v0.15.0`)

Introduce a dedicated stateless domain system **`internal/systems/housing`** executing in `kernel.PhasePlayer` immediately before `household.System` and after `business.System`:
- **Package DAG compliance:** Imports only `internal/kernel` and `internal/domain/modern`.
- **Responsibilities:** Property valuation tracking (`PropertyIndex`), residential/commercial lease ticks, tenant vacancy & turnover, physical wear (`PropertyComponent.Condition`, `ItemComponent.Condition`), idle asset leasing payouts, and `EventCurrencyRedenominated` rescaling.

#### Domain Component Extensions (`internal/domain/modern/components.go`, Schema `v2` with upcasters)

```go
const (
    // PersonComponent.HousingMode values
    HousingParents         = "parents"
    HousingRoommates       = "roommates"
    HousingRent            = "rent"
    HousingOwnedPrimary    = "owned_primary"
    HousingHomelessCouch   = "homeless_couch"
    HousingHomelessShelter = "homeless_shelter"
    HousingHomelessStreet  = "homeless_street"

    // Residential HousingTier / PropertyTier values
    TierStudio    = "studio"
    Tier1BR       = "apartment_1br"
    TierFamily    = "family_home"
    TierPenthouse = "luxury_penthouse"

    // PropertyComponent.PropertyClass values
    PropClassResidential = "residential"
    PropClassRetail      = "commercial_retail"
    PropClassOffice      = "commercial_office"
    PropClassWarehouse   = "commercial_warehouse"
)
```

- **`PersonComponent` (additive `v2` fields):**
  - `HousingMode string` (default `"parents"` for `Age < 18` or `Age == 18` with living local parent; `"roommates"` otherwise on adult bootstrap; upcasted from `v1` via primary-home check -> `"owned_primary"` or `"rent"`).
  - `HousingTier string` (active residential tier when renting or living in primary home: `studio`, `apartment_1br`, `family_home`, `luxury_penthouse`).
  - `PrimaryLeaseContractID kernel.ContractID` (active rent contract ID if renting/roommates).
  - `LeaseDepositHeld kernel.Amount` (refundable security deposit held by `HouseholdPoolID`).
  - `LeaseLockUntilTick kernel.Tick` (12-month lease expiry tick).
  - `LeaseSignedRentIndex float64` (locks contractual rent between annual renewals).
  - `CrisisAdaptation float64` (`0.0..1.0`, post-crisis damper; Section 3.5).
  - `WelfareProgram string` (`""`, `"unemployment"`, `"basic_aid"`, `"housing_voucher"`), `WelfareMonthsLeft int`, `WelfareMonthlyLocal kernel.Amount`.
  - `HomelessMonths int`, `CouchHostEntityID kernel.EntityID`.
- **`PropertyComponent` (additive `v2` fields):**
  - `PropertyClass string` (`residential`, `commercial_retail`, `commercial_office`, `commercial_warehouse`).
  - `PropertyTier string` (residential tier or commercial grade: `small`, `mid`, `prime`).
  - `BaselinePropertyIndex float64` (city `PropertyIndex` snapshot at purchase/last valuation sync).
  - `Condition float64` (`0..100`, default `100.0`).
  - `RenovationLevel int` (`0`, `1`, `2`), `RenovationAgeMonths int`.
  - `RentAskMult float64` (`0.85..1.15`, default `1.00`, landlord pricing lever).
  - `LeaseMonthsLeft int` (remaining months on current tenant lease before re-indexing/turnover).
  - `OccupiedByBusinessID kernel.EntityID` (non-zero when leased to player's own business).
  - `CapacityHeadcount int` (max staff supported for own-business synergy: Retail `20`, Office `60`, Warehouse `120`).
- **`FirmComponent` (additive `v2` fields):**
  - `PremisesPropertyID kernel.EntityID` (owned commercial property assigned to this business).
  - `MonthlyPremisesCost kernel.Amount` (computed market rent or reduced owner-occupied facility upkeep).

---

### 1.2 Decoupled Housing Arrangements vs. Consumption Lifestyle (`v0.15.0`)

Monthly personal living expenditure splits into two orthogonal levers:

1. **Consumption Lifestyle (`pc.LifestyleTier`)** governs food, local transit, clothing, leisure, and wellness recovery:
   $$\text{BaseLiving}_{c} = 0.24 \cdot \text{clamp}(\text{city.CostOfLivingMult},\, 0.55,\, 2.20) \cdot \text{city.MedianFormalWage} \cdot \text{NominalScale}$$
   - `Frugal`: `0.55x`, `+6 BW`, ambient stress `+2.0`, health `+0.0/mo`
   - `Modest`: `1.00x`, `+5 BW`, ambient stress `+0.0`, health `+0.0/mo`
   - `Comfortable`: `1.55x`, `+6 BW`, ambient stress `-1.5`, health `+0.18/mo`
   - `Luxury`: `2.65x`, `+10 BW`, ambient stress `-3.0`, health `+0.28/mo`, Reputation `+0.15/mo` (soft-capped)

2. **Housing Arrangement (`pc.HousingMode` + `pc.HousingTier`)** governs shelter cost, capacity, credit/deposit gating, and comfort:
   $$\text{Base1BRRent}_{c} = 0.30 \cdot \text{clamp}(\text{city.RentIndex},\, 0.50,\, 2.50) \cdot \text{city.MedianFormalWage} \cdot \text{NominalScale}$$

| Housing Option | Rent Mult (vs `Base1BR`) | Deposit | Credit Min | Household Capacity | Stress / Social / Gameplay Modifiers |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Living with Parents** | `0.00x` (`0.08x` util share if employed & `low_income`) | `0` | None | Actor only | Requires alive local `RelParent` (`Strength >= 45`). Ages `18–24`: neutral; Age `>= 25`: `+0.8` ambient stress, `-12%` romance/marriage odds, `-0.10 Rep/mo`. Auto-exits if parents die or actor relocates. |
| **Shared Roommates** | `0.45x–0.60x` (default `0.50x`; tight city `RentIndex > 1.4` -> `0.55x`) | `0.5m` | None (`300+`) | Actor only | Accessible while bankrupt or new grad. `+2.5` ambient stress, `-10%` passive stress recovery, cannot house spouse + child without overcrowding (`+4.0` stress/dependent). |
| **Solo Studio** | `0.78x` | `1.0m` | `520` (`2m` dep if `450–519`) | `1–2` adults | Clean solo baseline. `+0.5` ambient stress if living with spouse + child (`+3.0`/child). |
| **Solo 1BR Apartment** | `1.00x` | `1.0m` | `560` | `2` adults | Standard independent adult home; neutral ambient stress; overcrowding penalty if `>= 1` school-age child (`+2.0`/child). |
| **Solo Family (2–3BR)** | `1.55x` | `1.5m` | `600` | `2` adults + `4` children | Eliminates family overcrowding penalties; `-1.0` ambient stress; `+0.10` child school support mood. |
| **Solo Penthouse** | `2.80x` | `2.0m` | `680` | `2` adults + `4` children | `-3.0` ambient stress, `+0.20 Health/mo`, `+0.30 Rep/mo` (soft-capped), networking odds `+4%`. |
| **Owned Primary Home** | `0.00x` rent + Owner Carry (`tax + ins + maint`) | Mortgage Down | Underwritten | Matches `PropertyTier` | Owner Carry = `PropertyTax (0.08–0.18%/mo) + Insurance (0.04%/mo) + Wear` (~`18–26%` of equivalent rent). Grants comfort/capacity bonuses of its actual `PropertyTier` (`Studio..Penthouse`), closing the cheap-home-for-Luxury exploit. |

#### Cross-City Monthly Budget Calibration (2026 USD, Real Terms)

| City | Entry Net | Mid SWE Net | Parents + Frugal | Roommates + Frugal | Studio + Frugal | 1BR + Modest | Family + Comf | Penthouse + Luxury |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **NYC (USA)** | `$3,525` | `$7,589` | `$1,391` | `$3,023` (`+$502`) | `$3,937` | `$5,794` (`+$1,795`) | `$8,980` | `$15,842` |
| **Austin (USA)** | `$2,903` | `$6,250` | `$776` | `$1,658` (`+$1,245`) | `$2,152` | `$3,175` (`+$3,075`) | `$4,920` | `$8,681` |
| **Berlin (DEU)** | `$2,054` | `$4,421` | `$618` | `$1,320` (`+$734`) | `$1,713` | `$2,527` (`+$1,894`) | `$3,916` | `$6,910` |
| **Tokyo (JPN)** | `$1,277` | `$2,749` | `$368` | `$767` (`+$510`) | `$990` | `$1,467` (`+$1,282`) | `$2,272` | `$4,011` |
| **Istanbul (TUR)** | `$500` | `$1,077` | `$75` | `$164` (`+$336`) | `$214` | `$314` (`+$763`) | `$487` | `$859` |
| **Lagos (NGA)** | `$169` | `$365` | `$21` | `$43` (`+$126`) | `$55` | `$82` (`+$283`) | `$127` | `$224` |

#### Lease Contract Lifecycle
- Signing a Solo Rent or Roommates arrangement (`CmdChangeHousing`) transfers `Deposit` (`Actor -> HouseholdPool`) and adds a `PriorityEssential` outflow `Contract` (`Kind = "rent"`, `OnDefault = DefaultGracePeriod`, `GraceLimit = 2`, `ExpiresAt = Tick + 12`).
- **Annual Lease Renewal:** At `ExpiresAt`, contract auto-renews for `12` months with rent re-indexed to `city.RentIndex / LeaseSignedRentIndex`. Under `CoalitionPopulist` or `CoalitionStateCap`, annual rent increases are capped at `CPI + 2%` (rent-control stabilization).
- **Early Lease Break:** Leaving before `LeaseLockUntilTick` forfeits `LeaseDepositHeld` (or `1m` rent penalty); clean move-out at renewal or relocation refunds `LeaseDepositHeld` (`HouseholdPool -> Actor`).
- **Eviction:** Hitting `MissedStreak >= 2` cancels the lease, forfeits deposit, adds `-35` Credit Score, converts unpaid rent to `PriorityUnsecuredDebt` arrears, and transitions the character into the Homelessness arc (Section 3.5) unless they can immediately afford Roommates or move in with parents.

---

### 1.3 Fixed & Variable Mortgages, Amortization, and Refinancing (`v0.15.0`)

#### Unified `LoanComponent` (`modern:loan`)

All debt obligations (mortgages, auto loans, installment loans, personal credit lines) are represented by a `KindLoan` entity owned via `RelOwes` (`Borrower -> LoanEntity`) paired with an active `kernel.Contract` (`PrioritySecuredDebt` or `PriorityUnsecuredDebt`):

```go
type LoanComponent struct {
    LoanKind            string            `json:"loan_kind"` // "mortgage", "auto", "installment", "credit_line"
    RateType            string            `json:"rate_type"` // "fixed", "variable"
    CountryID           kernel.EntityID   `json:"country_id"`
    Currency            kernel.ResourceID `json:"currency"`
    LenderID            kernel.EntityID   `json:"lender_id"`
    CollateralEntityID  kernel.EntityID   `json:"collateral_entity_id,omitempty"`
    ContractID          kernel.ContractID `json:"contract_id"`
    OriginalPrincipal   kernel.Amount     `json:"original_principal"`
    RemainingPrincipal  kernel.Amount     `json:"remaining_principal"`
    CreditLimit         kernel.Amount     `json:"credit_limit,omitempty"` // credit_line only
    AnnualRate          float64           `json:"annual_rate"`
    BaseSpread          float64           `json:"base_spread"` // spread above Country PolicyRate
    InitialRate         float64           `json:"initial_rate"`
    TermMonths          int               `json:"term_months"`
    RemainingMonths     int               `json:"remaining_months"`
    ResetCadenceTicks   int               `json:"reset_cadence_ticks,omitempty"` // 12 for ARM, 1 for credit_line
    NextResetTick       kernel.Tick       `json:"next_reset_tick,omitempty"`
    LastRefiTick        kernel.Tick       `json:"last_refi_tick,omitempty"`
    PMISpread           float64           `json:"pmi_spread,omitempty"` // +0.005 while LTV > 0.80
}
```

#### Mortgage Pricing & Underwriting Rules
- **Property Purchase Price Benchmark:**
  $$\text{MarketPrice}(\text{city}, \text{tier}) = \text{TierRent}(\text{city}, \text{tier}) \cdot 12 \cdot 18.5 \cdot \frac{\text{city.PropertyIndex}}{\max(\text{city.RentIndex}, 0.25)}$$
  *(NYC 1BR $\approx \$748\text{K}$, Austin 1BR $\approx \$392\text{K}$, Berlin 1BR $\approx €300\text{K}$, Lagos 1BR $\approx \$10.6\text{K}$.)*
- **Terms & Rate Types:**
  - **Fixed-Rate Mortgage (`15y / 20y / 30y`):** `AnnualRate = clamp(PolicyRate + FixedSpread + CreditSpread(CS) + PurposePremium + PMISpread + MacroCreditStress, 0.02, 0.48)`, where `FixedSpread` = `2.1%` (15y), `2.4%` (20y), `2.7%` (30y).
  - **Variable / ARM Mortgage (`20y / 30y`):** Initial `AnnualRate` uses `VariableSpread = 1.3%` (`~110–140 bps` cheaper upfront). Every `12` ticks (`NextResetTick`), `accounting.System` resets `AnnualRate = clamp(targetRate, prevRate - 0.02, min(prevRate + 0.02, InitialRate + 0.06))` and recomputes `Contract.Amount = AmortizedMonthlyPayment(RemainingPrincipal, AnnualRate, RemainingMonths)`.
- **Credit Score Spread Table (Shared across Mortgages & Consumer Credit):**
  - `760–850` (Super-Prime): `+0.00%`
  - `700–759` (Prime): `+0.45%`
  - `640–699` (Near-Prime): `+1.25%`
  - `580–639` (Subprime): `+2.60%`
  - `< 580`: Mortgage ineligible.
- **Down Payment & Purpose Premiums:**
  - Primary Residential: `10%` min if `CS >= 720` (adds `+0.50%` `PMISpread` auto-removed once `RemainingPrincipal / prop.CurrentValue <= 0.80`), `20%` standard.
  - Investment Residential: `25%` min down, `+0.75%` rate premium.
  - Commercial Real Estate: `30%` min down (`35%` during Credit Crisis), `+1.25%` rate premium.
- **Qualifying Monthly Income & DTI Gate:**
  $$\text{QualifyingIncome} = \text{Salary} + 0.75 \cdot \text{NetRentalIncome} + 0.50 \cdot \text{Avg12mBusinessDividends}$$
  Back-end DTI `<= 43%` (`<= 35%` during active Credit Crisis).
- **Exact Monthly Amortization (`accounting.System`):**
  On each paid contract tick:
  `interest = MulDiv(RemainingPrincipal, round(AnnualRate/12 * 100_000), 100_000)`;
  `principalPaid = min(RemainingPrincipal, max(0, payment - interest))`;
  `RemainingPrincipal -= principalPaid`; `RemainingMonths--`.
  When `RemainingPrincipal == 0`, deactivate contract, clear `LoanEntity.Alive`, and emit `modern.chron.loan_paid_off`.
- **Refinancing (`CmdRefinanceLoan`) & Prepayment (`CmdPrepayLoan`):**
  - Refinance requires `RemainingMonths >= 24`, `CS >= 600`, `MissedStreak == 0`, not bankrupt, `Tick - LastRefiTick >= 12`, and current `LTV = RemainingPrincipal / prop.CurrentValue <= 0.85` (blocks underwater refinancing during housing busts!).
  - Closing fee: `1.75%` of `RemainingPrincipal` (`Actor -> LenderID`). Allows switching `fixed <-> variable` and choosing new term (`15y / 20y / 30y`) at current `PolicyRate`.
  - Prepayment: Pays any lump sum `Amount <= RemainingPrincipal` directly to `LenderID` (zero penalty on residential loans, `1.5%` prepayment fee on commercial loans during first 36 months) and recalculates remaining term/payment cleanly.

---

### 1.4 Residential Landlord Leasing (`v0.15.0`), Maintenance & Commercial Real Estate (`v0.15.2`)

#### Property Valuation, Condition & Landlord Yield (`internal/systems/housing`)
- **Live Market Valuation:** Every tick, for every alive `KindProperty`:
  $$\text{CurrentValue} = \text{PurchasePrice} \cdot \frac{\text{city.PropertyIndex}}{\text{prop.BaselinePropertyIndex}} \cdot \text{CondMult}(\text{Condition}) \cdot (1 + \text{RenoBonus})$$
  where `CondMult = 0.70 + 0.30 * (Condition / 100)` and `RenoBonus` decays linearly over `180` months (`+11%` L1, `+20%` L2).
- **Condition Wear & Maintenance:**
  - Base monthly wear: `-0.22` (owner-occupied), `-0.35` (tenanted residential), `-0.40` (commercial).
  - Below `Condition < 50`: Rent yield drops `-15%..-35%`, monthly vacancy hazard multiplies `1.6x–2.5x`, and emergency repair events (plumbing/HVAC/roof) trigger at `AnnualToTickHazard(0.25)`.
  - `CmdRepairAsset`: Restores `Condition = 100` for `CurrentValue * ((100 - Condition)/100) * 0.06` (`Actor -> HouseholdPool`).
  - `CmdRenovateProperty`: Upgrades `RenovationLevel` (`0 -> 1`: `8%` of value, `+11%` value / `+12%` rent; `1 -> 2`: `15%` of value, `+20%` value / `+22%` rent), sets `Condition = 100`, `RenovationAgeMonths = 0`.
- **Landlord Leasing Mechanics:**
  - `CmdSetPropertyRent`: Sets `RentAskMult ∈ [0.85, 1.15]` (below market fills vacancy faster; above market increases vacancy risk by `+(RentAskMult - 1.0) * 1.4`).
  - Lease durations: `12m` residential, `24m` retail, `36m` office/warehouse. Rent locks during lease term and re-prices to `MarketRent * RentAskMult` on renewal.
  - Operating outflows paid monthly from collected rent (or owner cash if vacant): Property Tax (`0.08%–0.18%/mo` of `CurrentValue`), Building Insurance (`0.04%/mo`), and Agency Fee (`10%` of collected rent when `ManagedByAgency == true`, waiving `10 BW` self-management cost; `15 BW` for unmanaged commercial).

#### Commercial Real Estate Classes & Own-Business Rent Synergy

| Commercial Class | Price Mult (vs 1BR) | Gross Cap Rate / yr | Lease Term | Staff Capacity | Primary Macro & Tech Exposure | Compatible Business Sectors |
| :--- | :---: | :---: | :---: | :---: | :--- | :--- |
| **Retail Shop (`commercial_retail`)** | `1.8x` | `7.5%` | `24m` | `20` staff | High consumer/unemp sensitivity (`1.6x` vacancy beta) | `consumer`, `real_estate` |
| **Office Suite (`commercial_office`)** | `3.2x` | `7.0%` | `36m` | `60` staff | Finance/Tech cycles; `-8%` rent drag during `ai_automation` Boom | `tech`, `finance`, `defense`, `real_estate` |
| **Logistics Warehouse (`commercial_warehouse`)** | `4.5x` | `8.2%` | `36m` | `120` staff | Tariffs / Trade War drag; `+10%` tailwind during `clean_energy` / e-commerce | `energy`, `consumer`, `defense` |

- **Business Premises Cost (`internal/systems/business/system.go`):**
  - Every player-owned business now incurs realistic monthly premises rent transferred to `HouseholdPool`:
    $$\text{MarketPremisesRent} = \text{Base1BRRent}_{c} \cdot \left(0.35 + 0.045 \cdot \text{Headcount}\right) \cdot \text{SectorSpaceMult}$$
    (`consumer 1.15x`, `tech/finance 1.00x`, `energy/defense 0.90x`).
- **Own-Business Vertical Synergy (`CmdAssignBusinessPremises`):**
  - Player may assign an owned commercial property in the same `CityID` (matching sector affinity and `fc.Headcount <= prop.CapacityHeadcount`) to their own `KindBusiness`.
  - **Benefits:**
    1. Business premises outflow drops to **35% of market rent** (covering utilities, property tax, and insurance only — saving **65% of commercial rent** straight to EBITDA without circular tax-avoidance exploits).
    2. **Zero tenant vacancy** and **zero 10% agency fee** while occupied by the player's firm.
    3. **Productivity Synergy:** `+5%` business `Productivity` when `prop.Condition >= 75 && prop.RenovationLevel >= 1`.
  - **Risk Symmetry:** If the player's business goes insolvent or exits (`CmdExitBusiness`), `OccupiedByBusinessID` clears immediately and the property enters a `2–4` month vacancy window (authentic correlated founder-landlord risk).

---

## 2. Consumer Credit, Personal Assets Lifecycle & Cashflow Panel (`v0.15.0`–`v0.15.2`)

### 2.1 Consumer Credit, Installment Loans & Trade Unions (`v0.15.1`)

All consumer credit products execute via `LoanComponent` + `kernel.Contract`, priced off live `Country.PolicyRate`, `CreditScore`, and `MacroRegime.CreditSpreadAdd`:

| Product | Eligible Scope | Term Options | Down Payment | Min CS | Pricing Formula (APR) | Priority & Default Rule |
| :--- | :--- | :---: | :---: | :---: | :--- | :--- |
| **Auto Loan** | `transport` items (`>= $3,000` equiv) | `36m / 48m / 60m` | `10%–20%` | `540` | `PolicyRate + 3.0% + CS_Spread + MacroCredit` | `PrioritySecuredDebt`, `GraceLimit = 3`. Default repossesses vehicle (`RelOwns` removed, `Alive = false`), `-65` CS, deficiency balance -> `PriorityUnsecuredDebt`. |
| **Electronics / Appliance Installment** | `gear`, `appliance`, `utility` (`>= $300` equiv) | `6m / 12m / 24m` | `0%–10%` | `500` | `PolicyRate + 6.5% + CS_Spread + MacroCredit` (`0%` promo on `6m` if `CS >= 720` & no Credit Crisis; reverts to `+18%` on missed payment) | `PriorityUnsecuredDebt`, `GraceLimit = 2`. Default accrues arrears (`DefaultAccrueArrears`), `-45` CS, feeds Bankruptcy threshold. |
| **Personal Credit Line** | Revolving cash buffer (`CmdDrawCreditLine` / `CmdRepayCreditLine`) | Revolving (`1m` rate reset) | N/A | `560` (`640` in Crisis) | `PolicyRate + 9.5% + CS_Spread + MacroCredit` (variable monthly) | Limit = `min(4.0x MonthlyQualifyingIncome, CS_LimitCap)`. Min payment = `max(monthlyInterest + 3% balance, $25 equiv)`. `PriorityUnsecuredDebt`. Auto-frozen if `MissedStreak > 0` or bankrupt. |

#### Unified Credit Score Dynamics (`300–850`)
Evaluated quarterly in `accounting.System` + immediately on credit events:
- **Positive History:** `+2` pts/quarter per active on-time loan/lease (capped `+6/quarter`; natural ceiling `760` without `>= 24m` clean credit age, `850` with seasoned history).
- **Utilization Drag:** Personal Credit Line utilization `> 50%` applies `-2` pts/quarter (`> 80%` applies `-5` pts/quarter).
- **Hard Inquiry:** Originating any new loan or mortgage applies `-5` pts immediately.
- **Delinquencies:** Missed contract payment `-25` pts; Lease Eviction `-35` pts; Auto Repossession `-65` pts; Mortgage Foreclosure `-80` pts; Bankruptcy sets score to `350` for `36` months.

#### Trade Unions & Professional Associations (`v0.15.1`)
- Employed characters (`Age >= 18`) may enroll in a sector Trade Union or Professional Association (`Actor -> HouseholdPool` monthly dues, aligned with `ROADMAP.md` `v0.15.1` / RTM #37).
- Active membership reduces involuntary layoff hazard by **`-30%`** and grants a **`+4%`** job-interview odds boost across matching career tracks.

---

### 2.2 Expanded Everyday Catalog, Slot Exclusivity, `drivers_license` Car Gate & Age-12+ Youth Pocket-Money Shop (`v0.15.1`)

#### Structural Fixes
1. **Wire Health & Stress `ModifierStack` Effects:** `household.System` and `QueryHUD` evaluate active item modifiers on `core:stat:stress` (as ambient stress / monthly recovery offset) and `core:stat:health` (as monthly health cushion / illness-risk dampener), scaled by `ItemConditionFactor(ic.Condition)` (`1.0` at `>= 70`, `0.7` at `35–69`, `0.3` at `1–34`, `0.0` at `0`).
2. **Slot Exclusivity:** Add `Slot` (`phone`, `computer`, `transport`, `appliance`, `furniture`, `utility`, `health_plan`, `insurance`, `luxury_watch`, `youth_hobby`, `credential`) to `kernel.ItemDef` and `ItemComponent`. Purchasing a second item in an occupied slot requires `CmdTradeInItem` (except `credential`, which is permanent, and `transport`, which allows `1` primary + up to `2` extra leaseable vehicles).
3. **Age-12+ Youth Pocket-Money Shop Unlock:** Unlock the **My Stuff & Shop** sub-tab at **Age `12`** (`views.go:18` gates Jobs/Business/Markets to `18+`, while opening Youth Shop for `12–17`). Credit/installment options stay strictly locked until `18`.
4. **Youth Pocket-Money Allowance:** Ages `12–17` receive a monthly allowance (`HouseholdPool -> Actor`, `"household:allowance"`) scaled by `StartingWealthTier` (`low_income 0.5%`, `middle 1.5%`, `affluent 3.5%`, `wealthy 6.0%` of city median wage; e.g., NYC Middle = `~$102/mo`), plus teen opportunities. Never forfeits the Age-18 coming-of-age gift.
5. **`drivers_license` Car Purchase Gate (`v0.15.1`):** Purchasing or financing any `vehicle`-tagged car (`used_economy_car`, `commuter_car`, `ev_crossover`, `luxury_suv`) requires holding a valid `drivers_license` credential (introduced in `v0.10.1`, subject to cross-border exchange rules on relocation).

#### Expanded Pack Catalog (`packs/modern-2026/items.yaml`, 2026 Real USD Minor Units)

| ID | Slot | Min Age | Base Price (USD) | Upkeep / mo | Wear / mo | Financeable | Leaseable | Key Modifiers & Shock Resilience |
| :--- | :--- | :---: | ---: | ---: | :---: | :---: | :---: | :--- |
| `study_bundle` | `youth_hobby` | `12` | `$60` | `$0` | `1.2` | No | No | `+2` Edu (soft-capped) |
| `sports_gear` | `youth_hobby` | `12` | `$110` | `$0` | `2.0` | No | No | `+0.15` Health/mo, `-1.5` ambient Stress |
| `music_art_kit` | `youth_hobby` | `12` | `$220` | `$5` | `0.8` | No | No | `-2.5` ambient Stress, `+2` Rep |
| `budget_phone` | `phone` | `12` | `$220` | `$15` | `1.8` | No | No | `+2` Rep, `-15%` friend decay |
| `city_bicycle` | `transport` | `12` | `$280` | `$5` | `1.0` | No | No | `+0.20` Health/mo, `-2.0` ambient Stress, `0%` energy-shock exposure |
| `game_console` | `youth_hobby` | `12` | `$420` | `$10` | `1.0` | Inst (`18+`) | No | `-4.0` ambient Stress (`+15%` FocusRecover) |
| `used_laptop` | `computer` | `12` | `$450` | `$0` | `1.5` | Inst (`18+`) | No | `remote_ready`, `+3` Edu (starts `Condition = 70`) |
| `ergonomic_desk` | `furniture` | `16` | `$450` | `$0` | `0.4` | Inst (`18+`) | No | `-2.5` work-overload Stress |
| `kitchen_appliance_set` | `appliance` | `18` | `$600` | `$10` | `0.6` | Inst | No | `-10%` food living cost |
| `midrange_phone` | `phone` | `14` | `$650` | `$25` | `1.5` | Inst (`18+`) | No | `+4` Rep, `-25%` friend decay |
| `home_pc` | `computer` | `14` | `$900` | `$10` | `1.2` | Inst (`18+`) | No | `remote_ready`, `+5` Edu |
| `flagship_phone` | `phone` | `16` | `$1,250` | `$35` | `1.4` | Inst (`18+`) | No | `+6` Rep, `+2` Edu, `-30%` friend decay |
| `e_scooter` | `transport` | `16` | `$1,200` | `$20` | `1.3` | Inst (`18+`) | No | `-3.0` ambient Stress, low energy-shock exposure |
| `renter_home_insurance` | `insurance` | `18` | `$150` | `$45` | `0.0` | No | No | Covers `80%` asset damage/disaster/theft claims |
| `basic_health_plan` | `health_plan` | `18` | `$400` | `$85` | `0.0` | No | No | `+4` Health cushion, `-35%` medical storylet costs |
| `health_plan_plus` | `health_plan` | `18` | `$1,200` | `$350` | `0.0` | No | No | `+8` Health cushion, `-75%` medical costs (`insured`) |
| `solar_backup` | `utility` | `18` | `$1,800` | `$30` | `0.5` | Inst | No | `-5.0` Stress, shields `75%` Energy Shock utility spike (`grid_resilient`) |
| `smart_hvac_kit` | `appliance` | `18` | `$2,400` | `$25` | `0.6` | Inst | No | `-3.5` ambient Stress, `+0.15` Health/mo |
| `workstation_pro` | `computer` | `18` | `$2,800` | `$25` | `1.1` | Inst | Yes (`3.0%/mo`) | `remote_ready`, `pro_gear`, `+8` Edu, `+4` Rep |
| `used_economy_car` | `transport` | `18` | `$6,500` | `$190` | `1.2` | Auto | Yes (`2.4%/mo`) | `vehicle`, `-3.0` Stress (starts `Condition = 65`, high fuel exposure) |
| `commuter_car` | `transport` | `18` | `$16,000` | `$280` | `0.85` | Auto | Yes (`2.6%/mo`) | `vehicle`, `-4.5` Stress, high fuel exposure |
| `ev_crossover` | `transport` | `18` | `$36,000` | `$180` | `0.70` | Auto | Yes (`2.8%/mo`) | `vehicle`, `-6.0` Stress, `+4` Rep, **shields `70%` Energy Shock fuel surge** |
| `luxury_suv` | `transport` | `18` | `$72,000` | `$520` | `0.80` | Auto | Yes (`2.5%/mo`) | `vehicle`, `status`, `-6.5` Stress, `+10` Rep |
| `luxury_watch` | `luxury_watch` | `18` | `$12,000` | `$50` | `0.08` | No | Yes (`1.2%/mo`) | `status`, `+8` Rep, `liquidity = 0.80` |
| `collector_art_piece` | `luxury_watch` | `18` | `$35,000` | `$120` | `0.04` | No | No | `status`, `+14` Rep, inflation-hedged late-game sink (`liquidity = 0.82`) |
| `cyber_cert` / `exec_coaching` | `credential` | `18` | `$900` / `$4,500` | `$0` / `$150` | `0.0` | No | No | Retained from baseline (major-gated in `v0.8.0+`) |

---

### 2.3 Condition Wear, Repairs, Direct Trade-In Upgrades & Idle Asset Leasing (`v0.15.2`)

- **Resale Valuation Formula:**
  $$\text{ResaleValue} = \text{PurchasePrice} \cdot \text{NominalAdjustment} \cdot \text{Liquidity} \cdot \max\!\left(0.10,\, 0.15 + 0.85 \cdot \frac{\text{Condition}}{100}\right)$$
- **Item Repair (`CmdRepairAsset`):** Restores `Condition -> 100.0` for `CurrentReplacementPrice * ((100 - Condition)/100) * 0.35` (`Actor -> HouseholdPool`).
- **Direct Trade-In Upgrade (`CmdTradeInItem`):**
  - Atomically replaces `OldItemID` with `NewItemDefID` in the same `Slot`.
  - **Trade-In Credit:** `min(ResaleValue(oldItem) * 1.10, oldItem.PurchasePrice * 0.85)`.
  - **Loan Payoff Integration:** If `OldItemID` has an attached `LoanComponent`, `TradeInCredit` first retires `RemainingPrincipal` (`HouseholdPool -> LenderID`); negative equity (`RemainingPrincipal > TradeInCredit`) must be paid in cash or rolled into the new loan up to `105%` LTV.
  - **Net Purchase:** Remaining balance (`NewPrice - NetTradeInCredit`) is paid in cash or financed in the same two-phase transaction via Auto/Installment loan. Old modifiers are stripped and new modifiers attached atomically.
- **Idle Asset Leasing (`CmdToggleAssetLease`):**
  - Available for `Leaseable == true` items with `Condition >= 50` and no active arrears.
  - **Economics:** Pays `CurrentResaleValue * LeaseYieldMonthly * 0.80` (after `20%` platform fee) from `HouseholdPool -> Actor` (`"asset:lease_income"`).
  - **Trade-offs:** Personal stat modifiers & tags from the leased item are suspended while leased; wear accelerates `1.8x`; consumes `2 BW`; `3%/mo` damage incident hazard (`-18` Condition, `80%` offset if `renter_home_insurance` is owned).

---

### 2.4 Full Monthly Cashflow & Passive Income Breakdown Panel (`v0.15.0`)

Expose `Engine.QueryCashflow(lang string) CashflowBreakdownView` rendered as a dedicated sub-panel inside **[2] Career & Money** (and summarized on **Inspect Drawer**), normalizing all cross-currency lines into residence currency via live `FXRates`:

```go
type CashflowLine struct {
    Key         string
    Label       string
    AmountLocal kernel.Amount
    Category    string // "active_inflow", "passive_inflow", "tax", "living", "debt"
}

type CashflowBreakdownView struct {
    Currency                 kernel.ResourceID
    Symbol                   string
    // Inflows
    ActiveIncome             []CashflowLine // Salary (net of efficiency), Allowance, Welfare, Day Labor
    PassiveIncome            []CashflowLine // Net Residential Rent, Net Commercial Rent, Business Dividends, Bond Coupons, Equity Dividends (monthlyized), Leased Assets
    TotalGrossInflow         kernel.Amount
    TotalPassiveInflow       kernel.Amount
    // Outflows
    TaxAndStatutory          []CashflowLine // Income Tax, Bankruptcy Garnishment, Property Tax, Audit Provision
    HousingAndLiving         []CashflowLine // Primary Rent / HOA-Maint, Food & Lifestyle, Item Upkeep & Insurance, Premises Synergy Savings (informational)
    DebtService              []CashflowLine // Mortgage (Principal + Interest split), Auto Loans, Installments, Credit Line, Arrears
    TotalOutflow             kernel.Amount
    TotalDebtService         kernel.Amount
    // KPIs
    NetMonthlySurplus        kernel.Amount  // TotalGrossInflow - TotalOutflow
    SavingsRatePct           float64        // NetMonthlySurplus / max(TotalNetInflow, 1)
    PassiveCoveragePct       float64        // TotalPassiveInflow / max(EssentialOutflows, 1) (100%+ = Financial Independence)
    DTIPct                   float64        // TotalDebtService / max(QualifyingMonthlyIncome, 1)
    CashRunwayMonths         int            // LiquidCash / abs(NetMonthlySurplus) when negative; -1 if surplus >= 0
}
```

---

## 3. Global Macro Shocks, Inflation COLA, Realistic Markets & Playable Survival (`v0.16.0`–`v0.16.1`)

### 3.1 Synchronized Global Macro Shocks & Housing Cycles (`v0.16.0`)

Persist global and country macro shock state on a canonical `KindPool` entity (`modern:pool:macro_regime`) holding **`MacroRegimeComponent` (`modern:macro_regime`)**, evaluated first in `PhaseWorldMacro` before `macro.System` and `simlod.System`:

```go
type ActiveMacroShock struct {
    ID               string            `json:"id"`
    Kind             string            `json:"kind"` // "energy_shock", "credit_crisis", "trade_war", "sovereign_haircut", "housing_boom", "housing_bust"
    Severity         float64           `json:"severity"` // 0.5..1.5
    StartTick        kernel.Tick       `json:"start_tick"`
    EndTick          kernel.Tick       `json:"end_tick"`
    OriginCountryID  kernel.EntityID   `json:"origin_country_id,omitempty"`
    AffectedCountries []kernel.EntityID `json:"affected_countries,omitempty"` // empty = global
}

type MacroRegimeComponent struct {
    ActiveShocks     []ActiveMacroShock `json:"active_shocks,omitempty"`
    LastGlobalTick   kernel.Tick        `json:"last_global_tick"`
    CreditSpreadAdd  float64            `json:"credit_spread_add"`  // 0.00..0.055
    HousingHeatByCty map[kernel.EntityID]float64 `json:"housing_heat_by_cty,omitempty"` // -1.0..+1.0 (sorted serialization)
}
```

#### 5 Synchronized Macro Shock Archetypes

| Shock Kind | Trigger Mechanism & Frequency | Duration | Macro & Sector Propagation | Direct Player Impact & Mitigation |
| :--- | :--- | :---: | :--- | :--- |
| **1. Energy & Commodity Shock** | Global Poisson (`~3.0%/yr` when no global shock active for `>= 36m`) | `12–24m` | Importers (`DEU`, `JPN`, `TUR`, `SGP`): CPI `+4.0%`, GDP `-2.0%`, utility/fuel living `+12%`. Exporters (`NGA`, `USA` energy): Energy equities `+20%..+35%`, Energy firm revenue `+15%`. | Gas car upkeep `+35%`; groceries/heating surge. **Mitigation:** `ev_crossover`, `solar_backup`, `city_bicycle`, Energy sector equities. |
| **2. Global Financial / Credit Crisis** | Global Poisson (`~2.2%/yr`, `+1.5x` hazard if `>= 2` major countries have `HousingHeat > 0.65`) | `18–30m` | Synchronized GDP `-3.5%..-5.5%`, Unemp `+3.0%..+5.5%`, equities `-25%..-45%` (`finance` beta `1.5x`), `CreditSpreadAdd = +3.5%`, DTI cap `-8%`, AI firm distress & layoffs `2x`. Central Banks cut rates toward `0%`. | Credit lines frozen if `CS < 640`; high layoff risk; cash & prime 10Y Treasury bonds rally (`+10%..+15%` duration gain!). |
| **3. Trade War / Tariff Escalation** | Bilateral/Global (`~3.5%/yr` or `CoalitionPopulist`/`StateCap` election trigger) | `18–36m` | Spawns/intensifies `RelTariffs` (`0.20–0.35`) on `RelationGraph`. Imported-goods CPI `+2.0%`, trade GDP `-1.5%`, electronics/auto shop prices `+18%`, `consumer`/`commercial_warehouse` occupancy dips; `defense` sector `+12%`. | Durables & cars get pricier; export-oriented businesses tighten margins. **Mitigation:** Buy/repair existing gear, domestic services, `defense` equities. |
| **4. Sovereign Debt Crisis & Haircut** | Endogenous per country when `Stability < 45 && Inflation > 0.22` for `>= 6` ticks (or contagion from Credit Crisis) | `12–18m` | **Haircut `20%–45%`** permanently written off `BondHoldingComponent.Principal` for that issuer; `12m` coupon moratorium (`MoratoriumUntilTick`); FX devaluation `+18%..+30%`; `CapitalControlRate` jumps to `15%–25%`. | Eliminates risk-free high-yield EM bond carry (`TUR`/`NGA`). **Mitigation:** Diversify across reserve-currency bonds (`USA`/`DEU`/`SGP`) and real assets. |
| **5. Housing Boom / Bust Cycle** | Endogenous per country via `HousingHeat`: builds when `PolicyRate - CPI < 0.0` & `GDP > PotentialGDP`; flips to **Bust** when `HousingHeat > 0.65` and real rates jump `> +3.0%` or Credit Crisis strikes | Boom `24–48m`; Bust `18–24m` | **Boom:** `PropertyIndex` grows `+9%..+15%/yr` above CPI. **Bust:** `PropertyIndex` drops `-18%..-35%`, rental vacancy `+5%`, ARM resets squeeze leveraged owners. | Underwater mortgages block refinancing (`LTV > 85%`); cash-rich investors acquire discounted properties & commercial suites at cycle troughs. |

```mermaid
flowchart TD
    MRegime["MacroRegime (PhaseWorldMacro)"] --> Macro["macro.System (GDP, CPI, Unemp, FX)"]
    MRegime --> SimLOD["simlod.System (180+ Cohort Contagion)"]
    Macro --> Policy["policy.System (Inertial Taylor Rule)"]
    Policy --> Markets["markets.System (Factor Vol + Property/Rent Cycles)"]
    Policy --> Accounting["accounting.System (ARM Resets, Bond PV/Maturity, Haircuts)"]
    Macro --> Career["career.System (Annual 55-80% Partial COLA)"]
    Macro --> Household["household.System (Energy/Tariff CoL, Welfare, Survival)"]
```

---

### 3.2 Partial Employer Inflation COLA (`55–80%`) & Raise Negotiation (`v0.16.0`)

- **CareerComponent Additions:**
  - `LastCOLACPIIndex float64` (initialized to employer country `cc.CPIIndex` at hire, rung promotion, or COLA adjustment).
  - `LastCOLANegotiateTick kernel.Tick` (`12m` cooldown).
- **Automatic Annual Partial COLA (`career.System`, at `TenureMonths > 0 && TenureMonths % 12 == 0`):**
  1. Compute trailing inflation ratio `infRatio = (empCC.CPIIndex / car.LastCOLACPIIndex) - 1.0` (adjusted for currency redenomination epoch).
  2. If `infRatio >= 0.02`:
     $$\text{PassThrough} = \text{clamp}\!\left(0.62 + 0.12 \cdot \mathbb{I}[\text{unemp} < \text{NaturalUnemp}] + 0.06 \cdot \frac{\text{Performance}-50}{50} - 0.25 \cdot \mathbb{I}[\text{FirmDistress} > 0],\; 0.35,\; 0.80\right)$$
     *(Healthy firms in normal/tight markets land squarely in **`55%–80%`**; distressed employers drop to `35%–50%`.)*
  3. Scale both `MonthlySalary` and `BaseMonthlySalary` by `(1 + infRatio * PassThrough)` and update `car.LastCOLACPIIndex = empCC.CPIIndex` (wait: store partial anchor `car.LastCOLACPIIndex *= (1 + infRatio * PassThrough)` so the uncompensated real-wage erosion gap remains measurable for `CmdNegotiateCOLARaise`!).
  4. Record chronicle `modern.chron.cola_adjustment` with nominal `%` vs CPI `%`.
- **Player Action — `CmdNegotiateCOLARaise` (`12m` cooldown):**
  - Available whenever employed (`TenureMonths >= 6`) and real wage gap `(empCC.CPIIndex / car.LastCOLACPIIndex) - 1.0 >= 0.03` (or `Performance >= 68`).
  - Transparent `OddsBreakdownDTO` (`Base 0.42`, factors: `Performance`, `Charisma`, `Reputation`, labor tightness `NaturalUnemp - unemp`, `Education`, `-0.25` if firm distressed, `-0.15` during Credit Crisis).
  - **Success:** Closes `90%–100%` of accumulated real-wage gap (up to `+25%` single raise cap), resets `LastCOLACPIIndex = empCC.CPIIndex`, `+3` Stress.
  - **Failure:** No raise, `+6` Stress, `-4` Performance if `FirmDistress > 0`.

---

### 3.3 Duration-Priced Sovereign Bonds & Realistic Equity Volatility (`v0.16.0`)

#### Sovereign Bonds (`BondHoldingComponent` v2)
- **Selectable Tenors on `CmdBuyBond`:** `12m` (1Y T-Bill), `60m` (5Y Note), `120m` (10Y Bond).
- **Issuance Yield (`CouponRate`):**
  $$c = \text{clamp}\!\left(\text{PolicyRate} + \text{TermPrem}(T) + \text{SovSpread}(\text{Stability}, \text{Inflation}),\; 0.0025,\; 0.48\right)$$
  where `TermPrem` = `0.00%` (1Y), `+0.35%` (5Y), `+0.75%` (10Y); `SovSpread` = `max(0, (70 - Stability) * 0.0018) + max(0, (Inflation - 0.08) * 0.15)`.
- **Exact Discrete Present Value on Secondary Sale (`CmdSellBond`) & `NetWorthUSD`:**
  Given remaining months $n = \max(0, \text{MaturityTick} - \text{Tick})$, live market monthly yield $r = y_{\text{now}} / 12$, face principal $F$, and monthly coupon $C = F \cdot (c / 12)$:
  $$P_{\text{mkt}} = \begin{cases} C \cdot n + F, & r \le 10^{-9} \\ C \cdot \dfrac{1 - (1+r)^{-n}}{r} + F \cdot (1+r)^{-n}, & r > 10^{-9} \end{cases}$$
  Clamped to `[0.25 * F, 1.45 * F]` (and discounted an extra `25%` during an active `MoratoriumUntilTick`).
- **Auto-Maturity (`accounting.System`):** When `Tick >= MaturityTick` and `Tick >= MoratoriumUntilTick`, transfers full `Principal` from `TreasuryID -> Owner`, marks bond inactive, and logs `modern.chron.bond_matured`.
- **Realized Capital Gains / Losses:** Selling above purchase basis withholds `CapGainsTaxRate` on gain; selling below basis realizes clean duration loss.

#### Realistic Equity Volatility (`markets.System`)
- Persist `SectorDef.Volatility` (`0.022–0.045/mo`) onto `MarketComponent.Volatility` during bootstrap (and upcast existing markets from pack bundle).
- **Two-Factor Monthly Return Model:**
  1. Draw one global systematic shock $Z_{\text{global},t} \sim \mathcal{N}(0, 1)$ and one per-country shock $Z_{c,t} \sim \mathcal{N}(0, 1)$ per tick using `SplitRNG`, plus sector-specific noise $Z_{c,s,t} \sim \mathcal{N}(0, 1)$.
  2. Effective volatility: $\sigma_{\text{eff}} = \text{mc.Volatility} \cdot (1.0 + 0.75 \cdot \mathbb{I}[\text{CreditCrisis}] + 0.35 \cdot \mathbb{I}[\text{EnergyShock}])$.
  3. Combined stochastic term ($\rho_g = 0.45$, $\rho_c = 0.45$, $\rho_{\text{idio}} = \sqrt{1 - 0.45^2 - 0.45^2} \approx 0.771$):
     $$\epsilon_{c,s,t} = \sigma_{\text{eff}} \cdot \left(0.45\, Z_{\text{global},t} + 0.45\, Z_{c,t} + 0.771\, Z_{c,s,t}\right)$$
  4. Total monthly return:
     $$r_{c,s,t} = \text{clamp}\!\left(\frac{\text{gdp} \cdot \beta_s + \text{cpi} \cdot \gamma_s}{12} - \theta_s \Delta i_{c,t} + \text{ShockDrift}_{c,s,t} + \epsilon_{c,s,t},\; -0.28,\; +0.25\right)$$
  - Produces realistic **`~14%–21%/yr`** annualized equity volatility in calm periods and authentic **`-30%..-45%`** drawdowns during synchronized Credit Crises.
  - **Dynamic Dividends:** Annually re-anchors `QuarterlyDividend` to `Price * DividendYieldBase / 4`, cut by `-40%` while `gdp < 0` or Credit Crisis is active.

---

### 3.4 Total-Net-Worth Compliance Audits & Wealth Sinks (`v0.16.1`)

Replace all cash-only checks in `household/system.go`, `legal/system.go`, and `events/system.go` with **`modern.EstimateTotalNetWorthUSD(ws, reg, actorID)`**:
$$\text{TotalNW}_{\text{USD}} = \text{Cash}_{\text{USD}} + \text{Offshore}_{\text{USD}} + \text{Equities}_{\text{USD}} + \text{Bonds}_{\text{MtM,USD}} + \text{Properties}_{\text{USD}} + \text{BusinessEquity}_{\text{USD}} + \text{Items}_{\text{Resale,USD}} - \sum \text{Loans}_{\text{Principal,USD}} - \sum \text{Arrears}_{\text{USD}}$$

| Total Net Worth Bracket (2026 Real USD) | Annual Audit Hazard (`AnnualToTickHazard`) | Audit Fee (`%` of Total NW) | Monthly `ComplianceRisk` Drift (`legal.System`) |
| :--- | :---: | :---: | :---: |
| `< $2M` (and offshore `< $50K`) | `0.0%` | `0.00%` | `-0.85/mo` decay |
| `$2M – $5M` | `3.0%/yr` | `0.15%` | `+0.25/mo` |
| `$5M – $20M` | `7.0%/yr` | `0.25%` | `+0.50/mo` |
| `$20M+` | `12.0%/yr` | `0.35%` | `+0.85/mo` (`+1.2..+4.0` if offshore `>= $50K`) |

*Enforcement fine in `legal.System` scales off `TotalNW` (`1.5%` domestic NW + `12%` offshore, capped `30%` liquid + offshore, min `$15K`), preventing asset-rich players from dodging compliance by holding `$0` cash.*

---

### 3.5 Playable Bankruptcy, Welfare Safety Net & Survival / Homelessness Arc (`v0.16.1`)

Calibrated strictly to the locked user rule: **"realistic consequences, slightly softened with a stronger post-crisis adaptation damper and non-instant-death guardrails."**

#### Failure & Recovery State Machine

```mermaid
stateDiagram-v2
    [*] --> Housed: Parents / Roommates / Solo Rent / Owned
    Housed --> Downgraded: Cash Shortfall (Auto-step Luxury->Frugal)
    Downgraded --> Arrears: Missed Rent (1m) or Loan (1-2m)
    Arrears --> Bankrupt: Involuntary Trigger OR CmdFileBankruptcy
    Arrears --> Evicted: Rent MissedStreak>=2 OR Primary Foreclosure
    Bankrupt --> Housed: Keep Exempt Home/Lease (36m Restructure, CS 350)
    Bankrupt --> Evicted: Cannot Cover Next Rent/Deposit
    Evicted --> HomelessCouch: Local Friend/Parent Strength>=55
    Evicted --> HomelessShelter: Public/Charity Shelter (Always Open)
    HomelessCouch --> HomelessShelter: Host Strength Drops <35
    HomelessShelter --> HomelessStreet: Reject Shelter / Crisis Overcapacity
    HomelessStreet --> HomelessShelter: Seek Shelter / Rescue Storylet
    HomelessCouch --> Housed: CmdChangeHousing (Deposit Saved / Voucher)
    HomelessShelter --> Housed: CmdChangeHousing (Day Labor + Welfare -> Roommates)
    HomelessStreet --> Housed: Shelter -> Day Labor -> Roommates
```

#### 1. Auto-Downgrade Cascade (Eliminates Free-Luxury Exploit)
In `household.System.payMonthlyUpkeep`:
- If `Actor` cannot cover `LivingCost(LifestyleTier)`, step `pc.LifestyleTier` down (`Luxury -> Comfortable -> Modest -> Frugal`) until affordable and emit chronicle `modern.chron.lifestyle_downgraded`.
- If still unable to cover `Frugal` living cost (and not receiving free Shelter meals), charge remaining liquid balance down to `0`, add `+4.0` Stress and `-0.8` Health wear (tapered by non-instant-death guardrail).

#### 2. Deep Playable Bankruptcy (`CmdFileBankruptcy` & Involuntary Insolvency)
- **Involuntary Trigger:** Liquid cash `== 0` AND (`totalArrears >= 3x scaledMedianWage` OR `>= 2` defaulted contracts OR unsecured debt service `> 85%` of income for `3` consecutive ticks).
- **Voluntary Trigger (`CmdFileBankruptcy`):** Available anytime `totalDebtPrincipal > 12x monthlyIncome` or `totalArrears >= 2x monthlyIncome` (`Tick >= BankruptUntilTick`).
- **Asset Liquidation & Exemptions (SFC-Exact):**
  - Liquidates non-exempt assets (`Equities`, `Bonds`, `Investment/Commercial Properties`, `Luxury` items, extra vehicles) through `CapitalMarketsPool` / `HouseholdPool` to pay down active creditors.
  - **Protected Exemptions:** Retains `1` basic `phone`/`computer`, `1` modest vehicle (equity `<= 1.5x` median wage), basic appliances, and primary home equity up to country homestead floor (`24x` local median wage) if current on mortgage; underwater/defaulted primary homes surrender cleanly with zero residual deficiency trap.
- **Discharge & 36-Month Restructuring:**
  - Cancels all unsecured loans, credit lines, installment arrears, and recourse deficiencies; sets `CreditScore = 350`, `BankruptUntilTick = Tick + 36`, `MortgageLockUntilTick = Tick + 36`.
  - Wage garnishment (`career.System`): `20%` of net salary **only above a subsistence exempt floor (`0.55x` city median wage)** so low-wage recovery stays playable.

#### 3. Country-Differentiated Welfare Safety Net (`CountryComponent.WelfareTier`)
All transfers flow strictly `Country.TreasuryID -> Actor` (`"welfare:unemployment"`, `"welfare:basic_aid"`):

| Welfare Tier | Countries (`modern-2026` & SimLOD) | Unemployment Insurance (on involuntary layoff) | Means-Tested Basic / Housing Aid (Liquid `< 1x` Median Wage) |
| :--- | :--- | :--- | :--- |
| **`strong`** | `DEU`, Nordics, Western Europe | `60%` prior salary for `12m` (cap `1.2x` median wage) | `0.42x` city median wage/mo + Roommates/Studio housing voucher |
| **`moderate`** | `USA`, `JPN`, `SGP`, UK, Canada, Aus | `45%` prior salary for `6m` (cap `0.9x` median wage) | `0.20x` city median wage/mo + free Shelter/food aid (`SGP`: public flat voucher) |
| **`minimal`** | `TUR`, `NGA`, Low-Income Developing | `25%` prior salary for `3m` (formal sector only) | `0.06x` emergency food aid; relies primarily on **Family Shelter** & **Day Labor** |

#### 4. Playable 3-Tier Homelessness & Guaranteed Recovery Commands

| Homeless Tier | Rent | Food Cost | Ambient Stress / Health / Rep | Job Hiring Penalty | Key Recovery Levers |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **`homeless_couch`** (Family/Friend) | `$0` | `0.55x` Frugal | `+3.5` Stress, `-0.3 Health/mo`, `0 Rep`, Host `-6 Strength/mo` | `0%` (valid address) | Best short-term bridge (3–5m); preserves interview odds while saving Roommates deposit. |
| **`homeless_shelter`** (Public/Charity) | `$0` | `$0` (meals included) | `+5.5` Stress, `-0.7 Health/mo`, `-1.0 Rep/mo` | `-10%` hiring odds | Always accessible (zero soft-lock); unlocks Social Worker housing-voucher & job-placement leads. |
| **`homeless_street`** (Unsheltered) | `$0` | `$0` (soup kitchen) | `+9.0` Stress, `-1.8 Health/mo` (tapered `<= 20`), `-2.0 Rep/mo` | `-25%` hiring odds | Emergency Outreach storylet fires when `Health <= 20` offering free immediate Shelter + clinic transfer. |

- **Guaranteed Zero-Soft-Lock Survival Commands:**
  - `CmdDayLabor`: Always available (`Age >= 18`, not incarcerated), `0` cash/credit required, `15 BW`, `+5` Stress, pays `0.42x` city median wage/mo (`HouseholdPool -> Actor`, `"survival:day_labor"`). Accumulates Roommates deposit (`0.5m` + `1m` rent) in `2–3` months even in `minimal` welfare countries.
  - `CmdApplyWelfare`: Enrolls in eligible UI / Basic Aid / Housing Voucher (free, deterministic `Plan`).
  - `CmdRequestFamilyShelter`: Moves back to `HousingParents` (if living local parent `Strength >= 45`) or `HousingHomelessCouch` (friend/relative `Strength >= 55`).
  - **Exit Milestone:** Moving from any homeless tier back to `Roommates` or higher clears all homelessness penalties and awards earned trait `resilient_survivor` (`-10%` stress gain, `+3` Willpower resilience).

#### 5. Post-Crisis Adaptation Damper (`PersonComponent.CrisisAdaptation`)
- **Accumulation:** Eviction `+0.45`, Foreclosure `+0.50`, Bankruptcy `+0.60`, Entering Homelessness `+0.55`, Macro-Crisis Layoff `+0.35`, Sovereign Haircut `+0.30` (clamped `[0.0, 1.0]`).
- **Decay:** `-0.04/mo` while housed and out of arrears (`~25` months from peak back to `0.0`).
- **Active Softening Multipliers while `CrisisAdaptation > 0`:**
  1. Negative stochastic hazard multiplier (illness, secondary layoff, sudden repair breakdown, punitive storylets): `1.0 - 0.65 * CrisisAdaptation` (floor `0.35x`).
  2. Recovery opportunity & social-aid lead multiplier (housing voucher, sympathetic landlord waiving deposit, community job referral): `1.0 + 1.20 * CrisisAdaptation` (up to `2.20x`).
  3. **Non-Instant-Death Guardrail:** Exposure/poverty health wear halves below `Health <= 25` and cannot reduce `Health` below `12` without first firing a free rescue/clinic/shelter interrupt storylet.

---

## 4. Two-Phase Command & Verification Contract

### 4.1 New / Extended Two-Phase Commands (`internal/sim/`)

| Command | File | Key `Plan()` Validations (Zero RNG) | Deterministic `Execute()` Mutations |
| :--- | :--- | :--- | :--- |
| `change_housing` | `commands_housing.go` | Age `>= 18`, parent/credit/deposit checks, lease-break penalty preview | Updates `HousingMode`/`Tier`, deposit transfer, creates/replaces `rent` contract |
| `buy_property` | `commands_housing.go` | Cash or Fixed/Variable mortgage underwriting (CS, down %, DTI `<= 43%`, crisis cap) | Transfers down payment, spawns `KindProperty` + `KindLoan` + `mortgage` contract |
| `sell_property` | `commands_housing.go` | Ownership, no active `OccupancyLockUntil` bypass, computes payoff + CGT | Pays off attached `LoanComponent`, credits net proceeds, withholds CGT |
| `refinance_loan` | `commands_credit.go` | `RemainingMonths >= 24`, `CS >= 600`, `LTV <= 85%`, `12m` cooldown, closing fee | Pays `1.75%` fee, updates `LoanComponent` rate/type/term & `Contract.Amount` |
| `prepay_loan` | `commands_credit.go` | `0 < Amount <= RemainingPrincipal`, cash/AutoFX check | Reduces `RemainingPrincipal`, recomputes schedule or closes paid-off loan |
| `set_property_rent` | `commands_housing.go` | Ownership, `RentAskMult ∈ [0.85, 1.15]` | Updates landlord ask multiplier for next lease renewal/vacancy fill |
| `renovate_property` | `commands_housing.go` | Ownership, `RenovationLevel < 2`, cash check | Pays `8%`/`15%` value, increments `RenovationLevel`, sets `Condition = 100` |
| `assign_business_premises` | `commands_housing.go` | Owns commercial property & business in same city, sector affinity & `Headcount <= Capacity` | Links `PremisesPropertyID` <-> `OccupiedByBusinessID`, cancels external tenant |
| `buy_item` (extended) | `commands_modern.go` | `Age >= def.MinAge`, slot vacancy check, optional `FinanceTermMonths` (`Age >= 18`, CS & DTI) | Cash or financed purchase (`KindLoan` + `auto`/`installment` contract) |
| `trade_in_item` | `commands_assets.go` | Owns old item in matching `Slot`, calculates `1.10x` trade-in credit & any loan payoff | Atomically retires old item/loan/modifiers and grants upgraded item (+ optional new loan) |
| `repair_asset` | `commands_assets.go` | Owns item or property with `Condition < 98`, cash check | Transfers repair cost, restores `Condition = 100` |
| `toggle_asset_lease` | `commands_assets.go` | `Leaseable`, `Condition >= 50`, no arrears | Toggles `LeasedOut`, suspends/restores personal modifiers |
| `draw_credit_line` / `repay_credit_line` | `commands_credit.go` | `CS >= 560` (`640` crisis), within `CreditLimit`, DTI `<= 40%`, not frozen | Transfers draw/repayment, updates `LoanComponent` + revolving min-payment contract |
| `negotiate_cola_raise` | `commands_modern.go` | Employed `>= 6m`, `12m` cooldown, real gap `>= 3%` or `Perf >= 68` | Computes `OddsBreakdownDTO`; on success scales salary/base & resets `LastCOLACPIIndex` |
| `file_bankruptcy` | `commands_survival.go` | `Age >= 18`, insolvency criteria, not already bankrupt | Runs asset liquidation/exemptions, discharges unsecured debt, sets 36m restructure + `CrisisAdaptation` |
| `apply_welfare` / `day_labor` / `request_family_shelter` | `commands_survival.go` | Eligibility checks (layoff/destitution/host strength) | Enrolls welfare transfer / pays day-labor income / moves into parent or couch shelter |

### 4.2 Testing, Conservation & Monte Carlo Verification Gates

1. **Bit-Exact Determinism & Reload Parity:** `TestDeterminism -count=5` across 100-year runs with active macro shocks, ARM resets, sovereign haircuts, and homelessness transitions; `v1 -> v2` snapshot upcast round-trip tests.
2. **SFC Conservation & Net-Worth Integrity:**
   - Every command (`buy_property`, `trade_in_item`, `file_bankruptcy`, `day_labor`, `apply_welfare`) and every shock (sovereign haircut, repo, foreclosure, eviction) passes `Ledger.VerifyConservation()`.
   - Unit test verifying `NetWorthUSD` changes by `0` (minus closing/spread fees) on mortgage origination, auto loan purchase, and bond purchase.
3. **Exploit Regression Guards:**
   - High-yield `TUR`/`NGA` sovereign bond carry loses money under rate spikes and sovereign haircuts (duration PV & haircut tests).
   - Unpaid `Luxury` auto-downgrades on tick 1; homelessness never soft-locks (`DayLabor -> Roommates` recovery verified in `<= 4` ticks in `USA`, `DEU`, `TUR`, `NGA`).
   - Total-NW audits trigger on `$3M` equity/property holders with `$0` liquid cash.
4. **Monte Carlo KPI Envelopes (`tools/balance -mc -seeds 200`):**
   - All 7 archetypes stay within the locked KPI envelopes in `docs/design/BALANCE_METHODOLOGY_RESEARCH.md` (Section 3.1): Balanced `p50` Age-45 NW `$240K`, Age-65 `$650K`; Hedonist bankruptcy `25–45%` with `>= 85%` successful re-housing within `18` months of homelessness; Adversarial Exploit Bot `p90` NW `< $150M`.
   - Per-package coverage gates (`internal/systems/housing >= 85%`, all modified systems `>= 85%`, `internal/sim >= 85%`, `internal/tui >= 75%`) + `make shots` visual inspection of the Cashflow Panel, Housing/Credit modals, and Youth Shop.

---

## 5. Design Alignment Questions (Select One Option per Question)

1. **Housing vs. Consumption Lifestyle Decoupling**
   - **A)** Fully decouple **Housing Arrangement** (`Parents / Roommates / Studio / 1BR / Family / Penthouse / Owned`) from **Consumption Lifestyle** (`Frugal / Modest / Comfortable / Luxury`) as two independent selectors on the Budget & Housing panel *(Recommended — resolves NYC entry-level affordability and prevents cheap-home Luxury exploits)*.
   - **B)** Keep a single combined tier selector (`Frugal..Luxury`) and only add `Parents` / `Roommates` as a sub-toggle under `Frugal`/`Modest`.
   - **C)** Decouple internally for simulation math, but expose presets (`Student Budget`, `City Solo`, `Family Comfort`, `Executive`) in the TUI with an `[Advanced]` toggle.

2. **Mortgage Refinancing & Equity Extraction Scope**
   - **A)** **Rate-and-Term Refinancing only** (switch `Fixed <-> Variable`, lower rate, or change `15y/20y/30y` term; no cash-out) *(Recommended — clean, predictable, zero infinite-leverage exploit surface)*.
   - **B)** **Rate-and-Term + Capped Cash-Out Refinancing** (extract equity up to `75%` LTV to fund businesses or additional rentals, subject to DTI & `+0.5%` rate premium).
   - **C)** **Fixed-Rate Mortgages only** (skip ARM variable-rate resets in `v0.14.0` and keep refinancing strictly Fixed-to-Fixed).

3. **Own-Business Commercial Real Estate Synergy Model**
   - **A)** **Direct Facility Cost Reduction (`35%` of market commercial rent)** paid to `HouseholdPool` + zero vacancy + `+5%` renovated productivity *(Recommended — transparent P&L boost with zero circular tax-loophole risk)*.
   - **B)** **Formal Internal Rent Lease** (player business pays full market rent as a tax-deductible corporate expense directly to the player's personal account as taxable rental income — adds corporate-vs-personal tax arbitrage).
   - **C)** **Passive Margin Bonus Only** (keep business premises rent abstracted; owning matching commercial real estate grants a flat `+8%` business EBITDA boost).

4. **Global Macro Shock Cadence & Launch Control**
   - **A)** **Historical Cadence (~3–4 synchronized crises per 80-year lifetime, min `36m` gap)** scaled automatically by the existing Wave Storyteller setting (`Calm / Balanced Wave / Intense`) *(Recommended)*.
   - **B)** **Historical Cadence + Dedicated Toggle** in Launch Settings (`Macro Volatility: Calm / Realistic / Turbulent`) independent of narrative Storyteller pacing.
   - **C)** **Higher-Drama Economic Cycles (~6–8 crises per lifetime, `24m` min gap)** so players frequently trade recessions, bond rallies, and housing busts within a single career.

---

## Sources

- Worldline Codebase & Balance Contract: `docs/design/BALANCE_METHODOLOGY_RESEARCH.md`, `docs/design/BALANCE_CURVES_AND_CEILINGS.md`, `docs/architecture/ROADMAP.md`, `docs/engineering/PROBABILITY_CALIBRATION.md`.
- Federal Reserve Economic Data (FRED — Delinquency Rates on Residential Real Estate, Consumer & Credit Card Loans): https://fred.stlouisfed.org/series/DRALACBN
- U.S. Census Bureau Housing Vacancies and Homeownership (HVS): https://www.census.gov/housing/hvs/index.html
- IRS Statistics of Income Data Book (Audit Coverage by Total Positive Income Bracket): https://www.irs.gov/statistics/soi-tax-stats-irs-data-book
- OECD Social Benefit Recipients & Net Replacement Rates in Unemployment: https://www.oecd.org/social/benefits-and-wages/
- Sylvester, Tynan (GDC 2017). *"Contrarian, Ridiculous, and Impossible Game Design Methods"* (Post-crisis adaptation factor & total-wealth scaling): https://www.youtube.com/watch?v=VdqhHKjepiE
