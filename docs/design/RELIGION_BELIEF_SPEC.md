# Worldline Global Religion, Religiosity & Family Belief Dynamics Specification

- **Target Document Path:** `docs/design/RELIGION_BELIEF_SPEC.md`
- **Target Releases:** `v0.13.1` (Core Religion & Religiosity Model, Family/Partner Dynamics, Congregation Support, Habit Abstinence & Church Tax), `v0.13.2` (Pluralist Personal-Status Inheritance Hooks), `v0.14.3` (Conscientious-Objector Civilian Service Hooks), `v0.16.2` / `v0.19.0` (`worlddata.sqlite` Schema v3 & Attributions), `v0.19.2` (Full 186-Country Empirical Rollout & Heritage-Religion Conditional Tables)
- **Codebase Baseline Audited:** `main` (`v0.8.2`, `internal/storage/fullearth.go`, `internal/domain/modern/components.go`, `internal/sim/bootstrap.go`, `internal/systems/{career,social,accounting}/system.go`, `internal/tui/{views,drawer}.go`) and committed specs (`GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, `GLOBAL_186_TAX_PENSION_SPEC.md`, `GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`, `ROMANCE_AND_SOCIAL_SPEC.md`, `HEALTH_HABITS_HOBBIES_SPEC.md`, `STRESS_RELIEF_AND_JOY_SPEC.md`, `VISUAL_GUIDELINES.md`, `docs/architecture/ROADMAP.md`)
- **Hard Architectural Invariants:** Zero kernel rewrites; strict acyclic package DAG (`internal/domain/modern` imports only `internal/kernel`); 100% offline deterministic runtime (`kernel.SplitRNG`, sorted slices, integer basis-point `uint16` alias tables, `TestDeterminism -count=5`); strict Stock-Flow Consistency (`VerifyConservation() == nil`); backward-compatible `omitempty` JSON fields; `100%` EN/RU `packcheck` parity; `186/186` sovereign country coverage with zero fallback gaps.

---

## 0. Neutrality Contract & Live Codebase Audit

### 0.1 Inviolable Neutrality & Empirical Respect Invariant

Worldline models religion and belief strictly as **sociological, demographic, behavioral, fiscal, and legal reality**, never as a fantasy stat buff system:

1. **Zero Innate Attribute Modifiers:** No `ReligionID` or `ReligiosityLevel` may EVER add or subtract `InnateAttributes` (`INT`, `PHY`, `CHA`, `WIL`, `LCK`), soft caps, baseline wages, academic exam multipliers, or moral alignment scores. Enforced by automated regression test `TestReligionZeroStatBiasInvariant`.
2. **Equal Secular & Religious Balance Envelope:** Congregation social buffering for `observant`/`devout` actors operates inside the exact locked `STRESS_RELIEF_AND_JOY_SPEC.md` passive ceilings (`BufferMult >= 0.65` [`<= 35%` max attenuation], `MaxMonthlyPassiveMainEffect = 1.00/mo`) and carries an explicit `+3 BW` opportunity cost. `unaffiliated` / `secular` characters reach the identical `<= 35%` resilience ceiling through hobbies, close friends, pets, therapy, supportive partners, and civic clubs.
3. **Full Player Agency:** Childhood upbringing and adult worldview reflection never forcibly overwrite a player's chosen faith or secular identity. Every belief transition is opt-in via player choices or `CmdChangeBelief`.

### 0.2 Pre-Implementation Codebase Audit (`v0.8.2` on `main`)

| File & Symbol | Verified Current State | Gap Resolved by This Spec |
| :--- | :--- | :--- |
| `internal/storage/fullearth.go` (`L27-100`, `L425-631`) | Emits **186** exact ISO3 sovereigns (`6` core active + `60` cohort + `120` extended) and `1,116` cities across 7 region strings; `DefaultAttributions()` lists 10 open datasets. | Adds Pew GRL, WVS Wave 7, and WHO GISAH attributions in `v0.19.0` and binds all 186 ISO3 codes to exact `10,000`-bps religious affiliation & religiosity profiles (`v0.13.1` -> `v0.19.2`). |
| `internal/domain/modern/components.go` (`L218-293`) | `PersonComponent` stores identity, residency, education, and career history; zero belief, upbringing, or church-tax fields exist. | Appends 4 backward-compatible `omitempty` fields (`ReligionID`, `Religiosity`, `UpbringingReligionID`, `ChurchTaxOptOut`). |
| `internal/sim/bootstrap.go` (`L32-41`, `L725-848`) | `spawnBirthFamily` generates mother, father, `0–2` siblings, `1–3` grandparents, and `1–2` aunts/uncles with zero belief inheritance or interfaith household modeling. | Wires correlated parent religion sampling, interfaith household rates, Pew generational age-gap observance shifts for grandparents, and childhood inheritance. |
| `internal/systems/career/system.go` (`L380-395`) | `withholdIncomeTax` deducts flat `taxCC.IncomeTaxRate` (`ActorID -> TreasuryID`) with zero statutory church tax (*Kirchensteuer*) handling. | Adds deterministic statutory church-tax deduction (`ActorID -> HouseholdPoolID`, `"tax:church_tax"`) for `DEU` (`8%`/`9%` PIT), `AUT`, `CHE`, `FIN`, `SWE`, and `DNK`, waived immediately when `ChurchTaxOptOut == true`. |
| `internal/systems/social/system.go` (`L83-244`) | `tickRelationships` applies unweighted `-0.60/mo` family support; `growOrganicFriends` spawns contacts with uniform local names and zero cultural/congregation context. | Integrates with `ROMANCE_AND_SOCIAL_SPEC.md` (`v0.12.0`/`v0.13.0`) Compatibility Factor 7, congregation discovery channel, and `STRESS_RELIEF_AND_JOY_SPEC.md` bounded buffers. |
| Committed 186-Country Specs (`GLOBAL_186_TAX_PENSION_SPEC.md`, `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, `GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`) | Already encode `islamic_faraid` (27 states), `CivilWillOptOut` (`ARE`/`BHR`/`QAT`), `separation_religious_plural`, `PHL` `civil_banned`, and `CivilianAltMonths` (*Zivildienst*/*Sherut Leumi*). | Supplies the per-person `ReligionID`/`Religiosity` inputs required to activate pluralist personal-status rules (`SGP`/`MYS`/`IND`/`ISR`/`LBN`/`PHL`/`ARE`/`BHR`/`QAT`) and conscientious-objector service hooks cleanly. |

---

## 1. Canonical Religious Taxonomy & Religiosity Scale

### 1.1 Twelve Canonical Macro-Affiliations (`ReligionID`)

Every person entity in Worldline holds one closed `ReligionID` enum value. Edge-case and regional traditions map explicitly into these 12 macro-affiliations with zero undocumented fallback buckets:

| # | `ReligionID` | Scope & Sub-Traditions Included | EN Short Label (`<= 18` cells) | RU Short Label (`<= 18` cells) |
| ---: | :--- | :--- | :--- | :--- |
| 1 | `catholic` | Roman Catholic; Eastern Catholic churches (Ukrainian Greek Catholic, Maronite, Melkite, Syro-Malabar) | `Catholic` | `Католицизм` |
| 2 | `protestant` | Mainline Protestant, Evangelical, Pentecostal, Anglican, Lutheran, Reformed, Baptist, Methodist, African Instituted Churches (AICs/ZCC/Kimbanguist), Restorationist (LDS, Adventist, Jehovah's Witnesses) | `Protestant` | `Протестантизм` |
| 3 | `orthodox` | Eastern Orthodox (Russian, Greek, Ukrainian, Romanian, Serbian, Bulgarian, Georgian, Cypriot) and Oriental Orthodox (Ethiopian Tewahedo, Coptic, Armenian Apostolic, Syriac) | `Orthodox` | `Православие` |
| 4 | `sunni_islam` | Sunni Islam (Hanafi, Maliki, Shafi'i, Hanbali); also maps Omani Ibadi Islam (`OMN` ~45% citizens, noted in §2.3) | `Sunni Islam` | `Суннизм` |
| 5 | `shia_islam` | Twelver Shia (`IRN`, `IRQ`, `AZE`, `BHR`, `LBN`, `PAK`, `SAU`), Zaydi (`YEM`), Turkish Alevi (`TUR`), Alawite (`SYR`), Ismaili; also maps Druze (`LBN`/`ISR`/`SYR`, historical Ismaili branch, noted in §2.2–§2.3) | `Shia Islam` | `Шиизм` |
| 6 | `hindu` | Hinduism; also maps closely adjacent Dharmic Jain sub-community (`IND` ~0.4%) | `Hindu` | `Индуизм` |
| 7 | `buddhist` | Theravada, Mahayana, and Vajrayana (Tibetan/Mongolian/Bhutanese) Buddhism | `Buddhist` | `Буддизм` |
| 8 | `jewish` | Orthodox (Haredi/Modern), Conservative, Reform, Traditional (*Masorti*), and culturally identifying Secular Jewish (*Hiloni*) | `Jewish` | `Иудаизм` |
| 9 | `sikh` | Sikhism | `Sikh` | `Сикхизм` |
| 10 | `shinto_folk` | Shinto, Taoism/Daoism, Chinese Folk Religion, Vietnamese Ancestor Veneration / Cao Dai / Hoa Hao | `Folk / Shinto` | `Синто / Трад.` |
| 11 | `indigenous_traditional` | African Traditional Religions (Vodun, Yoruba/Igbo traditional, Animism), Kirat Mundhum (`NPL`), Mongolian Shamanism, Latin American/Caribbean Afro-syncretic & Spiritism (Candomblé, Umbanda, Santería, Vodou, Rastafari), Pacific/Americas Indigenous faiths, Yazidi | `Indigenous` | `Трад. верования` |
| 12 | `unaffiliated` | Atheist, Agnostic, Secular Humanist, "Nothing in particular" (*Konfessionsfreie* / *Nones*) | `Unaffiliated` | `Без религии` |

*(Global 2020 Pew Research Center benchmark anchor: Christians `28.8%`, Muslims `25.6%`, Unaffiliated `24.2%`, Hindus `14.9%`, Buddhists `4.1%`, Folk/Jewish/Sikh/Other `2.4%`.)*

### 1.2 Four-Level `ReligiosityLevel` Scale (Nominal Affiliation vs. Active Practice)

Grounded in Pew Research Center's *The Age Gap in Religion Around the World* (4 commitment indicators: affiliation, weekly worship, daily prayer, personal importance) and World Values Survey Wave 7 (*"How important is religion in your life?"*), `ReligiosityLevel` cleanly decouples **nominal cultural identity** from **active behavioral observance**:

| `ReligiosityLevel` | Operational Behavioral Anchor (Pew / WVS Calibration) | EN / RU Badge | Congregation `+3 BW` Active? | Partner Friction Weight | Abstinence Multiplier |
| :--- | :--- | :--- | :---: | :---: | :---: |
| `secular` | Non-practicing; rarely/never attends services (`0/yr`); religion "not important"; includes atheists, agnostics, and purely registry-affiliated members | `Secular` / `Светская` | No (`0 BW`) | Minimal (`0`) | None (`0.00`) |
| `cultural` | Nominal/heritage observance; lifecycle & holiday rites (weddings, funerals, Christmas/Easter, Eid, Diwali, *Hatsumode*, *Obon*, Shabbat dinners); worship `< 1x/mo` | `Cultural` / `Культурная` | No (`0 BW`) | Minimal (`0..+2`) | Mild (`-0.45` strict faiths) |
| `observant` | Regular monthly-to-weekly communal attendance or disciplined home/temple shrine ritual (`IND` *puja*); religion "important"; observes core dietary/abstinence norms | `Observant` / `Соблюдающая` | Yes (`+3 BW`) | Moderate (`-4..+12`) | Moderate-Strong |
| `devout` | Weekly+ communal worship AND daily prayer/ritual; religion "very important"; strong endogamy preference and strict adherence to doctrinal behavioral norms | `Devout` / `Глубокая` | Yes (`+3 BW`) | High (`-12..-18` cross-faith) | Strong (WHO EMRO/SEARO calibrated) |

**Structural Contrast Examples (Verified Empirical Separation):**
- **High Nominal Affiliation, Low Weekly Observance:** `SWE` (`53%` Protestant, yet `88%` `secular`+`cultural`), `DEU` (`44%` Catholic+Protestant, yet `83%` `secular`+`cultural`), `RUS` (`71%` Orthodox + `10%` Sunni, yet `78%` `secular`+`cultural`, WVS ~25% "very important"), `JPN` (`36%` Buddhist + `4%` Shinto/Folk + `58%` unaffiliated, yet `90%` `secular`+`cultural`, `<5%` weekly attendance).
- **High Active Observance:** `NGA` (`92%` `observant`+`devout`, `>85%` weekly), `IDN` (`92%` `observant`+`devout`, `>95%` very important), `PHL` (`84%` `observant`+`devout`, `~65%` weekly), `SAU` (`91%` `observant`+`devout`), `PAK` (`93%` `observant`+`devout`).
- **Dharmic Ritual Parity Note (`IND`, `NPL`, `LKA`, `THA`):** Per Pew (*Religion in India*, 2021), weekly congregational attendance undercounts Hindu and Buddhist religiosity because devotion centers on daily home *puja*, shrine rituals, and festival observance (`84%` of Indians rate religion "very important"). For Dharmic faiths, `observant`/`devout` maps directly to daily home/temple ritual + self-reported importance rather than Christian/Islamic weekly congregation counts alone.

### 1.3 Mathematical Coupling Invariant (`unaffiliated` Non-Observance Constraint)

An `unaffiliated` character MUST NEVER roll `observant` or `devout`. To preserve exact national marginal distributions across all 186 countries without impossible `"Devout Unaffiliated"` entities, `SampleBirthReligion` executes an exact two-step conditional draw:

1. Sample `ReligionID` $r$ from the country's `Affiliations` alias table (or `HeritageReligionConditional` when active).
2. Let $u \in [0, 1]$ be the country's national `unaffiliated` share, and let $(p_{\text{sec}}, p_{\text{cul}}, p_{\text{obs}}, p_{\text{dev}})$ be the country's national `ReligiosityDist`.
   - If $r = \texttt{unaffiliated}$: draw strictly from $\{ \texttt{secular}: q_{\text{sec}}, \; \texttt{cultural}: 1 - q_{\text{sec}} \}$, where $q_{\text{sec}} = \min(0.82,\; p_{\text{sec}} / u)$ (captures both strictly secular non-believers and culturally participating "nothing in particular" respondents).
   - If $r \ne \texttt{unaffiliated}$: compute residual mass $(p_{\text{sec}} - u \cdot q_{\text{sec}},\; p_{\text{cul}} - u \cdot (1 - q_{\text{sec}}),\; p_{\text{obs}},\; p_{\text{dev}})$, clamp each component at $\ge 0$, and renormalize across the 4 levels.
3. **Exact Marginal Conservation Proof:** For every country with $u \cdot q_{\text{sec}} \le p_{\text{sec}}$ and $u \cdot (1 - q_{\text{sec}}) \le p_{\text{cul}}$, summing over affiliated and unaffiliated populations reproduces the exact empirical national $(p_{\text{sec}}, p_{\text{cul}}, p_{\text{obs}}, p_{\text{dev}})$ vector to `0.0%` error (e.g., `DEU`: `48%` unaffiliated at `82/18/0/0` + `52%` affiliated at `16.5/50.8/23.1/9.6` = exact `48/35/12/5`).

---

## 2. 186-Country Empirical Affiliation & Religiosity Distribution (`186/186` Exact)

All percentage rows below sum strictly to **`100%`** (`10,000` bps in Go). Sub-0.5% minorities not visible after integer rounding are preserved at exact basis-point precision in `internal/domain/modern/religion.go`.

### 2.1 Core 6 Active Economies & Top 35 Birth/Diversity Nations (`41` Curated Profiles)

**Abbreviations:** `cat`=`catholic`, `pro`=`protestant`, `ort`=`orthodox`, `sun`=`sunni_islam`, `shi`=`shia_islam`, `hin`=`hindu`, `bud`=`buddhist`, `jew`=`jewish`, `sik`=`sikh`, `shf`=`shinto_folk`, `ind`=`indigenous_traditional`, `una`=`unaffiliated`. `Religiosity` = `Sec / Cul / Obs / Dev` (`%`, sum = `100`). `IntF%` = baseline interfaith marriage rate. `Sw%` = Pew-calibrated Ages `15–28` switching/disaffiliation rate.

#### Core 6 Active Economies (`modern-2026` Launch Tier)

| ISO3 | Country | Empirical Affiliation Distribution (Exact %, Sum = 100%) | Religiosity (`Sec/Cul/Obs/Dev`) | IntF% | Sw% | Primary Empirical Source |
| :--- | :--- | :--- | :---: | :---: | :---: | :--- |
| **`USA`** | United States | `pro 42, una 30, cat 20, jew 2, ort 1, sun 1, hin 1, bud 1, sik 1, ind 1` | `30 / 32 / 24 / 14` | `26%` | `24%` | Pew RLS 2023–24 (pub. 2025) |
| **`DEU`** | Germany | `una 48, cat 23, pro 21, sun 4, ort 2, shi 1, bud 1` *(jew 30 bps)* | `48 / 35 / 12 / 5` | `28%` | `29%` | fowid / DBK / EKD end-2025; Pew 2025 |
| **`JPN`** | Japan | `una 58, bud 36, shf 4, pro 1, cat 1` *(syncretic rites in `cultural`)* | `52 / 38 / 8 / 2` | `30%` | `23%` | Pew GRL 2020/2025; WVS Wave 7 |
| **`SGP`** | Singapore | `bud 31, una 20, sun 16, pro 12, shf 9, cat 7, hin 5` *(sik 40 bps)* | `22 / 36 / 27 / 15` | `18%` | `17%` | Singapore DOS Census 2020; Pew 2023 |
| **`TUR`** | Turkey | `sun 85, una 8, shi 6, ort 1` *(Alevi in `shi`; jew/cat 30 bps)* | `10 / 34 / 42 / 14` | `4%` | `9%` | KONDA Oct 2024 Lifestyle Survey; WVS 7 |
| **`NGA`** | Nigeria | `sun 50, pro 34, cat 12, shi 2, ind 2` *(una 30 bps)* | `1 / 7 / 34 / 58` | `5%` | `2%` | Pew GRL / Age Gap; NDHS |

#### Top 35 Major Global Birth & Diversity Nations

| ISO3 | Country | Empirical Affiliation Distribution (Exact %, Sum = 100%) | Religiosity (`Sec/Cul/Obs/Dev`) | IntF% | Sw% | Primary Empirical Source |
| :--- | :--- | :--- | :---: | :---: | :---: | :--- |
| **`RUS`** | Russia | `ort 71, una 17, sun 10, pro 1, bud 1` *(cat/jew/ind bps)* | `25 / 53 / 16 / 6` | `16%` | `10%` | Pew GRL; Levada / WVS Wave 7 |
| **`IND`** | India | `hin 79, sun 13, pro 2, sik 2, shi 2, bud 1, cat 1` *(Jain in `hin`)* | `2 / 18 / 44 / 36` | `2%` | `1%` | Census of India; Pew *Religion in India* (2021) |
| **`CHN`** | China | `una 52, shf 22, bud 18, pro 5, sun 2, cat 1` | `60 / 30 / 8 / 2` | `25%` | `14%` | Pew *Measuring Religion in China* (2023); WVS 7 |
| **`IDN`** | Indonesia | `sun 87, pro 7, cat 3, hin 2, bud 1` | `1 / 7 / 36 / 56` | `2%` | `1%` | Dukcapil 2024; Pew / WVS Wave 7 |
| **`BRA`** | Brazil | `cat 57, pro 27, una 10, ind 6` *(Spiritism/Afro-Brazilian in `ind`)* | `9 / 33 / 36 / 22` | `16%` | `18%` | IBGE Census 2022; Pew 2025 |
| **`PAK`** | Pakistan | `sun 85, shi 11, hin 2, pro 1, cat 1` | `1 / 6 / 33 / 60` | `1%` | `1%` | Pakistan Bureau of Statistics Census 2023 |
| **`BGD`** | Bangladesh | `sun 90, hin 8, shi 1, bud 1` *(chr 30 bps)* | `1 / 9 / 38 / 52` | `1%` | `1%` | Bangladesh Bureau of Statistics Census 2022 |
| **`ETH`** | Ethiopia | `ort 44, sun 34, pro 19, ind 2, cat 1` | `1 / 7 / 34 / 58` | `4%` | `3%` | Ethiopian Census / Pew / CIA World Factbook |
| **`COD`** | DR Congo | `cat 48, pro 44, ind 5, sun 2, una 1` | `1 / 9 / 36 / 54` | `8%` | `3%` | Pew GRL; DHS / CIA World Factbook |
| **`MEX`** | Mexico | `cat 78, pro 11, una 10, ind 1` | `10 / 34 / 38 / 18` | `12%` | `13%` | INEGI Census 2020; Pew 2025 |
| **`PHL`** | Philippines | `cat 79, pro 13, sun 6, ind 1, una 1` | `2 / 14 / 42 / 42` | `7%` | `4%` | PSA Census 2020; Pew Age Gap |
| **`VNM`** | Vietnam | `shf 45, una 30, bud 16, cat 7, pro 2` *(ancestor veneration in `shf`)* | `30 / 46 / 18 / 6` | `20%` | `8%` | Pew SE Asia 2023; VN Religious Affairs |
| **`EGY`** | Egypt | `sun 90, ort 9, una 1` *(Coptic Orthodox ~9–10%)* | `1 / 9 / 38 / 52` | `1%` | `1%` | Egypt DHS; Pew GRL |
| **`IRN`** | Iran | `shi 87, sun 10, una 2, ort 1` *(high urban secular practice)* | `16 / 34 / 32 / 18` | `2%` | `6%` | SCI Census; Pew / WVS Wave 7 |
| **`GBR`** | United Kingdom | `una 40, pro 34, cat 13, sun 6, hin 2, ort 2, sik 1, jew 1, bud 1` | `44 / 38 / 12 / 6` | `32%` | `26%` | ONS 2021 & NRS 2022 Censuses; Pew 2025 |
| **`FRA`** | France | `una 47, cat 36, sun 9, pro 4, ort 1, jew 1, bud 1, shi 1` | `50 / 34 / 11 / 5` | `30%` | `28%` | INSEE TeO2 2023; IFOP; Pew 2025 |
| **`ITA`** | Italy | `cat 68, una 22, sun 4, ort 3, pro 2, bud 1` | `26 / 46 / 20 / 8` | `18%` | `22%` | ISTAT / Ipsos 2023–2024; Pew |
| **`ESP`** | Spain | `cat 53, una 41, sun 3, pro 2, ort 1` | `42 / 38 / 14 / 6` | `26%` | `35%` | CIS / Funcas 2024; Pew 2025 (35% disaffil.) |
| **`POL`** | Poland | `cat 84, una 14, ort 1, pro 1` | `16 / 38 / 32 / 14` | `10%` | `18%` | GUS Census 2021 (normalized); CBOS 2024 |
| **`UKR`** | Ukraine | `ort 72, una 12, cat 11, pro 4, sun 1` *(Greek+Roman Catholic)* | `18 / 48 / 24 / 10` | `15%` | `10%` | KIIS / Razumkov Center 2023–2024 |
| **`CAN`** | Canada | `una 35, cat 30, pro 22, sun 5, hin 2, sik 2, ort 2, bud 1, jew 1` | `38 / 36 / 18 / 8` | `30%` | `26%` | Statistics Canada Census 2021; Pew 2025 |
| **`AUS`** | Australia | `una 42, cat 22, pro 22, sun 3, hin 3, bud 3, ort 3, sik 1, jew 1` | `44 / 35 / 14 / 7` | `32%` | `27%` | ABS Census 2021 (normalized); Pew 2025 |
| **`ZAF`** | South Africa | `pro 78, ind 8, cat 7, una 4, sun 2, hin 1` *(AICs/ZCC in `pro`)* | `6 / 22 / 42 / 30` | `12%` | `6%` | Statistics South Africa Census 2022 |
| **`KEN`** | Kenya | `pro 63, cat 21, sun 11, una 2, ind 1, ort 1, hin 1` | `2 / 10 / 38 / 50` | `7%` | `3%` | KNBS Census 2019; Pew Age Gap |
| **`MYS`** | Malaysia | `sun 64, bud 19, hin 6, pro 5, cat 4, una 2` *(shf/ind bps)* | `4 / 20 / 40 / 36` | `5%` | `3%` | DOSM Census 2020; Pew SE Asia 2023 |
| **`KAZ`** | Kazakhstan | `sun 76, ort 19, una 3, cat 1, pro 1` | `18 / 52 / 22 / 8` | `12%` | `5%` | BNS Kazakhstan Census 2021 (normalized) |
| **`BEL`** | Belgium | `una 56, cat 34, sun 6, pro 2, ort 1, jew 1` | `56 / 31 / 9 / 4` | `30%` | `29%` | European Social Survey / Pew 2022–2024 |
| **`CHE`** | Switzerland | `una 36, cat 31, pro 20, sun 6, ort 5, hin 1, bud 1` *(jew 25 bps)* | `40 / 40 / 14 / 6` | `30%` | `26%` | Swiss FSO 2023–2024 Structural Survey |
| **`ISR`** | Israel | `jew 74, sun 18, una 4, shi 2, ort 1, cat 1` *(Druze in `shi`)* | `36 / 30 / 21 / 13` | `2%` | `4%` | Israel CBS 2023–2024; Pew *Israel's Society* |
| **`ARE`** | UAE *(resident)* | `sun 65, shi 10, cat 9, hin 7, pro 4, bud 3, una 2` *(citizens §2.4)* | `5 / 20 / 42 / 33` | `6%` | `2%` | Pew GRL / US State Dept IRF (88% expat) |
| **`SAU`** | Saudi Arabia *(res.)* | `sun 82, shi 12, cat 2, hin 2, pro 1, bud 1` *(citizens §2.4)* | `1 / 8 / 36 / 55` | `1%` | `1%` | Pew GRL / CIA World Factbook |
| **`QAT`** | Qatar *(resident)* | `sun 60, hin 15, cat 10, shi 7, pro 4, bud 3, una 1` *(citizens §2.4)* | `4 / 18 / 42 / 36` | `5%` | `2%` | Qatar PSA / Pew GRL (88% expat) |
| **`KOR`** | South Korea | `una 51, pro 20, bud 17, cat 11, shf 1` | `52 / 24 / 16 / 8` | `28%` | `37%` | Gallup Korea 2023–2024; Pew 2025 Switching |
| **`CZE`** | Czechia | `una 82, cat 14, pro 2, ort 1, bud 1` | `76 / 17 / 5 / 2` | `35%` | `32%` | CZSO Census 2021 (normalized); Pew |
| **`LBN`** | Lebanon | `shi 36, sun 31, cat 23, ort 9, pro 1` *(Druze 4.5% in `shi`)* | `6 / 26 / 40 / 28` | `5%` | `3%` | CIA World Factbook / KAS Consensus |

---

### 2.2 Religiosity Archetype Presets (`R1`–`R7`) for Remaining 145 Sovereigns

To keep `v0.19.2` compact while preserving empirical variance across every remaining sovereign in `fullearth.go`, each of the 145 remaining countries binds to its own exact affiliation vector (§2.3) plus one calibrated `ReligiosityArchetype`:

| Archetype | `Sec / Cul / Obs / Dev` (`100%`) | Default `IntF%` | Default `YouthSwitch%` | Empirical Cohort Anchor (Pew / WVS Wave 7) |
| :--- | :---: | :---: | :---: | :--- |
| **`R1`** *(Highly Secular)* | `58 / 31 / 8 / 3` | `32%` | `28%` | Nordics (`SWE`/`DNK`/`NOR`/`FIN`/`ISL`), `NLD`, `EST`, `NZL`, `HKG`/`MAC`, `URY`, `CUB`, `PRK` |
| **`R2`** *(Secularized Cultural)* | `36 / 44 / 14 / 6` | `24%` | `20%` | `AUT`, `HUN`, `SVN`, `SVK`, `LVA`, `LTU`, `PRT`, `IRL`, `BGR`, `BLR`, `ALB`, `AZE`, `TWN`, `MNG`, `ARG`, `CHL` |
| **`R3`** *(Post-Soviet / Balkan Cultural)* | `20 / 54 / 19 / 7` | `14%` | `9%` | `SRB`, `MNE`, `MKD`, `MDA`, `HRV`, `ROU`, `GRC`, `CYP`, `BIH`, `ARM`, `GEO`, `UZB`, `KGZ`, `TJK`, `TKM` |
| **`R4`** *(Moderate Pluralist)* | `14 / 38 / 32 / 16` | `15%` | `12%` | Andean/Caribbean/Central LatAm, `MLT`, `PRI`, `MUS`, `SYC`, `CPV`, Theravada SE Asia (`THA`/`KHM`/`LAO`/`BTN`), `FJI`, `TUN` |
| **`R5`** *(Devout LatAm / Asia-Pacific)* | `5 / 23 / 42 / 30` | `8%` | `7%` | Northern Triangle (`GTM`/`HND`/`SLV`/`NIC`), `HTI`, `LKA`, `NPL`, `MMR`, `TLS`, Melanesia/Polynesia, Southern Africa (`BWA`/`NAM`/`LSO`/`SWZ`) |
| **`R6`** *(Devout MENA / Islamic)* | `2 / 12 / 38 / 48` | `2%` | `1%` | Gulf (`BHR`/`KWT`/`OMN`), Levant/Maghreb/Sahel (`JOR`/`IRQ`/`MAR`/`DZA`/`LBY`/`SYR`/`YEM`/`SDN`/`MRT`/`PSE`/`SEN`/`MLI`/`NER`/`GMB`/`GIN`), `AFG`, `BRN`, `MDV`, `SOM`, `DJI` |
| **`R7`** *(Devout Sub-Saharan Africa)* | `1 / 8 / 36 / 55` | `6%` | `2%` | East/Central/West Africa (`TZA`, `UGA`, `AGO`, `CIV`, `CMR`, `RWA`, `ZMB`, `ZWE`, `MOZ`, `COG`, `GAB`, `MDG`, `MWI`, `BFA`, `TCD`, `BEN`, `TGO`, `SLE`, `LBR`, `BDI`, `SSD`) |

---

### 2.3 Complete Remaining 145-Country Master Table (`41 + 145 = 186` Exact Coverage)

Every ISO3 emitted by `internal/storage/fullearth.go` outside the 41 profiles in §2.1 is explicitly mapped below (Pew GRL 2020/2025, CIA World Factbook, national censuses). **Zero countries fall back to a regional default.**

#### A. North America (1 Remaining; `USA`/`CAN`/`MEX` in §2.1 — Total 4)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: |
| `PRI` | Puerto Rico | `cat 56, pro 33, una 10, ind 1` | `R4` |

#### B. Europe (36 Remaining; 11 in §2.1 — Total 47)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `ALB` | Albania | `sun 46, una 28, cat 10, ort 10, shi 6` *(Bektashi)* | `R2` | `LIE` | Liechtenstein | `cat 70, una 15, pro 8, sun 6, ort 1` | `R2` |
| `AND` | Andorra | `cat 88, una 9, sun 2, pro 1` | `R2` | `LTU` | Lithuania | `cat 74, una 20, ort 4, pro 1, sun 1` | `R2` |
| `ARM` | Armenia | `ort 95, una 3, cat 1, pro 1` | `R3` | `LUX` | Luxembourg | `cat 52, una 38, pro 4, sun 3, ort 3` | `R1` |
| `AUT` | Austria | `cat 50, una 31, sun 8, ort 6, pro 4, shi 1` | `R2` | `LVA` | Latvia | `pro 36, cat 22, una 21, ort 20, sun 1` | `R2` |
| `AZE` | Azerbaijan | `shi 65, sun 30, ort 3, una 2` | `R2` | `MCO` | Monaco | `cat 78, una 15, pro 4, jew 2, ort 1` | `R2` |
| `BGR` | Bulgaria | `ort 65, una 22, sun 10, pro 2, cat 1` | `R2` | `MDA` | Moldova | `ort 90, una 6, pro 3, cat 1` | `R3` |
| `BIH` | Bosnia & Herz. | `sun 51, ort 31, cat 15, una 3` | `R3` | `MKD` | N. Macedonia | `ort 61, sun 34, una 4, cat 1` | `R3` |
| `BLR` | Belarus | `ort 72, una 16, cat 10, pro 1, sun 1` | `R2` | `MLT` | Malta | `cat 83, una 9, sun 4, ort 2, pro 1, hin 1` | `R4` |
| `CYP` | Cyprus | `ort 72, sun 22, cat 3, una 2, pro 1` | `R3` | `MNE` | Montenegro | `ort 71, sun 20, una 5, cat 4` | `R3` |
| `DNK` | Denmark | `pro 70, una 23, sun 5, cat 1, ort 1` | `R1` | `NLD` | Netherlands | `una 58, cat 16, pro 14, sun 6, hin 2, bud 1, ort 1, shi 1, jew 1` | `R1` |
| `EST` | Estonia | `una 64, ort 20, pro 13, cat 1, sun 1, ind 1` | `R1` | `NOR` | Norway | `pro 65, una 26, sun 4, cat 3, ort 1, bud 1` | `R1` |
| `FIN` | Finland | `pro 63, una 33, ort 2, sun 2` | `R1` | `PRT` | Portugal | `cat 80, una 15, pro 3, ort 1, sun 1` | `R2` |
| `GEO` | Georgia | `ort 83, sun 9, una 4, shi 2, cat 1, pro 1` | `R3` | `ROU` | Romania | `ort 84, pro 7, cat 5, una 3, sun 1` | `R3` |
| `GRC` | Greece | `ort 82, una 12, sun 4, cat 1, pro 1` | `R3` | `SMR` | San Marino | `cat 89, una 9, pro 1, ort 1` | `R2` |
| `HRV` | Croatia | `cat 79, una 14, ort 4, sun 2, pro 1` | `R3` | `SRB` | Serbia | `ort 82, una 8, cat 4, sun 4, pro 2` | `R3` |
| `HUN` | Hungary | `cat 44, una 39, pro 16, ort 1` | `R2` | `SVK` | Slovakia | `cat 60, una 30, pro 8, ort 2` | `R2` |
| `IRL` | Ireland | `cat 69, una 19, pro 6, ort 3, sun 2, hin 1` | `R2` | `SVN` | Slovenia | `cat 66, una 27, sun 3, ort 3, pro 1` | `R2` |
| `ISL` | Iceland | `pro 69, una 25, cat 4, ind 1, sun 1` | `R1` | `SWE` | Sweden | `pro 53, una 35, sun 7, cat 2, ort 2, shi 1` | `R1` |

#### C. East & Central Asia (9 Remaining; 4 in §2.1 — Total 13)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `HKG` | Hong Kong | `una 52, pro 14, shf 13, bud 11, cat 5, sun 4, hin 1` | `R1` | `TJK` | Tajikistan | `sun 94, shi 4, ort 1, una 1` | `R3` |
| `KGZ` | Kyrgyzstan | `sun 88, ort 8, una 3, pro 1` | `R3` | `TKM` | Turkmenistan | `sun 93, ort 5, una 2` | `R3` |
| `MAC` | Macao | `una 44, shf 24, bud 20, cat 8, pro 2, sun 1, hin 1` | `R1` | `TWN` | Taiwan | `shf 36, bud 29, una 27, pro 6, cat 2` | `R2` |
| `MNG` | Mongolia | `bud 52, una 41, sun 3, ind 3, pro 1` | `R2` | `UZB` | Uzbekistan | `sun 92, ort 4, shi 2, una 2` | `R3` |
| `PRK` | North Korea | `una 71, shf 16, ind 10, bud 2, pro 1` | `R1` | | | | |

#### D. South & Southeast Asia (11 Remaining; 8 in §2.1 — Total 19)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `AFG` | Afghanistan | `sun 85, shi 14, sik 1` | `R6` | `MDV` | Maldives | `sun 98, hin 1, bud 1` *(citizens 100% Sunni)* | `R6` |
| `BRN` | Brunei | `sun 81, bud 7, cat 5, pro 4, una 2, ind 1` | `R6` | `MMR` | Myanmar | `bud 88, pro 5, sun 4, cat 1, hin 1, ind 1` | `R5` |
| `BTN` | Bhutan | `bud 75, hin 23, pro 1, ind 1` | `R4` | `NPL` | Nepal | `hin 81, bud 8, sun 5, ind 4, pro 2` | `R5` |
| `KHM` | Cambodia | `bud 96, sun 2, pro 1, ind 1` | `R4` | `THA` | Thailand | `bud 93, sun 5, pro 1, cat 1` | `R4` |
| `LAO` | Laos | `bud 65, ind 31, pro 2, cat 1, una 1` | `R4` | `TLS` | Timor-Leste | `cat 97, pro 2, sun 1` | `R5` |
| `LKA` | Sri Lanka | `bud 70, hin 13, sun 10, cat 6, pro 1` | `R5` | | | | |

#### E. Middle East & North Africa (14 Remaining; 8 in §2.1 — Total 22)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `BHR` | Bahrain *(res.)* | `shi 48, sun 26, hin 10, cat 9, pro 4, bud 2, una 1` | `R6` | `MRT` | Mauritania | `sun 100` | `R6` |
| `DZA` | Algeria | `sun 98, una 1, cat 1` | `R6` | `OMN` | Oman *(res.)* | `sun 80, shi 6, hin 6, cat 4, pro 2, bud 1, una 1` *(Ibadi in `sun`)* | `R6` |
| `IRQ` | Iraq | `shi 62, sun 35, cat 1, ort 1, ind 1` *(Yazidi in `ind`)* | `R6` | `PSE` | Palestine | `sun 97, ort 2, cat 1` | `R6` |
| `JOR` | Jordan | `sun 95, ort 3, cat 1, una 1` | `R6` | `SDN` | Sudan | `sun 92, pro 3, ind 3, cat 2` | `R6` |
| `KWT` | Kuwait *(res.)* | `sun 56, shi 20, cat 10, hin 8, pro 4, bud 2` | `R6` | `SYR` | Syria | `sun 74, shi 15, ort 7, cat 3, una 1` *(Alawite/Druze in `shi`)* | `R6` |
| `LBY` | Libya | `sun 97, ort 2, cat 1` | `R6` | `TUN` | Tunisia | `sun 97, una 2, cat 1` | `R4` |
| `MAR` | Morocco | `sun 98, una 1, cat 1` | `R6` | `YEM` | Yemen | `sun 64, shi 35, hin 1` *(Zaydi Shia ~35%)* | `R6` |

#### F. Latin America, Caribbean & Oceania (38 Remaining; `BRA`/`AUS` in §2.1 — Total 40)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `ARG` | Argentina | `cat 63, una 20, pro 15, jew 1, sun 1` | `R2` | `HTI` | Haiti | `cat 55, pro 31, ind 10, una 4` *(Vodou in `ind`)* | `R5` |
| `ATG` | Antigua & Barb. | `pro 76, una 12, cat 8, ind 4` | `R4` | `JAM` | Jamaica | `pro 69, una 23, ind 6, cat 2` *(Rastafari in `ind`)* | `R4` |
| `BHS` | Bahamas | `pro 78, cat 12, una 8, ind 2` | `R4` | `KNA` | St. Kitts & Nev. | `pro 78, una 12, cat 6, hin 2, ind 2` | `R4` |
| `BLZ` | Belize | `cat 40, pro 38, una 19, ind 2, hin 1` | `R4` | `LCA` | Saint Lucia | `cat 57, pro 34, una 7, ind 2` | `R4` |
| `BOL` | Bolivia | `cat 70, pro 19, una 8, ind 3` | `R4` | `NIC` | Nicaragua | `cat 47, pro 39, una 13, ind 1` | `R5` |
| `BRB` | Barbados | `pro 71, una 21, cat 4, ind 3, sun 1` | `R4` | `NZL` | New Zealand | `una 56, pro 23, cat 11, hin 3, sun 2, ind 2, bud 2, sik 1` | `R1` |
| `CHL` | Chile | `cat 54, una 29, pro 16, ind 1` | `R2` | `PAN` | Panama | `cat 63, pro 26, una 9, ind 1, sun 1` | `R4` |
| `COL` | Colombia | `cat 71, pro 18, una 10, ind 1` | `R4` | `PER` | Peru | `cat 74, pro 17, una 8, ind 1` | `R4` |
| `CRI` | Costa Rica | `cat 53, pro 25, una 21, ind 1` | `R4` | `PNG` | Papua New Guinea | `pro 70, cat 26, ind 3, una 1` | `R5` |
| `CUB` | Cuba | `cat 55, una 25, ind 14, pro 6` *(Santería in `ind`)* | `R1` | `PRY` | Paraguay | `cat 84, pro 11, una 4, ind 1` | `R4` |
| `DMA` | Dominica | `cat 58, pro 32, una 8, ind 2` | `R4` | `SLB` | Solomon Islands | `pro 76, cat 20, ind 3, una 1` | `R5` |
| `DOM` | Dominican Rep. | `cat 54, pro 28, una 16, ind 2` | `R4` | `SLV` | El Salvador | `cat 45, pro 40, una 14, ind 1` | `R5` |
| `ECU` | Ecuador | `cat 74, pro 15, una 10, ind 1` | `R4` | `SUR` | Suriname | `pro 26, hin 24, cat 23, sun 20, ind 4, una 3` | `R4` |
| `FJI` | Fiji | `pro 56, hin 28, cat 9, sun 6, una 1` | `R4` | `TON` | Tonga | `pro 82, cat 14, una 2, ind 2` | `R5` |
| `GRD` | Grenada | `pro 52, cat 36, una 9, ind 3` | `R4` | `TTO` | Trinidad & Tob. | `pro 37, cat 22, hin 18, una 15, sun 5, ind 3` | `R4` |
| `GTM` | Guatemala | `cat 45, pro 43, una 10, ind 2` | `R5` | `URY` | Uruguay | `una 44, cat 43, pro 11, ind 1, jew 1` | `R1` |
| `GUY` | Guyana | `pro 54, hin 25, cat 7, sun 7, una 5, ind 2` | `R4` | `VCT` | St. Vincent | `pro 77, una 11, cat 7, ind 5` | `R4` |
| `HND` | Honduras | `cat 44, pro 44, una 11, ind 1` | `R5` | `VEN` | Venezuela | `cat 68, pro 22, una 8, ind 2` | `R4` |
| | | | | `VUT` | Vanuatu | `pro 78, cat 13, ind 6, una 3` | `R5` |
| | | | | `WSM` | Samoa | `pro 79, cat 19, una 1, ind 1` | `R5` |

#### G. Sub-Saharan Africa (36 Remaining; 5 in §2.1 — Total 41)

| ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. | ISO3 | Country | Affiliation Breakdown (Exact %, Sum = 100%) | Rel. |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :---: |
| `AGO` | Angola | `cat 54, pro 38, ind 5, una 2, sun 1` | `R7` | `MLI` | Mali | `sun 94, ind 3, cat 2, pro 1` | `R6` |
| `BDI` | Burundi | `cat 62, pro 28, ind 6, sun 3, una 1` | `R7` | `MOZ` | Mozambique | `pro 33, cat 28, sun 19, una 14, ind 6` | `R7` |
| `BEN` | Benin | `sun 28, cat 26, pro 23, ind 20, una 3` *(Vodun)* | `R7` | `MUS` | Mauritius | `hin 49, cat 26, sun 17, pro 6, una 1, bud 1` | `R4` |
| `BFA` | Burkina Faso | `sun 63, cat 20, ind 9, pro 7, una 1` | `R7` | `MWI` | Malawi | `pro 63, cat 17, sun 14, una 3, ind 3` | `R7` |
| `BWA` | Botswana | `pro 72, una 16, cat 7, ind 4, sun 1` | `R5` | `NAM` | Namibia | `pro 74, cat 21, ind 3, una 2` | `R5` |
| `CIV` | Cote d'Ivoire | `sun 43, cat 19, pro 18, una 15, ind 5` | `R7` | `NER` | Niger | `sun 98, ind 1, pro 1` | `R6` |
| `CMR` | Cameroon | `cat 38, pro 31, sun 24, ind 5, una 2` | `R7` | `RWA` | Rwanda | `pro 52, cat 41, una 4, sun 2, ind 1` | `R7` |
| `COG` | Rep. of Congo | `cat 48, pro 41, ind 6, una 3, sun 2` | `R7` | `SEN` | Senegal | `sun 96, cat 3, ind 1` | `R6` |
| `CPV` | Cabo Verde | `cat 77, una 11, pro 10, sun 2` | `R4` | `SLE` | Sierra Leone | `sun 78, pro 14, cat 7, ind 1` | `R7` |
| `DJI` | Djibouti | `sun 94, cat 3, ort 2, pro 1` | `R6` | `SOM` | Somalia | `sun 100` | `R6` |
| `GAB` | Gabon | `cat 45, pro 36, sun 11, ind 5, una 3` | `R7` | `SSD` | South Sudan | `cat 37, ind 33, pro 24, sun 6` | `R7` |
| `GHA` | Ghana | `pro 61, sun 20, cat 11, ind 5, una 3` | `R7` | `SWZ` | Eswatini | `pro 82, ind 9, cat 6, una 2, sun 1` | `R5` |
| `GIN` | Guinea | `sun 88, cat 6, pro 3, ind 3` | `R6` | `SYC` | Seychelles | `cat 76, pro 11, una 6, hin 5, sun 2` | `R4` |
| `GMB` | Gambia | `sun 96, cat 3, pro 1` | `R6` | `TCD` | Chad | `sun 54, pro 22, cat 20, ind 3, una 1` | `R7` |
| `LBR` | Liberia | `pro 78, sun 12, cat 7, ind 2, una 1` | `R7` | `TGO` | Togo | `ind 28, pro 26, cat 25, sun 18, una 3` | `R7` |
| `LSO` | Lesotho | `pro 49, cat 43, ind 6, una 2` | `R5` | `TZA` | Tanzania | `pro 37, sun 34, cat 25, ind 3, una 1` | `R7` |
| `MDG` | Madagascar | `pro 43, cat 37, ind 11, una 6, sun 3` | `R7` | `UGA` | Uganda | `pro 45, cat 39, sun 14, ind 1, una 1` | `R7` |
| | | | | `ZMB` | Zambia | `pro 75, cat 20, ind 2, una 2, sun 1` | `R7` |
| | | | | `ZWE` | Zimbabwe | `pro 76, una 10, cat 8, ind 5, sun 1` | `R7` |

*(Exact Sovereign Audit: `6` Core + `35` Top-35 + `1` NA + `36` EU + `9` E/C Asia + `11` S/SE Asia + `14` MENA + `38` LatAm/Carib/Oceania + `36` SSA = **`186/186`** exact match against `internal/storage/fullearth.go`.)*

---

### 2.4 Ethnicity/Heritage & Sub-National City Coupling (`ETHNICITY_HERITAGE_SPEC.md` Integration)

In countries where national censuses show strong covariance between ethnicity/geography and religious affiliation, independent sampling produces implausible pairings (e.g., an ethnic Malay Buddhist in `SGP`, a Kano Christian Hausa in `NGA`, or an Arab-Israeli Jew in `ISR`).

**Deterministic Resolution Order inside `SampleBirthReligion(rng, iso3, cityDefID, heritageID)`:**
1. Check `HeritageReligionConditional[(iso3, heritageID)]` (when `ETHNICITY_HERITAGE_SPEC.md` supplies `primaryHeritageID`).
2. Else check `CityReligionConditional[(iso3, cityDefID)]` (regional geographic stratification such as Northern vs. Southern `NGA`, Bali vs. Java `IDN`, East vs. West `DEU`).
3. Else fall back to `CountryReligionProfileFor(iso3).Affiliations`.

| Country | Coupled Group / City Key | Conditional Distribution (Exact %, Sum = 100%) | Empirical Source |
| :--- | :--- | :--- | :--- |
| **`SGP`** | `malay` | `sun 99, una 1` | Singapore Census 2020 (Malay 98.8% Muslim) |
| **`SGP`** | `chinese` | `bud 40, una 26, pro 15, shf 12, cat 7` | Singapore Census 2020 (Chinese 40.4% Bud, 25.7% None, 21.6% Chr, 11.6% Tao) |
| **`SGP`** | `indian` | `hin 57, sun 23, cat 7, pro 6, sik 5, una 2` | Singapore Census 2020 (Indian 57.3% Hin, 23.4% Mus, 12.6% Chr) |
| **`MYS`** | `malay` | `sun 100` | Malaysia Census 2020 / Federal Constitution Art. 160 |
| **`MYS`** | `bumiputera_other` | `pro 46, cat 28, sun 20, ind 6` | Malaysia Census 2020 (Sabah/Sarawak indigenous) |
| **`MYS`** | `chinese` | `bud 76, pro 9, shf 7, una 5, cat 3` | Malaysia Census 2020 |
| **`MYS`** | `indian` | `hin 85, cat 5, pro 4, sun 4, sik 2` | Malaysia Census 2020 |
| **`NGA`** | `hausa_fulani` / `kano` | `sun 95, shi 3, pro 2` | Pew / NDHS Core North |
| **`NGA`** | `igbo` / `enugu` | `cat 66, pro 31, ind 3` | Pew / NDHS Southeast |
| **`NGA`** | `yoruba` / `lagos`, `ibadan` | `sun 45, pro 38, cat 14, ind 3` | Pew / NDHS Southwest |
| **`NGA`** | `middle_belt` / `abuja` | `pro 44, sun 32, cat 22, ind 2` | Pew / NDHS North-Central |
| **`ISR`** | `jewish_israeli` | `jew 97, una 3` *(Religiosity: Hiloni `45% sec`, Masorti `33% cul`, Dati `12% obs`, Haredi `10% dev`)* | Israel CBS 2023–2024 |
| **`ISR`** | `arab_israeli` | `sun 83, shi 8, ort 5, cat 4` *(Druze in `shi`)* | Israel CBS 2023–2024 |
| **`LBN`** | `maronite` / `sunni` / `shia` / `orthodox` / `druze` | `maronite: cat 100`; `sunni: sun 99, una 1`; `shia: shi 99, una 1`; `orthodox: ort 98, cat 2`; `druze: shi 100` | Lebanon Confessional Registry |
| **`RUS`** | `russian` | `ort 78, una 21, pro 1` | Rosstat / WVS 7 / Sreda |
| **`RUS`** | `tatar_bashkir` / `kazan` | `sun 84, una 14, ort 2` | Rosstat / Tatarstan regional survey |
| **`RUS`** | `north_caucasus` | `sun 98, una 2` | Rosstat / Caucasus regional baseline |
| **`RUS`** | `buryat_kalmyk_tuvan` | `bud 72, ind 14, una 14` | Rosstat / Sreda |
| **`DEU`** | `german_native` | `una 53, cat 24, pro 22, ort 1` *(City shift: Berlin/East `una +22pp`; Munich/Stuttgart/Cologne `cat/pro +16pp`)* | fowid 2025 East-West breakdown (`82.7%` vs `49.9%` non-church) |
| **`DEU`** | `turkish_german` | `sun 70, shi 15, una 15` *(Alevi in `shi`)* | BAMF *Muslim Life in Germany* |
| **`DEU`** | `mena_german` | `sun 80, shi 10, una 6, ort 4` | BAMF *Muslim Life in Germany* |
| **`DEU`** | `east_european_german` | `ort 42, cat 38, una 20` | Destatis / fowid |
| **`IDN`** | `bali_denpasar` | `hin 87, sun 10, pro 2, cat 1` | Dukcapil Bali 2024 |
| **`ARE`/`SAU`/`QAT`** | `citizen_national` | `ARE: sun 96, shi 4`; `SAU: sun 88, shi 12`; `QAT: sun 90, shi 10` | GCC Citizen Registries / Pew |
| **`BIH`** | `bosniak` / `serb` / `croat` | `bosniak: sun 97, una 3`; `serb: ort 96, una 4`; `croat: cat 96, una 4` | BHAS Census |

---

## 3. Empirical Weight Adjustments & Gameplay Mechanics

### 3.1 Family Tree, Generational Transmission & Worldview Evolution (`v0.13.1`)

#### A. Correlated Birth Family Spawning (`internal/sim/bootstrap.go:725-848`)
1. **Primary Parent (`mother`):** Sample `(r1, obs1)` via `SampleBirthReligion(famRNG, homeISO, birthCityDefID, primaryHeritageID)`.
2. **Co-Parent (`father`):** Compute effective interfaith probability:
   $$p_{\text{interfaith}} = \text{clamp}\!\left(\frac{\text{InterfaithRateBps}}{10\,000} \cdot M_{\text{obs}}(\text{obs1}),\; 0.005,\; 0.65\right)$$
   where $M_{\text{obs}}(\texttt{devout}) = 0.35$, $M_{\text{obs}}(\texttt{observant}) = 0.65$, $M_{\text{obs}}(\texttt{cultural}) = 1.20$, $M_{\text{obs}}(\texttt{secular}) = 1.50$.
   - With probability $1 - p_{\text{interfaith}}$: `father` inherits `r2 = r1`, with correlated observance `obs2 = clampLevel(obs1 + jitter)` (`60%` same level, `25%` ±1 step, `15%` independent affiliated draw).
   - With probability $p_{\text{interfaith}}$: `father` draws `r2 != r1` from the national/city distribution (with `2.0x` proximity weight for Christian-Unaffiliated and Catholic-Protestant pairings in Western nations, matching Pew RLS where Christian+Unaffiliated is `13%` of all U.S. marriages).
3. **Grandparents (`+52..68y`) & Aunts/Uncles (`+24..40y`):** Inherit lineage faith(s) with Pew's empirical *Age Gap in Religion* shift: grandparents step `+1` `ReligiosityLevel` with probability `0.35` in high-switching secularizing states (`YouthSwitchBps >= 1800`) and `0.10` in stable high-religiosity states (`unaffiliated` remains clamped `<= cultural`).
4. **Protagonist & Siblings Inheritance:**
   - **Same-Faith Household (`r1 == r2`):** Child initializes `ReligionID = UpbringingReligionID = r1`.
   - **Interfaith Household (`r1 != r2`):** If one parent has strictly higher `ReligiosityLevel`, child inherits that parent's faith (`75%` probability) or `unaffiliated` (`25%` if neither parent is `devout`); if equal, `50/50` deterministic split (or `unaffiliated` if both are `secular`).
   - **Baseline Child Observance:** Initializes to `round((level(obs1) + level(obs2)) / 2)` (clamped `<= cultural` if `unaffiliated`).

#### B. Ages `15–28` Generational Switching & Worldview Evolution
Grounded in Pew Research Center's *Around the World, Many People Are Leaving Their Childhood Religions* (2025) (`10%` of adults under 55 globally; `19%–35%` leaving Christianity in Western democracies; `23%` leaving Buddhism in `JPN`, `61%` in `KOR`; `<2%` leaving Islam/Hinduism in core majority states):
- **NPCs (Siblings, Children, Peers):** Evaluated deterministically once at Age `18` and once at Age `25` via `ComputeLogOdds(baseSwitchRate, factors, 0.005, 0.70)`:
  - `baseSwitchRate = float64(profile.YouthSwitchBps) / 10_000.0` (split across Age 18 `[55%]` and Age 25 `[45%]` checks).
  - **Behavioral/Contextual Log-Odds Modifiers ($\beta_i$ — ZERO innate stat bias):**
    - Upbringing `Religiosity == cultural`: **`+0.75`**; `devout` parents: **`-0.95`**.
    - Interfaith household (`mother.ReligionID != father.ReligionID`): **`+0.85`**.
    - University enrolled (`EnrolledDegree != ""`) in secularizing countries (`YouthSwitchBps >= 1500`): **`+0.30`**.
    - Residing abroad (`ResidenceCountryID != BirthCountryID`, `v0.14.0`): **`+0.35`**.
    - Upbringing `sunni_islam`/`shia_islam`/`hindu`/`sikh` inside majority home country: **`-1.20`** (matches Pew's `98%–99%` core retention).
  - **Destination Transition:** `78%` of switchers transition to `unaffiliated` (`secular`), `22%` switch between locally represented faiths (e.g., `BRA`/`GTM`/`KOR` Catholic <-> Protestant; `USA` Protestant <-> Catholic/Unaffiliated). `UpbringingReligionID` stays immutable for historical provenance.
- **Protagonist Agency (`belief_worldview_crossroads`):** Between Ages `18–22` (once per life, non-coercive), surfaces a 3-way reflection storylet allowing the player to `Affirm Upbringing` (keep faith, optionally deepen observance), `Explore & Shift Path` (opens `CmdChangeBelief` selector), or `Step Back to Secular` (disaffiliate cleanly).

#### C. Player-Initiated `CmdChangeBelief` (`internal/sim/commands_social.go`)
- **Eligibility:** Age `>= 16`, `12m` engine cooldown (`CommandCooldowns["change_belief"]`), `$0` cash, `2 BW` for the current tick. Accessible via `[1] Life -> Identity & Beliefs` and `[/]` Actions Hub.
- **Modes:** `deepen_practice` (+1 level), `step_back` (-1 level), `convert` (target `ReligionID`, sets `Religiosity = cultural` or `observant`), `disaffiliate` (`unaffiliated` + `secular`).
- **Family Reaction (Calibrated, Non-Punitive):** Living `RelParent` contacts evaluate a religiosity-gated trust shift upon `convert` or `disaffiliate`: `secular`/`cultural` parents `0` penalty; `observant` parents `-4` Trust; `devout` parents `-10` Trust + one-time `family_belief_conversation` storylet with constructive reconciliation choices (`Explain Respectfully` recovers `+4` Trust; `Maintain Firm Boundary` keeps `-10` Trust, `+2` Stress).

---

### 3.2 Romance, Compatibility & Interfaith Dynamics (`v0.12.0` / `v0.12.1` / `v0.13.1`)

Integrates directly into `ROMANCE_AND_SOCIAL_SPEC.md` Section 1.3 as **Factor 7 (Belief & Values Alignment)** (`[-18, +12]` range) without perturbing secular play:

| Pair Belief State | Compatibility Delta | Ongoing Marital Strain (`v0.12.1`) | Family Opinion Delta on Marriage |
| :--- | :---: | :---: | :---: |
| Both `secular` OR both `cultural` (different faiths) | **`0`** | `0.0/mo` | `0` |
| Both `secular` OR both `cultural` (same faith) | **`+2`** | `0.0/mo` | `+2` |
| Same `ReligionID`, one `observant`/`devout` + one `cultural` | **`+6`** | `0.0/mo` | `+4` |
| Same `ReligionID`, both `observant` or `devout` | **`+12`** | `-0.2/mo` *(harmony)* | `+8` |
| Different `ReligionID`, one `observant` + one `secular`/`cultural` | **`-4`** | `0.0/mo` *(if negotiated)* | `-3` (observant in-laws) |
| Different `ReligionID`, both `observant` (or one `devout` + one `cultural`) | **`-12`** | `+0.4/mo` *(if unresolved)* | `-8` (observant/devout parents) |
| Different `ReligionID`, one `devout` + one `unaffiliated/secular` | **`-16`** | `+0.6/mo` *(if unresolved)* | `-10` (devout parents) |
| Different `ReligionID`, both `devout` | **`-18`** | `+0.8/mo` *(if unresolved)* | `-12` (both families) |

- **Assortative Partner Discovery (`social.System`):**
  - `secular`/`cultural` actors sample prospects at baseline city proportions (`1.0x–1.2x`).
  - `observant`/`devout` actors receive empirical homophily (`2.0x` observant / `3.5x` devout same-faith weight) and unlock congregation social introductions inside `community_congregation` while retaining full access to `workplace`, `university`, `hobby_club`, and `dating_app` (with optional `Shared Faith` filter on `serious_site`).
- **Interfaith Marriage Negotiation (`romance_interfaith_marriage`):**
  - Fires at `Engaged -> Married` (`CmdMarry`) ONLY if `actor.ReligionID != partner.ReligionID` AND (`max(actor.Religiosity, partner.Religiosity) >= observant` OR host country restricts domestic interfaith civil marriage: `ISR`, `LBN`, `IDN`, `MYS`, `SAU`, `EGY`, `PAK`, `IRN`).
  - Three transparent choices:
    1. **`Mutual Respect / Civil Registration`** *(in `ISR`/`LBN`: registers recognized foreign civil marriage e.g. Cyprus at `0.15x` wage fee)*: No conversion; children default to `unaffiliated` or choice at 18; clears ongoing strain (`0.0/mo`), `-4` Trust with `devout` parents only.
    2. **`Agree on Children's Upbringing`**: Designates `actor.ReligionID` or `partner.ReligionID` as household `ChildUpbringingReligionID`; resolves family friction (`+4` Trust with agreeing side), sets `0.0/mo` ongoing strain.
    3. **`Voluntary Conversion for Marriage`** *(required for domestic legal marriage to a Muslim spouse in `MYS` or Sharia civil registries unless registering abroad)*: Actor converts (or proposes partner conversion via `ComputeLogOdds`); eliminates all interfaith friction (`+12` compatibility shift).

---

### 3.3 Congregation Support, Stress Buffering & WHO Habit Abstinence (`v0.10.2` / `v0.11.1` / `v0.13.0`)

#### A. Bounded Congregation Social-Support Buffering (`STRESS_RELIEF_AND_JOY_SPEC.md`)
Grounded in [Garssen, Visser, & Pool (2021)](https://doi.org/10.1080/10508619.2020.1729570) (`48` longitudinal studies, public attendance $r = .08$, importance $r = .09$) and [VanderWeele (2017)](https://doi.org/10.1093/aje/kwx176) (`~20–30%` reduced depression incidence via communal social support):

| Status | Bandwidth Cost | Monthly Charitable Upkeep (`SFC -> HouseholdPoolID`) | Passive Main-Effect Drain *(inside `1.00/mo` cap)* | Incoming Stressor Buffer *(inside `<= 35%` cap)* | Acute Bereavement Cushion |
| :--- | :---: | :--- | :---: | :---: | :---: |
| `secular` / `cultural` / `unaffiliated` | `0 BW` | `$0` | `0.00/mo` | `0%` | `0%` |
| `observant` *(active)* | **`+3 BW`** | `$0` *(optional)* | **`-0.15/mo`** | **`-5%`** | `-12%` grief peak |
| `devout` *(active)* | **`+3 BW`** | `0.015x` median wage *(auto-waived if unemployed/frugal)* | **`-0.22/mo`** | **`-8%`** | `-20%` grief peak |

- **Hard Balance Enforcement:** `CongregationStressBuffer` feeds directly into the existing `STRESS_RELIEF_AND_JOY_SPEC.md` Section 4.1 aggregators:
  - `BufferMult = max(0.65, 1.0 - sum(buffers))` (strictly `<= 35%` total attenuation across Partner + Hobby + Pet + Housing + Therapy + Congregation).
  - `MainEffectDrain = min(1.00, sum(mainEffects))`, active ONLY while `BaseStress > max(0, AmbientStress - 10)`.
  - Counts toward `community_pillar` earned trait (`STRESS_RELIEF_AND_JOY_SPEC.md:158`).

#### B. WHO-Calibrated Habit & Abstinence Multipliers (`v0.11.1` `HEALTH_HABITS_HOBBIES_SPEC.md`)
Grounded in the [WHO Global Status Report on Alcohol and Health (2024)](https://www.who.int/publications/i/item/9789240096745) (`56%` global adult abstainers; Eastern Mediterranean lowest consumption & highest abstinence globally) and prospective substance-use epidemiology ([VanderWeele, 2017](https://doi.org/10.1093/aje/kwx176)). Modifies **habit initiation & escalation log-odds** ONLY (zero direct health stat buffs):

| `ReligionID` Group | `alcohol` Initiation Log-Odds (`Sec / Cul / Obs / Dev`) | `smoking` Initiation Log-Odds (`Sec / Cul / Obs / Dev`) | `substance` Initiation Log-Odds (`Sec / Cul / Obs / Dev`) | Empirical Calibration Rationale |
| :--- | :---: | :---: | :---: | :--- |
| **`sunni_islam`, `shia_islam`** | `0.00 / -0.45 / -1.35 / -2.40` | `0.00 / 0.00 / -0.25 / -0.50` | `0.00 / -0.20 / -0.65 / -1.10` | WHO EMRO near-universal alcohol abstinence among observant Muslims (`~0.09x` odds at `devout`); `0.00` cultural smoking preserves real `TUR` (`30%`) & `EGY`/`IDN` tobacco prevalence. |
| **`sikh`** | `0.00 / -0.35 / -1.35 / -2.40` | `0.00 / -0.60 / -1.80 / -2.60` | `0.00 / -0.25 / -0.70 / -1.20` | Explicit doctrinal *Rehat Maryada* prohibition of tobacco and intoxicants among observant/devout Sikhs. |
| **`hindu`, `buddhist`** | `0.00 / -0.25 / -0.90 / -1.50` | `0.00 / 0.00 / -0.25 / -0.50` | `0.00 / -0.15 / -0.55 / -1.00` | WHO SEARO / India NFHS & Buddhist Fifth Precept elevated abstinence among actively observant practitioners. |
| **`protestant`** | `0.00 / -0.10 / -0.55 / -1.15` | `0.00 / 0.00 / -0.30 / -0.55` | `0.00 / -0.10 / -0.55 / -1.00` | Reflects higher teetotalism across Evangelical/Pentecostal/Baptist/LDS/Adventist segments blended with mainline Protestants. |
| **`catholic`, `orthodox`, `jewish`** | `0.00 / 0.00 / -0.35 / -0.65` | `0.00 / 0.00 / -0.25 / -0.45` | `0.00 / -0.10 / -0.55 / -1.00` | Non-prohibitionist sacramental wine traditions; weekly communal accountability reduces heavy AUD onset without total alcohol prohibition. |
| **`shinto_folk`, `indigenous_traditional`, `unaffiliated`** | `0.00 / 0.00 / -0.15 / -0.30` | `0.00 / 0.00 / -0.15 / -0.30` | `0.00 / 0.00 / -0.35 / -0.65` | Baseline national WHO `AUDPrev`/`TobaccoPrev` governs initiation cleanly. |

- **Sobriety & Relapse Support (`v0.11.1`):** Active congregation (`observant`/`devout`) satisfies the non-using support condition for `lean_on_support` (`HEALTH_HABITS_HOBBIES_SPEC.md:420`) and grants `-0.30` relapse log-odds — **strictly non-stacking** with the existing `>= 2 close non-using family/friends (-0.30)` modifier (`L399`) to prevent double-dipping.

---

### 3.4 Official Fiscal, Conscription & Personal-Status Legal Hooks (`v0.13.1`, `v0.13.2`, `v0.14.3`, `v0.16.2`, `v0.19.2`)

#### A. Statutory Church Tax (*Kirchensteuer* & European Equivalents)
Executed inside `career.System.withholdIncomeTax` (`internal/systems/career/system.go:380-395`) using exact 128-bit `kernel.MulDiv`. Funds transfer `ActorID -> taxCC.HouseholdPoolID` (`"tax:church_tax"`, representing religious public-law bodies & social charities — 100% SFC conserved, zero inflation of sovereign `TreasuryID`):

| ISO3 | Statutory Name (EN / Local) | 2025–2026 Official Statutory Rate & Base | Taxed `ReligionID`s | City / Canton Precision (`fullearth.go`) | Opt-Out (`CmdChurchTaxOptOut`) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`DEU`** | Church Tax (*Kirchensteuer*) | **`8%` of PIT** (Bavaria / Baden-Württemberg) or **`9%` of PIT** (all other federal states) | `catholic`, `protestant`, `jewish` | `deu_munich` & `deu_stuttgart` -> **`8%` PIT**; `berlin`, `frankfurt`, `hamburg`, `cologne` -> **`9%` PIT** | Formal *Kirchenaustritt* (`$33` / `€30` admin fee -> `TreasuryID`); sets `ChurchTaxOptOut=true`, `0%` surcharge next tick, clamps `Religiosity <= cultural` if church-registered. |
| **`AUT`** | Church Contribution (*Kirchenbeitrag*) | **`1.1%` of gross taxable income** (private-law church assessment; deductibility approximated via `1.0%` net effective rate) | `catholic`, `protestant` | Uniform nationwide | Formal *Kirchenaustritt* (`$0` fee); immediate opt-out. |
| **`CHE`** | Church Tax (*Kirchensteuer*) | **`~1.1%` of gross** (`~10%` of cantonal tax; cantons `8%–14%`) | `catholic`, `protestant` | `che_zurich`, `che_basel`, `che_bern`, `che_zug` -> **`1.1%` gross**; **`che_geneva` & `che_lausanne` -> `0.0%`** (voluntary / state-funded) | Written parish exit (`$0` fee). |
| **`FIN`** | Church Tax (*Kirkollisvero*) | **`1.50%` of gross taxable income** (municipal range `1.0%–2.25%`) | `protestant`, `orthodox` | Uniform municipal average | Digital *eroakirkosta* exit (`$0` fee). |
| **`SWE`** | Church Fee (*Kyrkoavgift*) | **`1.05%` of gross earned income** (parish range `0.7%–1.5%`; mandatory funeral fee already inside base PIT) | `protestant` | Uniform parish average | Written exit to Church of Sweden (`$0` fee). |
| **`DNK`** | Church Tax (*Kirkeskat*) | **`0.87%` of gross taxable income** (municipal range `0.4%–1.3%`) | `protestant` | National municipal average | Parish exit notice (`$0` fee). |
| **`ISL`** | Parish Fee (*Sóknargjald*) | **`0.00%` extra surcharge** (state redirects fixed share of existing PIT to registered faith or state budget) | All registered | Flavor allocation only (`0` extra deduction) | Registry preference toggle (`$0`). |
| **`ITA`/`ESP`/`PRT`/`HUN`** | *8×1000* / *0.7%* / *1%* | **`0.00%` extra surcharge** (voluntary check-box allocation of already-paid PIT) | None (zero extra tax) | Explicitly zero-surcharge so players are never falsely double-taxed | N/A |

#### B. Conscientious-Objector Civilian Service Hook (`v0.14.3` — `GLOBAL_186_EDU_CONSCRIPTION_SPEC.md`)
- In all 20+ conscription countries with `CivilianAltMonths > 0` (`AUT`, `CHE`, `FIN`, `RUS`, `KOR`, `ISR`, `GRC`, `CYP`, `EST`, `SWE`, `DNK`, `LVA`, `LTU`, `GEO`, `TWN`, `ARM`, `MDA`, `HRV`, `KGZ`, `BRA`, `PRY`, `CUB`), secular ethical conscientious objectors retain full eligibility where national law permits.
- **Country-Specific Statutory Hooks:**
  - **`ISR`:** Arab citizens (`sunni_islam`, `shia_islam` [non-Druze], `catholic`, `orthodox`) are statutorily exempt from mandatory IDF conscription (`ConscriptionExemptQuota` with voluntary option); `jewish` + `devout` citizens unlock statutory Yeshiva/religious deferment / *Sherut Leumi* civilian alternative options inside `conscription_callup_notice`.
  - **`KOR`:** `CivilianAltMonths` (`36m` conscientious-objector alternative public service) surfaces explicitly when actor is `observant`/`devout` or holds `empathetic` trait (reflecting the 2020 Constitutional Court/MOJ sincere-conviction board).
  - **Autopilot / NPC Policy (`v0.10.3` / `v0.14.3`):** `observant`/`devout` actors in `AUT`/`CHE`/`FIN` weight Civilian Service (*Zivildienst*) `+20%` higher when choosing between active military and civilian care service.

#### C. Pluralist Personal-Status Family & Inheritance Hooks (`v0.12.1`, `v0.13.2`, `v0.19.2`)
Connects directly to `GLOBAL_186_TAX_PENSION_SPEC.md` (§1.4) and `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` (§5):
1. **Gulf Expat Civil Will Opt-Out (`ARE`, `BHR`, `QAT`):** `EffectiveForcedHeirshipForPerson` returns `common_law_free` (`0%` forced share) when `CivilWillOptOut == true` AND `ReligionID != sunni_islam && ReligionID != shia_islam` (matching UAE Federal Decree-Law No. 41/2022), while keeping `islamic_faraid` (`67%` statutory share, `33%` *Wasiyyah*) for Muslim estates.
2. **Pluralist Dual Personal-Status Estates (`SGP`, `MYS`, `IND`, `NGA`, `KEN`, `IDN`):**
   - `SGP` (AMLA) & `MYS` (Syariah Courts): `sunni_islam`/`shia_islam` estates resolve under `islamic_faraid`; all non-Muslim estates resolve under `common_law_free` (Civil Will / Women's Charter).
   - `IND`: `sunni_islam`/`shia_islam` resolve under `islamic_faraid`; Hindu/Sikh/Buddhist/Christian/unaffiliated resolve under `common_law_free` (Hindu Succession Act / Indian Succession Act).
   - `IDN`: `sunni_islam`/`shia_islam` default to `islamic_faraid`; non-Muslims resolve under `civil_law_forced` (Indonesian Civil Code *KUHPerdata*).
3. **Philippines Divorce Exception (`PHL`):** While `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` sets `PHL` `DivorceAccessTier = civil_banned` (requiring Annulment or Legal Separation for non-Muslims), `HasPersonalStatusDivorceException("PHL", rel)` returns `true` for `sunni_islam`/`shia_islam` citizens under Presidential Decree No. 1083 (*Code of Muslim Personal Laws*), unlocking Shari'a court divorce (`fault_or_wait`).

---

## 4. Compact Go Schema, Localization, UI Projection & Release Plan

### 4.1 Backward-Compatible ECS & Domain Schema (`internal/domain/modern/`)

#### A. Additive `PersonComponent` Fields (`internal/domain/modern/components.go`)
All 4 fields use `omitempty` so legacy pre-`v0.13.1` snapshots decode cleanly without migration breakage (unset `ReligionID` lazily hydrates deterministically via `SplitRNG(seed, "legacy_religion", pid, 0)` on first read):

```go
// Appended to modern.PersonComponent (internal/domain/modern/components.go):
ReligionID           string `json:"religion_id,omitempty"`            // canonical ReligionID enum
Religiosity          string `json:"religiosity,omitempty"`            // secular | cultural | observant | devout
UpbringingReligionID string `json:"upbringing_religion_id,omitempty"` // immutable childhood household faith
ChurchTaxOptOut      bool   `json:"church_tax_opt_out,omitempty"`     // true after Kirchenaustritt / parish exit
```

#### B. Core Pure Domain Module (`internal/domain/modern/religion.go`)
Imports **ONLY** `internal/kernel` (strictly compliant with `AGENTS.md` acyclic DAG Rule 1.3):

```go
package modern

import "worldline/internal/kernel"

type ReligionID string

const (
	ReligionCatholic             ReligionID = "catholic"
	ReligionProtestant           ReligionID = "protestant"
	ReligionOrthodox             ReligionID = "orthodox"
	ReligionSunniIslam           ReligionID = "sunni_islam"
	ReligionShiaIslam            ReligionID = "shia_islam"
	ReligionHindu                ReligionID = "hindu"
	ReligionBuddhist             ReligionID = "buddhist"
	ReligionJewish               ReligionID = "jewish"
	ReligionSikh                 ReligionID = "sikh"
	ReligionShintoFolk           ReligionID = "shinto_folk"
	ReligionIndigenousTrad       ReligionID = "indigenous_traditional"
	ReligionUnaffiliated         ReligionID = "unaffiliated"
)

type ReligiosityLevel string

const (
	ReligiositySecular   ReligiosityLevel = "secular"
	ReligiosityCultural  ReligiosityLevel = "cultural"
	ReligiosityObservant ReligiosityLevel = "observant"
	ReligiosityDevout    ReligiosityLevel = "devout"
)

type ChurchTaxBase uint8

const (
	ChurchTaxNone ChurchTaxBase = iota
	ChurchTaxOfPIT              // DEU: 8% or 9% of assessed PIT
	ChurchTaxOfGross            // AUT, CHE, FIN, SWE, DNK: bps of gross taxable income
	ChurchTaxAllocatedOnly      // ISL: 0% extra surcharge, redirects existing PIT
)

type ReligionWeight struct {
	ID  ReligionID `json:"id"`
	Bps uint16     `json:"bps"` // exact integer basis points; slice sums strictly to 10_000
}

type ReligiosityDist struct {
	SecularBps   uint16 `json:"secular_bps"`
	CulturalBps  uint16 `json:"cultural_bps"`
	ObservantBps uint16 `json:"observant_bps"`
	DevoutBps    uint16 `json:"devout_bps"` // sums strictly to 10_000
}

type ChurchTaxRule struct {
	CountryISO3     string            `json:"country_iso3"`
	Base            ChurchTaxBase     `json:"base"`
	RateBps         uint16            `json:"rate_bps"`          // e.g. DEU 900 (9% PIT), SWE 105 (1.05% gross)
	AltRateBps      uint16            `json:"alt_rate_bps"`      // DEU 800 (Munich/Stuttgart); CHE 0 (Geneva/Lausanne)
	AltCitySlugs    []string          `json:"alt_city_slugs,omitempty"`
	TaxedReligions  []ReligionID      `json:"taxed_religions"`
	ExitFeeUSD      kernel.Amount     `json:"exit_fee_usd"`      // 2026 real USD minor units (DEU 3300 = $33; others 0)
	LocaleNameKey   string            `json:"locale_name_key"`
}

type CountryReligionProfile struct {
	ISO3               string           `json:"iso3"`
	Affiliations       []ReligionWeight `json:"affiliations"`        // sorted canonical order; sum == 10_000
	Religiosity        ReligiosityDist  `json:"religiosity"`         // sum == 10_000
	InterfaithRateBps  uint16           `json:"interfaith_rate_bps"` // 100..3500
	YouthSwitchBps     uint16           `json:"youth_switch_bps"`    // 100..3700
	PluralPersonalLaw  bool             `json:"plural_personal_law,omitempty"` // SGP, MYS, IND, IDN, ISR, LBN, PHL, ARE, BHR, QAT
	CivilInterfaithBar bool             `json:"civil_interfaith_bar,omitempty"` // ISR, LBN, IDN, MYS, SAU, EGY, PAK, IRN
	ChurchTax          *ChurchTaxRule   `json:"church_tax,omitempty"`
}

// Pure deterministic domain helpers (zero global state, zero RNG side-effects unless *kernel.RNG passed):
// func AllCanonicalReligions() []ReligionID
// func CountryReligionProfileFor(iso3 string) (CountryReligionProfile, bool)
// func SampleBirthReligion(rng *kernel.RNG, iso3, cityDefID, heritageID string) (ReligionID, ReligiosityLevel)
// func SampleParentPairReligions(rng *kernel.RNG, iso3, cityDefID, heritageID string) (r1, r2 ReligionID, o1, o2 ReligiosityLevel)
// func EvaluateBeliefCompatibility(aRel, bRel ReligionID, aObs, bObs ReligiosityLevel) int
// func CongregationStressBuffer(rel ReligionID, obs ReligiosityLevel) (bwCost int, mainDrain float64, bufferAtten float64)
// func HabitAbstinenceLogOdds(habitKind string, rel ReligionID, obs ReligiosityLevel) float64
// func ComputeMonthlyChurchTax(iso3, cityDefID string, rel ReligionID, optOut bool, grossLocal, pitLocal kernel.Amount) kernel.Amount
// func EffectiveForcedHeirshipForPerson(iso3, baseHeirship string, civilWillOptOut bool, rel ReligionID) string
// func HasPersonalStatusDivorceException(iso3 string, rel ReligionID) bool
```

### 4.2 EN / RU Localization Key Contract (`packs/modern-2026/locale/{en,ru}.yaml`)

All labels respect `ansi.StringWidth <= 18` cells for badge/drawer slots and pass `packcheck` 100% EN/RU key parity:

| Key | English (`en.yaml`) | Russian (`ru.yaml`) |
| :--- | :--- | :--- |
| `modern.religion.catholic` | `Catholic` | `Католицизм` |
| `modern.religion.protestant` | `Protestant` | `Протестантизм` |
| `modern.religion.orthodox` | `Orthodox` | `Православие` |
| `modern.religion.sunni_islam` | `Sunni Islam` | `Суннизм` |
| `modern.religion.shia_islam` | `Shia Islam` | `Шиизм` |
| `modern.religion.hindu` | `Hindu` | `Индуизм` |
| `modern.religion.buddhist` | `Buddhist` | `Буддизм` |
| `modern.religion.jewish` | `Jewish` | `Иудаизм` |
| `modern.religion.sikh` | `Sikh` | `Сикхизм` |
| `modern.religion.shinto_folk` | `Folk / Shinto` | `Синто / Трад.` |
| `modern.religion.indigenous_traditional` | `Indigenous` | `Трад. верования` |
| `modern.religion.unaffiliated` | `Unaffiliated` | `Без религии` |
| `modern.religiosity.secular` | `Secular` | `Светская` |
| `modern.religiosity.cultural` | `Cultural` | `Культурная` |
| `modern.religiosity.observant` | `Observant` | `Соблюдающая` |
| `modern.religiosity.devout` | `Devout` | `Глубокая` |
| `modern.tax.church.deu` | `Church Tax (Kirchensteuer)` | `Церковный налог` |
| `modern.tax.church.aut` | `Church Contrib. (Kirchenbeitrag)` | `Церковный взнос` |
| `modern.tax.church.che` | `Church Tax (Cantonal)` | `Церковный налог` |
| `modern.tax.church.fin` | `Church Tax (Kirkollisvero)` | `Церковный налог` |
| `modern.tax.church.swe` | `Church Fee (Kyrkoavgift)` | `Церковный сбор` |
| `modern.tax.church.dnk` | `Church Tax (Kirkeskat)` | `Церковный налог` |
| `modern.cmd.change_belief` | `Reflect / Change Belief` | `Пересмотреть взгляды` |
| `modern.cmd.church_tax_opt_out` | `Formal Church Exit (Opt Out)` | `Выход из реестра церкви` |
| `modern.compat.shared_faith` | `Shared Faith` | `Общая вера` |
| `modern.compat.interfaith_gap` | `Interfaith Values Gap` | `Различия в вере` |

### 4.3 Compact UI Projection (`VISUAL_GUIDELINES.md` Compliant)

Strictly preserves `<= 2` top-level rounded borders, zero nested boxes, and clean `80x24` truncation via `ansi.Truncate`:
- **`[1] Life` (`About You` Identity block) & `[i]` Inspect Drawer (`internal/tui/drawer.go`):**
  - Renders 1 compact key-value line below Nationality/Identity:
    - EN: `Belief: Catholic (Cultural)` or `Belief: Sunni Islam (Observant · +3 BW)`
    - RU: `Вера: Католицизм (Культурная)` or `Вера: Суннизм (Соблюдающая · +3 БВ)`
  - When subject to active statutory church tax (`DEU`/`AUT`/`CHE`/`FIN`/`SWE`/`DNK` and `!ChurchTaxOptOut`), appends a muted inline tag in `[i]` Drawer and `[2] Career` Payslip Breakdown: `Church Tax: 9% PIT (Opt-out in [/] Hub)`.
- **`[3] People & Family` (`internal/tui/views_v01b.go`):**
  - Left contact rows stay clean (zero extra columns that break `80x24`).
  - Right `Detail & Milestones` pane adds 1 compact `Belief` row for the selected relative/partner, and surfaces `+Shared Faith` or `-Interfaith Values Gap` inside `Compatibility Breakdown` **only when `EvaluateBeliefCompatibility != 0`** (leaving secular/cultural romance panes uncluttered).
- **`[/]` Actions Hub (`v0.10.0`):** Registers `CmdChangeBelief` and `CmdChurchTaxOptOut` (hidden whenever local jurisdiction has no church tax or actor is already exempt) under `Identity & Life` with upfront `Preview()` cost/cooldown/effect badges.

### 4.4 Incremental Release Mapping & Verification Gates

| Release | Scope Delivered | Primary Files | Automated Verification Gate |
| :---: | :--- | :--- | :--- |
| **`v0.13.1`** | Core `religion.go` (12 religions, 4 religiosity levels, exact conditional math), `PersonComponent` `omitempty` fields, curated 41-country table (`Core 6 + Top 35`) + `R1–R7` defaults, correlated birth family & Age `15–28` switching, `CmdChangeBelief`, `CmdChurchTaxOptOut` (`DEU`/`AUT`/`CHE`/`FIN`/`SWE`/`DNK`), Romance Factor 7 + Interfaith negotiation, Congregation `+3 BW` bounded buffer, WHO habit abstinence multipliers, `[1] Life` / `[3] People` / `[i]` Drawer UI, EN/RU locale. | `internal/domain/modern/{components,religion}.go`, `internal/sim/{bootstrap,commands_social,queries}.go`, `internal/systems/{career,social,household,health}/system.go`, `internal/tui/{views_v01b,drawer}.go`, `packs/modern-2026/{storylets,locale/*}.yaml` | `TestReligionZeroStatBiasInvariant`, `TestKirchensteuerSFCConservation`, `TestCongregationBufferRespectsHardCap`, `TestDeterminismReligionSampling`, `layout_test.go`, `make shots` |
| **`v0.13.2`** | Pluralist personal-status estate & divorce wiring (`ARE`/`BHR`/`QAT` `CivilWillOptOut` for non-Muslims; `SGP`/`MYS`/`IND`/`IDN` dual *Faraid* vs civil; `PHL` PD 1083 Muslim divorce exception). | `internal/sim/commands_social.go`, `internal/domain/modern/religion.go` | `TestPluralistForcedHeirshipAndDivorce` + `VerifyConservation()` |
| **`v0.14.3`** | Conscientious-objector civilian service & `ISR`/`KOR` statutory conscription alignment hooks. | `internal/systems/household/system.go`, `internal/domain/modern/conscription.go` | `TestConscriptionReligionStatutoryHooks` |
| **`v0.19.0`** | `worlddata.sqlite` Schema v3 `country_religions` table & `DefaultAttributions()` additions (`pew_grl`, `wvs_wave7`, `who_gisah`). | `internal/storage/{fullearth,worlddata}.go`, `tools/ingest` | Schema v3 round-trip & `packcheck` zero-drift guard |
| **`v0.19.2`** | Full `186/186` exact per-country religion profiles (§2.1 + §2.3) + complete `HeritageReligionConditional` coupling tables (§2.4) synchronized with `ETHNICITY_HERITAGE_SPEC.md`. | `internal/domain/modern/religion.go`, `internal/storage/fullearth.go` | **`TestAll186CountriesReligionCoverage`** (asserts all 186 ISO3s present, `sum(Bps)==10_000`, `sum(Religiosity)==10_000`, zero fallback, `unaffiliated` never `observant`/`devout`, 100% EN/RU parity) |

---

## 5. Pre-Mortem & Risk Mitigation

| Failure Mode | Risk | Mitigation Built Into Spec |
| :--- | :---: | :--- |
| **Perceived Stereotyping or Stat Favoritism** | Critical | Inviolable zero-stat invariant (`TestReligionZeroStatBiasInvariant`): zero `INT`/`PHY`/`CHA`/`WIL`/`LCK` or wage modifiers; congregation buffering shares the exact `<= 35%` ceiling accessible to secular characters via hobbies/therapy/friends/pets. |
| **Impossible "Devout Unaffiliated" or Marginal Drift** | High | Conditional two-step sampler (§1.3) guarantees `unaffiliated` rolls strictly `secular` or `cultural` while algebraically conserving every country's empirical `(Sec/Cul/Obs/Dev)` marginal vector. |
| **False Church-Tax Double-Taxation in Non-Surcharge Countries** | Medium | Explicit separation between true surcharges (`DEU`/`AUT`/`CHE`/`FIN`/`SWE`/`DNK`), zero-extra-burden allocations (`ISL`, `ITA` *8×1000*, `ESP` *0.7%*), and cantonal exemptions (`CHE` Geneva/Lausanne `0%`). |
| **Player Loss of Agency on Youth Switching** | Medium | Organic Ages `15–28` switching rolls run automatically on NPCs only; the protagonist receives a single optional non-coercive `belief_worldview_crossroads` reflection storylet plus anytime `CmdChangeBelief`. |
| **186-Country Coverage Gaps or Basis-Point Drift** | Medium | Integer `uint16` basis points summing strictly to `10_000`, verified in CI by `TestAll186CountriesReligionCoverage` against live `storage.DefaultFullEarthDataset()`. |

---

## 6. Open User Alignment Questions (3 Short Decisions)

1. **Inbound Expat Church Tax Registration (`DEU`/`AUT`/`CHE`/`FIN`/`SWE`/`DNK`):** When an adult character of a taxable faith (`catholic`/`protestant`) relocates into Germany/Switzerland/Nordics, should registration default to **Auto-Enrolled** (matching real *Anmeldung* tax-class declaration, with an immediate Chronicle tip & `CmdChurchTaxOptOut` [*Kirchenaustritt*] action) or **Opt-In**? *(Recommended: **Auto-Enrolled** with transparent Chronicle notice and instant `Kirchenaustritt` button in `[/]` Hub.)*
2. **Protagonist Youth Worldview Reflection (`Ages 18–22`):** Should the protagonist's generational switching beat (`belief_worldview_crossroads`) always fire once around Ages `18–22` as an optional 3-way reflection storylet (keeping 100% player choice), or only fire in moderate/high-switching countries (`YouthSwitchBps >= 1000`)? *(Recommended: **Always fire once** at Ages `18–22` with 3 balanced choices so players in every country can organically deepen, keep, or question their upbringing.)*
3. **Sandbox Custom Birth Selector:** Should the Launch Screen Sandbox Custom Birth form include optional **`Religion` & `Religiosity`** pickers (defaulting to `Country Empirical Sample`), or keep Launch Screen minimal and rely on in-game `CmdChangeBelief`? *(Recommended: **Optional Sandbox override** defaulting to `Empirical Sample` so random birth stays 1-click while Sandbox supports exact life setups.)*

---

## Sources:

- [Pew Research Center — *How the Global Religious Landscape Changed From 2010 to 2020* (2025)](https://www.pewresearch.org/religion/)
- [Pew Research Center — *Around the World, Many People Are Leaving Their Childhood Religions* (March 2025)](https://www.pewresearch.org/religion/2025/03/26/around-the-world-many-people-are-leaving-their-childhood-religions/)
- [Pew Research Center — *2023–24 U.S. Religious Landscape Study* (February 2025)](https://www.pewresearch.org/religion/2025/02/26/decline-of-christianity-in-the-us-has-slowed-may-have-leveled-off/)
- [Pew Research Center — *The Age Gap in Religion Around the World* (2018)](https://www.pewresearch.org/religion/2018/06/13/the-age-gap-in-religion-around-the-world/)
- [Pew Research Center — *Religion in India: Tolerance and Segregation* (2021)](https://www.pewresearch.org/religion/2021/06/29/religion-in-india-tolerance-and-segregation/)
- [Pew Research Center — *Israel's Religiously Divided Society* (2016)](https://www.pewresearch.org/religion/2016/03/08/israels-religiously-divided-society/)
- [Pew Research Center — *Measuring Religion in China* (2023)](https://www.pewresearch.org/religion/2023/08/30/measuring-religion-in-china/)
- [World Values Survey (WVS) Wave 7 Cross-National Dataset (2017–2022)](https://www.worldvaluessurvey.org/WVSDocumentationWV7.jsp)
- [World Health Organization (WHO) — *Global Status Report on Alcohol and Health and Treatment of Substance Use Disorders* (2024) & GISAH](https://www.who.int/publications/i/item/9789240096745)
- [Garssen, B., Visser, A., & Pool, G. (2021) — *Does Spirituality or Religion Positively Affect Mental Health? Meta-analysis of Longitudinal Studies*, IJPR](https://doi.org/10.1080/10508619.2020.1729570)
- [VanderWeele, T. J. (2017) — *Religious Communities and Human Flourishing*, Current Directions in Psychological Science / *American Journal of Epidemiology*](https://doi.org/10.1093/aje/kwx176)
- [Forschungsgruppe Weltanschauungen in Deutschland (fowid) / DBK / EKD — *Religionszugehörigkeiten in Deutschland 2024–2025*](https://fowid.de/)
- [Singapore Department of Statistics (DOS) — *Census of Population 2020: Religion*](https://www.singstat.gov.sg/publications/reference/cop2020/cop2020-sr1)
- [KONDA Research and Consultancy — *Lifestyle Survey (Hayat Tarzları) 2024*](https://konda.com.tr/)
- [Official National Statistical Censuses & Registries: ONS UK (2021), StatCan (2021), ABS Australia (2021), Stats NZ (2023), IBGE Brazil (2022), INEGI Mexico (2020), GUS Poland (2021), CZSO Czechia (2021), Swiss FSO (2023–2024), DOSM Malaysia (2020), PBS Pakistan (2023), BBS Bangladesh (2022), Stats SA (2022), KNBS Kenya (2019), BNS Kazakhstan (2021), Israel CBS (2023–2024), CBS Netherlands (2024–2025), Svenska kyrkan / Den norske kirke / Folkekirken / EVL Finland (2024–2026)](https://www.cia.gov/the-world-factbook/)
- [PwC Worldwide Tax Summaries — Germany (*Kirchensteuer* 8%/9% PIT), Austria (*Kirchenbeitrag*), Switzerland (Cantonal Church Tax), Finland (*Kirkollisvero*), Sweden (*Kyrkoavgift*), Denmark (*Kirkeskat*)](https://taxsummaries.pwc.com/)
