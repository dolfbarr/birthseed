# Worldline `v0.8.1` Specification: 186-Country UN WPP Global Random Birth, Launch Screen Region Filter & 186-Country Sandbox Picker

- **Target Document Path:** `docs/design/V081_GLOBAL_BIRTH_SPEC.md`
- **Status:** Implemented (`v0.8.1`)
- **Affected Modules:** `internal/storage/fullearth.go`, `packs/modern-2026/{geography.yaml,locale/{en,ru}.yaml}`, `internal/statsdb/names.go`, `internal/sim/{engine,simlod,bootstrap}.go`, `internal/tui/{model,modals,mouse,endscreen}.go`, `tools/tuishot/main.go`
- **Hard Invariants:** Bit-exact determinism (`SplitRNG` domain tags, `ISO3`-sorted country pools, `CityID`-sorted urban pools), strict Stock-Flow Consistent ledger conservation (`VerifyConservation()`), `100%` EN/RU `packcheck` parity, zero Anglo mis-fallbacks / zero raw ISO3 demonyms across all 186 countries, and `80×24` terminal cell-width compliance (`ansi.StringWidth`).

---

## 1. UN WPP 2024 Global Birth Calibration

Prior to `v0.8.1`, default `Random Birth` sampled only from the 6 active pack countries (`NGA` ~55%, `USA` ~26%, `TUR` ~8%, `JPN` ~5%, `DEU` ~5%, `SGP` ~0.2%), leaving the remaining 180 SimLOD sovereign economies unreachable at Age 0.

`v0.8.1` aligns `DefaultLaunchOptions()` (`BirthRegion: "whole_world"`) to the full **186-country / 1,116-city** SimLOD catalog calibrated to [UN World Population Prospects 2024](https://population.un.org/wpp/) (2026 medium-variant annual births) and Singapore ICA official actuals:

### 1.1 Calibrated Core-6 Parity (`packs/modern-2026/geography.yaml` ↔ `internal/storage/fullearth.go`)

| ISO3 | Country | Previous (`geography.yaml` / `fullearth.go`) | `v0.8.1` Annual Births | Global Share (~133.5M/yr) | Source |
| :--- | :--- | ---: | ---: | ---: | :--- |
| `NGA` | Nigeria | `7,500,000` / `7,600,000` | **`7,712,000`** | ~5.8% | UN WPP 2024 (2026 med.) |
| `USA` | United States | `3,600,000` / `3,600,000` | **`3,673,000`** | ~2.8% | UN WPP 2024 (2026 med.) |
| `TUR` | Turkey | `960,000` / `1,020,000` | **`1,046,000`** | ~0.8% | UN WPP 2024 (2026 med.) |
| `JPN` | Japan | `730,000` / `730,000` | **`746,000`** | ~0.6% | UN WPP 2024 (2026 med.) |
| `DEU` | Germany | `690,000` / `690,000` | **`690,000`** | ~0.5% | UN WPP 2024 (2026 med.) |
| `SGP` | Singapore | `34,000` / `34,000` | **`34,000`** | ~0.03% | SG ICA official actuals |

### 1.2 Calibrated Major Global Cohort Nations (`internal/storage/fullearth.go`)

| ISO3 | Country | Previous | `v0.8.1` Annual Births | Global Share (~133.5M/yr) |
| :--- | :--- | ---: | ---: | ---: |
| `IND` | India | `23,200,000` | **`23,200,000`** | ~17.3% |
| `CHN` | China | `9,000,000` | **`8,625,000`** | ~6.5% |
| `PAK` | Pakistan | `6,566,000` | **`6,936,000`** | ~5.2% |
| `COD` | DR Congo | `4,358,000` | **`4,635,000`** | ~3.5% |
| `ETH` | Ethiopia | `3,950,000` | **`4,213,000`** | ~3.2% |
| `BGD` | Bangladesh | `3,045,000` | **`3,408,000`** | ~2.6% |
| `MEX` | Mexico | `1,850,000` | **`1,989,000`** | ~1.5% |
| `PHL` | Philippines | `2,250,000` | **`1,854,000`** | ~1.4% |
| `YEM` | Yemen | `1,049,000` | **`1,407,000`** | ~1.1% |

### 1.3 Empirical Regional Baseline Switch Fix (`applyEmpiricalCountryBaselines`)

Fixed stale region keys (`"se_asia"`, `"oceania"`, `"latam"`, `"south_asia"`, `"central_asia"`) in `internal/storage/fullearth.go` that previously fell through to `default: 0.12`. All 7 actual dataset region keys now map cleanly:

- `east_asia`, `south_southeast_asia`, `latin_america_oceania` -> `SeismicHazard = 0.45`
- `mena` -> `SeismicHazard = 0.35`
- `north_america` -> `SeismicHazard = 0.30`
- `europe`, `sub_saharan_africa` -> `SeismicHazard = 0.12` (before country-specific USGS overrides for `JPN`, `TUR`, `CHL`, `IDN`, `PHL`, `MEX`, `PER`, `NZL`, `GRC`, `ITA`, `IRN`, `NPL`).

---

## 2. Deterministic Launch Screen Region Taxonomy

Defined canonically in `internal/storage/fullearth.go` (`MatchesBirthRegion`, `BirthRegionOrder`, `NormalizeBirthRegion`) and re-exported through `internal/sim`:

| Filter Key | EN Label | RU Label | Countries | Inclusion Rule |
| :--- | :--- | :--- | :---: | :--- |
| `whole_world` | Whole World | Весь мир | **186** | Default; all 186 nations (incl. Oceania: `AUS`, `NZL`, `PNG`, `FJI`, `SLB`, `VUT`, `WSM`, `TON`) |
| `europe` | Europe | Европа | **47** | `Region == "europe"` (incl. `RUS`, `UKR`, `GBR`, `DEU`, `FRA`, Caucasus `GEO`/`ARM`/`AZE`) |
| `asia` | Asia | Азия | **32** | `Region == "east_asia"` or `"south_southeast_asia"` (South, SE, East & Central Asia) |
| `africa` | Africa | Африка | **48** | `Region == "sub_saharan_africa"` (41) plus North Africa (`EGY`, `MAR`, `TUN`, `DZA`, `LBY`, `SDN`, `MRT`) |
| `americas` | Americas | Америка | **36** | `Region == "north_america"` (incl. `MEX`, `PRI`) plus `Region == "latin_america_oceania"` excluding the 8 Oceania ISO3 codes |
| `mena` | MENA | Бл. Восток и Сев. Африка | **22** | `Region == "mena"` (Middle East & North Africa) |
| `core_6` | Core 6 Economies | Базовые 6 стран | **6** | Hand-tuned active pack nations (`USA`, `DEU`, `JPN`, `SGP`, `TUR`, `NGA`) |

Sampling pipeline in `pickLaunchLocation`:
1. Filter `SimLODComponent.Countries` by `MatchesBirthRegion(iso3, region, BirthRegion)`.
2. Sort filtered pool strictly by `ISO3` ascending.
3. Build exact `uint64` Vose Alias table (`statsdb.NewAliasTable`) over `AnnualBirths`.
4. Within the chosen country, filter eligible cities excluding synthetic directional placeholders (`!IsCapital && IsSyntheticCityName`), sort strictly by `CityID`, and sample weighted by `Population`.
5. Atomically promote the country (if statistical cohort) and chosen city (if unpromoted) via `PromoteCityToActive(cityDefID)` at Tick 0 before creating the protagonist, birth family, cohort peers, and contacts.

---

## 3. SimLOD Tick-0 Guarantees (Closing All 4 Traps)

1. **Trap 1 — Hiring Firms in Every Promoted City (`internal/sim/simlod.go`):**
   - `ensureCitySectorFirms(cityID)` guarantees every promoted `KindCity` (capital AND non-capital, e.g., Bengaluru, Rio de Janeiro, Karachi, Lubumbashi, Saint Petersburg) has alive hiring firms across **all 8 pack sectors** (including `healthcare` and `legal`) immediately at Tick 0 with overflow-safe `MulDiv` payroll/capital seeding and `Ledger.VerifyConservation()`.
   - `apply_job` Preview and Apply work immediately on Tick 0 in any promoted city.
2. **Trap 2 — Authentic City Names & Synthetic Placeholder Guard (`internal/storage/fullearth.go`, `internal/sim/bootstrap.go`):**
   - Added authentic bilingual EN/RU top-6 city lists (`extNamedCities`) for the top 15 high-birth extended cohort nations: `PAK`, `BGD`, `COD`, `TZA`, `UGA`, `SDN`, `AFG`, `AGO`, `YEM`, `MOZ`, `RUS`, `IRQ`, `IRN`, `NER`, `MLI` (now 81 nations with full 6-city bilingual lists covering >92% of global births).
   - For the remaining 105 `extCountry` nations whose non-capital entries still use `"<Country> Port/North/South/West/East"`, `IsSyntheticCityName` excludes non-capital placeholders during random birth and country-only custom birth, restricting sampling to `IsCapital`.
3. **Trap 3 — All 28 Unpromoted Non-Core Cities in the 6 Core Countries (`internal/sim/simlod.go`):**
   - Added `PromoteCityToActive(cityDefID)` which promotes an individual unpromoted `SimLODCity` inside an already-active country (e.g., San Francisco, Chicago, Seattle, Miami, Munich, Hamburg, Osaka, Ankara, Abuja), attaches `RelLocatedIn` -> Country, spawns all 8 sector firms via `ensureCitySectorFirms`, updates `SimLODComponent`, and verifies ledger conservation.
   - Updated both Tick-0 launch (`pickLaunchLocation`) and in-game relocation (`CmdPromoteAndRelocate`) to route through `PromoteCityToActive`.
4. **Trap 4 — 186/186 Authentic Names & Bilingual Nationalities (`internal/statsdb/names.go`):**
   - Added 6 dedicated bilingual culture pools (`central_african`, `south_asian_muslim`, `persian`, `greek`, `caucasus`, `pacific`) with alternating Male/Female first names for gender-aware `GenerateRelativeIdentity`.
   - Mapped **186/186** countries in `isoCultureMap` (zero Anglo fallbacks for `COD`, `SDN`, `AFG`, `YEM`, `NER`, `TCD`, `SOM`, `MMR`, `MDG`, `BFA`, `MWI`, `GIN`, etc.) and **186/186** countries in `nationalityByISO` in EN and RU.
   - Replaced raw `"<ISO> Citizen"` / `"Гражданин (<ISO>)"` fallback with clean `"Global Citizen"` / `"Гражданин мира"` (keeping `"Citizen"` / `"Гражданин"` for empty ISO).

---

## 4. Launch Screen UX (`internal/tui`)

- **Random Birth Mode:** Displays the 7 clickable/hotkeyable (`[↑/↓]`, `[←/→]`, `[G]`/`[П]`, mouse click & wheel) **Birth Region** rows with live country counts and top UN WPP 2024 birth shares per region.
- **Sandbox / Custom Birth Mode:** Displays a direct **186-Country / 1,116-City Searchable Picker** trapping raw Unicode/Cyrillic text input at the Launch Screen layer:
  - Empty query shows the 8 active core cities first followed by 20 curated iconic global cities across all continents + total city count badge (`186 countries · 1,116 cities`).
  - Typing any Latin or Cyrillic substring live-filters all 1,116 cities by city name, country name, or ISO3 (ranking authentic non-synthetic cities and prefix matches first).
  - `[↑/↓]`, mouse wheel, and mouse click select any matched city; `[Esc]` clears query (second `[Esc]` returns to Random Birth); `[Enter]` or `[> Begin Life (Age 0)]` launches immediately with Tick-0 SimLOD promotion.
- **Responsive Geometry:** Verified with zero width/height overflow at `80×24`, `100×30`, and `120×36` in both EN and RU (`Unicode` and `ASCII` modes) via `ansi.StringWidth` click regions and compact vertical spacing on `height <= 25`.

---

## 5. `v0.8.0` Playtest Fix: Strict Degree-Tier Progression Gating (Education Modal Step 1)

- **`QueryEducationCatalog` (`internal/sim/queries_education.go`)**: Evaluates `Eligible bool` and bilingual `PrerequisiteText` for each of the 6 tiers using `SatisfiesDegree` and `ProfessionalRequiresBachelors`:
  - High School only: `vocational`, `bachelors`, and country direct-entry `professional` (e.g., `DEU` *Staatsexamen*, `RUS` *Специалитет*) are `Eligible: true`; `masters`, `mba`, post-BA `professional` (e.g., `USA` *MD*/*JD*), and `phd` are `Eligible: false`.
  - `masters` / `mba` / post-BA `professional` unlock upon holding `bachelors`.
  - `phd` strictly requires holding `masters` or `professional` (aligned in both `QueryEducationCatalog` and `commands_education.go`).
- **`EducationModal` (`internal/tui/education_modal.go`)**: `OpenEducationModal()` auto-focuses the first eligible tier (preferring `bachelors`); Step 1 renders ineligible tiers dimmed with `m.Theme.Locked` and a flush-right `[Locked · Requires: ...]` / `[Закрыто · Нужен диплом: ...]` badge; `Enter`/`Right` hard-blocks advancing to Step 2 and surfaces the localized prerequisite in `StatusMsg`.
