# Commercial Open-Data Integration, Non-Commercial Replacement & Offline Ingest Guide

**Document ID:** `28_commercial_datasets_integration_and_replacement_guide.md`  
**Machine-Readable Manifest:** [`datasets_manifest.yaml`](datasets_manifest.yaml) (`46` commercially cleared `GREEN` / `GREEN-ATTR` datasets + `RED`/`YELLOW` replacement & filter rules)  
**Scope:** Strictly analytical, release-agnostic operational guide audited against `/home/dolf/Projects/dolfbarr/worldline` (`tools/ingest/*.go`, `packs/packcheck_world_tables.go`, `internal/storage/worlddata_v3.go`, `packs/modern-2026/world_earth.yaml`, `docs/engineering/DATA_SOURCES.md`, `THIRD_PARTY_NOTICES.md`, `internal/domain/modern/civic.go`, `docs/engineering/PROBABILITY_CALIBRATION.md`).

---

## 1. Immediate Repository Compliance & Hygiene Audit (Live-Verified)

Before ingesting any new dataset, six concrete compliance and pipeline defects exist in the current repository:

| # | Exact File & Line | Verified Defect / Risk | Required Remediation |
| :-: | :--- | :--- | :--- |
| **1** | `THIRD_PARTY_NOTICES.md:77`, `internal/domain/modern/civic.go:12`, `docs/engineering/PROBABILITY_CALIBRATION.md:67` | Stale **`IPU Parline`** (`RED`, `CC BY-NC-SA 4.0`) references survive even though `packs/modern-2026/world_earth.yaml:40711-40716` already swapped it out for `wikidata_constitutional` (`CC0`). | Replace all 3 references with `Wikidata Constitutional Open Data (CC0) / CIA World Factbook (Public Domain) / World Bank WGI (CC BY 4.0)`. |
| **2** | `docs/engineering/DATA_SOURCES.md:10-11`; `packs/modern-2026/world_earth.yaml:40731-40735,40761-40765,40786-40790` | Three **`YELLOW`** multi-provider attributions carry overly broad licenses without upstream filters: `us_fred` (blanket `Public Domain` despite copyrighted third-party series like S&P/Case-Shiller), `owid_maddison` (OWID pass-through risks `RED` upstream tables like IHME GBD/EM-DAT/WVS), and `wid_world` (*World Inequality Report* PDFs are `CC BY-NC-SA`). | Scope `us_fred` strictly to federal-origin series (`notes` without `"Copyright"`); replace `owid_maddison` with direct `ggdc_maddison` (`CC BY 4.0`); restrict `wid_world` strictly to raw `wid.world/data/` open CSVs or migrate fully to `wb_pip` + `oecd_edu_ineq` + `eurostat`. |
| **3** | `packs/packcheck_world_tables.go:19-25` | `approvedCommercialLicenses` permits only `"Public Domain"`, `"CC0"`, `"CC BY 3.0 IGO"`, `"CC BY 4.0"`, `"CC BY"`. It **rejects** `"OGL v3.0"` (UK ONS), `"CC0 1.0"` (M-Lab / Wikidata), and `"Unicode-3.0"` (Unicode CLDR). | Add `"OGL v3.0": true`, `"CC0 1.0": true`, and `"Unicode-3.0": true` to `approvedCommercialLicenses`. |
| **4** | `packs/packcheck_world_tables.go:57-83` | `findBannedAttributionToken` omits **15 high-risk `RED` tokens**: `ipu`, `parline`, `imf`, `ihme`, `gbd`, `dhs`, `mics`, `acled`, `gsdb`, `jst`, `wiid`, `faolex`, `bankofengland`, `hmd_input`, `hfd_input`. | Add all 15 tokens to `findBannedAttributionToken` (using exact alphanumeric word-boundary matching for short 3-letter tokens `ipu`, `imf`, `gbd`, `dhs`, `jst` so words like `"simplified"` or `"manipulate"` never false-positive). |
| **5** | `tools/ingest/yaml_emit.go:78-85` vs `packs/v2110_yaml_limit_test.go:10-39` | Passing `--emit-yaml packs/modern-2026` writes a monolithic **`names.yaml` (~760 KiB)** that violates the `<= 512 KiB` YAML size limit and duplicates the 7 existing `names_*.yaml` shards (`<= 300 KiB` each). | Always emit to a temporary staging directory (`data_cache/staged_yaml/`) and copy **only** `world_earth.yaml` (never `names.yaml`) until `yaml_emit.go` supports sharded emission. |
| **6** | `tools/ingest/main.go:33,43,81-86,266-268,296,373-381` | Three operational landmines: (a) deprecated `--usgs-quakes` writes non-zero `countries.seismic_hazard`, failing `packcheck_world_tables.go:416-418`; (b) `--apply-v220-empirical` executes **last** and overwrites `--un-wpp-qx`, `--un-wpp-asfr`, and `--owid-csv`; (c) passing *any* override flag sets `hasOverrides = true`, silently skipping `--strict-sync` (`packs.Check`). | Never use `--usgs-quakes` (use `--usgs-catalog`); never combine `--apply-v220-empirical` with WPP/historical overrides; always run a second zero-override `tools/ingest --packs-dir packs --strict-sync --verify` + `make check` pass after promoting YAML. |

---

## 2. 1:1 Non-Commercial & Risky (`RED` / `YELLOW`) Source Replacement Matrix

Every non-commercial, legacy-blocked, or risky source currently referenced in `tools/ingest/`, `DATA_SOURCES.md`, `world_earth.yaml`, or research reports maps cleanly to verified **`GREEN`** / **`GREEN-ATTR`** commercial replacements:

| Blocked / Risky Source | Repo Reference | Verdict & Primary License Trap | 1:1 Commercial Clean-Room Replacement (`GREEN` / `GREEN-ATTR`) | Exact Verified Replacement Endpoint(s) | Mandatory Sub-Series / Filter Guardrail |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **BIS Policy Rates & Long Series** (`--bis-rates`) | `tools/ingest/main.go:25,64` | **`YELLOW`** — BIS Statistics Terms carry a no-surcharge clause; gated behind `--non-commercial-research`. | **OECD SDMX** (`CC BY 4.0`) + **U.S. Federal FRED** (`Public Domain`) + **Eurostat `prc_hpi_q` / `irt_cb_m`** (`CC BY 4.0`) + **U.S. FHFA HPI** (`Public Domain`) + **WB WDI `FR.INR.LEND`** (`CC BY 4.0`) | `https://sdmx.oecd.org/public/rest/data/OECD.SDD.TPS,DSD_RHPI_TARGET@DF_RHPI_TARGET/` · `https://api.stlouisfed.org/fred/series/observations` · `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/prc_hpi_q` · `https://www.fhfa.gov/data/hpi/datasets` | Reject any FRED series whose metadata `notes` contains `"Copyright"`; retire `--bis-rates`. |
| **UNESCO UIS** (`--unesco-primary/secondary/tertiary`) | `tools/ingest/main.go:28-30,64` | **`YELLOW`** — **`CC BY-SA 4.0`** ShareAlike copyleft contaminates bundled SQLite/YAML packs. | **World Bank EdStats / WDI** (`CC BY 4.0`) + **OECD Education at a Glance & PISA** (`CC BY 4.0`) + **Eurostat `edat_*`** (`CC BY 4.0`) + **U.S. NCES IPEDS** (`Public Domain`) | `https://api.worldbank.org/v2/country/all/indicator/SE.PRM.NENR?source=12&format=json` · `https://sdmx.oecd.org/public/rest/dataflow/OECD.EDU.IMEP` · `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/edat_lfse_03` · `https://nces.ed.gov/ipeds/use-the-data` | Exclude WB EdStats indicators carrying restrictive third-party attribution; zero `CC BY-SA` in core `worlddata.sqlite`. |
| **WHO Legacy GHO / Mortality DB / GHE / Mental Health Atlas / Air Quality** (`--who-le`) | `tools/ingest/main.go:31,64` | **`RED`** — Legacy WHO publications & portals default to **`CC BY-NC-SA 3.0 IGO`**. | **UN DESA WPP 2024** (`CC BY 3.0 IGO` life tables & $e_0$) + **WHO `data.who.int`** (`CC BY 4.0` machine-readable endpoints ONLY) + **WB WDI `SP.DYN.LE00.IN`** (`CC BY 4.0`) + **Eurostat `hlth_*`** (`CC BY 4.0`) + **U.S. CDC NCHS/WONDER** (`Public Domain`) | `https://population.un.org/wpp/assets/Excel%20Files/1_Indicator%20(Standard)/CSV_FILES/WPP2024_Demographic_Indicators_Medium.csv.gz` · `https://data.who.int` (`https://ghoapi.azureedge.net/api/` for `data.who.int`-backed indicators) · `https://api.worldbank.org/v2/country/all/indicator/SP.DYN.LE00.IN?format=json` | Pull **strictly** from `CC BY 4.0` `data.who.int` machine-readable endpoints (excluding third-party credited series); never ingest legacy `who.int/publications` XLSX/PDF bundles. |
| **UNODC `dataUNODC`** (`--unodc-homicide`) | `tools/ingest/main.go:35,64` | **`RED`** — UN Website TOU restricts `dataunodc.un.org` to personal/non-commercial use. | **Eurostat `crim_*`** (`CC BY 4.0`) + **U.S. BJS & FBI Crime Data Explorer** (`Public Domain`) + **WHO `data.who.int` Assault Mortality** (`CC BY 4.0`) + **UCDP** (`CC BY 4.0`, conflict violence) + **WB WGI `PV.EST`/`RL.EST`** (`CC BY 4.0`) | `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/crim_off_cat` · `https://cde.ucr.cjis.gov/` · `https://bjs.ojp.gov/` · `https://data.who.int` · `https://ucdp.uu.se/downloads/` | **CRITICAL WDI Caveat:** WB WDI `VC.IHR.PSRC.P5` originates from UNODC, and WB Dataset Terms disclaim ownership of third-party components. For strict clean-room hygiene, exclude UNODC-sourced WDI series from raw redistribution and calibrate global homicide from Eurostat `crim_*` + BJS/FBI + WHO `data.who.int` assault mortality + WGI covariates. |
| **FRED (Unfiltered)** | `DATA_SOURCES.md:10`; `world_earth.yaml:40765` | **`YELLOW`** — Hosts copyrighted third-party private series alongside `Public Domain` federal series. | **U.S. Federal-Only FRED Series** (`Public Domain`) + **Direct U.S. BLS / BEA / FHFA APIs** (`Public Domain`) | `https://api.stlouisfed.org/fred/series` (metadata gate) + `/fred/series/observations` · `https://api.bls.gov/publicAPI/v2/timeseries/data/` · `https://apps.bea.gov/api/data` | Query `/fred/series?series_id=...` first; **hard-reject** any series where `notes` contains `"Copyright"` (case-insensitive) or non-federal owners. |
| **Our World in Data (`OWID`)** | `DATA_SOURCES.md:11`; `tools/ingest/main.go:26`; `world_earth.yaml:40735` | **`YELLOW`** — Embeds `RED` upstream tables (IHME GBD, EM-DAT, WVS, Polity5) whose licenses pass through. | **Direct Upstream Publishers Only:** **GGDC Maddison Project 2023** (`CC BY 4.0`) + **Penn World Table 10.01** (`CC BY 4.0`) + **UN WPP 2024** (`CC BY 3.0 IGO`) + **WB WDI** (`CC BY 4.0`) | `https://www.rug.nl/ggdc/historicaldevelopment/maddison/releases/maddison-project-database-2023` (DOI `10.34894/INZBF2`) · `https://www.rug.nl/ggdc/productivity/pwt/pwt-releases/pwt1001` | Bypass OWID Grapher CSVs; fetch directly from GGDC, UN DESA, and World Bank. Rename `owid_maddison` to `ggdc_maddison`. |
| **WID.world (Unfiltered)** | `DATA_SOURCES.md:11`; `world_earth.yaml:40790` | **`YELLOW`** — *World Inequality Report* PDFs carry **`CC BY-NC-SA`**; only raw `wid.world/data/` CSVs are open. | **World Bank PIP** (`CC BY 4.0`) + **Eurostat EU-SILC `ilc_di*`** (`CC BY 4.0`) + **OECD Income/Wealth DB** (`CC BY 4.0`) + **U.S. Census ACS PUMS** (`Public Domain`) | `https://api.worldbank.org/pip/v1/pip?country=all&year=all&format=csv` · `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/ilc_di01` · `https://sdmx.oecd.org/public/rest/dataflow/OECD.WISE.INE` | Never copy *World Inequality Report* PDF text/tables; retire `wid_world` once WB PIP + OECD Wealth + Eurostat EU-SILC cover top-tail wealth (or restrict strictly to raw `wid.world/data/` CSVs). |
| **IPU Parline** | `civic.go:12`; `THIRD_PARTY_NOTICES.md:77`; `PROBABILITY_CALIBRATION.md:67` | **`RED`** — **`CC BY-NC-SA 4.0`**. | **Wikidata** (`CC0 1.0`) + **CIA World Factbook** (`Public Domain`) + **Primary Constitutions** (`Public Domain`) + **WB WDI/WGI** (`CC BY 4.0`) | `https://query.wikidata.org/sparql` · `https://www.cia.gov/the-world-factbook/` · `https://api.worldbank.org/v2/country/all/indicator/VA.EST?format=json` | Purge all 3 remaining repo references. |
| **IHME Global Burden of Disease (GBD)** | Docs `05`, `23` | **`RED`** — **`CC BY-NC-ND 4.0`** + Non-Commercial User Agreement. | **WHO `data.who.int`** (`CC BY 4.0`) + **HMD/HCD outputs** (`CC BY 4.0`) + **UN WPP 2024** (`CC BY 3.0 IGO`) + **Eurostat `hlth_*`** (`CC BY 4.0`) + **OECD Health** (`CC BY 4.0`) + **U.S. CDC WONDER/NHIS** (`Public Domain`) | `https://data.who.int` · `https://www.mortality.org/` · `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/hlth_cd_aro` · `https://data.cdc.gov/` | Exclude third-party `data.who.int` rows and exclude all HMD `"Input Data"`. |
| **DHS Program & UNICEF MICS** | Docs `05`, `23` | **`RED`** — Strictly non-commercial sovereign/UNICEF microdata agreements. | **WB WDI** (`CC BY 4.0`: `SH.STA.MMRT`, `SH.DYN.NMRT`, `SH.DYN.MORT`, `SP.DYN.CONU.ZS`, `SH.H2O.*`) + **UN DESA WPP / Fertility / Marriage** (`CC BY 3.0 IGO`) + **WHO `data.who.int`** (`CC BY 4.0`) | `https://api.worldbank.org/v2/country/all/indicator/SH.STA.MMRT?format=json` · `https://population.un.org/wpp/` | Ingest via `CC BY 4.0` WB WDI / `CC BY 3.0 IGO` UN DESA, never `dhsprogram.com` or `mics.unicef.org`. |
| **EM-DAT (CRED)** | Docs `05`, `24` | **`RED`** — Non-commercial free tier (`CC BY-NC-ND`); paid commercial license. | **USGS FDSN** (`Public Domain`) + **NOAA IBTrACS & Tsunami** (`Public Domain`) + **GDACS** (`CC BY 4.0`) + **WRI Aqueduct** (`CC BY 4.0`) + **Copernicus ERA5** (`CC BY 4.0`) | `https://earthquake.usgs.gov/fdsnws/event/1/query` · `https://www.ncei.noaa.gov/data/international-best-track-archive-for-climate-stewardship-ibtracs/v04r01/access/csv/` · `https://www.gdacs.org/gdacsapi/api/events/geteventlist/SEARCH` | Zero `emdat`/`em-dat` tokens (enforced by `packcheck`). |
| **WVS & ESS** | Docs `05`, `24` | **`RED`** — WVS non-profit only; ESS **`CC BY-NC-SA 4.0`**. | **World Happiness Report Aggregate Tables** (`CC BY 4.0`) + **OECD BLI & SIGI** (`CC BY 4.0`) + **Eurostat `ilc_pw*`** (`CC BY 4.0`) + **UK ONS Personal Well-Being** (`OGL v3.0`) | `https://worldhappiness.report/data-sharing/` · `https://sdmx.oecd.org/public/rest/dataflow/OECD.WISE.WDP` · `https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/ilc_pw01` · `https://api.beta.ons.gov.uk/v1/datasets` | Use WHR published aggregate Excel/CSV tables ONLY (never raw Gallup microdata). |
| **ACLED** | Docs `05`, `24` | **`RED`** — Non-commercial free tier; paid corporate license + AI/ML ban. | **UCDP GED & Battle-Related Deaths** (`CC BY 4.0`) + **WB WGI `PV.EST`** (`CC BY 4.0`) | `https://ucdp.uu.se/downloads/` · `https://ucdpapi.pcr.uu.se/api/gedevents/26.1` · `https://api.worldbank.org/v2/country/all/indicator/PV.EST?format=json` | Cite exact UCDP version (`26.1`) and reference papers. |
| **GSDB (Global Sanctions DB)** | Doc `24` | **`RED`** — Commercial use explicitly prohibited. | **Statutory Official Sanctions Lists:** **U.S. OFAC SDN** (`Public Domain`) + **UNSC Consolidated** (`Public Domain`) + **EU Financial Sanctions** (`CC BY 4.0`) | `https://sanctionslistservice.ofac.treas.gov/api/PublicationPreview/exports/SDN.CSV` · `https://scsanctions.un.org/resources/xml/en/consolidated.xml` · `https://data.europa.eu/` | Derive bilateral sanction tags solely from official statutory public acts. |
| **JST Macrohistory, WIID, IMF WEO/IFS, Bank of England Millennium** | Docs `05`, `22` | **`RED`** — `CC BY-NC-SA` (JST, WIID), `All Rights Reserved` (IMF), or non-commercial copyright (BoE). | **GGDC PWT 10.01** (`CC BY 4.0`) + **GGDC Maddison 2023** (`CC BY 4.0`) + **GGDC ETD** (`CC BY 4.0`) + **OECD `DSD_EO_LTB`** (`CC BY 4.0`) + **WB PIP & Inflation DB** (`CC BY 4.0`, non-IMF) + **UK ONS** (`OGL v3.0`) + **U.S. BLS/BEA/FHFA** (`Public Domain`) | `https://www.rug.nl/ggdc/` · `https://sdmx.oecd.org/public/rest/data/OECD.ECO.MAD,DSD_EO_LTB@DF_EO_LTB,/` · `https://api.worldbank.org/pip/v1/pip` · `https://www.worldbank.org/en/research/brief/inflation-database` | Inside WB WDI & WB Inflation DB, **filter out** any series whose source column cites IMF IFS/WEO. |
| **V-Dem & Pew Research** | Docs `05`, `24` | **`YELLOW`** — V-Dem is `CC BY-SA 4.0` (ShareAlike); Pew has custom commercial TOU + EULAs; both are **banned tokens** in `packcheck`. | **WB WGI** (`CC BY 4.0`) + **TI CPI Datasets** (`CC BY 4.0`) + **CIA World Factbook** (`Public Domain`) + **Wikidata** (`CC0 1.0`) + **OECD BLI/SIGI** (`CC BY 4.0`) | `https://api.worldbank.org/v2/` · `https://www.transparency.org/en/cpi` · `https://www.cia.gov/the-world-factbook/` · `https://query.wikidata.org/sparql` | Keep V-Dem and Pew completely out of core `worlddata.sqlite`; if V-Dem is ever used, isolate in a separate open `CC BY-SA 4.0` pack. |
| **FAOLEX / FAOSTAT** | Docs `05`, `24` | **`RED`** (`FAOLEX`: `CC BY-NC-SA 3.0 IGO`) · **`YELLOW`** (`FAOSTAT`: `CC BY 4.0` + anti-promotional clause). | **Primary National Statutes** (`Public Domain`) + **WB Commodity Pink Sheet & WDI Agriculture** (`CC BY 4.0`) | `https://www.worldbank.org/en/research/commodity-markets` (`CMO-Historical-Data-Monthly.xlsx`) · `https://api.worldbank.org/v2/country/all/indicator/NV.AGR.TOTL.ZS?format=json` | Never ingest `FAOLEX`; avoid citing `FAOSTAT` in commercial marketing. |
| **HMD / HFD Raw "Input Data"** | Doc `23` | **`RED`** — Raw national `"Input Data"` are excluded from `CC BY 4.0` and barred from commercial use. | **HMD-Constructed & HFD-Constructed Output Series ONLY** (`CC BY 4.0`) + **UN DESA WPP 2024** (`CC BY 3.0 IGO`) | `https://www.mortality.org/` (Outputs / STMF / HCD) · `https://www.humanfertility.org/` (Outputs) | Hard path filter in `tools/ingest/`: accept ONLY constructed outputs (`mltper_1x1`, `fltper_1x1`, `Mx_1x1`, `stmf.csv`, `asfrRR`, `ppr`); reject `/InputDB/` or `Input Data`. |

---

## 3. Mandatory Automated Ingest Filter Rules (Multi-Provider Hygiene)

Implement these 7 automated gates inside `tools/ingest/` before writing SQLite or YAML:
1. **World Bank (`WDI`, `EdStats`, `Inflation DB`, `Pink Sheet`):** Parse indicator source metadata; reject IMF-origin (`IFS`/`WEO`) and UNODC-origin (`VC.IHR.PSRC.P5`) rows unless explicitly cleared; attribute both World Bank and verified `CC BY` / `CC BY 3.0 IGO` custodian agencies.
2. **UNHCR (`api.unhcr.org`):** Exclude all rows where upstream source/category is third-party **IDMC** or **UNRWA**.
3. **FRED (`api.stlouisfed.org`):** Call `/fred/series?series_id={ID}` before fetching observations; hard-reject any series whose `notes` field contains `"Copyright"` (case-insensitive) or non-U.S.-federal owners.
4. **HMD & HFD:** Hard-reject any archive or file path containing `InputDB` or `InputData`; ingest strictly constructed output tables (`CC BY 4.0`).
5. **IPCC AR6 & CMIP6:** Ingest strictly numerical CSV/NetCDF ensemble datasets (`IPCC-WG1/Atlas`, NASA Zenodo `10.5281/zenodo.5914709`, WB `CCKP` `CC BY 4.0`); never ship IPCC PNG/PDF report figures or raw ESGF individual models.
6. **WHO (`data.who.int`):** Ingest strictly `CC BY 4.0` machine-readable endpoints on `data.who.int` excluding third-party credited indicators; never ingest legacy `who.int/publications` files (`CC BY-NC-SA 3.0 IGO`).
7. **Transparency International CPI:** Ingest strictly numerical CPI dataset spreadsheets (`CC BY 4.0`); never copy report prose or graphics (`CC BY-ND 4.0`).

---

## 4. Exact Inventory of Current `tools/ingest` Flags & Input Formats

All 30 CLI flags live in `tools/ingest/main.go:20-49`. One extra parser, `ParseBLSOEWSCsv` (`tools/ingest/parsers_v04.go:154-213`), is implemented and unit-tested (`tools/ingest/ingest_test.go:162,222`) but not yet wired to a CLI flag.

### 4.1 Current Commercial-Safe Flags (Ready to Use Today)

| Flag (`tools/ingest/main.go`) | Parser (`file:line`) | Exact Expected Input Schema | Mutated `worlddata.sqlite` / `world_earth.yaml` Fields |
| :--- | :--- | :--- | :--- |
| `--wb-gdp` (`:22`) | `ParseWorldBankJSON` (`parsers.go:19-49`) | WB v2 JSON `[meta, rows]` (`countryiso3code`, `date`, `value`; latest non-null year) | `countries.gdp_per_capita_usd` (`200..250_000`) |
| `--wb-cpi` (`:23`) | `ParseWorldBankJSON` (`parsers.go:19-49`) | Same WB v2 JSON (`abs(v) > 1.0` divided by `100`) | `countries.init_inflation` (clamped `[-0.05, 0.80]`) |
| `--wb-unemp` (`:24`) | `ParseWorldBankJSON` (`parsers.go:19-49`) | Same WB v2 JSON (`v > 1.0` divided by `100`) | `countries.init_unemployment` (clamped `[0.01, 0.45]`) |
| `--owid-csv` (`:26`) | `ParseOWIDHistoricalCSV` (`parsers.go:115-179`) | CSV: `code`\|`iso3`, `year` (`>= 1800`), `contains("gdp")`; opt `contains("life")`, `contains("clean"\|"energy")`. *(Feed direct GGDC Maddison CSV here, NOT unfiltered OWID!)* | `historical_series(country_iso3, year, gdp_per_capita_usd, life_expectancy, energy_clean_share)` |
| `--geonames-tsv` (`:27`) | `ParseGeoNamesCitiesTSV` (`parsers.go:183-233`) + `ReconcileGeoNamesCities` (`empirical_v220.go:19-79`) | Headerless GeoNames `cities15000.txt` (`>= 15` TSV cols: `[0]` id, `[2]` asciiname, `[4]` lat, `[5]` lon, `[7]` fcode `PPLC`, `[8]` ISO2, `[14]` pop `>= 15_000`). Runs **before** spatial hazards. | `cities.latitude`, `longitude`, `tz_offset`, `population` (non-`active`), `is_capital` |
| `--ilostat-child-labour` (`:32`) | `ParseILOSTATCSV` (`parsers_v04.go:96-148`) | CSV: `ref_area`\|`iso3`, `obs_value`\|`value`, opt `time`\|`time_period`\|`year` (`> 1` `/100`) | `countries.child_labour_rate` (`[0.0, 0.45]`) |
| `--ilostat-informal` (`:36`) | `ParseILOSTATInformalCSV` (`parsers_v3.go:95-107`) | Same ILOSTAT CSV (`> 1` `/100`) | `countries.informal_emp_rate` (`[0.02, 0.96]`) |
| `--ti-cpi` (`:40`) | `ParseTICPICSV` (`parsers_v3.go:110-119`) | CSV: `iso3`\|`country`\|`ref_area`, `year`\|`time`, `cpi score`\|`cpi_score`\|`score`\|`value`\|`corruption_index` | `countries.corruption_index` (`[5.0, 99.0]`) |
| `--wri-flood` (`:37`) | `ParseWRIFloodCSV` (`parsers_v3.go:121-130`) | CSV (`normalizeISO=false`): `city_id`\|`id`\|`iso3`, `year`\|`time`, `flood_annual_prob`\|`prob`\|`value` | `cities.flood_annual_prob` (`[0.0, 0.50]`, city-first fallback ISO3) |
| `--usgs-catalog` (`:34`) | `ParseUSGSEarthquakeCatalog` (`parsers_v04.go:334-386`) + `ApplyCitySeismicCatalog` (`:390-419`) | CSV: `latitude`\|`lat`, `longitude`\|`lon`\|`lng`, `mag`\|`magnitude` (`>= 5.5`). 250 km radius, 30-yr span. *(Use this; NEVER deprecated `--usgs-quakes`.)* | `cities.seismic_annual_prob` (`[0.001, 0.25]`) |
| `--noaa-ibtracs` (`:38`) | `ParseNOAAIBTrACSCSV` (`parsers_v3.go:134-182`) + `ApplyCityCycloneCatalog` (`:185-208`) | CSV: `LAT`\|`LATITUDE`, `LON`\|`LONGITUDE`, `WMO_WIND`\|`USA_WIND`\|`WIND`\|`WIND_KT` (`>= 64 kt`). 200 km radius, 40-yr span. | `cities.cyclone_annual_prob` (`[0.002, 0.30]`) |
| `--noaa-tsunami` (`:39`) | Reuses `ParseUSGSEarthquakeCatalog` (`main.go:199-203`) + `ApplyCityTsunamiCatalog` (`empirical_v220.go:172-188`) | CSV normalized to `latitude`/`lat`, `longitude`/`lon`/`lng`, `mag`/`magnitude >= 5.5`. 180 km radius. | `cities.coastal_tsunami_risk` (`bool`) |
| `--un-wpp-qx` (`:41`) | `ParseUNWPPQXCSV` (`empirical_v220.go:92-127`) | CSV (header row skipped), `>= 19` cols: `[0]` ISO3, `[1..N]` (`>= 18` bins in `[0, 1]`, 6dp) | `countries.life_table_qx_json` |
| `--un-wpp-asfr` (`:42`) | `ParseUNWPPASFRCSV` (`empirical_v220.go:131-169`) | CSV (header row skipped), `>= 8` cols: `[0]` ISO3, `[1..7]` (`15_19..45_49` in `[0, 0.6]`, 5dp) | `countries.asfr_curve_json` & derived `countries.tfr = round3(5*sum)` |
| `--world-map-geojson` (`:48`) | `generateWorldMapGeoJS` (`world_map_geo.go:196-384`) | Natural Earth 110m Admin-0 GeoJSON (`ISO_A3`/`ADM0_A3`). Short-circuits `run()`. | Emits `--world-map-out` (`internal/webui/assets/js/world_geo_data.js`) |

### 4.2 Legacy Blocked Flags to Retire (`--non-commercial-research` Gate, `main.go:64-68`)
- `--bis-rates` → replace with `--oecd-policy-rates` + `--fred-policy-rates` (federal-only) + `--wb-lending-rate`.
- `--unesco-primary`, `--unesco-secondary`, `--unesco-tertiary` → replace with `--wb-edu-primary/secondary/tertiary` (EdStats `CC BY 4.0`) + `--oecd-edu-csv` + `--eurostat-edu-csv`.
- `--who-le` → replace with `--un-wpp-le` (`CC BY 3.0 IGO`) + `--wb-le` (`SP.DYN.LE00.IN`) + `--who-data-ccby` (`data.who.int` only).
- `--unodc-homicide` → replace with `--eurostat-crime` + `--bjs-crime` + `--who-assault-ccby` (`data.who.int` assault mortality) + `--wb-wgi` covariates.

---

## 5. Step-by-Step Offline Workflow (Using Existing `tools/ingest` Today)

### Step 1: Stage Raw Commercial Downloads Outside Git (`data_cache/raw/`)
Keep raw dumps out of Git (`data_cache/` in `.gitignore`) and track versions/checksums via [`datasets_manifest.yaml`](datasets_manifest.yaml):
```text
data_cache/
├── raw/
│   ├── wb_gdp_ny_gdp_pcap_cd.json          # https://api.worldbank.org/v2/country/all/indicator/NY.GDP.PCAP.CD?format=json&per_page=20000
│   ├── wb_cpi_fp_cpi_totl_zg.json          # https://api.worldbank.org/v2/country/all/indicator/FP.CPI.TOTL.ZG?format=json&per_page=20000
│   ├── wb_unemp_sl_uem_totl_zs.json        # https://api.worldbank.org/v2/country/all/indicator/SL.UEM.TOTL.ZS?format=json&per_page=20000
│   ├── geonames_cities15000.txt            # Unzipped from https://download.geonames.org/export/dump/cities15000.zip
│   ├── ilostat_child_labour.csv            # https://ilostat.ilo.org/data/bulk/
│   ├── ilostat_informal_emp.csv            # https://ilostat.ilo.org/data/bulk/
│   ├── ti_cpi_scores.csv                   # https://www.transparency.org/en/cpi (dataset scores CSV only)
│   ├── wri_aqueduct_flood.csv              # https://www.wri.org/aqueduct (normalized city_id/iso3,year,flood_annual_prob)
│   ├── usgs_fdsn_m55_30yr.csv              # https://earthquake.usgs.gov/fdsnws/event/1/query?format=csv&minmagnitude=5.5&starttime=1996-01-01
│   ├── noaa_ibtracs_v04r01.csv             # https://www.ncei.noaa.gov/data/international-best-track-archive-for-climate-stewardship-ibtracs/v04r01/access/csv/ibtracs.ALL.list.v04r01.csv
│   ├── noaa_ncei_tsunami_norm.csv          # Normalized from NCEI tsunami run-up to (latitude,longitude,mag>=5.5)
│   ├── un_wpp_2024_qx.csv                  # Derived from WPP 2024 life tables (iso3,q0..q85+)
│   ├── un_wpp_2024_asfr.csv                # Derived from WPP 2024 fertility CSV (iso3,15_19..45_49)
│   ├── ggdc_maddison_2023_hist.csv         # Direct GGDC Maddison 2023 + UN WPP e0 (Code,Year,GDP,Life,Clean)
│   └── ne_110m_admin_0_countries.geojson   # Converted from https://naciscdn.org/naturalearth/110m/cultural/ne_110m_admin_0_countries.zip
└── staged_yaml/                            # Temporary target for --emit-yaml (NEVER point directly at packs/modern-2026)
```

### Step 2: Execute Commercial-Clean Ingest (Zero Legacy Flags, Zero `--apply-v220-empirical` Clobber)
```bash
go run ./tools/ingest \
  --wb-gdp data_cache/raw/wb_gdp_ny_gdp_pcap_cd.json \
  --wb-cpi data_cache/raw/wb_cpi_fp_cpi_totl_zg.json \
  --wb-unemp data_cache/raw/wb_unemp_sl_uem_totl_zs.json \
  --geonames-tsv data_cache/raw/geonames_cities15000.txt \
  --ilostat-child-labour data_cache/raw/ilostat_child_labour.csv \
  --ilostat-informal data_cache/raw/ilostat_informal_emp.csv \
  --ti-cpi data_cache/raw/ti_cpi_scores.csv \
  --wri-flood data_cache/raw/wri_aqueduct_flood.csv \
  --usgs-catalog data_cache/raw/usgs_fdsn_m55_30yr.csv \
  --noaa-ibtracs data_cache/raw/noaa_ibtracs_v04r01.csv \
  --noaa-tsunami data_cache/raw/noaa_ncei_tsunami_norm.csv \
  --un-wpp-qx data_cache/raw/un_wpp_2024_qx.csv \
  --un-wpp-asfr data_cache/raw/un_wpp_2024_asfr.csv \
  --owid-csv data_cache/raw/ggdc_maddison_2023_hist.csv \
  --emit-yaml data_cache/staged_yaml \
  --out data_cache/worlddata.sqlite \
  --verify
```

### Step 3: Promote YAML Safely & Run Strict-Sync + Full Verification Gate
1. Copy **only** `data_cache/staged_yaml/world_earth.yaml` into `packs/modern-2026/world_earth.yaml` (never copy `data_cache/staged_yaml/names.yaml`, which breaks the `<= 512 KiB` shard rule).
2. Update `attributions:` in `packs/modern-2026/world_earth.yaml` using the pre-vetted, `packcheck`-clean citation strings in [`datasets_manifest.yaml`](datasets_manifest.yaml) (and sync `THIRD_PARTY_NOTICES.md` + `docs/engineering/DATA_SOURCES.md`).
3. Run the **zero-override strict-sync verification pass** (forces `packs.Check` to execute against the newly promoted YAML):
   ```bash
   go run ./tools/ingest --packs-dir packs --out worlddata.sqlite --strict-sync --verify
   ```
4. Run full repository validation (enforces `packcheck`, `TestV2110YAMLSizeLimit`, `v0190_worlddata_sync_test.go`, determinism, and coverage):
   ```bash
   make check
   ```

---

## 6. Blueprint for Extending `tools/ingest` & `worlddata.sqlite` to All 12 Dynamic Tables

To wire all **46 commercially clean datasets** in [`datasets_manifest.yaml`](datasets_manifest.yaml) into the 12 multidimensional tables defined in [`26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md`](26_dynamic_simulation_math_coupling_and_data_gap_synthesis.md) without breaking the `<= 512 KiB` per-YAML limit (`packs/v2110_yaml_limit_test.go`) or runtime determinism:

### 6.1 Sharded Pack YAML Layout & SQLite v4 Schema Mapping (`internal/storage/worlddata_v4.go`)

| # | New SQLite Table | Primary Key | Verified Clean-Room `source_id`s (`datasets_manifest.yaml`) | Sharded Pack YAML (`<= 512 KiB` each) |
| :-: | :--- | :--- | :--- | :--- |
| **1** | `country_age_sex_population` | `(country_iso3, sex, age_bin)` | `un_wpp_2024`, `us_census_idb`, `un_desa_wup_fertility`, `wb_edstats`, `ilostat` | `world_dyn_demography.yaml` |
| **2** | `country_sex_life_tables` | `(country_iso3, sex)` | `un_wpp_2024`, `hmd_outputs`, `who_data_portal`, `worldbank_v2`, `eurostat`, `eurocat_jrc`, `us_cdc_nhis` | `world_dyn_demography.yaml` |
| **3** | `country_fertility_union_profiles` | `(country_iso3)` | `un_wpp_2024`, `hfd_outputs`, `un_desa_marriage`, `un_desa_households`, `un_desa_wup_fertility`, `oecd_sigi_family`, `eurostat` | `world_dyn_demography.yaml` |
| **4** | `country_gender_law_norms` | `(country_iso3)` | `wb_wbl`, `oecd_sigi_family`, `undp_hdr`, `ilostat` | `world_dyn_institutions.yaml` |
| **5** | `country_sector_structure` | `(country_iso3, sector_id)` | `ggdc_pwt`, `ggdc_etd`, `ilostat`, `worldbank_v2`, `oecd_sdmx`, `us_bea_nipa` | `world_dyn_macro_sectors.yaml` |
| **6** | `country_occupation_wage_automation` | `(country_iso3, sector_id, skill_tier)` | `ilostat`, `ilo_genai_exposure`, `bls_oews` *(wire existing `ParseBLSOEWSCsv`)*, `oecd_sdmx`, `eurostat`, `ilo_wspr` | `world_dyn_macro_sectors.yaml` |
| **7** | `country_income_wealth_deciles` | `(country_iso3)` | `wb_pip`, `eurostat`, `oecd_edu_ineq`, `us_census_acs_pums`, `wb_findex` | `world_dyn_inequality.yaml` |
| **8** | `country_historical_panel` | `(country_iso3, year)` | `ggdc_maddison`, `ggdc_pwt`, `un_wpp_2024`, `worldbank_v2`, `us_fhfa_hpi`, `bls_oews` | `world_dyn_history_a_l.yaml`, `world_dyn_history_m_z.yaml` |
| **9** | `country_governance_conflict_panel` | `(country_iso3)` | `wb_wgi`, `wb_lpi`, `ti_cpi`, `ucdp_conflict`, `cia_factbook`, `wikidata_constitutional`, `eurostat`, `us_bjs_fbi`, `statutory_sanctions` | `world_dyn_institutions.yaml` |
| **10** | `bilateral_corridors_matrix` | `(origin_iso3, dest_iso3)` (Top-20 CSR) | `un_desa_migrant_stock`, `unhcr_refugee` *(excl. IDMC/UNRWA)*, `wb_knomad_remittances`, `iom_missing_migrants`, `natural_earth` | `world_dyn_corridors_a_l.yaml`, `world_dyn_corridors_m_z.yaml` |
| **11** | `city_climate_infra_trajectory` | `(city_id, horizon_year)` | `copernicus_era5`, `nasa_power`, `wb_cckp`, `ipcc_ar6_atlas_data`, `nasa_ipcc_slr`, `wri_aqueduct`, `usgs_noaa`, `gdacs`, `geonames`, `geoboundaries_open`, `copernicus_ghsl`, `worldpop_age_sex`, `ourairports`, `mlab_ndt`, `worldbank_v2` | `world_dyn_climate_a_l.yaml`, `world_dyn_climate_m_z.yaml` |
| **12** | `country_wellbeing_timeuse` | `(country_iso3, sex, age_band)` | `whr_aggregate`, `oecd_bli_timeuse`, `eurostat`, `uk_ons_wellbeing` *(needs `OGL v3.0`)*, `us_cdc_nhis` | `world_dyn_wellbeing.yaml` |

### 6.2 Offline Deterministic Pre-Emission Calibration Pass (`tools/ingest/calibrate_offline.go`)
Execute all imputation and curve fitting **strictly offline inside `tools/ingest`** before `ComputeWorldDataDigest`, YAML emission, and SQLite write:
1. **Canonical Sort First:** Sort every map into deterministic `ISO3` / `city_id` slices (`slices.Sort`) before running any pooled estimator.
2. **Hierarchical Empirical Bayes Shrinkage (Microstates `< 100k` & Sparse Surveys):** Pool each sparse indicator toward its `(UN_subregion, WB_income_group)` Ridge regression prior $\mu_{r,g}(\mathbf{x}_i)$ via $\hat{\theta}_i = w_i y_i + (1-w_i)\mu_{r,g}(\mathbf{x}_i)$ with $w_i = \tau^2 / (\tau^2 + \sigma_i^2)$ rounded to fixed 4–6 decimal places—eliminating both missing cells and synthetic peer clones.
3. **Offline Sex-Disaggregated Brass-Logit & Hadwiger Fitting:** Fit $(\alpha_i, \beta_i)$ per `(iso3, sex)` against UN WPP regional standard survivorship $l_x^s$ to match exact $e_0^{\text{sex}}$ and $q_5$ within `1e-5`, persisting both `(brass_alpha, brass_beta)` and `qx_22_json`; fit 3-parameter Hadwiger `(a, b, c)` per country to match TFR and mean age at childbearing.
4. **Spectral-Radius & Corridor Normalization:** Scale each country's `8×8` Leontief I–O matrix rows so spectral radius $\rho(A_i) \le 0.60$; extract sparse Top-20 destination corridors per origin into `bilateral_corridors_matrix`.
5. **End-to-End Integrity Gates:** Extend `canonicalizeBundleForDigest` (`internal/storage/worlddata_v3.go:499-598`), `ReadV3RefCounts` -> `ReadV4TableCounts`, and `packs/packcheck_world_tables.go` to validate 186-country completeness, `income_deciles_json` sum `== 1.0 ± 1e-4`, `io_row_json` $\rho(A_i) \le 0.60$, `<= 512 KiB` per shard, and the hardened commercial license allowlist/denylist.

---

## 7. Quick Checklist for Switching All Sources to Commercial-Clean

- [ ] Purge stale `IPU Parline` text from `THIRD_PARTY_NOTICES.md:77`, `internal/domain/modern/civic.go:12`, and `docs/engineering/PROBABILITY_CALIBRATION.md:67`.
- [ ] Update `docs/engineering/DATA_SOURCES.md:10-11` and `packs/modern-2026/world_earth.yaml` attributions: replace `owid_maddison` with `ggdc_maddison`, scope `us_fred` to federal-only (`notes` copyright check), and scope/retire `wid_world`.
- [ ] Update `packs/packcheck_world_tables.go`: add `"OGL v3.0"`, `"CC0 1.0"`, and `"Unicode-3.0"` to `approvedCommercialLicenses`, and add the 15 missing `RED` tokens (`ipu`, `parline`, `imf`, `ihme`, `gbd`, `dhs`, `mics`, `acled`, `gsdb`, `jst`, `wiid`, `faolex`, `bankofengland`, `hmd_input`, `hfd_input`) to `findBannedAttributionToken`.
- [ ] Fix `tools/ingest/yaml_emit.go` so `--emit-yaml` never emits a monolithic `>512 KiB` `names.yaml`, and add automated third-party filter guards (WB IMF/UNODC, UNHCR IDMC/UNRWA, FRED `Copyright`, HMD/HFD `InputDB`).
- [ ] Download the verified commercial files listed in [`datasets_manifest.yaml`](datasets_manifest.yaml) into untracked `data_cache/raw/`, run `tools/ingest` with commercial-clean flags only, verify with `--strict-sync --verify` + `make check`, and regenerate `THIRD_PARTY_NOTICES.md` from `world_earth.yaml` `attributions:`.
