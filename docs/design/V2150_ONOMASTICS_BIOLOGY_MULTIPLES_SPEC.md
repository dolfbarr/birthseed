# Birthseed `v2.16.0` Specification: Next-Gen Global Onomastics Engine, Country-Calibrated Biological Milestones & Playable Multiples

**Status:** Approved Roadmap Specification (`2026-12-21`; Wave G = `v2.16.0`)  
**Target Release:** `v2.16.0` (Wave G)  
**Predecessor:** [`V2130_V2140_MEMORY_UX_HERITAGE_SPEC.md`](./V2130_V2140_MEMORY_UX_HERITAGE_SPEC.md)  
**Architectural Constraints:** Strict acyclic package DAG (`packs` -> `internal/statsdb` -> `internal/sim`; zero `yaml.v3` in `statsdb`/`systems`), tracked file size budget `<= 300 KiB` per YAML shard (well under CI `512 KiB` hard cap), exact `uint64` Vose Alias PCG determinism (`zero math.Pow` at runtime), `omitempty` backward snapshot compatibility with `v1.0.0`/`v2.0.0`, and full EN/RU parity.

---

## 1. Next-Gen Global Onomastics Engine (`F1`)

Replaces the flat 81.5 KiB `packs/modern-2026/names.yaml` (55 uniform pools, 16–18 given / 8–12 surnames, Western-only `First Last`, zero era weighting, Slavic-only inflection) with a census-grounded, culturally authentic, bit-exact naming architecture across all 186 countries.

### 1.1 Sharded Bilingual YAML Architecture (`<= 300 KiB` Hard CI Gate)
Split `packs/modern-2026/names.yaml` into **7 regional shards** merged deterministically by `packs/loader_fs.go` (sorted keys hashed into `SimPackHash`) and validated by `packs/packcheck_world_tables.go`:
- `names_meta.yaml` (~95 KiB): 186-country `iso_culture_map`, EN/RU `nationalities`, `fem_russian_demonym_overrides`, `neutral_origin_ru`, composite `subcommunity_routes` (`iso3 × heritage × religion × city -> pool + morph + order`), `morphology_rules`, `irregular_patronymics`, `sinosphere_taboos`.
- `names_anglo_west_eu.yaml` (~240 KiB): US/UK/CA/AU/IE, African American, French, German, Dutch/Afrikaner, Italian, Nordic (SE/NO/DK/FI/IS), Greek, Celtic.
- `names_slavic_baltic.yaml` (~255 KiB): Russian, Ukrainian, Belarusian, Polish, Czech, Slovak, Bulgarian, Macedonian, Serbian, Croatian, Bosniak, Slovenian, Lithuanian, Latvian, Estonian, Albanian, Romanian, Hungarian.
- `names_east_asia.yaml` (~235 KiB): Han Chinese (`py` + `hz`), Taiwanese/HK (incl. Taiwan Indigenous routing), Japanese (incl. Ainu heritage routing), Korean (`syl`), Vietnamese, Mongolian, Tibetan, Uyghur.
- `names_south_se_asia.yaml` (~275 KiB): India (North/West/East/South Hindu, Muslim, Sikh `Singh`/`Kaur`, Christian, SC/ST neutral), Pakistani, Bangladeshi, Nepali, Sri Lankan, Burmese (Bamar/Muslim/Karen/Shan), Thai, Indonesian (Javanese/Sundanese/Balinese/Chinese-ID/Batak), Malaysian (Malay/Chinese/Indian), Filipino.
- `names_mena_central_asia.yaml` (~260 KiB): Arab (Gulf, Levantine Muslim/Christian/Druze, Egyptian Muslim/Coptic, Maghreb/Amazigh), Persian, Turkish, Kurdish, Israeli/Hebrew, Armenian, Georgian, Azerbaijani, Kazakh, Kyrgyz, Uzbek, Tajik, Turkmen.
- `names_latam_africa.yaml` (~270 KiB): Spanish (ES/LatAm), Portuguese (PT/BR), Andean/Mesoamerican Indigenous, Caribbean, Yoruba, Igbo, Hausa-Fulani, Akan/West African, Swahili/East African, Horn of Africa, South African (Zulu/Xhosa/Sotho), Malagasy, Pacific/Polynesian.

### 1.2 Era-Stratified Given Names (`1960s`/`1980s`/`2000s`/`2020s`) & Zipf Surnames
- **4-Era Cohort Weights (`w: [w60, w80, w00, w20]`)**: Every given-name entry stores 4 integer decade weights derived from primary vital-statistics registries (US SSA, UK ONS, StatCan, INSEE, GfdS, INE Spain, Rosstat/ZAGS, China MPS National Name Reports, Japan Meiji Yasuda, Korea Supreme Court *efamily*, IBGE Brazil, INEGI Mexico, Stats SA). Parents, grandparents, peers, and naturalizing adults sample from their **actual birth-decade bucket** (precomputed `uint64` Vose Alias tables in `internal/statsdb` -> O(1) draw, zero float drift).
- **`200–300` Census/Zipf-Weighted Surnames in Top-20 Macro-Pools** (`80–120` in 55+ sub-community pools): Integer weights precomputed offline using region-accurate Zipf exponents (South Korea `α ≈ 1.45` [Kim/Lee/Park ~45%], China `α ≈ 1.15` [top 5 ~31%], Japan `α ≈ 0.65` [top 10 ~10%], US `α ≈ 0.59` [US Census 2010]).

### 1.3 Faith, Sub-Community & Structural Naming Rules
- **Composite Routing `(iso3, heritageID, religionID, cityID)`**:
  - **India**: North/West/East/South Hindu (incl. Tamil Dravidian patronymic initials), Muslim, Sikh (`Singh`/`Kaur` + optional clan), Christian (Goan Portuguese / Kerala Syrian / NE), SC/ST caste-neutral/Ambedkarite options.
  - **Egypt / Lebanon / Syria**: Muslim vs Coptic Christian (strictly excluding Islamic theophoric names) vs Levantine Christian/Maronite vs Shia *Ahl al-Bayt* vs Druze clan surnames.
  - **Nigeria**: Yoruba circumstantial names + **mandatory `Taiwo` (1st twin) / `Kehinde` (2nd twin)** ritual naming, Igbo `Chi-` patronymics, Hausa-Fulani Islamic patronymics.
  - **Myanmar**: Bamar non-hereditary names with age-linked dynamic honorifics (`Maung -> Ko -> U` / `Ma -> Daw`), Karen (`Saw`/`Naw`), Shan (`Sai`/`Nang`), Burmese Muslim.
  - **Indonesia**: Javanese mononyms (1960s) -> non-hereditary 2–3 word names, Balinese birth-order + gender (`I/Ni` + `Wayan/Made/Nyoman/Ketut mod 4`), Chinese-Indonesian era shift (New Order -> Hokkien revival), Batak *marga*.
  - **Malaysia**: Malay `[Given] bin/binti [FatherGiven]`, Chinese family-first, Tamil `s/o` & `d/o`.
  - **Bosnia / Albania / Kazakhstan / South Africa**: Full faith/ethnic/era splits (incl. Kazakh 1960s `-ov/-ova` vs 2020s `-uly/-kyzy`).
- **Unicode CLDR UTS #35 Part 8 Display Order**: Store structured name tokens (`GivenEN/RU`, `PatronymicEN/RU`, `Surname1EN/RU`, `Surname2EN/RU`, `HonorificEN/RU`, `NameOrder`) so formatting respects `given_first`, `surname_first` (CN/JP/KR/VN/HU), `mononym`, and `patronymic_only` cleanly.

### 1.4 Table-Driven Feminine Surname Morphology, Patronymics & Dual Surnames
- **11-System Bi-Directional Feminine Inflection Engine (EN & RU)**:
  - Russian/Belarusian (`-ov/-ev/-in/-skiy`), Ukrainian (preserving strictly invariant `-enko`/`-ko`/`-uk`/`-ak`), Bulgarian/Macedonian, Czech/Slovak (`-ová` + fleeting `-e-` drop), Polish (adjectival `-ski -> -ska`, strictly invariant noun stems `Nowak`/`Wójcik`), Greek frozen masculine genitive (`-os -> -ou`, `-is -> -idou/-i`, invariant `-oglou`), **Lithuanian marital-status inflection** (unmarried `-aitė/-ytė/-utė` -> married `-ienė` or neutral `-ė`), Latvian (`-s/-š -> -a`, `-is -> -e`), Azerbaijani & Tajik era shift (`-ov/-ova` vs invariant native `-li`/`-zadə`/`-zoda`), and Icelandic (`-son`/`-dóttir`/`-bur`).
- **Deduplicated Patronymics & Structured Dual Surnames**:
  - Consolidate duplicated `PatronymicFromFather` between `internal/statsdb/names.go` and `internal/i18n/rumorph/rules.go`; add YAML-driven irregulars for Russian, Ukrainian (`-ович/-івна`), Belarusian (`-авіч/-аўна`), Kyrgyz (`uulu/kyzy`), Tamil (`FatherInitial. Given`), and Arabic/Malay (`bin/bint/binti`).
  - **Spanish (`[Given] [Paternal1] [Maternal1]`) & Portuguese (`[Given] [MaternalPrimary] [PaternalPrimary]`)** structured dual-surname inheritance with particle binding (`de/da/do/dos/de la`).
  - Fix the audited `spawnBirthFamily` bug (`bootstrap.go:1335-1461`) where `CountrySurnameNorm == "retain_own"` was ignored and mother received father's surname.

### 1.5 Sinosphere Taboo/Homophone Guards, Full-Graph `NameGuard` & Naturalization Adoption
- **Chinese (`chinese_bihui`) Guard**: Every entry encodes `py` (tone-stripped Pinyin syllables) + `hz`. Rejects: (1) parent/grandparent character or Pinyin syllable reuse (*bìhuì* / *yīnhuì*), (2) exact-Pinyin or syllable collisions between living siblings (supporting optional traditional *bèifèn* shared-syllable-0 mode in 1960s–1980s cohorts), (3) surname-given stuttering/inauspicious pun clashes. Supports ~7.7–8% urban maternal surname uptake (MPS).
- **Korean (`korean_syl`) Guard**: Encodes 2-syllable `syl`; rejects `given.syl[0/1] == surname.syl` (blocking `Lee + I-seo` / `Kim + Kim-*`), enforces ascendant taboo, supports optional *dollimja* in older cohorts, and enforces wife surname retention.
- **Full-Graph `NameGuard` Collision Dedupe**: Deterministic ID-sorted graph walker applied to EVERY birth, twin/triplet delivery (`reproduction_v132.go`), peer/colleague spawn (`bootstrap.go`), and pet adoption — checking protagonist, parents, siblings/twins, spouses, exes, in-laws, children, grandchildren, pets, and living city peers (`16` alias retries + seeded linear wrap-around scan guaranteeing O(1) termination and bit-exact determinism).
- **Naturalization Adopted Local Given Name**: Optional player choice (and deterministic NPC roll weighted by script/phonological distance) on acquiring foreign citizenship to adopt a **birth-era-matched** local given name from the host pool while preserving birth identity in `IdentityHistory` (`Reason: "naturalization"`, `AdoptedLocalGiven: true`) for passports, lineage, and historical chronicle rendering.

---

## 2. Country-Calibrated Biological Milestones (`F2`)

Replaces rigid age-18/49 fertility step-functions with individualized, empirically calibrated developmental & reproductive milestones (`omitempty` fields on `PersonComponent`):
- **Female Menarche**: Sampled at puberty from country/income/urban-rural/birth-era distribution anchored to Wang et al. (2024, *JAMA Network Open*, N=71,341: `12.5y` 1950–69 -> `11.9y` 2000–05 HIC) & Leone & Brown (2020, *BMJ Global Health*: `11.9–12.6y` HIC, `12.0–13.5y` South Asia, `13.5–14.5y` SSA, `+0.5–1.0y` rural/undernutrition offset, `-0.1..0.25y/decade` secular drift).
- **Male Voice Breaking & Puberty**: Sampled around `13.1–13.6y` (HIC baseline) with childhood BMI/nutrition/income lag shift and concise non-intrusive teen coming-of-age Chronicle beat.
- **Individualized Natural, Early & Surgical Menopause**:
  - Anchored to InterLACE (Mishra et al., 2017, *Human Reproduction*, N=51,450: `50.5–51.4y` HIC; `2.0%` POI `<40`, `7.6%` early `40–44`; `2.0x` smoking & underweight BMI risk) and India NFHS-5 (`46–47y` LMIC median).
  - Surgical menopause (hysterectomy/bilateral oophorectomy calibrated to CDC/NCHS NHIS & NFHS-5 rates) ending natural fertility immediately and applying documented `<45y` CVD/osteoporosis health modifiers (`+30–40%` hazard) with HRT/clinical care mitigation.
  - Wire individualized `MenopauseAge` smoothly into `CanConceive` and `ageFecundabilityFactor` (`relationships_v122.go:257-298`), replacing the hard age-49 cutoff.

---

## 3. Playable & Reproductive Identical (MZ) vs. Fraternal (DZ) Twins & Triplets (`F3`)

Grounded in Monden, Pison & Smits (2021, *Human Reproduction*, 165 countries) & CDC/NCHS Vital Statistics (strictly separating *deliveries per 1,000 deliveries* from *individuals per 1,000 live births*):
- **Global & Maternal-Age Decomposition**:
  - **Monozygotic (MZ)**: Globally constant `4.0 / 1,000` deliveries across all eras and regions.
  - **Dizygotic (DZ)**: Country + maternal-age + ART driven (`Benin ~27/1,000`, `Nigeria >20/1,000`, SSA `17–18/1,000`, Europe/NA `14–16/1,000`, East Asia `6–9/1,000`; maternal peak ages `35–39`).
  - **Triplets**: Spontaneous `~0.11 / 1,000` deliveries (`~1 in 9,000`) + ART `~0.74 / 1,000` births under modern SET rules (`trizygotic`, `dizygotic`, or rare `monozygotic`).
- **True Biological Zygosity**:
  - Add `MultipleBirthGroupID uint64`, `Zygosity string` (`"mz"` | `"dz"` | `"tz"`), and `BirthOrderInMultiple int` (`omitempty`) on `PersonComponent`.
  - **MZ siblings** share identical `BiologicalSex`, `Heritage`, high-correlation (`r ≈ 0.85`) `InnateAttributes`, `LatentAptitudes`, `CongenitalTraits`, and Age-5 `Temperament`. **DZ siblings** draw independently (same parental heritability as non-twin siblings).
- **Playable Twin/Triplet Protagonist (`bootstrap.go`)**:
  - Protagonists can now be born as an identical/fraternal twin or triplet at realistic birth-country rates (plus Sandbox launch toggle), spawning same-`BirthTick` twin/triplet sibling(s) with elevated baseline sibling bond, twin-milestone storylets, and Yoruba `Taiwo`/`Kehinde` integration.

---

## 4. Custom Birth Studio — Deep Character Creator (`F4`)

Expands `LaunchOptions` (`internal/sim/bootstrap.go:39-60`, already supporting 14 overrides) into a full-featured, engine-faithful Character Creator across both WebUI/Electron (`[F5]` Launch Modal) and TUI (`LaunchScreen`):
- **Interactive Name Picker & Dice Roller (Powered by `F1` Onomastics Pools)**:
  - Pick Given Name, Patronymic, and Surname(s) directly from the selected country/era/heritage/religion pool via searchable selector OR 1-click Dice Roll (`Roll Given` / `Roll Surname` / `Roll Full Name`) OR optional free-text custom input, with live EN/RU feminine-inflection and CLDR order preview.
- **Birth Calendar, Dual Heritage & Family Circumstances**:
  - Explicit **Birth Month (`1..12`)** selector (interacting with school cutoffs & seasonal festivals), optional **Secondary Parent Ethnicity** (`SecondaryEthnicityOverride` for custom blended `[]HeritageShare`), **Family Structure** (`two_parents` | `single_parent` | `orphan_kin` | `orphan_foster`), **Multiple Birth Toggle** (`single` | `mz_twin` | `dz_twin` | `triplet`), contextual **Social Stratum / Caste / Traditional Livelihood** picker, and **Birth Registration** override. *(Banking Tier picker mounts progressively in `v2.18.0`; Disability/Neurodivergence picker mounts progressively in `v2.19.0`.)*
- **Balanced Point-Buy vs. Sandbox Customization & `"Wildcard Roll"` Premise Button**:
  - **Balanced Point-Buy Mode** (`[Custom]`) vs **Free Sandbox Sliders Mode** (`[Sandbox]`), plus a 1-click **`"Wildcard Roll"` Fun Premise Button** sampling a colorful city/era/age/family hook preview before launch.
- **Live Procedural Portrait Preview & Local Presets**:
  - WebUI/Electron renders `buildAgingPortraitSVG` live as the user edits sex, heritage, era, and age; save/load named character build presets locally in `config.yaml` / SQLite.

---

## 5. Verification & Acceptance Gate (`v2.16.0`)
1. `packs/packcheck_world_tables.go`: every names shard `<= 300 KiB`, 186/186 ISO3 routing, zero missing EN/RU pairs, zero zero-weight alias pools, zero `math.Pow` in `internal/statsdb`.
2. Automated onomastics property tests across `10,000` generated families covering all 11 feminine-inflection systems, Spanish/Portuguese dual-surname inheritance, Sinosphere *bìhuì*/homophone & Korean surname-syllable collision rate = `0.0%`, full-graph `NameGuard` collision rate = `0.0%`, and birth-era cohort distribution checks (`1960` vs `2026`).
3. Empirical moment tests for menarche/menopause/MZ-DZ twinning rates (`Monden 2021` SSA vs East Asia spread) + `make check`, `TestDeterminism -count=5`, `v1.0.0`/`v2.0.0` golden compat, Playwright E2E + `axe-core`, and visual screenshot inspection.
