# Worldline Global Ethnicities, Nationalities & Multi-Generational Heritage Specification

- **Target Document Path:** `docs/design/ETHNICITY_HERITAGE_SPEC.md`
- **Target Releases:**
  - **`v0.13.1`:** Core `HeritageShare` domain model, deterministic multi-generational blending (`BlendParentHeritage`), parent-first birth family tree bootstrap, assortative partner-pool weighting, Core-6 + Top-36 flagship census tables, `36` expanded naming pools, and compact EN/RU UI projection (`[1] Life`, `[3] People & Family`, `[i]` Inspector Drawer, Launch Sandbox)
  - **`v0.14.0`:** Bilingual heritage language acquisition (`LanguageFluencies` seeded from ancestry shares) and GCC/expat-born citizenship vs. residency-permit distinction
  - **`v0.18.0`:** Full Russian/Slavic & Russified feminine surname suffixing (`Иванов -> Иванова`, `Алиев -> Алиева`), Rosenthal/Gramota.ru declension rules for non-Slavic surnames (`Ким`, `Мюллер`, `Шевченко`), and gendered Russian ethnonyms/demonyms
  - **`v0.19.2`:** Full `186/186` sovereign country fine-grained census overrides, final `48` cultural naming pools, and CI invariant `TestAll186CountriesEthnicityCoverage`
- **Codebase Baseline Audited:** `main` (`v0.8.2`, `internal/storage/fullearth.go`, `internal/statsdb/names.go`, `internal/domain/modern/components.go`, `internal/sim/bootstrap.go`, `internal/sim/commands_social.go`, `internal/sim/queries.go`, `internal/systems/social/system.go`, `internal/tui/{desk,views_v01b}.go`, `docs/design/GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, `docs/design/ROMANCE_AND_SOCIAL_SPEC.md`, `docs/design/RU_GRAMMAR_AND_CHRONICLE_SPEC.md`, `docs/architecture/ROADMAP.md`)
- **Non-Negotiable Neutrality & Determinism Contract:**
  1. **Zero innate stat modifiers:** `EthnicityID` and `[]HeritageShare` NEVER grant or subtract innate attributes (`INT`/`PHY`/`CHA`/`WIL`/`LCK`), congenital trait odds, health/mortality multipliers, or career/academic caps. All socioeconomic variation emerges strictly from geography, macroeconomics, institutional regimes, and language fluency.
  2. **100% bit-exact determinism:** Integer basis-point weights summing strictly to `10000`, `kernel.SplitRNG` domain-separated streams, `statsdb.AliasTable` (exact `uint64` Vose Alias), and deterministic lexicographic tie-breaking with zero floating-point drift or Go map iteration order dependence.
  3. **Zero kernel rewrites & 100% backward snapshot compatibility:** All new fields are additive `omitempty` payloads on `modern.PersonComponent`.

---

## 1. Codebase Audit of Current `v0.8.2` Naming & Nationality Model

### 1.1 Structural Defects Verified in Live `v0.8.2` Source

| Module & Lines | Current Behavior (`v0.8.2`) | Verified Architectural Defect |
| :--- | :--- | :--- |
| `internal/statsdb/names.go:10-20, 862-884` | `GeneratedIdentity` binds `NationalityEN/RU` and a single `Culture` from `isoCultureMap[iso3]`. | Conflates **legal citizenship** (`NationalityEN/RU`) with **ethno-cultural heritage** (`Culture`). Emits exclusively masculine Russian demonyms (`Американец`, `Немец`, `Россиянин`) and ignores sex in `GenerateIdentity`. |
| `internal/statsdb/names.go:32-637` | `23` monolithic `culturePools` mapped `1:1` via `isoCultureMap` (`186/186` ISO3 codes). | Treats every multi-ethnic state as culturally monolithic and creates hybrid collisions: `SGP` draws from blended `southeast_asian` (producing impossible mixes like `"Wei Lin Pratama"` or `"Minh Goh"`); `NGA` blends Yoruba/Igbo/Ghanaian names (`"Tunde Mensah"`) while omitting Hausa-Fulani; `USA`/`CAN`/`GBR`/`AUS` are 100% `"anglo"`; `DEU`/`CHE`/`BEL` are 100% `"germanic"`; `RUS`/`UKR` are 100% `"east_slavic"`; `TUR` is 100% `"turkish"`; `IND`/`CHN`/`BRA`/`ZAF`/`MYS` are flattened to 1 pool each; `ISR` maps to Arabic `mena` (`"Omar Al-Rashid"`); `KAZ`/`UZB` map to Anatolian `turkish` (`"Emre Yilmaz"`); `ARE`/`QAT`/`SAU` ignore 42%–90% expat resident workforces. |
| `internal/domain/modern/components.go:218-293` | `PersonComponent` stores `NationalityEN`, `NationalityRU`, `BirthCityID`, `CitizenshipCountryID`, `ResidenceCountryID`, `ResidenceCityID`. | Zero `Heritage []HeritageShare` field, zero persisted `Culture` / `PrimaryEthnicityID`, and no separation between civic citizenship (`CitizenshipCountryID` / `v0.14.0` `CitizenshipISO3s`) and multi-generational ethnic heritage. |
| `internal/sim/bootstrap.go:446, 568, 725-848` | `SpawnCharacter` generates the player's identity first (`GenerateIdentity(birthRNG, cc.ISO3)`), then `spawnBirthFamily` forces mother, father, siblings, grandparents, and aunts/uncles to call `GenerateRelativeIdentity(famRNG, homeISO, surnameEN, surnameRU, female)`. | Child-first generation makes mixed-heritage parents, distinct maternal surnames, and regional/diaspora family trees impossible; every relative across 3 generations is forced into one identical surname and monolithic culture. |
| `internal/sim/commands_social.go:249, 445` | `marryHandler.Execute` calls `GenerateIdentity(..., spISO)`; `haveChildHandler.Execute` calls `GenerateIdentity(..., childISO)`. | **Live surname & heritage loss bug:** A child born via `CmdHaveChild` ignores BOTH parents' surnames, cultures, and ancestries, rolling a completely unrelated surname from the residence country (e.g., `"Lukas Weber"` + `"Yui Sato"` residing in `USA` produces `"Ethan Brooks"`). |
| `internal/systems/social/system.go:183` | `growOrganicFriends` calls `GenerateIdentity(fRNG, iso)` using country ISO3 only. | Ignores city-level ethnic demographics (e.g., Miami vs. Seattle, Kazan vs. Moscow, Kano vs. Lagos) and assortative social proximity. |
| `internal/sim/queries.go:484, 529, 658, 812, 1743` & `internal/tui/{desk,views_v01b}.go` | Projects only `NationalityEN/RU` onto Life panel (`desk.go:111`) and Social list (`views_v01b.go:363`). | No UI channel distinguishes citizenship from ethnic heritage or displays multi-generational ancestry on contacts, heirs, or dossiers. |

### 1.2 Architectural Separation: Citizenship vs. Ethnicity / Heritage

Worldline strictly decouples two orthogonal concepts across all simulation systems:

| Dimension | Storage Field | Mutability | Mechanical Role |
| :--- | :--- | :--- | :--- |
| **Citizenship (Legal / Civic)** | `PersonComponent.CitizenshipCountryID` (+ `v0.14.0` `CitizenshipISO3s []string`) | Mutable via naturalization (`v0.14.0`) or renunciation | Passport/visa rights, taxation (e.g., US CBT), conscription (`v0.14.3`), civic office eligibility (`v0.17.2`), diplomatic/consular status, demonym display (`American citizen`, `Гражданин США`). |
| **Ethnicity / Heritage (Ancestral / Cultural)** | `PersonComponent.Heritage []HeritageShare` | Immutable at birth; blended deterministically `50/50` into biological offspring | Authentic naming pools & surname rules, native/heritage bilingual fluency (`v0.14.0`), city/country demographic sampling weights, soft assortative meeting weights (`v0.12.0`), diaspora family links. **Zero innate stat effects.** |

---

## 2. Census-Weighted Ethnic / Nationality Composition Across All 186 Countries

### 2.1 Two-Layer Cultural Architecture (`EthnicityID` -> `NamingPoolID` + `HeritageLangID`)

To avoid both monolithic flattening (`23` pools) and unmaintainable micro-pools, every canonical `EthnicityID` maps deterministically to:
1. **`NamingPoolID`**: Expanded from `23` (`v0.8.2`) -> **`36` in `v0.13.1`** -> **`48` in `v0.19.2`** (building directly on the `37`-pool expansion defined in [`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`](GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md) Section 3.4, plus `11` sub-national diversity pools: `nigerian_hausa`, `nigerian_yoruba`, `nigerian_igbo`, `african_american`, `kurdish`, `volga_tatar`, `north_caucasus`, `north_indian`, `south_indian`, `andean_indigenous`, `mesoamerican_indigenous`).
2. **`HeritageLangID`**: Maps cleanly onto the **exact 22 macro-languages** defined in `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` Section 3.1 (`english`, `spanish`, `french`, `german`, `russian`, `mandarin`, `arabic`, `portuguese`, `hindi_urdu`, `japanese`, `korean`, `turkish`, `italian`, `dutch`, `polish`, `indonesian_malay`, `swahili`, `persian`, `vietnamese`, `thai`, `nordic`, `local_national:<ISO3_OR_GROUP>`).
3. **`SurnameRule`**: Governs surname inheritance and Russian declension (`v0.18.0`).

*(Note on `mixed_draw`: In censuses reporting explicit multiracial/mixed self-identification categories such as `USA` Two or More Races `4.1%` or `GBR` Mixed `2.9%`, birth sampling triggers a forced interethnic two-parent draw rather than emitting a synthetic `"mixed"` ethnicity string, producing authentic `50/50` `[]HeritageShare` ancestry.)*

---

### 2.2 Core 6 Active Economies — Curated Census Tables (Exact `100.0%` / `10000 BPS`)

| ISO3 | Primary Official Source | EthnicityID | Share (%) | BPS | NamingPoolID | HeritageLangID |
| :--- | :--- | :--- | ---: | ---: | :--- | :--- |
| **`USA`** | U.S. Census Bureau 2020 (mutually exclusive race/Hispanic origin) | `anglo_euro_american` | 57.8% | 5780 | `anglo` | `english` |
| | | `hispanic_latino` | 18.7% | 1870 | `hispanic` | `spanish` |
| | | `african_american` | 12.1% | 1210 | `african_american` | `english` |
| | | `mixed_draw` *(2+ races)* | 4.1% | 410 | *(two-parent blend)* | *(parental)* |
| | | `east_asian_american` | 2.2% | 220 | `chinese` / `korean` | `mandarin` |
| | | `se_asian_american` | 2.2% | 220 | `filipino` / `vietnamese` | `local_national:PHL` |
| | | `south_asian_american` | 1.6% | 160 | `north_indian` | `hindi_urdu` |
| | | `native_pacific_american` | 1.3% | 130 | `anglo` / `pacific` | `english` |
| **`DEU`** | Destatis Mikrozensus 2024 (`30.4%` migration background) | `german` | 69.6% | 6960 | `germanic` | `german` |
| | | `eu_west_south_diaspora` | 5.2% | 520 | `italian` / `french` | `italian` |
| | | `balkan_se_euro_diaspora` | 4.6% | 460 | `balkan_slavic` | `local_national:SRB` |
| | | `turkish` | 3.6% | 360 | `turkish` | `turkish` |
| | | `levantine_arab` *(incl. Syrian)* | 3.2% | 320 | `mena` | `arabic` |
| | | `polish` | 2.8% | 280 | `west_slavic` | `polish` |
| | | `russian_aussiedler` | 2.4% | 240 | `east_slavic` | `russian` |
| | | `ukrainian` | 1.8% | 180 | `east_slavic` | `local_national:UKR` |
| | | `global_other_diaspora` | 6.8% | 680 | `south_asian` / `west_african` | `english` |
| **`JPN`** | Japan ISA / e-Stat (Dec 2024; `3.1%` foreign residents) | `japanese` | 96.9% | 9690 | `japanese` | `japanese` |
| | | `han_chinese` | 0.7% | 70 | `chinese` | `mandarin` |
| | | `vietnamese_kinh` | 0.5% | 50 | `vietnamese` | `vietnamese` |
| | | `korean` *(incl. Zainichi)* | 0.4% | 40 | `korean` | `korean` |
| | | `filipino_tagalog` | 0.3% | 30 | `filipino` | `local_national:PHL` |
| | | `brazilian_nikkei` | 0.2% | 20 | `lusophone` | `portuguese` |
| | | `asian_global_other` | 1.0% | 100 | `south_asian` / `anglo` | `english` |
| **`SGP`** | SingStat Population in Brief (June 2024 Resident CMIO; *note: ~30% non-resident workforce for coworker/expat pools*) | `chinese_singaporean` | 74.0% | 7400 | `singaporean_chinese` | `mandarin` |
| | | `malay` | 13.5% | 1350 | `malay_indonesian` | `indonesian_malay` |
| | | `tamil_south_indian` | 9.0% | 900 | `south_indian` | `local_national:TAM` |
| | | `eurasian_other_sgp` | 3.5% | 350 | `anglo` / `filipino` | `english` |
| **`TUR`** | CIA World Factbook / demographic surveys *(Turkey census omits ethnicity)* | `turkish` | 74.0% | 7400 | `turkish` | `turkish` |
| | | `kurdish` *(incl. Zaza)* | 19.0% | 1900 | `kurdish` | `local_national:KUR` |
| | | `levantine_arab` | 4.0% | 400 | `mena` | `arabic` |
| | | `caucasus_balkan_tur` | 3.0% | 300 | `caucasus` | `turkish` |
| **`NGA`** | CIA World Factbook / NDHS estimates *(NPC omits ethnic tabulations)* | `hausa_fulani` | 30.0% | 3000 | `nigerian_hausa` | `local_national:HAU` |
| | | `yoruba` | 21.0% | 2100 | `nigerian_yoruba` | `local_national:YOR` |
| | | `middle_belt_nigerian` *(Tiv/Kanuri/Nupe)* | 19.0% | 1900 | `nigerian_hausa` | `english` |
| | | `igbo` | 18.0% | 1800 | `nigerian_igbo` | `local_national:IBO` |
| | | `ijaw_niger_delta` *(Ijaw/Edo/Ibibio)* | 12.0% | 1200 | `nigerian_igbo` | `english` |

---

### 2.3 Top 36 Flagship High-Birth & High-Diversity Nations — Curated Census Tables (`100.0%` Each)

Every row below sums strictly to `100.0%` (`10000 BPS`) and specifies the exact primary statistical authority:

| ISO3 | Primary Source | Ethnic / Origin Composition (`EthnicityID`: `%` -> `NamingPoolID` / `HeritageLangID`) |
| :--- | :--- | :--- |
| **`RUS`** | Rosstat 2021 Census (declared base) | `russian` `80.9%` (`east_slavic`/`russian`), `volga_tatar` `3.6%` (`volga_tatar`/`turkish`), `chechen` `1.3%` (`north_caucasus`/`local_national:RUS_NC`), `bashkir` `1.2%` (`volga_tatar`/`turkish`), `chuvash` `0.8%` (`volga_tatar`/`russian`), `avar_dagestani` `0.8%` (`north_caucasus`/`local_national:RUS_NC`), `armenian` `0.7%` (`caucasus`/`local_national:ARM`), `ukrainian` `0.7%` (`east_slavic`/`local_national:UKR`), `other_peoples_russia` `10.0%` (Yakut/Buryat/Ossetian/Central Asian: `central_asian_turkic`/`russian`) |
| **`IND`** | Census of India 2011 (ethno-linguistic) | `hindi_north_indian` `43.6%` (`north_indian`/`hindi_urdu`), `bengali_indian` `8.0%` (`north_indian`/`local_national:BGD`), `marathi` `6.9%` (`north_indian`/`hindi_urdu`), `telugu` `6.7%` (`south_indian`/`local_national:IND_DR`), `tamil_south_indian` `5.7%` (`south_indian`/`local_national:TAM`), `gujarati` `4.6%` (`north_indian`/`hindi_urdu`), `urdu_indian_muslim` `4.2%` (`south_asian_muslim`/`hindi_urdu`), `kannada` `3.6%` (`south_indian`/`local_national:IND_DR`), `odia` `3.1%` (`north_indian`/`hindi_urdu`), `malayali` `2.9%` (`south_indian`/`local_national:IND_DR`), `punjabi_indian` `2.7%` (`north_indian`/`hindi_urdu`), `other_indian_regional` `8.0%` (`north_indian`/`hindi_urdu`) |
| **`CHN`** | NBS 2020 7th National Census | `han_chinese` `91.1%` (`chinese`/`mandarin`), `zhuang` `1.4%` (`chinese`/`thai`), `uyghur` `0.8%` (`central_asian_turkic`/`turkish`), `hui` `0.8%` (`chinese`/`mandarin`), `miao` `0.8%` (`chinese`/`mandarin`), `manchu` `0.7%` (`chinese`/`mandarin`), `yi` `0.7%` (`chinese`/`mandarin`), `tibetan` `0.5%` (`mongolian`/`local_national:TIB`), `mongol` `0.5%` (`mongolian`/`local_national:MNG`), `other_chinese_minorities` `2.7%` (`chinese`/`mandarin`) |
| **`IDN`** | BPS 2010 Ethnic Census | `javanese` `40.2%` (`malay_indonesian`/`indonesian_malay`), `sundanese` `15.5%` (`malay_indonesian`/`indonesian_malay`), `batak` `3.6%` (`malay_indonesian`/`indonesian_malay`), `madurese` `3.0%` (`malay_indonesian`/`indonesian_malay`), `betawi` `2.9%` (`malay_indonesian`/`indonesian_malay`), `minangkabau` `2.7%` (`malay_indonesian`/`indonesian_malay`), `buginese` `2.7%` (`malay_indonesian`/`indonesian_malay`), `malay` `2.3%` (`malay_indonesian`/`indonesian_malay`), `indonesian_chinese` `1.2%` (`chinese`/`mandarin`), `other_nusantara` `25.9%` (`malay_indonesian`/`indonesian_malay`) |
| **`BRA`** | IBGE 2022 Census (`cor ou raça`) | `pardo_brazilian` `45.3%` (`lusophone`/`portuguese`), `euro_brazilian` `43.5%` (`lusophone`/`portuguese`), `afro_brazilian` `10.2%` (`lusophone`/`portuguese`), `indigenous_brazilian` `0.6%` (`lusophone`/`portuguese`), `nikkei_asian_brazilian` `0.4%` (`japanese`/`portuguese`) |
| **`PAK`** | PBS 2023 Census (mother tongue) | `punjabi_pakistani` `37.0%` (`south_asian_muslim`/`hindi_urdu`), `pashtun` `18.2%` (`persian`/`persian`), `sindhi` `14.3%` (`south_asian_muslim`/`hindi_urdu`), `saraiki` `12.0%` (`south_asian_muslim`/`hindi_urdu`), `muhajir_urdu` `9.3%` (`south_asian_muslim`/`hindi_urdu`), `baloch` `3.4%` (`persian`/`persian`), `other_pakistani` `5.8%` (`south_asian_muslim`/`hindi_urdu`) |
| **`BGD`** | BBS 2022 Census | `bengali` `99.0%` (`south_asian_muslim`/`local_national:BGD`), `indigenous_cht_bgd` `1.0%` (`thai_khmer_lao`/`local_national:BGD`) |
| **`ETH`** | CSA Census / CIA World Factbook | `oromo` `35.8%` (`horn_of_africa`/`local_national:ETH`), `amhara` `24.1%` (`horn_of_africa`/`local_national:ETH`), `somali` `7.2%` (`horn_of_africa`/`local_national:SOM`), `tigray` `5.7%` (`horn_of_africa`/`local_national:ETH`), `sidama` `4.1%` (`horn_of_africa`/`local_national:ETH`), `other_ethiopian` `23.1%` (`horn_of_africa`/`local_national:ETH`) |
| **`COD`** | CIA World Factbook / UN Demographic estimates | `luba` `18.0%` (`central_african`/`swahili`), `mongo` `17.0%` (`central_african`/`french`), `kongo` `12.0%` (`central_african`/`french`), `mangbetu_azande` `10.0%` (`central_african`/`french`), `other_congolese_bantu` `43.0%` (`central_african`/`swahili`) |
| **`MEX`** | INEGI 2020 Census + ENADID | `mestizo_mexican` `62.0%` (`hispanic`/`spanish`), `indigenous_mexican` `21.5%` (`mesoamerican_indigenous`/`spanish`), `euro_mexican` `14.5%` (`hispanic`/`spanish`), `afro_mexican` `2.0%` (`hispanic`/`spanish`) |
| **`PHL`** | PSA 2020 Census | `filipino_tagalog` `26.0%` (`filipino`/`local_national:PHL`), `visayan_cebuano` `22.3%` (`filipino`/`local_national:PHL`), `ilocano` `8.0%` (`filipino`/`local_national:PHL`), `hiligaynon` `7.9%` (`filipino`/`local_national:PHL`), `bikol` `6.5%` (`filipino`/`local_national:PHL`), `moro_filipino` `5.5%` (`malay_indonesian`/`local_national:PHL`), `waray` `3.8%` (`filipino`/`local_national:PHL`), `other_filipino` `20.0%` (`filipino`/`local_national:PHL`) |
| **`VNM`** | GSO 2019 Census | `vietnamese_kinh` `85.3%` (`vietnamese`/`vietnamese`), `tay_thai_vnm` `3.8%` (`thai_khmer_lao`/`thai`), `muong` `1.5%` (`vietnamese`/`vietnamese`), `hmong` `1.5%` (`thai_khmer_lao`/`vietnamese`), `khmer_vnm` `1.3%` (`thai_khmer_lao`/`local_national:KHM`), `hoa_chinese` `0.8%` (`chinese`/`mandarin`), `other_vnm_highland` `5.8%` (`vietnamese`/`vietnamese`) |
| **`EGY`** | CAPMAS / CIA World Factbook | `egyptian_arab` `89.5%` (`mena`/`arabic`), `coptic_egyptian` `9.5%` (`mena`/`arabic`), `nubian_bedouin_amazigh` `0.6%` (`mena`/`arabic`), `levant_sudan_resident` `0.4%` (`mena`/`arabic`) |
| **`IRN`** | CIA World Factbook / SCI-anchored | `persian` `61.0%` (`persian`/`persian`), `azerbaijani` `16.0%` (`turkish`/`turkish`), `kurdish` `10.0%` (`kurdish`/`persian`), `lur` `6.0%` (`persian`/`persian`), `baloch` `2.0%` (`persian`/`persian`), `arab_iranian` `2.0%` (`mena`/`arabic`), `turkmen_turkic` `2.0%` (`central_asian_turkic`/`turkish`), `caspian_armenian_other` `1.0%` (`persian`/`persian`) |
| **`GBR`** | ONS / NRS / NISRA 2021–2022 UK Census | `british_white` `74.4%` (`anglo`/`english`), `irish_other_european` `7.3%` (`anglo`/`polish`), `british_indian` `3.1%` (`north_indian`/`hindi_urdu`), `mixed_draw` `2.9%` *(2-parent blend)*, `british_pakistani` `2.7%` (`south_asian_muslim`/`hindi_urdu`), `black_african_uk` `2.5%` (`nigerian_yoruba`/`english`), `british_bangladeshi` `1.1%` (`south_asian_muslim`/`local_national:BGD`), `black_caribbean_uk` `1.0%` (`caribbean`/`english`), `chinese_arab_other_uk` `5.0%` (`chinese`/`mandarin`) |
| **`FRA`** | INSEE 2023/2024 (immigrants & descendants; ethnic census barred by 1978 law) | `french_metropolitan` `73.0%` (`french`/`french`), `euro_origin_france` `9.5%` (`lusophone`/`italian`/`spanish`), `maghrebi_origin` `7.5%` (`mena`/`arabic`), `ssa_origin_france` `4.5%` (`west_african_francophone`/`french`), `turkish_mena_origin` `2.5%` (`turkish`/`turkish`), `asian_overseas_other` `3.0%` (`vietnamese`/`chinese`/`french`) |
| **`ITA`** | ISTAT 2024 resident registry | `italian` `90.9%` (`italian`/`italian`), `romanian` `1.8%` (`romanian`/`local_national:ROU`), `albanian` `0.7%` (`albanian`/`local_national:ALB`), `maghrebi_origin` `0.7%` (`mena`/`arabic`), `han_chinese` `0.5%` (`chinese`/`mandarin`), `ukrainian` `0.5%` (`east_slavic`/`local_national:UKR`), `global_diaspora_ita` `4.9%` (`filipino`/`south_asian`/`hispanic`) |
| **`ESP`** | INE 2024 (`18.2%` foreign-born + autonomous regions) | `castilian_spanish` `66.8%` (`hispanic`/`spanish`), `catalan_valencian` `10.5%` (`hispanic`/`spanish`), `latam_origin_spain` `8.2%` (`hispanic`/`spanish`), `galician_basque` `4.5%` (`hispanic`/`spanish`), `maghrebi_origin` `2.4%` (`mena`/`arabic`), `romanian` `1.2%` (`romanian`/`local_national:ROU`), `other_eu_global_esp` `6.4%` (`anglo`/`germanic`/`chinese`) |
| **`POL`** | GUS NSP 2021 + 2024 PESEL UKR resident cohort | `polish` `93.5%` (`west_slavic`/`polish`), `ukrainian` `3.5%` (`east_slavic`/`local_national:UKR`), `silesian` `1.5%` (`west_slavic`/`polish`), `kashubian` `0.5%` (`west_slavic`/`polish`), `german` `0.4%` (`germanic`/`german`), `belarusian_other` `0.6%` (`east_slavic`/`russian`) |
| **`UKR`** | Ukrstat 2001 Census *(only full census; post-2022 shift noted in docs)* | `ukrainian` `77.8%` (`east_slavic`/`local_national:UKR`), `russian` `17.3%` (`east_slavic`/`russian`), `belarusian` `0.6%` (`east_slavic`/`russian`), `crimean_tatar` `0.5%` (`volga_tatar`/`turkish`), `moldovan_romanian` `0.5%` (`romanian`/`local_national:ROU`), `bulgarian_hungarian` `0.4%` (`balkan_slavic`/`local_national:BGR`), `polish_jewish_other` `2.9%` (`west_slavic`/`local_national:UKR`) |
| **`CAN`** | Statistics Canada 2021 Census | `anglo_euro_canadian` `53.0%` (`anglo`/`english`), `quebecois_french` `16.8%` (`french`/`french`), `south_asian_canadian` `7.1%` (`north_indian`/`hindi_urdu`), `indigenous_canadian` `5.0%` (`anglo`/`english`), `chinese_canadian` `4.7%` (`chinese`/`mandarin`), `black_canadian` `4.3%` (`caribbean`/`nigerian_yoruba`/`english`), `filipino_canadian` `2.6%` (`filipino`/`local_national:PHL`), `arab_canadian` `1.9%` (`mena`/`arabic`), `latam_canadian` `1.6%` (`hispanic`/`spanish`), `other_asian_global_can` `3.0%` (`korean`/`vietnamese`/`persian`) |
| **`AUS`** | ABS 2021 Census (mutually exclusive normalized) | `anglo_celtic_australian` `57.2%` (`anglo`/`english`), `continental_euro_aus` `15.8%` (`italian`/`greek`/`germanic`), `chinese_australian` `5.5%` (`chinese`/`mandarin`), `indian_australian` `3.8%` (`north_indian`/`hindi_urdu`), `indigenous_australian` `3.8%` (`anglo`/`english`), `se_asian_australian` `2.0%` (`filipino`/`vietnamese`), `levantine_arab` `1.8%` (`mena`/`arabic`), `maori_pasifika` `1.5%` (`pacific`/`english`), `other_asia_global_aus` `8.6%` (`korean`/`south_asian_muslim`/`english`) |
| **`ZAF`** | Stats SA 2022 Census | `other_black_zaf` *(Pedi/Tswana/Sotho/Tsonga)* `40.7%` (`southern_african`/`english`), `zulu` `24.4%` (`southern_african`/`local_national:ZAF_ZU`), `xhosa` `16.3%` (`southern_african`/`local_national:ZAF_XH`), `coloured_zaf` `8.2%` (`dutch_flemish`/`dutch`), `afrikaner` `4.4%` (`dutch_flemish`/`dutch`), `anglo_south_african` `2.9%` (`anglo`/`english`), `indian_south_african` `2.7%` (`south_indian`/`english`), `other_zaf` `0.4%` (`southern_african`/`english`) |
| **`KEN`** | KNBS 2019 Census | `kikuyu` `17.1%` (`east_south_african`/`swahili`), `luhya` `14.4%` (`east_south_african`/`swahili`), `kalenjin` `13.4%` (`east_south_african`/`swahili`), `luo` `10.7%` (`east_south_african`/`swahili`), `kamba` `9.8%` (`east_south_african`/`swahili`), `somali` `5.8%` (`horn_of_africa`/`local_national:SOM`), `kisii` `5.7%` (`east_south_african`/`swahili`), `mijikenda` `5.2%` (`east_south_african`/`swahili`), `meru` `4.2%` (`east_south_african`/`swahili`), `other_kenyan` `13.7%` (`east_south_african`/`swahili`) |
| **`MYS`** | DOSM 2024 (`90.0%` Citizens + `10.0%` Non-Citizens) | `malay` `52.3%` (`malay_indonesian`/`indonesian_malay`), `malaysian_chinese` `20.2%` (`singaporean_chinese`/`mandarin`), `borneo_orang_asli_bumi` `11.1%` (`malay_indonesian`/`indonesian_malay`), `non_citizen_worker_mys` `10.0%` (`malay_indonesian`/`south_asian_muslim`), `tamil_south_indian` `5.8%` (`south_indian`/`local_national:TAM`), `other_citizen_mys` `0.6%` (`malay_indonesian`/`indonesian_malay`) *(Citizen-only shares: Malay `58.1%`, Other Bumiputera `12.3%`, Chinese `22.4%`, Indian `6.5%`, Other `0.7%`)* |
| **`KAZ`** | Kazakhstan Bureau of National Statistics 2024 | `kazakh` `71.0%` (`central_asian_turkic`/`local_national:KAZ`), `russian` `14.9%` (`east_slavic`/`russian`), `uzbek` `3.3%` (`central_asian_turkic`/`local_national:UZB`), `ukrainian` `1.9%` (`east_slavic`/`russian`), `uyghur` `1.5%` (`central_asian_turkic`/`turkish`), `german` `1.1%` (`germanic`/`german`), `volga_tatar` `1.1%` (`volga_tatar`/`russian`), `other_kaz` `5.2%` (`korean`/`turkish`/`russian`) |
| **`BEL`** | Statbel 2024 (population by origin) | `flemish_belgian` `36.5%` (`dutch_flemish`/`dutch`), `walloon_belgian` `27.0%` (`french`/`french`), `eu_origin_belgium` `15.5%` (`italian`/`french`/`west_slavic`), `maghrebi_origin` `6.5%` (`mena`/`arabic`), `congolese_ssa_origin` `4.5%` (`central_african`/`french`), `turkish` `3.0%` (`turkish`/`turkish`), `other_non_eu_bel` `7.0%` (`mena`/`south_asian`/`french`) |
| **`CHE`** | Swiss FSO 2023/2024 (permanent residents) | `swiss_german` `47.5%` (`germanic`/`german`), `eu_efta_resident_che` `18.5%` (`italian`/`germanic`/`lusophone`), `swiss_french` `17.5%` (`french`/`french`), `swiss_italian` `6.0%` (`italian`/`italian`), `balkan_turkish_che` `5.5%` (`albanian`/`balkan_slavic`/`turkish`), `global_non_eu_che` `4.5%` (`anglo`/`south_asian`/`english`), `romansh` `0.5%` (`germanic`/`german`) |
| **`ISR`** | Israel CBS 2024 | `israeli_jewish` `73.2%` (`hebrew_israeli`/`local_national:ISR`), `israeli_arab` `21.1%` (`mena`/`arabic`), `non_arab_other_isr` `4.1%` (`east_slavic`/`hebrew_israeli`), `druze` `1.6%` (`mena`/`arabic`) |
| **`ARE`** | UAE FCSC / UN / Demographic Estimates *(GCC Resident Pool; Citizen-Only = `100%` `emirati_arab`)* | `indian_expat` `38.0%` (`south_indian`/`north_indian`/`hindi_urdu`), `pakistani_expat` `16.5%` (`south_asian_muslim`/`hindi_urdu`), `emirati_arab` `11.5%` (`mena`/`arabic`), `other_western_iran_expat` `10.8%` (`anglo`/`persian`/`english`), `egyptian_levant_arab` `10.0%` (`mena`/`arabic`), `bangladeshi_expat` `7.2%` (`south_asian_muslim`/`local_national:BGD`), `filipino_expat` `6.0%` (`filipino`/`local_national:PHL`) |
| **`SAU`** | GASTAT 2022 Census (`58.4%` Citizens, `41.6%` Non-Saudi Residents) | `saudi_arab` `58.4%` (`mena`/`arabic`), `non_saudi_arab` `15.8%` (`mena`/`arabic`), `south_asian_expat` `14.5%` (`south_asian_muslim`/`north_indian`/`hindi_urdu`), `other_expat_sau` `5.8%` (`horn_of_africa`/`english`), `se_asian_expat` `5.5%` (`filipino`/`malay_indonesian`) |
| **`QAT`** | Qatar PSA / UN / Demographic Estimates *(GCC Resident Pool; Citizen-Only = `100%` `qatari_arab`)* | `indian_expat` `21.8%` (`south_indian`/`north_indian`/`hindi_urdu`), `other_arab_global_qat` `21.2%` (`mena`/`anglo`/`east_south_african`), `bangladeshi_expat` `12.5%` (`south_asian_muslim`/`local_national:BGD`), `nepali_expat` `12.5%` (`north_indian`/`hindi_urdu`), `qatari_arab` `10.5%` (`mena`/`arabic`), `egyptian_arab` `9.4%` (`mena`/`arabic`), `filipino_expat` `7.4%` (`filipino`/`local_national:PHL`), `pakistani_expat` `4.7%` (`south_asian_muslim`/`hindi_urdu`) |
| **`PER`** | INEI 2017 Census (self-ID) | `mestizo_peruvian` `60.2%` (`hispanic`/`spanish`), `quechua` `22.3%` (`andean_indigenous`/`spanish`), `euro_peruvian` `5.9%` (`hispanic`/`spanish`), `amazonian_nikkei_other` `5.6%` (`andean_indigenous`/`japanese`/`spanish`), `afro_peruvian` `3.6%` (`hispanic`/`spanish`), `aymara` `2.4%` (`andean_indigenous`/`spanish`) |
| **`BOL`** | INE 2012/2024 Indigenous Census + sociological Mestizo split | `mestizo_bolivian` `54.0%` (`hispanic`/`spanish`), `quechua` `21.0%` (`andean_indigenous`/`spanish`), `aymara` `16.0%` (`andean_indigenous`/`spanish`), `euro_bolivian` `4.8%` (`hispanic`/`spanish`), `lowland_indigenous_bol` `4.0%` (`andean_indigenous`/`spanish`), `afro_bolivian` `0.2%` (`hispanic`/`spanish`) |
| **`COL`** | DANE 2018 Census + non-ethnic split | `mestizo_colombian` `50.0%` (`hispanic`/`spanish`), `euro_colombian` `36.3%` (`hispanic`/`spanish`), `afro_colombian` `9.3%` (`hispanic`/`spanish`), `indigenous_colombian` `4.4%` (`andean_indigenous`/`spanish`) |
| **`GTM`** | INE 2018 Census | `ladino_mestizo` `56.0%` (`hispanic`/`spanish`), `maya` `41.7%` (`mesoamerican_indigenous`/`spanish`), `xinka` `1.8%` (`mesoamerican_indigenous`/`spanish`), `garifuna_other` `0.5%` (`caribbean`/`spanish`) |

---

### 2.4 Remaining 144 Sovereign Nations — Complete `186/186` Regional Typology & Overrides

Every remaining country in `internal/storage/fullearth.go` (`42 curated + 144 typology-mapped = 186/186`) is assigned to one of **12 clean empirical macro-typologies**, with explicit primary-source overrides for notable multi-ethnic states so zero country falls back to a broken default:

| # | Macro-Typology ID | Default Template (`sum = 100%`) | Covered ISO3 Codes (Count) | Key Per-Country Empirical Overrides (`v0.19.2`) |
| ---: | :--- | :--- | :--- | :--- |
| 1 | **`euro_nordic_west`** | National Majority `82%` + EU Neighbors `8%` + MENA/Global Diaspora `10%` | `AUT`, `NLD`, `SWE`, `NOR`, `FIN`, `DNK`, `ISL`, `IRL`, `PRT`, `LUX`, `AND`, `LIE`, `MCO`, `SMR`, `MLT` **(15)** | `LUX` (`53%` Lux., `47%` foreign: Portuguese `14%`/French/EU); `MCO` (`22%` Monégasque, `78%` French/Italian/Global); `NLD` (`74%` Dutch, `26%` Turkish/Moroccan/Surinamese/Indonesian/EU); `SWE` (`74%` Swedish, `26%` Syrian/Finnish/Iraqi/Balkan/Other); `AUT` (`73%` Austrian, `27%` German/Balkan/Turkish); `FIN` (`90%` Finnish, `5%` Swedish-Finn, `5%` Global) |
| 2 | **`euro_central_east_baltic`** | National Majority `86%` + Regional Minority `10%` + Roma/Other `4%` | `CZE`, `SVK`, `HUN`, `ROU`, `MDA`, `BGR`, `EST`, `LVA`, `LTU`, `BLR` **(10)** | `EST` (`68%` Estonian, `22%` Russian, `10%` Ukrainian/Other); `LVA` (`63%` Latvian, `24%` Russian, `13%` Belarusian/Ukrainian/Polish); `LTU` (`85%` Lithuanian, `6.5%` Polish, `5%` Russian); `SVK` (`84%` Slovak, `8%` Hungarian, `8%` Roma/Other); `ROU` (`89%` Romanian, `6%` Hungarian, `3.4%` Roma); `BGR` (`85%` Bulgarian, `8.4%` Turkish, `4.4%` Roma); `MDA` (`82%` Moldovan/Romanian, `6%` Ukrainian, `4.6%` Gagauz, `4%` Russian); `BLR` (`85%` Belarusian, `7.5%` Russian, `3.1%` Polish) |
| 3 | **`euro_balkan_caucasus`** | National Majority `82%` + Neighboring Balkan/Caucasus Minorities `18%` | `GRC`, `CYP`, `SRB`, `HRV`, `SVN`, `BIH`, `MNE`, `MKD`, `ALB`, `GEO`, `ARM`, `AZE` **(12)** | `BIH` (`50.1%` Bosniak, `30.8%` Serb, `15.4%` Croat, `3.7%` Other); `MKD` (`58.4%` Macedonian, `24.3%` Albanian, `3.9%` Turkish, `13.4%` Roma/Serb/Other); `MNE` (`41.1%` Montenegrin, `32.9%` Serb, `9.5%` Bosniak, `5.0%` Albanian); `CYP` (`72%` Greek Cypriot, `20%` Turkish Cypriot, `8%` EU/Global); `GEO` (`86.8%` Georgian, `6.3%` Azerbaijani, `4.5%` Armenian); `ARM` (`98.1%` Armenian, `1.9%` Yazidi/Other); `AZE` (`91.6%` Azerbaijani, `2.0%` Lezgian, `1.3%` Russian, `1.3%` Talysh) |
| 4 | **`east_central_asia`** | National Majority `85%` + Regional Turkic/Slavic/Chinese Minorities `15%` | `KOR`, `PRK`, `TWN`, `HKG`, `MAC`, `MNG`, `UZB`, `KGZ`, `TJK`, `TKM` **(10)** | `KOR` (`95.1%` Korean, `4.9%` Chinese/Vietnamese/Thai/Global); `PRK` (`99.5%` Korean); `TWN` (`95%` Han Taiwanese, `2.5%` Austronesian Indigenous, `2.5%` SE Asian); `HKG` (`91.6%` Chinese, `2.7%` Filipino, `1.9%` Indonesian, `3.8%` South Asian/Western); `UZB` (`84.5%` Uzbek, `4.8%` Tajik, `2.4%` Kazakh, `2.1%` Russian, `2.2%` Karakalpak); `KGZ` (`74%` Kyrgyz, `14.8%` Uzbek, `4.9%` Russian); `TJK` (`86%` Tajik, `11%` Uzbek); `MNG` (`95%` Khalkha/Mongol, `3.8%` Kazakh) |
| 5 | **`south_se_asia_multi`** | National Majority `75%` + Regional Ethnolinguistic Minorities `25%` | `THA`, `MMR`, `KHM`, `LAO`, `BRN`, `TLS`, `LKA`, `NPL`, `BTN`, `MDV`, `AFG` **(11)** | `LKA` (`74.9%` Sinhalese, `15.4%` Tamil, `9.2%` Sri Lankan Moor); `AFG` (`42%` Pashtun, `27%` Tajik, `9%` Hazara, `9%` Uzbek, `13%` Aimak/Turkmen/Baloch); `MMR` (`68%` Bamar, `9%` Shan, `7%` Karen, `4%` Rakhine, `12%` Kachin/Chin/Mon/Other); `NPL` (`30%` Khas Arya, `28%` Janajati/Hill, `25%` Madhesi/Terai, `17%` Dalit/Muslim/Other); `THA` (`80%` Thai/Isan, `14%` Thai-Chinese, `4%` Malay, `2%` Hill/Khmer); `BRN` (`67%` Malay, `10%` Chinese, `23%` Expat/Other); `LAO` (`53%` Lao, `11%` Khmu, `9%` Hmong, `27%` Other); `KHM` (`95.8%` Khmer, `2.4%` Cham, `1.8%` Chinese/Other) |
| 6 | **`gcc_monarchy_expat`** | Citizen Gulf Arab `35%` + South Asian Expat `38%` + Non-Gulf Arab `17%` + SE Asian/Other `10%` *(Citizen-Only = `100%` National Arab)* | `KWT`, `OMN`, `BHR` **(3)** | `KWT` (`30%` Kuwaiti, `35%` South Asian, `28%` Non-Kuwaiti Arab, `7%` Filipino/Other); `BHR` (`47%` Bahraini, `38%` South Asian, `10%` Other Arab, `5%` Filipino/Other); `OMN` (`57%` Omani, `34%` South Asian, `6%` Arab/African, `3%` Filipino/Other) |
| 7 | **`mena_levant_maghreb`** | Arab Majority `78%` + Amazigh/Kurdish/Minority `22%` | `JOR`, `LBN`, `IRQ`, `SYR`, `YEM`, `PSE`, `MAR`, `DZA`, `TUN`, `LBY`, `SDN`, `MRT` **(12)** | `IRQ` (`76%` Iraqi Arab, `17%` Kurdish, `7%` Turkmen/Assyrian/Other); `SYR` (`74%` Syrian Arab, `10%` Kurdish, `16%` Alawite/Druze/Armenian/Circassian/Turkmen); `MAR` (`67%` Moroccan Arab, `31%` Amazigh/Berber, `2%` Sahrawi/Sub-Saharan); `DZA` (`73%` Algerian Arab, `26%` Amazigh/Kabyle, `1%` Other); `SDN` (`70%` Sudanese Arab, `30%` Fur/Beja/Nuba/Nubian); `MRT` (`40%` Haratin, `30%` Beydan Arab-Berber, `30%` Fulani/Soninke/Wolof); `JOR`/`LBN` (`93–95%` Levantine Arab + `5–7%` Armenian/Circassian/Kurdish) |
| 8 | **`latam_southern_cone`** | European-Descendant `72%` + Mestizo `24%` + Indigenous/Afro `4%` | `ARG`, `URY`, `CHL`, `CRI` **(4)** | `ARG` (`80%` Euro-Argentine [Italian/Spanish], `17%` Mestizo, `2.4%` Indigenous, `0.6%` Afro-Argentine); `URY` (`87.7%` Euro-Uruguayan, `8.1%` Afro-Uruguayan, `4.2%` Indigenous/Mestizo); `CHL` (`53%` Mestizo, `34%` Euro-Chilean, `12.8%` Mapuche/Indigenous); `CRI` (`65.8%` Euro/Castizo, `18%` Mestizo, `8%` Afro-Caribbean/Mulatto, `2.4%` Indigenous, `5.8%` Nicaraguan/Other) |
| 9 | **`latam_mestizo_multi`** | Mestizo `68%` + European `14%` + Indigenous `10%` + Afro-Descendant `8%` | `VEN`, `ECU`, `PRY`, `PAN`, `HND`, `SLV`, `NIC`, `DOM`, `CUB`, `PRI` **(10)** | `DOM` (`70%` Mixed/Mulatto-Mestizo, `16%` Afro-Dominican, `14%` Euro-Dominican); `CUB` (`64.1%` White, `26.6%` Mulatto/Mestizo, `9.3%` Afro-Cuban); `ECU` (`77.5%` Mestizo, `7.7%` Indigenous, `7.7%` Montubio, `4.8%` Afro-Ecuadorian, `2.3%` White); `PAN` (`65%` Mestizo, `12.3%` Indigenous, `9.2%` Afro-Panamanian, `13.5%` Mulatto/White); `PRI` (`75%` Puerto Rican Hispanic [mixed Taíno/Spanish/African], `15%` Afro-Puerto Rican, `10%` Other) |
| 10 | **`caribbean_guianas`** | Afro-Caribbean `82%` + Mixed/Indo-Caribbean `15%` + Other `3%` | `HTI`, `JAM`, `TTO`, `BHS`, `BRB`, `BLZ`, `GUY`, `SUR`, `LCA`, `GRD`, `ATG`, `VCT`, `DMA`, `KNA` **(14)** | `GUY` (`39.8%` Indo-Guyanese, `29.3%` Afro-Guyanese, `19.9%` Mixed, `10.5%` Amerindian, `0.5%` Other); `TTO` (`35.4%` Indo-Trinidadian, `34.2%` Afro-Trinidadian, `22.8%` Mixed/Dougla, `7.6%` Other); `SUR` (`27.4%` Hindustani/Indo, `21.7%` Maroon, `15.7%` Creole, `13.7%` Javanese, `13.4%` Mixed, `8.1%` Indigenous/Chinese); `BLZ` (`52.9%` Mestizo, `25.9%` Creole, `11.3%` Maya, `6.1%` Garifuna, `3.8%` Other); `HTI` (`95%` Afro-Haitian, `5%` Mixed); `JAM` (`92%` Afro-Jamaican, `8%` Mixed/Indo/Chinese) |
| 11 | **`oceania_pacific`** | Indigenous Pacific/Melanesian `85%` + Asian/European `15%` | `NZL`, `PNG`, `FJI`, `SLB`, `VUT`, `WSM`, `TON` **(7)** | `NZL` (Stats NZ 2023 normalized: `60.5%` NZ European, `16.5%` Māori, `15.5%` Asian [Chinese/Indian], `7.5%` Pasifika); `FJI` (`56.8%` iTaukei Fijian, `37.5%` Indo-Fijian, `5.7%` Rotuman/Other); `PNG` (`84%` Papuan, `15%` Melanesian Austronesian, `1%` Other); `WSM`/`TON` (`93–97%` Samoan/Tongan) |
| 12 | **`ssa_multi_ethnic`** | Regional Ethnolinguistic Majority/Clusters `100%` mapped to authentic West-Francophone, West-Anglo, Central, East/Swahili, Horn, Southern, Malagasy, or Island-Creole naming pools | `GHA`, `SEN`, `CIV`, `CMR`, `BEN`, `TGO`, `MLI`, `BFA`, `NER`, `TCD`, `GIN`, `SLE`, `LBR`, `GMB`, `CPV`, `COG`, `GAB`, `AGO`, `TZA`, `UGA`, `RWA`, `BDI`, `SSD`, `SOM`, `DJI`, `ZMB`, `ZWE`, `MOZ`, `MWI`, `BWA`, `NAM`, `SWZ`, `LSO`, `MDG`, `MUS`, `SYC` **(36)** | `GHA` (`45.7%` Akan, `18.5%` Mole-Dagbani, `12.8%` Ewe, `7.1%` Ga-Dangme, `15.9%` Other); `SEN` (`39.7%` Wolof, `27.5%` Fula/Pulaar, `16.0%` Serer, `16.8%` Mandinka/Jola); `MUS` (`67%` Indo-Mauritian, `28%` Afro-Creole, `3%` Sino-Mauritian, `2%` Franco-Mauritian); `CPV` (`71%` Cabo Verdean Creole, `28%` African, `1%` European); `DJI` (`60%` Somali Issa, `35%` Afar, `5%` Arab/French); `SOM` (`85%` Somali, `15%` Bantu/Benadiri); `NAM` (`50%` Ovambo, `9%` Kavango, `7%` Herero, `7%` Damara, `11%` Nama/Coloured/Baster, `6%` White Namibian, `10%` Other); `MDG` (`26%` Merina, `15%` Betsimisaraka, `12%` Betsileo, `47%` Coastal Malagasy); `UGA` (`16.5%` Baganda, `9.6%` Banyankole, `8.8%` Basoga, `65.1%` Bakiga/Iteso/Langi/Acholi/Other); `RWA`/`BDI` (`99%` Great Lakes Banyarwanda/Kirundi); `ZWE` (`82%` Shona, `14%` Ndebele, `4%` Other) |

*Coverage Verification:* `6 Core + 36 Curated Flagship + (15 + 10 + 12 + 10 + 11 + 3 + 12 + 4 + 10 + 14 + 7 + 36 = 144) = 186 / 186` exact ISO3 parity with `storage.DefaultFullEarthDataset()`.

---

## 3. Empirical Systemic Weight Adjustments

All adjustments below affect **demographics, naming, languages, and social-graph exposure** only. Zero adjustments touch `InnateAttributes` or performance ceilings.

### 3.1 City-Level Demographic Sub-Distributions (`CityEthnicityOverrides`)

Country-wide averages fail badly in geographically segmented or immigrant-gateway cities. `SampleBirthEthnicity(countryISO3, cityID, rng)` checks a curated `cityEthnicityOverrides` map (indexed by canonical `CityDefID`) before falling back to the national table:

| City (`CityDefID`) | Empirical Deviation from National Mean | Calibrated City Weights (`sum = 100%`) | Primary Anchor |
| :--- | :--- | :--- | :--- |
| **Lagos** (`modern:city:lagos`) | Southwest commercial hub: Yoruba majority + Igbo/Niger Delta migrants | `yoruba` `58%`, `igbo` `20%`, `ijaw_niger_delta` `11%`, `hausa_fulani` `7%`, `middle_belt_nigerian` `4%` | Lagos State / NDHS |
| **Kano** (`world:city:nga_kano`) | Northern Hausa-Fulani heartland | `hausa_fulani` `82%`, `middle_belt_nigerian` `10%`, `yoruba` `4%`, `igbo` `3%`, `ijaw_niger_delta` `1%` | NDHS / Northern Nigeria |
| **Enugu** (`world:city:nga_enugu`) | Southeast Igbo heartland | `igbo` `88%`, `ijaw_niger_delta` `6%`, `middle_belt_nigerian` `3%`, `yoruba` `2%`, `hausa_fulani` `1%` | NDHS / Southeast |
| **New York** (`modern:city:nyc`) | Gateway metro: high Hispanic, Black, Asian diversity | `anglo_euro_american` `30.9%`, `hispanic_latino` `28.3%`, `african_american` `20.2%`, `east_asian_american` `8.5%`, `south_asian_american` `4.8%`, `se_asian_american` `2.3%`, `mixed_draw` `4.0%`, `native_pacific_american` `1.0%` | U.S. Census 2020 (NYC) |
| **San Francisco** (`world:city:usa_san_francisco`) | High East/SE/South Asian concentration (`~34%` Asian) | `anglo_euro_american` `38.1%`, `east_asian_american` `21.5%`, `hispanic_latino` `15.6%`, `se_asian_american` `8.0%`, `south_asian_american` `4.5%`, `mixed_draw` `6.2%`, `african_american` `5.1%`, `native_pacific_american` `1.0%` | U.S. Census 2020 (SF) |
| **Miami** (`world:city:usa_miami`) | `70.2%` Hispanic/Latino majority | `hispanic_latino` `70.2%`, `anglo_euro_american` `14.0%`, `african_american` `11.9%`, `mixed_draw` `2.2%`, `east_asian_american` `0.8%`, `south_asian_american` `0.5%`, `native_pacific_american` `0.4%` | U.S. Census 2020 (Miami) |
| **Austin** (`modern:city:austin`) | `32.4%` Hispanic, growing South/East Asian tech hub | `anglo_euro_american` `47.0%`, `hispanic_latino` `32.4%`, `african_american` `6.9%`, `south_asian_american` `4.5%`, `east_asian_american` `3.5%`, `se_asian_american` `1.2%`, `mixed_draw` `3.8%`, `native_pacific_american` `0.7%` | U.S. Census 2020 (Austin) |
| **Berlin** (`modern:city:berlin`) | ~`39%` migration background (high Turkish, Polish, Arab, Russian/UKR) | `german` `61.0%`, `turkish` `7.5%`, `polish` `4.8%`, `levantine_arab` `5.2%`, `russian_aussiedler` `3.8%`, `ukrainian` `2.7%`, `balkan_se_euro_diaspora` `4.2%`, `eu_west_south_diaspora` `4.8%`, `global_other_diaspora` `6.0%` | Amt für Statistik Berlin-Brandenburg 2024 |
| **Frankfurt** (`modern:city:frankfurt`) | ~`57%` migration background (Germany's most international metro) | `german` `43.0%`, `turkish` `8.5%`, `balkan_se_euro_diaspora` `10.5%`, `eu_west_south_diaspora` `11.0%`, `levantine_arab` `6.5%`, `polish` `4.5%`, `russian_aussiedler` `3.0%`, `ukrainian` `2.5%`, `global_other_diaspora` `10.5%` | Destatis / Stadt Frankfurt 2024 |
| **Munich** (`world:city:deu_munich`) | ~`50%` migration background (high Balkan, Turkish, Italian, EU) | `german` `50.0%`, `balkan_se_euro_diaspora` `11.5%`, `eu_west_south_diaspora` `11.0%`, `turkish` `6.5%`, `levantine_arab` `4.5%`, `polish` `3.5%`, `ukrainian` `2.5%`, `russian_aussiedler` `2.5%`, `global_other_diaspora` `8.0%` | Statistisches Amt München 2024 |
| **Kazan** (`world:city:rus_kazan`) | Capital of Tatarstan: Tatar plurality/parity with Russians | `volga_tatar` `48.5%`, `russian` `46.5%`, `chuvash` `1.2%`, `bashkir` `0.8%`, `other_peoples_russia` `3.0%` | Rosstat 2021 (Kazan / Tatarstan) |
| **Moscow** (`world:city:rus_moscow`) | Capital: Russian majority + Tatar, Caucasus, Central Asian diaspora | `russian` `86.5%`, `volga_tatar` `2.0%`, `armenian` `1.4%`, `ukrainian` `1.1%`, `chechen` `0.6%`, `avar_dagestani` `0.6%`, `other_peoples_russia` `7.8%` | Rosstat 2021 (Moscow declared) |
| **Montreal** (`world:city:can_montreal`) | Francophone Quebec metro + Maghrebi/Haitian/Italian diaspora | `quebecois_french` `54.0%`, `anglo_euro_canadian` `16.0%`, `arab_canadian` `7.5%`, `black_canadian` `7.5%`, `latam_canadian` `4.5%`, `chinese_canadian` `3.5%`, `south_asian_canadian` `3.0%`, `filipino_canadian` `1.5%`, `indigenous_canadian` `1.0%`, `other_asian_global_can` `1.5%` | Statistics Canada 2021 (CMA) |
| **Brussels** (`world:city:bel_brussels`) | ~`76%` foreign-origin metro (`Statbel` 2024) | `walloon_belgian` `19.0%`, `flemish_belgian` `6.0%`, `eu_origin_belgium` `29.0%`, `maghrebi_origin` `18.5%`, `congolese_ssa_origin` `9.5%`, `turkish` `6.5%`, `other_non_eu_bel` `11.5%` | Statbel 2024 (Brussels-Capital) |
| **Geneva** (`world:city:che_geneva`) | Romandie + `41%` foreign residents | `swiss_french` `48.0%`, `eu_efta_resident_che` `31.0%`, `swiss_german` `5.5%`, `swiss_italian` `2.5%`, `balkan_turkish_che` `4.5%`, `global_non_eu_che` `8.5%` | FSO / OCSTAT 2024 |
| **Cape Town** (`world:city:zaf_cape_town`) | Western Cape: Coloured plurality + Xhosa + White | `coloured_zaf` `42.0%`, `xhosa` `37.5%`, `afrikaner` `8.5%`, `anglo_south_african` `7.5%`, `other_black_zaf` `2.5%`, `indian_south_african` `1.5%`, `other_zaf` `0.5%` | Stats SA 2022 (Cape Town) |
| **London** (`world:city:gbr_london`) | Global metropolis (`36.8%` White British in 2021 ONS) | `british_white` `36.8%`, `irish_other_european` `17.0%`, `black_african_uk` `7.9%`, `british_indian` `7.5%`, `mixed_draw` `5.7%`, `british_bangladeshi` `3.7%`, `black_caribbean_uk` `3.9%`, `british_pakistani` `3.3%`, `chinese_arab_other_uk` `14.2%` | ONS 2021 Census (Greater London) |
| **Istanbul** (`modern:city:istanbul`) | National gateway: Turkish + Kurdish + Arab + Balkan/Caucasus | `turkish` `72.0%`, `kurdish` `18.5%`, `levantine_arab` `5.5%`, `caucasus_balkan_tur` `4.0%` | KONDA / UNHCR-anchored |

### 3.2 Language & Bilingual Heritage Inheritance (`v0.14.0` Synergy)

Wired directly into `PersonComponent.LanguageFluencies` (`GLOBAL_MOBILITY_NOMAD_SPEC.md` Section 1.2 & `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` Section 3.1):

1. **Host Birth Language Floor:** Every character born in country `C` starts with `100.0` (`C2 / Native`) in `C.PrimaryLangs` (and acquires the age-18 `EnglishProficiencyTier` floor during secondary school).
2. **Heritage Language Seeding (Deterministic, Zero Extra RNG):** Evaluated from `pc.Heritage` at birth (`Age 0` / childhood ramp reaching full spoken tier by `Age 12`):
   - For each `HeritageShare` whose `HeritageLangID` is not already in `C.PrimaryLangs`:
     - **`WeightBPS >= 7500`** (both parents share minority/diaspora heritage — e.g., Turkish-German in Berlin, Malay/Tamil Singaporean, Mexican-American in Austin, Tatar in Kazan, Kurdish in Istanbul, Russian in Kazakhstan): seeds **`85.0` (`C1`)** spoken heritage fluency (never decays below `50.0` even if unused).
     - **`WeightBPS 5000..7499`** (one parent speaks heritage language — mixed-heritage household): seeds **`72.0` (`B2`)** active bilingual fluency (passes `v0.14.0`/`v0.14.1` `>= 60` foreign work/study threshold organically!).
     - **`WeightBPS 2500..4999`** (grandparent-generation heritage): seeds **`38.0` (`A2`)** passive familiarity and grants `-35%` learning duration if the player later formalizes it via `CmdTakeLanguageCourse`.
     - **`WeightBPS < 2500`**: `0.0` automatic fluency (retains cultural/genealogical trace only).
3. **Emergent Systemic Effect:** A Berlin-born character with `50% German / 50% Turkish` heritage naturally speaks `German 100 (C2)`, `Turkish 72 (B2)`, and `English 68 (B2)` at Age 18 — seamlessly able to study, work, or start a venture in Germany, Turkey, or Anglophone hubs without arbitrary ethnic stat bonuses.

### 3.3 Dating, Partners & Assortative Meeting Weights (`v0.12.0` / `v0.14.1` Synergy)

Empirical interethnic marriage rates across primary datasets show **moderate homophily without rigid walls**, rising strongly with metro diversity and university education:

| Country / Region | Primary Empirical Anchor | Measured Interethnic / Binational Union Rate | Calibrated Homophily Multiplier `beta_0` |
| :--- | :--- | :---: | :---: |
| **Brazil** (`BRA`) | IBGE Census / Demographic Studies | `~30%+` interracial/inter-category unions | `1.2` |
| **United States** (`USA`) | Pew Research Center (ACS newlyweds; metro `18%` vs non-metro `11%`; college Black `21%` vs HS `15%`) | `~19%` of newlyweds (`29%` Asian, `27%` Hispanic, `18%` Black, `11%` White) | `2.6` |
| **Singapore** (`SGP`) | SingStat *Population in Brief* (2023–2024 citizen marriages) | `18% – 19%` inter-CMIO citizen marriages | `2.5` |
| **Russia** (`RUS`) / **Kazakhstan** (`KAZ`) | Rosstat / Post-Soviet demographic surveys | `~14% – 18%` in urban multi-ethnic metros | `2.8` |
| **Western Europe / UK / Canada / Australia** | Eurostat (`~8.3%` EU avg binational; `~20%` `CHE`/`LVA`), ONS 2021, StatCan (`~5%` overall, `8–9%` Toronto/Vancouver) | `~10% – 20%` in diverse urban metros | `2.4` |
| **Nigeria / Kenya / Ethiopia / India / Malaysia / Turkey / Israel** | DHS / National Demographic Surveys | `~6% – 14%` (higher in megacities like Lagos, Nairobi, Mumbai, Istanbul; lower in rural regions) | `4.2` |
| **Japan / South Korea / Poland / Bangladesh** | National vital statistics (low minority share drives low raw rate even at moderate `beta`) | `~2% – 5%` | `2.2` |

#### Exact Partner-Pool Sampling Formula (Zero Hard Barriers)

When `social.System` generates an acquaintance, coworker, classmate, or Online Dating match in city `(countryISO3, cityID)` for `actor`, the candidate ethnicity distribution combines city census shares $P_{\text{city}}(e)$ with soft homophily affinity:

$$w(e) = \max\left(1,\; \left\lfloor P_{\text{city\_bps}}(e) \cdot \left(1 + \beta_{\text{eff}} \cdot \text{Affinity}(H_{\text{actor}}, e)\right) \right\rfloor\right)$$

where:
- $\text{Affinity}(H_{\text{actor}}, e) = \frac{\text{WeightBPS}(H_{\text{actor}}, e)}{10000} + 0.30 \cdot \mathbb{I}[\text{SameMacroCluster}(H_{\text{actor}}, e) \land e \notin H_{\text{actor}}]$ (clamped to `[0.0, 1.0]`).
- $\beta_{\text{eff}} = \beta_0(\text{country}) \cdot m_{\text{edu}} \cdot m_{\text{city}} \cdot m_{\text{channel}} \cdot m_{\text{trait}}$:
  - $m_{\text{edu}}$: `0.70` if `EnrolledDegree != ""` or holds `Bachelor+`, else `1.00`.
  - $m_{\text{city}}$: `0.75` if `City.Population >= 2_000_000`, `1.20` if `< 300_000`, else `1.00`.
  - $m_{\text{channel}}$: `0.65` (`university`, `workplace`, `dating_app`), `0.85` (`hobby_club`), `1.00` (`mutual_intro`, `nightlife`), `0.00` (`cross_border` dating search — samples destination city/country distribution directly!).
  - $m_{\text{trait}}$: `0.80` if actor has `curious` or `gregarious`, else `1.00`.
- **Zero Compatibility Penalty:** Once generated, `Compatibility` (`ROMANCE_AND_SOCIAL_SPEC.md` Section 1.3) applies **zero penalty** for differing ethnicities. Players have 100% agency to date, marry, and build multi-generational families with any adult prospect.

### 3.4 Authentic Naming & Surname Realism (`v0.13.1` + `v0.18.0` Synergy)

1. **Parent-Matched Naming:** Every spawned NPC and parent draws given + family names strictly from their primary `EthnicityID -> NamingPoolID` (respecting `BiologicalSex` / `GenderIdentity` via explicit male/female/unisex slices).
2. **Child Surname Inheritance (`haveChildHandler` & `spawnBirthFamily`):**
   - Fixes the `v0.8.2` bug where `haveChildHandler` discarded parental surnames.
   - Default country-authentic surname inheritance:
     - **Patrilineal / Shared Family Default** (`USA`, `DEU`, `GBR`, `FRA`, `RUS`, `JPN`, `TUR`, `NGA`, `SGP`, `CHN`, `IND`, etc.): inherits shared marital surname (or father's surname; mother's surname for single-mother birth).
     - **Hispanic / Lusophone Dual-Surname Pattern** (`ESP`, `MEX`, `COL`, `PER`, `BOL`, `GTM`, `BRA`, `PRT`): optional dual surname `"FatherLast MotherLast"` for display or primary paternal surname with maternal retention on mother.
     - **Maternal Surname Retention** (`CHN`, `KOR`, `ESP`, `MEX`, `COL`, `PER`, `ISL`, `SAU`, `EGY`, `ARE`): mother retains her own ancestral surname upon marriage rather than overwriting it with father's surname.
3. **Exact Russian / Slavic Surname Morphology (`v0.18.0` `rumorph` Integration — Rosenthal & Gramota.ru Normative Rules):**
   Every `surnameEntry` in `internal/statsdb/names.go` carries an explicit `DeclensionClass` enum so `v0.18.0` never guesses incorrectly:

   | `DeclensionClass` | Applicable Ethnicities / Suffixes | Feminine Nominative Form | Male Case Declension | Female Case Declension | Verified Examples |
   | :--- | :--- | :--- | :--- | :--- | :--- |
   | `slavic_possessive` | East/West Slavic & Russified Turkic/Caucasus `-ов/-ев/-ёв/-ин/-ын` (`russian`, `ukrainian`, `belarusian`, `volga_tatar`, `kazakh`, `uzbek`, `azerbaijani`, `bashkir`) | Append `-а` (`Иванов -> Иванова`, `Алиев -> Алиева`, `Ахметов -> Ахметова`, `Сафиуллин -> Сафиуллина`) | Full 6-case noun declension (`Алиева`, `Алиеву`, `Алиевым`) | Full 6-case feminine possessive declension (`Алиевой`, `Алиеву`) | `Иван Иванов` / `Анна Иванова`; `Эльдар Алиев` / `Лейла Алиева` |
   | `slavic_adjectival` | Slavic `-ский/-цкий/-ой/-ий` (`polish`, `russian`, `ukrainian`, `czech`) | `-ская / -цкая / -ая` (`Ковальский -> Ковальская`) | Adjectival 6-case declension (`Ковальского`) | Feminine adjectival 6-case (`Ковальской`) | `Якуб Ковальский` / `Зофия Ковальская` |
   | `consonant_foreign` | Non-Slavic & South Slavic consonant-final (`korean` `Ким`, `germanic` `Мюллер`/`Вебер`, `anglo` `Брукс`, `turkish` `Йылмаз`, `armenian` `Григорян`, `balkan` `Петрович`/`Новак`, `west_african` `Окафор`, `mena` `Хаддад`, plus non-Slavic lexical `-ин/-ов` like `Дарвин`/`Чаплин`) | **Unchanged** (zero `-а` suffix!) | Full 2nd-declension male noun (`Анатолия Кима`, `Генриха Мюллера`, `Арама Григоряна`) | **Strictly indeclinable** (`Марины Ким`, `Анны Мюллер`, `Ани Григорян`, `Милицы Петрович`) | `Анатолий Ким` (`Кима`) vs. `Марина Ким` (`Ким`); `Генрих Мюллер` (`Мюллера`) vs. `Анна Мюллер` (`Мюллер`) |
   | `indeclinable_all` | Vowel-final `-о/-е/-и/-у/-ю` (`ukrainian` `-ко` `Шевченко`, `georgian` `-дзе/-швили` `Беридзе`, `japanese` `Сато`, `french` `Моро`, `italian` `Росси`, `chinese` `Ли`/`Лю`, plus Russian `-ых/-их` `Черных`) | **Unchanged** | **Strictly indeclinable** (`Тараса Шевченко`, `Георгия Беридзе`) | **Strictly indeclinable** (`Светланы Шевченко`, `Нино Беридзе`) | `Тарас Шевченко` (`Шевченко`); `Нино Беридзе` (`Беридзе`) |
   | `vowel_a_declinable` | Unstressed `-а/-я` (`hispanic` `Эррера`/`Варгас`-N/A, `lusophone` `Силва`, `japanese` `Танака`, `indian` `Шарма`, `albanian` `Ходжа`) | **Unchanged** | 1st-declension (`Матео Эрреры`, `Габриэла Силвы`) | 1st-declension (`Софии Эрреры`, `Беатрис Силвы`) | `Габриэл Силва` (`Силвы`), `Кэн Танака` (`Танаки`) |

---

## 4. Compact Go Schema & Multi-Generational Inheritance Math

### 4.1 Domain Types & Bit-Exact Blending (`internal/domain/modern/heritage.go`)

```go
package modern

import (
	"cmp"
	"slices"
	"strings"
)

const (
	HeritageTotalBPS      = 10000 // Exact 100.00% basis-point invariant
	MaxRetainedAncestries = 4     // Keeps multi-generation dynasties crisp & readable
)

// HeritageShare represents one ancestral ethno-cultural share in integer basis points.
// Slices stored on PersonComponent are always normalized:
//   - 1 <= len(Heritage) <= MaxRetainedAncestries
//   - every WeightBPS > 0
//   - sum(WeightBPS) == HeritageTotalBPS (10000)
//   - sorted descending by WeightBPS, tie-broken ascending by EthnicityID
type HeritageShare struct {
	EthnicityID string `json:"ethnicity_id"`
	WeightBPS   int    `json:"weight_bps"`
}

// NormalizeHeritage merges duplicate EthnicityIDs, enforces MaxRetainedAncestries,
// and renormalizes weights to sum strictly to 10000 BPS via integer Largest-Remainder
// apportionment (Hamilton method) with zero floating-point arithmetic.
func NormalizeHeritage(in []HeritageShare) []HeritageShare {
	if len(in) == 0 {
		return nil
	}
	merged := make(map[string]int, len(in))
	for _, s := range in {
		id := strings.TrimSpace(s.EthnicityID)
		if id == "" || s.WeightBPS <= 0 {
			continue
		}
		merged[id] += s.WeightBPS
	}
	if len(merged) == 0 {
		return nil
	}
	out := make([]HeritageShare, 0, len(merged))
	for id, w := range merged {
		out = append(out, HeritageShare{EthnicityID: id, WeightBPS: w})
	}
	sortHeritage(out)
	if len(out) > MaxRetainedAncestries {
		out = out[:MaxRetainedAncestries]
	}

	total := 0
	for _, s := range out {
		total += s.WeightBPS
	}
	type remItem struct {
		idx int
		rem int
		raw int
		id  string
	}
	rems := make([]remItem, len(out))
	floorSum := 0
	for i := range out {
		num := out[i].WeightBPS * HeritageTotalBPS
		fl := num / total
		rems[i] = remItem{idx: i, rem: num % total, raw: out[i].WeightBPS, id: out[i].EthnicityID}
		out[i].WeightBPS = fl
		floorSum += fl
	}
	// Guarantee strictly positive >= 1 BPS for every retained slot before remainder allocation.
	for i := range out {
		if out[i].WeightBPS == 0 {
			out[i].WeightBPS = 1
			floorSum++
		}
	}
	deficit := HeritageTotalBPS - floorSum
	if deficit > 0 {
		slices.SortFunc(rems, func(a, b remItem) int {
			if c := cmp.Compare(b.rem, a.rem); c != 0 {
				return c
			}
			if c := cmp.Compare(b.raw, a.raw); c != 0 {
				return c
			}
			return cmp.Compare(a.id, b.id)
		})
		for i := 0; i < deficit && i < len(rems); i++ {
			out[rems[i].idx].WeightBPS++
		}
	} else if deficit < 0 {
		// Rare rounding excess when flooring bumped tiny entries to 1 BPS: trim from largest entry.
		out[0].WeightBPS += deficit
	}
	sortHeritage(out)
	return out
}

// BlendParentHeritage computes the exact deterministic 50/50 multi-generational heritage blend
// of two parents. Pure, commutative (Blend(A, B) == Blend(B, A)), and zero-RNG.
func BlendParentHeritage(parentA, parentB []HeritageShare) []HeritageShare {
	a := NormalizeHeritage(parentA)
	b := NormalizeHeritage(parentB)
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}
	combined := make([]HeritageShare, 0, len(a)+len(b))
	combined = append(combined, a...)
	combined = append(combined, b...)
	// Because sum(a) == 10000 and sum(b) == 10000, total raw weight is 20000;
	// NormalizeHeritage scales each exact half cleanly back to 10000 BPS.
	return NormalizeHeritage(combined)
}

// PrimaryEthnicity returns the highest-weight EthnicityID (or "" if unset).
func PrimaryEthnicity(h []HeritageShare) string {
	if len(h) == 0 {
		return ""
	}
	return h[0].EthnicityID
}

// HeritageOverlap returns the actor's ancestry share in [0.0, 1.0] for targetEthID.
func HeritageOverlap(h []HeritageShare, targetEthID string) float64 {
	for _, s := range h {
		if s.EthnicityID == targetEthID {
			return float64(s.WeightBPS) / float64(HeritageTotalBPS)
		}
	}
	return 0.0
}

func sortHeritage(h []HeritageShare) {
	slices.SortFunc(h, func(a, b HeritageShare) int {
		if c := cmp.Compare(b.WeightBPS, a.WeightBPS); c != 0 {
			return c
		}
		return cmp.Compare(a.EthnicityID, b.EthnicityID)
	})
}
```

#### Multi-Generation Determinism Trace

| Generation | Parents | Output `[]HeritageShare` (Exact BPS) | Sum |
| :--- | :--- | :--- | :---: |
| **Gen 1** | `100% yoruba` + `100% igbo` | `[{igbo, 5000}, {yoruba, 5000}]` | `10000` |
| **Gen 2** | `(50% igbo, 50% yoruba)` + `100% british_white` | `[{british_white, 5000}, {igbo, 2500}, {yoruba, 2500}]` | `10000` |
| **Gen 3** | `(50% british_white, 25% igbo, 25% yoruba)` + `(50% chinese_singaporean, 50% malay)` | Raw 5-way (`2500, 2500, 2500, 1250, 1250`) -> Top-4 cap (`british_white`, `chinese_singaporean`, `malay`, `igbo`) -> Renormalized `[{british_white, 2857}, {chinese_singaporean, 2857}, {malay, 2857}, {igbo, 1429}]` | `10000` |

### 4.2 `PersonComponent` & `LaunchOptions` Additions

In `internal/domain/modern/components.go`:
```go
// Additive omitempty fields on PersonComponent (v0.13.1):
Heritage      []HeritageShare `json:"heritage,omitempty"`       // normalized 10000-BPS ancestry
CulturePoolID string          `json:"culture_pool_id,omitempty"` // naming pool used at birth/rename
```

In `internal/sim/bootstrap.go`:
```go
// Additive fields on LaunchOptions (Custom Sandbox optional override):
EthnicityOverrideEN string                 // optional single EthnicityID override (e.g. "volga_tatar")
HeritageOverride    []modern.HeritageShare // optional explicit mixed heritage in Sandbox
```

### 4.3 Top-Down Parent-First Family Tree Bootstrap (`internal/sim/bootstrap.go`)

Replacing the child-first sequence at `bootstrap.go:446, 568, 725-848`:

1. **`SampleBirthEthnicity(countryISO3, cityDefID string, rng *kernel.RNG) string`** (`internal/statsdb/heritage.go`):
   - Resolves `cityEthnicityOverrides[cityDefID]` -> else `countryEthnicityTable[countryISO3]` -> else `regionalTypologyTable[countryRegion]` (never nil, never falls back to `"anglo"`).
   - Samples in $O(1)$ via precomputed `statsdb.AliasTable` (exact `uint64` BPS weights).
2. **Parent Pair Sampling (`SampleBirthFamilyHeritage`):**
   - If `LaunchOptions.HeritageOverride` is non-empty: reconstructs consistent parent ethnicities (for 1-way `A`, both parents `A`; for 2-way `50/50 A/B`, Father `A`, Mother `B`).
   - Otherwise:
     - Roll `fatherEth = SampleBirthEthnicity(iso3, cityDefID, famRNG)`.
     - If `fatherEth == "mixed_draw"`, force interethnic couple (`fatherEth` = non-mixed draw 1, `motherEth` = distinct non-mixed draw 2).
     - Else roll `interethnic = famRNG.Float64() < CountryIntermarriageRate(iso3, cityDefID)`:
       - If `false`: `motherEth = fatherEth` (mono-ethnic household).
       - If `true`: draw `motherEth` from remaining city/country ethnic weights excluding `fatherEth` (mixed-heritage household!).
3. **Top-Down Entity Identity Generation:**
   - **Father** receives `Heritage = [{fatherEth, 10000}]`, male given name & surname from `EthnicitySpec(fatherEth).NamingPoolID`.
   - **Mother** receives `Heritage = [{motherEth, 10000}]`, female given name from `EthnicitySpec(motherEth).NamingPoolID`; surname follows `CountrySurnameNorm(iso3)` (retains own ethnic surname in Spain/Mexico/China/Korea/Arab states, or adopts family surname with `DeclensionClass` feminine suffix in Russia/Poland/Germany/USA).
   - **Player & Siblings** inherit `Heritage = modern.BlendParentHeritage(father.Heritage, mother.Heritage)`, family surname (with exact feminine inflection when female), and given name drawn from primary (or `50/50` parent-selected) naming pool.
   - **Grandparents & Aunts/Uncles** split cleanly across paternal side (`fatherEth`, paternal surname) and maternal side (`motherEth`, maternal maiden surname).
4. **GCC Expat vs. Citizen Birth Rule (`ARE`, `QAT`, `SAU`, `KWT`, `BHR`, `OMN`):**
   - In **`v0.13.1`** (before `v0.14.0` residency visas exist): `SampleBirthEthnicity` for protagonist birth uses the **Citizen Birth Table** (so `CitizenshipCountryID == ARE` always aligns with Emirati citizen identity), while **city coworkers, friends, and dating prospects** sample from the **Total Resident Population Table** (authentically populating Dubai/Doha/Riyadh with ~42%–89% South Asian, Arab, Filipino, and global expats!).
   - In **`v0.14.0`** (once `ActiveVisas` & `CitizenshipISO3s` exist): optionally unlocks expat-resident births in Gulf states (born in Dubai with `ResidenceCityID = Dubai`, `CitizenshipCountryID = IND/PAK/PHL/EGY`, and a dependent residency `VisaRecord` — matching real GCC *jus sanguinis* law!).

### 4.4 Compact EN/RU UI Projection

Aligned with `docs/design/VISUAL_GUIDELINES.md` (clean scannability, zero raw internal IDs, exact `FitWidth` clamping):

| Surface | Mono-Ethnic Majority (Citizenship == Heritage) | Diaspora / Minority (100%) | Mixed Multi-Generational Heritage |
| :--- | :--- | :--- | :--- |
| **`[1] Life` Profile (`desk.go:111`)** | **EN:** `German · Berlin, Germany`<br>**RU:** `Немец · Берлин, Германия` *(v0.18.0: `Немка`)* | **EN:** `German (Turkish) · Berlin, Germany`<br>**RU:** `Германия (турок) · Берлин` | **EN:** `American (50% Hispanic, 50% Anglo) · Austin`<br>**RU:** `США (50% латиноамер., 50% англо) · Остин` |
| **`[i]` Inspector Drawer & Final Dossier** | `Citizenship: Germany`<br>`Heritage: 100% German` | `Citizenship: Germany`<br>`Heritage: 100% Turkish`<br>`Languages: German (C2), Turkish (C1)` | `Citizenship: United States`<br>`Heritage: 50% British, 25% Igbo, 25% Yoruba`<br>`Languages: English (C2), Igbo (A2), Yoruba (A2)` |
| **`[3] People & Family` (`views_v01b.go:363`)** | `Father · Lukas Weber · Age 52` *(sub: `German · diligent · $42K`)* | `Mother · Zeynep Kaya · Age 49` *(sub: `German (Turkish) · loyal · $38K`)* | `Child · Maya Weber · Age 4` *(sub: `German (50% German, 50% Turkish)`)* |
| **Launch Sandbox Modal (`modals.go`)** | Optional row `[Heritage: Census Auto]` (cycles `Census Auto`, country's top ethnicities, or `Mixed (2-Parent)`). Hidden in standard Random Birth to preserve zero-friction launch. | — | — |

---

## 5. Release Mapping, Verification Plan & User Alignment Questions

### 5.1 Phased Atomic SemVer Delivery Plan

| Release | Scope Delivered | Primary Files | Coverage & Gate |
| :--- | :--- | :--- | :--- |
| **`v0.13.1`** | Core `HeritageShare`, `NormalizeHeritage`, `BlendParentHeritage`; `PersonComponent.Heritage`; `36` expanded naming pools; curated census tables for **Core 6 + Top 36 flagship nations** + **12 regional macro-typologies** covering all `144` remaining sovereigns (`186/186` operational on day 1); top-down parent-first `spawnBirthFamily`; fix `haveChildHandler` surname + heritage inheritance; assortative partner sampling in `social.System`; EN/RU UI projection & Sandbox override. | `internal/domain/modern/{heritage,components}.go`, `internal/statsdb/{heritage,names}.go`, `internal/sim/{bootstrap,commands_social,queries}.go`, `internal/systems/social/system.go`, `internal/tui/{desk,views_v01b,drawer,modals}.go`, `packs/modern-2026/locale/{en,ru}.yaml` | `>= 85%` coverage; `TestHeritageBlendingInvariants`; `TestDeterminism -count=5`; `packcheck` EN/RU parity; `tuishot` visual inspection. |
| **`v0.14.0`** | Wire bilingual heritage language seeding (`>= 75%` -> `85 C1`, `50%` -> `72 B2`, `25–49%` -> `38 A2`) into `PersonComponent.LanguageFluencies`; optional GCC expat-born dependent residency (`CitizenshipISO3s` vs. `ActiveVisas`). | `internal/sim/bootstrap.go`, `internal/systems/migration/`, `internal/sim/commands_social.go` | Bilingual heritage mobility & language floor tests. |
| **`v0.18.0`** | Full `DeclensionClass` surname morphology in `rumorph` (Slavic & Russified `-ов/-ев/-ин` feminine `-а`, adjectival `-ский -> -ская`, consonant-final `Ким`/`Мюллер`/`Григорян` male-declinable / female-indeclinable, `-о/-е/-и/-ко/-дзе` always indeclinable) + gendered Russian ethnonyms (`татарин`/`татарка`, `турок`/`турчанка`). | `internal/i18n/rumorph/`, `internal/statsdb/names.go`, `packs/modern-2026/locale/ru.yaml` | 6-case surname declension parity matrix across all 5 `DeclensionClass` tiers. |
| **`v0.19.2`** | Final `12` naming pools (`36 -> 48` pools) + per-country fine-tuned census overrides for all remaining `144` sovereign states + `TestAll186CountriesEthnicityCoverage` & `N = 10,000` census-moment CI verification. | `internal/statsdb/{heritage,heritage_186_overrides,names}.go`, `internal/sim/global_ethnicity_v0192_test.go` | `TestAll186CountriesEthnicityCoverage` (`186/186` exact `10000 BPS` sums, valid `NamingPoolID`, valid `HeritageLangID`, zero `"anglo"` mis-fallbacks, `N = 10,000` chi-square bounds). |

### 5.2 Automated Verification Contract (`TestAll186CountriesEthnicityCoverage` & Unit Suite)

1. **Exact Sum & Schema Invariants:** For all `186` ISO3 countries from `storage.DefaultFullEarthDataset()` and all curated `cityEthnicityOverrides`:
   - `sum(WeightBPS) == 10000` strictly.
   - Every `EthnicityID` exists in `EthnicityRegistry`, has non-empty EN/RU labels, valid `NamingPoolID` (with `>= 8` male + `>= 8` female names + `>= 8` surnames), valid `HeritageLangID` (member of the 22 macro-language set), and explicit `DeclensionClass`.
2. **Multi-Generational Math Invariants:**
   - Commutativity: `BlendParentHeritage(A, B) == BlendParentHeritage(B, A)` across `1,000` random pairs.
   - Conservation & Cap: Across `20` consecutive generations of random interethnic marriages, `sum(WeightBPS) == 10000`, `1 <= len <= 4`, zero `WeightBPS <= 0`, strict descending sort with lexicographic tie-break.
3. **Neutrality Invariant Guard:** Static/unit assertion verifying `SampleBirthAptitude` and `InheritBirthAptitude` produce identical `InnateAttributes` distributions independent of `Heritage`.
4. **Empirical Calibration Check (`N = 10,000` draws):** Core 6 country & flagship city draws (Lagos vs. Kano, NYC vs. Miami, Kazan vs. Moscow, Berlin vs. Frankfurt, Singapore) reproduce census proportions within `±1.5%` tolerance; simulated US/SGP/BRA interethnic union rates fall within empirical `[15%–23%]` (`USA`), `[15%–22%]` (`SGP`), and `[25%–36%]` (`BRA`) bands.

---

### 5.3 Open User Alignment Questions (3 Concise Decisions Before Implementation)

1. **GCC Expat-Majority Births (`ARE`, `QAT`, `SAU`, `KWT`, `BHR`, `OMN`):** Should Random Birth in Gulf states default to **Citizen-Only** for the protagonist (while coworkers, friends, and dating pools reflect the real `42%–89%` expat resident population), or enable **Expat-Resident Births** in `v0.14.0` (e.g., born in Dubai with Indian/Pakistani/Filipino passport + dependent residency visa)? *(Recommended: Citizen-Only in `v0.13.1`, adding realistic Expat-Resident Birth option in `v0.14.0` once `ActiveVisas` exist.)*
2. **Compact Inline Heritage Display (`[1] Life` & `[3] People`):** Should inline single-line labels display heritage **adaptively** (only showing `(Turkish)` / `(50% Hispanic, 50% Anglo)` when minority/diaspora or mixed, keeping `German · Berlin` clean when mono-ethnic majority, while `[i]` Drawer and Dossier always show full ancestry), or display explicit `Citizenship + Heritage` on two lines for every character? *(Recommended: adaptive compact 1-line inline + always-full `[i]` Drawer & Dossier.)*
3. **Newborn Surname Inheritance Choice:** For NPCs and birth families, use country-authentic surname rules (shared paternal in `USA`/`DEU`/`RUS`/`JPN`; maternal surname retention in `ESP`/`MEX`/`CHN`/`KOR`/`ARE`); for the **player's own newborn children**, should `CmdHaveChild` / birth modal offer a quick surname selector (`Partner A / Partner B / Hyphenated`)? *(Recommended: Yes — zero extra turns, authentic player agency for mixed-heritage families.)*

---

## Sources

1. **U.S. Census Bureau — 2020 Census Race and Hispanic Origin Data:** [https://www.census.gov/library/stories/2021/08/improved-race-ethnicity-measures-reveal-united-states-population-much-more-multiracial.html](https://www.census.gov/library/stories/2021/08/improved-race-ethnicity-measures-reveal-united-states-population-much-more-multiracial.html)
2. **Pew Research Center — Intermarriage in the U.S. (Newlyweds by Race, Education & Metro Status):** [https://www.pewresearch.org/social-trends/2017/05/18/1-trends-and-patterns-in-intermarriage/](https://www.pewresearch.org/social-trends/2017/05/18/1-trends-and-patterns-in-intermarriage/)
3. **Destatis (Federal Statistical Office of Germany) — Population by Migration Background (Mikrozensus 2023/2024):** [https://www.destatis.de/EN/Themes/Society-Environment/Population/Migration-Integration/_node.html](https://www.destatis.de/EN/Themes/Society-Environment/Population/Migration-Integration/_node.html)
4. **Singapore Department of Statistics (SingStat) & NPTD — *Population in Brief 2024* & Inter-Ethnic Marriages:** [https://www.population.gov.sg/our-population/population-trends/overview/](https://www.population.gov.sg/our-population/population-trends/overview/) and [https://www.singstat.gov.sg/](https://www.singstat.gov.sg/)
5. **Immigration Services Agency of Japan (ISA) / e-Stat — Foreign Residents Statistics (Dec 2024):** [https://www.moj.go.jp/isa/policies/statistics/index.html](https://www.moj.go.jp/isa/policies/statistics/index.html)
6. **Rosstat — 2021 All-Russian Population Census (National/Ethnic Composition, Moscow, Tatarstan/Kazan):** [https://rosstat.gov.ru/vpn_popul](https://rosstat.gov.ru/vpn_popul)
7. **Office of the Registrar General & Census Commissioner, India — 2011 Census Language Distribution:** [https://censusindia.gov.in/](https://censusindia.gov.in/)
8. **National Bureau of Statistics of China (NBS) — Seventh National Population Census (2020):** [https://www.stats.gov.cn/english/](https://www.stats.gov.cn/english/)
9. **IBGE (Brazilian Institute of Geography and Statistics) — 2022 Demographic Census (*Cor ou Raça*):** [https://censo2022.ibge.gov.br/](https://censo2022.ibge.gov.br/)
10. **INEGI (Mexico) — 2020 Population and Housing Census (Indigenous & Afro-Mexican Self-Identification):** [https://www.inegi.org.mx/programas/ccpv/2020/](https://www.inegi.org.mx/programas/ccpv/2020/)
11. **Pakistan Bureau of Statistics (PBS) — 7th Population and Housing Census (2023 Mother Tongue):** [https://www.pbs.gov.pk/](https://www.pbs.gov.pk/)
12. **Bangladesh Bureau of Statistics (BBS) — Population and Housing Census 2022:** [https://bbs.gov.bd/](https://bbs.gov.bd/)
13. **BPS-Statistics Indonesia (2010 Ethnic Census) & Philippine Statistics Authority (PSA 2020 Census):** [https://www.bps.go.id/](https://www.bps.go.id/) and [https://psa.gov.ph/](https://psa.gov.ph/)
14. **UK Office for National Statistics (ONS) — Census 2021 Ethnic Group & Inter-Ethnic Partnerships:** [https://www.ons.gov.uk/peoplepopulationandcommunity/culturalidentity/ethnicity](https://www.ons.gov.uk/peoplepopulationandcommunity/culturalidentity/ethnicity)
15. **INSEE (France) — *Immigrés et descendants d'immigrés* (2023/2024):** [https://www.insee.fr/fr/statistiques/6793391](https://www.insee.fr/fr/statistiques/6793391)
16. **Eurostat — Mixed / Binational Marriages in the European Union & Migration Statistics:** [https://ec.europa.eu/eurostat](https://ec.europa.eu/eurostat)
17. **OECD — *International Migration Outlook 2024*:** [https://www.oecd.org/en/publications/international-migration-outlook-2024_50b0353e-en.html](https://www.oecd.org/en/publications/international-migration-outlook-2024_50b0353e-en.html)
18. **Statistics Canada (2021 Census Visible Minority, Indigenous & Mixed Unions) & ABS Australia (2021 Census Ancestry):** [https://www12.statcan.gc.ca/census-recensement/2021/dp-pd/prof/index.cfm](https://www12.statcan.gc.ca/census-recensement/2021/dp-pd/prof/index.cfm) and [https://www.abs.gov.au/census](https://www.abs.gov.au/census)
19. **Statistics South Africa (Census 2022) & Kenya National Bureau of Statistics (KNBS 2019 Census Vol. IV):** [https://census.statssa.gov.za/](https://census.statssa.gov.za/) and [https://www.knbs.or.ke/](https://www.knbs.or.ke/)
20. **Department of Statistics Malaysia (DOSM 2024), Kazakhstan Bureau of National Statistics (2024), Statbel Belgium (2024), Swiss FSO (2023/2024), Israel CBS (2024), Saudi GASTAT (2022 Census):** [https://www.dosm.gov.my/](https://www.dosm.gov.my/), [https://stat.gov.kz/en/](https://stat.gov.kz/en/), [https://statbel.fgov.be/en](https://statbel.fgov.be/en), [https://www.bfs.admin.ch/bfs/en/home.html](https://www.bfs.admin.ch/bfs/en/home.html), [https://www.cbs.gov.il/en](https://www.cbs.gov.il/en), [https://www.stats.gov.sa/en](https://www.stats.gov.sa/en)
21. **INEI Peru (2017 Census), DANE Colombia (2018 Census), INE Guatemala (2018 Census), INE Spain (2024), ISTAT Italy (2024), Statistics Poland GUS (NSP 2021), GSO Vietnam (2019 Census):** [https://www.inei.gob.pe/](https://www.inei.gob.pe/), [https://www.dane.gov.co/](https://www.dane.gov.co/), [https://www.ine.gob.gt/](https://www.ine.gob.gt/), [https://www.ine.es/en/](https://www.ine.es/en/), [https://www.istat.it/en/](https://www.istat.it/en/), [https://stat.gov.pl/en/](https://stat.gov.pl/en/)
22. **CIA World Factbook & UN Demographic Yearbook (Multi-Ethnic & Non-Ethnic-Census Country Baselines):** [https://www.cia.gov/the-world-factbook/](https://www.cia.gov/the-world-factbook/) and [https://unstats.un.org/unsd/demographic-social/products/dyb/](https://unstats.un.org/unsd/demographic-social/products/dyb/)
23. **Gramota.ru & D. E. Rosenthal (*Справочник по правописанию и литературной правке*) — Russian Normative Surname Declension Rules:** [https://gramota.ru/](https://gramota.ru/)
