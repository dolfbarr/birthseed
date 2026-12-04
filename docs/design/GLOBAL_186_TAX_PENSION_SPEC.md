# Worldline Global 186-Country Tax, Inheritance, Welfare & National Pension / Retirement Specification

- **Target Document Path:** `docs/design/GLOBAL_186_TAX_PENSION_SPEC.md`
- **Target Releases:** `v0.13.3` (Wills & Forced Heirship), `v0.14.2` (Cross-Border Tax & DNV), `v0.16.1` (Welfare & Homelessness), `v0.16.2` (National State Pensions & Tax-Advantaged Retirement), `v0.19.0` (`worlddata.sqlite` Schema v3 ETL & Zero-Drift Guard), `v0.19.2` (Full 186-Country Internationalization Final Pass)
- **Codebase Audited:** `internal/storage/{fullearth,worlddata}.go` (66 curated anchors + 120 extended sovereign nations = **186 countries / 1,116 cities**), `packs/modern-2026/geography.yaml`, `internal/domain/modern/components.go`, `internal/sim/{simlod,commands_modern,commands_social,lifereview}.go`, `internal/systems/{career,accounting,politics}/system.go`, `packs/packcheck.go`
- **Hard Invariants:** 100% offline deterministic runtime (`SplitRNG`, sorted map iteration), strict Stock-Flow Consistent ledger conservation (`VerifyConservation()`), `100%` EN/RU `packcheck` parity, zero `geography.yaml` vs `worlddata.sqlite` drift, backward-compatible `omitempty` JSON serialization.

---

## 0. Live Codebase Audit: Verified Empirical Bugs & Drift to Resolve

Inspection of the current `main` codebase uncovered six structural defects that this specification eliminates:

1. **Formulaic `InheritanceTaxRate` Corruption (`internal/storage/fullearth.go:161,259`)**: Curated anchors compute `InheritanceTaxRate = clampF(a.cgt*0.5, 0, 0.35)` and all 120 extended countries hardcode `0.05`. Consequently, zero-estate-tax jurisdictions receive fabricated death taxes: `SWE` (`15%`, abolished 2005), `NOR` (`14%`, abolished 2014), `AUT` (`13.5%`, abolished 2008), `AUS` (`11%`), `CAN` (`11%`), `EST` (`11%`), `ISR` (`12.5%`), `CHN` (`10%`), `IND` (`7.5%`), `MEX` (`5%`), `RUS`/`QAT`/`KWT`/`BHR`/`OMN`/`BHS`/`BRN`/`MCO`/`NGA` (`5%`).
2. **GDP-Linear PIT/CGT Fabrication for 120 Extended Countries (`fullearth.go:257-258`)**: `IncomeTaxRate = clampF(0.12+gdpPC/250000, 0.05, 0.38)` assigns `38%` PIT to `0%`-PIT jurisdictions (`QAT` $82k, `MCO` $185k), `24%–27%` to `KWT`/`BHR`/`BHS`/`BRN`, `19%` to flat-`10%` `BGR`, and wrong CGT across all 120 nations. `SAU` (`fullearth.go:447`) erroneously sets `incTax = 0.05` (real PIT on wages is `0%`), and `ROU` (`fullearth.go:461`) sets stale `0.16` (actual flat PIT is `10%` since 2018).
3. **Missing `EstateExemptionUSD` (`internal/sim/commands_social.go:677`)**: `CmdPassToHeir` taxes the entire estate from `$1`. In reality, the 2026 U.S. federal estate exemption is **$15,000,000** (OBBBA, July 2025), Germany exempts **€400,000/child**, UK exempts **£325,000** (+ £175k residence band), and Japan exempts **¥30M + ¥6M × heirs**.
4. **Hardcoded SimLOD `ExitTaxThreshold` (`internal/sim/simlod.go:360`)**: `PromoteCountryToActive` hardcodes `ExitTaxThreshold: 200_000_000` ($2M) for every promoted nation, imposing U.S.-style exit taxes on countries with zero exit tax (`SGP`, `ARE`, `GBR`, `CHE`, `HKG`, `RUS`, `NGA`, etc.).
5. **Core-6 `geography.yaml` vs `fullearth.go` Drift**: `DEU` (`0.36` vs `0.34` PIT; `0.15` vs `0.13` estate), `USA` (`0.18` vs `0.10` estate), `JPN` (`0.25` vs `0.10` estate), `TUR` (`0.10` vs `0.075` estate), `NGA` (`0.19` vs `0.16` PIT).
6. **Politics `0.05` Tax Floor Bug (`internal/systems/politics/system.go:122,127`, `internal/sim/commands_politics.go:172`)**: `clamp(cc.IncomeTaxRate - 0.02, 0.05, 0.48)` forces `0%`-PIT nations (`ARE`, `QAT`, `MCO`, `BHS`) up to `5%` PIT whenever a pro-market coalition wins or the player lobbies for a tax cut.

---

## 1. 186-Country Tax Regime, CGT, Exit Tax & Forced Heirship Classification

### 1.1 Personal Income Tax (PIT) Models (6 Canonical Regimes)

Every country in `fullearth.go` maps to one canonical `TaxRegime` enum plus an optional orthogonal `ExpatRegime` overlay (active only for qualifying inbound foreign tax residents):

| `TaxRegime` Enum | Tax Base & Mechanics | Effective Rate Band (Avg Earner) | Authoritative 2026 Sovereign Set (Exact ISO3 in `fullearth.go`) |
| :--- | :--- | :---: | :--- |
| `progressive_oecd` | Worldwide income, progressive marginal brackets + standard deductions (OECD *Taxing Wages 2026* avg tax wedge `35.1%`: `BEL 52.5%`, `DEU 49.3%`, `FRA 47.2%`) | `0.22 – 0.40` | `DEU`, `GBR`, `FRA`, `JPN`, `CAN`, `AUS`, `NZL`, `KOR`, `CHE`, `NLD`, `SWE`, `NOR`, `DNK`, `FIN`, `ISL`, `AUT`, `BEL`, `LUX`, `IRL`, `ESP`, `ITA`, `PRT`, `GRC`, `POL`, `CZE`, `SVK`, `SVN`, `HRV`, `LVA`, `LTU`, `ISR`, `TWN`, `CHL`, `COL`, `MEX`, `TUR`, `LIE`, `SMR`, `PRI` (39) |
| `citizenship_based` | Worldwide taxation on **citizenship + residency** regardless of domicile; applies 2026 IRS **FEIE `$132,900`** (Form 2555, 330-day physical presence) + **Foreign Tax Credit (`FTC`)** preventing double taxation up to higher of US or local rate | `0.26` *(base eff.)* | `USA` (1) |
| `zero_pit` | `0%` statutory PIT on wages, dividends, and personal capital gains; sovereign revenue from hydrocarbons, VAT, corporate levies, or customs (`minTaxFloor = 0.00`) | `0.00` | **GCC (6):** `ARE`, `SAU`, `QAT`, `KWT`, `BHR`, `OMN`*(5% >$109k starts 2028)*. **Other (6):** `BHS`, `BRN`, `MCO`*(non-French)*, `VUT`, `KNA`, `ATG` (12) |
| `flat_tax` | Single statutory PIT rate on domestic/worldwide earned income (or 2-band near-flat with very high upper threshold) | `0.10 – 0.22` | `BGR` (`10%`), `ROU` (`10%`), `HUN` (`15%`), `EST` (`22%`, 2025 reform), `UKR` (`18%` + `5%` war levy), `BIH` (`10%`), `MKD` (`10%`), `MDA` (`12%`), `ARM` (`20%`), `UZB` (`12%`), `KGZ` (`10%`), `TJK` (`12%`), `TKM` (`10%`), `BOL` (`13%`), `AND` (`10%`), `KAZ` (`10%` up to 8,500 MCI / `15%` above, Jan 2026 Tax Code), `SRB` (`10–15%`), `MNE` (`9–15%`) (18) |
| `territorial` | Only **locally sourced** income taxed; foreign-sourced passive income & offshore remote income exempt (`0%`). Sub-mode `RemittanceTaxed=true` taxes foreign income only if remitted to domestic accounts | `0.10 – 0.20` *(local)* / `0.00` *(foreign)* | **Pure/Broad (17):** `SGP`, `HKG`, `MAC`, `MYS`, `PAN`, `CRI`, `PRY`, `GEO` (`20%` local), `GTM`, `HND`, `SLV`, `NIC`, `BLZ`, `URY`, `DOM`, `SYC`, `LBN`. **Remittance Hybrid (3):** `THA` *(post-Jan 2024 Por. 161/2566 taxes remitted post-2024 foreign income; LTR exempt)*, `MLT` *(non-dom)*, `CYP` *(non-dom)* (20) |
| `progressive_developing` | Worldwide or source-leaning progressive brackets with large informal sectors and moderate formal effective rates (includes `RUS` 2025 5-tier `13%–22%` PIT reform & `BLR` `13%/25%`) | `0.10 – 0.28` | Remaining 96 sovereign nations across LatAm (`BRA`, `ARG`, `PER`, `ECU`, `VEN`, `GUY`, `SUR`, `CUB`, `HTI`, `JAM`, `TTO`, `BRB`, `LCA`, `GRD`, `VCT`, `DMA`), Europe/CIS (`RUS`, `BLR`, `ALB`, `AZE`), Asia-Pacific (`CHN`, `IND`, `IDN`, `VNM`, `PHL`, `PAK`, `BGD`, `LKA`, `NPL`, `MMR`, `KHM`, `LAO`, `MNG`, `AFG`, `BTN`, `MDV`, `TLS`, `PNG`, `FJI`, `SLB`, `WSM`, `TON`, `PRK`), MENA (`EGY`, `MAR`, `TUN`, `DZA`, `LBY`, `JOR`, `IRQ`, `IRN`, `SYR`, `YEM`, `SDN`, `MRT`, `PSE`), and Sub-Saharan Africa (`NGA`, `ZAF`, `KEN`, `ETH`, `GHA`, `BWA`, `NAM`, `MUS`, plus 32 SSA states) (96) |

*(Sum check: `39 + 1 + 12 + 18 + 20 + 96 = 186` sovereign countries — 100% exact coverage.)*

### 1.2 Orthogonal Inbound Expat / Non-Dom Special Regimes (`ExpatRegime`)

Eligible only when `CitizenshipCountryID != ResidenceCountryID` (or returning after `>= 5–10` years abroad) and within `ExpatMaxYears`:

| ISO3 | `ExpatRegime` Key | Statutory Law & 2026 Verified Rules | Effective PIT / Foreign Passive | Duration | Eligibility / Annual Fee |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `ESP` | `beckham_24` | Art. 93 LIRPF (*Ley Beckham*) | `24%` flat up to `€600k` (`47%` above); foreign passive `0%` | `6y` | Inbound employment / DNV / startup director |
| `PRT` | `ifici_20` | IFICI (NHR 2.0, Art. 58-A EBF) | `20%` flat on eligible R&D/tech/academic wages; foreign passive `0%` | `10y` | Certified R&D, startup, higher-ed, or high-value track |
| `ITA` | `lump_sum_300k` | Art. 24-bis TUIR (*Neo-Residenti*, 2026 Budget Law) | **`€300,000/yr`** flat substitute tax on all foreign income (`€50k` per family member); alternative `impatriati` `50%` wage exemption | `15y` | Non-resident `9/10y` prior; HNWI optimal above `~$1.2M/yr` foreign income |
| `GRC` | `nondom_100k_7pct` | Art. 5A / 5B / 5C Income Tax Code | Art. 5A: **`€100,000/yr`** lump sum (`€500k` inv.); Art. 5B: **`7%`** flat for foreign retirees; Art. 5C: `50%` wage cut | `15y` (`7y` Art 5C) | Non-resident `7/8y` prior |
| `CHE` | `forfait_fiscal` | Federal/Cantonal *Pauschalbesteuerung* | Expenditure-based lump sum (`>= 7×` annual rent; min ~CHF `400k` tax base) | Indefinite | Non-Swiss citizens with **no gainful Swiss employment** |
| `GBR` | `fig_4yr` | Finance Act 2025 (effective April 6, 2025; legacy non-dom abolished) | **`0%`** UK tax on foreign income & gains (freely remittable) | `4y` | `>= 10` consecutive prior years non-UK tax resident |
| `CYP` | `nondom_sdc_exempt` | Cyprus Non-Dom SDC Exemption | `0%` tax on dividends & interest; `50%` PIT cut for salaries `> €55k` | `17y` | Non-domiciled inbound residents |
| `MLT` | `remittance_nondom` | Malta Remittance Basis | `0%` on unremitted foreign income; `0%` on foreign CGT even if remitted | Indefinite | Non-domiciled residents (`€5,000/yr` min tax if `> €35k` foreign income) |
| `NLD` | `ruling_30pct` | Dutch 30%/27% Expat Ruling | `30%` of gross salary tax-free (`27%` from 2027) | `5y` | Recruited skilled foreign specialist |
| `THA` | `ltr_exempt` | Royal Decree No. 743 (LTR Visa) | `0%` on remitted foreign income; `17%` flat PIT on local skilled wages | `10y` | Wealthy Global Citizen / Pensioner / Work-from-Thailand LTR |
| `URY` | `tax_holiday_11yr` | Uruguay Tax Residency Holiday | `0%` on foreign dividends/interest (or `7%` permanent option) | `11y` | New tax residents |
| `PRI` | `act60_resident` | Puerto Rico Act 60 + IRC §933 | `0%` on post-move capital gains; `4%` on export services | Until `2035+` | Bona fide PR resident (`183+` days/yr) |

### 1.3 Capital Gains Tax (CGT), Holding Exemptions & Exit Taxes (2026 Verified)

- **Zero-CGT Equity Jurisdictions (`CapGainsTaxRate = 0.00`)**: `SGP`, `HKG`, `MAC`, `CHE` (private wealth), `NZL` (no general equity CGT; bright-line property only), `MYS` (listed shares exempt for individuals; 10% applies only to corporate unlisted shares), `CYP` (shares exempt; local real estate 20%), `MLT` (foreign assets/listed exemptions), `LUX` (`0%` on non-substantial shares held `> 6m`), `CZE` (`0%` held `> 3y`), `SVK` (`0%` listed shares `> 1y`), `GEO` (foreign/listed exemptions), `PAN`, `CRI`, `PRY`, `URY` (foreign), `BWA` (listed BSE), `MUS`, `SYC`, plus all 12 `zero_pit` nations (`ARE`, `SAU`, `QAT`, `KWT`, `BHR`, `OMN`, `BHS`, `BRN`, `MCO`, `VUT`, `KNA`, `ATG`).
- **2025/2026 Statutory CGT Updates Applied**:
  - **`BEL`**: **10%** flat CGT on financial assets effective **Jan 1, 2026** (`€10,000` annual exemption; previously `0%`).
  - **`GBR`**: **18%** basic / **24%** higher rate (`£3,000` annual exempt amount; Business Asset Disposal Relief `18%` from April 6, 2026) -> effective sim rate `0.22`.
  - **`CAN`**: Inclusion rate remains **50%** (proposed `66.67%` hike cancelled March 2025) -> effective top sim rate `~0.24`.
  - **`IND`**: Long-term equity CGT **12.5%** (`> 12m` holding, `₹1.25 lakh` exempt) -> effective sim rate `0.13`.
  - **`ITA`**: Financial CGT `26%` (crypto `33%` in 2026) -> `0.26`.
  - **`RUS`**: Investment/CGT `13%` up to `₽2.4M` / `15%` above, with **5-year long-term holding exemption** (and `3–5y` real estate exemption).
- **Holding-Period Exemptions (`CGTLongTermExemptMonths` / `PropertyCGTExemptMonths`)**:
  - `DEU`: Equities `26.375%` (*Abgeltungssteuer*, no holding exemption); **Private Real Estate `0%` after `120m` (`10y`)** (*Spekulationsfrist*, §23 EStG) or own-occupied 3 calendar years.
  - `AUT` / `FRA`: Long-term real estate taper (`FRA` 22y/30y exemption).
  - `RUS`: Equities `60m` (`5y`, ЛДВ), Property `60m` (`36m` sole home).
  - `CZE` (`36m`), `SVK` (`12m`), `LUX` (`6m`), `HRV` (`24m`), `SVN` (`180m` full exempt), `TUR` (`24m` domestic equities / `60m` property).
  - `USA` / `AUS`: `12m` holding unlocks preferential LTCG (`0/15/20%` + `3.8%` NIIT in `USA`; `50%` CGT discount in `AUS`).
- **Statutory Exit Taxes (`ExitTaxThreshold` in 2026 real USD minor units, `0` = no exit tax)**:
  - `USA`: **`$2,000,000`** (`200_000_000`, IRC §877A net worth test — unindexed; `$910,000` gain exclusion; triggered on citizenship renunciation / 8-of-15y green card surrender).
  - `DEU`: **`$1,000,000`** (`100_000_000`, §6 AStG — `>= 1%` corporate equity after `7/12y` residency).
  - `FRA`: **`$870,000`** (`87_000_000`, €800k securities after `6/10y` residency).
  - `JPN`: **`$660,000`** (`66_000_000`, ¥100M financial assets after `5/10y` residency).
  - `ESP`: **`$4,350,000`** (`435_000_000`, €4M shares after `10/15y` residency).
  - `CAN` / `AUS` / `ZAF`: Deemed disposition on unrealized portfolio gains upon breaking tax residency (`ExitTaxThreshold = 25_000_000`, $250k practical threshold; primary home/local real estate exempt).
  - `NLD` / `NOR` / `DNK` / `SWE` / `AUT`: Substantive shareholding / deferred-gain exit tax (`100_000_000`–`300_000_000`).
  - **Zero Exit Tax (`0`)**: `SGP`, `GBR`, `CHE`, `HKG`, `MAC`, `ARE`, `SAU`, `QAT`, `KWT`, `BHR`, `OMN`, `BHS`, `BRN`, `MCO`, `IRL`, `ITA`, `PRT`, `GRC`, `CYP`, `MLT`, `EST`, `ROU`, `BGR`, `HUN`, `RUS`, `TUR`, `NGA`, `IND`, `CHN`, `BRA`, `MEX`, and all developing/territorial states without emigration mark-to-market statutes.

### 1.4 Inheritance Tax & Forced Heirship Traditions Across All 186 Nations

Four canonical `ForcedHeirship` legal traditions govern `v0.13.3` Formal Wills & Estate Distribution:

| `ForcedHeirship` Enum | Legal Mechanism | Statutory Reserved Share | Countries (`N = 186` Total) |
| :--- | :--- | :--- | :--- |
| `common_law_free` | Full testamentary freedom; disinherited spouse/minor children may only file court maintenance claim (`0%` rigid forced share) | `0%` *(minor-heir trust protection if `< 18`)* | **44 nations:** `USA`, `GBR`, `CAN`, `AUS`, `NZL`, `SGP`, `HKG`, `IRL`, `ISR`, `CYP`, `ZAF`, `NGA`*(dual)*, `KEN`, `GHA`, `UGA`, `TZA`, `ZMB`, `ZWE`, `BWA`, `NAM`, `MWI`, `SLE`, `LBR`, `GMB`, `JAM`, `TTO`, `BHS`, `BRB`, `BLZ`, `GUY`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA`, `FJI`, `PNG`, `SLB`, `VUT`, `WSM`, `TON`, `IND`*(civil)*, `MYS`*(non-Muslim civil)* |
| `civil_law_forced` | Continental / Napoleonic / East Asian / LatAm Civil Code (*Pflichtteil* `DEU`/`AUT`/`CHE`, *Réserve héréditaire* `FRA`/`BEL`/`LUX`, *Legittima* `ITA`, *Legítima* `ESP`/`BRA`/`ARG`, *Iryubun* `JPN`) | **`50%`** of intestate share for spouse & descendants (`67%` if `>= 2` children in Napoleonic `FRA`/`BEL`/`ESP`/`ITA`) | **103 nations:** Continental Europe (38: `DEU`, `FRA`, `ITA`, `ESP`, `PRT`, `NLD`, `BEL`, `LUX`, `AUT`, `CHE`, `SWE`, `NOR`, `DNK`, `FIN`, `ISL`, `POL`, `CZE`, `SVK`, `HUN`, `ROU`, `BGR`, `GRC`, `HRV`, `SVN`, `EST`, `LVA`, `LTU`, `SRB`, `ALB`, `MNE`, `BIH`, `MKD`, `MLT`, `AND`, `LIE`, `MCO`, `SMR`, `TUR`), East/SE/South Asia Civil (15: `JPN`, `KOR`, `TWN`, `CHN`, `VNM`, `THA`, `PHL`, `KHM`, `LAO`, `MAC`, `MNG`, `PRK`, `TLS`, `LKA`, `NPL`, `BTN`, `MMR` -> 17), LatAm (22: `BRA`, `MEX`, `ARG`, `CHL`, `COL`, `PER`, `VEN`, `ECU`, `BOL`, `PRY`, `URY`, `PAN`, `CRI`, `GTM`, `HND`, `SLV`, `NIC`, `DOM`, `CUB`, `HTI`, `SUR`, `PRI`), Civil-Law Africa (26: `CIV`, `CMR`, `SEN`, `RWA`, `AGO`, `MOZ`, `COD`, `COG`, `GAB`, `MDG`, `MLI`, `BFA`, `NER`, `TCD`, `BEN`, `TGO`, `GIN`, `CPV`, `BDI`, `DJI`, `MUS`, `SYC`, `ETH`, `SWZ`, `LSO`, `SSD`) |
| `cis_dependent_reserve` | Post-Soviet Civil Code (e.g. **Russian Civil Code Art. 1149** *обязательная доля*): full freedom against healthy adult heirs, mandatory reserve strictly for minor/disabled dependents | **`50%`** of intestate share **only** if heir is `< 18` or disabled/dependent | **12 nations:** `RUS`, `UKR`, `BLR`, `KAZ`, `UZB`, `GEO`, `ARM`, `AZE`, `MDA`, `KGZ`, `TJK`, `TKM` |
| `islamic_faraid` | Quranic *Faraid* fixed statutory fractions; testamentary bequest (*Wasiyyah*) capped at **`1/3`** (`33%`) of net estate. Flag `CivilWillOptOut=true` for expat non-Muslims in `ARE` (Federal Decree-Law No. 41/2022: free will or `50%` spouse / `50%` children intestate) & `BHR`/`QAT` | **`67%`** fixed statutory pool (`0%` if `CivilWillOptOut` registered by non-citizen expat) | **27 nations:** `SAU`, `ARE`*(opt-out)*, `QAT`*(opt-out)*, `KWT`, `OMN`, `BHR`*(opt-out)*, `EGY`, `MAR`, `DZA`, `TUN`, `LBY`, `JOR`, `LBN`, `IRQ`, `IRN`, `SYR`, `YEM`, `SDN`, `MRT`, `PSE`, `PAK`, `BGD`, `IDN`*(Muslim majority)*, `BRN`, `AFG`, `MDV`, `SOM` |

*(Sum check: `44 + 103 + 12 + 27 = 186` sovereign countries.)*

**Zero-Estate-Tax Direct-Heir Roster (`InheritanceTaxRate = 0.00`, 61+ nations explicitly verified):**
`SWE`, `NOR`, `AUT`, `AUS`, `CAN`*(deemed CGT only)*, `NZL`, `SGP`, `HKG`, `MAC`, `CHE`*(direct)*, `LUX`*(direct)*, `EST`, `LVA`*(direct)*, `LTU`*(direct)*, `CZE`, `SVK`, `HUN`*(direct)*, `POL`*(Group 0 direct)*, `ROU`, `BGR`*(direct)*, `PRT`*(direct)*, `HRV`*(direct)*, `SVN`*(direct)*, `SRB`*(direct)*, `CYP`, `MLT`, `MCO`*(direct)*, `AND`, `SMR`*(direct)*, `RUS`, `UKR`*(direct)*, `BLR`, `KAZ`, `UZB`, `GEO`, `ARM`, `AZE`, `ISR`, `MEX`, `CHN`, `IND`, `MYS`, `IDN`, `ARE`, `SAU`, `QAT`, `KWT`, `OMN`, `BHR`, `BHS`, `BRN`, `VUT`, `KNA`, `ATG`, `NGA`, `KEN`, `EGY`, `MAR`, `PAK`, `BGD`, `PAN`, `CRI`, `PRY`, `URY`, `ARG`*(federal)*, `PER`.

---

## 2. National State Pensions & Tax-Advantaged Retirement Systems (`v0.16.2` Across 186 Countries)

### 2.1 Curated Major Economy Calibration Table (2026 Verified Primary Data)

Anchored to **OECD *Pensions at a Glance 2025*** (OECD average net replacement rate `63.2%`, mandatory contribution avg `18.8%`), **SSA *Social Security Programs Throughout the World***, and national 2025/2026 statutory limits:

| ISO3 | Tax Regime | PIT / CGT / Estate (Exemption USD) | Forced Heirship | Ret. Age | Emp / Er Pension Rate | Vest / Full Yrs | OECD Net Repl. | Named Retirement Wrapper (EN / RU) | Wrapper Arch & Key 2026 Rules | Welfare Tier |
| :--- | :--- | :--- | :--- | :---: | :---: | :---: | :---: | :--- | :--- | :--- |
| **`USA`** | `citizenship_based` | `0.26` / `0.20` / `0.35` (`$15M`) | `common_law_free` | `67` | `6.2%` / `6.2%` | `10` / `35` | `51%` | **401(k) / IRA**<br>401(k) / IRA | `voluntary_tax_deferred` — `$24,500` 401(k) + `$7,500` IRA (`$32k` cap), `4%` typ. match, `10%` early penalty `<59.5` | `moderate_oecd` |
| **`DEU`** | `progressive_oecd` | `0.34` / `0.26` / `0.15` (`$435k`) | `civil_law_forced` | `67` | `9.3%` / `9.3%` | `5` / `45` | `53%` | **Riester / Rürup / bAV**<br>Ристер / Рюруп / bAV | `voluntary_tax_deferred` — Rürup `€30,826` (`~$33.5k`) deductible, bAV `15%` er match, `10y` prop CGT exempt | `strong_nordic_eu` |
| **`JPN`** | `progressive_oecd` | `0.30` / `0.20` / `0.25` (`$275k`) | `civil_law_forced` | `65` | `9.15%` / `9.15%` | `10` / `40` | `42%` | **iDeCo / NISA**<br>iDeCo / NISA | `voluntary_tax_deferred` — NISA `¥3.6M/yr` (`~$24k`, `¥18M` lifetime) tax-free; iDeCo up to `¥62k/m` | `moderate_oecd` |
| **`SGP`** | `territorial` | `0.14` / `0.00` / `0.00` (`—`) | `common_law_free` | `65` | `20.0%` / `17.0%` | `0` / `35` | `58%` | **CPF (OA/SA/MA)**<br>CPF (ЦПФ) | `mandatory_provident` — `37%` up to age 55 (salary ceiling), `2.5–4%` guaranteed interest, housing OA use | `provident_city_state` |
| **`TUR`** | `progressive_oecd` | `0.24` / `0.15` / `0.06` (`$70k`) | `civil_law_forced` | `62` | `9.0%` / `11.0%` | `15` / `25` | `72%` | **BES (Private Pension)**<br>БЭС (частная пенсия) | `voluntary_tax_deferred` — **`30%` state match** (*devlet katkısı*), vests full at `10y` & age `56` | `emerging_contributory` |
| **`NGA`** | `progressive_developing` | `0.16` / `0.10` / `0.00` (`—`) | `common_law_free` | `60` | `8.0%` / `10.0%` | `0` / `30` | `35%` | **PenCom RSA**<br>PenCom RSA | `mandatory_provident` — `18%` formal payroll into individual RSA (informal workers excluded) | `minimal_informal` |
| **`GBR`** | `progressive_oecd` | `0.30` / `0.22` / `0.35` (`$635k`) | `common_law_free` | `67` | `8.0%` / `5.0%`* | `10` / `35` | `54%` | **ISA / SIPP**<br>ISA / SIPP | `voluntary_tax_deferred` — ISA `£20k` (`~$25k`) tax-free + SIPP `£60k` (`~$76k`), auto-enrol `3%` er match | `moderate_oecd` |
| **`FRA`** | `progressive_oecd` | `0.34` / `0.30` / `0.22` (`$110k`) | `civil_law_forced` | `64` | `11.3%` / `16.5%` | `10` / `43` | `70%` | **PER / Assurance-vie**<br>PER / Страх. жизни | `voluntary_tax_deferred` — deductible `10%` of income (PASS `€48,060`); `2023` reform age `64` | `strong_nordic_eu` |
| **`CAN`** | `progressive_oecd` | `0.30` / `0.24` / `0.00` (`—`) | `common_law_free` | `65` | `5.95%` / `5.95%` | `1` / `40` | `45%` | **RRSP / TFSA**<br>RRSP / TFSA | `voluntary_tax_deferred` — RRSP `18%` up to `C$33,810` (`~$24.5k`) + TFSA `C$7,000` (`~$5.1k`) | `moderate_oecd` |
| **`AUS`** | `progressive_oecd` | `0.30` / `0.22` / `0.00` (`—`) | `common_law_free` | `67` | `0.0%` / `12.0%` | `0` / `35` | `53%` | **Superannuation**<br>Супераннуация | `mandatory_provident` — **`12%` SG** employer mandatory (July 2025), `A$32.5k` concessional cap, `15%` fund tax | `moderate_oecd` |
| **`CHE`** | `progressive_oecd` | `0.22` / `0.00` / `0.00` (`—`) | `civil_law_forced` | `65` | `5.3%` / `5.3%` | `1` / `44` | `58%` | **BVG / Pillar 3a**<br>BVG / Столп 3a | `voluntary_tax_deferred` — AHV Pillar 1 + mandatory BVG Pillar 2 + Pillar 3a **`CHF 7,258`** (`~$8.2k`) | `strong_nordic_eu` |
| **`NLD`** | `progressive_oecd` | `0.36` / `0.18` / `0.15` (`$30k`) | `civil_law_forced` | `67` | `8.5%` / `15.5%` | `1` / `50` | `96%` | **AOW / Pensioenfonds**<br>AOW / Пенс. фонд | `voluntary_tax_deferred` — AOW flat state pension (`2%`/yr residency) + quasi-mandatory occupational fund | `strong_nordic_eu` |
| **`SWE`** | `progressive_oecd` | `0.36` / `0.30` / `0.00` (`—`) | `civil_law_forced` | `67` | `7.0%` / `10.2%` | `3` / `40` | `62%` | **Premiepension / ISK**<br>Пенс. счет / ISK | `voluntary_tax_deferred` — NDC `16%` + funded `2.5%` Premiepension + low-flat-yield ISK wrapper | `strong_nordic_eu` |
| **`NOR`** | `progressive_oecd` | `0.33` / `0.28` / `0.00` (`—`) | `civil_law_forced` | `67` | `7.7%` / `14.1%` | `5` / `40` | `56%` | **OTP / IPS**<br>OTP / IPS | `voluntary_tax_deferred` — Folketrygden + mandatory `2%` OTP occupational + IPS voluntary | `strong_nordic_eu` |
| **`RUS`** | `progressive_developing` | `0.15` / `0.13` / `0.00` (`—`) | `cis_dependent_reserve` | `63`* | `0.0%` / `22.0%` | `15` / `30` | `35%` | **ПДС / ИИС-3**<br>ПДС / ИИС-3 | `voluntary_tax_deferred` — ПДС state co-financing up to `₽36k/yr` (10y) + `₽400k/yr` deduction; ИИС-3 `₽30M` gain exempt (`5y`+) | `emerging_contributory` |
| **`CHN`** | `progressive_developing` | `0.22` / `0.20` / `0.00` (`—`) | `civil_law_forced` | `62`* | `8.0%` / `16.0%` | `15` / `35` | `55%` | **Personal Pension**<br>Личная пенсия КНР | `voluntary_tax_deferred` — Jan 2025 reform phases age `60->63M / 55->58F`; `¥12,000/yr` (`~$1.7k`) cap, `3%` withdrawal tax | `emerging_contributory` |
| **`IND`** | `progressive_developing` | `0.18` / `0.13` / `0.00` (`—`) | `common_law_free` | `60` | `12.0%` / `12.0%` | `10` / `30` | `42%` | **EPF / NPS**<br>EPF / NPS | `mandatory_provident` — `12%+12%` salaried EPF + voluntary NPS equity/debt pension (informal excluded) | `emerging_contributory` |
| **`MYS`** | `territorial` | `0.16` / `0.00` / `0.00` (`—`) | `common_law_free` | `60` | `11.0%` / `12.0%` | `0` / `30` | `55%` | **EPF (KWSP)**<br>EPF (KWSP) | `mandatory_provident` — `11%` emp + `12–13%` er, tax-free compounding, Account 1/2/3 liquidity | `emerging_contributory` |
| **`MEX`** | `progressive_oecd` | `0.24` / `0.10` / `0.00` (`—`) | `civil_law_forced` | `65` | `2.0%` / `9.5%`* | `15` / `25` | `58%` | **AFORE**<br>AFORE | `mandatory_provident` — 2020 reform ramping employer contribution toward `13.875%` by 2030 | `emerging_contributory` |
| **`BRA`** | `progressive_developing` | `0.22` / `0.15` / `0.06` (`$50k`) | `civil_law_forced` | `64`* | `9.0%` / `20.0%` | `15` / `35` | `68%` | **PGBL / VGBL**<br>PGBL / VGBL | `voluntary_tax_deferred` — INSS PAYG + PGBL (`12%` gross deduction) / VGBL (gains-only tax, bypasses probate) | `emerging_contributory` |
| **`KOR`** | `progressive_oecd` | `0.26` / `0.20` / `0.28` (`$400k`) | `civil_law_forced` | `65` | `4.5%` / `4.5%` | `10` / `40` | `38%` | **IRP / ISA**<br>IRP / ISA | `voluntary_tax_deferred` — National Pension (`9%` transitioning upward under reform) + IRP tax credit | `moderate_oecd` |
| **`ZAF`** | `progressive_developing` | `0.28` / `0.18` / `0.20` (`$190k`) | `common_law_free` | `60` | `7.5%` / `7.5%` | `0` / `30` | `45%` | **Two-Pot RA / TFSA**<br>Двухкорз. RA / TFSA | `mandatory_provident` — Sept 2024 Two-Pot (`1/3` emergency savings pot, `2/3` locked retirement) + `R36k/yr` TFSA | `emerging_contributory` |
| **`ARE`** | `zero_pit` | `0.00` / `0.00` / `0.00` (`—`) | `islamic_faraid`* | `60` | `0.0%` / `5.8%`* | `0` / `20` | `25%`* | **DEWS / EOSB**<br>DEWS / Выход. пос. | `payg_state_only` — Expat End-of-Service Gratuity / DEWS (`5.83%–8.33%` er funded); citizens GPSSA (`5%+15%`); non-Muslim civil will opt-out | `provident_city_state` |
| **`EST`** | `flat_tax` | `0.22` / `0.22` / `0.00` (`—`) | `civil_law_forced` | `65` | `2.0%` / `20.0%` | `15` / `40` | `48%` | **II / III Pillar**<br>II / III ступень | `voluntary_tax_deferred` — `2%` + `4%` funded II Pillar + `15%` income deductible III Pillar | `moderate_oecd` |
| **`HUN`** | `flat_tax` | `0.15` / `0.15` / `0.00` (`—`) | `civil_law_forced` | `65` | `10.0%` / `13.0%` | `20` / `40` | `66%` | **NYESZ / ÖNYP**<br>NYESZ / ÖNYP | `voluntary_tax_deferred` — `20%` state tax credit on voluntary retirement savings | `moderate_oecd` |
| **`BGR`** | `flat_tax` | `0.10` / `0.10` / `0.00` (`—`) | `civil_law_forced` | `65` | `8.8%` / `11.0%` | `15` / `37` | `55%` | **UPF / VPF**<br>УПФ / ДПФ | `payg_state_only` — Mandatory universal funded II pillar (`5%`) + PAYG | `emerging_contributory` |
| **`ROU`** | `flat_tax` | `0.10` / `0.10` / `0.00` (`—`) | `civil_law_forced` | `65` | `25.0%` / `0.0%` | `15` / `35` | `58%` | **Pilon II / III**<br>Ступень II / III | `payg_state_only` — Employee-side `25%` CAS (of which `4.75%` into private Pillar II) | `emerging_contributory` |
| **`KAZ`** | `flat_tax` | `0.11` / `0.10` / `0.00` (`—`) | `cis_dependent_reserve` | `63` | `10.0%` / `3.5%` | `0` / `33` | `48%` | **ЕНПФ (ENPF)**<br>ЕНПФ | `mandatory_provident` — Mandatory `10%` emp + rising employer contribution into unified pension fund | `emerging_contributory` |
| **`ESP`** | `progressive_oecd` | `0.30` / `0.23` / `0.10` (`$110k`) | `civil_law_forced` | `66` | `4.8%` / `23.6%` | `15` / `37` | `80%` | **Plan de Pensiones**<br>Пенсионный план | `voluntary_tax_deferred` — High PAYG replacement; modest `€1,500` individual / `€8,500` workplace cap | `strong_nordic_eu` |
| **`ITA`** | `progressive_oecd` | `0.34` / `0.26` / `0.04` (`$1.08M`) | `civil_law_forced` | `67` | `9.2%` / `23.8%` | `20` / `42` | `76%` | **Fondo Pensione / TFR**<br>Пенс. фонд / TFR | `voluntary_tax_deferred` — NDC PAYG + TFR severance channeling (`€5,165` deductible) | `strong_nordic_eu` |
| **`PRT`** | `progressive_oecd` | `0.28` / `0.28` / `0.00` (`—`) | `civil_law_forced` | `66` | `11.0%` / `23.75%` | `15` / `40` | `78%` | **PPR**<br>PPR | `voluntary_tax_deferred` — High PAYG + PPR tax-favored redemption (`8%` tax after `8y`) | `strong_nordic_eu` |
| **`GRC`** | `progressive_oecd` | `0.28` / `0.15` / `0.06` (`$165k`) | `civil_law_forced` | `67` | `6.67%` / `13.33%` | `15` / `40` | `74%` | **TEKA / Private**<br>TEKA / Частный план | `payg_state_only` — e-EFKA PAYG + TEKA auxiliary funded pillar | `moderate_oecd` |
| **`NZL`** | `progressive_oecd` | `0.28` / `0.00` / `0.00` (`—`) | `common_law_free` | `65` | `3.0%` / `3.0%` | `10` / `10` | `43%` | **KiwiSaver**<br>KiwiSaver | `voluntary_tax_deferred` — Universal flat NZ Super (`10y` residency) + opt-out KiwiSaver (`3%+3%` + gov credit) | `moderate_oecd` |
| **`HKG`** | `territorial` | `0.15` / `0.00` / `0.00` (`—`) | `common_law_free` | `65` | `5.0%` / `5.0%` | `0` / `35` | `38%` | **MPF / TVC**<br>MPF / TVC | `mandatory_provident` — `5%+5%` capped at HK$1,500/m + HK$60k/yr tax-deductible TVC | `provident_city_state` |
| **`CHL`** | `progressive_oecd` | `0.22` / `0.15` / `0.12` (`$80k`) | `civil_law_forced` | `65` | `10.0%` / `4.0%`* | `0` / `35` | `48%` | **AFP / APV**<br>AFP / APV | `mandatory_provident` — Individual capitalization AFP + PGU universal basic top-up | `moderate_oecd` |

*\*Notes: `RUS` `63` = gender-averaged phased statutory age (`65M / 60F`); `CHN` `62` = post-Jan 2025 phased target (`63M / 58F` white-collar); `BRA` `64` = average (`65M / 62F`); `GBR` `5.0%` employer pension proxy reflects `3%` auto-enrolment + NIC pension share; `ARE` `5.8%` reflects statutory expat EOSB/DEWS accrual.*

### 2.2 Four Deterministic Retirement Wrapper Archetypes (All 186 Countries)

Any country without a bespoke named wrapper in §2.1 deterministically resolves to one of 4 archetypes (preserving authentic economic behavior for every one of the 186 nations):

| `WrapperArch` Enum | Default `RetAge` / `VestYrs` | Emp / Er Rate | Target Net Repl. | Wrapper Cap / Match / Early Penalty | Countries Mapped (Non-Anchor + Regional) |
| :--- | :---: | :---: | :---: | :--- | :--- |
| `mandatory_provident` | `60–65` / `0y` | `8–12%` / `10–14%` | `40%–58%` *(balance-driven)* | Mandatory payroll inflow to locked personal fund; optional `+5%` top-up; `15%` early hardship fee (`0%` housing/medical carve-out where applicable) | `SGP`, `AUS`, `MYS`, `IND`, `NGA`, `MEX`, `CHL`, `PER`, `COL`, `HKG`, `KAZ`, `ZAF`, `IDN` (`BPJS`), `KEN` (`NSSF`), `BRN` (`SPK`), `ISR`, `FJI`, `PNG`, `SLB`, `WSM`, `VUT`, `LKA` (`EPF`), `NPL`, `GHA` (`SSNIT/Tier 2`), `UGA` (`NSSF`), `TZA` (`NSSF`), `ZMB` (`NAPSA`), `RWA` (`RSSB`), `SWZ`, `GMB` |
| `voluntary_tax_deferred` | `65–67` / `5–15y` | `5–10%` / `9–18%` | `48%–78%` | Voluntary tax-deferred (`EET`) or tax-free (`TEE`) account; annual cap `= clamp(0.25 × GDPPerCapita, $2k, $35k)`; `3–5%` employer or state match; `10%` penalty + PIT before `StatRetireAge - 5` | All remaining OECD/EU/High-Income states (`USA`, `DEU`, `JPN`, `GBR`, `FRA`, `CAN`, `CHE`, `NLD`, `SWE`, `NOR`, `DNK`, `FIN`, `ISL`, `AUT`, `BEL`, `LUX`, `IRL`, `ESP`, `ITA`, `PRT`, `POL`, `CZE`, `SVK`, `SVN`, `HRV`, `EST`, `LVA`, `LTU`, `HUN`, `CYP`, `MLT`, `LIE`, `AND`, `SMR`, `MCO`, `NZL`, `KOR`, `TWN`, `TUR`, `RUS`, `BRA`, `CHN`, `PRI`) |
| `payg_state_only` | `60–65` / `15y` | `5–9%` / `10–15%` | `42%–62%` *(formal only)* | No retail tax-advantaged equity wrapper (retirement relies on statutory PAYG `TreasuryID` payout + taxable brokerage / real estate / GCC EOSB gratuity) | GCC (`ARE`, `SAU`, `QAT`, `KWT`, `BHR`, `OMN`), Non-EU Balkans/CIS (`BGR`, `ROU`, `GRC`, `SRB`, `ALB`, `MNE`, `BIH`, `MKD`, `MDA`, `UKR`, `BLR`, `GEO`, `ARM`, `AZE`, `UZB`, `KGZ`, `TJK`, `TKM`), Upper-Mid LatAm/MENA/Asia/Africa (`ARG`, `URY`, `PAN`, `CRI`, `ECU`, `BOL`, `PRY`, `DOM`, `VEN`, `CUB`, `JAM`, `TTO`, `BRB`, `BHS`, `BLZ`, `GUY`, `SUR`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA`, `EGY`, `MAR`, `TUN`, `DZA`, `JOR`, `IRN`, `LBY`, `IRQ`, `LBN`, `THA`, `VNM`, `PHL`, `MNG`, `MAC`, `MDV`, `BTN`, `BWA`, `NAM`, `MUS`, `SYC`, `CPV`, `GAB`, `TON`) |
| `informal_family_support` | `60` / `15y` *(narrow civil-service only)* | `3–5%` / `5–7%` | `15%–28%` *(formal)* / `0%` *(informal)* | ILO WSPR 2024–26 effective coverage `< 20%`; no tax-advantaged retail wrapper; formal career accrues small contributory annuity, informal workers rely on real assets & `RelChild` support | Low-income Sub-Saharan Africa (`ETH`, `AGO`, `CIV`, `CMR`, `SEN`, `ZWE`, `MOZ`, `COD`, `COG`, `MDG`, `MWI`, `MLI`, `BFA`, `NER`, `TCD`, `BEN`, `TGO`, `GIN`, `SLE`, `LBR`, `BDI`, `SOM`, `SSD`, `DJI`, `LSO`), low-income Asia/MENA/LatAm (`PAK`, `BGD`, `MMR`, `KHM`, `LAO`, `AFG`, `TLS`, `YEM`, `SDN`, `SYR`, `MRT`, `PSE`, `HTI`, `GTM`, `HND`, `SLV`, `NIC`, `PRK`) |

### 2.3 Stock-Flow Consistent (SFC) Pension & Retirement Ledger Math (`v0.16.2`)

1. **Monthly Payroll Contribution (`internal/systems/career/system.go`)**:
   - After gross salary transfer (`EmployerID -> ActorID`):
     - **Employee PAYG/Provident Share**: `empAmt = MulDiv(gross, empBps, 10_000)` transferred to `TreasuryID` (for PAYG) or `RetirementPoolID` (`KindPool`, for `mandatory_provident`), tagged `"career:pension_contrib"`.
     - **Employer Contribution**: `erAmt = MulDiv(gross, erBps, 10_000)` transferred `EmployerID -> TreasuryID` (PAYG) or `EmployerID -> RetirementPoolID` (`mandatory_provident`), tagged `"pension:employer_contrib"`.
     - Increment `pc.PensionContribMonthsByISO[taxISO3]++` and update EMA career average wage `pc.PensionAvgWageByISO[taxISO3]` (real 2026 units, preventing inflation distortion!).
2. **Statutory State Pension Formula (Paid Monthly from `TreasuryID -> ActorID` when `pc.Retired && pc.AgeYears >= cc.StatRetireAge`)**:
   - For each country `iso` where `months >= VestingMonths`:
     - `vestFrac = clamp(float64(months) / float64(FullYears*12), 0.25, 1.0)`
     - `monthlyPensionReal = avgRealWage * cc.PensionNetReplRate * vestFrac`
     - Indexed by `cc.CPIIndex / RedenomFactor[cc.Currency]`; capped at `2.5 × city.MedianFormalWage` (statutory contribution ceiling parity with real Social Security / *Beitragsbemessungsgrenze*).
   - If `months < VestingMonths` (or unvested informal worker) in current `ResidenceCountryID`, pay non-contributory **Social Old-Age Floor**: `city.MedianFormalWage * cc.PensionSocialFloorMult` (means-tested if liquid net worth `< 12 × city.MedianFormalWage`).
   - Early retirement (`Age 55..StatRetireAge-1`): permanent actuarial reduction `-0.5%/month` early (max `-30%`, matching U.S. SSA age-62 reduction); delayed claim (`StatRetireAge+1..70`): `+0.6%/month` (max `+24%`).
3. **Tax-Advantaged Retirement Wrapper (`CmdContributeRetirement`, `CmdWithdrawRetirement`)**:
   - Compounds monthly inside `RetirementAccount` tracking `Balance`, `CostBasis`, `Currency`, `TaxTreatment` (`"eet"` tax-deferred like 401k/RRSP/Rürup vs `"tee"` tax-free like Roth/ISA/NISA/TFSA/CPF), `UnlockAge`.
   - Annual contribution capped at `WrapperAnnualCapUSD` (scaled by `CPI_Index`); employer/state match minted/transferred from `EmployerID` or `TreasuryID` (`"retirement:match"`).
   - Withdrawal before `UnlockAge`: deducts `EarlyWithdrawPenalty` (`10%`–`15%`) to `TreasuryID` + marginal PIT on `"eet"` withdrawals; after `UnlockAge`, `"tee"` withdraws at `0%` tax and `"eet"` at `0.65 × IncomeTaxRate` (retiree effective bracket).

---

## 3. Welfare & Social Safety Net Tiers Across 186 Countries (`v0.16.1`)

Calibrated to **OECD *SOCX* (2025)**, **OECD Tax-Benefit Unemployment Net Replacement Rates**, **ILO *World Social Protection Report 2024–26*** (`52.4%` global / `19.1%` Africa coverage), and **World Bank *ASPIRE***:

| `WelfareTier` Enum | Public Social Spend (% GDP) | Unemp. Ins. NRR (`formal`) | Max UI Duration | Social Assistance Floor (`% city median wage`) | Eviction Grace (`v0.15/v0.16.1`) | Homelessness & Healthcare Cushion | Representative Countries (`N = 186`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- | :--- |
| `strong_nordic_eu` | `22%–32%` | `72%` | `18m` | `32%` *(housing + cash)* | `5m` | High shelter capacity, `-40%` homelessness health decay, universal healthcare | 21: `DNK`, `SWE`, `NOR`, `FIN`, `ISL`, `DEU`, `FRA`, `NLD`, `BEL`, `LUX`, `AUT`, `CHE`, `ESP`, `ITA`, `PRT`, `SVN`, `IRL`, `LIE`, `MCO`, `SMR`, `AND` |
| `moderate_oecd` | `14%–22%` | `52%` | `9m` | `18%` *(means-tested)* | `3m` | Standard shelter & food stamps (`SNAP`/Universal Credit), `-20%` distress decay | 23: `USA`, `GBR`, `CAN`, `AUS`, `NZL`, `JPN`, `KOR`, `ISR`, `CZE`, `POL`, `EST`, `LVA`, `LTU`, `SVK`, `HUN`, `HRV`, `GRC`, `CYP`, `MLT`, `TWN`, `URY`, `CHL`, `CRI` |
| `provident_city_state` | `4%–12%` *(+CPF/SWF)* | `20%` *(citizen/targeted)* | `3m` | `16%` *(citizens)* / `0%` *(expats)* | `2m` | Strong citizen public housing (`HDB`/GCC grants); strict expat visa loss on prolonged unemployment | 11: `SGP`, `HKG`, `MAC`, `ARE`, `QAT`, `KWT`, `SAU`, `BHR`, `OMN`, `BRN`, `BHS` |
| `emerging_contributory` | `5%–14%` | `40%` *(formal only)* | `5m` | `8%` *(CCT / ASPIRE)* | `2m` | Modest conditional cash transfers (*Bolsa Família*, *SASSA*, *Dibao*, `TUR` İŞKUR, `RUS` ЦЗН) | 71: `TUR`, `RUS`, `CHN`, `IND`, `BRA`, `MEX`, `ARG`, `COL`, `PER`, `ZAF`, `MYS`, `THA`, `IDN`, `VNM`, `PHL`, `ROU`, `BGR`, `SRB`, `UKR`, `BLR`, `KAZ`, `UZB`, `GEO`, `ARM`, `AZE`, `EGY`, `MAR`, `TUN`, `DZA`, `JOR`, `IRN`, `PAN`, `DOM`, `ECU`, `PRY`, `BOL`, `BWA`, `NAM`, `MUS`, `SYC`, etc. |
| `minimal_informal` | `< 5%` | `0%` | `0m` | `2%` *(emergency NGO/food)* | `1m` | No formal UI; survival driven by informal gig work & `RelParent`/`RelChild` household pooling | 60: `NGA`, `KEN`, `ETH`, `GHA`, `PAK`, `BGD`, `NPL`, `MMR`, `KHM`, `LAO`, `AFG`, `YEM`, `SDN`, `SYR`, `HTI`, `GTM`, `HND`, `SLV`, `NIC`, `VEN`, `PNG`, `COD`, `TZA`, `UGA`, `MOZ`, `MDG`, `MWI`, `MLI`, `BFA`, `NER`, `TCD`, `SOM`, `SSD`, etc. |

*(Sum check: `21 + 23 + 11 + 71 + 60 = 186` sovereign countries.)*

---

## 4. Go Schema (`worlddata.sqlite` v3 + ECS Components) & Zero-Drift Contract

### 4.1 `worlddata.sqlite` Schema v3 (`internal/storage/worlddata.go`)

Bump `const worldDataSchemaVersion = 3` and append **21 strongly typed columns** to `countries` and `WorldCountryRecord` (keeping all existing v2 columns intact in exact positional order):

```go
// Enumerated string constants (validated by packcheck & storage tests).
const (
	TaxRegimeProgressiveOECD       = "progressive_oecd"
	TaxRegimeCitizenshipBased      = "citizenship_based"
	TaxRegimeZeroPIT               = "zero_pit"
	TaxRegimeFlat                  = "flat_tax"
	TaxRegimeTerritorial           = "territorial"
	TaxRegimeProgressiveDeveloping = "progressive_developing"

	HeirshipCommonLawFree       = "common_law_free"
	HeirshipCivilLawForced      = "civil_law_forced"
	HeirshipCISDependentReserve = "cis_dependent_reserve"
	HeirshipIslamicFaraid       = "islamic_faraid"

	WrapperMandatoryProvident    = "mandatory_provident"
	WrapperVoluntaryTaxDeferred  = "voluntary_tax_deferred"
	WrapperPAYGStateOnly         = "payg_state_only"
	WrapperInformalFamilySupport = "informal_family_support"

	WelfareStrongNordicEU       = "strong_nordic_eu"
	WelfareModerateOECD         = "moderate_oecd"
	WelfareProvidentCityState   = "provident_city_state"
	WelfareEmergingContributory = "emerging_contributory"
	WelfareMinimalInformal      = "minimal_informal"
)

// New v3 fields appended to storage.WorldCountryRecord (SQLite `countries` table):
type WorldCountryFiscalV3 struct {
	TaxRegime            string  `json:"tax_regime"`
	ExpatRegime          string  `json:"expat_regime"`             // "" if none (e.g. "beckham_24", "ifici_20")
	RemittanceTaxed      bool    `json:"remittance_taxed"`         // true for THA/MLT/CYP remittance hybrids
	FEIEThresholdUSD     int64   `json:"feie_threshold_usd"`       // minor units; 13_290_000 ($132,900) for USA
	ExitTaxThresholdUSD  int64   `json:"exit_tax_threshold_usd"`   // minor units; 0 = no exit tax
	EstateExemptionUSD   int64   `json:"estate_exemption_usd"`     // minor units; 1_500_000_000 ($15M) for USA
	PropCGTExemptMonths  int     `json:"prop_cgt_exempt_months"`   // 120 for DEU, 60 for RUS/TUR, 0 if none
	EqCGTExemptMonths    int     `json:"eq_cgt_exempt_months"`     // 60 RUS, 36 CZE, 12 SVK, 6 LUX, 0 otherwise
	ForcedHeirship       string  `json:"forced_heirship"`
	CivilWillOptOut      bool    `json:"civil_will_opt_out"`       // true for ARE/BHR/QAT non-Muslim expats
	StatRetireAge        int     `json:"stat_retire_age"`          // 55..68
	PensionEmpRate       float64 `json:"pension_emp_rate"`         // 0.00..0.25
	PensionErRate        float64 `json:"pension_er_rate"`          // 0.00..0.25
	PensionVestYears     int     `json:"pension_vest_years"`       // 0..20
	PensionFullYears     int     `json:"pension_full_years"`       // 10..50
	PensionNetReplRate   float64 `json:"pension_net_repl_rate"`    // 0.00..0.98
	PensionSocialFloor   float64 `json:"pension_social_floor"`     // fraction of city median wage (0.00..0.35)
	WrapperArch          string  `json:"wrapper_arch"`
	WrapperKey           string  `json:"wrapper_key"`              // i18n key e.g. "modern.ret.usa_401k_ira"
	WrapperAnnualCapUSD  int64   `json:"wrapper_annual_cap_usd"`   // 2026 real minor units
	WrapperMatchRate     float64 `json:"wrapper_match_rate"`       // employer or state match (0.30 TUR BES)
	WelfareTier          string  `json:"welfare_tier"`
}
```

### 4.2 ECS Components (`internal/domain/modern/components.go`)

- **`CountryComponent` & `SimLODCountry`**: Embed/mirror the v3 fields above with `omitempty` JSON tags (preserving load compatibility with pre-v3 save snapshots; zero values auto-hydrate from `DefaultFullEarthDataset()` lookup by `ISO3`).
- **`SimLOD.PromoteCountryToActive` (`internal/sim/simlod.go:348-373`)**: Copy `ExitTaxThreshold: kernel.Amount(lc.ExitTaxThresholdUSD)` and all v3 fiscal/pension/welfare fields directly from `SimLODCountry`, deleting the hardcoded `200_000_000` constant.
- **`PersonComponent` Additions (`v0.16.2` / `v0.14.2`, all `omitempty`)**:
  ```go
  ActiveExpatRegime         string                      `json:"active_expat_regime,omitempty"`
  ExpatRegimeExpiresTick    kernel.Tick                 `json:"expat_regime_expires_tick,omitempty"`
  PensionContribMonthsByISO map[string]int              `json:"pension_contrib_months_by_iso,omitempty"`
  PensionAvgRealWageByISO   map[string]kernel.Amount    `json:"pension_avg_real_wage_by_iso,omitempty"`
  RetirementAccounts        []RetirementAccount         `json:"retirement_accounts,omitempty"`
  ```
  where `RetirementAccount` holds `{CountryISO3, WrapperKey, Currency, TaxTreatment ("eet"|"tee"), Balance, CostBasis, YTDContrib, UnlockAge, EarlyPenaltyRate}`.
- **New `DefaultAttributions()` entries in `fullearth.go`**: Add `oecd_tax_pensions` (OECD *Taxing Wages 2026*, *Pensions at a Glance 2025*, *SOCX*), `ilo_wspr` (ILO *World Social Protection Report 2024–26*), `worldbank_aspire` (World Bank *ASPIRE*, CC BY 4.0), and `ssa_ssptw` (U.S. SSA *Social Security Programs Throughout the World*, Public Domain).

### 4.3 Zero-Drift Validation Contract (`packs/packcheck.go` + `internal/storage/fiscal_profiles_test.go`)

1. **Core-6 `geography.yaml` <-> `fullearth.go` Exact Parity Guard**: `packcheck.Check` asserts for all 6 active countries (`USA`, `DEU`, `JPN`, `SGP`, `TUR`, `NGA`) that `IncomeTaxRate`, `CapGainsTaxRate`, `InheritanceTaxRate`, `ExitTaxThreshold`, and v3 fields match `storage.DefaultFullEarthDataset()` within `1e-6`. Any manual edit to one file without the other fails `make check`.
2. **186-Country Completeness & Range Gate**:
   - Exactly `186` distinct ISO3 records and `1,116` cities.
   - Every record has valid non-empty `TaxRegime`, `ForcedHeirship`, `WrapperArch`, `WelfareTier`, and `WrapperKey` resolving in both `en.yaml` and `ru.yaml` with `ansi.StringWidth(shortLabel) <= 18` cells.
   - Strict zero-tax invariants: `TaxRegime == "zero_pit"` $\implies$ `IncomeTaxRate == 0 && CapGainsTaxRate == 0 && InheritanceTaxRate == 0`; `USA` strictly `TaxRegime == "citizenship_based" && FEIEThresholdUSD == 13_290_000 && EstateExemptionUSD == 1_500_000_000 && ExitTaxThresholdUSD == 200_000_000`.
   - Zero-estate-tax regression test asserting `InheritanceTaxRate == 0.0` for all 61+ verified zero-estate-tax nations (`SWE`, `NOR`, `AUT`, `AUS`, `CAN`, `NZL`, `SGP`, `HKG`, `EST`, `RUS`, `CHN`, `IND`, `MEX`, `ISR`, `ARE`, `QAT`, `KWT`, `BHR`, `OMN`, `SAU`, `BHS`, `BRN`, `MCO`, `NGA`, etc.).
3. **Politics Floor Guard (`internal/systems/politics/system.go` & `commands_politics.go`)**: Replace hardcoded `0.05` floor with `minPITFloor(cc.TaxRegime)` (`0.00` for `zero_pit`, `0.05` otherwise) and prevent populist coalitions from inventing estate taxes in constitutional zero-estate-tax GCC/microstate regimes without a dedicated macro shock event.
4. **SFC Conservation & Determinism Gate**: All pension deductions, employer matches, state pension payouts, retirement withdrawals, early penalties, estate taxes above `EstateExemptionUSD`, and welfare transfers pass `ws.Ledger.VerifyConservation()` and `TestDeterminism -count=5`.

---

## 5. Recommended User Alignment Questions (Before Implementation)

1. **Cross-Border Pension Portability (`v0.14.x` + `v0.16.2`)**: Should emigrating characters accumulate separate per-country `PensionContribMonthsByISO` records with automatic vesting-year totalization across EU/OECD treaties (paying pro-rata pensions from each country worked in), or simplify to one portable career credit pool paid solely by the retirement country? *(Recommended: Per-ISO3 tracking + EU/OECD totalization — ~35 LOC extra, high global mobility realism.)*
2. **Expat / Non-Dom Tax Regimes UX (`v0.14.2` / `v0.19.2`)**: Should special regimes (`ESP` Beckham, `PRT` IFICI, `ITA` €300k, `GRC` 7%/€100k, `GBR` 4y FIG, `CHE` *Forfait*) require an explicit opt-in action (`CmdElectExpatTaxRegime`) showing upfront savings/fee via `Preview()`, or apply automatically upon qualifying relocation? *(Recommended: Explicit opt-in command with `Preview()`, giving HNWI/nomad players a real strategic decision.)*
3. **Forced Heirship & *Faraid* Enforcement (`v0.13.3` / `v0.19.2`)**: In `civil_law_forced` and `islamic_faraid` jurisdictions, should statutory reserved shares be strictly enforced on death/succession (with authentic relief via `ARE` non-Muslim civil wills and `DEU`/`FRA` cash-claim buyout for family businesses), or expose a Sandbox toggle to disable forced heirship? *(Recommended: Strict enforcement in Standard mode with authentic UAE opt-out & business buyout, plus optional Sandbox toggle.)*

---

## Sources

- **OECD *Taxing Wages 2026*** (2025 tax year; OECD avg tax wedge `35.1%`, country extremes): https://www.oecd.org/
- **OECD *Pensions at a Glance 2025*** (statutory ages, OECD avg net replacement `63.2%`, mandatory contribution avg `18.8%`, country replacement rates): https://www.oecd.org/
- **OECD Social Expenditure Database (*SOCX*) & Tax-Benefit Unemployment Replacement Rates**: https://www.oecd.org/
- **ILO *World Social Protection Report 2024–26*** (`52.4%` global coverage, `79.6%` old-age coverage, `19.1%` Africa, `25.3%` Europe/Central Asia GDP share): https://www.ilo.org/
- **World Bank *ASPIRE*** (Atlas of Social Protection Indicators of Resilience and Equity): https://www.worldbank.org/
- **PwC *Worldwide Tax Summaries*** (zero-PIT, territorial, flat-tax, Belgium 2026 `10%` CGT, Malaysia unlisted-share CGT, Italy `2026` crypto/lump-sum, Greece Non-Dom): https://taxsummaries.pwc.com/
- **EY *Worldwide Estate and Inheritance Tax Guide*** & OECD *Inheritance Taxation in OECD Countries* (zero-estate-tax rosters, Japan/Korea/Germany/UK/France rates & forced heirship): https://www.ey.com/
- **IRS Rev. Proc. (2026 Inflation Adjustments) & OBBBA (July 4, 2025)** (`FEIE $132,900`, IRC §877A `$2M` net worth / `$910k` gain exclusion / `$211k` tax liability test, `$15M` federal estate exemption, `401(k) $24,500` / `IRA $7,500`): https://www.irs.gov/
- **UK HM Revenue & Customs (`gov.uk`)** (April 6, 2025 4-year FIG regime, CGT `18%/24%`, ISA `£20k` / SIPP `£60k`, State Pension `10y/35y` & age `66->67` transition 2026–2028): https://www.gov.uk/
- **U.S. Social Security Administration (*SSA* & *SSPTW*)** (OASDI `6.2%+6.2%`, 40 credits, FRA `67`, international pension statutes): https://www.ssa.gov/
- **Australian Taxation Office (*ATO*)** (`12%` Superannuation Guarantee from July 1, 2025; `A$32,500` concessional cap): https://www.ato.gov.au/
- **Malaysia Government / KWSP (`malaysia.gov.my`)** (EPF `11%` employee / `12–13%` employer): https://www.malaysia.gov.my/
- **Ministry of Finance of the Russian Federation (`minfin.gov.ru`) / Bank of Russia (`cbr.ru`) / `kremlin.ru`** (2025 progressive PIT `13%–22%`, ПДС `₽36k/yr` 10y co-financing & `₽400k` tax deduction, ИИС-3 `₽30M` exemption, Civil Code Art. 1149): https://minfin.gov.ru/
- **UAE Legislation Portal (`uaelegislation.gov.ae`)** (Federal Decree-Law No. 41 of 2022 on Civil Personal Status for Non-Muslims): https://uaelegislation.gov.ae/
- **South Africa National Treasury (`treasury.gov.za`)** (Two-Pot Retirement System, Sept 1, 2024): https://www.treasury.gov.za/
- **State Council Information Office of China (`scio.gov.cn`) / `gov.cn`** (Jan 1, 2025 phased retirement age reform `60->63M`, `50/55->55/58F`; `12,000 CNY` Personal Pension): https://www.gov.cn/
- **Revenue Department of Thailand (`rd.go.th`)** (Orders Por. 161/2566 & Por. 162/2566 foreign-income remittance taxation; Royal Decree No. 743 LTR exemption): https://www.rd.go.th/
- **French Ministry of Economy (`economie.gouv.fr`)** (*Plan d'Épargne Retraite* PER & 2026 PASS `€48,060`): https://www.economie.gouv.fr/
