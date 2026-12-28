# Third-Party Notices & Open-Data Attributions

Birthseed is governed by [`LICENSE`](LICENSE) (source-available repository access)
and [`EULA.txt`](EULA.txt) (official binary and commercial distributions).
The third-party Go modules compiled into Birthseed and the clean-room public
open-data datasets referenced by the simulation remain subject to their
respective upstream licenses and attribution notices below.

---

## 1. Compiled Go Dependencies (`go.mod`)

### 1.1 Direct Dependencies

| Module | Version | License | Copyright Holder | Binary Scope |
| :--- | :--- | :--- | :--- | :--- |
| `github.com/charmbracelet/bubbles` | `v1.0.1` | MIT | Charmbracelet, Inc (2020-2025) | `cmd/birthseed` |
| `github.com/charmbracelet/bubbletea` | `v1.3.11` | MIT | Charmbracelet, Inc (2020-2025) | `cmd/birthseed` |
| `github.com/charmbracelet/lipgloss` | `v1.1.1` | MIT | Charmbracelet, Inc (2021-2023) | `cmd/birthseed` |
| `github.com/charmbracelet/x/ansi` | `v0.12.0` | MIT | Charmbracelet, Inc. (2023) | `cmd/birthseed` |
| `github.com/muesli/termenv` | `v0.16.0` | MIT | Christian Muehlhaeuser (2019) | `cmd/birthseed` |
| `golang.org/x/image` | `v0.48.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | `tools/tuishot` only (not in `cmd/birthseed`) |
| `gopkg.in/yaml.v3` | `v3.0.1` | MIT (libyaml Go port) + Apache-2.0 | Kirill Simonov (2006-2011); Canonical Ltd (2011-2019) | `cmd/birthseed` |
| `modernc.org/sqlite` | `v1.64.0` | BSD-3-Clause + SQLite Public Domain | The Sqlite Authors (2017); SQLite Authors (PD) | `cmd/birthseed` |

### 1.2 Indirect Compiled Dependencies

| Module | Version | License | Copyright Holder | Binary Scope |
| :--- | :--- | :--- | :--- | :--- |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | MIT | Ayman Bagabas (2022) | `cmd/birthseed` |
| `github.com/charmbracelet/colorprofile` | `v0.4.1` | MIT | Charmbracelet, Inc (2020-2024) | `cmd/birthseed` |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.15` | MIT | Charmbracelet, Inc. (2023) | `cmd/birthseed` |
| `github.com/charmbracelet/x/term` | `v0.2.2` | MIT | Charmbracelet, Inc. (2023) | `cmd/birthseed` |
| `github.com/clipperhouse/displaywidth` | `v0.11.0` | MIT | Matt Sherman (2025) | `cmd/birthseed` |
| `github.com/clipperhouse/uax29/v2` | `v2.7.0` | MIT | Matt Sherman (2020) | `cmd/birthseed` |
| `github.com/dustin/go-humanize` | `v1.1.0` | MIT | Dustin Sallings (2005-2008) | `cmd/birthseed` |
| `github.com/erikgeiser/coninput` | `v0.0.0-20211004153227-1c3628e74d0f` | MIT | Erik G. (2021) | Windows only |
| `github.com/google/uuid` | `v1.6.0` | BSD-3-Clause | Google Inc. (2009, 2014) | `cmd/birthseed` |
| `github.com/lucasb-eyer/go-colorful` | `v1.4.1` | MIT | Lucas Beyer (2013) | `cmd/birthseed` |
| `github.com/mattn/go-isatty` | `v0.0.24` | MIT | Yasuhiro Matsumoto | `cmd/birthseed` |
| `github.com/mattn/go-localereader` | `v0.0.1` | MIT (declared in `README.md`) | Yasuhiro Matsumoto | Windows only |
| `github.com/mattn/go-runewidth` | `v0.0.27` | MIT | Yasuhiro Matsumoto (2016) | `cmd/birthseed` |
| `github.com/muesli/ansi` | `v0.0.0-20230316100256-276c6243b2f6` | MIT | Christian Muehlhaeuser (2021) | `cmd/birthseed` |
| `github.com/muesli/cancelreader` | `v0.2.2` | MIT | Erik Geiser & Christian Muehlhaeuser (2022) | `cmd/birthseed` |
| `github.com/ncruces/go-strftime` | `v1.1.0` | MIT | Nuno Cruces (2022) | `cmd/birthseed` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | BSD-3-Clause | The Go Authors (2012) | `cmd/birthseed` |
| `github.com/rivo/uniseg` | `v0.4.7` | MIT | Oliver Kuederle (2019) | `cmd/birthseed` |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | MIT | Anmol Sethi (2016) | `cmd/birthseed` |
| `golang.org/x/sys` | `v0.50.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | `cmd/birthseed` |
| `golang.org/x/text` | `v0.44.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | Windows & `tools/tuishot` |
| `modernc.org/libc` | `v1.80.1` | BSD-3-Clause + `LICENSE-3RD-PARTY.md` | The Libc Authors (2017) | `cmd/birthseed` |
| `modernc.org/mathutil` | `v1.7.1` | BSD-3-Clause | The mathutil Authors & The mersenne Authors (2014) | `cmd/birthseed` |
| `modernc.org/memory` | `v1.12.1` | BSD-3-Clause | The Memory Authors, The Go Authors & Evan Shaw | `cmd/birthseed` |

> **Uncompiled `go.sum` / Test-Only Exclusion Notes (MPL-2.0):**
> - `github.com/hashicorp/golang-lru/v2 v2.0.7` (MPL-2.0): Appears in `go.sum` exclusively via `modernc.org/libc` test/tool tooling and is NOT imported or compiled into `./cmd/birthseed` or any release binary (verified via `go mod why -m github.com/hashicorp/golang-lru/v2` and `modernc.org/sqlite/LICENSE-3RD-PARTY.md`).
> - `pgregory.net/rapid v1.3.0` (MPL-2.0): Property-based testing harness imported exclusively from `*_test.go` files and is NOT imported or compiled into `./cmd/birthseed`, `./cmd/birthseed-wasm`, or any release binary (verified via `go mod why -m pgregory.net/rapid` and `go list -deps ./cmd/birthseed`).

### 1.3 Inherited Notices (`modernc.org/sqlite`, `modernc.org/libc`, `modernc.org/memory`, `gopkg.in/yaml.v3`)

- **`gopkg.in/yaml.v3` (Canonical Ltd. Apache-2.0 Notice):** Reproduced verbatim in [`NOTICE`](NOTICE). Portions originally ported from `libyaml` by Kirill Simonov (MIT License).
- **`modernc.org/sqlite` (SQLite Public Domain Dedication):** SQLite source code is dedicated to the Public Domain by its authors; Go port copyright The Sqlite Authors (BSD-3-Clause).
- **`modernc.org/libc` Inherited Attributions:** Incorporates portions of musl libc (Copyright Rich Felker et al., MIT License; TRE regex / Bionic BSD-2/BSD-3 notices), Go runtime/standard library components (Copyright The Go Authors, BSD-3-Clause), `go-netdb` (Copyright Dominik Honnef, MIT License), and NixOS/nixpkgs components (Copyright Eelco Dolstra, MIT License).
- **`modernc.org/memory` Inherited Attributions:** Incorporates mmap helpers adapted from Evan Shaw (BSD-3-Clause) and Go standard library components (BSD-3-Clause).
- **Non-Endorsement:** Names of upstream contributors (including Google Inc. for `github.com/google/uuid`, The Go Authors, Canonical Ltd., and Charmbracelet, Inc.) may not be used to endorse or promote derived products without prior written permission.

---

## 2. Clean-Room Statistical & Geographic Open-Data Attributions (`v1.0.5`–`v2.2.0`)

Birthseed calibrates macroeconomic, demographic, labor, governance, health, education, and geographic tables using verified commercial-permissive public open-data sources (`Public Domain`, `CC0`, `CC BY 3.0 IGO`, `CC BY 4.0`, `CC BY`) and uncopyrightable public national statutes (no raw proprietary dumps are redistributed). All 25 active `DefaultAttributions()` entries enforced by `packs/packcheck_world_tables.go`:

- **`worldbank_v2` (`CC BY 4.0`):** World Bank Open Data API v2 / World Development Indicators (`https://api.worldbank.org/v2/`, excluding third-party-restricted series).
- **`wb_wgi_findex` (`CC BY 4.0`):** World Bank Worldwide Governance Indicators (Rule of Law) and Global Findex financial account ownership (`https://www.worldbank.org/en/publication/globalfindex`).
- **`wb_wbl` (`CC BY 4.0`):** World Bank Women, Business and the Law (`https://wbl.worldbank.org/`).
- **`un_wpp_2024` (`CC BY 3.0 IGO`):** United Nations Department of Economic and Social Affairs (UN DESA) World Population Prospects 2024 (`https://population.un.org/wpp/`).
- **`ilostat` (`CC BY 4.0`):** International Labour Organization Open Access Policy (data extracts on/after May 3, 2023; `https://ilostat.ilo.org/data/bulk/`).
- **`ilo_wspr` (`CC BY 4.0`):** ILO World Social Protection Report 2024–26 (`https://www.social-protection.org/`).
- **`oecd_sdmx` & `oecd_tax_pensions` (`CC BY 4.0`):** OECD Data & Statistics Open Access Policy (effective July 1, 2024; Education at a Glance, Health Statistics, Taxing Wages, Pensions at a Glance, SOCX, EPL, Housing Overburden, and Insurance Statistics; `https://sdmx.oecd.org/`, `https://www.oecd.org/tax/`).
- **`eurostat` (`CC BY 4.0`):** Eurostat / European Commission Reuse Policy (2011/833/EU; `edat_*`, `hlth_*`, `crim_*`; `https://ec.europa.eu/eurostat`).
- **`wikidata_constitutional` (`CC0`):** Wikidata Constitutional & Parliamentary Open Data (`https://www.wikidata.org/`), cross-checked with CIA World Factbook (`Public Domain`) and World Bank WGI (`CC BY 4.0`).
- **`ti_cpi` (`CC BY 4.0`):** Transparency International Corruption Perceptions Index dataset (`https://www.transparency.org/en/cpi`; transformed/normalized into simulation governance scales; no endorsement implied).
- **`geonames` (`CC BY 4.0`) & `natural_earth` (`Public Domain`):** GeoNames `cities15000` geographical gazetteer (`https://www.geonames.org/`, coordinate/population extracts normalized for city catalog) and Natural Earth administrative boundaries (`https://www.naturalearthdata.com/`).
- **`wri_aqueduct` (`CC BY 4.0`) & `gdacs` (`CC BY 4.0`):** World Resources Institute Aqueduct Floods (`https://www.wri.org/aqueduct`) and EC JRC / UN-OCHA GDACS (`https://www.gdacs.org/`).
- **`ggdc_maddison` (`CC BY 4.0`) & `wid_world` (`CC BY 4.0`):** Groningen Growth and Development Centre (GGDC) Maddison Project Database 2023 (`https://www.rug.nl/ggdc/historicaldevelopment/maddison/`) and raw open WID.world data CSV extracts (`https://wid.world/data/`; excluding non-commercial report PDFs).
- **U.S. Government Public Domain Works (`Public Domain`, 17 U.S.C. § 105):**
  - `bls_oews`: U.S. Bureau of Labor Statistics OEWS (`https://www.bls.gov/oes/`)
  - `cia_factbook`: CIA World Factbook (`https://www.cia.gov/the-world-factbook/`)
  - `ssa_ssptw`: U.S. SSA Social Security Programs Throughout the World (`https://www.ssa.gov/policy/docs/progdesc/ssptw/`)
  - `us_bjs_fbi`: U.S. Bureau of Justice Statistics & FBI UCR (`https://bjs.ojp.gov/`)
  - `us_cdc_nhis`: U.S. CDC / NCHS Health & NHIS Statistics (`https://www.cdc.gov/nchs/`)
  - `us_fred`: Federal Reserve Economic Data — U.S. Federal-origin public-domain series only (`https://fred.stlouisfed.org/`, excluding copyrighted third-party series)
  - `us_nces`: U.S. National Center for Education Statistics (`https://nces.ed.gov/`)
  - `usgs_noaa`: USGS Earthquake Hazards (`https://earthquake.usgs.gov/`) & NOAA IBTrACS / NCEI Tsunami
- **Additional Reference Standards:** Unicode Consortium CLDR (`Unicode-3.0`) and primary public national statutes (civil, family, tax, and penal codes).

---

## 3. CC BY 4.0 / CC BY 3.0 IGO Non-Restriction Carve-Out

Per **CC BY 4.0 § 2(a)(5)(B)** and **CC BY 3.0 IGO § 4(a)**, nothing in Birthseed's `LICENSE`, `EULA.txt`, or any commercial distribution terms imposes legal terms or effective technological measures that legally restrict recipients from exercising any rights granted by the underlying Creative Commons licenses with respect to the underlying open-data portions alone.
