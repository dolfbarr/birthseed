# Global 186-Country Higher Education, Licensing Reciprocity & Compulsory Military Service Specification (`v0.14.3` & `v0.19.2`)

- **Status:** Research Specification (Pending User Alignment on §5)
- **Target Releases:** `v0.14.3` (Compulsory Military Service / Conscription & Deferments) and `v0.19.2` (Full 186-Country Global Internationalization Pass)
- **Codebase Anchors:**
  - `internal/storage/fullearth.go` (`186` exact ISO3 records: `6` active core + `60` cohort + `120` extended)
  - `internal/domain/modern/education_v08.go` (current `7` country overrides + `5` regional fallbacks)
  - `internal/sim/commands_education.go` (`enrollEducationHandler`, tuition & student loan amortization)
  - `internal/sim/commands_career_v08.go` & `internal/sim/commands_modern.go` (jurisdiction-scoped credentials & flat `35%` recertification)
- **Invariants:** 100% deterministic Go lookup tables (zero I/O, zero RNG drift), strict SFC conservation (`Country.TreasuryID <-> ActorID` for stipends, buyouts, and fines), `TestAll186CountriesCovered` zero-fallback CI guard against `storage.DefaultFullEarthDataset()`.

---

## 1. Audit of Current `education_v08.go` & Structural Gaps

Live inspection of `internal/domain/modern/education_v08.go`, `internal/sim/commands_education.go`, `internal/sim/commands_career_v08.go`, and `internal/sim/commands_modern.go` identifies six empirical defects that block 186-country fidelity:

| # | Current Implementation (`v0.8.0`) | Verified Empirical Gap | Target Fix (`v0.19.2`) |
| ---: | :--- | :--- | :--- |
| 1 | `7` country overrides (`USA`, `DEU`, `RUS`, `JPN`, `SGP`, `TUR`, `NGA`) + `5` regions (`bologna_eu`, `cis`, `commonwealth`, `north_america`, `global`) | **89 of 186 countries** fall into undifferentiated `EduRegionGlobal` (`0.45` flat tuition, generic `48m` BA) — including `CHN`, `KOR`, `TWN`, `HKG`, all Latin America, all MENA, Francophone/Lusophone Africa, and non-Commonwealth SE Asia. | Expand to **7 verified higher-ed families** + curated per-country overrides covering all **186** ISO3 codes with zero `global` fallback. |
| 2 | `EduRegionBolognaEU` applies flat `0.22` tuition across all 36 mapped European states | Conflates tuition-free public regimes (`DEU`, `NOR`, `FIN`, `SWE`, `DNK`, `AUT`, `CZE`, `POL`, `GRC`, `SVK`, `SVN`) with fee-bearing systems (`NLD`, `CHE`, `ESP`, `ITA`, `BEL`, `PRT`); omits `AND`, `LIE`, `MCO`, `SMR`, `TUR`, and `ISR`; treats `UKR`/`GEO`/`ARM`/`MDA` inconsistently vs `KAZ`/`AZE`. | Separate `EduFamily` (degree structure/nomenclature) from `TuitionMult` & `LoanRegime`, matching Eurydice 2024/2025 & OECD Education at a Glance. |
| 3 | Single fixed-term loan formula (`120m` at `NeutralRate + 0.02`, `CreditScore >= 620`) | Misses **Income-Contingent Loans (ICL)** (`AUS` HECS-HELP, `GBR` Plan 5, `NZL` StudyLink), **CIS merit-based Budget vs. Contract seats** (`RUS`, `KAZ`, `BLR`, `UKR`, `UZB`, etc.), **GCC free tuition + citizen living stipends**, and **Latin American free public flagships** (`ARG` UBA, `BRA` USP, `MEX` UNAM) vs private tuition. | Add `LoanRegime` enum (`standard_amortized`, `income_contingent`, `public_subsidized`, `merit_budget_split`, `citizen_stipend_free`). |
| 4 | `DirectLLBJurisdiction` lists only `10` ISO3s (`SGP`, `TUR`, `NGA`, `GBR`, `IRL`, `AUS`, `NZL`, `IND`, `MYS`, `ZAF`) | Omits `35+` Commonwealth/Anglophone direct-LL.B. jurisdictions (`PAK`, `BGD`, `LKA`, `KEN`, `GHA`, `TZA`, `UGA`, `ZMB`, `ZWE`, `BWA`, `JAM`, `TTO`, `HKG`, `CYP`, `MLT`, etc.); omits `PHL`/`KOR` post-BA Law School (JD) parity alongside `USA`/`CAN`/`JPN`. | Encode `DirectLLB` and `ProfRequiresBachelors` flags directly on `CountryEduProfile`. |
| 5 | `actorActiveCredTags` (`commands_career_v08.go:38`) invalidates any jurisdiction-scoped license where `JurisdictionISO3 != workISO3`; `buyItemHandler` (`commands_modern.go:665`) charges a hardcoded `35%` recertification fee for every country pair | Ignores **EU Directive 2005/36/EC** automatic recognition (`0%` for Medicine/Dentistry/Pharmacy/Nursing/Architecture/Vet across EU-27 + EEA + `CHE`), **TTMRA** (`AUS <-> NZL`, `0%`), **Washington Accord** (`25` full signatories for Engineering), **GCC**, **ASEAN MRA**, **EAEU**, and **CAMES**; under-prices hard cross-system transfers (e.g., `NGA -> USA` USMLE/ECFMG). | Replace binary check & flat `35%` with deterministic `EvaluateLicenseReciprocity(licenseID, originISO3, destISO3)` calibrated from `0%` (automatic) to `50%` (cross-system). |
| 6 | Russia (`RUS`) treated purely as Bologna-compatible `cis` | EHEA suspended `RUS` and `BLR` representation in April 2022; Russia scheduled nationwide rollout of **Basic Higher Education (*Базовое высшее*, 4–6y)** + **Specialized Higher Education (*Специализированное высшее*, 1–3y)** + **Aspirantura** for 2026–2027. | Keep `RUS` in `cis_postsoviet` with updated 2026–2027 national localization labels and exclude `RUS`/`BLR` from EHEA automatic Lisbon parity while preserving `BlocEAEU`. |

---

## 2. 186-Country Higher-Education & Tuition Architecture

### 2.1 Seven Verified Higher-Education Families (ISCED 2011 / WHED Aligned)

Every one of the `186` ISO3 codes in `fullearth.go` maps to exactly one `EduFamily` (structuring durations, entry gates, and `modern.natdeg.<family>` localization keys). **Sum: `40 + 3 + 54 + 10 + 16 + 21 + 42 = 186`.**

| Family ID | Count | BA / 1st Cycle | MA / 2nd Cycle | Professional (Med / Law) | PhD | Default Tuition Mult (Non-MBA / MBA) | Default Loan / Funding Regime | Core Structural Traits |
| :--- | ---: | :---: | :---: | :---: | :---: | :---: | :--- | :--- |
| `bologna_ehea` | **40** | `36m` (180 ECTS) | `24m` (120 ECTS) | Direct `72m` Med / `60m` Law (State Exam / Master) | `36–48m` | `0.08–0.35` / `0.75` | `public_subsidized` (free/admin-fee public in Nordic, DACH, CZ/PL/SK/SI/GR) | Three-cycle Bologna ECTS; EU/EEA citizens pay domestic/free rates; `DEU`/`AUT`/`CHE` dual-track vocational (`30–36m` *Ausbildung* + *Meister* DQR 6). |
| `north_american` | **3** | `48m` | `24m` | **Post-BA** `48m` MD / `36m` JD | `48–60m` (direct from BA) | `1.15–1.35` / `1.35` | `standard_amortized` (high tuition + federal/private student loans) | Credit-hour liberal arts 4y BA/BS; graduate-entry Medicine & Law; direct BA-to-PhD admission. |
| `commonwealth_honours` | **54** | `36m` (`48m` Hons/Eng) | `12–24m` | Direct `60–72m` MBBS / `36–48m` **Direct LL.B.** | `36–48m` | `0.20–0.85` / `0.80` | `income_contingent` (`AUS`/`GBR`/`NZL`) or `public_subsidized` | UK-derived Honours BA/BSc, MBBS/MBChB, Direct LL.B. + vocational Bar/Pupillage; `AUS` HECS-HELP, `GBR` Plan 5, `NZL` StudyLink ICL. |
| `cis_postsoviet` | **10** | `48m` (*Бакалавр* / *Базовое высшее*) | `24m` (*Магистр* / *Спец. высшее*) | Direct `72m` Med / `60m` *Специалитет* | `36–48m` (*Аспирантура*) | `0.05` (Budget) / `0.28` (Contract) / `0.70` MBA | `merit_budget_split` (competitive state-funded seat + stipend vs. paid contract seat) | Dual-track public quota system (Unified State Exam / *ЕГЭ* / *ЕНТ* / *НМТ* merit cutoff); strong Specialist engineering & medical pipelines. |
| `east_se_asia` | **16** | `48m` | `24m` | Direct `72m` MD (`48m` post-BA MD in `PHL`); Law: `36m` post-BA JD (`JPN`/`KOR`/`PHL`), `48m` direct LL.B. (`CHN`/`TWN`/`HKG`/`VNM`/`THA`/`IDN`) | `36–48m` | `0.30–0.65` / `0.75` | `public_subsidized` (`JPN` JASSO / `KOR` KOSAF / `CHN` low public) | Hyper-selective national entrance exams (*Gaokao*, *CSAT*, *Kyotsu*, *GSAT*, *HKDSE*, *SNBT*); `48m` undergraduate baseline; high private cram/university tiering. |
| `latin_american` | **21** | `48–60m` (*Licenciatura* / *Bacharelado*) | `24m` (*Maestría* / *Mestrado*) | Direct `72m` *Médico Cirujano* / `60m` *Abogado* (*Título Profesional*) | `48m` (*Doctorado*) | `0.10–0.55` / `0.65` | `public_subsidized` (free flagship public vs. paid private) | Tuition-free public flagships (`ARG` UBA, `BRA` USP/UNICAMP, `MEX` UNAM, `URY` UdelaR, `ECU`, `CRI`, `CUB`, `VEN`) with competitive admission vs. high-tuition private sector; `CHL` *Gratuidad* / CAE model. |
| `mena_francophone_lmd` | **42** | `36m` (`LMD` Licence) or `48m` (MENA/Gulf BA) | `24m` (*Master* / *Magister*) | Direct `72–84m` *Doctorat en Médecine* / `48–60m` Law | `36–48m` (*Doctorat*) | `0.05–0.30` / `0.55` | `citizen_stipend_free` (GCC) or `public_subsidized` (Maghreb/CAMES/Egypt) | Francophone Africa (`CAMES` 16 states) & Maghreb (`MAR`/`DZA`/`TUN`/`MRT`) follow French 3-2-3 `LMD`; GCC (`SAU`/`ARE`/`QAT`/`KWT`/`OMN`/`BHR`) provide tuition-free public universities + monthly citizen living stipends; Lusophone Africa (`AGO`/`MOZ`/`CPV`) uses Bologna-aligned *Licenciatura*. |

### 2.2 Complete 186-Country Higher-Education Assignment & Key Tuition/Structure Overrides

1. **`bologna_ehea` (40 countries):**
   - *Free / Near-Free Public (`TuitionMult = 0.08–0.14`, `public_subsidized`)*: `AUT`, `CZE`, `DEU` (`30m` dual *Ausbildung*, *Meister* DQR 6), `DNK` (`0.08` + SU grant), `EST`, `FIN`, `GRC`, `ISL`, `LUX`, `NOR`, `POL`, `SVK`, `SVN`, `SWE`, `TUR` (`0.15`, `48m` BA, direct `48m` LL.B.).
   - *Low-to-Moderate Public Fee (`TuitionMult = 0.18–0.35`, `public_subsidized`)*: `ALB`, `AND`, `BEL`, `BIH`, `BGR`, `CHE` (`0.20`, `36m` dual *Lehre*), `FRA` (`0.14` public / `0.55` *Grandes Écoles*), `GEO` (`48m` BA), `HRV`, `HUN` (`0.22` state-scholarship vs fee), `ISR` (`0.32`, `36m` BA, `DirectLLB: true`, `72m` MD), `ITA`, `LIE`, `LTU`, `LVA`, `MCO`, `MDA`, `MKD`, `MNE`, `NLD` (`0.38` statutory fee + DUO loan), `PRT`, `ROU`, `SMR`, `SRB`, `ESP`.
2. **`north_american` (3 countries):**
   - `USA` (`1.35`, post-BA `48m` MD / `36m` JD, direct BA->PhD), `CAN` (`0.85` domestic subsidized vs `USA`, post-BA `48m` MD / `36m` JD, direct BA->PhD), `PRI` (`0.75` UPR public / US-accredited, post-BA `48m` MD / `36m` JD).
3. **`commonwealth_honours` (54 countries):**
   - *Income-Contingent Loan (`income_contingent`)*: `GBR` (`0.85` England/Wales Plan 5 ICL; `36m` BA, `60m` MBBS, `36m` LL.B.), `AUS` (`0.72` HECS-HELP ICL; `36m` BA, `48–60m` MD/MBBS, `48m` LL.B.), `NZL` (`0.58` StudyLink 0%-interest domestic ICL; `36m` BA, `72m` MBChB, `48m` LL.B.).
   - *High-Subsidy / Low-Fee Commonwealth*: `IRL` (`0.38` Free Fees Initiative + €3k student contribution, `EU_EEA_CH`), `MLT` (`0.10`, `EU_EEA_CH`), `CYP` (`0.15`, `EU_EEA_CH`), `SGP` (`0.50` MOE Tuition Grant, `30m` polytechnic, `48m` Hons, direct BA->PhD), `BRN` (`0.08` free citizen tuition + allowance), `BTN` (`0.12`), `MDV` (`0.15` free first-degree scheme), `MUS` (`0.10` free public tertiary), `BHS`, `BRB`, `TTO` (`0.15` GATE subsidy), `SYC`, `LKA` (`0.10` free public universities).
   - *Developing / Mixed Commonwealth (`0.20–0.45`, Direct LL.B. & 60–72m MBBS)*: `IND` (`0.22` IIT/central public vs private; `36–48m` BA/BTech, `66m` MBBS, `36–60m` LL.B.), `PAK`, `BGD`, `NPL`, `MYS` (`0.25` public IPTA vs private), `NGA` (`0.20`, `48m` BA, `72m` MBBS, `60m` LL.B.), `GHA`, `KEN`, `TZA`, `UGA`, `RWA`, `ZAF` (`0.42` NSFAS means-tested + fee), `ZMB`, `ZWE`, `BWA`, `NAM`, `MWI`, `SLE`, `LBR` (`48m` US-influenced BA), `GMB`, `SSD`, `SWZ`, `LSO`, `JAM`, `BLZ`, `GUY`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA`, `PNG`, `FJI`, `SLB`, `VUT`, `WSM`, `TON`.
4. **`cis_postsoviet` (10 countries):**
   - `RUS` (`0.05` Budget / `0.28` Contract; `48m` *Бакалавр*/*Базовое высшее*, `60–72m` *Специалитет*, `24m` *Магистр*, `36m` *Аспирантура*), `BLR` (`0.05`/`0.24`), `UKR` (`0.05`/`0.22`, EHEA member), `KAZ` (`0.05`/`0.26`, EHEA + EAEU), `UZB` (`0.05`/`0.24`), `KGZ` (`0.05`/`0.20`, EAEU), `TJK` (`0.05`/`0.18`), `TKM` (`0.05`/`0.22`), `AZE` (`0.05`/`0.24`, EHEA), `ARM` (`0.05`/`0.24`, EHEA + EAEU).
5. **`east_se_asia` (16 countries):**
   - `JPN` (`0.55`, `48m` BA, `72m` MD, post-BA `36m` Law School JD, `36m` PhD, `selectivity: +0.06` penalty), `KOR` (`0.65`, `48m` BA, `72m` MD, post-BA `36m` Law School JD, high *CSAT* selectivity), `CHN` (`0.18` public tuition capped ~$700–$1,200/yr, `48m` BA, `60m` MBBS, `48m` LL.B., *Gaokao* selectivity), `TWN` (`0.32`, `48m` BA, `72m` MD, `48m` LL.B.), `HKG` (`0.48` UGC-funded, `48m` Hons, `72m` MBBS, `48m` Direct LL.B.), `MAC` (`0.35`), `PRK` (`0.05` state-assigned), `MNG` (`0.22`), `IDN` (`0.24` UKT income-tiered public), `VNM` (`0.20`), `THA` (`0.28`), `PHL` (`0.25` free SUCs RA 10931 vs private; **post-BA `48m` MD & `48m` JD**), `MMR` (`0.15`), `KHM` (`0.22`), `LAO` (`0.18`), `TLS` (`0.16`).
6. **`latin_american` (21 countries):**
   - *Free Public Flagship Core (`0.10–0.18`)*: `ARG` (`0.08` constitutional free public UBA/UNC), `BRA` (`0.15` free federal/state USP/UFRJ via ENEM/Vestibular vs private), `MEX` (`0.14` near-free UNAM/IPN vs private ITESM), `URY` (`0.08` free UdelaR), `ECU` (`0.12` constitutional free public), `VEN` (`0.10`), `CUB` (`0.05` free state), `CRI` (`0.18`), `PAN` (`0.16`), `BOL` (`0.14`), `PRY` (`0.18`), `NIC` (`0.14`), `HND` (`0.16`), `GTM` (`0.16`), `SLV` (`0.20`), `DOM` (`0.18`), `HTI` (`0.22` LMD-aligned `36–48m`), `SUR` (`0.20` Dutch HBO/WO `36–48m`).
   - *Mixed / Tuition-Bearing LatAm*: `CHL` (`0.55` high base tuition offset by *Gratuidad* means-testing), `COL` (`0.38` public *Matrícula Cero* vs private), `PER` (`0.28` free public UNMSM/UNI vs private).
7. **`mena_francophone_lmd` (42 countries):**
   - *GCC Free Public + Citizen Stipend (`0.05` tuition + monthly `TreasuryID -> ActorID` student stipend of `15%` median wage for citizens)*: `SAU`, `ARE`, `QAT`, `KWT`, `OMN`, `BHR`.
   - *Maghreb & Francophone CAMES LMD (`36m` Licence, `24m` Master, `72–84m` Med, `48–60m` Law, `0.10–0.22` public)*: `MAR`, `DZA`, `TUN`, `MRT`, `CIV`, `CMR`, `SEN`, `MLI`, `BFA`, `NER`, `TCD`, `BEN`, `TGO`, `GIN`, `COG`, `COD`, `GAB`, `MDG`, `BDI`, `DJI`.
   - *Mashreq / Nile / Iran / Afghanistan (`48m` BA, `72m` MD, `0.12–0.32`)*: `EGY` (`0.12` free public Cairo/Ain Shams vs private), `IRN` (`0.14` free *Konkur* state seats vs Azad paid), `JOR` (`0.32`), `LBN` (`0.35` free Lebanese Univ vs private AUB/USJ), `IRQ` (`0.12`), `LBY` (`0.10`), `SYR` (`0.12`), `YEM` (`0.14`), `SDN` (`0.18`), `PSE` (`0.24`), `AFG` (`0.12`).
   - *Lusophone & Horn of Africa (`0.15–0.22`)*: `AGO`, `MOZ`, `CPV` (36–48m *Licenciatura*), `ETH` (`0.15` graduate-tax cost-sharing), `SOM` (`0.22`).

---

### 2.3 Cross-Border Degree Portability & Licensing Reciprocity Matrix

Replaces the current binary country-equality gate (`commands_career_v08.go:38,112`) and hardcoded `35%` recertification cost (`commands_modern.go:665`) with a deterministic pair evaluator:

$$\text{RecertCost} = \text{BasePrice}_{\text{dest}} \times \text{FeeMult}(\text{License}, \text{Origin}, \text{Dest})$$
$$\text{RecertOdds} = \text{clamp}\big(\text{BaseExamOdds} + \text{OddsDelta}(\text{License}, \text{Origin}, \text{Dest}),\; 0.15,\; 0.98\big)$$

If `FeeMult == 0.0` (`AutomaticRecognition == true`), `actorActiveCredTags` accepts the license in `destISO3` directly with **zero exam retake and zero fee** (only requiring language fluency check once `v0.14.0` languages ship).

| Mutual Recognition Bloc / Pair Rule | Member ISO3s (Exact Worldline Set) | `medical_board_license` / `allied_health_license` / `vet_board_license` / `architect_license` | `pe_engineering_license` | `bar_exam_license` | `teaching_license` / `clinical_psych_license` | `atpl_pilot_license` |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| **1. EU / EEA / CH (`BlocEU_EEA_CH`)** *(Dir. 2005/36/EC Annex V & Dir. 98/5/EC)* | `AUT`, `BEL`, `BGR`, `HRV`, `CYP`, `CZE`, `DNK`, `EST`, `FIN`, `FRA`, `DEU`, `GRC`, `HUN`, `IRL`, `ITA`, `LVA`, `LTU`, `LUX`, `MLT`, `NLD`, `POL`, `PRT`, `ROU`, `SVK`, `SVN`, `ESP`, `SWE`, `NOR`, `ISL`, `LIE`, `CHE` (`31`) | **`0%` Auto** *(no retake)* | **`15%` / `+15%` odds** *(General System)* | **`20%` / `+10%` odds** *(Dir. 98/5/EC aptitude test)* | **`15%` / `+15%` odds** | **`0%` Auto** *(EASA)* |
| **2. Trans-Tasman (`BlocTTMRA`)** *(TTMRA 1998)* | `AUS`, `NZL` (`2`) | **`0%` Auto** | **`0%` Auto** | **`5%` / `+25%` odds** *(mutual filing)* | **`0%` Auto** | **`0%` Auto** |
| **3. US Domestic / Territory (`USA <-> PRI`)** | `USA`, `PRI` (`2`) | **`0%` Auto** | **`0%` Auto** | **`15%` / `+15%` odds** *(state bar)* | **`0%` Auto** | **`0%` Auto** *(FAA)* |
| **4. US–Canada (`BlocUSCA`)** | `USA`, `CAN` (`2`) | **`15%` / `+15%` odds** *(LCME/USMLE parity)* | **`10%` / `+20%` odds** *(Washington Accord)* | **`25%` / `+5%` odds** | **`20%` / `+10%` odds** | **`10%` / `+20%` odds** |
| **5. Washington Accord (`BlocWashingtonAccord`)** *(25 IEA Full Signatories)* | `AUS`, `BGD`, `CAN`, `CHN`, `TWN`, `CRI`, `HKG`, `IND`, `IDN`, `IRL`, `JPN`, `KOR`, `MYS`, `MEX`, `NZL`, `PAK`, `PER`, `PHL`, `RUS`, `SGP`, `ZAF`, `LKA`, `TUR`, `GBR`, `USA` (`25`) | *(falls through)* | **`10%` / `+20%` odds** *(substantial equivalence)* | *(falls through)* | *(falls through)* | *(falls through)* |
| **6. GCC Unified (`BlocGCC`)** | `SAU`, `ARE`, `QAT`, `KWT`, `OMN`, `BHR` (`6`) | **`10%` / `+18%` odds** *(DataFlow/Prometric)* | **`10%` / `+18%` odds** | **`25%` / `+5%` odds** | **`15%` / `+12%` odds** | **`10%` / `+15%` odds** |
| **7. ASEAN MRAs (`BlocASEAN_MRA`)** | `BRN`, `KHM`, `IDN`, `LAO`, `MYS`, `MMR`, `PHL`, `SGP`, `THA`, `VNM` (`10`) | **`15%` / `+12%` odds** *(ASEAN Med/Nursing/Arch MRA)* | **`15%` / `+15%` odds** *(ACPE)* | **`35%` / `0%` odds** | **`25%` / `+5%` odds** | **`15%` / `+15%` odds** |
| **8. EAEU Treaty (`BlocEAEU`)** | `RUS`, `BLR`, `KAZ`, `ARM`, `KGZ` (`5`) | **`15%` / `+15%` odds** *(exam only; 0% diploma nostrification)* | **`10%` / `+18%` odds** | **`25%` / `+5%` odds** | **`15%` / `+15%` odds** | **`10%` / `+15%` odds** |
| **9. CAMES (`BlocCAMES`)** | `BEN`, `BFA`, `BDI`, `CMR`, `TCD`, `COG`, `COD`, `CIV`, `GAB`, `GIN`, `MDG`, `MLI`, `NER`, `SEN`, `TGO` (`15`) | **`10%` / `+15%` odds** | **`10%` / `+15%` odds** | **`20%` / `+10%` odds** *(OHADA shared code)* | **`10%` / `+15%` odds** | **`15%` / `+15%` odds** |
| **10. Same `EduFamily` (Non-Bloc)** *(e.g. `GBR -> SGP`, `ARG -> CHL`, `DEU -> TUR`)* | Any pair sharing `EduFamily` (or EHEA Lisbon Convention) | **`25%` / `+5%` odds** | **`25%` / `+5%` odds** | **`35%` / `0%` odds** | **`25%` / `+5%` odds** | **`15%` / `+15%` odds** *(ICAO Annex 1)* |
| **11. Cross-System (Default)** *(e.g. `NGA -> USA`, `RUS -> JPN`, `EGY -> DEU`)* | All other country pairs | **`50%` / `-10%` odds** *(full USMLE/ECFMG/*Approbation*)* | **`40%` / `-5%` odds** | **`50%` / `-12%` odds** *(foreign Bar + LL.M.)* | **`45%` / `-8%` odds** | **`15%` / `+12%` odds** *(ICAO conversion)* |

*(Non-jurisdictional global credentials — `cfa_charter`, `cyber_cert`, `exec_coaching` — remain `jurisdiction_scoped: false`, `0%` friction globally.)*

---

## 3. 186-Country Compulsory Military Service / Conscription Specification (`v0.14.3`)

### 3.1 Verified 4-Tier Empirical Classification of All 186 Countries

Audited against 2024–2026 primary sources (CIA World Factbook, EBCO, national defense statutes including Latvia 2024, Taiwan 2024, Myanmar 2024, Bhutan *Gyalsung* 2024, Russia 2024 age-30 law, Georgia 2025 Defense Code, Croatia Oct 2025/2026 reinstatement, Denmark 2025/2026 gender-neutral expansion, Germany Jan 2026 *Neuer Wehrdienst*, Jordan Feb 2026 reactivation, Kuwait Decree-Law 9/2026). **Sum: `40 + 21 + 26 + 99 = 186`.**

#### Tier 1: Active Universal / High-Enforcement Conscription (`universal_active` — 40 countries)

| ISO3 | Gender | Call-Up Age | Active Term (Non-Grad / Uni Grad) | Civilian Alt (`m`) | Uni Defer? | Legal Buyout / Fee Pathway (2026 Real USD Equiv.) | Call-Up Rate | Notes / Primary Calibration |
| :--- | :---: | :---: | :---: | :---: | :---: | :--- | :---: | :--- |
| `SGP` | M | `18–26` | `24m` / `24m` | `0` | No* | None | `0.95` | Mandatory NS (SAF/SPF/SCDF) for citizens & 2nd-gen PRs + annual ICT reservist. |
| `KOR` | M | `18–28` | `18–21m` (`18m` std) | `21–36m` | Yes (`<=28`) | None | `0.92` | Army `18m`, Navy `20m`, Air Force `21m`; alternative public service for Grade 4 / CO. |
| `ISR` | M/F | `18–26` | `32m` M / `24m` F | `24m` (*Sherut Leumi*) | Rare | None | `0.85` | Universal Jewish/Druze; heavy reserve call-ups. |
| `RUS` | M | `18–30` | `12m` / `12m` | `21m` | Yes (`<=27`) | None | `0.78` | Upper age raised `27 -> 30` Jan 2024; digital summons registry (`2025–2026`). |
| `TUR` | M | `20–27` | `6m` / `6m` | `0` | Yes (`<=28`) | **`$12,500`** (*Bedelli Askerlik* -> `1m` basic; *Dövizle* abroad) | `0.90` | Semi-annually civil-servant indexed fee (~472k TRY H2 2026). |
| `FIN` | M | `18–29` | `6–12m` (`9m` avg) | `12m` | Yes (`<=28`) | None | `0.85` | High civic prestige; F voluntary. |
| `CHE` | M | `19–25` | `9m` equiv (`5m` RS + WK) | `14m` (*Zivildienst* 1.5x) | Partial | `3%` income exemption tax (*Wehrpflichtersatzabgabe*) if unfit | `0.75` | Militia model (`18–21wk` basic + refresher courses). |
| `AUT` | M | `18–35` | `6m` / `6m` | `9m` (*Zivildienst*) | Yes (`<=25`) | None | `0.85` | Constitutional male draft; ~45% choose *Zivildienst*. |
| `GRC` | M | `19–27` | `12m` (`9m` border) | `15m` | Yes (`<=27`) | `$9,500` (age 33+ buyout after 20d training) | `0.88` | Mandatory 9–12m; permanent residents abroad deferred. |
| `CYP` | M | `18–27` | `14m` / `14m` | `19m` | Yes | None | `0.90` | National Guard; F voluntary track introduced 2025. |
| `EST` | M | `18–27` | `8–11m` (`11m` std) | `12m` | Yes (`<=23`) | None | `0.70` | Strong reserve pipeline; F voluntary. |
| `HRV` | M | `19–27` | `2m` / `2m` | `3–4m` | Yes (`<=27`) | None | `0.82` | Reintroduced Oct 2025/2026 (2m basic training + net allowance). |
| `TWN` | M | `18–30` | `12m` / `12m` | `12m` | Yes (`<=28`) | None | `0.88` | Restored `4m -> 12m` from Jan 2024 for 2005+ birth cohorts. |
| `UKR` | M | `25–35`* | `24m`* (wartime mob.) | `0` (wartime) | Yes (full-time 1st degree) | None | `0.80` | Mobilization age lowered `27 -> 25` (2024); exit ban for `18–60` M under martial law. |
| `BLR` | M | `18–27` | `18m` / `12m` | `24–36m` | Yes (1st cycle) | None | `0.82` | Merged digital draft registry (2024); harsher evasion penalties (2025). |
| `ARM` | M | `18–27` | `18m` / `18m` | `36m` | Limited | **`$25,000`** (tiered legal buyout / shortened-term fee) | `0.85` | Reduced `24m -> 18m` reform + structured statutory buyout option. |
| `AZE` | M | `18–30` | `18m` / `12m` | `0` | Yes | None | `0.85` | Upper age lowered `35 -> 30` (late 2024); higher evasion fines. |
| `KAZ` | M | `18–27` | `12m` / `12m` | `0` | Yes | None | `0.68` | Digitalized summons & biometric tracking (`2024–2025`). |
| `UZB` | M | `18–27` | `12m` / `12m` | `0` | Yes | **`$1,000`** (`1m` mobilization-reserve buyout) | `0.65` | Wide legal uptake of 1-month paid mobilization-reserve service. |
| `KGZ` | M | `18–27` | `12m` / `12m` | `18m` | Yes | **`$800`** (alternative/reserve fee option) | `0.65` | Active CSTO/national conscription. |
| `TJK` | M | `18–27` | `24m` / `12m` | `0` | Yes | **`$2,600`** (`1m` reserve buyout, law amended 2021) | `0.72` | High enforcement during spring/autumn drafts. |
| `TKM` | M | `18–27` | `24m` / `24m` | `0` | Limited | None | `0.88` | Strict universal male draft; zero CO provision. |
| `MDA` | M | `18–27` | `12m` / `12m` | `12m` | Yes | None | `0.55` | Active 12m draft; partial volunteer mix. |
| `EGY` | M | `18–30` | `36m` / `12m` (BA) | `0` | Yes (`<=28`) | `$5,000` (diaspora initiative only) | `0.85` | Classic education-tiered term: `12m` BA, `24m` mid-diploma, `36m` non-grad. |
| `IRN` | M | `19–30` | `24m` / `24m` | `0` | Yes | Diaspora/overseas cash-conversion fee only | `0.85` | Strict civil penalties (passport/job/bank blocks) for *Sarbazi* evaders. |
| `DZA` | M | `19–30` | `12m` / `12m` | `0` | Yes | None | `0.75` | Mandatory registration at 17; reduced from 18m to 12m. |
| `ARE` | M | `18–30` | `16m` / `11m` (HS+) | `0` | Yes | None | `0.85` | Citizens only; `24–36m` if no HS diploma; F voluntary `11m`. |
| `QAT` | M | `18–35` | `12m` / `12m` | `0` | Yes | None | `0.82` | Citizens only (Law 5/2018); F voluntary. |
| `KWT` | M | `18–35` | `12m` / `12m` | `0` | Yes | None | `0.80` | Citizens only; reinforced via Decree-Law 9/2026 (tied to licensing/jobs). |
| `JOR` | M | `18–25` | `3m` / `3m` | `0` | Yes | None | `0.75` | Reactivated Feb 2026 (*Service to the Flag*), 3m intensive training + stipend. |
| `VNM` | M | `18–25` | `24m` / `24m` | `0` | Yes (`<=27`) | None | `0.65` | Standard 24m active duty (36m Navy/technical). |
| `LAO` | M | `18–27` | `18m` / `18m` | `0` | Yes | None | `0.60` | Compulsory male military service. |
| `MMR` | M/F | `18–35` | `24m` / `24m` | `0` | No | None | `0.70` | Military Service Law activated Feb 2024 (M `18–35`, F `18–27`); wartime stress. |
| `MNG` | M | `18–25` | `12m` / `12m` | `12m` | Yes | **`$1,800`** (monetary alternative fee) | `0.60` | Mixed professional + 12m conscription. |
| `BTN` | M/F | `18–22` | `12m` (`3m` BMT + `9m` skill) | `0` (civic built-in) | Yes | None | `0.90` | *Gyalsung* National Service launched Sep 2024 for all 18yo citizens (`+Edu` & `+PHY`). |
| `PRK` | M/F | `17–28` | `60m`* M / `36m`* F | `0` | Rare | None | `0.95` | Real-world up to `8–10y` M / `3–5y` F; see Alignment Q1 for gameplay duration cap. |
| `CUB` | M | `18–28` | `24m` / `12m` (uni) | `24m` (social) | Partial | None | `0.85` | *Servicio Militar Activo*; F voluntary. |
| `SDN` | M/F | `18–33` | `18–24m` / `12m` | `0` | Partial | None | `0.65` | Statutory M/F conscription; heightened wartime mobilization (`2023–2026`). |
| `MOZ` | M/F | `18–35` | `24–60m`* | `0` | Yes | None | `0.55` | Extended from 2y to 5y in Dec 2023/2024; see Alignment Q1 for gameplay cap. |
| `TCD` | M/F | `20–30` | `36m` M / `12m` F | `12m` (F civic) | Yes | None | `0.55` | Statutory M/F conscription under military oversight. |

#### Tier 2: Active Selective / Quota / Lottery Conscription (`selective_lottery` — 21 countries)

Enforced on a subset of eligible cohorts via lottery, quota, or competitive evaluation (`CallUpRate: 0.06..0.30`):

| ISO3 | Gender | Age | Term | Civ Alt | Uni Defer | Call-Up Rate | Mechanism Summary |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `NOR` | M/F | `18–24` | `12m` | `0` | Yes | `0.15` | Gender-neutral universal evaluation since 2015; competitive selection (~15%). |
| `SWE` | M/F | `18–24` | `9–15m` (`11m`) | `11m` | Yes | `0.10` | Gender-neutral *Totalförsvarsplikt* reinstated 2017; ~8–10% selected. |
| `DNK` | M/F | `18–24` | `11m` | `11m` | Yes | `0.18` | Gender-neutral lottery expanded `2025/2026`; duration raised `4m -> 11m`. |
| `LVA` | M | `18–27` | `11m` | `11m` | Yes | `0.20` | Reintroduced Jan 2024 (*Valsts aizsardzības dienests*); random lottery after volunteers. |
| `LTU` | M | `18–23` | `9m` | `10m` | Yes | `0.22` | Reintroduced 2015; annual lottery fills remaining quota after volunteers. |
| `GEO` | M | `18–27` | `6/8/11m` (`8m`) | `12m` | Yes | `0.25` | 2025 Defense Code electronic random selection; **`$3,700` (10,000 GEL)** 1y deferment fee (`<=25`). |
| `THA` | M | `21–26` | `24m` (`6–12m` BA) | `0` | Yes (`<=26`) | `0.18` | Annual red/black card lottery at 21 (volunteers & ROTC *Ror Dor* exempt). |
| `BRA` | M | `18–24` | `12m` | `12m` | Yes | `0.07` | Universal registration at 18; >90% released to excess-contingent reserve. |
| `MEX` | M | `18–22` | `12m` (weekend) | `0` | No (weekend) | `0.25` | SMN *sorteo* lottery: white ball = Saturday training (`+8 BW`, **no job/uni pause**); black ball = exempt. |
| `COL` | M | `18–24` | `18m` (`12m` HS) | `0` | Yes | `0.22` | *Libreta militar* mandatory clearance; high exemption & buyout-tax (*cuota de compensación*) rate. |
| `BOL` | M | `18–22` | `12m` | `0` | Yes | `0.25` | Mandatory quota backstop when volunteers fall short. |
| `PRY` | M | `18–26` | `12m` | `12m` (CO) | Yes | `0.15` | Constitutional male service with broad CO & student exemptions. |
| `MAR` | M/F | `19–25` | `12m` | `0` | Yes | `0.12` | Reinstated 2019; selective annual census (~20,000 recruits/yr). |
| `TUN` | M/F | `20–25` | `12m` | `0` | Yes | `0.15` | Statutory 12m service with selective call-up enforcement. |
| `AGO` | M | `20–30` | `24m` | `0` | Yes | `0.18` | Registration mandatory at 18; selective call-up relative to youth cohort. |
| `SEN` | M | `20–25` | `24m` | `24m` (civic) | Yes | `0.10` | Selective draft/civic quota; predominantly professional force. |
| `BEN` | M/F | `18–30` | `18m` | `18m` | Yes | `0.08` | Selective educated (*baccalauréat*) conscription; mostly volunteer. |
| `CPV` | M | `18–30` | `24m` | `0` | Yes | `0.15` | Constitutional selective draft alongside volunteers. |
| `MLI` | M/F | `18–28` | `24m` | `0` | Yes | `0.18` | Selective 24m service; elevated junta mobilization (`2024–2025`). |
| `NER` | M/F | `18–28` | `24m` | `0` | Yes | `0.18` | Selective 24m service + post-2023 general mobilization decrees. |
| `BFA` | M | `18–30` | `18m` | `0` | Yes | `0.20` | 2024–2025 general mobilization / selective defense requisition decrees. |

#### Tier 3: De Jure / Suspended / Registration-Only (`dejure_suspended` — 26 countries)

Zero routine peacetime call-up (`CallUpRate = 0.00`). Emits at most a non-blocking Age 18–19 registration Chronicle flavor beat (and exposes a future `v0.16.0` crisis-mobilization hook):

- **Registration / Assessment Active (`9`):** `USA` & `PRI` (Selective Service M 18–25), `DEU` (Jan 2026 *Neuer Wehrdienst* mandatory M digital questionnaire + voluntary track, conditional *Bedarfswehrpflicht*), `FRA` (1-day JDC civic registration), `NLD` (gender-neutral letter at 17), `POL` (annual *kwalifikacja wojskowa* at 19), `PRT` (1-day *Dia da Defesa Nacional* at 18), `CHN` (universal registration at 18, filled 100% by volunteers), `SRB` (suspended 2011; 75-day M draft scheduled for late 2026–2027 rollout — flip to Tier 1 once enacted in live patch).
- **Legally Suspended / Emergency-Only Backstop (`17`):** `ARG`, `CHL`, `COD`, `ECU`, `ESP`, `ETH`, `GIN`, `GTM`, `ITA`, `KHM`, `LBY`, `PER`, `ROU`, `SLV`, `SOM`, `SYR` *(post-2024/2025 transitional suspension/amnesty)*, `VEN` *(registration only; forced draft barred)*.

#### Tier 4: All-Volunteer Professional & Non-Militarized States (`volunteer_or_none` — 99 countries)

Zero conscription obligation (`CallUpRate = 0.00`, zero registration interrupts):

- **All-Volunteer Standing Armed Forces (`83`):**
  `AFG`, `ALB`, `ATG`, `AUS`, `BDI`, `BEL`, `BGD`, `BGR`, `BHR`, `BHS`, `BIH`, `BLZ`, `BRB`, `BRN`, `BWA`, `CAN`, `CIV`, `CMR`, `COG`, `CZE`, `DJI`, `DOM`, `FJI`, `GAB`, `GBR`, `GHA` *(NSS civic)*, `GMB`, `GUY`, `HKG` *(PLA garrison)*, `HND`, `HTI`, `HUN`, `IDN`, `IND`, `IRL`, `IRQ`, `JAM`, `JPN`, `KEN`, `KNA`, `LBN`, `LBR`, `LKA`, `LSO`, `LUX`, `MAC` *(PLA garrison)*, `MDG`, `MDV`, `MKD`, `MLT`, `MNE`, `MRT`, `MWI`, `MYS`, `NAM`, `NGA` *(NYSC civic)*, `NIC`, `NPL`, `NZL`, `OMN`, `PAK`, `PHL`, `PNG`, `RWA`, `SAU`, `SLE`, `SSD`, `SUR`, `SVK`, `SVN`, `SWZ`, `SYC`, `TGO`, `TLS`, `TON`, `TTO`, `TZA`, `UGA`, `URY`, `YEM`, `ZAF`, `ZMB`, `ZWE`.
- **No Standing Regular Army (`NoStandingArmy: true` — `16`):**
  `AND`, `CRI`, `DMA`, `GRD`, `ISL`, `LCA`, `LIE`, `MCO`, `MUS`, `PAN`, `PSE`, `SLB`, `SMR`, `VCT`, `VUT`, `WSM`.

---

### 3.2 Conscription Gameplay Loop & State Machine (`v0.14.3`)

```mermaid
stateDiagram-v2
    [*] --> None
    None --> ExemptMedical: Age==MinAge & (CongFrail | CongLame | Health<45)
    None --> CallUpPending: Birthday in [MinAge..MaxAge] & Roll < CallUpRate
    None --> Completed: Passed MaxAge without call-up / Tier 3-4
    CallUpPending --> ActiveService: Choice 1 Serve Active
    CallUpPending --> DeferredUni: Choice 2 Uni Deferment (EnrolledDegree!="")
    CallUpPending --> CivilianService: Choice 3 Zivildienst (CivAltMonths>0)
    CallUpPending --> ActiveService: Choice 4 Buyout (short 1m basic e.g. TUR/UZB)
    CallUpPending --> Completed: Choice 4 Full Buyout (e.g. ARM/KGZ)
    CallUpPending --> Evaded: Choice 5 Evade / Flee Abroad
    DeferredUni --> CallUpPending: Degree completed or dropped out & Age <= MaxAge
    DeferredUni --> Completed: Age > MaxAge
    ActiveService --> Completed: MonthsLeft == 0 (+veteran_service)
    CivilianService --> Completed: MonthsLeft == 0
    Evaded --> ArrestInterrupt: Re-enters DraftEvaderISO3 (v0.14.0/v0.17.0)
```

1. **Eligibility & Screening Hook (`internal/systems/household/system.go` annual birthday tick):**
   - Evaluates actor's `CitizenshipCountryID` policy (`CountryConscriptionPolicyFor(citizenISO3)`).
   - Gender check uses `v0.13.1` `pc.BiologicalSex` (`"male"` / `"female"`; deterministic `"male"` fallback if unset in legacy saves).
   - **Medical Exemption:** If `HasTrait(pc.CongenitalTraits, CongFrail) || HasTrait(pc.CongenitalTraits, CongLame) || health < 45.0`, immediately sets `ConscriptionExemptMedical`, emits Chronicle notice (and activates `3%` Swiss *Wehrpflichtersatzabgabe* annual surcharge in `CHE` until age 37).
   - **Selective / Lottery Roll:** Deterministic `ws.RNG.Float64() < policy.CallUpRate`. Failed roll in Tier 2 (`BRA`, `SWE`, `NOR`, `DNK`, `THA`, `LVA`, `LTU`, `MEX`) sets `ConscriptionExemptQuota` (one-shot clearance, no further harassment).
   - **Interrupt Enqueue:** Enqueues high-priority `kernel.PendingInterrupt{StoryletID: "conscription_callup_notice"}` (blocks tick progression until resolved, matching `career_layoff_notice`).

2. **Resolution Choices (`conscription_callup_notice`):**
   - **Option A — Report for Active Service:**
     - Sets `ConscriptionStatus = ConscriptionActive`, `MonthsLeft = EffectiveTerm` (applies `GradServiceMonths` if actor holds `DegreeBachelors+`, e.g., `EGY` `36m -> 12m`, `AZE`/`BLR`/`TJK` -> `12m`).
     - **Protected Job & University Pause:** If employed, pauses career (`CareerPausedForService = true`, monthly salary `0`, tenure & rung preserved, layoff immune); if enrolled (`EnrolledDegree != ""`), pauses `DegreeMonthsLeft` countdown without dropout. *(Exception: `MEX` weekend SMN adds `+8 BW` without pausing job or university.)*
     - **SFC Stipend:** Monthly `ws.Ledger.Transfer(tick, cc.TreasuryID, actor.ID, cc.Currency, stipendLocal, "military:conscript_stipend", false)` where `stipendLocal = round(city.MedianFormalWage * policy.StipendWageFrac)` (`0.18–0.45`).
     - **Monthly Deltas:** `+85 BW` (blocks concurrent full-time job/study), `+0.5 Health/mo` (capped at soft cap), `+0.4 PHY` fitness drift, `+0.6..+1.8 Stress/mo` (scaled by `policy.HarshnessMult`: `0.6` Nordic/CHE/AUT, `1.0` SGP/KOR/TUR, `1.8` wartime/authoritarian `UKR`/`MMR`/`PRK`/`RUS`/`SDN`).
     - **Completion Reward:** Clears pause flags, restores job/study seamlessly, grants `veteran_service` tag (`+4 Reputation`, `+5%` public-sector/defense/security interview bonus in `ISR`/`SGP`/`FIN`/`CHE`/`KOR`).
   - **Option B — University Deferment** *(shown/enabled iff `pc.EnrolledDegree != "" && policy.AllowsUniDeferment && pc.AgeYears < policy.MaxDeferAge`)*:
     - Sets `ConscriptionStatus = ConscriptionDeferred`, `DeferredUntilTick = tick + pc.DegreeMonthsLeft + 2`. Re-triggers `conscription_callup_notice` immediately if player drops out or graduates while `AgeYears <= MaxAge`.
   - **Option C — Civilian Alternative Service (*Zivildienst*)** *(enabled iff `policy.CivilianAltMonths > 0`)*:
     - Sets `ConscriptionStatus = ConscriptionCivilian`, `MonthsLeft = policy.CivilianAltMonths`. Same job/uni pause and `TreasuryID -> ActorID` stipend, `0.4x` stress load, no `veteran_service` tag.
   - **Option D — Legal Buyout / Shortened-Term Fee** *(enabled iff `policy.BuyoutUSD > 0` and affordable via `canAffordWithAutoFX`)*:
     - Strict SFC payment `ActorID -> Country.TreasuryID` (`"military:buyout_fee"`). Converts active duty to `policy.BuyoutShortMonths` (`1m` for `TUR`/`UZB`/`TJK`, `0m` instant completion for `ARM`/`KGZ`/`MNG`, or `12m` deferment for `GEO` `10,000 GEL` if `Age < 25`).
   - **Option E — Evade / Flee Abroad:**
     - Appends `citizenISO3` to `pc.Conscription.EvaderISO3`, sets `Status = ConscriptionEvaded`, `+14 Stress`, `+25 ComplianceRisk` in `citizenISO3`.
     - If actor remains in `citizenISO3`, triggers monthly `18%` apprehension hazard -> `conscription_evasion_arrest` interrupt.
     - **Cross-Border Return-Home Hook (`v0.14.0` Migration & `v0.17.0` Crime):** Relocating/visiting any country in `pc.Conscription.EvaderISO3` triggers deterministic `conscription_evasion_arrest` at border entry: actor faces `fine = 3x–12x monthly median wage` (`ActorID -> TreasuryID`) + choice of immediate forced service OR `v0.17.0` criminal indictment (`LegalStatusIndicted` / `3–24m` prison sentence) until reaching statutory statute-of-limitations age (`MaxAge + 10`) or obtaining second citizenship (`v0.14.0`) and renouncing.

---

## 4. Compact Go Schema (`internal/domain/modern`)

Designed for zero reflection, `O(1)` lookup, save backward-compatibility (`omitempty`), and compile-time/CI exhaustiveness verification against all `186` countries in `storage.DefaultFullEarthDataset()`.

```go
// internal/domain/modern/education_global.go
package modern

type EduFamily string

const (
	EduFamilyBolognaEHEA        EduFamily = "bologna_ehea"
	EduFamilyNorthAmerican      EduFamily = "north_american"
	EduFamilyCommonwealthHons   EduFamily = "commonwealth_honours"
	EduFamilyCISPostSoviet      EduFamily = "cis_postsoviet"
	EduFamilyEastSEAsia         EduFamily = "east_se_asia"
	EduFamilyLatinAmerican      EduFamily = "latin_american"
	EduFamilyMENAFrancophoneLMD EduFamily = "mena_francophone_lmd"
)

type LoanRegime string

const (
	LoanStandardAmortized LoanRegime = "standard_amortized"
	LoanIncomeContingent  LoanRegime = "income_contingent"   // AUS HECS-HELP, GBR Plan 5, NZL
	LoanPublicSubsidized  LoanRegime = "public_subsidized"   // Nordic, DACH, EU, LatAm public
	LoanMeritBudgetSplit  LoanRegime = "merit_budget_split"  // CIS Budget vs Contract seats
	LoanCitizenStipend    LoanRegime = "citizen_stipend_free"// GCC free tuition + stipend
)

// ReciprocityBloc is a deterministic bitmask for cross-border licensing treaties.
type ReciprocityBloc uint16

const (
	BlocEU_EEA_CH        ReciprocityBloc = 1 << iota // Directive 2005/36/EC + 98/5/EC + EASA
	BlocTTMRA                                        // Australia <-> New Zealand (1998)
	BlocWashingtonAccord                             // 25 IEA engineering full signatories
	BlocGCC                                          // Gulf Cooperation Council
	BlocASEAN_MRA                                    // 10 ASEAN Mutual Recognition Arrangements
	BlocEAEU                                         // Eurasian Economic Union
	BlocCAMES                                        // 15 Francophone African CAMES states
	BlocUSCA                                         // USA <-> CAN bilateral parity
	BlocUSDomestic                                   // USA <-> PRI domestic jurisdiction
	BlocEHEA                                         // Lisbon Recognition Convention (active EHEA)
)

type CountryEduProfile struct {
	ISO3                  string          `json:"iso3"`
	Family                EduFamily       `json:"family"`
	LocaleProfileKey      string          `json:"locale_profile_key"` // e.g. "deu", "usa", or string(Family)
	LoanRegime            LoanRegime      `json:"loan_regime"`
	Blocs                 ReciprocityBloc `json:"blocs"`
	TuitionMult           float64         `json:"tuition_mult"`            // non-MBA base multiplier
	ContractTuitionMult   float64         `json:"contract_tuition_mult"`   // CIS non-budget fallback (>0 iff MeritBudgetSplit)
	MBATuitionMult        float64         `json:"mba_tuition_mult"`
	StipendWageFrac       float64         `json:"stipend_wage_frac"`       // GCC/Nordic/CIS budget monthly stipend
	VocationalMonths      int             `json:"vocational_months"`       // 24 or 30 (DEU/CHE/AUT/SGP)
	BachelorsMonths       int             `json:"bachelors_months"`        // 36 or 48 (60 in select LatAm)
	MastersMonths         int             `json:"masters_months"`          // 12 or 24
	MedMonths             int             `json:"med_months"`              // 48 (post-BA) or 60..72 (direct)
	LawMonths             int             `json:"law_months"`              // 36 (post-BA/LLB) or 48..60
	PhDMonths             int             `json:"phd_months"`              // 36 or 48
	MedRequiresBachelors  bool            `json:"med_requires_bachelors"`  // USA, CAN, PRI, PHL
	LawRequiresBachelors  bool            `json:"law_requires_bachelors"`  // USA, CAN, PRI, JPN, KOR, PHL
	DirectLLB             bool            `json:"direct_llb"`              // Commonwealth, ISR, TUR, etc.
	PhDAllowsDirectBA     bool            `json:"phd_allows_direct_ba"`    // USA, CAN, PRI, SGP
	EntranceSelectivity   float64         `json:"entrance_selectivity"`    // e.g. -0.06 Gaokao/CSAT/Kyotsu
}

type LicenseReciprocityResult struct {
	AutomaticRecognition bool    // true => valid immediately, 0% fee, no exam retake
	FeeMultiplier        float64 // 0.00..0.50 replacing hardcoded 0.35
	ExamOddsDelta        float64 // -0.12..+0.25 applied to ItemDef.ExamBaseOdds
	MatchedBlocKey       string  // i18n key for UI tooltip (e.g. "modern.reciprocity.eu_2005_36")
}

// Primary lookup signatures:
// func CountryEduProfileFor(iso3 string) CountryEduProfile
// func EvaluateLicenseReciprocity(licenseID, originISO3, destISO3 string) LicenseReciprocityResult
```

```go
// internal/domain/modern/conscription.go
package modern

import "worldline/internal/kernel"

type ConscriptionTier uint8

const (
	ConscriptionTierVolunteerOrNone ConscriptionTier = iota // Tier 4 (99 states; 16 NoStandingArmy)
	ConscriptionTierDeJureSuspended                         // Tier 3 (26 states; registration/backstop)
	ConscriptionTierSelectiveLottery                        // Tier 2 (21 states; quota/lottery)
	ConscriptionTierUniversalActive                         // Tier 1 (40 states; universal/high-enforcement)
)

type ConscriptionGender uint8

const (
	ConscriptNone ConscriptionGender = iota
	ConscriptMaleOnly
	ConscriptGenderNeutral
)

type ConscriptionStatus string

const (
	ConscriptionStatusNone          ConscriptionStatus = ""
	ConscriptionStatusDeferred      ConscriptionStatus = "deferred"
	ConscriptionStatusActive        ConscriptionStatus = "active"
	ConscriptionStatusCivilian      ConscriptionStatus = "civilian"
	ConscriptionStatusCompleted     ConscriptionStatus = "completed"
	ConscriptionStatusExemptMedical ConscriptionStatus = "exempt_medical"
	ConscriptionStatusExemptQuota   ConscriptionStatus = "exempt_quota"
	ConscriptionStatusEvaded        ConscriptionStatus = "evaded"
)

type CountryConscriptionPolicy struct {
	ISO3                string             `json:"iso3"`
	Tier                ConscriptionTier   `json:"tier"`
	Gender              ConscriptionGender `json:"gender"`
	NoStandingArmy      bool               `json:"no_standing_army,omitempty"`
	MinAge              int                `json:"min_age"`
	MaxAge              int                `json:"max_age"`
	MaxDeferAge         int                `json:"max_defer_age"`
	CallUpRate          float64            `json:"call_up_rate"`         // 0.00..0.95
	ServiceMonths       int                `json:"service_months"`       // standard male term
	FemaleServiceMonths int                `json:"female_service_months"`// 0 => same as ServiceMonths
	GradServiceMonths   int                `json:"grad_service_months"`  // reduced BA+ term (EGY/AZE/BLR/TJK/THA/CUB)
	CivilianAltMonths   int                `json:"civilian_alt_months"`  // 0 => no civilian alternative
	AllowsUniDeferment  bool               `json:"allows_uni_deferment"`
	WeekendOnly         bool               `json:"weekend_only"`         // MEX SMN (no job/uni pause)
	BuyoutUSD           kernel.Amount      `json:"buyout_usd"`           // 2026 real USD minor units (0 => none)
	BuyoutShortMonths   int                `json:"buyout_short_months"`  // e.g. 1m basic training (TUR/UZB/TJK)
	BuyoutIsDeferOnly   bool               `json:"buyout_is_defer_only"` // GEO 10,000 GEL 1y deferment
	ExemptionTaxRate    float64            `json:"exemption_tax_rate"`   // CHE 0.03 Wehrpflichtersatzabgabe
	StipendWageFrac     float64            `json:"stipend_wage_frac"`    // TreasuryID -> ActorID monthly allowance
	HarshnessMult       float64            `json:"harshness_mult"`       // 0.6..1.8 stress/discipline scaler
	PrestigeVeteranTag  bool               `json:"prestige_veteran_tag"` // +Rep/hiring bonus (SGP/ISR/FIN/CHE/KOR)
}

// ConscriptionState embeds directly into PersonComponent (`json:"conscription,omitempty"`).
type ConscriptionState struct {
	Status              ConscriptionStatus `json:"status,omitempty"`
	CountryISO3         string             `json:"country_iso3,omitempty"`
	MonthsLeft          int                `json:"months_left,omitempty"`
	DeferredUntilTick   kernel.Tick        `json:"deferred_until_tick,omitempty"`
	JobPausedForService bool               `json:"job_paused_for_service,omitempty"`
	EvaderISO3          []string           `json:"evader_iso3,omitempty"`
	ExemptionTaxUntil   int                `json:"exemption_tax_until_age,omitempty"`
}

// Primary lookup signature:
// func CountryConscriptionPolicyFor(iso3 string) CountryConscriptionPolicy
```

### Verification Contracts (Pre-Implementation Test Matrix)
1. **`TestAll186CountriesEduAndConscriptionCoverage`:** Iterates every record from `storage.DefaultFullEarthDataset()` (`len == 186`), asserting explicit non-fallback presence in both `CountryEduProfileFor(iso3)` and `CountryConscriptionPolicyFor(iso3)`, valid duration bounds (`12 <= m <= 84`), valid tuition bounds (`0.05 <= mult <= 1.50`), and `CallUpRate == 0` for Tiers 3–4.
2. **`TestReciprocityMatrixInvariants`:** Verifies `DEU <-> AUT` (`0%` Medicine, `20%` Law), `AUS <-> NZL` (`0%` all), `USA <-> JPN` (`10%` PE Engineering via Washington Accord, `50%` Medicine), `NGA -> USA` (`50%` Medicine), and `atpl_pilot_license` (`<= 15%` globally).
3. **`TestConscriptionSFCAndPauseConservation`:** Verifies `VerifyConservation()` across active service (`TreasuryID -> ActorID` stipend), buyout (`ActorID -> TreasuryID`), job/university pause restoration, medical exemption (`CongFrail`/`CongLame`), and return-home `EvaderISO3` arrest trigger.

---

## 5. User Alignment Questions (Before Implementation)

1. **Extreme-Duration & Wartime Conscription Caps (`PRK` 60–120m, `MOZ` 60m, `UKR` wartime mobilization):** Should `v0.14.3` cap active conscription terms at **`36m`** for simulation pacing (retaining elevated `HarshnessMult` and emigration/evasion risk), or enforce full statutory durations (`60m+` in `PRK`/`MOZ`)?
2. **Dynamic Tuition Mechanics (`CIS` Merit Budget Seats, `GCC` Citizen Stipends & `ICL` Income-Contingent Loans):** Should `v0.19.2` implement all three dynamic financing regimes (CIS `EDU+INT` Budget-vs-Contract cutoff, GCC monthly citizen student stipends, and `AUS`/`GBR`/`NZL` income-contingent loan repayment), or start with static country multipliers + `ICL` first to stay strictly inside locked `BALANCE_METHODOLOGY_RESEARCH.md` wealth ceilings?
3. **Tier-3 Registration & Crisis Activation (`USA`/`PRI`, `DEU` 2026 *Neuer Wehrdienst*, `FRA`, `NLD`, `CHN`, `SRB`):** Should Tier-3 states emit a single non-blocking Age 18–19 registration Chronicle beat (with an optional hook allowing `v0.16.0` macro/geopolitical crisis shocks to temporarily activate drafts in Tier-3 nations), or stay completely silent in peacetime?

---

## Sources

- **UNESCO Institute for Statistics (UIS) — ISCED 2011 & ISCED-F 2013:** [uis.unesco.org](https://uis.unesco.org/)
- **IAU / UNESCO World Higher Education Database (WHED):** [whed.net](https://www.whed.net/)
- **European Higher Education Area (EHEA) — Official 49 Member Countries & Bologna Process:** [ehea.info](https://ehea.info/) | [enic-naric.net](https://www.enic-naric.net/)
- **European Commission / Eurydice — National Student Fee and Support Systems in European Higher Education (2023/2024–2024/2025):** [eurydice.eacea.ec.europa.eu](https://eurydice.eacea.ec.europa.eu/)
- **OECD — Education at a Glance (2024 & 2025):** [oecd.org](https://www.oecd.org/en/publications/education-at-a-glance.html)
- **EU Directive 2005/36/EC (as amended by Directive 2013/55/EU) — Recognition of Professional Qualifications:** [eur-lex.europa.eu](https://eur-lex.europa.eu/eli/dir/2005/36/oj)
- **International Engineering Alliance — Washington Accord Full Signatories (25 Signatories):** [ieagreements.org](https://www.ieagreements.org/accords/washington/signatories/)
- **ASEAN Mutual Recognition Arrangements (MRAs):** [asean.org](https://asean.org/)
- **Conseil Africain et Malgache pour l'Enseignement Supérieur (CAMES — LMD Framework):** [lecames.org](https://www.lecames.org/)
- **CIA World Factbook — Military Service Age and Obligation:** [cia.gov/the-world-factbook](https://www.cia.gov/the-world-factbook/)
- **European Bureau for Conscientious Objection (EBCO) — Annual Reports (2024–2025):** [ebco-beoc.org](https://www.ebco-beoc.org/)
- **National Defence Statutes Verified (2024–2026):** Georgia Legislative Herald Defense Code ([matsne.gov.ge](https://matsne.gov.ge/)), Croatian Ministry of Defence ([morh.hr](https://www.morh.hr/)), Bhutan Gyalsung National Service ([gyalsunginfra.bt](https://gyalsunginfra.bt/)), UAE Government Portal National Service ([u.ae](https://u.ae/)).
