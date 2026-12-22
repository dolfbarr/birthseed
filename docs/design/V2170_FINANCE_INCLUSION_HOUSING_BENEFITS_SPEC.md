# Birthseed `v2.18.0` Specification: Financial Inclusion, Expanded Markets, Historical Return Curves, Rural Self-Build, Housing Privatization & Named Benefits

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave I = `v2.18.0`)  
**Target Release:** `v2.18.0` (Wave I)  
**Predecessor:** [`V2160_EDUCATION_CAREERS_MILITARY_SPEC.md`](./V2160_EDUCATION_CAREERS_MILITARY_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), two-phase `Plan == Execute` commands, `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, `ArchOptimizerBot` balance lock, and full TUI + WebUI/Electron parity.

---

## 1. Financial Inclusion: Unbanked & Mobile-Money Gating (`H1`)

Upgrades `CountryComponent.AccountOwnershipRate` (World Bank Global Findex, already hydrated for all 186 countries) from a passive underwriting penalty into a real personal-finance progression loop:
- **Schema (`packs/modern-2026/world_earth.yaml`, `internal/domain/modern/components.go`)**:
  - Add `MobileMoneyRate` (World Bank Findex) & regional rail tag (`mpesa`, `pix`, `upi`, `gcash`, `wave`, `alipay_wechat`, `standard`) per country.
  - Add `BankingTier string` (`""`/`"formal_bank"` default for pre-`v2.18.0` saves, or `"unbanked"` | `"mobile_money"` | `"formal_bank"` for new runs) on `PersonComponent`, seeded deterministically at adulthood/bootstrap from country `AccountOwnershipRate`, `MobileMoneyRate`, urban/rural tier, and household wealth class.
- **Hard Mechanical Gates & Onboarding Commands**:
  - **`unbanked`**: Blocks formal brokerage (`buy_asset`, `buy_bond`), fixed deposits (`open_cd`), HYSA interest accrual, formal mortgages, and bank credit lines; incurs higher informal remittance fees and cash-erosion/theft exposure.
  - **`mobile_money`** (`CmdOpenMobileWallet`): Low-friction phone-based rail unlocking low-fee domestic transfers, mobile remittances, and capped micro-savings without a full bank branch; still requires `formal_bank` KYC for equities, sovereign bonds, and mortgages.
  - **`formal_bank`** (`CmdOpenBankAccount` or auto-onboarded on formal payroll): Requires valid legal ID / registered birth (`v2.15.0` `BirthRegistered == true`, creating a direct systemic bridge with unregistered births!) and unlocks full banking, HYSA, brokerage, and credit.

---

## 2. Markets, Cashflow Views, Historical Return Curves & Hyperinflation Hedges (`H2`)

- **Multi-Decade Historical Trajectories (`1960`/`1980`/`2000`)** *(note: `birth_era_v290.go:103-110` `"core:stat:*"` bugfix already promoted upfront to `v2.11.0` Foundation)*:
  - **Era-Accurate Historical Macro/Return Regimes (`1960`/`1980`/`2000`)**: Add decade-anchored historical drift/volatility overlays (1970s oil/stagflation, 1980–82 Volcker disinflation, 1990s bull/EM crises, 2000–02 dot-com, 2008–09 GFC, 2020–23 inflation wave) blending cleanly into stochastic macro past 2026.
- **Monthly / Annual Cashflow Toggle & PPP Real-Power Display**:
  - Extend `CashflowBreakdownView` (`internal/sim/queries_cashflow.go`), `query.cashflow`, TUI `cashflow_view.go`, and WebUI `render_money.js` with a **Monthly / Annual (`×12` & YTD realized)** toggle and an optional **PPP International-Dollar (`Int$`)** display mode alongside nominal spot FX.
- **Missing Investment & Hedging Instruments (100% SFC-Conserved)**:
  1. **Liquid Savings Account / HYSA (`CompSavings` / `deposit_savings` / `withdraw_savings`)**: Instant-liquidity interest-bearing cash account tracking `max(0, PolicyRate - spread)` monthly (blocked while `unbanked`).
  2. **Balanced (`60/40`) & Target-Date Glidepath Funds**: Dedicated investable funds auto-rebalancing equity/bond mix (fixing the misnamed `"2. Balanced Local Index Fund"` TUI label in `items_view.go:812`).
  3. **Per-Country Broad Domestic Index ETFs**: Seed country-specific broad equity ETFs for major/active economies (`DAX`, `NKY`, `FTSE`, `NIFTY`, `BVSP`, `KOSPI`, `CAC`, `TSX`, `ASX`, `MOEX`, `SSE`, etc.) beyond `US500` and regional baskets.
  4. **REITs (`AssetClassREIT`)**: Investable real-estate investment trust asset class coupled to regional property/rent indices & policy rates with high mandatory dividend distribution (`70–90%` payout).
  5. **Individual Publicly Listed Blue-Chip / MNC Stocks**: Pre-seed tradable individual company equities derived from `mncs.yaml` & national bellwethers (`AssetClassCompanyStock`) for real stock-picking (idiosyncratic earnings/scandal/disruption volatility alongside sector beta).
  6. **Inflation-Linked Sovereign Bonds (`TIPS` / Linkers)**: Principal-indexed sovereign bonds protecting real purchasing power during high-inflation regimes.
  7. **Retail FX Cash Accounts (`CmdSwapRetailFX` — `USD`/`EUR` Dollarization)**: Allows residents of high-inflation/EM economies to hold modest retail foreign-currency cash balances (`USD`/`EUR`) directly at realistic bank FX spreads **without** the `$10k` offshore minimum or illicit compliance penalties (subject to capital controls during `ShockCurrencyCrisis`/sanctions).

---

## 3. Predatory Moneylenders, Country Garnishment Caps, Named Benefits & Resource Dividends (`H3`)

- **Informal Moneylenders (`LoanKindMoneylender`, `24%–120%` APR)**:
  - Accessible to `unbanked` or low-credit-score characters facing cash distress; zero bank underwriting, punitive compounding interest (`>20%` APR), escalating collector pressure/stress, and debt-trap vs community-bailout storylets (100% SFC via informal household pool).
- **Country-Calibrated Wage Garnishment Caps**:
  - Extend `ComputeGarnishedBankruptcyAmount` (`bankruptcy.go:158-174`) into a general country-tiered wage-garnishment schedule covering delinquent unsecured loans, civil judgments, and unpaid child support (e.g., US CCPA `25%` disposable / `50–65%` support, DE *Pfändungsfreigrenze* subsistence table, JP `25%`, RU `50%`/`70%`).
- **Named Country Child & Disability Benefits (`internal/domain/modern/benefits_v2170.go`, `internal/systems/accounting/`)**:
  - Promote `WelfarePolicy.FamilyPovertyShield` from a passive stress damper into real SFC-conserved monthly `TreasuryID` transfers with country-authentic program names & means-testing:
    - **Child Benefits**: Brazil *Bolsa Família*, Pakistan *BISP*, UK *Child Benefit*, Japan *Jidō Teate*, South Korea *Child Allowance*, Germany *Kindergeld*, France *Allocations Familiales (CAF)*, Russia *Единое пособие*, Canada *CCB*, US *CTC* credit, India *PDS/PM-KISAN* household tiers.
    - **Disability Benefits**: Brazil *BPC/LOAS*, Pakistan *PBM / Special Persons Stipend*, UK *PIP*, Japan *Shōgai Nenkin*, South Korea *Disability Pension*, US *SSDI/SSI*, India *NSAP/UDID*, Germany *Erwerbsminderungsrente* — wired to `HealthComponent` chronic/mobility disability states.
- **Regional Sovereign Resource Dividends & Active Foundation Grantmaking**:
  - **Alaska Permanent Fund Dividend (`PFD`)** for Anchorage / Alaska residents (annual October SFC payout scaled by commodity/energy returns) plus verifiable national sovereign/citizen dividends (`NOR` sovereign fiscal buffer, `ARE`/`QAT` citizen housing/dividend transfers).
  - **Active Private Foundation Grantmaking & Heir Chairmanship (`CmdDirectFoundationGrant`)**: Endow scholarship/clinic/civic grant -> city lift + `MemoryAnchor`, and inherit Foundation Chair role on `CmdPassToHeir` *(cross-ref [`V2230` §3](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md))*.

---

## 4. Incremental Rural Self-Build, Historical Housing Privatization & Urban Gentrification (`H4`)

- **Incremental Rural Self-Build (`CmdStartSelfBuild`, `CmdAdvanceSelfBuildStage`)**:
  - Enables low-income, rural, or `unbanked` households to build an owner-occupied home **mortgage-free** across 4 incremental cash stages (`Stage 1: Land/Plot` -> `Stage 2: Structural Shell` -> `Stage 3: Roof & Utilities` -> `Stage 4: Interior Finish & Room Expansion`), usable for shelter from Stage 2 onward and upgradable over years as savings/remittances arrive.
- **Historical Housing Privatization (`1991` ex-USSR & `1998` China *Danwei*)**:
  - During `1960` and `1980` historical birth eras, adult tenants in state/work-unit apartments in post-Soviet states (`1991–1996` tenant voucher privatization) and urban China (`1998–2002` *danwei* subsidized buyout) receive a one-shot historical privatization interrupt converting state tenancy into private residential equity (seeding authentic generational wealth dynamics).
- **Urban Gentrification Waves (`internal/systems/housing/`, `internal/systems/macro/`)**:
  - Multi-year city/district gentrification cycles (`GentrificationWave` on `CityComponent` triggered by rapid tech/creative/foreign-inflow growth): accelerates local `RentIndex` and `PropertyIndex` `+6%–12%/yr` above national CPI, creating rent-displacement pressure and housing-cost storylets for renters while lifting equity and property-tax bills for existing homeowners.
- **Distinct Homelessness Shelter Tiers, Named Roommates, Owner Home Emergencies & Commute Mode**:
  - Expand `HousingEmergency` into distinct recovery stages (`rough_sleeping` -> `public_shelter` -> `transitional_housing`) with explicit shelter-entry/caseworker commands alongside `CmdRequestFamilyShelter`.
  - Upgrade `HousingRoommates` with persistent named roommate NPC contact links (`RelRoommate`) unlocking shared-flat split-lease, noise/expense conflict, and friendship storylets, plus **First Apartment Move-Out Comedy** one-shot beats (`rent`/`roommates`, ages `18–29`).
  - Add **Everyday Owner-Occupied Home Emergencies** (boiler/roof/mold repairs, break-in insurance claims, HOA/condo-board disputes), **Explicit Short-Term Rental (`PropUseShortTermRental`) & Kin/Friend Property Co-Ownership** (`CoOwnerID`/`CoOwnerShareBps`, *cross-ref [`V2230` §3](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md)*), and **Daily Commute Mode (`walk`/`transit`/`car`/`remote`) & Suburb-vs-Downtown Trade-Off** (rent vs BW/stress + transit strikes).
  - Mount the **`BankingTier` picker** inside `v2.16.0` Custom Birth Studio.

---

## 5. First-Principles Macro, Labor, Housing, Cost-Basket, Market-Integrity & Actuarial Computations (`H5`)

Replaces flat constants and step-cliffs across `internal/systems/{macro,markets,housing,accounting,household,career}` with smooth, state-derived equations (`~0.14 ms/tick` added, zero schema bloat):
- **`8×8` Leontief Input-Output Sector Matrix (`packs/modern-2026/sectors.yaml`)**: Precomputed inverse $L=(I-A)^{-1}$ ($\rho(A) \le 0.65$) propagating energy shocks, tariffs, `TechWaves`, and housing slumps endogenously into sector output, firm EBITDA margins (`agents`/`business`), and sector equity drift.
- **Market & Housing Real-Sim Couplings *(cross-ref [`V2230` §2.3–2.6](./V2230_REAL_SIM_INTEGRITY_AND_SOFT_CAPS_SPEC.md))***: Aggregate per-`(Country, Sector)` AI firm fundamentals into sector equity drift + dividends and apply `TickSignedFlowUSD / MarketDepthUSD` price impact; couple Angel/VC LP & `RetirementAccounts` to live market returns; replace hardcoded offshore yields with host sovereign policy/bond yields; track per-city `HousingVacancyRate` feeding `PropertyIndex`, `RentIndex`, and landlord fill rates.
- **Mortensen–Pissarides (1994) DMP Labor Matching & Poterba (1984) User-Cost Housing**: Per-country tightness $\theta = V/U$ driving job-finding $f(\theta)$, vacancy-filling $q(\theta)$, and Nash wage curve; Poterba user-cost cap rates (`u_t >= 0.025`), Tobin's-$q$ 18-month construction pipeline, error-correcting `RentIndex`, **condition-derived distressed property discount** (`housing_credit.go:315-323`, replacing flat `75%`), and **Weibull property wear-out curve** (`housing/system.go:472-495`, replacing `Condition < 50` repair cliff).
- **Smooth Finance & Welfare Equations**: Continuous FICO target-score reversion & risk spread (`accounting/system.go:978`), live macro/WACC DCF private firm multiple (replacing flat `4.0x` at `world_helpers.go:76`), Negative-Income-Tax smooth `BasicAid` withdrawal taper (eliminating `>100%` phase-out cliff at `household/system.go:2124`), and **Actuarial Home/Renter/Health/Auto Insurance Underwriting** from live 4-channel disaster probabilities, `BuildingCodeResilience`, age/chronic load, and driver-age/vehicle risk *(upgraded automatically to empirical `road_mortality_per100k` once ingested in `v2.25.0`)*.
- **Engel's Law 4-Bucket Cost Baskets, OECD Household Equivalence, Smooth Child-Cost Scaling & 6 Dormant `world_earth.yaml` Columns**: Income-tiered `food`/`energy`/`transport`/`services` weights, OECD-modified scale (`1.0 + 0.5*adult + 0.3*child<14 + 0.5*child14+`) on shared `livingLocal` + **smooth lifestyle/CoL child-cost scaling** (`stress.go:155-172`, replacing coarse age-banded child costs), and runtime wiring of the 6 already-ingested dormant columns (`CrudeMarriageRate`, `CrudeDivorceRate`, `HousingOverburdenRate`, `InsurancePenetration`, `StrikeDaysPer1K`, `PovertyHeadcountRate` at `hydrate.go:154-171`).

---

## 6. Verification & Acceptance Gate (`v2.18.0`)
1. `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat (`BankingTier == ""` defaults safely to `"formal_bank"` on legacy saves), `packcheck` EN/RU parity.
2. Historical era return smoke tests (`1960`/`1980`/`2000`), Leontief IO/DMP/Poterba/Engel/FICO/WACC unit tests, and AI firm -> sector equity / `HousingVacancyRate` coupling regression tests.
3. `tools/balance -mc -seeds 200 -strict` (`ArchOptimizerBot`) confirming HYSA, REITs, TIPS, retail FX, named benefits, Alaska PFD, and self-build preserve `Ledger.VerifyConservation() == 0` and wealth envelopes.
4. Playwright Chromium E2E + `axe-core` across all 6 themes + visual TUI/WebUI PNG inspection.
