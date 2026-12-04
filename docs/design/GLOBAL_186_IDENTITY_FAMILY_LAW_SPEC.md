# Worldline 186-Country Identity, Same-Sex Partnership & Parenting Law Specification

- **Target Document Path:** `docs/design/GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md`
- **Target Releases:** `v0.13.1` (Core 5-Axis Identity & Family Law Model, `CmdEnterCivilUnion`, Split Legal/Clinical Gender Transition, Gated Adoption/IVF/Surrogacy law rules gating `v0.13.2` `CmdFamilyPlan`), `v0.14.0`–`v0.14.1` (Foreign Union Recognition, Spousal Visas & SOGIESC Persecution Asylum), `v0.17.0` (Discreet Mode, Public-Expression Citations & Criminal Exposure Guardrails), `v0.19.0` (`worlddata.sqlite` Schema v3 & Attributions), `v0.19.2` (Full `186/186` Sovereign Rollout)
- **Codebase & Spec Baseline Audited:** `internal/storage/fullearth.go` (`186` exact ISO3 sovereigns), `internal/domain/modern/components.go`, `docs/design/GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, `docs/design/ROMANCE_AND_SOCIAL_SPEC.md`, `docs/design/RELIGION_BELIEF_SPEC.md`, `docs/design/GLOBAL_MOBILITY_NOMAD_SPEC.md`, `docs/design/CRIME_JUSTICE_HAZARDS_SPEC.md`
- **Neutrality & Engineering Invariants:** Models statutory law and empirical public-opinion surveys strictly as neutral simulation constraints; **zero innate stat modifiers** (`INT`, `PHY`, `CHA`, `WIL`, `LCK`, wages, or career caps) may ever attach to any `BiologicalSex`, `GenderIdentity`, or `RomanticOrientation`; zero kernel rewrites; acyclic package DAG (`internal/domain/modern` imports only `internal/kernel`); 100% deterministic offline lookup (`kernel.SplitRNG`, sorted iteration); strict Stock-Flow Consistency (`VerifyConservation() == nil`); backward-compatible `omitempty` JSON fields; `100%` EN/RU `packcheck` parity; `186/186` exact ISO3 sovereign coverage.

---

## 1. Codebase & Cross-Spec Audit Reconciliation

Auditing the live repository and committed design specifications surfaced **7 concrete structural gaps** that this specification closes with zero ambiguity:

| # | Audited File & Reference | Verified Gap / Discrepancy | Reconciliation Contract in This Spec |
| ---: | :--- | :--- | :--- |
| 1 | `internal/storage/fullearth.go` (`L425–631`) | Emits **186 exact ISO3 codes** (`66` curated anchors + `120` extended sovereigns across 7 regions: `north_america` 4, `europe` 47, `east_asia` 13, `south_southeast_asia` 19, `mena` 22, `latin_america_oceania` 40, `sub_saharan_africa` 41). `DefaultAttributions()` has 10 open datasets and zero SOGIESC/family-law attributions. | Maps every single one of the **186** ISO3 codes (`0` missing, `0` extra) in Section 3 and adds `ilga_world`, `williams_gai`, and `equaldex` attributions in `v0.19.0`. |
| 2 | `docs/design/GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` (`L167–170`, `L200–360`) | Section 5.1 enumerates exact `GenderLGRTier` counts (`self_id`: `27`, `medical_gated`: `49` [inline note corrects `47 -> 49`], `restricted`: `110` = `186`), **but Section 6.6–6.7 was saved truncated at line 357 (`LCA`), omitting 57 rows** (`16` LatAm/Oceania + `41` Sub-Saharan Africa). Also combines legal gender marker change and medical transition into one tier. | Preserves **100% bit-for-bit reconciliation** with all `186` `GenderLGRTier` assignments (`27 S / 49 M / 110 R`), restores the omitted 57 rows explicitly, and splits Axis 4 into `GenderLGRTier` (legal marker) + `GenderMedTier` (adult clinical HRT/surgery). |
| 3 | `docs/design/ROMANCE_AND_SOCIAL_SPEC.md` (`L246–266`, `L393`) | (a) §2.2 prose casually lists `TUR` and `IRN` as `restricted` examples, conflicting with `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` §5.1/§6.5 where both are `medical_gated` (`TUR` Civil Code Art. 40; `IRN` judicial/surgical route). (b) §4.1 reduces partnership law to a single boolean `SameSexMarriageLegal`, collapsing civil unions (`ITA`, `CZE`, `HRV`, `ISR`, `JPN`), legal-unrecognized (`SGP`, `IND`, `POL`), and criminalized (`NGA`, `UGA`, `SAU`) states. (c) §2.3 `ReproPolicyTier` conflates adoption, IVF, and surrogacy rules. | (a) Locks `TUR` and `IRN` to `GenderLGRTier = medical_gated` (`M`) + `GenderMedTier = clinical_gated` (`G`), superseding the §2.2 prose example. (b) Replaces binary `SameSexMarriageLegal` with closed `SameSexUnionTier` (`ME`/`CU`/`UL`/`CP`/`CC`) + `PublicExpressionRestricted` + `ForeignUnionRecognition`. (c) Replaces coarse `ReproPolicyTier` with explicit `SameSexParentingTier` (`JA`/`SL`/`PR`) + `SurrogacyRegime` (`COM`/`ALT`/`HET`/`BAN`). |
| 4 | `docs/design/RELIGION_BELIEF_SPEC.md` (`L374–379`, `L438–446`) | Encodes pluralist personal-status family codes in `ISR`, `LBN`, `MYS`, `IDN`, `SGP`, `PHL` (e.g., `ISR`/`LBN` lacking domestic civil marriage; `MYS`/`SGP` dual Syariah vs civil jurisdiction; `IDN` religious marriage & Jan 2026 KUHP; `PHL` `civil_banned` divorce with Muslim PD 1083 exception). | Synchronizes every pluralist state cleanly: `ISR` (`CU` foreign civil marriage registration -> full spousal/parenting parity), `LBN` (`CP` Art. 534 + confessional marriage courts), `MYS` (`CP` federal Sec. 377A/B + state Sharia), `IDN` (`UL*` Jan 2026 KUHP complaint-based extramarital cohabitation + Aceh Sharia), `SGP` (`UL` post-Sec. 377A repeal + Art. 156 parliamentary marriage definition), `PHL` (`UL` legal privately, civil marriage opposite-sex only). |
| 5 | `docs/design/GLOBAL_MOBILITY_NOMAD_SPEC.md` (`L224–258`) | §2.4 `VisaSpouseFamily` assumes any `RelSpouse` qualifies uniformly worldwide, ignoring countries that deny same-sex spousal visas or convert foreign marriages to civil unions. §2.6 `VisaAsylum` gates eligibility solely on macro `Stability < 35` / `SanctionRisk >= 0.70`, locking out SOGIESC persecution claims from macro-stable criminalizing nations (e.g., `SAU`, `ARE`, `MYS`, `UGA`, `GHA`, `RUS`). | Wires destination `ForeignUnionRecognition` into `VisaSpouseFamily` eligibility and extends §2.6 `VisaAsylum` with a strictly empirical **SOGIESC Persecution Asylum** eligibility channel grounded in UNHCR/EUAA guidelines. |
| 6 | `docs/design/CRIME_JUSTICE_HAZARDS_SPEC.md` (`L139–160`) | Justice loop (`PendingCase`, arrest booking, trial/plea, prison) handles T1–T3 economic/street crimes only; lacks a non-punitive, player-agency-preserving model for discreet relationships and administrative/criminal exposure in `CP`/`CC`/`PublicExpressionRestricted` jurisdictions. | Adds opt-in `discreet_mode` (default `true` in `CP`/`CC`/`ExprRestr` jurisdictions), telegraphed administrative citation / police-scrutiny storylets, and a guaranteed **Emergency Flight / Asylum Exit** choice preventing sudden cheap-shot character deaths. |
| 7 | 2024–2026 Statutory Updates | Recent global legislative and judicial shifts post-2023 need authoritative 2026 baselines (`THA` Jan 2025, `LIE` Jan 2025, `EST` Jan 2024, `GRC` Feb 2024, `NPL` June 2026 SC final verdict, `CZE` Jan 2025, `LVA` July 2024, `LTU` Apr 2025 CC, `DEU` SBGG Nov 2024, `SWE` LGR 2025, `NAM` June 2024, `DMA` Apr 2024, `LCA` July 2025, `TTO` Mar 2025 CoA reversal, `MLI` Dec 2024, `BFA` Sept 2025, `IRQ` Apr 2024, `GEO` Sept 2024, `BGR` Aug 2024, `ITA` Oct 2024 extraterritorial surrogacy, `GRC` Law 5197/2025, `IDN` KUHP Jan 2026). | All 186 rows reflect verified 2024–2026 statutory and high-court status anchored to ILGA World Database, Equaldex, Williams Institute GAI, and national enactments. |

---

## 2. Closed 5-Axis Legal & Social Taxonomy (Zero Ambiguity)

Every country in `fullearth.go` holds one exact `CountryIdentityFamilyLaw` record composed of **5 primary closed axes** plus **2 orthogonal structural flags** (`PublicExpressionRestricted`, `ForeignUnionRecognition`) and optional **city-level sub-national overrides** (for federal/autonomous legal divergence such as `NGA` Kano Sharia code).

### 2.1 Axis 1 — `SameSexUnionTier` + Orthogonal Flags

| Code | Canonical Go Enum | Exact Statutory Definition | `186` Count | Primary Simulation Effects (`v0.13.1`, `v0.14.1`, `v0.17.0`) |
| :---: | :--- | :--- | :---: | :--- |
| **`ME`** | `marriage_equal` | Full statutory or binding high-court same-sex marriage nationwide (`CAN`, `USA`, `DEU`, `FRA`, `ESP`, `GBR`, `THA` Jan 2025, `LIE` Jan 2025, `EST` Jan 2024, `GRC` Feb 2024, `NPL` June 2026, `TWN`, `ZAF`, etc.). | **40** | `CmdMarry` natively open to same-sex couples; full spousal tax, forced-heirship/intestacy, hospital proxy, and `VisaSpouseFamily` parity. |
| **`CU`** | `civil_union` | Registered civil partnership / *unione civile* / life partnership / *contrat de vie commune* / *unión libre* (`ITA`, `CZE` Jan 2025, `HRV`, `HUN`, `CYP`, `MNE`, `LVA` Jul 2024, `LTU` Apr 2025, `MCO`, `SMR`, `BOL`), **OR** foreign civil-marriage registry recognition (`ISR`) / widespread municipal partnership certificate (`JPN`). | **13** | Unlocks `CmdEnterCivilUnion` (parallel to `CmdMarry`) with transparent `Preview()` detailing exact rights parity vs gaps (e.g., no joint adoption in `ITA`/`CZE`; municipal-only non-visa certificate in `JPN`; foreign-marriage registry full parity in `ISR`). |
| **`UL`** | `unrecognized_legal` | Consensual adult same-sex acts legal in private; zero domestic marriage or civil-union statute (`POL`, `TUR`, `IND`, `SGP`, `CHN`, `VNM`, `KOR`, `PHL`, `HKG`, `ROU`, `SVK`, `UKR`, `RUS`, `GEO`, `BGR`, `BWA`, `NAM`, `MUS`, `PER`, `PAN`, etc.). | **74** | `CmdMarry` & `CmdEnterCivilUnion` blocked for same-sex pairs; cohabitation & private romance allowed (`0` criminal Sodomy risk). Couples may marry abroad in an `ME` jurisdiction (portability governed by `ForeignUnionRecognition`). |
| **`CP`** | `criminalized_prison` | Consensual adult same-sex acts criminalized by statute or de facto morality penal enforcement carrying imprisonment (`NGA` federal, `EGY`, `MAR`, `KEN`, `GHA`, `TZA`, `MYS`, `PAK`, `BGD`, `LKA`, `MMR`, `MDV`, `LBN`, `TUN`, `DZA`, `IRQ` Apr 2024, `KWT`, `OMN`, `SDN`, `SYR`, `LBY`, `UZB`, `TKM`, `JAM`, `TTO` Mar 2025, `GUY`, `GRD`, `VCT`, `MLI` Dec 2024, `BFA` Sept 2025, `SEN`, `CMR`, `ETH`, `GMB`, `MWI`, `ZMB`, `ZWE`, `PNG`, `SLB`, `TON`, `WSM`, etc.). | **49** | `CmdMarry`/`CmdEnterCivilUnion` blocked; relationships default to `discreet_mode = true` (`+0.35..+0.55/mo` concealment stress, `0%` arrest risk while discreet; arrest/prosecution hazard in `v0.17.0` if exposed publicly); unlocks **SOGIESC Persecution Asylum** (`+0.85` log-odds) in `v0.14.0`. |
| **`CC`** | `criminalized_capital` | Statutory death penalty nationwide (`IRN`, `SAU`, `YEM`, `MRT` [de facto moratorium], `BRN` [de facto moratorium]), Sharia/statutory capital provisions with legal ambiguity (`AFG`, `ARE`, `QAT`), regional Sharia capital enforcement (`SOM`), or aggravated statutory capital/life regime (`UGA` 2023 Anti-Homosexuality Act). *(Sub-national override: `NGA` 12 northern Sharia states incl. `nga_kano`.)* | **10** | Same locks as `CP` with heightened exposure severity and immediate telegraphed **Emergency Flight / Asylum** escape window before sentencing; unlocks high-priority **SOGIESC Persecution Asylum** (`+1.65` log-odds) in `v0.14.0`. |

#### Orthogonal Flag A — `PublicExpressionRestricted` (`*` Suffix on `UL*` / `CU*`)
Applies explicitly to **16 non-criminalized** jurisdictions (`15 UL*` + `1 CU*`: `AZE`, `BGR`, `BHR`, `BLR`, `CHN`, `DJI`, `GEO`, `HUN`, `IDN`, `JOR`, `KGZ`, `PRK`, `PSE`, `RUS`, `TJK`, `TUR`) enforcing statutory "propaganda" / "non-traditional relations" laws, systematic Pride/assembly bans, media censorship, or public-morality administrative/criminal arrests despite non-criminalized private acts. *(All 59 `CP`/`CC` states implicitly carry `PublicExpressionRestricted = true`.)*
- **Gameplay Effect:** Relationships default to `discreet_mode = true`; public activism or visible public displays carry an administrative fine / police-citation storylet (`v0.17.0`) and `+0.40..+0.90/mo` ambient stress (`RUS` Nov 2023 SC ruling & `GEO` Sept 2024 law also confer `+0.55` asylum log-odds upon documented state citation).

#### Orthogonal Flag B — `ForeignUnionRecognition` (`v0.14.1` Relocation & Spousal Visas)
Determines legal treatment when a same-sex couple married in an `ME` state relocates into a target country:

| Code | Canonical Go Enum | Visa & Legal Recognition Effect in Target Country (`v0.14.1`) | Countries |
| :---: | :--- | :--- | :--- |
| **`FM`** | `full_marriage` | Recognizes foreign same-sex marriage natively as `RelSpouse` with full `VisaSpouseFamily`, tax, and inheritance parity. | All `40 ME` states + `ISR` (`41` total) |
| **`CU`** | `convert_civil_union` | Converts foreign same-sex marriage into domestic Civil Union (`RelCivilPartner`); grants `VisaSpouseFamily` (dependent residency) and civil-union tax/inheritance rights. | `ITA`, `CZE`, `HRV`, `HUN`, `CYP`, `MNE`, `LVA`, `LTU`, `MCO`, `SMR`, `BOL` (`11` total) |
| **`RO`** | `residency_only` | Does **not** register domestic marriage/tax status, **but** grants dependent spousal residency (`VisaSpouseFamily` / `AccompanyFamily`) via binding supranational or high-court ruling (EU *Coman* 2018 free-movement residency for EU-citizen sponsors in `POL`, `ROU`, `SVK`, `BGR`; `HKG` *QT* 2018 judicial dependent visa; `NAM` *Digashu* 2023 residency ruling; `JPN` designated-activities visa for foreign-national couples where both are non-Japanese citizens). | `BGR`, `HKG`, `JPN`, `NAM`, `POL`, `ROU`, `SVK` (`7` total) |
| **`UN`** | `unrecognized` | Foreign same-sex marriage has zero legal recognition; `VisaSpouseFamily` and `AccompanyFamily` spousal dependent permits are blocked (partner must qualify independently via Work/Student/Nomad visa). | Remaining `127` countries (`UL`/`CP`/`CC`) |

---

### 2.2 Axis 2 — `SameSexParentingTier`

| Code | Canonical Go Enum | Exact Statutory Scope | `186` Count | `CmdFamilyPlan` Gate (`v0.13.1` law -> `v0.13.2`) |
| :---: | :--- | :--- | :---: | :--- |
| **`JA`** | `joint_adoption_art` | Full joint adoption + stepchild adoption + ART/IVF access (where medically/legally applicable) open equally to same-sex couples (`USA`, `CAN`, `GBR`, `FRA`, `ESP`, `DEU`, `SWE`, `NLD`, `AUS`, `NZL`, `BRA`, `ARG`, `COL`, `URY`, `ZAF`, `TWN`, `THA`, `GRC`, `EST`, `SVN`, `LIE`, `HRV`, `ISR`, `FIN`, `CHE`, etc.). | **40** | `adopt` (joint & stepchild) and `ivf` fully unlocked for same-sex couples; both partners receive dual `RelChild`/`RelParent` edges at birth/finalization. |
| **`SL`** | `stepchild_or_limited` | Stepchild / second-parent adoption permitted (`CZE` Jan 2025, `ITA` judicial case-by-case, `SMR`), **OR** recognized marriage/civil union where joint non-biological adoption is constitutionally barred or pending legislative harmonization (`ECU` Art. 68, `NPL` 2026 SC pending civil code update, `BOL`, `CYP`, `LVA`, `LTU`, `MNE`, `MCO`, `JPN`), **OR** judicial parental recognition for children born via ART abroad (`HKG`). | **13** | Joint de novo agency adoption blocked (`Preview()` explains statutory bar); `stepchild_adopt` (for partner's biological/prior child) or single-applicant adoption/IVF route unlocked with explicit legal-custody note. |
| **`PR`** | `prohibited` | Joint same-sex adoption and couple ART legally prohibited domestically (includes `HUN` 2020 constitutional amendment, `UL` states without partnership parenting law, and all `CP`/`CC` states). | **133** | Domestic same-sex adoption & couple IVF blocked (`Preview()` suggests cross-border parenting or relocation to `JA`/`SL` jurisdiction). |

---

### 2.3 Axis 3 — `SurrogacyRegime`

| Code | Canonical Go Enum | Exact Statutory Scope | `186` Count | `CmdFamilyPlan{kind:"surrogacy"}` Gate (`v0.13.1` law -> `v0.13.2`) |
| :---: | :--- | :--- | :---: | :--- |
| **`COM`** | `commercial_permitted` | Compensated commercial surrogacy legally available and accessible to same-sex couples and single intended parents (state-varied or judicial framework: `USA`, `PRI`, `MEX` [SCJN 2021/2022 + regulating states], `COL` [CC T-968/SU-091]). | **4** | Domestic surrogacy unlocked (`12–15m`, `12x–18x` median monthly wage); also serves as cross-border destination for international intended parents (`1.5x` cost + origin citizenship/parentage check). |
| **`ALT`** | `altruistic_only` | Commercial surrogacy prohibited; altruistic (expense-reimbursement) surrogacy legally permitted and inclusive of same-sex couples (`CAN`, `GBR`, `AUS`, `NZL`, `ZAF`, `ISR` Jan 2022, `BRA`, `ARG`, `CUB`, `URY`, `NLD`, `BEL`, `DNK`, `IRL`, `PRT`). | **15** | Domestic altruistic surrogacy unlocked (`15–22m` longer matching wait, `6x–10x` medical/legal/reimbursement cost; `ZAF`/`BRA` require local resident/relative surrogate). |
| **`HET`** | `hetero_only` | Surrogacy (commercial or altruistic) legally regulated **exclusively for heterosexual married/cohabiting couples** (and single women with medical indication in `RUS`/`GRC`/`KAZ`/`BLR`); same-sex couples & single men statutorily barred (`UKR`, `GEO`, `RUS` Dec 2022 citizens-only, `BLR`, `ARM`, `KAZ`, `KGZ`, `GRC` Law 5197/2025 residents-only, `CYP`, `CZE`, `MKD`, `HKG`, `IND` 2021 Act, `THA` 2015 Act [reform pending], `VNM`, `IRN`). | **16** | Unlocked for opposite-sex married couples with medical indication (and citizen-only residency check in `RUS`/`IND`/`THA`/`GRC`); blocked with transparent statutory reason for same-sex couples & single men. |
| **`BAN`** | `banned` | Domestic surrogacy prohibited by statute (civil or criminal) OR lacks any enforceable parentage framework (`DEU`, `FRA`, `ESP`, `ITA`, `AUT`, `CHE`, `SWE`, `NOR`, `FIN`, `JPN`, `CHN`, `KOR`, `TWN`, `SGP`, `TUR`, Arab League states, most LatAm/Caribbean/SSA). | **151** | Domestic surrogacy blocked. Cross-border surrogacy to a `COM` hub remains available if net worth permits (`1.5x` cost), **except in `ITA`** (Oct 2024 extraterritorial "universal crime" ban triggers an explicit `v0.17.0` criminal prosecution warning in `Preview()`!). |

---

### 2.4 Axis 4 — Decoupled `GenderLGRTier` (Legal Marker) & `GenderMedTier` (Clinical Care)

Decoupling legal identity marker rules from clinical gender-affirming healthcare eliminates false conflations (such as `THA`, which has `R` legal marker rules alongside `A` world-leading clinical care, or `HUN`, which banned legal marker changes in 2020 while private adult clinical HRT remains `G`, versus `RUS` and `GEO`, which statutorily banned **both** `R / B`).

#### Axis 4A — `GenderLGRTier` (100% Reconciled with `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`)

| Code | Canonical Go Enum | Exact Statutory Scope | `186` Count | `CmdTransitionStep{step:"legal_marker"}` |
| :---: | :--- | :--- | :---: | :--- |
| **`S`** | `self_id` | Administrative self-declaration without mandatory psychiatric diagnosis, court hearing, or surgical/sterilization gate (`DEU` SBGG Nov 2024, `SWE` 2025 Act, `ESP`, `FIN`, `DNK`, `NOR`, `ISL`, `IRL`, `BEL`, `LUX`, `CHE`, `AUT`, `PRT`, `MLT`, `CAN`, `MEX`, `ARG`, `BRA`, `CHL`, `COL`, `CRI`, `CUB`, `ECU`, `URY`, `AUS`, `NZL`, `BWA` judicial). | **27** | `1m` administrative filing, `0.05x` median monthly wage fee (`Actor -> TreasuryID`), `100%` approval; updates legal marker & unlocks `CmdChangeName`. |
| **`M`** | `medical_gated` | Legal marker change permitted subject to psychiatric/medical certificate, judicial court order, hormone therapy, and/or surgical requirement (`USA` [state-varied], `PRI`, `GBR`, `FRA` [judicial], `NLD`, `ITA`, `GRC` [judicial], `POL`, `CZE` [sterilization struck down 2025; diagnosis req.], `SVK`, `SVN`, `HRV`, `EST`, `LVA`, `LTU`, `ROU`, `SRB`, `BIH`, `MNE`, `UKR`, `MDA`, `BLR`, `AND`, `LIE`, `MCO`, `SMR`, `JPN` [sterilization struck down 2023], `KOR`, `TWN`, `CHN`, `HKG` [2024 policy], `MAC`, `KAZ`, `SGP`, `IND`, `PAK` [2023 Shariat ruling contested], `NPL`, `LKA`, `VNM`, `IDN`, `ISR`, `TUR` [Art. 40], `IRN`, `LBN`, `ZAF`, `NAM`, `BOL`, `PAN`, `PER`). | **49** | Requires clinical/court dossier (`6m–12m` queue, `0.25x–0.40x` median monthly wage legal/clinical fee); `Preview()` displays local prerequisites transparently. |
| **`R`** | `restricted_or_banned` | Explicit statutory ban (`RUS` 2023, `HUN` 2020, `BGR` 2023, `GEO` 2024, `IRQ` 2024) OR complete absence of legal gender recognition (`THA`, `PHL`, `MYS`, `CYP`, Arab Gulf, most SSA/Caribbean/Central Asia). | **110** | Legal marker change blocked domestically (`Preview()` explains local statute and notes relocation to an `S`/`M` jurisdiction unlocks ID update). |

#### Axis 4B — `GenderMedTier` (Adult Clinical Gender-Affirming Care)

| Code | Canonical Go Enum | Exact Clinical & Regulatory Access | `186` Count | `CmdTransitionStep{step:"clinical_care"}` |
| :---: | :--- | :--- | :---: | :--- |
| **`A`** | `accessible` | Informed-consent or public/private covered adult HRT & surgical care readily available (`CAN`, `USA` [adult metros], `PRI`, `MEX`, Western/Northern Europe, `AUS`, `NZL`, `ARG`, `BRA`, `CHL`, `COL`, `CRI`, `CUB`, `ECU`, `URY`, `TWN`, `THA`, `ISR`, `ZAF`). | **34** | `2m–4m` onboarding, `0.4x` median monthly wage setup (scaled by country `OOPShare`), optional fertility preservation (`0.8x` wage); clears active `gender_dysphoria` stress cleanly. |
| **`G`** | `clinical_gated` | Adult clinical HRT/surgery legal via specialist psychiatric evaluation, NHS/public waitlists, or private clinics (`GBR`, Southern/Central/Eastern Europe incl. `HUN`/`POL`/`ITA`/`GRC`, `JPN`, `KOR`, `CHN`, `HKG`, `MAC`, `SGP`, `IND`, `PHL`, `VNM`, `IDN`, `TUR`, `IRN`, `LBN`, `BOL`, `PER`, `PAN`, `BWA`, `NAM`, `MUS`, etc.). | **68** | `6m–12m` specialist evaluation queue, `1.2x–2.2x` median monthly wage private/mixed cost; completely decoupled from whether `GenderLGRTier` is `R` (e.g., `PHL`, `HUN`, `CYP`, `BGR`). |
| **`B`** | `banned` | Statutory prohibition on gender-affirming medical transition (`RUS` Law No. 386-FZ July 2023, `GEO` Sept 2024, `IRQ` Apr 2024) OR zero legal/safe domestic clinical availability (`SAU`, `ARE`, `QAT`, `AFG`, `BRN`, `MYS`, `PAK`, `EGY`, `NGA`, `UGA`, `KEN`, etc.). | **84** | Domestic clinical transition blocked (`Preview()` surfaces exact legal/medical barrier and highlights international medical travel or relocation to `A`/`G` country; `RUS`/`GEO`/`IRQ` also contribute to SOGIESC asylum eligibility). |

---

### 2.5 Axis 5 — `SocialAcceptanceBand` (`1..5`, Williams Institute GAI & Pew Calibrated)

Calibrated strictly to the **Williams Institute Global Acceptance Index (GAI, Flores 2021, 0–10 scale)** and **Pew Research Center Global Attitudes** surveys. **Never alters innate stats, exam scores, or wage ceilings** — governs purely sociological friction, organic open dating-pool visibility, and need for `discreet_mode`:

| Band | Empirical Anchor (Williams GAI `0–10` / Pew) | `186` Count | Open-Relationship Social Stress Delta | Discreet Concealment Stress (`discreet_mode`) | Open Dating Pool Visibility Mult | Workplace / Social Friction |
| :---: | :--- | :---: | :---: | :---: | :---: | :--- |
| **`5`** | **Very High** (`GAI >= 7.5`; e.g., `ISL` 9.78, `NLD` 9.46, `NOR` 9.38, `SWE` 9.18, `CAN` 9.02, `ESP` 8.77, `DNK` 8.69, `IRL` 8.41, `GBR` 8.34, `NZL` 8.23, `AUS`, `DEU`, `FRA`, `URY`) | **21** | `0.00/mo` | N/A (`0.00`) | `1.00x` | Zero workplace or family-law friction; anti-discrimination protections active. |
| **`4`** | **High / Urban-Pluralist** (`GAI 5.8–7.4`; e.g., `USA`, `AUT`, `PRT`, `ITA`, `CZE`, `GRC`, `SVN`, `EST`, `ARG`, `BRA`, `CHL`, `COL`, `MEX`, `TWN`, `THA`, `PHL`, `JPN`, `ISR`, `HKG`) | **24** | `+0.10/mo` *(0 in capital/metros)* | `0.00` (optional) | `0.90x` | Minimal urban friction; occasional conservative family reaction storylet only if parents are `devout`. |
| **`3`** | **Moderate / Mixed** (`GAI 4.2–5.7`; e.g., `POL`, `HUN`, `HRV`, `SVK`, `ROU`, `BGR`, `SGP`, `KOR`, `VNM`, `IND`, `CHN`, `ZAF` 5.6, `CUB`, `ECU`, `PER`, `BWA`, `NAM`) | **39** | `+0.40/mo` | `+0.20/mo` (optional) | `0.70x` | Mild promotion/workplace social friction (`-0.10` log-odds in traditional sectors if open and non-protected); stronger urban vs rural divide. |
| **`2`** | **Low / Conservative** (`GAI 2.5–4.1`; e.g., `RUS`, `BLR`, `GEO`, `TUR`, `ALB`, `BIH`, `KAZ`, `IDN`, `MYS`, `LKA`, `LBN`, `MAR`, `TUN`, `JAM`, `KEN`, `GHA`, `BFA`, `MLI`) | **57** | `+0.90/mo` | `+0.35/mo` (recommended) | `0.45x` | Noticeable reputation/workplace risk if outed (`-4 Rep` on hostile exposure); `discreet_mode` cuts social stress by `60%`. |
| **`1`** | **Very Low / Hostile** (`GAI < 2.5`; e.g., `AZE` 1.42, `TJK` 1.56, `ZWE` 1.57, `SOM` 1.59, `ETH` 1.63, `MWI` 1.75, `MRT` 1.77, `SEN` 1.85, `JOR` 1.87, `MDA` 1.91, `NGA`, `UGA`, `IRN`, `SAU`, `AFG`, `PAK`, `EGY`) | **45** | `+1.60/mo` | `+0.55/mo` (default in `CP`/`CC`) | `0.25x` | High community stigma if exposed; `discreet_mode` protects against everyday harassment and criminal arrest; strong asylum corroboration factor. |

---

## 3. Complete `186/186` Sovereign Master Lookup Table

Exact match against all **186** ISO3 codes emitted by `storage.DefaultFullEarthDataset()` (`internal/storage/fullearth.go`). Zero omissions, zero synthetic fallbacks.

**Legend:**
- **Union:** `ME`=`marriage_equal`, `CU`=`civil_union`, `UL`=`unrecognized_legal`, `CP`=`criminalized_prison`, `CC`=`criminalized_capital`; `*` suffix (`UL*`/`CU*`) = `PublicExpressionRestricted: true` (all `CP`/`CC` implicitly restrict public expression).
- **Parent:** `JA`=`joint_adoption_art`, `SL`=`stepchild_or_limited`, `PR`=`prohibited`.
- **Surr:** `COM`=`commercial_permitted`, `ALT`=`altruistic_only`, `HET`=`hetero_only`, `BAN`=`banned`.
- **LGR/Med:** Legal marker `S`/`M`/`R` (100% reconciled with `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`) `/` Clinical care `A`/`G`/`B`.
- **GAI:** `SocialAcceptanceBand` (`1` Very Low .. `5` Very High).
- **FRec:** `ForeignUnionRecognition` (`FM`=`full_marriage`, `CU`=`convert_civil_union`, `RO`=`residency_only`, `UN`=`unrecognized`).

### 3.1 North America (4 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `CAN` | Canada | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Civil Marriage Act (2005); AHRA federal altruistic surrogacy; provincial self-ID. |
| `MEX` | Mexico | `ME` | `JA` | `COM` | `S/A` | `4` | `FM` | Nationwide marriage equality (2022); SCJN surrogacy ruling; administrative self-ID in majority of states. |
| `PRI` | Puerto Rico | `ME` | `JA` | `COM` | `M/A` | `4` | `FM` | U.S. *Obergefell* (2015); birth-certificate marker update via medical/court procedure. |
| `USA` | United States | `ME` | `JA` | `COM` | `M/A` | `4` | `FM` | *Obergefell* (2015) & Respect for Marriage Act (2022); state-varied commercial surrogacy, LGR & care (major metros accessible). |

### 3.2 Europe (47 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `ALB` | Albania | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal (1995); anti-discrimination law; no union or LGR statute. |
| `AND` | Andorra | `ME` | `JA` | `BAN` | `M/G` | `5` | `FM` | Qualified Civil Marriage equality effective Feb 2023; full joint adoption; medical-gated LGR. |
| `ARM` | Armenia | `UL` | `PR` | `HET` | `R/B` | `1` | `UN` | Private acts legal (2003); surrogacy strictly hetero married; Williams GAI bottom-15. |
| `AUT` | Austria | `ME` | `JA` | `BAN` | `S/A` | `4` | `FM` | Constitutional Court marriage equality (2019); administrative self-ID; surrogacy banned. |
| `AZE` | Azerbaijan | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | Private acts legal (2000); state assembly/media hostility; lowest Williams GAI (`1.42`). |
| `BEL` | Belgium | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage (2003); 2018 self-ID Act; altruistic surrogacy permitted without commercial agencies. |
| `BGR` | Bulgaria | `UL*` | `PR` | `BAN` | `R/G` | `3` | `RO` | 2023 SC LGR ban; Aug 2024 school "propaganda" ban; EU *Coman* spousal residency only. |
| `BIH` | Bosnia and Herzegovina | `UL` | `PR` | `BAN` | `M/G` | `2` | `UN` | Decriminalized (1996–2001); medical-gated LGR; no same-sex union law. |
| `BLR` | Belarus | `UL*` | `PR` | `HET` | `M/G` | `2` | `UN` | Private acts legal (1994); 2024 administrative ban on "non-traditional relations" info; strict medical LGR board. |
| `CHE` | Switzerland | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | *Ehe für alle* (Jul 2022) + joint adoption & female ART; administrative self-ID (Jan 2022); surrogacy banned. |
| `CYP` | Cyprus | `CU` | `SL` | `HET` | `R/G` | `3` | `CU` | Civil Cohabitation (2015), excludes joint adoption; court-approved altruistic surrogacy for hetero couples; no LGR statute. |
| `CZE` | Czechia | `CU` | `SL` | `HET` | `M/G` | `4` | `CU` | Jan 2025 expanded Partnership (near-full parity + stepchild adoption, no joint adoption); CC struck down LGR sterilization (eff. Jul 2025). |
| `DEU` | Germany | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2017); *Selbstbestimmungsgesetz* (SBGG) self-ID eff. Nov 1, 2024; surrogacy banned (*ESchG*). |
| `DNK` | Denmark | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage (2012); self-ID (2014); altruistic surrogacy legal (Jan 2025 parentage rules); GAI `8.69`. |
| `ESP` | Spain | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2005); *Ley Trans* self-ID (2023); domestic surrogacy contracts void; GAI `8.77`. |
| `EST` | Estonia | `ME` | `JA` | `BAN` | `M/G` | `4` | `FM` | Marriage Equality & joint adoption eff. Jan 1, 2024; medical commission LGR; surrogacy banned. |
| `FIN` | Finland | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2017) & Maternity Act (2019); self-ID Act (2023); surrogacy banned. |
| `FRA` | France | `ME` | `JA` | `BAN` | `M/A` | `5` | `FM` | Marriage (2013); Bioethics Law (2021) IVF for all women; judicial LGR (no surgery req., court order); surrogacy banned. |
| `GBR` | United Kingdom | `ME` | `JA` | `ALT` | `M/G` | `5` | `FM` | Marriage (2014/2020); altruistic surrogacy + Parental Order; GRA medical-panel LGR; NHS long waitlists; GAI `8.34`. |
| `GEO` | Georgia | `UL*` | `PR` | `HET` | `R/B` | `2` | `UN` | Sept 2024 *Law on Family Values* banned LGR, clinical transition, same-sex adoption, and public assemblies; hetero commercial surrogacy. |
| `GRC` | Greece | `ME` | `JA` | `HET` | `M/G` | `4` | `FM` | Law 5089/2024 marriage & joint adoption (Feb 2024); judicial LGR; Law 5197/2025 restricts altruistic surrogacy to resident hetero couples/women. |
| `HRV` | Croatia | `CU` | `JA` | `BAN` | `M/G` | `3` | `CU` | Life Partnership (2014); May 2022 High Court granted full joint adoption; medical-opinion LGR. |
| `HUN` | Hungary | `CU*` | `PR` | `BAN` | `R/G` | `3` | `CU` | Registered Partnership (2009); 2020 Art. 33 banned LGR & restricted adoption; 2021 propaganda law & 2025 assembly curbs; private adult HRT legal. |
| `IRL` | Ireland | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage referendum (2015); Gender Recognition Act self-ID (2015); Health AHR Act (2024) altruistic surrogacy; GAI `8.41`. |
| `ISL` | Iceland | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2010); Gender Autonomy Act self-ID (2019); surrogacy banned; highest global GAI (`9.78`). |
| `ITA` | Italy | `CU` | `SL` | `BAN` | `M/G` | `4` | `CU` | *Unione Civile* (2016); judicial case-by-case stepchild adoption; Oct 2024 law criminalizes cross-border surrogacy extraterritorially. |
| `LIE` | Liechtenstein | `ME` | `JA` | `BAN` | `M/G` | `5` | `FM` | Marriage Equality eff. Jan 1, 2025; joint adoption (2023); medical/judicial LGR. |
| `LTU` | Lithuania | `CU` | `SL` | `BAN` | `M/G` | `3` | `CU` | Apr 2025 Constitutional Court ruling opened court-registered same-sex partnerships; judicial medical LGR. |
| `LUX` | Luxembourg | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage & joint adoption (2015); self-ID Act (2018); surrogacy banned. |
| `LVA` | Latvia | `CU` | `SL` | `BAN` | `M/G` | `3` | `CU` | Notarial Registered Partnership eff. Jul 1, 2024 (excludes joint adoption); medical-gated LGR. |
| `MCO` | Monaco | `CU` | `SL` | `BAN` | `M/G` | `4` | `CU` | *Contrat de vie commune* (2020) cohabitation contract; no joint adoption; court/medical LGR. |
| `MDA` | Moldova | `UL` | `PR` | `BAN` | `M/G` | `1` | `UN` | Decriminalized (1995); anti-discrimination law; medical LGR; Williams GAI `1.91`. |
| `MKD` | North Macedonia | `UL` | `PR` | `HET` | `R/G` | `2` | `UN` | Private acts legal (1996); altruistic surrogacy restricted to citizen hetero married couples; LGR bill stalled. |
| `MLT` | Malta | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2017); GIGESC self-ID Act (2015); surrogacy banned; top ILGA-Europe Rainbow rank. |
| `MNE` | Montenegro | `CU` | `SL` | `BAN` | `M/G` | `3` | `CU` | Law on Life Partnership (eff. 2021), excludes joint adoption; medical-gated LGR. |
| `NLD` | Netherlands | `ME` | `JA` | `ALT` | `M/A` | `5` | `FM` | World's first marriage equality (2001); expert-statement LGR (no surgery); altruistic surrogacy; GAI `9.46`. |
| `NOR` | Norway | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2009); self-ID (2016); surrogacy banned; GAI `9.38`. |
| `POL` | Poland | `UL` | `PR` | `BAN` | `M/G` | `3` | `RO` | No domestic union enacted; judicial medical LGR; EU *Coman* residency for EU spouses. |
| `PRT` | Portugal | `ME` | `JA` | `ALT` | `S/A` | `4` | `FM` | Marriage (2010), joint adoption (2016); self-ID (2018); regulated altruistic medical surrogacy. |
| `ROU` | Romania | `UL` | `PR` | `BAN` | `M/G` | `3` | `RO` | No domestic union (ECHR *Buhuceanu* pending); judicial medical LGR; EU *Coman* residency. |
| `RUS` | Russia | `UL*` | `PR` | `HET` | `R/B` | `2` | `UN` | Federal Law No. 386-FZ (Jul 2023) banned LGR & medical transition; 2022 total "propaganda" ban & Nov 2023 SC "extremist" ruling; citizen hetero surrogacy only. |
| `SMR` | San Marino | `CU` | `SL` | `BAN` | `M/G` | `4` | `CU` | Civil Unions & stepchild adoption (Law No. 147/2018); medical/court LGR. |
| `SRB` | Serbia | `UL` | `PR` | `BAN` | `M/G` | `3` | `UN` | Private acts legal (1994); medical-gated LGR (1y HRT, no surgery req. since 2019); partnership bill pending. |
| `SVK` | Slovakia | `UL` | `PR` | `BAN` | `M/G` | `3` | `RO` | Constitutional opposite-sex marriage limit; restrictive medical LGR; EU *Coman* residency. |
| `SVN` | Slovenia | `ME` | `JA` | `BAN` | `M/G` | `4` | `FM` | Marriage & joint adoption equality (2022 CC + Family Code); medical-certificate LGR. |
| `SWE` | Sweden | `ME` | `JA` | `BAN` | `S/A` | `5` | `FM` | Marriage (2009); new Gender Recognition Act (eff. Jul 2025) administrative self-ID; surrogacy banned; GAI `9.18`. |
| `UKR` | Ukraine | `UL` | `PR` | `HET` | `M/G` | `3` | `UN` | Civil partnership bill pending; medical-certificate LGR; commercial surrogacy strictly for married hetero couples. |

### 3.3 East & Central Asia (13 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `CHN` | China | `UL*` | `PR` | `BAN` | `M/G` | `3` | `UN` | Private acts decriminalized (1997); media/NGO content restrictions; strict SRS-gated LGR; surrogacy banned (2001). |
| `HKG` | Hong Kong | `UL` | `SL` | `HET` | `M/G` | `4` | `RO` | LegCo rejected 2025 union bill; judicial foreign-marriage spousal visas (*QT*), inheritance & parental recognition; Apr 2024 relaxed non-full-SRS LGR; hetero altruistic surrogacy. |
| `JPN` | Japan | `CU` | `SL` | `BAN` | `M/G` | `4` | `RO` | Municipal partnership certificates (>90% pop); mixed High Court rulings on national ban; 2023 SC struck down LGR sterilization; non-Japanese foreign spouse residency exception. |
| `KAZ` | Kazakhstan | `UL` | `PR` | `HET` | `M/G` | `2` | `UN` | Private acts legal (1998); strict medical/surgical LGR (age 21+); commercial surrogacy strictly hetero married. |
| `KGZ` | Kyrgyzstan | `UL*` | `PR` | `HET` | `R/B` | `1` | `UN` | Private acts legal (1998); Aug 2023 info/expression restriction law; hetero surrogacy; Williams GAI bottom-15. |
| `KOR` | South Korea | `UL` | `PR` | `BAN` | `M/G` | `3` | `UN` | Civilian private acts legal (military Art. 92-6 criminalizes); Jul 2024 SC recognized NHIS spousal health coverage; judicial medical LGR. |
| `MAC` | Macao | `UL` | `PR` | `BAN` | `M/G` | `4` | `UN` | Private acts legal; no union law; medical-gated LGR; surrogacy prohibited. |
| `MNG` | Mongolia | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal (1987); hate-crime protections (2017); no formal union or LGR statute. |
| `PRK` | North Korea | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | No explicit sodomy statute, but pervasive state control of expression, association, and family life. |
| `TJK` | Tajikistan | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | Private acts legal (1998); police registry/morality harassment; Williams GAI `1.56` (2nd lowest). |
| `TKM` | Turkmenistan | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Criminal Code Art. 133 criminalizes consensual male same-sex acts (up to 5y prison). |
| `TWN` | Taiwan | `ME` | `JA` | `BAN` | `M/A` | `4` | `FM` | Marriage equality (May 2019); full joint non-biological adoption (May 2023); court rulings easing surgical LGR; surrogacy banned (reform debated). |
| `UZB` | Uzbekistan | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Criminal Code Art. 120 criminalizes consensual male same-sex acts (up to 3y prison). |

### 3.4 South & Southeast Asia (19 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `AFG` | Afghanistan | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Taliban Sharia enforcement; death penalty / severe corporal punishment; high asylum recognition. |
| `BGD` | Bangladesh | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 377 (up to life prison); third-gender *hijra* recognition exists without binary LGR/care access. |
| `BRN` | Brunei | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Syariah Penal Code (2019) prescribes death by stoning (de facto moratorium; civil Sec. 377 up to 10y). |
| `BTN` | Bhutan | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Penal Code Amendment Act (Feb 17, 2021) decriminalized consensual same-sex acts; no union/LGR statute. |
| `IDN` | Indonesia | `UL*` | `PR` | `BAN` | `M/G` | `2` | `UN` | KUHP (eff. Jan 2, 2026) criminalizes extramarital cohabitation on family complaint; Aceh Sharia penalizes same-sex acts; court surgical LGR. |
| `IND` | India | `UL` | `PR` | `HET` | `M/G` | `3` | `UN` | Decriminalized (2018 *Navtej Johar*); 2023 SC *Supriyo* declined marriage; 2019 Trans Act (`M/G`); 2021 Surrogacy Act altruistic Indian hetero married only. |
| `KHM` | Cambodia | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Legal privately; no union/LGR statute; commercial surrogacy banned (2016). |
| `LAO` | Laos | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Legal privately; no union/LGR statute; surrogacy banned (2017). |
| `LKA` | Sri Lanka | `CP` | `PR` | `BAN` | `M/G` | `2` | `UN` | Penal Code Sec. 365/365A (up to 10y, repeal bill pending); Ministry of Health Gender Recognition Certificate (`M/G`). |
| `MDV` | Maldives | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 411 & Sharia penalties (prison + flogging); 100% Sunni citizen personal law. |
| `MMR` | Myanmar | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Sec. 377 (up to 10y prison); military junta regime. |
| `MYS` | Malaysia | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Federal Penal Code Sec. 377A/B (up to 20y + whipping) + state Syariah courts for Muslims; LGR blocked. |
| `NPL` | Nepal | `ME` | `SL` | `BAN` | `M/G` | `3` | `FM` | 2023 interim order & Jun 18, 2026 SC final verdict (*Pinky Gurung*) affirming permanent marriage equality; civil code adoption updates pending; 2015 SC surrogacy ban. |
| `PAK` | Pakistan | `CP` | `PR` | `BAN` | `M/B` | `1` | `UN` | Penal Code Sec. 377 (up to life; unexecuted Sharia Hudood capital ambiguity); May 2023 Federal Shariat Court struck down 2018 Act self-ID (contested `M`). |
| `PHL` | Philippines | `UL` | `PR` | `BAN` | `R/G` | `4` | `UN` | Private acts legal; high Pew social acceptance (`73%`); no civil marriage/divorce (exc. Muslim PD 1083); no LGR statute, private adult HRT clinics exist. |
| `SGP` | Singapore | `UL` | `PR` | `BAN` | `M/G` | `3` | `UN` | Sec. 377A repealed (eff. Jan 2023); Const. Art. 156 reserves marriage definition to Parliament; strict SRS-gated LGR; MOH bans surrogacy. |
| `THA` | Thailand | `ME` | `JA` | `HET` | `R/A` | `4` | `FM` | Marriage Equality Act eff. Jan 23, 2025 (+ full joint adoption); world-leading clinical gender care (`A`) despite no LGR statute (`R`); surrogacy currently Thai hetero married (reform pending). |
| `TLS` | Timor-Leste | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Legal privately; hate-crime protections; no union/LGR statute. |
| `VNM` | Vietnam | `UL` | `PR` | `HET` | `M/G` | `3` | `UN` | Legal privately; 2015 Civil Code Art. 37 recognizes LGR right (implementing law pending); altruistic close-relative surrogacy for hetero married only. |

### 3.5 Middle East & North Africa (22 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `ARE` | United Arab Emirates | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Federal Penal Code imprisonment + Sharia capital ambiguity (ILGA); expat civil family law excludes same-sex unions. |
| `BHR` | Bahrain | `UL*` | `PR` | `BAN` | `R/B` | `2` | `UN` | Decriminalized in 1976 Penal Code; authorities enforce broad public-morality & indecency statutes. |
| `DZA` | Algeria | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 338 (2m–2y prison + fines). |
| `EGY` | Egypt | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | De facto criminalized via Law No. 10/1961 "habitual debauchery" (1–12y prison) & digital entrapment. |
| `IRN` | Iran | `CC` | `PR` | `HET` | `M/G` | `1` | `UN` | Islamic Penal Code Art. 233–241 death penalty for same-sex acts; distinct state-regulated judicial/surgical gender transition (`M/G`) & Shia hetero surrogacy. |
| `IRQ` | Iraq | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Apr 2024 *Law against Prostitution and Sexual Deviance* imposes 10–15y prison for same-sex acts and 1–3y for gender transition. |
| `ISR` | Israel | `CU` | `JA` | `ALT` | `M/A` | `4` | `FM` | No domestic civil marriage (confessional religious courts), but registers foreign same-sex marriages (incl. online civil) with full tax/visa parity; full joint adoption (2023) & inclusive surrogacy (Jan 2022); committee LGR (no surgery req.). |
| `JOR` | Jordan | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | Private acts decriminalized (1951); cybercrime & public decency enforcement; Williams GAI `1.87`. |
| `KWT` | Kuwait | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 193 (up to 7y prison for male same-sex acts). |
| `LBN` | Lebanon | `CP` | `PR` | `BAN` | `M/G` | `2` | `UN` | Penal Code Art. 534 (up to 1y; contested in select Beirut courts); confessional family courts; judicial medical LGR precedent (`M/G`). |
| `LBY` | Libya | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 407/408 (up to 5y prison) + armed faction enforcement risks. |
| `MAR` | Morocco | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Art. 489 (6m–3y prison). |
| `MRT` | Mauritania | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 308 statutory death penalty for men (de facto moratorium); Williams GAI `1.77`. |
| `OMN` | Oman | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 262 (6m–3y prison). |
| `PSE` | Palestine | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | West Bank inherits 1951 Jordanian code (no sodomy statute); Gaza 1936 Ordinance & severe de facto danger. |
| `QAT` | Qatar | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 285 (up to 7y prison) + Sharia capital provision for Muslims (ILGA). |
| `SAU` | Saudi Arabia | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Uncodified Sharia criminalizing same-sex acts with up to death penalty / severe corporal & prison sentences. |
| `SDN` | Sudan | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Repealed statutory death penalty in Jul 2020; Art. 148 retains prison up to life on repeat convictions. |
| `SYR` | Syria | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 520 (up to 3y prison). |
| `TUN` | Tunisia | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Art. 230 (up to 3y prison). |
| `TUR` | Turkey | `UL*` | `PR` | `BAN` | `M/G` | `2` | `UN` | Private acts legal since 1858; systematic governorate Pride bans & media fines; Civil Code Art. 40 court/medical LGR (`M/G`); surrogacy banned. |
| `YEM` | Yemen | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 264 prescribes death penalty for married men / corporal-prison for unmarried. |

### 3.6 Latin America, Caribbean & Oceania (40 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `ARG` | Argentina | `ME` | `JA` | `ALT` | `S/A` | `4` | `FM` | Marriage & joint adoption (2010); Gender Identity Law self-ID + covered care (2012); judicial altruistic surrogacy. |
| `ATG` | Antigua and Barbuda | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | ECSC High Court decriminalized same-sex acts (Jul 2022); no union/LGR law. |
| `AUS` | Australia | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage (2017); state altruistic surrogacy (overseas commercial barred in several states); self-ID across most states; GAI `8.03`. |
| `BHS` | Bahamas | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Decriminalized (1991); no union or LGR statute. |
| `BLZ` | Belize | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Supreme Court decriminalized Sec. 53 (2016); no union/LGR statute. |
| `BOL` | Bolivia | `CU` | `SL` | `BAN` | `M/G` | `3` | `CU` | *Unión Libre* recognized (2020/2023 CC ruling); Gender Identity Law (2016) administrative/psychological evaluation (`M`). |
| `BRA` | Brazil | `ME` | `JA` | `ALT` | `S/A` | `4` | `FM` | CNJ marriage equality (2013); STF self-ID (2018); CFM altruistic relative surrogacy (up to 4th degree). |
| `BRB` | Barbados | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | High Court decriminalized buggery statutes (Dec 2022); no union/LGR statute. |
| `CHL` | Chile | `ME` | `JA` | `BAN` | `S/A` | `4` | `FM` | Marriage & joint adoption (eff. Mar 2022); Gender Identity Law self-ID (2019); no surrogacy statute. |
| `COL` | Colombia | `ME` | `JA` | `COM` | `S/A` | `4` | `FM` | Marriage (2016) & joint adoption (2015); Decree 1227 self-ID (2015); CC precedent permits surrogacy incl. same-sex couples. |
| `CRI` | Costa Rica | `ME` | `JA` | `BAN` | `S/A` | `4` | `FM` | Marriage equality (May 2020); Decree self-ID (2018); surrogacy unregulated/unenforceable. |
| `CUB` | Cuba | `ME` | `JA` | `ALT` | `S/A` | `3` | `FM` | Sept 2022 Family Code referendum legalized marriage, joint adoption, and altruistic solidarity surrogacy; self-ID care. |
| `DMA` | Dominica | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | High Court decriminalized buggery/gross indecency statutes (Apr 2024); no union/LGR law. |
| `DOM` | Dominican Republic | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Private acts legal; constitutional opposite-sex marriage clause; no LGR statute. |
| `ECU` | Ecuador | `ME` | `SL` | `BAN` | `S/A` | `3` | `FM` | CC marriage equality (2019); Const. Art. 68 still restricts joint adoption to opposite-sex couples (`SL`); 2024 Organic Law self-ID. |
| `FJI` | Fiji | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Decriminalized (2010); constitutional SOGI non-discrimination; no union/LGR statute. |
| `GRD` | Grenada | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Code Sec. 431 criminalizes consensual male acts (up to 10y prison). |
| `GTM` | Guatemala | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal; no union or LGR statute. |
| `GUY` | Guyana | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Law (Offences) Act criminalizes buggery/indecency (up to life prison; only mainland South American criminalizer). |
| `HND` | Honduras | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal; 2021 constitutional supermajority ban on same-sex marriage; no LGR statute. |
| `HTI` | Haiti | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private acts legal (1791); no union/LGR law; severe conflict/social fragility. |
| `JAM` | Jamaica | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Offences Against the Person Act criminalizes buggery (up to 10y hard labor); constitutional opposite-sex marriage clause. |
| `KNA` | Saint Kitts and Nevis | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | ECSC High Court decriminalized same-sex acts (Aug 2022); no union/LGR statute. |
| `LCA` | Saint Lucia | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | ECSC High Court struck down Criminal Code Sec. 132–133 on Jul 29, 2025 (decriminalized); no union/LGR statute. |
| `NIC` | Nicaragua | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Decriminalized (2008); no union or LGR statute. |
| `NZL` | New Zealand | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage & joint adoption (2013); BDMRR self-ID (eff. Jun 2023); ECART altruistic surrogacy; GAI `8.23`. |
| `PAN` | Panama | `UL` | `PR` | `BAN` | `M/G` | `3` | `UN` | Decriminalized (2008); 2023 SC rejected marriage equality; surgical/medical LGR (`M`). |
| `PER` | Peru | `UL` | `PR` | `BAN` | `M/G` | `3` | `UN` | Private acts legal; judicial medical-gated LGR (`M`); no union statute. |
| `PNG` | Papua New Guinea | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Code Sec. 210 criminalizes male same-sex acts (up to 14y prison). |
| `PRY` | Paraguay | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal; constitutional opposite-sex marriage limit; no LGR statute. |
| `SLB` | Solomon Islands | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Sec. 160–162 criminalizes same-sex acts (up to 14y prison). |
| `SLV` | El Salvador | `UL` | `PR` | `BAN` | `R/G` | `2` | `UN` | Private acts legal; no union or LGR statute. |
| `SUR` | Suriname | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Private acts legal; anti-discrimination hate-speech law; no union/LGR statute. |
| `TON` | Tonga | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Offences Act Sec. 136 criminalizes sodomy (up to 10y prison). |
| `TTO` | Trinidad and Tobago | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Mar 2025 Court of Appeal reversed 2018 decriminalization, reinstating Sec. 13/16 prison penalties pending Privy Council appeal. |
| `URY` | Uruguay | `ME` | `JA` | `ALT` | `S/A` | `5` | `FM` | Marriage & joint adoption (2013); Comprehensive Trans Law self-ID (2018); altruistic relative surrogacy; GAI `7.50`. |
| `VCT` | Saint Vincent | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Code Sec. 146/148 criminalizes buggery/indecency (up to 10y prison; 2024 HC upheld). |
| `VEN` | Venezuela | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Private acts legal (military code struck down 2023); no union or LGR statute. |
| `VUT` | Vanuatu | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private acts legal; no union or LGR statute. |
| `WSM` | Samoa | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Crimes Act Sec. 67 criminalizes sodomy (up to 7y prison). |

### 3.7 Sub-Saharan Africa (41 Countries)

| ISO3 | Country | Union | Parent | Surr | LGR/Med | GAI | FRec | Authoritative Statutory & Empirical Notes (2024–2026) |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| `AGO` | Angola | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code (eff. Feb 2021) decriminalized same-sex acts and added employment non-discrimination. |
| `BDI` | Burundi | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 567 criminalizes same-sex acts (3m–2y prison). |
| `BEN` | Benin | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized (unequal age of consent); no union/LGR statute. |
| `BFA` | Burkina Faso | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Sept 2025 Transitional Assembly unanimously criminalized same-sex acts (2–5y prison + fines). |
| `BWA` | Botswana | `UL` | `PR` | `BAN` | `S/G` | `3` | `UN` | Decriminalized (2019 HC, 2021 CoA); judicial LGR recognition (*ND v. AG* 2017, mapped `S` per legal spec). |
| `CIV` | Cote d'Ivoire | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized; public indecency provisions enforced unevenly. |
| `CMR` | Cameroon | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 347-1 criminalizes same-sex acts (6m–5y prison; active enforcement). |
| `COD` | DR Congo | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized; public decency charges & social stigma. |
| `COG` | Republic of Congo | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized (unequal age of consent). |
| `CPV` | Cabo Verde | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Decriminalized (2004); employment non-discrimination protections; relatively high regional acceptance. |
| `DJI` | Djibouti | `UL*` | `PR` | `BAN` | `R/B` | `1` | `UN` | No explicit sodomy statute, but strict Sharia/public-morals enforcement & high stigma. |
| `ETH` | Ethiopia | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Criminal Code Art. 629–630 (up to 15y prison); Williams GAI `1.63`. |
| `GAB` | Gabon | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Parliament repealed 2019 criminalization in Jun 2020; no union/LGR statute. |
| `GHA` | Ghana | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Criminal Offences Act Sec. 104 (up to 3y prison); 2024 harsher bill stalled pending assent/court challenges. |
| `GIN` | Guinea | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 274 (6m–3y prison). |
| `GMB` | Gambia | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Criminal Code Sec. 144 (up to 14y; aggravated homosexuality up to life prison). |
| `KEN` | Kenya | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Sec. 162–165 (up to 14y prison); 2023 SC permitted NGO registration while criminalization remains. |
| `LBR` | Liberia | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Law Sec. 14.74 ("voluntary sodomy", misdemeanor up to 1y prison). |
| `LSO` | Lesotho | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Act (2012) decriminalized consensual same-sex acts; no union/LGR statute. |
| `MDG` | Madagascar | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts legal (age 21+); no union/LGR statute. |
| `MLI` | Mali | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Late 2024 Penal Code reform explicitly criminalized consensual same-sex acts for first time in statutory history. |
| `MOZ` | Mozambique | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code (eff. Jun 2015) decriminalized same-sex acts; employment non-discrimination active. |
| `MUS` | Mauritius | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Supreme Court struck down Sec. 250 in Oct 2023 (decriminalized); employment non-discrimination. |
| `MWI` | Malawi | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 153–156 (up to 14y prison); Williams GAI `1.75`. |
| `NAM` | Namibia | `UL` | `PR` | `BAN` | `M/G` | `3` | `RO` | High Court struck down colonial sodomy law (Jun 2024, appeal contested); 2023 SC *Digashu* recognized foreign same-sex marriages for residency; medical LGR. |
| `NER` | Niger | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized (unequal age of consent); military transitional rule. |
| `NGA` | Nigeria | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Federal Criminal Code & 2014 SSMPA (10–14y prison); **City Override: `nga_kano` -> `CC`** (12 northern Sharia states carry capital penalty); GAI bottom-15. |
| `RWA` | Rwanda | `UL` | `PR` | `BAN` | `R/B` | `2` | `UN` | Private consensual acts never criminalized; no union/LGR statute. |
| `SEN` | Senegal | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 319 (1–5y prison; active enforcement); Williams GAI `1.85`. |
| `SLE` | Sierra Leone | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Offences Against the Person Act Sec. 61 (male acts up to life prison). |
| `SOM` | Somalia | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 409 prison + regional Sharia courts imposing death penalty; Williams GAI `1.59`. |
| `SSD` | South Sudan | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 248 (up to 10y prison). |
| `SWZ` | Eswatini | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Roman-Dutch common-law sodomy offense remains in force. |
| `SYC` | Seychelles | `UL` | `PR` | `BAN` | `R/G` | `3` | `UN` | Parliament repealed Sec. 151 in May 2016 (decriminalized); employment non-discrimination. |
| `TCD` | Chad | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Art. 354 (2017) criminalizes same-sex acts (3m–2y prison + fines). |
| `TGO` | Togo | `CP` | `PR` | `BAN` | `R/B` | `2` | `UN` | Penal Code Art. 392 (1–3y prison + fines). |
| `TZA` | Tanzania | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 154 (30y to life prison; Zanzibar Penal Act up to 14y). |
| `UGA` | Uganda | `CC` | `PR` | `BAN` | `R/B` | `1` | `UN` | 2023 Anti-Homosexuality Act: life prison for consensual acts + statutory death penalty for aggravated/repeat offenses; high asylum approval. |
| `ZAF` | South Africa | `ME` | `JA` | `ALT` | `M/A` | `3` | `FM` | Civil Union Act (2006) full marriage & joint adoption; Children's Act High Court altruistic surrogacy; Act 49 medical LGR; GAI `5.6` (Pew `54%`). |
| `ZMB` | Zambia | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Penal Code Sec. 155 (15y to life prison); Williams GAI bottom-15. |
| `ZWE` | Zimbabwe | `CP` | `PR` | `BAN` | `R/B` | `1` | `UN` | Criminal Law Code Sec. 73 (male acts up to 1y prison); constitutional opposite-sex marriage clause; Williams GAI `1.57`. |

**Exact Sovereign Distribution Verification (`186/186`):**
- **Regions:** `4` NA + `47` EU + `13` E/C Asia + `19` S/SE Asia + `22` MENA + `40` LatAm/Carib/Oceania + `41` SSA = **`186`**.
- **Axis 1 (`SameSexUnionTier`):** `40 ME` + `13 CU` + `74 UL` (`15 UL*` + `1 CU*` = `16` non-criminalized `ExprRestr`) + `49 CP` + `10 CC` = **`186`**.
- **Axis 2 (`SameSexParentingTier`):** `40 JA` + `13 SL` + `133 PR` = **`186`**.
- **Axis 3 (`SurrogacyRegime`):** `4 COM` + `15 ALT` + `16 HET` + `151 BAN` = **`186`**.
- **Axis 4A (`GenderLGRTier`):** `27 S` + `49 M` + `110 R` = **`186`** *(100% reconciled with `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`)*.
- **Axis 4B (`GenderMedTier`):** `34 A` + `68 G` + `84 B` = **`186`**.
- **Axis 5 (`SocialAcceptanceBand`):** `21 (5)` + `24 (4)` + `39 (3)` + `57 (2)` + `45 (1)` = **`186`**.

---

## 4. Gameplay Mechanics, Commands & Cross-Release Hooks

### 4.1 `CmdEnterCivilUnion` vs `CmdMarry` (`v0.13.1`)

Extends `internal/sim/commands_social.go` without altering `kernel.RelationGraph` architecture (adds one additive constant `RelCivilPartner = "civil_partner"` in `internal/kernel/graph.go`, alongside `RelSpouse`):

1. **Opposite-Sex Couples:** `CmdMarry` operates identically across all 186 countries (respecting `RELIGION_BELIEF_SPEC.md` §3.2 interfaith rules in `ISR`, `LBN`, `MYS`, `IDN`, `SAU`, `EGY`, `PAK`, `IRN`).
2. **Same-Sex Couples — Country-Gated Branching:**
   - In **`ME`** countries (`40`): `CmdMarry` is natively enabled (`RelSpouse`, `stage:married`, full tax/inheritance/forced-heirship/visa parity).
   - In **`CU`** countries (`13`): `CmdMarry` returns localized `Valid=false` pointing directly to **`CmdEnterCivilUnion`** (or, in `ISR`, surfaces the recognized foreign civil-marriage registry option at `0.15x` median monthly wage mirroring `RELIGION_BELIEF_SPEC.md` §3.2!).
     - **`CmdEnterCivilUnion` (`1m`, `0.05x` city median wage admin fee `Actor -> TreasuryID`):** Requires `Engaged` or `Cohabiting` (`Trust >= 70`), creates `RelCivilPartner` (`stage:civil_union`, identical passive `-0.60/mo` stress buffer and `HouseholdFinanceMode` / `Prenup` / dissolution SFC pipeline as `CmdMarry`).
     - **Transparent `Preview()` Legal Distinctions:**
       - `ITA`, `CZE`, `CYP`, `LVA`, `LTU`, `MCO`, `MNE`, `SMR`, `BOL`: Spousal tax/inheritance/hospital proxy + `VisaSpouseFamily` dependent residency active; joint de novo adoption barred (`SL`; stepchild available in `CZE`/`ITA`/`SMR`).
       - `HRV`: Full civil-union parity **including** joint adoption (`JA`) and spousal residency (`CU`).
       - `HUN`: Civil-union tax/inheritance/residency active; joint & stepchild adoption barred (`PR`); `PublicExpressionRestricted` active.
       - `JPN`: Municipal partnership certificate (`0.01x` fee) grants local hospital/housing recognition and social stress buffer (`-0.50/mo`), **without** national spousal tax deduction, statutory intestacy, or Japanese-citizen spousal visa (`Preview()` explicitly lists national exclusions).
       - `ISR`: Registers recognized foreign civil marriage (`0.15x` wage fee) -> grants full `RelSpouse` tax, intestacy, `VisaSpouseFamily`, joint adoption (`JA`), and inclusive surrogacy (`ALT`).
   - In **`UL` / `CP` / `CC`** countries (`133`): Both `CmdMarry` and `CmdEnterCivilUnion` return `Valid=false` with localized explanation (`modern.err.samesex_union_not_recognized` or `modern.err.samesex_union_criminalized`). Couples remain able to advance through `Dating -> Exclusive -> Cohabiting` (under `discreet_mode` where applicable) and may marry abroad if relocating to an `ME` nation.

### 4.2 Foreign Marriage / Civil Union Recognition on Relocation (`v0.14.1`)

Wires directly into `GLOBAL_MOBILITY_NOMAD_SPEC.md` §2.4 (`CmdApplyVisa{VisaSpouseFamily}`, `CmdRelocate`, `AccompanyFamily`):

| Destination `ForeignUnionRecognition` | Existing Same-Sex `RelSpouse` (Married in `ME`) | Existing Same-Sex `RelCivilPartner` (`CU`) | `VisaSpouseFamily` / `AccompanyFamily` Gate |
| :--- | :--- | :--- | :--- |
| **`FM`** (`full_marriage`, `41` states) | Preserved natively as `RelSpouse` (full spousal tax, estate, and `40%` accelerated naturalization). | Recognized as spousal equivalent where bilateral partnership exists (or upgradable to `CmdMarry` in `1m`). | **Eligible** (`p0 = 0.88`, identical to opposite-sex rules). |
| **`CU`** (`convert_civil_union`, `11` states) | Automatically mapped domestically to `local_status:civil_union` tag (retains `RelSpouse` provenance on graph; applies local civil-union tax/parenting caps while residing there). | Preserved natively as `RelCivilPartner`. | **Eligible** (`p0 = 0.85`; dependent work rights match national partnership statute). |
| **`RO`** (`residency_only`, `7` states: `POL`, `ROU`, `SVK`, `BGR`, `HKG`, `JPN`, `NAM`) | Unregistered for domestic tax/estate (`local_status:unrecognized`), **but** eligible for dependent residency permit subject to narrow statutory gate (`EU citizen` sponsor in `POL`/`ROU`/`SVK`/`BGR` per *Coman*; foreign-married partner in `HKG` *QT* & `NAM` *Digashu*; both non-Japanese nationals in `JPN`). | Dependent residency granted only if host recognizes equivalent partnership (`HKG` requires foreign marriage). | **Conditionally Eligible** (`Preview()` verifies exact residency gate; domestic tax files as single). |
| **`UN`** (`unrecognized`, `127` states) | Zero domestic legal recognition (`local_status:unrecognized`); in `CP`/`CC` destinations, `Preview()` triggers a prominent red safety warning and forces `discreet_mode = true` if proceeding. | Zero domestic recognition. | **Blocked** (`Valid=false`, `modern.err.host_no_samesex_spousal_visa`; partner must enter on independent Work/Student/Nomad visa or select `Leave Family at Home [LDR]`). |

### 4.3 Discreet Mode, Exposure Risk & SOGIESC Persecution Asylum (`v0.14.0`, `v0.17.0`)

Designed under Worldline's **"Realistic, Slightly Softened"** and **"Zero Un-Telegraphed Cheap-Shot Death"** invariants (`CRIME_JUSTICE_HAZARDS_SPEC.md` §0.5):

1. **Discreet Relationship Mode (`Relation.Tags` `"discreet_mode"`):**
   - Automatically enabled for same-sex partnerships in all `CP`, `CC`, and `PublicExpressionRestricted` jurisdictions (optional toggle in `GAI <= 2` `UL` countries via `CmdToggleDiscreetMode`, `0 BW`, `$0`).
   - **While `discreet_mode == true`:** Passive monthly criminal arrest hazard = **`0.00%`** (protects player agency; players never suffer arbitrary random raids out of nowhere). Applies realistic concealment stress (`+0.35/mo` in `GAI 2`, `+0.55/mo` in `GAI 1`) and suppresses public couples milestones (`Shared Trip` public posting, public civic partner endorsements).
   - **If Player Opts Out (`discreet_mode == false`) or Triggers High Visibility** (e.g., running for public office `v0.17.2`, viral media exposure, hostile neighbor/family complaint in `IDN` post-2026 KUHP or `CP`/`CC` states):
     - Annualized exposure hazard via `AnnualToTickHazard`: `4%/yr` in `UL*`/`CU*` (`PublicExpressionRestricted`), `12%/yr` in `CP`, `18%/yr` in `CC` (plus `+0.5x` if `Reputation >= 55` public figure or local city `nga_kano` `CC` override).
2. **Telegraphed Consequence Chain (`v0.17.0` Integration — Zero Instant Executions):**
   - **In `UL*`/`CU*` (`PublicExpressionRestricted`, e.g., `RUS`, `HUN`, `GEO`, `BGR`, `TUR`, `IDN`):** Exposure fires `identity_expression_citation` (administrative fine `0.25x–0.80x` city median wage `Actor -> TreasuryID`, `-6 Reputation`, records `DocumentedStatePersecution = true` flag; in `RUS` repeat visibility risks escalating to `PendingCase` criminal indictment under 2023 extremism jurisprudence). Always includes a free `De-escalate & Return to Discreet Mode` choice.
   - **In `CP` / `CC` Jurisdictions:** Exposure NEVER jumps straight to execution or unannounced life imprisonment. It first fires a **telegraphed warning interrupt (`identity_police_investigation_warning`)** giving `1` full decision turn with **3 explicit choices**:
     1. **`Emergency Flight Abroad / Seek Asylum`** (`0.15x` origin wage travel cost, `$0` fallback if broke via NGO/emergency transit): Immediately triggers `CmdApplyVisa{Kind: VisaAsylum}` to a safe UNHCR signatory country (bypassing normal visa queues; sets `DocumentedStatePersecution = true`).
     2. **`Settle Quietly / Relocate City & Re-enter Discreet Mode`** (`ComputeLogOdds` weighted by local legal counsel / savings; avoids arrest on success, sets `discreet_mode = true`, `+12` Stress).
     3. **`Remain & Contest Inquiry`:** Enters `v0.17.0` `criminal_arrest_booking` (`PendingCase`, bail/trial/appeal loop, with `CC` jurisdictions commuting death-penalty sentences in gameplay to severe long-term detention + international diplomatic appeal / asylum commutation storylets so the simulation remains grounded and playable without gratuitous execution screens).
3. **SOGIESC Persecution Asylum Extension (`v0.14.0` — `GLOBAL_MOBILITY_NOMAD_SPEC.md` §2.6):**
   - Extends `VisaAsylum` strict eligibility gate: An actor whose `CitizenshipCountryID` or `ResidenceCountryID` has:
     - (`SameSexUnionTier` in `{"CP", "CC"}` OR (`PublicExpressionRestricted && GAI <= 2`)) AND (`RomanticOrientation` in `{"homoromantic", "biromantic"}`), **OR**
     - (`GenderLGRTier == "R" && GenderMedTier == "B"`) AND (`GenderIdentity != defaultForBioSex(BiologicalSex)`)
     unlocks `CmdApplyVisa{Kind: VisaAsylum}` toward safe receiving nations (`ME` or `CU` UNHCR Convention states such as `CAN`, `DEU`, `NLD`, `SWE`, `FRA`, `ESP`, `GBR`, `USA`, `AUS`, `NZL`, `ARG`, `BRA`, `URY`).
   - **Calibrated Recognition Log-Odds (`ComputeLogOdds`, clamped `[0.08, 0.90]`):**
     - Base `p0 = 0.28` (UNHCR/EUAA first-instance SOGIESC baseline when no individualized incident exists).
     - Origin `CP`: **`+0.85`**; Origin `CC` (or `nga_kano`): **`+1.65`**.
     - Origin `PublicExpressionRestricted && GenderMedTier == "B"` (e.g., `RUS`, `GEO`): **`+0.55`** (`+0.90` for trans applicants).
     - `DocumentedStatePersecution == true` (prior citation, arrest, or investigation warning): **`+1.15`**.
     - Origin `SocialAcceptanceBand == 1`: **`+0.45`**; `Band == 2`: **`+0.15`**.
     - Unaffected by wealth or university degrees (matching `GLOBAL_MOBILITY_NOMAD_SPEC.md` §2.6 humanitarian neutrality); upon approval, returning to origin country forfeits `VisaAsylum`.

### 4.4 Gated Family Planning (`Adoption`, `IVF`, `Surrogacy` Law Gates -> `v0.13.2`) & Split Gender Transition (`v0.13.1`)

1. **`CmdFamilyPlan` Country-Gated `Preview()` Matrix:**
   - **`adopt` (Joint Same-Sex):** Requires host `SameSexParentingTier == "JA"` (`40` countries). Links `RelChild` to **both** legal parents (`Tag: "adopted"`). Blocked in `SL`/`PR` with exact localized statutory message.
   - **`stepchild_adopt`:** Unlocked in `JA` (`40`) and stepchild-permitting `SL` states (`CZE`, `ITA`, `SMR`, plus `HKG`/`NPL`/`ECU`/`BOL` judicial/limited paths). Requires existing child of `RelSpouse`/`RelCivilPartner`; adds second legal `RelParent` edge (`0.35x` median monthly wage court fee).
   - **`ivf` (Same-Sex Female / Single Women):** Unlocked in `JA` (`40`) and open-ART `SL` jurisdictions; blocked for same-sex couples in `PR` (`Preview()` suggests cross-border fertility clinic at `1.35x` cost if legally non-penalized).
   - **`surrogacy`:** Strictly gated by host `SurrogacyRegime`:
     - `COM` (`USA`, `PRI`, `MEX`, `COL`): Domestic commercial surrogacy open (`12x–18x` median monthly wage, `12–15m`).
     - `ALT` (`15` countries): Domestic altruistic surrogacy open (`6x–10x` reimbursement/legal cost, `15–22m`; `ZAF`/`BRA` enforce domestic residency/relative constraint).
     - `HET` (`16` countries): Open only to opposite-sex married couples (plus `RUS`/`IND`/`THA`/`GRC` citizenship/residency check); blocked for same-sex couples & single men.
     - `BAN` (`151` countries): Domestic surrogacy blocked; cross-border surrogacy in a `COM` hub unlocked at `1.5x` cost + `3m` foreign parentage registration, **except `ITA`** (surfaces Oct 2024 extraterritorial criminalization warning and `v0.17.0` prosecution risk if returning to Italy!).
2. **Decoupled `CmdTransitionStep` (`clinical_care` vs `legal_marker`):**
   - **`step: "social"`:** Always free (`$0`, `1m`), updates display pronouns/presentation and canonical `GenderIdentity` (drives `v0.18.0` `rumorph` Russian 6-case grammatical agreement); applies `SocialAcceptanceBand` friction only if `GAI <= 2`.
   - **`step: "clinical_care"`:** Checks host `GenderMedTier` ONLY (`A`: `2–4m`, `0.4x` wage; `G`: `6–12m`, `1.2x–2.2x` wage; `B`: blocked domestically, suggests medical travel/relocation). Works cleanly in `THA` (`R/A`), `PHL` (`R/G`), and `HUN` (`R/G`) even when legal marker change is barred.
   - **`step: "legal_marker"`:** Checks host `GenderLGRTier` ONLY (`S`: `1m`, `0.05x` wage, zero medical prerequisite; `M`: requires `clinical_care` or court dossier, `6–12m`, `0.25x–0.40x` wage; `R`: blocked domestically).

### 4.5 EN / RU Localization & Compact UI Projection (`VISUAL_GUIDELINES.md`)

All badges fit `<= 18` display cells and respect `<= 2` top-level rounded borders with zero nested boxes:
- **`[3] People & Family` -> Partner Detail & `[/]` Actions Hub:**
  - Displays a single muted host-law summary chip inside the Family Planning / Partnership modal (never clutters the main contacts list):
    - EN: `Host Law: Marriage Equal · Joint Adopt · Altruistic Surr.` / `Host Law: Civil Union · Stepchild Only` / `Host Law: Discreet Mode Recommended`
    - RU: `Закон: Равный брак · Совм. усыновл. · Альтр. суррогат.` / `Закон: Гражд. союз · Усыновл. пасынка` / `Закон: Рекомендуется приватный режим`
- **Canonical EN / RU Keys (`packs/modern-2026/locale/{en,ru}.yaml`):**
  - `modern.cmd.enter_civil_union`: `Register Civil Union` / `Оформить гражданский союз`
  - `modern.cmd.toggle_discreet_mode`: `Toggle Discreet Mode` / `Переключить приватный режим`
  - `modern.cmd.stepchild_adopt`: `Adopt Partner's Child` / `Усыновить ребёнка партнёра`
  - `modern.law.union.me`: `Marriage Equality` / `Равный брак`
  - `modern.law.union.cu`: `Civil Union` / `Гражданский союз`
  - `modern.law.union.ul`: `Unrecognized (Legal)` / `Не признаётся (легально)`
  - `modern.law.union.cp`: `Criminalized (Prison)` / `Уголовно наказуемо`
  - `modern.law.union.cc`: `Criminalized (Severe)` / `Строгое уголовное пресл.`
  - `modern.law.lgr.s`: `Self-ID Legal Marker` / `Самоопределение (документы)`
  - `modern.law.lgr.m`: `Medical/Court Marker` / `Мед./судебная смена пола`
  - `modern.law.lgr.r`: `Legal Marker Barred` / `Смена маркера запрещена`
  - `modern.law.med.a`: `Accessible Care` / `Доступная медпомощь`
  - `modern.law.med.g`: `Clinical-Gated Care` / `Медпомощь по комиссии`
  - `modern.law.med.b`: `Care Restricted/Banned` / `Медпомощь запрещена`

---

## 5. Compact Go Schema, Pre-Mortem & Verification Suite

### 5.1 Pure Domain Schema (`internal/domain/modern/identity_family_law.go`)

Imports **only** `internal/kernel` (strictly acyclic DAG) and uses backward-compatible `omitempty` JSON fields on `PersonComponent` and `CountryComponent`:

```go
package modern

type SameSexUnionTier string

const (
	UnionMarriageEqual       SameSexUnionTier = "marriage_equal"       // ME (40)
	UnionCivilUnion          SameSexUnionTier = "civil_union"          // CU (13)
	UnionUnrecognizedLegal   SameSexUnionTier = "unrecognized_legal"   // UL (74)
	UnionCriminalizedPrison  SameSexUnionTier = "criminalized_prison"  // CP (49)
	UnionCriminalizedCapital SameSexUnionTier = "criminalized_capital" // CC (10)
)

type SameSexParentingTier string

const (
	ParentingJointAdoptionART SameSexParentingTier = "joint_adoption_art"   // JA (40)
	ParentingStepchildLimited SameSexParentingTier = "stepchild_or_limited" // SL (13)
	ParentingProhibited       SameSexParentingTier = "prohibited"           // PR (133)
)

type SurrogacyRegime string

const (
	SurrogacyCommercialPermitted SurrogacyRegime = "commercial_permitted" // COM (4)
	SurrogacyAltruisticOnly      SurrogacyRegime = "altruistic_only"      // ALT (15)
	SurrogacyHeteroOnly          SurrogacyRegime = "hetero_only"          // HET (16)
	SurrogacyBanned              SurrogacyRegime = "banned"               // BAN (151)
)

type GenderLGRTier string

const (
	GenderLGRSelfID     GenderLGRTier = "self_id"              // S (27)
	GenderLGRMedGated   GenderLGRTier = "medical_gated"        // M (49)
	GenderLGRRestricted GenderLGRTier = "restricted_or_banned" // R (110)
)

type GenderMedTier string

const (
	GenderMedAccessible    GenderMedTier = "accessible"     // A (34)
	GenderMedClinicalGated GenderMedTier = "clinical_gated" // G (68)
	GenderMedBanned        GenderMedTier = "banned"         // B (84)
)

type ForeignUnionRecognition string

const (
	ForeignUnionFullMarriage       ForeignUnionRecognition = "full_marriage"       // FM (41)
	ForeignUnionConvertCivilUnion  ForeignUnionRecognition = "convert_civil_union" // CU (11)
	ForeignUnionResidencyOnly      ForeignUnionRecognition = "residency_only"      // RO (7)
	ForeignUnionUnrecognized       ForeignUnionRecognition = "unrecognized"        // UN (127)
)

// CountryIdentityFamilyLaw encodes exact 5-axis family, partnership, parenting, and gender law for 186 sovereigns.
type CountryIdentityFamilyLaw struct {
	ISO3                       string                  `json:"iso3"`
	UnionTier                  SameSexUnionTier        `json:"union_tier"`
	PublicExpressionRestricted bool                    `json:"public_expression_restricted,omitempty"`
	ForeignUnionRec            ForeignUnionRecognition `json:"foreign_union_rec"`
	ParentingTier              SameSexParentingTier    `json:"parenting_tier"`
	Surrogacy                  SurrogacyRegime         `json:"surrogacy"`
	ExtraterritorialSurrBan    bool                    `json:"extraterritorial_surr_ban,omitempty"` // ITA Oct 2024
	GenderLGR                  GenderLGRTier           `json:"gender_lgr"`
	GenderMed                  GenderMedTier           `json:"gender_med"`
	SocialAcceptanceBand       uint8                   `json:"social_acceptance_band"` // 1..5 (Williams GAI)
	CityUnionOverrides         map[string]SameSexUnionTier `json:"city_union_overrides,omitempty"` // e.g., "nga_kano": CC
}

// Additive omitempty fields on modern.PersonComponent (internal/domain/modern/components.go):
// DocumentedStatePersecution bool `json:"documented_state_persecution,omitempty"` // v0.14.0/v0.17.0 asylum hook

// Additive omitempty field on modern.CountryComponent & storage.WorldCountryRecord (v0.19.0 Schema v3):
// IdentityFamilyLaw *CountryIdentityFamilyLaw `json:"identity_family_law,omitempty"`

// Pure deterministic domain helpers (zero RNG side-effects):
// func IdentityFamilyLawFor(iso3 string) (CountryIdentityFamilyLaw, bool)
// func EffectiveUnionTierForCity(iso3, cityDefID string) SameSexUnionTier
// func CanEnterSameSexUnion(iso3 string) (marry bool, civilUnion bool)
// func EvaluateForeignUnionOnRelocation(destISO3 string, currentRelKind string, isSameSex bool) (localStatus string, spouseVisaEligible bool)
// func CanAccessSurrogacy(iso3 string, isSameSex, isMarried, isCitizen bool) (allowed bool, crossBorderRisk bool, reasonKey string)
// func EligibleForSOGIESCAsylum(originISO3, cityDefID, bioSex, genderID, orientation string, documentedPersecution bool) (eligible bool, logOddsBoost float64)
```

### 5.2 Pre-Mortem Sensitivity, Neutrality & Balance Controls

| Failure Mode | Severity | Mitigation Enforced in Spec |
| :--- | :---: | :--- |
| **Innate Stat Bias or Moralizing Copy** | Critical | Hard zero-stat invariant (`TestIdentityOrientationZeroStatBiasInvariant`): orientation and gender identity NEVER modify `InnateAttributes`, wages, IQ/education rolls, or career ceilings. All `Preview()` and Chronicle copy uses neutral statutory terminology ("Unrecognized under host Civil Code", never value judgments). |
| **Unfair Cheap-Shot Deaths in `CC` States** | High | `discreet_mode` defaults to `true` (`0.00%` passive arrest risk). Public exposure always fires a telegraphed `identity_police_investigation_warning` interrupt first with a guaranteed free/low-cost **Emergency Flight / Asylum** escape path; capital statutes are simulated via detention + international appeal commutation, never arbitrary instant death. |
| **Asylum Exploit for Easy OECD Visas** | High | `EligibleForSOGIESCAsylum` strictly requires verifiable statutory exposure (`CP`/`CC`, `UL*` + `GAI <= 2`, or `R/B` transition ban) paired with matching character identity. Stable `ME`/`CU`/`UL` citizens cannot file SOGIESC asylum; approval uses EUAA/UNHCR base rates (`p0 = 0.28` without documented persecution) and enforces `3m–6m` non-working adjudication + origin-return forfeiture. |
| **Conflation of Legal vs Medical Transition** | Medium | Explicit split between `GenderLGRTier` and `GenderMedTier` preserves real-world accuracy in `THA` (`R/A`), `PHL` (`R/G`), `HUN` (`R/G`), `IRN` (`M/G`), `RUS` (`R/B`), and `GEO` (`R/B`). |
| **Cross-Spec Drift Across 186 Sovereigns** | Medium | CI test `TestAll186IdentityFamilyLawCovered` & `TestGenderLGRReconcilesWithLegalSpec` verify live against `storage.DefaultFullEarthDataset()` that every ISO3 is present, all enums are closed, and `GenderLGRTier` matches `27 S / 49 M / 110 R` with zero fallback gaps. |

### 5.3 Mandatory Verification Test Contract (`internal/domain/modern/identity_family_law_test.go`)

1. **`TestAll186IdentityFamilyLawCovered`:** Iterates all `186` countries emitted by `storage.DefaultFullEarthDataset()`; asserts exact `186/186` map parity (no missing or extra ISO3), closed valid enums on all 5 axes + `ForeignUnionRec`, `SocialAcceptanceBand` in `[1, 5]`, `CP`/`CC` countries never allow domestic marriage/civil union (`CanEnterSameSexUnion == (false, false)`), and exact canonical counts (`40 ME / 13 CU / 74 UL / 49 CP / 10 CC`; `40 JA / 13 SL / 133 PR`; `4 COM / 15 ALT / 16 HET / 151 BAN`; `27 S / 49 M / 110 R`; `34 A / 68 G / 84 B`).
2. **`TestGenderLGRReconcilesWithLegalSpec`:** Asserts exact 100% ISO3 parity for all `27 self_id` and `49 medical_gated` states against `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, and explicitly verifies decoupled edge cases (`THA: R/A`, `PHL: R/G`, `HUN: R/G`, `IRN: M/G`, `TUR: M/G`, `RUS: R/B`, `GEO: R/B`).
3. **`TestIdentityOrientationZeroStatBiasInvariant`:** Spawns synthetic cohorts across every `(BiologicalSex, GenderIdentity, RomanticOrientation)` combination under fixed seeds and verifies bit-identical `InnateAttributes`, exam odds, and career wage baselines.
4. **`TestCivilUnionAndForeignRecognitionParity`:** Verifies `CmdEnterCivilUnion` succeeds in `ITA`/`CZE`/`HRV`/`JPN`/`ISR` with SFC fee conservation, rejects in `UL`/`CP`/`CC`, and tests `EvaluateForeignUnionOnRelocation` across `FM` (`DEU`, `ISR`), `CU` (`ITA`, `CZE`), `RO` (`POL`, `HKG`, `JPN`, `NAM`), and `UN` (`RUS`, `NGA`, `SGP`).
5. **`TestPersecutionAsylumAndExposureGuardrails`:** Verifies `discreet_mode` yields exact `0.0` passive arrest probability in `CP`/`CC` states, `nga_kano` resolves to `CC` override while `nga_lagos` resolves to `CP`, `ITA` surfaces `ExtraterritorialSurrBan == true`, and `EligibleForSOGIESCAsylum` rejects stable `ME` citizens while approving calibrated log-odds boosts for `CP`/`CC`/`RUS`/`GEO` claimants.

---

## Sources:

- [ILGA World Database — *State-Sponsored Homophobia*, *Laws on Us*, & *Trans Legal Mapping Report* (2024–2026)](https://database.ilga.org/)
- [ILGA-Europe — *Rainbow Map & Index* (2024–2026)](https://www.ilga-europe.org/rainbow-map/)
- [Equaldex — *Global LGBT Rights Legal & Public Opinion Index* (2024–2026)](https://www.equaldex.com/)
- [Williams Institute, UCLA School of Law — Flores, A. R. (2021), *Social Acceptance of LGBTI People in 175 Countries and Locations: Global Acceptance Index (GAI)*](https://williamsinstitute.law.ucla.edu/projects/gai/)
- [Pew Research Center — *Global Views on Homosexuality* & *How People Around the World View Same-Sex Marriage* (2020–2024)](https://www.pewresearch.org/global/)
- [Human Dignity Trust — *Map of Countries that Criminalise LGBT People* (2024–2026: Dominica 2024, Namibia 2024, Saint Lucia 2025, Mauritius 2023, Bhutan 2021)](https://www.humandignitytrust.org/lgbt-the-law/map-of-countries-that-criminalise/)
- [TGEU (Transgender Europe) — *Trans Rights Map Europe & Central Asia* (2024–2026)](https://transrightsmap.tgeu.org/)
- [EUAA (European Union Agency for Asylum) & UNHCR — *Guidelines on International Protection No. 9: Claims to Refugee Status Based on Sexual Orientation and/or Gender Identity*](https://www.unhcr.org/publications/guidelines-international-protection-no-9-claims-refugee-status-based-sexual-orientation)
- National Statutes & High-Court Decisions (2022–2026): Thailand *Marriage Equality Act* (eff. Jan 23, 2025); Liechtenstein *Marriage Act Amendment* (eff. Jan 1, 2025); Greece *Law 5089/2024* (Feb 2024) & *Law 5197/2025* (surrogacy residency); Estonia *Family Law Act Amendment* (eff. Jan 1, 2024); Germany *Selbstbestimmungsgesetz (SBGG)* (eff. Nov 1, 2024); Sweden *Gender Recognition Act* (eff. Jul 1, 2025); Czechia *Civil Code Partnership Reform* (eff. Jan 1, 2025) & Constitutional Court LGR ruling (eff. Jul 2025); Latvia *Notarial Partnership Law* (eff. Jul 1, 2024); Lithuania Constitutional Court partnership ruling (Apr 2025); Nepal Supreme Court *Pinky Gurung* final verdict (Jun 18, 2026); Italy *Law on Extraterritorial Surrogacy* (Oct 2024); Russia *Federal Law No. 386-FZ* (Jul 2023) & Supreme Court ruling (Nov 2023); Georgia *Law on Family Values* (Sept 2024); Indonesia *Law No. 1/2023 (KUHP)* (eff. Jan 2, 2026); Iraq *Law against Prostitution and Sexual Deviance* (Apr 2024); Mali Penal Code (late 2024); Burkina Faso Transitional Assembly Penal Code (Sept 2025); Uganda *Anti-Homosexuality Act* (2023); Trinidad & Tobago Court of Appeal ruling (Mar 2025); Singapore *Penal Code (Amendment) Act 2022* (Sec. 377A repeal); India Supreme Court *Supriyo* (2023) & *Surrogacy (Regulation) Act* (2021); Israel Supreme Court surrogacy (Jan 2022) & joint adoption (Dec 2023) rulings; Cuba *Family Code* (Sept 2022).
