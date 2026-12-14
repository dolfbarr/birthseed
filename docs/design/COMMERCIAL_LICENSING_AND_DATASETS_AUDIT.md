# Worldline Commercial Licensing, Go Dependencies & Open-Data Dataset Audit (`v1.0.5`)

- **Status:** Audited (`2026-12-14`) & Scheduled for `v1.0.5` (`Commercial Licensing, Clean-Room Open Data & Legal Packaging`)
- **Target Release:** `v1.0.5`
- **Primary Packages:** `internal/storage`, `internal/domain/modern`, `packs/modern-2026`, `packs/packcheck_sync.go`, `tools/ingest`, `cmd/worldline`, `.github/workflows/release.yml`
- **Disclaimer:** Technical compliance audit grounded in primary upstream license texts and repository source files; obtain formal legal counsel sign-off prior to commercial publication.

---

## Executive Verdict

Worldline's **compiled Go dependency tree is 100% commercially permissive (zero compiled copyleft dependencies)** across all 32 `go.mod` modules, and **zero third-party font binaries or raw statistical database dumps** are bundled in the repository or compiled executable.

However, **Worldline cannot be distributed commercially as-is** due to three verified blockers:
1. **Non-Commercial, ShareAlike & Proprietary Dataset Exposure:** `internal/storage/fullearth.go:27-200` compiles 24 attribution entries directly into the binary via `DefaultAttributions()` and embeds them into `worlddata.sqlite`, including Non-Commercial / No-Redistribution / ShareAlike sources (`ilga_world`, `equaldex`, `williams_gai`, `pew_grl`, `wvs_wave7`, `who_gisah`, `who_gho`, `unesco_uis`, `unodc`, and conditional `bis_opendata`). Three of those blocked IDs (`pew_grl`, `wvs_wave7`, `who_gisah`) are actively enforced as mandatory by `packs/packcheck_sync.go:411-428`. Several embedded 186-country Go tables also derive from NC/SA/proprietary indices (`v_dem`, `ef_epi`, `world_policy_center`, `icpr_wpb`, `HDT`).
2. **Missing Root & Archive Legal Artifacts:** No `LICENSE`, `NOTICE`, or `THIRD_PARTY_NOTICES.md` exists at the repository root or in `.github/workflows/release.yml:86,111,139`. Distributing binaries today omits required copyright notices and Apache-2.0 §4(a)/(d) attributions (`gopkg.in/yaml.v3` Canonical `NOTICE`, `modernc.org/sqlite`/`libc`/`memory` BSD-3 inherited notices, and CC BY 4.0 attributions).
3. **Third-Party Trademark Collisions:** Three real-world same-country/same-sector MNC collisions in `packs/modern-2026/mncs.yaml` (`solaris_fintech`, `helix_biopharma`, `helvetia_trust`), two registered financial/project-management certification marks (`CFA`, `PMP`) in `packs/modern-2026/items.yaml` + locales, and one medical-college trademark (`"ACOG"`) in `internal/sim/queries_actions.go:1604`.

---

## 1. Go Module Dependency Audit (`go.mod` & `go.sum`)

Every module in `go.mod` was verified against its local `LICENSE*`, `NOTICE`, and `README.md` files under `/home/dolf/.local/share/go/pkg/mod`, and binary linkage was verified via `go list -deps ./cmd/worldline` and `go mod why -m`.

### 1.1 Copyleft Audit: Zero Compiled Copyleft Dependencies
- **0 GPL / LGPL / AGPL / MPL packages** are compiled into `./cmd/worldline` or any test binary across Linux, macOS, and Windows.
- **`github.com/hashicorp/golang-lru/v2 v2.0.7` (`MPL-2.0`) False Positive Note:** Appears in `go.sum` / `go list -m all` exclusively as an **uncompiled** transitive requirement of `modernc.org/libc`. Verified by both `go mod why -m github.com/hashicorp/golang-lru/v2` (`"(main module does not need module github.com/hashicorp/golang-lru/v2)"`) and `modernc.org/sqlite@v1.64.0/LICENSE-3RD-PARTY.md` §3. Automated SBOM tooling should target `go list -deps ./cmd/worldline` and document this exclusion in `THIRD_PARTY_NOTICES.md`.

### 1.2 Direct Dependencies (8)

| Module | Version | Verified License | Copyright Holder | Compiled into `./cmd/worldline`? | Commercial Obligations |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `github.com/charmbracelet/bubbles` | `v1.0.1` | MIT | Charmbracelet, Inc (2020–2025) | Yes | Retain copyright + MIT text |
| `github.com/charmbracelet/bubbletea` | `v1.3.11` | MIT | Charmbracelet, Inc (2020–2025) | Yes | Retain copyright + MIT text |
| `github.com/charmbracelet/lipgloss` | `v1.1.1` | MIT | Charmbracelet, Inc (2021–2023) | Yes | Retain copyright + MIT text |
| `github.com/charmbracelet/x/ansi` | `v0.12.0` | MIT | Charmbracelet, Inc. (2023) | Yes | Retain copyright + MIT text |
| `github.com/muesli/termenv` | `v0.16.0` | MIT | Christian Muehlhaeuser (2019) | Yes | Retain copyright + MIT text |
| `golang.org/x/image` | `v0.48.0` | BSD-3-Clause (+ Go `PATENTS`) | The Go Authors (2009) | **No** (`tools/tuishot` only) | Dev/CI only; retain if shipping `tuishot` |
| `gopkg.in/yaml.v3` | `v3.0.1` | **MIT + Apache-2.0** (dual-portion: libyaml Go port MIT; remainder Apache-2.0) | Kirill Simonov (2006–2011) + Canonical Ltd (2011–2019) | Yes | **Mandatory Apache-2.0 §4(a) & §4(d):** Ship Apache-2.0 text, MIT text, and reproduce `gopkg.in/yaml.v3@v3.0.1/NOTICE` (`Copyright 2011-2016 Canonical Ltd.`) |
| `modernc.org/sqlite` | `v1.64.0` | **BSD-3-Clause** + **SQLite Public Domain** (`LICENSE-SQLITE`) + `sqlite-vec` MIT (unimported) | The Sqlite Authors (2017) | Yes | Retain BSD-3 text + disclaimer + SQLite PD note + inherited `LICENSE-3RD-PARTY.md` notices |

### 1.3 Indirect Dependencies (24)

| Module | Version | Verified License | Copyright Holder | Compiled into `./cmd/worldline`? | Notes |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | MIT | Ayman Bagabas (2022) | Yes | — |
| `github.com/charmbracelet/colorprofile` | `v0.4.1` | MIT | Charmbracelet, Inc (2020–2024) | Yes | — |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.15` | MIT | Charmbracelet, Inc. (2023) | Yes | — |
| `github.com/charmbracelet/x/term` | `v0.2.2` | MIT | Charmbracelet, Inc. (2023) | Yes | — |
| `github.com/clipperhouse/displaywidth` | `v0.11.0` | MIT | Matt Sherman (2025) | Yes | — |
| `github.com/clipperhouse/uax29/v2` | `v2.7.0` | MIT | Matt Sherman (2020) | Yes | — |
| `github.com/dustin/go-humanize` | `v1.1.0` | MIT | Dustin Sallings (2005–2008) | Yes | — |
| `github.com/erikgeiser/coninput` | `v0.0.0-20211004153227-1c3628e74d0f` | MIT | Erik G. (2021) | Windows only (via `bubbletea`) | Include in `THIRD_PARTY_NOTICES.md` |
| `github.com/google/uuid` | `v1.6.0` | BSD-3-Clause | Google Inc. (2009, 2014) | Yes | Non-endorsement clause applies |
| `github.com/lucasb-eyer/go-colorful` | `v1.4.1` | MIT | Lucas Beyer (2013) | Yes | — |
| `github.com/mattn/go-isatty` | `v0.0.24` | MIT | Yasuhiro Matsumoto | Yes | — |
| `github.com/mattn/go-localereader` | `v0.0.1` | MIT *(declared in `README.md:17-23`; no standalone `LICENSE` file in `v0.0.1` tag)* | Yasuhiro Matsumoto | Windows only (via `bubbletea`) | Include full MIT text + author notice in `THIRD_PARTY_NOTICES.md` |
| `github.com/mattn/go-runewidth` | `v0.0.27` | MIT | Yasuhiro Matsumoto (2016) | Yes | — |
| `github.com/muesli/ansi` | `v0.0.0-20230316100256-276c6243b2f6` | MIT | Christian Muehlhaeuser (2021) | Yes | — |
| `github.com/muesli/cancelreader` | `v0.2.2` | MIT | Erik Geiser & Christian Muehlhaeuser (2022) | Yes | — |
| `github.com/ncruces/go-strftime` | `v1.1.0` | MIT | Nuno Cruces (2022) | Platform-dependent (`modernc.org/libc`) | Include in `THIRD_PARTY_NOTICES.md` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | BSD-3-Clause | The Go Authors (2012) | Yes | — |
| `github.com/rivo/uniseg` | `v0.4.7` | MIT | Oliver Kuederle (2019) | Yes | — |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | MIT | Anmol Sethi (2016) | Yes | — |
| `golang.org/x/sys` | `v0.50.0` | BSD-3-Clause (+ Go `PATENTS`) | The Go Authors (2009) | Yes | — |
| `golang.org/x/text` | `v0.44.0` | BSD-3-Clause (+ Go `PATENTS`) | The Go Authors (2009) | Windows (`go-localereader`) & `tools/tuishot` | Include in `THIRD_PARTY_NOTICES.md` |
| `modernc.org/libc` | `v1.80.1` | BSD-3-Clause + `LICENSE-3RD-PARTY.md` | The Libc Authors (2017) | Yes | Must include inherited notices: musl libc (MIT, Rich Felker et al. + TRE/Bionic BSD-2/3), Go (BSD-3), `go-netdb` (MIT, Dominik Honnef), NixOS/nixpkgs (MIT, Eelco Dolstra) |
| `modernc.org/mathutil` | `v1.7.1` | BSD-3-Clause | The mathutil Authors + The mersenne Authors (2014) | Yes | — |
| `modernc.org/memory` | `v1.12.1` | BSD-3-Clause | The Memory Authors + The Go Authors + Evan Shaw (`LICENSE-MMAP-GO`) | Yes | Include Evan Shaw BSD-3 notice |

---

## 2. Empirical Datasets Audit & Clean-Room Replacements

`packs/embed.go:7-8` embeds only YAML packs (`core/*.yaml`, `modern-2026/*.yaml`, `locale/*.yaml`). `worlddata.sqlite` is not committed or embedded; `./cmd/worldline` ships compiled Go lookup tables (`internal/storage/fullearth*.go`, `internal/domain/modern/*.go`, `internal/statsdb/*.go`) alongside `storage.DefaultAttributions()` (`internal/storage/fullearth.go:27-200`).

While bare statutory facts and original simulation curves (`fullearth_v3.go:197-249, 773-818`, `fullearth.go:320-325`) are not copyrightable facts, EU *sui generis* database protections (Directive 96/9/EC Art. 7), copyrightable subjective composite indices, portal Terms of Use, and explicit `DefaultAttributions()` claims create legal exposure for any NC/SA/proprietary dataset referenced.

### 2.1 Complete Audit of All 24 `DefaultAttributions()` (`internal/storage/fullearth.go:27-200`)

| `source_id` (`fullearth.go` lines) | Repo-Claimed License | Verified Upstream License | Embedded Data Locations | Verdict |
| :--- | :--- | :--- | :--- | :--- |
| `ilga_world` (`142-147`) | `CC BY-NC 4.0 / Research Attribution` | **CC BY-NC 4.0** (No commercial use) | `identity_family_law.go:144-344` | **BLOCKER (NC)** |
| `equaldex` (`135-140`) | `CC BY 4.0` *(mislabeled)* | **Proprietary / Non-Commercial ToS & API** | Cited for `identity_family_law.go:144-344`, `DATA_SOURCES.md:19` | **BLOCKER (NC + Mislabeled)** |
| `williams_gai` (`184-189`) | `Academic Research Attribution` | **All Rights Reserved (UCLA Regents)**; restricted underlying survey terms | `SocialAcceptanceBand` (`1..5`) in `identity_family_law.go:77,144-344` (`GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md:315-344`) | **BLOCKER (Proprietary Index)** |
| `pew_grl` (`163-168`) | `Pew Open Research Data Attribution` | **Pew Terms of Use** (no commercial resale / full dataset redistribution) | `religion.go:260-600+`; **enforced** in `packs/packcheck_sync.go:418,427` | **BLOCKER (No Redistribution)** |
| `wvs_wave7` (`191-196`) | `WVS Open Scientific Use` | **Non-Commercial Scientific Use Only; No Redistribution** (WVSA) | `religion.go:151-302`; **enforced** in `packs/packcheck_sync.go:420,427` | **BLOCKER (NC + No Redistribution)** |
| `who_gisah` (`177-182`) | `CC BY 4.0` *(mislabeled)* | **CC BY-NC-SA 3.0 IGO** (WHO GISAH / Global Status Reports) | `TobaccoPrev` & `AUDPrev` in `health_country.go:29-229`, `fullearth_v3.go:702-758`; **enforced** in `packs/packcheck_sync.go:422,427` | **BLOCKER (NC-SA + Mislabeled)** |
| `who_gho` (`114-119`) | `CC BY 4.0` *(incomplete)* | **CC BY 4.0 + Binding WHO Terms** ("public health purposes" only; bans commercial promotion/resale) | `HealthRegime`/`OOPShare`/`IllnessRiskMult` (`health_country.go:29-229`), Gompertz curve (`fullearth_v3.go:789-818`), parser `parsers_v04.go:66` | **HIGH RISK (Purpose Ban)** |
| `unesco_uis` (`86-91`) | `CC BY 4.0` *(mislabeled)* | **CC BY-SA 4.0** (ShareAlike copyleft) | 8 curated overrides (`fullearth_v3.go:275-292`) + formulas (`251-304`), parser `parsers_v04.go:29` | **BLOCKER FOR CLOSED-SOURCE (SA)** |
| `unodc` (`93-98`) | `UN Open Access Terms` *(inaccurate)* | **UN Terms of Use** (personal, non-commercial; no redistribution/derivatives without permission) | 84-country `curatedHomicidePer100K` (`fullearth_v3.go:90-105`), parser `parsers_v3.go:85` | **HIGH RISK (NC ToS)** |
| `bis_opendata` (`30-35`) | `BIS Open Data Terms` | **BIS Terms** (allowed only with **no additional charge to users** + attribution + no endorsement + translation disclaimer) | `tools/ingest/parsers.go:52`, baseline rates (`fullearth.go:493-695`) | **MODERATE RISK (Conditional)** |
| `worldbank_v2` (`121-126`) | `CC BY 4.0` | **World Bank CC BY 4.0** *(excludes third-party owned indicators)* + **UN WPP 2024: CC BY 3.0 IGO** | Core macro/population baselines (`fullearth.go:493-695`), `geography.yaml`, parser `parsers.go:18` | **SAFE (Attribution Required)** — split `un_wpp_2024` separately; audit WDI third-party flags |
| `wb_wgi_findex` (`107-112`) | `CC BY 4.0` | **CC BY 4.0** (World Bank) | `AccountOwnershipRate` (`fullearth_v3.go:216-219`), `RuleOfLaw` (`governance.go:34-102,205`) | **SAFE (Attribution Required)** |
| `ilostat` (`58-63`) | `CC BY 4.0` | **CC BY 4.0** (ILO Open Access Policy, **on/after May 3, 2023**) | `curatedInformalEmp` (`fullearth_v3.go:107-117`), `applyLabourBaselinesV3` (`306-337`), parsers | **SAFE (Attribution Required)** — verify post-May 2023 extracts |
| `ilo_wspr` (`149-154`) | `CC BY 4.0` | **CC BY 4.0** (2024–26 edition post-May 2023) | `welfare.go:105-200` | **SAFE (Attribution Required)** |
| `oecd_sdmx` (`65-70`), `oecd_tax_pensions` (`156-161`) | `CC BY 4.0` | **CC BY 4.0** (OECD Open Access Policy, **effective July 1, 2024**) | `deriveLayoffEPLMult` (`fullearth_v3.go:664-682`), `pension.go:41-77`, `welfare.go`, `tuition_tiers.go` | **SAFE (Attribution Required)** — verify post-July 2024 editions |
| `ti_cpi` (`79-84`) | `CC BY 4.0` | **CC BY 4.0** (CPI dataset; note general TI site is CC BY-ND 4.0) | `curatedGovernanceByISO` (`governance.go:34-102`), parser `parsers_v3.go:112` | **SAFE (Exact Attribution Format)** |
| `geonames` (`51-56`) | `CC BY 4.0 / Public Domain` | **GeoNames: CC BY 4.0**; **Natural Earth: Public Domain** | 1,116 cities (`fullearth.go:493-561`, `fullearth_cities_ext.go`), parser `parsers.go:190` | **SAFE (Attribution + Non-Restriction Carve-Out)** |
| `owid_maddison` (`72-77`) | `CC BY 4.0` | **OWID original work: CC BY 4.0** (third-party retains upstream license); **Maddison Project: CC BY 4.0** | `fullearth.go:320-325` emits synthetic scaled points (`gdpPC*0.09/0.22/0.58`); parser `parsers.go:114` | **SAFE (Attribution Required)** |
| `wri_aqueduct` (`128-133`) | `CC BY 4.0` | **CC BY 4.0** (WRI Aqueduct 3.0/4.0) | Flood heuristics (`fullearth_v3.go:572-585`), parser `parsers_v3.go:124` | **SAFE (Attribution + Date)** |
| `gdacs` (`44-49`) | `CC BY 4.0` | **CC BY 4.0** (EC JRC / UN-OCHA reuse policy) | Referenced only (`DATA_SOURCES.md:15`); no raw dump embedded | **SAFE (Attribution Required)** |
| `bls_oews` (`37-42`) | `Public Domain` | **Public Domain** (17 U.S.C. § 105) | `careers.yaml`, parser `parsers_v04.go:153` | **SAFE** |
| `usgs_noaa` (`100-105`) | `Public Domain` | **Public Domain** (U.S. Gov Works) | City hazard heuristics (`fullearth_v3.go:500-620`), parsers `parsers_v04.go:222,346`, `parsers_v3.go:137` | **SAFE** |
| `ssa_ssptw` (`170-175`) | `Public Domain` | **Public Domain** (U.S. Gov Work) | `pension.go:41-150` | **SAFE** |

### 2.2 Additional Datasets Embedded or Cited Outside `DefaultAttributions()`

| Dataset / Source | Exact Locations | Verified Upstream License | Embedded Data Form | Verdict |
| :--- | :--- | :--- | :--- | :--- |
| **V-Dem (`v2x_regime`)** | `internal/domain/modern/civic.go:12,58,76-276,278,288,438`; `PROBABILITY_CALIBRATION.md:67`; `WORLDDATA_V3_ETL_SPEC.md:56,244` | **CC BY-SA 4.0** (ShareAlike) | 186-country `civicProfileByISO` map commented `"V-Dem calibrated country civic regime archetypes"` | **BLOCKER FOR CLOSED-SOURCE (SA)** |
| **EF EPI (English Proficiency Index)** | `internal/domain/modern/languages_v140.go:10,110,121-350`; `WORLDDATA_V3_ETL_SPEC.md:56` | **Proprietary Copyright** (EF Education First — commercial use prohibited) | 186-country `EnglishTier` commented `"EF EPI 2024 + official status"` | **BLOCKER (Proprietary)** |
| **WORLD Policy Analysis Center** | `internal/domain/modern/health_country.go:11,29-229`; `WORLDDATA_V3_ETL_SPEC.md:56` | **Strictly Non-Commercial** | 186-country `PaidSickTier` (`comprehensive`/`moderate`/`minimal`) | **BLOCKER (NC)** |
| **ICPR World Prison Brief (WPB)** | `internal/domain/modern/governance.go:104-161`; `WORLDDATA_V3_ETL_SPEC.md:56` | **Non-Commercial** | 186-country `sentencingTierByISO` 3-tier game classification | **HIGH RISK (NC)** |
| **Human Dignity Trust (HDT) & ILGA-Europe** | `GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md:570,574`; `WORLDDATA_V3_ETL_SPEC.md:56` | **HDT:** All Rights Reserved; **ILGA-Europe:** Unverified in repo — requires primary license check | Cited as verification sources for `identity_family_law.go:144-344` | **HIGH RISK (Proprietary / Unverified)** |
| **EM-DAT (CRED)** | **Banned** in `WORLDDATA_V3_ETL_SPEC.md:243` & `packcheck_sync.go:414`; still cited in `PROBABILITY_CALIBRATION.md:128,273,319,369,370,377` | **Strictly Non-Commercial** | Not embedded (`fullearth_v3.go:500-643` uses synthetic heuristics) | **Clean in Code; Clean Docs** |
| **Swiss Re *sigma*** | **Banned** in `WORLDDATA_V3_ETL_SPEC.md:245` & `packcheck_sync.go:414`; still cited in `PROBABILITY_CALIBRATION.md:371,378` | **Proprietary Commercial Copyright** | Not embedded (`InsurancePenetration` is formula; `disasters.go` uses 4 gameplay constants) | **Clean in Code; Clean Docs** |
| **IMF World Economic Outlook (WEO)** | `PROBABILITY_CALIBRATION.md:65` | **Proprietary Copyright (IMF)** | Literature reference only (no tabular extraction) | **Low Risk — Swap Doc Citation** |
| **World Bank WBL** | `internal/domain/modern/relationships_v121.go:150-306` | **CC BY 4.0** | 186-country `maritalLawByISO3` | **SAFE (Add to Notices)** |
| **IPU Parline** | `WORLDDATA_V3_ETL_SPEC.md:56,244`; `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md:501` | **CC BY** | Parliamentary/election reference | **SAFE (Attribution Required)** |
| **CIA World Factbook** | `internal/statsdb/heritage.go`, `languages_v140.go`, `conscription_v143.go` | **Public Domain** (U.S. Gov Work) | Rounded factual country demographics / official languages / conscription | **SAFE** |
| **Unicode CLDR** vs **Ethnologue** | `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md:499` | **CLDR: Unicode-3.0**; **Ethnologue (SIL): Strictly Proprietary** | `languages_v140.go` | **Remove Ethnologue Citation**; keep CLDR + CIA Factbook |
| **WID.world** | `WORLDDATA_V3_ETL_SPEC.md:50` | **WID.world DB: CC BY 4.0** (Note: *World Inequality Reports* are `CC BY-NC-SA 4.0`) | `WealthParetoAlpha` formula (`fullearth_v3.go:207`) + Core-6 constants (`384-429`) | **SAFE if DB-only (`CC BY 4.0`)** |
| **Eurostat / EC Reuse (2011/833/EU)** & **U.S. Gov PD** (`BLS`, `Census`, `IRS`, `BJS`, `FBI`, `NCES`, `CDC`, `FRED`, `SEC`, `USDA`) | `PROBABILITY_CALIBRATION.md`, `internal/domain/modern/*` | **CC BY 4.0** / **Public Domain** | Calibration priors & statutory benchmarks | **SAFE** |
| **National Statistical Offices (20+ censuses)** & **Private Literature Constants** (`CBRE`, `NCREIF`, `AirDNA`, `The Knot`, `Genworth`, `Henley`, `PwC`, `EY`, etc.) | `internal/statsdb/heritage.go`; `PROBABILITY_CALIBRATION.md:52,55,331-399`; `housing_credit.go:146,167` | Mixed open gov (`ONS OGL v3.0`, `ABS CC BY 4.0`, `Destatis dl-de/by-2-0`, `StatCan`, `INSEE`) / Non-tabular game constants | Rounded census shares + small game-balance constants (no raw DB extracts) | **Low Risk**; add NSOs to notices, anchor tax/passport rules to primary statutes, remove `"ACOG"` UI string (`queries_actions.go:1604`) |

### 2.3 Clean-Room Commercial Replacement Plan (10 Blocked/Restricted Datasets)

| Blocked / Restricted Source | Exact Remediation Locations | Commercially-Safe Replacement Source(s) |
| :--- | :--- | :--- |
| **`ilga_world`** + **`equaldex`** + **`HDT`** | `fullearth.go:135-147`; `identity_family_law.go:144-344`; `DATA_SOURCES.md:19` | **Primary National Statutes:** National family/civil/penal codes & civil-registry acts (uncopyrightable public law), verified against official legislative gazettes, EUR-Lex, and UN OHCHR public UPR records. |
| **`williams_gai`** | `fullearth.go:184-189`; `identity_family_law.go:77,144-344` | **Clean-Room Worldline Index:** Replace `SocialAcceptanceBand` (`1..5`) with a deterministic index derived strictly from statutory legal recognition + World Bank WGI (`CC BY 4.0`) + urbanization/education tiers. |
| **`pew_grl`** + **`wvs_wave7`** | `fullearth.go:163-168,191-196`; `packs/packcheck_sync.go:411-428`; `packs/packcheck_sync_test.go:180`; `religion.go:151-600+` | **1) Affiliations:** **CIA World Factbook** (PD) + **UNdata / UN Demographic Yearbook** + official national censuses.<br>**2) Observance/Switching (`R1`–`R7`):** Original Worldline gameplay archetypes (or **Eurostat/ESS** `CC BY` for Europe), stripping `pew_grl`/`wvs_wave7` attributions and `packcheck_sync.go` enforcement. |
| **`who_gisah`** + **`who_gho` / `GHED`** | `fullearth.go:114-119,177-182`; `packs/packcheck_sync.go:422-427`; `health_country.go:29-229`; `fullearth_v3.go:702-758`; `parsers_v04.go:66` | **UN DESA WPP 2024** (`CC BY 3.0 IGO` life tables/LE), **OECD Health Statistics** (`CC BY 4.0`), **Eurostat** (`hlth_*`, `CC BY 4.0`), **U.S. CDC/NHIS/CMS** (PD), **World Bank WDI** (excluding WHO-restricted third-party series), and statutory national health-system models. |
| **`unesco_uis`** | `fullearth.go:86-91`; `fullearth_v3.go:251-304`; `parsers_v04.go:29` | **OECD Education at a Glance** (`CC BY 4.0`), **Eurostat** (`edat_*`, `CC BY 4.0`), **U.S. NCES** (PD), **CIA World Factbook** (PD), and Worldline GDP/regional curves (`fullearth_v3.go:251-274`). *(Or isolate in an external CC BY-SA 4.0 data pack.)* |
| **`v_dem` (`v2x_regime`)** | `internal/domain/modern/civic.go:12,58,76-276,278,288,438`; `PROBABILITY_CALIBRATION.md:67` | Re-derive the 5 constitutional civic tracks strictly from **IPU Parline** (`CC BY`), **CIA World Factbook** (PD), **World Bank WGI** (`CC BY 4.0`), and national constitutions; strip V-Dem comments/citations. |
| **`ef_epi`** | `internal/domain/modern/languages_v140.go:10,110,121-350` | Official/working-language status (**CIA World Factbook** PD + **Unicode CLDR** Unicode-3.0) + **Eurostat** (`edat_aes_l21`, `CC BY 4.0`) + **OECD** (`CC BY 4.0`) + regional tiers; strip EF EPI & Ethnologue references. |
| **`world_policy_center`** | `internal/domain/modern/health_country.go:11,29-229` | Re-derive `PaidSickTier` from **U.S. SSA SSPTW** (PD), **ILO WSPR/ILOSTAT** (`CC BY 4.0`), and **OECD** (`CC BY 4.0`). |
| **`icpr_wpb`** + **`unodc`** | `internal/domain/modern/governance.go:104-161`; `fullearth.go:93-98`; `fullearth_v3.go:89-105`; `tools/ingest/main.go:34`; `parsers_v3.go:85` | Re-derive `sentencingTierByISO` and `curatedHomicidePer100K` from **Eurostat** (`crim_off_cat`, `crim_pris_cap`, `CC BY 4.0`), **FBI UCR / U.S. BJS** (PD), **OECD** (`CC BY 4.0`), national statistical agencies, and regional calibration priors. |
| **`bis_opendata`** | `fullearth.go:30-35`; `tools/ingest/parsers.go:52` | Replace with **FRED** (PD), **ECB Data Portal** (free reuse), **OECD SDMX** (`CC BY 4.0`), and primary central-bank policy announcements for zero paid-app ambiguity. |

Additionally clean `docs/engineering/PROBABILITY_CALIBRATION.md` (`lines 65, 128, 273, 319, 369-378`) to replace remaining **EM-DAT**, **Swiss Re *sigma***, and **IMF WEO** citations with **NOAA IBTrACS** (PD), **USGS** (PD), **WRI Aqueduct** (`CC BY 4.0`), **GDACS** (`CC BY 4.0`), **OECD Insurance Statistics** (`CC BY 4.0`), and **World Bank WDI** (`CC BY 4.0`). Gate legacy `tools/ingest` parsers (`ParseWHOGHOJSON`, `ParseUNESCOUISJSON`, `ParseUNODCHomicideCSV`) behind an explicit `--non-commercial-research` flag or remove them.

---

## 3. Fonts, Trademarks & Root Legal Packaging

### 3.1 Font Assets
- **0 font binaries** (`*.ttf`, `*.otf`, `*.woff`, `*.woff2`) exist anywhere in the repository.
- `tools/tuishot/png_render.go:29-48` loads system-installed `DejaVuSansMono` / `LiberationMono` (fallback: `golang.org/x/image/font/basicfont.Face7x13`) solely for CI PNG screenshot generation; neither `tools/tuishot` nor `golang.org/x/image` is imported by `./cmd/worldline`.

### 3.2 Trademark & Certification Mark Cleanups
1. **3 Same-Country / Same-Sector MNC Collisions (`packs/modern-2026/mncs.yaml` + `packs/modern-2026/locale/{en,ru}.yaml:4764-4827`):**
   - `mnc:solaris_fintech` (`mncs.yaml:44`, `en.yaml:4779`: `"Solaris CrossPay AG"`, `DEU` / `finance`) -> collides with **Solaris SE** (Berlin). Rename (e.g., `mnc:helion_fintech` / `"Helion CrossPay AG"`).
   - `mnc:helix_biopharma` (`mncs.yaml:98`, `en.yaml:4797`: `"Helix BioPharma AG"`, `CHE` / `healthcare`) -> collides with **Helix BioPharma Corp.** Rename (e.g., `mnc:alpen_biopharma` / `"Alpen BioPharma AG"`).
   - `mnc:helvetia_trust` (`mncs.yaml:32`, `en.yaml:4775`: `"Helvetia Meridian Bank"`, `CHE` / `finance`) -> collides with **Helvetia Holding AG** (`CHE`). Rename (e.g., `mnc:limmat_trust` / `"Limmat Meridian Bank"`).
   - *Secondary watchlist (adjacent sectors):* `Vanguard AeroSystems` (`mncs.yaml:146`), `Veritas Botanical Foods` (`mncs.yaml:92`), `Apex Global Partners LLP` (`mncs.yaml:122`).
2. **Private Certification & Professional Organization Marks:**
   - `cfa_charter` (`items.yaml:1146`, `en.yaml:1150`: `"CFA Investment Charter"`, `ru.yaml:1150`: `"Сертификат CFA (Инвестиции)"`) -> rename display strings to `"Chartered Investment Analyst"` / `"Инвестиционный аналитик (Сертификат)"`.
   - `pmp_cert` (`items.yaml:1192`, `en.yaml:2545`: `"Project Management Cert (PMP)"`, `ru.yaml:2547`: `"Сертификат PMP (Управление)"`) -> rename display strings to `"Project Management Certification"` / `"Сертификат управления проектами"`.
   - `"ACOG"` (`internal/sim/queries_actions.go:1604`: `"Ages 18-58 · ACOG monthly odds · unlocks 9m pregnancy"`) -> replace with `"Age-calibrated monthly odds"` / `"Возрастные ежемесячные шансы"`.

### 3.3 Root & Release Legal Artifacts Checklist

1. **Root `LICENSE` Decision (User Alignment Required):**
   - **Option A — Proprietary Commercial + EULA:** Keep source private or distribute binaries strictly under a commercial `LICENSE`/`EULA.txt`; cleanest Steam/itch.io revenue protection (requires removing `unesco_uis` / `v_dem` CC BY-SA & all NC datasets).
   - **Option B — Dual License (`AGPL-3.0-only` + Commercial):** Public source under `AGPL-3.0-only` + paid Commercial License for proprietary forks/OEMs/B2B embedding (requires external contributor CLA).
   - **Option C — Source-Available (`BSL 1.1` or `PolyForm Noncommercial 1.0.0`):** Public source for community auditing/modding; commercial redistribution restricted without paid license (`BSL 1.1` converts to permissive open source after 3–4 years; still requires stripping upstream NC datasets if selling binaries commercially).
2. **Root `NOTICE` (Apache-2.0 §4(d)):**
   - Worldline copyright notice + verbatim `gopkg.in/yaml.v3@v3.0.1/NOTICE` (`Copyright 2011-2016 Canonical Ltd.`) + pointer to `THIRD_PARTY_NOTICES.md`.
3. **Root `THIRD_PARTY_NOTICES.md`:**
   - **Part 1 (Go Software):** Full licenses & copyright holders for all compiled Go dependencies (`charmbracelet/*`, `gopkg.in/yaml.v3` MIT + Apache-2.0, `modernc.org/sqlite`/`libc`/`mathutil`/`memory` + inherited `LICENSE-3RD-PARTY.md` notices, `golang.org/x/{sys,text}`, `google/uuid`, `mattn/*`, `muesli/*`, `clipperhouse/*`, `rivo/uniseg`, etc.) plus explicit exclusion note for uncompiled `hashicorp/golang-lru/v2` (`MPL-2.0`).
   - **Part 2 (Open Data):** Full attributions, license links, modification statements, and no-endorsement disclaimers for retained commercially-safe CC BY 4.0 / CC BY 3.0 IGO / PD sources (`World Bank`, `UN DESA WPP 2024`, `ILOSTAT`/`ILO WSPR`, `OECD`, `Eurostat`, `IPU Parline`, `TI CPI`, `GeoNames`, `WRI Aqueduct`, `GDACS`, `OWID`/`Maddison`, `WID.world`, `CIA World Factbook`, `BLS`, `USGS`, `NOAA`, `SSA SSPTW`).
   - **Part 3 (CC BY 4.0 §2(a)(5)(B) Non-Restriction Carve-Out):** Explicit clause stating that Worldline's commercial software license/EULA does not impose legal or technological restrictions on underlying CC BY 4.0 / CC BY 3.0 IGO open-data subsets.
4. **Release Packaging & CLI (`cmd/worldline/main.go`, `.github/workflows/release.yml:86,111,139`):**
   - Bundle `LICENSE`, `NOTICE`, and `THIRD_PARTY_NOTICES.md` into every Linux, macOS, and Windows release archive.
   - Add `--licenses` / `--notices` CLI flag backed by `//go:embed` of `NOTICE` and `THIRD_PARTY_NOTICES.md` so standalone binary users can inspect all attributions cleanly offline.

---

## 4. Verification Contract

- **Automated Commercial License Allowlist Guard (`packs/packcheck_sync.go`):** Replace lines `408-428` (`hasPew`/`hasWVS`/`hasWHO`) with a strict allowlist check requiring every `DefaultAttributions()` entry to carry an approved commercial license (`Public Domain`, `CC0`, `CC BY 3.0 IGO`, `CC BY 4.0`, `CC BY`) and rejecting any attribution/reference containing banned tokens (`nc`, `non-commercial`, `by-sa`, `by-nd`, `emdat`, `swiss`, `ilga`, `equaldex`, `wvs`, `pew`, `williams`, `who_gisah`, `who_gho`, `ef_epi`, `world_prison`, `world_policy`).
- **Update Impacted Tests:** Update attribution assertions in `packs/packcheck_sync_test.go:180`, `internal/storage/worlddata_test.go:128`, and `tools/ingest/ingest_test.go:119`.
- **Save Compatibility for Renamed Trademarks:** Preserve save-load compatibility (alias or clean fallback) if existing saves reference renamed MNC IDs (`solaris_fintech`, `helix_biopharma`, `helvetia_trust`).
- **Release & CLI Smoke Gates:** Assert `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.md` presence in packaged `dist/` archives in `release.yml`, verify `./bin/worldline --licenses` exits `0` with non-empty Canonical/Charmbracelet/SQLite/CC-BY notices, and run `make calibrate-ci` + `make balance-strict` after clean-room data re-anchoring.
