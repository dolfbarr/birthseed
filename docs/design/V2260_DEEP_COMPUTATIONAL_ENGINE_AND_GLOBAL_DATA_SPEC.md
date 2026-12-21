# Birthseed `v2.25.0` Specification: Deep Computational Engine Closure & Commercial-Safe Open-Data Global Diversity

**Status:** Approved Roadmap Specification (`2026-12-22`; Wave P = `v2.25.0`)  
**Target Release:** `v2.25.0` (Wave P)  
**Predecessor:** [`V2250_LIVING_CIRCLES_HOSTING_DREAM_VENTURES_SPEC.md`](./V2250_LIVING_CIRCLES_HOSTING_DREAM_VENTURES_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`golangci-lint` `depguard`), 128-bit SFC ledger conservation (`VerifyConservation`), strict commercial-safe open-data license allowlist (`Public Domain` / `CC0` / `CC BY 3.0 IGO` / `CC BY 4.0` — zero WHO GHO / UNESCO UIS / UNODC / IMF WEO), total added tick budget `< 0.60 ms/tick` (`O(N)`, zero hot-loop heap allocs), `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, and full TUI + WebUI/Electron parity.

---

## 1. 12 Commercial-Safe Open-Data Columns (`tools/ingest` -> `world_earth.yaml`, `P1`)

Extends `tools/ingest/` (`parsers.go`, `parsers_v3.go`, `empirical_v220.go`, `yaml_emit.go`) under the `V105` automated license allowlist gate (`packs/packcheck`):
1. `koppen_zone` (city — Beck et al. 2023 1 km Köppen-Geiger, *Scientific Data*, CC BY 4.0): seasonal heating/AC bills, monsoon/freeze slowdowns, homestead yields, climate moodlets.
2. `elevation_m` (city — GeoNames `cities15000` col 16, CC BY 4.0): highland vs lowland flood attenuation, heating, logistics friction.
3. `airport_hub_tier`, `seaport_tier` (city — OurAirports + NGA World Port Index Pub 150, Public Domain): direct vs 2-hop flight/LDR costs, maritime/logistics jobs, port-strike exposure.
4. `internet_user_rate`, `fixed_broadband_per100` (country — World Bank WDI / ITU `IT.NET.USER.ZS`, `IT.NET.BBND.P2`, CC BY 4.0): gates remote work, digital-nomad viability, online dating volume & `CompCreative` reach.
5. `mean_weekly_hours` (country — ILOSTAT `HOW_*`, CC BY 4.0): scales full-time job `BandwidthCost` (`36..58 BW`, replacing global hardcoded `45`) + 3-tier statutory annual-leave stress damper (`eu_25d+` / `standard_15d` / `minimal_0_10d`).
6. `youth_unemp_ratio` (country — ILOSTAT / WDI `SL.UEM.1524.ZS`, CC BY 4.0): authentic age `18–24` entry-level hiring crunch vs tight youth labor markets.
7. `female_lfp_rate` (country — ILOSTAT / WDI `SL.TLF.CACT.FE.ZS`, CC BY 4.0): Tick-0 mother/partner employment, dual-income prevalence & childcare demand.
8. `road_mortality_per100k` (country — OECD ITF + Eurostat `tran_sf_roadus` + U.S. NHTSA FARS, CC BY 4.0 / PD): commute/motorbike injury hazard & actuarial auto insurance.
9. `stem_grad_share` (country — OECD EAG + Eurostat `educ_uoe_grad02` + U.S. NCES IPEDS, CC BY 4.0 / PD): STEM admissions selectivity, domestic tech/biotech depth & patent velocity.
10. `remittance_gdp_pct` (country — WDI `BX.TRF.PWKR.DT.GD.ZS`, CC BY 4.0): expat remittance expectations & Tick-0 overseas kin aid.
11. `median_age`, `age_dependency_ratio` (country — UN DESA WPP 2024 + WDI `SP.POP.DPND`, CC BY 3.0 IGO / CC BY 4.0): pension fiscal pressure & elder-care wage premiums.
12. `homeownership_rate`, `price_to_income_ratio` (country/city — OECD Affordable Housing DB + Eurostat, CC BY 4.0) + WDI `SL.AGR.EMPL.ZS` / `ST.INT.RCPT.XP.ZS` / `SP.URB.TOTL.IN.ZS`: seeds Tick-0 parental homeownership, authentic PIR spread, and seasonal labor cycles.

---

## 2. Day-1 Parametric Global Diversity Across 186 Countries / 1,116 Cities (`P2`)

Zero bespoke per-country scripts — pure parametric simulation + YAML QBN:
- **Regional Modal Transport (`mobility_profile`)**: Data-derived `hsr_metro`, `car_sprawl`, `motorbike_hub`, `informal_transit` per city modulating `v2.18` `CommuteMode`, `transit_pass`, car/scooter economics, and inter-city LDR/travel costs.
- **Parametric `rural_hinterland` Birth Stratum (`settlement_tier`)**: Sampled at Tick 0 from `urban_pop_pct` (`SP.URB.TOTL.IN.ZS`), applying local rent/job/agri/uni/hospital modifiers that organically spark rural-to-urban internal migration arcs.
- **Seasonal Regional Labor & Revenue Cycles**: `Clock.Month` × `Latitude` × `koppen_zone` + `agri_emp_share`/`tourism_export_share` driving tourism hospitality surges, winter construction slowdowns, and harvest work windows.
- **Parametric Tick-0 Household Seeding & 8 Geographic QBN Predicates**: `koppen_group`, `high_elevation`, `coastal_port`, `mobility_profile`, `remittance_economy`, `youth_bulge`, `aging_society`, `settlement_rural` powering `25–30` bilingual universal storylets (`packs/modern-2026/storylets_v2250.yaml`).

---

## 3. 100-Year Macro & Demographic Engine Closure (`P3`, `~0.35 ms/tick`)

Closes remaining long-horizon stylized approximations into principled academic models while enforcing strict numerical damping and `< 10 ms/tick` latency:
- **Godley & Lavoie (2007) 5-Sector SFC National Balance Sheet (`domain/modern/sfc_macro.go`, `systems/macro`, `systems/policy`, `systems/accounting`)**:
  - Closes soft-budget overdraft pools (`HouseholdPool`, `Treasury`, `CentralBankID`, `CapitalMarketsPool`, `FXPool`) via explicit sovereign bill issuance + central-bank monetization $\mu_{cb}$ (bounded CPI/spread feedback) + bank Capital Adequacy Ratio (`CAR = E_B / L_F < 0.08` -> `+400 bps` credit tightening & endogenous `ShockCreditCrisis`) + Godley–Lavoie household consumption function $C_t = \alpha_1 YD_t + \alpha_2 V_{H,t-1}$.
- **18-Bin Leslie Aging Pyramid (`[18]float64` across all 186 active + `SimLODCountry` cohorts)**:
  - Annual Leslie-matrix cohort aging -> live Old-Age Dependency Ratio (`OADR`) -> PAYG pension expenditure `G_pen/Y` feeding `macro` primary deficit and pitting endogenous `StatRetireAge` / payroll-tax reform pressure against the growing `Retiree` voter bloc (`v2.20` 2D spatial voting) across `2040–2080+` dynasties.
- **Easterlin (1975) / Becker–Barro (1988) Endogenous Fertility, Inter-City Gravity Migration & 3-Tier Schelling District Sorting**:
  - TFR responds endogenously to house-price-to-wage affordability & childcare costs; top-6 hub gravity flows $F_{ij}$ update `CityComponent.Population` & drive realistic push-pull NPC autonomy relocation (`npc_autonomy_v0212.go`); lightweight `[Core, InnerRing, OuterRing]` district sorting drives endogenous urban gentrification dispersion.

---

## 4. Verification & Acceptance Gate (`v2.25.0`)
1. `packs/packcheck` commercial-license allowlist check (`100%` PD/CC0/CC BY 3.0 IGO/CC BY 4.0) + `tools/ingest --verify --strict-sync` across all 186 countries / 1,116 cities.
2. `BenchmarkScale100RegionsWithSQLite < 10 ms/op` (confirming `< 0.60 ms/tick` added cost and zero hot-loop heap allocs), `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden save compat.
3. 100-year multi-seed stability soak (`tools/balance -mc -seeds 200 -strict`, `ArchOptimizerBot`, `Ledger.VerifyConservation() == 0`, zero NaN/overflow across 2026–2126) + `make check` + Playwright E2E + `axe-core`.
