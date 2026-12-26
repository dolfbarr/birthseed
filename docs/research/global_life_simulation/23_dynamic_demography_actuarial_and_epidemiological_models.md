# Dynamic Demography, Actuarial, and Epidemiological Models: Analytical Audit for Birthseed

**Document ID:** `23_dynamic_demography_actuarial_and_epidemiological_models.md`  
**Audit Scope:** Strictly analytical, release-agnostic technical audit of demographic, actuarial, epidemiological, reproductive, family-transition, and migration models and datasets in `/home/dolf/Projects/dolfbarr/worldline`.

---

## 1. Codebase Audit: Static, Unwired, Partial, and Missing Mechanics

Inspection of `internal/systems/health/`, `internal/systems/social/`, `internal/systems/simlod/`, `internal/systems/migration/`, `internal/systems/household/`, `internal/domain/modern/`, `internal/sim/`, `internal/storage/`, and `packs/modern-2026/world_earth.yaml` reveals a sharp structural asymmetry: Birthseed has sophisticated micro-level single-actor physiology (Vaupel Gamma frailty, McEwen allostatic load, individualized puberty/menopause, city SEIR waves, Monden multiple-birth rates), **yet almost every macro-demographic parameter is frozen at its 2026 static snapshot, multiple ingested actuarial/fertility tables are never read by any simulation system, and core perinatal, competing-risk, and migration dynamics are absent.**

### 1.1 Critical Wiring Defects & Dead-on-Arrival Demographic Data

| Defect / Gap | Exact Codebase Proof (`file:line`) | Observed Behavior vs. Empirical Reality |
| :--- | :--- | :--- |
| **`tfr`, `asfr_curve_json`, and `life_table_qx_json` are ingested & validated but 100% UNUSED** | `packs/modern-2026/world_earth.yaml:56,59-60`; `internal/storage/worlddata.go:95-96`; `internal/sim/hydrate.go:180-184`; `packs/packcheck_world_tables.go:782-840`; `internal/domain/modern/components.go:230-345,1926-2015` | `world_earth.yaml` stores 186 country TFRs, 7-band ASFR arrays, and 19-band abridged life-table $q_x$ arrays. `CountryComponent` and `SimLODCountry` lack fields for all three; zero systems read them. |
| **Live health tick silently discards `CMNNHazardMult` and `NCDHazardMult`** | `internal/systems/health/system.go:93` vs. `internal/domain/modern/health_country.go:244-279,286-306` | `health/system.go:93` calls `HealthProfileForISO(...)` instead of `HealthProfileFor(*ccPtr)`. `HealthProfileForISO` assigns `CMNNHazardMult = base.IllnessRiskMult` and `NCDHazardMult = base.IllnessRiskMult`, dropping the distinct `cmnn_hazard_mult` / `ncd_hazard_mult` values loaded from `world_earth.yaml` (e.g., `AFG`: `2.079` vs `0.8204` at `world_earth.yaml:52-53`). |
| **Zero secular demographic evolution in 100+ year runs or `1960`/`1980`/`2000` Birth Eras** | `internal/systems/simlod/system.go:53-151`; `internal/sim/birth_era_v290.go:58-115` | `simlod` evolves only GDP, CPI, policy rate, unemployment, stability, FX, and property/rent indices. `LifeExpectancy`, `Population`, `AnnualBirths`, `CrudeMarriageRate`, `CrudeDivorceRate`, `TobaccoPrev`, `AUDPrev`, `PrimaryEnrollRate`, city `Population`, `PM25AnnualUgM3`, and `WASHSafeWaterPct` never change. `ApplyBirthEra` shifts only inflation/rates/GDP growth; a 1960 character inherits 2026 life expectancy, fertility, and WASH baselines. Only menarche/voice-break apply a birth-cohort secular drift (`biology_v2160.go:54-60,114-117`). |
| **Zero organic cancer incidence; `OrganFailure` unreachable in production** | `internal/sim/commands_v2190.go:255-260`; `internal/systems/health/v2190_clinical_disability.go:196-263` | `OncologyState` is instantiated solely when the player clicks cancer screening (`0.025` flat roll)—skipping screening yields 0% cancer risk. `OrganFailureState` has dialysis/waitlist/transplant resolution code (`v2190_clinical_disability.go:232-263`) but zero production onset triggers anywhere in `internal/` outside `*_test.go`. |
| **Uniform sibling sampling ignores national TFR** | `internal/sim/bootstrap.go:1737-1738` | Protagonist siblings are drawn via `famRNG.IntN(3)` (uniform `{0, 1, 2}`) globally, ignoring `TFR` (`KOR ~0.72` vs. `NGA ~4.5`). |
| **NPC fertility & marriage ignore national ASFR/TFR/SMAM and cap kids at 2** | `internal/systems/social/npc_autonomy_v0212.go:433-438,521-529`; `internal/domain/modern/first_principles_v2190.go:457-475`; `internal/domain/modern/dynasty_v0212.go:13` | `NPCMarriageHazard` uses a universal static Gaussian centered at age `29.5` ($\sigma=8.5$) scaled by static `CrudeMarriageRate/5.5`. `NPCBirthHazard` uses a universal Gaussian centered at age `28.0` ($\sigma=6.2$) with `0.62^parity` and hard `MaxAutonomousNPCChildren = 2`. |

### 1.2 Comprehensive Domain Inventory: What Exists vs. Static vs. Missing

| Domain | Mechanism | Status | Current Implementation (`file:line`) | Structural Limitation / Gap |
| :--- | :--- | :---: | :--- | :--- |
| **Mortality** | Age-specific hazard | `STATIC` | `health.go:365,379-495`: 2-param Gompertz-Makeham $\lambda + \alpha e^{0.09x}$ with Vaupel frailty $Z_i \sim \Gamma(4,0.25)$ (`first_principles_v2190.go:14-31`) & Strehler-Mildvan wear (`first_principles_v2190.go:191-202`) | Unisex (zero `BiologicalSex` gap); globally fixed $\beta=0.090$; zero infant Siler/Weibull term (grossly understates LMIC $q_0$: `lambda <= 0.0042` vs `AFG q_0 = 0.1386`); zero young-adult accident hump; zero Lee-Carter $k_t$ time drift; ignores `life_table_qx_json`. |
| **Mortality** | Cause-of-death attribution | `PARTIAL` | `health.go:508-546` (`PickDeathCauseKey`) | Deterministic priority `if/else` waterfall applied *after* a single aggregate death roll—not competing-risk multinomial draw proportional to cause-specific hazards $h_c / \sum h_k$. |
| **Mortality** | War, pandemic, heatwave mortality | `PARTIAL` | `hazards_env_v2150.go:220-248` (wars); `v2190_clinical_disability.go:12-43` & `first_principles_v2190.go:69-175` (city SEIR) | Wars shock CPI/FX/draft only, not civilian/excess mortality $k_t$. SEIR waves multiply acute morbidity (`SEIRMorbidityMult <= 2.8x`) with zero age/comorbidity-stratified IFR and zero inter-city spatial diffusion. |
| **Epidemiology** | Multi-state NCD & exposures | `PARTIAL` | `health/system.go:514-690` (3 sequential channels); `clinical_v2190.go`; `habits.go:346-396`; `hazards_env_v2150.go:167-210` | No unified Cox PH or continuous-time Markov transition matrix; no BMI/metabolic trajectory; no smoking pack-years (only `ExposureMonths`, smoking omitted from `HabitMortalityExtRiskMult`); no alcohol g/week; no ACEs (0–10); occupational risk is a 3-track injury dummy (`health/system.go:584`); no HAQ-scaled NCD case-fatality; `PM25` & `WASH` frozen at 2026 static country switch (`hazards_env_v2150.go:51-159`). |
| **Epidemiology** | Geriatric frailty & dementia | `PARTIAL` | `elder_care_v130.go:399-466` (`RollElderAutonomyAnnual`) | Annual age-step (`65/75/85`) 3-tier `MobilityTier` & `CognitiveTier` progression; no country-level dementia/HALE transition or vascular/education protective covariates. |
| **Reproduction** | Fecundability & menopause | `PARTIAL` | `biology_v2160.go:142-334`; `relationships_v122.go:296-311` | Individualized menarche, menopause/POI, and surgical menopause exist (`biology_v2160.go`), but underlying `ageFecundabilityFactor` is a 5-step piecewise constant (`18-29: 1.0`, `30-34: 0.773`, `35-39: 0.500`, `40-44: 0.227`, `45-48: 0.045`). |
| **Reproduction** | Miscarriage & stillbirth | `MISSING` | `expanded_v122.go:433-530` | **100% live-birth certainty** once conceived (`PregnancyMonthsLeft` counts `9 -> 0` with zero spontaneous loss/stillbirth). Word `miscarriage` exists only in `internal/chronicle/classify.go:509`. |
| **Reproduction** | Maternal mortality (MMR) | `MISSING` | `reproduction_v132.go:97-111`; `expanded_v122.go:552-558` | `DeliveryComplicationProb` is country/healthcare-agnostic and only deducts `-8 HP / +10 Stress`; maternal death is impossible even in `NGA`/`SSD` HOP regimes. |
| **Perinatal** | Neonatal/infant mortality & congenital anomalies | `MISSING` / `PARTIAL` | `health/system.go:514`; `disability_v2190.go:159-276`; `clinical_v2190.go:240-260`; `multiples_v2160.go:65-167` | Morbidity skipped for `AgeYears < 1` (`health/system.go:514`); newborns spawn at `HP=94` with near-zero Gompertz $q_0$. Down syndrome, sickle cell, sensory/CP, and Monden multiples exist; CHD (~7.2–10/1,000), NTDs, and preterm/LBW neonatal hazards are missing. |
| **Family** | Marriage, divorce & widowhood | `STATIC` / `MISSING` | `conflicts_v121.go:139-146`; `npc_autonomy_v0212.go:191-675`; `household/stress_strain.go:314-425` | Zero secular drift in SMAM or cohabitation; zero duration-dependent divorce hazard (inverted-U); `CrudeDivorceRate` only scales workaholism strain (`conflicts_v121.go:143`); autonomous NPCs **never divorce**; zero Widowhood Effect excess mortality surge on bereaved spouses (stress/PTSD for active actor only). |
| **Household** | Multigenerational dissolution | `MISSING` | `npc_autonomy_v0212.go:265-305`; `bootstrap.go:1737-1840` | Static birth-family spawn & static `CoResidenceBias` typology threshold; no secular nuclearization/elder-alone trend driven by urbanization, GDPpc, or pension floor. |
| **Migration** | Internal & international gravity flows | `MISSING` | `npc_autonomy_v0212.go:140-189` (`pickAutonomousRelocCity`); `internal/systems/migration/system.go` | Autonomous relocation selects uniformly at random across alive cities (`0.72` domestic / `0.28` abroad) with zero wage ratio, population mass, distance decay, diaspora network, visa friction, or conflict/climate push. City/country populations never update. |

---

## 2. Missing Mathematical & Stochastic Models for 100+ Year Dynamics

### 2.1 Discrete Monthly Hazard Conversion & Competing-Risks Foundation

All continuous-time hazard intensities $h_k(t) \ge 0$ ($\text{yr}^{-1}$) over a discrete monthly tick $\Delta t = 1/12\text{ yr}$ MUST obey exact exponential survival rather than linear approximation ($h_k \Delta t$), especially when multiple hazards compete within the same tick (avoiding order-dependent sequential roll bias currently present in `health/system.go:514-765`).

Let $H(t) = \sum_{k=1}^{K} h_k(t)$ be the total instantaneous exit intensity across $K$ mutually exclusive competing events (e.g., cause-specific deaths or multi-state disease transitions). The probability of **any** event occurring in $[t, t+\Delta t)$ and the **exact competing-risk multinomial probability** of specific cause $k$ occurring first are:

$$
P_{\text{any}}(\Delta t) = 1 - \exp\!\big(-H(t)\,\Delta t\big), \qquad
p_k(\Delta t) = \frac{h_k(t)}{H(t)}\Big(1 - \exp\!\big(-H(t)\,\Delta t\big)\Big), \qquad
p_0(\Delta t) = \exp\!\big(-H(t)\,\Delta t\big)
$$

where $\sum_{k=0}^K p_k(\Delta t) = 1$ identically. For a single deterministic PRNG draw $u \sim \mathcal{U}(0,1)$: if $u < p_0$, no transition occurs; otherwise select the unique $k$ satisfying $\sum_{j=0}^{k-1} p_j \le u < \sum_{j=0}^{k} p_j$. This guarantees **permutation invariance** across causes and eliminates double-counting when $H(t)\Delta t$ is large (e.g., advanced age $x > 95$, Stage-4 cancer, or acute pandemic/war shocks).

---

### 2.2 Dynamic Mortality & Longevity (Siler + Lee-Carter + Brass Logit)

#### A. Sex-Stratified Siler–Heligman-Pollard Age-Hazard Law
Replace unisex 2-parameter Gompertz-Makeham (`health.go:365-424`) with the **5-parameter Siler (1979) competing-hazard mortality law** augmented by an optional young-adult external/accident hump (Heligman-Pollard term) stratified by biological sex $s \in \{F, M\}$:

$$
h_{c,s}(x, t) = \underbrace{a_{1,c,s}(t)\,e^{-b_{1,c,s} x}}_{\text{Infant/childhood decay}} + \underbrace{a_{2,c,s}(t)}_{\text{Makeham background}} + \underbrace{D_{c,s}(t)\,\exp\!\Big(-E_{c,s}\big(\ln x - \ln F_{c,s}\big)^2\Big)}_{\text{Young-adult accident/violence hump }(x \ge 10)} + \underbrace{a_{3,c,s}(t)\,e^{b_{3,c,s} x}}_{\text{Gompertz senescence}}
$$

- **Infant mortality alignment:** $a_1 \approx 0.002\text{–}0.008$ (HIC) up to $0.06\text{–}0.16$ (high-mortality LMIC/conflict states), $b_1 \approx 1.2\text{–}2.5\text{ yr}^{-1}$, accurately reproducing neonatal ($q_0$), post-neonatal, and under-5 ($_{5}q_0$) curves without distorting adult Makeham $\lambda$.
- **Senescence slope:** $b_{3,F} \approx 0.092\text{–}0.105\text{ yr}^{-1}$, $b_{3,M} \approx 0.085\text{–}0.095\text{ yr}^{-1}$ (sex differential in $e_0$ of $+4.5\text{ to }+7.0\text{ yr}$ globally, up to $+10\text{ yr}$ in Eastern Europe/CIS).
- **Accident hump:** Peaks at $F_{M} \approx 21\text{–}24\text{ yr}$ ($D_M \approx 0.0004\text{–}0.0035$, higher in high-homicide/traffic-fatality regions), $E \approx 8\text{–}12$.
- **Old-age Kannisto plateau ($x > 85$):** To prevent unrealistic super-exponential collapse past age 95, logistic-dampen the senescence term: $h_{\text{sen}}(x) = \frac{a_3 e^{b_3 x}}{1 + \psi a_3 e^{b_3 x}}$ ($\psi \approx 0.5\text{–}1.2$, bounding asymptotic annual hazard near $\sim 0.7\text{–}1.0\text{ yr}^{-1}$).

#### B. Lee-Carter (1992) Secular Mortality Drift & Acute Shocks
To make life expectancy rise realistically over 100+ years (and drop during wars, pandemics, opioid crises, or heatwaves), evolve the log central death rate $m_{x,t,s}$ per country $c$ via the **coherent Li-Lee / Lee-Carter decomposition**:

$$
\ln m_{x,t,c,s} = a_{x,c,s} + b_{x,s}\,k_{t,c,s} + \epsilon_{x,t,c,s}, \qquad \sum_x b_{x,s} = 1,\quad \sum_t k_{t,c,s} = 0
$$

with annual stochastic drift + mean-reverting convergence to a global frontier $K_t$ (preventing cross-country divergence over 100+ years, per Li & Lee 2005) and exogenous shock jumps:

$$
K_t = K_{t-1} + d_{\text{global}} + \sigma_K \eta_t, \qquad
k_{t,c,s} = \rho_c\,k_{t-1,c,s} + (1-\rho_c)\big(K_t + \Delta_{c,s}^{\text{struct}}(t)\big) + \sigma_{k,c}\,\varepsilon_{t,c} + \Delta k_{t,c}^{\text{shock}}
$$

- **Empirical drift ranges (HMD / UN WPP 2024):** $d_{\text{global}}$ corresponds to $\sim 1.5\%\text{–}2.2\%\text{ yr}^{-1}$ secular mortality decline at adult ages (translating to $\approx +0.18\text{ to }+0.25\text{ yr}$ of $e_0$ gain per calendar year in frontier economies, faster catch-up $+0.35\text{ to }+0.55\text{ yr/yr}$ in LMICs during epidemiological transition).
- **Shock vector $\Delta k_{t,c}^{\text{shock}}$:**
  - *Pandemic:* $\Delta k > 0$ weighted by pathogen IFR age-profile $b_x^{\text{pand}}$ coupled directly to `CityComponent.EpidemicSEIR.I`.
  - *Armed conflict:* $\Delta k > 0$ concentrated in young-adult male ages 15–44 (combatants) plus infant/elderly civilian infrastructure shock (coupled to `ActiveWarKind` / UCDP battle-death intensity).
  - *Opioid/deaths-of-despair wave:* localized $\Delta \ln m_{x,t}$ bump for ages 20–54 driven by prolonged unemployment + high `AUDPrev`/substance availability.
  - *Heatwave/extreme wet-bulb:* seasonal pulse concentrated in ages $65+$ and outdoor-labor cohorts.

#### C. Brass Relational Logit Life Table (Data-Sparse Country Interpolation)
For countries with sparse vital registration or rapid historical backcasting (`1960`–`2026`), map any country's survivorship $l_x$ to a regional UN WPP standard life table $l_x^{(s)}$ via **Brass's (1971) two-parameter logit transformation**:

$$
Y(x) = \operatorname{logit}\!\big(1 - l_x\big) = \frac{1}{2}\ln\!\left(\frac{1 - l_x}{l_x}\right), \qquad
Y_{c,t}(x) = \alpha_{c,t} + \beta_{c,t}\,Y^{(s)}(x)
$$

Here $\alpha_{c,t}$ controls overall mortality level ($\alpha < 0 \Rightarrow$ higher $e_0$) and $\beta_{c,t}$ controls the tilt between infant/child and old-age mortality ($\beta > 1 \Rightarrow$ steeper adult senescence relative to child mortality). Inverting gives $l_{x,c,t} = [1 + \exp(2 Y_{c,t}(x))]^{-1}$, enabling exact recovery of all 19 abridged age bands (and single-year graduation via Beers/Karup-King multipliers) from just two evolving state scalars $(\alpha_{c,t}, \beta_{c,t})$ per country.

---

### 2.3 Fertility & Demographic Transition (Hadwiger ASFR + Endogenous TFR)

#### A. Parametric Age-Specific Fertility Rate (ASFR) Schedules
Replace the uncalibrated symmetric Gaussian `NPCBirthHazard` (`first_principles_v2190.go:468`) and consume/evolve `asfr_curve_json` using the **Hadwiger (1940) 3-parameter ASFR density** (which fits unimodal modern and developing schedules with $R^2 > 0.99$, or a two-component Hadwiger mixture for bimodal adolescent + delayed-fertility populations such as USA/UK/LatAm):

$$
f_c(x, t) = \text{TFR}_c(t) \cdot \frac{b_{c,t}}{c_{c,t}}\left(\frac{c_{c,t}}{x}\right)^{3/2} \exp\!\left[-b_{c,t}^2\left(\frac{c_{c,t}}{x} + \frac{x}{c_{c,t}} - 2\right)\right], \qquad x \in [15, 49]
$$

- **Parameter interpretation:** $c_{c,t} \approx \text{MAC}_{c,t}$ (mean/modal age at childbearing, shifting secularly from $\sim 24\text{–}26\text{ yr}$ in early-transition nations to $\sim 31\text{–}33.5\text{ yr}$ in East Asia/Europe); $b_{c,t} \in [2.2, 5.5]$ controls age concentration (higher $b \Rightarrow$ narrower childbearing window).
- **Alternative (Gamma / Coale-Trussell 1974):** Where marital vs. non-marital fertility is explicitly decomposed, model marital fertility as $r(a) = M \cdot n(a)\,\exp(m\,v(a))$ where $n(a)$ is natural fertility, $v(a) \le 0$ is parity-control departure, and $m(t) \ge 0$ measures deliberate contraception/stopping intensity.

#### B. Endogenous Dynamic TFR Drift Equation
To capture both the **2020s East Asian/European ultra-low fertility collapse** (e.g., `KOR 0.72–0.75`, `CHN ~1.01`, `JPN/ITA/ESP ~1.15–1.25`) and **Sub-Saharan Africa's slower fertility transition** (`NGA ~4.5`, `ETH ~3.9`, `KEN ~3.2`), evolve national $\text{TFR}_c(t)$ annually toward an equilibrium target $\text{TFR}_c^*(t)$ via partial adjustment plus stochastic cohort shocks:

$$
\text{TFR}_c(t+1) = \text{TFR}_c(t) + \kappa_{\text{TFR}}\Big(\text{TFR}_c^*(t) - \text{TFR}_c(t)\Big) + \sigma_{\text{TFR}}\,\varepsilon_t
$$

$$
\ln \text{TFR}_c^*(t) = \theta_0 - \theta_E E_{f,c}(t) - \theta_U U_c(t) + \theta_q \ln q_{0,c}(t) - \theta_C \text{mCPR}_c(t) - \theta_H \max\!\big(0,\, H_{c}(t) - H_0\big) + \theta_P \Pi_{\text{family},c}(t) + \xi_{\text{reg}}
$$

| Covariate | Symbol | Empirical Direction & Typical Elasticity / Range | Mechanism Captured |
| :--- | :---: | :--- | :--- |
| Female mean years of schooling | $E_{f,c}(t)$ | $-\theta_E \approx -0.05\text{ to }-0.08\text{ per yr}$ | Opportunity cost of time & delayed first birth (MAC shift $+0.4\text{ yr}$ per schooling yr) |
| Urbanization share | $U_c(t) \in [0,1]$ | $-\theta_U \approx -0.45\text{ to }-0.75$ | Rural agrarian child-labor value vs. urban child-rearing cost |
| Infant mortality rate ($q_0$) | $\ln q_{0,c}(t)$ | $+\theta_q \approx +0.18\text{ to }+0.30$ | Child-survival hoarding / replacement motive (lags $q_0$ decline by 10–15 yr) |
| Modern contraception prevalence | $\text{mCPR}_c(t)$ | $-\theta_C \approx -0.60\text{ to }-1.10$ | Elimination of unwanted high-parity births |
| Housing cost overburden / price-to-income | $H_c(t)$ | $-\theta_H \approx -0.8\text{ to }-1.8$ (above $H_0=0.25$) | Captures Seoul/Tokyo/Shanghai/EU urban housing squeeze driving TFR $< 1.0$ |
| Pronatalist childcare/leave generosity | $\Pi_{\text{family},c}(t)$ | $+\theta_P \approx +0.05\text{ to }+0.15$ | Modest empirical rebound (+0.1–0.2 TFR max; never restores 2.1 alone) |

**Calibration caveat:** Unconstrained linear log-TFR regressions can collapse TFR below $0.4$ in hyper-urbanized high-income cities over 100 years; enforce an empirical soft floor $\text{TFR}_{\min} \approx 0.65$ (or parity-0 childlessness cap $\le 55\%$) and tie sibling-count bootstrap (`bootstrap.go:1737`) to a Zero-Inflated Negative Binomial draw parameterized by $\text{TFR}_c(t_{\text{birth}})$ (mean $\mu_{\text{sib}} = \max(0, \text{TFR}_c - 1)$ adjusted for sibship-size bias $E[N_{\text{sib}}] = \mu + \sigma^2/\mu - 1$).

---

### 2.4 Epidemiological Transition & Multi-State Competing-Risks Health

#### A. Continuous-Time Cox Proportional Hazards with Cumulative Dose-Response
For each disease/event channel $c \in \{\text{CMNN}, \text{IHD/Stroke}, \text{COPD}, \text{T2D}, \text{Cancer}_j, \text{Dementia}, \text{Injury}, \text{MH}\}$ on individual $i$ at biological age $x_i$ and calendar time $t$:

$$
h_{i,c}(t) = h_{0,c}(x_i, t, s_i)\,\cdot Z_i^{\gamma_c}\,\cdot \exp\!\Big(\boldsymbol{\beta}_c^\top \mathbf{X}_i(t)\Big)
$$

where $Z_i \sim \Gamma(k, 1/k)$ is individual Vaupel frailty (`first_principles_v2190.go:14`), and $\mathbf{X}_i(t)$ tracks **continuous cumulative exposure state** (currently missing or coarsened to binary flags in `health/system.go` and `habits.go`):

| Exposure Covariate | Dynamic State Equation | Empirical Hazard / Dose-Response Shape | Primary Anchor |
| :--- | :--- | :--- | :--- |
| **Smoking Pack-Years ($PY_i$)** | $PY_{t+1} = PY_t + \frac{\text{packs/day}}{12}$; cessation decays excess log-HR with half-life $\sim 7\text{–}10\text{ yr}$ (CVD faster, ~3–5 yr; lung cancer/COPD slower, ~10–15 yr) | $\text{HR}_{\text{CVD}} \approx 1.8\text{–}2.5$, $\text{HR}_{\text{COPD}} \approx 4.0\text{–}10.0$, $\text{HR}_{\text{LungCa}} \approx 1 + 0.35\,PY_i^{0.85}$ (up to $15\text{–}25\times$ at $40+\,PY$) | CDC/NCHS, Doll et al., OECD Health |
| **Alcohol Consumption ($A_i$, g/day)** | Rolling 12m + cumulative drink-years | J/linear curve: $\text{HR}_{\text{cirrhosis}} = \exp(0.032 A_i)$; $\text{HR}_{\text{injury}} = \exp(0.018 A_i)$; hypertension & cancer monotonic for $A_i > 15\text{ g/day}$ | WHO `data.who.int`, Eurostat, CDC |
| **BMI Trajectory ($B_i$, $\text{kg/m}^2$)** | $B_{t+1} = B_t + \alpha_B(\text{Diet}_i, \text{Exercise}_i, \text{Age}_i, \text{GDPpc}_c) - \delta_B(B_t - B_{\text{set},i})$ | U/J-shaped mortality minimum at $B^* \approx 22.5\text{–}24.5$; $\Delta \ln h = \beta_-(B^* - B_i)_+^2 + \beta_+(B_i - B^*)_+^2$ ($\text{HR} \approx 1.3$ at BMI 32, $\sim 1.9$ at BMI 40; $\text{HR}_{\text{T2D}} \approx 3\text{–}7\times$ for BMI $\ge 30$) | Global BMI Mortality Collaboration (Lancet 2016), CDC NHANES |
| **Ambient & Indoor PM2.5 ($P_i$, $\mu\text{g/m}^3$)** | $P_i(t) = P_{\text{city}}(t)\cdot m_{\text{filter}} + P_{\text{indoor}}(\text{CleanCook}, \text{Tier})$ | Concave GEMM / Burnett et al. exposure-response: $\Delta \ln h_{\text{resp/CVD}} = \theta_P \ln\!\big(1 + \max(0, P_i - 5)/\alpha_P\big)$ ($\text{HR} \approx 1.15\text{–}1.45$ across $10 \to 70\ \mu\text{g/m}^3$) | World Bank WDI `EN.ATM.PM25.MC.M3`, WHO `data.who.int` |
| **Occupational Hazards ($O_i$)** | Job-sector vector (silica/dust, shift-work, heavy lifting, trauma) accumulated over tenure years | $\text{HR}_{\text{COPD/cancer}} \approx 1.25\text{–}1.80$ (mining/construction/mfg); night-shift $\text{HR}_{\text{CVD/T2D}} \approx 1.15\text{–}1.25$ | ILOSTAT, U.S. BLS CFOI / SOII |
| **Adverse Childhood Experiences ($\text{ACE}_i \in \{0..10\}$)** | Accumulated at ages 0–17 (poverty, bereavement, parental AUD/incarceration, foster/instability) | $\text{ACE} \ge 4 \Rightarrow \text{HR}_{\text{depression/AUD}} \approx 2.5\text{–}4.0$, $\text{HR}_{\text{IHD/COPD}} \approx 1.5\text{–}2.0$, premature mortality $+25\%\text{–}50\%$ | CDC-Kaiser ACE Study, Felitti et al. |
| **Allostatic Load ($AL_i$) & Healthcare Quality ($\text{HAQ}_c$)** | Existing `StepAllostaticLoad` (`first_principles_v2190.go:40`) + national $\text{HAQ}_c(t) \in [0.25, 1.0]$ | $\text{HAQ}_c$ scales **case-fatality** (transition $S_3/S_4/S_5 \to S_6$) rather than just incidence: $\lambda_{\text{CFR},c} = \lambda_{\text{CFR},0}\,(1.6 - 1.1\,\text{HAQ}_c)$ | OECD Health, Eurostat avoidable mortality |

#### B. 7-State Continuous-Time Multi-State Markov Health Model
Replace independent sequential rolls (`health/system.go:514-690`) and disconnected clinical sub-structs (`v2190_clinical_disability.go`) with an explicit **7-state Markov intensity matrix** $\mathbf{Q}(x_i, t, \mathbf{X}_i)$ over states $\mathcal{S} = \{0\text{: Healthy},\; 1\text{: Risk Factor},\; 2\text{: Chronic NCD},\; 3\text{: Comorbid/Frail},\; 4\text{: Disabled (ADL)},\; 5\text{: Terminal},\; 6\text{: Dead}\}$:

$$
\mathbf{Q} = \begin{pmatrix}
-q_0 & \lambda_{01} & \lambda_{02} & 0 & \lambda_{04}^{\text{inj}} & 0 & \mu_0 \\
\rho_{10} & -q_1 & \lambda_{12} & 0 & \lambda_{14}^{\text{inj}} & 0 & \mu_1 \\
0 & \rho_{21}^{\text{rem}} & -q_2 & \lambda_{23} & \lambda_{24} & \lambda_{25}^{\text{onc/org}} & \mu_2 \\
0 & 0 & \rho_{32}^{\text{rehab}} & -q_3 & \lambda_{34} & \lambda_{35} & \mu_3 \\
0 & 0 & 0 & \rho_{43}^{\text{physio}} & -q_4 & \lambda_{45} & \mu_4 \\
0 & 0 & 0 & 0 & 0 & -q_5 & \mu_5 \\
0 & 0 & 0 & 0 & 0 & 0 & 0
\end{pmatrix}, \qquad q_r = \sum_{j \neq r} Q_{rj}
$$

- **Monthly transition matrix:** For $\Delta t = 1/12$, compute exact $\mathbf{P}(\Delta t) = \exp(\mathbf{Q}\Delta t)$ (or for a single state $r$, exact competing-risk exit $P(r \to j) = \frac{Q_{rj}}{q_r}(1 - e^{-q_r \Delta t})$ when $q_r \Delta t \ll 1$, upgrading to Padé/scaling-and-squaring matrix exponential when $q_r \Delta t > 0.15$).
- **Closes disconnected clinical paths:** Uncontrolled `diabetes_t2` / `hypertension` / `cardiovascular` ($S_2 \to S_3$) directly drives end-stage renal/cardiac `OrganFailure` ($S_3 \to S_5$), and age/exposure Cox hazards directly drive spontaneous `Oncology` onset ($S_0/S_1/S_2 \to S_2/S_5$), eliminating the screening-only cancer paradox (`commands_v2190.go:255`).
- **Omran Epidemiological Transition:** Evolve country-level burden share weights $w_{\text{CMNN}}(t), w_{\text{NCD}}(t)$ dynamically with $\ln(\text{GDPpc}_{c,t})$ and $\text{HALE}_{c,t}$:
  $$w_{\text{CMNN},c}(t) = \frac{1}{1 + \exp\!\big(\kappa_0 + \kappa_1 \ln(\text{GDPpc}_{c,t}/3000) + \kappa_2 (\text{WASH}_{c,t} - 0.70)\big)}, \qquad w_{\text{NCD},c}(t) = 1 - w_{\text{CMNN},c}(t)$$
  so low-income economies developing over 80–100 years genuinely shift from malaria/enteric/maternal dominance ($w_{\text{CMNN}} \approx 0.55\text{–}0.70$) to CVD/cancer/dementia dominance ($w_{\text{NCD}} \approx 0.85\text{–}0.92$).

---

### 2.5 Reproductive, Maternal & Perinatal Hazards

#### A. Continuous Monthly Fecundability Curve (Ages 15–50)
Replace the 5-step `ageFecundabilityFactor` (`relationships_v122.go:296-311`) with a smooth asymmetric log-logistic / Gompertz-declining fecundability function calibrated to Dunson et al. (2002) and Leridon (2004):

$$
p_{\text{conceive}}(a) = p_{\max} \cdot \left(1 - e^{-\alpha_1 (a - a_{\min})_+}\right) \cdot \frac{1}{1 + \exp\!\big(\alpha_2 (a - a_{50})\big)} \cdot \phi_{\text{meno}}(a, a_{\text{meno},i})
$$

- **Empirical anchors:** $p_{\max} \approx 0.25$ (monthly natural conception odds in peak ages 20–26), $a_{\min} \approx 14.5$, $\alpha_1 \approx 0.45$, $a_{50} \approx 38.5$, $\alpha_2 \approx 0.34$ ($\Rightarrow p(22)\approx 0.24$, $p(30)\approx 0.23$, $p(35)\approx 0.19$, $p(40)\approx 0.09$, $p(44)\approx 0.03$, $p(47)\approx 0.008$).
- **Compliance boundary caveat:** Keep macro/NPC demographic ASFR schedules covering 15–49 for national population accounting while preserving Birthseed's explicit `AgeYears >= 18` guardrail for player-facing sexual/reproductive actions (`relationships_v122.go:269`).

#### B. Gestational-Age & Maternal-Age Miscarriage / Stillbirth Hazard
Replace 100% live-birth certainty (`expanded_v122.go:433-530`) with a **J-shaped maternal-age miscarriage probability** $P_{\text{loss}}(a, n_{\text{prev}})$ anchored to Magnus et al. (2019, *BMJ*, $N > 420{,}000$ Norwegian register pregnancies):

$$
\operatorname{logit}\!\big(P_{\text{loss}}(a, n_{\text{prev}})\big) = \gamma_0 + \gamma_1 (a - 27)_+^2 + \gamma_2 (25 - a)_+^2 + \gamma_3\,\min(n_{\text{prev}}, 3) + \gamma_4\,\mathbb{I}_{\text{smoker}} + \gamma_5\,\mathbb{I}_{\text{uncontrolled\_NCD}}
$$

- **Empirical total clinically recognized loss:** $15.8\%$ ($<20$), $10.0\%$ ($25\text{–}29$, minimum $\approx 9.5\%$ at age 27), $11\text{–}12\%$ ($30\text{–}34$), $20\text{–}25\%$ ($35\text{–}39$), $35\text{–}40\%$ ($40\text{–}44$), $53.0\%$ ($\ge 45$); prior miscarriage multiplies odds by $\approx 1.5\times$ ($1$ prior), $2.1\times$ ($2$ prior), $3.9\times$ ($3+$ prior).
- **Monthly gestation distribution across Months 1–9:** Distribute $P_{\text{loss}}$ heavily into early gestation using empirical conditional loss shares $w_m$: Month 1–3 ($\approx 80\%$ of total losses, e.g., $w_1=0.35, w_2=0.30, w_3=0.15$), Month 4–5 ($w_4=0.09, w_5=0.05$), and late fetal loss / stillbirth Months 6–9 ($w_{6..9}$ summing to country-calibrated stillbirth rate: $2\text{–}4/1{,}000$ HIC vs. $18\text{–}28/1{,}000$ SSA per World Bank/UN IGME).

#### C. Maternal Mortality Ratio (MMR), Neonatal/Under-5 Mortality & Congenital Base Rates
- **Maternal Mortality Ratio ($\text{MMR}_{c,t}$ per 100,000 live births):** Per-delivery maternal fatality probability:
  $$p_{\text{mat\_death}}(c, i, t) = \frac{\text{MMR}_{c,t}}{100{,}000} \cdot \exp\!\Big(0.085(a_i - 30)_+ + 0.55\,\mathbb{I}_{\text{multiples}} + 0.65\,\mathbb{I}_{\text{uncontrolled\_HTN/CVD}} - 0.55\,\mathbb{I}_{\text{skilled\_prenatal\_care}}\Big)$$
  Anchored to WHO/UN MMEIG estimates: Norway $\approx 1\text{–}2$, EU/JPN $\approx 3\text{–}7$, USA $\approx 17\text{–}22$, Brazil/Mexico $\approx 50\text{–}70$, India $\approx 90\text{–}105$, South Sudan $\approx 692\text{–}1{,}223$, Nigeria $\approx 993$ per 100,000 live births. Dynamically decays with skilled birth attendance (`SBA`), female education, and `HAQ` over 100 years.
- **Neonatal, Post-Neonatal & Under-5 Mortality:** Remove the `AgeYears >= 1` morbidity blind spot (`health/system.go:514`). Apply an explicit Month-0 neonatal hazard ($q_{\text{neo}} \approx 0.0015\text{–}0.0035$ HIC vs. $0.025\text{–}0.042$ SSA) plus Months 1–11 post-neonatal decay ($a_1 e^{-b_1 x}$ from Siler) and preterm/low-birth-weight multiplier ($2.5\text{–}5.0\times$ for twins/triplets or maternal undernutrition/smoking).
- **Congenital Anomaly Base Rates (supplementing existing `disability_v2190.go` & `multiples_v2160.go`):**
  - *Congenital Heart Defects (CHD):* $7.2\text{–}10.0$ per $1{,}000$ live births (EUROCAT $7.2/1{,}000$; CDC $\approx 1\%$), of which $\sim 25\%$ ($\sim 2.0/1{,}000$) are critical CHDs requiring first-year surgical intervention (survival heavily gated by `HealthcareTierScore`).
  - *Neural Tube Defects (NTDs):* $0.5\text{–}0.9/1{,}000$ (fortified/HIC) vs. $1.8\text{–}3.5/1{,}000$ (low-folate LMIC).
  - *Cleft lip/palate:* $\sim 1.0\text{–}1.7/1{,}000$ (higher in East Asian/Indigenous populations).

---

### 2.6 Family, Marriage, Divorce, Widowhood & Gravity Migration Dynamics

#### A. Secular Nuptiality Drift (Coale-McNeil / Hernes Curve) & Cohabitation
Replace the static age-29.5 Gaussian `NPCMarriageHazard` (`first_principles_v2190.go:457`) with a **Coale-McNeil (1972) shifted-lognormal / double-exponential first-marriage hazard** whose location parameter $a_{0,c}(t)$ (driving Singulate Mean Age at Marriage, $\text{SMAM}_{c,t}$) and ever-married asymptote $C_{c}(t)$ evolve with female schooling $E_{f,c}(t)$, urbanization $U_c(t)$, and cultural norm index:

$$
g_{c,t}(a) = \frac{C_c(t)}{k_{c,t}}\,0.19465\,\exp\!\left[-0.174\left(\frac{a - a_{0,c}(t)}{k_{c,t}} - 6.06\right) - \exp\!\left(-0.2881\left(\frac{a - a_{0,c}(t)}{k_{c,t}} - 6.06\right)\right)\right]
$$

$$
\text{SMAM}_{c,s}(t) = a_{0,c,s}(t) + 11.36\,k_{c,t}, \qquad
\text{CohabShare}_c(t) = \operatorname{sigmoid}\!\big(\psi_0 + \psi_1\,\text{Secularism}_c(t) + \psi_2\,\mathbb{I}_{\text{CommonLaw}_c} + \psi_3 U_c(t)\big)
$$

- **Empirical ranges:** $\text{SMAM}_F$ spans $\sim 18\text{–}21\text{ yr}$ (rural Sahel/South Asia) to $\sim 31\text{–}34\text{ yr}$ (Nordics/East Asia), rising secularly by $+0.5\text{ to }+1.2\text{ yr/decade}$ during development, while lifetime never-married share $1 - C_c(t)$ rises from $<5\%$ to $20\%\text{–}35\%$ in post-industrial societies.

#### B. Marriage-Duration Log-Logistic Divorce Hazard (Protagonist & NPC)
Add an explicit **inverted-U log-logistic duration hazard** $h_D(d)$ (duration $d$ in years, $\gamma > 1$) for both active actors and autonomous NPCs (closing the zero-NPC-divorce gap in `npc_autonomy_v0212.go`):

$$
h_D(d \mid \mathbf{Z}_i, c, t) = \frac{(\gamma / \lambda_{c,t})\,(d / \lambda_{c,t})^{\gamma - 1}}{1 + (d / \lambda_{c,t})^{\gamma}} \cdot \exp\!\Big(\beta_s\,\text{Strain}_i + \beta_{\text{age}}(25 - a_{\text{mar}})_+ + \beta_{\text{fin}}\,\mathbb{I}_{\text{FinDistress}} - \beta_{\text{kid}}\,\mathbb{I}_{\text{YoungChild}} - \beta_{\text{law}}\,\text{DivorceFriction}_c\Big)
$$

- **Empirical shape:** With $\gamma \approx 1.8\text{–}2.3$ and scale $\lambda_{c,t} \approx 7\text{–}14\text{ yr}$, the annual hazard rises steeply across years 1–3, peaks at $d^* = \lambda(\gamma - 1)^{1/\gamma} \approx 4\text{–}7\text{ yr}$ of marriage, and decays monotonically thereafter (producing realistic cumulative 15-year dissolution rates of $\sim 35\%\text{–}45\%$ in USA/Nordics/RUS vs. $\sim 10\%\text{–}20\%$ in ITA/IND/conservative regimes).

#### C. The Widowhood Effect Mortality Surge
Wire a direct bereavement excess-mortality multiplier into `ComputeMonthlyMortalityHazardPrecomputed` (`health.go:455`) whenever a living spouse dies (for **both** active actors and NPCs), calibrated to Moon et al. (2011, *PLoS ONE*, $N > 2.2\text{M}$) and Shor et al. (2012, *Demography*, $N > 500\text{M}$):

$$
\text{HR}_{\text{widow}}(\tau, s, a) = 1 + \big(\theta_s - 1\big)\,\exp\!\left(-\frac{\tau}{\tau_0}\right)\,\cdot\big(1 + 0.012\,(a - 65)_+\big) + \delta_{\text{long},s}
$$

- **Empirical parameters:** Time since spousal loss $\tau$ in months; acute peak multiplier $\theta_M \approx 1.48\text{–}1.65$ (men), $\theta_F \approx 1.22\text{–}1.35$ (women) in Months 1–6 (Moon et al. pooled $<6\text{m}$ RR $= 1.41$, 95% CI $1.26\text{–}1.57$; Shor et al. overall HR $= 1.27$ men vs. $1.15$ women); decay constant $\tau_0 \approx 6\text{–}9\text{ months}$; residual elevated baseline $\delta_{\text{long},M} \approx 0.12$, $\delta_{\text{long},F} \approx 0.04$ (attenuated by remarriage or strong social support network).

#### D. Multigenerational Household Dissolution & Urbanization Transition
Model the probability $P_{\text{multigen}}(c, i, t)$ that adult children co-reside with aging parents (replacing static typology thresholds in `npc_autonomy_v0212.go:276`):

$$
\operatorname{logit}\!\big(P_{\text{multigen}}(c, i, t)\big) = \nu_0 - \nu_1 \ln(\text{GDPpc}_{c,t}) - \nu_2 U_c(t) - \nu_3 \text{PensionFloor}_{c,t} + \nu_4 H_{c,t}^{\text{rent}} + \nu_5\,\text{FilialNorm}_c
$$

This captures both the long-run secular shift toward nuclear and single-person elder households (UN DESA Household Size DB) and the countervailing 2020s urban housing-affordability "boomerang" effect ($+\nu_4 H_{c,t}^{\text{rent}}$).

#### E. Gravity Model of Internal (Rural-to-Urban) & International Migration
Replace uniform random relocation (`npc_autonomy_v0212.go:140-189`) and static city/country populations with a **Poisson Pseudo-Maximum Likelihood (PPML) Gravity Model** governing both rural-to-urban urbanization flows and bilateral international corridors $(i \to j)$:

$$
M_{ij,t} = G_0 \cdot \frac{P_{i,t}^{\alpha_1}\,P_{j,t}^{\alpha_2}}{\big(D_{ij} + D_0\big)^{\delta}} \cdot \left(\frac{w_{j,t}^{\text{PPP}}}{w_{i,t}^{\text{PPP}}}\right)^{\gamma_w} \cdot \left(1 + \frac{S_{ij,t}}{P_{i,t}}\right)^{\gamma_d} \cdot \exp\!\Big(-\phi_v V_{ij,t} + \phi_l L_{ij} + \phi_b \mathbb{I}_{\text{bloc},ij} + \phi_{\text{push}} C_{i,t} - \phi_{\text{house}} H_{j,t}\Big)
$$

| Term | Empirical Elasticity / Range | Demographic & Simulation Role |
| :--- | :--- | :--- |
| Origin/destination population mass $P_i^{\alpha_1} P_j^{\alpha_2}$ | $\alpha_1 \approx 0.70\text{–}0.85$, $\alpha_2 \approx 0.75\text{–}0.95$ | Scales flows toward megacities/large labor markets while preventing collapse to a single city |
| Haversine distance $D_{ij}^{-\delta}$ | $\delta \approx 0.8\text{–}1.3$ (international), $0.5\text{–}0.9$ (internal) | Captures geographic friction & regional corridor clustering (e.g., MEX$\to$USA, UKR$\to$POL/DEU) |
| Real PPP wage ratio $(w_j/w_i)^{\gamma_w}$ | $\gamma_w \approx 0.7\text{–}1.4$ (non-monotonic inverted-U poverty trap below $w_i < \$1{,}500\text{ PPP}$) | Economic pull + financing constraint at extreme poverty |
| Bilateral diaspora stock $(1 + S_{ij}/P_i)^{\gamma_d}$ | $\gamma_d \approx 0.45\text{–}0.75$ (Beine, Docquier & Özden 2011) | Self-reinforcing chain migration (anchored to UN DESA International Migrant Stock) |
| Visa friction $V_{ij,t}$ & free-movement bloc $\mathbb{I}_{\text{bloc}}$ | $\phi_v \approx 1.2\text{–}2.5$; $\phi_b \approx 0.8\text{–}1.5$ (EU/Schengen/ECOWAS/Mercosur) | Integrates directly with Birthseed's `PassportTier` & `MobilityBlocs` (`components.go:284-285`) |
| Push shocks $C_{i,t}$ (conflict, disaster, climate heat) | $\phi_{\text{push}} \approx 1.0\text{–}2.5$ (coupled to UCDP/active war & drought/flood shocks) | Generates realistic refugee/asylum surges (anchored to UNHCR) and rural-to-urban displacement |

**Cohort-Component Population Balance:** Update country and city populations annually via exact accounting identity:
$$P_{c,t+1} = P_{c,t} + B_{c,t}(\text{ASFR}, P_{c,t}^F) - D_{c,t}(m_{x,t,c,s}, P_{c,t}) + \sum_{j \neq c}\big(M_{jc,t} - M_{cj,t}\big)$$
and update urban share $U_{c,t}$ via logistic urban transition $U_{c,t+1} = U_{c,t} + r_u U_{c,t}(1 - U_{c,t}/U_{\max})\,\psi(\Delta \text{GDPpc}_{c,t}, M^{\text{rural}\to\text{urban}}_{c,t})$.

### 2.7 Calibration Caveats & Numerical Stability Guardrails
1. **Period vs. Cohort Life Expectancy Gap:** Under Lee-Carter drift ($d_{\text{global}} < 0$), a newborn's *cohort* life expectancy exceeds the birth-year *period* $e_0(t)$ by $+5\text{ to }+10\text{ yr}$. Existing CI tests (`core6_wpp_lifespan` in `PROBABILITY_CALIBRATION.md` §4) evaluate stationary period survival; dynamic mortality calibration must explicitly separate stationary period validation ($k_t \equiv 0$) from secular cohort trajectory tests.
2. **Frailty–Selection Feedback:** With Vaupel frailty $Z_i \sim \Gamma(4, 0.25)$ active (`first_principles_v2190.go:14`), high-$Z_i$ individuals die earlier, flattening observed population hazard at ages $85+$ relative to individual hazard ($\bar{h}(x) = h_0(x)/(1 + \sigma_Z^2 H_0(x))$). Fitting individual $a_3, b_3$ directly to population $m_x$ without frailty deconvolution biases $e_0$ upward by $1.0\text{–}2.2\text{ yr}$; solve $(a_3, b_3)$ against the Gamma-frailty Laplace survival integral $S_{\text{pop}}(x) = (1 + \sigma_Z^2 H_0(x))^{-1/\sigma_Z^2}$.
3. **Zero Unsorted Map Iteration & Fixed-Seed Reproducibility:** Matrix exponentials and gravity flow matrices MUST iterate canonically sorted `ISO3` / `CityID` slices and accumulate integer population transfers deterministically so cross-architecture IEEE-754 rounding never breaks replay hash determinism.

---

## 3. Missing Demographic, Actuarial & Epidemiological Datasets (Commercial License Audit)

Cross-referencing `packs/modern-2026/world_earth.yaml` and `docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md` reveals **12 critical missing or under-ingested datasets** needed to parameterize Section 2, alongside strict commercial licensing boundaries verified against primary publisher terms.

| Dataset & Publisher | Exact Parameters Supplied for Section 2 | Repo / Pack Status | Verified License & Commercial Verdict | Mandatory Commercial Guardrail / Safe Substitute |
| :--- | :--- | :---: | :---: | :--- |
| **UN DESA World Population Prospects (WPP 2024)** *(Single-year sex-specific life tables, 1950–2100)* | Sex-specific $m_{x,t,s}$, $q_0$, $_5q_0$, historical 1950–2023 + 2024–2100 projections for Lee-Carter $(a_x, b_x, k_t)$ & Brass standards; single-year ASFR & net migration | `PARTIAL` *(2026 unisex abridged only; `qx`/`ASFR`/`TFR` unused in sim)* | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`** | Commercial bundling & transformation explicitly permitted with UN DESA attribution and non-endorsement notice. |
| **Human Mortality Database (HMD)** *(MPIDR / UC Berkeley / INED)* | High-resolution single-year sex-specific life tables (1751–2024, 41+ countries), **STMF** (weekly excess/heatwave/pandemic mortality), **HCD** (cause-of-death series) for calibrating Lee-Carter $b_x, d$ and Kannisto plateau | `MISSING` *(not in `05_commercial_open_datasets_catalog.md` or repo)* | **`GREEN-ATTR`** *(HMD-constructed outputs: **`CC BY 4.0`**)* · **`RED`** *(raw "Input Data")* | **Strict split rule:** Commercial use permitted ONLY for HMD-derived estimates/life tables/STMF/HCD under `CC BY 4.0` with HMD citation. NEVER bundle raw country "Input Data" files (non-commercial restriction). |
| **Human Fertility Database (HFD)** *(MPIDR / VID)* | Single-year age- and parity-specific fertility rates, parity progression ratios ($PPR$), mean age at first birth, tempo-adjusted TFR (35+ countries) for Hadwiger & parity calibration | `MISSING` *(not in catalog or repo)* | **`GREEN-ATTR`** *(HFD-constructed outputs: **`CC BY 4.0`**)* · **`RED`** *(raw "Input Data")* | Same strict split as HMD: ingest ONLY HFD-constructed tables under `CC BY 4.0` with HFD citation; exclude raw national "Input Data" files. |
| **WHO `data.who.int` Machine-Readable GHO Endpoints** | Age-standardized NCD/CMNN mortality, suicide by sex, alcohol g/day, tobacco prevalence, BMI/obesity prevalence, MMR (`data.who.int` OData/CSV) | `MISSING` *(in catalog `#9`, not ingested)* | **`GREEN-ATTR`** — **`CC BY 4.0`** *(modern `data.who.int` ONLY)* | Commercial use allowed ONLY from `CC BY 4.0` `data.who.int` machine-readable endpoints (filter third-party attributions). **NEVER** ingest legacy WHO Mortality DB / GHE / Mental Health Atlas / Air Quality XLSX (`CC BY-NC-SA 3.0 IGO` — **`RED`**). |
| **World Bank WDI (Demographic & Epidemiological Series)** | `SH.STA.MMRT` (MMR), `SH.DYN.NMRT` (neonatal), `SH.DYN.MORT` (U5MR), `SP.URB.TOTL.IN.ZS` (urbanization), `SP.DYN.CONU.ZS` (contraception), `EN.ATM.PM25.MC.M3` (PM2.5), `SH.H2O.*`/`SH.STA.*` (WASH), female schooling | `PARTIAL` *(static subset only; no MMR/NMR/mCPR/urbanization time series)* | **`GREEN-ATTR`** — **`CC BY 4.0`** | Commercial safe with WB + upstream custodian attribution; verify per-indicator metadata excludes rare third-party restrictions. |
| **UN DESA World Urbanization Prospects (WUP)** | Historical & projected urban/rural population shares (1950–2050) & 1,800+ urban agglomeration growth trajectories for urbanization ODE & city population growth | `MISSING` *(not in catalog or repo)* | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`** | Commercial use explicitly permitted with UN DESA Population Division attribution. |
| **UN DESA World Fertility Data & World Contraceptive Use** | Long-run empirical TFR, MAC, childlessness, and modern contraceptive prevalence (`mCPR`) across 195+ countries for endogenous TFR transition fitting | `MISSING` *(not in catalog or repo)* | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`** | Commercial use explicitly permitted with UN DESA attribution. |
| **UN DESA World Marriage Data & Household Size/Composition DB** | Marital status by 5-yr age/sex, SMAM (1970–present), consensual union shares, single-person & multigenerational household shares (170–232 countries) | `MISSING` *(in catalog `#49–#50`, not ingested)* | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`** | Commercial use explicitly permitted with UN DESA attribution. |
| **UN DESA International Migrant Stock & UNHCR Refugee Data Finder** | 233×233 bilateral origin-destination migrant stocks (1990–2024) for Gravity Model diaspora term $S_{ij,t}$ + bilateral asylum/refugee push flows | `MISSING` *(in catalog `#75–#76`, not ingested)* | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`** (UN DESA) / **`CC BY 4.0`** (UNHCR) | Filter out third-party IDMC/UNRWA records from UNHCR before commercial bundling. |
| **EUROCAT (EC JRC) & U.S. CDC NCHS / WONDER / NVSS / NHANES** | Congenital anomaly prevalence (CHD, NTDs, clefts, chromosomal), ICD-10 cause-specific death rates, BMI/metabolic distributions, maternal/infant linked birth-death files, miscarriage/ART SART benchmarks | `PARTIAL` *(CDC referenced; EUROCAT & linked perinatal files missing)* | **`GREEN-ATTR`** (`CC BY 4.0` EUROCAT) / **`GREEN`** (`Public Domain` CDC) | EUROCAT (EC JRC) cleared under `CC BY 4.0`; U.S. CDC/NCHS federal datasets unrestricted Public Domain (17 U.S.C. § 105). |
| **OECD Health/Family DB & Eurostat (`demo_*`, `hlth_cd_*`, `hlth_ehis_*`)** | Marriage-duration divorce tables, avoidable/treatable mortality (`HAQ` proxy), chronic morbidity prevalence, mean age at first marriage/birth, age leaving parental home | `PARTIAL` *(referenced; duration-divorce & cause-of-death tables not ingested)* | **`GREEN-ATTR`** — **`CC BY 4.0`** | Cleared for commercial bundling with OECD/Eurostat attribution (OECD Open Access Policy July 2024+; EU Decision 2011/833/EU). |
| **IHME Global Burden of Disease (GBD)** | 370+ cause-specific incidence, prevalence, YLDs, YLLs, and risk-factor relative risks across 204 countries | `DO NOT INGEST` *(catalog `#14`)* | **`RED`** — **`CC BY-NC-ND 4.0` + Non-Commercial User Agreement** | **Strictly prohibited** for commercial use without a paid license (`services@healthdata.org`). Substitute with **WHO `data.who.int`** (`CC BY 4.0`) + **HMD/HCD** (`CC BY 4.0`) + **Eurostat `hlth_cd_*`** (`CC BY 4.0`) + **OECD Health** (`CC BY 4.0`) + **CDC WONDER/NHANES** (`Public Domain`). |
| **The DHS Program & UNICEF MICS** | LMIC household microdata on fertility, contraception, child/maternal mortality, anthropometry, domestic violence | `DO NOT INGEST` *(catalog `#21–#22`)* | **`RED`** — **Strictly Non-Commercial** (sovereign host-country & UNICEF terms) | DHS bans *"any marketing or commercial venture"*; MICS restricts to research/policy/advocacy. Substitute with **World Bank WDI** (`CC BY 4.0` aggregate series) + **UN WPP / UN DESA Fertility & Marriage** (`CC BY 3.0 IGO`) + **WHO `data.who.int`** (`CC BY 4.0`). |

---

## 4. Primary Sources

- **Codebase Files Audited:** `internal/domain/modern/health.go`, `internal/domain/modern/health_country.go`, `internal/domain/modern/clinical_v2190.go`, `internal/domain/modern/disability_v2190.go`, `internal/domain/modern/habits.go`, `internal/domain/modern/first_principles_v2190.go`, `internal/domain/modern/biology_v2160.go`, `internal/domain/modern/multiples_v2160.go`, `internal/domain/modern/reproduction_v132.go`, `internal/domain/modern/relationships_v121.go`, `internal/domain/modern/relationships_v122.go`, `internal/domain/modern/elder_care_v130.go`, `internal/domain/modern/hazards_env_v2150.go`, `internal/domain/modern/components.go`, `internal/domain/modern/macro_first_principles_v2180.go`, `internal/systems/health/system.go`, `internal/systems/health/v2190_clinical_disability.go`, `internal/systems/health/habits.go`, `internal/systems/social/system.go`, `internal/systems/social/expanded_v122.go`, `internal/systems/social/conflicts_v121.go`, `internal/systems/social/npc_autonomy_v0212.go`, `internal/systems/simlod/system.go`, `internal/systems/migration/system.go`, `internal/systems/household/stress_strain.go`, `internal/sim/hydrate.go`, `internal/sim/bootstrap.go`, `internal/sim/birth_era_v290.go`, `internal/sim/commands_v2190.go`, `packs/modern-2026/world_earth.yaml`, `packs/packcheck_world_tables.go`, `docs/engineering/PROBABILITY_CALIBRATION.md`, `docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md`.
- **Demography & Actuarial Literature:** Siler, W. (1979), *Ecology* 60(4), 750–757; Lee, R. D. & Carter, L. R. (1992), *JASA* 87(419), 659–671; Li, N. & Lee, R. (2005), *Demography* 42(3), 575–594; Brass, W. (1971), *Biological Aspects of Demography*; Coale, A. J. & McNeil, D. R. (1972), *JASA* 67(340), 743–749; Coale, A. J. & Trussell, T. J. (1974), *Population Index* 40(2), 185–258; Vaupel, J. W., Manton, K. G., & Stallard, E. (1979), *Demography* 16(3), 439–454; Beine, M., Docquier, F., & Özden, Ç. (2011), *Journal of Development Economics* 95(1), 30–41.
- **Epidemiology & Reproductive Medicine:** Magnus, M. C. et al. (2019), *BMJ* 364:l869; Moon, J. R. et al. (2011), *PLoS ONE* 6(8):e23465; Shor, E. et al. (2012), *Demography* 49(2), 575–606; Monden, C., Pison, G., & Smits, J. (2021), *Human Reproduction* 36(6), 1666–1673; Global BMI Mortality Collaboration (2016), *The Lancet* 388(10046), 776–786; Burnett, R. et al. (2018), *PNAS* 115(38), 9592–9597 (GEMM PM2.5); Felitti, V. J. et al. (1998), *Am J Prev Med* 14(4), 245–258 (ACEs).
- **Primary Data Portals & Verified Licenses:** UN DESA WPP 2024 / WUP / Fertility / Marriage / Migrant Stock (`https://population.un.org/`, `CC BY 3.0 IGO`); Human Mortality Database (`https://www.mortality.org/`, `CC BY 4.0` outputs / non-commercial raw inputs); Human Fertility Database (`https://www.humanfertility.org/`, `CC BY 4.0` outputs / non-commercial raw inputs); WHO `data.who.int` (`https://data.who.int/`, `CC BY 4.0`); World Bank WDI (`https://data.worldbank.org/`, `CC BY 4.0`); UNHCR Refugee Data Finder (`https://www.unhcr.org/refugee-statistics/`, `CC BY 4.0`); EUROCAT (`https://eu-rd-platform.jrc.ec.europa.eu/eurocat`, `CC BY 4.0`); U.S. CDC NCHS / WONDER / NHANES (17 U.S.C. § 105 `Public Domain`); OECD Health & Family Databases (`https://www.oecd.org/en/about/terms-conditions.html`, `CC BY 4.0`); Eurostat (`https://ec.europa.eu/eurostat/help/copyright-notice`, `CC BY 4.0`); IHME GBD (`CC BY-NC-ND 4.0` — `RED` excluded); DHS Program & UNICEF MICS (non-commercial — `RED` excluded).
