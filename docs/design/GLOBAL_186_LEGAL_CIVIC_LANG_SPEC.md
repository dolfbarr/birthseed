# Global 186-Country Legal, Healthcare, Civic Politics & Languages Specification

- **Target Releases:** `v0.11.0` (Healthcare Regimes), `v0.12.1` (Divorce/Marital Property), `v0.13.1` (Gender Transition Tiers), `v0.14.0` / `v0.14.1` (Languages & Visa Inadmissibility), `v0.17.0` (Sentencing Punitiveness), `v0.17.2` (Civic Office & Electoral Politics), `v0.19.0` (`worlddata.sqlite` Schema v3), `v0.19.2` (Full 186-Country Internationalization Final Pass)
- **Codebase Baseline Audited:** `main` (`v0.8.0`) + `.worktrees/feat-v081-global-186-birth` (`v0.8.1` in progress)
- **Scope:** Exact, mutually exclusive, deterministic lookup tables covering all **186 ISO3 countries** emitted by `storage.DefaultFullEarthDataset()` (`internal/storage/fullearth.go`). Zero runtime network calls; 100% deterministic offline lookup.

---

## 1. Codebase Audit Findings (Pre-Implementation Gaps)

1. **`internal/storage/fullearth.go` (`186` countries: `66` curated anchors + `120` extended sovereigns):**
   - Uses **12 actual `RegimeType` strings** (not the 8-value shorthand): `parliamentary_democracy` (26), `parliamentary_republic` (37), `presidential_republic` (61), `federal_republic` (14), `semi_presidential` (12), `constitutional_monarchy` (10), `transitional_republic` (10), `state_capitalist` (7), `absolute_monarchy` (5), `special_admin_region` (2), `city_state_republic` (1: `SGP`), `federated_monarchy` (1: `ARE`). Neither `one_party` nor `military_junta` exists yet; `state_capitalist` conflates Leninist one-party states (`CHN`, `VNM`, `LAO`, `CUB`, `PRK`), Iran's theocratic republic (`IRN`), and Myanmar's military junta (`MMR`), while `transitional_republic` conflates Sahel/Central African military juntas (`MLI`, `BFA`, `NER`, `GIN`, `GAB`) with fragmented/conflict states (`LBY`, `YEM`, `SDN`, `HTI`, `AFG`).
   - Uses **7 `Region` values**: `north_america` (4), `europe` (47), `east_asia` (13 — includes Central Asia), `south_southeast_asia` (19), `mena` (22), `latin_america_oceania` (40), `sub_saharan_africa` (41). *(Incidental bug noted at `fullearth.go:369-377`: `applyEmpiricalCountryBaselines` switches on non-existent region keys `"se_asia"`, `"oceania"`, `"latam"`, `"south_asia"`, `"central_asia"`.)*
2. **`internal/domain/modern/components.go` & `internal/systems/politics/system.go`:**
   - `CountryComponent` omits `RegimeType`, `EducationFundingMult`, and healthcare/legal profile fields; `SimLODCountry` stores `RegimeType` but promotion never forwards it to `CountryComponent`.
   - `politics.System.Tick()` executes uniform 48-tick competitive coalition flips (`pro_market`/`centrist`/`populist`/`state_capitalist`) on every active country, including absolute monarchies (`SAU`, `QAT`) and one-party states (`CHN`, `VNM`).
   - `commands_politics.go` implements only `CmdLobbyPolicy` (`Actor -> TreasuryID`). No civic officeholding, campaign war chest, election candidacy, or executive policy levers exist yet.
3. **`internal/statsdb/names.go` (`main` vs `v0.8.1` worktree):**
   - `main` has `17` culture pools covering `119` ISO3 codes (`67` countries fall back to `"anglo"`) and only `30` `nationalityByISO` entries.
   - `.worktrees/feat-v081-global-186-birth` expands to `23` pools (`+central_african`, `+south_asian_muslim`, `+persian`, `+greek`, `+caucasus`, `+pacific`), maps all `186` ISO3 codes, and populates all `186` `nationalityByISO` entries — **but retains 12 major linguistic/ethnic pool misalignments** (audited in Section 3.4) that must be split before `v0.19.2`.

---

## 2. 186-Country Healthcare Regimes & Statutory Paid Sick Leave (`v0.11.0`, `v0.19.2`)

Calibrated to **WHO Global Health Expenditure Database (GHED)** out-of-pocket share of Current Health Expenditure (`OOP%CHE` / World Bank `SH.XPD.OOPC.CH.ZS`, clamped to `[0.08, 0.75]`) and **ILO / WORLD Policy Analysis Center** statutory paid sick leave rules.

### 2.1 Four Canonical Healthcare Regimes

| Regime Code | Financing Model | Representative Anchors (WHO `OOP%CHE`) | Default OOP Band | Gameplay Mechanics (`v0.11.0`) |
| :--- | :--- | :--- | :---: | :--- |
| `universal_tax_funded` (`UTF`) | Beveridge / NHS / universal general-tax public hospitals & clinics | `GBR` (0.16), `SWE` (0.13), `NOR` (0.14), `DNK` (0.14), `CAN` (0.15), `AUS` (0.16), `ESP` (0.21), `ITA` (0.22), `BRA` (0.27), `RUS` (0.31), `THA` (0.10), `CUB` (0.10), `SAU` (0.14) | `0.08 – 0.32` | Zero mandatory payroll health premium; low acute/chronic cash bill (`bill * OOPShare`); elective/specialist wait friction (`+1` tick recovery unless `health_plan_plus` private rider). |
| `universal_social_insurance` (`USI`) | Bismarck statutory sickness funds, Single-Payer NHI, MediShield+CPF, or CBHI | `FRA` (0.09), `NLD` (0.10), `JPN` (0.12), `DEU` (0.13), `CZE` (0.14), `POL` (0.16), `ISR` (0.20), `CHE` (0.26), `SGP` (0.29), `KOR` (0.31), `TWN` (0.32), `CHN` (0.34), `RWA` (0.12) | `0.09 – 0.34` | Mandatory payroll/income contribution (`3.5%–7.5%` deducted in `accounting` or CPF MediSave); fast clinical access; moderate co-pay (`bill * OOPShare`); `health_plan_plus` caps catastrophic co-pays at `5%`. |
| `mixed_employer_public` (`MEP`) | Segmented public funds + employer-sponsored or dual private tier | `USA` (0.11 insured / `0.85` uninsured), `TUR` (0.17), `COL` (0.15), `ARG` (0.25), `CHL` (0.31), `MEX` (0.38), `ZAF` (0.08 public / dual private), `ARE` (0.10), `MYS` (0.37), `KEN` (0.24) | `0.08 – 0.44` | Formal job (`Rung >= 1`) or `health_plan_plus` grants insured rate (`OOPShare`); unemployed/informal workers face `2.2x` OOP multiplier (in `USA`/`PRI`: uninsured inpatient shock `0.75` OOP, capped only by bankruptcy/Medicaid floor). |
| `high_out_of_pocket` (`HOP`) | Fragmented public capacity; households self-finance care & pharmaceuticals | `NGA` (0.72), `BGD` (0.75 cap; actual `79.3%`), `PAK` (0.57), `EGY` (0.58), `IND` (0.48), `PHL` (0.44), `VNM` (0.39), `IDN` (0.35), `UKR` (0.48), `ARM` (0.75), `AZE` (0.62) | `0.35 – 0.75` | Heavy direct cash outflow on acute/chronic episodes (`bill * OOPShare`); major driver of medical debt / savings drawdown unless `health_plan_plus` private insurance is held (`-55%` OOP). |

*(All 186 countries are assigned an explicit regime and calibrated `OOPShare` in Section 6; counts: `UTF` = 51, `USI` = 36, `MEP` = 34, `HOP` = 65 -> total 186.)*

### 2.2 Statutory Paid Sick Leave Tiers (`PaidSickTier`)

Mapped cleanly to monthly tick wage replacement during temporary medical disability (`v0.11.0`):

| Tier Code | Statutory Protection | Duration Cap (Months of Covered Leave) | Wage Replacement | Representative Countries |
| :--- | :--- | :---: | :---: | :--- |
| `comprehensive` (`C`) | Strong employer continuation (`2–6w` at `90–100%`) + public sickness fund (`65–80%` up to `6–18m`) | `12m` | `100%` (m1), `75%` (m2–12) | `DEU`, `SWE`, `NOR`, `DNK`, `FIN`, `NLD`, `BEL`, `AUT`, `CHE`, `FRA`, `ESP`, `ITA`, `PRT`, `LUX`, `ISL`, `POL`, `CZE`, `SVK`, `SVN`, `HRV`, `EST`, `LVA`, `LTU`, `ROU`, `HUN`, `BGR`, `GRC`, `RUS`, `BLR`, `BRA`, `CRI`, `URY`, `CUB`, `ISR`, `AUS`, `NZL`, `SGP` (60d hosp @ 100%) |
| `moderate` (`M`) | Statutory flat-rate SSP, waiting-day social insurance (`50–67%`), or `10–30d` formal employer mandate | `6m` | `70%` (m1), `55%` (m2–6) | `GBR` (28w flat SSP), `IRL`, `CAN` (EI sickness), `JPN` (no short-term statute; `67%` `shōbyō teatekin` day 4+), `KOR`, `TWN`, `CHN`, `HKG`, `MAC`, `TUR`, `MEX`, `ARG`, `CHL`, `COL`, `PER`, `ZAF`, `SAU`, `ARE`, `QAT`, `KWT`, `OMN`, `BHR`, `MYS`, `THA`, `VNM`, `IDN`, `KAZ`, `UKR`, `SRB`, `BIH`, `MNE`, `MKD`, `ALB`, `MDA`, `GEO`, `ARM`, `AZE`, `CYP`, `MLT`, `AND`, `LIE`, `MCO`, `SMR`, `MUS`, `SYC`, `BWA`, `NAM`, `MAR`, `TUN`, `DZA`, `JOR`, `EGY`, `IRN` |
| `minimal` (`L`) | Zero federal mandate (`USA`: 0% federal; state-fragmented) or formal-only short cap (`<=12d`) with high informal exclusion | `1m` (formal only; `0m` informal) | `50%` (m1 formal only), `0%` after | `USA` (no federal paid sick leave; `Rung >= 2` corporate benefit grants `1m` paid PTO buffer), `PRI`, `NGA` (12d formal only), `IND` (ESI formal subset), `PAK`, `BGD`, `PHL`, `LKA`, `NPL`, `MMR`, `KHM`, `LAO`, `AFG`, `HTI`, most low-income SSA / Central America / conflict states |

---

## 3. 186-Country Languages, Multilingualism & Cultural Naming (`v0.14.0`, `v0.14.1`, `v0.19.2`)

### 3.1 Compact 22 Macro-Language Set

Designed to prevent UI bloat while giving every character born in any of the 186 countries authentic native language(s) and meaningful global reach:

| # | Macro-Language ID | Geographic Footprint (Primary / Co-Official) | FSI Difficulty Class (for EN native) | Family Cluster (Same-Family `-35%` Learn Time) |
| ---: | :--- | :--- | :---: | :--- |
| 1 | `english` | 38+ nations (`USA`, `GBR`, `CAN`, `AUS`, `NZL`, `IRL`, `SGP`, `PHL`, `IND`, `NGA`, `ZAF`, `KEN`, `GHA`, Caribbean, Pacific) | Cat I (`1.0x`) | `germanic` |
| 2 | `spanish` | 20 nations (`ESP`, `MEX`, `ARG`, `COL`, `CHL`, `PER`, `VEN`, `ECU`, `BOL`, `PRY`, `URY`, `PAN`, `CRI`, `GTM`, `HND`, `SLV`, `NIC`, `DOM`, `CUB`, `PRI`) | Cat I (`1.0x`) | `romance` |
| 3 | `french` | 28 nations (`FRA`, `BEL`, `CHE`, `CAN`, `LUX`, `MCO`, `HTI`, `MAR`, `DZA`, `TUN`, `LBN`, `SEN`, `CIV`, `CMR`, `COD`, `COG`, `GAB`, `MLI`, `BFA`, `NER`, `TCD`, `BEN`, `TGO`, `GIN`, `BDI`, `RWA`, `MDG`, `DJI`, `MUS`, `SYC`, `VUT`) | Cat I (`1.0x`) | `romance` |
| 4 | `german` | 5 nations (`DEU`, `AUT`, `CHE`, `LIE`, `LUX`) | Cat II (`1.25x`) | `germanic` |
| 5 | `russian` | 4 official (`RUS`, `BLR`, `KAZ`, `KGZ`) + wide regional utility across post-Soviet Eurasia | Cat III (`1.5x`) | `slavic` |
| 6 | `mandarin` | 5 economies (`CHN`, `TWN`, `SGP`, `HKG`, `MAC` — Sinitic macro-group) | Cat IV (`2.2x`) | `sinitic` |
| 7 | `arabic` | 21 Arab League states (`EGY`, `SAU`, `ARE`, `QAT`, `KWT`, `OMN`, `BHR`, `JOR`, `LBN`, `IRQ`, `MAR`, `DZA`, `TUN`, `LBY`, `SYR`, `YEM`, `SDN`, `MRT`, `PSE`, `SOM`, `DJI`) | Cat IV (`2.2x`) | `semitic` |
| 8 | `portuguese` | 7 Lusophone states (`BRA`, `PRT`, `AGO`, `MOZ`, `CPV`, `TLS`, `MAC`) | Cat I (`1.0x`) | `romance` |
| 9 | `hindi_urdu` | 3 states (`IND`, `PAK`, `FJI` Fiji Hindi) | Cat III (`1.5x`) | `indo_aryan` |
| 10 | `japanese` | `JPN` | Cat IV (`2.2x`) | `japonic` |
| 11 | `korean` | `KOR`, `PRK` | Cat IV (`2.2x`) | `koreanic` |
| 12 | `turkish` | `TUR`, `AZE` (high mutual intelligibility), `CYP` (co-official) | Cat III (`1.5x`) | `turkic` |
| 13 | `italian` | `ITA`, `SMR`, `CHE` | Cat I (`1.0x`) | `romance` |
| 14 | `dutch` | `NLD`, `BEL`, `SUR` | Cat I (`1.0x`) | `germanic` |
| 15 | `polish` | `POL` | Cat III (`1.5x`) | `slavic` |
| 16 | `indonesian_malay` | `IDN`, `MYS`, `BRN`, `SGP` | Cat II (`1.25x`) | `austronesian` |
| 17 | `swahili` | `TZA`, `KEN`, `UGA`, `RWA`, `COD` | Cat II (`1.25x`) | `bantu` |
| 18 | `persian` | `IRN`, `AFG` (Dari), `TJK` (Tajik) | Cat III (`1.5x`) | `iranian` |
| 19 | `vietnamese` | `VNM` | Cat III (`1.5x`) | `austroasiatic` |
| 20 | `thai` | `THA` (high mutual intelligibility with `LAO`) | Cat III (`1.5x`) | `kra_dai` |
| 21 | `nordic` | `SWE`, `NOR`, `DNK`, `ISL`, `FIN` (Swedish co-official) | Cat I (`1.0x`) | `germanic` |
| 22 | `local_national` | Parameterized by birth ISO3 (`local_national:<ISO3>`) for distinct national languages not in 1–21 (e.g., `GRC` Greek, `UKR` Ukrainian, `ROU`/`MDA` Romanian, `HUN` Hungarian, `CZE` Czech, `SRB`/`HRV`/`BIH`/`MNE` BCMS, `ISR` Hebrew, `BGD` Bengali, `ETH` Amharic, `PHL` Filipino, `UZB` Uzbek, `MMR` Burmese, `KHM` Khmer). Matches ONLY identical ISO3 (plus `ROU`<->`MDA` and `SRB`<->`HRV`<->`BIH`<->`MNE` mutual-intelligibility pairs). | Cat III (`1.5x`) | `national` |

### 3.2 English Proficiency Tiers (EF EPI 2024 + Official Status)

Every country has an `EnglishProficiencyTier` (`high` / `moderate` / `low`) determining baseline English fluency acquired automatically during secondary education (ages `6–18`), scaled by hidden `INT` (`±10`) and `ChildSchoolPlan` (`private`: `+12`, `tutored`: `+6`):

| Tier | Empirical Anchor (EF EPI 2024 / Official Status) | Age-18 Baseline Fluency (`0–100`) | CEFR Band | Representative Countries |
| :--- | :--- | :---: | :---: | :--- |
| `high` (`H`) | Native/Official English OR EF EPI `>= 550` (`Very High` / `High`) | `100` (if `english` in `PrimaryLangs`), else `68` (`60–78`) | `C2` / `B2–C1` | `USA`, `GBR`, `CAN`, `AUS`, `NZL`, `IRL`, `SGP` (609), `NLD`, `NOR`, `SWE`, `DNK`, `FIN`, `ISL`, `DEU` (598), `AUT`, `CHE`, `BEL`, `LUX`, `POL` (588), `HRV`, `PRT`, `ROU`, `GRC`, `CYP`, `MLT`, `EST`, `LVA`, `LTU`, `SRB`, `SVN`, `SVK`, `CZE`, `HUN`, `ISR`, `ZAF` (594), `KEN` (581), `PHL` (570), `MYS` (566), `ARG` (562), `NGA` (557), `GHA`, `HKG`, `BWA`, `MUS`, `SYC`, `JAM`, `TTO`, `BHS`, `BRB`, `GUY`, `BLZ`, `FJI` |
| `moderate` (`M`) | EF EPI `500 – 549` (`Moderate`) OR post-colonial English education medium | `45` (`35–55`) | `B1` | `ESP` (538), `RUS` (532), `ITA` (528), `CHL` (525), `FRA` (524), `KOR` (523), `TWN`, `UKR`, `BLR`, `BGR`, `ALB`, `BIH`, `MNE`, `MKD`, `MDA`, `GEO`, `ARM`, `AND`, `LIE`, `MCO`, `SMR`, `PRI`, `CRI`, `URY`, `PER`, `PAN`, `DOM`, `CUB`, `IND` (490; urban/tertiary English medium), `PAK`, `LKA`, `NPL`, `BTN`, `MDV`, `ARE`, `QAT`, `BHR`, `KWT`, `LBN`, `VNM` (498), `IDN`, `BRN`, `MAC`, `ETH`, `TZA`, `UGA`, `RWA`, `ZMB`, `ZWE`, `NAM`, `MWI`, `SLE`, `LBR`, `GMB`, `SWZ`, `LSO`, `CMR`, `PNG`, `SLB`, `VUT`, `WSM`, `TON`, `SUR` |
| `low` (`L`) | EF EPI `< 500` (`Low` / `Very Low`) & non-Anglophone schooling | `20` (`12–28`) | `A1–A2` | `TUR` (497), `BRA` (466), `JPN` (454), `MEX` (~450), `CHN`, `COL`, `VEN`, `ECU`, `BOL`, `PRY`, `GTM`, `HND`, `SLV`, `NIC`, `HTI`, `SAU`, `OMN`, `EGY`, `MAR`, `DZA`, `TUN`, `JOR`, `IRQ`, `IRN`, `LBY`, `SYR`, `YEM`, `SDN`, `MRT`, `PSE`, `THA`, `KHM`, `LAO`, `MMR`, `BGD`, `AFG`, `TLS`, `KAZ`, `UZB`, `KGZ`, `TJK`, `TKM`, `AZE`, `MNG`, `PRK`, `AGO`, `MOZ`, `COD`, `COG`, `CIV`, `SEN`, `MLI`, `BFA`, `NER`, `TCD`, `BEN`, `TGO`, `GIN`, `GAB`, `MDG`, `CPV`, `BDI`, `SOM`, `SSD`, `DJI` |

### 3.3 Gameplay Fluency Curve & Cross-Border Mechanics (`v0.14.0` / `v0.14.1`)

- **Fluency Scale (`0–100` -> CEFR):** `0–19` (`A1`), `20–39` (`A2`), `40–59` (`B1`), `60–79` (`B2`), `80–94` (`C1`), `95–100` (`C2 / Native`).
- **Acquisition Channels:**
  1. **Birth / Childhood:** `100` in primary country language(s); age-18 English floor from `EnglishProficiencyTier`.
  2. **Language Course (`CmdTakeLanguageCourse`):** `6 BW`, monthly tuition `0.08x` city median wage (`Actor -> HouseholdPoolID`); gains `+5.5 / FSIDifficulty * (1 + (INT-10)*0.04) * familyBonus` per month (capped at `85 / C1` without immersion).
  3. **In-Country Immersion:** Automatic `+2.5 / FSIDifficulty` per month residing in a country speaking that language (`+4.0` if employed onsite or enrolled in local university; reaches `95+` over `2–4y`).
  4. **Slow Unused Decay:** `-0.35/mo` when unused and `< 85` (floor at `35` once `B2` earned; native `>= 95` never decays).
- **Mechanical Modifiers (via `ComputeLogOdds`):**
  - **Foreign Job Hiring (`apply_job` / interviews):** Local language `< B2 (60)`: `-0.95` log-odds (`-1.45` in `legal`/`healthcare`/`public_policy`); waived to `-0.25` in `tech`/`finance`/`research` roles if target country has `EnglishProficiencyTier == "high"` and actor has `English >= 75` (`B2+`).
  - **Study Abroad Admissions (`v0.14.1`):** Requires `>= 60 (B2)` in host primary language OR `>= 70 (B2+)` in `english` for English-taught programs (available in `high`/`moderate` EN countries).
  - **Naturalization / Citizenship (`v0.14.0`):** Hard gate `>= 50 (B1)` in at least one host primary language (reflecting real `B1` citizenship exams in `DEU`, `FRA`, `GBR`, `NLD`, `CHE`, `ESP`, `ITA`, `JPN`, `KOR`, `RUS`).

### 3.4 Audit of `internal/statsdb/names.go` Culture Pools

Comparing `main` (`17` pools, `67` unmapped ISO3) and `.worktrees/feat-v081-global-186-birth` (`23` pools, `186` mapped): `v0.8.1` eliminates the `"anglo"` fallback bug and adds all `186` `nationalityByISO` demonyms, **but 12 major cross-cultural pool collisions remain**. For `v0.19.2`, expand from `23 -> 37` pools (preserving strict **even = male, odd = female** index alternation required by `GenerateRelativeIdentity` at `names.go:579-584`):

| # | Current `v0.8.1` Misalignment | Affected ISO3 | Recommended New / Split Culture Pool(s) (`v0.19.2`) |
| ---: | :--- | :--- | :--- |
| 1 | Anatolian `turkish` names (`Emre Yilmaz`) used in Central Asia | `KAZ`, `UZB`, `KGZ`, `TKM` | **`central_asian_turkic`** (`Nurlan/Aigerim/Timur/Madina` + `Akhmetov/Karimov/Suleimenov/Alimov/Bekturov/Nazarov`) |
| 2 | `POL`/`CZE`/`SVK` lumped into `balkan_slavic` (`Djordjevic`) | `POL`, `CZE`, `SVK` | **`west_slavic`** (`Jakub/Zofia/Mateusz/Katarzyna/Lukas/Tereza` + `Kowalski/Nowak/Novak/Svoboda/Dvorak/Kovac`) |
| 3 | `EST`/`LVA`/`LTU` lumped into `nordic` (`Lindqvist`/`Hansen`) | `EST`, `LVA`, `LTU` | **`baltic`** (`Mantas/Ieva/Janis/Liga/Rasmus/Kertu` + `Kazlauskas/Jankauskas/Berzins/Kalnins/Tamm/Saar`) |
| 4 | `HUN` lumped into `balkan_slavic` | `HUN` | **`hungarian`** (`Bence/Eszter/Mate/Hanna/Gabor/Reka` + `Nagy/Kovacs/Toth/Szabo/Varga/Kiss`) |
| 5 | `ROU` mapped to `italian` (`Conti`), `MDA` to `east_slavic` | `ROU`, `MDA` | **`romanian`** (`Andrei/Elena/Alexandru/Ioana/Mihai/Maria` + `Popescu/Ionescu/Popa/Radu/Dumitrescu/Munteanu`) |
| 6 | `ALB` mapped to `balkan_slavic` | `ALB` | **`albanian`** (`Arben/Elira/Dritan/Besa/Erion/Arta` + `Hoxha/Shehu/Krasniqi/Berisha/Gashi/Kola`) |
| 7 | `ISR` mapped to Arabic `mena` (`Omar Al-Rashid`) | `ISR` | **`hebrew_israeli`** (`Noam/Noa/Ori/Maya/Itai/Tamar/Eitan/Yael` + `Cohen/Levi/Mizrahi/Peretz/Biton/Friedman`) |
| 8 | `east_asian` blends `CHN`+`KOR`+`MNG` -> hybrid `Jihoon Wang` | `CHN`, `TWN`, `HKG`, `MAC`, `KOR`, `PRK`, `MNG` | Split into **`chinese`**, **`korean`**, and **`mongolian`** (`Bat-Erdene/Bolormaa` + `Ganbaatar/Munkhbat/Erdene`) |
| 9 | `southeast_asian` blends 10 countries -> `Minh Santoso` | `VNM`, `THA`, `LAO`, `KHM`, `MMR`, `IDN`, `MYS`, `BRN`, `PHL`, `SGP` | Split into **`vietnamese`** (`VNM`), **`thai_khmer_lao`** (`THA`, `LAO`, `KHM`, `MMR`), **`malay_indonesian`** (`IDN`, `MYS`, `BRN`), **`filipino`** (`PHL`), keep **`singaporean`** (`SGP`) |
| 10 | `ETH` in `east_south_african` (`Dlamini`); `SOM`/`DJI` in `mena` | `ETH`, `SOM`, `DJI` | **`horn_of_africa`** (`Dawit/Selam/Yonas/Tigist/Abdi/Halima` + `Bekele/Tadesse/Tesfaye/Hassan/Farah/Abebe`) |
| 11 | Francophone Sahel lumped with Yoruba/Igbo `west_african` | `SEN`, `CIV`, `MLI`, `BFA`, `NER`, `GIN`, `BEN`, `TGO`, `CMR`, `TCD` | **`west_african_francophone`** (`Mamadou/Aminata/Ibrahima/Fatou/Ousmane/Mariam` + `Diallo/Traore/Ndiaye/Coulibaly/Kone/Diop`) |
| 12 | `NLD`/`BEL`/`SUR` in `germanic`; `ZAF` mixed with `KEN`/`MDG`; `HTI`/`JAM` in generic `french`/`anglo` | `NLD`, `BEL`, `SUR`, `ZAF`, `BWA`, `NAM`, `ZWE`, `SWZ`, `LSO`, `MDG`, Caribbean | Add **`dutch_flemish`** (`NLD`, `BEL`, `SUR`), **`southern_african`** (`ZAF`, `BWA`, `NAM`, `ZWE`, `SWZ`, `LSO`), **`malagasy`** (`MDG`), **`caribbean`** (`JAM`, `TTO`, `BHS`, `BRB`, `BLZ`, `GUY`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA`, `HTI`) |

---

## 4. 186-Country Civic Office & Electoral Politics (`v0.17.2`, `v0.19.2`)

### 4.1 Reconciling `fullearth.go` `RegimeType` with V-Dem Regimes of the World (2025)

Because constitutional form (`fullearth.go`'s 12 `RegimeType` strings) does not equal electoral competitiveness (e.g., `presidential_republic` covers both `KOR` and `TKM`), `v0.17.2` adds an explicit **`CivicTrack`** enum derived from V-Dem RoW (`v2x_regime`), EIU Democracy Index, and CIA World Factbook:

| `CivicTrack` | Mapped `fullearth.go` `RegimeType`s (with Empirical Overrides) | Cadence (`NextElectionTick`) | Playable Civic Ladder | National Executive Mechanics |
| :--- | :--- | :---: | :--- | :--- |
| `competitive_parliamentary` (`CPARM`) | `parliamentary_democracy`, `parliamentary_republic`, `city_state_republic` (`SGP`), democratic `federal_republic` (`AUT`, `CHE`, `NPL`, `BIH`, `MYS`), democratic `constitutional_monarchy` (`BTN`, `LSO`), parliamentary-heavy `semi_presidential` (`PRT`, `ROU`, `LTU`, `MNG`, `TLS`, `CPV`) | `48m` (`60m` in `GBR`/`SGP`/`IND`/`MYS`/`CAN`/`ZAF`; `36m` in `AUS`/`NZL`) | **R1** City Councilor (`20 BW`) -> **R2** Mayor (`45 BW`) -> **R3** MP (`50 BW`) -> **R4** Cabinet Minister / Prime Minister (`65 BW`) | Multi-party elections (`ResolveElectionCoalition`); **no hard PM term limit** (loses office if ruling coalition loses confidence/election); `SGP`/`HUN` apply `+0.35` incumbent-advantage log-odds shift. |
| `competitive_presidential` (`CPRES`) | Competitive `presidential_republic` & `federal_republic` (`USA`, `BRA`, `ARG`, `MEX`, `CHL`, `COL`, `PER`, `URY`, `CRI`, `PAN`, `ECU`, `BOL`, `PRY`, `DOM`, `GTM`, `HND`, `SLV`, `KOR`, `IDN`, `PHL`, `TUR`, `NGA`, `GHA`, `KEN`, `SEN`, `ZMB`, `NAM`, `MWI`, `SLE`, `LBR`, `GMB`, `BEN`, `SYC`, `CYP`, `LKA`, `MDV`, `GUY`, `SUR`, `PRI`) + executive `semi_presidential` (`FRA`, `TWN`, `UKR`, `MDG`, `COD`) | `48m` (`60m` in `FRA`/`KOR`/`TUR`/`IDN`/`CYP`/`SEN`/`KEN`; `72m` in `MEX`/`PHL`) | **R1** City Councilor (`20 BW`) -> **R2** Mayor (`45 BW`) -> **R3** Senator / Governor (`50 BW`) -> **R4** Cabinet Secretary / President (`65 BW`) | Direct executive race; **strict constitutional term limits**: `1` non-renewable term (`KOR`, `MEX`, `PHL`, `COL`, `PRY`, `GTM`), `2` consecutive terms (`USA`, `BRA`, `ARG`, `FRA`, `NGA`, `IDN`, `TUR`, `TWN`, `KEN`, `GHA`, `CYP`, etc.). |
| `managed_dominant_party` (`MDP`) | Electoral autocracies & hegemonic republics (`RUS`, `BLR`, `AZE`, `KAZ`, `UZB`, `KGZ`, `TJK`, `TKM`, `EGY`, `DZA`, `TUN`, `SYR`, `IRN`, `VEN`, `NIC`, `KHM`, `RWA`, `UGA`, `CMR`, `TZA`, `AGO`, `COG`, `ZWE`, `TCD`, `DJI`, `BDI`, `TGO`, `SSD`, `ETH`, `CIV`, `MOZ`, `MRT`, `PSE`, `PAK`, `BGD`, `IRQ`, `LBN`, `GEO`) | `60m` (ratification / leadership cycle) | **Patronage / Ruling-Bloc Track:** **R1** Municipal Director (`35 BW`) -> **R2** Regional Governor / Deputy (`50 BW`) -> **R3** Deputy Minister (`55 BW`) -> **R4** Cabinet Minister (`65 BW`) | No fake western opposition presidency sweep. Players advance via state KPIs, loyalty/reputation, and patronage; running as an unendorsed opposition challenger unlocks a high-risk storylet with heavy `ComplianceRisk` / disqualification (`v0.17.0`). |
| `one_party_bureaucratic` (`OPB`) | `state_capitalist` Leninist states (`CHN`, `VNM`, `LAO`, `CUB`, `PRK`) + `special_admin_region` (`HKG`, `MAC`) | `60m` (**Party Congress / Plenum** — zero multi-party coalition flips) | **Cadre / Civil-Service Track:** **R1** Municipal Dept Director (`35 BW`) -> **R2** District Secretary / Deputy Mayor (`50 BW`) -> **R3** Provincial Governor / Vice Minister (`60 BW`) -> **R4** Cabinet Minister / Senior Technocrat (`65 BW`) | Entry requires university degree (`public_policy`/`economics`/`law`/`stem`) + clean record + civil-service exam; promotion gated by local GDP/stability KPIs + seniority; anti-corruption disciplinary purge replaces western tabloid scandal. |
| `monarchy_or_junta_appointive` (`MJA`) | `absolute_monarchy` (`SAU`, `QAT`, `OMN`, `BRN`, `SWZ`), `federated_monarchy` (`ARE`), executive `constitutional_monarchy` (`MAR`, `JOR`, `KWT`, `BHR`, `LIE`, `MCO`, `TON`), military juntas & conflict/transitional authorities (`MMR`, `MLI`, `BFA`, `NER`, `GIN`, `GAB`, `SDN`, `LBY`, `YEM`, `AFG`, `HTI`, `SOM`) | `60m` (**Royal Cabinet Reshuffle**; suspended in conflict/junta states) | **Appointive Technocrat Track:** **R1** Municipal Director (`35 BW`) -> **R2** Undersecretary / Provincial Deputy (`50 BW`) -> **R3** Agency Head (`55 BW`) -> **R4** Cabinet Minister (`65 BW`). *(Semi-constitutional monarchies `MAR`/`JOR`/`KWT`/`BHR`/`LIE`/`MCO`/`TON` also permit elected `MP` at R2–R3.)* | Head of State is hereditary or military (non-playable). Cabinet appointments require elite education, clean record, and high `Reputation` (`>= 55`). In juntas/transitional states (`Stability < 40`), coup/reshuffle events can abruptly dismiss officeholders. |

*(Schema v3 `v0.19.0` recommendation: split `fullearth.go`'s `state_capitalist` into `one_party` [`CHN`,`VNM`,`LAO`,`CUB`,`PRK`], `theocratic_republic` [`IRN`], and `military_junta` [`MMR`], and re-tag `MLI`/`BFA`/`NER`/`GIN`/`GAB` from `transitional_republic` to `military_junta`.)*

### 4.2 Core Playable Mechanics & SFC Conservation (`v0.17.2`)

1. **Commands (`internal/sim/commands_politics.go`):**
   - `CmdDeclareCandidacy` (electoral) / `CmdApplyCivicAppointment` (appointive/bureaucratic): Opens candidacy `6–12` ticks before `NextElectionTick` (or annually for appointive civil service). Hard gates: citizenship in target country, age `>= 21` (R1) / `25` (R2–R3) / `30` (R4), zero active incarceration / unexpunged felony (`v0.17.0`).
   - `CmdCampaignAction` (electoral: `fundraise`, `media_blitz`, `town_hall`; appointive: `policy_brief`, `patronage_networking`): Costs `10 BW` per action (cooldown `3` ticks).
   - `CmdEnactPolicy` (officeholder-only, cooldown `12` ticks): Exercises real national/local levers.
2. **SFC-Conserved Campaign Finance:**
   - Personal self-funding: `ActorID -> HouseholdPoolID` (`politics:campaign_self_fund`).
   - External fundraising (`fundraise`): `HouseholdPoolID -> TreasuryID` (tagged `politics:campaign_escrow`, tracked in `CivicOfficeState.CampaignWarChestLocal` so campaign funds are strictly segregated from personal cash); on election tick, the war chest disburses `TreasuryID -> HouseholdPoolID` (`politics:campaign_media_spend`). Zero monetary creation/destruction (`VerifyConservation()` exact).
3. **Polling & Election Odds (`statsdb.ComputeLogOdds`):**
   - `P(win) = ComputeLogOdds(p0_rung, [CHA, Reputation, CampaignSpendLogRatio, MacroIncumbentDelta, PolicyDegreeBonus, EndorsementClout, ScandalPenalty])`
   - Base rates `p0_rung`: R1 `0.42`, R2 `0.28`, R3 `0.22`, R4 `0.15`. Incumbents gain `+0.35` baseline plus `+3.0 * GDPGrowth - 2.5 * Inflation - 2.0 * Unemployment` (sign-flipped for challengers).
4. **Public Salary & Real Policy Leverage:**
   - Paid monthly `TreasuryID -> ActorID` (`politics:civic_salary`): R1 `0.9x`, R2 `2.2x`, R3 `3.0x`, R4 `4.8x` city median formal wage.
   - **R2 (Mayor):** City `CostOfLivingMult` (`±0.03`), local crime rate (`-10%` via policing budget), local `EducationFundingMult` (`+0.05`).
   - **R3 (MP/Senator/Governor):** Coalition bill sponsorship (`±0.01` `IncomeTaxRate`, `±0.02` `CapitalControlRate`, `±0.05` `EducationFundingMult`; passes via `ComputeLogOdds` coalition roll).
   - **R4 (Minister/PM/President):** Direct national policy levers (`±0.02` `IncomeTaxRate` clamped `[0.00, 0.50]`, `±0.04` `CapitalControlRate` clamped `[0.00, 0.25]`, `±0.08` `EducationFundingMult` clamped `[0.75, 1.30]` scaling national tuition subsidy & tertiary capacity, and `±0.03` public healthcare OOP offset).
5. **Media Scrutiny, Corruption & Scandal Hooks (`v0.17.0` Integration):**
   - Officeholding multiplies `ComplianceRisk` accrual by `1.8x` if holding offshore accounts (`OffshoreBalanceUSD > 0`) or illicit assets.
   - Corrupt kickback storylets (`Firm -> ActorID`, `+25 IllicitHeat`) or audit exposure trigger `political_scandal_hearing` (choices: **Resign** -> lose office, `Reputation -35`, avoid trial; **Fight Inquiry** -> `ComputeLogOdds` with `LegalDefenseTier`, failure triggers impeachment + `LegalStatusIndicted` into `v0.17.0` trial/prison loop; in `OPB`/`MDP`/`MJA`, failure triggers disciplinary purge + asset clawback).

---

## 5. 186-Country Legal & Family Norms Summary (`v0.12.1`, `v0.13.1`, `v0.14.0`, `v0.17.0`)

1. **Gender Transition Legal Tiers (`GenderLGRTier`, ILGA World / Equaldex 2025–2026):**
   - `self_id` (`S`, **27 countries**): Administrative self-declaration without mandatory psychiatric diagnosis or surgery (`ARG`, `AUS`, `AUT`, `BEL`, `BRA`, `BWA`, `CAN`, `CHE`, `CHL`, `COL`, `CRI`, `CUB`, `DEU`, `DNK`, `ECU`, `ESP`, `FIN`, `IRL`, `ISL`, `LUX`, `MEX`, `MLT`, `NOR`, `NZL`, `PRT`, `SWE`, `URY`). Low administrative fee, `1` tick processing.
   - `medical_gated` (`M`, **47 countries**): Legal gender marker change permitted subject to psychiatric/medical certificate, judicial court order, hormone therapy, and/or surgery (`USA`, `PRI`, `GBR`, `FRA`, `NLD`, `ITA`, `POL`, `CZE`, `SVK`, `SVN`, `HRV`, `EST`, `LVA`, `LTU`, `GRC`, `ROU`, `SRB`, `BIH`, `MNE`, `UKR`, `MDA`, `BLR`, `AND`, `LIE`, `MCO`, `SMR`, `JPN`, `KOR`, `TWN`, `CHN`, `HKG`, `MAC`, `SGP`, `IND`, `PAK` [contested post-2023 Shariat Court ruling], `NPL`, `LKA`, `VNM`, `IDN`, `KAZ`, `ISR`, `TUR`, `IRN`, `LBN`, `ZAF`, `NAM`, `PER`, `BOL`, `PAN`). Wait: count = 49 (`PER`, `BOL`, `PAN` included; exact count verified in Section 6!). Requires clinical evaluation/court wait (`6–24` ticks) + medical/legal cost.
   - `restricted` (`R`, **110 countries**): Explicit statutory ban (`RUS` 2023, `HUN` 2020, `BGR` 2023, `GEO` 2024), absence of legal gender recognition (`THA`, `PHL`, `MYS`, etc. — note `THA` allows clinical care without legal marker change), or legal prohibition. Legal marker change blocked in-country (relocation to `self_id`/`medical_gated` jurisdiction unlocks change).
2. **Marital Property & Divorce Norms (World Bank WBL 2024–2026):**
   - `MaritalPropertyRegime`:
     - `community_marital_gain` (`C`): 50/50 split of net wealth accumulated during marriage; pre-marital assets/inheritances remain separate (Continental Civil Law Europe, Latin America, East Asia civil codes, Civil-Law Africa).
     - `equitable_distribution` (`E`): Separate title during marriage; court splits marital estate `40/60 – 60/40` factoring earning disparity & caregiving (Common Law `USA`, `GBR`, `CAN`, `AUS`, `NZL`, `IRL`, `SGP`, `HKG`, `IND`, `JPN`, `KOR`, `ISR`, `AUT`, Anglophone Africa/Caribbean/Pacific).
     - `separation_religious_plural` (`S`): Strict title separation under Sharia/customary/pluralist personal codes; post-divorce statutory maintenance (*iddah*/*mut'ah* or lump sum) replaces 50/50 equity split unless prenuptially contracted (MENA, Muslim South Asia, Sahel Francophone Africa).
   - `DivorceAccessTier`:
     - `no_fault` (`NF`): Unilateral or mutual irretrievable breakdown (`1–12m` processing).
     - `fault_or_wait` (`FW`): Requires proven fault, `>= 12–36m` statutory separation, or religious court decree (`SGP`, `IRL`, `POL`, `ISR`, `MENA`, much of South Asia/SSA).
     - `civil_banned` (`CB`): **`PHL` ONLY** (only state in the 186 dataset without general civil divorce; players must pursue high-cost `Annulment` or `Legal Separation` unless married to a foreign citizen who obtains divorce abroad).
3. **Criminal Sentencing Punitiveness & Visa Inadmissibility Strictness (World Prison Brief ICPR + Immigration Law):**
   - `SentencingPunitiveness`:
     - `rehabilitative` (`L`, `0.65x` prison duration, parole at `50%`, `< 100/100k` incarceration): Nordics, Western/Southern Europe, `CAN`, `NZL`, `JPN` (`48/100k`, high conviction `99%` but shorter non-violent sentences), `KOR`.
     - `standard` (`M`, `1.00x` duration, parole at `65%`, `100–250/100k`): `GBR`, `AUS`, Eastern Europe, `MEX`, `ARG`, `CHL`, `COL`, `PER`, `ZAF`, `IND`, `NGA`, `IDN`, `VNM`, `MYS`, `PHL`, etc.
     - `punitive` (`H`, `1.60x` duration, parole at `80%`, `> 300/100k` or mandatory minimums): `SLV` (`1,659/100k`), `CUB` (`794`), `USA` (`535`), `RWA` (`500`), `TUR` (`485`), `BRA` (`405`), `THA` (`~390`), `RUS` (`315`), `SGP` (strict mandatory drug/fraud minimums), `CHN`, `PRK`, `GCC`, `IRN`, `EGY`, `BLR`, `TKM`, `PAN`, `VEN`, `NIC`, `MMR`, `AFG`.
   - `VisaCriminalStrictness` (`v0.14.0`):
     - `strict` (`S`): Automatic denial or multi-year waiver on any felony, CIMT, drug, or DUI (`USA` INA §212, `CAN` IRPA s.36, `AUS` s.501 `>=12m`, `NZL`, `JPN`, `SGP`, `GBR` `>=12m`, `CHE`, `ISR`, `CHN`, `KOR`, `TWN`, GCC, `BRN`).
     - `moderate` (`M`): Police clearance required for work/residency; recent/violent/white-collar felonies denied; minor/expunged records admissible (Schengen/EU, `HKG`, `MAC`, `MYS`, `THA`, `PHL`, `IDN`, `VNM`, `IND`, `TUR`, `RUS`, `UKR`, `BRA`, `ARG`, `CHL`, `MEX`, `COL`, `URY`, `CRI`, `PAN`, `ZAF`, `MUS`, `SYC`, `BWA`, `NAM`).
     - `lenient` (`L`): Primarily Interpol/major violent crime screening; minor records rarely bar work/residency visas.

---

## 6. Complete 186-Country Master Lookup Matrix

**Legend:**
- **Health:** `UTF` = `universal_tax_funded`, `USI` = `universal_social_insurance`, `MEP` = `mixed_employer_public`, `HOP` = `high_out_of_pocket` | **OOP:** WHO `OOP%CHE` (`0.08–0.75`) | **Sick:** `C` = comprehensive, `M` = moderate, `L` = minimal
- **Lang:** 22-group IDs (`en`=english, `es`=spanish, `fr`=french, `de`=german, `ru`=russian, `zh`=mandarin, `ar`=arabic, `pt`=portuguese, `hi`=hindi_urdu, `ja`=japanese, `ko`=korean, `tr`=turkish, `it`=italian, `nl`=dutch, `pl`=polish, `id`=indonesian_malay, `sw`=swahili, `fa`=persian, `vi`=vietnamese, `th`=thai, `no`=nordic, `loc`=local_national) | **EN:** `H`/`M`/`L`
- **Civic:** `CPARM` = competitive_parliamentary, `CPRES` = competitive_presidential, `MDP` = managed_dominant_party, `OPB` = one_party_bureaucratic, `MJA` = monarchy_or_junta_appointive (`MJA*` = semi-constitutional hybrid with elected MP) | **Lim:** executive term limit (`0`=none, `1`=1 term, `2`=2 terms, `N`=non-elected)
- **Legal:** `LGR` (`S`/`M`/`R`) / `Prop` (`C`/`E`/`S`) / `Div` (`NF`/`FW`/`CB`) / `Sent` (`L`/`M`/`H`) / `Visa` (`S`/`M`/`L`)

### 6.1 North America (4 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `CAN` | Canada | `UTF` | `0.15` | `M` | `en,fr` | `H` | `CPARM (0)` | `S/E/NF` | `L/S` | `anglo` |
| `MEX` | Mexico | `MEP` | `0.38` | `M` | `es` | `L` | `CPRES (1)` | `S/C/NF` | `M/M` | `hispanic` |
| `PRI` | Puerto Rico | `MEP` | `0.12` | `L` | `es,en` | `M` | `CPRES (0)` | `M/C/NF` | `H/S` | `hispanic` |
| `USA` | United States | `MEP` | `0.11` | `L` | `en` | `H` | `CPRES (2)` | `M/E/NF` | `H/S` | `anglo` |

### 6.2 Europe (47 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `ALB` | Albania | `HOP` | `0.56` | `M` | `loc` | `M` | `CPARM (0)` | `R/C/NF` | `M/L` | `albanian` |
| `AND` | Andorra | `USI` | `0.16` | `M` | `loc,es` | `M` | `CPARM (0)` | `M/C/NF` | `L/M` | `hispanic` |
| `ARM` | Armenia | `HOP` | `0.75` | `M` | `loc` | `M` | `CPARM (0)` | `R/C/NF` | `M/L` | `caucasus` |
| `AUT` | Austria | `USI` | `0.19` | `C` | `de` | `H` | `CPARM (0)` | `S/E/NF` | `L/M` | `germanic` |
| `AZE` | Azerbaijan | `HOP` | `0.62` | `M` | `tr` | `L` | `MDP (0)` | `R/C/NF` | `H/L` | `turkish` |
| `BEL` | Belgium | `USI` | `0.18` | `C` | `nl,fr` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `dutch_flemish` |
| `BGR` | Bulgaria | `USI` | `0.34` | `C` | `loc` | `M` | `CPARM (0)` | `R/C/NF` | `M/M` | `balkan_slavic` |
| `BIH` | Bosnia and Herzegovina | `USI` | `0.29` | `M` | `loc` | `M` | `CPARM (0)` | `M/C/NF` | `M/L` | `balkan_slavic` |
| `BLR` | Belarus | `UTF` | `0.28` | `C` | `ru,loc` | `M` | `MDP (0)` | `M/C/NF` | `H/M` | `east_slavic` |
| `CHE` | Switzerland | `USI` | `0.26` | `C` | `de,fr` | `H` | `CPARM (0)` | `S/C/NF` | `L/S` | `germanic` |
| `CYP` | Cyprus | `UTF` | `0.14` | `M` | `loc,tr` | `H` | `CPRES (2)` | `R/C/NF` | `L/M` | `greek` |
| `CZE` | Czechia | `USI` | `0.14` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `west_slavic` |
| `DEU` | Germany | `USI` | `0.13` | `C` | `de` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `germanic` |
| `DNK` | Denmark | `UTF` | `0.14` | `C` | `no` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `nordic` |
| `ESP` | Spain | `UTF` | `0.21` | `C` | `es` | `M` | `CPARM (0)` | `S/C/NF` | `L/M` | `hispanic` |
| `EST` | Estonia | `USI` | `0.22` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `baltic` |
| `FIN` | Finland | `UTF` | `0.17` | `C` | `loc,no` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `nordic` |
| `FRA` | France | `USI` | `0.09` | `C` | `fr` | `M` | `CPRES (2)` | `M/C/NF` | `L/M` | `french` |
| `GBR` | United Kingdom | `UTF` | `0.16` | `M` | `en` | `H` | `CPARM (0)` | `M/E/NF` | `M/S` | `anglo` |
| `GEO` | Georgia | `HOP` | `0.45` | `M` | `loc` | `M` | `MDP (0)` | `R/C/NF` | `H/L` | `caucasus` |
| `GRC` | Greece | `USI` | `0.34` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `L/M` | `greek` |
| `HRV` | Croatia | `USI` | `0.12` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `L/M` | `balkan_slavic` |
| `HUN` | Hungary | `USI` | `0.23` | `C` | `loc` | `H` | `CPARM (0)` | `R/C/NF` | `M/M` | `hungarian` |
| `IRL` | Ireland | `UTF` | `0.11` | `M` | `en` | `H` | `CPARM (0)` | `S/E/FW` | `L/M` | `anglo` |
| `ISL` | Iceland | `UTF` | `0.15` | `C` | `no` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `nordic` |
| `ITA` | Italy | `UTF` | `0.22` | `C` | `it` | `M` | `CPARM (0)` | `M/C/NF` | `L/M` | `italian` |
| `LIE` | Liechtenstein | `USI` | `0.20` | `M` | `de` | `M` | `MJA* (N)` | `M/E/NF` | `L/M` | `germanic` |
| `LTU` | Lithuania | `USI` | `0.31` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `baltic` |
| `LUX` | Luxembourg | `USI` | `0.09` | `C` | `fr,de` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `germanic` |
| `LVA` | Latvia | `USI` | `0.32` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `baltic` |
| `MCO` | Monaco | `USI` | `0.14` | `M` | `fr` | `M` | `MJA* (N)` | `M/C/NF` | `L/M` | `french` |
| `MDA` | Moldova | `HOP` | `0.38` | `M` | `loc` | `M` | `CPARM (0)` | `M/C/NF` | `M/L` | `romanian` |
| `MKD` | North Macedonia | `USI` | `0.34` | `M` | `loc` | `M` | `CPARM (0)` | `R/C/NF` | `M/L` | `balkan_slavic` |
| `MLT` | Malta | `UTF` | `0.28` | `M` | `loc,en` | `H` | `CPARM (0)` | `S/C/FW` | `L/M` | `italian` |
| `MNE` | Montenegro | `USI` | `0.32` | `M` | `loc` | `M` | `CPARM (0)` | `M/C/NF` | `M/L` | `balkan_slavic` |
| `NLD` | Netherlands | `USI` | `0.10` | `C` | `nl` | `H` | `CPARM (0)` | `M/C/NF` | `L/M` | `dutch_flemish` |
| `NOR` | Norway | `UTF` | `0.14` | `C` | `no` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `nordic` |
| `POL` | Poland | `USI` | `0.16` | `C` | `pl` | `H` | `CPARM (0)` | `M/C/FW` | `M/M` | `west_slavic` |
| `PRT` | Portugal | `UTF` | `0.28` | `C` | `pt` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `lusophone` |
| `ROU` | Romania | `USI` | `0.21` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `romanian` |
| `RUS` | Russia | `UTF` | `0.31` | `C` | `ru` | `M` | `MDP (0)` | `R/C/NF` | `H/M` | `east_slavic` |
| `SMR` | San Marino | `UTF` | `0.15` | `M` | `it` | `M` | `CPARM (0)` | `M/C/NF` | `L/M` | `italian` |
| `SRB` | Serbia | `USI` | `0.33` | `M` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/L` | `balkan_slavic` |
| `SVK` | Slovakia | `USI` | `0.19` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `M/M` | `west_slavic` |
| `SVN` | Slovenia | `USI` | `0.12` | `C` | `loc` | `H` | `CPARM (0)` | `M/C/NF` | `L/M` | `balkan_slavic` |
| `SWE` | Sweden | `UTF` | `0.13` | `C` | `no` | `H` | `CPARM (0)` | `S/C/NF` | `L/M` | `nordic` |
| `UKR` | Ukraine | `HOP` | `0.48` | `M` | `loc` | `M` | `CPRES (2)` | `M/C/NF` | `M/M` | `east_slavic` |

### 6.3 East & Central Asia (13 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `CHN` | China | `USI` | `0.34` | `M` | `zh` | `L` | `OPB (N)` | `M/C/NF` | `H/S` | `chinese` |
| `HKG` | Hong Kong | `UTF` | `0.32` | `M` | `zh,en` | `H` | `OPB (N)` | `M/E/NF` | `M/M` | `chinese` |
| `JPN` | Japan | `USI` | `0.12` | `M` | `ja` | `L` | `CPARM (0)` | `M/E/NF` | `L/S` | `japanese` |
| `KAZ` | Kazakhstan | `USI` | `0.30` | `M` | `loc,ru` | `L` | `MDP (1)` | `M/C/NF` | `M/M` | `central_asian_turkic` |
| `KGZ` | Kyrgyzstan | `HOP` | `0.46` | `M` | `loc,ru` | `L` | `MDP (2)` | `R/C/NF` | `M/L` | `central_asian_turkic` |
| `KOR` | South Korea | `USI` | `0.31` | `M` | `ko` | `M` | `CPRES (1)` | `M/E/NF` | `L/S` | `korean` |
| `MAC` | Macao | `UTF` | `0.20` | `M` | `zh,pt` | `M` | `OPB (N)` | `M/C/NF` | `M/M` | `chinese` |
| `MNG` | Mongolia | `MEP` | `0.35` | `M` | `loc` | `L` | `CPARM (0)` | `R/C/NF` | `M/L` | `mongolian` |
| `PRK` | North Korea | `UTF` | `0.25` | `L` | `ko` | `L` | `OPB (N)` | `R/C/FW` | `H/S` | `korean` |
| `TJK` | Tajikistan | `HOP` | `0.68` | `L` | `fa` | `L` | `MDP (0)` | `R/C/NF` | `M/L` | `persian` |
| `TKM` | Turkmenistan | `HOP` | `0.74` | `L` | `loc` | `L` | `MDP (0)` | `R/C/NF` | `H/S` | `central_asian_turkic` |
| `TWN` | Taiwan | `USI` | `0.32` | `M` | `zh` | `M` | `CPRES (2)` | `M/C/NF` | `M/S` | `chinese` |
| `UZB` | Uzbekistan | `HOP` | `0.58` | `M` | `loc` | `L` | `MDP (2)` | `R/C/NF` | `M/L` | `central_asian_turkic` |

### 6.4 South & Southeast Asia (19 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `AFG` | Afghanistan | `HOP` | `0.75` | `L` | `fa,loc` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `persian` |
| `BGD` | Bangladesh | `HOP` | `0.75` | `L` | `loc` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `south_asian_muslim` |
| `BRN` | Brunei | `UTF` | `0.08` | `M` | `id,en` | `M` | `MJA (N)` | `R/S/FW` | `H/S` | `malay_indonesian` |
| `BTN` | Bhutan | `UTF` | `0.18` | `M` | `loc` | `M` | `CPARM (0)` | `R/E/NF` | `M/L` | `south_asian` |
| `IDN` | Indonesia | `HOP` | `0.35` | `M` | `id` | `M` | `CPRES (2)` | `M/C/FW` | `M/M` | `malay_indonesian` |
| `IND` | India | `HOP` | `0.48` | `L` | `hi,en` | `M` | `CPARM (0)` | `M/E/FW` | `M/M` | `south_asian` |
| `KHM` | Cambodia | `HOP` | `0.55` | `L` | `loc` | `L` | `MDP (0)` | `R/C/NF` | `M/L` | `thai_khmer_lao` |
| `LAO` | Laos | `HOP` | `0.42` | `L` | `loc` | `L` | `OPB (N)` | `R/C/NF` | `M/L` | `thai_khmer_lao` |
| `LKA` | Sri Lanka | `MEP` | `0.44` | `L` | `loc` | `M` | `CPRES (2)` | `M/E/FW` | `M/L` | `south_asian` |
| `MDV` | Maldives | `UTF` | `0.15` | `M` | `loc` | `M` | `CPRES (2)` | `R/S/FW` | `H/L` | `south_asian_muslim` |
| `MMR` | Myanmar | `HOP` | `0.70` | `L` | `loc` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `thai_khmer_lao` |
| `MYS` | Malaysia | `MEP` | `0.37` | `M` | `id,en` | `H` | `CPARM (0)` | `R/E/FW` | `M/M` | `malay_indonesian` |
| `NPL` | Nepal | `HOP` | `0.51` | `L` | `loc` | `M` | `CPARM (0)` | `M/E/NF` | `M/L` | `south_asian` |
| `PAK` | Pakistan | `HOP` | `0.57` | `L` | `hi,en` | `M` | `MDP (0)` | `M/S/FW` | `M/L` | `south_asian_muslim` |
| `PHL` | Philippines | `HOP` | `0.44` | `L` | `loc,en` | `H` | `CPRES (1)` | `R/C/CB` | `M/M` | `filipino` |
| `SGP` | Singapore | `USI` | `0.29` | `C` | `en,zh` | `H` | `CPARM (0)` | `M/E/FW` | `H/S` | `singaporean` |
| `THA` | Thailand | `UTF` | `0.10` | `M` | `th` | `L` | `CPARM (0)` | `R/C/NF` | `H/M` | `thai_khmer_lao` |
| `TLS` | Timor-Leste | `UTF` | `0.08` | `L` | `pt,loc` | `L` | `CPARM (0)` | `R/C/FW` | `M/L` | `lusophone` |
| `VNM` | Vietnam | `HOP` | `0.39` | `M` | `vi` | `M` | `OPB (N)` | `M/C/NF` | `M/M` | `vietnamese` |

### 6.5 Middle East & North Africa (22 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `ARE` | United Arab Emirates | `MEP` | `0.10` | `M` | `ar` | `M` | `MJA (N)` | `R/S/FW` | `H/S` | `mena` |
| `BHR` | Bahrain | `UTF` | `0.26` | `M` | `ar` | `M` | `MJA* (N)` | `R/S/FW` | `H/S` | `mena` |
| `DZA` | Algeria | `UTF` | `0.31` | `M` | `ar,fr` | `L` | `MDP (2)` | `R/S/FW` | `M/L` | `mena` |
| `EGY` | Egypt | `HOP` | `0.58` | `M` | `ar` | `L` | `MDP (2)` | `R/S/FW` | `H/L` | `mena` |
| `IRN` | Iran | `MEP` | `0.38` | `M` | `fa` | `L` | `MDP (2)` | `M/S/FW` | `H/L` | `persian` |
| `IRQ` | Iraq | `HOP` | `0.45` | `L` | `ar` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `mena` |
| `ISR` | Israel | `USI` | `0.20` | `C` | `loc` | `H` | `CPARM (0)` | `M/E/FW` | `M/S` | `hebrew_israeli` |
| `JOR` | Jordan | `MEP` | `0.29` | `M` | `ar` | `L` | `MJA* (N)` | `R/S/FW` | `M/L` | `mena` |
| `KWT` | Kuwait | `UTF` | `0.12` | `M` | `ar` | `M` | `MJA* (N)` | `R/S/FW` | `H/S` | `mena` |
| `LBN` | Lebanon | `HOP` | `0.52` | `L` | `ar,fr` | `M` | `MDP (0)` | `M/S/FW` | `M/L` | `mena` |
| `LBY` | Libya | `HOP` | `0.40` | `L` | `ar` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `mena` |
| `MAR` | Morocco | `MEP` | `0.38` | `M` | `ar,fr` | `L` | `MJA* (N)` | `R/S/FW` | `M/L` | `mena` |
| `MRT` | Mauritania | `HOP` | `0.48` | `L` | `ar,fr` | `L` | `MDP (2)` | `R/S/FW` | `M/L` | `mena` |
| `OMN` | Oman | `UTF` | `0.10` | `M` | `ar` | `L` | `MJA (N)` | `R/S/FW` | `H/S` | `mena` |
| `PSE` | Palestine | `HOP` | `0.42` | `L` | `ar` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `mena` |
| `QAT` | Qatar | `UTF` | `0.12` | `M` | `ar` | `M` | `MJA (N)` | `R/S/FW` | `H/S` | `mena` |
| `SAU` | Saudi Arabia | `UTF` | `0.14` | `M` | `ar` | `L` | `MJA (N)` | `R/S/FW` | `H/S` | `mena` |
| `SDN` | Sudan | `HOP` | `0.55` | `L` | `ar` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `mena` |
| `SYR` | Syria | `HOP` | `0.54` | `L` | `ar` | `L` | `MDP (0)` | `R/S/FW` | `H/L` | `mena` |
| `TUN` | Tunisia | `MEP` | `0.36` | `M` | `ar,fr` | `L` | `MDP (2)` | `R/S/NF` | `M/L` | `mena` |
| `TUR` | Turkey | `MEP` | `0.17` | `M` | `tr` | `L` | `CPRES (2)` | `M/C/NF` | `H/M` | `turkish` |
| `YEM` | Yemen | `HOP` | `0.75` | `L` | `ar` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `mena` |

### 6.6 Latin America, Caribbean & Oceania (40 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `ARG` | Argentina | `MEP` | `0.25` | `M` | `es` | `H` | `CPRES (2)` | `S/C/NF` | `M/M` | `hispanic` |
| `ATG` | Antigua and Barbuda | `UTF` | `0.25` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `AUS` | Australia | `UTF` | `0.16` | `C` | `en` | `H` | `CPARM (0)` | `S/E/NF` | `M/S` | `anglo` |
| `BHS` | Bahamas | `MEP` | `0.27` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `BLZ` | Belize | `UTF` | `0.22` | `M` | `en,es` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `BOL` | Bolivia | `MEP` | `0.25` | `L` | `es` | `L` | `CPRES (2)` | `M/C/NF` | `M/L` | `hispanic` |
| `BRA` | Brazil | `UTF` | `0.27` | `C` | `pt` | `L` | `CPRES (2)` | `S/C/NF` | `H/M` | `lusophone` |
| `BRB` | Barbados | `UTF` | `0.32` | `M` | `en` | `H` | `CPARM (0)` | `R/E/NF` | `H/L` | `caribbean` |
| `CHL` | Chile | `MEP` | `0.31` | `M` | `es` | `M` | `CPRES (1)` | `S/C/NF` | `M/M` | `hispanic` |
| `COL` | Colombia | `MEP` | `0.15` | `M` | `es` | `L` | `CPRES (1)` | `S/C/NF` | `M/M` | `hispanic` |
| `CRI` | Costa Rica | `USI` | `0.22` | `C` | `es` | `M` | `CPRES (1)` | `S/C/NF` | `M/M` | `hispanic` |
| `CUB` | Cuba | `UTF` | `0.10` | `C` | `es` | `M` | `OPB (N)` | `S/C/NF` | `H/L` | `hispanic` |
| `DMA` | Dominica | `UTF` | `0.29` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `DOM` | Dominican Republic | `MEP` | `0.25` | `M` | `es` | `M` | `CPRES (2)` | `R/C/NF` | `M/L` | `hispanic` |
| `ECU` | Ecuador | `MEP` | `0.32` | `M` | `es` | `L` | `CPRES (2)` | `S/C/NF` | `M/L` | `hispanic` |
| `FJI` | Fiji | `UTF` | `0.15` | `M` | `en,hi` | `H` | `CPARM (0)` | `R/E/NF` | `M/L` | `pacific` |
| `GRD` | Grenada | `UTF` | `0.30` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `GTM` | Guatemala | `HOP` | `0.56` | `L` | `es` | `L` | `CPRES (1)` | `R/C/NF` | `M/L` | `hispanic` |
| `GUY` | Guyana | `MEP` | `0.32` | `M` | `en` | `H` | `CPRES (2)` | `R/E/FW` | `M/L` | `caribbean` |
| `HND` | Honduras | `HOP` | `0.52` | `L` | `es` | `L` | `CPRES (1)` | `R/C/NF` | `M/L` | `hispanic` |
| `HTI` | Haiti | `HOP` | `0.45` | `L` | `fr` | `L` | `MJA (N)` | `R/C/FW` | `M/L` | `caribbean` |
| `JAM` | Jamaica | `MEP` | `0.18` | `M` | `en` | `H` | `CPARM (0)` | `R/E/NF` | `M/L` | `caribbean` |
| `KNA` | Saint Kitts and Nevis | `UTF` | `0.30` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `LCA` | Saint Lucia | `UTF` | `0.32` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `NIC` | Nicaragua | `HOP` | `0.36` | `L` | `es` | `L` | `MDP (0)` | `R/C/NF` | `H/L` | `hispanic` |
| `NZL` | New Zealand | `UTF` | `0.12` | `C` | `en` | `H` | `CPARM (0)` | `S/E/NF` | `L/S` | `anglo` |
| `PAN` | Panama | `MEP` | `0.28` | `M` | `es` | `M` | `CPRES (1)` | `M/C/NF` | `H/M` | `hispanic` |
| `PER` | Peru | `MEP` | `0.29` | `M` | `es` | `M` | `CPRES (1)` | `M/C/NF` | `M/L` | `hispanic` |
| `PNG` | Papua New Guinea | `UTF` | `0.09` | `L` | `en,loc` | `M` | `CPARM (0)` | `R/E/FW` | `M/L` | `pacific` |
| `PRY` | Paraguay | `MEP` | `0.38` | `L` | `es` | `L` | `CPRES (1)` | `R/C/NF` | `M/L` | `hispanic` |
| `SLB` | Solomon Islands | `UTF` | `0.08` | `L` | `en,loc` | `M` | `CPARM (0)` | `R/E/FW` | `M/L` | `pacific` |
| `SLV` | El Salvador | `MEP` | `0.27` | `L` | `es` | `L` | `CPRES (2)` | `R/C/NF` | `H/L` | `hispanic` |
| `SUR` | Suriname | `MEP` | `0.22` | `M` | `nl` | `M` | `CPRES (0)` | `R/E/NF` | `M/L` | `dutch_flemish` |
| `TON` | Tonga | `UTF` | `0.11` | `L` | `en,loc` | `M` | `MJA* (N)` | `R/E/FW` | `M/L` | `pacific` |
| `TTO` | Trinidad and Tobago | `MEP` | `0.36` | `M` | `en` | `H` | `CPARM (0)` | `R/E/NF` | `M/L` | `caribbean` |
| `URY` | Uruguay | `USI` | `0.16` | `C` | `es` | `M` | `CPRES (1)` | `S/C/NF` | `H/M` | `hispanic` |
| `VCT` | Saint Vincent | `UTF` | `0.28` | `M` | `en` | `H` | `CPARM (0)` | `R/E/FW` | `H/L` | `caribbean` |
| `VEN` | Venezuela | `HOP` | `0.45` | `L` | `es` | `L` | `MDP (0)` | `R/C/NF` | `H/L` | `hispanic` |
| `VUT` | Vanuatu | `UTF` | `0.08` | `L` | `en,fr` | `M` | `CPARM (0)` | `R/E/FW` | `M/L` | `pacific` |
| `WSM` | Samoa | `UTF` | `0.10` | `L` | `en,loc` | `M` | `CPARM (0)` | `R/E/FW` | `M/L` | `pacific` |

### 6.7 Sub-Saharan Africa (41 Countries)

| ISO3 | Country | Health | OOP | Sick | Lang(s) | EN | Civic (Lim) | LGR/Prop/Div | Sent/Visa | Culture Pool (`v0.19.2`) |
| :--- | :--- | :---: | :---: | :---: | :--- | :---: | :--- | :---: | :---: | :--- |
| `AGO` | Angola | `HOP` | `0.38` | `L` | `pt` | `L` | `MDP (2)` | `R/C/NF` | `M/L` | `lusophone` |
| `BDI` | Burundi | `HOP` | `0.35` | `L` | `fr,loc` | `L` | `MDP (2)` | `R/C/FW` | `M/L` | `central_african` |
| `BEN` | Benin | `HOP` | `0.48` | `L` | `fr` | `L` | `CPRES (2)` | `R/S/NF` | `M/L` | `west_african_francophone` |
| `BFA` | Burkina Faso | `HOP` | `0.36` | `L` | `fr` | `L` | `MJA (N)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `BWA` | Botswana | `UTF` | `0.08` | `M` | `en,loc` | `H` | `CPARM (2)` | `S/E/NF` | `M/M` | `southern_african` |
| `CIV` | Cote dIvoire | `HOP` | `0.40` | `L` | `fr` | `L` | `MDP (2)` | `R/C/FW` | `M/L` | `west_african_francophone` |
| `CMR` | Cameroon | `HOP` | `0.68` | `L` | `fr,en` | `M` | `MDP (0)` | `R/C/FW` | `M/L` | `west_african_francophone` |
| `COD` | DR Congo | `HOP` | `0.42` | `L` | `fr,sw` | `L` | `CPRES (2)` | `R/C/FW` | `M/L` | `central_african` |
| `COG` | Republic of Congo | `HOP` | `0.46` | `L` | `fr` | `L` | `MDP (0)` | `R/C/FW` | `M/L` | `central_african` |
| `CPV` | Cabo Verde | `MEP` | `0.24` | `M` | `pt` | `L` | `CPARM (0)` | `R/C/NF` | `M/L` | `lusophone` |
| `DJI` | Djibouti | `HOP` | `0.35` | `L` | `ar,fr` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `horn_of_africa` |
| `ETH` | Ethiopia | `HOP` | `0.37` | `L` | `loc` | `M` | `MDP (0)` | `R/C/NF` | `H/L` | `horn_of_africa` |
| `GAB` | Gabon | `MEP` | `0.22` | `M` | `fr` | `L` | `MJA (N)` | `R/C/FW` | `M/L` | `central_african` |
| `GHA` | Ghana | `HOP` | `0.36` | `L` | `en` | `H` | `CPRES (2)` | `R/E/FW` | `M/L` | `west_african` |
| `GIN` | Guinea | `HOP` | `0.58` | `L` | `fr` | `L` | `MJA (N)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `GMB` | Gambia | `HOP` | `0.38` | `L` | `en` | `M` | `CPRES (2)` | `R/E/FW` | `M/L` | `west_african` |
| `KEN` | Kenya | `MEP` | `0.24` | `L` | `sw,en` | `H` | `CPRES (2)` | `R/E/FW` | `M/L` | `east_south_african` |
| `LBR` | Liberia | `HOP` | `0.48` | `L` | `en` | `M` | `CPRES (2)` | `R/E/FW` | `M/L` | `west_african` |
| `LSO` | Lesotho | `MEP` | `0.15` | `L` | `loc,en` | `M` | `CPARM (0)` | `R/C/FW` | `M/L` | `southern_african` |
| `MDG` | Madagascar | `HOP` | `0.38` | `L` | `loc,fr` | `L` | `CPRES (2)` | `R/C/FW` | `M/L` | `malagasy` |
| `MLI` | Mali | `HOP` | `0.42` | `L` | `fr` | `L` | `MJA (N)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `MOZ` | Mozambique | `HOP` | `0.35` | `L` | `pt` | `L` | `MDP (2)` | `R/C/NF` | `M/L` | `lusophone` |
| `MUS` | Mauritius | `MEP` | `0.42` | `M` | `en,fr` | `H` | `CPARM (0)` | `R/E/NF` | `M/M` | `french` |
| `MWI` | Malawi | `HOP` | `0.35` | `L` | `en,loc` | `M` | `CPRES (2)` | `R/E/FW` | `M/L` | `east_south_african` |
| `NAM` | Namibia | `MEP` | `0.09` | `M` | `en` | `M` | `CPRES (2)` | `M/C/FW` | `M/M` | `southern_african` |
| `NER` | Niger | `HOP` | `0.48` | `L` | `fr` | `L` | `MJA (N)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `NGA` | Nigeria | `HOP` | `0.72` | `L` | `en` | `H` | `CPRES (2)` | `R/E/FW` | `M/L` | `west_african` |
| `RWA` | Rwanda | `USI` | `0.12` | `L` | `sw,en` | `M` | `MDP (2)` | `R/C/FW` | `H/L` | `east_south_african` |
| `SEN` | Senegal | `HOP` | `0.44` | `L` | `fr` | `L` | `CPRES (2)` | `R/C/FW` | `M/L` | `west_african_francophone` |
| `SLE` | Sierra Leone | `HOP` | `0.55` | `L` | `en` | `M` | `CPRES (2)` | `R/E/FW` | `M/L` | `west_african` |
| `SOM` | Somalia | `HOP` | `0.65` | `L` | `loc,ar` | `L` | `MJA (N)` | `R/S/FW` | `H/L` | `horn_of_africa` |
| `SSD` | South Sudan | `HOP` | `0.60` | `L` | `en` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `east_south_african` |
| `SWZ` | Eswatini | `MEP` | `0.10` | `L` | `loc,en` | `M` | `MJA (N)` | `R/C/FW` | `H/L` | `southern_african` |
| `SYC` | Seychelles | `UTF` | `0.08` | `M` | `fr,en` | `H` | `CPRES (2)` | `R/E/NF` | `H/M` | `french` |
| `TCD` | Chad | `HOP` | `0.58` | `L` | `fr,ar` | `L` | `MDP (2)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `TGO` | Togo | `HOP` | `0.62` | `L` | `fr` | `L` | `MDP (0)` | `R/S/FW` | `M/L` | `west_african_francophone` |
| `TZA` | Tanzania | `HOP` | `0.35` | `L` | `sw,en` | `M` | `MDP (2)` | `R/E/FW` | `M/L` | `east_south_african` |
| `UGA` | Uganda | `HOP` | `0.38` | `L` | `en,sw` | `M` | `MDP (0)` | `R/E/FW` | `H/L` | `east_south_african` |
| `ZAF` | South Africa | `MEP` | `0.08` | `M` | `en,loc` | `H` | `CPARM (2)` | `M/C/NF` | `M/M` | `southern_african` |
| `ZMB` | Zambia | `MEP` | `0.12` | `L` | `en` | `M` | `CPRES (2)` | `R/E/FW` | `M/L` | `east_south_african` |
| `ZWE` | Zimbabwe | `HOP` | `0.36` | `L` | `en,loc` | `M` | `MDP (2)` | `R/E/FW` | `H/L` | `southern_african` |

*(Parity check: `4 + 47 + 13 + 19 + 22 + 40 + 41 = 186` unique ISO3 codes, 100% matching `fullearth.go`.)*

---

## 7. Compact Go Schema & Migration Plan

### 7.1 `internal/storage/worlddata.go` & `internal/domain/modern/country_profile.go`

```go
// CountryCivicLegalProfile stores deterministic, empirical healthcare, language,
// political, and legal metadata for one of the 186 sovereign nations.
type CountryCivicLegalProfile struct {
	ISO3 string `json:"iso3"`

	// Healthcare (v0.11.0)
	HealthRegime string  `json:"health_regime"`  // universal_tax_funded | universal_social_insurance | mixed_employer_public | high_out_of_pocket
	HealthOOP    float64 `json:"health_oop"`     // [0.08..0.75] WHO GHED OOPS%CHE
	PaidSickTier string  `json:"paid_sick_tier"` // comprehensive | moderate | minimal

	// Languages & Culture (v0.14.0 / v0.19.2)
	PrimaryLangs []string `json:"primary_langs"` // 1-2 IDs from 22 macro-language set
	EnglishTier  string   `json:"english_tier"`  // high | moderate | low
	CulturePool  string   `json:"culture_pool"`  // target v0.19.2 statsdb pool key

	// Electoral & Civic Governance (v0.17.2)
	CivicTrack        string `json:"civic_track"`         // competitive_parliamentary | competitive_presidential | managed_dominant_party | one_party_bureaucratic | monarchy_or_junta_appointive
	SemiConstMonarchy bool   `json:"semi_const_monarchy,omitempty"`
	ElectionCycleMos  int    `json:"election_cycle_mos"`  // 36 | 48 | 60 | 72
	ExecTermLimit     int    `json:"exec_term_limit"`     // 0=none, 1=single, 2=two-term, -1=non-elected

	// Legal & Family Norms (v0.12.1 / v0.13.1 / v0.14.0 / v0.17.0)
	GenderLGRTier  string `json:"gender_lgr_tier"` // self_id | medical_gated | restricted
	MaritalProp    string `json:"marital_prop"`    // community_marital_gain | equitable_distribution | separation_religious_plural
	DivorceAccess  string `json:"divorce_access"`  // no_fault | fault_or_wait | civil_banned
	SentencingTier string `json:"sentencing_tier"` // rehabilitative | standard | punitive
	VisaCrimStrict string `json:"visa_crim_strict"` // strict | moderate | lenient
}
```

### 7.2 Component Additions (`internal/domain/modern/components.go`)

- **`CountryComponent` additions (`omitempty` for save compatibility):**
  - `RegimeType string`, `CivicTrack string`, `ElectionCycleTicks kernel.Tick`, `EducationFundingMult float64` (default `1.00`, clamped `[0.75, 1.30]`), `HealthRegime string`, `HealthOOP float64`.
- **`PersonComponent` additions (`v0.14.0`, `v0.17.2`):**
  - `Languages map[string]float64` (`json:"languages,omitempty"` — key is macro-language ID or `"local_national:<ISO3>"`, value `0..100`).
  - `CivicOffice *CivicOfficeState` (`json:"civic_office,omitempty"`):
    ```go
    type CivicOfficeState struct {
        CountryID             kernel.EntityID `json:"country_id"`
        Track                 string          `json:"track"` // electoral | bureaucratic | appointive
        Rung                  int             `json:"rung"`  // 0=candidate, 1..4=held office
        TitleKey              string          `json:"title_key"`
        TermStartTick         kernel.Tick     `json:"term_start_tick"`
        TermEndTick           kernel.Tick     `json:"term_end_tick"`
        ExecTermsServed       int             `json:"exec_terms_served,omitempty"`
        ApprovalRating        float64         `json:"approval_rating"` // 0..100
        CampaignTargetRung    int             `json:"campaign_target_rung,omitempty"`
        CampaignWarChestLocal kernel.Amount   `json:"campaign_war_chest_local,omitempty"`
        LastPolicyTick        kernel.Tick     `json:"last_policy_tick,omitempty"`
    }
    ```
- **`worlddata.sqlite` Schema v3 (`v0.19.0`):** Add the 11 scalar columns (`health_regime`, `health_oop`, `paid_sick_tier`, `primary_langs_csv`, `english_tier`, `civic_track`, `election_cycle_mos`, `exec_term_limit`, `gender_lgr_tier`, `marital_prop`, `divorce_access`, `sentencing_tier`, `visa_crim_strict`) directly to `countries` and validate `186/186` non-empty coverage in `packcheck`.

---

## 8. User Alignment Questions (3 Decisions Before Coding)

1. **Managed / Autocratic Electoral Regimes (`MDP` — e.g., `RUS`, `EGY`, `KAZ`, `VEN`, `RWA`):** Should players in `managed_dominant_party` nations be allowed an optional high-risk **Opposition Challenger** path (with real audit/disqualification/arrest stakes via `v0.17.0`), or strictly restricted to the **Ruling-Bloc / Technocratic Appointment** ladder (matching `OPB`/`MJA`)?
2. **Language Decay & UI Surface (`v0.14.0`):** Should non-native languages slowly decay (`-0.35/mo` down to a `B1` floor of `35` when unused) to incentivize living/working abroad, or stay permanently fixed once learned to avoid tedious maintenance?
3. **Philippines Civil Divorce Ban (`PHL`, `v0.12.1`):** Should `PHL` enforce its real statutory absence of civil divorce (requiring a higher-cost, slower **Annulment** or **Legal Separation** action unless married to a foreign national), or standardize all 186 nations onto at least `fault_or_wait` divorce for mechanical uniformity?

---

## 9. Primary Sources

- **WHO Global Health Expenditure Database (GHED) & World Bank `SH.XPD.OOPC.CH.ZS`:** https://apps.who.int/nha/database | https://data.worldbank.org/indicator/SH.XPD.OOPC.CH.ZS | https://ourworldindata.org/grapher/share-of-out-of-pocket-expenditure-on-healthcare
- **ILO / WORLD Policy Analysis Center & OECD Paid Sick Leave Comparisons:** https://www.worldpolicycenter.org/ | https://www.oecd.org/
- **EF English Proficiency Index (EF EPI 2024):** https://www.ef.com/wwen/epi/
- **CIA World Factbook & Unicode CLDR / Ethnologue (Official Languages):** https://www.cia.gov/the-world-factbook/ | https://cldr.unicode.org/
- **V-Dem Institute — Democracy Report 2025 (Regimes of the World `v2x_regime`):** https://v-dem.net/data/the-v-dem-dataset/ | https://ourworldindata.org/democracy
- **Inter-Parliamentary Union (IPU Parline — Election Cycles & Term Limits):** https://data.ipu.org/
- **ILGA World Trans Legal Mapping / ILGA-Europe Rainbow Map & Equaldex (2024–2026 LGR):** https://ilga.org/ | https://ilga-europe.org/ | https://www.equaldex.com/
- **World Bank Women, Business and the Law (WBL — Marital Property & Marriage/Divorce):** https://wbl.worldbank.org/
- **Institute for Crime & Justice Policy Research — World Prison Brief (ICPR):** https://www.prisonstudies.org/
- **National Immigration Inadmissibility Statutes:** U.S. INA §212(a)(2), Canada IRPA s.36, Australia Migration Act 1958 s.501, UK Immigration Rules (Part Suitability), Japan Immigration Control and Refugee Recognition Act Art. 5, Schengen Borders Code / SIS II.
