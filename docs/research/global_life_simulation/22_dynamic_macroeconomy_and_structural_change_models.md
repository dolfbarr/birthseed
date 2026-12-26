# Dynamic Macroeconomics, Structural Change & Longitudinal Data Models for Multi-Decade Life Simulation

**Document ID:** `22_dynamic_macroeconomy_and_structural_change_models.md`  
**Audit Scope:** Analytical, release-agnostic evaluation of Birthseed's macroeconomic, market, labor, housing, technology, and statistical-sampling engines across 100-year life horizons (1950–2100), paired with discrete-time ($\Delta t = 1/12$) dynamical models and commercially vetted longitudinal open datasets.

---

## 1. Birthseed Codebase Audit: What Drifts vs. What Stays Frozen Over 100 Years

Birthseed implements a mature short-run cyclical macro engine (AR(1) growth/inflation, inertial Taylor rule, DMP labor tightness, Poterba user-cost housing, 8×8 Leontief shock propagation, sovereign debt snowball, and parity-coupled FX with 1,000:1 redenomination). However, **long-run structural development is effectively frozen**: real GDP per capita in promoted countries, real median wages, sectoral employment shares, relative service-vs-goods prices, inequality, informality, and demographic age structure never evolve endogenously across a century.

### 1.1 Subsystem-by-Subsystem Static vs. Dynamic Inventory

| Domain | Currently Dynamic (Verified `file:line`) | Static / Frozen / Missing Across 100 Years (Verified `file:line`) | Multi-Decade Structural Distortion |
| :--- | :--- | :--- | :--- |
| **Macro Growth & GDPpc** | Promoted `gdp_growth` mean-reverts (`0.16`) around `PotentialGDP` + `0.008*sin((tick+cid*7)/18)` + real-rate drag + `HistoricalMacroOverlay` (1960–2028) (`internal/systems/macro/system.go:123-129`; `internal/domain/modern/macro_first_principles_v2180.go:23-112`). Unpromoted `SimLODCountry.GDPPerCapitaUSD` compounds by `GDPGrowth/tpy` (`internal/systems/simlod/system.go:122`). | **Promoted `CountryComponent.GDPPerCapitaUSD` and `PotentialGDP` are NEVER updated** after pack load (`macro/system.go:123-204`; `packs/modern-2026/world_earth.yaml:12-13`; `geography.yaml:7,28`). `birth_era_v290.go:65-115` shifts only inflation/rates/initial growth—not 1960/1980 GDPpc levels. No convergence, demographic dependency ratio, human-capital TFP, or resource-curse volatility. | Promoted economies remain permanently frozen at 2026 income levels while unpromoted SimLOD economies compound without convergence toward `$350k` caps—creating an uncoupled two-speed world. |
| **Structural Change & Tech Waves** | 4 default `TechWaveRecord`s (`ai_automation`, `clean_energy`, `biotech_longevity`, `orbital_defense`) mature over ~10 yrs, shifting sector equity prices (`±0.003/qtr`) and firm `Productivity` (`techwaves/system.go:24-156`). Static 8×8 `DefaultLeontiefA` propagates discrete shocks (`macro_first_principles_v2180.go:132-243`). | **Zero sectoral employment or GDP share state** on `CountryComponent` (`components.go:230-353`) or `world_earth.yaml`. Identical 8-sector Leontief matrix (`packs/modern-2026/sectors.yaml`) applies to Afghanistan and Switzerland across all eras. `CityComponent.SectorBonuses` (`components.go:363`) is immutable. **`TechWaveRecord.AutomationPressure` (`components.go:2063`, `techwaves/system.go:33-61`) is dead**—only read for UI display (`sim/commands_techwaves.go:61`), never wired to layoffs or wage demand. All 4 waves saturate by Year ~28 (`ActivateTick: 216`). | No agrarian-to-industrial-to-service-to-AI transition over a 100-year life; Years 28–100 have zero new technological paradigms; automation pressure has zero labor-displacement effect. |
| **Cycles, Regimes & Crises** | Discrete shocks (`ShockEnergy`, `ShockCreditCrisis`, `ShockTradeWar`, `ShockHousingBoom/Bust`, `ShockSovereignHaircut`, `ShockCurrencyCrisis`) fire via threshold/hazard checks (`macro/shocks.go:93-250`). `DebtToGDP` snowball & rating update (`macro/system.go:148-184`). | **No Markov regime-switching state machine**. Business cycle uses a deterministic sine wave (`macro/system.go:124`) + i.i.d. Gaussian noise. `inflation` hard-clamped to `[-0.04, 0.45]` (`macro/system.go:139`, `packs/modern-2026/stats.yaml:12-13`), preventing true hyperinflation regimes. Wartime (`macro/geopolitics.go:322`) adds only `+war.InflationBump*0.12` with zero wartime GDP collapse, rationing, or fiscal mobilization. | Recessions lack realistic duration persistence, synchronized stagflation, financial-crisis scarring, or wartime macroeconomic restructuring. |
| **Inflation, Policy & FX** | Inertial Taylor rule (`0.85*prev + 0.15*target`, `policy/system.go:42-55`). FX updates via relative CPI (`pppDrift`), UIP carry (`-0.35`), stability/CPI risk premia, and atomic 1,000:1 redenomination at `10,000` (`macro/system.go:235-295`). | **No forward-looking/adaptive inflation expectations** (only mean reversion to static `TargetInflation`). **No Balassa-Samuelson real exchange rate appreciation** tied to tradable productivity catch-up. `pricing.go:162-186` (`pppScaleWithRedenom`) anchors PPP to frozen real `MedianFormalWage`. | Catch-up economies (e.g., 1960 South Korea/China) never experience real currency appreciation; high-inflation countries never suffer de-anchored expectation spirals. |
| **Relative Prices (Baumol)** | Trade wars add flat `+18%` to durables (`pricing.go:356-360`); energy shocks bump CPI (`macro/system.go:112-115`). | **100% uniform CPI indexing across all non-housing categories**: healthcare (`domain/modern/health.go:552-579`), university tuition (`domain/modern/tuition_tiers.go:23-29`), childcare (`household/system.go:1612,2166`), living costs (`housing_credit.go:517-529`), and electronics/durables (`pricing.go:336-352`) all scale linearly with `CPIIndex` or `usCPI * fx * ppp`. | Real cost of college, healthcare, and childcare stays flat for 100 years while electronics never deflate—inverting the defining household budget squeeze of 1950–2050. |
| **Housing & Land** | Poterba (1984) user-cost valuation, 18-month Tobin's-q construction queue, endogenous `HousingVacancyRate`, and `GentrificationWave` (`markets/system.go:579-670`; `macro_first_principles_v2180.go:288-334`). | **No long-run Price-to-Income (PTI) or Rent-to-Income (RTI) error-correction term.** `PropertyIndex` and `RentIndex` compound by `0.50*gdp` (`markets/system.go:634,660`) **in addition to** `CPIIndex` scaling (`housing_credit.go:666-700`), unbounded up to `100.0` (`markets/system.go:656`), whereas `EstimatePropertyMarketQuote` silently clamps `pi` to `[0.45, 3.50]` and `ri` to `[0.50, 2.50]` (`housing_credit.go:591-592`). `CityComponent.Population` is frozen (`components.go:357`), eliminating urbanization demand. Mortgage rates lack a DSTI borrowing-capacity cap in market pricing. | Over 50–100 years of positive GDP growth, `PropertyIndex` drifts monotonically to the `[0.45, 3.50]` quote ceiling without reverting to wages; rural-to-urban migration never drives land scarcity. |
| **Labor & Wages** | Job-offer `MincerEarningsMultiplier` (`first_principles_v2190.go:329-334`; `career/job_search.go:887`), Phillips-curve COLA pass-through (`first_principles_v2190.go:348-362`; `career/system.go:883-903`), smooth Compa-Ratio merit raises (`career/system.go:909-951`), DMP `NashWageMult` (`job_search.go:870`), commodity-cycle pay (`career/system.go:524-527`). | **Real `CityComponent.MedianFormalWage` is permanently frozen** (`domain/modern/scale.go:10-44` scales strictly by `CPIIndex/RedenomFactor`). `packs/modern-2026/careers.yaml` `wage_mult` values are static constants. `MincerEarningsMultiplier` ignores sector-specific skill decay, gender wage gap, and formal-vs-informal wage discount. Unemployment scarring (`career_experience.go:513-590`) hits interview odds only—**zero post-displacement re-entry wage haircut** in `estimateOfferSalary` (`job_search.go:835-895`). `techObs` in `job_search.go:873-886` is a uniform `-0.02` per mature wave across all occupations. | Zero secular real-wage growth over 100 years; laid-off workers re-enter at unscarred market pay; AI/industrial shifts do not reshape relative occupational wages. |
| **Inequality, Wealth & Informality** | Birth-time 5-tier household wealth mixture using `WealthGini`, `WealthParetoAlpha`, `GDPPerCapitaUSD`, `ChildLabourRate` (`statsdb/samplers.go:40-264`). | **`IncomeGini`, `WealthGini`, `WealthParetoAlpha`, `InformalEmpRate`, `PovertyHeadcountRate`, `LifeExpectancy`, `AnnualBirths`, `TertiaryEnrollRate`, `ChildLabourRate`** (`components.go:246-336`) are **100% static after world bootstrap**. No Piketty $r > g$ capital-share feedback; no informal-sector formalization as GDPpc grows. | A country developing from `$1,500` to `$25,000` GDPpc keeps 75% informality and static inequality forever; prolonged low-growth / high-asset-return eras never concentrate wealth. |

---

## 2. Missing Dynamical & Stochastic Macroeconomic Models

All models below use monthly time steps $\Delta t = 1/12$ (compatible with Birthseed's 12-tick calendar year and deterministic `SplitRNG` innovation streams). State variables are expressed in real terms unless explicitly marked nominal ($P_t$, $W_t^{\text{nom}}$).

### 2.1 Long-Run GDP per Capita, Productivity Convergence & Demographic Dividend

Replace static `PotentialGDP` and frozen `GDPPerCapitaUSD` with a Barro-Solow conditional convergence growth engine coupled to frontier Total Factor Productivity (TFP), human capital $h_{c,t}$, working-age share $\omega_{c,t} = L_{15\text{–}64}/N_t$, institutional quality $Q_{c,t} \in [0,1]$, and commodity dependence $\rho^{\text{res}}_c$:

$$g^{\text{pot}}_{c,t} = g^{\text{front}}_t + \beta_{\text{conv}} \cdot \Phi(y_{c,t}, Q_{c,t}) \cdot \ln\!\left(\frac{y^*_{c,t}}{y_{c,t}}\right) + \phi_h \Delta \ln h_{c,t} + \phi_{\omega} \Delta \ln \omega_{c,t} + \rho^{\text{res}}_c \cdot \epsilon^{\text{cmd}}_t$$

where conditional steady-state income relative to the global frontier $y^{\text{front}}_t$ is $y^*_{c,t} = y^{\text{front}}_t \cdot \exp\!\left(-\theta_Q (1 - Q_{c,t}) - \theta_h (1 - h_{c,t}/h^{\text{front}}_t)\right)$. The **middle-income trap** gate $\Phi(y, Q)$ dampens catch-up speed when $y_{c,t} / y^{\text{front}}_t \in [0.20, 0.45]$ and institutional/tertiary readiness $Q_{c,t} < 0.60$:

$$\Phi(y, Q) = 1 - \psi_{\text{MIT}} \cdot \exp\!\left(-\frac{(\ln(y/y^{\text{front}}) - \ln 0.30)^2}{2\sigma_{\text{MIT}}^2}\right) \cdot \max(0, 0.65 - Q)$$

**Discrete Monthly Update ($\Delta t = 1/12$):**
$$y^{\text{front}}_{t+\Delta t} = y^{\text{front}}_t \exp(g^{\text{front}}_t \Delta t), \qquad y_{c,t+\Delta t} = y_{c,t} \exp\!\left((g^{\text{pot}}_{c,t} + \Delta \tilde{y}_{c,t}) \Delta t\right)$$
$$h_{c,t+\Delta t} = h_{c,t} + \lambda_h \left(h^{\text{target}}(\text{Enroll}_{c,t}) - h_{c,t}\right)\Delta t, \qquad \omega_{c,t+\Delta t} = \omega_{c,t} + \Delta \omega^{\text{WPP}}_{c,t}$$

- **Empirical Ranges:** $g^{\text{front}} \in [0.014, 0.020]\text{/yr}$ (U.S. frontier TFP+K/L growth, Fernald/PWT); $\beta_{\text{conv}} \in [0.018, 0.025]\text{/yr}$ (Barro & Sala-i-Martin "Iron Law" ~2%/yr); $\phi_h \approx 0.30\text{–}0.40$ (Mankiw-Romer-Weil); $\phi_\omega \approx 1.0$ (identity $Y/N = (Y/L)\cdot\omega$); $\psi_{\text{MIT}} \in [0.35, 0.60]$, $\sigma_{\text{MIT}} \approx 0.35$; resource-exporter $\rho^{\text{res}}_c \in [0.05, 0.35]$ with commodity AR(1) $\epsilon^{\text{cmd}}_t$ ($\sigma_{\text{cmd}} \approx 0.18\text{/yr}$).
- **Stability Bounds:** Clamp $g^{\text{pot}}_{c,t} \in [-0.02, 0.085]\text{/yr}$; enforce $y_{c,t} \le 1.35\, y^{\text{front}}_t$ (except city-state/petro-state outliers capped at $2.2\,y^{\text{front}}_t$).
- **Failure Mode if Uncoupled:** If $y_{c,t}$ compounds without updating `CityComponent.MedianFormalWage`, real wages stay frozen while GDPpc triples; if $\omega_{c,t}$ is omitted, aging economies (Japan, South Korea, Italy) exhibit unrealistically high 2040–2080 growth and solvent PAYG pensions.

---

### 2.2 Structural Transformation & Automation / AI Task-Displacement Waves

Model 4-sector employment shares $\mathbf{s}_{c,t} = (s_A, s_M, s_S, s_K)$ (Agriculture, Manufacturing, Non-Knowledge Services, Knowledge/AI) via a non-homothetic Herrendorf-Rogerson-Valentinyi / Lewis logistic-simplex attractor driven by $\ln y_{c,t}$ and relative sectoral productivity $A_{k,t}$:

$$s^*_A(y) = \frac{1}{1 + \exp(\alpha_A (\ln y - \mu_A))}, \qquad s^*_M(y) = (1 - s^*_A(y)) \cdot \kappa_M \exp\!\left(-\frac{(\ln y - \mu_M)^2}{2\sigma_M^2}\right)$$
$$s^*_K(y, \tau_t) = (1 - s^*_A - s^*_M) \cdot \text{sigmoid}\!\left(\alpha_K(\ln y - \mu_K) + \gamma_\tau \tau_t\right), \qquad s^*_S = 1 - s^*_A - s^*_M - s^*_K$$

Couple **Acemoglu-Restrepo task-based automation/AI waves** directly to occupation exposure $e_j \in [0,1]$ (replacing dead `AutomationPressure`) and task-reinstatement $\eta_j \in [0,1]$:

$$D_{j,c,t} = s_{k(j),c,t} \cdot \left(1 - \delta_{\text{auto}} \sum_{w} M_{w,t}\, P^{\text{auto}}_w\, e_{j,w} \cdot \Theta(y_{c,t})\right) \cdot \left(1 + \delta_{\text{reinst}} \sum_w M_{w,t}\, \eta_{j,w}\right)$$

where $M_{w,t} \in [0,1]$ is wave maturity (logistic S-curve $dM_w/dt = r_w M_w(1-M_w)$ with recurring stochastic paradigm spawns every 15–25 years beyond tick 216), and $\Theta(y_{c,t}) = \text{sigmoid}(1.5(\ln y_{c,t} - \ln 12000))$ captures capital-labor substitution adoption lag in low-wage countries.

**Discrete Monthly Update ($\Delta t = 1/12$):**
$$s_{k,c,t+\Delta t} = s_{k,c,t} + \lambda_s \left(s^*_{k}(y_{c,t},\tau_t) - s_{k,c,t}\right)\Delta t, \qquad \sum_{k=1}^4 s_{k,c,t+\Delta t} = 1$$

- **Empirical Ranges:** $\mu_A \approx \ln(3500)$, $\alpha_A \in [1.1, 1.4]$; manufacturing peak $\mu_M \approx \ln(12000\text{–}16000)$, $\kappa_M \in [0.28, 0.42]$ (premature deindustrialization lowers $\kappa_M$ post-1990 by ~0.08, Rodrik 2016); adjustment speed $\lambda_s \in [0.05, 0.12]\text{/yr}$; displacement $\delta_{\text{auto}} \in [0.15, 0.35]$ over 10-yr wave maturity (ILO 2025 GenAI exposure shares: clerical $e \approx 0.55\text{–}0.70$, software/finance $e \approx 0.30\text{–}0.45$, skilled trades/care $e \approx 0.03\text{–}0.10$).
- **Stability Bounds:** Enforce simplex floor $s_k \ge 0.01$ and $\sum s_k = 1$; cap annualized net displacement $\left|\Delta \ln D_{j,c,t}\right| \le 0.12\text{/yr}$ so no career track vanishes overnight.
- **Failure Mode if Uncoupled:** If $D_{j,c,t}$ is uncoupled from `career/job_search.go` invite probabilities, layoff hazards, and `wage_mult`, automation waves remain cosmetic flavor text; if uncoupled from `Leontief A`, low-income economies retain OECD service-heavy I-O linkages.

---

### 2.3 Business Cycles, Markov Macro Regimes & Nonlinear Okun's Law

Replace the deterministic sine wave in `macro/system.go:124` with a **7-state discrete-time Markov regime chain** $R_{c,t} \in \{\text{Expansion}, \text{Boom}, \text{Recession}, \text{Stagflation}, \text{FinCrisis}, \text{Hyperinflation}, \text{Wartime}\}$ with state-dependent transition matrix $\mathbf{P}(R' \mid R, \mathbf{X}_{c,t})$ (e.g., $\text{Boom} \to \text{FinCrisis}$ hazard rises nonlinearly with housing heat and credit/GDP gap; $\text{Recession} \to \text{Hyperinflation}$ rises when $\text{DebtToGDP} > 1.0$, non-reserve FX, and fiscal monetization active; $\text{Wartime}$ triggers from `ActiveWarKind != ""`).

Model the real **output gap** $\tilde{y}_{c,t} = \ln(Y_{c,t}/Y^{\text{pot}}_{c,t})$ as a damped **AR(2)** (yielding endogenous irregular 5–10 yr cycles without artificial sine periodicity) coupled to real-rate gap and regime drift $\mu_y(R_{c,t})$:

$$\tilde{y}_{c,t+\Delta t} = \phi_1 \tilde{y}_{c,t} + \phi_2 \tilde{y}_{c,t-\Delta t} - \alpha_r (r_{c,t} - r^*_{c,t})\Delta t + \mu_y(R_{c,t})\Delta t + \sigma_y(R_{c,t})\sqrt{\Delta t}\,\varepsilon^y_{c,t}$$

Pair with **asymmetric Okun's Law** (unemployment spikes faster in recessions than it recovers in expansions, plus hysteresis drifting $u^*_{c,t}$ upward during prolonged slumps):

$$u_{c,t+\Delta t} = u_{c,t} + \lambda_u (u^*_{c,t} - u_{c,t})\Delta t - \left(\beta_{\text{Okun}}^+ \mathbf{1}_{\Delta \tilde{y} \ge 0} + \beta_{\text{Okun}}^- \mathbf{1}_{\Delta \tilde{y} < 0}\right) \Delta \tilde{y}_{c,t} + \sigma_u \sqrt{\Delta t}\,\varepsilon^u_{c,t}$$
$$u^*_{c,t+\Delta t} = u^*_{c,t} + \gamma_{\text{hyst}} (u_{c,t} - u^*_{c,t})\Delta t + \lambda_{u^*} (\bar{u}^*_{c} - u^*_{c,t})\Delta t$$

- **Empirical Ranges:** Monthly AR(2) roots inside unit circle: $\phi_1 \in [1.25, 1.45]$, $\phi_2 \in [-0.48, -0.30]$ (complex conjugate roots give 6–9 yr stochastic cycle with $\phi_1 + \phi_2 \in [0.92, 0.97]$); $\alpha_r \in [0.25, 0.50]$; Okun slopes $\beta_{\text{Okun}}^- \in [0.45, 0.65]$ (downturns) vs. $\beta_{\text{Okun}}^+ \in [0.25, 0.40]$ (recoveries), scaled by `LayoffEPLMult` (U.S. $\approx 0.50$, Germany/Japan $\approx 0.20\text{–}0.25$); hysteresis $\gamma_{\text{hyst}} \in [0.05, 0.12]\text{/yr}$, anchor reversion $\lambda_{u^*} \in [0.08, 0.15]\text{/yr}$. Monthly stay probabilities $P_{RR}$: Expansion $0.980$ (~4y mean), Boom $0.955$ (~22m), Recession $0.925$ (~13m), FinCrisis $0.950$ (~20m), Stagflation $0.960$ (~25m).
- **Stability Bounds:** AR(2) stationarity triangle: $\phi_2 > -1$, $\phi_1 + \phi_2 < 1$, $\phi_2 - \phi_1 < 1$; clamp $\tilde{y} \in [-0.25, 0.12]$, $u_{c,t} \in [0.015, 0.40]$, $u^*_{c,t} \in [0.02, 0.18]$.
- **Failure Mode if Uncoupled:** If `Wartime` or `FinCrisis` does not feed fiscal deficits and credit spreads, sovereign debt stays artificially benign during catastrophic shocks; if $\phi_1 + \phi_2 \ge 1$, output gap random-walks to bounds.

---

### 2.4 Inflation, Monetary Policy, Balassa-Samuelson RER & Currency Crises

Upgrade `macro/system.go:132-139` to an **Expectations-Augmented Nonlinear Phillips Curve** with anchored vs. de-anchored inflation expectations $\pi^e_{c,t}$ (explaining 1970s stagflation and EM hyperinflation):

$$\pi_{c,t+\Delta t} = (1 - \lambda_\pi \Delta t)\pi_{c,t} + \lambda_\pi \Delta t \left(\pi^e_{c,t} + \kappa_\pi \cdot \frac{\tilde{y}_{c,t}}{1 - \max(0, 3\tilde{y}_{c,t})} + \psi_{\text{fx}} \Delta \ln S_{c,t} + \mu_\pi(R_{c,t})\right) + \sigma_\pi(R)\sqrt{\Delta t}\,\varepsilon^\pi_{c,t}$$
$$\pi^e_{c,t+\Delta t} = \left(1 - \eta_e(\pi_{c,t})\Delta t\right)\pi^e_{c,t} + \eta_e(\pi_{c,t})\Delta t \left(\omega_{\text{cred}}\,\pi^*_c + (1-\omega_{\text{cred}})\,\pi_{c,t}\right)$$

Central bank **Inertial Taylor Rule with Effective Lower Bound (ELB)** and endogenous neutral rate $r^*_{c,t} = g^{\text{pot}}_{c,t} + \bar{r}_0$:

$$i^{\text{target}}_{c,t} = r^*_{c,t} + \pi^e_{c,t} + \phi_\pi (\pi_{c,t} - \pi^*_c) + \phi_y \tilde{y}_{c,t} - \phi_u (u_{c,t} - u^*_{c,t})$$
$$i_{c,t+\Delta t} = \max\!\left(i_{\text{ELB}},\; \rho_i i_{c,t} + (1 - \rho_i) i^{\text{target}}_{c,t}\right)$$

**Balassa-Samuelson Real Exchange Rate (RER) & Nominal FX** ($S_{c,t}$ = local units per 1 reserve USD; decrease = appreciation):

$$\Delta \ln S_{c,t} = \underbrace{(\pi_{c,t} - \pi_{\text{US},t})\Delta t}_{\text{Relative PPP}} - \underbrace{\gamma_{\text{BS}} \left(g^{\text{pot}}_{c,t} - g^{\text{pot}}_{\text{US},t}\right)\Delta t}_{\text{Balassa-Samuelson appreciation}} - \underbrace{\theta_{\text{UIP}}\left((i_{c,t}-\pi^e_{c,t}) - (i_{\text{US},t}-\pi^e_{\text{US},t})\right)\Delta t}_{\text{Real UIP carry}} + \text{RP}_{c,t}\Delta t + J^{\text{crisis}}_{c,t} + \sigma_S \sqrt{\Delta t}\,\varepsilon^S_{c,t}$$

where $J^{\text{crisis}}_{c,t} \sim \text{Bernoulli}(p^{\text{fx}}_{c,t}) \cdot U(0.25, 0.70)$ is a sudden-stop depreciation jump triggered when $\text{ForeignDebtShare} \cdot \text{DebtToGDP} > 0.35$ or $\pi_{c,t} > 0.25$ in non-reserve economies, lifting the hard `0.45` inflation cap inside the `Hyperinflation` regime (e.g., up to $3.0\text{/yr}$ annualized log-rate, safely handled by Birthseed's existing 1,000:1 `RedenominateAll` barrier).

- **Empirical Ranges:** $\phi_\pi \in [1.5, 2.0]$ (Taylor principle $>1$ mandatory for determinacy), $\phi_y \in [0.5, 0.8]$, $\rho_i \in [0.80, 0.90]$ monthly; $\kappa_\pi \in [0.15, 0.35]$; pass-through $\psi_{\text{fx}} \in [0.05\text{ (reserve)}, 0.45\text{ (EM)}]$; Balassa-Samuelson elasticity $\gamma_{\text{BS}} \in [0.35, 0.55]$ (empirical Penn Effect: price level rises ~0.4% per 1% GDPpc catch-up); $i_{\text{ELB}} = -0.005$.
- **Stability Bounds:** Enforce $\phi_\pi > 1$ whenever central bank credibility $\omega_{\text{cred}} > 0.5$; if $R = \text{Hyperinflation}$, stabilize via mandatory IMF/stabilization reform exit hazard once cumulative real money balances collapse, preventing infinite loop lock-in.
- **Failure Mode if Uncoupled:** Without $\gamma_{\text{BS}}$, a country growing from `$2k` to `$40k` GDPpc stays artificially cheap in USD forever; without $\pi^e$ de-anchoring, monetary policy kills 25% inflation painlessly in 18 months.

---

### 2.5 Relative Price Divergence (Baumol's Cost Disease vs. Tradables Deflation)

Replace single-index `CPIIndex` scaling with a **5-basket sectoral price vector** $\mathbf{P}_{c,t} = (P^{\text{core}}, P^{\text{health}}, P^{\text{edu}}, P^{\text{care}}, P^{\text{tech}})$ whose real relative prices $q_{b,c,t} = P^b_{c,t} / P^{\text{core}}_{c,t}$ drift with the productivity differential between economy-wide labor productivity $g^{\text{prod}}_{c,t}$ and basket-specific productivity $g^b$:

$$\Delta \ln q_{b,c,t} = \beta_b \left(g^{\text{prod}}_{c,t} - g^b\right)\Delta t - \lambda_q \ln\!\left(\frac{q_{b,c,t}}{\bar{q}_b(y_{c,t})}\right)\Delta t + \sigma_b \sqrt{\Delta t}\,\varepsilon^b_{c,t}$$

| Consumption Basket $b$ | Economic Mechanism | Real Drift vs. Headline CPI ($\Delta \ln q_b$/yr, Advanced Economy) | Empirical Calibration Source |
| :--- | :--- | :---: | :--- |
| **Healthcare (`health`)** | Labor-intensive stagnant sector + technological quality creep | $+1.2\%$ to $+2.2\%$/yr | BLS CPI Medical Care vs. All Items (1960–2024); OECD Health |
| **Higher Education (`edu`)** | High-skill labor intensity + tuition/aid capitalization | $+1.5\%$ to $+2.8\%$/yr (market regimes); $+0.5\%$ (public-capped) | BLS CPI College Tuition; NCES IPEDS (1978–2024) |
| **Childcare & Eldercare (`care`)** | Pure Baumol stagnant sector (fixed adult-to-child/elder ratio) | $+1.0\%$ to $+1.8\%$/yr | BLS CPI Daycare/Preschool; OECD Family DB |
| **Electronics & ICT (`tech`)** | Moore's Law / globalized manufacturing learning curve | $-4.0\%$ to $-7.0\%$/yr (floor at $0.15\times$ real baseline) | BLS CPI Information Tech Hardware (`CUSR0000SEEE`) |
| **Food & Energy (`food_en`)** | Mean-reverting global commodity shocks + Engel decline | $0.0\% \pm 4.5\%$/yr (shock-driven) | World Bank Pink Sheet; FAOSTAT |

- **Stability Bounds:** Soft-saturate Baumol baskets via $\bar{q}_b(y)$ or expenditure-share ceilings (e.g., $q_{\text{health}} \in [0.7, 3.5]$, $q_{\text{edu}} \in [0.7, 4.0]$, $q_{\text{care}} \in [0.7, 3.0]$, $q_{\text{tech}} \in [0.15, 1.5]$) so 100-year runs do not make a doctor's visit cost 100% of annual income.
- **Failure Mode if Uncoupled:** If healthcare/tuition inflate via Baumol while `MedianFormalWage` stays flat (current Birthseed state), households suffer artificial universal insolvency by Year 40; Baumol MUST be coupled to positive real wage growth $g^{\text{prod}}_{c,t}$.

---

### 2.6 Housing & Land Markets: Error-Correction, DSTI Elasticity & Urbanization

Fix the unbounded `PropertyIndex`/`RentIndex` drift (`markets/system.go:634-660`) by expressing real city house prices $H_{m,t}$ and rents $R_{m,t}$ in a **cointegrated Error-Correction Model (ECM)** anchored to live real city median income $W_{m,t}$, mortgage-rate borrowing capacity (Debt-Service-to-Income elasticity), urban population growth $g^{\text{urb}}_{m,t}$, and land-supply elasticity $\eta^{\text{sup}}_m$ (Saiz 2010):

$$\ln H^*_{m,t} = \ln W_{m,t} + \ln \overline{\text{PTI}}_m - \varepsilon_{\text{mort}} \left(i^{\text{mort}}_{c,t} - \bar{i}^{\text{mort}}_c\right) + \frac{1}{\eta^{\text{sup}}_m} \ln\!\left(\frac{\text{Pop}_{m,t}}{\text{Stock}_{m,t}}\right)$$

**Discrete Monthly Update ($\Delta t = 1/12$):**
$$\Delta \ln H_{m,t} = \underbrace{\rho_H \Delta \ln H_{m,t-\Delta t}}_{\text{Momentum / Bubble}} - \underbrace{\gamma_H \left(\ln H_{m,t} - \ln H^*_{m,t}\right)\Delta t}_{\text{PTI Error Correction}} + \Delta \ln W_{m,t} + \psi_v (v^* - v_{m,t})\Delta t + \sigma_H \sqrt{\Delta t}\,\varepsilon^H_{m,t}$$
$$\Delta \ln R_{m,t} = \Delta \ln W_{m,t} - \gamma_R \left(\ln R_{m,t} - \ln(\overline{\text{RTI}}_m W_{m,t})\right)\Delta t + \phi_{HR}\left(\ln H_{m,t} - \ln H^*_{m,t}\right)\Delta t + \psi_{vR}(v^* - v_{m,t})\Delta t$$

where mortgage borrowing elasticity follows annuity amortization: $\varepsilon_{\text{mort}} = \left|\frac{\partial \ln \text{PV}(i, 30\text{y})}{\partial i}\right| \approx 7.5\text{–}9.5$ (attenuated in practice to $\varepsilon_{\text{mort}} \in [3.5, 6.0]$ due to credit rationing and fixed-rate lock-in), and `CityComponent.Population` evolves via national natural growth + rural-to-urban logistic urbanization $u^{\text{urb}}_{c,t} \to \text{sigmoid}(\alpha_u (\ln y_{c,t} - \mu_u))$.

- **Empirical Ranges:** Momentum $\rho_H \in [0.35, 0.55]$ (Case-Shiller serial correlation generates endogenous 8–15 yr boom/bust cycles without exogenous switches); ECM reversion $\gamma_H \in [0.08, 0.18]\text{/yr}$, $\gamma_R \in [0.15, 0.30]\text{/yr}$; Saiz supply elasticity $\eta^{\text{sup}}_m \in [0.6\text{ (coastal/island metros)}, 3.0\text{ (sprawl/rural)}]$; $\overline{\text{PTI}}_m \in [3.5\text{ (mid-tier)}, 11.0\text{ (global tier-1)}]$; $\overline{\text{RTI}}_m \in [0.22, 0.42]$.
- **Stability Bounds:** Require $\rho_H < 0.70$ and $\gamma_H > 0.05$; remove the silent `[0.45, 3.50]` mismatch clamp in `housing_credit.go:591-592` by bounding log-deviation $\ln(H/H^*) \in [-0.65, +0.75]$.
- **Failure Mode if Uncoupled:** Without ECM $\gamma_H$, compounding `0.5*gdp` creates infinite price-to-income ratios; without $\varepsilon_{\text{mort}}$, 1980 Volcker 15% mortgages or 2022–2024 tightening fail to cool house prices.

---

### 2.7 Labor & Wage Dynamics: Dynamic Mincer, Scarring & Productivity Coupling

Couple city real median formal wages $W_{m,t}$ directly to national labor-productivity growth and the labor income share $\Lambda_{c,t}$ (closing Birthseed's zero-real-wage-growth gap):

$$\Delta \ln W_{m,t} = g^{\text{prod}}_{c,t}\Delta t + \Delta \ln \Lambda_{c,t} + \psi_{\text{urb}}\left(\Delta \ln \text{Pop}_{m,t} - \Delta \ln \text{Pop}_{c,t}\right)$$

Expand individual real log-earnings $w_{i,t}$ beyond static `wage_mult` into a **full dynamic Mincer + Scarring + Structural Gap equation**:

$$\ln w_{i,t} = \ln W_{m,t} + \ln \mu_{j,t} + \underbrace{\beta_1 X_i - \beta_2 X_i^2}_{\text{Concave Exp.}} - \underbrace{\delta_k(A_t)\, \tau^{\text{stale}}_{i,k}}_{\text{Skill Depreciation}} - \underbrace{\lambda_{\text{scar}}(d^{\text{unemp}}_i)}_{\text{Unemp. Scarring}} - \underbrace{\gamma_{\text{inf},c} \mathbf{1}_{\text{informal}}}_{\text{Informality Gap}} - \underbrace{\gamma_{\text{gen},c,t}\mathbf{1}_{\text{female}}}_{\text{Gender Gap}} + \theta_{\text{DMP}}\ln\theta_{c,t}$$

where **unemployment scarring** follows Jacobson-LaLonde-Sullivan (1993) / Davis-von Wachter (2011): an involuntary displacement imposes an initial wage drop $\lambda_{\text{scar},0} = \min(0.28, 0.07 + 0.015\, d^{\text{unemp}}_{\text{mo}} + 0.08\,\mathbf{1}_{R=\text{Recession}})$ that decays half-way over 5–7 years of re-employment ($\lambda_{\text{scar},t+\Delta t} = \lambda_{\text{scar},t}\exp(-0.12\Delta t)$), and **sector wage premiums** $\mu_{j,t}$ evolve with relative sectoral labor demand $D_{j,c,t}$ ($\Delta \ln \mu_{j,t} = \xi_\mu \Delta \ln D_{j,c,t} - \lambda_\mu \ln(\mu_{j,t}/\bar{\mu}_j)\Delta t$).

- **Empirical Ranges:** Mincer experience $\beta_1 \in [0.035, 0.055]$, $\beta_2 \in [0.0007, 0.0012]$ (peak around 22–28 yrs experience); skill depreciation $\delta_k \in [0.015\text{/yr (trades/health)}, 0.065\text{/yr (software/AI)}]$ (Deming & Noray 2020); informality wage penalty $\gamma_{\text{inf}} \in [0.18, 0.42]$ (ILOSTAT); unexplained gender wage gap $\gamma_{\text{gen},c,t}$ initialized from ILOSTAT/OECD ($0.05\text{–}0.28$) decaying slowly with WBL legal-equality score and female tertiary share.
- **Stability Bounds:** Clamp cumulative real wage modifiers $\exp(\cdot) \in [0.35, 6.0]$; bound $\Lambda_{c,t} \in [0.42, 0.72]$.
- **Failure Mode if Uncoupled:** If `MonthlySalary` of incumbent workers only receives partial CPI COLA (`career/system.go:883-903`) while $W_{m,t}$ grows with productivity, long-tenured workers fall behind new hires unless annual merit/market resets track $\Delta \ln W_{m,t}$.

---

### 2.8 Inequality, Piketty $r > g$ Wealth Concentration & Informality Shrinkage

Replace static `IncomeGini`, `WealthGini`, `WealthParetoAlpha`, and `InformalEmpRate` with coupled slow-manifold state equations:

1. **Piketty Capital-to-Income & Labor Share Dynamics** ($\beta^K_{c,t} = K/Y$):
   $$\Delta \beta^K_{c,t} = \left(s^{\text{net}}_{c,t} - g^{\text{pot}}_{c,t} \beta^K_{c,t}\right)\Delta t, \qquad \Lambda_{c,t} = 1 - \alpha^K_{c,t} = 1 - \text{clamp}\!\left(r^{\text{net}}_{c,t}\,\beta^K_{c,t},\; 0.25,\; 0.58\right)$$
2. **Pareto Tail Index $\alpha^W_{c,t}$ & Wealth Gini** (Gabaix-Lasry-Lions-Moll 2016 random-growth law, driven by $(r - g)$, top capital tax $\tau_K$, and inheritance tax $\tau_I$):
   $$\Delta \alpha^W_{c,t} = \lambda_\alpha \left(\alpha^{W*}_{c,t} - \alpha^W_{c,t}\right)\Delta t, \qquad \alpha^{W*}_{c,t} = \text{clamp}\!\left(\bar{\alpha}_c - \kappa_{rg}\left((1-\tau_K)r_{c,t} - g_{c,t}\right) + \kappa_I \tau_I,\; 1.20,\; 2.40\right)$$
   $$G^{\text{wealth}}_{c,t} = \text{clamp}\!\left(G^{\text{wealth}}_{c,0} + \gamma_{GW}\left(\frac{1}{2\alpha^W_{c,t}-1} - \frac{1}{2\alpha^W_{c,0}-1}\right),\; 0.45,\; 0.94\right)$$
3. **Dynamic Income Gini** (responds to SBTC/AI maturity $M_t$, labor share $\Lambda_{c,t}$, fiscal redistribution $\tau^{\text{prog}}_{c,t}$, and unemployment):
   $$\Delta G^{\text{inc}}_{c,t} = \lambda_G \left(\bar{G}^{\text{inc}}_c + \psi_{\text{SBTC}} M^{\text{AI}}_t - \psi_\Lambda (\Lambda_{c,t} - \Lambda_{c,0}) - \psi_{\text{tax}}(\tau^{\text{prog}}_{c,t} - \tau^{\text{prog}}_{c,0}) + \psi_u (u_{c,t} - u^*_{c,t}) - G^{\text{inc}}_{c,t}\right)\Delta t$$
4. **Informality & Child Labor Formalization Curve** (La Porta & Shleifer 2014):
   $$\Delta I^{\text{inf}}_{c,t} = \lambda_{\text{inf}} \left(I^{\text{inf}*}(y_{c,t}, Q_{c,t}) - I^{\text{inf}}_{c,t}\right)\Delta t, \qquad I^{\text{inf}*}(y, Q) = \text{clamp}\!\left(0.95 - 0.24 \ln\!\left(\frac{y}{500}\right) - 0.15 Q,\; 0.04,\; 0.92\right)$$

- **Empirical Ranges:** Net saving rate $s^{\text{net}} \in [0.06, 0.22]$; $\beta^K \in [2.5, 7.5]$; $\kappa_{rg} \in [6.0, 12.0]$ (a +2 pp rise in net $r-g$ compresses Pareto $\alpha^W$ by ~0.15–0.24 over 15–25 yrs); $\lambda_\alpha \in [0.03, 0.06]\text{/yr}$ (slow generational wealth diffusion); $\lambda_{\text{inf}} \in [0.04, 0.08]\text{/yr}$.
- **Stability Bounds:** $\alpha^W > 1.15$ strictly required so Pareto mean $\frac{\alpha^W}{\alpha^W-1} x_m$ stays finite; clamp $G^{\text{inc}} \in [0.22, 0.68]$.
- **Failure Mode if Uncoupled:** If $G^{\text{inc}}$ and $\alpha^W$ evolve without feeding `statsdb/samplers.go` (for new NPC cohorts/children) and `political` populism risk, inequality drift is invisible to society and elections.

### 2.9 Cross-Subsystem Coupling Matrix & Decoupling Failure Modes

| Source Model | Required Downstream Coupling | Failure Mode if Left Uncoupled |
| :--- | :--- | :--- |
| **2.1 GDPpc & $g^{\text{pot}}$** | $\to$ 2.2 $s_k$, 2.4 Balassa-Samuelson, 2.5 Baumol, 2.7 $W_{m,t}$, 2.8 $I^{\text{inf}}$ | Real wages & living standards stay frozen at 2026 baseline over 100 yrs. |
| **2.2 Structural & AI Waves** | $\to$ `career` invite/layoff/wage_mult, 2.8 $G^{\text{inc}}$, dynamic `Leontief A` | AI/industrial waves affect only stock tickers, never player/NPC careers. |
| **2.3 Markov Regimes & AR(2)** | $\to$ 2.4 $\mu_\pi$, 2.6 housing busts, 2.7 scarring, `macro` fiscal deficit | Sovereign defaults & credit crises decouple from real recessions/wars. |
| **2.4 Phillips / Taylor / RER** | $\to$ 2.6 $i^{\text{mort}}$, `pricing.go` PPP, `markets` bond/equity discount rates | Catch-up economies stay permanently undervalued; hyperinflation caps at 45%. |
| **2.5 Baumol Price Vector** | $\to$ `health.go`, `tuition_tiers.go`, `household` childcare, `pricing.go` | Uncoupled from real wage growth $\implies$ guaranteed middle-class bankruptcy by Year 40. |

---

## 3. Missing Longitudinal & Dynamic Open Datasets (Commercial License Audit)

`packs/modern-2026/world_earth.yaml` stores a single static cross-section (2026), and `docs/research/global_life_simulation/05_commercial_open_datasets_catalog.md` primarily audits static cross-country snapshots. Calibrating 1950–2100 dynamic trajectories, structural transformation curves, Baumol baskets, business-cycle transition matrices, and AI task exposure requires **longitudinal panel time series** and **multi-decade projections** vetted strictly for commercial bundling:

| # | Longitudinal Dataset & Publisher | Variables Calibrated | Coverage & Span | Verified License & Commercial Verdict | Safe Commercial Substitute / Guardrail |
| :-: | :--- | :--- | :--- | :--- | :--- |
| **L1** | **GGDC/UNU-WIDER Economic Transformation Database (ETD)** *(Univ. of Groningen / UNU-WIDER)* | 12-sector employment & real value-added shares ($s_A, s_M, s_S, s_K$), Lewis/HRV curves | 51 developing & advanced economies; annual `1990–2018+` | **`GREEN-ATTR`** — **`CC BY 4.0`** (explicitly commercial-safe with Kruse et al. 2022 citation). | Ready to ingest directly. |
| **L2** | **Penn World Table (PWT 10.01+)** *(Univ. of Groningen GGDC)* | Long-run TFP, capital stock $K/Y$, labor share $\Lambda_t$, human capital $h_t$, chained PPP GDPpc, Balassa-Samuelson price level | 183 countries; annual `1950–2019+` | **`GREEN-ATTR`** — **`CC BY 4.0`** (in Doc `05` `#31`, not yet ingested into repo). | Ready to ingest; calibrates §2.1, §2.4, §2.8 directly. |
| **L3** | **OECD Long-Term Baseline Projections (`DSD_EO_LTB`)** *(OECD)* | Potential GDP, TFP, working-age ratio, fiscal debt/pension pressure, equilibrium interest rates $r^*$ | OECD + G20 (~48 countries); annual `1960–2060+` | **`GREEN-ATTR`** — **`CC BY 4.0`** (OECD Open Access Policy, July 1, 2024+). | Ready to ingest via OECD SDMX API. |
| **L4** | **OECD STAN & Inter-Country Input-Output (ICIO)** *(OECD)* | Time-varying sectoral productivity, value-added, and country-tier Leontief $\mathbf{A}_{c,t}$ matrices | 76 economies × 45 industries; annual `1995–2020+` | **`GREEN-ATTR`** — **`CC BY 4.0`**. | Replaces Birthseed's single static 8×8 `DefaultLeontiefA` with income-tier I-O matrices. |
| **L5** | **World Bank Global Database of Inflation & Commodity Markets ("Pink Sheet")** *(World Bank)* | Monthly/annual headline, core, food, energy CPI & 70+ global commodity price cycles ($\epsilon^{\text{cmd}}_t$) | 196 economies (`1970–2024`); commodities monthly `1960–present` | **`GREEN-ATTR`** — **`CC BY 4.0`** (+ UNCITRAL clause). | **Filter caveat:** Exclude any sub-series flagged as third-party IMF-sourced in indicator metadata. |
| **L6** | **U.S. BLS CPI Detailed Categories & Multifactor Productivity + BEA NIPA/Fixed Assets** *(U.S. Federal Gov.)* | Baumol relative price indices (`CUSR0000SAM` Medical, `SEEB01` Tuition, `SEEB03` Childcare, `SEEE` IT/Tech), frontier TFP, labor share | U.S. frontier benchmark; monthly/annual `1947–present` | **`GREEN`** — **`Public Domain`** (17 U.S.C. § 105). | Zero restrictions; canonical anchor for §2.1 frontier & §2.5 Baumol slopes. |
| **L7** | **U.S. FHFA House Price Index & Eurostat `prc_hpi_q` / `prc_hicp_midx`** *(FHFA / Eurostat)* | Long-run quarterly real house price cycles ($\rho_H, \gamma_H$) & COICOP relative price baskets | U.S. (`1975–present`), 30+ EU/EFTA (`1996–present`) | **`GREEN`** (FHFA `Public Domain`) / **`GREEN-ATTR`** (Eurostat `CC BY 4.0`). | Calibrates §2.5 Baumol (EU) & §2.6 housing ECM without `RED` private indices. |
| **L8** | **ILOSTAT Longitudinal Labor & ILO GenAI Occupational Exposure Index (WP 140, 2025)** *(ILO)* | Time-series sectoral employment, informality shrinkage, gender wage gap, and ISCO-08 AI task exposure $e_j$ | 180+ countries (`1991–present`); 427 ISCO-08 occupations | **`GREEN-ATTR`** — **`CC BY 4.0`** (ILO Open Access Policy, May 3, 2023+). | Directly wires live `AutomationPressure` $e_j$ & §2.7–2.8 labor gaps. |
| **L9** | **UN DESA WPP 2024 Dependency Ratios & Urbanization Prospects (WUP)** *(UN DESA)* | Single-year age-group dependency ratios $\omega_{c,t}$ (`1950–2100`) & historical/projected urban shares (`1950–2050`) | 237 countries & areas; annual/5-year `1950–2100` | **`GREEN-ATTR`** — **`CC BY 3.0 IGO`**. | Drives §2.1 demographic dividend/drag and §2.6 urbanization pressure. |
| **L10** | **BIS Long Series (Property Prices, Credit-to-GDP, Debt Service Ratios, Policy Rates, REER)** *(BIS)* | Multi-decade credit booms, housing price-to-income cycles, mortgage DSTI, real effective exchange rates | 45–60 economies; quarterly `1960/1970–present` | **`YELLOW`** — **Permitted Commercial Use (No-Surcharge Rule)**. | Safe for offline model calibration if cited and no extra user fee is charged. |
| **L11** | **IIASA SSP Public Database (SSP1–SSP5)** *(IIASA)* | Long-run 2010–2100 GDP, urbanization, and educational attainment scenario projections | 180+ countries; 5-year epochs `2010–2100` | **`YELLOW`** — **IIASA Public License (adapted `CC BY 4.0`) + EU database rights**. | Verify current-version & anti-obsolescence terms before bundling raw tables; prefer UN WPP + OECD LTB where sufficient. |
| **L12** | **EU KLEMS & INTANProd** *(LUISS Lab)* | Industry-level ICT/intangible capital deepening & sectoral TFP (`1995–2021`) | EU-27, UK, US, Japan | **`YELLOW`** — **Open research access; mixed national statistical inputs (no blanket commercial license)**. | Prefer `OECD STAN` (`L4`, `CC BY 4.0`) + `BLS/BEA` (`L6`, `Public Domain`) + `Eurostat nama_10` (`CC BY 4.0`). |
| **L13** | **Jordà-Schularick-Taylor (JST) Macrohistory Database** *(MacroHistory Lab)* | 1870–2020 total returns on housing/equities/bonds, mortgage credit, financial crises | 18 advanced economies (`1870–2020`) | **`RED`** — **`CC BY-NC-SA 4.0` + explicit ban on commercial integration/resale**. | **DO NOT BUNDLE.** Substitute `PWT` (`L2`) + `Maddison` + `BIS` (`L10`) + `FHFA/Eurostat` (`L7`) + `U.S. Fed FRED` (copyright-filtered). |
| **L14** | **UNU-WIDER World Income Inequality Database (WIID)** *(UNU-WIDER)* | Historical longitudinal Gini series (`1867–2023`) | 200+ countries | **`RED`** — **`CC BY-NC-SA 3.0 IGO`** on primary `wider.unu.edu` portal (do not rely on permissive third-party mirror tags). | **DO NOT BUNDLE.** Substitute `World Bank PIP` (`CC BY 4.0`) + `Eurostat EU-SILC` (`CC BY 4.0`) + `WID.world` open CSVs (`YELLOW`). |
| **L15** | **Bank of England "A Millennium of Macroeconomic Data"** *(Bank of England)* | Multi-century UK GDP, wages, prices, interest rates, asset returns | UK (`1209–2016`) | **`RED`** — **BoE Copyright (personal / non-commercial internal use only without written license)**. | **DO NOT BUNDLE.** Substitute `Maddison Project Database` (`CC BY 4.0`) + `UK ONS` (`OGL v3.0`) + `U.S. BEA/BLS` (`Public Domain`). |
| **L16** | **IMF WEO, IFS & Laeven-Valencia Systemic Banking Crises DB** *(IMF)* | Sovereign/banking/currency crisis dates, output losses, fiscal costs, macro forecasts | 196 economies (`1970–present`) | **`RED`** — **All Rights Reserved / Non-Commercial Free Tier** (requires `copyright@imf.org` commercial license). | **DO NOT BUNDLE RAW TABLES.** Calibrate parameters from public academic literature + `World Bank WDI/Inflation DB` (`L5`, non-IMF series) + `BIS` (`L10`) + `OECD` (`L3`). |

---

## Sources

- **Empirical Macroeconomics Literature:** Barro & Sala-i-Martin (1992, *JPE*); Mankiw, Romer & Weil (1992, *QJE*); Herrendorf, Rogerson & Valentinyi (2014, *Handbook of Economic Growth*); Rodrik (2016, *J. Econ. Growth*); Acemoglu & Restrepo (2018, *AER*); Hamilton (1989, *Econometrica*); Okun (1962); Taylor (1993); Balassa (1964) & Samuelson (1964); Baumol (1967, *AER*); Nordhaus (2008); Poterba (1984); Case & Shiller (1989); Saiz (2010, *QJE*); Mincer (1974); Jacobson, LaLonde & Sullivan (1993, *AER*); Davis & von Wachter (2011, *BPEA*); Deming & Noray (2020, *QJE*); Piketty (2014); Gabaix, Lasry, Lions & Moll (2016, *Econometrica*); La Porta & Shleifer (2014, *JEP*).
- **Primary Dataset Licensing Verification:** GGDC/UNU-WIDER ETD (`CC BY 4.0`, `https://www.rug.nl/ggdc/structuralchange/etd/`), PWT (`CC BY 4.0`, `https://www.rug.nl/ggdc/productivity/pwt/`), OECD Open Access Policy & Long-Term Projections (`CC BY 4.0`, `https://www.oecd.org/en/about/terms-conditions.html`), World Bank Dataset Terms (`CC BY 4.0`, `https://www.worldbank.org/en/about/legal/terms-of-use-for-datasets`), ILO Open Access Policy & Working Paper 140 (`CC BY 4.0`, `https://www.ilo.org/publications/ilo-open-access-policy`), UN DESA WPP (`CC BY 3.0 IGO`, `https://population.un.org/wpp/`), BIS Statistics Terms (`https://data.bis.org/`), IIASA SSP Scenario Explorer (`https://data.ece.iiasa.ac.at/ssp/`), JST Macrohistory Terms (`CC BY-NC-SA 4.0`, `https://www.macrohistory.net/database/`), UNU-WIDER WIID (`CC BY-NC-SA 3.0 IGO`, `https://www.wider.unu.edu/`), Bank of England Copyright (`https://www.bankofengland.co.uk/legal`), IMF Usage Policy (`https://www.imf.org/external/terms.htm`), U.S. BLS/BEA/FHFA (17 U.S.C. § 105 Public Domain).
