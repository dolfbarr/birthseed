# Worldline Birth Family Wealth, Trust Funds & Parental Tuition Support Specification

- **Target Path:** `docs/design/FAMILY_WEALTH_AND_SUPPORT_SPEC.md`
- **Audit Baseline:** `SimVersion = "0.8.2"` (`main` branch, `packs/modern-2026/`, `internal/storage/fullearth.go`)
- **Target Releases:** `v0.10.2` (Core 5-tier family class, real SFC parental balance sheets & occupations, Trust Funds, `[U]` Parental Tuition Support & student living allowance, early poverty/teen work pressure), `v0.13.3` (Full parental estate settlement, formal wills, forced heirship & minor-heir guardianship trust unification), `v0.15.1` (Youth Pocket-Money Shop consumer spend integration), `v0.16.1` (Exact `WelfareTier` safety-net coupling), `v0.19.0` (`worlddata.sqlite` Schema v3 `wealth_pareto_alpha` ETL)
- **Counterpart Documents:** [`ROADMAP.md`](../architecture/ROADMAP.md) (RTM #55), [`BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md), [`STRESSORS_AND_BURDEN_AUDIT.md`](./STRESSORS_AND_BURDEN_AUDIT.md), [`EVENTS_ELIGIBILITY_AUDIT.md`](./EVENTS_ELIGIBILITY_AUDIT.md), [`HOUSING_CREDIT_MACRO_SPEC.md`](./HOUSING_CREDIT_MACRO_SPEC.md), [`CRIME_JUSTICE_HAZARDS_SPEC.md`](./CRIME_JUSTICE_HAZARDS_SPEC.md), [`ROMANCE_AND_SOCIAL_SPEC.md`](./ROMANCE_AND_SOCIAL_SPEC.md), [`GLOBAL_186_TAX_PENSION_SPEC.md`](./GLOBAL_186_TAX_PENSION_SPEC.md)
- **Architectural Constraints:** Strict acyclic package DAG (`AGENTS.md`), strict double-entry Stock-Flow Consistent (`SFC`) accounting verified every tick by `ws.Ledger.VerifyConservation()`, 100% deterministic `kernel.SplitRNG` (zero global `ws.RNG` contamination from NPCs), canonical sorted iteration over currencies/entities, backward-compatible `omitempty` JSON schema, bilingual `en`/`ru` parity.

---

## 1. Live Codebase Audit of the `$0` Parents Bug (`v0.8.2`)

Inspection of `internal/sim/bootstrap.go`, `internal/systems/{career,household,social}/system.go`, `internal/sim/{commands_education,queries_education,queries}.go`, `internal/tui/{views_v01b,drawer,education_modal}.go`, and `internal/storage/fullearth.go` identifies **eight interacting defects** causing parents to display `$0` net worth, hold zero occupation or socioeconomic standing, and fail to support university tuition or real inheritance:

| # | Defect | Exact Live Location (`v0.8.2`) | Root Cause & Runtime Consequence |
| ---: | :--- | :--- | :--- |
| 1 | **Zero Ledger Capital on Birth Relatives** | `internal/sim/bootstrap.go:725-848` (`spawnRelative` L756-809; parents L814-819) | `spawnBirthFamily` creates `mother`, `father`, siblings, grandparents, and aunts/uncles as `KindPerson` entities with `PersonComponent` and `RelParent` edges (`Strength: 85` / `82`), but executes **zero `ws.Ledger.Transfer(...)` calls** and creates zero `RelOwns` assets. Compare `SpawnCharacter` (`L476-480`) and `spawnParallelPeersAndContacts` (`L631-636`). Every birth relative spawns with `Balance == 0` across all currencies. |
| 2 | **Zero Parental Occupation (`CompCareer` Missing)** | `internal/sim/bootstrap.go:779-798`; `internal/systems/career/system.go:225` | `spawnRelative` never attaches `modern.CompCareer` or `RelEmployedBy`. `career.System.Tick` skips any person where `!hasCareer \|\| career.EmployerID == 0 \|\| career.MonthlySalary <= 0`, so parents earn `$0/mo` for life. |
| 3 | **Parents Excluded from Autonomous Economic Policy** | `internal/systems/social/system.go:64-81` | `social.System.Tick` executes `runSimpleActorPolicy` only when `pc.IsPeer \|\| s.isFamilyOfActive(ws, pid)`. `isFamilyOfActive` (`L75-81`) checks only `RelChild` and `RelSpouse`, excluding `RelParent`, `RelSibling`, `RelGrandparent`, and `RelAuntUncle`. |
| 4 | **Silent Upkeep Failure & Missing Co-Parent Housing Split** | `internal/systems/household/system.go:641-657` | `payMonthlyUpkeep` runs for every adult (`AgeYears >= 18`), attempts `PayWithAutoFX(parentID -> HouseholdPoolID, upkeep)`, fails every month at `$0`, and masks the failure (`if ent.ID == ws.ActiveActorID \|\| pc.IsPeer`). Additionally, `mother` and `father` have no mutual `RelSpouse` edge, so funding them without a co-parent housing split would double-charge full solo rent to two parents sharing one home. |
| 5 | **Coarse 3-Bucket Starting Wealth Discarded at Age 0** | `internal/sim/bootstrap.go:406-419, 527`; `internal/statsdb/samplers.go:58-107` | `SampleStartingWealth(rng, medianWage, wealthGini)` draws a coarse 3-tier `bottom`/`middle`/`top` sample ignoring `GDPPerCapitaUSD`, `ChildLabourRate`, and country-specific `WealthParetoAlpha`. Under the default `v0.8.1` Age-0 start, `startCashLocal` is forced to `0` (`L407-411`), `wealthRes.Amount` is discarded, and `StartingWealthTier` is never materialized onto parental entities. |
| 6 | **Hidden Age-18 Coming-of-Age Forfeiture Bug** | `internal/systems/household/system.go:948-951` | At Age 18, `applyAgingAndMortality` grants `2 * ScaledMedianFormalWage` from `HouseholdPoolID` **only if `ws.Ledger.Balance(ent.ID, cc.Currency) == 0`**. Earning `$1` from youth opportunities or pocket money forfeits the entire Age-18 transfer, while actual parental wealth is ignored completely. |
| 7 | **Zero Parental Tuition Channel in `[U]` Modal & Education Commands** | `internal/sim/commands_education.go:31-39, 299-311, 467-493`; `internal/sim/queries_education.go:48-56`; `internal/tui/education_modal.go:128-135, 290-297` | `EnrollEducationPayload` supports only `UseLoan: false` (checked strictly against `actor.ID`'s personal cash) or `UseLoan: true` (`CreditScore >= 620`). Even children of ultra-wealthy families cannot request parental tuition funding or student living allowances. |
| 8 | **`$0` UI Projection & Latent Global-RNG Audit Hazard** | `internal/sim/queries.go:690-707`; `internal/tui/views_v01b.go:370`; `internal/tui/drawer.go:267`; `internal/systems/household/system.go:292-296, 724-787` | `QuerySocial` projects `e.NetWorthUSD(otherID)` (`bootstrap.go:1022-1110`), rendering `$0` in `[3] People` and `[i]` Drawer with no occupation or family class. Separately, `household.System.checkCapitalVisibility` (`L724-787`) runs for **all** adults with `>= $2M` liquid USD and draws from global `ws.RNG` (`L750`) — if parents hold real ultra-wealthy balances without guarding `checkCapitalVisibility` to `ActiveActorID`, NPCs will corrupt `ws.RNG` and trigger spurious tax audits. |

**Data Pipeline Gap (`internal/storage/fullearth.go` & `internal/domain/modern/components.go`):**
- `WorldCountryRecord` (`internal/storage/worlddata.go:33`) and `SimLODCountry` (`internal/sim/simlod.go:148`) carry `GDPPerCapitaUSD`, `WealthGini`, and `ChildLabourRate`, whereas `CountryComponent` (`internal/domain/modern/components.go:41-71`) and `packs/modern-2026/geography.yaml` omit `GDPPerCapitaUSD` and `WealthParetoAlpha`.
- `statsdb/samplers.go:87` derives Pareto $\alpha$ inline (`clamp(2.4-(g-0.40)*1.9, 1.35, 2.20)`). `v0.10.2` adds `GDPPerCapitaUSD` and `WealthParetoAlpha` (`omitempty`) to `CountryComponent` (populated from `geography.yaml` / `SimLODCountry` / `fullearth.go`), with deterministic Vermeulen/WID empirical anchors and `v0.19.0` Schema v3 persistence.

---

## 2. Empirical Grounding & 5-Tier Birth Family Socioeconomic Class (`FamilyWealthClass`)

### 2.1 Primary Empirical Benchmarks

| Empirical Dimension | Primary Authoritative Source | Observed Empirical Values | Worldline Parameter Translation |
| :--- | :--- | :--- | :--- |
| **U.S. Net Worth Quantiles & Concentration** | Federal Reserve Board, *Changes in U.S. Family Finances from 2019 to 2022* (2022 SCF, [PDF](https://www.federalreserve.gov/publications/files/scf23.pdf)) | Median `$192,900` (`~2.36x` NYC annual median wage); Mean `$1,063,700`; `p90` `~$1.94M`; `p95` `~$3.8M–$4.0M`; `p99` `~$13.5M–$16M+`; Top 10% holds `~60–67%`, Top 1% `~25–30%+`. | `middle_class` centered on `2.4x` annual wage (`1.2x–5.5x`); `affluent` `6.0x–35.0x`; `ultra_wealthy` Pareto Type-I tail `[35x, 450x]`. |
| **Euro Area & German Net Worth** | ECB HFCN, *HFCS Wave 4 (2021)*, Statistics Paper Series No. 46 ([PDF](https://www.ecb.europa.eu/pub/pdf/scpsps/ecb.sps46~3563bc9f03.en.pdf)) | Euro area median `€123,500` (mean `€292,100`, later panel updates `~€140,100`); Germany median `€103,300` (`~2.1x` Berlin annual wage), `p25 < €20K`, `p90 ~€700K–€800K+`; `~33%–40%` receive inheritances/gifts. | `middle_class` Berlin `€59K–€270K` (center `€118K`); `affluent` `€295K–€1.72M`; lower German primary homeownership offset by higher sovereign bond/equity share. |
| **Global Wealth Shares & Top-Tail Pareto $\alpha$** | World Inequality Lab, *WID / WIR 2022* ([wid.world](https://wid.world)); Vermeulen (2018), *Review of Income and Wealth* ([DOI](https://doi.org/10.1111/roiw.12279)) | Global bottom 50% owns `2%` of household wealth; top 10% owns `76%`; top 1% captured `38%` of global wealth growth since mid-1990s. Survey-plus-billionaire Pareto tail index $\alpha \approx 1.50$ (`USA`), $\alpha \approx 1.48$ (`DEU`), thicker in high-inequality oligarchic economies (`1.30–1.45`), thinner in egalitarian economies (`1.85–2.20`). | Country `WealthParetoAlpha` $\alpha \in [1.25, 2.35]$ directly governs `p_ultra_wealthy` thickness and Pareto Type-I wealth draw $x = x_m U^{-1/\alpha}$. |
| **Intergenerational Transfers & Trust Incidence** | Feiveson & Sabelhaus (2018), Fed *FEDS Notes* ([DOI](https://doi.org/10.17016/2380-7172.2209)); SCF microdata | `>50%` of all U.S. intergenerational wealth transfer dollars accrue to top 10% wealth households vs `~8%` to bottom 50%. Direct personal trust ownership covers `~1.0%–1.5%` of all U.S. households, concentrated sharply in top 10% and top 1%. | `TrustFundAccount` incidence: `0%` (`extreme_poverty` / `working_class` / `middle_class`), `4%–8%` (`affluent`), `45%–65%` (`ultra_wealthy`) $\Rightarrow$ `~1.8%` overall U.S. incidence, `<0.5%` globally. |
| **Global Extreme Poverty** | World Bank, *Poverty, Prosperity, and Planet Report 2024* ([DOI](https://doi.org/10.1596/978-1-4648-2123-3)) & 2021-PPP PIP updates | Global extreme poverty `~8.5%–10%` (`~700M–830M` at `$2.15` 2017 PPP / `$3.00` 2021 PPP); Sub-Saharan Africa `43%–46%` (Nigeria `~38–42%`, DRC `~60%+`); South/East Asia `<5%` at extreme line, higher at `$6.85` upper-middle poverty line (`~44%` globally). | `p_extreme_poverty` scales smoothly with `GDPPerCapitaUSD`, `ChildLabourRate`, and `WealthGini` (`1.1%` `SGP`, `2.0%` `USA`, `6.8%` `TUR`, `34.8%` `NGA`, `52.0%` `COD`). |
| **Parental College Funding (U.S. & Europe/OECD)** | Sallie Mae & Ipsos, *How America Pays for College 2025* ([salliemae.com](https://www.salliemae.com)); EUROSTUDENT 8 ([DOI](https://doi.org/10.3278/6001920ew)); OECD *Education at a Glance 2024* ([DOI](https://doi.org/10.1787/c00cad36-en)) | U.S. average annual spend `$30,837`: `48%` family income/savings, `27%` scholarships/grants, `23%` loans, `2%` relatives. `74%` use parent income/savings overall (`87%` at `$150K+`, avg `$21,922`; `64%` at `<$50K`, avg `$12,214`). In Europe, `~46%` face tuition fees; `80%–85%+` of German students receive parental cash/in-kind support averaging `€500–€550/mo` (`~40%–50%` of student living budget). | `Pay via Parents` (`100%` full / `50%` co-pay) for `Age <= 25`, `Strength >= 50`, `>= 1.5x` liquid tuition buffer; monthly student living allowance (`Age 18–24`, `45%` frugal / `85%` modest / `115%` comfortable) paused when employed full-time. |
| **Child & Youth Labor Pressure** | ILO & UNICEF, *Child Labour: Global Estimates 2024* ([UNICEF Data](https://data.unicef.org/resources/child-labour-global-estimates-2024-trends-and-the-road-forward/)) | `138M` children aged `5–17` (`7.8%` globally; `54M` hazardous); Sub-Saharan Africa `87M` (`22%` regional rate, nearly 2/3 of global total); adolescents `12–17` carry highest hazardous/excessive-hour work rates and direct schooling disruption when household income or social protection fails. | `Age 12–17` youth work pressure fires exclusively for `extreme_poverty` and distressed `working_class` households, scaled by `ChildLabourRate` and damped by national `WelfareShield`. |

---

### 2.2 5-Tier `FamilyWealthClass` Sampling Model (All 186 Countries)

At Tick 0 (`SpawnCharacter`), `statsdb.SampleFamilyWealthClass` draws one deterministic `FamilyWealthClass` via `kernel.SplitRNG(ws.Seed, "family_wealth_class", playerID, 0)` from four country macro inputs: `GDPPerCapitaUSD`, `WealthGini`, `WealthParetoAlpha`, and `ChildLabourRate`.

#### Step 1: Country `WealthParetoAlpha` Derivation
If `CountryComponent.WealthParetoAlpha > 0`, use it directly (`v0.19.0` Schema v3 column). Otherwise `statsdb.DeriveWealthParetoAlpha(iso3, wealthGini)` returns Vermeulen (2018) / WID empirical anchors (`USA: 1.50`, `DEU: 1.48`, `GBR: 1.52`, `FRA: 1.62`, `ITA: 1.72`, `ESP: 1.74`, `CHE: 1.45`, `SWE: 1.38`, `JPN: 1.95`, `SGP: 1.52`, `CHN: 1.54`, `IND: 1.44`, `RUS: 1.32`, `BRA: 1.38`, `ZAF: 1.30`, `TUR: 1.46`, `NGA: 1.42`) and smooth fallback:
$$\alpha = \text{clamp}\!\left(2.45 - (\text{WealthGini} - 0.45)\cdot 2.15,\; 1.25,\; 2.35\right)$$

#### Step 2: Closed-Form Class Probabilities (`sum == 1.0`)
Define the normalized macro development index $d \in [0, 1]$ ($d = 0$ at $\$400$ GDP/cap, $d = 1$ at $\ge \$60{,}000$ GDP/cap):
$$d = \text{clamp}\!\left(\frac{\log_{10}(\max(\text{GDPPerCapitaUSD},\, 300)) - 2.60}{2.18},\; 0,\; 1\right)$$

1. **`extreme_poverty`:**
   $$p_{\text{ext}} = \text{clamp}\!\left(0.01 + 0.52\,(1 - d)^{2.2} + 0.38\,\text{ChildLabourRate} + \max(0,\, \text{WealthGini} - 0.78)\cdot 0.12,\; 0.010,\; 0.620\right)$$
2. **`ultra_wealthy` (top ~0.5%–1.5% Pareto tail):**
   $$p_{\text{ultra}} = \text{clamp}\!\left(\left(0.005 + (2.20 - \alpha)\cdot 0.011\right)\cdot(0.55 + 0.45\,d),\; 0.004,\; 0.016\right)$$
3. **`affluent` (upper decile below top ~1%):**
   $$p_{\text{aff}} = \text{clamp}\!\left((0.055 + 0.055\,d)\cdot\text{clamp}(1.0 + (2.0 - \alpha)\cdot 0.25,\; 0.85,\; 1.20),\; 0.045,\; 0.125\right)$$
4. **`middle_class` and `working_class` (partition remaining mass $R = 1 - p_{\text{ext}} - p_{\text{aff}} - p_{\text{ultra}}$):**
   $$s_{\text{mid}} = \text{clamp}\!\left(0.28 + 0.34\,d - \max(0,\, \text{WealthGini} - 0.70)\cdot 0.55,\; 0.18,\; 0.65\right)$$
   $$p_{\text{mid}} = R \cdot s_{\text{mid}}, \qquad p_{\text{work}} = R - p_{\text{mid}}$$

#### Step 3: Cross-Country Calibration Verification (Using Live `fullearth.go` Values)

| Country (`ISO3`) | Live `GDPPerCapitaUSD` | Live `WealthGini` | $\alpha$ | Live `ChildLabourRate` | `extreme_poverty` | `working_class` | `middle_class` | `affluent` | `ultra_wealthy` |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **USA** | `$82,000` | `0.85` | `1.50` | `0.005` | `2.0%` | `39.0%` | `45.3%` | `12.4%` | `1.3%` |
| **DEU** | `$54,000` | `0.77` | `1.48` | `0.004` | `1.2%` | `36.3%` | `48.9%` | `12.3%` | `1.3%` |
| **JPN** | `$35,500` | `0.65` | `1.95` | `0.003` | `1.5%` | `36.3%` | `51.0%` | `10.5%` | `0.7%` |
| **SGP** | `$88,000` | `0.78` | `1.52` | `0.002` | `1.1%` | `36.9%` | `48.5%` | `12.3%` | `1.2%` |
| **TUR** | `$13,200` | `0.81` | `1.46` | `0.045` | `6.8%` | `44.3%` | `37.2%` | `10.6%` | `1.1%` |
| **BRA** | `$10,800` | `0.88` | `1.38` | `0.131` | `12.1%` | `46.5%` | `29.6%` | `10.6%` | `1.2%` |
| **IND** | `$2,850` | `0.82` | `1.44` | `0.223` | `27.4%` | `40.4%` | `22.5%` | `8.7%` | `1.0%` |
| **NGA** | `$2,100` | `0.82` | `1.42` | `0.310` | `34.8%` | `37.6%` | `18.3%` | `8.4%` | `0.9%` |
| **COD** | `$740` | `0.76` | `1.55` | `0.317` | `52.0%` | `28.8%` | `11.7%` | `6.9%` | `0.6%` |

**Backward-Compatible Mapping to Legacy `StartingWealthTier`:**
- `extreme_poverty` / `working_class` $\rightarrow$ legacy `"bottom"`
- `middle_class` $\rightarrow$ legacy `"middle"`
- `affluent` / `ultra_wealthy` $\rightarrow$ legacy `"top"`
- `PrimaryEnrollChance` and `SecondaryEnrollChance` (`internal/domain/modern/education.go:205, 229`) accept both 5-tier keys (`extreme_poverty` `-0.20 - 0.45*childLab`, `working_class` `-0.08 - 0.25*childLab`, `middle_class` `+0.04`, `affluent` `+0.16`, `ultra_wealthy` `+0.20`) and legacy 3-tier keys unchanged.
- **Custom Sandbox Override (`LaunchModeCustomBirth`):** Optional `LaunchOptions.FamilyWealthClass` sets the class directly; if omitted while `StartingCashUSD >= 0`, `inferFamilyClassFromCustomCash(startCashLocal, annualWage)` aligns parents' wealth class coherently to the custom start.

---

### 2.3 Real SFC Parental Net Worth, Portfolio Allocation & Occupations

Let `annualWage = 12 * city.MedianFormalWage` in local minor units (cents). For reference: NYC `$81,600/yr`, Berlin `€49,200/yr`, Tokyo `¥4.56M/yr`, Singapore `S$74,400/yr`, Istanbul `₺384K/yr`, Lagos `₦5.4M/yr`.

At Tick 0 inside `spawnBirthFamily`, combined parental household net worth $W_{\text{HH}}$ is sampled deterministically via `famRNG` and split across `mother` and `father` (`45%–55%` randomized split; `100%` if single-parent spawn in future expansions):

| `FamilyWealthClass` | Combined Household Net Worth $W_{\text{HH}}$ (Multiples of `annualWage`) | Worked NYC / Berlin / Lagos Total | Portfolio Split (`Cash / Bonds / Equities / Home`) | Parental Career Pool (`packs/modern-2026/careers.yaml`, Rung & Salary Mult) | Lifestyle Tier |
| :--- | :--- | :--- | :---: | :--- | :--- |
| **`extreme_poverty`** | Uniform `[0.02x, 0.15x]` | `$1.6K–$12.2K` / `€1K–€7.4K` / `₦108K–₦810K` | `100% / 0% / 0% / 0%` | Informal / precarious Rung-1 (`retail_associate`, `field_technician`, `0.40x–0.65x` median wage); `35%` single-earner chance (`unemployed` second parent) | `frugal` |
| **`working_class`** | Log-Normal in `[0.15x, 1.20x]`, median `0.48x` | `$12K–$98K` / `€7.4K–€59K` / `₦810K–₦6.5M` | `70% / 30% / 0% / 0%` *(100% cash if `<0.40x`)* | Rung 1–2 (`retail_associate`, `field_technician`, `clinical_nurse`, `bank_teller`, `it_support_tech`, `paralegal_specialist`, `0.68x–1.05x`) | `frugal` (`<0.5x`) / `modest` |
| **`middle_class`** | Log-Normal in `[1.20x, 5.50x]`, median `2.40x` | `$98K–$449K` (med `$196K`) / `€59K–€271K` (med `€118K`) | `35% / 25% / 15% / 25%` *(primary home if `>=2.5x`, else `40%/35%/25%/0%`)* | Rung 2–3 (`junior_developer`, `software_engineer`, `financial_associate`, `plant_engineer`, `marketing_specialist`, `senior_clinical_nurse`, `property_manager`, `1.05x–1.60x`) | `modest` |
| **`affluent`** | Log-Normal in `[6.0x, 35.0x]`, median `13.5x` | `$490K–$2.86M` (med `$1.10M`) / `€295K–€1.72M` | `22% / 20% / 38% / 20%` *(owns shared primary `KindProperty`)* | Rung 3–5 (`senior_software_engineer`, `attending_physician`, `legal_associate`, `finance_manager`, `senior_surgeon`, `real_estate_director`, `1.60x–2.80x`) | `comfortable` |
| **`ultra_wealthy`** | Pareto Type-I $35.0\,U^{-1/\alpha}$ clamped `[35.0x, 450.0x]` | `$2.86M–$36.7M` (med `~$6.8M`) / `€1.72M–€22.1M` | `15% / 20% / 50% / 15%` *(owns shared primary `KindProperty`)* | Rung 5–7 (`vp_of_engineering`, `vp_finance`, `managing_law_partner`, `chief_medical_officer`, `regional_ops_vp`, `lab_director`, `2.80x–4.50x`) | `luxury` |

#### Exact SFC Double-Entry Materialization at Tick 0
1. **Household Endowment (`HouseholdPoolID -> ParentID`):** `ws.Ledger.Transfer(0, cc.HouseholdPoolID, parentID, cc.Currency, parentTargetNW, "launch:parent_wealth", true)`.
2. **Primary Family Home (1 shared `KindProperty`, `IsPrimary: true`):** Assigned to the higher-wealth parent when `HomeShare > 0` (`parentID -> cc.HouseholdPoolID`, `"launch:parent_property"`). Per `internal/systems/business/system.go:318`, `IsPrimary: true` properties never draw vacancy RNG or collect rent; per `internal/systems/household/system.go:623`, they reduce owner housing upkeep to `0.25x` (tax/maintenance).
3. **Sovereign Bond Allocation:** `parentID -> cc.TreasuryID` (`"launch:parent_bond"`), creating a `KindItem` + `CompBond` entity with `RelOwns` edge. `accounting.System.settleSovereignBonds` (`accounting/system.go:68-109`) pays real monthly coupons automatically.
4. **Domestic Sector Equities Allocation:** `parentID -> e.CapPoolID` (`"launch:parent_equity"`) in `1–2` domestic `KindMarket` entities (`RelOwns` with `qty` & `qty_millis`). `markets.System` (`markets/system.go:136-151`) pays real quarterly dividends automatically.
5. **Co-Parent Relationship & Shared Housing Rule:** `spawnBirthFamily` adds a symmetric `RelSpouse` edge (`Strength: 80`) between `mother` and `father`. In `household.System.payMonthlyUpkeep`, any non-active adult sharing a city with a living `RelSpouse` pays `0.50x` housing rent (and inherits `ownsPrimaryHome = true` if either spouse owns an `IsPrimary` residence in that city).
6. **Parent Employment & Retirement Lifecycle:**
   - Employed parents receive a real `modern.CareerComponent` attached to an existing city `KindFirm` matching `SectorID` (fallback `EmployerID = cc.HouseholdPoolID` for informal/self-employed roles) plus `RelEmployedBy`. `career.System.Tick` pays their monthly taxed salary through standard SFC transfers (`Firm/HouseholdPool -> Parent -> Treasury tax`).
   - **Grandparents & Aunts/Uncles (Lightweight Coherence):** Living grandparents receive `0.25x–0.65x` of the family class's base wealth (`Cash + Bonds`, `Retired: true` if `Age >= 65`); aunts/uncles receive `0.40x–0.90x` of the family class's base wealth (`Cash`) so `[3] People` contains zero anomalous `$0` adult relatives.
   - **Parental Retirement (`Age >= 65`):** Inside `household.System.Tick`, when any non-active `RelParent` reaches `AgeYears >= 65` and `!pc.Retired`, set `pc.Retired = true`, clear `CareerComponent.EmployerID`, remove `RelEmployedBy`, and enroll a `0.35x` modest retirement pension inflow (until `v0.16.2` national pension tables take over).
   - **Autonomous Parent Rebalancing:** Extend `social.System.isFamilyOfActive` (`social/system.go:75-81`) to include `RelParent` (only for solvency-aware lifestyle adjustment & surplus bond/equity investing — skipping job-search if `pc.Retired` or `extreme_poverty` homemaker).
   - **Real Wealth Inheritance Integration (`v0.13.3`):** Because parents hold real SFC cash, `BondHoldingComponent` holdings, `KindMarket` equities, and `KindProperty` residences, when the last surviving parent dies in `v0.13.3`, estate settlement (`CmdPassToHeir` / automatic parent-estate distribution under `ForcedHeirship` & `EstateExemptionUSD`) splits the real accumulated parental estate across `1 + livingSiblings` heirs (`Estate -> Treasury tax -> Probate -> Heirs`), transferring real money and assets with zero minted windfalls.

---

## 3. Trust Funds (`TrustFundAccount` on `PersonComponent`)

### 3.1 Incidence, Principal Calibration & Anti-Inflation Bounds

Trust fund creation runs deterministically at Tick 0 inside `spawnBirthFamily` using `tfRNG := kernel.SplitRNG(ws.Seed, "trust_fund", playerID, 0)`:

| `FamilyWealthClass` | Incidence Formula (scaled by dev $d \in [0, 1]$) | Worked `USA` / `DEU` / `NGA` Rate | Trust Principal Range (Multiples of `annualWage`) | Parental Carve-Out Cap |
| :--- | :--- | :---: | :--- | :---: |
| `extreme_poverty` | `0%` | `0%` / `0%` / `0%` | — | — |
| `working_class` | `0%` | `0%` / `0%` / `0%` | — | — |
| `middle_class` | `0%` | `0%` / `0%` / `0%` | — | — |
| `affluent` | `0.08 * (0.50 + 0.50*d)` | `8.0%` / `7.9%` / `5.3%` | Log-Uniform `[1.0x, 4.0x]` (NYC `$82K–$326K`) | `<= 20%` of combined parental $W_{\text{HH}}$ |
| `ultra_wealthy` | `0.65 * (0.70 + 0.30*d)` | `65.0%` / `64.6%` / `52.0%` | Log-Uniform `[5.0x, 45.0x]` (NYC `$408K–$3.67M`) | `<= 25%` of combined parental $W_{\text{HH}}$ |

**Population-Wide Sanity Check (USA):** `12.4% * 8.0% + 1.3% * 65.0% = 1.84%` of U.S. births hold a trust fund — matching the SCF `1.0%–1.8%` empirical incidence while keeping `p90` Balanced/Grinder KPI envelopes in [`BALANCE_METHODOLOGY_RESEARCH.md`](./BALANCE_METHODOLOGY_RESEARCH.md) completely undisturbed (trust funds sit exclusively inside the top `~2%` tail).

### 3.2 SFC Escrow Entity, Conservative Yield & Redenomination Safety

1. **Dedicated Escrow Pool (`Kind: kernel.KindPool`):**
   - When a trust is created, the engine spawns an escrow entity `DefID: fmt.Sprintf("modern:trust:%d:%d", beneficiaryID, idx)` and stores its `EntityID` in `TrustFundAccount.EscrowEntityID`.
   - **Initial Endowment (100% SFC):** Funded by debiting the parents' endowed liquid cash (`ParentID -> TrustEscrowID`, `"trust:endow"`, `allowOverdraft: false`, split proportionally across living grantors before buying parent bonds/equities). Zero currency is minted.
2. **Conservative Fiduciary Yield (`accounting.System`):**
   - Each tick while `tf.Status == "locked"` or `"stipulation_pending"`, `accounting.System` credits conservative fiduciary yield (`TreasuryID -> tf.EscrowEntityID`, `"trust:yield"`, `allowOverdraft: true`):
     $$r_{\text{trust,yr}} = \text{clamp}\!\left(\min(\text{PolicyRate},\; \text{Inflation} + 0.025) \cdot 0.80,\; 0.015,\; 0.055\right)$$
     *(Capping real-anchored fiduciary yield at `5.5%/yr` prevents nominal runaway in high-inflation currencies like `TRY`/`NGN` while letting `USD`/`EUR` trusts compound steadily at `~2.5%–3.6%/yr`.)*
3. **Automatic Redenomination Safety:** Because the true corpus lives in `ws.Ledger.Accounts[tf.EscrowEntityID][tf.Currency]`, `ws.Ledger.Redenominate` rescales the live balance atomically. `household.System.onRedenominate` rescales display metadata `tf.InitialPrincipal` by `1 / p.Factor`.
4. **Net Worth & Compliance Separation:**
   - Locked/unvested trust balances are **excluded** from `ws.Ledger.Balance(actor.ID, ...)` and **excluded** from `checkCapitalVisibility` / `legal.System` wealth-audit thresholds until disbursed.
   - `NetWorthUSD(actorID)` excludes unvested trusts from liquid net worth; `QueryCharacter` and `[i]` Drawer expose `TrustFundLockedUSD` as a separate transparent line (`"Trust Fund: $420K (Unlocks Age 25 · Req: Bachelor's)"`).

### 3.3 Unlock Ages, Stipulations & Anti-Soft-Lock Failsafe

| Parameter | Distribution (`SplitRNG`) | Mechanical Rule |
| :--- | :--- | :--- |
| **`UnlockAge`** | `18` (`30%`, UTMA/UGMA majority) · `21` (`40%`, standard) · `25` (`30%`, mature/incentive; `ultra_wealthy` weights `15% / 35% / 50%`) | Evaluated on birthday ticks in `household.System.applyAgingAndMortality`. |
| **`Stipulation`** | `"none"` (`45%`) · `"bachelors_degree"` (`30%`) · `"clean_record"` (`25%`) | `"bachelors_degree"`: requires `modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", iso3, hasMeister)` OR `DegreeProfessional`.<br>`"clean_record"`: requires `pc.LegalStatus == LegalStatusClean` (and zero felony convictions once `v0.17.0` `CriminalRecord` lands). |
| **Vesting Execution** | `AgeYears >= UnlockAge` & stipulation met | `ws.Ledger.Transfer(tick, tf.EscrowEntityID, actor.ID, tf.Currency, bal, "trust:disbursement", false)`; `tf.Status = "disbursed"`; `tf.DisbursedTick = tick`; Chronicle beat (`modern.chron.trust_unlocked`) + positive milestone stress relief (`-4` perm, `-4` afterglow `4m` per `STRESS_RELIEF_AND_JOY_SPEC.md`). |
| **Stipulation Pending & Age-30 Failsafe** | `AgeYears >= UnlockAge` & stipulation unmet | Sets `tf.Status = "stipulation_pending"` and records one-shot Chronicle reminder. Re-checked on graduation / release / birthdays. If still unmet at **Age `30`** (or upon felony conviction in `v0.17.0`), triggers **Alternate Settlement**: `50%` disbursed to `actor.ID` (`"trust:partial_disbursement"`), `50%` returned to `tf.GrantorID` if alive else `cc.HouseholdPoolID` (`"trust:stipulation_forfeit"`), marking `tf.Status = "forfeited_partial"`. Eliminates permanent dead-money lockups. |
| **`v0.13.3` Guardianship Unification** | `Kind: "minor_guardianship"` | Reuses the exact same `TrustFundAccount` struct & `EscrowEntityID` mechanism with `UnlockAge = 18`, `Stipulation = "none"`, funded directly from deceased parent's net estate during `v0.13.3` minor-heir succession (`ROMANCE_AND_SOCIAL_SPEC.md`). |

---

## 4. Parental University Tuition & Living Support (`[U]` Modal & Youth Phase)

### 4.1 Parental Tuition Support Contract (`Pay via Parents` / `Оплата родителями`)

#### Eligibility Evaluation (`sim.EvaluateParentalTuitionSupport`)
Evaluated deterministically in both `QueryEducationCatalog` (for UI gating) and `enrollEducationHandler.Plan` (for authoritative command validation):

1. **Student Age Gate:** `pc.AgeYears >= 17 && pc.AgeYears <= 25` (aligned with FAFSA `<24` dependency, German *Unterhalt* `<25`, and EUROSTUDENT VIII parental-support window).
2. **Degree-Tier & Lifetime Cap:**
   - Eligible tiers: `vocational`, `bachelors`, `masters`, `professional` (plus `mba` strictly when `FamilyWealthClass == ultra_wealthy`; `phd` excluded because PhDs are research-stipend funded).
   - Lifetime limit: `pc.ParentTuitionGrantsUsed < 2` (at most 1 undergraduate/first-professional + 1 graduate enrollment), preventing sequential multi-degree parental cash draining.
3. **Qualifying Living Parents:**
   - Collect all outgoing `kernel.RelParent` edges from `actor.ID`, sorted by ascending `ParentID` (deterministic tie-breaking).
   - A parent qualifies iff `parentEnt.Alive == true` AND `rel.Strength >= 50.0`.
4. **Liquidity & Household Reserve Guard (`>= 1.5x` Tuition Buffer):**
   - For each qualifying parent $i$, compute local-currency liquid balance $L_i = \text{Ledger.Balance}(p_i, \text{cc.Currency})$.
   - For `affluent` and `ultra_wealthy` parents only, if liquid cash is momentarily below `1.5x` tuition while they hold domestic `BondHoldingComponent` assets, allow automatic SFC bond redemption up to `50%` of bond principal (`TreasuryID -> ParentID`, `"bond:parent_tuition_redeem"`) during execution so asset-rich parents are not artificially cash-starved.
   - Compute parental household safety reserve $B_{\text{fam}}$: `2 * ScaledMedianWage` for `affluent`/`ultra_wealthy`, `3 * ScaledMedianWage` for `middle_class`, `6 * ScaledMedianWage` for `working_class`/`extreme_poverty`.
   - Let $L_{\text{tot}} = \sum_i L_i$ and $L_{\text{avail}} = \max(0,\, L_{\text{tot}} - B_{\text{fam}})$.
   - **Full `100%` Parental Payment (`payment_mode = "parents_full"`):**
     - Available iff `tuitionLocal > 0`, `L_avail >= (tuitionLocal * 150) / 100` (`>= 1.5x` tuition after household buffer), AND (`FamilyWealthClass` in `{affluent, ultra_wealthy}` OR (`FamilyWealthClass == middle_class` AND `tuitionLocal <= 0.65 * annualWage`, covering low-tuition public EU/CIS/Turkey universities like Berlin `€1,987`)).
   - **Partial `50%` Parental Co-Pay (`payment_mode = "parents_copay"`):**
     - Available iff `tuitionLocal > 0`, `FamilyWealthClass` in `{middle_class, affluent, ultra_wealthy}` (or exceptionally solvent `working_class` parent with `L_avail >= 1.5 * halfTuition`), and `L_avail >= ((tuitionLocal / 2) * 150) / 100`.
     - Parents pay `parentShare = tuitionLocal / 2`; student covers `studentShare = tuitionLocal - parentShare` via personal cash OR a half-sized `DeferredStudentLoan` (`UseLoan: true && CreditScore >= 620`).
   - **Poverty / Working-Class Default:** `extreme_poverty` and standard `working_class` families fail the liquidity buffer check (`L_avail < 1.5 * halfTuition`), naturally directing students toward merit scholarships (`ScholarshipDiscount`), low-cost public tuition (`DEU`/`TUR`/`NGA`), `DeferredStudentLoan`, or part-time work.

#### Exact SFC Settlement (`enrollEducationHandler.Execute`)
- If admission roll fails (`ws.RNG.Float64() >= p.FinalOdds`): **zero** ledger movement occurs (parents retain 100% of funds).
- On admission success:
  1. For each qualifying parent $i$ in ascending `EntityID` order, debit proportional share $s_i$ (assigning integer rounding remainder to the largest-balance qualifying parent) via `ws.Ledger.PayWithAutoFX(tick, parentID, hhPoolID, cc.Currency, cc.Currency, s_i, depth, "edu:parent_tuition")`.
  2. For `parents_copay`, settle `studentShare` via existing `ActorID -> HHPoolID` (`"edu:tuition"`) or `DeferredStudentLoan` (`HHPoolID -> ActorID -> HHPoolID`).
  3. Increment `pc.ParentTuitionGrantsUsed++`, boost each contributing parent's `rel.Strength` by `+3` (clamped `100`), and log bilingual Chronicle entry (`modern.chron.degree_parent_funded`).

#### `[U]` Enrollment Modal UX (`internal/tui/education_modal.go`)
- Step 3 (`[F]` hotkey) cycles strictly across **eligible** financing modes (`EduPayMode` replacing/extending `EduUseLoan`):
  1. `Cash Upfront` (`Оплата сразу`)
  2. `Pay via Parents (100%)` (`Оплата родителями (100%)`) — shown when `ParentsFullEligible`
  3. `Parents 50% + Cash` (`Родители 50% + Наличные`) — shown when `ParentsCopayEligible` & student cash covers 50%
  4. `Parents 50% + Loan` (`Родители 50% + Кредит`) — shown when `ParentsCopayEligible` & `CanUseLoan`
  5. `Deferred Student Loan` (`Учебный кредит`) — shown when `CanUseLoan`
- Below the `[F]` row in Step 3, render a compact 1-line parent status hint (fitting within `80x24` `innerW`):
  - Eligible: `Parents: Full coverage available (Mother & Father)` / `Родители: полная оплата доступна`
  - Co-pay only: `Parents: 50% co-pay available (Middle-class budget)` / `Родители: сооплата 50% доступна`
  - Ineligible (explicit reason): `Parents: Unavailable (Trust < 50% | Age > 25 | Insufficient family reserve)` / `Родители: недоступно (Доверие < 50% | Возраст > 25 | Недостаточно средств)`

---

### 4.2 Youth Allowance (`Age 12–17`), Age-18 Coming-of-Age Gift Fix & Student Living Allowance (`Age 18–24`)

All family transfers execute strictly as **parent-to-child SFC transfers** (`ParentID -> ActorID`, `allowOverdraft: false`), replacing legacy magic-pool transfers:

| Life Phase | Trigger Condition | Monthly / One-Time Formula (`ScaledMedianWage` $w$ or `EstimateMonthlyLivingCost`) | SFC Transfer Path & Guardrails |
| :--- | :--- | :--- | :--- |
| **Youth Pocket Money (`Age 12–17`)** | Living parent with `Strength >= 40` & `L_parent >= 2*w` *(aligned with `HOUSING_CREDIT_MACRO_SPEC.md:263`)* | `extreme_poverty`: `0%` (`$0`)<br>`working_class`: `0.5% * w`<br>`middle_class`: `1.5% * w` (NYC `~$102/mo`)<br>`affluent`: `3.5% * w` (NYC `~$238/mo`)<br>`ultra_wealthy`: `6.0% * w` (NYC `~$408/mo`) | `ParentID -> ActorID`, category `"family:youth_allowance"`. Pauses cleanly if parent liquid cash drops below `2*w`. |
| **Age-18 Coming-of-Age Gift (Bug Fix)** | Crossing `prevAge < 18 && age >= 18` AND `!pc.ComingOfAgeGiftReceived` *(eliminates `Balance == 0` forfeiture bug in `household/system.go:948`!)* | `extreme_poverty`: `$0`<br>`working_class`: `0.35 * w` (if solvent)<br>`middle_class`: `1.50 * w` (NYC `$10.2K`)<br>`affluent`: `3.00 * w` (NYC `$20.4K`)<br>`ultra_wealthy`: `5.00 * w` (NYC `$34.0K`)<br>*(Always capped at `15%` of contributing parents' liquid cash; orphan fallback: `0.50 * w` from `HouseholdPoolID`.)* | `ParentID -> ActorID`, category `"life:coming_of_age_gift"`. Sets `pc.ComingOfAgeGiftReceived = true` so earned teen cash or pocket money never forfeits the milestone gift. |
| **University Student Living Allowance (`Age 18–24`)** | `Age in [18, 24]`, `EnrolledDegree != ""`, `DegreeMonthsLeft > 0`, living parent with `Strength >= 50` & `L_parent >= 3*w + allowance`, AND student NOT employed full-time (`MonthlySalary < 0.70*w`) | Derived from local student living cost (`EstimateMonthlyLivingCost`):<br>`extreme_poverty` / `working_class`: `$0` *(unless working-class parent has `L >= 6*w`, then `25%` frugal)*<br>`middle_class`: `45%` of `Frugal` living cost (Berlin `~€520/mo`, NYC `~$1,350/mo` — matching EUROSTUDENT VIII)<br>`affluent`: `85%` of `Modest` living cost (NYC `~$2,850/mo`)<br>`ultra_wealthy`: `115%` of `Comfortable` living cost (NYC `~$5,100/mo`) | `ParentID -> ActorID`, category `"family:student_allowance"`, capped at `30%` of parent monthly net income + `2%` of parent liquid cash so parents never drain insolvent. If suspended due to parent layoff/distress, emits one-shot Chronicle notice. |

---

## 5. Severe Poverty & Childhood/Teen Work Necessity (`Age 12–17`)

### 5.1 ILO / Welfare-Scaled Poverty Pressure Hazard

Youth household work pressure links directly with `v0.10.1` negative childhood outcomes (`EVENTS_ELIGIBILITY_AUDIT.md` Section 4.3), `v0.10.2` side hustles (`STRESSORS_AND_BURDEN_AUDIT.md:67`), and `CRIME_JUSTICE_HAZARDS_SPEC.md:333` (`distressed_household_youth_tradeoff`, which is promoted and unified into `family_poverty_work_pressure` in `v0.10.2`).

**Eligibility Gate:**
- `pc.AgeYears >= 12 && pc.AgeYears <= 17`
- `pc.ActiveSideHustle != "teen_part_time"` (not already working)
- `pc.FamilyWealthClass == modern.FamilyClassExtremePoverty` OR (`pc.FamilyWealthClass == modern.FamilyClassWorkingClass` AND combined living parental liquid balance `< 0.50 * ScaledMedianWage`)
- Cooldown: `24` months, max `2` occurrences across ages `12–17`.

**Annualized Trigger Probability:**
Let `welfareShield` $\in [0.05, 0.85]$ reflect national child-benefit & minimum-income protection (`0.05` `minimal_informal`, `0.25` `emerging_contributory`, `0.55` `anglo_means_tested`, `0.75` `continental_insurance`, `0.85` `nordic_comprehensive`; in `v0.10.2` approximated via `clamp(0.05 + 0.72*d - math.Max(0, wealthGini-0.75)*0.80, 0.05, 0.85)`, switched to exact `CountryTaxProfile.WelfareTier` in `v0.16.1`/`v0.19.2`):
$$p_{\text{annual}} = \text{clamp}\!\left(\left(\text{ClassBase} + 1.60\cdot\text{ChildLabourRate}\right)\cdot\left(1.0 - 0.70\cdot\text{WelfareShield}\right),\; 0.015,\; 0.580\right)$$
where $\text{ClassBase} = 0.28$ (`extreme_poverty`) or $0.09$ (distressed `working_class`), converted to monthly tick hazard via $p_{\text{tick}} = 1 - (1 - p_{\text{annual}})^{1/12}$.

| Scenario (`Age 12–17`) | `ChildLabourRate` | `WelfareShield` | $p_{\text{annual}}$ | Cumulative `Age 12–17` Trigger Chance |
| :--- | :---: | :---: | :---: | :---: |
| `NGA` (`extreme_poverty`) | `0.310` | `0.05` | `58.0%` *(cap)* | `~99%` (virtually certain household pressure) |
| `TUR` (`extreme_poverty`) | `0.045` | `0.25` | `29.0%` | `~87%` |
| `USA` (`extreme_poverty`) | `0.005` | `0.55` | `17.7%` | `~69%` |
| `DEU` (`extreme_poverty`) | `0.004` | `0.75` | `13.6%` | `~58%` (after-school *Minijob* / support pressure) |
| `USA` (solvent `working_class` / `middle_class+`) | `0.005` | `0.55` | `0.0%` | `0%` (never fires for non-distressed households) |

### 5.2 Interactive 3-Way Dilemma (`family_poverty_work_pressure`) & Teen Side-Hustle Mechanics

Every choice carries `$0` upfront cost (zero soft-lock) and real long-term trade-offs:

1. **Choice 1 — `take_teen_work` ("Take Part-Time Shift to Help Family" / "Выйти на подработку ради семьи"):**
   - Activates `pc.ActiveSideHustle = "teen_part_time"` (`TeenWorkRemitShare = 0.60`).
   - **Country-Authentic Schooling Impact:**
     - If `cc.ChildLabourRate >= 0.15` AND `pc.FamilyWealthClass == extreme_poverty` (e.g., `NGA`, `COD`, `ETH`): transitions daytime `SchoolStatusEnrolled` $\rightarrow$ `SchoolStatusNightSchool` (preserving graduation eligibility at `+0.6/mo` extra stress & lower edu growth, matching ILO schooling disruption without hard-locking!).
     - If `cc.ChildLabourRate < 0.15` (e.g., `USA`, `DEU`, `TUR`): retains daytime school as after-school/weekend youth shift, applying `-35%` multiplier on monthly school `Edu` gain.
   - **SFC Cashflow & Burden:** Earns `0.32 * ScaledMedianWage/mo` (`HouseholdPoolID -> ActorID`, `"youth:teen_work"`), automatically remits `60%` to living parents (`ActorID -> ParentID`, `"family:youth_remittance"`) and retains `40%` for the teen. Consumes `+14 BW` (`computeBandwidth`) and adds `+6.0` ambient stress (`updateStrainAndDebuffs`).
   - **Social & Hidden Trait Hooks (`v0.10.1` parity):** `+6` `Strength` with living parents; hidden `30%` probabilistic grant of `diligent` or `frugal` (no UI spoiler).
2. **Choice 2 — `refuse_stay_school` ("Stay Focused on Full-Time School" / "Остаться на полной учёбе"):**
   - Preserves `100%` full-time school `Edu` growth and `SecondaryTrack` progression.
   - Household strain inflicts immediate `Stress +8`, `Health -2` (material deprivation), `-7` `Strength` with living parents, and hidden `25%` chance of `anxious` or `ambitious`.
3. **Choice 3 — `seek_aid_stipend` ("Apply for Community / Municipal Youth Grant" / "Подать на школьную / НКО стипендию"):**
   - Transparent `ComputeOdds`: `base = 0.25 + 0.35*WelfareShield`, factors: `(INT - 10)*0.02`, `(CHA - 10)*0.015`, `LuckOddsBias`.
   - **Success:** Preserves full-time school; transfers `0.60 * ScaledMedianWage` emergency household grant (`TreasuryID -> ParentID` if `WelfareShield >= 0.40` else `HouseholdPoolID -> ParentID`, `"welfare:youth_stipend"`); `Stress +2`, `Rep +2`.
   - **Failure:** Grant rejected; falls back to `Stress +7`, `Health -2`, `-3` parental `Strength`.

### 5.3 Voluntary Teen Part-Time Work Toggle (`v0.10.2` Side-Hustle Bridge)
- Reuses `v0.10.2` `CmdToggleSideHustle` (`internal/sim/commands_career_v08.go`):
  - **Minors `Age 14–17`** (or **`Age 12–17`** if `extreme_poverty` or `SchoolStatusNotEnrolled`) can toggle `ActiveSideHustle = "teen_part_time"` on/off voluntarily (`+14 BW`, `+6.0` ambient stress, `-35%` monthly school `Edu` gain, `0.28 * ScaledMedianWage/mo` tax-exempt youth earnings; `RemitShare = 0.0` if voluntary unless activated via `family_poverty_work_pressure`).
  - At **`Age == 18`**, `"teen_part_time"` automatically terminates cleanly inside `applyAgingAndMortality` so adults transition to standard adult careers and taxed adult side hustles (`STRESSORS_AND_BURDEN_AUDIT.md:67`).
  - **Linkage to `v0.10.1` Childhood Exam & Negative Outcome Loops:** Combining school (`25 BW`) + non-recover Focus (`15 BW`) + teen work (`14 BW`) + reckless childhood storylet stress raises exam-tick stress (`recordSchoolExam`, `household/system.go:995-1016`, where `stress >= 75` penalizes exam score by `-10`) and lowers `Education`, creating a genuine economic vs. academic trade-off.

---

## 6. Go Schema, UI Projection, Pre-Mortem Controls, Release Mapping & Verification Contract

### 6.1 Compact Backward-Compatible Go Schema (`omitempty`)

```go
// internal/domain/modern/components.go

const (
	FamilyClassExtremePoverty = "extreme_poverty"
	FamilyClassWorkingClass   = "working_class"
	FamilyClassMiddleClass    = "middle_class"
	FamilyClassAffluent       = "affluent"
	FamilyClassUltraWealthy   = "ultra_wealthy"

	TrustKindFamilyEndowment  = "family_endowment"  // v0.10.2 birth family trust
	TrustKindMinorGuardianship = "minor_guardianship" // v0.13.3 minor-heir estate trust

	TrustStipNone             = "none"
	TrustStipBachelorsDegree  = "bachelors_degree"
	TrustStipCleanRecord      = "clean_record"

	TrustStatusLocked             = "locked"
	TrustStatusStipulationPending = "stipulation_pending"
	TrustStatusDisbursed          = "disbursed"
	TrustStatusForfeitedPartial   = "forfeited_partial"

	EduPayCash         = "cash"
	EduPayLoan         = "loan"
	EduPayParentsFull  = "parents_full"
	EduPayParentsCopay = "parents_copay"
)

// TrustFundAccount models an SFC-conserved escrowed trust fund (family endowment or minor guardianship).
type TrustFundAccount struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`                        // family_endowment | minor_guardianship
	EscrowEntityID   kernel.EntityID   `json:"escrow_entity_id"`            // KindPool holding live ledger balance
	GrantorID        kernel.EntityID   `json:"grantor_id,omitempty"`        // primary funding parent/predecessor
	Currency         kernel.ResourceID `json:"currency"`
	InitialPrincipal kernel.Amount     `json:"initial_principal"`           // minor units (rescaled on redenom)
	UnlockAge        int               `json:"unlock_age"`                  // 18, 21, or 25
	Stipulation      string            `json:"stipulation,omitempty"`       // none | bachelors_degree | clean_record
	Status           string            `json:"status"`                      // locked | stipulation_pending | disbursed | forfeited_partial
	CreatedTick      kernel.Tick       `json:"created_tick"`
	DisbursedTick    kernel.Tick       `json:"disbursed_tick,omitempty"`
}
```

**Additions to Existing Structs (100% Backward Compatible via `omitempty`):**
- **`CountryComponent`** (`internal/domain/modern/components.go:41-71`):
  - `GDPPerCapitaUSD float64 \`json:"gdp_per_capita_usd,omitempty"\``
  - `WealthParetoAlpha float64 \`json:"wealth_pareto_alpha,omitempty"\``
- **`PersonComponent`** (`internal/domain/modern/components.go:218-293`):
  - `FamilyWealthClass string \`json:"family_wealth_class,omitempty"\``
  - `TrustFunds []TrustFundAccount \`json:"trust_funds,omitempty"\``
  - `ComingOfAgeGiftReceived bool \`json:"coming_of_age_gift_received,omitempty"\``
  - `ParentTuitionGrantsUsed int \`json:"parent_tuition_grants_used,omitempty"\``
  - `StudentAllowancePaused bool \`json:"student_allowance_paused,omitempty"\``
  - `ActiveSideHustle string \`json:"active_side_hustle,omitempty"\`` *(shared with `STRESSORS_AND_BURDEN_AUDIT.md:462`; `"teen_part_time"` for ages `12–17`)*
  - `TeenWorkRemitShare float64 \`json:"teen_work_remit_share,omitempty"\``
- **`EnrollEducationPayload`** (`internal/sim/commands_education.go:31-39`):
  - `PaymentMode string \`json:"payment_mode,omitempty"\`` *(empty string preserves legacy `UseLoan` bool behavior identically)*
- **`LaunchOptions`** (`internal/sim/bootstrap.go:32-41`):
  - `FamilyWealthClass string` *(optional Custom Sandbox class selector)*
- **`WorldCountryRecord`** (`internal/storage/worlddata.go:23-56`, `v0.19.0` Schema v3):
  - `WealthParetoAlpha float64 \`json:"wealth_pareto_alpha"\``

### 6.2 UI Projections (`[3] People`, `[i]` Drawer, `[1] Life`, `[U]` Modal)

1. **`SocialContactRow` (`internal/sim/queries.go:376-393`) & `[3] People` (`internal/tui/views_v01b.go:343-373`):**
   - Add `OccupationText string` (`""` if minor/unemployed, `"Retired"` / `"На пенсии"` if `pc.Retired`, else localized `CareerDef.NameKey`) and `FamilyClassText string`.
   - Sub-line in `[3] People` renders: `<Nationality> · Age <N> · <OccupationText> · <NetWorthUSD>` (e.g., `American · Age 48 · Software Engineer · $142K`), immediately replacing `$0` with live SFC parental net worth and role.
   - `[i]` Inspector Drawer (`internal/tui/drawer.go:260-270`) adds `Occupation` (`Профессия`) and `Family Class` (`Достаток семьи`) for relatives.
2. **`[1] Life` / Character Background (`internal/sim/queries.go:1839-1843`):**
   - Map `modern.background.<FamilyWealthClass>` cleanly in `en.yaml` / `ru.yaml`:
     - `extreme_poverty`: `"Severe-poverty household"` / `"Крайне бедная семья"`
     - `working_class`: `"Working-class family"` / `"Рабочая семья"`
     - `middle_class`: `"Middle-class family"` / `"Семья среднего достатка"`
     - `affluent`: `"Affluent family"` / `"Обеспеченная семья"`
     - `ultra_wealthy`: `"Ultra-wealthy dynasty"` / `"Сверхбогатая династия"`
   - When `len(pc.TrustFunds) > 0`, show compact status line in `[1] Life` & `[i]` Drawer: `Trust Fund: $520K (Unlocks Age 25 · Req: Bachelor's)` / `Траст-фонд: $520K (С 25 лет · Условие: Бакалавр)`.
   - When `ActiveSideHustle == "teen_part_time"`, show compact badge `[Youth Work · +14 BW]` / `[Подработка · +14 нагр.]`.
3. **`EducationCatalogView` (`internal/sim/queries_education.go:48-56`) & `[U]` Modal (`internal/tui/education_modal.go:266-299`):**
   - Add `ParentsFullEligible bool`, `ParentsCopayEligible bool`, `ParentsSupportReason string`, `ParentsSupportSummary string`, and per-`DegreeOptionRow` `CanParentsPayFull bool`, `CanParentsCopay bool`.
   - `[F]` cycles strictly over valid financing modes for the selected degree/faculty without allowing invalid submissions.

### 6.3 Pre-Mortem Failure Modes & Engineered Controls

| Failure Mode | Severity | Root Cause Risk | Engineered Mitigation |
| :--- | :---: | :--- | :--- |
| **Wealthy Parent `ws.RNG` Contamination & Spurious Audits** | Critical | `household.System.checkCapitalVisibility` (`L724-787`) runs for all adults `>= $2M` and calls global `ws.RNG.Float64()`. | Guard `checkCapitalVisibility` with `if ent.ID != ws.ActiveActorID { return }` (matching `legal/system.go:83`). All family/trust sampling uses isolated `kernel.SplitRNG`. |
| **Co-Parent Rent Double-Charging Insolvency** | High | Charging full solo rent to both `mother` and `father` drains `working_class`/`middle_class` savings over 18 years. | Link `mother <-> father` via symmetric `RelSpouse` at Tick 0; apply `0.50x` housing share per co-residing spouse and shared `ownsPrimaryHome` check in `payMonthlyUpkeep`. |
| **Infinite Parent Salary Accumulation at Age 70–95** | Medium | Employed parents never retiring inflate late-game estates unrealistically. | Auto-retire non-active `RelParent` entities at `AgeYears >= 65` (`pc.Retired = true`, clear `EmployerID`). |
| **Multi-Degree Parental Drain / Employed Student Allowance Exploit** | Medium | Repeating cheap degrees to extract parental cash, or collecting student allowance while earning a full-time tech salary. | Enforce `ParentTuitionGrantsUsed < 2` + `Age <= 25` + `>= 1.5x` post-reserve liquidity check; auto-suspend student living allowance whenever `MonthlySalary >= 0.70 * ScaledMedianWage`. |
| **SFC Conservation Drift on Trust Yield / Redenomination / Co-Pay** | Critical | Direct balance mutations or rounding drift when splitting tuition across 2 parents or redenominating currencies. | All transfers use `ws.Ledger.Transfer` / `PayWithAutoFX` with `kernel.MulDiv` remainder assigned to largest contributor; trust corpus lives on real `KindPool` entity (`EscrowEntityID`) so `Ledger.Redenominate` and `VerifyConservation()` stay exact. |
| **Balance KPI Envelope Breach (`p90` Net Worth Inflation)** | High | Over-generous trust funds or parental gifts pushing Balanced `p90` above `BALANCE_METHODOLOGY_RESEARCH.md` ceilings. | Trust funds restricted to top `~1.8%` (`affluent` 8% / `ultra_wealthy` 65%), strictly above `p90`; parental wealth capped at `450x` annual wage and split across `1 + sibCount` heirs in `v0.13.3`. |
| **Pre-`v0.10.2` Save Deserialization Failure** | High | Loading older snapshots lacking `FamilyWealthClass`, `TrustFunds`, or `GDPPerCapitaUSD`. | All new fields carry `omitempty`; helper `NormalizeFamilyWealthClass(pc.FamilyWealthClass, pc.StartingWealthTier)` maps legacy tiers cleanly; zero breaking changes to `EnrollEducationPayload.UseLoan`. |

### 6.4 Release Mapping

| Release | Scope Delivered | Primary Files |
| :--- | :--- | :--- |
| **`v0.10.2`** *(Core Foundation — RTM #55)* | 5-tier `FamilyWealthClass` sampler (`GDPPerCapitaUSD`, `WealthGini`, `WealthParetoAlpha`, `ChildLabourRate`); real SFC parental net worth (`Cash/Bonds/Equities/PrimaryHome`) & pack `CareerComponent` occupations in `spawnBirthFamily`; co-parent housing split & Age-65 retirement; `checkCapitalVisibility` active-actor guard; `TrustFundAccount` (`family_endowment`, `KindPool` escrow, conservative yield, `18/21/25`, stipulations + Age-30 failsafe); `[U]` Modal `Pay via Parents` (`100%` / `50%` co-pay); Age `12–17` parent-funded allowance + Age-18 coming-of-age gift bug fix + Age `18–24` student living allowance; `family_poverty_work_pressure` dilemma + `teen_part_time` side-hustle hook; `[3] People` / `[i]` Drawer / `[1] Life` / `[U]` Modal UI projections & bilingual EN/RU keys. | `internal/statsdb/samplers.go`, `internal/domain/modern/{components,education}.go`, `internal/sim/{bootstrap,commands_education,queries_education,queries}.go`, `internal/systems/{household,accounting,social,events}/system.go`, `internal/tui/{education_modal,views_v01b,drawer,model}.go`, `packs/modern-2026/{geography,storylets,locale/*}.yaml` |
| **`v0.13.3`** *(Full Estate & Dynasty Trust Integration)* | Parental death triggers real estate settlement distributing parents' accumulated SFC cash + bonds + equities + family home under national `ForcedHeirship` & `EstateExemptionUSD` across surviving spouse & children; unifies `Kind: "minor_guardianship"` trusts into `PersonComponent.TrustFunds`; player-created trusts for own children (`CmdCreateChildTrust`). | `internal/sim/commands_social.go`, `internal/systems/{household,social}/system.go` |
| **`v0.15.1` / `v0.16.1`** *(Cross-System Hooks)* | `v0.15.1`: Age-12+ Youth Pocket-Money Shop spends real parent-funded youth allowance (`ParentID -> ActorID`). `v0.16.1`: replaces approximated `WelfareShield` in `family_poverty_work_pressure` with exact 186-country `CountryTaxProfile.WelfareTier`. | `internal/tui/items_view.go`, `internal/systems/events/system.go` |
| **`v0.19.0`** *(Schema v3 ETL)* | Persists empirical per-country `wealth_pareto_alpha` column in `worlddata.sqlite` v3 and enforces zero-drift `packcheck` parity against `geography.yaml`. | `internal/storage/{worlddata,fullearth}.go`, `tools/ingest`, `packs/packcheck.go` |

### 6.5 Verification & CI Contract

1. **SFC Conservation & Determinism Gate:**
   - `TestSpawnBirthFamilySFCAndClassDistribution`: across `N = 2,000` seeded births in `USA`, `DEU`, `JPN`, `TUR`, `NGA`, `COD`, assert `ws.Ledger.VerifyConservation() == nil`, zero `$0` adult parents in non-poverty tiers, empirical class frequencies within `±2.5%` of Section 2.2 targets, and exact `TestDeterminism -count=5` hash equality.
2. **Trust Fund Escrow, Yield, Stipulation & Redenomination Tests:**
   - Verify `TrustEscrowID` balance compounds strictly via `TreasuryID -> EscrowEntityID`, rescales cleanly under `EventCurrencyRedenominated`, blocks early disbursement, holds at `stipulation_pending` when `bachelors_degree`/`clean_record` is unmet, unlocks in full upon meeting stipulation, and executes `50%/50%` Age-30 alternate settlement with `VerifyConservation() == nil`.
3. **Parental Tuition & Living Allowance Tests:**
   - Test `parents_full` (affluent/ultra-wealthy + low-tuition DEU middle-class), `parents_copay` + `UseLoan: true` (`50%` split), rejection on `Age > 25` / `Strength < 50` / `L_avail < 1.5x` / `ParentTuitionGrantsUsed >= 2`, zero debit on failed admission roll, Age-18 coming-of-age gift preservation when teen holds positive cash, and automatic student allowance pause upon full-time employment.
4. **Youth Poverty & Teen Work Tests:**
   - Verify `family_poverty_work_pressure` never triggers for solvent `middle_class+` households, fires proportionally to `ChildLabourRate` in `NGA` vs `DEU`/`USA`, remits `60%` to living parents via SFC transfer, applies `-35%` school `Edu` drag + `+14 BW`, and auto-clears cleanly at Age 18.
5. **UI, Pack & Balance Gates:**
   - `go test -race ./...`, `packcheck` EN/RU key parity, `layout_test` (`80x24` and `120x36` zero clipping on `[3] People` and `[U]` Modal Step 3), and `tools/balance -mc -seeds 200 -strict` confirming all 7 archetypes remain inside locked `p10/p50/p90` KPI envelopes.

---

## 7. Open Alignment Questions (3 Decisions Before `v0.10.2` Implementation)

1. **Custom Sandbox Family Class Control:** Should the Custom Sandbox Launch Screen expose an explicit `Family Background` selector (`Random / Extreme Poverty / Working Class / Middle Class / Affluent / Ultra-Wealthy`), or infer it silently from `StartingCashUSD`? *(Recommended: expose explicit selector defaulting to `Random`, giving sandbox players direct roleplay control over trust-fund vs. poverty starts.)*
2. **Parental Tuition Repayment vs. Gift Semantics:** Should `Pay via Parents` always be a non-repayable family gift (with `+3` parent Trust and a `2`-degree lifetime cap), or should `middle_class` co-pay optionally create a `$0`-interest informal family loan? *(Recommended: non-repayable gift for simplicity and empirical alignment with Sallie Mae/EUROSTUDENT family support, reserving loans strictly for institutional `DeferredStudentLoan`.)*
3. **Trust Fund Visibility Before Unlock ("Fog of Wealth"):** Should a character born with a `TrustFundAccount` see the exact trust balance and unlock stipulation from Age `0`, or discover it cleanly at Age `16` (high school graduation / university planning beat) so early childhood stays uncluttered? *(Recommended: reveal at Age `16` via a dedicated Chronicle milestone—or immediately on adult starts—so players can factor it into university planning at Age 17–18 without cluttering Ages `0–15`.)*

---

## Sources

- Board of Governors of the Federal Reserve System (2023). *Changes in U.S. Family Finances from 2019 to 2022: Evidence from the Survey of Consumer Finances*: https://www.federalreserve.gov/publications/files/scf23.pdf
- Feiveson, L., & Sabelhaus, J. (2018). *How Does Intergenerational Wealth Transmission Affect Wealth Concentration?*, FEDS Notes, Board of Governors of the Federal Reserve System: https://doi.org/10.17016/2380-7172.2209
- European Central Bank, Household Finance and Consumption Network (HFCN, July 2023). *Household Finance and Consumption Survey: Results from the 2021 wave*, ECB Statistics Paper Series No. 46: https://www.ecb.europa.eu/pub/pdf/scpsps/ecb.sps46~3563bc9f03.en.pdf
- World Inequality Lab (2022–2025). *World Inequality Database (WID.world)* & *World Inequality Report 2022*: https://wid.world
- Vermeulen, P. (2018). *How Fat is the Top Tail of the Wealth Distribution?*, *Review of Income and Wealth*: https://doi.org/10.1111/roiw.12279
- World Bank (2024). *Poverty, Prosperity, and Planet Report 2024: Pathways Out of the Polycrisis* (and 2021-PPP `$3.00/day` PIP update): https://doi.org/10.1596/978-1-4648-2123-3
- Sallie Mae & Ipsos (2025). *How America Pays for College 2025*: https://www.salliemae.com
- EUROSTUDENT Consortium (2024). *Social and Economic Conditions of Student Life in Europe: EUROSTUDENT 8 Synopsis of Indicators 2021–2024*: https://doi.org/10.3278/6001920ew (Database: https://db.eurostudent.eu/)
- OECD (2024). *Education at a Glance 2024: OECD Indicators*: https://doi.org/10.1787/c00cad36-en
- International Labour Organization (ILO) & UNICEF (2025). *Child Labour: Global Estimates 2024, Trends and the Road Forward*: https://data.unicef.org/resources/child-labour-global-estimates-2024-trends-and-the-road-forward/ and https://researchrepository.ilo.org/
