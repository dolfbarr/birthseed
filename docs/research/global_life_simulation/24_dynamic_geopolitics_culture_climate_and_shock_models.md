# Dynamic Geopolitics, Cultural Evolution, Climate Risk, and Systemic Shock Models

**Audit Type:** Strictly Analytical, Release-Agnostic Research Audit (Political Science, Cliodynamics, Climate Risk & Cultural Evolution)  
**Target Codebase:** Birthseed (`/home/dolf/Projects/dolfbarr/worldline`)  
**Horizon Evaluated:** 100-Year Secular Simulation (`2026–2126`, monthly discrete time $\Delta t = 1/12\text{ yr}$)

---

## Executive Summary

Birthseed simulates short-to-medium-run macroeconomic business cycles (`internal/systems/macro/system.go`), Taylor-rule interest rates (`internal/systems/policy/system.go`), 2D Downs/Enelow-Hinich spatial elections (`internal/systems/politics/system.go`), and quarterly bilateral sanctions/trade pacts (`internal/systems/macro/geopolitics.go`). Over a 100-year multi-generational horizon, however, the simulation's **institutional, geopolitical, legal, cultural/religious, and climatic substrates are structurally frozen at their 2026 initial conditions**:

1. **Missing Dedicated Macro-Domain Packages:** `internal/systems/` contains 21 packages (`accounting`, `agents`, `business`, `career`, `crime`, `events`, `health`, `hobbies`, `household`, `housing`, `legal`, `macro`, `markets`, `migration`, `opportunities`, `policy`, `politics`, `secrets`, `simlod`, `social`, `techwaves`). There are no `world/`, `civic/`, `governance/`, `religion/`, `culture/`, or `climate/` system packages; institutional, legal, cultural, and environmental tables reside primarily as immutable lookup maps in `internal/domain/modern/` and `packs/modern-2026/`.
2. **Hard Structural Freezes Over 100 Years:** Promoted `KindCountry` entities never update `BaseStats["modern:stat:stability"]`, `GDPPerCapitaUSD`, `IncomeGini`, `LifeExpectancy`, `CivicTrack`, `RegimeType`, `IdentityFamilyLaw`, `StatRetireAge`, `HealthcareRegime`, or `SentencingTier`. Hardcoded historical wars terminate in `2026` (`hazards_env_v2150.go:224-253`), leaving Earth with **zero kinetic armed conflicts after December 2026**. Climate hazards (`world_earth.yaml`, `hazards_v0210.go`) are stationary Poisson draws evaluated only for cities where the active protagonist resides or owns property/firms.
3. **Mathematical & Data Gaps:** Upgrading from a stationary 2026 world to a dynamically evolving century requires six coupled mathematical frameworks—covariate-driven regime Markov chains & coup hazards, conflict onset/duration/spillover models, Age-Period-Cohort (`APC`) cultural/religious drift, Cox spatial policy diffusion, non-stationary IPCC/GEV/EKC climate-hazard models, and subcritical multivariate Hawkes shock clustering—backed by commercially cleared (`CC BY 4.0` / `CC0` / `Public Domain` + isolated `CC BY-SA 4.0`) panel datasets.

---

## 1. Codebase Stasis Audit: Static vs. Partially Dynamic vs. Missing Systems (100-Year Horizon)

### 1.1 Master World & Country Attribute Stasis Matrix

| Domain | World / Country / City Attribute | Status (100 yr) | Exact Codebase Reference (`file:line`) | Observed Behavior & Structural Defect |
| :--- | :--- | :---: | :--- | :--- |
| **Political Regimes** | `CivicTrack`, `RegimeType`, `ExecTermLimit`, `ElectionCycleTicks`, `SemiConstMonarchy` | **STATIC** | `internal/domain/modern/civic.go:73-260`; `internal/systems/politics/system.go:109-254`; `packs/modern-2026/world_earth.yaml:27,76-78` | Hydrated once at bootstrap; zero regime transitions (`OPB`/`MJA`/`MDP`/`CPARM`/`CPRES`), zero coups altering national constitution, zero democratization or autocratization. |
| **Political Stability** | `ent.BaseStats["modern:stat:stability"]` (promoted `KindCountry`) | **STATIC** *(player-only bump)* | `internal/sim/bootstrap.go:199`; `internal/systems/macro/system.go:87` *(read-only)*; `internal/sim/commands_politics_v2200.go:1109,1642,1801` | Set once from `init_stability`; never updated by `macro` or `politics` ticks. Only unpromoted `SimLODCountry.Stability` drifts (`internal/systems/simlod/system.go:108`). |
| **Governance Quality** | `RuleOfLaw`, `CorruptionIndex` | **PARTIAL (Anchored)** | `internal/systems/politics/system.go:151-158`; `internal/domain/modern/politics_v2200.go:1049-1089` | Quarterly drift from coalition `InstAxis`, scandals, and debt stress, but hard-pulled by `0.06*(anchor - current)` back toward static `curatedGovernanceByISO` (`governance.go:34-97`). |
| **Autocracy Fiscal / Sanction Policy** | `IncomeTaxRate`, `CapGainsTaxRate`, `CapitalControlRate`, `SanctionRisk` in `OPB`/`MDP`/`MJA` | **STATIC** *(except CPI >18%)* | `internal/systems/politics/system.go:233-235,339-373` | `applyCoalitionPolicy` is gated exclusively to `CPARM`/`CPRES`; autocracies and dominant-party states never adjust `SanctionRisk` or tax rates on congress/reshuffle cycles. |
| **Electoral Demographics** | `GDPPerCapitaUSD`, `IncomeGini`, `LifeExpectancy`, `AnnualBirths` (promoted `KindCountry`) | **STATIC** | `internal/systems/macro/system.go:208` *(read-only)*; `internal/systems/simlod/system.go:65-77,122`; `internal/domain/modern/politics_v2200.go:580-645` | `simlod` grows `GDPPerCapitaUSD` only for unpromoted cohorts (`continue` at line 76 skips promoted countries). `ComputeVoterBlocs` urbanization/age shares remain frozen for 100 years in promoted states. |
| **Coups & Protests** | National coups d'état, mass uprisings, constitutional crises | **MISSING** *(flavor stub)* | `internal/systems/politics/civic.go:387-395` | `StoryletCivicCoupReshuffle` fires solely if the active player holds Rung $\ge 2$ office in `MJA`/`MDP` with `stab < 40`; zero country-level regime change, protest waves, or civil unrest. |
| **Armed Conflict** | `ActiveWarKind`, `ActiveWarUntilTick`, `ActiveWarRivalISO3` | **STATIC → ZERO POST-2026** | `internal/domain/modern/hazards_env_v2150.go:224-253`; `internal/systems/macro/geopolitics.go:286-339` | Driven strictly by `historicalWars1960To2026` (13 hardcoded entries ending `EndYear: 2026`). Zero endogenous civil/interstate war onset post-2026, zero border spillover, zero duration decay, zero refugee wave mechanics beyond actor-only 12m TPS (`geopolitics.go:313-315`). |
| **Sanctions & Alliances** | `sanctionCoalitionBlocs`, `bilateralFrictionDefs`, `histBlocMembers` | **PARTIAL (Static Blocs)** | `internal/domain/modern/bilateral_history_v2150.go:47-166`; `internal/systems/macro/geopolitics.go:43-244` | Initiators are hardcoded to 29 Transatlantic/G7+EU states and 6 GCC/Arab states (`bilateral_history_v2150.go:88-105`); alliances/blocs never form, enlarge, or dissolve. `RelHistoricalScar` decays linearly (`+0.005`/qtr, `geopolitics.go:270-284`). |
| **Religion & Culture** | `packs/modern-2026/religions.yaml`, `CountryReligionProfile`, `SocialAcceptanceBand` | **STATIC** | `packs/modern-2026/religions.yaml:1-120`; `internal/domain/modern/religion.go:180-255`; `internal/systems/social/identity_v131.go:119-147` | Country/city religious and religiosity distributions are immutable pack constants sampled at birth. Only the active protagonist gets a one-shot Age 18–22 `StoryletBeliefWorldviewCrossroads`; zero cohort secularization, religious revival, trust, or polarization state. |
| **Statutory & Family Law** | `IdentityFamilyLaw`, `statutoryPolygynyISOs`, `kafalaOnlyISOs`, `countryConscriptionPolicies` | **STATIC** | `internal/domain/modern/identity_family_law.go:196-260`; `internal/domain/modern/family_law_v2150.go:57-70,206-225`; `internal/domain/modern/conscription_v143.go:96-250` | All 186-country same-sex marriage, LGR, surrogacy, polygyny, Kafala, and conscription tiers are compile-time Go maps; zero statutory reform or backsliding over a century. |
| **Social & Labor Law** | `StatRetireAge`, `HealthcareRegime`, `SentencingTier`, WBL, abortion, drug, AI/gig law | **STATIC / MISSING** | `internal/domain/modern/pension.go:40-77`; `internal/domain/modern/health_country.go:40-120`; `internal/domain/modern/governance.go:99-174` | Retirement age, healthcare financing (`UTF`/`USI`/`MEP`/`HOP`), and criminal sentencing tiers never reform. Women, Business and the Law (`WBL`) scores, abortion statutes, drug decriminalization, and AI/gig labor regulations are absent. |
| **Climate & Hazards** | `Seismic`, `Cyclone`, `Flood`, `DroughtHeat`, `Wildfire` probs; `CoastalTsunamiRisk` | **STATIC (Actor-Only)** | `packs/modern-2026/world_earth.yaml:17093-17155`; `internal/domain/modern/hazards_v0210.go:60-130`; `internal/systems/events/disasters.go:42-145` | Stationary annual probabilities with fixed seasonal weights; zero SSP warming trend, zero non-stationary GEV shift, zero wet-bulb lethality, zero sea-level rise (despite `coastal_cities.go:1-120`), zero crop-yield channel. Ticks only for active actor's `citySet`. |
| **Air Quality & Grid** | `PM25AnnualUgM3`, `CleanCookingAccessPct`, `PowerOutageMonthlyAvg`, `WASHSafeWaterPct` | **STATIC** | `internal/domain/modern/hazards_env_v2150.go:48-165`; `internal/systems/events/v2150_env_cohort.go:44-98` | Hardcoded country/settlement lookup values hydrated once; zero Environmental Kuznets Curve trajectory, zero urbanization/electrification progress over 100 years. |
| **Systemic Shocks** | `ShockEnergy`, `ShockCreditCrisis`, `ShockTradeWar`, `EpidemicSEIR`, `TechWaves` | **MEMORYLESS / MISSING** | `internal/systems/macro/shocks.go:223-289`; `internal/systems/health/v2190_clinical_disability.go:11-44`; `internal/systems/techwaves/system.go:24-110` | Global macro shocks are memoryless Bernoulli draws behind a single-shock mutex (`!hasAnyGlobal`) and 3-year cooldown; zero shock clustering. `EpidemicSEIR` seeds local winter waves independently (`p=0.006/mo`) with zero inter-city transmission. `TechWaves` runs 4 deterministic ramps (`ai_automation`, `clean_energy`, `biotech_longevity`, `orbital_defense`) where `AutomationPressure` is never wired to unemployment. No cyber, grid, or global supply-chain shock classes exist. |
| **Era / Geopolitics Packs** | `HistoricalMacroOverlay`, `WorldRuleset`, `packs/modern-2026/scenarios.yaml` | **TAPERS AT 2028** | `internal/domain/modern/macro_first_principles_v2180.go:34-117`; `internal/domain/modern/ruleset.go:54-97`; `packs/modern-2026/scenarios.yaml:1-80` | `packs/` contains only `core/` and `modern-2026/` (no standalone era or geopolitics packs). `HistoricalMacroOverlay` covers `1960–2028` and linearly tapers to zero post-2028. |

---

## 2. Missing Mathematical & Dynamical Models (Monthly Discrete Time, $\Delta t = 1/12\text{ yr}$)

All formulations below obey Birthseed's deterministic simulation invariants: sorted entity iteration, split-PRNG draws, closed-form or $O(1)$ recursive monthly state updates, and explicit boundedness guarantees over 1,200+ ticks.

### 2.1 Regime Dynamics, Coups d'État & Constitutional Backsliding

**State Space:** Map every country $c$ onto the 4-state V-Dem Regimes of the World (`RoW`) taxonomy $S_{c,t} \in \{0:\text{CA (Closed Autocracy)},\; 1:\text{EA (Electoral Autocracy)},\; 2:\text{ED (Electoral Democracy)},\; 3:\text{LD (Liberal Democracy)}\}$, paired with a continuous latent institutional stock $D_{c,t} \in [0,1]$ (Electoral/Liberal Democracy proxy) and executive tenure $T_{c,t}^{\text{exec}}$ (years).

**Covariate-Modulated Continuous-Time Markov Chain (CTMC):** Define off-diagonal annualized transition intensities $q_{ij}(X_{c,t})$ for $i \neq j$:
$$q_{ij}(X_{c,t}) = q_{ij}^{(0)} \exp\!\Big(\beta_{ij,1}\ln\!\big(\tfrac{y_{c,t}}{y_0}\big) + \beta_{ij,2}\pi^{\text{shock}}_{c,t} + \beta_{ij,3} Y_{c,t}^{\text{bulge}} + \beta_{ij,4}\bar{D}_{\mathcal{N}(c),t} + \beta_{ij,5} T_{c,t}^{\text{exec}} + \beta_{ij,6}\text{War}_{c,t}\Big)$$
where $y_{c,t}$ is real GDP per capita (PPP, $y_0 = \$10{,}000$), $\pi^{\text{shock}}_{c,t} = \max(0, \pi_{c,t} - \pi_c^*)$, $Y_{c,t}^{\text{bulge}}$ is the age 15–24 share of adults (Urdal 2006), and $\bar{D}_{\mathcal{N}(c),t} = \sum_{k \in \mathcal{N}(c)} w_{ck} D_{k,t}$ is geographic/bloc neighborhood contagion.

**Monthly Discrete Transition Probabilities ($\Delta t = 1/12$):** Using the uniformized first-order transition kernel with capping $Q_i = \sum_{j \neq i} q_{ij}$:
$$P_{ij}(\Delta t) = \frac{q_{ij}}{Q_i}\big(1 - e^{-Q_i \Delta t}\big) \quad (i \neq j), \qquad P_{ii}(\Delta t) = e^{-Q_i \Delta t}$$
This exact competing-risks discretization guarantees $P_{ij}(\Delta t) \in [0,1]$ and $\sum_j P_{ij}(\Delta t) = 1$ unconditionally without negative diagonal entries.

**Coups d'État & Mass Protests (Powell-Thyne / Belkin-Schofer Hazard):** Let $\tau_{c,t}^{\text{coup}}$ be years since the last coup attempt in country $c$. The monthly coup-attempt hazard and conditional success probability are:
$$h_{c,t}^{\text{coup}} = 1 - \exp\!\Big(-\Delta t \cdot \lambda_0^{\text{coup}} \exp\!\big(\theta_1 \ln(y_{c,t}/y_0) + \theta_2 \text{Anocracy}_{c,t} + \theta_3 \Delta y_{c,t}^- + \theta_4 e^{-\gamma_{\text{coup}}\tau_{c,t}^{\text{coup}}} + \theta_5 \text{War}_{c,t}\big)\Big)$$
$$P(\text{Coup Succeeds} \mid \text{Attempt}) = \sigma\!\big(\omega_0 - \omega_1 \text{MilitaryCapacity}_{c,t} - \omega_2 \text{UrbanProtest}_{c,t} + \omega_3 \mathbb{I}[S_{c,t} \in \{\text{CA},\text{EA}\}]\big)$$
where $\sigma(z) = (1+e^{-z})^{-1}$ and $\text{Anocracy}_{c,t} = \mathbb{I}[S_{c,t} \in \{\text{EA},\text{ED}\}]$ captures the inverted-U instability peak in hybrid regimes (Goldstone et al. 2010). A successful coup triggers an immediate downward transition $S_{c,t} \to \text{CA}$ (or $\text{EA}$) and shocks `StatStability` by $-20$ to $-35$ points.

**Endogenous Backsliding (Executive Aggrandizement):** In democracies ($S_{c,t} \in \{\text{ED},\text{LD}\}$) ruled by an illiberal/populist coalition ($\text{InstAxis} < -0.25$) with polarization $Z_{c,t}$, latent $D_{c,t}$ drifts downward monthly:
$$D_{c,t+\Delta t} = \text{clip}_{[0,1]}\!\Big(D_{c,t} + \Delta t\big[\phi_1 \text{InstAxis}_{c,t} (1 + \phi_2 Z_{c,t}) - \phi_3 \max(0, T_{c,t}^{\text{exec}} - 8) + \phi_4(\bar{D}_{\mathcal{N}(c),t} - D_{c,t})\big] + \sigma_D \sqrt{\Delta t}\,\varepsilon_t\Big)$$
Crossing statutory thresholds ($D < 0.55 \Rightarrow \text{LD} \to \text{ED}$; $D < 0.35 \Rightarrow \text{ED} \to \text{EA}$) executes gradual democratic erosion without requiring a military coup (Lührmann & Lindberg 2019).

| Parameter / Mechanism | Empirical Benchmark | Primary Literature | Stability / Bounds Rule |
| :--- | :--- | :--- | :--- |
| Democratic breakdown vs. GDPpc | $\text{LD}/\text{ED}$ breakdown $< 0.2\%/\text{yr}$ above $\$15\text{k}$ PPP; $\sim 3\text{–}5\%/\text{yr}$ below $\$3\text{k}$ PPP ($\beta_{\text{down},1} \approx -0.85$) | Przeworski et al. (2000); Boix, Miller & Rosato (2013) | Floor $q_{ij} \ge 10^{-4}/\text{yr}$ so no regime is an absorbing sink. |
| Baseline coup attempt rate $\lambda_0^{\text{coup}}$ | $\sim 0.015\text{–}0.025/\text{yr}$ in low-income states; coup-trap multiplier $e^{\theta_4} \approx 3.0\text{–}4.5\times$ with decay $\gamma_{\text{coup}} \approx 0.15\text{ yr}^{-1}$; success rate $\approx 49\%$ | Powell & Thyne (2011); Belkin & Schofer (2003) | Clamp $h^{\text{coup}} \le 0.08/\text{mo}$; apply 12-month post-coup stabilization cooldown. |
| Mass protest onset hazard $h^{\text{protest}}$ | $\lambda_0^{\text{prot}} \approx 0.04/\text{yr}$; food/CPI shock elasticity $+0.12$ per $+1\text{ pp}$ inflation above $8\%$; youth bulge $+0.08$ per $+1\text{ pp}$ | Chenoweth & Stephan (2011); Hendrix & Haggard (2015) | Couple to `StatStability` ($\Delta \text{Stab} \in [-12, -3]$) and democratization hazard boost. |

---

### 2.2 Armed Conflict, Terrorism, Spillover & Sanctions Dynamics

**Civil & Interstate Conflict Onset Hazard (Fearon-Laitin / Collier-Hoeffler / Hegre-Sambanis):** For country $c$ at peace ($W_{c,t} = 0$), monthly civil-conflict onset probability is:
$$h_{c,t}^{\text{civil}} = 1 - \exp\!\Big(-\Delta t \cdot \lambda_0^{\text{civ}} \exp\!\big(\psi_1 \ln(y_{c,t}/y_0) + \psi_2 \ln(\text{Pop}_{c,t}) + \psi_3 \text{Anoc}_{c,t} + \psi_4 \text{OilRent}_{c,t} + \psi_5 \text{EthExcl}_{c,t} + \psi_6 \sum_{k \in \mathcal{N}(c)} w_{ck} W_{k,t} + \psi_7 e^{-\gamma_p \tau_{c,t}^{\text{peace}}}\big)\Big)$$
Interstate dyadic onset for pair $(a,b)$ adds contiguity $C_{ab}$, dyadic democratic peace $\mathbb{I}[S_a \ge 2 \wedge S_b \ge 2]$ ($\psi_{\text{dem}} \approx -1.8$), power parity $1 - |\ln(G_a/G_b)|$, and `RelHistoricalScar` friction $(-s_{ab})$.

**Weibull Duration Dependence (Conflict Persistence):** Civil wars exhibit empirically declining termination hazards ("conflict traps"; Collier, Hoeffler & Söderbom 2004). For an active conflict of elapsed duration $d_{c,t}$ (years), the monthly termination probability follows a Weibull hazard with shape $\kappa \in (0.65, 0.85) < 1$:
$$h_{c,t}^{\text{term}}(d) = 1 - \exp\!\left(-\left[\left(\frac{d + \Delta t}{\eta_{c,t}}\right)^{\kappa} - \left(\frac{d}{\eta_{c,t}}\right)^{\kappa}\right]\right), \qquad \eta_{c,t} = \eta_0 \exp\!\big(\xi_1 \text{ExternalIntervention} + \xi_2 \text{OilRent} - \xi_3 \text{Exhaustion}_{c,t}\big)$$
For $\kappa = 0.72, \eta_0 = 3.8\text{ yr}$, first-year settlement probability is $\sim 29\%$, declining to $\sim 12\%/\text{yr}$ by Year 8 before war exhaustion ($\text{Exhaustion}_{c,t}$) forces termination.

**Refugee Outflow Multiplier & Gravity Routing:** During active war ($W_{c,t}=1$) of battle-intensity tier $I_{c,t} \in [0.2, 1.0]$ (log battle-deaths per 100k), monthly forced displacement outflow and destination share to host country $j$ are:
$$R_{c,t} = \text{Pop}_{c,t} \cdot \phi_0 \cdot I_{c,t}^{\gamma_I} \cdot \big(1 + \phi_{\text{civ}}\mathbb{I}[\text{UrbanFront}]\big)\Delta t, \qquad \pi_{c \to j, t} = \frac{\exp\!\big(\alpha_1 \text{Border}_{cj} + \alpha_2 \ln(1+\text{Diaspora}_{cj}) - \alpha_3 \ln d_{cj} + \alpha_4 \text{AsylumOpen}_{j,t}\big)}{\sum_{m \neq c} \exp(\cdots)}$$
High-inflow hosts ($R_{\to j, t} / \text{Pop}_j > 0.003/\text{yr}$) experience measurable housing-rent pressure and populist voter-bloc institutional shifts.

**Dynamic Sanctions Imposition & Lifting:** Replace hardcoded initiator lists (`bilateral_history_v2150.go:88-105`) with an endogenous dyadic hazard where any country or coalition $a$ with economic leverage $L_{a \to b} = \text{TradeShare}_{ab} \cdot (G_a / G_b)^{0.5}$ can impose or escalate sanctions against $b$:
$$h_{a \to b, t}^{\text{sanc}} = 1 - \exp\!\Big(-\Delta t \cdot \lambda_0^{\text{sanc}} \exp\!\big(\nu_1 |D_{a,t} - D_{b,t}| + \nu_2 W_{b,t}^{\text{agg}} + \nu_3 \Delta D_{b,t}^- + \nu_4 \ln(1 + L_{a \to b}) - \nu_5 \text{TradeDep}_{a \to b}\big)\Big)$$
Lifting hazard $h_{a \to b, t}^{\text{lift}}$ rises monotonically with conflict termination, regime convergence ($|D_a - D_b| \downarrow$), and cumulative sender trade-cost fatigue.

| Benchmark Quantity | Empirical Value | Primary Source | Stability / Bounds Rule |
| :--- | :--- | :--- | :--- |
| Global civil-war onset rate | $\approx 1.7\text{–}2.2\%$ per country-year; $-0.34$ log-odds per $+\$1\text{k}$ GDPpc; $+2.5\times$ if neighbor at war | Fearon & Laitin (2003); Hegre & Sambanis (2006); Gleditsch (2007) | Cap global simultaneous civil wars $\le 18\%$ of sovereigns via diplomatic mediation feedback. |
| Conflict relapse ("conflict trap") | $\sim 40\%$ relapse within 10 yr post-peace ($\gamma_p \approx 0.20\text{ yr}^{-1}$, $e^{\psi_7} \approx 3.5$) | Collier et al. (2003); Walter (2004) | Enforce minimum 6-month truce lock post-settlement. |
| Refugee outflow intensity | $0.5\%\text{–}4.0\%$ of national population/yr in major civil wars ($I_{c,t} \ge 0.7$) | UNHCR Global Trends; Melander & Öberg (2007) | Cap cumulative displaced share $\le 35\%$ of pre-war population. |

---

### 2.3 Cultural, Religious & Social-Norm Drift (Inglehart-Welzel & APC Decomposition)

**Age-Period-Cohort (`APC`) Framework:** Represent each country's aggregate cultural state vector $\mathbf{V}_{c,t} = (V^{\text{sec}}, V^{\text{gender}}, V^{\text{lgbtq}}, V^{\text{trust}}, V^{\text{polar}})^\top \in [0,1]^5$ (secular-rational orientation, gender egalitarianism, LGBTQ+ acceptance, generalized social trust, affective polarization) as a demographic-weighted integral over $G$ discrete 5-year age cohorts $g \in \{1,\dots,G\}$ with population shares $w_{c,g,t}$ ($\sum_g w_{c,g,t} = 1$):
$$\mathbf{V}_{c,t} = \sum_{g=1}^{G} w_{c,g,t}\,\mathbf{v}_{c,g,t}$$

To resolve classical APC linear collinearity ($\text{Age} + \text{Cohort} = \text{Period}$), decompose cohort evolution into **formative-window imprinting** (Inglehart & Welzel 2005; Voas 2009) plus **decaying period shocks**:
1. **New-Cohort Imprinting (ages 15–24 entering cohort $g=1$):**
   $$\mathbf{v}_{c,\text{new},t} = (1-\rho_{\text{trans}})\,\mathbf{v}_{c,\text{parent},t} + \rho_{\text{trans}}\,\boldsymbol{\sigma}\!\Big(\mathbf{a}_0 + \mathbf{A}_1 \ln(y_{c,t}/y_0) + \mathbf{A}_2 \text{TertEdu}_{c,t} + \mathbf{A}_3 \text{Urban}_{c,t} - \mathbf{A}_4 \text{Insec}_{c,t} + \mathbf{A}_5 \mathbf{V}_{\mathcal{N}(c),t}\Big)$$
   where $\text{Insec}_{c,t}$ combines war, inflation shock, and poverty headcount (existential insecurity slows or reverses post-materialist shift; Inglehart 2018), and $\rho_{\text{trans}} \in [0.15, 0.35]$ bounds single-generation intergenerational drift.
2. **Adult Cohort Evolution (Monthly Update for $g \ge 2$):**
   $$\mathbf{v}_{c,g,t+\Delta t} = \text{clip}_{[0,1]}\!\Big(\mathbf{v}_{c,g,t} + \Delta t\big[\boldsymbol{\alpha}_g + \boldsymbol{\kappa}_{\text{per}}(\boldsymbol{\pi}_{c,t} - \mathbf{v}_{c,g,t})\big]\Big)$$
   where adult plastic drift $\kappa_{\text{per}} \approx 0.015\text{–}0.030\text{ yr}^{-1}$ is small compared to generational replacement ($\sim 2\%/\text{yr}$ population turnover of oldest by youngest cohort), reproducing Voas's (2009) empirical result that **60–80% of secularization and value change occurs via cohort replacement** rather than adult conversion.
3. **Period Shock Process $\boldsymbol{\pi}_{c,t}$:** Driven by AR(1) deviations from economic crises, pandemics, war, and inequality:
   $$\pi^{\text{polar}}_{c,t+\Delta t} = (1 - \lambda_p \Delta t)\pi^{\text{polar}}_{c,t} + \Delta t\big(c_1 \text{Gini}_{c,t} + c_2 \pi^{\text{shock}}_{c,t} + c_3 \text{DigitalPen}_{c,t}\big) + \sigma_\pi \sqrt{\Delta t}\,\varepsilon_t$$

**Simplex-Preserving Religious Affiliation Drift:** Let $\mathbf{p}_{c,t} \in \Delta^{K-1}$ be country $c$'s $K=12$ religious shares (`religion.go:13-27`). Secularization (flow into `unaffiliated`) plus differential fertility ($\text{TFR}_k$; Kaufmann, Goujon & Skirbekk 2012) update $\mathbf{p}_{c,t}$ monthly via a replicator-mutation equation:
$$p_{c,k,t+\Delta t} = \frac{p_{c,k,t}\,\exp\!\big(\Delta t\,[b_{c,k,t} - \bar{b}_{c,t}]\big) + \Delta t \sum_{m \neq k}\big(M_{m \to k, t}\,p_{c,m,t} - M_{k \to m, t}\,p_{c,k,t}\big)}{\sum_{r=1}^{K} \text{numerator}_r}$$
where $b_{c,k,t}$ is religion-specific net natural growth (accounting for higher TFR in devout cohorts) and $M_{k \to \text{unaff},t} = m_0 \cdot V_{c,t}^{\text{sec}}$ captures apostasy/disaffiliation. This naturally reproduces the **two-speed global religious divergence**: rapid secularization in high-security OECD/East Asia (`0.4–1.0 pp/yr` unaffiliated growth) alongside stable or rising global shares of high-fertility religious populations in Sub-Saharan Africa and MENA (Pew 2015, 2018).

---

### 2.4 Legal & Policy Diffusion (Cox Proportional Hazard + Spatial Peer Contagion)

Model every country $i$ and discrete statutory policy domain $m \in \{\text{WBL sub-reforms}, \text{abortion}, \text{no-fault divorce}, \text{same-sex marriage}, \text{conscription abolition}, \text{universal healthcare}, \text{drug decriminalization}, \text{AI/gig labor law}, \text{pension-age hike}\}$ with binary or ordinal statutory state $A_{i,m}(t) \in \{0, 1, \dots, L_m\}$.

**Cox Proportional Hazard with Spatial & Bloc Peer Diffusion (Berry & Berry 1990; Simmons, Dobbin & Garrett 2006):**
$$h_{i,m}^{\text{adopt}}(t) = h_{0,m}(t)\exp\!\Big(\beta_{1,m}\ln\!\big(\tfrac{y_{i,t}}{y_0}\big) + \beta_{2,m} D_{i,t} + \beta_{3,m} V_{i,t}^{\text{norm}(m)} + \beta_{4,m} \underbrace{\sum_{j \neq i} W_{ij} \mathbb{I}[A_{j,m}(t) > A_{i,m}(t)]}_{\text{Peer Adoption Fraction } \bar{A}_{\mathcal{N}(i),m}(t)} + \beta_{5,m} \text{Coalition}_{i,t}^{(m)} + \beta_{6,m} \text{Fiscal}_{i,t}^{(m)}\Big)$$
where peer weight matrix $W_{ij}$ ($\sum_j W_{ij} = 1$) weights geographic neighbors ($0.45$), shared linguistic/institutional blocs (`histBlocMembers`, $0.35$), and major trade partners ($0.20$). The discrete monthly step probability is $p_{i,m}^{\text{adopt}} = 1 - \exp(-h_{i,m}^{\text{adopt}}(t)\Delta t)$. Because $\bar{A}_{\mathcal{N}(i),m}(t)$ feeds back nonlinearly into $h_{i,m}^{\text{adopt}}$, global adoption automatically traces a **Bass / logistic S-curve** without hardcoded calendar years.

**Statutory Reversal / Backsliding Hazard:** Policy evolution is non-monotonic (e.g., conscription reinstatement in Sweden/Lithuania/Croatia post-2014; reproductive or LGBTQ+ restrictions under illiberal regimes):
$$h_{i,m}^{\text{rev}}(t) = h_{0,m}^{\text{rev}} \exp\!\Big(-\gamma_{1,m} D_{i,t} + \gamma_{2,m}\max(0, -\Delta_{5y} D_{i,t}) + \gamma_{3,m}\mathbb{I}[\text{InstAxis}_{i,t} < -0.25] + \gamma_{4,m} W_{i,\mathcal{N}(i),t}^{\text{war}}\Big)$$

**Domain-Specific Policy Covariate Parameterization:**

| Statutory Domain $m$ | Primary Internal Covariates | Peer Diffusion $\beta_{4,m}$ | Reversal Trigger | Empirical Diffusion Benchmark |
| :--- | :--- | :---: | :--- | :--- |
| **WBL Women's Legal Rights** (`0–100` score, 8–10 sub-indices) | $\ln(\text{GDPpc})$ ($+0.55$), $D_{i,t}$ ($+0.60$), $V^{\text{gender}}$ ($+1.40$) | $+1.80$ | Severe autocratization ($D < 0.25$) | Global mean WBL rose from $45.8$ (1970) to $77.9$ (2023) ($\approx +0.60\text{ pts/yr}$; World Bank WBL 2024). |
| **Same-Sex Marriage / LGR** (`UL→CU→ME`) | $D_{i,t}$ ($+1.20$), $V^{\text{lgbtq}}$ ($+2.40$), $V^{\text{sec}}$ ($+1.10$) | $+2.10$ | Illiberal shift / `InstAxis < -0.4` | 0 states (2000) $\to$ 38+ states (2024); strong regional clustering (W. Europe, Americas, Taiwan/Thailand). |
| **Abortion / No-Fault Divorce** | $V^{\text{gender}}$ ($+1.80$), $V^{\text{sec}}$ ($+1.30$), $D_{i,t}$ ($+0.60$) | $+1.40$ | Populist/theocratic coalition | ~60 countries liberalized abortion 1994–2023; 4 rolled back (USA, POL, NIC, SLV). |
| **Conscription Abolition / Reinstatement** | Regional peace ($\text{War}_{\mathcal{N}}=0$), $\ln(\text{GDPpc})$ ($+0.50$) | $+1.20$ | Neighbor interstate war ($+3.20$ reinstatement log-odds) | Sharp post-1991 abolition wave in Europe; partial reversal post-2014/2022 (SWE, LTU, LVA, HRV). |
| **Universal Healthcare (`HOP→USI/UTF`)** | $\ln(\text{GDPpc})$ ($+0.90$), $D_{i,t}$ ($+0.70$), fiscal capacity | $+1.10$ | Sovereign debt default / austerity | S-curve transition concentrated in $\$5\text{k}\text{–}\$15\text{k}$ PPP middle-income band (WHO/WB). |
| **Pension-Age Hike (`StatRetireAge +1 yr`)** | Old-age dependency ratio $\text{OADR}_{i,t}$ ($+2.80$), $\text{Debt/GDP}$ ($+1.50$) | $+0.90$ | High protest/populist veto cost | OECD mean statutory age rising from $64.4$ (2022) toward $66.3\text{–}68+$ linked to LE (OECD 2023). |
| **Drug Decriminalization / AI & Gig Labor Regulation** | $\ln(\text{GDPpc})$ ($+0.80$), $V^{\text{sec}}$ / TechWave maturity ($+1.60$) | $+1.60$ | Crime spike / deregulatory coalition | EU AI Act / platform-worker directives exhibit classic regulatory "Brussels Effect" diffusion. |

---

### 2.5 Climate Change, Extreme Value Theory & Air-Quality Kuznets Dynamics

**1. IPCC AR6 Regional Warming Trajectories ($\Delta T_i(t)$):** Let $\tau = (t - 2026)/74 \in [0, 1.35]$ represent normalized century progress (reaching $1.0$ at 2100). Anchor global mean surface air temperature (`GSAT`) anomaly relative to 1850–1900 ($+1.25^\circ\text{C}$ baseline in 2026) under selectable pathway `SSP` $\in \{\text{SSP1-2.6}, \text{SSP2-4.5}, \text{SSP5-8.5}\}$:
$$\Delta T_{\text{glob}}^{\text{SSP}}(t) = \Delta T_{2026} + a_{\text{SSP}}\tau + b_{\text{SSP}}\tau^2$$
with IPCC AR6 WGI SPM median benchmarks (`2081–2100` vs. `1850–1900`): **SSP1-2.6** ($1.8^\circ\text{C}$: $a=0.70, b=-0.15$), **SSP2-4.5** ($2.7^\circ\text{C}$: $a=1.55, b=-0.10$), **SSP5-8.5** ($4.4^\circ\text{C}$: $a=2.10, b=+1.05$). Local warming for city $i$ at latitude $\phi_i$ incorporates land-sea contrast ($\kappa_{\text{land}} \approx 0.35$) and Arctic/polar amplification ($\kappa_{\text{polar}} \approx 1.40$ for $\phi_i > 0$, $0.45$ for $\phi_i < 0$):
$$\Delta T_i(t) = \big(\Delta T_{\text{glob}}^{\text{SSP}}(t) - \Delta T_{2026}\big)\cdot \big(1 + \kappa_{\text{land}}\mathbb{I}_{\text{inland}} + \kappa_{\text{polar}}\sin^4\phi_i\big)\cdot \chi_{\text{reg}}(i)$$

**2. Non-Stationary Extreme Value Theory (`GEV` / `POT`):** Replace stationary `DroughtHeatAnnualProb`, `FloodAnnualProb`, `WildfireAnnualProb`, and `CycloneAnnualProb` (`world_earth.yaml`, `hazards_v0210.go:114-129`) with a non-stationary Generalized Extreme Value (`GEV`) block-maximum / Peaks-Over-Threshold (`GPD`) distribution whose location $\mu_i(t)$ and scale $\sigma_i(t)$ shift with local warming $\Delta T_i(t)$:
$$F_{i,h}(x; t) = \exp\!\left\{-\left[1 + \xi_h\left(\frac{x - \mu_{i,h}(t)}{\sigma_{i,h}(t)}\right)\right]_+^{-1/\xi_h}\right\}, \qquad \mu_{i,h}(t) = \mu_{i,h,0} + \gamma_{\mu,h}\Delta T_i(t), \quad \sigma_{i,h}(t) = \sigma_{i,h,0}\exp(\gamma_{\sigma,h}\Delta T_i(t))$$
For a physical damage threshold $x^*_{i,h}$, the non-stationary annual exceedance probability is $p_{i,h}^{\text{yr}}(t) = 1 - F_{i,h}(x^*_{i,h}; t)$, yielding the monthly seasonal hazard:
$$p_{i,h}^{\text{mo}}(t) = 1 - \big(1 - p_{i,h}^{\text{yr}}(t)\big)^{w_{\text{season}}(h, m, \phi_i)/12}$$
*Empirical scaling:* Extreme precipitation scales via Clausius-Clapeyron ($\approx +7\%\text{ per }^\circ\text{C}$, $\gamma_{\sigma,\text{flood}} \approx 0.068$); IPCC AR6 WGI SPM reports that a 1-in-10-year extreme heat event occurs $2.8\times$ more often at $+1.5^\circ\text{C}$, $5.6\times$ at $+2^\circ\text{C}$, and $9.4\times$ at $+4^\circ\text{C}$; wildfire burned-area hazard scales exponentially with Vapor Pressure Deficit ($\approx +25\text{–}45\%\text{ per }^\circ\text{C}$ in Mediterranean/boreal zones).

**3. Wet-Bulb Temperature ($T_w$) Survivability & Outdoor Labor Loss:** Track city summer peak wet-bulb temperature $T_{w,i}(t) = T_{w,i,0} + \alpha_w \Delta T_i(t)$ ($\alpha_w \approx 0.75\text{–}0.85$; Raymond, Matthews & Horton 2020). Ground acute lethality on the empirical uncompensable heat-stress threshold of **$30.5\text{–}31^\circ\text{C}$** for young healthy humans in humid heat (Vecellio et al. 2022, PSU HEAT Project) up to the **$35^\circ\text{C}$** theoretical physiological ceiling (Sherwood & Huber 2010):
$$L_{i,t}^{\text{outdoor}} = \text{clip}_{[0,0.65]}\!\left(\frac{1}{1 + \exp\!\big(-0.95(T_{w,i}(t) - 29.5)\big)}\right), \qquad \Delta\mu^{\text{heat}}_{i,t} = \mu_0^{\text{heat}}\exp\!\big(0.65\max(0, T_{w,i}(t) - 30.5)\big)$$
reducing un-air-conditioned outdoor/agricultural labor productivity (`L_outdoor`) and spiking acute heatstroke mortality for actors without `smart_hvac_kit` or reliable grid power.

**4. Crop-Yield & Macro Damage Functions:** Following Burke, Hsiang & Miguel (2015) and Schlenker & Roberts (2009), annual agricultural output shock and country GDP-growth drag from annual mean temperature $T_{c,t} = T_{c,0} + \Delta T_c(t)$ follow a smooth quadratic optimum ($T^* \approx 13.0^\circ\text{C}$):
$$\Delta g^{\text{clim}}_{c,t} = \beta_T\big(T_{c,t} - T_{c,0}\big) + \beta_{T^2}\big(T_{c,t}^2 - T_{c,0}^2\big), \qquad \beta_T \approx +0.0127,\; \beta_{T^2} \approx -0.000487\; (\text{yr}^{-1}\,{^\circ\text{C}}^{-2})$$
High-latitude cold economies ($T_{c,0} < 10^\circ\text{C}$) experience mild initial agricultural gains while tropical/subtropical economies ($T_{c,0} > 22^\circ\text{C}$) incur compounding $-0.5\%$ to $-2.0\%/\text{yr}$ GDP/crop drag and food-price CPI spikes ($\Delta\pi^{\text{food}}_{c,t} \propto -\Delta Y^{\text{crop}}_{c,t}$).

**5. Sea-Level Rise (`SLR`) & Coastal Displacement:** Anchor regional relative sea-level rise $S_i(t)$ (meters above 2026) to IPCC AR6 WGI Ch. 9 medians (**SSP2-4.5:** $0.44\text{–}0.76\text{ m}$ by 2100; **SSP5-8.5:** $0.63\text{–}1.01\text{ m}$, up to $1.6\text{ m}$ under low-confidence ice-sheet instability):
$$S_i(t) = \big(c_{1,\text{SSP}}\tau + c_{2,\text{SSP}}\tau^2\big)\cdot \zeta_i^{\text{local}} + v_i^{\text{subs}}\cdot (t - 2026)$$
where $v_i^{\text{subs}}$ captures local land subsidence (e.g., Jakarta, Bangkok, Manila, Lagos, New Orleans). For coastal cities (`coastal_cities.go`), SLR amplifies storm-surge flood return frequency exponentially ($M^{\text{surge}}_i(t) = \exp(\lambda_s S_i(t))$, typically $10\times$ per $+0.3\text{–}0.5\text{ m}$ SLR; Hallegate et al. 2013), depresses coastal `PropertyIndex`, raises property insurance lapse rates, and triggers managed-retreat out-migration once $S_i(t)$ exceeds city seawall defense height $H_i^{\text{def}}(\text{GDPpc})$.

**6. Air-Quality (`PM2.5`) Environmental Kuznets Curve (`EKC`):** Replace static `PM25AnnualUgM3` (`hazards_env_v2150.go:65-146`) with a bounded log-quadratic EKC anchored to a regional natural dust/mineral floor $\text{PM}_{2.5,i}^{\text{nat}}$ (e.g., $25\text{–}40\,\mu\text{g/m}^3$ in Saharan/Arabian dust belts vs. $4\text{–}6\,\mu\text{g/m}^3$ in temperate oceanic basins):
$$\ln\!\big(\text{PM}_{2.5,i,t}^{\text{anth}}\big) = \delta_0 + \delta_1 \ln y_{c,t} - \delta_2 (\ln y_{c,t})^2 - \delta_3 \text{CleanEnergy}_{c,t} - \delta_4 D_{c,t}, \qquad \text{PM}_{2.5,i,t} = \text{PM}_{2.5,i}^{\text{nat}} + \text{PM}_{2.5,i,t}^{\text{anth}}$$
Turning point $y^* = \exp(\delta_1 / (2\delta_2)) \approx \$9{,}000\text{–}\$14{,}000$ PPP (Grossman & Krueger 1995; Stern 2017): anthropogenic $\text{PM}_{2.5}$ rises during industrial urbanization and falls steadily post-deindustrialization, updated monthly via exponential smoothing $\text{PM}_{t+\Delta t} = (1-\lambda_{\text{aq}}\Delta t)\text{PM}_t + \lambda_{\text{aq}}\Delta t\,\text{PM}^*_{t}$ ($\lambda_{\text{aq}} \approx 0.08\text{ yr}^{-1}$).

---

### 2.6 Systemic & Clustered Shocks: Multivariate Self-Exciting Hawkes Process

Birthseed's current global macro shocks (`internal/systems/macro/shocks.go:223-289`) use independent memoryless Bernoulli probabilities behind a single-shock mutex (`!hasAnyGlobal`) and 3-year lockout—making real-world compound crises (e.g., pandemic $\to$ supply-chain rupture $\to$ inflation/sovereign debt crisis $\to$ geopolitical conflict, or earthquake $\to$ Omori-Utsu aftershock cluster) structurally impossible.

**Multivariate Exponential Hawkes Process:** Define $K = 6$ systemic shock channels $k \in \{\text{seismic\_aftershock}, \text{conflict\_escalation}, \text{financial\_contagion}, \text{pandemic\_wave}, \text{cyber\_infra}, \text{supply\_chain}\}$. The conditional intensity vector $\boldsymbol{\lambda}(t) \in \mathbb{R}_+^K$ evolves as:
$$\lambda_k(t) = \mu_k(\mathbf{X}_t) + \sum_{m=1}^{K} \sum_{t_{m,j} < t} \alpha_{km} \exp\!\big(-\beta_{km}(t - t_{m,j})\big)$$
where $\mu_k(\mathbf{X}_t)$ is the endogenous background baseline intensity, $\alpha_{km} \ge 0$ is the excitation jump in channel $k$ caused by an event in channel $m$, and $\beta_{km} > 0$ is the exponential decay rate (inverse memory half-life $\ln 2 / \beta_{km}$).

**Exact $O(1)$ Discrete-Month Recursive Update (Zero Event-History Scan):** Store a $K \times K$ scalar excitation state matrix $R_{km,t}$ on `MacroRegimeComponent`. Each monthly tick ($\Delta t = 1/12$):
$$R_{km, t+\Delta t} = e^{-\beta_{km}\Delta t}\,R_{km, t} + \alpha_{km}\,N_{m,t}, \qquad \lambda_{k,t} = \mu_k(\mathbf{X}_t) + \sum_{m=1}^{K} R_{km,t}, \qquad P(N_{k,t} = 1) = 1 - \exp\!\big(-\min(\lambda_{k,t},\,\lambda_k^{\max})\,\Delta t\big)$$

**Subcritical Stability Condition (Mandatory Invariant):** Define the $K \times K$ branching ratio matrix $G_{km} = \alpha_{km} / \beta_{km}$ (expected number of child $k$-events spawned by one parent $m$-event). The process is stationary and non-explosive if and only if the spectral radius satisfies:
$$\rho(\mathbf{G}) = \max_i |\lambda_i(\mathbf{G})| < 1$$
For 100-year game-balance safety, enforce $\rho(\mathbf{G}) \le 0.65$ (checked via power-iteration / Gershgorin bound $\max_k \sum_m G_{km} \le 0.65$) plus per-channel intensity cap $\lambda_k^{\max}$.

**Calibrated Cross-Excitation Branching Matrix $\mathbf{G}$ (Illustrative Subcritical Structure, $\rho(\mathbf{G}) \approx 0.48 < 0.65$):**

| Target Channel $k$ $\backslash$ Trigger $m$ | Seismic | Conflict | Financial | Pandemic | Cyber/Infra | Supply Chain | Decay $\beta_k$ ($\text{yr}^{-1}$) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Seismic Aftershock** | $0.42$ | $0$ | $0$ | $0$ | $0$ | $0$ | $4.0$ (half-life ~2m) |
| **Conflict Escalation** | $0.02$ | $0.35$ | $0.08$ | $0.03$ | $0.06$ | $0.05$ | $1.2$ (~7m) |
| **Financial Contagion** | $0.03$ | $0.14$ | $0.30$ | $0.16$ | $0.10$ | $0.12$ | $1.5$ (~5.5m) |
| **Pandemic Multi-Wave** | $0$ | $0.05$ | $0$ | $0.38$ | $0$ | $0$ | $1.4$ (~6m) |
| **Cyber / Grid Outage** | $0.05$ | $0.18$ | $0.04$ | $0.02$ | $0.20$ | $0.06$ | $2.4$ (~3.5m) |
| **Supply-Chain Rupture** | $0.08$ | $0.20$ | $0.10$ | $0.25$ | $0.14$ | $0.18$ | $1.8$ (~4.6m) |

**Coupling to Existing Leontief I-O & SEIR Subsystems:**
- **Global Pandemic Routing:** A `pandemic_wave` Hawkes event seeds `EpidemicSEIR` (`first_principles_v2190.go:89-175`) across air-hub cities weighted by `OurAirports` / GDP connectivity rather than independent local winter rolls (`v2190_clinical_disability.go:31-40`).
- **Supply-Chain & Cyber Propagation:** A `supply_chain` or `cyber_infra` event applies a negative supply vector $\Delta \mathbf{d}$ directly through Birthseed's precomputed inverse Leontief matrix $\mathbf{L} = (\mathbf{I} - \mathbf{A})^{-1}$ (`macro_first_principles_v2180.go:138-151`) to propagate upstream sector shocks (`energy`, `tech`, `finance`, `consumer`) consistently across equities, firms, and CPI.

---

## 3. Missing Open Datasets & Commercial Licensing Audit

Cross-referenced against `docs/engineering/DATA_SOURCES.md` and `docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md`, verified directly against primary publisher license policies.

### 3.1 Commercial License & Dynamical-Model Coverage Matrix

| Dataset & Publisher | Granularity & Coverage | Exact Verified License | Commercial Verdict | Repo Status | Dynamical Model(s) Fed | Legal Caveat / Commercially Safe Substitute |
| :--- | :--- | :--- | :---: | :---: | :--- | :--- |
| **UCDP** *(Uppsala Conflict Data Program — GED, Battle Deaths, Onset/Termination)* | Global lat/lon + country-year (`1946–present`, GED `1989–present`) | **`CC BY 4.0`** | **`GREEN-ATTR`** | `[MISSING]` | §2.2 Conflict onset, Weibull duration $\kappa/\eta$, spillover | Commercial bundling permitted with UCDP version & paper attribution. |
| **World Bank WGI** *(Worldwide Governance Indicators — Historical Panel)* | 214 economies, annual (`1996–2024`), 6 dimensions | **`CC BY 4.0`** (+ UNCITRAL clause) | **`GREEN-ATTR`** | `[PARTIAL — static snapshot only]` | §2.1 Governance drift, institutional covariance, autocratization anchor | Already cited in `DATA_SOURCES.md`, but historical `1996–2024` transition panel is not ingested. |
| **World Bank WBL** *(Women, Business and the Law — Historical Panel)* | 190 economies, annual (`1971–2024`), 8–10 legal topics | **`CC BY 4.0`** | **`GREEN-ATTR`** | `[PARTIAL — static snapshot only]` | §2.4 Cox statutory diffusion ($\beta_1\dots\beta_4$), WBL evolution | Historical 53-year panel (`1971–2024`) needed to estimate legal-reform hazard rates. |
| **IPCC AR6 WGI Interactive Atlas** *(Underlying Gridded & Regional Datasets)* | Global + 58 AR6 reference regions; SSP1-2.6 / SSP2-4.5 / SSP5-8.5 (`1850–2100`) | **`CC BY 4.0`** *(underlying NetCDF/GeoTIFF/GitHub data ONLY)* | **`GREEN-ATTR`** | `[MISSING]` | §2.5 Regional warming $\Delta T_i(t)$, extreme heat/precip scaling | **Caveat:** Exported PNG/PDF visual figures remain IPCC copyright; ingest strictly raw NetCDF/CSV/GitHub regional datasets. |
| **IPCC AR6 Sea Level Projection Tool** *(NASA Sea Level Change Team / Zenodo)* | Global coastal tide-gauge & $1^\circ$ gridded SLR (`2020–2150`, all SSPs) | **`CC BY 4.0`** | **`GREEN-ATTR`** | `[MISSING]` | §2.5 Coastal SLR $S_i(t)$, surge amplification, managed retreat | Cite Garner et al. (Zenodo), NASA Sea Level Change Team, IPCC AR6 WGI Ch. 9, and FACTS. |
| **Copernicus CDS / ERA5 Reanalysis** *(ECMWF / Copernicus C3S)* | $0.25^\circ$ global grid (~31 km), hourly/monthly (`1940–present`) | **`CC BY 4.0`** *(transitioned from Copernicus Licence effective **July 2, 2025**)* | **`GREEN-ATTR`** | `[MISSING]` | §2.5 Baseline GEV $\mu_0, \sigma_0$, wet-bulb $T_{w,i,0}$, temperature climatology | Fully commercial-safe post-July 2025 with ECMWF/Copernicus attribution & modification notice. |
| **World Bank CCKP** *(Climate Change Knowledge Portal — CMIP6 Downscaled)* | $0.25^\circ$ global + 190+ country/subnational SSP ensembles (`1950–2100`) | **`CC BY 4.0`** *(WB CCKP multi-model ensemble aggregates)* | **`GREEN-ATTR`** | `[MISSING]` | §2.5 Country/city $\Delta T_i(t)$, extreme heat days, precipitation anomalies | **Caveat:** Do not scrape raw ESGF individual CMIP6 models (mixed `CC BY-SA` / `CC BY-NC-SA`); use WB CCKP `CC BY 4.0` ensemble tables. |
| **UNHCR Refugee Data Finder** *(UNHCR)* | 200+ origin-destination corridors, annual (`1951–present`) | **`CC BY 4.0`** | **`GREEN-ATTR`** | `[MISSING]` | §2.2 Refugee outflow multiplier $\phi_0$ & gravity routing $\pi_{c\to j}$ | Filter out third-party IDMC / UNRWA sub-series at ingest unless separately cleared. |
| **GDACS & WRI Aqueduct Floods** *(EC JRC / WRI)* | Global multi-hazard alerts (`2004–present`) & SSP flood return periods | **`CC BY 4.0`** | **`GREEN-ATTR`** | `[PARTIAL — static probs only]` | §2.5 Non-stationary flood return-period scaling, §2.6 hazard clustering | Re-ingest multi-horizon (`2030`/`2050`/`2080`) Aqueduct layers instead of 2026 baseline only. |
| **V-Dem** *(Varieties of Democracy — RoW & 450+ Indices)* | 202 countries, annual (`1789–2024`) | **`CC BY-SA 4.0`** *(ShareAlike copyleft)* | **`YELLOW`** | `[MISSING]` | §2.1 4-state Markov $q_{ij}^{(0)}$, autocratization, judicial/media freedom | **ShareAlike Caveat:** Commercial use permitted, **but** any distributed adapted table derived from V-Dem must carry `CC BY-SA 4.0`. Isolate V-Dem calibration artifacts in an explicit open `CC BY-SA 4.0` pack or substitute WGI (`CC BY 4.0`) + CIA Factbook (`Public Domain`). |
| **Pew Research Center** *(Global Attitudes, Religion Projections, GRI/SHI)* | 40–198 countries, periodic (`2002–present`) | **Custom Permissive TOU** *(permits commercial derivatives w/ disclaimer)* | **`YELLOW`** | `[MISSING]` | §2.3 Secularization cohort drift, religious fertility differential, GRI/SHI | Mandatory attribution, non-endorsement, non-responsibility disclaimer; audit individual microdata EULAs before bundling raw files. |
| **Powell & Thyne Global Instances of Coups** *(Univ. of Central Florida / Kentucky)* | Global coup attempts & successes (`1950–present`) | **Unlicensed Academic Public Good** *(citation norm; no explicit OSI/CC SPDX tag)* | **`YELLOW`** | `[MISSING]` | §2.1 Coup hazard $\lambda_0^{\text{coup}}$, coup-trap decay $\gamma_{\text{coup}}$ | Do not bundle raw CSV directly in commercial builds without written waiver; use solely to verify published peer-reviewed hazard parameters (public statistical facts) or cross-check against Wikidata (`CC0`). |
| **FAOSTAT** *(Food Prices, Crop Yields & Food Security)* | 200+ countries, monthly/annual (`1961–present`) | **`CC BY 4.0`** + Anti-Promotional Clause | **`YELLOW`** | `[MISSING]` | §2.5 Crop-yield climate damage & food-price inflation channel | Permitted in offline calibration; never cite FAOSTAT in marketing/promotional claims. (Avoid `FAOLEX`, which is `CC BY-NC-SA 3.0 IGO` — `RED`.) |
| **EM-DAT** *(CRED / UCLouvain International Disaster Database)* | Global (`26,000+` disasters, `1900–present`) | **Non-Commercial Free Tier** (`CC BY-NC-ND` archives) / Paid Commercial Subscription | **`RED`** | `[MISSING]` | *(Blocked)* Multi-hazard severity & clustering | **DO NOT BUNDLE.** Substitute **USGS** (`Public Domain`) + **NOAA IBTrACS/NCEI** (`Public Domain`) + **GDACS** (`CC BY 4.0`) + **WRI Aqueduct** (`CC BY 4.0`) + **Copernicus ERA5** (`CC BY 4.0`). |
| **World Values Survey (`WVS`)** *(WVSA)* | 100+ countries, Waves 1–7 (`1981–2022`) | **Strictly Non-Profit Only / Redistribution Banned** | **`RED`** | `[MISSING]` | *(Blocked)* Inglehart-Welzel cultural map & APC estimation | **DO NOT BUNDLE.** Substitute **OECD Better Life Index & SIGI** (`CC BY 4.0`) + **Eurostat `ilc_pw*`** (`CC BY 4.0`) + **WHR aggregate tables** (`CC BY 4.0`) + **Pew** (`YELLOW`). |
| **ACLED** *(Armed Conflict Location & Event Data)* | Global daily/weekly political violence & protests (`1997–present`) | **Non-Commercial Free Tier** / Paid Corporate License + **Strict AI/ML Ban** | **`RED`** | `[MISSING]` | *(Blocked)* Real-time riots, protests, political violence | **DO NOT BUNDLE.** Substitute **UCDP GED** (`CC BY 4.0`) + **WB WGI Political Stability** (`CC BY 4.0`). |
| **Global Sanctions Data Base (`GSDB`)** *(Drexel / Felbermayr et al.)* | Global bilateral sanctions (`1950–2023`) | **Commercial Use Explicitly Prohibited** / No Redistribution | **`RED`** | `[MISSING]` | *(Blocked)* Bilateral sanctions imposition/lifting | **DO NOT BUNDLE.** Compile clean-room sanctions baseline from statutory public lists (OFAC SDN, EU Consolidated Financial Sanctions, UN Security Council Consolidated List — all `Public Domain` / EU `CC BY 4.0` legal acts). |

### 3.2 Legal Hygiene Rules for Multi-Dataset Dynamical Calibration

1. **ShareAlike Quarantine (`V-Dem` `CC BY-SA 4.0`):** Never merge `V-Dem` columns directly into proprietary SQLite tables alongside closed assets. Either (a) keep `V-Dem`-derived transition priors in a clearly demarcated, open `CC BY-SA 4.0` data pack, or (b) derive regime dynamics solely from `WB WGI` (`CC BY 4.0`) + `CIA World Factbook` (`Public Domain`) + `Wikidata` (`CC0 1.0`).
2. **Distinguish Statistical Facts vs. Protected Compilations:** Peer-reviewed regression coefficients published in open literature (e.g., Burke et al. 2015 quadratic temperature parameters, Sherwood-Huber/Vecellio wet-bulb limits, Clausius-Clapeyron $7\%/^\circ\text{C}$ scaling) are uncopyrightable scientific facts, whereas bundling raw `RED` tables (`EM-DAT`, `WVS`, `ACLED`, `GSDB`, `ESS`) into offline builds is a direct license infringement.
3. **CMIP6 / IPCC Figure Separation:** Ingest only numerical NetCDF/CSV ensemble aggregates from **IPCC Interactive Atlas** (`CC BY 4.0`), **NASA Sea Level Tool** (`CC BY 4.0`), and **World Bank CCKP** (`CC BY 4.0`); never ship IPCC report figures or unvetted ESGF `CC BY-NC-SA` individual climate model outputs.

---

## 4. Analytical Pre-Mortem: Failure Modes in 100-Year Coupled Simulations

| Failure Mode | Mathematical Root Cause | Quantitative Guardrail / Mitigation |
| :--- | :--- | :--- |
| **1. Hawkes Supercritical Cascade** | Cross-excitation matrix $\mathbf{G}$ has $\rho(\mathbf{G}) \ge 1$, causing permanent global crisis lock-in by Year 40. | Enforce $\rho(\mathbf{G}) \le 0.65$ at pack-validation time + per-channel ceiling $\lambda_k^{\max} \le 0.35/\text{mo}$. |
| **2. Markov Absorbing Regime Collapse** | Unbounded GDPpc/contagion drift drives 100% of countries into `LD` or `CA` over 100 years. | Bound covariate linear predictor $\boldsymbol{\beta}^\top \mathbf{z} \in [-3.0, +3.0]$ and maintain bidirectional noise floors $q_{ij} \ge 10^{-4}/\text{yr}$. |
| **3. APC Collinearity Divergence** | Unconstrained linear Age + Period + Cohort terms drift monotonically to boundary $\{0,1\}$ within 30 years. | Parameterize cultural drift via bounded logistic imprinting + demographic cohort turnover; clamp $\mathbf{V}_{c,t} \in [0.02, 0.98]$. |
| **4. Non-Stationary GEV Probability Overflow** | High-warming SSP5-8.5 ($\Delta T > +5^\circ\text{C}$) pushes $1 + \xi(x^* - \mu)/\sigma \le 0$ or $p^{\text{mo}} > 1$. | Use competing-risks exponential map $p^{\text{mo}} = 1 - (1 - p^{\text{yr}})^{w/12}$ and clamp $p^{\text{yr}} \le 0.95$; decouple chronic heat stress (continuous $T_w$) from discrete emergency interrupts. |
| **5. EKC Mineral-Dust Floor Violation** | Naive EKC predicts $\text{PM}_{2.5} \to 0$ in wealthy desert states (ARE, QAT, SAU, KWT). | Decompose $\text{PM}_{2.5} = \text{PM}_{2.5}^{\text{nat}} + \text{PM}_{2.5}^{\text{anth}}$ so only anthropogenic emissions follow the Kuznets curve. |
| **6. Promoted vs. SimLOD State Divergence** | Promoted `KindCountry` skips `simlod` updates (`simlod/system.go:65-77`) while `macro/system.go` omits `GDPPerCapitaUSD` & `StatStability` updates. | Unify country-level state transition kernels (stability, GDPpc, regime, climate, culture) so promoted and cohort economies obey identical dynamical laws. |

---

## Sources

### Peer-Reviewed Political Science, Cliodynamics, Cultural Evolution & Climate Literature
- Belkin, A., & Schofer, E. (2003). Toward a structural understanding of coup risk. *Journal of Conflict Resolution*, 47(5), 594–620.
- Berry, F. S., & Berry, W. D. (1990). State lottery adoptions as policy innovations: An event history analysis. *American Political Science Review*, 84(2), 395–415.
- Boix, C., Miller, M., & Rosato, S. (2013). A complete data set of political regimes, 1800–2007. *Comparative Political Studies*, 46(12), 1523–1554.
- Burke, M., Hsiang, S. M., & Miguel, E. (2015). Global non-linear effect of temperature on economic production. *Nature*, 527, 235–239.
- Chenoweth, E., & Stephan, M. J. (2011). *Why Civil Resistance Works*. Columbia University Press.
- Collier, P., & Hoeffler, A. (2004). Greed and grievance in civil war. *Oxford Economic Papers*, 56(4), 563–595.
- Collier, P., Hoeffler, A., & Söderbom, M. (2004). On the duration of civil war. *Journal of Peace Research*, 41(3), 253–273.
- Fearon, J. D., & Laitin, D. D. (2003). Ethnicity, insurgency, and civil war. *American Political Science Review*, 97(1), 75–90.
- Gleditsch, K. S. (2007). Transnational dimensions of civil war. *Journal of Peace Research*, 44(3), 293–309.
- Goldstone, J. A., et al. (2010). A global model for forecasting political instability. *American Journal of Political Science*, 54(1), 190–208.
- Grossman, G. M., & Krueger, A. B. (1995). Economic growth and the environment. *Quarterly Journal of Economics*, 110(2), 353–377.
- Hawkes, A. G. (1971). Spectra of some self-exciting and mutually exciting point processes. *Biometrika*, 58(1), 83–90.
- Hegre, H., & Sambanis, N. (2006). Sensitivity analysis of empirical results on civil war onset. *Journal of Conflict Resolution*, 50(4), 508–535.
- Inglehart, R., & Welzel, C. (2005). *Modernization, Cultural Change, and Democracy*. Cambridge University Press.
- IPCC (2021). *Climate Change 2021: The Physical Science Basis (AR6 WGI — SPM, Ch. 9 Sea Level, Ch. 11 Weather Extremes)*. Cambridge University Press.
- Lührmann, A., Tannenberg, M., & Lindberg, S. I. (2018). Regimes of the World (RoW): Opening new avenues for the comparative study of political regimes. *Politics and Governance*, 6(1), 60–77.
- Lührmann, A., & Lindberg, S. I. (2019). A third wave of autocratization is here. *Democratization*, 26(7), 1095–1113.
- Powell, J. M., & Thyne, C. L. (2011). Global instances of coups from 1950 to 2010: A new dataset. *Journal of Peace Research*, 48(2), 249–259.
- Przeworski, A., Alvarez, M. E., Cheibub, J. A., & Limongi, F. (2000). *Democracy and Development*. Cambridge University Press.
- Raymond, C., Matthews, T., & Horton, R. M. (2020). The emergence of heat and humidity too severe for human tolerance. *Science Advances*, 6(19), eaaw1838.
- Schlenker, W., & Roberts, M. J. (2009). Nonlinear temperature effects indicate severe damages to U.S. crop yields under climate change. *PNAS*, 106(37), 15594–15598.
- Sherwood, S. C., & Huber, M. (2010). An adaptability limit to climate change due to heat stress. *PNAS*, 107(21), 9552–9555.
- Simmons, B. A., Dobbin, F., & Garrett, G. (2006). Introduction: The international diffusion of liberalism. *International Organization*, 60(4), 781–810.
- Stern, D. I. (2017). The environmental Kuznets curve after 25 years. *Journal of Bioeconomics*, 19, 7–28.
- Vecellio, D. J., Wolf, S. T., Cottle, R. M., & Kenney, W. L. (2022). Evaluating the 35°C wet-bulb temperature adaptability threshold for young, healthy subjects (PSU HEAT Project). *Journal of Applied Physiology*, 132(2), 340–345.
- Voas, D. (2009). The rise and fall of fuzzy fidelity in Europe. *European Sociological Review*, 25(2), 155–168.

### Official Primary Dataset & Licensing Policies
- V-Dem License (`CC BY-SA 4.0`): https://www.v-dem.net/
- UCDP Data Licensing (`CC BY 4.0`): https://ucdp.uu.se/
- World Bank Open Data Terms (`CC BY 4.0` — WDI, WGI, WBL, CCKP): https://www.worldbank.org/en/about/legal/terms-of-use-for-datasets
- World Bank Climate Change Knowledge Portal (`CCKP`): https://climateknowledgeportal.worldbank.org/
- IPCC AR6 WGI Interactive Atlas (`CC BY 4.0` Data / Copyright Figures): https://interactive-atlas.ipcc.ch/ · https://www.ipcc.ch/copyright/
- NASA / IPCC AR6 Sea Level Projection Tool (`CC BY 4.0` / Zenodo): https://sealevel.nasa.gov/ipcc-ar6-sea-level-projection-tool
- Copernicus C3S / ECMWF ERA5 Transition to `CC BY 4.0` (effective July 2, 2025): https://cds.climate.copernicus.eu/
- EM-DAT Database License & Commercial Restrictions: https://www.emdat.be/
- World Values Survey Conditions of Use: https://www.worldvaluessurvey.org/
- Pew Research Center Terms and Conditions: https://www.pewresearch.org/about/terms-and-conditions/
- ACLED Terms of Use & Commercial / AI Restrictions: https://acleddata.com/terms-of-use/
- Global Sanctions Data Base (`GSDB`) Terms of Use: https://www.globalsanctionsdatabase.com/
- UNHCR Refugee Data Finder (`CC BY 4.0`): https://www.unhcr.org/refugee-statistics/
- FAOSTAT Terms of Use (`CC BY 4.0` + Anti-Promotion): https://www.fao.org/contact-us/terms/db-terms-of-use/en/
