# Worldline Empirical Probability Calibration Audit (`v0.16.0`)

- **Audit Baseline:** `v0.6.0` codebase (`internal/statsdb`, `internal/domain/modern`, `internal/systems/*`, `internal/sim`, `internal/storage`, `packs/modern-2026`, `tools/ingest`)
- **Planned Scope Audited:** Roadmap `v0.8.0`–`v0.15.0` systems (Higher-Ed Majors/Careers, Migration/Visas, Relationships/Fertility, Health/Habits, Macro/Credit Cycles, Crime/Justice, Natural Hazards)
- **Objective:** Catalog every live and planned probabilistic roll and transition rate in Worldline, benchmark each parameter against authoritative open-data ranges, flag uncalibrated placeholders and dead parameters, and specify the `v0.16.0` calibration contract.

---

## 1. Executive Summary & Critical Audit Findings

An exhaustive sweep of Worldline's simulation engine identified **37 distinct stochastic rolls, distributions, and transition mechanics** (26 live, 11 planned). While macro-demographic birth weighting (`statsdb.AliasTable`), wage Log-Normal Gini inversion (`statsdb.SampleStartingWage`), and residential rental vacancy shocks (`business.System`) align closely with empirical data, 9 critical calibration gaps exist:

1. **Zero Baseline Involuntary Layoffs & Dead YAML Field:** `packs/modern-2026/careers.yaml` defines `layoff_risk` (`0.01`–`0.05`) on all 24 roles, but `modern.LayoffHazard` (`internal/domain/modern/education.go`) never reads it and returns `0.0` whenever `firmDistress < 2 && unemp < 0.10`. U.S. BLS JOLTS 2024–2025 monthly nonfarm layoffs average **1.0%–1.2%/mo** (`~12%–14%/yr`) even at ~4% unemployment.
2. **Unrealistic Promotion Velocity & Missing Pyramid Bottleneck:** `modern.PromotionChance` yields **22%–90%/yr** (`34%–75%/yr` typical with degree match) identically across L1 through L5 with a positive tenure slope (`+0.4%/mo`). Empirical payroll data (ADP Research Institute) places annual managerial promotion rates at **5.5%–7.3%/yr**, and BLS NLSY/CPS studies confirm negative duration/age dependence.
3. **100% Deterministic School & Degree Completion (Zero Dropout):** Primary, secondary, and all 4 tertiary degrees have **0% attrition** once enrolled (`household/system.go`). OECD bachelor's non-completion is **~30%** (U.S. NCES 6y **36%–40%**) and CGS 10-year PhD attrition is **~43%**.
4. **Flat Additive Wealth Penalty Breaks OECD Compulsory K–12 Schooling:** `PrimaryEnrollChance` (`-0.12` bottom wealth) and `SecondaryEnrollChance` (`-0.14`) drop low-income U.S./DEU/JPN/SGP enrollment to **80.8%–87.4%**, contradicting near-universal OECD compulsory schooling (`>97%`).
5. **Startup Survival Mismatch:** `start_business` applies a single `[25%, 92%]` launch roll followed by **0% involuntary closure risk** (`DistressStreak` never liquidates player firms). BLS BED and Eurostat report **78%–82% 1-year survival** and **45%–51% 5-year survival**.
6. **Tax Audit & Trial Acquittal Odds Are Order-of-Magnitude Inverted:** Liquid wealth `>= $2M` faces **30%/yr + 60%/mo** audits versus IRS Data Book coverage of **0.9%/yr** (`$1M–$5M`), **3.9%/yr** (`$5M–$10M`), and **6.6%/yr** (`$10M+`). `legal.ComputeTrialAcquittalOdds` grants **35%–90% acquittal** versus **85%–90% conviction** in U.S. federal prosecutions (BJS FJSP) and **66%–76%** in state felony courts.
7. **Homicide Rate Conflated With Crime Victimization & Country-Level Seismic Index:** `CrimeRatePer100K` (unused) stores UNODC homicide rates (`0.2–19.5 / 100k`), orders of magnitude below violent/property victimization (`BJS NCVS: 22.5–23.3/1k violent, 102–118/1k property`), and country-level `SeismicHazard` assigns NYC the same risk as San Francisco.
8. **Core Country Data Drift (`geography.yaml` vs `worlddata.sqlite` v2) & Dead Fields:** Core 6 countries diverge across `geography.yaml` and `fullearth.go` (e.g., TUR tertiary `0.56` vs `0.78`; NGA unemployment `0.13` vs `0.055`, LE `61.5` vs `55.4`). `SectorDef.Volatility` (`sectors.yaml`) is ignored in `markets/system.go` (hardcoded `SD = 0.022`); `IllnessRiskMult`, `SeismicHazard`, and `CrimeRatePer100K` are unconsumed.
9. **Linear Additive `statsdb.ComputeOdds` Distortion:** Summing raw probability deltas and clamping `[0.05, 0.95]` breaks low-base-rate hazards (`<5%`) and distorts tail probabilities.

---

## 2. Master Calibration Inventory (37 Mechanics)

| # | Domain | Mechanism / Symbol | Cadence | Current Worldline | Empirical Benchmark | Status |
| ---: | :--- | :--- | :--- | :--- | :--- | :---: |
| 1 | Labor | Job Application Hiring (`apply_job`) | 1m action | `Base 0.55`, weak linear recession delta | Monthly U->E `40%–45%` growth / `10%–25%` recession (BLS CPS/Shimer) | `UNCALIBRATED` |
| 2 | Labor | Annual Rung Promotion (`PromotionChance`) | Annual | `22%–90%/yr` flat across L1–L5, `+0.4%/mo` tenure | Managerial promo `5.5%–7.3%/yr` (ADP); declines by rung/tenure (NLSY) | `UNCALIBRATED` |
| 3 | Labor | Monthly Layoff Hazard (`LayoffHazard`) | Monthly | `0%` when healthy (`distress<2 && unemp<0.10`) | BLS JOLTS nonfarm layoffs `0.9%–1.2%/mo` (`~12%–14%/yr`) | `UNCALIBRATED` |
| 4 | Labor | Role Layoff Risk (`CareerDef.LayoffRisk`) | — | `0.01–0.05` in `careers.yaml` | Sector-stratified JOLTS layoffs (`0.3%–2.5%/mo`) | `DEAD` |
| 5 | Labor | AI Firm Bankruptcy Layoff | Monthly | Liquidation at `DistressStreak >= 4` | BLS BED establishment exit `~8%–10%/yr` | `PARTIAL` |
| 6 | Labor | Career Opportunities | Quarterly | Pacing-tuned spawn & acceptance rolls | Gameplay pacing | `UNCALIBRATED` |
| 7 | Education | Primary Enrollment (`PrimaryEnrollChance`) | Age 6 | Flat `-0.12` bottom wealth -> OECD `86%–87%` | UNESCO UIS; OECD bottom quintile `>97%` | `PARTIAL` |
| 8 | Education | Secondary Enrollment (`SecondaryEnrollChance`) | Age 12 | Flat `-0.14` bottom wealth -> OECD `81%–85%` | UNESCO UIS; OECD compulsory `>97%` | `PARTIAL` |
| 9 | Education | School Completion / Dropout | Age 12/18 | `100%` completion (`0%` dropout) | OECD EAG 2024: `12%` women / `15%` men lack upper-sec | `UNCALIBRATED` |
| 10 | Education | Degree Admission (`DegreeAdmissionOdds`) | Action | Voc `78%`, BS `62%`, MBA `52%`, PhD `44%` | NCES 4y US avg `73%`; weak country supply scaling | `PARTIAL` |
| 11 | Education | Degree Completion / Dropout | Annual | `100%` graduation (`0%` dropout) | OECD BS `70%` (`+3y`); NCES 6y `60%–64%`; CGS 10y PhD `57%` | `UNCALIBRATED` |
| 12 | Business | Startup Launch Odds (`start_business`) | Launch | `25%–92%` one-time roll | BLS BED 1y `78%–80%`; Eurostat 1y `80%–82%` | `PARTIAL` |
| 13 | Business | Ongoing Business Survival | Monthly | `0%` involuntary failure | BLS BED 5y `50%–51%` (`10y 34%–35%`); Eurostat 5y `45%–46%` | `UNCALIBRATED` |
| 14 | Business | Micro-Venture & Co-Founder | Action | Uses `childLabour` proxy for spawn weight | Replace with ILOSTAT informal employment share | `UNCALIBRATED` |
| 15 | Business | Rental Vacancy Shock | Monthly | `8.15%` steady-state at `u = 4.1%` | US Census HVS `6.6%–7.6%` (adjust intercept `0.03 -> 0.022`) | `CALIBRATED` |
| 16 | Credit | Mortgage & Consumer Default | Monthly | Deterministic cash shortfall; no cards/loans | Fed RRE `1.1%–1.2%`, consumer `2.6%–2.8%`, cards `3.0%–3.2%` | `PLANNED` |
| 17 | Health | Age-Specific Mortality Curve | Monthly | `0%` stochastic death; linear post-`LE-15` wear | WHO GHO age-specific Gompertz-Makeham `q_x` | `UNCALIBRATED` |
| 18 | Health | Acute Illness, Injury & Chronic Disease | Monthly | `IllnessRiskMult` unused; no morbidity | CDC flu `~8.8%/yr`, NHIS injury `12%–13%/yr`, AHA HTN `22%–75%` | `PLANNED` / `DEAD` |
| 19 | Health | Burnout Prevalence & Triggers | Monthly | `3m` overload + high monthly storylet weights | Gallup `29%` frequent burnout; Eurofound `28%` exhaustion | `PARTIAL` |
| 20 | Health | Smoking, Alcohol & Relapse | Monthly | Not implemented | WHO tobacco `~20%`, AUD `~7%`; Month-1 quit relapse `75%–80%` | `PLANNED` |
| 21 | Demo/Rel | Marriage & Spontaneous Divorce | Action/Yr | `100%` deterministic; `0%` spontaneous divorce | OECD CMR `4.3` avg (`6.0` US, `4.0–4.5` DEU); CDR `1.6–2.7/1k` | `PLANNED` |
| 22 | Demo/Rel | Age-Specific Fertility (`have_child`) | Action | `100%` deterministic ages `18–58` | UN WPP ASFR peaks `25–34` / `20–29`, near-zero `45–49` | `PLANNED` |
| 23 | Migration | International Visa Approval | Action | `100%` deterministic border crossing | Schengen `~85%` avg, US F-1 `60%–70%`, US H-1B `>85%` post-lottery | `PLANNED` |
| 24 | Compliance | High-Wealth Tax Audit (`>=$2M`) | Annual/Mo | `30%/yr` fee + `60%/mo` critical storylet | IRS TY2021: `0.9%` (`$1M–$5M`), `3.9%` (`$5M–$10M`), `6.6%` (`$10M+`) | `UNCALIBRATED` |
| 25 | Justice | Criminal Trial Acquittal | Indictment | `35% / 57% / 79%` acquittal (cap `90%`) | BJS federal conviction `85%–90%`; state felony `66%–76%` | `UNCALIBRATED` |
| 26 | Crime | Victimization & Clearance Risk | Monthly | Unused; conflates homicide with victimization | BJS NCVS violent `22.5–23.3/1k`, prop `102–118/1k`; FBI clearance `43.8%/15.9%` | `PLANNED` / `DEAD` |
| 27 | Hazards | Seismic & Flood Hazard | Monthly | Country-level index; flood absent | Tokyo M7 `3.94%/yr`, Istanbul M>7.3 `1.43%–2.10%/yr`, SF `3.9%+/yr`; floods #1 EM-DAT | `PLANNED` / `DEAD` |
| 28 | Birth | Birth Location Weighting (`AliasTable`) | Launch | Exact `uint64` Vose Alias (`annual_births`) | World Bank / UN WPP birth shares | `CALIBRATED` |
| 29 | Birth | Starting Wage (`SampleStartingWage`) | Launch | Log-Normal Gini inversion | Exact theoretical Gini–Log-Normal relation | `CALIBRATED` |
| 30 | Birth | Starting Wealth Mixture | Launch | 3-part mixture + Pareto tail `alpha 1.35–2.20` | Tail plausible; Age-18 quantiles need SCF/HFCS validation | `PARTIAL` |
| 31 | Birth | Hidden RPG Attributes & Congenital | Birth | `N(10, 2.8)`, `h^2 = 0.75` inheritance | RPG design distribution (explicitly non-epidemiological) | `PARTIAL` |
| 32 | Macro | GDP / CPI / Unemp / FX Shocks | Monthly | Dampened Gaussian AR(1) | Needs fat-tailed crisis regime (`v0.13.0`) | `PARTIAL` |
| 33 | Markets | Equity Return Noise & Sector Vol | Monthly | Hardcoded `SD = 0.022` (`7.6%/yr`); YAML vol dead | Developed equity vol `~14%–18%/yr` (`~0.040–0.052/mo`) | `UNCALIBRATED` / `DEAD` |
| 34 | Politics | Election Noise & Lobbying Odds | 48m/Act | `N(0, 0.12)` & linear lobby odds | Gameplay abstraction | `UNCALIBRATED` |
| 35 | Tech | Tech Wave Maturity Jitter | Monthly | `0.0085 + U(0, 0.0035)` (~8–10y) | Gameplay pacing | `PARTIAL` |
| 36 | Events | QBN Storylet Monthly Polling | Monthly | `weight` rolled monthly (`0.25/mo -> 96.8%/yr`) | Author in `annual_rate` -> `AnnualToTickHazard` | `UNCALIBRATED` |
| 37 | Social | Peer Trait & City Bootstrap | Launch | Uniform traits & cities | Gameplay bootstrap | `UNCALIBRATED` |

---

## 3. Core-6 Country Baseline Drift (`geography.yaml` vs `worlddata.sqlite` v2)

| Country | Primary (`yaml` / `db`) | Secondary (`yaml` / `db`) | Tertiary (`yaml` / `db`) | Child Labour (`yaml` / `db`) | Implied Low-Income Primary | Implied Low-Income Secondary |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| USA | `99.0%` / `98.5%` | `97.0%` / `95.0%` | `78.0%` / `85.0%` | `1.0%` / `0.5%` | `86.3%–86.7%` | `80.8%–82.7%` |
| DEU | `99.0%` / `99.2%` | `98.0%` / `97.0%` | `72.0%` / `74.0%` | `1.0%` / `0.4%` | `86.7%–87.1%` | `82.9%–83.7%` |
| JPN | `99.5%` / `99.5%` | `99.0%` / `98.5%` | `65.0%` / `65.0%` | `1.0%` / `0.3%` | `87.2%–87.4%` | `84.4%–84.7%` |
| SGP | `99.5%` / `99.5%` | `99.0%` / `99.0%` | `88.0%` / `90.0%` | `1.0%` / `0.2%` | `87.2%–87.4%` | `84.9%–84.7%` |
| TUR | `95.0%` / `95.5%` | `88.0%` / `86.0%` | `56.0%` / `78.0%` | `5.0%` / `4.5%` | `81.3%–81.9%` | `70.4%–72.3%` |
| NGA | `68.0%` / `68.0%` | `54.0%` / `46.0%` | `14.0%` / `12.0%` | `31.0%` / `31.0%` | `45.2%` | `21.2%–29.2%` |

---

## 4. `v0.16.0` Empirical Calibration Architecture

1. **Mathematical Primitives (`internal/statsdb/`):**
   - `ComputeLogOdds`: `p = clamp(sigmoid(logit(p0) + sum(beta_i * x_i)), p_min, p_max)` with marginal factor breakdown for Action Preview.
   - `AnnualToTickHazard`: `p_tick = 1 - (1 - p_yr)^(1 / T_yr)` enforced across layoffs, business survival, illness, mortality, tax audits, divorce, storylets, and disasters.
   - Gap-scaled school enrollment (`p = 1 - (1 - p_country) * m_wealth`) preserving `>97%` OECD K–12 low-income access and realistic developing-country wealth spreads.
2. **`worlddata.sqlite` Schema v3 (`tools/ingest/`):**
   - Countries: add `informal_emp_rate`, `layoff_epl_mult`, `crude_marriage_rate`, `crude_divorce_rate`, `asfr_curve_json`, `tobacco_prev`, `aud_prev`, `violent_victimization_rate`, `property_victimization_rate`, `life_table_qx_json`; rename `crime_rate_per_100k` -> `homicide_rate_per_100k`.
   - Cities: add `seismic_annual_prob`, `tsunami_annual_prob`, `flood_annual_prob` (true annualized Poisson probabilities).
   - Sync guard in `packcheck` eliminating `geography.yaml` vs `worlddata.sqlite` drift.
3. **Closed-Loop `N = 10,000` Empirical CI Gate (`tools/balance/`):**
   - Startup survival `[72%, 85%]` (1y) / `[42%, 56%]` (5y); healthy US annual layoffs `[8%, 16%]`; BS completion `[58%, 75%]`; PhD `[50%, 65%]`; monotonic promotion decay L1 -> L5; OECD low-wealth primary `>= 95%`; median lifespan within `±2.0y` of country `LifeExpectancy`.

---

## Sources

- U.S. Bureau of Labor Statistics (CPS, JOLTS, OEWS, BED): https://www.bls.gov | https://www.bls.gov/jlt | https://www.bls.gov/oes/ | https://www.bls.gov/bdm/bdmage.htm
- ILOSTAT: https://ilostat.ilo.org/data/bulk/
- UNESCO UIS: https://uis.unesco.org/ | https://databrowser.uis.unesco.org/
- OECD Education at a Glance & Family Database: https://www.oecd.org/education/education-at-a-glance/ | https://www.oecd.org/social/family/database.htm
- Federal Reserve Economic Data (FRED): https://fred.stlouisfed.org/ | https://fred.stlouisfed.org/series/DRALACBN
- BIS Open Data: https://data.bis.org/ | https://stats.bis.org/api/v2/data/
- World Bank Open Data API v2: https://api.worldbank.org/v2/
- WHO GHO OData API: https://ghoapi.azureedge.net/api
- UN Population Division (WPP): https://population.un.org/dataportal
- UNODC Open Data: https://dataunodc.un.org/
- BJS National Crime Victimization Survey (NCVS): https://bjs.ojp.gov/programs/ncvs
- USGS Earthquake Hazards Program: https://earthquake.usgs.gov/
- NOAA NCEI Hazard Database: https://www.ngdc.noaa.gov/hazard/
- EM-DAT (CRED): https://www.emdat.be/
- Our World in Data: https://ourworldindata.org/
