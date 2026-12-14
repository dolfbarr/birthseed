# Third-Party Notices & Open-Data Attributions

Worldline itself is licensed under [EULA.txt](EULA.txt) (see [LICENSE](LICENSE)).
The third-party Go modules compiled into Worldline and the public open-data
datasets referenced by the simulation remain subject to their respective upstream
licenses and notices below.

---

## 1. Compiled Go Dependencies (`go.mod`)

### 1.1 Direct Dependencies

| Module | Version | License | Copyright Holder | Binary Scope |
| :--- | :--- | :--- | :--- | :--- |
| `github.com/charmbracelet/bubbles` | `v1.0.1` | MIT | Charmbracelet, Inc (2020-2025) | `cmd/worldline` |
| `github.com/charmbracelet/bubbletea` | `v1.3.11` | MIT | Charmbracelet, Inc (2020-2025) | `cmd/worldline` |
| `github.com/charmbracelet/lipgloss` | `v1.1.1` | MIT | Charmbracelet, Inc (2021-2023) | `cmd/worldline` |
| `github.com/charmbracelet/x/ansi` | `v0.12.0` | MIT | Charmbracelet, Inc. (2023) | `cmd/worldline` |
| `github.com/muesli/termenv` | `v0.16.0` | MIT | Christian Muehlhaeuser (2019) | `cmd/worldline` |
| `golang.org/x/image` | `v0.48.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | `tools/tuishot` only (not in `cmd/worldline`) |
| `gopkg.in/yaml.v3` | `v3.0.1` | MIT (libyaml Go port) + Apache-2.0 | Kirill Simonov (2006-2011); Canonical Ltd (2011-2019) | `cmd/worldline` |
| `modernc.org/sqlite` | `v1.64.0` | BSD-3-Clause + SQLite Public Domain | The Sqlite Authors (2017); SQLite Authors (PD) | `cmd/worldline` |

### 1.2 Indirect Compiled Dependencies

| Module | Version | License | Copyright Holder | Binary Scope |
| :--- | :--- | :--- | :--- | :--- |
| `github.com/aymanbagabas/go-osc52/v2` | `v2.0.1` | MIT | Ayman Bagabas (2022) | `cmd/worldline` |
| `github.com/charmbracelet/colorprofile` | `v0.4.1` | MIT | Charmbracelet, Inc (2020-2024) | `cmd/worldline` |
| `github.com/charmbracelet/x/cellbuf` | `v0.0.15` | MIT | Charmbracelet, Inc. (2023) | `cmd/worldline` |
| `github.com/charmbracelet/x/term` | `v0.2.2` | MIT | Charmbracelet, Inc. (2023) | `cmd/worldline` |
| `github.com/clipperhouse/displaywidth` | `v0.11.0` | MIT | Matt Sherman (2025) | `cmd/worldline` |
| `github.com/clipperhouse/uax29/v2` | `v2.7.0` | MIT | Matt Sherman (2020) | `cmd/worldline` |
| `github.com/dustin/go-humanize` | `v1.1.0` | MIT | Dustin Sallings (2005-2008) | `cmd/worldline` |
| `github.com/erikgeiser/coninput` | `v0.0.0-20211004153227-1c3628e74d0f` | MIT | Erik G. (2021) | Windows only |
| `github.com/google/uuid` | `v1.6.0` | BSD-3-Clause | Google Inc. (2009, 2014) | `cmd/worldline` |
| `github.com/lucasb-eyer/go-colorful` | `v1.4.1` | MIT | Lucas Beyer (2013) | `cmd/worldline` |
| `github.com/mattn/go-isatty` | `v0.0.24` | MIT | Yasuhiro Matsumoto | `cmd/worldline` |
| `github.com/mattn/go-localereader` | `v0.0.1` | MIT (declared in `README.md`) | Yasuhiro Matsumoto | Windows only |
| `github.com/mattn/go-runewidth` | `v0.0.27` | MIT | Yasuhiro Matsumoto (2016) | `cmd/worldline` |
| `github.com/muesli/ansi` | `v0.0.0-20230316100256-276c6243b2f6` | MIT | Christian Muehlhaeuser (2021) | `cmd/worldline` |
| `github.com/muesli/cancelreader` | `v0.2.2` | MIT | Erik Geiser & Christian Muehlhaeuser (2022) | `cmd/worldline` |
| `github.com/ncruces/go-strftime` | `v1.1.0` | MIT | Nuno Cruces (2022) | `cmd/worldline` |
| `github.com/remyoudompheng/bigfft` | `v0.0.0-20230129092748-24d4a6f8daec` | BSD-3-Clause | The Go Authors (2012) | `cmd/worldline` |
| `github.com/rivo/uniseg` | `v0.4.7` | MIT | Oliver Kuederle (2019) | `cmd/worldline` |
| `github.com/xo/terminfo` | `v0.0.0-20220910002029-abceb7e1c41e` | MIT | Anmol Sethi (2016) | `cmd/worldline` |
| `golang.org/x/sys` | `v0.50.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | `cmd/worldline` |
| `golang.org/x/text` | `v0.44.0` | BSD-3-Clause (+ Go PATENTS) | The Go Authors (2009) | Windows & `tools/tuishot` |
| `modernc.org/libc` | `v1.80.1` | BSD-3-Clause + `LICENSE-3RD-PARTY.md` | The Libc Authors (2017) | `cmd/worldline` |
| `modernc.org/mathutil` | `v1.7.1` | BSD-3-Clause | The mathutil Authors & The mersenne Authors (2014) | `cmd/worldline` |
| `modernc.org/memory` | `v1.12.1` | BSD-3-Clause | The Memory Authors, The Go Authors & Evan Shaw | `cmd/worldline` |

> **Uncompiled `go.sum` Exclusion Note (`github.com/hashicorp/golang-lru/v2 v2.0.7`, MPL-2.0):**
> Appears in `go.sum` exclusively via `modernc.org/libc` test/tool tooling and is NOT
> imported or compiled into `./cmd/worldline` or any release binary (verified via
> `go mod why -m github.com/hashicorp/golang-lru/v2` and `modernc.org/sqlite/LICENSE-3RD-PARTY.md`).

### 1.3 Inherited Notices (`modernc.org/sqlite`, `modernc.org/libc`, `modernc.org/memory`, `gopkg.in/yaml.v3`)

- **`gopkg.in/yaml.v3` (Canonical Ltd. Apache-2.0 Notice):** Reproduced verbatim in [NOTICE](NOTICE). Portions originally ported from `libyaml` by Kirill Simonov (MIT License).
- **`modernc.org/sqlite` (SQLite Public Domain Dedication):** SQLite source code is dedicated to the Public Domain by its authors; Go port copyright The Sqlite Authors (BSD-3-Clause).
- **`modernc.org/libc` Inherited Attributions:** Incorporates portions of musl libc (Copyright Rich Felker et al., MIT License; TRE regex / Bionic BSD-2/BSD-3 notices), Go runtime/standard library components (Copyright The Go Authors, BSD-3-Clause), `go-netdb` (Copyright Dominik Honnef, MIT License), and NixOS/nixpkgs components (Copyright Eelco Dolstra, MIT License).
- **`modernc.org/memory` Inherited Attributions:** Incorporates mmap helpers adapted from Evan Shaw (BSD-3-Clause) and Go standard library components (BSD-3-Clause).
- **Non-Endorsement:** Names of upstream contributors (including Google Inc. for `github.com/google/uuid`, The Go Authors, Canonical Ltd., and Charmbracelet, Inc.) may not be used to endorse or promote derived products without prior written permission.

---

## 2. Statistical & Geographic Open-Data Attributions

Worldline calibrates macroeconomic, demographic, labor, governance, and geographic tables using public statistical open-data sources (no raw proprietary dumps are redistributed). Retained public open-data attributions include:

- **World Bank Open Data (`worldbank_v2`, `wb_wgi_findex`, `wbl`):** World Bank Open Data / World Development Indicators / Worldwide Governance Indicators / Women, Business and the Law, licensed under **CC BY 4.0** (third-party series excluded where separately restricted).
- **UN DESA World Population Prospects 2024:** United Nations Population Division, licensed under **CC BY 3.0 IGO**.
- **ILO (`ilostat`, `ilo_wspr`):** International Labour Organization Open Access Policy (data extracts on/after May 3, 2023), licensed under **CC BY 4.0**.
- **OECD (`oecd_sdmx`, `oecd_tax_pensions`):** OECD Data & Statistics Open Access Policy (effective July 1, 2024), licensed under **CC BY 4.0**.
- **Eurostat / European Commission:** European Union Reuse Policy (2011/833/EU), licensed under **CC BY 4.0**.
- **Transparency International (`ti_cpi`):** Corruption Perceptions Index dataset, licensed under **CC BY 4.0** (modified/transformed into game-scale normalized governance parameters; no endorsement implied).
- **GeoNames & Natural Earth (`geonames`):** GeoNames geographical database (**CC BY 4.0**, coordinate/population extracts normalized for city catalog) and Natural Earth (**Public Domain**).
- **WRI Aqueduct (`wri_aqueduct`) & GDACS (`gdacs`):** World Resources Institute Aqueduct (**CC BY 4.0**) and EC JRC / UN-OCHA GDACS (**CC BY 4.0**).
- **Our World in Data / Maddison Project (`owid_maddison`) & WID.world:** Original OWID/Maddison/WID database extracts under **CC BY 4.0**.
- **IPU Parline & Unicode CLDR:** Inter-Parliamentary Union (**CC BY**) and Unicode Consortium CLDR (**Unicode-3.0**).
- **U.S. Government Public Domain Works:** CIA World Factbook, BLS OEWS (`bls_oews`), USGS & NOAA (`usgs_noaa`), U.S. SSA Social Security Programs Throughout the World (`ssa_ssptw`), U.S. Census Bureau, FBI UCR/BJS, CDC, FRED, IRS (**Public Domain**, 17 U.S.C. § 105).

> **Commercial Pre-Sale Clean-Room Roadmap Notice (`v1.0.5`):** As documented in
> `docs/design/COMMERCIAL_LICENSING_AND_DATASETS_AUDIT.md`, legacy Non-Commercial,
> ShareAlike, or restricted references tracked from pre-`v1.0.0` prototypes remain
> scheduled for complete clean-room replacement in `v1.0.5` prior to any paid
> commercial binary distribution (such as Steam).

---

## 3. CC BY 4.0 / CC BY 3.0 IGO Non-Restriction Carve-Out

Per **CC BY 4.0 § 2(a)(5)(B)** and **CC BY 3.0 IGO § 4(a)**, nothing in Worldline's `EULA.txt`, `LICENSE`, or any commercial distribution terms imposes legal terms or effective technological measures that legally restrict recipients from exercising any rights granted by the underlying Creative Commons licenses with respect to the underlying open-data portions alone.
